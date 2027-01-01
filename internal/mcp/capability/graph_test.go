package capability

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

type fakeGraph struct {
	nCalls, tCalls int
	lastN          NeighborQuery
	lastT          TopicQuery
	n              projection.GraphNeighbors
	t              projection.GraphTopic
	ok             bool
	err            error
}

func (f *fakeGraph) Neighbors(_ context.Context, q NeighborQuery) (projection.GraphNeighbors, bool, error) {
	f.nCalls++
	f.lastN = q
	return f.n, f.ok, f.err
}

func (f *fakeGraph) Topic(_ context.Context, q TopicQuery) (projection.GraphTopic, bool, error) {
	f.tCalls++
	f.lastT = q
	return f.t, f.ok, f.err
}

func graphDescriptors(t *testing.T, src GraphSource) (neighbors, topic Descriptor) {
	t.Helper()
	ds, err := GraphManifest(GraphDeps{Graph: src, GraphLimit: 7, ToolTimeout: time.Second})
	if err != nil {
		t.Fatalf("GraphManifest: %v", err)
	}
	if len(ds) != 2 {
		t.Fatalf("GraphManifest returned %d descriptors, want 2", len(ds))
	}
	return ds[0], ds[1]
}

// TP-05-01 (SCN-109-003 graph-read slice) — both graph.* descriptors declare
// the graph-read toolset, are opt-in with EMPTY RequiredData, carry the D5
// wire literal, declare idempotent=false and all four hints explicitly, and
// expose lifecycle_state in their output schema.
func TestGraphDescriptors_OptInNoDataScopeExplicitHints_TP_05_01(t *testing.T) {
	n, tp := graphDescriptors(t, &fakeGraph{})
	if n.ID != ToolGraphNeighbors || ToolGraphNeighbors != "smackerel_graph_neighbors" ||
		tp.ID != ToolGraphTopic || ToolGraphTopic != "smackerel_graph_topic" {
		t.Fatalf("wire names = %q / %q, want the D5 literals", n.ID, tp.ID)
	}
	want := Annotations{ReadOnly: true, Destructive: false, Idempotent: false, OpenWorld: false}
	for _, d := range []Descriptor{n, tp} {
		if d.Toolset != ToolsetGraphRead {
			t.Errorf("%s toolset = %q, want graph-read", d.ID, d.Toolset)
		}
		if len(d.RequiredData) != 0 {
			t.Errorf("%s RequiredData = %v; graph-read deliberately has no data scope", d.ID, d.RequiredData)
		}
		if len(d.RequiredScopes) != 1 || d.RequiredScopes[0] != "mcp:graph-read" {
			t.Errorf("%s RequiredScopes = %v; an explicit operator grant is required (opt-in)", d.ID, d.RequiredScopes)
		}
		if d.Annotations != want || d.Annotations.Idempotent {
			t.Errorf("%s annotations = %+v, want the D5 row %+v (idempotent=false: lifecycle_state moves)", d.ID, d.Annotations, want)
		}
		if d.Egress != EgressLocal || d.Provenance != ProvenanceNone {
			t.Errorf("%s egress=%q provenance=%v, want local-inference / none", d.ID, d.Egress, d.Provenance)
		}
		if err := Validate([]Descriptor{d}); err != nil {
			t.Errorf("%s fails registration validation: %v", d.ID, err)
		}
		if r := d.Readiness(context.Background()); !r.Available {
			t.Errorf("%s wired readiness = %+v", d.ID, r)
		}
	}
	// lifecycle_state is first-class on every node the output can carry.
	nodeProps := n.Output["properties"].(map[string]any)["node"].(map[string]any)["properties"].(map[string]any)
	for _, f := range projection.GraphNodeClosedFieldSet {
		if _, ok := nodeProps[f]; !ok {
			t.Errorf("neighbors node schema is missing closed field %q", f)
		}
	}
	topicProps := tp.Output["properties"].(map[string]any)["topic"].(map[string]any)
	if topicProps["additionalProperties"] != false {
		t.Errorf("topic output schema is open")
	}
	tprops := topicProps["properties"].(map[string]any)
	if len(tprops) != len(projection.GraphTopicClosedFieldSet) {
		t.Errorf("topic schema has %d fields, projection has %d", len(tprops), len(projection.GraphTopicClosedFieldSet))
	}
	for _, f := range projection.GraphTopicClosedFieldSet {
		if _, ok := tprops[f]; !ok {
			t.Errorf("topic schema is missing closed field %q", f)
		}
	}
	for _, forbidden := range []string{"content_raw", "external_ref", "title", "summary", "entities"} {
		if _, ok := tprops[forbidden]; ok {
			t.Errorf("topic schema declares forbidden field %q", forbidden)
		}
	}
	// D5 T2 order: name ascending within the toolset.
	if err := Validate([]Descriptor{n, tp}); err != nil {
		t.Fatalf("pair fails order validation: %v", err)
	}
	// Nil source: registered, honestly not ready.
	nn, nt := graphDescriptors(t, nil)
	for _, d := range []Descriptor{nn, nt} {
		if r := d.Readiness(context.Background()); r.Available || r.Reason == "" {
			t.Errorf("%s nil source readiness = %+v, want unavailable with a reason", d.ID, r)
		}
	}
	if _, err := GraphManifest(GraphDeps{Graph: &fakeGraph{}, ToolTimeout: time.Second}); err == nil {
		t.Fatal("a missing graph limit must be refused (no default)")
	}
	if _, err := GraphManifest(GraphDeps{Graph: &fakeGraph{}, GraphLimit: 1}); err == nil {
		t.Fatal("a missing tool timeout must be refused (no default)")
	}
}

func TestGraphNeighborsHandler_ServiceBackedAndVariesWithData(t *testing.T) {
	src := &fakeGraph{ok: true, n: projection.GraphNeighbors{
		Node: projection.GraphNode{NodeType: "topic", NodeID: "t_1", Label: "Go", LifecycleState: "active"},
		Neighbors: []projection.GraphNeighbor{{Direction: "in", EdgeType: "BELONGS_TO", Weight: 1,
			Node: projection.GraphNode{NodeType: "artifact", NodeID: "a_1", LifecycleState: "processed"}}},
	}}
	d, _ := graphDescriptors(t, src)
	call := func(args string, inv Invocation) Result {
		t.Helper()
		inv.Arguments = []byte(args)
		r, err := d.Handler(context.Background(), inv)
		if err != nil {
			t.Fatalf("handler(%s): %v", args, err)
		}
		return r
	}
	sources := routing.SourceFilter{Restrict: true, Allowed: []string{"rss"}}
	a := call(`{"node_type":"topic","node_id":"t_1"}`, Invocation{Sources: sources})
	if src.nCalls != 1 || src.lastN.NodeType != "topic" || src.lastN.NodeID != "t_1" || src.lastN.Limit != 7 ||
		!src.lastN.Sources.Restrict || src.lastN.Sources.Allowed[0] != "rss" {
		t.Fatalf("service query = %+v (calls=%d); limit and credential source predicate must reach it", src.lastN, src.nCalls)
	}
	src.n = projection.GraphNeighbors{Node: projection.GraphNode{NodeType: "person", NodeID: "p_9"}}
	b := call(`{"node_type":"person","node_id":"p_9"}`, Invocation{})
	ja, _ := json.Marshal(a.Content)
	jb, _ := json.Marshal(b.Content)
	if string(ja) == string(jb) {
		t.Fatalf("output is constant across different service data: %s", ja)
	}
	if !strings.Contains(string(ja), `"lifecycle_state":"active"`) || !strings.Contains(string(ja), `"lifecycle_state":"processed"`) {
		t.Fatalf("lifecycle_state missing from output: %s", ja)
	}
	if !strings.Contains(string(jb), `"neighbors":[]`) {
		t.Fatalf("an empty neighbour list must serialise as [], got %s", jb)
	}
	if len(a.Links) != 1 || a.Links[0].URI != "smackerel://topic/t_1" || len(b.Links) != 1 || b.Links[0].URI != "smackerel://person/p_9" {
		t.Fatalf("links = %+v / %+v, want one opaque resource_link per node", a.Links, b.Links)
	}
	if projection.ContainsRawContentKey(ja) {
		t.Fatalf("content_raw key in graph output: %s", ja)
	}
}

func TestGraphTopicHandler_ServiceBackedNotFoundAndErrors(t *testing.T) {
	src := &fakeGraph{ok: true, t: projection.GraphTopic{TopicID: "t_1", Name: "Go", LifecycleState: "hot", CaptureCount30d: 4,
		Artifacts: []projection.GraphArtifactRef{{ArtifactID: "a_1", Kind: "article", LifecycleState: "processed"}}}}
	_, d := graphDescriptors(t, src)
	r, err := d.Handler(context.Background(), Invocation{Arguments: []byte(`{"name":"Go"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if src.tCalls != 1 || src.lastT.Name != "Go" || src.lastT.ID != "" || src.lastT.Limit != 7 {
		t.Fatalf("service query = %+v", src.lastT)
	}
	j, _ := json.Marshal(r.Content)
	if !strings.Contains(string(j), `"lifecycle_state":"hot"`) || !strings.Contains(string(j), `"found":true`) || len(r.Links) != 1 {
		t.Fatalf("topic result = %s links=%v", j, r.Links)
	}

	violation := func(err error) bool {
		var oe *OutcomeError
		return errors.As(err, &oe) && oe.Outcome == agent.OutcomeInputSchemaViolation
	}
	for _, bad := range []string{``, `{}`, `{"topic_id":"a","name":"b"}`, `{"topic_id":"  "}`, `{"other":"x"}`, `{"name":"x"} trailing`} {
		if _, err := d.Handler(context.Background(), Invocation{Arguments: []byte(bad)}); !violation(err) {
			t.Errorf("topic args %q: err = %v, want input-schema-violation", bad, err)
		}
	}
	n, _ := graphDescriptors(t, &fakeGraph{})
	for _, bad := range []string{``, `{}`, `{"node_type":"topic"}`, `{"node_type":"planet","node_id":"x"}`, `{"node_type":"topic","node_id":" "}`, `{"node_type":"topic","node_id":"x","extra":1}`} {
		if _, err := n.Handler(context.Background(), Invocation{Arguments: []byte(bad)}); !violation(err) {
			t.Errorf("neighbors args %q: err = %v, want input-schema-violation", bad, err)
		}
	}

	nf := &fakeGraph{ok: false}
	nn, nt := graphDescriptors(t, nf)
	r1, err := nt.Handler(context.Background(), Invocation{Arguments: []byte(`{"topic_id":"nope"}`)})
	j1, _ := json.Marshal(r1.Content)
	if err != nil || !strings.Contains(string(j1), `"found":false`) || len(r1.Links) != 0 {
		t.Fatalf("unknown topic = %s links=%v err=%v", j1, r1.Links, err)
	}
	r2, err := nn.Handler(context.Background(), Invocation{Arguments: []byte(`{"node_type":"topic","node_id":"nope"}`)})
	j2, _ := json.Marshal(r2.Content)
	if err != nil || !strings.Contains(string(j2), `"found":false`) || len(r2.Links) != 0 {
		t.Fatalf("unknown node = %s links=%v err=%v", j2, r2.Links, err)
	}

	ed, et := graphDescriptors(t, &fakeGraph{err: errors.New("db down")})
	for _, c := range []struct {
		d    Descriptor
		args string
	}{{ed, `{"node_type":"topic","node_id":"x"}`}, {et, `{"topic_id":"x"}`}} {
		_, err := c.d.Handler(context.Background(), Invocation{Arguments: []byte(c.args)})
		var oe *OutcomeError
		if !errors.As(err, &oe) || oe.Outcome != agent.OutcomeToolError {
			t.Errorf("%s: service error mapped to %v, want tool error", c.d.ID, err)
		}
	}
	// PII-shaped id: no link is emitted (R-109-RES3), the call still succeeds.
	pn, _ := graphDescriptors(t, &fakeGraph{ok: true, n: projection.GraphNeighbors{Node: projection.GraphNode{NodeType: "person", NodeID: "ada@example.com"}}})
	pr, err := pn.Handler(context.Background(), Invocation{Arguments: []byte(`{"node_type":"person","node_id":"ada@example.com"}`)})
	if err != nil || len(pr.Links) != 0 {
		t.Fatalf("PII-shaped id produced links %v err %v", pr.Links, err)
	}
}
