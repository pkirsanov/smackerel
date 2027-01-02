//go:build integration

// Spec 109 SCOPE-01 — TP-01-06. The MCP audit ledger against the ephemeral
// test stack's real Postgres: migration 068 applied by db.Migrate, rows
// written by the production audit.Writer, assertions made with SQL on the
// stored rows (not on the writer's return values).
package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/smackerel/smackerel/internal/db"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
	"github.com/smackerel/smackerel/internal/mcp/transport"
	"github.com/smackerel/smackerel/internal/metrics"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

func TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06(t *testing.T) {
	pool := testPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	// Columns are closed at EIGHT, in the spec §11 set.
	rows, err := pool.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_name = 'mcp_audit_ledger'`)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for rows.Next() {
		var c string
		_ = rows.Scan(&c)
		have[c] = true
	}
	rows.Close()
	want := []string{"ts", "client_id", "toolset", "tool", "outcome", "egress_class", "denial_reason", "trace_token"}
	if len(have) != len(want) {
		t.Fatalf("ledger has %d columns %v, want exactly the closed %d", len(have), have, len(want))
	}
	for _, c := range want {
		if !have[c] {
			t.Errorf("ledger column %q missing", c)
		}
	}

	client := "tp0106-" + time.Now().UTC().Format("150405.000000000")
	var n0 int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM agent_traces`).Scan(&n0); err != nil {
		t.Fatalf("agent_traces must exist and be readable: %v", err)
	}

	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	// One row for every disposition token, the egress class a SEPARATE column.
	for _, tk := range refusal.Tokens {
		e := audit.Entry{ClientID: client, Toolset: "context", Tool: "smackerel_daily_brief", Outcome: tk, EgressClass: capability.EgressLocal}
		if tk != refusal.Authorized && tk != refusal.DegradedFallback {
			e.DenialReason = tk
		}
		if err := w.Record(ctx, e); err != nil {
			t.Fatalf("Record(%s): %v", tk, err)
		}
	}
	if err := w.Record(ctx, audit.Entry{ClientID: client, Toolset: "memory-read", Tool: "smackerel_recall", Outcome: refusal.Authorized, EgressClass: capability.EgressRemote, TraceToken: "strategy_selected"}); err != nil {
		t.Fatal(err)
	}

	var total, remote int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE egress_class = 'remote-inference') FROM mcp_audit_ledger WHERE client_id = $1`, client).Scan(&total, &remote); err != nil {
		t.Fatal(err)
	}
	if total != len(refusal.Tokens)+1 || remote != 1 {
		t.Fatalf("rows=%d remote=%d, want %d and 1: exactly one row per invocation, egress_class never folded into outcome", total, remote, len(refusal.Tokens)+1)
	}
	// Every stored outcome / denial_reason is one of the closed seven.
	var offenders int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM mcp_audit_ledger WHERE client_id = $1 AND (outcome NOT IN ('authorized','unauthorized-toolset','unauthorized-egress-class','capability-unavailable','degraded-fallback','refused','execution-failed') OR outcome IN ('local-inference','remote-inference'))`, client).Scan(&offenders); err != nil || offenders != 0 {
		t.Fatalf("offending outcome rows=%d err=%v", offenders, err)
	}

	// DB-level enforcement, independent of the Go writer: a synonym and a
	// folded egress class are refused by the CHECK constraints.
	for name, sqlText := range map[string]string{
		"synonym outcome":   `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class) VALUES (now(), 'x', 'denied', 'local-inference')`,
		"egress in outcome": `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class) VALUES (now(), 'x', 'remote-inference', 'local-inference')`,
		"bad denial_reason": `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class, denial_reason) VALUES (now(), 'x', 'refused', 'local-inference', 'forbidden')`,
		"bad egress_class":  `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class) VALUES (now(), 'x', 'authorized', 'remote')`,
	} {
		if _, err := pool.Exec(ctx, sqlText); err == nil {
			t.Errorf("%s: the ledger accepted an out-of-vocabulary row", name)
		}
	}

	// Append-only: UPDATE, DELETE and TRUNCATE are refused by trigger.
	for name, sqlText := range map[string]string{
		"update":   `UPDATE mcp_audit_ledger SET outcome = 'refused' WHERE client_id = '` + client + `'`,
		"delete":   `DELETE FROM mcp_audit_ledger WHERE client_id = '` + client + `'`,
		"truncate": `TRUNCATE mcp_audit_ledger`,
	} {
		_, err := pool.Exec(ctx, sqlText)
		if err == nil {
			t.Errorf("%s succeeded: the ledger is not append-only", name)
		} else if !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s refused for the wrong reason: %v", name, err)
		}
	}
	var after int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM mcp_audit_ledger WHERE client_id = $1`, client).Scan(&after)
	if after != total {
		t.Fatalf("rows changed after mutation attempts: %d -> %d", total, after)
	}

	// agent_traces is untouched by MCP traffic (R-109-UX23 / design §9.1).
	var n1 int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM agent_traces`).Scan(&n1); err != nil {
		t.Fatal(err)
	}
	if n1 != n0 {
		t.Fatalf("agent_traces row count moved %d -> %d during MCP ledger writes", n0, n1)
	}
}

// countingMemory is a MemorySource that records every call and returns an empty
// result: a call that reaches it is a call that reached the data source.
type countingMemory struct{ recalls atomic.Int32 }

func (c *countingMemory) Recall(context.Context, capability.MemoryQuery) (capability.MemoryResult, error) {
	c.recalls.Add(1)
	return capability.MemoryResult{}, nil
}

func (c *countingMemory) GetArtifact(context.Context, string, routing.SourceFilter) (capability.MemoryResult, error) {
	return capability.MemoryResult{}, nil
}

// mcpBoundsStack is the real transport, verifier, registry store and ledger
// writer over the test Postgres, with a counting data source behind the
// memory-read toolset and every audit-round bound taken from the SST.
type mcpBoundsStack struct {
	srv      *transport.Server
	fx       mcptest.Fixture
	pool     *pgxpool.Pool
	mem      *countingMemory
	maxBytes int
}

func newMCPBoundsStack(t *testing.T, mod func(*transport.Config)) mcpBoundsStack {
	t.Helper()
	pool := testPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}
	fx := mcptest.NewFixture(t, mcpCtxAudience)
	v, err := authz.NewVerifier(fx.VerifyOptions(), mcpCtxAudience, mcpRegistryStore(t, pool))
	if err != nil {
		t.Fatal(err)
	}
	mem := &countingMemory{}
	mm, err := capability.MemoryManifest(capability.MemoryDeps{Memory: mem, RecallLimit: 5, QueryMaxChars: mcpRecallQueryMaxChars(t), ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := capability.Manifest(mm)
	if err != nil {
		t.Fatal(err)
	}
	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	raw, ok := os.LookupEnv("SMACKEREL_MCP_MAX_REQUEST_BYTES")
	if !ok {
		t.Fatal("SMACKEREL_MCP_MAX_REQUEST_BYTES is not set: run via `./smackerel.sh test integration` (no test default exists)")
	}
	maxBytes, err := strconv.Atoi(raw)
	if err != nil || maxBytes <= 0 {
		t.Fatalf("SMACKEREL_MCP_MAX_REQUEST_BYTES = %q", raw)
	}
	cfg := mcpWithSSTBounds(t, transport.Config{Verifier: v, Manifest: func() []capability.Descriptor { return manifest },
		Audit: w, ServerName: "smackerel", ServerVersion: "integration", MaxRequestBytes: int64(maxBytes)})
	if mod != nil {
		mod(&cfg)
	}
	srv, err := transport.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return mcpBoundsStack{srv: srv, fx: fx, pool: pool, mem: mem, maxBytes: maxBytes}
}

func (s mcpBoundsStack) do(t *testing.T, tok, body string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.srv.ServeHTTP(w, r)
	return w
}

func recallBody(id int, query string) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": "smackerel_recall", "arguments": map[string]any{"query": query}}})
	return string(b)
}

func (s mcpBoundsStack) ledgerCount(t *testing.T, client string) int {
	t.Helper()
	var n int
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_audit_ledger WHERE client_id = $1`, client).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TP-01-09 (F-109-AUD-07) — an over-long recall query is refused on the
// invalid-arguments path and NEVER reaches the data source (counting fake); a
// query exactly at mcp.recall_query_max_chars (read from the SST env, not a
// literal) is served; the advertised input schema's maxLength equals the SST
// value. The config-generation half (the three new keys must be declared and
// emitted fail-loud) is internal/config TestMCPSST_* and cmd/core
// TestResolveMCPSettings_FailLoudNoDefault.
func TestMCPBounds_OversizeRecallQueryRefusedBeforeDataSource_TP_01_09(t *testing.T) {
	s := newMCPBoundsStack(t, nil)
	x := strings.ReplaceAll(sfx(), ".", "")
	max := mcpRecallQueryMaxChars(t)
	client, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0109-"+x, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())

	// The generated schema carries the SST bound.
	list := s.do(t, tok, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, nil)
	var lr struct {
		Result struct {
			Tools []struct {
				Name        string         `json:"name"`
				InputSchema map[string]any `json:"inputSchema"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &lr); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tl := range lr.Result.Tools {
		if tl.Name == "smackerel_recall" {
			found = true
			q := tl.InputSchema["properties"].(map[string]any)["query"].(map[string]any)
			if q["maxLength"] != float64(max) {
				t.Fatalf("advertised maxLength = %v, want the SST value %d", q["maxLength"], max)
			}
		}
	}
	if !found {
		t.Fatalf("smackerel_recall not listed: %s", list.Body)
	}

	// At the bound: served, data source reached once.
	at := s.do(t, tok, recallBody(2, strings.Repeat("a", max)), nil)
	if strings.Contains(at.Body.String(), `"error"`) || s.mem.recalls.Load() != 1 {
		t.Fatalf("a query of exactly %d characters was not served (source calls %d): %s", max, s.mem.recalls.Load(), at.Body)
	}
	// One over, and far over: invalid params, data source untouched.
	for _, over := range []string{strings.Repeat("a", max+1), strings.Repeat("\u00e9", max+1), strings.Repeat("a", 200_000)} {
		w := s.do(t, tok, recallBody(3, over), nil)
		var out struct {
			Error *struct {
				Code int `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Error == nil || out.Error.Code != -32602 {
			t.Fatalf("an over-bound query (%d bytes) was not refused as invalid params: %s", len(over), w.Body)
		}
	}
	if n := s.mem.recalls.Load(); n != 1 {
		t.Fatalf("the data source was reached %d times, want exactly 1 (the at-bound call): an over-bound query reached SQL", n)
	}
	_ = client
}

// TP-01-10 (F-109-AUD-07) — the (limit+1)th call in one minute for client A is
// HTTP 429 with Retry-After, writes NO ledger row, moves
// smackerel_mcp_rate_limited_total by one and never reaches the data source;
// client B is unaffected. The limit is the SST value from the test env.
// Adversarial: a limiter keyed globally (B would be refused) or one that writes
// a refusal row (the ledger count would move) fails.
func TestMCPBounds_PerClientRateLimit429NoLedgerRow_TP_01_10(t *testing.T) {
	s := newMCPBoundsStack(t, nil)
	x := strings.ReplaceAll(sfx(), ".", "")
	limit := mcpRateLimitPerClient(t)
	aID, a := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0110-a-"+x, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())
	bID, b := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0110-b-"+x, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())

	for i := 0; i < limit; i++ {
		if w := s.do(t, a, recallBody(i, "within budget"), nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"error"`) {
			t.Fatalf("call %d of %d refused: %d %s", i+1, limit, w.Code, w.Body)
		}
	}
	if got := s.ledgerCount(t, aID); got != limit {
		t.Fatalf("ledger rows for A = %d, want %d", got, limit)
	}
	callsBefore, limitedBefore := s.mem.recalls.Load(), testutil.ToFloat64(metrics.MCPRateLimited)

	w := s.do(t, a, recallBody(99, "over budget"), nil)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("call %d: status %d, want 429: %s", limit+1, w.Code, w.Body)
	}
	if ra, err := strconv.Atoi(w.Header().Get("Retry-After")); err != nil || ra < 1 || ra > 60 {
		t.Fatalf("Retry-After = %q, want 1..60 seconds", w.Header().Get("Retry-After"))
	}
	if got := s.ledgerCount(t, aID); got != limit {
		t.Fatalf("a rate-limited request wrote a ledger row: %d -> %d", limit, got)
	}
	if s.mem.recalls.Load() != callsBefore {
		t.Fatal("a rate-limited request reached the data source")
	}
	if d := testutil.ToFloat64(metrics.MCPRateLimited) - limitedBefore; d != 1 {
		t.Fatalf("smackerel_mcp_rate_limited_total moved by %v, want 1", d)
	}
	if w := s.do(t, b, recallBody(1, "client b"), nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"error"`) {
		t.Fatalf("client B was affected by A's budget: %d %s", w.Code, w.Body)
	}
	if got := s.ledgerCount(t, bID); got != 1 {
		t.Fatalf("ledger rows for B = %d, want 1", got)
	}
}

// TP-01-12 (F-109-AUD-15) — a request with Origin http://evil.example is refused
// with HTTP 403 BEFORE credential work and with no body detail (the same 403 for
// a valid credential and for none, and no ledger row, and no challenge); a
// request with no Origin is unaffected; an origin listed in mcp.allowed_origins
// is accepted. The SST list is empty in the test env (owner-approved [] ), so
// the listed-origin half builds a second server whose allow-list is set
// explicitly in the test.
func TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12(t *testing.T) {
	s := newMCPBoundsStack(t, nil)
	x := strings.ReplaceAll(sfx(), ".", "")
	id, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0112-"+x, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())
	evil := map[string]string{"Origin": "http://evil.example"}
	before := testutil.ToFloat64(metrics.MCPGate1Denied.WithLabelValues("origin"))

	withCred := s.do(t, tok, recallBody(1, "q"), evil)
	noCred := s.do(t, "", recallBody(1, "q"), evil)
	if withCred.Code != http.StatusForbidden || noCred.Code != http.StatusForbidden {
		t.Fatalf("statuses %d / %d, want 403 for both", withCred.Code, noCred.Code)
	}
	if withCred.Body.String() != noCred.Body.String() || withCred.Header().Get("WWW-Authenticate") != "" {
		t.Fatalf("the refusal depends on the credential or carries a challenge: %q vs %q", withCred.Body, noCred.Body)
	}
	if strings.Contains(withCred.Body.String(), "evil") {
		t.Fatalf("the body echoes the origin: %q", withCred.Body)
	}
	if s.mem.recalls.Load() != 0 || s.ledgerCount(t, id) != 0 {
		t.Fatalf("a refused Origin reached the data source (%d) or wrote a ledger row (%d)", s.mem.recalls.Load(), s.ledgerCount(t, id))
	}
	if d := testutil.ToFloat64(metrics.MCPGate1Denied.WithLabelValues("origin")) - before; d != 2 {
		t.Fatalf("gate1_denied{reason=origin} moved by %v, want 2", d)
	}
	if w := s.do(t, tok, recallBody(2, "q"), nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"error"`) {
		t.Fatalf("a request with no Origin was affected: %d %s", w.Code, w.Body)
	}

	listed := newMCPBoundsStack(t, func(c *transport.Config) { c.AllowedOrigins = []string{"https://listed.example"} })
	_, ltok := listed.fx.MintClient(t, mcpProvisioner(listed.pool), "tp0112-l-"+x, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())
	if w := listed.do(t, ltok, recallBody(3, "q"), map[string]string{"Origin": "https://listed.example"}); w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"error"`) {
		t.Fatalf("a listed Origin was refused: %d %s", w.Code, w.Body)
	}
	if w := listed.do(t, ltok, recallBody(4, "q"), map[string]string{"Origin": "https://listed.example.evil.test"}); w.Code != http.StatusForbidden {
		t.Fatalf("a look-alike Origin was accepted: %d", w.Code)
	}
}

// TP-01-15 (F-109-AUD-06) — a body larger than mcp.max_request_bytes (the SST
// value from the test env) is refused with the shape docs/API.md documents
// (HTTP 200, JSON-RPC -32600 Invalid Request, null id), no handler and no data
// source runs and no ledger row is written. The oversize body is a VALID recall
// request padded with trailing whitespace, so removing http.MaxBytesReader lets
// it parse, reach the data source and write a row: that mutation turns this red
// (it survived in the audit).
func TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15(t *testing.T) {
	s := newMCPBoundsStack(t, nil)
	x := strings.ReplaceAll(sfx(), ".", "")
	id, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0115-"+x, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())

	valid := recallBody(1, "oversize probe")
	over := valid + strings.Repeat(" ", s.maxBytes-len(valid)+1)
	if len(over) != s.maxBytes+1 {
		t.Fatalf("test body is %d bytes, want exactly max+1 = %d", len(over), s.maxBytes+1)
	}
	w := s.do(t, tok, over, nil)
	var out struct {
		ID     json.RawMessage `json:"id"`
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("oversize response is not JSON: %v %s", err, w.Body)
	}
	if w.Code != http.StatusOK || out.Error == nil || out.Error.Code != -32600 || string(out.ID) != "null" || out.Result != nil {
		t.Fatalf("oversize response = %d %s, want the documented HTTP 200 + JSON-RPC -32600 with a null id", w.Code, w.Body)
	}
	if s.mem.recalls.Load() != 0 || s.ledgerCount(t, id) != 0 {
		t.Fatalf("an oversize body ran the data source (%d calls) or wrote %d ledger rows", s.mem.recalls.Load(), s.ledgerCount(t, id))
	}
	// Control: the same request exactly at the bound is served.
	at := valid + strings.Repeat(" ", s.maxBytes-len(valid))
	if len(at) != s.maxBytes {
		t.Fatal("control body size")
	}
	if w := s.do(t, tok, at, nil); strings.Contains(w.Body.String(), `"error"`) || s.mem.recalls.Load() != 1 {
		t.Fatalf("a body at the bound was refused (source calls %d): %s", s.mem.recalls.Load(), w.Body)
	}
}
