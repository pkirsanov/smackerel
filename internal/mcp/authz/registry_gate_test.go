package authz

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

func gate1bVerifier(t *testing.T) (mcptest.Fixture, *testRegistry, *Verifier) {
	t.Helper()
	fx := mcptest.NewFixture(t, testAudience)
	reg := newTestRegistry()
	v, err := NewVerifier(fx.VerifyOptions(), testAudience, reg)
	if err != nil {
		t.Fatal(err)
	}
	return fx, reg, v
}

// Gate 1b (D-08-2): a token that verifies and carries the MCP audience but
// names no active client is refused, and the three cases - unknown client,
// revoked client, jti that is not the registered credential - answer with the
// SAME challenge bytes as a token that did not verify.
func TestGate1b_NotActiveIsIndistinguishableFromBadToken_TP_08_09(t *testing.T) {
	fx, reg, v := gate1bVerifier(t)
	id, tok := fx.MintClient(t, reg, "client-ok", mcptest.Local(capability.ToolsetContext))
	if _, err := v.Verify(reqWithBearer(tok)); err != nil {
		t.Fatalf("control: an active client must resolve: %v", err)
	}

	unknown := fx.MintBound(t, "no-such-client", "jti-unknown")
	mismatch := fx.MintBound(t, id, "some-other-jti-for-the-same-sub")
	reg.clients[id].revoked = true
	revoked := tok

	bad := reqWithBearer("v4.public.not-a-token")
	_, badErr := v.Verify(bad)
	if !errors.Is(badErr, ErrInvalidCredential) {
		t.Fatalf("control: garbage token err=%v", badErr)
	}
	want := Challenge(badErr)
	for name, raw := range map[string]string{"unknown client": unknown, "revoked client": revoked, "jti mismatch": mismatch} {
		_, err := v.Verify(reqWithBearer(raw))
		if !errors.Is(err, ErrClientNotActive) {
			t.Errorf("%s: err=%v, want ErrClientNotActive", name, err)
			continue
		}
		if got := Challenge(err); got != want {
			t.Errorf("%s: challenge %q differs from the bad-token challenge %q (existence oracle)", name, got, want)
		}
	}
}

// A registry outage is not a credential problem: it is ErrRegistryUnavailable,
// never ErrClientNotActive, so the transport can answer 503 and not 401.
func TestGate1b_RegistryFailureIsUnavailableNotUnauthorized_TP_08_09(t *testing.T) {
	fx, reg, v := gate1bVerifier(t)
	_, tok := fx.MintClient(t, reg, "client-ok", mcptest.Local(capability.ToolsetContext))
	reg.down = errors.New("connection refused")
	_, err := v.Verify(reqWithBearer(tok))
	if !errors.Is(err, ErrRegistryUnavailable) || errors.Is(err, ErrClientNotActive) {
		t.Fatalf("err=%v, want ErrRegistryUnavailable and not ErrClientNotActive", err)
	}
	if ch := Challenge(err); ch != `Bearer realm="smackerel-mcp"` {
		t.Fatalf("an outage must not claim the token is bad: challenge %q", ch)
	}
	// Recovery needs no restart and no cache flush.
	reg.down = nil
	if _, err := v.Verify(reqWithBearer(tok)); err != nil {
		t.Fatalf("after recovery: %v", err)
	}
}

// Scope claims are identity noise: they are never a grant. A token carrying
// every mcp:* claim for a client holding NO grants sees the grant-free baseline,
// and the same claims never widen a client that does have grants (TP-08-03).
func TestScopeClaimsAreNeverGrants_TP_08_03(t *testing.T) {
	everyClaim := []string{"mcp:context", "mcp:memory-read", "mcp:person-context", "mcp:graph-read", "mcp:hospitality-read",
		"mcp:data-corpus", "mcp:egress-remote-inference", "mcp:locality-remote-inference", "mcp:source-gmail", ScopeEgressRemoteGrant}
	manifest := fourToolsetManifest(t, true)
	for i := range manifest {
		manifest[i].Readiness = func(context.Context) capability.Readiness { return capability.Readiness{Available: true} }
	}

	fx, reg, v := gate1bVerifier(t)
	_, none := fx.MintClientWithScopes(t, reg, "claims-only", mcptest.ClientSpec{}, everyClaim...)
	c, err := v.Verify(reqWithBearer(none))
	if err != nil {
		t.Fatalf("a bound credential must resolve: %v", err)
	}
	if len(c.Toolsets) != 0 || len(c.DataScopes) != 0 || c.RemoteGranted || c.Locality != capability.EgressLocal || len(c.AllowedSources) != 0 {
		t.Fatalf("claims leaked into the credential: %+v", c)
	}
	if got := List(context.Background(), manifest, c); len(got) != 0 {
		t.Fatalf("a client with no registry grant sees %d tools from claims alone", len(got))
	}
	if d := Authorize(context.Background(), manifest, c, "smackerel_daily_brief"); d.Disposition != MethodNotFound {
		t.Fatalf("claims-only client invoked a granted-toolset tool: %+v", d)
	}

	// The same claims do not widen a client that has SOME grants.
	_, some := fx.MintClientWithScopes(t, reg, "claims-plus-grant", mcptest.Local(capability.ToolsetContext), everyClaim...)
	c2, err := v.Verify(reqWithBearer(some))
	if err != nil {
		t.Fatal(err)
	}
	if len(c2.Toolsets) != 1 || c2.Toolsets[0] != capability.ToolsetContext || c2.HasData(capability.DataScopeCorpus) || c2.RemoteGranted {
		t.Fatalf("claims widened a registry grant set: %+v", c2)
	}
}

func TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04(t *testing.T) {
	ctx := context.Background()
	pinned := fourToolsetManifest(t, true)
	for i := range pinned {
		pinned[i].Readiness = func(context.Context) capability.Readiness { return capability.Readiness{Available: true} }
	}
	all := capability.ToolsetOrdinals
	combos := 0
	for mask := 0; mask < 1<<len(all); mask++ {
		for _, corpus := range []bool{false, true} {
			for _, granted := range []bool{false, true} {
				for _, loc := range []capability.EgressClass{capability.EgressLocal, capability.EgressRemote} {
					var ts []capability.ToolsetID
					for b, id := range all {
						if mask&(1<<b) != 0 {
							ts = append(ts, id)
						}
					}
					spec := mcptest.ClientSpec{Locality: loc, Toolsets: ts, Corpus: corpus, RemoteGranted: granted}
					name := fmt.Sprintf("toolsets=%v corpus=%v granted=%v locality=%s", ts, corpus, granted, loc)
					c := NewCredential(resolvedFromSpec("client-x", spec), "jti-x")
					combos++

					listed := map[capability.ToolID]bool{}
					for _, d := range List(ctx, pinned, c) {
						listed[d.ID] = true
					}
					eff := Effective(pinned, c)
					if len(eff) != len(pinned) {
						t.Fatalf("%s: Effective returned %d rows for %d tools", name, len(eff), len(pinned))
					}
					for _, e := range eff {
						if e.Listed != listed[e.ID] {
							t.Errorf("%s: %s operator Listed=%v but client tools/list has it=%v", name, e.ID, e.Listed, listed[e.ID])
						}
						dec := Authorize(ctx, pinned, c, string(e.ID))
						if e.Invocation != dec.Disposition || e.Token != dec.Token {
							t.Errorf("%s: %s effective=(%v,%s) authorize=(%v,%s)", name, e.ID, e.Invocation, e.Token, dec.Disposition, dec.Token)
						}
						if e.Operator != dec.Operator {
							t.Errorf("%s: %s operator reason %q differs from Decision.Operator %q", name, e.ID, e.Operator, dec.Operator)
						}
						if e.Invocation != Allow && e.Operator == "" {
							t.Errorf("%s: %s is refused but carries no operator reason", name, e.ID)
						}
					}
				}
			}
		}
	}
	if combos != 256 {
		t.Fatalf("property ran %d combinations, want 256 (2^5 toolsets x corpus x grant x locality)", combos)
	}
}

// memory-read granted WITHOUT the corpus data scope: the operator view says why
// (an operator-side reason), while the client-facing token is the same
// unauthorized-toolset a missing toolset gives (Case A, R-109-UX12).
func TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04(t *testing.T) {
	pinned := fourToolsetManifest(t, true)
	c := NewCredential(resolvedFromSpec("c", mcptest.Local(capability.ToolsetContext, capability.ToolsetMemoryRead)), "j")
	var sawMemory bool
	for _, e := range Effective(pinned, c) {
		if e.Toolset != capability.ToolsetMemoryRead {
			continue
		}
		sawMemory = true
		if e.Listed || e.Operator != "corpus data scope not granted" || e.Token != refusal.UnauthorizedToolset {
			t.Errorf("%s: %+v; want unlisted with the corpus operator reason and the Case A token", e.ID, e)
		}
	}
	if !sawMemory {
		t.Fatal("manifest has no memory-read tools; the fixture cannot prove the inert row")
	}
}
