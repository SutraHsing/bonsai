package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The mcp subcommand's argument handling and one serving round: the protocol
// itself is covered in internal/panel's tests, over the same pipes.

func TestMCPRejectsBadArguments(t *testing.T) {
	// A flag the subcommand does not know: the FlagSet prints its message and
	// the usage, and the command exits through the regular error path.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	runErr := runMCPWith([]string{"--bogus"}, nil, io.Discard)
	w.Close()
	os.Stderr = old
	out, _ := io.ReadAll(r)
	if runErr == nil {
		t.Fatal("--bogus should be an error")
	}
	if !strings.Contains(string(out), "usage: bonsai mcp") {
		t.Errorf("output should name the usage, got:\n%s", out)
	}

	// A positional argument, and a --page without a value, are usage errors.
	if err := runMCPWith([]string{"stray"}, nil, io.Discard); err == nil {
		t.Error("a positional argument should be a usage error")
	} else if !strings.Contains(err.Error(), "usage: bonsai mcp") {
		t.Errorf("error = %v, want the usage", err)
	}
	if err := runMCPWith([]string{"--page"}, nil, io.Discard); err == nil {
		t.Error("--page without a value should be an error")
	}
}

// TestMCPUnknownSubcommand pins the dispatch: an unknown command names itself
// and the root usage, which lists mcp among the commands.
func TestMCPUnknownSubcommand(t *testing.T) {
	err := run([]string{"frobnicate"})
	if err == nil || !strings.Contains(err.Error(), `unknown command "frobnicate"`) {
		t.Fatalf("run = %v, want the unknown command named", err)
	}
	if !strings.Contains(err.Error(), "mcp     MCP server") {
		t.Errorf("root usage should list mcp:\n%s", err)
	}
}

func TestMCPServesOneRound(t *testing.T) {
	dir := t.TempDir()
	writeFile := func(rel, content string) {
		t.Helper()
		file := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(".bonsai/tasks/demo/task.json", `{"status":"reviewing","title":"Demo","base":"0123456789abcdef"}`)
	writeFile(".bonsai/.runtime/sessions/zcode-s1.json", `{"task":"demo"}`)

	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"bonsai_state","arguments":{},"_meta":{"session_id":"s1"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"ui://bonsai/panel.html"}}`,
		``,
	}, "\n")
	page := filepath.Join(t.TempDir(), "panel.html")
	if err := os.WriteFile(page, []byte("<html>page</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runMCPWith([]string{"--directory", dir, "--page", page}, strings.NewReader(requests), &out); err != nil {
		t.Fatalf("runMCPWith: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("output = %d lines, want the three answers:\n%s", len(lines), out.String())
	}
	var initReply map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &initReply); err != nil {
		t.Fatalf("first line: %v", err)
	}
	if initReply["id"] != float64(1) {
		t.Errorf("first answer id = %v, want 1", initReply["id"])
	}
	var stateReply map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &stateReply); err != nil {
		t.Fatalf("second line: %v", err)
	}
	result := stateReply["result"].(map[string]any)
	structured := result["structuredContent"].(map[string]any)
	if structured["binding"] == nil {
		t.Fatalf("binding = nil, want demo:\n%s", lines[1])
	}
	if structured["binding"].(map[string]any)["task"] != "demo" {
		t.Errorf("binding = %v, want demo", structured["binding"])
	}
	if structured["task"].(map[string]any)["skill"] != "bonsai-review" {
		t.Errorf("skill = %v, want bonsai-review", structured["task"])
	}
	var pageReply map[string]any
	if err := json.Unmarshal([]byte(lines[2]), &pageReply); err != nil {
		t.Fatalf("third line: %v", err)
	}
	if got := pageReply["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)["text"]; got != "<html>page</html>" {
		t.Errorf("--page resource = %v, want the file's content", got)
	}
}

func TestMCPWithoutAProject(t *testing.T) {
	dir := t.TempDir()
	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"bonsai_state","arguments":{}}}`,
		``,
	}, "\n")
	var out bytes.Buffer
	if err := runMCPWith([]string{"--directory", dir}, strings.NewReader(requests), &out); err != nil {
		t.Fatalf("runMCPWith: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("output = %d lines, want two answers:\n%s", len(lines), out.String())
	}
	var stateReply map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &stateReply); err != nil {
		t.Fatal(err)
	}
	structured := stateReply["result"].(map[string]any)["structuredContent"].(map[string]any)
	if structured["project"] != false {
		t.Errorf("project = %v, want false", structured["project"])
	}
	if structured["binding"] != nil || structured["task"] != nil {
		t.Errorf("binding/task = %v/%v, want null", structured["binding"], structured["task"])
	}
}
