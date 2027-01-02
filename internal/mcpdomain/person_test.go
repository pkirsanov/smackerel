package mcpdomain

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

func TestNewPeople_RequiresDatabase(t *testing.T) {
	if _, err := NewPeople(nil); err == nil {
		t.Fatal("a nil database handle must be a wiring error")
	}
	if _, err := NewPersonSource(nil); err == nil {
		t.Fatal("NewPersonSource must refuse a nil database handle")
	}
}

func TestPeopleLookup_ExactlyOneSelector(t *testing.T) {
	p := &People{db: nil}
	for _, q := range []capability.PersonQuery{{}, {ID: "a", Name: "b"}, {Name: "  "}} {
		if _, ok, err := p.Lookup(context.Background(), q); err == nil || ok {
			t.Errorf("query %+v: want a refusal before any database access, got ok=%v err=%v", q, ok, err)
		}
	}
}

// The SQL selects only the columns projection.Person can carry.
func TestPersonSQL_SelectsNoPIIColumn(t *testing.T) {
	for _, col := range []string{"email", "phone", "notes", "follow_ups", "interests", "aliases", "context", "content_raw"} {
		if strings.Contains(strings.ToLower(personSQL), col) {
			t.Errorf("personSQL references %q", col)
		}
	}
	if !strings.Contains(personSQL, "FROM people") || strings.Contains(strings.ToUpper(personSQL), "UPDATE ") || strings.Contains(strings.ToUpper(personSQL), "INSERT ") {
		t.Fatal("personSQL must be a SELECT over people")
	}
}

func personRow(id, name, org string, interactions int, last any, artifacts int64) []any {
	return []any{id, name, org, interactions, last, artifacts}
}

// AUD-13 (unit half): two rows for one name is an AmbiguousPersonError carrying
// exactly the three candidate fields and no other person data; one row is found.
func TestPeopleLookup_AmbiguousNameReturnsCandidatesOnly(t *testing.T) {
	last := time.Unix(1700000000, 0).UTC()
	two := &People{db: rowsQuerier{rows: [][]any{
		personRow("p1", "Ada", "Analytical", 7, last, 3),
		personRow("p2", "ADA", "Other Org", 9, last, 5),
	}}}
	p, ok, err := two.Lookup(context.Background(), capability.PersonQuery{Name: "ada"})
	var amb *capability.AmbiguousPersonError
	if !errors.As(err, &amb) || ok || p.PersonID != "" {
		t.Fatalf("want an ambiguity error and no person, got ok=%v p=%+v err=%v", ok, p, err)
	}
	if len(amb.Candidates) != 2 || amb.Candidates[0] != (projection.PersonCandidate{PersonID: "p1", DisplayName: "Ada", Organization: "Analytical"}) ||
		amb.Candidates[1].PersonID != "p2" {
		t.Fatalf("candidates: %+v", amb.Candidates)
	}

	one := &People{db: rowsQuerier{rows: [][]any{personRow("p1", "Ada", "Analytical", 7, last, 3)}}}
	got, ok, err := one.Lookup(context.Background(), capability.PersonQuery{Name: "ada"})
	if err != nil || !ok || got.PersonID != "p1" || got.InteractionCount != 7 || got.ArtifactCount != 3 || got.AggregatesWithheld {
		t.Fatalf("a unique name must be found with full aggregates: %v %v %+v", ok, err, got)
	}
}

// AUD-03 (unit half): a source-restricted lookup passes the predicate to SQL as
// arguments 3 and 4, withholds the stored aggregates, and a restricted count is
// whatever SQL returned (never recomputed client-side).
func TestPeopleLookup_RestrictedWithholdsStoredAggregates(t *testing.T) {
	var args []any
	last := time.Unix(1700000000, 0).UTC()
	p := &People{db: rowsQuerier{gotArgs: &args, rows: [][]any{personRow("p1", "Ada", "Org", 99, last, 2)}}}
	got, ok, err := p.Lookup(context.Background(), capability.PersonQuery{ID: "p1", Sources: routing.SourceFilter{Restrict: true, Allowed: []string{"src-s"}}})
	if err != nil || !ok {
		t.Fatal(err, ok)
	}
	if !got.AggregatesWithheld || got.InteractionCount != 0 || got.LastInteraction != "" || got.ArtifactCount != 2 {
		t.Fatalf("restricted person: %+v", got)
	}
	if len(args) != 4 || args[2] != true || len(args[3].([]string)) != 1 || args[3].([]string)[0] != "src-s" {
		t.Fatalf("predicate did not reach SQL: %#v", args)
	}
	if !strings.Contains(personSQL, "a.source_id = ANY($4::text[])") || !strings.Contains(personSQL, "JOIN artifacts a") {
		t.Fatal("personSQL must join artifacts and apply the source predicate to artifact_count")
	}
}
