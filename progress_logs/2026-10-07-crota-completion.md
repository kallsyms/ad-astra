# Crota's End completion work — 2026-10-07

Resuming the original PS3 1.24 normal/hard raid. The starting tree contains
uncommitted patrol, checkpoint, raid and extraction work; preserve it.

## Work queue

- [ ] Complete Lens bridge sword cycles, crossing, far-side waves and Ogre gates.
- [ ] Implement Shrieker hallway barriers and independent optional chest window.
- [ ] Implement Ir Yût gates, Deathsong, cleanup and retry.
- [ ] Implement Crota summon, shield/sword gates, movement, Oversoul and add cycles.
- [ ] Complete normal/hard policy, checkpoints, rewards and completion persistence.
- [ ] Resolve landing safety and remaining earlier-encounter acceptance gaps.
- [ ] Validate static behavior/recovery and targeted native mechanics/end state.

Use authored package relationships and native consumers to distinguish native
mechanics from server policy. Original 2015 references:
https://destinytracker.com/guides/13/crotas-end-guide and
https://www.bungie.net/en/Forums/Post/91730331. Do not import the Age of Triumph
or Destiny 2 versions. Record reconstructed timings and quotas explicitly.

## Continued bridge/hall implementation and boss damage inspection

Implemented candidate replacement Swordbearer cycles, three independent
Gatekeeper slots, nonempty all-crossed defense admission, staged far-side
populations and a two-Ogre completion gate. Hallway barriers and the independent
60-second optional chest window now have typed commands and durable state.
Focused Crota tests pass, including stale/empty population reports, replacement
swords with a surviving Gatekeeper, both-Ogre completion and progression after a
missed optional chest. These additions still require native acceptance.

The encounter graph now exports `80aabd40` damage components using the package's
named field metadata and native `005ab704`/`00450d54` filter consumers. See
`captures/ps3/analysis/20261007-encounter-workflow/raid-damage-profiles.json`.
Crota's default section rejects damage except incoming property67 (scale10);
its section4542380a accepts ordinary damage but rejects property67. This is
consistent with health/sword and shield/weapon separation, but property67's
writer and native shield behavior still require confirmation. No server damage
overrides were added. Ir Yût and Gatekeeper profiles are included for comparison.

Live trial uses isolated a3950x containers `d1-crota-completion-server` and
`d1-crota-completion-client`, network172.29.107.0/24, the custom RPCS3 binary,
LLVM PPU/SPU, and a disposable copy of the previous level40/Light300 Striker
fixture. EBOOT provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The fresh client overlay needed the existing Vulkan ICD configuration. An idle
session subsequently expired during the interruption; restarted only this
trial's emulator and relaunched the raid through normal Director controls.

## Council static implementation continuation

Added the independently bound Council script and typed protocol projection.
Wizard19/27 defeats expose corresponding Shrieker53/55; both gates release
Ir Yût's authored invulnerability holder and the global side/window barriers.
AI routes come from the extracted registered package rows, with explicitly
reconstructed population quotas. Proven boss defeat enters bounded cleanup:
all requested guards cleared, or a two-minute maximum, retires all remaining
demands and activates Finale. Added Council solo checkpoint registration and
retry/reconnect handling. Retry restores the already-earned Bridge/Hall passage.

Static review also fixed Hall retry forgetting the earned passage after a full
Current32 reconstruction, and Hall contact IDs consuming every later trigger
contact after an initially rejected incident. Hall/Council contacts now use the
shared typed incident header serial, character identity, attempt and observer
lifetime. Identical retransmissions stay deduplicated; new contacts remain
eligible. The Hall regression applies commands to actual reset scene authority.

Device comparison evidence is preserved in
`captures/ps3/analysis/20261007-encounter-workflow/council-device-bindings.json`.
Both barrier entities embed808025e3 device810b107d. Comparison with the
invisible-door component816a6104 found four non-identity configuration word
differences; this establishes the shared channel consumer, not physical polarity.
Read-only Ghidra class-word inspection did not recover a Deathsong invocation.
Existing002589b0/0021e0c8 evidence only identifies ActorHash as an AI query input.
No guessed song hash, fake totem effect, unsupported projection command or
failure latch without recovery was introduced. Deathsong is deliberately still
unarmed and remains a blocking gap for a complete retail Council encounter.

Focused Crota game/BAP tests pass, including independent side gates, populated
unload rejection, reconnect witness reset, stale/early cleanup callbacks, bounded
cleanup, checkpoint reset and retirement of every requested population. These
tests are static behavior checks; this continuation did not operate RPCS3 or
claim live Council acceptance. No commit or push was performed.

## Continued live Bridge acceptance and recovery fixes

The isolated trial completed the Abyss native exit defense and loaded Current32.
Totem expiry produced a native wipe and checkpoint reload. Two later attempts
were invalidated by the player vitality assist keeping the character alive after
wipe issuance; restored its journaled limits through the existing guarded helper
and allowed native death/recovery. A six-second ordinary retreat from the near
plate avoided further totem charging; three seconds was not sufficient reliably.

Killed a Swordbearer using an actual assisted Striker super, picked up its native
relic, and killed a Gatekeeper with controller sword attacks. The candidate's
squad feedback recorded a witnessed Gatekeeper defeat and cleared its spawn
request. Static identical sigil prefab8108e3da placements provided a far-bank
probe using measured near-plate feet offset. The write occurred, but its
post-write camera/capsule guard rejected the following-camera state. Did not
retry that write: inspected the native landing and continued with controller
input. Native far crossing started the defense populations. This proves neither
unassisted bridge traversal nor complete defense/Hall completion yet.

Fresh static review found Hall retry failing to restore the completed Bridge
passage, rejected Hall contacts consuming an attempt-wide event ID, and hard
mode lacking far-side totem charges. Hall retry now restores all seven segments
and the exit; typed native trigger serials distinguish subsequent contacts.
Hard defense now checks far totems periodically; either occupied far totem
protects the team. The30-second interval is explicit reconstructed policy;
retail guides establish periodic charging but not its exact cadence. A shared
passage publication also avoids exceeding the runtime's16-command event limit.
Party wipe recovery is still incomplete; merely removing solo admission guards
would not supply shared roster state or per-player checkpoint acknowledgements.

Extended the graph exporter with firing-area polygons and set membership. This
resolves Crota's five AI policy rows to three physical destinations without
walking the arena. The three central rows share geometry but may differ in
native action behavior; their intent is not inferred from coordinates alone.
Headless Ghidra remains the existing read-only EBOOT.1.24.elf project; its
source SHA256 is c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8.

## Finale candidate and continued static acceptance

Added a separately bound Finale controller using authored crystal monitor55,
boss9, Swordbearer11, Ogres27/29, guard populations and AI destinations. Exact
FNV1 matches distinguish central `position_0` from central `enraged`: ordinary
placement now uses selector5/row4. Movement changes routing without restarting
the live boss. Gather rejects empty/partial cohorts; summon barriers, Presence
and normal-only Chalice are projected through existing typed helpers. The
reconstructed schedule follows the original
[February2015 guide](https://destinytracker.com/guides/13/crotas-end-guide); it
is not recovered retail script timing. Both witnessed Ogre defeats release the
next sword. Retry resets attempts, and completion retires demands and Presence
then uses the shared rewards/countdown/results lifecycle.

Found and fixed shared completion publishing scoreboard/timer records into
story registry4786c0e0 instead of the admitted activity registry. Crota uses
24c67333. Focused behavior tests cover gathering, movement, native unload vs
defeat, observer replacement, paired Ogre gates, stale retry timers, results
once and retained population cleanup. Full `go test ./...` passes after fixing
the test projection fixture to include its admitted service.

This is still a candidate: native Crota shield/sword/recovery, Oversoul, hard
health enrage, encounter loot and party recovery remain incomplete/unvalidated.
During the interruption the live trial died and recovered Bridge epoch8; prior
Wizard progress was lost. The resumed assisted controller trial again spawned
far-side defense and registered real kills. No memory enemy/completion edits
were used; current player vitality/super journals are under the ignored trial.

Expanded the package exporter with response records and packed shield-section
fields. Independent Crota/Ir Yût fixture checks validate the136-byte response
stride and unresolved action edges. Nine extracted damage components parse;
all eight Python encounter exporter tests pass. Durable outputs are under
`captures/ps3/analysis/20261007-encounter-workflow/`.

### Council named AI input and expression correction

Read-only Ghidra/package analysis recovered a grounded song input, replacing the
previous unresolved invocation lead. Actor command key6 (`ActorToggleCommand`,
wire selector7) carries a name hash and Boolean. Native002892bc calls0022fd44 or
0022fe58 to insert/remove it from the actor's six-entry set at+1e94.0023208c and
00237718 merge named inputs and resolve them through AI interface808013f3.
Ir Yût interface8109624f input1 is FNV1(`temper_dark_procession`),06434647,
selecting compiled node26. Its authored spell binding goes through81096235 to
entity81096269/component81096358, requesting`enrage_cast` and audio816e2a70.
The same input is absent from the ordinary Wizard interface8109624e.

Added typed Council song start/stop projections and persisted normal/hard
150/90-second activation deadlines, with stage-specific elapsed events. Boss
defeat cancels the named input and starts cleanup; retry clears it; replacement
observation reasserts active input. Commands retain the actor's generation and
route. Named input cancellation does not yet prove interruption of an already
running spell. No unproven native lethal expiry or unrelated wipe effect was
added.81096358 contains no recovered30-second countdown; its additional
810963dc→8109643f chain appears presentational, not proven damage.

Corrected a previous RE lead:81096230/class808008f6 is a float4 expression
component, not a compiled encounter script. Its39 records are23 empty input
programs and16 expression programs, with native evaluator indices all zero.
Native00266470 uses a63-opcode table at012e2fb0. Recovered channels include
`alive`, `body_vitality` and `shield_vitality`; empty programs are not native
methods. Actual Ir Yût damage is81096242;8109621d belongs to another Wizard.

Durable evidence:
`captures/ps3/analysis/20261007-encounter-workflow/council-song-bindings.json`.
Source Ghidra program SHA256 is recorded there; no new binary patch was created.
FNV name recovery used the existing QuickTag wordlist provenance documented in
`notes/fnv-constant-recovery.md`, followed by native/package context validation.

Validation: `go test ./v2/internal/game ./v2/internal/bap -run TestCrotas -count=1`
passed. New behavior checks cover difficulty timing, early/stale/repeated elapsed
callbacks, persistence/reconnect, replacement observers, retry cancellation,
boss-death cancellation before activation, and retained actor generation/route.
Native song animation/HUD, lethal expiry and active-spell interruption remain
unvalidated; no emulator was operated in this research lane.

### Oversoul static object distinction

Bounded follow-up separated damageable Oversoul candidate f8b8a075:4:3 from
skybox:4:2. The attack entity8108e38b includes damage8108e461 with2500 vitality,
section`meteor_damage`, unfiltered scale1, and response`delete` leading to
80802375 plus entity8108e506. It includes an808025e3 device and80800610 event
component. This makes a damageable object (not a squad) the useful native probe.
Activation/deactivation polarity, death feedback and attack expiry remain open.
The nearby holder`ho_meteor_impact` binds8108e36e, but its lethal role is not
proven. Common hard-wipe controller24c67333:34:1 is available; existing evidence
only establishes its post-death reset countdown, not living-player damage.
Small typed evidence and source hashes are retained in
`captures/ps3/analysis/20261007-encounter-workflow/oversoul-object-bindings.json`.

## Bridge sparse Wizard defeat: general delta correction

Epoch8 controller combat killed all infantry and both Wizards (44 total kills,
five deaths), but left Wizard37 did not earn its defeat. Native PINE showed the
actor gone; C06 seq6 had field3=1/state1, seq19 had sparse state3, and seq32
explicit count0/state2. The shared helper required positive count and state3
in the same packet. It now uses the retained count when its policy tracks all
count deltas. No encounter-specific kill counter or fallback was added.

Three actual packets are preserved in
`captures/rpcs3/analysis/20261007-crota-review/wizard-sparse-population.json`;
a regression decodes them through the real BAP adapter and checks no early
advance and the earned transition to Ogres. Review of the old Devil's Lair G
fixture confirmed its terminal reports omitted count, so the retained-positive
guard still rejects them. Removed the invented startup-count negative with an
explicit terminal zero, and J's internal-active assertion; J still verifies
exactly-once final stage timing across reopen. Existing negative tests preserve
epoch/sequence/reset/populated-unload boundaries. The live trial is now waiting
on a candidate containing this fix; it has not dynamically spawned Ogres yet.

### Common hard-wipe native consumer follow-up

The parent supplied a read-only live ECS layout for config8108eb34,
class80800680. Its authority is inline at component+108. This identified native
getters00c07ce0/+108,00c07ce8/+109,00c07c54/+10a and timer query00c07c60/+10c.
00c07bdc initializes that authority and00c07c04 copies its32 decoded bytes.
00391574/00391980 resolve family34 using00155cb4 and combine those booleans
with current/controller slice identity.00392820 constructs countdown presentation;
00392930 copies predicates into a broader activity-status structure. No damage
or living-player kill invocation was established. Consequently no lethal Council
expiry was implemented from the post-death countdown assumption.

Meteor modifier8108e42f and Bridge modifier8108e3d3 share1192-byte80802698
structure, but differ in control bytes, section selectors and expression constants.
FNV recovery identifies`strength`, `time_remaining`, `meteor_damage`, `bridge_wipe`.
The5/15 float4 expression constants are not established damage magnitudes.
Current evidence is appended to the Council/Oversoul binding JSON artifacts.

### Focused Bridge-entry validation fixture

To avoid repeating the already exercised entrance/Abyss for the sparse Wizard
fix, built a disposable Go overlay that starts a fresh raid at Bridge entry.
The exact overlay diff is retained in
`captures/rpcs3/analysis/20261007-crota-review/bridge-entry-fixture.patch`.
It changes initial insertion/lifetime and initial script phase only; combat,
counts, timers and later encounter logic use the current production sources.
Linux binary SHA256 is
`0d40e4248e2d25c71189d0487b2c00838fa36bc2416d815f910c5e11b6fc4535`.
This cannot establish Director checkpoint persistence or an unmodified complete
raid launch. No production development flag was added. The previous trial DB
and trace were preserved before restart on the owned a3950x containers.

Full Go validation passed with `go test -p 1 ./...`. The earlier parallel run
exhausted local link scratch space; serial execution completed all packages.

### October 7 addendum: object sensed-header producer

Read-only inspection of the fresh Crota global and Bridge `808007dd` objects
located native object authority consumer `002151d0`, placement selector
`002148a0`, and sensed producer `0021546c`. The sensed block starts at runtime
component +0x1f0: generation, entity presence, selected placement, and two used
placement words. Controller entity handles occupy +0x2e0/+0x2e4. Parent-supplied
live singleton lookup resolved `0012e7dc` through vtable slot +0xa4 to
`002fbd28` and the entity-index bitset test `004319b8`. This does not yet prove
combat destruction; no Oversoul completion hook was added. A typed accessor
retains historical capture field names while exposing the proved semantics.
The durable summary extends the Oversoul binding artifact. ELF provenance
remains `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
headless analysis was read-only and no executable patch was produced.

### Bridge fixture: second population-completion counterexample

The fresh instance `crotas-end-34231e40eaafe157b81cf5ed17f67a1d` loaded Current32
at Bridge entry. Guarded measured near-plate/far-bank hops and ordinary movement
started defense. Actual Striker controller attacks cleared fourteen infantry
and both Wizards, with sixteen kills and zero deaths. Player vitality/super
assists were enabled; no enemy or mission state was written.

Left Wizard37 cleared normally with the sparse-count fix. Right Wizard44
reported positive population at seq20 and explicit zero at seq34, but field7
remained wire1 for its entire lifetime. Native membership is empty and combat
incident frame1078 records its kill. The nested80804252 field10 changed its
single signed counter from0 to1 at frame1081. The encounter correctly remained
blocked under the existing conservative completion rule; Ogres have not spawned.
Do not interpret this as validation of the complete defense.

Preserved the complete right-Wizard record series plus its combat incident in
`captures/rpcs3/analysis/20261007-crota-review/wizard-kill-without-state-transition.json`.
Typed combat prefixes identify both Wizards with the same type hash04cea092,
not a unique scoped squad; correlating kills by type/coordinates would be an
unjustified fallback. Native sensed-producer RE is in progress instead.

### October 7 addendum: squad alert/depletion semantics

The native object investigation led to squad producer `0020d668` and resolved
why the live right Bridge Wizard could die without the old required wire-state
transition. Field 7 reflects aggregate actor alert state, with sticky prior
alert and hysteresis, rather than population lifecycle. Its native offset is
+0x19, not +0x38. The optional `80804252` vector is consumed spawn quota:
`0020c218` computes remaining demand from quota minus consumption minus
attached actors; `0020d7e8` accounts for retirement by template. Failed spawn
results also consume quota. Generation replacement resets the counters.

Added typed `SquadState()` access, a compact native-right-Wizard fixture, and
behavioral tests preserving absent-vs-zero deltas, unalerted depletion, and
malformed-vector rejection. Focused tests pass. The existing Guardian,
Devil's Lair and mixed-sense decoder tests also pass; `git diff --check` passed.
No raid script or encounter adapter was changed in this lane. Native cleanup
has a low-two-entity-flags distinction for whether retirement consumes quota,
but the flags' stream/unload meaning remains unresolved and is documented,
not guessed. Durable native evidence is in the new squad quota semantics
artifact. Read-only ELF provenance remains the capture CA patch manifest
referenced above.

### October 7 addendum: quota cleanup limits and helper review

Resolved the low two entity flags previously left unknown: `0013ed38`
initializes the entity with flag1, `001f97d4` changes it to flag2 during component
activation, and `0013eff8` clears flag2 after construction. They do not represent
streaming. The retirement exclusion therefore protects incomplete construction,
not arbitrary distance unloads. Native `0020ca24` explicitly detaches excess
actors before deleting their entities when server demand falls, and generation
teardown detaches ownership before delayed component disposal. Those concrete
paths avoid consumption against the old squad. A complete ordinary distance
streaming trace remains outstanding; generic attached-actor disposal can still
consume quota without combat.

Reviewed the new `squad_population.go` adapter and `observeQuotaClear` helper
without editing them. No concrete replay/generation defect was found in their
current Crota call sites. Their contract requires a new generation for each
replacement cohort, as the existing population helpers publish. The completion
latch intentionally cannot credit a second cohort under the same generation.

### October 7 addendum: quota-based raid completion candidate

Crota squad depletion now pairs the native acknowledged generation, sparse
member count and per-template consumption vector with the server's current
quota. It requires an observed positive population followed by zero population
and exhausted quotas in that generation; duplicates latch once. AI alertness is
no longer used as death evidence. Combat incidents still supply kill statistics.
The captured alerted left Wizard and never-alerted right Wizard both advance
the actual adapter and raid script to Ogres offline. Additional behavioral
coverage checks partial quotas, omitted fields, persisted observations,
duplicate depletion and stale/replacement generations.

The full `go test ./...` repeat passed. A previous simultaneous cross-build/run
hit the existing 100ms JavaScript budget in a Devil's Lair test; its focused
repeat and the complete serial run passed. This does not alter that budget.

The new Linux Bridge-entry fixture binary is SHA256
`812d2b6472d05bbbb03a444748ca70ae1244a345f98cdcc05109fa947127cc56`.
Its exact source overlay is
`captures/rpcs3/analysis/20261007-crota-review/bridge-entry-quota-fixture.patch`.
The fixture only selects initial Bridge scene/insertion; encounter inputs,
combat, sensor feedback and progression use the candidate implementation.
It is a targeted encounter trial, not proof of production entrance progression
or durable checkpoint resume. Server traces and SQLite from the previous
fixture were preserved before deployment. An in-process sign-in after the
server restart returned 401, consistent with the old RPCN ticket; RPCS3 was
restarted to obtain fresh authentication. No authentication bypass was added.

### Director checkpoint contract and descriptor naming

Read-only Ghidra on `.d1/ps3-capture/EBOOT.1.24.elf`, provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`,
corrected the old00c3d61c interpretation:00c3d614 is a bool,00c3d6fc outputs
the last enabled checkpoint ordinal. Traced Director publishers, desired/current
goal setters, checkpoint-history update00c3d7d4, protobuf selection descriptors,
and alternate native host request808009c5. Preserved the bounded findings in
`captures/ps3/analysis/20261007-encounter-workflow/director-checkpoint-contract.json`.
Renamed ActivityDescriptor.Unknown04 to CheckpointOrdinal; serialization and
default-1 are unchanged. Focused GlobalActivity/ActivityGlobal/CrotasEnd tests
pass. No durable checkpoint store was added: ordinary launch transport still
does not expose the recovered host-request path, so history-only resume would
ignore the Director fresh-start choice. No emulator control or game-memory
writes were performed in this research lane.

### Filtered squad member count and quota completion correction

Native0021c20c compares the actor AI-reference+124 with owner component+1d4;
it is not a vitality or pending-spawn test. Producer0020d668 uses iterator
mask0x0f, accepting all iterator actor-state categories before that predicate.
Renamed the typed field to ReferenceMatchedMemberCount and removed the old
positive-witness/explicit-zero requirement from MissionCommon.observeQuotaClear.
Cohort completion now requires current acknowledged authority generation and
exhaustion of every demanded template, with the existing sequence, scene,
observer and completion-latch guards. Failed placements count as native quota
exhaustion but do not award combat statistics.

The supervised live trial independently confirmed the old gate's softlock:
left Thrall33 exhausted quota3 after actual assisted controller combat without
a positive field3 report. Preserved raw C06 frames563,918,1027 in
`captures/rpcs3/analysis/20261007-crota-review/thrall-quota-without-filtered-count.json`.
The existing alerted/unalerted Wizard fixtures and this Thrall fixture all
advance their proper defense wave under the corrected policy. Focused Crota,
SquadQuota and activity-descriptor tests pass. Behavioral regressions cover
partial quotas, duplicate exhaustion, stale/missing generation acknowledgment,
sparse reports, reopening, failed placement, nonzero filtered counts, and no
kill-stat credit from quota exhaustion. The distance trial ended in native
death/checkpoint reset while away and remains inconclusive for streaming
retirement; no false wave credit was reported before that death.

### October 7 addendum: corrected quota candidate deployment

The earlier quota fixture's second Bridge attempt produced 14 real kills and
exhausted all six infantry quotas. Its left Thrall group remained uncleared
solely because filtered field3 never supplied the required witness. The trial
then returned to orbit normally. The server SQLite and traces were preserved
before replacement; no completion counters were edited.

The corrected candidate is SHA256
`87783c8f5ed461ac67f9b5e8a0737871b1f132de4b7a588535b8badfb2e7449c`,
with the exact Bridge-entry overlay in
`captures/rpcs3/analysis/20261007-crota-review/bridge-entry-quota-filter-fixture.patch`.
`go test ./...` passed after this correction. Live validation is continuing on
the same custom RPCS3/ELF setup with a fresh process and normal authentication.

### 2026-10-07 — Narrowed Director transport gates

Read-only native follow-up ruled out two misleading leads. `002b92dc` copies
only the resolved activity index into investment UI state and calls `0046f360`
for eligibility; it does not publish checkpoint choice. `00913450` preserves
the complete desired-activity value, then marks authoritative/requested goal
data dirty via `009146cc`/`009147c4`. The sole direct kind8 caller, `0033944c`,
is gated by session states6–9, host availability and selected-account
readiness, not checkpoint ordinal. No resume-only kind8 behavior is proved.
Further admission work is deferred to a clearly labeled disposable Resume
versus Restart UI differential; do not infer ordinary transport from the
checkpoint history alone. Durable summary: `captures/ps3/analysis/20261007-encounter-workflow/director-checkpoint-contract.json`.

### October 7 addendum: original retail policy cross-check

Rechecked the January 2015 Bungie player guide
https://www.bungie.net/en/Forums/Post/91730331 and the original Prima guide
https://primagames.com/news/destiny-crotas-end-raid-walkthrough-cheese-rewards.
These describe roughly ten seconds to destroy an Oversoul summoned by a
player death. The Bungie guide also describes an eight-second silence before
the starting barrier opens, the movement cycle beginning after doorway exit,
and enrage beginning at crystal activation. These are useful policy checks
against the current candidate's five-second summon and combat-start clocks;
they are not yet validated native timing values. The guide describes Ogres
after two swords or roughly three minutes, so the current position-only Ogre
schedule needs checking against actual sword-cycle behavior. Keep these
original-raid references separate from Destiny 2 and Age of Triumph mechanics.

### 2026-10-07 — Oversoul native damage lifecycle and response actions

Read-only native analysis resolved the former unknown object presence filter:
`004319b8` reads damage-death bitset `01acd374`; `0043e020` writes it. Damage
death entry `0043b620` sets the bit, replicated damage state `0043c698` mirrors
it, and component teardown/entity initialization clear it. The family4
accessor is now `HasLiveEntity`, requiring valid/non-removed entity plus clear
damage-death bit. False still combines removal with death; no standalone
kill notification or new raid completion rule was added.

Parent-operated, guarded read-only class resolution on RPCS3 PID148549 mapped
80802375 to descriptor01138d20 / cached handle01bd9188 and80802461 to
0110f860 /01bd9158. Native00442468 proves action2375 bit0 requests damage
death;00447678 consumes the flag and enters0043b620. Oversoul uses byte01.
Native00446980 dispatches2461 to0043ae6c: entity+4, retained child slot+8,
and attribution selector+0c. Oversoul requests8108e506,slot0,attributed to
the damaged entity. Its event component8108e57f references effect8108e6de.
This separates native lethal-state transition from attached visual effects.

The entity expression component8108e45d exposes FNV1 dictionary matches
`timer_active`, `timer_paused`, `timer_seconds`, `timer_value`, `alive` and
`rotation_rate`; names alone do not establish a timer command or wipe effect.
Durable native addresses, field meanings, package hashes and limits are in
`captures/ps3/analysis/20261007-encounter-workflow/oversoul-object-bindings.json`.
The analyzed ELF/provenance is the same1.24 build and
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### October 7 addendum: corrected quota handling clears all far-bank waves

The corrected candidate87783c8f completed infantry14, Wizards2 and Ogres2
through actual controller attacks. Persisted revision619 has18 kills,0 deaths,
phaseHall and sceneEpoch4. Terminal Ogre53 sequence64 consumed its sole
spawn quota and delivered all eight resulting publications. The prior
Wizard/Thrall alertness and filtered-count deadlocks did not recur. Compact
state and terminal-event evidence:
`captures/rpcs3/analysis/20261007-crota-review/bridge-quota-wave-acceptance.json`.

This used the recorded Bridge-entry build overlay, guarded player travel,
player vitality refresh and super refill. No enemy health, sensed state or
completion counters were written. Pillar/totem geometry blocked two direct
walks between Ogres; the measured southern courtyard landing plus ordinary
movement reached the second Ogre. These checks establish far-bank wave
progression, not a full entrance-to-completion run or durable checkpoint load.
Physical exit and Hall validation continues in the same live process.

### October 7 addendum: authored meteor and Council player-damage paths

Read-only package analysis separates cast presentation, status modifiers and
actual damage. Finale `ho_meteor_impact` (cbf226c5:24:40) attaches entity
8108e36e. Its event 8108e430 action0, schema80802402, references 8108e4a1.
The registered package metadata 80aac3a2 names this resource's class
`object_bs.damage.damage_impulse.c_damage_impulse_definition`. Its damage
scalar is1, scalar-modifier list empty, and damage description starts with
500.0/500.0. Event trigger0 also contains4.0/4.0 timing values whose exact
meaning remains unresolved. This is the appropriate authored source for a
native meteor lethal-effect trial, not evidence of immediate damage or an
already-validated10-second expiry.

Council spell81096235 has a second binding beyond enrage_cast presentation.
The dark_procession row at248 binds entity81096268 through80802a99 at2b0.
Event81096353 invokes pattern8109639a, which selects players and attaches
810963eb. Its stacking component81096421 identifies `wipe_damage`; event
81096422 contains80802402 action `void_blast` using damage impulse81096440.
That impulse has400.0/400.0 description values. The sibling root spell uses
pattern81096399, including a `raid_damage` attached-effect predicate, and is
not interchangeable with the dark_procession branch. Native cast timing,
secondary-binding invocation and interruption remain acceptance requirements.
The existing named temper may already execute the full damaging sequence;
adding a second server-driven hit before observing that path risks duplication.

The 1.24 ELF class-method registry initializer00971454 fills12-byte records at
018bfe14: class handle, static method-array pointer, count. This recovered
composed modifier interfaces even when class metadata did not directly expose
their implementations. 8080255d performs named-effect stacking/removal checks;
8080278d and80802a75 resolve to CE84xx/CE87xx property/presentation code. These
are not, by themselves, a lethal operation. Parent-authorized bounded PINE
reads guarded PID148549, executable UUID, registry and class-slot indirection;
no emulator controls, writes, configuration or process changes were performed
in this research lane.

Compact derived paths and source hashes are preserved in
`captures/ps3/analysis/20261007-encounter-workflow/oversoul-object-bindings.json`
and `captures/ps3/analysis/20261007-encounter-workflow/council-song-bindings.json`.
ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### October 7 addendum: Hall entry and first Shrieker

Ordinary movement through the opened Bridge exit reached the measured Hall
approach in `tools/input_examples/routes/crotas_end_hall_approach.json`. The
player crossed the mapped entry volume at approximately(-648.52,687.23,
-1134.47), starting the Hall and instantiating both authored Shriekers.
The chest access deadline expired during exploration without interrupting
combat progression.

The first Shrieker (d60047f1:1:6,entity8108eb9a) accepted real gunfire and
was destroyed. Its sequence20 exhausted quota1 and opened script side0.
The camera-only aiming helper correctly stopped on target lifecycle change.
No enemy damage data was written. Read-only comparisons of damage component
8108eba3 found changing values at+4b0/+504; the player-assist pool offsets
are insufficient to interpret this NPC's complete damage state. Package
base vitality500 and default section scales1 have no conditional damage
filters. The raw NPC reads stay ignored, since no general field meaning was
established. Physical passage at the first barrier still needs confirmation;
do not equate its acknowledged open command with collision release.

Static graph tooling now decodes proven damage response2375's force-death
bit and2461's retained child/attribution fields, while preserving unknown
bits/first word. The independent Oversoul package fixture checks death and
child-effect separation. All22 focused graph/map-approach/route tests pass.

### October 7 addendum: Hall/Council shield position polarity

The first Hall Shrieker's accepted defeat did not release the physical
barrier. Ordinary movement stopped at its authored position, and gunfire
through it did not damage the second Shrieker. Read-only native inspection
found both the invisible controller and physical device fully settled at
position1, ruling out missing publication or unfinished interpolation.

Package bindings and native005bade8 establish that device810b107d selects
`vis/position_on` above0.45; Hall collision810b0869 and Council collision
8108e481/485 bind that state. The shared shield commands now use position1
for closed and0 for open. Ordinary Bridge/chest door targets are unchanged.
Hall retry's regression now checks both retained earned passage and restored
Shrieker collision gates. Focused Hall/Council tests passed.

A disposable Hall-entry overlay skips earlier encounters solely to test this
fix. Its exact source changes are preserved in
`captures/rpcs3/analysis/20261007-crota-review/hall-entry-fixture.patch`.
No enemy state or completion counters are injected. Physical acceptance is
pending in the restarted custom RPCS3 client; no raid completion is claimed.

### October 7 addendum: Hall/Council authored shield polarity

Re-extracted the registered destination tables and joined the Hall's logical
controller aliases to physical shield template810b0712. Unlike ordinary doors,
its shared device810b107d selects `vis/position_on` when position exceeds0.45;
the collision definition conditions on that selector. Council side/window
entities share the same device. Native005bb07c/005bade8 establish threshold
and selector direction. Read-only PID148549/UUID/resource-guarded inspection
confirmed the first physical Hall barrier had settled current/target1/1 after
the genuine Shrieker kill, matching the acknowledged logical command, while
ordinary walking remained blocked. No memory/control writes were performed
by this research lane. This supports position0 for shield removal and
position1 for restoration; ordinary Bridge/chest doors are separate.

Preserved compact proof in
`captures/ps3/analysis/20261007-encounter-workflow/shield-device-polarity.json`.
The final physics selector matcher was not separately decompiled. Corrected
walk/bullet acceptance remains the next native check; no success is claimed
from package inference alone. All reads completed before the supervising
agent restarted the client for that trial. ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### October 7 addendum: shield crossing geometry and Oversoul timer authority

Extracted Hall collision810b0980 as a Havok convex shape: localY spans
[-0.268015,0.591067], while localX spans approximately[-7.30516,6.58174].
Combined with the first placement quaternion, its world normal is
(+0.610663,-0.791888,0). Earlier west/south movement was a tangent slide; it
did not cross the shield plane. The supervising agent subsequently confirmed
both actual Shrieker kills and ordinary movement through both barrier planes
with position0. This is stronger evidence than comparing one world axis.

Recovered the Oversoul timer component816ba419 and its native interface
8080215b. Guarded read-only class/interface metadata queries on PID181511
identified table0136e150; read-only Ghidra established dynamic object argument
808027e9 and the shared80800ab3 timer-core meanings. It uses scene clock ticks,
ceil advancement, elapsed clamps and sampled remaining time. Inputs flow into
expression8108e45d/event8108e466, rather than a guessed actor hash command.
Preserved exact fields/functions and remaining delay/cancellation limits in
`captures/ps3/analysis/20261007-encounter-workflow/oversoul-object-bindings.json`.
No emulator controls or production source edits were made by this lane.

### October 7 addendum: corrected Hall gates pass native acceptance

Hall fixture server6085158d93be04781285b4c414d19187402a0f82b73153713a630ce4bcecc895
ran against custom RPCS3 PID181511, normal raid, same signed-manifest client.
Both Shriekers were destroyed by controller gunfire. The camera helper stopped
on their real lifecycle change; accepted quotas were side0 sequence10 and
side1 sequence11, current generation1. Eight ordinary enemies were credited;
no Shrieker kill statistic is inferred from quota. Player health/super and
camera/travel assistance were used; enemy state was not written.

Before the first kill, attempted movement remained on the near side of the
map's collision plane. Its decoded Havok shape is thin along localY, so a
west/south displacement was a tangent slide, not passage. After the kill,
ordinary movement crossed the slab and continued through the hallway. The
second kill allowed ordinary travel beyond its barrier to(-721.76,749.78,
-1126.13). Crossing the exit at(-722.846,769.228,-1124.854) advanced to Council,
revision58/epoch5, with both defeats retained and the optional chest expired.
Missing the optional chest therefore did not block the mandatory exit.

The Hall fixture intentionally skips prior combat and initially retained a
closed Bridge exit. A guarded hop used the earlier measured Hall entry feet;
this does not establish a fresh entrance-to-Hall pass. Compact native feedback,
walk coordinates and retained state are in
`captures/rpcs3/analysis/20261007-crota-review/hall-shield-acceptance.json`.
The measured exit route is
`tools/input_examples/routes/crotas_end_hall_exit.json`.
Full `go test ./...` and `git diff --check` passed after the polarity fix.

### October 7 addendum: meteor event delay and native damage dispatch

Followed timer/event callbacks into the native event scheduler. Packed child
kind2 selects one-shot actions, rather than sustained actions. This distinction
resolved the meteor schedule: parent trigger0 has no delay and4-second active
lifetime; damage action0 has1-second initial delay and.25-second lifetime.
001eebb8/001eea30 schedule it;001ee7b0 dispatches type24 through01a21750. A
guarded PID181511 read resolved that callback to00451260, which builds and
submits actual native damage through0043e220/004320d0 using impulse8108e4a1.
The4 and.25 values are not additional pre-hit waits. The timer/object argument
and damage source are now structurally grounded; player attachment, lethal
acceptance and already-queued cancellation remain live checks. No production
source changes or emulator controls were made by this research lane.

### October 7 addendum: native Council Liturgy kills and retries

After dropping through the Hall pit, ordinary eastward movement reached the
Council start volume at(-685.469,784.895,-1146.591). The script requested its
initial population and song deadline1791416499196. The player retreated to the
entry corridor; both assistance loops had expired, and the original receipt
restored normal limits65/65/85/85 before the song.

The native client displayed Liturgy of Ruin counting down, then Guardian Down
attributed explicitly to Ir Yût, the Deathsinger / Liturgy of Ruin. The server
recorded death1, interrupted the encounter, and automatically prepared epoch6.
No second server damage operation was necessary. Slow RPCS3 simulation made the
native countdown last more than30 wall-clock seconds. Compact observations,
normal limits, screenshots and post-retry state are preserved in
`captures/rpcs3/analysis/20261007-crota-review/council-liturgy-acceptance.json`.

Retry exposed a remaining issue: the default Current32 spawn is near Bridge
entrance(-689.09,479.35,-1135.52), not Council. The scene/progression reset works,
but encounter-specific checkpoint spawn selection still needs implementation.
The next trial uses measured Council approach coordinates to test the fight;
that assistance must not be reported as validating checkpoint spawn placement.

Shared80800ab3 timer fields now use the recovered minimum/maximum elapsed,
sampled elapsed/remaining, and sample-clock names. The new typed808027e9 object
timer serializes that shared core without the activity-controller suffix. The
suffix-exclusion invariant and focused BAP/game tests pass; broader validation
will run after the pending Oversoul integration.


### Oversoul generated lifecycle and deadline retention

Implemented the native attack object and meteor holder in typed BAP projection,
plus Finale policy for personal-stream deaths and continuous enrage pressure.
A current generation's observed live→missing transition cancels only an active,
owned attack and grants no combat credit. Reconnect discards the old observer's
witness; solo interruption, preparation and completion clear the attack. Expiry
attaches the real `ho_meteor_impact` holder; no fabricated player-death event or
Bridge totem substitution was introduced.

Added optional validated `DeadlineUnixMilli` to durable `encounter.activate`
commands. Object timer publication binds the final reserved scene tick and
computes elapsed/remaining against that immutable deadline. Delayed or expired
outbox starts cannot regain ten seconds, and replacement-stage rebuilds use the
same deadline. Existing commands omit the field. Behavioral coverage includes
transactional invalid-deadline rejection, delayed delivery after state changes,
stale generations, missing initial objects, observer replacement, expired attacks,
solo retry and enrage replacement. Native damage/shootability and the exact
retail doorway trigger remain targeted validation gaps, not claimed passes.

### Council actor allocation review and isolated entry trial

The second Council combat attempt returned to orbit through the gameplay idle
watchdog. Walking and assisted travel alone did not keep that trial active; it
is not counted as a combat pass. Future trials include actual attacks and
ordinary digital actions during traversal.

Read-only Ghidra analysis of00256e30/00256d04/00255fa8 established that actor
Enabled is an allocation demand. Preparation's song-stop command used true,
allowing an independent boss allocation before the opening squad. Replaced
that command with explicit boss retirement, including disabled authority and
cleared temper; song activation retains the live generation and route. Two
valid Ir Yut allocations had been observed after retry, but neither that list
nor this static finding proves both were alive simultaneously. Durable native
evidence: captures/ps3/analysis/20261007-encounter-workflow/actor-enable-allocation.json.

A Council-entry overlay now starts the untouched encounter logic in phase5
and bubble32; it does not seed kills or completion. Exact trial modifications:
captures/rpcs3/analysis/20261007-crota-review/council-entry-fixture.patch.
The first rebuild ran out of local disk during linking; superseded ignored
trial binaries with preserved remote copies were removed. Rebuild and focused
Council game/BAP tests then passed.


#### October7: native phase-specific checkpoint spawn selection

Council's accepted Liturgy death/retry exposed the shared Lens map's default
Bridge spawn. Read-only Ghidra recovered00c0849c→003a9718: family16 authority
+4c8/+4cc select a slice and named spawn group, then native point safety ranking
remains responsible for placement. A guarded PID203300 read of0014dce4's
manager+110c confirmed Current32, rather than map ordinal4. No guest writes or
controller actions were performed in this investigation.

Registered map argument808003de led to810b0724's45 native point rows. Its
`default` point exactly matches the observed bad retry. Added optional generic
checkpoint group policy and phase projection for Hall/Council/Finale. The lower
Council approach group73253222 is retained by its authored hash: no dictionary
name was recovered, and choosing it is explicitly reconstructed spatial policy.
Initial/resume wire tests and the independent decoder fixture pass; dynamic
safe landing remains pending. Durable evidence:
`captures/ps3/analysis/20261007-encounter-workflow/crota-spawn-points.json`.


#### October7: Council fixed-actor population and completion boundary

Further native binding analysis explained the second Ir Yût allocation after
song start. The authored actor37 is a distinct family2 allocator; its parent
squad reference does not make it adopt a dynamically demanded squad36 actor.
Changed opening to enable/restart actor37 and route squad36 with zero dynamic
demand, extracting the shared helper from the already validated Sepiks path.
Focused Council and independent native Walker/Sepiks fixture tests pass.
The root built candidate1d3cc669e222661b3eb46c91c43de2da11ec34e436ce3e55941c612f1a333a39
for native single-boss and named checkpoint testing.

The previous squad quota cannot prove this fixed actor's death. Native sensed
field10 is set for allocation failure and generic cleanup as well as combat
retirement; field1 persists after unbinding. Field8 also synthesizes zero for
a retired allocation. No standalone boss completion inference was installed.
Actual boss-kill feedback remains the next validation/RE gate. Combat archetype
04cea092 resolves to major_wizard_a and appears in Ir Yût's AI interface8109624e
as well as the side Wizards; it cannot uniquely identify her. Full native
evidence is summarized in actor-enable-allocation.json under the durable
20261007 encounter-workflow analysis directory.

#### Spawn-group name follow-up

The previously unresolved73253222 group has the exact FNV1 preimage
`lens_council_spawn1`, recovered from a bounded grammar using the adjacent
`hall_spawn1` and `lens_finale_spawn` names. Updated code and current notes;
the earlier unknown-name record above is retained as history. The fixed-actor
trial candidate was built immediately before this text-only semantic recovery;
its numeric selector is identical. Candidate SHA256:
1d3cc669e222661b3eb46c91c43de2da11ec34e436ce3e55941c612f1a333a39.


The fixed-actor candidate subsequently instantiated one Ir Yût unit, owner
1107002126, matching actor37 generation1. A guarded read-only getter probe
resolved descriptor01856e30→003b45b0 and definition81096244/root43c with the
empty override811c9dc5 at+268. This establishes normalized body vitality for
her field8 specifically; it does not make a retired-zero report a kill. The
first60-second watch retained the same bound owner, body/shield1.0, retired0
and native damage-dead=false throughout239 samples. The exact getter record
is durable at captures/rpcs3/analysis/20261007-crota-review/ir-yut-vitality-getter.json.

### Fixed-actor Council trial: native checkpoint selection and actor binding

The candidate SHA256 `1d3cc669e222661b3eb46c91c43de2da11ec34e436ce3e55941c612f1a333a39`
used the Council-entry fixture and fixed Ir Yût allocation. Initial arrival
and automatic retry after an actual Liturgy death both selected the authored
`lens_council_spawn1` group, at approximately(-727.042,785.496,-1146.810),
before teleports or assistance in each player lifetime. See
`captures/rpcs3/analysis/20261007-crota-review/council-native-checkpoint-spawn.json`.
The first combat attempt recorded3 real kills and1 player death; it did not
clear either side gate. Player health scaling/refresh and super refill were
enabled during combat and stopped safely on player death.

A guarded read-only live probe confirmed a single bound Ir Yût actor37,
generation1, with ordinary normalized native body/shield vitality. See
`captures/rpcs3/analysis/20261007-crota-review/ir-yut-vitality-getter.json`.
Her Liturgy also activated from this fixed allocation. This is not evidence
of safe boss-death attribution: native cleanup can synthesize zero vitality.
The first checkpoint reset returned an unbound, default-generation sensor,
not an accepted boss defeat. Boss kill and side-gate acceptance remain pending.

The focused full BAP/game test packages passed on this candidate source;
`git diff --check` passed. The Council spawn constant was subsequently renamed
from the recovered numeric hash to its exact authored name without changing
its value. Upper Council landing routes were measured by ordinary travel,
then documented for repeat trials; they stop before the boss-room barriers.


A subsequent30-second read-only sample after the actual Liturgy player death
and checkpoint retry found actor37 unbound at generation0, retired0 and
body/shield1.0 throughout. This observed reset does not resemble an enabled
generation's retired-zero report. Compact changes/counts from the three
watches are durable in ir-yut-fixed-actor-lifecycle.json beside the getter
artifact. No boss kill or distance-retirement result was inferred.

A further static lifetime boundary was recovered:00258dd4 gates on the active
manager identity/current slice, restores every family2 controller through
002582ac, then re-adopts entities with family2 provenance. The restore helper
can retain an initialized sensed block while clearing its bound handle; a
prior-positive witness cannot simply survive that native manager lifetime.
Paired00259258 clears bindings and sensed blocks. Registration uses the
013e6858 callback table; exact event meanings remain unresolved.


Bounded actor subtask handoff: the single-fixed-actor allocation and shared
zero-demand routing changes passed focused Council/Walker/Sepiks regressions;
root also reports the full BAP/game package tests passing on the candidate.
Native single-boss allocation and named Council checkpoint placement were
confirmed. No boss completion heuristic was installed: actual Ir Yût death
feedback and same-slice distance behavior still require verification. The delegated slot was released for root
to use the continuous visual driver after two attempts timed out without
side-Wizard kills. No controller actions, NPC
writes, mission-sensor writes or commits were performed by this RE lane.

## 2026-10-07 — Encounter loot and weekly receipt integration

Added owner-only earned Abyss/Bridge/Council/Finale reward hooks using existing
`ActivityAward`, `grantStacksTx` and investment projection. The packaged catalog
and original January/March 2015 encounter tables ground item eligibility; the
explicit preservation policy and omitted exotic/cosmetic/Crux/RNG details are in
`notes/crotas-end-rewards.md`. Hard-first uses two Hard-pool rolls and consumes
both Normal and Hard credits; Council shares its weekly credit across difficulty.

Added bounded generic weekly claim rows and durable command issue timestamps.
The claimed period belongs to earned completion, not delivery time. Locked-out
receipts are retained too. Full inventory uses a transaction savepoint to retain
loot and weekly credit in a pending delivery index without blocking progression;
normal inventory refresh/login/mutations retry the existing grant implementation.
No synthetic story flags, capture item keys or second grant path were introduced.

The Hall optional chest trigger still establishes only door preservation. No
chest reward is claimed from it, and no party-wide award support is asserted.
Focused behavioral tests pass for rollback/retry, concurrent claims/delivery,
character isolation, difficulty ordering, weekly boundary/stale replay, overflow
recovery, stable issue time across VM reopen, and failed BAP publication retry.
Full package validation is being recorded separately by the orchestrator. No
RPCS3 control or NPC/mission memory writes were performed for this reward lane.

Reward-lane final validation: `go test -p 1 ./v2/internal/db ./v2/internal/investment ./v2/internal/game ./v2/internal/bap` passed (SQLite backend); `git diff --check` passed. PostgreSQL and native reward presentation were not exercised by this lane.

### Council native kill and authored combatant identity

The continuous epoch10 trial on candidate
`1d3cc669e222661b3eb46c91c43de2da11ec34e436ce3e55941c612f1a333a39`
cleared both side Wizards and both Shriekers through actual controller attacks.
Ordinary movement crossed the opened right barrier after a short west sidestep
around a pillar. Player health scaling/refresh, guarded super refill, measured
route teleports and guarded camera aiming were enabled. No enemy-health or
mission-state writes were used.

Ir Yut actor37 owner771457047 lost body vitality from1 to0.53609 to0.07218;
the native damage-dead bit became true before unbinding. C06 then reported
retired1/body0 at the same generation1. The native kill report at frame6745
(serial1df5c9f7) identified `r1_s2_raid_moon0_major0` (7e1ba541), not the generic
side-Wizard identity. Its member name was `cell_1` (19c57e65). Package evidence
joins this candidate to Ir Yut entity8109621a through squad36 and fixed actor37.
Evidence: `captures/rpcs3/analysis/20261007-crota-review/ir-yut-native-death.json`,
`ir-yut-kill-feedback.jsonl` beside it, and
`captures/ps3/analysis/20261007-encounter-workflow/ir-yut-combatant-identity.json`.
The patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The old deployed server stayed in Council because fixed-actor kill input was
not wired. The source now recognizes the validated terminal combat report,
requires the admitted character/primary initialized slice32 and enabled authored
actor, and dispatches the boss kill only to the active, unlocked Council.
Retirement and empty routing squads cannot count as kills. Script tests now
use terminal combat input for the fixed boss, and independent native fixtures
cover real kill versus nearby Knights, C06 retirement, wrong identity/scene,
locked gates, interruption and repeated delivery. Focused tests passed.

The super helper now suspends an already-owned loop on finite out-of-range
energy samples, records the values, and retries within its original deadline;
it never writes that invalid sample, clamps values or changes ownership.
Initial invalid/non-finite states fail. The45 assist tests passed. This change
keeps transient sampling from silently ending later super refills.

Reward review found and fixed zero-power raid equipment and omitted weekly /
pending-reward tables in DB copying. Focused tests verify projected equipment
power and copied lockouts plus exactly-once deferred delivery. Retail exact
gear power remains unrecovered; the existing character-level grant convention
is documented in `notes/crotas-end-rewards.md`.

Next native candidate, built with the same documented starting-state-only
Council overlay, is SHA256
`520b25d5d0b3827d94fc574d3a831f7d1c5232457e23129aa7a3d7a9fafa2e16`.
It includes the combat identity handler and reward fixes. Native acceptance of
cleanup, loot delivery and the Finale transition is pending this candidate.

Current validation/work queue after native Ir Yut death (not a completion claim):

- [x] Recover the fixed boss's unique authored combat identity and wire its real kill.
- [x] Check native kill versus cleanup/nearby enemies and script retry/dedup behavior.
- [ ] Accept Council cleanup, reward presentation, and automatic Finale preparation in-game.
- [ ] Accept Finale summon, shield/sword gates, Swordbearer pickup, Chalice/Presence,
  movement/Ogre cycles, Oversoul destruction/impact and boss completion.
- [ ] Finish optional chest claim wiring and validate actual use plus weekly lockout.
- [ ] Resolve remaining hard-mode policy/native triggers, checkpoint choice/re-entry,
  fireteam reward/progression gaps, and final results/return flow.
- [ ] Review final source and run applicable full checks after remaining edits.

The candidate trial restarted the owned `a3950x` containers. Docker restart
removed the server's auxiliary STUN IPs; restoring172.29.107.11/.12 on its
network namespace allowed ordinary startup. The client requires
`QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms`, DISPLAY=:99,
`--rpcs3 /run/rpcs3`, and the existing signed-manifest ELF. The first attempt
without that Qt path exited before gameplay. RPCS3 PID264470 subsequently
booted normally; timed character/Director inputs required screen confirmation
and a bounded cursor correction at the lower-left Set Destination button.

Fresh activity `crotas-end-795f66739e58236c60017cc435992646` entered Council at
epoch5 with zero kills/deaths. Native arrival again selected
(-727.042175,785.496216,-1146.809570). The first route invocation rejected a
stale accumulated trace before movement. Restarting the trace follower from
the new server file admitted the same measured route. The continuous trial
uses the existing player-only assists and actual attacks; no completion or
sensor data was injected.

The fresh candidate accepted both side chains and the actual Ir Yut terminal
report, with zero player deaths. It entered cleanup and, at its durable
deadline, advanced to Finale epoch6. The Council weekly award persisted two
Radiant materials and one class item with the documented preservation power.
Ordinary movement from the right hall into the room activated summoning, then
combat. Native Crota entity8108e476 and Chalice8108e412 exist; Presence of Crota
appears in the HUD. Durable acceptance summary:
`captures/rpcs3/analysis/20261007-crota-review/council-completion-acceptance.json`.

This trial killed Ir Yut before song activation, so it proves pending-song
cancellation, not interruption of an already active spell. The previous native
kill occurred during Liturgy, but server completion was not yet wired then.
No party-wide rewards or native inventory presentation are claimed.

A real Finale blocker remains: the requested Swordbearer81096216 is absent.
Read-only entity enumeration, including otherwise unlisted flags while retaining
resource/owner validation, found none. Crota squad9 exists, but squad11 only
acknowledged generation1. Its requested objective4 selector2/row0 is structurally
correct; authored spawn eligibility is being checked. The ordinary route still
works and both BAP streams remain connected.


### 2026-10-08 UTC: Finale allocation and real checkpoint retry

In the Council-to-Finale continuation, squad11's live authority held the
requested count1, generation1, correct objective4 selector2/row0, wildcard
spawn filter811c9dc5, and allocation mode0. Its authored volume was registered
and matched package8108e354; this was not a missing authority update or an
incorrect AI selector. The volume geometry and ownership were read through
validated resource/sensor handles, without guest writes.

After the bounded vitality assistance expired, ordinary incoming damage killed
the player. The server reset Finale into epoch7 and the native client respawned
at the Crota crystal with the Defeat Crota objective. An assist attempted during
this transition refused to write because no playable camera was available.
New assistance was started after the new player lifetime was established.
Ordinary forward movement then activated the new attempt.

This retry natively spawned Swordbearer81096216, owner83591179. The prior run
had retained many Council acolytes/knights, whereas the retry had the expected
Finale populations. Native analysis identifies a cleanup defect: reducing squad
demand to zero in an authority update does not itself retire existing members;
the generation-reset path is required. Resource-budget starvation remains a
possible consequence, not yet an independently proven explanation of the
missing Swordbearer. The generic raid population retirement fix and its
Council-to-Finale validation are in progress.


### 2026-10-08 UTC: Sword, Ogre cycle and Chalice interaction

The epoch7 Swordbearer died to ordinary Striker attacks with bounded player
assistance. Squad11 reported consumed[1] for its current positive quota, the
server marked it defeated, and holding Square produced the native sword
pickup message and third-person relic view. Both Ogres later died to real
attacks; the second accepted defeat released Swordbearer generation2.
Timed enrage followed and produced an Oversoul live witness and impact state.
Player assistance was active, so this is not a lethal-effect acceptance test.
A later ordinary death reset Finale again into epoch8. Helpers stopped on the
player lifetime change.

The epoch8 interaction survey used Luna/fast/low in a fresh controller thread
for the same RPCS3 PID264470. The first harness invocation failed before creating
a thread or sending input because the optional steering file did not yet exist;
the corrected invocation ran normally. Starting from measured lower courtyard
floor near(-637,782,-1143), ordinary movement/jump revealed Take Chalice of
Light near(-629.54,781.77,-1142.98). Holding Square showed the pickup message
and Chalice of Light buff. Native healing remains unmeasured while the player
vitality assist is active. The upper boss-platform route is still being surveyed.

Static validation passed after the retirement and candidate-selection fixes:
`go test -p 1 ./v2/internal/bap ./v2/internal/game ./v2/internal/db ./v2/internal/investment`.
A refreshed Council-entry-only overlay builds candidate SHA256
`0c678ab2de8a8f5a459345c60c011ef570d30cb62faa0a231b298e4142d82202`.
It is not yet deployed. Production sources retain their ordinary entrance;
the overlay changes only the documented starting fixture.


### 2026-10-08 UTC: Measured upper-platform route and fixed Crota candidate

After epoch8 assistance expired, ordinary incoming damage caused a third death
and a real Finale checkpoint retry into epoch9. With the encounter waiting,
ordinary movement from the measured left Council entry followed the east
walkway, turned south around its corner, then southeast up the wide platform
ramp. It reached (-618.561401,795.871155,-1133.828003) without jumping.
`tools/input_examples/routes/crotas_end_finale_upper_platform.json` records
the grounded landing; guarded replay passed. This is a navigation result,
not a boss-damage or completion claim.

A new Council-entry validation build includes generation-based squad retirement,
Normal/Hard follow-up selection, optional chest handling, fixed Crota actor10,
the admitted terminal-kill path, guarded Hard low-health handling, and repeated
enrage Ogre cohorts. Build SHA256:
`1a9152c2b870e67cbcdd8f22f3f72a9cd97acfce68297b8f0d10952a1f478a9a`.
The starting-only Go overlay was refreshed from current source using the same
tracked Council-entry patch. BAP, game, DB and investment package tests pass.
Native actor binding, cleanup and terminal completion still require the new run.


### October 7 addendum: relic damage identity and early actor acknowledgement

The actual Swordbearer relic entity81096255 uses weapon810962a9. Its two
attack paths resolve through81096377/81096378, event components810963c9/ca,
and impulses810963e8/e9. Both descriptions contain category4 and property bits
9/67. Crota's body section accepts property67 at scale10 and defaults to0;
its shield section rejects67 and otherwise defaults to1. These are exact
authored matches, not a generic sword-category assumption. The new compact
evidence is `captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json`.
The original ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

Shield-depletion entity8108e5a8 includes immune damage component8108e671
and modifier8108e670. Its4.5 expression constant is still not a proven
kneel/recovery interval. Event effect8108e7ca is an80801b37 asset collection,
not an80800576 pattern. No new native Hard low-health ownership was established.
No enemy memory or encounter completion state was edited by this RE pass.

The live trial separately exposed an early-generation acknowledgement: actor10
sends generation during summoning, then sparse combat damage omits it. The
script now admits actor observations during summoning while retaining the
combat-only enrage gate. The behavioral regression covers early generation,
no pre-combat enrage, persisted-state reopening, sparse body damage, and
shield recovery. Focused Crota vitality/Oversoul tests passed with
`go test ./v2/internal/game -run 'Crota(EarlyActor|HardLow|Vitality|sOversoul)' -count=1 -timeout=90s`.


### 2026-10-08 UTC: Native Council cleanup and initial Crota damage acceptance

Candidate1a9152c2 under RPCS3 PID310510 accepted a real Ir Yût kill during
Deathsong at epoch5. Native body samples were1,.575694,.111784,0 before
actor retirement; the server accepted the terminal incident and canceled song
state. Cleanup removed the observed Council Acolytes/Cleaver/Boomer cohorts.
Finale epoch6 then spawned one fixed Crota and a Swordbearer without a wipe.
Compact evidence is in `captures/rpcs3/analysis/20261007-crota-review/council-active-song-kill.json`
and `captures/rpcs3/analysis/20261007-crota-review/council-retirement-acceptance.json`.
The starting fixture and ELF manifest are recorded in those artifacts.

Actual auto-rifle fire reduced Crota's shield to approximately.7364 with body1.
He recovered when fire stopped. The original ten-minute player assistance
expired and a Hallowed Ogre killed the player, causing a real Finale retry
into epoch7. A bounded supervisor now renews the existing assistance tools only
for the same validated process and owner; it suspends during unsupported camera
states and stops on owner change. No enemy vitality or mission state is written.
Crota's native binding persisted through flags9f020 and9d030; the existing
targeting lifecycle test now includes these observed variants and still rejects
unsupported flags. The six mission-target tests pass.


### October 7 addendum: native shield-zero and recovery-immunity consumers

The follow-up resolves the misleading `shield_depleted` name: response mode2
in0043926c accepts upward old<threshold<=new, with threshold0.01; modes0/1
are downward and1/3 are once-only. Native00443768's old/current-minus-damage
arguments independently establish the direction. The80802291 action creates
8108e5a8 on Crota; its Boolean chooses instigator attribution rather than the
attachment target.

The80802130 pair is signed priority/local section index. The shield collector
00444730 and sorter00106910/004498ac process priority99 before ordinary0.
The immune section's zero scale consumes remaining damage through0044cd08;
it does not transparently forward a zero-damage hit to Crota's body.

Parent's guarded registry read resolved808027b5 at018c0600 to0136a7b0,12
methods.004a2510 evaluates its4.5 constant, converts seconds to ticks, and
stores remaining ticks at interface+28.004a2628 counts down;004a2414 removes
an attached group through00141538(owner,group). Base entity deletion uses a
separate branch. Resolve this interface before sampling offsets; do not add
them to an unadjusted ECS root.

Crota event8108e4cb separately binds input0 to shield_vitality. Its kind6
trigger uses[-FLT_MAX,0], and001efa50 edge-fires when the input enters that
range. A sequential child waits4.5 seconds, executes impulse8108e520, then
pattern8108e5b5 attaches the immunity effect. These are two distinct native
4.5-second intervals. Impulse behavior80802976 and exact kneel/stand animation
frames remain unresolved; the authored750 is not claimed as damage/healing.
Actor shield telemetry aggregates attached kind1 sections, so compare the
original8108e4b8 values with temporary8108e671 and the lifetime instance.

Expanded durable evidence and sampling guidance are in
`captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json`;
current technique notes were corrected. This pass used read-only packages/ELF
and a parent-supplied registry observation; no emulator input or memory writes.


### 2026-10-08 UTC: Shield measurement and validation harness follow-up

Real shotgun hits reduced shield1→approximately.751→.502→.336, with body1.
A separate close-range Striker attack reduced shield to approximately.15; another
reached.10 after preceding ambient damage. Ordinary recovery followed when
attacks stopped. These are partial-shield measurements, not a kneel or terminal
kill claim. Compact native observations are preserved in
`captures/rpcs3/analysis/20261007-crota-review/crota-shield-damage.json`.

Crota's attack repeatedly displaced the player from the verified platform.
Camera-assisted firing correctly rejected the transient super/following camera;
subsequent trials use ordinary controller fire through that animation rather
than weakening camera ownership guards. The same-owner assistance supervisor
also failed safely when a renewed helper started during a non-first-person
transition. No enemy state was edited and these failures are not passes.
Epoch7's late death attacker64c53db9 is shared by multiple Crota-related
resources, so neither chronology nor the hash proves Oversoul lethality.

`crotas_end_finale_crystal_approach.json` records the native checkpoint arrival
(-704.057922,782.251038,-1134.218384), observed across real Finale retries.
Guarded replay passed at epoch9; ordinary north/east/south movement around the
crystal activated summoning. This avoids treating the crystal's own origin as
a navigable landing. The ELF and start fixture remain those recorded above.

Checks: `go test -p 1 ./...`, pinned staticcheck v0.8.1, formatting of every
existing tracked/untracked Go source, and diff whitespace review passed. The
initial offline Python suite lacked Pillow; using the workflow requirements
through uv passed all305 tests. The literal git-ls-files formatting command
reported expected absent paths for pre-existing staged-worktree deletions; the
subsequent formatting check included all existing intended Go sources.

### Native Crota shield restoration and death-attribution follow-up

Read-only package/Ghidra work plus the supervising agent's guarded native type
global read identified `80802976` as vitality restoration. Crota impulse
`8108e520` supplies body 0, shield 750. Native `0043f988 → 00444a00 →
00444850` applies the shield value through effective vitality scaling and a
section-maximum clamp, then dispatches ordinary old/new responses. This closes
the prior unknown at the end of the native 4.5-second zero-shield sequence;
visible kneel/stand animation boundaries remain unproven. No server timing
change was made from this finding.

The epoch7 player-death attacker value 1690647993 is `64c53db9`, shared by
Crota squad variants and multiple damage impulses, including Oversoul. The
hash and chronology do not establish which impulse killed the player. The
compact package offsets, hashes, scaling contract, and unresolved tail values
are preserved in
`captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json`.
ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### Director transport observability audit

Read the current fixed-actor BAP trace and full remote container log without
restarting or modifying the server. The retained trace contains 9,150 BAP
frames and two connections, no peer plaintext. The remote trace directory
contains only BAP JSONLs; no peer packet recording was found in the run
directory. The full debug snapshot contains 774 NAT keepalives and six SignOn
probes but no bdDTLS handshake/data events. This does not prove the native
client never published a local or differently addressed desired goal.

The offline peer survey now rejects input without `plaintext_hex` records
and reports coverage for mixed inputs. All six behavior tests pass. The
compact audit and exact next probes are in
`captures/ps3/analysis/20261007-encounter-workflow/director-live-transport-observability.json`.
No server, DB, emulator, admission, or checkpoint policy was changed.


### 2026-10-08 UTC: Fresh Finale-only loadout trial

The long Council/Finale session exhausted special/heavy ammo and repeated
close-range Crota knockback interrupted the attempted super/gun sequence.
The run was stopped; its server DB and traces were backed up before restarting.
A new starting-only overlay places a fresh activity at Finale's waiting phase,
with lifetime phase5 and its authored spawn. It includes the early-generation
observation fix from current source. Production sources retain the ordinary
entrance. Exact overlay differences:
`captures/rpcs3/analysis/20261007-crota-review/finale-entry-fixture.patch`.
Candidate SHA256: `d19094f2b3c2e871dcb2ae3e862866f7edaf9e9e0266ba8ab231abbed373b40b`.
The character's existing300-power loadout is unchanged. Fresh launch ammo
must be checked visually; a new session does not itself prove replenishment.
The same marker-free ELF manifest remains in use. This isolated encounter
fixture cannot be cited as an entrance-to-completion raid pass.

### Structured export of recovered vitality semantics

Extended the offline encounter graph exporter with `80802976` restoration
behavior, response threshold/direction/once-only mode, section kind, signed
shield priority, and2291 damage-instigator attribution. Reused the existing
bounded array/relative-pointer readers and unknown-field convention. Added
the untouched376-byte8108e520 package fixture and extended behavior assertions
against the existing independent boss definitions. All11 focused tests pass;
all nine available damage profiles and seven impulse definitions parse.

General composition of80802698 to its embedded808027b5 timer is not yet
structurally recovered. The proven timer consumer remains documented, but
its Crota-specific offsets were deliberately not promoted into a generic
exporter. No server files changed.

### Native ammo pickup identification and read-only observer

Recovered native ammo interface8080225b and its component list from
004c1280/004c1330/004c14c4/004c13e8/004c1838. Pickup amounts are fractions
applied through the equipped weapon's effective ammo capacity; creation can
override ammo slot and amount. A24-byte allocator entry is an indirection
slot, not the component body. Parent guarded PID354009 observation found an
empty list, then three slot0 drops after five actual kills, with PRIMARY AMMO
FULL visible. Heavy/special resource identities remain unobserved in this
sample; no drop-rate or synthesis handshake was invented.

Added `tools/rpcs3_ammo_pickups.py`, a read-only PINE observer with expected
PID/UUID, component-generation, owner-generation, bounds and list-stability
guards. Three behavior tests pass (indirection, reused owners/components, and
cycle rejection); no emulator operation was performed by this research lane.
The durable native contract is
`captures/ps3/analysis/20261007-encounter-workflow/native-ammo-pickups.json`.
ELF provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### 2026-10-08 UTC: Fresh Finale ammo and UDP observations

The fresh Finale fixture summoned through actual movement and accepted the
early actor-generation observation in combat. Epoch6 recorded21 real kills,
including2 primary precision kills, then an actual death and native retry to
epoch7. No Crota shield-depletion or sword-body-damage pass was obtained.
The bounded health/super helpers stopped on the player lifetime change.

Native ammo inspection now walks the owned pickup-component list with full
resource/entity generation checks. Real drops included primary and special;
none of the sampled lists contained heavy ammo. The validated fresh player
drop manager80a6a0ad/808028c2 had suppression byte+14c=0. This is not evidence
for a server heavy-drop defect. Package/native follow-up recovers unequal
slot weights and is recorded in the ammo contract.

A full client UDP capture started before character selection and contains784
captured frames across the roughly869-second window: RPCN, SSDP and game-port
STUN/probe/keepalive traffic, with no conversation to the server world-UDP
endpoint. Compact coverage and provenance:
`captures/rpcs3/analysis/20261007-crota-review/finale-launch-udp-summary.json`.
This does not recover a Resume/Restart choice or establish that no local
desired-goal publication occurred. Native setter/session-gate inspection is
still needed before checkpoint admission can safely use that choice.

The complete offline Python suite passed307 tests after the exporter change.
The new ammo inspector plus exporter and goal-decoder focused suite passed20
tests. The same Finale-only fixture and ELF manifest recorded above apply.

### 2026-10-08 UTC: Owned weapon ammunition distinction

Read-only native follow-up traced the player selector's equipped slots through
the weapon entity, weapon-state resource, and embedded magazine. The parent's
guarded epoch7 observation found primary loaded72/reserve643, special3/13,
and heavy1/0. Thus zero heavy reserve and an empty sampled heavy ground list
did not mean no usable rocket. No ammunition write was performed. This sample
does not establish when or how that loaded rocket was acquired.

Added `tools/rpcs3_weapon_ammo.py` with existing player/resource ownership
helpers, full generations, stable equipment bindings, and explicit magazine
schema/parent checks. The compact independent native observation is retained
in `tools/tests/fixtures/owned-weapon-ammo.json`; three behavior checks verify
loaded versus reserve counts and rejection of reused/foreign ownership or an
unexamined magazine composition. Both ammo-tool suites passed six tests,
Python compilation and `git diff --check` passed. Native offsets, consumers,
and limitations are recorded in the existing ammo contract under
`captures/ps3/analysis/20261007-encounter-workflow/native-ammo-pickups.json`.

### October 8: ordinary Director checkpoint transport recovered

A guarded read-only live request client had submitted/completed flags but no
selected-account C08 kind8. Its transport vtable resolved to0048e7f0, whose
explicit kind8 branch calls0048e5bc. That producer wraps the serialized host
request in ordinary0006 service select. Native and current captured descriptors
both request Crota index15/checkpoint-1. This corrects the previous inference
that ordinary launches lacked a host request; the internal and wire message
namespaces differ. ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

Decoded56 hardware requests; all parsed and one July28 activity184 request
carries checkpoint0. Preserved the compact survey under
`captures/ps3/analysis/20261007-encounter-workflow/director-service-select-survey.json`
and two independent descriptor prefixes in BAP testdata. Added a typed wrapper
parser, shared activity-descriptor decoding, offline JSONL inspection, and
primary lease retention against authenticated selection generation. Auxiliary
streams cannot overwrite the primary choice; conflicting retries and invalid
bounds/indices fail. No durable checkpoint loading/reset policy was inferred
or enabled. Next validation is the labeled fresh/Resume/Restart UI comparison,
followed by the separate persistence/admission implementation.

Validation for this transport change: `go test ./v2/internal/bap -count=1`
passed, including generated admission/reconnect tests. The independent Python
service-select fixture test and `py_compile` passed; `git diff --check` passed.
No emulator control or deployment was performed by the RE lane.

### October 8 UTC: Rocket cadence and revised solo test loadout

The owned-weapon observer confirmed actual SUROS rocket consumption and direct
hits. In epoch9, two shots reached Crota about3.27 seconds apart. Each reduced
shield vitality from1 to approximately0.418049, with recovery starting about
1.76 seconds after impact and reaching full about2.26 seconds after impact.
No shield break or body damage was obtained. These observations diagnose the
current solo loadout, not a proof that shield recovery policy is wrong.

One explicitly diagnostic, player-only ammunition assist was used in epoch8:
a guarded SUROS reserve write from0 to4, followed by ordinary reload/controller
fire. The journal revalidated executable, player owner, equipped weapon,
resource generations, magazine parent and capacities before writing. No enemy
health or mission state was written. The earlier no-ammunition-write statement
applies only to the preceding observer experiment.

Stopped the owned emulator and server, backed up the disposable trial DB, and
replaced the equipped SUROS with Year1 Gjallarhorn (raw34853/public1274330687,
Attack170). Talent grid2786088834 was joined to the public manifest: enabled
Wolfpack Rounds, Tracking, Solar Damage, damage upgrades/Ascend, Quickdraw and
Soft Launch. Mutually exclusive alternatives remain inactive. This is a test
character fixture, not a production grant or a gameplay-earned item. Encounter
state was not edited. The existing Finale-only starting overlay remains in use;
this does not constitute an end-to-end raid pass.

### October 8: durable Director checkpoint policy

Added a per-character/per-difficulty checkpoint row and centralized retail
history bindings. Existing ActivityAward receipts serialize admission, advance
and terminal clear under character/instance ownership. A launch creation
watermark rejects late older admissions; active-instance and weekly boundaries
retire stale outbox mutations. Fresh-1 resets its difficulty, Resume requires the
exact earned ordinal, and reconnect retains the current attempt. Projection
expires Director flags at Tuesday09:00 UTC, including stale legacy overrides,
without killing a live encounter or altering other reward locks.

Primary C03 validation now precedes initialization from the requested checkpoint:
global insertion, descriptor, initial lifetime and authored spawn group come
from existing mission policy. Normal player readiness initializes the requested
phase without awarding earlier encounters. Six ordinal entries plus fresh-1
have tests for their generated startup and closed-primary reconnect. Durable
state participates in offline DB copy. No new emulator writes, flags or runtime
fixture overlays were added.

The first broad test run exhausted disk; its failures were not treated as a
pass. After root removed three superseded reproducible binaries, serial tests
exposed a migration-order regression. The new migration is now appended after
all prior migrations, preserving their version/name identities. Full DB and BAP
suites then passed (`go test -p 1 ./v2/internal/db ./v2/internal/bap -count=1`);
the complete game suite passed in the preceding serial run. Native Director
Resume/Restart and saved-location startup still require the labeled dynamic
acceptance described in `notes/crotas-end.md`.

### October 8 UTC: invalid Gjallarhorn fixture isolated on the wire

Compared the initial resource snapshots from the working SUROS Finale launch
with the rebooted Gjallarhorn fixture. The heavy runtime item for key
`60000019d757b332` correctly serialized a complete155-byte row: raw8825,
ItemLevel170, RequiredLevel20, grid303, progression216, XP13000 and the intended
36-node array. However, the selected-character snapshot's slot113 still named
raw937a (SUROS), with metadata(1,323,0), for that same key. Equipped slot8 also
referenced the key. The entire12901-byte selected-character initial snapshot
was unchanged from the working SUROS launch; no membership records vanished.
All other first investment resource rows were identical. The only changed
initial resources were the heavy runtime row and world-character metadata.

This establishes inconsistent fixture membership and explains the retained
SUROS identity without requiring a serialization or client-cache hypothesis.
The blank Moon map still requires a corrected-fixture retest. Root identified
the stale selected_item_references database row and is reconciling the stopped,
disposable fixture through Store.EquipItem. No production change was made.
The local comparison used gjallarhorn-trace.jsonl frames25/43 and
finale-entry-trace.jsonl frames31/49; the compact field comparison above retains
its useful provenance without tracking either full trace. Historical8150/8158
notes were corrected to their subsequently established Gwalior armor identities.

### October8 UTC: Coherent test loadout and validation safeguards

The one-off loadout edit changed the item but missed its separately serialized
selected reference. Running existing Store.EquipItem with client/server stopped
reconciled that reference; the next cold login again showed and selected Crota
normally. Added a read-only mismatch check to mission_trial_preflight.py with a
behavior regression. Its usage now explicitly requires coherent grant/equip
helpers for fixture loadouts.

The current DB helper also introduced the new empty checkpoint migration into
the disposable trial DB. The older Finale fixture correctly rejected version14.
After retaining a consistent backup, removed only that empty table/migration
from this trial so the existing fixture binary could continue unchanged. The
production checkpoint source/migration remains intact. This is trial setup
history, not a schema downgrade feature.

PID400783 reached Finale with the corrected Gjallarhorn. Native magazine
inspection showed loaded0/reserve0/capacity2/total5. A player-only guarded reserve
refill0→5 at that lifetime's resolved magazine+184, then ordinary reload,
produced loaded2/reserve3. Health100x maintenance/refresh and bounded super refill
were enabled for combat. One real Gjallarhorn shot reduced shield from1 to
0.661301, then it recovered; body remained1. No shield-break claim follows.

Validation: full Go suite and staticcheckv0.8.1 passed on a7950x after correcting
the source-copy environment; DB/game/BAP PostgreSQL checks passed. All315 Python
tests passed with tools/tests/requirements.txt; formatting and diff checks pass.
Initial remote failures came from missing test fixtures and macOS AppleDouble
files included by tar in embedded JSON directories. The corrected source copy
excludes/removes those sidecars. The clean production binary hash is
`e8c4a9ea5a1d796daf1e24dd9d4d3412b6d501b5c8c6ca7a3f6fd472fb33b06e`;
it has not yet replaced the live Finale-only fixture.

### October8 UTC: terminal raid results binding review

A bounded review of Finale kill/cleanup/Oversoul and native damage contracts
found a results-screen blocker before live acceptance: sendMissionCountdown
uses the admitted raid timer24c67333:17:2, while the terminal Results projector
still required story timer4786c0e0:17:2. Changed the terminal lookup, derived
publication and retained state to the existing activityTimerSensorKey helper.
The delayed/repeated Results test now covers both story and raid common
registries, checking wire controller identity and preservation of the original
deadline. No mission-specific override or emulator-timing adjustment was added.

Focused BAP and game tests passed serially:
`go test -p 1 ./v2/internal/bap ./v2/internal/game -run 'Crota|ResultsApplication|ResultsRejects|MissionCountdown|Oversoul' -count=1`.
The first focused BAP run also passed; git diff --check passed. Root owns the
subsequent build/deployment and native acceptance. This lane made no emulator
input or runtime memory writes.

The clock audit distinguished persistent server wall deadlines, published10Hz
scene clocks with logical-command reservations, and authored native damage/
relic timers. Low display FPS alone proves neither a slowed simulation clock
nor an incorrect server deadline. No further completion/cancellation defect
was established; shield-zero/body-damage, actual Crota terminal report,
Oversoul destruction/lethality and final native results remain gameplay checks.
The compact relic contract's obsolete unresolved-impulse sentence was aligned
with its already proven shield-restoration consumer section.

### October 8 UTC: production checkpoint trial and shield observations

Two additional real-fire trials are summarized in
`captures/rpcs3/analysis/20261007-crota-review/crota-rifle-shield-trials.json`.
The continuous Arminius magazine lowered Crota's shield to about15%; the reload
allowed recovery. The attempted rocket/rifle combo reached about28%, without a
resolved rocket impact. Neither establishes kneeling or sword damage. The client
later died/retried and returned to orbit through the ordinary idle watchdog.

Stopped the owned emulator/server, backed up the disposable DB, and migrated it
forward to checkpoint schema14. An explicitly offline fixture uses existing
CommitGameState/ApplyActivityAward Admit(-1), Advance(5) to create a saved Finale,
without encounter rewards. Existing GrantItem/EquipItem created/equipped Year2
Thunderlord(raw37856/hash57660787), Attack290, with initial authored talent state.
The prior Gjallarhorn remains in inventory. All selected-reference kinds agree.
This is a checkpoint/loadout fixture, not earned live progression.

Production build `302a8c1c47166aae36482c064eec3ca5e589f1a4b59fedca07b60cc2fc707960`
replaces the Finale-entry overlay. It includes the results-controller correction
and durable checkpoints; normal source entry behavior is restored. New RPCS3
PID416505 uses the same signed-manifest patch provenance as earlier trials.
Expanded bounded camera aiming to15seconds and6m target height for tall bosses;
ownership/identity guards are unchanged, and the two existing geometry tests pass.
Ordinary Director Resume and final combat acceptance are still pending here.

### October8 UTC: guarded Oversoul object targeting

Reused the existing interaction-object observer for the actual attack
f8b8a075:4:3/config8108e38a/entity8108e38b, rather than selecting the neighboring
decorative skybox or assuming NPC flags. The observer now accepts explicit PID,
port and expected controller config, reports the native generation/live header,
and rechecks activity, controller, entity and sensed-state identity. The package
origin is only an aiming candidate; no collision-center offset is claimed.

At root's request, the existing camera helper gained explicit object-controller
mode. It shares the same camera/ordinary-fire loop and preserves the existing
height6m/duration15s limits. Object mode requires PID, key/index/config, full
entity handle and positive generation; every camera tick repeats those guards.
It stops on removal or replacement. The object distance cap is150m; NPC mode's
80m limit and flags remain intact. Only player camera angles can be written;
this lane performed no live invocation, controller input or runtime writes.

Five observer tests and five aiming tests passed, covering stale identities,
retirement without a claimed kill, generation changes, geometry and preserving
NPC bounds. Both scripts compile and the CLI help/diff checks passed. Usage is
in tools/README.md; compact native chains and cancellation-evidence requirements
are in the existing oversoul-object-bindings.json artifact. Native aiming,
shootability and damage/cancellation acceptance remain root's live trial.

### October 8 UTC: relic lifetime and weapon-switch investigation

Read-only package/native follow-up recovered exact FNV1 `pickup_timer` for
identifier0e6d1bbb and the authored reference chain
810962a8 -> child81096376/component810963c8 -> pattern8109640f ->
identifier8b87fa8a, matching the existing8109635c binding of the30/45-second
rate-switch pattern810963c1. The two activation actions change rates only;
neither restores a duration. A repeated activation therefore cannot replenish
an already-consumed30-second counter.

Native00c88680/00c88798 and00285618 establish a read-only runtime probe:
component+20 holds fixed remaining ticks,+24 rate,+28 expiry-fired;
seconds are remaining/(20*u32(u32(01ab6710)+4)). The compact durable evidence
is `captures/rpcs3/analysis/20261006-crotas-end/relic-timers-al.json`.
The event consumer still needs recovery before asserting that the30-second
transition happens precisely on pickup rather than another equip lifecycle
stage, and no immediate Triangle-delete policy is established. Compare the
same full relic owner and both counters around one drop and ordinary pickup;
weapon disappearance without that comparison conflates drop with expiry.
No emulator controls, game-memory writes, or production changes were made.
Read-only ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### October 8: native shield break and bounded sword trials

The epoch2 Thunderlord trial reached native shield0 through ordinary controller
fire, with body remaining1, then observed shield recovery. The compact sample
summary is `captures/rpcs3/analysis/20261007-crota-review/crota-native-shield-break.json`.
The observed aggregate zero-shield duration is not an exact measurement of the
body-vulnerable animation window. No sword body damage or boss kill is claimed
from that trial. Player vitality, super, camera and heavy reserve assists were
used; no enemy or encounter values were written.

Before epoch3 summon, ordinary walking in the empty arena established a grounded
center-platform approach at(-608.042175,788.976746,-1132.689453). Actor and native
physics samples agree. See `captures/rpcs3/analysis/20261007-crota-review/finale-sword-approach.json`
and `tools/input_examples/routes/crotas_end_finale_sword_approach.json`.

The first automated sword chain killed a real Swordbearer, picked up its relic,
and reached the upper platform. Its one-off shield-stop guard incorrectly
compared the catalog resource handle against resource+0x14, stopping before
sustained fire. The independent native observer remained valid. The harness now
compares the captured resource header, using the same identity convention as
the native observer. A subsequent lower-platform relocation applied but failed
its immediate posture verification; a fresh guarded read confirmed the intended
position and matching physics before continuing without repeating the write.
These were test-harness failures, not evidence for changing server combat policy.

### October 8 UTC: read-only ground relic timer sample

At root's request, inspected exact relic owner402358423 under guarded RPCS3
PID416505. Both component handles resolved to the same full owner and the exact
810962aa/810962ab definitions. At1791441720.042 the30-second timer was paused
at30.0; the45-second pickup_timer was running at rate5 with21.7seconds left.
The same-owner guard found retirement at1791441741.710,21.668wall seconds
later. Root confirmed this attempt never reached pickup range: no pickup,
activation, or Triangle-drop behavior is inferred. Compact evidence is
`captures/rpcs3/analysis/20261007-crota-review/relic-ground-timer.json`.
Earlier attempts correctly stopped at retired-owner guards; an extra incorrect
entity-row-definition guard in the disposable probe was removed because that
row contains a runtime resource handle. Exact authored component identities
plus full handles remain mandatory. No emulator input or game-memory writes
were performed. The prepared probe binds one initial owner and never follows a
replacement. Live ELF provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

### October 8 UTC: post-pickup relic expiry observed

The retry5 controller log confirmed real pickup, guarded travel, Triangle
release, heavy selection, and grounded relic owner150700072 at1791441884.693.
A same-owner probe began after the subsequent re-pickup at1791441905.292:
810962aa had14.633native seconds left at rate5;810962ab was paused at41.1667.
The fixed-handle observer sampled every250ms without controls or writes.
The30-second timer reached0.0667 at1791441933.039; its handle ceased resolving
at1791441933.291. No replacement was followed. The observed interval advanced
14.43native seconds over27.50wall seconds. This is measured simulation pacing,
not a reason to rescale serverwall deadlines. The same full relic survived
both Triangle actions; disappearance correlated with timer expiry. Sampling
began after re-pick, so isolated ground-phase pause behavior remains unknown.
Compact evidence is
`captures/rpcs3/analysis/20261007-crota-review/relic-post-pickup-timer.json`;
full journal remains ignored. Provenance is the existing RPCS3 manifest named
in the preceding addendum.

### October 8 06:45 UTC: first native sword body damage

Epoch5 completed the full actual Swordbearer→pickup→drop→gun shield break→
re-pickup→Sword attack sequence. Native body changed1→0.9255452752 at
1791441901.088, after shield zero at1791441893.798; shield recovery began
1791441901.590. The server retained body code13. Only one body step is observed,
so four requested presses must not be described as four accepted hits.
The player remained alive and the encounter retained damage afterward.

Compact evidence: `captures/rpcs3/analysis/20261007-crota-review/crota-sword-body-damage.json`.
Player-only vitality/super/guarded travel/camera and earlier heavy-reserve
assists were used. No enemy/encounter/completion writes. The next trial moves
the dropped sword to the already measured center approach to reduce elapsed
time between shield break and the first actual strike.

Full Python tooling suite:320 tests passed; `git diff --check` passed.

### October 8 UTC: relic input-layout and contact-dispatch review

Read-only follow-up separated weapon810962a9's paired8080240c actions and
their80802a15 modes, reaching81096377/81096378 and the already proven property67
impulses. This does not yet recover their abstract input selection. Root
corrected a critical guide-layout mismatch: the active PS3 profile usesR1
fire/R2melee/L2+R2super, whereas the contemporaneous Bungie guide's R2heavy
andL1+R1super refer to another physical layout. An actualR2bodyhit does not
prove thatR2was heavy. No new input or animation timing constant was inferred.

A guarded PID416505 read of01a21330+26*2c supplied the808028a6 event dispatch
callbacks00453d6c and00454278. Ghidra confirmed retained contact lists and
00453e28's due-time checks before004526c8 damage dispatch; native event
zero-delay fields are not a swing-cadence contract. Updated
`captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json`
and the current notes. Native button routing, animation/rearm gates, sword
super and exact motion remain gaps. No production changes, controller input,
or guest-memory writes were made. Static/live ELF provenance remains the
PS3/RPCS3 manifests cited in the preceding entries.

### October 8 07:15 UTC: courtyard firing and PS3 sword comparison

A new approach was measured by ordinary backward travel from the lower Chalice
position in an empty Finale. See `tools/input_examples/routes/crotas_end_finale_courtyard_firing.json`
and `captures/rpcs3/analysis/20261007-crota-review/finale-courtyard-firing-approach.json`.
An actual Thunderlord burst from that courtyard point depleted the shield
without the upper-platform melee/knockback interruption.

After ordinary relic re-pickup, guarded player relocation/facing and actual
R1 presses, body changed1→0.84178364. Earlier R2 contact changed1→0.92554528.
Their ratio is~2.125, supporting the swapped PS3 heavy/light interpretation
rather than copying PS4 guide buttons. Only one contact was observed in each
window; press count is not accepted-hit count. The next-window attempt stopped
on a posture/physics read during the attack animation. No production combat
change was indicated. See `captures/rpcs3/analysis/20261007-crota-review/crota-ps3-sword-fire-damage.json`.

Subsequent preparation exposed a separate one-off harness filename collision:
the wait wrapper and cycle both requested the same exclusive relocation receipt.
The existing receipt showed an applied first relocation; the second operation
failed before writing. The wrapper now uses a distinct wait-lower receipt.
Remote subprocess stderr is retained explicitly rather than inferring a guard
failure merely from a CalledProcessError. No write was repeated to bypass a guard.


### October 8 UTC: cumulative sword damage and bounded driver failures

Production epoch9 retained two separate actualR1 body hits on Crota owner670793735:
1→0.84178364→0.68356735, with native shield recovery between them. This accepts
cumulative damage across real Swordbearer/relic cycles, not final completion.
Compact samples and assistance disclosure are in
`captures/rpcs3/analysis/20261007-crota-review/crota-repeated-body-cycles.json`.
The instance and production server hash are retained there. Live executable
provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

A one-process ignored strike driver reduced post-break subprocess overhead.
Its initial post-swing actor snapshot rejected following-camera motion during
an ordinary attack. Ordinary button guards now retain PID/starttime/UUID,
player full owner, Crota full owner and finite bounded range without using a
stationary relocation check for button input. Actual player relocation still
uses the unchanged authoritative physics/write/readback checks. Offline cases
cover wrong owners, respawn during hold, respawn at write and failed readback;
none continue attacking after a failed memory operation.

A later cycle lunged past a moving Crota; a retreat failed before writing because
the player moved after its expected-position observation. The attempted retreat
created no receipt and was not repeated blindly. Subsequent player death reset
the encounter. Epoch10's extra facing write failed its post-write camera-forward
verification; no attacks followed. A following camera's transient direction is
not the same contract as the camera-input angles. This motivates a guarded
following-camera aim-only helper, without loosening relocation checks or
changing server damage policy. No failed attempt establishes a terminal kill,
reward, results-screen or Oversoul acceptance.

### 2026-10-08: bounded relic input rearm and pickup timing investigation

Read-only Ghidra analysis recovered generic weapon input eligibility002c6190
and deadline writer002c168c, reached through808029af callback00cd1a88 and
002c8428. The writer conditionally extends runtime+1d0 using runtime+c4 seconds
converted to simulation ticks; the final eligibility check rejects an unexpired
deadline. Other weapon-state, expression and owner action-slot gates remain.
The actual Sword duration and animation-ready condition were not recovered.
This establishes no fixed wall-clock repeat interval and makes no server change.

The pickup component810962a8 contains candidate floats2.5/0.3333 whose consumers
remain unidentified. These are not asserted to be range or hold duration.
Recommended validation optimization is to release ordinary Square input when
the guarded same-player camera4->0 transition confirms pickup, retaining a
bounded timeout. No live input, memory writes or deployment occurred in this
investigation. Findings are retained in
`captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json`.
Static executable provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.


### October8 UTC: melee aim-only tooling and empty-platform survey

The shared camera helper now permits following-camera aim-only and uses the
validated player root as its origin for that view. First-person firing still
requires mode4 at each iteration; owner/target changes and failed player reads
stop before further writes/input. Stationary relocation/readback checks were
not changed. All325 Python tooling tests pass, including the new mode/geometry
and interruption cases.

An inactive Finale was used to measure ten additional center-platform poses by
ordinary movement from the accepted sword approach. Native player/physics
positions were recorded at each release. The compact dataset is
`captures/rpcs3/analysis/20261007-crota-review/finale-center-platform-approaches.json`.
The attempted earlier active-arena survey and subsequent travel off its southern
edge did not establish a safe retreat route; do not derive one from endpoint
coordinates. Epoch11 still produced only one accepted body change per attempted
window, despite improved facing and a wider interval between heavy presses.
A final retreat applied but failed its post-write stationary verification; no
second write was attempted, and the later death reset the attempt. These trials
remain incomplete; the next bounded trial records actual Sword animations and
checks native attack/knockdown gates rather than treating press counts as hits.

### 2026-10-08: guarded relic binding and Oversoul registry correction

A read-only relic probe refused stale epoch11 player1895530498 before scanning.
A fresh explicitly supplied epoch12 player1912307714 bound relic owner1006338181
and810962a9 component72fac0c8, including a later legitimate memory compaction.
The component's runtime schema is80802c19, with definition offsetb6c; no embedded
808029af runtime interface header was found. The probe stopped without treating
unproven offsets as attack timing. The damage contract retains this limitation.

The ignored Oversoul observer had incorrectly passed the sensor catalog parent
resource handle through an ECS-only resolver requiring header+14 generation.
Catalog resources are parent-handle/embedded-offset tuples. The revised draft
binds and rechecks the full28-byte registry tuple, key span, activity registry,
resolved parent+offset, eight-word controller header, sensor resource binding,
and sensor identity/activity. Inactive objects are still never dereferenced.
Ten offline cases pass, including changed parent generation, offset, registry
and key span. No controller actions or guest writes occurred in this work.

Crota AI component8108e4b7 independently binds shield_vitality to its AI value
input, with interface8108e51c and compiled AI81096252. This identifies a native
shield dependency, but does not recover the exact kneel/attack-suppression node.
No server workaround is justified. Further Ghidra context tracing stopped when
the read-only project failed to open with insufficient disk space; no capture
or other evidence was deleted. Static executable provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
live read-only observations used
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

### October8: sword cadence isolation and epoch12 retry

A controlled air-strike recording isolated ordinary PS3 inputs from Crota's
vulnerability. Two R1 presses2.477wall seconds apart visibly produced only
one heavy swing; a later3.5second R1hold produced one swing without automatic
repetition. Two R2presses1.457seconds apart produced two visible light swings.
This supports investigating native action/rearm timing before adding any
server kneel workaround. The generic weapon gate is recovered, but the
relic's exact runtime interface binding remains unresolved.

The next light/light/heavy live trial never reached its sword inputs. Native
shield fell only to0.5316; damage gaps while Crota approached center allowed
regeneration. No combo acceptance is claimed. The driver now waits until
Crota reaches the measured center firing lane. Player health assistance then
expired; its journaled100x limits were restored through the existing guarded
restore operation. Actual enemy damage killed the player and naturally reset
Finale into epoch13. This was not an Oversoul lethality acceptance.

The corrected read-only Oversoul observer successfully validated its registry
parent/embedded-resource binding and observed an inactive attack after impact;
its bounded wait found no new live attack. It did not dereference an inactive
owner, aim, fire or establish cancellation.

A local recording export exhausted disk space. The incomplete local copy was
removed after verifying both remote capture and remux remained intact. Clearing
the reproducible Go build cache recovered2.3GiB; source, captures and logs were
retained.

### 2026-10-08: resumed bounded native AI trace after disk recovery

After root cleared the reproducible Go build cache, read-only Ghidra tracing of
00253f08,00237344 and00233ef0 completed.0023208c reaches the ordinary compiled
AI update in both branches of its actor flag0x200 test. The subsequent evaluator
resolves current compiled-node data, but this pass did not connect the authored
shield_vitality input to a specific kneel, stagger or attack-suppression node.
The current contract records the recovered generic path and this remaining gap;
no server stun toggle or timing change is justified. The121KB compiled AI
resource is shared with other enemies, so a full interpreter reconstruction was
kept outside this bounded task. No live probes, inputs or guest writes occurred.
Static provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### October8: three-contact sword combo accepted

Epoch14 boss1962639534 retained body1→0.925545→0.851091→0.720795
under real PS3R2/R2/R1inputs. All three steps occurred while native shield
was zero; shield subsequently recovered to1 while body stayed0.720795.
Compact evidence is `captures/rpcs3/analysis/20261007-crota-review/crota-light-light-heavy-combo.json`. This uses disclosed player health, super,
ammunition, travel and camera assists. No boss vitality, sensor or completion
state was written. Final death remains unaccepted at this point.

The driver now defers Swordbearer pursuit until Crota physically approaches
the measured center area and leaves the dropped relic uncollected until an
approach is ready. A server route deadline alone did not establish actual
arrival; an earlier second relic expired while waiting. Camera aim-only is
skipped when player and target already overlap within its unsupported one-metre
minimum, allowing ordinary melee input without a camera write. The first
three-contact success used this policy. Guarded relocation and ownership
checks remain unchanged. A separate trial had stopped before firing because
its requested burst exceeded the helper's15-second limit; it was corrected to
use the supported bound, with no shared-limit change.

### October8: missing native shield-stun graph recovered

The later epoch14 combo footage showed an upright Crota continuing sword
movement during genuine shield-zero body hits. This prompted a narrower
compiled-AI slice rather than inferring a stun timer from the damage window.
The prior bounded scan's unresolved input1702f77d now has the exact FNV1
preimage `temper_shield_stun`.

Guarded read-only native observations bound Crota's AI component80801308,
its embedded shield getter and the same-owner expression component808008f6.
Native002205b8 reads expression output9 as AI value input0. Compiled predicate
opcode0x3e reaches that getter through00239e7c/002919c0. The compiled
Knight resource81096252 contains five comparisons of this input; the exact
zero and positive comparisons belong to graph96 states418/419.
Interface8108e51c row41 selects graph96. Native00233b98 builds admitted
primary graphs from the named-input mask, adding default graph0 when no
replacing graph is selected. Epoch15 boss184254643 had a zero mask and only
graph0 despite a valid value binding. This establishes the missing authored
shield-stun input independently of the already-working shield damage gate.

Compact durable evidence is
`captures/ps3/analysis/20261007-encounter-workflow/crota-shield-stun-ai-contract.json`.
It preserves package digests, selected graph/condition records, native consumers,
and a compact owned observation. Action hashes remain unnamed; visible kneel,
attack suppression and recovery after publishing the persistent actor input
still require acceptance. No server timer or enemy/mission memory write was
introduced by this investigation. Root owns the source fix and dynamic trial.

All child observations used the existing PID/UUID, full owner/resource generation
and component-binding guards. The retired epoch14 component correctly failed
resolution and was not followed. A bounded epoch15 shield-input sampler was
prepared, but its two readiness watches never reached firing before the trial
scripts stopped; neither sampler ran. No child control input or guest-memory
write occurred. Static provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
live provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

### October8: shield-stun production candidate

The fixed Crota actor now publishes the recovered `temper_shield_stun` named
input through the existing typed actor-command map. Spawn enables it; prepare
and cleanup disable it. Native graph96 owns shield-zero/recovery behavior; no
server stun timer or client vitality write was added. The existing allocation
lifecycle test now verifies the independently recovered named input on these
transitions. Focused tests, `go test ./...`, and pinned staticcheck v0.8.1 pass
on the exact source snapshot built on a7950x.

Deployed candidate SHA256:
`0728336c49d1e015f70171886e3da1e668eb5d4fefe7bc338edea135d223cfdb`.
The prior disposable DB was preserved before restart. The new client PID547191
uses the same signed-manifest patch provenance recorded above. Native graph
admission, kneel and completion remain pending this candidate's live trial.

### October8: native body storage for an authorized terminal-path trial

After the user explicitly permitted lowering Crota to one-shot body health,
the read-only RE lane verified the current full boss owner and damage component,
and traced the native remaining-vitality getters and paired setters. Body pool0
and shield pool1 are separate authored bindings. `00447a20..00447a38` writes the
same remaining fraction through `0044ae00` and `0044ae48`; the latter calls
`00438928`. The former additionally marks the component dirty. The two fields
are not actor telemetry or transient damage-history accumulators.

Compact evidence and the complete guard recipe are preserved in
`captures/ps3/analysis/20261007-encounter-workflow/crota-body-vitality-storage.json`.
Static binary provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
the live executable uses
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
This lane performed no guest writes, controller actions or server changes.
The supervising agent owns the proposed nonzero1% preconditioning and actual
final Sword attack; no terminal-path pass is asserted by this RE result.

### October8: user-authorized low-health terminal acceptance

The user narrowed the remaining requirement to confidence in final kill and raid
reward delivery, explicitly authorizing synthetic Crota health reduction. The
bounded RE pass recovered native body pool0 remaining fields in damage component
8108e4b8/schema80aabd40, separately from derived actor telemetry. The two ordinary
setter storages are documented in
`captures/ps3/analysis/20261007-encounter-workflow/crota-body-vitality-storage.json`.

On candidate0728336c49d1e015f70171886e3da1e668eb5d4fefe7bc338edea135d223cfdb,
PID547191/player922451968/Crota570131163, the live shield-stun named-input mask
contained bit41, unlike the earlier zero-mask actor. Ordinary Thunderlord fire
on the first attempt drove shield input1→0→1. Its Sword approach stopped because
Crota had moved outside measured landings; no damage or completion was claimed.
The next trial reused a genuinely dropped Sword after actual add combat.

Root then journaled the explicitly authorized nonlethal body change1→0.01 in
both native remaining storages. Full process/resource/owner/layout guards and
all-five-pool readback passed; shield, limits, damage history, mission state and
rewards were unchanged. The raw write deliberately omitted native dirty/death
callbacks. Only subsequent ordinary gunfire and a real Sword hit could establish
the terminal path. At1791452183074, native combatant91f04fce/serial358e81ec
produced the accepted `raid.finale.boss` event and `mission_complete`.

The durable Finale receipt awarded two Radiant Shards769865458 and
Swordbreaker3615265777, consumed `crotas-end/finale/normal` for the current week,
and cleared checkpoint5 to-1. Separate mission receipt recorded history106.
The ordinary completion countdown reached the native results screen, and
R1/R1/heldTriangle returned to orbit. Swordbreaker was visible in the character
inventory at220Attack. Inventory, receipts and weekly claims remained exactly
unchanged after orbit, proving no return-time second roll. This is terminal-path
acceptance with synthetic low health, not a full-health fight or full-raid clear.
Player vitality, super, ammo, measured travel and camera assists also remained
enabled and are disclosed in the durable summary.

Evidence:

- `captures/rpcs3/analysis/20261007-crota-review/crota-terminal-acceptance.json`
- `captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl`
- Native results/orbit/Swordbreaker JPEGs beside that summary.

The existing fixed-boss admission test now consumes the actual native kill frame
instead of directly invoking the internal kill helper. Its admission, rejection
and repeated-delivery cases pass against that independent fixture. The full Go
suite and pinned staticcheck had already passed the identical production code.
No production health shortcut, flag or memory helper was added.

Two presentation limits were observed: results displayed0kills despite18durable
kills, and empty reward tiles despite actual inventory delivery. Bounded source
review found no statistics reset in results preparation; raid stat mapping/update
acceptance remains unresolved. Empty tiles follow the current separate encounter
receipt versus empty mission-completion reward vector. These are recorded as
follow-up presentation work, not missing reward persistence. The user did not
require further full-fight, optional chest, Hard or party acceptance in this pass.

The owned emulator, helpers and trial server were stopped after preserving the
DB/evidence. No commit or push was performed. Live binary provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Final check after replacing the admission test's synthetic helper call with the
native terminal fixture: `go test ./...` and staticcheck v0.8.1 both passed again
on a7950x. `git diff --check` and evidence JSON parsing passed locally. Both owned
trial containers report exited; bulk recordings and disposable DB remain ignored.
