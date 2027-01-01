// Package authz is the MCP-owned authorizer (spec 109 D3, design §5). It is
// independent of the first-party bearerAuthMiddleware: it is wired only into
// the /mcp mount, never reads a session, never consults connection state, and
// authorizes every request from the credential presented on THAT request and
// nothing else (SCN-109-011).
package authz

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

// Credential-scope vocabulary. Every grant the authorizer reads is a PASETO
// `scope` claim on the MCP-audience credential itself (design §4: MCP owns its
// grant, carried in its own credential, not read out of the first-party
// bearer's scopes).
const (
	toolsetScopePrefix = "mcp:"
	dataScopePrefix    = "mcp:data-"
	// sourceScopePrefix narrows the corpus to named sources (F-109-006). A
	// credential with no mcp:source-* claim is not source-restricted (its
	// corpus data scope already grants the whole corpus); a credential with
	// one or more may read ONLY those sources.
	sourceScopePrefix = "mcp:source-"
	// ScopeEgressRemoteGrant is the per-client operator grant for
	// remote-inference (D1). Absent means not granted.
	ScopeEgressRemoteGrant = "mcp:egress-remote-inference"
	// ScopeLocalityRemote is the operator-declared inference locality of the
	// client being "remote". Absent means the declared locality is local.
	ScopeLocalityRemote = "mcp:locality-remote-inference"
)

// Credential is the verified, per-request identity. It is built fresh from the
// token on every request; nothing caches it across requests.
type Credential struct {
	ClientID      string
	TokenID       string
	Toolsets      []capability.ToolsetID
	DataScopes    []capability.DataScope
	Locality      capability.EgressClass
	RemoteGranted bool
	// AllowedSources is the source allow-list from mcp:source-* claims.
	AllowedSources []string
}

// GrantKind is the closed set of grant axes the authorizer evaluates
// (design §4): a third kind, data-scope, joins toolset and egress-class; it is
// not a second grant system.
type GrantKind string

const (
	GrantToolset     GrantKind = "toolset"
	GrantEgressClass GrantKind = "egress-class"
	GrantDataScope   GrantKind = "data-scope"
)

// GrantKinds is the complete set, in evaluation order.
var GrantKinds = []GrantKind{GrantToolset, GrantDataScope, GrantEgressClass}

// Grant is one grant the credential carries.
type Grant struct {
	Kind  GrantKind
	Value string
}

// Grants lists every grant of the credential across all three kinds.
func (c Credential) Grants() []Grant {
	var out []Grant
	for _, t := range c.Toolsets {
		out = append(out, Grant{GrantToolset, string(t)})
	}
	for _, d := range c.DataScopes {
		out = append(out, Grant{GrantDataScope, string(d)})
	}
	if c.RemoteGranted {
		out = append(out, Grant{GrantEgressClass, string(capability.EgressRemote)})
	}
	return out
}

// SourceFilter is the credential's allowed-source predicate, in the form the
// retrieval seam carries to SQL.
func (c Credential) SourceFilter() routing.SourceFilter {
	if len(c.AllowedSources) == 0 {
		return routing.SourceFilter{}
	}
	return routing.SourceFilter{Restrict: true, Allowed: append([]string(nil), c.AllowedSources...)}
}

// HasToolset reports whether the credential's scope intersects the toolset.
func (c Credential) HasToolset(t capability.ToolsetID) bool {
	for _, x := range c.Toolsets {
		if x == t {
			return true
		}
	}
	return false
}

// HasData reports whether the credential carries the data scope.
func (c Credential) HasData(d capability.DataScope) bool {
	for _, x := range c.DataScopes {
		if x == d {
			return true
		}
	}
	return false
}

// Gate-1 failure kinds. All three are an HTTP rejection with a challenge; none
// executes a tool.
var (
	// ErrMissingCredential — no Authorization: Bearer header on this request.
	ErrMissingCredential = errors.New("mcp authz: no bearer credential presented on this request")
	// ErrInvalidCredential — signature, issuer, expiry or footer failed.
	ErrInvalidCredential = errors.New("mcp authz: credential did not verify")
	// ErrWrongAudience — the token verified but was not issued for the MCP
	// audience (every legacy first-party token lands here: it carries no aud).
	ErrWrongAudience = errors.New("mcp authz: credential was not issued for the MCP audience")
)

// Verifier checks gate 1 (audience + signature). Construct it once at startup.
type Verifier struct {
	opts     auth.VerifyOptions
	audience auth.Audience
}

// NewVerifier refuses an empty audience: an empty required audience would make
// a positive-equality check match every legacy token (which carries none).
func NewVerifier(opts auth.VerifyOptions, audience auth.Audience) (*Verifier, error) {
	if audience == "" {
		return nil, errors.New("mcp authz: the MCP audience is required (mcp.audience); an empty audience would admit every legacy token")
	}
	return &Verifier{opts: opts, audience: audience}, nil
}

// Verify authenticates ONE request. It reads only the Authorization header: no
// cookie, no query string, no session, no connection state.
func (v *Verifier) Verify(r *http.Request) (Credential, error) {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return Credential{}, ErrMissingCredential
	}
	raw := strings.TrimSpace(h[len(prefix):])
	if raw == "" {
		return Credential{}, ErrMissingCredential
	}
	parsed, err := auth.VerifyAndParse(raw, v.opts)
	if err != nil {
		return Credential{}, fmt.Errorf("%w: %v", ErrInvalidCredential, err)
	}
	// POSITIVE equality. Not `parsed.Audience != "legacy"`: a token from the
	// current IssueToken path carries no aud at all, so it satisfies every
	// negative filter and fails only this one (design §5, TP-01-02).
	if parsed.Audience != v.audience {
		return Credential{}, ErrWrongAudience
	}
	return buildCredential(parsed), nil
}

func buildCredential(p auth.ParsedToken) Credential {
	c := Credential{ClientID: p.UserID, TokenID: p.TokenID, Locality: capability.EgressLocal}
	for _, s := range p.Scopes {
		switch {
		case s == ScopeEgressRemoteGrant:
			c.RemoteGranted = true
		case s == ScopeLocalityRemote:
			c.Locality = capability.EgressRemote
		case strings.HasPrefix(s, sourceScopePrefix):
			c.AllowedSources = append(c.AllowedSources, strings.TrimPrefix(s, sourceScopePrefix))
		case strings.HasPrefix(s, dataScopePrefix):
			c.DataScopes = append(c.DataScopes, capability.DataScope(strings.TrimPrefix(s, dataScopePrefix)))
		case strings.HasPrefix(s, toolsetScopePrefix):
			c.Toolsets = append(c.Toolsets, capability.ToolsetID(strings.TrimPrefix(s, toolsetScopePrefix)))
		}
	}
	return c
}

// Challenge renders the gate-1 WWW-Authenticate value. It names no scope and
// publishes no catalog (scope minimization, R-109-UX14); the description names
// only what was wrong with the credential.
func Challenge(err error) string {
	switch {
	case errors.Is(err, ErrWrongAudience):
		return `Bearer realm="smackerel-mcp", error="invalid_token", error_description="token was not issued for the MCP audience"`
	case errors.Is(err, ErrInvalidCredential):
		return `Bearer realm="smackerel-mcp", error="invalid_token", error_description="token did not verify"`
	default:
		return `Bearer realm="smackerel-mcp"`
	}
}

// Disposition is the outcome of gates 2-4 for one tools/call.
type Disposition int

const (
	// Allow — every gate passed; dispatch (gate 5) may proceed.
	Allow Disposition = iota
	// MethodNotFound — gate 2 or 3. The client sees EXACTLY what it would see
	// for a tool that never existed: no envelope, no challenge (Case A ≡ B).
	MethodNotFound
	// EgressDenied — gate 4. The only gate that may emit the §9A.2 envelope,
	// because the tool is legitimately visible to this credential.
	EgressDenied
)

// Decision is the full result of gates 2-4. Token is what the audit ledger
// records in both outcome and denial_reason (both columns draw only from the
// closed seven).
type Decision struct {
	Disposition Disposition
	Descriptor  capability.Descriptor
	Token       refusal.Token
	// Operator is operator-side granularity that the closed seven-token
	// vocabulary cannot carry (for example "corpus data scope not granted").
	// It is for server logs only and is NEVER rendered to the client: a
	// distinct client-visible corpus denial would be an existence oracle
	// (design §4).
	Operator string
}

// visible implements gates 2 and 3 for one descriptor.
func visible(ctx context.Context, d capability.Descriptor, c Credential) (bool, refusal.Token) {
	// Gate 2: toolset ∩ credential scope ∩ data scope.
	if !c.HasToolset(d.Toolset) {
		return false, refusal.UnauthorizedToolset
	}
	for _, need := range d.RequiredData {
		if !c.HasData(need) {
			// A corpus denial is client-indistinguishable from a missing
			// toolset grant (design §4): same token, same Case A.
			return false, refusal.UnauthorizedToolset
		}
	}
	// Gate 3: readiness — server state, never credential state.
	if d.Readiness == nil || !d.Readiness(ctx).Available {
		return false, refusal.CapabilityUnavailable
	}
	return true, refusal.Authorized
}

// operatorReason names, for the operator's log only, which axis denied.
func operatorReason(d capability.Descriptor, c Credential, tok refusal.Token) string {
	if tok == refusal.CapabilityUnavailable {
		return "tool not ready"
	}
	if !c.HasToolset(d.Toolset) {
		return "toolset " + string(d.Toolset) + " not granted"
	}
	for _, need := range d.RequiredData {
		if !c.HasData(need) {
			return string(need) + " data scope not granted"
		}
	}
	return ""
}

// List is pure in (manifest, credential, readiness): it returns the
// descriptors this credential may see, in manifest order (the manifest is a
// slice in D5 T2 order, so the output is deterministic). It reads nothing but
// its arguments — no session, no connection, no cache.
func List(ctx context.Context, manifest []capability.Descriptor, c Credential) []capability.Descriptor {
	out := make([]capability.Descriptor, 0, len(manifest))
	for _, d := range manifest {
		if ok, _ := visible(ctx, d, c); ok {
			out = append(out, d)
		}
	}
	return out
}

// GrantedStatuses reports, for every manifest tool that passes gate 2
// (toolset ∩ data scope) for THIS credential, whether the server can currently
// serve it. It is pure in (manifest, credential, readiness) and backs
// smackerel_server_context. Tools the credential is not granted are absent, so
// the result is never an existence oracle for an ungranted tool.
func GrantedStatuses(ctx context.Context, manifest []capability.Descriptor, c Credential) []capability.ToolStatus {
	out := make([]capability.ToolStatus, 0, len(manifest))
	for _, d := range manifest {
		if !c.HasToolset(d.Toolset) {
			continue
		}
		granted := true
		for _, need := range d.RequiredData {
			if !c.HasData(need) {
				granted = false
			}
		}
		if !granted {
			continue
		}
		out = append(out, capability.ToolStatus{
			ID: d.ID, Toolset: d.Toolset,
			Available: d.Readiness != nil && d.Readiness(ctx).Available,
		})
	}
	return out
}

// Authorize runs gates 2, 3 and 4 in their fixed order for a tools/call.
// Gates 2 and 3 fully precede gate 4, so an unlisted tool can never leak its
// existence through an egress envelope.
func Authorize(ctx context.Context, manifest []capability.Descriptor, c Credential, name string) Decision {
	for _, d := range manifest {
		if string(d.ID) != name {
			continue
		}
		ok, tok := visible(ctx, d, c)
		if !ok {
			return Decision{Disposition: MethodNotFound, Descriptor: d, Token: tok, Operator: operatorReason(d, c, tok)}
		}
		// Gate 4: egress class. effective = the stricter of the client's
		// declared locality and the tool's own minimum class.
		effective := c.Locality
		if d.Egress == capability.EgressRemote {
			effective = capability.EgressRemote
		}
		if effective == capability.EgressRemote && !c.RemoteGranted {
			return Decision{Disposition: EgressDenied, Descriptor: d, Token: refusal.UnauthorizedEgressClass}
		}
		return Decision{Disposition: Allow, Descriptor: d, Token: refusal.Authorized}
	}
	// A name in no manifest at all: protocol-level method-not-found. The
	// ledger token is unauthorized-toolset, the closest closed token, so the
	// request is never silent (R-109-UX23).
	return Decision{Disposition: MethodNotFound, Token: refusal.UnauthorizedToolset}
}

// EgressEnvelope renders the §9A.2 gate-4 envelope, scope-minimized: it names
// the one client and the one missing grant, never the catalog.
func EgressEnvelope(clientID string, tool capability.ToolID) (string, error) {
	return refusal.Envelope{
		Observed:    fmt.Sprintf("client %s invoked %s at egress class remote-inference", clientID, tool),
		Required:    fmt.Sprintf("an operator grant of remote-inference for client %s", clientID),
		Remediation: fmt.Sprintf("grant remote-inference to %s, or point the client at a local model", clientID),
		Reference:   `docs/Operations.md — "Grant or revoke remote-inference"`,
	}.Render()
}

// StepUpChallenge renders the Case C WWW-Authenticate value for a gate-4
// denial (spec §9A.4 R-109-UX14, design §5 "Scope minimization"). It names
// exactly ONE scope: the one grant the credential is missing. The catalog of
// registered scopes is never published, so a client learns one thing to ask
// the operator for and nothing else.
//
// It is reachable ONLY for a gate-4 (EgressDenied) decision. For gates 2 and 3
// (and a name in no manifest) it returns "", because those denials are Case A
// and Case B, answered with method-not-found and no challenge at all; a
// challenge there would turn Case C into an existence oracle.
func StepUpChallenge(dec Decision) string {
	if dec.Disposition != EgressDenied {
		return ""
	}
	return `Bearer realm="smackerel-mcp", error="insufficient_scope", scope="` + ScopeEgressRemoteGrant + `"`
}
