package projection

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// TP-01-04 (T4) — the projection TYPE is closed. Reflect over Artifact: the
// json field set equals the §9 list by set equality in BOTH directions, and no
// field can carry open content.
func TestArtifactTypeIsClosed_TP_01_04(t *testing.T) {
	typ := reflect.TypeOf(Artifact{})
	got := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Anonymous {
			t.Errorf("field %s embeds a type; embedding a domain struct lets new upstream fields ride across", f.Name)
		}
		tag := f.Tag.Get("json")
		name, opts, _ := strings.Cut(tag, ",")
		if name == "" || name == "-" {
			t.Errorf("field %s has no explicit json name (%q)", f.Name, tag)
		}
		if strings.Contains(opts, "inline") {
			t.Errorf("field %s uses json inline", f.Name)
		}
		assertClosedKind(t, f.Name, f.Type)
		got[name] = true
	}
	want := map[string]bool{}
	for _, n := range ClosedFieldSet {
		want[n] = true
	}
	// Both directions: a field ADDED is as much a failure as one removed.
	for n := range got {
		if !want[n] {
			t.Errorf("Artifact carries field %q that is not in the spec §9 closed set", n)
		}
	}
	for n := range want {
		if !got[n] {
			t.Errorf("spec §9 field %q is missing from Artifact", n)
		}
	}
	for _, forbidden := range []string{"content_raw", "external_ref"} {
		if got[forbidden] {
			t.Errorf("Artifact must never carry %q", forbidden)
		}
	}
	if len(ClosedFieldSet) != 16 {
		t.Errorf("ClosedFieldSet has %d entries, spec §9 lists 16", len(ClosedFieldSet))
	}
}

func assertClosedKind(t *testing.T, name string, typ reflect.Type) {
	t.Helper()
	switch typ.Kind() {
	case reflect.Map, reflect.Interface, reflect.Ptr, reflect.Chan, reflect.Func:
		t.Errorf("field %s has open kind %s", name, typ.Kind())
	case reflect.Slice:
		if typ == reflect.TypeOf(json.RawMessage(nil)) || typ.Elem().Kind() == reflect.Uint8 {
			t.Errorf("field %s is a raw byte/JSON slice", name)
		}
		assertClosedKind(t, name+"[]", typ.Elem())
	case reflect.Struct:
		if typ == reflect.TypeOf(time.Time{}) {
			return
		}
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			if f.Anonymous {
				t.Errorf("%s.%s embeds a type", name, f.Name)
			}
			assertClosedKind(t, name+"."+f.Name, f.Type)
		}
	}
}

// Adversarial self-check: the reflection guard must actually FAIL for an open
// shape, otherwise TP-01-04 would pass vacuously. Run the same predicate over
// types that violate it.
func TestClosedKindGuard_RejectsOpenShapes(t *testing.T) {
	type open struct {
		Extra map[string]any
		Raw   json.RawMessage
		Any   any
	}
	var fails int
	typ := reflect.TypeOf(open{})
	for i := 0; i < typ.NumField(); i++ {
		if openKind(typ.Field(i).Type) {
			fails++
		}
	}
	if fails != 3 {
		t.Fatalf("guard detected %d of 3 open fields", fails)
	}
}

func openKind(typ reflect.Type) bool {
	switch typ.Kind() {
	case reflect.Map, reflect.Interface, reflect.Ptr:
		return true
	case reflect.Slice:
		return typ == reflect.TypeOf(json.RawMessage(nil)) || typ.Elem().Kind() == reflect.Uint8
	}
	return false
}

func sample() (Record, routing.RetrievedSource, routing.StrategySelection) {
	rec := Record{
		ArtifactID: "a-1", Kind: "note", Title: "T", Summary: "S",
		Entities: []Entity{{Name: "E", Kind: "org"}}, Topics: []Topic{{ID: "t1", Name: "Topic"}},
		LifecycleState: "active", CreatedAt: time.Unix(1, 0).UTC(), ObservedAt: time.Unix(2, 0).UTC(),
		DeepLink: "/artifact/a-1",
	}
	src := routing.RetrievedSource{Kind: routing.SourceVagueRecallSet, ArtifactID: "a-1"}
	sel := routing.StrategySelection{Strategy: routing.StrategyKind("vague_recall"), FellBack: true, ContractKnown: true, Reason: routing.SelectionReason("low_confidence")}
	return rec, src, sel
}

func TestFromRetrieved_CarriesAllSixProvenanceFields(t *testing.T) {
	rec, src, sel := sample()
	a := FromRetrieved(rec, src, sel)
	if a.SourceKind != "vague_recall_set" || a.RetrievalStrategy != "vague_recall" || a.RetrievalReason != "low_confidence" ||
		!a.RetrievalFellBack || !a.RetrievalContractKnown || a.TraceToken != "strategy_fallback" {
		t.Fatalf("provenance not carried: %+v", a)
	}
	// Defensive copy: mutating the record afterwards must not alter the wire value.
	rec.Entities[0].Name = "MUTATED"
	if a.Entities[0].Name == "MUTATED" {
		t.Fatal("projection aliases the domain slice")
	}
}

func TestMarshal_NeverEmitsRawContentKey_AndDetectorFires(t *testing.T) {
	rec, src, sel := sample()
	blocked := 0
	b, err := Marshal([]Artifact{FromRetrieved(rec, src, sel)}, func() { blocked++ })
	if err != nil {
		t.Fatal(err)
	}
	if blocked != 0 || ContainsRawContentKey(b) {
		t.Fatalf("closed projection emitted content_raw: blocked=%d body=%s", blocked, b)
	}
	// The DETECTOR must work (it is evidence the control held): inject a key.
	if !ContainsRawContentKey([]byte(`[{"artifact_id":"x","nested":{"content_raw":"leak"}}]`)) {
		t.Fatal("detector missed a nested content_raw key")
	}
	if !ContainsRawContentKey([]byte(`not json "content_raw" here`)) {
		t.Fatal("detector must fail toward detection on unparseable bytes")
	}
	// nil slice marshals as [] not null.
	nb, _ := Marshal(nil, nil)
	if string(nb) != "[]" {
		t.Fatalf("nil set = %s", nb)
	}
	keys := []string{}
	var m []map[string]any
	_ = json.Unmarshal(b, &m)
	for k := range m[0] {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) != 16 {
		t.Fatalf("wire object has %d keys %v, want 16", len(keys), keys)
	}
}

// TP-04-01 support — projection.Person is closed in the same way as Artifact:
// the json field set equals PersonClosedFieldSet in both directions, no open
// kind, and none of the forbidden fields exists.
func TestPersonTypeIsClosed_TP_04_01(t *testing.T) {
	typ := reflect.TypeOf(Person{})
	got := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Anonymous {
			t.Errorf("field %s embeds a type", f.Name)
		}
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" || strings.Contains(opts, "inline") {
			t.Errorf("field %s has a bad json tag %q", f.Name, f.Tag.Get("json"))
		}
		assertClosedKind(t, f.Name, f.Type)
		got[name] = true
	}
	want := map[string]bool{}
	for _, n := range PersonClosedFieldSet {
		want[n] = true
	}
	for n := range got {
		if !want[n] {
			t.Errorf("Person carries field %q outside the closed set", n)
		}
	}
	for n := range want {
		if !got[n] {
			t.Errorf("closed field %q is missing from Person", n)
		}
	}
	for _, forbidden := range []string{"content_raw", "external_ref", "email", "phone", "notes", "follow_ups", "interests", "aliases", "context"} {
		if got[forbidden] {
			t.Errorf("Person must never carry %q", forbidden)
		}
	}
	b, err := json.Marshal(Person{PersonID: "p_1"})
	if err != nil || ContainsRawContentKey(b) {
		t.Fatalf("marshal %s: %v", b, err)
	}
}

// TP-05-01 support — the graph projections are closed in the same way as
// Artifact and Person: every json field set equals its closed set in both
// directions, no open kind at any depth, and no forbidden field exists.
func TestGraphTypesAreClosed_TP_05_01(t *testing.T) {
	for name, c := range map[string]struct {
		typ  reflect.Type
		want []string
	}{
		"GraphNode":        {reflect.TypeOf(GraphNode{}), GraphNodeClosedFieldSet},
		"GraphNeighbor":    {reflect.TypeOf(GraphNeighbor{}), GraphNeighborClosedFieldSet},
		"GraphNeighbors":   {reflect.TypeOf(GraphNeighbors{}), GraphNeighborsClosedFieldSet},
		"GraphArtifactRef": {reflect.TypeOf(GraphArtifactRef{}), GraphArtifactRefClosedFieldSet},
		"GraphTopic":       {reflect.TypeOf(GraphTopic{}), GraphTopicClosedFieldSet},
	} {
		got := map[string]bool{}
		for i := 0; i < c.typ.NumField(); i++ {
			f := c.typ.Field(i)
			if f.Anonymous {
				t.Errorf("%s field %s embeds a type", name, f.Name)
			}
			jn, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			if jn == "" || jn == "-" || strings.Contains(opts, "inline") {
				t.Errorf("%s field %s has a bad json tag %q", name, f.Name, f.Tag.Get("json"))
			}
			assertClosedKind(t, name+"."+f.Name, f.Type)
			got[jn] = true
		}
		want := map[string]bool{}
		for _, n := range c.want {
			want[n] = true
		}
		for n := range got {
			if !want[n] {
				t.Errorf("%s carries field %q outside the closed set", name, n)
			}
		}
		for n := range want {
			if !got[n] {
				t.Errorf("closed field %q is missing from %s", n, name)
			}
		}
		for _, forbidden := range []string{"content_raw", "external_ref", "title", "summary", "entities", "email", "phone", "notes", "embedding"} {
			if got[forbidden] {
				t.Errorf("%s must never carry %q", name, forbidden)
			}
		}
	}
	b, err := json.Marshal(GraphTopic{TopicID: "t_1", Artifacts: []GraphArtifactRef{{ArtifactID: "a_1"}}})
	if err != nil || ContainsRawContentKey(b) {
		t.Fatalf("marshal %s: %v", b, err)
	}
}
