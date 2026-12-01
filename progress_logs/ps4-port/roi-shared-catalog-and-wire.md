# Shared Orbis catalog and investment wire, 2026-12-01

Scope: build `56578.17.04.12.1251.evil`, private local branch. This work used
offline package/executable records and focused tests. It performed no emulator
control and granted no platform offers. Gameplay and licensed activity acceptance
remain separate from the source contracts below.

## Native placed-sensor closure

`tools/ps4/scene_catalog.py` reads the native 64-bit structures and reuses the
existing normalized roster join. Object `8080076e` has its registry at `+0x0c`,
16-byte slot rows at `+0x18`, and 40-byte placement rows at `+0x30`. Placement
rows have map/phase at `+0/+4`, entity-placement tag at `+16`, and the placed
resource tag vector at `+24`. An indirect `808003f6` root is 88 bytes and names
its configuration at `+0x0c`.

The qualified configuration descriptor forms have a self tag, a zero word and
64-bit size 104 or 112, then component class at `+16`. Registry/packed sensor
identity are `+64/+68`; family occupies bits 0–7 and index bits 16–31. Map,
family-4 token, sense schema and authority schema are `+72/+80/+84/+88`. A
combatant's authored squad reference at `+104` is admitted only if the F1 key
is independently declared. `817a4e88` binds `f5babc9e:F2:11` to F1 slot 10.

Wretched Eye scenario `8179e026` exported 53 tables, 5,013 declarations and
2,479 source-qualified descriptors across 26 states with no missing or
unsupported placements. Wrath's worker independently exported 50 tables,
6,145 declarations and 2,334 descriptors across 25 states. These counts are
inventories, not proof of activation, damage, completion or licensing.

The exporter rejects conflicting extracted revisions, reports missing closure
tags and refuses runtime output when a placed dependency is unresolved. The
canonical entry point is `scene_catalog.py`; its distinct basename also allows
`from ps4 import scene_catalog` without shadowing the shared PS3 helper.

## Build and activity identity

`activityDefinition.Build` constrains new native activities to Orbis. Existing
empty-build policies retain their prior identities. Build checks run before
selection, runtime creation, native index resolution and selected-account
admission. New registration rejects duplicate public identities, incorrect native
Director index/checksums/count, extraction-only catalogs and missing gameplay
adapters. Catalog names must remain under `orbis56578_`.

The optional `Scenario` field names an installed scenario symbol. The resource's
destination label is different: installed `8108e004` is symbol `moon_raid_1` in
`ps4_moon_hive_raid1_activitie_0447_4.pkg`, and its raw label is
`moon_hive_raid1`. Existing Crota, Guardian and Devils' Lair symbols already
match their serving definitions and required no identity change. The ordinary
Wretched Eye registration is native node 426/public `3101766066`; unsupported
variants and Wrath's incomplete native bridge remain unregistered.

## Investment mutation publication

Executable descriptors establish native `80801732` with eight fields. New field
4 is an unqualified eight-short object. Talent state is field 5; source-qualified
quest selectors and positional counters are fields 6 and 7. The latter arrays
have eight signed shorts/words, respectively. Native item definitions and
selected references resolve public hashes through the 56578 item order.

Native `80801714` field 12 remains a fixed 1,024-word scalar vector. It uses
only separately qualified `orbis_native_values`; the PS3 `native_values` vector
is never substituted. A shared legacy scalar-change receipt without an Orbis
baseline still delivers committed retirement and new inventory rows; native
field 12 remains absent. The quest policy owner updates native source slot 159
atomically only when such a baseline exists.

Normal quest, reward, vendor, dismantle, bounty, persisted fact and XP callers
now choose the negotiated build. Native retirement uses the native item token.
Quest loot allocation kinds translate by public hash; its profile token and
mission XP's world token/baseline observer also use the negotiated build. Native
API inventory refresh uses the existing native world serializer. PS3 character
and account investment serialization reject unknown or Orbis-only definitions.

## Verified base-game offer mapping

Public `0x276016ec` (`660608748`, Full Purchase) is legacy `account_offer`
slot 16/runtime 838. Installed `80a5ffcc` has the same public hash in its second
array at `+0x18`, row 13, byte offset 25016, runtime 835. Its SHA-256 is
`5e7ce8d69cf984c8a5a7e3db6ae158b2a88ffa7ac33c0f915cdec120e147956e`.
The legacy source SHA-256 is
`c94b217f8b694a821863a0bfb18df2889437d2621bc225627d92c6470eb32a95`.

Native account field 14 is `80801807`, whose `80800302` cache has 512 slots.
Publication preserves only an existing trusted legacy slot-16 raw two-bit value
at native slot 13, with every other entry absent. There is no fabricated cache
timestamp, no seeded baseline and no paid-expansion projection. A new account
without a trusted offer vector still supplies no value. A cached value does not
itself establish a platform license or explain the trial-cap symptom.

## Validation and remaining boundaries

Six Python tests cover canonical/imported use, native placement/schema bounds,
foreign identity rejection and missing/unsupported closure. Focused Go tests
cover native objective fields, native scalar isolation, successful delivery of a
legacy scalar receipt, owned retirement guards, native world receipts, sparse
base-offer mapping with paid-offer negative controls, PS3 exclusion and actual
registered runtime creation. Existing quest-retirement and sparse mission-world
regressions pass. Bulk extraction/build output remains in the owned ignored lab
workspace; the coordinator runs final coherent-tree checks.

Unqualified native talent/grid definitions, missing gameplay component consumers
and source-only mechanic reducers are not native gameplay acceptance. No Results,
reward, licensed launch or full campaign completion was claimed by these checks.

## 2026-12-01 completion and continuation addendum

Later work added the five chapter serving definitions supplied by the campaign
worker, normal Wretched Eye, normal Iron Temple node 398, and the separate
cinematic Fall node 384 and Peace node 382. The shared registry still excludes
Wrath, source-only variants and unimplemented playlists. Iron Temple's source
torch bridge uses the ordinary social adapter hooks; NPC display/physical
interaction acceptance remains separate from offline registration.

Native completion no longer depends on a PS3 history flag. It validates the
installed native activity index and stores the ordinary activity award receipt,
then projects owned native quest/inventory/world state and native Results item
rows. The final completion refresh and equipped subclass XP update select the
native projector. Deferred reward transfer on return uses current native
membership. A committed transfer whose transport write fails stays dirty on
that session until a successful current-inventory publication; retries do not
rerun the database reference transfer. Reconnect uses ordinary owned login state.

The strike worker's production terminal test covers current-life allocation,
actual ordinary C12 terminal, completion receipt, native Results, return item
transfer, duplicate reports and its source-qualified Hoard transaction. The
campaign worker's Walls terminal test covers actual F1 input through the serving
adapter to the owned Walls quest claim and Saladin successor. Earlier activity
objectives in those tests are explicit reducer fixtures; these are offline
serving checks, not controller gameplay demonstrations.

Fall scenario `8180a016` uses sole F6 registry `da1dd0e8`, phase `6376edf9`,
map 0/state 1. Peace scenario `8180a01a` uses sole F6 `badb6047`, phase
`57f87be7`, in the same authored map/state. Both source closures have checksums
`62e70883/f656dbb7` and two bubbles. Initial slice 1/default spawn is a source
reconstruction. Outer native selected-account tests exercise normal selected
activity/C03, separate Ready/Started, Current, source movie authority, foreign
owner/stale retirement rejection and duplicate retirement. Direct film launches
produce no gameplay completion. Fall leaves the Plaguelands mission as the
quest fact producer. Peace uses the existing after-retirement result bridge and
the DB owner's frozen prior-Tomb-claim eligibility for the sword.

Tomb's map 17/slice 136 registry `5ea85051` declares two independent cells:
F4 slots 5/9, holder filters F33 slots 44/45 and interactions F4 slots 7/11.
The reactor producer requests bound entity reports and starts both interactions
closed. The common carry bridge authorizes only the exact current requested
pickup generation's admitted player parent. An earned deposit restarts only its
enabled pickup lifetime once, withdraws its filter/interaction and preserves the
other cell. Current-stage checkpoint retry clears deposit proofs and makes the
two source pickups available again. Source command, independent-cell authority,
consumption idempotence and retry tests pass; physical carry/deposit behavior
still requires a native client trial.

## 2026-12-01 native gameplay ability addendum

The assists worker found that native item talent UI publication alone left
world build field 4 absent. The native executable independently describes the
same `80801855.4 -> 80805513[5] -> 8080196c -> 80805ba4[16]` closure as the
legacy schema. The compact equality record is
`progress_logs/ps4-port/orbis-ability-schema.json`; the six subclass content
bindings remain qualified by `roi-assists-talents.json`.

Native full world projection now loads persisted talent state and resolves
ability bytes only from the class-matched, equipped subclass owned by the
selected character. It uses the original active-node resolver after the native
grid/progression qualification check. Empty slots explicitly clear; alternate
subclass cache buckets, inactive nodes and unqualified/mismatched grids do not
publish abilities. The serializer for this shared five-slot field was factored
out of the existing legacy metadata projector, retaining legacy bytes. No gear
perk, weapon stat, art arrangement or sandbox pattern index was copied.

Focused native schema/owned-ability, actual film entry writer and earned Peace
whole-result-write/retry tests passed. A dated server with the corrected
scenario-symbol activity events and native gameplay ability publication was
handed to the assists worker for one controlled changed-build comparison:
`/home/nickgregory/d1-ps4-lab/roi-catalog/bin/d1-v2-server-20261201-native-abilities`,
SHA256 `9b94b1484ca62002b2ce09ff7944581c919436f5cb813d6c9f1b409fc555eb7b`.
This build handoff is not a claimed native ability activation or successor-film
playback pass. The mission completion's receipt-bound Activated edge is tested;
the client's exact automatic successor choice remains a separate observation.
