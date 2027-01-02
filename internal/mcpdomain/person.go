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
// aggregate over edges joined to artifacts: when the credential is source
// restricted ($3 true) only artifacts in the allowed sources ($4) are counted,
// in SQL, so the unrestricted count never reaches a restricted client
// (design.md section 11.2, F-109-AUD-03). LIMIT 2 is enough to tell a unique
// name from an ambiguous one (design.md section 11.4, F-109-AUD-13); the id path
// is a primary key and cannot match twice.
const personSQL = `
SELECT p.id,
       COALESCE(p.name, p.id),
       COALESCE(p.organization, ''),
       COALESCE(p.interaction_count, 0),
       p.last_interaction,
       (SELECT COUNT(DISTINCT e.src_id)
          FROM edges e
          LEFT JOIN artifacts a ON a.id = e.src_id
         WHERE e.dst_id = p.id AND e.dst_type = 'person' AND e.src_type = 'artifact'
           AND (NOT $3::boolean OR a.source_id = ANY($4::text[])))
  FROM people p
 WHERE ($1 <> '' AND p.id = $1)
    OR ($2 <> '' AND lower(p.name) = lower($2))
 ORDER BY p.id
 LIMIT 2`

// Lookup implements capability.PersonSource. A name that matches more than one
// person returns *capability.AmbiguousPersonError carrying only the three
// candidate fields; it never silently picks the lowest id.
func (s *People) Lookup(ctx context.Context, q capability.PersonQuery) (projection.Person, bool, error) {
	if (q.ID == "") == (strings.TrimSpace(q.Name) == "") {
		return projection.Person{}, false, errors.New("mcpdomain: exactly one of person id or name is required")
	}
	restrict, allowed := sourceArgs(q.Sources)
	rows, err := s.db.Query(ctx, personSQL, q.ID, q.Name, restrict, allowed)
	if err != nil {
		return projection.Person{}, false, fmt.Errorf("mcpdomain: person lookup: %w", err)
	}
	defer rows.Close()
	var people []projection.Person
	for rows.Next() {
		var (
			p    projection.Person
			last *time.Time
			n    int64
		)
		if err := rows.Scan(&p.PersonID, &p.DisplayName, &p.Organization, &p.InteractionCount, &last, &n); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				break
			}
			return projection.Person{}, false, fmt.Errorf("mcpdomain: person scan: %w", err)
		}
		if last != nil {
			p.LastInteraction = last.UTC().Format(time.RFC3339)
		}
		p.ArtifactCount = int(n)
		if restrict {
			// interaction_count and last_interaction are stored cross-source
			// aggregates: withheld, not zeroed (R-109-UX20).
			p.InteractionCount, p.LastInteraction, p.AggregatesWithheld = 0, "", true
		}
		people = append(people, p)
	}
	if err := rows.Err(); err != nil {
		return projection.Person{}, false, fmt.Errorf("mcpdomain: person lookup: %w", err)
	}
	switch len(people) {
	case 0:
		return projection.Person{}, false, nil
	case 1:
		return people[0], true, nil
	}
	amb := &capability.AmbiguousPersonError{}
	for _, p := range people {
		amb.Candidates = append(amb.Candidates, projection.PersonCandidate{PersonID: p.PersonID, DisplayName: p.DisplayName, Organization: p.Organization})
	}
	return projection.Person{}, false, amb
}
