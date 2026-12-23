package refusal

import "github.com/smackerel/smackerel/internal/agent"

// Kind is how a domain outcome is rendered on the wire (spec 109 §12).
type Kind int

const (
	// ToolResult — a tools/call result. IsError distinguishes success from a
	// failure that must never be shaped like a success.
	ToolResult Kind = iota
	// ProtocolError — a JSON-RPC error object. Only a malformed request.
	ProtocolError
)

// Rendering is the §12 mapping of one agent.Outcome.
type Rendering struct {
	Kind    Kind
	IsError bool
	// Token is the audit-ledger disposition.
	Token Token
	// Cause is the preserved outcome-appropriate cause, carried in the message.
	Cause string
}

// MapOutcome maps an agent.Outcome to its MCP rendering. The mapping is total:
// an outcome this package does not know is an execution-failed tool result,
// NEVER a success (R-109-UX20 — "if the server does not know, it says so").
func MapOutcome(o agent.Outcome) Rendering {
	switch o {
	case agent.OutcomeOK:
		return Rendering{Kind: ToolResult, IsError: false, Token: Authorized, Cause: string(o)}
	case agent.OutcomeInputSchemaViolation:
		// Protocol-level carve-out: invalid params is a JSON-RPC error, not a
		// tool result. The tool never ran.
		return Rendering{Kind: ProtocolError, IsError: true, Token: ExecutionFailed, Cause: string(o)}
	default:
		// provider-error, timeout, schema-failure, tool-return-invalid,
		// loop-limit, plus unknown-intent, allowlist-violation,
		// hallucinated-tool, tool-error and any future value: a tool result
		// with isError true and the cause preserved.
		return Rendering{Kind: ToolResult, IsError: true, Token: ExecutionFailed, Cause: string(o)}
	}
}
