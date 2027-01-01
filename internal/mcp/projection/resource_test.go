package projection

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResourceURI_FiveTemplatesOnly(t *testing.T) {
	cases := []struct {
		kind ResourceKind
		want string
	}{
		{ResourceArtifact, "smackerel://artifact/a-1_X"},
		{ResourceTopic, "smackerel://topic/a-1_X"},
		{ResourcePerson, "smackerel://person/a-1_X"},
		{ResourcePlace, "smackerel://place/a-1_X"},
	}
	for _, c := range cases {
		got, err := ResourceURI(c.kind, OpaqueID("a-1_X"))
		if err != nil || got != c.want || !MatchesTemplate(got) {
			t.Errorf("ResourceURI(%d) = %q, %v; want %q", c.kind, got, err, c.want)
		}
	}
	g, err := GuestHostURI(GuestHostBooking, "b0_1")
	if err != nil || g != "smackerel://guesthost/booking/b0_1" || !MatchesTemplate(g) {
		t.Fatalf("GuestHostURI = %q, %v", g, err)
	}
	if _, err := ResourceURI(ResourceGuestHost, "x"); err == nil {
		t.Error("guesthost through ResourceURI must be refused (it has a kind segment)")
	}
	if _, err := ResourceURI(ResourceKind(99), "x"); err == nil {
		t.Error("an unknown kind must be refused")
	}
	if _, err := GuestHostURI("reservation", "x"); err == nil {
		t.Error("a guesthost kind outside the closed vocabulary must be refused")
	}
	if len(ResourceKinds) != 5 || len(resourceTemplates) != 5 {
		t.Fatalf("R-109-RES2 defines exactly five templates; have %d kinds, %d patterns", len(ResourceKinds), len(resourceTemplates))
	}
}

// Adversarial: the natural implementation slugifies a title or embeds an email
// address. Every such value must be refused at the boundary.
func TestNewOpaqueID_RejectsPIIShapes(t *testing.T) {
	for _, bad := range []string{
		"alice@example.com", "Alice Example", "alice.example", "https://x/y", "a/b",
		"123 Main Street", "", "a:b", strings.Repeat("a", 129), "uid:bob@corp.io",
	} {
		if _, err := NewOpaqueID(bad); err == nil {
			t.Errorf("NewOpaqueID(%q) succeeded; a name/email/address/external id must never become a URI", bad)
		}
		if _, err := ResourceURI(ResourceArtifact, OpaqueID(bad)); err == nil {
			t.Errorf("ResourceURI accepted the unvalidated id %q", bad)
		}
	}
	if !MatchesTemplate("smackerel://artifact/ok") || MatchesTemplate("smackerel://artifact/a@b.com") ||
		MatchesTemplate("smackerel://artifact/ok/extra") || MatchesTemplate("https://artifact/ok") {
		t.Fatal("MatchesTemplate oracle is wrong")
	}
}

// ResourceURI is the single constructor: outside this file and its test, no
// non-test source file in the MCP tree or mcpdomain may spell a smackerel://
// URI literal (a hand-built URI would bypass the OpaqueID boundary).
func TestResourceURI_IsTheOnlyURIConstructor(t *testing.T) {
	scheme := "smackerel" + "://"
	for _, root := range []string{"..", "../../mcpdomain"} {
		err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			if filepath.Base(p) == "resource.go" {
				return nil
			}
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				return rerr
			}
			f, perr := parser.ParseFile(token.NewFileSet(), p, b, 0)
			if perr != nil {
				return perr
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if bl, ok := n.(*ast.BasicLit); ok && bl.Kind == token.STRING && strings.Contains(bl.Value, scheme) {
					t.Errorf("%s spells a %s literal; build URIs only with projection.ResourceURI", p, scheme)
				}
				return true
			})
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}
