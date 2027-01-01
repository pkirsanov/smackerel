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
