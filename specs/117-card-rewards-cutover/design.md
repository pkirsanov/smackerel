# Design: 117 Card Rewards Cutover

**Status:** `not_started` · **Workflow mode:** `product-to-planning` · **Release train:** `next`
**Owner of this artifact:** `bubbles.design`
**Design pass run:** 2026-12-15 by `bubbles.design`, against the working tree at commit `d200fde5` · **Amended:** 2026-12-16 by `bubbles.design` against `a026ab44` plus the uncommitted `bubbles.ux` sections (owner decisions 2 and 3: activation state machine and `offer.record_activation`, extraction under the spec 115 ladder over spec 118 sources, connector deletion gate)
**Requirements:** [spec.md](spec.md) · **Plan of record:** [docs/Direction.md](../../docs/Direction.md) §4 app 1, §3 Phase 4, §9, §10
**Depends on:** [114 design](../114-typed-record-store/design.md), [115 design](../115-app-runtime/design.md), [116 design](../116-app-shell-and-approval-queue/design.md), [118 design](../118-change-aware-source-acquisition/design.md) (app-1 completion only)

**No source file was changed and no test was run by either pass.** Every code reference is a read of the working tree, cited `path:line`. Nothing here is execution evidence. Parity, migration and deletion claims are plans; none has run. Decisions marked **PROPOSED** need an owner or peer decision. This is a platform cutover packet, not a packet for the app (constitution Platform Direction Amendment, `.specify/memory/constitution.md:101-110`). No earlier design.md exists.

---

## Design Brief

### Current State

Card rewards is 11,349 lines of Go in `internal/cardrewards` including tests (`wc -l`, 2026-12-15), ten tables in `internal/db/migrations/057_card_rewards.sql`, a REST handler (`internal/api/cardrewards.go:36-65`), a server-rendered UI with 40-plus routes (`internal/web/cardrewards.go:157-217`), a scheduler (`internal/scheduler/cardrewards.go`, `cmd/core/wiring_cardrewards_scheduler.go`), a connector (`internal/connector/cardrewards`), an import tool (`cmd/cardrewards-import`), config (`internal/config/cardrewards.go`, `config/smackerel.yaml:953`), a Google Calendar write client inside the domain package (`internal/cardrewards/gcal_client.go`), and a Python extraction endpoint (`ml/app/card_categories.py`). The optimizer is a pure function (`optimize.go:461`). "Activation" is a boolean in Smackerel's own table (`types.go:87-88`) flipped by `Service.UpdateOffer` (`service.go:250`) via `OfferToggle` (`internal/web/cardrewards.go:487`). Nothing contacts an issuer.

### Target State

Card rewards is a frozen app (spec 115 bundle) over records (spec 114), shown in the shell (spec 116), with the activation decided in the queue. Old and new run in parallel until the owner accepts a parity comparison that was produced by executed runs. Then the old code, tables, config, tests and specs are removed in one deletion step.

### Patterns to Follow

- Platform specs deliver mechanisms; this packet adds none (spec 117 Non-goal 1). Exceptions found are reported as gaps below, not absorbed silently.
- Backup before change: `./smackerel.sh backup` (`scripts/commands/backup.sh`) and `./smackerel.sh backup-restore-test` (`smackerel.sh:877`).
- Forward-only migrations (`internal/db/migrate.go:46-95`).
- The existing CCManager fixtures as parity inputs: `internal/cardrewards/testdata/ccmanager/*.json`.
- Archive convention: `specs/_archive/README.md` (row at line 11 already says "Retire when the card-rewards app reaches parity").

### Patterns to Avoid

- Deleting before the owner accepts parity (P-DELETE-LAST, SCN-117-012).
- Inspection as parity evidence (R-117-15). Only executed output counts.
- Carrying `float64` into the record store for amounts (`types.go:80,212`).
- Assuming the deletion list in `spec.md` is complete. It is not (see Deletion List).
- Letting an app hold the Google Calendar credential (`config/smackerel.yaml:959-960`, SST secret `CARD_REWARDS_GCAL_CREDENTIALS`).

### Resolved Decisions

D-117-1 to D-117-7 below, and (2026-12-16) D-117-10 to D-117-14: the offer activation state machine and record fields, the `offer.record_activation` action and its receipt, the issuer link source rule, the activation deadline field, extraction under the spec 115 ladder over spec 118 sources (with a per-source parser or model choice), and the gate on deleting `internal/connector/cardrewards`.

### Open Questions

Calendar effect class (OD-117-1, F-117-CAL-01), which actions auto-approve (OD-117-2), whether surfaces can collect text input (OD-117-4), quarterly rotating activation per wallet card (OD-117-8, new), the reference search before deletion (F-117-INVENTORY-01). Resolved 2026-12-16: the Gmail-promo wording (OD-117-5), model extractor under "no agent" (F-117-EXTRACT-01), activation meaning (F-117-ACTIV-01). See [Open Decisions](#open-decisions).

---

## Verified Starting Facts

| Claim | Evidence |
|---|---|
| Ten tables and their columns | `057_card_rewards.sql:16,37,58,73,97,115,133,154,176,188` |
| `Offer.Rate` and `CardRecommendation.Rate` are `float64`; cents are `int` | `internal/cardrewards/types.go:80,212`; `057_card_rewards.sql` `rate NUMERIC`, `limit_cents INT` |
| Optimizer is a pure function over inputs, aliases and `now`; tie-break is stable and ends on `UserCard.ID` | `internal/cardrewards/optimize.go:461-520` |
| Recommender clock is injectable | `internal/cardrewards/recommend.go:26,37` |
| Calendar identity functions are pure | `internal/cardrewards/calendar.go:119,125,131` (`RecommendationUID`, `ReEnrollmentUID`, `slugCategory`) |
| Reconciler merge is a pure function | `internal/cardrewards/reconcile.go:91` (`mergeObservations`) |
| Google Calendar client lives in the domain package and uses a managed secret | `internal/cardrewards/gcal_client.go:1-30`; `internal/config/secret_keys.go:42-43` |
| Extraction today is scraping issuer pages through a sidecar endpoint; no Gmail code in the package | `internal/cardrewards/extract.go:402,435`; `grep -il gmail internal/cardrewards/*.go` returns no file |
| Python endpoint exists | `ml/app/card_categories.py`, `ml/app/main.py`, `ml/tests/test_card_categories.py` |
| `/admin/invites` is registered by the card-rewards web handler | `internal/web/cardrewards.go:210-218`; `internal/web/invites.go:3-6,99`; `internal/api/health.go:205-210` |
| Nav link to `/cards` | `internal/web/appshell.go:31` |
| Consumer inventory entry | `internal/experience/consumer_inventory.go:173` |
| Flag in both bundles | `config/feature-flags.mvp.yaml:6,16`; `config/feature-flags.next.yaml:6` |
| Tests that reference card rewards | `tests/integration/card_rewards_migration_test.go`, `tests/integration/cardrewards_extract_test.go`, `tests/e2e/cardrewards_api_test.go`, five `web/pwa/tests/cardrewards_*.spec.ts`, plus references in `coherent_foundation_canary.spec.ts`, `coherent_appearance.spec.ts`, `unified_journey.spec.ts`, `synthesis_truth.spec.ts`, `qf_decisions_surface.spec.ts` |
| Spec 097 banner says `in_progress`; its `state.json` says `done` | `specs/097-card-rewards-gcal-delivery/spec.md:3`; `state.json` `"status": "done"` |
| Muse goal is a behavioural reference only | Direction §4 app 1 |
| `card_offers` has `activation_required` and `activated` booleans and no activation deadline or link column | `057_card_rewards.sql:73-91`; `internal/cardrewards/types.go:87-88` |
| Rotating categories carry `activation_required` per card and period, but nothing records whether the owner activated a quarter | `057_card_rewards.sql:154-173` (`rotating_categories`); no per-wallet activation column in the ten tables |
| The extraction schema has `activation_required` and no deadline or link field | `internal/cardrewards/extract.go:54-74` |
| The card-rewards connector is started under the connector supervisor, so every fetched page is also published into the corpus pipeline (stored in `artifacts`, then `artifacts.process` for ML processing); the refresh pipeline calls the same connector's `Sync` again | `cmd/core/connectors.go:438-458`; `internal/connector/supervisor.go:355-361`; `internal/pipeline/ingest.go:93-97,142`; `cmd/core/wiring_cardrewards_scheduler.go:53`; `internal/cardrewards/pipeline.go:144` |
| The connector refuses every redirect | `internal/connector/cardrewards/connector.go:93-98` |

---

## Architecture Of The Cutover

```text
 phase 0  backup + restore test                      old serves, owner's system of record
 phase 1  migrate rows ──► records (writer: migration)    idempotent, per-table report
 phase 2  app bundle runs on records; old still serves   (parallel, P-PARALLEL)
 phase 3  parity: golden outputs from OLD code ── compare ── app outputs
 phase 4  owner reviews report + comparison, accepts or rejects        (P-ACCEPT)
 phase 5  deletion (one step, refused until acceptance recorded)       (P-DELETE-LAST)
```

During phases 1 to 4 the old tables remain the system of record. The app reads records but writes only after acceptance of the first rendered journey, or into the record namespace that parallel running reads. SCN-117-014 requires that a rollback leaves the old pages as the system of record and that no migrated-record write reaches the old tables. The design therefore makes the sync one way (old tables to records) until acceptance. Re-running the migration refreshes the records from the old tables. Writes made through the new app during parallel running are real records the owner may keep or discard; they are not mirrored back. Whether to freeze old writes at acceptance is part of the acceptance record.

## Capability Foundation

Not applicable. This packet creates no reusable capability (spec 117 section 4). The reusable parts are specified in 114, 115, 116 and (for acquisition) 118. One gap was reported below in the 2026-12-15 pass: effect execution had no owner. `bubbles.plan` has since placed the effect executor in spec 116 SCOPE-04.

### Single-Implementation Justification

This packet is one-time cutover work for one app. Card-rewards is the only implementation and there is no second variant to share with: migration, parity, activation wording and deletion are specific to the ten `057_card_rewards.sql` tables and the `internal/cardrewards` code. Every reusable mechanism it needs (records, runtime, extraction ladder, queue, shell, acquisition) is a foundation in specs 114, 115, 116 and 118, and this packet only consumes them.

## Card-Rewards Data Map

Namespace `app.card-rewards` (spec 114 D-114-1; app id equals namespace). Record id is the source row's primary key, verbatim, so a re-run addresses the same record. Every collection is registered with a JSON Schema whose money properties are exact (spec 114 D-114-5).

| Source table (`057_card_rewards.sql`) | Collection | Record id | Authorship (person-authored fields) | Notes |
|---|---|---|---|---|
| `card_catalog` (`:16`) | `catalog` | `id` (TEXT slug) | none: `source` is `seed`, `discovery` or `manual`; for `manual` rows every field is person-authored by the last-writer rule | `annual_fee_cents` minor units. `base_benefits`, `rotating_benefits`, `selectable_benefits`, `perks` are JSONB: kept as nested objects validated by sub-schemas. `aliases TEXT[]` is an array of strings |
| `card_runs` (`:37`) | `runs` | `id` | none (derived) | Becomes historical; new runs live in the spec 115 ledger. Migrated as history only, collection marked closed to new writes |
| `user_cards` (`:58`) | `wallet_cards` | `id` | `nickname`, `note`, `active` | `card_catalog_id` is a string reference to `catalog`. Unique `(card_catalog_id, nickname)` enforced by app logic and a migration-time check, not by the store |
| `card_offers` (`:73`) | `offers` | `id` | `notes`, `activation_url` and `activation_deadline` when a person set them, and any field a person last edited; `activation` is written only by migration or an approved `offer.record_activation` | `limit_cents` minor units; `rate` exact decimal string; `starts_on`, `ends_on` are business dates stored as ISO date strings in the body, distinct from record valid time. The two booleans `activation_required` and `activated` become one `activation` object (D-117-10). New optional fields `activation_url` (D-117-11) and `activation_deadline` (D-117-12) are null for every migrated row |
| `card_selections` (`:97`) | `selections` | `id` | `enrolled`, `tier`, `category` | Unique `(user_card_id, period_label, tier, category)` as above |
| `signup_bonuses` (`:115`) | `bonuses` | `id` | `spend_progress_cents`, `met` | cents minor units |
| `rotating_category_observations` (`:133`) | `rotation_observations` | `id` | none (derived, extractor provenance) | `confidence` exact decimal; `extraction_run_id` becomes a ledger reference string; `source_url`, `source_evidence` keep provenance fields |
| `rotating_categories` (`:154`) | `rotation_current` | `id` | `manual_override` rows: every field a person set | Existing `manual_override` flag is the current analog of per-field protection |
| `category_aliases` (`:176`) | `category_aliases` | `id` | `starred`, `priority` unless `built_in` | `built_in` rows are derived from the app bundle |
| `card_recommendations` (`:188`) | `recommendations` | `id` | `starred_override` | `calendar_event_uid` kept; `starred` is derived unless overridden |

Money and exactness (R-117-04, SCN-117-003): every `*_cents` integer becomes `x-money: minor_units`. `rate` and `confidence` are `NUMERIC` in the table but `float64` in Go (`types.go:80,212,196`). In records they are exact decimal strings so no float is stored. The optimizer's float arithmetic is reproduced in the app with IEEE doubles. Parsing a decimal string to a double is correctly rounded in both Go (`strconv.ParseFloat`) and JavaScript (`Number`), so equal inputs should give equal doubles. That is an argument, not evidence; the parity run is the evidence.

Gap in the store design this map exposes. Spec 114 design D-114-5 defines `x-money` for money and `x-authorship` per property. Card rewards needs two more things: (a) an exact decimal for non-money rates (spec 114 P-EXACT already says "money, dates and ratios"), and (b) protection of a field that was extracted and then hand-edited. Today `rotating_categories.manual_override` and `card_recommendations.starred_override` do this by hand. The store records last-writer class per field per version (`record_versions.field_authorship`), but D-114-5 enforces only the schema-level marker. These are raised as OD-117-6 against spec 114's design (a rename of `x-money` to a general exactness keyword, and a last-writer protection rule), not worked around here.

Referential integrity moves from foreign keys to the migration report: every reference (`card_catalog_id`, `user_card_id`, `extraction_run_id`, `recommended_user_card_id`) is checked at migration and a dangling one is listed as a skipped row with a reason. The old `ON DELETE CASCADE` behaviour (offers, selections and bonuses of a deleted card) becomes app logic in the delete action; this is parity-tested.

Timestamps. `created_at` is kept as a body field. `updated_at` is dropped because versions carry it. Each migrated record gets one version with `valid_from = source updated_at`, `tx_time = migration time`, writer class `migration`, writer id `card-rewards-import` (PROPOSED). Real edit history before the migration does not exist in the source and is not invented.

## Migration (D-117-1)

Command: `./smackerel.sh cards migrate-to-records` (name final at delivery; single CLI, constitution Principle 7), run inside the core container like the `assistant)` case (`smackerel.sh:858-873`).

1. **Backup gate.** The command refuses to run unless a backup file younger than a threshold exists and `./smackerel.sh backup-restore-test` has passed for it (R-117-01, P-BACKUP). The threshold is an SST key (`cards_cutover.backup_max_age_s`), not coded.
2. **Read** each table in one repeatable-read transaction so the source view is consistent.
3. **Transform** per the map above using one function per table, schema-validated by `records.Put`. A row failing validation is not written; it appears in the report with the field.
4. **Write** with writer class `migration`. Idempotence (R-117-03, SCN-117-002): record id equals the source id; before writing, compare the canonical digest of the new body with the latest version's `content_digest`; equal means no new version, so a re-run adds nothing and produces identical records.
5. **Report** per table: rows read, records written, unchanged, skipped with reason. Stored as a record in a platform namespace (`platform.migrations`, collection `reports`) and printed. Counts must reconcile: `read = written + unchanged + skipped` (SCN-117-001).
6. **Seal** a snapshot of the namespace and record its id in the report. That snapshot is the input to every parity run.

The migration job is idempotent and safe to repeat during parallel running. It is not run after deletion.

## Parity (D-117-2 to D-117-5)

### ParitySet

A fixed set of recorded inputs with expected outputs, committed as the app's tests (so they survive deletion of the old code, which is what makes parity checkable after the cutover).

| Behaviour | Old entry point | Input | Golden output |
|---|---|---|---|
| Optimizer | `cardrewards.Optimize` (`optimize.go:461`) | `testdata/ccmanager` wallet, offers, selections, aliases, plus a fixed `now` per case | `OptimizationResult` JSON per query category |
| Points are not cash | `Optimize` and `evaluateCard` (`optimize.go:284`) | A points card against a cash-back card | Ranking and `Rate`/`RateType` per SCN-117-005 |
| Rotation reconcile | `mergeObservations` (`reconcile.go:91`) | Disagreeing observations and a threshold | `MergeOutcome` JSON |
| Recommendations | `Recommender.GenerateRecommendations` (`recommend.go:135`) with a fixed clock | One monthly period | `RecommendationReport` JSON |
| Calendar identity | `RecommendationUID`, `ReEnrollmentUID` (`calendar.go:119,125`) | Period and category pairs | Stable UID strings |
| Optimization report | `BuildOptimizationReport` (`recommend.go:215`) | Same snapshot | Report JSON |
| Extraction | `SidecarExtractor` (`extract.go:127`) | Recorded model outputs only | Validated or refused per schema (SCN-117-011); parity cannot call a model |

Goldens are produced by a Go harness that runs the **old** code on the ParitySet inputs once, before any deletion, writing JSON files. The harness is a temporary test under `internal/cardrewards` (deleted with the package). The goldens, not the harness, are kept. Producing them requires running code; it is a delivery task and has not been done.

### Comparison

For each row of the ParitySet, run the app bundle on the sealed snapshot via spec 115's runner and compare canonical output bytes with the golden. Differences are listed, each with a proposed disposition: a bug in the port (fix) or an accepted difference (owner decision, written to the acceptance record). Expected sources of difference, from reading the code: float formatting in `formatRate` (`optimize.go:441`), time-zone handling in `offerActive` and `selectionActive` (`:213,228`, `dateOf` at `:206`), and ordering of equal-rate picks (the old tie-break ends at `UserCard.ID`, `:495`; the port must keep it). These are risks to test, not findings.

### Acceptance record

The owner's acceptance is a recorded Decision in a platform collection (`platform.cutover`, `acceptance`), created through the approval queue as an action of class `self` decided in the shell, containing: report digest, comparison digest, list of accepted differences, and a statement of whether old writes are frozen. The deletion command reads this record and refuses without it (SCN-117-012). The owner's journey acceptance (the rendered wallet from a second machine and an approved activation) is part of what they accept; it cannot be accepted before spec 116's rendering scopes exist.

## The App (what spec 115 and 116 consume)

Not specified as a packet (constitution amendment); recorded here only where the platform needs it.

- **Functions:** `optimize`, `recommend`, `reconcile`, `calendar_events` (pure), `render_wallet` (render function), `apply_record_activation` (action Function), and the parser Functions of [Extraction Under The Ladder](#extraction-under-the-ladder-d-117-13).
- **Action `offer.record_activation`** (renamed 2026-12-16 from `activate-offer`, which suggested an issuer action): specified in [Offer Activation](#offer-activation-d-117-10-to-d-117-12). Class `self`. It sends nothing to an issuer.
- **Denial** writes nothing (SCN-117-009); the proposal is `denied` and the offer is unchanged.
- **Wallet screen:** a render function from the snapshot. Ozhiva `templates.instantiate` re-binds resource references only and cannot show record values (Direction §9 shared contract), so the function emits the full operation set from the snapshot. What operations exist for text, lists and interaction declarations is defined by the Ozhiva release and is **UNVERIFIED** here; the design cannot size the render function until the release's operation inventory is read.
- **Every journey of R-117-07** needs a replacement or an owner decision. The old journeys (`internal/web/cardrewards.go:157-217`): wallet add, add custom, edit, toggle, delete; offers CRUD and toggle; selections CRUD; bonuses create and progress; category upsert; recommendations list, upsert, star, regenerate; rotating verify; report; dashboard; admin scrape-now and sync-calendar-now; and `/admin/invites`. Every mutating journey becomes a declared action. Whether a surface can collect free text (nickname, note, notes, spend progress) is not known: Ozhiva's interaction declarations are shown with `requiredArgumentKeys` supplied by the host (`demo/core.mjs:389-407`), and I found no text-input operation. If none exists in the release, data-entry journeys are served by first-party shell forms that call the prepare API (spec 116 `POST /shell/api/proposals`), not by surfaces. That is allowed (no AI-authored script) but changes the shape of "the app shows its screens". OD-117-4. Ozhiva input controls are now planned as Ozhiva spec 032 (`specs/032-input-controls`), planning only, after v1 and not part of v1; the default (first-party shell forms) stands for v1.

## Offer Activation (D-117-10 to D-117-12)

Owner decision 3, owner-stated 2026-12-16 (verbatim): "design for best long term and what makes sense in v1". The owner's standing rules forbid any agent or Smackerel component from signing in to an issuer (owner vault: `manul/goals/ccmanager-monthly-best-card-update/crons/monthly/ccmanager-monthly-update__monthly@1,20-08:41:00.md`, rules dated 2026-11-06 and 2026-12-01). Spec 117 §4.1 sets the states; this section sets the record fields, the action, its receipt, the migration mapping, the link rule and the deadline field.

### D-117-10 State machine, record fields, action and receipt

**States** (spec.md §4.1): `not_required`, `required_not_activated`, `activation_recorded`, `activation_confirmed` (reserved, no v1 path sets it, R-117-16).

```text
 not_required                      (terminal in v1)
 required_not_activated ──approved offer.record_activation──► activation_recorded ──(later spec: issuer evidence)──► activation_confirmed
                        └─denied / cancelled / expired: no change
```

**Record fields** (inside the `offers` record body, schema registered with spec 114):

```json
{
  "activation": {
    "state": "not_required | required_not_activated | activation_recorded | activation_confirmed",
    "provenance": "migrated | approved_proposal | null",
    "recorded_at": "RFC 3339 time or null",
    "proposal_id": "prop_... or null",
    "decision_id": "string or null",
    "receipt_id": "string or null",
    "evidence_ref": null
  },
  "activation_url": "https URL or null",
  "activation_url_ref": { "source_id": "string", "artifact_digest": "sha256:..." },
  "activation_deadline": "YYYY-MM-DD or null"
}
```

- `provenance: migrated` rows have null `proposal_id`, `decision_id` and `receipt_id` and `recorded_at` equal to the source row's `updated_at` (the only time the source holds; not invented).
- `evidence_ref` is reserved for the later evidence-confirmation spec; v1 never writes it.
- The schema enforces: `state = activation_recorded` and `provenance = approved_proposal` require non-null `proposal_id`, `decision_id`, `receipt_id`, `recorded_at`.

**Action `offer.record_activation`** (R-117-08, class `self`):

- Arguments `{offer_id: string, expected_version: integer}`: no float, so the canonical digest has no float formatting (spec 116 D-116-5).
- Prepared from the wallet row's "Record activation" control through `POST /shell/api/proposals`. The wallet shows "Open decision" instead when a `prepared` proposal for the same offer exists; the idempotency key (spec 116) already returns the existing proposal for an identical prepare.
- Never auto-approved, even though the class is `self`: there is no `approval_policies` row for it (OD-117-2 default), because the approval is the owner's attestation.
- The confirmation page shows the statement of R-117-17 verbatim: "This records that you activated the offer at <issuer>. Smackerel does not contact the issuer." The Approve button label is "Approve: I activated it" (spec.md wireframe).
- `apply_record_activation(args, snapshot, exec_context)` checks that the offer exists at `expected_version` and is in `required_not_activated`; otherwise it returns no writes and a refusal code (`stale_version`, `not_required`, `already_recorded`). On success it returns one write: `activation = {state: activation_recorded, provenance: approved_proposal, recorded_at: exec_context.decided_at, proposal_id, decision_id, receipt_id}` with writer class `approved_proposal`. The ids come from the execution context that spec 116's executor passes (spec 116 design, Decide step 6).
- **Receipt.** The spec 116 receipt (`approval_receipts`) has `outcome = executed` and `record_version_refs` naming the new `offers/<id>` version. A refusal code from the Function becomes `outcome = failed` with `detail_code` set to that code; nothing is written. The receipt page says "Nothing was sent to <issuer>" in every outcome.
- **No reverse transition in v1.** A mistaken attestation is corrected by a later person-authored edit through a separate first-party form (a normal `self` edit action), recorded as a new version; the receipt history keeps both.

**Migration mapping (R-117-16, SCN-117-018).**

| Source row | `activation.state` | `provenance` | Report |
|---|---|---|---|
| `activation_required = false`, `activated = false` | `not_required` | null | none |
| `activation_required = false`, `activated = true` | `not_required` | null | warning "activated flag on an offer that needs no activation; ignored" (row still migrates) |
| `activation_required = true`, `activated = false` | `required_not_activated` | null | none |
| `activation_required = true`, `activated = true` | `activation_recorded` | `migrated` | none |

No migrated row is `activation_confirmed`.

**Long-term path (summary; settled 2026-12-16, not v1, spec.md Non-Goals item 2).** (1) Evidence confirmation with no login: spec 118 sees issuer confirmation (an allowlisted confirmation email, or an owner-captured offer page showing the offer as added) and a deterministic parser moves `activation_recorded` to `activation_confirmed` and fills `evidence_ref`, or flags a mismatch. (2) Issuer-side activation as an `outbound` effect `issuer.activate`, never auto-approved, run by a deterministic effect adapter with declared egress, only for no-sign-in one-click paths the owner's standing rule already allows; it needs owner-held inputs whose storage conflicts with this packet's constraint (F-117-ACTIV-LT-01); whether issuer terms allow automated submission is UNVERIFIED. (3) Issuers that need sign-in are never automated: owner-present handoff only. `agent.wake` is never used for activation.

### D-117-11 Issuer link source rule (answers UX-117-R3)

The confirmation page and the wallet show `activation_url` as an `ExternalLink` only when all of these hold; otherwise they show "Smackerel has no link for this offer" (spec.md wireframe):

1. The URL is `https://` and has no user-info part.
2. Its registrable domain (public suffix list) is in the issuer's declared domain list in the app manifest (`issuers[].link_domains`, for example the issuer's main domain and, for Chase quarterly activation, its separate activation domain; owner-approved at promotion). A link to any other domain, including a mail tracking or redirect domain, is not shown.
3. It came from a schema-validated extractor value whose `activation_url_ref` names a declared spec 118 source and an observed artifact digest, or a person typed it in a first-party form (person-authored field).
4. Smackerel shows it exactly as stored. It adds no query, no fragment and no tracking. It never opens, follows or submits the link itself.

A link that fails a rule is kept in the record for audit and is counted (`cards_activation_link_hidden_total{reason}`), but is not shown.

### D-117-12 Activation deadline field (answers UX-117-R4)

`activation_deadline` is an optional business date (`YYYY-MM-DD`) on `offers`, distinct from `ends_on`. It comes from a schema-validated extractor value (for example the activation deadline the Chase activation page shows in plain text) or from a person. Migrated rows have `null`: the source table has no such column (`057_card_rewards.sql:73-91`) and nothing is inferred. The wallet shows "Activate by <date>" only when it is non-null. An activation start date (the Chase Freedom Flex page says "Activate starting <date>") is kept as `activation_opens_on` (optional, same rules) so a deadline is never confused with an opening date.

**OD-117-8 (new).** Today nothing records the owner's quarterly rotating-category activation per wallet card (`rotating_categories` is per catalog card, `057_card_rewards.sql:154-173`), yet that is the activation the owner actually does each quarter (owner vault run log, 2026-11-20). PROPOSED: after parity is accepted, the app creates one `offers` row per wallet card and quarter for a rotating card whose period has `activation_required = true`, so the same `offer.record_activation` flow covers it. This is app behaviour beyond parity, so it is the owner's call and is not part of the parity set.

## Triggers And Extraction

- **Triggers:** the old cron entries `card_rewards.scrape_cron` and `monthly_recommend_cron` (`config/smackerel.yaml:955-956`) become triggers in the app manifest: the monthly recommendation stays a cron trigger; the daily scrape is replaced by `observed.changed` triggers from spec 118 sources (spec 115 D-115-14). Cron expressions and source cadences are manifest data (the owner approves them at promotion).
- **Wording gap resolved (OD-117-5, 2026-12-16).** The 2026-12-15 pass found that R-117-10 and the Direction said "Gmail-promo" extraction while the code only scrapes issuer pages. Owner decision 2 resolved it: email promos come through spec 118 `mail` sources (a deterministic selector over mail the corpus email connector already ingests), and extraction uses the spec 115 ladder. R-117-10 now says so. No "Gmail-promo extractor" capability is claimed or built here.
- Observed text reaches code only through the schema (SCN-117-011); parity for extraction uses recorded outputs.

## Extraction Under The Ladder (D-117-13)

Every card-rewards input is a spec 118 source declared in the app manifest (R-117-18). Each source has a parser rung; a model rung exists only where a parser is likely to meet unfamiliar text. Expected steady state: no model call on a day when no source changed (today every source page goes to the model for every rotating card every day, `internal/cardrewards/pipeline.go:257-286`).

| Source | 118 kind | What it yields | Parser rung | Model rung | Sensitivity tier (spec 118 D-118-9) |
|---|---|---|---|---|---|
| Chase Freedom Flex page (https://creditcards.chase.com/cash-back-credit-cards/freedom/flex, checked 2026-12-16: the quarterly calendar is plain text) | `page` | `rotation_observations` for previous, current and next quarter; `activation_opens_on` | Yes: quarter headings, category lists, "Activate starting <date>" | Yes, the ported `rotating-categories` extractor with today's schema and echo check (`extract.go:54-74,190-197`), only on parser `no_match` | `high` (issuer content, R-118-15) |
| Old Chase Freedom URL (https://www.chase.com/personal/credit-cards/freedom/freedomfive returns 301 to the host above, checked 2026-12-16) | none | not declared | n/a | n/a | n/a. Both hosts share the registrable domain `chase.com`, so spec 118 would follow the redirect; the manifest declares the current URL anyway |
| Chase activation page (https://www.chasebonus.com/, checked 2026-12-16: public form with the activation quarter's categories and deadline in plain text) | `page`, GET only | `activation_deadline`, `activation_url` for the quarterly rotation; corroborates categories | Yes | No | `high` |
| Doctor of Credit credit-cards feed (https://www.doctorofcredit.com/category/credit-cards/feed/, RSS 2.0, checked 2026-12-16) | `feed` | `promo_leads` (app collection): issuer keyword match, title, link, published time. A lead is discovery, not issuer authority; it never becomes an offer without a person | Yes: deterministic keyword and issuer match on title and item text | No in v1 | `low` (public third-party blog) |
| Issuer promo and reminder mail | `mail` | `promo_leads` and offer fields: kind (`category_choice`, `activation_reminder`, `offer_teaser`), issuer, `activation_url` (subject to D-117-11), `activation_deadline` when stated | Yes: sender domain allowlist plus subject patterns, then date and link extraction | Yes, only for allowlisted mail the parser cannot classify; both failing gives the `classification` wake reason | `high` (floor for `mail`) |
| Discover cashback calendar | `owner_capture` (the plain-GET page has no calendar, checked 2026-12-16) | `rotation_observations` | Yes, on the captured rendered text | Yes, last rung | `high` (floor for `owner_capture`) |
| Amex Offers, Chase Offers, U.S. Bank Cash+ enrollment | `owner_capture` (F-118-OFFERS-01) | offers and selections the owner sees while signed in | Yes, per page format | Yes, last rung | `high` |

- The exact sender domains and subject patterns are chosen by the authoring agent from the owner's mail and shown at promotion. They are UNVERIFIED here and are not copied into this repository.
- The Discover `page` source the first deployment configures today fails every day (no calendar in the served HTML). It moves to `owner_capture`; dropping the old source from the deploy params is knb's (route in spec 118 design).
- Parity for extraction (SCN-117-011) uses recorded model outputs and recorded parser outputs. The parser rung is new behaviour: its goldens come from the observed artifacts the 118 page source stores during parallel running, not from the old code.
- Budgets: the manifest declares `budgets.model_calls_per_day` and `budgets.agent_wakes_per_day`; the values are set at promotion from the measured parallel-running counts.
- **Python endpoint (OD-117-7).** `ml/app/card_categories.py` stays while the model rung calls it. If the runtime's model gateway reaches a generic extraction route instead, the card endpoint goes with the deletion list.

## Calendar Delivery And The Missing Effect Layer (OD-117-1)

Today the Google Calendar write client is `internal/cardrewards/gcal_client.go` (343 lines), mounted through `CardCalendarBridge` (`calendar.go:107`) and a managed SST secret (`config/smackerel.yaml:959-960`, `secret_keys.go:42-43`). The spec says the calendar delivery becomes an "app effect" and adds no platform capability (R-117-09, Non-goal 1). Neither 114, 115 nor 116 designs effect execution:

- Spec 115 designs how an app **requests** an effect (`smk.effect`, recorded, never performed) and how an action Function returns `effects`.
- Spec 116 designs the queue that decides but executes only record writes in v1.
- Nothing designs the component that **performs** `calendar.write`, holds the Google credential, retries, and links a receipt.

Deleting `internal/cardrewards` would delete the only Google Calendar write client. This is a gap against the spec's own non-goal. Options for the owner and `bubbles.plan`: (1) a small platform effect executor in the core (new capability, new spec or a scope in 115); (2) keep `gcal_client.go` by moving it to a neutral package (`internal/effects/calendar`) before deletion and call it from the effect executor, still needs the executor; (3) ship v1 without calendar delivery and keep it on the old code until an effect layer exists, which keeps part of `internal/cardrewards` alive and weakens "bespoke code is deleted". This design recommends (2) plus a minimal executor scope, PROPOSED. (2026-12-16: `bubbles.plan` placed the executor and the calendar adapter in spec 116 SCOPE-04. The earlier words "or a new 118" are withdrawn: spec 118 is change-aware source acquisition.) The effect class (F-117-CAL-01) is the owner's: `self` (the owner's own calendar) with an auto-approve policy, or queued every month. Because interim promotion in spec 115 permits only apps with no `outbound` action, an `outbound` classification would also delay promotion until the queue exists.

## Parallel Running And Rollback (D-117-6)

- Old routes (`/cards/*`, `/api/cards*`) keep serving unchanged until deletion. Flag `card_rewards` keeps controlling them (`config/feature-flags.mvp.yaml:6`).
- The shell shows the new wallet at `/shell/apps/card-rewards`. A differences view lists record-versus-table differences per collection (derived from the migration report plus a live diff). It is read-only.
- Rollback (SCN-117-014): disable the app (spec 115 retires the live version), keep the old pages, discard or keep records. No code path writes the old tables from the app.

## Deletion (D-117-7, R-117-12)

Run as a separate command, refused without an acceptance record (SCN-117-012). One commit per group so a failure can be reverted.

### List confirmed by a reference search (2026-12-15, case-insensitive grep over `internal cmd scripts tests config docs ml web`)

| Group | Items |
|---|---|
| Domain | `internal/cardrewards/` (all files and `testdata/`) |
| API | `internal/api/cardrewards.go`; `CardRewardsHandler` and `CardRewardsWebHandler` fields in `internal/api/health.go:205-210,288-297`; mounts in `internal/api/router.go` (`:357-360` API, `:568-579` web) |
| Web | `internal/web/cardrewards.go`, `cardrewards_templates.go`, `cardrewards_dashboard_templates.go`, `cardrewards_render_test.go`; the "Cards" link in `internal/web/appshell.go:31` and its test |
| Scheduler and wiring | `internal/scheduler/cardrewards.go` and its test, references in `internal/scheduler/scheduler.go`, `cmd/core/wiring_cardrewards_scheduler.go`, and card references in `cmd/core/{connectors,services,wiring,main}.go` |
| Connector | `internal/connector/cardrewards/` and its registration and start in `cmd/core/connectors.go:64-77,438-458`. **Gated separately on spec 118 (D-117-14)** |
| Import tool | `cmd/cardrewards-import/` and `internal/cardrewards/import.go` (inside the domain package) |
| Config | `internal/config/cardrewards.go` and test; card references in `internal/config/config.go`, `internal/config/secret_keys.go:42-43`; the `card_rewards:` block `config/smackerel.yaml:953-970` and comment lines `:654-655,951,2381`; flag `card_rewards` in `config/feature-flags.mvp.yaml:6,16` and `config/feature-flags.next.yaml:6` (flag edits are `bubbles.train`'s, F-117-FLAG-01) |
| Experience inventory | `internal/experience/consumer_inventory.go:173` entry |
| Tables | One forward migration dropping the ten tables in dependency order (`card_recommendations`, `signup_bonuses`, `card_selections`, `card_offers`, `rotating_category_observations`, `rotating_categories`, `category_aliases`, `user_cards`, `card_runs`, `card_catalog`). `057_card_rewards.sql` stays in the tree; the runner applies by filename (`migrate.go:46-95`), so a fresh database creates then drops. The spec 111 manifest classification of the ten tables is removed in the same change |
| Python sidecar | `ml/app/card_categories.py`, the card endpoint in `ml/app/main.py`, card types in `ml/app/domain.py`, `ml/tests/test_card_categories.py`, card references in `ml/tests/conftest.py` and `test_ollama_*.py`; kept if the app extractor still calls that endpoint (decide at delivery) |
| Tests | `tests/integration/card_rewards_migration_test.go`, `tests/integration/cardrewards_extract_test.go`, `tests/e2e/cardrewards_api_test.go`; `web/pwa/tests/cardrewards_chrome.spec.ts`, `cardrewards_dashboard.spec.ts`, `cardrewards_admin.spec.ts`, `cardrewards_recommendations.spec.ts`, `cardrewards_offers_selections.spec.ts`; card cases inside `coherent_foundation_canary.spec.ts`, `coherent_appearance.spec.ts`, `unified_journey.spec.ts`, `synthesis_truth.spec.ts`, `qf_decisions_surface.spec.ts` |
| Docs and specs | card references in `docs/Development.md`; specs 083, 092, 097 move to `specs/_archive/` and `specs/_archive/README.md` is updated (R-117-13) |

### Items missing from `spec.md` R-117-12

1. `ml/` Python files and tests (above).
2. The tests above (R-117-12 lists none).
3. `docs/Development.md` references.
4. **Registration-invite admin (spec 093).** `/admin/invites` is registered by `CardRewardsWebHandler.RegisterRoutes` (`internal/web/cardrewards.go:210-218`) and its methods and templates hang off that type (`internal/web/invites.go:3-6,99`, `invites_templates.go`). The invite repo is wired through `CardRewardsWebHandler.SetInvites` (`internal/api/health.go:205-210`, `cmd/core/wiring.go`). Deleting `internal/web/cardrewards*.go` and the handler removes the invite admin and with it the way to mint registration invites. The invite admin is a product concern, not card rewards (the comment at `cardrewards.go:210-213` already says so). It must be re-homed to a first-party handler before deletion. This is a prerequisite scope in this packet, and spec 093's tests must pass unchanged afterward. F-117-INVENTORY-01 named `invites.go` and `health.go` but did not state the consequence.
5. `internal/cardrewards/gcal_client.go` is the only Google Calendar write client (see Calendar section).

A second reference search runs immediately before deletion; the build, unit tests and a route inventory then show no reference to removed code (SCN-117-013). The route inventory test already exists in some form in `internal/experience/consumer_inventory.go`; its card entry goes with the deletion. F-117-INVENTORY-01 stays open: that pre-deletion reference search is still required and has not run.

### D-117-14 Deleting the bespoke connector waits for spec 118 (R-117-12, SCN-117-019)

- **Until then.** `internal/connector/cardrewards` keeps feeding only the old pipeline during parallel running, exactly as today. The new app reads observed artifacts only from spec 118 sources. No adapter feeds the old connector's output into the observed store: it would duplicate spec 118's normalize, digest and ledger steps for a component that is about to be deleted. (This differs from the R-117-12 words "stays as an L1 source feeding the observed store"; routed to `bubbles.analyst` below.)
- **Replacement test, run by the deletion command.** For every entry the deployment's `card_rewards.sources` lists, either (a) a live spec 118 `page` source in the card-rewards manifest targets the same URL or its declared successor and its acquisition ledger shows at least one completed attempt (`not_modified`, `unchanged` or `changed`) within its cadence window, or (b) the entry is retired with a recorded reason (the Discover calendar moves to `owner_capture`, D-117-13). The command reads the spec 118 ledger, not code.
- **Refusal.** If any entry fails the test, the deletion step deletes everything else in its group order but leaves `internal/connector/cardrewards` and its `cmd/core/connectors.go` wiring, and the deletion report names spec 118 and each unreplaced source (SCN-117-019).
- **After it.** The connector's registration under the supervisor goes with it, which also ends the duplicate daily fetch and the corpus ingestion of card pages noted in Verified Starting Facts.

## Configuration (SST)

Keys for this packet only: `cards_cutover.backup_max_age_s`, and the shell, app and acquisition keys defined in 115, 116 and 118. Source targets, cadences, mail selectors and issuer link domains are app manifest data approved at promotion, not SST keys (spec 118 D-118-2 explains why the old `card_rewards.sources` list moves into the manifest). The `card_rewards:` section is removed at deletion. No hostnames. No default values chosen here.

## Observability

During cutover: counters `cards_migration_rows_total{table,outcome}` (`read|written|unchanged|skipped`), `cards_parity_cases_total{outcome}` (`equal|different|accepted`), `cards_migration_warnings_total{kind}` (for example `activated_without_requirement`), `cards_activation_recorded_total{provenance}` (`migrated|approved_proposal`), `cards_activation_link_hidden_total{reason}` (`scheme|domain|unsourced`). Model and parser counts come from spec 115's ladder metrics. Bounded labels only. The report and acceptance record are the evidence trail.

## Security

- No card number, credential or issuer login is stored or used. The migration copies only the columns listed in the map; none holds such data. Owner captures are redacted before storage by spec 118 (D-118-7).
- `offer.record_activation` contacts no issuer; the activation link is shown only under D-117-11 and never followed by Smackerel.
- The Google credential stays an SST secret in the core effect layer; it is never copied into records or the app bundle, and never logged (spec 097 FR-097-07).
- Activation approval is decided in the shell with session authentication and the mutation guard (spec 116 S4). Under the interim posture OD-116-1 the actor recorded is `owner` with `auth_source = shared_token`.
- Backups contain the card data and are handled by spec 048's existing rules.

## Failure Modes

| Failure | Behaviour |
|---|---|
| No fresh backup | Migration refuses |
| Row fails validation | Skipped with reason; counts still reconcile |
| Dangling reference | Skipped with reason; listed |
| Parity difference | Listed; owner accepts or the port is fixed; no deletion |
| Acceptance not recorded | Deletion refuses |
| Effect layer absent | Calendar journey stays on old code; deletion refuses until resolved (OD-117-1) |
| Release absent | Rendered wallet journey cannot be accepted; data migration and optimizer parity can still be done |
| Activation approved for an offer already recorded, or at a stale version | No write; receipt `failed` with `already_recorded` or `stale_version` |
| Old row with `activated = true` but no activation required | Migrates as `not_required`; warning in the report |
| Activation link outside the issuer's declared domains | Kept, not shown; counted |
| A 118 source not yet replacing an old connector source | Connector not deleted; report names spec 118 |
| Parser `no_match` on a changed issuer page | Model rung on a cache miss; then `needs_attention` (spec 115) |

## Testing And Validation Strategy

Test categories from `state.json`: unit, integration, e2e-api, e2e-ui, stress. Every row below is a plan; none has run.

| Scenario | Type | Location (proposed) | Assertion |
|---|---|---|---|
| SCN-117-001 | integration | `tests/integration/cards_migration_test.go` | Per-table counts reconcile; skipped rows have reasons |
| SCN-117-002 | integration | same | Second run: no new versions, identical digests |
| SCN-117-003 | integration | same | Every `*_cents` equals source; no float in any stored body |
| SCN-117-004 | integration | app tests under `apps/card-rewards/tests` run by `./smackerel.sh app test` | Optimizer output bytes equal the golden |
| SCN-117-005 | unit (app test) | same | Points not valued as cash without a declared rate |
| SCN-117-006 | integration | same | Recommendations and UIDs equal old output |
| SCN-117-007 | e2e-ui | `web/pwa/tests/shell_cards_wallet.spec.ts` (second machine over the first deployment's network) | Wallet shown from migrated records; **blocked on a release** |
| SCN-117-008 | e2e-ui | `shell_cards_activation.spec.ts` | Tap "Record activation", approve in host UI, state `activation_recorded` with proposal, decision and receipt ids, receipt shown; an egress-recording test proxy sees no request to any issuer host; first-party control variant runs before the release |
| SCN-117-017 | e2e-ui | `shell_cards_activation.spec.ts` | Confirmation shows the exact statement; the issuer link appears only for an offer whose `activation_url` passes D-117-11; an off-domain link is not shown |
| SCN-117-018 | integration | `tests/integration/cards_migration_test.go` | The four mapping rows of D-117-10; no `activation_confirmed`; the warning row counted |
| SCN-117-019 | integration | `cards_deletion_guard_test.go` | With acceptance recorded and one old source not replaced in the 118 ledger, the connector and its wiring remain and the report names spec 118 |
| Activation refusals | unit (app test) | `apps/card-rewards/tests` | Stale version, already recorded and not-required return no writes and the named code |
| SCN-117-009 | e2e-api | `tests/e2e/cards_activation_test.go` | Deny leaves the offer unchanged |
| SCN-117-010 | e2e-api | same | Gateway stopped: view and approve both work |
| SCN-117-011 | integration | `cards_extractor_test.go` | Schema failure writes no offer; ledger holds the failure |
| SCN-117-012 | integration | `cards_deletion_guard_test.go` | Deletion refuses without acceptance; old routes still serve |
| SCN-117-013 | unit + build | CI `./smackerel.sh check` and route inventory | No reference to removed code |
| SCN-117-014 | integration | `cards_rollback_test.go` | Old pages remain the system of record; no write reaches old tables from the app |
| Invite admin move | e2e-api | existing spec 093 tests | Pass unchanged after re-homing |

Adversarial cases: a migrated record altered by hand then re-migrated (must not overwrite a person-authored field); a duplicate `(card_catalog_id, nickname)`; a dangling `user_card_id`; an offer with `limit_cents` at the integer boundary; an erased snapshot used as parity input.

Evidence rule (R-117-15): parity claims in `report.md` cite executed output with the command and exit code, never inspection.

## Complexity Tracking

| Deviation | Simpler alternative | Why rejected |
|---|---|---|
| Parallel running plus an acceptance record | Big-bang cutover | No deletion before the owner accepts (Hard Constraint). |
| Goldens from the old code kept as app tests | Compare live old vs new at acceptance | Old code disappears at deletion; goldens keep the parity check reproducible afterward. |
| Migration as writer class `migration` | Treat as `person` | Provenance must say where the values came from (P-PROVENANCE). |
| Re-home invite admin before deletion | Delete with the card handler | Would remove the way to issue registration invites. |
| One `activation` object with provenance and ids | Keep the `activated` boolean | A boolean cannot say who recorded what, when, under which proposal, or tell an attestation from issuer evidence. |
| Separate gate for the connector deletion | Delete it with the rest | The new app would lose its page input until spec 118 ships (R-117-12). |

## Alternatives Considered

| Option | Rejected because |
|---|---|
| Keep card-rewards tables and add a thin app over them | Defeats the store; the app would own bespoke tables. |
| Migrate edit history by reconstructing from `updated_at` | The source holds no history; reconstruction would invent it. |
| Delete as soon as the data migrates | Violates P-ACCEPT and P-DELETE-LAST. |
| Gmail-promo extractor now | A new capability; this packet adds none. Superseded 2026-12-16: mail comes through spec 118 `mail` sources and the spec 115 ladder. |
| Approving an activation activates at the issuer | Owner standing rules forbid signing in; v1 records an attestation only (owner decision 3). |
| Show any link found in an email | Tracking and look-alike domains; D-117-11 shows only links on the issuer's declared domains. |
| Infer `activation_deadline` for migrated rows from `ends_on` | Invents data; a deadline is not an end date. |
| Feed the old connector into the observed store until spec 118 | Throwaway duplicate of 118's normalize and digest steps (D-117-14). |

## Open Decisions

| Id | Question | Default in this design | Who |
|---|---|---|---|
| OD-117-1 | Who builds effect execution (`calendar.write`) and what is its class | Minimal executor scope, neutral package for the Google client; class chosen by owner | Owner, `bubbles.plan` |
| OD-117-2 | Which card actions auto-approve by owner policy (everything except activation) or all queue | Activation queued; other `self` edits by policy | Owner |
| OD-117-3 | Freeze old writes at acceptance | Yes, recorded in the acceptance record | Owner |
| OD-117-4 | Can surfaces collect text input; if not, first-party forms for data entry | First-party forms if the release has no input operation; stands for v1. Ozhiva spec 032 (`specs/032-input-controls`) plans input controls: planning only, after v1, not part of v1 | Owner after reading the release inventory |
| OD-117-5 | "Gmail-promo" wording against scraping extraction | **Resolved 2026-12-16 (owner decision 2):** email promos come through spec 118 `mail` sources; extraction uses the spec 115 ladder; R-117-10 rewritten by the analyst; D-117-13 here | closed |
| OD-117-6 | Spec 114 design: exactness keyword for ratios and last-writer field protection | Raise against 114 | `bubbles.design` (114) |
| OD-117-7 | Keep the Python extraction endpoint after cutover | Decide at delivery from the extractor wiring | `bubbles.plan` |
| OD-117-8 | Track the owner's quarterly rotating activation per wallet card as an `offers` row so `offer.record_activation` covers it | PROPOSED after parity (D-117-12) | Owner |
| F-117-EXTRACT-01 | Model extractor under "no agent" | **Resolved 2026-12-16 (owner decision 2):** last rung of the spec 115 ladder only (D-117-13) | closed |
| F-117-CAL-01 | Calendar effect class | See OD-117-1 | Owner |
| F-117-ACTIV-01 | Activation records state only | **Resolved 2026-12-16 (owner decision 3):** `offer.record_activation` records an owner attestation (D-117-10) | closed |
| F-117-ACTIV-LT-01 | Owner-held inputs for a later `issuer.activate` effect | Later spec; owner decision on a secret-class record | Owner (later spec) |
| F-117-INVENTORY-01 | Reference search before deletion | **Remains open.** It runs immediately before the deletion step | `bubbles.design` at delivery, `bubbles.plan` |
| F-117-SPEC097-01 | Spec 097 banner reads `in_progress`, state says `done` | Reconcile at archive | `bubbles.plan` |
| F-117-FLAG-01 | Remove `card_rewards` flag | `bubbles.train` | `bubbles.train` |

## Conflicts Found In spec.md

1. R-117-12's deletion list omits the Python sidecar files, the tests, the docs, and the invite admin that depends on the card web handler. Reported above.
2. R-117-09 and Non-goal 1 say no new platform capability, yet the calendar effect needs an executor that no packet designs and the Google client sits in the package to be deleted.
3. R-117-10 and the Direction say "Gmail-promo extraction"; the code scrapes issuer pages and has no mail extraction. **Resolved 2026-12-16** by the analyst's R-117-10 rewrite (spec 118 `mail` sources).
4. R-117-07 says the app provides screens for every journey; whether Ozhiva surfaces can collect text is unknown, so data-entry journeys may be first-party forms rather than surfaces.
5. SCN-117-007 and the Success Signal need rendering, which is blocked on an Ozhiva release (X1, X2). The spec states this; the acceptance and deletion sequence therefore cannot complete before then.
6. Section 3 says specs 083/092/097 "retire at parity", and `specs/_archive/README.md:11` says the same, but spec 097's banner contradicts its state (F-117-SPEC097-01).

Added 2026-12-16 (routes to `bubbles.analyst`; spec.md is not edited here):

7. **UX-117-R1 (agreed).** The Success Signal says "sees the offer marked activated with a receipt"; under §4.1 it should be "Activation recorded".
8. **UX-117-R2 (agreed).** R-117-07 lists "offers (edit, activation toggle)"; the toggle is replaced by an `offer.record_activation` proposal, and a toggle would bypass the queue.
9. **R-117-12 last sentence.** "Until then it stays as an L1 source feeding the observed store." The design keeps the old connector feeding only the old pipeline and does not feed the observed store from it (D-117-14). Suggested wording: "until then it stays and keeps feeding the old pipeline".
10. **R-117-17** says the link is shown "when the offer's source carries one". D-117-11 adds the domain and provenance rule; the requirement should reference it.

UX-117-R3 and UX-117-R4 are answered in D-117-11 and D-117-12.

## Scope Order (input to `bubbles.plan`)

Unblocked by an Ozhiva release: (1) backup gate and migration with report; (2) golden capture from the old code; (3) app port of optimize, recommend, reconcile, calendar identity with parity runs; (4) re-home the invite admin; (5) activation as a queued action through a first-party control; (6) effect-layer decision and move of the calendar client; (7) parallel-running diff view. Blocked on a release: (8) rendered wallet in a browser from a second machine and the owner's acceptance; (9) acceptance record; (10) deletion. Scopes 1 to 7 need no Ozhiva release; they do need specs 114, 115 and the unblocked part of 116.

Added 2026-12-16: scope (3) of the migration now writes the `activation` object, `activation_url` and `activation_deadline` (null) per D-117-10 to D-117-12, and scope (5) is `offer.record_activation` with the execution context from spec 116. Plan SCOPE-08 ("Port the extractor and the cron triggers") loses its `[OWNER:F-117-EXTRACT-01]` blocker and becomes "card-rewards sources and ladders over spec 118" with a dependency on spec 118's page, feed, mail and capture scopes and spec 115's ladder scopes; it is on the app-1 path, not the v1 demo path. The deletion scope (10) gains the D-117-14 connector gate and SCN-117-019.
