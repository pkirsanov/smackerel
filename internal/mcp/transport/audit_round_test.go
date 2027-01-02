package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/metrics"
)

// postWith is h.post with extra request headers.
func (h *harness) postWith(t *testing.T, token, body string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.srv.ServeHTTP(w, r)
	return w
}

func gate1Counts() map[string]float64 {
	out := map[string]float64{}
	for _, r := range metrics.MCPGate1DeniedReasons {
		out[r] = testutil.ToFloat64(metrics.MCPGate1Denied.WithLabelValues(r))
	}
	return out
}

// TP-01-11 (F-109-AUD-11) — every refusal before a tool runs increments
// smackerel_mcp_gate1_denied_total exactly once under its own closed reason, and
// writes zero ledger rows. The loop asserts every OTHER reason is unchanged, so
// a counter that lumps reasons together fails.
func TestTP_01_11_Gate1DenialsAreCountedByReasonAndNeverLedgered(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	revokedID, revokedTok := h.fx.MintClient(t, h.reg, "revoked-client", mcptest.Local(capability.ToolsetContext))
	h.reg.Revoke(revokedID)
	goodTok := h.mint(t, "good-client", mcptest.Local(capability.ToolsetContext))
	otherAudTok := h.fx.Mint(t, "someone", "some-other-audience")

	cases := []struct {
		reason string
		do     func() *httptest.ResponseRecorder
		status int
	}{
		{"missing", func() *httptest.ResponseRecorder { return h.postWith(t, "", rpc(1, "ping", ""), nil) }, http.StatusUnauthorized},
		{"wrong-audience", func() *httptest.ResponseRecorder { return h.postWith(t, otherAudTok, rpc(1, "ping", ""), nil) }, http.StatusUnauthorized},
		{"invalid", func() *httptest.ResponseRecorder { return h.postWith(t, "not-a-real-token", rpc(1, "ping", ""), nil) }, http.StatusUnauthorized},
		{"client-not-active", func() *httptest.ResponseRecorder { return h.postWith(t, revokedTok, rpc(1, "ping", ""), nil) }, http.StatusUnauthorized},
		{"origin", func() *httptest.ResponseRecorder {
			return h.postWith(t, goodTok, rpc(1, "ping", ""), map[string]string{"Origin": "http://evil.example"})
		}, http.StatusForbidden},
		{"registry-unavailable", func() *httptest.ResponseRecorder {
			h.reg.SetUnavailable(errors.New("registry down"))
			defer h.reg.SetUnavailable(nil)
			return h.postWith(t, goodTok, rpc(1, "ping", ""), nil)
		}, http.StatusServiceUnavailable},
	}
	if len(cases) != len(metrics.MCPGate1DeniedReasons) {
		t.Fatalf("test covers %d reasons, the closed set has %d", len(cases), len(metrics.MCPGate1DeniedReasons))
	}
	for _, c := range cases {
		before := gate1Counts()
		w := c.do()
		if w.Code != c.status {
			t.Errorf("%s: status %d, want %d", c.reason, w.Code, c.status)
		}
		after := gate1Counts()
		for r, b := range before {
			want := b
			if r == c.reason {
				want = b + 1
			}
			if after[r] != want {
				t.Errorf("%s: counter{reason=%q} moved %v -> %v, want %v", c.reason, r, b, after[r], want)
			}
		}
	}
	if len(h.audit.rows) != 0 {
		t.Fatalf("gate-1 denials wrote %d ledger rows: %+v", len(h.audit.rows), h.audit.rows)
	}
	// Control: an authorized request moves no gate-1 counter.
	before := gate1Counts()
	if w := h.postWith(t, goodTok, rpc(1, "ping", ""), nil); w.Code != http.StatusOK {
		t.Fatalf("control request: %d", w.Code)
	}
	for r, b := range gate1Counts() {
		if b != before[r] {
			t.Errorf("an accepted request moved gate1 counter %q", r)
		}
	}
}

// TP-01-12 (unit half; the integration half runs the same request against the
// stack) — Origin is refused before credential work, with no detail.
func TestTP_01_12_OriginRefusedBeforeCredentialWork(t *testing.T) {
	h := newHarnessCfg(t, contextOnlyManifest, func(c *Config) { c.AllowedOrigins = []string{"https://ok.example"} })
	tok := h.mint(t, "c1", mcptest.Local(capability.ToolsetContext))

	// An unlisted Origin with a VALID credential and with NO credential is the
	// same 403 and the same bytes: the credential was never inspected.
	bad := h.postWith(t, tok, rpc(1, "ping", ""), map[string]string{"Origin": "http://evil.example"})
	noCred := h.postWith(t, "", rpc(1, "ping", ""), map[string]string{"Origin": "http://evil.example"})
	if bad.Code != http.StatusForbidden || noCred.Code != http.StatusForbidden {
		t.Fatalf("statuses %d / %d, want 403", bad.Code, noCred.Code)
	}
	if !bytes.Equal(bad.Body.Bytes(), noCred.Body.Bytes()) || bad.Header().Get("WWW-Authenticate") != "" {
		t.Fatalf("origin refusal depends on the credential or carries a challenge: %q vs %q", bad.Body, noCred.Body)
	}
	if strings.Contains(bad.Body.String(), "evil") || strings.Contains(bad.Body.String(), "ok.example") {
		t.Fatalf("the refusal carries detail: %q", bad.Body)
	}
	// No Origin header: unaffected. Listed Origin: accepted.
	if w := h.postWith(t, tok, rpc(1, "ping", ""), nil); w.Code != http.StatusOK {
		t.Fatalf("no Origin: %d", w.Code)
	}
	if w := h.postWith(t, tok, rpc(1, "ping", ""), map[string]string{"Origin": "https://ok.example"}); w.Code != http.StatusOK {
		t.Fatalf("listed Origin: %d", w.Code)
	}
	// Exact match, not a prefix or substring.
	if w := h.postWith(t, tok, rpc(1, "ping", ""), map[string]string{"Origin": "https://ok.example.evil.test"}); w.Code != http.StatusForbidden {
		t.Fatalf("prefix-lookalike Origin: %d, want 403", w.Code)
	}
	// With the SST list explicitly empty, every Origin is refused.
	h2 := newHarness(t, contextOnlyManifest)
	tok2 := h2.mint(t, "c2", mcptest.Local(capability.ToolsetContext))
	if w := h2.postWith(t, tok2, rpc(1, "ping", ""), map[string]string{"Origin": "https://ok.example"}); w.Code != http.StatusForbidden {
		t.Fatalf("empty allow-list: %d, want 403", w.Code)
	}
}

// F-109-AUD-07 — per-client limit: the (limit+1)th request in a minute is a 429
// with Retry-After, writes no ledger row, and another client is unaffected.
func TestRateLimit_PerClient429NoLedgerRow(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	var mu sync.Mutex
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	advance := func(d time.Duration) { mu.Lock(); now = now.Add(d); mu.Unlock() }
	const limit = 3
	h := newHarnessCfg(t, contextOnlyManifest, func(c *Config) { c.RateLimitPerClientPerMinute = limit; c.Now = clock })
	a := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
	b := h.mint(t, "client-b", mcptest.Local(capability.ToolsetContext))

	for i := 0; i < limit; i++ {
		if w := h.postWith(t, a, rpc(i, "ping", ""), nil); w.Code != http.StatusOK {
			t.Fatalf("request %d of %d refused: %d", i+1, limit, w.Code)
		}
		advance(time.Second)
	}
	rowsBefore := len(h.audit.rows)
	limited := testutil.ToFloat64(metrics.MCPRateLimited)
	w := h.postWith(t, a, rpc(99, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`), nil)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("request %d: %d, want 429", limit+1, w.Code)
	}
	ra := w.Header().Get("Retry-After")
	if ra == "" || ra == "0" {
		t.Fatalf("Retry-After = %q, want a positive number of seconds", ra)
	}
	if secs := time.Duration(mustAtoi(t, ra)) * time.Second; secs > time.Minute {
		t.Fatalf("Retry-After %v exceeds the window", secs)
	}
	if len(h.audit.rows) != rowsBefore {
		t.Fatalf("a rate-limited request wrote a ledger row: %+v", h.audit.rows[rowsBefore:])
	}
	if h.calls["smackerel_daily_brief"] != 0 {
		t.Fatal("a rate-limited request reached a handler")
	}
	if got := testutil.ToFloat64(metrics.MCPRateLimited); got != limited+1 {
		t.Fatalf("smackerel_mcp_rate_limited_total %v -> %v, want +1", limited, got)
	}
	// Adversarial: a limiter keyed globally would refuse client B too.
	if w := h.postWith(t, b, rpc(1, "ping", ""), nil); w.Code != http.StatusOK {
		t.Fatalf("client B was refused (%d): the limit is not per client", w.Code)
	}
	// The window slides: after a minute A is served again.
	advance(time.Minute)
	if w := h.postWith(t, a, rpc(1, "ping", ""), nil); w.Code != http.StatusOK {
		t.Fatalf("after the window: %d", w.Code)
	}
	// An unauthenticated sender is refused at gate 1 and never counted.
	for i := 0; i < limit*3; i++ {
		if w := h.postWith(t, "", rpc(1, "ping", ""), nil); w.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated request %d: %d", i, w.Code)
		}
	}
	if len(h.srv.limiter.hits) != 2 {
		t.Fatalf("limiter tracks %d keys, want exactly the 2 authenticated clients", len(h.srv.limiter.hits))
	}
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			t.Fatalf("not a number: %q", s)
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func TestNew_RequiresRateLimit(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	if _, err := New(Config{Verifier: h.srv.cfg.Verifier, Manifest: h.srv.cfg.Manifest, Audit: h.audit, ServerName: "s", ServerVersion: "v", MaxRequestBytes: 1}); err == nil ||
		!strings.Contains(err.Error(), "mcp.rate_limit_per_client_per_minute") {
		t.Fatalf("a missing rate limit must be a startup error naming the key: %v", err)
	}
	if _, err := New(Config{Verifier: h.srv.cfg.Verifier, Manifest: h.srv.cfg.Manifest, Audit: h.audit, ServerName: "s", ServerVersion: "v",
		MaxRequestBytes: 1, RateLimitPerClientPerMinute: 1, AllowedOrigins: []string{""}}); err == nil {
		t.Fatal("an empty origin entry must be refused")
	}
}

// TP-01-13 (F-109-AUD-04) — the cause of a failed call is logged server-side
// with the client id, tool and trace token, and reaches neither the response nor
// the ledger row.
func TestTP_01_13_FailedCallCauseIsLoggedAndNeverOnTheWire(t *testing.T) {
	const canary = "pq: relation canary_secret_table does not exist (SQLSTATE 42P01)"
	var logBuf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	defer slog.SetDefault(prev)

	failing := func(context.Context, capability.Invocation) (capability.Result, error) {
		return capability.Result{TraceToken: "strategy_selected"}, &capability.OutcomeError{Outcome: agent.OutcomeToolError, Cause: errors.New(canary)}
	}
	h := newHarness(t, func(h *harness) []capability.Descriptor {
		return []capability.Descriptor{tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true, failing)}
	})
	clientID, tok := h.fx.MintClient(t, h.reg, "c1", mcptest.Local(capability.ToolsetContext))
	w, _ := h.post(t, tok, rpc(7, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}

	var recs []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logBuf.String()), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(line), &m) == nil && m["msg"] == "mcp tool call failed" {
			recs = append(recs, m)
		}
	}
	if len(recs) != 1 {
		t.Fatalf("want exactly one failure record, got %d in:\n%s", len(recs), logBuf.String())
	}
	r := recs[0]
	if r["level"] != "ERROR" || r["client_id"] != clientID || r["tool"] != "smackerel_daily_brief" || r["toolset"] != "context" ||
		r["trace_token"] != "strategy_selected" || r["outcome"] != string(agent.OutcomeToolError) {
		t.Fatalf("record lacks client/tool/trace fields: %v", r)
	}
	if !strings.Contains(r["cause"].(string), canary) {
		t.Fatalf("the wrapped cause is not in the record: %v", r)
	}
	if strings.Contains(w.Body.String(), "canary") || strings.Contains(w.Body.String(), "SQLSTATE") {
		t.Fatalf("the cause leaked onto the wire: %s", w.Body)
	}
	for _, row := range h.audit.rows {
		if strings.Contains(strings.ToLower(formatRow(row)), "canary") {
			t.Fatalf("the cause leaked into the ledger row: %+v", row)
		}
	}
	// A handler error that is not an OutcomeError is logged too (timeouts etc).
	logBuf.Reset()
	h2 := newHarness(t, func(h *harness) []capability.Descriptor {
		return []capability.Descriptor{tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true,
			func(context.Context, capability.Invocation) (capability.Result, error) {
				return capability.Result{}, errors.New("plain error canary2")
			})}
	})
	tok2 := h2.mint(t, "c2", mcptest.Local(capability.ToolsetContext))
	w2, _ := h2.post(t, tok2, rpc(1, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`))
	if !strings.Contains(logBuf.String(), "plain error canary2") || strings.Contains(w2.Body.String(), "canary2") {
		t.Fatalf("plain error not logged or leaked: log=%s body=%s", logBuf.String(), w2.Body)
	}
}

func formatRow(e any) string { b, _ := json.Marshal(e); return string(b) }

// OutcomeError.Error() must not carry the cause either.
func TestOutcomeErrorTextOmitsCause(t *testing.T) {
	e := &capability.OutcomeError{Outcome: agent.OutcomeToolError, Cause: errors.New("secret-cause")}
	if strings.Contains(e.Error(), "secret-cause") || !errors.Is(e, e.Cause) {
		t.Fatalf("Error()=%q, Unwrap must expose the cause only to errors.Is", e.Error())
	}
}

var refRe = regexp.MustCompile("(docs/[A-Za-z]+\\.md) \u2014 \"([^\"]+)\"")

// docHeadings returns the set of markdown heading texts of a repo document.
func docHeadings(t *testing.T, rel string) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "#") {
			out[strings.TrimSpace(strings.TrimLeft(line, "#"))] = true
		}
	}
	return out
}

// TP-01-14 (F-109-AUD-05) — every `docs/X.md — "Heading"` reference any MCP
// surface can emit resolves to a real heading. The references are discovered
// from the non-test Go sources under internal/mcp, not listed by hand.
func TestTP_01_14_EveryEmittedReferenceResolvesToARealHeading(t *testing.T) {
	var found [][2]string
	err := filepath.Walk(filepath.Join("..", ".."), func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		for _, m := range refRe.FindAllStringSubmatch(string(raw), -1) {
			found = append(found, [2]string{m[1], m[2]})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, f := range found {
		have[f[0]+" \u2014 \""+f[1]+"\""] = true
		if !docHeadings(t, f[0])[f[1]] {
			t.Errorf("reference %s names heading %q, which does not exist", f[0], f[1])
		}
	}
	// Non-vacuous: the two live references are among those discovered.
	for _, want := range []string{ExecutionFailureReference, authz.EgressReference} {
		if !have[want] {
			t.Errorf("the scan did not discover the live reference %s", want)
		}
	}
	// Adversarial: the string shipped before the fix names no heading.
	if docHeadings(t, "docs/Operations.md")["Read the MCP audit ledger"] {
		t.Fatal("the fixture heading unexpectedly exists: the guard could not have caught the old string")
	}
}

// The rendered envelope carries the resolved reference, end to end.
func TestExecutionFailureEnvelopeCarriesResolvableReference(t *testing.T) {
	h := newHarness(t, func(h *harness) []capability.Descriptor {
		return []capability.Descriptor{tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true,
			func(context.Context, capability.Invocation) (capability.Result, error) {
				return capability.Result{}, &capability.OutcomeError{Outcome: agent.OutcomeToolError}
			})}
	})
	tok := h.mint(t, "c1", mcptest.Local(capability.ToolsetContext))
	_, out := h.post(t, tok, rpc(1, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`))
	text := out["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	m := refRe.FindStringSubmatch(text)
	if m == nil || !docHeadings(t, m[1])[m[2]] {
		t.Fatalf("envelope %q does not carry a reference that resolves", text)
	}
}

// TP-01-15 (unit half) — F-109-AUD-06: a body larger than max_request_bytes is
// refused with the response shape docs/API.md documents (HTTP 200, JSON-RPC
// -32600 Invalid Request with a null id) and no handler runs and no ledger row
// is written. Removing http.MaxBytesReader turns this red.
func TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	tok := h.mint(t, "c1", mcptest.Local(capability.ToolsetContext))
	rows := len(h.audit.rows)
	pad := strings.Repeat("x", int(h.srv.cfg.MaxRequestBytes)+1)
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"smackerel_daily_brief","arguments":{"pad":"` + pad + `"}}}`
	w, out := h.post(t, tok, body)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: the documented shape is HTTP 200 with a JSON-RPC error", w.Code)
	}
	e, _ := out["error"].(map[string]any)
	if e == nil || int(e["code"].(float64)) != codeInvalidRequest || out["id"] != nil || out["result"] != nil {
		t.Fatalf("oversize response: %s", w.Body)
	}
	if h.calls["smackerel_daily_brief"] != 0 || len(h.audit.rows) != rows {
		t.Fatalf("oversize request ran a handler (%d) or wrote a row (%d new)", h.calls["smackerel_daily_brief"], len(h.audit.rows)-rows)
	}
	// Control: a body exactly at the bound is read (the bound is the bound).
	exact := `{"jsonrpc":"2.0","id":2,"method":"ping"}`
	exact += strings.Repeat(" ", int(h.srv.cfg.MaxRequestBytes)-len(exact))
	if w, out := h.post(t, tok, exact); w.Code != http.StatusOK || out["error"] != nil {
		t.Fatalf("a body at the bound was refused: %d %s", w.Code, w.Body)
	}
}

// countingBody records whether the transport read the request body.
type countingBody struct {
	r io.Reader
	n int
}

func (c *countingBody) Read(p []byte) (int, error) { n, err := c.r.Read(p); c.n += n; return n, err }

// F-109-AUD2-02: design 11.3 decides the 429 BEFORE the body is read.
func TestAUD2_02_RateLimitRefusalHappensBeforeTheBodyIsRead(t *testing.T) {
	h := newHarnessCfg(t, contextOnlyManifest, func(c *Config) { c.RateLimitPerClientPerMinute = 1 })
	tok := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
	if w := h.postWith(t, tok, rpc(1, "ping", ""), nil); w.Code != http.StatusOK {
		t.Fatalf("first request: %d", w.Code)
	}
	body := &countingBody{r: strings.NewReader(rpc(2, "ping", ""))}
	r := httptest.NewRequest(http.MethodPost, "/mcp", body)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	h.srv.ServeHTTP(w, r)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: %d, want 429", w.Code)
	}
	if body.n != 0 {
		t.Fatalf("the transport read %d body bytes before refusing with 429", body.n)
	}
	if ct := w.Header().Get("Content-Type"); strings.Contains(ct, "json") {
		t.Fatalf("the 429 body is plain text, got Content-Type %q", ct)
	}
	if !strings.Contains(w.Body.String(), "too many requests") {
		t.Fatalf("429 body = %q", w.Body)
	}
}

// F-109-AUD2-02: Retry-After is a whole number of seconds, never below 1, and
// rounds a sub-second remainder up (never 0, which invites an instant retry).
func TestAUD2_02_RetryAfterIsAtLeastOneSecondAndRoundsUp(t *testing.T) {
	for _, tc := range []struct {
		name   string
		remain time.Duration
		want   string
	}{
		{"one nanosecond left", time.Nanosecond, "1"},
		{"half a second left", 500 * time.Millisecond, "1"},
		{"exactly one second left", time.Second, "1"},
		{"one and a bit seconds left", 1500 * time.Millisecond, "2"},
		{"a full window left", time.Minute, "60"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Unix(1_800_000_000, 0)
			var mu sync.Mutex
			clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
			h := newHarnessCfg(t, contextOnlyManifest, func(c *Config) { c.RateLimitPerClientPerMinute = 1; c.Now = clock })
			tok := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
			if w := h.postWith(t, tok, rpc(1, "ping", ""), nil); w.Code != http.StatusOK {
				t.Fatalf("first request: %d", w.Code)
			}
			mu.Lock()
			now = now.Add(time.Minute - tc.remain)
			mu.Unlock()
			w := h.postWith(t, tok, rpc(2, "ping", ""), nil)
			if w.Code != http.StatusTooManyRequests {
				t.Fatalf("status %d, want 429", w.Code)
			}
			if got := w.Header().Get("Retry-After"); got != tc.want {
				t.Fatalf("Retry-After = %q, want %q", got, tc.want)
			}
		})
	}
}

// F-109-AUD2-03: the client-supplied JSON-RPC id is bounded in the failure log.
func TestAUD2_03_FailureLogBoundsTheClientSuppliedRequestID(t *testing.T) {
	var logBuf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	defer slog.SetDefault(prev)
	failing := func(context.Context, capability.Invocation) (capability.Result, error) {
		return capability.Result{}, &capability.OutcomeError{Outcome: agent.OutcomeToolError, Cause: errors.New("boom")}
	}
	h := newHarnessCfg(t, func(h *harness) []capability.Descriptor {
		return []capability.Descriptor{tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true, failing)}
	}, func(c *Config) { c.MaxRequestBytes = 1 << 20 })
	tok := h.mint(t, "c1", mcptest.Local(capability.ToolsetContext))
	bigID := `"` + strings.Repeat("\u00e9", 200000) + `"`
	body := `{"jsonrpc":"2.0","id":` + bigID + `,"method":"tools/call","params":{"name":"smackerel_daily_brief","arguments":{}}}`
	if w, _ := h.post(t, tok, body); w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var rec map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logBuf.String()), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(line), &m) == nil && m["msg"] == "mcp tool call failed" {
			rec = m
		}
	}
	if rec == nil {
		t.Fatalf("no failure record logged")
	}
	id, _ := rec["request_id"].(string)
	if len(id) == 0 || len(id) > 160 {
		t.Fatalf("logged request_id is %d bytes, want 1..160", len(id))
	}
	// slog repairs invalid UTF-8 into U+FFFD, so a cut inside a character shows
	// up as the replacement rune.
	if !utf8.ValidString(id) || strings.ContainsRune(id, utf8.RuneError) {
		t.Fatalf("truncation split a multibyte character: %q", id)
	}
	if !strings.HasSuffix(id, "...(truncated)") {
		t.Fatalf("a cut id must be marked: %q", id)
	}
	if len(logBuf.String()) > 4096 {
		t.Fatalf("one failure record is %d bytes", len(logBuf.String()))
	}
	// A normal id is logged verbatim.
	logBuf.Reset()
	h.post(t, tok, rpc(7, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`))
	if !strings.Contains(logBuf.String(), `"request_id":"7"`) {
		t.Fatalf("a short id must be logged verbatim: %s", logBuf.String())
	}
}
