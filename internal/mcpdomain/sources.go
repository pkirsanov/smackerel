// Package mcpdomain holds the production adapters from the spec 109 MCP `context`
// toolset ports (capability.BriefSource, capability.TopicSource) onto the real
// synthesis and topic-lifecycle services. It lives outside internal/mcp so the
// MCP package tree keeps exactly the six sub-packages of design §2, and so the
// integration lane can exercise the same adapters cmd/core wires.
package mcpdomain

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/smackerel/smackerel/internal/digest"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/topics"
)

// Sources are the production domain services behind the `context`
// toolset. A nil member registers its tool as not-ready rather than serving a
// fabricated answer.
type Sources struct {
	Briefs capability.BriefSource
	Topics capability.TopicSource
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
