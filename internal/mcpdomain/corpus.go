package mcpdomain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
	"github.com/smackerel/smackerel/internal/stringutil"
)

// Querier is the database capability the corpus store needs. *pgxpool.Pool
// satisfies it. The store is read-only by construction: it issues SELECT only.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Corpus is the domain service behind the `memory-read` toolset. It serves the
// spec-095 vague_recall path for MCP (routing.RequestScopedVagueRecall) and the
// projection rows (RecordStore) over the EXISTING artifacts table; it opens no
// second store. The allowed-source predicate is a clause of the WHERE that
// precedes ranking and LIMIT (F-109-006): there is no post-filter path.
//
// Recall here is the store's existing trigram / full-text read path. It does
// not run the embedding + rerank pipeline of internal/api: that pipeline needs
// the ML sidecar and carries no source predicate, so routing it through MCP
// would make source-level egress unimplementable.
type Corpus struct{ db Querier }

// NewCorpus requires a database handle.
func NewCorpus(db Querier) (*Corpus, error) {
	if db == nil {
		return nil, fmt.Errorf("mcpdomain: a database handle is required")
	}
	return &Corpus{db: db}, nil
}

// recallIDsSQL: the source predicate ($4/$5) sits in the WHERE, before ORDER BY
// and LIMIT. The match predicate and the ordering key reference ONLY columns
// the closed projection discloses in full (title, summary): a predicate or an
// ordering on any other column (the raw body, the embedding, source_ref,
// participants) would be a boolean oracle over data that never leaves
// (design.md section 11.1, F-109-AUD-02). The raw body is excluded from both.
// The tsvector expression below is textually identical to the one in migration
// 070's expression index (idx_artifacts_recall_tsv), or the planner would not
// use the index.
const recallIDsSQL = `
SELECT id FROM artifacts
WHERE (
        title % $1
     OR title ILIKE '%' || $2 || '%' ESCAPE '\'
     OR summary ILIKE '%' || $2 || '%' ESCAPE '\'
     OR to_tsvector('simple', title || ' ' || COALESCE(summary, '')) @@ websearch_to_tsquery('simple', $1)
      )
  AND (NOT $4::boolean OR source_id = ANY($5::text[]))
ORDER BY CASE
    WHEN title ILIKE '%' || $2 || '%' ESCAPE '\' THEN 3
    WHEN summary ILIKE '%' || $2 || '%' ESCAPE '\' THEN 2
    WHEN to_tsvector('simple', title || ' ' || COALESCE(summary, '')) @@ websearch_to_tsquery('simple', $1) THEN 1
    ELSE 0
  END DESC, similarity(title, $1) DESC, created_at DESC, id ASC
LIMIT $3`

// RecallStatement returns the recall SQL so an integration test can run EXPLAIN
// on exactly the statement production executes (design.md section 11.3,
// TP-03-15). It is read-only text; nothing can execute through it.
func RecallStatement() string { return recallIDsSQL }

// VagueRecall satisfies routing.VagueRecallExecutor for unrestricted callers
// that carry no limit; the MCP path always uses VagueRecallFor.
func (c *Corpus) VagueRecall(ctx context.Context, query string) (routing.RetrievalResult, error) {
	return routing.RetrievalResult{}, fmt.Errorf("mcpdomain: the corpus executor requires a request (limit and source predicate); use VagueRecallFor")
}

// VagueRecallFor implements routing.RequestScopedVagueRecall.
func (c *Corpus) VagueRecallFor(ctx context.Context, req routing.RetrievalRequest) (routing.RetrievalResult, error) {
	if req.Limit <= 0 {
		return routing.RetrievalResult{}, fmt.Errorf("mcpdomain: recall requires a positive limit")
	}
	allowed := req.Sources.Allowed
	if allowed == nil {
		allowed = []string{}
	}
	rows, err := c.db.Query(ctx, recallIDsSQL, req.Query, stringutil.EscapeLikePattern(req.Query), req.Limit, req.Sources.Restrict, allowed)
	if err != nil {
		return routing.RetrievalResult{}, fmt.Errorf("corpus recall: %w", err)
	}
	defer rows.Close()
	res := routing.RetrievalResult{Strategy: routing.StrategyVagueRecall}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return routing.RetrievalResult{}, fmt.Errorf("corpus recall scan: %w", err)
		}
		res.Sources = append(res.Sources, routing.RetrievedSource{Kind: routing.SourceVagueRecallSet, ArtifactID: id, Detail: "text recall"})
	}
	if err := rows.Err(); err != nil {
		return routing.RetrievalResult{}, fmt.Errorf("corpus recall rows: %w", err)
	}
	return res, nil
}

// recordsSQL selects PROCESSED columns only: there is no content_raw, embedding
// or attachment in the select list, so none can reach a Record.
const recordsSQL = `
SELECT a.id, a.artifact_type, a.title, COALESCE(a.summary, ''),
       COALESCE(a.entities::text, '{}'),
       COALESCE((SELECT jsonb_agg(jsonb_build_object('id', t.id, 'name', t.name) ORDER BY t.name)
                   FROM topics t WHERE jsonb_typeof(a.topics) = 'array' AND jsonb_exists(a.topics, t.name)), '[]'::jsonb)::text,
       COALESCE(a.processing_status, ''), a.created_at
FROM artifacts a
WHERE a.id = ANY($1::text[])
  AND (NOT $2::boolean OR a.source_id = ANY($3::text[]))`

// Records implements RecordStore. The source predicate is applied in SQL; ids
// order is preserved.
func (c *Corpus) Records(ctx context.Context, ids []string, sources routing.SourceFilter) ([]projection.Record, error) {
	allowed := sources.Allowed
	if allowed == nil {
		allowed = []string{}
	}
	rows, err := c.db.Query(ctx, recordsSQL, ids, sources.Restrict, allowed)
	if err != nil {
		return nil, fmt.Errorf("corpus records: %w", err)
	}
	defer rows.Close()
	got := map[string]projection.Record{}
	for rows.Next() {
		var r projection.Record
		var entitiesJSON, topicsJSON string
		var created time.Time
		if err := rows.Scan(&r.ArtifactID, &r.Kind, &r.Title, &r.Summary, &entitiesJSON, &topicsJSON, &r.LifecycleState, &created); err != nil {
			return nil, fmt.Errorf("corpus records scan: %w", err)
		}
		r.Entities = parseEntities(r.ArtifactID, entitiesJSON)
		r.Topics = parseTopics(r.ArtifactID, topicsJSON)
		// artifacts has no distinct observed-at column: observed_at is the
		// capture time until one exists (recorded as an open planning item).
		r.CreatedAt, r.ObservedAt = created.UTC(), created.UTC()
		r.DeepLink = "/artifact/" + r.ArtifactID
		got[r.ArtifactID] = r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("corpus records rows: %w", err)
	}
	out := make([]projection.Record, 0, len(got))
	for _, id := range ids {
		if r, ok := got[id]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// parseTopics decodes the topic list. Unparseable JSON yields no topics and one
// log record (artifact id and failure class, never the stored value): the
// artifact is still served, but a corrupt extraction row is not silent (G048,
// F-109-AUD-12).
func parseTopics(artifactID, raw string) []projection.Topic {
	var ts []struct{ ID, Name string }
	if err := json.Unmarshal([]byte(raw), &ts); err != nil {
		slog.Warn("mcp corpus: artifact topics could not be decoded; served without topics",
			"artifact_id", artifactID, "field", "topics", "failure", decodeFailure(err))
		return nil
	}
	var out []projection.Topic
	for _, t := range ts {
		out = append(out, projection.Topic{ID: t.ID, Name: t.Name})
	}
	return out
}

// parseEntities flattens the stored {kind: [names]} object into a
// deterministic (kind, name) ordered list. Unparseable JSON yields no
// entities and one log record (artifact id and failure, never the stored
// value): an extraction-output detail does not fail the call, but it is not
// silent either (G048, F-109-AUD-12).
func parseEntities(artifactID, raw string) []projection.Entity {
	var m map[string][]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		slog.Warn("mcp corpus: artifact entities could not be decoded; served without entities",
			"artifact_id", artifactID, "field", "entities", "failure", decodeFailure(err))
		return nil
	}
	kinds := make([]string, 0, len(m))
	for k := range m {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	var out []projection.Entity
	for _, k := range kinds {
		names := append([]string(nil), m[k]...)
		sort.Strings(names)
		for _, n := range names {
			out = append(out, projection.Entity{Name: n, Kind: k})
		}
	}
	return out
}

// decodeFailure classifies a JSON decode error without echoing any part of the
// stored value: encoding/json syntax errors quote the offending character, so
// the error text itself is not logged.
func decodeFailure(err error) string {
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syn):
		return "invalid-json-syntax"
	case errors.As(err, &typ):
		return "unexpected-json-type"
	default:
		return "undecodable"
	}
}
