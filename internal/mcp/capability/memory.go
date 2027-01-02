package capability

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// The two `memory-read` tools (spec 109 D5 Tool Inventory, Scope 03). Their
// spec §8.2 names are memory.search and memory.get_artifact_projection; the
// exported wire names are the D5 literals below, never derived.
const (
	ToolGetArtifact ToolID = "smackerel_get_artifact"
	ToolRecall      ToolID = "smackerel_recall"
)

// Provenance is the six §9 retrieval provenance fields of one call. They are
// mandatory and non-omittable: a client must never infer "no fallback" from a
// field's absence (UX-F-004, R-109-UX15).
type Provenance struct {
	SourceKind             string `json:"source_kind"`
	RetrievalStrategy      string `json:"retrieval_strategy"`
	RetrievalReason        string `json:"retrieval_reason"`
	RetrievalFellBack      bool   `json:"retrieval_fell_back"`
	RetrievalContractKnown bool   `json:"retrieval_contract_known"`
	TraceToken             string `json:"trace_token"`
}

// MemoryQuery is one smackerel_recall request, already validated against the
// closed input schema. Sources is the allowed-source predicate the domain
// service applies in SQL (F-109-006); this package only passes it on.
type MemoryQuery struct {
	Query   string
	Limit   int
	Shape   string // optional client shape hint; "" means none
	Sources routing.SourceFilter
}

// MemoryResult is what the domain service returns: compact Projections plus
// the provenance of the routing decision that produced them.
type MemoryResult struct {
	Provenance Provenance
	Artifacts  []projection.Artifact
}

// MemorySource is the domain-service seam behind the `memory-read` toolset.
// The production adapter (internal/mcpdomain) injects the spec-095
// routing.Executor; this package never imports a database driver and never
// calls internal/api/search.go (design §6).
type MemorySource interface {
	Recall(ctx context.Context, q MemoryQuery) (MemoryResult, error)
	// GetArtifact returns at most one Projection. Found is the length of
	// Artifacts; an artifact the caller may not read is indistinguishable from
	// one that does not exist.
	GetArtifact(ctx context.Context, id string, sources routing.SourceFilter) (MemoryResult, error)
}

// MemoryDeps are the collaborators of the `memory-read` toolset. Every field is
// supplied by the caller from the SST; there is no default. A nil Memory is
// legal and honest: the tools register Readiness.Available=false.
type MemoryDeps struct {
	Memory      MemorySource
	RecallLimit int
	// QueryMaxChars bounds the smackerel_recall query in characters
	// (mcp.recall_query_max_chars). The input schema's maxLength is generated
	// from it and the handler re-checks it; a longer query never reaches SQL.
	QueryMaxChars int
	ToolTimeout   time.Duration
}

// MemoryManifest builds the `memory-read` descriptors in D5 T2 order (name
// ascending within the toolset). Both require the corpus data scope.
func MemoryManifest(d MemoryDeps) ([]Descriptor, error) {
	switch {
	case d.RecallLimit <= 0:
		return nil, errors.New("capability: RecallLimit must be > 0 (mcp.recall_limit)")
	case d.QueryMaxChars <= 0:
		return nil, errors.New("capability: QueryMaxChars must be > 0 (mcp.recall_query_max_chars)")
	case d.ToolTimeout <= 0:
		return nil, errors.New("capability: ToolTimeout must be > 0 (mcp.tool_timeout_seconds)")
	}
	read := Annotations{ReadOnly: true, Destructive: false, Idempotent: false, OpenWorld: false}
	ready := func(context.Context) Readiness {
		if d.Memory != nil {
			return Readiness{Available: true}
		}
		return Readiness{Reason: "retrieval executor is not wired"}
	}
	provProps := func() map[string]any {
		return map[string]any{
			"source_kind":              map[string]any{"type": "string"},
			"retrieval_strategy":       map[string]any{"type": "string"},
			"retrieval_reason":         map[string]any{"type": "string"},
			"retrieval_fell_back":      map[string]any{"type": "boolean"},
			"retrieval_contract_known": map[string]any{"type": "boolean"},
			"trace_token":              map[string]any{"type": "string"},
		}
	}
	artifactSchema := map[string]any{"type": "object", "additionalProperties": false, "properties": func() map[string]any {
		p := provProps()
		for k, v := range map[string]any{
			"artifact_id": map[string]any{"type": "string"}, "kind": map[string]any{"type": "string"},
			"title": map[string]any{"type": "string"}, "summary": map[string]any{"type": "string"},
			"entities": map[string]any{"type": "array"}, "topics": map[string]any{"type": "array"},
			"lifecycle_state": map[string]any{"type": "string"},
			"created_at":      map[string]any{"type": "string"}, "observed_at": map[string]any{"type": "string"},
			"deep_link": map[string]any{"type": "string"},
		} {
			p[k] = v
		}
		return p
	}()}
	recallOutProps := provProps()
	recallOutProps["results"] = map[string]any{"type": "array", "items": artifactSchema}
	getOutProps := provProps()
	getOutProps["found"] = map[string]any{"type": "boolean"}
	getOutProps["artifact"] = artifactSchema

	ds := []Descriptor{
		{
			ID:          ToolGetArtifact,
			Description: "One artifact's processed Projection by id (never its raw content). An id the credential may not read is indistinguishable from an id that does not exist.",
			Toolset:     ToolsetMemoryRead,
			Input: Schema{"type": "object", "additionalProperties": false, "required": []any{"artifact_id"}, "properties": map[string]any{
				"artifact_id": map[string]any{"type": "string", "minLength": 1},
			}},
			Output:         Schema{"type": "object", "additionalProperties": false, "properties": getOutProps},
			RequiredScopes: []Scope{"mcp:memory-read"},
			RequiredData:   []DataScope{DataScopeCorpus},
			Egress:         EgressLocal,
			Annotations:    read,
			Provenance:     ProvenanceRequired,
			Readiness:      ready,
			Timeout:        d.ToolTimeout,
			Handler:        getArtifactHandler(d.Memory),
		},
		{
			ID:          ToolRecall,
			Description: "Vague natural-language recall over the knowledge base. Returns compact Projections with all six retrieval provenance fields, plus resource_link references; never raw content.",
			Toolset:     ToolsetMemoryRead,
			Input: Schema{"type": "object", "additionalProperties": false, "required": []any{"query"}, "properties": map[string]any{
				"query": map[string]any{"type": "string", "minLength": 1, "maxLength": d.QueryMaxChars},
				"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": d.RecallLimit},
				"retrieval_shape": map[string]any{"type": "string", "enum": []any{
					string(routing.ShapeWholeDocumentSummary), string(routing.ShapeAggregateSpend),
					string(routing.ShapeDossier), string(routing.ShapeVagueRecall)}},
			}},
			Output:         Schema{"type": "object", "additionalProperties": false, "properties": recallOutProps},
			RequiredScopes: []Scope{"mcp:memory-read"},
			RequiredData:   []DataScope{DataScopeCorpus},
			Egress:         EgressLocal,
			Annotations:    read,
			Provenance:     ProvenanceRequired,
			Readiness:      ready,
			Timeout:        d.ToolTimeout,
			Handler:        recallHandler(d.Memory, d.RecallLimit, d.QueryMaxChars),
		},
	}
	if err := Validate(ds); err != nil {
		return nil, err
	}
	return ds, nil
}

// Manifest concatenates toolset manifests in D5 T2 order (toolset ordinal,
// name ascending) and validates the whole. The result is a slice.
func Manifest(parts ...[]Descriptor) ([]Descriptor, error) {
	var all []Descriptor
	for _, p := range parts {
		all = append(all, p...)
	}
	sortByD5(all)
	if err := Validate(all); err != nil {
		return nil, err
	}
	return all, nil
}

// sortByD5 is an insertion sort on (toolset ordinal, name): stable, no map.
func sortByD5(ds []Descriptor) {
	for i := 1; i < len(ds); i++ {
		for j := i; j > 0; j-- {
			a, b := ds[j-1], ds[j]
			oa, ob := ToolsetOrdinal(a.Toolset), ToolsetOrdinal(b.Toolset)
			if oa < ob || (oa == ob && a.ID < b.ID) {
				break
			}
			ds[j-1], ds[j] = ds[j], ds[j-1]
		}
	}
}

// decodeStrict decodes the tool arguments into v, refusing unknown fields and
// trailing data: a schema violation is the §12 invalid-params carve-out.
func decodeStrict(raw []byte, v any) error {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 {
		return &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
	}
	dec := json.NewDecoder(bytes.NewReader(t))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		return &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
	}
	return nil
}

type recallOut struct {
	Provenance
	Results []projection.Artifact `json:"results"`
}

type getOut struct {
	Provenance
	Found    bool                 `json:"found"`
	Artifact *projection.Artifact `json:"artifact"`
}

func recallHandler(src MemorySource, bound, queryMaxChars int) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		var in struct {
			Query          string `json:"query"`
			Limit          *int   `json:"limit"`
			RetrievalShape string `json:"retrieval_shape"`
		}
		if err := decodeStrict(inv.Arguments, &in); err != nil {
			return Result{}, err
		}
		violation := &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
		// One normalized value is both bounded and passed on: the source (and
		// so SQL) never sees the untrimmed input (F-109-AUD2-01).
		q := strings.TrimSpace(in.Query)
		// Counted in runes after trimming. An over-long query is refused here,
		// before the source (and so any SQL) is reached (F-109-AUD-07).
		if q == "" || utf8.RuneCountInString(q) > queryMaxChars {
			return Result{}, violation
		}
		limit := bound
		if in.Limit != nil {
			if *in.Limit < 1 || *in.Limit > bound {
				return Result{}, violation
			}
			limit = *in.Limit
		}
		if in.RetrievalShape != "" && !routing.IsValidQueryShape(routing.QueryShape(in.RetrievalShape)) {
			return Result{}, violation
		}
		if src == nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError}
		}
		res, err := src.Recall(ctx, MemoryQuery{Query: q, Limit: limit, Shape: in.RetrievalShape, Sources: inv.Sources})
		if err != nil {
			// A genuine error is a tool error, never an empty result set
			// (R-109-UX20): "no results found" over a provider error is a
			// forbidden rendering.
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError, Cause: err}
		}
		arts := res.Artifacts
		if arts == nil {
			arts = []projection.Artifact{}
		}
		return Result{
			Content:    recallOut{Provenance: res.Provenance, Results: arts},
			TraceToken: res.Provenance.TraceToken,
			FellBack:   res.Provenance.RetrievalFellBack,
			Links:      resourceLinks(arts),
		}, nil
	}
}

func getArtifactHandler(src MemorySource) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		var in struct {
			ArtifactID string `json:"artifact_id"`
		}
		if err := decodeStrict(inv.Arguments, &in); err != nil {
			return Result{}, err
		}
		if strings.TrimSpace(in.ArtifactID) == "" {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
		}
		if src == nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError}
		}
		res, err := src.GetArtifact(ctx, in.ArtifactID, inv.Sources)
		if err != nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError, Cause: err}
		}
		out := getOut{Provenance: res.Provenance}
		var links []ResourceLink
		if len(res.Artifacts) > 0 {
			a := res.Artifacts[0]
			out.Found, out.Artifact = true, &a
			links = resourceLinks(res.Artifacts[:1])
		}
		return Result{Content: out, TraceToken: res.Provenance.TraceToken, FellBack: res.Provenance.RetrievalFellBack, Links: links}, nil
	}
}

// ResourceLink is one `resource_link` transport content entry (spec §9B
// R-109-RES1): a reference, never content. It is NOT a Projection field.
type ResourceLink struct {
	URI  string
	Name string
}

// resourceLinks builds the links for a result set through the single
// projection.ResourceURI constructor. An identifier that is not a valid opaque
// surrogate is skipped rather than emitted: a link is never worth a URI that
// could carry PII.
func resourceLinks(arts []projection.Artifact) []ResourceLink {
	var out []ResourceLink
	seen := map[string]struct{}{}
	add := func(kind projection.ResourceKind, name, id string) {
		oid, err := projection.NewOpaqueID(id)
		if err != nil {
			return
		}
		uri, err := projection.ResourceURI(kind, oid)
		if err != nil {
			return
		}
		if _, dup := seen[uri]; dup {
			return
		}
		seen[uri] = struct{}{}
		out = append(out, ResourceLink{URI: uri, Name: name})
	}
	for _, a := range arts {
		add(projection.ResourceArtifact, "artifact", a.ArtifactID)
		for _, t := range a.Topics {
			add(projection.ResourceTopic, "topic", t.ID)
		}
	}
	return out
}
