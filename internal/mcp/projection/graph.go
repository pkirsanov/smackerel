package projection

import "encoding/json"

// The types below are the processed knowledge-graph projections served by the
// `graph-read` toolset (spec 109 D5 `smackerel_graph_neighbors` and
// `smackerel_graph_topic`, Scope 05). They sit beside Artifact and Person and
// obey the same closure rule (design §7): no map, interface, pointer or raw
// byte slice, so content_raw, an embedding, external_ref, contact details or a
// free-text note has nowhere to go.
//
// lifecycle_state is a first-class field (Product Principle 3): a node is
// reported with where it is in its life, not as a flat snapshot.
//
// The graph-read toolset declares NO corpus data scope, so an artifact appears
// here only as a reference (opaque id, kind, lifecycle state). Its title,
// summary and entities stay behind the memory-read toolset and the corpus
// data scope.

// GraphNode is one vertex. Label is the topic name for a topic node and ""
// for every other node type (an artifact title is corpus content; a person
// name belongs to the person-context grant). LifecycleState is the topic
// lifecycle state for a topic, the processing state for an artifact, and ""
// for a person, which has no lifecycle.
type GraphNode struct {
	NodeType       string `json:"node_type"`
	NodeID         string `json:"node_id"`
	Label          string `json:"label"`
	LifecycleState string `json:"lifecycle_state"`
}

// GraphNeighbor is one typed edge from the queried node to a neighbour.
// Direction is "out" (queried node is the edge source) or "in".
type GraphNeighbor struct {
	Direction string    `json:"direction"`
	EdgeType  string    `json:"edge_type"`
	Weight    float64   `json:"weight"`
	Node      GraphNode `json:"node"`
}

// GraphNeighbors is the result of a neighbour traversal. Truncated is true
// when more neighbours exist than the configured bound returned.
type GraphNeighbors struct {
	Node      GraphNode       `json:"node"`
	Neighbors []GraphNeighbor `json:"neighbors"`
	Truncated bool            `json:"truncated"`
}

// GraphArtifactRef references an artifact linked to a topic. No title.
type GraphArtifactRef struct {
	ArtifactID     string `json:"artifact_id"`
	Kind           string `json:"kind"`
	LifecycleState string `json:"lifecycle_state"`
}

// GraphTopic is one topic node with its lifecycle state and linked artifacts.
type GraphTopic struct {
	TopicID         string             `json:"topic_id"`
	Name            string             `json:"name"`
	LifecycleState  string             `json:"lifecycle_state"`
	CaptureCount30d int                `json:"capture_count_30d"`
	Artifacts       []GraphArtifactRef `json:"artifacts"`
	Truncated       bool               `json:"truncated"`
	// AggregatesWithheld is true when the credential is source-restricted:
	// capture_count_30d is a stored cross-source counter, so it is serialised as
	// JSON null and this flag says so (design.md section 11.2, F-109-AUD-03).
	AggregatesWithheld bool `json:"aggregates_withheld"`
}

// MarshalJSON serialises the closed GraphTopic. The pointer-typed wire struct is
// private to this method and only expresses JSON null.
func (t GraphTopic) MarshalJSON() ([]byte, error) {
	type wire struct {
		TopicID            string             `json:"topic_id"`
		Name               string             `json:"name"`
		LifecycleState     string             `json:"lifecycle_state"`
		CaptureCount30d    *int               `json:"capture_count_30d"`
		Artifacts          []GraphArtifactRef `json:"artifacts"`
		Truncated          bool               `json:"truncated"`
		AggregatesWithheld bool               `json:"aggregates_withheld"`
	}
	w := wire{TopicID: t.TopicID, Name: t.Name, LifecycleState: t.LifecycleState, Artifacts: t.Artifacts,
		Truncated: t.Truncated, AggregatesWithheld: t.AggregatesWithheld}
	if !t.AggregatesWithheld {
		w.CaptureCount30d = &t.CaptureCount30d
	}
	return json.Marshal(w)
}

// Closed field sets in wire-name form; the projection test asserts set
// equality with each struct in both directions.
var (
	GraphNodeClosedFieldSet        = []string{"node_type", "node_id", "label", "lifecycle_state"}
	GraphNeighborClosedFieldSet    = []string{"direction", "edge_type", "weight", "node"}
	GraphNeighborsClosedFieldSet   = []string{"node", "neighbors", "truncated"}
	GraphArtifactRefClosedFieldSet = []string{"artifact_id", "kind", "lifecycle_state"}
	GraphTopicClosedFieldSet       = []string{"topic_id", "name", "lifecycle_state", "capture_count_30d", "artifacts", "truncated", "aggregates_withheld"}
)

// GraphNodeTypes is the closed vocabulary of node types a traversal may start
// from.
var GraphNodeTypes = []string{"artifact", "topic", "person"}
