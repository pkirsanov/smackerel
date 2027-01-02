package authz

import (
	"context"
	"errors"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

// mismatchResolver answers for a DIFFERENT client than the one asked about.
type mismatchResolver struct{ answerFor string }

func (m mismatchResolver) Resolve(_ context.Context, clientID, _ string) (ResolvedClient, error) {
	return ResolvedClient{ClientID: m.answerFor, Toolsets: []capability.ToolsetID{capability.ToolsetContext}, Locality: capability.EgressLocal}, nil
}

// TP-08-13 (F-109-AUD-14) — a token whose sub is client A, against a resolver
// that answers with client B, is refused exactly as a bad token: the same error
// class (ErrClientNotActive, which shares the invalid-token challenge byte for
// byte) and no credential. Mutation: dropping the `rc.ClientID != parsed.UserID`
// check in Verify turns this red (the credential for B would be returned).
func TestTP_08_13_ResolverAnsweringForAnotherClientIsRefusedAsBadToken(t *testing.T) {
	fx := mcptest.NewFixture(t, testAudience)
	reg := newTestRegistry()
	_, tokA := fx.MintClient(t, reg, "client-a", mcptest.Local(capability.ToolsetContext))

	v, err := NewVerifier(fx.VerifyOptions(), testAudience, mismatchResolver{answerFor: "client-b"})
	if err != nil {
		t.Fatal(err)
	}
	cred, err := v.Verify(reqWithBearer(tokA))
	if !errors.Is(err, ErrClientNotActive) {
		t.Fatalf("err = %v, want ErrClientNotActive", err)
	}
	if cred.ClientID != "" || len(cred.Toolsets) != 0 {
		t.Fatalf("a credential was returned for a mismatched resolver answer: %+v", cred)
	}
	// Refused exactly as a bad token: the same challenge bytes as a token that
	// did not verify.
	_, badErr := v.Verify(reqWithBearer("not-a-token"))
	if Challenge(err) != Challenge(badErr) {
		t.Fatalf("challenge differs from a bad token's:\n%q\n%q", Challenge(err), Challenge(badErr))
	}
	// Control: the SAME resolver shape answering for the right client admits, so
	// the refusal above is the identity check and not a broken fixture.
	ok, err := NewVerifier(fx.VerifyOptions(), testAudience, mismatchResolver{answerFor: "client-a"})
	if err != nil {
		t.Fatal(err)
	}
	if c, err := ok.Verify(reqWithBearer(tokA)); err != nil || c.ClientID != "client-a" {
		t.Fatalf("matching resolver refused: %v %+v", err, c)
	}
}

func derivedManifest() []capability.Descriptor {
	brief := desc("smackerel_daily_brief", capability.ToolsetContext, nil, capability.EgressLocal, true)
	brief.DerivedAcrossSources = true
	topics := desc("smackerel_active_topics", capability.ToolsetContext, nil, capability.EgressLocal, true)
	topics.DerivedAcrossSources = true
	status := desc("smackerel_server_context", capability.ToolsetContext, nil, capability.EgressLocal, true)
	return []capability.Descriptor{topics, brief, status}
}

// TP-02-08 (unit half, F-109-AUD-03) — a source-restricted credential is not
// offered a tool marked DerivedAcrossSources: absent from List, from the
// granted-status report and from the operator's effective view, and a direct
// call is the SAME decision (method-not-found, unauthorized-toolset) as a
// toolset that was never granted. An unrestricted credential is unaffected, so
// the predicate cannot pass by hiding everything. Mutation: deleting the
// `d.DerivedAcrossSources && c.SourceRestricted()` clause in Gate2 turns the
// restricted assertions red.
func TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential(t *testing.T) {
	m := derivedManifest()
	ctx := context.Background()
	grant := []capability.ToolsetID{capability.ToolsetContext}
	free := Credential{ClientID: "free", Toolsets: grant, Locality: capability.EgressLocal}
	onlyS := Credential{ClientID: "s", Toolsets: grant, Locality: capability.EgressLocal, AllowedSources: []string{"src-s"}}
	onlyT := Credential{ClientID: "t", Toolsets: grant, Locality: capability.EgressLocal, AllowedSources: []string{"src-t", "src-u"}}

	names := func(ds []capability.Descriptor) map[string]bool {
		out := map[string]bool{}
		for _, d := range ds {
			out[string(d.ID)] = true
		}
		return out
	}
	if got := names(List(ctx, m, free)); len(got) != 3 {
		t.Fatalf("unrestricted credential must see all three tools, got %v", got)
	}
	for _, c := range []Credential{onlyS, onlyT} {
		got := names(List(ctx, m, c))
		if len(got) != 1 || !got["smackerel_server_context"] {
			t.Errorf("%s: List = %v, want only smackerel_server_context", c.ClientID, got)
		}
		for _, name := range []string{"smackerel_daily_brief", "smackerel_active_topics"} {
			d := Authorize(ctx, m, c, name)
			if d.Disposition != MethodNotFound || d.Token != refusal.UnauthorizedToolset {
				t.Errorf("%s calling %s: %+v, want MethodNotFound/unauthorized-toolset", c.ClientID, name, d)
			}
			if StepUpChallenge(d) != "" {
				t.Errorf("%s calling %s: a challenge was emitted", c.ClientID, name)
			}
		}
		statuses := GrantedStatuses(ctx, m, c)
		if len(statuses) != 1 || statuses[0].ID != "smackerel_server_context" {
			t.Errorf("%s: granted statuses %+v leak a tool that is not offered", c.ClientID, statuses)
		}
		for _, e := range Effective(m, c) {
			if e.ID != "smackerel_server_context" && e.Listed {
				t.Errorf("%s: the effective view lists %s", c.ClientID, e.ID)
			}
		}
	}
	// Same decision as a never-granted toolset (Case A): identical token and
	// disposition, so the client cannot tell the two apart.
	ungranted := Credential{ClientID: "u", Locality: capability.EgressLocal}
	a := Authorize(ctx, m, onlyS, "smackerel_daily_brief")
	b := Authorize(ctx, m, ungranted, "smackerel_daily_brief")
	if a.Disposition != b.Disposition || a.Token != b.Token {
		t.Fatalf("restricted vs ungranted decisions differ: %+v / %+v", a, b)
	}
	if d := Authorize(ctx, m, free, "smackerel_daily_brief"); d.Disposition != Allow {
		t.Fatalf("unrestricted call refused: %+v", d)
	}
}

// The two shipped `context` tools are the ones marked; nothing else is.
func TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics(t *testing.T) {
	ds, err := capability.ContextManifest(capability.ContextDeps{ActiveTopicsLimit: 1, ToolTimeout: 1, ServerName: "s", ServerVersion: "v"})
	if err != nil {
		t.Fatal(err)
	}
	marked := map[string]bool{}
	for _, d := range ds {
		if d.DerivedAcrossSources {
			marked[string(d.ID)] = true
		}
	}
	if len(marked) != 2 || !marked["smackerel_daily_brief"] || !marked["smackerel_active_topics"] {
		t.Fatalf("marked = %v, want exactly the daily brief and the active topics", marked)
	}
}
