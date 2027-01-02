package authz

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

func memoryManifest(t *testing.T) []capability.Descriptor {
	t.Helper()
	ms, err := capability.MemoryManifest(capability.MemoryDeps{Memory: nopMemory{}, RecallLimit: 5, QueryMaxChars: 64, ToolTimeout: time.Second})
	if err != nil {
		t.Fatalf("MemoryManifest: %v", err)
	}
	return ms
}

type nopMemory struct{ capability.MemorySource }

// credFor builds a Credential the way the request path does: a real MCP
// audience token, gate 1, then gate 1b against a registry holding the spec.
func credFor(t *testing.T, spec mcptest.ClientSpec) Credential {
	t.Helper()
	fx := mcptest.NewFixture(t, testAudience)
	reg := newTestRegistry()
	v, err := NewVerifier(fx.VerifyOptions(), testAudience, reg)
	if err != nil {
		t.Fatal(err)
	}
	_, tok := fx.MintClient(t, reg, "client-x", spec)
	c, err := v.Verify(reqWithBearer(tok))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	return c
}

// TP-03-02 (T12) — a client granted memory-read but NOT the corpus data scope
// experiences Case A exactly: omitted from discovery, method-not-found on call,
// the SAME ledger token as a missing toolset grant. Adversarial: the natural
// implementation ignores the data scope (the tool is listed and runs) or emits
// a distinct client-visible token.
func TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02(t *testing.T) {
	ctx := context.Background()
	m := memoryManifest(t)
	noCorpus := credFor(t, mcptest.Local(capability.ToolsetMemoryRead))            // toolset, no data scope
	noToolset := credFor(t, mcptest.Local(capability.ToolsetContext).WithCorpus()) // data scope, no toolset
	both := credFor(t, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())   // the full intersection
	neither := credFor(t, mcptest.Local(capability.ToolsetContext))                // nothing

	if got := List(ctx, m, noCorpus); len(got) != 0 {
		t.Fatalf("memory tools listed for a client WITHOUT the corpus data scope: %v", got)
	}
	if got := List(ctx, m, both); len(got) != 2 {
		t.Fatalf("a client with toolset AND data scope sees %d tools, want 2", len(got))
	}
	if got := GrantedStatuses(ctx, m, noCorpus); len(got) != 0 {
		t.Fatalf("server_context would disclose memory tools without the corpus scope: %v", got)
	}

	for _, name := range []string{string(capability.ToolRecall), string(capability.ToolGetArtifact)} {
		a := Authorize(ctx, m, noCorpus, name)
		b := Authorize(ctx, m, noToolset, name)
		c := Authorize(ctx, m, neither, name)
		for label, d := range map[string]Decision{"corpus-denied": a, "toolset-denied": b, "neither": c} {
			if d.Disposition != MethodNotFound || d.Token != refusal.UnauthorizedToolset {
				t.Errorf("%s %s: %+v, want MethodNotFound with the unauthorized-toolset token", name, label, d)
			}
		}
		// Operator-side granularity exists and names the corpus scope, but it
		// is NOT a client-visible token: the seven-token vocabulary is closed.
		if !strings.Contains(a.Operator, "corpus data scope") || strings.Contains(b.Operator, "corpus") {
			t.Errorf("%s operator detail = %q / %q; corpus denial must be named operator-side only", name, a.Operator, b.Operator)
		}
		if a.Token != b.Token {
			t.Errorf("client-visible token differs between corpus denial (%s) and toolset denial (%s): existence oracle", a.Token, b.Token)
		}
	}
	if d := Authorize(ctx, m, both, string(capability.ToolRecall)); d.Disposition != Allow {
		t.Fatalf("the full intersection must be allowed, got %+v", d)
	}
}

// The grant model has exactly three kinds; data-scope is a third Grant kind,
// not a second grant system, and corpus is its only member.
func TestGrantKinds_ThirdKindDataScope(t *testing.T) {
	if len(GrantKinds) != 3 {
		t.Fatalf("GrantKinds = %v, want exactly toolset, data-scope, egress-class", GrantKinds)
	}
	c := credFor(t, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus().Granted())
	seen := map[GrantKind]string{}
	for _, g := range c.Grants() {
		seen[g.Kind] = g.Value
	}
	if seen[GrantToolset] != "memory-read" || seen[GrantDataScope] != "corpus" || seen[GrantEgressClass] != "remote-inference" {
		t.Fatalf("Grants() = %v", c.Grants())
	}
	if capability.DataScopeCorpus != "corpus" {
		t.Fatal("corpus is the only data scope today")
	}
}

// F-109-006: source narrowing comes only from the presented credential.
func TestSourceFilter_FromCredentialClaimsOnly(t *testing.T) {
	if f := credFor(t, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus()).SourceFilter(); f.Restrict || len(f.Allowed) != 0 {
		t.Fatalf("no source claim must be unrestricted, got %+v", f)
	}
	f := credFor(t, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus().OnlySources("gmail", "keep")).SourceFilter()
	if !f.Restrict || len(f.Allowed) != 2 || f.Allowed[0] != "gmail" || f.Allowed[1] != "keep" {
		t.Fatalf("source claims = %+v", f)
	}
	c := credFor(t, mcptest.Local(capability.ToolsetMemoryRead).OnlySources("gmail"))
	if c.HasToolset("source-gmail") {
		t.Fatal("a source claim must not be parsed as a toolset grant")
	}
}
