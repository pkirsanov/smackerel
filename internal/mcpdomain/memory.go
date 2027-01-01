package mcpdomain

import (
	"context"
	"errors"
	"fmt"

	"github.com/smackerel/smackerel/internal/assistant/intent"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// Retriever is the spec-095 executor seam (design §6). *routing.Executor
// satisfies it; tests inject a spy to prove gate 4 precedes dispatch.
type Retriever interface {
	Retrieve(ctx context.Context, in intent.CompiledIntent, req routing.RetrievalRequest) (routing.RetrievalResult, routing.StrategySelection, error)
}

// RecordStore loads the PROCESSED projection rows for artifact ids. It applies
// the allowed-source predicate in its own SQL, so a row the caller may not read
// is never materialized (F-109-006). Order of ids is preserved.
type RecordStore interface {
	Records(ctx context.Context, ids []string, sources routing.SourceFilter) ([]projection.Record, error)
}

// Memory is the production capability.MemorySource: a thin adapter that
// compiles the query, dispatches through the injected routing.Executor, and
// maps the result into closed projections. It reaches the corpus only through
// the Retriever and the RecordStore; there is no internal HTTP hop and no call
// into internal/api/search.go.
type Memory struct {
	exec     Retriever
	store    RecordStore
	contract *routing.ContractRegistry
}

// NewMemory requires every collaborator: a nil one is a wiring error, never a
// silently degraded adapter.
func NewMemory(exec Retriever, store RecordStore, contracts *routing.ContractRegistry) (*Memory, error) {
	switch {
	case exec == nil:
		return nil, errors.New("mcpdomain: a routing executor is required")
	case store == nil:
		return nil, errors.New("mcpdomain: a record store is required")
	case contracts == nil:
		return nil, errors.New("mcpdomain: a contract registry is required")
	}
	return &Memory{exec: exec, store: store, contract: contracts}, nil
}

// compileIntent builds the CompiledIntent for a natural-language query. It is
// NOT an LLM compilation: the MCP path has no conversation to compile. The
// query is carried verbatim (P2: no exact tags or dates demanded) and the only
// routing signal is the optional explicit client shape hint, which is why that
// path carries Confidence 1 while a hint-less query stays vague_recall.
func compileIntent(query, shape string) intent.CompiledIntent {
	slots := map[string]any{}
	if shape != "" {
		slots["retrieval_shape"] = shape
	}
	return intent.CompiledIntent{
		Version:           "mcp-direct",
		UserGoal:          query,
		ActionClass:       intent.ActionRetrieve,
		SideEffectClass:   intent.SideEffectRead,
		NormalizedRequest: map[string]any{"query": query},
		Slots:             slots,
		Confidence:        1,
	}
}

// Recall implements capability.MemorySource.
func (m *Memory) Recall(ctx context.Context, q capability.MemoryQuery) (capability.MemoryResult, error) {
	req := routing.RetrievalRequest{Query: q.Query, Sources: q.Sources, Limit: q.Limit}
	res, sel, err := m.exec.Retrieve(ctx, compileIntent(q.Query, q.Shape), req)
	if err != nil {
		return capability.MemoryResult{}, fmt.Errorf("mcpdomain: retrieve: %w", err)
	}
	ids := make([]string, 0, len(res.Sources))
	bySource := make(map[string]routing.RetrievedSource, len(res.Sources))
	for _, s := range res.Sources {
		if s.ArtifactID == "" {
			continue
		}
		if _, dup := bySource[s.ArtifactID]; dup {
			continue
		}
		bySource[s.ArtifactID] = s
		ids = append(ids, s.ArtifactID)
	}
	out := capability.MemoryResult{Provenance: provenance(sel, res, ids, bySource)}
	if len(ids) == 0 {
		return out, nil
	}
	recs, err := m.store.Records(ctx, ids, q.Sources)
	if err != nil {
		return capability.MemoryResult{}, fmt.Errorf("mcpdomain: load projections: %w", err)
	}
	for _, r := range recs {
		out.Artifacts = append(out.Artifacts, projection.FromRetrieved(r, bySource[r.ArtifactID], sel))
	}
	return out, nil
}

// GetArtifact implements capability.MemorySource. It is a keyed read of ONE
// processed projection, recorded as a whole_document / intent_match selection
// (the explicit id is the intent); it never runs a vector search and never
// reads content_raw. Absent and not-permitted are the same empty result.
func (m *Memory) GetArtifact(ctx context.Context, id string, sources routing.SourceFilter) (capability.MemoryResult, error) {
	sel := routing.StrategySelection{
		Strategy: routing.StrategyWholeDocument, IntentClass: string(intent.ActionRetrieve), Confidence: 1,
		DesiredShape: routing.ShapeWholeDocumentSummary, Reason: routing.ReasonIntentMatch,
	}
	src := routing.RetrievedSource{Kind: routing.SourceFullArtifact, ArtifactID: id}
	recs, err := m.store.Records(ctx, []string{id}, sources)
	if err != nil {
		return capability.MemoryResult{}, fmt.Errorf("mcpdomain: load projection: %w", err)
	}
	if len(recs) == 0 {
		return capability.MemoryResult{Provenance: provenance(sel, routing.RetrievalResult{}, nil, nil)}, nil
	}
	c := m.contract.ContractFor(recs[0].Kind)
	sel.ArtifactType, sel.ContractKnown = c.ArtifactType, c.Known
	return capability.MemoryResult{
		Provenance: provenance(sel, routing.RetrievalResult{}, []string{id}, map[string]routing.RetrievedSource{id: src}),
		Artifacts:  []projection.Artifact{projection.FromRetrieved(recs[0], src, sel)},
	}, nil
}

// provenance derives the six call-level provenance fields. source_kind is the
// first cited source's kind; with no source it is the kind the selected
// strategy cites, so the field is never absent.
func provenance(sel routing.StrategySelection, res routing.RetrievalResult, ids []string, by map[string]routing.RetrievedSource) capability.Provenance {
	kind := routing.SourceVagueRecallSet
	switch sel.Strategy {
	case routing.StrategyWholeDocument:
		kind = routing.SourceFullArtifact
	case routing.StrategyStructuredAggregate:
		kind = routing.SourceStructuredAggregate
	}
	if len(ids) > 0 {
		kind = by[ids[0]].Kind
	}
	return capability.Provenance{
		SourceKind:             string(kind),
		RetrievalStrategy:      string(sel.Strategy),
		RetrievalReason:        string(sel.Reason),
		RetrievalFellBack:      sel.FellBack,
		RetrievalContractKnown: sel.ContractKnown,
		TraceToken:             sel.TraceToken(),
	}
}
