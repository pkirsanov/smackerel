// Package projection is the spec 109 §9 Projection Contract as a TYPE
// (design §7, mechanism 1). Artifact is closed: it cannot express
// content_raw, an embedding, an attachment, or external_ref, because there is
// nowhere in the struct to put them. Emitting raw content therefore requires
// adding a field to this type — a visible, test-breaking change (TP-01-04) —
// rather than an accident in a handler.
package projection

import (
	"encoding/json"
	"time"

	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// Entity is one extracted entity. Closed: two strings.
type Entity struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// Topic is one linked topic. Closed: two strings.
type Topic struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Artifact is exactly the §9 returned-field set. No map[string]any, no
// json.RawMessage, no any, no Extra, no json:",inline", no embedded domain
// struct, no external_ref (BUG-019-003: a reconstructed one is fabrication),
// no content_raw (D2, absolute).
type Artifact struct {
	ArtifactID             string    `json:"artifact_id"`
	Kind                   string    `json:"kind"`
	Title                  string    `json:"title"`
	Summary                string    `json:"summary"`
	Entities               []Entity  `json:"entities"`
	Topics                 []Topic   `json:"topics"`
	LifecycleState         string    `json:"lifecycle_state"`
	CreatedAt              time.Time `json:"created_at"`
	ObservedAt             time.Time `json:"observed_at"`
	SourceKind             string    `json:"source_kind"`
	RetrievalStrategy      string    `json:"retrieval_strategy"`
	RetrievalReason        string    `json:"retrieval_reason"`
	RetrievalFellBack      bool      `json:"retrieval_fell_back"`
	RetrievalContractKnown bool      `json:"retrieval_contract_known"`
	TraceToken             string    `json:"trace_token"`
	DeepLink               string    `json:"deep_link"`
}

// Record is the PROCESSED artifact row a domain service hands the projection
// layer: extraction outputs only. It has no content_raw field by construction,
// so FromRetrieved cannot copy one across even by mistake. A field added to
// the domain artifact row tomorrow cannot reach the wire: the constructor
// reads these named fields and nothing else, and no reflection is used.
type Record struct {
	ArtifactID     string
	Kind           string
	Title          string
	Summary        string
	Entities       []Entity
	Topics         []Topic
	LifecycleState string
	CreatedAt      time.Time
	ObservedAt     time.Time
	DeepLink       string
}

// FromRetrieved builds a projection. It REQUIRES a routing.StrategySelection
// and the routing.RetrievedSource that cites the record, which is what makes
// the six provenance fields non-omittable (R-109-UX15) rather than reviewed:
// there is no constructor that takes a record without a selection.
func FromRetrieved(rec Record, src routing.RetrievedSource, sel routing.StrategySelection) Artifact {
	entities := make([]Entity, len(rec.Entities))
	copy(entities, rec.Entities)
	topics := make([]Topic, len(rec.Topics))
	copy(topics, rec.Topics)
	return Artifact{
		ArtifactID:             rec.ArtifactID,
		Kind:                   rec.Kind,
		Title:                  rec.Title,
		Summary:                rec.Summary,
		Entities:               entities,
		Topics:                 topics,
		LifecycleState:         rec.LifecycleState,
		CreatedAt:              rec.CreatedAt,
		ObservedAt:             rec.ObservedAt,
		SourceKind:             string(src.Kind),
		RetrievalStrategy:      string(sel.Strategy),
		RetrievalReason:        string(sel.Reason),
		RetrievalFellBack:      sel.FellBack,
		RetrievalContractKnown: sel.ContractKnown,
		TraceToken:             sel.TraceToken(),
		DeepLink:               rec.DeepLink,
	}
}

// ClosedFieldSet is the §9 returned-field list in wire-name form. TP-01-04
// asserts Artifact's json field set equals this by set equality in BOTH
// directions.
var ClosedFieldSet = []string{
	"artifact_id", "kind", "title", "summary", "entities", "topics",
	"lifecycle_state", "created_at", "observed_at", "source_kind",
	"retrieval_strategy", "retrieval_reason", "retrieval_fell_back",
	"retrieval_contract_known", "trace_token", "deep_link",
}

// RawContentKey is the key the marshal-time detector looks for.
const RawContentKey = "content_raw"

// Marshal serialises the projection set and runs mechanism 3: a marshal-time
// DETECTOR (explicitly not the control) that scans the serialised bytes for a
// content_raw key and calls onBlocked when it finds one. The metric it feeds
// MUST always be 0; non-zero means mechanism 1 was breached and the type must
// be fixed, not the guard relied upon.
func Marshal(as []Artifact, onBlocked func()) ([]byte, error) {
	if as == nil {
		as = []Artifact{}
	}
	b, err := json.Marshal(as)
	if err != nil {
		return nil, err
	}
	if ContainsRawContentKey(b) && onBlocked != nil {
		onBlocked()
	}
	return b, nil
}

// ContainsRawContentKey scans arbitrary JSON bytes for a `content_raw` object
// key at any depth.
func ContainsRawContentKey(b []byte) bool {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		// Unparseable bytes are scanned textually: fail toward detection.
		return containsQuoted(b, RawContentKey)
	}
	return walkForKey(v, RawContentKey)
}

func walkForKey(v any, key string) bool {
	switch t := v.(type) {
	case map[string]any:
		for k, c := range t {
			if k == key || walkForKey(c, key) {
				return true
			}
		}
	case []any:
		for _, c := range t {
			if walkForKey(c, key) {
				return true
			}
		}
	}
	return false
}

func containsQuoted(b []byte, key string) bool {
	needle := []byte(`"` + key + `"`)
	for i := 0; i+len(needle) <= len(b); i++ {
		if string(b[i:i+len(needle)]) == string(needle) {
			return true
		}
	}
	return false
}
