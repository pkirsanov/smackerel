package mcpdocs

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func realAPI(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "API.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestParse_RealAPIDoc(t *testing.T) {
	c, err := Parse(realAPI(t))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := c.DeliveredToolsets(), []string{"context", "graph-read", "memory-read", "person-context"}; !reflect.DeepEqual(got, want) {
		t.Errorf("delivered toolsets = %v, want %v", got, want)
	}
	if len(c.DeliveredTools()) != 8 {
		t.Errorf("delivered tools = %v, want 8", c.DeliveredTools())
	}
	for _, ts := range []string{"hospitality-read", "memory-write"} {
		if c.NotDelivered[ts] == "" {
			t.Errorf("%s must be documented specified-not-delivered with a reason", ts)
		}
		if _, ok := c.Delivered[ts]; ok {
			t.Errorf("%s must not be documented as delivered", ts)
		}
	}
}

func TestParse_Adversarial(t *testing.T) {
	if _, err := Parse("no mcp"); err == nil {
		t.Error("a document with no inventory must be an error, not an empty claim")
	}
	bad := "### Toolset inventory\n\n| Toolset | Tools | Gate | State |\n|---|---|---|---|\n| `hospitality-read` | `smackerel_guesthost_context` | g | specified, not delivered |\n\n### MCP toolset availability\n\n| T | S | R |\n|---|---|---|\n"
	if _, err := Parse(bad); err == nil || !strings.Contains(err.Error(), "only delivered") {
		t.Errorf("a not-delivered toolset listed in the delivered table must fail: %v", err)
	}
	d, s := Diff([]string{"a", "b"}, []string{"b", "c"})
	if !reflect.DeepEqual(d, []string{"a"}) || !reflect.DeepEqual(s, []string{"c"}) {
		t.Errorf("Diff = %v / %v", d, s)
	}
}
