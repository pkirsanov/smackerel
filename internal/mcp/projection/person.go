package projection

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
}

// PersonClosedFieldSet is the Person field list in wire-name form; the
// projection test asserts set equality with the struct in both directions.
var PersonClosedFieldSet = []string{
	"person_id", "display_name", "organization",
	"interaction_count", "last_interaction", "artifact_count",
}
