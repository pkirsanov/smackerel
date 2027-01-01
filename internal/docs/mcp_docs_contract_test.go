// Package docs — spec 109 Scope 07 TP-07-03 documentation-contract test.
//
// Every spec.md §15 target file must exist and carry its required section
// anchor, and the honesty rules of SCN-109-P03 must hold: no document claims
// technical enforcement or verification of a client's inference locality, and
// hospitality-read / memory-write are never documented as delivered.
//
// The checks are pure functions over document text so the adversarial cases are
// string literals and the real documents are never mutated.
package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func repoRoot(t testing.TB) string {
	t.Helper()
	_, f, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(f), "..", "..")
}

func read(t testing.TB, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatalf("§15 target %s is missing: %v", rel, err)
	}
	return string(b)
}

// anchor is one required (file, substring) pair with the §15 row it satisfies.
type anchor struct {
	file, needle, why string
}

var requiredAnchors = []anchor{
	{"docs/smackerel.md", "Confidence signals (MCP path)", "§17.1 confidence-signal tie"},
	{"docs/smackerel.md", "retrieval_contract_known", "§17.1 names the StrategySelection fields"},
	{"docs/smackerel.md", "#### MCP boundary (spec 109)", "§17.2 MCP boundary"},
	{"docs/smackerel.md", "D2, injection containment", "§17.2 D2 rationale"},
	{"docs/smackerel.md", "D3, no token passthrough", "§17.2 D3 rule"},
	{"docs/smackerel.md", "| MCP server (read surface for external agents)", "§21 MCP row"},
	{"docs/smackerel.md", "Fabric.so already ships MCP", "§21 parity record"},
	{"docs/smackerel.md", "**Sibling integration capability: MCP (spec 109).**", "§22 sibling capability"},
	{"docs/API.md", "## MCP Knowledge Server (`/mcp`, spec 109)", "API /mcp section"},
	{"docs/API.md", "### MCP toolset availability", "API availability section"},
	{"docs/API.md", "### Projection Contract", "API projection contract"},
	{"docs/API.md", "### Failure semantics", "API failure table"},
	{"docs/API.md", "### Scope-challenge behavior", "API scope challenge"},
	{"docs/Operations.md", "## MCP Knowledge Server Operations (Spec 109)", "Operations MCP runbook"},
	{"docs/Operations.md", "mcp_audit_ledger", "Operations ledger reading"},
	{"docs/Architecture.md", "## MCP Capability Layer (spec 109)", "Architecture placement"},
	{"docs/Architecture.md", "first live consumer", "Architecture records the spec 095 exposure"},
	{"docs/INVESTOR_OVERVIEW.md", "**MCP (spec 109).**", "investor local-first narrative"},
	{"docs/Product-Principles.md", "## Spec 109 (MCP Knowledge Server) — Principle Alignment", "alignment note"},
	{"docs/Product-Principles.md", "**Principle 8 — Trust Through Transparency**", "alignment cites P8"},
	{"docs/Product-Principles.md", "**Principle 11 — Local-First Data Ownership**", "alignment cites P11"},
	{"docs/releases/next/features.md", "### MCP Knowledge Server (spec 109): delivery state", "release packet entry"},
	{"docs/releases/next/features.md", "mcpKnowledgeServer", "release packet flag name"},
}

func missingAnchors(files map[string]string, anchors []anchor) []string {
	var out []string
	for _, a := range anchors {
		if !strings.Contains(files[a.file], a.needle) {
			out = append(out, fmt.Sprintf("%s lacks %q (%s)", a.file, a.needle, a.why))
		}
	}
	return out
}

func TestMCPDocs_EverySection15AnchorPresent_TP_07_03(t *testing.T) {
	files := map[string]string{}
	for _, a := range requiredAnchors {
		if _, ok := files[a.file]; !ok {
			files[a.file] = read(t, a.file)
		}
	}
	if m := missingAnchors(files, requiredAnchors); len(m) > 0 {
		t.Fatalf("documentation contract violations:\n  %s", strings.Join(m, "\n  "))
	}
}

// Principle 11 verification (ratified §18 item 7): the principle AND its BLOCKING
// enforcement block must both exist. Adding one without the other is the gap.
func principle11Problems(principles, enforcement string) []string {
	var out []string
	if !strings.Contains(principles, "## Principle 11 — Local-First Data Ownership") {
		out = append(out, "docs/Product-Principles.md lacks the Principle 11 heading")
	}
	if !regexp.MustCompile(`\*\*Status\*\*: Ratified`).MatchString(principles) {
		out = append(out, "docs/Product-Principles.md carries no **Status**: Ratified stamp")
	}
	if !strings.Contains(enforcement, "### Principle 11 — Local-First Data Ownership") {
		out = append(out, "the BLOCKING companion lacks the matching Principle 11 enforcement block")
	}
	return out
}

func TestMCPDocs_Principle11PresentAndEnforced_TP_07_03(t *testing.T) {
	p := read(t, "docs/Product-Principles.md")
	e := read(t, ".github/instructions/product-principles.instructions.md")
	if m := principle11Problems(p, e); len(m) > 0 {
		t.Fatalf("Principle 11 verification failed: %v", m)
	}
}

// Honesty (SCN-109-P03): a document may not claim Smackerel enforces, verifies,
// guarantees or attests a client's inference locality, except inside a negation.
var lockedClaim = regexp.MustCompile(`(?i)(verif(y|ies|ied)|enforc(e|es|ed)|guarantee[sd]?|attest(s|ed)?|cryptographically (prove|prov(es|en)))\s+(the |a |any |that a )?(connected )?client'?s?\s+(inference\s+)?(locality|runs? (its|their) model)`)

func localityClaims(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if !lockedClaim.MatchString(line) {
			continue
		}
		l := strings.ToLower(line)
		if strings.Contains(l, "cannot") || strings.Contains(l, "not verif") || strings.Contains(l, "no server can") ||
			strings.Contains(l, "never claim") || strings.Contains(l, "may claim no") || strings.Contains(l, "not cryptographic") ||
			strings.Contains(l, "no mcp surface") || strings.Contains(l, "any copy implying") || strings.Contains(l, "does not claim") {
			continue
		}
		out = append(out, strings.TrimSpace(line))
	}
	return out
}

func TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03(t *testing.T) {
	for _, f := range []string{"docs/smackerel.md", "docs/API.md", "docs/Operations.md", "docs/Architecture.md", "docs/INVESTOR_OVERVIEW.md", "docs/Product-Principles.md", "docs/releases/next/features.md"} {
		if c := localityClaims(read(t, f)); len(c) > 0 {
			t.Errorf("%s claims locality enforcement/verification: %v", f, c)
		}
	}
}

// The honest-limit statement must actually be present on the egress docs.
func TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03(t *testing.T) {
	for _, f := range []string{"docs/smackerel.md", "docs/API.md", "docs/Operations.md", "docs/INVESTOR_OVERVIEW.md"} {
		l := strings.ToLower(read(t, f))
		if !strings.Contains(l, "operator declaration") && !strings.Contains(l, "cannot verify") {
			t.Errorf("%s mentions remote-inference egress without stating the D1 limitation", f)
		}
	}
}

// Adversarial: each naive implementation is caught.
func TestMCPDocs_Adversarial_TP_07_03(t *testing.T) {
	if p := principle11Problems("## Principle 11 — Local-First Data Ownership\n**Status**: Ratified 2026-07-29", "### Principle 10 — x"); len(p) != 1 || !strings.Contains(p[0], "BLOCKING companion") {
		t.Errorf("principle present but enforcement block missing must fail exactly that check: %v", p)
	}
	if p := principle11Problems("", ""); len(p) != 3 {
		t.Errorf("empty docs must fail all three checks: %v", p)
	}
	if m := missingAnchors(map[string]string{"docs/API.md": "no mcp here"}, []anchor{{"docs/API.md", "### MCP toolset availability", "x"}}); len(m) != 1 {
		t.Errorf("missing anchor not reported: %v", m)
	}
	if c := localityClaims("Smackerel verifies the client's inference locality."); len(c) != 1 {
		t.Errorf("an affirmative verification claim must be flagged: %v", c)
	}
	if c := localityClaims("Smackerel enforces a client's locality at the boundary."); len(c) != 1 {
		t.Errorf("an enforcement claim must be flagged: %v", c)
	}
	if c := localityClaims("Smackerel cannot verify the client's inference locality."); len(c) != 0 {
		t.Errorf("a negated statement must pass: %v", c)
	}
}
