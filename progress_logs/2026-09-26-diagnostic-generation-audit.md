# Diagnostic generation and final serving audit — September 26

This stage follows the generated Lair handoff and preserves the pending remote
acceptance and deployment ordering in the orchestration log.

Tasks:

- [ ] Replace active Rahool, item-received and quest-update historical snapshots
  with the shared current investment resource generator.
- [ ] Remove unused Xander and container-claim trial constructors and Tower raw
  file injection; correct the diagnostic API's descriptions and inputs.
- [ ] Remove dead capture rewriting and audit all remaining serving inputs.
- [ ] Run focused behavior, repository and static checks; record RE and handoff.

Initial call-graph classification: `BuildXanderPreSelectorState`,
`BuildXanderOfferMaterializer`, `BuildXanderQuestAcceptBundle`,
`BuildContainerClaimBundle`, and `IsCapturedContainerClaim0195` had only test
callers. They are unused trial constructors, not live vendor handlers. The
Rahool, Sterling item-received and special 98B9 → 98BA recipes were actively
called by debug API planning and Session event dispatch. All five generic
investment recipes therefore require removal, but only three need serving
replacements. The Xander sensor recipe contains Eris/Eververse sensed records
and a historical Tower clock; its temporal proximity to opening Xander does
not establish an offer operation. No replacement sensing is fabricated.

## September 26 completion and ownership review

- [x] Replaced all three live diagnostic snapshot recipes using shared current
  investment generation; removed all five generic historical recipes.
- [x] Retired unused Xander/container trial constructors and Tower raw body-file
  injection, including config/CLI/state wiring and implementation-only tests.
- [x] Removed outbound alias/projection and dead capture rewriting; audited all
  surviving serving inputs and E5 peer integration.
- [x] Ran independent item parity, behavioral tests, full Go, staticcheck and
  focused race checks. Final exact-tree results are recorded below.

The important distinction from the provisional orchestration inventory is that
Xander pre-selector, "offer materializer", quest-accept and Sterling container
claim had only test callers. They did not need invented gameplay replacements.
Rahool, item-received and quest-update had real Session/debug API callers and
now use `BuildInventoryMutationResources`. The old Venus application challenge
recipe also had only a test caller; its wrapper and implementation-only test
were retired while shared challenge/crypto codecs remain.

`InventoryMutation` identifies the target character and optional created/removed
items. Current DB account and character resources supply ownership, references,
rolls, equipment, currencies, progression, history, preferences and account
state. The created item must exist for that character; the tombstoned item must
be absent from the account. The supplied parent, if any, must match the actual
owner. Stale/reordered creation notifications fail instead of restoring an item.
The full parent-key correction therefore remains and also covers sibling
character identities. Selected-character preparation/participation fields 6/7
are absent in gameplay mutations so publication does not reset mission state.

`ReplaceDebugItem` validates ownership and fresh output identity in one DB
transaction, inserts the output, removes the old item and rebuilds references.
A failed insert or ownership check leaves the old item intact; repeating a
consumed-item operation cannot mint another output. Rahool and diagnostic quest
replacement/deletion share it. Rahool's diagnostic progression annotation is
recorded afterward; it is not part of the inventory pair transaction.

Enqueue no longer searches or aliases captured account, character or item keys.
Mission rewards/history/results, XP, quest objectives, equipment/API world
updates and sparrow publication construct actual keys before serialization.
The resource sequence allocator resolves the selected owner before allocation;
per-parent allocation no longer aliases a historical parent key. Tests cover a
nondefault selected character and legitimate sibling/item whose full keys equal
old captured aliases. Explicit developer transport remains byte-preserving.

Removed infrastructure includes setup bit-pattern/token substitutions, obsolete
selected-account/transition rewriters, sequence-clock rebasing, selected-account
captured setup fallback, whole-snapshot appearance/inventory/progression/equipment
projectors, old Xander membership/sensing recipes, the diagnostic 98BA recipe,
and obsolete trial tests. Shared typed world/membership codecs, current sparse
builders and independent fixture decoders remain. The obsolete roster level
projection is retired; nonzero `roster-level-override` is rejected rather than
silently ignored.

## RE and independent serialization evidence

Reused the resource generation stage's selected 80801714 and account 808018c7
field research rather than introducing a second schema dump. Selected identity,
references, equipment (+0x2900), preparation (+0x29a0), participation (+0x29c0),
progression (+0x33a0), history (+0x5000) and native values (+0x5800) retain the
shared named codecs and recorded native evidence. No new unknown field meaning
was invented in this stage.

Read-only Ghidra decompiled `00271618` and `001df644` in `EBOOT.1.24.elf`.
The former is the selected-account replicated-membership wrapper; it calls
`DecodeAndApplyReplicatedMembership`. This confirms the Xander frame's wire
family, not the old "offer materializer" interpretation. The latter reads the
first sensor-stream bit: false while manager +0x614 is inactive returns before
records; true activates it. Tower full admission/new-scene snapshots open the
stream and player-only deltas retain it without resetting senses, matching the
shared destination lifecycle correction. Existing snapshot state controls
refresh. No new client patch or Ghidra project write was used.

Command shape:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath .d1/resource-re-scripts \
  -postScript GhidraDecompileFunction.java 0x00271618 0x001df644 \
  -log /dev/null -scriptlog /dev/null
```

ELF SHA-256:
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

One-off independent decode/serialize checks matched the complete 155-byte
runtime item in June 16 capture `20260616-161919` frames 78639 (Rahool), 83595
(Xander acceptance), 85773 (Sterling) and 85521 (98BA). The temporary golden test
was removed. Captured full selected-character/account snapshots deliberately do
not match: current identities, possessions and retained progression replace
historical state. Permanent tests check mutation behavior and edges.

## Final serving-input classification

A fresh scan of `internal/`, `v2/internal/`, app and the server entry point traced
file opens, embeds, hex decoders, fixture names, registrations and legacy
experimental branches. No active traffic/JSONL/response-file loader, default
capture discovery, captured request-ordinal/silence burst or generic frozen
historical recipe remains. Tests/offline commands can still read durable
captures independently.

Remaining inputs are authored package catalogs and encounters, schema metadata,
content/investment tables, mission scripts, current owned DB records, explicit
account bindings/RPCN public key configuration, and parsed/validated manifest
files. Default manifest data is embedded normalized signed typed metadata.
Explicit demo seeds materialize history/offers/inventory/native values once in
DB; these are selected seed data, not serving fallbacks. Tracer file opens are
output. The activity prep `.setup` sidecar is live typed, parsed and generation
checked. Tower and Patrol `body_hex` file probes are gone.

`raw_bap`, `selected_account_response`, `app_wrapper` and `set_activity_state`
remain explicit caller-supplied developer transport events. They perform no
capture discovery/template selection, and enqueue applies no hidden historical
alias replacement. No checked-in automatic capture producer was found. These
operations are useful general RE transport, not server-owned payload recipes.

E5 static conversion is complete after the earlier transport, destination,
public-world and Lair stages: current advertisement capacity/activity, random
owned host credentials/configured endpoint, per-world directory and cancellable
BAP admission publication now reach STUN without a frozen retail peer fallback.
Remote peer/gameplay acceptance is still pending. Compatibility build constants
and unresolved named static fields retain their earlier RE ledger.

Docker/compose capture mounts and bundling were deliberately left for the
user-requested post-gameplay cleanup. There is no newly discovered serving
capture dependency to preserve in those images.

## API contracts and remote smoke examples

These examples target the configured debug API base URL. Use the selected live
character's actual ID and runtime keys from inventory; no credentials are shown.
Preview first and then repeat a valid mutation with `dry_run:false`.

- `GET /debug/quests?character_id=<character>` lists current owned quest rows.
- `POST /debug/item_received` with
  `{"character_id":"<character>","raw_bap_kind":"0x954b","bucket":"materials","stack_count":3,"selected_reference_mode":"current","dispatch_constructed_inventory":true,"dry_run":true}`
  previews a grant. Omit a key for DB allocation. The selected slot is normally
  allocated by DB; explicit slots must be 0–319, and explicit reference count
  must be 320. `embedded`, `captured` and `typed_sparse` modes are rejected.
- `POST /debug/rahool_decrypt` with
  `{"character_id":"<character>","engram_runtime_key_hex":"<owned item key>","raw_bap_kind":"0x8149","dry_run":true}`
  previews consuming that explicit item. An omitted output key is allocated;
  an explicit `decrypted_runtime_key_hex` must be unused. Missing/foreign
  engrams and occupied output identities fail. Dry-run preserves the item and
  allocator result. The default output kind is only a diagnostic preset, not
  reconstructed retail reward policy.
- `POST /debug/quests` with
  `{"character_id":"<character>","action":"add","public_hash":"0x311c2f0e","dry_run":true}`
  previews an owned Last Array quest item. Exercise `next_step` on a known
  declared predecessor and `delete` on the resulting item, preserving other
  quests. Successors follow content definitions, not raw kind arithmetic.
  Explicit `tail_selector` overrides are retired with an explanatory error.
- `POST /debug/quest_progression` publishes current persisted state under its
  compatibility marker; it does not recreate a historical turn-in or rewards.

Mutation packet plans now describe DB state loaded at dispatch, carry
`embedded_fixture:false`, and omit invented precommit payload length/hash.
Unspecified live sequences allocate from the current session. Optional
out-of-band generated completion remains a diagnostic needing a corresponding
live request; do not infer a vendor/toast pass from inventory admission. Normal
0x0192/0x0385 vendor policy remains explicitly unsupported, as before this stage.

Remote acceptance should verify bootstrap/creation/nondefault selection and
current inventory in orbit and Tower first, then dispatch current-state grants,
Rahool replacement and quest updates while observing client connection, UI and
persisted rows. Repeat during an active mission to prove participation is not
reset and rewards/history survive. Test reconnect, solo/shared Tower, admitted
peers and the destination/mission/public/Lair matrix in the coordinator's plan.
An API response alone is not evidence of visible gameplay acceptance.

## Final local checks

After the final API validation, trace cleanup and parent sequence changes:

- `go test ./...`: passed across the exact implementation tree. Final focused
  BAP/debug API run was 11.530 s / 1.899 s; full rerun used those valid caches
  and rechecked dependents (app 0.846 s, account service 2.719 s, Destiny API
  1.720 s). The preceding uncached full run also passed (BAP 12.286 s,
  DB 4.073 s, debug API 2.417 s, game 7.706 s).
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...`: passed.
- `go test -race ./v2/internal/bap ./v2/internal/debugapi ./v2/internal/db
  -run 'Test(CommittedInventoryMutation|EnqueuePreservesExplicitSibling|DebugItemReplacement|DebugAPIRahool|DebugAPIQuests|DebugAPIItemReceived|Mission|Equipment|ResourceSequence)'`:
  passed, 21.364 s / 7.345 s / 6.958 s.
- Gofmt check of all existing tracked and new Go files: clean. Deleted files
  were excluded rather than passed as nonexistent arguments.
- `git diff --check`: clean.
- Independent four-frame item parity: passed once; temporary test removed.

Permanent regression coverage includes nondefault parent/character identities,
post-enqueue retention of legitimate old-alias siblings/items, actual current
inventory plus tombstone, stale/reordered events, no gameplay participation
reset, current history presence, dry-run no writes/no ID consumption, foreign
ownership, occupied output rollback and duplicate consumed-item rejection.
Removed tests asserted deleted capture adapters or trial recipe construction;
remaining independent fixture evidence and behavior tests are retained.

No PostgreSQL, browser/UI, Docker image or RPCS3 trial was run in this stage.
The coordinator owns exact-tree PostgreSQL/UI/image checks, remote gameplay
acceptance and subsequent deployment cleanup. No commit, push, Docker change,
remote process change, package dump or new client patch was performed here.
