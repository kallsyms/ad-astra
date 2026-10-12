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
boolean, and three seven-byte `808040fe` arrays. Field names beyond the shared
incident header remain unresolved; in particular the optional float is **not**
established as damage or XP.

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

The server-side all-dead predicate, multiplayer coordination, S04 Load phases,
and the separate four-second solo-wipe initiation policy remain unrecovered.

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
Acquisition still requires Goal3, explicit State2 and empty Current; no later
Goal3 was captured in the failed sequence to justify changing that boundary.

The [three original report bodies](../captures/rpcs3/analysis/20261010-saber-mine-sparse-reset/native-reset.json)
and [independent decode](../captures/rpcs3/analysis/20261010-saber-mine-sparse-reset/independent-admission-evidence.json)
bind the regression to the native sequence. Handler tests cover frozen failed
delivery/retry, explicit conflicts, missing release masks and six acquisition
field orders. The reviewed build passes those tests and an old-planner negative
control. Fresh Mine entry and early player-assist attachment are qualified
separately; actual reset recovery on this build remains pending.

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

## Mission timing: preserve separate mechanisms

Checkpoint support is registered on `activityDefinition.Checkpoints` in
`v2/internal/bap/activity_definitions.go` (with the raid definitions constructed
in `crotas_end.go`). The policy supplies eligible scenes/phases, entry scene
metadata, solo-roster authority, retry event, countdown, scene generator and
reset callback. `checkpoint_definition.go` resolves admission/wipe controller
identities from that activity's authored catalog. Shared transport, combat and
startup handlers consult this capability rather than strike/raid names.

The common unload/rejoin state machine lives in `checkpoint*.go`, with request
routing in `mission_checkpoint_transport.go` and ownership checks in
`mission_checkpoint_hooks.go`. Encounter constructors still own their authored
sensor state. An absent policy or unlisted scene/phase does not enable recovery;
the existing verified-solo restriction remains. Crota's four-second countdown
is reconstructed policy, not recovered retail party-wipe timing.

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
