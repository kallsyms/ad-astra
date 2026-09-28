# September 26: destination core generation

This task follows the selected-account and peer-transport checkpoints. Work is
in progress; it does not yet retire the remaining destination replay readers.

## Peer publication integration checkpoint

The serving app shares a `worldhost.Directory` between BAP and world UDP.
Independent account/character/selection owners receive distinct fresh host
credentials at the same listener endpoint. QoS prefix lookup rejects ambiguity;
DTLS resolves the full security ID. Retirement removes the host from lookup,
cancels transports and withdraws its advertised capacity.

`peerPublicationScope` binds authenticated account, selected DB character,
investment connection, selection generation, and primary admission identity.
The world lifetime excludes primary service/connection binding: Director may
reserve before C03. The first C03 binding preserves credentials already given
to the client, refreshes capacity, and replaces the finer dial claim. A genuine
reconnect cancels the old client claim and requires a fresh peer publication.
Changed endpoint/security ID/key cancels an outstanding claim even when the
activity selection is unchanged. Character/selection departure retires only the
corresponding owner. Queue rejection leaves publication retryable.

`worldhost.PeerAdmission` carries a cancellation context, exact client
`PeerRecord`, current host, and name through BAP, the app queue and STUN. STUN
revalidates at dequeue/dial, during traversal waits, and synchronously under
its session mutex before handshake/application replies or paced queued sends.
Retirement callbacks clear queued application data and mark old transports
retired; a same-key new admission cannot revive that old session/tag.

The headless host's local player list remains empty. Current server policy
allows three players/three parties per destination world; an admitted primary
party consumes one slot. This is explicit server capacity policy, not a retail
population constant or evidence of peer gameplay acceptance. Full controller
replication remains outside this transport integration.

Verification at this checkpoint: BAP/STUN/app/worldhost package tests passed;
focused BAP/STUN/worldhost race tests passed; staticcheck v0.8.1 passed for those
four packages. Tests cover separate account worlds, varied credentials, queued
obsolete claims, retry after queue saturation, reservation-before-C03 ordering,
reconnect, character reselection, DTLS credential separation and retirement.
No remote emulator run or gameplay acceptance is claimed here.

Remaining destination work includes typed C25 telemetry, Moon world checksum,
Patrol variables/scenes, and normal/auxiliary Moon/Mars/Venus selected-account
state generators. Mission-family replay remains assigned to later tasks.

## September 26 addendum: core/catalog stage and explicit remaining work

This stage removes the Moon/Mars/Venus generic runtime replay path, but **does
not complete R1 or claim gameplay equivalence**. A mandatory next task owns
coherent admission → loading → cinematic completion → first objective for these
three destinations. Patrol still requires coherent Cosmodrome content and its
mission handler conversion. No emulator trial, commit, push, or Docker removal
was performed in this stage.

### Recovered native telemetry and authored metadata

C25 now uses `ParseClientHeartbeat`: native envelope80800d06 contains one optional
dynamic report. Only actual telemetry80802f50 is accepted; every field is scanned
against the recovered native descriptor with native array/type bounds and strict
padding. Unsupported dynamic types and truncated/padded bodies fail. The handler
publishes the admitted world idempotently. The old 16-byte prefix/opaque-body
parser, dynamic byte-span clearing, and captured body equality were removed.
The three remaining mission callers validate C25 structurally too.

Native evidence:00274a70/body00274a78 sends25 at00274bf0; provider018dee30 →
01aabf50; registration012ef650 token e2c69531; descriptor01188008 gives80800d06.
Actual report descriptor0117de08 gives80802f50, native size b1b8, 33 fields,
44360-bit static span. Constructor00e2f76c zeroes the containing b1d0 telemetry.
A bounded scalar reference scan found no additional trustworthy field semantics.
Report values are consumed for validation, never stored as a replay blob.
One-off corpus validation parsed286 reports: June8=5, June16=5, July28=60,
July30=216. The corpus assertion was removed; malformed-type/bounds tests remain.

Ghidra used the existing CA-only1.24 image, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Headless command shape (native entry+8 avoids save thunks when appropriate):

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny -readOnly -noanalysis -process EBOOT.1.24.elf -scriptPath .d1/resource-re-scripts -postScript GhidraDecompileFunction.java 0xADDR -log /dev/null -scriptlog /dev/null
```

Six compact named sensor catalogs now cover primary and ambient Moon/Mars/Venus.
They contain authored names, registry/family/index, schema bindings, map bubble,
and original state-array index; no serialized captured sensor states. Scenario
header+08 is primary checksum and+0c world checksum. Moon auxiliary checksum is
**4776b394**, not zero. The catalog's `provenance.source_hashes` and the adjacent
`2026-09-26-destination-content-integrity.json` preserve source hashes.

| Catalog | Scenario tag | Latest package | Primary/world checksums |
| --- | --- | --- | --- |
| moon |80d4c00b|ps3_moon_activities_activityo_02a6_5.pkg|de8eb9b4 /4776b394|
| mars |80d0000b|ps3_mars_activities_activityo_0280_5.pkg|faed265c /325c4bed|
| venus |80fe0032|ps3_venus_activities_activity_03f0_5.pkg|31a42294 /e24950ec|
| moon_world |80d5e13d|ps3_moon_ambient_activityonly_02af_5.pkg|f0f02e75 /4776b394|
| mars_world |80d12225|ps3_mars_ambient_activityonly_0289_5.pkg|6a6b0192 /325c4bed|
| venus_world |80ff42f4|ps3_venus_ambient_activityonl_03fa_5.pkg|cf426998 /e24950ec|

Offline extraction used existing tiger-pkg `tag_meta` with `-v d1_ttk -p ps3`,
resolving scenario → state entries → resource lists → object placements → config
indirections. Workspace was a3950x `/home/nickgregory/d1-destination-core-20260926`.
Packages were readonly symlinks to the existing NPUB31202 base/update union;
existing Tower/Ghidra containers and installed files were untouched. The native
package loader's state table is reached through0014d300 →0014b9a4;000dfa38
returns the wrapped index. Catalog selection retains map index plus the low
three authored state-array bits. Initial Moon9 and Mars145 distinguish their
cinematic state from playable8/144; do not confuse general insertion ordinals
with arbitrary current-world indices without additional evidence.

Reproduction after extracting the needed tags to a flat ignored directory:

```sh
python3 tools/verify_package_tag_blocks.py --packages <package-union> --tags <source-tag-ids.json>
python3 tools/package_sensor_catalog.py --tags <tag-extracts> --scenario 80d4c00b --output <audit.json> --runtime-output v2/internal/bap/content/moon_sensor_catalog.json
```

Repeat the second command with the six table entries. The verification tool
independently reads entry/block tables, follows each referenced patch revision,
and validates compressed-block SHA1 before decompression. All10,269 tags across
152 distinct blocks for these catalogs passed. Corruption/truncated-source tests
ensure it fails instead of accepting a zero-filled extraction.

### Ownership, serving changes, and initial load policy

`activityServiceLease` binds a server-issued service token to authenticated
investment session, selection generation, activity socket, and primary/world
role before C03. A primary lease already live in that generation makes a new
lease auxiliary, regardless of zero or nonzero join connection identity.
This is admission ownership, not request-count or quiet-time classification.
Retries keep credentials. A retired generation cannot claim a new world;
validation is repeated under `resourcePublishMu` when binding and when installing
core admission, closing the selection-between-validation-and-use race.
Target versus current auxiliary role is not independently recovered yet: their
identical ambient publication is an explicit provisional policy, not a claim of
native equivalence. Old streams retain only their own core catalog/state.

`publishSelectedAccountCore` now derives globals, world variables, membership,
entity grants, sensor ownership and scene initialization from the admitted state.
Destination common player/scoreboard/timer/lifetime/NUX implementations share
`ActivityAdmissionLayout` with Tower; Tower-only registries/defaults are not sent
to destinations. Primary players use4786c0e0, auxiliary public-area players use
its authored eaaf16e2 registry. Constructor reset records initialize unannotated
local sensors; `SensorAuthority` is available for typed mission-controlled values.
Refreshes/revisits preserve observed owned players and omit reset writes.
C15 peer publication reads decoded references, rejects obsolete generations,
and defers ambiguous two-world records rather than searching for NAT byte masks.

`ActivityGlobalDefinition.InitialLoad` explicitly distinguishes idle admissions
(Tower, Venus) from cinematic load admissions (Moon, Mars). The latter begin with
membership GoalPhase2, reference Unknown00=1 plus their authored insertion/hash.
Only a matching C15 phase3 advances host goal2→3; matching phase0 then advances
3→0. Repeated, reordered, or unrelated goals do not restart loading. C15's live
counter is echoed in authority; it is not copied from a historical run.
Native membership80800bf9 root.3.2 (+5010 decoded,53bits) produces the load event:
00271494 →00271598 →002765d4 →0012f474; world controller00338f80 consumes it.

Independent load evidence:

- June16 Moon conn1: S0b276 goal2 insertion9/hash87875158; C15 phase1 at342,
  phase2/3 at364; S0b385 phase3; C15 phase0 at389; S0b412 phase0.
- July30 Mars conn20: S0b37942 goal2 insertion145/hash811c9dc5; C1537998 phase1,
  C1538028 phase3; S0b38036 phase3; C1538042 phase0; S0b38058 phase0.
- June8 Tower S0b272/340/345/415/448 and July28 Venus primary S0b13815/13870/
  13902/14006 remain idle phase0/index-1. Forcing goal2 on these was an incorrect
  intermediate assumption, corrected before handoff. Shared Tower host continues
  to observe the core idle snapshot; shared guests use their existing membership.

Fresh-load behavior tests cover the real admission output and C15 handshake,
with no manually forced loaded state. Capture-free tests cover all three primary
catalogs, ambient players, both auxiliary identity forms, reconnect/reselection,
no primary binding overwrite, and idempotent publication/nonreset refresh.

### Mandatory destination startup follow-up: precise boundary

**Historical correction:** at HEAD `69fe05b`, `server.go:handleSelectedAccount`
first selected `selectedAccountFixtureNamesForRequest` (Tower), then selected a
Venus override only when `worldMissionSelectionActive()` was true. `fixtures.go`
contained no Moon/Mars selected-account bootstrap family. Thus Moon/Mars below
are independently recovered *retail requirements*, not proof those exact actions
were formerly served. Venus below was supplied by the now-removed generic Venus
replay branch and is a definite behavior to recover before validation. Earlier
checkpoint wording conflating those baselines was wrong.

Bound the next task to admission/loading/cinematic/first objective, not entire
previously unsupported Moon/Mars missions. Use actual client sense/load events
and mission state; frame positions and operation IDs below are evidence only.

| Activity | Retail startup sequence and named records |
| --- | --- |
| Moon June16 |4786c0e0/16/3 lifetime0 at291/365/391 →1 at419 →4 at443 →3 at557. Cinematic7029bd3d/6/0 `phase_intro_cin.pf_cine_109_mnr._cinematic`: Unknown04 state1, then2 at446 with Unknown00 operation242,3 at486 with participant array,4 at489. Subsequent load495/499 requests insertion8/hash87875158, counter1058 from live C15;3→0 at551/557. Objective7029bd3d/32/1 `phase_1_accelerator.pf_gen_obj_explore._player_objective` activates572. |
| Mars July30 |4786c0e0/16/3 lifetime0 at37956/38018/38044 →1 at38064 →4 at38106 →3 at38190. Cinematicc1799e02/6/0 `phase_plains_cinematic.sp_cinematic_bookend._cinematic`: state2 at38106 operation295,3 at38123 with participant,4 at38128. Load38134/38137 requests insertion144/hash4398aad3, C15 counter898;3→0 at38190. Objectivec1799e02/32/1 `phase_plains_intro.sp_objective_vent._player_objective` activates38204. |
| Venus July28 |Initial idle load remains valid. Lifetime4786c0e0/16/3 phase0 at13831/14001 →1 at14024 →3 at14081. Objective6d4a34f4/32/7 `phase_goto_tides.southern_tides_objective._player_objective` gets activation delta14081 and full update14121. |

Initial destination lifetime now uses typed phase0 (Tower retains phase3).
Constructor-only local sensor initialization does **not** implement these later
transitions. Catalog records also show navigation, sequence/object-filter and
objective authorities; distinguish actual constructor defaults from script writes
before claiming byte-equivalent initial states. Generic `SensorAuthority` currently
covers actor/performance/object/trigger/squad/AI-objective annotations; cinematic,
objective and lifetime policies require their own typed mission fields/helpers.
Cinematic unknown offsets remain native offset names until RE proves intent.

Other unproven policies: omitted unowned character variables versus script
initialization; empty destination NUX; current/target auxiliary equivalence;
experimental Plains/Oasis/Dreadnaught routing changes global identity but is not
validated against matching destination scene/state machines. Actual live peer
controller identity for join remains distinct conceptually from host identity;
no successful peer gameplay baseline is claimed by DTLS/control acceptance.

### Patrol/Cosmodrome source recovery blocker

The latest Patrol scenario80cb8807 is referenced directly by activity80cb8035
alongside80cb800c. It is not an arbitrary wrong alias. Latest `_025c_4/_5` points
to patch2 block530, offset161792, length3393, expected compressed SHA1
`a2033f75573a0e05130800bcc9073b017f37a220`; installed bytes hash
`7fd1187bc80ce89565b9a9de170ea9e6fc9f3549`. `_025c_2`'s own block table instead
expects length46970 at that location with valid SHA1
`f287e415c248f31c3a8febf6637b1816a8aa7981`. Earlier coherent `_1/_2` resolve the
scenario/checksums, but using them silently would select another revision.

Ambient scenario80cca6a0 likewise fails `_0265_5` block85: patch2 offset141312,
length773, expected SHA1`6b478e1a05e4f72b914c1d942f5d676101da0d6d`, actual
`8aec214fa182add1df6355c707efa0a1e00da468`. Exact package names, SHA256 and
all scenario hashes are in the adjacent integrity JSON. Oodle extraction
returned all-zero2138-byte scenario bodies from both incompatible chains.
Independent compressed-byte hashing establishes an install/chain mismatch,
not a proven tombstone or intentional empty scenario.

Readonly comparisons found the same219136-byte `_025c_2` installed on a3950x,
a7950x `d1c/rpcs3-config` and `rpcs3-config-modern`, ignored local merged/combined
packages and existing extraction symlinks. No coherent latest alternate was
found. Recovery needs matching1.24 update/package chain with source hashes,
then latest patch/block validation and catalog extraction; do not modify the
installed game or silently substitute older scenario data.

### Exact remaining serving readers

`fixtures.go` now starts with an empty core registration map. Runtime registrations
are mission-only. Core Tower/Venus reference metadata and the old Mars carrier
loader exist only in `core_capture_evidence_test.go` for independent codec tests.
There is no runtime core selector, ordinal/body-pattern/quiet-time dispatch,
Venus paired/prelude/prep/post-auth deadline path, Tower heartbeat fallback, or
app `WarmVenusMissionPeerReservationFixtures`/`WarmPatrolPlainsOasisActivityAuthorityFixture`.
The old replay schedule/count tests and unused helpers were removed. Behavioral
main-login/Director/resources integration remains; its invalid C03-on-main tail
was removed after independently confirming C08 uses30001 in all four captures.
Repeated keepalive liveness remains tested for an explicitly admitted owner.

Remaining `LoadSelectedAccountBurstFixture` callers:

- Guardian/City: `guardian.go`, `city_arrival.go` (own registered mission bursts).
- Story/Patrol: `patrol.go`, `restoration.go`, `dark_within_lunar.go`, `shore.go`,
  `mothyards.go`, `mothyards_handoff.go`; registrations also in `dark_within.go`,
  `warmind.go`, `warmind_travel.go`, `restoration_dock.go`, `mothyards_host.go`.
- Strike/Lair: `strike_world.go`, `devils_lair_results.go`; registrations in
  `strike.go`, `devils_lair_travel.go`.

Legacy `ResponsesForLiveRequest`, setup/identity/peer projectors, non-generated
`selectedAccountResponseMessages` adapters and service-role flags remain for these
exact mission callers. Generated core rows bypass them. Remove their helpers and
registrations when migrating each family, then remove the loader and captures
from builds. None should be reintroduced as a generic destination fallback.

Final stage checks: `go test ./v2/internal/bap ./v2/internal/stun
./v2/internal/app ./v2/internal/worldhost` passed (full BAP18.4s). Focused
`go test -race` covering destination admission/lease/refresh, telemetry, fresh
load, decoded peer publication, separate worlds, queue cancellation and
reservation/reconnect passed. `staticcheck@v0.8.1` passed for those four packages.
Package corruption/truncation Python test passed; normalized catalog regeneration
completed from the six exact scenario tags. Gofmt and `git diff --check` passed.
Removed one-off load/sensor corpus audits after recording evidence above.

The final whole-report sense validation fix was followed by another full BAP
pass18.7s and staticcheck pass. `internal/bapwire` and `internal/bitstream` tests
also passed with the extended C25 descriptors; full worldhost race tests passed.
All tracked/untracked source Go files were checked by gofmt; diff whitespace
check passed. No one-off corpus audit test remains. Owned offline extraction
processes have exited. Ignored extraction/tool/tag artifacts remain in the named
a3950x directory and the initial a7950x `/dev/shm/d1-destination-core-20260926`;
no installed packages, unrelated containers, emulator processes or game profiles
were changed. Root owns subsequent source recovery/startup work and emulator
validation.
The existing scenario parser fixture expectation was updated for retained
`state_index`; all15 package catalog/integrity Python tests pass.
