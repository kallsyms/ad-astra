# Combat, checkpoint and object-state research

October 3 follow-up to [the workaround audit](server-workaround-research.md).
The October3 findings below are static RE and hardware-capture analysis.
The October4 serving decoder and native death regression are described below. Reproducible descriptor output, representative records and native
instruction evidence live in
`captures/ps3/analysis/20261003-workaround-research/`.

## Combat incidents: two compact candidate layouts

The earlier audit missed indirectly derived incident schemas. Type25 in
`80800e70` was not the blocker for these captured combat records. Two other
native layouts consume every event606 payload in the 22 standard decrypted
capture files, including final zero padding:

| Capture | Reports | Only `80803021` | Only `80803023` | Both |
| --- | ---: | ---: | ---: | ---: |
| May 28, `20260528-235922` | 55 | 55 | 0 | 0 |
| June 16, `20260616-161919` | 128 | 108 | 20 | 0 |
| July 28, `20260728-122404` | 125 | 125 | 0 | 0 |
| July 30, `20260730-222358` | 381 | 301 | 79 | 1 |
| Total | 689 | 589 | 99 | 1 |

The other standard files contain no event606 reports. This scope excludes
alternative/merged decryption outputs. Native roots are `011ee740` and
`011a7784`. Sizes vary from 164 to 220 bytes. Length alone is not a discriminator.
The ambiguous July 30 frame33890/connection14 has 204 bytes and both candidates
consume it completely. Do not silently pick the first compatible schema.

Both layouts share this native prefix:

| Offset | Structure | Understood contents |
| --- | --- | --- |
| `+00` | `80803024` | Common combat context, including incident header |
| `+60` | `80803020` or `8080301e` | First actor; these descriptors have the same wire layout |
| `+90` | Same actor schema | Second actor |

The common context embeds `808009c2`: incident serial/subject, two optional
signed bytes, a three-float vector, optional signed16 and float32, and a u32.
The enclosing `80803024` adds signed32, a biased enum, optional `80802ab8`, a
boolean, and three seven-byte `808040fe` arrays. The middle array at native
`+4b`, `AppliedHitTags`, carries compact applied-attack classification copied
from applied-hit context `+2e4`. Two retained normal SABER owned kill reports
9130/9167 independently decode that exact field; this qualifies the generic
report role, without assigning weapon, element or stat labels to its indices.
See [the retained source/report proof](../progress_logs/2026-10-26-visual-semantics/actors/saber-retained-scalar002/applied-hit-tags-source-report354.json).
Other unknown fields retain their limits; in particular the optional float is
**not** established as damage or XP.

Each actor embeds `80800986` (three flags, a u32 hash, two enums, and a biased
six-bit value), then another enum, two optional u32s, a contextual type35 at
`+14`, and two optional u64s. Reading type35 as a 64-bit player key here is
supported by independent subject-key matches; this does not establish a
universal type35 width for other schemas.

Among the 688 uniquely fitting records:

- All 645 with the server's current owned-kill tag predicate
  (`1484` and `1893`, without `1662`) have the owned subject key in the first
  actor's `+14`, and not the second actor's.
- All eight with death tags `1662` and `2184` have it in the second actor,
  and not the first.
- There are 21 other reports with neither actor matching the subject. The
  incident subject alone therefore cannot establish kill credit.

This supports first/second actor as attacker/victim in these kill/death
reports. It does not recover precision, weapon, species, assists or XP policy.
The two 164-byte July 30 frame36711 reports have tags606/1165 and do not meet
the owned-kill predicate; their rejection by a kill-specific size filter is not
by itself a gameplay bug.

The layout difference starts after the shared actors. `80803023` has two extra
optional u32s at `+c0/+c4`; its counted contributor block begins at `+c8`
instead of `80803021`'s `+c0`. Their following float, three counted u32 arrays,
and final two u32s are correspondingly shifted by eight native bytes. These
offsets describe native objects, not fixed byte offsets on the bitstream.
Producer/event registration remains unrecovered. The serving decoder retains
all compatible tails and bases attribution only on their identical shared
prefix; it never chooses an ambiguous tail or uses its unknown fields as policy.

### October4: owned death attribution

A native Guardian trial exposed why tag2184 cannot be mandatory for deaths.
Two visually confirmed enemy deaths (frames2341 and3557) carry
`606/1484/1662/2185`. Each consumes1531 bits as80803021 plus five zero padding
bits. The second actor's native+14 equals the subject character; the first is
zero. The actual melee kill3524 has the subject only in the first actor. The
unrelated606/1165 report970 has it in neither actor. Minimal native incidents
and the actual encounter teardown are retained in
`v2/internal/bap/testdata/combat-actor-reports.json` and
`v2/internal/bap/testdata/guardian-death-20261004.json`.

`DecodeCombatIncident` now reads typed context, actors, contributor records and
both complete candidate tails, checking native array bounds and final padding.
All689 retail reports agree with the independent ELF-descriptor audit, including
the one ambiguous report. Mission and Patrol policies share this decoder:
terminal1662 counts a death only with an owned victim;1484/1893 without1662
counts a kill only with an owned attacker. The same character must still match
the admitted DB owner. Precision/primary/XP tag policies remain unchanged.
This removes the old length gates and misadventure-specific tag exception.

### October7: authored combatant identity on Ir Yût's actual death

The fixed Council actor's native kill report6745 (`serial=1df5c9f7`) carries
victim identity `+04=7e1ba541`. This is the FNV-1 hash of
`r1_s2_raid_moon0_major0`, not the base AI's generic `major_wizard_a` hash
`04cea092`. Squad definition `8108e33e` supplies this authored name at candidate
offsets84/184/284 and in their embedded `80801333` records at120/124,
220/224 and320/324. Each candidate references Ir Yût entity `8109621a`.
This supports naming combat identity `+04` **CombatantNameHash**. It is an
authored semantic identity, not a runtime actor handle or sensor index.

The same report's actor `+10=19c57e65` hashes to `cell_1`. Fixed actor config
`8108e2bd` names this member at+a98, identifies `51d22aa9:2:37` at+a88,
and binds squad `51d22aa9:1:36` at+aa8. Squad36's config `8108e3fc` references
definition `8108e33e` at+428. Many other squad definitions use `cell_1`, so this
field alone cannot identify the boss. Its general producer semantics remain
unrecovered; retain `Unknown10` outside this documented join.

The actual kill has the owned character as attacker, zero victim character key,
and native terminal kill tags. Read-only actor sampling separately observed
damage-dead before retirement. That corroborates a true kill; a C06 zero-vitality
or retired report alone still cannot distinguish death from cleanup. C12 does
**not** encode the actor authority generation. Server acceptance must validate
the admitted reporter, active phase/scene and enabled authored actor, then
deduplicate the incident; do not describe those checks as a generation carried
by the report. The name was unique to this squad definition in the current
Crota extract set, not proven globally unique across the game.

Package hashes, offsets, preimages and exact report identity are retained in
`captures/ps3/analysis/20261007-encounter-workflow/ir-yut-combatant-identity.json`;
native death samples are in
`captures/rpcs3/analysis/20261007-crota-review/ir-yut-native-death.json`.

Ghidra's read-only1.24 inspection reconfirmed the contextual type35 dispatch at
00e45664..00e456cc; it does not establish a universal64-bit width. Attacker/victim
semantics are supported by the independent retail corpus and these actual
native deaths, not newly recovered producer names. Tag2184 versus2185 remains
unexplained and no longer decides whether a character died.

The serving lifecycle regression feeds the actual death followed by sensed
Dock cleanup. It must retain dock_combat with encounterInterrupted=true and
must not publish ship-ready. Existing runtime tests also require fresh active
witnesses after respawn. October 4 native acceptance now verifies an actual
1662/2185 death, harmless teardown, ordinary respawn, all five fresh active
witnesses, nine actual kills, ship results and automatic playable Tower arrival.
See [the pinned combat proof](../captures/rpcs3/analysis/20261004-review-repairs/guardian-combat/README.md)
for the exact source, assistance and limits.

## C15: independent reset and slice-transition state machines

All 1,406 C15 bodies in that corpus decode completely as optional `80800c56`,
including its `Extra` (`+200`, `80800c21`) and `Goal` (`+208`, `80800d9e`).
Goal appears during ordinary travel as well as checkpoint resets. The observed
Goal reference byte takes values 1, 2 and 3; it is not a constant.

The native link is established by following the actual builder and callbacks:

1. `0033c098..0033c18c` copies activity-manager `+488/+490` into the outgoing
   C15 snapshot's `+200/+208`. `00338858..00338898` fills those from an activity
   object's `+18/+20`, returned by `001d56d0`.
2. `001da1d4` updates those two records through interface slots `+7c/+84`.
   Interface registration is `003ad438 -> 00156150`; constructor `003ade3c`
   installs vtable `013eca48` at that interface.
3. Those slots resolve through OPDs `0185d628/0185d638` to wrappers
   `0057c458/0057c4b0`, which call **`00391100` for Extra** and
   **`003adf8c` for Goal**. This is not a guessed static schema-to-BSS mapping.

Both machines write their timestamp from `0012fc8c -> 002b9de8`, which reads
the simulation clock's signed tick counter at `(*01ab6710)+c`. Extra records
it on entering phase1; Goal records its own on entering phase1. Extra's timeout
check at `001da274..001da2c4` subtracts that timestamp from the same clock and
compares against converted 120 seconds. These are start ticks, not a shared
operation serial, and they must not be conflated with the outgoing S05 clock.

`WorldResetState.Phase` names this client reset feedback; the separate
`MembershipLoadState.Phase` supplies server control. The accepted ordinary Lair
[reset observation](../progress_logs/2026-10-26-visual-semantics/environment/world-reset-accepted001.json)
joins same-operation feedback2→3→4→0 and server acknowledgements to an actual
enemy-caused wipe and a newly owned, input-responsive player at the checkpoint.
This verifies the feedback role. It does not independently assign a visible
meaning or pixel boundary to each numeric phase.
The same original sequence also supports the distinct
[server-control association](../progress_logs/2026-10-26-visual-semantics/environment/membership-load-phase-accepted001.json):
the received load Phase reaches the native reset machine's control byte, whose
value4 is a completion prerequisite. This is an observational association;
member availability (`Ready`) and isolated control effects remain unverified.

### Extra (`00391100`)

| Client phase | Native behavior |
| --- | --- |
| 0 | If server control byte1 is neither 0 nor 4, copy server byte0 into Extra byte1, record the start tick, enter1; conditionally initiate transition channel `c446e77c` toward1. |
| 1 | Perform the player-side reset action when applicable, advance to2, invoke interface callback `+5c`. The player/action meaning still needs further tracing. |
| 2 | Wait while transition channel `c446e77c` is active and its value differs from1 by at least0.0001; otherwise enter3. |
| 3 | Wait until the deadline below, then enter4. |
| 4 | Wait for server control byte1=4 and `00c07e2c()` returning3 or4, invoke completion callbacks, release the transition channel, return0. |

The byte previously called `extraField1` is therefore copied from the server's
control record, not manufactured from the phase enum. Its wider meaning and
rollover policy are not yet recovered.

The phase3 deadline is precisely:

```text
extra.startTick
  + simulationTicks(1.0)                    // 0012fccc -> 002ba598
  + int(delay * (1000 / activity.tickMS))   // 001da3b8, activity+14
```

`delay` defaults to3.0, but a correctly typed float returned for parameter hash
**`1965982f`** overrides it. The hash assignment is `0028efd8`; the lookup is
`00391344..00391378`. Do not simplify this into a universal four-second sleep:
there are two conversion paths, an override, and separate readiness gates.
No matching parameter entry was found in the inspected extracted Guardian,
Lair, story and destination tag subsets. The parameter's authored name, retail
value and the transition channel's visual meaning remain unresolved.

### Goal (`003adf8c`)

| Client phase | Native behavior |
| --- | --- |
| 0 | On server phase other than0 or3, copy its reference byte/index/hash, record a start tick, enter1. |
| 1 | Wait for `00350a50` and `003509fc`; submit the copied reference through `0035097c`, enter2. |
| 2 | Wait for `00350a8c`'s current slice index to equal the copied index (`00158e1c`), enter3. |
| 3 | Wait for server phase3; if the reset machine is idle, request a missing local avatar through `0072932c`; return0. |

The phase1 helpers require a valid slice index and an active local slice-state
record whose byte1 is not6. The request helper writes index/hash/reference byte
into the slice-set manager (`+3a4/+3a8/+3ac`). The reference byte's precise
meaning remains unknown. Phase2's inspected comparison is the index alone;
this is not permission for the server to omit its own scene/hash validation.

`0072932c` enumerates the local player's simulator slot and requests spawn
kind0 when player+644 has no avatar. The request passes through `003a86c0`
and internal message0x52; handler `003ac354` sets player+0c bit0 and records
the requested kind. The normal spawn tick consumes it through `003a9718`.
Reset completion (`00391100`) also invokes `0072932c`. Restoring an already
idle server load tuple does not execute either completion path. This matters
for transport replacement after a checkpoint with restricted respawns; see
the AI/AJ investigation in `progress_logs/2026-10-06-crotas-end.md`.

### Capture consequences and remaining implementation defects

July 28/connection2's first reset has Extra start tick14502 and Goal14504.
The second has Extra21092 and Goal21095, and Goal reference byte2. Each
machine retains its own start tick through its phases. Extra's start ticks
advance6590 over220.109462 wall seconds, consistent with roughly30Hz in this
trial; no fixed rate should be inferred for every clock domain.

The first reset's Extra1 and Extra2 are distinct logical records in the same
capture frame17403. Goal2 is absent from that observed sequence. The second
reset reports Goal2 and Goal3 together in frame18737. A frame number or one
socket read is not one state-machine step.

The October 4 repair removes both contrary server restrictions. Checkpoint
operations preserve the slice-reference byte and independently bind each
machine's start tick. Coalesced phase-two admission no longer requires equal
ticks; later changes to either operation's identity still fail. Reset,
transition and membership serialization share the typed world-load codecs.
Behavior tests cover unequal ticks, reference bytes1/2/3 and rejection of an
operation changing its reference. This does not extend checkpoint party policy.

The original server-side all-dead producer, multiplayer coordination and S04
Load phases remain unrecovered. Later F34 decoding qualifies four-second
initiation grace for two ordinary Ishtar resets; see the restricted-respawn
controls section below. That capture evidence does not establish universal
retail party-wipe timing.

### October 9: independent reset and transition progress

The ordinary Will300 native wipe reported Extra1/Goal1, then Extra2/Goal3,
then Extra3 alone while Goal3 was still retained. The former primary planner
rejected that valid ordering before Goal0. This matches the independent native
machines above: neither Extra3 nor its own deadline-driven Extra4 requires
world acquisition or Goal0. Goal2/3 likewise does not require Extra2 or a
release report reaching the server first.

The planner now retains the highest witnessed same-operation Extra1..4 and
Goal1..3, then Goal0. It validates each machine's initial proof, tick and
reference before treating lower snapshots as duplicates. Pending progress
cannot bypass owned release/purge, delivered acquisition, exact Current and
State5 convergence, or fresh player admission. After delivered acquisition,
the exact Current, canonical empty Requested and State5 readiness fields
accumulate individually for this one-world operation. Lower, equal-phase and
axis-free retransmissions cannot erase those fields or echo the former unloaded
tuple. Cancellation/new arm discards them; this monotonic policy does not apply
to ordinary travel or a later scene. Extra0 still requires delivered Load4.

Exact native bodies from the failed wipe and a separate primary continuation
are retained in
`captures/ps3/analysis/20261009-checkpoint-release/will-independent-axes.json`.
The latter continuation followed a canceled checkpoint and does not establish
recovery. Tests exercise 420 machine/release/purge interleavings, 144 split
readiness orderings, coalesced reports, lower full snapshots, changed operation
identities and frozen delivery retries. The fixed cd344c69 build subsequently
accepted a real unassisted Will300 death through Extra3, Goal0 with exact
Current/empty Requested/State5, Extra4 and Extra0. The retry persisted scene
epoch2 to3 and cleared interruption. That trial proved the primary reset
progression but then failed when a neighboring public preload was incorrectly
claimed by the old auxiliary expiry receipt.
The sanitized chronology and authored private/public scope are retained in
`captures/rpcs3/analysis/20261009-earth-post-reset-preload/native-sequence.json`.

The correction uses the activity's authored `PrimaryHostsPrivateAreas` policy:
a fresh public Requested can own an auxiliary service while the group's private
Current remains primary context. The admission keeps that public scene index
through later controls and same-lease peer resets. A subsequent private wipe
uses the exact primary Current for checkpoint participation and the separately
validated public scene for auxiliary source withdrawal and reload. Private
controls never authorize auxiliary gameplay; its own public Current must finish
publication. A fresh manager also needs new authentication and delivered primary
acquisition, without old reservations or sensed authority.

Delivered primary completion retires only unbound expired auxiliary history.
Already-bound delayed peers still owe their own Current publication, and the
primary's completed-operation fence continues to absorb late generationless
release masks. Tests cover the captured first C03/full/sparse C15 sequence with
and without prior reset, second-cycle C0e/C20/C24/EOF, different public roles,
failed delivery, early acquisition retries, and foreign-context rejection.
Exact reviewed source and relevant checks are in
`captures/rpcs3/analysis/20261009-earth-post-reset-preload-build/`.
The integrated a9902869 build subsequently passed one ordinary Will300 native
reset and neighboring preload on the unchanged custom LLVM emulator. A real
unassisted death completed Extra3/Goal0/Extra4/Extra0; the fresh service's first
C03/full Current72+Requested88 and sparse owned Requested88 were accepted.
Primary and auxiliary traffic continued for over100 seconds, and ordinary
forward input moved the owned player6.06 metres after respawn. The same session
continued into real combat. This is a solo checkpoint/preload acceptance, not
full strike completion or fireteam proof. The compact witness is
`captures/rpcs3/analysis/20261009-earth-native-recovery/proof.json`.

### October 10: sparse phase-two reset admission

The ordinary SABER285 Mine death sent owned C20 and C19 releases followed by
an initial Extra2/Goal2 C15 with exact Requested128 and Flags3. Both Current
and State were absent from that delta. Requiring an explicit State2 at this
initial admission rejected a valid sparse report. The planner now permits
absent State there, while rejecting any present state other than2. It retains
the exact request/reference/tick, operation, ownership and release fences.
That fix retained the then-observed Goal3/State2/empty-Current acquisition
boundary because the failed sequence had no later Goal3. The October17
Queen capture and native State producer below provide the missing evidence.

The [three original report bodies](../captures/rpcs3/analysis/20261010-saber-mine-sparse-reset/native-reset.json)
and [independent decode](../captures/rpcs3/analysis/20261010-saber-mine-sparse-reset/independent-admission-evidence.json)
bind the regression to the native sequence. Handler tests cover frozen failed
delivery/retry, explicit conflicts, missing release masks and six acquisition
field orders. The reviewed build passes those tests and an old-planner negative
control. Fresh Mine entry and early player-assist attachment are qualified
separately; actual reset recovery on this build remains pending.

### October 17: acquisition State is a timed status

Queen215's actual death produces same-operation Goal3, exact Requested32,
Flags6 and a canonical empty Current, followed by sparse State3 and State4.
It never reports State2. The server remains at Load2/Goal2 because its exact
State2 acquisition condition cannot accept that native sequence.

C15's State comes from slice-set manager `+0x1d2`: `003509d8` returns that
manager's `+0x90` snapshot and `0033bde0` copies snapshot `+0x142`.
`00352138`, `003525f0` and `003536f8` compute statuses2/3/4 from remaining
time and readiness conditions; they are not three mandatory acknowledgement
steps. `003557a8` separately swaps the current/requested records and selects
completed status5, subject to its own minimum-delay gate. The independently
scoped Goal3 still proves that `003adf8c` submitted the target and observed
its slice index through `00350a8c`/`00158e1c`.

The supported acquisition status set is therefore explicitly2/3/4 within an
already begun, same-operation Goal3 handshake, retaining exact scene/hash,
request, initial generation, release, purge and empty-Current checks. This does not
qualify absent/idle/completed statuses or alter sparse initial admission.
The [native trace and code provenance](../progress_logs/2026-10-17-darkness-implementation/shared-re/queen-checkpoint-acquisition.json)
record the acquisition evidence. Once that exact unloaded target has been
acquired, a nonzero requested-transition version may change within the retained
target and Extra/Goal operation. Its member `GroupStates` version follows the
accepted report; omitted State preserves readiness. This version is separate
from the reset clocks and player readiness; see
[the native producer contract](bubble-transitions.md#captured-sequence).

### October 17: solo Queen public-world reset acceptance

Candidate24 completed one NPC-caused Queen's Ransom Citadel death and reset.
The native probe observed ON, countdown, OFF and ON again. The primary's
State3 received target-member Ready, and a fresh normally issued world service
received the complete admission and scene baseline after the old world
transports closed. Primary and fresh world then reported exact Current32,
empty Requested and State5. The primary supplied fresh C11/map4 and F12
sequence1 for load epoch1 with Ready+Started and raw0A false, followed by
delivered Load4 and its own Extra0. Ordinary post-reset input moved the same
owned player 0.944 metres with continued primary and world traffic.

The frozen database contains one death and exactly one `strike.checkpoint.retry`,
advancing Citadel scene epoch 2 to 3 and clearing `interrupted` and `needsRestore`.
Known travel used guarded position hops; enemy exposure and post-reset movement
used ordinary input. The bounded travel health helper issued no writes and had
ended before exposure. This accepts one solo recovery and rearm cycle, with no
full-mission or repeated-cycle claim. Flags6 remained unchanged through this
recovery; the same-target Flags6→7 retry seen on candidate23 remains covered by
the independent native producer contract and offline regressions. This positive
does not isolate the cause among the accumulated fixes. The
[independent native review](../progress_logs/2026-10-17-darkness-implementation/shared-runtime/native-diagnostics/queen24-native-review/receipt.json)
joins the exact wire, database, probes, control and trial limitations.

## Door arguments: repeated commands, not a boolean enum

Adding the already recovered type34 dynamic-body wire handling to the offline
reader allows 3,378 family4 and 1,576 family40 authoritative prefixes to be
inspected without failures. These are prefix counts, not complete sensed-tail
round trips. `8080279a` is three repeated signed32/signed32/float32 triplets.
Across the corpus their first integers range0..71, second integers0..2, and
floats0..1.

July 30/connection13 object `c5394763:4:32`, named
`taken_invasion_party[2].taken_area_fx_object` in the authored catalog, repeats
the following third-triplet cycle while its first two triplets remain unchanged:

```text
S05 clock 1765: [1, 0, 0.4]   1780: [2, 0, 0.6]   1795: [3, 0, 0.9]
          1956: [4, 0, 0.0]
          2096: [5, 0, 0.4]   2111: [6, 0, 0.6]   2126: [7, 0, 0.9]
          2237: [8, 0, 0.0]
          2297: [9, 0, 0.4]   2312: [10,0, 0.6]   2327: [11,0, 0.9]
```

Connection16's `972b0f9c:4:1`, catalog name `taken_fx_objects[1]`, advances that
integer from5 through71 even with the float unchanged at0; most updates are20
S05 ticks apart. These are FX objects using the same schema as the door controls,
which rules out a door-specific enum for this shared layout.

The original PS3 1.24 consumer is now recovered. `005bbea4` reads dynamic
argument `8080279a` and compares each channel's first integer against its
retained revision. A strictly newer revision invokes that channel's setter.
A strictly newer second integer selects the immediate update path: the setter
copies the target into the current value as well, bypassing interpolation.
The three setters (`005ba948`, `005ba7a0`, `005ba408`) clamp targets to 0..1.
The fields are now named `Channel0Revision`, `Channel0ImmediateRevision`,
`Channel0Target`, and the corresponding channel1/channel2 fields. Numeric
channel names are deliberate: their purpose depends on the authored device;
this does not establish a universal power/position/door-open mapping.

Sensed builder `005bc0a4` returns the retained revisions **and target values**
in `80802a74`. Its floats are not the device's current interpolated values.
Therefore a sensed target of1 does not prove that a bridge has finished
forming or a door has finished opening. The native current/target pairs are
+78/+80, +2d8/+2e0, and +190/+198; revision pairs are at+3e0, +3e8 and+3f0.
These are native component offsets, not wire offsets. Read-only inspection of
the spawned Crota entrance sigil resolved this component through its authored
`80800568` interface. No game memory patch was needed to recover the consumer.

The Warmind and Lair updates thus supply a new channel2 revision and normalized
target. Their visible door behavior remains the evidence for each specific
object's target direction. This does not independently validate the separate
hangar door26 write. See [object/interaction evidence](mission-player-interaction-state.md).

## Restricted-respawn native controls

October17 read-only native and original-capture evidence establishes the shared
control, independently of checkpoint eligibility. F34/class80800680 authority
808004a4 starts at component+108. Boolean0 at+108 enables predicate00391574
only when the current map (`0014b560`/`0014dcf4`) equals F16 MapBubble
(`00c08078`, component+114). That predicate selects the Darkness respawn delay
11fec628 in00395388 and Darkness revive delayd0fb01b3 in003954e8.
Normal/co-op delay parameters and the Boolean activity variables
`join_in_progress_dead`/`join_in_progress_dead_always` are additional inputs.

The [Root222 MapBubble control](../progress_logs/2026-10-26-visual-semantics/environment/lifetime-mapbubble-accepted001.json)
verifies this map-applicability input in the living Refinery. At Current152/map19,
MapBubble19→21→19 makes the restriction skull present→absent→present while the
complete F34 record stays true and byte-identical. Only the MapBubble leaf
changes in the complete F16 records, and A2 restores the original record. This
does not establish death timing, map21 traversal, spawn behavior or other lifetime
fields. Lighting, area-banner, DeployGhost prompt and tutorial differences remain
unattributed and excluded. Actual wire sequences differ from the API's captured
prewriter sequence metadata; the linked final-trace addendum preserves that
distinction and the earlier reviewed trace prefix.
The native join path combines the former with this predicate; the latter
applies independently. The understood Go field is now
`HardWipeState.RespawnRestricted`, formerly `Unknown00`; this changes no wire
layout. Boolean1 and the standalone enum retain their unknown names.

The separate F16 `PhaseIndex` has a [qualified source notification
route](../progress_logs/2026-10-26-visual-semantics/environment/lifetime-consumers049/consumer-review049.json).
After copying the complete authority, callback `00c0f740` invokes interface
`+60` only when the previous index differs from `-1` and the received index
changes. The concrete method `0057c340 -> 003960d8` refreshes existing F34 policy
and can request player spawning. It receives neither index as an argument. This
does not establish a phase-array lookup or numeric phase labels. `PhaseHash`
remains qualified only through its getter into snapshot metadata.

The separate incoming `ActivityPhaseIncident` (S12 event2938/schema8080048e)
has a [typed native context and matching role](../progress_logs/2026-10-26-visual-semantics/environment/activity-phase-incident059/proposal059.json).
Default payload type18 copies its ActivityIndex and PhaseHash into incident
context and compares them with optional criteria. The criteria use `-1` and
`811c9dc5` as wildcards; these are not payload meanings. This source route is
conditional on the registered service/override and type-mask gates. No actual
matcher invocation, authored downstream action or visible response is qualified.

The [guarded spawn-request consumer](../progress_logs/2026-10-26-visual-semantics/infrastructure/phase-index-spawn001/source-proposal001.json)
requires effective Boolean key `6fe14f01=true`, a selected local player without
an avatar, and separate predicate `0071aba4=false`. Internal action `0x52`,
subtype3, reaches registered handler `003ac354`, which validates the full player
datum, repeats the absent-avatar guard and records pending spawn kind3. The
ordinary spawn tick maps that request to its internal mode3 before placement
and creation. This is a conditional request path, not an observed avatar effect.
Missing, wrong-type or false effective lookup skips this request. The accepted
Council S01 omits the key, but native defaults and F16 overlays can contribute
to the effective map; its actual value there remains unmeasured.

F16 `Source` separately feeds a configured pending transition record through
interface `+40`, alongside `Unknown4D8` and `Unknown4E4`. With the configured map
already current, a valid reference that excludes the selected local-player unit
contributes the transition-request condition; null Source skips that predicate
branch. A current-map mismatch independently requests transition. The guarded
update eventually passes the configured destination/key to `0035097c`.
This is distinct from F6 movie eligibility. Authored target/reference provenance
and an independent rendered transition remain pending; no field rename or live
write follows from this source contract.

The predicate does not test F16 Initial/Playing. An idle timer likewise does
not clear restriction: the old `idleHardWipeState` set Boolean0 true. Explicit
Boolean0 false makes the predicate false during reset/readmission; fresh owned
readiness and intended live policy must govern rearm. With Boolean0 retained
true, map mismatch clears the predicate only until map equality returns.
This is not a terminal cleanup latch.

Readiness is scoped to the actual admitted Current and the committed membership
load epoch echoed by C06, not the script's scene counter. A valid native Started
report can arrive before Current: the Queen trial observed this ordering by
2.829 ms, with no later repeated report. Requiring every Started sequence to
follow constructor initialization stranded that arrival. The shared handler now
retains an actually committed target report when the source map already has its
own readiness proof and the report advances the existing native sequence domain.
Only the next matching Current and completed constructor may consume it. This
supports repeated visits; it is not a first-visit exception. Scripted sequence
resets still require their existing whole-written load receipt. Withdrawal,
replacement and reset cannot inherit an old arrival. See the
[native negative](../progress_logs/2026-10-17-darkness-implementation/venus-mars-story/native-queen/candidate2-negative.json)
and [ordering review](../progress_logs/2026-10-17-darkness-implementation/shared-re/ordering-review.json).

Boolean1 at+109 gates a separate outside-map status:
`Boolean0 && !00391574 && Boolean1`. Matching-map restriction flows through
activity status+5d to HUD model+2f3d; outside-map status flows through+60 to
HUD+2f41. Exact widget wording still needs native observation. The timer's
Running Boolean is at+10c and is read by00c07c54. Earlier notes called this
the standalone enum getter; that was incorrect. Schema80800ab3 independently
confirms the timer layout. The actual standalone enum at+10a remains unknown.
Native00392820 copies Boolean0, Timer.Running and the remaining/total floats
independently into its cached timer structure. The first copied byte is not
proof of a renderer-enable condition or a reason to turn restriction on for
an otherwise unrestricted forced encounter failure.

MapBubble has no identified direct spawn consumer in this bounded trace.
Spawn-weight preference uses separate authority+4c4 (`Unknown4C4`);
named-spawn slice/name use+4c8/+4cc and00c0849c/003a9718. Specific incorrect
Playing map publications can therefore be repaired while preserving phase,
objective destination and every spawn field, followed by targeted native
travel/death/readmission validation; this does not justify broad lifetime
normalization.

Original July28 Ishtar has two F34 starts with40 remaining ticks, followed
by client reset reports4.107/4.319seconds later. This supports four-second
initiation grace for those ordinary-story resets, separately from30-second
strike respawn delay; it is not universal retail party-wipe timing. Original
June16 Dark Within combines Boolean0 true and lifetime map8 before client
Current64 entry, before the later Ghost door interaction. Exact records,
hashes, ELF provenance and limits are retained in
[the native control report](../progress_logs/2026-10-17-darkness-implementation/shared-re/README.md)
and [original change history](../progress_logs/2026-10-17-darkness-implementation/shared-re/hardware-f34-history.json).

## Mission timing: preserve separate mechanisms

Checkpoint support is registered on `activityDefinition.Checkpoints` in
`v2/internal/bap/activity_definitions.go` (with the raid definitions constructed
in `crotas_end.go`). The policy supplies eligible scenes/phases, entry scene
metadata, admitted-roster authority, retry event, countdown, scene generator and
reset callback. `checkpoint_definition.go` resolves admission/wipe controller
identities from that activity's authored catalog. Shared transport, combat and
startup handlers consult this capability rather than strike/raid names.

The common unload/rejoin state machine lives in `checkpoint*.go`, with request
routing in `mission_checkpoint_transport.go` and ownership checks in
`mission_checkpoint_hooks.go`. Encounter constructors still own their authored
sensor state. An absent policy or unlisted scene/phase does not enable recovery.
Managed activities additionally require receipt-complete native restriction in
the current admitted life. A shared story wipe requires every exact admitted
current life in the same native scene to be positively dead; an unknown,
replacement, disconnected or unready admission cannot supply that proof. Each
remaining participant completes its own reset and fresh readiness before one
shared retry. A precommit revive clears every published countdown before its
marked cancellation resumes the unchanged live encounter. Nil restriction
policies preserve the earlier unmanaged behavior, including Crota's solo
qualification. Candidate19 has native acceptance for the first same-room
shared wipe, reset, rearm and post-retry control, as detailed under
[paired primary reset envelopes](#paired-primary-reset-envelopes-and-player-proof).
Normal production24 additionally accepted actual Revive with control and
split-map ordinary respawn/regroup; production25 accepted the promoted guest's
first new death and recovery. The stronger all-dead incompatible-map fallback
and precommit shared-countdown cancellation retain offline coverage without a
native acceptance claim. Crota's four-second countdown is
reconstructed policy, not recovered retail party-wipe timing.

A shared room has one canonical simulator, not one simulator per view. The
recipient's authenticated identity, the room's simulator identity, and that
recipient's committed view acquisition are distinct proofs. Before a party
countdown, validate every admitted recipient and the canonical owner projection.
A transiently unready server-side ownership transfer retains the qualified
one-shot death for retry instead of disconnecting the guest or publishing only
half the countdown. A queued, unwritten countdown cannot be retagged after
owner departure; retire its stale receipt and reprepare against the normal
revoke/grant result. A newer revive cancels it without reconstructing the scene.

A guest's whole-written view acquisition does not grant shared simulation
permission. The server continuation tests exercise actual membership publication
with the guest's local simulation disabled. Candidate19 also confirms the
native view recipient's C19-only release and completed reset; this does not
grant that guest simulator authority. The earlier
[paired ownership review](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/pair12-independent-review/final-review.json)
records the source and offline boundaries.

Restriction policy receives each participant's own admitted Current and the
shared earned encounter state separately. A peer's advance or backtrack must
not change a stationary player's geographic restriction. A qualified death
records a unique local checkpoint target from that Current and earned phase;
the retry reconstructs that target only after the actual reset completes.
Ordinary revival and explicit Resume retire transient target/interruption
metadata while preserving earned gates. Forced mission failure retains its
separate required-reset semantics.

If every admitted participant is positively dead but their native scenes
cannot share a checkpoint retry, the server explicitly clears restriction for
each one after the durable lifecycle event succeeds. This permits ordinary
respawn and regrouping rather than inventing a cross-map reset. The temporary
clear is bound to the exact admission, life and Current occurrence, and lasts
until fresh respawn/readiness. A→B→A travel cannot reuse an old death witness
or frozen clear receipt. See the
[participant-local recovery review](../progress_logs/2026-10-17-darkness-implementation/shared-runtime/native-diagnostics/local-checkpoint-final-review-follow-up.json)
and [split-party review](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/split-party-fallback-final-review.json).

Managed checkpoint activities may receive a personal death or respawn on the
current-world service without a matching primary incident. That service remains
an evidence source: an exact
authenticated lease, character, current scene, primary admission and load epoch
must join it to the owned primary. Only the primary can dispatch checkpoint
lifecycle events. Canonical statistics and lifecycle receipts deduplicate world
and attached reports separately. Ordinary unrestricted world deaths remain
statistics-only; unsupported/non-checkpoint primary adapters retain their
existing personal behavior.

Do not assume C12 precedes or follows primary F12. Original June16 hardware
has world death and respawn incidents before their matching primary reports;
Queen's October17 native death has the opposite order. Ready and Started stay
true while dead. The incident-correlated raw `PlayerCore.Unknown0A` transition
corroborates this bounded join; it is not a recovered general-purpose native
getter. Hardware primary `PlayerState.CharacterKey` is zero, so identity comes
from the owned sensor and authenticated JoinIdentity, not that sensed field.
Exact original rows and limits are in
[the hardware lifecycle receipt](../progress_logs/2026-10-17-darkness-implementation/shared-re/hardware-player-lifecycle-flags.json).

One scoped incident can wait through unrelated alive F12 updates and failed
statistics/countdown writes without a repeated native incident. A positive
respawn or admission/current/reset scope change retires it. A world respawn
requires a newer matching primary live report than the consumed death; after
the clear receipt, that already received live report admits the next life.
The bridge rechecks effective received restriction before death dispatch,
including a policy boundary that changes while the incident waits.

An already armed checkpoint retains its trusted primary respawn through the
existing exact controller/core/generation owner even when a current F12 is
unavailable. It records the newer clear before retrying a failed countdown.
Canonical lifecycle receipts reject historical respawns before they can affect
a later armed death. World-origin evidence keeps the additional primary F12
corroboration above.

Shared scene observation belongs to each admitted primary's actual Current
occurrence and native reset epoch. Repeated feedback from a participant still
in its previous bubble must not replay that arrival after a peer advances the
shared script. Matching-scene arrivals are consumed too; actual backtracking,
fresh readmission and checkpoint reset remain new observations. Interrupted
scripts retain the arrival until cancellation or retry makes it eligible.
Scene readiness is a pure check and may precede the final load acknowledgement;
it must not consume the early Started proof needed by later constructors or
the stricter restriction publication gate. A personal respawn with unchanged
native Current preserves the survivor's shared scene and earned state.
Actual Current changes also capture a scene-specific F12 freshness floor.
An ordinary excursion and return cannot reuse a predeparture matching-map
report, including an excursion before the original observation was consumed.
Exact bound early-Started evidence can retain its prior floor without consuming
constructor readiness. A reset epoch restarts this floor even when Current is
unchanged. Duplicate Current reports do not raise it.

Explicit same-core Resume is a separate local reconstruction demand. It captures
its floor before the durable Resume event, so a one-shot Started arriving during
Dispatch remains usable. Successful Resume with a new or unobserved manager
needs no additional floor. Neither shared observationEpoch nor a peer's Resume
can make an unchanged manager replay a consumed arrival. Scene reconstruction
uses initialized Current and matching local-epoch Ready/Started; it does not
depend on the stricter B0 publication floor or a script-specific ready flag.
The [final source freeze](../progress_logs/2026-10-17-darkness-implementation/shared-runtime/scene-observation/regression-source-manifest-final.json)
records the cold/restore repair following the initial
[source and race review](../progress_logs/2026-10-17-darkness-implementation/shared-re/scene-observation-validation-review.json).
Combined validation and paired native acceptance remain separate gates.

There are at least three distinct mechanisms, which should not share one
mission wall-clock timer:

- Native checkpoint state-machine ticks and readiness gates, recovered above.
- Family5 authored sequence activation clocks. The existing concrete consumer
  `00c8e164` reacts to a changed marker; `00c8d988` computes elapsed activity
  time. Mode2 bypasses the expiry test, not elapsed-time advancement. See
  `progress_logs/2026-09-17-sequence-clock-consumer.md`.
- Server-published performance commands and argument lists. July 30 Guardian
  `fc0e45a3:40:125` starts its command at clock1624, publishes argument
  `100e2b1d` at1665, then retains that argument while appending `7a3e66d9`,
  `5429fb79`, and `72f6a4a4` at1837/1907/1915. These are **server outputs**,
  not evidence of client completion callbacks or an authored duration table.

The package's `nux_ghost` performance descriptor binds actor
`fc0e45a3:2:95`; its nearby relative-name offset is not a duration. This pass
did not recover an authored source for Guardian's 2.3/5.3/etc. delays or
Restoration's 28/30/36-second mission stages. A safe next replacement must
identify each start input, consumer completion/readiness condition, and clock
domain, then compare multiple capture histories. Similar observed delays alone
do not establish a general timing policy.

## Applied-hit weapon categories

Combat context `80803024+4b` carries the actual hit's classification tags,
separately from the attacker set at `+44` and victim set at `+52`. Native health
processing `0044837c -> 00464164 -> 00463180` decompresses hit context `+28`
through `0044cf88`, then copies its 32-byte set to context `+2e4` at
`00463798..004637b4`. Both combat serializers (`00e5a008`, `00e59c50`) publish
that same set at fixed `+4b`; the two compatible tail schemas do not affect it.
Attack-description tags enter hit `+28` through `00441f68` and the union helper
`0044d02c`. This is attack attribution, not a weapon-slot inference.

Global `01aa47f0` resolves installed `80aac384` (`808006ba`). Its 221-entry
dictionary has `0314a289`, FNV1 of `shotgun`, at index 80, and its authored
`weapon` set includes that index. Encoder `0027f630` publishes 13 direct flags
and 12 bounded category selectors in 55 bits of seven-byte storage. Shotgun
is selector 68 at bits 13 through 19. `missionShotgunWeaponKill` requires an
owned terminal kill and validates the fixed compact set before crediting it.

[The compact native contract](../captures/ps3/analysis/20261008-strike-inventory/combat-attack-tags.json)
includes the dictionary, ranges, producer joins and captured melee/primary
comparisons. The positive policy fixture substitutes the source-derived shotgun
category into an independently decoded owned terminal report; it is not an
actual shotgun final-blow capture. Ordinary strike validation should retain
such a capture when available. Incident tags `1165` and `1167` remain unnamed.

### Paired primary reset envelopes and player proof

Native C08 `UnknownHeader` carries a mutable selected-client sender bitmask;
it is not a schema selector or reset epoch. The paired capture uses nonzero
values on ordinary C11/C15/C06 and entity controls. Checkpoint and private
auxiliary handlers retain that opaque word and validate the admitted service,
core, generation, operation and decoded source instead. Its narrower peer-bit
meaning remains unresolved; this does not authorize another manager's input.

Reset recipient and simulator are separate identities. The canonical simulator
qualified immediately before reset owes C20 authored-source abdication. A
view-only recipient can send C19 held-actor abandonment without C20, as the
actual paired capture demonstrates. C19 contributions are independently
optional, not a completion terminator: absence does not prove zero held actors,
and the server allocation bitmap is not native eligibility. Received Seen19/
Seen20 remain factual; only actually received matching-source mask bits are
purged. Normal later ownership migration cannot retrofit another C20 obligation.

Only the first new load-epoch scene publication invalidates old player proof.
A fresh own F12 can precede sparse Goal0 and must survive a later same-epoch
scene echo and a failed write. Final readiness still requires its admitted load
epoch, native live-core condition, C11 agreement and the armed target's exact
resource-map (`Current.Index >> 3`); matching C11/F12 from another map cannot
release the shared retry. The earlier candidate14c stalled prefix has no
Extra0; its corrected offline replay and target-map checks are recorded in the
[source and validation follow-up](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/pair-native-envelope-recovery.md)
and [target-map validation receipt](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/checkpoint-player-target-validation.json).

Candidate19's actual Dark Within same-room wipe now completes those native
gates. After two NPC-caused deaths, the canonical host sent C20 plus C19 and
the view-only guest sent C19 without C20; the delivered S18 masks matched their
received contributions. Both clients reported Current−1→64, their own fresh
F12 epoch1/sequence1 with map8 Ready+Started and raw0A false, then actual Extra0
for epoch1. The database contains exactly one `strike.checkpoint.retry`
(journal26, lunar/epoch4), two death reports and final revision27 with
`interrupted=false`. Both native probes observed ON→four-second countdown→OFF→ON,
and ordinary post-retry input moved both owned players. The
[independent first-wipe receipt](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/pair19-first-shared-wipe/receipt.json)
joins the frozen wire, consistent database, native probes and measured control.
This accepts the first shared wipe only. A later centered guest/SIM Square hold
within1.258m produced no Ghost prompt, incident or progress after that retry.
The delivered object/filter/token state matched cold entry, including object
generation1 after the prior object had acknowledged generation1. The earlier
[view-limited comparison](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/pair19-postretry-ghost-review.json)
is historical; the centered failure and complete sensed-record survey are
joined in the [object lifetime contract](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/object-lifetime-generation/generation-contract.json).

Native002151d0/00215b2c require a strictly increasing signed generation to
retire/create a networked fixed-object lifetime. Checkpoint reconstruction now
allocates one value above the delivered/qualified prior floor per full F4 key,
joins only numeric maxima across recipients, and freezes that value through
Initial, retry, whole-write Reset and later scene publication. Disabled and
later-enabled objects use the same allocator; ordinary refresh retains its
current lifetime. Signed exhaustion rejects instead of wrapping. Private legacy
Ghost/array consumers compare the actual published generation. Candidate21 then
passed the targeted paired retry and restored-object gate. Read-only probes
before death and immediately after both actual Extra0 reports show authority
generation1→2, sensed generation2 and new bound entities on both clients. The
host's sensed-live flag remained true and the guest's remained false; both had
bound entities before and after reset. The host then received a real Deploy
Ghost prompt, held Square, emitted new owned2934/2805 incidents and generation2
F4 interaction facts, and walked through the raised shutter. The consistent
database retains two deaths, exactly one `strike.checkpoint.retry`, and the
newly earned Ghost facts. The [independent native review](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/pair21-first-reset-object-review/receipt.json)
joins the applied probes, original wire, database and control evidence. No
predeparture applied entity/generation read exists for candidate19, so this
accepts the repaired behavior without claiming generation was its sole cause.
Normal production24 subsequently demonstrated Revive in the same room followed
by ordinary movement, and ordinary respawn of the restricted player in a 64/48
split while the peer remained alive. The
[remaining-party receipt](../progress_logs/2026-10-17-darkness-implementation/shared-party/native-production24-remaining/receipt.json)
keeps those results separate from all-dead incompatible-map fallback and
precommit shared-countdown cancellation, which retain offline coverage without
a native acceptance claim.

Solo promotion retains the admitted native slot. EOF retires connected
authority but does not release a reservation. C0d must come from the exact
current host/core and room generation, match the departed hardware, and echo a
successfully written host serial that is fresh for that reservation. Transport
preparation reserves a separate serial floor; a renewed reservation follows
older prepared serials without changing the logical room revision used by
frozen withdrawal receipts. A stale client roster can ignore only an
authenticated former primary whose reservation is released and whose departure
reached the survivor's written membership. Unknown, live, pending or renewed
participants still veto solo recovery. The
[offline promotion review](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/production24-promotion-independent/validation-review.json)
joins the source and receipt regressions. Normal production25 then passed the
promoted guest's first new Thrall-caused death and recovery. Actual Change
Character by the former leader led to C0d generation2/revision93 and written
membership masks2/2/2; the survivor retained slot 1. Its own fresh F12
epoch1/map8, Current64/State5 and actual Extra0 preceded native restriction
rearm. The database contains one death report and one checkpoint retry, with
`interrupted=false`; ordinary input moved the recovered player 1.163m. The
[independent native review](../progress_logs/2026-10-17-darkness-implementation/shared-runtime/native-diagnostics/promotion25-native-review/receipt.json)
joins full sensed records, written membership, database and control evidence.
The main report naturally became sole 41.857s before this death, so the stale
two-account report exception remains independently exercised offline rather
than isolated by this native pass. The former host emulator/Main stayed
running through the freeze; its departure screenshot shows loading, not a
settled character-select menu. This accepts one promoted recovery, not full
mission or repeated-reset parity.

Fresh Dark Within managers can project explicitly selected earned console,
door, objective and lifetime authority after their own admitted scene/player
proof. The [late-join regressions](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/legacy-latejoin-restore/validation.json)
verify this wire-state projection, frozen-write recovery and unchanged earned
runtime; they do not establish physical fresh-manager parity. Ordinary
transport replacement retains its existing typed authority. Reusing a saved
mission ID in a new process remains a private diagnostic fixture, not a
production restart/re-entry feature.

That private candidate24 fixture kept the shutter closed in both paired and
solo admission, despite the F4 controller's channel2 current and target both
reaching1. The measured controller device `80aad787` is distinct from physical
shutter device `80ce10d3`, although both name the same authored group. Native
group forwarding updates a destination device only when that physical entity's
own authority bit is set. The physical device's current/target and authority
were not measured; an unready controller motion wrapper is not itself a cause.
The [bounded source review](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/solo24-physical-door-group/receipt.json)
does not justify an immediate/revision/delay change or sequence replay. An
actual fresh participant joining a live canonical runtime has not demonstrated
this physical failure or a physical pass; the
[applicability closure](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/legacy-latejoin-restore/native-candidate24-earned-door/applicability.json)
keeps that boundary separate from candidate21's accepted normal Ghost passage.
