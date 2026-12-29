// Package mcp speaks JSON-RPC 2.0 in newline-delimited messages on a byte
// stream, the transport MCP uses on stdio: it frames the messages, dispatches
// methods to the handlers it is given, and keeps the per-URI subscription
// counts that resources/subscribe maintains, telling the owner when a URI
// gains its first subscriber and loses its last. It holds no Bonsai concepts —
// the handlers, the resource set, and the server name come from the caller.
package mcp

import (
	"bufio"
	"encoding/json"
	"io"
	"sync"
)

// initialize answers with this protocol version when the request names none.
const defaultProtocolVersion = "2025-06-18"

// maxLineLength bounds one message; a longer line ends serving, as a broken
// stream would.
const maxLineLength = 1 << 20

// The error codes the protocol answers with. Parse errors and unknown methods
// are the server's own; a handler returns the other two.
const (
	CodeInvalidParams   = -32602
	CodeInternalError   = -32603
	CodeResourceMissing = -32002 // a resource that is not there: unknown, or the page when none is configured
)

// Error is a JSON-RPC error object, a response's error member.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ServerInfo names the server in initialize's answer.
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Handler answers one request: params is the request's params member, nil
// when absent, and the result is marshalled into the response's result member.
// A non-nil *Error becomes the response's error member instead.
type Handler func(params json.RawMessage) (any, *Error)

// Config is a server's identity, handlers, and subscription callbacks. The
// callbacks run after the subscription count has changed and before the
// subscriber sees the reply, so a page that subscribes and changes a file
// finds the watch already running.
type Config struct {
	Info         ServerInfo         // initialize's serverInfo
	Resources    []string           // the URIs a subscription may name
	Handlers     map[string]Handler // the methods beyond the built-in ones; nil for an unknown method
	Subscribed   func(uri string)   // called when a URI's count goes from 0 to 1
	Unsubscribed func(uri string)   // called when it goes from positive back to 0
}

// Server is one connection's protocol end. Construct it with New and run it
// with Serve; NotifyUpdated is safe to call while Serve runs.
type Server struct {
	info         ServerInfo
	resources    map[string]bool
	handlers     map[string]Handler
	subscribed   func(uri string)
	unsubscribed func(uri string)

	mu   sync.Mutex
	w    io.Writer
	subs map[string]int
}

// New builds a server from cfg.
func New(cfg Config) *Server {
	resources := make(map[string]bool, len(cfg.Resources))
	for _, uri := range cfg.Resources {
		resources[uri] = true
	}
	return &Server{
		info:         cfg.Info,
		resources:    resources,
		handlers:     cfg.Handlers,
		subscribed:   cfg.Subscribed,
		unsubscribed: cfg.Unsubscribed,
		subs:         map[string]int{},
	}
}

// incoming is one message's envelope, the members every JSON-RPC message
// shares. Method stays raw until it is known to be a string: a message
// without one is ignored, not a parse error.
type incoming struct {
	ID     json.RawMessage `json:"id"`
	Method json.RawMessage `json:"method"`
	Params json.RawMessage `json:"params"`
}

// response is one request's answer.
type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// notification is one outgoing event.
type notification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type updatedParams struct {
	URI string `json:"uri"`
}

type initializeParams struct {
	ProtocolVersion string `json:"protocolVersion"`
}

type capabilities struct {
	Tools     toolsCaps     `json:"tools"`
	Resources resourcesCaps `json:"resources"`
}

type toolsCaps struct {
	ListChanged bool `json:"listChanged"`
}

type resourcesCaps struct {
	Subscribe   bool `json:"subscribe"`
	ListChanged bool `json:"listChanged"`
}

type initializeResult struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    capabilities `json:"capabilities"`
	ServerInfo      ServerInfo   `json:"serverInfo"`
}

// Serve answers requests read from r on w, one line each, until r ends or a
// write fails. Every return is a normal one: the stream ended, or the reader
// on the other side is gone — the process around the server decides what a
// return means.
func (s *Server) Serve(r io.Reader, w io.Writer) {
	s.mu.Lock()
	s.w = w
	s.mu.Unlock()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxLineLength)
	for sc.Scan() {
		if !s.handle(sc.Bytes()) {
			return
		}
	}
}

// handle answers one line, false when the connection is over.
func (s *Server) handle(line []byte) bool {
	var msg incoming
	if err := json.Unmarshal(line, &msg); err != nil {
		// A line that is not JSON at all is answered with a null id, as the
		// protocol says a parse error is.
		return s.writeResponse(json.RawMessage("null"), nil, &Error{Code: -32700, Message: "parse error"})
	}
	var method string
	if err := json.Unmarshal(msg.Method, &method); err != nil || method == "" {
		return true // no string method: not a message of this protocol
	}
	if len(msg.ID) == 0 {
		return true // a notification is never answered, known method or not
	}
	switch method {
	case "initialize":
		return s.initialize(msg)
	case "ping":
		return s.writeResponse(msg.ID, struct{}{}, nil)
	case "resources/subscribe":
		return s.subscribe(msg)
	case "resources/unsubscribe":
		return s.unsubscribe(msg)
	default:
		h := s.handlers[method]
		if h == nil {
			return s.writeResponse(msg.ID, nil, &Error{Code: -32601, Message: "unknown method " + method})
		}
		result, herr := h(msg.Params)
		return s.writeResponse(msg.ID, result, herr)
	}
}

func (s *Server) initialize(msg incoming) bool {
	var p initializeParams
	if len(msg.Params) > 0 {
		_ = json.Unmarshal(msg.Params, &p)
	}
	version := p.ProtocolVersion
	if version == "" {
		version = defaultProtocolVersion
	}
	result := initializeResult{
		ProtocolVersion: version,
		Capabilities: capabilities{
			Tools:     toolsCaps{ListChanged: false},
			Resources: resourcesCaps{Subscribe: true, ListChanged: true},
		},
		ServerInfo: s.info,
	}
	return s.writeResponse(msg.ID, result, nil)
}

func (s *Server) subscribe(msg incoming) bool {
	var p struct {
		URI string `json:"uri"`
	}
	if len(msg.Params) > 0 {
		_ = json.Unmarshal(msg.Params, &p)
	}
	if !s.resources[p.URI] {
		return s.writeResponse(msg.ID, nil, &Error{Code: CodeResourceMissing, Message: "unknown resource " + p.URI})
	}
	s.mu.Lock()
	s.subs[p.URI]++
	first := s.subs[p.URI] == 1
	s.mu.Unlock()
	if first && s.subscribed != nil {
		s.subscribed(p.URI)
	}
	return s.writeResponse(msg.ID, struct{}{}, nil)
}

func (s *Server) unsubscribe(msg incoming) bool {
	var p struct {
		URI string `json:"uri"`
	}
	if len(msg.Params) > 0 {
		_ = json.Unmarshal(msg.Params, &p)
	}
	s.mu.Lock()
	last := false
	if s.subs[p.URI] > 0 {
		s.subs[p.URI]--
		last = s.subs[p.URI] == 0
	}
	s.mu.Unlock()
	if last && s.unsubscribed != nil {
		s.unsubscribed(p.URI)
	}
	return s.writeResponse(msg.ID, struct{}{}, nil)
}

// writeResponse marshals one answer and writes the line; false when the
// write fails — the reader on the other side is gone.
func (s *Server) writeResponse(id json.RawMessage, result any, rpcErr *Error) bool {
	data, err := json.Marshal(response{JSONRPC: "2.0", ID: id, Result: result, Error: rpcErr})
	if err != nil {
		// A result that cannot marshal is an internal error, answered as one.
		data, err = json.Marshal(response{JSONRPC: "2.0", ID: id,
			Error: &Error{Code: CodeInternalError, Message: "internal error"}})
		if err != nil {
			return false
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.w == nil {
		return false
	}
	if _, err := s.w.Write(append(data, '\n')); err != nil {
		return false
	}
	return true
}

// NotifyUpdated sends the resources/updated notification for uri, once, when
// uri has subscribers; with none it does nothing. A write here is best
// effort: the serving loop notices a closed stream on its next answer.
func (s *Server) NotifyUpdated(uri string) {
	data, err := json.Marshal(notification{
		JSONRPC: "2.0",
		Method:  "notifications/resources/updated",
		Params:  updatedParams{URI: uri},
	})
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.w == nil || s.subs[uri] == 0 {
		return
	}
	_, _ = s.w.Write(append(data, '\n'))
}

// Subscribers reports uri's current subscription count.
func (s *Server) Subscribers(uri string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.subs[uri]
}
