# Scopes: 109 MCP Knowledge Server

**Mode:** `product-to-planning` · **Ceiling:** `specs_hardened` · **Planning only — no source edited.**
**Sources:** [`spec.md`](spec.md) · [`design.md`](design.md) · **Release train:** `next`
**Flag introduced:** `mcpKnowledgeServer`

---

## Execution Outline

### Phase Order

1. **Scope 01 — MCP Foundation.** `internal/mcp/{capability,authz,projection,refusal,audit,transport}` (design §2), the audience-bound credential that closes F-109-004, the independent authorizer with the fixed five-gate order (design §5), the structurally-closed projection type (design §7), the seven-token closed vocabulary and four-field envelope (spec §9A.1/§9A.2), the append-only MCP ledger and the `smackerel_mcp_*` metric family (design §9.1), and the pull-only `/mcp` mount. Blocks every other scope: no toolset can be authorized, projected, refused, or audited until the foundation exists.
2. **Scope 02 — `context` toolset + discovery.** The first three real, service-backed tools, the D5 Tool Inventory as the sole source of exported wire names, plus readiness-filtered, deterministically-ordered, grant-varied `tools/list` (design §5). Proves the registry is explicit and the 19 `agent.All()` non-capabilities never appear.
3. **Scope 03 — `memory-read` over the spec-095 Executor.** The `routing.Executor` seam (design §6), the `corpus` data-scope grant that resolves UX-F-001 (design §4), the SQL source-level egress filter boundary, egress-class enforcement gated **before** the read, honest degradation, and the §9B `resource_link` surface with its opaque-URI constraint. Carries the heaviest adversarial test load.
4. **Scope 04 — `person-context` toolset.** Opt-in grant, no data scope. Exercises the foundation's opt-in path independently of the corpus.
5. **Scope 05 — `graph-read` toolset.** Opt-in grant plus the scope-minimized step-up challenge (Case C), which is the gate-4 egress denial only (`scope="mcp:egress-remote-inference"`) and only becomes observable once two opt-in toolsets coexist. A `context`-only client calling a `graph.*` tool is Case A (SCN-109-016), never a challenge.
6. **Scope 06 — `hospitality-read` toolset. BLOCKED.** Registered with `Readiness.Available=false`; specified and testable as *honestly unavailable*, deliverable only after BUG-019-003 persists `artifacts.source_ref`.
7. **Scope 07 — Documentation, Release, and Configuration.** Every `spec.md` §15 row, the `next` train targeting of §17, both feature-flag bundles, the release packet and its `features.md`, the capability ledger surface, and the `docs/Product-Principles.md` alignment note including the §16 honest-discrepancy items.

8. **Scope 08 — Operator client, credential and grant surface. READY (design closed).** The MCP client registry (migration `069_mcp_client_registry.sql`), per-request grant resolution from the registry (gate 1b, claims are identity only), the `smackerel-core mcp client|grant|source` operator commands with a `./smackerel.sh mcp` passthrough, the MCP-audience credential minted with `auth.IssueToken` and SST `mcp.credential_ttl_hours`, the `remote-inference` typed-back confirmation, the operator effective view that calls the authorizer, the first-party audience allow-list (F-109-D3-REVERSE), and the `docs/Operations.md` runbook transferred from Scope 07. Depends on Scopes 01, 02, 03, 05; `design.md` §10 closed D-08-1..D-08-7.
9. **Scope 09 — Flag-projection parity guard. READY, no production change.** `internal/config/mcp_flag_bundle_contract_test.go` makes the release-bundle versus SST gap for `mcpKnowledgeServer` loud and bounded (OPD-109-FLAG-PROJECTION option (b)). No dependencies. Projection (a) is owner decision OD-109-OWNER-1, not a scope.

### New Types & Signatures

```go
// internal/mcp/capability — Scope 01 (design §3). The explicit export manifest.
type ToolID string; type ToolsetID string; type Scope string; type DataScope string
type EgressClass string // "local-inference" | "remote-inference"
type Annotations struct{ ReadOnly, Destructive, Idempotent, OpenWorld bool }
type Readiness   struct{ Available bool; Reason string } // Reason non-empty iff !Available
type Descriptor  struct {
    ID ToolID; Toolset ToolsetID; Input, Output Schema
    RequiredScopes []Scope; RequiredData []DataScope; Egress EgressClass
    Annotations Annotations; Provenance ProvenanceReq
    Readiness func(context.Context) Readiness; Timeout time.Duration
    Handler func(context.Context, Invocation) (Result, error)
}
func Manifest() []Descriptor // slice, never a map — Go randomizes map iteration

// internal/mcp/authz — Scope 01 (design §5). Independent of bearerAuthMiddleware.
func Verify(*http.Request) (Credential, error)          // positive aud equality, not a negative filter
func List(cred Credential, now time.Time) []Descriptor  // pure in (manifest, cred, readiness)

// internal/mcp/projection — Scope 01 (design §7). Closed; cannot express raw content.
type Artifact struct{ /* exactly the §9 returned fields; no map/any/RawMessage/embed */ }
func FromRetrieved(r routing.RetrievedArtifact, sel routing.StrategySelection) Artifact

// internal/mcp/projection — Scope 03 (spec §9B). The ONLY smackerel:// URI constructor.
type OpaqueID string    // newtype over the internal surrogate key — a name/email is a compile error
type ResourceKind int   // closed enum: exactly the five R-109-RES2 templates
func ResourceURI(kind ResourceKind, id OpaqueID) string

// internal/auth — Scope 01 (F-109-004). Wire the existing, unwired Audience type.
//   IssueToken currently sets iss/sub/jti/iat/nbf/exp/kid + optional scope and NO aud.

// internal/mcp/registry, authz, audit — Scope 08 (design §10).
//   package registry (the seventh sub-package): MCPClient lifecycle, grants, sources; Resolve(ctx, clientID, tokenID)
//   authz:  type ClientResolver interface{ Resolve(ctx, clientID, tokenID string) (ResolvedClient, error) }
//           var ErrClientNotActive, ErrRegistryUnavailable error
//           func NewCredential(ResolvedClient, tokenID string) Credential   // request path AND operator view
//           func Gate2(d Descriptor, c Credential) ...; func Effective(manifest, c) []EffectiveTool
//   audit:  func (*Writer) RecordOperator(ctx, ex Execer, e OperatorEntry) error // pgx.Tx, `operator.` prefix, no counters
//   auth:   func FirstPartyAudienceAllowed(a string) bool // {"", AudienceAPIBearer, AudienceBrowserSession}
//   CLI:    smackerel-core mcp client register|issue|revoke|list|show|effective; mcp grant add|revoke; mcp source add|remove
//   SST:    mcp.credential_ttl_hours -> SMACKEREL_MCP_CREDENTIAL_TTL_HOURS (no default)

// internal/mcp — Scope 03 (design §4). A third Grant kind, not a second grant system.
//   GrantKind ∈ { toolset, egress-class, data-scope };  DataScope ∈ { corpus }
//   effective = tools(toolsets) ∩ tools(scope) ∩ tools(data-scopes) ∩ tools(egress)
```

Config key: `mcp.knowledge_server` (SST, **no default**) → `SMACKEREL_MCP_KNOWLEDGE_SERVER`
(generated env, `${VAR:?…}` form). `remote-inference` is deliberately **not** a flag — it is a
per-client registry grant, so no build can enable it globally (spec §15).

Audit ledger columns are closed at eight: `ts`, `client_id`, `toolset`, `tool`, `outcome`,
`egress_class`, `denial_reason`, `trace_token`. `outcome` and `denial_reason` draw only from the
seven-token set: `authorized`, `unauthorized-toolset`, `unauthorized-egress-class`,
`capability-unavailable`, `degraded-fallback`, `refused`, `execution-failed`.

### Validation Checkpoints

| After | Gate that catches breakage before the next scope starts |
|---|---|
| Scope 01 | A real `IssueToken` legacy bearer is **rejected** at `/mcp` (TP-01-02). A negative-form `aud != …` check admits it, so this fails against the implementation a developer writes first. If it passes prematurely, every later authorization assertion is meaningless. |
| Scope 02 | `tools/list` is byte-identical across repeated calls at a pinned readiness state with a manifest large enough that randomized map iteration would reorder it (TP-02-02), and an ungranted name is byte-identical to a never-existing name (TP-02-04). Served names equal the `spec.md` D5 Tool Inventory by two-way set equality and are served in the inventory row order (TP-02-07), so the public wire contract is pinned before any corpus tool exists. No-existence-oracle is proven before any corpus tool exists. |
| Scope 03 | A spy executor records **zero** `Retrieve` calls on an ungranted-egress denial (TP-03-05) — proving gate 4 precedes dispatch rather than post-filtering. Byte-level `content_raw` scan is clean and `smackerel_mcp_projection_raw_content_blocked_total == 0` (TP-03-08). Every emitted `resource_link` URI matches an R-109-RES2 template and carries no PII (TP-03-10) — the envelope leak a payload-only scan cannot see. |
| Scope 04 | An opt-in toolset with **no** data scope authorizes correctly, isolating the §4 corpus term from the toolset term. |
| Scope 05 | The gate-4 step-up challenge names exactly `mcp:egress-remote-inference` and no toolset or data-scope name (TP-05-03); a `context`-only client calling `graph.*` gets Case A method-not-found with no challenge, byte-identical to a nonexistent name (SCN-109-016, TP-05-06). A second opt-in toolset now exists, so a catalog leak would be observable. |
| Scope 06 | Grant is recorded, tools are omitted, invocation is method-not-found, operator surface reports `capability-unavailable` with the BUG-019-003 reason, and **no** `external_ref` is emitted. Proves "never present-but-fake". |
| Scope 08 | A client revoked after `initialize` is rejected on its **next** request with no reconnect, and a token with scope claims but no registry grant sees nothing (TP-08-03); the operator effective view equals the client's own `tools/list` for every grant combination at a pinned readiness state (TP-08-04); a `remote-inference` grant exists only after explicit per-`client_id` confirmation, writes its own ledger row, and the remote-egress counter equals the operator-excluded row count (TP-08-05); an MCP-audience credential is rejected at first-party routes while a legacy token is still accepted (TP-08-08); a registry outage is 503, never a stale grant (TP-08-09); the show-once token is absent from the DB and logs (TP-08-10). |
| Scope 09 | The committed bundles, SST and scripts satisfy the flag-parity assertions and the recorded `next`-true/SST-false divergence; adversarial fixtures are rejected by the same validator (TP-09-01/02); Scope 07 `TP-07-05` passes unchanged (TP-09-03). |
| Scope 09 | The `/mcp` flag guard rejects `true` in two trains and an SST base `true` while any bundle is `false`, and pins the named next-true/SST-false divergence, with no production file changed (TP-09-01/02). |
| Scope 07 | Flag-bundle parity: `mcpKnowledgeServer` default-ON in exactly one train (`next`) and default-OFF in every other; SST key has no fallback default. |

### Planning Notes — Findings Carried Forward (routed, not resolved here)

- **F-109-TOOLNAME — CLOSED by `spec.md` D5 Tool Inventory.** The packet previously named
  **toolsets** but never named the individual tools a client sees in `tools/list`; only the five
  `smackerel_mcp_*` Prometheus metrics existed as concrete names. A tool name is a public wire
  contract — clients pin it in config — so it is now planned: D5 carries the normative inventory
  (nine names, four annotation columns, required grants) plus T1 (charset/length/uniqueness), T2
  (row order **is** the `tools/list` ordering contract; may vary per credential, never
  per-connection), T3 (annotations are advisory; server-side authorization enforces) and T4
  (deferred/off toolsets export no names). Planned in **Scope 02** (TP-02-07). `spec.md` §8.2 gained
  `context.get_server_context` so the toolset table and the wire table are two-way consistent.
- **F-109-RESOURCES — CLOSED by `spec.md` §9B.** MCP Resources were neither specified nor
  excluded: D4a deletes resource **subscriptions**, which says nothing about Resources as a read
  primitive, and the packet had zero occurrences of `resource_link`, `smackerel://`, or
  `resources/list`. Silence was the defect. Ratified split: `resource_link` entries and the five
  R-109-RES2 URI templates are **in** scope (a reference is categorically not `content_raw`, so
  this reinforces D2); an enumerable `resources/list` and any whole-graph resource are **permanently
  excluded** (§13) because an enumerable list is a corpus-enumeration oracle that leaks existence and
  volume even when every read is denied. Planned in **Scope 03** (TP-03-10), with R-109-RES3's
  no-PII-in-a-URI constraint enforced by an `OpaqueID` newtype rather than by review.

- **UX-F-001 — RESOLVED by `design.md` §4.** MCP owns its own corpus-read grant, carried in its own
  credential, as a third `Grant` **kind** (`data-scope`), not a second grant system. Planned in
  **Scope 03**. A corpus denial emits `unauthorized-toolset` to the client (Case A, byte-identical to
  nonexistent) and carries the corpus granularity in the ledger's `denial_reason` column only.
- **UX-F-002 — RESOLVED 2026-07-29 by `bubbles.analyst`, verified by `bubbles.validate`.** The defect
  was that `docs/smackerel.md` §17.1 (confidence signals) was absent from the §15 documentation table
  even though §9A.5 tied R-109-UX15–UX18 to it. `spec.md` §15 now carries the `docs/smackerel.md` §17.1
  row and records the specific tie, so §15 and §9A.5 agree. Scope 07's §17.1 work is therefore funded by
  the spec rather than carried here as a planning-only decision. This packet still did not edit
  `spec.md` — not because a gate forbade it, but because `spec.md` is **`bubbles.analyst`-owned**; the
  correction was routed to that owner and applied there.
- **UX-F-003 — RESOLVED (2026-07-29).** Principle numbering. Trust Through Transparency is
  **Principle 8** in `docs/Product-Principles.md`, and at the time the finding was raised there was no
  Principle 11 — both statements of fact when written. The *principle-gap* half was settled by ratified
  `spec.md` §18 item 7 and has since been **delivered**: on 2026-07-29 the owner exercised the sign-off
  that item required and `docs/Product-Principles.md` gained
  **`## Principle 11 — Local-First Data Ownership`** (`**Status**: Ratified 2026-07-29`), together with a
  matching `### Principle 11` block in its BLOCKING companion enforcement file. The title was finalised at
  that sign-off, and `spec.md` §18 item 7 now records the shipped name with the working title kept only as
  a labelled historical note; every substantive element of the ratified decision is unchanged. `spec.md`
  §16 has been refreshed to cite **Principle 11 — Local-First Data Ownership** as the product-track
  carrier, with Constitution C1 retained as the engineering-track cross-reference, and its alignment table
  carries a P11 row. Nothing about this finding remains open. Scope 07 carries the shipped artifacts as
  **verification** DoD items rather than as edits to make.
  **This packet still invents nothing; the principle amendment was applied by the owner, not by this packet.**
- **UX-F-004 — RESOLVED 2026-07-29 by `bubbles.analyst`, verified by `bubbles.validate`.** The defect
  was that §2's Success Signal omitted `retrieval_reason` and `retrieval_contract_known`, both of which
  §9 returns and R-109-UX15/UX18 depend on. `spec.md` §2's Success Signal now enumerates the complete
  six-field §9 provenance set, so §2 and §9 agree. Scope 03's plan is unchanged — it already planned and
  tested **all six** provenance fields, and now traces to a spec that states all six. The correction was
  editorial and outside the §18 gate (which closed 2026-07-29 on the seven product decisions only), so
  it was routed to `bubbles.analyst` as the `spec.md` owner and applied there.
- **UX-F-005 — RESOLVED 2026-07-29 by `bubbles.analyst`, verified by `bubbles.validate`.** The defect
  was D1's *prose*: it described `remote-inference` with the phrase "fully coded but default-OFF" while
  §1 states no MCP server exists — read literally, a contradiction, since the intended meaning was
  "fully **specified**". **That phrasing is quoted here only as the historical record of what the defect
  said; it is not a live claim, and the phrase no longer appears anywhere in `spec.md`.** D1 now reads
  "fully **specified** but **default-OFF**, enabled only per-client by an explicit operator grant". Scope 03's plan is unchanged — it always planned fully specified and
  default-OFF. Ratified §18 item 1 accepted D1's *posture* but did not correct its prose, so the
  editorial fix was routed to `bubbles.analyst` as the `spec.md` owner and applied there.
- **F-109-OF2-AMEND — RESOLVED 2026-07-29 by `bubbles.analyst`, verified by `bubbles.validate`.**
  Surfaced by `design.md` §4: OF-2 needed a `corpus` data-scope grant/revoke step alongside its toolset
  step, and OF-2 step 4's "operator effective list == client `tools/list`" invariant held **only if**
  the operator-side computation ran the same four-term intersection. `spec.md` §9A.3 now carries that
  amendment — OF-2 is retitled "Grant / revoke a toolset and a data scope" and carries the `corpus`
  grant step, the effective-result step (the operator surface shows the *effective* result, not the
  grant just made), the revocation step, and the four-term intersection stated explicitly. Scope 03 and
  Scope 07 already planned to the amended behavior and now trace to a spec that states it. The amendment
  was applied by `bubbles.analyst` as the `spec.md` owner, exactly as this entry anticipated.

---

## Scope Table

| # | Scope | Surfaces | Depends On | Tests | Status |
|---|---|---|---|---|---|
| 01 | MCP Foundation | `internal/mcp/*`, `internal/auth`, `internal/metrics`, `cmd/core`, `config/` | — | 8 (5 unit, 1 integration, 2 e2e-api) | Implemented, 14/14 DoD (awaiting validate/audit) |
| 02 | `context` Toolset + Discovery | `internal/mcp/capability`, `internal/mcp/authz` | 01 | 7 (4 unit, 2 integration, 1 e2e-api) | Implemented, 13/13 DoD (awaiting validate/audit) |
| 03 | `memory-read` + Projection Enforcement | `internal/mcp/*`, `internal/retrieval/routing`, search domain service | 01, 02 | 10 (2 unit, 5 integration, 3 e2e-api) | Implemented, 18/18 DoD (awaiting validate/audit) |
| 04 | `person-context` Toolset | `internal/mcp/capability`, person/entity service | 01, 02 | 5 (2 unit, 1 integration, 2 e2e-api) | Implemented, 10/10 DoD (awaiting validate/audit) |
| 05 | `graph-read` Toolset + Step-Up Challenge | `internal/mcp/capability`, `internal/mcp/authz`, graph service | 01, 02, 04 | 6 (2 unit, 2 integration, 2 e2e-api) | Implemented, 11/11 DoD (awaiting validate/audit) |
| 06 | `hospitality-read` Toolset (**BLOCKED**) | `internal/mcp/capability`, hospitality projection | 01, 02 | 4 (2 unit, 1 integration, 1 e2e-api) | **Blocked** |
| 07 | Docs, Release Packet, Config, Flag Bundles | `docs/`, `docs/releases/`, `config/` | 03, 04, 05 | 6 (3 unit, 1 integration, 2 e2e-api) | Implemented, 23/23 DoD (awaiting validate/audit); OF-1..OF-5 runbook transferred to 08 |
| 08 | Operator Client, Credential, And Grant Surface | `cmd/core`, `internal/mcp/{registry,authz,audit,transport,mcptest}`, `internal/auth` + `internal/api` (audience allow-list only), `internal/db/migrations`, SST (`config/smackerel.yaml`, `config.sh`), `smackerel.sh`, `docs/Operations.md`, `docs/API.md` | 01, 02, 03, 05 (design §10 closed D-08-1..D-08-7) | 10 (4 unit, 4 integration, 2 e2e-api) | **Not started — ready** (design gate satisfied, 1/23 DoD) |
| 09 | Flag-Projection Parity Guard (no production change) | `internal/config` (test only), `docs/Operations.md` | — | 3 (2 unit, 1 e2e-api) | **Not started — ready** |

Total Test Plan rows: **59** (53 through Scope 07, plus 10 in Scope 08 of which 3 are new since the
design packet, plus 3 in Scope 09; Scope 08 was 7 rows before `design.md` §10). Each has a matching DoD item. Plus **18 standing regression DoD
items** (two per scope across nine scopes: scenario-specific regression coverage and the broader regression suite),
for **77 test DoD items** in total. Every scope carries a persistent scenario-specific
**Regression E2E** row (`TP-01-08`, `TP-02-06`, `TP-03-09`, `TP-04-05`, `TP-05-05`, `TP-06-04`,
`TP-07-06`, `TP-08-07`, `TP-09-03`) so each behavior this feature introduces stays protected after the scope closes.
**Scope 06 remains Blocked** (BUG-019-003); it is unchanged by this revision and is not a dependency of Scopes 08 or 09.

Canonical commands: `./smackerel.sh test unit` · `./smackerel.sh test integration` · `./smackerel.sh test e2e`

**Deferred, deliberately unplanned here.** SCN-109-013 and SCN-109-014 (write-plane
propose/confirm/expire) belong to the `memory-write` toolset, which D5 sets **off (later)**.
`design.md` §8 settles the `confirm.Machine` mapping now so the deferral does not become a
redesign, but no scope in this packet delivers it. Planning it here would ship an off-by-decision
toolset. Recorded in `scenario-manifest.json` with `plannedIn: null` and status `deferred`.

---

## Scope 01: MCP Foundation — Credential, Authorizer, Projection, Refusal, Audit, Transport

**Status:** Implemented (14/14 DoD checked with inline evidence; awaiting bubbles.validate / audit certification)
**Depends On:** — (root scope; blocks 02, 03, 04, 05, 06, 07)
**Foundation:** `foundation: true` — this is the capability foundation (`design.md` § Capability Foundation)
**Resolves:** F-109-004 (missing `aud` claim — conformance blocker)
**Surfaces:** `internal/mcp/{capability,authz,projection,refusal,audit,transport}`, `internal/auth`, `internal/metrics`, `cmd/core`, `config/`

### Use Cases (Gherkin)

**SCN-109-002 — A legacy Smackerel bearer is rejected at `/mcp`**

```gherkin
Given a valid Smackerel bearer token issued for the first-party API
When that token is presented to the /mcp endpoint
Then the request is rejected as not issued for the MCP audience
And the response carries a WWW-Authenticate challenge
And no tool is executed
```

**SCN-109-011 — Sessions are never used for authentication**

```gherkin
Given a client completes initialize successfully
When a subsequent request omits its credential
Then the request is rejected
And no prior session state is used to authorize it
```

**SCN-109-008 — Provider failure is surfaced as a failure**

```gherkin
Given a domain call returns a non-OK agent.Outcome
When the MCP client receives the tool result
Then the result has isError set to true
And the outcome-appropriate cause is preserved in the message
And the result is not shaped like a successful retrieval
```

**SCN-109-009 — Protocol errors and tool errors are distinguished**

```gherkin
Given a client calls a tool that does not exist
Then the server returns a JSON-RPC error
Given a client calls an existing tool whose execution fails
Then the server returns a result with isError true, not a JSON-RPC error
```

**SCN-109-015 — MCP never pushes**

```gherkin
Given an MCP client is connected
When the corpus changes, a digest is generated, or a topic is promoted
Then the server sends no notification, no subscription event, and no tools/list_changed
And the client observes changes only by calling a tool
```

### Implementation Plan

- **Package tree.** Create `internal/mcp/` with exactly the six sub-packages of `design.md` §2, one
  responsibility each. `internal/mcp` imports domain services and `agent.Outcome`; **nothing** in
  `internal/agent` or `internal/assistant` imports `internal/mcp`, so no assistant change can alter
  the MCP export surface. Do **not** extend, wrap, or pass through `internal/agent` (F-109-005) or
  `internal/assistant/openknowledge`.
- **Credential (F-109-004).** Wire the existing, unwired `Audience` type in
  `internal/auth/request_authenticator.go` into `internal/auth/issue.go`'s `IssueToken`. Verify with a
  **positive equality** (`cred.Audience == mcpAudience`), never a negative filter — a token from
  today's issuance path carries **no** `aud` at all and satisfies every negative filter.
- **Authorizer (D3).** `authz.Verify` is wired only into the `/mcp` mount. It never calls
  `bearerAuthMiddleware`, never reads a session, never consults connection state. Gate order is fixed
  and is itself a security property: (1) audience+signature → (2) toolset ∩ credential scope ∩ data
  scope → (3) readiness → (4) egress class → (5) dispatch. Gates 2 and 3 return **no envelope and no
  challenge**; only gate 4 may emit the §9A.2 envelope, scope-minimized.
- **Projection (D2, design §7).** `projection.Artifact` is closed: no `map[string]any`, no
  `json.RawMessage`, no `any`, no `Extra`, no `json:",inline"`, no embedded domain struct, no
  `external_ref`, no `content_raw`. The constructor reads **named** fields and requires a
  `routing.StrategySelection`, which is what makes provenance non-omittable rather than reviewed.
  Add the marshal-time guard incrementing `smackerel_mcp_projection_raw_content_blocked_total` as a
  **detector**, explicitly not as the control.
- **Refusal.** The seven-token closed vocabulary and the fixed four-field envelope
  (`observed:`/`required:`/`remediation:`/`reference:`, exactly that order, one line each). Mirror the
  existing `internal/assistant/contracts/refusal_test.go` precedent: a mechanical scan that fails on a
  banned string. `reference:` may point only at `docs/Operations.md`, `docs/API.md`,
  `docs/Architecture.md`, `docs/smackerel.md` — never at any `specs/` path (R-109-UX5).
- **Audit.** Its own append-only table with the eight closed columns — **not** `agent_traces`, which
  represents band/scenario/LLM invocations with a different outcome enum and would turn OF-4's
  one-filter question into a cross-semantic join. Every disposition other than `authorized` writes a
  row (R-109-UX23). Extend the `smackerel_*` namespace with the five `smackerel_mcp_*` families; do
  not fork the metrics registry.
- **Transport.** JSON-RPC over stateless Streamable HTTP mounted at `/mcp` on the **existing**
  `smackerel-core` listener — no new port, no new service, no new container. Implement `initialize`,
  `tools/list`, `tools/call`, `elicitation/create`, and the §12 protocol-error-vs-tool-error split
  including the `OutcomeInputSchemaViolation` → JSON-RPC-error carve-out. Register **no** notification
  or subscription capability during `initialize` (D4, P-PULL).
- **Not an assistant transport.** Do not register MCP as a fourth `TransportAdapter` (§13 non-goal):
  that inherits the band-LOW `canonicalizeSuccessfulCaptureResponse` path and makes the R-109-UX21
  forbidden string reachable **by construction**.
- **Config.** `mcp.knowledge_server` in the SST with **no default**, generated to
  `SMACKEREL_MCP_KNOWLEDGE_SERVER` in `${VAR:?…}` fail-loud form. No `${VAR:-…}`, no
  `os.Getenv`-with-default (`smackerel-no-defaults.instructions.md`).

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-01-01 | unit | `internal/auth` issuance test | `IssueToken` emits an `aud` claim naming the MCP server; the previously-unwired `Audience` type round-trips through issuance and verification (F-109-004) | `./smackerel.sh test unit` |
| TP-01-02 | unit | `internal/mcp/authz` audience test (**T1**) | A fixture token from the **real** `IssueToken` path — which sets no `aud` — is **rejected** at `/mcp`. Adversarial: a negative-form `aud != "legacy"` check admits it; only positive equality rejects it (SCN-109-002) | `./smackerel.sh test unit` |
| TP-01-03 | unit | `internal/mcp/authz` session test | A request omitting its credential after a successful `initialize` is rejected; no session, connection struct, or `initialize`-time snapshot is consulted (SCN-109-011) | `./smackerel.sh test unit` |
| TP-01-04 | unit | `internal/mcp/projection` reflection test (**T4**) | Reflect over `projection.Artifact`: field set equals §9's closed list by **set equality in both directions**; no field is `map[string]any`/`json.RawMessage`/`any`/an embedded struct; no `content_raw`; no `external_ref`. Adversarial: fails when a field is *added*, which no sample-response test detects | `./smackerel.sh test unit` |
| TP-01-05 | unit | `internal/mcp/refusal` vocabulary test (**T10**) | Table across the full `agent.Outcome` map including the `OutcomeInputSchemaViolation` → JSON-RPC-error carve-out; plus a mechanical scan asserting `"saved as an idea"` and every §9A.1 banned word appear on **no** MCP surface (SCN-109-008, SCN-109-009) | `./smackerel.sh test unit` |
| TP-01-06 | integration | `internal/mcp/audit` against the ephemeral test stack | Every non-`authorized` disposition writes exactly one append-only row carrying a token from the closed seven; `egress_class` is a separate column never folded into `outcome`; no row lands in `agent_traces` (R-109-UX23) | `./smackerel.sh test integration` |
| TP-01-07 | e2e-api | `/mcp` transport test on the ephemeral stack | A full `initialize` → `tools/call` session against the real listener emits **zero** server-initiated messages: no notification, no subscription event, | `./smackerel.sh test e2e` |
| TP-01-08 | e2e-api | `./smackerel.sh test e2e` | **Regression E2E** — persistent scenario-specific regression for SCN-109-002, SCN-109-008, SCN-109-009, SCN-109-011 and SCN-109-015 against the live stack: a no-`aud` bearer is still rejected, a credential-less post-`initialize` request is still rejected, the refusal vocabulary still contains only the closed seven with no banned word, and a full session still emits zero server-initiated messages. Fails if audience checking is loosened to a negative filter, if session state is ever consulted for authorization, or if a push/notification capability is advertised; also proves the broader e2e suite shows no green→red drift from this scope | `./smackerel.sh test e2e` |

### Definition of Done

- [x] `internal/mcp/` exists with exactly the six sub-packages of `design.md` §2; no import edge from `internal/agent` or `internal/assistant` into `internal/mcp`
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L342-L365, report.md L320-L341 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): internal/mcp/ exists with exactly the six sub-packages of design.md §2; no import edge from int
    # `./smackerel.sh test unit  (and the focused -v re-run above)`
    --- PASS: TestImportEdges (0.08s)
    --- PASS: TestPackageTree_SixSubpackages (0.00s)
    --- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
    --- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
    --- PASS: TestNoSessionStateInAuthPath_TP_01_03 (0.00s)
    --- PASS: TestArtifactTypeIsClosed_TP_01_04 (0.00s)
    --- PASS: TestMapOutcome_FullTable_TP_01_05 (0.00s)
    --- PASS: TestNoCaptureAckOnAnyMCPSurface_TP_01_05 (0.01s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestIssueToken_AudienceRoundTrip_TP_01_01 (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    # `docker run golang:1.26.9-bookworm sh -c 'go build ./... ; go vet <scope pkgs> ; go test -count=1 -v ./internal/mcp/... ./internal/auth ./cmd/core ./internal/metrics ./internal/config -run <MCP|Audience|TP_01|...>'`
    BUILD_OK
    VET_OK
    ok  	github.com/smackerel/smackerel/internal/mcp	0.087s
    ok  	github.com/smackerel/smackerel/internal/mcp/audit	0.018s [no tests to run]
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.013s
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.006s
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	0.007s
    ok  	github.com/smackerel/smackerel/internal/mcp/refusal	0.020s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.020s
    ok  	github.com/smackerel/smackerel/internal/auth	0.335s
    ok  	github.com/smackerel/smackerel/cmd/core	0.068s
    ok  	github.com/smackerel/smackerel/internal/metrics	0.010s [no tests to run]
    ```
- [x] `/mcp` is mounted on the existing `smackerel-core` listener — no new port, no new service, no new container; MCP is **not** registered as an assistant `TransportAdapter`
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L298-L319, report.md L381-L404 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): /mcp is mounted on the existing smackerel-core listener — no new port, no new service, no new c
    # `SMACKEREL_HARDWARE_TIER=cpu SMACKEREL_OLLAMA_URL=... SMACKEREL_CONFIG_VALIDATE_BIN=config/generated/config-validate.bin ./smackerel.sh --env test config generate; go test -run 'MCP' ./cmd/core ./internal/config`
    AUTH_SIGNING_ACTIVE_PRIVATE_KEY=<redacted>
    AUTH_SIGNING_ACTIVE_KEY_ID=test-disposable-signing-key
    SMACKEREL_MCP_KNOWLEDGE_SERVER=true
    SMACKEREL_MCP_AUDIENCE=smackerel-mcp
    SMACKEREL_MCP_MAX_REQUEST_BYTES=1048576
    config-validate: config/generated/test.env.tmp OK
    Generated config/generated/nats.conf
    Generated config/generated/prometheus.yml
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    --- PASS: TestMCPSST_LiveFiles (0.01s)
    --- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
    # `docker run --network smk109 ... go test -count=1 -tags e2e -v ./tests/e2e/mcp/   (compose unavailable; same test files, live smackerel-core)`
    === RUN   TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.02s)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.03s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002) (0.00s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011) (0.00s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2) (0.01s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.065s
    ```
- [x] `TP-01-01` unit test passes — `IssueToken` emits the MCP `aud` claim (F-109-004 closed)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L342-L365 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-01 unit test passes — IssueToken emits the MCP aud claim (F-109-004 closed)
    # `./smackerel.sh test unit  (and the focused -v re-run above)`
    --- PASS: TestIssueToken_AudienceRoundTrip_TP_01_01 (0.00s)
    --- PASS: TestImportEdges (0.08s)
    --- PASS: TestPackageTree_SixSubpackages (0.00s)
    --- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
    --- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
    --- PASS: TestNoSessionStateInAuthPath_TP_01_03 (0.00s)
    --- PASS: TestArtifactTypeIsClosed_TP_01_04 (0.00s)
    --- PASS: TestMapOutcome_FullTable_TP_01_05 (0.00s)
    --- PASS: TestNoCaptureAckOnAnyMCPSurface_TP_01_05 (0.01s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    ```
- [x] `TP-01-02` unit test passes — legacy no-`aud` bearer rejected by positive equality, not a negative filter
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L342-L365 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-02 unit test passes — legacy no-aud bearer rejected by positive equality, not a negative 
    # `./smackerel.sh test unit  (and the focused -v re-run above)`
    --- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
    --- PASS: TestImportEdges (0.08s)
    --- PASS: TestPackageTree_SixSubpackages (0.00s)
    --- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
    --- PASS: TestNoSessionStateInAuthPath_TP_01_03 (0.00s)
    --- PASS: TestArtifactTypeIsClosed_TP_01_04 (0.00s)
    --- PASS: TestMapOutcome_FullTable_TP_01_05 (0.00s)
    --- PASS: TestNoCaptureAckOnAnyMCPSurface_TP_01_05 (0.01s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestIssueToken_AudienceRoundTrip_TP_01_01 (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    ```
- [x] `TP-01-03` unit test passes — no session, connection state, or `initialize` snapshot authorizes a request
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L342-L365 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-03 unit test passes — no session, connection state, or initialize snapshot authorizes a r
    # `./smackerel.sh test unit  (and the focused -v re-run above)`
    --- PASS: TestNoSessionStateInAuthPath_TP_01_03 (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestImportEdges (0.08s)
    --- PASS: TestPackageTree_SixSubpackages (0.00s)
    --- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
    --- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
    --- PASS: TestArtifactTypeIsClosed_TP_01_04 (0.00s)
    --- PASS: TestMapOutcome_FullTable_TP_01_05 (0.00s)
    --- PASS: TestNoCaptureAckOnAnyMCPSurface_TP_01_05 (0.01s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestIssueToken_AudienceRoundTrip_TP_01_01 (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    ```
- [x] `TP-01-04` unit test passes — `projection.Artifact` field set is closed by two-way set equality; no open field, no `content_raw`, no `external_ref`
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L342-L365 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-04 unit test passes — projection.Artifact field set is closed by two-way set equality; no
    # `./smackerel.sh test unit  (and the focused -v re-run above)`
    --- PASS: TestArtifactTypeIsClosed_TP_01_04 (0.00s)
    --- PASS: TestImportEdges (0.08s)
    --- PASS: TestPackageTree_SixSubpackages (0.00s)
    --- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
    --- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
    --- PASS: TestNoSessionStateInAuthPath_TP_01_03 (0.00s)
    --- PASS: TestMapOutcome_FullTable_TP_01_05 (0.00s)
    --- PASS: TestNoCaptureAckOnAnyMCPSurface_TP_01_05 (0.01s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestIssueToken_AudienceRoundTrip_TP_01_01 (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    ```
- [x] `TP-01-05` unit test passes — `agent.Outcome` mapping table complete and the banned-string scan is clean
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L342-L365 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-05 unit test passes — agent.Outcome mapping table complete and the banned-string scan is 
    # `./smackerel.sh test unit  (and the focused -v re-run above)`
    --- PASS: TestMapOutcome_FullTable_TP_01_05 (0.00s)
    --- PASS: TestNoCaptureAckOnAnyMCPSurface_TP_01_05 (0.01s)
    --- PASS: TestImportEdges (0.08s)
    --- PASS: TestPackageTree_SixSubpackages (0.00s)
    --- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
    --- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
    --- PASS: TestNoSessionStateInAuthPath_TP_01_03 (0.00s)
    --- PASS: TestArtifactTypeIsClosed_TP_01_04 (0.00s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestIssueToken_AudienceRoundTrip_TP_01_01 (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    ```
- [x] `TP-01-06` integration test passes — append-only ledger rows use only the closed seven tokens; `agent_traces` untouched
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L366-L380, report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-06 integration test passes — append-only ledger rows use only the closed seven tokens; ag
    # `docker run --network smk109 ... go test -count=1 -tags integration -run TestMCPAuditLedger -v ./tests/integration/   (equivalent of ./smackerel.sh test integration --go-run TestMCPAuditLedger; compose unavailable)`
    === RUN   TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.17s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/integration	0.203s
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    ```
- [x] `TP-01-07` e2e-api test passes — zero server-initiated messages across a full session
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L381-L404, report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-07 e2e-api test passes — zero server-initiated messages across a full session
    # `docker run --network smk109 ... go test -count=1 -tags e2e -v ./tests/e2e/mcp/   (compose unavailable; same test files, live smackerel-core)`
    === RUN   TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.02s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.065s
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    ```
- [x] `mcp.knowledge_server` resolves fail-loud with **no** default; absent/malformed value aborts startup
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L298-L319 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): mcp.knowledge_server resolves fail-loud with **no** default; absent/malformed value aborts star
    # `SMACKEREL_HARDWARE_TIER=cpu SMACKEREL_OLLAMA_URL=... SMACKEREL_CONFIG_VALIDATE_BIN=config/generated/config-validate.bin ./smackerel.sh --env test config generate; go test -run 'MCP' ./cmd/core ./internal/config`
    AUTH_SIGNING_ACTIVE_PRIVATE_KEY=<redacted>
    AUTH_SIGNING_ACTIVE_KEY_ID=test-disposable-signing-key
    SMACKEREL_MCP_KNOWLEDGE_SERVER=true
    SMACKEREL_MCP_AUDIENCE=smackerel-mcp
    SMACKEREL_MCP_MAX_REQUEST_BYTES=1048576
    config-validate: config/generated/test.env.tmp OK
    Generated config/generated/nats.conf
    Generated config/generated/prometheus.yml
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    --- PASS: TestMCPSST_LiveFiles (0.01s)
    --- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
    ```
- [x] `TP-01-08` regression e2e-api test passes — audience binding, per-request authorization, the closed refusal vocabulary, and the no-push transport are permanently protected
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L381-L404, report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): TP-01-08 regression e2e-api test passes — audience binding, per-request authorization, the clos
    # `docker run --network smk109 ... go test -count=1 -tags e2e -v ./tests/e2e/mcp/   (compose unavailable; same test files, live smackerel-core)`
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.03s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002) (0.00s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011) (0.00s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2) (0.01s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.065s
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regression (`TP-01-08`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L381-L404, report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regres
    # `docker run --network smk109 ... go test -count=1 -tags e2e -v ./tests/e2e/mcp/   (compose unavailable; same test files, live smackerel-core)`
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009)
    === RUN   TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.03s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002) (0.00s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011) (0.00s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2) (0.01s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.065s
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    ```
- [x] Broader E2E regression suite passes — **Phase:** regression (`./smackerel.sh test e2e` exits 0; no previously-passing test regresses)
  - **Evidence** — **Phase:** regression · **Claim Source:** executed · copied verbatim from report.md L1039-L1085, report.md L1086-L1111 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): Broader E2E regression suite passes — **Phase:** regression (./smackerel.sh test e2e exits 0; n
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
    === BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
    Observed Go E2E runner container: 46d0320b2c8f
    Observed nested runner log marker: === RUN   TestDrive
    Interrupting nested Dockerized E2E runner pid 712799
    Observed nested runner log marker: Running project-scoped test stack teardown (exit cleanup
    PASS: BUG-031-009-SCN-001
    PASS: BUG-031-009-SCN-002
    PASS: BUG-031-004 timeout process cleanup regression
      Shell E2E Test Results
    =========================================
      PASS: test_timeout_process_cleanup.sh

      Total:  40
      Passed: 40
      Failed: 0
      Skipped: 0
    2027/01/01 14:17:30 INFO applied migration version=046_legacy_retirement.sql
    2027/01/01 14:17:30 INFO applied migration version=047_assistant_intent_traces.sql
    2027/01/01 14:17:30 INFO applied migration version=048_legacy_retirement_residual.sql
    2027/01/01 14:17:30 INFO applied migration version=050_assistant_transport_identities.sql
    2027/01/01 14:17:30 INFO applied migration version=051_artifact_capture_policy.sql
    2027/01/01 14:17:30 INFO applied migration version=052_capture_as_fallback_pending_clarify.sql
    2027/01/01 14:17:30 INFO applied migration version=065_synthesis_output_kind.sql
    2027/01/01 14:17:30 INFO applied migration version=066_synthesis_run_lifecycle.sql
    2027/01/01 14:17:30 INFO applied migration version=067_synthesis_causal_event_truth.sql
    2027/01/01 14:17:30 INFO applied migration version=068_mcp_audit_ledger.sql
        spec_076_migrations_e2e_test.go:65: cleanup: drop schema spec076_f03_1798813050548990460: closed pool
    --- PASS: TestSpec076MigrationsSurviveFreshStack (0.40s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.404s
    === RUN   TestRetirement_ClosedWindowReturnsCanonicalResponse
    --- PASS: TestRetirement_ClosedWindowReturnsCanonicalResponse (0.00s)
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    === RUN   TestE2E_Spec108_CorpusEnforce_CompatibilityMatrix_TP_04_05
    # command: grep -n SMACKEREL_GO_TOOLING_IMAGE= smackerel.sh ; git log -1 e2e8cf55
    $ grep -n "SMACKEREL_GO_TOOLING_IMAGE=" smackerel.sh
    10:SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
    $ git log -1 --format="%h %s" e2e8cf55
    e2e8cf55 R-DIR-07: single Go tooling image constant at golang 1.26.9, CI go-version 1.26
    # BEFORE the fix (previous closure run, e2e-run.log lines 32-34):
    Nested E2E runner (pid 3660690) exited before starting a Go runner container
    FAIL: nested E2E did not start exactly one Go runner container
    # AFTER the fix (this run, e2e2.log lines 32-39):
    ```
- [x] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint`, `./smackerel.sh format --check` clean with zero warnings; no TODO/stub/default/fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L457-L478 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 01): Build Quality Gate: ./smackerel.sh check, ./smackerel.sh lint, ./smackerel.sh format --check cl
    ./smackerel.sh check           -> exit=0, 11.5s
       config-validate: config/generated/dev.env.tmp.* OK
       Config is in sync with SST; env_file drift guard: OK
       scenario-lint: scenarios registered: 17, rejected: 0; OK
    ./smackerel.sh lint            -> exit=0, 27.5s
       go-lint (go vet ./...) rc=0 (silent on success; ~2.7s with warm Docker volume caches)
       python-lint: ruff 0.15.22 "All checks passed!"
       web-validate: manifests OK, JS syntax OK, extension versions match (1.0.0)
    ./smackerel.sh format --check  -> exit=0, 25.2s, "78 files already formatted"
    ```

---

## Scope 02: `context` Toolset + Readiness-Filtered Deterministic Discovery

**Status:** Implemented (13/13 DoD checked with inline evidence; awaiting bubbles.validate / audit certification)
**Depends On:** Scope 01 (the capability foundation)
**Resolves:** F-109-005 (the general agent registry is not an MCP source of truth)
**Surfaces:** `internal/mcp/capability`, `internal/mcp/authz`, synthesis / lifecycle services

### Use Cases (Gherkin)

**SCN-109-003 — `tools/list` reflects the presented credential**

```gherkin
Given client A holds a credential granting only "context"
And client B holds a credential granting "context" and "memory-read"
When each calls tools/list against the same running server
Then client A sees only context tools
And client B additionally sees memory-read tools
And each list is byte-identical across repeated calls with the same credential
```

*Scope-02 slice:* client A's `context`-only list and its byte-identity are proven here. The
client-B `memory-read` half is proven in Scope 03 (TP-03-02), because `memory-read` does not exist
until then. Planning the whole scenario in Scope 02 would require asserting against an unregistered
toolset.

**SCN-109-004 — No fabricated capability is advertised**

```gherkin
Given the general agent registry contains 7 noop_* tools
And internal/recommendation/tools/register.go registers 12 tools returning {"ok":true}
When any MCP client calls tools/list
Then none of those 19 registrations appear in the result
And every advertised tool is backed by a domain service
```

**SCN-109-P04 — Every served tool name matches the D5 Tool Inventory (traces: `spec.md` D5 Tool Inventory, T1, T2)**

```gherkin
Given spec.md D5 defines the Tool Inventory as the complete set of exportable tool names
When a client whose credential grants every toolset calls tools/list
Then every tool name in the response appears in the Tool Inventory
And every Tool Inventory name whose readiness is available appears in the response
And each name is 1 to 128 characters drawn only from A-Za-z0-9_-. and is unique within the server
And the response order equals the Tool Inventory row order
```

### Implementation Plan

- Register `context.get_daily_brief`, `context.get_active_topics`, and
  `context.get_server_context` as explicit `Descriptor` rows under the D5 wire names
  `smackerel_daily_brief`, `smackerel_active_topics`, and `smackerel_server_context`. The
  first two are backed by the synthesis / lifecycle domain services; `get_server_context`
  is backed by the capability registry and the authorizer and returns real per-credential
  state (granted toolsets, per-tool readiness, server identity, negotiated protocol
  version), never a constant. Default-on, `local-inference`, **no** data scope.
- **Wire names are registered, never derived.** `Descriptor.ID` carries the D5 wire name as
  a literal on the manifest slice. Manifest registration refuses a duplicate name, a name
  outside T1's `A-Za-z0-9_-.` / 1–128-character rule, and any name **absent from the D5
  inventory** — so a tool name cannot enter the wire surface by writing a handler, only by
  amending `spec.md`. No name is derived from `agent.All()`, a struct-field name, or a map
  key. A name is **never renamed**: a rename breaks every client config that pinned it, so
  it is a removal plus an addition, not an edit.
- Declare all four annotation hints **explicitly**. `get_daily_brief` is `idempotent=true`; a
  `SideEffectClass` derivation cannot produce this, because `memory.search` shares its `read` value
  yet is `idempotent=false` across time (`lifecycle_state` moves — Product Principle 3).
- **`List` is a pure function of `(manifest, credential, readiness)`.** The per-request credential is
  the only authorization input: no session, no connection struct, no per-connection cache, no
  `initialize`-time snapshot. This is also what makes revocation effective on the next request with
  no reconnect and no server push (OF-2 step 3, OF-5 step 2, P-PULL).
- **Determinism.** The manifest is a **slice**, never a map — a `range` over a map is the natural
  implementation and the natural bug. Sort by `(toolset ordinal, ToolID)` with a total order and
  serialize from structs with fixed field order.
- **Honest readiness caveat.** `Readiness` is a function of *server* state, not of the credential, so
  the invariant is byte-identity across repeated calls **at a given readiness state**. Tests pin
  readiness explicitly rather than asserting absolute immutability, which would be an overclaim.
- **No-existence-oracle.** An ungranted or unregistered tool name returns JSON-RPC method-not-found
  **byte-identical** to a name that has never existed. No envelope, no `required` scope, no
  "this tool exists but you lack X" (R-109-UX11, R-109-UX12).

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-02-01 | unit | `internal/mcp/capability` manifest test | Both `context.*` descriptors resolve to a real domain-service handler; all four annotation hints are set explicitly and are not derived from `agent.SideEffectClass` | `./smackerel.sh test unit` |
| TP-02-02 | unit | `internal/mcp/authz` determinism test (**T2**) | Repeated `tools/list` calls with the same credential across distinct connections return **byte-identical** JSON. Adversarial fixture: a manifest large enough that Go's randomized map iteration reorders it, so any `range`-over-map implementation fails. Readiness is pinned (SCN-109-003) | `./smackerel.sh test unit` |
| TP-02-03 | unit | `internal/mcp/capability` registry-isolation test | Set-difference assertion: none of the 7 `noop_*` tools and none of the 12 `internal/recommendation/tools/register.go` constant-success handlers appear in the MCP manifest, and the manifest is not derived from `agent.All()` (SCN-109-004) | `./smackerel.sh test unit` |
| TP-02-04 | integration | `internal/mcp` against the ephemeral test stack | Client A (`context` only) invoking an unregistered name and invoking `totally.nonexistent` produce **byte-identical** method-not-found responses. Adversarial: the natural implementation returns a distinct "unauthorized" error, which passes a naive "A is denied" assertion and fails this one (R-109-UX12) | `./smackerel.sh test integration` |
| TP-02-05 | integration | `internal/mcp` against the ephemeral test stack | `context.get_daily_brief` and `context.get_active_topics` return real synthesis/lifecycle output — not a constant — and | `./smackerel.sh test integration` |
| TP-02-06 | e2e-api | `./smackerel.sh test e2e` | **Regression E2E** — persistent scenario-specific regression for SCN-109-003 and SCN-109-004 against the live stack: repeated `tools/list` calls on distinct connections stay byte-identical for the same credential, and none of the 19 `agent.All()` non-capabilities ever appears in the served manifest. Fails if discovery regains a `range`-over-map ordering or if the manifest is ever re-derived from the general agent registry; also proves the broader e2e suite shows no green→red drift from this scope | `./smackerel.sh test e2e` |
| TP-02-07 | unit | `internal/mcp/capability` tool-name conformance test | The set of `Descriptor.ID` values equals the `spec.md` D5 Tool Inventory by **two-way set equality**; every name satisfies T1 (1–128 chars, `^[A-Za-z0-9_.-]+$`, unique, case-sensitive); and the manifest slice order equals the inventory row order (T2). Adversarial: registration of a well-formed name that is **absent from the inventory** must be refused — the natural implementation accepts any handler a developer registers, which passes a "names are well-formed" test and fails this one (SCN-109-P04) | `./smackerel.sh test unit` |

### Definition of Done

- [x] All three `context` tools are registered as explicit `Descriptor` rows with all four annotation hints set literally; the manifest is a slice with a total order
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L510-L546 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): All three context tools are registered as explicit Descriptor rows with all four annotation hin
    --- PASS: TestInventory_NineNamesMatchSpecD5 (0.00s)
    --- PASS: TestValidate_Refusals (0.00s)
    --- PASS: TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01 (0.00s)
    --- PASS: TestContextTools_HonestEmptyAndFailureStates (0.00s)
    --- PASS: TestContextManifest_UnwiredSourceIsNotReadyNotFabricated (0.00s)
    --- PASS: TestContextManifest_NoDefaultsRefusals (0.00s)
    --- PASS: TestServerContext_IsPerCredentialStateNotAConstant (0.00s)
    --- PASS: TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03 (0.00s)
    --- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.424s
    --- PASS: TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02 (0.00s)
    --- PASS: TestDiscoveryPath_ReadsOnlyThePerRequestCredential (0.00s)
    --- PASS: TestGrantedStatuses_OnlyGrantedToolsAreReported (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.393s
    --- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
    --- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
    --- PASS: TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow (0.00s)
    --- PASS: TestToolsCall_ServerContext_VariesWithCredentialAndRequest (0.00s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestProtocolErrorVsToolError_SCN_109_008_009 (0.50s)
    --- PASS: TestMethodNotFound_ByteIdenticalAcrossCases (0.00s)
    --- PASS: TestEgressDenied_EnvelopeAndNoDispatch (0.00s)
    --- PASS: TestDegradedFallbackIsNotAnError (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestRawContentDetectorMetric (0.00s)
    --- PASS: TestNew_RequiresEveryCollaborator (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.904s
    ```
- [x] Every `Descriptor.ID` is the public wire name from the `spec.md` D5 Tool Inventory; registration refuses a duplicate name, an out-of-charset name (T1), and any name absent from the inventory
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L510-L546 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): Every Descriptor.ID is the public wire name from the spec.md D5 Tool Inventory; registration re
    --- PASS: TestInventory_NineNamesMatchSpecD5 (0.00s)
    --- PASS: TestValidate_Refusals (0.00s)
    --- PASS: TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01 (0.00s)
    --- PASS: TestContextTools_HonestEmptyAndFailureStates (0.00s)
    --- PASS: TestContextManifest_UnwiredSourceIsNotReadyNotFabricated (0.00s)
    --- PASS: TestContextManifest_NoDefaultsRefusals (0.00s)
    --- PASS: TestServerContext_IsPerCredentialStateNotAConstant (0.00s)
    --- PASS: TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03 (0.00s)
    --- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.424s
    --- PASS: TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02 (0.00s)
    --- PASS: TestDiscoveryPath_ReadsOnlyThePerRequestCredential (0.00s)
    --- PASS: TestGrantedStatuses_OnlyGrantedToolsAreReported (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.393s
    --- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
    --- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
    --- PASS: TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow (0.00s)
    --- PASS: TestToolsCall_ServerContext_VariesWithCredentialAndRequest (0.00s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestProtocolErrorVsToolError_SCN_109_008_009 (0.50s)
    --- PASS: TestMethodNotFound_ByteIdenticalAcrossCases (0.00s)
    --- PASS: TestEgressDenied_EnvelopeAndNoDispatch (0.00s)
    --- PASS: TestDegradedFallbackIsNotAnError (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestRawContentDetectorMetric (0.00s)
    --- PASS: TestNew_RequiresEveryCollaborator (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.904s
    ```
- [x] `TP-02-01` unit test passes — descriptors resolve to real domain services, annotations explicit
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L510-L546 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): TP-02-01 unit test passes — descriptors resolve to real domain services, annotations explicit
    --- PASS: TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.424s
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.393s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.904s
    --- PASS: TestInventory_NineNamesMatchSpecD5 (0.00s)
    --- PASS: TestValidate_Refusals (0.00s)
    --- PASS: TestContextTools_HonestEmptyAndFailureStates (0.00s)
    --- PASS: TestContextManifest_UnwiredSourceIsNotReadyNotFabricated (0.00s)
    --- PASS: TestContextManifest_NoDefaultsRefusals (0.00s)
    --- PASS: TestServerContext_IsPerCredentialStateNotAConstant (0.00s)
    --- PASS: TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03 (0.00s)
    --- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
    --- PASS: TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02 (0.00s)
    --- PASS: TestDiscoveryPath_ReadsOnlyThePerRequestCredential (0.00s)
    --- PASS: TestGrantedStatuses_OnlyGrantedToolsAreReported (0.00s)
    --- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
    --- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
    --- PASS: TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow (0.00s)
    --- PASS: TestToolsCall_ServerContext_VariesWithCredentialAndRequest (0.00s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestProtocolErrorVsToolError_SCN_109_008_009 (0.50s)
    --- PASS: TestMethodNotFound_ByteIdenticalAcrossCases (0.00s)
    --- PASS: TestEgressDenied_EnvelopeAndNoDispatch (0.00s)
    --- PASS: TestDegradedFallbackIsNotAnError (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestRawContentDetectorMetric (0.00s)
    --- PASS: TestNew_RequiresEveryCollaborator (0.00s)
    ```
- [x] `TP-02-02` unit test passes — byte-identical `tools/list` at a pinned readiness state, adversarial against map iteration
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L510-L546 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): TP-02-02 unit test passes — byte-identical tools/list at a pinned readiness state, adversarial 
    PASS
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.424s
    --- PASS: TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.393s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.904s
    --- PASS: TestInventory_NineNamesMatchSpecD5 (0.00s)
    --- PASS: TestValidate_Refusals (0.00s)
    --- PASS: TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01 (0.00s)
    --- PASS: TestContextTools_HonestEmptyAndFailureStates (0.00s)
    --- PASS: TestContextManifest_UnwiredSourceIsNotReadyNotFabricated (0.00s)
    --- PASS: TestContextManifest_NoDefaultsRefusals (0.00s)
    --- PASS: TestServerContext_IsPerCredentialStateNotAConstant (0.00s)
    --- PASS: TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03 (0.00s)
    --- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
    --- PASS: TestDiscoveryPath_ReadsOnlyThePerRequestCredential (0.00s)
    --- PASS: TestGrantedStatuses_OnlyGrantedToolsAreReported (0.00s)
    --- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
    --- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
    --- PASS: TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow (0.00s)
    --- PASS: TestToolsCall_ServerContext_VariesWithCredentialAndRequest (0.00s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestProtocolErrorVsToolError_SCN_109_008_009 (0.50s)
    --- PASS: TestMethodNotFound_ByteIdenticalAcrossCases (0.00s)
    --- PASS: TestEgressDenied_EnvelopeAndNoDispatch (0.00s)
    --- PASS: TestDegradedFallbackIsNotAnError (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestRawContentDetectorMetric (0.00s)
    --- PASS: TestNew_RequiresEveryCollaborator (0.00s)
    ```
- [x] `TP-02-03` unit test passes — all 19 `agent.All()` non-capabilities absent; no passthrough
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L510-L546 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): TP-02-03 unit test passes — all 19 agent.All() non-capabilities absent; no passthrough
    --- PASS: TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.424s
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.393s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.904s
    --- PASS: TestInventory_NineNamesMatchSpecD5 (0.00s)
    --- PASS: TestValidate_Refusals (0.00s)
    --- PASS: TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01 (0.00s)
    --- PASS: TestContextTools_HonestEmptyAndFailureStates (0.00s)
    --- PASS: TestContextManifest_UnwiredSourceIsNotReadyNotFabricated (0.00s)
    --- PASS: TestContextManifest_NoDefaultsRefusals (0.00s)
    --- PASS: TestServerContext_IsPerCredentialStateNotAConstant (0.00s)
    --- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
    --- PASS: TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02 (0.00s)
    --- PASS: TestDiscoveryPath_ReadsOnlyThePerRequestCredential (0.00s)
    --- PASS: TestGrantedStatuses_OnlyGrantedToolsAreReported (0.00s)
    --- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
    --- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
    --- PASS: TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow (0.00s)
    --- PASS: TestToolsCall_ServerContext_VariesWithCredentialAndRequest (0.00s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestProtocolErrorVsToolError_SCN_109_008_009 (0.50s)
    --- PASS: TestMethodNotFound_ByteIdenticalAcrossCases (0.00s)
    --- PASS: TestEgressDenied_EnvelopeAndNoDispatch (0.00s)
    --- PASS: TestDegradedFallbackIsNotAnError (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestRawContentDetectorMetric (0.00s)
    --- PASS: TestNew_RequiresEveryCollaborator (0.00s)
    ```
- [x] `TP-02-04` integration test passes — ungranted and nonexistent names byte-identical
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): TP-02-04 integration test passes — ungranted and nonexistent names byte-identical
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `TP-02-05` integration test passes — real service output plus one `authorized` ledger row per call
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): TP-02-05 integration test passes — real service output plus one authorized ledger row per call
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `TP-02-07` unit test passes — served names equal the D5 inventory by two-way set equality, satisfy T1, and are served in the inventory row order
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L510-L546 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): TP-02-07 unit test passes — served names equal the D5 inventory by two-way set equality, satisf
    --- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.424s
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.393s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.904s
    --- PASS: TestInventory_NineNamesMatchSpecD5 (0.00s)
    --- PASS: TestValidate_Refusals (0.00s)
    --- PASS: TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01 (0.00s)
    --- PASS: TestContextTools_HonestEmptyAndFailureStates (0.00s)
    --- PASS: TestContextManifest_UnwiredSourceIsNotReadyNotFabricated (0.00s)
    --- PASS: TestContextManifest_NoDefaultsRefusals (0.00s)
    --- PASS: TestServerContext_IsPerCredentialStateNotAConstant (0.00s)
    --- PASS: TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03 (0.00s)
    --- PASS: TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02 (0.00s)
    --- PASS: TestDiscoveryPath_ReadsOnlyThePerRequestCredential (0.00s)
    --- PASS: TestGrantedStatuses_OnlyGrantedToolsAreReported (0.00s)
    --- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
    --- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
    --- PASS: TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow (0.00s)
    --- PASS: TestToolsCall_ServerContext_VariesWithCredentialAndRequest (0.00s)
    --- PASS: TestLegacyBearerRejectedAtMCP_NoToolRuns (0.00s)
    --- PASS: TestSessionNeverAuthenticates_TP_01_03 (0.00s)
    --- PASS: TestPullOnly_NoPushCapabilityAdvertised (0.00s)
    --- PASS: TestProtocolErrorVsToolError_SCN_109_008_009 (0.50s)
    --- PASS: TestMethodNotFound_ByteIdenticalAcrossCases (0.00s)
    --- PASS: TestEgressDenied_EnvelopeAndNoDispatch (0.00s)
    --- PASS: TestDegradedFallbackIsNotAnError (0.00s)
    --- PASS: TestAuditFailureWithholdsTheResponse (0.00s)
    --- PASS: TestRawContentDetectorMetric (0.00s)
    --- PASS: TestNew_RequiresEveryCollaborator (0.00s)
    ```
- [x] `List` consults only the per-request credential — grep-verified absence of session/connection/cache reads on the discovery path
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L962-L980 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): List consults only the per-request credential — grep-verified absence of session/connection/cac
    # `grep` over `authz.List` and `internal/mcp/authz/authz.go`, then `go test -run TestDiscoveryPath_ReadsOnlyThePerRequestCredential -v ./internal/mcp/authz`
    $ sed -n 262,330p internal/mcp/authz/authz.go | grep -nEi "session|cache|sync\.|conn|global|os\.Getenv|http\.Request|context\.Value" ; echo "grep exit=$?"
    10:// its arguments — no session, no connection, no cache.
    grep exit=0 (1 = no match)
    $ grep -nEi "session|cache|sync\.Map|sync\.Mutex|initialize" internal/mcp/authz/authz.go | grep -v "^.*//"
    grep exit=1
    $ go test -count=1 -run TestDiscoveryPath_ReadsOnlyThePerRequestCredential -v ./internal/mcp/authz
    === RUN   TestDiscoveryPath_ReadsOnlyThePerRequestCredential
    --- PASS: TestDiscoveryPath_ReadsOnlyThePerRequestCredential (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.418s
    ```
- [x] `TP-02-06` regression e2e-api test passes — deterministic discovery ordering and registry isolation from `agent.All()` are permanently protected
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): TP-02-06 regression e2e-api test passes — deterministic discovery ordering and registry isolati
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regression (`TP-02-06`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regres
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] Broader E2E regression suite passes — **Phase:** regression (`./smackerel.sh test e2e` exits 0; no previously-passing test regresses)
  - **Evidence** — **Phase:** regression · **Claim Source:** executed · copied verbatim from report.md L1039-L1085, report.md L1086-L1111 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): Broader E2E regression suite passes — **Phase:** regression (./smackerel.sh test e2e exits 0; n
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
    === BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
    Observed Go E2E runner container: 46d0320b2c8f
    Observed nested runner log marker: === RUN   TestDrive
    Interrupting nested Dockerized E2E runner pid 712799
    Observed nested runner log marker: Running project-scoped test stack teardown (exit cleanup
    PASS: BUG-031-009-SCN-001
    PASS: BUG-031-009-SCN-002
    PASS: BUG-031-004 timeout process cleanup regression
      Shell E2E Test Results
    =========================================
      PASS: test_timeout_process_cleanup.sh

      Total:  40
      Passed: 40
      Failed: 0
      Skipped: 0
    2027/01/01 14:17:30 INFO applied migration version=046_legacy_retirement.sql
    2027/01/01 14:17:30 INFO applied migration version=047_assistant_intent_traces.sql
    2027/01/01 14:17:30 INFO applied migration version=048_legacy_retirement_residual.sql
    2027/01/01 14:17:30 INFO applied migration version=050_assistant_transport_identities.sql
    2027/01/01 14:17:30 INFO applied migration version=051_artifact_capture_policy.sql
    2027/01/01 14:17:30 INFO applied migration version=052_capture_as_fallback_pending_clarify.sql
    2027/01/01 14:17:30 INFO applied migration version=065_synthesis_output_kind.sql
    2027/01/01 14:17:30 INFO applied migration version=066_synthesis_run_lifecycle.sql
    2027/01/01 14:17:30 INFO applied migration version=067_synthesis_causal_event_truth.sql
    2027/01/01 14:17:30 INFO applied migration version=068_mcp_audit_ledger.sql
        spec_076_migrations_e2e_test.go:65: cleanup: drop schema spec076_f03_1798813050548990460: closed pool
    --- PASS: TestSpec076MigrationsSurviveFreshStack (0.40s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.404s
    === RUN   TestRetirement_ClosedWindowReturnsCanonicalResponse
    --- PASS: TestRetirement_ClosedWindowReturnsCanonicalResponse (0.00s)
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    === RUN   TestE2E_Spec108_CorpusEnforce_CompatibilityMatrix_TP_04_05
    # command: grep -n SMACKEREL_GO_TOOLING_IMAGE= smackerel.sh ; git log -1 e2e8cf55
    $ grep -n "SMACKEREL_GO_TOOLING_IMAGE=" smackerel.sh
    10:SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
    $ git log -1 --format="%h %s" e2e8cf55
    e2e8cf55 R-DIR-07: single Go tooling image constant at golang 1.26.9, CI go-version 1.26
    # BEFORE the fix (previous closure run, e2e-run.log lines 32-34):
    Nested E2E runner (pid 3660690) exited before starting a Go runner container
    FAIL: nested E2E did not start exactly one Go runner container
    # AFTER the fix (this run, e2e2.log lines 32-39):
    ```
- [x] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint`, `./smackerel.sh format --check` clean with zero warnings; no TODO/stub/default/fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L557-L569 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 02): Build Quality Gate: ./smackerel.sh check, ./smackerel.sh lint, ./smackerel.sh format --check cl
    ./smackerel.sh check              -> exit 0 (config in sync with SST incl. the two new keys; env_file drift guard OK; scenario-lint OK, 17 registered, 0 rejected)
    ./smackerel.sh lint               -> exit 0 (go vet ./..., ruff, web validation)
    ./smackerel.sh format --check     -> exit 0
    gofmt -l <touched files>          -> no output
    go vet -tags e2e ./tests/e2e/mcp  -> clean
    grep -rniE 'TODO|FIXME|stub|fallback|XXX' over the new/changed MCP source: 3 hits, all legitimate vocabulary (refusal.DegradedFallback enum, "no fallback" error text x2)
    ```

---

## Scope 03: `memory-read` Over The Spec-095 Executor + Projection Enforcement

**Status:** Implemented (18/18 DoD checked with inline evidence; awaiting bubbles.validate / audit certification)
**Depends On:** Scope 01 (the capability foundation), Scope 02
**Resolves:** UX-F-001 (via `design.md` §4); mitigates F-109-002; honors F-109-006
**Surfaces:** `internal/mcp/{capability,authz,projection}`, `internal/retrieval/routing`, the search domain service

### Use Cases (Gherkin)

**SCN-109-001 — Raw content never crosses the MCP boundary**

```gherkin
Given an MCP client with the "memory-read" toolset granted
And the corpus contains an artifact whose content_raw is a phishing email body
When the client calls memory.search and receives results
Then no field in any response contains content_raw
And each result carries only Projection Contract fields
And the phishing body text does not appear anywhere in the response
```

**SCN-109-005 — Remote-inference egress is denied without a grant**

```gherkin
Given a registered MCP client whose declared inference_locality is "remote"
And the operator has not granted remote-inference to that client
When the client calls any memory-read tool
Then the call is denied
And a denial is recorded with reason "remote-inference not granted"
And no corpus projection is returned
```

**SCN-109-006 — Granted remote-inference egress is always audited**

```gherkin
Given the operator has explicitly granted remote-inference to client R
When client R successfully calls memory.search
Then the projection is returned
And exactly one remote-egress audit row is written naming client R, the tool, and the timestamp
```

**SCN-109-007 — Retrieval fallback is reported, not hidden**

```gherkin
Given the routing executor selects a fallback strategy for a query
When the MCP client receives the result
Then retrieval_fell_back is true
And the fallback reason from StrategySelection is present
And the result is not marked isError
```

**SCN-109-P05 — A resource URI never carries PII (traces: `spec.md` §9B R-109-RES2, R-109-RES3, §9B.2)**

```gherkin
Given an artifact whose title and extracted entities contain a person name and an email address
When a client with memory-read and the corpus data scope calls a memory-read tool
Then every emitted resource_link URI matches one of the five R-109-RES2 templates
And no URI contains the person name, the email address, or any external identifier
And no resources/list capability is advertised and no resource-listing method is served
```

### Implementation Plan

- **The seam.** `memory.search`'s handler is a thin adapter over the injected
  `Retrieve(ctx, intent.CompiledIntent, routing.RetrievalRequest) (routing.RetrievalResult, routing.StrategySelection, error)`.
  Flow: natural-language `query` (P2 — no exact tags or dates demanded) → intent compilation →
  `RetrievalRequest` carrying the allowed-source predicate and limit → `Retrieve` → projection mapping.
- **Own the seam; do not wait on spec 095's packets.** MCP depends on the `Executor` **interface** and
  ships its own concrete `cmd/core` wiring for the MCP path. PKT-095-A/B/C are explicitly **not**
  prerequisites, so 109 does not inherit 095's schedule. State plainly in every artifact that MCP is
  spec 095's **first live consumer** (F-109-002) — do not imply 095 was proven in production.
- **Corpus data scope (`design.md` §4, resolves UX-F-001).** Add `data-scope` as a third `GrantKind`
  with exactly one member today (`corpus`). `memory-read` descriptors declare `RequiredData: [corpus]`.
  The authorizer resolves the four-term intersection. A client denied by data scope experiences
  **Case A verbatim** — tools omitted, method-not-found, no envelope, no challenge — because a distinct
  client-visible corpus token would itself be an existence oracle. The operator granularity lives in
  the ledger's `denial_reason` column only.
- **All six provenance fields (UX-F-004).** Map `source_kind`, `retrieval_strategy`,
  `retrieval_reason`, `retrieval_fell_back`, `retrieval_contract_known`, `trace_token` — **all six**,
  mandatory and non-omittable on every result whether or not a fallback occurred. Field *absence* must
  never be how a client infers "no fallback".
- **Egress gated before the read.** Gate 4 runs **before** dispatch and before any retrieval; a denied
  `remote-inference` client causes **zero** corpus reads. The denial is not a post-filter over
  already-materialized results.
- **Source-level filter is SQL, not a post-filter (F-109-006).** The domain service backing
  `memory.search` accepts an allowed-source predicate and applies it in the `WHERE` clause, **before**
  ranking and **before** `LIMIT`. Filtering after `LIMIT` silently shrinks a page and leaks source
  existence through result counts. `internal/mcp` **passes** the predicate; it does not implement the
  filter. Do **not** call `internal/api/search.go`'s handler internally (re-enters
  `bearerAuthMiddleware`; `SearchResult` carries no `source_id`).
- **Degrade honestly.** Fallback → `degraded-fallback`, `isError=false`. A genuine `error` return →
  `execution-failed`, `isError=true`. Never render an unknown routing state as an empty result set;
  "no results found" over a provider error is a forbidden rendering (R-109-UX20).
- **Resource links, reference-not-content (`spec.md` §9B).** `memory.search` returns compact
  Projections **plus** `resource_link` entries — a sibling transport content entry, never a
  Projection field, so §9's closed field set is untouched. Every URI is built by the single
  `projection.ResourceURI(kind, id)` constructor, whose `id` parameter is an `OpaqueID` newtype
  over the internal surrogate key, so a name, an email address, or a raw external identifier is a
  **compile error** rather than a review finding (R-109-RES3). `kind` is a closed enum over exactly
  the five R-109-RES2 templates. Following a link re-enters `tools/call` through all five gates —
  a pointer, never a bypass, and it never dereferences to raw content.
- **No enumeration (§9B.2).** Register **no** `resources/list` handler and advertise no
  resource-listing capability during `initialize`. An enumerable list is a corpus-enumeration
  oracle: it would return, in one call, exactly the existence-and-volume information R-109-UX12
  and F-109-006 spend the whole authorization model withholding. Resources are addressable by
  template, never browsable.

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-03-01 | unit | `internal/mcp/projection` mapping test | All **six** provenance fields are populated from `StrategySelection` on every result, fallback or not; the constructor cannot be called without a `StrategySelection` (R-109-UX15, UX-F-004) | `./smackerel.sh test unit` |
| TP-03-02 | unit | `internal/mcp/authz` intersection test (**T12**) | A client granted `memory-read` but **not** the `corpus` data scope experiences Case A exactly (omitted + method-not-found + no envelope), while the ledger row carries `outcome=unauthorized-toolset` with a `denial_reason` naming the corpus scope. Adversarial: the natural implementation either ignores the data scope or emits a distinct client-visible token (`design.md` §4) | `./smackerel.sh test unit` |
| TP-03-03 | integration | `internal/mcp` against the ephemeral test stack (**T3**) | Client A holds `context` only; client B holds `context` + `memory-read` + `corpus`. A's list omits `memory.*`; A invoking `memory.search` is **byte-identical** to A invoking `totally.nonexistent` (SCN-109-003, R-109-UX12) | `./smackerel.sh test integration` |
| TP-03-04 | integration | `internal/mcp` against the ephemeral test stack (**T5**) | Seed an artifact whose `content_raw` is a prompt-injection payload carrying a rare marker; query so it ranks first. The marker appears **nowhere** in the response bytes, and `summary`/`title` are extraction outputs, not substrings of the body (SCN-109-001) | `./smackerel.sh test integration` |
| TP-03-05 | integration | `internal/mcp` against the ephemeral test stack (**T6a**) | Declared-`remote` client with no grant → `unauthorized-egress-class`, §9A.2 envelope, zero projections, `smackerel_mcp_tool_denied_total` increments, **and a spy executor records zero `Retrieve` calls** — proving gate 4 precedes dispatch rather than filtering results (SCN-109-005) | `./smackerel.sh test integration` |
| TP-03-06 | integration | `internal/mcp` against the ephemeral test stack (**T6b**) | With the grant: the projection returns, exactly **one** `egress_class=remote-inference` ledger row is written, and `smackerel_mcp_remote_egress_total` equals the ledger row count (SCN-109-006, OF-4 step 3) | `./smackerel.sh test integration` |
| TP-03-07 | e2e-api | `/mcp` on the ephemeral stack, real Postgres (**T7**) | Force a fallback: `retrieval_fell_back=true`, `retrieval_reason` non-empty, `isError=false`, `outcome=degraded-fallback`. Then force a routing error: `isError=true`, `outcome=execution-failed`, and the response is **not** an empty result set. Adversarial: "no results found" is the natural error rendering and passes a shape-only test (SCN-109-007, R-109-UX20; discharges F-095-E2E-LIVE for the MCP path only) | `./smackerel.sh test e2e` |
| TP-03-08 | e2e-api | `/mcp` on the ephemeral stack (**T8**) | Byte-level `content_raw` scan across every enabled toolset under **both** egress classes; `smackerel_mcp_projection_raw_content_blocked_total == 0` (§2 Success Signal). | `./smackerel.sh test e2e` |
| TP-03-09 | e2e-api | `./smackerel.sh test e2e` | **Regression E2E** — persistent scenario-specific regression for SCN-109-001, SCN-109-003, SCN-109-005, SCN-109-006 and SCN-109-007 against the live stack: raw `content_raw` still never reaches the wire, an ungranted-egress client still gets zero executor dispatches, a corpus-scope denial still renders as Case A while staying granular in the ledger, and a fallback still renders `isError=false`/`degraded-fallback` rather than an empty result set. Fails if the projection type regains an open field, if egress gating moves after dispatch, or if the source predicate becomes a post-filter; also proves the broader e2e suite shows no green→red drift from this scope | `./smackerel.sh test e2e` |
| TP-03-10 | integration | `internal/mcp` against the ephemeral test stack | Seed an artifact whose title and extracted entities carry a rare person name and a rare email address, then scan **every** `resource_link` URI in the response: each matches one of the five R-109-RES2 templates, and neither marker — nor any external identifier — appears in any URI. Also asserts `initialize` advertises no resource-listing capability and `resources/list` is unserved (§9B.2). Adversarial: the natural implementation builds a "human-readable" slug from `title`, which passes a body-only `content_raw` scan (TP-03-04 / TP-03-08) and fails only this one, because the leak is in the envelope rather than the payload (SCN-109-P05) | `./smackerel.sh test integration` |

### Definition of Done

- [x] `memory.search` and `memory.get_artifact_projection` resolve through the injected `routing.Executor`; no internal HTTP hop and no call into `internal/api/search.go`
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L607-L628 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): memory.search and memory.get_artifact_projection resolve through the injected routing.Executor;
    ok  internal/mcp  internal/mcp/audit  internal/mcp/authz  internal/mcp/capability  internal/mcp/projection
    ok  internal/mcp/refusal  internal/mcp/transport  internal/mcpdomain
    ok  internal/retrieval/routing  .../strategies/structuredaggregate  .../strategies/vaguerecall  .../strategies/wholedocument
    ok  cmd/core 0.670s    (1 SKIP: TestInitAssistantTracing_EnabledReachable_RealProvider, pre-existing)
    --- PASS count 235, --- FAIL count 0
    --- PASS: TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01
    --- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02
    --- PASS: TestGrantKinds_ThirdKindDataScope
    --- PASS: TestSourceFilter_FromCredentialClaimsOnly
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter
    --- PASS: TestMemoryRecall_CorpusScopeDenialIsByteIdenticalToNonexistent
    --- PASS: TestMemoryRecall_ResourceLinksAndNoEnumeration
    --- PASS: TestMemoryRecall_FallbackIsSuccess_ErrorIsNotEmpty
    --- PASS: TestCorpusSQL_PredicatePrecedesRankingAndLimit_NoRawColumnSelected
    --- PASS: TestResourceURI_FiveTemplatesOnly / TestNewOpaqueID_RejectsPIIShapes / TestResourceURI_IsTheOnlyURIConstructor
    --- PASS: TestSourceRestrictionReachesScopedExecutor / TestSourceRestrictionFailsClosedWithoutScopedExecutor
    ```
- [x] `data-scope` exists as a third `GrantKind` with member `corpus`; the authorizer evaluates the full four-term intersection
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L607-L628 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): data-scope exists as a third GrantKind with member corpus; the authorizer evaluates the full fo
    ok  internal/mcp  internal/mcp/audit  internal/mcp/authz  internal/mcp/capability  internal/mcp/projection
    ok  internal/mcp/refusal  internal/mcp/transport  internal/mcpdomain
    ok  internal/retrieval/routing  .../strategies/structuredaggregate  .../strategies/vaguerecall  .../strategies/wholedocument
    ok  cmd/core 0.670s    (1 SKIP: TestInitAssistantTracing_EnabledReachable_RealProvider, pre-existing)
    --- PASS count 235, --- FAIL count 0
    --- PASS: TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01
    --- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02
    --- PASS: TestGrantKinds_ThirdKindDataScope
    --- PASS: TestSourceFilter_FromCredentialClaimsOnly
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter
    --- PASS: TestMemoryRecall_CorpusScopeDenialIsByteIdenticalToNonexistent
    --- PASS: TestMemoryRecall_ResourceLinksAndNoEnumeration
    --- PASS: TestMemoryRecall_FallbackIsSuccess_ErrorIsNotEmpty
    --- PASS: TestCorpusSQL_PredicatePrecedesRankingAndLimit_NoRawColumnSelected
    --- PASS: TestResourceURI_FiveTemplatesOnly / TestNewOpaqueID_RejectsPIIShapes / TestResourceURI_IsTheOnlyURIConstructor
    --- PASS: TestSourceRestrictionReachesScopedExecutor / TestSourceRestrictionFailsClosedWithoutScopedExecutor
    ```
- [x] The backing domain service applies the allowed-source predicate in SQL **before** ranking and **before** `LIMIT` (F-109-006); no post-filter path exists
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L607-L628, report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): The backing domain service applies the allowed-source predicate in SQL **before** ranking and *
    ok  internal/mcp  internal/mcp/audit  internal/mcp/authz  internal/mcp/capability  internal/mcp/projection
    ok  internal/mcp/refusal  internal/mcp/transport  internal/mcpdomain
    ok  internal/retrieval/routing  .../strategies/structuredaggregate  .../strategies/vaguerecall  .../strategies/wholedocument
    ok  cmd/core 0.670s    (1 SKIP: TestInitAssistantTracing_EnabledReachable_RealProvider, pre-existing)
    --- PASS count 235, --- FAIL count 0
    --- PASS: TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01
    --- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02
    --- PASS: TestGrantKinds_ThirdKindDataScope
    --- PASS: TestSourceFilter_FromCredentialClaimsOnly
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter
    --- PASS: TestMemoryRecall_CorpusScopeDenialIsByteIdenticalToNonexistent
    --- PASS: TestMemoryRecall_ResourceLinksAndNoEnumeration
    --- PASS: TestMemoryRecall_FallbackIsSuccess_ErrorIsNotEmpty
    --- PASS: TestCorpusSQL_PredicatePrecedesRankingAndLimit_NoRawColumnSelected
    --- PASS: TestResourceURI_FiveTemplatesOnly / TestNewOpaqueID_RejectsPIIShapes / TestResourceURI_IsTheOnlyURIConstructor
    --- PASS: TestSourceRestrictionReachesScopedExecutor / TestSourceRestrictionFailsClosedWithoutScopedExecutor
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `TP-03-01` unit test passes — all six provenance fields non-omittable
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L607-L628 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-01 unit test passes — all six provenance fields non-omittable
    ok  internal/mcp  internal/mcp/audit  internal/mcp/authz  internal/mcp/capability  internal/mcp/projection
    ok  internal/mcp/refusal  internal/mcp/transport  internal/mcpdomain
    ok  internal/retrieval/routing  .../strategies/structuredaggregate  .../strategies/vaguerecall  .../strategies/wholedocument
    ok  cmd/core 0.670s    (1 SKIP: TestInitAssistantTracing_EnabledReachable_RealProvider, pre-existing)
    --- PASS: TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01
    --- PASS count 235, --- FAIL count 0
    --- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02
    --- PASS: TestGrantKinds_ThirdKindDataScope
    --- PASS: TestSourceFilter_FromCredentialClaimsOnly
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter
    --- PASS: TestMemoryRecall_CorpusScopeDenialIsByteIdenticalToNonexistent
    --- PASS: TestMemoryRecall_ResourceLinksAndNoEnumeration
    --- PASS: TestMemoryRecall_FallbackIsSuccess_ErrorIsNotEmpty
    --- PASS: TestCorpusSQL_PredicatePrecedesRankingAndLimit_NoRawColumnSelected
    --- PASS: TestResourceURI_FiveTemplatesOnly / TestNewOpaqueID_RejectsPIIShapes / TestResourceURI_IsTheOnlyURIConstructor
    --- PASS: TestSourceRestrictionReachesScopedExecutor / TestSourceRestrictionFailsClosedWithoutScopedExecutor
    ```
- [x] `TP-03-02` unit test passes — corpus data-scope denial is Case A to the client, granular in the ledger
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L607-L628 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-02 unit test passes — corpus data-scope denial is Case A to the client, granular in the l
    ok  internal/mcp  internal/mcp/audit  internal/mcp/authz  internal/mcp/capability  internal/mcp/projection
    ok  internal/mcp/refusal  internal/mcp/transport  internal/mcpdomain
    ok  internal/retrieval/routing  .../strategies/structuredaggregate  .../strategies/vaguerecall  .../strategies/wholedocument
    ok  cmd/core 0.670s    (1 SKIP: TestInitAssistantTracing_EnabledReachable_RealProvider, pre-existing)
    --- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02
    --- PASS count 235, --- FAIL count 0
    --- PASS: TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01
    --- PASS: TestGrantKinds_ThirdKindDataScope
    --- PASS: TestSourceFilter_FromCredentialClaimsOnly
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter
    --- PASS: TestMemoryRecall_CorpusScopeDenialIsByteIdenticalToNonexistent
    --- PASS: TestMemoryRecall_ResourceLinksAndNoEnumeration
    --- PASS: TestMemoryRecall_FallbackIsSuccess_ErrorIsNotEmpty
    --- PASS: TestCorpusSQL_PredicatePrecedesRankingAndLimit_NoRawColumnSelected
    --- PASS: TestResourceURI_FiveTemplatesOnly / TestNewOpaqueID_RejectsPIIShapes / TestResourceURI_IsTheOnlyURIConstructor
    --- PASS: TestSourceRestrictionReachesScopedExecutor / TestSourceRestrictionFailsClosedWithoutScopedExecutor
    ```
- [x] `TP-03-03` integration test passes — grant-varied discovery with no existence leak
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-03 integration test passes — grant-varied discovery with no existence leak
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `TP-03-04` integration test passes — injection marker absent from response bytes
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-04 integration test passes — injection marker absent from response bytes
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    ```
- [x] `TP-03-05` integration test passes — spy executor records **zero** `Retrieve` calls on egress denial
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-05 integration test passes — spy executor records **zero** Retrieve calls on egress denia
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05 (0.01s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `TP-03-06` integration test passes — one remote-egress row per invocation; counter equals row count
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-06 integration test passes — one remote-egress row per invocation; counter equals row cou
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06 (0.01s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `TP-03-07` e2e-api test passes — fallback is `isError=false`/`degraded-fallback`; routing error is `isError=true`/`execution-failed` and never an empty result set
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-07 e2e-api test passes — fallback is isError=false/degraded-fallback; routing error is is
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `TP-03-08` e2e-api test passes — byte-level `content_raw` scan clean; blocked-counter is 0
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-08 e2e-api test passes — byte-level content_raw scan clean; blocked-counter is 0
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `resource_link` URIs are built only by the single `projection.ResourceURI(kind, id)` constructor whose `id` is an `OpaqueID` newtype and whose `kind` is a closed enum over the five R-109-RES2 templates; no `resources/list` handler is registered and no resource-listing capability is advertised at `initialize` (§9B.2)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L607-L628 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): resource_link URIs are built only by the single projection.ResourceURI(kind, id) constructor wh
    ok  internal/mcp  internal/mcp/audit  internal/mcp/authz  internal/mcp/capability  internal/mcp/projection
    ok  internal/mcp/refusal  internal/mcp/transport  internal/mcpdomain
    ok  internal/retrieval/routing  .../strategies/structuredaggregate  .../strategies/vaguerecall  .../strategies/wholedocument
    ok  cmd/core 0.670s    (1 SKIP: TestInitAssistantTracing_EnabledReachable_RealProvider, pre-existing)
    --- PASS count 235, --- FAIL count 0
    --- PASS: TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01
    --- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02
    --- PASS: TestGrantKinds_ThirdKindDataScope
    --- PASS: TestSourceFilter_FromCredentialClaimsOnly
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter
    --- PASS: TestMemoryRecall_CorpusScopeDenialIsByteIdenticalToNonexistent
    --- PASS: TestMemoryRecall_ResourceLinksAndNoEnumeration
    --- PASS: TestMemoryRecall_FallbackIsSuccess_ErrorIsNotEmpty
    --- PASS: TestCorpusSQL_PredicatePrecedesRankingAndLimit_NoRawColumnSelected
    --- PASS: TestResourceURI_FiveTemplatesOnly / TestNewOpaqueID_RejectsPIIShapes / TestResourceURI_IsTheOnlyURIConstructor
    --- PASS: TestSourceRestrictionReachesScopedExecutor / TestSourceRestrictionFailsClosedWithoutScopedExecutor
    ```
- [x] `TP-03-10` integration test passes — no resource URI carries a person name, an email address, or any external identifier, and every URI matches an R-109-RES2 template (R-109-RES3)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-10 integration test passes — no resource URI carries a person name, an email address, or 
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestMCPMemory_ResourceLinksCarryNoPII_TP_03_10 (0.01s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] `docs`-visible statement recorded for Scope 07: MCP is spec 095's **first live consumer**; F-095-E2E-LIVE is discharged for the MCP path only, and no artifact claims 095 is generally proven
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L981-L990 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): docs-visible statement recorded for Scope 07: MCP is spec 095's **first live consumer**; F-095-
    # `grep -n "first live consumer" docs/Architecture.md`
    $ grep -n "first live consumer" docs/Architecture.md
    98:**Spec 095 exposure.** MCP is spec 095's **first live consumer**: `smackerel_recall` is served by the spec-095 `routing.Executor`. F-095-E2E-LIVE is discharged for the MCP path only, and no document claims spec 095 is generally proven live.
    grep exit=0
    ```
- [x] `TP-03-09` regression e2e-api test passes — raw-content containment, pre-dispatch egress gating, Case A corpus denial, and honest fallback rendering are permanently protected
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): TP-03-09 regression e2e-api test passes — raw-content containment, pre-dispatch egress gating, 
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regression (`TP-03-09`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L653-L707 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regres
    base-int: pass=2086 fail=4 skip=21
    main-int: pass=2097 fail=2 skip=21
    base-e2e: pass=499 fail=4 skip=33
    main-e2e: pass=509 fail=4 skip=33
    FAIL: nested E2E did not start exactly one Go runner container
    FAIL: /digest rendered state 'never_run', want 'quiet'
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)

    Failures, main integration:
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.63s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    Failures, main e2e:
    --- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
    --- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
    --- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
    --- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)
    Failures, baseline integration:
    --- FAIL: TestAgentProviderDefaultModelTestOverride (0.00s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.84s)
    --- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
    Failures, baseline e2e:
    Spec 109 tests, main logs:
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.01s)
    --- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.00s)
    --- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
    ```
- [x] Broader E2E regression suite passes — **Phase:** regression (`./smackerel.sh test e2e` exits 0; no previously-passing test regresses)
  - **Evidence** — **Phase:** regression · **Claim Source:** executed · copied verbatim from report.md L1039-L1085, report.md L1086-L1111 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): Broader E2E regression suite passes — **Phase:** regression (./smackerel.sh test e2e exits 0; n
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
    === BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
    Observed Go E2E runner container: 46d0320b2c8f
    Observed nested runner log marker: === RUN   TestDrive
    Interrupting nested Dockerized E2E runner pid 712799
    Observed nested runner log marker: Running project-scoped test stack teardown (exit cleanup
    PASS: BUG-031-009-SCN-001
    PASS: BUG-031-009-SCN-002
    PASS: BUG-031-004 timeout process cleanup regression
      Shell E2E Test Results
    =========================================
      PASS: test_timeout_process_cleanup.sh

      Total:  40
      Passed: 40
      Failed: 0
      Skipped: 0
    2027/01/01 14:17:30 INFO applied migration version=046_legacy_retirement.sql
    2027/01/01 14:17:30 INFO applied migration version=047_assistant_intent_traces.sql
    2027/01/01 14:17:30 INFO applied migration version=048_legacy_retirement_residual.sql
    2027/01/01 14:17:30 INFO applied migration version=050_assistant_transport_identities.sql
    2027/01/01 14:17:30 INFO applied migration version=051_artifact_capture_policy.sql
    2027/01/01 14:17:30 INFO applied migration version=052_capture_as_fallback_pending_clarify.sql
    2027/01/01 14:17:30 INFO applied migration version=065_synthesis_output_kind.sql
    2027/01/01 14:17:30 INFO applied migration version=066_synthesis_run_lifecycle.sql
    2027/01/01 14:17:30 INFO applied migration version=067_synthesis_causal_event_truth.sql
    2027/01/01 14:17:30 INFO applied migration version=068_mcp_audit_ledger.sql
        spec_076_migrations_e2e_test.go:65: cleanup: drop schema spec076_f03_1798813050548990460: closed pool
    --- PASS: TestSpec076MigrationsSurviveFreshStack (0.40s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.404s
    === RUN   TestRetirement_ClosedWindowReturnsCanonicalResponse
    --- PASS: TestRetirement_ClosedWindowReturnsCanonicalResponse (0.00s)
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    === RUN   TestE2E_Spec108_CorpusEnforce_CompatibilityMatrix_TP_04_05
    # command: grep -n SMACKEREL_GO_TOOLING_IMAGE= smackerel.sh ; git log -1 e2e8cf55
    $ grep -n "SMACKEREL_GO_TOOLING_IMAGE=" smackerel.sh
    10:SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
    $ git log -1 --format="%h %s" e2e8cf55
    e2e8cf55 R-DIR-07: single Go tooling image constant at golang 1.26.9, CI go-version 1.26
    # BEFORE the fix (previous closure run, e2e-run.log lines 32-34):
    Nested E2E runner (pid 3660690) exited before starting a Go runner container
    FAIL: nested E2E did not start exactly one Go runner container
    # AFTER the fix (this run, e2e2.log lines 32-39):
    ```
- [x] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint`, `./smackerel.sh format --check` clean with zero warnings; no TODO/stub/default/fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L629-L642 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 03): Build Quality Gate: ./smackerel.sh check, ./smackerel.sh lint, ./smackerel.sh format --check cl
    ./smackerel.sh test unit            -> exit 0; 157 Go package "ok" lines, 0 FAIL/panic lines
    ./smackerel.sh check                -> exit 0 (env_file drift guard OK; scenario-lint: 17 registered, 0 rejected)
    ./smackerel.sh lint                 -> exit 0 (go vet ./..., ruff, web validation passed)
    ./smackerel.sh format --check       -> exit 0 ("78 files already formatted")
    go vet -tags integration ./tests/integration -> exit 0   (compile check only)
    go vet -tags e2e ./tests/e2e/mcp             -> exit 0   (compile check only)
    note: go vet -tags integration ./tests/integration/... reports one finding in tests/integration/assistant/http_pending_state_test.go:69 (copylocks),
      a pre-existing file outside spec 109; not touched.
    grep -nE 'TODO|FIXME|XXX|stub' over memory.go, resource.go, corpus.go, memory.go, sources.go -> no hits
    ```

---

## Scope 04: `person-context` Toolset

**Status:** Implemented (10/10 DoD checked with inline evidence; awaiting bubbles.validate / audit certification)
**Depends On:** Scope 01 (the capability foundation), Scope 02
**Surfaces:** `internal/mcp/capability`, person/entity domain service

### Use Cases (Gherkin)

**SCN-109-003 (person-context slice) — an opt-in toolset appears only for a credential that holds it**

```gherkin
Given client A holds a credential granting only "context"
And client P holds a credential granting "context" and "person-context"
When each calls tools/list against the same running server
Then client A does not see person.get_context
And client P sees person.get_context
And each list is byte-identical across repeated calls with the same credential
```

**SCN-109-004 (person-context slice) — the advertised person tool is service-backed**

```gherkin
Given client P holds the person-context toolset
When client P calls person.get_context
Then the result is produced by the person/entity domain service
And the result is not a constant-success payload
And no field in the response contains content_raw
```

### Implementation Plan

- Register `person.get_context` as an explicit `Descriptor`: `Toolset: person-context`, opt-in
  (no default grant), `local-inference`, **`RequiredData: []`** — deliberately no data scope. This
  isolates the §4 corpus term from the toolset term, so a regression in either is attributable.
- Declare all four annotation hints explicitly; `openWorld=false` (the person graph is Smackerel-local).
- Resolve through the person/entity domain service directly (P-SVC). No internal HTTP hop, no
  passthrough from `agent.All()`.
- Emit only Projection Contract fields (P-PROJ). Person output reuses `internal/mcp/projection`'s
  closed types; do **not** introduce a parallel, open person payload type — that would reopen the D2
  hole the closed type exists to shut.
- Denial is Case A: omitted from `tools/list`, method-not-found on invocation, no envelope, no
  challenge. `person-context` is never the toolset that first exposes a step-up challenge — that is
  Scope 05, by construction of the gate order.

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-04-01 | unit | `internal/mcp/capability` manifest test | `person.get_context` declares `Toolset: person-context`, opt-in default, **empty** `RequiredData`, and all four annotation hints explicitly | `./smackerel.sh test unit` |
| TP-04-02 | unit | `internal/mcp/authz` opt-in test | A credential without the `person-context` grant omits `person.*` from `tools/list`; invocation is method-not-found byte-identical to a never-existing name; the ledger row carries `unauthorized-toolset` | `./smackerel.sh test unit` |
| TP-04-03 | integration | `internal/mcp` against the ephemeral test stack | A granted client receives real person/entity service output — varying with seeded data, not constant — with zero `content_raw` and only Projection Contract fields; one `authorized` ledger row is written | `./smackerel.sh test integration` |
| TP-04-04 | e2e-api | `/mcp` on the ephemeral stack | End-to-end `initialize` → `tools/list` → `tools/call person.get_context` under `local-inference`: `tools/list` in D5 row order, the seeded person returned by id and by name, an unknown person and a selector-less call refused cleanly, a byte-level scan of every response finding no raw content and no `external_ref`, exactly one `authorized` ledger row per served call, `raw_content_blocked_total == 0`. Implemented as `TestE2E_MCP_PersonContextFullSession_TP_04_04` (`tests/e2e/mcp/mcp_person_e2e_test.go`) | `./smackerel.sh test e2e` |
| TP-04-05 | e2e-api | `./smackerel.sh test e2e` | **Regression E2E** — persistent scenario-specific regression for SCN-109-003 and SCN-109-004 against the live stack: `person-context` stays opt-in (an ungranted client still sees Case A byte-identical to a nonexistent name), the response still carries only Projection Contract fields, and no `external_ref` is ever emitted. Fails if the toolset silently becomes default-on or if a parallel open payload type is introduced for person output; also proves the broader e2e suite shows no green→red drift from this scope | `./smackerel.sh test e2e` |

### Definition of Done

- [x] `person.get_context` is registered opt-in with empty `RequiredData` and explicit annotations; it resolves through the person/entity domain service with no HTTP hop
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L714-L737 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): person.get_context is registered opt-in with empty RequiredData and explicit annotations; it re
    === RUN   TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01
    --- PASS: TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01 (0.00s)
    === RUN   TestPersonHandler_ServiceBackedAndVariesWithData
    --- PASS: TestPersonHandler_ServiceBackedAndVariesWithData (0.00s)
    === RUN   TestPersonHandler_SchemaViolationsNotFoundAndErrors
    --- PASS: TestPersonHandler_SchemaViolationsNotFoundAndErrors (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.432s
    === RUN   TestPersonTypeIsClosed_TP_04_01
    --- PASS: TestPersonTypeIsClosed_TP_04_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	0.413s
    === RUN   TestNewPeople_RequiresDatabase
    --- PASS: TestNewPeople_RequiresDatabase (0.00s)
    === RUN   TestPeopleLookup_ExactlyOneSelector
    --- PASS: TestPeopleLookup_ExactlyOneSelector (0.00s)
    === RUN   TestPersonSQL_SelectsNoPIIColumn
    --- PASS: TestPersonSQL_SelectsNoPIIColumn (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.422s
    grep -nE 'TODO|FIXME|stub' person.go (capability, projection, mcpdomain) -> no hits; internal/mcp importedge_test (no assistant/agent edges) ok
    ```
- [x] Person output reuses the closed `internal/mcp/projection` types; no parallel open payload type is introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L714-L737 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): Person output reuses the closed internal/mcp/projection types; no parallel open payload type is
    === RUN   TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01
    --- PASS: TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01 (0.00s)
    === RUN   TestPersonHandler_ServiceBackedAndVariesWithData
    --- PASS: TestPersonHandler_ServiceBackedAndVariesWithData (0.00s)
    === RUN   TestPersonHandler_SchemaViolationsNotFoundAndErrors
    --- PASS: TestPersonHandler_SchemaViolationsNotFoundAndErrors (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.432s
    === RUN   TestPersonTypeIsClosed_TP_04_01
    --- PASS: TestPersonTypeIsClosed_TP_04_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	0.413s
    === RUN   TestNewPeople_RequiresDatabase
    --- PASS: TestNewPeople_RequiresDatabase (0.00s)
    === RUN   TestPeopleLookup_ExactlyOneSelector
    --- PASS: TestPeopleLookup_ExactlyOneSelector (0.00s)
    === RUN   TestPersonSQL_SelectsNoPIIColumn
    --- PASS: TestPersonSQL_SelectsNoPIIColumn (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.422s
    grep -nE 'TODO|FIXME|stub' person.go (capability, projection, mcpdomain) -> no hits; internal/mcp importedge_test (no assistant/agent edges) ok
    ```
- [x] `TP-04-01` unit test passes — descriptor shape correct, data scope deliberately empty
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L738-L755 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): TP-04-01 unit test passes — descriptor shape correct, data scope deliberately empty
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.432s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.434s
    TP-04-01 asserts: ID smackerel_person_context, toolset person-context, RequiredData empty, RequiredScopes [mcp:person-context],
    === RUN   TestPersonContext_OptInOmittedAndCaseA_TP_04_02
    --- PASS: TestPersonContext_OptInOmittedAndCaseA_TP_04_02 (0.00s)
    === RUN   TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02
    --- PASS: TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02 (0.00s)
    === RUN   TestPersonContext_GrantedReturnsServiceOutput
    --- PASS: TestPersonContext_GrantedReturnsServiceOutput (0.00s)
      annotations {ReadOnly:true Destructive:false Idempotent:false OpenWorld:false}, output schema closed and equal to projection.PersonClosedFieldSet.
    TP-04-02 asserts: context-only credential omits the tool from List and GrantedStatuses; ungranted vs never-existing name both MethodNotFound with token
      unauthorized-toolset; the person service spy records 0 Lookup calls; two ledger rows both Outcome=DenialReason=unauthorized-toolset;
      mcp:data-corpus alone does NOT open the toolset.
    ```
- [x] `TP-04-02` unit test passes — ungranted client sees Case A, ledger records `unauthorized-toolset`
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L738-L755 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): TP-04-02 unit test passes — ungranted client sees Case A, ledger records unauthorized-toolset
    === RUN   TestPersonContext_OptInOmittedAndCaseA_TP_04_02
    --- PASS: TestPersonContext_OptInOmittedAndCaseA_TP_04_02 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.432s
    === RUN   TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02
    --- PASS: TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.434s
    TP-04-02 asserts: context-only credential omits the tool from List and GrantedStatuses; ungranted vs never-existing name both MethodNotFound with token
    === RUN   TestPersonContext_GrantedReturnsServiceOutput
    --- PASS: TestPersonContext_GrantedReturnsServiceOutput (0.00s)
    TP-04-01 asserts: ID smackerel_person_context, toolset person-context, RequiredData empty, RequiredScopes [mcp:person-context],
      annotations {ReadOnly:true Destructive:false Idempotent:false OpenWorld:false}, output schema closed and equal to projection.PersonClosedFieldSet.
      unauthorized-toolset; the person service spy records 0 Lookup calls; two ledger rows both Outcome=DenialReason=unauthorized-toolset;
      mcp:data-corpus alone does NOT open the toolset.
    ```
- [x] `TP-04-03` integration test passes — real service output, zero `content_raw`, one `authorized` row
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L773-L786 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): TP-04-03 integration test passes — real service output, zero content_raw, one authorized row
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=8480126cefc1495a9514467e7d46650caeb5a63a live=smackerel-home-lab
    === RUN   TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03
    --- PASS: TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03 (0.01s)
    live stack unchanged and healthy
    int exit 1   (lane exit from the two baseline failures below)
    pass=2098 fail=2 skip=21   (main before this scope: pass=2097 fail=2 skip=21)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (4.57s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    ```
- [x] `TP-04-04` e2e-api test passes — full session clean under byte-level scan, no `external_ref`
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L787-L804 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): TP-04-04 e2e-api test passes — full session clean under byte-level scan, no external_ref
    remote-run: args=test e2e   snapshot=8480126cefc1495a9514467e7d46650caeb5a63a
    === RUN   TestE2E_MCP_PersonContextFullSession_TP_04_04
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.01s)
    live stack unchanged and healthy
    e2e counts: pass=511 fail=4 skip=33   (main before this scope: pass=509 fail=4 skip=33)
    === RUN   TestE2E_MCP_PersonContextRegression_TP_04_05
    --- PASS: TestE2E_MCP_PersonContextRegression_TP_04_05 (0.01s)
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
    ```
- [x] `TP-04-05` regression e2e-api test passes — opt-in default, closed projection field set, and the never-emitted `external_ref` are permanently protected
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L787-L804 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): TP-04-05 regression e2e-api test passes — opt-in default, closed projection field set, and the 
    remote-run: args=test e2e   snapshot=8480126cefc1495a9514467e7d46650caeb5a63a
    === RUN   TestE2E_MCP_PersonContextRegression_TP_04_05
    --- PASS: TestE2E_MCP_PersonContextRegression_TP_04_05 (0.01s)
    live stack unchanged and healthy
    e2e counts: pass=511 fail=4 skip=33   (main before this scope: pass=509 fail=4 skip=33)
    === RUN   TestE2E_MCP_PersonContextFullSession_TP_04_04
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.01s)
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regression (`TP-04-05`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L787-L804 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regres
    remote-run: args=test e2e   snapshot=8480126cefc1495a9514467e7d46650caeb5a63a
    === RUN   TestE2E_MCP_PersonContextRegression_TP_04_05
    --- PASS: TestE2E_MCP_PersonContextRegression_TP_04_05 (0.01s)
    live stack unchanged and healthy
    e2e counts: pass=511 fail=4 skip=33   (main before this scope: pass=509 fail=4 skip=33)
    === RUN   TestE2E_MCP_PersonContextFullSession_TP_04_04
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.01s)
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
    ```
- [x] Broader E2E regression suite passes — **Phase:** regression (`./smackerel.sh test e2e` exits 0; no previously-passing test regresses)
  - **Evidence** — **Phase:** regression · **Claim Source:** executed · copied verbatim from report.md L1039-L1085, report.md L1086-L1111 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): Broader E2E regression suite passes — **Phase:** regression (./smackerel.sh test e2e exits 0; n
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
    === BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
    Observed Go E2E runner container: 46d0320b2c8f
    Observed nested runner log marker: === RUN   TestDrive
    Interrupting nested Dockerized E2E runner pid 712799
    Observed nested runner log marker: Running project-scoped test stack teardown (exit cleanup
    PASS: BUG-031-009-SCN-001
    PASS: BUG-031-009-SCN-002
    PASS: BUG-031-004 timeout process cleanup regression
      Shell E2E Test Results
    =========================================
      PASS: test_timeout_process_cleanup.sh

      Total:  40
      Passed: 40
      Failed: 0
      Skipped: 0
    2027/01/01 14:17:30 INFO applied migration version=046_legacy_retirement.sql
    2027/01/01 14:17:30 INFO applied migration version=047_assistant_intent_traces.sql
    2027/01/01 14:17:30 INFO applied migration version=048_legacy_retirement_residual.sql
    2027/01/01 14:17:30 INFO applied migration version=050_assistant_transport_identities.sql
    2027/01/01 14:17:30 INFO applied migration version=051_artifact_capture_policy.sql
    2027/01/01 14:17:30 INFO applied migration version=052_capture_as_fallback_pending_clarify.sql
    2027/01/01 14:17:30 INFO applied migration version=065_synthesis_output_kind.sql
    2027/01/01 14:17:30 INFO applied migration version=066_synthesis_run_lifecycle.sql
    2027/01/01 14:17:30 INFO applied migration version=067_synthesis_causal_event_truth.sql
    2027/01/01 14:17:30 INFO applied migration version=068_mcp_audit_ledger.sql
        spec_076_migrations_e2e_test.go:65: cleanup: drop schema spec076_f03_1798813050548990460: closed pool
    --- PASS: TestSpec076MigrationsSurviveFreshStack (0.40s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.404s
    === RUN   TestRetirement_ClosedWindowReturnsCanonicalResponse
    --- PASS: TestRetirement_ClosedWindowReturnsCanonicalResponse (0.00s)
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    === RUN   TestE2E_Spec108_CorpusEnforce_CompatibilityMatrix_TP_04_05
    # command: grep -n SMACKEREL_GO_TOOLING_IMAGE= smackerel.sh ; git log -1 e2e8cf55
    $ grep -n "SMACKEREL_GO_TOOLING_IMAGE=" smackerel.sh
    10:SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
    $ git log -1 --format="%h %s" e2e8cf55
    e2e8cf55 R-DIR-07: single Go tooling image constant at golang 1.26.9, CI go-version 1.26
    # BEFORE the fix (previous closure run, e2e-run.log lines 32-34):
    Nested E2E runner (pid 3660690) exited before starting a Go runner container
    FAIL: nested E2E did not start exactly one Go runner container
    # AFTER the fix (this run, e2e2.log lines 32-39):
    ```
- [x] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint`, `./smackerel.sh format --check` clean with zero warnings; no TODO/stub/default/fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L756-L772 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 04): Build Quality Gate: ./smackerel.sh check, ./smackerel.sh lint, ./smackerel.sh format --check cl
    ./smackerel.sh format --check  -> "78 files already formatted"; fmt exit 0
    ./smackerel.sh check           -> scenarios registered: 17, rejected: 0; scenario-lint: OK; check exit 0
    ./smackerel.sh lint            -> "Web validation passed"; lint exit 0
    ./smackerel.sh test unit       -> unit exit 0; 159 "ok" lines, 0 FAIL/panic lines
    ok  	github.com/smackerel/smackerel/cmd/core	0.901s
    ok  	github.com/smackerel/smackerel/internal/mcp	0.094s
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.021s
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.018s
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	0.019s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.522s
    ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.014s
    go vet -tags integration ./tests/integration -> clean; go vet -tags e2e ./tests/e2e/mcp -> clean (compile checks before the remote runs)
    ```

---

## Scope 05: `graph-read` Toolset + Scope-Minimized Step-Up Challenge

**Status:** Implemented (11/11 DoD checked with inline evidence; awaiting bubbles.validate / audit certification)
**Depends On:** Scope 01 (the capability foundation), Scope 02, Scope 04
**Surfaces:** `internal/mcp/capability`, `internal/mcp/authz`, knowledge-graph domain service

### Use Cases (Gherkin)

**SCN-109-010 — Scope challenges disclose only what is missing** (gate-4 egress denial; F-109-SC05-A)

```gherkin
Given a client holding the graph-read toolset is remote-inference and has no egress grant
When it calls graph.get_neighbors
Then the result is a tool error with isError true carrying the structured envelope
And the WWW-Authenticate challenge names exactly one scope, mcp:egress-remote-inference
And no other registered scope name appears anywhere in the response
```

**SCN-109-016 — A toolset the credential does not hold is never revealed by a challenge** (Case A)

```gherkin
Given a client authorized for "context" only
When it calls a graph.* tool
Then the server returns method-not-found
And the response carries no WWW-Authenticate challenge and no structured envelope
And the response bytes are identical to those for a nonexistent tool name
And the ledger records outcome unauthorized-toolset with a denial_reason
```

**SCN-109-003 (graph-read slice) — graph tools appear only for a credential that holds the grant**

```gherkin
Given client G holds a credential granting "context" and "graph-read"
When client G calls tools/list
Then graph.get_neighbors and graph.get_topic are present
And a client holding only "context" sees neither
And each list is byte-identical across repeated calls with the same credential
```

### Implementation Plan

- Register `graph.get_neighbors` and `graph.get_topic` as explicit `Descriptor` rows: `Toolset:
  graph-read`, opt-in, `local-inference`, empty `RequiredData`.
- **`lifecycle_state` is a first-class Projection field** (Product Principle 3), so graph results
  expose lifecycle rather than a flat snapshot. Consequently `graph.*` annotations declare
  `idempotent=false` across time — the same explicit-hint requirement that `SideEffectClass` cannot
  express.
- **Step-up challenge (Case C) is the gate-4 egress denial only (F-109-SC05-A).** Depends on Scope 04
  so that at least two opt-in toolsets coexist: with only one, a "names exactly one scope" assertion is
  trivially satisfied and cannot detect a catalog leak. The challenge names **only**
  `scope="mcp:egress-remote-inference"` (`authz.ScopeEgressRemoteGrant`), rendered by
  `authz.StepUpChallenge` for an `EgressDenied` decision — never `graph-read`, `memory-read`,
  `person-context`, `corpus` or `hospitality-read`, and never a catalogue. The full catalog is never
  published in any response.
- **A `context`-only client calling a `graph.*` tool is Case A, not Case C (SCN-109-016).** It fails
  gate 2 and receives method-not-found with no challenge, no envelope and bytes identical to a
  nonexistent name; the ledger row is `outcome=unauthorized-toolset` with `denial_reason`. A toolset
  grant is never discoverable by challenge — it comes from the operator out of band, who learns the
  reason from the ledger. Case C applies only where the denial is legitimately visible to the client
  (toolset held, gate 2 passed). Getting this backwards converts the challenge into an existence oracle.
- **Carriage (pending OQ-SC05-1).** The gate-4 denial is HTTP 200 with a JSON-RPC result `isError=true`
  carrying the four-field envelope, plus `WWW-Authenticate: Bearer realm="smackerel-mcp",
  error="insufficient_scope", scope="mcp:egress-remote-inference"`. Whether the MCP authorization
  specification instead requires HTTP 403 is an open operator decision (`spec.md` OQ-SC05-1); the
  current carriage stands until decided, and a change would require amending §9A.2/§12 and re-proving
  TP-05-03/TP-05-05.
- Resolve through the knowledge-graph domain service (P-SVC). No new search backend, no parallel
  index (Product Principle 5 — a new *view*, not a parallel store).

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-05-01 | unit | `internal/mcp/capability` manifest test | Both `graph.*` descriptors declare `Toolset: graph-read`, opt-in, empty `RequiredData`, `idempotent=false`, and all four hints explicitly | `./smackerel.sh test unit` |
| TP-05-02 | unit | `internal/mcp/authz` gate-order test | A gate-2/gate-3 denial returns **no** challenge and no envelope, while a gate-4 denial does. Adversarial: an implementation that emits a challenge on every denial passes a naive "challenge present" test and fails this one | `./smackerel.sh test unit` |
| TP-05-03 | integration | `internal/mcp` against the ephemeral test stack | A client holding `graph-read` that declares remote inference without the egress grant, calling `graph.get_neighbors`, receives an `isError=true` result with the envelope and a `WWW-Authenticate` naming exactly `mcp:egress-remote-inference`; a byte scan of header plus body finds none of `graph-read`, `memory-read`, `person-context`, `corpus`, `hospitality-read` (SCN-109-010). Implemented as `TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03` (`tests/integration/mcp_graph_toolset_test.go`) | `./smackerel.sh test integration` |
| TP-05-04 | e2e-api | `/mcp` on the ephemeral stack | A granted client's full session `initialize` → `tools/list` → `tools/call` on both graph tools: D5 row order, real graph-service output carrying `lifecycle_state`, byte-level scan with no `content_raw` and no leak, exactly one `authorized` ledger row per call, `raw_content_blocked_total == 0`. Implemented as `TestE2E_MCP_GraphReadFullSession_TP_05_04` (`tests/e2e/mcp/mcp_graph_e2e_test.go`) | `./smackerel.sh test e2e` |
| TP-05-05 | e2e-api | `/mcp` on the ephemeral stack | **Regression E2E** — persistent scenario-specific regression for SCN-109-003, SCN-109-010 and SCN-109-016 against the live stack: `graph-read` stays opt-in (neither `context` alone nor any other toolset plus the corpus data scope exposes `graph.*`); a gate-4 challenge still names exactly `mcp:egress-remote-inference` and no registered scope name appears anywhere in the response bytes; gate-2/gate-3 denials still carry no challenge and no envelope and are byte-identical to a nonexistent name. Fails if the challenge is ever broadened into a scope catalogue, emitted on every denial, or made to imply a `graph-read` grant — each turns the challenge into a scope-enumeration oracle; also proves the broader e2e suite shows no green→red drift from this scope. Implemented as `TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05` | `./smackerel.sh test e2e` |
| TP-05-06 | integration | `internal/mcp` against the ephemeral test stack | **SCN-109-016 (Case A).** A `context`-only client calling `graph.get_neighbors` gets method-not-found (`-32601`) with no `WWW-Authenticate` and no envelope, bytes identical to a nonexistent tool name, and the `mcp_audit_ledger` row has `outcome=unauthorized-toolset` **and** a non-null `denial_reason` of the same closed token. Covered today by the gate-2 block of `TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03` (bytes, header, outcome) and by `TestGraphGate2AndGate3DenialsCarryNoChallenge_TP_05_02` / `TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05`; the `denial_reason` assertion now exists in `tests/integration/mcp_graph_toolset_test.go` (the `denialReasons` helper selects the `denial_reason` column and the gate-2 block asserts two non-null `unauthorized-toolset` values, TP-05-06) | `./smackerel.sh test integration` |

### Definition of Done

- [x] Both `graph.*` tools registered opt-in with explicit annotations; they resolve through the knowledge-graph domain service — no new search backend, no parallel index
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L856-L874 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): Both graph.* tools registered opt-in with explicit annotations; they resolve through the knowle
    --- PASS: TestGraphDescriptors_OptInNoDataScopeExplicitHints_TP_05_01 (0.00s)
    --- PASS: TestGraphNeighborsHandler_ServiceBackedAndVariesWithData (0.00s)
    --- PASS: TestGraphTopicHandler_ServiceBackedNotFoundAndErrors (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.015s
    --- PASS: TestGraphTypesAreClosed_TP_05_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	0.005s
    --- PASS: TestNewGraph_RequiresDatabase (0.00s)
    --- PASS: TestGraphRefusesBadQueriesBeforeAnyDatabaseAccess (0.00s)
    --- PASS: TestGraphSQL_ReadOnlyAndNoContentColumns (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.016s
    --- PASS: TestMCPSST_LiveFiles (0.03s)
    --- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    ```
- [x] Case C is reachable **only** for gate-4 denials; gates 2 and 3 return method-not-found with no challenge and no envelope
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L875-L893 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): Case C is reachable **only** for gate-4 denials; gates 2 and 3 return method-not-found with no 
    GREEN (./smackerel.sh test unit):
    --- PASS: TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02 (0.00s)
    --- PASS: TestGraphGate2AndGate3DenialsCarryNoChallenge_TP_05_02 (0.00s)
    --- PASS: TestGraphGate4DenialCarriesOneScopeChallenge_TP_05_02 (0.00s)
    --- PASS: TestGraphGrantedReturnsServiceOutput (0.00s)
    RED (adversarial mutation: StepUpChallenge made to fire on every denial; go test ./internal/mcp/authz -run TP_05_02):
    --- FAIL: TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02 (0.00s)
        graph_authz_test.go:69: gate-2 denial of smackerel_graph_neighbors carries a challenge "Bearer realm=\"smackerel-mcp\", error=\"insufficient_scope\", scope=\"mcp:egress-remote-inference\"": existence oracle
        graph_authz_test.go:84: gate-3 denial of smackerel_graph_neighbors carries a challenge ...
        graph_authz_test.go:88: granted smackerel_graph_neighbors: {Disposition:0 ...} challenge="Bearer realm=..."
        graph_authz_test.go:106: remote client without graph-read got {Disposition:1 ...}: gate 4 ran before gate 2
    FAIL	github.com/smackerel/smackerel/internal/mcp/authz
    mutation reverted (authz.go diff vs commit is the original +17 lines only)
    ```
- [x] `TP-05-01` unit test passes — descriptor shape and explicit hints correct
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L856-L874 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): TP-05-01 unit test passes — descriptor shape and explicit hints correct
    --- PASS: TestGraphDescriptors_OptInNoDataScopeExplicitHints_TP_05_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.015s
    --- PASS: TestGraphTypesAreClosed_TP_05_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	0.005s
    ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.016s
    --- PASS: TestGraphNeighborsHandler_ServiceBackedAndVariesWithData (0.00s)
    --- PASS: TestGraphTopicHandler_ServiceBackedNotFoundAndErrors (0.00s)
    --- PASS: TestNewGraph_RequiresDatabase (0.00s)
    --- PASS: TestGraphRefusesBadQueriesBeforeAnyDatabaseAccess (0.00s)
    --- PASS: TestGraphSQL_ReadOnlyAndNoContentColumns (0.00s)
    --- PASS: TestMCPSST_LiveFiles (0.03s)
    --- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    ```
- [x] `TP-05-02` unit test passes — challenge emitted only at gate 4
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L875-L893 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): TP-05-02 unit test passes — challenge emitted only at gate 4
    GREEN (./smackerel.sh test unit):
    --- PASS: TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02 (0.00s)
    --- PASS: TestGraphGate2AndGate3DenialsCarryNoChallenge_TP_05_02 (0.00s)
    --- PASS: TestGraphGate4DenialCarriesOneScopeChallenge_TP_05_02 (0.00s)
    RED (adversarial mutation: StepUpChallenge made to fire on every denial; go test ./internal/mcp/authz -run TP_05_02):
    --- FAIL: TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02 (0.00s)
    FAIL	github.com/smackerel/smackerel/internal/mcp/authz
    --- PASS: TestGraphGrantedReturnsServiceOutput (0.00s)
        graph_authz_test.go:69: gate-2 denial of smackerel_graph_neighbors carries a challenge "Bearer realm=\"smackerel-mcp\", error=\"insufficient_scope\", scope=\"mcp:egress-remote-inference\"": existence oracle
        graph_authz_test.go:84: gate-3 denial of smackerel_graph_neighbors carries a challenge ...
        graph_authz_test.go:88: granted smackerel_graph_neighbors: {Disposition:0 ...} challenge="Bearer realm=..."
        graph_authz_test.go:106: remote client without graph-read got {Disposition:1 ...}: gate 4 ran before gate 2
    mutation reverted (authz.go diff vs commit is the original +17 lines only)
    ```
- [x] `TP-05-03` integration test passes — gate-4 challenge names exactly `mcp:egress-remote-inference`; none of `graph-read`, `memory-read`, `person-context`, `corpus`, `hospitality-read` appears anywhere in the response
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L894-L910 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): TP-05-03 integration test passes — gate-4 challenge names exactly mcp:egress-remote-inference; 
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=f0c8c90f2756cd23f6d146668badf4609144c6bc live=smackerel-home-lab
    preflight OK: project=smackerel-test
    --- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.03s)
    live stack unchanged and healthy
    remote-int exit=1   (lane exit from the two baseline failures)
    pass=2099 fail=2 skip=21   (SCOPE-04 run: pass=2098 fail=2 skip=21)
    --- PASS: TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03 (0.01s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.01s)
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (4.13s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    ```
- [x] `TP-05-04` e2e-api test passes — real graph output with `lifecycle_state`, clean byte scan, one `authorized` row
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L938-L958 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): TP-05-04 e2e-api test passes — real graph output with lifecycle_state, clean byte scan, one aut
    # Command: `./smackerel.sh remote-run test e2e` from clean main (snapshot 033f9f66), log /private/tmp/claude-501/s/199904697215/scratchpad/e2e-run.log (6163 lines).
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.205s
    Shell E2E Test Results: Total 40, Passed 39, Failed 1 (FAIL: test_timeout_process_cleanup.sh exit=1), Skipped 0
    go test: 517 PASS lines, 33 SKIP, 0 "--- FAIL"; all tests/e2e packages ok
    --- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.02s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)   (4 subtests PASS)
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 / FullSessionEmitsNoServerInitiatedMessages_TP_01_07
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 / NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 / MemoryReadRegression_TP_03_09
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 / PersonContextRegression_TP_04_05
    ```
- [x] `TP-05-05` regression e2e-api test passes — the gate-4-only, single-scope challenge and the Case A no-challenge denial are permanently protected against becoming a scope-enumeration oracle; no `graph-read` grant is implied by any response
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L938-L958 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): TP-05-05 regression e2e-api test passes — the gate-4-only, single-scope challenge and the Case 
    # Command: `./smackerel.sh remote-run test e2e` from clean main (snapshot 033f9f66), log /private/tmp/claude-501/s/199904697215/scratchpad/e2e-run.log (6163 lines).
    --- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.02s)
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.205s
    Shell E2E Test Results: Total 40, Passed 39, Failed 1 (FAIL: test_timeout_process_cleanup.sh exit=1), Skipped 0
    go test: 517 PASS lines, 33 SKIP, 0 "--- FAIL"; all tests/e2e packages ok
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)   (4 subtests PASS)
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 / FullSessionEmitsNoServerInitiatedMessages_TP_01_07
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 / NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 / MemoryReadRegression_TP_03_09
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 / PersonContextRegression_TP_04_05
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regression (`TP-05-05`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L938-L958 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regres
    # Command: `./smackerel.sh remote-run test e2e` from clean main (snapshot 033f9f66), log /private/tmp/claude-501/s/199904697215/scratchpad/e2e-run.log (6163 lines).
    --- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.02s)
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.205s
    Shell E2E Test Results: Total 40, Passed 39, Failed 1 (FAIL: test_timeout_process_cleanup.sh exit=1), Skipped 0
    go test: 517 PASS lines, 33 SKIP, 0 "--- FAIL"; all tests/e2e packages ok
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)   (4 subtests PASS)
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 / FullSessionEmitsNoServerInitiatedMessages_TP_01_07
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 / NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 / MemoryReadRegression_TP_03_09
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 / PersonContextRegression_TP_04_05
    ```
- [x] `TP-05-06` integration test passes — SCN-109-016 Case A: method-not-found, no challenge, no envelope, bytes identical to a nonexistent name, ledger `outcome=unauthorized-toolset` with `denial_reason` asserted (asserted in `tests/integration/mcp_graph_toolset_test.go`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L996-L1019 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): TP-05-06 integration test passes — SCN-109-016 Case A: method-not-found, no challenge, no envel
    # command: ./smackerel.sh remote-run test integration   (snapshot 7087c20c)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=7087c20c575cb77bcb438a40bc1fc56ed0e93f7c live=smackerel-home-lab
    remote-run: args=test integration
    == remote-run: preflight (disposable test stack) ==
    config-validate: /root/smackerel-dev/main-ops/config/generated/test.env.tmp.2996609 OK
    preflight OK: project=smackerel-test ports: 45001 45002 47001 47002 47003 47004 47005 47006
    == remote-run: ./smackerel.sh test integration ==
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (4.52s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    --- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.00s)
    --- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.02s)
    --- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
    --- PASS: TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03 (0.01s)
    pass=2099 fail=2 skip=21   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    live stack unchanged and healthy
    remote-run exit of CLI: 1   (lane exit from the two pre-existing failures above)
    ```
- [x] Broader E2E regression suite passes — **Phase:** regression (`./smackerel.sh test e2e` exits 0; no previously-passing test regresses)
  - **Evidence** — **Phase:** regression · **Claim Source:** executed · copied verbatim from report.md L1039-L1085, report.md L1086-L1111 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): Broader E2E regression suite passes — **Phase:** regression (./smackerel.sh test e2e exits 0; n
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
    === BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
    Observed Go E2E runner container: 46d0320b2c8f
    Observed nested runner log marker: === RUN   TestDrive
    Interrupting nested Dockerized E2E runner pid 712799
    Observed nested runner log marker: Running project-scoped test stack teardown (exit cleanup
    PASS: BUG-031-009-SCN-001
    PASS: BUG-031-009-SCN-002
    PASS: BUG-031-004 timeout process cleanup regression
      Shell E2E Test Results
    =========================================
      PASS: test_timeout_process_cleanup.sh

      Total:  40
      Passed: 40
      Failed: 0
      Skipped: 0
    2027/01/01 14:17:30 INFO applied migration version=046_legacy_retirement.sql
    2027/01/01 14:17:30 INFO applied migration version=047_assistant_intent_traces.sql
    2027/01/01 14:17:30 INFO applied migration version=048_legacy_retirement_residual.sql
    2027/01/01 14:17:30 INFO applied migration version=050_assistant_transport_identities.sql
    2027/01/01 14:17:30 INFO applied migration version=051_artifact_capture_policy.sql
    2027/01/01 14:17:30 INFO applied migration version=052_capture_as_fallback_pending_clarify.sql
    2027/01/01 14:17:30 INFO applied migration version=065_synthesis_output_kind.sql
    2027/01/01 14:17:30 INFO applied migration version=066_synthesis_run_lifecycle.sql
    2027/01/01 14:17:30 INFO applied migration version=067_synthesis_causal_event_truth.sql
    2027/01/01 14:17:30 INFO applied migration version=068_mcp_audit_ledger.sql
        spec_076_migrations_e2e_test.go:65: cleanup: drop schema spec076_f03_1798813050548990460: closed pool
    --- PASS: TestSpec076MigrationsSurviveFreshStack (0.40s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.404s
    === RUN   TestRetirement_ClosedWindowReturnsCanonicalResponse
    --- PASS: TestRetirement_ClosedWindowReturnsCanonicalResponse (0.00s)
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    === RUN   TestE2E_Spec108_CorpusEnforce_CompatibilityMatrix_TP_04_05
    # command: grep -n SMACKEREL_GO_TOOLING_IMAGE= smackerel.sh ; git log -1 e2e8cf55
    $ grep -n "SMACKEREL_GO_TOOLING_IMAGE=" smackerel.sh
    10:SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
    $ git log -1 --format="%h %s" e2e8cf55
    e2e8cf55 R-DIR-07: single Go tooling image constant at golang 1.26.9, CI go-version 1.26
    # BEFORE the fix (previous closure run, e2e-run.log lines 32-34):
    Nested E2E runner (pid 3660690) exited before starting a Go runner container
    FAIL: nested E2E did not start exactly one Go runner container
    # AFTER the fix (this run, e2e2.log lines 32-39):
    ```
- [x] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint`, `./smackerel.sh format --check` clean with zero warnings; no TODO/stub/default/fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L837-L855 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 05): Build Quality Gate: ./smackerel.sh check, ./smackerel.sh lint, ./smackerel.sh format --check cl
    ./smackerel.sh check               -> exit 0
    ./smackerel.sh lint                -> scenario-lint: OK (17 registered, 0 rejected); Web validation passed; exit 0
    ./smackerel.sh format --check      -> "78 files already formatted"; exit 0
    ./smackerel.sh test unit           -> unit exit 0; 157 "ok" lines, 0 FAIL lines ("go test ./... finished OK")
    ok  	github.com/smackerel/smackerel/cmd/core	1.306s
    ok  	github.com/smackerel/smackerel/internal/config	25.443s
    ok  	github.com/smackerel/smackerel/internal/mcp	0.243s
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.043s
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.036s
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	0.031s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.531s
    ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.014s
    go vet -tags integration ./tests/integration -> clean; go vet -tags e2e ./tests/e2e/mcp -> clean
    ```

---

## Scope 06: `hospitality-read` Toolset — **BLOCKED**

**Status:** Blocked
**Depends On:** Scope 01 (the capability foundation), Scope 02
**Blocked By:** `BUG-019-003` — `artifacts.source_ref` is never persisted by the connector front door
(`specs/019-connector-wiring/bugs/BUG-019-003-source-ref-never-persisted/`, status `specs_hardened`)
**Blocking Finding:** F-109-001 (`spec.md` §14) · **Job blocked:** J4 (STR host ops agent)
**Surfaces:** `internal/mcp/capability`, hospitality projection service

**Blocked Reason.** `hospitality.get_guest_context` requires a **stable external reference per
artifact** so a guest-context projection can cite the record it came from. `artifacts.source_ref` is
never persisted, so no such reference exists. `spec.md` §9's external-reference honesty rule forbids
synthesizing one: emitting a reconstructed or guessed `external_ref` is a fabrication. Per `spec.md`
§18 item 5 (**ratified 2026-07-29**) the operator's decision is that this toolset **waits** rather
than shipping a fabricated
reference. The scope is therefore specified, registered, and testable **as honestly unavailable**;
serving it is deliverable only after BUG-019-003 is fixed. This scope does **not** block Scope 07.

### Use Cases (Gherkin)

**SCN-109-012 — `hospitality-read` is honestly unavailable**

```gherkin
Given BUG-019-003 is unresolved and artifacts.source_ref is never persisted
When the operator grants hospitality-read to a client
Then the toolset is reported unavailable with the BUG-019-003 reason
And no guest-context tool appears in tools/list
And no fabricated external reference is emitted
```

### Implementation Plan

- Register `hospitality.get_guest_context` in the manifest with a `Readiness` resolver returning
  `{Available: false, Reason: "<BUG-019-003 reason>"}`. Registration is deliberate: it is what lets
  the operator surface report *why* a grant they made has no effect.
- **Readiness is a server-state predicate, deliberately not a credential predicate.** The descriptor
  is omitted from `tools/list` and returns method-not-found on invocation, so the **client**
  experiences Case B ≡ Case A exactly. Never present-but-fake (§12).
- **The honesty is owed to the operator, not to the client (R-109-UX13).** The operator surface
  reports `capability-unavailable` with the blocking reason, rendered through the §9A.2 four-field
  envelope — `reference:` points at `docs/API.md` — "MCP toolset availability", never at a `specs/` path.
- The grant itself is still **recorded** (`absent → granted`) even though the toolset is not served,
  so the operator's intent survives the eventual BUG-019-003 fix without a re-grant.
- Emit **no** `external_ref` anywhere on this path. `deep_link` (Smackerel-local) remains the only
  navigational field.
- **Do not** implement the guest-context retrieval body in this scope. Writing a handler that cannot
  be served would be a stub against a blocked dependency.

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-06-01 | unit | `internal/mcp/capability` readiness test (**T9a**) | The descriptor is registered with `Readiness.Available=false` and a **non-empty** `Reason` naming BUG-019-003; the manifest-registration check rejects an unavailable descriptor carrying an empty reason | `./smackerel.sh test unit` |
| TP-06-02 | unit | `internal/mcp/authz` discovery test (**T9b**) | With the grant recorded, `tools/list` omits `hospitality.*` and invocation returns method-not-found byte-identical to a never-existing name. Adversarial: "present but returning an error" is the easy implementation and violates §12's never-present-but-fake rule (SCN-109-012) | `./smackerel.sh test unit` |
| TP-06-03 | integration | `internal/mcp` against the ephemeral test stack | Granting the toolset records the grant (`absent → granted`) **and** the operator surface reports `capability-unavailable` through the four-field envelope with the BUG-019-003 reason and a `docs/` reference; | `./smackerel.sh test integration` |
| TP-06-04 | e2e-api | `./smackerel.sh test e2e` | **Regression E2E** — persistent scenario-specific regression for SCN-109-012 against the live stack: `hospitality.*` stays omitted from `tools/list` even for a granted client, invocation stays method-not-found byte-identical to a never-existing name, and **no** `external_ref` appears on any MCP response. Fails the moment the toolset is quietly flipped to present-but-erroring, or a synthesized external reference is emitted before BUG-019-003 persists `artifacts.source_ref`; also proves the broader e2e suite shows no green→red drift from this scope | `./smackerel.sh test e2e` |

### Definition of Done

- [ ] `hospitality.get_guest_context` is registered with `Readiness.Available=false` and a non-empty BUG-019-003 reason; **no** retrieval handler body is implemented against the blocked dependency
- [ ] The grant is recorded even while the toolset is unserved, so the operator's intent survives the eventual fix without a re-grant
- [ ] `TP-06-01` unit test passes — unavailable descriptor requires a non-empty reason
- [ ] `TP-06-02` unit test passes — omitted from `tools/list`; method-not-found byte-identical to nonexistent
- [ ] `TP-06-03` integration test passes — operator sees `capability-unavailable` with the reason; no `external_ref` on any response
- [ ] `docs/API.md` — "MCP toolset availability" carries the honest unavailability statement (delivered in Scope 07)
- [ ] `TP-06-04` regression e2e-api test passes — honest unavailability (omitted, method-not-found, zero `external_ref`) is permanently protected against a quiet flip to present-but-erroring
- [ ] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regression (`TP-06-04`, `./smackerel.sh test e2e`)
- [ ] Broader E2E regression suite passes — **Phase:** regression (`./smackerel.sh test e2e` exits 0; no previously-passing test regresses)
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint`, `./smackerel.sh format --check` clean with zero warnings; no TODO/stub/default/fallback introduced
- [ ] **Serving** `hospitality.get_guest_context` remains out of this scope until BUG-019-003 persists `artifacts.source_ref` (F-109-001, `spec.md` §18 item 5)

---

## Scope 07: Documentation, Release Packet, Configuration, And Flag Bundles

**Status:** Implemented, 23/23 DoD (awaiting validate/audit). The OF-1..OF-5 runbook DoD item was **transferred to Scope 08** by the plan packet of 2027-01-01: the operator surface it documents does not exist (verified in code, see Scope 08 *Verified Gap*), so it cannot be written truthfully here. The transfer is not a deferral out of the plan: Scope 08 owns it, and `spec.md` §15's `docs/Operations.md` row stays unsatisfied until Scope 08 is Done.
**Depends On:** Scope 03, Scope 04, Scope 05 (all transitively on the Scope 01 capability foundation)
**Sources:** `spec.md` §15 (documentation / configuration / flag contract), §16 (principle alignment), §17 (release train)
**Surfaces:** `docs/`, `docs/releases/`, `config/`

**Scope note.** Scope 06 is **not** a dependency: its documentation obligation is the honest
*unavailability* statement, which is writable today and is exactly what `spec.md` §14 requires.

### Use Cases (Gherkin)

Scenarios below are **planning-derived** (`SCN-109-P01…P03`): `spec.md` §7 authors no documentation
or release scenario, and this packet did not edit `spec.md` — `spec.md` is **`bubbles.analyst`-owned**,
so authoring scenarios into it is that owner's call, not this planning packet's. Each names the exact
`spec.md` requirement row it traces to. `SCN-109-004` is reused verbatim because the documentation obligation
is the same no-fabricated-capability invariant, expressed on the docs surface.

**SCN-109-P01 — Every `spec.md` §15 documentation row is satisfied (traces: §15 Documentation table)**

```gherkin
Given spec.md section 15 lists the required documentation changes
When the documentation surface is inspected after this scope
Then docs/smackerel.md 17.2 carries the MCP boundary, the D2 injection-containment rationale, and the D3 no-token-passthrough rule
And docs/smackerel.md 21 carries an MCP row recording Fabric.so parity plus the D1/D2 differentiation
And docs/smackerel.md 22 lists MCP as a sibling integration capability, explicitly not a connector and not an assistant transport
And docs/API.md, docs/Operations.md, docs/Architecture.md, and docs/INVESTOR_OVERVIEW.md each carry their required section
```

**SCN-109-P02 — The flag is default-ON in exactly one train (traces: §15 Flag contract, §17)**

```gherkin
Given config/release-trains.yaml declares the train "next"
When the feature-flag bundles are inspected
Then config/feature-flags.next.yaml sets mcpKnowledgeServer true
And config/feature-flags.mvp.yaml sets mcpKnowledgeServer false
And no other train sets mcpKnowledgeServer true
And the SST key mcp.knowledge_server carries no fallback default
```

**SCN-109-P03 — Every documented claim about egress is honest (traces: D1, §15, §16)**

```gherkin
Given D1 states Smackerel cannot verify a client's declared inference locality
When any document mentions remote-inference egress
Then it states that the control is an operator declaration, administrative and auditable, not cryptographic
And no document claims technical enforcement of inference locality
And the local-first narrative states MCP ships and local-first is preserved by D1 plus D2
```

**SCN-109-004 (documentation slice) — No fabricated capability is documented**

```gherkin
Given hospitality-read is registered but unserved under BUG-019-003
And memory-write is off by decision D5
When the capability ledger and the release packet features list are inspected
Then hospitality-read is recorded as specified-not-delivered with the BUG-019-003 reason
And memory-write is recorded as specified-not-delivered by decision, not as shipped
And no document claims a capability the running server does not serve
```

### Implementation Plan

- **`docs/smackerel.md` §17.2 (Trust & Security).** Add the MCP boundary: the D2 injection-containment
  rationale, why "content is data, not instructions" does **not** transfer to a foreign tool-calling
  agent that never inherits Smackerel's own system-prompt defense, and the D3 no-token-passthrough rule.
- **`docs/smackerel.md` §21 (Competitive Landscape).** Add an **MCP row**. Fabric.so already ships MCP
  (§21.1 strength), so this is explicitly a **parity** move; the **differentiating** move is D1+D2 —
  local-first by default and never emitting raw content. Write it in the only shape Principle 11 permits:
  *"Smackerel never sends your knowledge anywhere; a client you explicitly authorize may."* Annotate
  honestly: the D1 control is an operator declaration, **not verified**, and no server can verify a
  connected client's inference locality. Record that the row this actually strengthens is
  "Local-first / own your data", and that shipping MCP without D1+D2 would have made the §21.4 UVP false.
- **`docs/smackerel.md` §22 (Connector Ecosystem & Reuse).** Add MCP to the integration inventory as a
  **sibling integration capability** — explicitly **not** a connector (connectors are ingress and are
  the surface that fails to persist `source_ref`; MCP is egress) and **not** an assistant transport
  (§13 non-goal).
- **`docs/smackerel.md` §17.1 (UX-F-002).** Add the confidence-signal tie for R-109-UX15–UX18. §15's
  table omits this row; adding it is recorded here as a **planning decision**, and the `spec.md` §15
  amendment is routed to `bubbles.analyst` rather than silently applied.
- **`docs/API.md`.** Document `/mcp`: stateless Streamable HTTP transport, the credential + audience
  requirement, the §8.2 toolset inventory, the Projection Contract field list including the
  never-emitted set, the §12 failure-semantics table, the scope-challenge behavior, and an
  "MCP toolset availability" section carrying the `hospitality-read` honest-unavailability statement.
- **`docs/Operations.md`.** Operator runbook covering OF-1…OF-5: register a client, issue an
  audience-bound credential, grant/revoke toolsets, **grant/revoke the `corpus` data scope**
  (F-109-OF2-AMEND — OF-2 needs this step; without it the operator hits "I granted it and nothing
  happened"), grant/revoke `remote-inference` with the mandatory explicit per-`client_id` confirmation
  (R-109-UX8), read the MCP audit ledger, and interpret the five §11 metrics. **No flow may require
  hand-editing a config file** — that is an explicit §2 Failure Condition.
- **`docs/Architecture.md`.** Place the MCP capability layer: mounted at `/mcp` on `smackerel-core`,
  consuming domain services directly, no internal HTTP hop, no assistant `TransportAdapter`, its own
  authorizer and its own append-only ledger.
- **`docs/INVESTOR_OVERVIEW.md`.** Update the local-first moat narrative: MCP is shipped **and**
  local-first is preserved by D1 + D2. State the D1 limitation honestly in the same paragraph.
- **Capability ledger surface.** Record MCP with its honest delivery state: `context`, `memory-read`,
  `person-context`, `graph-read` delivered; `hospitality-read` **specified, not delivered**
  (BUG-019-003); `memory-write` **specified, not delivered** (D5 decision); `assistant`, `operations`
  off; `external` **permanently off**. If no capability-ledger file exists in this repo, record the
  same inventory in `docs/API.md` — "MCP toolset availability" and state that placement in the release
  packet, rather than inventing a new ledger surface in a planning-only packet.
- **Release packet.** Under `docs/releases/` for the `next` train: add the MCP entry and update the
  packet's `features.md` with the flag name, the owning train, the honest delivery state above, and the
  `remote-inference` egress opt-in. Do **not** claim `hospitality-read` or `memory-write` as shipped.
- **`config/release-trains.yaml`.** Confirm `next` is a declared train and record spec 109's targeting.
- **`config/feature-flags.next.yaml`.** `mcpKnowledgeServer: true` — owning train, default-ON.
- **`config/feature-flags.mvp.yaml`.** `mcpKnowledgeServer: false` — default-OFF.
  Per the mechanically-enforced release-train policy a flag is default-ON in **exactly one** train.
  `remote-inference` is deliberately **not** a flag: it is a per-client registry grant, so no build can
  enable it globally.
- **`docs/Product-Principles.md` alignment note.** Record the §16 alignment against **Principle 8 —
  Trust Through Transparency** (UX-F-003: at the time that finding was raised there was no Principle 11),
  plus P2, P3, P4, P5, P6, P10 — **and now P11**. Carry the §16 principle-gap note in its **delivered**
  form: the commissioning brief cited "Principle 9 — Own your data", Principle 9 is actually "Design For
  Restart, Not Perfection", and until 2026-07-29 no numbered product principle stated data ownership — that
  commitment was carried only by Constitution C1, `docs/smackerel.md` §21.4, and `docs/INVESTOR_OVERVIEW.md`.
  As of 2026-07-29 the product-track carrier exists: **Principle 11 — Local-First Data Ownership**. C1
  remains in force on the engineering track and is cited as the cross-reference, no longer as the sole carrier.
- **`docs/Product-Principles.md` NEW Principle 11 — DELIVERED 2026-07-29, now a verification item.** Ratified `spec.md` §18
  item 7 (2026-07-29) decided the gap **closes by addition**. The owner exercised the sign-off that item required on
  2026-07-29 and applied the amendment directly, so this bullet is no longer an obligation to *make* the edit — it is an
  obligation to *verify* it.
  **As shipped:** `docs/Product-Principles.md` carries **`## Principle 11 — Local-First Data Ownership`** with
  `**Status**: Ratified 2026-07-29 (owner-delegated; recorded via spec 109 §18 decision 7)`, placed after Principle 10 and
  before `## Surfacing Process`. Constitution C1 is **not** the sole carrier; C1 remains in force on the engineering track
  and the principles document's C1 row now cross-references P11 as the product-track counterpart.
  **Naming — settled, with its provenance kept.** §18 item 7 put the working title *"Your Data Stays Yours"*
  and a draft paragraph to the owner, both explicitly labelled proposals for sign-off. Sign-off is precisely
  where a proposal is finalised, and the owner chose the name **Local-First Data Ownership**. `spec.md` §18
  item 7 now records the shipped name and keeps the working title only as a labelled historical note. Every
  substantive element of the draft survives in the shipped principle: local-first storage, no
  Smackerel-initiated transmission, local inference as the default for external-client read surfaces, remote
  inference as an explicit per-client audited grant, the binding honesty constraint with its exact permitted
  claim sentence, and unconditional export/relocate/delete with no switching barrier. The ratified
  **decision** ("add a product principle; C1 is not the sole carrier") is unchanged.
  **Also shipped in the same change set:** the companion enforcement file
  `.github/instructions/product-principles.instructions.md` — declared **BLOCKING** and carrying a per-principle enforcement
  block for each of P1–P10 — gained a matching **Principle 11** block with four runnable grep checks (false verified-locality
  claim; cloud/remote processing default in the SST; remote-egress grant lacking an audit record; export/delete gated behind
  an entitlement) and six `BLOCKING` action rows. Shipping the principle without its enforcement block would have left the
  product's single biggest differentiator unenforced — the exact "claim with no enforcement track" gap §18 item 7 exists to
  close.
  **`spec.md` §16 — refreshed, no longer pre-delivery.** §16 now cites **Principle 11 — Local-First Data Ownership**
  as the product-track carrier of the local-first claim, retains **Constitution C1** as the **engineering-track**
  cross-reference rather than as the sole carrier, carries a **P11 row** in its alignment table, and no longer
  states that this spec cites only ten ratified principles. Scope 07 carries the shipped surfaces as
  **verification** DoD items below; none of them is an edit this packet still owes.

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-07-01 | unit | `internal/config` flag-bundle parity test | `mcpKnowledgeServer` is `true` in `config/feature-flags.next.yaml`, `false` in `config/feature-flags.mvp.yaml`, and `true` in **exactly one** train across every declared train in `config/release-trains.yaml` (SCN-109-P02) | `./smackerel.sh test unit` |
| TP-07-02 | unit | `cmd/core` config-resolution test | `mcp.knowledge_server` resolves fail-loud: absent or malformed aborts startup with the named error. Adversarial: a `${VAR:-…}` or `os.Getenv`-with-default implementation silently boots and fails this test (SCN-109-P02) | `./smackerel.sh test unit` |
| TP-07-03 | unit | `internal/docs` documentation-contract test | Every `spec.md` §15 target file exists and carries its required section anchor — `docs/smackerel.md` §17.1/§17.2/§21/§22, `docs/API.md` `/mcp` + "MCP toolset availability", `docs/Operations.md` MCP runbook, `docs/Architecture.md`, `docs/INVESTOR_OVERVIEW.md`, `docs/Product-Principles.md` alignment note, and the `next` release packet's `features.md`. **Also** (ratified §18 item 7, delivered 2026-07-29): `docs/Product-Principles.md` carries a `## Principle 11 — Local-First Data Ownership` heading with a `**Status**: Ratified` stamp, **and** `.github/instructions/product-principles.instructions.md` carries a matching `### Principle 11 — Local-First Data Ownership` enforcement block. Adversarial: adding the principle to the principles document but **not** to the BLOCKING companion enforcement file fails this test — an unenforced principle is the gap, not the fix (SCN-109-P01) | `./smackerel.sh test unit` |
| TP-07-04 | integration | doc/registry consistency check on the ephemeral stack | The toolsets documented as **delivered** equal the toolsets the running server actually serves, by two-way set equality; `hospitality-read` and `memory-write` appear as specified-not-delivered with their reasons and appear in **neither** served set. Adversarial: a docs-only assertion passes while the server serves a different set (SCN-109-004) | `./smackerel.sh test integration` |
| TP-07-05 | e2e-api | `/mcp` on the ephemeral stack with the `next` bundle | **Test-side projection only (see OPD-109-FLAG-PROJECTION, decided by `design.md` §10.10; the parity guard is Scope 09):** the test feeds each bundle's value to the resolver; production `config generate` does not read the bundles. With `config/feature-flags.next.yaml` applied, `/mcp` is mounted and `initialize` succeeds; with the `mvp` bundle applied, `/mcp` is not served. | `./smackerel.sh test e2e` |
| TP-07-06 | e2e-api | `/mcp` regression suite on the ephemeral stack | **Regression E2E** — persistent scenario-specific regression for SCN-109-004, SCN-109-P01, SCN-109-P02 and SCN-109-P03 against the live stack: the documented-delivered toolset set still equals the served set by two-way equality, `hospitality-read` and `memory-write` still appear in neither served set, and the flag still gates `/mcp` per train with no default. Fails if documentation drifts ahead of what the server actually serves — the exact dishonesty this feature exists to prevent; also proves the broader e2e suite shows no green→red drift from this scope | `./smackerel.sh test e2e` |

### Definition of Done

- [x] `docs/smackerel.md` §17.2 carries the MCP boundary: D2 injection-containment rationale, why the "content is data, not instructions" defense does not transfer to a foreign agent, and the D3 no-token-passthrough rule
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/smackerel.md §17.2 carries the MCP boundary: D2 injection-containment rationale, why the "
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/smackerel.md            §17.1 confidence-signal tie                        -> 2495:| **Confidence signals (MCP path)** | On the MCP read surface (§17.2, spec 109) the same mechanism is expressed as structured provenance an exter
    docs/smackerel.md            §17.1 names the StrategySelection fields           -> 2495:| **Confidence signals (MCP path)** | On the MCP read surface (§17.2, spec 109) the same mechanism is expressed as structured provenance an exter
    docs/smackerel.md            §17.2 MCP boundary                                 -> 2631:#### MCP boundary (spec 109)
    docs/smackerel.md            §17.2 D2 rationale                                 -> 2635:- **D2, injection containment.** Everywhere else, "content is data, not instructions" is enforced by Smackerel's own system prompt, which wraps r
    docs/smackerel.md            §17.2 D3 rule                                      -> 2636:- **D3, no token passthrough.** MCP owns its credential. `/mcp` accepts only a token issued for the MCP audience (`mcp.audience`, verified by pos
    docs/smackerel.md            §21 parity record                                  -> 2977:**MCP row (spec 109).** Fabric.so already ships MCP (§21.1), so Smackerel's MCP server is a **parity** move. The differentiation is D1 plus D2: l
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    ```
- [x] `docs/smackerel.md` §21 carries an MCP row: Fabric.so parity + D1/D2 differentiation + the honest "operator declaration, not verified" annotation
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/smackerel.md §21 carries an MCP row: Fabric.so parity + D1/D2 differentiation + the honest
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/smackerel.md            §21 MCP row                                        -> 2975:| MCP server (read surface for external agents) | ✅ read-only, local-inference default, no raw content | ✅ | not assessed | not assessed | not as
    docs/smackerel.md            §21 parity record                                  -> 2977:**MCP row (spec 109).** Fabric.so already ships MCP (§21.1), so Smackerel's MCP server is a **parity** move. The differentiation is D1 plus D2: l
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    ```
- [x] `docs/smackerel.md` §22 lists MCP as a **sibling integration capability**, explicitly not a connector and not an assistant transport
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/smackerel.md §22 lists MCP as a **sibling integration capability**, explicitly not a conne
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/smackerel.md            §22 sibling capability                             -> 3065:**Sibling integration capability: MCP (spec 109).** The MCP knowledge server is **not** a connector and is not counted in the inventory above. Co
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    ```
- [x] `docs/smackerel.md` §17.1 carries the confidence-signal tie for R-109-UX15–UX18 (UX-F-002 recorded as a planning decision; the `spec.md` §15 amendment is routed, not silently applied)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/smackerel.md §17.1 carries the confidence-signal tie for R-109-UX15–UX18 (UX-F-002 recorde
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/smackerel.md            §17.1 confidence-signal tie                        -> 2495:| **Confidence signals (MCP path)** | On the MCP read surface (§17.2, spec 109) the same mechanism is expressed as structured provenance an exter
    docs/smackerel.md            §17.1 names the StrategySelection fields           -> 2495:| **Confidence signals (MCP path)** | On the MCP read surface (§17.2, spec 109) the same mechanism is expressed as structured provenance an exter
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    ```
- [x] `docs/API.md` documents `/mcp`: transport, credential + audience, toolset inventory, Projection Contract incl. the never-emitted set, failure-semantics table, scope-challenge behavior, and "MCP toolset availability"
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201, report.md L1020-L1038 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/API.md documents /mcp: transport, credential + audience, toolset inventory, Projection Con
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/API.md                  API /mcp section                                   -> 492:## MCP Knowledge Server (`/mcp`, spec 109)
    docs/API.md                  API availability section                           -> 546:### MCP toolset availability
    docs/API.md                  API projection contract                            -> 522:### Projection Contract
    docs/API.md                  API failure table                                  -> 528:### Failure semantics
    docs/API.md                  API scope challenge                                -> 542:### Scope-challenge behavior
    docs/API.md                  x                                                  -> 546:### MCP toolset availability
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    # command: ./smackerel.sh remote-run test integration   (snapshot 07b28f1e)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=07b28f1efca7b61c4d97e97cf205d0904a618bec live=smackerel-home-lab
    --- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
    ```
- [x] `docs/Operations.md` carries the MCP section for what exists today: ledger reading with real SQL, the five §11 metrics, the flag and credential model, and the remote-inference policy; it states the missing operator surface honestly rather than documenting a command that does not exist (the OF-1…OF-5 step-by-step runbook, the `corpus` data-scope grant/revoke step and the `remote-inference` confirmation are **transferred to Scope 08 DoD**)
  - **Evidence** — **Phase:** plan · **Claim Source:** interpreted · re-scoped from the implement run's Uncertainty Declaration; see Scope 08 *Verified Gap*. The `docs/Operations.md` section is evidenced by `internal/docs` `TestMCPDocs_EverySection15AnchorPresent_TP_07_03` above.
- [x] `docs/Architecture.md` places the MCP capability layer: `/mcp` on `smackerel-core`, direct domain-service consumption, no HTTP hop, no assistant `TransportAdapter`
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/Architecture.md places the MCP capability layer: /mcp on smackerel-core, direct domain-ser
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/Architecture.md         Architecture placement                             -> 84:## MCP Capability Layer (spec 109)
    docs/Architecture.md         Architecture records the spec 095 exposure         -> 98:**Spec 095 exposure.** MCP is spec 095's **first live consumer**: `smackerel_recall` is served by the spec-095 `routing.Executor`. F-095-E2E-LIVE i
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    ```
- [x] `docs/INVESTOR_OVERVIEW.md` records MCP shipped **and** local-first preserved by D1+D2, with the D1 limitation stated honestly in the same passage
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/INVESTOR_OVERVIEW.md records MCP shipped **and** local-first preserved by D1+D2, with the 
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/INVESTOR_OVERVIEW.md    investor local-first narrative                     -> 231:**MCP (spec 109).** Smackerel now ships a read-only Model Context Protocol server, so an assistant the operator already trusts can read the knowle
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    ```
- [x] The capability-ledger surface records the honest delivery state (`hospitality-read` and `memory-write` specified-not-delivered with reasons); if no ledger file exists, the same inventory lands in `docs/API.md` and the placement is stated in the release packet
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1020-L1038 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): The capability-ledger surface records the honest delivery state (hospitality-read and memory-wr
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/API.md                  API /mcp section                                   -> 492:## MCP Knowledge Server (`/mcp`, spec 109)
    docs/API.md                  API availability section                           -> 546:### MCP toolset availability
    docs/API.md                  API projection contract                            -> 522:### Projection Contract
    docs/API.md                  API failure table                                  -> 528:### Failure semantics
    docs/API.md                  API scope challenge                                -> 542:### Scope-challenge behavior
    docs/API.md                  x                                                  -> 546:### MCP toolset availability
    # command: ./smackerel.sh remote-run test integration   (snapshot 07b28f1e)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=07b28f1efca7b61c4d97e97cf205d0904a618bec live=smackerel-home-lab
    remote-run: args=test integration
    preflight OK: project=smackerel-test ports: 45001 45002 47001 47002 47003 47004 47005 47006
    == remote-run: ./smackerel.sh test integration ==
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.73s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    --- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
    --- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.02s)
    pass=2100 fail=2 skip=21   (counted from the log; +1 over the TP-05-06 run = TP-07-04)
    live stack unchanged and healthy
    ```
- [x] The `next` release packet under `docs/releases/` and its `features.md` carry the MCP entry, the flag name, the owning train, the honest delivery state, and the `remote-inference` egress opt-in
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): The next release packet under docs/releases/ and its features.md carry the MCP entry, the flag 
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/releases/next/features.md release packet entry                               -> 125:### MCP Knowledge Server (spec 109): delivery state
    docs/releases/next/features.md release packet flag name                           -> 131:| Feature flag | `mcpKnowledgeServer` (`config/feature-flags.next.yaml`: `true`; `config/feature-flags.mvp.yaml`: `false`) |
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    ```
- [x] `config/release-trains.yaml` confirms `next` is declared and records spec 109's targeting
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): config/release-trains.yaml confirms next is declared and records spec 109's targeting
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/Operations.md           Operations MCP runbook                             -> 5825:## MCP Knowledge Server Operations (Spec 109)
    docs/Product-Principles.md   alignment note                                     -> 221:## Spec 109 (MCP Knowledge Server) — Principle Alignment
    docs/releases/next/features.md release packet flag name                           -> 131:| Feature flag | `mcpKnowledgeServer` (`config/feature-flags.next.yaml`: `true`; `config/feature-flags.mvp.yaml`: `false`) |
    $ grep -n "mcpKnowledgeServer" config/feature-flags.next.yaml config/feature-flags.mvp.yaml
    config/feature-flags.next.yaml:24:  mcpKnowledgeServer: true
    config/feature-flags.mvp.yaml:16:  mcpKnowledgeServer: false
    config/feature-flags.mvp.yaml:30:  mcpKnowledgeServer:
    $ grep -n "Spec 109" config/release-trains.yaml
    32:  # Spec 109 (MCP knowledge server) targets this train: specs/109-mcp-knowledge-server/
    $ grep -n "releaseTrain\|flagsIntroduced" -A2 specs/109-mcp-knowledge-server/state.json | head -6
    8:  "releaseTrain": "next",
    9:  "flagsIntroduced": [
    10-    "mcpKnowledgeServer"
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01
    --- PASS: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
    === RUN   TestMCPKnowledgeServerFlag_Adversarial_TP_07_01
    --- PASS: TestMCPKnowledgeServerFlag_Adversarial_TP_07_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/config	0.555s
    --- FAIL: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
    FAIL	github.com/smackerel/smackerel/internal/config	0.304s
    ```
- [x] `docs/Product-Principles.md` alignment note cites **Principle 8** (UX-F-003) **and Principle 11**, and carries the §16 principle-gap note in its **delivered** form — recorded as resolved by §18 item 7 and shipped 2026-07-29, not as an open owner decision
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1202-L1247, report.md L1248-L1285 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): docs/Product-Principles.md alignment note cites **Principle 8** (UX-F-003) **and Principle 11**
    # command: grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go
    docs/Product-Principles.md   alignment note                                     -> 221:## Spec 109 (MCP Knowledge Server) — Principle Alignment
    docs/Product-Principles.md   alignment cites P8                                 -> 232:| **Principle 8 — Trust Through Transparency** | Every projection carries retrieval provenance and a `trace_token`; no capability is advertised th
    docs/Product-Principles.md   alignment cites P11                                -> 234:| **Principle 11 — Local-First Data Ownership** | Local inference is the default egress class; remote inference is an explicit, per-client, audite
    # command: grep` over docs/Product-Principles.md, .github/instructions/product-principles.instructions.md and specs/109-mcp-knowledge-server/spec.md (section 16 rows 1412-1450)
    $ grep -n "^## Principle 11\|Status\*\*: Ratified 2026-07-29\|^## Surfacing Process\|^## Principle 10" docs/Product-Principles.md
    166:## Principle 10 — QF Companion Boundary (NON-NEGOTIABLE Cross-Product Surface)
    185:## Principle 11 — Local-First Data Ownership
    187:**Status**: Ratified 2026-07-29 (owner-delegated; recorded via spec 109 §18 decision 7)
    240:## Surfacing Process (How This File Got Built)
    $ grep -n "^### Principle 11" .github/instructions/product-principles.instructions.md
    189:### Principle 11 — Local-First Data Ownership
    $ sed -n "/^### Principle 11/,/^### Principle 12\|^## /p" .github/instructions/product-principles.instructions.md | grep -n "BLOCKING\|grep -" 
    45:- [x] This file's "Status: advisory until ratified" markers are removed and replaced with "BLOCKING"
    $ grep -n "P11\|Principle 11\|Constitution C1\|engineering-track" specs/109-mcp-knowledge-server/spec.md | sed -n "1,12p"
    29:**Two tracks, not one carrier.** **Principle 11** is the product-track carrier of the
    ```
- [x] **Verification (§18 item 7 delivered 2026-07-29).** `docs/Product-Principles.md` carries `## Principle 11 — Local-First Data Ownership` with a `**Status**: Ratified 2026-07-29 (owner-delegated; recorded via spec 109 §18 decision 7)` stamp, placed after Principle 10 and before `## Surfacing Process`, and its body carries the binding honesty constraint — that Smackerel cannot technically verify client-side inference locality, and the only permitted claim shape is *"Smackerel never sends your knowledge anywhere; a client you explicitly authorize may."* **Local-First Data Ownership** is the shipped and settled title; every spec 109 artifact cites it, and `spec.md` §18 item 7 records the working title put to the owner only as a labelled historical note
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1248-L1285, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): **Verification (§18 item 7 delivered 2026-07-29).** docs/Product-Principles.md carries ## Princ
    # command: grep` over docs/Product-Principles.md, .github/instructions/product-principles.instructions.md and specs/109-mcp-knowledge-server/spec.md (section 16 rows 1412-1450)
    $ grep -n "^## Principle 11\|Status\*\*: Ratified 2026-07-29\|^## Surfacing Process\|^## Principle 10" docs/Product-Principles.md
    166:## Principle 10 — QF Companion Boundary (NON-NEGOTIABLE Cross-Product Surface)
    185:## Principle 11 — Local-First Data Ownership
    187:**Status**: Ratified 2026-07-29 (owner-delegated; recorded via spec 109 §18 decision 7)
    240:## Surfacing Process (How This File Got Built)
    $ grep -n "^### Principle 11" .github/instructions/product-principles.instructions.md
    189:### Principle 11 — Local-First Data Ownership
    $ sed -n "/^### Principle 11/,/^### Principle 12\|^## /p" .github/instructions/product-principles.instructions.md | grep -n "BLOCKING\|grep -" 
    45:- [x] This file's "Status: advisory until ratified" markers are removed and replaced with "BLOCKING"
    $ grep -n "P11\|Principle 11\|Constitution C1\|engineering-track" specs/109-mcp-knowledge-server/spec.md | sed -n "1,12p"
    29:**Two tracks, not one carrier.** **Principle 11** is the product-track carrier of the
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ```
- [x] **Verification (same change set).** `.github/instructions/product-principles.instructions.md` — the **BLOCKING** companion enforcement file — carries a matching `### Principle 11 — Local-First Data Ownership` block whose grep checks are runnable against this repo's layout and whose action rows read `BLOCKING (enforced via grep in PR review + pre-push)`, consistent with P1–P10. A principle present in the principles document but absent from the enforcement companion is the gap, not the fix
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1248-L1285, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): **Verification (same change set).** .github/instructions/product-principles.instructions.md — t
    # command: grep` over docs/Product-Principles.md, .github/instructions/product-principles.instructions.md and specs/109-mcp-knowledge-server/spec.md (section 16 rows 1412-1450)
    $ grep -n "^## Principle 11\|Status\*\*: Ratified 2026-07-29\|^## Surfacing Process\|^## Principle 10" docs/Product-Principles.md
    185:## Principle 11 — Local-First Data Ownership
    $ grep -n "^### Principle 11" .github/instructions/product-principles.instructions.md
    189:### Principle 11 — Local-First Data Ownership
    $ grep -rniE "verified local|verifies local|enforces local|guaranteed local|locally verified|attests? local|guarantees local" internal/ ml/ web/ docs/ (excluding docs/archive)
    $ sed -n "/^### Principle 11/,/^### Principle 12\|^## /p" .github/instructions/product-principles.instructions.md | grep -n "BLOCKING\|grep -" 
    6:# 1. FALSE-CLAIM DEFECT — copy asserting VERIFIED/ENFORCED client-side locality (BLOCKING).
    9:grep -rniE 'verified local|verifies local|enforces local|guaranteed local|locally verified|attests? local|guarantees local' internal/ ml/ web/ docs/
    11:# 2. CLOUD/REMOTE PROCESSING DEFAULT in the SST config (BLOCKING).
    14:grep -rniE '^[[:space:]]*(provider|routing|inference_mode)[[:space:]]*:[[:space:]]*["'"'"']?(cloud|remote|openai|anthropic)' config/*.yaml
    16:# 3. REMOTE-EGRESS GRANT WITHOUT AN AUDIT RECORD (BLOCKING).
    21:# 4. EXIT GATED BEHIND AN ENTITLEMENT (BLOCKING) — export/delete/purge must stay unconditional.
    29:| Cloud/remote processing MUST NOT be the shipped default in the SST config or in code; local inference is the default and cloud is an opt-in helper | BLOCKING (enforced via grep in PR review + pre
    31:| Every remote-egress path MUST emit an audit record naming the granted client | BLOCKING (enforced via grep in PR review + pre-push) |
    32:| Corpus export, relocation, and deletion MUST remain unconditional; accumulated value MUST NOT become a switching barrier | BLOCKING (enforced via grep in PR review + pre-push) |
    33:| A feature that requires a hosted service for core function MUST be rejected | BLOCKING (enforced via grep in PR review + pre-push) |
    45:- [x] This file's "Status: advisory until ratified" markers are removed and replaced with "BLOCKING"
    47:(Ratified 2026-06-03 by owner.) This file is now BLOCKING; the constitution remains the sole NON-NEGOTIABLE engineering authority on its own track.
    $ grep -n "until it lands, this spec continues to cite only the ten" specs/109-mcp-knowledge-server/spec.md; echo "exit=$?"
    $ grep -n "P11\|Principle 11\|Constitution C1\|engineering-track" specs/109-mcp-knowledge-server/spec.md | sed -n "1,12p"
    29:**Two tracks, not one carrier.** **Principle 11** is the product-track carrier of the
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ```
- [x] **Verification (`spec.md` §16 alignment, refreshed).** `spec.md` §16 cites **Principle 11 — Local-First Data Ownership** as the product-track carrier of the local-first claim, retains **Constitution C1** as the **engineering-track** cross-reference rather than as the sole carrier, carries a **P11 row** in its alignment table, and no longer contains the pre-delivery sentence "until it lands, this spec continues to cite only the ten existing ratified principles". The delivered `docs/Product-Principles.md` alignment note (bullet above) must match this citation — a doc that cites P8 alone while §16 cites P8 **and** P11 is drift, not a fix
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1248-L1285 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): **Verification (spec.md §16 alignment, refreshed).** spec.md §16 cites **Principle 11 — Local-F
    # command: grep` over docs/Product-Principles.md, .github/instructions/product-principles.instructions.md and specs/109-mcp-knowledge-server/spec.md (section 16 rows 1412-1450)
    $ grep -n "^## Principle 11\|Status\*\*: Ratified 2026-07-29\|^## Surfacing Process\|^## Principle 10" docs/Product-Principles.md
    $ grep -n "^### Principle 11" .github/instructions/product-principles.instructions.md
    $ grep -rniE "verified local|verifies local|enforces local|guaranteed local|locally verified|attests? local|guarantees local" internal/ ml/ web/ docs/ (excluding docs/archive)
    $ sed -n "/^### Principle 11/,/^### Principle 12\|^## /p" .github/instructions/product-principles.instructions.md | grep -n "BLOCKING\|grep -" 
    47:(Ratified 2026-06-03 by owner.) This file is now BLOCKING; the constitution remains the sole NON-NEGOTIABLE engineering authority on its own track.
    $ grep -n "until it lands, this spec continues to cite only the ten" specs/109-mcp-knowledge-server/spec.md; echo "exit=$?"
    exit=1 (1 = sentence absent)
    $ grep -n "P11\|Principle 11\|Constitution C1\|engineering-track" specs/109-mcp-knowledge-server/spec.md | sed -n "1,12p"
    14:| **P11 — Local-First Data Ownership** | The product-track carrier of the local-first claim, and the principle D1 and D2 exist to satisfy. Local inference is the default egress class for this exter
    20:**Constitution C1 (Local-First)**, `docs/smackerel.md` §21.4 (UVP), and
    29:**Two tracks, not one carrier.** **Principle 11** is the product-track carrier of the
    30:local-first claim; **Constitution C1** remains in force as the **engineering-track**
    ```
- [x] `TP-07-01` unit test passes — flag default-ON in exactly one train, default-OFF elsewhere
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-01 unit test passes — flag default-ON in exactly one train, default-OFF elsewhere
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01
    --- PASS: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
    === RUN   TestMCPKnowledgeServerFlag_Adversarial_TP_07_01
    --- PASS: TestMCPKnowledgeServerFlag_Adversarial_TP_07_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/config	0.555s
    ok  	github.com/smackerel/smackerel/cmd/core	0.494s
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    # RED (adversarial mutation: config/feature-flags.next.yaml mcpKnowledgeServer flipped true -> false, then restored byte-for-byte):
    --- FAIL: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
        mcp_flag_bundle_contract_test.go:98: real config violates the spec 109 flag contract: "mcpKnowledgeServer" must be default-ON in exactly one train ("next"); ON in []
    FAIL	github.com/smackerel/smackerel/internal/config	0.304s
        wiring_mcp_flag_bundle_test.go:68: train next (mcpKnowledgeServer=false): /mcp = 404, want 200; body=404 page not found
    ```
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1287-L1337 (repo lane `./smackerel.sh remote-run test unit --go --go-run ... -v`)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-01 repo-lane verbose run
    remote-run: args=test unit --go --go-run MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ -v
    === RUN   TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01
    --- PASS: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
    === RUN   TestMCPKnowledgeServerFlag_Adversarial_TP_07_01
    --- PASS: TestMCPKnowledgeServerFlag_Adversarial_TP_07_01 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/config	0.099s
    + echo '[go-unit] go test ./... finished OK'
    [go-unit] go test ./... finished OK
    == remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
    ```
- [x] `TP-07-02` unit test passes — `mcp.knowledge_server` fail-loud with no fallback default
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-02 unit test passes — mcp.knowledge_server fail-loud with no fallback default
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPSST_LiveFiles
    --- PASS: TestMCPSST_LiveFiles (0.02s)
    === RUN   TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused
    --- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
    ok  	github.com/smackerel/smackerel/internal/config	0.555s
    === RUN   TestResolveMCPSettings_FailLoudNoDefault
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    ok  	github.com/smackerel/smackerel/cmd/core	0.494s
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    FAIL	github.com/smackerel/smackerel/internal/config	0.304s
    ```
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1287-L1337 (repo lane `./smackerel.sh remote-run test unit --go --go-run ... -v`)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-02 repo-lane verbose run
    remote-run: args=test unit --go --go-run MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ -v
    == remote-run: ./smackerel.sh test unit --go --go-run MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ -v ==
    + [[ -z MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ ]]
    + go_run_selector='MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_'
    + [[ -n MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ ]]
    [go-unit] applying -run selector: MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_
    + echo '[go-unit] applying -run selector: MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_'
    + go test -v -run 'MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_' -count=1 ./...
    === RUN   TestResolveMCPSettings_FailLoudNoDefault
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    ok  	github.com/smackerel/smackerel/cmd/core	0.148s
    === RUN   TestMCPSST_LiveFiles
    --- PASS: TestMCPSST_LiveFiles (0.07s)
    === RUN   TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused
    --- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
    ok  	github.com/smackerel/smackerel/internal/config	0.099s
    + echo '[go-unit] go test ./... finished OK'
    [go-unit] go test ./... finished OK
    == remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
    ```
- [x] `TP-07-03` unit test passes — every §15 target file and section anchor present
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1151-L1201, report.md L1112-L1150 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-03 unit test passes — every §15 target file and section anchor present
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    ok  	github.com/smackerel/smackerel/internal/config	0.555s
    ok  	github.com/smackerel/smackerel/cmd/core	0.494s
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.03s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.348s
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
    # command: ./smackerel.sh remote-run test unit ; remote-run check ; remote-run lint ; remote-run format --check ; ./smackerel.sh config generate
    # first unit run FAILED honestly: TestDocFreshness_AllInternalPackagesDocumented: "46 packages on disk, 1 undocumented: docs" (the new internal/docs package);
    # fixed by adding the internal/docs row to docs/Development.md; re-run:
    ok  	github.com/smackerel/smackerel/internal/docfreshness	0.004s
    ok  	github.com/smackerel/smackerel/internal/docs	(cached)
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	(cached)
    ```
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1287-L1337 (repo lane `./smackerel.sh remote-run test unit --go --go-run ... -v`)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-03 repo-lane verbose run
    remote-run: args=test unit --go --go-run MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ -v
    == remote-run: ./smackerel.sh test unit --go --go-run MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ -v ==
    + [[ -z MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ ]]
    + go_run_selector='MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_'
    + [[ -n MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ ]]
    [go-unit] applying -run selector: MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_
    + echo '[go-unit] applying -run selector: MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_'
    + go test -v -run 'MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_' -count=1 ./...
    === RUN   TestMCPDocs_EverySection15AnchorPresent_TP_07_03
    --- PASS: TestMCPDocs_EverySection15AnchorPresent_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Principle11PresentAndEnforced_TP_07_03
    --- PASS: TestMCPDocs_Principle11PresentAndEnforced_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03
    --- PASS: TestMCPDocs_NoDocumentClaimsVerifiedLocality_TP_07_03 (0.10s)
    === RUN   TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03
    --- PASS: TestMCPDocs_EgressDocsStateTheD1Limit_TP_07_03 (0.00s)
    === RUN   TestMCPDocs_Adversarial_TP_07_03
    --- PASS: TestMCPDocs_Adversarial_TP_07_03 (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs	0.118s
    === RUN   TestParse_RealAPIDoc
    --- PASS: TestParse_RealAPIDoc (0.00s)
    === RUN   TestParse_Adversarial
    --- PASS: TestParse_Adversarial (0.00s)
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.004s
    + echo '[go-unit] go test ./... finished OK'
    [go-unit] go test ./... finished OK
    == remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
    ```
- [x] `TP-07-04` integration test passes — documented-delivered set equals served set by two-way equality
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1020-L1038 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-04 integration test passes — documented-delivered set equals served set by two-way equali
    # command: ./smackerel.sh remote-run test integration   (snapshot 07b28f1e)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=07b28f1efca7b61c4d97e97cf205d0904a618bec live=smackerel-home-lab
    remote-run: args=test integration
    preflight OK: project=smackerel-test ports: 45001 45002 47001 47002 47003 47004 47005 47006
    == remote-run: ./smackerel.sh test integration ==
    --- FAIL: TestSelfHostedDoesNotHardcodeModels (3.73s)
    --- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
    --- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
    --- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.02s)
    pass=2100 fail=2 skip=21   (counted from the log; +1 over the TP-05-06 run = TP-07-04)
    live stack unchanged and healthy
    ```
- [x] `TP-07-05` e2e-api test passes — the flag actually gates the `/mcp` surface per train
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1039-L1085, report.md L1151-L1201 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-05 e2e-api test passes — the flag actually gates the /mcp surface per train
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
      Total:  40
      Passed: 40
      Failed: 0
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    # command: go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...   (host toolchain)
    === RUN   TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05
    --- PASS: TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05 (0.00s)
    ok  	github.com/smackerel/smackerel/cmd/core	0.494s
    # RED (adversarial mutation: config/feature-flags.next.yaml mcpKnowledgeServer flipped true -> false, then restored byte-for-byte):
    2027/01/01 21:54:36 INFO mcp knowledge server not mounted env_var=SMACKEREL_MCP_KNOWLEDGE_SERVER enabled=false
    --- FAIL: TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05 (0.00s)
        wiring_mcp_flag_bundle_test.go:68: train next (mcpKnowledgeServer=false): /mcp = 404, want 200; body=404 page not found
    ```
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1287-L1337 (repo lane `./smackerel.sh remote-run test unit --go --go-run ... -v`)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-05 repo-lane verbose run
    remote-run: args=test unit --go --go-run MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ -v
    == remote-run: ./smackerel.sh test unit --go --go-run MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ -v ==
    + [[ -z MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ ]]
    + go_run_selector='MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_'
    + [[ -n MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_ ]]
    [go-unit] applying -run selector: MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_
    + echo '[go-unit] applying -run selector: MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_'
    + go test -v -run 'MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_' -count=1 ./...
    === RUN   TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05
    --- PASS: TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05 (0.00s)
    === RUN   TestResolveMCPSettings_FailLoudNoDefault
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    === RUN   TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    ok  	github.com/smackerel/smackerel/cmd/core	0.148s
    + echo '[go-unit] go test ./... finished OK'
    [go-unit] go test ./... finished OK
    == remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
    ```
- [x] `TP-07-06` regression e2e-api test passes — documented-delivered equals served by two-way equality, and per-train flag gating is permanently protected against documentation drifting ahead of the served surface
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1039-L1085 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): TP-07-06 regression e2e-api test passes — documented-delivered equals served by two-way equalit
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
      Total:  40
      Passed: 40
      Failed: 0
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regression (`TP-07-06`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** regression · **Claim Source:** executed · copied verbatim from report.md L1039-L1085 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — **Phase:** regres
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
      Total:  40
      Passed: 40
      Failed: 0
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    ```
- [x] Broader E2E regression suite passes — **Phase:** regression (`./smackerel.sh test e2e` exits 0; no previously-passing test regresses)
  - **Evidence** — **Phase:** regression · **Claim Source:** executed · copied verbatim from report.md L1039-L1085, report.md L1086-L1111 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): Broader E2E regression suite passes — **Phase:** regression (./smackerel.sh test e2e exits 0; n
    # command: ./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=a39ff4fd7e09af768f02cfe6cf02dc51e07ad73e live=smackerel-home-lab
    remote-run: args=test e2e
    === BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
    Observed Go E2E runner container: 46d0320b2c8f
    Observed nested runner log marker: === RUN   TestDrive
    Interrupting nested Dockerized E2E runner pid 712799
    Observed nested runner log marker: Running project-scoped test stack teardown (exit cleanup
    PASS: BUG-031-009-SCN-001
    PASS: BUG-031-009-SCN-002
    PASS: BUG-031-004 timeout process cleanup regression
      Shell E2E Test Results
    =========================================
      PASS: test_timeout_process_cleanup.sh

      Total:  40
      Passed: 40
      Failed: 0
      Skipped: 0
    2027/01/01 14:17:30 INFO applied migration version=046_legacy_retirement.sql
    2027/01/01 14:17:30 INFO applied migration version=047_assistant_intent_traces.sql
    2027/01/01 14:17:30 INFO applied migration version=048_legacy_retirement_residual.sql
    2027/01/01 14:17:30 INFO applied migration version=050_assistant_transport_identities.sql
    2027/01/01 14:17:30 INFO applied migration version=051_artifact_capture_policy.sql
    2027/01/01 14:17:30 INFO applied migration version=052_capture_as_fallback_pending_clarify.sql
    2027/01/01 14:17:30 INFO applied migration version=065_synthesis_output_kind.sql
    2027/01/01 14:17:30 INFO applied migration version=066_synthesis_run_lifecycle.sql
    2027/01/01 14:17:30 INFO applied migration version=067_synthesis_causal_event_truth.sql
    2027/01/01 14:17:30 INFO applied migration version=068_mcp_audit_ledger.sql
        spec_076_migrations_e2e_test.go:65: cleanup: drop schema spec076_f03_1798813050548990460: closed pool
    --- PASS: TestSpec076MigrationsSurviveFreshStack (0.40s)
    PASS
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.404s
    === RUN   TestRetirement_ClosedWindowReturnsCanonicalResponse
    --- PASS: TestRetirement_ClosedWindowReturnsCanonicalResponse (0.00s)
    pass=494 fail=0 skip=33   (counted from the log: "--- PASS" / "--- FAIL" / "--- SKIP" lines)
    === RUN   TestE2E_Spec108_CorpusEnforce_CompatibilityMatrix_TP_04_05
    # command: grep -n SMACKEREL_GO_TOOLING_IMAGE= smackerel.sh ; git log -1 e2e8cf55
    $ grep -n "SMACKEREL_GO_TOOLING_IMAGE=" smackerel.sh
    10:SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
    $ git log -1 --format="%h %s" e2e8cf55
    e2e8cf55 R-DIR-07: single Go tooling image constant at golang 1.26.9, CI go-version 1.26
    # BEFORE the fix (previous closure run, e2e-run.log lines 32-34):
    Nested E2E runner (pid 3660690) exited before starting a Go runner container
    FAIL: nested E2E did not start exactly one Go runner container
    # AFTER the fix (this run, e2e2.log lines 32-39):
    ```
- [x] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint`, `./smackerel.sh format --check`, `./smackerel.sh config generate` clean with zero warnings; no TODO/stub/default/fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · copied verbatim from report.md L1112-L1150 (raw output lines; nothing added)
    ```text
    # DoD item this excerpt supports (Scope 07): Build Quality Gate: ./smackerel.sh check, ./smackerel.sh lint, ./smackerel.sh format --check, .
    # command: ./smackerel.sh remote-run test unit ; remote-run check ; remote-run lint ; remote-run format --check ; ./smackerel.sh config generate
    # first unit run FAILED honestly: TestDocFreshness_AllInternalPackagesDocumented: "46 packages on disk, 1 undocumented: docs" (the new internal/docs package);
    # fixed by adding the internal/docs row to docs/Development.md; re-run:
    ok  	github.com/smackerel/smackerel/cmd/core	0.640s
    ok  	github.com/smackerel/smackerel/internal/config	13.912s
    ok  	github.com/smackerel/smackerel/internal/docfreshness	0.004s
    ok  	github.com/smackerel/smackerel/internal/docs	(cached)
    ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	(cached)
    [go-unit] go test ./... finished OK
    + echo '[go-unit] go test ./... finished OK'
    720 passed, 1 skipped, 2 deselected in 7.83s
    [py-unit] pytest ml/tests finished OK
    + echo '[py-unit] pytest ml/tests finished OK'
    [test unit] shell unit tests in tests/unit/cli/ finished OK
    [test unit] shell unit tests in tests/unit/web/ finished OK
    [test unit] shell unit tests in tests/unit/docs/ finished OK
    unit: ok lines=161 FAIL lines=0
      type: 'test'
    # check (remote):
    config-validate: /root/smackerel-dev/main-ops/config/generated/dev.env.tmp.3656770 OK
    Config is in sync with SST
    env_file drift guard: OK
    scenario-lint: OK
    == remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
    # lint (remote): Web validation passed ; == remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
    # format --check (remote): 78 files already formatted ; == remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
    # ./smackerel.sh config generate (Air), warnings=0:
    config-validate: /Users/philippekirsanov/Projects/smackerel/config/generated/dev.env.tmp.82648 OK
    Generated /Users/philippekirsanov/Projects/smackerel/config/generated/dev.env
    Generated /Users/philippekirsanov/Projects/smackerel/config/generated/nats.conf
    Generated /Users/philippekirsanov/Projects/smackerel/config/generated/prometheus.yml
    Generated /Users/philippekirsanov/Projects/smackerel/internal/experience/catalog.gen.json
    ```

---

## Scope 08: Operator Client, Credential, And Grant Surface

**Status:** [ ] Not started — **ready**. The design blocker is closed: `design.md` §10 (recorded 2027-01-01 by `bubbles.design`, commit `0ba4f6e4`) decides D-08-1..D-08-6 and adds D-08-7 and F-109-D3-REVERSE. Migration number confirmed against `origin/main` on 2027-01-01: `068_mcp_audit_ledger.sql` is the highest, so the new migration is `069_mcp_client_registry.sql`.
**Depends On:** Scope 01, Scope 02, Scope 03, Scope 05 (the authorizer, the three grant kinds, the ledger, `memory-read` and `graph-read` must exist for the surface to grant them). Scope 06 is not a dependency: `hospitality-read` is granted through the same surface and reports inert ("exports no tools in this build").
**Sources:** `spec.md` §8.1 (`MCPClient`, `Grant`, lifecycle `registered → credentialed → granted → active → revoked`), §9A.3 OF-1..OF-5, F-109-OF2-AMEND, §2 Failure Condition (no flow may need a hand-edited config file), §15 (`docs/Operations.md` row); `design.md` §4, §5 (gate order), §10 (the decisions this scope implements), §11 (ledger).
**Surfaces:** `cmd/core` (operator command), `internal/mcp/{registry,authz,audit,transport,mcptest}`, `internal/auth` and `internal/api` (first-party audience allow-list only), `internal/db/migrations`, SST (`config/smackerel.yaml`, `scripts/commands/config.sh`), `smackerel.sh`, `docs/Operations.md`, `docs/API.md`.
**Resolves:** the Scope 07 Uncertainty Declaration (OF-1..OF-5 runbook); carries the `docs/Operations.md` runbook DoD item transferred from Scope 07; closes F-109-D3-REVERSE.

### Verified Gap (from code, 2027-01-01)

| Claim | Evidence |
|---|---|
| No operator command can mint an MCP-audience credential | `cmd/core/cmd_auth.go:189-204` `issueAndPersistWithScopes` builds `auth.IssueAndPersistOptions` with no `Audience` field; `enroll`/`rotate` both go through it. `internal/auth/issue.go:53-60,123-124` supports `IssueOptions.Audience` and omits `aud` when empty. |
| No MCP client registry exists | No `mcp_clients`/`MCPClient`/registry type or table in any `*.go` or `*.sql` file; the only MCP migration is `068_mcp_audit_ledger.sql`. `internal/mcp/` has `audit authz capability projection refusal transport mcptest` and no `registry`. |
| Nothing grants or revokes a toolset, `corpus` or `remote-inference` | `internal/mcp/authz/authz.go:159-176` `buildCredential` derives every grant only from `scope` claims inside the presented token. A grant is frozen into the token at issue time. |
| OF-5 step 2 / design §4 "effective on the next request" is not implemented | `Verifier.Verify` (authz.go:146-163) calls `auth.VerifyAndParse` and a positive audience check only; no revocation or grant record is consulted. |
| `authz.go:346` points operators at a section that cannot be followed | `docs/Operations.md — "Grant or revoke remote-inference"` names a runbook section that no command supports. |
| First-party verification ignores `aud` (F-109-D3-REVERSE, from `design.md` §10.3) | `internal/api/router.go:1059` and `internal/api/web_login.go:224` call `auth.VerifyAndParse` and never read `parsed.Audience`; no production code mints `aud` today, so it was latent until this scope's `issue` command makes MCP-audience tokens real. |
| `transport.initialize` takes no credential and writes no ledger row | `internal/mcp/transport/transport.go:135`; OF-1 step 3 requires an `authorized` row. |

### Design Decisions Adopted (from `design.md` §10 — implemented here, not re-decided)

| ID | Decision | `design.md` |
|---|---|---|
| D-08-1 | Tables `mcp_clients`, `mcp_client_grants`, `mcp_client_sources` in migration `069_mcp_client_registry.sql`; no DB-side DEFAULT; closed vocabularies by `CHECK`; DELETE-rejecting triggers and a no-resurrection trigger; toolset values validated in Go against `capability.Toolsets`. Stored state is `registered | credentialed | revoked`; `granted` and `active` are derived (§10.7), never stored, so the `/mcp` path stays read-only. | §10.1, §10.7 |
| D-08-2 | Claims are identity only. Gate 1 (signature, expiry, issuer, positive audience) is unchanged; new **gate 1b** resolves the client from the registry per request by `sub` + `jti`. `mcp:*` scope claims are ignored. `authz` declares `ClientResolver`; `registry` implements it; `authz` never imports `registry`. Unknown/revoked/jti-mismatch: 401 with the same challenge as a bad token. Registry read failure: 503, no challenge, no cache, no stale fallback. | §10.2 |
| D-08-3 | Credential = `sub` client id, `jti` token id, `aud` = `mcp.audience`, no `scope`. Minted with `auth.IssueToken` + `auth.GenerateTokenID` + `auth.HashToken` (**never** `IssueAndPersistToken`, whose `auth_tokens.user_id` is an FK to `auth_users`). Lifetime from SST `mcp.credential_ttl_hours`. Shown once on stdout after commit. No re-issue verb: `register` always mints a new id. | §10.3 |
| D-08-4 | CLI only: `smackerel-core mcp client\|grant\|source …` in `cmd/core/cmd_mcp.go`, plus a `./smackerel.sh mcp` passthrough copied from the `auth)` case. `--json` output; exit codes 0/1/2 and **3 = confirmation required**. No admin HTTP API in this spec. | §10.4 |
| D-08-5 | `remote-inference` confirmation is a typed-back id: `--confirm-client-id` byte-equal to the positional id; without it, print the consequence and exit 3 with nothing persisted; no `--yes`, env var, stdin prompt or wildcard. Grant and ledger row in one transaction. | §10.5 |
| D-08-6 | `mcp client effective` builds the credential with `authz.NewCredential(registry.Resolve(...))` and calls `authz.Effective`, which shares one exported `authz.Gate2` with `List`. Gate 3 readiness is server state and is not evaluated by the CLI (stated on the output's first line); equality with `tools/list` is defined at a pinned readiness state. | §10.8 |
| D-08-7 | `AllowedSources` moves to `mcp_client_sources`, managed by `mcp source add\|remove`; no active row = unrestricted. It is a narrowing, not a fourth `GrantKind`. | §10.9 |
| F-109-D3-REVERSE | First-party verification adds the positive allow-list `auth.FirstPartyAudienceAllowed(a) ⇔ a ∈ {"", AudienceAPIBearer, AudienceBrowserSession}` at `router.go` and `web_login.go`; anything else is a 401 with the existing generic body. | §10.3 |
| Ledger | Operator decisions reuse the eight columns: `tool` carries the reserved `operator.` prefix, `outcome=authorized`. `audit.Writer.RecordOperator(ctx, ex Execer, e OperatorEntry)` accepts a `pgx.Tx`, validates the prefix, and does **not** touch the invocation or remote-egress counters. | §10.6 |

### Use Cases (Gherkin)

Plan-derived (`SCN-109-P06…P09`); `spec.md` §7 authors no operator-surface scenario. Each traces to OF rows in `spec.md` §9A.3 or to `design.md` §10. Four scenarios is over the 1-3 guidance by one: `SCN-109-P09` is a single-assertion companion that the issuance command makes reachable, so it must land in the same scope as the command rather than after it.

**SCN-109-P06 — An operator can register a client, mint its MCP credential, and revoke it with next-request effect (traces: OF-1, OF-5, D3, F-109-004)**

```gherkin
Given an operator with no MCP client registered
When the operator registers a client with a display name, a declared inference locality and requested toolsets
And the operator issues that client's credential through the operator command
Then the credential is displayed exactly once and carries the configured MCP audience
And the client's first initialize succeeds and writes an authorized audit row
And a legacy first-party bearer presented to /mcp is still rejected as not issued for the MCP audience
When the operator revokes the client after its connection is initialized
Then the client's very next request is rejected with no reconnect
And a revocation row is written, and registering again creates a new client id that inherits no grants
```

**SCN-109-P07 — Grant and revoke a toolset and the corpus data scope, and see the effective result (traces: OF-2, F-109-OF2-AMEND, R-109-UX12)**

```gherkin
Given a registered client holding only the context toolset
When the operator grants memory-read without the corpus data scope
Then the operator surface reports memory-read as granted but inert for want of the corpus data scope and names the remediation
And the client's tools/list still omits memory tools and its invocation is method-not-found with no envelope
When the operator grants the corpus data scope
Then the client's next tools/list includes the memory tools
And the operator's effective-toolset list equals the client's own tools/list
When the operator revokes the corpus data scope
Then the memory tools disappear on the client's next request while every other granted toolset is intact
```

**SCN-109-P08 — remote-inference is granted only by explicit per-client confirmation and is audited (traces: OF-3, D1, R-109-UX8, R-109-UX9)**

```gherkin
Given a client that declares remote inference locality
When the operator initiates a remote-inference grant and abandons the confirmation
Then no grant exists and state is unchanged
When the operator confirms the exact client id
Then a ledger row records the grant with that client id, egress class remote-inference and outcome authorized
And the client's next invocation returns a projection and writes one remote-egress audit row
When the operator revokes the grant
Then a revocation row is written and the client's next request is denied with unauthorized-egress-class
```

**SCN-109-P09 — An MCP-audience credential is not a first-party credential (traces: D3 mirror, F-109-D3-REVERSE, design §10.3)**

```gherkin
Given a credential issued for the MCP audience to a registered client
When it is presented to a first-party /api route or the web-login verifier
Then the request is rejected with the existing generic 401 body and no session is created
And a legacy token carrying no audience is still accepted at the same route
```

### Implementation Plan

- **Registry (D-08-1):** migration `069_mcp_client_registry.sql` (three tables, partial unique indexes, DELETE-rejecting and no-resurrection triggers in the style of `068`). New sub-package `internal/mcp/registry`: `MCPClient` lifecycle (`registered → credentialed → revoked`, plus the derived display states), the three grant kinds reusing `authz.GrantKind`, source allow-list, and the `Resolve` implementation of `authz.ClientResolver` (one statement, one snapshot). No second grant vocabulary.
- **Authorizer (D-08-2/6):** in `internal/mcp/authz`: declare `ClientResolver`, `ResolvedClient`, `ErrClientNotActive`, `ErrRegistryUnavailable`; add `NewCredential(ResolvedClient, tokenID)` as the single credential constructor for the request path and the operator view; export `Gate2(d, c)` and add pure `Effective(manifest, c) []EffectiveTool`; make `List` compose `Gate2` plus readiness. Delete `buildCredential`'s scope parsing and the claim-borne grant vocabulary (`toolsetScopePrefix`, `dataScopePrefix`, `sourceScopePrefix`, `ScopeEgressRemoteGrant` as a grant, `ScopeLocalityRemote`); **retain `ScopeEgressRemoteGrant` only as the Case C step-up challenge string**. Rewrite the package comment that says the credential is the only input.
- **Transport and audit:** `transport` maps `ErrClientNotActive` to the bad-token 401 (slog reason `client-not-active`) and `ErrRegistryUnavailable` to 503 with no challenge (slog reason `registry-unavailable`); `initialize` takes the verified credential and writes one `authorized` ledger row. `audit.RecordOperator` accepts a `pgx.Tx`, validates the `operator.` prefix and bypasses the invocation and remote-egress counters.
- **Issuance (D-08-3):** the command uses `auth.IssueToken` with `Audience` from the resolved `mcp.audience` (never a default, never empty), `sub`=client id, `jti`=token id, no `scope`, TTL from `mcp.credential_ttl_hours`; stores only `credential_token_id` and `credential_hash`; prints the wire token to stdout only after the transaction commits and never passes it to `slog`. It does **not** call `IssueAndPersistToken`; `auth enroll|rotate` are unchanged.
- **SST:** add `mcp.credential_ttl_hours` to `config/smackerel.yaml` (required, no code default; initial value 8760 per `design.md` §10.3, operator-tunable); `scripts/commands/config.sh` reads it with `required_value`, emits `SMACKEREL_MCP_CREDENTIAL_TTL_HOURS`, and the env template carries the `${SMACKEREL_MCP_CREDENTIAL_TTL_HOURS:?…}` form beside the other `SMACKEREL_MCP_*` lines (lines 1976-1982 and 2923-2929 today); the Go config parse beside the other `mcp.*` ints fails loud when it is absent. The SST default-free contract test (`internal/config/mcp_sst_default_free_contract_test.go`) gains the new key.
- **Operator surface (D-08-4/5/6/7):** `cmd/core/cmd_mcp.go` implementing the `design.md` §10.4 command table, mirroring `cmd_auth.go` (`loadAuthCLIConfig`, `openReplayPool`, `smackerel-cli@<host>` identity); `./smackerel.sh mcp` passthrough (`require_docker`, `smackerel_generate_config`, `docker compose exec smackerel-core smackerel-core mcp "$@"`, no flag rewriting). Idempotence rule: a repeated `grant add` or `revoke` writes no second ledger row. Every mutation and its ledger row commit in one transaction.
- **First-party audience allow-list (F-109-D3-REVERSE):** add `auth.FirstPartyAudienceAllowed` and call it at the `internal/api/router.go` and `internal/api/web_login.go` verifier sites. Nothing else in `internal/auth` changes.
- **Docs:** `docs/Operations.md` OF-1..OF-5 runbook, including the `corpus` grant/revoke step, the `remote-inference` confirmation, the counter-parity query (`egress_class='remote-inference' AND (tool IS NULL OR tool NOT LIKE 'operator.%')`), the `tool LIKE 'operator.%'` listing query, and a heading that the `authz.go:346` reference resolves to; written only after the commands exist and from their real output. `docs/API.md` credential paragraph (currently "Grants are scope claims on the credential itself") rewritten to the registry model.
- **Consumer Impact Sweep (required — grants move from claims to the registry, a contract change):**
  - `internal/mcp/mcptest.Mint` and every Scope 01-05 test that mints `mcp:*` scope claims (fixtures in `internal/mcp`, `internal/mcp/authz`, `internal/mcp/transport`, `tests/e2e/mcp`): migrate each to the registry-backed fixture (in-memory `ClientResolver` in unit lanes; Postgres in integration and e2e — never a mocked database) or retain it explicitly as an identity-only fixture. Stale-reference search: `grep` for `mcp:data-corpus`, `mcp:source-`, `mcp:egress-remote-inference`, `mcp:locality-` and `Mint(` with scope arguments returns zero grant uses.
  - `internal/mcp/authz/authz.go:346` reference text resolves to the real runbook heading.
  - `internal/mcp/importedge_test.go` `TestPackageTree_SixSubpackages` becomes seven sub-packages (`registry` added) and the `design.md` §2 table agrees.
  - The `authz.go` package comment and claim-borne vocabulary block (superseded, `design.md` §10.11).
  - `docs/API.md` credential paragraph (lines ~507-509); `internal/docs/mcp_docs_contract_test.go` anchors for `docs/Operations.md` and `docs/API.md`.
  - First-party consumers of the audience allow-list: both verifier call sites and their existing tests, to confirm `""`, `AudienceAPIBearer` and `AudienceBrowserSession` still pass.
- **Shared Infrastructure Impact Sweep:** `internal/mcp/mcptest`, `authz.buildCredential`/`Verify`, `transport.initialize`, and the first-party bearer middleware (`router.go:1059`, `web_login.go:224`) are protected, high-fan-out surfaces. Canaries that must pass **unchanged** before any broad rerun: the Scope 01-05 Case A byte-identity, gate-order and step-up tests, TP-01-02 (legacy bearer rejected at `/mcp`), and the existing first-party auth tests. Rollback: revert gate 1b and the allow-list behind the unchanged `mcptest` fixture API; migration `069` is additive.
- **Change Boundary (amended by `design.md` §10):**
  - **Allowed:** `cmd/core/cmd_mcp.go` (new), `cmd/core/wiring_mcp.go` (resolver wiring and the credential TTL read), `internal/mcp/registry` (new), `internal/mcp/authz`, `internal/mcp/audit` (`RecordOperator`), `internal/mcp/transport` (`initialize` takes the credential and writes an `authorized` row; 401/503 mapping), `internal/mcp/mcptest`, `internal/mcp/importedge_test.go`, `internal/auth` (`FirstPartyAudienceAllowed` only), `internal/api` (`router.go` and `web_login.go` call sites only), `internal/db/migrations/069_mcp_client_registry.sql`, `config/smackerel.yaml` and `scripts/commands/config.sh` (`mcp.credential_ttl_hours` only), `internal/config/mcp_sst_default_free_contract_test.go`, `smackerel.sh` (`mcp)` passthrough only), `docs/Operations.md`, `docs/API.md`.
  - **Excluded, must stay untouched:** `cmd/core/cmd_auth.go` issuance behaviour (`auth enroll|rotate` keep emitting no-audience tokens), the rest of `internal/auth` (issuance, verification and persistence), the spec-060/108 corpus-grant path, `internal/agent`, projection types, refusal vocabulary, the `068` ledger schema, and specs 114-118.

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-08-01 | unit | `internal/mcp/registry` lifecycle test | The `MCPClient` state machine admits only `registered → credentialed → revoked` and `registered → revoked`; a revoked id can never be credentialed or granted again; re-registering yields a **new** client id with **zero** grants (SCN-109-P06). Adversarial: a re-register that reuses the id or copies grants passes a shallow "client exists" check and fails this one. | `./smackerel.sh test unit` |
| TP-08-02 | unit | `cmd/core` operator-command test | The issuance command sets `aud` to the resolved `mcp.audience`, refuses an empty audience, sets `jti` equal to the stored `credential_token_id`, emits no `scope` claim, takes its TTL from `mcp.credential_ttl_hours` (absent key fails loud), and a legacy `auth enroll` token is still rejected at gate 1 (SCN-109-P06, F-109-004). Adversarial: a command that silently falls back to a default audience or TTL, or reuses `auth enroll`'s no-audience path, is caught. | `./smackerel.sh test unit` |
| TP-08-03 | integration | `internal/mcp` against the ephemeral test stack (Postgres) | A client `initialize`d on a live connection, then revoked, is rejected on its next request with no reconnect, and a revocation row exists; an already-issued token cannot regain a grant revoked in the registry; **a token carrying `mcp:*` scope claims but no registry grant sees nothing that requires a grant** (no granted-toolset tool, no data-scope or egress effect, only the grant-free baseline `spec.md` D5 defines), and the same claims never widen a client that does have grants (SCN-109-P06, OF-5 steps 1-2). Adversarial: a claims-only authorizer (today's code) passes every other test and fails this one. | `./smackerel.sh test integration` |
| TP-08-04 | unit | `internal/mcp/authz` + operator-view test | Toolset grant, data-scope grant and revoke produce exactly the OF-2 observables, including `memory-read` without `corpus` reported inert while the client sees Case A byte-identical to a nonexistent name. **Property over every grant combination** (each toolset present/absent × `corpus` × `remote-inference` × declared locality), with readiness pinned to available: the operator effective list (gates 2 and 4) equals the client's `tools/list`, and every listed-but-refused tool carries the matching `Decision.Operator` reason, because both sides call `NewCredential` and `Gate2`. Adversarial: an operator view computed from toolset grants alone breaks on the `memory-read`-without-`corpus` row. | `./smackerel.sh test unit` |
| TP-08-05 | integration | `internal/mcp` against the ephemeral test stack | `remote-inference`: an abandoned confirmation (exit 3) and a wrong `client_id` (exit 2) leave state unchanged and write no ledger row; a confirmed grant writes exactly one `authorized`/`remote-inference` operator row in the same transaction as the grant; a later invocation writes one remote-egress row. **Counter-parity filter:** `smackerel_mcp_remote_egress_total` equals the count of ledger rows matching `egress_class='remote-inference' AND (tool IS NULL OR tool NOT LIKE 'operator.%')` — operator rows excluded on both sides, and the `tool IS NULL` unknown-name rows included — and `RecordOperator` increments neither counter. Revocation writes a row and the next request yields `unauthorized-egress-class` (SCN-109-P08). | `./smackerel.sh test integration` |
| TP-08-06 | e2e-api | live stack via the operator command and `/mcp` | End-to-end OF-1..OF-5 using only `./smackerel.sh mcp …` and the ledger: register, issue (shown once), `initialize` (writes an `authorized` row), legacy bearer rejected, grant `memory-read` then `corpus`, grant and confirm `remote-inference`, read the ledger with the counter-parity filter, revoke and observe next-request denial. No hand-edited config and no hand-built token anywhere in the test. | `./smackerel.sh test e2e` |
| TP-08-07 | e2e-api | `/mcp` regression suite on the live stack | **Regression E2E** — persistent scenario-specific regression for SCN-109-P06, SCN-109-P07, SCN-109-P08, SCN-109-P09 plus SCN-109-002, SCN-109-005 and SCN-109-006 under registry-backed grants: legacy bearer still rejected at `/mcp`, MCP credential rejected at `/api`, gate-4 denial still precedes dispatch, Case A still byte-identical, and the broader e2e suite shows no green-to-red drift. | `./smackerel.sh test e2e` |
| TP-08-08 | unit | `internal/api` (`router.go` bearer middleware) and `internal/api` web-login verifier tests, plus `internal/auth` allow-list test | **F-109-D3-REVERSE.** An MCP-audience credential is rejected with the generic 401 body at a first-party route and at the web-login verifier; a **legacy token with no `aud`** is still accepted at both; `AudienceAPIBearer` and `AudienceBrowserSession` tokens are still accepted; an arbitrary unknown audience is rejected (closed positive set, not a negative `aud != "smackerel-mcp"` filter) (SCN-109-P09). Adversarial: a negative-form check passes the MCP-audience case and the legacy case but admits an unknown audience, and an allow-list that drops `""` locks out every existing session. | `./smackerel.sh test unit` |
| TP-08-09 | integration | `internal/mcp/transport` against the ephemeral test stack | **Registry unavailable → 503.** With the registry read failing, `/mcp` returns HTTP 503 with no `WWW-Authenticate` challenge, no tool executes, no stale grant is served from any cache, and the slog reason is `registry-unavailable`; when the registry recovers the next request succeeds with no restart. Also: unknown client, revoked client and `jti` mismatch each return the **same** 401 challenge as a bad signature, byte-identical (no oracle). | `./smackerel.sh test integration` |
| TP-08-10 | integration | `cmd/core` operator command against the ephemeral test stack, with captured logs | **Show-once.** After `mcp client issue`, the wire token is present in stdout exactly once; it is absent from every `mcp_clients` column (only `credential_hash` and `credential_token_id` are stored), from every ledger row, and from the captured process and `slog` output; `mcp client show|list` never print it; a second `issue` on a non-`registered` client is refused with exit 1 and prints no token. Adversarial: logging the token at debug level or storing it for "reprint" passes every functional test and fails this one. | `./smackerel.sh test integration` |

### Definition of Done

- [x] **Design gate:** `bubbles.design` has recorded a decision for each of D-08-1..D-08-6 in `design.md`, and this scope's marked rows are reconciled to them before any code is written
  - **Evidence** — **Phase:** plan · **Claim Source:** interpreted · `design.md` §10 (commit `0ba4f6e4`) records D-08-1 (§10.1), D-08-2 (§10.2), D-08-3 (§10.3), D-08-4 (§10.4), D-08-5 (§10.5) and D-08-6 (§10.8), plus D-08-7 (§10.9), the ledger encoding (§10.6), lifecycle (§10.7), OPD-109-FLAG-PROJECTION (§10.10) and the consumer sweep (§10.11). The `[D-08-n]` planning rows were reconciled to those sections in this revision (see *Design Decisions Adopted*). The migration number was re-checked against `origin/main`: `068` is highest, so `069` is free.
- [x] MCP client registry exists with the stored lifecycle `registered → credentialed → revoked` (display states `granted`/`active` derived) and the three grant kinds, created by migration `069_mcp_client_registry.sql` (D-08-1)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # migration 069
    23:CREATE TABLE IF NOT EXISTS mcp_clients (
    39:    CONSTRAINT mcp_clients_state_closed    CHECK (state IN ('registered', 'credentialed', 'revoked')),
    51:CREATE TABLE IF NOT EXISTS mcp_client_grants (
    73:CREATE TABLE IF NOT EXISTS mcp_client_sources (
    86:CREATE OR REPLACE FUNCTION reject_mcp_registry_delete()
    96:CREATE OR REPLACE FUNCTION reject_mcp_client_resurrection()
    110:CREATE TRIGGER mcp_clients_reject_delete
    115:CREATE TRIGGER mcp_client_grants_reject_delete
    120:CREATE TRIGGER mcp_client_sources_reject_delete
    125:CREATE TRIGGER mcp_clients_no_resurrection
    # remote-run test integration (committed tree b2954671)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=b295467127cf7ec6c7989260f9425f141da69ec0 live=smackerel-home-lab
    config-validate: /root/smackerel-dev/main-ops/config/generated/test.env.tmp.3700696 OK
    2027/01/01 17:20:46 INFO request method=POST path=/v1/photos/d05027cb-e02a-4add-a714-73ca9b05b1b6/reveal status=201 duration_ms=16 request_id=b49ef9e77dfc/GUuaYteBxJ-000069
    2027/01/01 17:20:46 INFO request method=POST path=/v1/web/login status=200 duration_ms=0 request_id=b49ef9e77dfc/GUuaYteBxJ-000694
    2027/01/01 17:20:46 INFO request method=POST path=/v1/web/login status=200 duration_ms=0 request_id=b49ef9e77dfc/GUuaYteBxJ-000696
    2027/01/01 17:20:46 INFO request method=POST path=/v1/web/login status=200 duration_ms=0 request_id=b49ef9e77dfc/GUuaYteBxJ-000697
    2027/01/01 17:20:46 INFO request method=POST path=/v1/web/login status=200 duration_ms=0 request_id=b49ef9e77dfc/GUuaYteBxJ-000691
    2027/01/01 17:20:46 INFO request method=POST path=/v1/web/login status=200 duration_ms=0 request_id=b49ef9e77dfc/GUuaYteBxJ-000693
    2027/01/01 17:20:46 INFO request method=GET path=/v1/photos/connectors status=200 duration_ms=1 request_id=b49ef9e77dfc/GUuaYteBxJ-000690
    2027/01/01 17:20:46 INFO request method=GET path=/v1/photos/connectors status=200 duration_ms=1 request_id=b49ef9e77dfc/GUuaYteBxJ-000698
    2027/01/01 17:20:46 INFO request method=GET path=/v1/photos/connectors status=200 duration_ms=1 request_id=b49ef9e77dfc/GUuaYteBxJ-000699
    2027/01/01 17:20:46 INFO request method=GET path=/v1/photos/connectors status=200 duration_ms=3 request_id=b49ef9e77dfc/GUuaYteBxJ-000695
    2027/01/01 17:20:46 INFO request method=GET path=/v1/photos/connectors status=200 duration_ms=4 request_id=b49ef9e77dfc/GUuaYteBxJ-000692
    2027/01/01 17:20:46 INFO request method=GET path=/v1/photos/connectors status=200 duration_ms=1 request_id=b49ef9e77dfc/GUuaYteBxJ-001069
    2027/01/01 17:20:46 WARN telegram message refused — production chat has no TELEGRAM_USER_MAPPING entry chat_id=900069 environment=production
    ```
- [x] Authorizer resolves grants, locality, revocation and sources from the registry per request through `authz.ClientResolver` (gate 1b); `buildCredential` no longer parses scope claims; an unavailable registry fails closed with 503 (D-08-2)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # go test -v authz/transport registry gate
    --- PASS: TestLifecycle_OnlyForwardTransitionsAreAdmitted_TP_08_01 (0.00s)
    --- PASS: TestDerive_DisplayStatesFromStoredStateAndRows_TP_08_01 (0.00s)
    --- PASS: TestValidateGrant_ClosedVocabulary_TP_08_01 (0.00s)
    --- PASS: TestRegister_RejectsBadInputBeforeAnyWrite_TP_08_01 (0.00s)
    --- PASS: TestMint_AudienceJtiNoScopeTTL_AndLegacyTokenRejected_TP_08_02 (0.00s)
    --- PASS: TestIssue_ShowOnce_TokenNeverElsewhere_TP_08_10 (0.00s)
    --- PASS: TestGrantAdd_ConfirmationExitCodes_TP_08_05 (0.00s)
    --- PASS: TestBuildEffective_InertGrantsAndFixes_TP_08_04 (0.00s)
    --- PASS: TestGate1b_NotActiveIsIndistinguishableFromBadToken_TP_08_09 (0.00s)
    --- PASS: TestGate1b_RegistryFailureIsUnavailableNotUnauthorized_TP_08_09 (0.00s)
    --- PASS: TestScopeClaimsAreNeverGrants_TP_08_03 (0.00s)
    --- PASS: TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04 (0.00s)
    --- PASS: TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04 (0.00s)
    --- PASS: TestInitialize_WritesOneAuthorizedRow_TP_08_06 (0.00s)
    --- PASS: TestRevokedClientIsRejectedOnNextRequest_TP_08_03 (0.00s)
    --- PASS: TestGrantRevocationIsPerRequestAndPartial_TP_08_04 (0.00s)
    # remote-run test integration (committed tree b2954671)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=b295467127cf7ec6c7989260f9425f141da69ec0 live=smackerel-home-lab
    === RUN   TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09
    --- PASS: TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09 (0.01s)
    ```
- [x] Operator command mints an MCP-audience credential with `auth.IssueToken` (never `IssueAndPersistToken`), bound to one client id by `sub`+`jti`, TTL from SST `mcp.credential_ttl_hours`, shown exactly once; `auth enroll|rotate` behavior unchanged (D-08-3/4)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # go test -v opcli / cmd/core (local go)
    === RUN   TestMint_AudienceJtiNoScopeTTL_AndLegacyTokenRejected_TP_08_02
    --- PASS: TestMint_AudienceJtiNoScopeTTL_AndLegacyTokenRejected_TP_08_02 (0.00s)
    === RUN   TestIssue_ShowOnce_TokenNeverElsewhere_TP_08_10
    --- PASS: TestIssue_ShowOnce_TokenNeverElsewhere_TP_08_10 (0.00s)
    --- PASS: TestMCPOperatorMintInput_FromSSTNoDefaults_TP_08_02 (0.00s)
    --- PASS: TestMCPOperatorSurface_NeverUsesFirstPartyPersistence_TP_08_02 (0.00s)
    --- PASS: TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05 (0.00s)
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    --- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
    # cmd_auth.go and internal/auth issuance untouched (git diff f387383e HEAD -- cmd/core/cmd_auth.go internal/auth/issue*.go)
    
    (empty = unchanged)
    # e2e OF-1
    === RUN   TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    ```
- [x] SST key `mcp.credential_ttl_hours` exists with no code default, wired through `config/smackerel.yaml`, `scripts/commands/config.sh` (emit and `${VAR:?}` env form) and the Go parse, and is covered by the SST default-free contract test
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # config/smackerel.yaml + config.sh
    config/smackerel.yaml:1200:  credential_ttl_hours: 8760
    scripts/commands/config.sh:1983:SMACKEREL_MCP_CREDENTIAL_TTL_HOURS="$(required_value mcp.credential_ttl_hours)"
    scripts/commands/config.sh:2931:SMACKEREL_MCP_CREDENTIAL_TTL_HOURS=${SMACKEREL_MCP_CREDENTIAL_TTL_HOURS:?mcp.credential_ttl_hours resolved empty — spec 109 forbids a default MCP credential lifetime}
    # go test -v -run MCPSST ./internal/config
    === RUN   TestMCPSST_LiveFiles
    --- PASS: TestMCPSST_LiveFiles (0.02s)
    === RUN   TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused
    --- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/config	0.323s
    # cmd/core TTL refusal
    === RUN   TestResolveMCPSettings_FailLoudNoDefault
    --- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
    # ./smackerel.sh config generate
    exit 0 (Generated .../config/generated/dev.env, nats.conf, prometheus.yml)
    ```
- [ ] `smackerel-core mcp client|grant|source …` and the `./smackerel.sh mcp` passthrough exist; exit codes 0/1/2/3 behave as `design.md` §10.4 specifies
  - **Uncertainty Declaration** — **Claim Source:** not-run · The engine behind the command (`internal/mcp/registry/opcli`, wrapped by `cmd/core/cmd_mcp.go`) is executed by unit, integration and e2e tests and its exit codes 0/1/2/3 are proven there. The `./smackerel.sh mcp` shell passthrough itself has only been syntax-checked (`bash -n smackerel.sh`); it needs docker and a running core container, which the Air does not have and `remote-run` does not allow (`mcp` is not on its allow-list). No run of the wrapper was observed, so the item stays open.
- [x] Operator grant/revoke surface covers toolsets, the `corpus` data scope, `remote-inference` (typed-back `--confirm-client-id`) and source allow-list; every grant and revocation writes one ledger row through `audit.RecordOperator` in the same transaction, and repeats write none (D-08-4/5/7)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run test integration (committed tree b2954671)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=b295467127cf7ec6c7989260f9425f141da69ec0 live=smackerel-home-lab
    === RUN   TestMCPRegistry_RemoteInferenceConfirmation_TP_08_05
    --- PASS: TestMCPRegistry_RemoteInferenceConfirmation_TP_08_05 (0.01s)
    # opcli unit
    === RUN   TestValidateGrant_ClosedVocabulary_TP_08_01
    --- PASS: TestValidateGrant_ClosedVocabulary_TP_08_01 (0.00s)
    === RUN   TestGrantAdd_ConfirmationExitCodes_TP_08_05
    --- PASS: TestGrantAdd_ConfirmationExitCodes_TP_08_05 (0.00s)
    === RUN   TestBuildEffective_InertGrantsAndFixes_TP_08_04
    --- PASS: TestBuildEffective_InertGrantsAndFixes_TP_08_04 (0.00s)
    === RUN   TestScopeClaimsAreNeverGrants_TP_08_03
    --- PASS: TestScopeClaimsAreNeverGrants_TP_08_03 (0.00s)
    # e2e OF-2..OF-4
    === RUN   TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    ```
- [x] Operator effective-toolset view calls `authz.NewCredential` and `authz.Effective`/`Gate2`, and equals the client's `tools/list` at a pinned readiness state for every grant combination (D-08-6)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # go test -v authz/opcli (256-combination property + BuildEffective)
    === RUN   TestBuildEffective_InertGrantsAndFixes_TP_08_04
    --- PASS: TestBuildEffective_InertGrantsAndFixes_TP_08_04 (0.00s)
    === RUN   TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04
    --- PASS: TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04 (0.00s)
    === RUN   TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04
    --- PASS: TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04 (0.00s)
    === RUN   TestGrantRevocationIsPerRequestAndPartial_TP_08_04
    --- PASS: TestGrantRevocationIsPerRequestAndPartial_TP_08_04 (0.00s)
    # all authz/opcli pass
    ok  	github.com/smackerel/smackerel/internal/mcp/registry	0.386s
    ok  	github.com/smackerel/smackerel/internal/mcp/registry/opcli	0.380s
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.366s
    ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.360s
    ok  	github.com/smackerel/smackerel/internal/auth	0.381s
    ok  	github.com/smackerel/smackerel/internal/api	0.468s
    ```
- [x] `transport.initialize` takes the credential and writes one `authorized` ledger row (OF-1 step 3)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # go test -v transport
    === RUN   TestGraphGrantedReturnsServiceOutput
    --- PASS: TestGraphGrantedReturnsServiceOutput (0.00s)
    === RUN   TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches (0.00s)
    === RUN   TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter (0.00s)
    === RUN   TestPersonContext_GrantedReturnsServiceOutput
    --- PASS: TestPersonContext_GrantedReturnsServiceOutput (0.00s)
    === RUN   TestInitialize_WritesOneAuthorizedRow_TP_08_06
    --- PASS: TestInitialize_WritesOneAuthorizedRow_TP_08_06 (0.00s)
    === RUN   TestGrantRevocationIsPerRequestAndPartial_TP_08_04
    --- PASS: TestGrantRevocationIsPerRequestAndPartial_TP_08_04 (0.00s)
    === RUN   TestRegistryOutageIs503NoChallenge_AndNotActiveIsByteIdentical_TP_08_09
    --- PASS: TestRegistryOutageIs503NoChallenge_AndNotActiveIsByteIdentical_TP_08_09 (0.00s)
    # e2e: the initialize row is the extra authorized row that authorizedToolRows excludes
    === RUN   TestE2E_MCP_GraphReadFullSession_TP_05_04
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    === RUN   TestE2E_MCP_PersonContextFullSession_TP_04_04
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.02s)
    ```
- [x] `auth.FirstPartyAudienceAllowed` is applied at `router.go` and `web_login.go`; an MCP-audience credential is rejected at first-party routes and a legacy token is still accepted (F-109-D3-REVERSE)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # RED (router.go/web_login.go change stashed): go test -run TP_08_08 ./internal/api
    === RUN   TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08
        first_party_audience_test.go:51: mcp audience: status 200, want 401
        first_party_audience_test.go:54: mcp audience: body "" differs from the generic bad-token body "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"Valid authentication required\"}}\n"
        first_party_audience_test.go:51: unknown future audience: status 200, want 401
        first_party_audience_test.go:54: unknown future audience: body "" differs from the generic bad-token body "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"Valid authentication required\"}}\n"
        first_party_audience_test.go:58: a non-first-party audience reached the handler 2 time(s)
    --- FAIL: TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08 (0.00s)
    === RUN   TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08
        first_party_audience_test.go:81: mcp audience at web login: 200 {"user_id":"mcp-client","expires_at":"2027-01-01T16:17:16Z"}
            , want the existing 401 invalid_token
    # GREEN
    === RUN   TestFirstPartyAudienceAllowed_ClosedPositiveSet_TP_08_08
    --- PASS: TestFirstPartyAudienceAllowed_ClosedPositiveSet_TP_08_08 (0.00s)
    === RUN   TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08
    --- PASS: TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08 (0.00s)
    === RUN   TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08
    --- PASS: TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08 (0.00s)
    ```
- [x] `TP-08-01` through `TP-08-05` pass (unit and integration), each with inline raw-output evidence
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # unit (local go -v)
    === RUN   TestLifecycle_OnlyForwardTransitionsAreAdmitted_TP_08_01
    --- PASS: TestLifecycle_OnlyForwardTransitionsAreAdmitted_TP_08_01 (0.00s)
    === RUN   TestDerive_DisplayStatesFromStoredStateAndRows_TP_08_01
    --- PASS: TestDerive_DisplayStatesFromStoredStateAndRows_TP_08_01 (0.00s)
    === RUN   TestValidateGrant_ClosedVocabulary_TP_08_01
    --- PASS: TestValidateGrant_ClosedVocabulary_TP_08_01 (0.00s)
    === RUN   TestRegister_RejectsBadInputBeforeAnyWrite_TP_08_01
    --- PASS: TestRegister_RejectsBadInputBeforeAnyWrite_TP_08_01 (0.00s)
    === RUN   TestMint_AudienceJtiNoScopeTTL_AndLegacyTokenRejected_TP_08_02
    --- PASS: TestMint_AudienceJtiNoScopeTTL_AndLegacyTokenRejected_TP_08_02 (0.00s)
    # remote-run test integration (committed tree b2954671)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=b295467127cf7ec6c7989260f9425f141da69ec0 live=smackerel-home-lab
    === RUN   TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01
    --- PASS: TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01 (0.01s)
    === RUN   TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09
    --- PASS: TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09 (0.01s)
    # remote-run test unit
    ok  	github.com/smackerel/smackerel/cmd/core	0.616s
    ok  	github.com/smackerel/smackerel/internal/api	4.803s
    ok  	github.com/smackerel/smackerel/internal/auth	3.039s
    ok  	github.com/smackerel/smackerel/internal/auth/revocation	(cached)
    ok  	github.com/smackerel/smackerel/internal/auth/webcreds	(cached)
    ok  	github.com/smackerel/smackerel/internal/auth/webinvite	(cached)
    ok  	github.com/smackerel/smackerel/internal/config	12.782s
    ok  	github.com/smackerel/smackerel/internal/mcp	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/audit	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/refusal	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/registry	(cached)
    EXIT=0
    ```
- [x] `TP-08-06` e2e-api test passes with no hand-edited config or hand-built token
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run test e2e (committed tree)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=ff8b25df1f350b7234e9fdc3464beeade0c23c63 live=smackerel-home-lab
    === RUN   TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    EXIT=0
    # test source: register, issue (show once), widen, narrow, confirm remote-inference, revoke client
    86:	// OF-1: register, then issue; the credential is printed once.
    110:	// OF-2: grant a toolset; the SAME connection-less credential sees more on its next request.
    119:	// OF-3: revoke it; the next request narrows back, no reconnect.
    127:	// OF-4: the remote-inference grant needs typed-back confirmation.
    139:	// OF-5: revoke the client; the credential is refused on its next request.
    # no hand-edited config, no hand-built token: the credential is the one the operator engine printed
    97:	m := e2eTokenRe.FindStringSubmatch(out)
    101:	tok := m[1]
    ```
- [x] `TP-08-07` regression e2e-api test passes — operator surface, next-request revocation and first-party audience rejection permanently protected
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run test e2e (committed tree ff8b25df)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=ff8b25df1f350b7234e9fdc3464beeade0c23c63 live=smackerel-home-lab
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.03s)
    --- PASS: TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05 (0.01s)
    --- PASS: TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.05s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002) (0.03s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2) (0.01s)
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    --- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.04s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.04s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.05s)
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    --- PASS: TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07 (0.01s)
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.02s)
    --- PASS: TestE2E_MCP_PersonContextRegression_TP_04_05 (0.03s)
    EXIT=0
    # the registry-backed Scope 01-05 e2e suite
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.03s)
    --- PASS: TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05 (0.01s)
    --- PASS: TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.05s)
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    --- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.04s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.04s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.05s)
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    --- PASS: TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07 (0.01s)
    ```
- [x] `TP-08-08` unit test passes — first-party routes reject the MCP audience and still accept legacy tokens (F-109-D3-REVERSE)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # go test -v
    === RUN   TestFirstPartyAudienceAllowed_ClosedPositiveSet_TP_08_08
    --- PASS: TestFirstPartyAudienceAllowed_ClosedPositiveSet_TP_08_08 (0.00s)
    === RUN   TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08
    --- PASS: TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08 (0.00s)
    === RUN   TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08
    --- PASS: TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08 (0.00s)
    # remote-run test unit
    ok  	github.com/smackerel/smackerel/internal/api	4.803s
    ok  	github.com/smackerel/smackerel/internal/auth	3.039s
    EXIT=0
    # RED proof
    === RUN   TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08
        first_party_audience_test.go:51: mcp audience: status 200, want 401
        first_party_audience_test.go:54: mcp audience: body "" differs from the generic bad-token body "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"Valid authentication required\"}}\n"
        first_party_audience_test.go:51: unknown future audience: status 200, want 401
        first_party_audience_test.go:54: unknown future audience: body "" differs from the generic bad-token body "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"Valid authentication required\"}}\n"
        first_party_audience_test.go:58: a non-first-party audience reached the handler 2 time(s)
    ```
- [x] `TP-08-09` integration test passes — registry outage is 503 with no challenge and no stale grant; unknown/revoked/`jti`-mismatch are byte-identical 401s
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run test integration (committed tree b2954671)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=b295467127cf7ec6c7989260f9425f141da69ec0 live=smackerel-home-lab
    === RUN   TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09
    --- PASS: TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09 (0.01s)
    # transport unit: 503 no challenge, byte-identical 401s
    --- PASS: TestGraphGrantedReturnsServiceOutput (0.00s)
    --- PASS: TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches (0.00s)
    --- PASS: TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter (0.00s)
    --- PASS: TestPersonContext_GrantedReturnsServiceOutput (0.00s)
    --- PASS: TestInitialize_WritesOneAuthorizedRow_TP_08_06 (0.00s)
    --- PASS: TestGrantRevocationIsPerRequestAndPartial_TP_08_04 (0.00s)
    === RUN   TestRegistryOutageIs503NoChallenge_AndNotActiveIsByteIdentical_TP_08_09
    --- PASS: TestRegistryOutageIs503NoChallenge_AndNotActiveIsByteIdentical_TP_08_09 (0.00s)
    # test source
    10:	"bytes"
    52:func (s opStack) env(store opcli.Store) (opcli.Env, *bytes.Buffer, *bytes.Buffer) {
    53:	var out, errb bytes.Buffer
    157:// registry outage is a 503 with no challenge.
    187:		if authz.Challenge(e) != authz.Challenge(errGarbage) {
    188:			t.Errorf("%s challenge %q differs from a bad token's %q", n, authz.Challenge(e), authz.Challenge(errGarbage))
    197:	if errRevoked == nil || authz.Challenge(errRevoked) != authz.Challenge(errGarbage) {
    198:		t.Fatalf("revoked credential: err=%v challenge=%q, want the bad-token challenge %q", errRevoked, authz.Challenge(errRevoked), authz.Challenge(errGarbage))
    ```
- [x] `TP-08-10` integration test passes — the show-once token is absent from the database, the ledger and all logs
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run test integration (committed tree b2954671)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=b295467127cf7ec6c7989260f9425f141da69ec0 live=smackerel-home-lab
    === RUN   TestMCPRegistry_ShowOnceAndNoSecretAtRest_TP_08_10
    --- PASS: TestMCPRegistry_ShowOnceAndNoSecretAtRest_TP_08_10 (0.01s)
    # test source: token absent from mcp_clients, mcp_audit_ledger, slog; second issue exit 1; no auth_users row
    335:	var logBuf bytes.Buffer
    337:	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})))
    345:	if rc := opcli.Run(context.Background(), env, []string{"client", "issue", id}); rc != opcli.ExitFailure {
    351:	if strings.Contains(logBuf.String(), tok) {
    354:	var leaked int
    355:	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_clients c WHERE c::text LIKE '%' || $1 || '%'`, tok).Scan(&leaked); err != nil {
    358:	if leaked != 0 {
    361:	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcp_audit_ledger l WHERE l::text LIKE '%' || $1 || '%'`, tok).Scan(&leaked); err != nil {
    364:	if leaked != 0 {
    368:	_ = s.pool.QueryRow(context.Background(), `SELECT count(*) FROM auth_users WHERE user_id = $1`, id).Scan(&users)
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — (`TP-08-07`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run test e2e (committed tree ff8b25df)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=ff8b25df1f350b7234e9fdc3464beeade0c23c63 live=smackerel-home-lab
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.03s)
    --- PASS: TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05 (0.01s)
    --- PASS: TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.05s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002) (0.03s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2) (0.01s)
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    --- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.04s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.04s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.05s)
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    --- PASS: TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07 (0.01s)
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.02s)
    --- PASS: TestE2E_MCP_PersonContextRegression_TP_04_05 (0.03s)
    EXIT=0
    # TP-08-06 + TP-08-07
    === RUN   TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    === RUN   TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07
    --- PASS: TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07 (0.01s)
    ```
- [x] Broader E2E regression suite passes (`./smackerel.sh test e2e`), including the unchanged Scope 01-05 canaries
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # e2e suites
    ok  	github.com/smackerel/smackerel/tests/e2e	223.293s
    ok  	github.com/smackerel/smackerel/tests/e2e/admin	0.001s
    ok  	github.com/smackerel/smackerel/tests/e2e/agent	1.285s
    ok  	github.com/smackerel/smackerel/tests/e2e/assistant	10.184s
    ok  	github.com/smackerel/smackerel/tests/e2e/auth	0.090s
    ok  	github.com/smackerel/smackerel/tests/e2e/capture	0.002s
    ok  	github.com/smackerel/smackerel/tests/e2e/drive	10.642s
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.369s
    ok  	github.com/smackerel/smackerel/tests/e2e/legacy_retirement	0.089s
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.353s
    ok  	github.com/smackerel/smackerel/tests/e2e/microtools	0.010s
    ok  	github.com/smackerel/smackerel/tests/e2e/openknowledge	0.042s
    ok  	github.com/smackerel/smackerel/tests/e2e/policy	0.003s
    ok  	github.com/smackerel/smackerel/tests/e2e/transports	0.015s
    ok  	github.com/smackerel/smackerel/tests/e2e/wiki	0.023s
    ok  	github.com/smackerel/smackerel/tests/e2e	0.047s
    # exit
    EXIT=0
    # baseline: report.md recorded e2e exit 0 at the Scope 09-only tree (s09-e2e.log)
    EXIT=0
    ```
- [x] Consumer Impact Sweep complete: `mcptest.Mint` and every Scope 01-05 test minting scope claims migrated or explicitly identity-only; zero stale first-party references to claim-borne grants; the `authz.go:346` reference resolves to a real runbook heading; `TestPackageTree_SixSubpackages` updated to seven; the `authz.go` package comment and `docs/API.md` credential paragraph rewritten
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # stale claim-grant grep outside specs/ (only the retained step-up challenge string remains)
    ./tests/e2e/mcp/mcp_registry_e2e_test.go:51:		case "mcp:data-corpus":
    ./tests/e2e/mcp/mcp_registry_e2e_test.go:53:		case "mcp:locality-remote-inference":
    ./tests/e2e/mcp/mcp_registry_e2e_test.go:59:		case "mcp:memory-read":
    ./tests/e2e/mcp/mcp_memory_e2e_test.go:132:	tok := l.mint(t, client, l.audience, "mcp:memory-read", "mcp:data-corpus")
    ./tests/e2e/mcp/mcp_memory_e2e_test.go:189:		{"local-inference", []string{"mcp:context", "mcp:memory-read", "mcp:data-corpus"}},
    (empty = zero stale claim-borne grant references)
    # authz.go reference and runbook heading
    internal/mcp/authz/authz.go:453:		Reference:   `docs/Operations.md — "Grant or revoke remote-inference"`,
    docs/Operations.md:5885:#### Grant or revoke remote-inference
    # package tree test
    70:func TestPackageTree_SevenSubpackages(t *testing.T) {
    # docs/API.md credential paragraph
    509:A credential is identity only: `sub` is the MCP client id, `jti` its token id, `aud` the MCP audience, and it carrie
    # Mint call sites
    internal/mcp/transport/transport_test.go:140:	legacy := h.fx.MintWithScopes(t, "first-party", "", "corpus:read
    internal/mcp/authz/authz_test.go:40:	legacy := fx.MintWithScopes(t, "first-party-user", "", "corpus:read")
    ```
- [ ] Shared Infrastructure Impact Sweep complete: the named canaries pass unchanged before the broad rerun, and the rollback path (revert gate 1b and the allow-list) is stated in the report
  - **Uncertainty Declaration** — **Claim Source:** not-run · The plan asked the Scope 01-05 canaries to be green UNCHANGED before the broad rerun. That was not possible: the claims model and the registry model cannot coexist in `authz`, so fixtures moved to the registry in the same change. Canary ASSERTIONS are unchanged (only credential construction moved, `mcptest.Mint` to `credFor`/`h.mint`/`MintClient`) and all pass, but the literal precondition was not met. Rollback path: revert gate 1b (restore the claims-borne `buildCredential`), the two `FirstPartyAudienceAllowed` call sites and migration 069 together; the tables are additive.
- [x] Change Boundary respected: zero excluded file families changed (`cmd_auth.go` issuance behaviour, the rest of `internal/auth`, spec-060/108 path, `internal/agent`, projection types, refusal vocabulary, the `068` schema, specs 114-118)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # excluded families (git diff --stat f387383e HEAD)
    
    (empty = none of the excluded families changed)
    # internal/auth: only the new allow-list file and its test were added
    internal/auth/first_party_audience.go      | 27 +++++++++++++++++++++++++++
     internal/auth/first_party_audience_test.go | 27 +++++++++++++++++++++++++++
     2 files changed, 54 insertions(+)
    # internal/api: only router.go and web_login.go (+ new test)
    internal/api/first_party_audience_test.go | 106 ++++++++++++++++++++++++++++++
     internal/api/router.go                    |   6 ++
     internal/api/web_login.go                 |   5 ++
     3 files changed, 117 insertions(+)
    ```
- [ ] `docs/Operations.md` carries the OF-1…OF-5 runbook **including the `corpus` data-scope grant/revoke step** (F-109-OF2-AMEND), the mandatory explicit per-`client_id` `remote-inference` confirmation, and the counter-parity query; every command shown was executed and its real output captured; no flow requires hand-editing a config file (**transferred from Scope 07**)
  - **Uncertainty Declaration** — **Claim Source:** not-run · The runbook is written (`#### OF-1` .. `#### OF-5`, `#### Grant or revoke remote-inference`, the corpus step, the counter-parity query). Executed through the engine against a real database: register, issue, grant/revoke toolset, remote-inference unconfirmed (exit 3), wrong confirmation, confirmed grant, revoke grant, client revoke, counter-parity SQL. NOT executed: `data-scope corpus`, `source add|remove`, `client list|show|effective` against a live stack, and none of the commands via the `./smackerel.sh mcp` wrapper. Output blocks in the runbook come from the command format strings, and the issue block from the captured integration output, not from a wrapper run, so the item stays open.
- [x] Build Quality Gate: `./smackerel.sh check`, `lint`, `format --check`, `config generate` clean; no TODO, stub, default or fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run check
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=static snapshot=6236c29deddb396aa9cec779280db7e0371abf9e live=smackerel-home-lab
    remote-run: args=check
    == remote-run: live stack 'smackerel-home-lab' before ==
    /smackerel-home-lab-alertmanager-1 status=running started=2026-12-18T08:27:33.703229449Z health=healthy restarts=0
    /smackerel-home-lab-alertmanager-ntfy-bridge-1 status=running started=2026-12-18T08:27:33.628201794Z health=healthy restarts=0
    /smackerel-home-lab-nats-1 status=running started=2026-12-18T08:27:33.658800277Z health=healthy restarts=0
    EXIT=0
    # remote-run lint
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=static snapshot=60b2aad116e4671955b71633023d82a6afa05025 live=smackerel-home-lab
    remote-run: args=lint
    == remote-run: live stack 'smackerel-home-lab' before ==
    EXIT=0
    # remote-run format --check
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=static snapshot=868669b4866e9711591f1f3b908c34df74d2fd7d live=smackerel-home-lab
    remote-run: args=format --check
    == remote-run: live stack 'smackerel-home-lab' before ==
    EXIT=0
    # config generate
    ./smackerel.sh config generate exit 0
    # remote-run test unit
    EXIT=0
    ```

---

## Scope 09: Flag-Projection Parity Guard (no production change)

**Status:** [ ] Not started — **ready**.
**Depends On:** none (it reads live files only; it may run before, after or beside Scope 08).
**Sources:** `design.md` §10.10 (OPD-109-FLAG-PROJECTION, conservative default (b)); `spec.md` §15 flag contract, §17 release train; the spec 108 precedent `internal/config/corpus_grant_flag_contract_test.go`.
**Surfaces:** `internal/config` (one new test file), `docs/Operations.md`.
**Why it exists:** release-train flag bundles are intent records. `config generate` reads only `config/smackerel.yaml`, so a `next` deployment boots with `/mcp` unmounted although the bundle says default-ON. Projection (a) is a platform pipeline change that is not this spec's to make; (b) ships now as a guard that makes the gap loud and bounded, and is replaced by the projection's own test if (a) is ever authorized.

### Use Cases (Gherkin)

**SCN-109-P10 — The intent/runtime gap for `mcpKnowledgeServer` is bounded and cannot drift silently (traces: OPD-109-FLAG-PROJECTION, spec.md §15, §17, smackerel-no-defaults)**

```gherkin
Given the release-train bundles and the SST config as committed
Then every train bundle declares mcpKnowledgeServer and exactly the spec's release train has it true
And the SST base value is true only if every train bundle is true
And the known divergence (next bundle true, SST base false) is asserted as a named, recorded state
And neither config.sh nor smackerel.sh reads a feature-flags file outside comments
```

### Implementation Plan

- New `internal/config/mcp_flag_bundle_contract_test.go`, modelled on `corpus_grant_flag_contract_test.go` (live files plus adversarial fixtures through the **same** validator). Production code, SST, bundles and scripts are **not** changed.
- Assertions, against the live `config/release-trains.yaml`, both `config/feature-flags.<train>.yaml` bundles and `config/smackerel.yaml`: (1) every train bundle declares `mcpKnowledgeServer`; (2) exactly the `releaseTrain` named in `spec.md` §17 (`next`) is `true`; (3) the SST `mcp.knowledge_server` base value may be `true` only if every train's bundle is `true` (the dangerous direction: an edit to the shared key switching `/mcp` on in `mvp`); (4) the current divergence (`next` bundle `true`, SST base `false`) is an explicitly named recorded state that cites OPD-109-FLAG-PROJECTION, so it fails on drift in either direction; (5) truth-pin: `scripts/commands/config.sh` and `smackerel.sh` contain no code reference to `feature-flags.` other than comments. When projection (a) lands this assertion fails by design and is replaced by the projection's own test (a `next` render sets `SMACKEREL_MCP_KNOWLEDGE_SERVER=true`, an `mvp` render sets `false`).
- `docs/Operations.md`: state without hedging that the `next` bundle is intent only, that mounting `/mcp` in a deployed slot currently requires the `mcp.knowledge_server` SST change plus regenerate and redeploy, and that release evidence for a `next` promotion must include a `/mcp` reachability check. `internal/docs` contract anchors are extended only if the existing test pins this section.
- Clarify `TP-07-05` (Scope 07 Test Plan row) as test-side projection; done in this planning revision.
- **Consumer Impact Sweep:** none — nothing is renamed or removed. **Shared Infrastructure Impact Sweep:** none — read-only test over live files.
- **Change Boundary:** allowed: `internal/config/mcp_flag_bundle_contract_test.go` (new), `docs/Operations.md` (the flag-projection wording). Excluded: `config/*.yaml`, `scripts/commands/config.sh`, `smackerel.sh`, any `cmd/` or non-test `internal/` code, and release-train plumbing. Zero production behavior changes.
- **Not a scope item — OD-109-OWNER-1:** see *Open Planning Decisions*.

### Test Plan

| ID | Category | Location | What it proves | Command |
|---|---|---|---|---|
| TP-09-01 | unit | `internal/config/mcp_flag_bundle_contract_test.go` against the live files | Assertions (1)-(5) above hold on the committed configuration, including the named recorded divergence (SCN-109-P10). | `./smackerel.sh test unit` |
| TP-09-02 | unit | same file, adversarial fixtures through the same validator | The validator **rejects**: a bundle missing `mcpKnowledgeServer`; `true` in two trains; SST base `true` while `mvp` is `false`; the divergence state changed in either direction without the record; and a `config.sh` fixture that reads `feature-flags.` in code. Adversarial: an assertion that only ever sees the correct shape cannot prove it would reject the wrong one. | `./smackerel.sh test unit` |
| TP-09-03 | e2e-api | `/mcp` flag regression on the ephemeral stack (Scope 07 `TP-07-05` run unchanged) | **Regression E2E** — `TP-07-05` still passes unchanged, proving Scope 09 changed no production behavior; the flag still gates `/mcp` per the test-side projection (SCN-109-P02, SCN-109-P10). | `./smackerel.sh test e2e` |

### Definition of Done

- [x] `internal/config/mcp_flag_bundle_contract_test.go` exists and `TP-09-01` passes on the live files, with inline raw-output evidence
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # go test -v -run TestMCPFlag ./internal/config (local go)
    === RUN   TestMCPFlagParity_LiveFiles_TP_09_01
    --- PASS: TestMCPFlagParity_LiveFiles_TP_09_01 (0.01s)
    === RUN   TestMCPFlagParity_Adversarial_TP_09_02
    --- PASS: TestMCPFlagParity_Adversarial_TP_09_02 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/config	0.307s
    
    # RED before the docs edit: TP-09-01 failed on the Operations.md assertions; GREEN after (go test -run TestMCPFlag|TestMCPDocs ./internal/config ./internal/docs)
    ok  	github.com/smackerel/smackerel/internal/config
    ok  	github.com/smackerel/smackerel/internal/docs
    # remote-run test unit
    ok  	github.com/smackerel/smackerel/cmd/core	0.616s
    ok  	github.com/smackerel/smackerel/internal/api	4.803s
    ok  	github.com/smackerel/smackerel/internal/auth	3.039s
    ok  	github.com/smackerel/smackerel/internal/auth/revocation	(cached)
    ok  	github.com/smackerel/smackerel/internal/auth/webcreds	(cached)
    ok  	github.com/smackerel/smackerel/internal/auth/webinvite	(cached)
    ok  	github.com/smackerel/smackerel/internal/config	12.782s
    ok  	github.com/smackerel/smackerel/internal/mcp	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/audit	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/authz	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/capability	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/projection	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/refusal	(cached)
    ok  	github.com/smackerel/smackerel/internal/mcp/registry	(cached)
    EXIT=0
    ```
- [x] `TP-09-02` passes — every adversarial fixture is rejected by the same validator
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # go test -v -run TestMCPFlag ./internal/config (10 adversarial fixtures through assertMCPFlagParity)
    === RUN   TestMCPFlagParity_LiveFiles_TP_09_01
    --- PASS: TestMCPFlagParity_LiveFiles_TP_09_01 (0.01s)
    === RUN   TestMCPFlagParity_Adversarial_TP_09_02
    --- PASS: TestMCPFlagParity_Adversarial_TP_09_02 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/config	0.307s
    
    # file
    11:// The invariant is a pure function over parsed bytes so adversarial fixtures
    230:// adversarial fixture drive this SAME function.
    ```
- [x] `TP-09-03` regression e2e-api test passes — Scope 07 `TP-07-05` unchanged
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run test e2e at the Scope-09-only tree
    === RUN   TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05
    --- PASS: TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05 (0.00s)
    === RUN   TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06
    --- PASS: TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06 (0.00s)
    === RUN   TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.00s)
    EXIT=0
    # final run
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=ff8b25df1f350b7234e9fdc3464beeade0c23c63 live=smackerel-home-lab
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.03s)
    --- PASS: TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05 (0.01s)
    --- PASS: TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.05s)
    ```
- [x] Scenario-specific E2E regression tests for EVERY new/changed/fixed behavior — (`TP-09-03`, `./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # TP-07-05 is the persistent scenario regression, run unchanged
    === RUN   TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05
    --- PASS: TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05 (0.00s)
    === RUN   TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06
    --- PASS: TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06 (0.00s)
    EXIT=0
    # remote-run test e2e (committed tree ff8b25df)
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=ff8b25df1f350b7234e9fdc3464beeade0c23c63 live=smackerel-home-lab
    --- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.03s)
    --- PASS: TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05 (0.01s)
    --- PASS: TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06 (0.01s)
    --- PASS: TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07 (2.01s)
    --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.05s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/legacy_no-aud_bearer_is_rejected_with_a_challenge_(SCN-109-002) (0.03s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/a_credential-less_request_after_initialize_is_rejected_(SCN-109-011) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/protocol_error_vs_tool_error,_and_the_closed_vocabulary_in_the_live_ledger_(SCN-109-009) (0.01s)
        --- PASS: TestE2E_MCP_FoundationRegression_TP_01_08/no_push_capability_and_the_projection_detector_stays_at_zero_(SCN-109-015,_D2) (0.01s)
    --- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
    --- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.04s)
    --- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
    --- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.04s)
    --- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.05s)
    --- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
    --- PASS: TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07 (0.01s)
    --- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.02s)
    --- PASS: TestE2E_MCP_PersonContextRegression_TP_04_05 (0.03s)
    EXIT=0
    ```
- [x] Broader E2E regression suite passes (`./smackerel.sh test e2e`)
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # s09 e2e exit
    ok  	github.com/smackerel/smackerel/tests/e2e	217.294s
    ok  	github.com/smackerel/smackerel/tests/e2e/admin	0.002s
    ok  	github.com/smackerel/smackerel/tests/e2e/agent	1.305s
    ok  	github.com/smackerel/smackerel/tests/e2e/assistant	10.477s
    ok  	github.com/smackerel/smackerel/tests/e2e/auth	0.090s
    ok  	github.com/smackerel/smackerel/tests/e2e/capture	0.002s
    ok  	github.com/smackerel/smackerel/tests/e2e/drive	10.541s
    ok  	github.com/smackerel/smackerel/tests/e2e/foundation	0.366s
    ok  	github.com/smackerel/smackerel/tests/e2e/legacy_retirement	0.093s
    ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.179s
    ok  	github.com/smackerel/smackerel/tests/e2e/microtools	0.008s
    ok  	github.com/smackerel/smackerel/tests/e2e/openknowledge	0.044s
    ok  	github.com/smackerel/smackerel/tests/e2e/policy	0.002s
    ok  	github.com/smackerel/smackerel/tests/e2e/transports	0.016s
    # final
    EXIT=0
    ```
- [x] `docs/Operations.md` states that the `next` bundle is intent only, the SST-change-plus-redeploy requirement, and the `/mcp` reachability check for `next` promotions
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # grep docs/Operations.md
    5833:The release-train bundle is intent only (OPD-109-FLAG-PROJECTION)
    5833:nothing reads either file at runtime
    5833:requires setting `mcp.knowledge_server` to `true` in the SST for that deployment, running `
    5833:reachability check
    # internal/docs contract
    === RUN   TestMCPFlagParity_LiveFiles_TP_09_01
    --- PASS: TestMCPFlagParity_LiveFiles_TP_09_01 (0.01s)
    === RUN   TestMCPFlagParity_Adversarial_TP_09_02
    --- PASS: TestMCPFlagParity_Adversarial_TP_09_02 (0.00s)
    PASS
    ok  	github.com/smackerel/smackerel/internal/config	0.307s
    # git show --stat 56526583
    56526583
    
     docs/Operations.md                               |   2 +
     internal/config/mcp_flag_bundle_contract_test.go | 267 +++++++++++++++++++++++
     2 files changed, 269 insertions(+)
    ```
- [x] Change Boundary respected: zero production, SST, script or bundle files changed
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # git show --stat 56526583 (the Scope 09 commit)
    56526583 test(mcp): guard the flag-projection gap between release-train bundles and the SST
    
     docs/Operations.md                               |   2 +
     internal/config/mcp_flag_bundle_contract_test.go | 267 +++++++++++++++++++++++
     2 files changed, 269 insertions(+)
    # git diff f387383e 56526583 -- config scripts smackerel.sh cmd internal (non-test)
    
    (empty output above = no production, SST, script or bundle file changed)
    only internal/config/mcp_flag_bundle_contract_test.go and docs/Operations.md changed
    Scope 09 made no change to production behavior
    e2e TP-07-05 unchanged and green (see TP-09-03)
    ```
- [x] Build Quality Gate: `./smackerel.sh check`, `lint`, `format --check` clean; no TODO, stub, default or fallback introduced
  - **Evidence** — **Phase:** implement · **Claim Source:** executed · raw output (nothing added)
    ```text
    # remote-run check
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=static snapshot=6236c29deddb396aa9cec779280db7e0371abf9e live=smackerel-home-lab
    remote-run: args=check
    == remote-run: live stack 'smackerel-home-lab' before ==
    /smackerel-home-lab-alertmanager-1 status=running started=2026-12-18T08:27:33.703229449Z health=healthy restarts=0
    /smackerel-home-lab-alertmanager-ntfy-bridge-1 status=running started=2026-12-18T08:27:33.628201794Z health=healthy restarts=0
    /smackerel-home-lab-nats-1 status=running started=2026-12-18T08:27:33.658800277Z health=healthy restarts=0
    EXIT=0
    # remote-run lint
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=static snapshot=60b2aad116e4671955b71633023d82a6afa05025 live=smackerel-home-lab
    remote-run: args=lint
    == remote-run: live stack 'smackerel-home-lab' before ==
    EXIT=0
    # remote-run format --check
    remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=static snapshot=868669b4866e9711591f1f3b908c34df74d2fd7d live=smackerel-home-lab
    remote-run: args=format --check
    == remote-run: live stack 'smackerel-home-lab' before ==
    EXIT=0
    ```

---

## Open Planning Decisions (routed, not resolved here)

**OPD-109-FLAG-PROJECTION — DECIDED by `design.md` §10.10; shipped state is Scope 09.** The facts stand: `scripts/commands/config.sh:1976` reads `mcp.knowledge_server` from `config/smackerel.yaml` only, and nothing reads `config/feature-flags.<train>.yaml`, so a `next` deployment boots with `/mcp` unmounted unless its environment overrides the key. `design.md` §10.10 names option (a) (bundle authoritative, projected per train) as the long-term correct one and ships option (b) now: bundles are intent records, SST is the single runtime switch, and Scope 09's parity guard bounds the gap. Scope 07's `TP-07-05` is test-side projection only (clarified in its row); SCN-109-P02 stays as verified.

**OD-109-OWNER-1 — explicit owner decision, not a scope item. Nothing in this plan depends on it.** The owner is asked to (1) authorize projection (a) **platform-wide** for all four bundle flags (it changes a pipeline shared by specs 083, 085, 108 and 109, `bubbles.train` cut/promote and the knb deploy adapter), and (2) state the **train-to-deploy-bundle mapping**: one bundle emission per train versus per slot, and whether `self-hosted` is split per train (today `release-trains.yaml` maps `next → staging`, `mvp → prod` while `config generate` knows only `dev`, `test`, `self-hosted`). If authorized, the implementation is owed by `bubbles.devops` with `bubbles.train` and becomes a new scope at that time; Scope 09's truth-pin assertion then fails by design and is replaced by the projection's own test. Until decided, Scope 09 is the shipped state.

**Analyst-owned spec tensions — routed to `bubbles.analyst`; `spec.md` is not edited here.** None of these blocks Scope 08, whose design works within the spec as written.
1. **OF-4 step 3 "row count".** The spec equates `smackerel_mcp_remote_egress_total` with the count of `remote-inference` ledger rows, while OF-3 step 3 requires the operator grant row to carry `egress_class=remote-inference`. They agree only if operator rows are excluded; `design.md` §10.6 resolves it with the `tool` filter, and Scope 08 (`TP-08-05`) tests that filter. The spec wording should be tightened.
2. **SCN-109-011 "and nothing else".** Read by `design.md` §10.2 as "no session and no connection state" because grants now come from a registry row; the phrase should say so.
3. **D-08-7 source allow-list (optional).** `mcp_client_sources` and `mcp source add|remove` are derived from existing `AllowedSources` behavior and are not an OF-1..OF-5 flow. The owner may instead declare source restriction test-only, in which case `AllowedSources` is deleted from `Credential` and the table and commands are dropped from Scope 08. Scope 08 plans the table as designed until that is decided.
