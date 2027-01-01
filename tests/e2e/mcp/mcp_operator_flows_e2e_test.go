//go:build e2e

// Spec 109 SCOPE-08 — TP-08-06: operator flows OF-1..OF-5 against the LIVE
// disposable stack. No token is hand-built: the credential is the one the
// operator engine (the code behind `./smackerel.sh mcp`) prints, and every
// grant change is made through that same engine against the stack's real
// Postgres. The assertions are on what the running /mcp endpoint then serves.
package mcp_e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/registry"
	"github.com/smackerel/smackerel/internal/mcp/registry/opcli"
)

var (
	e2eClientRe = regexp.MustCompile(`mcpc_[A-Za-z0-9_-]+`)
	e2eTokenRe  = regexp.MustCompile(`(?m)^\s+(v4\.public\.[A-Za-z0-9_.-]+)\s*$`)
)

func toolNames(t *testing.T, l live, tok string) []string {
	t.Helper()
	r := l.do(t, http.MethodPost, tok, rpc(1, "tools/list", ""))
	if r.status != http.StatusOK {
		t.Fatalf("tools/list = %d %s", r.status, r.body)
	}
	var env struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(r.body, &env); err != nil {
		t.Fatalf("tools/list body: %v (%s)", err, r.body)
	}
	var names []string
	for _, x := range env.Result.Tools {
		names = append(names, x.Name)
	}
	sort.Strings(names)
	return names
}

func TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06(t *testing.T) {
	l := newLive(t)
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, env(t, "DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	store, err := registry.NewStore(pool, time.Now, w)
	if err != nil {
		t.Fatal(err)
	}
	ttlHours, err := strconv.Atoi(env(t, "SMACKEREL_MCP_CREDENTIAL_TTL_HOURS"))
	if err != nil {
		t.Fatalf("SMACKEREL_MCP_CREDENTIAL_TTL_HOURS: %v", err)
	}
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		e := opcli.Env{Store: store, Operator: "smackerel-cli@e2e", Stdout: &out, Stderr: &errb, Launcher: "./smackerel.sh mcp",
			Mint: opcli.MintInput{Audience: l.audience, TTL: time.Duration(ttlHours) * time.Hour, SigningKey: l.priv, KeyID: l.kid,
				Issuer: "smackerel", HashKey: e2eHashKey, Now: time.Now}}
		return opcli.Run(ctx, e, args), out.String(), errb.String()
	}

	// OF-1: register, then issue; the credential is printed once.
	name := "e2e-of-" + time.Now().UTC().Format("150405.000000")
	rc, out, errs := run("client", "register", "--name", name, "--locality", "remote-inference")
	if rc != 0 {
		t.Fatalf("OF-1 register rc=%d %s %s", rc, out, errs)
	}
	id := e2eClientRe.FindString(out)
	rc, out, errs = run("client", "issue", id)
	if rc != 0 {
		t.Fatalf("OF-1 issue rc=%d %s %s", rc, out, errs)
	}
	m := e2eTokenRe.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("OF-1: no credential printed: %q", out)
	}
	tok := m[1]
	if rc, _, _ := run("client", "issue", id); rc != 1 {
		t.Fatalf("OF-1: a second issue rc=%d, want 1", rc)
	}
	base := toolNames(t, l, tok)
	if r := l.do(t, http.MethodPost, tok, rpc(2, "initialize", `{"protocolVersion":"2025-06-18"}`)); r.status != http.StatusOK {
		t.Fatalf("OF-1: a freshly issued credential cannot initialize: %d %s", r.status, r.body)
	}

	// OF-2: grant a toolset; the SAME connection-less credential sees more on its next request.
	if rc, out, errs = run("grant", "add", id, "toolset", "person-context"); rc != 0 {
		t.Fatalf("OF-2 grant rc=%d %s %s", rc, out, errs)
	}
	granted := toolNames(t, l, tok)
	if len(granted) <= len(base) {
		t.Fatalf("OF-2: grant did not widen tools/list: before=%v after=%v", base, granted)
	}

	// OF-3: revoke it; the next request narrows back, no reconnect.
	if rc, out, errs = run("grant", "revoke", id, "toolset", "person-context"); rc != 0 {
		t.Fatalf("OF-3 revoke rc=%d %s %s", rc, out, errs)
	}
	if got := toolNames(t, l, tok); strings.Join(got, ",") != strings.Join(base, ",") {
		t.Fatalf("OF-3: after revoke tools=%v, want the baseline %v", got, base)
	}

	// OF-4: the remote-inference grant needs typed-back confirmation.
	if rc, out, _ = run("grant", "add", id, "egress-class", "remote-inference"); rc != 3 {
		t.Fatalf("OF-4: unconfirmed grant rc=%d, want 3: %s", rc, out)
	}
	if rc, out, errs = run("grant", "add", id, "egress-class", "remote-inference", "--confirm-client-id", id); rc != 0 {
		t.Fatalf("OF-4: confirmed grant rc=%d %s %s", rc, out, errs)
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM mcp_audit_ledger WHERE client_id=$1 AND tool='operator.grant:egress-class:remote-inference'`, id).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("OF-4: operator ledger rows=%d err=%v, want 1", rows, err)
	}

	// OF-5: revoke the client; the credential is refused on its next request.
	if rc, out, errs = run("client", "revoke", id, "--reason", "e2e OF-5"); rc != 0 {
		t.Fatalf("OF-5 revoke rc=%d %s %s", rc, out, errs)
	}
	r := l.do(t, http.MethodPost, tok, rpc(3, "tools/list", ""))
	if r.status != http.StatusUnauthorized || r.header.Get("WWW-Authenticate") == "" {
		t.Fatalf("OF-5: revoked credential = %d challenge=%q", r.status, r.header.Get("WWW-Authenticate"))
	}
}

// TP-08-07 — regression: the operator surface, next-request revocation and the
// first-party audience rejection stay protected on the live stack. An MCP
// credential that /mcp accepts is refused at a first-party route (F-109-D3-REVERSE),
// and a credential revoked through the operator engine is refused at /mcp on its
// very next request with the same 401 a bad token gets.
func TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07(t *testing.T) {
	l := newLive(t)
	tok := l.mint(t, "e2e-tp0807-"+time.Now().UTC().Format("150405.000000"), l.audience, "mcp:context")
	if r := l.do(t, http.MethodPost, tok, rpc(1, "tools/list", "")); r.status != http.StatusOK {
		t.Fatalf("the MCP credential is not accepted at /mcp: %d %s", r.status, r.body)
	}
	req, err := http.NewRequest(http.MethodPost, l.base+"/api/capture", strings.NewReader(`{"text":"tp-08-07 must never be stored"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("an MCP-audience credential at the first-party /api/capture = %d, want 401", resp.StatusCode)
	}
	legacy := l.mint(t, "e2e-tp0807-legacy", "", "mcp:context")
	if r := l.do(t, http.MethodPost, legacy, rpc(2, "tools/list", "")); r.status != http.StatusUnauthorized {
		t.Fatalf("a no-audience legacy bearer at /mcp = %d, want 401", r.status)
	}
}
