// Package mcpdomain holds the production adapters from the spec 109 MCP `context`
// toolset ports (capability.BriefSource, capability.TopicSource) onto the real
// synthesis and topic-lifecycle services. It lives outside internal/mcp so the
// MCP package tree keeps exactly the six sub-packages of design §2, and so the
// integration lane can exercise the same adapters cmd/core wires.
package mcpdomain

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/digest"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
	"github.com/smackerel/smackerel/internal/retrieval/routing/strategies/vaguerecall"
	"github.com/smackerel/smackerel/internal/topics"
)

// Sources are the production domain services behind the `context`
// toolset. A nil member registers its tool as not-ready rather than serving a
// fabricated answer.
type Sources struct {
	Briefs capability.BriefSource
	Topics capability.TopicSource
	// Memory backs the `memory-read` toolset (spec 109 SCOPE-03): the spec-095
	// routing.Executor over the corpus store. Nil registers its tools
	// not-ready.
	Memory capability.MemorySource
	// People backs the `person-context` toolset (spec 109 SCOPE-04): the
	// person/entity service over the people table. Nil registers its tool
	// not-ready.
	People capability.PersonSource
	// Graph backs the `graph-read` toolset (spec 109 SCOPE-05): the
	// knowledge-graph view over edges, topics and artifacts. Nil registers its
	// tools not-ready.
	Graph capability.GraphSource
}

// digestBriefSource adapts the synthesis service (internal/digest) to the
// capability.BriefSource port.
type digestBriefSource struct{ gen *digest.Generator }

func (s digestBriefSource) LatestBrief(ctx context.Context) (capability.Brief, bool, error) {
	d, err := s.gen.GetLatest(ctx, "")
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return capability.Brief{}, false, nil
		}
		return capability.Brief{}, false, err
	}
	return capability.Brief{
		Date: d.DigestDate.Format("2006-01-02"), Text: d.DigestText, WordCount: d.WordCount,
		IsQuiet: d.IsQuiet, GeneratedAt: d.CreatedAt,
	}, true, nil
}

// lifecycleTopicSource adapts the topic lifecycle service to the
// capability.TopicSource port.
type lifecycleTopicSource struct{ lc *topics.Lifecycle }

func (s lifecycleTopicSource) ActiveTopics(ctx context.Context, limit int) ([]capability.Topic, error) {
	rows, err := s.lc.ListActive(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]capability.Topic, 0, len(rows))
	for _, r := range rows {
		out = append(out, capability.Topic{
			Name: r.Name, LifecycleState: string(r.State),
			CaptureCount30d: r.CaptureCount30d, Momentum: r.Momentum,
		})
	}
	return out, nil
}

// NewSources wires the sources from the booted services. Nil
// services yield nil sources (honest not-ready), never a stand-in.
func NewSources(gen *digest.Generator, lc *topics.Lifecycle) Sources {
	var s Sources
	if gen != nil && gen.Pool != nil {
		s.Briefs = digestBriefSource{gen}
	}
	if lc != nil && lc.Pool != nil {
		s.Topics = lifecycleTopicSource{lc}
	}
	return s
}

// NewMemorySource wires the `memory-read` domain service: the spec-095
// routing.Executor (real router and contract registry from the SST routing
// config, a vague_recall strategy over the Corpus store) behind the Memory
// adapter. Only the vague_recall overlay is registered: whole_document would
// fetch the full preserved body and structured_aggregate reads tables this
// toolset does not export, so a query routed to either degrades HONESTLY to
// vague_recall with retrieval_fell_back=true (design §6).
func NewMemorySource(db Querier, cfg config.RetrievalRoutingConfig) (capability.MemorySource, error) {
	corpus, err := NewCorpus(db)
	if err != nil {
		return nil, err
	}
	reg, err := routing.NewContractRegistry(cfg)
	if err != nil {
		return nil, fmt.Errorf("mcpdomain: contract registry: %w", err)
	}
	exec, err := routing.NewExecutor(routing.NewRouter(cfg, reg), vaguerecall.New(corpus))
	if err != nil {
		return nil, fmt.Errorf("mcpdomain: routing executor: %w", err)
	}
	return NewMemory(exec, corpus, reg)
}

// NewPersonSource wires the `person-context` domain service over the existing
// people and edges tables. It opens no second store.
func NewPersonSource(db Querier) (capability.PersonSource, error) {
	return NewPeople(db)
}
