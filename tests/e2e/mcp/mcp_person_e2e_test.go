//go:build e2e

// Spec 109 SCOPE-04 — TP-04-04 and TP-04-05 against the LIVE disposable stack:
// the real /mcp mount, the real person/entity domain service wired in
// cmd/core, the real Postgres people and edges tables, and REAL
// auth.IssueToken credentials. Person rows are seeded straight into the
// stack's database.
package mcp_e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/mcp/projection"
)

func seedPerson(t *testing.T, pool *pgxpool.Pool, id, name, org, secret string, interactions int, artifacts ...string) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO people (id, name, organization, email, phone, notes, interaction_count, last_interaction)
		VALUES ($1,$2,$3,$4,'+1-555-0199',$5,$6,'2026-06-01T10:00:00Z')`,
		id, name, org, id+"@example.test", "PRIVATE-NOTE-"+secret, interactions); err != nil {
		t.Fatalf("seed person %s: %v", id, err)
	}
	for i, a := range artifacts {
		if _, err := pool.Exec(ctx, `INSERT INTO edges (id, src_type, src_id, dst_type, dst_id, edge_type) VALUES ($1,'artifact',$2,'person',$3,'mentions')`,
			id+"-edge-"+string(rune('a'+i)), a, id); err != nil {
			t.Fatalf("seed edge: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM edges WHERE dst_type = 'person' AND dst_id = $1`, id)
		_, _ = pool.Exec(ctx, `DELETE FROM people WHERE id = $1`, id)
	})
}

func personKeys(t *testing.T, sc map[string]any) []string {
	t.Helper()
	p, _ := sc["person"].(map[string]any)
	var keys []string
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func closedPersonKeys() []string {
	want := append([]string(nil), projection.PersonClosedFieldSet...)
	sort.Strings(want)
	return want
}

// TP-04-04 — full session on the live stack: initialize -> tools/list ->
// tools/call smackerel_person_context under local-inference, with a byte-level
// scan of every response for raw content and external_ref.
func TestE2E_MCP_PersonContextFullSession_TP_04_04(t *testing.T) {
	l := newLive(t)
	pool := e2ePool(t)
	x := e2eSuffix()
	pid := "tp0404-" + x
	name := "Tp0404 Person " + x
	seedPerson(t, pool, pid, name, "E2E Org", x, 7, "tp0404-art-a-"+x, "tp0404-art-b-"+x, "tp0404-art-c-"+x)

	client := "tp0404-" + x
	tok := l.mint(t, client, l.audience, "mcp:context", "mcp:person-context")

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
		if tl.Name == "smackerel_person_context" && (!tl.Annotations.ReadOnly || tl.Annotations.Destructive || tl.Annotations.OpenWorld) {
			t.Errorf("person tool annotations %+v differ from the D5 row", tl.Annotations)
		}
	}
	if want := "smackerel_active_topics,smackerel_daily_brief,smackerel_server_context,smackerel_person_context"; strings.Join(names, ",") != want {
		t.Fatalf("tools/list = %v, want %s (D5 row order)", names, want)
	}

	c := l.callTool(t, tok, "smackerel_person_context", map[string]any{"person_id": pid})
	all = append(all, c.body)
	if c.isError || c.sc == nil || c.sc["found"] != true {
		t.Fatalf("person call failed: %s", c.body)
	}
	p, _ := c.sc["person"].(map[string]any)
	if p["person_id"] != pid || p["display_name"] != name || p["organization"] != "E2E Org" ||
		p["interaction_count"] != float64(7) || p["artifact_count"] != float64(3) {
		t.Fatalf("not the seeded person: %v", p)
	}
	byName := l.callTool(t, tok, "smackerel_person_context", map[string]any{"name": name})
	all = append(all, byName.body)
	if byName.isError || byName.sc["found"] != true {
		t.Fatalf("lookup by name failed: %s", byName.body)
	}
	miss := l.callTool(t, tok, "smackerel_person_context", map[string]any{"person_id": "tp0404-missing-" + x})
	all = append(all, miss.body)
	if miss.isError || miss.sc["found"] != false {
		t.Fatalf("unknown person: %s", miss.body)
	}
	bad := l.callTool(t, tok, "smackerel_person_context", map[string]any{})
	if bad.rpcErr == nil && !bad.isError {
		t.Fatalf("a call with no selector must be a schema violation: %s", bad.body)
	}

	for i, b := range all {
		for _, leak := range []string{"content_raw", "external_ref", "@example.test", "+1-555", "PRIVATE-NOTE"} {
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
		t.Fatalf("authorized ledger rows = %d, want 3 (found, by-name, unknown); rows=%v", authorized, ledgerRows(t, pool, client))
	}
	if v := l.rawBlocked(t); v != "0" {
		t.Fatalf("raw_content_blocked_total = %s", v)
	}
}

// TP-04-05 — persistent scenario regression for SCN-109-003 (opt-in stays
// opt-in, Case A byte-identical to a nonexistent name) and SCN-109-004
// (service-backed, closed field set, never external_ref). Fails if the toolset
// silently becomes default-on, if the corpus data scope alone opens it, or if a
// parallel open payload appears.
func TestE2E_MCP_PersonContextRegression_TP_04_05(t *testing.T) {
	l := newLive(t)
	pool := e2ePool(t)
	x := e2eSuffix()
	pid := "tp0405-" + x
	seedPerson(t, pool, pid, "Tp0405 Person "+x, "Reg Org", x, 2, "tp0405-art-"+x)

	// Client A: context only. Opt-in means it never sees the tool.
	aTok := l.mint(t, "tp0405-a-"+x, l.audience, "mcp:context")
	aList := l.freshConn(t, aTok, rpc(1, "tools/list", ""))
	if bytes.Contains(aList, []byte("smackerel_person_context")) {
		t.Fatalf("person-context became default-on: %s", aList)
	}
	// The corpus data scope does not open it either (no data scope is the
	// toolset's own term).
	cTok := l.mint(t, "tp0405-c-"+x, l.audience, "mcp:context", "mcp:memory-read", "mcp:data-corpus")
	if bytes.Contains(l.freshConn(t, cTok, rpc(1, "tools/list", "")), []byte("smackerel_person_context")) {
		t.Fatal("the corpus data scope opened person-context")
	}
	denied := l.callTool(t, aTok, "smackerel_person_context", map[string]any{"person_id": pid})
	never := l.callTool(t, aTok, "totally.nonexistent", map[string]any{"person_id": pid})
	if !bytes.Equal(denied.body, never.body) || denied.rpcErr == nil || denied.rpcErr["code"] != float64(-32601) || bytes.Contains(denied.body, []byte("Tp0405")) {
		t.Fatalf("Case A violated (existence oracle):\n%s\n%s", denied.body, never.body)
	}
	if got := ledgerRows(t, pool, "tp0405-a-"+x); strings.Join(got, ",") != "unauthorized-toolset,unauthorized-toolset" {
		t.Fatalf("ungranted ledger = %v", got)
	}

	// Client P: context + person-context, NO data scope. Service-backed, closed.
	pTok := l.mint(t, "tp0405-p-"+x, l.audience, "mcp:context", "mcp:person-context")
	pList := l.freshConn(t, pTok, rpc(1, "tools/list", ""))
	if !bytes.Contains(pList, []byte("smackerel_person_context")) {
		t.Fatalf("granted client does not see the tool: %s", pList)
	}
	c := l.callTool(t, pTok, "smackerel_person_context", map[string]any{"person_id": pid})
	if c.isError || c.sc["found"] != true {
		t.Fatalf("granted call: %s", c.body)
	}
	if got, want := personKeys(t, c.sc), closedPersonKeys(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("person field set %v differs from the closed set %v", got, want)
	}
	if bytes.Contains(c.body, []byte("external_ref")) || bytes.Contains(c.body, []byte("content_raw")) || bytes.Contains(c.body, []byte("PRIVATE-NOTE")) {
		t.Fatalf("forbidden field on the wire: %s", c.body)
	}
	// Varies with the database: move the row, the output follows.
	if _, err := pool.Exec(context.Background(), `UPDATE people SET interaction_count = 99 WHERE id = $1`, pid); err != nil {
		t.Fatal(err)
	}
	c2 := l.callTool(t, pTok, "smackerel_person_context", map[string]any{"person_id": pid})
	if p2, _ := c2.sc["person"].(map[string]any); p2["interaction_count"] != float64(99) {
		t.Fatalf("constant output: %s", c2.body)
	}
	for _, uri := range regexpURIs(c.body) {
		if !projection.MatchesTemplate(uri) || !strings.HasPrefix(uri, "smackerel://person/") {
			t.Errorf("resource_link %q is not a person template", uri)
		}
	}
	if got := ledgerRows(t, pool, "tp0405-p-"+x); strings.Join(got, ",") != "authorized,authorized" {
		t.Fatalf("granted ledger = %v", got)
	}
	if v := l.rawBlocked(t); v != "0" {
		t.Fatalf("raw_content_blocked_total = %s", v)
	}
}

func regexpURIs(b []byte) []string {
	var out []string
	for _, m := range regexp.MustCompile(`"uri":"([^"]+)"`).FindAllSubmatch(b, -1) {
		out = append(out, string(m[1]))
	}
	return out
}
