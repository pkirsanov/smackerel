# Scopes: 117 Card Rewards Cutover

> **Packet status:** `not_started` · **Workflow mode:** `product-to-planning` · **Release train:** `next` (proposed; owned by `bubbles.train`)
> **Owner of this artifact:** `bubbles.plan` · **Authored:** 2026-12-15 (planning only; no source, test or config file was changed)
> **Inputs read:** [spec.md](spec.md) (`bubbles.analyst`), [design.md](design.md) (`bubbles.design`, pass of 2026-12-15 at commit `d200fde5`), `state.json`.
> **Amended:** 2026-12-17 by `bubbles.plan` for the 2026-12-16 spec and design additions (D-117-10 to D-117-14, SCN-117-017 to SCN-117-019; inputs at commit `5bfb457d`). SCOPE-03 writes the activation object, SCOPE-07 is `offer.record_activation`, SCOPE-08 becomes card-rewards sources and ladders over spec 118, SCOPE-12 gains the spec 118 connector gate.

## What This File Is, And Is Not

This plan converts [spec.md](spec.md) and [design.md](design.md) into twelve scopes and is the platform cutover packet for card rewards (constitution amendment: apps carry no spec packets). It follows **expand, migrate, contract**: scopes 01 to 03 add the new form beside the old, scopes 04 to 11 move journeys and consumers onto it, scope 12 removes the old form last and depends on all of them. Scopes 01 to 06 need neither an owner decision nor an Ozhiva release nor browser authentication, though they need the unblocked parts of specs 114, 115 and 116. Scopes 07 to 12 are blocked as stated per scope. **Plainly: the v1 browser demo (the rendered wallet from a second machine, scope 10) and therefore acceptance and deletion cannot complete until an Ozhiva release exists.**

**2026-12-17 amendment.** The owner resolved F-117-EXTRACT-01 (and with it OD-117-5) and F-117-ACTIV-01 on 2026-12-16 (owner decisions 2 and 3, design delegated; the verbatim answers are quoted once in `design.md`). Activation now means an owner attestation recorded through `offer.record_activation`, with migrated activations kept as `activation_recorded` and provenance `migrated` (D-117-10 to D-117-12). Extraction runs over spec 118 sources and spec 115's ladder (D-117-13), so SCOPE-08 is no longer owner-blocked; it is on the app-1 path, not the v1 demo path. Deleting the bespoke connector waits for spec 118 evidence (D-117-14, SCN-117-019).

Every Definition-of-Done item below is **unchecked**. No scope has started. No evidence block exists because no scope has run. Every path in a Test Plan row is a **proposed** location taken from `design.md` or derived from repository conventions; **no listed test file exists yet**, and `scenario-manifest.json` therefore carries empty `linkedTests`. Status words follow the repository convention `Not Started` / `In Progress` / `Done` / `Blocked`. Only `Not Started` and `Blocked` appear here.

**Blocked** means the scope cannot start, or cannot reach its stated outcome, until the named item exists. **Not Started** means it can start now; any owner decision listed under it is a pending default, not a blocker. Blocker tokens used in this file:

| Token | Meaning |
|---|---|
| `[REL]` | Needs a published Ozhiva release (cross-repo dependencies X1/X2 in `docs/Direction.md`). A test-key candidate is not a release. |
| `[AUTH]` | Needs per-user session authentication and the mutation trust guard mounted (BUG-070-001, status `blocked`). |
| `[111]` | Needs delivery of spec 111 (corpus portability and sensitivity). |
| `[OWNER:id]` | Needs a decision that only the owner can make. The id names the open item. |
| `[PLAT:n]` | Needs a scope of another Smackerel platform packet (114 to 118) that is itself not yet done. Listed under `Depends On`, not treated as an external blocker. |

**Ordering rule used here.** Scope numbers are execution priority: work that needs neither owner input nor an Ozhiva release comes first. Gating is by the `Depends On` edges, not by number alone. A `Blocked` scope does not hold up a later scope unless that later scope lists it under `Depends On`. This relaxes the strictly linear 'N waits for N-1' rule on purpose, so unblocked work is not parked behind blocked work. Recorded in `report.md` (reconciliation PR-02).

## Execution Outline

### Phase Order

1. **SCOPE-01 Re-home the registration-invite admin** (Not Started): move `/admin/invites` (spec 093) off the card-rewards web handler to a first-party handler, before anything is deleted.
2. **SCOPE-02 Capture the ParitySet goldens from the old code** (Not Started): run the old code once on the recorded inputs and keep the outputs as app tests that survive deletion.
3. **SCOPE-03 Backup gate and data migration with report** (Not Started): `./smackerel.sh cards migrate-to-records`: refuse without a fresh verified backup, map the ten tables to records (offers carry the `activation` object, `activation_url` and a null `activation_deadline`), report per table, seal a snapshot.
4. **SCOPE-04 Port the optimizer, recommender, reconciler and calendar identities** (Not Started): author the card-rewards app functions and run them on the sealed snapshot against the goldens.
5. **SCOPE-05 Parallel running: differences view and rollback** (Not Started): read-only record-versus-table differences page in the shell; disabling the app returns to the old pages with no write to old tables.
6. **SCOPE-06 Deletion refusal guard and acceptance-record plumbing** (Not Started): build the deletion command so it refuses without an acceptance record; no deletion happens in this scope.
7. **SCOPE-07 Activation as a queued action from a first-party control** (Blocked): declared `offer.record_activation` action of class `self`, never auto-approved; a first-party control prepares the proposal; approval records `activation_recorded` with the proposal, decision and receipt ids.
8. **SCOPE-08 Card-rewards sources and ladders over spec 118** (Not Started; renamed 2026-12-17, was "Port the extractor and the cron triggers"): card-rewards inputs are spec 118 sources; extraction runs through spec 115's ladder; the monthly recommendation stays a cron trigger and the daily scrape becomes `observed.changed` triggers.
9. **SCOPE-09 Calendar delivery as an app effect** (Blocked): request calendar events as effects and deliver them through the platform effect executor with the old stable identifiers.
10. **SCOPE-10 Rendered wallet from a second machine** (Blocked): show the wallet rendered by the pinned Ozhiva release in a browser on another machine; rerun activation through a rendered control.
11. **SCOPE-11 Owner acceptance record** (Blocked): the owner reviews the migration report and parity comparison and accepts or rejects in the shell.
12. **SCOPE-12 Delete the bespoke implementation** (Blocked): remove old code, routes, tables, tests, config and docs in one guarded step per group, then archive specs 083, 092 and 097.

### New Types And Signatures

```text
namespace: app.card-rewards ; collections: catalog, runs, wallet_cards, offers, selections, bonuses, rotation_observations, rotation_current, category_aliases, recommendations
platform collections: platform.migrations/reports, platform.cutover/acceptance
app functions: optimize, recommend, reconcile, calendar_events, render_wallet, apply_record_activation
action: offer.record_activation { offer_id: string, expected_version: int } class self (renamed 2026-12-17; was activate-offer); function apply_record_activation(args, snapshot, exec_context)
offers record (2026-12-17): activation {state: not_required | required_not_activated | activation_recorded | activation_confirmed (reserved), provenance: migrated | approved_proposal | null, recorded_at, proposal_id, decision_id, receipt_id, evidence_ref (reserved)} | activation_url | activation_url_ref {source_id, artifact_digest} | activation_deadline | activation_opens_on
manifest (2026-12-17): sources[] (spec 118), extraction_ladders[] and budgets (spec 115), issuers[].link_domains (D-117-11)
CLI: ./smackerel.sh cards migrate-to-records | cards delete-legacy (names final at delivery)
SST: cards_cutover.backup_max_age_s
```

### Validation Checkpoints

- After SCOPE-01: spec 093 tests unchanged and green; only then may the card web handler be considered deletable.
- After SCOPE-02: goldens reproduce on a second run; they are the fixed point for all parity claims.
- After SCOPE-03: counts reconcile for every table; a sealed snapshot id exists for parity runs.
- After SCOPE-04: every ParitySet row equal or listed.
- After SCOPE-06: deletion refusal proven with no acceptance record.
- SCOPE-10, SCOPE-11, SCOPE-12 run only after a published Ozhiva release, a real owner acceptance and the deletion guard.

## Scope Summary

| Scope | Name | Status | Depends On | Blocked by | Scenarios |
|---|---|---|---|---|---|
| SCOPE-01 | Re-home the registration-invite admin | Not Started | none (root scope; needs no other platform packet) | - | `SCN-117-015` |
| SCOPE-02 | Capture the ParitySet goldens from the old code | Not Started | none (root scope; reads old code and `internal/cardrewards/testdata/ccmanager` only) | - | none (requirement-traced) |
| SCOPE-03 | Backup gate and data migration with report | Not Started | spec 114 SCOPE-01 to SCOPE-06 `[PLAT:114]` | - | `SCN-117-001`, `SCN-117-002`, `SCN-117-003`, `SCN-117-018` |
| SCOPE-04 | Port the optimizer, recommender, reconciler and calendar identities | Not Started | SCOPE-02, SCOPE-03; spec 115 SCOPE-01 (proof passed), SCOPE-02 to SCOPE-05, SCOPE-09 `[PLAT:115]` | - | `SCN-117-004`, `SCN-117-005`, `SCN-117-006` |
| SCOPE-05 | Parallel running: differences view and rollback | Not Started | SCOPE-03, SCOPE-04; spec 116 SCOPE-07 `[PLAT:116]` | - | `SCN-117-014` |
| SCOPE-06 | Deletion refusal guard and acceptance-record plumbing | Not Started | SCOPE-03; spec 114 SCOPE-03 `[PLAT:114]` | - | `SCN-117-012` |
| SCOPE-07 | Activation as a queued action from a first-party control | Blocked | SCOPE-03, SCOPE-04; spec 116 SCOPE-03, SCOPE-09 `[PLAT:116]`; spec 115 SCOPE-09 | `[AUTH]` the decision route needs per-user session authentication and the mutation guard (spec 116 SCOPE-09, BUG-070-001 `blocked`). Interim use of the shared-token session is not approved and not planned. | `SCN-117-008`, `SCN-117-009`, `SCN-117-010`, `SCN-117-017` |
| SCOPE-08 | Card-rewards sources and ladders over spec 118 | Not Started | SCOPE-03, SCOPE-04; spec 115 SCOPE-06, SCOPE-07, SCOPE-11 to SCOPE-15 `[PLAT:115]`; spec 118 SCOPE-03 to SCOPE-08 `[PLAT:118]` | - (the former `[OWNER:F-117-EXTRACT-01]` blocker is resolved: owner decision 2, 2026-12-16) | `SCN-117-011` |
| SCOPE-09 | Calendar delivery as an app effect | Blocked | SCOPE-03, SCOPE-04; spec 116 SCOPE-04 (effect executor) `[PLAT:116]`; spec 115 SCOPE-03 | `[OWNER:F-117-CAL-01]` the effect class (`self` with an auto-approve policy, `self` queued every month, or `outbound`) is the owner's decision. It also decides the promotion path: spec 115 interim promotion allows only apps with no `outbound` action, so an `outbound` class defers promotion of the version carrying the effect to spec 116 SCOPE-10, or the effect ships disabled and the old code keeps calendar delivery (which keeps part of `internal/cardrewards` alive and blocks scope 12). Not decided here. | `SCN-117-016` |
| SCOPE-10 | Rendered wallet from a second machine | Blocked | SCOPE-03, SCOPE-04, SCOPE-07; spec 116 SCOPE-13, SCOPE-14 `[PLAT:116]` | `[REL]` a published Ozhiva release (X1 host kit in a published release; X2 a published release, which needs Ozhiva 025 findings closed, 031, 027 and owner inputs HC-1 to HC-7 and HC-9). Also Ozhiva spec 028 Scopes 6 and 7 through FR-030-009 (spec 116 SCOPE-14). A test-key candidate is not a release. `[OWNER:OD-117-4]` after the release operation inventory is read: whether a surface can collect text; if not, data entry stays in first-party forms. | `SCN-117-007` |
| SCOPE-11 | Owner acceptance record | Blocked | SCOPE-03, SCOPE-05, SCOPE-06, SCOPE-07, SCOPE-08, SCOPE-09, SCOPE-10 | `[REL]` the rendered journey is part of what the owner accepts and cannot be accepted before spec 116 rendering exists; `[OWNER:acceptance]` only the owner can accept parity; `[AUTH]` the acceptance is an approved queue action decided in the shell. | none (requirement-traced) |
| SCOPE-12 | Delete the bespoke implementation | Blocked | SCOPE-01 to SCOPE-11 (every migrate scope; the contract step waits for all of them); spec 118 SCOPE-11 (connector gate evidence) `[PLAT:118]` | `[REL]` and `[OWNER]` through scope 11 (no acceptance record can exist before the rendered journey is accepted). `[OWNER:F-PLAN-117-02]` where the invite-admin link lives once `/cards/admin` is gone. Also `[OWNER:F-117-CAL-01]` through scope 09. The connector group alone also waits on spec 118 evidence (D-117-14). | `SCN-117-013`, `SCN-117-019` |

## Scope Dependency Graph

```text
EXPAND   SCOPE-01 (invite re-home)   SCOPE-02 (goldens)   SCOPE-03 (backup gate, migration)
MIGRATE  SCOPE-02,03 ─> SCOPE-04 (port, parity) ─> SCOPE-05 (parallel, rollback)
         SCOPE-03 ─> SCOPE-06 (deletion guard)
         SCOPE-07 [Blocked: AUTH] activation     SCOPE-08 (sources and ladders over 118 and 115)     SCOPE-09 [Blocked: OWNER calendar class]
         SCOPE-10 [Blocked: Ozhiva release] rendered wallet
         SCOPE-05..10 ─> SCOPE-11 [Blocked: release, owner, auth] acceptance record
CONTRACT SCOPE-01..11 ─> SCOPE-12 [Blocked] deletion (connector group also needs spec 118 SCOPE-11 ledger evidence)
```

---

## Scope 1: Re-home the registration-invite admin (SCOPE-01)

**Status:** Not Started
**Depends On:** none (root scope; needs no other platform packet)
**Owner decisions pending (default used, not blocking a start):** F-PLAN-117-02: spec 093 SCN-093-13 asserts an "Account Invites" link on `/cards/admin`, so "spec 093 tests pass unchanged" cannot hold after `/cards/admin` is deleted. Where the link lives afterwards is a decision for the owner and spec 093; scope 12 cannot start until it is made. This scope keeps the link on `/cards/admin` during parallel running.
**Requirements:** R-117-12 (gap), F-117-INVENTORY-01
**Scenarios:** SCN-117-015
**Surfaces:** `internal/web/cardrewards.go:210-218` (route registration), `internal/web/invites.go`, `internal/web/invites_templates.go`, `internal/api/health.go:205-210` (`SetInvites`), `cmd/core/wiring.go`, `internal/api/router.go`

### Use Cases (Gherkin)

This scenario is **planning-added** (see the note). Its Given/When/Then is written by `bubbles.plan`.

```gherkin
Scenario: SCN-117-015 — The invite admin survives removal of the card handler
  Given the registration-invite admin is registered by the card-rewards web handler today
  When it is re-homed to a first-party handler
  Then /admin/invites still lists, generates (render once) and revokes invites
    And it does not depend on any card-rewards type
    And the spec 093 integration tests pass unchanged
```

> **Planning-added scenario (not in `spec.md`).** Written by `bubbles.plan` to cover a gap the design pass found. Routed to `bubbles.analyst` (finding F-PLAN-ADD-01).

### Implementation Plan

- Reconciliation PR-02 of the design list: `/admin/invites` is registered by `CardRewardsWebHandler.RegisterRoutes` and its methods and templates hang off that type; the invite repo is wired through `CardRewardsWebHandler.SetInvites`. Deleting the card web handler would remove the only way to mint registration invites. The comment at `internal/web/cardrewards.go:210-213` already says the admin is a product concern.
- Add a first-party invite handler type (no card-rewards type, no import of `internal/cardrewards`), register `/admin/invites` (list, generate render-once, `{id}/revoke`) from it inside the same `webAuthMiddleware` group, and rewire `SetInvites` and `cmd/core/wiring.go` to it. Keep paths, methods, status codes and templates identical.
- Expand step of the expand-migrate-contract sequence: the new handler exists beside the old; the old registration is removed in scope 12.

**Change Boundary and Consumer Impact Sweep**

- Allowed: new handler file(s) in `internal/web`, route registration in `internal/api/router.go`, `internal/api/health.go`, `cmd/core/wiring.go`, moved invite templates.
- Excluded: every card-rewards route and template, `internal/cardrewards`, spec 093 test expectations other than the link item above.
- Consumers to sweep: `internal/api/router.go` mounts, `internal/api/health.go` fields, `cmd/core/wiring.go`, `web/pwa/tests/cardrewards_invites.spec.ts` (spec 093 e2e-ui; its file name carries `cardrewards_` and is NOT a card-rewards test), `tests/integration/web_registration_invite_test.go`, `tests/integration/web_register_invite_consume_test.go`.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-01-01 | e2e-api | `tests/e2e/admin_invites_route_test.go` | **Regression:** SCN-117-015 — `/admin/invites` still serves list, generate (render-once) and revoke with the card-rewards web handler absent from the router; the existing spec 093 integration tests `tests/integration/web_registration_invite_test.go` and `tests/integration/web_register_invite_consume_test.go` pass unchanged. | `./smackerel.sh test e2e` |
| TP-01-02 | integration | `tests/integration/web_registration_invite_test.go` | Existing spec 093 integration test passes unchanged (not edited by this scope). | `./smackerel.sh test integration` |
| TP-01-03 | e2e-ui | `web/pwa/tests/cardrewards_invites.spec.ts` | Existing spec 093 e2e-ui test passes unchanged during parallel running; its rename and the SCN-093-13 link are handled in scope 12 after the owner decision. | `./smackerel.sh test e2e-ui` |

### Definition of Done

- [ ] SCN-117-015 — The invite admin survives removal of the card handler: the registration-invite admin is served by a first-party handler that does not depend on the card-rewards handler. Its persistent regression test (`tests/e2e/admin_invites_route_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] The existing spec 093 integration and e2e-ui tests pass unchanged with the invite admin served by the new handler.
- [ ] Consumer impact sweep complete: no route, wiring or template of the invite admin refers to a card-rewards type.
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`, and `./smackerel.sh test e2e`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 2: Capture the ParitySet goldens from the old code (SCOPE-02)

**Status:** Not Started
**Depends On:** none (root scope; reads old code and `internal/cardrewards/testdata/ccmanager` only)
**Owner decisions pending (default used, not blocking a start):** F-PLAN-117-01: where the card-rewards app repository lives. Design says `apps/card-rewards/tests`; spec 115 says the app is a directory in a git repository on the host whose path is the SST value `apps.repo_path`. If that repository is outside this one, the goldens that must survive deletion are not in this repository's version control. Owner to confirm the location; the plan assumes a separate app repository and flags it.
**Requirements:** R-117-05, R-117-15
**Scenarios:** none in spec.md; scope is traced to the requirements above
**Surfaces:** temporary harness under `internal/cardrewards` (deleted with the package); goldens stored with the app tests

### Implementation Plan

- Produce goldens by a Go harness that runs the old code once on fixed inputs and writes JSON: `cardrewards.Optimize` (`optimize.go:461`) per query category with a fixed `now`; points-versus-cash-back case (`evaluateCard`, `optimize.go:284`); rotation reconcile (`mergeObservations`, `reconcile.go:91`); `GenerateRecommendations` with a fixed clock (`recommend.go:135`); `RecommendationUID` and `ReEnrollmentUID` (`calendar.go:119,125`); `BuildOptimizationReport` (`recommend.go:215`); extraction as recorded model outputs only (no live model).
- The harness is deleted with the package; the goldens are kept. Re-home the fixtures from `internal/cardrewards/testdata/ccmanager` (user-cards, user-offers, user-selections, rotating-categories, latest-report, monthly-recommendations) into the app test fixtures before scope 12.
- Producing the goldens requires running code; that is delivery work and has not been done.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-02-01 | unit | `internal/cardrewards/golden_capture_test.go` | Temporary harness: reproduces each golden byte for byte on a second run from the same inputs (golden stability), then is deleted with the package. | `./smackerel.sh test unit` |

### Definition of Done

- [ ] Goldens exist for every ParitySet row (optimizer, points-not-cash, reconcile, recommendations, calendar identities, optimization report, extraction by recorded output), each captured from the old code with the command and exit code recorded in `report.md` and each reproduced identically on a second run.
- [ ] Fixtures needed after deletion are re-homed outside `internal/cardrewards` and referenced by path in `report.md`.
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 3: Backup gate and data migration with report (SCOPE-03)

**Status:** Not Started
**Depends On:** spec 114 SCOPE-01 to SCOPE-06 `[PLAT:114]`
**Owner decisions pending (default used, not blocking a start):** OD-114-6 (exactness keyword for `rate` and `confidence`; last-writer protection for extracted-then-edited fields): if design rejects the default, this mapping is re-planned. OD-117-3 (freeze old writes at acceptance) is decided at acceptance, not here.
**Requirements:** R-117-01, R-117-02, R-117-03, R-117-04, R-117-16, P-BACKUP, P-IDEMPOTENT
**Scenarios:** SCN-117-001, SCN-117-002, SCN-117-003, SCN-117-018
**Surfaces:** `smackerel.sh` (`cards` passthrough, pattern at `smackerel.sh:858-873`), new migration job package, `config/smackerel.yaml` (`cards_cutover.backup_max_age_s`), spec 114 record store

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-001 — Every row is migrated or reported
  Given a backup of the card-rewards tables
  When the migration runs
  Then every row becomes a record or appears in the report with a reason
    And row counts per table reconcile with record counts
```

```gherkin
Scenario: SCN-117-002 — Migration is repeatable
  Given a completed migration
  When it runs again on the same source
  Then the resulting records are identical
    And no duplicate record exists
```

```gherkin
Scenario: SCN-117-003 — Money stays exact
  Given offers and bonuses stored in integer cents
  When they migrate
  Then every amount equals the source amount
```

```gherkin
Scenario: SCN-117-018 Migrated activations are recorded, not confirmed
  Given an old offer row with ActivationRequired true and Activated true
  When the migration runs
  Then the offer's state is activation_recorded with provenance "migrated"
    And no offer is in state activation_confirmed
```

### Implementation Plan

- Backup gate: refuse unless a backup younger than the SST threshold exists and `./smackerel.sh backup-restore-test` has passed for it (`smackerel.sh:877`, spec 048).
- Read the ten tables in one repeatable-read transaction; transform with one function per table following the design Data Map (`card_catalog` to `catalog`, `card_runs` to `runs` closed to new writes, `user_cards` to `wallet_cards`, `card_offers` to `offers`, `card_selections` to `selections`, `signup_bonuses` to `bonuses`, `rotating_category_observations` to `rotation_observations`, `rotating_categories` to `rotation_current`, `category_aliases` to `category_aliases`, `card_recommendations` to `recommendations`) in namespace `app.card-rewards`. Record id is the source primary key verbatim; `*_cents` are `x-money: minor_units`; `rate` and `confidence` exact decimal strings; business dates ISO strings; `created_at` kept, `updated_at` dropped; one version per record with `valid_from = source updated_at`, writer class `migration`, writer id `card-rewards-import` (PROPOSED).
- References (`card_catalog_id`, `user_card_id`, `extraction_run_id`, `recommended_user_card_id`) are checked at migration; a dangling one is skipped and listed. The old `ON DELETE CASCADE` behaviour becomes app logic and is parity-tested.
- Idempotence: compare the canonical digest of the new body with the latest `content_digest`; equal means no new version. Report per table (read, written, unchanged, skipped with reason), stored in `platform.migrations` `reports`; seal a snapshot and record its id; that snapshot is the input to every parity run.
- No card number, credential or issuer login is stored; the migration copies only the mapped columns.
- **Activation mapping (added 2026-12-17, D-117-10, R-117-16).** Each offer record carries the `activation` object: `activation_required = false` maps to `not_required` (a row that is also `activated = true` migrates with the report warning "activated flag on an offer that needs no activation; ignored"); `true, false` maps to `required_not_activated`; `true, true` maps to `activation_recorded` with provenance `migrated`, null `proposal_id`, `decision_id` and `receipt_id`, and `recorded_at` equal to the source row's `updated_at`. No migrated row is `activation_confirmed`. `activation_url` is null unless a later source supplies it; `activation_deadline` and `activation_opens_on` are null (the source table has no such column, `057_card_rewards.sql:73-91`).

**Adversarial cases required**

- A migrated record altered by hand then re-migrated must not overwrite a person-authored field.
- A duplicate `(card_catalog_id, nickname)`; a dangling `user_card_id`; an offer with `limit_cents` at the integer boundary; an erased snapshot used as parity input.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-03-01 | integration | `tests/integration/cards_migration_test.go` | **Regression:** SCN-117-001 — every row of the ten tables becomes a record or appears in the per-table report with a reason, and `read = written + unchanged + skipped` holds for each table; a dangling reference and a validation failure are skipped with reasons. | `./smackerel.sh test integration` |
| TP-03-02 | integration | `tests/integration/cards_migration_test.go` | **Regression:** SCN-117-002 — a second run on the same source adds no new version and leaves identical content digests; a migrated record altered by hand then re-migrated keeps its person-authored field. | `./smackerel.sh test integration` |
| TP-03-03 | integration | `tests/integration/cards_migration_test.go` | **Regression:** SCN-117-003 — every `*_cents` value equals its source, including one at the integer boundary, and no stored body contains a float; `rate` and `confidence` are exact decimal strings. | `./smackerel.sh test integration` |
| TP-03-04 | integration | `tests/integration/cards_migration_refusal_test.go` | The command refuses with no backup, a stale backup, or a backup that has not passed the restore test. | `./smackerel.sh test integration` |
| TP-03-05 | integration | `tests/integration/cards_migration_activation_test.go` | **Regression:** SCN-117-018: each of the four `activation_required` and `activated` combinations maps as in design D-117-10; a `true, true` row becomes `activation_recorded` with provenance `migrated`, null proposal, decision and receipt ids and `recorded_at` equal to the source `updated_at`; no migrated offer is `activation_confirmed`; `activation_deadline` is null. | `./smackerel.sh test integration` |

### Definition of Done

- [ ] SCN-117-001 — Every row is migrated or reported: every source row becomes a record or is reported with a reason and per-table counts reconcile. Its persistent regression test (`tests/integration/cards_migration_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-002 — Migration is repeatable: re-running the migration yields identical records and no duplicates. Its persistent regression test (`tests/integration/cards_migration_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-003 — Money stays exact: every amount equals its source amount and no float is stored. Its persistent regression test (`tests/integration/cards_migration_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-018 Migrated activations are recorded, not confirmed: migrated activations become `activation_recorded` with provenance `migrated` and none is `activation_confirmed`. Its persistent regression test (`tests/integration/cards_migration_activation_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] The command refuses with no backup, a stale backup, or an unverified backup, and the threshold comes from SST with no code default.
- [ ] The adversarial cases listed above each have a passing test.
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 4: Port the optimizer, recommender, reconciler and calendar identities (SCOPE-04)

**Status:** Not Started
**Depends On:** SCOPE-02, SCOPE-03; spec 115 SCOPE-01 (proof passed), SCOPE-02 to SCOPE-05, SCOPE-09 `[PLAT:115]`
**Owner decisions pending (default used, not blocking a start):** OD-115-1 thresholds and the spec 115 proof outcome. If the proof fails and a fallback (Rust on WebAssembly, or Starlark) is taken, this scope is re-planned in that language.
**Requirements:** R-117-05, R-117-06, R-117-15
**Scenarios:** SCN-117-004, SCN-117-005, SCN-117-006
**Surfaces:** the card-rewards app bundle (functions `optimize`, `recommend`, `reconcile`, `calendar_events`, tests) in the app repository; spec 115 runner

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-004 — Optimizer parity
  Given the ParitySet of recorded wallets, offers and periods
  When the app's optimizer runs on each
  Then its ranking and amounts equal the old optimizer's output
    And any difference is listed for owner decision
```

```gherkin
Scenario: SCN-117-005 — Points are not cash
  Given a card earning points and a card earning cash back
  When the optimizer compares them
  Then points are not valued as cash unless the manifest declares a conversion rate
```

```gherkin
Scenario: SCN-117-006 — Recommendations and calendar events match
  Given a monthly period in the ParitySet
  When recommendations and calendar events are generated by the app
  Then the recommendations and stable event identifiers equal the old output
```

### Implementation Plan

- Port to the app: `optimize`, `recommend`, `reconcile`, `calendar_events` (pure). Rates are decimal strings; arithmetic reproduces the old IEEE-double behaviour (Go `strconv.ParseFloat` and JavaScript `Number` are both correctly rounded); equal inputs should give equal doubles. That is an argument, not evidence; the parity run is the evidence (R-117-15).
- Expected sources of difference to test, not findings: `formatRate` float formatting (`optimize.go:441`), time-zone handling in `offerActive` and `selectionActive` (`optimize.go:213,228`, `dateOf` `:206`), ordering of equal-rate picks (the old tie-break ends on `UserCard.ID`, `:495`; the port must keep it).
- Comparison: run the bundle through the spec 115 runner on the sealed snapshot and compare canonical output bytes with each golden. Differences are listed with a disposition: a bug in the port (fix) or an accepted difference (owner decision written to the acceptance record).

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-04-01 | integration | `apps/card-rewards/tests/optimizer_golden.test.ts` | **Regression:** SCN-117-004 — the app optimizer run by the spec 115 runner on the sealed snapshot produces canonical output bytes equal to the golden captured from the old `Optimize` for every ParitySet row; each difference is listed with a proposed disposition; rotation reconcile is included as a ParitySet row. Path is in the (app repository path; location is the SST value `apps.repo_path`, see F-PLAN-117-01). | `./smackerel.sh test integration` |
| TP-04-02 | unit | `apps/card-rewards/tests/points_not_cash.test.ts` | **Regression:** SCN-117-005 — a points card compared with a cash-back card is ranked without converting points to cash unless the manifest declares a rate (Direction section 4). Path is in the (app repository path; location is the SST value `apps.repo_path`, see F-PLAN-117-01). | `./smackerel.sh test unit` |
| TP-04-03 | integration | `apps/card-rewards/tests/recommendations_golden.test.ts` | **Regression:** SCN-117-006 — for a monthly ParitySet period the app recommendations and the calendar event identifiers (`RecommendationUID`, `ReEnrollmentUID`) equal the old output; the optimization report also matches. Path is in the (app repository path; location is the SST value `apps.repo_path`, see F-PLAN-117-01). | `./smackerel.sh test integration` |

### Definition of Done

- [ ] SCN-117-004 — Optimizer parity: the app optimizer matches the old optimizer on the ParitySet and every difference is listed for owner decision. Its persistent regression test (`apps/card-rewards/tests/optimizer_golden.test.ts`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-005 — Points are not cash: points are not valued as cash unless the manifest declares a conversion rate. Its persistent regression test (`apps/card-rewards/tests/points_not_cash.test.ts`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-006 — Recommendations and calendar events match: recommendations and stable calendar event identifiers equal the old output on the ParitySet. Its persistent regression test (`apps/card-rewards/tests/recommendations_golden.test.ts`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] A parity claim in `report.md` cites executed output with the command and exit code, never inspection (R-117-15).
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 5: Parallel running: differences view and rollback (SCOPE-05)

**Status:** Not Started
**Depends On:** SCOPE-03, SCOPE-04; spec 116 SCOPE-07 `[PLAT:116]`
**Owner decisions pending (default used, not blocking a start):** OD-117-3 (freeze old writes at acceptance).
**Requirements:** R-117-11, P-PARALLEL
**Scenarios:** SCN-117-014
**Surfaces:** shell route `/shell/apps/card-rewards` (first-party record view), old `/cards/*` routes unchanged, flag `card_rewards`

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-014 — Rollback before deletion
  Given parallel running and a problem found in the new app
  When the owner chooses to roll back
  Then the old pages continue as the system of record
    And no migrated record write reaches the old tables
```

### Implementation Plan

- Old routes (`/cards/*`, `/api/cards*`) keep serving unchanged and the flag `card_rewards` keeps controlling them. The shell shows a read-only differences view per collection derived from the migration report plus a live diff.
- Sync is one way (old tables to records) until acceptance; no code path of the app writes the old tables. Rollback: disable the app (spec 115 retires the live version), keep old pages, discard or keep records.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-05-01 | integration | `tests/integration/cards_rollback_test.go` | **Regression:** SCN-117-014 — after the owner disables the app, the old pages continue as the system of record and no code path of the app wrote to an old table at any point during parallel running. | `./smackerel.sh test integration` |

### Definition of Done

- [ ] SCN-117-014 — Rollback before deletion: rolling back before deletion leaves the old pages as the system of record and no migrated-record write reaches the old tables. Its persistent regression test (`tests/integration/cards_rollback_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] No code path of the app imports or writes the old card-rewards tables; a static test asserts it.
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`, and `./smackerel.sh test e2e`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 6: Deletion refusal guard and acceptance-record plumbing (SCOPE-06)

**Status:** Not Started
**Depends On:** SCOPE-03; spec 114 SCOPE-03 `[PLAT:114]`
**Requirements:** R-117-11, P-ACCEPT, P-DELETE-LAST
**Scenarios:** SCN-117-012
**Surfaces:** `smackerel.sh cards delete-legacy` (name final at delivery; one CLI only), platform collection `platform.cutover` `acceptance`

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-012 — Deletion waits for acceptance
  Given parity is not accepted
  When the deletion step is attempted
  Then it is refused
    And the old implementation still serves
```

### Implementation Plan

- The command reads `platform.cutover` `acceptance` (report digest, comparison digest, accepted differences, whether old writes are frozen) and refuses when the record is absent or its digests do not match the current report and comparison.
- The acceptance record is created later by an approved queue action of class `self` decided in the shell (scope 11); this scope only builds the reader and the refusal.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-06-01 | integration | `tests/integration/cards_deletion_guard_test.go` | **Regression:** SCN-117-012 — the deletion command refuses when no acceptance record exists in `platform.cutover`, reports the missing record, and the old routes and tables still serve. | `./smackerel.sh test integration` |

### Definition of Done

- [ ] SCN-117-012 — Deletion waits for acceptance: deletion is refused while parity is not accepted and the old implementation keeps serving. Its persistent regression test (`tests/integration/cards_deletion_guard_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] The command performs no deletion in this scope; its only implemented behaviour is the refusal path and the digest check of an acceptance record.
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 7: Activation as a queued action from a first-party control (SCOPE-07)

**Status:** Blocked
**Depends On:** SCOPE-03, SCOPE-04; spec 116 SCOPE-03, SCOPE-09 `[PLAT:116]`; spec 115 SCOPE-09
**Blocked by:** `[AUTH]` the decision route needs per-user session authentication and the mutation guard (spec 116 SCOPE-09, BUG-070-001 `blocked`). Interim use of the shared-token session is not approved and not planned.
**Owner decisions pending (default used, not blocking a start):** OD-117-2 (which card actions auto-approve by owner policy; `offer.record_activation` is never auto-approved), OD-117-4 (can a surface collect text; if not, data-entry journeys are first-party forms; Ozhiva spec 032, `specs/032-input-controls`, plans input controls, planning only, after v1, and the v1 default stays first-party shell forms), OD-117-8 (PROPOSED: per wallet card and quarter offers for rotating-category activation after parity; not part of this scope). F-117-ACTIV-01 is **resolved** (owner decision 3, 2026-12-16): v1 approval records an owner attestation (`activation_recorded`) and does not act at the issuer.
**Requirements:** R-117-07, R-117-08, R-117-16, R-117-17
**Scenarios:** SCN-117-008, SCN-117-009, SCN-117-010, SCN-117-017
**Surfaces:** app action `offer.record_activation` and function `apply_record_activation` (renamed 2026-12-17 from `activate-offer` and `apply_activate_offer`), shell first-party control, confirmation page and queue (spec 116), wallet row labels from spec.md "UI Wireframes"

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-008 — Activation approval in the shell
  Given an offer that requires activation and is not activated
  When the owner taps "record activation" and approves in the shell's confirmation
  Then the offer's activation state becomes activation_recorded by an approved offer.record_activation proposal
    And the state carries the proposal id, decision, receipt and time
    And a receipt is shown
    And nothing is sent to any card issuer
```

```gherkin
Scenario: SCN-117-009 — Denial changes nothing
  Given a pending activation proposal
  When the owner denies it
  Then the offer stays not activated
```

```gherkin
Scenario: SCN-117-010 — No model needed for screens and approvals
  Given the model gateway is stopped
  When the owner views the wallet and approves an activation
  Then both work
```

```gherkin
Scenario: SCN-117-017 The confirmation says what activation means
  Given an offer in state required_not_activated
  When the owner opens the confirmation for offer.record_activation
  Then the page says "This records that you activated the offer at <issuer>. Smackerel does not contact the issuer."
    And the issuer's activation link is shown when the offer's source carries one
```

> 2026-12-17: SCN-117-008 mirrors the amended spec.md text (activation state `activation_recorded`, `offer.record_activation`). SCN-117-017 is new in spec.md.

### Implementation Plan

- Action arguments `{offer_id, expected_version}` (strings and an integer only, so the canonical digest has no float formatting). Class `self`, never auto-approved (no `approval_policies` row: the approval is the owner's attestation).
- **Superseded 2026-12-17 (was: the Function writes `offers/<id>.activated = true`).** `apply_record_activation(args, snapshot, exec_context)` checks the offer exists at `expected_version` and is `required_not_activated`; otherwise it returns no write and a refusal code (`stale_version`, `not_required`, `already_recorded`), which the spec 116 receipt records as `outcome = failed` with `detail_code`. On success it returns one write with writer class `approved_proposal`: `activation = {state: activation_recorded, provenance: approved_proposal, recorded_at: exec_context.decided_at, proposal_id, decision_id, receipt_id}`; the ids come from the spec 116 execution context. It sends nothing to an issuer; the receipt page says "Nothing was sent to <issuer>" in every outcome.
- Confirmation page shows the R-117-17 statement verbatim and the Approve label "Approve: I activated it". `activation_url` is shown as an external link only when it passes the D-117-11 rule (`https`, no user-info, registrable domain in the manifest's `issuers[].link_domains`, from a declared spec 118 source with `activation_url_ref` or typed by a person, shown exactly as stored); otherwise "Smackerel has no link for this offer". A hidden link is counted in `cards_activation_link_hidden_total{reason}`.
- The wallet row shows "Open decision" instead of the control when a `prepared` proposal for the same offer exists; "Activate by <date>" only when `activation_deadline` is non-null (D-117-12). No reverse transition in v1: a mistaken attestation is corrected by a person-authored edit in a first-party form.
- Every mutating old journey (wallet add, add custom, edit, toggle, delete; offers CRUD; selections CRUD; bonuses create and progress; category upsert; recommendations list, upsert, star, regenerate; rotating verify; report; dashboard; admin scrape-now and sync-calendar-now) becomes a declared action or a documented first-party form, or is listed with an owner decision (R-117-07).
- Rendered-surface variant of SCN-117-008 is exercised in scope 10.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-07-01 | e2e-ui | `web/pwa/tests/shell_cards_activation.spec.ts` | **Regression:** SCN-117-008: first-party control variant: a not-activated offer that requires activation is activated through a prepared proposal, the owner confirms in the host confirmation, the `activation` object becomes `activation_recorded` with provenance `approved_proposal` and the proposal, decision and receipt ids and time (amended 2026-12-17), a receipt is shown and no outbound request is made. The rendered-surface variant is added in scope 10 as a second run of the same test. | `./smackerel.sh test e2e-ui` |
| TP-07-02 | e2e-api | `tests/e2e/cards_activation_test.go` | **Regression:** SCN-117-009 — denying a pending activation proposal leaves the offer not activated and records a denied Decision with no write. | `./smackerel.sh test e2e` |
| TP-07-03 | e2e-api | `tests/e2e/cards_activation_test.go` | **Regression:** SCN-117-010 — with the model gateway stopped the wallet view loads from records and an activation approval executes. | `./smackerel.sh test e2e` |
| TP-07-04 | e2e-ui | `web/pwa/tests/shell_cards_activation_confirm.spec.ts` | **Regression:** SCN-117-017: for a `required_not_activated` offer the confirmation page shows the R-117-17 statement verbatim and the "Approve: I activated it" label; an issuer link passing the D-117-11 rule is shown as stored, and a link on an undeclared domain is replaced by "Smackerel has no link for this offer". | `./smackerel.sh test e2e-ui` |
| TP-07-05 | unit | `apps/card-rewards/tests/record_activation.test.ts` | `apply_record_activation` returns the `stale_version`, `not_required` and `already_recorded` refusals with no write, and on success one write carrying the execution-context ids. Path is in the app repository (SST `apps.repo_path`, F-PLAN-117-01). | `./smackerel.sh test unit` |

### Definition of Done

- [ ] SCN-117-008 Activation approval in the shell: activation is approved in the shell, the offer's activation state becomes `activation_recorded` by an approved `offer.record_activation` proposal carrying its ids and time, a receipt is shown and nothing is sent to any card issuer (first-party control variant). Its persistent regression test (`web/pwa/tests/shell_cards_activation.spec.ts`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-009 — Denial changes nothing: a denied activation proposal leaves the offer not activated. Its persistent regression test (`tests/e2e/cards_activation_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-010 — No model needed for screens and approvals: viewing the wallet and approving an activation both work with the model gateway stopped. Its persistent regression test (`tests/e2e/cards_activation_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-017 The confirmation says what activation means: the confirmation states that Smackerel records the owner's activation and does not contact the issuer, and shows the issuer link only under the D-117-11 rule. Its persistent regression test (`web/pwa/tests/shell_cards_activation_confirm.spec.ts`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] `offer.record_activation` is never auto-approved and its refusal codes reach the receipt as `outcome = failed` with no write.
- [ ] Every journey of the old card web UI has a declared action, a first-party form, or a listed owner decision (R-117-07).
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`, and `./smackerel.sh test e2e`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 8: Card-rewards sources and ladders over spec 118 (SCOPE-08)

**Renamed 2026-12-17.** Was "Port the extractor and the cron triggers". Design "Scope Order" (2026-12-16 addition) replaces it with card-rewards sources and ladders over spec 118. On the app-1 path, not the v1 demo path.
**Status:** Not Started
**Depends On:** SCOPE-03, SCOPE-04; spec 115 SCOPE-06, SCOPE-07, SCOPE-11 to SCOPE-15 (ladder, cache, budgets, dispatcher, wake) `[PLAT:115]`; spec 118 SCOPE-03 to SCOPE-08 (page, scheduler, feed, mail and capture) `[PLAT:118]`
**Resolved blocker (2026-12-16):** `[OWNER:F-117-EXTRACT-01]` is lifted (owner decision 2, design delegated): a schema-bound model extractor is acceptable as the last rung of spec 115's ladder only. This also resolves OD-117-5: email promos come through spec 118 `mail` sources.
**Owner decisions pending (default used, not blocking a start):** OD-117-7 (keep or delete `ml/app/card_categories.py`: decided at delivery from the model-rung wiring). Budget values are set at promotion from measured parallel-running counts.
**Requirements:** R-117-10, R-117-18, spec 115 R-115-21 to R-115-27
**Scenarios:** SCN-117-011
**Surfaces:** card-rewards app manifest (`sources[]`, `extraction_ladders[]`, `budgets`, triggers), app parser Functions per source, the ported `rotating-categories` model extractor using the existing JSON Schema and echo check (`internal/cardrewards/extract.go:54-74,190-197`), manifest cron trigger from `monthly_recommend_cron` (`config/smackerel.yaml:955-956`); the daily `scrape_cron` is replaced by `observed.changed` triggers

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-011 — Extraction is schema-bound
  Given an observed artifact from a spec 118 source (a changed issuer page, or allowlisted promo mail) processed by spec 115's extraction ladder
  When the parser returns no_match and the model output fails the schema
  Then no offer record is written and the run records the failure
```

> 2026-12-17: mirrors the amended spec.md text.

### Implementation Plan

- **Superseded 2026-12-17 (was the PR-04 wording correction: "issuer-page scraping only; a Gmail-promo extractor needs its own spec").** Owner decision 2 resolved it: email promos come through spec 118 `mail` sources (a deterministic selector over mail the corpus connector already ingests). No card-rewards code opens its own Gmail client or fetch path (R-117-18).
- Declare the sources of design D-117-13 as spec 118 manifest entries (pages, the Doctor of Credit feed, issuer promo and reminder mail, owner captures for Discover and the offer pages), with the tiers listed there. The production declarations go live in spec 118 SCOPE-11.
- One ladder per source kind: a parser rung for every source; a model rung only where a parser may meet unfamiliar text (the Chase Freedom Flex page with the ported `rotating-categories` extractor, unclassified allowlisted mail, owner captures). Both rungs failing on mail gives the `classification` wake reason; on a page, `extractor_repair`.
- Triggers: the monthly recommendation stays a cron trigger; the daily scrape becomes `observed.changed` triggers; a `source.failing` trigger may request a `source_repair` wake. Cron expressions and cadences are manifest data approved at promotion.
- Outputs: `rotation_observations`, `activation_opens_on`, `activation_deadline` and `activation_url` (with `activation_url_ref`, subject to D-117-11), and `promo_leads` (a lead never becomes an offer without a person).
- Parity for extraction uses recorded parser and model outputs; parser goldens come from observed artifacts stored during parallel running, not from the old code. Local inference is required for `high` sources (spec 115 SCOPE-12 refuses `remote`).
- The Python endpoint stays while the model rung calls it (OD-117-7).

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-08-01 | integration | `tests/integration/cards_extractor_test.go` | **Regression:** SCN-117-011: an observed artifact from a spec 118 page or mail source runs the ladder; the parser returns `no_match`, the model output fails the rotating-categories schema, no offer or category record is written and the Run ledger holds the failure; parity uses recorded outputs only. | `./smackerel.sh test integration` |
| TP-08-02 | integration | `tests/integration/cards_sources_ladder_test.go` | A recorded unchanged issuer page produces no Run and no model call; a changed page whose parser succeeds writes `rotation_observations` with no model call; a mail lead never becomes an offer without a person. | `./smackerel.sh test integration` |

### Definition of Done

- [ ] SCN-117-011 — Extraction is schema-bound: a schema failure writes no offer record and the run records the failure. Its persistent regression test (`tests/integration/cards_extractor_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] Sources, ladders, budgets and triggers are declared in the manifest; the old `card_rewards` cron keys are not read by the app; no card-rewards code opens a Gmail client or its own fetch path.
- [ ] On a day with no `observed.changed` event the app makes zero model calls (compared from `acquisition_events_emitted_total` and `apps_model_calls_total`, recorded in `report.md`).
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 9: Calendar delivery as an app effect (SCOPE-09)

**Status:** Blocked
**Depends On:** SCOPE-03, SCOPE-04; spec 116 SCOPE-04 (effect executor) `[PLAT:116]`; spec 115 SCOPE-03
**Blocked by:** `[OWNER:F-117-CAL-01]` the effect class (`self` with an auto-approve policy, `self` queued every month, or `outbound`) is the owner's decision. It also decides the promotion path: spec 115 interim promotion allows only apps with no `outbound` action, so an `outbound` class defers promotion of the version carrying the effect to spec 116 SCOPE-10, or the effect ships disabled and the old code keeps calendar delivery (which keeps part of `internal/cardrewards` alive and blocks scope 12). Not decided here.
**Owner decisions pending (default used, not blocking a start):** OD-117-1 default adopted: neutral package plus platform executor (spec 116 SCOPE-04).
**Requirements:** R-117-09, R-117-10 (n/a), NFR security (credential stays in the effect layer)
**Scenarios:** SCN-117-016
**Surfaces:** app function `calendar_events`, effect request `calendar.write`, spec 116 `internal/effects/calendar`

### Use Cases (Gherkin)

This scenario is **planning-added** (see the note). Its Given/When/Then is written by `bubbles.plan`.

```gherkin
Scenario: SCN-117-016 — Calendar delivery runs as an approved app effect
  Given the app requests calendar events as an effect of the class the owner approved at promotion
  When the effect is decided and executed by the platform effect executor
  Then each event is written once with the old stable identifier
    And a retry creates no duplicate
    And the Google credential is not read by the app
```

> **Planning-added scenario (not in `spec.md`).** Written by `bubbles.plan` to cover a gap the design pass found. Routed to `bubbles.analyst` (finding F-PLAN-ADD-01).

### Implementation Plan

- The app only requests the effect; the executor holds the Google credential (SST secret `CARD_REWARDS_GCAL_CREDENTIALS`, `config/smackerel.yaml:959-960`, `internal/config/secret_keys.go:42-43`); the credential is never copied into records or the bundle (spec 097 FR-097-07).
- Events keep `RecommendationUID` and `ReEnrollmentUID` identities so a retry never duplicates (SCN-117-006 covers identity parity).

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-09-01 | integration | `tests/integration/cards_calendar_effect_test.go` | **Regression:** SCN-117-016 — the monthly calendar events are requested as effects, decided under the class and policy the owner set, delivered once through the platform effect executor with the old stable identifiers, and a retry creates no duplicate. | `./smackerel.sh test integration` |

### Definition of Done

- [ ] SCN-117-016 — Calendar delivery runs as an approved app effect: calendar delivery runs as an app effect through the platform executor with stable identifiers and no duplicates. Its persistent regression test (`tests/integration/cards_calendar_effect_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] The owner-chosen effect class and auto-approve policy are recorded in the acceptance record and the manifest.
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 10: Rendered wallet from a second machine (SCOPE-10)

**Status:** Blocked
**Depends On:** SCOPE-03, SCOPE-04, SCOPE-07; spec 116 SCOPE-13, SCOPE-14 `[PLAT:116]`
**Blocked by:** `[REL]` a published Ozhiva release (X1 host kit in a published release; X2 a published release, which needs Ozhiva 025 findings closed, 031, 027 and owner inputs HC-1 to HC-7 and HC-9). Also Ozhiva spec 028 Scopes 6 and 7 through FR-030-009 (spec 116 SCOPE-14). A test-key candidate is not a release. `[OWNER:OD-117-4]` after the release operation inventory is read: whether a surface can collect text; if not, data entry stays in first-party forms.
**Requirements:** R-117-07, Success Signal
**Scenarios:** SCN-117-007
**Surfaces:** render function `render_wallet`, shell app route `/shell/apps/card-rewards`, Playwright harness

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-007 — The wallet is visible from another machine
  Given the shell with a pinned Ozhiva release
  When the owner opens it from a second machine over the first deployment's network (the tailnet on the owner's deploy host)
  Then the card-rewards wallet is shown from migrated records
```

> 2026-12-17: SCN-117-007 mirrors the text amended in spec.md on 2026-12-16.

### Implementation Plan

- A render function emits the full operation set from the snapshot because Ozhiva `templates.instantiate` re-binds resource references only and cannot show record values (shared contract "App surface template"). The operations available for text, lists and interaction are defined by the release and are UNVERIFIED until its operation inventory is read; the render function cannot be sized before then.
- Run the SCN-117-008 test a second time with a rendered control that prepares the proposal through the Ozhiva `actions.prepare` path.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-10-01 | e2e-ui | `web/pwa/tests/shell_cards_wallet.spec.ts` | **Regression:** SCN-117-007 — from a second machine on the tailnet the card-rewards wallet is shown rendered by the pinned Ozhiva release from migrated records, at desktop and phone width, with no horizontal scroll at phone width. | `./smackerel.sh test e2e-ui` |

### Definition of Done

- [ ] SCN-117-007 — The wallet is visible from another machine: the card-rewards wallet is shown from migrated records in the shell on a second machine on the tailnet. Its persistent regression test (`web/pwa/tests/shell_cards_wallet.spec.ts`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] The rendered-surface variant of the activation journey passes (second run of the scope 07 activation test with a rendered control).
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`, and `./smackerel.sh test e2e`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 11: Owner acceptance record (SCOPE-11)

**Status:** Blocked
**Depends On:** SCOPE-03, SCOPE-05, SCOPE-06, SCOPE-07, SCOPE-08, SCOPE-09, SCOPE-10
**Blocked by:** `[REL]` the rendered journey is part of what the owner accepts and cannot be accepted before spec 116 rendering exists; `[OWNER:acceptance]` only the owner can accept parity; `[AUTH]` the acceptance is an approved queue action decided in the shell.
**Requirements:** R-117-06, P-ACCEPT
**Scenarios:** none in spec.md; scope is traced to the requirements above
**Surfaces:** queue action of class `self` creating `platform.cutover` `acceptance`

### Implementation Plan

- The acceptance record carries the report digest, the comparison digest, the list of accepted differences and a statement whether old writes are frozen (OD-117-3). It is created through the approval queue and decided in the shell. No agent may create or approve it.

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-11-01 | e2e-api | `tests/e2e/cards_acceptance_test.go` | Acceptance is a queued action decided in the shell; the record carries the four fields; an agent-written record is refused. | `./smackerel.sh test e2e` |

### Definition of Done

- [ ] The acceptance record exists only because the owner decided it in the shell; this item is checked only after a real owner decision and cites the Decision row, never a fixture.
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Scope 12: Delete the bespoke implementation (SCOPE-12)

**Status:** Blocked
**Depends On:** SCOPE-01 to SCOPE-11 (every migrate scope; the contract step waits for all of them); spec 118 SCOPE-11 (the ledger evidence for the connector gate) `[PLAT:118]`
**Blocked by:** `[REL]` and `[OWNER]` through scope 11 (no acceptance record can exist before the rendered journey is accepted). `[OWNER:F-PLAN-117-02]` where the invite-admin link lives once `/cards/admin` is gone. Also `[OWNER:F-117-CAL-01]` through scope 09. The connector group alone also waits on spec 118 evidence (D-117-14).
**Owner decisions pending (default used, not blocking a start):** F-117-FLAG-01 (removal of the `card_rewards` flag in both bundles belongs to `bubbles.train`), F-117-SPEC097-01 (spec 097 banner reads `in_progress` while its state says `done`; reconcile at archive).
**Requirements:** R-117-12, R-117-13, R-117-14, R-117-18
**Scenarios:** SCN-117-013, SCN-117-019
**Surfaces:** see the reconciled deletion list below

### Use Cases (Gherkin)

Mirrored from [`spec.md`](spec.md) section 7, Given/When/Then unchanged, with the `Scenario:` line carrying the id.

```gherkin
Scenario: SCN-117-013 — Deletion is complete and nothing dangles
  Given parity is accepted
  When the deletion step completes
  Then the deletion list items are gone
    And a build, a unit run and a route inventory show no reference to the removed code
```

```gherkin
Scenario: SCN-117-019 Deletion of the bespoke connector waits for spec 118
  Given parity is accepted
    And no spec 118 source has replaced the card-rewards connector
  When the deletion step runs
  Then internal/connector/cardrewards is not deleted
    And the deletion report names spec 118 as the blocker
```

### Implementation Plan

- **Wide-refactor contract step.** Staged expand (scopes 01 to 03) then migrate (scopes 04 to 11) then contract (this scope). This scope depends on every migrate scope and on a consumer-trace proof of zero remaining callers (Gate G043). No integration-branch exception is used.
- Run as a separate guarded command refused without an acceptance record (scope 06), one commit per group so a failure can be reverted. A second reference search runs immediately before deletion; the delivery-time search, not the lists below, is authoritative.

**Reconciled deletion list (PR-01)**

- Domain: `internal/cardrewards/` including `testdata/`; `gcal_client.go` is NOT deleted with it: it already moved to `internal/effects/calendar` in spec 116 SCOPE-04.
- API: `internal/api/cardrewards.go`; `CardRewardsHandler` and `CardRewardsWebHandler` fields in `internal/api/health.go:205-210,288-297`; mounts in `internal/api/router.go` (`:357-360`, `:568-579`).
- Web: `internal/web/cardrewards.go`, `cardrewards_templates.go`, `cardrewards_dashboard_templates.go`, `cardrewards_render_test.go`; the "Cards" link in `internal/web/appshell.go:31` and its test. The invite admin (`invites.go`, `invites_templates.go`) is NOT deleted: scope 01 moved it.
- Scheduler and wiring: `internal/scheduler/cardrewards.go` and test, references in `internal/scheduler/scheduler.go`, `cmd/core/wiring_cardrewards_scheduler.go`, card references in `cmd/core/{connectors,services,wiring,main}.go`.
- Connector and import tool: `internal/connector/cardrewards/`, `cmd/cardrewards-import/`, `internal/cardrewards/import.go`. **Connector gate (added 2026-12-17, D-117-14):** the deletion command runs the replacement test first: for every entry of the deployment's `card_rewards.sources`, either a live spec 118 `page` source in the card-rewards manifest targets the same URL or its declared successor and its acquisition ledger shows a completed attempt (`not_modified`, `unchanged` or `changed`) within its cadence window, or the entry is retired with a recorded reason (Discover moves to `owner_capture`). It reads the spec 118 ledger, not code. If any entry fails, the command deletes everything else in group order, leaves `internal/connector/cardrewards` and its `cmd/core/connectors.go` wiring, and the deletion report names spec 118 and each unreplaced source.
- Config: `internal/config/cardrewards.go` and test; card references in `internal/config/config.go`, `internal/config/secret_keys.go:42-43`; the `card_rewards:` block `config/smackerel.yaml:953-970` and comment lines; flag `card_rewards` in `config/feature-flags.mvp.yaml` and `config/feature-flags.next.yaml` (flag edits are `bubbles.train`).
- Experience inventory: `internal/experience/consumer_inventory.go:173`.
- Tables: one forward migration dropping the ten tables in dependency order (`card_recommendations`, `signup_bonuses`, `card_selections`, `card_offers`, `rotating_category_observations`, `rotating_categories`, `category_aliases`, `user_cards`, `card_runs`, `card_catalog`); `057_card_rewards.sql` stays in the tree; the spec 111 manifest classification of the ten tables is removed in the same change.
- **Added by planning, missing from `spec.md` R-117-12 (PR-01):** Python sidecar `ml/app/card_categories.py`, the card endpoint in `ml/app/main.py`, card types in `ml/app/domain.py`, `ml/tests/test_card_categories.py`, card references in `ml/tests/conftest.py`, `ml/tests/test_ollama_*.py` and `ml/tests/test_synthesis.py`, fixture `ml/tests/fixtures/card_rewards_missing_concepts.json`: kept if the app extractor still calls that endpoint (OD-117-7).
- **Added (PR-01), tests:** Go `tests/integration/card_rewards_migration_test.go`, `tests/integration/cardrewards_extract_test.go`, `tests/e2e/cardrewards_api_test.go`. Playwright: this run found TEN files matching `web/pwa/tests/cardrewards_*.spec.ts` (`admin`, `bonuses`, `categories`, `chrome`, `dashboard`, `invites`, `offers_selections`, `recommendations`, `rotating_verify`, `wallet`), not the five the design lists. **`cardrewards_invites.spec.ts` is spec 093 SCOPE-03 and must NOT be deleted;** it is renamed and re-homed after the owner settles the SCN-093-13 link (F-PLAN-117-02). Card cases inside `coherent_foundation_canary.spec.ts`, `coherent_appearance.spec.ts`, `unified_journey.spec.ts`, `synthesis_truth.spec.ts` and `chaos_saga_20260702.spec.ts` (found by this run's grep); the design also lists `qf_decisions_surface.spec.ts`, where this run's grep for `cardrewards|card_rewards|/cards` found no match.
- **Added by this run's grep, in neither the spec nor the design list (PR-01):** `scripts/runtime/go-integration.sh:53` names `./internal/cardrewards/...` in the Go test package list, so the integration runner breaks when the package goes; `scripts/commands/config.sh` card env generation (`CARD_REWARDS_*`, lines near 516 and 1814-1831); `config/acceptance/fault-profiles.v1.yaml` lines 169-172 (a fault profile for the Card Rewards read); `docs/smackerel.md`.
- **Added (PR-01), docs:** card references in `docs/Development.md` (package table row for `internal/cardrewards/` and connector row).
- Specs: move 083, 092 and 097 to `specs/_archive/`, update `specs/_archive/README.md` (row 11 already says "Retire when the card-rewards app reaches parity"), reconcile spec 097's banner against its state (F-117-SPEC097-01).

### Test Plan

| ID | Type | File/Location | What it proves | Command |
|---|---|---|---|---|
| TP-12-01 | integration | `tests/integration/cards_deletion_complete_test.go` | **Regression:** SCN-117-013 — after deletion a second reference search, `./smackerel.sh check`, the unit run and the route inventory show no reference to the removed code, the ten tables are dropped by a forward migration, and the deletion list items are gone. | `./smackerel.sh test integration` |
| TP-12-02 | integration | `tests/integration/cards_consumer_trace_test.go` | Consumer trace (Gate G043): a repository-wide reference scan after each deletion group finds zero remaining callers of the removed form. | `./smackerel.sh test integration` |
| TP-12-03 | integration | `tests/integration/cards_connector_gate_test.go` | **Regression:** SCN-117-019: with an acceptance record and one old source entry with no completed spec 118 attempt in its window, the deletion step keeps `internal/connector/cardrewards` and its wiring, deletes the other groups, and the report names spec 118 and the unreplaced source; with every entry replaced or retired, the connector group is deleted. | `./smackerel.sh test integration` |

### Definition of Done

- [ ] SCN-117-013 — Deletion is complete and nothing dangles: after acceptance the deletion list is complete and nothing dangles. Its persistent regression test (`tests/integration/cards_deletion_complete_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] SCN-117-019 Deletion of the bespoke connector waits for spec 118: the connector is kept and spec 118 is named while any old source is unreplaced. Its persistent regression test (`tests/integration/cards_connector_gate_test.go`) fails before the change and passes after it, both runs recorded in `report.md`.
- [ ] Consumer-trace proof shows zero remaining callers of the old form before the contract step starts and after each group.
- [ ] The reconciled deletion list was re-confirmed by a second reference search immediately before deletion and every addition above was either deleted or recorded as kept with a reason.
- [ ] Specs 083, 092 and 097 are archived and `specs/_archive/README.md` is updated; spec 097 banner and state agree.
- [ ] No spec packet is added for the app itself (R-117-14).
- [ ] Broader regression suite passes with no previously green test broken: `./smackerel.sh test unit` and `./smackerel.sh test integration`, and `./smackerel.sh test e2e`.
- [ ] Build Quality Gate: `./smackerel.sh check`, `./smackerel.sh lint` and `./smackerel.sh format --check` report zero warnings, no skipped or ignored tests, artifact lint clean, and documentation for the touched surface updated (`docs/Development.md` and the managed docs named in the Implementation Plan).

---

## Open Items And Owner Decisions

| Id | Item | Plan default | Route |
|---|---|---|---|
| F-117-EXTRACT-01 | Model extractor under "no agent" | **Resolved 2026-12-16 (owner decision 2, design delegated):** last ladder rung only; scope 08 unblocked and re-planned over spec 118 | closed |
| F-117-CAL-01 | Calendar effect class and promotion path | Not decided; executor is class-agnostic (spec 116 scope 04) | Owner, `bubbles.design` |
| F-117-ACTIV-01 | Activation records Smackerel state only, not the issuer | **Resolved 2026-12-16 (owner decision 3, design delegated):** owner attestation `activation_recorded`; planned in scopes 03 and 07 | closed |
| F-117-SPEC097-01 | Spec 097 banner `in_progress` versus state `done` | Reconcile at archive | `bubbles.plan` (scope 12) |
| F-117-FLAG-01 | Remove `card_rewards` flag | Route to `bubbles.train` after deletion | `bubbles.train` |
| OD-117-1 | Who builds `calendar.write` execution | Spec 116 scope 04 (neutral package plus executor), decided in plan | Owner confirms class |
| OD-117-2 | Which card actions auto-approve by policy | Activation queued; other `self` edits by policy | Owner |
| OD-117-3 | Freeze old writes at acceptance | Yes, recorded in the acceptance record | Owner |
| OD-117-4 | Can a surface collect free text | First-party forms if the release has no input operation; v1 default stays first-party shell forms. Ozhiva spec 032 (`specs/032-input-controls`) plans input controls: planning only, after v1 | Owner after reading the release inventory |
| OD-117-5 | "Gmail-promo" wording | **Resolved 2026-12-16 (owner decision 2):** email promos come through spec 118 `mail` sources; PR-04's "scraping only" default is superseded (scope 08) | closed |
| OD-117-8 | Per wallet card and quarter activation offers for rotating categories | PROPOSED after parity; not in any scope yet | Owner |
| F-117-ACTIV-LT-01 | Long-term issuer-side activation needs owner-held inputs | Not v1; recorded in design D-117-10 | Owner, later spec |
| OD-117-6 | Exactness keyword for ratios and last-writer protection | Raised against spec 114 (OD-114-6) | `bubbles.design` |
| OD-117-7 | Keep `ml/app/card_categories.py` | Decide at delivery | `bubbles.plan` |
| F-PLAN-117-01 | Location of the card-rewards app repository (SST `apps.repo_path`) versus goldens that must survive deletion | Assume a separate app repository; owner to confirm | Owner |
| F-PLAN-117-02 | Spec 093 SCN-093-13 asserts an "Account Invites" link on `/cards/admin`; "tests pass unchanged" cannot hold after deletion | Keep the link during parallel running; owner and spec 093 decide the new home before scope 12 | Owner |
| F-PLAN-ADD-01 | Scenarios SCN-117-015 and SCN-117-016 are planning-added | Kept and labelled | `bubbles.analyst` |

## Planning Reconciliations Touching This Packet

Logged in full in [report.md](report.md). `spec.md` was **not** edited (it is owned by `bubbles.analyst`); each item below changes the plan only and is routed for a spec text amendment where noted.

- **PR-01 (deletion list omissions).** Added to scope 12: `ml/app/card_categories.py` and tests, the card Go integration and e2e tests, ten (not five) `cardrewards_*.spec.ts` Playwright files of which one is spec 093's, card cases in six mixed specs, `docs/Development.md`, plus `scripts/runtime/go-integration.sh`, `scripts/commands/config.sh`, `config/acceptance/fault-profiles.v1.yaml` and `docs/smackerel.md` found by this run's grep. `spec.md` R-117-12 unchanged.
- **PR-02 (`/admin/invites`).** Re-homed in scope 01 before any deletion; new finding F-PLAN-117-02 about the SCN-093-13 link.
- **PR-03 (effect executor home).** `calendar.write` execution and the Google credential live in spec 116 scope 04. Non-goal 1 is read as "no new platform capability beyond 114 to 116". Spec 117 scope 09 consumes it; `gcal_client.go` is not deleted with the package.
- **PR-04 ("Gmail-promo").** The code scrapes issuer pages; scope 08 ports scraping only.
- **PR-08 (interim promotion and calendar class).** Scope 09 states both consequences of an `outbound` classification; the owner decides.
- **PR-09 (expand, migrate, contract).** Declared in `state.json` and run through `expand-migrate-contract-guard.sh` (result in `report.md`).
- **PR-16 (2026-12-16 additions, planned 2026-12-17).** SCOPE-03 gains SCN-117-018 and the activation mapping; SCOPE-07 becomes `offer.record_activation` and gains SCN-117-017; SCOPE-08 is renamed and re-planned over spec 118 and the spec 115 ladder with its owner blocker removed (PR-04 superseded); SCOPE-12 gains the D-117-14 connector gate and SCN-117-019. SCN-117-008 and SCN-117-011 mirror the amended spec text.

<!-- plan counts: test-plan rows 27, DoD items 63 (recounted 2026-12-17) -->
