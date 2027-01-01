package mcpdomain

import (
	"context"
	"strings"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/capability"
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
