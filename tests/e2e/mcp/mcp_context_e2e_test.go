//go:build e2e

// Spec 109 SCOPE-02 — TP-02-06 against the LIVE disposable stack: persistent
// regression for SCN-109-003 (deterministic, credential-scoped discovery) and
// SCN-109-004 (no fabricated capability: none of the 19 general-registry
// non-capabilities is ever served).
package mcp_e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/agent"

	// Side-effect imports register the 7 noop_* and 12 constant-success
	// recommendation tools in the general agent registry, so the live manifest
	// can be compared against the real set of non-capabilities.
	_ "github.com/smackerel/smackerel/internal/annotation"
	_ "github.com/smackerel/smackerel/internal/digest"
	_ "github.com/smackerel/smackerel/internal/intelligence"
	_ "github.com/smackerel/smackerel/internal/recommendation/tools"
	_ "github.com/smackerel/smackerel/internal/retrieval/evergreen"
)

// freshConn issues one request over a brand-new TCP connection (keep-alives
// off), so "distinct connections" is literal.
func (l live) freshConn(t *testing.T, token, body string) []byte {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, l.base+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	cli := &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := cli.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return buf.Bytes()
}

func TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06(t *testing.T) {
	l := newLive(t)
	tok := l.mint(t, "e2e-ctx-"+time.Now().UTC().Format("150405.000000"), l.audience, "mcp:context")

	var first []byte
	for i := 0; i < 8; i++ {
		got := l.freshConn(t, tok, rpc(1, "tools/list", ""))
		if first == nil {
			first = got
			continue
		}
		if !bytes.Equal(got, first) {
			t.Fatalf("tools/list differs between connections (call %d):\n%s\n%s", i, first, got)
		}
	}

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
	if err := json.Unmarshal(first, &parsed); err != nil {
		t.Fatalf("tools/list is not JSON-RPC: %v: %s", err, first)
	}
	var names []string
	for _, tl := range parsed.Result.Tools {
		names = append(names, tl.Name)
		a := tl.Annotations
		if !a.ReadOnly || a.Destructive || !a.Idempotent || a.OpenWorld {
			t.Errorf("%s annotations %+v differ from the D5 row", tl.Name, a)
		}
	}
	// SCN-109-003 client A: only context tools, in D5 row order.
	if want := "smackerel_active_topics,smackerel_daily_brief,smackerel_server_context"; strings.Join(names, ",") != want {
		t.Fatalf("client A sees %v, want %s", names, want)
	}

	// SCN-109-004: none of the 19 general-registry non-capabilities, and no
	// name that the general registry holds at all.
	served := map[string]bool{}
	for _, n := range names {
		served[n] = true
	}
	noop, rec := 0, 0
	for _, tl := range agent.All() {
		if strings.HasPrefix(tl.Name, "noop_") {
			noop++
		}
		if strings.HasPrefix(tl.Name, "recommendation_") {
			rec++
		}
		if served[tl.Name] {
			t.Errorf("general-registry tool %q is served over MCP", tl.Name)
		}
	}
	if noop != 7 || rec != 12 {
		t.Fatalf("registry fixture drifted: %d noop_*, %d recommendation_* (want 7 and 12); the isolation check would be vacuous", noop, rec)
	}
	// And the live server refuses every one of them by name.
	for _, tl := range agent.All() {
		if !strings.HasPrefix(tl.Name, "noop_") && !strings.HasPrefix(tl.Name, "recommendation_") {
			continue
		}
		raw := l.freshConn(t, tok, rpc(2, "tools/call", `{"name":"`+tl.Name+`","arguments":{}}`))
		if !bytes.Contains(raw, []byte(`"code":-32601`)) {
			t.Errorf("calling non-capability %q was not method-not-found: %s", tl.Name, raw)
		}
	}

	// Every advertised tool is backed by a real service: invoke each one live.
	for _, n := range names {
		raw := l.freshConn(t, tok, rpc(3, "tools/call", `{"name":"`+n+`","arguments":{}}`))
		var r struct {
			Result struct {
				IsError           bool           `json:"isError"`
				StructuredContent map[string]any `json:"structuredContent"`
			} `json:"result"`
		}
		if err := json.Unmarshal(raw, &r); err != nil || r.Result.IsError || r.Result.StructuredContent == nil {
			t.Fatalf("live call to %s failed: err=%v %s", n, err, raw)
		}
		if n == "smackerel_server_context" {
			g, _ := r.Result.StructuredContent["granted_toolsets"].([]any)
			if len(g) != 1 || g[0] != "context" {
				t.Fatalf("server_context granted_toolsets = %v, want [context] for this credential", g)
			}
		}
	}
}
