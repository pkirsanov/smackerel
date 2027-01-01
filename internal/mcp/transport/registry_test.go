package transport

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/mcptest/memreg"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

// SCN-109-P06 / OF-1 step 3: the client's initialize is an authorized ledger
// row with no toolset and no tool, and an initialize that cannot be audited is
// not answered.
func TestInitialize_WritesOneAuthorizedRow_TP_08_06(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	tok := h.mint(t, "client-init", mcptest.Local(capability.ToolsetContext))
	w, out := h.post(t, tok, rpc(1, "initialize", `{"protocolVersion":"2025-11-25"}`))
	if w.Code != http.StatusOK || out["result"] == nil {
		t.Fatalf("initialize = %d %s", w.Code, w.Body.String())
	}
	if len(h.audit.rows) != 1 {
		t.Fatalf("initialize wrote %d ledger rows, want exactly 1", len(h.audit.rows))
	}
	row := h.audit.rows[0]
	if row.ClientID != "client-init" || row.Outcome != refusal.Authorized || row.Toolset != "" || row.Tool != "" || row.DenialReason != "" {
		t.Fatalf("initialize row = %+v; want authorized, no toolset, no tool, no denial", row)
	}

	h.audit.err = errors.New("ledger down")
	w, out = h.post(t, tok, rpc(2, "initialize", `{}`))
	if out["result"] != nil || out["error"] == nil {
		t.Fatalf("an unauditable initialize was answered: %s", w.Body.String())
	}
}

// Revocation is effective on the very next request with no reconnect, and the
// same credential regains nothing (OF-5 steps 1-2, TP-08-03).
func TestRevokedClientIsRejectedOnNextRequest_TP_08_03(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	tok := h.mint(t, "client-rev", mcptest.Local(capability.ToolsetContext))
	if w, _ := h.post(t, tok, rpc(1, "initialize", `{}`)); w.Code != http.StatusOK {
		t.Fatalf("initialize = %d", w.Code)
	}
	if w, out := h.post(t, tok, rpc(2, "tools/list", "")); w.Code != http.StatusOK || out["result"] == nil {
		t.Fatalf("pre-revocation tools/list = %d", w.Code)
	}
	calls := h.calls["smackerel_daily_brief"]
	h.reg.Revoke("client-rev")
	for i, body := range []string{rpc(3, "tools/list", ""), rpc(4, "tools/call", `{"name":"smackerel_daily_brief"}`), rpc(5, "ping", "")} {
		w, _ := h.post(t, tok, body)
		if w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") == "" {
			t.Fatalf("request %d after revocation = %d challenge=%q; want 401 with a challenge", i, w.Code, w.Header().Get("WWW-Authenticate"))
		}
	}
	if h.calls["smackerel_daily_brief"] != calls {
		t.Fatal("a tool ran for a revoked client")
	}
}

// A grant withdrawn in the registry is gone on the next request while every
// other granted toolset stays intact (OF-2 step 5).
func TestGrantRevocationIsPerRequestAndPartial_TP_08_04(t *testing.T) {
	h := newHarness(t, func(h *harness) []capability.Descriptor {
		recall := tool(h, "smackerel_recall", capability.ToolsetMemoryRead, capability.EgressLocal, true, okFn)
		recall.RequiredData = []capability.DataScope{capability.DataScopeCorpus}
		return []capability.Descriptor{
			tool(h, "smackerel_daily_brief", capability.ToolsetContext, capability.EgressLocal, true, okFn),
			recall,
		}
	})
	tok := h.mint(t, "client-p", mcptest.Local(capability.ToolsetContext, capability.ToolsetMemoryRead).WithCorpus())
	names := func() string {
		_, out := h.post(t, tok, rpc(1, "tools/list", ""))
		var ns []string
		for _, x := range out["result"].(map[string]any)["tools"].([]any) {
			ns = append(ns, x.(map[string]any)["name"].(string))
		}
		return strings.Join(ns, ",")
	}
	if got := names(); got != "smackerel_daily_brief,smackerel_recall" {
		t.Fatalf("granted list = %q", got)
	}
	h.reg.Update("client-p", func(s *mcptest.ClientSpec) { s.Corpus = false })
	if got := names(); got != "smackerel_daily_brief" {
		t.Fatalf("after revoking the corpus scope: %q; want memory tools gone and context intact", got)
	}
	_, out := h.post(t, tok, rpc(2, "tools/call", `{"name":"smackerel_recall"}`))
	if e, _ := out["error"].(map[string]any); e == nil || e["code"].(float64) != -32601 {
		t.Fatalf("revoked-corpus invocation = %v; want method-not-found", out)
	}
}

// TP-08-09 (unit half): registry outage is HTTP 503 with no challenge and no
// tool execution; recovery needs no restart. Unknown / revoked / jti-mismatch
// are byte-identical to a bad signature.
func TestRegistryOutageIs503NoChallenge_AndNotActiveIsByteIdentical_TP_08_09(t *testing.T) {
	h := newHarness(t, contextOnlyManifest)
	tok := h.mint(t, "client-out", mcptest.Local(capability.ToolsetContext))
	h.reg.SetUnavailable(memreg.ErrDown)
	w, _ := h.post(t, tok, rpc(1, "tools/call", `{"name":"smackerel_daily_brief"}`))
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("WWW-Authenticate") != "" {
		t.Fatalf("outage = %d challenge=%q; want 503 and no challenge", w.Code, w.Header().Get("WWW-Authenticate"))
	}
	if h.calls["smackerel_daily_brief"] != 0 {
		t.Fatal("a tool ran during a registry outage")
	}
	h.reg.SetUnavailable(nil)
	if w, _ := h.post(t, tok, rpc(2, "tools/list", "")); w.Code != http.StatusOK {
		t.Fatalf("after recovery = %d", w.Code)
	}

	bad, _ := h.post(t, "v4.public.not-a-token", rpc(3, "tools/list", ""))
	unknown, _ := h.post(t, h.fx.MintBound(t, "ghost", "jti-ghost"), rpc(3, "tools/list", ""))
	mismatch, _ := h.post(t, h.fx.MintBound(t, "client-out", "another-jti"), rpc(3, "tools/list", ""))
	h.reg.Revoke("client-out")
	revoked, _ := h.post(t, tok, rpc(3, "tools/list", ""))
	for name, w := range map[string]*struct {
		code int
		chal string
		body string
	}{
		"unknown":  {unknown.Code, unknown.Header().Get("WWW-Authenticate"), unknown.Body.String()},
		"mismatch": {mismatch.Code, mismatch.Header().Get("WWW-Authenticate"), mismatch.Body.String()},
		"revoked":  {revoked.Code, revoked.Header().Get("WWW-Authenticate"), revoked.Body.String()},
	} {
		if w.code != bad.Code || w.chal != bad.Header().Get("WWW-Authenticate") || w.body != bad.Body.String() {
			t.Errorf("%s: (%d, %q, %q) differs from a bad signature (%d, %q, %q)", name, w.code, w.chal, w.body, bad.Code, bad.Header().Get("WWW-Authenticate"), bad.Body.String())
		}
	}
}
