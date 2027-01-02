package mcpdomain

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// Graph is the production capability.GraphSource: the knowledge-graph domain
// service for the `graph-read` toolset (spec 109 SCOPE-05). It is a new VIEW
// over the existing edges, topics, artifacts and people tables (Product
// Principle 5): no new search backend and no parallel index. Read-only by
// construction: SELECT only, and only columns the closed projection.Graph*
// types can carry are selected (no title, summary, entities, content_raw,
// embedding or person contact data).
type Graph struct{ db Querier }

// NewGraph requires a database handle.
func NewGraph(db Querier) (*Graph, error) {
	if db == nil {
		return nil, errors.New("mcpdomain: a database handle is required")
	}
	return &Graph{db: db}, nil
}

// nodeSQL resolves the queried node and its lifecycle state. The source
// predicate ($3/$4) sits in the WHERE of the artifact arm, so an artifact the
// credential may not read is indistinguishable from one that does not exist.
const nodeSQL = `
SELECT 'topic', t.id, t.name, COALESCE(t.state, '') FROM topics t
 WHERE $1::text = 'topic' AND t.id = $2
UNION ALL
SELECT 'artifact', a.id, '', COALESCE(a.processing_status, '') FROM artifacts a
 WHERE $1::text = 'artifact' AND a.id = $2
   AND (NOT $3::boolean OR a.source_id = ANY($4::text[]))
UNION ALL
SELECT 'person', p.id, '', '' FROM people p
 WHERE $1::text = 'person' AND p.id = $2`

// neighborsSQL traverses both directions. An artifact neighbour is kept only
// when it exists and passes the source predicate ($4/$5), in SQL, before
// ORDER BY and LIMIT. The order is total, so repeated calls are identical.
const neighborsSQL = `
WITH hits AS (
  SELECT 'out' AS direction, e.edge_type, round(COALESCE(e.weight, 1.0)::numeric, 4)::float8 AS weight,
         e.dst_type AS n_type, e.dst_id AS n_id, e.id AS eid
    FROM edges e WHERE e.src_type = $1 AND e.src_id = $2
  UNION ALL
  SELECT 'in', e.edge_type, round(COALESCE(e.weight, 1.0)::numeric, 4)::float8,
         e.src_type, e.src_id, e.id
    FROM edges e WHERE e.dst_type = $1 AND e.dst_id = $2
)
SELECT h.direction, h.edge_type, h.weight, h.n_type, h.n_id,
       COALESCE(t.name, ''),
       CASE h.n_type WHEN 'topic' THEN COALESCE(t.state, '')
                     WHEN 'artifact' THEN COALESCE(a.processing_status, '')
                     ELSE '' END
  FROM hits h
  LEFT JOIN topics t ON h.n_type = 'topic' AND t.id = h.n_id
  LEFT JOIN artifacts a ON h.n_type = 'artifact' AND a.id = h.n_id
 WHERE h.n_type <> 'artifact'
    OR (a.id IS NOT NULL AND (NOT $4::boolean OR a.source_id = ANY($5::text[])))
 ORDER BY h.edge_type, h.direction, h.n_type, h.n_id, h.eid
 LIMIT $3`

const topicSQL = `
SELECT t.id, t.name, COALESCE(t.state, ''), COALESCE(t.capture_count_30d, 0)
  FROM topics t
 WHERE ($1 <> '' AND t.id = $1) OR ($2 <> '' AND lower(t.name) = lower($2))
 ORDER BY t.id
 LIMIT 1`

const topicArtifactsSQL = `
SELECT a.id, a.artifact_type, COALESCE(a.processing_status, '')
  FROM artifacts a
 WHERE a.id IN (SELECT e.src_id FROM edges e
                 WHERE e.src_type = 'artifact' AND e.dst_type = 'topic' AND e.dst_id = $1)
   AND (NOT $2::boolean OR a.source_id = ANY($3::text[]))
 ORDER BY a.created_at DESC, a.id
 LIMIT $4`

func sourceArgs(s routing.SourceFilter) (bool, []string) {
	allowed := s.Allowed
	if allowed == nil {
		allowed = []string{}
	}
	return s.Restrict, allowed
}

// Neighbors implements capability.GraphSource.
func (g *Graph) Neighbors(ctx context.Context, q capability.NeighborQuery) (projection.GraphNeighbors, bool, error) {
	if q.Limit <= 0 {
		return projection.GraphNeighbors{}, false, errors.New("mcpdomain: a positive neighbour limit is required")
	}
	if strings.TrimSpace(q.NodeID) == "" {
		return projection.GraphNeighbors{}, false, errors.New("mcpdomain: a node id is required")
	}
	restrict, allowed := sourceArgs(q.Sources)

	nrows, err := g.db.Query(ctx, nodeSQL, q.NodeType, q.NodeID, restrict, allowed)
	if err != nil {
		return projection.GraphNeighbors{}, false, fmt.Errorf("mcpdomain: graph node lookup: %w", err)
	}
	var node projection.GraphNode
	found := false
	if nrows.Next() {
		if err := nrows.Scan(&node.NodeType, &node.NodeID, &node.Label, &node.LifecycleState); err != nil {
			nrows.Close()
			return projection.GraphNeighbors{}, false, fmt.Errorf("mcpdomain: graph node scan: %w", err)
		}
		found = true
	}
	nrows.Close()
	if err := nrows.Err(); err != nil {
		return projection.GraphNeighbors{}, false, fmt.Errorf("mcpdomain: graph node lookup: %w", err)
	}
	if !found {
		return projection.GraphNeighbors{}, false, nil
	}

	rows, err := g.db.Query(ctx, neighborsSQL, q.NodeType, q.NodeID, q.Limit+1, restrict, allowed)
	if err != nil {
		return projection.GraphNeighbors{}, false, fmt.Errorf("mcpdomain: graph neighbours: %w", err)
	}
	defer rows.Close()
	out := projection.GraphNeighbors{Node: node, Neighbors: []projection.GraphNeighbor{}}
	for rows.Next() {
		var n projection.GraphNeighbor
		if err := rows.Scan(&n.Direction, &n.EdgeType, &n.Weight, &n.Node.NodeType, &n.Node.NodeID, &n.Node.Label, &n.Node.LifecycleState); err != nil {
			return projection.GraphNeighbors{}, false, fmt.Errorf("mcpdomain: graph neighbour scan: %w", err)
		}
		if len(out.Neighbors) == q.Limit {
			out.Truncated = true
			break
		}
		out.Neighbors = append(out.Neighbors, n)
	}
	if err := rows.Err(); err != nil {
		return projection.GraphNeighbors{}, false, fmt.Errorf("mcpdomain: graph neighbours: %w", err)
	}
	return out, true, nil
}

// Topic implements capability.GraphSource.
func (g *Graph) Topic(ctx context.Context, q capability.TopicQuery) (projection.GraphTopic, bool, error) {
	if (q.ID == "") == (strings.TrimSpace(q.Name) == "") {
		return projection.GraphTopic{}, false, errors.New("mcpdomain: exactly one of topic id or name is required")
	}
	if q.Limit <= 0 {
		return projection.GraphTopic{}, false, errors.New("mcpdomain: a positive artifact limit is required")
	}
	trows, err := g.db.Query(ctx, topicSQL, q.ID, q.Name)
	if err != nil {
		return projection.GraphTopic{}, false, fmt.Errorf("mcpdomain: graph topic lookup: %w", err)
	}
	var t projection.GraphTopic
	found := false
	if trows.Next() {
		var n int32
		if err := trows.Scan(&t.TopicID, &t.Name, &t.LifecycleState, &n); err != nil {
			trows.Close()
			return projection.GraphTopic{}, false, fmt.Errorf("mcpdomain: graph topic scan: %w", err)
		}
		t.CaptureCount30d = int(n)
		if q.Sources.Restrict {
			// capture_count_30d is a stored cross-source counter: withheld (null
			// on the wire), never a stale or zero value (design.md section 11.2).
			t.CaptureCount30d, t.AggregatesWithheld = 0, true
		}
		found = true
	}
	trows.Close()
	if err := trows.Err(); err != nil {
		return projection.GraphTopic{}, false, fmt.Errorf("mcpdomain: graph topic lookup: %w", err)
	}
	if !found {
		return projection.GraphTopic{}, false, nil
	}

	restrict, allowed := sourceArgs(q.Sources)
	rows, err := g.db.Query(ctx, topicArtifactsSQL, t.TopicID, restrict, allowed, q.Limit+1)
	if err != nil {
		return projection.GraphTopic{}, false, fmt.Errorf("mcpdomain: graph topic artifacts: %w", err)
	}
	defer rows.Close()
	t.Artifacts = []projection.GraphArtifactRef{}
	for rows.Next() {
		var a projection.GraphArtifactRef
		if err := rows.Scan(&a.ArtifactID, &a.Kind, &a.LifecycleState); err != nil {
			return projection.GraphTopic{}, false, fmt.Errorf("mcpdomain: graph topic artifact scan: %w", err)
		}
		if len(t.Artifacts) == q.Limit {
			t.Truncated = true
			break
		}
		t.Artifacts = append(t.Artifacts, a)
	}
	if err := rows.Err(); err != nil {
		return projection.GraphTopic{}, false, fmt.Errorf("mcpdomain: graph topic artifacts: %w", err)
	}
	return t, true, nil
}

// NewGraphSource wires the `graph-read` domain service over the existing
// tables. It opens no second store.
func NewGraphSource(db Querier) (capability.GraphSource, error) {
	return NewGraph(db)
}
