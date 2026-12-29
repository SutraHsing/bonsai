// The tree's DOM side: mount turns one node of view.js's element tree into a
// DOM element, with the same prop rules h documents. The hosts call it; the
// tests of the tree itself run without a DOM and so without this file.

// mount turns node — a tree node or a text string — into a DOM node.
export function mount(node) {
	if (typeof node === "string") return document.createTextNode(node);
	const element = document.createElement(node.tag);
	for (const [key, value] of Object.entries(node.props ?? {})) {
		if (value === null || value === undefined || value === false) continue;
		if (key === "class") element.className = value;
		else if (key === "html") element.innerHTML = value; // ready-made Markdown only, rendered with html: false
		else if (key.startsWith("on") && typeof value === "function") element.addEventListener(key.slice(2).toLowerCase(), value);
		else if (value === true) element.setAttribute(key, "");
		else element.setAttribute(key, String(value));
	}
	for (const child of node.children ?? []) element.append(mount(child));
	return element;
}
