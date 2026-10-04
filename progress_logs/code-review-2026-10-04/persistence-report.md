# Persistence and investment review — 2026-10-04

Reviewed all 142 manifest files (53,818 lines as recorded in the supplied manifest): 123 handwritten Go implementation/test files read completely, excluding only blank lines in line-numbered review chunks; 17 JSON artifacts parsed in full with duplicate-key detection and recursive traversal; two generated Go catalogs inspected through complete entry parsing and Go AST traversal. Per-file methods, hashes, and limitations are in `persistence-coverage.json`. This is a read-only review: no application changes remain. Prior unrelated dirty files were preserved.

## New actionable findings

### PERSIST-01 — P2 — An accepted incomplete character import loses earned levels on its first XP award

**Locations:** `v2/internal/db/import_progressions.go:17`, `v2/internal/db/import.go:112`, `v2/internal/db/progression_baseline.go:31`, `v2/internal/db/progression_baseline.go:57`.

Import accepts a character with level 40 and a valid empty progression object (`{}`). It stores level 40 but neither requires a character-level progression baseline nor preserves an explicit distinction between “missing upstream counter” and “known zero.” On the first character-level XP award, `initializeMissingRewardProgressionTx` creates slot 5 from zero; `syncCharacterLevelTx` unconditionally replaces the imported level with the resulting rank. The preserved probe imports `accountImportSnapshot` with `Progression = json.RawMessage("{}")`, applies 1,000 slot-5 XP through `ApplyActivityAward`, and observes **level 40 → 2**.

This is reachable through the supported import chain if the provider returns a successful but incomplete progression response. `v2/internal/accountservice/bungie.go:227-236` requires the HTTP call to succeed, but forwards its `data` without validating `levelProgression`. `v2/internal/destinyapi/server.go:430-449` validates snapshot identity and calls this importer, without a completeness check. An actual failed progression HTTP request does reject import; that is not the trigger. There is no evidence here that the current Bungie service routinely emits this incomplete response.

**Correction direction:** Require and validate the baseline needed to preserve the exported character level, or represent missing baseline explicitly and defer level-counter rewards/reconciliation until authoritative data is available. Do not silently manufacture zero for a non-new character. Add a regression using an accepted partial snapshot and the subsequent normal XP-award path.

**Confidence/status:** High, newly reproduced; externally reachable conditional on an incomplete successful provider response, not a browser-supplied snapshot.

### PERSIST-02 — P2 — Existing-key grants leave the previous character's equipment and selected references behind

**Locations:** `v2/internal/db/store.go:1013`, `v2/internal/db/store.go:1044`, `v2/internal/db/store.go:1119`.

`GrantItem` intentionally supports absolute-state upserts for an existing runtime key. The upsert permits changing character/container within the same account, but only rebuilds the destination character's references and never clears the old `character_equipment` row. The existing-item query retains owner/kind/count, not the old character/container needed for cleanup.

The preserved probe equips primary item `60000019d4484597` on `titan-light8`, then successfully grants that same key into a second same-account character's backpack. The old character still has **one equipment row and one selected-item-reference row** for the relocated item. Its stored inventory publication now disagrees with the item owner/character state. This is distinct from the already corrected `EquipItem` relocation path, which does remove stale equipment and rebuild both characters.

Sandbox grant operations reach this method: `v2/internal/debugapi/server.go:2535-2556` accepts the supplied grant fields, including an existing key and destination, and forwards them; the item-received handler also calls `GrantItem` at line 960. This is an operator/research mutation correctness bug, not a demonstrated unauthorized player transfer.

**Correction direction:** Reject relocation through an absolute-state grant and require a dedicated move, or read the prior character/container and transactionally reconcile both characters and equipment whenever replacing an existing item. Preserve legitimate idempotent same-state regrants.

**Confidence/status:** High, newly reproduced.

### PERSIST-03 — P3 — Updating one profile property silently rounds unrelated integer metadata

**Location:** `v2/internal/db/store.go:658-674`.

`UpdateCharacterProgression` decodes the complete persisted document into `map[string]any`, which turns JSON integers into `float64`, then rewrites every field even when only one top-level property changed. The probe starts with `{"metadata":{"instanceId":18446744073709551615}}` and sets `guardian_intro=false`; the unrelated ID becomes **18446744073709552000**. The profile is used to retain raw upstream provenance as well as local state, so generic profile edits must preserve unknown fields exactly. Ordinary small native progression counters are unaffected; this finding does not claim that a specific current provider response contains such an unquoted large ID.

**Correction direction:** Preserve untouched values as `json.RawMessage` (as several other profile mutators already do), or use a number-preserving decoder and validated typed owned fields. This is separate from API-05's nested-unlock lost-update race: moving this read inside a transaction already prevents ordinary concurrent whole-document overwrites but does not preserve integer precision.

**Confidence/status:** High for the demonstrated integrity defect; production incidence depends on stored metadata. New.

## Scoped-store contract inconsistency, without an established serving exploit

**PERSIST-04 — P3 boundary hardening:** `v2/internal/db/activity_awards.go:64-86` validates the award's supplied account against the character and game instance but never compares it to `s.accountID`. The probe invokes `ApplyActivityAward` through a Store scoped to another account and successfully modifies the original account's character. `ClaimBounty` (`bounties.go:115-125`), `InitializeRewardProgression` (`bounties.go:69`), reward receipt/list/delivery helpers (`activity_awards.go:39`, `:239`, `:269`), and `ListQuestRewardClaims` (`quest_rewards.go:258`) similarly omit the scoped-view restriction.

Current BAP award/redemption callers derive the account/character from server-owned instance/session state (`bap/mission_completion.go:75`, `:133`; `bap/mission_xp.go:50`; `bap/bounties.go:87`), and some calls deliberately use the root Store. No reachable foreign-owner player request was established. Do not promote this to a confirmed cross-account exploit. Nevertheless, other public Store mutation helpers enforce a bound account, so the interface has inconsistent semantics. Either enforce the scoped restriction uniformly while allowing explicit root calls, or separate trusted root-only reward operations into an unmistakable internal interface. Confidence high for the contract mismatch, unproven for remote exploitability.

## Catalog, seed, migration, and structural conclusions

- The full catalog audit checked 6,489 API items, 744 quest-objective sets, 261 bounty definitions, 1,117 talent grids, 1,012 weapon-stat entries, 37 progression definitions, 36 bucket layouts, 293 activity-completion mappings, seven inventory gates, 1,628 unlock-registry entries, and 339 generated usage entries containing 655 provenance usages. It checked uniqueness, 1,765 kind/hash pairs, all item-to-talent-grid references, all quest objective hash sets, all completion/gate-to-registry references, seed encodings/ranges, and talent native array/index bounds. No duplicate JSON object keys or keyed catalog entries were found. All current progression slots are 0–36; the sparse-catalog warning in `notes/investment-policy.md:9` is not evidence of a current out-of-bounds progression defect.
- Three API item definitions reference absent talent grids not named in the catalog's `unmapped` list: Momentum Gloves (kind 38074, grid 1297429066), Momentum Defense (38079, 2814633138), Momentum Boots (38099, 208713380). Import safely skips them with an explicit warning (`db/import.go:217-223`, `import_talents.go:25-27`); `InitialTalentState` instead returns an absent grid for direct grants (`investment/talents.go:75-77`). Treat this as an explicit compatibility coverage gap and make the unsupported catalog accounting accurate, not as proof of a malformed wire payload or silent successful import. Seven API bucket definitions also lack PS3 inventory layouts; their existence alone is not a bug because catalog items include non-inventory/reward definitions. No manual reverse engineering of every generated value was claimed.
- The existing **Guardian legacy runtime-key/Fatebringer collision remains known**; this review does not relabel it new. The tower showcase item at `60000019d4579372` is Fatebringer while the legacy Guardian adapter's existence/ownership check can treat it as the old Khvostov grant. Parent's BAP review owns the serving-side finding.
- Explicit demo seeds and capture-derived demo baseline/history/offer/native-value catalogs remain, but normal newly resolved accounts use materialized starter state, and reward persistence does not read a live transport capture to invent missing counters. One-time repair migrations and deterministic explicit demo fixtures are justified compatibility/provenance mechanisms, not dead code solely because normal fresh-account creation avoids them. Existing tests cover restart/repair, ownership, receipt replay, independent-account concurrency, key allocation, and monotonic quest state.
- Raw `source_json`/receipt/progression JSON is often purposeful provenance or durable structured state; imports already normalize inventory/talents/quests/counters into server-owned tables. Blanket replacement of every raw blob would lose useful provenance. A typed owned-profile layer plus unknown-field preservation would reduce duplicated ad hoc profile merges and address PERSIST-03. No additional independent live read-before-transaction nested-map loss was established beyond API-05.
- The handwritten reward policies remain deliberately partial and provenance-labeled: unsupported bounty mappings reject whole claims; unresolved story declarations are not fabricated grants. Imported unsupported items are reported/skipped. These limits should remain visible when claiming standalone production completeness.
- `notes/server-auth-and-storage.md` retains an outdated coarse advisory-write-lock description: current `db/dialect.go:45-52` uses serializable PostgreSQL transactions with retry rather than the former database-wide application lock. This is a documentation discrepancy, not a live locking regression.

## Evidence and limits

`persistence-probe-source.go.txt` contains the four temporary regression probes; `persistence-probes.txt` records all four reproducing successfully. The temporary package test was removed. `persistence-catalog-audit.py` and its JSON output preserve full JSON/catalog validation; `persistence-generated-audit.go.txt` and its JSON output preserve generated-source AST traversal. Bulk read transcripts remain ignored local working material; per-file coverage and hashes are the durable record.

Parent reports `go test ./...`, `go test -race ./v2/internal/...`, and staticcheck v0.8.1 already passing for the reviewed tree; these were not redundantly rerun here. The four targeted probes ran on local SQLite. No independent PostgreSQL probe, emulator gameplay run, live Bungie call, or claim of decoding every generated constant was made. None was necessary to reproduce the listed local persistence invariants, but PostgreSQL/backend-specific behavior and in-game visual impact remain beyond these probes.
