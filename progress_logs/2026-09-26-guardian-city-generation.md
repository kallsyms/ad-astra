# Guardian and City structured generation — September 26, 2026

Guardian R9 and both families' R1 registrations now serve generated state. No
Guardian/City handler opens captures, loads a burst fixture, selects responses
by historical frame/context/request count, or searches serialized identity bits.
This is a code/RE milestone; remote gameplay acceptance remains outstanding.
No emulator, installed game package, deployment, or Docker changes were made.

## Removed serving paths

- Guardian's `loadGuardianRows`, `guardianRow`, `guardianEffects` and appended
  combat effect-row initialization; all `guardian.go` fixture registrations and
  legacy phase/burst selectors.
- Guardian bubble and final ship capture snapshots, broad goal/identity/clock
  rewrites, `guardian_admission_defaults.go`, and `guardian_goal.go`.
- City's 24 fixture registrations, stage loader/dispatcher,
  `projectCitySensors`, and `rebaseCityCinematicClock`.
- Unused shared `replaceCharacterKeyBits`; generated mission selection and
  character refresh now use the session's account projection.

The old Guardian snapshot filtering helper moved to
`private_scene_projection.go:stripPrivateSceneSnapshot`, exclusively for the
unconverted Lair callers. This is not a new generated API or a completed Lair
conversion. R10–R13 and their remaining R1 registrations remain separate work.

## Mission state and ownership

`selectedAccountCore.MissionAuthority` overlays named typed mission state on
the authored scene's constructors. It only publishes keys declared by that
scene. First visits initialize missing mission state; refresh and reentry retain
activation clocks, actor/squad generations, cleared member demand, objectives,
NUX authority and live combat counters. NUX's independent sensed vector is
initialized only on reset. The same NUX correction affects Tower/destinations.

Guardian's named `guardianEffectCommands` and `guardianSceneEntryCommands`
encode mission policy rather than packet boundaries. Repeated family layouts
share codecs; they do not contain historical response bodies or generic schema
field dumps. Trigger cues, Ghost/light/object acknowledgement sequencing,
dropship path/passenger milestones, encounter policy and grants still belong
to the existing mission controller. Authored transforms, graph names/hashes and
unknown command arguments are content/policy; clocks, identities, generations,
PRNG seeds, statistics and rewards come from the current instance.

The first weapon continues to use the durable `GrantMissionWeaponOnce`
transaction and current inventory projection. Guardian completion still uses
`completeMission` and its immutable ship/XP/history40 receipt. Its final movie
requires the current load goal plus independent C11 content ordinal and
matching ready/started player sensing; no ordinal value is hardcoded. Results
follow the owned final cinematic retirement. City keeps history41 separate,
committing at second-scene load ready, starting its fly-in only after C24, then
requesting unloading so the client's ordinary Tower selection can proceed.
Repeated persistence cannot duplicate items/XP/history.

`attachGeneratedMission` binds only the admitted primary service lease.
`resumeGeneratedMission`, invoked before the replacement's first membership,
transfers an existing in-memory mission from its closed primary after checking
account/character/catalog/selection generation. It retains authority, phase,
effect deduplication, clocks, seed and counters; revokes the previous lease;
and resets connection-owned sensed state and cinematic incident serial windows.
A repeat join on the same connection retains its state. A genuinely new
selection/mission has fresh authority. This implements in-memory ownership
continuity, not reconstruction of a mission checkpoint after process restart.

Cinematic events require both subject and nested player to match the admitted
64-bit character, the currently commanded sensor, and a preceding start.
Serial windows are per cinematic sensor and admitted connection, independent
of authority clock fields. New/retired service generations cannot mutate the
replacement. Clock state is retained during refresh and same-mission reconnect;
the server's monotonic100ms clock policy remains provisional native timing,
not proof that every family has an intrinsically10Hz clock.

Family15 now serializes through shared `ActivityScoreboard`, including the
existing typed reward-item vector writer. Current counters and committed rewards
are retained in the core overlay, so scene refresh/replacement cannot replace
them with constructor zeros. Story/Lair use the same statistics/reward writer;
their remaining replay policy is not converted by this change.

## RE and shared codecs

Read-only Ghidra headless used `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
patch provenance: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No client patch was made. The command shape was:

```
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny -readOnly -noanalysis -process EBOOT.1.24.elf -scriptPath .d1/resource-re-scripts -postScript GhidraDecompileFunction.java 0xADDRESS -log /dev/null -scriptlog /dev/null
```

| Family | Shared structure and native evidence |
| --- | --- |
|5|`SequenceSensorState`,808029a1/root011ed98c. Start tick, changed-byte marker, up to3 arguments and reference. Concrete00c8e164/00c8d988 consumer and variable activity tick interval are established in the September17 sequence-clock log. Same-marker argument changes retain start time; stop marker255 preserves tick−1.|
|40|`PerformanceSensorState`,80800556/root011e46bc. Optional task/state/generation80800538 at+00; optional up-to4 argument pairs at+0c. Pair808003a1/root011772ec has stride4/capacity2, therefore8 bytes, not4. Unknown pair semantics remain unnamed.|
|2|`ActorSensorState`,80800868/root011ac38c, with typed route, sparse commands and passengers. Type38 decoder00e45744→00289f30/00289ec4 selects10 key schemas and3 value schemas. Selector5/80800335 is **two5-bit values**, not one. Shared Lair decoder corrected without migrating Lair policy.|
|1|`SquadSensorState`,8080071e/root011d5b1c. AI-objective reference, native+2c desired counts, generation+44, spawn seed+48.Candidate scoring0020e684/0020e710→00246540→002489e8: LCG seed*1664525+1013904223, high16 converted to real. Constructor seed0 is valid. Generated seed is owned by mission/sensor/generation and retained on reconnect.|
|24|`HolderSensorState`,8080065c/root011c8984: bool+00,int32+04,filter ref+08, empty dynamic argument+10. Shared Lair wrapper delegates this codec.|
|30|`TriggerGroupState`,8080040e/root011e254c: reference+00 and biased2-bit native+08.|
|33|`ObjectFilterState`,80800750/root011752b4→808042e0→808043f9, up-to8 tagged predicates. Actor8080091d/root011af5bc and hash80800952 variants; predicate enum retained as Unknown00. Shared Lair filter wrapper delegates.|
|34|`HardWipeState`,808004a4/root011aabc8: bool+00/+01, biased enum+02, embedded timer80800ab3 at+04. Shared Lair countdown wrapper delegates.|
|32|`PlayerObjectiveState`,80802a1b/root011b88bc: phase+00, optional reference+04, fixed10 waypoints at+40. Omitted authority fields retain current state.|
|16/39|Lifetime typed Boolean parameters80800004/root0112c48c; full typed NUX authority with independent sensed reset. Remaining names follow native offsets.|

Actor route+00 is **Unknown00**, not the sensed path-progress count; captured
route updates retain0. Passenger native+40 identifies the owned attached cohort;
clearing it retains that generation. The six-bit command native+04 is unknown:
it was not renamed as removal/offset without proof. Descriptor-reference and
address-load scans for80800512/80800836/controller roots found no conclusive
consumer. Unknown actor/filter/performance arguments retain schema/native names.
Cinematic+00 and incident+48 are still not proven operation IDs.

Source-mask release now uses `EntityAuthorityMask`, `EntityAuthorityClaim` and
`EntityAuthorityPurge`. Three4096-bit masks merge within a source group;
independent groups receive separate S17 claims with a shared live epoch. C19's
optional enum and S17's final three-bit enum are typed, replacing raw0xa0 tails.
Ghidra00e2eb90 resolves the message descriptor through018dedf8 and dispatches
0012f2a8→activity interface+19c; this does not establish additional enum intent.
Unknown kind names remain explicit. The100ms batching window is server policy.

## Authored content and auxiliary catalogs

Extraction used the manifest-registered view from
`tools/prepare_manifest_package_view.py`, never highest-installed package union.
Source workspace: a3950x `/home/nickgregory/d1-destination-core-20260926`.
Guardian80cb800d selects24 authored states; City80c3e00a selects6; new ambient
City80c4e003 selects4. Independent block SHA1 validation passed876 source tags
(including all3 root scenarios),32 blocks, no issues. Normalized catalogs retain
source hashes; compact evidence is in
`progress_logs/2026-09-26-guardian-city-content.json`.

Guardian's authored scene lists explicitly include ambient objects80cd0385 /
80cd0ce0 and local world objects80ccbb48 /80ccbb4d. Their corresponding ambient
scene entries are in the existing80cca6a0 (`patrol_world`) catalog; its shared
world checksum e354f1ea is corroborating evidence, not the sole relation.

City primary scene lists include the same ambient object80c4e00a as every
80c4e003 state, independent of primary movie state. Primary capture conn2 S12
(frame order3533) carries14cda256. **There is no City auxiliary capture evidence**
for the former duplicated14cda256 WorldChecksum default. Both registered scenario
headers independently give world checksum **d56dca6e**; auxiliary generation
now uses that checksum and the actual four-state ambient catalog. Primary
continues using14cda256. Remote auxiliary acceptance remains to be checked.

## Validation and outstanding acceptance

Temporary independent complete-record parity checks reproduced237 effect
records across families1,2,4,5,6,16,24,29,30,32,33,34,39,40 at their proper captured
reference state. Earlier187-record codec subset is included in that count.
Two source-group S17 bodies and the complete Divide mask union also matched
hardware. The temporary full parity/corpus assertions and policy audit were
removed. The Python nested fixed-array diagnostic decoder regression remains.

Behavior regressions cover nondefault64-bit identity, foreign/wrong-sensor and
out-of-order cinematic events, independent ship content/load gates, duplicate
start suppression, all six playable/cinematic scene snapshot paths and refresh
retention, NUX sensed-buffer preservation, source-group batching, stale/overlap
leases, replacement-primary continuity, and idempotent City receipt/Tower handoff.
Existing durable mission completion tests cover Guardian ship/XP/history40 and
repeat completion; the first-weapon transaction's idempotence tests remain.

Full BAP, pinned staticcheck v0.8.1 and focused race results are recorded at stage
completion. No unit test establishes gameplay equivalence. Remaining remote
risks include shared optional common admission fields, actor/filter command
arguments, exact native clock-domain interpretation and City auxiliary role
acceptance. Root schedules full Guardian/City playthroughs after the other
capture-serving families are converted, then removes captures from Docker.

Final stage checks: `go test ./v2/internal/bap` passed (18.645s),
`go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...` passed,
focused Guardian/City/ownership/source-mask tests under `-race` passed (4.989s),
Python nested-array regression passed, all Go files in internal/v2 are gofmt-clean,
and `git diff --check` passed. Checks were rerun after final ownership guards.

The last focused race rebuild initially failed at link time because the local
volume was full. `go clean -cache` recovered approximately9 GB of disposable
build cache, leaving one root-owned historical cache entry untouched. Rebuilding
and rerunning the exact final focused race command then passed. No repository,
package, capture or run evidence was removed for that cleanup.
