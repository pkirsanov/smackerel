package mcpdomain

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/projection"
)

// People is the production capability.PersonSource: the person/entity domain
// service for the `person-context` toolset (spec 109 SCOPE-04). It reads the
// people table and the artifact-to-person edge count directly, with no internal
// HTTP hop and no call through internal/api. Read-only by construction: SELECT
// only, and only the columns projection.Person can carry are selected (no
// email, phone, notes, follow_ups, interests, aliases or free-text context).
type People struct{ db Querier }

// NewPeople requires a database handle.
func NewPeople(db Querier) (*People, error) {
	if db == nil {
		return nil, errors.New("mcpdomain: a database handle is required")
	}
	return &People{db: db}, nil
}

// personSQL matches by id ($1) or by exact case-insensitive name ($2); exactly
// one of the two is non-empty (the handler enforces it). artifact_count is an
// aggregate over edges, so no artifact identity leaves the query.
const personSQL = `
SELECT p.id,
       COALESCE(p.name, p.id),
       COALESCE(p.organization, ''),
       COALESCE(p.interaction_count, 0),
       p.last_interaction,
       (SELECT COUNT(DISTINCT e.src_id)
          FROM edges e
         WHERE e.dst_id = p.id AND e.dst_type = 'person' AND e.src_type = 'artifact')
  FROM people p
 WHERE ($1 <> '' AND p.id = $1)
    OR ($2 <> '' AND lower(p.name) = lower($2))
 ORDER BY p.id
 LIMIT 1`

// Lookup implements capability.PersonSource.
func (s *People) Lookup(ctx context.Context, q capability.PersonQuery) (projection.Person, bool, error) {
	if (q.ID == "") == (strings.TrimSpace(q.Name) == "") {
		return projection.Person{}, false, errors.New("mcpdomain: exactly one of person id or name is required")
	}
	rows, err := s.db.Query(ctx, personSQL, q.ID, q.Name)
	if err != nil {
		return projection.Person{}, false, fmt.Errorf("mcpdomain: person lookup: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return projection.Person{}, false, fmt.Errorf("mcpdomain: person lookup: %w", err)
		}
		return projection.Person{}, false, nil
	}
	var (
		p    projection.Person
		last *time.Time
		n    int64
	)
	if err := rows.Scan(&p.PersonID, &p.DisplayName, &p.Organization, &p.InteractionCount, &last, &n); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return projection.Person{}, false, nil
		}
		return projection.Person{}, false, fmt.Errorf("mcpdomain: person scan: %w", err)
	}
	if last != nil {
		p.LastInteraction = last.UTC().Format(time.RFC3339)
	}
	p.ArtifactCount = int(n)
	return p, true, nil
}
