//go:build integration

// Spec 109 SCOPE-04 — TP-04-03 against the ephemeral test stack's real
// Postgres. The /mcp transport, authorizer, capability manifest, audit writer
// and the production person/entity adapter (internal/mcpdomain.People over the
// people and edges tables) are real; credentials are minted by the real
// auth.IssueToken. Assertions are made on tool output compared with rows seeded
// in (and then changed in) the database, and on the stored ledger rows, so a
// constant-returning handler cannot pass.
package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/db"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/mcp/transport"
	"github.com/smackerel/smackerel/internal/mcpdomain"
)

type mcpPersonStack struct {
	srv  *transport.Server
	fx   mcptest.Fixture
	pool *pgxpool.Pool
}

func newMCPPersonStack(t *testing.T) mcpPersonStack {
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
	people, err := mcpdomain.NewPersonSource(pool)
	if err != nil {
		t.Fatal(err)
	}
	pm, err := capability.PersonManifest(capability.PersonDeps{People: people, ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := transport.New(transport.Config{Verifier: v, Manifest: func() []capability.Descriptor { return pm },
		Audit: w, ServerName: "smackerel", ServerVersion: "integration", MaxRequestBytes: 1 << 16})
	if err != nil {
		t.Fatal(err)
	}
	return mcpPersonStack{srv: srv, fx: fx, pool: pool}
}

func (s mcpPersonStack) post(t *testing.T, tok, body string) []byte {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+tok)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.srv.ServeHTTP(w, r)
	return w.Body.Bytes()
}

func (s mcpPersonStack) person(t *testing.T, tok string, id int, args map[string]any) (map[string]any, []byte) {
	t.Helper()
	ab, _ := json.Marshal(args)
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": "smackerel_person_context", "arguments": json.RawMessage(ab)}})
	raw := s.post(t, tok, string(body))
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

func (s mcpPersonStack) outcomes(t *testing.T, client string) []string {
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

// TP-04-03 — a granted client receives real person/entity service output that
// varies with the seeded data, with only Projection Contract fields and zero
// content_raw, and exactly one `authorized` ledger row per call. Contact
// details seeded on the row (email, phone, notes) never cross.
func TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03(t *testing.T) {
	s := newMCPPersonStack(t)
	ctx := context.Background()
	x := strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "")

	ada, grace := "tp0403-ada-"+x, "tp0403-grace-"+x
	adaName, graceName := "Ada Tp0403 "+x, "Grace Tp0403 "+x
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO people (id, name, organization, email, phone, notes, interaction_count, last_interaction)
		VALUES ($1,$2,'Analytical Engines','ada-'||$5||'@example.test','+1-555-0100','PRIVATE-NOTE-'||$5, 4, '2026-06-01T10:00:00Z'),
		       ($3,$4,'Navy Research','grace-'||$5||'@example.test','+1-555-0101','PRIVATE-NOTE-G-'||$5, 11, NULL)`,
		ada, adaName, grace, graceName, x); err != nil {
		t.Fatalf("seed people: %v", err)
	}
	t.Cleanup(func() {
		_, _ = s.pool.Exec(ctx, `DELETE FROM edges WHERE dst_type = 'person' AND dst_id = ANY($1)`, []string{ada, grace})
		_, _ = s.pool.Exec(ctx, `DELETE FROM people WHERE id = ANY($1)`, []string{ada, grace})
	})
	// Two artifact->person edges for Ada, none for Grace.
	for i, a := range []string{"tp0403-art1-" + x, "tp0403-art2-" + x} {
		if _, err := s.pool.Exec(ctx, `INSERT INTO edges (id, src_type, src_id, dst_type, dst_id, edge_type) VALUES ($1,'artifact',$2,'person',$3,'mentions')`,
			"tp0403-edge-"+string(rune('a'+i))+"-"+x, a, ada); err != nil {
			t.Fatalf("seed edge: %v", err)
		}
	}

	client := "tp0403-" + x
	client, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), client, mcptest.Local(capability.ToolsetPersonContext))

	a, rawA := s.person(t, tok, 1, map[string]any{"person_id": ada})
	g, rawG := s.person(t, tok, 2, map[string]any{"name": strings.ToUpper(graceName)}) // case-insensitive exact name
	pa, _ := a["person"].(map[string]any)
	pg, _ := g["person"].(map[string]any)
	if a["found"] != true || pa["person_id"] != ada || pa["display_name"] != adaName || pa["organization"] != "Analytical Engines" ||
		pa["interaction_count"] != float64(4) || pa["artifact_count"] != float64(2) || pa["last_interaction"] != "2026-06-01T10:00:00Z" {
		t.Fatalf("Ada is not the seeded row: %v", a)
	}
	if g["found"] != true || pg["person_id"] != grace || pg["organization"] != "Navy Research" ||
		pg["interaction_count"] != float64(11) || pg["artifact_count"] != float64(0) || pg["last_interaction"] != "" {
		t.Fatalf("Grace is not the seeded row: %v", g)
	}

	// Only Projection Contract fields: the person object's key set equals the
	// closed set, and nothing seeded as contact detail or note is on the wire.
	var keys []string
	for k := range pa {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	want := append([]string(nil), projection.PersonClosedFieldSet...)
	sort.Strings(want)
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Fatalf("person fields %v differ from the closed set %v", keys, want)
	}
	for _, raw := range [][]byte{rawA, rawG} {
		lb := string(raw)
		for _, leak := range []string{"@example.test", "+1-555", "PRIVATE-NOTE", "content_raw", "external_ref"} {
			if strings.Contains(lb, leak) {
				t.Fatalf("response leaks %q: %s", leak, raw)
			}
		}
	}

	// The tool follows the database, not a constant: change the rows.
	if _, err := s.pool.Exec(ctx, `UPDATE people SET organization = 'Moved Org', interaction_count = 5 WHERE id = $1`, ada); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM edges WHERE dst_id = $1 AND src_id = $2`, ada, "tp0403-art1-"+x); err != nil {
		t.Fatal(err)
	}
	a2, _ := s.person(t, tok, 3, map[string]any{"person_id": ada})
	pa2, _ := a2["person"].(map[string]any)
	if pa2["organization"] != "Moved Org" || pa2["interaction_count"] != float64(5) || pa2["artifact_count"] != float64(1) {
		t.Fatalf("output did not follow the database: %v", a2)
	}

	// An unknown person is an honest found=false, not an error and not a guess.
	nf, _ := s.person(t, tok, 4, map[string]any{"person_id": "tp0403-missing-" + x})
	if nf["found"] != false {
		t.Fatalf("unknown person: %v", nf)
	}

	got := s.outcomes(t, client)
	if len(got) != 4 {
		t.Fatalf("ledger has %d rows for 4 calls: %v", len(got), got)
	}
	for _, o := range got {
		if o != "authorized" {
			t.Fatalf("ledger outcome %q, want authorized: %v", o, got)
		}
	}

	// Ungranted (context-only) client: Case A and a distinct unauthorized row.
	other := "tp0403-ungranted-" + x
	other, otok := s.fx.MintClient(t, mcpProvisioner(s.pool), other, mcptest.Local(capability.ToolsetContext))
	body := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"smackerel_person_context","arguments":{"person_id":"` + ada + `"}}}`
	never := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"totally.nonexistent","arguments":{"person_id":"` + ada + `"}}}`
	ra, rb := s.post(t, otok, body), s.post(t, otok, never)
	if string(ra) != string(rb) || !strings.Contains(string(ra), `"code":-32601`) || strings.Contains(string(ra), adaName) {
		t.Fatalf("ungranted call is not Case A:\n%s\n%s", ra, rb)
	}
	if o := s.outcomes(t, other); len(o) != 2 || o[0] != "unauthorized-toolset" || o[1] != "unauthorized-toolset" {
		t.Fatalf("ungranted ledger = %v", o)
	}
}
