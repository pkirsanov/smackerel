package mcp

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// DoD 01-1 — design §2: "nothing in internal/agent or internal/assistant
// imports internal/mcp, so no assistant change can alter the MCP export
// surface" — and the converse for the registry: internal/mcp must not extend,
// wrap or import the agent TOOL registry or the open-knowledge path.
func TestImportEdges(t *testing.T) {
	const mcpPath = "github.com/smackerel/smackerel/internal/mcp"
	for _, dir := range []string{"../agent", "../assistant"} {
		n := 0
		err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			f, perr := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
			if perr != nil {
				return perr
			}
			n++
			for _, imp := range f.Imports {
				if v := strings.Trim(imp.Path.Value, `"`); v == mcpPath || strings.HasPrefix(v, mcpPath+"/") {
					t.Errorf("%s imports %s: the assistant/agent side must not depend on MCP", p, v)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			t.Fatalf("walked no files under %s", dir)
		}
	}

	// internal/mcp consumes agent.Outcome only; it must not import the
	// open-knowledge path or the assistant (no registry/transport reuse).
	err := filepath.Walk(".", func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		f, perr := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}
		for _, imp := range f.Imports {
			v := strings.Trim(imp.Path.Value, `"`)
			if strings.Contains(v, "internal/assistant") {
				t.Errorf("%s imports %s: MCP is not an assistant transport and must not reuse its path", p, v)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The tree has exactly the seven sub-packages of design §2 as amended by §10
// (registry added by Scope 08), plus the test-only fixture package, which no
// production code imports.
func TestPackageTree_SevenSubpackages(t *testing.T) {
	want := map[string]bool{"capability": true, "authz": true, "projection": true, "refusal": true, "audit": true, "transport": true, "registry": true}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if e.Name() == "mcptest" {
			continue
		}
		if !want[e.Name()] {
			t.Errorf("unexpected package internal/mcp/%s", e.Name())
		}
		delete(want, e.Name())
	}
	for missing := range want {
		t.Errorf("design §2 package internal/mcp/%s is missing", missing)
	}
}
