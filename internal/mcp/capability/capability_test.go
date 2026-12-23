package capability

import (
	"context"
	"strings"
	"testing"
	"time"
)

func okDesc(id ToolID, ts ToolsetID) Descriptor {
	return Descriptor{
		ID: id, Toolset: ts, Description: "d",
		Input:  Schema{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}},
		Output: Schema{"type": "object", "properties": map[string]any{"r": map[string]any{"type": "string"}}},
		Egress: EgressLocal, Timeout: time.Second,
		Readiness: func(context.Context) Readiness { return Readiness{Available: true} },
		Handler:   func(context.Context, Invocation) (Result, error) { return Result{}, nil },
	}
}

func TestManifest_EmptyInScope01_AndACopy(t *testing.T) {
	if got := Manifest(); len(got) != 0 {
		t.Fatalf("scope 01 exports %d tools; the foundation must export none (no fabricated capability)", len(got))
	}
	if err := Validate(Manifest()); err != nil {
		t.Fatal(err)
	}
}

func TestInventory_NineNamesMatchSpecD5(t *testing.T) {
	if len(Inventory) != 9 {
		t.Fatalf("inventory has %d names, spec D5 lists 9", len(Inventory))
	}
	for _, n := range Inventory {
		if !nameRule.MatchString(string(n)) || !strings.HasPrefix(string(n), "smackerel_") {
			t.Errorf("inventory name %q violates T1 / the smackerel_ prefix", n)
		}
	}
}

func TestValidate_Refusals(t *testing.T) {
	good := okDesc("smackerel_daily_brief", ToolsetContext)
	if err := Validate([]Descriptor{good}); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	mut := func(f func(*Descriptor)) []Descriptor { d := good; f(&d); return []Descriptor{d} }
	cases := map[string][]Descriptor{
		"name not in D5 inventory": mut(func(d *Descriptor) { d.ID = "smackerel_invented" }),
		"bad charset":              mut(func(d *Descriptor) { d.ID = "smackerel recall" }),
		"duplicate":                {good, good},
		"toolset exports no names": mut(func(d *Descriptor) { d.Toolset = "external" }),
		"bare object input":        mut(func(d *Descriptor) { d.Input = Schema{"type": "object"} }),
		"empty output":             mut(func(d *Descriptor) { d.Output = nil }),
		"no handler":               mut(func(d *Descriptor) { d.Handler = nil }),
		"no readiness":             mut(func(d *Descriptor) { d.Readiness = nil }),
		"no per-tool timeout":      mut(func(d *Descriptor) { d.Timeout = 0 }),
		"no description":           mut(func(d *Descriptor) { d.Description = "" }),
		"bad egress":               mut(func(d *Descriptor) { d.Egress = "somewhere" }),
		"provenance missing fields": mut(func(d *Descriptor) {
			d.Provenance = ProvenanceRequired
			d.Output = Schema{"type": "object", "properties": map[string]any{"trace_token": 1}}
		}),
		"D5 T2 order violated": {okDesc("smackerel_recall", ToolsetMemoryRead), okDesc("smackerel_daily_brief", ToolsetContext)},
		"name order violated":  {okDesc("smackerel_daily_brief", ToolsetContext), okDesc("smackerel_active_topics", ToolsetContext)},
	}
	for name, ds := range cases {
		if err := Validate(ds); err == nil {
			t.Errorf("%s: Validate accepted it", name)
		}
	}
	// In-order set across toolsets validates.
	if err := Validate([]Descriptor{okDesc("smackerel_active_topics", ToolsetContext), okDesc("smackerel_daily_brief", ToolsetContext), okDesc("smackerel_recall", ToolsetMemoryRead)}); err != nil {
		t.Fatalf("ordered manifest: %v", err)
	}
	// ProvenanceRequired with all six fields validates.
	p := good
	p.Provenance = ProvenanceRequired
	props := map[string]any{}
	for _, f := range provenanceFields {
		props[f] = map[string]any{"type": "string"}
	}
	p.Output = Schema{"type": "object", "properties": props}
	if err := Validate([]Descriptor{p}); err != nil {
		t.Fatalf("complete provenance output: %v", err)
	}
}
