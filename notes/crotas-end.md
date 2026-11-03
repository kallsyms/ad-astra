# Crota’s End: PS3 implementation evidence

Encounter loot, weekly claims, overflow delivery and their current limits are documented in [Crota rewards](crotas-end-rewards.md).

The target is the original Taken King-era normal/hard raid (levels 30/33).
The Age of Triumph and Destiny 2 revisions are not installed PS3 content.
Registration, admission, the entrance/Abyss route, and initial Lens bridge
mechanics are implemented and have native validation below. A targeted Bridge-entry
trial also completed all three far-bank defense waves (18 real kills, no deaths)
and advanced to the Hall. A Hall-entry trial verified both Shrieker kills,
physical barrier release and passage into Council despite an expired chest.
Council's native Liturgy killed an unassisted player and triggered a fresh
encounter attempt. An actual Ir Yût kill now advances through cleanup to Finale;
Swordbearer kills, Sword and Chalice pickups, an Ogre pair and solo Finale
retry have native acceptance. Native shield breaks, recovery and cumulative Sword
damage are accepted. An October8 terminal-path trial lowered Crota's body to1%
with explicit user authorization, then used ordinary gunfire and a Sword hit to
verify his real death report, Finale loot, weekly credit, checkpoint clearing,
results and return to orbit. This is not a full-health raid clear. See
`captures/rpcs3/analysis/20261007-crota-review/crota-terminal-acceptance.json`.
Ordinary Director Resume5 has passed; fresh/Restart UI acceptance remains separate.
See `captures/rpcs3/analysis/20261007-crota-review/bridge-quota-wave-acceptance.json`.

## Encounter recovery invariants

Squad depletion uses exhaustion of every template's current spawn quota,
within the acknowledged current authority generation and observation lifetime.
Sparse deltas retain omitted generation and quota fields. The reference-matched
member count is not total living population and does not gate completion. Field 7 is AI alertness, not a death signal; the Bridge Wizard captures
include a real kill with no alertness transition. Consumed quota is not kill
credit: failed spawns and some cleanup paths can also consume it. Combat
incidents remain the source of kill statistics. See the quota evidence below
for the remaining distance-unload validation limit.

BAP-only primary replacement reconstructs the native sensor manager even
within the same encounter attempt. AF, AH and AJ each reset Swordbearer and
Gatekeeper report sequences to1; AF retains scene epoch3. See
`captures/rpcs3/analysis/20261007-crota-review/reconnect-sequence-reset.json`.
The server therefore versions observation receipts separately from scene
attempts. Validated replacement clears squad activity witnesses and plate/totem
occupancy, retaining built segments, earned defeats, phase and Abyss defense
progress. The replacement's empty baseline retracts an unheld bridge after
scene initialization, even if empty monitors send no feedback. Duplicate joins do not
reset this observation lifetime, and retired sockets cannot supply raid input.

Totem expiry sets the mission's durable `checkpointRequired` flag. An
individual resurrection cannot cancel that reset or resume a latched wipe;
the ordinary checkpoint unload/rejoin clears the flag. The native possibility
of resurrection before the four-second reset has not been demonstrated; the
server's accepted event path is covered offline.

Shared mission deadlines retry failed event commits and pending publications
with the same durable event identity and bounded exponential backoff (1–30
seconds). Superseding deadlines, retirement and unavailable required streams
stop stale delivery. This prevents a transient failure from requiring unrelated
player traffic to restart bridge progression.

## Authored content

The registered `8108e004` scenario (`moon_hive_raid1`) contains the following
phase order. These are scenario phase hashes, not interchangeable with the
Director’s checkpoint selector hashes.

| Phase | Scenario hash | Map slot | Encounter registry | Objective index in `f8b8a075` |
| --- | --- | --- | --- | --- |
| Hellmouth descent | `904f3e56` | 2 | `f8b8a075` | 11 |
| Abyss | `4515d38f` | 0 | `f72adf7f` | 22 |
| Bridge | `e97ca5af` | 4 | `94b164df` | 27 |
| Shrieker hallway | `d322d2e9` | 4 | `d60047f1` | 30 |
| Ir Yût/council | `128739e1` | 4 | `51d22aa9` | 33 |
| Crota/finale | `85f2c86d` | 4 | `cbf226c5` | 37 |

The destination has fifteen map slots; only 0, 2 and 4 have raid states.
The ambient companion is `810a0003`. The raid's common registry `24c67333`
has scoreboard0, wipe1, timer2, lifetime3 and players4–19, with no tutorial
controller. Admission must resolve this authored layout instead of assuming
story registry `4786c0e0` and first player5.

Normal activity `1836893116` is active Director node15; hard `1836893119` is
node16. Both nodes use authored activity identifier `moon_raid_1` (relative
string at node record+2c in80a60d9f), distinct from the scenario name
`moon_hive_raid1`. Selected-character slots477–482 and483–488 respectively map their
six checkpoint selectors. The first selector is `acbd7f9a`, distinct from
the opening scenario phase hash. The normal/hard completion flags are slots
106/107; setting those is not a substitute for owning a checkpoint.

Director tag80a60d9f (SHA256
`9081ce0817fb51efaa5f6c8bcf2fa96bd2864e6768c704f043dc765c0c10ed48`)
contains two six-element808017f8 arrays, eight bytes per entry. Normal records
at14de0 use runtime flags0931–0936; hard records at14e30 use0937–093c. Each is
`uint32 selector; uint16 primaryUnlockID; uint16 alternateUnlockID`, with
alternateUnlockID=ffff. Native00c3d6fc accepts either enabled ID;
00c3d7d4 chooses the alternate ID for its alternate-checkpoint condition.
Selectors after the entrance are4515d38f/e97ca5af/d322d2e9/128739e1/85f2c86d,
matching the five later phase hashes. Only the entrance selector differs.
This recovers the Director mapping, not weekly persistence or wipe behavior.

Account-offer slot222 maps through active source table `80a5f249` to runtime
flag `0a6f`, public hash `78e1f4b3` (The Dark Below). Packed account status3
means true. Admission also requires the character's Moon raid discovery flag
(source296), activity service availability, and ordinary level/equipment checks.
The disposable level40/Light300 trial character was prepared separately; no
raid checkpoint or completion history was granted to make the node available.

## Retail acceptance targets

Original references include the [February 2015 guide](https://destinytracker.com/guides/13/crotas-end-guide)
and [D1 raid reference](https://www.destinygamewiki.com/wiki/Crota%27s_End).
They establish gameplay targets, not packet layouts or exact native timer values.

- Entry: stepping on the plate begins bridge formation; leaving it does not
  cancel the whole entrance sequence. The descent reaches the Abyss.
- Abyss: Weight of Darkness accumulates, lamps remove it and later explode;
  the exit plate builds a bridge while enemies attack, including Ogres.
- Bridge: center plate and side totems govern formation; Swordbearers supply
  the relic needed for crossing and damaging Gatekeepers. The far-side defense
  and two Ogre deaths finish the encounter.
- Hallway: Shrieker deaths remove barriers; the optional chest has a separate
  access window, not the encounter's completion timer.
- Ir Yût: Wizards expose Shriekers, their deaths remove the boss barrier, and
  the timed Deathsong wipes the group unless the encounter is completed.
- Crota: weapon damage breaks his shield; relic sword damage is required for
  health. Recovery/invulnerability windows, Presence of Crota, the normal-only
  Chalice, Oversoul, Ogre cycles and enrage must be validated separately.

Exact timers and damage gates remain pending native/package confirmation.
Original guides disagree on some normal/hard timings. Do not import D2's
Chalice-transfer or Enlightened mechanics, or weaken party checks for solo
validation. Player-only diagnostic assists are permitted, but enemy-health or
completion writes cannot establish an encounter pass.

## Director service availability

`80a5e246` (class808017ae, SHA-256
`bdc957824c1f4b806abdacc1b6e34d490a75ceb82d6f12e2c8aef6b081b23fa3`)
contains group31ef6850 with normal node15 gated by runtime flag00e9. Hard
node16 requires normal completion00e8 and availability00eb. These availability
flags have no selected-character source slot: `80a5f24a` class8080179c indexes
them as public hashes1985dc53 and510a52ec with source indexffff.

The authored time table `80a5e214` (class808017de, SHA-256
`9308e0df9cc4f45a3512244cd77726c9e16395fa050cb3fb8eecdcecc9353597`)
sets00e9 to native status2 at Unix1418115600 (row602), and00eb to status2
at1420534800 (row796). These are the installed schedule values, not a claim
about the historical public launch dates. Native00c5ab70 consumes this table.

`ApplyUnlockSourceToMergedState`00c5b068 source1 reads the summary's+3c counted
`{i16 runtime ID, i8 status}` vector and+108 `{i16 runtime ID, i32 value}`
vector. These fields now have typed names (`UnlockFlags`, `UnlockValues`).
Availability is advertised through that service source for registered raid
activities. It must not set character completion00e8/00ea or later checkpoints.

The admission fixture has Light300 after recomputing equipment through
`APIMutate`. Native00c3d614 returns whether any checkpoint is enabled; adjacent00c3d6fc
returns the last enabled checkpoint ordinal from the node's checkpoint array. Setting entrance slot477 displays **Resume**,
while clearing it displays **Select**. It is an entrance checkpoint, not a
requirement for fresh entry. All checkpoints and completion are now unset.

The authored node state3 condition is selected-character runtime06e3,
source slot296/public6997110f. Setting only this additional discovery flag on
the disposable character changed the gray non-interactive skull to the visible
raid icon in RPCS3. This establishes its Director discovery role; the retail
progression rule that grants it is still unresolved. It is not completion106/107
or a checkpoint. The test fixture now explicitly includes discovery296,
The Dark Below entitlement222, level40 and Light300.

## Entrance runtime status

Fresh normal admission, plate activation and a generated, physically walkable
bridge are verified in RPCS3. The common registry/player layout, service
availability and Director identifier were all necessary; a valid-looking
startup byte stream alone did not establish admission. Ordinary Square respawn
at the entrance also works and retains the formed bridge. The measured approach
and bridge-end routes are under `tools/input_examples/routes/crotas_end_*.json`.
The bridge-end route is only safe after formation in the current attempt.

The current bridge policy activates all eight pieces together. Exact retail
staggering/formation duration and plate animation remain unresolved. A full
controller traversal reached the end platform, but the unmodified descent gate
killed the player before an Abyss landing. Native00c14df4 applies family30's
source volume and operation:1 creates its entity through00158e34;0 removes it
through00159364. The entrance's `t_kill_volume` references authored volume
`f8b8a075:58:70`. The generated gate-removal/phase-transition candidate reaches
Current0 and native Abyss coordinates without a teleport assist during the fall.
That candidate died on landing. The bounded protection policy below allowed
stable unassisted landings in H/O, but Q reproduced fatal falling damage before
the holder attached. Landing protection is therefore not yet reliable; its
contact/attachment timing remains under investigation.

The `446cbbee` `falling` sequence is scoped to volume58:6. Its entity8108eb4c
contains component8108eb52 with an80801f00 action referencing audio tag8108eb56
(class8080080a). The similarly shaped `ascent` action references global audio
80ac2a1f. Their names are therefore not evidence that these sequences own the
physical descent or teleportation. Avoid substituting guessed gravity writes
for the unresolved native handoff.

## Entity filters and attached effects

Family24 holders use8080065c. Native00c12144 copies the authority at+110 and
marks it dirty;00c1238c reconciles newly selected targets through00c11ef0 and
removes no-longer-selected attachments through00c11968. The regular updater
00c12034 repeats reconciliation after its five-count delay. A null filter and
an absent direct target collection clear the holder's targets.

Family33 filters use80800750's capacity8 ordered predicate vector. Native
00216014 enumerates it through00286778. Shared002867f4 implements operation0
as set inclusion and1 as removal from the existing set. Removal is not set
complement, and order matters. The supported generated predicates are:

| Predicate | Native consumer | Selection |
| --- | --- | --- |
|808008f2|002868d8|Player-list entity IDs|
|8080091d|00286c5c →00255ba8|One resolved AI actor's entity|
|8080046e|00286d48|Entities inside a volume, or removal by inside/outside membership|

The independent ELF field descriptors give808008f2 one2-bit enum and8080046e
a2-bit enum, Boolean and808004b1 sensor reference. Including players then
excluding entities outside a volume restricts the effect to players inside;
including volume occupants alone can also select non-player entities. The
existing actor predicate must not be assumed to accept a family12 reference.
The new wire types preserve those distinctions.

The Abyss has authored holders `ho_darkness_snare`, `ho_kill`, and
`ho_invulnerable`, with separate filters. Their presence establishes available
mechanisms, not the retail server's complete activation policy. Candidate
landing protection uses the invulnerability holder and `of_cleared`, restricted
to the native Hellmouth landing volume. Several trials verified normal
controller descent reaching Current0 and a stable landing near
(65.74,-210.73,-964.18), with no player-death incident. Walking outside the
volume removes Shielded and the holder reports no attachments. Reentry restores
it after ordinary movement refreshes the native contact list. A stationary
teleport alone does not refresh volume membership; native001596d4/00156460
queries cached contacts, not a direct coordinate containment test. The measured
landing route is `tools/input_examples/routes/crotas_end_abyss_entry.json`.

Protection is not yet reliable: candidateQ, with its corrected Striker fixture
and roughly20FPS runtime, died from fall damage on the initial descent and two
ordinary respawns near(61,-210,-962.7). The intended native filter/holder
authority was present. An assisted landing subsequently acquired Shielded;
a later ordinary respawn also survived. Cached contacts and the holder's
six-update reconciliation interval are relevant to investigate, but do not
yet establish the cause. Do not describe the descent as fully validated.


## Native darkness effect

The authored `ho_darkness_snare` holder attaches entity8108e0c6. Its component
8108e0f9 (808028b6) references patterns8108e110/8108e111. The latter retains
expression strings for `illum_device_state == 1`, decrementing darkness with
a zero floor, incrementing it with a10 ceiling, and movement-mode/sprint
thresholds at1/10. The active-light variable is shared with the initial
protection object's component8108e104/8108e105 (hash3446f483). This establishes
native stack/light logic; the server must attach the authored effect rather
than independently updating darkness stacks. CandidateI dynamically confirms the native ten-stack cap and gradual removal
in the authored starting protection area. This is not yet a maze-lamp
explosion/activation pass. Exact periodic timing and maze-lamp behavior remain
under investigation.


## Abyss AI routing

The authored grid objective8108e08c has three policy rows. Its hash table is
`[empty, upper, mid, lower]`; the rows select slots1,2,3 in that order. Initial
roaming squads therefore attach to row2 with paired squad+68 value3. The
attachment field+6c selects an indexed squad-list head in native00199b58;
+68's complete meaning is still unresolved. The full present-zero objective
authority is retained: the consumer audit below identifies reset revisions,
not Boolean policy activation.

The lower row references firing-area sets120–123, middle references135/136
and112–115/117, and upper references124/130/133/134, all in registryf72adf7f.
The grid-level trigger volumes describe deeper elevations, so the initial
roaming population starts after committed Abyss scene publication, not after
a player reaches those later triggers. Four groups of five Thrall plus one
Cursed Thrall are a provisional bounded quota, not recovered retail counts.

Maze lamps are destination entity810b001e, with illumination-variable
component808ea147 initialized to0 and pattern810b0135 checking that state.
The native starting protection initializes the corresponding variable to1.
Measured lamp instances near(4,-210,-964.13) and(-34,-240,-965) establish map
placement, not safe player teleport coordinates or a lamp-mechanics pass.

### AI-objective reset revisions

Read-only native dispatch resolves80800560 method6 to00198fbc. Its authority
consumer compares each byte from808004fa against runtime+124+row*26, with the
row count taken from the authored policy array at config+4c. A changed byte
clears that row's subordinate state and resets its31/49-byte runtime state
through the schema initializer. The seven-bit authority values therefore
identify per-policy reset revisions; they are not enabled bits. The second
word at authority+18 is compared with runtime+394; a change clears the trigger
mask at+398. Native00198d08 latches that mask from the authored trigger list
at config+54 via00155f60/0021785c. The typed names are now `PolicyRevisions`
and `TriggerRevision`; existing JSON keys and serialized values are preserved.

CandidateK confirms24 native squad members after initial Abyss scene
publication, and visible level30 Thrall pursue and attack the player near the
first lamp approach. This validates initial population and pursuit, not the
complete Abyss or later encounter/checkpoint behavior.

Grid triggers83/84 now move the roaming groups to the middle policy and85 to
upper. The server retains the furthest region reached; repeated or trailing
contacts do not move pressure back down the maze. This is reconstructed server
policy using authored route/volume bindings, not a recovered retail script.
Route publications preserve the current generation and population. Restarting a
depleted group preserves its latest route. The initial lower route is part of
the startup authority so late state restoration remains consistent.

## Current native acceptance

CandidateK records player-owned combat in the
[compact combat proof](../captures/rpcs3/analysis/20261006-crotas-end/abyss-combat.json).
The first maze lamp illuminated after ordinary approach, reduced Weight of
Darkness from10 to9, turned orange, and later stopped clearing stacks. Read-only
inspection then found its illumination variable at2, while15 untouched lamps
remained0. The explosion/damage instant was not continuously observed.
`crotas_end_first_lamp_active.json` records the measured approach and has passed
a guarded replay. Other object positions alone are not safe hop targets.

CandidateL repeats plate activation, native descent and initial24-member
population with startup-owned lower routing. Middle/upper routing has behavioral
coverage but no live acceptance yet. Exit-bridge progression has a generated
implementation whose subsequent native acceptance is recorded below. The current
encounter/reward implementation and remaining boss/checkpoint gaps are described
in the opening status and [reward policy](crotas-end-rewards.md).

CandidateL also walked to the second lamp: darkness dropped from7 to2 near
its measured approach, then resumed accumulating. Read-only inspection found
illumination state2 on the first and second lamps and0 on the remaining14.
The second approach is preserved as `crotas_end_second_lamp.json`; camera flinch
needs correction after replay. This establishes a second native lamp cycle,
not a continuous recording of explosion damage or full maze completion.

CandidateL source provenance and native observations are preserved in
[candidateL evidence](../captures/rpcs3/analysis/20261006-crotas-end/abyss-lamps.json).
The local respawn returned to the Abyss starting protection. This does not
establish persistent character checkpoint storage or a retail full-party wipe.

## Abyss exit reconstruction

The exit plate is `f72adf7f:29:90`. The phase-completion trigger is
`f8b8a075:29:44`, bound to volume58:67 at Y-733.01..-686.92. The earlier
`f72adf7f:29:86` uses a different volume at Y-690.00..-675.64; it is not
interchangeable with the scenario phase-completion trigger.
The seven bridge devices4:56–62 are ordered near-to-far in the package.
The script now stages them after one owned plate activation and requires the
completed bridge plus an actual exit contact before selecting the Lens phase.
Deadlines and population witnesses persist across reopening. The20-second
segment cadence and bounded population counts are reconstructed policy,
not recovered retail server values. Live exit acceptance is still pending.

Finale AI objective8108e08d names three recovered hash-table entries:
`ogres_nearside`=e325ea9d selects slot2/policy row0, `ogre_farside`=f051e4e7
selects3/row1, and `finale`=97690be0 selects4/row3. Firing-area component8108e089
confirms the first two target opposite sides: set126 is near the final plate
(Y-455.89..-392.20), set128 is beyond the bridge(Y-649.08..-538.95). Set129
covers the plate and upper approach. Slot1/row2 remains unnamed; its set125
covers the near side, bridge and far side. It must not be mistaken for the
melee finale policy merely because it is first in the hash table.

## Player occupancy monitors

The live entrance monitor resolves interface808006d5 to native00c132b8
(authority) and00c13308 (sense). Authority copies its filter reference and
unknown+08 value into runtime+108. For volume sources, the sense function
intersects the contact mask with the chosen filter/participant mask. It writes
AnyMatched at+114, AllMatched at+115 and the intersection population count
at+118; +11c echoes authority+08. A zero participant mask makes AllMatched
true even with zero matches. Presence therefore requires AnyMatched or a
positive count. The codec names now express these recovered meanings; the
echoed scalar remains unknown. No wire layout changed.

The two maze Knight bindings are now decoded: obj_knights config8108e08e
selects knights_0 (hash e5495b44, selector1/row0) and knights_1
(e5495b45, selector2/row1). These reference firing-area sets131/132, around
lamps nine and thirteen on the middle elevation. The generator starts their
separate sq_knights[0/1] controllers once when advancing out of the lower maze.
One member per group is a reconstructed quota; native acceptance is pending.
The package-derived route/area evidence is under
`captures/rpcs3/analysis/20261006-crotas-end/abyss-knight-*.json`.

Third through sixth lamp approaches have now been reached with ordinary travel.
The fifth-lamp eastern detour avoids the fatal west-side pit. The third, fifth,
and sixth saved approaches passed guarded replay. These trials used bounded
player-only health/super assistance. Exit defense and the Lens transition
remain unverified in-game.

The solo Abyss retry implementation shares the strike's owned unload/rejoin
state machine, with raid-specific scene and common-registry bindings. It resets
the local scene plus resident raid globals, preserves statistics and their
world clock, and scopes event deduplication to each attempt. Only verified solo
launches can arm it; a party member's death cannot reset the group. Native lamp
restoration passed a before/after wipe survey in candidate W. Four-second recovery is a
reconstructed policy, not a recovered retail raid timer. Weekly checkpoints
and full-party wipe detection remain unimplemented.

Holder8080065c has two target sources: filter+08 takes precedence; when absent,
the optional entity collection at+10 is iterated. The typed all-player variant
uses80800c8f with empty selector80800e32. Native00c742d0 enumerates20participant
slots, and00c73b1c/00c73a70 resolve live avatars. This codec does not itself
activate an effect. Its independent ELF-schema decode is preserved in
`captures/rpcs3/analysis/20261006-crotas-end/holder-direct-target-codec.json`.

A checkpoint must retain the owned C15 connection reference. T's Abyss Current
was index0/hashc22b3fee, independently of the package state hash53ff6ee4.
Using the state hash as an entry guard rejected a real solo death. Scene policy
now checks the authored slice index and freezes the admitted connection for the
whole reset; a changed connection during that operation remains invalid. This
agrees with the native connection/index analysis in
`client-world-architecture-static-re.md`. T verified death/solo interruption,
not recovery; the corrected path still requires native acceptance.


Checkpoint initialization must retain encounter timers. The common player
supplement owns timer24c67333:17:2, not every family17 sensor. Abyss also declares
f72adf7f:17:64 (`shrieker_activation_timer`). Omitting it leaves native001df358's
scene-wide initial-state barrier closed, suppressing even fresh player C06.
A read-only live survey found exactly that one pending sensor after rejoin;
see `captures/rpcs3/analysis/20261006-crotas-end/checkpoint-initialization-barrier.json`.
The generator/validator now preserve it. Candidate W completed native reloads
with all140 sensors initialized, fresh player readiness and new Thrall groups.
Repeated environmental deaths around the landing/respawn remain unresolved;
this establishes protocol recovery, not reliable spawn safety. A later
maze pit death reset the first lamp from illumination2 to0, with all16 lamp
instances reconstructed at0; see the independent read-only survey in
`captures/rpcs3/analysis/20261006-crotas-end/checkpoint-lamp-reset.json`.

## Attached-effect player filter

Predicate80800623 enumerates players and their components implementing
808027dc, then calls00291dc0 with the supplied identifier. Package interface
adapter80aac612 resolves that call to004a0cb4 for8080255d: it compares the
identifier with the component definition's+54 field. Live read-only inspection
resolved this interface on the attached Darkness and invulnerability components
8108e0f8/e40065e2 and8108e13b/74692c52. The ELF descriptor gives a2-bit biased
operation and32-bit identifier. This is distinct from80800952's player tag-list
membership. It does not separately test an active Boolean. AF identifies the sword-carrier identifier as cdd7ea91 in relic component
810963c4, embedded8080255d definition+298, identifier+54. Read-only native
inspection found it absent before pickup, attached after ordinary Square
pickup, and absent after native expiry. The generated Lens baseline now
initializes446cbbee:33:5 of_sword with the typed player-effect predicate.
Native AG inspection confirms that this predicate reached the filter authority.
AK12 validates the native bridge contact predicate’s sword exemption below; this does not separately validate every consumer of the scenario filter. See [filter evidence](../captures/rpcs3/analysis/20261006-crotas-end/player-effect-filter.json).

## Lens bridge construction candidate

The main bridge uses registry94b164df, map slot4/Current32. Its near/far
plate monitors are family28 indices81/82; a nonempty match starts construction,
and either occupied plate can retain it. Unlike the entrance and Abyss exit,
leaving both plates reverses construction. The persisted policy retains partial
work, per-monitor sequence watermarks and deadline revisions across reopening.
Stale callbacks and reports cannot reverse newer occupancy. Construction alone
does not complete the encounter.

The seven family4 pieces are indices72..66, authored names `o_bridge0`..`o_bridge6`,
near-to-far. All instantiate8109619c, the same bridge entity used by the
entrance. Generated commands retain unrelated object arguments and advance
native channel revisions for every raise/retract command. The candidate uses
four seconds of construction/retraction per segment; this is reconstructed
server policy, not a recovered retail rate. AG confirms an unopposed totem
causes a real death and solo checkpoint recovery. Sword-only crossing,
Gatekeeper damage restrictions and far-side completion are still pending.

First near-plate occupancy also starts the authored Swordbearer and opening
Acolyte/Thrall controllers once. Near objective8108e292 names lower Acolytes
(selector1/row0) and lower Thrall(selector10/row8). The Swordbearer currently
uses its broad near-area row1/selector2 (hash0f4cd821, unresolved); the separate
sq_red_knight hash-table entry has no policy row. Population quotas are bounded
reconstruction. AD confirms ordinary near-plate activation, all seven generated segments,
and native populations of one Swordbearer, six Acolytes and eight Thrall.
Leaving the plate reverses construction to zero. Actual controller attacks
killed the Swordbearer; Square on the visible relic prompt switched to following
camera and attached the relic’s components to the player. The package supplies
this drop/pickup without a synthetic server item grant. Exact construction
cadence remains unverified because exploration used decision pauses. See
`captures/rpcs3/analysis/20261006-crotas-end/lens-opening-relic-ad.json`.
The first witnessed Swordbearer depletion now queues sq_blue_knight[0] with
far-objective8108e291’s sg_blue_knights route (selector1/row0). Unconsumed startup quota,
stale attempts and repeated clears cannot create that Gatekeeper. AF confirms this first cycle after a real weapon kill: the Swordbearer
squad emptied and one native Gatekeeper appeared at(-639.70,620.08).
Repeated Swordbearer cycles and Gatekeeper damage restrictions remain pending.
Ordinary pickup and native expiry are separately confirmed. See
`captures/rpcs3/analysis/20261006-crotas-end/gatekeeper-spawn-af.json` and
`sword-effect-live-af.json` in that evidence directory.

The main bridge now uses the same owned solo unload/rejoin protocol as the
Abyss, with Current32 and lifetime phase2/map4. Retry clears occupancy,
construction deadlines and opening-population state; the fresh plate can
restart with a new sensor sequence. Package completeness and behavioral tests
pass. AG validates solo Lens recovery after an actual Annihilator Totem death, returning to the authored entrance with a playable camera. All-party wipe handling remains unverified.


The exit plate now has a native activation witness in X, including two live
finale Knights. Its first deadline stalled because the scheduler incorrectly
required a separate current-world stream; private raid encounter controllers
are hosted entirely by the primary. The repaired timer has a single-stream
wire-publication regression. AA confirmed all seven timed segment publications,
including the final native object report about120.5 seconds after activation,
and two near-side Ogre members. AA also visually identified a level30 Ogre.
AB independently produced positive and replenishing finale Thrall counts and
reached stage7 with20 real kills and no death. AB7/AB8 section-by-section ordinary movement covers the generated bridge
through the far landing, with a measured midpoint hop between trials. The
exit handoff remains pending. A crossing attempt from west of the bridge
fell and correctly reset the solo checkpoint. Lamp16 approach was reached with ordinary movement and
Darkness10→4; the measured route is `tools/input_examples/routes/crotas_end_sixteenth_lamp.json`.


AA also identified a completion-policy error: clearing the Darkness filter
removed the holder attachment (native family24:52 count1→0), while screenshots
still showed Darkness10 and movement remained slow. Pattern8108e111 owns stack
decrementing and the movement/sprint subpatterns. The revised candidate keeps
that controller attached through the crossing and enables the six authored
bridge protection lights, using the same entity initialization as the landing
light (illum_device_state defaults to1). These are light entities, not channel
controlled bridge devices. Their locations run from Y-479.55 to-529.55; stacks
need not clear while the player remains at the plate. AB5 validates ordinary traversal onto the moving pieces throughY-474.145
and native Darkness10→9→8→5 under the bridge lights. A later east-edge fall
prevented exit acceptance. This proves gradual light-based cleanup, not the
retail guide’s immediate global clear at bridge completion. See
`captures/rpcs3/analysis/20261006-crotas-end/abyss-bridge-ab5.json`.


AB8 reached the far landing atY-536.20 with Darkness cleared, but a sealed
boundary stopped walking and ordinary jumps. Far-side Thrall cluster against
the opposite face atY-538.26. The generated path-clear publication now includes
`o_door_device_controller` (family4:8); config8108e0d2 attaches8108eb53 and
retains the authored `abyss_door` binding. CandidateAC confirms ordinary movement past the old boundary to Y-588,
with the authored far-side Ogre visible and six actual kills. Darkness starts
accumulating again beyond the protection lights. The actual phase-exit volume
at Y-686.92 advances persisted phase/epoch to bridge/3, but AC remains in
Current0 through Y-731.48. Lifetime/objective publication alone does not request
the disconnected Lens load. AD adds a separately receipted global/membership
load request for slice32. AD confirms the native Current0→32 transition and
a playable Lens spawn at (-689.09,479.35,-1135.52), with no deaths. The
exit approach used guarded travel; the exit contact and subsequent native load
used ordinary input. See
`captures/rpcs3/analysis/20261006-crotas-end/abyss-lens-travel-ad.json`. See `captures/rpcs3/analysis/20261006-crotas-end/abyss-door-ac.json`.

## Lens totem candidate

The generated policy now binds monitors28:73/75/77/79 to the four authored
Annihilator Totems. Package8108e290's volumes58:193/197 are near-side
(Y505–519);58:201/205 are far-side(Y608–622). Near/far center plates govern
only their corresponding pair. An occupied side totem or a released center
plate cancels charge. Repeated absence, stale sequences, a different attempt,
or reopening the persisted game cannot extend an existing deadline. A late
callback stops construction at the earlier wipe deadline. A real death report
still drives checkpoint recovery; the script does not synthesize one.

The ten-second unopposed charge is a reconstructed policy, following the
original raid description at https://gosvolt.wixsite.com/raidschool/crota-s-end
and center-release cancellation documented in the original Bungie guide.
It is not a recovered retail server constant. Commands use the existing typed
device channels for charge/cancel presentation and holder24:57/59/61/63 for
wipe. The latter attach package entity8108e323 to the recovered all-player
collection. Offline policy and package-binding tests pass. AG validates native damage and solo re-entry: the client displayed the Annihilator Totem effect, died, showed the checkpoint restart screen, and returned to Current32/camera4 at the authored Lens entrance. The attempt advanced3→4 and cleared occupancy, construction and totem state. The player had baseline vitality and no active assist during that trial. Individual charge/cancel visuals and occupied side-totem suppression still need validation. See `captures/rpcs3/analysis/20261006-crotas-end/totem-wipe-ag.json`.


AF validates transport replacement at the Hellmouth entrance: after an exact
activity TCP close, the same instance admitted the replacement, published the
baseline without waiting for C25, then received native C25/Current16 and
returned to a playable character. Ordinary plate activation still worked.
This is entrance reconnect acceptance; retaining a later encounter and its
load target remains a separate trial. See
`captures/rpcs3/analysis/20261006-crotas-end/reconnect-af.json`.

Lens reconnect also returned to Current32 with phase/epoch/statistics retained
in AF. It exposed a defeated-squad bug: the Swordbearer's retained spawn
request remained1, recreating the dead enemy after loading. The Gatekeeper
transition now publishes Swordbearer target0; the teardown/reconnect regression
checks that the dead Swordbearer stays0 and the live Gatekeeper stays1.
AH confirms the corrected native population after replacement: Swordbearer0 and Gatekeeper1. After a preceding checkpoint retry, all308 sensor initializations were accepted, but the player camera remained black despite fresh ready/started feedback. See `captures/rpcs3/analysis/20261006-crotas-end/post-wipe-reconnect-ah.json`.

AJ validates playable solo reconnect after an unassisted Lens totem death and
checkpoint retry. Transport replacement retains sceneEpoch4, death1 and the
entire encounter state, but reopens player admission and the ordinary slice-load
handshake. Native003adf8c calls0072932c on load completion to request a missing
local avatar; restoring an idle load omitted that request. AJ completed
GoalPhase2→3→0 with reset epoch1/counter6448 unchanged, restored camera4 and a
native avatar, and accepted ordinary stick movement. This is transport recovery
within the existing activity, not durable Director checkpoint admission or an
all-party wipe pass. See
`captures/rpcs3/analysis/20261006-crotas-end/post-wipe-reconnect-aj.json`.

## Native Lens bridge poison predicates

Entity8108e3a2 (`94b164df:4:5 o_bridge_volume`) owns the contact trigger,
component8108e48c. Entry/repeat8108e530 first requires a player and absence of
poison identifier5f33bf0a. Its nested condition tests sword identifiercdd7ea91:
the true branch is empty; the false branch attaches poison entity8108e693.
Exit8108e531 instead requires a player with poison and dispatches its identifier
cleanup. This is native per-contact behavior, separate from the server's
bridge construction and the scenario's `of_sword` filter.

Ghidra005dd100 partitions targets into conditional true/false child contexts.
00c0d92c implements predicate conjunction/disjunction;00c0d82c applies each
predicate's inversion byte.8080209e uses0057f7ac's player lookup, and8080233a
uses005de6e0's attached-effect enumeration/00291dc0 identifier query. This is
the same interface used by the recovered player-effect filter. The entry's
poison predicate is inverted; the exit's is not. The sword predicate itself
is not inverted, but its attachment action is in the false branch.

The server now enables this authored volume with ordinary typed object
initialization. AK confirms native damage and exit cleanup below; AK12 confirms sword
exemption with a paired ordinary-player control. In particular, picking up a sword after already acquiring poison
is not an immediate-clear branch in the entry pattern. Do not invent a
server-side poison timer or interpret the modifier's unresolved -33/enum13 as
an established damage formula. Compact package/consumer evidence:
`captures/rpcs3/analysis/20261006-crotas-end/bridge-poison-patterns-ak.json`.

AK native acceptance confirms poison attachment on entry and removal on exit.
Without health assistance, ordinary movement reached Y540.71 on level ground
and attached8108e760/identifier5f33bf0a. Damage followed within the next sample,
then real death and Lens checkpoint recovery. A separate bounded health-assist
trial retained the same player while stepping forward into poison and backward
out: the effect disappeared at Y540.95 and remained absent farther south.
This establishes effect lifecycle, not unassisted survival. AK12 adds sword-carrying entry
validation below. See
`captures/rpcs3/analysis/20261006-crotas-end/bridge-poison-live-ak.json`.

The Gatekeeper's native damage definition also contains an explicit default-section
restriction. In81096225, class80aabd40 root+110 selects three808029bc sections.
Default section6dfe676d has section+80 default multiplier0 and one80802b6a rule: incoming
category4 selects multiplier1, with no further property conditions. Native
00450d54 reads the default and first matching rule;005ab704 implements its
category/property filters;00443768 consumes the selected multiplier during
section damage. The semantic name of category4 is not yet proven, and this
is not a gun-immunity or relic-damage gameplay pass. No server-side damage
override is justified by this incomplete mapping. See
`captures/rpcs3/analysis/20261006-crotas-end/gatekeeper-damage-policy-ak.json`.


AK12 validates sword exemption with a paired ordinary-player control. Actual
Striker super damage defeated the Swordbearer, and Square picked up the dropped
relic. The same owner956006423 entered the hazard at approximately
(-648.53,541.79,-1148.43) with cdd7ea91 attached and no poison. After native
expiry, ordinary walking into the same boundary attached5f33bf0a; retreat
removed it. Both passes used bounded player health assistance, so the evidence
is the attached-effect distinction, not survival. Guarded travel was used only
to reach the previously recorded near plate before combat. No enemy health,
sensor or encounter-state writes were used. This does not establish a full
bridge crossing or Gatekeeper combat. See
`captures/rpcs3/analysis/20261006-crotas-end/bridge-sword-exemption-ak12.json`.


The Gatekeeper now uses the same quota-exhaustion policy as the
Swordbearer. A clear removes its retained spawn demand, so stream replacement
cannot recreate it. Unconsumed quota, stale attempts and duplicate reports
do not retire a Gatekeeper. Offline policy
and replacement-admission regressions pass; actual Gatekeeper combat remains
unverified, and this transition does not complete the bridge.

## Relic attack inputs and contact timing

Do not copy physical button names from PS4 sword guides into the current PS3
profile: the validated profile maps R1 to weapon fire, R2 to melee, and L2+R2
to super. The contemporaneous [retail sword guide](https://www.bungie.net/en/Forums/Post/84740772)
uses the other layout's R2 heavy and L1+R1 super. Its intended attack sequence
is useful; those physical bindings are not native PS3 proof.

Relic81096255 has two authored weapon action paths to81096377/81096378 and
property67 impulses810963e8/810963e9. Exact physical-input selection, heavy/light
labels, super selection and input-buffer/rearm gates remain unresolved.
The accepted R2 body hit proves eligibility. A later PS3 R1 comparison produced a15.82% body decrement versus7.45% for R2, a~2.125 ratio matching the contemporary heavy/light damage ratio. This supports R1/fire as heavy and R2/melee as light on this profile; the native physical-input table is not yet decoded. See `captures/rpcs3/analysis/20261007-crota-review/crota-ps3-sword-fire-damage.json`.
Both event components use808028a6/kind26:00453d6c starts the action and
00454278/00453e28 update retained contact queues. A contact's due-time must
pass before004526c8 is called, and retired targets are skipped. Their zero
initial event delays therefore do not establish immediate damage or a fixed
repeat interval. Do not turn a guessed press cadence into server policy.
The extended `crota-relic-damage-contract.json` records mode references,
action timing and exact native consumers; animation motion and input selection
still need independent proof.

The generic input consumer002c8428 checks002c6190 before starting an attack.
Its final condition is a simulation-tick deadline at resolved weapon runtime
+1d0. Writer002c168c extends that deadline using runtime+c4 seconds only when
definition+cc matches the supplied event kind. This is one eligibility gate;
weapon state, bound expressions and owning-player action-slot suppression
also participate. Neither the Sword's active duration value nor an
animation-ready signal was recovered, so this does not establish a fixed
heavy-attack cadence. The contract records exact offsets and consumers.

Crota AI component8108e4b7 binds `shield_vitality` as value input0, read from
Crota-owned expression component8108e4ae output9 by native002205b8. Its
shield-stun graph requires the named input `temper_shield_stun` (exact FNV1
1702f77d): interface8108e51c row41 selects compiled AI81096252 graph96.
Native00233b98 admits selected graphs from the named-input mask; the sampled
live boss had mask0 and only default graph0, so graph96 was missing.
Graph96 state418 tests shield input0 exactly equal to0 and requests its native
action; child state419 tests greater than0. The server must enable this
persistent actor input and clear it on reset/retirement, leaving predicate
and action timing to the client. The corrected live actor has input bit41 set;
a real shield break drove the owned expression input1→0→1 and visible lowered
posture/recovery. Exact animation-action naming and attack-suppression coverage
remain unresolved; terminal acceptance does not require claiming either. See
`captures/ps3/analysis/20261007-encounter-workflow/crota-shield-stun-ai-contract.json`.
Aggregate shield-zero telemetry alone does not prove every melee contact is
eligible; the independently observed weapon input/animation gates still apply.

The Sword pickup hold threshold is also unresolved. Component810962a8 has
floats2.5 and0.3333 at file offsets3a4/3ac, but their consumers have not been
identified; neither is a proven hold duration. During ordinary bounded Square
input, the guarded same-player transition to the held-relic following camera
can confirm pickup and permit immediate release, avoiding a fixed extra dwell.

## Native relic timers

Sword entity81096255 contains two80802c02 countdown components:
810962aa/identifier5ce9b348 has duration30 and initial rate0;
810962ab/identifier0e6d1bbb has duration45 and initial rate5. Native00c88680
loads duration+34 and rate+38.00285670 applies the rate table:0 pauses and5
runs at multiplier1. Both expiry paths dispatch8166a3a1, whose80802495 action
requests entity removal through005dd830/00212eb0.

Pattern810963c1 contains two8080287b actions.0057edc0 sends an identifier-keyed
message consumed by00c88a98: start the30 timer at rate5, pause the45 timer at
rate0, without resetting either duration. Component8109635c binds that pattern
through80802b8f and identifiers8b87fa8a/1124697d. The binding's precise event
meaning still needs tracing before labeling the timers as equipped/ground
lifetimes. Identifier0e6d1bbb exactly matches FNV1(`pickup_timer`). The authored
chain from component810962a8 through child81096376/component810963c8 reaches
pattern8109640f and identifier8b87fa8a; its native event consumer remains
unresolved. Neither timer action resets duration, so reapplying this activation
cannot replenish the30-second counter. Triangle disappearance alone does not
prove a drop-delete action: compare the same full relic owner and both runtime
counters before/after switching and ordinary pickup. The evidence includes
the guarded read-only counter layout. These are native countdowns, not evidence
for a server wall-clock respawn delay. Subsequent trials accepted another
Swordbearer after the real Ogre pair died; relic expiry and that population
cycle are separate contracts. See
`captures/rpcs3/analysis/20261006-crotas-end/relic-timers-al.json`.
A guarded ground-relic sample subsequently observed30.0s/rate0 and
21.7s/rate5 on the two exact components; the same owner had retired21.668 wall
seconds later. The driver never reached pickup range in that trial, so this
supports the running ground timer but says nothing about Triangle drop or
post-pickup lifetime. See
`captures/rpcs3/analysis/20261007-crota-review/relic-ground-timer.json`.
A later actual pickup/drop/re-pick sequence preserved the same full relic
owner through Triangle release and heavy selection. Its30-second timer was
running and reached0.0667s immediately before the component retired; the45s
pickup_timer stayed paused at41.1667s. The sampled interval advanced14.43
native seconds over27.50wall seconds, so neither a universal FPS correction
nor a fixed wall lifetime is justified. The sample started after re-pickup;
it does not isolate whether dropping pauses the30-second timer. See
`captures/rpcs3/analysis/20261007-crota-review/relic-post-pickup-timer.json`.

## Council / Ir Yût candidate

Council now has generated population, gate, cleanup and solo-retry policy in
`v2/internal/game/scripts/crotas_end_council.js` and
`v2/internal/bap/crotas_end_council.go`. A targeted Council-entry trial now
accepts both side chains and an actual Ir Yût terminal kill, then enters Finale
after cleanup. Active-song interruption remains a separate check. The original2015
[guide](https://destinytracker.com/guides/13/crotas-end-guide) is the intended
behavior reference; later Age of Triumph and Destiny2 mechanics are excluded.

Registry51d22aa9's left/right Wizard squads19/27 independently expose stationary
Shrieker squads53/55. Both witnessed Shrieker defeats release the authored
invulnerability holder57 from Ir Yût(actor37) and open the shared global
side/window barriers f8b8a075:4:8/9. Those entities8108e392/394 both embed
device810b107d, class808025e3, consumed through the existing typed three-channel
device interface. This is the same authored shield device used by the physical
Hall barriers: position1 selects the visible shield, and position0 removes it.
It must not inherit ordinary door polarity. Both Hall barriers have now accepted real Shrieker defeats and ordinary
passage with the corrected direction; Council barrier acceptance is described below.
See the device-polarity evidence below.
See `captures/ps3/analysis/20261007-encounter-workflow/council-device-bindings.json`.

Both side chains now have native acceptance: real Wizard kills exposed their
Shriekers, ordinary gunfire defeated both Shriekers, and an ordinary northward
walk from the right hall entered the boss room after barrier release. Ir Yût's
native health then fell from1.0 to0.445 through actual attacks. Guarded player
travel, camera aiming, health and super assistance were used. This proves the
gates and vulnerability release, not boss completion; that attempt ended in
Liturgy death. See
`captures/rpcs3/analysis/20261007-crota-review/council-side-gates-acceptance.json`.

AI objective selectors and attachment rows are recovered from configs8108e2b2
through8108e2b8. Population counts and finite guard cohorts are reconstructed
policy. Boss defeat clears retained spawn demand and starts cleanup, completing
when all requested guards have witnessed defeats or after a reconstructed
two-minute maximum. Completion clears all requested population demands before
activating Finale, so an unreachable guard cannot permanently block progression
and reconnect cannot recreate the Council populations. The exact retail cleanup
cadence remains unrecovered. Scene retries reset both side gates and restore the
earned Bridge/Hall passage; observer replacement preserves earned gates while
discarding sequence watermarks and requiring a new authority-generation acknowledgment.

**Deathsong has native failure-path acceptance. Both pre-cast and active-song kills now cancel server song state and retire Ir Yût. Active-song survival was assisted, so damage cancellation is not independently established by survival.**
Normal/hard policy enables the final performance after 150/90 seconds, leaving
30 seconds within the guide's 180/120-second encounter limit. The native
`ActorToggleCommand` selects `temper_dark_procession` (`06434647`) on Ir Yût's
actor37. Updating the named input on a live actor retains its allocation and route.
Do not enable an unbound actor merely to clear an input: native00256e30 calls
00256d04 to allocate it. Preparation and defeated-boss cleanup now explicitly
retire the actor. Opening enables the authored fixed actor37 and routes parent
squad36 with zero dynamic population demand, sharing the existing Walker/Sepiks
projection contract. Generic squad allocation and fixed-actor allocation are
independent:00258dd4 only rebinds entities with family2 provenance; it does not
adopt an arbitrary member of squad36. Native002892bc adds/removes
that hash through0022fd44/0022fe58;0023208c and00237718 map the active named
inputs through AI interface8109624f into the evaluator. Its input1 selects
compiled node26. Spell category `spell_casting` binds `dark_procession` through
component81096235 to entity81096269, whose81096358 event component requests
`enrage_cast` and audio816e2a70. Ordinary Wizard81096219 lacks this named temper.

The spell also binds entity `81096268`, whose event component `81096353`
invokes pattern `8109639a`. That pattern explicitly selects players and attaches
entity `810963eb`, named `wipe_damage` (`5cdd54a4`) by its stacking component.
Its event component `81096422` invokes action `80802402`, named `void_blast`,
using impulse `81096440`. Package metadata `80aac3a2` identifies that resource
as `object_bs.damage.damage_impulse.c_damage_impulse_definition`; its damage
description begins with two 400.0 values. This is an authored player-damage
path. The native countdown and lethal result were verified without vitality assistance.
Boss-defeat cancellation still needs confirmation; the cast-presentation entity
alone is not the whole spell.

The persisted deadline survives replacement observers. Boss defeat removes the
named input and replaces its deadline with cleanup; retry clears it before a
fresh attempt. An active song is reasserted after observer replacement. **The
interruption of an already-started spell still needs verification.** The native
HUD and lethal effect have been observed; the countdown's exact wall-clock
duration has not been established under the emulator's reduced frame rate.
No unrelated wipe effect
or unrecoverable failure latch substitutes for those gaps. The hash-only command
continues to mean AI input0x3f, not generic pattern execution. See
`captures/ps3/analysis/20261007-encounter-workflow/council-song-bindings.json`.

Fixed-actor boss defeat now uses the terminal combat report for authored
combatant `r1_s2_raid_moon0_major0` (7e1ba541). A real controller kill joined this
report to native damage death before actor retirement. The decoder names this
field `CombatantNameHash`; it is not an allocation handle or generation.
The handler requires the current admitted primary character, initialized slice32,
enabled actor37 and an unlocked active Council, and deduplicates the report.
See `captures/rpcs3/analysis/20261007-crota-review/ir-yut-native-death.json` and
`captures/ps3/analysis/20261007-encounter-workflow/ir-yut-combatant-identity.json`.
Native-fixture regressions and a fresh assisted in-game trial now pass: both
side gates, the actual Ir Yut kill, bounded cleanup and automatic Finale
preparation. The Council weekly award receipt committed once. This trial killed
Ir Yut before song activation; active-spell interruption remains a distinct
validation claim. Receipt persistence does not establish on-screen loot
presentation. See
`captures/rpcs3/analysis/20261007-crota-review/council-completion-acceptance.json`.

Sensed field10 is an
allocation-retired/failed latch, including generic cleanup, and field8 becomes
zero for an enabled retired allocation. Neither alone proves a combat kill;
field1 is retained after unbinding. The native single-fixed-actor trial resolves Ir Yût's getter to003b45b0 through
01856e30. Definition81096244/root43c has the empty override at+268, so its
field8 uses ordinary normalized body vitality; the guarded initial sample
was1.0. See `captures/rpcs3/analysis/20261007-crota-review/ir-yut-vitality-getter.json`.
The routing squad has zero dynamic quota; its exhaustion never counts as this
fixed actor's defeat. Native manager restoration00258dd4→002582ac can
retain initialized sensed state while clearing the bound allocation, so prior
witnesses must not cross that lifetime. The observed Liturgy checkpoint reset
instead left generation0, retired0 and vitality1.0; it was not a boss defeat.
See `captures/rpcs3/analysis/20261007-crota-review/ir-yut-fixed-actor-lifecycle.json`
and `captures/ps3/analysis/20261007-encounter-workflow/actor-enable-allocation.json`.

A prior RE lead was corrected:81096230/class808008f6 is a float4 expression
component, not the encounter's compiled script. Its39 records include23 empty
input programs and16 expression programs. Recovered channel names include
`alive`, `body_vitality`, and `shield_vitality`; the empty records are not native
script methods. Actual Ir Yût's damage component is81096242;8109621d belongs to
a different Wizard entity. Live boss/barrier acceptance, insertion, party
recovery and rewards remain separate validation requirements.

## Oversoul native bindings and generated lifecycle

The damageable attack object is distinct from the decorative skybox:
`dark_lens.o_lens_attack`, global f8b8a075:4:3, config8108e38a, instantiates
entity 8108e38b with token 5f5c84d9. Its native damage component 8108e461 has
2500 base vitality, one section named `meteor_damage` (39cd66bf), default
damage scale 1 and no additional category/property rules. The section response
named `delete` (47b0ee14) invokes 80802375 with flags 1, which requests native
damage death, and 80802461→8108e506, which replaces/creates retained child
slot 0. Native 00442468, 00447678 and 00446980→0043ae6c establish these
operations. The child contains event component 8108e57f with effect resource
8108e6de. Skybox f8b8a075:4:2→8108e389 has no damage component.

The attack entity also has three-channel device8108e45f/class808025e3 and event
component8108e466. Its channels recover as`device_power`, `device_position`,
`device_lock`; activation polarity still needs native validation. Finale holder
cbf226c5:24:40 (`ho_meteor_impact`) attaches 8108e36e, containing modifier
8108e42f and event 8108e430. That event invokes action `80802402` with impulse
`8108e4a1`, explicitly typed as `c_damage_impulse_definition`; its damage
description begins with two 500.0 values. This identifies the authored meteor
damage source. Native event scheduling establishes an immediate parent trigger
with4-second active lifetime and a one-shot damage action delayed1second.
The action dispatches through00451260→0043e220/004320d0; its.25-second active
lifetime is not an additional pre-hit delay. Attachment, actual player damage
and cancellation still need a targeted native trial.
Shared hard_wipe_globals24c67333:34:1 is present in all bubbles, but its proven
post-death checkpoint countdown is not evidence that it kills living players.
See `captures/ps3/analysis/20261007-encounter-workflow/oversoul-object-bindings.json`.

Common hard-wipe native follow-up resolves its ECS authority at component+108.
Getters00c07ce0/00c07ce8 read its two booleans. The October17 correction is
that00c07c54 reads the embedded timer's Running Boolean at+10c, not the
standalone enum at+10a;00c07c60 queries that timer.00391574 requires Boolean0
and equality between the current map and F16 MapBubble, then selects the
Darkness-specific respawn/revive parameters.00391980 exposes a separate
Boolean0/Boolean1 outside-map status.00392820 constructs countdown
presentation and00392930 copies predicates into activity status/HUD inputs.
These consumers do not establish a lethal command. The standalone enum and
outside-map widget label remain unqualified; see the
[restricted-respawn contract](combat-checkpoint-protocol.md#restricted-respawn-native-controls).
Distinguish this reset countdown from a Deathsong failure effect.

### Object lifecycle feedback

The family-4 `80800387` header is now tied to its native producer `0021546c`:
`State` acknowledges the authority generation, `Counter` selects an authored
`80800406` placement, and `Words` records the used-placement bitmask. The
`ObjectState()` accessor exposes these meanings without changing historical
capture JSON. Its `HasLiveEntity` value requires a valid, non-removed tracked
entity and a clear native damage-death bit. `0021546c` negates predicate
`004319b8` through `0012e7dc` / `002fbd28`. Setter `0043e020` maintains the
entity-index death bitset at `01acd374`: damage death entry `0043b620` sets it,
`0043c698` mirrors authoritative damage death, and damage teardown/entity
initialization clear it. This resolves the former unknown lifecycle predicate.

A false value still combines damage death with missing/removed entities. Server
disable and generation replacement also remove entities, so it is **not a
standalone destruction notification**. Same-generation disappearance requires
a current enabled authority, a prior live witness from the same observer, and an
active owned scene before it can cancel the attack. It never awards a kill or
completion. Ordinary distance-removal remains an interpretation limit; native
Finale validation must include the arena boundary. Structural evidence is in
`captures/ps3/analysis/20261007-encounter-workflow/oversoul-object-bindings.json`.

### Squad alert state and consumed spawn quota

Native `0020d668` produces `80800357` from controller +0x108. Field 7 is the
byte at sensed +0x19 (wire enum bias +1), derived from squad +0x1bc aggregate
flags. `00245640` computes those flags from active actors' alert-level byte
+0x21d2, including a sticky previous-alert flag and 5/10 hysteresis. It is not
a population lifecycle enum: an actor killed before becoming alert can remain
at wire state 1 for its entire lifetime. The right Bridge Wizard demonstrates
this, with a real kill and zero population but no alert-state transition.

Optional field 10 (`80804252`) carries per-template **consumed spawn quota**.
`0020c218` subtracts consumed quota and attached actors from each demanded
count. Actor retirement `0021c120` increments the matching template through
`00248400` / `0020d7e8`, guarded against repeat retirement by actor flag 0x20.
Unsuccessful spawn results can consume quota too, so this is not a kill/reward
counter. `0020cc38` resets the vector on an authority generation change and
copies that generation into sensed field 0. `SquadState()` exposes optional
generation/reference-matched member count, the unbiased alert enum and the
optional quota vector.

Field3 (`ReferenceMatchedMemberCount`) is independently filtered. The producer
passes iterator mask0x0f (all actor-state categories) and calls0021c20c for each
attached actor. That predicate resolves actor+2c in the AI-reference pool. It
accepts missing references/owners; otherwise it requires AI-reference+124 to
equal owner-component+1d4. This is not a vitality or pending-spawn test.
The [left Thrall fixture](../captures/rpcs3/analysis/20261007-crota-review/thrall-quota-without-filtered-count.json)
records actual controller super kills exhausting all three demanded actors
without a field3 witness in that cohort. Quota exhaustion therefore completes
the cohort even when the filtered count never becomes positive, remains
nonzero, or is absent. Failed placements also exhaust native quota; they must
not softlock encounter gates. Combat statistics/rewards remain incident-driven.

Cleanup has an explicit distinction: `0021fb58` invokes quota-consuming
retirement only when the entity row's low two flags are both clear. Those flags
are construction stages: allocation sets value 1, component activation replaces
it with value 2, and completed initialization clears value 2. This does not
establish protection from distance streaming. Server demand reduction and
generation teardown explicitly detach actors from their squad before delayed
entity disposal, preventing consumption against the old squad. Generic removal
of an attached, initialized actor can still consume quota without a combat kill.
The ordinary distance/unload path remains unresolved. Encounter depletion policy
must retain generation, observer, scene and current authority guards. An
omitted consumption vector cannot inherit values from another generation.
See `captures/ps3/analysis/20261007-encounter-workflow/squad-quota-semantics.json`
and the linked captured Wizard fixture for the exact evidence and remaining
limits.

## Director checkpoint launch contract (October 7)

The [native contract](../captures/ps3/analysis/20261007-encounter-workflow/director-checkpoint-contract.json)
recovers `ActivityDescriptor.CheckpointOrdinal`: native8080198e offset04,
signed8 with a128 wire bias. The Director publishers00797868/0079c2cc put
the last enabled ordinal there for the resume branch; the fresh-start branch
keeps the schema default-1. They publish the same world-controller
`desired-activity` member through0035a1a0/00913450. Current-activity setter
00912bb4 compares both resolved activity index and checkpoint ordinal when
deciding whether the activity changed. Reset is therefore not equivalent to
re-selecting an identical activity/category pair.

Native00c3d7d4 advances checkpoint history only to a later array entry (or
from the primary to the alternate condition of the same entry). It clears
all primary/alternate flags for that activity before enabling the chosen
flag. Completion history106/107 remains a separate concern. This establishes
client-side projection behavior, not an authenticated server persistence API.

The protobuf002a selection child01306454 has exactly fields1 and2; there is
no checkpoint field inside that selection. The ordinary server-facing carrier
is **0006 service select**. Native constructor0027382c preserves the descriptor
in internal request_activity_host kind8, schema808009c5 (descriptor native+0c,
checkpoint native+10 / schema bit57). Transport0048e7f0 special-cases kind8
through0048e5bc rather than emitting selected-account C08 kind8. Its fixed4111
byte wrapper includes a bounded serialized host request, now decoded by
`ParseServiceSelectRequest` and `tools/decode_service_select.py`.

The [hardware survey](../captures/ps3/analysis/20261007-encounter-workflow/director-service-select-survey.json)
decodes all56 retained PS3 requests:55 fresh ordinals-1 and one activity184
checkpoint0 (July28 capture line2048). The current ordinary Crota launch carries
index15/ordinal-1, matching the read-only native requested descriptor. Earlier
claims that ordinary launches omitted the host request confused its internal
message kind with its wire envelope.

The authenticated primary activity-service lease retains this descriptor
against the existing selection generation. Malformed extents, mismatched
activity indices, invalid negative ordinals, and conflicting retries fail;
auxiliary joins cannot replace the primary choice. Authenticated C03 now admits
that choice through the durable checkpoint policy below, before constructing
the first generated globals/player startup. Ordinary Director Resume to Finale was accepted on October8: native0006
carried ordinal5, durable admission retained that save, and the character
loaded the authored Finale room and summoned Crota by ordinary movement. The
initial save was an explicitly offline DB-policy fixture, not a full raid clear;
see [the compact receipt](../captures/rpcs3/analysis/20261007-crota-review/director-finale-resume.json).
Fresh and explicit Restart acceptance remain separate checks.

### Peer carrier and next differential experiment

The checkpoint descriptor also has a proven peer carrier. Native00911918
publishes `parameters-update` (kind0x25, native size0xac20), while009112c8
sends `parameters-request` (kind0x26, native size0xac18) to the elected host.
Desired activity is member5 in both. Scheduler00911c9c publishes updates in
modes6..8, requests in modes4/5, and excludes mode9. These native sizes are
allocation sizes, not encoded packet lengths. The current server's reliable
peer owner admits initial establishment only; it does not consume these goals.

The [retail survey](../captures/ps3/analysis/20261007-encounter-workflow/director-peer-parameter-survey.json)
reassembled216 parameter messages from the September11 Tower capture using
the existing channel parser and full sender generations from preceding
connection handshakes. Seventeen decode to their exact bit extent;199 request
network-quality member22, which the bounded inspector explicitly rejects.
No decoded message carries desired-activity member5. This is not an exhaustive
absence claim:79 fragments remain behind gaps, and outer fragmented envelopes
were excluded. The active-activity update does contain the same descriptor,
with checkpoint-1. Compact genuine captured vectors and separate constructed
Resume/Restart vectors exercise `tools/decode_world_goal_parameters.py`.

The initial [observability audit](../captures/ps3/analysis/20261007-encounter-workflow/director-live-transport-observability.json)
correctly distinguished BAP traces from peer plaintext, but its peer probe is
no longer required to recover ordinary solo launch intent. The fresh fullUDP
trial retained no world endpoint; native role0 membership contained only the
local elected host, so00911c9c had no remote recipient. The ordinary0006 BAP
packet already carries the requested checkpoint. Role1's nonzero host identity
is the result of its completed service selection, not proof that no request
was issued. C+128 flags0002/0004 confirm submitted/completed native host request;
its original descriptor is C+13c, distinct from current-goal copy C+6b58.

The next experiment requires three isolated launches, not another raid clear:

1. Clone a disposable character DB while its server is stopped. Use a genuinely
   earned `activity_checkpoints` row for normal ordinal5, or a clearly labeled
   offline fixture with an owned game instance and the same admission/advance
   receipt operations as `activity_checkpoint_persistence_test.go`. Preserve an
   untouched fresh clone. Raw native history flags alone no longer authorize a
   checkpoint: projection derives these twelve Director flags from durable,
   current-week checkpoint state. Do not treat a fixture as an earned gameplay
   checkpoint or alter enemy/mission state in the running client.
2. Record a normal fresh launch from the untouched clone, then Resume and
   explicitly selected Restart from separate identical checkpoint clones.
   Capture the Director choice and difficulty visually. At00913450 entry,
   read the68-byte value at r4: signed byte+4 must show5 for Resume and-1 for
   Restart. This is a read-only observation, not a mission-state write.
3. Preserve all BAP request envelopes, especially0006 before C03 admission.
   Run `python3 tools/decode_service_select.py <decrypted_bap.jsonl>` and compare
   the signed descriptor checkpoint against the UI choice and native setter.
   No peer decryption is required for this solo carrier.
4. Verify the authenticated primary lease retains the same descriptor and
   selection generation. Resume must admit the saved encounter; Restart must
   clear/reset its durable checkpoint and enter the beginning. A repeated0006
   must preserve credentials and must not repeat checkpoint mutations.

### Durable checkpoint policy and admission

`investment.ActivityCheckpointPolicy` centralizes normal slots477..482 and
Hard slots483..488. `missionCheckpointPolicy.DirectorScenes` maps their ordinals
to the existing authored scene/lifetime definitions: entrance0, Abyss1, Bridge2,
Hall3, Council4, Finale5. The entrance selector differs from the scenario phase
hash; its ordinal is an explicit binding, not a hash-equality inference.

`activity_checkpoints` stores one ordinal, reset period, active instance and
launch creation watermark per character/difficulty. Mutations use the existing
`ActivityAward` transaction/receipt under its account/character/instance ownership
checks. Objective activation advances without downgrade; terminal completion
clears the save and closes its write epoch. Old-instance or old-week outboxes
cannot restore it. Fresh choice-1 clears only that difficulty; Resume must exactly
match the current earned ordinal. Future timestamps and older launch admissions
are rejected. Repeating a receipt does not repeat its mutation.

Admission runs after the primary C03 lease check and before core construction.
A deduplicated runtime event selects the initial phase; global insertion,
checkpoint descriptor, initial lifetime and authored spawn override derive from
that selection. Ordinary player readiness prepares the selected encounter, never
emitting completion/rewards for skipped phases. Transport replacement retains the
existing attempt, globals and original definition and does not replay reset.
The six ordinary phase entries and fresh-1 have behavior tests covering these
boundaries, including closed-primary reconnect and database copy.

Director history projection reads durable state, overwrites stale legacy
checkpoint overrides, and expires saves at the same Tuesday09:00 UTC boundary
as weekly rewards. It does not wipe an encounter already in progress; a later
accepted advance can save a checkpoint in the new week. The old save cannot
resurrect through a delayed event or a newly connected Resume. The account's
other difficulty, rewards, completion flags and unrelated history stay separate.
This matches contemporaneous [D1 checkpoint/reset descriptions](https://www.bungie.net/en/Forums/Post/86150480)
and the [January2015 checkpoint discussion](https://www.bungie.net/en/Forums/Post/91818029);
the fixed UTC time also matches [Bungie's D1 reset documentation](https://help.bungie.net/hc/en-us/articles/360049201951-Legacy-Support-for-Destiny-1-Activities).

Remaining acceptance is the labeled fresh/Resume/Restart experiment above and
native entry at the saved location. No multi-player checkpoint ownership is
claimed: the existing raid activity is still owner-only.

## Authored shield-device polarity

Hall controllers d60047f1:4:0/1 instantiate invisible logical entity8108e385
and address destination aliases `hall_barrier_01/02`. The corresponding physical
barriers use entity810b0712, placed in table810b06f9 at(-706.5,718,-1130.3541)
and(-719.9001,739.7445,-1127.0850). Their device810b107d is shared with the
Council side/window barrier entities8108e392/394. **Position1 closes these
shields; position0 opens them.** Ordinary Bridge/chest doors retain their own
authored polarity.

Definition810b107d has a position threshold0.45 and enables the `vis` selector
group. Native005bb07c updates position through005bade8: above the threshold
it removes `position_off` and adds `position_on`; at/below it does the reverse.
Hall collision810b0869 and Council side collision8108e481 contain the selector
pairs `region = vis`, `device = position_on` in an80800785/8080055f condition
array. The render components name `shield_visibility`; shared expression
810b107c exposes that channel and `device_position`.

After the first Hall Shrieker's real gun kill, native read-only inspection
confirmed both the logical controller and physical first barrier had settled
position current/target1/1, while the second remained0/0. This rules out a
missing destination binding or stalled interpolation; ordinary movement still
met the first barrier. The final physics selector matcher was not separately
decompiled, and subsequent native testing crossed both Hall barrier planes after real
Shrieker kills with the corrected position0 command. Device sense reports echo targets and revisions, not the current
interpolated position. Compact package/native evidence is in
`captures/ps3/analysis/20261007-encounter-workflow/shield-device-polarity.json`.

### Oversoul timer authority

Attack entity8108e38b embeds timer816ba419/class8080292d, whose interface
8080215b consumes dynamic object argument808027e9 through00c82fb8. It contains
an Enabled Boolean, the existing28-byte80800ab3 timer core, and a separate
presentation gate Boolean. Do not include80800725's extra+1c/+20 fields.
The core fields are Running, minimum/maximum elapsed ticks, sampled elapsed
ticks, sampled remaining ticks, sample clock tick and rate. Native00c15080
and00c15198 advance with ceil((now-sample)*rate), clamp elapsed, and subtract
the elapsed advance from remaining.00c15674/00c156a0 use the owning scene
clock and its frequency; the native fallback30Hz is not a requirement to
override the server's established activity clock.

Native00c82bf0 publishes `timer_value` as elapsed fraction and `timer_seconds`
as remaining seconds; the authored fraction offset is0. `timer_active` is
Enabled, and `timer_paused` is Enabled&&!Running. Disabling clears both scalar
outputs. Entity connections route these through expression8108e45d into event
8108e466. Optional timer start/stop/expiry callbacks are null for this object;
its event component watches expression inputs instead. The timer command and meteor
initial delay are now understood. Cancel pending impact policy on acknowledged
attack destruction before expiry; do not attach the damage holder early merely
to reproduce a visible timer. Actual player damage acceptance and cancellation
of a native action that is already scheduled remain separate checks.

## Hall passage and Council lethal expiry acceptance (October 7)

`captures/rpcs3/analysis/20261007-crota-review/hall-shield-acceptance.json`
records real Shrieker kills, native device feedback and physical movement across
both corrected Hall barriers. The first closed barrier produced tangent sliding
on the near side; its decoded localY collision slab was crossed after target0.
Ordinary movement reached Council with the optional chest already expired.

`captures/rpcs3/analysis/20261007-crota-review/council-liturgy-acceptance.json`
records the normal-mode song input, visible native Liturgy countdown and death
attributed to Ir Yût / Liturgy of Ruin. Player limits were restored to65/85 and
all assistance loops had ended before the song. No additional server damage
operation is needed. Wall duration on this slow emulator exceeded the native
countdown; do not infer a different retail timer from it. A later active-song kill accepted boss defeat, canceled song state and retired
the native actor; see the October8 acceptance evidence below. Automatic retry
prepared a fresh Council at epoch6, but
its default Current32 spawn was near the Bridge entrance. Encounter-specific
checkpoint spawn selection now uses authored named point groups through the
lifetime controller; dynamic retry acceptance remains pending. See below.

### Generated Oversoul policy

The Finale now activates the damageable object on an owned personal-stream
player death during active combat. A solo death already starts checkpoint
recovery and therefore does not also summon an attack. Concurrent deaths do not
extend or overlap the current attack. The [January 2015 retail guide](https://www.bungie.net/en/Forums/Post/91730331)
and [original Prima walkthrough](https://primagames.com/news/destiny-crotas-end-raid-walkthrough-cheese-rewards)
describe approximately ten seconds to destroy it. The implementation uses ten
seconds and attaches the actual meteor-impact holder only at expiry; native
attachment adds its authored one-second pre-hit delay. Enrage starts an attack
and immediately replaces successfully destroyed attacks. That immediate
replacement cadence is reconstructed policy, not a recovered authored interval.

Each attack publishes a disabled object stage followed by a fresh enabled
generation and typed timer. The durable command carries its immutable deadline.
Publication samples the reserved scene-clock tick and converts remaining wall
duration through the shared100ms tick interval; delayed delivery or replacement
cannot restore a fresh ten-second window. Reconnect retains the deadline but
clears the observer's live witness. Scene/epoch, enabled generation, monotonic
sequence and a prior live entity guard cancellation. Destruction at or after
the deadline cannot retroactively undo an issued impact. Prepare, completion and
solo interruption retire both object and damage-holder demand.

Behavioral tests cover stale generations, initial absence, reconnect, delayed
publication, duplicate deaths, expiry, solo recovery and enrage replacement.
Live visibility, shootability and meteor damage remain unverified. The current
combat-stage gate approximates the retail 'after leaving the doorway' condition;
no exact doorway monitor has been bound yet. Shared party wipe recovery remains
unsupported by the existing checkpoint lifecycle. Native timer speed on the slow
emulator must be checked separately from the server's reconstructed wall policy.

The original January2015 guide specifies eight seconds of Silence during
Crota's summoning and starts the enrage clock at crystal activation. The
server schedule now follows those anchors. The sixty-second Swordbearer
replacement schedule is separate from the authored relic's thirty-second
carried lifetime; it does not extend an equipped sword. Exact doorway-based
combat activation remains unrecovered. Reference:
https://www.bungie.net/en/Forums/Post/91730331

### Phase-correct native checkpoint spawning

The family16 lifetime authority fields+4c8/+4cc are `SpawnOverrideSlice` and
`SpawnGroupName`. Native00c0849c reads component+5d0/+5d4;003a9718 accepts the
override group only when its full slice equals the current slice. The slice is
an eligibility guard, not a table selector. The accepted group filters authored
point candidates through00c16b04. Native fitness and collision selection remain
active. A disabled or mismatched override instead uses the per-player group at
native+580, which scripts can set (003a8740) and reset can clear (003abd3c).
This is not a universal activity-default group. A nonempty selected group with
no acceptable point suppresses generic fallback (003a9d60..78) and can prevent
spawning, so do not invent a name or replace this with a server coordinate.

Lens table810b0724 contains the default Bridge entrance exactly at
(-689.09149,479.34937,-1135.53333), six `hall_spawn1` points near
(-646,686,-1134), six `lens_council_spawn1` points near(-726,784,-1146), and seven
`lens_finale_spawn` points near(-703,784,-1134). The server selects those last
three groups for Hall, Council and Finale respectively, in Current32. The Council name was recovered by testing the adjacent groups' naming pattern:
FNV1(`lens_council_spawn1`)=73253222. Retail server selection has not been
captured, but the authored name and lower-approach placement agree. Both ordinary phase state and checkpoint
Initial/Playing reconstruction carry the same pair. Abyss, Bridge and other
missions retain their working defaults unless policy supplies a named group.

See `captures/ps3/analysis/20261007-encounter-workflow/crota-spawn-points.json`
for the independent point data and native consumers. Structural tests cover
same-slice phase selection and both retry lifecycle stages. Live selection and
Council landing has native acceptance on fresh launch and automatic retry;
Real Finale deaths now return the player to the authored crystal room with a playable camera; ordinary movement begins a fresh attempt.

The group selector also has a controlled cold-admission result in normal
Council checkpoint 4. With full slice 32 held, changing only `SpawnGroupName`
between Council `73253222` and Hall `0c76999d`, then restoring Council, changes
the native initial landing to each authored group and restores the original
Council position/orientation before input. All three effective lifetime stages
restore exactly apart from the treatment hash. This verifies that contextual
group selection, not independent slice behavior or earned checkpoint policy.
A2 uses a measured metadata-only current-week fixture rebase; see
[the result and original evidence](../progress_logs/2026-10-26-visual-semantics/environment/spawn-group-result-review.md).

### Finale follow-up populations and health evidence

Tower-pair depletion now requests the corresponding authored follow-up:
left squad31/definition8108e366 or right squad32/8108e367. Each selects
Knight810964df from candidate set0 and Wizard81096219 from sets1/2. The runtime
keeps one outstanding cohort per tower across repeated reports and reconnect.
The same-side engaged objective4 routes (left selector8/row5, right5/row2) and
thirty-second Boomer refill are reconstructed policy; their native movement and
cadence remain to be validated. Original Normal has a Cleaver follow-up;
[contemporary Hard-mode reports](https://www.bungie.net/en/Forums/Post/94881102?page=0&path=1&sort=0)
identify its Wizard replacement.

Hard follow-ups currently occur after each fully depleted tower pair, provided
that side has no surviving follow-up. A [January 22, 2015 player guide](https://www.bungie.net/en/Forums/Post/94362461?page=0&path=1&sort=0)
explicitly describes that cadence. The [February DestinyTracker guide](https://destinytracker.com/guides/13/crotas-end-guide)
instead says every other pair. No package trigger or retail capture resolves
this disagreement; the current policy follows the former, not an asserted
recovered counter. Candidate set1 means which actor to create when triggered,
not an alternation counter or automatic difficulty selection.

Candidate selection is explicit squad authority, not automatic activity
difficulty. Native0020de90 reads authority+40;00247530 uses that byte as the
index of the three candidate arrays. Optional schema808015e1 encodes this and
three unresolved actor-control bytes with widths2/2/2/3 and bias1. Follow-up
publication selects set0 in Normal and set1 in Hard. No meaning is assigned to
set2 merely from its ordinal. All four native default bytes were observed as0;
unrelated squad commands preserve an existing selection.

Hard also enables authored pit Gatekeeper37 (8108e36c/entity81096217), using
objective5 selector2/row1, exact hash preimage `pit`. It accompanies each
Swordbearer and retires when that Swordbearer is depleted; its death does not
block the next sword. This follows the [January 2015 launch reports](https://www.reddit.com/r/DestinyTheGame/comments/2t6u0v/crotas_end_hard_mode_megathread_12115/).
Squad21 is another Gatekeeper using the same restricted-damage entity as Bridge,
so it must not substitute for the ordinary Normal Cleaver. Native follow-up and
Hard Gatekeeper acceptance remain separate validation requirements. Hard's
retail low-health trigger ownership remains unresolved; the reconstruction
below now provides an explicit server policy.

Crota's vitality-reader configuration is component8108e4c1, class80802639,
root3ec. Its override hash at root+268 is empty811c9dc5, just like Ir Yût's
81096244. Native003b45b0 therefore falls back to the ordinary body-vitality
interface for a bound entity. The same-offset word eb9afc50 in AI
component8108e4b7 is the exact FNV1 hash of `secondary_weapon`, not this field.
An enabled but unbound actor can report synthetic vitality1;
retirement/cleanup can report0, so neither establishes body health or boss death
without the corresponding binding and lifecycle evidence.

The bounded low-health pass found no Crota-specific threshold in its expression
programs:8108e4ae has24 channels,23 with no bytecode and one four-byte
input-to-output program (`3c 00 3e 00`). Its body-damage responses describe
depletion, and its shield section describes a break response; neither establishes
Hard enrage. AI interface8108e51c maps43 named inputs into compiled Knight
resource81096252, also used by other raid Knights. Native00237718 maps active
input hashes into the evaluator mask; it does not itself compare health.
Generic threshold constants in that shared resource do not prove a Crota
condition. Interface input1702f77d (node96) is now recovered as
`temper_shield_stun`, with a shield-zero/recovery graph rather than a Hard
low-health threshold. Native ownership of Hard low-health enrage remains
unproven; do not infer it from unrelated shared-AI constants.

### Crota fixed ownership and Hard low-health policy

Crota now follows the proven named-actor ownership model: actor10,
`sq_ultra_knight__boss` (config8108e2d9), creates entity8108e476. Parent
squad9/definition8108e353 has zero dynamic quota and supplies the movement
objective. Enabling both a fixed actor and positive squad quota would create
two bosses. Prepare and completion explicitly disable actor10; retargeting
keeps its allocation and damage components. Native acceptance of this new
Crota binding is still required.

Completion now requires an admitted terminal combat kill for authored
combatant91f04fce, exact FNV1(`r1_s2_raid_moon0_ultra0`), using the same handler
and ownership checks as Ir Yût. Squad exhaustion, allocation retirement and
zero vitality cannot grant raid completion or rewards. The combat report has
no recovered allocation generation; current stream, scene, enabled authority,
active encounter and incident deduplication are its attribution boundaries.
The ordinary Crota kill report is now accepted dynamically: native frame2698,
combatant91f04fce/serial358e81ec, in
`captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl`.
The trial used explicitly authorized1% body preconditioning before the genuine
Sword hit; no kill, mission or reward event was injected.

Family2 field9 is normalized shield vitality. Native00257e88 calls damage
interface virtual+10; the live interface resolves to0057c0d8, which reads
output+18 of00431b70→00437078. That output divides current by maximum vitality
for section-kind1, clamped0..1. Crota's section4542380a is kind1/ordinal1;
its body section6dfe676d is kind0. Field8 remains the ordinary body getter.

The reconstructed Hard gate uses living body codes1/2, then a newly reported
positive shield sample. [Contemporary Hard guidance](https://www.bungie.net/en/Forums/Post/94881102?page=0&path=1&sort=0)
places auto-enrage around15% health, while [player reports](https://www.bungie.net/en/Forums/Post/110809726)
and the [February guide](https://destinytracker.com/guides/13/crotas-end-guide)
associate its Oversoul with standing back up. Four-bit vitality cannot expose an
exact15% boundary: code2 represents2/15. Shield recovery is a timing proxy,
not a decoded stand-animation event. This policy needs Hard gameplay validation.
It neither writes health nor replaces native kneeling, shield damage, sword
damage or recovery immunity.

Intermediate body samples distinguish a bound getter from unbound full/zero
defaults. Generation acknowledgement and monotonic sequences guard sparse
updates. Retirement or observer replacement clears the witness; a retained
allocation scalar or a full shield from before kneeling cannot trigger it.
Normal ignores this gate, and timer/health enrage share one idempotent policy.
After both enrage Ogres are depleted, one replacement pair is queued through
the persisted encounter deadline. A surviving member prevents replacement;
reconnect, duplicate reports and old generations cannot stack cohorts. This
implements the guides' continuous Ogre pressure. Immediate eligibility on the
next timer dispatch is reconstructed, since the precise retail replacement
interval is unrecovered. A newly earned Swordbearer remains available.
See `captures/ps3/analysis/20261007-encounter-workflow/crota-fixed-boss-contract.json`.

Swordbearer squad11's selector2/attachment0 is structurally correct:
`red_knight_engaged`, objective4, firing-area set104. Its definition8108e354
uses the same entity81096216 and member alternatives as Bridge8108e2f5.
Both use spawn volumes rather than fixed point rows; Finale has one volume and
Bridge has two. Crota's own definition8108e353 instead has a fixed point row.
Native00246540 queries registered candidates through00246404, and00247530 has
no authored fixed-point fallback when Swordbearer volume candidates are absent.
A volume center is neither a guaranteed actor allocation nor a safe player hop.
Compact hashes and binding evidence are retained in
`captures/ps3/analysis/20261007-encounter-workflow/finale-followup-bindings.json`.

### Cohort retirement on encounter cleanup

A zero desired count alone does not remove live actors in native authority
update0020d1dc. It stops replenishment; excess-population removal0020ca24 is
called by activation0020cd98, not that update path. A generation change with
reset mode0 invokes0024808c to dispose existing entities and detach their cohort,
then resets sensed counters. Raid clear commands therefore publish a fresh
generation together with zero demand. They cannot respawn the cleared cohort.
The command receipt/frozen-publication path preserves that generation across
failed delivery retries and duplicate commands. Movement-only retargets retain
existing generation and vitality.

This distinction explains why a same-scene Council-to-Finale transition can
retain old enemies despite zero demand. The stronger claim that those enemies
exhausted the native allocation budget needs the live capacity sample: native
00246df0 can defer allocation without consuming quota, but an absent entity and
zero consumed quota alone do not identify which guard prevented allocation.
The compact native contract is recorded in
`captures/ps3/analysis/20261007-encounter-workflow/squad-retirement-contract.json`.


### Finale interaction acceptance (October8 UTC)

The normal Finale checkpoint retry spawned a real Swordbearer. Actual player
attacks killed it, and Square picked up the native Sword. Both subsequent
Ogres also died to actual attacks; their consumed quotas released a new
Swordbearer generation. A later retry exposed the Chalice prompt near
(-629.54,781.77,-1142.98), and ordinary interaction produced the pickup message
and Chalice of Light buff. Natural healing is not established because player
vitality assistance was active. These observations do not establish Crota
shield damage, sword damage, or final completion. See
[acceptance evidence](../captures/rpcs3/analysis/20261007-crota-review/finale-checkpoint-and-sword.json).

A measured, replayed upper-platform route now follows the left Council hall's
walkway east, south around the corner, then southeast up the ramp. The grounded
landing is `tools/input_examples/routes/crotas_end_finale_upper_platform.json`.
This avoids the difficult lower-courtyard jump; active combat still requires
live ownership and scene checks.


### Council cleanup and Crota damage acceptance (October8 UTC)

The fixed-actor candidate accepted Ir Yût's actual terminal kill during her
active Deathsong, canceled the song policy and retired her native actor. The
subsequent cleanup removed the observed Council Acolyte/Knight cohorts, then
spawned one fixed Crota actor and a Swordbearer without requiring a wipe.
See `captures/rpcs3/analysis/20261007-crota-review/council-active-song-kill.json`
and `captures/rpcs3/analysis/20261007-crota-review/council-retirement-acceptance.json`.
Player vitality assistance was active, so survival does not independently prove
Deathsong damage cancellation.

Actual gunfire reduced Crota's native shield fraction while his body remained
full; interrupted firing allowed the shield to recover. This confirms the
ordinary-gun shield path, not shield depletion, kneeling or sword damage.
Crota's bound entity also exhibited flags9f020,9d030 and9f030 while retaining its
full owner, resource and actor binding. The read-only targeting helper now
recognizes these observed variants without treating a listed slot as proof
that its occupant remains alive.

### Scoreboard presentation and completion clocks

The normal scoreboard projector now distinguishes Crota's installed
15-descriptor Results definition `80aae242` from the common23-slot statistic
layout. Crota descriptor1 is the independently matched Kills column; common
Kills maps there, while other present common counters clear rather than being
shown under unrelated raid labels. The23-entry wire capacity stays unchanged.
The [native validation](../progress_logs/2026-10-26-visual-semantics/presentation/P05-crota-scoreboard-native-result1842.json)
uses disclosed HUD-only counters through that real normal1752 projector and
shows Kills8 in both Activity Rewards and Crota Mission Summary. Its private
Results setup waits for the owned Playing display model to consume8 before
entering Results; that barrier is test assistance, not a new production delay.
This does not establish eight earned kills, raid completion, rewards or meanings
for unsupported encounter counters. The historical18-versus0 result remains
history.

The terminal Results application now uses the admitted activity timer, just as
the preceding countdown already did. Crota's timer is24c67333:17:2; the previous
terminal path incorrectly looked for story timer4786c0e0:17:2 and would reject
the raid's results publication. The shared delayed/repeated publication test
now exercises both authored common registries and preserves each original
deadline. This static fix is not a native results-screen acceptance claim.

Three timing domains must remain distinct:

- Durable raid policy uses server Unix-millisecond deadlines for summoning,
  population replacement, movement, song, chest access and enrage. Elapsed
  callbacks are wakeups under the activity lock; reconnect does not grant new
  time. These deadlines currently continue while the client is slow or its
  replacement scene initializes. Their retail durations/anchors are the
  documented reconstruction, not values adapted to RPCS3 frame rate.
- Published sensor time uses the retained10Hz scene clock, advanced by elapsed
  server wall time and monotonic logical-command reservations. It is not a
  renderer-frame count or a perfectly continuous wall stopwatch: a burst of
  commands can place its high-water mark ahead of the wall-derived minimum.
  Oversoul's timer samples the final reserved publication tick and remaining
  duration to its immutable wall deadline. Native00c15080/00c15198 advance that
  timer using the owning scene's clock/frequency. Delayed publication therefore
  cannot restart the attack with ten fresh seconds.
- Authored Crota damage events own the4.5-second shield-zero sequence and the
  separate4.5-second recovery-immunity modifier. The server never schedules
  those vulnerability windows or rewrites boss vitality when retargeting his
  fixed actor. Relic lifetime and the meteor holder's one-second pre-hit delay
  are also native effects, not interchangeable with server replacement timers.

An RPCS3 display rate of14–18FPS does not alone establish the rate of any of
these clocks. To diagnose disagreement, sample the current bound damage
component, modifier/event timer, scene-clock timer and corresponding S05
publication timestamps alongside visible frames. The native probe bindings are
in `captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json`.
Do not multiply raid deadlines by30/FPS: that would change server gameplay
policy without establishing a clock defect. Excessive publication-clock lead
or a native simulation lag is a measurement target, not a proven timing bug.

No additional blocker was established in the bounded shield/sword/terminal-kill
or Oversoul cancellation review. Property67 admits the authored relic to the
body and excludes it from ordinary shield damage; fixed actor10 owns the exact
entity. Completion still needs a genuine terminal combat report. Oversoul
cancellation requires a current-generation live witness followed by absence
before its deadline; expiry/cleanup is not a kill and cannot grant rewards.
Its native shootability, cancellation and lethal impact still need the distinct
acceptance checks in [the matrix](crotas-end-acceptance.md).

### October 8 native sword damage acceptance

An actual Swordbearer kill, Square pickup, Triangle release, Thunderlord shield
break and Square re-pickup followed by ordinary R2 attacks reduced Crota's
native body vitality1→0.925545. Shield recovery followed, with the same actor
generation/full owner and persisted body code13. This accepts the gun-shield
and relic-body distinction plus recovery; it does not establish a boss kill.
See `captures/rpcs3/analysis/20261007-crota-review/crota-sword-body-damage.json`
for the compact native samples and disclosed player-only assists.


### Repeated body cycles and measured melee approaches (October8 UTC)

Two separate actual sword cycles retained native body1→0.84178364→0.68356735
on the same Crota full owner, with shield recovery between cycles. See
`captures/rpcs3/analysis/20261007-crota-review/crota-repeated-body-cycles.json`.
This accepts cumulative damage, not final death or completion.

The fixed center landing can be too far from Crota or face away after his native
movement finishes. Ten additional standing points were measured by ordinary
movement across the empty center platform, with matching player/physics state:
`captures/rpcs3/analysis/20261007-crota-review/finale-center-platform-approaches.json`.
Select from these only after resolving the current boss position and recheck
facing after arrival. They do not establish a safe path off the platform.
The shared aim helper now supports following-camera **aim only**, using the
validated player root for melee facing; firing remains first-person-only.
Stationary relocation checks and authoritative physics readback remain unchanged.

### PS3 relic input timing (October8)

Controlled swings away from Crota distinguish input cadence from vulnerability.
On the current PS3 layout, R1 produced the heavy animation and R2 the light
animation. Holding R1 did not repeat heavy attacks, and a second R1press
2.477wall seconds after the first was visibly ignored. Two R2presses
1.457seconds apart produced two visible light attacks. These are observed
wall intervals at this emulator speed, not recovered native cooldown constants.
The native generic weapon input deadline has been identified, but its exact
interface offset within this relic has not; no relic rearm sample is claimed.
Use released buttons and observe animations/native body damage when evaluating
combos. Missed repeated inputs alone do not establish a missing server kneel
command.

The measured center-platform approaches artifact now also includes four west-side
standing samples from ordinary movement before epoch13 crystal activation.
They extend the available guarded player landings; they do not establish a
safe path between every pair or immunity to Crota's knockback.

### Native body storage for the authorized terminal-path trial

The explicitly authorized synthetic low-health trial uses the Crota damage
component `8108e4b8` (`80aabd40`), not actor10's normalized output. Its authored
body section binds vitality pool0; the shield binds pool1. Native damage
processing writes the same remaining fraction to the authoritative pool value
and its local counterpart. The exact formulas, setters, full-owner/resource
checks and one-lifetime read-only sample are recorded in
`captures/ps3/analysis/20261007-encounter-workflow/crota-body-vitality-storage.json`.

A strictly positive body fraction can precondition the final-hit test without
changing shield state or invoking the zero-vitality death response. Such a trial
must be reported as synthetic low-health terminal-path validation: the actual
Sword hit still needs to produce the native terminal report, completion and
rewards. Raw storage writes also bypass the native dirty notification; they are
not a general damage setter or production feature. This finding alone does not
claim a successful kill or reward acceptance.
