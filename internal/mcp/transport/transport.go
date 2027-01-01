// Package transport is the /mcp JSON-RPC endpoint: stateless Streamable HTTP
// mounted on the existing smackerel-core listener (spec 109 design §1/§10).
//
// It is NOT an assistant TransportAdapter (§13 non-goal): it never touches the
// band-LOW capture-acknowledgement path, so the R-109-UX21 forbidden string is
// unreachable by construction. It is pull-only (D4): it registers no
// notification, subscription, or tools/list_changed capability, never opens a
// server-to-client stream, and issues no session.
package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
	"github.com/smackerel/smackerel/internal/metrics"
)

// SupportedProtocolVersions, newest first. initialize negotiates down to one
// of these; the newest is offered when the client asks for something else.
var SupportedProtocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26"}

// JSON-RPC 2.0 error codes.
const (
	codeParseError     = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternal       = -32603
)

// Auditor is the ledger writer the server depends on.
type Auditor interface {
	Record(ctx context.Context, e audit.Entry) error
}

// Config carries everything the server needs; every field is required and
// there is no default for any of them.
type Config struct {
	Verifier        *authz.Verifier
	Manifest        func() []capability.Descriptor
	Audit           Auditor
	ServerName      string
	ServerVersion   string
	MaxRequestBytes int64
}

// Server is the /mcp http.Handler.
type Server struct {
	cfg Config
}

// New validates the configuration; a missing collaborator is a startup error.
func New(cfg Config) (*Server, error) {
	switch {
	case cfg.Verifier == nil:
		return nil, errors.New("mcp transport: Verifier is required")
	case cfg.Manifest == nil:
		return nil, errors.New("mcp transport: Manifest is required")
	case cfg.Audit == nil:
		return nil, errors.New("mcp transport: Audit is required")
	case cfg.ServerName == "" || cfg.ServerVersion == "":
		return nil, errors.New("mcp transport: ServerName and ServerVersion are required")
	case cfg.MaxRequestBytes <= 0:
		return nil, errors.New("mcp transport: MaxRequestBytes must be > 0 (mcp.max_request_bytes)")
	}
	return &Server{cfg: cfg}, nil
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	// Result/Error present means a client RESPONSE, which this server never
	// solicits (it sends no requests): it is acknowledged and ignored.
	Result json.RawMessage `json:"result,omitempty"`
	Error  json.RawMessage `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// ServeHTTP is the whole endpoint. Gate 1 runs FIRST, on every request, before
// the body is read: there is no state in which a request is trusted because an
// earlier one on the "same connection" was.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Stateless: no server-to-client stream (GET) and no session teardown
	// (DELETE) exist. 405 is the spec-sanctioned answer for both.
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cred, err := s.cfg.Verifier.Verify(r)
	if err != nil {
		if errors.Is(err, authz.ErrRegistryUnavailable) {
			// Gate 1b could not read the registry. Fail closed: no tool executes,
			// no stale grant is served from any cache, and no challenge is sent
			// (the credential may be perfectly valid; the server is the problem).
			slog.Error("mcp request refused", "reason", gate1Reason(err), "error", err)
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}
		// Gate 1 / 1b. No tool executes. The challenge names no scope.
		slog.Warn("mcp credential rejected", "reason", gate1Reason(err))
		w.Header().Set("WWW-Authenticate", authz.Challenge(err))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, s.cfg.MaxRequestBytes))
	if err != nil {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{codeInvalidRequest, "Invalid Request"}})
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{codeParseError, "Parse error"}})
		return
	}
	if req.JSONRPC != "2.0" {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: idOrNull(req.ID), Error: &rpcError{codeInvalidRequest, "Invalid Request"}})
		return
	}
	// A client response or a notification carries no reply.
	if req.Method == "" || len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch req.Method {
	case "initialize":
		s.initialize(w, r, req, cred)
	case "ping":
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: struct{}{}})
	case "tools/list":
		s.toolsList(w, r.Context(), req, cred)
	case "tools/call":
		s.toolsCall(w, r, req, cred)
	default:
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{codeMethodNotFound, "Method not found"}})
	}
}

func gate1Reason(err error) string {
	switch {
	case errors.Is(err, authz.ErrMissingCredential):
		return "missing"
	case errors.Is(err, authz.ErrWrongAudience):
		return "wrong-audience"
	case errors.Is(err, authz.ErrClientNotActive):
		return "client-not-active"
	case errors.Is(err, authz.ErrRegistryUnavailable):
		return "registry-unavailable"
	default:
		return "invalid"
	}
}

func idOrNull(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return id
}

func writeRPC(w http.ResponseWriter, resp rpcResponse) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) initialize(w http.ResponseWriter, r *http.Request, req rpcRequest, cred authz.Credential) {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if len(req.Params) > 0 {
		_ = json.Unmarshal(req.Params, &p)
	}
	version := SupportedProtocolVersions[0]
	for _, v := range SupportedProtocolVersions {
		if v == p.ProtocolVersion {
			version = v
		}
	}
	// OF-1 step 3: a client's first successful initialize is an authorized
	// ledger row (no toolset, no tool). An initialize that cannot be audited is
	// not answered, exactly like an invocation (R-109-UX23).
	if !s.record(r.Context(), w, req, audit.Entry{ClientID: cred.ClientID, Outcome: refusal.Authorized, EgressClass: cred.Locality}) {
		return
	}
	// The capability set is exactly {tools}. No listChanged, no subscribe, no
	// resources, no prompts, no logging: nothing the server could push (D4),
	// and no resources/list enumeration oracle (§9B.2).
	writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": s.cfg.ServerName, "version": s.cfg.ServerVersion},
	}})
}

type wireTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Output      map[string]any `json:"outputSchema,omitempty"`
	Annotations wireAnnotation `json:"annotations"`
}

// wireAnnotation has fixed field order, so tools/list serialises
// byte-identically for a given credential.
type wireAnnotation struct {
	ReadOnly    bool `json:"readOnlyHint"`
	Destructive bool `json:"destructiveHint"`
	Idempotent  bool `json:"idempotentHint"`
	OpenWorld   bool `json:"openWorldHint"`
}

func (s *Server) toolsList(w http.ResponseWriter, ctx context.Context, req rpcRequest, cred authz.Credential) {
	visible := authz.List(ctx, s.cfg.Manifest(), cred)
	tools := make([]wireTool, 0, len(visible))
	for _, d := range visible {
		tools = append(tools, wireTool{
			Name: string(d.ID), Description: d.Description,
			InputSchema: d.Input, Output: d.Output,
			Annotations: wireAnnotation{d.Annotations.ReadOnly, d.Annotations.Destructive, d.Annotations.Idempotent, d.Annotations.OpenWorld},
		})
	}
	writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": tools}})
}

// toolContent is one transport content entry: a `text` entry carries Text; a
// `resource_link` entry (spec §9B) carries URI and Name and no body.
type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	URI  string `json:"uri,omitempty"`
	Name string `json:"name,omitempty"`
}

type toolResult struct {
	Content           []toolContent   `json:"content"`
	StructuredContent json.RawMessage `json:"structuredContent,omitempty"`
	IsError           bool            `json:"isError"`
}

// protocolVersionHeader is the MCP per-request protocol-version header. The
// server is stateless, so the version "in effect" is what each request states.
const protocolVersionHeader = "MCP-Protocol-Version"

// legacyProtocolVersion is what the MCP specification says a server must
// assume when a client omits the header.
const legacyProtocolVersion = "2025-03-26"

// requestProtocolVersion reads the version from THIS request only: a supported
// header value is echoed; an absent header is the MCP-specified legacy
// assumption; an unsupported value falls to the newest supported version, the
// same rule initialize applies.
func requestProtocolVersion(r *http.Request) string {
	h := r.Header.Get(protocolVersionHeader)
	if h == "" {
		return legacyProtocolVersion
	}
	for _, v := range SupportedProtocolVersions {
		if v == h {
			return v
		}
	}
	return SupportedProtocolVersions[0]
}

func (s *Server) toolsCall(w http.ResponseWriter, r *http.Request, req rpcRequest, cred authz.Credential) {
	ctx := r.Context()
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil || p.Name == "" {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{codeInvalidParams, "Invalid params"}})
		return
	}
	manifest := s.cfg.Manifest()
	dec := authz.Authorize(ctx, manifest, cred, p.Name)

	toolset, tool := ledgerNames(dec, p.Name)
	switch dec.Disposition {
	case authz.MethodNotFound:
		if dec.Operator != "" {
			// Operator-only granularity: never on the wire (design §4).
			slog.Info("mcp tool call denied", "client_id", cred.ClientID, "toolset", toolset, "tool", tool, "token", string(dec.Token), "detail", dec.Operator)
		}
		// Gates 2 and 3, and a name in no manifest, are the SAME bytes to the
		// client (Case A ≡ B ≡ nonexistent): no envelope, no challenge, no echo
		// of the requested name.
		if !s.record(ctx, w, req, audit.Entry{ClientID: cred.ClientID, Toolset: toolset, Tool: tool,
			Outcome: dec.Token, EgressClass: cred.Locality, DenialReason: dec.Token}) {
			return
		}
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{codeMethodNotFound, "Method not found"}})
		return
	case authz.EgressDenied:
		env, err := authz.EgressEnvelope(cred.ClientID, dec.Descriptor.ID)
		if err != nil {
			s.internalError(w, req, err)
			return
		}
		if !s.record(ctx, w, req, audit.Entry{ClientID: cred.ClientID, Toolset: toolset, Tool: tool,
			Outcome: refusal.UnauthorizedEgressClass, EgressClass: capability.EgressRemote, DenialReason: refusal.UnauthorizedEgressClass}) {
			return
		}
		// Case C: the tool is legitimately visible to this credential, so the
		// denial carries the scope-minimized step-up challenge. Set only here:
		// gates 2 and 3 above never reach this line.
		w.Header().Set("WWW-Authenticate", authz.StepUpChallenge(dec))
		writeToolResult(w, req.ID, toolResult{Content: []toolContent{{Type: "text", Text: env}}, IsError: true})
		return
	}

	// Gate 5: dispatch, under the descriptor's own timeout.
	d := dec.Descriptor
	hctx, cancel := context.WithTimeout(ctx, d.Timeout)
	defer cancel()
	res, herr := d.Handler(hctx, capability.Invocation{
		ClientID: cred.ClientID, Toolset: d.Toolset, Tool: d.ID, Arguments: p.Arguments, Egress: cred.Locality,
		Granted:         append([]capability.ToolsetID(nil), cred.Toolsets...),
		ProtocolVersion: requestProtocolVersion(r),
		Sources:         cred.SourceFilter(),
		ToolStatuses: func(c context.Context) []capability.ToolStatus {
			return authz.GrantedStatuses(c, manifest, cred)
		},
	})
	if herr == nil && hctx.Err() != nil {
		herr = hctx.Err()
	}
	if herr != nil {
		// A handler that outlived its per-tool Timeout is a surfaced timeout
		// whatever error it returned after the deadline passed.
		if errors.Is(hctx.Err(), context.DeadlineExceeded) {
			herr = context.DeadlineExceeded
		}
		s.failedCall(w, ctx, req, cred, d, herr)
		return
	}

	structured, merr := marshalContent(res.Content)
	if merr != nil {
		s.failedCall(w, ctx, req, cred, d, &capability.OutcomeError{Outcome: agent.OutcomeToolReturnInvalid})
		return
	}
	outcome := refusal.Authorized
	if res.FellBack {
		outcome = refusal.DegradedFallback
	}
	if !s.record(ctx, w, req, audit.Entry{ClientID: cred.ClientID, Toolset: toolset, Tool: tool,
		Outcome: outcome, EgressClass: cred.Locality, TraceToken: res.TraceToken}) {
		return
	}
	content := []toolContent{{Type: "text", Text: string(structured)}}
	for _, l := range res.Links {
		content = append(content, toolContent{Type: "resource_link", URI: l.URI, Name: l.Name})
	}
	writeToolResult(w, req.ID, toolResult{
		Content:           content,
		StructuredContent: structured,
		IsError:           false,
	})
}

// failedCall renders a failed domain call per §12: a tool result with isError
// true carrying the §9A.2 envelope — never a success-shaped body — except
// OutcomeInputSchemaViolation, which is a JSON-RPC invalid-params error.
func (s *Server) failedCall(w http.ResponseWriter, ctx context.Context, req rpcRequest, cred authz.Credential, d capability.Descriptor, herr error) {
	outcome := agent.OutcomeToolError
	var oe *capability.OutcomeError
	switch {
	case errors.As(herr, &oe):
		outcome = oe.Outcome
	case errors.Is(herr, context.DeadlineExceeded):
		outcome = agent.OutcomeTimeout
	}
	r := refusal.MapOutcome(outcome)
	if !s.record(ctx, w, req, audit.Entry{ClientID: cred.ClientID, Toolset: string(d.Toolset), Tool: string(d.ID),
		Outcome: refusal.ExecutionFailed, EgressClass: cred.Locality}) {
		return
	}
	metrics.MCPExecutionErrorSurfaced.WithLabelValues(string(outcome)).Inc()
	if r.Kind == refusal.ProtocolError {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{codeInvalidParams, "Invalid params"}})
		return
	}
	env, err := refusal.Envelope{
		Observed:    "tool " + string(d.ID) + " ended with cause " + r.Cause,
		Required:    "a domain call that returns a normal result",
		Remediation: "retry the call, then read the MCP audit ledger for this client",
		Reference:   `docs/Operations.md — "Read the MCP audit ledger"`,
	}.Render()
	if err != nil {
		s.internalError(w, req, err)
		return
	}
	writeToolResult(w, req.ID, toolResult{Content: []toolContent{{Type: "text", Text: env}}, IsError: r.IsError})
}

// record appends the ledger row. A request that cannot be audited is not
// served: the response is withheld and replaced by a JSON-RPC internal error,
// so no invocation is ever both unaudited and answered (R-109-UX23).
func (s *Server) record(ctx context.Context, w http.ResponseWriter, req rpcRequest, e audit.Entry) bool {
	if err := s.cfg.Audit.Record(ctx, e); err != nil {
		s.internalError(w, req, err)
		return false
	}
	return true
}

func (s *Server) internalError(w http.ResponseWriter, req rpcRequest, err error) {
	slog.Error("mcp request could not be completed", "error", err)
	writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: idOrNull(req.ID), Error: &rpcError{codeInternal, "Internal error"}})
}

func writeToolResult(w http.ResponseWriter, id json.RawMessage, tr toolResult) {
	writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: id, Result: tr})
}

// ledgerNames returns the toolset and tool to record. A name outside the D5
// inventory is attacker-controlled free text, so it is never written: both are
// NULL, and the row still exists (R-109-UX23).
func ledgerNames(dec authz.Decision, requested string) (toolset, tool string) {
	if dec.Descriptor.ID != "" {
		return string(dec.Descriptor.Toolset), string(dec.Descriptor.ID)
	}
	for _, n := range capability.Inventory {
		if string(n) == requested {
			return "", requested
		}
	}
	return "", ""
}

// marshalContent serialises a handler result and runs the projection layer's
// marshal-time detector (design §7 mechanism 3) over the bytes. The detector
// is not the control — the closed projection type is — it exists to prove the
// control held: smackerel_mcp_projection_raw_content_blocked_total MUST be 0.
func marshalContent(c any) (json.RawMessage, error) {
	onBlocked := func() { metrics.MCPProjectionRawContentBlocked.Inc() }
	if arts, ok := c.([]projection.Artifact); ok {
		b, err := projection.Marshal(arts, onBlocked)
		return b, err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	if projection.ContainsRawContentKey(b) {
		onBlocked()
	}
	return b, nil
}
