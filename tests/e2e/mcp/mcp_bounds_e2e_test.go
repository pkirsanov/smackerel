//go:build e2e

// Spec 109 SCOPE-01 — the scenario-specific regression E2E DoD item (it has no
// TP row of its own), against the LIVE disposable stack: persistent
// scenario-specific regression for the audit-round request bounds (oversize
// request body, oversize recall query, per-client rate limit), the browser
// Origin refusal and the gate-1 denial counter (SCN-109-029, SCN-109-030).
//
// Every bound is read from the generated test env (the SST values the running
// core itself was started with), never a literal. Every refusal assertion has a
// control on the same live stack (the bound itself is served), so a stack that
// refuses everything cannot pass.
package mcp_e2e

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func envInt(t *testing.T, k string) int {
	t.Helper()
	n, err := strconv.Atoi(env(t, k))
	if err != nil || n <= 0 {
		t.Fatalf("%s = %q, want a positive integer", k, env(t, k))
	}
	return n
}

// metricValue reads one sample of a Prometheus text exposition from the live
// core. It fails when the series is absent: a counter that is not exported
// cannot be proven to move.
func (l live) metricValue(t *testing.T, series string) float64 {
	t.Helper()
	resp, err := http.Get(l.base + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	for _, line := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(line, series+" ") {
			v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimPrefix(line, series+" ")), 64)
			if err != nil {
				t.Fatalf("metric %s: %v (%q)", series, err, line)
			}
			return v
		}
	}
	t.Fatalf("series %s is not exported by the live core", series)
	return 0
}

func boundsLedgerRows(t *testing.T, clientID string) int {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), env(t, "DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_audit_ledger WHERE client_id = $1`, clientID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func recallRPC(id int, query string) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": "smackerel_recall", "arguments": map[string]any{"query": query}}})
	return string(b)
}

func rpcErrorCode(t *testing.T, what string, body []byte) (code int, id string) {
	t.Helper()
	var out struct {
		ID    json.RawMessage `json:"id"`
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("%s: not JSON: %v %q", what, err, body)
	}
	if out.Error == nil {
		return 0, string(out.ID)
	}
	return out.Error.Code, string(out.ID)
}

func TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030(t *testing.T) {
	l := newLive(t)
	maxBytes := envInt(t, "SMACKEREL_MCP_MAX_REQUEST_BYTES")
	maxChars := envInt(t, "SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS")
	limit := envInt(t, "SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE")
	stamp := time.Now().UTC().Format("150405.000000")

	t.Run("oversize request body is refused with the documented shape and writes no row (SCN-109-029)", func(t *testing.T) {
		label := "e2e-bounds-body-" + stamp
		tok := l.mint(t, label, l.audience, "mcp:memory-read", "mcp:data-corpus")
		valid := recallRPC(1, "oversize probe")
		// Control first: exactly at the bound, the same request is served.
		at := valid + strings.Repeat(" ", maxBytes-len(valid))
		r := l.do(t, http.MethodPost, tok, at)
		if code, _ := rpcErrorCode(t, "at-bound", r.body); r.status != http.StatusOK || code != 0 {
			t.Fatalf("a body of exactly %d bytes was refused: %d %s", maxBytes, r.status, r.body)
		}
		rows := boundsLedgerRows(t, clientIDFor(label))
		if rows != 1 {
			t.Fatalf("control call wrote %d ledger rows, want 1", rows)
		}
		// One byte over: the documented HTTP 200 + JSON-RPC -32600, null id,
		// and no ledger row (no handler ran).
		over := valid + strings.Repeat(" ", maxBytes-len(valid)+1)
		r = l.do(t, http.MethodPost, tok, over)
		code, id := rpcErrorCode(t, "oversize", r.body)
		if r.status != http.StatusOK || code != -32600 || id != "null" {
			t.Fatalf("oversize body = %d %s, want HTTP 200 + JSON-RPC -32600 with a null id", r.status, r.body)
		}
		if got := boundsLedgerRows(t, clientIDFor(label)); got != rows {
			t.Fatalf("an oversize body wrote a ledger row: %d -> %d", rows, got)
		}
	})

	t.Run("oversize recall query is invalid params, the bound itself is served (SCN-109-029)", func(t *testing.T) {
		label := "e2e-bounds-query-" + stamp
		tok := l.mint(t, label, l.audience, "mcp:memory-read", "mcp:data-corpus")
		r := l.do(t, http.MethodPost, tok, recallRPC(1, strings.Repeat("a", maxChars)))
		if code, _ := rpcErrorCode(t, "at-bound", r.body); r.status != http.StatusOK || code != 0 {
			t.Fatalf("a query of exactly %d characters was refused: %d %s", maxChars, r.status, r.body)
		}
		for _, q := range []string{strings.Repeat("a", maxChars+1), strings.Repeat("\u00e9", maxChars+1)} {
			r := l.do(t, http.MethodPost, tok, recallRPC(2, q))
			if code, _ := rpcErrorCode(t, "over-bound", r.body); code != -32602 {
				t.Fatalf("an over-bound query (%d bytes) = %d %s, want JSON-RPC -32602", len(q), r.status, r.body)
			}
		}
	})

	t.Run("the (limit+1)th call is 429 with Retry-After, writes no row, moves the counter, and another client is unaffected (SCN-109-029)", func(t *testing.T) {
		aLabel, bLabel := "e2e-bounds-rl-a-"+stamp, "e2e-bounds-rl-b-"+stamp
		a := l.mint(t, aLabel, l.audience, "mcp:memory-read", "mcp:data-corpus")
		b := l.mint(t, bLabel, l.audience, "mcp:memory-read", "mcp:data-corpus")
		// The first call is a recall (it writes one ledger row); the rest are
		// cheap tools/list calls that spend the same per-client budget.
		for i := 0; i < limit; i++ {
			body := rpc(i, "tools/list", "")
			if i == 0 {
				body = recallRPC(i, "within budget")
			}
			r := l.do(t, http.MethodPost, a, body)
			if code, _ := rpcErrorCode(t, "in-budget", r.body); r.status != http.StatusOK || code != 0 {
				t.Fatalf("call %d of %d refused: %d %s", i+1, limit, r.status, r.body)
			}
		}
		rows := boundsLedgerRows(t, clientIDFor(aLabel))
		if rows != 1 {
			t.Fatalf("in-budget calls wrote %d ledger rows for A, want exactly the recall's 1", rows)
		}
		limitedBefore := l.metricValue(t, "smackerel_mcp_rate_limited_total")
		r := l.do(t, http.MethodPost, a, recallRPC(99, "over budget"))
		if r.status != http.StatusTooManyRequests {
			t.Fatalf("call %d = %d %s, want 429", limit+1, r.status, r.body)
		}
		if ra, err := strconv.Atoi(r.header.Get("Retry-After")); err != nil || ra < 1 || ra > 60 {
			t.Fatalf("Retry-After = %q, want 1..60 seconds", r.header.Get("Retry-After"))
		}
		if got := boundsLedgerRows(t, clientIDFor(aLabel)); got != rows {
			t.Fatalf("a rate-limited request wrote a ledger row: %d -> %d", rows, got)
		}
		if d := l.metricValue(t, "smackerel_mcp_rate_limited_total") - limitedBefore; d != 1 {
			t.Fatalf("smackerel_mcp_rate_limited_total moved by %v, want 1", d)
		}
		rb := l.do(t, http.MethodPost, b, recallRPC(1, "client b"))
		if code, _ := rpcErrorCode(t, "client-b", rb.body); rb.status != http.StatusOK || code != 0 {
			t.Fatalf("client B was affected by A's budget: %d %s", rb.status, rb.body)
		}
	})

	t.Run("a foreign Origin is refused 403 before credential work, with no detail, no challenge and no row (SCN-109-030)", func(t *testing.T) {
		label := "e2e-bounds-origin-" + stamp
		tok := l.mint(t, label, l.audience, "mcp:memory-read", "mcp:data-corpus")
		reqWithOrigin := func(token string) reply {
			req, err := http.NewRequest(http.MethodPost, l.base+"/mcp", strings.NewReader(recallRPC(1, "q")))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "http://evil.example")
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			return reply{resp.StatusCode, resp.Header, b}
		}
		before := l.metricValue(t, `smackerel_mcp_gate1_denied_total{reason="origin"}`)
		withCred, noCred := reqWithOrigin(tok), reqWithOrigin("")
		if withCred.status != http.StatusForbidden || noCred.status != http.StatusForbidden {
			t.Fatalf("statuses %d / %d, want 403 for both", withCred.status, noCred.status)
		}
		if string(withCred.body) != string(noCred.body) || withCred.header.Get("WWW-Authenticate") != "" {
			t.Fatalf("the refusal depends on the credential or carries a challenge: %q vs %q", withCred.body, noCred.body)
		}
		if strings.Contains(string(withCred.body), "evil") {
			t.Fatalf("the body echoes the origin: %q", withCred.body)
		}
		if n := boundsLedgerRows(t, clientIDFor(label)); n != 0 {
			t.Fatalf("a refused Origin wrote %d ledger rows", n)
		}
		if d := l.metricValue(t, `smackerel_mcp_gate1_denied_total{reason="origin"}`) - before; d != 2 {
			t.Fatalf("gate1_denied{reason=origin} moved by %v, want 2", d)
		}
		// Control: the same credential with no Origin is served by the same stack.
		r := l.do(t, http.MethodPost, tok, recallRPC(2, "q"))
		if code, _ := rpcErrorCode(t, "no-origin", r.body); r.status != http.StatusOK || code != 0 {
			t.Fatalf("a request with no Origin was refused: %d %s", r.status, r.body)
		}
	})

	t.Run("each gate-1 denial moves its own reason counter by exactly one and writes no row (SCN-109-030)", func(t *testing.T) {
		series := func(reason string) string {
			return `smackerel_mcp_gate1_denied_total{reason="` + reason + `"}`
		}
		cases := []struct {
			reason string
			token  string
		}{
			{"missing", ""},
			{"wrong-audience", l.mint(t, "e2e-bounds-g1-aud-"+stamp, "", "mcp:context")},
			{"invalid", "not-a-token"},
		}
		for _, c := range cases {
			before := map[string]float64{}
			for _, other := range []string{"missing", "wrong-audience", "invalid", "client-not-active", "origin"} {
				before[other] = l.metricValue(t, series(other))
			}
			r := l.do(t, http.MethodPost, c.token, rpc(1, "tools/list", ""))
			if r.status != http.StatusUnauthorized {
				t.Fatalf("%s: status %d, want 401", c.reason, r.status)
			}
			for other, was := range before {
				want := was
				if other == c.reason {
					want = was + 1
				}
				if got := l.metricValue(t, series(other)); got != want {
					t.Errorf("%s denial: reason=%s counter = %v, want %v", c.reason, other, got, want)
				}
			}
		}
	})
}
