//go:build e2e

// Spec 109 SCOPE-01 — TP-01-07 and TP-01-08, against the LIVE disposable stack.
//
// The stack mounts the real /mcp endpoint on the real smackerel-core listener
// (environments.test.mcp_knowledge_server=true). Credentials are minted with
// the REAL auth.IssueToken, signed by the disposable test key that
// `config generate` emitted into the e2e env file, so a token the core accepts
// is a token the production issuance path produced.
package mcp_e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

func env(t *testing.T, k string) string {
	t.Helper()
	v := os.Getenv(k)
	if v == "" {
		t.Fatalf("%s is not set — run via `./smackerel.sh test e2e`, which exports the generated test env", k)
	}
	return v
}

type live struct {
	base     string
	audience auth.Audience
	priv     string
	kid      string
}

func newLive(t *testing.T) live {
	t.Helper()
	return live{
		base:     strings.TrimRight(env(t, "CORE_EXTERNAL_URL"), "/"),
		audience: auth.Audience(env(t, "SMACKEREL_MCP_AUDIENCE")),
		priv:     env(t, "AUTH_SIGNING_ACTIVE_PRIVATE_KEY"),
		kid:      env(t, "AUTH_SIGNING_ACTIVE_KEY_ID"),
	}
}

func (l live) mint(t *testing.T, client string, aud auth.Audience, scopes ...string) string {
	t.Helper()
	id, err := auth.GenerateTokenID()
	if err != nil {
		t.Fatal(err)
	}
	res, err := auth.IssueToken(auth.IssueOptions{
		UserID: client, TokenID: id, SigningKey: l.priv, KeyID: l.kid, TTL: time.Hour,
		Issuer: "smackerel", Now: time.Now, Scopes: scopes, Audience: aud,
	})
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	return res.WireToken
}

type reply struct {
	status int
	header http.Header
	body   []byte
}

func (l live) do(t *testing.T, method, token, body string) reply {
	t.Helper()
	req, err := http.NewRequest(method, l.base+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cli := &http.Client{Timeout: 15 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		t.Fatalf("%s /mcp: %v", method, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, resp.Header, b}
}

func rpc(id int, method, params string) string {
	if params == "" {
		params = "{}"
	}
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": json.RawMessage(params)})
	return string(b)
}

// exactlyOneAnswer asserts a body is ONE JSON-RPC message that answers the
// request id and is not itself a request or notification.
func exactlyOneAnswer(t *testing.T, what string, r reply, id int) map[string]any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(r.body))
	var msg map[string]any
	if err := dec.Decode(&msg); err != nil {
		t.Fatalf("%s: body is not JSON-RPC: %v (%q)", what, err, r.body)
	}
	if dec.More() {
		t.Fatalf("%s: more than one message in the response body: %q", what, r.body)
	}
	if _, isRequest := msg["method"]; isRequest {
		t.Fatalf("%s: the server sent a request/notification (%v); the transport is pull-only", what, msg["method"])
	}
	if int(msg["id"].(float64)) != id {
		t.Fatalf("%s: answered id %v, want %d", what, msg["id"], id)
	}
	return msg
}

// TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 — SCN-109-015.
func TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07(t *testing.T) {
	l := newLive(t)
	tok := l.mint(t, "e2e-client-session", l.audience, "mcp:context")

	r := l.do(t, http.MethodPost, tok, rpc(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"e2e","version":"1"}}`))
	if r.status != http.StatusOK {
		t.Fatalf("initialize = %d %s", r.status, r.body)
	}
	if ct := r.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type %q: an SSE stream would be a server-initiated channel", ct)
	}
	if sid := r.header.Get("Mcp-Session-Id"); sid != "" {
		t.Fatalf("server issued session id %q; sessions are never used (SCN-109-011)", sid)
	}
	msg := exactlyOneAnswer(t, "initialize", r, 1)
	caps := msg["result"].(map[string]any)["capabilities"].(map[string]any)
	if len(caps) != 1 {
		t.Fatalf("capabilities = %v, want exactly {tools}", caps)
	}
	if tools := caps["tools"].(map[string]any); len(tools) != 0 {
		t.Fatalf("tools capability = %v; listChanged/subscribe must not be advertised (D4)", tools)
	}

	// initialized notification: acknowledged, no body.
	n := l.do(t, http.MethodPost, tok, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if n.status != http.StatusAccepted || len(n.body) != 0 {
		t.Fatalf("notification = %d %q", n.status, n.body)
	}

	list := l.do(t, http.MethodPost, tok, rpc(2, "tools/list", ""))
	lm := exactlyOneAnswer(t, "tools/list", list, 2)
	// Scope 02 delivers the `context` toolset: a context-only credential sees
	// exactly its three tools (the memory-read name below stays unexported).
	if got := lm["result"].(map[string]any)["tools"].([]any); len(got) != 3 {
		t.Fatalf("a context-only credential must see exactly the 3 context tools, tools/list returned %v", got)
	}

	call := l.do(t, http.MethodPost, tok, rpc(3, "tools/call", `{"name":"smackerel_recall","arguments":{}}`))
	cm := exactlyOneAnswer(t, "tools/call", call, 3)
	if e, _ := cm["error"].(map[string]any); e == nil || int(e["code"].(float64)) != -32601 || cm["result"] != nil {
		t.Fatalf("tools/call on an unexported tool = %v, want JSON-RPC method-not-found", cm)
	}

	// No server-to-client stream exists at all: GET (the SSE channel) and
	// DELETE (session teardown) are refused.
	for _, m := range []string{http.MethodGet, http.MethodDelete} {
		if g := l.do(t, m, tok, ""); g.status != http.StatusMethodNotAllowed {
			t.Fatalf("%s /mcp = %d, want 405", m, g.status)
		}
	}

	// Observe quiet: nothing arrives on a connection we are not asking on.
	// The endpoint is stateless, so the only possible push channel is the GET
	// stream that was refused above; confirm a second GET still yields no body.
	time.Sleep(2 * time.Second)
	if g := l.do(t, http.MethodGet, tok, ""); len(bytes.TrimSpace(g.body)) > 0 && strings.Contains(string(g.body), "jsonrpc") {
		t.Fatalf("an unsolicited JSON-RPC message arrived on GET: %q", g.body)
	}
}

// TestE2E_MCP_FoundationRegression_TP_01_08 — permanent regression for
// SCN-109-002, -008, -009, -011, -015 against the live stack.
func TestE2E_MCP_FoundationRegression_TP_01_08(t *testing.T) {
	l := newLive(t)

	t.Run("legacy no-aud bearer is rejected with a challenge (SCN-109-002)", func(t *testing.T) {
		// Signed by the SAME trusted key, same issuer, same scope shape — the
		// only difference from an accepted token is the absent aud. A
		// negative-form audience check admits this token.
		legacy := l.mint(t, "first-party-user", "", "mcp:context")
		r := l.do(t, http.MethodPost, legacy, rpc(1, "tools/list", ""))
		if r.status != http.StatusUnauthorized {
			t.Fatalf("legacy bearer = %d %s, want 401", r.status, r.body)
		}
		if ch := r.header.Get("WWW-Authenticate"); !strings.HasPrefix(ch, "Bearer ") || !strings.Contains(ch, "MCP audience") {
			t.Fatalf("WWW-Authenticate = %q", ch)
		}
		for _, other := range []auth.Audience{auth.AudienceAPIBearer, auth.AudienceBrowserSession} {
			if r := l.do(t, http.MethodPost, l.mint(t, "x", other, "mcp:context"), rpc(1, "tools/list", "")); r.status != http.StatusUnauthorized {
				t.Fatalf("aud=%s accepted at /mcp: %d", other, r.status)
			}
		}
		// Control: the correctly bound token is admitted by the same stack, so
		// the rejections above are not a stack that rejects everything.
		if r := l.do(t, http.MethodPost, l.mint(t, "e2e-control", l.audience, "mcp:context"), rpc(1, "tools/list", "")); r.status != http.StatusOK {
			t.Fatalf("MCP-audience token = %d %s", r.status, r.body)
		}
	})

	t.Run("a credential-less request after initialize is rejected (SCN-109-011)", func(t *testing.T) {
		tok := l.mint(t, "e2e-client-nosession", l.audience, "mcp:context")
		if r := l.do(t, http.MethodPost, tok, rpc(1, "initialize", `{"protocolVersion":"2025-06-18"}`)); r.status != http.StatusOK {
			t.Fatalf("initialize = %d", r.status)
		}
		r := l.do(t, http.MethodPost, "", rpc(2, "tools/list", ""))
		if r.status != http.StatusUnauthorized || r.header.Get("WWW-Authenticate") == "" {
			t.Fatalf("credential-less = %d challenge=%q", r.status, r.header.Get("WWW-Authenticate"))
		}
	})

	t.Run("protocol error vs tool error, and the closed vocabulary in the live ledger (SCN-109-009)", func(t *testing.T) {
		client := "e2e-client-ledger-" + time.Now().UTC().Format("150405.000000")
		tok := l.mint(t, client, l.audience, "mcp:context")
		cm := exactlyOneAnswer(t, "tools/call", l.do(t, http.MethodPost, tok, rpc(1, "tools/call", `{"name":"totally.nonexistent"}`)), 1)
		if cm["error"] == nil || cm["result"] != nil {
			t.Fatalf("nonexistent tool = %v, want a JSON-RPC error and no result", cm)
		}
		bad := l.do(t, http.MethodPost, tok, `{not json`)
		if !bytes.Contains(bad.body, []byte("-32700")) {
			t.Fatalf("malformed JSON-RPC = %s, want parse error", bad.body)
		}

		// The refusal is not silent (R-109-UX23): exactly one ledger row,
		// carrying a token from the closed seven, and the attacker-supplied
		// name is not recorded.
		pool, err := pgxpool.New(context.Background(), env(t, "DATABASE_URL"))
		if err != nil {
			t.Fatal(err)
		}
		defer pool.Close()
		rows, err := pool.Query(context.Background(), `SELECT outcome, coalesce(denial_reason,''), coalesce(tool,''), egress_class FROM mcp_audit_ledger WHERE client_id = $1`, client)
		if err != nil {
			t.Fatalf("query ledger: %v", err)
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			var outcome, reason, tool, egress string
			if err := rows.Scan(&outcome, &reason, &tool, &egress); err != nil {
				t.Fatal(err)
			}
			n++
			if !refusal.IsToken(outcome) || (reason != "" && !refusal.IsToken(reason)) {
				t.Errorf("ledger row outside the closed seven: outcome=%q reason=%q", outcome, reason)
			}
			if outcome == "authorized" || tool != "" || egress != "local-inference" {
				t.Errorf("row outcome=%q tool=%q egress=%q; a never-exported name must record outcome unauthorized-toolset with no tool and local-inference", outcome, tool, egress)
			}
		}
		if n != 1 {
			t.Fatalf("ledger rows for client = %d, want exactly 1", n)
		}
	})

	t.Run("no push capability and the projection detector stays at zero (SCN-109-015, D2)", func(t *testing.T) {
		tok := l.mint(t, "e2e-client-metrics", l.audience, "mcp:context")
		r := l.do(t, http.MethodPost, tok, rpc(1, "initialize", `{}`))
		for _, banned := range []string{"listChanged", "subscribe", `"resources"`, `"prompts"`, `"logging"`} {
			if bytes.Contains(r.body, []byte(banned)) {
				t.Errorf("initialize advertises %s: %s", banned, r.body)
			}
		}
		resp, err := http.Get(l.base + "/metrics")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		found := false
		for _, line := range strings.Split(string(body), "\n") {
			if strings.HasPrefix(line, "smackerel_mcp_projection_raw_content_blocked_total") {
				found = true
				if !strings.HasSuffix(strings.TrimSpace(line), " 0") {
					t.Fatalf("P0: %s", line)
				}
			}
		}
		if !found {
			t.Fatal("smackerel_mcp_projection_raw_content_blocked_total is not exported by the live core")
		}
	})
}
