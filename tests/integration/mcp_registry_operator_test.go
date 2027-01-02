//go:build integration

// Spec 109 SCOPE-08 — the operator path against the ephemeral test stack's REAL
// Postgres: migration 069 applied by db.Migrate, the production registry.Store
// and the production opcli engine (the same code `./smackerel.sh mcp` runs).
// Assertions are made with SQL on the stored rows, never on return values alone.
package integration

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/db"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/registry"
	"github.com/smackerel/smackerel/internal/mcp/registry/opcli"
	"github.com/smackerel/smackerel/internal/mcp/transport"
)

type opStack struct {
	pool  *pgxpool.Pool
	store *registry.Store
	fx    mcptest.Fixture
}

func newOpStack(t *testing.T) opStack {
	t.Helper()
	pool := testPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}
	return opStack{pool: pool, store: mcpRegistryStore(t, pool), fx: mcptest.NewFixture(t, mcpCtxAudience)}
}

func (s opStack) env(store opcli.Store) (opcli.Env, *bytes.Buffer, *bytes.Buffer) {
	var out, errb bytes.Buffer
	return opcli.Env{
		Store: store, Operator: "smackerel-cli@integration", Stdout: &out, Stderr: &errb, Launcher: "./smackerel.sh mcp",
		Mint: opcli.MintInput{Audience: mcpCtxAudience, TTL: 24 * time.Hour, SigningKey: s.fx.Priv, KeyID: s.fx.KeyID,
			Issuer: s.fx.Issuer, HashKey: mcpFixtureHashKey, Now: time.Now},
	}, &out, &errb
}

var clientIDRe = regexp.MustCompile(`mcpc_[A-Za-z0-9_-]+`)
var tokenRe = regexp.MustCompile(`(?m)^\s+(v4\.public\.[A-Za-z0-9_.-]+)\s*$`)

func (s opStack) register(t *testing.T, name, locality string, extra ...string) string {
	t.Helper()
	env, out, errb := s.env(s.store)
	args := append([]string{"client", "register", "--name", name, "--locality", locality}, extra...)
	if rc := opcli.Run(context.Background(), env, args); rc != opcli.ExitOK {
		t.Fatalf("register rc=%d stdout=%s stderr=%s", rc, out, errb)
	}
	return clientIDRe.FindString(out.String())
}

func (s opStack) issue(t *testing.T, id string) string {
	t.Helper()
	env, out, errb := s.env(s.store)
	if rc := opcli.Run(context.Background(), env, []string{"client", "issue", id}); rc != opcli.ExitOK {
		t.Fatalf("issue rc=%d stdout=%s stderr=%s", rc, out, errb)
	}
	m := tokenRe.FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("no credential in issue output: %q", out)
	}
	return m[1]
}

func (s opStack) ledger(t *testing.T, id string) []string {
	t.Helper()
	rows, err := s.pool.Query(context.Background(), `SELECT coalesce(tool,'') || '|' || outcome || '|' || egress_class FROM mcp_audit_ledger WHERE client_id = $1 ORDER BY ts, tool`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var r string
		_ = rows.Scan(&r)
		out = append(out, r)
	}
	return out
}

func (s opStack) verify(tok string) (authz.Credential, error) {
	v, err := authz.NewVerifier(s.fx.VerifyOptions(), mcpCtxAudience, s.store)
	if err != nil {
		panic(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	return v.Verify(r)
}

// TP-08-01 (database half): a name is reusable only after its holder is revoked,
// and the re-registered client has a NEW id and ZERO grants.
func TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01(t *testing.T) {
	s := newOpStack(t)
	name := "tp0801-" + time.Now().UTC().Format("150405.000000000")
	first := s.register(t, name, "local-inference", "--toolset", "context")

	env, out, errb := s.env(s.store)
	if rc := opcli.Run(context.Background(), env, []string{"client", "register", "--name", name, "--locality", "local-inference"}); rc == opcli.ExitOK {
		t.Fatalf("a live display name was registered twice: %s", out)
	}
	t.Logf("duplicate live name refused: stderr=%s", strings.TrimSpace(errb.String()))

	if rc := opcli.Run(context.Background(), env, []string{"grant", "add", first, "toolset", "context"}); rc != opcli.ExitOK {
		t.Fatalf("grant rc=%d", rc)
	}
	if rc := opcli.Run(context.Background(), env, []string{"client", "revoke", first, "--reason", "tp0801"}); rc != opcli.ExitOK {
		t.Fatalf("revoke rc=%d", rc)
	}
	second := s.register(t, name, "local-inference")
	if second == first {
		t.Fatalf("re-registered client reused id %s", first)
	}
	var grants, sources int
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_client_grants WHERE client_id = $1 AND revoked_at IS NULL`, second).Scan(&grants); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_client_sources WHERE client_id = $1 AND removed_at IS NULL`, second).Scan(&sources); err != nil {
		t.Fatal(err)
	}
	if grants != 0 || sources != 0 {
		t.Fatalf("re-registered client inherited grants=%d sources=%d", grants, sources)
	}
	// A revoked row is never resurrected and never deleted.
	if _, err := s.pool.Exec(context.Background(), `DELETE FROM mcp_clients WHERE client_id = $1`, first); err == nil {
		t.Fatal("DELETE of a registry row succeeded; the trigger must reject it")
	}
	if _, err := s.pool.Exec(context.Background(), `UPDATE mcp_clients SET state = 'registered' WHERE client_id = $1`, first); err == nil {
		t.Fatal("a revoked client was resurrected")
	}
}

// TP-08-03/09 (database half): gate 1b reads the registry on every request. A
// revoked client, an unknown client and a jti mismatch are the same 401; a
// registry outage is a 503 with no challenge.
func TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09(t *testing.T) {
	s := newOpStack(t)
	name := "tp0809-" + time.Now().UTC().Format("150405.000000000")
	id := s.register(t, name, "local-inference")
	tok := s.issue(t, id)
	if _, err := s.verify(tok); err != nil {
		t.Fatalf("fresh credential rejected: %v", err)
	}

	// Unknown client: a token signed correctly for a client that was never registered.
	in := opcli.MintInput{ClientID: "mcpc_never-registered", Audience: mcpCtxAudience, TTL: time.Hour, SigningKey: s.fx.Priv, KeyID: s.fx.KeyID,
		Issuer: s.fx.Issuer, HashKey: mcpFixtureHashKey, Now: time.Now}
	unknown, err := opcli.Mint(in)
	if err != nil {
		t.Fatal(err)
	}
	// jti mismatch: a second validly signed token for the SAME active client.
	in.ClientID = id
	other, err := opcli.Mint(in)
	if err != nil {
		t.Fatal(err)
	}
	_, errUnknown := s.verify(unknown.WireToken)
	_, errJti := s.verify(other.WireToken)
	_, errGarbage := s.verify("not-a-token")
	for n, e := range map[string]error{"unknown": errUnknown, "jti-mismatch": errJti} {
		if e == nil {
			t.Fatalf("%s credential accepted", n)
		}
		if authz.Challenge(e) != authz.Challenge(errGarbage) {
			t.Errorf("%s challenge %q differs from a bad token's %q", n, authz.Challenge(e), authz.Challenge(errGarbage))
		}
	}

	env, out, errb := s.env(s.store)
	if rc := opcli.Run(context.Background(), env, []string{"client", "revoke", id, "--reason", "tp0809"}); rc != opcli.ExitOK {
		t.Fatalf("revoke rc=%d %s %s", rc, out, errb)
	}
	_, errRevoked := s.verify(tok)
	if errRevoked == nil || authz.Challenge(errRevoked) != authz.Challenge(errGarbage) {
		t.Fatalf("revoked credential: err=%v challenge=%q, want the bad-token challenge %q", errRevoked, authz.Challenge(errRevoked), authz.Challenge(errGarbage))
	}

	// Outage: the resolver cannot reach the database.
	down, err := registry.NewStore(downDB{s.pool}, time.Now, mustWriter(t, s.pool))
	if err != nil {
		t.Fatal(err)
	}
	v, err := authz.NewVerifier(s.fx.VerifyOptions(), mcpCtxAudience, down)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	_, oerr := v.Verify(r)
	if !errors.Is(oerr, authz.ErrRegistryUnavailable) {
		t.Fatalf("outage error = %v, want ErrRegistryUnavailable", oerr)
	}
	// Over HTTP: the same outage through the real transport is a 503 with no
	// WWW-Authenticate challenge, and no tool runs.
	dw := mustWriter(t, s.pool)
	srv, err := transport.New(mcpWithSSTBounds(t, transport.Config{Verifier: v, Manifest: func() []capability.Descriptor { return nil },
		Audit: dw, ServerName: "smackerel", ServerVersion: "integration", MaxRequestBytes: 1 << 16}))
	if err != nil {
		t.Fatal(err)
	}
	hreq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	hreq.Header.Set("Authorization", "Bearer "+tok)
	hreq.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, hreq)
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("WWW-Authenticate") != "" {
		t.Fatalf("registry outage over HTTP = %d challenge=%q, want 503 and no challenge", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}

	// The outage must never read as a credential failure: the transport maps it
	// to 503 with no WWW-Authenticate at all (proved in transport registry_test).
	if c := authz.Challenge(oerr); strings.Contains(c, "invalid_token") {
		t.Errorf("an outage was rendered as a bad credential: %q", c)
	}
}

type downDB struct{ real *pgxpool.Pool }

var errDBDown = errors.New("simulated registry outage")

func (d downDB) Begin(context.Context) (pgx.Tx, error)                   { return nil, errDBDown }
func (d downDB) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, errDBDown }
func (d downDB) QueryRow(context.Context, string, ...any) pgx.Row        { return errRow{errDBDown} }

type errRow struct{ err error }

func (e errRow) Scan(...any) error { return e.err }

// TP-08-05: the remote-inference confirmation flow and the counter-parity filter.
func TestMCPRegistry_RemoteInferenceConfirmation_TP_08_05(t *testing.T) {
	s := newOpStack(t)
	name := "tp0805-" + time.Now().UTC().Format("150405.000000000")
	id := s.register(t, name, "remote-inference")
	s.issue(t, id)
	ctx := context.Background()

	env, out, errb := s.env(s.store)
	rc := opcli.Run(ctx, env, []string{"grant", "add", id, "egress-class", "remote-inference"})
	if rc != opcli.ExitConfirmation {
		t.Fatalf("unconfirmed remote grant rc=%d, want 3: %s %s", rc, out, errb)
	}
	before := s.ledger(t, id)
	if len(before) != 1 { // the client issue row only
		t.Logf("ledger before confirmation: %v", before)
	}
	env2, out2, errb2 := s.env(s.store)
	if rc := opcli.Run(ctx, env2, []string{"grant", "add", id, "egress-class", "remote-inference", "--confirm-client-id", "wrong"}); rc == opcli.ExitOK {
		t.Fatalf("a wrong confirmation id granted egress: %s %s", out2, errb2)
	}
	if got := s.ledger(t, id); fmt.Sprint(got) != fmt.Sprint(before) {
		t.Fatalf("an unconfirmed/mismatched grant changed the ledger: before=%v after=%v", before, got)
	}
	var active int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM mcp_client_grants WHERE client_id=$1 AND kind='egress-class' AND revoked_at IS NULL`, id).Scan(&active)
	if active != 0 {
		t.Fatalf("egress grant exists without confirmation: %d", active)
	}

	env3, out3, errb3 := s.env(s.store)
	if rc := opcli.Run(ctx, env3, []string{"grant", "add", id, "egress-class", "remote-inference", "--confirm-client-id", id}); rc != opcli.ExitOK {
		t.Fatalf("confirmed grant rc=%d %s %s", rc, out3, errb3)
	}
	after := s.ledger(t, id)
	want := "operator.grant:egress-class:remote-inference|authorized|remote-inference"
	n := 0
	for _, r := range after {
		if r == want {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("operator grant rows = %d, want exactly 1 (ledger=%v)", n, after)
	}
	// Idempotent repeat writes no second row.
	env4, _, _ := s.env(s.store)
	_ = opcli.Run(ctx, env4, []string{"grant", "add", id, "egress-class", "remote-inference", "--confirm-client-id", id})
	n2 := 0
	for _, r := range s.ledger(t, id) {
		if r == want {
			n2++
		}
	}
	if n2 != 1 {
		t.Fatalf("idempotent re-grant wrote a second ledger row (%d)", n2)
	}

	// Counter parity: operator rows are excluded from the documented filter.
	var parity, operatorRemote int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM mcp_audit_ledger WHERE client_id=$1 AND egress_class='remote-inference' AND (tool IS NULL OR tool NOT LIKE 'operator.%')`, id).Scan(&parity)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM mcp_audit_ledger WHERE client_id=$1 AND egress_class='remote-inference' AND tool LIKE 'operator.%'`, id).Scan(&operatorRemote)
	if parity != 0 || operatorRemote != 1 {
		t.Fatalf("parity rows=%d operator remote rows=%d, want 0 and 1", parity, operatorRemote)
	}

	// Revoking the grant takes effect on the next request with no reconnect.
	env5, _, _ := s.env(s.store)
	if rc := opcli.Run(ctx, env5, []string{"grant", "revoke", id, "egress-class", "remote-inference"}); rc != opcli.ExitOK {
		t.Fatalf("revoke egress rc=%d", rc)
	}
	rc2, _, err := s.store.ResolveForView(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if rc2.RemoteGranted {
		t.Fatal("remote-inference still granted after revocation")
	}
}

// TP-08-10: the credential is shown once and is nowhere at rest.
func TestMCPRegistry_ShowOnceAndNoSecretAtRest_TP_08_10(t *testing.T) {
	s := newOpStack(t)
	var logBuf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)

	name := "tp0810-" + time.Now().UTC().Format("150405.000000000")
	id := s.register(t, name, "local-inference")
	tok := s.issue(t, id)

	env, out, errb := s.env(s.store)
	if rc := opcli.Run(context.Background(), env, []string{"client", "issue", id}); rc != opcli.ExitFailure {
		t.Fatalf("second issue rc=%d, want 1: %s", rc, out)
	}
	if strings.Contains(out.String(), tok) || strings.Contains(errb.String(), tok) {
		t.Fatal("a second issue reprinted the credential")
	}
	if strings.Contains(logBuf.String(), tok) {
		t.Fatal("the wire token reached the slog output")
	}
	var leaked int
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_clients c WHERE c::text LIKE '%' || $1 || '%'`, tok).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatal("the wire token is stored in mcp_clients")
	}
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_audit_ledger l WHERE l::text LIKE '%' || $1 || '%'`, tok).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatal("the wire token is stored in the ledger")
	}
	var users int
	_ = s.pool.QueryRow(context.Background(), `SELECT count(*) FROM auth_users WHERE user_id = $1`, id).Scan(&users)
	if users != 0 {
		t.Fatal("issuing an MCP credential enrolled a first-party principal")
	}
}

func mustWriter(t *testing.T, pool *pgxpool.Pool) *audit.Writer {
	t.Helper()
	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// TP-08-12 (F-109-AUD-10) — migration 070 against the real Postgres.
//   - each of the three registry tables rejects TRUNCATE (the trigger exists and
//     fires; mcp_clients is exercised through the CASCADE form because the other
//     two reference it) and no row is lost;
//   - a grant's revoked_at cannot go from non-NULL back to NULL, while the
//     legitimate revoke (NULL to non-NULL) and a re-grant as a NEW row succeed;
//   - mcp_audit_ledger_client_idx and the two artifacts indexes exist, and the
//     operator's per-client ledger read uses the client index.
//
// Mutation: dropping any one of the triggers turns its assertion red.
func TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12(t *testing.T) {
	s := newOpStack(t)
	ctx := context.Background()
	x := strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "")

	for _, idx := range []string{"mcp_audit_ledger_client_idx", "idx_artifacts_summary_trgm", "idx_artifacts_recall_tsv"} {
		var n int
		if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM pg_indexes WHERE indexname = $1`, idx).Scan(&n); err != nil || n != 1 {
			t.Errorf("index %s exists %d times (err %v)", idx, n, err)
		}
	}

	// Seed one client, one grant and one source so TRUNCATE has something to lose.
	cid, gid := "mcpc_tp0812_"+x, "tp0812-grant-"+x
	if _, err := s.pool.Exec(ctx, `INSERT INTO mcp_clients (client_id, display_name, inference_locality, requested_toolsets, state, registered_at, registered_by)
		VALUES ($1,$2,'local-inference','{}','registered',now(),'tp0812')`, cid, "tp0812 "+x); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO mcp_client_grants (grant_id, client_id, kind, value, granted_at, granted_by) VALUES ($1,$2,'toolset','context',now(),'tp0812')`, gid, cid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO mcp_client_sources (client_id, source_id, added_at, added_by) VALUES ($1,'tp0812-src',now(),'tp0812')`, cid); err != nil {
		t.Fatal(err)
	}
	count := func() (c, g, so int) {
		_ = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM mcp_clients), (SELECT count(*) FROM mcp_client_grants), (SELECT count(*) FROM mcp_client_sources)`).Scan(&c, &g, &so)
		return
	}
	c0, g0, s0 := count()

	for _, tbl := range []string{"mcp_clients", "mcp_client_grants", "mcp_client_sources"} {
		var n int
		if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM pg_trigger WHERE tgrelid = $1::regclass AND tgname = $2 AND tgenabled = 'O' AND (tgtype & 32) = 32`, tbl, tbl+"_reject_truncate").Scan(&n); err != nil || n != 1 {
			t.Errorf("%s has no enabled BEFORE TRUNCATE trigger %s_reject_truncate (count %d, err %v)", tbl, tbl, n, err)
		}
	}
	for name, stmt := range map[string]string{
		"mcp_client_grants":   `TRUNCATE mcp_client_grants`,
		"mcp_client_sources":  `TRUNCATE mcp_client_sources`,
		"mcp_clients cascade": `TRUNCATE mcp_clients CASCADE`,
	} {
		_, err := s.pool.Exec(ctx, stmt)
		if err == nil {
			t.Errorf("%s: TRUNCATE succeeded; the registry is not history-keeping", name)
		} else if !strings.Contains(err.Error(), "history-keeping") {
			t.Errorf("%s: TRUNCATE refused for the wrong reason: %v", name, err)
		}
	}
	if c1, g1, s1 := count(); c1 != c0 || g1 != g0 || s1 != s0 {
		t.Fatalf("rows changed under rejected TRUNCATE: clients %d->%d grants %d->%d sources %d->%d", c0, c1, g0, g1, s0, s1)
	}

	// Revocation is terminal for a grant row.
	if _, err := s.pool.Exec(ctx, `UPDATE mcp_client_grants SET revoked_at = now(), revoked_by = 'tp0812' WHERE grant_id = $1`, gid); err != nil {
		t.Fatalf("the legitimate revoke (NULL to non-NULL) was refused: %v", err)
	}
	_, err := s.pool.Exec(ctx, `UPDATE mcp_client_grants SET revoked_at = NULL, revoked_by = NULL WHERE grant_id = $1`, gid)
	if err == nil {
		t.Fatal("un-revoking a grant (revoked_at non-NULL to NULL) succeeded")
	} else if !strings.Contains(err.Error(), "un-revoked") {
		t.Fatalf("un-revoke refused for the wrong reason: %v", err)
	}
	var stillRevoked bool
	_ = s.pool.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM mcp_client_grants WHERE grant_id = $1`, gid).Scan(&stillRevoked)
	if !stillRevoked {
		t.Fatal("the grant is no longer revoked after the rejected un-revoke")
	}
	// A re-grant is a NEW row and succeeds (history kept).
	if _, err := s.pool.Exec(ctx, `INSERT INTO mcp_client_grants (grant_id, client_id, kind, value, granted_at, granted_by) VALUES ($1,$2,'toolset','context',now(),'tp0812')`, gid+"-b", cid); err != nil {
		t.Fatalf("a re-grant as a new row was refused: %v", err)
	}
	var total int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM mcp_client_grants WHERE client_id = $1`, cid).Scan(&total)
	if total != 2 {
		t.Fatalf("history not kept: %d grant rows, want 2", total)
	}

	// The operator's per-client ledger read uses the client index.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatal(err)
	}
	rows, err := tx.Query(ctx, "EXPLAIN "+registry.ClientActivityStatement(), cid)
	if err != nil {
		t.Fatalf("EXPLAIN: %v", err)
	}
	var plan strings.Builder
	for rows.Next() {
		var line string
		_ = rows.Scan(&line)
		plan.WriteString(line + "\n")
	}
	rows.Close()
	if !strings.Contains(plan.String(), "mcp_audit_ledger_client_idx") {
		t.Errorf("the per-client ledger read does not use mcp_audit_ledger_client_idx:\n%s", plan.String())
	}
}
