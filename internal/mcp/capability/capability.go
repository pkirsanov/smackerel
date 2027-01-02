// Package capability is the MCP export registry (spec 109 design §2/§3): the
// Descriptor type and the explicit, hand-maintained manifest of the toolsets
// `/mcp` exports. It is a NEW registry. It deliberately does not extend, wrap
// or filter internal/agent's general tool registry (F-109-005): that registry
// holds non-capability stubs and its growth is governed by a different
// contract, so deriving the MCP surface from it would fail open.
package capability

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// ToolID is the public wire name of a tool (spec.md D5 Tool Inventory). Clients
// pin it in their configuration, so it is never renamed.
type ToolID string

// ToolsetID names a grantable bundle (spec.md §8.2).
type ToolsetID string

// Scope is a credential scope claim, e.g. "mcp:context".
type Scope string

// DataScope is a data-scope grant (design §4). Exactly one member today.
type DataScope string

// EgressClass is the minimum inference-locality class a tool may run at (D1).
type EgressClass string

const (
	// EgressLocal is local-inference: the default.
	EgressLocal EgressClass = "local-inference"
	// EgressRemote is remote-inference: a per-client operator grant, never a
	// per-tool default and never a build flag.
	EgressRemote EgressClass = "remote-inference"
)

// The grantable toolsets, in D5 ordinal order. The order of this slice is the
// "toolset ordinal" of D5 T2 and therefore part of the tools/list contract.
const (
	ToolsetContext         ToolsetID = "context"
	ToolsetMemoryRead      ToolsetID = "memory-read"
	ToolsetPersonContext   ToolsetID = "person-context"
	ToolsetGraphRead       ToolsetID = "graph-read"
	ToolsetHospitalityRead ToolsetID = "hospitality-read"
)

// DataScopeCorpus is the only data scope today (design §4).
const DataScopeCorpus DataScope = "corpus"

// ToolsetOrdinals is the D5 toolset order. A slice, never a map: Go randomizes
// map iteration, and the order is a wire contract.
var ToolsetOrdinals = []ToolsetID{
	ToolsetContext, ToolsetMemoryRead, ToolsetPersonContext, ToolsetGraphRead, ToolsetHospitalityRead,
}

// ToolsetOrdinal returns the D5 ordinal of a toolset, or -1 when it is not an
// exported toolset (memory-write, assistant, operations, external export none).
func ToolsetOrdinal(ts ToolsetID) int {
	for i, t := range ToolsetOrdinals {
		if t == ts {
			return i
		}
	}
	return -1
}

// Annotations are the four orthogonal MCP hints. They are advisory: clients
// MUST treat them as untrusted, so server-side authorization is what enforces
// (D5 T3).
type Annotations struct {
	ReadOnly    bool
	Destructive bool
	Idempotent  bool
	OpenWorld   bool
}

// Readiness is a function of SERVER state, never of the credential. Reason is
// non-empty iff the tool is not available.
type Readiness struct {
	Available bool
	Reason    string
}

// ProvenanceReq forces the §9 retrieval fields on a tool's output.
type ProvenanceReq int

const (
	// ProvenanceNone — the tool does not read the corpus.
	ProvenanceNone ProvenanceReq = iota
	// ProvenanceRequired — the tool's Output schema MUST carry all six §9
	// retrieval provenance fields; registration refuses it otherwise.
	ProvenanceRequired
)

// Schema is a typed JSON Schema document. A bare {"type":"object"} is refused
// at registration: it is the shape of the fabricated stubs F-109-005 forbids.
type Schema map[string]any

// Invocation is what a handler receives. It carries only the already
// authorized request: no raw credential, no HTTP request, no session.
type Invocation struct {
	ClientID  string
	Toolset   ToolsetID
	Tool      ToolID
	Arguments []byte
	Egress    EgressClass

	// Granted is the toolset list of THIS request's credential, in credential
	// order. It is derived from the per-request credential by the transport
	// and read from nowhere else (no session, no cache).
	Granted []ToolsetID
	// ProtocolVersion is the MCP protocol version in effect for this request
	// (the stateless server's reading of the MCP-Protocol-Version header).
	ProtocolVersion string
	// ToolStatuses resolves, lazily, the per-tool readiness of every tool in a
	// toolset this credential is granted. It is a pure function of
	// (manifest, credential, readiness) and may be nil outside the transport.
	ToolStatuses func(context.Context) []ToolStatus
	// Sources is the allowed-source predicate of THIS request's credential
	// (F-109-006). The zero value is "no restriction". A handler passes it to
	// its domain service, which applies it in SQL; it never filters itself.
	Sources routing.SourceFilter
}

// ToolStatus is one granted tool and whether the server can currently serve
// it. Readiness is a function of server state, never of the credential.
type ToolStatus struct {
	ID        ToolID
	Toolset   ToolsetID
	Available bool
}

// Result is what a handler returns. Content is typed by the handler's
// toolset; memory-read content is []projection.Artifact (Scope 03).
type Result struct {
	Content    any
	TraceToken string
	// FellBack marks a degraded-fallback (R-109-UX17): success, not an error.
	FellBack bool
	// Links are `resource_link` transport entries (spec §9B). They sit beside
	// Content and never widen the Projection field set.
	Links []ResourceLink
}

// OutcomeError is how a handler reports a failed domain call: it carries the
// agent.Outcome that drives the §12 mapping. agent.Outcome is consumed as a
// RESULT type; the agent registry is never consumed (F-109-005).
type OutcomeError struct {
	Outcome agent.Outcome
	// Cause is the underlying error of the failed call, for the SERVER log only
	// (F-109-AUD-04). Error() never includes it, and the transport never writes
	// it to the response or the ledger: a source error can carry row data or SQL.
	Cause error
}

func (e *OutcomeError) Error() string {
	return "mcp capability: domain call ended with outcome " + string(e.Outcome)
}

// Unwrap exposes the cause to errors.Is/As and to the server-side log.
func (e *OutcomeError) Unwrap() error { return e.Cause }

// Descriptor is one exported capability.
type Descriptor struct {
	ID             ToolID
	Description    string
	Toolset        ToolsetID
	Input, Output  Schema
	RequiredScopes []Scope
	RequiredData   []DataScope
	Egress         EgressClass
	// DerivedAcrossSources marks a tool whose answer is a pre-synthesised or
	// pre-aggregated value spanning every source (the daily brief, the active
	// topic counters). Such a value cannot be filtered to a source allow-list
	// after the fact, so a source-restricted credential is not offered the tool
	// at all (design.md section 11.2, F-109-AUD-03). The zero value is false.
	DerivedAcrossSources bool
	Annotations          Annotations
	Provenance           ProvenanceReq
	Readiness            func(context.Context) Readiness
	Timeout              time.Duration
	Handler              func(context.Context, Invocation) (Result, error)
}

// Inventory is the D5 Tool Inventory: the complete set of names `/mcp` may
// export. A name enters the program only by amending the spec and this slice.
// It is a slice in D5 T2 row order.
var Inventory = []ToolID{
	"smackerel_active_topics",
	"smackerel_daily_brief",
	"smackerel_server_context",
	"smackerel_get_artifact",
	"smackerel_recall",
	"smackerel_person_context",
	"smackerel_graph_neighbors",
	"smackerel_graph_topic",
	"smackerel_guesthost_context",
}

// nameRule is D5 T1: 1-128 characters from A-Za-z0-9_-. (case-sensitive).
var nameRule = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

// provenanceFields are the six §9 retrieval fields a ProvenanceRequired
// output schema must declare.
var provenanceFields = []string{
	"source_kind", "retrieval_strategy", "retrieval_reason",
	"retrieval_fell_back", "retrieval_contract_known", "trace_token",
}

func inInventory(id ToolID) bool {
	for _, n := range Inventory {
		if n == id {
			return true
		}
	}
	return false
}

// Validate is registration-time validation (design §3 "Where tool names are
// registered"). It refuses a duplicate name, an out-of-charset name, a name
// absent from the D5 inventory, a toolset that exports no names, a bare
// {"type":"object"} schema, a missing Readiness/Handler/Timeout, a Readiness
// that cannot honour "Reason non-empty iff unavailable", and a
// ProvenanceRequired output that omits any §9 provenance field. It also
// enforces D5 T2 order: (toolset ordinal, name ascending).
func Validate(ds []Descriptor) error {
	seen := make(map[ToolID]struct{}, len(ds))
	for i, d := range ds {
		if !nameRule.MatchString(string(d.ID)) {
			return fmt.Errorf("capability: tool name %q violates D5 T1 (1-128 chars of A-Za-z0-9_-.)", d.ID)
		}
		if d.Description == "" {
			return fmt.Errorf("capability: tool %q has no Description", d.ID)
		}
		if !inInventory(d.ID) {
			return fmt.Errorf("capability: tool name %q is absent from the D5 Tool Inventory; a name is introduced by amending the spec, not by writing a handler", d.ID)
		}
		if _, dup := seen[d.ID]; dup {
			return fmt.Errorf("capability: duplicate tool name %q", d.ID)
		}
		seen[d.ID] = struct{}{}
		if ToolsetOrdinal(d.Toolset) < 0 {
			return fmt.Errorf("capability: tool %q belongs to toolset %q, which exports no names (D5 T4)", d.ID, d.Toolset)
		}
		if err := validateSchema("input", d.ID, d.Input); err != nil {
			return err
		}
		if err := validateSchema("output", d.ID, d.Output); err != nil {
			return err
		}
		if d.Egress != EgressLocal && d.Egress != EgressRemote {
			return fmt.Errorf("capability: tool %q declares egress class %q; must be local-inference or remote-inference", d.ID, d.Egress)
		}
		if d.Readiness == nil {
			return fmt.Errorf("capability: tool %q has no Readiness resolver", d.ID)
		}
		if d.Handler == nil {
			return fmt.Errorf("capability: tool %q has no Handler", d.ID)
		}
		if d.Timeout <= 0 {
			return fmt.Errorf("capability: tool %q has no per-tool Timeout; there is no global default", d.ID)
		}
		if d.Provenance == ProvenanceRequired {
			props, _ := d.Output["properties"].(map[string]any)
			for _, f := range provenanceFields {
				if _, ok := props[f]; !ok {
					return fmt.Errorf("capability: tool %q is ProvenanceRequired but its output schema omits %q (R-109-UX15)", d.ID, f)
				}
			}
		}
		if i > 0 {
			prev := ds[i-1]
			po, co := ToolsetOrdinal(prev.Toolset), ToolsetOrdinal(d.Toolset)
			if po > co || (po == co && prev.ID >= d.ID) {
				return fmt.Errorf("capability: tool %q is out of D5 T2 order (toolset ordinal, name ascending) after %q", d.ID, prev.ID)
			}
		}
	}
	return nil
}

func validateSchema(kind string, id ToolID, s Schema) error {
	if len(s) == 0 {
		return fmt.Errorf("capability: tool %q has an empty %s schema", id, kind)
	}
	props, hasProps := s["properties"]
	if s["type"] == "object" && (!hasProps || props == nil) {
		return fmt.Errorf("capability: tool %q %s schema is a bare {\"type\":\"object\"}; a typed closed schema is required", id, kind)
	}
	return nil
}
