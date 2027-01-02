package authz

import (
	"context"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

type nopPeople struct{ capability.PersonSource }

func personAndContextManifest(t *testing.T) []capability.Descriptor {
	t.Helper()
	cm, err := capability.ContextManifest(capability.ContextDeps{
		ActiveTopicsLimit: 3, ToolTimeout: time.Second, ServerName: "smackerel", ServerVersion: "t",
	})
	if err != nil {
		t.Fatal(err)
	}
	pm, err := capability.PersonManifest(capability.PersonDeps{People: nopPeople{}, CandidateLimit: 5, ToolTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	m, err := capability.Manifest(cm, pm)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TP-04-02 (SCN-109-003 person-context slice) — opt-in: a credential granting
// only "context" never sees smackerel_person_context, a never-existing name
// and the ungranted name get byte-identical decisions, and the ledger token is
// unauthorized-toolset. A credential that also holds person-context sees it
// with NO data scope at all (isolating the §4 corpus term).
func TestPersonContext_OptInOmittedAndCaseA_TP_04_02(t *testing.T) {
	ctx := context.Background()
	m := personAndContextManifest(t)
	a := credFor(t, mcptest.Local(capability.ToolsetContext))
	p := credFor(t, mcptest.Local(capability.ToolsetContext, capability.ToolsetPersonContext))
	name := string(capability.ToolPersonContext)

	for _, d := range List(ctx, m, a) {
		if d.ID == capability.ToolPersonContext {
			t.Fatal("client A (context only) was shown smackerel_person_context")
		}
	}
	seen := false
	for _, d := range List(ctx, m, p) {
		if d.ID == capability.ToolPersonContext {
			seen = true
		}
	}
	if !seen {
		t.Fatal("client P (context + person-context, no data scope) is not shown smackerel_person_context")
	}
	if got := GrantedStatuses(ctx, m, a); func() bool {
		for _, s := range got {
			if s.ID == capability.ToolPersonContext {
				return true
			}
		}
		return false
	}() {
		t.Fatal("server_context would disclose person_context to an ungranted credential")
	}

	ungranted := Authorize(ctx, m, a, name)
	ghost := Authorize(ctx, m, a, "totally.nonexistent")
	if ungranted.Disposition != MethodNotFound || ghost.Disposition != MethodNotFound {
		t.Fatalf("dispositions = %v / %v, want MethodNotFound for both", ungranted.Disposition, ghost.Disposition)
	}
	if ungranted.Token != refusal.UnauthorizedToolset {
		t.Fatalf("ledger token = %q, want unauthorized-toolset", ungranted.Token)
	}
	if ungranted.Token != refusal.UnauthorizedToolset || ghost.Token != refusal.UnauthorizedToolset {
		t.Fatalf("client-visible tokens differ (%q vs %q): existence oracle", ungranted.Token, ghost.Token)
	}
	if d := Authorize(ctx, m, p, name); d.Disposition != Allow {
		t.Fatalf("granted client P must be allowed, got %+v", d)
	}
	// The data scope alone grants nothing: corpus access is not person access.
	if d := Authorize(ctx, m, credFor(t, mcptest.Local(capability.ToolsetContext).WithCorpus()), name); d.Disposition != MethodNotFound {
		t.Fatalf("corpus data scope alone must not open person-context, got %+v", d)
	}
}
