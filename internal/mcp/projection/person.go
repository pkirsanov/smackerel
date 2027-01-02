package projection

import "encoding/json"

// Person is the processed person-entity projection served by the
// `person-context` toolset (spec 109 D5 `smackerel_person_context`, Scope 04).
// It lives beside Artifact and obeys the same closure rule (design §7): it
// cannot express raw content, contact details, free-text notes, an embedding
// or external_ref, because there is nowhere in the struct to put them. A
// parallel open person payload (a map, any or json.RawMessage) would reopen the
// D2 hole this type exists to shut.
//
// Deliberately absent from the people row: email, phone, notes, follow_ups,
// interests, aliases and the free-text context. They are PII or
// unstructured text, and R-109-RES3 forbids PII on the MCP surface.
type Person struct {
	PersonID         string `json:"person_id"`
	DisplayName      string `json:"display_name"`
	Organization     string `json:"organization"`
	InteractionCount int    `json:"interaction_count"`
	// LastInteraction is RFC 3339 UTC, or "" when the person has none. A string
	// (not a pointer) keeps the type closed under the TP-01-04 kind guard.
	LastInteraction string `json:"last_interaction"`
	// ArtifactCount is the number of artifacts linked to the person by an
	// edge. It is an aggregate: no artifact title, id or content crosses here,
	// so the toolset needs no corpus data scope.
	ArtifactCount int `json:"artifact_count"`
	// AggregatesWithheld is true when the credential is source-restricted:
	// interaction_count and last_interaction are cross-source stored aggregates
	// that cannot be filtered to the allow-list, so they are serialised as JSON
	// null (not 0, not a stale value) and this flag says so (design.md section
	// 11.2, F-109-AUD-03, R-109-UX20). artifact_count is then recomputed in SQL
	// over the allowed sources only.
	AggregatesWithheld bool `json:"aggregates_withheld"`
}

// MarshalJSON serialises the closed Person. The pointer-typed wire struct below
// is private to this method and exists only to express JSON null; the exported
// type keeps no pointer, map or interface, so the closed-kind guard holds.
func (p Person) MarshalJSON() ([]byte, error) {
	type wire struct {
		PersonID           string  `json:"person_id"`
		DisplayName        string  `json:"display_name"`
		Organization       string  `json:"organization"`
		InteractionCount   *int    `json:"interaction_count"`
		LastInteraction    *string `json:"last_interaction"`
		ArtifactCount      int     `json:"artifact_count"`
		AggregatesWithheld bool    `json:"aggregates_withheld"`
	}
	w := wire{PersonID: p.PersonID, DisplayName: p.DisplayName, Organization: p.Organization,
		ArtifactCount: p.ArtifactCount, AggregatesWithheld: p.AggregatesWithheld}
	if !p.AggregatesWithheld {
		w.InteractionCount, w.LastInteraction = &p.InteractionCount, &p.LastInteraction
	}
	return json.Marshal(w)
}

// PersonCandidate is one of the matches of an ambiguous name lookup. It carries
// exactly three fields and no other person data: the client retries by
// person_id (design.md section 11.4, F-109-AUD-13).
type PersonCandidate struct {
	PersonID     string `json:"person_id"`
	DisplayName  string `json:"display_name"`
	Organization string `json:"organization"`
}

// PersonCandidateClosedFieldSet is the PersonCandidate field list in wire form.
var PersonCandidateClosedFieldSet = []string{"person_id", "display_name", "organization"}

// PersonClosedFieldSet is the Person field list in wire-name form; the
// projection test asserts set equality with the struct in both directions.
var PersonClosedFieldSet = []string{
	"person_id", "display_name", "organization",
	"interaction_count", "last_interaction", "artifact_count", "aggregates_withheld",
}
