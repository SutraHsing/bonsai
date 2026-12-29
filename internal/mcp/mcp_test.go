package mcp

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// serverHarness runs a server over two kernel pipes: requests written with
// send, responses read with recv, each read bounded by a deadline so a
// missing answer fails the test instead of hanging it.
type serverHarness struct {
	server *Server

	reqW    *os.File
	resR    *os.File
	resBuf  *bufio.Reader
	respons chan string

	events chan string // "sub:<uri>" / "unsub:<uri>", in order
}

func startServer(t *testing.T, cfg Config) *serverHarness {
	t.Helper()
	reqR, reqW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	resR, resW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	h := &serverHarness{
		server:  New(cfg),
		reqW:    reqW,
		resR:    resR,
		resBuf:  bufio.NewReader(resR),
		respons: make(chan string, 16),
		events:  make(chan string, 16),
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.server.Serve(reqR, resW)
	}()
	t.Cleanup(func() {
		reqW.Close() // the server's stdin ends
		<-done
		resW.Close()
		resR.Close()
	})
	go func() {
		for {
			line, err := h.resBuf.ReadString('\n')
			if err != nil {
				return
			}
			h.respons <- strings.TrimSuffix(line, "\n")
		}
	}()
	return h
}

func (h *serverHarness) send(line string) {
	if _, err := h.reqW.WriteString(line + "\n"); err != nil {
		panic(err)
	}
}

func (h *serverHarness) sendJSON(t *testing.T, id any, method string, params string) {
	t.Helper()
	idRaw, err := json.Marshal(id)
	if err != nil {
		t.Fatal(err)
	}
	line := `{"jsonrpc":"2.0","id":` + string(idRaw) + `,"method":"` + method + `"`
	if params != "" {
		line += `,"params":` + params
	}
	h.send(line + "}")
}

// sendNote sends a notification: no id member at all, so the server never
// answers it.
func (h *serverHarness) sendNote(method string, params string) {
	line := `{"jsonrpc":"2.0","method":"` + method + `"`
	if params != "" {
		line += `,"params":` + params
	}
	h.send(line + "}")
}

// recv reads the next response line, failing the test when none arrives
// within d.
func (h *serverHarness) recv(t *testing.T, d time.Duration) string {
	t.Helper()
	select {
	case line := <-h.respons:
		return line
	case <-time.After(d):
		t.Fatalf("no response within %s", d)
		return ""
	}
}

// recvNothing fails the test when a line arrives within d.
func (h *serverHarness) recvNothing(t *testing.T, d time.Duration) {
	t.Helper()
	select {
	case line := <-h.respons:
		t.Fatalf("a line arrived where none was expected: %s", line)
	case <-time.After(d):
	}
}

// event reads one subscription callback, failing the test when none arrives
// within d.
func (h *serverHarness) event(t *testing.T, want string) {
	t.Helper()
	select {
	case got := <-h.events:
		if got != want {
			t.Fatalf("callback = %q, want %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatalf("no %q callback within a second", want)
	}
}

func (h *serverHarness) noEvent(t *testing.T) {
	t.Helper()
	select {
	case got := <-h.events:
		t.Fatalf("unexpected callback %q", got)
	case <-time.After(200 * time.Millisecond):
	}
}

func decode(t *testing.T, line string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("decoding %s: %v", line, err)
	}
	return m
}

// handlers for the dispatch tests: echo answers with the params verbatim,
// failing answers each of the two handler-side codes.
func echoHandler(params json.RawMessage) (any, *Error) {
	return map[string]any{"got": string(params)}, nil
}

func TestFramingParseErrorAndIgnoredMessages(t *testing.T) {
	h := startServer(t, Config{Info: ServerInfo{Name: "test", Version: "v1"}, Resources: []string{"ui://x/state"}})

	h.send("not json")
	line := h.recv(t, time.Second)
	m := decode(t, line)
	if m["id"] != nil || m["jsonrpc"] != "2.0" {
		t.Errorf("parse error = %s, want id null and jsonrpc 2.0", line)
	}
	errObj, _ := m["error"].(map[string]any)
	if errObj == nil || errObj["code"] != float64(-32700) || errObj["message"] != "parse error" {
		t.Errorf("parse error body = %s", line)
	}

	// A message without a method, and one whose method is not a string, are
	// ignored outright.
	h.send(`{"jsonrpc":"2.0","id":7}`)
	h.send(`{"jsonrpc":"2.0","id":8,"method":5}`)
	h.recvNothing(t, 300*time.Millisecond)

	// A notification is never answered, known method or not.
	h.sendNote("notifications/initialized", "")
	h.sendNote("tools/call", `{"name":"nope"}`)
	h.send(`{"jsonrpc":"2.0","method":"frobnicate"}`)
	h.recvNothing(t, 300*time.Millisecond)

	// The next request is answered next, after all of the above.
	h.sendJSON(t, "abc", "ping", "")
	line = h.recv(t, time.Second)
	if !strings.Contains(line, `"id":"abc"`) || !strings.Contains(line, `"result":{}`) {
		t.Errorf("ping = %s, want the id echoed and an empty result", line)
	}
}

func TestInitialize(t *testing.T) {
	h := startServer(t, Config{Info: ServerInfo{Name: "test", Version: "v1"}, Resources: []string{"ui://x/state"}})

	h.sendJSON(t, 1, "initialize", `{"protocolVersion":"2025-11-25"}`)
	line := h.recv(t, time.Second)
	m := decode(t, line)
	if m["id"] != float64(1) {
		t.Errorf("initialize id = %v, want 1", m["id"])
	}
	result, _ := m["result"].(map[string]any)
	if result == nil || result["protocolVersion"] != "2025-11-25" {
		t.Errorf("initialize result = %s", line)
	}
	if result["serverInfo"].(map[string]any)["name"] != "test" || result["serverInfo"].(map[string]any)["version"] != "v1" {
		t.Errorf("serverInfo = %v", result["serverInfo"])
	}
	caps := result["capabilities"].(map[string]any)
	resCaps := caps["resources"].(map[string]any)
	if resCaps["subscribe"] != true || resCaps["listChanged"] != true {
		t.Errorf("resource capabilities = %v", resCaps)
	}
	if caps["tools"].(map[string]any)["listChanged"] != false {
		t.Errorf("tool capabilities = %v", caps["tools"])
	}

	h.sendJSON(t, 2, "initialize", "{}")
	result = decode(t, h.recv(t, time.Second))["result"].(map[string]any)
	if result["protocolVersion"] != defaultProtocolVersion {
		t.Errorf("protocolVersion without one = %v, want %s", result["protocolVersion"], defaultProtocolVersion)
	}
}

func TestMethodDispatchAndErrorCodes(t *testing.T) {
	h := startServer(t, Config{
		Info:      ServerInfo{Name: "test", Version: "v1"},
		Resources: []string{"ui://x/state"},
		Handlers: map[string]Handler{
			"echo": echoHandler,
			"invalid": func(json.RawMessage) (any, *Error) {
				return nil, &Error{Code: CodeInvalidParams, Message: "bad params"}
			},
			"broken": func(json.RawMessage) (any, *Error) { return nil, &Error{Code: CodeInternalError, Message: "boom"} },
		},
	})

	h.sendJSON(t, 1, "echo", `{"x":1}`)
	line := h.recv(t, time.Second)
	m := decode(t, line)
	if m["error"] != nil {
		t.Errorf("echo = %s, want a result", line)
	}
	if got := m["result"].(map[string]any)["got"]; got != `{"x":1}` {
		t.Errorf("echo params = %v, want them verbatim", got)
	}

	// An unknown method, with the name in the message.
	h.sendJSON(t, 2, "frobnicate", "")
	line = h.recv(t, time.Second)
	m = decode(t, line)
	errObj := m["error"].(map[string]any)
	if errObj["code"] != float64(-32601) || errObj["message"] != "unknown method frobnicate" {
		t.Errorf("unknown method = %s", line)
	}

	// The two handler-side codes come back as they were built.
	h.sendJSON(t, 3, "invalid", "")
	line = h.recv(t, time.Second)
	m = decode(t, line)
	if m["error"].(map[string]any)["code"] != float64(-32602) {
		t.Errorf("invalid params error = %s", line)
	}
	h.sendJSON(t, 4, "broken", "")
	line = h.recv(t, time.Second)
	m = decode(t, line)
	if m["error"].(map[string]any)["code"] != float64(-32603) {
		t.Errorf("internal error = %s", line)
	}
}

func TestSubscriptionCountsAndCallbacks(t *testing.T) {
	events := make(chan string, 16)
	h := startServer(t, Config{
		Info:         ServerInfo{Name: "test", Version: "v1"},
		Resources:    []string{"ui://x/state"},
		Subscribed:   func(uri string) { events <- "sub:" + uri },
		Unsubscribed: func(uri string) { events <- "unsub:" + uri },
	})
	h.events = events

	// An unknown resource is refused.
	h.sendJSON(t, 1, "resources/subscribe", `{"uri":"ui://nope"}`)
	line := h.recv(t, time.Second)
	m := decode(t, line)
	if m["error"].(map[string]any)["code"] != float64(CodeResourceMissing) {
		t.Errorf("unknown resource = %s", line)
	}
	h.noEvent(t)

	// 0 → 1 fires Subscribed once.
	h.sendJSON(t, 2, "resources/subscribe", `{"uri":"ui://x/state"}`)
	m = decode(t, h.recv(t, time.Second))
	if m["error"] != nil || m["id"] != float64(2) {
		t.Errorf("subscribe = %s, want an empty result", line)
	}
	h.event(t, "sub:ui://x/state")
	h.noEvent(t)
	if n := h.server.Subscribers("ui://x/state"); n != 1 {
		t.Errorf("count = %d, want 1", n)
	}

	// A second subscription raises no callback.
	h.sendJSON(t, 3, "resources/subscribe", `{"uri":"ui://x/state"}`)
	h.recv(t, time.Second)
	h.noEvent(t)
	if n := h.server.Subscribers("ui://x/state"); n != 2 {
		t.Errorf("count = %d, want 2", n)
	}

	// 2 → 1 raises none either.
	h.sendJSON(t, 4, "resources/unsubscribe", `{"uri":"ui://x/state"}`)
	h.recv(t, time.Second)
	h.noEvent(t)
	if n := h.server.Subscribers("ui://x/state"); n != 1 {
		t.Errorf("count = %d, want 1", n)
	}

	// 1 → 0 fires Unsubscribed once; further unsubscribes are quiet no-ops.
	h.sendJSON(t, 5, "resources/unsubscribe", `{"uri":"ui://x/state"}`)
	m = decode(t, h.recv(t, time.Second))
	if m["error"] != nil {
		t.Errorf("unsubscribe = %s", m)
	}
	h.event(t, "unsub:ui://x/state")
	h.noEvent(t)
	if n := h.server.Subscribers("ui://x/state"); n != 0 {
		t.Errorf("count = %d, want 0", n)
	}
	h.sendJSON(t, 6, "resources/unsubscribe", `{"uri":"ui://x/state"}`)
	h.recv(t, time.Second)
	h.noEvent(t)
}

func TestNotifyUpdated(t *testing.T) {
	h := startServer(t, Config{Info: ServerInfo{Name: "test", Version: "v1"}, Resources: []string{"ui://x/state"}})

	// No subscribers, no notification — and no notification for other URIs.
	h.server.NotifyUpdated("ui://x/state")
	h.server.NotifyUpdated("ui://other")
	h.recvNothing(t, 300*time.Millisecond)

	h.sendJSON(t, 1, "resources/subscribe", `{"uri":"ui://x/state"}`)
	h.recv(t, time.Second)
	h.server.NotifyUpdated("ui://x/state")
	line := h.recv(t, time.Second)
	m := decode(t, line)
	if m["method"] != "notifications/resources/updated" {
		t.Errorf("notification = %s", line)
	}
	params := m["params"].(map[string]any)
	if params["uri"] != "ui://x/state" {
		t.Errorf("notification uri = %v", params["uri"])
	}
	if m["id"] != nil {
		t.Errorf("notification carries an id: %s", line)
	}
}

func TestServeEndsAtEOF(t *testing.T) {
	reqR, reqW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	resW := io.Discard
	s := New(Config{Info: ServerInfo{Name: "test", Version: "v1"}})
	done := make(chan struct{})
	go func() {
		s.Serve(reqR, resW)
		close(done)
	}()
	reqW.WriteString(`{"jsonrpc":"2.0","id":1,"method":"ping","params":{}}` + "\n")
	reqW.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Serve did not return at end of stream")
	}
}

func TestServeEndsWhenWriteFails(t *testing.T) {
	reqR, reqW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	resR, resW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reqW.Close(); resW.Close(); resR.Close() })
	s := New(Config{Info: ServerInfo{Name: "test", Version: "v1"}})
	done := make(chan struct{})
	go func() {
		s.Serve(reqR, resW)
		close(done)
	}()
	// Close the response side: the next answer's write fails and serving ends.
	resW.Close()
	reqW.WriteString(`{"jsonrpc":"2.0","id":1,"method":"ping","params":{}}` + "\n")
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Serve did not return when the write failed")
	}
	// Silence the unread request side so cleanup does not block on it.
	go func() { _, _ = io.Copy(io.Discard, reqR) }()
}
