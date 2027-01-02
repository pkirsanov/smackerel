// Package authz is the MCP-owned authorizer (spec 109 D3, design sections 5 and
// 10). It is independent of the first-party bearerAuthMiddleware: it is wired
// only into the /mcp mount, never reads a session and never consults
// connection state.
//
// A credential is IDENTITY ONLY. Gate 1 verifies signature, expiry, issuer and
// the positive MCP audience; gate 1b then resolves the client from the
// operator registry on THAT request, by the verified sub (client id) and jti
// (token id), through ClientResolver. Every grant, the declared inference
// locality, revocation and the source allow-list come from that one registry
// read, so a grant or a revocation is effective on the client's very next
// request with no reconnect (SCN-109-011: no session and no connection state;
// a registry row is neither). A scope claim on the token is never a grant.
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

// ScopeEgressRemoteGrant is the ONE scope named by the Case C step-up
// challenge (design section 5, R-109-UX14). It is a challenge string only: it
// tells a client what to ask its operator for, and no token claim is ever read
// as this grant (design section 10.11).
const ScopeEgressRemoteGrant = "mcp:egress-remote-inference"

// ResolvedClient is one registry snapshot for one request: the client row, its
// ACTIVE grants and its ACTIVE sources (design section 10.2).
type ResolvedClient struct {
	ClientID       string
	Locality       capability.EgressClass
	Toolsets       []capability.ToolsetID
	DataScopes     []capability.DataScope
	RemoteGranted  bool
	AllowedSources []string
}

// ClientResolver is implemented by the registry. authz declares it so that
// authz never imports the registry.
type ClientResolver interface {
	// Resolve reads, in one statement and one snapshot, the client row and its
	// active grants and sources. It returns ErrClientNotActive for an unknown
	// client, a revoked client, or a jti that is not the client's registered
	// credential; any other error means the lookup itself failed.
	Resolve(ctx context.Context, clientID, tokenID string) (ResolvedClient, error)
}

// NewCredential is the single credential constructor: the request path and the
// operator's effective view both call it, so the two cannot disagree about
// what a registry row means (design section 10.8).
func NewCredential(c ResolvedClient, tokenID string) Credential {
	return Credential{
		ClientID:       c.ClientID,
		TokenID:        tokenID,
		Toolsets:       append([]capability.ToolsetID(nil), c.Toolsets...),
		DataScopes:     append([]capability.DataScope(nil), c.DataScopes...),
		Locality:       c.Locality,
		RemoteGranted:  c.RemoteGranted,
		AllowedSources: append([]string(nil), c.AllowedSources...),
	}
}

// Credential is the verified, per-request identity. It is built fresh from the
// token on every request; nothing caches it across requests.
type Credential struct {
	ClientID      string
	TokenID       string
	Toolsets      []capability.ToolsetID
	DataScopes    []capability.DataScope
	Locality      capability.EgressClass
	RemoteGranted bool
	// AllowedSources is the client's active source allow-list (registry). Empty
	// means not source-restricted.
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

// SourceRestricted reports whether the credential's registry row carries an
// active source allow-list, i.e. the operator narrowed it to some sources.
func (c Credential) SourceRestricted() bool { return len(c.AllowedSources) > 0 }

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
	// ErrClientNotActive - gate 1b: the verified credential names no active
	// client (unknown, revoked, or a jti other than the registered one). It is
	// answered exactly like a credential that did not verify (no oracle).
	ErrClientNotActive = errors.New("mcp authz: credential does not name an active client")
	// ErrRegistryUnavailable - gate 1b could not read the registry. Fail closed:
	// the request is refused with HTTP 503 and no stale grant is served.
	ErrRegistryUnavailable = errors.New("mcp authz: client registry is unavailable")
)

// Verifier checks gate 1 (audience + signature). Construct it once at startup.
type Verifier struct {
	opts     auth.VerifyOptions
	audience auth.Audience
	resolver ClientResolver
}

// NewVerifier refuses an empty audience: an empty required audience would make
// a positive-equality check match every legacy token (which carries none). It
// also refuses a nil resolver: without the registry there is no grant source,
// and a verifier that fell back to token claims would be the claims-borne model
// this package no longer has.
func NewVerifier(opts auth.VerifyOptions, audience auth.Audience, resolver ClientResolver) (*Verifier, error) {
	if audience == "" {
		return nil, errors.New("mcp authz: the MCP audience is required (mcp.audience); an empty audience would admit every legacy token")
	}
	if resolver == nil {
		return nil, errors.New("mcp authz: a ClientResolver is required; grants are read from the client registry on every request")
	}
	return &Verifier{opts: opts, audience: audience, resolver: resolver}, nil
}

// Verify authenticates ONE request: gate 1 (signature, expiry, issuer, positive
// audience) then gate 1b (registry resolution). It reads only the Authorization
// header and the registry: no cookie, no query string, no session, no
// connection state, and no cache.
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
	// Gate 1b: the registry, per request. Scope claims on the token are not
	// read at all; only sub (client id) and jti (token id) are identity.
	rc, err := v.resolver.Resolve(r.Context(), parsed.UserID, parsed.TokenID)
	if err != nil {
		if errors.Is(err, ErrClientNotActive) {
			return Credential{}, ErrClientNotActive
		}
		return Credential{}, fmt.Errorf("%w: %v", ErrRegistryUnavailable, err)
	}
	if rc.ClientID != parsed.UserID {
		// A resolver that answers for a different client than the one asked
		// about must never yield a credential for the requested identity.
		return Credential{}, ErrClientNotActive
	}
	return NewCredential(rc, parsed.TokenID), nil
}

// Challenge renders the gate-1 WWW-Authenticate value. It names no scope and
// publishes no catalog (scope minimization, R-109-UX14); the description names
// only what was wrong with the credential.
func Challenge(err error) string {
	switch {
	case errors.Is(err, ErrWrongAudience):
		return `Bearer realm="smackerel-mcp", error="invalid_token", error_description="token was not issued for the MCP audience"`
	case errors.Is(err, ErrInvalidCredential), errors.Is(err, ErrClientNotActive):
		// ErrClientNotActive shares this text byte for byte: an unknown client,
		// a revoked client and a bad signature are indistinguishable to the
		// holder (no existence oracle, design section 10.2).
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

// Gate2 is gate 2 for one descriptor: toolset grant intersected with the data
// scope the tool requires. It is the ONE definition used by tools/list, by
// Authorize and by the operator's effective view.
func Gate2(d capability.Descriptor, c Credential) (bool, refusal.Token) {
	if !c.HasToolset(d.Toolset) {
		return false, refusal.UnauthorizedToolset
	}
	// A tool whose answer spans every source cannot honour a source allow-list
	// (a synthesised digest and stored counters are not filterable after the
	// fact), so a source-restricted credential is not offered it. Same token and
	// same Case A as a missing toolset grant: no new outcome, no new gate
	// (design.md section 11.2, F-109-AUD-03).
	if d.DerivedAcrossSources && c.SourceRestricted() {
		return false, refusal.UnauthorizedToolset
	}
	for _, need := range d.RequiredData {
		if !c.HasData(need) {
			// A corpus denial is client-indistinguishable from a missing
			// toolset grant (design section 4): same token, same Case A.
			return false, refusal.UnauthorizedToolset
		}
	}
	return true, refusal.Authorized
}

// Gate4 is gate 4 for one descriptor that already passed gates 2 and 3: the
// egress class. effective = the stricter of the client's declared locality and
// the tool's own minimum class.
func Gate4(d capability.Descriptor, c Credential) bool {
	effective := c.Locality
	if d.Egress == capability.EgressRemote {
		effective = capability.EgressRemote
	}
	return !(effective == capability.EgressRemote && !c.RemoteGranted)
}

// egressOperatorReason is the operator-only text for a gate-4 refusal. It is
// never rendered to the client, whose Case C envelope is closed-vocabulary.
const egressOperatorReason = "remote-inference not granted to this client"

// visible implements gates 2 and 3 for one descriptor.
func visible(ctx context.Context, d capability.Descriptor, c Credential) (bool, refusal.Token) {
	if ok, tok := Gate2(d, c); !ok {
		return false, tok
	}
	// Gate 3: readiness - server state, never credential state.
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
	if d.DerivedAcrossSources && c.SourceRestricted() {
		return "tool spans all sources and the client is source-restricted"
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
		granted := !(d.DerivedAcrossSources && c.SourceRestricted())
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
		// Gate 4: egress class.
		if !Gate4(d, c) {
			return Decision{Disposition: EgressDenied, Descriptor: d, Token: refusal.UnauthorizedEgressClass, Operator: egressOperatorReason}
		}
		return Decision{Disposition: Allow, Descriptor: d, Token: refusal.Authorized}
	}
	// A name in no manifest at all: protocol-level method-not-found. The
	// ledger token is unauthorized-toolset, the closest closed token, so the
	// request is never silent (R-109-UX23).
	return Decision{Disposition: MethodNotFound, Token: refusal.UnauthorizedToolset}
}

// EffectiveTool is one manifest row of the operator's effective view
// (design section 10.8).
type EffectiveTool struct {
	ID      capability.ToolID
	Toolset capability.ToolsetID
	// Listed is the result of gate 2: whether this credential's tools/list
	// includes the tool once the server is ready (gate 3 is server state and is
	// not evaluated here).
	Listed bool
	// Invocation is Allow or EgressDenied for a listed tool (gate 4), and
	// MethodNotFound for an unlisted one.
	Invocation Disposition
	// Token is the closed-vocabulary token the ledger would record.
	Token refusal.Token
	// Operator is the operator-only granularity (for example "corpus data
	// scope not granted"). The client never sees it.
	Operator string
}

// Effective is pure in (manifest, credential). It evaluates gates 2 and 4 with
// the SAME Gate2 and Gate4 that List and Authorize use, so an operator view
// cannot disagree with the client's tools/list at a pinned readiness state
// (D-08-6). It contains no set logic of its own.
func Effective(manifest []capability.Descriptor, c Credential) []EffectiveTool {
	out := make([]EffectiveTool, 0, len(manifest))
	for _, d := range manifest {
		e := EffectiveTool{ID: d.ID, Toolset: d.Toolset}
		if ok, tok := Gate2(d, c); !ok {
			e.Invocation, e.Token, e.Operator = MethodNotFound, tok, operatorReason(d, c, tok)
			out = append(out, e)
			continue
		}
		e.Listed = true
		if Gate4(d, c) {
			e.Invocation, e.Token = Allow, refusal.Authorized
		} else {
			e.Invocation, e.Token, e.Operator = EgressDenied, refusal.UnauthorizedEgressClass, egressOperatorReason
		}
		out = append(out, e)
	}
	return out
}

// EgressReference is the reference of the gate-4 envelope. The heading must
// exist in docs/Operations.md (the transport reference test resolves it).
const EgressReference = `docs/Operations.md — "Grant or revoke remote-inference"`

// EgressEnvelope renders the §9A.2 gate-4 envelope, scope-minimized: it names
// the one client and the one missing grant, never the catalog.
func EgressEnvelope(clientID string, tool capability.ToolID) (string, error) {
	return refusal.Envelope{
		Observed:    fmt.Sprintf("client %s invoked %s at egress class remote-inference", clientID, tool),
		Required:    fmt.Sprintf("an operator grant of remote-inference for client %s", clientID),
		Remediation: fmt.Sprintf("grant remote-inference to %s, or point the client at a local model", clientID),
		Reference:   EgressReference,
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
