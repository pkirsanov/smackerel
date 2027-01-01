//go:build e2e

// Spec 109 SCOPE-05 — TP-05-04 and TP-05-05 against the LIVE disposable stack:
// the real /mcp mount, the real knowledge-graph domain service wired in
// cmd/core, the real Postgres edges/topics/artifacts tables, and REAL
// auth.IssueToken credentials. Graph rows are seeded straight into the stack's
// database.
package mcp_e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/mcp/projection"
)

// scopeLocalityRemote is the operator-declared remote-inference locality scope
// (authz.ScopeLocalityRemote). It is a literal here because the e2e lane
// exercises the wire, not the Go constant.
const scopeLocalityRemote = "mcp:locality-remote-inference"

func seedGraphRows(t *testing.T, pool *pgxpool.Pool, x string) (topic, topicName, art, person string) {
	t.Helper()
	ctx := context.Background()
	topic, topicName = "tp0504-topic-"+x, "Tp0504 Topic "+x
	art, person = "tp0504-art-"+x, "tp0504-person-"+x
	if _, err := pool.Exec(ctx, `INSERT INTO topics (id, name, state, capture_count_30d) VALUES ($1,$2,'active',5)`, topic, topicName); err != nil {
		t.Fatalf("seed topic: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO artifacts (id, artifact_type, title, summary, content_raw, content_hash, source_id, entities, topics, processing_status, created_at, updated_at)
		VALUES ($1,'note','SECRET-TITLE-'||$1,'SECRET-SUMMARY','SECRET-RAW',$2,'e2e-graph-source','{}'::jsonb,'[]'::jsonb,'processed',NOW(),NOW())`,
		art, "hash-"+art); err != nil {
		t.Fatalf("seed artifact: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO people (id, name, email, notes) VALUES ($1,$2,$3,'PRIVATE-NOTE')`, person, "Person "+x, person+"@example.test"); err != nil {
		t.Fatalf("seed person: %v", err)
	}
	for i, e := range [][4]string{{"artifact", art, "topic", topic}, {"topic", topic, "person", person}} {
		if _, err := pool.Exec(ctx, `INSERT INTO edges (id, src_type, src_id, dst_type, dst_id, edge_type, weight) VALUES ($1,$2,$3,$4,$5,'BELONGS_TO',1.0)`,
			"tp0504-edge-"+string(rune('a'+i))+"-"+x, e[0], e[1], e[2], e[3]); err != nil {
			t.Fatalf("seed edge: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM edges WHERE id LIKE $1`, "tp0504-edge-%-"+x)
		_, _ = pool.Exec(ctx, `DELETE FROM artifacts WHERE id = $1`, art)
		_, _ = pool.Exec(ctx, `DELETE FROM people WHERE id = $1`, person)
		_, _ = pool.Exec(ctx, `DELETE FROM topics WHERE id = $1`, topic)
	})
	return topic, topicName, art, person
}

// TP-05-04 — full session on the live stack: initialize -> tools/list ->
// tools/call for both graph tools, with a byte-level scan of every response,
// real graph output carrying lifecycle_state, and exactly one `authorized`
// ledger row per call.
func TestE2E_MCP_GraphReadFullSession_TP_05_04(t *testing.T) {
	l := newLive(t)
	pool := e2ePool(t)
	x := e2eSuffix()
	topic, topicName, art, person := seedGraphRows(t, pool, x)

	client := "tp0504-" + x
	tok := l.mint(t, client, l.audience, "mcp:context", "mcp:graph-read")

	var all [][]byte
	init := l.freshConn(t, tok, rpc(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"e2e","version":"1"}}`))
	all = append(all, init)
	if !bytes.Contains(init, []byte(`"result"`)) {
		t.Fatalf("initialize failed: %s", init)
	}
	list := l.freshConn(t, tok, rpc(2, "tools/list", ""))
	all = append(all, list)
	var parsed struct {
		Result struct {
			Tools []struct {
				Name        string `json:"name"`
				Annotations struct {
					ReadOnly    bool `json:"readOnlyHint"`
					Destructive bool `json:"destructiveHint"`
					Idempotent  bool `json:"idempotentHint"`
					OpenWorld   bool `json:"openWorldHint"`
				} `json:"annotations"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(list, &parsed); err != nil {
		t.Fatalf("tools/list: %v %s", err, list)
	}
	var names []string
	for _, tl := range parsed.Result.Tools {
		names = append(names, tl.Name)
		if strings.HasPrefix(tl.Name, "smackerel_graph_") && (!tl.Annotations.ReadOnly || tl.Annotations.Destructive || tl.Annotations.Idempotent || tl.Annotations.OpenWorld) {
			t.Errorf("%s annotations %+v differ from the D5 row", tl.Name, tl.Annotations)
		}
	}
	if want := "smackerel_active_topics,smackerel_daily_brief,smackerel_server_context,smackerel_graph_neighbors,smackerel_graph_topic"; strings.Join(names, ",") != want {
		t.Fatalf("tools/list = %v, want %s (D5 row order)", names, want)
	}

	nb := l.callTool(t, tok, "smackerel_graph_neighbors", map[string]any{"node_type": "topic", "node_id": topic})
	all = append(all, nb.body)
	node, _ := nb.sc["node"].(map[string]any)
	ns, _ := nb.sc["neighbors"].([]any)
	if nb.isError || nb.sc["found"] != true || node["node_id"] != topic || node["label"] != topicName || node["lifecycle_state"] != "active" || len(ns) != 2 {
		t.Fatalf("neighbours are not the seeded graph: %s", nb.body)
	}
	states := map[string]string{}
	for _, n := range ns {
		nn := n.(map[string]any)["node"].(map[string]any)
		states[nn["node_id"].(string)] = nn["lifecycle_state"].(string)
	}
	if states[art] != "processed" {
		t.Fatalf("artifact neighbour lifecycle_state = %q; states=%v", states[art], states)
	}
	if _, ok := states[person]; !ok {
		t.Fatalf("person neighbour missing: %v", states)
	}
	tp := l.callTool(t, tok, "smackerel_graph_topic", map[string]any{"name": topicName})
	all = append(all, tp.body)
	tt, _ := tp.sc["topic"].(map[string]any)
	arts, _ := tt["artifacts"].([]any)
	if tp.isError || tt["topic_id"] != topic || tt["lifecycle_state"] != "active" || tt["capture_count_30d"] != float64(5) || len(arts) != 1 || arts[0].(map[string]any)["artifact_id"] != art {
		t.Fatalf("topic is not the seeded row: %s", tp.body)
	}
	miss := l.callTool(t, tok, "smackerel_graph_topic", map[string]any{"topic_id": "tp0504-missing-" + x})
	all = append(all, miss.body)
	if miss.isError || miss.sc["found"] != false {
		t.Fatalf("unknown topic: %s", miss.body)
	}
	bad := l.callTool(t, tok, "smackerel_graph_neighbors", map[string]any{"node_type": "planet", "node_id": "x"})
	if bad.rpcErr == nil && !bad.isError {
		t.Fatalf("an unknown node_type must be a schema violation: %s", bad.body)
	}

	for i, b := range all {
		for _, leak := range []string{"content_raw", "external_ref", "SECRET-", "@example.test", "PRIVATE-NOTE"} {
			if bytes.Contains(b, []byte(leak)) {
				t.Fatalf("response %d leaks %q: %s", i, leak, b)
			}
		}
		if projection.ContainsRawContentKey(b) {
			t.Fatalf("response %d carries a content_raw key: %s", i, b)
		}
	}
	authorized := 0
	for _, o := range ledgerRows(t, pool, client) {
		if o == "authorized" {
			authorized++
		}
	}
	if authorized != 3 {
		t.Fatalf("authorized ledger rows = %d, want 3 (neighbours, topic, unknown topic); rows=%v", authorized, ledgerRows(t, pool, client))
	}
	if v := l.rawBlocked(t); v != "0" {
		t.Fatalf("raw_content_blocked_total = %s", v)
	}
}

// TP-05-05 — persistent scenario regression for SCN-109-003 and SCN-109-010
// against the live stack. Fails if the step-up challenge is ever broadened into
// a scope catalogue (any other registered scope name anywhere in the response
// bytes) or emitted on every denial: gate-2/gate-3 denials must keep carrying
// no challenge and no envelope, byte-identical to a never-existing name, or the
// challenge becomes a scope-enumeration oracle.
func TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05(t *testing.T) {
	l := newLive(t)
	pool := e2ePool(t)
	x := e2eSuffix()
	topic, topicName, _, _ := seedGraphRows(t, pool, x)

	// Opt-in stays opt-in: a context-only client never sees the graph tools,
	// and neither does a client holding every other toolset plus the corpus
	// data scope.
	aTok := l.mint(t, "tp0505-a-"+x, l.audience, "mcp:context")
	if b := l.freshConn(t, aTok, rpc(1, "tools/list", "")); bytes.Contains(b, []byte("smackerel_graph_")) {
		t.Fatalf("graph-read became default-on: %s", b)
	}
	cTok := l.mint(t, "tp0505-c-"+x, l.audience, "mcp:context", "mcp:memory-read", "mcp:person-context", "mcp:data-corpus")
	if b := l.freshConn(t, cTok, rpc(1, "tools/list", "")); bytes.Contains(b, []byte("smackerel_graph_")) {
		t.Fatalf("another toolset or the corpus data scope opened graph-read: %s", b)
	}

	// Gate 2: no challenge, no envelope, byte-identical to a never-existing name.
	args := map[string]any{"node_type": "topic", "node_id": topic}
	ab, _ := json.Marshal(args)
	call := func(name string) reply {
		return l.do(t, "POST", aTok, rpc(7, "tools/call", `{"name":"`+name+`","arguments":`+string(ab)+`}`))
	}
	denied, never := call("smackerel_graph_neighbors"), call("totally.nonexistent")
	if !bytes.Equal(denied.body, never.body) || !bytes.Contains(denied.body, []byte(`"code":-32601`)) {
		t.Fatalf("Case A violated (existence oracle):\n%s\n%s", denied.body, never.body)
	}
	for _, r := range []reply{denied, never} {
		if h := r.header.Get("WWW-Authenticate"); h != "" {
			t.Fatalf("gate-2 denial carries a challenge %q", h)
		}
		if bytes.Contains(r.body, []byte("observed:")) || bytes.Contains(r.body, []byte(topicName)) {
			t.Fatalf("gate-2 denial carries an envelope or data: %s", r.body)
		}
	}
	if got := ledgerRows(t, pool, "tp0505-a-"+x); strings.Join(got, ",") != "unauthorized-toolset,unauthorized-toolset" {
		t.Fatalf("gate-2 ledger = %v, want the two denials", got)
	}

	// Gate 4: the tool is legitimately visible (graph-read held) but the client
	// declares remote inference without the operator grant. The challenge names
	// exactly one scope and no other registered scope name appears anywhere.
	g4 := l.mint(t, "tp0505-g4-"+x, l.audience, "mcp:context", "mcp:memory-read", "mcp:person-context", "mcp:graph-read", "mcp:data-corpus", scopeLocalityRemote)
	r4 := l.do(t, "POST", g4, rpc(8, "tools/call", `{"name":"smackerel_graph_neighbors","arguments":`+string(ab)+`}`))
	ch := r4.header.Get("WWW-Authenticate")
	if strings.Count(ch, `scope="`) != 1 || !strings.Contains(ch, `scope="mcp:egress-remote-inference"`) {
		t.Fatalf("gate-4 challenge %q does not name exactly one scope", ch)
	}
	whole := ch + string(r4.body)
	for _, other := range []string{"memory-read", "person-context", "corpus", "hospitality-read", "graph-read", "mcp:context", "mcp:data-"} {
		if strings.Contains(whole, other) {
			t.Fatalf("gate-4 response leaks registered scope name %q: %s", other, whole)
		}
	}
	if !bytes.Contains(r4.body, []byte(`"isError":true`)) || bytes.Contains(r4.body, []byte(topicName)) {
		t.Fatalf("gate-4 body: %s", r4.body)
	}
	if got := ledgerRows(t, pool, "tp0505-g4-"+x); strings.Join(got, ",") != "unauthorized-egress-class" {
		t.Fatalf("gate-4 ledger = %v", got)
	}

	// Granted client: service-backed, varies with the database, one authorized
	// row per call, no raw content.
	pTok := l.mint(t, "tp0505-p-"+x, l.audience, "mcp:context", "mcp:graph-read")
	c := l.callTool(t, pTok, "smackerel_graph_neighbors", args)
	if c.isError || c.sc["found"] != true || bytes.Contains(c.body, []byte("SECRET-")) || bytes.Contains(c.body, []byte("content_raw")) {
		t.Fatalf("granted call: %s", c.body)
	}
	if _, err := pool.Exec(context.Background(), `UPDATE topics SET state = 'hot' WHERE id = $1`, topic); err != nil {
		t.Fatal(err)
	}
	c2 := l.callTool(t, pTok, "smackerel_graph_neighbors", args)
	if n2, _ := c2.sc["node"].(map[string]any); n2["lifecycle_state"] != "hot" {
		t.Fatalf("constant output: %s", c2.body)
	}
	if got := ledgerRows(t, pool, "tp0505-p-"+x); strings.Join(got, ",") != "authorized,authorized" {
		t.Fatalf("granted ledger = %v", got)
	}
	if v := l.rawBlocked(t); v != "0" {
		t.Fatalf("raw_content_blocked_total = %s", v)
	}
}
