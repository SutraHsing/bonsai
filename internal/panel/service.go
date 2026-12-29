package panel

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/SutraHsing/bonsai/internal/mcp"
	"github.com/SutraHsing/bonsai/internal/task"
)

// The resources the server offers: the page the ZCode plugin shows, and the
// revision counter its poll watches.
const (
	resourcePanel = "ui://bonsai/panel.html"
	resourceState = "ui://bonsai/state"
)

// panelMIME is the page's type; profile=mcp-app is what makes the host treat
// the resource as a panel page (mcp-apps).
const panelMIME = "text/html;profile=mcp-app"

// docMIME and the tool descriptions are protocol furniture, spelled as the
// hosts expect them.
const docMIME = "application/json"

// Service is one project directory's panel server: it builds the snapshot,
// reads the task docs, serves the page file, and runs the change detector for
// the state resource's subscribers. Read-only throughout — it never writes,
// moves, or deletes anything under .bonsai.
type Service struct {
	directory string // where the server was started; the project root is found per call
	version   string // initialize's serverInfo version
	page      string // the file resourcePanel returns, or "" for none

	server  *mcp.Server
	watcher *watcher
}

// New builds the service for a directory. version names the server in
// initialize's answer (cmd/bonsai's buildVersion); page, when not empty, is
// the file resourcePanel returns, read from disk on every read.
func New(directory, version, page string) *Service {
	s := &Service{directory: directory, version: version, page: page}
	s.watcher = newWatcher(directory)
	s.server = mcp.New(mcp.Config{
		Info:      mcp.ServerInfo{Name: "bonsai", Version: version},
		Resources: []string{resourcePanel, resourceState},
		Handlers: map[string]mcp.Handler{
			"tools/list":               s.toolsList,
			"tools/call":               s.toolsCall,
			"resources/list":           s.resourcesList,
			"resources/templates/list": s.resourceTemplates,
			"resources/read":           s.resourcesRead,
		},
		Subscribed: func(uri string) {
			if uri == resourceState {
				s.watcher.Start()
			}
		},
		Unsubscribed: func(uri string) {
			if uri == resourceState {
				s.watcher.Stop()
			}
		},
	})
	s.watcher.notify = func() { s.server.NotifyUpdated(resourceState) }
	return s
}

// Serve runs the MCP server on r and w until the stream ends or a write
// fails.
func (s *Service) Serve(r io.Reader, w io.Writer) {
	s.server.Serve(r, w)
}

// --- tools ----------------------------------------------------------------

// The two tools, both for the panel alone: visibility ["app"] keeps them out
// of the model's tool list, and the annotations say read-only.
var readOnlyAnnotations = toolAnnotations{ReadOnlyHint: true, DestructiveHint: false, OpenWorldHint: false}

var appVisibility = toolMeta{UI: toolMetaUI{Visibility: []string{"app"}}}

var stateSchema = json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)

var docSchema = json.RawMessage(`{"type":"object","properties":{` +
	`"task":{"type":"string","description":"Task directory name under .bonsai/tasks"},` +
	`"name":{"type":"string","enum":["prd.md","design.md","implement.md"]}},` +
	`"required":["task","name"],"additionalProperties":false}`)

type toolMetaUI struct {
	Visibility []string `json:"visibility"`
}

type toolMeta struct {
	UI toolMetaUI `json:"ui"`
}

type toolAnnotations struct {
	ReadOnlyHint    bool `json:"readOnlyHint"`
	DestructiveHint bool `json:"destructiveHint"`
	OpenWorldHint   bool `json:"openWorldHint"`
}

type tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Annotations toolAnnotations `json:"annotations"`
	Meta        toolMeta        `json:"_meta"`
}

type toolsResult struct {
	Tools []tool `json:"tools"`
}

func (s *Service) toolsList(json.RawMessage) (any, *mcp.Error) {
	return toolsResult{Tools: []tool{
		{
			Name:        "bonsai_state",
			Description: "The Bonsai task the calling session is bound to, and the project's unfinished tasks, read from .bonsai near this server's directory.",
			InputSchema: stateSchema,
			Annotations: readOnlyAnnotations,
			Meta:        appVisibility,
		},
		{
			Name:        "bonsai_doc",
			Description: "One task doc of the project as text: prd.md, design.md or implement.md.",
			InputSchema: docSchema,
			Annotations: readOnlyAnnotations,
			Meta:        appVisibility,
		},
	}}, nil
}

// callParams is a tools/call request's envelope. The harness puts the
// calling session's ids in _meta — the server never learns them any other
// way.
type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	Meta      *callMeta       `json:"_meta"`
}

type callMeta struct {
	RootSessionID string `json:"root_session_id"`
	SessionID     string `json:"session_id"`
}

// sessionID picks the calling session: the root session wins, since a
// subagent's panel shows the top session's task; the calling session's own id
// is next. Empty is a session bound to nothing.
func (p *callParams) sessionID() string {
	if p.Meta == nil {
		return ""
	}
	if p.Meta.RootSessionID != "" {
		return p.Meta.RootSessionID
	}
	return p.Meta.SessionID
}

// contentBlock is one block of a tool result's content.
type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// toolResult is a tools/call answer: the text the model would see, and the
// object the panel reads. isError marks a tool-level failure, whose code is
// the content's text.
type toolResult struct {
	Content           []contentBlock `json:"content"`
	StructuredContent any            `json:"structuredContent,omitempty"`
	IsError           bool           `json:"isError,omitempty"`
}

// docPayload is a successful bonsai_doc's structured content.
type docPayload struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Content string `json:"content"`
}

func (s *Service) toolsCall(params json.RawMessage) (any, *mcp.Error) {
	var p callParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &mcp.Error{Code: mcp.CodeInvalidParams, Message: "invalid params"}
	}
	switch p.Name {
	case "bonsai_state":
		snap := snapshot(s.directory, p.sessionID())
		data, err := json.Marshal(snap)
		if err != nil {
			return nil, &mcp.Error{Code: mcp.CodeInternalError, Message: "internal error"}
		}
		return toolResult{
			Content:           []contentBlock{{Type: "text", Text: string(data)}},
			StructuredContent: snap,
		}, nil
	case "bonsai_doc":
		var args struct {
			Task string `json:"task"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(p.Arguments, &args); err != nil {
			return docFailure("bad-request"), nil
		}
		path, content, code := s.readDoc(args.Task, args.Name)
		if code != "" {
			return docFailure(code), nil
		}
		return toolResult{
			Content:           []contentBlock{{Type: "text", Text: content}},
			StructuredContent: docPayload{Name: args.Name, Path: path, Content: content},
		}, nil
	default:
		return nil, &mcp.Error{Code: mcp.CodeInvalidParams, Message: "unknown tool " + p.Name}
	}
}

// docFailure is a failed bonsai_doc: the code as the content's text, isError
// set, and no structured content — the panel reads the code, and the
// OpenChamber service maps it to an HTTP status.
func docFailure(code string) toolResult {
	return toolResult{Content: []contentBlock{{Type: "text", Text: code}}, IsError: true}
}

// readDoc reads one task doc. path is the relative slash form the snapshot's
// artifacts carry; code is "" on success, else bad-request, not-found, or
// file-too-large. The file's path is assembled from parts that were validated
// — a plain task directory name and one of the three names — so nothing here
// reaches outside .bonsai/tasks.
func (s *Service) readDoc(taskDir, name string) (path, content, code string) {
	if !plainTaskDir(taskDir) || !slices.Contains(docNames, name) {
		return "", "", "bad-request"
	}
	root, err := task.FindRootFrom(s.directory)
	if err != nil {
		// Not a Bonsai project: the doc cannot be there, and the stat below
		// says so.
		root = s.directory
	}
	file := filepath.Join(root, ".bonsai", "tasks", taskDir, name)
	fi, err := os.Stat(file)
	if err != nil || !fi.Mode().IsRegular() {
		return "", "", "not-found"
	}
	// A UTF-16 unit is at most three UTF-8 bytes — a three-byte sequence is
	// one unit, a four-byte one two — so past three times the unit ceiling in
	// bytes the text is over it whatever it holds, and is refused unread.
	// Under that it depends on the content: one byte a unit for ASCII, three
	// for CJK, and the units are counted.
	if fi.Size() > maxDocBytes {
		return "", "", "file-too-large"
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", "", "not-found"
	}
	content = string(data)
	if utf16Units(content) > maxDocUnits {
		return "", "", "file-too-large"
	}
	return artifactPath(taskDir, name), content, ""
}

// The doc size ceiling, as the old readArtifact had it: 2,000,000 UTF-16
// units, three bytes a unit at most.
const (
	maxDocUnits = 2_000_000
	maxDocBytes = 3 * maxDocUnits
)

// utf16Units counts content the way a JavaScript string's length does — UTF-16
// code units, two for an astral code point, one for the rest. A lone
// surrogate, which UTF-8 decoding yields one per encoded half, is one unit
// here as it is there.
func utf16Units(content string) int {
	units := 0
	for _, r := range content {
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return units
}

// --- resources ------------------------------------------------------------

type resourceEntry struct {
	URI      string `json:"uri"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
}

type resourcesResult struct {
	Resources []resourceEntry `json:"resources"`
}

func (s *Service) resourcesList(json.RawMessage) (any, *mcp.Error) {
	return resourcesResult{Resources: []resourceEntry{
		{URI: resourcePanel, Name: "panel", MimeType: panelMIME},
		{URI: resourceState, Name: "state", MimeType: docMIME},
	}}, nil
}

type templatesResult struct {
	ResourceTemplates []resourceEntry `json:"resourceTemplates"`
}

func (s *Service) resourceTemplates(json.RawMessage) (any, *mcp.Error) {
	return templatesResult{ResourceTemplates: []resourceEntry{}}, nil
}

// stateResource is ui://bonsai/state's content: the revision the page polls
// to tell a change it was notified of from one it slept through.
type stateResource struct {
	Revision int64 `json:"revision"`
}

type readParams struct {
	URI string `json:"uri"`
}

type contentEntry struct {
	URI      string        `json:"uri"`
	MimeType string        `json:"mimeType"`
	Text     string        `json:"text"`
	Meta     *resourceMeta `json:"_meta,omitempty"`
}

// resourceMeta is a content item's _meta: the sandbox permissions a page's
// UI needs, keyed by permission name with an empty object each. The host
// grants what the page resource declares here — ZCode's sandbox refuses a
// clipboard write that no declaration covers, and the panel's Copy buttons
// would all fail without it.
type resourceMeta struct {
	UI resourceMetaUI `json:"ui"`
}

type resourceMetaUI struct {
	Permissions map[string]struct{} `json:"permissions"`
}

// pagePermissions is the panel page's declaration: it writes the clipboard,
// and nothing else.
var pagePermissions = &resourceMeta{UI: resourceMetaUI{Permissions: map[string]struct{}{"clipboardWrite": {}}}}

type readResult struct {
	Contents []contentEntry `json:"contents"`
}

func (s *Service) resourcesRead(params json.RawMessage) (any, *mcp.Error) {
	var p readParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &mcp.Error{Code: mcp.CodeInvalidParams, Message: "invalid params"}
	}
	switch p.URI {
	case resourcePanel:
		// Read from disk on every read, so a rebuilt page needs no restart.
		if s.page == "" {
			return nil, &mcp.Error{Code: mcp.CodeResourceMissing, Message: "no page"}
		}
		data, err := os.ReadFile(s.page)
		if err != nil {
			return nil, &mcp.Error{Code: mcp.CodeResourceMissing, Message: "no page"}
		}
		return readResult{Contents: []contentEntry{{URI: p.URI, MimeType: panelMIME, Text: string(data), Meta: pagePermissions}}}, nil
	case resourceState:
		text, err := json.Marshal(stateResource{Revision: s.watcher.Revision()})
		if err != nil {
			return nil, &mcp.Error{Code: mcp.CodeInternalError, Message: "internal error"}
		}
		return readResult{Contents: []contentEntry{{URI: p.URI, MimeType: docMIME, Text: string(text)}}}, nil
	default:
		return nil, &mcp.Error{Code: mcp.CodeResourceMissing, Message: "unknown resource " + p.URI}
	}
}
