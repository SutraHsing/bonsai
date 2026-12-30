package panel

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The protocol over real pipes: requests written line by line, answers read
// line by line, the way a panel host drives the server. Each read is bounded
// so a missing answer fails the test instead of hanging it.

type serviceHarness struct {
	reqW    *os.File
	resR    *os.File
	pump    chan string
	root    string
	service *Service
}

func startService(t *testing.T, files map[string]string, page string) *serviceHarness {
	t.Helper()
	var root string
	if files != nil {
		root = writeProject(t, files)
	} else {
		root = t.TempDir()
	}
	reqR, reqW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	resR, resW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	h := &serviceHarness{reqW: reqW, resR: resR, pump: make(chan string, 32), root: root, service: New(root, "test-version", page)}
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.service.Serve(reqR, resW)
	}()
	t.Cleanup(func() {
		reqW.Close()
		<-done
		resW.Close()
		resR.Close()
	})
	go func() {
		lines := bufio.NewReader(resR)
		for {
			line, err := lines.ReadString('\n')
			if err != nil {
				return
			}
			h.pump <- strings.TrimSuffix(line, "\n")
		}
	}()
	return h
}

func (h *serviceHarness) send(line string) {
	if _, err := h.reqW.WriteString(line + "\n"); err != nil {
		panic(err)
	}
}

// recv reads the next line from the server.
func (h *serviceHarness) recv(t *testing.T, d time.Duration) map[string]any {
	t.Helper()
	select {
	case line := <-h.pump:
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("decoding %s: %v", line, err)
		}
		return m
	case <-time.After(d):
		t.Fatalf("no response within %s", d)
		return nil
	}
}

// recvNothing fails the test when a line arrives within d.
func (h *serviceHarness) recvNothing(t *testing.T, d time.Duration) {
	t.Helper()
	select {
	case line := <-h.pump:
		t.Fatalf("a line arrived where none was expected: %s", line)
	case <-time.After(d):
	}
}

func (h *serviceHarness) initialize(t *testing.T, version string) map[string]any {
	t.Helper()
	h.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":%q}}`, version))
	m := h.recv(t, time.Second)
	if m["id"] != float64(1) || m["error"] != nil {
		t.Fatalf("initialize = %v", m)
	}
	return m
}

func (h *serviceHarness) call(t *testing.T, id int, name, args, meta string) map[string]any {
	t.Helper()
	line := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s`, id, name, args)
	if meta != "" {
		line += `,"_meta":` + meta
	}
	h.send(line + "}}")
	m := h.recv(t, 2*time.Second)
	if m["id"] != float64(id) {
		t.Fatalf("tools/call id = %v, want %d", m["id"], id)
	}
	return m
}

// stateTool calls bonsai_state and returns its structured content.
func (h *serviceHarness) stateTool(t *testing.T, id int, meta string) map[string]any {
	t.Helper()
	m := h.call(t, id, "bonsai_state", "{}", meta)
	result := m["result"].(map[string]any)
	if result["isError"] == true {
		t.Fatalf("bonsai_state failed: %v", result)
	}
	return result["structuredContent"].(map[string]any)
}

func TestServiceInitializeAndList(t *testing.T) {
	h := startService(t, nil, "")

	m := h.initialize(t, "2025-11-25")
	result := m["result"].(map[string]any)
	if result["protocolVersion"] != "2025-11-25" {
		t.Errorf("protocolVersion = %v, want the request's", result["protocolVersion"])
	}
	serverInfo := result["serverInfo"].(map[string]any)
	if serverInfo["name"] != "bonsai" || serverInfo["version"] != "test-version" {
		t.Errorf("serverInfo = %v", serverInfo)
	}

	h.send(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	m = h.recv(t, time.Second)
	result = m["result"].(map[string]any)
	tools := result["tools"].([]any)
	if len(tools) != 2 {
		t.Fatalf("tools = %d, want 2", len(tools))
	}
	for i, want := range []string{"bonsai_state", "bonsai_doc"} {
		tool := tools[i].(map[string]any)
		if tool["name"] != want {
			t.Errorf("tool %d = %v, want %s", i, tool["name"], want)
		}
		meta := tool["_meta"].(map[string]any)["ui"].(map[string]any)["visibility"].([]any)
		if len(meta) != 1 || meta[0] != "app" {
			t.Errorf("tool %s visibility = %v, want [app]", want, meta)
		}
		annotations := tool["annotations"].(map[string]any)
		if annotations["readOnlyHint"] != true || annotations["destructiveHint"] != false || annotations["openWorldHint"] != false {
			t.Errorf("tool %s annotations = %v", want, annotations)
		}
	}

	h.send(`{"jsonrpc":"2.0","id":3,"method":"resources/list","params":{}}`)
	m = h.recv(t, time.Second)
	resources := m["result"].(map[string]any)["resources"].([]any)
	if len(resources) != 2 {
		t.Fatalf("resources = %d, want 2", len(resources))
	}
	if resources[0].(map[string]any)["uri"] != resourcePanel || resources[1].(map[string]any)["uri"] != resourceState {
		t.Errorf("resources = %v", resources)
	}
	if resources[0].(map[string]any)["mimeType"] != panelMIME {
		t.Errorf("panel mimeType = %v", resources[0])
	}

	h.send(`{"jsonrpc":"2.0","id":4,"method":"resources/templates/list","params":{}}`)
	m = h.recv(t, time.Second)
	templates := m["result"].(map[string]any)["resourceTemplates"].([]any)
	if len(templates) != 0 {
		t.Errorf("resourceTemplates = %v, want empty", templates)
	}

	h.send(`{"jsonrpc":"2.0","id":5,"method":"mystery","params":{}}`)
	m = h.recv(t, time.Second)
	errObj := m["error"].(map[string]any)
	if errObj["code"] != float64(-32601) || errObj["message"] != "unknown method mystery" {
		t.Errorf("unknown method = %v", errObj)
	}
}

func TestServiceSessionIDFromMeta(t *testing.T) {
	h := startService(t, map[string]string{
		".bonsai/tasks/demo/task.json":            `{"status":"coding","title":"Demo","base":"0123456789abcdef0123","branch":"demo","worktree":"../wt"}`,
		".bonsai/tasks/demo/prd.md":               "# Demo\n",
		".bonsai/.runtime/sessions/zcode-s1.json": `{"task":"demo"}`,
	}, "")
	h.initialize(t, "")

	// The root session wins over the calling one.
	state := h.stateTool(t, 2, `{"root_session_id":"root1","session_id":"s1"}`)
	if state["sessionID"] != "root1" {
		t.Errorf("sessionID = %v, want root1", state["sessionID"])
	}
	if state["binding"] != nil {
		t.Errorf("binding = %v, want none: root1 has no record", state["binding"])
	}

	// Without a root session, the calling session's own id.
	state = h.stateTool(t, 3, `{"session_id":"s1"}`)
	if state["sessionID"] != "s1" {
		t.Errorf("sessionID = %v, want s1", state["sessionID"])
	}
	binding := state["binding"].(map[string]any)
	if binding["task"] != "demo" {
		t.Errorf("binding = %v, want demo", binding)
	}
	task := state["task"].(map[string]any)
	if task["dir"] != "demo" || task["skill"] != "bonsai-code" || task["baseShort"] != "0123456" {
		t.Errorf("task = %v", task)
	}

	// No _meta at all: a session bound to nothing, project still shown.
	state = h.stateTool(t, 4, "")
	if state["sessionID"] != "" || state["binding"] != nil {
		t.Errorf("state without _meta = binding %v, sessionID %v", state["binding"], state["sessionID"])
	}
	if state["project"] != true {
		t.Errorf("project = %v, want true", state["project"])
	}

	// An empty root_session_id falls through to session_id.
	state = h.stateTool(t, 5, `{"root_session_id":"","session_id":"s1"}`)
	if state["sessionID"] != "s1" || state["binding"] == nil {
		t.Errorf("empty root = sessionID %v, binding %v", state["sessionID"], state["binding"])
	}
}

func TestServiceDocTool(t *testing.T) {
	h := startService(t, map[string]string{
		".bonsai/tasks/demo/task.json": `{"status":"coding","title":"Demo"}`,
		".bonsai/tasks/demo/prd.md":    "# Demo\n",
	}, "")
	h.initialize(t, "")

	m := h.call(t, 2, "bonsai_doc", `{"task":"demo","name":"prd.md"}`, "")
	result := m["result"].(map[string]any)
	if result["isError"] == true {
		t.Fatalf("bonsai_doc failed: %v", result)
	}
	structured := result["structuredContent"].(map[string]any)
	if structured["path"] != ".bonsai/tasks/demo/prd.md" || structured["name"] != "prd.md" {
		t.Errorf("doc = %v", structured)
	}
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	if text != structured["content"] {
		t.Errorf("content text = %q, structured = %v", text, structured["content"])
	}

	for _, tc := range []struct{ args, code string }{
		{`{"task":"../demo","name":"prd.md"}`, "bad-request"},
		{`{"task":"demo","name":"readme.md"}`, "bad-request"},
		{`{"task":"gone","name":"prd.md"}`, "not-found"},
	} {
		m := h.call(t, 10, "bonsai_doc", tc.args, "")
		result = m["result"].(map[string]any)
		if result["isError"] != true {
			t.Errorf("doc %s = %v, want isError", tc.args, result)
		}
		if got := result["content"].([]any)[0].(map[string]any)["text"]; got != tc.code {
			t.Errorf("doc %s code = %v, want %s", tc.args, got, tc.code)
		}
	}

	// An unknown tool is a protocol error, not a tool result.
	h.send(`{"jsonrpc":"2.0","id":20,"method":"tools/call","params":{"name":"frobnicate","arguments":{}}}`)
	m = h.recv(t, time.Second)
	errObj := m["error"].(map[string]any)
	if errObj["code"] != float64(-32602) || errObj["message"] != "unknown tool frobnicate" {
		t.Errorf("unknown tool = %v", errObj)
	}
}

func TestServiceResourcesRead(t *testing.T) {
	pageDir := t.TempDir()
	page := filepath.Join(pageDir, "panel.html")
	if err := os.WriteFile(page, []byte("<html><body>panel</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Without a page, the panel resource is refused and the state is served.
	h := startService(t, nil, "")
	h.initialize(t, "")
	h.send(`{"jsonrpc":"2.0","id":2,"method":"resources/read","params":{"uri":"ui://bonsai/panel.html"}}`)
	m := h.recv(t, time.Second)
	errObj := m["error"].(map[string]any)
	if errObj["code"] != float64(-32002) || errObj["message"] != "no page" {
		t.Errorf("panel without page = %v", errObj)
	}
	h.send(`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"ui://bonsai/state"}}`)
	m = h.recv(t, time.Second)
	state := m["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)
	if state["mimeType"] != stateMIME {
		t.Errorf("state mimeType = %v", state["mimeType"])
	}
	if _, has := state["_meta"]; has {
		t.Errorf("the state content carries no permission declaration: %v", state["_meta"])
	}
	var payload stateResource
	if err := json.Unmarshal([]byte(state["text"].(string)), &payload); err != nil {
		t.Fatalf("state text = %v", err)
	}
	if payload.Revision != 0 {
		t.Errorf("initial revision = %d, want 0", payload.Revision)
	}
	h.send(`{"jsonrpc":"2.0","id":4,"method":"resources/read","params":{"uri":"ui://elsewhere"}}`)
	m = h.recv(t, time.Second)
	errObj = m["error"].(map[string]any)
	if errObj["code"] != float64(-32002) || errObj["message"] != "unknown resource ui://elsewhere" {
		t.Errorf("unknown resource = %v", errObj)
	}

	// With a page, the read returns the file as it is on disk now, with the
	// sandbox permissions the page's UI needs: without clipboardWrite the
	// panel's Copy buttons all fail.
	h2 := startService(t, nil, page)
	h2.initialize(t, "")
	h2.send(`{"jsonrpc":"2.0","id":2,"method":"resources/read","params":{"uri":"ui://bonsai/panel.html"}}`)
	m = h2.recv(t, time.Second)
	pageContent := m["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)
	text := pageContent["text"].(string)
	if text != "<html><body>panel</body></html>" {
		t.Errorf("page text = %q", text)
	}
	meta := pageContent["_meta"].(map[string]any)
	permissions := meta["ui"].(map[string]any)["permissions"].(map[string]any)
	if _, has := permissions["clipboardWrite"]; !has {
		t.Errorf("page permissions = %v, want clipboardWrite declared", permissions)
	}
	if len(permissions) != 1 {
		t.Errorf("page permissions = %v, want only clipboardWrite", permissions)
	}
	if err := os.WriteFile(page, []byte("<html><body>rebuilt</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	h2.send(`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"ui://bonsai/panel.html"}}`)
	m = h2.recv(t, time.Second)
	text = m["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)["text"].(string)
	if text != "<html><body>rebuilt</body></html>" {
		t.Errorf("page after rebuild = %q, want the new content", text)
	}
}

func TestServiceSubscribeAndNotify(t *testing.T) {
	t.Parallel()
	h := startService(t, map[string]string{
		".bonsai/tasks/demo/task.json": `{"status":"coding","title":"Demo"}`,
	}, "")
	h.initialize(t, "")
	taskFile := filepath.Join(h.root, ".bonsai", "tasks", "demo", "task.json")

	// No subscribers: a change raises nothing.
	if err := os.WriteFile(taskFile, []byte(`{"status":"reviewing","title":"Demo"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	h.recvNothing(t, 700*time.Millisecond)

	// Subscribing starts the watch; the baseline exists before the reply, so
	// a change right after it is heard of.
	h.send(`{"jsonrpc":"2.0","id":2,"method":"resources/subscribe","params":{"uri":"ui://bonsai/state"}}`)
	m := h.recv(t, time.Second)
	if m["error"] != nil || m["id"] != float64(2) {
		t.Fatalf("subscribe = %v", m)
	}
	if err := os.WriteFile(taskFile, []byte(`{"status":"finishing","title":"Demo"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m = h.recv(t, 2*time.Second)
	if m["method"] != "notifications/resources/updated" {
		t.Fatalf("notification = %v, want resources/updated", m)
	}
	if m["params"].(map[string]any)["uri"] != resourceState {
		t.Errorf("notification uri = %v", m["params"])
	}

	// The revision moved with the change.
	h.send(`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"ui://bonsai/state"}}`)
	m = h.recv(t, time.Second)
	contents := m["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)
	var payload stateResource
	if err := json.Unmarshal([]byte(contents["text"].(string)), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Revision != 1 {
		t.Errorf("revision = %d, want 1", payload.Revision)
	}

	// Unsubscribing stops it: another change raises nothing, and the revision
	// stops moving.
	h.send(`{"jsonrpc":"2.0","id":4,"method":"resources/unsubscribe","params":{"uri":"ui://bonsai/state"}}`)
	m = h.recv(t, time.Second)
	if m["error"] != nil {
		t.Fatalf("unsubscribe = %v", m)
	}
	if err := os.WriteFile(taskFile, []byte(`{"status":"finished","title":"Demo"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	h.recvNothing(t, 700*time.Millisecond)
	h.send(`{"jsonrpc":"2.0","id":5,"method":"resources/read","params":{"uri":"ui://bonsai/state"}}`)
	m = h.recv(t, time.Second)
	contents = m["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)
	if err := json.Unmarshal([]byte(contents["text"].(string)), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Revision != 1 {
		t.Errorf("revision after unsubscribe = %d, want 1", payload.Revision)
	}

	// An unknown URI cannot be subscribed to.
	h.send(`{"jsonrpc":"2.0","id":6,"method":"resources/subscribe","params":{"uri":"ui://elsewhere"}}`)
	m = h.recv(t, time.Second)
	errObj := m["error"].(map[string]any)
	if errObj["code"] != float64(-32002) {
		t.Errorf("subscribe elsewhere = %v", errObj)
	}
}
