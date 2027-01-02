//go:build integration

// Spec 109 SCOPE-02 — TP-02-04 and TP-02-05 against the ephemeral test stack's
// real Postgres. The /mcp transport, authorizer, capability manifest, audit
// writer and the production domain adapters (internal/mcpdomain over
// internal/digest and internal/topics) are all real; credentials are minted by
// the real auth.IssueToken. Assertions are made on the stored ledger rows with
// SQL, and on tool output compared with rows seeded in (and then changed in)
// the database — so a constant-returning handler cannot pass.
package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/db"
	"github.com/smackerel/smackerel/internal/digest"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/transport"
	"github.com/smackerel/smackerel/internal/mcpdomain"
	"github.com/smackerel/smackerel/internal/topics"
)

const mcpCtxAudience auth.Audience = "smackerel-mcp-integration"

type mcpCtxStack struct {
	srv  *transport.Server
	fx   mcptest.Fixture
	pool *pgxpool.Pool
}

func newMCPCtxStack(t *testing.T) mcpCtxStack {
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
	src := mcpdomain.NewSources(&digest.Generator{Pool: pool}, topics.NewLifecycle(pool))
	if src.Briefs == nil || src.Topics == nil {
		t.Fatal("production adapters were not wired from the real services")
	}
	manifest, err := capability.ContextManifest(capability.ContextDeps{
		Briefs: src.Briefs, Topics: src.Topics, ActiveTopicsLimit: 3, ToolTimeout: 10 * time.Second,
		ServerName: "smackerel", ServerVersion: "integration",
	})
	if err != nil {
		t.Fatal(err)
	}
	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := transport.New(mcpWithSSTBounds(t, transport.Config{Verifier: v, Manifest: func() []capability.Descriptor { return manifest },
		Audit: w, ServerName: "smackerel", ServerVersion: "integration", MaxRequestBytes: 1 << 16}))
	if err != nil {
		t.Fatal(err)
	}
	return mcpCtxStack{srv: srv, fx: fx, pool: pool}
}

func (s mcpCtxStack) call(t *testing.T, tok string, id int, name string) []byte {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": map[string]any{}}})
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(string(body)))
	r.Header.Set("Authorization", "Bearer "+tok)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.srv.ServeHTTP(w, r)
	return w.Body.Bytes()
}

func (s mcpCtxStack) structured(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var out struct {
		Result struct {
			IsError           bool           `json:"isError"`
			StructuredContent map[string]any `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.Result.IsError || out.Result.StructuredContent == nil {
		t.Fatalf("not a successful structured tool result: err=%v body=%s", err, raw)
	}
	return out.Result.StructuredContent
}

func (s mcpCtxStack) ledger(t *testing.T, client string) (n int, outcomes []string) {
	t.Helper()
	rows, err := s.pool.Query(context.Background(), `SELECT outcome FROM mcp_audit_ledger WHERE client_id = $1 ORDER BY ts`, client)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var o string
		_ = rows.Scan(&o)
		outcomes = append(outcomes, o)
	}
	return len(outcomes), outcomes
}

// TP-02-05 — real synthesis / lifecycle output, not a constant, and exactly
// one `authorized` ledger row per call.
func TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05(t *testing.T) {
	s := newMCPCtxStack(t)
	ctx := context.Background()
	suffix := time.Now().UTC().Format("150405.000000000")

	// A digest dated far ahead of any real one, so it is "the latest".
	const day = "2099-12-31"
	if _, err := s.pool.Exec(ctx, `DELETE FROM digests WHERE digest_date = $1`, day); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO digests (id, digest_date, digest_text, word_count, model_used, is_quiet) VALUES ($1, $2, $3, 3, 'tp-02-05', false)`,
		"tp0205-"+suffix, day, "tp0205 brief one "+suffix); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = s.pool.Exec(ctx, `DELETE FROM digests WHERE digest_date = $1`, day) })

	hot, active := "tp0205-hot-"+suffix, "tp0205-active-"+suffix
	for _, tp := range []struct {
		id, name, state string
		momentum        float64
		n30             int
	}{
		// topics.momentum_score is a 4-byte REAL (24-bit mantissa): 1e9 and
		// 1e9-1 collapse to the same float, so the fixtures are spaced far
		// beyond float32 resolution and the ordering is deterministic.
		{"tp0205-h-" + suffix, hot, "hot", 1e9, 41},
		{"tp0205-a-" + suffix, active, "active", 9e8, 17},
		{"tp0205-d-" + suffix, "tp0205-dormant-" + suffix, "dormant", 1.1e9, 99}, // highest momentum but NOT active
	} {
		if _, err := s.pool.Exec(ctx, `INSERT INTO topics (id, name, state, momentum_score, capture_count_30d) VALUES ($1,$2,$3,$4,$5)`,
			tp.id, tp.name, tp.state, tp.momentum, tp.n30); err != nil {
			t.Fatal(err)
		}
		id := tp.id
		t.Cleanup(func() { _, _ = s.pool.Exec(ctx, `DELETE FROM topics WHERE id = $1`, id) })
	}

	client := "tp0205-" + suffix
	client, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), client, mcptest.Local(capability.ToolsetContext))

	b1 := s.structured(t, s.call(t, tok, 1, "smackerel_daily_brief"))
	if b1["has_brief"] != true || b1["text"] != "tp0205 brief one "+suffix || b1["date"] != day {
		t.Fatalf("daily brief is not the stored digest: %v", b1)
	}
	// Change the stored row: the tool output must follow (not a constant).
	if _, err := s.pool.Exec(ctx, `UPDATE digests SET digest_text = $2 WHERE digest_date = $1`, day, "tp0205 brief two "+suffix); err != nil {
		t.Fatal(err)
	}
	if b2 := s.structured(t, s.call(t, tok, 2, "smackerel_daily_brief")); b2["text"] != "tp0205 brief two "+suffix {
		t.Fatalf("daily brief did not follow the database: %v", b2)
	}

	tp := s.structured(t, s.call(t, tok, 3, "smackerel_active_topics"))
	list, _ := tp["topics"].([]any)
	if len(list) == 0 || len(list) > 3 {
		t.Fatalf("topics = %v; want 1..3 rows (the configured bound is 3)", tp["topics"])
	}
	first, _ := list[0].(map[string]any)
	if first["name"] != hot || first["lifecycle_state"] != "hot" || first["capture_count_30d"] != float64(41) {
		t.Fatalf("highest-momentum ACTIVE topic should lead: %v", list)
	}
	for _, e := range list {
		if m := e.(map[string]any); strings.HasPrefix(m["name"].(string), "tp0205-dormant-") {
			t.Fatalf("a dormant topic was served as active: %v", m)
		}
	}
	// Move the topic out of the active states: it must disappear.
	if _, err := s.pool.Exec(ctx, `UPDATE topics SET state = 'dormant' WHERE name = $1`, hot); err != nil {
		t.Fatal(err)
	}
	tp2 := s.structured(t, s.call(t, tok, 4, "smackerel_active_topics"))
	if l2, _ := tp2["topics"].([]any); len(l2) == 0 || l2[0].(map[string]any)["name"] != active {
		t.Fatalf("lifecycle change not reflected: %v", tp2["topics"])
	}

	n, outcomes := s.ledger(t, client)
	if n != 4 {
		t.Fatalf("ledger has %d rows for 4 calls, want exactly one per call: %v", n, outcomes)
	}
	for _, o := range outcomes {
		if o != "authorized" {
			t.Fatalf("ledger outcome %q, want authorized: %v", o, outcomes)
		}
	}
}

// TP-02-04 — an ungranted-but-real name and a never-existed name produce
// byte-identical method-not-found responses (R-109-UX12), and both are still
// audited.
func TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04(t *testing.T) {
	s := newMCPCtxStack(t)
	suffix := time.Now().UTC().Format("150405.000000000")
	client := "tp0204-" + suffix
	client, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), client, mcptest.Local(capability.ToolsetContext)) // client A: context only

	ungranted := s.call(t, tok, 9, "smackerel_recall") // a real D5 name, memory-read not granted
	nonexistent := s.call(t, tok, 9, "totally.nonexistent")
	if string(ungranted) != string(nonexistent) {
		t.Fatalf("responses differ (existence oracle):\n%s\n%s", ungranted, nonexistent)
	}
	if !strings.Contains(string(ungranted), `"code":-32601`) || strings.Contains(strings.ToLower(string(ungranted)), "unauthor") {
		t.Fatalf("not a bare method-not-found: %s", ungranted)
	}
	n, outcomes := s.ledger(t, client)
	if n != 2 {
		t.Fatalf("ledger rows = %d, want 2 (one per refused call): %v", n, outcomes)
	}
	for _, o := range outcomes {
		if o != "unauthorized-toolset" {
			t.Fatalf("ledger outcome %q, want unauthorized-toolset", o)
		}
	}
}

// toolNames returns the names in a tools/list response.
func (s mcpCtxStack) toolNames(t *testing.T, tok string) map[string]bool {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+tok)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.srv.ServeHTTP(w, r)
	var out struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("tools/list: %v %s", err, w.Body)
	}
	names := map[string]bool{}
	for _, tl := range out.Result.Tools {
		names[tl.Name] = true
	}
	return names
}

// TP-02-08 (F-109-AUD-03) — clients restricted to a source (one holding the
// source with artifacts, one holding a source that matches nothing) are offered
// neither smackerel_daily_brief nor smackerel_active_topics; a direct call is
// byte-identical to a call of a name that never existed, carries no challenge,
// and is ledgered as a closed-vocabulary unauthorized-toolset denial; the
// unrestricted client still sees and is served both. Mutation: dropping the
// DerivedAcrossSources predicate from Gate2 turns the restricted half red.
func TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08(t *testing.T) {
	s := newMCPCtxStack(t)
	x := strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "")
	_, free := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0208-free-"+x, mcptest.Local(capability.ToolsetContext))
	rid1, r1 := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0208-s-"+x, mcptest.Local(capability.ToolsetContext).OnlySources("tp0208-src-"+x))
	rid2, r2 := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0208-empty-"+x, mcptest.Local(capability.ToolsetContext).OnlySources("tp0208-no-such-source-"+x))

	fl := s.toolNames(t, free)
	if !fl["smackerel_daily_brief"] || !fl["smackerel_active_topics"] || !fl["smackerel_server_context"] {
		t.Fatalf("the unrestricted client must still see all context tools: %v", fl)
	}
	s.structured(t, s.call(t, free, 1, "smackerel_daily_brief"))
	s.structured(t, s.call(t, free, 2, "smackerel_active_topics"))

	for name, c := range map[string]struct{ id, tok string }{"restricted": {rid1, r1}, "restricted to a source matching nothing": {rid2, r2}} {
		l := s.toolNames(t, c.tok)
		if l["smackerel_daily_brief"] || l["smackerel_active_topics"] {
			t.Errorf("%s: tools/list offers a derived tool: %v", name, l)
		}
		if !l["smackerel_server_context"] {
			t.Errorf("%s: server_context must remain offered (it is not a derived aggregate): %v", name, l)
		}
		for i, tool := range []string{"smackerel_daily_brief", "smackerel_active_topics"} {
			direct := s.call(t, c.tok, 10+i, tool)
			ghost := s.call(t, c.tok, 10+i, "totally.nonexistent.tp0208")
			if string(direct) != string(ghost) {
				t.Errorf("%s calling %s is distinguishable from a nonexistent tool:\n%s\n%s", name, tool, direct, ghost)
			}
			if !strings.Contains(string(direct), `"code":-32601`) || strings.Contains(string(direct), "result") {
				t.Errorf("%s calling %s: not a bare method-not-found: %s", name, tool, direct)
			}
		}
		// Ledger: each refusal is one closed-vocabulary row (outcome and
		// denial_reason both unauthorized-toolset), the same as an ungranted
		// toolset, and nothing in the row distinguishes a derived tool from a
		// never-granted one.
		rows, err := s.pool.Query(context.Background(), `SELECT outcome, denial_reason FROM mcp_audit_ledger WHERE client_id = $1 ORDER BY ts`, c.id)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for rows.Next() {
			var o string
			var d *string
			_ = rows.Scan(&o, &d)
			n++
			if o != "unauthorized-toolset" || d == nil || *d != "unauthorized-toolset" {
				t.Errorf("%s: ledger row outcome=%q denial_reason=%v, want unauthorized-toolset in both", name, o, d)
			}
		}
		rows.Close()
		if n != 4 {
			t.Errorf("%s: %d ledger rows, want 4 (two direct calls, two ghost calls)", name, n)
		}
	}
}
