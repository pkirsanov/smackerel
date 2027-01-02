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

type nopGraph struct{ capability.GraphSource }

// fourToolsetManifest registers context, memory-read, person-context and
// graph-read together: with only one opt-in toolset a "names exactly one
// scope" assertion is trivially satisfied and cannot detect a catalog leak.
func fourToolsetManifest(t *testing.T, graphReady bool) []capability.Descriptor {
	t.Helper()
	cm, err := capability.ContextManifest(capability.ContextDeps{
		ActiveTopicsLimit: 3, ToolTimeout: time.Second, ServerName: "smackerel", ServerVersion: "t",
	})
	if err != nil {
		t.Fatal(err)
	}
	mm, err := capability.MemoryManifest(capability.MemoryDeps{Memory: nopMemory{}, RecallLimit: 3, QueryMaxChars: 64, ToolTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	pm, err := capability.PersonManifest(capability.PersonDeps{People: nopPeople{}, CandidateLimit: 5, ToolTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	var src capability.GraphSource
	if graphReady {
		src = nopGraph{}
	}
	gm, err := capability.GraphManifest(capability.GraphDeps{Graph: src, GraphLimit: 3, ToolTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	m, err := capability.Manifest(cm, mm, pm, gm)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

var graphToolNames = []string{string(capability.ToolGraphNeighbors), string(capability.ToolGraphTopic)}

// TP-05-02 (SCN-109-010, SCN-109-003 graph-read slice) — the challenge is
// emitted ONLY for a gate-4 denial. A gate-2 denial (toolset not granted) and a
// gate-3 denial (granted but not ready) both return MethodNotFound with an
// EMPTY challenge, and are byte-identical to a never-existing name. Adversarial:
// an implementation that emits a challenge on every denial passes a naive
// "challenge present" test and fails here, because it would make the challenge
// an existence oracle for tools the credential cannot see.
func TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02(t *testing.T) {
	ctx := context.Background()
	m := fourToolsetManifest(t, true)
	for _, name := range graphToolNames {
		// Gate 2: context-only credential.
		ctxOnly := credFor(t, mcptest.Local(capability.ToolsetContext))
		d2 := Authorize(ctx, m, ctxOnly, name)
		if d2.Disposition != MethodNotFound || d2.Token != refusal.UnauthorizedToolset {
			t.Fatalf("gate 2 %s: %+v", name, d2)
		}
		if c := StepUpChallenge(d2); c != "" {
			t.Errorf("gate-2 denial of %s carries a challenge %q: existence oracle", name, c)
		}
		// Case A is byte-identical to a name that never existed.
		ghost := Authorize(ctx, m, ctxOnly, "totally.nonexistent")
		if StepUpChallenge(ghost) != "" || ghost.Disposition != d2.Disposition || ghost.Token != d2.Token {
			t.Errorf("ghost %+v differs from gate-2 %+v", ghost, d2)
		}
		// Gate 3: granted, but the graph service is not wired.
		nr := fourToolsetManifest(t, false)
		granted := credFor(t, mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead))
		d3 := Authorize(ctx, nr, granted, name)
		if d3.Disposition != MethodNotFound || d3.Token != refusal.CapabilityUnavailable {
			t.Fatalf("gate 3 %s: %+v", name, d3)
		}
		if c := StepUpChallenge(d3); c != "" {
			t.Errorf("gate-3 denial of %s carries a challenge %q", name, c)
		}
		// Allow: no denial, no challenge.
		if a := Authorize(ctx, m, granted, name); a.Disposition != Allow || StepUpChallenge(a) != "" {
			t.Errorf("granted %s: %+v challenge=%q", name, a, StepUpChallenge(a))
		}
		// Gate 4: graph-read granted, remote locality, no remote grant.
		remote := credFor(t, mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead).Remote())
		d4 := Authorize(ctx, m, remote, name)
		if d4.Disposition != EgressDenied || d4.Token != refusal.UnauthorizedEgressClass {
			t.Fatalf("gate 4 %s: %+v", name, d4)
		}
		c := StepUpChallenge(d4)
		if c == "" {
			t.Fatalf("gate-4 denial of %s carries no challenge", name)
		}
		if n := strings.Count(c, `scope="`); n != 1 || !strings.Contains(c, `scope="`+ScopeEgressRemoteGrant+`"`) {
			t.Errorf("challenge %q must name exactly one scope (%s)", c, ScopeEgressRemoteGrant)
		}
		// Gate order: a remote client WITHOUT the toolset still gets Case A.
		bare := credFor(t, mcptest.Local(capability.ToolsetContext).Remote())
		if d := Authorize(ctx, m, bare, name); d.Disposition != MethodNotFound || StepUpChallenge(d) != "" {
			t.Errorf("remote client without graph-read got %+v challenge=%q: gate 4 ran before gate 2", d, StepUpChallenge(d))
		}
	}
	// No registered scope name appears in the challenge (no catalogue).
	remote := credFor(t, mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead).Remote())
	c := StepUpChallenge(Authorize(ctx, m, remote, graphToolNames[0]))
	for _, other := range []string{"memory-read", "person-context", "corpus", "hospitality-read", "graph-read", "context"} {
		if strings.Contains(c, other) {
			t.Errorf("challenge %q leaks scope name %q", c, other)
		}
	}
	// Visibility: graph tools appear only for a credential holding the grant.
	for _, d := range List(ctx, m, credFor(t, mcptest.Local(capability.ToolsetContext))) {
		if d.Toolset == capability.ToolsetGraphRead {
			t.Fatalf("context-only credential is shown %s", d.ID)
		}
	}
	seen := 0
	for _, d := range List(ctx, m, credFor(t, mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead))) {
		if d.Toolset == capability.ToolsetGraphRead {
			seen++
		}
	}
	if seen != 2 {
		t.Fatalf("graph-read holder sees %d graph tools, want 2", seen)
	}
	// The data scope alone grants nothing.
	if d := Authorize(ctx, m, credFor(t, mcptest.Local(capability.ToolsetContext).WithCorpus()), graphToolNames[0]); d.Disposition != MethodNotFound {
		t.Fatalf("corpus data scope must not open graph-read: %+v", d)
	}
}
