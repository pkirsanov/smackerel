# Report: 109 MCP Knowledge Server

**Mode:** `product-to-planning` · **Ceiling:** `specs_hardened` · **Planning only — no source edited.**
**Status:** `specs_hardened` · **Release train:** `next` · **Flag:** `mcpKnowledgeServer`

---

## Summary

This packet took spec 109 from a commissioning brief to a hardened, executable plan. No MCP server
exists in the repository (`spec.md` §1), so **no implementation was attempted, no test was run, and
no execution evidence is claimed**. Every statement below is planning-phase evidence: an artifact
that exists, a decision that was recorded, or a finding that was routed.

The delivered plan is **seven scopes** in dependency order, carrying **43 Test Plan rows** — each
with a matching DoD item — plus **14 standing regression DoD items** (two per scope), for **57 test
DoD items** in total. Sixteen of the eighteen tracked scenarios are planned; two
(`SCN-109-013`, `SCN-109-014`) are specified but not delivered, because they belong to the `memory-write` toolset, which
decision D5 sets off (later). One scope (**Scope 06 — `hospitality-read`**) is recorded **Blocked** on
BUG-019-003 rather than planned as deliverable.

---

## Agents That Ran, And What Each Produced

| Order | Agent | Produced | Key output |
|---|---|---|---|
| 1 | `bubbles.analyst` | `spec.md` (1133 lines) | Problem statement, the §2 Outcome Contract, decisions of record D1–D5, actors, JTBD J1–J4, use cases UC-109-001…008, fifteen §7 Gherkin scenarios (SCN-109-001…015), the §8 capability/toolset model, the §9 Projection Contract, §10 authorization, §11 audit/observability, §12 failure semantics, §13 non-goals, blocking findings F-109-001…006, §15 documentation/config requirements, §16 principle alignment, §17 release train, §18 operator review gate. |
| 2 | `bubbles.ux` | `spec.md` §9A (Non-UI UX Contract) | The seven-token closed status vocabulary (§9A.1) and the banned-word list; the fixed four-field refusal envelope (§9A.2) and the R-109-UX2…UX7 shape rules; operator flows OF-1…OF-5 (§9A.3); the agent-facing discovery Cases A/B/C (§9A.4); the honest-degradation surface R-109-UX15…UX18 (§9A.5); the failure-honesty mapping R-109-UX19…UX23 (§9A.6); and five routed findings UX-F-001…UX-F-005 (§9A.7). Ships **no screens** — the surface is workflow behavior, status language, refusal shape, and exception handling. |
| 3 | `bubbles.design` | `design.md` (635 lines) | Architecture placement (`/mcp` on the existing `smackerel-core` listener, sibling integration capability); the six-package `internal/mcp/` layout with an explicit non-inheritance rule against `internal/agent` and `internal/assistant/openknowledge`; the `Descriptor` schema and why four orthogonal hints cannot come from a three-value `SideEffectClass`; **the §4 resolution of UX-F-001** (MCP owns its corpus grant as a third `Grant` kind) with four independent reasons and the recorded rejected alternative; the fixed five-gate order and why egress is gate 4; the spec-095 `Executor` seam and its three-part F-109-002 mitigation; the structural projection enforcement (a type that cannot express raw content); the designed-but-undelivered write plane over `confirm.Machine`; and the twelve-test adversarial design T1…T12 plus the Complexity Tracking table. |
| 4 | `bubbles.plan` | `scopes.md`, `report.md`, `uservalidation.md`, `state.json`, `scenario-manifest.json` | Seven dependency-ordered scopes with Execution Outline, phase order, new types and signatures, validation checkpoints, per-scope Gherkin traced to §7 SCN IDs, implementation plans, Test Plan tables, and tiered DoD. Scope 06 recorded Blocked with an explicit `blockedReason`. Findings recorded as open with named owners and each planned into a named scope with a blocking DoD item — none silently resolved, none left without a named owner. |

---

## Planning Artifacts Produced (this agent)

| Artifact | Purpose | State |
|---|---|---|
| `scopes.md` | Seven-scope sequential plan; Execution Outline; per-scope Gherkin, implementation plan, Test Plan, and tiered DoD | Written |
| `report.md` | This file — planning-phase evidence only | Written |
| `uservalidation.md` | Operator acceptance checklist, checked-by-default baseline | Written |
| `state.json` | v3 execution/certification state at the `specs_hardened` ceiling | Written |
| `scenario-manifest.json` | Stable `SCN-*` contract entries with planned scope and expected live tests | Written |

**Not written by `bubbles.plan`, deliberately.** `spec.md` and `design.md` were **read
only** by the planning agent, because they are owned by `bubbles.analyst` / `bubbles.ux`
and `bubbles.design` respectively. Under mode `product-to-planning` the G073 source-edit
lockout is also active and the ceiling is `specs_hardened`; no file under `internal/`,
`cmd/`, `config/`, or `docs/` was created or modified, and no other spec folder was
touched.

**Precision on G073, added 2026-07-29.** G073 forbids changes *outside*
`spec.md, design.md, scopes.md, report.md, uservalidation.md, state.json, docs/**,
.github/**`. It therefore constrains **source code**, not `spec.md`. `spec.md` was left
unedited by `bubbles.plan` for **ownership** reasons, not because G073 forbade it. Later
`spec.md` edits in this packet — the §18 ratification record, the Principle 11
reconciliation, and the 2026-07-29 analyst corrections below — were made by the owning
agent and are all inside G073's permitted set.

---

## Plan Shape

### Scope Sequence And Rationale

| # | Scope | Depends On | Why here |
|---|---|---|---|
| 01 | MCP Foundation | — | Nothing can be authorized, projected, refused, or audited until the six `internal/mcp/` packages, the audience-bound credential (F-109-004), and the `/mcp` mount exist. |
| 02 | `context` toolset + discovery | 01 | The first real, service-backed tools. Proves determinism and the no-existence-oracle rule **before** any corpus tool exists, so a discovery regression is attributable. |
| 03 | `memory-read` + projection enforcement | 01, 02 | The `routing.Executor` seam, the `corpus` data scope resolving UX-F-001, the SQL source-level filter boundary, egress gated before the read, honest degradation. Heaviest adversarial test load. |
| 04 | `person-context` | 01, 02 | An opt-in toolset with **empty** `RequiredData`, isolating the §4 corpus term from the toolset term. |
| 05 | `graph-read` + step-up challenge | 01, 02, 04 | Depends on 04 so **two** opt-in toolsets coexist; with only one, "names exactly one scope" is trivially satisfied and cannot detect a catalog leak. |
| 06 | `hospitality-read` (**Blocked**) | 01, 02 | Registered as honestly unavailable. Serving it is blocked on BUG-019-003. |
| 07 | Docs, release packet, config, flags | 03, 04, 05 | Every `spec.md` §15 row, the §17 train targeting, both flag bundles, the release packet and its `features.md`, the capability-ledger surface, and the `docs/Product-Principles.md` alignment note. Not gated on 06, because 06's documentation obligation is the honest *unavailability* statement, which is writable today. |

### Test Plan ↔ DoD Parity

| Scope | Test Plan rows | Test DoD items | Categories |
|---|---|---|---|
| 01 | 7 | 7 | 5 unit, 1 integration, 1 e2e-api |
| 02 | 5 | 5 | 3 unit, 2 integration |
| 03 | 8 | 8 | 2 unit, 4 integration, 2 e2e-api |
| 04 | 4 | 4 | 2 unit, 1 integration, 1 e2e-api |
| 05 | 4 | 4 | 2 unit, 1 integration, 1 e2e-api |
| 06 | 3 | 3 | 2 unit, 1 integration |
| 07 | 5 | 5 | 3 unit, 1 integration, 1 e2e-api |
| **Total** | **36** | **36** | **19 unit, 11 integration, 6 e2e-api** |

Parity holds in every scope. Every live-category test (`integration`, `e2e-api`) is planned against
the ephemeral test stack with disposable storage and `env=test*` telemetry only — no writes to prod
monitoring, prod backup paths, or knb manifests (G115).

---

## Test Evidence

**None. No test was executed and none is claimed.**

This is a planning-only packet at ceiling `specs_hardened`. No MCP server exists (`spec.md` §1), so
there is nothing to execute against. Every Test Plan row in `scopes.md` is a **planned** test with a
named location, a named adversarial property, and a canonical command; none has been run.

Recording fabricated output here — a synthetic `PASS` line, an invented exit code, or a narrative
"all tests pass" — would be an anti-fabrication violation. The correct evidence at this ceiling is
the artifact set, not test output.

Execution evidence is produced later by `bubbles.implement` and certified by `bubbles.validate`,
using:

```
./smackerel.sh test unit
./smackerel.sh test integration
./smackerel.sh test e2e
./smackerel.sh check
./smackerel.sh lint
./smackerel.sh format --check
./smackerel.sh config generate
```

---

## Findings Carried Forward

### Resolved 2026-07-29 by `bubbles.analyst` (were open at planning close)

The five rows below were recorded **OPEN** when this planning packet closed. They were
resolved in a subsequent `bubbles.analyst` run by their recorded owner. **The rows are
retained rather than deleted** — the audit trail of what was open, and why, is the point.
Every resolution is an editorial correction to analyst-owned `spec.md` sections. **No
ratified decision (D1–D5, or any of the seven §18 items) was reopened, weakened, or
renegotiated, no implementation is claimed, and no test was executed.**

> **Correction of record — a false gate constraint this report previously carried.** The
> UX-F-002 row below used to justify its OPEN status with *"amending `spec.md` §15 is not
> permitted under G073 in this mode."* **That was factually wrong.** G073
> (`planning_only_source_edit_lockout_gate`) forbids changes *outside*
> `spec.md, design.md, scopes.md, report.md, uservalidation.md, state.json, docs/**,
> .github/**` — `spec.md` is explicitly on the **permitted** list. The real reason these
> findings stayed open was **artifact ownership**: `bubbles.plan` and `bubbles.ux`
> correctly declined to rewrite analyst-owned `spec.md` sections and routed them to the
> owning agent instead. **That routing was right; the gate citation was not.** The
> justification is corrected here so this packet no longer carries a fabricated gate
> constraint that a future reader could cite as precedent.

| Finding | Status | What changed, and where |
|---|---|---|
| **UX-F-002** — `docs/smackerel.md` §17.1 (confidence signals) was absent from the §15 documentation table, yet §9A.5 ties R-109-UX15–UX18 to it | **RESOLVED** 2026-07-29 | `spec.md` §15 gained a `docs/smackerel.md` §17.1 (Trust Architecture) row recording the specific tie: §17.1's **Confidence signals** trust mechanism is expressed on the MCP path as the spec-095 `StrategySelection` honest-degradation fields `retrieval_reason`, `retrieval_contract_known`, and `retrieval_fell_back` carried on every Projection (§9), with `degraded-fallback` rendered as a successful-but-degraded answer and never as confidence. §9A.5's "Principle tie" was updated from "see UX-F-002 for that reference's status" to the now-funded row. §9A.7's entry records the disposition. Scope 07 had already planned the §17.1 update and TP-07-03 already asserts a §17.1 anchor, so **no planned work changed** — §15 was brought into agreement with the plan. |
| **UX-F-004** — §2's Success Signal omitted `retrieval_reason` and `retrieval_contract_known`, both of which §9 returns and R-109-UX15/UX18 depend on | **RESOLVED** 2026-07-29 | `spec.md` §2's Success Signal now enumerates the complete six-field §9 provenance set — `source_kind`, `retrieval_strategy`, `retrieval_reason`, `retrieval_fell_back`, `retrieval_contract_known`, `trace_token` — and states the R-109-UX15/UX18 non-omittability rule, with an inline correction note. **§9 was not narrowed to match §2**: §9 is the authoritative field table, §2 was the incomplete restatement, and the restatement is what moved. `scopes.md` TP-03-01 already tested all six, so **no planned work changed**. |
| **UX-F-005** — D1's prose asserted `remote-inference` was already implemented while §1 says no MCP server exists; read literally these conflict | **RESOLVED** 2026-07-29 | `spec.md` D1 now reads "fully **specified** but **default-OFF**", with an inline correction note. The **posture** ratified by §18 item 1 is untouched — `local-inference` remains the default and only enabled egress class, remote remains an explicit per-client individually audited grant, and the BINDING CONSTRAINT on claim shape still binds every surface. Only the inaccurate implementation claim was removed. §18 item 1's "Not resolved by this item" paragraph and §9A.7's entry record the correction without rewriting what the gate did. The stale phrasing is now absent from `spec.md` entirely. |
| **F-109-OF2-AMEND** — OF-2 lacked a `corpus` data-scope grant/revoke step, and OF-2 step 4's effective-list invariant held only conditionally | **RESOLVED** 2026-07-29 | `spec.md` §9A.3's OF-2 was amended and retitled "Grant / revoke a toolset **and a data scope**": new **step 3** grants the `corpus` data scope and states the client experiences §9A.4 Case A verbatim until it exists (a distinct client-visible corpus token would be an existence oracle — R-109-UX12); new **step 4** requires the operator surface to show the *effective* result, not the grant just made; **step 5** covers data-scope revocation; **step 6** states the four-term intersection explicitly and requires the operator surface to call the **same authorizer the request path calls** rather than reimplement the set logic. **Verified before relying on it:** `scopes.md` Scope 03 already requires `data-scope` as a third `GrantKind` with the authorizer evaluating the full four-term intersection (plus TP-03-02), and Scope 07's `docs/Operations.md` plan and DoD already name the `corpus` data-scope grant/revoke step against F-109-OF2-AMEND. So this brought §9A.3 into line with the existing plan; **no planned work changed**. |
| **§15 lacked a `docs/Product-Principles.md` row** (found in re-review 2026-07-29) | **RESOLVED** 2026-07-29 | `scopes.md` TP-07-03 asserts *"every `spec.md` §15 target file exists"* and then names the `docs/Product-Principles.md` alignment note plus the delivered Principle 11 assertions — but §15 declared no such row, so the test asserted against a target the spec never declared. `spec.md` §15 now carries the row with both obligations: **(a)** the §16 Product Principle Alignment note citing **P8 — Trust Through Transparency** and **P11 — Local-First Data Ownership**, with the principle-gap note in its *delivered* form; **(b)** verification that the shipped `## Principle 11 — Local-First Data Ownership` is present **together with** its matching `### Principle 11` enforcement block in the BLOCKING companion `.github/instructions/product-principles.instructions.md` — a principle present in one but not the other is the gap, not the fix. The row is explicitly a **verification** obligation: P11 and its enforcement block were authored and signed off by the **owner** on 2026-07-29 outside this packet (§18 item 7), and nothing in §15 authorises an agent to amend an owner-ratified document. |

**Residual, honestly recorded — two foreign-artifact instances of the same false G073
citation are NOT corrected here.** The identical mistaken justification also appears in
`scopes.md` (line ~107, *"`spec.md` §15 is not edited by this packet (G073)"*, and line
~772, *"this packet may not edit `spec.md` (G073)"*) and in `design.md` (§4 closing,
*"spec.md is not edited by this design (mode `product-to-planning`, G073 source-edit
lockout)"*). Those artifacts are owned by `bubbles.plan` and `bubbles.design`
respectively, not by `bubbles.analyst`, and `scopes.md` additionally carries lint-enforced
Test Plan ↔ DoD parity. Rewriting them from here would be exactly the ownership violation
that produced the original routing. **Routed to their owners**, with the correction
already stated above: substitute the ownership rationale for the G073 citation. Note that
`scopes.md` line ~139 already states it correctly for F-109-OF2-AMEND — *"amending
`spec.md` §9A.3 is owned by `bubbles.analyst` under a mode that permits spec edits"* — so
the correct framing already exists in that file and can simply be applied to the other two
sites.

**One further residual — `state.json`.** The same false citation is embedded in
`certification.outstandingFindings[UX-F-002].summary`. `certification.*` is validate-owned
and is explicitly out of bounds for this agent; the resolution of all five findings is
recorded additively in `executionHistory` instead. **Routed to `bubbles.validate`** to
reconcile `certification.outstandingFindings` and strike the G073 citation.

### Resolved during the original planning packet

| Finding | Resolution |
|---|---|
| **UX-F-001** — `memory-read`'s "corpus grant" is undefined in the capability model | **RESOLVED by `design.md` §4.** MCP owns its own corpus-read grant, carried in its own credential, as a third `Grant` **kind** (`data-scope`) — not a second grant system and not spec 108's `corpus:read`. Four independent reasons are recorded (D3 survivability, per-client vs per-principal expressiveness, spec 108's OBSERVE stage importing a rollout hole into a security boundary, and revocation blast radius). A corpus denial emits `unauthorized-toolset` to the client — Case A, byte-identical to nonexistent — because a distinct corpus token would itself be an existence oracle. Operator granularity lives in the ledger's `denial_reason` column only. Planned in **Scope 03**. |
| **UX-F-003** — Principle numbering: Trust Through Transparency is **Principle 8**; there was **no** pre-existing **Principle 11** | **RESOLVED 2026-07-29.** Both halves are closed. The *numbering* half was always a statement of fact and stands. The *principle-gap* half was settled by ratified `spec.md` §18 item 7 and **delivered by the owner**, not by this packet: under the sign-off that item required, `docs/Product-Principles.md` gained `## Principle 11 — Local-First Data Ownership` (`**Status**: Ratified 2026-07-29`) plus a matching enforcement block in its BLOCKING companion `.github/instructions/product-principles.instructions.md`. This packet then reconciled its own artifacts to the shipped title: `spec.md` §16 cites **Principle 11 — Local-First Data Ownership** as the product-track carrier with **Constitution C1** retained as the engineering-track cross-reference, and §16's alignment table carries a P11 row. Scope 07 now carries the shipped surfaces as **verification** DoD items rather than as edits to make. No implementation is claimed and no test was executed. |

### Open — routed, not silently resolved

**All four rows in the table below were CLOSED on 2026-07-29** by `bubbles.analyst`, the
recorded owner. They are retained verbatim as the historical record of what was open at
planning close and how it was routed; each row's disposition is in the *"Resolved
2026-07-29"* table above. The `bubbles.analyst` routing shown in the right-hand column is
what actually happened — the owner picked them up and closed them.

| Finding | Status | Where planned | Routed to |
|---|---|---|---|
| **UX-F-002** — `docs/smackerel.md` §17.1 (confidence signals) is absent from the §15 documentation table, yet §9A.5 ties R-109-UX15–UX18 to it | ~~OPEN~~ → **CLOSED 2026-07-29** | Scope 07 plans the §17.1 update as a recorded planning decision | `bubbles.analyst` (RQ-109-02) — held for the **owning agent** because `spec.md` §15 is analyst-owned and `bubbles.plan` does not rewrite it. *(This cell previously cited G073; that citation was wrong and is corrected above.)* |
| **UX-F-004** — §2's Success Signal omits `retrieval_reason` and `retrieval_contract_known`, both of which §9 returns and R-109-UX15/UX18 depend on | ~~OPEN~~ → **CLOSED 2026-07-29** | Scope 03 plans and tests **all six** provenance fields (TP-03-01) | `bubbles.analyst` — re-routed: the §18 gate closed 2026-07-29 on the seven product decisions and did **not** decide this editorial correction (RQ-109-03) |
| **UX-F-005** — D1's prose asserted `remote-inference` was already implemented while §1 says no MCP server exists; read literally these conflict. Intended meaning: "fully **specified**" | ~~OPEN~~ → **CLOSED 2026-07-29** | Scope 03 plans it as fully specified and default-OFF per client | `bubbles.analyst` — re-routed: ratified §18 item 1 accepted D1's *posture* but did **not** correct D1's *prose* (RQ-109-04) |
| **F-109-OF2-AMEND** — new, surfaced by `design.md` §4. OF-2 needs a `corpus` data-scope grant/revoke step, and OF-2 step 4's effective-list invariant holds only if the operator-side computation runs the same four-term intersection | ~~OPEN~~ → **CLOSED 2026-07-29** | Scopes 03 and 07 are already planned to the amended behavior; Scope 07's `docs/Operations.md` DoD item names the data-scope step explicitly | `bubbles.analyst` (RQ-109-01) |

### Spec findings inherited

| Finding | Status | Where planned |
|---|---|---|
| **F-109-001** — `hospitality-read` blocked on BUG-019-003 (`artifacts.source_ref` never persisted) | **OPEN, blocking J4** | Scope 06 (**Blocked**) — planned as honestly unavailable; serving it waits on the fix |
| **F-109-002** — spec 109 is spec 095's first live consumer of `internal/retrieval/routing` | **OPEN, risk** | Scope 03 — owns its own `cmd/core` wiring (PKT-095-A/B/C are explicitly not prerequisites) and funds live `e2e-api` coverage (TP-03-07), discharging F-095-E2E-LIVE **for the MCP path only** |
| **F-109-003** — sensitivity ceilings unimplementable (no sensitivity column; four incompatible satellite vocabularies) | **Accepted constraint** | Not planned; D1 controls on client inference locality instead and no scope claims sensitivity filtering |
| **F-109-004** — missing `aud` claim is a conformance blocker | **OPEN, blocking, in scope** | Scope 01 — wires the unwired `Audience` type into `IssueToken` and verifies with **positive equality** (TP-01-01, TP-01-02) |
| **F-109-005** — the general agent registry is not an MCP source of truth (19 non-capabilities) | **OPEN, design constraint** | Scope 02 — explicit manifest; TP-02-03 proves all 19 never appear |
| **F-109-006** — source-level egress needs SQL, not a post-filter | **OPEN, design constraint** | Scope 03 — the domain service applies the predicate in `WHERE`, before ranking and before `LIMIT` |

---

## Specified, Not Delivered (Decision D5)

`SCN-109-013` and `SCN-109-014` (write-plane propose / confirm / expire) belong to the
`memory-write` toolset, which decision **D5** sets **off (later)**. `design.md` §8 settles the
`confirm.Machine` mapping now — `transport="mcp"` as a single-flight keying discriminator, never an
assistant `TransportAdapter` registration — so delivering it later does not become a redesign. **No scope in
this packet delivers it**; planning it would ship an off-by-decision toolset. Recorded in
`scenario-manifest.json` with `plannedIn: null` and status `specified-not-delivered`.

---

## Completion Statement

**Planning complete at the `product-to-planning` ceiling `specs_hardened`.**

Delivered: `scopes.md` (7 scopes, dependency-ordered, 43 Test Plan rows each with a matching DoD
item, plus 14 standing regression DoD items — 57 test DoD items in total),
`report.md`, `uservalidation.md`, `state.json` (v3), and `scenario-manifest.json` (18 scenario
contract entries — 16 planned, 2 specified-not-delivered).

Not claimed: any implementation, any test result, any execution evidence, and any status above
`specs_hardened`. No source file was created or modified under the G073 lockout; no other spec
folder was touched. `design.md` was read only. `spec.md` was read only **by `bubbles.plan`**;
it was subsequently edited by its owning agent under explicit operator instruction — to record
the §18 ratification, to reconcile to the shipped Principle 11, and on 2026-07-29 to make the
five editorial corrections recorded above — each recorded in `state.json` `executionHistory`.

Findings UX-F-002, UX-F-004, UX-F-005, and F-109-OF2-AMEND were recorded as **open** with
named owners at planning close; **all four — plus a fifth found in re-review (§15 lacked a
`docs/Product-Principles.md` row) — were RESOLVED on 2026-07-29** by their recorded owner
`bubbles.analyst`. See *"Resolved 2026-07-29"* above for each disposition; the original
OPEN rows are retained rather than deleted. UX-F-001 was resolved by `design.md` §4 and
UX-F-003 is resolved. None was ever silently resolved, and none was left unowned: each was
also resolved inline in the plan by a named scope and a blocking DoD item (see
`state.json` `reworkQueueNote`, which is why `reworkQueue` is empty rather than queued).
The six inherited spec findings **F-109-001…006 remain as recorded** — they are delivery
constraints, not editorial defects, and nothing in the 2026-07-29 pass touched them. Scope
06 is still recorded **Blocked** on BUG-019-003 rather than planned as deliverable.

**Operator review gate \u2014 CLOSED 2026-07-29.** All seven `spec.md` §18 decisions were **ratified by
operator delegation** under the instruction *"pick the best option for long term, no shortcuts."*
§18 is now a decision record, not a gate. Two consequences are recorded honestly:

- **D4 was amended.** Item 3 was accepted only *with a carve-out*: MCP prompts, MCP Apps, and
  subscriptions/`notifications/tools/list_changed` are permanently deleted, but OAuth 2.1 + DCR +
  RFC 9728 are **excluded from this spec, with a named re-open trigger** ("re-opens if and only if a client
  outside the operator's control must connect to `/mcp`"), because calling them permanently deleted
  would have been overclaiming. `spec.md` D4 and §13 were updated to match.
- **The gate did not decide everything it was carrying.** UX-F-002, UX-F-004, and UX-F-005 had been
  bundled into "the operator's §18 pass" for convenience. They are wording corrections to `spec.md`,
  not product decisions, so the ratification did **not** settle them. They were re-routed to
  `bubbles.analyst` rather than being quietly marked resolved. **That owner closed all three on
  2026-07-29** (together with F-109-OF2-AMEND and the §15 `docs/Product-Principles.md` gap). This
  does not revise the gate record: the gate genuinely did not decide them, and §18's ratification
  boundary still says so.

**Next owner.**

1. **A delivery-capable run** (this packet is `planningOnly` under `product-to-planning`), starting
   at **Scope 01**. Scope 07's `docs/Product-Principles.md` obligations are now **verification**
   items — the principle and its BLOCKING companion enforcement block shipped by owner sign-off on
   2026-07-29 — so no agent amends that owner-ratified document.
2. **`bubbles.validate`**, to reconcile `state.json` `certification.outstandingFindings`: mark
   UX-F-002, UX-F-004, UX-F-005, and F-109-OF2-AMEND resolved, and strike the false
   *"not permitted under G073"* justification embedded in UX-F-002's summary.
   `certification.*` is validate-owned and was correctly not written by this analyst run.
3. **`bubbles.plan` and `bubbles.design`**, to correct the same false G073 citation where it
   survives in their own artifacts (`scopes.md` ~L107 and ~L772; `design.md` §4 closing) —
   substituting the ownership rationale, which `scopes.md` ~L139 already states correctly.

~~2. `bubbles.analyst`, for the three editorial `spec.md` corrections the §18 gate did not decide
(UX-F-002, UX-F-004, UX-F-005) plus F-109-OF2-AMEND.~~ **Done 2026-07-29.**


---

## RED -> GREEN Ordering Evidence (G060, bubbles.test, 2027-01-02)

**Claim Source:** executed for every raw block in this section; the index rows say which blocks are quoted from an earlier run and where. Nothing here is invented: a scope without a genuine earlier RED has a fresh mutation run (failing proof first, then a byte-for-byte restore, then the re-run) recorded below, run at HEAD `012419a4` on the Air with `GOPROXY=off go test` (unit tests only, no stack).

### RED stage / GREEN stage index

| Scope | Test | RED stage (failing proof) | GREEN stage (passing proof) |
|---|---|---|---|
| 01 | TP-01-02 `TestVerify_LegacyNoAudBearerRejected_TP_01_02` | Mutation S01 below: gate 1 audience check replaced by `parsed.Audience == "legacy"`; test FAILS | Same block, after byte-identical restore: test PASSES |
| 02 | TP-02-07 `TestContextTools_WireNamesMatchInventory_TP_02_07` | Mutation S02 below: a tool name changed to a dotted name outside the D5 inventory; test FAILS | Same block, after restore: test PASSES |
| 03 | TP-03-02 `TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02` | Mutation S03 below: the corpus data-scope check in Gate2 disabled; test FAILS | Same block, after restore: test PASSES |
| 04 | TP-04-02 `TestPersonContext_OptInOmittedAndCaseA_TP_04_02` | Mutation S04 below: Gate2 stops requiring the person-context grant; test FAILS | Same block, after restore: test PASSES |
| 05 | TP-05-02 `TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02` | Quoted from the earlier implement run, section "DoD 2, 4 — TP-05-02 unit, with RED proof by mutation": `--- FAIL` with the mutation `StepUpChallenge` firing on every denial; mutation reverted | Same section, `--- PASS` block from `./smackerel.sh test unit` |
| 07 | TP-07-01 `TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01` | Quoted from section "Scope 07 unit tests, verbose, with RED mutation proof": `config/feature-flags.next.yaml` flipped true to false, `--- FAIL`, restored byte-for-byte | Same section, the `ok` lines of the repo lane after restore |
| 08 | TP-08-08 `TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08`, `TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08` | Quoted from section "Scope 08 DoD: `auth.FirstPartyAudienceAllowed` is applied" (`# RED (router.go/web_login.go change stashed)`), and the same raw output preserved as the D3-REVERSE capture `red-d3-reverse.txt`, reproduced below | Same section, `ok github.com/smackerel/smackerel/internal/api` after the change is restored |
| 09 | TP-09-01 | The report states "TP-09-01 failed on the Operations.md assertions" before the docs edit (section "Scope 09 DoD: `TP-09-02` passes" neighbourhood, a comment line) but the raw failing output was NOT kept. It is therefore cited as an unevidenced statement, not counted as RED proof | `ok github.com/smackerel/smackerel/internal/config` and `internal/docs` after the docs edit, in the same section |

### D3-REVERSE failing capture (`red-d3-reverse.txt`, RED stage for TP-08-08, quoted verbatim)

```text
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
--- FAIL: TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08 (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/api	0.470s
FAIL
```

### Fresh mutation runs for Scopes 01-04 (RED stage, restore, GREEN stage)

Harness: `/private/tmp/claude-501/s/199904697215/scratchpad/mut.sh` (copy of the file to the scratchpad, `perl` substitution, RED test run, copy back, sha256 compare, `git diff --stat`, GREEN test run). Each block prints the sha256 before and after and the `git diff --stat` after restore; the working tree was clean (`git status --short` empty) after all four.

```text
##### S01  file=internal/mcp/authz/authz.go  test=TestVerify_LegacyNoAudBearerRejected_TP_01_02
sha256 before: d013a39bdea5711ce6b73026c7b80af5fdfe5f64381a217046d0011dce8b61f2
 internal/mcp/authz/authz.go | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
-	if parsed.Audience != v.audience {
+	if parsed.Audience == "legacy" {
--- RED run (mutated): go test -count=1 -run 'TestVerify_LegacyNoAudBearerRejected_TP_01_02' ./internal/mcp/authz
    authz_test.go:58: legacy bearer: err=mcp authz: credential does not name an active client, want ErrWrongAudience (positive equality must reject a no-aud token)
--- FAIL: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/authz	0.380s
FAIL
sha256 after restore: d013a39bdea5711ce6b73026c7b80af5fdfe5f64381a217046d0011dce8b61f2  (byte-identical)
git diff --stat -- internal/mcp/authz/authz.go after restore: []
--- GREEN run (restored): go test -count=1 -run 'TestVerify_LegacyNoAudBearerRejected_TP_01_02' ./internal/mcp/authz
--- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.349s
##### S02  file=internal/mcp/capability/context.go  test=TestContextTools_WireNamesMatchInventory_TP_02_07
sha256 before: 733887b86d684534ecee8eead4e1a042bd2ad2a7b2a5b20560efae524e81940a
 internal/mcp/capability/context.go | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
-	ToolDailyBrief    ToolID = "smackerel_daily_brief"
+	ToolDailyBrief    ToolID = "smackerel.daily.brief"
--- RED run (mutated): go test -count=1 -run 'TestContextTools_WireNamesMatchInventory_TP_02_07' ./internal/mcp/capability
    context_test.go:309: capability: tool name "smackerel.daily.brief" is absent from the D5 Tool Inventory; a name is introduced by amending the spec, not by writing a handler
--- FAIL: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/capability	0.385s
FAIL
sha256 after restore: 733887b86d684534ecee8eead4e1a042bd2ad2a7b2a5b20560efae524e81940a  (byte-identical)
git diff --stat -- internal/mcp/capability/context.go after restore: []
--- GREEN run (restored): go test -count=1 -run 'TestContextTools_WireNamesMatchInventory_TP_02_07' ./internal/mcp/capability
--- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.320s
##### S03  file=internal/mcp/authz/authz.go  test=TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02
sha256 before: d013a39bdea5711ce6b73026c7b80af5fdfe5f64381a217046d0011dce8b61f2
 internal/mcp/authz/authz.go | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
-		if !c.HasData(need) {
+		if false && !c.HasData(need) {
--- RED run (mutated): go test -count=1 -run 'TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02' ./internal/mcp/authz
    memory_authz_test.go:57: memory tools listed for a client WITHOUT the corpus data scope: [{smackerel_get_artifact One artifact's processed Projection by id (never its raw content). An id the credential may not read is indistinguishable from an id that does not exist. memory-read map[additionalPr [... line truncated for the report, 2732 chars in /private/tmp/claude-501/s/199904697215/scratchpad/mutations.log]
--- FAIL: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02 (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/authz	0.388s
FAIL
sha256 after restore: d013a39bdea5711ce6b73026c7b80af5fdfe5f64381a217046d0011dce8b61f2  (byte-identical)
git diff --stat -- internal/mcp/authz/authz.go after restore: []
--- GREEN run (restored): go test -count=1 -run 'TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02' ./internal/mcp/authz
--- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.340s
##### S04  file=internal/mcp/authz/authz.go  test=TestPersonContext_OptInOmittedAndCaseA_TP_04_02
sha256 before: d013a39bdea5711ce6b73026c7b80af5fdfe5f64381a217046d0011dce8b61f2
 internal/mcp/authz/authz.go | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
-	if !c.HasToolset(d.Toolset) {
+	if !c.HasToolset(d.Toolset) && d.Toolset != capability.ToolsetPersonContext {
--- RED run (mutated): go test -count=1 -run 'TestPersonContext_OptInOmittedAndCaseA_TP_04_02' ./internal/mcp/authz
    person_authz_test.go:48: client A (context only) was shown smackerel_person_context
--- FAIL: TestPersonContext_OptInOmittedAndCaseA_TP_04_02 (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/authz	0.409s
FAIL
sha256 after restore: d013a39bdea5711ce6b73026c7b80af5fdfe5f64381a217046d0011dce8b61f2  (byte-identical)
git diff --stat -- internal/mcp/authz/authz.go after restore: []
--- GREEN run (restored): go test -count=1 -run 'TestPersonContext_OptInOmittedAndCaseA_TP_04_02' ./internal/mcp/authz
--- PASS: TestPersonContext_OptInOmittedAndCaseA_TP_04_02 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.326s
```

Result: all four RED stages FAIL on the named tests and all four GREEN stages PASS after a byte-identical restore (sha256 equal, `git diff --stat` empty for each restored file).

---


## Execution Evidence — SCOPE-01 (MCP Foundation) — 2026-12-23, `bubbles.implement`

**Environment note (honest):** this host has no `docker compose` plugin and no network throughput to
fetch one (a `brew install docker-compose` and a direct release download both failed), so
`./smackerel.sh test integration|e2e` could NOT be invoked. The disposable stack
(`smk109-pg`, `smk109-nats`, `smk109-core`, network `smk109`, image `smk109-core:test` rebuilt from the
current tree with `docker build --target core` — every layer `Using cache`, i.e. source unchanged) was
already up with `SMACKEREL_MCP_KNOWLEDGE_SERVER=true`. TP-01-06/07/08 were therefore run with the same
Go test files, tags (`integration` / `e2e`) and generated `config/generated/test.env`, inside
`golang:1.26.9-bookworm` (the `SMACKEREL_GO_TOOLING_IMAGE`) attached to that network. `./smackerel.sh test unit`,
`config generate`, and the Go halves of `lint` / `format --check` were run through the real entrypoints.
`./smackerel.sh test e2e` full broader suite was NOT run (see unchecked DoD).

### Config generate / SST (DoD 10: fail-loud, no default)

**Phase:** implement · **Claim Source:** executed
**Command:** `SMACKEREL_HARDWARE_TIER=cpu SMACKEREL_OLLAMA_URL=... SMACKEREL_CONFIG_VALIDATE_BIN=config/generated/config-validate.bin ./smackerel.sh --env test config generate; go test -run 'MCP' ./cmd/core ./internal/config`

```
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
`cmd/core/wiring_mcp.go:62-95` `resolveMCPSettings` refuses absent/empty/malformed for all three keys; `scripts/commands/config.sh` emits `${VAR:?...}`; `config/smackerel.yaml` `mcp:` block has no default. `./smackerel.sh --env dev|self-hosted config generate` fails on a PRE-EXISTING, unrelated model-envelope error (`muse-glimmer:30b` has no `model_memory_profiles` entry, committed in 44244dfd); `--env test` generation succeeds.


### Build + vet + MCP unit packages (DoD 1, 2, 3-7 prerequisites)

**Phase:** implement · **Claim Source:** executed
**Command:** `docker run golang:1.26.9-bookworm sh -c 'go build ./... ; go vet <scope pkgs> ; go test -count=1 -v ./internal/mcp/... ./internal/auth ./cmd/core ./internal/metrics ./internal/config -run <MCP|Audience|TP_01|...>'`

```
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



### TP-01-01 / TP-01-02 / TP-01-03 / TP-01-04 / TP-01-05 unit tests (DoD 3-7, 1, 2)

**Phase:** implement · **Claim Source:** executed
**Command:** `./smackerel.sh test unit  (and the focused -v re-run above)`

```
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
```
Files: `internal/auth/audience_issue_test.go:12` (TP-01-01); `internal/mcp/authz/authz_test.go:30` (TP-01-02, uses the real `IssueToken` no-aud token, positive equality) and `:116` (TP-01-03); `internal/mcp/transport/transport_test.go:146` (session never authenticates); `internal/mcp/projection/artifact_test.go:17` (TP-01-04 two-way set equality); `internal/mcp/refusal/refusal_test.go:24,150` (TP-01-05 table + banned scan); `internal/mcp/importedge_test.go:12,66` (six sub-packages, no agent/assistant edge; DoD 1); `cmd/core/wiring_mcp_test.go:76` (mounted on the existing chi router, nothing mounted when disabled; DoD 2).


### TP-01-06 integration — append-only ledger on the live Postgres (DoD 8)

**Phase:** implement · **Claim Source:** executed
**Command:** `docker run --network smk109 ... go test -count=1 -tags integration -run TestMCPAuditLedger -v ./tests/integration/   (equivalent of ./smackerel.sh test integration --go-run TestMCPAuditLedger; compose unavailable)`

```
=== RUN   TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06
--- PASS: TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06 (0.17s)
PASS
ok  	github.com/smackerel/smackerel/tests/integration	0.203s
ding aidanwoods.dev/go-paseto v1.6.0
```
`tests/integration/mcp_audit_ledger_test.go:20` asserts exactly eight columns, closed-seven tokens, UPDATE/DELETE rejected, `agent_traces` count unchanged. Migration: `internal/db/migrations/068_mcp_audit_ledger.sql`.


### TP-01-07 + TP-01-08 e2e-api against the live /mcp listener (DoD 9, 11, 12)

**Phase:** implement · **Claim Source:** executed
**Command:** `docker run --network smk109 ... go test -count=1 -tags e2e -v ./tests/e2e/mcp/   (compose unavailable; same test files, live smackerel-core)`

```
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
`tests/e2e/mcp/mcp_foundation_e2e_test.go` mints credentials with the real `auth.IssueToken` signed by the disposable test key `config generate` emits for `--env test` (`scripts/commands/config.sh`).


### Build Quality Gate — Go halves (DoD 14, PARTIAL)

**Phase:** implement · **Claim Source:** executed
**Command:** `bash scripts/runtime/go-lint.sh ; bash scripts/runtime/go-format.sh --check  (inside golang:1.26.9-bookworm, the same scripts ./smackerel.sh lint / format run)`

```
go-lint.sh (go vet ./...) rc=0
go-format.sh --check rc=0
gofmt -l cmd/core internal/mcp internal/auth internal/metrics internal/config tests/e2e/mcp -> (no output) rc=0
grep TODO|FIXME|XXX over internal/mcp cmd/core/wiring_mcp.go internal/metrics/mcp.go -> (no match)
grep os.Getenv internal/mcp -> (no match)
```
`./smackerel.sh lint` and `format --check` themselves did not finish: their Python stage (`pip install` in python:3.12-slim) ran at ~18 kB/s and was killed. DoD 14 stays unchecked.


### Full `./smackerel.sh test unit` — remaining failures (all outside SCOPE-01)

Run: 9m34s, 153 packages `ok`, **every `internal/mcp/**`, `internal/auth`, `cmd/core`, `internal/metrics` package `ok`**. Failing:

| Test | Cause | Mine? |
|---|---|---|
| `internal/config` `TestConfigGenerate_AbortsWhenOllamaURLAbsent`, `TestSSTLoader_BuildCommitProvenance_BUG029008`, `TestSSTLoader_SelfHostedEmitsProductionRuntimeEnv_BUG051001`, `TestSSTLoader_RejectsDevPostgresPassword_SelfHosted` | all invoke `config.sh` for `dev`/`self-hosted`, which aborts on the committed `muse-glimmer:30b` missing-memory-profile envelope error (spec 045 FR-045-002) | No — `config/smackerel.yaml` models unchanged by this diff |
| `internal/deploy` `TestBundleSecretContract_AdversarialA4_OptOutDetector` | same model-envelope abort during self-hosted generation | No |
| `internal/scopesdriftguard` `TestScopesPathRefDrift_NonIncreasing` | 406 broken refs vs ceiling 270, driven by specs 116 and others | No (not spec 109) |

`R-DIR-08` did not appear among the failures in this run.


### SCOPE-01 closing runs through `./smackerel.sh` (bubbles.test, 2026-12-24)

**Phase:** test · **Claim Source:** executed

Host prerequisites applied outside the repo tree: a `flock` shim (python `fcntl.flock`, real advisory locking, on PATH from the session scratchpad) because macOS has no `flock`; gitignored `.smackerel.local.env` (`SMACKEREL_OLLAMA_URL=http://ollama.invalid:11434`, `SMACKEREL_HARDWARE_TIER=cpu`); `SMACKEREL_CONFIG_VALIDATE_BIN=config/generated/config-validate.bin` because the host has no `go`.

```
./smackerel.sh lint            -> "Web validation passed", exit=0, 11m06s, 162 output lines, no warning/error lines
./smackerel.sh format --check  -> "78 files already formatted", exit=0, 12m42s
./smackerel.sh check           -> exit=1
   ERROR: model envelope validation failed (spec 045 FR-045-002): missing model memory profile(s):
   OLLAMA_VISION_MODEL="muse-glimmer:30b" has no entry in services.ml.model_memory_profiles
   ERROR: config-generate-time validation failed for env=dev
./smackerel.sh test integration -> exit=124 (attempt 1, 15m14s), then aborted
./smackerel.sh --env test build -> failed 3 times at `pip install -r requirements.txt` in the smackerel-ml image
   (ReadTimeoutError files.pythonhosted.org; "No matching distribution found for fastapi==0.133.0";
   one attempt ran 55 min at 20-35 kB/s and then hit ReadTimeoutError)
```

Result: lint and format --check are clean (exit 0). `check` is blocked by the known unrelated R-DIR-08 `muse-glimmer` model-profile failure (same cause as the unit-suite failures above; not spec 109). `test integration` and `test e2e` could NOT run: both build the full disposable stack including the smackerel-ml image, whose pip stage cannot complete on this host's network (about 20-35 kB/s with read timeouts; the Go core image builds fine). No test verdict exists for TP-01-06/07/08 through the real entrypoint, and the broader e2e regression suite was not run. No test stack was left running (project-scoped teardown ran; exited build containers removed; the three `smk109-*` containers predate this run and were not started by it).

DoD status: "Broader E2E regression suite passes" stays `[ ]` (not-run, network blocker). "Build Quality Gate" stays `[ ]` (lint and format clean, but `check` fails on unrelated R-DIR-08). Re-run on a host with working PyPI access or a pre-built smackerel-ml image: `./smackerel.sh test integration` and `./smackerel.sh test e2e`.


### Build Quality Gate CLOSED — full re-run 2026-12-29 (DoD 14)

**Phase:** implement · **Claim Source:** executed

R-DIR-08 (`muse-glimmer:30b` model-memory-profile envelope failure) was fixed in commits `0c2d9321`..`6063625c` (measured profile, corrected `/api/ps` capture-date citations, scopes-drift-guard ratchet 270->229, register row closed). The PyPI network blocker that killed the Python lint stage on 2026-12-24 is also resolved (packages now download at ~20 MB/s). All three Build Quality Gate stages were re-run fresh on 2026-12-29 with `SMACKEREL_CONFIG_VALIDATE_BIN=$HOME/.smk109-tools/config-validate.bin`:

```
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

"No TODO/stub/default/fallback introduced" clause verified: `grep -rniE 'TODO|FIXME|stub|fallback|default' internal/mcp/` returns 25 matches, all legitimate domain vocabulary — Go `default:` switch syntax, the closed-seven `DegradedFallback` refusal token, the `strategy_fallback` trace token, and comments that emphasize the fail-loud "there is no default" design (e.g. `capability.go`: "the shape of the fabricated stubs F-109-005 forbids"). No shortcut introduced.

DoD status: "Build Quality Gate" moves to `[x]` (13/14). "Broader E2E regression suite passes" stays `[ ]` — `./smackerel.sh test e2e` still cannot run because the disposable stack build requires the smackerel-ml image, whose pip stage is the remaining network-sensitive step; this is unrelated to spec 109 code and is tracked as the sole open SCOPE-01 item.

### 2026-12-31 retry: `./smackerel.sh test integration` (BLOCKED, environmental, not a spec 109 defect)

Host prerequisites now present (flock, Go 1.27.5, docker compose). Six consecutive runs of `./smackerel.sh test integration` (logs in session scratchpad `integ-attempt1..6.log`) each stopped before any test ran, in the disposable-stack image build, on network failures; each retry advanced the layer cache:

```
attempt 1,2: go: github.com/klauspost/compress@v1.18.0 zip read from proxy.golang.org: connection reset by peer / stalled at 7227 of 39187545 bytes (storage.googleapis.com)
             -> config-generate-time validation failed (host go); resolved by fetching the module via an alternate GOPROXY (verified by go.sum, `go mod verify`: all modules verified)
attempt 3,6: ml image `pip install -r requirements.txt` -> files.pythonhosted.org ReadTimeoutError (exit 2 / 1)
attempt 4:   WARNING dl-cdn.alpinelinux.org temporary error ... ERROR: Not continuing due to stale/unavailable repositories (exit 99)
attempt 5/6 (final): pip ReadTimeoutError: HTTPSConnectionPool(host='files.pythonhosted.org', port=443): Read timed out.  EXIT=2
probe from inside Docker: pypi.org 11.3s, dl-cdn.alpinelinux.org 15.0s (slow/flaky egress)
```

No test executed, so no spec 109 attribution is possible and TP-01-06/07/08 real-entrypoint evidence is NOT produced. "Broader E2E regression suite passes" stays `[ ]`. Unblock requirement: reliable egress from the Docker VM to files.pythonhosted.org / dl-cdn.alpinelinux.org (or a pre-built smackerel-ml image / pip wheel cache), then run `./smackerel.sh test integration` and `./smackerel.sh test e2e`. Leftover exited build containers were removed; no stack was left running.


## SCOPE-02 `context` toolset: implement-phase evidence (2026-12-16 session wf109-20261216)

**Phase:** implement  **Claim Source:** executed (except where a line says not-run)

### Triage of the uncommitted working tree inherited from an earlier session

All changes belong to SCOPE-02 (Context Toolset). File to DoD mapping: `internal/mcp/capability/context.go` (three Descriptor rows, D5 wire names, explicit annotations, handlers), `capability.go` (`Invocation.Granted/ProtocolVersion/ToolStatuses`, `ToolStatus`), `manifest.go` deleted (the empty Scope-01 manifest is replaced by `ContextManifest`), `authz/authz.go` (`GrantedStatuses`, pure in manifest+credential+readiness), `transport/transport.go` (per-request `MCP-Protocol-Version`, per-request grants into the Invocation), `internal/mcpdomain/sources.go` (production adapters over `internal/digest` and `internal/topics`), `internal/topics/lifecycle.go` (`ListActive`), `cmd/core/main.go` and `cmd/core/wiring_mcp.go` (wiring), `config/smackerel.yaml` + `scripts/commands/config.sh` + `internal/config/mcp_sst_default_free_contract_test.go` (SST keys `mcp.tool_timeout_seconds`, `mcp.active_topics_limit`, fail-loud, no code default), and the tests named in Test Plan TP-02-01..07.

Judgement on `internal/topics/lifecycle.go`: KEPT. `smackerel_active_topics` must be backed by the lifecycle service (scopes.md Scope 02 Implementation Plan; TP-02-05 "real synthesis/lifecycle output"); no existing method returned hot/active topics ordered by momentum, so `Lifecycle.ListActive(ctx, limit)` is the minimal addition (bound comes from SST, rejects limit <= 0, total order via name tie-break).

Defects found in the inherited tree and fixed this session:
1. `cmd/core/main.go:309-314` called `mcpContextSources` / `newMCPContextSources`, which were defined nowhere (cmd/core would not compile). Defined in `cmd/core/wiring_mcp.go` as an alias of `mcpdomain.Sources` and a binding of `mcpdomain.NewSources`.
2. `internal/mcpdomain` was undocumented, which failed `TestDocFreshness_AllInternalPackagesDocumented` in `./smackerel.sh test unit` ("45 packages on disk, 1 undocumented ... mcpdomain"). Added the row to the `docs/Development.md` Go Packages table.
3. `capability/context.go` comment said the adapter lives in cmd/core; corrected to `internal/mcpdomain`.

### Unit evidence, host `go test -count=1 -v` on the MCP packages (GOPROXY=off)

```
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
PASS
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
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.904s
```

### Official lane: `./smackerel.sh test unit`

First attempts failed on egress (`apt-get ... Temporary failure resolving deb.debian.org`, exit 100). After egress recovered, the run failed on the doc-freshness defect above (`--- FAIL: TestDocFreshness_AllInternalPackagesDocumented`, exit 1). After the doc row was added:

```
./smackerel.sh test unit -> exit 0
Go: 156 package lines "ok", 0 FAIL lines
Python: 720 passed, 1 skipped, 2 deselected in 5.23s
```

### Build Quality Gate

```
./smackerel.sh check              -> exit 0 (config in sync with SST incl. the two new keys; env_file drift guard OK; scenario-lint OK, 17 registered, 0 rejected)
./smackerel.sh lint               -> exit 0 (go vet ./..., ruff, web validation)
./smackerel.sh format --check     -> exit 0
gofmt -l <touched files>          -> no output
go vet -tags e2e ./tests/e2e/mcp  -> clean
grep -rniE 'TODO|FIXME|stub|fallback|XXX' over the new/changed MCP source: 3 hits, all legitimate vocabulary (refusal.DegradedFallback enum, "no fallback" error text x2)
```

Note: `go vet ./...` does not compile `//go:build integration` files. `tests/integration/mcp_context_toolset_test.go` is therefore NOT compile-checked by any lane that ran; the host cannot compile it either (`modernc.org/libc@v1.66.3` absent from the module cache, GOPROXY off).

### NOT RUN: integration and e2e-api lanes (TP-02-04, TP-02-05, TP-02-06, broader e2e)

`./smackerel.sh --env test build` exit 0 (image `smackerel-test-smackerel-ml` built after earlier PyPI failures). `./smackerel.sh test integration` then refused at the pre-flight resource guard:

```
Smackerel pre-flight resource check: BELOW THRESHOLD
  RAM  available: 3279 MB (required >= 6000 MB)  <-- SHORT      (retry a minute later: 1355 MB)
  Disk available: 86792136 MB / 84757.9 GB (required >= 15 GB)
```

The host is shared with other agents' stacks (quantfinance containers running); `SMACKEREL_PREFLIGHT_OVERRIDE=1` was deliberately NOT used. No integration/e2e test executed, so no claim is made for them. Commands to close:
`./smackerel.sh test integration` (TP-02-04, TP-02-05 in `tests/integration/mcp_context_toolset_test.go`),
`./smackerel.sh test e2e` (TP-02-06 in `tests/e2e/mcp/mcp_context_e2e_test.go`, plus the broader suite).

## SCOPE-03 `memory-read` toolset: implement-phase evidence (2026-12-16 session wf109-20261216)

**Phase:** implement. **Claim Source:** executed (all commands run on the Air via the dockerized `golang:1.26.9-bookworm` image and `./smackerel.sh`; integration and e2e NOT run here).

MCP is spec 095's **first live consumer** (F-095-E2E-LIVE is discharged for the MCP path only once TP-03-07 runs green on a live stack; no artifact claims 095 is generally proven). Recorded for Scope 07 docs.

### Triage of the inherited uncommitted tree (a prior run died mid-scope)

```
git status: 14 modified + 11 untracked SCOPE-03 files; go.mod/go.sum untouched
NOT SCOPE-03 and left alone: scripts/commands/remote-run.sh, remote_run_test.sh, .smackerel.local.env.example (already on origin/main as 27b9f361; not present in the tree)
cmd/core/{main,wiring_mcp,wiring_mcp_test}.go : wires Memory source + mcp.recall_limit (SST, no default, fail-loud)
config/smackerel.yaml, scripts/commands/config.sh, internal/config/mcp_sst_default_free_contract_test.go : mcp.recall_limit -> SMACKEREL_MCP_RECALL_LIMIT
internal/mcp/{authz,capability,transport} : third GrantKind, source predicate from mcp:source-* claims, resource_link content entries, operator-only denial detail
internal/mcpdomain/{corpus,memory,sources}.go : Executor adapter + SQL store
internal/retrieval/routing/strategy.go + strategies/vaguerecall : KEPT. F-109-006 requires the predicate and limit to reach SQL through
  the RetrievalRequest seam (scope Implementation Plan, "Source-level filter is SQL"). Added fields are zero-value = unrestricted, so spec 095
  callers are unchanged; an executor that cannot apply a restriction is refused (fail closed, tested).
tests/integration/mcp_context_toolset_test.go : SCOPE-02 fixture fix (REAL float32 momentum collision); judged correct, kept
```

Defect review of the inherited code: no defect found in the SQL/schema mapping (artifacts.topics/entities are JSONB, source_id TEXT NOT NULL, pg_trgm present in migration 001); recordsSQL selects no `content_raw`/embedding column; `grep internal/api` over non-test MCP source shows comments only (no import, no HTTP hop).

### Unit evidence (`go test -count=1 -v`, MCP + routing + cmd/core)

```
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

### Official lane

```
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

### DoD disposition

Closed (unit/static evidence above): executor seam without HTTP hop, third GrantKind + intersection, TP-03-01, TP-03-02, ResourceURI/OpaqueID constructor with no `resources/list`, Scope 07 docs statement (above), Build Quality Gate.

OPEN, not run on this host (Uncertainty Declaration: unit tests prove the SQL shape and the wiring, not behavior against Postgres):
- SQL-predicate-before-ranking/LIMIT item: `TestMCPMemory_SourcePredicateAppliedBeforeRankingAndLimit` in `tests/integration/mcp_memory_toolset_test.go`
- TP-03-03/04/05/06/10: `./smackerel.sh test integration`
- TP-03-07/08/09 and the broader suite: `./smackerel.sh test e2e` (`tests/e2e/mcp/mcp_memory_e2e_test.go`)
These move to the remote build host via the remote-run wrapper (27b9f361, now on origin/main); no stack was started on the Air.

## Remote-host integration and e2e runs, baseline vs main (bubbles.test, 2027-01-01)

Runs used `./smackerel.sh remote-run test integration` and `test e2e` on the shared build host; the live stack was reported unchanged and healthy after every run. Baseline = worktree at 5d656638^ (parent of spec 109 SCOPE-01 code) with only the remote-run wrapper files overlaid (smackerel.sh hunk, scripts/commands/remote-run.sh, remote_run_test.sh; tooling, not code under test). Main = clean tree at 362bf796. Counts are raw `--- PASS/FAIL/SKIP` lines including subtests.

```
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
--- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
--- FAIL: TestDriveConfigGenerateAndRuntimeValidationStayInSync (0.00s)
Failures, baseline e2e:
FAIL: nested E2E did not start exactly one Go runner container
FAIL: /digest rendered state 'never_run', want 'quiet'
--- FAIL: TestSynthesisAPI_LatestReportsAnExplicitState (0.00s)
--- FAIL: TestSynthesisAPI_RecoveryFollowsPersistedReadBack (0.00s)
--- FAIL: TestSynthesisAPI_QuietWindowReadsAsRunNotBroken (0.00s)
--- FAIL: TestSynthesisAPI_TerminalEventFailureCannotProduceDeliveryOrSuccess (0.03s)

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
--- PASS: TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06 (0.01s)
--- PASS: TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05 (0.01s)
--- PASS: TestMCPMemory_ResourceLinksCarryNoPII_TP_03_10 (0.01s)
--- PASS: TestMCPMemory_SourcePredicateAppliedBeforeRankingAndLimit (0.01s)
```

Attribution: every failure on main also fails on the baseline without spec 109 (TestSelfHostedDoesNotHardcodeModels fails on both but for different reasons; neither touches mcp code). The two baseline-only integration failures (TestAgentProviderDefaultModelTestOverride, TestDriveConfigGenerateAndRuntimeValidationStayInSync: missing generated dev.env) pass on main. None is a spec 109 defect. TestSelfHostedDoesNotHardcodeModels (main: OLLAMA_MEMORY_LIMIT 20G vs 8G) and TestSynthesisBackfill (NATS 10100) are filed as open-work R-021 and R-022; the synthesis e2e failures (400 invalid_cadence) and /digest belong to the BUG-004-004 line and the nested-runner failure to BUG-031-009.

DoD disposition: TP-01-06/07/08 already closed; TP-02-04/05/06, TP-03-03..10, the SQL-predicate test and the scenario-specific E2E items of SCOPE-02 and SCOPE-03 are closed by the named passing tests above. "Broader E2E regression suite passes" stays [ ] in SCOPE-01, 02 and 03: the item requires `./smackerel.sh test e2e` to exit 0 and it exits non-zero on main because of the failures already present on main above (no previously passing test regressed: main e2e 509 pass vs baseline 499, same four failing tests plus two lane-level FAILs).

## SCOPE-04 `person-context` toolset: implement-phase evidence (2026-12-16 session wf109-20261216, bubbles.implement)

**Phase:** implement. **Claim Source:** executed. Dependency order verified against scopes.md: SCOPE-04 depends on 01 and 02 only (both implemented); SCOPE-03 is not a dependency, and SCOPE-06 stays Blocked on BUG-019-003 (untouched). Code commit 8480126c (`feat(mcp): add the person-context toolset`). Unit, check, lint, format ran on the Air via `./smackerel.sh`; integration and e2e ran only through `./smackerel.sh remote-run` against snapshot 8480126cefc1495a9514467e7d46650caeb5a63a (the committed tree). Nothing was cleaned, downed or deployed on the shared host; the runs reported "live stack unchanged and healthy". No container, volume or network was left behind on the Air by these runs.

What was built: `projection.Person` (closed type, six fields), `capability.PersonManifest` (`smackerel_person_context`, toolset `person-context`, `RequiredData` empty, `Idempotent=false` per the D5 row), `mcpdomain.People` (SELECT-only over `people` + an `edges` count; no email, phone, notes, follow_ups, interests, aliases or free-text context is selected), wiring in `cmd/core` (`ctxSources.People`, `PersonManifest` into `capability.Manifest`). Design decisions: lookup is by `person_id` or by exact case-insensitive `name` (exactly one); `artifact_count` is an aggregate so the toolset needs no corpus data scope; a `smackerel://person/{id}` resource_link is emitted only when the id passes `NewOpaqueID`.

### DoD 1, 2 — registered opt-in, closed projection type, no HTTP hop (unit + integration)

```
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
(`go test -count=1 -v -run 'Person|People|PersonContext'` on the host toolchain, GOPROXY=off; the same packages pass inside `./smackerel.sh test unit`, below.)

### DoD 3, 4 — TP-04-01, TP-04-02 (unit; also transport-level)

```
=== RUN   TestPersonContext_OptInOmittedAndCaseA_TP_04_02
--- PASS: TestPersonContext_OptInOmittedAndCaseA_TP_04_02 (0.00s)
ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.432s
=== RUN   TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02
--- PASS: TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02 (0.00s)
=== RUN   TestPersonContext_GrantedReturnsServiceOutput
--- PASS: TestPersonContext_GrantedReturnsServiceOutput (0.00s)
ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.434s
TP-04-01 asserts: ID smackerel_person_context, toolset person-context, RequiredData empty, RequiredScopes [mcp:person-context],
  annotations {ReadOnly:true Destructive:false Idempotent:false OpenWorld:false}, output schema closed and equal to projection.PersonClosedFieldSet.
TP-04-02 asserts: context-only credential omits the tool from List and GrantedStatuses; ungranted vs never-existing name both MethodNotFound with token
  unauthorized-toolset; the person service spy records 0 Lookup calls; two ledger rows both Outcome=DenialReason=unauthorized-toolset;
  mcp:data-corpus alone does NOT open the toolset.
```

### Official unit lane, Build Quality Gate (DoD 10)

```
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

### DoD 5 — TP-04-03 integration, remote host (`./smackerel.sh remote-run test integration`)

```
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=8480126cefc1495a9514467e7d46650caeb5a63a live=smackerel-home-lab
=== RUN   TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03
--- PASS: TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03 (0.01s)
live stack unchanged and healthy
int exit 1   (lane exit from the two baseline failures below)
pass=2098 fail=2 skip=21   (main before this scope: pass=2097 fail=2 skip=21)
--- FAIL: TestSelfHostedDoesNotHardcodeModels (4.57s)
--- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
```
The test seeds two `people` rows (with email, phone and notes set) and edges, then asserts: found/fields equal the seeded row; the person key set equals `PersonClosedFieldSet`; `@example.test`, `+1-555`, `PRIVATE-NOTE`, `content_raw`, `external_ref` absent from the wire; after an UPDATE of organization/interaction_count and a DELETE of one edge the output follows (organization "Moved Org", count 5, artifact_count 1); an unknown id is `found=false`; four calls yield exactly four `authorized` ledger rows; an ungranted client gets a response byte-identical to a never-existing name and two `unauthorized-toolset` rows.

### DoD 6, 7, 8 — TP-04-04, TP-04-05 e2e-api, remote host (`./smackerel.sh remote-run test e2e`)

```
remote-run: args=test e2e   snapshot=8480126cefc1495a9514467e7d46650caeb5a63a
=== RUN   TestE2E_MCP_PersonContextFullSession_TP_04_04
--- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 (0.01s)
=== RUN   TestE2E_MCP_PersonContextRegression_TP_04_05
--- PASS: TestE2E_MCP_PersonContextRegression_TP_04_05 (0.01s)
--- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 (0.02s)
--- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)
--- PASS: TestE2E_MCP_MemoryReadRegression_TP_03_09 (0.02s)
--- PASS: TestE2E_MCP_NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 (0.03s)
--- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 (0.02s)
live stack unchanged and healthy
e2e counts: pass=511 fail=4 skip=33   (main before this scope: pass=509 fail=4 skip=33)
```
TP-04-04: initialize -> tools/list (`smackerel_active_topics,smackerel_daily_brief,smackerel_server_context,smackerel_person_context`, D5 row order) -> tools/call by id, by name, unknown id, and no-selector, with a byte scan of every response for `content_raw`, `external_ref`, email, phone and notes; three `authorized` ledger rows; `smackerel_mcp_projection_raw_content_blocked_total == 0`. TP-04-05: context-only credential never sees the tool; a `memory-read`+`corpus` credential does not see it either; an ungranted call is byte-identical to a nonexistent name with ledger `unauthorized-toolset,unauthorized-toolset`; the granted response key set equals the closed set; output follows a DB UPDATE (interaction_count 99); links match `smackerel://person/{id}`; ledger `authorized,authorized`.

### Baseline comparison and the open broader-suite item

```
main e2e failures (before):   nested E2E runner FAIL, /digest 'never_run', TestSynthesisAPI_{LatestReportsAnExplicitState,RecoveryFollowsPersistedReadBack,QuietWindowReadsAsRunNotBroken,TerminalEventFailureCannotProduceDeliveryOrSuccess}
this run e2e failures:        the same six (lane-level FAIL lines included)
"FAIL: Services did not become healthy within 8s" appears in this run, main-e2e.log and base-e2e.log: it is the expected negative path of the
  stopped-postgres test, immediately followed by "PASS: SCN-002-BUG-002-001 (stopped postgres rejected, exit=1)"
this run integration failures: TestSelfHostedDoesNotHardcodeModels, TestSynthesisBackfill_RepublishesStuckPendingArtifacts (R-021, R-022; identical to main)
```
No new failure is attributable to SCOPE-04: the failing set is unchanged and two more tests pass than on main. "Broader E2E regression suite passes" stays `[ ]` in SCOPE-04 as in SCOPE-01..03, because `./smackerel.sh test e2e` still exits non-zero on the failures already present on main.

### Open items (route, not fixed here)

- Broader E2E DoD item (above) stays open on the same failures already present on main (R-021, R-022, BUG-004-004, BUG-031-009).
- `scopes.md` Test Plan rows TP-04-04 and TP-04-05 are fused into one malformed table row (planning-owned, `bubbles.plan`); the tests were implemented against the DoD text and the separate TP-04-04 / TP-04-05 intents.
- `state.json` scope list entries for SCOPE-02..04 still read "Not Started"; per-scope status reconciliation belongs to the owner of the state model (`bubbles.validate` / workflow), not this agent.

## SCOPE-05 `graph-read` toolset + scope-minimized step-up challenge: implement-phase evidence (2027-01-01 session wf109-20261216, bubbles.implement)

**Phase:** implement. **Claim Source:** executed unless a line says otherwise. Dependency order verified against scopes.md: SCOPE-05 depends on 01, 02 and 04 (all implemented); SCOPE-06 stays Blocked on BUG-019-003 (untouched). Code commit f0c8c90f (`feat(mcp): add the graph-read toolset and scope-minimized step-up challenge`). Unit, check, lint, format ran on the Air via `./smackerel.sh`; integration ran only through `./smackerel.sh remote-run test integration` against snapshot f0c8c90f2756cd23f6d146668badf4609144c6bc (the committed tree). Nothing was cleaned, downed or deployed on the shared host.

### Design decisions recorded

- `smackerel_graph_neighbors` (node_type in artifact|topic|person, node_id) and `smackerel_graph_topic` (topic_id or exact name). Both opt-in (`mcp:graph-read`), empty `RequiredData`, local-inference, `readOnly=true destructive=false idempotent=false openWorld=false`.
- Output types are closed (`internal/mcp/projection/graph.go`): `lifecycle_state` on every node. Artifacts are exposed as references only (id, kind, lifecycle state): no title, summary, entities or content, because graph-read declares no corpus data scope. The credential's `mcp:source-*` allow-list is applied in SQL (artifact neighbours and a queried artifact node), before ORDER BY and LIMIT.
- Adapter `internal/mcpdomain/graph.go` is a view over existing `edges`, `topics`, `artifacts`, `people` (no new store or index). Bound is SST `mcp.graph_limit` (25) -> `SMACKEREL_MCP_GRAPH_LIMIT`, fail-loud, no code default; results past it are cut and flagged `truncated`.
- Step-up challenge: `authz.StepUpChallenge(Decision)` returns a value ONLY for `EgressDenied` (gate 4); transport sets `WWW-Authenticate` only in that branch. Value: `Bearer realm="smackerel-mcp", error="insufficient_scope", scope="mcp:egress-remote-inference"`. The body is unchanged (200 + isError envelope), so existing gate-4 tests and wire shape are preserved.

### Spec contradiction found (route to bubbles.design / bubbles.analyst; not resolved here)

SCN-109-010 and TP-05-03 describe a client "authorized for context" calling a graph-read tool and receiving a challenge naming `graph-read`. That client does not hold the graph-read toolset, so gate 2 denies it, and R-109-UX12 / R-109-UX14 (and design §5) require gate 2 to return method-not-found with NO challenge and byte-identical to a nonexistent name. Both cannot hold. Implemented: the R-109-UX12/14 invariants (a challenge at gate 2 would be an existence oracle), so the only reachable Case C for a graph tool is a gate-4 denial for a client that DOES hold graph-read, and the one missing scope it names is the remote-inference grant, not `graph-read`. The DoD text for TP-05-03 ("challenge names exactly one scope; no other scope name anywhere in the response") is satisfied; the scenario's literal wording (context-only client, scope `graph-read`) is not, and cannot be without breaking Case A. The context-only half of SCN-109-010 is covered as Case A (no challenge, no envelope) by TP-05-02/05-03/05-05.

### Build Quality Gate (DoD 10)

```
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
No TODO, stub, default or fallback introduced; the new SST key is covered by `TestMCPSST_LiveFiles` and the adversarial mutation test, and `TestResolveMCPSettings_FailLoudNoDefault` gained absent/zero/non-numeric graph cases.

### DoD 3, 1 — TP-05-01 unit (`./smackerel.sh test unit --go --go-run ... -v`)

```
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
The descriptor test asserts both D5 wire literals, Toolset graph-read, RequiredScopes `mcp:graph-read`, `len(RequiredData)==0`, the four hints equal to the D5 row (idempotent=false), local-inference, lifecycle_state in the node schema, a closed topic schema with no content_raw/external_ref/title/summary/entities, nil-source readiness unavailable with a reason, and refusal of a missing GraphLimit or ToolTimeout. Projection test: reflection guard over all five graph types (set equality with the closed field sets in both directions, no open kind, no forbidden field). The SQL test proves every statement is SELECT-only, references no content column, and places the `source_id = ANY` predicate before LIMIT. DoD 1 (registered opt-in, explicit annotations, resolved through the knowledge-graph service over existing tables with no new store) is closed by these tests plus TP-05-03 below.

### DoD 2, 4 — TP-05-02 unit, with RED proof by mutation

```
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
The test manifest registers all four toolsets (context, memory-read, person-context, graph-read), so "names exactly one scope" cannot pass trivially. Asserted: gate-2 (context-only) and gate-3 (granted, service not wired) decisions return `MethodNotFound` with an empty challenge; a never-existing name yields the same disposition and token; an Allow has no challenge; a gate-4 decision (graph-read held, remote locality, no grant) yields exactly one `scope="` and none of memory-read, person-context, corpus, hospitality-read, graph-read, context appears; a remote client without the toolset still gets Case A (gate order); the corpus data scope alone opens nothing. Transport tests add: gate-2 bytes equal the nonexistent-name bytes with no WWW-Authenticate header and no envelope, the service spy entered 0 times, ledger rows `unauthorized-toolset` x2 and `capability-unavailable` x1; gate-4 carries the one-scope header and an `isError` envelope, service not entered, one `unauthorized-egress-class` row.

### DoD 5 — TP-05-03 integration, remote host (`./smackerel.sh remote-run test integration`)

```
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=f0c8c90f2756cd23f6d146668badf4609144c6bc live=smackerel-home-lab
preflight OK: project=smackerel-test
--- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.03s)
--- PASS: TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03 (0.01s)
--- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
--- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.01s)
--- FAIL: TestSelfHostedDoesNotHardcodeModels (4.13s)
--- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
live stack unchanged and healthy
remote-int exit=1   (lane exit from the two baseline failures)
pass=2099 fail=2 skip=21   (SCOPE-04 run: pass=2098 fail=2 skip=21)
```
The test seeds a topic, two artifacts (distinct sources, titles/summary/raw marked SECRET-*), a person (with email and note) and three edges in the real Postgres. It asserts: the topic node equals the seeded row with `lifecycle_state=active`; three neighbours (two artifacts in, one person out) with edge type BELONGS_TO, weight 0.5 and the seeded lifecycle; after UPDATEs (topic state -> hot, artifact status -> archived) the output follows the database; `smackerel_graph_topic` by upper-cased name returns the row with capture_count_30d=3 and two artifact refs; a credential restricted by `mcp:source-*` sees only one artifact ref and treats the excluded artifact as not found; SECRET-TITLE, SECRET-SUMMARY, SECRET-RAW, the email, PRIVATE-NOTE, content_raw and external_ref never appear in any response; a limit of 1 over 3 neighbours returns 1 with `truncated=true`; four `authorized` ledger rows; a gate-4 client gets a header with exactly one `scope="mcp:egress-remote-inference"` and a byte scan over header plus body finds none of memory-read, person-context, corpus, hospitality-read, graph-read, mcp:context, one `unauthorized-egress-class` row; a context-only client gets bytes identical to a nonexistent name, no WWW-Authenticate, two `unauthorized-toolset` rows. Caveat: see "Spec contradiction" above; the precondition is a graph-read holder at gate 4, not the scenario's context-only client.

### DoD 6, 7, 8, 9 — NOT closed: TP-05-04, TP-05-05, scenario regression, broader e2e

`tests/e2e/mcp/mcp_graph_e2e_test.go` (TP-05-04 `TestE2E_MCP_GraphReadFullSession_TP_05_04`, TP-05-05 `TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05`) is written and `go vet -tags e2e` clean, but it was NOT executed. Claim Source: not-run.

```
attempt 1: ./smackerel.sh remote-run test e2e   (snapshot f0c8c90f)
  ... PASS: BUG-031-004-SCN-001
  === BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
  Read from remote host 100.106.147.105: Operation timed out
  client_loop: send disconnect: Broken pipe
  remote-e2e exit=255
attempt 2 (after 90s backoff) and 3 (after 240s):
  remote-run: PREFLIGHT FAIL: test port 45001 is already listening   (45002, 47001-47004, 47006 likewise)
  remote-run: PREFLIGHT FAIL: existing smackerel-test* resource(s) from another run (docker ps -a): smackerel-test-smackerel-ml-1 ... smackerel-test-searxng-1
  remote-run: preflight failed; nothing was started      remote-e2e exit=3
read-only inspection over ssh (no clean/down): 9 smackerel-test-* containers healthy, created 2027-01-01T08:23Z (host date 12:47Z), no go test / smackerel.sh runner process on the host; three probes 150 s apart showed the same state.
```
The SSH session dropped mid-run on attempt 1 (the lane never reached the MCP e2e package), and the test stack it used is still present with no runner. Cleaning it is forbidden for this agent (remote-run allowlist, shared host), so an operator must remove the `smackerel-test*` resources before e2e can be retried. The four DoD items stay `[ ]`. No regression is claimed or denied from e2e for this scope; integration shows no new failure (same two R-021 / R-022 failures as main).

### Open items (route, not fixed here)

- Operator: orphaned `smackerel-test*` stack on evo-x2 blocks `remote-run test e2e`; after cleanup rerun to close TP-05-04, TP-05-05, the scenario-regression item and observe the broader-suite item (which stays `[ ]` anyway on R-021, R-022, BUG-004-004, BUG-031-009).
- `bubbles.design` / `bubbles.analyst`: SCN-109-010 vs R-109-UX12/14 contradiction (above); decide whether the scenario should describe a graph-read holder denied at gate 4, or whether a deliberate step-up path naming `graph-read` is wanted (it would need a defined existence-safe rule).
- `bubbles.plan`: the Test Plan rows TP-05-04 and TP-05-05 in scopes.md are fused into one malformed table row (same defect as TP-04-04/05); the tests follow the DoD text and the separate intents. Also the Scope Table still reads "Not Started" for SCOPE-05 and the scope Status line, and `state.json` scope list entries for SCOPE-02..05 are status-owned by validate/workflow.
- A gate-4 challenge is carried on an HTTP 200 tool-error result (preserving the existing envelope shape); an MCP client that only reacts to a 403 insufficient_scope will not auto-step-up. Design owner to decide whether gate 4 should move to 403.
- Binding preflight: `repository-binding.sh preflight` needs `--session-control-file`, which this dispatch did not provide; the binding packet echo in the task was used as given.

## SCOPE-05 remote e2e closure run (2027-01-01, bubbles.test)

Claim Source: executed. Evo-x2 cleanup was owner-authorized (explicit directive, 2026-12). Before removal: no flock holders on /tmp/smackerel-0-test-*.lock, no smackerel.sh / go test runner process; only smackerel-test* resources were removed by explicit name (9 containers, 3 volumes smackerel-test-{nats,ollama,postgres}-data, network smackerel-test_default). smackerel-home-lab: 8 containers running+healthy before and after (started 2026-12-18T08:27Z, restarts unchanged, wrapper printed "live stack unchanged and healthy"). After removal and again after the run: 0 smackerel-test containers, 0 volumes, 0 networks.

Command: `./smackerel.sh remote-run test e2e` from clean main (snapshot 033f9f66), log /private/tmp/claude-501/s/199904697215/scratchpad/e2e-run.log (6163 lines).

```
--- PASS: TestE2E_MCP_GraphReadFullSession_TP_05_04 (0.02s)
--- PASS: TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05 (0.02s)
--- PASS: TestE2E_MCP_FoundationRegression_TP_01_08 (0.01s)   (4 subtests PASS)
--- PASS: TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06 / FullSessionEmitsNoServerInitiatedMessages_TP_01_07
--- PASS: TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07 / NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08 / MemoryReadRegression_TP_03_09
--- PASS: TestE2E_MCP_PersonContextFullSession_TP_04_04 / PersonContextRegression_TP_04_05
ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.205s
Shell E2E Test Results: Total 40, Passed 39, Failed 1 (FAIL: test_timeout_process_cleanup.sh exit=1), Skipped 0
go test: 517 PASS lines, 33 SKIP, 0 "--- FAIL"; all tests/e2e packages ok
```

Attribution of the run's only failure: `FAIL: nested E2E did not start exactly one Go runner container` (log line 34) is the BUG-031-009 nested-runner failure already in the baseline above; the "Services did not become healthy within 8s" line is the expected negative path of the stopped-postgres test, followed by `PASS: SCN-002-BUG-002-001`. No spec-109-caused failure. The /digest 'never_run' and TestSynthesisAPI_* failures from the earlier baseline did not recur in this run. CLI exit was 1 from the BUG-031-009 lane only.

DoD disposition: TP-05-04, TP-05-05 and the scenario-specific regression item are ticked on the passes above. "Broader E2E regression suite passes" stays `[ ]`: `./smackerel.sh test e2e` still exits non-zero on the pre-existing BUG-031-009 failure (and R-021/R-022 on integration).

## Evidence supplements (2027-01-01, bubbles.implement): items whose raw output was not yet recorded

### SCOPE-02 discovery path reads only the per-request credential (grep + test)

**Phase:** implement · **Claim Source:** executed
**Command:** `grep -nEi 'session|cache|sync|conn|initialize' internal/mcp/authz/authz.go` (the last five lines of the block are one ad hoc host-toolchain run of TestDiscoveryPath_ReadsOnlyThePerRequestCredential, not a repo lane)

```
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
The single match of the first grep is the doc comment that states the absence (line 10 of the range, "no session, no connection, no cache"); the second grep over non-comment lines has no match.

### SCOPE-03 docs-visible statement for Scope 07 (spec 095 first live consumer)

**Phase:** implement · **Claim Source:** executed
**Command:** `grep -n "first live consumer" docs/Architecture.md`

```
$ grep -n "first live consumer" docs/Architecture.md
98:**Spec 095 exposure.** MCP is spec 095's **first live consumer**: `smackerel_recall` is served by the spec-095 `routing.Executor`. F-095-E2E-LIVE is discharged for the MCP path only, and no document claims spec 095 is generally proven live.
grep exit=0
```

## SCOPE-05 closure and SCOPE-07 execution evidence (2027-01-01, bubbles.implement)

All lanes below ran through `./smackerel.sh remote-run` on the shared build host (no stack was started on the Air); the wrapper reported the live stack unchanged and healthy after each run. The remote snapshot is the working tree at launch time (uncommitted edits included).

### TP-05-06 integration, remote host (gate-2 ledger rows carry denial_reason)

**Phase:** implement · **Claim Source:** executed
**Command:** `./smackerel.sh remote-run test integration   (snapshot 7087c20c)`

```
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
remote-run exit of CLI: 1   (lane exit from the two failures already present on main above)
```
The change: `tests/integration/mcp_graph_toolset_test.go` gained `denialReasons()` (selects `denial_reason` into `*string`, so NULL is visible) and, in the gate-2 block of `TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03`, asserts both ledger rows carry a NON-NULL `denial_reason` equal to `unauthorized-toolset`. `internal/mcp/transport/transport.go:296-297` sets `DenialReason: dec.Token` on the `authz.MethodNotFound` path (read from source; unit assertions at `transport_test.go:327`, `person_test.go:56`, `memory_test.go:114`). No RED run: the behaviour pre-existed, so the gap was test coverage; the assertion fails on NULL or on a different token by construction. Both failures above are the pre-existing baseline failures recorded earlier in this report.

### TP-07-04 integration, remote host (documented-delivered == served, two-way)

**Phase:** implement · **Claim Source:** executed
**Command:** `./smackerel.sh remote-run test integration   (snapshot 07b28f1e)`

```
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
`tests/integration/mcp_docs_registry_test.go` builds the manifest from the production adapters (context, memory-read, person-context, graph-read), mints a credential holding every toolset name including `hospitality-read` and `memory-write` plus `mcp:data-corpus`, reads `tools/list` and `smackerel_server_context`, and compares with `internal/docs/mcpdocs.Parse(docs/API.md)` by two-way set equality. It refuses an empty served set.

### TP-07-05 and TP-07-06 e2e-api on the live stack + broader e2e suite, remote host

**Phase:** implement · **Claim Source:** executed
**Command:** `./smackerel.sh remote-run test e2e   (snapshot a39ff4fd)`

```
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
=========================================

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
```
Every shell test passed (Total 40, Passed 40, Failed 0) including `test_timeout_process_cleanup.sh`, the only failure of the previous closure run (BUG-031-009, next section). No `--- FAIL` line in the Go packages. The lane exited 0.

### BUG-031-009 root cause and fix (tests/e2e/test_timeout_process_cleanup.sh)

**Phase:** implement · **Claim Source:** executed
**Command:** `grep -n SMACKEREL_GO_TOOLING_IMAGE= smackerel.sh ; git log -1 e2e8cf55`

```
$ grep -n "SMACKEREL_GO_TOOLING_IMAGE=" smackerel.sh
10:SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
$ git log -1 --format="%h %s" e2e8cf55
e2e8cf55 R-DIR-07: single Go tooling image constant at golang 1.26.9, CI go-version 1.26
# BEFORE the fix (previous closure run, e2e-run.log lines 32-34):
=== BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
Nested E2E runner (pid 3660690) exited before starting a Go runner container
FAIL: nested E2E did not start exactly one Go runner container
# AFTER the fix (this run, e2e2.log lines 32-39):
=== BUG-031-009-SCN-001/002: interrupted Docker Go runner is reaped before teardown ===
Observed Go E2E runner container: 46d0320b2c8f
Observed nested runner log marker: === RUN   TestDrive
Interrupting nested Dockerized E2E runner pid 712799
Observed nested runner log marker: Running project-scoped test stack teardown (exit cleanup
PASS: BUG-031-009-SCN-001
PASS: BUG-031-009-SCN-002
PASS: BUG-031-004 timeout process cleanup regression
```
Root cause from facts: the test waited for a runner container with `--filter ancestor=golang:1.25.10-bookworm`, but commit e2e8cf55 (R-DIR-07) moved the single Go tooling image constant in `smackerel.sh` to `golang:1.26.9-bookworm`, so no container could ever match; the nested run then finished its Drive tests unobserved and the fast-fail branch reported "exited before starting a Go runner container". Fix (test only): the test now READS `SMACKEREL_GO_TOOLING_IMAGE` from `smackerel.sh` (hard failure when unreadable, no fallback) for the ancestor filter and for the canary image. No assertion was weakened or skipped: exactly one runner container is still required, it must be reaped before teardown, and the nonmatching canary must survive. Product code (the reaper is label-based) is unchanged. The BUG-031-009 packet (status `done`) is not edited; its `bug.md` step 2 still names the old tag as history.

### Unit lane (official), Build Quality Gate, config generate

**Phase:** implement · **Claim Source:** executed
**Command:** `./smackerel.sh remote-run test unit ; remote-run check ; remote-run lint ; remote-run format --check ; ./smackerel.sh config generate`

```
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

### Scope 07 unit tests, verbose, with RED mutation proof

**Phase:** implement · **Claim Source:** executed
**Command:** `host toolchain, ad hoc and NOT a repo lane (the repo-lane run of the same tests is the last section of this report): go test -count=1 -v ./internal/config ./cmd/core ./internal/docs/...`

```
=== RUN   TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
=== RUN   TestMCPKnowledgeServerFlag_Adversarial_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_Adversarial_TP_07_01 (0.00s)
=== RUN   TestMCPSST_LiveFiles
--- PASS: TestMCPSST_LiveFiles (0.02s)
=== RUN   TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused
--- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/config	0.555s
=== RUN   TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05
--- PASS: TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05 (0.00s)
=== RUN   TestResolveMCPSettings_FailLoudNoDefault
--- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
=== RUN   TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP
--- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
PASS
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
PASS
ok  	github.com/smackerel/smackerel/internal/docs	0.348s
=== RUN   TestParse_RealAPIDoc
--- PASS: TestParse_RealAPIDoc (0.00s)
=== RUN   TestParse_Adversarial
--- PASS: TestParse_Adversarial (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/docs/mcpdocs	0.317s
# RED (adversarial mutation: config/feature-flags.next.yaml mcpKnowledgeServer flipped true -> false, then restored byte-for-byte):
--- FAIL: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
    mcp_flag_bundle_contract_test.go:98: real config violates the spec 109 flag contract: "mcpKnowledgeServer" must be default-ON in exactly one train ("next"); ON in []
FAIL	github.com/smackerel/smackerel/internal/config	0.304s
2027/01/01 21:54:36 INFO mcp knowledge server not mounted env_var=SMACKEREL_MCP_KNOWLEDGE_SERVER enabled=false
--- FAIL: TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05 (0.00s)
    wiring_mcp_flag_bundle_test.go:68: train next (mcpKnowledgeServer=false): /mcp = 404, want 200; body=404 page not found
```

### Scope 07 documentation anchors (grep -nF per §15 row)

**Phase:** implement · **Claim Source:** executed
**Command:** `grep -nF <anchor> <file>` for every anchor asserted by `internal/docs/mcp_docs_contract_test.go`

```
docs/smackerel.md            §17.1 confidence-signal tie                        -> 2495:| **Confidence signals (MCP path)** | On the MCP read surface (§17.2, spec 109) the same mechanism is expressed as structured provenance an exter
docs/smackerel.md            §17.1 names the StrategySelection fields           -> 2495:| **Confidence signals (MCP path)** | On the MCP read surface (§17.2, spec 109) the same mechanism is expressed as structured provenance an exter
docs/smackerel.md            §17.2 MCP boundary                                 -> 2631:#### MCP boundary (spec 109)
docs/smackerel.md            §17.2 D2 rationale                                 -> 2635:- **D2, injection containment.** Everywhere else, "content is data, not instructions" is enforced by Smackerel's own system prompt, which wraps r
docs/smackerel.md            §17.2 D3 rule                                      -> 2636:- **D3, no token passthrough.** MCP owns its credential. `/mcp` accepts only a token issued for the MCP audience (`mcp.audience`, verified by pos
docs/smackerel.md            §21 MCP row                                        -> 2975:| MCP server (read surface for external agents) | ✅ read-only, local-inference default, no raw content | ✅ | not assessed | not assessed | not as
docs/smackerel.md            §21 parity record                                  -> 2977:**MCP row (spec 109).** Fabric.so already ships MCP (§21.1), so Smackerel's MCP server is a **parity** move. The differentiation is D1 plus D2: l
docs/smackerel.md            §22 sibling capability                             -> 3065:**Sibling integration capability: MCP (spec 109).** The MCP knowledge server is **not** a connector and is not counted in the inventory above. Co
docs/API.md                  API /mcp section                                   -> 492:## MCP Knowledge Server (`/mcp`, spec 109)
docs/API.md                  API availability section                           -> 546:### MCP toolset availability
docs/API.md                  API projection contract                            -> 522:### Projection Contract
docs/API.md                  API failure table                                  -> 528:### Failure semantics
docs/API.md                  API scope challenge                                -> 542:### Scope-challenge behavior
docs/Operations.md           Operations MCP runbook                             -> 5825:## MCP Knowledge Server Operations (Spec 109)
docs/Operations.md           Operations ledger reading                          -> 5847:Every `/mcp` invocation appends one row to `mcp_audit_ledger` (append-only). Columns: `ts`, `client_id`, `toolset`, `tool`, `outcome`, `egress_cl
docs/Architecture.md         Architecture placement                             -> 84:## MCP Capability Layer (spec 109)
docs/Architecture.md         Architecture records the spec 095 exposure         -> 98:**Spec 095 exposure.** MCP is spec 095's **first live consumer**: `smackerel_recall` is served by the spec-095 `routing.Executor`. F-095-E2E-LIVE i
docs/INVESTOR_OVERVIEW.md    investor local-first narrative                     -> 231:**MCP (spec 109).** Smackerel now ships a read-only Model Context Protocol server, so an assistant the operator already trusts can read the knowle
docs/Product-Principles.md   alignment note                                     -> 221:## Spec 109 (MCP Knowledge Server) — Principle Alignment
docs/Product-Principles.md   alignment cites P8                                 -> 232:| **Principle 8 — Trust Through Transparency** | Every projection carries retrieval provenance and a `trace_token`; no capability is advertised th
docs/Product-Principles.md   alignment cites P11                                -> 234:| **Principle 11 — Local-First Data Ownership** | Local inference is the default egress class; remote inference is an explicit, per-client, audite
docs/releases/next/features.md release packet entry                               -> 125:### MCP Knowledge Server (spec 109): delivery state
docs/releases/next/features.md release packet flag name                           -> 131:| Feature flag | `mcpKnowledgeServer` (`config/feature-flags.next.yaml`: `true`; `config/feature-flags.mvp.yaml`: `false`) |
docs/API.md                  x                                                  -> 546:### MCP toolset availability
# flag bundles and release-train record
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
11-  ],
--
509:      "summary": "GAP-CLOSURE RUN. Two verified gaps closed, additively. GAP 1 - NO MCP TOOL NAMES EXISTED. The packet named toolsets (context, me
```

### Scope 07 verification greps: Principle 11, enforcement block, spec.md section 16

**Phase:** implement · **Claim Source:** executed
**Command:** `grep` over docs/Product-Principles.md, .github/instructions/product-principles.instructions.md and specs/109-mcp-knowledge-server/spec.md (section 16 rows 1412-1450)

```
$ grep -n "^## Principle 11\|Status\*\*: Ratified 2026-07-29\|^## Surfacing Process\|^## Principle 10" docs/Product-Principles.md
166:## Principle 10 — QF Companion Boundary (NON-NEGOTIABLE Cross-Product Surface)
185:## Principle 11 — Local-First Data Ownership
187:**Status**: Ratified 2026-07-29 (owner-delegated; recorded via spec 109 §18 decision 7)
240:## Surfacing Process (How This File Got Built)
$ grep -n "^### Principle 11" .github/instructions/product-principles.instructions.md
189:### Principle 11 — Local-First Data Ownership
$ grep -rniE "verified local|verifies local|enforces local|guaranteed local|locally verified|attests? local|guarantees local" internal/ ml/ web/ docs/ (excluding docs/archive)
(no output)
$ sed -n "/^### Principle 11/,/^### Principle 12\|^## /p" .github/instructions/product-principles.instructions.md | grep -n "BLOCKING\|grep -" 
6:# 1. FALSE-CLAIM DEFECT — copy asserting VERIFIED/ENFORCED client-side locality (BLOCKING).
9:grep -rniE 'verified local|verifies local|enforces local|guaranteed local|locally verified|attests? local|guarantees local' internal/ ml/ web/ docs/
11:# 2. CLOUD/REMOTE PROCESSING DEFAULT in the SST config (BLOCKING).
14:grep -rniE '^[[:space:]]*(provider|routing|inference_mode)[[:space:]]*:[[:space:]]*["'"'"']?(cloud|remote|openai|anthropic)' config/*.yaml
16:# 3. REMOTE-EGRESS GRANT WITHOUT AN AUDIT RECORD (BLOCKING).
21:# 4. EXIT GATED BEHIND AN ENTITLEMENT (BLOCKING) — export/delete/purge must stay unconditional.
28:| Copy MUST NOT claim Smackerel verifies, enforces, guarantees, or attests client-side inference locality; the only permitted claim shape is *"Smackerel never sends your knowledge anywhere; a clien
29:| Cloud/remote processing MUST NOT be the shipped default in the SST config or in code; local inference is the default and cloud is an opt-in helper | BLOCKING (enforced via grep in PR review + pre
30:| Any capability that lets an authorized external client read the corpus MUST default to local inference; remote inference MUST be an explicit, per-client, audited operator grant — never global, ne
31:| Every remote-egress path MUST emit an audit record naming the granted client | BLOCKING (enforced via grep in PR review + pre-push) |
32:| Corpus export, relocation, and deletion MUST remain unconditional; accumulated value MUST NOT become a switching barrier | BLOCKING (enforced via grep in PR review + pre-push) |
33:| A feature that requires a hosted service for core function MUST be rejected | BLOCKING (enforced via grep in PR review + pre-push) |
45:- [x] This file's "Status: advisory until ratified" markers are removed and replaced with "BLOCKING"
47:(Ratified 2026-06-03 by owner.) This file is now BLOCKING; the constitution remains the sole NON-NEGOTIABLE engineering authority on its own track.
$ grep -n "until it lands, this spec continues to cite only the ten" specs/109-mcp-knowledge-server/spec.md; echo "exit=$?"
exit=1 (1 = sentence absent)
$ grep -n "P11\|Principle 11\|Constitution C1\|engineering-track" specs/109-mcp-knowledge-server/spec.md | sed -n "1,12p"
14:| **P11 — Local-First Data Ownership** | The product-track carrier of the local-first claim, and the principle D1 and D2 exist to satisfy. Local inference is the default egress class for this exter
20:**Constitution C1 (Local-First)**, `docs/smackerel.md` §21.4 (UVP), and
29:**Two tracks, not one carrier.** **Principle 11** is the product-track carrier of the
30:local-first claim; **Constitution C1** remains in force as the **engineering-track**
```

### Scope 07 unit tests through the repo lane, verbose (./smackerel.sh remote-run test unit --go --go-run ... -v)

**Phase:** implement · **Claim Source:** executed
**Command:** `./smackerel.sh remote-run test unit --go --go-run 'MCPKnowledgeServerFlag|TestMCPSST|TP_07_05|TestResolveMCPSettings|TestMountMCP|TestMCPDocs|TestParse_' -v`

```
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=unit snapshot=f0296855bfcb2b97bf82739768e0cb7e8ad65190 live=smackerel-home-lab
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
=== RUN   TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
=== RUN   TestMCPKnowledgeServerFlag_Adversarial_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_Adversarial_TP_07_01 (0.00s)
=== RUN   TestMCPSST_LiveFiles
--- PASS: TestMCPSST_LiveFiles (0.07s)
=== RUN   TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused
--- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
ok  	github.com/smackerel/smackerel/internal/config	0.099s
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

### Open items after the 2027-01-01 implement run (routed, not fixed here)

- **Operator surface missing (blocks one Scope 07 DoD item).** No MCP client registry exists, `smackerel-core auth enroll|rotate` mints no MCP-audience credential (no `Audience` is passed in `cmd/core/cmd_auth.go`), and no command grants or revokes a toolset, the `corpus` data scope or `remote-inference`. OF-1, OF-2, OF-3 and OF-5 therefore have no runnable runbook. Route: `bubbles.plan` (a scope for the operator surface; it also owns `scopes.md` Test Plan wording), then `bubbles.implement`. `docs/Operations.md` states the gap and warns not to grant `remote-inference`.
- **Flag bundles do not drive the runtime switch.** `config/feature-flags.next.yaml` (true) and `.mvp.yaml` (false) record train intent and are contract-tested, but nothing projects a bundle into SST `mcp.knowledge_server` (false in `config/smackerel.yaml`, true only in `environments.test`). TP-07-05 is therefore proven as: real resolver + real mount fed each train's bundle value (unit, both halves), plus the live stack matching the `next` value (e2e). A deploy adapter that selects the train bundle is owned by `bubbles.design` / `bubbles.devops`. Route, not built here.
- **`scopes.md` TP-05-06 row is stale.** Its text says "no existing test asserts the denial_reason column"; that is now false. Planning-owned wording: route to `bubbles.plan`.
- **Top-level `status` ("in_progress") vs `certification.status` ("specs_hardened")** is the one remaining artifact-lint failure; `certification.*` and `scopes[]` status are `bubbles.validate`-owned and untouched.
- **Pre-existing, unrelated failures** seen on this host in the integration lane (`TestSelfHostedDoesNotHardcodeModels`, `TestSynthesisBackfill_RepublishesStuckPendingArtifacts`) fail identically on the baseline without spec 109; they do not gate the e2e DoD items.
- **BUG-031-009** (status `done`) regressed for an unrelated reason (a stale hardcoded `golang:1.25.10-bookworm` in the test after the tooling image moved to 1.26.9). Fixed in the test (see "BUG-031-009 root cause and fix"); the bug packet itself was not edited.

### Final static gates on the committed tree (2027-01-01)

**Phase:** implement · **Claim Source:** executed
**Command:** `./smackerel.sh remote-run check ; ./smackerel.sh remote-run lint ; ./smackerel.sh remote-run format --check`

```
remote-run: args=check
Config is in sync with SST
env_file drift guard: OK
scenario-lint: OK
== remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
remote-run: args=lint
Web validation passed
== remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
remote-run: args=format --check
78 files already formatted
== remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
```

## Spec 109 Scope 09 and Scope 08 execution evidence (bubbles.implement)

**Phase:** implement. **Claim Source:** executed unless a block says otherwise. Commits: Scope 09 `56526583`, Scope 08 `ff8b25df`, TP-08-09 transport tightening `b2954671`. Unit/check/lint/format: `./smackerel.sh remote-run` (the Air has no docker). Integration and e2e: `./smackerel.sh remote-run test integration|test e2e` only, against the committed tree; the live stack was reported unchanged and healthy after every run. Nothing was cleaned, downed or deployed on the shared host.

### Scope 08 DoD: MCP client registry exists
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

### Scope 08 DoD: Authorizer resolves grants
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

### Scope 08 DoD: Operator command mints an MCP-audience credential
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

### Scope 08 DoD: SST key `mcp.credential_ttl_hours` exists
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

### Scope 08 DoD left open: `./smackerel.sh mcp` passthrough exist
The engine behind the command (`internal/mcp/registry/opcli`, wrapped by `cmd/core/cmd_mcp.go`) is executed by unit, integration and e2e tests and its exit codes 0/1/2/3 are proven there. The `./smackerel.sh mcp` shell passthrough itself has only been syntax-checked (`bash -n smackerel.sh`); it needs docker and a running core container, which the Air does not have and `remote-run` does not allow (`mcp` is not on its allow-list). No run of the wrapper was observed, so the item stays open.

### Scope 08 DoD: Operator grant/revoke surface covers toolsets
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

### Scope 08 DoD: Operator effective-toolset view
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

### Scope 08 DoD: `transport.initialize` takes the credential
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

### Scope 08 DoD: `auth.FirstPartyAudienceAllowed` is applied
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

### Scope 08 DoD: `TP-08-01` through `TP-08-05` pass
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

### Scope 08 DoD: `TP-08-06` e2e-api test passes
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

### Scope 08 DoD: `TP-08-07` regression e2e-api test passes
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

### Scope 08 DoD: `TP-08-08` unit test passes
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

### Scope 08 DoD: `TP-08-09` integration test passes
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

### Scope 08 DoD: `TP-08-10` integration test passes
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

### Scope 08 DoD: Scenario-specific E2E regression tests for EVERY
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

### Scope 08 DoD: Broader E2E regression suite passes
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

### Scope 08 DoD: Consumer Impact Sweep complete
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

### Scope 08 DoD left open: Shared Infrastructure Impact Sweep complete
The plan asked the Scope 01-05 canaries to be green UNCHANGED before the broad rerun. That was not possible: the claims model and the registry model cannot coexist in `authz`, so fixtures moved to the registry in the same change. Canary ASSERTIONS are unchanged (only credential construction moved, `mcptest.Mint` to `credFor`/`h.mint`/`MintClient`) and all pass, but the literal precondition was not met. Rollback path: revert gate 1b (restore the claims-borne `buildCredential`), the two `FirstPartyAudienceAllowed` call sites and migration 069 together; the tables are additive.

### Scope 08 DoD: Change Boundary respected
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

### Scope 08 DoD left open: `docs/Operations.md` carries the OF-1
The runbook is written (`#### OF-1` .. `#### OF-5`, `#### Grant or revoke remote-inference`, the corpus step, the counter-parity query). Executed through the engine against a real database: register, issue, grant/revoke toolset, remote-inference unconfirmed (exit 3), wrong confirmation, confirmed grant, revoke grant, client revoke, counter-parity SQL. NOT executed: `data-scope corpus`, `source add|remove`, `client list|show|effective` against a live stack, and none of the commands via the `./smackerel.sh mcp` wrapper. Output blocks in the runbook come from the command format strings, and the issue block from the captured integration output, not from a wrapper run, so the item stays open.

### Scope 08 DoD: Build Quality Gate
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

### Scope 09 DoD: internal/config/mcp_flag_bundle_contract_test.go` exists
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

### Scope 09 DoD: `TP-09-02` passes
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

### Scope 09 DoD: `TP-09-03` regression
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

### Scope 09 DoD: Scenario-specific E2E regression tests for EVERY new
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

### Scope 09 DoD: Broader E2E regression suite passes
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

### Scope 09 DoD: `docs/Operations.md` states that the `next` bundle is intent only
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

### Scope 09 DoD: Change Boundary respected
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

### Scope 09 DoD: Build Quality Gate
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


## bubbles.test independent pass (2027-01-02, scopes 01-05, 07, 08, 09; 06 untouched)

**Claim Source:** executed. Commit under test: `e2a4a9433b200dccdc044569ffe89410b6689c10` (clean `main`, equal to `origin/main`). Lanes ran sequentially through `./smackerel.sh remote-run` on evo-x2 (snapshot printed by the wrapper = `e2a4a943...`); every lane ended with `live stack unchanged and healthy`. No `certification.*` or `done` written; specs 114-118 untouched.

### Lane results (raw exit codes from the driver)

```
check exit=0
lint exit=0
format --check exit=0
test unit exit=0
test integration exit=1
test e2e exit=0
ALLDONE
```

| Lane | Command | Result |
|---|---|---|
| check | `remote-run check` | exit 0 |
| lint | `remote-run lint` | exit 0 |
| format | `remote-run format --check` | exit 0 |
| unit | `remote-run test unit` | exit 0; 163 Go packages `ok`, python `720 passed, 1 skipped, 2 deselected`, node `# pass 2 # fail 0` |
| integration | `remote-run test integration` | exit 1; `--- PASS` 2104, `--- FAIL` 2, `--- SKIP` 21 |
| e2e | `remote-run test e2e` | exit 0; `--- PASS` 496, `--- FAIL` 0, `--- SKIP` 33; `ok tests/e2e/mcp 2.353s` |

Failure attribution (integration): `TestSelfHostedDoesNotHardcodeModels` (R-021) and `TestSynthesisBackfill_RepublishesStuckPendingArtifacts` (R-022). Both also fail on the no-spec-109 baseline (`base-int.log`: `--- FAIL: TestSelfHostedDoesNotHardcodeModels`, `--- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts`); neither touches `internal/mcp`. Zero spec-109 failures. e2e is fully green on this commit (the BUG-031-009 e2e failure recorded in earlier passes did not reproduce).

Skips: none of the 21 integration or 33 e2e skips is a spec-109 test (`grep -- '--- SKIP'` filtered for mcp/memory/graph/person/operator returns only `TestGuestHost_Integration_GraphLinking` and two `TestE2E_GraphActivation_*`, which are unrelated graph-activation tests). One Go unit skip exists (`TestInitAssistantTracing_EnabledReachable_RealProvider`, SCOPE-09a tracer finding, spec 109 unrelated).

The remote unit lane is non-verbose and partly `(cached)`, so by-name unit proof came from a fresh, uncached local Go run of the spec-109-bearing packages (lightweight, no docker):
`go test -count=1 -v ./internal/mcp/... ./internal/mcpdomain/... ./internal/docs/... ./internal/config/... ./internal/auth/... ./internal/api/ ./cmd/core/` -> exit 0, 19 packages `ok`, 2308 `--- PASS`, 0 `--- FAIL`, 1 `--- SKIP` (the unrelated tracer test above).

### TP-to-test mapping (by test name in the logs; every test below printed `--- PASS`)

Unit = fresh local verbose run; int/e2e = the remote-run logs above.

| TP | Test(s) that ran and passed |
|---|---|
| 01-01 | `TestIssueToken_AudienceRoundTrip_TP_01_01` |
| 01-02 | `TestVerify_LegacyNoAudBearerRejected_TP_01_02` |
| 01-03 | `TestSessionNeverAuthenticates_TP_01_03`, `TestNoSessionStateInAuthPath_TP_01_03`, `TestLegacyBearerRejectedAtMCP_NoToolRuns` |
| 01-04 | `TestArtifactTypeIsClosed_TP_01_04` |
| 01-05 | `TestMapOutcome_FullTable_TP_01_05`, `TestNoCaptureAckOnAnyMCPSurface_TP_01_05`, `TestBannedScan_CauseCarveOut` |
| 01-06 | int `TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06` |
| 01-07 | e2e `TestE2E_MCP_FullSessionEmitsNoServerInitiatedMessages_TP_01_07` (2.01s) |
| 01-08 | e2e `TestE2E_MCP_FoundationRegression_TP_01_08` (4 subtests PASS) |
| 02-01 | `TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01` |
| 02-02 | `TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02` |
| 02-03 | `TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03` |
| 02-04 | int `TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04` |
| 02-05 | int `TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05` |
| 02-06 | e2e `TestE2E_MCP_DeterministicDiscoveryAndRegistryIsolation_TP_02_06` |
| 02-07 | `TestContextTools_WireNamesMatchInventory_TP_02_07` |
| 03-01 | `TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01` |
| 03-02 | `TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02` |
| 03-03..03-06, 03-10 | int `TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03`, `..InjectionPayloadNeverCrossesTheBoundary_TP_03_04`, `..RemoteWithoutGrantZeroRetrieveCalls_TP_03_05`, `..RemoteWithGrantOneRowCounterEqualsRows_TP_03_06`, `..ResourceLinksCarryNoPII_TP_03_10` |
| 03-07, 03-08, 03-09 | e2e `TestE2E_MCP_FallbackIsReportedErrorIsNotEmpty_TP_03_07`, `..NoRawContentAcrossToolsetsAndEgressClasses_TP_03_08`, `..MemoryReadRegression_TP_03_09` |
| 04-01, 04-02 | `TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01` / `TestPersonTypeIsClosed_TP_04_01`; `TestPersonContext_OptInOmittedAndCaseA_TP_04_02`, `TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02` |
| 04-03, 04-04, 04-05 | int `TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03`; e2e `TestE2E_MCP_PersonContextFullSession_TP_04_04`, `TestE2E_MCP_PersonContextRegression_TP_04_05` |
| 05-01, 05-02 | `TestGraphDescriptors_OptInNoDataScopeExplicitHints_TP_05_01`; `TestGraphGate2AndGate3DenialsCarryNoChallenge_TP_05_02`, `TestGraphGate4DenialCarriesOneScopeChallenge_TP_05_02`, `TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02` |
| 05-03, 05-06 | int `TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03` (its gate-2 block carries TP-05-06, as the plan states) |
| 05-04, 05-05 | e2e `TestE2E_MCP_GraphReadFullSession_TP_05_04`, `TestE2E_MCP_GraphStepUpChallengeRegression_TP_05_05` |
| 07-01 | `TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01`, `..Adversarial_TP_07_01` |
| 07-02 | `TestResolveMCPSettings_FailLoudNoDefault` (28 refusal cases; name carries no TP tag, see findings) |
| 07-03 | `TestMCPDocs_EverySection15AnchorPresent_TP_07_03`, `..Principle11PresentAndEnforced_TP_07_03`, `..Adversarial_TP_07_03` |
| 07-04 | int `TestMCPDocsEqualServedSet_TP_07_04` |
| 07-05, 07-06 | e2e `TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05`, `TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06`; unit `TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05` |
| 08-01 | `TestLifecycle_OnlyForwardTransitionsAreAdmitted_TP_08_01`, int `TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01` |
| 08-02 | `TestMint_AudienceJtiNoScopeTTL_AndLegacyTokenRejected_TP_08_02`, `TestMCPOperatorMintInput_FromSSTNoDefaults_TP_08_02` |
| 08-03 | int `TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09`; unit `TestRevokedClientIsRejectedOnNextRequest_TP_08_03`, `TestScopeClaimsAreNeverGrants_TP_08_03` |
| 08-04 | `TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04`, `TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04` |
| 08-05 | int `TestMCPRegistry_RemoteInferenceConfirmation_TP_08_05`; unit `TestGrantAdd_ConfirmationExitCodes_TP_08_05`, `TestRecordOperator_PrefixValidatedAndCountersUntouched_TP_08_05` |
| 08-06, 08-07 | e2e `TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06`, `TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07` |
| 08-08 | `TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08`, `TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08`, `TestFirstPartyAudienceAllowed_ClosedPositiveSet_TP_08_08` |
| 08-09 | int `TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09`; unit `TestRegistryOutageIs503NoChallenge_AndNotActiveIsByteIdentical_TP_08_09`, `TestGate1b_NotActiveIsIndistinguishableFromBadToken_TP_08_09` |
| 08-10 | int `TestMCPRegistry_ShowOnceAndNoSecretAtRest_TP_08_10`; unit `TestIssue_ShowOnce_TokenNeverElsewhere_TP_08_10` |
| 09-01, 09-02 | `TestMCPFlagParity_LiveFiles_TP_09_01`, `TestMCPFlagParity_Adversarial_TP_09_02` |
| 09-03 | e2e `TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05` (same test, unchanged) |

Verdict: every Test Plan row TP-01..TP-05, TP-07..TP-09 maps to at least one test that ran and passed on this commit; no spec-109 test was skipped, tagged away, or `NOTRUN`.

### Anti-fabrication audit of the tests themselves

- Skip/only scan over `tests/e2e/mcp/*.go` and `tests/integration/mcp_*_test.go`: 0 matches for `Skip`/`.only(`; no silent early-return bodies in required e2e tests (only one bare `return` in a helper). `bash .github/bubbles/scripts/regression-quality-guard.sh` over those 16 files: `0 violation(s), 0 warning(s)`.
- Live-ness: the e2e package talks to `CORE_EXTERNAL_URL` over real HTTP and real Postgres (`newLive` fails loud if the env is unset; no mocks, no interceptors). TP-08-06 drives the operator engine (`opcli.Run`, the code behind `./smackerel.sh mcp`) in-process against the stack's Postgres, not the shell wrapper; the file header says so.
- Integration tests use `httptest` only as the request carrier into the real `transport.Server` over a real migrated Postgres pool; the only wrapper is `spyExecutor`, which delegates to the real `routing.Executor` and merely counts `Retrieve` calls (required by TP-03-05). No service is stubbed.
- Hardcoded values: the SST-resolution and flag tests assert on resolver output for varied inputs (28 fail-loud cases), not on copied literals; TP-02-05 and TP-04-03 assert output varies with seeded data.
- Negative controls executed (production file mutated, then restored byte-for-byte; `git status` clean afterwards):
  1. `authz.go:211` `parsed.Audience != v.audience` -> `== "legacy"`: `--- FAIL: TestVerify_LegacyNoAudBearerRejected_TP_01_02`, `FAIL internal/mcp/authz`.
  2. Added `Extra map[string]any` to `projection.Artifact`: `--- FAIL: TestArtifactTypeIsClosed_TP_01_04` and `--- FAIL: TestMarshal_NeverEmitsRawContentKey_AndDetectorFires`.
  Both tests can fail and fail for the designed reason.

### Defects found

None in spec-109 code or tests; no test was weakened or edited. Traceability nits (no code change made): `TestResolveMCPSettings_FailLoudNoDefault` (TP-07-02) and the TP-09-03 reuse of the TP-07-05 test carry no TP id in their names; TP-05-06 has no test of its own (the plan already says it is carried by the TP-05-03 test).

### Scope 08 open DoD items (left `[ ]`)

- `./smackerel.sh mcp` passthrough: the wrapper does `require_docker` then `docker compose exec smackerel-core smackerel-core mcp "$@"`. `remote-run` refuses `mcp` (allowlist), and the Air has no docker. Running the bare binary locally fails loud on missing config (`smackerel mcp: config load: missing required configuration: DATABASE_URL, ...`, exit 1), so it proves nothing about exit codes 0/1/2/3. Exit-code behaviour is covered at engine level (`TestGrantAdd_ConfirmationExitCodes_TP_08_05`, rc 1 and 3 asserted in TP-08-06), but the passthrough itself stays unproven.
- Command to run on a host with docker and a running dev stack (`./smackerel.sh up` already done): `./smackerel.sh mcp client register --name demo --locality remote-inference; ./smackerel.sh mcp client issue <client_id>; ./smackerel.sh mcp grant add <client_id> toolset person-context; ./smackerel.sh mcp grant add <client_id> egress-class remote-inference` (expect exit 3), repeat with `--confirm-client-id <client_id>` (exit 0), `./smackerel.sh mcp client revoke <client_id> --reason demo`, and capture each real output for the `docs/Operations.md` runbook item.
- Shared Infrastructure Impact Sweep: cannot be ticked. The existing Uncertainty Declaration stands: the canaries could not stay unchanged because the claims and registry models cannot coexist in `authz`, so the "unchanged canaries" clause is false as written.
- `docs/Operations.md` runbook "every command executed": depends on the wrapper item above.


---

## bubbles.test closure run for routed items (2027-01-02, HEAD 012419a4)

**Claim Source:** executed. Unit tests ran on the Air with `GOPROXY=off go test -count=1 -v` (no stack, no container). Integration ran only through `./smackerel.sh remote-run test integration --go-run ...` on the shared build host against snapshot `012419a42c87cb2ace365cf484ed8bb2263b1f3c` (clean tree at HEAD), log `/private/tmp/claude-501/s/199904697215/scratchpad/int-s04-s08.log`. Nothing was cleaned, downed or deployed on the host beyond the wrapper's own teardown of the disposable `smackerel-test` project; the wrapper reported "live stack unchanged and healthy".

Guard baseline before this run: `traceability-guard.sh` RESULT: FAILED (6 failures); `state-transition-guard.sh` 26 failures (logs `/private/tmp/claude-501/s/199904697215/scratchpad/trace-before.txt`, `/private/tmp/claude-501/s/199904697215/scratchpad/stg-before.txt`).

### Scope 02 evidence: internal/mcp/capability/context_test.go

```text
$ go test -count=1 -v -run 'TestContextTools_|TestContextManifest_|TestServerContext_|TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03' ./internal/mcp/capability
=== RUN   TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01
--- PASS: TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01 (0.00s)
=== RUN   TestContextTools_HonestEmptyAndFailureStates
--- PASS: TestContextTools_HonestEmptyAndFailureStates (0.00s)
=== RUN   TestContextManifest_UnwiredSourceIsNotReadyNotFabricated
--- PASS: TestContextManifest_UnwiredSourceIsNotReadyNotFabricated (0.00s)
=== RUN   TestContextManifest_NoDefaultsRefusals
--- PASS: TestContextManifest_NoDefaultsRefusals (0.00s)
=== RUN   TestServerContext_IsPerCredentialStateNotAConstant
--- PASS: TestServerContext_IsPerCredentialStateNotAConstant (0.00s)
=== RUN   TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03
--- PASS: TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03 (0.00s)
=== RUN   TestContextTools_WireNamesMatchInventory_TP_02_07
--- PASS: TestContextTools_WireNamesMatchInventory_TP_02_07 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.397s
```

### Scope 04 evidence: internal/mcp/authz/person_authz_test.go and internal/mcp/authz/registry_gate_test.go (Scope 08)

```text
$ go test -count=1 -v -run 'TestPersonContext_OptInOmittedAndCaseA_TP_04_02|TestGate1b_|TestScopeClaimsAreNeverGrants_TP_08_03|TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04|TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04' ./internal/mcp/authz
=== RUN   TestPersonContext_OptInOmittedAndCaseA_TP_04_02
--- PASS: TestPersonContext_OptInOmittedAndCaseA_TP_04_02 (0.00s)
=== RUN   TestGate1b_NotActiveIsIndistinguishableFromBadToken_TP_08_09
--- PASS: TestGate1b_NotActiveIsIndistinguishableFromBadToken_TP_08_09 (0.00s)
=== RUN   TestGate1b_RegistryFailureIsUnavailableNotUnauthorized_TP_08_09
--- PASS: TestGate1b_RegistryFailureIsUnavailableNotUnauthorized_TP_08_09 (0.00s)
=== RUN   TestScopeClaimsAreNeverGrants_TP_08_03
--- PASS: TestScopeClaimsAreNeverGrants_TP_08_03 (0.00s)
=== RUN   TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04
--- PASS: TestEffectiveMatchesListAndAuthorizeForEveryGrantCombination_TP_08_04 (0.00s)
=== RUN   TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04
--- PASS: TestEffective_MemoryReadWithoutCorpusIsInertWithOperatorReason_TP_08_04 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.371s
```

### Scope 04 evidence: tests/integration/mcp_person_toolset_test.go, and Scope 08 evidence: tests/integration/mcp_registry_operator_test.go (remote host)

```text
$ ./smackerel.sh remote-run test integration --go-run 'TestMCPPerson|TestMCPRegistry'
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=012419a42c87cb2ace365cf484ed8bb2263b1f3c live=smackerel-home-lab
remote-run: args=test integration --go-run TestMCPPerson|TestMCPRegistry
== remote-run: live stack 'smackerel-home-lab' before ==
== remote-run: preflight (disposable test stack) ==
config-validate: /root/smackerel-dev/main-ops/config/generated/test.env.tmp.82296 OK
preflight OK: project=smackerel-test ports: 45001 45002 47001 47002 47003 47004 47005 47006
== remote-run: ./smackerel.sh test integration --go-run TestMCPPerson|TestMCPRegistry ==
(Reading database ... 25%
(Reading database ... 30%
(Reading database ... 35%
(Reading database ... 40%
(Reading database ... 45%
(Reading database ... 50%
(Reading database ... 55%
(Reading database ... 60%
(Reading database ... 65%
(Reading database ... 70%
(Reading database ... 75%
(Reading database ... 80%
(Reading database ... 85%
(Reading database ... 90%
(Reading database ... 95%
(Reading database ... 100%
(Reading database ... 15625 files and directories currently installed.)
Downloading rpds_py-2026.12.2-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.whl (370 kB)
Downloading starlette-1.11.2-py3-none-any.whl (81 kB)
Downloading typing_extensions-4.16.0-py3-none-any.whl (45 kB)
Downloading typing_inspection-0.4.5-py3-none-any.whl (14 kB)
 Container smackerel-test-smackerel-core-1 Removed 
 Container smackerel-test-postgres-1 Stopping 
 Container smackerel-test-postgres-1 Stopped 
 Container smackerel-test-postgres-1 Removing 
 Container smackerel-test-postgres-1 Removed 
 Container smackerel-test-intent-compiler-provider-1 Stopped 
 Container smackerel-test-intent-compiler-provider-1 Removing 
 Container smackerel-test-intent-compiler-provider-1 Removed 
 Container smackerel-test-smackerel-ml-1 Stopped 
 Container smackerel-test-smackerel-ml-1 Removing 
 Container smackerel-test-smackerel-ml-1 Removed 
 Container smackerel-test-nats-1 Stopping 
```

(Lines elided between the blocks are the image build and the other packages' `[no tests to run]` results; the full log is the file named above. The five tests, `TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03` and four `TestMCPRegistry_*` tests, all printed `--- PASS`; the focused selector means the lane's full-run acceptance gate was not enforced, as the lane's own NOTICE says.)

### TP-08-11 canary suite, run in isolation (Scope 01-05 canaries)

Run on its own, before any broad rerun, with only the canary tests selected: TP-01-02 (legacy bearer rejected), Case A byte-identity for Scope 03 (`TP_03_02`) and Scope 04 (`TP_04_02`, authz and transport), gate order, and the step-up challenge (`TP_05_02`). Assertions are the committed ones; no test file was edited in this run.

```text
$ git rev-parse HEAD
012419a42c87cb2ace365cf484ed8bb2263b1f3c
$ go test -count=1 -v -run 'TestVerify_LegacyNoAudBearerRejected_TP_01_02|TestAuthorize_GateOrder|TestPersonContext_OptInOmittedAndCaseA_TP_04_02|TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02|TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02|TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02' ./internal/mcp/authz ./internal/mcp/transport
--- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
--- PASS: TestAuthorize_GateOrder (0.00s)
--- PASS: TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02 (0.00s)
--- PASS: TestIntersection_CorpusScopeDenialIsCaseA_TP_03_02 (0.00s)
--- PASS: TestPersonContext_OptInOmittedAndCaseA_TP_04_02 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/authz	0.406s
--- PASS: TestPersonContext_UngrantedIsCaseAByteIdentical_TP_04_02 (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.403s
```

Adversarial relevance: the same canaries FAIL under the S01, S03 and S04 mutations in "RED -> GREEN Ordering Evidence" above, so they do discriminate; they are not passing vacuously.

### Scope 08 rollback verification (NOT exercised, item left open)

The repository has no migration down lane: `internal/db/migrations` holds forward-only files (`068_mcp_audit_ledger.sql`, `069_mcp_client_registry.sql`) and `smackerel.sh` exposes no migration-down or rollback command, so no real non-destructive rollback exercise exists in the repo's tooling and none was run. The documented rollback is to revert gate 1b (restore the claims-borne `buildCredential`), the two `FirstPartyAudienceAllowed` call sites and migration `069` together (the tables are additive). Exact command an operator would run to exercise it on a disposable checkout, then verify with the lanes: `git revert --no-commit <the Scope 08 implementation commits> && ./smackerel.sh remote-run test unit --go && ./smackerel.sh remote-run test integration`. The DoD item stays `[ ]`.

### Code Diff Evidence

**Claim Source:** executed. Commands below were run at HEAD `012419a4` from the repository root. The range starts at the parent of `5d656638` (SCOPE-01, the first spec 109 implementation commit) so that commit is included; 47 commits are in the range. The range is not exclusive to spec 109: it also contains other landed work (for example the `remote-run` wrapper, `tests/unit/cli/unit_lane_no_host_node_test.sh`, gateway/desk commits), so the totals are an upper bound for the spec 109 delta, not a per-spec attribution. Spec paths are excluded (`':(exclude)specs'`).

```text
$ git log --oneline 5d656638^..HEAD
012419a4 docs(109): make design package table match the tree, move Superseded section to end (G052)
9a489f0b plan(109): make scopes.md and the scenario manifest parse under the guards
8223bf5a validate(109): reconcile certification state, certify no scope Done, route findings
5acbd42b test(109): bubbles.test independent pass over scopes 01-05, 07-09
e2a4a943 docs(109): record Scope 09 and Scope 08 execution evidence
b2954671 test(mcp): drive the registry outage through the real transport in TP-08-09
ff8b25df feat(mcp): operator client registry, per-request grants and the mcp command
56526583 test(mcp): guard the flag-projection gap between release-train bundles and the SST
f387383e plan(109): ready Scope 08 from design section 10, add Scope 09 flag-parity guard
0ba4f6e4 design(109): decide Scope 08 registry, per-request grants, operator CLI and flag projection
1f5dce40 plan(109): add Scope 08 operator client/credential/grant surface, fix stale TP-05-06, record flag-projection decision
1366b1cb docs(109): close TP-05-06, broader e2e and scope 07 with inline evidence
fd6c9b3d docs(109): MCP documentation set, release packet state, and doc-vs-served tests
681bd8ee feat(109): mcpKnowledgeServer flag bundles, default-ON in next only
5618ee10 fix(e2e): read the Go tooling image from smackerel.sh in the runner-cleanup test
c97fbb3b test(109): assert denial_reason on the gate-2 ledger rows (TP-05-06)
4adbc9a8 docs(spec-109): plan SCN-109-010 gate-4 rewrite, add SCN-109-016, repair fused test rows
2f7bb8b1 docs(109): scope minimization in spec, gate-4 is the only step-up challenge
c9569015 docs(109): resolve F-109-SC05-A, step-up challenge is gate-4 only
9cb8b600 test(109): record SCOPE-05 remote e2e pass for TP-05-04/05
033f9f66 spec(109): scope 05 graph-read execution evidence - 6 of 10 DoD closed
f0c8c90f feat(mcp): add the graph-read toolset and scope-minimized step-up challenge (spec 109 scope 05)
b80b01d5 spec(109): scope 04 person-context execution evidence - 9 of 10 DoD closed
7a051ec8 feat(mcp): add the person-context toolset (spec 109 scope 04)
929cf709 fix(e2e): align synthesis tests with cadence-aware read model
b1e18f5d spec(109): remote-host integration and e2e evidence; close named TP items, file open-work R-021/R-022
af12edd1 fix(test): run the Node unit step in a pinned container, not host node
362bf796 spec(109): scope 03 execution evidence - 7 of 17 DoD closed, integration/e2e open
a292a8ca test(mcp): memory-read integration and e2e tests; fix float32 momentum fixture
aa31d651 feat(mcp): memory-read toolset over the routing executor (spec 109 scope 03)
559468b3 feat(routing): carry a source predicate and limit through the retrieval request
27b9f361 feat(devops): remote-run wrapper to build and test on the remote build host
5253d26b spec(109): scope 02 execution evidence - 8 of 12 DoD closed, integration/e2e open
f193c0cc feat(mcp): context toolset - three service-backed tools, per-request discovery state (spec 109 scope 02)
33782aca feat(mcp): SST keys for the context toolset tool timeout and active-topics bound (spec 109 scope 02)
bb594cfd spec(109): record blocked integration/e2e retry (network egress), DoD item stays open
5c88cc97 spec(109): close SCOPE-01 Build Quality Gate DoD (13/14)
d9533531 open-work: fix register lint defects (R-011 pipe escape, R-016-SUPERSEDED tombstone)
edf01958 open-work: close R-DIR-05 and R-DIR-06 (specs 114-118 design+plan complete)
6063625c R-DIR-08: close register row (both parts resolved)
a08ef98f R-DIR-08: exclude planning-only specs from scopes drift guard; ratchet 270->229
6f31031c R-DIR-08: correct muse-glimmer:30b /api/ps capture date citations
e3e243fc spec(117): OD-117-4 references Ozhiva spec 032 input controls (after v1)
65ea38e9 ml: transformers fixed pin 5.5.0 -> 5.10.0 to match live lock
0c2d9321 R-DIR-08: measured muse-glimmer:30b profile; ollama envelope 8G->20G
e7c83971 spec 109 SCOPE-01: record lint/format results and integration/e2e blocker (ML image pip network)
5d656638 spec 109 SCOPE-01: MCP foundation (aud-bound credential, authorizer, projection, refusal, audit ledger, /mcp transport)
$ git diff --name-status 5d656638^..HEAD -- . ':(exclude)specs' | awk '{print $1}' | sort | uniq -c
  92 A
  34 M
$ git diff --stat=140 5d656638^..HEAD -- . ':(exclude)specs'
 .smackerel.local.env.example                                          |  20 ++
 .specify/memory/open-work.md                                          |   8 +-
 cmd/core/cmd_mcp.go                                                   |  96 ++++++++
 cmd/core/cmd_mcp_test.go                                              | 121 ++++++++++
 cmd/core/main.go                                                      |  53 +++++
 cmd/core/mcp_registry_fake_test.go                                    |  73 +++++++
 cmd/core/wiring_mcp.go                                                | 296 +++++++++++++++++++++++++
 cmd/core/wiring_mcp_flag_bundle_test.go                               |  77 +++++++
 cmd/core/wiring_mcp_test.go                                           | 124 +++++++++++
 config/feature-flags.mvp.yaml                                         |   6 +
 config/feature-flags.next.yaml                                        |   6 +
 config/release-trains.yaml                                            |   3 +
 config/smackerel.yaml                                                 |  56 ++++-
 docs/API.md                                                           |  68 ++++++
 docs/Architecture.md                                                  |  20 ++
 docs/Development.md                                                   |  63 +++++-
 docs/INVESTOR_OVERVIEW.md                                             |   2 +
 docs/Operations.md                                                    | 136 ++++++++++++
 docs/Product-Principles.md                                            |  19 ++
 docs/releases/next/features.md                                        |  18 ++
 docs/smackerel.md                                                     |  14 ++
 internal/api/first_party_audience_test.go                             | 106 +++++++++
 internal/api/router.go                                                |   6 +
 internal/api/web_login.go                                             |   5 +
 internal/auth/audience_issue_test.go                                  |  58 +++++
 internal/auth/first_party_audience.go                                 |  27 +++
 internal/auth/first_party_audience_test.go                            |  27 +++
 internal/auth/issue.go                                                |  13 ++
 internal/auth/scopes.go                                               |   6 +-
 internal/auth/verify.go                                               |  15 ++
 internal/config/mcp_flag_bundle_contract_test.go                      | 409 ++++++++++++++++++++++++++++++++++
 internal/config/mcp_sst_default_free_contract_test.go                 | 177 +++++++++++++++
 internal/db/migrations/068_mcp_audit_ledger.sql                       |  61 ++++++
 internal/db/migrations/069_mcp_client_registry.sql                    | 127 +++++++++++
 internal/docs/mcp_docs_contract_test.go                               | 176 +++++++++++++++
 internal/docs/mcpdocs/mcpdocs.go                                      | 153 +++++++++++++
 internal/docs/mcpdocs/mcpdocs_test.go                                 |  53 +++++
 internal/mcp/audit/audit.go                                           | 169 ++++++++++++++
 internal/mcp/audit/audit_test.go                                      | 159 ++++++++++++++
 internal/mcp/authz/authz.go                                           | 472 +++++++++++++++++++++++++++++++++++++++
 internal/mcp/authz/authz_test.go                                      | 356 ++++++++++++++++++++++++++++++
 internal/mcp/authz/fake_registry_test.go                              |  63 ++++++
 internal/mcp/authz/graph_authz_test.go                                | 137 ++++++++++++
 internal/mcp/authz/memory_authz_test.go                               | 121 ++++++++++
 internal/mcp/authz/person_authz_test.go                               |  89 ++++++++
 internal/mcp/authz/registry_gate_test.go                              | 191 ++++++++++++++++
 internal/mcp/capability/capability.go                                 | 284 ++++++++++++++++++++++++
 internal/mcp/capability/capability_test.go                            |  77 +++++++
 internal/mcp/capability/context.go                                    | 289 ++++++++++++++++++++++++
 internal/mcp/capability/context_test.go                               | 350 +++++++++++++++++++++++++++++
 internal/mcp/capability/graph.go                                      | 261 ++++++++++++++++++++++
 internal/mcp/capability/graph_test.go                                 | 233 ++++++++++++++++++++
 internal/mcp/capability/memory.go                                     | 332 ++++++++++++++++++++++++++++
 internal/mcp/capability/memory_test.go                                | 218 ++++++++++++++++++
 internal/mcp/capability/person.go                                     | 127 +++++++++++
 internal/mcp/capability/person_test.go                                | 171 +++++++++++++++
 internal/mcp/doc.go                                                   |   5 +
 internal/mcp/importedge_test.go                                       |  91 ++++++++
 internal/mcp/mcptest/mcptest.go                                       | 160 ++++++++++++++
 internal/mcp/mcptest/memreg/memreg.go                                 | 114 ++++++++++
 internal/mcp/mcptest/pgreg/pgreg.go                                   | 101 +++++++++
 internal/mcp/projection/artifact.go                                   | 167 ++++++++++++++
 internal/mcp/projection/artifact_test.go                              | 270 +++++++++++++++++++++++
 internal/mcp/projection/graph.go                                      |  76 +++++++
 internal/mcp/projection/person.go                                     |  33 +++
 internal/mcp/projection/resource.go                                   | 119 ++++++++++
 internal/mcp/projection/resource_test.go                              | 100 +++++++++
 internal/mcp/refusal/outcome.go                                       |  44 ++++
 internal/mcp/refusal/refusal.go                                       | 177 +++++++++++++++
 internal/mcp/refusal/refusal_test.go                                  | 188 ++++++++++++++++
 internal/mcp/registry/lifecycle.go                                    |  74 +++++++
 internal/mcp/registry/lifecycle_test.go                               | 130 +++++++++++
 internal/mcp/registry/opcli/mint.go                                   |  70 ++++++
 internal/mcp/registry/opcli/opcli.go                                  | 741 ++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++
 internal/mcp/registry/opcli/opcli_test.go                             | 337 ++++++++++++++++++++++++++++
 internal/mcp/registry/registry.go                                     | 689 +++++++++++++++++++++++++++++++++++++++++++++++++++++++++
 internal/mcp/transport/context_test.go                                | 138 ++++++++++++
 internal/mcp/transport/graph_test.go                                  | 153 +++++++++++++
 internal/mcp/transport/memory_test.go                                 | 206 +++++++++++++++++
 internal/mcp/transport/person_test.go                                 |  87 ++++++++
 internal/mcp/transport/registry_test.go                               | 134 ++++++++++++
 internal/mcp/transport/transport.go                                   | 476 ++++++++++++++++++++++++++++++++++++++++
 internal/mcp/transport/transport_test.go                              | 442 +++++++++++++++++++++++++++++++++++++
 internal/mcpdomain/corpus.go                                          | 178 +++++++++++++++
 internal/mcpdomain/graph.go                                           | 208 ++++++++++++++++++
 internal/mcpdomain/graph_test.go                                      |  61 ++++++
 internal/mcpdomain/memory.go                                          | 153 +++++++++++++
 internal/mcpdomain/memory_test.go                                     | 287 ++++++++++++++++++++++++
 internal/mcpdomain/person.go                                          |  82 +++++++
 internal/mcpdomain/person_test.go                                     |  39 ++++
 internal/mcpdomain/sources.go                                         | 120 ++++++++++
 internal/metrics/mcp.go                                               |  70 ++++++
 internal/retrieval/routing/strategies/vaguerecall/vaguerecall.go      |  12 +-
 internal/retrieval/routing/strategies/vaguerecall/vaguerecall_test.go |  44 ++++
 internal/retrieval/routing/strategy.go                                |  26 +++
 internal/scopesdriftguard/scopes_drift_guard_test.go                  |  49 ++++-
 internal/topics/lifecycle.go                                          |  47 ++++
 ml/tests/test_build_surface_pins.py                                   |   6 +-
 scripts/commands/config.sh                                            |  54 +++++
 scripts/commands/remote-run.sh                                        | 312 ++++++++++++++++++++++++++
 scripts/commands/remote_run_test.sh                                   | 124 +++++++++++
 scripts/lib/node-tooling.sh                                           |  40 ++++
 smackerel.sh                                                          |  37 ++++
 tests/e2e/mcp/mcp_context_e2e_test.go                                 | 146 +++++++++++++
 tests/e2e/mcp/mcp_docs_flag_e2e_test.go                               | 161 ++++++++++++++
 tests/e2e/mcp/mcp_foundation_e2e_test.go                              | 283 ++++++++++++++++++++++++
 tests/e2e/mcp/mcp_graph_e2e_test.go                                   | 249 +++++++++++++++++++++
 tests/e2e/mcp/mcp_memory_e2e_test.go                                  | 300 +++++++++++++++++++++++++
 tests/e2e/mcp/mcp_operator_flows_e2e_test.go                          | 178 +++++++++++++++
 tests/e2e/mcp/mcp_person_e2e_test.go                                  | 230 +++++++++++++++++++
 tests/e2e/mcp/mcp_registry_e2e_test.go                                | 103 +++++++++
 tests/e2e/synthesis_api_e2e_test.go                                   |  13 +-
 tests/e2e/synthesis_restart_durability_e2e_test.sh                    |   9 +-
 tests/e2e/synthesis_state_matrix_e2e_test.sh                          |  18 +-
 tests/e2e/test_timeout_process_cleanup.sh                             |  18 +-
 tests/integration/mcp_audit_ledger_test.go                            | 128 +++++++++++
 tests/integration/mcp_context_toolset_test.go                         | 234 ++++++++++++++++++++
 tests/integration/mcp_docs_registry_test.go                           | 209 ++++++++++++++++++
 tests/integration/mcp_graph_toolset_test.go                           | 332 ++++++++++++++++++++++++++++
 tests/integration/mcp_memory_toolset_test.go                          | 406 ++++++++++++++++++++++++++++++++++
 tests/integration/mcp_person_toolset_test.go                          | 225 +++++++++++++++++++
 tests/integration/mcp_registry_fixture_test.go                        |  41 ++++
 tests/integration/mcp_registry_operator_test.go                       | 381 ++++++++++++++++++++++++++++++++
 tests/unit/cli/spec_077_playwright_config_fail_loud_test.sh           |  11 +-
 tests/unit/cli/unit_lane_no_host_node_test.sh                         |  66 ++++++
 tests/unit/web/bug_077_002_login_session_reuse_test.sh                |  11 +-
 126 files changed, 17776 insertions(+), 44 deletions(-)
```

## bubbles.audit final audit (2027-01-02, HEAD a87aa8c4, Scopes 01-05, 07, 08, 09; 06 Blocked)

**Phase:** audit. **Agent:** bubbles.audit. **Mode:** read-only on code and on state.json; this section is the only artifact written. **Profile:** `delivery-completion-v1` (resolver output below). **Certification:** none issued, none forged. `state.json` certification.* is unchanged and remains owned by bubbles.validate.

**Verdict: REWORK_REQUIRED.** No fabrication and no evidence-integrity violation was found. The code is materially sound on the security spine (audience allow-list both directions, per-request registry gate, closed projections, read-only tools, append-only ledger, SST). The delivery cannot ship because Scope 08 has four open DoD items, one HIGH data-egress finding (F-109-AUD-02) needs an owner decision, and certification preconditions fail mechanically (guard exit 1, 21 failures).

### Audit Evidence

Repository binding: the dispatch echo (sessionId wf109-20261216, decisionId rb:wf109-20261216:1, controlRevision 1) was accepted as stated. `repository-binding.sh validate-packet` could not be executed because no session-control file was supplied to this invocation (`preflight` refuses without `--session-control-file`). Recorded as F-109-AUD-17.

```
$ bash .github/bubbles/scripts/transition-contract-resolver.sh specs/109-mcp-knowledge-server
{"schemaVersion":"transition-contract/v1","workflowMode":"full-delivery","auditProfile":"delivery-completion-v1","statusCeiling":"done","targetStatus":"done","currentStatus":"in_progress","contractDigest":"sha256:e330ef85136370a1fa7e9edb5813cb5879a6554afcff98ba373ac48442c7ca93","targetRevision":"sha256:d5b7dbb50c38d45a91f78f43bd32b2701582b14d3a2273678daac77039ac17ca"}
$ bash .github/bubbles/scripts/state-transition-guard.sh specs/109-mcp-knowledge-server --target-status done --expect-workflow-mode full-delivery --expect-contract-digest sha256:e330ef85...
TRANSITION BLOCKED: 21 failure(s), 5 warning(s)
failedGateIds: [G057,G022,G082,G128,G090,G095]
failedChecks: [Check-4-scenario-states,Check-5-all-done]
blockingCode: DELIVERY_COMPLETION_FAILED
exitStatus: 1   verdict: FAIL
  (scenario states not receipt-derived; 8 scopes In Progress; 12 specialist phases absent from phase records incl. audit and validate; G082/G128 invalid cap authority; G090 retro convergence; G095 discovered-issue disposition; zero-duration executionHistory entries)
$ bash .github/bubbles/scripts/artifact-lint.sh specs/109-mcp-knowledge-server
Artifact lint PASSED.
```

Independent test verification (host, Air, `go test -count=1`):

```
ok  internal/mcp  internal/mcp/audit  internal/mcp/authz  internal/mcp/capability  internal/mcp/projection
ok  internal/mcp/refusal  internal/mcp/registry  internal/mcp/registry/opcli  internal/mcp/transport
ok  internal/mcpdomain  internal/auth  internal/auth/revocation  internal/auth/webcreds  internal/auth/webinvite
ok  internal/docs  internal/docs/mcpdocs  internal/config (31.8s)  cmd/core  internal/api
go vet ./internal/mcp/... ./internal/mcpdomain/... ./cmd/core/   (no output)
$ ./smackerel.sh remote-run check            -> CLI exit 0 ("scenario-lint: OK"), live stack unchanged and healthy
$ ./smackerel.sh remote-run lint             -> CLI exit 0 ("Web validation passed"), live stack unchanged and healthy
$ ./smackerel.sh remote-run format --check   -> "78 files already formatted", live stack unchanged and healthy
```

Matches report.md and state.json (unit, check, lint, format all green). Integration and e2e were NOT re-executed by this audit (shared host, heavy); their recorded outputs were not contradicted by anything observed and are spot-check item 1 below. Skip-marker scan over `internal/mcp`, `internal/mcpdomain`, `tests/integration/mcp_*`, `tests/e2e/mcp`, `cmd/core/*mcp*`, `internal/docs`: 0 matches. TODO/FIXME/HACK scan over production MCP code: 0 matches. Hardcoded port/URL/model-name scan over production MCP code: 0 matches.

Mutation spot-check (test honesty). Each mutation was applied through `go test -overlay` (no file in the repo was modified; `git status` clean afterwards):

| Mutation | Result |
|---|---|
| authz.go: skip positive audience equality | killed (`TestVerify_LegacyNoAudBearerRejected_TP_01_02`, `TestLegacyBearerRejectedAtMCP_NoToolRuns`) |
| first_party_audience.go: return true for every audience | killed (`TestFirstPartyAudienceAllowed_ClosedPositiveSet_TP_08_08`, `TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08`, `TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08`) |
| transport.go: registry outage answered 401 instead of 503 | killed (`TestRegistryOutageIs503NoChallenge_AndNotActiveIsByteIdentical_TP_08_09`) |
| authz.go: ignore required data scope at gate 2 | killed (4 tests) |
| authz.go: gate 4 always allows | killed (`TestAuthorize_GateOrder`, `TestStepUpChallenge_EmittedOnlyAtGate4_TP_05_02`) |
| transport.go: ignore audit write failure | killed (`TestAuditFailureWithholdsTheResponse`, `TestInitialize_WritesOneAuthorizedRow_TP_08_06`) |
| transport.go: write the attacker-supplied tool name to the ledger | killed (`TestMethodNotFound_ByteIdenticalAcrossCases`) |
| transport.go: step-up challenge text replaced | killed (`TestGraphGate4DenialCarriesOneScopeChallenge_TP_05_02`) |
| transport.go: remove `http.MaxBytesReader` | **SURVIVED** (F-109-AUD-06) |
| authz.go: drop the resolver-returned-different-client check | **SURVIVED** (F-109-AUD-14) |

### Checklist results

| Area | Result |
|---|---|
| Read-only server, no write tools | PASS. Every descriptor is `ReadOnly:true`; SELECT-only SQL in `internal/mcpdomain`; the manifest is explicit and hand-maintained; `internal/mcp/importedge_test.go` pins the package tree. |
| Existence non-disclosure | PASS with notes. Gates 2, 3 and a name in no manifest return identical JSON-RPC -32601 bytes with no challenge; a name outside the D5 inventory is never written to the ledger (tool NULL); the step-up challenge is emitted at gate 4 only. No timing oracle reachable without a validly signed token (registry is consulted only after signature and audience pass). See F-109-AUD-03 for the aggregate-count exposure, which is a scope question, not a denial-path oracle. |
| Audience-bound credential, both directions | PASS. `/mcp` requires `aud == mcp.audience` by positive equality; `FirstPartyAudienceAllowed` (closed set: empty, api-bearer, browser-session) is applied at the only two first-party `VerifyAndParse` sites (`internal/api/router.go:1059-1065`, `internal/api/web_login.go:224-229`); the `RequestAuthenticator` path already requires its own audience. `NewVerifier` refuses an empty audience and a nil resolver. |
| Per-request registry gate 1b, outage behaviour | PASS. No cache anywhere on the request path; `ErrRegistryUnavailable` maps to HTTP 503 with no challenge; unknown, revoked and wrong-jti are byte-identical to a bad signature. |
| Step-up scope minimization | PASS. Exactly one scope (`mcp:egress-remote-inference`), gate 4 only. |
| Closed projections, no raw content, no PII | PASS at the type level (`projection.Artifact`, `Person`, `Graph*` carry no map/any/raw fields; SELECT lists exclude content_raw, embedding, contact columns). The matching path is a separate matter: F-109-AUD-02. |
| Append-only audit ledger | PASS at the application and trigger level (writer exposes INSERT only; UPDATE, DELETE, TRUNCATE rejected by trigger; closed-vocabulary CHECKs; no DB defaults). Privilege-level enforcement absent: F-109-AUD-10. |
| SST / no defaults (mcp.* and config.sh) | PASS. All eight `mcp.*` keys are `required_value` in `scripts/commands/config.sh`, emitted with `${VAR:?}`, and `resolveMCPSettings` refuses absent, empty or malformed values; no code default found. `mcp.credential_ttl_hours=8760` is recorded as a PROPOSAL, not an owner-approved value (carried in state.json; owner decision still open). |
| Show-once token handling | PASS. The wire token goes to stdout only after `Credentialize` commits; it is never passed to slog; the registry stores jti plus a keyed hash; `structuredLogger` logs path, status and request id only. |
| SQL injection / parameterization | PASS. Every query in `internal/mcpdomain` and `internal/mcp/registry` is parameterized; the only string concatenation is the fixed `FOR UPDATE` suffix; LIKE input goes through `stringutil.EscapeLikePattern` with `ESCAPE '\'`. |
| Goroutine and context hygiene | PASS. No goroutines spawned; the tool timeout is applied per call. The timeout is cooperative (a handler that ignores ctx blocks the request), noted in F-109-AUD-07. |
| Repository conventions | PASS. Commands via `./smackerel.sh` only; `./smackerel.sh mcp` passthrough exists (execution of it is an open DoD item, F-109-AUD-01). |

### Findings

| ID | Severity | Location | Finding | Owner |
|---|---|---|---|---|
| F-109-AUD-01 | blocking | `scopes.md` Scope 08 lines 2339, 2621, 2623, 2641 | Scope 08 is not complete: 4 DoD items open (the `mcp client\|grant\|source` command and `./smackerel.sh mcp` passthrough never executed live, only `bash -n`; rollback path for the registry/allow-list change not verified, report.md "Scope 08 rollback verification (NOT exercised, item left open)"; Shared Infrastructure sweep clause false as written; `docs/Operations.md` OF-1..OF-5 commands not all executed with captured output). The open `-` entries also cover OF-1..OF-5 that Scope 07 transferred to Scope 08. | bubbles.implement (execute and capture), bubbles.devops (passthrough live run, rollback statement) |
| F-109-AUD-02 | high | `internal/mcpdomain/corpus.go:42-58` (`recallIDsSQL`) | `content_raw` participates in the match predicate (`content_raw ILIKE '%'\|\|$2\|\|'%'`, tsvector over `content_raw`) and in ORDER BY. A client holding `memory-read` + `corpus` can therefore recover raw content it is never allowed to receive, by substring probing: each `smackerel_recall` call returns a boolean-like signal (which artifacts match) for an arbitrary substring of content_raw. Spec D2 states that raw content never leaves (absolute). Neither spec.md nor design.md discusses this channel. The closed projection type protects the bytes, not the oracle. Bandwidth is bounded by `recall_limit` and call rate, which is unlimited (F-109-AUD-07), so a prompt-injected agent client is the realistic adversary. | bubbles.design (decide: restrict matching to title/summary/entities, or ratify and document the residual channel), then bubbles.implement and bubbles.test (adversarial regression: a substring present only in content_raw must not match) |
| F-109-AUD-03 | medium | `internal/mcp/capability/context.go` (`smackerel_daily_brief`, `smackerel_active_topics`); `internal/mcpdomain/person.go:personSQL`; `internal/mcpdomain/graph.go:topicSQL` | Derived and aggregate tools declare no corpus data scope and ignore the client's source allow-list. The daily brief is an LLM-synthesized digest of all sources, `active_topics` and `capture_count_30d` count across all sources, and `person_context.artifact_count` counts every artifact linked to the person. A client restricted to source S (or with no `corpus` grant) still learns derived facts about other sources. The spec's F-109-006 argument (post-filtering leaks existence through counts) is applied to artifacts but not to these aggregates. `docs/API.md` does not claim the allow-list covers them, so this is a scope gap, not a false claim. | bubbles.design / bubbles.analyst (ratify or require the scope), then bubbles.implement |
| F-109-AUD-04 | medium | `internal/mcp/capability/*.go` handlers; `internal/mcp/transport/transport.go:391-421` (`failedCall`) | The cause of a failed domain call is discarded. Every handler maps a source error to `OutcomeError{tool-error}` and drops `err`; `failedCall` logs nothing and the ledger has no cause column (`grep slog internal/mcp/capability` is empty). The client envelope and the operator remediation both say "read the MCP audit ledger", which contains only `execution-failed`. A production failure (DB down, planner timeout) is undiagnosable except by the metric label. G048-adjacent. | bubbles.implement (log the wrapped error server-side with client id, tool and trace token; never on the wire) |
| F-109-AUD-05 | medium | `internal/mcp/transport/transport.go:414`; `docs/Operations.md:5930` | The execution-failure envelope sends `reference: docs/Operations.md — "Read the MCP audit ledger"`, but no such heading exists (the section is "Reading the audit ledger (OF-4)"). R-109-UX5 requires a resolvable reference; `internal/docs` contract tests pass because they do not resolve this string. The egress reference ("Grant or revoke remote-inference") does resolve. | bubbles.implement (fix the string) and bubbles.test (resolve every wire reference against the doc headings) |
| F-109-AUD-06 | medium | `internal/mcp/transport/transport.go:131`; tests | The request size bound is unproven. Removing `http.MaxBytesReader` leaves every unit, integration and e2e test green (`MaxRequestBytes: 1 << 16` is only a constructor argument in the tests; no test sends an oversize body). `docs/API.md:502` states the body is capped. Also, an oversize body yields HTTP 200 with JSON-RPC -32600, not 413, which the docs do not say. | bubbles.test (oversize-body test, asserts no handler runs and the documented response), bubbles.docs (state the response shape) |
| F-109-AUD-07 | medium | `internal/mcpdomain/corpus.go:recallIDsSQL`; `internal/mcp/capability/memory.go` recall schema | DoS bounds are thin. `query` has `minLength:1` and no maximum, so it can be up to `mcp.max_request_bytes` (1 MiB). The query runs `title % $1`, three `ILIKE` over `content_raw` and a `to_tsvector` over title, summary and content_raw, repeated in the ORDER BY, with no index support; `LIMIT` cannot short-circuit an ORDER BY. There is no per-client rate limit. The only bound is the 10 s cooperative timeout. On a large corpus one authenticated client can hold database CPU continuously. | bubbles.design (add an SST `mcp.recall_query_max_chars` and a per-client request budget), bubbles.implement |
| F-109-AUD-08 | medium | `state.json` `execution.scope07Progress`, `execution.scope08Progress`, `certification.scopeProgress`; `scopes.md` | Progress claims disagree with the scope file and with each other. scopes.md has Scope 08 at 21 ticked and 4 open; `execution.scope08Progress` says 19/22 with 3 open; `certification.scopeProgress` says "20 of 23 ticked; 3 open". The rollback-path item (line 2621) is missing from both open lists. `execution.scope07Progress` says 23/24 with OF-1..OF-5 open, `certification.scopeProgress` says 24/24, scopes.md has 24 ticked. Nothing here overstates certification (`certification.status` is `in_progress`, `certifiedCompletedPhases` is empty, no scope is Done), but a reader of state.json is told fewer open items than exist. | bubbles.implement (execution.*), bubbles.validate (certification.scopeProgress) |
| F-109-AUD-09 | low | `design.md:757, 764` | Two "facts" in the premises table are stale against the code: "Grants are claims-borne today: `buildCredential` reads `mcp:*` scope claims" (the registry replaced it) and "`transport.initialize` ... writes no ledger row. `transport.go:135`" (initialize now writes an authorized row at `transport.go:208`; the cited line no longer matches). | bubbles.design |
| F-109-AUD-10 | low | `internal/db/migrations/068_mcp_audit_ledger.sql`, `069_mcp_client_registry.sql` | Append-only and history-keeping are enforced by triggers only. The application role owns the tables, so it (or a compromised core) can `ALTER TABLE ... DISABLE TRIGGER` or `DROP TRIGGER`. `TRUNCATE` is not blocked on the three registry tables (only on the ledger), and `mcp_client_grants.revoked_at` can be UPDATEd back to NULL by direct SQL. `mcp_audit_ledger` has no client_id index, which the operator query needs. | bubbles.design / bubbles.devops (separate ledger-writer role with INSERT only, or document the residual risk) |
| F-109-AUD-11 | low | `internal/mcp/transport/transport.go:114-129`; design.md:895 | Gate-1 denials (unknown, revoked, wrong-audience, bad signature) write no ledger row and no metric, only a `slog.Warn`. A revoked client that keeps probing is invisible to the ledger and to Prometheus. Documented as intended; flagged because OF-5 step 4 tells the operator to verify a revoked client is refused, and the refusal itself has no durable record. | bubbles.design (accept, or add a counter by reason) |
| F-109-AUD-12 | low | `internal/mcpdomain/corpus.go:Records`, `parseEntities` | Silent decode failures (G048): an unparseable topics JSON (`if err == nil`) and unparseable entities JSON are dropped without a log line, so a corrupted extraction row renders as an artifact with no entities or topics. The comment calls this intended; G048 requires a log or propagation. | bubbles.implement |
| F-109-AUD-13 | low | `internal/mcpdomain/person.go:personSQL` | A name lookup matching several people (`lower(p.name) = lower($2)`) silently returns the lowest id (`ORDER BY p.id LIMIT 1`) with no ambiguity signal, so the client may act on the wrong person (R-109-UX20: the server must say when it does not know). | bubbles.design / bubbles.implement |
| F-109-AUD-14 | low | `internal/mcp/authz/authz.go:223` | The defence-in-depth check `rc.ClientID != parsed.UserID` is not covered by any test (mutation survived). The fake resolver in the unit lane cannot return a different client. | bubbles.test |
| F-109-AUD-15 | low | `internal/mcp/transport/transport.go:105` | Streamable HTTP conformance gaps: no `Origin` header validation (the MCP transport guidance asks servers to validate it against DNS rebinding; the mandatory bearer mitigates it), and a JSON-RPC batch array is answered with -32700. Neither affects the security spine. | bubbles.design (record as accepted or add an allow-list from SST) |
| F-109-AUD-16 | low | `cmd/core/wiring_mcp.go:186`, `cmd/core/cmd_mcp.go:56` | The issuer `"smackerel"` is a string literal in two more places. It matches the repo-wide convention (6 existing sites in `cmd/core` and `internal/api`), so it is not an MCP regression, but it is not an SST key. | bubbles.implement (only if the repo convention is changed) |
| F-109-AUD-17 | low (process) | invocation binding | `repository-binding.sh validate-packet` could not be run: no session-control file was provided to this audit. The binding was taken from the dispatch echo; no local action depended on it beyond reading and running repo commands. | orchestrator (provide the control file to re-run) |

Anti-fabrication checks: evidence blocks inspected in the Scope 01-05, 07, 08, 09 sections and the two bubbles.test sections show real command output with exit codes and test names; no unfilled placeholder, no batch-ticked DoD, no duplicated evidence block found by `artifact-lint.sh`. The `Claim Source: interpreted` blocks were not individually re-derived in this pass (spot-check item 3).

### Per-scope disposition

| Scope | Disposition | Reason |
|---|---|---|
| 01 Foundation | SHIP_WITH_NOTES | Security spine verified by reading and by 10 mutations; F-109-AUD-06 (size bound untested), F-109-AUD-11, F-109-AUD-14, F-109-AUD-15 open as notes. |
| 02 context toolset | SHIP_WITH_NOTES | F-109-AUD-03 (brief and topics ignore scope and allow-list), F-109-AUD-04. |
| 03 memory-read | BLOCKED | F-109-AUD-02 (HIGH) needs an owner decision before this scope can be called conformant to D2; also F-109-AUD-07. |
| 04 person-context | SHIP_WITH_NOTES | F-109-AUD-03 (artifact_count), F-109-AUD-13. |
| 05 graph-read | SHIP_WITH_NOTES | F-109-AUD-03 (capture_count_30d); SQL predicate placement verified. |
| 06 hospitality-read | BLOCKED | BUG-019-003 unchanged; honestly documented as not delivered in docs/API.md. |
| 07 docs, config, flags | SHIP_WITH_NOTES | F-109-AUD-05 (dangling reference), F-109-AUD-08, F-109-AUD-09; OF runbook transferred to Scope 08. |
| 08 operator surface | BLOCKED | F-109-AUD-01: 4 open DoD items; F-109-AUD-08 understates them. |
| 09 flag-projection parity | SHIP | 8/8 ticked, no production change, tests executed. |

### Spot-Check Recommendations

1. Re-run `./smackerel.sh remote-run test integration` and `remote-run test e2e` from a clean checkout of HEAD and compare the `TestMCP*` count with the 16 PASS reported; this audit did not re-execute them, so the integration and e2e claims rest on recorded output only.
2. Probe F-109-AUD-02 by hand: store an artifact whose `content_raw` contains a unique token that appears in no title, summary or entity, call `smackerel_recall` with that token as the query from a `memory-read` + `corpus` client, and confirm whether the artifact is returned.
3. Read the `Claim Source: interpreted` evidence blocks in the Scope 01-05 sections of this report against their raw output; this audit did not re-derive each interpretation.
4. Run a revoked-client request against a live stack and confirm the HTTP 401 body and `WWW-Authenticate` value are byte-identical to a bad-signature request (the unit test proves it against a fake registry; the live proof is in the e2e lane only).
5. Confirm with the owner that `mcp.credential_ttl_hours=8760` is an approved value; it is recorded as a PROPOSAL in `config/smackerel.yaml` and `state.json`.
6. Check that `./smackerel.sh mcp client register|issue|grant|revoke` works end to end against the running stack (Scope 08 DoD item still open); only `bash -n` has been run on the wrapper.

## RESULT-ENVELOPE

```json
{
  "agent": "bubbles.audit",
  "roleClass": "certification",
  "outcome": "route_required",
  "featureDir": "specs/109-mcp-knowledge-server",
  "scopeIds": ["SCOPE-01","SCOPE-02","SCOPE-03","SCOPE-04","SCOPE-05","SCOPE-07","SCOPE-08","SCOPE-09"],
  "artifactsCreated": [],
  "artifactsUpdated": ["specs/109-mcp-knowledge-server/report.md"],
  "evidenceRefs": ["report.md#bubbles-audit-final-audit-2027-01-02-head-a87aa8c4-scopes-01-05-07-08-09-06-blocked"],
  "nextRequiredOwner": "bubbles.implement",
  "blockedReason": null,
  "auditVerdict": "REWORK_REQUIRED"
}
```

## ROUTE-REQUIRED

- F-109-AUD-01, -04, -05, -08 (execution.*), -12, -16: bubbles.implement
- F-109-AUD-02, -03, -07, -09, -10, -11, -13, -15: bubbles.design (decision), then bubbles.implement and bubbles.test
- F-109-AUD-06, -14: bubbles.test
- F-109-AUD-08 (certification.scopeProgress): bubbles.validate
- F-109-AUD-17: orchestrator

## bubbles.implement audit-round remediation (2027-01-02)

**Phase:** implement · **Claim Source:** executed unless a block says otherwise. Raw command output captured in this session; nothing below is summarised or edited.

### Owner approval record

The owner approved on 2027-01-02: `mcp.credential_ttl_hours` 8760, `mcp.recall_query_max_chars` 256, `mcp.rate_limit_per_client_per_minute` 30, `mcp.allowed_origins` empty list. The "proposal" wording was removed for these four keys only (`config/smackerel.yaml`, `docs/Operations.md`, the SST contract test). `OD-109-OWNER-1` and `OQ-SC05-1` are not decided here and SCOPE-06 stays Blocked.

### SST keys `mcp.recall_query_max_chars` (256), `mcp.rate_limit_per_client_per_minute` (30) and `mcp.allowed_orig

**Command:** `grep -n 'recall_query_max_chars\|rate_limit_per_client_per_minute\|allowed_origins\|credential_ttl_hours' config/smackerel.yaml`
```text
172:  allowed_origins: []
1199:  credential_ttl_hours: 8760
1205:  recall_query_max_chars: 256
1211:  rate_limit_per_client_per_minute: 30
1218:  allowed_origins: []
1434:      cors_allowed_origins: [] # REQUIRED: explicit origin list (empty = same-origin only)
```

**Command:** `grep -n 'RECALL_QUERY_MAX_CHARS\|RATE_LIMIT_PER_CLIENT\|ALLOWED_ORIGINS' scripts/commands/config.sh`
```text
1624:CORS_ALLOWED_ORIGINS_JSON="$(yaml_get_json cors.allowed_origins 2>/dev/null)" || CORS_ALLOWED_ORIGINS_JSON="[]"
1626:CORS_ALLOWED_ORIGINS=""
1627:if [[ "$CORS_ALLOWED_ORIGINS_JSON" != "[]" && -n "$CORS_ALLOWED_ORIGINS_JSON" ]]; then
1628:  CORS_ALLOWED_ORIGINS="$(python3 -c "import json,sys; print(','.join(json.loads(sys.argv[1])))" "$CORS_ALLOWED_ORIGINS_JSON" 2>/dev/null)" || CORS_ALLOWED_ORIGINS=""
1632:# Mirrors the CORS_ALLOWED_ORIGINS pattern: YAML list → JSON → CSV env var.
1984:SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS="$(required_value mcp.recall_query_max_chars)"
1985:SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE="$(required_value mcp.rate_limit_per_client_per_minute)"
1986:SMACKEREL_MCP_ALLOWED_ORIGINS_JSON="$(required_json_value mcp.allowed_origins)"
2129:ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS_JSON="$(yaml_get_json assistant.transports.http.cors_allowed_origins 2>/dev/null)" || ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS_JSON="[]"
2130:ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS=""
2131:if [[ "$ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS_JSON" != "[]" && -n "$ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS_JSON" ]]; then
2132:  ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS="$(python3 -c "import json,sys; print(','.join(json.loads(sys.argv[1])))" "$ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS_JSON" 2>/dev/null)" || ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS=""
2935:SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS=${SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS:?mcp.recall_query_max_chars resolved empty — spec 109 forbids a default recall query bound}
2936:SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE=${SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE:?mcp.rate_limit_per_client_per_minute resolved empty — spec 109 forbids a default per-client rate limit}
2937:SMACKEREL_MCP_ALLOWED_ORIGINS_JSON=${SMACKEREL_MCP_ALLOWED_ORIGINS_JSON:?mcp.allowed_origins resolved empty — spec 109 forbids a default origin list (an explicit [] is required)}
2979:CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS}
3072:ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS=${ASSISTANT_TRANSPORTS_HTTP_CORS_ALLOWED_ORIGINS}
```

**Command:** `grep -n 'SMACKEREL_MCP' config/generated/dev.env`
```text
451:SMACKEREL_MCP_KNOWLEDGE_SERVER=false
452:SMACKEREL_MCP_AUDIENCE=smackerel-mcp
453:SMACKEREL_MCP_MAX_REQUEST_BYTES=1048576
454:SMACKEREL_MCP_TOOL_TIMEOUT_SECONDS=10
455:SMACKEREL_MCP_ACTIVE_TOPICS_LIMIT=20
456:SMACKEREL_MCP_RECALL_LIMIT=10
457:SMACKEREL_MCP_GRAPH_LIMIT=25
458:SMACKEREL_MCP_CREDENTIAL_TTL_HOURS=8760
459:SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS=256
460:SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE=30
461:SMACKEREL_MCP_ALLOWED_ORIGINS_JSON=[]
```

**Command:** `grep -n 'RecallQueryMaxChars\|RateLimitPerClientPerMinute\|AllowedOrigins\|requiredStringList' cmd/core/wiring_mcp.go`
```text
55:	mcpRecallQueryMaxCharsEnvVar = "SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS"
57:	mcpAllowedOriginsJSONEnvVar  = "SMACKEREL_MCP_ALLOWED_ORIGINS_JSON"
81:	// RecallQueryMaxChars bounds the smackerel_recall query in characters
83:	RecallQueryMaxChars int
84:	// RateLimitPerClientPerMinute is the per-client /mcp request budget
86:	RateLimitPerClientPerMinute int
87:	// AllowedOrigins is the browser-origin allow-list (mcp.allowed_origins). An
89:	AllowedOrigins []string
96:	for _, k := range []string{mcpKnowledgeServerEnvVar, mcpAudienceEnvVar, mcpMaxRequestBytesEnvVar, mcpToolTimeoutEnvVar, mcpActiveTopicsLimitEnvVar, mcpRecallLimitEnvVar, mcpGraphLimitEnvVar, mcpCredentialTTLEnvVar, mcpRecallQueryMaxCharsEnvVar, mcpRateLimitPerClientEnvVar, mcpAllowedOriginsJSONEnvVar} {
171:	qc, err := requiredPositiveInt(env, mcpRecallQueryMaxCharsEnvVar, "mcp.recall_query_max_chars", "the recall query length bound has no default")
175:	s.RecallQueryMaxChars = int(qc)
181:	s.RateLimitPerClientPerMinute = int(rpm)
183:	origins, err := requiredStringList(env, mcpAllowedOriginsJSONEnvVar, "mcp.allowed_origins", "the browser-origin allow-list has no default; an explicit empty list is required to allow none")
187:	s.AllowedOrigins = origins
191:// requiredStringList reads one MCP JSON string-array key with no fallback:
194:func requiredStringList(env map[string]string, envVar, yamlKey, why string) ([]string, error) {
268:		Memory: ctxSources.Memory, RecallLimit: settings.RecallLimit, QueryMaxChars: settings.RecallQueryMaxChars, ToolTimeout: settings.ToolTimeout,
347:		RateLimitPerClientPerMinute: settings.RateLimitPerClientPerMinute,
348:		AllowedOrigins:              append([]string(nil), settings.AllowedOrigins...),
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/config/ -run MCP  (raw, head)`
```text
=== RUN   TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
=== RUN   TestMCPKnowledgeServerFlag_Adversarial_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_Adversarial_TP_07_01 (0.00s)
=== RUN   TestMCPFlagParity_LiveFiles_TP_09_01
--- PASS: TestMCPFlagParity_LiveFiles_TP_09_01 (0.01s)
=== RUN   TestMCPFlagParity_Adversarial_TP_09_02
--- PASS: TestMCPFlagParity_Adversarial_TP_09_02 (0.00s)
=== RUN   TestMCPSST_LiveFiles
--- PASS: TestMCPSST_LiveFiles (0.04s)
=== RUN   TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused
--- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
=== RUN   TestModelConnections_MultipleOperatorGlobalConnections_Spec096
--- PASS: TestModelConnections_MultipleOperatorGlobalConnections_Spec096 (0.00s)
=== RUN   TestModelConnections_UnknownKindRejectedFailLoud_Spec096
--- PASS: TestModelConnections_UnknownKindRejectedFailLoud_Spec096 (0.00s)
=== RUN   TestModelConnections_PerKindParams_AzureFoundryRichest_Spec096
--- PASS: TestModelConnections_PerKindParams_AzureFoundryRichest_Spec096 (0.00s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./cmd/core/ -run MCP`
```text
=== RUN   TestMCPOperatorMintInput_FromSSTNoDefaults_TP_08_02
--- PASS: TestMCPOperatorMintInput_FromSSTNoDefaults_TP_08_02 (0.00s)
=== RUN   TestMCPOperatorSurface_NeverUsesFirstPartyPersistence_TP_08_02
--- PASS: TestMCPOperatorSurface_NeverUsesFirstPartyPersistence_TP_08_02 (0.00s)
=== RUN   TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05
2027/01/02 17:27:51 INFO mcp knowledge server mounted path=/mcp tools_exported=8
2027/01/02 17:27:51 INFO mcp knowledge server not mounted env_var=SMACKEREL_MCP_KNOWLEDGE_SERVER enabled=false
--- PASS: TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05 (0.00s)
=== RUN   TestResolveMCPSettings_FailLoudNoDefault
--- PASS: TestResolveMCPSettings_FailLoudNoDefault (0.00s)
=== RUN   TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP
2027/01/02 17:27:51 INFO mcp knowledge server not mounted env_var=SMACKEREL_MCP_KNOWLEDGE_SERVER enabled=false
--- PASS: TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP (0.00s)
PASS
ok  	github.com/smackerel/smackerel/cmd/core	3.125s
```

### `TP-01-09` integration test passes — oversize recall query refused before SQL, config-generation test fails on

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPBounds_OversizeRecallQueryRefusedBeforeDataSource_TP_01_09
--- PASS: TestMCPBounds_OversizeRecallQueryRefusedBeforeDataSource_TP_01_09 (0.01s)
=== RUN   TestMCPBounds_PerClientRateLimit429NoLedgerRow_TP_01_10
--- PASS: TestMCPBounds_PerClientRateLimit429NoLedgerRow_TP_01_10 (0.02s)
=== RUN   TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12
--- PASS: TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12 (0.02s)
=== RUN   TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15
--- PASS: TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15 (0.01s)
=== RUN   TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05
--- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
=== RUN   TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04
--- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.01s)
=== RUN   TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08
--- PASS: TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08 (0.01s)
=== RUN   TestMCPDocsEqualServedSet_TP_07_04
--- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
=== RUN   TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03
--- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.04s)
=== RUN   TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07
--- PASS: TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07 (0.02s)
=== RUN   TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03
--- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/capability/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_01_09_RecallQueryBoundGeneratedRefusedBeforeSource
--- PASS: TestTP_01_09_RecallQueryBoundGeneratedRefusedBeforeSource (0.00s)
=== RUN   TestMemoryManifest_RequiresQueryBound
--- PASS: TestMemoryManifest_RequiresQueryBound (0.00s)
=== RUN   TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01
--- PASS: TestPersonDescriptor_OptInNoDataScopeExplicitAnnotations_TP_04_01 (0.00s)
=== RUN   TestPersonHandler_ServiceBackedAndVariesWithData
--- PASS: TestPersonHandler_ServiceBackedAndVariesWithData (0.00s)
=== RUN   TestPersonHandler_SchemaViolationsNotFoundAndErrors
--- PASS: TestPersonHandler_SchemaViolationsNotFoundAndErrors (0.00s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/config/  (raw -v output from the test name onward)`
```text
=== RUN   TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_OnInExactlyOneTrain_TP_07_01 (0.00s)
=== RUN   TestMCPKnowledgeServerFlag_Adversarial_TP_07_01
--- PASS: TestMCPKnowledgeServerFlag_Adversarial_TP_07_01 (0.00s)
=== RUN   TestMCPFlagParity_LiveFiles_TP_09_01
--- PASS: TestMCPFlagParity_LiveFiles_TP_09_01 (0.01s)
=== RUN   TestMCPFlagParity_Adversarial_TP_09_02
--- PASS: TestMCPFlagParity_Adversarial_TP_09_02 (0.00s)
=== RUN   TestMCPSST_LiveFiles
--- PASS: TestMCPSST_LiveFiles (0.04s)
=== RUN   TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused
--- PASS: TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused (0.00s)
=== RUN   TestModelConnections_MultipleOperatorGlobalConnections_Spec096
--- PASS: TestModelConnections_MultipleOperatorGlobalConnections_Spec096 (0.00s)
```

### `TP-01-10` integration test passes — per-client 429, no ledger row, other client unaffected (scenario 109-029)

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPBounds_PerClientRateLimit429NoLedgerRow_TP_01_10
--- PASS: TestMCPBounds_PerClientRateLimit429NoLedgerRow_TP_01_10 (0.02s)
=== RUN   TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12
--- PASS: TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12 (0.02s)
=== RUN   TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15
--- PASS: TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15 (0.01s)
=== RUN   TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05
--- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
=== RUN   TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04
--- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.01s)
=== RUN   TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08
--- PASS: TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08 (0.01s)
=== RUN   TestMCPDocsEqualServedSet_TP_07_04
--- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
=== RUN   TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03
--- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.04s)
=== RUN   TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07
--- PASS: TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07 (0.02s)
=== RUN   TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03
--- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
=== RUN   TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04
--- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/transport/  (raw -v output from the test name onward)`
```text
=== RUN   TestRateLimit_PerClient429NoLedgerRow
2027/01/02 17:27:02 WARN mcp request rate limited client_id=client-a retry_after_seconds=57
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
```

### `TP-01-11` unit test passes — one gate-1 denied counter increment per reason, zero ledger rows (scenario 109-0

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/transport/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_01_11_Gate1DenialsAreCountedByReasonAndNeverLedgered
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=wrong-audience
2027/01/02 17:27:02 WARN mcp credential rejected reason=invalid
2027/01/02 17:27:02 WARN mcp credential rejected reason=client-not-active
2027/01/02 17:27:02 WARN mcp request refused reason=origin
2027/01/02 17:27:02 ERROR mcp request refused reason=registry-unavailable error="mcp authz: client registry is unavailable: registry down"
--- PASS: TestTP_01_11_Gate1DenialsAreCountedByReasonAndNeverLedgered (0.00s)
=== RUN   TestTP_01_12_OriginRefusedBeforeCredentialWork
2027/01/02 17:27:02 WARN mcp request refused reason=origin
2027/01/02 17:27:02 WARN mcp request refused reason=origin
2027/01/02 17:27:02 WARN mcp request refused reason=origin
2027/01/02 17:27:02 WARN mcp request refused reason=origin
--- PASS: TestTP_01_12_OriginRefusedBeforeCredentialWork (0.00s)
```

**Command:** `grep -n 'MCPGate1Denied' internal/metrics/mcp.go internal/mcp/transport/transport.go`
```text
internal/metrics/mcp.go:62:// MCPGate1Denied counts requests refused before any tool ran, by closed
internal/metrics/mcp.go:68:var MCPGate1Denied = prometheus.NewCounterVec(
internal/metrics/mcp.go:76:// MCPGate1DeniedReasons is the closed reason set of MCPGate1Denied.
internal/metrics/mcp.go:77:var MCPGate1DeniedReasons = []string{"missing", "wrong-audience", "client-not-active", "invalid", "registry-unavailable", "origin"}
internal/metrics/mcp.go:90:	for _, r := range MCPGate1DeniedReasons {
internal/metrics/mcp.go:91:		MCPGate1Denied.WithLabelValues(r)
internal/metrics/mcp.go:94:		MCPGate1Denied,
internal/mcp/transport/transport.go:190:			metrics.MCPGate1Denied.WithLabelValues(reasonOrigin).Inc()
internal/mcp/transport/transport.go:199:		metrics.MCPGate1Denied.WithLabelValues(gate1Reason(err)).Inc()
```

### `TP-01-12` integration test passes — `Origin` refused with 403 before credential work (SCN-109-030)

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12
--- PASS: TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12 (0.02s)
=== RUN   TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15
--- PASS: TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15 (0.01s)
=== RUN   TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05
--- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
=== RUN   TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04
--- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.01s)
=== RUN   TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08
--- PASS: TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08 (0.01s)
=== RUN   TestMCPDocsEqualServedSet_TP_07_04
--- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
=== RUN   TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03
--- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.04s)
=== RUN   TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07
--- PASS: TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07 (0.02s)
=== RUN   TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03
--- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
=== RUN   TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04
--- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
=== RUN   TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05
--- PASS: TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05 (0.01s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/transport/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_01_12_OriginRefusedBeforeCredentialWork
2027/01/02 17:27:02 WARN mcp request refused reason=origin
2027/01/02 17:27:02 WARN mcp request refused reason=origin
2027/01/02 17:27:02 WARN mcp request refused reason=origin
2027/01/02 17:27:02 WARN mcp request refused reason=origin
--- PASS: TestTP_01_12_OriginRefusedBeforeCredentialWork (0.00s)
=== RUN   TestRateLimit_PerClient429NoLedgerRow
2027/01/02 17:27:02 WARN mcp request rate limited client_id=client-a retry_after_seconds=57
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
2027/01/02 17:27:02 WARN mcp credential rejected reason=missing
```

### `TP-01-13` unit test passes — failed-call cause is logged server-side and absent from the wire (SCN-109-037, F

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/transport/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_01_13_FailedCallCauseIsLoggedAndNeverOnTheWire
--- PASS: TestTP_01_13_FailedCallCauseIsLoggedAndNeverOnTheWire (0.00s)
=== RUN   TestOutcomeErrorTextOmitsCause
--- PASS: TestOutcomeErrorTextOmitsCause (0.00s)
=== RUN   TestTP_01_14_EveryEmittedReferenceResolvesToARealHeading
--- PASS: TestTP_01_14_EveryEmittedReferenceResolvesToARealHeading (0.08s)
=== RUN   TestExecutionFailureEnvelopeCarriesResolvableReference
--- PASS: TestExecutionFailureEnvelopeCarriesResolvableReference (0.00s)
=== RUN   TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow
--- PASS: TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow (0.00s)
```

**Command:** `grep -n 'mcp tool call failed\|Cause' internal/mcp/transport/transport.go internal/mcp/capability/capability.go`
```text
internal/mcp/transport/transport.go:474:		s.failedCall(w, ctx, req, cred, d, res.TraceToken, &capability.OutcomeError{Outcome: agent.OutcomeToolReturnInvalid, Cause: merr})
internal/mcp/transport/transport.go:523:	if oe != nil && oe.Cause != nil {
internal/mcp/transport/transport.go:524:		cause = oe.Cause
internal/mcp/transport/transport.go:526:	slog.Error("mcp tool call failed", "client_id", cred.ClientID, "toolset", string(d.Toolset), "tool", string(d.ID),
internal/mcp/transport/transport.go:538:		Observed:    "tool " + string(d.ID) + " ended with cause " + r.Cause,
internal/mcp/capability/capability.go:156:	// Cause is the underlying error of the failed call, for the SERVER log only
internal/mcp/capability/capability.go:159:	Cause error
internal/mcp/capability/capability.go:167:func (e *OutcomeError) Unwrap() error { return e.Cause }
```

### `TP-01-14` unit test passes — every emitted `reference:` resolves to a real heading in `docs/Operations.md` or

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/transport/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_01_14_EveryEmittedReferenceResolvesToARealHeading
--- PASS: TestTP_01_14_EveryEmittedReferenceResolvesToARealHeading (0.08s)
=== RUN   TestExecutionFailureEnvelopeCarriesResolvableReference
--- PASS: TestExecutionFailureEnvelopeCarriesResolvableReference (0.00s)
=== RUN   TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow
--- PASS: TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow (0.00s)
=== RUN   TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections
--- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
=== RUN   TestToolsCall_UngrantedAndNonexistentAreByteIdentical
--- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
```

**Command:** `grep -n 'Reading the audit ledger (OF-4)' docs/Operations.md internal/mcp/transport/transport.go`
```text
docs/Operations.md:5930:### Reading the audit ledger (OF-4)
internal/mcp/transport/transport.go:502:	ExecutionFailureReference = `docs/Operations.md — "Reading the audit ledger (OF-4)"`
```

### `TP-01-15` integration test passes — oversize request body refused with the documented shape (scenario 109-029

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15
--- PASS: TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15 (0.01s)
=== RUN   TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05
--- PASS: TestMCPContextTools_RealServiceOutputAndAuthorizedLedgerRows_TP_02_05 (0.01s)
=== RUN   TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04
--- PASS: TestMCPContext_UngrantedAndNonexistentByteIdentical_TP_02_04 (0.01s)
=== RUN   TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08
--- PASS: TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08 (0.01s)
=== RUN   TestMCPDocsEqualServedSet_TP_07_04
--- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
=== RUN   TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03
--- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.04s)
=== RUN   TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07
--- PASS: TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07 (0.02s)
=== RUN   TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03
--- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
=== RUN   TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04
--- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
=== RUN   TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05
--- PASS: TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05 (0.01s)
=== RUN   TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06
--- PASS: TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06 (0.01s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/transport/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow
--- PASS: TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow (0.00s)
=== RUN   TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections
--- PASS: TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections (0.00s)
=== RUN   TestToolsCall_UngrantedAndNonexistentAreByteIdentical
--- PASS: TestToolsCall_UngrantedAndNonexistentAreByteIdentical (0.00s)
=== RUN   TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow
--- PASS: TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow (0.00s)
=== RUN   TestToolsCall_ServerContext_VariesWithCredentialAndRequest
--- PASS: TestToolsCall_ServerContext_VariesWithCredentialAndRequest (0.00s)
```

### `docs/API.md` states the oversize-body response and the JSON-RPC batch-array limitation (HTTP status question 

**Command:** `grep -n 'Oversize body\|Batch arrays\|Origin\.\|Rate limit\.\|Recall matches' docs/API.md`
```text
544:- **Recall matches `title` and `summary` only.** `content_raw` is never matched or used for ordering, so a query cannot probe raw content. The query is capped at `mcp.recall_query_max_chars` characters (256, counted in runes after trimming); a longer query is an input-schema violation (`-32602`) and the source is not called.
545:- **Oversize body.** A body above `mcp.max_request_bytes` is answered with HTTP `200` and JSON-RPC error `-32600` with a `null` id. No tool runs and no ledger row is written.
546:- **Batch arrays.** A JSON-RPC batch (a top-level array) is not supported and is answered with `-32700`.
547:- **Origin.** A request carrying an `Origin` header that is not in `mcp.allowed_origins` is refused with HTTP `403` and no detail, before the credential is verified. The approved list is empty, so any browser origin is refused.
548:- **Rate limit.** Each client is limited to `mcp.rate_limit_per_client_per_minute` requests (30) in a sliding one-minute window. The next request is refused with HTTP `429` and a `Retry-After` header. A rate-limited request writes no ledger row.
```

**Command:** `git diff --stat -- docs/API.md`
```text
 docs/API.md | 11 +++++++++++
 1 file changed, 11 insertions(+)
```

**Command:** `sed -n '/Request limits, origin/,/Scope-challenge behavior/p' docs/API.md`
```text
### Request limits, origin and recall semantics (spec 109 audit round)
- **Recall matches `title` and `summary` only.** `content_raw` is never matched or used for ordering, so a query cannot probe raw content. The query is capped at `mcp.recall_query_max_chars` characters (256, counted in runes after trimming); a longer query is an input-schema violation (`-32602`) and the source is not called.
- **Oversize body.** A body above `mcp.max_request_bytes` is answered with HTTP `200` and JSON-RPC error `-32600` with a `null` id. No tool runs and no ledger row is written.
- **Batch arrays.** A JSON-RPC batch (a top-level array) is not supported and is answered with `-32700`.
- **Origin.** A request carrying an `Origin` header that is not in `mcp.allowed_origins` is refused with HTTP `403` and no detail, before the credential is verified. The approved list is empty, so any browser origin is refused.
- **Rate limit.** Each client is limited to `mcp.rate_limit_per_client_per_minute` requests (30) in a sliding one-minute window. The next request is refused with HTTP `429` and a `Retry-After` header. A rate-limited request writes no ledger row.
- **Source-restricted credentials.** A credential restricted to a source allow-list is not offered `smackerel_daily_brief` or `smackerel_active_topics`, because they derive from every source. A call to either is refused exactly like an ungranted toolset.
- **Withheld aggregates.** For a source-restricted credential, person `interaction_count` and `last_interaction` and topic `capture_count_30d` are JSON `null` and `aggregates_withheld` is `true`. The person `artifact_count` counts only artifacts from the credential's sources.
- **Ambiguous person name.** When a name matches more than one person, the result has `status: "ambiguous"` and a capped `candidates` list (three fields per candidate) with no `person` object. `status` is otherwise `found` or `not-found`.
### Scope-challenge behavior
```

### Mutation evidence recorded by the implementer: removing the request-size `MaxBytesReader`, the per-client limi

**Supplementary host mutation harness (ad hoc, not a repo lane; repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `python3 scratchpad/mut109.py  (each mutation applied to the source, `go test -count=1` on the package, source restored)`
```text
== M2 remove MaxBytesReader | exit 1
--- FAIL: TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/transport	0.964s
FAIL
== M3 limiter keyed globally | exit 1
--- FAIL: TestRateLimit_PerClient429NoLedgerRow (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/transport	0.918s
FAIL
== M4 drop Origin check | exit 1
--- FAIL: TestTP_01_11_Gate1DenialsAreCountedByReasonAndNeverLedgered (0.00s)
--- FAIL: TestTP_01_12_OriginRefusedBeforeCredentialWork (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/transport	0.923s
FAIL
== M5 drop failed-call log | exit 1
FAIL	github.com/smackerel/smackerel/internal/mcp/transport [build failed]
FAIL
== M5 drop failed-call log | exit 1
--- FAIL: TestTP_01_13_FailedCallCauseIsLoggedAndNeverOnTheWire (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/transport	0.967s
FAIL
```

### Descriptor field `DerivedAcrossSources` exists, defaults to `false`, is `true` only on `daily_brief` and `acti

**Command:** `grep -n 'DerivedAcrossSources' internal/mcp/capability/capability.go internal/mcp/capability/context.go internal/mcp/authz/authz.go`
```text
internal/mcp/capability/capability.go:178:	// DerivedAcrossSources marks a tool whose answer is a pre-synthesised or
internal/mcp/capability/capability.go:183:	DerivedAcrossSources bool
internal/mcp/capability/context.go:109:			DerivedAcrossSources: true,
internal/mcp/capability/context.go:131:			DerivedAcrossSources: true,
internal/mcp/authz/authz.go:293:	if d.DerivedAcrossSources && c.SourceRestricted() {
internal/mcp/authz/authz.go:341:	if d.DerivedAcrossSources && c.SourceRestricted() {
internal/mcp/authz/authz.go:377:		granted := !(d.DerivedAcrossSources && c.SourceRestricted())
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/authz/  (raw -v output from the test name onward)`
```text
=== RUN   TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics
--- PASS: TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics (0.00s)
=== RUN   TestVerify_LegacyNoAudBearerRejected_TP_01_02
--- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
=== RUN   TestNewVerifier_RefusesEmptyAudience
--- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
=== RUN   TestVerify_MissingAndMalformedAndForeignKey
--- PASS: TestVerify_MissingAndMalformedAndForeignKey (0.00s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/authz/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential
--- PASS: TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential (0.00s)
=== RUN   TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics
--- PASS: TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics (0.00s)
=== RUN   TestVerify_LegacyNoAudBearerRejected_TP_01_02
--- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
=== RUN   TestNewVerifier_RefusesEmptyAudience
--- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
=== RUN   TestVerify_MissingAndMalformedAndForeignKey
--- PASS: TestVerify_MissingAndMalformedAndForeignKey (0.00s)
```

### `TP-02-08` integration test passes — restricted clients are not offered the brief or topics and a direct call 

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08
--- PASS: TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08 (0.01s)
=== RUN   TestMCPDocsEqualServedSet_TP_07_04
--- PASS: TestMCPDocsEqualServedSet_TP_07_04 (0.01s)
=== RUN   TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03
--- PASS: TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03 (0.04s)
=== RUN   TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07
--- PASS: TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07 (0.02s)
=== RUN   TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03
--- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
=== RUN   TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04
--- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
=== RUN   TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05
--- PASS: TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05 (0.01s)
=== RUN   TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06
--- PASS: TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06 (0.01s)
=== RUN   TestMCPMemory_ResourceLinksCarryNoPII_TP_03_10
--- PASS: TestMCPMemory_ResourceLinksCarryNoPII_TP_03_10 (0.02s)
=== RUN   TestMCPMemory_SourcePredicateAppliedBeforeRankingAndLimit
--- PASS: TestMCPMemory_SourcePredicateAppliedBeforeRankingAndLimit (0.02s)
=== RUN   TestMCPMemory_ContentRawCanaryNeverMatches_TP_03_11
--- PASS: TestMCPMemory_ContentRawCanaryNeverMatches_TP_03_11 (0.03s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/authz/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential
--- PASS: TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential (0.00s)
=== RUN   TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics
--- PASS: TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics (0.00s)
=== RUN   TestVerify_LegacyNoAudBearerRejected_TP_01_02
--- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
=== RUN   TestNewVerifier_RefusesEmptyAudience
--- PASS: TestNewVerifier_RefusesEmptyAudience (0.00s)
=== RUN   TestVerify_MissingAndMalformedAndForeignKey
--- PASS: TestVerify_MissingAndMalformedAndForeignKey (0.00s)
```

**Supplementary host mutation harness (ad hoc, not a repo lane; repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `python3 scratchpad/mut109.py  (each mutation applied to the source, `go test -count=1` on the package, source restored)`
```text
== M6 drop DerivedAcrossSources predicate in Gate2 | exit 1
--- FAIL: TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/authz	0.389s
FAIL
```

### `recallIDsSQL` matches and orders only on `title` and `summary` per `design.md` §11.1; `content_raw` appears i

**Command:** `sed -n '/recallIDsSQL = /,/^`/p' internal/mcpdomain/corpus.go`
```text
const recallIDsSQL = `
SELECT id FROM artifacts
WHERE (
        title % $1
     OR title ILIKE '%' || $2 || '%' ESCAPE '\'
     OR summary ILIKE '%' || $2 || '%' ESCAPE '\'
     OR to_tsvector('simple', title || ' ' || COALESCE(summary, '')) @@ websearch_to_tsquery('simple', $1)
      )
  AND (NOT $4::boolean OR source_id = ANY($5::text[]))
ORDER BY CASE
    WHEN title ILIKE '%' || $2 || '%' ESCAPE '\' THEN 3
    WHEN summary ILIKE '%' || $2 || '%' ESCAPE '\' THEN 2
    WHEN to_tsvector('simple', title || ' ' || COALESCE(summary, '')) @@ websearch_to_tsquery('simple', $1) THEN 1
    ELSE 0
  END DESC, similarity(title, $1) DESC, created_at DESC, id ASC
LIMIT $3`
// RecallStatement returns the recall SQL so an integration test can run EXPLAIN
// on exactly the statement production executes (design.md section 11.3,
// TP-03-15). It is read-only text; nothing can execute through it.
func RecallStatement() string { return recallIDsSQL }
// VagueRecall satisfies routing.VagueRecallExecutor for unrestricted callers
// that carry no limit; the MCP path always uses VagueRecallFor.
func (c *Corpus) VagueRecall(ctx context.Context, query string) (routing.RetrievalResult, error) {
	return routing.RetrievalResult{}, fmt.Errorf("mcpdomain: the corpus executor requires a request (limit and source predicate); use VagueRecallFor")
}
// VagueRecallFor implements routing.RequestScopedVagueRecall.
func (c *Corpus) VagueRecallFor(ctx context.Context, req routing.RetrievalRequest) (routing.RetrievalResult, error) {
	if req.Limit <= 0 {
		return routing.RetrievalResult{}, fmt.Errorf("mcpdomain: recall requires a positive limit")
	}
	allowed := req.Sources.Allowed
	if allowed == nil {
		allowed = []string{}
	}
	rows, err := c.db.Query(ctx, recallIDsSQL, req.Query, stringutil.EscapeLikePattern(req.Query), req.Limit, req.Sources.Restrict, allowed)
	if err != nil {
		return routing.RetrievalResult{}, fmt.Errorf("corpus recall: %w", err)
	}
	defer rows.Close()
	res := routing.RetrievalResult{Strategy: routing.StrategyVagueRecall}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return routing.RetrievalResult{}, fmt.Errorf("corpus recall scan: %w", err)
		}
		res.Sources = append(res.Sources, routing.RetrievedSource{Kind: routing.SourceVagueRecallSet, ArtifactID: id, Detail: "text recall"})
	}
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcpdomain/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_03_13_NoUndisclosedColumnInAnyStatement
--- PASS: TestTP_03_13_NoUndisclosedColumnInAnyStatement (0.00s)
=== RUN   TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments
--- PASS: TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments (0.00s)
=== RUN   TestRecallTsvectorExpressionMatchesMigration070Index
--- PASS: TestRecallTsvectorExpressionMatchesMigration070Index (0.00s)
=== RUN   TestTP_03_16_DecodeFailuresAreLoggedNotDropped
--- PASS: TestTP_03_16_DecodeFailuresAreLoggedNotDropped (0.00s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcpdomain/  (raw -v output from the test name onward)`
```text
=== RUN   TestRecallTsvectorExpressionMatchesMigration070Index
--- PASS: TestRecallTsvectorExpressionMatchesMigration070Index (0.00s)
=== RUN   TestTP_03_16_DecodeFailuresAreLoggedNotDropped
--- PASS: TestTP_03_16_DecodeFailuresAreLoggedNotDropped (0.00s)
=== RUN   TestParseEntities_DeterministicOrder
--- PASS: TestParseEntities_DeterministicOrder (0.00s)
```

### `TP-03-11` integration test passes — canary only in `content_raw` is never returned, control in `summary` is, 

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPMemory_ContentRawCanaryNeverMatches_TP_03_11
--- PASS: TestMCPMemory_ContentRawCanaryNeverMatches_TP_03_11 (0.03s)
=== RUN   TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12
--- PASS: TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12 (0.02s)
=== RUN   TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15
--- PASS: TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15 (0.05s)
```

**Command:** `./smackerel.sh remote-run test integration WITH MUTATION applied (content_raw ILIKE re-added; trigger mcp_client_grants_no_unrevoke removed); log scratchpad/int-mut.log`
```text
=== RUN   TestMCPMemory_ContentRawCanaryNeverMatches_TP_03_11
    mcp_memory_toolset_test.go:490: full token / unrestricted: artifact A (canary only in content_raw) was returned for "zq9-canary-7f3": [tp0311-b-011949930236317 tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: full token / restricted to A's source: artifact A (canary only in content_raw) was returned for "zq9-canary-7f3": [tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: longer infix / unrestricted: artifact A (canary only in content_raw) was returned for "canary-7": [tp0311-b-011949930236317 tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: longer infix / restricted to A's source: artifact A (canary only in content_raw) was returned for "canary-7": [tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: suffix / restricted to A's source: artifact A (canary only in content_raw) was returned for "y-7f3": [tp0311-a-011949930236317]
```

### `TP-03-12` integration test passes — ordering oracle closed (scenario 109-032)

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12
--- PASS: TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12 (0.02s)
=== RUN   TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15
--- PASS: TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15 (0.05s)
=== RUN   TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03
--- PASS: TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03 (0.02s)
=== RUN   TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06
--- PASS: TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06 (0.02s)
```

**Command:** `sed -n '/^func TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12/,/^}/p' tests/integration/mcp_memory_toolset_test.go`
```text
func TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12(t *testing.T) {
	s := newMCPMemStack(t)
	x := strings.ReplaceAll(sfx(), ".", "")
	title := "Quarterly budget review zqx" + x
	query := "Quarterly budget reviews zqx" + x // one extra character: no substring match
	created := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	a, b := "tp0312-a-"+x, "tp0312-b-"+x
	s.seedFixed(t, a, "tp0312-src-"+x, title, "identical summary", "raw body including "+query, created)
	s.seedFixed(t, b, "tp0312-src-"+x, title, "identical summary", "raw body without the phrase", created)
	_, tok := s.fx.MintClient(t, mcpProvisioner(s.pool), "tp0312-"+x, mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())
	only := func(ids []string) []string { // leftover rows of other tests are not part of the claim
		out := []string{}
		for _, id := range ids {
			if id == a || id == b {
				out = append(out, id)
			}
		}
		return out
	}
	first := only(recallIDs(t, s.recall(t, tok, query)))
	if len(first) != 2 || first[0] != a || first[1] != b {
		t.Fatalf("order = %v, want exactly [%s %s] (similarity, created_at, id ASC)", first, a, b)
	}
	// Swap the raw bodies: the order must not move.
	if _, err := s.pool.Exec(context.Background(), `UPDATE artifacts SET content_raw = CASE id WHEN $1 THEN 'raw body without the phrase' ELSE 'raw body including '||$3 END WHERE id = ANY($2)`,
		a, []string{a, b}, query); err != nil {
		t.Fatal(err)
	}
	second := only(recallIDs(t, s.recall(t, tok, query)))
```

### `TP-03-13` unit test passes — static SQL guard, `memory_test.go:203` rewritten not relaxed (scenario 109-032)

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcpdomain/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_03_13_NoUndisclosedColumnInAnyStatement
--- PASS: TestTP_03_13_NoUndisclosedColumnInAnyStatement (0.00s)
=== RUN   TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments
--- PASS: TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments (0.00s)
=== RUN   TestRecallTsvectorExpressionMatchesMigration070Index
--- PASS: TestRecallTsvectorExpressionMatchesMigration070Index (0.00s)
=== RUN   TestTP_03_16_DecodeFailuresAreLoggedNotDropped
--- PASS: TestTP_03_16_DecodeFailuresAreLoggedNotDropped (0.00s)
=== RUN   TestParseEntities_DeterministicOrder
--- PASS: TestParseEntities_DeterministicOrder (0.00s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcpdomain/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments
--- PASS: TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments (0.00s)
=== RUN   TestRecallTsvectorExpressionMatchesMigration070Index
--- PASS: TestRecallTsvectorExpressionMatchesMigration070Index (0.00s)
=== RUN   TestTP_03_16_DecodeFailuresAreLoggedNotDropped
--- PASS: TestTP_03_16_DecodeFailuresAreLoggedNotDropped (0.00s)
```

**Supplementary host mutation harness (ad hoc, not a repo lane; repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `python3 scratchpad/mut109.py  (each mutation applied to the source, `go test -count=1` on the package, source restored)`
```text
== M1 re-add content_raw ILIKE to recall predicate | exit 1
--- FAIL: TestTP_03_13_NoUndisclosedColumnInAnyStatement (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcpdomain	0.620s
FAIL
```

### `TP-03-14` e2e-api test passes — canary over `/mcp` returns the no-match envelope (scenario 109-032)

**Command:** `./smackerel.sh remote-run test e2e  (raw log from the test onward; log scratchpad/e2e-r4.log)`
```text
=== RUN   TestE2E_MCP_ContentRawCanaryReturnsNoMatchEnvelope_TP_03_14
--- PASS: TestE2E_MCP_ContentRawCanaryReturnsNoMatchEnvelope_TP_03_14 (0.04s)
=== RUN   TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06
--- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
=== RUN   TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07
--- PASS: TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07 (0.01s)
```

**Command:** `grep -n 'TP_03_14\|nowhere' tests/e2e/mcp/mcp_memory_e2e_test.go`
```text
304:// no-match result as a token that exists nowhere: a success (not an error), the
308:func TestE2E_MCP_ContentRawCanaryReturnsNoMatchEnvelope_TP_03_14(t *testing.T) {
350:	// a token that exists nowhere.
353:	ghostCall := l.callTool(t, rtok, "smackerel_recall", map[string]any{"query": "zq9-nowhere-qjvk"})
```

### `TP-03-15` integration test passes — `EXPLAIN` uses both new indexes (after Scope 08 migration `070`) (scenari

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15
--- PASS: TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15 (0.05s)
=== RUN   TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03
--- PASS: TestMCPPerson_RealServiceOutputVariesWithData_TP_04_03 (0.02s)
=== RUN   TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06
--- PASS: TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06 (0.02s)
=== RUN   TestMCPPerson_AmbiguousNameIsReportedNotGuessed_TP_04_07
--- PASS: TestMCPPerson_AmbiguousNameIsReportedNotGuessed_TP_04_07 (0.01s)
```

**Command:** `./smackerel.sh remote-run test integration WITH MUTATION applied (content_raw ILIKE re-added; trigger mcp_client_grants_no_unrevoke removed); log scratchpad/int-mut.log`
```text
=== RUN   TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15
    mcp_memory_toolset_test.go:616: the recall plan does not use idx_artifacts_summary_trgm:
        Limit  (cost=10000000241.64..10000000241.67 rows=10 width=42)
          ->  Sort  (cost=10000000241.64..10000000242.64 rows=400 width=42)
                Sort Key: (CASE WHEN (title ~~* '%plan corpus summary%'::text) THEN 3 WHEN (summary ~~* '%plan corpus summary%'::text) THEN 2 WHEN (to_tsvector('simple'::regconfig, ((title || ' '::text) || COALESCE(summary, ''::text))) @@ '''plan'' & ''corpus'' & ''summary'''::tsquery) THEN 1 ELSE 0 END) DESC, (similarity(title, 'plan corpus summary'::text)) DESC, created_at DESC, id
                ->  Seq Scan on artifacts  (cost=10000000000.00..10000000233.00 rows=400 width=42)
                      Filter: ((title % 'plan corpus summary'::text) OR (content_raw ~~* '%plan corpus summary%'::text) OR (title ~~* '%plan corpus summary%'::text) OR (summary ~~* '%plan corpus summary%'::text) OR (to_tsvector('simple'::regconfig, ((title || ' '::text) || COALESCE(summary, ''::text))) @@ '''plan'' & ''corpus'' & ''summary'''::tsquery))
        JIT:
```

**Command:** `grep -n 'idx_artifacts' internal/db/migrations/070_mcp_audit_round_hardening.sql`
```text
8:--    idx_artifacts_title_trgm (001). This adds the summary trigram index and a
16:CREATE INDEX IF NOT EXISTS idx_artifacts_summary_trgm
19:CREATE INDEX IF NOT EXISTS idx_artifacts_recall_tsv
```

### `TP-03-16` unit test passes — decode failures are logged, not dropped (SCN-109-039, F-109-AUD-12)

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcpdomain/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_03_16_DecodeFailuresAreLoggedNotDropped
--- PASS: TestTP_03_16_DecodeFailuresAreLoggedNotDropped (0.00s)
=== RUN   TestParseEntities_DeterministicOrder
--- PASS: TestParseEntities_DeterministicOrder (0.00s)
=== RUN   TestRealExecutor_FallbackIsReportedAndPredicateSurvives
--- PASS: TestRealExecutor_FallbackIsReportedAndPredicateSurvives (0.00s)
=== RUN   TestNewPeople_RequiresDatabase
--- PASS: TestNewPeople_RequiresDatabase (0.00s)
=== RUN   TestPeopleLookup_ExactlyOneSelector
--- PASS: TestPeopleLookup_ExactlyOneSelector (0.00s)
=== RUN   TestPersonSQL_SelectsNoPIIColumn
--- PASS: TestPersonSQL_SelectsNoPIIColumn (0.00s)
=== RUN   TestPeopleLookup_AmbiguousNameReturnsCandidatesOnly
--- PASS: TestPeopleLookup_AmbiguousNameReturnsCandidatesOnly (0.00s)
```

**Command:** `grep -n 'decodeFailure\|slog.Warn' internal/mcpdomain/corpus.go`
```text
169:		slog.Warn("mcp corpus: artifact topics could not be decoded; served without topics",
170:			"artifact_id", artifactID, "field", "topics", "failure", decodeFailure(err))
188:		slog.Warn("mcp corpus: artifact entities could not be decoded; served without entities",
189:			"artifact_id", artifactID, "field", "entities", "failure", decodeFailure(err))
208:// decodeFailure classifies a JSON decode error without echoing any part of the
211:func decodeFailure(err error) string {
```

### Mutation evidence recorded by the implementer: re-adding `OR content_raw ILIKE ...` turns `TP-03-11` and `TP-0

**Supplementary host mutation harness (ad hoc, not a repo lane; repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `python3 scratchpad/mut109.py  (each mutation applied to the source, `go test -count=1` on the package, source restored)`
```text
== M1 re-add content_raw ILIKE to recall predicate | exit 1
--- FAIL: TestTP_03_13_NoUndisclosedColumnInAnyStatement (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcpdomain	0.620s
FAIL
```

**Command:** `./smackerel.sh remote-run test integration WITH MUTATION applied (content_raw ILIKE re-added; trigger mcp_client_grants_no_unrevoke removed); log scratchpad/int-mut.log`
```text
=== RUN   TestMCPMemory_ContentRawCanaryNeverMatches_TP_03_11
    mcp_memory_toolset_test.go:490: full token / unrestricted: artifact A (canary only in content_raw) was returned for "zq9-canary-7f3": [tp0311-b-011949930236317 tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: full token / restricted to A's source: artifact A (canary only in content_raw) was returned for "zq9-canary-7f3": [tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: longer infix / unrestricted: artifact A (canary only in content_raw) was returned for "canary-7": [tp0311-b-011949930236317 tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: longer infix / restricted to A's source: artifact A (canary only in content_raw) was returned for "canary-7": [tp0311-a-011949930236317]
    mcp_memory_toolset_test.go:490: suffix / restricted to A's source: artifact A (canary only in content_raw) was returned for "y-7f3": [tp0311-a-011949930236317]
```

**Command:** `git diff --stat -- internal/mcpdomain/corpus.go`
```text
 internal/mcpdomain/corpus.go | 74 +++++++++++++++++++++++++++++++++++---------
 1 file changed, 59 insertions(+), 15 deletions(-)
```

### Scenario-specific regression E2E for the canary (`TP-03-14`) is part of the `/mcp` regression suite and the br

**Command:** `./smackerel.sh remote-run test e2e  (raw log from the test onward; log scratchpad/e2e-r4.log)`
```text
=== RUN   TestE2E_MCP_ContentRawCanaryReturnsNoMatchEnvelope_TP_03_14
--- PASS: TestE2E_MCP_ContentRawCanaryReturnsNoMatchEnvelope_TP_03_14 (0.04s)
=== RUN   TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06
--- PASS: TestE2E_MCP_OperatorFlows_OF1toOF5_TP_08_06 (0.01s)
=== RUN   TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07
--- PASS: TestE2E_MCP_RegistryRegression_FirstPartyRejectsMCPAudience_TP_08_07 (0.01s)
```

**Command:** `broader e2e suite summary (raw lines of the same run)`
```text
--- restarting the core process ---
--- restarting the actual core with the read-back relation still broken ---
--- PASS: TestAdminAgentTraces_FilterRecommendationScenarios (0.01s)
--- PASS: TestAnnotationEditingUI_FullFlow (164.04s)
--- PASS: TestE2E_MealPlanShoppingList_PopulatedAfterRecipeAssign (2.01s)
--- PASS: TestBrowserHistory_E2E_SearchRequestsUsePOSTContract (0.00s)
--- PASS: TestBrowserHistory_E2E_InitialSyncProducesArtifacts (1.24s)
--- PASS: TestBrowserHistory_E2E_ConditionalRegistration (0.00s)
--- PASS: TestBrowserHistory_E2E_SocialMediaAggregateInStore (2.00s)
--- PASS: TestBrowserHistory_E2E_HighDwellArticleSearchable (2.01s)
--- PASS: TestE2E_CaptureProcessSearch (4.01s)
--- PASS: TestE2E_CaptureProcessSearch_AdversarialEmptyStatus (0.00s)
--- PASS: TestCardRewardsAPICRUDRoundTrip_B08 (0.01s)
--- PASS: TestCardRewardsRecommendationsE2E_G08 (0.01s)
== remote-run: live stack 'smackerel-home-lab' after (exit of CLI: 0) ==
```

### `person.get_context` recomputes `artifact_count` in SQL over the allowed sources and withholds `interaction_co

**Command:** `sed -n '/personSQL = /,/^`/p' internal/mcpdomain/person.go`
```text
const personSQL = `
SELECT p.id,
       COALESCE(p.name, p.id),
       COALESCE(p.organization, ''),
       COALESCE(p.interaction_count, 0),
       p.last_interaction,
       (SELECT COUNT(DISTINCT e.src_id)
          FROM edges e
          LEFT JOIN artifacts a ON a.id = e.src_id
         WHERE e.dst_id = p.id AND e.dst_type = 'person' AND e.src_type = 'artifact'
           AND (NOT $3::boolean OR a.source_id = ANY($4::text[])))
  FROM people p
 WHERE ($1 <> '' AND p.id = $1)
    OR ($2 <> '' AND lower(p.name) = lower($2))
 ORDER BY p.id
 LIMIT 2`
// Lookup implements capability.PersonSource. A name that matches more than one
// person returns *capability.AmbiguousPersonError carrying only the three
// candidate fields; it never silently picks the lowest id.
func (s *People) Lookup(ctx context.Context, q capability.PersonQuery) (projection.Person, bool, error) {
	if (q.ID == "") == (strings.TrimSpace(q.Name) == "") {
		return projection.Person{}, false, errors.New("mcpdomain: exactly one of person id or name is required")
	}
	restrict, allowed := sourceArgs(q.Sources)
	rows, err := s.db.Query(ctx, personSQL, q.ID, q.Name, restrict, allowed)
	if err != nil {
		return projection.Person{}, false, fmt.Errorf("mcpdomain: person lookup: %w", err)
	}
	defer rows.Close()
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcpdomain/  (raw -v output from the test name onward)`
```text
=== RUN   TestPeopleLookup_RestrictedWithholdsStoredAggregates
--- PASS: TestPeopleLookup_RestrictedWithholdsStoredAggregates (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.473s
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/projection/  (raw -v output from the test name onward)`
```text
=== RUN   TestPersonMarshal_WithheldAggregatesAreNullNotZero
--- PASS: TestPersonMarshal_WithheldAggregatesAreNullNotZero (0.00s)
=== RUN   TestGraphTopicMarshal_WithheldCountIsNull
--- PASS: TestGraphTopicMarshal_WithheldCountIsNull (0.00s)
=== RUN   TestAuditRoundTypesStayClosedKind
--- PASS: TestAuditRoundTypesStayClosedKind (0.00s)
```

### `TP-04-06` integration test passes — scoped count, withheld aggregates, full values for unrestricted; mutation

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06
--- PASS: TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06 (0.02s)
=== RUN   TestMCPPerson_AmbiguousNameIsReportedNotGuessed_TP_04_07
--- PASS: TestMCPPerson_AmbiguousNameIsReportedNotGuessed_TP_04_07 (0.01s)
=== RUN   TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01
    mcp_registry_operator_test.go:124: duplicate live name refused: stderr=smackerel mcp client register: mcp registry: a live client already has this display name
--- PASS: TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01 (0.01s)
=== RUN   TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09
--- PASS: TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09 (0.01s)
=== RUN   TestMCPRegistry_RemoteInferenceConfirmation_TP_08_05
```

**Supplementary host mutation harness (ad hoc, not a repo lane; repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `python3 scratchpad/mut109.py  (each mutation applied to the source, `go test -count=1` on the package, source restored)`
```text
== M7 remove source join predicate in personSQL | exit 1
--- FAIL: TestPeopleLookup_RestrictedWithholdsStoredAggregates (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcpdomain	0.398s
FAIL
```

### `TP-04-07` integration test passes — ambiguous name reported with capped candidates and no other person data (

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPPerson_AmbiguousNameIsReportedNotGuessed_TP_04_07
--- PASS: TestMCPPerson_AmbiguousNameIsReportedNotGuessed_TP_04_07 (0.01s)
=== RUN   TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01
    mcp_registry_operator_test.go:124: duplicate live name refused: stderr=smackerel mcp client register: mcp registry: a live client already has this display name
--- PASS: TestMCPRegistry_ReRegisterGetsNewIDAndNoGrants_TP_08_01 (0.01s)
=== RUN   TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09
--- PASS: TestMCPRegistry_Gate1bPerRequestAndOutage_TP_08_03_TP_08_09 (0.01s)
=== RUN   TestMCPRegistry_RemoteInferenceConfirmation_TP_08_05
    mcp_registry_operator_test.go:267: ledger before confirmation: []
--- PASS: TestMCPRegistry_RemoteInferenceConfirmation_TP_08_05 (0.01s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcpdomain/  (raw -v output from the test name onward)`
```text
=== RUN   TestPeopleLookup_AmbiguousNameReturnsCandidatesOnly
--- PASS: TestPeopleLookup_AmbiguousNameReturnsCandidatesOnly (0.00s)
=== RUN   TestPeopleLookup_RestrictedWithholdsStoredAggregates
--- PASS: TestPeopleLookup_RestrictedWithholdsStoredAggregates (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcpdomain	0.473s
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/capability/  (raw -v output from the test name onward)`
```text
=== RUN   TestPersonHandler_AmbiguousNameIsAResultWithCappedCandidates
--- PASS: TestPersonHandler_AmbiguousNameIsAResultWithCappedCandidates (0.00s)
=== RUN   TestPersonHandler_PassesSourcePredicate
--- PASS: TestPersonHandler_PassesSourcePredicate (0.00s)
PASS
ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.445s
```

### `docs/API.md` states which person and topic fields are withheld for restricted credentials and the `ambiguous`

**Command:** `grep -n 'Withheld aggregates\|Ambiguous person name\|Source-restricted credentials' docs/API.md`
```text
549:- **Source-restricted credentials.** A credential restricted to a source allow-list is not offered `smackerel_daily_brief` or `smackerel_active_topics`, because they derive from every source. A call to either is refused exactly like an ungranted toolset.
550:- **Withheld aggregates.** For a source-restricted credential, person `interaction_count` and `last_interaction` and topic `capture_count_30d` are JSON `null` and `aggregates_withheld` is `true`. The person `artifact_count` counts only artifacts from the credential's sources.
551:- **Ambiguous person name.** When a name matches more than one person, the result has `status: "ambiguous"` and a capped `candidates` list (three fields per candidate) with no `person` object. `status` is otherwise `found` or `not-found`.
```

**Command:** `git diff --stat -- docs/API.md`
```text
 docs/API.md | 11 +++++++++++
 1 file changed, 11 insertions(+)
```

**Command:** `grep -n 'aggregates_withheld\|ambiguous' docs/API.md`
```text
550:- **Withheld aggregates.** For a source-restricted credential, person `interaction_count` and `last_interaction` and topic `capture_count_30d` are JSON `null` and `aggregates_withheld` is `true`. The person `artifact_count` counts only artifacts from the credential's sources.
551:- **Ambiguous person name.** When a name matches more than one person, the result has `status: "ambiguous"` and a capped `candidates` list (three fields per candidate) with no `person` object. `status` is otherwise `found` or `not-found`.
```

**Command:** `grep -n 'aggregates_withheld\|AggregatesWithheld' internal/mcp/projection/person.go`
```text
28:	// AggregatesWithheld is true when the credential is source-restricted:
34:	AggregatesWithheld bool `json:"aggregates_withheld"`
48:		AggregatesWithheld bool    `json:"aggregates_withheld"`
51:		ArtifactCount: p.ArtifactCount, AggregatesWithheld: p.AggregatesWithheld}
52:	if !p.AggregatesWithheld {
74:	"interaction_count", "last_interaction", "artifact_count", "aggregates_withheld",
```

### `smackerel_graph_topic` withholds `capture_count_30d` as `null` with `aggregates_withheld: true` for restricte

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/projection/  (raw -v output from the test name onward)`
```text
=== RUN   TestGraphTopicMarshal_WithheldCountIsNull
--- PASS: TestGraphTopicMarshal_WithheldCountIsNull (0.00s)
=== RUN   TestAuditRoundTypesStayClosedKind
--- PASS: TestAuditRoundTypesStayClosedKind (0.00s)
=== RUN   TestPersonCandidateIsExactlyThreeFields
--- PASS: TestPersonCandidateIsExactlyThreeFields (0.00s)
=== RUN   TestResourceURI_FiveTemplatesOnly
--- PASS: TestResourceURI_FiveTemplatesOnly (0.00s)
=== RUN   TestNewOpaqueID_RejectsPIIShapes
--- PASS: TestNewOpaqueID_RejectsPIIShapes (0.00s)
```

**Command:** `grep -n 'AggregatesWithheld\|capture_count_30d' internal/mcp/projection/graph.go internal/mcpdomain/graph.go`
```text
internal/mcp/projection/graph.go:61:	CaptureCount30d int                `json:"capture_count_30d"`
internal/mcp/projection/graph.go:64:	// AggregatesWithheld is true when the credential is source-restricted:
internal/mcp/projection/graph.go:65:	// capture_count_30d is a stored cross-source counter, so it is serialised as
internal/mcp/projection/graph.go:67:	AggregatesWithheld bool `json:"aggregates_withheld"`
internal/mcp/projection/graph.go:77:		CaptureCount30d    *int               `json:"capture_count_30d"`
internal/mcp/projection/graph.go:80:		AggregatesWithheld bool               `json:"aggregates_withheld"`
internal/mcp/projection/graph.go:83:		Truncated: t.Truncated, AggregatesWithheld: t.AggregatesWithheld}
internal/mcp/projection/graph.go:84:	if !t.AggregatesWithheld {
internal/mcp/projection/graph.go:97:	GraphTopicClosedFieldSet       = []string{"topic_id", "name", "lifecycle_state", "capture_count_30d", "artifacts", "truncated", "aggregates_withheld"}
internal/mcpdomain/graph.go:72:SELECT t.id, t.name, COALESCE(t.state, ''), COALESCE(t.capture_count_30d, 0)
internal/mcpdomain/graph.go:171:			// capture_count_30d is a stored cross-source counter: withheld (null
internal/mcpdomain/graph.go:173:			t.CaptureCount30d, t.AggregatesWithheld = 0, true
```

### `TP-05-07` integration test passes — restricted withheld, unrestricted full (SCN-109-035)

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07
--- PASS: TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07 (0.02s)
=== RUN   TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03
--- PASS: TestMCPMemory_GrantVariedDiscoveryNoExistenceLeak_TP_03_03 (0.01s)
=== RUN   TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04
--- PASS: TestMCPMemory_InjectionPayloadNeverCrossesTheBoundary_TP_03_04 (0.01s)
=== RUN   TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05
--- PASS: TestMCPMemory_RemoteWithoutGrantZeroRetrieveCalls_TP_03_05 (0.01s)
=== RUN   TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06
--- PASS: TestMCPMemory_RemoteWithGrantOneRowCounterEqualsRows_TP_03_06 (0.01s)
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/projection/  (raw -v output from the test name onward)`
```text
=== RUN   TestGraphTopicMarshal_WithheldCountIsNull
--- PASS: TestGraphTopicMarshal_WithheldCountIsNull (0.00s)
=== RUN   TestAuditRoundTypesStayClosedKind
--- PASS: TestAuditRoundTypesStayClosedKind (0.00s)
=== RUN   TestPersonCandidateIsExactlyThreeFields
--- PASS: TestPersonCandidateIsExactlyThreeFields (0.00s)
```

### `docs/` configuration and metrics documentation covers the three new SST keys (`mcp.recall_query_max_chars`, `

**Command:** `grep -n 'recall_query_max_chars\|rate_limit_per_client_per_minute\|allowed_origins' docs/Operations.md`
```text
5831:`mcp.knowledge_server` in `config/smackerel.yaml` is the runtime switch. It has no fallback default: `./smackerel.sh config generate` aborts when it is absent, and `smackerel-core` refuses to start when the generated value is absent or not `true`/`false`. `mcp.audience`, `mcp.max_request_bytes`, `mcp.tool_timeout_seconds`, `mcp.active_topics_limit`, `mcp.recall_limit`, `mcp.graph_limit`, `mcp.credential_ttl_hours`, `mcp.recall_query_max_chars`, `mcp.rate_limit_per_client_per_minute` and `mcp.allowed_origins` (a JSON list, empty by owner decision) are required in the same way. Release-train intent is recorded in `config/feature-flags.next.yaml` (`mcpKnowledgeServer: true`, the owning train) and `config/feature-flags.mvp.yaml` (`false`).
5955:| `smackerel_mcp_rate_limited_total` | Requests refused with `429` by the per-client limit (`mcp.rate_limit_per_client_per_minute`). No ledger row is written. |
```

**Command:** `grep -n 'smackerel_mcp_gate1_denied_total\|smackerel_mcp_rate_limited_total' docs/Operations.md`
```text
5915:A revoked client is refused on its next request with the same `401` as a bad token, and is never resurrected. The refusal happens at gate 1, before any ledger row is written, so it is observed on `smackerel_mcp_gate1_denied_total{reason="client-not-active"}` and in the log, not in the ledger.
5954:| `smackerel_mcp_gate1_denied_total{reason}` | Requests refused before authorization, by `missing`, `wrong-audience`, `client-not-active`, `invalid`, `registry-unavailable` or `origin`. A revoked client shows here, not in the ledger. |
5955:| `smackerel_mcp_rate_limited_total` | Requests refused with `429` by the per-client limit (`mcp.rate_limit_per_client_per_minute`). No ledger row is written. |
```

**Command:** `grep -n '070_mcp_audit_round_hardening' docs/Development.md`
```text
46:- Database migrations through `070_mcp_audit_round_hardening.sql`; migrations 002-017 remain consolidated into `001_initial_schema.sql`
589:| 070 | `070_mcp_audit_round_hardening.sql` | Spec 109 audit round — recall indexes (`idx_artifacts_summary_trgm`, `idx_artifacts_recall_tsv` over title and summary only), `mcp_audit_ledger_client_idx (client_id, ts DESC)`, `BEFORE TRUNCATE` rejection on the three registry tables, and a trigger that rejects un-revoking a grant |
```

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/docfreshness/  (raw -v output from the test name onward)`
```text
=== RUN   TestDocFreshness_AllMigrationsDocumented
    doc_freshness_test.go:182: migration freshness: 53 migration files on disk, 0 undocumented
--- PASS: TestDocFreshness_AllMigrationsDocumented (0.00s)
=== RUN   TestDocFreshness_AllPromptContractsDocumented
    doc_freshness_test.go:203: prompt-contract freshness: 27 contracts on disk, 0 undocumented
--- PASS: TestDocFreshness_AllPromptContractsDocumented (0.00s)
```

**Command:** `git diff --stat -- docs`
```text
 docs/API.md         | 11 +++++++++++
 docs/Development.md |  3 ++-
 docs/Operations.md  |  8 +++++---
 3 files changed, 18 insertions(+), 4 deletions(-)
```

### Migration `070` exists with the two `artifacts` indexes, the ledger `(client_id, ts DESC)` index, the three `B

**Command:** `grep -n 'CREATE\|DROP TRIGGER' internal/db/migrations/070_mcp_audit_round_hardening.sql`
```text
16:CREATE INDEX IF NOT EXISTS idx_artifacts_summary_trgm
19:CREATE INDEX IF NOT EXISTS idx_artifacts_recall_tsv
23:CREATE INDEX IF NOT EXISTS mcp_audit_ledger_client_idx
28:DROP TRIGGER IF EXISTS mcp_clients_reject_truncate ON mcp_clients;
29:CREATE TRIGGER mcp_clients_reject_truncate
33:DROP TRIGGER IF EXISTS mcp_client_grants_reject_truncate ON mcp_client_grants;
34:CREATE TRIGGER mcp_client_grants_reject_truncate
38:DROP TRIGGER IF EXISTS mcp_client_sources_reject_truncate ON mcp_client_sources;
39:CREATE TRIGGER mcp_client_sources_reject_truncate
46:CREATE OR REPLACE FUNCTION reject_mcp_grant_unrevoke()
59:DROP TRIGGER IF EXISTS mcp_client_grants_no_unrevoke ON mcp_client_grants;
60:CREATE TRIGGER mcp_client_grants_no_unrevoke
```

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12
--- PASS: TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12 (0.01s)
=== RUN   TestMLReadiness_WaitForHealthy
    ml_readiness_test.go:56: ML sidecar became ready after 2.000599985s
--- PASS: TestMLReadiness_WaitForHealthy (2.00s)
=== RUN   TestMLReadiness_TimeoutFallback
```

**Command:** `ls internal/db/migrations | tail -3`
```text
069_mcp_client_registry.sql
070_mcp_audit_round_hardening.sql
archive
```

### `TP-08-12` integration test passes — the three trigger rejections, the legitimate revoke and re-grant paths, a

**Command:** `./smackerel.sh remote-run test integration  (raw log from the test onward; log scratchpad/int-r3.log)`
```text
=== RUN   TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12
--- PASS: TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12 (0.01s)
=== RUN   TestMLReadiness_WaitForHealthy
    ml_readiness_test.go:56: ML sidecar became ready after 2.000599985s
--- PASS: TestMLReadiness_WaitForHealthy (2.00s)
=== RUN   TestMLReadiness_TimeoutFallback
```

**Command:** `./smackerel.sh remote-run test integration WITH MUTATION applied (content_raw ILIKE re-added; trigger mcp_client_grants_no_unrevoke removed); log scratchpad/int-mut.log`
```text
=== RUN   TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12
    mcp_registry_operator_test.go:451: un-revoking a grant (revoked_at non-NULL to NULL) succeeded
--- FAIL: TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12 (0.01s)
=== RUN   TestMLReadiness_WaitForHealthy
    ml_readiness_test.go:56: ML sidecar became ready after 2.000547281s
--- PASS: TestMLReadiness_WaitForHealthy (2.00s)
=== RUN   TestMLReadiness_TimeoutFallback
    ml_readiness_test.go:85: readiness timed out after 3.001143751s (expected text fallback)
--- PASS: TestMLReadiness_TimeoutFallback (3.00s)
=== RUN   TestMLReadiness_EmptyURL
```

**Command:** `grep -n 'TRUNCATE\|unrevoke\|un-revoke' tests/integration/mcp_registry_operator_test.go`
```text
384://   - each of the three registry tables rejects TRUNCATE (the trigger exists and
405:	// Seed one client, one grant and one source so TRUNCATE has something to lose.
426:			t.Errorf("%s has no enabled BEFORE TRUNCATE trigger %s_reject_truncate (count %d, err %v)", tbl, tbl, n, err)
430:		"mcp_client_grants":   `TRUNCATE mcp_client_grants`,
431:		"mcp_client_sources":  `TRUNCATE mcp_client_sources`,
432:		"mcp_clients cascade": `TRUNCATE mcp_clients CASCADE`,
436:			t.Errorf("%s: TRUNCATE succeeded; the registry is not history-keeping", name)
438:			t.Errorf("%s: TRUNCATE refused for the wrong reason: %v", name, err)
442:		t.Fatalf("rows changed under rejected TRUNCATE: clients %d->%d grants %d->%d sources %d->%d", c0, c1, g0, g1, s0, s1)
452:	} else if !strings.Contains(err.Error(), "un-revoked") {
453:		t.Fatalf("un-revoke refused for the wrong reason: %v", err)
458:		t.Fatal("the grant is no longer revoked after the rejected un-revoke")
```

### `TP-08-13` unit test passes — resolver client mismatch refused as a bad token; mutation evidence recorded (SCN

**Supplementary host check (ad hoc host toolchain, not a repo lane; the repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `go test -v -count=1 ./internal/mcp/authz/  (raw -v output from the test name onward)`
```text
=== RUN   TestTP_08_13_ResolverAnsweringForAnotherClientIsRefusedAsBadToken
--- PASS: TestTP_08_13_ResolverAnsweringForAnotherClientIsRefusedAsBadToken (0.00s)
=== RUN   TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential
--- PASS: TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential (0.00s)
=== RUN   TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics
--- PASS: TestDerivedAcrossSourcesMarksExactlyTheBriefAndTopics (0.00s)
=== RUN   TestVerify_LegacyNoAudBearerRejected_TP_01_02
--- PASS: TestVerify_LegacyNoAudBearerRejected_TP_01_02 (0.00s)
```

**Supplementary host mutation harness (ad hoc, not a repo lane; repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `python3 scratchpad/mut109.py  (each mutation applied to the source, `go test -count=1` on the package, source restored)`
```text
== M8 drop rc.ClientID != parsed.UserID check | exit 1
--- FAIL: TestTP_08_13_ResolverAnsweringForAnotherClientIsRefusedAsBadToken (0.00s)
FAIL
FAIL	github.com/smackerel/smackerel/internal/mcp/authz	0.394s
FAIL
```

**Command:** `grep -n 'parsed.UserID' internal/mcp/authz/authz.go`
```text
220:	rc, err := v.resolver.Resolve(r.Context(), parsed.UserID, parsed.TokenID)
227:	if rc.ClientID != parsed.UserID {
```

### `docs/Operations.md` OF-5 step 4 states that a refused revoked client is observed on the gate-1 counter and in

**Command:** `grep -n 'gate1_denied\|gate 1, before any ledger' docs/Operations.md`
```text
5915:A revoked client is refused on its next request with the same `401` as a bad token, and is never resurrected. The refusal happens at gate 1, before any ledger row is written, so it is observed on `smackerel_mcp_gate1_denied_total{reason="client-not-active"}` and in the log, not in the ledger.
5954:| `smackerel_mcp_gate1_denied_total{reason}` | Requests refused before authorization, by `missing`, `wrong-audience`, `client-not-active`, `invalid`, `registry-unavailable` or `origin`. A revoked client shows here, not in the ledger. |
```

**Command:** `grep -n 'smackerel_mcp_rate_limited_total' docs/Operations.md`
```text
5955:| `smackerel_mcp_rate_limited_total` | Requests refused with `429` by the per-client limit (`mcp.rate_limit_per_client_per_minute`). No ledger row is written. |
```

**Command:** `git diff --stat -- docs/Operations.md`
```text
 docs/Operations.md | 8 +++++---
 1 file changed, 5 insertions(+), 3 deletions(-)
```

**Command:** `sed -n '/#### OF-5/,/Listing the operator/p' docs/Operations.md`
```text
#### OF-5: revoke a client
```
./smackerel.sh mcp client revoke <client-id> --reason "<why>"
./smackerel.sh mcp client list
./smackerel.sh mcp client show <client-id>
```
A revoked client is refused on its next request with the same `401` as a bad token, and is never resurrected. The refusal happens at gate 1, before any ledger row is written, so it is observed on `smackerel_mcp_gate1_denied_total{reason="client-not-active"}` and in the log, not in the ledger.
```



## bubbles.test post-audit pass (2027-01-02, HEAD 8eb39dee, independent of the implementer)

**Phase:** test · **Claim Source:** executed unless a line says otherwise · run from a clean committed `main` (`git status` empty, `HEAD == origin/main == 8eb39dee`) through `./smackerel.sh remote-run` on evo-x2 (lane=stack), one step at a time, logs in the session scratchpad. No `clean`, `down` or `deploy` was issued; the wrapper's own before/after live-stack check reported `live stack unchanged and healthy` for every run. Nothing heavy ran on the Air (only `go test` of small packages and Python text edits).

### Baseline counts and failure attribution

**Command:** `./smackerel.sh remote-run {check | lint | format --check | test unit | test integration | test e2e}`
```text
check exit=0
lint exit=0
format --check exit=0
test unit exit=0
test integration exit=1
test e2e exit=0
ALLDONE
# snapshot sha for the integration run: 8eb39dee26a10260b5bb0394e76e37aa07f92f82 (== HEAD)
# test unit: 163 Go packages ok, 0 FAIL; python 720 passed, 1 skipped, 2 deselected
# test integration (top-level results): 1339 PASS, 2 FAIL, 21 SKIP
# test e2e (top-level results): 335 PASS, 0 FAIL, 33 SKIP; exit 0
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=8eb39dee26a10260b5bb0394e76e37aa07f92f82 live=smackerel-home-lab
--- FAIL: TestSelfHostedDoesNotHardcodeModels (3.60s)
--- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
```
Attribution: the two integration failures are exactly the known baseline pair R-021 (`TestSelfHostedDoesNotHardcodeModels`, OLLAMA_MEMORY_LIMIT 20G vs 8G) and R-022 (`TestSynthesisBackfill_RepublishesStuckPendingArtifacts`, NATS err_code=10100). No other failure. The 21 integration SKIPs are browser-history, CLI passthrough, GuestHost, spec-096 and spec-074 tests; none is an MCP test (`grep -i mcp` over the SKIP lines is empty). The 33 e2e SKIPs include three `TestE2E_Spec108_CorpusEnforce_*` tests that share a TP suffix with spec 109 rows; their spec-109 namesakes (`TestE2E_MCP_*`) PASS. The e2e log line `FAIL: Services did not become healthy within 8s` is the deliberate postgres-down readiness scenario (`test_postgres_readiness_gate`) and appears identically on main; the run exits 0. Go unit SKIP inside the MCP-adjacent packages: one (`TestInitAssistantTracing_EnabledReachable_RealProvider`, real-provider gated, `cmd/core`, not an MCP test).

### Test Plan rows verified by name

Method: every `TP-NN-NN` row of `scopes.md` (79 rows) was mapped to the test functions carrying that id in their name; each mapped function was looked up as a top-level `--- PASS` in the run log of its declared type (unit: a local `go test -v` over the unit packages, since the remote unit lane is not verbose; integration and e2e: the remote logs above). Result: 71 of 79 rows have every mapped test PASS with no SKIP or FAIL; 0 rows have a failing mapped test. The eight others: `TP-06-01..04` (Scope 06 is Blocked on BUG-019-003; no tests exist, none claimed), `TP-05-06` (no function carries the id; the assertion lives in `TestMCPGraph_RealOutputAndOneScopeChallenge_TP_05_03` at `mcp_graph_toolset_test.go:322-328`, which PASSED), and three name collisions with spec-108 tests whose MCP namesake passed. Rows named in the request, by test name, all PASS:
```text
TP-01-09 TestMCPBounds_OversizeRecallQueryRefusedBeforeDataSource_TP_01_09 (integration)
TP-01-10 TestMCPBounds_PerClientRateLimit429NoLedgerRow_TP_01_10 (integration)
TP-01-11 TestTP_01_11_Gate1DenialsAreCountedByReasonAndNeverLedgered (unit)
TP-01-12 TestMCPBounds_OriginRefusedBeforeCredentialWork_TP_01_12 (integration)
TP-01-13 TestTP_01_13_FailedCallCauseIsLoggedAndNeverOnTheWire (unit)
TP-01-14 TestTP_01_14_EveryEmittedReferenceResolvesToARealHeading (unit)
TP-01-15 TestMCPBounds_OversizeBodyRefusedWithDocumentedShape_TP_01_15 (integration)
TP-02-08 TestMCPContext_DerivedToolsNotOfferedToSourceRestrictedClients_TP_02_08 (integration)
TP-03-11 TestMCPMemory_ContentRawCanaryNeverMatches_TP_03_11 (integration)
TP-03-12 TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12 (integration)
TP-03-13 TestTP_03_13_NoUndisclosedColumnInAnyStatement, TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments (unit)
TP-03-14 TestE2E_MCP_ContentRawCanaryReturnsNoMatchEnvelope_TP_03_14 (e2e-api)
TP-03-15 TestMCPMemory_RecallPlanUsesMigration070Indexes_TP_03_15 (integration)
TP-03-16 TestTP_03_16_DecodeFailuresAreLoggedNotDropped (unit)
TP-04-06 TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06 (integration)
TP-04-07 TestMCPPerson_AmbiguousNameIsReportedNotGuessed_TP_04_07 (integration)
TP-05-07 TestMCPGraph_SourceRestrictedTopicWithholdsCaptureCount_TP_05_07 (integration)
TP-08-12 TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12 (integration)
TP-08-13 TestTP_08_13_ResolverAnsweringForAnotherClientIsRefusedAsBadToken (unit)
```

### Independent mutation checks

Unit-level set: each mutation was applied to a byte-for-byte `git archive HEAD` copy of the tree (so tests that read SQL constants from disk see the edit; a first `go test -overlay` pass showed `TP-03-13` cannot see an overlay because it parses the source files from disk, so overlay results for the two SQL-text mutations were discarded and re-run on the copy), the `./internal/mcp/...` and `./internal/mcpdomain/...` packages were run, and the file was restored before the next mutation. The working tree was never edited by this set.

**Supplementary host mutation harness (ad hoc, not a repo lane; repo-lane run is ./smackerel.sh test unit, recorded in the repo-lane sections of this report):** `python3 pmut/mut2.py` (apply, `go test -count=1`, restore)
```text
== M1 content_raw predicate re-added | exit 1 | compiled=True
   FAIL TestTP_03_13_NoUndisclosedColumnInAnyStatement
== M2 ORDER BY content_raw | exit 1 | compiled=True
   FAIL TestTP_03_13_NoUndisclosedColumnInAnyStatement
== M3 MaxBytesReader removed | exit 1 | compiled=True
   FAIL TestTP_01_15_OversizeBodyRefusedNoHandlerNoRow
== M4 rate limiter global key | exit 1 | compiled=True
   FAIL TestRateLimit_PerClient429NoLedgerRow
== M5 Origin check dropped | exit 1 | compiled=True
   FAIL TestTP_01_11_Gate1DenialsAreCountedByReasonAndNeverLedgered
   FAIL TestTP_01_12_OriginRefusedBeforeCredentialWork
== M6 failed-call log dropped | exit 1 | compiled=True
   FAIL TestTP_01_13_FailedCallCauseIsLoggedAndNeverOnTheWire
== M7a DerivedAcrossSources filter dropped (authorize decision) | exit 1 | compiled=True
   FAIL TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential
== M7b DerivedAcrossSources filter dropped (denial reason text) | exit 0 | compiled=True
   *** SURVIVED (unit level) ***
== M7c DerivedAcrossSources filter dropped (listing) | exit 1 | compiled=True
   FAIL TestTP_02_08_DerivedAcrossSourcesToolsNotOfferedToRestrictedCredential
== M8a personSQL source predicate made a no-op | exit 0 | compiled=True
   *** SURVIVED (unit level) ***
== M8b personSQL source join removed | exit 1 | compiled=True
   FAIL TestPeopleLookup_RestrictedWithholdsStoredAggregates
== M9 resolver ClientID check dropped | exit 1 | compiled=True
   FAIL TestTP_08_13_ResolverAnsweringForAnotherClientIsRefusedAsBadToken
```
Two survivors, both diagnosed:
1. `M7b` (operator-log reason for a withheld derived tool): no test read `Decision.Operator` for that case. Closed by the new `internal/mcp/authz/post_audit_test.go` `TestTP_02_08_OperatorReasonNamesTheSourceRestrictionAxis`; re-running M7b against it FAILS it (see below).
2. `M8a` (personSQL source predicate made a no-op): the SQL executes only against Postgres, so a unit test cannot see it by design. It is closed at integration level by `TP-04-06` in the scratch run below.

`M7b` re-check with the new test (same apply-and-restore on the copy): `--- FAIL: TestTP_02_08_OperatorReasonNamesTheSourceRestrictionAxis`, exit 1.

Integration-level scratch run: the working tree was edited with three mutations (`M2` ORDER BY `content_raw`, `M8a` personSQL source predicate no-op, `M10` un-revoke trigger removed from migration 070), `./smackerel.sh remote-run test integration` snapshotted it (snapshot sha differs from HEAD, proving the mutated tree was what ran), the three files were restored immediately after the snapshot line appeared, and `sha256sum` of the three files matched the pre-mutation values (`git status` empty, `git diff` empty). Results, top-level: 1336 PASS, 5 FAIL, 21 SKIP; the five failures are the two baseline ones plus exactly the three expected kills, each attributable to one mutation; `TP-03-11` (predicate canary) still PASSES under `M2`, as it should:
```text
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=69e4bd7c91957f5c9ba449ead2f83de32712f8f0 live=smackerel-home-lab
--- FAIL: TestSelfHostedDoesNotHardcodeModels (4.65s)
--- FAIL: TestSynthesisBackfill_RepublishesStuckPendingArtifacts (0.01s)
--- FAIL: TestMCPMemory_OrderingIsNotAnOracleOverContentRaw_TP_03_12 (0.02s)
--- FAIL: TestMCPPerson_SourceRestrictedCountScopedAggregatesWithheld_TP_04_06 (0.02s)
--- FAIL: TestMCPRegistry_Migration070HardeningAndIndexes_TP_08_12 (0.01s)
FAIL	github.com/smackerel/smackerel/tests/integration	34.425s
```

### Scenario-specific regression E2E for the audit-round bounds, Origin and gate-1 counter (Scope 01 DoD item)

New file `tests/e2e/mcp/mcp_bounds_e2e_test.go`, `TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030`, five subtests against the live disposable stack (real HTTP to the core, real minted credentials, bounds read from the generated test env, ledger rows read from the live Postgres, counters read from the live `/metrics`): oversize request body (HTTP 200 + JSON-RPC -32600 with a null id, no ledger row, and the same request at exactly the bound is served as control); oversize recall query (-32602; exactly-at-bound served); the (limit+1)th call is 429 with `Retry-After` 1..60, no ledger row, `smackerel_mcp_rate_limited_total` +1, a second client unaffected; a foreign `Origin` is 403 with no body detail, no challenge, no ledger row, `gate1_denied{reason="origin"}` +2, and the same credential with no Origin is served; each gate-1 denial (`missing`, `wrong-audience`, `invalid`) moves only its own reason counter by one. Adversarial RED: with `M3` (MaxBytesReader removed), `M4` (limiter keyed globally) and `M5` (Origin check dropped) applied to the tree before the snapshot, three subtests FAIL and the two unaffected subtests PASS; restored and verified (sha256 equal). GREEN on the unmutated code: all five PASS, and the whole `test e2e` lane exits 0 with 336 PASS / 0 FAIL / 33 SKIP (baseline 335 + the new test).

**Command (RED, mutated snapshot):** `./smackerel.sh remote-run test e2e`
```text
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=46873cbbce5653bf6f67febbf37c5eb3aa309fd8 live=smackerel-home-lab
    mcp_bounds_e2e_test.go:124: oversize body = 200 {"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{\"source_kind\":\"vague_recall_set\",\"retrieval_strategy\":\"vague_recall\",\"retrieval_reason\":\
    mcp_bounds_e2e_test.go:146: ledger rows 1 -> 3 after over-bound queries (invalid-arguments refusals are ledgered by design)
    mcp_bounds_e2e_test.go:162: in-budget: not JSON: invalid character 'o' in literal true (expecting 'r') "too many requests\n"
    mcp_bounds_e2e_test.go:214: statuses 429 / 401, want 403 for both
```
**Command (GREEN, unmutated code plus the new test):** `./smackerel.sh remote-run test e2e` (exit 0)
```text
remote-run: host=root@100.106.147.105 dir=~/smackerel-dev/main-ops lane=stack snapshot=603ce71dc665cab3fa05a4d34d814543b2ed4b3f live=smackerel-home-lab
ok  	github.com/smackerel/smackerel/tests/e2e	209.591s
--- PASS: TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030 (0.12s)
    --- PASS: TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030/oversize_request_body_is_refused_with_the_documented_shape_and_writes_no_row_(SCN-109-029) (0.03s)
    --- PASS: TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030/oversize_recall_query_is_invalid_params,_the_bound_itself_is_served_(SCN-109-029) (0.01s)
    --- PASS: TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030/the_(limit+1)th_call_is_429_with_Retry-After,_writes_no_row,_moves_the_counter,_and_another_client_is_unaffected_(SCN-109-029) (0.03s)
    --- PASS: TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030/a_foreign_Origin_is_refused_403_before_credential_work,_with_no_detail,_no_challenge_and_no_row_(SCN-109-030) (0.01s)
    --- PASS: TestE2E_MCP_BoundsOriginGate1Regression_SCN_109_029_030/each_gate-1_denial_moves_its_own_reason_counter_by_exactly_one_and_writes_no_row_(SCN-109-030) (0.05s)
ok  	github.com/smackerel/smackerel/tests/e2e/mcp	2.522s
ok  	github.com/smackerel/smackerel/tests/e2e/mcp	0.009s [no tests to run]
ok  	github.com/smackerel/smackerel/tests/e2e/mcp	0.011s [no tests to run]
# whole lane: 336 PASS, 0 FAIL, 33 SKIP, exit=0, live stack unchanged and healthy
```
The RED run used the name `..._TP_01_16` before the test was renamed to `..._SCN_109_029_030` (the DoD item has no Test Plan row, so no TP id is invented); the GREEN run is the renamed test. The scope 01 DoD item is ticked on this evidence. A Test Plan row and a `scenario-manifest.json` `linkedTests` entry for SCN-109-029 and SCN-109-030 are planning content and are routed to `bubbles.plan`.

### Guards

Traceability guard before this pass: `RESULT: PASSED (0 warnings)`, 37 scenarios, 79 test rows, 37 mapped to DoD, 37 report evidence references. State-transition guard before this pass: `verdict: FAIL`, 23 failures, 3 warnings (blockingCode DELIVERY_COMPLETION_FAILED): scenario states not receipt-derived, 8 scopes not Done, 12 specialist phases not recorded, artifact lint, G021 near-duplicate evidence blocks, G082/G128 cap authority, G090 retro health, G095 discovered-issue disposition. This is the expected uncertified state; this pass writes no `certification.*` and does not attempt to clear those gates.

Guards re-run after this pass's edits (new e2e test, new authz unit test, this section, the scope 01 DoD tick): traceability guard `RESULT: PASSED (0 warnings)` with the same counts (37 scenarios, 79 test rows, 37 mapped, 37 report evidence references, 0 unmapped); state-transition guard `verdict: FAIL`, 23 failures, 3 warnings, failed gates unchanged (G057, G022, G021, G082, G128, G090, G095). The G021 finding is the pre-existing near-duplicate pair (blocks 17 and 19 of 155, 25 of 29 lines shared); it is not in the evidence this pass added and is left for `bubbles.plan` / `bubbles.implement`. Verdict for this pass: no failure attributable to spec 109; every named Test Plan row ran and passed with no skip; every requested mutation is now killed by a test (two survivors found and closed: one by a new unit test, one by the integration test `TP-04-06`); the Scope 01 regression E2E DoD item is ticked on real RED/GREEN evidence. Nothing here is certification: no `certification.*` was written and no scope was promoted.

## bubbles.validate certification assessment (2027-01-02, HEAD cda17fc9)

**Verdict: NOT CERTIFIABLE.** No scope is Done. Spec status stays in_progress.

| Check | Command | Result |
|-------|---------|--------|
| Unit lane | `./smackerel.sh remote-run test unit` | exit 0, 163 `ok` package lines, 0 FAIL, internal/mcp/* all ok |
| Artifact lint | `bash .github/bubbles/scripts/artifact-lint.sh specs/109-mcp-knowledge-server` | exit 0 |
| Traceability | `bash .github/bubbles/scripts/traceability-guard.sh specs/109-mcp-knowledge-server` | exit 0, 37/37 scenarios mapped |
| Transition guard | `bash .github/bubbles/scripts/state-transition-guard.sh specs/109-mcp-knowledge-server` | exit 1, failureCount 21 (profile delivery-completion-v1, target done); failed gates G057 G022 G082 G128 G090 G095 |
| DoD count | scopes.md | 152 ticked, 15 open (Scope 06: 11, Scope 08: 4) |

Blockers to spec-level done: Scope 06 Blocked (BUG-019-003); Scope 08 four open DoD items; owner decisions OD-109-OWNER-1 and OQ-SC05-1 open (not decided here); scenario states are PLANNED because no receipt log exists; audit verdict on record is REWORK_REQUIRED with no re-audit; phase records for regression, simplify, gaps, harden, stabilize, security, chaos, docs, validate, audit absent.

## bubbles.audit re-audit (2027-01-02, HEAD d6da6a81, Scopes 01-05, 07, 08, 09; 06 Blocked)

**Phase:** audit. **Agent:** bubbles.audit. **Mode:** read-only on code, state.json and certification.*; this section of `report.md` is the only artifact written. **Profile:** `delivery-completion-v1`. **Certification:** none issued. Specs 114-118 untouched.

**Verdict: REWORK_REQUIRED (delivery).** The HIGH finding (F-109-AUD-02) is closed and proven by mutation; the security spine stands. The delivery is still not shippable because Scope 08 keeps four open DoD items (F-109-AUD-01, unchanged) and the re-audit found one new medium defect (F-109-AUD2-01) that defeats the query-length bound delivered for F-109-AUD-07. No fabrication and no evidence-integrity violation was found.

Binding: the dispatch echo (sessionId wf109-20261216, decisionId rb:wf109-20261216:1, controlRevision 1) was taken as stated; `repository-binding.sh validate-packet` needs `--session-control-file`, which this invocation was not given (F-109-AUD2-10, carries F-109-AUD-17).

### How this was verified (independent of the implementer)

- Read: `internal/mcpdomain/{corpus,person,graph}.go`, `internal/mcp/transport/transport.go`, `internal/mcp/authz/authz.go`, `internal/mcp/capability/{memory,context}.go`, `internal/mcp/projection/{person,graph}.go`, `internal/metrics/mcp.go`, `cmd/core/wiring_mcp.go`, `scripts/commands/config.sh`, `config/smackerel.yaml`, migration `070`, `docs/API.md` (Request limits section), `docs/Operations.md` (OF-4, metrics), design.md 11.x.
- Guards: `artifact-lint.sh specs/109-mcp-knowledge-server` -> `Artifact lint PASSED.`; `traceability-guard.sh` -> `RESULT: PASSED (0 warnings)`. `git status` empty at start and at end of the audit; `HEAD == origin/main == d6da6a81` (fetched).
- Supplementary host check (ad hoc, not a repo lane): `go test -count=1 ./internal/mcp/... ./internal/mcpdomain/...` on a `git archive HEAD` copy: every package `ok` (mcp, audit, authz, capability, projection, refusal, registry, registry/opcli, transport, mcpdomain). Integration and e2e lanes were NOT re-run here (no remote stack run in this audit); their results are taken from the bubbles.test post-audit section and marked as such below.
- Mutation spot-checks, run only on the archive copy (repo files unchanged, verified by `git status`):

| Mutation (archive copy) | Result |
|---|---|
| Origin check neutralised (`&& false`) | KILLED: `TestTP_01_11_Gate1DenialsAreCountedByReasonAndNeverLedgered`, `TestTP_01_12_OriginRefusedBeforeCredentialWork` |
| Limiter window never expires | KILLED: `TestRateLimit_PerClient429NoLedgerRow` |
| Limiter block moved AFTER `io.ReadAll` (429 no longer before body read) | **SURVIVED** at unit level (F-109-AUD2-02) |
| `Retry-After` 1 s floor removed | **SURVIVED** at unit level (F-109-AUD2-02) |
| Topic `AggregatesWithheld` set false | SURVIVED at unit level; covered only by integration `TP-05-07` (SQL/DB path, by design) |
| Padded recall query (900000 spaces + `pricing` + 100000 spaces) into `recallHandler(src, 10, 256)` | no refusal; the source spy received `len(q.Query) = 1000007` (F-109-AUD2-01) |

The mutations that the bubbles.test pass already ran (content_raw in predicate and ORDER BY, MaxBytesReader, global limiter key, failed-call log, DerivedAcrossSources, resolver ClientID) were not repeated; their results are taken from that section.

### One-to-one disposition of the prior findings

| Prior ID | Disposition | Evidence |
|---|---|---|
| F-109-AUD-01 | **STILL OPEN** (blocking) | `scopes.md` lines 3382, 3664, 3666, 3684 are still `- [ ]`; Scope 08 status "25 of 29 DoD ticked". `state.json` `scope08Progress` now agrees (25/29, four listed). Needs a live `./smackerel.sh mcp` run, a rollback verification, a corrected Shared Infrastructure clause and an executed OF-1..OF-5 runbook. |
| F-109-AUD-02 (HIGH) | **CLOSED** | `internal/mcpdomain/corpus.go:54-69` (`recallIDsSQL`): predicate and ORDER BY reference `title` and `summary` only; `content_raw` is absent from the statement. Tests `TP-03-11..15`; mutations M1 and M2 killed (bubbles.test section). `docs/API.md` states recall matches title and summary only. |
| F-109-AUD-03 | **CLOSED, residual F-109-AUD2-06 and -07** | `authz.go:293,341,377` (`DerivedAcrossSources && SourceRestricted()` in Gate2, operatorReason, GrantedStatuses), set on `context.go:109,131`; `personSQL` recomputes `artifact_count` in SQL with the source predicate (`LEFT JOIN artifacts`, NULL source fails `ANY`); `person.go` and `graph.go:169-173` withhold aggregates; `projection/person.go` `MarshalJSON` emits JSON `null` plus `aggregates_withheld:true`, matching design 11.2. `TP-02-08`, `TP-04-06`, `TP-05-07` (integration results from bubbles.test). M7a, M7c, M8b killed; M7b and M8a closed by the new tests. |
| F-109-AUD-04 | **CLOSED** | `transport.go:failedCall` logs `slog.Error("mcp tool call failed", client_id, toolset, tool, outcome, trace_token, request_id, cause)`; cause is not on the wire or in the ledger. `TP-01-13`, M6 killed. New low issue on the logged `request_id` field: F-109-AUD2-03. |
| F-109-AUD-05 | **CLOSED** | `transport.go` `ExecutionFailureReference = docs/Operations.md — "Reading the audit ledger (OF-4)"`; heading exists at `docs/Operations.md:5930`; `TP-01-14`. Doc gap on where the cause lives: F-109-AUD2-04. |
| F-109-AUD-06 | **CLOSED** | `transport.go:235` `http.MaxBytesReader`; `TP-01-15` and e2e `SCN_109_029_030`; M3 killed; `docs/API.md` request-limits section states the 200 / -32600 / null-id shape. |
| F-109-AUD-07 | **PARTLY CLOSED, reopened as F-109-AUD2-01** | Delivered and verified: SST keys fail loud (`wiring_mcp.go:171-187`, `config.sh:1984-1986` and `:?` at `2935-2937`, no `:-` default for any MCP key), recall `maxLength` generated from the key (`memory.go:150`), per-client limiter, indexes in 070. Not delivered: the bound is checked on the trimmed query but the untrimmed query is sent to SQL (`memory.go:241` checks the trimmed `q`, `memory.go:257` passes `Query: in.Query`), so the bound is bypassable with whitespace padding up to `max_request_bytes`. |
| F-109-AUD-08 | **CLOSED** | `state.json` `execution.scope0xProgress` and `certification.scopeProgress` reconciled by commit d6da6a81; Scope 08 lists its four open items; counts match `scopes.md` (25/29). |
| F-109-AUD-09 | **CLOSED** | design.md 10.0 rows relabelled Historical (commit 67e64e77). Not re-opened. |
| F-109-AUD-10 | **CLOSED as decided; residual accepted per design 11.4** | `070_mcp_audit_round_hardening.sql`: ledger `(client_id, ts DESC)` index, `BEFORE TRUNCATE` triggers on the three registry tables (function `reject_mcp_registry_delete` raises unconditionally, so it works for the statement-level TRUNCATE trigger), `BEFORE UPDATE` trigger blocks `revoked_at` non-NULL to NULL; `TP-08-12` and integration mutation M10 (bubbles.test). The app role can still DISABLE/DROP triggers: accepted residual (design 11.4, 11.5). Note F-109-AUD2-08. |
| F-109-AUD-11 | **CLOSED** | `metrics/mcp.go:68-77` `MCPGate1Denied{reason}`; the reason set is the closed six-value list (`missing`, `wrong-audience`, `client-not-active`, `invalid`, `registry-unavailable`, `origin`) pre-registered in `init`; `gate1Reason` returns only those five and `reasonOrigin` is a constant, so label cardinality is fixed at 6. `docs/Operations.md:5915,5954`. `TP-01-11`. |
| F-109-AUD-12 | **CLOSED** | `corpus.go:165-190` logs artifact id and failure class (never the stored value) for undecodable topics and entities; `TP-03-16`. |
| F-109-AUD-13 | **CLOSED** | `personSQL` `ORDER BY p.id LIMIT 2`; `Lookup` returns `AmbiguousPersonError` with three candidate fields; `TP-04-07`; documented in `docs/API.md`. |
| F-109-AUD-14 | **CLOSED** | `TP-08-13` `TestTP_08_13_ResolverAnsweringForAnotherClientIsRefusedAsBadToken`; M9 killed. |
| F-109-AUD-15 | **CLOSED (Origin) and ACCEPTED RESIDUAL (batch)** | Origin check `transport.go` (before `Verify`, 403 with no detail, counted under `origin`), `TP-01-12`, MB killed in this audit; batch arrays accepted per design 11.4 and stated in `docs/API.md`. Note F-109-AUD2-08. |
| F-109-AUD-16 | **ACCEPTED RESIDUAL** | Issuer literal follows the repo-wide convention; unchanged; not an MCP regression. |
| F-109-AUD-17 | **STILL OPEN (process)** | See F-109-AUD2-10. |

### New findings (F-109-AUD2-NN)

| ID | Severity | Location | Finding | Route |
|---|---|---|---|---|
| F-109-AUD2-01 | medium | `internal/mcp/capability/memory.go:241,257` (`recallHandler`), `internal/mcpdomain/memory.go:74-76`, `corpus.go` `VagueRecallFor` | The length bound is enforced on `q := strings.TrimSpace(in.Query)` but the call passes `Query: in.Query` (untrimmed), and the schema `maxLength` is not enforced server-side (the handler is the control). A query of 900000 spaces, `pricing` and 100000 spaces passes the bound (spy source saw 1000007 bytes) and reaches SQL as `$1`/`$2` (trigram `%`, two `ILIKE`, `websearch_to_tsquery`) at up to `max_request_bytes`, which is the DoS vector F-109-AUD-07 set out to close. The existing test comment "padding cannot smuggle the bound" (`memory_test.go:273`) checks only that a padded short query is accepted, not what the source receives. | bubbles.implement (pass the trimmed `q` to the source), bubbles.test (adversarial: source spy asserts the received query is trimmed and within the bound) |
| F-109-AUD2-02 | low | `transport.go` limiter placement; `transport_test.go` | Unit-level survivors: moving the limiter after `io.ReadAll` (design 11.3 says 429 is decided before the body is read) and removing the `Retry-After` 1 s floor both leave the unit suite green. The ordering is unpinned below the e2e lane. | bubbles.test |
| F-109-AUD2-03 | low | `transport.go:failedCall`, field `request_id` | The log field is the raw client-supplied JSON-RPC `id` (`json.RawMessage`), unbounded up to `mcp.max_request_bytes` (1 MiB), so one authenticated client can make a single log record 1 MiB (30 per minute per client). No secret, token or PII is logged anywhere on the failure path (`cause` is a wrapped source error; bearer and credential are not logged; `dec.Operator` carries no client text). | bubbles.implement (truncate or omit the id in the log) |
| F-109-AUD2-04 | low | `docs/Operations.md` OF-4, `transport.go` remediation text | The envelope tells the client to "read the MCP audit ledger for this client", but the ledger holds only the closed outcome; the cause is in the core log line `mcp tool call failed`, which the doc never names (`grep` in `docs/` is empty). The reference resolves, but it points the operator to the wrong place for the cause. | bubbles.docs |
| F-109-AUD2-05 | low | `docs/API.md` Failure semantics table | The table lists no HTTP-level outcomes added this round: `403` (Origin), `429` (plain-text body, not JSON-RPC, with `Retry-After`), `503` (registry unreadable). The Request-limits section covers 403 and 429 but not the non-JSON body or 503. | bubbles.docs |
| F-109-AUD2-06 | medium (decision) | `opcli.go` `source remove`; `authz.go:131` `SourceRestricted() = len(AllowedSources) > 0` | Removing the last active source of a client silently turns a source-restricted client into an UNRESTRICTED one (whole corpus, plus the two derived tools reappear). That is the design 11.2 definition of "unrestricted", but the operator gets no warning or confirmation (`opcli.go:728-735` prints "source ... removed"), so a narrowing step can widen access. | bubbles.design (ratify or require a guard), then bubbles.implement / bubbles.docs |
| F-109-AUD2-07 | low (decision) | `personSQL`, `topicSQL`, `nodeSQL` | People and topics are not source-scoped entities: a source-restricted client can resolve any person (name, organization, and ambiguous-candidate lists) and any topic (name, state), including those that exist only through other sources; only artifact-derived counts and lists are filtered. Not covered by design 11.2. | bubbles.design (ratify or scope) |
| F-109-AUD2-08 | low | `transport.go` Origin check; `registry` | Origin is compared as an exact string with no normalisation or validation of configured entries (trailing slash, case). Fail-closed, so no exposure. Separately, `mcp_client_sources.removed_at` and a revoked `revoked_at` value remain directly UPDATE-able (only un-revoke is blocked). | bubbles.docs (state the exact form); accepted otherwise |
| F-109-AUD2-09 | accepted residual (design 11.3, 11.5) | `transport.go` `rateLimiter` | The bucket is per process. Memory: one slice of at most `limit` timestamps per registered client id, never evicted; bounded by operator-registered clients because only requests that pass gate 1 are counted, so an unauthenticated sender cannot grow it. An authenticated client over the limit still costs one registry read per request (gate 1b precedes the limiter by design). The 429 is decided before the body is read (code, not unit-pinned: F-109-AUD2-02). | none |
| F-109-AUD2-10 | low (process) | invocation binding | `validate-packet` could not run without a session-control file (same as F-109-AUD-17). | orchestrator |

Checks that passed with no finding: recall SQL has no `content_raw` in predicate or ORDER BY and the `tsvector` expression is textually identical to index `idx_artifacts_recall_tsv` (`title` is `NOT NULL`, `COALESCE(summary, '')`); the source predicate sits in the WHERE before ORDER BY and LIMIT in recall, records, graph neighbours and topic artifacts; limiter is keyed by `cred.ClientID` (never IP, header or body text); Origin is refused before `Verify` and before any body read, with no detail and no challenge, and a request without Origin is unaffected; gate-1 label cardinality is closed at six; SST keys are read with no default in `config.sh` (`required_value`, `${VAR:?}`), `wiring_mcp.go` (`requiredPositiveInt`, `requiredStringList`, `[]` explicit) and the runtime refuses to start otherwise; `docs/API.md` Request-limits section matches the code for Origin (403, before credential), rate limit (429, `Retry-After`, no ledger row), oversize body (200 / -32600 / null id), batch (-32700), withheld aggregates and the recall bound; `docs/Operations.md` metric rows match `metrics/mcp.go`; `docs/Development.md` lists migration 070 accurately.

### Per-scope verdicts

| Scope | Verdict | Basis |
|---|---|---|
| 01 Foundation | SHIP_WITH_NOTES | AUD-06, -11, -14, -15 closed with mutation evidence; notes: F-109-AUD2-02, -03, -08, -09. |
| 02 context toolset | SHIP_WITH_NOTES | AUD-03 (context tools) and AUD-04 closed; note F-109-AUD2-06. |
| 03 memory-read | SHIP_WITH_NOTES | D2 conformance restored (AUD-02 closed). F-109-AUD2-01 is a required fix before certification because the documented bound is defeated. |
| 04 person-context | SHIP_WITH_NOTES | AUD-03, -13 closed; notes F-109-AUD2-06, -07. |
| 05 graph-read | SHIP_WITH_NOTES | AUD-03 closed; note F-109-AUD2-07. |
| 06 hospitality-read | BLOCKED | BUG-019-003 unchanged; not re-audited. |
| 07 docs, config, flags | SHIP_WITH_NOTES | AUD-05, -08, -09 closed; notes F-109-AUD2-04, -05, -08. |
| 08 operator surface | BLOCKED | F-109-AUD-01 (four open DoD items) unchanged. |
| 09 flag-projection parity | SHIP | No production change; not affected by this round. |

### Spot-Check Recommendations

1. Padded recall query (F-109-AUD2-01): send a 1 MiB whitespace-padded query through a live `smackerel_recall` and watch statement time and the bytes the source receives; the unit proof here is a spy, not the database.
2. `TP-05-07` and `TP-04-06` are integration-level proofs of withheld aggregates (unit mutation ME survives by design): re-run one of them against the live stack and read the JSON, not the test verdict.
3. Migration 070 on a large corpus: index creation takes a write lock on `artifacts`; confirm the maintenance-window note is followed before deploy.
4. F-109-AUD2-06: on a disposable client, remove its only source and run `client effective` to see the tool list widen.
5. Evidence blocks labelled `Claim Source: interpreted` were not found in the audit-round sections; the host `go test` output in this section is supplementary and not a repo lane.

## RESULT-ENVELOPE

```json
{
  "agent": "bubbles.audit",
  "roleClass": "certification",
  "outcome": "route_required",
  "featureDir": "specs/109-mcp-knowledge-server",
  "scopeIds": ["01","02","03","04","05","07","08","09"],
  "dodItems": [],
  "scenarioIds": [],
  "artifactsCreated": [],
  "artifactsUpdated": ["report.md"],
  "evidenceRefs": ["report.md#bubbles-audit-re-audit-2027-01-02-head-d6da6a81-scopes-01-05-07-08-09-06-blocked"],
  "nextRequiredOwner": "bubbles.implement",
  "packetRef": "F-109-AUD-01,F-109-AUD2-01",
  "blockedReason": null
}
```

## ROUTE-REQUIRED

- F-109-AUD-01 (Scope 08 four open DoD items), F-109-AUD2-01, F-109-AUD2-03: bubbles.implement
- F-109-AUD2-01 (adversarial test), F-109-AUD2-02: bubbles.test
- F-109-AUD2-04, -05, -08: bubbles.docs
- F-109-AUD2-06, -07: bubbles.design (ratify or require a guard / scope), then bubbles.implement
- F-109-AUD2-10 (and F-109-AUD-17): orchestrator

## Discovered Issues

| Date | Item | Disposition | Reference |
|------|------|-------------|-----------|
| 2027-01-02 | Integration failures TestSelfHostedDoesNotHardcodeModels and TestSynthesisBackfill_RepublishesStuckPendingArtifacts; config generate model-envelope error for `muse-glimmer:30b` (report.md line 437) | Pre-existing on main and baseline, unrelated to spec 109 (no MCP code touched); not fixed here | R-021, R-022, commit 44244dfd, report.md section "Remote-host integration and e2e runs, baseline vs main" |


## bubbles.implement re-audit remediation (2027-01-02, F-109-AUD2-01 to -05, -08; -06 and -07 documented only)

**Phase:** implement
**Claim Source:** executed (every command below was run in this session; outputs are quoted from the logs named)
**Binding:** dispatch echo taken as stated (sessionId wf109-20261216, decisionId rb:wf109-20261216:1, controlRevision 1). `bubbles/scripts/repository-binding.sh` is not present in this checkout, so `preflight` / `validate-packet` could not run (same root as F-109-AUD2-10). Mode ceiling: `workflowMode: full-delivery`, `statusCeiling: done`, so implementation is permitted.
**Commits:** `21a57ab9` (code and tests), `f11c47fd` (docs). Verified: `git ls-remote origin refs/heads/main` equals `git rev-parse HEAD` (`f11c47fd602f668442697d92c55b271d40a8bfc8`).

### Finding dispositions

| Finding | Disposition | Change |
|---------|-------------|--------|
| F-109-AUD2-01 | fixed | `internal/mcp/capability/memory.go` `recallHandler`: `q := strings.TrimSpace(in.Query)` is bounded AND passed (`MemoryQuery{Query: q, ...}`); the untrimmed value no longer reaches the source or SQL. |
| F-109-AUD2-02 | tests added | `TestAUD2_02_RateLimitRefusalHappensBeforeTheBodyIsRead`, `TestAUD2_02_RetryAfterIsAtLeastOneSecondAndRoundsUp` (5 sub-cases). See the M4 note: the floor line is an equivalent mutant. |
| F-109-AUD2-03 | fixed | `transport.go` `loggableID`: the logged id is cut to 128 bytes at a rune boundary and marked `...(truncated)`; `maxLoggedIDBytes = 128`. |
| F-109-AUD2-04 | docs | `docs/Operations.md` "Reading the audit ledger (OF-4)" names the core log line `mcp tool call failed` as the place of the cause, its fields, how to match it to a ledger row, and the 128-byte `request_id`. The heading is unchanged, so TP-01-14 still resolves. |
| F-109-AUD2-05 | docs | `docs/API.md` Failure semantics table gains three rows: `403` (Origin), `429` (plain-text body, `Retry-After`, before the body is read, no ledger row), `503` (registry unreadable). The recall bullet now says the trimmed query is the one searched. |
| F-109-AUD2-08 | docs | `docs/API.md` Origin bullet: exact string match, no normalisation (scheme, host, port, case, trailing slash), fail closed, no `Origin` header means no check. The two UPDATE-ability notes (`removed_at`, a set `revoked_at` value) are not documented as guarantees; they were accepted by the audit and are unchanged. |
| F-109-AUD2-06 | NOT changed (design decision) | Behaviour unchanged. `docs/Operations.md` (after the `source add` block) and `docs/API.md` (new bullet) now state the current behaviour: an empty allow-list is unrestricted, so removing the last source widens the client, with no warning. |
| F-109-AUD2-07 | NOT changed (design decision) | Behaviour unchanged. Same two doc places state that people and topics are not source-scoped entities. |
| F-109-AUD2-09 | none (accepted residual) | The 429-before-body-read ordering is now unit-pinned (AUD2-02). |
| F-109-AUD2-10 | not actionable here | Orchestrator item. |

### RED before the fix (tests written first, run against the unfixed code)

```
$ go test ./internal/mcp/capability ./internal/mcp/transport
--- FAIL: TestAUD2_01_RecallPassesTheTrimmedBoundedQueryToTheSource (0.01s)
    memory_test.go:310: the source received 1000007 bytes, want the trimmed "pricing"
FAIL	github.com/smackerel/smackerel/internal/mcp/capability	0.419s
--- FAIL: TestAUD2_03_FailureLogBoundsTheClientSuppliedRequestID (0.01s)
    audit_round_test.go:519: logged request_id is 400002 bytes, want 1..160
FAIL	github.com/smackerel/smackerel/internal/mcp/transport	1.052s
```

`TestAUD2_02_*` passed on the unfixed code by design: F-109-AUD2-02 is a missing pin on behaviour that was already correct, so its proof is the mutation table below, not a RED.

### GREEN after the fix

```
$ go test -count=1 -v -run AUD2 ./internal/mcp/capability ./internal/mcp/transport
--- PASS: TestAUD2_01_RecallPassesTheTrimmedBoundedQueryToTheSource (0.00s)
ok  	github.com/smackerel/smackerel/internal/mcp/capability	0.330s
--- PASS: TestAUD2_02_RateLimitRefusalHappensBeforeTheBodyIsRead (0.00s)
--- PASS: TestAUD2_02_RetryAfterIsAtLeastOneSecondAndRoundsUp (0.00s)
    --- PASS: .../one_nanosecond_left, half_a_second_left, exactly_one_second_left, one_and_a_bit_seconds_left, a_full_window_left
--- PASS: TestAUD2_03_FailureLogBoundsTheClientSuppliedRequestID (0.00s)
ok  	github.com/smackerel/smackerel/internal/mcp/transport	0.335s
$ go vet ./internal/mcp/... -> ok; gofmt -l internal/mcp -> 0 files
```

The adversarial recall test (`TestAUD2_01_...`) sends 900000 spaces + `pricing` + 100000 spaces (source must receive exactly `pricing`), mixed whitespace (tab, newline, NBSP, em space, CR), a multibyte boundary (256 two-byte runes = 512 bytes, padded, is served and arrives unpadded; 257 runes padded is refused before the source, call count unchanged), and 1000 spaces (refused). The id test sends a 200000-rune (400002 byte) JSON-RPC id and a normal id (`7`, logged verbatim).

### Mutation proof (each applied to a backup copy, the file restored after each run)

| Mutation | Result |
|----------|--------|
| M1 pass `in.Query` (untrimmed) to the source | KILLED: `memory_test.go:310: the source received 1000007 bytes, want the trimmed "pricing"` |
| M2 bound on `in.Query` instead of `q` | KILLED: `a padded short query must be served ... input-schema-violation` |
| M3 limiter block moved after `io.ReadAll` | KILLED: `audit_round_test.go:442: the transport read 52 body bytes before refusing with 429` |
| M4 `if secs < 1 { secs = 1 }` floor removed | **SURVIVES, equivalent mutant.** `allow` keeps only hits with `t.After(cutoff)`, so `retry = live[0]+window-now` is strictly positive whenever the request is refused; the ceiling step (`secs++` on any remainder) then already gives at least 1. The floor line is unreachable defensive code; no input can distinguish it. It is not removed (no behaviour change requested); this is reported rather than hidden. |
| M5 ceiling (`secs++` on remainder) removed, floor kept | KILLED: `Retry-After = "1", want "2"` |
| M5b ceiling and floor both removed | KILLED: `Retry-After = "0", want "1"` (two cases) and `"1", want "2"` |
| M6 raw `string(idOrNull(req.ID))` logged | KILLED: `logged request_id is 400002 bytes, want 1..160` |
| M7 cut not moved back to a rune boundary | KILLED (after tightening the test; the first version survived because slog repairs invalid UTF-8 into U+FFFD, so the test now also rejects U+FFFD and requires the marker): `truncation split a multibyte character: "\"ééé...é\ufffd...(truncated)"` |

### Verification through `./smackerel.sh remote-run` (host evo-x2; live stack checked before and after: `live stack unchanged and healthy` on every run; no clean, down or deploy)

| Command | Exit | Result | Log |
|---------|------|--------|-----|
| `remote-run check` | 0 | pass | `/private/tmp/claude-501/s/199904697215/scratchpad/rr-check.log` |
| `remote-run lint` | 0 | pass | `/private/tmp/claude-501/s/199904697215/scratchpad/rr-lint.log` |
| `remote-run format --check` | 0 | pass | `/private/tmp/claude-501/s/199904697215/scratchpad/rr-format.log` |
| `remote-run test unit` | 0 | Go: 163 `ok` package lines, 0 FAIL, including `internal/mcp`, `.../authz`, `.../capability`, `.../transport`, `.../registry/opcli`, `internal/docs/mcpdocs`; Python: `720 passed, 1 skipped, 2 deselected` | `/private/tmp/claude-501/s/199904697215/scratchpad/rr-unit.log` |
| `remote-run test integration` (background) | 1 | 1339 PASS, 21 SKIP, 2 FAIL: exactly the baseline `TestSelfHostedDoesNotHardcodeModels` (R-021) and `TestSynthesisBackfill_RepublishesStuckPendingArtifacts` (R-022); no other failure. The recall path is covered by `TestMCPBounds_OversizeRecallQueryRefusedBeforeDataSource_TP_01_09`, `TestMCPBounds_PerClientRateLimit429NoLedgerRow_TP_01_10` and the memory-read integration tests (28 MCP tests PASS by name filter). | `/private/tmp/claude-501/s/199904697215/scratchpad/rr-int.log` |
| `remote-run test e2e` (background) | 0 | `PASS: go-e2e`, `PASS: go-e2e-graph-disabled`, `PASS: go-e2e-corpus-enforce`; 336 PASS, 33 SKIP, 0 `--- FAIL`; the `TestE2E_MCP_*` set (bounds, foundation, recall fallback, raw-content) PASS. The line `FAIL: Services did not become healthy within 8s` in the log is an expected negative shell-script case inside a passing run, not a failing lane. | `/private/tmp/claude-501/s/199904697215/scratchpad/rr-e2e.log` |

The integration and e2e lanes ran against the tree snapshot taken BEFORE the two commits (same content as the commits; no later edit to code). The local host also ran `go test -count=1 ./internal/mcp/...`: 9 `ok` packages.

### Residual risk and plan-owned gaps (notes only; no planning artifact edited here)

- The live padded-query probe (report "Judgment calls" item 1 of the re-audit) is still a spy proof; the integration lane has no test that sends a padded query through a real `smackerel_recall` and inspects statement time. Suggested owner: bubbles.plan to decide whether a Test Plan row is wanted.
- M4 equivalent mutant: bubbles.plan / bubbles.test may prefer deleting the unreachable floor or accepting it.
- F-109-AUD2-06 and -07 need bubbles.design decisions; the docs now describe the current behaviour and will need a second edit when the decisions land.
- F-109-AUD-01 (Scope 08, four open DoD items) is not part of this assignment and is untouched.
