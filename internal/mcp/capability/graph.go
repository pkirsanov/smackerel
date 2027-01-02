package capability

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// The two `graph-read` wire names (spec 109 D5 Tool Inventory, Scope 05). Their
// spec §8.2 names are graph.get_neighbors and graph.get_topic; the exported
// name is the literal, never derived.
const (
	ToolGraphNeighbors ToolID = "smackerel_graph_neighbors"
	ToolGraphTopic     ToolID = "smackerel_graph_topic"
)

// NeighborQuery selects one node and bounds the traversal. Limit comes from
// the SST (mcp.graph_limit); Sources is the credential's allowed-source
// predicate, applied in SQL to every artifact the result would expose.
type NeighborQuery struct {
	NodeType string
	NodeID   string
	Limit    int
	Sources  routing.SourceFilter
}

// TopicQuery selects one topic: exactly one of ID or Name is set. Name is an
// exact, case-insensitive match (topic names are unique).
type TopicQuery struct {
	ID      string
	Name    string
	Limit   int
	Sources routing.SourceFilter
}

// GraphSource is the knowledge-graph domain-service seam behind the
// `graph-read` toolset. The production adapter lives in internal/mcpdomain and
// reads the existing edges, topics and artifacts tables; it is a new VIEW over
// them, not a parallel index. ok is false when no such node exists (or, for an
// artifact, when the credential's source allow-list excludes it): an honest
// empty state, never an error.
type GraphSource interface {
	Neighbors(ctx context.Context, q NeighborQuery) (projection.GraphNeighbors, bool, error)
	Topic(ctx context.Context, q TopicQuery) (projection.GraphTopic, bool, error)
}

// GraphDeps are the collaborators of the `graph-read` toolset. There is no
// default for any of them. A nil Graph is legal and honest: both tools
// register Readiness.Available=false instead of handlers that fabricate.
type GraphDeps struct {
	Graph       GraphSource
	GraphLimit  int
	ToolTimeout time.Duration
}

func graphNodeSchema() map[string]any {
	return map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{
		"node_type":       map[string]any{"type": "string", "enum": stringsToAny(projection.GraphNodeTypes)},
		"node_id":         map[string]any{"type": "string"},
		"label":           map[string]any{"type": "string"},
		"lifecycle_state": map[string]any{"type": "string"},
	}}
}

func stringsToAny(in []string) []any {
	out := make([]any, len(in))
	for i, s := range in {
		out[i] = s
	}
	return out
}

// GraphManifest builds the `graph-read` descriptors in D5 T2 order (name
// ascending within the toolset). The toolset is opt-in and deliberately
// declares NO data scope (RequiredData is empty). Both tools are
// idempotent=false across time because lifecycle_state moves (Product
// Principle 3) — the same explicit-hint requirement SideEffectClass cannot
// express — and all four hints are declared explicitly.
func GraphManifest(d GraphDeps) ([]Descriptor, error) {
	switch {
	case d.GraphLimit <= 0:
		return nil, errors.New("capability: GraphLimit must be > 0 (mcp.graph_limit)")
	case d.ToolTimeout <= 0:
		return nil, errors.New("capability: ToolTimeout must be > 0 (mcp.tool_timeout_seconds)")
	}
	hints := Annotations{ReadOnly: true, Destructive: false, Idempotent: false, OpenWorld: false}
	ready := func(context.Context) Readiness {
		if d.Graph != nil {
			return Readiness{Available: true}
		}
		return Readiness{Reason: "knowledge-graph service is not wired"}
	}
	ds := []Descriptor{
		{
			ID:          ToolGraphNeighbors,
			Description: "Typed traversal to a node's neighbours in the knowledge graph. Give a node_type (artifact, topic or person) and its node_id; each neighbour carries its edge type, direction, weight and lifecycle_state. Artifacts appear as references only, never their content.",
			Toolset:     ToolsetGraphRead,
			Input: Schema{"type": "object", "additionalProperties": false, "required": []any{"node_type", "node_id"}, "properties": map[string]any{
				"node_type": map[string]any{"type": "string", "enum": stringsToAny(projection.GraphNodeTypes)},
				"node_id":   map[string]any{"type": "string", "minLength": 1},
			}},
			Output: Schema{"type": "object", "additionalProperties": false, "properties": map[string]any{
				"found": map[string]any{"type": "boolean"},
				"node":  graphNodeSchema(),
				"neighbors": map[string]any{"type": "array", "items": map[string]any{
					"type": "object", "additionalProperties": false, "properties": map[string]any{
						"direction": map[string]any{"type": "string", "enum": []any{"out", "in"}},
						"edge_type": map[string]any{"type": "string"},
						"weight":    map[string]any{"type": "number"},
						"node":      graphNodeSchema(),
					}}},
				"truncated": map[string]any{"type": "boolean"},
			}},
			RequiredScopes: []Scope{"mcp:graph-read"},
			RequiredData:   nil,
			Egress:         EgressLocal,
			Annotations:    hints,
			Provenance:     ProvenanceNone,
			Readiness:      ready,
			Timeout:        d.ToolTimeout,
			Handler:        graphNeighborsHandler(d.Graph, d.GraphLimit),
		},
		{
			ID:          ToolGraphTopic,
			Description: "One topic node from the knowledge graph with its lifecycle_state and the artifacts linked to it. Look a topic up by topic_id or by exact name. Linked artifacts are references only, never their content.",
			Toolset:     ToolsetGraphRead,
			Input: Schema{"type": "object", "additionalProperties": false, "minProperties": 1, "maxProperties": 1, "properties": map[string]any{
				"topic_id": map[string]any{"type": "string", "minLength": 1},
				"name":     map[string]any{"type": "string", "minLength": 1},
			}},
			Output: Schema{"type": "object", "additionalProperties": false, "properties": map[string]any{
				"found": map[string]any{"type": "boolean"},
				"topic": map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{
					"topic_id":        map[string]any{"type": "string"},
					"name":            map[string]any{"type": "string"},
					"lifecycle_state": map[string]any{"type": "string"},
					// Nullable: withheld (null) for a source-restricted credential.
					"capture_count_30d":   map[string]any{"type": []any{"integer", "null"}},
					"aggregates_withheld": map[string]any{"type": "boolean"},
					"artifacts": map[string]any{"type": "array", "items": map[string]any{
						"type": "object", "additionalProperties": false, "properties": map[string]any{
							"artifact_id":     map[string]any{"type": "string"},
							"kind":            map[string]any{"type": "string"},
							"lifecycle_state": map[string]any{"type": "string"},
						}}},
					"truncated": map[string]any{"type": "boolean"},
				}},
			}},
			RequiredScopes: []Scope{"mcp:graph-read"},
			RequiredData:   nil,
			Egress:         EgressLocal,
			Annotations:    hints,
			Provenance:     ProvenanceNone,
			Readiness:      ready,
			Timeout:        d.ToolTimeout,
			Handler:        graphTopicHandler(d.Graph, d.GraphLimit),
		},
	}
	if err := Validate(ds); err != nil {
		return nil, err
	}
	return ds, nil
}

type graphNeighborsOut struct {
	Found     bool                       `json:"found"`
	Node      projection.GraphNode       `json:"node"`
	Neighbors []projection.GraphNeighbor `json:"neighbors"`
	Truncated bool                       `json:"truncated"`
}

type graphTopicOut struct {
	Found bool                  `json:"found"`
	Topic projection.GraphTopic `json:"topic"`
}

func nodeLink(nodeType, id string) []ResourceLink {
	kind := map[string]projection.ResourceKind{
		"artifact": projection.ResourceArtifact, "topic": projection.ResourceTopic, "person": projection.ResourcePerson,
	}[nodeType]
	oid, err := projection.NewOpaqueID(id)
	if err != nil {
		return nil
	}
	uri, err := projection.ResourceURI(kind, oid)
	if err != nil {
		return nil
	}
	return []ResourceLink{{URI: uri, Name: nodeType}}
}

func graphNeighborsHandler(src GraphSource, limit int) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		var in struct {
			NodeType string `json:"node_type"`
			NodeID   string `json:"node_id"`
		}
		if err := decodeStrict(inv.Arguments, &in); err != nil {
			return Result{}, err
		}
		nodeType, id := strings.TrimSpace(in.NodeType), strings.TrimSpace(in.NodeID)
		valid := false
		for _, t := range projection.GraphNodeTypes {
			valid = valid || t == nodeType
		}
		if !valid || id == "" {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
		}
		if src == nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError}
		}
		n, ok, err := src.Neighbors(ctx, NeighborQuery{NodeType: nodeType, NodeID: id, Limit: limit, Sources: inv.Sources})
		if err != nil {
			// A genuine error is a tool error, never "node not found".
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError, Cause: err}
		}
		if !ok {
			return Result{Content: graphNeighborsOut{Neighbors: []projection.GraphNeighbor{}}}, nil
		}
		if n.Neighbors == nil {
			n.Neighbors = []projection.GraphNeighbor{}
		}
		return Result{
			Content: graphNeighborsOut{Found: true, Node: n.Node, Neighbors: n.Neighbors, Truncated: n.Truncated},
			Links:   nodeLink(n.Node.NodeType, n.Node.NodeID),
		}, nil
	}
}

func graphTopicHandler(src GraphSource, limit int) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		var in struct {
			TopicID string `json:"topic_id"`
			Name    string `json:"name"`
		}
		if err := decodeStrict(inv.Arguments, &in); err != nil {
			return Result{}, err
		}
		id, name := strings.TrimSpace(in.TopicID), strings.TrimSpace(in.Name)
		if (id == "") == (name == "") { // neither, or both
			return Result{}, &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
		}
		if src == nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError}
		}
		t, ok, err := src.Topic(ctx, TopicQuery{ID: id, Name: name, Limit: limit, Sources: inv.Sources})
		if err != nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError, Cause: err}
		}
		if !ok {
			return Result{Content: graphTopicOut{}}, nil
		}
		if t.Artifacts == nil {
			t.Artifacts = []projection.GraphArtifactRef{}
		}
		return Result{Content: graphTopicOut{Found: true, Topic: t}, Links: nodeLink("topic", t.TopicID)}, nil
	}
}
