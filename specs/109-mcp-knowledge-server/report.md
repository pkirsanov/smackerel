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
(`SCN-109-013`, `SCN-109-014`) are deliberately deferred with the `memory-write` toolset, which
decision D5 sets off. One scope (**Scope 06 — `hospitality-read`**) is recorded **Blocked** on
BUG-019-003 rather than planned as deliverable.

---

## Agents That Ran, And What Each Produced

| Order | Agent | Produced | Key output |
|---|---|---|---|
| 1 | `bubbles.analyst` | `spec.md` (1133 lines) | Problem statement, the §2 Outcome Contract, decisions of record D1–D5, actors, JTBD J1–J4, use cases UC-109-001…008, fifteen §7 Gherkin scenarios (SCN-109-001…015), the §8 capability/toolset model, the §9 Projection Contract, §10 authorization, §11 audit/observability, §12 failure semantics, §13 non-goals, blocking findings F-109-001…006, §15 documentation/config requirements, §16 principle alignment, §17 release train, §18 operator review gate. |
| 2 | `bubbles.ux` | `spec.md` §9A (Non-UI UX Contract) | The seven-token closed status vocabulary (§9A.1) and the banned-word list; the fixed four-field refusal envelope (§9A.2) and the R-109-UX2…UX7 shape rules; operator flows OF-1…OF-5 (§9A.3); the agent-facing discovery Cases A/B/C (§9A.4); the honest-degradation surface R-109-UX15…UX18 (§9A.5); the failure-honesty mapping R-109-UX19…UX23 (§9A.6); and five routed findings UX-F-001…UX-F-005 (§9A.7). Ships **no screens** — the surface is workflow behavior, status language, refusal shape, and exception handling. |
| 3 | `bubbles.design` | `design.md` (635 lines) | Architecture placement (`/mcp` on the existing `smackerel-core` listener, sibling integration capability); the six-package `internal/mcp/` layout with an explicit non-inheritance rule against `internal/agent` and `internal/assistant/openknowledge`; the `Descriptor` schema and why four orthogonal hints cannot come from a three-value `SideEffectClass`; **the §4 resolution of UX-F-001** (MCP owns its corpus grant as a third `Grant` kind) with four independent reasons and the recorded rejected alternative; the fixed five-gate order and why egress is gate 4; the spec-095 `Executor` seam and its three-part F-109-002 mitigation; the structural projection enforcement (a type that cannot express raw content); the deferred-but-designed write plane over `confirm.Machine`; and the twelve-test adversarial design T1…T12 plus the Complexity Tracking table. |
| 4 | `bubbles.plan` | `scopes.md`, `report.md`, `uservalidation.md`, `state.json`, `scenario-manifest.json` | Seven dependency-ordered scopes with Execution Outline, phase order, new types and signatures, validation checkpoints, per-scope Gherkin traced to §7 SCN IDs, implementation plans, Test Plan tables, and tiered DoD. Scope 06 recorded Blocked with an explicit `blockedReason`. Findings recorded as open with named owners and each planned into a named scope with a blocking DoD item — none silently resolved, none deferred to an unnamed session. |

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

## Deferred, Deliberately

`SCN-109-013` and `SCN-109-014` (write-plane propose / confirm / expire) belong to the
`memory-write` toolset, which decision **D5** sets **off (later)**. `design.md` §8 settles the
`confirm.Machine` mapping now — `transport="mcp"` as a single-flight keying discriminator, never an
assistant `TransportAdapter` registration — so the deferral does not become a redesign. **No scope in
this packet delivers it**; planning it would ship an off-by-decision toolset. Recorded in
`scenario-manifest.json` with `plannedIn: null` and status `deferred`.

---

## Completion Statement

**Planning complete at the `product-to-planning` ceiling `specs_hardened`.**

Delivered: `scopes.md` (7 scopes, dependency-ordered, 43 Test Plan rows each with a matching DoD
item, plus 14 standing regression DoD items — 57 test DoD items in total),
`report.md`, `uservalidation.md`, `state.json` (v3), and `scenario-manifest.json` (18 scenario
contract entries — 16 planned, 2 deferred).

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
UX-F-003 is resolved. None was ever silently resolved, and none was deferred: each was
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
  RFC 9728 are **out of scope with a named re-open trigger** ("re-opens if and only if a client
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

DoD disposition: TP-01-06/07/08 already closed; TP-02-04/05/06, TP-03-03..10, the SQL-predicate test and the scenario-specific E2E items of SCOPE-02 and SCOPE-03 are closed by the named passing tests above. "Broader E2E regression suite passes" stays [ ] in SCOPE-01, 02 and 03: the item requires `./smackerel.sh test e2e` to exit 0 and it exits non-zero on main because of the pre-existing failures above (no previously passing test regressed: main e2e 509 pass vs baseline 499, same four failing tests plus two lane-level FAILs).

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
No new failure is attributable to SCOPE-04: the failing set is unchanged and two more tests pass than on main. "Broader E2E regression suite passes" stays `[ ]` in SCOPE-04 as in SCOPE-01..03, because `./smackerel.sh test e2e` still exits non-zero on the pre-existing failures.

### Open items (route, not fixed here)

- Broader E2E DoD item (above) stays open on the same pre-existing failures (R-021, R-022, BUG-004-004, BUG-031-009).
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
