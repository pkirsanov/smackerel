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

// ToolPersonContext is the single `person-context` tool (spec 109 D5 Tool
// Inventory, Scope 04). Its spec §8.2 name is person.get_context; the exported
// wire name is this literal, never derived.
const ToolPersonContext ToolID = "smackerel_person_context"

// PersonQuery selects one person: exactly one of ID or Name is set. Name is an
// exact, case-insensitive match against the person-entity name. The people
// table is unique on name case-SENSITIVELY only, so two people can match one
// name; the source then returns AmbiguousPersonError.
type PersonQuery struct {
	ID   string
	Name string
	// Sources is the credential's allowed-source predicate. When it restricts,
	// the domain service recomputes artifact_count over the allowed sources in
	// SQL and withholds the cross-source aggregates (design.md section 11.2).
	Sources routing.SourceFilter
}

// AmbiguousPersonError is returned by a PersonSource when a name lookup matches
// more than one person. It is a tool RESULT, not a failure: the handler renders
// status "ambiguous" with the candidates, never silently picking one
// (design.md section 11.4, F-109-AUD-13).
type AmbiguousPersonError struct {
	Candidates []projection.PersonCandidate
}

func (e *AmbiguousPersonError) Error() string {
	return "mcp capability: the person name matches more than one person"
}

// PersonSource is the person/entity domain-service seam behind the
// `person-context` toolset. The production adapter lives in internal/mcpdomain
// and reads the people and edges tables directly; this package never imports a
// database driver and never makes an HTTP hop. ok is false when no such person
// exists (an honest empty state, not an error).
type PersonSource interface {
	Lookup(ctx context.Context, q PersonQuery) (p projection.Person, ok bool, err error)
}

// PersonDeps are the collaborators of the `person-context` toolset. There is
// no default for any of them. A nil People is legal and honest: the tool
// registers Readiness.Available=false instead of a handler that fabricates.
type PersonDeps struct {
	People PersonSource
	// CandidateLimit caps the candidates of an ambiguous name lookup
	// (mcp.graph_limit).
	CandidateLimit int
	ToolTimeout    time.Duration
}

// PersonManifest builds the `person-context` descriptors. The toolset is
// opt-in and deliberately declares NO data scope (RequiredData is empty), so a
// regression in the corpus term cannot hide behind the toolset term.
func PersonManifest(d PersonDeps) ([]Descriptor, error) {
	if d.ToolTimeout <= 0 {
		return nil, errors.New("capability: ToolTimeout must be > 0 (mcp.tool_timeout_seconds)")
	}
	if d.CandidateLimit <= 0 {
		return nil, errors.New("capability: CandidateLimit must be > 0 (mcp.graph_limit)")
	}
	personProps := map[string]any{
		"person_id":    map[string]any{"type": "string"},
		"display_name": map[string]any{"type": "string"},
		"organization": map[string]any{"type": "string"},
		// Nullable: withheld (null) for a source-restricted credential.
		"interaction_count":   map[string]any{"type": []any{"integer", "null"}},
		"last_interaction":    map[string]any{"type": []any{"string", "null"}},
		"artifact_count":      map[string]any{"type": "integer"},
		"aggregates_withheld": map[string]any{"type": "boolean"},
	}
	ds := []Descriptor{{
		ID:          ToolPersonContext,
		Description: "Person context brief from the person-entity service: display name, organization, interaction count, last interaction and linked-artifact count. Look a person up by person_id or by exact name. Never contact details, notes or raw content.",
		Toolset:     ToolsetPersonContext,
		Input: Schema{"type": "object", "additionalProperties": false, "minProperties": 1, "maxProperties": 1, "properties": map[string]any{
			"person_id": map[string]any{"type": "string", "minLength": 1},
			"name":      map[string]any{"type": "string", "minLength": 1},
		}},
		Output: Schema{"type": "object", "additionalProperties": false, "properties": map[string]any{
			"found":  map[string]any{"type": "boolean"},
			"status": map[string]any{"type": "string", "enum": []any{"found", "not-found", "ambiguous"}},
			"person": map[string]any{"type": "object", "additionalProperties": false, "properties": personProps},
			"candidates": map[string]any{"type": "array", "items": map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{
				"person_id":    map[string]any{"type": "string"},
				"display_name": map[string]any{"type": "string"},
				"organization": map[string]any{"type": "string"},
			}}},
		}},
		RequiredScopes: []Scope{"mcp:person-context"},
		RequiredData:   nil,
		Egress:         EgressLocal,
		Annotations:    Annotations{ReadOnly: true, Destructive: false, Idempotent: false, OpenWorld: false},
		Provenance:     ProvenanceNone,
		Readiness: func(context.Context) Readiness {
			if d.People != nil {
				return Readiness{Available: true}
			}
			return Readiness{Reason: "person/entity service is not wired"}
		},
		Timeout: d.ToolTimeout,
		Handler: personContextHandler(d.People, d.CandidateLimit),
	}}
	if err := Validate(ds); err != nil {
		return nil, err
	}
	return ds, nil
}

// personOut is the wire result. Status is "found", "not-found" or "ambiguous";
// Candidates is empty unless the name matched several people.
type personOut struct {
	Found      bool                         `json:"found"`
	Status     string                       `json:"status"`
	Person     projection.Person            `json:"person"`
	Candidates []projection.PersonCandidate `json:"candidates"`
}

// ambiguousOut is the wire result of an ambiguous name. It has NO person key:
// the client is told which people matched (three fields each) and nothing else.
type ambiguousOut struct {
	Found      bool                         `json:"found"`
	Status     string                       `json:"status"`
	Candidates []projection.PersonCandidate `json:"candidates"`
}

func personContextHandler(src PersonSource, candidateLimit int) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		var in struct {
			PersonID string `json:"person_id"`
			Name     string `json:"name"`
		}
		if err := decodeStrict(inv.Arguments, &in); err != nil {
			return Result{}, err
		}
		id, name := strings.TrimSpace(in.PersonID), strings.TrimSpace(in.Name)
		if (id == "") == (name == "") { // neither, or both
			return Result{}, &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
		}
		if src == nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError}
		}
		p, ok, err := src.Lookup(ctx, PersonQuery{ID: id, Name: name, Sources: inv.Sources})
		var amb *AmbiguousPersonError
		if errors.As(err, &amb) {
			cands := amb.Candidates
			if len(cands) > candidateLimit {
				cands = cands[:candidateLimit]
			}
			return Result{Content: ambiguousOut{Status: "ambiguous", Candidates: append([]projection.PersonCandidate{}, cands...)}}, nil
		}
		if err != nil {
			// A genuine error is a tool error, never "person not found".
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError, Cause: err}
		}
		if !ok {
			return Result{Content: personOut{Status: "not-found", Candidates: []projection.PersonCandidate{}}}, nil
		}
		res := Result{Content: personOut{Found: true, Status: "found", Person: p, Candidates: []projection.PersonCandidate{}}}
		if oid, err := projection.NewOpaqueID(p.PersonID); err == nil {
			if uri, err := projection.ResourceURI(projection.ResourcePerson, oid); err == nil {
				res.Links = []ResourceLink{{URI: uri, Name: "person"}}
			}
		}
		return res, nil
	}
}
