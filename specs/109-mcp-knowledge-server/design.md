# Design: 109 MCP Knowledge Server

**Mode:** `product-to-planning` · **Ceiling:** `specs_hardened` · **Planning only — no source edited.**
**Requirements source:** [`spec.md`](spec.md) · **Release train:** `next` · **Flag:** `mcpKnowledgeServer`

---

## Design Brief

**Current State.** No MCP server exists (§1). `smackerel-core` serves 517 route
registrations under `internal/api/`, all behind `bearerAuthMiddleware`. `internal/auth`
issues tokens with issuer/subject/jti/iat/nbf/exp/kid and an optional `scope`, but sets
**no audience**, and the `Audience` type in `request_authenticator.go` is unwired to
issuance (F-109-004). `internal/agent/registry.go` holds a general tool registry whose
`SideEffectClass` is a three-value enum and whose `All()` contains 19 non-capabilities —
7 `noop_*` tools plus 12 constant-success handlers in
`internal/recommendation/tools/register.go` (F-109-005). `internal/retrieval/routing`
exists as a handler-free, injectable executor but has **zero live consumers**
(F-109-002).

**Target State.** A new `internal/mcp/` capability layer mounted at `/mcp` on the
existing core listener, carrying its own audience-bound credential and its own
authorizer (D3), its own explicit export manifest (D5 §8.2), and a projection type that
structurally cannot carry `content_raw` (D2). Pull-only (D4). `local-inference` default,
`remote-inference` per-client granted and audited (D1).

**Patterns to Follow.**
- Spec 108 design §7's decoupling contract — different authorizer, different mount point,
  no shared mutable state. This design holds up its half of it.
- `internal/assistant/confirm.Machine`'s Propose → Confirm/Discard → SweepTimeouts
  lifecycle with a `transport` discriminator on the single-flight key. Consumed as a
  domain service (§8).
- `internal/assistant/contracts/refusal.go` + `refusal_test.go` — a closed refusal
  taxonomy with a mechanical test that fails on a banned string. §9A.1's seven tokens get
  the same treatment (§9 T10).
- `internal/metrics`'s `smackerel_*` counter families — extend the namespace with
  `smackerel_mcp_*`, do not fork the registry.

**Patterns to Avoid.**
- Deriving the MCP toolset from `agent.All()` or from `SideEffectClass` (F-109-005). It
  publishes 19 fabricated capabilities and cannot express four orthogonal hints.
- Registering MCP as a fourth assistant `TransportAdapter` (§13 non-goal). It inherits the
  band-LOW capture-acknowledgement path and makes the R-109-UX21 forbidden string
  reachable by construction.
- Calling `internal/api/search.go`'s handler internally. It re-enters
  `bearerAuthMiddleware` (D3 passthrough), and `SearchResult` carries no `source_id`
  (F-109-006).
- Any `${VAR:-…}` / `os.Getenv`-with-default for `mcpKnowledgeServer`
  (`.github/instructions/smackerel-no-defaults.instructions.md`, §15 flag contract).

**Resolved Decisions.** MCP owns its corpus grant (§4 — resolves UX-F-001). Gate order is
audience → toolset∩scope∩data-scope → readiness → egress (§5). Projection safety is a
type property, not a review property (§7). The write plane consumes `confirm.Machine` as a
domain service, never as a transport (§8). Audit gets its own table, not `agent_traces` (§9).

**Scope 08 decisions (recorded 2027-01-01, §10).** The MCP client registry is two-plus tables
created by migration `069_mcp_client_registry.sql`; grants, revocation and the source
allow-list are resolved from the registry on **every** request and the credential carries
identity only (claims-borne grants are superseded); a credential is bound 1:1 to a client id
and shown once; the operator surface is a `smackerel-core mcp` CLI group (no admin API); the
`remote-inference` grant requires a typed-back `--confirm-client-id`; the operator effective
view calls the same authorizer functions as `tools/list`. Flag projection: target is
bundle-authoritative projection, interim is intent-only plus a parity guard, and the switch
is an owner decision (OD-109-FLAG-PROJECTION, §10.10).

**Audit-round decisions (recorded 2027-01-02, §11).** Recall matching is restricted to fields the
projection already discloses (`content_raw` leaves the predicate and the ORDER BY: F-109-AUD-02);
source-restricted credentials do not see derived cross-source data (AUD-03); recall query length,
request rate, Origin and index support are bounded from SST keys whose values are PROPOSALS awaiting
owner approval (AUD-07, AUD-15); the remaining low findings are decided or accepted as named residual
risks (§11.5). Re-audit (2027-01-02, §11.6-§11.7): removing a client's last source needs a typed-back
confirmation and is ledgered as `operator.source-remove-last` (empty allow-list stays unrestricted, no
migration); people and topics are scoped by provenance through artifact edges (invisible equals absent).

**Open Questions.** One owner decision, not blocking Scope 08: OD-109-FLAG-PROJECTION (§10.10) — authorize platform-wide bundle-to-SST projection; the conservative interim ships without it. OQ-SC05-1 (owner `bubbles.analyst`, decision path
operator): does the MCP authorization specification require an HTTP 403 `insufficient_scope`
rather than the 200 tool-error-plus-header carriage chosen in §5? Not verifiable from this
repo; current carriage stands until decided. UX-F-002 (`docs/smackerel.md` §17.1 missing from the §15
table) and UX-F-004/UX-F-005 (editorial) remain **OPEN**; none of them changes a structure
below. The `spec.md` §18 operator gate **closed on 2026-07-29** on the seven product
decisions only and did **not** decide these three, so they are re-routed to `bubbles.analyst`
(the `spec.md` owner) rather than left pointing at a closed gate.

---

## 1. Architecture Placement

**Mount.** `/mcp` on the **existing `smackerel-core` HTTP listener** (§10 Transport).
Stateless Streamable HTTP. **No new port, no new service, no new container.**

**Classification.** A **sibling integration capability** — the §15 wording for
`docs/smackerel.md` §22 — which means all three of these are true:

| It is NOT | Why not |
|---|---|
| an assistant `TransportAdapter` | §13 non-goal. A transport participates in the assistant's band routing and inherits the band-LOW capture-acknowledgement shaping (`canonicalizeSuccessfulCaptureResponse`). That path is precisely what R-109-UX21 forbids on every MCP surface. Registering MCP there would make "saved as an idea" reachable **by construction** and demote a structural invariant to a developer-discipline invariant. |
| a connector | Connectors are **ingress** — they pull foreign artifacts *into* the graph and are the surface that fails to persist `artifacts.source_ref` (BUG-019-003 / F-109-001). MCP is **egress** of projections *out of* the graph. Opposite direction, opposite trust posture, opposite failure modes. |
| a second ingress API | §1: the problem is not "add an API". A foreign tool-calling model is a different consumer class than a first-party client, with different authorization (D3), different content rules (D2), and different enumeration semantics (SCN-109-004). |

**Domain-service consumption (P-SVC).** Every tool handler resolves through an injected
domain-service interface. **No internal HTTP hop.** Rejected explicitly:

- *Internal HTTP call to `internal/api` handlers.* Rejected on three independent grounds:
  (i) it re-enters `bearerAuthMiddleware`, which is exactly the token-passthrough D3
  forbids; (ii) it forces MCP through `SearchResult`, which carries no `source_id`, making
  the §9 source-level egress filter unimplementable (F-109-006); (iii) it doubles the
  serialization boundary and gives `content_raw` a second place to leak from.
- *A separate MCP process on its own port.* Rejected: it needs its own TLS termination, its
  own reverse-proxy fragment, its own health/readiness surface, and its own deploy unit —
  four new operational surfaces for zero isolation benefit, since it would still read the
  same Postgres with the same credentials.

**Consequence for spec 108.** Spec 108 design §7's decoupling holds symmetrically: the
MCP transport is not registered in `internal/api/router.go`, so it never traverses 108's
`corpus:read` middleware chain, and §4 below declines to consume 108's grant.

---

## 2. Package Layout

New tree under `internal/mcp/`. One responsibility per sub-package.

| Package | Responsibility (one line) |
|---|---|
| `internal/mcp/capability` | The **export registry**: the `Descriptor` type (§3) and the explicit, hand-maintained manifest of the §8.2 toolsets. Sole source of truth for what `/mcp` exports, and the sole place the `spec.md` D5 wire names enter the program. |
| `internal/mcp/authz` | Audience verification, the toolset ∩ scope ∩ data-scope ∩ egress intersection (§5), and the scope-minimized `WWW-Authenticate` challenge. |
| `internal/mcp/projection` | The §9 Projection Contract type and its constructors, plus the single `smackerel://` resource-URI constructor (§7). Structurally incapable of carrying raw content or a PII-bearing URI. |
| `internal/mcp/refusal` | The seven-token closed vocabulary (§9A.1) and the four-field envelope (§9A.2). |
| `internal/mcp/registry` | **(Scope 08, §10.)** The `MCPClient` and grant registry: persistence, lifecycle, the per-request resolver that feeds `authz`, and the operator mutations. Depends on `capability` and `audit`; `authz` depends only on a small resolver interface it declares itself, never on `registry`. |
| `internal/mcp/audit` | The append-only MCP ledger writer (§9 here / §11 spec) and the `smackerel_mcp_*` metric family. |
| `internal/mcp/transport` | JSON-RPC over stateless Streamable HTTP: `initialize`, `tools/list`, `tools/call`, `elicitation/create`; emits `resource_link` entries beside the typed payload and registers **no** `resources/list` (§9B.2); the §12 protocol-error-vs-tool-error split; mounting at `/mcp` in `cmd/core` wiring. |
| `internal/mcp/registry/opcli` | **(Scope 08, §10.4.)** Operator CLI surface over `registry`: the engine behind `smackerel-core mcp ...`: registers clients, issues and revokes credentials, grants or revokes toolsets, the corpus data scope, remote-inference and source restrictions. A sub-package of `registry`, not a direct child of `internal/mcp`. |
| `internal/mcp/mcptest` | Test-only fixtures (credential minting, in-memory and Postgres-backed resolvers). No production code imports it; exempt from the package-tree test. |
| `internal/mcp/mcptest/memreg` | Test-only in-memory `ClientResolver` for unit lanes. |
| `internal/mcp/mcptest/pgreg` | Test-only Postgres-backed registry fixture for integration and e2e lanes (never a mock of the database). |
| `internal/mcpdomain` | Read-only domain adapters behind the tools (corpus, graph, memory, person, sources). **Outside** `internal/mcp`: it imports `internal/mcp/projection`, issues SELECT only, and is not counted by the package-tree test. |

The tree test `TestPackageTree_SevenSubpackages` (`internal/mcp/importedge_test.go`) pins the direct children of `internal/mcp` to exactly seven production sub-packages (`capability`, `authz`, `projection`, `refusal`, `audit`, `transport`, `registry`) plus the exempt `mcptest`. Verified against `go list ./internal/mcp/... ./internal/mcpdomain/...`; `opcli`, `memreg`, `pgreg` and `mcpdomain` sit outside that count by construction.

**This is a NEW registry. It MUST NOT extend, wrap, or pass through:**

- **`internal/agent`** — F-109-005 is dispositive. `agent.All()` contains 7 `noop_*`
  bookkeeping tools and 12 handlers in `internal/recommendation/tools/register.go` that
  unconditionally return `{"ok":true}` against a bare `{"type":"object"}` schema. Any
  passthrough — even a filtered one — makes the MCP surface a function of a registry whose
  growth is governed by a different contract, so a nineteenth-plus stub added tomorrow
  ships to foreign agents by default. The failure mode is **fail-open**, which is the wrong
  default for an external boundary (SCN-109-004). `agent.Outcome` is still consumed (§12
  mapping) — that is a *result* type, not a *registry*.
- **`internal/assistant/openknowledge`** — that is the assistant's band-high `/ask` path
  with its own refusal taxonomy (`ErrNoGroundedAnswer`, `StatusUnavailable`) and its own
  citation contract. Reusing it would import a second refusal vocabulary into a surface
  whose vocabulary is closed at seven tokens (R-109-UX1), and would create exactly the
  "parallel refusal-shaping path" the assistant honesty invariant already forbids.

The relationship is **consume, never inherit**: `internal/mcp` imports domain services and
`agent.Outcome`; nothing in `internal/agent` or `internal/assistant` imports
`internal/mcp`, so no assistant change can alter the MCP export surface.

---

## 3. Capability Descriptor Schema

One exported capability is one `Descriptor`. Shape:

```go
package capability

type Descriptor struct {
    ID             ToolID        // public wire name from spec.md D5 Tool Inventory, e.g. "smackerel_recall" — never renamed
    Toolset        ToolsetID     // §8.2 bundle; the grantable unit
    Input          Schema        // typed JSON Schema, closed; no bare {"type":"object"}
    Output         Schema        // typed; memory-read outputs are []projection.Artifact
    RequiredScopes []Scope       // credential scope claims that must all be present
    RequiredData   []DataScope   // §4: memory-read declares {DataScopeCorpus}
    Egress         EgressClass   // minimum class this tool may run at
    Annotations    Annotations   // four orthogonal MCP hints, declared explicitly
    Provenance     ProvenanceReq // ProvenanceRequired forces the §9 retrieval fields
    Readiness      func(context.Context) Readiness
    Timeout        time.Duration // per-tool; no global default
    Handler        func(context.Context, Invocation) (Result, error)
}

type Annotations struct {
    ReadOnly    bool
    Destructive bool
    Idempotent  bool
    OpenWorld   bool
}

type Readiness struct {
    Available bool
    Reason    string // non-empty iff !Available; e.g. the BUG-019-003 reason
}
```

**Why the hints CANNOT be derived from `agent.SideEffectClass`.** Its closed set is
`read | write | external` — three values against four orthogonal booleans (sixteen
reachable states). The mismatch is not theoretical; two concrete collisions from §8.2:

- `memory.propose_capture` is `write` in `SideEffectClass`, but its correct MCP hints are
  `readOnly=false, destructive=false, idempotent=true, openWorld=false`. It is
  **non-destructive** because it only proposes — `confirm.Machine.Confirm` is what commits
  — and **idempotent** because of single-flight (§8). A three-value enum cannot say
  "writes, but neither destroys nor duplicates".
- `memory.search` and `context.get_daily_brief` are both `read`, yet `get_daily_brief` is
  `idempotent=true` while `memory.search` is `idempotent=false` across time, because
  `lifecycle_state` is a first-class Projection field and lifecycle *moves* (Product
  Principle 3, §16). Same `SideEffectClass`, different hints.

Hence F-109-005's resolution: the manifest is explicit. Per the MCP specification, clients
treat annotations as **untrusted hints**, so server-side enforcement (P-AUTHZ, P-EGRESS,
P-PROJ) is mandatory regardless — annotations are a courtesy to the client, never a control.

**`Readiness` is why `hospitality-read` can be specified without being served.** Its
resolver returns `{Available: false, Reason: "<BUG-019-003 reason>"}`. The descriptor is
therefore omitted from `tools/list` and returns method-not-found on invocation (client sees
Case A), while the **operator** surface reports `capability-unavailable` with the reason
(R-109-UX13, SCN-109-012). Availability is a server-state predicate, deliberately **not** a
credential predicate — see the §5 determinism caveat.

**`ProvenanceReq` is how R-109-UX15 stops being a checklist item.** A descriptor marked
`ProvenanceRequired` is refused at manifest-registration time if its `Output` schema does
not include all five §9 retrieval fields, and its results are encoded through a projection
constructor that cannot be built without a `routing.StrategySelection`. Field *absence* can
therefore never be the way a client infers "no fallback".

**Where tool names are registered.** `Descriptor.ID` is the **public wire name** — the
string a client pins in its MCP config and reads back from `tools/list`. The authoritative
list is `spec.md` D5's Tool Inventory; `internal/mcp/capability` is the single place those
names enter the program, as literals on the manifest slice. Registration is validating, not
merely declarative: it refuses a name that is duplicated, that falls outside T1's
`A-Za-z0-9_-.` / 1–128-character rule, or that is **absent from the D5 inventory** — so a
name cannot be introduced by writing a handler, only by amending the spec. Nothing derives a
name from `agent.All()`, from a struct-field name, or from a map key, which is what keeps the
wire surface a reviewed artifact rather than an emergent one. The manifest is a **slice**,
and its order is D5 T2's `(toolset ordinal, name ascending)` — the same fact §5's determinism
rule depends on, so `tools/list` ordering is a property of the registry rather than of
iteration.

## Capability Foundation

`Descriptor` + the registry + `authz` + `projection` + `refusal` + `audit` form the
foundation. Foundation-owned, identical for every capability: audience verification,
grant intersection, egress gating, readiness resolution, projection encoding, the
seven-token vocabulary, the four-field envelope, the `agent.Outcome` → `isError` mapping,
timeout application, and the audit row. A tool author writes a `Handler` and a `Descriptor`
row; the policies of §8.1 (P-PROJ … P-PULL) are applied by the foundation, not re-asserted
per tool.

## Concrete Implementations

| Capability | Backing domain service | Notes |
|---|---|---|
| `context.get_daily_brief`, `context.get_active_topics` | synthesis / lifecycle services | default-on, local, no data scope; **withheld from source-restricted credentials (§11.2, F-109-AUD-03)** |
| `context.get_server_context` | capability registry + authorizer (foundation) | default-on, local; pure function of `(manifest, credential, readiness)` — real per-credential state, never a constant |
| `memory.search`, `memory.get_artifact_projection` | `internal/retrieval/routing.Executor` (§6) | requires `DataScopeCorpus` (§4) |
| `person.get_context` | person/entity service | opt-in grant |
| `graph.get_neighbors`, `graph.get_topic` | knowledge-graph service | opt-in grant |
| `hospitality.get_guest_context` | hospitality projection | registered, `Readiness.Available=false` |
| `memory.propose_capture` | `internal/assistant/confirm.Machine` (§8) | deferred toolset, designed now |

### Variation Axes

The foundation above is fixed; every concrete capability differs from every other along
these six axes and **only** these six. A new capability is added by choosing a point on
each axis and writing a `Handler` + `Descriptor` row — never by extending the foundation.

- **Axis 1 — Toolset** — the grantable bundle a capability belongs to: `context`,
  `memory-read`, `person-context`, `graph-read`, `hospitality-read`, or the deferred
  `memory-write`. The toolset, not the tool, is the unit of operator grant and the unit of
  the gate-2 authorization decision (§5).
- **Axis 2 — Backing domain service** — routing executor vs graph service vs person service
  vs confirm machine. Each has a different call signature and a different provenance story.
- **Axis 3 — Authorization surface** — toolset grant only (`context`) vs toolset + data
  scope (`memory-read`) vs toolset + explicit operator grant (`graph-read`,
  `person-context`).
- **Axis 4 — Client egress class** — every capability declares its minimum class;
  `remote-inference` is a per-client grant, never a per-tool default (D1). This axis varies
  per **client**, not per tool, which is why it is enforced at gate 4 rather than baked
  into the descriptor.
- **Axis 5 — Retrieval strategy** — for capabilities that read the corpus, the strategy is
  chosen at request time by `routing.StrategySelection` (§6) rather than fixed by the
  descriptor, and the selection (`Strategy`, `Reason`, `FellBack`, `ContractKnown`,
  `TraceToken()`) is carried into the projection as the six provenance fields. Capabilities
  that do not read the corpus have no point on this axis.
- **Axis 6 — Side-effect posture and readiness** — read-only projection tools vs the
  propose/confirm write tool, which alone needs the `InputRequiredResult` round trip (§8);
  and always-available vs finding-blocked (`hospitality-read` under BUG-019-003), which
  changes discovery output without changing the manifest.

---

## 4. Resolution of UX-F-001 — the corpus grant

**The gap (restated).** D5 and §8.2 gate `memory-read` on "credential **+ corpus grant**",
and UC-109-003's preconditions repeat it. But §8.1's `Grant` primitive binds an `MCPClient`
to a `Toolset` and, separately, to an `EgressClass` — there is no third axis. Meanwhile D3
and §14's decoupling note state that spec 109 does not depend on spec 108, which is the
spec that owns `corpus:read`.

**Decision: (a) — MCP owns its own corpus-read grant, carried in its own credential.**

Concretely, §8.1's `Grant` primitive gains a third **kind**, not a second grant system:

```
GrantKind ∈ { toolset, egress-class, data-scope }
DataScope ∈ { corpus }          // exactly one member today
```

`memory-read`'s descriptors declare `RequiredData: [corpus]`. The MCP authorizer resolves
`§10`'s intersection with one added term:

```
effective_tools = tools(granted_toolsets)
                ∩ tools(credential_scope)
                ∩ tools(granted_data_scopes)
                ∩ tools(allowed_egress_classes(client))
```

**Why (a) and not (b) — four reasons, each sufficient.**

1. **D3 is not survivable under (b).** Spec 108's `corpus:read` is a scope claim on the
   **legacy first-party bearer**, evaluated by `auth.RequireScope` inside
   `internal/api/router.go`. For MCP to consume it, MCP would have to read authorization
   state out of a credential model whose issuance path it does not own — which is the
   substance, if not the letter, of "MCP servers MUST NOT accept any tokens that were not
   explicitly issued for the MCP server."
2. **Expressiveness mismatch that cannot be patched.** Spec 108's grant mechanism is a
   **token rotation** per principal (F-108-GRANT-MECHANISM-01). MCP grants are **per
   client** — that is the entire shape of §8.1's `Grant` and of D1's per-client egress
   model. One operator will run several MCP clients under one identity; a principal-level
   grant cannot express "client A may read the corpus, client B may not". Option (b) does
   not merely couple the specs, it loses a distinction the product requires.
3. **(b) imports a rollout stage into a security boundary.** Spec 108 ships OBSERVE →
   ENFORCE behind a fail-loud stage flag; under OBSERVE, `corpus:read` is evaluated but
   **not enforced**. An MCP client consuming that grant would read the entire corpus with
   no grant at all for the whole observation window — a silent hole created purely by
   reuse. D3's stated payoff is that MCP is "secure-by-construction on day one"; (b)
   forfeits it.
4. **Blast radius is wrong under (b).** Revoking corpus access from one misbehaving MCP
   client would require rotating the operator's principal token, simultaneously breaking
   the PWA, the browser extension, and the Telegram bridge (spec 108 design §5). Under (a),
   revocation is a single MCP registry row and is effective on the client's next request.

**Rejected alternative, recorded:** folding the corpus grant *into* the `memory-read`
toolset grant (i.e. declaring D5's "+ corpus grant" redundant). Rejected because it
silently deletes a gate the spec states twice, and because a future second data scope
(e.g. attachments, photos) would then have no axis to attach to — the model would have to
be widened later under pressure rather than now under design.

**Consequence for OF-2.** OF-2's observable outcomes change in exactly two places, and this
is the operator-visible cost of (a):

- **OF-2 step 1 is no longer sufficient for `memory-read`.** Granting the toolset to a
  client that lacks the `corpus` data-scope grant records the toolset grant, and the
  client's next `tools/list` **still omits** `memory.*`. The operator surface must therefore
  show the *effective* result, not the grant they just made — otherwise the operator gets
  the same "I granted it and nothing happened" confusion that OF-2 step 2 already handles
  for `hospitality-read`. OF-2 needs a `corpus` data-scope grant/revoke step alongside its
  toolset step.
- **OF-2 step 4's invariant is preserved but only conditionally.** "The operator's effective
  toolset list is identical to what the client's `tools/list` returns" holds **only if** the
  operator-side computation runs the same four-term intersection above, including the
  data-scope term. Computing it from toolset grants alone would break the invariant on
  day one.

This is recorded here as a design consequence and routed to `bubbles.plan` for the §9A.3
OF-2 amendment; **spec.md is not edited by this design** (mode `product-to-planning`;
`spec.md` is `bubbles.analyst`-owned, so amending it is that owner's call, not this design's).

**Refusal token emitted on a corpus denial: `unauthorized-toolset`.**

This is not a compromise, it is the required answer. R-109-UX1 closes the vocabulary at
seven tokens and forbids coining a new one at a call site; a new disposition is added by
amending §9A.1's table, which this design may not do. But more importantly, a *distinct*
client-visible corpus token would itself be an **existence oracle**: it would tell a client
"`memory.search` exists and you would be allowed it but for the corpus scope" — exactly what
R-109-UX12 forbids by requiring the withheld and the nonexistent responses to be
byte-identical. A client denied by data scope therefore experiences §9A.4 **Case A**
verbatim: tools omitted from `tools/list`, method-not-found on invocation, no envelope, no
challenge.

The granularity the operator needs is not lost — it lives in the ledger's separate
**`denial_reason`** column (§11), which distinguishes a missing toolset grant from a
missing `corpus` data scope without widening anything the client can observe. Honesty is
owed to the operator, not to the client (R-109-UX13).

---

## 5. Authorization & Egress Enforcement

**Credential verification is independent of `bearerAuthMiddleware` (D3).**
`internal/mcp/authz` exposes `Verify(*http.Request) (Credential, error)` and is wired only
into the `/mcp` mount. It never calls `bearerAuthMiddleware`, never reads a session, and
never consults connection state (SCN-109-011).

**The audience predicate is positive, and that is load-bearing.** The check is
`cred.Audience == mcpAudience` — a required equality, **not** a negative filter such as
`aud != "legacy"`. A token from today's `IssueToken` carries **no** `aud` at all
(F-109-004), so it satisfies every negative filter and fails only a positive one. Fail-closed
is the only correct default for an external boundary, and §9's T1 is written specifically to
kill the negative-form implementation. Wiring `Audience` into `IssueToken` and verifying it
at `/mcp` is a conformance blocker in scope for this feature (§10, F-109-004).

**Gate order — fixed, and the order is itself a security property:**

| # | Gate | Failure disposition | Client sees |
|---|---|---|---|
| 1 | Audience + signature | HTTP rejection + `WWW-Authenticate` | challenge; no tool executes (SCN-109-002) |
| 2 | Toolset ∩ credential scope ∩ data scope (§4) | `unauthorized-toolset` | tool absent from list; method-not-found on invoke; **no envelope** |
| 3 | Readiness | `capability-unavailable` | identical to gate 2 (Case B ≡ Case A for the client) |
| 4 | Egress class | `unauthorized-egress-class` | HTTP 200 tool result `isError=true` with §9A.2 envelope, plus one-scope `WWW-Authenticate` header (`mcp:egress-remote-inference`) |
| 5 | Dispatch to handler | `execution-failed` / `degraded-fallback` | §12 mapping |

**Why egress is gate 4 and not gate 2.** Gate 4 is the only gate that produces a
client-visible envelope, because §9A.2's table permits an envelope only when the tool is
*legitimately visible to this credential* and denied on a later gate. If egress ran before
the toolset/data-scope gate, a client with no `memory-read` grant at all could receive an
`unauthorized-egress-class` envelope naming `memory.search` — leaking the tool's existence
and violating R-109-UX12. Gates 2 and 3 must therefore fully precede gate 4.

**Why egress is checked before dispatch and before any read.** A denied `remote-inference`
client must cause **zero** corpus retrieval; the denial cannot be a post-filter over results
that were already materialized. §9's T6 asserts this with a counting executor, not by
inspecting the response.

**Egress semantics.** Each `MCPClient` carries an operator-declared `inference_locality`.
`remote-inference` is denied unless a per-client grant exists; when granted, every
invocation writes a remote-egress row and increments
`smackerel_mcp_remote_egress_total` (D1, SCN-109-005/006). Smackerel **cannot verify** the
declaration — the control is administrative and auditable, not cryptographic, and every
document that mentions it must say exactly that (D1, §15).

**`tools/list` filtering.**

```go
func List(cred Credential, now time.Time) []Descriptor   // pure in (manifest, cred, readiness)
```

- **Per-request inputs are the credential presented on this request and the registry rows
  current at this request (§10.2).** Reconciled 2027-01-01: this bullet originally said the
  credential was the *only* input, which made grants claims-borne and revocation impossible
  before token expiry, contradicting §4 ("a single MCP registry row … effective on the client's
  next request"). The registry read is not connection state: nothing is cached across requests.
  The MCP specification permits
  the tool list to vary by *authorization*; it does not permit it to vary by *connection*.
  The filter therefore reads the credential presented on **this** request and the registry
  rows at **this** request, and nothing else: no session, no connection struct, no
  per-connection or per-process cache, no `initialize`-time snapshot.
  This is also what makes revocation effective on the next request with no reconnect and no
  server push (OF-2 step 3, OF-5 step 2, D4 P-PULL).
- **Determinism.** The manifest is a slice, never a map — Go randomizes map iteration, so a
  `range` over a map is the natural implementation and the natural bug. Output is sorted by
  `(toolset ordinal, ToolID)` with a total order, and serialized from structs with fixed
  field order, so repeated calls with the same credential are **byte-identical**
  (SCN-109-003, P-DETERMINISTIC).
- **Honest caveat.** `Readiness` is a function of *server* state, not of the credential. If
  BUG-019-003 were fixed and `hospitality-read` became available mid-process, the list
  would change for an unchanged credential. The invariant is byte-identity across repeated
  calls *at a given readiness state*; overclaiming absolute immutability would be false, so
  the test (§9 T2) pins readiness explicitly rather than asserting it can never move.

**Scope minimization (F-109-SC05-A resolution).** A gate-4 denial returns
`WWW-Authenticate` naming **only** the one missing scope. The catalog is never published in
any response (§10, R-109-UX14, SCN-109-010). Gates 2 and 3 return no challenge at all.

- **Governing invariant.** Existence non-disclosure (R-109-UX12) outranks step-up
  convenience. A toolset is either visible to the credential (gate 2 passed) or it is
  indistinguishable from a nonexistent name. A challenge naming `graph-read` sent to a
  `context`-only client would confirm that `graph-read` exists, that `graph.*` tools exist,
  and that granting it would unlock them — the exact oracle Case A forbids.
- **A `context`-only client calling a `graph-read` tool is Case A, not Case C.** It fails
  gate 2 and receives method-not-found with no challenge, no envelope, and bytes identical
  to a nonexistent name. A toolset grant is therefore **never** discoverable by challenge;
  it is obtained from the operator out of band, and the operator learns the reason from the
  ledger `denial_reason` column (§4, §9.1). SCN-109-010 as originally worded (a
  `context`-only client receiving a `graph-read` challenge) contradicts this and is
  superseded; see "Superseded Design Decisions" below.
- **The only Case C in the current catalog** is a client that holds the toolset (gate 2
  passed) and is `remote-inference` without the egress grant (gate 4). The single scope
  named is `scope="mcp:egress-remote-inference"` (`authz.ScopeEgressRemoteGrant`), rendered
  by `authz.StepUpChallenge` only for an `EgressDenied` decision. It is legitimately
  disclosable because the client already sees the tool and already declared its own
  locality. The scope is absent from every other response, and `graph-read`, `memory-read`,
  `person-context`, `corpus` and `hospitality-read` appear nowhere in the challenge or the
  body.
- **Carriage.** The gate-4 denial is a tool-execution error: HTTP 200, JSON-RPC result with
  `isError=true` carrying the §9A.2 four-field envelope, plus a `WWW-Authenticate:
  Bearer realm="smackerel-mcp", error="insufficient_scope", scope="..."` response header.
  This follows the design's own split in §12 and SCN-109-009: protocol failures are
  JSON-RPC errors, and a refusal of an existing, visible tool is a tool result with
  `isError=true`. Gate 1 remains the only HTTP-level rejection (401/403 + challenge, table
  above). Whether the MCP authorization specification instead requires an HTTP 403
  `insufficient_scope` for a scope-deficient tool call is **not stated anywhere in this
  repository**, so this design does not assert it either way; it is recorded as an open
  question below, and the 200-plus-header carriage is this design's choice, not a claim of
  spec conformance. Changing to 403 would drop the envelope body from a 403-only client
  path and require amending §9A.2 and §12, so it is not done without an operator decision.

---

## 6. Read Plane Over Spec 095

**The call.** `memory.search`'s handler is a thin adapter over the injected interface:

```go
Retrieve(ctx, intent.CompiledIntent, routing.RetrievalRequest)
    (routing.RetrievalResult, routing.StrategySelection, error)
```

Flow: natural-language `query` (P2 — vague in, precise out; no exact tags or dates
demanded) → intent compilation to `intent.CompiledIntent` → `RetrievalRequest` carrying the
allowed-source predicate (§7) and the limit → `Retrieve` → §9 projection mapping:

| Projection field | Source |
|---|---|
| `source_kind` | `RetrievalResult.RetrievedSource{Kind}` |
| `retrieval_strategy` | `StrategySelection.Strategy` |
| `retrieval_reason` | `StrategySelection.Reason` |
| `retrieval_fell_back` | `StrategySelection.FellBack` |
| `retrieval_contract_known` | `StrategySelection.ContractKnown` |
| `trace_token` | `StrategySelection.TraceToken()` |

**MCP is spec 095's first live consumer — stated, not hidden (F-109-002).**
`internal/retrieval/routing` is the right substrate (handler-free, injectable, an explicit
`StrategySelection` return), but its request-path integration is deferred as PKT-095-A /
PKT-095-B / PKT-095-C and its live end-to-end coverage is deferred as F-095-E2E-LIVE. This
design does **not** assume spec 095 was proven in production.

**Mitigation — three parts, all funded inside this feature (§18 item 6):**

1. **Own the seam; do not wait on the packets.** MCP depends on the `Executor` *interface*,
   and this feature ships its own concrete `cmd/core` wiring for the MCP path. PKT-095-A/B/C
   remain 095's work for 095's surfaces; if they land later they replace that wiring. They
   are explicitly **not** a prerequisite for 109, so 109 does not inherit 095's schedule.
2. **Fund the live coverage here.** An `e2e-api` test on the ephemeral stack (real Postgres,
   real retrieval path) exercises `Retrieve` end-to-end through `/mcp` (§9 T7). This
   discharges F-095-E2E-LIVE **for the MCP path specifically**; it is not a claim that 095
   is generally proven, and no document may state otherwise.
3. **Degrade honestly rather than hard-fail.** A fallback is `degraded-fallback` with
   `isError=false` (R-109-UX17, UC-109-004). A genuine `error` return is `execution-failed`
   with `isError=true` (R-109-UX19). The layer never renders an unknown routing state as an
   empty result set (R-109-UX20) — "no results found" over a provider error is a forbidden
   rendering.

**Rejected alternative.** Calling `internal/api/search.go`'s `SearchHandler` internally —
rejected on the three grounds in §1, of which F-109-006 (`SearchResult` carries no
`source_id`) is by itself disqualifying.

---

## 7. Projection Enforcement

The D2 invariant — `content_raw` is never returned over `/mcp`, in any toolset, at any
egress class — is enforced **structurally**. Developer discipline is not a control.

**Mechanism 1 (primary): a type that cannot express raw content.**

```go
package projection

type Artifact struct {                 // closed: exactly the §9 returned fields
    ArtifactID  string   `json:"artifact_id"`
    Kind        string   `json:"kind"`
    Title       string   `json:"title"`
    Summary     string   `json:"summary"`      // extraction output, never the body
    Entities    []Entity `json:"entities"`
    Topics      []Topic  `json:"topics"`
    // … lifecycle_state, created_at, observed_at, the six retrieval fields, deep_link
}

func FromRetrieved(r routing.RetrievedArtifact, sel routing.StrategySelection) Artifact
```

Four properties make it structural, not aspirational:

- **No open field.** No `map[string]any`, no `json.RawMessage`, no `any`, no `Extra`, no
  `json:",inline"`.
- **No embedding of a domain type.** The constructor reads *named* fields and assigns them.
  A field added to the domain artifact row tomorrow therefore cannot appear on the wire —
  the compiler does not carry it across, and no reflection copies it.
- **The constructor requires `StrategySelection`.** A memory-read projection literally
  cannot be built without provenance, which is what makes R-109-UX15's "mandatory and
  non-omittable" true rather than reviewed.
- **`external_ref` is not a field.** It is absent from the type, so a reconstructed or
  guessed external reference is not merely forbidden by policy — there is nowhere to put it
  (§9 external-reference honesty rule, F-109-001).

Emitting raw content therefore requires **adding a field to this type**: a visible,
reviewable, test-breaking change (§9 T4 asserts field-set equality in both directions), not
an accident in a handler.

**Mechanism 2: one typed wire path.** Memory-read handler signatures return
`[]projection.Artifact`, and `transport` marshals that type — `Result.Content` for
memory-read is typed, not `any`. A handler cannot physically return a domain row.

**Where `resource_link` is emitted (spec §9B).** A resource link is a **sibling content
entry** to the typed payload, never a Projection field, so mechanism 1's closed type is
untouched. The emission path is deliberately narrow:

1. `internal/mcp/projection` owns the **only** URI constructor —
   `func ResourceURI(kind ResourceKind, id OpaqueID) string`. Its `id` parameter type is
   `OpaqueID`, a newtype over the internal surrogate key, so a display name, an email
   address, a meeting title, or a raw external identifier is a **compile error**, not a
   review finding. That is the same structural stance mechanism 1 takes for `content_raw`:
   the constraint is in the type, and R-109-RES3 is therefore enforced rather than
   remembered. `ResourceKind` is a closed enum over exactly the five R-109-RES2 templates,
   so an unlisted URI shape has no way to be built.
2. `FromRetrieved` fills the Projection and, from the **same** already-opaque
   `ArtifactID` it just assigned, derives the link. No second lookup, no join back to a
   domain row — nothing PII-bearing is ever in scope at the point the URI is built.
3. `internal/mcp/transport` appends those links to the tool result beside the typed
   `[]projection.Artifact`. It **registers no `resources/list` handler** and advertises no
   resource-listing capability during `initialize` (§9B.2), so the enumeration oracle is
   absent by construction rather than denied at request time.
4. Following a link re-enters `tools/call` through all five §5 gates. A link is a pointer,
   never a bypass, and it never dereferences to raw content — the thing it resolves to is
   the same `projection.Artifact` mechanism 1 already closed.

This is why resource links **strengthen** P-PROJ instead of straining it: returning a
reference is what removes the pressure to inline a body in the first place.

**Mechanism 3 (detector, not control): the marshal-time guard.** A guard scans the
serialized payload for a `content_raw` key and increments
`smackerel_mcp_projection_raw_content_blocked_total` (§11), which **MUST always be 0**;
non-zero is a P0. This exists to detect a breach of mechanism 1, not to substitute for it.
If it ever fires, the correct response is to fix the type, not to rely on the guard.

**Source-level egress filter — SQL, never a post-filter.**

Two independent reasons, per §9 and F-109-006:

1. **It is not expressible as a post-filter today.** `internal/api/search.go`'s
   `SearchFilters` has no `source_id` and `SearchResult` does not carry one, so there is
   nothing to filter on after the fact.
2. **A post-filter would still be wrong even after adding `source_id`.** Filtering after
   ranking and after `LIMIT` silently shrinks a page, so a denied source leaks its existence
   through result counts and pagination shape — the same existence-oracle failure spec 108
   design §3 rules out for 403-vs-404.

Therefore the domain service backing `memory.search` accepts an allowed-source predicate and
applies it in the `WHERE` clause, **before** ranking and **before** `LIMIT`. §9 states this
explicitly as "a required capability of the service, not of the MCP layer"; this design
honors that boundary — `internal/mcp` passes the predicate, it does not implement the filter.

---

## 8. Write Plane (deferred toolset, designed now)

`memory-write` is off (D5) and ships later; the mapping is settled now so the deferral does
not become a redesign.

**Mapping onto the existing `internal/assistant/confirm.Machine`:**

| MCP | `confirm.Machine` |
|---|---|
| `tools/call memory.propose_capture` | `Propose(ctx, Proposal{UserID, Transport: "mcp", …}) → (confirm_ref, ExpiresAt)` |
| `InputRequiredResult` / `elicitation/create` carrying `requestState` | the round trip that carries `confirm_ref` back to the operator |
| client returns the operator's decision with the same `requestState` | `Confirm(ctx, userID, "mcp", confirm_ref)` or `Discard(…)` |
| no decision before `ExpiresAt` | `SweepTimeouts` discards; a later confirm fails honestly (SCN-109-014) |

`requestState` carries **only** the `confirm_ref`. The pending payload stays server-side —
the client is a courier for a decision, never a holder of the write. That also means a
compromised client cannot replay a payload, only a reference that single-flight has already
consumed.

**Consumed as a DOMAIN SERVICE; `transport="mcp"` is a keying discriminator — explicitly
NOT an assistant transport registration.**

- `transport` already exists as a discriminator on the single-flight key
  `(user_id, transport, confirm_ref)` (UC-109-006 postcondition). Using `"mcp"` gives MCP
  proposals their own namespace, so an MCP confirm can never collide with a Telegram or PWA
  confirm for the same user.
- Registering MCP as a fourth `TransportAdapter` is a §13 non-goal and would be actively
  harmful: a transport participates in assistant band routing and inherits
  `canonicalizeSuccessfulCaptureResponse`'s band-LOW capture-acknowledgement path. That is
  the "saved as an idea" response class R-109-UX21 forbids on **every** MCP surface, at
  every toolset, at every egress class. Consuming the state machine directly takes the
  lifecycle **without** the response-shaping layer, so the forbidden string is unreachable
  by construction rather than by rule.

**Single-flight gives lost-response-retry safety for free.** MCP is stateless Streamable
HTTP: a client that loses the response to a `Confirm` cannot know whether the write
committed, and its only recourse is to retry. Because `Confirm` is race-safe single-flight
on `(user_id, "mcp", confirm_ref)`, the retry observes the already-confirmed state and
returns the same disposition instead of double-writing. Consequences:

- `memory.propose_capture`'s `idempotentHint` is **true** despite `readOnlyHint` being
  false (§3) — the exact combination `SideEffectClass` cannot express.
- **No MCP-specific idempotency-key mechanism is needed.** Inventing one would be a second
  dedupe system layered over a working one.

**Audit.** Write-path invocations write the §9 MCP ledger row **and** additionally reuse
`confirm.Machine`'s existing audit writer, so propose / confirm / discard / timeout land on
the same trail as every other transport (§11). MCP forks the *invocation* ledger, never the
*write* trail — otherwise a write's history would depend on which client made it.

---

## 9. Audit & Test Design

### 9.1 The MCP audit record

Its own append-only table. One row per invocation, plus rows for grant and revocation
decisions (R-109-UX9, OF-3 step 3, OF-5 step 1).

| Field | Notes |
|---|---|
| `ts` | the ledger owns time; the §9A.2 envelope must not carry timestamps (R-109-UX6) |
| `client_id` | the `MCPClient` id; a re-issued identity is a **new** id (OF-5 step 4) |
| `toolset` | §8.2 bundle |
| `tool` | stable `ToolID` |
| `outcome` | the closed seven-token set of §9A.1 — no synonyms, no case variants (R-109-UX1) |
| `egress_class` | `local-inference` \| `remote-inference` — a separate column, never folded into `outcome` |
| `denial_reason` | nullable; carries the §4 corpus-vs-toolset granularity the client must not see |
| `trace_token` | matches the token the client received, so a bad answer resolves to a strategy selection (OF-4 step 5) |

**Why not `agent_traces`.** That table represents **scenario / LLM invocations** from the
assistant's band pipeline. An MCP path has no band, no scenario id, and no model call of its
own — it is a tool invocation against a domain service. Reusing it would (i) pollute
assistant analytics with non-assistant traffic, (ii) force the seven-token vocabulary into a
schema built around a different outcome enum, and (iii) make OF-4's question — *"did my
corpus ever go to a third-party model?"* — a join across unrelated semantics instead of one
filter on `egress_class`. R-109-UX10 requires the ledger to answer with a row set, not a
computed verdict; that only works if the rows are homogeneous.

**Refusal is never silent (R-109-UX23):** every disposition other than `authorized` writes a
row. A request that produced no row and no response is an incident.

### 9.2 Test design (all adversarial; every one fails against the naive implementation)

| # | Category | What it proves — and why it is not tautological |
|---|---|---|
| **T1** | `unit` | **Legacy bearer rejected at `/mcp`** (SCN-109-002). Fixture is a token from the real `IssueToken` path, which sets **no** `aud`. A negative-form check (`aud != …`) admits it; only the positive equality rejects it. The test fails against the negative-form implementation, which is the one a developer writes first. |
| **T2** | `unit` | **`tools/list` connection-invariance + deterministic order** (SCN-109-003). Same credential across repeated calls and across distinct connections → byte-identical JSON. Adversarial fixture: a manifest large enough that Go's randomized map iteration reorders it, so any `range`-over-map implementation fails. Readiness is pinned so the §5 caveat is not silently relied on. |
| **T3** | `integration` | **Grant-varied discovery with no existence leak** (R-109-UX12, SCN-109-003/010). Client A holds `context` only; B holds `context` + `memory-read` + `corpus`. A's list omits `memory.*`; A invoking `memory.search` returns a JSON-RPC method-not-found **byte-identical** to A invoking `totally.nonexistent`. Adversarial because the natural implementation returns a distinct "unauthorized" error, which passes a naive "A is denied" assertion and fails this one. |
| **T4** | `unit` | **Raw-content escape asserted on the projection TYPE.** Reflect over `projection.Artifact`: field set equals §9's closed list by **set equality in both directions**; no field is `map[string]any` / `json.RawMessage` / `any` / an embedded struct; no field named `content_raw`; no `external_ref`. Adversarial because it fails when someone *adds* a field — which no sample-response test can detect. |
| **T5** | `integration` | **Injection containment** (SCN-109-001, D2 reason 2). Seed an artifact whose `content_raw` is a prompt-injection payload carrying a rare marker. Query so it ranks first. Assert the marker appears nowhere in the response bytes and that `summary` / `title` are extraction outputs, not substrings of the body. |
| **T6** | `integration` | **Egress-class enforcement, gated before the read** (SCN-109-005/006). Declared-`remote` client with no grant → `unauthorized-egress-class`, §9A.2 envelope, zero projections, `smackerel_mcp_tool_denied_total` increments, **and a spy executor records zero `Retrieve` calls** — proving gate 4 precedes dispatch rather than filtering results. Then grant it: projection returns, exactly one `egress_class=remote-inference` row, and `smackerel_mcp_remote_egress_total` equals the ledger row count (OF-4 step 3). |
| **T7** | `e2e-api` | **Spec 095 honest degradation, live** (F-109-002 mitigation 2; F-095-E2E-LIVE discharge for this path). Real stack, real Postgres. Force a fallback: `retrieval_fell_back=true`, `retrieval_reason` non-empty, `isError=false`, `outcome=degraded-fallback`. Then force a routing error: `isError=true`, `outcome=execution-failed`, and the response is **not** an empty result set. Adversarial because "no results found" is the natural error rendering and passes a shape-only test (R-109-UX20). |
| **T8** | `e2e-api` | **Byte-level `content_raw` scan** across every enabled toolset under both egress classes; `smackerel_mcp_projection_raw_content_blocked_total == 0` (§2 Success Signal). Complements T4 — T4 guards the type, T8 guards the wire. |
| **T9** | `unit` | **`hospitality-read` honest unavailability** (SCN-109-012, F-109-001). Grant it: the grant is recorded, `tools/list` omits `hospitality.*`, invocation returns method-not-found, the **operator** surface reports `capability-unavailable` with the BUG-019-003 reason, and no projection carries `external_ref`. Adversarial because "present but returning an error" is the easy implementation and violates §12's never-present-but-fake rule. |
| **T10** | `unit` | **Failure honesty + closed vocabulary** (R-109-UX19/21, §12). Table across the full `agent.Outcome` map including the `OutcomeInputSchemaViolation` → JSON-RPC-error carve-out (SCN-109-009); plus a mechanical scan asserting `"saved as an idea"` and every §9A.1 banned word appear on no MCP surface. Mirrors the existing `internal/assistant/contracts/refusal_test.go` precedent. |
| **T11** | `unit` | **Write single-flight retry safety** (SCN-109-013/014). Propose → Confirm → Confirm again on the same `(user_id,"mcp",confirm_ref)`: exactly one write, identical disposition both times. Then a `SweepTimeouts`-discarded ref → `refused`, `isError=true`, no write. Adversarial because a non-single-flight implementation passes the first confirm and double-writes on the retry. |
| **T12** | `unit` | **Corpus data-scope gate** (§4). A client granted `memory-read` but **not** the `corpus` data scope experiences Case A exactly (omitted + method-not-found + no envelope), while the ledger row carries `outcome=unauthorized-toolset` with a `denial_reason` naming the corpus scope. Adversarial because the natural implementation either ignores the data scope entirely or emits a distinct client-visible token. |

**Test isolation.** Every live-category test (`integration`, `e2e-api`) runs on the ephemeral
test stack with disposable storage and emits telemetry tagged `env=test*` only — no writes to
prod monitoring, prod backup paths, or knb manifests (G115).

---

## 10. Operator Client, Credential And Grant Surface (Scope 08)

**Recorded 2027-01-01 by `bubbles.design`, closing D-08-1 … D-08-6 and adding D-08-7 and
OPD-109-FLAG-PROJECTION.** Every decision below is derived from a fact read in the repository
on that date (cited inline) and from four spec invariants: existence non-disclosure
(R-109-UX12), read-only server, no defaults in SST, append-only ledger, and per-request
revocation (§4, SCN-109-011). Nothing here edits `spec.md`.

### 10.0 Verified facts this section rests on

| Fact | Evidence |
|---|---|
| Highest migration on `origin/main` is `068_mcp_audit_ledger.sql`; the next number is **069**. | `git ls-tree origin/main internal/db/migrations/` at `1f5dce40`. |
| **Historical (superseded by §10.2; corrected by F-109-AUD-09):** before Scope 08, grants were claims-borne (`buildCredential` read `mcp:*` scope claims). Today the registry is the source of truth and the credential carries identity only. | `internal/mcp/authz/authz.go`, `internal/mcp/registry`; migration `069_mcp_client_registry.sql`. |
| `IssueAndPersistOptions` has **no** `Audience` field; `IssueOptions` does. `IssueAndPersistToken` writes `auth_tokens`, whose `user_id` is a **FK to `auth_users`**. | `internal/auth/issue.go`; `internal/db/migrations/033_auth_per_user_bearer.sql`. |
| `BearerStore.CountUsers` over `auth_users` gates the production bootstrap-token check. | `internal/auth/bearer_store.go` `CountUsers`; `cmd/core/wiring.go`. |
| The **first-party** middleware verifies with `auth.VerifyAndParse` and never inspects `parsed.Audience`; it does not look the subject up either. | `internal/api/router.go:1059` (and `internal/api/web_login.go:224`). |
| No production code mints a token carrying `aud`. | `grep Audience:` over `internal cmd` — only `internal/auth/verify.go` (parse) and test fixtures. |
| `audit.Writer.Record` increments `smackerel_mcp_remote_egress_total` for every `remote-inference` row whose outcome is `authorized`/`degraded-fallback`/`execution-failed`. | `internal/mcp/audit/audit.go` `emit`. |
| **Historical (superseded; corrected by F-109-AUD-09):** `initialize` originally wrote no ledger row. Today `initialize` is credentialed and writes an `authorized` row; locate it by the `initialize` handler in `internal/mcp/transport/transport.go` (the audit cited line 208 on 2027-01-02; do not pin line numbers). | `internal/mcp/transport/transport.go`. |
| `internal/mcp/importedge_test.go` `TestPackageTree_SixSubpackages` pins the sub-package set. | `internal/mcp/importedge_test.go`. |
| Operator CLIs are `smackerel-core <group>` subcommands reached through a `./smackerel.sh <group>` passthrough that `docker compose exec`s into the running core container. | `cmd/core/main.go:53`, `smackerel.sh` `auth)` case. |
| `config/smackerel.yaml` `mcp.knowledge_server` is the only runtime source of the flag; no code or script reads `config/feature-flags.*.yaml`. | `scripts/commands/config.sh:1976`; `grep feature-flags` over `scripts smackerel.sh cmd internal`. |

### 10.1 D-08-1 — Registry persistence (migration `069_mcp_client_registry.sql`)

Three tables. Same conventions as `068`: **no DB-side DEFAULT**, the writer supplies every
value including timestamps from an injected clock, closed vocabularies by `CHECK`, and a
trigger-enforced history property.

```sql
CREATE TABLE IF NOT EXISTS mcp_clients (
    client_id             TEXT        PRIMARY KEY,               -- 'mcpc_' || 32 hex (auth.GenerateTokenID)
    display_name          TEXT        NOT NULL CHECK (display_name <> ''),
    inference_locality    TEXT        NOT NULL,
    requested_toolsets    TEXT[]      NOT NULL,                  -- informational (OF-1 step 1); NEVER authorizes
    state                 TEXT        NOT NULL,
    registered_at         TIMESTAMPTZ NOT NULL,
    registered_by         TEXT        NOT NULL,
    credential_token_id   TEXT        UNIQUE,                    -- the PASETO jti; the binding
    credential_hash       TEXT        UNIQUE,                    -- auth.HashToken under auth.at_rest_hashing_key
    credential_issued_at  TIMESTAMPTZ,
    credential_expires_at TIMESTAMPTZ,
    revoked_at            TIMESTAMPTZ,
    revoked_by            TEXT,
    revocation_reason     TEXT,
    CONSTRAINT mcp_clients_locality_closed CHECK (inference_locality IN ('local-inference','remote-inference')),
    CONSTRAINT mcp_clients_state_closed    CHECK (state IN ('registered','credentialed','revoked')),
    CONSTRAINT mcp_clients_state_shape CHECK (
        (state = 'registered'   AND credential_token_id IS NULL AND credential_hash IS NULL
                                AND credential_issued_at IS NULL AND credential_expires_at IS NULL AND revoked_at IS NULL)
     OR (state = 'credentialed' AND credential_token_id IS NOT NULL AND credential_hash IS NOT NULL
                                AND credential_issued_at IS NOT NULL AND credential_expires_at IS NOT NULL AND revoked_at IS NULL)
     OR (state = 'revoked'      AND revoked_at IS NOT NULL AND revoked_by IS NOT NULL AND revocation_reason IS NOT NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS mcp_clients_live_name_idx ON mcp_clients (display_name) WHERE state <> 'revoked';

CREATE TABLE IF NOT EXISTS mcp_client_grants (
    grant_id    TEXT        PRIMARY KEY,                         -- auth.GenerateTokenID
    client_id   TEXT        NOT NULL REFERENCES mcp_clients(client_id),
    kind        TEXT        NOT NULL,
    value       TEXT        NOT NULL CHECK (value <> ''),
    granted_at  TIMESTAMPTZ NOT NULL,
    granted_by  TEXT        NOT NULL,
    revoked_at  TIMESTAMPTZ,
    revoked_by  TEXT,
    CONSTRAINT mcp_client_grants_kind_closed CHECK (kind IN ('toolset','data-scope','egress-class')),
    CONSTRAINT mcp_client_grants_value_shape CHECK (
        kind = 'toolset'
     OR (kind = 'data-scope'  AND value = 'corpus')
     OR (kind = 'egress-class' AND value = 'remote-inference')),
    CONSTRAINT mcp_client_grants_revoke_pair CHECK ((revoked_at IS NULL) = (revoked_by IS NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS mcp_client_grants_active_idx
    ON mcp_client_grants (client_id, kind, value) WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS mcp_client_sources (                  -- D-08-7
    client_id TEXT NOT NULL REFERENCES mcp_clients(client_id),
    source_id TEXT NOT NULL CHECK (source_id <> ''),
    added_at  TIMESTAMPTZ NOT NULL, added_by TEXT NOT NULL,
    removed_at TIMESTAMPTZ, removed_by TEXT,
    CONSTRAINT mcp_client_sources_remove_pair CHECK ((removed_at IS NULL) = (removed_by IS NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS mcp_client_sources_active_idx
    ON mcp_client_sources (client_id, source_id) WHERE removed_at IS NULL;
```

Rationale, each traceable to an invariant:

- **Toolset values are validated in Go against `capability.Toolsets`, not by `CHECK`.** The
  toolset set is a hand-maintained Go manifest that the deferred write plane (§8) will grow;
  a `CHECK` would force a migration per toolset. The two closed single-member kinds
  (`corpus`, `remote-inference`) are in SQL because they are part of the security model.
- **Lifecycle is stored as three values and derived as five (§10.7).** `granted` and `active`
  are display states computed from rows; storing them would put a **write on the `/mcp`
  request path** (first authorized request → `active`), violating the read-only server
  invariant for no authorization benefit.
- **One credential per client, for life** (columns on `mcp_clients`, no credentials table).
  OF-5 step 4 makes re-issue a *new* client id, so a separate table buys nothing and allows
  the wrong state (two live credentials for one client).
- **History is kept.** Revoked grants and sources stay as rows. Two triggers (style of `068`):
  `DELETE` on all three tables is rejected, and an `UPDATE` that moves `mcp_clients.state`
  *out of* `revoked` is rejected, so a revoked identity can never be resurrected (OF-5 step 4).
  The partial unique indexes make "one active grant per (client, kind, value)" a database
  fact, so a racing double-grant cannot produce two rows.
- `client_id` in `mcp_audit_ledger` stays a plain column (no FK): the ledger is append-only
  and must outlive and not depend on registry rows.

### 10.2 D-08-2 — Grant source of truth at request time: **the registry, per request**

**Decision.** Claims are identity only. Gate 1 keeps its two checks (signature/expiry/issuer,
then POSITIVE audience equality — unchanged), then adds **gate 1b: registry resolution**. The
authorizer reads grants, locality, revocation and the source allow-list from the registry on
every request, keyed by the verified token's `sub` (client id) and `jti` (token id).
`mcp:*` scope claims in a presented token are **ignored** (never parsed, never a grant).

**Why, from the spec's own invariants (and the conflict resolved).** Design §4 reason 4 and
spec OF-5 step 2 require "a single MCP registry row … effective on the client's next
request". A claims-authoritative model with a token deny-list can revoke a *whole token* but
cannot revoke or add *one grant* (the corpus data scope, `remote-inference`) without re-issuing
the token, and OF-2 step 5 requires exactly that ("revoking the data scope alone withdraws
`memory.*` while leaving every other granted toolset intact", next request, no reconnect). A
deny-list also leaves a second source of truth (token says granted, list says denied) whose
divergence is silent. The code (`buildCredential`) implemented the claims model; **the design
is right and the code is the conflict**. Design §5's "credential is the only input" sentence is
reconciled above; `authz.go`'s package comment and its "Every grant the authorizer reads is a
PASETO scope claim" block are **superseded** (§10.11), and SCN-109-011's wording "and nothing
else" is read as "no session and no connection state" (a registry row is neither).

**Contract (package `authz` declares it; `registry` implements it; `authz` never imports `registry`):**

```go
type ClientResolver interface {
    // One statement, one snapshot: the client row, its ACTIVE grants and its ACTIVE sources.
    Resolve(ctx context.Context, clientID, tokenID string) (ResolvedClient, error)
}
var (
    ErrClientNotActive     error // unknown client, state revoked, or jti != registered credential_token_id
    ErrRegistryUnavailable error // the lookup itself failed
)
// One constructor for the request path AND the operator view (D-08-6):
func NewCredential(c ResolvedClient, tokenID string) Credential
```

| Situation at `/mcp` | Result | Why |
|---|---|---|
| Valid signature + audience, client `credentialed`, `jti` matches | `Credential` built from registry rows | normal path |
| Unknown client id, `state=revoked`, or `jti` differs from the bound credential | HTTP 401 with the **same** challenge as "token did not verify"; `slog` reason `client-not-active`; no tool executes | no oracle distinguishing "never existed" from "revoked"; the holder of a once-valid token learns nothing extra |
| Registry read fails | HTTP 503, **no** challenge, no stale fallback; `slog` reason `registry-unavailable` | fail closed; a cached grant would reintroduce stale authority. No cache exists anywhere (an in-process cache with NATS invalidation is the same mechanism spec 044 needs a backstop for; it would make "next request" a probabilistic claim) |

Gate-1 rejections (including a revoked client) write **no ledger row**, exactly as bad-signature
and wrong-audience rejections do today (`transport.go` logs only, because `client_id` is
`NOT NULL` and an unverified subject must not be recorded). The revocation itself is a ledger
row (§10.6); OF-5 step 3's "what did the compromised credential reach" is answered by the rows
written *before* revocation. Attempts after revocation are visible in the structured log only.
This is a stated, accepted asymmetry, not an oversight.

**Cost.** One indexed single-statement read per `/mcp` request (PK lookup on `mcp_clients`,
index on `(client_id, kind, value)` for grants). `/mcp` is pull-only at agent rate, and the
guarantee is worth the round trip.

### 10.3 D-08-3 — Credential binding, show-once, re-issue

- **Binding.** The PASETO carries `sub = client_id`, `jti = credential_token_id`,
  `aud = mcp.audience`, **no `scope` claim**. The registry stores `credential_token_id` and
  `credential_hash`; gate 1b requires `jti` equality, so only the one issued credential
  resolves, even if another token for the same `sub` were ever signed.
- **MCP clients do not enter `auth_users` / `auth_tokens`.** The command mints with
  `auth.IssueToken` (which already supports `Audience`) plus `auth.GenerateTokenID` and
  `auth.HashToken`, **not** `auth.IssueAndPersistToken`. Reasons: that helper has no
  `Audience` field; `auth_tokens.user_id` is a FK to `auth_users`, so using it would enrol every
  MCP client as a first-party principal, polluting `auth list-users`, skewing
  `CountUsers`-gated production bootstrap, and putting MCP credentials in the first-party
  rotation and revocation flows. `internal/auth` is **not** modified for issuance, and
  `auth enroll|rotate` are untouched (change boundary holds).
- **Lifetime.** New SST key `mcp.credential_ttl_hours` (required, no code default, emitted
  `SMACKEREL_MCP_CREDENTIAL_TTL_HOURS` with `${VAR:?}`, parsed like the other `mcp.*` ints).
  Initial value **8760** (one year): revocation is instantaneous (§10.2), so a long TTL is safe;
  an expired credential requires a **new client** (same as re-issue). The value is operator
  configuration, not derivable from the repo; the owner may tighten it.
- **Show-once.** The wire token is written to **stdout only**, after the registry transaction
  committed. It is never logged (the command must not pass it to `slog`), never stored in
  clear (only `credential_hash`), and not reproducible. `issue` on a client that is not
  `registered` is refused (exit 1). If stdout is lost after commit the credential is lost: the
  operator revokes that client and registers a new one. `show`/`list` never print it.
- **Re-issue = new identity (OF-5 step 4).** `register` always mints a new `client_id`; there is
  no `re-issue` verb. A revoked id can never be credentialed or granted again (trigger +
  state guard). Grants are not copied; TP-08-01 asserts a fresh id has zero grants.
- **Security corollary — F-109-D3-REVERSE (new finding, blocks Scope 08).** D3 forbids MCP
  from accepting foreign tokens; the mirror is also required and is **not enforced today**:
  `bearerAuthMiddleware` (`router.go:1059`) and the web-login verifier (`web_login.go:224`)
  accept any token signed by the active key and never read `aud`. Until now no production
  token carried `aud`, so this was latent; Scope 08's `issue` command makes MCP-audience tokens
  real, and one presented to `/api/*` would authenticate as an unscoped first-party session
  (and pass while spec 108 runs in OBSERVE). **Decision:** first-party verification adds a
  positive allow-list `auth.FirstPartyAudienceAllowed(a) == a ∈ {"", AudienceAPIBearer,
  AudienceBrowserSession}`, applied at both call sites; any other audience is a 401 with the
  existing generic body. It is a closed positive set (no production code mints any other
  audience, verified above), not a negative `aud != "smackerel-mcp"` filter, so a future
  audience is denied by default. This is an additive change to `internal/api` and
  `internal/auth` and requires a Change Boundary amendment in `scopes.md`.

### 10.4 D-08-4 — Operator surface: CLI only

**Decision.** A `smackerel-core mcp …` subcommand group (file `cmd/core/cmd_mcp.go`), mirroring
`cmd_auth.go` (`loadAuthCLIConfig`, `openReplayPool`, `smackerel-cli@<host>` operator identity)
and reached by a new `mcp)` case in `smackerel.sh` that copies the `auth)` passthrough
(`require_docker`, `smackerel_generate_config`, `docker compose exec smackerel-core
smackerel-core mcp "$@"`, no flag rewriting). **No admin HTTP API in this spec.** Reasons:
the highest-consequence mutation in the product (`remote-inference`, D1) must not ride a
network surface whose own authentication and mutation-trust design (spec 044 admin handlers,
spec 116 exposure preconditions) is unfinished; the CLI's authority is host access plus the DB
credential already in the container, and the request path needs no push from it because it
reads the DB per request (§10.2). An admin API, if wanted, is a follow-up spec that calls the
same `internal/mcp/registry` service functions; nothing here precludes it.

| Command | Effect (each transactional; mutations also write a ledger row, §10.6) |
|---|---|
| `mcp client register --name N --locality {local-inference\|remote-inference} [--toolset T]…` | new `client_id`, state `registered`; prints id. No ledger row (grants nothing). |
| `mcp client issue <client_id>` | mints, persists hash, state → `credentialed`, prints credential **once**. No ledger row. |
| `mcp client revoke <client_id> --reason R` | state → `revoked`; ledger `operator.revoke-client`. Effective on the next request. |
| `mcp client list` / `mcp client show <client_id>` | registry view with derived state (§10.7). |
| `mcp client effective <client_id>` | the effective view (§10.8). |
| `mcp grant add <client_id> <toolset\|data-scope\|egress-class> <value> [--confirm-client-id ID]` | new active grant; ledger `operator.grant:<kind>:<value>`. |
| `mcp grant revoke <client_id> <kind> <value>` | sets `revoked_at`; ledger `operator.revoke:<kind>:<value>`. |
| `mcp source add\|remove <client_id> <source_id>` | D-08-7; ledger `operator.source-add\|source-remove:<id>`. |

Output: aligned text by default, `--json` for scripts and tests (so TP-08-06 never scrapes
text). Exit codes follow `cmd_auth.go`: `0` success (an already-active grant is a no-op reported
as success with a note), `1` command failure (including "no active grant to revoke"),
`2` invocation error, **`3` confirmation required** (state unchanged). Validation (unknown
toolset, revoked client, duplicate name among live clients) happens before any write. Grants
to a `revoked` client are refused.

Idempotence rule: a repeated `grant add` of an already-active grant, or a repeated
`revoke`, writes **no** second ledger row, so ledger rows equal operator decisions.

### 10.5 D-08-5 — `remote-inference` confirmation (R-109-UX8)

**Decision.** Confirmation is a typed-back client id, stateless and non-interactive:

1. `mcp grant add <cid> egress-class remote-inference` **without** `--confirm-client-id`
   prints the consequence in plain language — projections for this client will reach a hosted
   model; Smackerel **cannot verify** the client's declared locality (D1 is administrative and
   auditable, not cryptographic); revocation is forward-only and cannot recall projections
   already sent — plus the client's display name, declared locality, and the exact command to
   re-run. It exits `3`. **Nothing is persisted**, so abandonment is the default state and
   "unchanged" is trivially true, with no pending-confirmation state to expire or leak.
2. The grant is created only if `--confirm-client-id` is **byte-for-byte equal** to the
   positional `<cid>` **and** that id names an existing, non-revoked client. A mismatch, a
   different client's id, or a prefix is exit `2`, state unchanged, no ledger row.
3. The flag is honoured only for `egress-class remote-inference`. There is no `--yes`, no
   environment variable, no stdin prompt (a `docker compose exec` passthrough is not a
   reliable TTY), and no wildcard or "all clients" form (R-109-UX8: never a default, never
   inherited, never a train flag).
4. Success writes the grant and the ledger row **in one transaction**:
   `client_id=<cid>`, `egress_class=remote-inference`, `outcome=authorized`,
   `tool=operator.grant:egress-class:remote-inference` (OF-3 step 3).
5. Revoking needs no confirmation (it moves toward safety) and writes its own row.

### 10.6 Ledger encoding of operator decisions (R-109-UX9, OF-3 step 3/6, OF-5 step 1)

The ledger keeps exactly its eight columns and closed vocabularies; nothing in `068` changes.
Operator decisions reuse them:

| Column | Operator row |
|---|---|
| `client_id` | the client acted on |
| `tool` | reserved prefix `operator.`: `operator.grant:<kind>:<value>`, `operator.revoke:<kind>:<value>`, `operator.revoke-client`, `operator.source-add:<id>`, `operator.source-remove:<id>`, `operator.source-remove-last:<id>` (§11.6: a removal that lifts the restriction) |
| `toolset` | the toolset id for `kind=toolset`, else `NULL` |
| `outcome` | `authorized` (the operator's action was authorized and executed; the seven-token set has no "revoked" and R-109-UX1 forbids adding one, so the verb lives in `tool`) |
| `egress_class` | for an `egress-class` grant/revoke: `remote-inference`; otherwise the client's declared `inference_locality` (the column is `NOT NULL`) |
| `denial_reason`, `trace_token` | `NULL` |

`tool` is never attacker-supplied: an invocation of a name outside the D5 inventory records
`tool = NULL` (`068` header), so no client can forge an `operator.*` row. An in-inventory name
is recorded as-is, including when the call is denied at gate 2 (for example a source-restricted
client calling a derived tool, §11.2): the name is a manifest constant, not client text.

**Counter parity (resolves a spec tension).** OF-3 step 3 requires the grant row to carry
`egress_class=remote-inference`, while OF-4 step 3 equates `smackerel_mcp_remote_egress_total`
with the count of `remote-inference` rows. They agree only if operator rows are excluded from
both sides. So: `audit.Writer` gains `RecordOperator(ctx, ex Execer, e OperatorEntry)` that
accepts a `pgx.Tx` (registry change and ledger row commit atomically — no grant without a row,
no row without a grant), validates the `operator.` prefix, and **does not** call `emit`'s
invocation or remote-egress counters. The OF-4 cross-check query is
`egress_class='remote-inference' AND (tool IS NULL OR tool NOT LIKE 'operator.%')`
(documented in `docs/Operations.md`); listing the operator rows is `tool LIKE 'operator.%'`. (`NULL`-safe: an unknown-name invocation records `tool = NULL` and must stay in the invocation set.)
`spec.md` OF-4 step 3 wording ("row count") should be tightened by `bubbles.analyst`; this
design does not edit it.

### 10.7 Lifecycle: stored vs derived

Stored `state ∈ {registered, credentialed, revoked}`. Display state (operator views only;
**never** consulted by authorization, which reads stored state and grant rows):

```
revoked      if stored == revoked
active       if credentialed AND EXISTS ledger row (client_id, outcome='authorized', tool IS NULL OR tool NOT LIKE 'operator.%')
granted      if credentialed AND >=1 active grant
credentialed if credentialed
registered   otherwise
```

Transitions are `registered → credentialed → revoked` and `registered → revoked` only
(`registry.Lifecycle` rejects all others; the trigger rejects leaving `revoked`).

### 10.8 D-08-6 — Effective view calls the authorizer

**Decision.** `mcp client effective` builds the client's `Credential` with the **same**
`authz.NewCredential(registry.Resolve(...))` the request path uses and runs **the same pure
authz functions** on the same manifest; it contains no set logic of its own. To make
"same function" structural rather than aspirational, `authz` is refactored so that
`visible` is composed of an exported `Gate2(d, c)` (toolset ∩ data scope) and a readiness
step, and a new pure `Effective(manifest, c) []EffectiveTool` reports per tool: gate 2 result
(with the `Decision.Operator` reason), and the gate-4 result via `Authorize`. `List` is
`Effective` filtered by gate 2 ∧ readiness; both call one `Gate2`.

**Gate 3 is not evaluated by the CLI.** Readiness is server state (§5 "Honest caveat"), and
the CLI process holds none of the wired services, so any readiness it computed would be
fiction. The view says so on its first line. The OF-2 step 6 invariant is therefore defined
exactly as §5 already defines tools/list invariance: **equality with the client's
`tools/list` at a pinned readiness state**, and TP-08-04 pins it, for every combination of
grants. Anything gate 3 additionally hides is in `smackerel_server_context`'s status list.

Output per client (after the registry header):

```
EFFECTIVE (gates 2 and 4; gate 3 readiness is server state and is not evaluated here)
  tool                       listed   invocation
  smackerel_server_context   yes      allowed
  memory.search              yes      refused: unauthorized-egress-class  (fix: grant add <cid> egress-class remote-inference --confirm-client-id <cid>)
INERT GRANTS (granted, but the client sees nothing from them)
  toolset memory-read        corpus data scope not granted               (fix: grant add <cid> data-scope corpus)
  toolset hospitality-read   exports no tools in this build              (BUG-019-003; Scope 06)
```

- Inert classification uses `Authorize(...).Operator` (already "corpus data scope not granted")
  for tools of a granted toolset that fail gate 2, and "exports no tools" when the manifest has
  zero descriptors for a granted toolset. The operator is told the truth the client must not
  be (R-109-UX13); the client side stays Case A byte-for-byte.
- A `hospitality-read` grant is recorded and reported inert until Scope 06 registers its
  descriptor; the BUG-019-003 **reason text** is Scope 06's (T9). Scope 08 must not invent it.

### 10.9 D-08-7 — Source allow-list (added; derived from existing behavior)

`authz.Credential.AllowedSources` (F-109-006, `mcp:source-*` claims) is a **narrowing** of the
corpus data scope and is consumed by `SourceFilter()` in the SQL seam. With claims no longer
authoritative it would be unreachable outside tests. It therefore moves to
`mcp_client_sources` (§10.1), set by `mcp source add|remove`, resolved per request with the
grants. Semantics are unchanged: **no active row = not source-restricted**; one or more =
only those sources. It is not a fourth `GrantKind` (it restricts, it does not grant), so the
closed `GrantKinds` set stays three. This is not an OF-1…OF-5 flow and the spec is silent on
an operator story; the owner may instead declare source restriction test-only and drop the
table, in which case `AllowedSources` must be deleted from `Credential` rather than left
settable by nothing.

### 10.10 OPD-109-FLAG-PROJECTION — decision

**Facts (§10.0):** `mcp.knowledge_server` is the only runtime source; `config generate` does
not read `config/feature-flags.<train>.yaml`; the spec 108 precedent *documented* "the bundle
is the operator's per-train source; `config generate` compiles it into the env file"
(`specs/108…/design.md` §4) but the shipped generator reads only SST, and 108's flag is `false`
in both trains so the gap never showed. `release-trains.yaml` maps `next → staging`, `mvp →
prod`, yet `config generate`'s environments are `dev`, `test`, `self-hosted` with **no
train→environment mapping**, and `self-hosted` is the single production-class seam for both.
Consequence today: a `next` promotion that the bundle says is default-ON boots with `/mcp`
unmounted, and no SST setting can differ between the `mvp` and `next` slots without editing
`smackerel.yaml` per deployment (defeating build-once-deploy-many, G081).

**Long-term correct option: (a) bundle authoritative, projected per train at bundle-emit time.**
Justification: the per-train difference **is** the bundle's purpose (release-train model, G081,
G111); two independently editable sources for one fact (bundle says ON, SST says OFF) is the
defect class the `no-defaults` policy exists to prevent; and (b) cannot express the `next`
default-ON intent at all without per-deployment edits. Shape of (a): `config generate --bundle
--train <id>` reads `flags_bundle` from `config/release-trains.yaml`; a declared mapping
`feature_flag_projection: {mcpKnowledgeServer: mcp.knowledge_server, corpusGrantEnforcement:
auth.corpus_grant_enforcement, …}` in `config/smackerel.yaml` names which SST keys a bundle
flag drives; in train mode the bundle value **replaces** the SST value for mapped keys, a
bundle flag with no mapping or a mapped key absent from SST is a generate-time failure, and
dev/test keep SST plus `environments.<env>` overrides (no train there). Precedence is stated,
not implied: bundle(train) > environment override > SST base.

**Why this is not decided unilaterally.** It changes a platform pipeline shared by specs 083,
085, 108 and 109, the `bubbles.train` cut/promote flow and the knb deploy adapter, and needs
facts not in this repository (whether a deploy consumes `--bundle` once per train or per
slot; whether `self-hosted` is to be split per train). That is a product/operator decision.

**Conservative default shipped now: (b) intent-only + parity guard (Scope 09).** No production
behavior changes; the intent/runtime gap is made **loud and bounded** instead of silent:

1. `internal/config/mcp_flag_bundle_contract_test.go` (pattern and helpers:
   `corpus_grant_flag_contract_test.go`, live files plus adversarial fixtures through the same
   validator) asserts, against the live `release-trains.yaml`, both bundles and
   `smackerel.yaml`: every train bundle declares `mcpKnowledgeServer`; exactly the spec's
   `releaseTrain` (`next`) is `true`; **the SST base value may be `true` only if every train's
   bundle is `true`** (so an edit can never switch `/mcp` on in `mvp` by way of the shared SST
   key, the dangerous direction); and the known divergence (`next` bundle `true`, SST base
   `false`) is asserted as an **explicitly recorded, named state** referencing this decision,
   so it cannot drift unnoticed in either direction.
2. A truth-pin: the same test asserts `scripts/commands/config.sh` and `smackerel.sh` contain no
   code reference to `feature-flags.` other than comments. When projection (a) lands, this
   assertion fails by design and the guard is replaced by the projection's own test (a `next`
   render sets `SMACKEREL_MCP_KNOWLEDGE_SERVER=true`; an `mvp` render sets `false`).
3. `docs/Operations.md` states, without hedging, that the `next` bundle is intent only and that
   mounting `/mcp` in a deployed slot currently requires the `mcp.knowledge_server` SST change
   plus regenerate and redeploy, and the release evidence for a `next` promote must include a
   `/mcp` reachability check.

**Owner decision requested (recorded as data, not blocking Scope 08): OD-109-OWNER-1.**
Authorize option (a) platform-wide (all four flags), and state how a train maps to a deploy
bundle (per-train bundle emission vs per-slot). Owner of the implementation if authorized:
`bubbles.devops` (`config.sh`, release-train plumbing) with `bubbles.train`. Until decided,
Scope 09 stands as the shipped state.

### 10.11 Superseded by this section, and consumer impact

- **Superseded (D-08-2):** `authz.go` package comment ("authorizes every request from the
  credential presented on THAT request and nothing else") and the claims-borne grant
  vocabulary block (`toolsetScopePrefix`, `dataScopePrefix`, `sourceScopePrefix`,
  `ScopeEgressRemoteGrant` as a *grant*, `ScopeLocalityRemote`) and `buildCredential`'s scope
  parsing. **`ScopeEgressRemoteGrant` is retained only as the one-scope step-up challenge
  string** (`StepUpChallenge`, Case C), which is a challenge name, not a grant carrier.
- **Superseded (§5):** "Per-request credential is the only authorization input".
- **Consumer impact the plan must sweep:** `internal/mcp/mcptest` (`Mint` with scope claims →
  registry-backed fixture; unit lanes use an in-memory `ClientResolver`, integration and e2e
  use Postgres, never a mock of the database); every Scope 01–05 test that mints scope
  claims; `authz.go:346` `docs/Operations.md — "Grant or revoke remote-inference"` (must resolve
  to the runbook heading Scope 08 writes); `internal/mcp/importedge_test.go`
  `TestPackageTree_SixSubpackages` and the §2 table (now seven sub-packages, `registry`);
  `transport.initialize` (must take the credential and write the `authorized` row OF-1 step 3
  requires; verified absent today); `docs/API.md`'s credential paragraph.

### 10.12 Residual risks (stated, not hidden)

- The declared `inference_locality` and the `remote-inference` confirmation remain
  administrative (D1); nothing in §10 makes them cryptographic.
- Host access to the container can edit registry rows directly in SQL; the ledger row is
  written by the CLI, not by a trigger, so a hand-edit leaves no row. Accepted: host access is
  the trust boundary of the CLI surface (`auth` has the same property). A database trigger that
  writes the ledger row from grant inserts/updates would close it, at the cost of moving the
  `client_id`/`egress_class` encoding into SQL; deferred, recorded here.
- A DB outage denies all `/mcp` traffic (fail closed by design, §10.2).

## 11. Audit-Round Decisions (F-109-AUD-02, -03, -07, -09, -10, -11, -13, -15)

**Recorded 2027-01-02 by `bubbles.design`** in response to the `bubbles.audit` final audit
(`report.md`, section "bubbles.audit final audit"). Decisions only; no code. Every decision is
derived from a spec invariant or from a fact read in the repository on that date. Values that
have no repo fact behind them are marked **PROPOSED (owner approval required)**; they are SST
keys with no code default (smackerel-no-defaults), so the implementation must not ship until
the owner has set them in `config/smackerel.yaml`.

### 11.0 Verified facts this section rests on

| Fact | Evidence |
|---|---|
| `recallIDsSQL` matches on `title % $1`, `ILIKE` over `title`, `summary` **and `content_raw`**, and a `to_tsvector` over `title`, `summary`, `content_raw`; the ORDER BY tier ranks a `content_raw` hit (1) above no hit (0). | `internal/mcpdomain/corpus.go:46-62`. |
| The closed `projection.Artifact` discloses `title`, `summary`, `entities`, `topics`, `kind`, `lifecycle_state`, `created_at`, `observed_at`, `source_kind`. It does not disclose `content_raw`. | `internal/mcp/projection/artifact.go:32-49`. |
| The source predicate is applied in SQL before ORDER BY/LIMIT for recall, record fetch, graph neighbours and topic artifacts. | `corpus.go`, `graph.go` `nodeSQL`/`topicArtifactsSQL`. |
| `topics.capture_count_30d`, `people.interaction_count` and `people.last_interaction` are stored, cross-source pre-aggregates with no `source_id`. `person.artifact_count` is computed over `edges` with no join to `artifacts`. | `migrations/001_initial_schema.sql:85-119`; `internal/mcpdomain/person.go:35-48`; `graph.go:71-76`. |
| The only data scope is `corpus`; `daily_brief`, `active_topics`, `person_context`, `graph_*` declare none. Only the two `memory.*` descriptors carry `RequiredData`. | `internal/mcp/capability/*.go` (`grep DataScope`). |
| `artifacts` has a title trigram GIN index (`idx_artifacts_title_trgm`) and no index on `summary` or on any `to_tsvector` expression. | `migrations/001_initial_schema.sql:67-76`; `grep` over all migrations. |
| No `mcp.*` key bounds the recall query length or the request rate; existing bounds are `max_request_bytes` 1048576, `tool_timeout_seconds` 10, `recall_limit` 10, `graph_limit` 25. The repo already uses per-user-per-minute limits (`rate_limit.retrieval.requests_per_minute: 30`, assistant HTTP `rate_limit_per_user_per_minute: 60`) and an explicit empty origin list (`cors_allowed_origins: []`). | `config/smackerel.yaml`. |
| `SupportedProtocolVersions = 2025-11-25, 2025-06-18, 2025-03-26`. The transport reads the body with `http.MaxBytesReader` and never inspects `Origin`. | `transport.go:30,131`. |
| The ledger outcome vocabulary is closed by a CHECK constraint (7 values); ledger has `client_id`, no `client_id` index. | `migrations/068_mcp_audit_ledger.sql`. |

### 11.1 F-109-AUD-02 — Recall matches only on fields the projection discloses

**Decision: `content_raw` is removed from the recall predicate and from the ORDER BY. The owner's
"ratify" option is rejected.**

**Oracle analysis (explicit, not asserted).** Define the recall oracle `O(S)` as the set, and the
order, of artifact ids a client receives for query `S` within its source filter. For one artifact
`a`, "a is in `O(S)`" discloses the truth value of the match predicate `P(a, S)`. That is one bit
about `a` per call; repeating with different `S` reads `a`'s content by substring search (binary
or prefix-extension probing; `%` and `_` are escaped, but plain characters are enough).

1. `P` depending on `content_raw` means the bit is a function of content the closed projection
   never emits. The projection protects the bytes of the response; the oracle is a second
   response channel whose content is the raw text. D2 is stated as absolute ("never returned ...
   not to a client the operator trusts"), so a channel that reproduces raw content at one bit per
   call is a D2 violation of the same kind as returning it, differing only in bandwidth.
2. The ORDER BY tier using `content_raw` is a second, independent oracle. Even if membership were
   forced to be raw-free, a tier of `1` for "raw contains S" changes the position of `a`, which
   discloses the same bit through ordering. Both must go.
3. The bandwidth argument does not rescue it. The adversary the spec names for D2 (injection
   containment, justification 2) is an agent driven by attacker-controlled corpus text; it is
   automated, cheap per call and bounded only by the rate limit added in §11.3 and the client's
   own budget. A rate limit reduces the rate of the leak; it does not make it disclose nothing.
4. **Permitted-predicate rule (the invariant to test).** The predicate `P` and the ordering key
   may reference only columns whose value is disclosed **in full** by the closed projection to
   the same client for every row the source filter lets it receive. Then "a is in `O(S)`"
   reveals nothing the client could not read from `a`'s projection, and the oracle adds no
   information. `title`, `summary`, and the entity/topic names inside the projection qualify;
   `content_raw`, `embedding`, `participants`, `source_ref` and every contact column do not.
5. Rows outside the source filter are excluded before the predicate is evaluated (already true:
   `source_id = ANY(...)` is in the WHERE). The predicate therefore cannot become an existence
   oracle for out-of-scope artifacts either.

**Resulting predicate (contract, not SQL to copy).** A row matches when `title % $1`, or `title`
or `summary` is `ILIKE` the escaped query, or `to_tsvector('simple', title || ' ' ||
COALESCE(summary,'')) @@ websearch_to_tsquery('simple', $1)`. The ORDER BY keeps the tiers
`title hit` (3), `summary hit` (2), `full-text hit` (1), then `similarity(title, $1) DESC,
created_at DESC, id ASC`; the `content_raw` tier is deleted. Entity/topic-name matching is
permitted by the rule but is **not** added (no requirement needs it; adding it is a later
product decision). A comment in the SQL constant may mention `content_raw` only to say it is
excluded; the guard test below strips comments before asserting.

**Accepted consequence.** Recall quality falls to the processed fields: an artifact whose
relevant words appear only in its raw body and not in its title or summary is not found by
`smackerel_recall`. This follows D2 and Constitution C3 ("processed, not raw"). It is recorded
as a product tradeoff, not a defect. The first-party search pipeline in `internal/api` is a
different surface with its own authorizer and is unchanged.

**Proof obligations (new Test Plan rows, Scope 03).**
- **TP-03-11 (integration, live DB, adversarial).** Seed artifact A with a canary token
  (`zq9-canary-7f3`) present only in `content_raw` (title and summary do not contain it, nor
  any 3-character substring of it that would be trivially common; use a token built from
  characters absent from the other fixtures). Seed control artifact B with the same token in
  `summary`. For credentials unrestricted and restricted-to-A's-source, call recall with: the
  full token, a 4-character infix, a prefix, the token with `%`/`_` wildcards, and
  websearch forms (`"zq9-canary-7f3"`, `zq9 -other`). Assert A is **never** returned, B is
  returned for the full token (so the test cannot pass on an empty corpus), and the response
  for A's token is byte-identical (modulo trace token) to the response for a token that exists
  nowhere.
- **TP-03-12 (integration, ordering oracle).** Two artifacts identical in title, summary,
  `created_at` differing only in whether `content_raw` contains the query; assert the order is
  exactly `(similarity, created_at DESC, id ASC)` and is identical when the `content_raw` values
  are swapped.
- **TP-03-13 (unit, static guard).** For every SQL string constant in `internal/mcpdomain`,
  after removing SQL and Go comments, the constants used by `Recall`/`Records`/graph/person
  paths must not reference `content_raw` outside a `SELECT` exclusion (there is none today).
  Fails if `content_raw` is re-added to any predicate. Existing `memory_test.go:203` is the
  starting point; it currently asserts the tier shape and must be rewritten, not relaxed.
- **Mutation (recorded by the implementer):** re-adding `OR content_raw ILIKE ...` must turn
  TP-03-11 and TP-03-13 red.
- **TP-03-14 (e2e-api).** The same canary over `/mcp` `tools/call smackerel_recall` returns an
  empty result with the no-match envelope, not an error and not a distinguishable shape.

### 11.2 F-109-AUD-03 — Derived and aggregate tools under a source restriction

**Reasoning.** F-109-006 established that a source restriction must be enforced in SQL because
a post-filter leaks existence through counts. The same argument applies to any aggregate that
spans sources: a client the operator narrowed to source S must not learn derived facts about
other sources. A pre-synthesized brief and pre-aggregated counter columns cannot be filtered
after the fact, and re-synthesizing per source is a new feature. Two populations must be
separated, because the spec ships the `context` toolset default-on with no data scope (§3,
§4 line "no data scope") and this design does not move that.

**Decisions.**

| Surface | Unrestricted credential (no active source rows) | Source-restricted credential |
|---|---|---|
| `smackerel_daily_brief` | **Ratified**: unchanged; default-on, no data scope. The brief is the product's processed digest, not raw content; the `corpus` grant gates artifact-level retrieval, not the product's own derived summary. | **Not offered**: the descriptor is removed from the credential's effective manifest (`tools/list`) and a call is refused exactly as a name in no manifest (identical -32601 bytes, no challenge). Ledger row: `tool` = the in-inventory derived-tool name, `toolset` = its toolset, `outcome=unauthorized-toolset` (see the ledger `tool` ruling below). |
| `smackerel_active_topics` | Ratified, as above. | Not offered, same mechanism. Topic names and `capture_count_30d` are cross-source. |
| `smackerel_person_context` `artifact_count` | Ratified (opt-in `person-context` grant is the gate; the count is the tool's purpose). | **Recomputed in SQL** over `edges` joined to `artifacts` with `source_id = ANY($allowed)`; never the unrestricted count. |
| `person_context` `interaction_count`, `last_interaction` | Ratified. | **Withheld**: returned as JSON `null` (pointer fields in the closed projection), not `0` and not a stale value, so the client is told the server does not know (R-109-UX20). The projection gains `aggregates_withheld: true`. |
| `smackerel_graph_topic` `capture_count_30d` | Ratified. | Withheld: `null` plus `aggregates_withheld: true`; the linked-artifact list is already source-filtered in SQL. |

**Mechanism (design-level).** A descriptor field `DerivedAcrossSources bool` (default `false`
in the typed struct, set `true` on the two context tools) is consumed by the same manifest
filter that already applies toolset and data-scope grants (§5); it composes with gate order
(audience, manifest, readiness, egress) and adds no ledger outcome (the seven-value CHECK is
untouched). No new gate number is introduced; it is a predicate inside gate 2. The projection
change for person/topic is the only wire-contract change and is additive (new nullable field
semantics); `docs/API.md` must say which fields are withheld for restricted credentials.

**Ruling: ledger `tool` for a restricted client calling a derived tool (closes OPD-109-LEDGER-TOOL-1).**
The row records the in-inventory tool name (`smackerel_daily_brief` or `smackerel_active_topics`),
its `toolset`, and `outcome=unauthorized-toolset`. The earlier text "tool NULL in the ledger" is
withdrawn: it contradicted §10.6, where `tool = NULL` is reserved for a name **outside the D5
inventory**, and a derived tool is inside it. The basis is what `tool = NULL` is for. NULL exists
because an out-of-inventory name is attacker-supplied text that must never reach the column (a
client could otherwise forge an `operator.*` value); an in-inventory name is a manifest constant
the client cannot choose freely, so recording it carries no forgery risk. Existence non-disclosure
(R-109-UX12) is a property of the **wire**, and the wire is unchanged: the response bytes stay
identical to an unknown name. The ledger is append-only and operator-only, and the operator needs
to see which tool a restricted client tried; a NULL would erase that and make the row
indistinguishable from a typo. The transport records the descriptor's tool and toolset for every
denial of an in-inventory name, so this is also the uniform behaviour. The counter-parity filter `tool IS NULL OR tool NOT LIKE 'operator.%'` (§10.6)
is unaffected. No code change: the implementation (`internal/mcp/authz/authz.go`,
`internal/mcp/transport/transport.go`) already records this. `TP-02-08` and SCN-109-031 are reworded by `bubbles.plan` to match.

**Accepted residual.** For an unrestricted client, derived aggregates span all sources. An
unrestricted credential is, by construction, authorized for the whole corpus, so no
restriction is crossed. A client with **no `corpus` grant** still receives the brief, topics,
and (with the opt-in grant) person/graph aggregates; this is the shipped product contract
(`context` default-on) and is recorded here as accepted, not silently assumed. If the owner
wants those tools gated on `corpus`, that is a spec change (D5 manifest) routed to
`bubbles.analyst`.

**Proof obligations.**
- **TP-02-08 (integration):** a credential restricted to source S (and another with the empty
  allow-list row case) sees neither brief nor topics in `tools/list`; a direct call is
  byte-identical to a call of a nonexistent tool name (modulo trace token); the ledger row records `outcome=unauthorized-toolset` with `tool` = the derived tool's in-inventory name and `toolset` populated, not NULL; the operator-side reason names the source-restriction axis.
- **TP-04-06 / TP-05-07 (integration, live DB):** two people/topics linked to artifacts in
  sources S and T; restricted-to-S `artifact_count` equals the S-linked count, never S+T;
  `interaction_count`/`last_interaction`/`capture_count_30d` are `null` with
  `aggregates_withheld: true`; the same call by an unrestricted credential returns the full
  values (so the test cannot pass by always withholding).
- **Mutation:** removing the source join from the `artifact_count` SQL must turn TP-04-06 red.

### 11.3 F-109-AUD-07 — Bounds, index support, rate limit

All numeric values below are **PROPOSED (owner approval required)**. The repo supplies the
mechanisms and comparable figures, not a policy for these keys; the implementation must read
them from the SST and fail loudly when absent (no code default, no `${VAR:-x}`).

| SST key (new, REQUIRED) | Proposed value | Basis in the repo | Enforcement |
|---|---|---|---|
| `mcp.recall_query_max_chars` | **256** | No repo fact fixes it. Recall queries are short free text ("that pricing video"); the only comparable caps are far larger (`assistant.http.max_text_chars` 4096, `max_request_bytes` 1 MiB) and exist for different purposes. 256 is the proposal, not a fact. | Counted in runes after trimming; the recall input schema's `maxLength` is **generated from this key**, not hard-coded; the handler re-checks and refuses with the existing invalid-arguments path (schema violation; no new ledger outcome). A query over the bound never reaches SQL. |
| `mcp.rate_limit_per_client_per_minute` | **30** | Mirrors `rate_limit.retrieval.requests_per_minute: 30`, the repo's existing figure for the same kind of read call. | Per `client_id`, counted after gate 1 (the client is known) and before body parsing and dispatch. In-process token bucket (core is one process; if it is ever scaled out, the bound becomes per-instance and this section must be revisited). Breach returns HTTP 429 with `Retry-After`, **no ledger row** (an unbounded refusal stream must not become an unbounded append-only write), a `slog.Warn` with client id, and a counter `smackerel_mcp_rate_limited_total` (no per-client label). |

**Ruling: oversize request body (closes OPD-109-OVERSIZE-STATUS-1).** A body larger than
`mcp.max_request_bytes` is answered with **HTTP 200 and JSON-RPC error `-32600` with a `null`
id**; no handler runs and no ledger row is written. HTTP 413 is not adopted. Basis, from this
design and the shipped code only: (1) the design's own split (§12, SCN-109-009, and the gate-4
carriage paragraph) is that HTTP-level rejection belongs to the authentication gate (gate 1:
401/403 with challenge); every protocol-level failure of the JSON-RPC exchange, including the
`-32700` parse error and the `-32600` invalid request that the transport already returns for a
malformed body, is a JSON-RPC error on HTTP 200. An oversize body is a body-level protocol
failure detected while reading the body, after gate 1, so it takes the same carriage. (2) The
one other non-gate-1 HTTP refusal, the 429 rate limit above, is a per-client admission decision
made before the body is read and carrying `Retry-After`; it is not a request-shape error, so it
does not set a precedent for 413. (3) No ledger row, same reason as the 429 (an unbounded
refusal stream must not become unbounded appends). The repository does not state what the MCP
specification requires for an oversize body, so this design does not assert it either way; the
ruling rests on the points above. Tests `TP-01-15`, `TP-01-16` and `docs/API.md` already assert
this shape and stay as is. Reopen only if the owner supplies a specific client-interop
requirement for 413.

Statement-level cost is bounded by three existing facts plus one addition: the
`tool_timeout_seconds` deadline (10, cooperative; the driver cancels the statement when the
context ends), `recall_limit` (10), `max_request_bytes`, and the new query-length cap. Because
removal of `content_raw` (§11.1) cuts the per-row work, the design also requires **index
support** so the remaining predicate is not a sequential scan: a migration (proposed number
**070**, next after `069`) adds `CREATE INDEX IF NOT EXISTS idx_artifacts_summary_trgm ON
artifacts USING gin (summary gin_trgm_ops)` and a GIN index on exactly the expression the
query uses, `to_tsvector('simple', title || ' ' || COALESCE(summary, ''))`. The index
expression and the query expression must be textually identical or the planner will not use the
index; TP-03-15 (integration, `EXPLAIN` on a seeded corpus large enough for the planner to
prefer the index, or with `enable_seqscan=off` to prove the index is usable) asserts the plan
contains a bitmap/index scan on those two indexes. Index creation takes a write lock in the
migration transaction, consistent with `001`'s own index creation; on a large corpus the
operator should run it in a maintenance window (recorded as a deploy note, not blocked on).
The same migration adds `mcp_audit_ledger_client_idx ON mcp_audit_ledger (client_id, ts DESC)`
(§11.4).

**Proof obligations.** TP-01-09 (integration: oversize `query` refused, handler and SQL not
invoked, proven by a counting fake), TP-01-10 (integration: the 31st call in a minute for one
client gets 429 and a different client is unaffected; the bound is read from the test SST
value, not a literal), TP-03-15 (plan). The config-generation test must fail when either key
is missing.

### 11.4 F-109-AUD-09, -10, -11, -13, -15

**AUD-09 (stale design rows). Fixed in this revision.** The two premises-table rows in §10.0
are now labeled Historical with the current truth and no pinned line numbers.

**AUD-10 (trigger-only append-only enforcement). Split decision.**
- *Decided, cheap, same mechanism:* migration 070 adds (a) the `mcp_audit_ledger (client_id, ts DESC)`
  index the operator query needs; (b) a `BEFORE TRUNCATE` rejection on the three registry
  tables; (c) a `BEFORE UPDATE` trigger on `mcp_client_grants` that rejects setting
  `revoked_at` from non-NULL back to NULL (revocation is terminal; a re-grant is a new row,
  consistent with §10.1 history-keeping). Tests: TP-08-08 (integration) asserts each rejection
  and that the legitimate revoke (NULL to non-NULL) and re-grant paths still work.
- *Accepted residual risk (owner may reopen):* the application role owns the tables and can
  `DISABLE TRIGGER` or `DROP TRIGGER`. Closing it needs a separate INSERT-only ledger-writer
  role, role provisioning in the deploy adapter, and a second connection pool; the repo
  holds no facts for a role model, so it is not designed here. Rationale: the trust boundary of
  the operator surface is host and database access (§10.12), a compromised core already holds
  the bearer-signing key and can mint credentials, so the marginal protection of a role split
  is small relative to its operational cost. Recorded in §10.12 terms.

**AUD-11 (gate-1 denials invisible). Decision: add a counter, no ledger row.** The ledger
stays a record of authenticated tool-call decisions (`client_id` is NOT NULL and an unverified
subject must not be recorded), and an unauthenticated flood must not be able to write
append-only rows. Add `smackerel_mcp_gate1_denied_total{reason}` with the closed reason set
already produced by `gate1Reason` (`missing`, `wrong-audience`, `client-not-active`, `invalid`,
`registry-unavailable`), plus `origin`; the existing `slog` line stays. `docs/Operations.md` OF-5 step 4 must
say a refused revoked client is observed on this counter and in the log, not in the ledger.
Proof: TP-01-11 (unit/integration) asserts one increment per reason and zero ledger rows.

**AUD-13 (ambiguous person name). Decision: the server says it does not know which.** The
name path queries `LIMIT 2` (`ORDER BY p.id`); two matches produce a typed result
`status: "ambiguous"` with `candidates` (`person_id`, `display_name`, `organization`), capped
by the existing `mcp.graph_limit`, and **no** person data beyond those three fields. The id
path cannot be ambiguous (primary key). The client retries by `person_id`. `not-found` and
`found` are unchanged; ambiguity is a tool result, not a new ledger outcome. TP-04-07
(integration): two people with the same name differing in case; the name lookup returns
`ambiguous` with both ids, never silently the lowest id; a unique name still returns `found`.

**AUD-15 (transport conformance). Split decision.**
- *Origin:* decided. If a request carries an `Origin` header it is rejected with HTTP 403
  (before gate 1, no body detail, counted under `smackerel_mcp_gate1_denied_total{reason="origin"}`)
  unless it is in the new REQUIRED SST list `mcp.allowed_origins`, **PROPOSED `[]`** (matches
  the repo's `cors_allowed_origins: []` convention; every local agent client is non-browser
  and sends no `Origin`). Rationale: DNS rebinding requires a browser-originated request, which
  always carries `Origin`; this closes it independent of the bearer. TP-01-12 (integration):
  request with `Origin: http://evil.example` refused before credential work; request with no
  `Origin` unaffected; a listed origin is accepted.
- *JSON-RPC batch arrays:* **accepted residual**. The negotiated versions include `2025-06-18`
  and `2025-11-25`, which (per the MCP changelog, to be re-verified by the owner) removed
  batching, and `2025-03-26` allows it; the server is pull-only and stateless per request
  (D4), so a client that needs batching can send sequential requests. The -32700 reply to an
  array is a documented limitation, not a security gap; `docs/API.md` must state it (routed to
  `bubbles.docs`).

### 11.5 Residual risks added by this round

- Recall quality is bounded by processed fields (§11.1); accepted product tradeoff.
- Unrestricted and no-`corpus` clients receive cross-source derived aggregates (§11.2); accepted
  as the shipped contract, owner may convert to a spec change.
- Application role can disable or drop ledger/registry triggers (§11.4 AUD-10); accepted.
- The rate limiter is per-process (§11.3); revisit if core is scaled horizontally.
- Proposed SST values (256, 30, `[]`) are not owner-approved; implementation is gated on the
  owner setting them.
- Attribute-level provenance of a visible person or topic is not modelled (§11.7, D-AUD2-07-5); accepted.
- Lifting a client's last source is a confirmed, audited widening (§11.6), not a prohibition.

### 11.6 F-109-AUD2-06 — Removing a client's last source (decided 2027-01-02, `bubbles.design`)

**Verified facts (read in the repository on this date).**

| Fact | Evidence |
|---|---|
| Source restriction is not stored as a flag. It is derived: `SourceRestricted() = len(AllowedSources) > 0`; `SourceFilter()` returns `Restrict:false` for an empty list. | `internal/mcp/authz/authz.go:123,131` |
| The allow-list is the set of `mcp_client_sources` rows with `removed_at IS NULL`. `mcp_clients` has no restriction column, so "restricted to nothing" is not representable. | §10.1 DDL; `registry.go` `SourceAdd`/`SourceRemove` |
| `SourceRemove` locks the client row (`getClient(..., true)`), soft-deletes the row and writes ledger `tool = operator.source-remove:<id>`. It does not count the remaining active rows. | `registry.go:669-696` |
| The CLI prints `source <id> removed from the allow-list of <client>` and exits 0; `client` views print an empty list as `none` (`joinOrNone`). | `opcli.go:735`, `opcli.go:262,265-270` |
| The repo already has a typed-back confirmation for a change whose consequence widens access: `grant add ... egress-class remote-inference` needs `--confirm-client-id`, returns `ConfirmationRequiredError`, exit code `ExitConfirmation` (3), a `confirmation_required` JSON shape, and a mismatch is `ErrConfirmationMismatch` (usage exit). | `registry.go:37-43,555-562`, `opcli.go:36,638-660` |
| `tool` in the ledger has no CHECK on its value (the `operator.` prefix is a convention, §10.6). | `068_mcp_audit_ledger.sql` |
| `context` tools have no data scope (§11.2), so when a restriction lifts, `smackerel_daily_brief` and `smackerel_active_topics` reappear whether or not the client holds `corpus`. | §11.2 |

**Options weighed.**

1. *Ratify as is.* Rejected: the operator step named "remove" silently performs a widening, and the
   widening includes the two derived tools that §11.2 withholds from a restricted client. §10.9 fixed
   the semantics; it did not decide that the widening should be silent.
2. *Fail closed: an empty allow-list means "no sources".* Rejected. It contradicts §4 and §10.9 (a
   client with the `corpus` grant and no source rows is the normal, ratified unrestricted client, and
   every existing client is in that state), and it needs a tri-state (a `source_restricted` column plus a
   backfill that guesses, for each existing client with zero rows, whether it was meant to be
   restricted). The facts give no way to make that guess.
3. *Refuse removal of the last source outright.* Rejected as the only control: it strands an operator
   who legitimately wants to lift the restriction, and the "restricted to nothing" state it protects is
   already expressible by `grant revoke <client> data-scope corpus` (or `client revoke`).
4. *Explicit confirmation before a removal that widens (chosen).* Reuses the shipped pattern, needs no
   schema change, keeps §10.9 semantics, and makes the widening a deliberate, audited act.

**Decision.**

- **D-AUD2-06-1 (semantics ratified, unchanged).** No active source row means unrestricted. The empty
  list is never "deny all". The only way to take a client's access to nothing is to revoke its
  `corpus` data scope or revoke the client; the CLI text says so.
- **D-AUD2-06-2 (guard in the registry service, not only in the CLI).** `registry.Store.SourceRemove`
  gains `ConfirmClientID string`. Inside the existing transaction, after the client row is locked, it
  counts the client's active source rows. If the removal would leave zero **and** the client is not
  `revoked`, then: empty `ConfirmClientID` returns a new `*SourceScopeWideningError{Client, Remaining:0,
  Source}` with nothing written; `ConfirmClientID != clientID` returns the existing
  `ErrConfirmationMismatch`; an equal value proceeds. Removing a non-last source, or the last source of a
  revoked client (it cannot pass gate 1), needs no confirmation. The count and the update share the
  client-row lock, so two concurrent removals cannot both pass the check as "not last".
- **D-AUD2-06-3 (CLI contract).** `source remove <client-id> <source-id> [--confirm-client-id ID] [--json]`.
  A guarded removal without confirmation writes nothing, prints the consequence, and exits
  `ExitConfirmation` (3). The consequence text states: the client reads the whole corpus if it holds
  the `corpus` grant; `smackerel_daily_brief` and `smackerel_active_topics` become visible regardless of
  `corpus`; people and topics become visible without provenance filtering; nothing was changed; the
  exact re-run command with `--confirm-client-id <id>`; and the alternative "to take access to nothing,
  revoke the corpus data scope". JSON mode emits `{"confirmation_required":true,"change":"source-scope-widening",
  "client_id":..., "source_id":..., "rerun":"..."}`. `--confirm-client-id` on `source add`, or on a removal that is not lifting the restriction, is a usage error
  (`--confirm-client-id applies only to a removal that would lift the restriction`), matching the `grant add`
  rule at `opcli.go:645`.
  A confirmed removal prints `source <id> removed; <client> is now UNRESTRICTED (all sources)`; JSON gains
  `"now_unrestricted": true`.
- **D-AUD2-06-4 (truthful display).** Everywhere the CLI renders an empty allow-list (`client show`,
  `client list`, `client effective`) it prints `all sources (unrestricted)`,
  not `none`; JSON keeps `sources: []` and adds `"source_scope": "unrestricted" | "restricted"`.
  `none` reads as "no access", which is the opposite of the semantics.
- **D-AUD2-06-5 (ledger).** A confirmed lifting removal writes `tool = operator.source-remove-last:<id>`
  (not `operator.source-remove:<id>`), so OF-4 can filter widenings with one predicate. An unconfirmed
  refusal writes **no** row (nothing changed, same rule as the existing no-op grant add). No new outcome
  value, no migration, `tool` stays a free-text operator column; §10.6's `tool` list gains the value.
  The counter-parity filter `tool NOT LIKE 'operator.%'` is unaffected.
- **D-AUD2-06-6 (no data migration, no config).** No new table, column, trigger or SST key. Existing
  clients with zero rows stay unrestricted, as before. Rollback is code-only.

**Consequences the planner and implementer must carry.**

| Area | Required change |
|---|---|
| Requirements (`spec.md`, owner `bubbles.analyst`) | One requirement (proposed id R-109-UX24): "an operator action that lifts a client's source restriction is an explicit, confirmed, audited act; an empty allow-list is stated as unrestricted, never as none". The analyst, not design, adds it. |
| Scenarios (`bubbles.plan`) | SCN-109-040: removing the only source without confirmation changes nothing and tells the operator the consequence; SCN-109-041: the same with `--confirm-client-id` lifts the restriction, writes one `operator.source-remove-last` row, and `client effective` shows the derived tools. SCN-109-042: removing one of several sources needs no confirmation. |
| Scope 08 tests (`scopes.md`) | TP-08-14 (unit, `registry`): last-source removal returns `SourceScopeWideningError`, zero rows written, ledger count unchanged; mismatch returns `ErrConfirmationMismatch`. TP-08-15 (integration, live DB): confirmed removal lifts the restriction, exactly one `operator.source-remove-last:<id>` row, next request sees the whole corpus and the two derived tools; a non-last removal writes `operator.source-remove:<id>`; a revoked client is not guarded. TP-08-16 (integration, concurrency): two concurrent removals of the last two sources, neither confirmed, leave at least one active row or an error, never a silent widening. TP-08-17 (unit, `opcli`): exit code 3, text contains the consequence and the re-run command, JSON shape, `none` never printed for an empty list. Mutation: delete the count check, and TP-08-14 and TP-08-15 must go red. |
| Scope 08 DoD rows | One row each for D-AUD2-06-2 (guard in the service), -3 (CLI contract), -4 (display), -5 (ledger value), each with raw test output; one row that `docs/Operations.md`, `docs/API.md` and the OF-2 runbook state the guarded behaviour. |
| Docs (`bubbles.docs`) | Replace the two paragraphs that describe the silent widening (`docs/Operations.md` after the `source add` block; the `docs/API.md` bullet) with the guarded behaviour; add `operator.source-remove-last:<id>` to the OF-4 ledger vocabulary; update the command reference for `--confirm-client-id` on `source remove`. |
| Code (`bubbles.implement`) | `registry.SourceRemove` signature and error type; `opcli` `runSource`; `joinOrNone` call sites; the `Store` interface at `opcli.go:50`; the in-memory registry double `mcptest/memreg` so unit tests model the same rule. |
| Migration / config | None. |

### 11.7 F-109-AUD2-07 — People and topics under a source restriction (decided 2027-01-02, `bubbles.design`)

**Verified data model (read in the repository on this date).**

| Fact | Evidence |
|---|---|
| `people` and `topics` have **no `source_id`** and no other source column. `people` is unique on `name`; `topics` is unique on `name`. Both rows are shared across sources. | `internal/db/migrations/001_initial_schema.sql` (`people`, `topics`) |
| An entity's only link to a source is through `edges` rows whose `src_type = 'artifact'`: `artifact -> person` (`MENTIONS`, `internal/graph/linker.go:197`) and `artifact -> topic` (`BELONGS_TO`, `linker.go:266`, `connector/bookmarks/topics.go`). Artifacts carry `source_id`. `topic -> topic` (`CHILD_OF`) exists as well. | `linker.go`, `bookmarks/topics.go` |
| Every people/topic read in MCP goes through `personSQL`, `topicSQL`, and the topic and person arms of `nodeSQL`/`neighborsSQL`. None applies the source predicate to the entity itself; only the artifact arms and the counts do. | `internal/mcpdomain/person.go:40-58`, `graph.go:34-76` |
| The closed projection discloses a person's `person_id`, `display_name`, `organization` (and the ambiguous-candidate triple) and a topic's `name` and `state`. It does not disclose `email`, `phone`, `notes`, `follow_ups`, `interests`. | §11.4 AUD-13, `projection/person.go` |
| `edges` has indexes on `(src_type, src_id)` and `(dst_type, dst_id)`; `artifacts.id` is the primary key. | `001_initial_schema.sql:135-136` |

**The leak, stated precisely.** A restricted client can call `smackerel_person_context` or
`smackerel_graph_topic` with a name it guesses, or walk a `graph_neighbors` edge, and learn that a
person or topic exists and what its name, organization or state is, even when every artifact that
mentions it lives in a source the client may not read. That is an existence and name oracle over
out-of-scope sources, the same class as F-109-006 (which is why artifact rows are filtered in SQL), and
it also contradicts the wording of the restriction itself: "the client reads ONLY its allow-listed
sources" (`opcli.go:725`).

**Options weighed.**

1. *Accept and document.* Rejected as the long-term behavior. The provenance needed to scope is
   already in the model, so accepting is a choice to leak, not a forced one; it also leaves the
   ambiguity-candidate list and the neighbour walk disclosing out-of-scope names.
2. *Withhold people and topics from every restricted client (as §11.2 does for the derived tools).*
   Rejected. Unlike the brief, a person or topic **can** be scoped exactly, from edges to in-scope
   artifacts, so removing the tools would delete a working capability for no safety gain.
3. *Add `source_id` to `people` and `topics`.* Rejected. An entity is shared by design (one row per
   name, unique index) and is mentioned from many sources; a single column is wrong, a join table is a
   new pipeline-owned model and a backfill across a graph shared by other specs.
4. *Scope by provenance from existing edges (chosen).*

**Decision.**

- **D-AUD2-07-1 (visibility rule).** For a source-restricted credential, a person or topic is
  **visible** if and only if at least one edge `artifact -> person` (resp. `artifact -> topic`) links it to an
  artifact whose `source_id` is in the credential's allow-list. The rule is evaluated in SQL as an
  `EXISTS` over `edges` joined to `artifacts`, in the WHERE, before `LIMIT`, in every read path
  (person by id, person by name, the ambiguity probe, topic by id or name, the topic and person arms
  of the graph node lookup, and the topic/person rows of the neighbour walk). Unrestricted credentials
  are not filtered. The rule is direct provenance only; it is not transitive through `CHILD_OF`.
- **D-AUD2-07-2 (invisible equals absent).** An entity that fails the rule returns the same
  `not-found` result and bytes as an entity that does not exist (R-109-UX12), modulo trace token. It is
  never listed as a candidate, a neighbour or a node.
- **D-AUD2-07-3 (ambiguity is computed after scoping).** The `LIMIT 2` name probe runs over visible
  people only. Two people who share a name but only one is in scope return `found` for that one; the
  client never learns that an out-of-scope namesake exists. (Name uniqueness makes this rare:
  `idx_people_name_unique` is on `name`, and the case-insensitive match is the only source of
  ambiguity.)
- **D-AUD2-07-4 (fail closed on orphans).** A person or topic with no artifact edge at all (never
  linked, or linked only by a `CHILD_OF` edge) is invisible to every restricted credential. Such an entity
  has no source, so the restricted client has no provenance to read it by. Unrestricted credentials still
  see it.
- **D-AUD2-07-5 (accepted residual, recorded, not an owner gate).** The *attributes* of a visible
  entity (name, organization, topic state, and the person/topic labels) are stored once and may have been
  written while processing an out-of-scope artifact. There is no per-field provenance in the model
  (fact above), so they cannot be scoped finer than the entity. Only attributes the projection already
  discloses are affected. The owner may reopen this; reopening is a pipeline and data-model change outside
  spec 109, not a design choice here. The aggregates stay withheld as decided in §11.2.
- **D-AUD2-07-6 (no migration).** The rule uses `idx_edges_dst` and the `artifacts` primary key that
  exist. TP-05-08 asserts the plan uses `idx_edges_dst`; if the planner does not, an index on
  `edges (dst_type, dst_id, src_type)` is a follow-up finding, not part of this decision.
- **D-AUD2-07-7 (interaction with D-AUD2-06).** Lifting the last source makes the client unrestricted and
  removes this filter; that is why the D-AUD2-06-3 consequence text lists it.

**Consequences the planner and implementer must carry.**

| Area | Required change |
|---|---|
| Requirements (`spec.md`, owner `bubbles.analyst`) | One requirement (proposed R-109-UX25): "a source-restricted client reads only entities whose provenance includes an allowed source; an entity outside it is indistinguishable from one that does not exist". |
| Scenarios (`bubbles.plan`) | SCN-109-043: a person mentioned only in a non-allowed source is `not-found` by id and by name. SCN-109-044: a topic linked only to a non-allowed source is `not-found` by id and by name, and is absent from the neighbours of an in-scope artifact. SCN-109-045: a namesake in another source does not make an in-scope person `ambiguous`. SCN-109-046: a person in both an allowed and a non-allowed source is visible to the restricted client, with aggregates withheld, and to the unrestricted client with full values. |
| Scope 04 tests | TP-04-08 (integration, live DB): people P1 (source S only), P2 (source T only), P3 (S and T), P4 (no edges); restricted-to-S sees P1 and P3, gets byte-identical `not-found` for P2 and P4 and for a name that exists nowhere; unrestricted sees all four. TP-04-09 (integration): two people whose names differ only in case, one in S and one in T; restricted-to-S gets `found`, unrestricted gets `ambiguous`. Mutation: removing the provenance `EXISTS` from `personSQL` turns TP-04-08 red. |
| Scope 05 tests | TP-05-08 (integration): topics T1 (S), T2 (T), T3 (S and T), T4 (no edges, and a `CHILD_OF`-only child); `graph_topic` by id and by name, `graph_neighbors` from an in-scope artifact and from a visible topic and person, and the node lookup for `topic`/`person` node types all apply the rule; the `EXPLAIN` of the person and topic statements uses `idx_edges_dst`. Mutation: removing the rule from `topicSQL`, from the `nodeSQL` topic arm, or from the `neighborsSQL` topic/person rows each turns a named test red. TP-05-09 (unit, static guard): every SQL constant in `internal/mcpdomain` that selects from `people` or `topics` must contain the provenance predicate (comments stripped), the same style as TP-03-13. |
| Scope 08 / e2e | TP-08-18 (e2e-api, over `/mcp`): registered client restricted by `source add`; `tools/call smackerel_person_context` for an out-of-scope person returns the no-match envelope, indistinguishable from a nonexistent name; after the confirmed lifting removal (D-AUD2-06) the same call returns the person. |
| DoD rows | Scope 04: one row for the rule in every person read path; one for the ambiguity rule. Scope 05: one row for the topic and person arms and the neighbour walk; one for the static guard. Each with raw test output. |
| Docs (`bubbles.docs`) | Replace the sentence that people and topics are not source-scoped (`docs/Operations.md`, `docs/API.md`) with the provenance rule, its orphan consequence, and the residual D-AUD2-07-5. |
| Code (`bubbles.implement`) | `personSQL`, `topicSQL`, `nodeSQL` (topic and person arms), `neighborsSQL` (topic and person neighbour rows); `sourceArgs` is reused. No projection change, no wire-shape change (a hidden entity is the existing `not-found`). |
| Migration / config | None. |

### 11.8 Owner decisions

None new. OD-109-OWNER-1 and OQ-SC05-1 are untouched by §11.6 and §11.7 and remain as recorded.
The one choice that an owner may want to revisit is D-AUD2-07-5 (attribute-level provenance), which
is a recorded residual rather than a gate: the recommendation is to accept it.

---

## Complexity Tracking

| Deviation from the simplest viable approach | Simpler alternative considered | Why rejected |
|---|---|---|
| A new `internal/mcp/` registry instead of reusing `internal/agent` | Filter `agent.All()` down to real tools | Fail-open: F-109-005's 19 non-capabilities grow under a different contract, so a new stub ships to foreign agents by default (SCN-109-004). |
| Grants, revocation and the source allow-list resolved from a registry on every request (§10.2) | Keep claims-borne grants and add a token deny-list | A deny-list revokes a whole token but cannot revoke one grant (OF-2 step 5) and leaves two silently divergent sources of truth; one indexed read per request is the price of "next request" being a guarantee. |
| MCP credentials minted with `auth.IssueToken` into `mcp_clients`, not `auth_tokens` (§10.3) | `IssueAndPersistToken` (one issuance path) | It has no `Audience` field and `auth_tokens.user_id` FKs `auth_users`, which would enrol MCP clients as first-party principals and skew `CountUsers`-gated bootstrap. |
| Operator CLI only, no admin API (§10.4) | Admin API beside the CLI | The highest-consequence grant must not ride a network surface whose authentication design is unfinished; an API can later call the same registry service. |
| Interim intent-only flag plus parity guard, projection deferred to an owner decision (§10.10) | Implement bundle projection now | It reshapes a pipeline shared by four specs and the deploy adapter and needs train-to-deploy facts absent from the repo. |
| A third `Grant` kind (`data-scope`) rather than two | Fold the corpus grant into the `memory-read` toolset grant | Silently deletes a gate D5 and §8.2 both state, and leaves a future second data scope no axis to attach to (§4). |
| A dedicated audit table rather than `agent_traces` | Reuse the existing trace table | Different semantics (no band, no scenario, no LLM turn) and it turns OF-4's one-filter question into a cross-semantic join (§9.1). |
| Consuming `confirm.Machine` directly rather than registering a transport | Register MCP as a fourth `TransportAdapter` | Inherits the band-LOW capture-acknowledgement path, making the R-109-UX21 forbidden string reachable by construction (§8). |
| Descriptors marked `derived-across-sources` are removed from the effective manifest of a source-restricted credential (§11.2) | Post-filter or re-synthesize the brief per source | A pre-synthesized digest and pre-aggregated counters cannot be source-filtered without leaking through the aggregate (F-109-006 applies); re-synthesis per source is a new product feature, not a fix. |
| Recall matching excludes `content_raw` (§11.1) | Keep raw matching for recall quality and ratify the channel | Raw matching is a substring oracle over content D2 declares never leaves; recall quality is a product tradeoff the spec already resolved toward "processed, not raw". |
| A closed projection struct with an explicit constructor | Marshal the domain row and omit `content_raw` via a struct tag | Omission-by-tag is a review property; a field added upstream tomorrow ships silently. The closed type makes the leak a compile/test failure (§7). |

---

### Superseded Design Decisions

- **Superseded (F-109-SC05-A):** the reading that Case C is exercised by a `context`-only
  client denied on `graph-read` (SCN-109-010 wording; scopes.md Scope 05 TP-05-03 wording).
  Replaced by the Scope minimization rules above. Reason: it contradicts gate order (gate 2
  precedes gate 4) and R-109-UX12/R-109-UX14.
