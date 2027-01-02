package transport

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

type spyPeople struct {
	calls int
	p     projection.Person
}

func (s *spyPeople) Lookup(context.Context, capability.PersonQuery) (projection.Person, bool, error) {
	s.calls++
	return s.p, true, nil
}

func personHarness(t *testing.T, sp *spyPeople) *harness {
	t.Helper()
	return newHarness(t, func(*harness) []capability.Descriptor {
		ds, err := capability.PersonManifest(capability.PersonDeps{People: sp, CandidateLimit: 5, ToolTimeout: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		return ds
	})
}

const personCall = `{"name":"smackerel_person_context","arguments":{"person_id":"p_1"}}`

// TP-04-02 over the real transport: an ungranted call is method-not-found,
// byte-identical to a never-existing name, the domain service is NEVER entered,
// and the one ledger row carries unauthorized-toolset.
func TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02(t *testing.T) {
	sp := &spyPeople{}
	h := personHarness(t, sp)
	tok := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
	a := rawPost(h, tok, rpc(7, "tools/call", personCall), nil)
	b := rawPost(h, tok, rpc(7, "tools/call", `{"name":"totally.nonexistent","arguments":{"person_id":"p_1"}}`), nil)
	if string(a) != string(b) || !strings.Contains(string(a), "-32601") {
		t.Fatalf("ungranted vs nonexistent differ or are not method-not-found:\n%s\n%s", a, b)
	}
	if sp.calls != 0 {
		t.Fatalf("the person service was entered %d times for an ungranted client", sp.calls)
	}
	if len(h.audit.rows) != 2 {
		t.Fatalf("ledger rows = %+v", h.audit.rows)
	}
	for _, r := range h.audit.rows {
		if r.Outcome != refusal.UnauthorizedToolset || r.DenialReason != refusal.UnauthorizedToolset {
			t.Fatalf("denial row = %+v, want unauthorized-toolset", r)
		}
	}
	list := string(rawPost(h, tok, rpc(1, "tools/list", ""), nil))
	if strings.Contains(list, "smackerel_person_context") {
		t.Fatalf("ungranted client sees the tool: %s", list)
	}
}

// SCN-109-004 slice over the real transport: a granted client gets service
// output in structuredContent with no content_raw, and one authorized row.
func TestPersonContext_GrantedReturnsServiceOutput(t *testing.T) {
	sp := &spyPeople{p: projection.Person{PersonID: "p_1", DisplayName: "Ada Lovelace", Organization: "Analytical Engines", InteractionCount: 4, ArtifactCount: 2}}
	h := personHarness(t, sp)
	tok := h.mint(t, "client-p", mcptest.Local(capability.ToolsetPersonContext))
	out := string(rawPost(h, tok, rpc(1, "tools/call", personCall), nil))
	if !strings.Contains(out, "Ada Lovelace") || strings.Contains(out, `"isError":true`) || strings.Contains(out, "content_raw") {
		t.Fatalf("person result: %s", out)
	}
	if !strings.Contains(out, "smackerel://person/p_1") {
		t.Fatalf("resource_link missing: %s", out)
	}
	if sp.calls != 1 || len(h.audit.rows) != 1 || h.audit.rows[0].Outcome != refusal.Authorized || h.audit.rows[0].Tool != "smackerel_person_context" {
		t.Fatalf("calls=%d rows=%+v", sp.calls, h.audit.rows)
	}
	list := string(rawPost(h, tok, rpc(2, "tools/list", ""), nil))
	if !strings.Contains(list, "smackerel_person_context") {
		t.Fatalf("granted client does not see the tool: %s", list)
	}
}
