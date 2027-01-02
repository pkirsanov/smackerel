package projection

import (
	"encoding/json"
	"reflect"
	"testing"
)

func decodeObj(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// F-109-AUD-03 — for a source-restricted credential the cross-source stored
// aggregates are JSON null (not 0, not ""), and aggregates_withheld says so; for
// an unrestricted credential the same fields carry their real values, so the
// projection cannot pass by always withholding.
func TestPersonMarshal_WithheldAggregatesAreNullNotZero(t *testing.T) {
	restricted := decodeObj(t, Person{PersonID: "p1", DisplayName: "Ada", Organization: "O", InteractionCount: 0, ArtifactCount: 4, AggregatesWithheld: true})
	for _, k := range []string{"interaction_count", "last_interaction"} {
		v, present := restricted[k]
		if !present || v != nil {
			t.Errorf("restricted %s = %v (present=%v), want JSON null", k, v, present)
		}
	}
	if restricted["aggregates_withheld"] != true || restricted["artifact_count"] != float64(4) {
		t.Fatalf("restricted person: %v", restricted)
	}

	full := decodeObj(t, Person{PersonID: "p1", DisplayName: "Ada", InteractionCount: 7, LastInteraction: "2026-01-02T03:04:05Z", ArtifactCount: 9})
	if full["interaction_count"] != float64(7) || full["last_interaction"] != "2026-01-02T03:04:05Z" || full["aggregates_withheld"] != false {
		t.Fatalf("unrestricted person lost its aggregates: %v", full)
	}
	// An unrestricted person with no interaction keeps the pre-existing "" and 0.
	none := decodeObj(t, Person{PersonID: "p2"})
	if none["interaction_count"] != float64(0) || none["last_interaction"] != "" {
		t.Fatalf("unrestricted empty person: %v", none)
	}
	// The wire key set equals the closed field set in both directions.
	keys := map[string]bool{}
	for k := range full {
		keys[k] = true
	}
	for _, k := range PersonClosedFieldSet {
		if !keys[k] {
			t.Errorf("closed field %q missing from the wire form", k)
		}
		delete(keys, k)
	}
	if len(keys) != 0 {
		t.Errorf("wire form carries fields outside the closed set: %v", keys)
	}
}

func TestGraphTopicMarshal_WithheldCountIsNull(t *testing.T) {
	r := decodeObj(t, GraphTopic{TopicID: "t1", Name: "N", LifecycleState: "active", CaptureCount30d: 0, Artifacts: []GraphArtifactRef{}, AggregatesWithheld: true})
	if v, present := r["capture_count_30d"]; !present || v != nil || r["aggregates_withheld"] != true {
		t.Fatalf("restricted topic: %v", r)
	}
	f := decodeObj(t, GraphTopic{TopicID: "t1", Name: "N", CaptureCount30d: 12, Artifacts: []GraphArtifactRef{}})
	if f["capture_count_30d"] != float64(12) || f["aggregates_withheld"] != false {
		t.Fatalf("unrestricted topic: %v", f)
	}
	keys := map[string]bool{}
	for k := range f {
		keys[k] = true
	}
	for _, k := range GraphTopicClosedFieldSet {
		if !keys[k] {
			t.Errorf("closed field %q missing", k)
		}
		delete(keys, k)
	}
	if len(keys) != 0 {
		t.Errorf("fields outside the closed set: %v", keys)
	}
}

// The exported types stay closed: the pointer needed for null lives only inside
// MarshalJSON. The closed-kind guard is NOT relaxed; it is re-run here over the
// new and changed types.
func TestAuditRoundTypesStayClosedKind(t *testing.T) {
	for _, v := range []any{Person{}, PersonCandidate{}, GraphTopic{}} {
		typ := reflect.TypeOf(v)
		for i := 0; i < typ.NumField(); i++ {
			assertClosedKind(t, typ.Name()+"."+typ.Field(i).Name, typ.Field(i).Type)
		}
	}
}

func TestPersonCandidateIsExactlyThreeFields(t *testing.T) {
	m := decodeObj(t, PersonCandidate{PersonID: "p", DisplayName: "d", Organization: "o"})
	if len(m) != 3 || len(PersonCandidateClosedFieldSet) != 3 {
		t.Fatalf("candidate fields: %v", m)
	}
	for _, k := range PersonCandidateClosedFieldSet {
		if _, ok := m[k]; !ok {
			t.Errorf("missing %s", k)
		}
	}
}
