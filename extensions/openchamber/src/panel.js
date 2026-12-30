// The rail panel: the session's Bonsai task and the project's unfinished ones,
// read from the extension's service and drawn by the shared view — the same
// tree of cards the ZCode panel draws, so the two cannot drift. Read-only —
// nothing here binds, advances, or writes; the buttons only expand a doc,
// copy a path, or retry.
//
// The host tells the panel which project and session are current, and when the
// service saw .bonsai change; each is an occasion to fetch /state again. The
// first snapshot comes on open, so the panel never shows a state it was not
// given. Titles and paths go in as text, never as markup, since they are
// whatever task.json says; task docs render as Markdown with raw HTML escaped.
import { connectHost } from "@openchamber/sdk";
import MarkdownIt from "markdown-it";
import { cards, h } from "../../shared/src/view.js";
import { mount } from "../../shared/src/dom.js";

const host = connectHost();
const root = document.getElementById("root");
// Raw HTML in a task doc stays escaped text, never markup: these files are
// repository text, and the panel is read-only.
const markdown = new MarkdownIt({ html: false });

// What the panel says when the service could not start bonsai at all: the
// one thing a user can do about it.
const NOT_ON_PATH = "The bonsai command was not found on PATH. Install Bonsai and restart OpenChamber.";

// Which project and session the panel is showing; "" when the host has none.
const context = { directory: "", sessionID: "" };
let snapshot = null; // the last /state answer
let failure = null; // why there is none: a string to show
// The open preview's bookkeeping: key is "<task>/<name>", the doc the content
// belongs to; sequence drops answers to a preview that has moved on.
const preview = { sequence: 0, key: null };
// The panel's interface state and callbacks, in the shape the shared view
// reads; expanded platforms are keyed "<task dir>/<platform>".
const ui = {
	expandedDoc: null,
	preview: { status: "idle", html: "", note: "" },
	expandedPlatforms: new Set(),
	copied: null, // { key, label }: the Copy button that just answered, for a moment
	on: {
		toggleDoc(name) {
			ui.expandedDoc = ui.expandedDoc === name ? null : name;
			settlePreview();
			render();
		},
		togglePlatform(dir, platform) {
			const key = platformKey(dir, platform);
			if (ui.expandedPlatforms.has(key)) ui.expandedPlatforms.delete(key);
			else ui.expandedPlatforms.add(key);
			render();
		},
		copy(key) {
			host.writeClipboard(key).then(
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
let sequence = 0; // the refresh being answered; an older answer is dropped
let inFlight = false;
let pending = false; // a refresh asked for while one was in flight

const platformKey = (dir, platform) => `${dir}/${platform}`;

function showCopied(key, label) {
	ui.copied = { key, label };
	clearTimeout(copiedTimer);
	copiedTimer = setTimeout(() => {
		ui.copied = null;
		render();
	}, 1500);
	render();
}

// --- theme ----------------------------------------------------------------

// The host's tokens as the page's variables; a token the host lacks keeps the
// stylesheet's default. Applied on every ready, which repeats when the theme
// changes.
const TOKENS = {
	background: "--bg",
	foreground: "--fg",
	muted: "--muted",
	border: "--border",
	hover: "--hover",
	primary: "--primary",
	primaryForeground: "--primary-fg",
	font: "--font",
	fontSize: "--font-size",
	radius: "--radius",
};

function applyTheme(theme) {
	if (!theme || typeof theme !== "object") return;
	const style = document.documentElement.style;
	for (const [token, name] of Object.entries(TOKENS)) {
		if (typeof theme.tokens?.[token] === "string" && theme.tokens[token] !== "") style.setProperty(name, theme.tokens[token]);
	}
	if (theme.mode === "light" || theme.mode === "dark") style.colorScheme = theme.mode;
}

// --- data -----------------------------------------------------------------

function query(extra = {}) {
	const params = { directory: context.directory, ...extra };
	if (context.sessionID) params.sessionID = context.sessionID;
	return params;
}

// What went wrong with a serviceRequest, in words: the host's codes each mean
// something the user can act on.
function describe(error) {
	const code = typeof error?.code === "string" ? error.code : "";
	const table = {
		NO_SERVICE: "The Bonsai service is not approved or not running. Approve it under Settings → Extensions.",
		SERVICE_FAILED: "The Bonsai service failed to start.",
		REQUEST_FAILED: "The Bonsai service did not answer.",
		RESPONSE_TOO_LARGE: "The Bonsai service answered with more than the host will pass on.",
	};
	return table[code] ?? error?.message ?? String(error);
}

// A 200's body as JSON; anything else is the failure the view shows. A 500
// naming bonsai-not-found has its own words: the service could not start
// bonsai at all.
function bodyOf(result) {
	if (result.status !== 200) {
		let code = "";
		try {
			code = JSON.parse(result.body)?.error ?? "";
		} catch {
			// not a JSON error body; the status line speaks for it
		}
		if (code === "bonsai-not-found") throw new Error(NOT_ON_PATH);
		throw new Error(`The Bonsai service answered HTTP ${result.status}.`);
	}
	return JSON.parse(result.body);
}

// Fetches /state for the current context. One request at a time: another
// request meanwhile is remembered and run after. A response to a context
// that has since changed is dropped by its sequence number, and the context
// change has already asked for the refresh that replaces it.
function refresh() {
	if (!context.directory) {
		render();
		return;
	}
	if (inFlight) {
		pending = true;
		return;
	}
	const mine = ++sequence;
	inFlight = true;
	render();
	host
		.serviceRequest({ method: "GET", path: "/state", query: query() })
		.then((result) => {
			if (mine !== sequence) return;
			snapshot = bodyOf(result);
			failure = null;
			settlePlatforms();
			settlePreview();
		})
		.catch((error) => {
			if (mine !== sequence) return;
			failure = describe(error);
			snapshot = null;
		})
		.finally(() => {
			inFlight = false;
			render();
			if (pending) {
				pending = false;
				refresh();
			}
		});
}

// After a snapshot: an expanded platform stays open while the task and
// platform are still listed; one whose task or platform is gone folds. A
// failed refresh is not a snapshot and leaves the set alone.
function settlePlatforms() {
	const present = new Set();
	for (const task of snapshot?.tasks ?? []) {
		for (const group of task.platforms ?? []) present.add(platformKey(task.dir, group.platform));
	}
	for (const key of [...ui.expandedPlatforms]) {
		if (!present.has(key)) ui.expandedPlatforms.delete(key);
	}
}

// After a snapshot: an open preview stays open while its doc is still listed,
// and reads its content again since the file may have changed; a doc that is
// gone closes it. The answer re-renders in the end, whichever way it went —
// setting the preview's state paints nothing by itself.
function settlePreview() {
	const artifacts = snapshot?.task?.artifacts ?? [];
	if (ui.expandedDoc !== null && !artifacts.some((artifact) => artifact.name === ui.expandedDoc)) {
		ui.expandedDoc = null;
	}
	if (ui.expandedDoc === null) {
		preview.sequence++;
		preview.key = null;
		ui.preview = { status: "idle", html: "", note: "" };
		return;
	}
	const task = snapshot.task.dir;
	const name = ui.expandedDoc;
	const key = `${task}/${name}`;
	const mine = ++preview.sequence;
	const reloading = preview.key === key && (ui.preview.status === "ready" || ui.preview.status === "reloading");
	preview.key = key;
	ui.preview = { status: reloading ? "reloading" : "loading", html: reloading ? ui.preview.html : "", note: "" };
	host
		.serviceRequest({ method: "GET", path: "/artifact", query: query({ task, name }) })
		.then((result) => {
			if (mine !== preview.sequence) return;
			if (result.status === 404) throw new Error("This file is no longer there.");
			if (result.status === 413) throw new Error("This file is too large to preview.");
			ui.preview = { status: "ready", html: markdown.render(bodyOf(result).content), note: "" };
		})
		.catch((error) => {
			if (mine !== preview.sequence) return;
			ui.preview = { status: "error", html: "", note: describe(error) };
		})
		.finally(() => {
			if (mine === preview.sequence) render();
		});
}

// The host's current project and session; a change starts over — a new
// snapshot, no preview — and onReady, onDirectory, and onSession each replay
// the current values, so only a real change counts.
function setContext(directory, sessionID) {
	const next = {
		directory: typeof directory === "string" ? directory : context.directory,
		sessionID: typeof sessionID === "string" ? sessionID : context.sessionID,
	};
	if (next.directory === context.directory && next.sessionID === context.sessionID) return;
	Object.assign(context, next);
	sequence++; // an answer on its way belongs to the old context
	snapshot = null;
	failure = null;
	ui.expandedDoc = null;
	ui.expandedPlatforms.clear();
	settlePreview();
	if (inFlight) pending = true;
	else refresh();
}

// --- view -----------------------------------------------------------------

// The shared view draws the snapshot; this is what surrounds it when there
// is no snapshot to draw.
function render() {
	root.replaceChildren(...views());
}

function views() {
	if (!context.directory) {
		return [mount(h("p", { class: "note" }, "Open a project to see its Bonsai tasks."))];
	}
	if (failure !== null) {
		return [
			mount(
				h(
					"div",
					{ class: "error" },
					h("p", null, "Could not read the Bonsai task."),
					h("p", { class: "note" }, failure),
					h("button", { class: "small", type: "button", onClick: ui.on.retry }, "Retry"),
				),
			),
		];
	}
	if (snapshot === null) {
		return [mount(h("p", { class: "note" }, "Loading…"))];
	}
	return cards(snapshot, ui).map(mount);
}

// --- wiring ---------------------------------------------------------------

host.onReady((ready) => {
	applyTheme(ready.theme);
	setContext(ready.directory ?? "", ready.session?.id ?? "");
});
host.onDirectory((directory) => setContext(directory ?? ""));
host.onSession((session) => setContext(undefined, session?.id ?? ""));
host.onServiceEvent((event) => {
	if (event.topic === "bonsai/changed" && event.data?.directory === context.directory) refresh();
});

// Markdown links never navigate the frame; only http(s) URLs are handed to
// the host to open.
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
		host.openUrl(url.href).catch(() => {});
	}
});

render();
