// Package registry is the operator-managed MCP client registry (spec 109
// design section 10, D-08-1). It is the source of truth for what an MCP client
// may do: the authorizer reads it on every /mcp request through
// authz.ClientResolver, and the operator command writes it. authz declares the
// resolver contract and never imports this package.
package registry

import (
	"errors"
	"fmt"
)

// State is the STORED lifecycle state of a client (design section 10.7).
type State string

const (
	// StateRegistered - the client exists and has no credential.
	StateRegistered State = "registered"
	// StateCredentialed - exactly one credential has been issued.
	StateCredentialed State = "credentialed"
	// StateRevoked - terminal. A revoked client can never be credentialed or
	// granted again; registering again creates a NEW client id.
	StateRevoked State = "revoked"
)

// Display is the derived, operator-view-only lifecycle state. It is NEVER
// consulted by authorization, which reads the stored state and the grant rows.
// granted and active are derived rather than stored because storing them would
// put a write on the read-only /mcp request path.
type Display string

const (
	DisplayRegistered   Display = "registered"
	DisplayCredentialed Display = "credentialed"
	DisplayGranted      Display = "granted"
	DisplayActive       Display = "active"
	DisplayRevoked      Display = "revoked"
)

// ErrInvalidTransition is returned for any transition outside
// registered -> credentialed -> revoked and registered -> revoked.
var ErrInvalidTransition = errors.New("mcp registry: invalid client state transition")

// CanTransition is the whole stored state machine.
func CanTransition(from, to State) error {
	switch {
	case from == StateRegistered && to == StateCredentialed,
		from == StateCredentialed && to == StateRevoked,
		from == StateRegistered && to == StateRevoked:
		return nil
	}
	return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, from, to)
}

// Derive computes the display state from the stored state and two facts read
// from rows: whether the client has at least one ACTIVE grant, and whether the
// ledger holds at least one authorized non-operator row for it.
func Derive(stored State, hasActiveGrant, hasAuthorizedActivity bool) Display {
	switch stored {
	case StateRevoked:
		return DisplayRevoked
	case StateCredentialed:
		switch {
		case hasAuthorizedActivity:
			return DisplayActive
		case hasActiveGrant:
			return DisplayGranted
		default:
			return DisplayCredentialed
		}
	default:
		return DisplayRegistered
	}
}
