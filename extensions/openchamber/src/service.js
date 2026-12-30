// The extension's local service: a loopback HTTP server that answers the
// panel's /state and /artifact by running `bonsai mcp` — one subprocess per
// project directory — and relays the subprocess's change notifications to the
// host as bonsai/changed. It reads nothing itself: the snapshot, the doc
// reading, and the change detection are bonsai's (internal/panel), so the two
// panels are drawn from one reading of .bonsai. Read-only throughout — the
// subprocess never writes, moves, or deletes a file.
//
// OpenChamber starts this process with OPENCHAMBER_SERVICE_PORT,
// OPENCHAMBER_SERVICE_TOKEN, and OPENCHAMBER_HOST_CALLBACK_URL in the
// environment, polls /health, and proxies the panel's serviceRequest calls to
// it, Bearer token attached.
import { timingSafeEqual } from "node:crypto";
import { spawn } from "node:child_process";
import { createServer } from "node:http";
import path from "node:path";
import { createServiceHost } from "@openchamber/sdk";

// The topic the panel is told to refresh on; data names the project.
const TOPIC = "bonsai/changed";
// The resource whose changes matter to the panel.
const STATE_RESOURCE = "ui://bonsai/state";
// Projects served at once; past it, the one asked about longest ago is dropped.
const MAX_DIRECTORIES = 32;
// Notifications this close together, for one project, are one emit.
const DEBOUNCE_MS = 75;
// How long a subprocess has to answer one request before it counts as broken.
const REQUEST_TIMEOUT = 10_000;
// The task docs a /artifact may name, in the order the panel lists them.
const DOC_NAMES = ["prd.md", "design.md", "implement.md"];

// Whether name can be that of a task directory directly under .bonsai/tasks —
// the only task argument a record or a request may hold. One path element,
// both separators refused everywhere, no NUL (internal/panel, plainTaskDir).
function plainTaskDir(name) {
	if (name === "" || name === "." || name === ".." || name === "archive") return false;
	return !/[\\/]/.test(name) && !name.includes("\0");
}

// One subprocess that stopped being usable, or a request it never answered.
// kind is what the HTTP layer turns into a status and a body.
class ChildFailure extends Error {
	constructor(kind) {
		super(kind);
		this.kind = kind; // "missing": no bonsai on PATH; "timeout", "exit": internal
	}
}

function createChildren(emit) {
	const projects = new Map(); // directory → project
	const timers = new Map(); // directory → pending debounce of its next emit
	let clock = 0; // last-used stamp, monotonic: which project to drop when full

	// forget removes a subprocess's record for good: it died, went silent, or
	// failed to start, and the next question starts it over. Kill is the
	// caller's; the exit handler is what actually rejects the stranded
	// requests, and it no-ops here.
	function forget(project) {
		for (const [directory, candidate] of projects) {
			if (candidate === project) {
				projects.delete(directory);
				return;
			}
		}
	}

	// rawRequest writes one line and waits for the reply with the same id, up
	// to REQUEST_TIMEOUT; a write that fails, a timeout, or an exit rejects
	// the request and takes the record with it.
	function rawRequest(project, method, params) {
		return new Promise((resolve, reject) => {
			const id = ++project.seq;
			const timer = setTimeout(() => {
				if (project.pending.delete(id)) {
					reject(new ChildFailure("timeout"));
					forget(project);
					if (project.child.exitCode === null && project.child.signalCode === null) project.child.kill();
				}
			}, REQUEST_TIMEOUT);
			project.pending.set(id, {
				resolve: (reply) => {
					clearTimeout(timer);
					resolve(reply);
				},
				reject: (failure) => {
					clearTimeout(timer);
					reject(failure);
				},
			});
			project.child.stdin.write(`${JSON.stringify({ jsonrpc: "2.0", id, method, params })}\n`, (error) => {
				// A failed write is a dead child; the exit handler rejects the
				// other requests, this one its own id.
				if (error && project.pending.has(id)) {
					project.pending.delete(id);
					clearTimeout(timer);
					reject(new ChildFailure("exit"));
					forget(project);
				}
			});
		});
	}

	// request is rawRequest that waits out the handshake first: a request
	// racing the spawn queues behind ready, and a failed handshake fails it.
	async function request(project, method, params) {
		await project.ready;
		const reply = await rawRequest(project, method, params);
		if (reply.error !== undefined) throw new ChildFailure("exit");
		return reply;
	}

	// One project directory's subprocess: spawned on the directory's first
	// question, handshaken, subscribed to the state resource, and kept until
	// it is dropped for disuse or it dies.
	function startChild(directory) {
		const project = {
			child: spawn("bonsai", ["mcp", "--directory", directory], { stdio: ["pipe", "pipe", "ignore"] }),
			seq: 0,
			pending: new Map(), // request id → { resolve, reject }
			ready: null,
			used: 0,
		};
		let buffered = "";
		project.child.stdout.on("data", (chunk) => {
			buffered += chunk;
			let index;
			while ((index = buffered.indexOf("\n")) >= 0) {
				const line = buffered.slice(0, index);
				buffered = buffered.slice(index + 1);
				let message;
				try {
					message = JSON.parse(line);
				} catch {
					continue; // stdout carries protocol messages only; a stray one is skipped
				}
				if (message.method === "notifications/resources/updated" && message.params?.uri === STATE_RESOURCE) {
					changed(directory);
					continue;
				}
				const waiter = project.pending.get(message.id);
				if (waiter !== undefined) {
					project.pending.delete(message.id);
					waiter.resolve(message);
				}
			}
		});

		const fail = (kind) => {
			for (const waiter of project.pending.values()) waiter.reject(new ChildFailure(kind));
			project.pending.clear();
		};
		project.child.on("error", (error) => {
			fail(error.code === "ENOENT" ? "missing" : "exit");
			forget(project);
		});
		project.child.on("exit", () => {
			fail("exit");
			forget(project);
		});

		// initialize → notifications/initialized → resources/subscribe; after
		// the subscription the subprocess's change detection is running, so a
		// file changed right after the first request's answer is still an event.
		project.ready = (async () => {
			await rawRequest(project, "initialize", { protocolVersion: "2025-06-18" });
			project.child.stdin.write(`${JSON.stringify({ jsonrpc: "2.0", method: "notifications/initialized" })}\n`);
			await rawRequest(project, "resources/subscribe", { uri: STATE_RESOURCE });
		})().catch((failure) => {
			forget(project);
			if (project.child.exitCode === null && project.child.signalCode === null) project.child.kill();
			throw failure;
		});
		return project;
	}

	// Notifications this close together, for one project, are one emit. emit
	// may reject when OpenChamber is gone, and that is swallowed here — a
	// panel that cannot be told still gets the truth from its next /state.
	const changed = (directory) => {
		clearTimeout(timers.get(directory));
		timers.set(
			directory,
			setTimeout(() => {
				timers.delete(directory);
				emit(directory).catch(() => {});
			}, DEBOUNCE_MS),
		);
	};

	// touch returns the directory's subprocess, starting it on the first
	// question; /state and /artifact both count as questions. Past
	// MAX_DIRECTORIES, the one asked about longest ago is dropped: killed,
	// its record gone — the next question starts it over.
	function touch(directory) {
		let project = projects.get(directory);
		if (project === undefined) {
			project = startChild(directory);
			projects.set(directory, project);
		}
		project.used = ++clock;
		if (projects.size > MAX_DIRECTORIES) {
			let oldest = null; // [directory, project], the one asked about longest ago
			for (const [other, candidate] of projects) {
				if (other !== directory && (oldest === null || candidate.used < oldest[1].used)) oldest = [other, candidate];
			}
			if (oldest !== null) {
				const dropped = oldest[1];
				projects.delete(oldest[0]);
				dropped.child.kill();
				for (const waiter of dropped.pending.values()) waiter.reject(new ChildFailure("exit"));
				dropped.pending.clear();
			}
		}
		return project;
	}

	return { touch, request };
}

// --- HTTP -----------------------------------------------------------------

function send(res, status, body) {
	res.writeHead(status, { "content-type": "application/json; charset=utf-8", "cache-control": "no-store" });
	res.end(JSON.stringify(body));
}

// Every request carries the token, /health included; the comparison does not
// shorten on the first differing byte.
function authorized(req, token) {
	const header = req.headers.authorization;
	if (typeof header !== "string") return false;
	const given = Buffer.from(header);
	const expected = Buffer.from(`Bearer ${token}`);
	return given.length === expected.length && timingSafeEqual(given, expected);
}

function parseURL(raw) {
	try {
		return new URL(raw, "http://127.0.0.1");
	} catch {
		return null;
	}
}

// A subprocess failure as the HTTP answer the panel reads: no bonsai on PATH
// says so in its own words, everything else is an internal failure.
function sendFailure(res, failure) {
	if (failure instanceof ChildFailure && failure.kind === "missing") {
		return send(res, 500, { error: "bonsai-not-found" });
	}
	return send(res, 500, { error: "internal" });
}

function createServiceServer(children, token) {
	return createServer((req, res) => {
		if (!authorized(req, token)) return send(res, 401, { error: "unauthorized" });
		const url = parseURL(req.url);
		if (req.method !== "GET" || url === null) return send(res, 404, { error: "not-found" });
		const param = (name) => url.searchParams.get(name);
		// A spawn can throw at once — a directory holding a byte the OS cannot
		// name — and that is the one failure here that does not arrive as a
		// rejection. Uncaught, it would end the service, and every panel with it.
		try {
			switch (url.pathname) {
				case "/health":
					return send(res, 200, { ok: true });
				case "/state": {
					const directory = param("directory");
					if (directory === null || !path.isAbsolute(directory)) return send(res, 400, { error: "bad-directory" });
					// The subprocess and its watch are asked for before the answer, so
					// a project that was never asked about is watched from now on.
					const project = children.touch(directory);
					return children.request(project, "tools/call", {
						name: "bonsai_state",
						arguments: {},
						_meta: { session_id: param("sessionID") ?? "" },
					})
						.then((reply) => send(res, 200, reply.result?.structuredContent))
						.catch((failure) => sendFailure(res, failure));
				}
				case "/artifact": {
					const directory = param("directory");
					const task = param("task");
					const name = param("name");
					if (
						directory === null ||
						!path.isAbsolute(directory) ||
						task === null ||
						!plainTaskDir(task) ||
						name === null ||
						!DOC_NAMES.includes(name)
					) {
						return send(res, 400, { error: "bad-request" });
					}
					const project = children.touch(directory);
					return children.request(project, "tools/call", { name: "bonsai_doc", arguments: { task, name } })
						.then((reply) => {
							const result = reply.result;
							if (result?.isError) {
								const code = result.content?.[0]?.text ?? "";
								if (code === "not-found") return send(res, 404, { error: "not-found" });
								if (code === "file-too-large") return send(res, 413, { error: "file-too-large" });
								return send(res, 500, { error: "internal" });
							}
							return send(res, 200, result.structuredContent);
						})
						.catch((failure) => sendFailure(res, failure));
				}
				default:
					return send(res, 404, { error: "not-found" });
			}
		} catch {
			return send(res, 500, { error: "internal" });
		}
	});
}

// --- start ----------------------------------------------------------------

const env = process.env;
const port = Number(env.OPENCHAMBER_SERVICE_PORT);
const token = env.OPENCHAMBER_SERVICE_TOKEN;
if (!Number.isInteger(port) || port < 1 || port > 65535 || !token) {
	console.error("bonsai-openchamber service: needs OPENCHAMBER_SERVICE_PORT and OPENCHAMBER_SERVICE_TOKEN; OpenChamber starts this process.");
	process.exit(2);
}

const host = createServiceHost({ env });
const children = createChildren((directory) => host.emit(TOPIC, { directory }));
const server = createServiceServer(children, token);
server.on("error", (error) => {
	console.error(`bonsai-openchamber service: ${error.message}`);
	process.exit(1);
});
server.listen(port, "127.0.0.1", () => {
	console.log(`bonsai-openchamber service listening on 127.0.0.1:${port}`);
});
