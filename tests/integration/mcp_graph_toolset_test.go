//go:build integration

// Spec 109 SCOPE-05 — TP-05-03 against the ephemeral test stack's real
// Postgres. The /mcp transport, authorizer, capability manifests (context,
// memory-read, person-context and graph-read all registered, so a catalogue
// leak in the step-up challenge would be detectable), audit writer and the
// production knowledge-graph adapter (internal/mcpdomain.Graph over the edges,
// topics and artifacts tables) are real; credentials are minted by the real
// auth.IssueToken. Assertions compare tool output with rows seeded in (and
// then changed in) the database, and the stored ledger rows, so a
// constant-returning handler cannot pass.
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

	"github.com/smackerel/smackerel/internal/db"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/transport"
	"github.com/smackerel/smackerel/internal/mcpdomain"
)

type mcpGraphStack struct {
	srv  *transport.Server
	fx   mcptest.Fixture
	pool *pgxpool.Pool
}

func newMCPGraphStack(t *testing.T, graphLimit int) mcpGraphStack {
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
	cm, err := capability.ContextManifest(capability.ContextDeps{ActiveTopicsLimit: 3, ToolTimeout: 10 * time.Second,
		ServerName: "smackerel", ServerVersion: "integration"})
	if err != nil {
		t.Fatal(err)
	}
	mm, err := capability.MemoryManifest(capability.MemoryDeps{QueryMaxChars: mcpRecallQueryMaxChars(t), RecallLimit: 3, ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	people, err := mcpdomain.NewPersonSource(pool)
	if err != nil {
		t.Fatal(err)
	}
	pm, err := capability.PersonManifest(capability.PersonDeps{CandidateLimit: 5, People: people, ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	graph, err := mcpdomain.NewGraphSource(pool)
	if err != nil {
		t.Fatal(err)
	}
	gm, err := capability.GraphManifest(capability.GraphDeps{Graph: graph, GraphLimit: graphLimit, ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := capability.Manifest(cm, mm, pm, gm)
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
	return mcpGraphStack{srv: srv, fx: fx, pool: pool}
}

func (s mcpGraphStack) post(t *testing.T, tok, body string) (*httptest.ResponseRecorder, []byte) {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+tok)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.srv.ServeHTTP(w, r)
	return w, w.Body.Bytes()
}

func (s mcpGraphStack) call(t *testing.T, tok string, id int, tool string, args map[string]any) (map[string]any, []byte) {
	t.Helper()
	ab, _ := json.Marshal(args)
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": tool, "arguments": json.RawMessage(ab)}})
	_, raw := s.post(t, tok, string(body))
	var out struct {
		Result struct {
			IsError           bool           `json:"isError"`
			StructuredContent map[string]any `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.Result.IsError || out.Result.StructuredContent == nil {
		t.Fatalf("not a successful structured tool result: err=%v body=%s", err, raw)
	}
	return out.Result.StructuredContent, raw
}

func (s mcpGraphStack) outcomes(t *testing.T, client string) []string {
	t.Helper()
	rows, err := s.pool.Query(context.Background(), `SELECT outcome FROM mcp_audit_ledger WHERE client_id = $1 ORDER BY ts`, client)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var o string
		_ = rows.Scan(&o)
		out = append(out, o)
	}
	return out
}

// denialReasons returns the denial_reason column (nil for NULL) for a client, in ts order.
func (s mcpGraphStack) denialReasons(t *testing.T, client string) []*string {
	t.Helper()
	rows, err := s.pool.Query(context.Background(), `SELECT denial_reason FROM mcp_audit_ledger WHERE client_id = $1 ORDER BY ts`, client)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []*string
	for rows.Next() {
		var d *string
		if err := rows.Scan(&d); err != nil {
			t.Fatal(err)
		}
		out = append(out, d)
	}
	return out
}

// seedGraph inserts one topic, two artifacts in different sources (with
// distinctive titles that must never reach the wire), one person, and the edges
// joining them. It returns the ids.
func seedGraph(t *testing.T, pool *pgxpool.Pool, x string) (topic, topicName, artA, artB, person string) {
	t.Helper()
	ctx := context.Background()
	topic, topicName = "tp0503-topic-"+x, "Tp0503 Topic "+x
	artA, artB, person = "tp0503-arta-"+x, "tp0503-artb-"+x, "tp0503-person-"+x
	if _, err := pool.Exec(ctx, `INSERT INTO topics (id, name, state, capture_count_30d) VALUES ($1,$2,'active',3)`, topic, topicName); err != nil {
		t.Fatalf("seed topic: %v", err)
	}
	for _, a := range []struct{ id, src string }{{artA, "tp0503-src-a-" + x}, {artB, "tp0503-src-b-" + x}} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO artifacts (id, artifact_type, title, summary, content_raw, content_hash, source_id, entities, topics, processing_status, created_at, updated_at)
			VALUES ($1,'note','SECRET-TITLE-'||$1,'SECRET-SUMMARY','SECRET-RAW',$2,$3,'{}'::jsonb,'[]'::jsonb,'processed',NOW(),NOW())`,
			a.id, "hash-"+a.id, a.src); err != nil {
			t.Fatalf("seed artifact: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO people (id, name, email, notes) VALUES ($1,$2,$3,'PRIVATE-NOTE')`,
		person, "Person Tp0503 "+x, person+"@example.test"); err != nil {
		t.Fatalf("seed person: %v", err)
	}
	for i, e := range [][4]string{
		{"artifact", artA, "topic", topic}, {"artifact", artB, "topic", topic}, {"topic", topic, "person", person},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO edges (id, src_type, src_id, dst_type, dst_id, edge_type, weight) VALUES ($1,$2,$3,$4,$5,'BELONGS_TO',0.5)`,
			"tp0503-edge-"+string(rune('a'+i))+"-"+x, e[0], e[1], e[2], e[3]); err != nil {
			t.Fatalf("seed edge: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM edges WHERE id LIKE $1`, "tp0503-edge-%-"+x)
		_, _ = pool.Exec(ctx, `DELETE FROM artifacts WHERE id = ANY($1)`, []string{artA, artB})
		_, _ = pool.Exec(ctx, `DELETE FROM people WHERE id = $1`, person)
		_, _ = pool.Exec(ctx, `DELETE FROM topics WHERE id = $1`, topic)
	})
	return topic, topicName, artA, artB, person
}

// TP-05-03 — (1) a granted client receives real knowledge-graph output that
// follows the database, carries lifecycle_state, and exposes artifacts as
// references only; (2) a gate-4 denial on a graph tool the credential holds
// returns a WWW-Authenticate naming EXACTLY ONE scope, with a full-catalogue
// byte scan over header and body; (3) gate-2 and gate-3 style denials return
// no challenge and are byte-identical to a never-existing name.
func TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03(t *testing.T) {
	s := newMCPGraphStack(t, 10)
	x := strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "")
	topic, topicName, artA, artB, person := seedGraph(t, s.pool, x)

	client := "tp0503-g-" + x
	client, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), client, mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead))

	nb, raw1 := s.call(t, tok, 1, "smackerel_graph_neighbors", map[string]any{"node_type": "topic", "node_id": topic})
	node, _ := nb["node"].(map[string]any)
	if nb["found"] != true || node["node_id"] != topic || node["label"] != topicName || node["lifecycle_state"] != "active" || nb["truncated"] != false {
		t.Fatalf("topic node is not the seeded row: %v", nb)
	}
	ns, _ := nb["neighbors"].([]any)
	if len(ns) != 3 {
		t.Fatalf("topic has %d neighbours, want 3 (two artifacts in, one person out): %v", len(ns), ns)
	}
	seen := map[string]string{}
	for _, n := range ns {
		m := n.(map[string]any)
		nn := m["node"].(map[string]any)
		seen[nn["node_id"].(string)] = m["direction"].(string) + "/" + nn["node_type"].(string) + "/" + nn["lifecycle_state"].(string)
		if m["edge_type"] != "BELONGS_TO" || m["weight"] != 0.5 {
			t.Fatalf("edge is not the seeded one: %v", m)
		}
	}
	if seen[artA] != "in/artifact/processed" || seen[artB] != "in/artifact/processed" || seen[person] != "out/person/" {
		t.Fatalf("neighbours = %v", seen)
	}

	// The tool follows the database, not a constant.
	if _, err := s.pool.Exec(context.Background(), `UPDATE topics SET state = 'hot' WHERE id = $1`, topic); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(context.Background(), `UPDATE artifacts SET processing_status = 'archived' WHERE id = $1`, artA); err != nil {
		t.Fatal(err)
	}
	nb2, raw2 := s.call(t, tok, 2, "smackerel_graph_neighbors", map[string]any{"node_type": "topic", "node_id": topic})
	if n2, _ := nb2["node"].(map[string]any); n2["lifecycle_state"] != "hot" {
		t.Fatalf("lifecycle_state did not follow the database: %v", nb2)
	}
	if !strings.Contains(string(raw2), `"lifecycle_state":"archived"`) {
		t.Fatalf("neighbour lifecycle did not follow the database: %s", raw2)
	}

	// graph_topic, by case-insensitive exact name, with linked artifact refs.
	tp, raw3 := s.call(t, tok, 3, "smackerel_graph_topic", map[string]any{"name": strings.ToUpper(topicName)})
	tt, _ := tp["topic"].(map[string]any)
	arts, _ := tt["artifacts"].([]any)
	if tp["found"] != true || tt["topic_id"] != topic || tt["lifecycle_state"] != "hot" || tt["capture_count_30d"] != float64(3) || len(arts) != 2 {
		t.Fatalf("topic is not the seeded row: %v", tp)
	}
	miss, _ := s.call(t, tok, 4, "smackerel_graph_topic", map[string]any{"topic_id": "tp0503-missing-" + x})
	if miss["found"] != false {
		t.Fatalf("unknown topic: %v", miss)
	}

	// A source-restricted credential sees only its source's artifact (SQL-level
	// predicate); an excluded artifact is not a neighbour at all.
	_, rtok := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0503-r-"+x, mcptest.Local(capability.ToolsetGraphRead).OnlySources("tp0503-src-b-"+x))
	rt, _ := s.call(t, rtok, 5, "smackerel_graph_topic", map[string]any{"topic_id": topic})
	ra, _ := rt["topic"].(map[string]any)["artifacts"].([]any)
	if len(ra) != 1 || ra[0].(map[string]any)["artifact_id"] != artB {
		t.Fatalf("source-restricted topic artifacts = %v, want only %s", ra, artB)
	}
	excluded, _ := s.call(t, rtok, 6, "smackerel_graph_neighbors", map[string]any{"node_type": "artifact", "node_id": artA})
	if excluded["found"] != false {
		t.Fatalf("an artifact outside the allow-list must be indistinguishable from a missing one: %v", excluded)
	}

	// No content, title, summary, raw, contact detail or note ever crosses.
	for i, b := range [][]byte{raw1, raw2, raw3} {
		for _, leak := range []string{"SECRET-TITLE", "SECRET-SUMMARY", "SECRET-RAW", "@example.test", "PRIVATE-NOTE", "content_raw", "external_ref"} {
			if strings.Contains(string(b), leak) {
				t.Fatalf("response %d leaks %q: %s", i, leak, b)
			}
		}
	}

	// Truncation is reported, not silent.
	small := newMCPGraphStack(t, 1)
	_, stok := small.fx.MintClient(t, mcpProvisioner(small.pool), "tp0503-s-"+x, mcptest.Local(capability.ToolsetGraphRead))
	tr, _ := small.call(t, stok, 1, "smackerel_graph_neighbors", map[string]any{"node_type": "topic", "node_id": topic})
	if ns, _ := tr["neighbors"].([]any); len(ns) != 1 || tr["truncated"] != true {
		t.Fatalf("limit 1 over 3 neighbours: %v", tr)
	}

	if got := s.outcomes(t, client); len(got) != 4 || strings.Join(got, ",") != "authorized,authorized,authorized,authorized" {
		t.Fatalf("ledger = %v, want four authorized rows", got)
	}

	// Gate 4: graph-read held, declared remote, no remote grant.
	g4client := "tp0503-g4-" + x
	g4client, g4 := s.fx.MintClient(t, mcpProvisioner(s.pool), g4client, mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead).Remote())
	ab, _ := json.Marshal(map[string]any{"node_type": "topic", "node_id": topic})
	callBody := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"smackerel_graph_neighbors","arguments":` + string(ab) + `}}`
	w4, b4 := s.post(t, g4, callBody)
	ch := w4.Header().Get("WWW-Authenticate")
	if strings.Count(ch, `scope="`) != 1 || !strings.Contains(ch, `scope="`+authz.ScopeEgressRemoteGrant+`"`) {
		t.Fatalf("gate-4 challenge %q does not name exactly one scope", ch)
	}
	whole := ch + string(b4)
	for _, other := range []string{"memory-read", "person-context", "corpus", "hospitality-read", "graph-read", "mcp:context"} {
		if strings.Contains(whole, other) {
			t.Fatalf("gate-4 response leaks registered scope name %q: %s", other, whole)
		}
	}
	if !strings.Contains(string(b4), `"isError":true`) || strings.Contains(string(b4), topicName) {
		t.Fatalf("gate-4 body: %s", b4)
	}
	if o := s.outcomes(t, g4client); len(o) != 1 || o[0] != "unauthorized-egress-class" {
		t.Fatalf("gate-4 ledger = %v", o)
	}

	// Gate 2: context-only. No challenge, no envelope, identical to a ghost name.
	other := "tp0503-ctx-" + x
	other, otok := s.fx.MintClient(t, mcpProvisioner(s.pool), other, mcptest.Local(capability.ToolsetContext))
	wa, ra2 := s.post(t, otok, callBody)
	wb, rb := s.post(t, otok, strings.Replace(callBody, "smackerel_graph_neighbors", "totally.nonexistent", 1))
	if string(ra2) != string(rb) || !strings.Contains(string(ra2), `"code":-32601`) || wa.Header().Get("WWW-Authenticate") != "" || wb.Header().Get("WWW-Authenticate") != "" {
		t.Fatalf("gate-2 denial is not Case A: header=%q\n%s\n%s", wa.Header().Get("WWW-Authenticate"), ra2, rb)
	}
	if o := s.outcomes(t, other); len(o) != 2 || o[0] != "unauthorized-toolset" || o[1] != "unauthorized-toolset" {
		t.Fatalf("gate-2 ledger = %v", o)
	}
	// TP-05-06: the denial_reason column is non-null and carries the same closed token.
	if d := s.denialReasons(t, other); len(d) != 2 || d[0] == nil || d[1] == nil || *d[0] != "unauthorized-toolset" || *d[1] != "unauthorized-toolset" {
		t.Fatalf("gate-2 ledger denial_reason = %v, want two non-null unauthorized-toolset", d)
	}
}

// TP-05-07 (F-109-AUD-03) — a topic linked to artifacts in sources S and T. A
// client restricted to S gets capture_count_30d as JSON null with
// aggregates_withheld true and only S's artifact; an unrestricted client gets
// the stored value (3) and both artifacts, so the test cannot pass by always
// withholding.
func TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07(t *testing.T) {
	s := newMCPGraphStack(t, 10)
	x := strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "")
	topic, _, _, artB, _ := seedGraph(t, s.pool, x)

	_, free := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0507-free-"+x, mcptest.Local(capability.ToolsetGraphRead))
	_, onlyB := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0507-b-"+x, mcptest.Local(capability.ToolsetGraphRead).OnlySources("tp0503-src-b-"+x))

	fullOut, _ := s.call(t, free, 1, "smackerel_graph_topic", map[string]any{"topic_id": topic})
	ft := fullOut["topic"].(map[string]any)
	if ft["capture_count_30d"] != float64(3) || ft["aggregates_withheld"] != false || len(ft["artifacts"].([]any)) != 2 {
		t.Fatalf("unrestricted topic lost its stored count or artifacts: %v", ft)
	}
	rOut, raw := s.call(t, onlyB, 2, "smackerel_graph_topic", map[string]any{"topic_id": topic})
	rt := rOut["topic"].(map[string]any)
	if v, present := rt["capture_count_30d"]; !present || v != nil {
		t.Fatalf("restricted capture_count_30d = %v (present=%v), want JSON null: %s", v, present, raw)
	}
	if rt["aggregates_withheld"] != true {
		t.Fatalf("aggregates_withheld = %v, want true", rt["aggregates_withheld"])
	}
	arts := rt["artifacts"].([]any)
	if len(arts) != 1 || arts[0].(map[string]any)["artifact_id"] != artB {
		t.Fatalf("restricted artifacts = %v, want only %s", arts, artB)
	}
}
