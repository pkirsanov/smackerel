package auth

import "errors"

// ErrFirstPartyAudience is returned by first-party verifiers for a token whose
// aud claim is not a first-party audience.
var ErrFirstPartyAudience = errors.New("auth: token audience is not a first-party audience")

// FirstPartyAudienceAllowed is the positive allow-list the first-party
// verifiers (the bearer middleware and the web-login verifier) apply AFTER
// signature verification (spec 109 F-109-D3-REVERSE, design section 10.3).
//
// It is the mirror of the MCP verifier's positive audience equality: D3 forbids
// /mcp from accepting a first-party token, and an MCP-audience credential must
// equally never authenticate as a first-party session. The set is closed and
// POSITIVE - the empty audience (every legacy token carries none), the API
// bearer and the browser session - so an audience nobody has minted yet is
// denied by default. A negative filter such as aud != "smackerel-mcp" would
// admit it.
func FirstPartyAudienceAllowed(a Audience) bool {
	switch a {
	case "", AudienceAPIBearer, AudienceBrowserSession:
		return true
	default:
		return false
	}
}
