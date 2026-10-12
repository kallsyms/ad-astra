# Venus and Dreadnaught strike lane, 2026-10-08

## Pause handoff

The user requested a pause for the CLI/model restart. No Ghidra batch or native
controller is owned by this lane. No commit or push was performed. The a7950x
client was handed to `strike_inventory` for Will of Crota; a3950x belongs to
`strike_moon_mars` for Pits. Do not resume the old Nexus Luna conversation after
the game restart.

### Implemented source

- Nexus and original Winter's Run remain registered at exact nodes 306 and 307.
  Their native door updates now preserve generation and unrelated channels,
  incrementing revisions only when targets change. `venus_devices_test.go`
  checks open/close/reopen/duplicate-open through the real projection path.
- `mission_encounter.go` centralizes authored squad lookup and population
  generation; Winter and Sunless use it. It does not infer counts or stage policy.
- Sunless Cell source, game script, normalized catalogs and behavior tests are
  present. Parent registered direct node 288. See `notes/sunless-cell.md` for
  current semantics and remaining gaps. The final edits restore the earned
  Asylum exit after backtracking and show independent rune markers/counters.
- Shield Brothers has static research only. Echo Chamber still has no adapter.

The focused BAP/game suite including Sunless, Winter, Nexus and device tests
passed (0.657s / 0.246s) before the final Sunless re-entry regression. The final
Sunless-only BAP/game check passed (0.623s / 0.183s), including that regression.

### Native evidence and ownership

Nexus build 5 confirmed Commons arrival and visible objective. No private gate,
enemy combat, completion or reward pass was obtained. All evidence is preserved
on a7950x under `/home/nickgregory/d1-strikes-20261008`:

- `server/nexus-build5.sqlite` is an SQLite backup taken after stopping server.
- `server/traces-nexus-build5` holds the old trace directory.
- `client/shots/nexus-build5-handoff.png` is the final screenshot.
- The old binary SHA256 was
  `6f1c3d4647a83ebca8f394efeeb9fccd5c89e42bcc30c812fd5a6ccf6dce5edc`.

Ordinary movement/jumps worked in Nexus before and
after guarded hops. No physics freeze or marker was installed. The owned idle
guard had exited, pad input was cleared, and RPCS3 was stopped before handoff.

The known stable Commons hop was `(-303.409,-344.202,25.51)`. The office route
reached a dead end. Guides instead describe the large stairs beside the giant
tree and a rear building with a white sign. Parent continues static connector
research. Static spawn membership alone does not establish a cross-bubble hop.

### Shield Brothers research

Durable selected evidence:
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/shield-boss-contracts.json`.
Scenario `8127009f`, identifier `strike_overlord`, ordinary direct node 291.
Mission registry `db5602f1`, shared player/lifetime `f29221f5`.
Hold map 12 uses `eff1b0c8`, Bridge map 11 uses `ce021118`, Narthex map 10
uses `fe74a4d7`. The guide route starts in Mausoleum map 19.

The Goliath is fixed actor 29 / squad 28 in the Hold, member `bf231591`,
combat identity `948b5bba`. Mortar boss is actor 12 / squad 11, member `f7bee6a2`,
combat `9b524d6b`; melee boss actor 14 / squad 13, member `cdd4daaf`, combat
`1b154ae8`. The same two controllers should survive retreat, rather than being
recreated with full health. Their native damage profiles have base vitality
9000 and an explicit decreasing 50% body response `247b889f`, with no action
list. This is stronger evidence than contradictory guide percentages, but does
not independently recover the server's full phase policy.

Authored AI lexical FNV matches in `obj_crux_overlord`:

- selector 2 / policy 0: `retreat`, scoped to authored retreat area 76;
- selector 3 / policy 1: `attack`, arena areas;
- selector 5 / policy 2: `retreating`;
- selector 4 / policy 8: `mortar_boss`.

The two safeguard holders attach entity `80aabb15`; its damage component
`80aabb22` has a zero-damage kind-3 shield. The health holder `ho_ultra_health`
attaches `81276b82`. **Key next RE target:** its spawn event component
`81276ba7` emits `808023ec`, dispatch 28, with payload body `6dfe676d` at
offset `0x488` and response `247b889f` at `0x48c`. Determine whether the native
consumer assigns the response's vitality threshold or merely executes its
actions before treating it as a reset-to-half operation. No such claim or code
has been made yet.

Both bosses' expression `boss_phase` channel 23 is getter-backed by scalar
component `81276be8` (`808005a8`), default zero. Native event `81276c04` responds
to exact phase 2 by invoking helmet response `d85dd8a9`. The relationship between
phase 1, joint combat, and inherited abilities still needs to be joined. Mortar
AI interface `81276c17` names shield-application/remover and power-up sequences;
melee interface `81276c1d` names power-up. Both reference compiled AI `81284f64`.

Boss-start object `db5602f1:4:18` uses the same native interaction template
`8127fe94` as Sunless's runes, with exact placed token `e4f8cda6`. Prefer the
shared native object acknowledgement and actual Ghost interaction policy.

Guide references:
[Prima](https://primagames.com/news/destiny-taken-king-shield-brothers-strike-destroy-goliath-kill-bond-brothers),
[Destinypedia](https://www.destinypedia.com/The_Shield_Brothers),
[Destiny Wiki](https://destiny.fandom.com/wiki/Shield_Brothers).
The required structure is tank, travel, Ghost scan, separate brother rounds,
intermediate enemies, joint round, survivor ability inheritance, and both deaths.
Do not apply the shotgun quest variant to ordinary node 291.

### Local research continuation

Ignored local work is under `.d1/strike-rollout-20261008/dreadnaught/`, including
full selected graphs, extracted tags, target definitions, AI policy joins and
interface JSON. Remote research lives at
`a3950x:/home/nickgregory/d1-strikes-20261008/research/dreadnaught/`; the installed
package base is `/home/nickgregory/d1-destination-core-20260926/manifest-packages`.
Extra Shield tags and targeted components passed package-block integrity with
zero issues. Do not export whole game files into tracked evidence.

Carry-holder authorization remains unresolved for Echo/SABER/Chalice. The last
native reader `808006f0` maps a player entity to an AI actor and is used by damage
ownership/HUD logic, so it must not be asserted to mean physical carrying.
Inventory's next lead is the already recovered `PlayerEffectFilterPredicate`
(`80800623`): inspect the carry object's attached effect for an authored
`8080255d` identifier, analogous to Crota's sword carrier identifier `cdd7ea91`.

## 2026-10-08 resumed Sol 6.1 continuation

Added the ordinary Shield Brothers adapter, authored sensor/candidate catalogs,
mission script and focused behavior checks. Node 291 registration is owned by
the Moon/Mars agent. Tank terminal death, required initial cohorts, exact Ghost
interaction acknowledgement, two solo rounds, safeguarded retreat routes,
intermissions, joint admission, survivor phase and completion/results are
represented. The same fixed boss actors retain their generation between phases.
Native gameplay and door polarity remain pending, so this is not an acceptance
pass.

Review found and fixed a burst-kill ordering bug: a kill incident arriving before
the first matching body-zero sense now exits either solo round. A body-zero
sense alone still does not complete a boss. Normal Narthex backtracking now
retains its stage, earned cohort clears and valid brother deaths; checkpoint
retry alone resets the arena. Native sense/generation/revision checks remain
shared with the authored-strike adapter. Focused remote Shield tests passed in
both `v2/internal/bap` and `v2/internal/game` after those changes.

Recovered the health response callback from read-only PINE on the Moon/Mars
client without controller input. Dispatch kind 28 entry `01a21800` contains
OPD decimal 25527432 (`01858488`); its callback is decimal 4540268 (`0045476c`).
A kind-24 cross-check matched the earlier `00451260` proof. Raw values and
programmatically formatted hex are retained in the durable health dispatch
artifact referenced by `notes/shield-brothers.md`. The callback builds a named
body/response request and calls `009744d4`, a descriptor slot `+88` thunk.
Its recipient still needs inspection. The holder remains disabled.

Joined both bosses' `boss_phase` expression channel 23 to native AI value input
5. Mortar interface `81276c17` defaults to compiled graph 38; melee `81276c1d`
to graph 61. Both contain leaf 2036/state 2607, comparing input 5 equal to 2,
with distinct native child action sequences. This supports the survivor scalar
request without claiming recovered action labels or visible acceptance.
The durable survivor contract records source hashes and exact rows.

The remote lane source is
`a3950x:/home/nickgregory/d1-venus-dread-sol-20261008/source`; validation did not
modify the immutable CI baseline or root's integration source. Echo Chamber's
barrier/charge/boss mappings are being expanded while the Earth lane continues
carrier authorization RE. No charge-deposit authorization has been enabled.


### 2026-10-08 continuation: initial Echo adapter and carrier-view correction

Added exact Echo installed controller/candidate catalogs, ordinary factory,
route/HUD/charge-gate script, native boss/filter/holder projections, checkpoints
and ordinary reconstructed rewards. Focused remote checks on the owned Venus
source copy pass: BAP0.716s and game0.173s. Root added native-derived sensed
schema8080077e (family27, capacity2 uint32 array) through the maintained schema
roots; existing descriptors were preserved. These checks validate contracts,
not native carry or completion. Deposits remain disabled and the real boss
invulnerability holder stays attached until carrier and phase semantics are
proven.

Verified two child entities and five child components against the actual
manifest package block SHA1 before extraction; both bounded integrity reports
have zero issues. Pickup80feaea9 references80feaec0/80feaec1. Initially reading
the outer80802698 root+54 yielded3c18fbce. The existing Crota contract correctly
identifies that value as generic. The actual embedded8080255d root0x298+54
holds811c9dc5 in both Echo effect components; the apparent distinct carry ID was
withdrawn promptly, before any filter was enabled. Earth/root were notified.
This correction and the inactive-authority behavior are now explicit in the
current Venus notes.

A bounded Shield health-recipient resolver batch established001fbaf4→00204754
and001fc408→001fbbe0/001fbca0;002049e0 selects a28-byte interface descriptor
entry through00284e28. The exposed interface's raw signature table orders
impulse/named/fraction signatures at5/6/7, while the concrete damage table puts
those methods at15/16/17. The bound8-byte pair table is a separate mapping;
kind28's+88 thunk slot is not assigned a meaning by ordinal arithmetic. Ghidra
project lock was released immediately after that bounded batch.


### 2026-10-08 Shield health recipient joined with read-only PINE

While Moon's ordinary Pits trial was active on a3950x, a bounded PINE-only
inspection validated NPUB31202 01.24 and UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`. No controller input,
memory write, debugger stop or process action was used. The current player's
full owner generation and component-list head were checked before and after
the 16-node inspection. The selected interface entry in definition `80a6a022`
resolved view metadata `80aabc05` / interface `8080206f`, GUID `e52389ae`.
Known impulse pair `+0x78` resolved OPD `01857f50` / code `00436398`; the
kind-28 response pair `+0x88` resolved OPD `01857f60` / code `00436848`.
Together with the concrete named method join, this establishes the original
health holder's recipient as `process_named_event`, whose directional guard
prevents a decreasing threshold from healing an actor already below it.

The first read-only lookup rejected an invalid resource pool. Static negative
tag handles use the native signed pool-index formula and a separate namespace:
`8080206f` resolves pool 1025 rather than positive-runtime pool 1. Correcting
that distinction produced the accepted binding. The initial rejected reads
caused no writes. Dynamic runtime pointers in the durable evidence are one
observation and must not be reused as live addresses.

Enabled `ho_ultra_health` during joint admission only, with an exact two-actor
filter; solo rounds, arena reset and completion leave it detached. Added
behavior checks for solo-to-joint attachment and unchanged-authority joint
reentry, alongside the existing retained-actor and fast-kill checks. Native
Shield gameplay/results/rewards remain pending.


### 2026-10-08 Carry ObjectSense exports checked, source remains unresolved

Applied the Shield entity hash-interface lookup offline to Echo and SABER
charge definitions. The match includes three contiguous entries, not just the
first implementation. Verified/extracted the exact three interface metadata
resources from the actual manifest packages. Guarded PINE reads of their
loaded shared views joined ObjectSense callback `+0x38` to native no-op
implementations (`0002bb60`, `0002bb60`, `0106c940`). No carrier authorization
was enabled. Added the reusable decoder and an independent existing SABER
fixture test; all20 focused package graph tests pass. Evidence and current
interpretation are preserved in the tracked ObjectSense export artifact and
native-semantics note. Carry config IDs/source collections remain research
leads. Ghidra was not opened for this batch and its project lock was released.


### 2026-10-08 Level-40 aliases and bounded carry filter rejection

Added Sunless Cell node 290 and Shield Brothers node 293 factories using their
ordinary authored scenarios with mission level 40. Their checkpoint closures
capture the exact alias selection, and completion metadata retains each alias
and level. Focused alias launch/reset checks passed remotely (BAP 0.687s).
Moon registered both factories and the full registered startup admission check
passed (1.968s). Sword quest 289 and Chaperone quest 292 remain separate scope;
they were not mapped to these ordinary definitions.

Guarded static PINE reads independently joined generic sensor entity filters
808006d7 and 808006e5 to callbacks 00286bac and 00286bf4. Both ultimately use
00210a20; its family-4 case calls 002141d8 and returns the Object controller's
own spawned entity at +0x2e4. It does not select a carried object's source
player. Saved the compact registry/consumer rejection in the tracked
carry-sensor-entity-filters artifact. No filter or deposit was enabled.

Root requested checking intrinsic deposit prerequisites before requiring a
transmitted carrier witness. Echo's deposit template 80feae9f uses component
80feaeba, runtime 808028db, distinct from charge pickup runtime 80802719.
A bounded Ghidra batch and guarded read-only registration inspection joined
the concrete generic activation methods. 00c82330 checks definition mode and
local activation/acknowledgement counts; 00c823f4 narrows availability using
that result; 00c82594 increments the activation count and records the
activator, then 00c82424 emits named events. These concrete methods do not
consume a charge. The inherited interaction dispatcher still needs its own
prerequisite review before concluding the complete path is permissive.
The Ghidra project lock was released after the bounded concrete batch.


### 2026-10-08 Deposit inherited prerequisites resolved

A second bounded batch joined inherited dispatcher 005749e0. It evaluates
00c0d92c at definition +0xb8 before applying the external sensor filter at
runtime +0x1bc. Existing independently recovered predicate-list code reads the
count at argument +8 and returns true for an empty list. Echo component
80feaeba and independently checked SABER component 80cc27d4 both contain
[0x20, 0, 0, 0] at definition +0xb8, with zero predicates. Their intrinsic
availability therefore adds no carrying requirement. Generic activation emits
an interaction event without consuming a charge. Preserved both exact resource
hashes, fields and the guarded static PINE registration in the tracked
carry-deposit-interaction-contract artifact. No carry authorization was enabled.
The Ghidra project lock was released; no follow-up batch was needed because
the predicate-list consumer was already recovered.


### 2026-10-08 Separate Taken Winter implementation

Verified every missing explicitly referenced resource against the actual
manifest package view before targeted extraction. The scoped graph completed
with590 controllers,1897 definitions and no unresolved references; raw assets
and the bulk graph remain ignored on the research host. Preserved only compact
controller/identity/damage contracts and activity points in the tracked Venus
artifacts. Added normalized sensor and candidate catalogs, a distinct mission
adapter and script for Nixis, Taken defenses and blight objects. Original Aksor
actor39 remains inactive; Nixis is actor64/squad63 with zero dynamic demand.

Focused remote checks passed (BAP0.745s/game0.201s), including future-wave and
wrong-boss rejection, stale epoch rejection, normal backtracking without a
Nixis restart, and separate completion/results. Exact alias tests cover
88/328/337 and parameterized checkpoint factories. Exact-hash later public
manifest corroboration gives activity levels42/41/36; this is not a native
rank conversion. Moon owns registration and per-node startup admission.
The user requires native validation of ordinary Aksor only, not a second
Taken Winter gameplay run. Echo carry and all lane ordinary native end states
remain pending.


### 2026-10-08 Monitor feedback and physical device audit

Guarded PINE reads of the native method registry joined family-27 runtime
808007cc at 018993ec to table 012e81b0, with four concrete methods. A bounded
Ghidra batch resolved update 00c129f8 and getter 00c12a48. Authority 80800671
contains a filter SensorReference and one uint32. The getter iterates the
configured volume's entities, optionally applies that filter, counts matches,
and publishes sense 8080077e as two uint32 values: match count and the echoed
authoritative identifier. It does not transmit a carrier identity. Preserved
compact decimal/hex registration and consumer evidence in the tracked
Echo object-monitor contract; the Ghidra project lock was released.

Native player filter 80800952 was separately traced through 00158110 and
00158358. It tests membership in the player definition's runtime tag list;
the loaded player's list was empty. That resource is runtime/transmitted state,
so an earlier immutable-definition inference was withdrawn. Carry pickup/drop
linkage to that tag list remains unproven, and no carrying filter was enabled.

Audited physical device commands after Earth's native channel-2 proof.
Nexus and original/Taken Winter object doors and coffin already change
channel 2 through revision-preserving DeviceTargets. Sunless, Shield and Echo
named map devices likewise change channel 2 through family 22. Constructor
channel-0 state is independent. Template polarity still requires native trials;
no physical door was declared validated from static channel routing alone.

Taken Winter focused tests passed again after exact alias-level checks and
current shared registry sync (BAP 0.779s, game 0.195s). Moon owns installed-node
registration. Verified and extracted Restorative Mind AI resources 80feab58
and 80ffb427 against the actual manifest view for ongoing repeated-window
reconstruction. Boss expression 80feab23 has writable boss_phase at slot 19;
its scalar component is 80feab43. All ordinary lane native end states and
Echo carry/boss windows remain pending.

### 2026-10-08 Family-22 physical device correction

Correction to the preceding device audit: the native wire order differs
between object arguments and device controllers. Family-4 object channel 2
and family-22 controller channel 0 both reach device runtime `+0x3f0`.
Controller apply `00c8ad34` calls `005bca7c` for channel 0, `005bc92c` for
channel 1 (`+0x3e0`) and `005bc9d4` for channel 2 (`+0x3e8`). Earth's native
physical-motion join is `005ba408` to `005e4840`, with updates through
`005bb07c` to `005e4868`. The channel contract is retained in
`captures/ps3/analysis/20261008-strike-inventory/saber-component-contracts.json`.

Moved Sunless Cell, Shield Brothers and Echo Chamber device initialization
and target commands to family-22 channel 0. Preserved the separately powered
channel 1. Nexus and both Winter adapters retain family-4 channel 2. All six
adapters now use the shared family-specific movement constants. Added actual
scene initialization and close/open/repeated-open projection checks for the
three family-22 adapters, including revision continuity and unchanged other
channels. Authored open polarity still requires ordinary native trials.

Focused remote lane tests passed after this correction (BAP0.990s,
game0.306s), including the three actual scene initialization/revision checks;
`git diff --check` passed. Released the shared Ghidra lock after each bounded
carry batch. Ordinary Sunless/Shield native validation awaits an explicit
host handoff.

### 2026-10-08 Carry event and Echo AI narrowing

Guarded PINE identified carry-change event global `018f1900` as class
`80802864`, GUID `fc154781`, with three EntityRefs. Traced the local recipient,
allocation and commit chain through `001477a4`, `001fc250`, `00206530`,
`00206568` and `00205d80`. Restorative Mind's recipient initially looked like
an AI lead; verified interface metadata `80aaf38b` and generated weapon schema
`80aac35b` instead identify `handle_weapon_ownership_changed`, ordinal94 on
`80802207`. The sampled Titan entity definition has no static export for this
event. No selected-account carrier report is established by those local
dispatch calls.

Resolved remaining filter query global `018e9094` to interface `808013d3`.
The charge does not export it; the boss supplies it through its AI component.
Predicate `808006f0` compares a referenced actor/property identifier, and
`808007fa` compares an entity-interface identifier. Neither consumer proves a
carried-source relationship. Family-12 method `00581504` initializes typed
defaults; `005819e0` refreshes resource-view bindings. Neither creates native
pickup tokens. The local sensed token region remains authority-backed.

Pickup control dispatch `004d462c` reaches `005734f8` / `002918e0`, with inner
message `0x26`. Guarded class resolution and verified player metadata join
that path to interface `808026ca`, component `80a7e4f8`, and `003787b4`, which
wraps the input in outer control message `0x49` through `00378db0` before
publishing through `003784f0`. The success ordering and possible interaction
report remain research targets. Preserved compact evidence in the tracked
carry report-path contract; no deposit authorization changed.

Decoded the verified Restorative Mind AI default graph107 and preserved only
its `boss_phase` gate/child slice. Native conditions use input5 for phases0
through4, matching the authored named input. Expression output52 has writable
slot19. Phases0/1/2 have child action records; phases3/4 have no child actions
in that branch. Their behavioral meanings remain explicit gaps. This is
static reconstruction, not a native Echo completion pass.

### 2026-10-08 Native pickup probe preparation

Bounded carry-control consumers joined the message lookup at `0038585c` to
`01899d28[type]`. Read-only PINE of the live 01.24 executable resolved type49
through `01899e4c` to object `01acb8e8`, vtable `013e90d0`, and its concrete
methods. The methods reach shared inner-control handlers `00381240` /
`00381ec0`; two branches contain Ghidra's unsupported VMX instruction and
must not be reported as fully decompiled. The pending-time predicate
`00383248` compares state `+150` with native time `002b9de8`. No selected-account
carrier witness or network transport was established. Local event recipient
iteration `001fbbe0` walks dynamic unit-linked entries through `+14`, so the
sampled player's absent static export does not rule out every receiver.
Updated the durable carry report-path contract with compact raw decimal and
programmatic hex callback evidence.

Prepared checked-in visual descriptions for ordinary Sunless Cell and Shield
Brothers, plus a bounded Echo pickup/drop probe. Added read-only
`rpcs3_carry_observe.py`, which guards the family-4 sensor, exact charge owner,
component resource generation, definition view, process lifetime, executable,
and activity around raw native carry observations. Both verified Echo
`80feaea9` and SABER `80cc27cb` resources independently produce runtime
`80802719`, definition `80802580`, and definition offset868. Python compilation
and resource-contract inspection passed; `git diff --check` passed. These
observations are diagnostic memory evidence, not a server carrier witness.
Deposits remain inactive and Echo294 remains absent from shared registration.
No host controller was claimed; ordinary Sunless/Shield runs and the targeted
carry probe await explicit host handoff.

Prepared a coherent fresh remote validation snapshot after the shared typed
modifier projection and door fixes. Before/after local hashes and matching
remote inputs covered1149 source files. Built separate ordinary and Echo
pickup-probe servers, with binary hashes and the exact isolated-copy-only Echo
registration delta retained in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/prepared-binaries.json`.
Removed that extra registration source from the isolated tree after its build
and tests to prevent accidental inclusion in a later ordinary binary. Echo
focused behavior tests passed (BAP0.762s/game0.171s); every registered activity's
generated startup and entry checks, including the development Echo node,
passed2.960s. These are preparation checks, not native acceptance.

### 2026-10-08 Resume, exact aliases and bounded Echo loading diagnosis

Resumed after the agent daemon interruption without resetting the shared tree.
Root owns ordinary Undying on a3950x; this lane retains a7950x and the Venus /
Dreadnaught adapters. The user narrowed dynamic acceptance to ordinary Director
entries; all other installed variants still require implementation/static checks.

Extended the owned exact-hash completion/checkpoint table for Sunless281/36,
320/41 and Shield282/36,321/41, in addition to the previously authored aliases.
Added equivalent Venus tests for Nexus306/14,85/42,315/20;
Winter307/14,86/42,316/20; Echo294/36,89/42,283/36,322/41. Parameterized the
Echo factory so a later registration can retain the selected node's exact hash
and level. Echo remains absent from the shared registry, with no lint
suppression and no enabled carry deposit. Focused local alias tests passed
(BAP1.481s); root owns registry/completion changes and reports full local Go
checks separately. Updated lane notes to distinguish static registration from
pending ordinary native acceptance.

The existing isolated Echo binary (provenance in the prepared-binaries artifact)
was black after an automatic Current224 Waking Ruins→Requested80 Ishtar Cliffs
request, hash0385bdb2 (`headlands_to_warp_ruins`). No movement input preceded
that request. Initial camera position89.3135,-575.104,12.3502 matches the
map28 default spawn2ea8fb98; map10's same travel hash is a different spawn.
The eventual Still There / orbit unwind is an idle-watchdog consequence and
must not be mistaken for the initial loading defect.

Compared full membership with a successful hardware80→224 handoff in
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`
(frames14098/14114). Both keep the source member ready with descriptor78,
target member unready with no descriptor, load reset/goal idle, group-state2,
owner1. The hardware client advances State3 before its target auxiliary joins.
There is no evidence for a requested-scene S05 or forced scene commit workaround.

Root authorized one bounded ordinary Director relaunch. Passive PINE sampler
probe3 ran180.214s from1791489657.3346. Initial224 traversed native stage1d2
2→3→4 and committed. At1791489765 the game automatically requested80; by
1791489768.6239 its resolver was READY/status3 with Echo resource80fe014b.
Requested membership target490=80 matched index-state2 and native1d0=2.
The first blocking promotion condition is1d2=2, rather than the required4.
Bounded read-only Ghidra reconstruction establishes00352968 as the spatial
boundary calculator, using local-player event-volume membership and filtered
boundary distance. The final239.343 distance and stage2 do not justify forcing4.

At1791490268.3745 camera5 was stationary; primary avatar caches+DC/+644 were
zero and following-owner+440 retained09fb813d. The normal agreeing-owner actor
guard rejected inspection/writes. This establishes the final missing-avatar
condition, not its first occurrence. No controller world input, assist or
memory write was performed during the loading sample. Stopped the owned
emulator and server after preserving evidence.

Offline primary S05 audit matches the successful hardware Ready→Started player
handshake exactly (apart from character/level/source content). Last occupied
player S05 frame3503 at1791489765.0458 precedes Requested80 by0.22–0.48s;
there is no player-authority update after Requested80. Decoded primary S01
frames3414/3529 and auxiliary3518/3534 are pairwise identical; S02 is unchanged.
These exclude a changed primary player/global publication after the request.
Opening objective and native spatial/player lifecycle remain under investigation.
Compact native fields and exclusions are retained in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-loading-ready-block.json`.
The accepted marker-free executable provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No ordinary lane strike has gained a new native end-to-end pass from these probes.

### 2026-10-08 Correction: source gameplay succeeds; black state follows death

A fresh same-binary ordinary Echo probe4 sampled camera and agreeing-avatar
caches continuously. Initial224 committed normally. Requested80 began at
1791491280.914 with source camera0; camera4 and agreeing primary/following
handles08fb8333 appeared at1282.921. Source gameplay remained visible and
ordinary right-stick look worked while target80 was READY and spatial stage2
persisted. A screenshot at1320 showed incoming directional damage and reduced
vitality. First source-avatar loss was1335.879 (camera5/DC0), followed by death
camera1 at1336.883 and black camera5 at1346.417. Thus there were52.958 seconds
of playable source gameplay during the supposed loading failure.

The earlier interpretation of stage2 as a loading defect is withdrawn. Source
playability and pending spatial preload coexist normally. The avatar loss
follows enemy damage/death; subsequent respawn with the outstanding preload is
still unproved. A late vitality-helper attempt correctly refused the nonplayable
camera before making any writes. A driver launch also refused the malformed
supervisor-provided selector, before starting any controller conversation.
One ordinary Cross respawn attempt left the black state unchanged. Preserved
compact milestones in the existing tracked native artifact and stopped the
owned emulator/server. Root requested a new admission with a once-only readiness
watcher that starts the existing bounded vitality helper immediately at the
first playable ownership; no protocol workaround was added.

### 2026-10-08 Parent-report projection and assisted ordinary Echo travel

Read-only native001353d0 is a direct getter for DAT_01a1d714. The parent
lookup00136e58 therefore scans its twenty contiguous entity handles at+8,
then maps the unique matching slot through the published player table/stride
to the full character key at+18. The carry observer now guards both entity
generations, mapping roots, uniqueness and identity rereads, and emits a
16-digit hex key. Five focused Python guard tests pass, including duplicate,
stale-generation and mid-read detach rejection. See the semantic contract in
`captures/ps3/analysis/20261008-strike-inventory/object-parent-sense-contract.json`.

Prepared Echo carry-object ReportBoundEntity requests only; deposits remain
disabled. Common strike projection admits only requested/current-generation
parent values and compares full uint64 keys before producing JS fields. The
JS-facing key is a hex string; raw numeric-valued object component payloads
are omitted from policy events while original trace decoding remains intact.
An exact parent key maps uniquely to the authoritative family12 admission
roster, including another fireteam slot. Duplicate/foreign/empty slots fail
closed. Parent state clears on detach, removal, replacement and reconnect.
Focused BAP/game checks passed1.855s/0.639s. This is generic attachment
projection, not a proven charge pickup or deposit authorization.

Fresh ordinary Echo probe5 used the same accepted ELF and isolated registered
node294 binary. Readiness watcher admitted camera4/Current224/owned transform
at1791492101.396 and started the existing guarded600s vitality helper once.
It completed normally at1791492701.518; a second bounded interval followed
only after checking the unchanged emulator147642 and original owner0cfb833d.
Player assists are disclosed; no enemy, mission counter or sensor writes were
made. The Luna fast/low visual driver uses one continuous conversation and
ordinary controller input. Exploration remains in the source courtyard; no
pickup/drop/repickup or strike completion result is claimed.

Ordinary Echo navigation correction: the supervisor initially mislabeled the
open lit circular passage as a Vault of Glass landmark, causing an unnecessary
courtyard detour. The Entrance to Campus9 photograph at
https://destiny.fandom.com/wiki/Waking_Ruins identifies that open passage as
the correct entrance. The route description was corrected and the same driver
conversation resumed with a historical reference image; this is navigation
guidance, not safe-hop or protocol evidence. No reusable Waking/Campus measured
hop was found in the earlier Patrol acceptance (which covers Coast160→Academy64).
The first finite local mirror expired and the harness stopped on its freshness
guard; the new guarded mirror verified the existing exact prefix before
continuing. Native traffic, owned player and assists remained live throughout.

### 2026-10-08 late ordinary Echo navigation correction

Direct comparison of the historical Campus9 entrance photograph with native
probe5 screenshots disproved the supervisor's previous circular-landmark
match. The native north courtyard gate is gold concentric stone and closed;
the reference Campus entrance is an open white ring between tall white
pillars with circuitry visible inside. The wrong north-gate instruction caused
an avoidable detour. The Luna driver was stopped after a no-displacement loop
and resumed in its same conversation to retreat onto visible southern ground
and follow the actual objective east. No Campus crossing or carry proof is
claimed. The measured grounded return hop remains useful only as a Waking
Ruins courtyard pose and has been renamed
`tools/input_examples/routes/echo_chamber_waking_gate_approach.json`. Its
completed write was not retried after OCR failed; the saved screenshot
visually showed Seek the Echo Chamber and Current224.

One actual Striker super displayed three generated orbs; the persisted strike
instance remains approach/revision4/kills0, so this is not credited as a strike
combat pass. Third and fourth bounded vitality intervals each revalidated the
original player owner0cfb833d; writes retain separate journals. An earlier
third-helper attempt refused camera0 before any write, and a later fresh
first-person inspection allowed that interval. Deposits remain disabled.

### 2026-10-08 ordinary Echo Campus boundary and C06 array decoder fix

Package-verified native player-spawn bindings gave the correct source doorway
anchor: Waking map28 table8100ea5c groupf46be2ba, middle point
[245.600006,-487.000031,9.222853]. A once-only guarded relocation landed with
Current224, camera4, original owner0cfb833d and stationary collision. The same
Luna conversation then used ordinary NE-facing/L3-forward input. Primary and
world traffic committed Campus168 at1791494950.743429/.747374; the persisted
strike admitted scene campus/phase guards/revision8. No earned courtyard
travel, pickup or combat completion is claimed. Compact source/target bindings
and crossing evidence are retained in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-campus-player-spawns.json`.

The first Campus C06 at1791494951.144533 contained166 records and crashed
`decodeStorySenseTail` in story_decode.go. Schema8080077e is a top-level fixed
array capacity2 with one scalar descriptor. Its two flattened spans must reuse
that descriptor; direct indexing panicked at1. The fix retains both values in
schema order. The independent native body is retained under
`v2/internal/bap/testdata/echo_campus_c06_initial.hex` with adjacent provenance.
Its three family27 records252/253/254 each carry raw80000005/80000000 and
sequence1. Focused regression checks framing, all166 records, repeated values,
every byte truncation and extra-tail rejection; related decoder/parent/Echo
checks passed1.749s. Native displayed WEASEL because the server exited2; this
is separate from the previously disproved startup-loading diagnosis.

Probe5 helpers and driver were stopped, emulator147642 stopped through
rpcs3ctl, DB/journals and traces archived at the stopped boundary. Accepted ELF
provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
New isolated ordinary294 request-only build SHA256
15baeb0541430cbcb8ffc02331fff3f6072952bfdd6c7a8a990ef3535b1fdee9
contains this fix, parent-report projection and the root player-reference
filter schema. Deposits remain disabled; shared Echo registration is unchanged.

### 2026-10-08 corrected Echo Campus native replay

Probe6 used the corrected request-only binary15baeb0541430cbcb8ffc02331fff3f6072952bfdd6c7a8a990ef3535b1fdee9
and fresh emulator191771/guardian64fb800b. Two bounded readiness intervals
expired in menus/flight without helper attempts; fresh playable ownership then
launched one guarded600s vitality interval at1791496186.624. The source doorway
route passed again9.225s. Fresh Luna fast/low conversation
01a11d7e-dfa7-7f63-9ce5-9bd51dfa07e1 used ordinary NE movement and committed
Campus168 at1791496253.050263/.055287. Its initial166-record C06 at
1791496253.275787 retained all repeated family27 fields, no decoder failure,
and the client remained camera4/connected with visible Find Arc Charge.

A finite20-step approach then found an entrance foliage/rock corner and
backtracked. It was stopped, rather than repeating unchanged movement. The
already-committed Campus default native spawn [270.760254,-472.543182,10.705366]
(table8100c6e4/group2ea8fb98) passed a single guarded, stationary landing9.208s
and exposed the visible opening. This is assisted travel only; no guard/gate
clearance is credited. The same driver conversation resumed toward the first
charge. A bounded180s Striker refill interval is disclosed; actual super casts
remain controller actions. Before required guards, carry sensor122 has no
entity and no sensed parent value, as expected for its disabled placement.
The read-only observer rejected that absence without writes or invented
ownership. Pickup/drop/repickup and deposits remain unproved. Compact repeat
validation is recorded in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-campus-player-spawns.json`.

### 2026-10-08 ordinary Echo charge parent cycle and shared authorization

Probe6 earned both required Harpy guard kills with actual scoped rifle attacks
from the measured stairs approach [456.98645,-395.55136,-10.47069]. Owned
player vitality assistance and exact full-owner nonlethal enemy body1%
preconditioning are disclosed in the compact proof. The DB retained kills2,
primary2, precision1, deaths0, guardsCleared=true and southernGate0. Guarded
return to the previously measured charge approach then ordinary Square /
Triangle / Square / Triangle / Square input produced six native requested
family4 parent reports, all on8e24a7e8:4:122/entity01fb8065/generation1. Parent
key2000000011f35ec8 is exact, not a rounded JavaScript integer. Settled native
pickup state1 and guardian parent64fb800b agree with attached reports; drops
return state0/ffffffff and false/zero on the wire. An immediate earlier drop
sample still saw attachment before the later detach; the timing limit is
preserved explicitly. No deposit, gate or full strike pass is claimed.

Compact proof is captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-carry-parent-cycle.json;
six independent native C06 bodies are v2/internal/bap/testdata/echo_charge_parent_cycle.json.
Decoder checks passed1.596s before common integration. Emulator191771 and
server container were stopped through standard owned tooling, helpers ended,
and DB archived at the stopped boundary. ELF provenance remains
progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json.

Shared authored carry projection now validates declared pickup/filter/socket
resources, current requested enabled object generation and unique full-key
current fireteam slot. It publishes a native player-reference predicate and
inactive-authority acknowledgement revision; drop/replacement/roster loss or
phase/reconnect withdrawal empties the filter, disables the socket and advances
revision. Ordinary effects cannot rewind issued interaction authority. Scripts
accept the issued acknowledgement if delivery detaches first in the same C06
batch; they do not require still-attached state at ack time. Independent native
fixture, exact-key rejection, another-participant acceptance, pickup/drop/repickup,
roster withdrawal and normal-effect preservation tests passed BAP2.082s and
game0.614s. Echo and SABER use the common binding; root wires Chalice. Real
filter/deposit behavior remains the next native check.

Measured route tools/input_examples/routes/echo_chamber_campus_charge.json
records the safe guard firing approach and charge ground. Stop between its
hops to earn actual guard kills; relocation itself earns no progression.

The reusable Campus anchors were split into one-hop routes
`tools/input_examples/routes/echo_chamber_campus_guards.json` and
`tools/input_examples/routes/echo_chamber_first_charge.json` before live replay.
This makes the actual guard-kill boundary explicit between separate commands;
the briefly prepared two-hop route is not retained.


### 2026-10-08 production Echo carry authorization native probe7

Fresh ordinary294 trial uses isolated binary2331144f83f874016ea9412e9166b9d7157c94926451e66b83f01db9d012ebc3
and baseline emulator233673. ELF provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Actual source224→Campus168 walking repeated. Both required Harpy guards died
from actual rifle input after exact guarded nonlethal1% body preconditioning;
player vitality scaling/refresh and guarded measured/native spawn travel are
disclosed. Native pickup armed the exact parent-specific player filter and
socket revision2. A failed outer east ledge route fell near[487.6,-395.2]; one
real death is retained, and that route is not a safe landing. Native in-instance
respawn retained the two guard kills, withdrew observations/authority to
revision4, then actual repickup armed revision5/socket generation2. No server
restart was used for that recovery.

Read-only survey1791503653.3573906 found zero loaded initial_pending sensors.
Filter8e24a7e8:33:240 contains808005f2/include0 with exact PlayerSensor
4786c0e0:12:5. Socket125 contains80802140 referencing that filter and revision5.
Persisted state1791503683.5603015 revision3543 retained southern_charge/gate0,
kills2/primary2/precision0/deaths1 and full parent key2000000011f35ec8. This is
native production projection and checkpoint retention evidence, not an
accepted deposit or strike-completion claim. Compact durable proof is
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-carry-production-projection.json`.

Direct southern approaches hit stone geometry, and a bounded west+jump
recovery moved less than0.01m. Returning once to exact native inner Campus
spawn439.488861,-315.276550,-1.628038 passed full guards; its direct west/north
approach then looped, so the driver stopped. Returning to measured charge
ground passed guards again; short northward/eastward walking explores a
separate approach. No failed guard is bypassed, and no arbitrary socket or
marker position is treated as a safe player landing. Routes retain native
inner spawn and ordinary carrying instructions; first physical deposit remains
pending at this checkpoint. Owned600s vitality intervals completed; helpers
are not left running indefinitely. Luna retains one conversation for this
emulator lifetime, fast mode/low effort, with one controller at a time.

Static boss followup used the already-built a3950x extractor and its exact
manifest package view; nine tags/five compressed blocks verified with no
issues. Shield application80feac3b→80feac97→80fead05 attaches entity80fead60.
Damage component80fead96 has base vitality10000, kind1 section4542380a,
priority0 and zero default damage scale/no rules. Embedded effect80fead97
8080255d at+298 carries identifier1d3e3511 at+2ec, exactly the identifier action
in shield-remover pattern80fead06. The generic action consumer and scheduling
remain unproved; the explicit priority99 server holder remains. Resource
hashes/layouts and this confidence boundary are retained in
`captures/ps3/analysis/20261008-strike-inventory/venus/echo-boss-ai-phase-contract.json`.

A later read-only native join resolves PlayerSensor4786c0e0:12:5 resource+130 handle2aff2000 to the current player row: fullkey2000000011f35ec8 at+18 and guardian68fb82ab at+54. This excludes an unrelated or stale player-reference filter in probe7. Two short actual southward walks from the measured guard stance reached457.40,-402.55,-10.43, then south/west encountered a wall and stopped. A guarded return to the native entrance/default spawn passed9.352s for a bounded main-path approach. Known spawn route is tools/input_examples/routes/echo_chamber_campus_entrance_spawn.json; no deposit credited.

Native probe7 read-only class registration resolves effect8080255d index564,
method14 table01374400/entry013744e0 through OPD0185a728 to004a1024.
Identifier action80802906 consumer0057d464 allocates and publishes event
8080299f. Shield effect80fead97 embeds that interface via adapter80aac39b,
which names8080255d method14. The receiver gates attached-group authority
001e5fac and runtime+50 bit0, then calls00141538, the independently established
attached-group removal lifecycle. Identifier matching inside event dispatch and
AI sequence scheduling remain unjoined; no damage authorization is changed.
The exact live registration and native functions are retained in the boss
contract. Read-only Ghidra changes were discarded and the project released.

Entrance traversal in the same held-charge lifetime crossed the catwalk onto
solid lower ground333,-474,1.36, walked north around the central boulder to
338.50,-442.96,2.95, then east across pavement to348.79,-443.65,0.43. This is
measured travel, with no deposit/door credit. First native socket's registered
interactable is80feaeba/entity74fb82b2 at426.217,-435.600,-6.644; the position
is an interaction target, not a safe relocation anchor.

The next native batch joins identifier filtering: embedded8080255d interface
adapter80aac39d maps method13 to004a0e74. It reads event payload through
0013bd10; identifier+8 must differ from811c9dc5 and equal component+54.
When runtime+50 bit1 is clear, it invokes00141538(owner,group). Positive
payload+0c delivery counts decrement; ffffffff is not decremented. Shield
80fead97 declares flags0/identifier1d3e3511 at embedded definition+50/+54.
The separate8080299f adapter80aac39b maps method14 to004a1024. This completes
the matched identifier-to-attachment-removal join; authored AI scheduling and
ordinary damage-window phase correspondence remain. The previous partial
consumer gap is superseded by this finding, with the raw registration and
adapter hashes retained in the boss phase contract.

### 2026-10-08 first production Echo socket acknowledgment

Ordinary294 probe7 continued by actual walking from the native entrance spawn,
around the central boulder, east over pavement and through the solid riverbed.
Measured final foot[424.71762,-434.07098,-7.252315] exposed Place Relic. Short
Square taps did not complete it; a stationary two-second Square hold produced
native C06 frame14303 at1791506028.6422637. Socket8e24a7e8:4:125 reported
live generation2, sequence3, revision5, Active=true, matching the issued
inactive authority and exact parent-specific filter. Withdrawal reported
revision6/false in frame14309. Persisted revision6278 retained gate1 and the
same2 actual rifle guard kills/primary2/deaths1. Both native packets decode in
independent fixture tests (BAP1.439s PASS). No kill, carry, sensor or progress
counter was written to claim the deposit.

Post-ack read-only observation1791506339.7611914 corrects an initial visual
inference of consumption: charge122/entity23fb8296 still has parent68fb82ab,
fullkey2000000011f35ec8, pickup state1. Disabling the object is insufficient to
consume an already attached relic. This cleanup gap is explicit; no full strike
pass is claimed. The existing same-session Luna driver is authorized to perform
one actual Triangle recovery drop of that already acknowledged old relic, then
approach the next charge. Current binaries also predate the root Current-scene
initialization fix, which must be included in the next build.

Compact proof is captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-first-deposit-ack.json;
measured walking points are echo-campus-main-route.json in the same directory.
The reusable guarded first-socket foot route is
tools/input_examples/routes/echo_chamber_first_socket.json. A replay hop itself
earns no deposit; observe the native prompt, hold Square, then verify issued
revision and persisted gate. Baseline ELF provenance remains the manifest named
in the probe7 section above. Native consume/removal lifecycle and boss repeated
shield windows remain implementation work.

### 2026-10-08 explicit managed-charge retirement

Native002151d0 branches on controller definition+68. Echo charge80fea7ec has
flag1, so a normal Enabled=false publication copies authority/sense state but
leaves its existing entity. A newer generation first invokes00215104, which
checks the bound entity lifetime, removes a locally owned older entity through
0013f4b8 and clears references+2e0/+2e4. Durable contract:
`captures/ps3/analysis/20261008-strike-inventory/venus/managed-carry-retirement-contract.json`.

The server now honors explicit ObjectInitialState Restart by advancing its
signed generation once. Normal disable retains generation. Negative or
MaxInt32 generation advancement fails before authority mutation; first-enable
plus Restart advances once, to1. Echo marks only earned pickup retirement with
Restart=true; receptacles/socket use normal disable. SABER's earned carry
completion does likewise. Focused Object/Echo/Carry/SABER tests passed1.710s.
This is a precise publication fix, with native consumption retest still pending
on the next integrated binary including the Current-scene initialization fix.

The old probe7 binary's actual post-ACK Triangle recovery drop returned camera4
and left the old relic at the first socket. Subsequent bounded ordinary travel
reached436.32,-442.36,-9.77 but stopped when geometry/foreground was obscured.
One exact native Campus inner-spawn relocation then passed9.55s, retaining the
same earned instance/gate. The same Luna conversation explores the upper path
south to the next charge. A bounded600s vitality helper is active; no new kill
or second deposit is credited at this checkpoint.

### 2026-10-08 integrated managed-retirement probe8

Probe7 earned instance was archived remotely at southernGate1/revision7809,
kills2/primary2/deaths1. Its final bounded driver stopped against obscured
stone geometry; no second pickup or deposit was credited. The completed
vitality interval and emulator233673 were stopped. Fresh ordinary294-only
isolated binary686890fe79cbb1bf9e742150b6c5f9401689085d0807e1188608bc6879a054a6
includes Current-scene initialization and explicit earned retirement for Echo,
SABER and Chalice. Remote focused BAP/game tests passed0.651s/0.077s; final
local Echo/Object regression passed1.742s. No shared Echo registration changed.
Native retest uses the same baseline ELF patch manifest cited above,
emulator322479 and a fresh Director-created instance. Consumption remains
pending until independent native attachment/entity evidence follows a real ACK.

### 2026-10-08 native earned charge retirement accepted

Integrated ordinary Echo probe8 binary686890fe79cbb1bf9e742150b6c5f9401689085d0807e1188608bc6879a054a6 included the shared Current initialization fix and explicit Object Restart retirement. Actual boundary walking committed Campus; two actual rifle guards after positive1% preconditioning advanced southern_charge (kills2/primary2/deaths0). Measured pickup/socket routes and stationary Square2s holds earned first deposit at1791508757.1097095 (C06 frame1799, connection1, socket125 issuedrev2/sequence2). Withdrawal followed1791508757.5741968 rev3/sequence3. DB1791508759.3949099 revision407 southernGate1.

Read-only post-deposit inspection1791508848.6813624 proved pickup122 generation1→2/livefalse, native entity refs+2e0/+2e4 clearedffffffff, oldfullentity18fb807f generation invalidated (slot now19fb807f), camera4 automatically restored. No Triangle recovery. Durable compact native/C06/DB evidence: `captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-managed-charge-retirement.json`. Full strike remains pending. First guarded vitality interval600s finished1791508912.774 with exit0; a separately guarded second600s interval followed on the same owned PID322479.

### 2026-10-08 all southern deliveries and bounded arena draft

Probe8 earned gate2 at1791510040.8196514/revision1618 and gate3 at
1791510118.4713328/revision1758. Both used normal Square holds after verified
physical landings and visible PlaceRelic prompts; native attachment parents
matched the guardian and full CharacterKey. Statistics retained two actual
primary guard kills and zero deaths. Compact C06 sense bodies/decoded revisions,
parent observations and persisted milestones are in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-southern-deliveries.json`.
Four reusable measured second/third charge/socket routes replace the failed
lower-river climbing attempts; authored approach coordinates alone were never
counted as pickup or delivery.

A separate unbuilt arena draft implements an explicit twenty-second server
window, a reachable90→270→180 charge cycle, unavailable-current-charge recovery
and terminal-death cancellation. Native AI phase inputs are unchanged; their
intrinsic immunity is an unresolved acceptance boundary. Meaningful game-event
checks cover window close, early/stale timer, lost charge/replacement, stale
generation acknowledgement, solo retry/reconnect and death/timer races. Review
found and fixed the existing Campus retry-after-third-deposit softlock, plus
restoration of the earned northern passage. Focused remote BAP/game Echo tests
passed0.804s/0.130s in isolated `echo-boss-window-source`; no live binary update
or native boss pass is claimed.

Campus source exit spawn[595,-188,13.385] physically settled but led into
masonry. Bounded normal movement found the route by going south to[603,-214],
then east up the visible staircase toward[648,-217]; straight northeast from
the source and repeated turns at the wall were discarded. Steps transition is
still pending at this checkpoint.

### 2026-10-08 northern delivery and graceful CLI restart stop

The single exact paired Steps spawn relocation[645,-170,23] triggered native
Current104 at1791511394.6069/frame7318. The post-write guard failed because
scene commit replaced physics component1614261264 with1614248800, retaining
guardian22fb8338/body845798528. No write retry was made. Fresh read-only
physics resolution verified a stationary landing, all loaded sensors passed
`--require-initialized`, and actual sprint moved9.57m north. This is assisted
scene travel; the ordinary staircase route is not accepted.

The northern pickup candidate settled1.18m lower than requested. No write
retry occurred; fresh stable physical ownership, a visible pickup prompt and
actual Square2s established usable foot[736.1013,-126.7657,14.69756]. Native
pickup parent matched guardian22fb8338/CharacterKey2000000011f35ec8 at
1791511730.1821. Socket foot[728.3945,32.0728,14.54208] settled and showed
PlaceRelic; actual Square2s produced C06 active revision2 at1791511780.77097
/frame8184 and withdrawal revision3 at1791511781.27215/frame8190. DB
1791511782.2741/revision3265 accepted travel/northernGate=true, retaining
southernGate3, two actual primary kills and zero deaths. Managed retirement
restored camera4 automatically.

At explicit user request to stop all workers for CLI restart, no new encounter
work was begun. Preserved ignored SQLite backup before teardown at the owned
a7950x hostbase/server/echo-probe8-accepted-before-stop.sqlite, state revision
3331 at1791511851.1424. Terminated only owned vitality helper365872, cleared
pad, stopped owned emulator322479, stopped exclusive server container and
closed the trace mirror. Final status reported no running emulator/controller/
assist/server; no Ghidra lease held. The client container/Xvfb remain as inert
setup. Compact proof is
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-northern-delivery.json`;
ignored detailed restart handoff is
`.d1/runlogs/echo-carry-retirement-probe8/RESUME.md`. No commit or push.


### 2026-10-08 Ordinary Nexus trial 6: stable landings, unresolved crossing

The ordinary 306 Director card (level 14) admitted Current 120 Commons and the
visible initial objective. Loaded global sensors had no initial-pending rows.
The exact native Commons 531cd6a3 spawn and one paired N/GEN spawn both passed
fresh identity/physics guards and settled on supporting collision. Normal pad
movement then traversed the north pipe corridor to an exterior rocky ledge.
Current remained120 with Requested 56; this is not a N/GEN route or combat pass.
The compact scope and native state are preserved in
`captures/rpcs3/analysis/20261008-strike-trials/nexus/commons-ngen-traversal.json`.

The target resolver reported ready (status 3), while spatial handoff stayed at 1.
Native 0013acbc reads the selected 0x14-byte transition record's float at +0x0c;
its 87.643 value has not been proved a Euclidean gate distance. Native 00138e24
joins the controlled unit +64 spatial component, 006366f8 runtime resource and
0014df3c destination resource. Record 493/group 17 remain useful future probes,
but exact crossing geometry is unresolved. No forced scene commit was attempted.

All native client BAP packets stopped at 1791514911.234153 while PINE remained
running with camera 4. The owned host stack showed main PPU semaphore wait,
RSX yielding in on_task, and SPU JIT/MFC activity; it did not show Earth's
separate vm::writer_lock witness. Cause remains unresolved. The emulator,
bounded vitality helper, trace mirror and isolated server were stopped; the
remote SQLite backup SHA256 is 5707992d034f027436c37ee0509b7c9d292b6faa8acdc19c30bba0b36f822d4e.
There were no required kills, results or rewards. Next live work is ordinary
Winter 307; Nexus needs a fresh spatial-component/resource inspection rather
than another identical paired-spawn hop.


### 2026-10-08 Winter ordinary trial 1: checksum admission defect

Ordinary Director 307 selected the native level 14 Winter card and admitted
the Primary activity, but returned error `lime` before Current/world admission.
The server's later lost-owner warning followed native withdrawal. No combat,
assist or objective completion occurred. Independent package provenance showed
that original Winter published byte-swapped Primary and World checksums; Taken
Winter shared the wrong World checksum. The catalog-based regression reproduced
nine mismatches across all six aliases before the exact factory correction.
Nexus and Echo checksum audits already agree with their authored provenance.

Focused remote Winter/ActivityGlobal BAP and game checks passed 0.524s/0.100s.
The wider authored selection could not run in the frozen remote snapshot because
it omits unrelated fixture directories; those failures are not recorded as passes.
The next scoped binary is eb932aed634b74d565576e22bb4b0bc7279b5542e7886ad74eaa24c9eb93921d,
built from preserved 686890fe source plus only two checksum lines and the new test.
The ELF manifest remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Compact failure/provenance evidence is
`captures/rpcs3/analysis/20261008-strike-trials/winter/checksum-admission-failure.json`.
The old emulator/server are stopped with their DB and trace preserved. Fresh
ordinary Winter trial 2 is pending native acceptance. The proven bounded menu
strokes are now in `tools/input_examples/director_select_winters_run_headless.d1script`;
its parser dry run passed.

### 2026-10-08 Winter corrected admission and warm Cinders retry

The scoped checksum binary eb932aed634b74d565576e22bb4b0bc7279b5542e7886ad74eaa24c9eb93921d
admits ordinary307 through native scenes160/24/72/184/48. Trial2 reached the
Cinders opening population, with20native units and one actual player kill,
then the native inactivity watchdog returned it to Orbit. Stationary ADS/fire,
teleports and occasional jumps did not prevent that return. Its disposable DB
checkpoint and bulk evidence remain ignored; no Ghost, defense or strike pass
is claimed.

Warm trial3 retains the same emulator/server revision and uses measured stable
source landings and paired authored entrances, with ordinary stick movement
after each hop. Requested-resource readiness is checked before crossings.
Crossings into184 and48 replaced the native physics component during the write;
the failed post-write guards are retained and were not retried. Fresh read-only
checks proved the same guardian/body, intended stationary landing, first-person
camera and accepted Current before continuing. Source-floor hops now include
required_loaded_bubble residency guards. All loaded Cinders sensors initialized;
unresolved/unloaded catalog rows are not claimed initialized.

The same Luna conversation resumed for Cinders with explicit pause-while-thinking
assistance and real movement between attacks. The driver's first resume stopped
without inputs because max-seconds includes the original session clock; the next
bounded resume used a corresponding total deadline. Its visual approach stopped
at a rock obstruction after repeated negligible displacement. Supervisory guarded
aim then faced a native point-blank Minotaur, and an actual controller Striker
super earned one player kill, persisted at revision875 with zero deaths. No
mission sensor, counter or unsupported enemy-health write was used. Guarded
vitality, reserve-ammo and super refills suspend writes while paused and retain
bounded600second journals. Further combat remains active.

Compact native admission, travel and limitations are in
`captures/rpcs3/analysis/20261008-strike-trials/winter/corrected-admission-travel.json`.
The ELF uses the unchanged manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The actual Ghost interaction, all defense waves, Aksor release/death and
results/rewards/Orbit remain required acceptance work.

### 2026-10-08 Winter warm3 positive preconditioning and idle-gap boundary

The exact four Cinders ordinary-unit damage resources passed the unchanged
`rpcs3_enemy_vitality.py` contract. One guarded batch reduced eight living
units to strictly positive1% body; nine already-dead bodies were skipped.
Real rifle fire earned the recorded primary kill, and subsequent actual
Striker casts brought the player total to six kills with zero deaths.
NPC infighting also consumed cohorts and is not credited as player attacks.
Three opening cohorts cleared; Fallen02 remained [2,2] of [3,2], with
one template0 Vandal still alive. Earlier commentary called the classes
incorrectly; the native squad/template join above is the corrected record.

One qualified visible-deck candidate landed below its intended surface.
The failed post-write guard was not retried; fresh stationary ownership/body,
actual movement and later attacks were verified independently. The final
rifle burst ended at1791522023.4646; its following strafe/reload was not
timestamp-journaled. Native Orbit departure began at1791522165.9439,
142.48seconds after the recorded fire end. That is an upper bound on the
interval after those subsequent inputs, not an exact idle threshold.
The supervision/capacity gap left gameplay unattended and produced the
visible STILL THERE inactivity message. Pausing alone is not treated as
proof against the wall-clock watchdog. The next run will journal real
movement between every bounded burst and keep unrelated testing outside
the live gameplay window. DB/evidence are preserved; no Ghost/defense or
full-strike pass is claimed.

Compact evidence:
`captures/rpcs3/analysis/20261008-strike-trials/winter/warm3-opening-partial.json`
and `positive-body-preconditioning.json` beside it.

### 2026-10-08 Winter fresh4 opening clear and filtered-terminal correction

The coherent integration binary6a1f560f127708ac71675da23617e11317c92b24fac398c708bb4c4b234b5d57
admitted ordinary307 through160/24/72/184/48. All four opening cohorts cleared
at revision1299 with ten actual player kills, eight primary kills and zero
deaths. NPC infighting consumed other members and is not credited as player
attacks. One unchanged guarded helper batch lowered15living body pools to
strictly positive1percent and skipped five already dead bodies. Shields,
mission sensors and counters were not written. Bounded combat batches verified
normal movement after every rifle burst. Player vitality, reserve ammunition
and Striker super assistance retained bounded journals and ended naturally.

Three new qualified floor candidates failed their original requested-height
settling checks. No possibly applied write was repeated. Fresh independent
reads proved stationary collision, the same guardian and physics body, then
normal movement before later attacks. These actual supported landings are now
in `tools/input_examples/routes/winters_run_cinders_measured_floors.json`;
its parser validation passed. The authored exit spawn lies behind the closed
gate, so the Ghost approach instead uses the measured front stone path.

At the front console, several actual Square holds within roughly1.6metres
produced no prompt or acknowledgment. The current Winter terminal only sent
Enabled:true, omitting the already established typed filtered interaction
arguments used by other Ghost terminals. Ordinary native catalog filter
95ea1a17:33:48 and Taken be11abb8:33:137 now bind through the existing
initialFilteredInteraction helper. A catalog-backed regression checks the
actual enabled projection, filter reference and ready parameters; native
validation remains pending. Nexus has no equivalent mandatory interaction;
Echo deposits already use the typed helper and shared carry projection.

Independent manifest-gated actor initializer evidence also proves native C12
uses initializer80801333+10 through actor runtime+38, not adjacent+14. Nexus
Sekrion is04d9ce0e and ordinary Aksor isaaa2c1f3. The owned definitions are
corrected; Echo and Taken Winter already matched. A new independent all-tier
regression exercises the final member-specific terminal resolver and rejects
the adjacent identity, missing member and wrong member. Focused remote checks
are pending a coherent shared-source freeze.

The trial returned to Orbit through native NavMode and a five second Triangle
hold; no idle return ended this run. Its DB checkpoint and bulk journals remain
ignored. Compact evidence, qualifications and remaining acceptance limits are
in `captures/rpcs3/analysis/20261008-strike-trials/winter/fresh4-opening-and-terminal.json`.
The unchanged ELF manifest is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Ghost acknowledgment, all defense waves, actual Aksor death and results/rewards
remain required work on the next corrected ordinary binary.

### 2026-10-09 required carry destruction recovery and Winter fresh5 Cinders

Shared carry recovery is frozen after full BAP27.443s/game20.694s validation of
1716 individually verified source files, manifest
bd81f58f3d3c46e224630df5c6eacc43265f7a111668b8d349c4964540647204.
Recovery selection occurs after the entire accepted C06 batch and before command
drain; an earned deposit acknowledgment wins either record order. The exact
currently required declared pickup needs prior same-generation live evidence
and a fresh genuine boundDead getter. The adapter rechecks committed scene,
full resource join, epochs, enabled authority, unique getter and latest native
sequence before explicit Restart. Live drops and initial absence do not reset.
The positive encoded publication regression proves generation7→8, retained
arguments, holder-filter withdrawal, interaction disable and unchanged gate.
This is static/publication acceptance; native destruction recovery is pending.
Earth and Moon received the frozen API for SABER and Chalice. Current contract:
`notes/strike-carry-recovery.md`; exact manifests/results:
`captures/rpcs3/analysis/20261009-strike-carry-review/`.

Ordinary Winter307 fresh5 runs the earlier coherent binary
10c4a31136cc819707c13cac4a87a6668184a9be3c36cbfeb982203524d12354,
manifest7822ac3d3450965d09485ddc0e97dc951cb2ac57eb84a11dabca8ad08bbf3384.
It contains the corrected Ghost filter, fixed-actor identities and reviewed
shared terminal/cohort logic, but excludes the new carry recovery. All four
opening cohorts and all three defense waves cleared; 36 actual primary kills
and zero deaths were persisted. NPC infighting also consumed quotas and is not
credited as player kills. The corrected Ghost displayed Deploy Ghost, then an
ordinary three-second Square hold produced C06 95ea1a17:4:27 sequence2 at
1791529483.067032 and advanced to defense. Exact decode and earned state are in
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-cinders-clear-and-ghost.json`.

Bounded vitality/ammunition and audited strictly positive1percent body-pool
preconditioning shortened combat. Final attacks were actual controller rifle
inputs; shields, counters and mission sensors were not written. Purposeful
measured strafe and reload followed completed bursts. Rapid deaths retired
some target lifetimes during aim loops; guards stopped and preserved receipts,
then fresh distinct-owner targets were acquired. A defense-center hop failed
its posture guard under fire, with no retry; later independent ownership/body
reads and normal movement established usability. Ash travel remains under
validation; no full ordinary Winter, Aksor death, reward or orbit pass is claimed.


### 2026-10-09 Winter earned door and Ash Coves boundary

The same fresh5 ordinary307 instance retained earned Cinders progress across
one normal travel death/respawn (36 primary kills,1 death). The dock door's
physical channel2 target1 visibly opened its panel; actual diagonal walking
passed its exact map6 placement and followed supported cavern floors. The
read-only source-resource probe stopped at its original pointer guard while
preserving selected world81004bce; independent package extraction joined its
spatial dependency81004c41. No pointer bound was widened.

From measured source48 floor[-378.2774,756.9592,77.6888], the final ordinary
stick/Cross chunk committed Current8 at1791532558.5894213 and displayed Ash
Coves. Guardian/body ownership stayed stable and all97 loaded sensors were
initialized. The newly prepared guarded replay parses, but has not been repeated.
The exact route and compact proof are tools/input_examples/routes/winters_run_dock_to_ash_boundary.json
and captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-earned-door-and-ash-boundary.json.
Static door/spatial joins are in captures/ps3/analysis/20261009-winter-door/.

A proposed far authored Ash insertion stopped before position writes at the
existing250-unit relocation limit; only view prealignment occurred. Its failure
is preserved. Supported normal travel and a nearer static floor candidate are
being used to approach the arena without widening guards. Bounded vitality and
ammunition helpers were renewed after Current8. Aksor's exact entity80fe60ae and
damage80fe60bf passed the unchanged positive-body helper contract under fresh
manifest verification; no boss write has occurred. Arena combat, actual terminal
death, rewards/results and Orbit still remain.

### 2026-10-09 Winter5 assisted Ash approach, arena arrival and native stall

The two new render-qualified Ash terrain candidates each passed the existing
loaded-Current8 position/identity/landing guards, then independently supported
normal actual player movement. The far native Ash insertion consequently became
reachable within the unchanged 250-unit hop cap. These are assisted traversal
milestones; no ordinary walking-route pass is inferred. Compact receipts and
qualification limits are in
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-assisted-ash-floor-hops.json`.
The reusable three-hop route is
`tools/input_examples/routes/winters_run_loaded_ash_approach.json`; its parser
passes, but the combined route has not been natively replayed as one sequence.
A distinct authored source-map insertion near the arena committed Current176 at
1791534122.4222198/frame9895. Its post-write physics guard correctly stopped when
the scene replaced the component; independent new-physics ownership and normal
motion confirmed the same guardian. All 129 loaded sensors were initialized.

The ordinary instance remained `arena_clear` with 36 actual player kills and 1
death. Native NPC combat consumed some arena quotas, but no extra player kill or
boss completion was claimed. The simulation stopped producing client frames at
1791534397.2038047 primary /1791534401.0702145 activity while PINE and rendering
remained alive. A subsequent bounded rifle/strafe controller stopped after three
zero-displacement observations; its attacks did not establish kills. Two positive
nonlethal enemy-body writes made before recognizing the stall are explicitly
recorded as post-stall assistance, not death/progress proof. All owned assists
were stopped and pad cleared before bounded read-only host snapshots.

Two snapshots found MainPPU0 waiting on a semaphore while all six SPUs consumed
one core and changed reported guest PCs/channel data. The exact 8c36 CPU TLS and
SPU field offsets were independently joined from its own executable. No
`vm::writer_lock`, stationary PUTLLC deadlock, native idle return, or earlier Will
AI-list-cycle cause was established. The guarded MainPPU frame headers yielded
caller chain `000fdfd8 →002bcd44 →002bb478 →0001229c →00012618` for independent
bounded review. Arrival, failed guards, assistance limits and diagnostic evidence
are retained in
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-arena-arrival-and-simulation-stall.json`.
The trial was retained without forced job completion or an identical restart
while the exact native wait caller was being investigated. Arena clear, Aksor,
results/rewards and Orbit remain unaccepted.

### 2026-10-09 Winter5 finite frame poll and exact readiness follow-up

Independent native review corrected the stalled-run interpretation: the sampled
MainPPU semaphore wait is a finite43ms frame-timing poll, not an infinite syscall
or established job deadlock. A normal Start press did not open a menu. Three
compact read-only samples passed exact PID/UUID/Current176/guardian/root guards.
Over51.84seconds the polling clocks advanced while frame-related values and all
three graph serials remained unchanged. Final node00026ceb/slot0120 still matched
its completion-table word, so its completion predicate was false; graph814002
had readiness0, while814000/814001 were ready. The third graph row and final
completion slot were preserved for bounded producer review. An initial mistaken
resource-pool index040a was retained without interpretation; corrected native
index000a independently resolved the expected graph table. No native writes or
forced task completion were used. The existing arena/stall artifact now records
these exact facts and limits. All assists/controllers remain stopped, pad clear.
No arena clear, Aksor terminal, reward or full Winter pass is claimed.


### 2026-10-09 Winter7 pending presentation fence; controlled Nexus pivot

The ordinary Winter7 trial earned52 actual kills/0deaths, retained the real Ghost/three defenses and Current48→8→176, and cleared arena initial/first reinforcement cohorts. Remaining9 required reinforcements and Aksor/results/rewards remain unaccepted. Two guarded readiness samples83.5seconds apart showed advancing finite polling clocks and changing SPU state while frame graphC and its pending jobs remained unchanged. Two presentation sentinel samples193seconds apart retained EEEE. The final command-context pointer stopped at the original heap bound without dereference. Native construction of a queued1x1 zero transfer is grounded, but actual FIFO publication/execution/address mapping and PPU8 dynamic job identity remain unresolved.

Compact proof is `captures/rpcs3/analysis/20261009-strike-trials/winter/fresh7-arena-reinforcement-scheduler-stall.json`; `fresh7-presentation-sentinel-followup.json` records the final fields, guard rejection and clean teardown. All owned controllers/assists stopped, pad cleared, emulator697656 and owned server stopped; private SQLite backup SHA f639a625… retained. No fence/counter/device writes or emulator/config swaps occurred. The embedded8c36 label and be149 SHA identify the same custom binary.

The bounded west-platform query yielded no standing-qualified candidate; its conservative exclusions/provenance are in `captures/ps3/analysis/20261009-strike-landings/winters-run-west-platform-query.json`. No native hop followed. At coordination request the GPU session now moves to ordinary Nexus306 on reviewed server24cf076d/source563fe0cf, preserving Winter evidence rather than replaying the same unresolved stall.


### 2026-10-09 Nexus7 fresh admission and entry-door discriminator

Reviewed24cf076d/source563fe0cf ordinaryDirector306 created a fresh instance and admitted Current120/Commons with173 loaded sensors/zero initialization pending. The sole liveness helper qualified two actual reload/strafe cycles with both native input categories advancing; ready0 does not support an inactivity-age estimate. One hop to the previously measured exterior physically settled but displayed TURNBACK4sec and caused nativeMisadventure death, so that point is explicitly rejected for reusable travel. NormalSquare respawn restored the same mission with a new guardian owner. Its native death was not counted in the recorded revision4 mission statistics; no counted-death claim is made.

The authored Commons group531cd6a3 again passed loaded-source and physics guards. A bounded interior survey went west/north back toward Commons, then a qualified return allowed close east-door and south-passage checks. The east surface around[-300.95,-345.864,26.019] produced0.009m final displacement/no prompt or visible motion; nearby south foliage produced0.26m and blocked. Requested56 resources remain ready while Current120/spatialstage1 persists. No door-state write or Servitor completion occurred. Static asset/portal review now owns that exact obstruction; the live world has a bounded sole-controller liveness loop with native feedback. Compact proof and exact source receipts are in `captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-admission-and-entry-door-probe.json`.


### 2026-10-09 — Nexus7 southern passage and ENOSPC recovery

Local disk exhaustion interrupted driver5 after one westward input chunk; its
finally block resumed RPCS3 and the pad was cleared. Root recovered only verified
inactive archives; active evidence remained intact. Fresh owned camera4 and two
real digital/analog input cycles qualified resumed driving. The same Luna thread
then found the vegetation corridor atx≈−313, walking south throughy−349 to−374.
The earlier direct south attempts from adjacentx values hit walls; the successful
passage is independently measured rather than inferred from those failures.

At[-312.606018,-374.112793,25.447468] an orange double door remained closed with
no prompt or visible motion. Current120/Requested56 persisted, ready3, spatial
stage3; no Servitor/required kill or completion credit. Guarded lateral movement
supported the source floor. Liveness later stopped on a clock-ready read change,
cleared its pad, and was separately renewed only after fresh owned state. No
clock age is inferred while readiness0. No device, enemy or mission-counter write
was performed during this passage.

Compact native receipt:
`captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-southern-entry-approach.json`
(SHA25692118df080e2bf96b551b6959a7fb6376aaf84466d5d990ea9cfc33e7ccaa6ac).
`tools/input_examples/routes/nexus_commons_southern_approach.json` records the
measured source floor, with loadedCurrent120 required. Parser validation passed;
the route teleport is not itself a native pass. Exact door/query/transition
semantics remain under independent package and server review.


### 2026-10-09 — Nexus7 actual N/GEN boundary and first Servitor

A bounded eastward survey beside the orange side door found the open descending
pipe corridor. Actual Current120→56 was accepted at1791559511.355; the driver
then reversed west and returned120 at9577.532. A corrected eastward replay
re-admitted56 at9700.795, then turned north through the real doorway and sighted
the required Servitor. Native103 sensors were loaded with0 initial pending. No
door write or new server binary was used. This withdraws the earlier entry-door
obstruction hypothesis while preserving the original observed closed side door.

`captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-ngen-entry.json`
(SHA2567e71d27f5dedede224c6a51a6f8ac4c303432dcaadfb2e72b159412dc74823be)
retains scene events, native Current fields, actual poses and first-stage roster.
The optional `nexus_commons_ngen_boundary.json` combines the measured source floor
with eastward inputs; parser validation only, no native combined replay claim.

First Servitor80ff539c/owner1190887542 passed the unchanged exact damage contract
80ff539f. All six remaining fractions were1 and both scoped native death markers
were clear before any enemy write; clear markers alone do not prove targetability.
The body pair was lowered to positive0.05 with a journal, followed by real rifle
fire. The target helper stopped on changed lifecycle at1791560169.011. Persisted
primary/kills became1 and native squad13 membership fell1→0. The mission gate
remained0/3: script squad state retained authorityGeneration2/sequence103 but no
received native generation. A guarded post-kill native getter read2 for squads
13/14/15; it is not an initial C06 generation-seed proof. Independent raw packet
and shared projection review owns the cache/authority diagnosis. No synthetic
generation/quota or completion credit was added.


### 2026-10-09 — Nexus7 received-generation correction and bounded duration assist

Independent raw decoding found the actual second N/GEN admission seed atframe5829,
time1791559701.1820526: sensor13 generation2/sequence1, with14/15 also explicitly
seeded2. The final genuine quota/death record atframe6963/sequence103 omitted
generation. Shared source review found the new seed rejected behind prior cohort
sequence39 before the generation cache. This corrects the earlier missing-seed
hypothesis. The source owner is testing a general cohort-scoped sequence fix;
no stale quota, synthesized generation, repeated combat or restart followed.
Compact actual primary-kill proof is
`captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-first-servitor-kill-and-generation-blocker.json`
(SHA256fc698ee5b3a2f71f98b92b03dcc0541a87255bc4d67e7e4d73d0b02ce6b42857).
The gate remains0/3 and the full strike is unaccepted.

The first boundary JSON draft exceeded four actions, and the next draft omitted
required neutral x/y fields on presses. Both parser failures were retained in
local tool output; no native replay occurred. The final four-action composition
merges two forward chunks, passes route validation and explicitly leaves changed
timing/teleport unexecuted. Its source-floor helper also passes the parser.

Frozen duration helper49fe80a1/dependency e84a5f65 was installed only in the owned
Nexus7 process. Independent before/during reads under the same PID780048,
starttime938645922, user0/stage36/configuration show900000 to43200000ms. One
bounded3600s helper retains a pre-write fsynced plan and conditional restoration;
it sends no controller input or clock/mission write. The sole real reload/strafe
controller continues to verify both native input categories. Previous liveness
loops ended and cleared on volatile readiness changes, without guard bypass.
Restoration of this active Nexus assist is not yet claimed; the separate Dread
30-second before/during/after qualification is owned and retained by that worker.
