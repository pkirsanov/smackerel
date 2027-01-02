package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/mcptest/memreg"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
	"github.com/smackerel/smackerel/internal/metrics"
)

const aud auth.Audience = "smackerel-mcp-transport-test"

type fakeAudit struct {
	mu   sync.Mutex
	rows []audit.Entry
	err  error
}

func (f *fakeAudit) Record(_ context.Context, e audit.Entry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.rows = append(f.rows, e)
	return nil
}

type harness struct {
	srv   *Server
	fx    mcptest.Fixture
	reg   *memreg.Registry
	audit *fakeAudit
	calls map[string]int
}

// mint registers a client holding exactly spec in the registry and returns a
// real MCP-audience credential bound to it. Grants live in the registry, never
// in the token (design section 10.2).
func (h *harness) mint(t *testing.T, label string, spec mcptest.ClientSpec) string {
	t.Helper()
	_, tok := h.fx.MintClient(t, h.reg, label, spec)
	return tok
}

func newHarness(t *testing.T, manifest func(*harness) []capability.Descriptor) *harness {
	t.Helper()
	return newHarnessCfg(t, manifest, nil)
}

// newHarnessCfg is newHarness with a hook that may adjust the transport Config
// (rate limit, origins, clock) before the server is built.
func newHarnessCfg(t *testing.T, manifest func(*harness) []capability.Descriptor, mod func(*Config)) *harness {
	t.Helper()
	h := &harness{fx: mcptest.NewFixture(t, aud), reg: memreg.New(), audit: &fakeAudit{}, calls: map[string]int{}}
	v, err := authz.NewVerifier(h.fx.VerifyOptions(), aud, h.reg)
	if err != nil {
		t.Fatal(err)
	}
	ms := manifest(h)
	if err := capability.Validate(ms); err != nil {
		t.Fatalf("test manifest invalid: %v", err)
	}
	cfg := Config{Verifier: v, Manifest: func() []capability.Descriptor { return ms },
		Audit: h.audit, ServerName: "smackerel", ServerVersion: "test", MaxRequestBytes: 1 << 16,
		RateLimitPerClientPerMinute: 1000}
	if mod != nil {
		mod(&cfg)
	}
	srv, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	h.srv = srv
	return h
}

func tool(h *harness, id capability.ToolID, ts capability.ToolsetID, egress capability.EgressClass, ready bool, fn func(context.Context, capability.Invocation) (capability.Result, error)) capability.Descriptor {
	return capability.Descriptor{
		ID: id, Toolset: ts, Description: "test tool", Egress: egress, Timeout: 500 * time.Millisecond,
		Annotations: capability.Annotations{ReadOnly: true, Idempotent: true},
		Input:       capability.Schema{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}},
		Output:      capability.Schema{"type": "object", "properties": map[string]any{"r": map[string]any{"type": "string"}}},
		Readiness: func(context.Context) capability.Readiness {
			if ready {
				return capability.Readiness{Available: true}
			}
			return capability.Readiness{Reason: "blocked finding"}
		},
		Handler: func(ctx context.Context, inv capability.Invocation) (capability.Result, error) {
			h.calls[string(id)]++
			return fn(ctx, inv)
		},
	}
}

func okFn(context.Context, capability.Invocation) (capability.Result, error) {
	return capability.Result{Content: map[string]string{"r": "hello"}, TraceToken: "strategy_selected"}, nil
}

func (h *harness) post(t *testing.T, token, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.srv.ServeHTTP(w, r)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func rpc(id int, method, params string) string {
	if params == "" {
		params = "{}"
	}
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": json.RawMessage(params)})
	return string(b)
}

func contextOnlyManifest(h *harness) []capability.Descriptor {
	return []capability.Descriptor{
		tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true, okFn),
		tool(h, "smackerel_recall", capability.ToolsetMemoryRead, capability.EgressLocal, true, okFn),
	}
}

// SCN-109-002 / TP-01-02 at the HTTP layer: a legacy bearer is rejected, a
// WWW-Authenticate challenge is present, and no tool is executed.
func TestLegacyBearerRejectedAtMCP_NoToolRuns(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	legacy := h.fx.MintWithScopes(t, "first-party", "", "corpus:read")
	w, _ := h.post(t, legacy, rpc(1, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", w.Code)
	}
	if got := w.Header().Get("WWW-Authenticate"); !strings.HasPrefix(got, "Bearer ") || !strings.Contains(got, "MCP audience") {
		t.Fatalf("WWW-Authenticate = %q", got)
	}
	if h.calls["smackerel_daily_brief"] != 0 {
		t.Fatal("a handler ran for a rejected credential")
	}
	if len(h.audit.rows) != 0 {
		t.Fatalf("gate-1 rejection must not produce an invocation row, got %+v", h.audit.rows)
	}
}

// SCN-109-011 / TP-01-03 — sessions are never used for authentication.
func TestSessionNeverAuthenticates_TP_01_03(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	tok := h.mint(t, "client-1", mcptest.Local(capability.ToolsetContext))
	w, out := h.post(t, tok, rpc(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`))
	if w.Code != http.StatusOK || out["error"] != nil {
		t.Fatalf("initialize failed: %d %s", w.Code, w.Body.String())
	}
	if sid := w.Header().Get("Mcp-Session-Id"); sid != "" {
		t.Fatalf("server issued a session id %q; the transport is stateless", sid)
	}
	// Same "connection", now WITHOUT a credential, replaying what a session
	// would have carried. Must be rejected and must not run anything.
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(rpc(2, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`)))
	r.Header.Set("Mcp-Session-Id", "sess-from-initialize")
	r.AddCookie(&http.Cookie{Name: "session", Value: tok})
	rec := httptest.NewRecorder()
	h.srv.ServeHTTP(rec, r)
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") == "" {
		t.Fatalf("credential-less post-initialize request: %d challenge=%q", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
	if h.calls["smackerel_daily_brief"] != 0 {
		t.Fatal("prior session state authorized a handler call")
	}
}

// SCN-109-015 / TP-01-07 (unit half) — pull-only: nothing is ever pushed.
func TestPullOnly_NoPushCapabilityAdvertised(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	tok := h.mint(t, "client-1", mcptest.Local(capability.ToolsetContext))
	w, out := h.post(t, tok, rpc(1, "initialize", `{"protocolVersion":"2025-06-18"}`))
	res := out["result"].(map[string]any)
	caps := res["capabilities"].(map[string]any)
	if len(caps) != 1 {
		t.Fatalf("capabilities = %v, want exactly {tools}", caps)
	}
	tools := caps["tools"].(map[string]any)
	if _, ok := tools["listChanged"]; ok {
		t.Fatal("tools.listChanged advertised: the server would push tools/list_changed (D4)")
	}
	for _, k := range []string{"resources", "prompts", "logging", "completions", "subscribe"} {
		if _, ok := caps[k]; ok {
			t.Errorf("capability %q advertised; nothing may be subscribable or enumerable", k)
		}
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type %q: an SSE stream would be a server-initiated channel", ct)
	}
	// No server-to-client stream (GET) and no session teardown (DELETE).
	for _, m := range []string{http.MethodGet, http.MethodDelete} {
		r := httptest.NewRequest(m, "/mcp", nil)
		rec := httptest.NewRecorder()
		h.srv.ServeHTTP(rec, r)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /mcp = %d, want 405", m, rec.Code)
		}
	}
	// resources/list does not exist (§9B.2) — method-not-found.
	_, out = h.post(t, tok, rpc(3, "resources/list", ""))
	if e, _ := out["error"].(map[string]any); e == nil || int(e["code"].(float64)) != codeMethodNotFound {
		t.Fatalf("resources/list = %v, want method-not-found", out)
	}
	// Notifications are acknowledged with no body.
	n := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	n.Header.Set("Authorization", "Bearer "+tok)
	nr := httptest.NewRecorder()
	h.srv.ServeHTTP(nr, n)
	if nr.Code != http.StatusAccepted || nr.Body.Len() != 0 {
		t.Fatalf("notification: %d body=%q", nr.Code, nr.Body.String())
	}
}

// SCN-109-009 — protocol errors and tool errors are distinct; SCN-109-008 —
// provider failure is surfaced as a failure.
func TestProtocolErrorVsToolError_SCN_109_008_009(t *testing.T) {
	failing := func(oc agent.Outcome) func(context.Context, capability.Invocation) (capability.Result, error) {
		return func(context.Context, capability.Invocation) (capability.Result, error) {
			return capability.Result{}, &capability.OutcomeError{Outcome: oc}
		}
	}
	h := newHarness(t, func(h *harness) []capability.Descriptor {
		return []capability.Descriptor{
			tool(h, "smackerel_active_topics", capability.ToolsetContext, capability.EgressLocal, true, failing(agent.OutcomeProviderError)),
			tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true, failing(agent.OutcomeInputSchemaViolation)),
			tool(h, "smackerel_server_context", capability.ToolsetContext, capability.EgressLocal, true, func(ctx context.Context, _ capability.Invocation) (capability.Result, error) {
				<-ctx.Done()
				return capability.Result{}, errors.New("slow")
			}),
		}
	})
	tok := h.mint(t, "client-1", mcptest.Local(capability.ToolsetContext))

	// Nonexistent tool => JSON-RPC error, not a result.
	_, out := h.post(t, tok, rpc(1, "tools/call", `{"name":"totally.nonexistent"}`))
	if out["result"] != nil || out["error"] == nil {
		t.Fatalf("nonexistent tool: %v", out)
	}

	before := testutil.ToFloat64(metrics.MCPExecutionErrorSurfaced.WithLabelValues("provider-error"))
	// Existing tool whose execution failed => RESULT with isError true.
	_, out = h.post(t, tok, rpc(2, "tools/call", `{"name":"smackerel_active_topics"}`))
	if out["error"] != nil {
		t.Fatalf("a failed execution must not be a JSON-RPC error: %v", out)
	}
	res := out["result"].(map[string]any)
	if res["isError"] != true {
		t.Fatalf("isError = %v, want true", res["isError"])
	}
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "provider-error") {
		t.Fatalf("cause not preserved in %q", text)
	}
	if res["structuredContent"] != nil {
		t.Fatal("a failure was shaped like a successful retrieval (structuredContent present)")
	}
	if lines := strings.Split(text, "\n"); len(lines) != 4 || !strings.HasPrefix(lines[0], "observed:") {
		t.Fatalf("failure body is not the four-field envelope: %q", text)
	}
	if refusal.ContainsCaptureAck(text) {
		t.Fatal("capture acknowledgement on a failure")
	}
	if got := testutil.ToFloat64(metrics.MCPExecutionErrorSurfaced.WithLabelValues("provider-error")); got != before+1 {
		t.Fatalf("execution_error_surfaced did not increment: %v -> %v", before, got)
	}

	// InputSchemaViolation is the carve-out: a JSON-RPC invalid-params error.
	_, out = h.post(t, tok, rpc(3, "tools/call", `{"name":"smackerel_daily_brief"}`))
	if e, _ := out["error"].(map[string]any); e == nil || int(e["code"].(float64)) != codeInvalidParams || out["result"] != nil {
		t.Fatalf("input-schema-violation: %v", out)
	}
	// A handler that outlives its per-tool timeout is a surfaced timeout.
	_, out = h.post(t, tok, rpc(4, "tools/call", `{"name":"smackerel_server_context"}`))
	res = out["result"].(map[string]any)
	if res["isError"] != true || !strings.Contains(res["content"].([]any)[0].(map[string]any)["text"].(string), "timeout") {
		t.Fatalf("timeout: %v", out)
	}
	// Every call wrote exactly one row, all execution-failed, none "authorized".
	for _, r := range h.audit.rows[1:] {
		if r.Outcome != refusal.ExecutionFailed {
			t.Errorf("row %+v is not execution-failed", r)
		}
	}
	// Malformed JSON-RPC => parse / invalid-request error.
	_, out = h.post(t, tok, `{not json`)
	if e, _ := out["error"].(map[string]any); e == nil || int(e["code"].(float64)) != codeParseError {
		t.Fatalf("malformed: %v", out)
	}
}

// Discovery: an ungranted tool is byte-identical to a nonexistent one, for
// both gate 2 and gate 3, and no row leaks the requested name when it is not
// in the D5 inventory.
func TestMethodNotFound_ByteIdenticalAcrossCases(t *testing.T) {
	h := newHarness(t, func(h *harness) []capability.Descriptor {
		return []capability.Descriptor{
			tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true, okFn),
			tool(h, "smackerel_recall", capability.ToolsetMemoryRead, capability.EgressLocal, true, okFn),
			tool(h, "smackerel_guesthost_context", capability.ToolsetHospitalityRead, capability.EgressLocal, false, okFn),
		}
	})
	tok := h.mint(t, "client-1", mcptest.Local(capability.ToolsetContext, capability.ToolsetHospitalityRead))
	call := func(name string) []byte {
		w, _ := h.post(t, tok, rpc(9, "tools/call", `{"name":"`+name+`"}`))
		return w.Body.Bytes()
	}
	nonexistent := call("totally.nonexistent")
	if !bytes.Equal(call("smackerel_recall"), nonexistent) {
		t.Errorf("gate 2 (ungranted) differs from nonexistent:\n%s\n%s", call("smackerel_recall"), nonexistent)
	}
	if !bytes.Equal(call("smackerel_guesthost_context"), nonexistent) {
		t.Errorf("gate 3 (unavailable) differs from nonexistent")
	}
	if bytes.Contains(nonexistent, []byte("nonexistent")) || bytes.Contains(nonexistent, []byte("recall")) {
		t.Errorf("response echoes the requested name: %s", nonexistent)
	}
	// Ledger: three rows, tokens from the closed seven, and the free-text
	// name is never recorded.
	want := []refusal.Token{refusal.UnauthorizedToolset, refusal.UnauthorizedToolset, refusal.CapabilityUnavailable}
	if len(h.audit.rows) != len(want) {
		t.Fatalf("rows = %d, want exactly %d (one per call)", len(h.audit.rows), len(want))
	}
	for i, r := range h.audit.rows {
		if r.Outcome != want[i] || r.DenialReason != want[i] || !refusal.IsToken(string(r.Outcome)) {
			t.Errorf("row %d = %+v, want token %s", i, r, want[i])
		}
		if strings.Contains(r.Tool, "nonexistent") {
			t.Errorf("attacker-controlled name was ledgered: %+v", r)
		}
	}

	// tools/list is deterministic and credential-scoped.
	w1, _ := h.post(t, tok, rpc(1, "tools/list", ""))
	w2, _ := h.post(t, tok, rpc(1, "tools/list", ""))
	if !bytes.Equal(w1.Body.Bytes(), w2.Body.Bytes()) {
		t.Fatal("tools/list is not byte-identical across calls")
	}
	if strings.Contains(w1.Body.String(), "smackerel_recall") || strings.Contains(w1.Body.String(), "guesthost") {
		t.Fatalf("tools/list leaks an ungranted/unavailable tool: %s", w1.Body.String())
	}
	if !strings.Contains(w1.Body.String(), "smackerel_daily_brief") {
		t.Fatalf("tools/list omits a granted tool: %s", w1.Body.String())
	}
}

// Gate 4: the only gate that emits an envelope, scope-minimized; and the
// handler MUST NOT run (denial precedes dispatch).
func TestEgressDenied_EnvelopeAndNoDispatch(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	tok := h.mint(t, "cli-7", mcptest.Local(capability.ToolsetContext).Remote())
	_, out := h.post(t, tok, rpc(1, "tools/call", `{"name":"smackerel_daily_brief"}`))
	res := out["result"].(map[string]any)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if res["isError"] != true || !strings.HasPrefix(text, "observed:") || !strings.Contains(text, "cli-7") {
		t.Fatalf("egress denial = %v", out)
	}
	if h.calls["smackerel_daily_brief"] != 0 {
		t.Fatal("handler ran for a denied egress class")
	}
	row := h.audit.rows[0]
	if row.Outcome != refusal.UnauthorizedEgressClass || row.EgressClass != capability.EgressRemote {
		t.Fatalf("row = %+v", row)
	}
	// Granted: served, and the row carries egress_class remote-inference.
	// The operator grants remote-inference in the registry; the SAME credential
	// is served on its next request, with no re-issue and no reconnect.
	h.reg.Update("cli-7", func(s *mcptest.ClientSpec) { s.RemoteGranted = true })
	_, out = h.post(t, tok, rpc(2, "tools/call", `{"name":"smackerel_daily_brief"}`))
	if out["result"].(map[string]any)["isError"] != false || h.calls["smackerel_daily_brief"] != 1 {
		t.Fatalf("granted remote call: %v", out)
	}
	if r := h.audit.rows[1]; r.Outcome != refusal.Authorized || r.EgressClass != capability.EgressRemote || r.TraceToken != "strategy_selected" {
		t.Fatalf("row = %+v", r)
	}
}

// R-109-UX17 — a fallback is a SUCCESS with outcome degraded-fallback.
func TestDegradedFallbackIsNotAnError(t *testing.T) {
	h := newHarness(t, func(h *harness) []capability.Descriptor {
		return []capability.Descriptor{tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true,
			func(context.Context, capability.Invocation) (capability.Result, error) {
				return capability.Result{Content: map[string]string{"r": "x"}, TraceToken: "strategy_fallback", FellBack: true}, nil
			})}
	})
	tok := h.mint(t, "c", mcptest.Local(capability.ToolsetContext))
	_, out := h.post(t, tok, rpc(1, "tools/call", `{"name":"smackerel_daily_brief"}`))
	if out["result"].(map[string]any)["isError"] != false {
		t.Fatalf("degraded-fallback rendered as an error: %v", out)
	}
	if h.audit.rows[0].Outcome != refusal.DegradedFallback {
		t.Fatalf("row = %+v", h.audit.rows[0])
	}
}

// A request that cannot be audited is not served (R-109-UX23).
func TestAuditFailureWithholdsTheResponse(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	h.audit.err = errors.New("ledger down")
	tok := h.mint(t, "c", mcptest.Local(capability.ToolsetContext))
	w, out := h.post(t, tok, rpc(1, "tools/call", `{"name":"smackerel_daily_brief"}`))
	if e, _ := out["error"].(map[string]any); e == nil || int(e["code"].(float64)) != codeInternal || out["result"] != nil {
		t.Fatalf("unaudited call was answered: %s", w.Body.String())
	}
}

// The marshal-time detector counts a content_raw key if one ever appears, and
// stays at 0 for the closed projection type.
func TestRawContentDetectorMetric(t *testing.T) {
	before := testutil.ToFloat64(metrics.MCPProjectionRawContentBlocked)
	if _, err := marshalContent([]projection.Artifact{{ArtifactID: "a"}}); err != nil {
		t.Fatal(err)
	}
	if got := testutil.ToFloat64(metrics.MCPProjectionRawContentBlocked); got != before {
		t.Fatalf("closed projection tripped the detector: %v -> %v", before, got)
	}
	if _, err := marshalContent(map[string]string{"content_raw": "leak"}); err != nil {
		t.Fatal(err)
	}
	if got := testutil.ToFloat64(metrics.MCPProjectionRawContentBlocked); got != before+1 {
		t.Fatalf("detector did not fire on a content_raw key: %v -> %v", before, got)
	}
}

func TestNew_RequiresEveryCollaborator(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("empty Config accepted")
	}
}
