# Crota’s End implementation — October 6, 2026

Target: PS3/Taken King retail raid mechanics. Work starts from c4bff44 plus the
existing uncommitted Patrol implementation; that work is preserved. Development
uses an isolated worktree and disposable remote trial state.

Tasks:
- [ ] Identify supported normal/hard activity variants, authored scenarios,
      controller/actor bindings and any hardware raid captures.
- [ ] Recover mechanic inputs and typed authority from packages, Ghidra and
      native observations; distinguish evidence from provisional policy.
- [ ] Implement entry bridge and Abyss lamps/darkness/exit defense.
- [ ] Implement bridge plates/totems, Swordbearers, Gatekeepers and Ogre clear.
- [ ] Implement Shrieker corridor and Ir Yût’s timed wizard/shrieker gates.
- [ ] Implement Crota’s shield/sword windows, adds, Oversoul and enrage.
- [ ] Persist checkpoints and validate wipe, re-entry and completion/rewards.
- [ ] Run behavior tests, then native encounter-by-encounter acceptance with
      declared player-only assists; preserve evidence and restore trial hosts.

References: Destiny Tracker’s February 14, 2015 guide
(https://destinytracker.com/guides/13/crotas-end-guide), and original D1 wiki
(https://www.destinygamewiki.com/wiki/Crota%27s_End).
Age of Triumph and D2 mechanics are outside the installed PS3 content version.

## Registered content and first admission work

The registered PS3 scenario `8108e004` (`moon_hive_raid1`, SHA256
`8d4ea965e844fc880dd6b1f4a62324751312b6a1eb1e25d848ad061ec447ff59`)
uses Moon map slots0/2/4 within the fifteen-slot destination. Its phase array
`8080073f` orders descent, Abyss, bridge, hallway, council, finale. Normal/hard
Director entries15/16 are hashes1836893116/1836893119, category837773392,
levels30/33. Primary/world checksums are cb0397d2/8a286828. Scenario8108e00b
is a later story reuse, not the raid. Extraction uses the registered manifest
package view; raw packages also contain unregistered later revisions.

The common object8108eae9 uses registry24c67333 with scoreboard0,
hard_wipe_globals1, lifetime_timer2, lifetime3 and players4..19; it omits
new_user_experience. Admission now resolves the authored common registry and
optional tutorial controller. Startup and clock publication use that registry
instead of a two-registry allowlist. Existing story/social/Patrol admission
checks pass, and the expanded combined/separate startup test covers both raid
variants. Full BAP and game suites passed against the remote source snapshot
before the additional raid startup cases; those cases independently caught the
new adapter's initial event-registration error and the clock registry assumption.

Normalized raid and ambient sensor catalogs are embedded. There are157 authored
raid squad definitions (22 Abyss,135 Dark Lens, none at entrance); member arrays
are alternatives, not spawn counts. The package supplies eight entrance bridge
object placements and the plate controller near[-65.55,55.65,15.09]. These are
object coordinates, not validated safe teleport poses.

Read-only Ghidra work uses pristine1.24 ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.
Addresses such as0119bac0 name schema metadata, not executable consumers.
No additional game patch has been made.

Native candidateB uses the custom Linux RPCS3 build, LLVM PPU/SPU, disposable
`crota-end-20261006.sqlite`, baseline fixture
`native-destinations-20261003/prepared.sqlite`, character
`generated-destination:titan-light8` (level40/light8). No assists so far.
Boot ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
CandidateA was replaced before any raid launch after the new offline startup
cases exposed its registration bug. All encounter mechanics remain pending at
this point; registration/startup alone are not raid acceptance.

### Director availability recovery

The fixture's entitlement correction and Light300 recomputation did not expose
Crota. The authored group80a5e246 identifies normal availability runtime00e9
and hard00eb (hard also requires normal completion00e8). Neither availability
flag maps to character source slots. Reverse table80a5f24a and the native
investment manager led to schedule80a5e214, with effective timestamps1418115600
and1420534800 respectively. Ghidra00c5ab70 applies scheduled runtime statuses;
00c5b068 source1 reads those statuses from summary+3c and scalar values from+108.
Those formerly unknown summary members were renamed and registered activities
now have explicit availability policy separate from character progression.

CandidateC SHA-256
`15d6f72e7d3910f75205c10d6e767f5fa3c01041a950b0553f049ce896b81137`
contains that publication. The first full BAP run found an old test's fixed
36-byte summary assertion; it was changed to check its actual timestamp
requirement, and separate behavior tests cover the two authored availability
boundaries and absence of character completion/checkpoint grants. Focused
availability/bootstrap tests pass. CandidateC is in the disposable trial;
raid visibility and encounter behavior remain pending.

CandidateC login accepted after emulator restart renewed the RPCN ticket.
The client received runtime00e9/00eb but the node stayed gray. A single further
fixture change to selected-character296 (runtime06e3/public6997110f), the
condition for authored Director state3, made the skull visibly interactive.
No completion106/107 or later checkpoint flags were set. Both attempts to
observe00c5be74/00c5be6c with software RSP breakpoints returnedE03; each detached
and left no breakpoint. The fixture discovery result is independent of that
unsuccessful debugger probe. The shared phase-publication tests now include
normal/hard Crota and pass failed-write/retry/next-scene behavior; the complete
BAP/game/bapwire suites passed in raid-tests-5.log.

## 09:46–10:05 UTC: first native launch and identity correction

CandidateC admitted both an entrance-checkpoint launch and a fresh launch, but
both returned Lime before map loading. A read-only PINE watch of native
01abc89c's manager and01a27694's active activity observed stages27→28→30→25,
error55, with the active identity still `orbit`. This is a failed launch, not
an encounter test. No enemy, completion, or mission-sensor writes were used.

The fresh trial cleared selected slot477. The tooltip changed from Resume to
Select while discovery296 still exposed the raid. This corrects the earlier
interpretation of477 as entrance availability: it represents a checkpoint at
the entrance and is unnecessary for a fresh start.

The Director activity table80a60d9f nodes15/16 use `moon_raid_1` at their+2c
relative string, whereas scenario8108e004 is named `moon_hive_raid1`. CandidateD
corrects the global activity identifier to the former and includes owned phase
scene publication for both raid variants. Full BAP, game and bapwire suites
pass in raid-tests-6.log; native revalidation remains in progress. The isolated
source also prepares typed plate/trigger entrance annotations, not yet inD.

### CandidateD native admission and entrance survey

CandidateD's fresh launch reached Hellmouth with native active identity
`moon_raid_1` and transition stages31→33→34→35. No checkpoint or completion
flags were set. The global identity members were renamed to
`ActivityIdentifier` to keep the Director name separate from the packaged
scenario name. A regression case checks both normal and hard identities.

Ordinary controller travel reached measured player pose
(-66.3047,55.5312,13.3133), within the authored entrance plate volume. CandidateD
had not enabled the plate/trigger controllers; no activation was established.
The visual driver's identification of a formed bridge was rejected: the
visible fixed approach geometry is not sufficient evidence. The preceding
safe approach pose is retained in
`tools/input_examples/routes/crotas_end_entrance.json`; all movement in this
survey was controller-driven, with no health/super/teleport assistance.

Read-only native interface resolution traced object authorization through
0027a304→002905d4→002151d0. The latter creates/removes the authored placement
according to the enabled byte and forwards dynamic arguments through00214254.
Trigger29 applies its eight-byte authorization at00c13974; monitor28 applies
its twelve-byte authorization at00c132b8. Neither is inferred from controller
names alone. CandidateE enables the sigil object and authored player triggers;
BAP, game and bapwire suites all pass in the remote raid-tests-7.log. E is now
being tested. Entrance mechanics, encounters and raid completion remain pending.

### CandidatesE/F: native plate incident and generated bridge

CandidateE enabled the authored sigil and trigger controllers. Walking into
its plate volume produced incident2665 for `f8b8a075:29:40`, owned by the
fixture character. The minimized native event is retained in
`v2/internal/bap/testdata/crotas-end-entrance-rpcs3.json`. Guards require the
admitted primary character, loaded entrance and enabled controller. Behavioral
tests cover other-character/stream/scene events and pending scene transitions.

CandidateF publishes all eight authored bridge pieces with typed device
arguments after that incident. The visual survey initially looked south, away
from the span; its apparent failure was rejected after reviewing the camera.
A southeast view clearly showed the continuous luminous bridge. Ordinary
controller movement reached (-41.94,32.03,13.22) on the generated span without
jumping or falling through it. Read-only native inspection confirmed all eight
spawned entity owners and channel2 current/target1 with revision1. This is a
walkability pass, not a retail timing or raid-completion pass: the prototype
currently activates the pieces together rather than reproducing a recovered
stagger. The plate itself has not yet been animated.

Ghidra and read-only native component resolution recovered dynamic argument
8080279a's three `{revision, immediate revision, target}` channels. See
`notes/combat-checkpoint-protocol.md` for consumer/setter addresses and the
critical distinction between echoed targets and interpolated current values.
The corresponding Go members were renamed without changing wire or JSON
layouts. Full BAP/game/bapwire suites passed in raid-tests-12.log; subsequent
entrance-to-Abyss state-machine tests passed in raid-tests-13.log. Those phase
changes are not in the running F binary yet.

Assistance: E/F each used the measured entrance-approach route once, with
identity/physics guards and a write journal, then ordinary controller movement.
No health, super, enemy-state or mission-completion writes were used. Both runs
used the same marker-free EBOOT with provenance in
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

### Descent gate investigation

The first long bridge attempt drifted south of the authored centerline and
fell. Ordinary Square respawn returned to playable Hellmouth with the formed
bridge retained. A corrected route used the actual segment line
(-42.35,35.53)→(-37.37,31.35)→(-27.41,23)→(-14.77,12.39), rather than a45-degree
heading. It traversed the full span and end platform. The measured bridge-end
pose is retained in `tools/input_examples/routes/crotas_end_bridge_end.json`;
it must not be used before verifying formation in the current attempt.

Dropping through the central opening onF still caused Misadventure, before an
Abyss landing. Native family30 authorization resolves to00c14df4. For a family58
source it resolves the volume and calls00158e34 when operation1 (creates the
volume entity), otherwise00159364 (removes its entity);-1 makes no change.
The generatedG candidate removes the specific authored kill volume58:70 when
the entrance bridge opens and advances the lifetime/objective on the separate
owned descent trigger29:42. This is an explicit native command, not a player
invulnerability or completion-memory write. G's binary SHA256 is
`e9df6560708b6f0967953bf9376482373ecc743d133de0c41c3cafa6c96587c5`.
Dynamic descent acceptance is still pending.

The full `go test ./...` suite and CI-pinned staticcheckv0.8.1 passed on a3950x
for the G source plus authored scoreboard-slot resolution. Subsequent naming
cleanup distinguishes `directorActivityTypeMoonRaid` from a hypothetical
universal raid category. The baseline build and disposable fixtures remain
separate from tracked source. No checkpoint, encounter clear, boss gate or loot
acceptance is implied by these checks.

### Abyss landing and effect filters

CandidateG traversed the descent gate using ordinary movement after a guarded
bridge-end hop. The client moved through z-218 and natively relocated to the
Abyss near(65,-205,-849), committing Current16→0. This establishes the native
handoff without a server teleport or player-coordinate write during the drop.
It does **not** establish safe landing: terminal combat incident765 reports a
player death near(64.97,-204.78,-962.84). The client remained connected with a
black camera. Square respawn produced another death near(65.90,-210.57,-962.59).
The ordinary entrance respawn pass therefore does not extend to the Abyss.

Read-only native dispatch resolution and Ghidra recovered holder8080065c's
consumer00c12144, refresh00c1238c and target reconciliation00c11ef0/00c11968.
The filter reference resolves a family33 object-filter resource. Its predicate
vector is enumerated by00216014→00286778. Native002867f4 adds entities for
operation0 and removes matching existing entities for1; subtraction does not
enumerate a complement. Predicate808008f2's002868d8 enumerates the player list;
8080046e's00286d48 enumerates inside-volume entities on include/inside and
removes matching inside/outside entities from an existing set on exclusion.
8080091d resolves an AI actor through00255ba8; it is not interchangeable with
a family12 player resource reference.

The pristine1.24 ELF descriptor export independently gives808008f2 one2-bit
scalar, and8080046e a2-bit scalar, Boolean and nested808004b1 reference. Added
typed player/volume predicates use that layout. CandidateH enables the authored
starting protection object and tests the existing invulnerability holder with
players restricted to common volume446cbbee:58:7. This bounded landing policy
is a reconstruction under validation, not a recovered retail script. It must
not be treated as a raid-wide invulnerability setting or an encounter pass.
Focused BAP/game/bapwire tests passed before the H binary was built.

The four F/G terminal reports decode completely with the existing80803021
combat-tail codec. G's two landing deaths contain tail+2c4 hash17c90fa6, whose
FNV-1 preimage is `falling`; F's two upper kill-volume deaths omit that vector.
Both carry606/1165/1662/2658/2184, so the event list alone does not distinguish
the cause. Context+38 matches the map bubble hash (Hellmouthba44193c versus
Abyssfb3eada3). This is supporting evidence for fall damage, not permission to
assign semantic names to every remaining combat field.

The first H emulator boot stalled at character select before raid launch:
PINE responded, but screenshots and game traffic stopped changing. Restarting
the owned client, with the same H server/binary/configuration, reached Orbit.
No server protocol change was made for that stalled boot.


### H: safe native descent verified

H binary SHA256 `77a3b8eb23639dc963dab06f1bf474b2e679bb0cf7734c2160962a78049d2a6b`
passed the descent on the second client boot. After a guarded hop to the
previously measured, formed bridge end, ordinary controller movement entered
the shaft. Current16→0 committed at Unix1791288667.2634273, primary connection2
frame716. The native descent settled at actor(65.7420,-210.7324,-964.1827),
camera4, with visible terrain/HUD and Shielded. No terminal player-death report
occurred. No health, super, enemy or sensor memory writes were used.

A visual-driver done response at shaft depth4.59 was premature and was not
accepted. The supervisor waited for Current0 and the stable measured landing.
Ordinary walking reached(28.9488,-241.4613,-964.5002), outside the starting
volume, and removed Shielded without killing the player. Read-only holder
state+174 changed from attached to empty. A guarded replay of the measured
landing route succeeded; Shielded returned after a further ordinary forward
step, with holder+174 true again. Native001596d4→00156460 reads cached volume
contacts, explaining why the stationary hop alone did not restore membership.
Player predicate enumeration was independently checked: the player-list
entry+54 matched the actual player-owned entity ID.

The measured landing route is retained in
`tools/input_examples/routes/crotas_end_abyss_entry.json`. H plus the shared
filter-header validation passed the full Go suite and staticcheckv0.8.1.
This validates entrance/descent and bounded landing protection only. Roaming
Abyss enemies, darkness, later encounters and saved raid checkpoints remain
separate acceptance targets.


### I: native Abyss effects and roaming population candidate

CandidateI SHA256 `792120936c91b4566bfd55001d056b3a0651b3510851f3657fc546a987f5ae2d`
enables the authored darkness holder for players, grid objective and grid entry
triggers. The four roaming groups use their authored Thrall/Cursed Thrall
categories. Five plus one per group is a bounded reconstruction quota, not a
recovered retail population. Shared population witnesses prevent initial empty,
stale, or sparse state reports from causing replenishment. A meaningful runtime
test covers entry deduplication, stale sequences, population depletion and
reopening persisted state. The first test found missing MissionCommon source
composition; after fixing it the focused Crota runtime tests passed. The BAP
and bapwire suites also passed. Dynamic Abyss acceptance remains pending.

Package inspection found pattern8108e111, referenced by darkness component
8108e0f9. Its literal expressions use illum_device_state (FNV-1 3446f483),
darkness_snare (74692c52), a zero floor and10 ceiling, and thresholds1/10 for
movement-mode and sprint restrictions. The initial protection object uses the
same illumination-variable hash. This strengthens the choice to attach native
logic rather than reproduce stack changes on the server.

Separate boss-component inspection found Crota component8108e4cb referencing
pattern8108e5b5 (`crota_immunity.pattern.tft`), which spawns entity8108e5a8.
That entity includes vitality component8108e671 and event component8108e672.
This identifies an authored immunity mechanism; it does not yet establish
shield/relic damage acceptance, duration, or a functioning Crota encounter.


I confirmed a stable native descent, Weight of Darkness accumulating to10, and
stack removal from10 to zero by walking into the starting protection. It did
not verify an exploding maze lamp. Read-only live component resolution then
identified the repeated maze lamps as destination entity810b001e. Instances
near(4,-210,-964.13) and(-34,-240,-965) share illumination-variable component
808ea147 (initial state0), interaction/pattern component810b0061, event
components810b005e/005f, and volume component810b005c. The starting protection
instead uses8108e104 with illumination initially1. Their authored destination
package is ps3_moon_hive_raid1_destinati_0458_1.pkg.

The visual route reached a safe first-lamp approach at
(14.821639,-216.855225,-964.778564), heading3.191437, before the client returned
to Orbit for inactivity. The driver had used movement/camera only; this is not
a protocol disconnect or lamp pass. The measured pose is retained in
`tools/input_examples/routes/crotas_end_first_lamp.json`. Future exploration
includes purposeful Ghost objective inspection and actual combat input.

Static volume inspection also showed I's grid-level triggers govern deeper
maze elevations and should not delay the initial roaming groups. CandidateJ
starts them after a committed primary Abyss scene and its complete controller
publication. Tests reject other streams, uninitialized/unvisited scenes and
pending scene writes. Its dynamic spawn check is still pending.


### K: native population, combat and first maze lamp

CandidateK SHA256 `9c65152a514a636c45947ac7ff3b8abb80134c9ee810ebf29f3750bf83b1b44f`
retains J's committed-scene activation and supplies the authored lower-grid
squad routing (selector3, attachment row2). The native objective consumed a
full zero revision vector. Four squads independently reported six live members
and then active combat, with visible level30 Thrall and Cursed Thrall pursuing
and attacking the player. The independent ELF decoder classified ten actual
player-attributed kill reports before the later survey segments; compact
evidence is [retained here](../captures/rpcs3/analysis/20261006-crotas-end/abyss-combat.json).
The observations also include witnessed depletion/replenishment; exact retail
quotas/delays remain unrecovered.

The first maze lamp near(4,-210) illuminated during ordinary walking to
(8.917727,-208.828751,-964.440247), recorded at Unix1791295232.019781.
Weight of Darkness dropped10→9. A subsequent screenshot showed an orange
lamp, then darkness accumulation resumed. Read-only variable-component
inspection found current value2 at runtime+20 for this lamp, compared with0
for the15 untouched lamps. The actual explosion flash/damage timing was not
continuously observed, so that stronger claim is not made. The measured
`crotas_end_first_lamp_active.json` route replayed successfully after burnout;
a teleport does not reset its native state.

This survey used bounded100x player health/shield scaling and damage refresh,
guarded player hops to measured poses, and later pause-while-thinking assistance
with network pumps. No enemy health, mission sensor or completion writes were
used. The read-only Striker-super probe found no supported component and refused
to write. The disposable character's subclass/special/heavy unlocks are not
fully provisioned despite its level40/Light300 display; fix that fixture before
relying on those abilities. Standing to clear replenishing Thrall stalled the
visual driver; later steering prioritizes movement through visible gaps.

Native80800560 dispatch recovered AI-objective authority00198fbc. The24-byte
vector contains per-policy reset revisions: changed entries reset the associated
row's cached state. The final word resets the latched trigger mask, populated
by00198d08 from authored trigger references. `PolicyRevisions` and
`TriggerRevision` replace ambiguous Go names without changing wire or JSON
values. The former public-world comment incorrectly called the first byte an
enable flag; it now describes the native reset behavior. The full Go suite and
staticcheckv0.8.1 passed after the rename. Later maze routing, exit bridge,
other encounters and durable raid checkpoints remain outstanding.

### CandidateL: grid progression and combat fixture correction

Moved initial lower routing into startup authority. Authored triggers83/84
advance roaming groups to middle and85 to upper with sparse publications,
without restarting populations. Depletion preserves routing. Behavioral checks
cover pre-entry/repeated/trailing contacts, reopening and retained population.
This furthest-region policy is reconstructed; retail group assignment/counts
remain unrecovered. CandidateL SHA256 is
`d7276dac63521ed639bc4eccd3b3a4e4be6ff97e68e001f5204bbf33b5a9c10f`.

CandidateK eventually returned to orbit through the ordinary inactivity
watchdog while analysis was in progress. No subsequent maze progression was
claimed from that run. CandidateL starts a fresh client. The disposable fixture
was missing both subclass talent rows and weapon discovery overrides; installed
the hardware-supported Striker9/12/15/24 layout (3210XP) from the same package
catalog used by the importer, and special/heavy/primary discovery slots614–616.
These are test-character preparation, not raid rewards or server defaults.

Full `go test ./...` and staticcheckv0.8.1 pass on the candidateL source,
including sparse-route retention tests. The changes have been integrated into
the main workspace without replacing the preexisting Patrol work. The new
Striker fixture still does not expose the guarded super component; the probe
refused again without writing. No super-assisted raid acceptance is claimed.

### CandidateL second lamp and checkpoint selector table

Fresh admission and the guarded entrance route activated the plate, drained
the bridge publication, and reached Current0 naturally after the shaft. All
four initial groups reported six members. Ordinary walking reached a second
lamp approach at(-35.8558,-232.7296,-963.5536), then darkness cleared7→2.
A later read-only variable survey found first/second lamps state2 and fourteen
untouched lamps state0. A visually obscured frame had camera pitch−1.0 and
forward.z+0.85: melee flinch was pointing the camera upward. Route guidance now
requires leveling the view before treating such a frame as unseen terrain.

The complete normal/hard checkpoint selector arrays were decoded from
Director80a60d9f:808017f8, record starts14de0/14e30, stride8. Runtime flags
0931–0936 and0937–093c map entrance acbd7f9a followed by the five later phase
hashes. Final uint16 remainsffff. This is metadata recovery only; persistent
raid checkpoint and reset implementation remain pending.

CandidateL source provenance and native observations are preserved in
[candidateL evidence](../captures/rpcs3/analysis/20261006-crotas-end/abyss-lamps.json).
The local respawn returned to the Abyss starting protection. This does not
establish persistent character checkpoint storage or a retail full-party wipe.

### End-of-pass scope and teardown

The third-lamp exploration stopped after leaving the measured ground near
(-65.98,-222.71,-964.32) and dropping to(-70.25,-216.78,-969.65). The playable
camera ended and both driver and vitality helper refused further actions. No
third-lamp or upper-region success is claimed, and that approach is not a safe
teleport route. The second-lamp measured hop did pass after an ordinary respawn.

Completed: authored admission/layout, entrance plate/bridge, native descent,
initial roaming population, native darkness and two lamp cycles, local respawn,
typed device/filter/revision fields, and complete checkpoint selector metadata.
Behavior tests cover routing progression and sparse population retention.
Still pending: upper maze acceptance and retail population/timing recovery,
exit defense/bridge, all Dark Lens encounters and boss gates, full-party wipe
policy, persistent weekly checkpoints and completion/rewards. This is a partial
implementation, not retail raid parity.

Full Go tests and pinned staticcheckv0.8.1 passed. All tracked/pending Go files
are gofmt-clean and git diff --check passes. No changes were committed or pushed.
The owned RPCS3 process and test containers were stopped; the teardown restores
the backed-up server binary/start script and client configuration/launch files.

Teardown verification: server/client1/client2 containers are stopped. Restored
server binary, server/start.sh, client1/config.yml and client1/launch.sh all
match their preflight SHA256 values. Client2 was never started or altered.

### Continued implementation: Abyss exit defense

The next work items are exit defense/bridge acceptance, the native transition
into Dark Lens, then the bridge, hallway, Deathsinger and Crota encounters.
Persistent checkpoints, wipe behavior and rewards still require implementation.

Added a durable Abyss finale state machine, owned plate/exit input, staged
bridge devices, mid-defense Ogres and a far-side population. The original D1
DestinyTracker guide establishes one-touch activation, waves during defense,
Ogres around halfway and darkness removal on completion; it does not provide
an exact timer. Seven devices are authored near-to-far at Y-462.91 through
-502.28. The current20-second segment cadence (last starts120 seconds after
activation, followed by its native three-second travel) is an explicit
reconstruction, not recovered retail timing. Counts and assignment to the
finale AI rows also require native acceptance. No retail parity is claimed.

Behavior tests exercise reopening, stale/early timers, duplicate activation,
late callback delivery, final segment travel and exit-only phase advancement.
The BAP/game suites pass on a3950x. The disposable fixture's Striker node0 was
missing; its package ability slot3 now selects the super before the next login.
The prior guarded helper refusals performed no super writes.

CandidateO runs the exit-defense prototype (SHA256
859de0f29bcc5124eb2eca9c0f610187c22d3eac93d179a4d3ca4af6bf1d9069).
Native admission, plate, descent and all four six-member groups succeeded.
The super helper still refused after adding node0; no super writes occurred.
Bounded player vitality assistance and measured second-lamp travel were used.

During this run, tag8108e081 established that scenario29:44 references the
actual phase-completion volume58:67 (Y-733.01..-686.92). CandidateO's29:86
instead references finale crossing volume58:102 (Y-690.00..-675.64). Source
now selects the scenario trigger; the running candidate remains earlier and
cannot validate this correction without a later deployment.

Read-only live monitor dispatch then resolved808006d5 methods2/3 to00c132b8
and00c13308. Ghidra shows the filter reference, mask intersection, nonempty
and equality tests, population count, and echoed authority scalar. Codec
field names now reflect the recovered meanings without changing the layout.

### Continued traversal and shared deadline implementation

CandidateO reached the third and fourth lamps through ordinary travel. Native
Weight of Darkness fell10→4 at the third and10→8→6→0 at the fourth. The measured
third-lamp pose passed guarded replay after ordinary respawn. The fourth-lamp
and south-exit poses are recorded but have not yet been replay-tested. The
fourth-lamp obstruction east of x-140 required a western detour before travel
south; repeated blocked input was not evidence of progression.

Player-only vitality maintenance remained bounded to600-second runs with owner
and component guards. No enemy-health or completion writes were used. The super
helper still refused, and a read-only scan found no live80802afe component. A
one-off decoder of the actual candidateO S7b at1791302370.632 confirms owned
character2000000011f35ec8 received ability patterns[32,-1,7,9,13], including
Fist of Havoc9. This rules out an omitted super field in that publication; it
does not establish native activation. An attempted ordinary API reequip returned
401 from an expired local token and changed nothing. The old successful fixture
had StrikerXP68316; this fixture has3210. That difference remains a hypothesis,
not a proven cause.

The new Abyss deadline now shares one activity-owned timer implementation with
Restoration and Warmind. Policy retains each mission's required streams and
clock input; the helper owns cancellation, stale-callback generations, liveness
checks and durable event delivery. Retirement cancels the timer for all three
missions. Full Go tests and staticcheckv0.8.1 pass after the refactor.
CandidateP (built, not yet deployed) SHA256:
b5323980dacc9add8ff02d5307a1ea22f480640651d77668034f1973edd844fe.
It also includes the corrected scenario phase-completion trigger29:44 and the
monitor semantic names. CandidateO remains the live prototype.

Read-only Ghidra additionally confirmed squad authority0020d1dc stores+68 at
runtime+348 and+6c at+34c;0020c714 removes/adds the squad in the old/new objective
attachment lists. No additional meaning for+68 was established. Bridge package
policies and firing-area references are recorded in the compact raid AI-route
artifact; no speculative Swordbearer attachment has been added.

For route orientation, consulted Blake Robinson's2015 Abyss map via
https://destiny.bungie.org/n/1364 and the original post
https://www.reddit.com/r/DestinyTheGame/comments/2t9id9/3d_illustration_of_ce_abysslamp_room_wip/.
This is a visual reference, not measured player coordinates or proof of safe
teleport landings. Bulk completed-trial PNGs were archived to the owned remote
research directory before removing local copies to recover disk space.

### Candidate Q and upper-maze trial

CandidateQ deploys the shared deadline helper, corrected Abyss exit trigger,
monitor field names, and the two authored maze Knight routes. Binary SHA256:
b5bba738e4c51ef8b336bcd1087d197f9f76b477ccd1daa601de1c46c45010e1.
Package-derived Knight routes and firing geometry are preserved in
`captures/rpcs3/analysis/20261006-crotas-end/abyss-knight-routes.json` and
`abyss-knight-geometry.json`. The controller-binding behavior test validates
all generated Abyss encounters against the extracted scene catalog. Full Go
tests and staticcheckv0.8.1 pass for this source revision.

The disposable character now has StrikerXP68316 (matching an older successful
super trial), node20 selected, and Lift in its movement ability slot. This is
an isolated fixture experiment, not a production progression grant or an
established fix for the missing super component. No raid progress was granted.
The priorO traversal reached a measured north approach to lamp five, but its
last westward crossing from approximately(-137,-294) fell into a pit. Neither
lamp five nor the exit defense has yet passed native acceptance.

Q restored the native Striker super: the entrance HUD showed Super Charged,
and the unmodified inspect-only helper found live definition80a73e7b/schema
80802afe with energy=published=1. Both XP and Lift selection changed, so this
trial does not isolate the responsible fixture field.

Q then exposed a landing failure at about20FPS. Three unassisted descents/
ordinary respawns died near(61,-210,-962.7); the existing combat decoder
consumed their172-byte reports and recovered falling hash17c90fa6 in tail+2c4.
The intended filter and holder authority were present natively. A subsequent
ordinary respawn with bounded player-only vitality maintenance reached the
floor, where Shielded appeared and holder+174 became true. This suggests a
contact/attachment timing boundary, but the cause is not yet proven. Earlier
H/O successful unassisted landings remain valid observations; they do not
establish reliable protection across this fixture and timing variation.

The saved fifth-lamp north approach passed guarded replay onQ. Bounded
600-second vitality and super maintenance are now active for maze exploration.
They change only the owned player; no enemy, sensor, or completion writes were
made. Subsequent maze observations must disclose this assistance and cannot
be cited as an unassisted landing pass.


### Sixth lamp and solo checkpoint reconstruction

CandidateQ ordinary travel passed the fifth-lamp eastern detour and reached
lamp six at(-140.022583,-350.200470,-948.554810). Darkness visibly fell7→5→3.
The sixth-lamp route then passed guarded replay inQ7. Player-only bounded
health/super maintenance was used; no enemy, controller or completion writes
were performed. A later attempt around(-150,-368) fell into a pit; the seventh
lamp and exit defense remain unverified. Bulk screenshots and helper journals
were archived on the owned research host; the measured reusable route is
`tools/input_examples/routes/crotas_end_sixth_lamp.json`.

Ordinary respawn left native lamps spent. CandidateR extracts the existing
solo checkpoint unload/rejoin mechanism from the strike adapter. Mission
policy now supplies scene identity, common registry/player slots, wipe key,
countdown, retry event and reset constructor. Crota's initial implementation
supports the Abyss only, and only for independently verified solo ownership.
The four-second delay remains reconstructed policy. It is not a retail party
wipe predicate or durable weekly checkpoint implementation. Statistics retain
the admitted raid scoreboard registry. Event IDs distinguish encounter attempts,
and defense timers carry the attempt epoch. The generator resets the resident
raid global union and current map controllers using authored definitions and
existing typed initializers. Native lamp restoration remains a live-test target.

CandidateR SHA256:d3aa02ee4a92c719f640fc3bd67ae306d26a76544acdb8e141010bb1e1179044.
Full Go tests and staticcheckv0.8.1 pass. Behavioral tests cover raid player
slots/registry, preserved counters, party-death exclusion, invalid retry and
old timer rejection. Existing strike reload/delivery tests also pass.

Read-only Ghidra recovered holder8080065c's optional direct target collection
at+10. Player collection80800c8f with empty selector80800e32 enumerates20
participant slots in00c742d0;00c73b1c/00c73a70 resolve live avatars and skip
missing ones. The existing+08 filter takes precedence. Added a typed codec;
this pass does not activate a new holder effect. A one-off generated157-bit
record was independently decoded using pristine1.24 ELF descriptors, consuming
all bits and recovering both selectors. The compact result is
`captures/rpcs3/analysis/20261006-crotas-end/holder-direct-target-codec.json`;
the temporary codec probe was removed rather than retained as a roundtrip test.


R reached ordinary character admission/orbit. Before launching the raid, a
publication-path audit found the hard-wipe timer stage still required common
registry4786c0e0. Its validity check now requires the typed hard-wipe family34;
the checkpoint's authored definition supplies the key. A behavioral publication
test checks the raid key, reserved header clock and40-tick duration. Another
checks scoreboard player/world-clock retention. Focused BAP/game tests pass.
CandidateS SHA256:e4aa0c532c49a91683795f8d6c1e1af36ce083bcd7b4dae6c6c2b08b2db21182.
R was stopped before a death trial; S replaces it for native checkpoint testing.


S reached a stable unassisted Abyss landing with no death incident and all four
roaming groups reporting six members. The saved first-lamp pose replayed and
Thrall visibly attacked. No health/super assistance was running. This single
landing does not resolve Q's timing-dependent fall deaths. The level-up tutorial
overlay remained visible; it was not used as a gameplay/protocol assertion.

A second integration audit found solo eligibility still queried strike
matchmaking. Raid Director selections never enter that service. CandidateT
uses the raid primary's admitted membership instead: matching owned identity,
exactly the local connected bit, no foreign reservations or replication
recipients, a current main-session launch, and completed admission. A reported
fireteam peer vetoes eligibility. Missing membership fails closed. Strike
eligibility keeps its prior matchmaking guard. The actual S participation
reports were decoded (22 reports): slot0 owned account, other19 account keys0.
The temporary probe was removed. Tests cover unknown membership, connected
peer, reservation, foreign identity, old launch, unpublished admission and
reported peer. Full tests/staticcheck passed before deployment, with the last
reported-peer case checked separately.

CandidateT SHA256:0ccf3a00bf0cd6beec80b4da19242ceb410eb9c8540c2d6adcc791fe525621ac.
S was stopped without claiming a checkpoint pass; T is the first candidate
with raid-specific eligibility and the generic wipe publication path together.

### Candidate T connection-identity failure and U correction

T entered normal Crota's End (`crotas-end-8638938134c165105764672ec579502b`),
formed the entrance bridge and survived an unassisted descent. The guarded first
lamp approach followed by ordinary movement removed Shielded; pursuing Thrall
killed the player. The durable raid state recorded one death and interrupted=true.
The checkpoint then rejected Current{ordinal:0,index:0,hash:c22b3fee}: its policy
had incorrectly used the scenario state hash53ff6ee4. The resulting frame error
closed the primary; reconnect attempts did not establish recovery. T is not a
wipe pass. The emulator and server were stopped after preserving the trace and
screenshots; no health/super assistance was used.

The preexisting native reference analysis in
`notes/client-world-architecture-static-re.md` already establishes that a C15
connection hash is independent of its destination index. U removes the hash
from checkpoint scene policy. Arming validates the authored scene index and
freezes the actual committed, owned reference; every subsequent operation still
requires that complete reference, including its hash, to match. This also avoids
rejecting another valid entry connection to the same strike scene. No captured
raid connection constant was added to production. Behavioral coverage uses T's
reference plus an alternate connection, rejects a mid-reset hash change and
foreign scene indices, and exercises scene construction before publication.

CandidateU SHA256:415ed4ea2368758a8fa77a05b618b999bd171f5a5628eb202c4597937aa3d710.
Focused BAP/game tests, full Go tests and staticcheckv0.8.1 pass. U is deployed
for the repeated native wipe test; no dynamic recovery success is claimed yet.

The existing session-level checkpoint integration test now also runs the Abyss
scene constructor/common layout. It translates only the entry connection and
player sensor key in the independent strike input fixture; native payloads,
ordering, release acknowledgements, write-failure retry and fresh-player gates
are preserved. The full unload/rejoin/resume sequence passes for the raid
adapter offline. This is compatibility coverage, not a claim that the raid
client emits an identical sequence. The new case was run after U's full suite.


### Candidate U native reset stall; V read-only barrier probe

U repeated the unassisted descent and actual Thrall death. The connection-hash
correction allowed native C20/C19 release, C11 unload/rejoin, and C15 Extra3/4
with Goal returning0. However, no fresh C06 arrived after either reset S05.
The server correctly withheld player resume; the primary eventually timed out.
This is not a successful checkpoint. Pre-death and late lamp surveys both
showed zero illumination, so this trial also cannot establish lamp reset.
The sensor catalog collected after timeout had no live sensors and is not
valid evidence about the preceding stall.

Static comparison confirms the checkpoint includes the complete authored Abyss
sensor set. A suspected omission of group1 local residents was disproved:
this scene has no such local records. V repeats the same U server binary with
read-only live sensor sampling before timeout, without health/super assistance.
The original signed-manifest ELF provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.


V identified the actual barrier. Before death, all140 live sensors had
initial_pending=false. After the native reload, exactly f72adf7f:17:64
(`shrieker_activation_timer`) remained pending. See the minimized read-only
survey `captures/rpcs3/analysis/20261006-crotas-end/checkpoint-initialization-barrier.json`.
The generic checkpoint filter incorrectly treated every family17 timer as
player state; the scene completeness test repeated that mistake. Removing the
test exclusion fails on this exact authored timer against U source. The fix
reserves players/scoreboard and only the common registry's timer, preserving
encounter timers in construction and checkpoint validation. The completeness
assertion now covers every authored sensor after the owned supplement.

CandidateW SHA256:3d27cd8eee1094004c460535f1c1c1fe2546f2636a93cbf37741076f0ff35c38.
Focused BAP/game tests, full Go tests and staticcheckv0.8.1 pass. V was stopped
before its stalled primary timed out; W is deployed for recovery acceptance.


### Candidate W native recovery and continued maze trial

W completed the previously stalled unload/rejoin sequence: the live survey
found140 sensors and no initial-state pending flag, fresh C06 resumed, and
the client returned to first-person gameplay with fresh Thrall populations.
The trial nevertheless recorded six deaths before assistance: three initial
environmental deaths, an actual Thrall death near the first lamp, and two
further environmental deaths around the respawn location. Null-attacker
incidents near the landing do not prove a particular damage mechanism.
The native checkpoint protocol is functioning; safe, stable respawn remains
an open issue. No lamp-reset success is claimed from all-zero surveys.

Bounded player health/shield scaling and Striker super refill were then enabled
to continue the maze. First-lamp illumination was observed at2, establishing a
nonzero state for a later wipe comparison. The first sixth-lamp hop refused all
prewrite guards under damage flinch; no write was attempted. The next guarded
hop passed, then an ordinary super input was sent. The ignored run directory
name `sixth-lamp-w-after-super` is misleading: that hop preceded the successful
super input. A fresh continuous Luna conversation drives subsequent exploration
using screenshots, pose telemetry and bounded controller actions only.

The ordinary sixth-to-seventh route advanced to(-145.60,-365.44,-948.36),
then its next southward input fell into the known pit. The visual harness
stopped when playable camera ended, and both assists stopped on the lifetime
guard. The server recorded death7, retained8 actual combat kills, reset
sceneEpoch8→9 and spawned new groups. The new actor had baseline65/85 limits.
A read-only lamp survey after reset found all16 illumination states0; the
first lamp was2 before this attempt. Minimized evidence is preserved in
`captures/rpcs3/analysis/20261006-crotas-end/checkpoint-lamp-reset.json`.
This establishes native lamp reset, not completion of the Abyss.

The exit policy also now advances durable scene and sceneEpoch when selecting
the Bridge phase. Previously it left the attempt labeled Abyss. The existing
completed-crossing/reopen test covers the correction; focused game tests pass.

The final checkpoint publication audit found another family17 assumption:
retained authority reset all timer records to the common inactive player timer.
It now changes only the admission registry/timer key; encounter timers retain
their scene policy. Focused BAP Crota/checkpoint-session tests pass. These
retained-state and Bridge-scene fixes are not deployed in the live W binary.

The next route used the2015 Blake Robinson map linked by
https://www.bungie.net/en-us/Forums/Post/94848075 as navigation guidance.
Ordinary movement reached the outer path at(-164,-375.7,-949.8), beyond the
previous fatal sixth-to-seventh pit. The measured pose is preserved in
`tools/input_examples/routes/crotas_end_sixth_lamp_pit_exit.json`; it has not
yet passed guarded replay. The earlier direct hop from the respawn to lamp6
was refused before writing by the250-unit limit. Going via the already
measured first-lamp approach passed both guarded hops.

### W continuation: ninth lamp and native idle return

Ordinary travel reached ninth lamp at (-55.3183,-363.1509,-948.5679). Darkness fell from ten to nine and then six. Saved the measured approach as `tools/input_examples/routes/crotas_end_ninth_lamp.json`; guarded replay is not yet confirmed. At 21:03 UTC the client returned to orbit with the explicit “STILL THERE?” inactivity dialog, despite continuous stick travel. The driver had not followed the steering reminder to use purposeful button actions. The route now requires a button action every five decisions and records that in driver memory. No inactivity checks are disabled. This was not a raid completion or checkpoint reset. The existing emulator session is being relaunched into the same normal raid.

Further read-only RE enumerated all thirteen native object-filter dispatch entries at01aa4858. Predicate80800623/00581308 enumerates players and queries components exposing808027dc, then calls the virtual predicate through00291dc0 with its supplied hash. This does not yet establish sword-carrier semantics. Hash predicate80800952 checks membership in a per-player hash vector through00158110/00158358; it is not yet established that a sword-equipped player has an appropriate token. No speculative predicate was added to production.

The new W instance (`crotas-end-671092b096c7100e1e73a3229ef22070`) reproduced two descent/respawn environmental deaths before assistance. With bounded100x player vitality and super maintenance active, first-lamp guarded travel succeeded. The initial ninth-lamp attempt refused before writing because the player posture had not settled amid attacks. A real Striker super and ordinary movement cleared that condition; a new guarded attempt passed. The same visual-driver thread then resumed at lamp nine. Camera-height telemetry was misleading under flinch: one frame reported camera height0.87m while the actual actor head was1.617m above its feet. Updated the helper to provide both values and removed the categorical camera-height crouch claim; sent the correction to the ongoing driver. No memory guards were relaxed.

### W continuation: navigation, respawn and attached-effect filter

The W7 southern detour reached(-40.61,-307.32,-946.12), but eastward continuation
died at(-32.99967,-307.6385,-954.1179). The ensuing checkpoint fall died near
(64.98642,-204.85162,-962.8327), with the already-identified falling hash17c90fa6
in combat tail+2c4. W8 reached the west rim(-40.76,-286.43,-951.06) then walked
northeast into the visible circular pit. W9's westward attempts remained blocked
by rocks/attackers and ended in the original pit near(-51.96,-287.86,-953.08).
These were failed navigation trials, not evidence of a maze progression defect.

The replay helper's unchanged posture check rejects the camera-height change
caused by importing steep downward angles. W10 used the existing preserve_view
option; the southern-detour hop passed all guards. Earlier post-write failures
were inspected without repeating their writes. New route records preserve view.
One read-only respawn observation caught the actor at z=-858.72 with vertical
velocity-38.13, over100m above the landing. This confirms that repeated respawn
fall damage is relevant, but does not establish the missing spawn/slowdown policy.
No velocity, enemy-health or progression writes were introduced.

W10 walked south to y=-325 and east around the cluster, using real Striker
supers to clear Thrall. It reached(12.97,-321.00,-948.89) near lamp12. Darkness
fell from10 to8 on approach, and a read-only survey confirmed the lamp at
(11.30,-330.18,-951.03) in illumination state1. Lamp11 was bypassed and has not
been accepted dynamically. The persisted instance671092b096c7100e1e73a3229ef22070
recorded12deaths/33kills at the intermediate survey. Saved routes cover the
wide bypass and lamp12 approach. This is assisted partial traversal, not a full
Abyss pass. Completed W1–W8 bulk PNGs were archived on the owned a3950x research
host and SHA256-verified before removing local copies to free disk space.

The attached-effect filter RE is preserved in
`captures/rpcs3/analysis/20261006-crotas-end/player-effect-filter.json`. The live
component-table survey resolved808027dc through80aac612, distinguishing the
status identifier predicate from80800952's tag-list predicate. Sword identity
is still unresolved. Native method0104fc54 reads definition+5c; its complete
semantic meaning is not assigned.

Added passive Lens bridge scene initialization for the two plates, four totems
and two AI objectives using authored bindings. This alone does not implement
construction, sword gating or annihilation. Focused Go Crota/raid tests passed
on a3950x. The current live W binary predates this source change and the prior
Abyss-exit scene-epoch/encounter-timer fixes; no dynamic pass is claimed for them.

### Candidate X: continued acceptance and harness recovery

W10 reached the thirteenth lamp by ordinary travel at
(64.51474,-306.66068,-948.13257), with Darkness subsequently falling to4.
Saved `tools/input_examples/routes/crotas_end_thirteenth_lamp.json` with
preserve_view; guarded replay is still pending. Local disk exhaustion truncated
one final controller-transcript record. The original and valid prefix were
archived on the owned a3950x research host, along with completed controller
sessions and W1–W9 screenshots; checksums were verified before deleting only
those completed local bulk artifacts. Pose/action/evidence summaries remain.
The prolonged recovery lost the game connection, so W was stopped rather than
reusing stale actor identity or claiming a continuation pass.

X uses binary SHA256
`ecf7533c9147b236b62ec03e13ab75fa45fb2b12c9aba14908516ef53f0f949f`,
including the Abyss-exit scene/epoch fix, encounter-timer preservation and passive
Bridge initialization. `go test ./v2/internal/bap ./v2/internal/game` and
staticcheck v0.8.1 for both packages passed on a3950x. Emulator PID200415 uses
the same LLVM/custom build and baseline ELF recorded by
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The new emulator requires a fresh visual-driver conversation. Old assists ended
on teardown; no enemy-health, progression or sensor memory writes were used.

### X continuation and reversible Lens bridge candidate

X repeated the entrance and bridge-end guarded routes and reached the Abyss
landing alive through ordinary descent with bounded player-only vitality/super
assistance. A direct thirteenth-lamp relocation wrote the requested position but
failed post-write stationary verification after displacement. It was inspected,
not repeated; this is not a guarded-route pass. Ordinary travel then climbed the
eastern slope into the native upper region. X1/X2 remained around(76,-374) for
many decisions; local displacement and driver reports of progress were rejected
as a route pass. X3's due-south inspection instead followed visible outer-rim
floor to(76.31,-385.16,-930.21). Final-plate defense is still pending.

The new source candidate adds retained main-bridge plate occupancy,
construction/retraction, partial-work preservation and deadline revision checks.
A shared typed object helper preserves other arguments and advances native
channel revisions for repeated reversal. The four-second segment cadence is
explicitly reconstructed. The first near-plate contact starts the Swordbearer
and bounded lower Acolyte/Thrall populations once. The Swordbearer's broad-area
AI assignment remains a candidate; its selector hash has not been recovered.
Totem wipe, relic restrictions, Gatekeepers and far-side completion are not
represented as implemented by this change.

Focused behavioral tests and the complete v2/internal/bap and v2/internal/game
suites passed on a3950x after these changes. Tests exercise near/far handoff,
retraction, stale occupancy/timers, reopening, preserved partial work and native
revision monotonicity; construction cannot complete the encounter by itself.
The running X binary predates these main-bridge source changes.

Staticcheck v0.8.1 also passed for both changed packages. X3 subsequently
reached lamp14 by ordinary movement: Darkness declined from10 to9 near
(63.33,-387.79,-928.01), then5 at(58.84,-392.74,-927.40). The earlier approach
is saved as `tools/input_examples/routes/crotas_end_fourteenth_lamp.json`;
its guarded replay has not yet been tested.

The follow-up candidate extends solo checkpoint reconstruction to the Lens
bridge. It uses the existing lease/readiness protocol, scene32 and phase2/map4;
retry clears plate/construction state and retains accumulated statistics.
Focused/full BAP and game suites and staticcheck v0.8.1 passed. Binary Z has
SHA2560124fdc8d55f733d011e897f39b80d5cc22c1f7ca66d1ec02fe38fea7e8081ce;
it has not replaced the active X trial. Removed the unused script checkpoint
label which always said hellmouth-descent despite later phases.

X4/X5 entered an obstructed rock gap near(52,-378). The supervisor did not
repeat a rejected write: a fresh physics inspection passed, followed by a
successful guarded relocation to the newly measured lamp14 approach. X6 then
explored west from the more southern latitude nearY-388, reaching
(44.35,-387.20,-928.95) past the previous obstruction. Native enemy kills
continued to count, but no Abyss completion is claimed.


### X exit-plate activation and deadline repair

X6 passed west along the southern bypass, but moving north from(17,-379)
ended in a death. Two following landing deaths reproduced the known unsafe
respawn; the protocol itself reset the scene. Player-only assistance enabled a
stable landing on the third attempt. No failed position write was retried.
A guarded relocation to the measured southern approach(15.26,-385.63,-929.51)
passed. X7 then used ordinary movement southwest, reaching lamp16 with Darkness
falling10→9→4, then the final plate near(-11.74,-439.54,-929.10).

The actual plate incident activated defense at23:19:27UTC. Native Knight
population reported2. Stage0 remained stalled beyond its deadline: the raid
scheduler mistakenly required Warmind's separate role4 stream. This private
raid opens only primary role1, which owns every generated encounter command.
Both raid deadlines now require only that primary. A behavioral regression
runs the real timer and projector under a virtual clock, verifies the next
bridge-segment wire record with only one stream, and verifies no progression
after that stream closes. Full BAP/game suites passed; the earlier full
`go test ./...` also passed before this repair. Compact stalled-state evidence:
`captures/rpcs3/analysis/20261006-crotas-end/abyss-plate-deadline-stall.json`.

X stopped after preserving the failed defense; no completion is claimed.
AA uses SHA2569ed0f7a24dcaa04b3063913a6ae989fcd5c7bba052d43e6ceefc295de1e50eaf,
including the corrected stream dependency plus the previously validated-offline
Lens construction/checkpoint code. Existing disposable character progression
was backed up but not changed. The next run uses measured routes to avoid
re-exploring the maze. Timed defense will run without decision pauses.


Additional static inspection did not justify a new sword-drop field name.
Swordbearer8109621e differs from the Gatekeeper/Crota component in an
80800f3f subrecord with two scalars and reference81096511. The referenced entity
contains a damage-model component with recent_damage/current_damage variables;
that alone does not establish a relic pickup. Ghidra located the subrecord's
registration descriptors at011cd078/01243a1c/0125ca3c, but no confirmed consumer
or sword-carrier identifier was recovered in this pass. No speculative damage
or drop semantics were added to production code. AA BAP/game suites and
staticcheckv0.8.1 passed after the timer repair.


AA first timed defense: the actual plate incident started the persisted clock
at1791329777383. The client reported the last segment4:62 at1791329897.909568,
about120.5 seconds later; stage7 followed after the final travel delay. Native
Ogre1:31 reported one and then two members. This confirms the timer repair,
not yet Ogre visual identification or bridge traversal. The finale Thrall
controller1:32 remained state2 without a positive population witness.

Combat pushed the player west to approximately(-23,-449,-931). The driver
then moved south before recentering, fell, and triggered a correct solo reset
(sceneEpoch3, deaths1). This is not a bridge-collision failure witness. The
measured exit-plate route passed guarded replay again for a repeat attempt;
new bounded player assists used fresh ownership after respawn. No enemy or
mission-state memory writes were used.


AA repeat reached stage7 again and visually confirmed a level30 Ogre. It
registered12 more kills before another death/reset (sceneEpoch4, total kills36).
The super helper stopped after its first cast on an actor/camera guard; after
independent ownership/component inspection a new bounded helper was started.
The driver struggled against knockback and the retained Darkness10 penalty.

Native holder reports establish detachment at1791329901.7924013 on the first
attempt and1791330304.9115314 on the second. The second run still visibly showed
Darkness10 at1791330347. The bridge-clear publication must not remove the
controller which runs the native decrement/disable-mode patterns. CandidateAB
retains that holder and instantiates the authored protection lights without
bridge-device arguments. No game-state or enemy memory writes were introduced.


AB binarySHA256292662c88d8751a3c598e8aaf41927a560844801c22bc2d90e1d02048edf2ac7
passed the BAP/game suites and staticcheckv0.8.1. RPCS3PID258331 uses the same
tracked ELF patch manifest and LLVM setup. The normal Director selection script
was replayed successfully from the Solar System map. No additional fixture
grants were made. The separate assist probe now suspends read-only observations
if the camera demonstrably changes to following mode during a same-owner
observation. An unchanged camera or changed owner remains fatal;54 focused
assist tests passed. This affects diagnostic player assistance only.


AB's finale Thrall controller1:32 produced positive native counts1,2,3 and
replenished after a zero count. The first positive witness was1791331329.4829383;
after a clear at1791331346.0534606, its generation advanced and new members
appeared. The AI routing therefore does spawn members; AA's pending controller
is not sufficient evidence of a wrong route. Native spawn eligibility/capacity
can still limit the requested quota and remains to be explained. AB reached
15 real kills with no death during the first80 seconds of defense.


AB continued: first unpaused defense reached stage7 with20 real kills and no
death. Ordinary movement reached(-11.783,-453.917,-929.480), before the first
authored moving segment atY-462.911. A death during driver handoff was not
continuously observed and does not establish a collision failure. AB2 reached
stage7 with decision-pause assistance and30 total kills, then walked off the
east edge; no crossing pass. AB3 landing relocation failed its stationary/
identity guards entirely before writing; the subsequent death reset the scene.

AB4 tried a paused guarded hop, which the route tool correctly rejected because
its live-context guard requires running gameplay. The extended pause then lost
the activity transport. Reconnects reused the prior service token without a
new MsgServiceSelectRequest and repeatedly failed with “mission primary was
not transferred by validated admission.” This recovery gap is distinct from
raid encounter behavior. No guard was bypassed. RPCS3PID258331 was stopped;
PID277525 restarted with the same custom binary, ELF manifest and LLVM setup.

Diagnostic driver action batches now stop after an unsuccessful heading receipt
instead of executing the dependent walk. Focused behavior tests cover both
failed and successful headings. This removes one unsafe automation behavior;
AB2 had a successful heading receipt and is not explained by that fix.

The reconnect fix reclaims a closed admitted service lease only for the same
selection generation and complete join identity. Admission then invokes the
existing mission-resume path, preserving authority, clocks and command ownership.
The48 observed initial/repeated joins have identical40-byte identity records;
the47 reconnects omit service selection. Regression coverage checks retained
raid bridge state and rejection of live owners, changed connection identities,
and retired selections. BAP/game suites and staticcheckv0.8.1 pass. This fix is
not yet deployed in AB's continuing native crossing trial.

AB5 isolated crossing: ordinary final-plate activation1791333355673, guarded
return to measured landing, then unpaused wait through stage7. Both approach
and formed-bridge-start routes passed. Walking crossed the first authored
moving segment, reaching(-7.973,-474.145,-929.389). Screenshots show native
Darkness10→9→8→5. A later combined strafe/forward action under attack fell east
to(-3.314,-484.662,-945.943); the driver failed to recognize the falling Z
before trying another heading. Death triggered sceneEpoch3. This is a partial
bridge/light pass, not exit completion. Compact evidence is
`captures/rpcs3/analysis/20261006-crotas-end/abyss-bridge-ab5.json`.

Read-only pose plus a bounded landing calibration confirms positive left-stickX
moves west when facing south (X65.868→64.691 over0.5seconds). The unsafe drift
was not an inverted strafe mapping. Crossing retries should reorient after
attack flinch and avoid combined unobserved strafe/forward batches near edges.

AB6 repeated real plate activation and stage7, then actual controller attacks
registered two kills near the plate. Persistent attackers obscured the bridge
inspection; its bounded visual-check wait expired and no approach hop ran.
A subsequent death reset sceneEpoch4. No additional bridge traversal was
validated. The next trial returns directly to the already measured approach
after formation, avoiding a prolonged exposed handoff at the plate.

Additional read-only native/Ghidra tracing resolves holder Unknown04's
operation through0012e79c, live service vtable slot+a0→002fbc14, then
002ff4b8/009521e4/00950eb0/00431da8/00431c14. The last routine queries
interfaces8080206f and8080236c, updates component+1e0 and flags+2a0, and
marks replication dirty. This is not yet enough to name the operation or
use it as Darkness cleanup. Disassembly was necessary because imported
no-return metadata truncated some decompilations; no speculative wire change.

A diagnostic heading-precision experiment was reverted: small camera inputs
were swallowed by the game/controller dead zone, and a narrower heading
tolerance did not converge under attack flinch. The established heading
controller remains; unsuccessful turns still skip dependent movement. AB7
setup attempts that failed before plate contact did not advance raid state.
The lesson is to reduce exposed handoffs and movement-batch length, not claim
that camera-facing precision has been solved by a tighter constant.


AB7 reached the formed bridge midpoint by ordinary controller traversal:
(-11.550,-485.807,-929.414), with Darkness down to2. The next two-second
forward hold drifted west toX-13.064 and fell; solo reset reached epoch6.
The measured midpoint is now a guarded route for section-by-section validation;
it requires formation in the current attempt and does not establish exit
completion. Compact evidence: `captures/rpcs3/analysis/20261006-crotas-end/abyss-bridge-ab7.json`.


AB8 ordinary plate activation and real defense timer reached stage7 in epoch6.
The measured midpoint write applied but its restored downward view failed the
post-write posture guard. No retry was attempted; read-only observation confirmed
stable position, then ordinary camera input recovered the view. The route now
preserves the current settled view. Ordinary travel crossed the remaining pieces
and reached Y-536.20 with Darkness cleared. Repeated walking and ordinary jumps
could not pass the wall; Thrall on the far side cluster atY-538.26. The separate
`o_door_device_controller` was never activated by path completion. Its config
8108e0d2 binds attached device8108eb53 to `abyss_door`. CandidateAC adds it to
the existing path-clear publication; native opening remains to be checked.
Compact section-by-section evidence: `captures/rpcs3/analysis/20261006-crotas-end/abyss-bridge-ab8.json`.

AC builds successfully; BAP/game suites pass with the door candidate and the
previously tested service-reconnect fix. Running binarySHA256
`37ec547828fb48c99f6c756b82edc465197bc51dd3d562df98f17602d8438fc7`.
RPCS3PID315770 uses the same custom LLVM build and patch manifest as AB.
The disposable DB was backed up without granting progression. The upcoming
trial reuses measured routes, and its validation will separate generated door
behavior from skipped travel.

Additional read-only package/native analysis: the sentinel object template
80aad73d's base component808006cd dispatches through01899530/012e87d0 to
00c0bf80..00c0c72c. Its five-second definition value feeds a native countdown
and eventual entity retirement0013f4b8; this is not evidence of a five-second
totem charge policy. The placement adds other components, so inspecting only
the base template is insufficient. No guessed totem timer was implemented.


### AC: native Abyss door acceptance

Fresh instance `crotas-end-a836e27d8f4911095ceaa8c8ada92580` reached the
Abyss at epoch2 with no deaths. The normal plate incident at1791337134638
started defense; all seven stages completed without changing deadlines or
mission state for the trial. Measured entrance, bridge-end, exit-plate, landing
and far-landing routes passed their guards.

Ordinary controller movement then crossed the previously sealedY-536.20
boundary, reachingY-588. The added family4:8 device publication is sufficient
to open that authored door. A level30 Ogre was visible on the far side;
controller attacks produced six recorded kills. Bounded player-only vitality/
super helpers and decision pauses assisted exploration. No enemy or progression
memory writes were used. Darkness accumulated again beyond the bridge lights;
the final exit transition is still being investigated. Compact evidence:
`captures/rpcs3/analysis/20261006-crotas-end/abyss-door-ac.json`.

Read-only package inspection additionally distinguishes the actual Lens totem
entity8108e3d2 from generic controller lifetime80aad73d. Its components include
device81657771 and event/pattern component8108e491; additional overlay8108eb7d
contains808028ef device state. This identifies available mechanisms, not a
confirmed totem countdown or wipe policy. The original2014 Bungie guide
https://www.bungie.net/en/Forums/Post/83334204 describes charge accumulating
while the center plate is occupied and resetting while it is vacated. Those
requirements should not be replaced with a solo exemption.


### AD: explicit Abyss-to-Lens travel

AC continued through the actual exit volume (Y-686.92) to Y-731.48.
Persisted state advanced to bridge/epoch3, but native Current remained0.
This distinguishes a missing travel request from an unopened physical door.
AD separates bridge travel from objective activation and wipe retries. The
shared mission load continuation freezes global/membership rows through partial
writes and retains replacement ownership; Guardian ship travel now uses it too.
BAP/game tests, pinned staticcheck0.8.1 and the build passed. Binary SHA256:
`90b9ea3b6c799432dd101884d119a51cba3f78962a544eeadeda70050a7c7d57`.
The prior disposable DB was backed up without changing progression. Fresh
RPCS3PID333117 uses the same custom LLVM build and EBOOT patch manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The measured exit approach at (-8.25256157,-681.77532959,-930.36370850)
is before the actual exit volume and is now a guarded route candidate. It
requires a formed bridge and opened Abyss door; its first replay is pending.
The Lens visual route uses package plate coordinates as orientation hints only.

AD acceptance: instance `crotas-end-c19ece08efed59325ecba78c256c69ef`
completed the seven-stage defense with no deaths. The new exit-approach route
passed guarded replay. Ordinary southward input then generated the real exit
contact, and the client reported Current32 at1791339519.176367. It spawned
at(-689.09149,479.34937,-1135.52332) with a playable first-person camera.
No coordinate write occurred during that native transition. Both player assist
loops stopped at the changed player lifetime and were separately revalidated
for Lens. Evidence: `captures/rpcs3/analysis/20261006-crotas-end/abyss-lens-travel-ad.json`.
The full Go suite also passed on the exact AD source tree.

Read-only Swordbearer package comparison finds vitality config8109621d
referencing weapon-like entity81096255 in two80802894 records, unlike the
Gatekeeper’s81096225. Their6dfe676d hash is exactly authoredNameHash("body").
This suggests an attachment/location but does not establish death conditions
or pickup behavior. Native004d3bc0 and0049e700 select named variants in
weapon definitions; that alone does not identify a drop callback. The candidate
is preserved in `captures/rpcs3/analysis/20261006-crotas-end/swordbearer-drop-package.json`.

AE candidate adds the first Swordbearer-to-Gatekeeper transition, driven by
the shared population-clear helper and scoped to the current scene epoch.
The binding is authored sq_blue_knight[0], far objective3:6, sg_blue_knights
selector1/row0. Wipe clears the witness and defeat latch. BAP/game tests pass,
including empty/stale/unloaded reports, reopening, duplicate clears and a
fresh post-wipe defeat. AD remains live for initial Lens acceptance; this new
candidate has not yet been deployed or dynamically validated.

AD Lens acceptance: ordinary walking/jumping reached the raised central plate
at(-645.65,524.62,-1148.33). Native occupancy started all seven bridge segments
and the authored opening groups:1 Swordbearer,6 Acolytes,8 Thrall. Leaving the
plate reversed construction to0. The same Luna conversation then used actual
controller attacks for one Swordbearer kill and Square on “Pick Up Relic”.
The player changed to following camera and gained attached810963c4/c8/c5/c7/c6
components. The first-person driver guard correctly ended that phase; renewal
of player assists also rejected the following camera. No guard was bypassed.
This is native drop/pickup evidence, not a server item grant or raid completion.
Evidence: `captures/rpcs3/analysis/20261006-crotas-end/lens-opening-relic-ad.json`.
The new near-plate route records the measured pose; first guarded replay pending.

A later manual inspection pause omitted the normal periodic network pumps.
The closed primary was followed by repeated replacement C03 attempts rejected
with “mission primary was not transferred by validated admission”, eventually
showing baboon. The earlier reconnect test only set closed=true; real registry
unregister also removed the lease. AE recovers that lease from the exact
retained mission primary and validates closed state, token, full identity and
selection generation. The regression now uses unregister cleanup and retains
live/changed/stale rejection coverage. It passes. Never use an unpumped pause
for long live RE; use tools/rpcs3_decision_pause.py’s existing bounded pumps.

The player’s relic component810963c4 has base80802a75, whose package interface
adapters80aac619/80aac399/80aac61a are80802377/808008fe/80800539; these are not
the808027dc effect-match interface. Its+54 value3c18fbce is therefore not yet
a proven sword-carrier filter identifier. Avoid reusing it as one.

### AE: first Gatekeeper and teardown-aware reconnect trial

Deployed SHA256 `41af92cd51ac449e9ae346a753bbe2ef12de8cd289986cafe0d72fd307020b27`.
Full Go tests and pinned staticcheck passed before deployment. The subsequent
sparse Swordbearer regression also passed; this only changed test code. Fresh
custom RPCS3 PID350870 uses the same EBOOT and patch manifest as AD. Instance
`crotas-end-bd3e07f0f0bf7a64efde56158f6d28dc` reached the Abyss with no deaths.
The trial uses measured guarded routes and player-only vitality/super assists;
normal server defense deadlines remain active. Lens and reconnect results follow.

Read-only package inspection confirms all four Lens ho_wipe holders (24:57,
59,61,63) select entity8108e323 from their80800510 definitions in configs
8108e295–8108e298. This is distinct from the visible totem entity8108e3d2.
Entity8108e323 attaches component8108e3d3 (80802698) and81096215 (808029eb),
among others. The exact damage/trigger behavior still needs native validation;
the authored name alone does not establish a countdown or a working wipe.

AE reconnect: at1791341684.788 the exact owned activity TCP connection was
closed with ss -K (server172.29.26.10:30001, client172.29.26.21:48024).
The lease/admission fix worked: replacement C03s were accepted and the same
instance retained the original defense start1791341565677 through stage7.
However, native replacements sent C03, C11, C15 and periodic C0f, never C25.
The primary initializer waited for C25 before publishing world globals, so the
client remained loading, retried and returned anteater. This is not reconnect
acceptance. AF schedules the existing initial-publication path for a resumed
primary, just as the independently observed auxiliary join already does.
A regression exercises C03 and real write receipts without any world heartbeat.
The AE run therefore ended before Lens/Gatekeeper validation. No enemy or
progression state was changed to bypass the failure.

AF BAP/game suites and pinned staticcheck passed. Candidate SHA256:
`2abdd94e93709ec5b5c11f588bc287c18c6c78134d15e78f3fc048462ed72473`.
The actual AE replacement request sequence is retained as compact evidence in
`captures/rpcs3/analysis/20261006-crotas-end/reconnect-ae.json`.

The next candidate adds Lens totem policy, separately from the running AF
reconnect/Gatekeeper trial. Rechecked package8108e290 confirms the first two
totems occupy the near side and the latter two the far side. Behavioral tests
cover center-release cancellation, occupied suppression, independent sides,
repeated/stale reports, retained deadlines after reopen, a delayed callback,
single wipe emission and fresh checkpoint state. Authored binding/codec tests
cover every charge/cancel/wipe command. Both focused Go suites pass. Native
visuals/damage remain pending; no runtime test flag bypasses these rules.

### AF continuation: entrance reconnect accepted

At1791342919, closed only the owned server activity socket to client1:46512.
Native replacementconn2 returned to first-person Current16 in the same
instance, then ordinary entrance plate activation persisted successfully.
The route guard initially rejected the stale original transport. It now
recognizes an accepted same-token replacement only after old client traffic
ends, retaining explicit-leave and unrelated-host rejection. Focused tooling
tests pass. Full Go tests pass for the pending totem source candidate.

AF reached native Lens load with no deaths. First replay of the measured
near-plate pose passed ownership/physics guards, but ordinary movement was
still needed for occupancy. Luna used real weapon fire for one Swordbearer
kill; native1:8 emptied and1:9 populated with one Gatekeeper. Square picked
up the dropped relic. Live component inspection matched810963c4/8080255d
identifiercdd7ea91 only while equipped, absent before and after expiry.
Read-only Ghidra rechecked00581308 and004a0cb4. The next build initializes
of_sword using this recovered predicate. Native Gatekeeper gun damage could
not be confirmed across the chasm; no immunity or crossing pass is claimed.

Local disk pressure caused controller conversation-resume and trace-mirror
failures. Bulk PNG evidence was copied to a3950x raid local-evidence/, verified
by SHA256, then local older copies removed. The same Luna conversation resumed
after space was freed and the trace mirror restarted. Python bubble-driving
tests passed remotely; the local attempt had failed for lack of disk space.

AF Lens reconnect at1791344197 retained Current32/phasebridge/epoch3 and
returned to a playable character. It exposed an independent replay-of-intent
bug: the already defeated Swordbearer appeared again because its retained
desired population remained1. AG now publishes population0 for that cleared
squad alongside the first Gatekeeper spawn; a later legitimate cycle must
explicitly request another spawn. The real lease-teardown regression now
checks both defeated Swordbearer0 and surviving Gatekeeper1 across reconnect.

### AG: totems, sword-carrier filter and defeated-squad retention

Deployed SHA2563340acdda88274cbd4c39eab69bfdb9b816efca8b4f3bc2b63405eb410cfc610.
Fresh custom RPCS3 PID383230 uses the unchanged signedmanifest EBOOT and
its tracked patch manifest. Focused Crota/reconnect tests passed before build.
No progression state was edited for the fresh run. Native totem/wipe and
checkpoint validation follows.


### AG continuation: totem acceptance preparation

AG's first server start failed because Docker restart discarded the two extra
STUN address aliases. The owned restart helper restored both addresses before
server bind; the failed client login was discarded. AG2 uses RPCS3 PID386656,
the same EBOOT manifest noted above, and instance
`crotas-end-611ee104c5182eb6f114df2953b603a8`. No progression was injected.
Measured routes and the bounded vitality assist are used for descent/Abyss;
the upcoming Lens wipe trial will not renew the old player lifetime's assist.
The exact AG tree passed `go test ./...` in addition to its focused tests and
pinned staticcheck. A subsequent source change adds scene-epoch validation to
plate events, matching totem/timer inputs. Its regression rejects a previous
attempt's plate contact after checkpoint retry; focused BAP/game tests pass.
This small follow-up is not yet in the running AG binary.

Additional original-version cross-check: the January 2015 player guide at
https://www.bungie.net/en/Forums/Post/91730331 describes approximately ten-second
unopposed totem charge, a Gatekeeper for each Swordbearer defeat, and the final
Ogre condition as every living player reaching the far side. This supports
party occupancy rather than a fixed six-kill quota. Later Age of Triumph/D2
sword-deposit and additional Gatekeeper mechanics must not be imported.


AG Lens wipe acceptance: the Abyss defense completed stage7 with deaths0;
ordinary exit contact loaded Current32. The descent assist terminated during
that load. A read-only probe confirmed new player limits65/65/85/85. After a
measured near-plate hop, a normal Cross jump generated occupancy at
1791345845847. Both near totems received a deadline ten seconds later. The
client displayed Annihilator Totem, native deaths advanced0→1, and the real
wipe flow returned to playable camera4 at the authored Lens entrance. Epoch
advanced3→4; bridge/totem state reset. No enemy, health or progression writes
occurred during this Lens trial. Compact evidence:
`captures/rpcs3/analysis/20261006-crotas-end/totem-wipe-ag.json`.


### AH: reconnect after checkpoint retry

AG later reproduced a transport-lifetime defect after three real Lens retries.
The replacement connection retained Current32 and encounter state but emitted
sensor epoch0 and ownership generation1. Native inspection showed all308
initial records pending and the screen remained black. This invalidates AG
reconnect acceptance; it does not invalidate its earlier totem death/recovery.
AH preserves entity/sensor epochs and per-map ownership generations across
mission transport replacement. Fresh ownership still starts at generation1.
A wire-level regression inspects admission, ownership and initial records after
a simulated checkpoint lifetime advance. Focused reconnect and full BAP/game
suites pass. AH SHA256:
13b212fdedf50af476908a098d3ca59ce05f7043c512b7f967ea402f2e1b5d7b.
Native retry validation is underway with fresh RPCS3 PID415434 and the same
tracked EBOOT patch manifest. AH also contains plate-event epoch validation.

A separate AG assisted exploration overstayed the active center plate during
a decision pause; the server timer issued a wipe while health assistance
masked death. That trial was discarded, assistance restored through its
guarded journal, and a real death/retry established a clean attempt. On that
attempt an assisted Striker super killed the Swordbearer and spawned one
Gatekeeper. The relic prompt appeared, but inspection delay preceded the next
pickup attempt; AG does not establish another pickup pass.

### AI: fresh player admission on retained mission transport

AH repeated a real unassisted Lens totem death/retry (sceneEpoch3→4), then an
assisted real Swordbearer kill and visible relic pickup. Read-only inspection
found the carried cdd7ea91 attachment. Closing only its owned activity TCP
connection retained Swordbearer0/Gatekeeper1 and accepted all308 initial sensor
records. The camera nevertheless remained black. AH is therefore partial
reconnect recovery, not a gameplay acceptance pass. The idle watchdog eventually
returned this stuck client to orbit during read-only investigation.

AF/AH wire comparison showed matching Playing lifetime/phase2/map4 and fully
settled membership reset phase0. AH's retained player core had ordinal4 while
AF retained the older admission ordinal2. Both replacement clients reported
fresh C06 false/false followed by ready/started. The server ignored these
reports because it retained Story.Ready/Started and gated startup on the
original insertion16. AI reopens only player admission, acknowledging fresh
shared fields in the retained scene without dispatching opening objectives,
rewinding the gameplay clock or replacing encounter authority. Its regression
covers a replacement after checkpoint epoch3, map generation4, and a later-scene
player handshake. Focused reconnect/startup tests pass; native acceptance is
pending.

Read-only Ghidra follow-up recovered player authority callback00581d64 and
spawn eligibility003a890c. The latter gates on player readiness, lifetime phase,
loaded slice and00391068. That last function checks the world reset/control
records through00c07b30; it does not read the hard-wipe sensor merely because
these functions share a compilation unit. Hard-wipe authority callback00c07c04
copies32bytes at native+108; getters00c07ce0/00c07ce8 read its two booleans.
00391574 combines the first with current-slice/lifetime-map equality, and
00391980 checks the second outside that map. These observations do not yet
justify semantic field renames or clearing the flags during reconnect.
Independent July27 reset frames9799/9839 have first=true/second=false; the
post-resume update retains true/true, so AH's populated idle state is not
itself evidence of a malformed checkpoint.


### AJ: reconnect must complete a fresh slice admission

AI repeated the unassisted totem death/retry successfully, then closed the
owned activity TCP at the restored Lens entrance. The new player acknowledgment
was emitted at1791352135.176 and applied natively, but the avatar remained
absent (sim-player+54=ffffffff, camera5). The loaded slice was32, lifetime was
Playing/phase2/map4, reset phase was0, and the session readiness byte was1.
Player+0c had no queued spawn request; the earlier avatar had been removed.
The idle watchdog eventually returned the client to orbit. See
`captures/rpcs3/analysis/20261006-crotas-end/post-wipe-reconnect-ai.json`.
AI does not validate playable post-wipe reconnect.

Read-only Ghidra tracing found native spawn-message0x52's handler003ac354,
which marks player+0c bit0 and records the requested spawn kind.0072932c
requests kind0 for the local player lacking an avatar. It is called by the
already-recovered slice-load state machine003adf8c when server/client load
completion settles, and by reset completion00391100. Thus copying the old
manager's idle load skips an explicit native spawn request. AF's successful
pre-wipe reconnect also retained an idle load; its success does not prove
that an idle load is sufficient with restricted respawns.

AJ reopens ordinary slice loading only for a started Story mission with a
settled reset/load and no unreceived load transitions. The requested scene,
reset epoch/counter, encounter authority and gameplay clock are retained.
Pending transitions keep their existing receipt/recovery path. The player
readmission also distinguishes a previously started encounter from a transport
lost during initial startup, so reconnect cannot skip opening objectives.
Native validation of this candidate remains pending.

The custom LLVM PPU runtime rejected an observational GDB software breakpoint
with E03, as its ppu_breakpoint implementation explicitly rejects LLVM. No
breakpoint was installed, and the client was resumed. Native snapshots above
were read through PINE; no player/enemy/progression memory writes were used in
the reconnect diagnosis. No EBOOT patch or interpreter acceptance run was added.

AJ candidate SHA256 is
6a9ed503c3e17ddf696ce06e041b1065623585f9b1b5e9a3925c86f13f3979b0.
Focused reconnect tests, full BAP/game tests and staticcheck v0.8.1 for those
packages pass. The regression verifies the admitted membership requests loading
without rewinding reset epoch/counter, completes the load3→0 acknowledgments,
and acknowledges fresh player readiness without replaying the opening phase.
Native trial uses fresh RPCS3 PID468392 with the same tracked EBOOT manifest.

AJ native acceptance: instance crotas-end-e8e772ab64d139884e129e773f828163
completed the generated entrance/Abyss route and loaded Lens. A bounded vitality
assist was used for descent/Abyss and stopped on scene loading. Read-only
inspection confirmed Lens limits65/65/85/85; no assist ran during the totem,
checkpoint or reconnect checks. Ordinary Cross on the center plate triggered
the Annihilator Totem, real death1, and checkpoint epoch3→4 with a playable
entrance spawn. At1791354862 only owned activity TCP39280 was closed. The
replacement completed GoalPhase2→3→0, retained reset epoch1/counter6448 and
byte-for-byte identical persisted encounter state, and restored a native avatar
and camera4. Ordinary forward stick moved the player from(-689.09,479.35) to
(-688.13,481.00). Compact evidence is
`captures/rpcs3/analysis/20261006-crotas-end/post-wipe-reconnect-aj.json`.
The full Go suite also passed on AJ's source tree on a3950x. The temporary
wire decoder was removed after extracting its observations.

### 2026-10-07: native bridge poison branch recovery (AK)

Following AJ's reconnect acceptance, two additional combat/navigation trials
killed a Swordbearer and recovered its relic but did not establish Gatekeeper
gun immunity or a crossing. The vision driver hit a camera-mode guard after
pickup; another approach reentered the center plate and caused a real totem
wipe after bounded assists expired. These are failed encounter trials, not
raid acceptance. AJ ended at checkpoint epoch6/deaths3/kills1. Bulk trial
artifacts were verified by checksum against an a3950x archive before redundant
local files were removed to recover disk space.

Read-only Ghidra/PINE dispatch inspection then resolved the packaged bridge
trigger's conditional semantics: entry selects a player without poison and
attaches poison only through the sword predicate's false branch; exit selects
a player with poison. The server now enables94b164df:4:5 through the existing
ObjectInitialState. See bridge-poison-patterns-ak.json and notes/crotas-end.md.
No enemy or progression writes, new EBOOT patch, or server diagnostic flag
was added. The same EBOOT provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Focused BAP/game tests pass. AK server SHA256:
7b28bcac9d809879ac5a299dce817b398868798cd890a9c44f389052a8ec543b.
Native validation remains in progress.

AK dynamic continuation used RPCS3 PID499394, the same custom LLVM build and
EBOOT manifest, and instancecrotas-end-f1711180ad0926cb603313971e96a887.
Recorded hops accelerated entrance/Abyss travel; bounded health assistance
stopped on Lens loading, where native limits65/65/85/85 were checked. An
unassisted west-bank exploration recorded a stationary overlook but stepping
east from it caused a death; it is not a safe crossing route. AK4's center
probe stopped short of poison atY536; returning to the plate later caused a
separate totem wipe. AK5 reachedY540.71, attached the exact native poison
component/identifier, took damage on level ground and died. No health/super
assist ran during that entry. AK6 did not establish cleanup: its first stroke
was short of entry, and a later off-axis stroke fell. AK7 used bounded health
assistance and an uninterrupted forward/backward input sequence. It acquired
and removed poison with the same player lifetime. Compact acceptance evidence
is bridge-poison-live-ak.json. The static Gatekeeper damage-rule follow-up is
gatekeeper-damage-policy-ak.json; category4's name and live weapon restrictions
remain unresolved. No server damage override was introduced.


### 2026-10-07 addendum — AK12 paired sword exemption

AK8–AK11 established real kills and pickups but did not complete the boundary
probe. Manual handoffs let the relic expire; AK10's visual-driver resume failed
with `list_turns is not supported yet`. AK11's automated handoff exposed the
heading helper's first-person-only guard. The helper now permits following
camera0 only after `memory actor` validates the owned player. Guard failure
still releases the pad and prevents heading input; four focused helper tests
pass. This change affects test tooling, not the server or game binary.

AK12 used the measured near-plate hop, ordinary southward movement, bounded
player vitality/super assists, and a deterministic attack at a read-only
observed Swordbearer range under seven units. Actual super damage and Square
pickup attached cdd7ea91. Ordinary northward walking reached Y541.79. Nine
boundary observations retained the sword and lacked poison. After native
expiry, the same owner re-entered the same approach: fifteen observations
aboveY541 contained poison5f33bf0a, and retreat removed it. Both trials used
health assistance; survival is not the asserted behavior. The compact tracked
record is `captures/rpcs3/analysis/20261006-crotas-end/bridge-sword-exemption-ak12.json`.
Server candidate remains AK SHA256
`7b28bcac9d809879ac5a299dce817b398868798cd890a9c44f389052a8ec543b`.
Client provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No full crossing or Gatekeeper damage pass is claimed.


### 2026-10-07 addendum — retained Gatekeeper demand and relic timers

Following the AK12 proof, added Gatekeeper squad9 to the existing owned Lens
sense path. Swordbearer and Gatekeeper policy now share witnessed-depletion
guards. Gatekeeper defeat publishes desired count0 and retains that state across
replacement admission. It does not mark bridge/raid completion. Regressions
exercise empty startup, populated unloading, stale epoch, sparse terminal
updates, duplicate terminal feedback, reopen, and replacement with both a live
and defeated Gatekeeper. `go test ./v2/internal/bap ./v2/internal/game` passed
on a3950x (25.218s and12.936s). This source change was not deployed to the AK
client and is not a native Gatekeeper kill acceptance claim.

Read-only package/Ghidra analysis recovered the two native relic countdowns
and their rate-switch pattern. Compact findings:
`captures/rpcs3/analysis/20261006-crotas-end/relic-timers-al.json`.
The30 timer starts paused, the45 timer starts running, and810963c1 switches
those rates without resetting durations. The exact event binding is still
unresolved; no guessed Swordbearer respawn timer was introduced.


AK teardown: bounded assists had ended; RPCS3 PID499394 was stopped through
`rpcs3ctl.py`, whose status reported no remaining process. The owned client and
server containers were stopped. The baseline server binary, server launcher,
client configuration and client launcher were restored and SHA256-verified
against preflight. Trial DB, traces and bulk media remain archived on a3950x;
small durable acceptance/RE records are tracked above. Final focused visual
control tests (4) and `git diff --check` passed. No commit or push was made.
