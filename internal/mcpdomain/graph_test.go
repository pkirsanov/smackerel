package mcpdomain

import (
	"context"
	"strings"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/capability"
)

func TestNewGraph_RequiresDatabase(t *testing.T) {
	if _, err := NewGraph(nil); err == nil {
		t.Fatal("a nil database handle must be a wiring error")
	}
	if _, err := NewGraphSource(nil); err == nil {
		t.Fatal("NewGraphSource must refuse a nil database handle")
	}
}

func TestGraphRefusesBadQueriesBeforeAnyDatabaseAccess(t *testing.T) {
	g := &Graph{db: nil}
	ctx := context.Background()
	for _, q := range []capability.NeighborQuery{{NodeType: "topic", NodeID: "x"}, {NodeType: "topic", NodeID: " ", Limit: 3}} {
		if _, ok, err := g.Neighbors(ctx, q); err == nil || ok {
			t.Errorf("neighbors %+v: want a refusal, got ok=%v err=%v", q, ok, err)
		}
	}
	for _, q := range []capability.TopicQuery{{Limit: 3}, {ID: "a", Name: "b", Limit: 3}, {Name: "  ", Limit: 3}, {ID: "a"}} {
		if _, ok, err := g.Topic(ctx, q); err == nil || ok {
			t.Errorf("topic %+v: want a refusal, got ok=%v err=%v", q, ok, err)
		}
	}
}

// Every SQL statement is a read over existing tables and selects only columns
// the closed graph projections can carry.
func TestGraphSQL_ReadOnlyAndNoContentColumns(t *testing.T) {
	for name, q := range map[string]string{"node": nodeSQL, "neighbors": neighborsSQL, "topic": topicSQL, "topicArtifacts": topicArtifactsSQL} {
		up := strings.ToUpper(q)
		for _, w := range []string{"INSERT ", "UPDATE ", "DELETE ", "DROP ", "ALTER "} {
			if strings.Contains(up, w) {
				t.Errorf("%s SQL contains %q", name, w)
			}
		}
		for _, col := range []string{"content_raw", "embedding", "summary", "entities", "email", "phone", "notes", "external_ref", "title"} {
			if strings.Contains(strings.ToLower(q), col) {
				t.Errorf("%s SQL references %q", name, col)
			}
		}
	}
	// The source allow-list is a clause of the WHERE, ahead of ORDER BY/LIMIT.
	for name, q := range map[string]string{"node": nodeSQL, "neighbors": neighborsSQL, "topicArtifacts": topicArtifactsSQL} {
		if !strings.Contains(q, "source_id = ANY") {
			t.Errorf("%s SQL has no source predicate", name)
		}
	}
	if strings.Index(neighborsSQL, "source_id = ANY") > strings.Index(neighborsSQL, "LIMIT") ||
		strings.Index(topicArtifactsSQL, "source_id = ANY") > strings.Index(topicArtifactsSQL, "LIMIT") {
		t.Fatal("the source predicate must precede LIMIT (F-109-006: no post-filter path)")
	}
}
