# September 26: owned resource snapshots and lifecycle handoff

This is **R6 stage (a)**, not completion of R6/R7. It replaces owned account,
character, inventory and world-character snapshots. Activity/session resource
phases remain capture-backed pending a separate bounded implementation. No
commit, push, emulator run or remote gameplay validation was performed here.
Prior agents' bootstrap, Director and immediate bug fixes were preserved.

## Implemented state ownership

`v2/internal/bap/resource_state.go` supplies `CharacterInvestmentState`,
`AccountInvestmentState`, `WorldCharacterState` and their serializers. Public
entry points are:

- `BuildAccountInvestmentResources(ctx, store, account, selectedKey, sequence)`:
  scoped roster, current preferences/history/offers/currency/vault, p4 parent.
  Bootstrap passes selected key zero; an empty account remains empty.
- `BuildCharacterInvestmentResources(ctx, store, characterID, sequence,
  initializeParticipation)`: account selection, full current selected state,
  references/equipment and every owned runtime instance. The p4 parent does
  not reset account/vault state. Inventory callers may request initial
  participation; updates during play omit it through the existing API delta.
- `BuildWorldCharacterResource(ctx, store, characterID)`: world identity,
  appearance, gameplay equipment/build, level/light and current talent state.

`ProjectCharacterInventory`, `ProjectCreatedCharacterInitialResources`, the
bootstrap resource gate and Sandbox inventory projection now use these
constructors without reading capture files. `loadRuntimeItemStates` and
`storedReferenceEntries` are shared with the existing delta projectors so
objective selectors/counts, talent state, locks and inventory ordering agree.

Created-loadout projection no longer scans bits for matching captured keys or
loads a starter fixture. It replaces owned schema fields with generated state,
preserving launch-owned participation/preparation fields in remaining legacy
phase adapters. API inventory deltas now use the actual account and character
keys; the previous default-key filter would discard a nondefault character.
Existing reward/grant persistence and deduplication remain unchanged.

Full history is derived from native history, persisted unlock overrides and
bounty claims. Progression tuples come from initial persisted state and current
reward counters, paired with content definition indices. Runtime quest
objectives come from persisted counters, including fresh or deleted inventory.
No destination choice injects historical inventory or grants unlock state.

## Retired diagnostics and API contract

Removed `-character-inventory-fixture`, its app/server options, `ProjectionOptions`
and `ProjectCharacterInventoryWithOptions`. Removed the
`D1_DEBUG_MOON_WORLDS_GRAVE_ITEM_PATCHES` raw hex overlay and mixed Reef/Tower/
World's Grave selected-byte/bit/field bisection implementations. These switches
only selected or overlaid historical snapshots; they were not destination
implementations. Earth/Moon/Mars/Venus/Reef inventory remains generated from DB.
Existing Tower, Moon, Reef, Venus and Mars launch adapters remain available
until stage (b), including Moon p0/p2/p4/pre2a/full-companion modes.

Sandbox last-destination metadata now describes current DB state and reports
live verification pending, rather than advertising historical byte lengths
and old experimental trial claims. Destination persistence and dry-run
semantics remain tested. Retired bisection requests return bad request without
mutating progression. No JavaScript/TypeScript UI consumes the removed
projection details (repository search); corresponding Go API tests were
updated. Current notes and `tools/README.md` describe the retired controls.

## RE performed

Read the current packet/schema, state audit, character roster, global activity
and client world architecture notes before chronological evidence. The native
program was the existing root `destiny` project, `EBOOT.1.24.elf`, CA-only 1.24,
SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Provenance: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No patched binary or Ghidra database was modified.

An initial tools-directory OSGi helper-load failure did not count as RE.
Copying the existing helper scripts into an isolated ignored script directory
allowed successful read-only queries:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath .d1/resource-re-scripts \
  -postScript GhidraDumpDataWords.java 0x011d7d7c 0x300 0x011e3bd8 0x450 \
  -postScript GhidraFindRefs.java 0x011d7d7c 0x011e3bd8 0x01161f3c \
  -log /dev/null -scriptlog /dev/null
```

This confirmed selected schema `80801714` has 18 fields and account schema
`808018c7` has 26. The native offset is in the control entry preceding each
inline field descriptor, at descriptor minus 0xc, not the next descriptor.
Selected equipment is at +0x2900, activity tuple +0x29a0, participation +0x29c0,
progressions +0x33a0, timers +0x3b98, history +0x5000, native values +0x5800,
display +0x6da4. Account service bindings are +0x6d48, following fixed 32-key
array +0x6f48, and last scalar +0x7048. Root descriptor reference search
reported no direct references. A second successful
`GhidraFindOffsetClusters.java 2 0x29a0 0x29c0 0x6d48 0x6f48 0x7048` query
reported zero clusters; this does not establish the unknown launch semantics.
Stage (a) adds no speculative unknown-field meanings: it generates understood
owned state and leaves session fields to their owner.

## One-off parity and retained behavior tests

A temporary test compared exact field bit lengths and serialized bytes against
independent captured bodies after the old authoritative DB projection:
selected fields 0/1/2/3/5/7/8/11/12/17 and account fields 0/2/3/5/6/10/14 all
passed. Account roster intentionally differs by listing only current owned
characters. Historical activity/timer/notification data is intentionally not
inherited. This was field-level parity for replaced known state, not a claim
that an entire old historical snapshot remains byte-identical. Both temporary
parity and broad capture-audit tests were removed after running.

The retained capture-free test changes cwd outside the repository, creates a
fresh nondefault RPCN account, verifies an empty roster and settings, creates
an Awoken Hunter, deletes all initial possessions, changes each destination,
and checks that deleted items stay absent. It then grants a nondefault runtime
key and checks actual account/character namespace, current item inclusion,
no activity reset in the API delta, and structurally valid world state.
Existing progression, quest restart, equipment and persistence tests remain.

Two former test assumptions were representation details, not behavior:

- Quest tests required a sparse objective delta even when the complete runtime
  row already contained the persisted counters. They now accept either native
  representation and still assert actual expected counter values, persistence
  after restart and event idempotence. No extra duplicate delta is generated
  merely to satisfy an old test.
- The bootstrap integration test required the captured application context 1.
  Generated resources use the live session sequence. The test now requires the
  correct resource message and context advancing after gate status, while
  retaining account roster/identity assertions.

Removed tests were exclusively retired capture overlays/bisection variants or
superseded snapshot-shape assumptions. Destination persistence/dry-run and
actual item/progression behavior remain covered.

Validation: `gofmt`; `go test ./v2/internal/bap ./v2/internal/debugapi
./v2/internal/app ./v2/cmd/d1-v2-server`; targeted new capture-free/API rejection
checks; `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1` for those four
packages; `git diff --check`. All passed. Global/PostgreSQL/browser/container
checks and a3950x/a7950x gameplay belong to the final integrated validation.

## Exact stage (b) / R7 handoff

An offline audit of registered resources found seven child families, shared
across fixture names: account `b5df2907`/808018c7, selected
`eb4b8439`/80801714, runtime `0eb6ac38`/80801732, world character
`30d274d2`/808017fd, compact activity `e274e8af`/80801810, world-account link
`1d7bb8f6`, and compact-account link `3e3ace74`. The last two are 81-byte
bodies needing complete typed decoding. Do not create one generator per
historical fixture name.

| Remaining phase | Required current state / evidence |
| --- | --- |
| Ack p2 | Account compact link and compact character/activity state (full compact body commonly 39 bytes). |
| Ack p0 | Account world link and `BuildWorldCharacterResource` output. |
| Participation sync | Selected field 7 and compact field 4 mirror the same live participation; share one model. |
| Director/preparation | Compact activity node; selected field 6 activity tuple, field 9 clocks and field 14 wall time. History/progression/display must come from DB. |
| Service preparation | Account field 23 fixed 32 bindings, commonly two present entries: selector 0 plus live connection identity, selector 1 plus live service token. Field 24 fixed 32 uint64s and field 25 changing uint32 remain unresolved. |
| Mission inventory/grants | Keep persisted mutation/dedupe semantics and serialize current state; do not reproduce captured grants as a schedule. |
| Mars activation | Replace 526-row catch-up with current activity activation/history lifecycle, including intermediate identity changes where native semantics require them. |

Useful existing RE: `0047f8b8` consumes selected +0x29a0/+0x29b8 into the
52-byte activity descriptor, manager `004801c0`, world consumers
`0037062c`/`003706c0` (`notes/global-activity-state.md`). Mars's captured
activation went 190/12 to 192/13 before 193/15; establish lifecycle semantics,
not those historical ordinals. C02be builder `00472924`, caller `002aac98`,
uses participation +0x29c0 (`2026-09-15-server-state-audit.md`).
`80801810.field4 -> 808018db.field0 -> 808018e5` is the same leaf as broad
selected participation; leaf is four native bytes (two biased byte selectors,
3-bit state, 5-bit reference), parent 12 bytes. `808017b9.root3` is authored
mission level, not completion status (mission-completion evidence README).

Remaining live dependencies are explicit:

- `projector.go`: `ProjectCharacterResourceFixture`,
  `loadResourceFixtureFromCapture`/`LoadNamedResourceFixture`, fixture maps,
  destination phase lists, and `LoadMarsExclusionProgressionResourceFixtures`.
- `server.go`: create acknowledgement gates, named resource pushes,
  `resourceFixtureMessages`, `capturedResourceFixtureMessages`,
  `liveSequenceResourceFixtureMessages`, Venus preparation/prelude variants,
  `preloadResourceFixtures`, profile/ordinal phase selection, and Mars catch-up.
- `fixtures.go`: Venus/external-Patrol preparation bit substitutions for live
  service token, C03 connection identity and clocks. Replace with typed fields.
- `quest_progression.go`: historical Zavala/Restoration p0/p4 resource path.
- Guardian, City Arrival, Restoration, Dark Within, Warmind, Strike and Patrol
  registration/caller families still refer to the resource phase names.
- `demo_inventory_export.go` is offline, but currently shares the serving
  loader. Move capture parsing behind offline-only support once the above
  serving dependencies are eliminated.

R1 should consume a current activity/session resource API from stage (b).
Stage (a)'s three constructors are available now for owned portions; they do
not manufacture session credentials, timers or authoritative activity state.
R6/R7 remain unchecked in the shared plan.
