// The Bonsai panel page: the session's task and the project's unfinished
// ones, drawn by the shared view from the state the bonsai mcp server
// serves. Read-only — the buttons only expand a doc, copy a path or an id, or
// retry.
//
// The page talks to ZCode through the MCP Apps bridge: ui/initialize, then
// tools/call and resources/subscribe against the plugin's server. Titles and
// paths go in as text, never as markup, since they are whatever task.json
// says; task docs render as Markdown with raw HTML escaped.
import MarkdownIt from "markdown-it";
import { cards, h } from "../../shared/src/view.js";
import { mount } from "../../shared/src/dom.js";
import viewCSS from "../../shared/src/view.css";

// Raw HTML in a task doc stays escaped text, never markup: these files are
// repository text, and the panel is read-only.
const markdown = new MarkdownIt({ html: false });
const root = document.getElementById("root");

// The shared stylesheet lands in a <style> on load; the host's theme tokens
// come back from ui/initialize and land on the variables it names.
const style = document.createElement("style");
style.textContent = viewCSS;
document.head.append(style);

// --- the bridge -----------------------------------------------------------

let nextID = 1;
const pending = new Map(); // id → resolve, one per request in flight

function request(method, params) {
	return new Promise((resolve) => {
		const id = nextID++;
		pending.set(id, resolve);
		parent.postMessage({ jsonrpc: "2.0", id, method, params }, "*");
	});
}

window.addEventListener("message", (event) => {
	// Only the host answers these; anything else is not ours to read.
	if (event.source !== parent) return;
	const message = event.data ?? {};
	if (message.id !== undefined && pending.has(message.id)) {
		const resolve = pending.get(message.id);
		pending.delete(message.id);
		resolve(message);
		return;
	}
	if (message.method === "notifications/resources/updated" && message.params?.uri === "ui://bonsai/state") {
		refresh();
	}
});

// --- state ----------------------------------------------------------------

let snapshot = null; // the last bonsai_state answer
let failure = null; // why there is none: a string to show
let sequence = 0; // the refresh being answered; an older answer is dropped
let inFlight = false;
let pendingRefresh = false; // a refresh asked for while one was in flight

// A tool call's answer: structuredContent, or the failure to show.
function structuredOf(reply) {
	const result = reply.result;
	if (!result || reply.error) {
		throw new Error("The Bonsai server did not answer.");
	}
	if (result.isError) {
		const code = result.content?.[0]?.text ?? "";
		if (code === "not-found") throw new Error("This file is no longer there.");
		if (code === "file-too-large") throw new Error("This file is too large to preview.");
		throw new Error(code || "The Bonsai server answered with an error.");
	}
	return result.structuredContent;
}

// One request at a time: another request meanwhile is remembered and run
// after, so a burst of notifications ends in one fresh answer. A response to
// a superseded refresh is dropped by its sequence number.
async function refresh() {
	if (inFlight) {
		pendingRefresh = true;
		return;
	}
	const mine = ++sequence;
	inFlight = true;
	render();
	try {
		const reply = await request("tools/call", { name: "bonsai_state", arguments: {} });
		if (mine !== sequence) return;
		snapshot = structuredOf(reply);
		failure = null;
		settlePlatforms();
		await loadPreview();
	} catch (error) {
		if (mine !== sequence) return;
		failure = String(error.message ?? error);
		snapshot = null;
	} finally {
		inFlight = false;
		render();
		if (pendingRefresh) {
			pendingRefresh = false;
			refresh();
		}
	}
}

// After a snapshot: an expanded platform stays open while the task and
// platform are still listed; one whose task or platform is gone folds.
function settlePlatforms() {
	const present = new Set();
	for (const task of snapshot?.tasks ?? []) {
		for (const group of task.platforms ?? []) present.add(`${task.dir}/${group.platform}`);
	}
	for (const key of [...ui.expandedPlatforms]) {
		if (!present.has(key)) ui.expandedPlatforms.delete(key);
	}
}

// The open preview's content: idle (nothing open), loading, ready, reloading
// (showing the last content while reading the same doc again), or error.
const preview = { sequence: 0, key: null };

async function loadPreview() {
	const name = ui.expandedDoc;
	const task = snapshot?.task;
	if (name === null || !task) {
		preview.sequence++;
		preview.key = null;
		ui.preview = { status: "idle", html: "", note: "" };
		return;
	}
	if (!task.artifacts.some((artifact) => artifact.name === name)) {
		ui.expandedDoc = null;
		preview.sequence++;
		preview.key = null;
		ui.preview = { status: "idle", html: "", note: "" };
		return;
	}
	const key = `${task.dir}/${name}`;
	const mine = ++preview.sequence;
	const reloading = preview.key === key && (ui.preview.status === "ready" || ui.preview.status === "reloading");
	preview.key = key;
	ui.preview = { status: reloading ? "reloading" : "loading", html: reloading ? ui.preview.html : "", note: "" };
	try {
		const doc = structuredOf(
			await request("tools/call", { name: "bonsai_doc", arguments: { task: task.dir, name } }),
		);
		if (mine !== preview.sequence) return;
		ui.preview = { status: "ready", html: markdown.render(doc.content), note: "" };
	} catch (error) {
		if (mine !== preview.sequence) return;
		ui.preview = { status: "error", html: "", note: String(error.message ?? error) };
	}
	// Setting the preview state paints nothing by itself: the answer has to
	// re-render, or the panel sits on Loading… forever. A stale answer, one
	// whose preview moved on meanwhile, renders nothing.
	render();
}

// --- interface state ------------------------------------------------------

// Which doc and which platforms are expanded, whose copy just answered, and
// what the preview holds — the shape the shared view reads.
const ui = {
	expandedDoc: null,
	preview: { status: "idle", html: "", note: "" },
	expandedPlatforms: new Set(), // "<task dir>/<platform>"
	copied: null, // { key, label }: the Copy button that just answered, for a moment
	on: {
		toggleDoc(name) {
			ui.expandedDoc = ui.expandedDoc === name ? null : name;
			loadPreview();
			render();
		},
		togglePlatform(taskDir, platform) {
			const key = `${taskDir}/${platform}`;
			if (ui.expandedPlatforms.has(key)) ui.expandedPlatforms.delete(key);
			else ui.expandedPlatforms.add(key);
			render();
		},
		copy(key) {
			navigator.clipboard.writeText(key).then(
				() => showCopied(key, "Copied"),
				() => showCopied(key, "Copy failed"),
			);
		},
		retry() {
			failure = null;
			refresh();
		},
	},
};

let copiedTimer = null;

function showCopied(key, label) {
	ui.copied = { key, label };
	clearTimeout(copiedTimer);
	copiedTimer = setTimeout(() => {
		ui.copied = null;
		render();
	}, 1500);
	render();
}

// --- view -----------------------------------------------------------------

function render() {
	const views = [];
	if (failure !== null) {
		views.push(
			// The error card: what failed and the one button that answers it.
			mount(
				h(
					"div",
					{ class: "error card" },
					h("p", null, "Could not read the Bonsai task."),
					h("p", { class: "note" }, failure),
					h("button", { class: "small", type: "button", onClick: ui.on.retry }, "Retry"),
				),
			),
		);
	} else if (snapshot === null) {
		views.push(mount(h("p", { class: "note" }, "Loading…")));
	} else {
		for (const card of cards(snapshot, ui)) views.push(mount(card));
	}
	root.replaceChildren(...views);
}

// Markdown links never navigate the sandboxed frame, and the frame's sandbox
// has no allow-popups, so window.open would be refused in silence. An http(s)
// URL goes to the host as ui/open-link instead; the host opens it in the
// browser and refuses every other scheme.
root.addEventListener("click", (event) => {
	const link = event.target instanceof Element ? event.target.closest("a[href]") : null;
	if (link === null) return;
	event.preventDefault();
	let url;
	try {
		url = new URL(link.getAttribute("href"));
	} catch {
		return;
	}
	if (url.protocol === "http:" || url.protocol === "https:") {
		request("ui/open-link", { url: url.href });
	}
});

// --- start ----------------------------------------------------------------

// The handshake: ui/initialize, then the initialized notification, then the
// first state and the subscription to the changes behind it.
async function start() {
	const reply = await request("ui/initialize", {
		appInfo: { name: "bonsai", version: "0.1.0" },
		appCapabilities: {},
		protocolVersion: "2026-01-26",
	});
	const mode =
		reply.result?.hostContext?.theme?.mode ?? reply.hostContext?.theme?.mode;
	if (mode === "light" || mode === "dark") document.documentElement.style.colorScheme = mode;
	parent.postMessage({ jsonrpc: "2.0", method: "ui/notifications/initialized" }, "*");
	render();
	await refresh();
	await request("resources/subscribe", { uri: "ui://bonsai/state" });
}

start();
