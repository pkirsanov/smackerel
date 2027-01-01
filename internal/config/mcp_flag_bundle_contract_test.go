// Package config — spec 109 Scope 07 TP-07-01 contract test for the release-train
// flag `mcpKnowledgeServer`.
//
// Obligations (spec 109 §15 flag contract, §17):
//   - the flag is DECLARED, as a boolean, in every train bundle;
//   - it is default-ON in exactly ONE train, and that train is `next`;
//   - every other train carries it default-OFF;
//   - the set of trains is discovered from config/release-trains.yaml, so a
//     newly declared train that forgets the flag, or that sets it true, fails.
//
// The invariant is a pure function over parsed bytes so adversarial fixtures
// are literals and real config is never mutated.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	mcpFlagName        = "mcpKnowledgeServer"
	mcpFlagOwningTrain = "next"
)

type mcpFlagBundle struct {
	Train string               `yaml:"train"`
	Flags map[string]yaml.Node `yaml:"flags"`
}

// assertMCPFlagBundles checks the invariant over train id -> bundle bytes.
func assertMCPFlagBundles(bundles map[string][]byte) error {
	if len(bundles) == 0 {
		return fmt.Errorf("no train bundles supplied")
	}
	if _, ok := bundles[mcpFlagOwningTrain]; !ok {
		return fmt.Errorf("owning train %q is not among the declared trains", mcpFlagOwningTrain)
	}
	trains := make([]string, 0, len(bundles))
	for tr := range bundles {
		trains = append(trains, tr)
	}
	sort.Strings(trains)
	var on []string
	for _, tr := range trains {
		var doc mcpFlagBundle
		if err := yaml.Unmarshal(bundles[tr], &doc); err != nil {
			return fmt.Errorf("train %q bundle is not valid YAML: %w", tr, err)
		}
		if doc.Train != tr {
			return fmt.Errorf("bundle for train %q declares train=%q", tr, doc.Train)
		}
		n, declared := doc.Flags[mcpFlagName]
		if !declared {
			return fmt.Errorf("train %q does not declare %q; a train that omits the flag resolves nothing", tr, mcpFlagName)
		}
		if n.Tag != "!!bool" {
			return fmt.Errorf("train %q declares %q as %s (%q); only true|false are valid", tr, mcpFlagName, n.Tag, n.Value)
		}
		if n.Value == "true" {
			on = append(on, tr)
		}
	}
	if len(on) != 1 || on[0] != mcpFlagOwningTrain {
		return fmt.Errorf("%q must be default-ON in exactly one train (%q); ON in %v", mcpFlagName, mcpFlagOwningTrain, on)
	}
	return nil
}

func mcpBundle(train, value string) []byte {
	return []byte("version: 1\ntrain: " + train + "\nflags:\n  " + mcpFlagName + ": " + value + "\nmetadata: {}\n")
}

func TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01(t *testing.T) {
	root := releaseTrainsRepoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "config", "release-trains.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc trainsDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	bundles := map[string][]byte{}
	for _, tr := range doc.Trains {
		b, err := os.ReadFile(filepath.Join(root, tr.FlagsBundle))
		if err != nil {
			t.Fatalf("train %q bundle: %v", tr.ID, err)
		}
		bundles[tr.ID] = b
	}
	if err := assertMCPFlagBundles(bundles); err != nil {
		t.Fatalf("real config violates the spec 109 flag contract: %v", err)
	}
	for _, want := range []struct {
		train string
		on    bool
	}{{"next", true}, {"mvp", false}} {
		var b mcpFlagBundle
		if err := yaml.Unmarshal(bundles[want.train], &b); err != nil {
			t.Fatal(err)
		}
		if got := b.Flags[mcpFlagName].Value == "true"; got != want.on {
			t.Errorf("train %q %s = %v, want %v", want.train, mcpFlagName, got, want.on)
		}
	}
}

func TestMCPKnowledgeServerFlag_Adversarial_TP_07_01(t *testing.T) {
	cases := map[string]struct {
		bundles map[string][]byte
		want    string
	}{
		"baseline conformant":     {map[string][]byte{"next": mcpBundle("next", "true"), "mvp": mcpBundle("mvp", "false")}, ""},
		"mvp also ON":             {map[string][]byte{"next": mcpBundle("next", "true"), "mvp": mcpBundle("mvp", "true")}, "exactly one"},
		"next OFF, none ON":       {map[string][]byte{"next": mcpBundle("next", "false"), "mvp": mcpBundle("mvp", "false")}, "exactly one"},
		"only mvp ON":             {map[string][]byte{"next": mcpBundle("next", "false"), "mvp": mcpBundle("mvp", "true")}, "exactly one"},
		"third train ON as well":  {map[string][]byte{"next": mcpBundle("next", "true"), "mvp": mcpBundle("mvp", "false"), "v1": mcpBundle("v1", "true")}, "exactly one"},
		"flag dropped from mvp":   {map[string][]byte{"next": mcpBundle("next", "true"), "mvp": []byte("version: 1\ntrain: mvp\nflags: {}\n")}, "does not declare"},
		"quoted string not bool":  {map[string][]byte{"next": mcpBundle("next", `"true"`), "mvp": mcpBundle("mvp", "false")}, "!!str"},
		"train id mismatch":       {map[string][]byte{"next": mcpBundle("next", "true"), "mvp": mcpBundle("other", "false")}, "declares train"},
		"owning train undeclared": {map[string][]byte{"mvp": mcpBundle("mvp", "false")}, "owning train"},
		"empty set":               {map[string][]byte{}, "no train bundles"},
	}
	for name, c := range cases {
		err := assertMCPFlagBundles(c.bundles)
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: unexpected violation: %v", name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want violation containing %q", name, err, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// Spec 109 Scope 09 — flag-projection parity guard (SCN-109-P10, TP-09-01/02).
//
// OPD-109-FLAG-PROJECTION (design.md section 10.10): the release-train bundles
// are INTENT records. `config generate` reads only config/smackerel.yaml, so a
// `next` deployment boots with /mcp unmounted although the next bundle says
// default-ON. Projecting the bundle into SST (option a) is a platform change
// that is not this spec's to make; until the owner decides (OD-109-OWNER-1)
// this guard keeps the gap LOUD and BOUNDED instead of silent:
//
//   1. every train bundle declares mcpKnowledgeServer (assertMCPFlagBundles);
//   2. exactly `next` is true (assertMCPFlagBundles);
//   3. the SST base value may be true only if EVERY bundle is true, so an edit
//      to the shared key can never switch /mcp on in `mvp`;
//   4. the current divergence (next bundle true, SST base false) is an
//      explicitly RECORDED state and fails on drift in either direction;
//   5. neither config.sh nor smackerel.sh reads a feature-flags file in code.
//
// When projection (a) lands, (5) fails by design and this guard is replaced by
// the projection's own test (a `next` render sets SMACKEREL_MCP_KNOWLEDGE_SERVER
// true, an `mvp` render sets false).
// ---------------------------------------------------------------------------

// mcpFlagRecordedState is the named, recorded intent/runtime divergence.
type mcpFlagRecordedState struct {
	Decision       string // the decision that accepted the divergence
	NextBundleOn   bool
	SSTBaseOn      bool
	ProjectionKind string
}

// mcpFlagRecordedDivergence is the ONLY accepted state today. Changing either
// side without updating this record (and the decision it cites) is drift.
var mcpFlagRecordedDivergence = mcpFlagRecordedState{
	Decision:       "OPD-109-FLAG-PROJECTION",
	NextBundleOn:   true,
	SSTBaseOn:      false,
	ProjectionKind: "intent-only",
}

type mcpFlagParityInput struct {
	Bundles     map[string][]byte // train id -> bundle bytes
	SSTBase     []byte            // config/smackerel.yaml bytes
	ConfigSh    []byte            // scripts/commands/config.sh bytes
	SmackerelSh []byte            // smackerel.sh bytes
}

type mcpFlagSSTDoc struct {
	MCP struct {
		KnowledgeServer yaml.Node `yaml:"knowledge_server"`
	} `yaml:"mcp"`
}

// mcpSSTBaseValue returns the SST base mcp.knowledge_server as a bool.
func mcpSSTBaseValue(sst []byte) (bool, error) {
	var doc mcpFlagSSTDoc
	if err := yaml.Unmarshal(sst, &doc); err != nil {
		return false, fmt.Errorf("SST is not valid YAML: %w", err)
	}
	n := doc.MCP.KnowledgeServer
	if n.Kind == 0 {
		return false, fmt.Errorf("SST does not declare mcp.knowledge_server")
	}
	if n.Tag != "!!bool" {
		return false, fmt.Errorf("mcp.knowledge_server is %s (%q); only true|false are valid", n.Tag, n.Value)
	}
	return n.Value == "true", nil
}

// mcpCodeReferencesFeatureFlags reports the first non-comment line of a shell
// script that mentions a feature-flags bundle file. A line whose first
// non-blank character is '#' is a comment and is ignored.
func mcpCodeReferencesFeatureFlags(script []byte) (int, string, bool) {
	for i, line := range strings.Split(string(script), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.Contains(trimmed, "feature-flags.") {
			return i + 1, trimmed, true
		}
	}
	return 0, "", false
}

// assertMCPFlagParity is the validator under test. The live test and every
// adversarial fixture drive this SAME function.
func assertMCPFlagParity(in mcpFlagParityInput, rec mcpFlagRecordedState) error {
	// (1) and (2): declared in every bundle, ON in exactly `next`.
	if err := assertMCPFlagBundles(in.Bundles); err != nil {
		return err
	}
	// (3) the dangerous direction: SST base ON while any bundle is OFF.
	sstOn, err := mcpSSTBaseValue(in.SSTBase)
	if err != nil {
		return err
	}
	trains := make([]string, 0, len(in.Bundles))
	for tr := range in.Bundles {
		trains = append(trains, tr)
	}
	sort.Strings(trains)
	var off []string
	for _, tr := range trains {
		var doc mcpFlagBundle
		if err := yaml.Unmarshal(in.Bundles[tr], &doc); err != nil {
			return fmt.Errorf("train %q bundle is not valid YAML: %w", tr, err)
		}
		if doc.Flags[mcpFlagName].Value != "true" {
			off = append(off, tr)
		}
	}
	if sstOn && len(off) > 0 {
		return fmt.Errorf("SST base mcp.knowledge_server is true but the %v bundle(s) are false: an edit to the shared key would mount /mcp in a train that declares it OFF", off)
	}
	// (4) the recorded divergence, both directions.
	if strings.TrimSpace(rec.Decision) == "" {
		return fmt.Errorf("the recorded divergence cites no decision; it must name OPD-109-FLAG-PROJECTION")
	}
	var next mcpFlagBundle
	if err := yaml.Unmarshal(in.Bundles[mcpFlagOwningTrain], &next); err != nil {
		return err
	}
	nextOn := next.Flags[mcpFlagName].Value == "true"
	if nextOn != rec.NextBundleOn || sstOn != rec.SSTBaseOn {
		return fmt.Errorf("intent/runtime divergence drifted from the record (%s): next bundle=%v SST base=%v, recorded next bundle=%v SST base=%v; update the decision and the record together", rec.Decision, nextOn, sstOn, rec.NextBundleOn, rec.SSTBaseOn)
	}
	// (5) truth-pin: nothing projects a bundle into the runtime value.
	for name, src := range map[string][]byte{"scripts/commands/config.sh": in.ConfigSh, "smackerel.sh": in.SmackerelSh} {
		if line, text, found := mcpCodeReferencesFeatureFlags(src); found {
			return fmt.Errorf("%s:%d reads a feature-flags file in code (%q): bundle projection has landed, so this intent-only guard must be replaced by the projection's own test", name, line, text)
		}
	}
	return nil
}

func liveMCPFlagParityInput(t *testing.T) mcpFlagParityInput {
	t.Helper()
	root := releaseTrainsRepoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "config", "release-trains.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc trainsDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	in := mcpFlagParityInput{Bundles: map[string][]byte{}}
	for _, tr := range doc.Trains {
		b, err := os.ReadFile(filepath.Join(root, tr.FlagsBundle))
		if err != nil {
			t.Fatalf("train %q bundle: %v", tr.ID, err)
		}
		in.Bundles[tr.ID] = b
	}
	read := func(rel string) []byte {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	in.SSTBase = read("config/smackerel.yaml")
	in.ConfigSh = read("scripts/commands/config.sh")
	in.SmackerelSh = read("smackerel.sh")
	return in
}

// TestMCPFlagParity_LiveFiles_TP_09_01 holds assertions (1)-(5) on the files
// as committed, and pins the operator documentation of the recorded state.
func TestMCPFlagParity_LiveFiles_TP_09_01(t *testing.T) {
	in := liveMCPFlagParityInput(t)
	if err := assertMCPFlagParity(in, mcpFlagRecordedDivergence); err != nil {
		t.Fatalf("live configuration violates the spec 109 flag-parity guard: %v", err)
	}
	sstOn, err := mcpSSTBaseValue(in.SSTBase)
	if err != nil {
		t.Fatal(err)
	}
	if sstOn {
		t.Fatalf("SST base mcp.knowledge_server is true; the recorded state requires false")
	}

	ops, err := os.ReadFile(filepath.Join(releaseTrainsRepoRoot(t), "docs", "Operations.md"))
	if err != nil {
		t.Fatal(err)
	}
	norm := strings.ToLower(strings.NewReplacer("`", "", "*", "").Replace(string(ops)))
	norm = strings.Join(strings.Fields(norm), " ")
	for _, want := range []string{
		strings.ToLower(mcpFlagRecordedDivergence.Decision),
		"intent only",
		"reachability check",
	} {
		if !strings.Contains(norm, want) {
			t.Errorf("docs/Operations.md does not state %q; the recorded intent/runtime gap must be documented for operators", want)
		}
	}
}

// TestMCPFlagParity_Adversarial_TP_09_02 runs the SAME validator over fixtures
// that each break exactly one assertion. A guard that only sees the correct
// shape cannot prove it would reject the wrong one.
func TestMCPFlagParity_Adversarial_TP_09_02(t *testing.T) {
	sst := func(v string) []byte {
		return []byte("mcp:\n  knowledge_server: " + v + "\n  audience: x\n")
	}
	good := func() mcpFlagParityInput {
		return mcpFlagParityInput{
			Bundles:     map[string][]byte{"next": mcpBundle("next", "true"), "mvp": mcpBundle("mvp", "false")},
			SSTBase:     sst("false"),
			ConfigSh:    []byte("#!/usr/bin/env bash\n# config/feature-flags.<train>.yaml is intent only\nX=1\n"),
			SmackerelSh: []byte("#!/usr/bin/env bash\necho ok\n"),
		}
	}
	record := mcpFlagRecordedDivergence

	if err := assertMCPFlagParity(good(), record); err != nil {
		t.Fatalf("the baseline fixture must conform (a comment naming feature-flags is allowed): %v", err)
	}

	cases := []struct {
		name string
		mut  func(*mcpFlagParityInput, *mcpFlagRecordedState)
		want string
	}{
		{"bundle missing the flag", func(i *mcpFlagParityInput, _ *mcpFlagRecordedState) {
			i.Bundles["mvp"] = []byte("version: 1\ntrain: mvp\nflags: {}\n")
		}, "does not declare"},
		{"true in two trains", func(i *mcpFlagParityInput, _ *mcpFlagRecordedState) {
			i.Bundles["mvp"] = mcpBundle("mvp", "true")
		}, "exactly one"},
		{"SST base true while mvp is false", func(i *mcpFlagParityInput, _ *mcpFlagRecordedState) {
			i.SSTBase = sst("true")
		}, "would mount /mcp"},
		{"SST base absent", func(i *mcpFlagParityInput, _ *mcpFlagRecordedState) {
			i.SSTBase = []byte("mcp:\n  audience: x\n")
		}, "does not declare mcp.knowledge_server"},
		{"SST base quoted string", func(i *mcpFlagParityInput, _ *mcpFlagRecordedState) {
			i.SSTBase = sst(`"false"`)
		}, "only true|false"},
		{"divergence changed: record says SST on, live is off", func(_ *mcpFlagParityInput, r *mcpFlagRecordedState) {
			r.SSTBaseOn = true
		}, "drifted from the record"},
		{"divergence changed: record says next off, live is on", func(_ *mcpFlagParityInput, r *mcpFlagRecordedState) {
			r.NextBundleOn = false
		}, "drifted from the record"},
		{"record cites no decision", func(_ *mcpFlagParityInput, r *mcpFlagRecordedState) {
			r.Decision = ""
		}, "cites no decision"},
		{"config.sh reads feature-flags in code", func(i *mcpFlagParityInput, _ *mcpFlagRecordedState) {
			i.ConfigSh = append(i.ConfigSh, []byte("FLAGS=$(yq '.flags' config/feature-flags.next.yaml)\n")...)
		}, "reads a feature-flags file in code"},
		{"smackerel.sh reads feature-flags in code", func(i *mcpFlagParityInput, _ *mcpFlagRecordedState) {
			i.SmackerelSh = append(i.SmackerelSh, []byte("  cat \"$DIR/config/feature-flags.mvp.yaml\"\n")...)
		}, "reads a feature-flags file in code"},
	}
	for _, c := range cases {
		in, rec := good(), record
		c.mut(&in, &rec)
		err := assertMCPFlagParity(in, rec)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want violation containing %q", c.name, err, c.want)
		}
	}
}
