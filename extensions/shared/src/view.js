// The view both panels draw: it turns a /state snapshot into a tree of plain
// objects, four cards to a snapshot, and the hosts turn that tree into DOM
// with dom.js's mount. Plain objects so the tests run where there is no DOM;
// the same tree is what both hosts render, so the two panels cannot drift.
//
// No I/O, no Node built-ins, no packages: whatever differs per host —
// clipboard, doc fetching, opening links — arrives as callbacks in ui.on, and
// rendered Markdown arrives as a string in ui.preview.html.

// h builds one node: { tag, props, children }. Children are flattened; null,
// undefined, and false are skipped; numbers become text. A prop whose value is
// true sets the attribute's name only; one starting with "on" whose value is a
// function is an event listener; props.html is ready-made HTML that mount
// puts in with innerHTML, for the Markdown preview only.
export function h(tag, props, ...children) {
	return { tag, props: props ?? {}, children: flatten(children) };
}

function flatten(children) {
	const out = [];
	for (const child of children.flat(Infinity)) {
		if (child === null || child === undefined || child === false) continue;
		out.push(typeof child === "number" ? String(child) : child);
	}
	return out;
}

// The five phase marks, by stage state.
const MARKS = { passed: "✓", current: "●", future: "○" };

// The expanded platform badges are keyed "<task dir>/<platform>" — a task
// directory never holds a slash, so the join is unambiguous.
const platformKey = (dir, platform) => `${dir}/${platform}`;

// cards lays a snapshot out as the panel's cards, in order: Task, Location,
// Task docs, Unfinished tasks. ui is the host's interface state and callbacks:
//
//	{
//	  expandedDoc: "prd.md" | null,
//	  preview: { status: "idle" | "loading" | "ready" | "reloading" | "error", html: "", note: "" },
//	  expandedPlatforms: Set<string>,   // elements "<task dir>/<platform>"
//	  copied: { key, label: "Copied" | "Copy failed" } | null,
//	  on: { toggleDoc(name), togglePlatform(taskDir, platform), copy(key), retry() },
//	}
export function cards(snapshot, ui) {
	if (!snapshot.project) {
		return [h("section", { class: "card" }, h("p", { class: "note" }, "Not a Bonsai project. Run ", h("code", null, "bonsai init"), " here to track tasks."))];
	}
	const out = [];
	out.push(taskCard(snapshot, ui));
	if (snapshot.task) {
		out.push(locationCard(snapshot, ui));
		out.push(docsCard(snapshot, ui));
	}
	out.push(tasksCard(snapshot, ui));
	return out;
}

function card(title, ...body) {
	return h("section", { class: "card" }, title === null ? [] : h("h2", { class: "card-title" }, title), body);
}

function taskCard(snapshot, ui) {
	const body = [];
	const task = snapshot.task;
	if (task) {
		body.push(
			h("div", { class: "dir" }, task.dir, h("span", { class: task.statusKnown ? "badge" : "badge unknown" }, task.status || "unknown")),
			h("p", { class: "title" }, task.title || task.dir),
		);
		if (task.statusKnown) {
			body.push(trackRow(task));
		}
	} else {
		body.push(h("p", { class: "note" }, "No task is bound to this session. Run ", h("code", null, "/bonsai-start"), " to bind one."));
	}
	return card("Task", ...body);
}

// The five phases: a mark and the stage name each. The current one carries the
// phase skill after its name.
function trackRow(task) {
	return h(
		"ol",
		{ class: "track", "aria-label": "Task phases" },
		task.stages.map((stage) =>
			h(
				"li",
				{
					class: stage.state,
					"aria-current": stage.state === "current" ? "step" : null,
					title: stage.state === "current" ? "Current phase" : undefined,
				},
				h("span", { class: "mark" }, MARKS[stage.state]),
				h("span", { class: "stage" }, stage.name, stage.state === "current" && task.skill ? ` · ${task.skill}` : null),
			),
		),
	);
}

function locationCard(snapshot, ui) {
	const task = snapshot.task;
	const worktreeCopied = ui.copied?.key === task.worktreePath;
	return card(
		"Location",
		h(
			"dl",
			null,
			h("dt", null, "branch"),
			h("dd", null, task.branch || "—"),
			h("dt", null, "worktree"),
			h(
				"dd",
				{ title: task.worktree ? undefined : "The code is in the main checkout" },
				h(
					"div",
					{ class: "worktree-row" },
					h("span", { class: "value" }, task.worktree || "main checkout"),
					h(
						"button",
						{ class: worktreeCopied ? "small copied" : "small", type: "button", onClick: () => ui.on.copy(task.worktreePath) },
						worktreeCopied ? ui.copied.label : "Copy",
					),
				),
			),
			h("dt", null, "base"),
			h("dd", { title: task.base || undefined }, task.base ? task.baseShort : "—"),
		),
	);
}

function docsCard(snapshot, ui) {
	const task = snapshot.task;
	const body = task.artifacts.length > 0 ? h("ul", { class: "artifacts" }, task.artifacts.map((artifact) => docItem(artifact, ui))) : h("p", { class: "note" }, "No task docs yet.");
	return card("Task docs", body);
}

function docItem(artifact, ui) {
	const open = ui.expandedDoc === artifact.name;
	const pathCopied = ui.copied?.key === artifact.path;
	const item = h(
		"li",
		null,
		h(
			"div",
			{ class: "artifact-meta" },
			h(
				"div",
				{ class: "artifact-head" },
				h(
					"button",
					{ class: "toggle", type: "button", "aria-expanded": open ? "true" : "false", onClick: () => ui.on.toggleDoc(artifact.name) },
					h("span", { class: "caret" }, open ? "▾" : "▸"),
					artifact.name,
				),
			),
			h(
				"div",
				{ class: "artifact-path" },
				h("span", { class: "path" }, artifact.path),
				h(
					"button",
					{ class: pathCopied ? "small copied" : "small", type: "button", onClick: () => ui.on.copy(artifact.path) },
					pathCopied ? ui.copied.label : "Copy",
				),
			),
		),
	);
	if (open) {
		if (ui.preview.status === "ready" || ui.preview.status === "reloading") {
			item.children.push(h("div", { class: "markdown", html: ui.preview.html }));
		} else {
			item.children.push(h("p", { class: "note" }, ui.preview.status === "loading" ? "Loading…" : ui.preview.status === "error" ? ui.preview.note : ""));
		}
	}
	return item;
}

function tasksCard(snapshot, ui) {
	// An id is document-wide, so the tooltips of every task in the card are
	// numbered together: a badge's aria-describedby must find its own list.
	let tooltipCount = 0;
	const nextTooltipId = () => `platform-tip-${++tooltipCount}`;
	const body =
		snapshot.tasks.length > 0
			? h("ul", { class: "tasks" }, snapshot.tasks.map((task) => taskItem(task, ui, nextTooltipId)))
			: h("p", { class: "note" }, "No unfinished tasks.");
	return card("Unfinished tasks", body);
}

function taskItem(task, ui, nextTooltipId) {
	const expanded = (task.platforms ?? []).filter((group) => ui.expandedPlatforms.has(platformKey(task.dir, group.platform)));
	return h(
		"li",
		{ class: task.bound ? "bound" : null },
		h(
			"div",
			{ class: "task-head" },
			h("span", { class: "dir" }, task.dir),
			h("span", { class: "status" }, task.status || "—"),
			platformsView(task, ui, nextTooltipId),
		),
		h("span", { class: "title" }, task.title || ""),
		expanded.map((group) => sessionGroup(group, ui)),
	);
}

// The platform badges of one task, in the order the snapshot gives them; the
// tooltip and the expanded list show the sessions behind a badge.
function platformsView(task, ui, nextTooltipId) {
	const groups = task.platforms ?? [];
	if (groups.length === 0) return null;
	return h(
		"span",
		{ class: "platforms" },
		groups.map((group) => {
			const open = ui.expandedPlatforms.has(platformKey(task.dir, group.platform));
			const tooltipId = nextTooltipId();
			const count = group.sessions.length;
			return h(
				"span",
				{ class: "platform-wrap" },
				h(
					"button",
					{
						class: "platform",
						type: "button",
						"aria-expanded": open ? "true" : "false",
						"aria-describedby": tooltipId,
						onClick: () => ui.on.togglePlatform(task.dir, group.platform),
					},
					count > 1 ? `${group.label} ×${count}` : group.label,
				),
				h(
					"span",
					{ class: "tooltip", role: "tooltip", id: tooltipId },
					group.sessions.map((session) => session.id).join("\n"),
				),
			);
		}),
	);
}

function sessionGroup(group, ui) {
	return h(
		"div",
		{ class: "session-group" },
		h("span", { class: "session-platform" }, group.label),
		h(
			"ul",
			{ class: "sessions", "aria-label": `${group.label} sessions` },
			group.sessions.map((session) =>
				h(
					"li",
					{ class: "session" },
					h("code", { class: "session-id" }, session.id),
					session.current ? h("span", { class: "session-current" }, "this session") : null,
					h(
						"button",
						{ class: ui.copied?.key === session.id ? "small copied" : "small", type: "button", onClick: () => ui.on.copy(session.id) },
						ui.copied?.key === session.id ? ui.copied.label : "Copy",
					),
				),
			),
		),
	);
}
