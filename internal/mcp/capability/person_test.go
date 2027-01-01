package capability

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/mcp/projection"
)

type fakePeople struct {
	calls int
	last  PersonQuery
	p     projection.Person
	ok    bool
	err   error
}

func (f *fakePeople) Lookup(_ context.Context, q PersonQuery) (projection.Person, bool, error) {
	f.calls++
	f.last = q
	return f.p, f.ok, f.err
}

func personDescriptor(t *testing.T, src PersonSource) Descriptor {
	t.Helper()
	ds, err := PersonManifest(PersonDeps{People: src, ToolTimeout: time.Second})
	if err != nil {
		t.Fatalf("PersonManifest: %v", err)
	}
	if len(ds) != 1 {
		t.Fatalf("PersonManifest returned %d descriptors, want 1", len(ds))
	}
	return ds[0]
}

// TP-04-01 (SCN-109-003 person-context slice) — the descriptor is opt-in, has
// NO data scope (so the §4 corpus term is isolated from the toolset term), and
// declares all four annotation hints explicitly.
func TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01(t *testing.T) {
	d := personDescriptor(t, &fakePeople{})
	if d.ID != ToolPersonContext || ToolPersonContext != "smackerel_person_context" {
		t.Fatalf("wire name = %q, want the D5 literal smackerel_person_context", d.ID)
	}
	if d.Toolset != ToolsetPersonContext {
		t.Fatalf("toolset = %q, want person-context", d.Toolset)
	}
	if len(d.RequiredData) != 0 {
		t.Fatalf("RequiredData = %v; person-context deliberately has no data scope", d.RequiredData)
	}
	if len(d.RequiredScopes) != 1 || d.RequiredScopes[0] != "mcp:person-context" {
		t.Fatalf("RequiredScopes = %v; an explicit operator grant is required (opt-in, no default)", d.RequiredScopes)
	}
	want := Annotations{ReadOnly: true, Destructive: false, Idempotent: false, OpenWorld: false}
	if d.Annotations != want {
		t.Fatalf("annotations = %+v, want the D5 row %+v", d.Annotations, want)
	}
	if d.Egress != EgressLocal {
		t.Fatalf("egress = %q, want local-inference", d.Egress)
	}
	if d.Provenance != ProvenanceNone {
		t.Fatalf("person context does not read the corpus through the router, provenance = %v", d.Provenance)
	}
	// No open person payload: the output schema is closed and lists exactly
	// the projection.Person wire fields.
	person := d.Output["properties"].(map[string]any)["person"].(map[string]any)
	if person["additionalProperties"] != false {
		t.Fatalf("person output schema is open: %v", person)
	}
	props := person["properties"].(map[string]any)
	if len(props) != len(projection.PersonClosedFieldSet) {
		t.Fatalf("output schema has %d person fields, projection.Person has %d", len(props), len(projection.PersonClosedFieldSet))
	}
	for _, f := range projection.PersonClosedFieldSet {
		if _, ok := props[f]; !ok {
			t.Errorf("output schema is missing closed field %q", f)
		}
	}
	for _, forbidden := range []string{"content_raw", "external_ref", "email", "phone", "notes"} {
		if _, ok := props[forbidden]; ok {
			t.Errorf("output schema declares forbidden field %q", forbidden)
		}
	}
	if err := Validate([]Descriptor{d}); err != nil {
		t.Fatalf("descriptor fails registration validation: %v", err)
	}
	// Nil source: registered, honestly not ready.
	nd := personDescriptor(t, nil)
	if r := nd.Readiness(context.Background()); r.Available || r.Reason == "" {
		t.Fatalf("nil source readiness = %+v, want unavailable with a reason", r)
	}
	if r := d.Readiness(context.Background()); !r.Available || r.Reason != "" {
		t.Fatalf("wired readiness = %+v", r)
	}
	if _, err := PersonManifest(PersonDeps{People: &fakePeople{}}); err == nil {
		t.Fatal("a missing tool timeout must be refused (no default)")
	}
}

func TestPersonHandler_ServiceBackedAndVariesWithData(t *testing.T) {
	src := &fakePeople{ok: true, p: projection.Person{PersonID: "p_1", DisplayName: "Ada", Organization: "Analytical", InteractionCount: 3, ArtifactCount: 2}}
	d := personDescriptor(t, src)
	call := func(args string) Result {
		t.Helper()
		r, err := d.Handler(context.Background(), Invocation{Arguments: []byte(args)})
		if err != nil {
			t.Fatalf("handler(%s): %v", args, err)
		}
		return r
	}
	a := call(`{"person_id":"p_1"}`)
	if src.calls != 1 || src.last.ID != "p_1" || src.last.Name != "" {
		t.Fatalf("service not consulted by id: calls=%d last=%+v", src.calls, src.last)
	}
	src.p = projection.Person{PersonID: "p_2", DisplayName: "Grace", Organization: "Navy", InteractionCount: 9, ArtifactCount: 7}
	b := call(`{"name":"Grace"}`)
	if src.last.Name != "Grace" || src.last.ID != "" {
		t.Fatalf("service not consulted by name: %+v", src.last)
	}
	ja, _ := json.Marshal(a.Content)
	jb, _ := json.Marshal(b.Content)
	if string(ja) == string(jb) {
		t.Fatalf("output is constant across different service data: %s", ja)
	}
	if !strings.Contains(string(ja), `"Ada"`) || !strings.Contains(string(jb), `"Grace"`) {
		t.Fatalf("output does not carry the service data: %s / %s", ja, jb)
	}
	if len(b.Links) != 1 || b.Links[0].URI != "smackerel://person/p_2" {
		t.Fatalf("links = %+v, want the one opaque person resource_link", b.Links)
	}
	if projection.ContainsRawContentKey(ja) {
		t.Fatalf("content_raw key in person output: %s", ja)
	}
}

func TestPersonHandler_SchemaViolationsNotFoundAndErrors(t *testing.T) {
	violation := func(err error) bool {
		var oe *OutcomeError
		return errors.As(err, &oe) && oe.Outcome == agent.OutcomeInputSchemaViolation
	}
	d := personDescriptor(t, &fakePeople{ok: false})
	for _, bad := range []string{``, `{}`, `{"person_id":"a","name":"b"}`, `{"person_id":"  "}`, `{"other":"x"}`, `{"name":"x"} trailing`} {
		if _, err := d.Handler(context.Background(), Invocation{Arguments: []byte(bad)}); !violation(err) {
			t.Errorf("args %q: err = %v, want input-schema-violation", bad, err)
		}
	}
	r, err := d.Handler(context.Background(), Invocation{Arguments: []byte(`{"person_id":"nope"}`)})
	if err != nil {
		t.Fatalf("unknown person is a success with found=false, got %v", err)
	}
	if j, _ := json.Marshal(r.Content); !strings.Contains(string(j), `"found":false`) || len(r.Links) != 0 {
		t.Fatalf("not-found result = %s links=%v", j, r.Links)
	}
	// A service error is a tool error, never "not found".
	ed := personDescriptor(t, &fakePeople{err: errors.New("db down")})
	_, err = ed.Handler(context.Background(), Invocation{Arguments: []byte(`{"person_id":"x"}`)})
	var oe *OutcomeError
	if !errors.As(err, &oe) || oe.Outcome != agent.OutcomeToolError {
		t.Fatalf("service error mapped to %v, want tool error", err)
	}
	// PII-shaped id: no link is emitted (R-109-RES3), the call still succeeds.
	pd := personDescriptor(t, &fakePeople{ok: true, p: projection.Person{PersonID: "ada@example.com", DisplayName: "Ada"}})
	pr, err := pd.Handler(context.Background(), Invocation{Arguments: []byte(`{"name":"Ada"}`)})
	if err != nil || len(pr.Links) != 0 {
		t.Fatalf("PII-shaped id produced links %v err %v", pr.Links, err)
	}
}
