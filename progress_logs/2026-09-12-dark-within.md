# 2026-09-12 Dark Within reconciliation and playthrough work

Work in progress. User requested a complete recorded mission with tracked XP,
kills/precision/deaths, and postgame rewards. No successful playthrough or video
has been produced yet. No failed videos were recorded; diagnostics are small.

Remote headless emulator: a7950x, Docker d1-bubble-20260910b, custom /run/bin/rpcs3,
DISPLAY=:99. EBOOT.1.24.signon8443.signedmanifest.elf provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Per-run server DB/traces/screenshots under ignored `.d1/runlogs/darkwithin-a` onward.
All changes from earlier work were preserved; no staging or commits.

Native launch selector08c295f3cf0b10f4b3a6a406 identifies Dark Within. Reuses the
Restoration admission framework with its own June16 connections9/10 fixtures.
Startup trials:

- A: Baboon before insertion. SIGQUIT stack trace identifies an empty outbound
  batch waiting forever for an acknowledgement, holding the activity lock and
  blocking secondary admission. `enqueueBatchAndWait` now returns immediately
  for empty batches; regression test uses a canceled context to avoid hanging.
- B: admission progressed but needed the earlier primary peer response44862 to
  Cframe44859/context24. Added typed peer matcher for requested reference
  ordinal/index56/hashae62b01b, role1,78-byte peer record.
- C: live revision7 acknowledgement arrived before the separate state4 report;
  its prerequisite now correctly uses the published peer phase.
- D: secondary also needs its native peer response44895 to C44894/context6,
  before its121-byte commit. Added its own phase. Secondary authority18 now
  explicitly anchors S44970 instead of falsely treating that phase as silent.
- E: testing these fixes. Rocket launcher Marquise RS/1 was granted in B and
  retained in copied test DBs, runtime60000019d600010d, kind93b0. Equip/ammo and
  damage have not yet been checked. No health/invulnerability patches applied.

Current capture findings are in `notes/mission-reconciliation.md`, with durable
incident summaries in `captures/ps3/analysis/20260912-mission-reconciliation/`.
Local research scripts/dumps under `.d1/runlogs/darkwithin-research` are temporary;
important findings have been restated in the note and source tests.

## 03:13–04:05 PDT continuation

H verified initial deterministic approach and persisted two actual player deaths
with an empty stats outbox afterward. G had previously deadlocked because the
stats projection called game.Snapshot inside game.Drain's locked callback.
Snapshotting before Drain fixes that; regression covers failed delivery/retry.

Lunar Complex native private reference is64/f6b24ff4/kind0 (not104). New
preload/loaded/ready and source claim/purge code uses June16 connections9/11.
Native destination C46213 also requests the old public48 reference, so stage
reset must exclude a current64 update. A hardware-request regression verifies
that crossing stays admitted while awaiting purge. Retry generation flags are
rebased, and repeated state1 requests are acknowledged. Live private crossing
and destination scene have not yet been reached.

H/I Luna trials explored the entrance room, found northern collapsed dead ends,
and repeatedly hit walls. H initially turned outside and died. I stayed alive
under cover but later stopped advancing its camera while keepalives continued.
High objective-marker teleport probes were NOT safe landing coordinates: some
landed in inactive/private geometry. Coordinates are not completion evidence.
A southern doorway probe at(-553,-595,39.5) similarly showed missing private
geometry; it is not a validated replay checkpoint. Raw evidence remains local.

C12 combat payload bits117..212 consistently decode a plausible XYZ location.
This may be the victim/hit location, not the player's position (multiple kills
in the same frame differ); do not turn these into player hops without live
floor/camera verification. Candidate Wizard report51219 is followed by mixed
C06 frame51228 carrying41d61614:1:43 and2:44, the latter with quantized root8=0.
Actor1:40 was already in state3 long beforehand and is not a proven Wizard.

Decoder correction: real32 aux1 in1..31 selects quantized bits. Native
DecodeSchemaReal32Body0x00e44a04 calls0x00bef314 in that case. Type11 width
metadata is a float bound, not the bit count. Raw codes are retained; the
normalization formula and health semantics are not established.

Added generic activity award persistence and an exact results reward-record
encoder. Awards commit receipt/items/XP together and return the original roll
on retries. These helpers are tested but NOT wired to live mission completion.
Reward record2658bits matches hardware51696 exactly, including two1238-bit
item states (excluding their byte padding), quantity and compact kind. Durable
minimal reference: captures/ps3/analysis/20260912-mission-reconciliation/reward-record.json.

The combat XP windows fit tag2942=15 and1286=20, including17*15+11*20=475
and2*20=40. A candidate model2633=35,1899=55,2620=200 totals935combatXP
and3500completionXP, but Wizard XP versus completion bonus is underdetermined
by the last snapshot. Precision/class scaling is also not independently solved.
Do not call that fitted table the retail XP policy.

J includes corrected Mothyards insertion48 in Dark's global descriptor; the
previous cache retained56. Full decode comparison against native46143 differs
only in those insertion/hash fields. A bounded doorway grid stopped after
three attempts. During it, a debug equip of the granted Marquise RS/1 broadcast
inventory to all three active sockets; both activity streams immediately closed
after receiving0x7b. Investment debug updates now skip activity sockets, with
a regression. The rocket remains equipped in J's DB, but ammo/damage are NOT
verified; DB PowerLevel170 alone is not projected by the current item serializer.

Remote starts require DISPLAY=:99, QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
and stack limit65536. One I start without the Qt path exited; the corrected
start used the same custom binary and EBOOT. No game/client patches or video
recordings were created in these trials.

Verification before the debug-target fix: go test ./v2/internal/bap ./v2/internal/db
./v2/internal/game passed, as did12 Python driving/mission-reconciliation tests.
The new runner and helpers remain work in progress; no end-to-end success.

## 04:25 PDT — K reaches Lunar Complex and deploys Ghost

K doorway grid reached private current64 on both streams at04:09:43.
The final successful grid landing was near(-538,-564,39.6); the next
write was rejected by the moving-actor guard, but its controller input crossed.
This is a network transition, not a corridor landing: Luna was still against
an exterior wall. Guarded hop(-555,-589,39.5) after admission put the player
inside. Controller south1s/west0.6s reached the measured Ghost-door pose in
`captures/rpcs3/analysis/20260912-mission-reconciliation/lunar-ghost-door-pose.json`.
Native arrival sensor13 fired at04:21:13; Square hold produced2934/2805 and
family4:46 sequence2, and the JS phase advanced to enter_hive at04:21:48.
The physical door stayed closed. Native46349/46371 acknowledge interaction
progress using80802140+8080279a;46365 changes controller5:4/5;46398 updates4:0.
These were missing from the objective projection. Added those capture-backed
state rows for the next trial; door opening remains unverified.

Mission clock-only15:0 samples (299) advance10Hz from gameplay start; maximum
drift from wall time is about0.21s. Completion timer17:2 field0.5 differs by
about308ticks from simultaneous statistics clock; do not conflate these clocks
or assume field0.5 is a deadline. No new XP policy or completion flow wired.
K focused inventory-socket/Lunar tests and full bap/game/db tests passed.
No video recorded; no failed video files to delete.

## 04:38 PDT — L repeatable Ghost route; upper-floor probe

`dark_within_ghost_door.json` passed all five hops in51.1seconds after loading.
Both Lunar streams reached ready/scene and native arrival13 fired again.
Luna deployed Ghost and the script advanced enter_hive. Luna initially reported
a shut door while facing the south wall; later inspection moved north through
the room. Do not treat that initial screenshot as proof of the actual door
being shut. The four added interaction/controller rows are still not isolated
by a visual A/B test.

A guarded hop(-604.9,-572.1,52.8) wrote the expected owned actor/physics body,
but immediate post-validation failed while falling (zero candidates, then two).
Read-only inspection using the previously owned explicit actor address verified
settling at(-604.88995,-572.09778,51.29786); camera/head/physics all matched.
A2second north input reached(-604.65552,-567.08368,51.24435), after which
auto discovery was unique again. This is the first combat-room floor; no kill
or combat objective14 occurred yet. Current Luna upper-room exploration is
controller-only and resumes the same thread.

New final Wizard event gate recognizes the unique native kill family with
402/2620 on primary, requires JS combat phase, and emits captured final objective
state. It is not in the running L binary and has not been reached live. Tests
verify one native Wizard report and phase/idempotence requirements. No rewards
or postgame timer are wired to this command yet. Typed timer serializer matches
all three native records byte-for-byte (door-adjacent2110, completion4303/4603).
The timer sample baseline matches launch wall time; stats clock starts later.

## 04:50 PDT — first-wave hypothesis and completion plumbing

Five position probes around the upper waypoint/room did not fire sensor14.
The native sensor14 follows exactly10 initial private-room kills (7 tagged2942,
3 tagged1286); it may be an encounter condition rather than a simple volume.
Do not describe it as a proven boundary sensor. The pending build adds all
four initial actor state activations (1:9/11/13/15 plus2:10/12/14/16), rather
than only the1:13 pair. It also includes the46378 controller/actor cleanup row.

Completion adapter now connects the immutable DB award receipt to main inventory
and status3, exact matching item states in family15 reward tiles, and a generated
30second family17 countdown followed by zero. It uses a fixed observed Duke/
Gatewatch chest pair as an explicit demo policy; retail RNG and XP policy remain
unresolved, and no XP is granted by this adapter. Existing XP receipt support
remains generic. A retry integration test verifies the same committed reward
identities in both investment publications and no additional items. The
completion countdown is scheduled into the persistent JS event/outbox path.
These changes are not yet in live run L and no final Wizard has been fought.
No video files have been recorded in this task.

### 05:16 — trial M active-simulation timeout

The five-hop Ghost route repeated successfully. Ghost interaction needs facing
west/southwest: run M's prompt was visible at yaw3.6473, while yaw4.7124 at the
same (-557.013,-593.779,39.394) position did not accept Square. Luna deployed
Ghost at05:09:23. The expanded initial actor activation produced continuous C06
traffic; primary then emitted no further S05 and closed20.66seconds later.
The client had stopped idle keepalive requests while sending sense deltas.
Subsequent reconnects were rejected by the intentionally unsupported role-resume
path (reported as unprepared Shore admission); this was downstream of the first
connection loss, not evidence of traveling to Shore.

Added a bounded once-per-second minimal S05 on otherwise unhandled C06 for
admitted story streams. It maintains transport liveness without interpreting
unknown sensed values. A30second continuous-input regression checks cadence,
live epoch/token and retired-stream exclusion. Live validation pending in N.

M's video-only recording was stopped and its50,216,103-byte failed MKV deleted.
No other trial video exists. Local recording metadata records cleanup. M had
no Hive kills or mission completion. Custom emulator/EBOOT provenance remains
the same as the earlier trials.

### 05:25 — narrow liveness scope and first-wave triggers

N did not commit the private boundary: request64 and state1 were acknowledged,
but no release/current64 arrived. Subsequent known interior hops showed missing
private geometry. The new liveness status was too broadly enabled during initial
admission, so it is now restricted to an already crossed private Lunar stream.
This ordering hypothesis is under test in O. N had no recording.

Reference C122665 signals41d61614:29:47..51 are distinct from objective signals
ff4a0c1a:29:13/14. In particular,48(frame46548) precedes46551 changes to1:17,
2:23 and controller5:45;46561 updates1:17/25 before the first Hive kill46567.
Added capture-backed encounter responses for these five owned signals, with
script phase gating and event deduplication. They do not fabricate combat or
complete the objective. New response rules are not present in O's binary yet.
The exact semantics of each trigger/controller are still hypotheses; the live
trial must show whether they activate the missing first wave.

### 05:40 — O interior combat and P seven-hop trial

O admitted Lunar Complex, deployed Ghost at05:26:35.940 and stayed connected
through continuous C06 for several minutes with the scoped liveness fix. Forward
movement crossed the gate to(-563.037,-597.716,39.389), beside a green Hive pod.
Luna's later null navigation was actor-discovery ambiguity: explicit inspection
of the previously verified owned actor still passed camera/physics checks.

A guarded hop to(-604.88995,-572.09778,51.29786), followed by one forward input,
produced native signals48/49/50 at05:30:20. Radar showed hostiles. Luna could not
reliably identify targets in the dark room, but a grenade killed one Thrall
(frame2969,196-byte payload; tags606/1484/1893/2807/2942/1910/585/1568).
A Thrall then killed the Titan (frame2986,188bytes;606/1484/1662/2184).
DB snapshot has kills1,precision0,deaths1 and no pending commands. This was a
real death, not a connection failure. No O recording was made.

Brightness menu originally showed4; setting6 was confirmed on reopening, then
7 was selected (persistence across relaunch not yet checked). A static search
found the string player_no_damage at012e35d4, with no direct Ghidra or address-
word references. No health/invulnerability memory write or binary patch was made.

P runs the latest encounter-response binary and the new seven-hop first-wave
route. Video-only recording started during character selection using the new
bounded recorder helper. It must be discarded if this trial fails. Full Go
suite and diff whitespace checks passed before this trial; no mission completion
or postgame UI has been observed yet.

### 06:34 — P combat, rejected health writes, and decision pauses

P seven-hop route passed in91.64seconds; Ghost accepted the measured yaw
3.647266626 and produced enter_hive, then interior signals49/50/48 were received.
Two initial deaths preceded an immediate deterministic L2+R2 super, which
produced four real kills. Later a second super produced six more kills, actual
heavy ammunition drops (63 total) and a visible four-Orbs notification. The
heavy weapon is visually a machine gun; the earlier rocket interpretation is
unverified. DB PowerLevel170 is still not reflected in the item wire state.

The upper hop(-601.59,-520.46,62.54) wrote successfully but failed settling
validation after falling to61.524. It reaches an office/control-console area;
Luna explored(-610,-517) through(-589,-506), with no51/14 signal or Wizard.
Deaths later respawned near(-604.56,-509.31,61.52). Mission script remains
enter_hive; this is not evidence that all encounter conditions are implemented.
Failed P video was discarded with the new recorder helper. No successful video
or mission results screen exists yet.

Health investigation used full/idle, grenade-damaged and recovered snapshots.
The first scan covered30000000..68000000; a second covered0183e000..30000000.
Observed full health85, shield82.5; one grenade changed shield to32.5. Heap
candidates336e8ee0 and337d38ac are HUD copies; normalized component60437964
also failed a live control test. Writes to global01ab6b3c changed the displayed
shield bar. A25-second refresh trial appeared promising, but longer trials
still died. Repeated writes to BOTH01ab6b30(85) and01ab6b3c(82.5) also failed
to prevent death. These globals are useful read-only HUD observations, NOT
verified authoritative health or god mode. All refresh helpers were bounded
and have ended. tools/rpcs3_vitals.py exposes observation only. No binary/game
patch was made. Temporary field writes were restored before follow-up trials;
subsequent respawns naturally rebuilt player state.

Ghidra initially truncated several functions at PPC register-save calls. In a
read-only session, clearing/disassembling the remaining bounded body and
setting the initial call's FlowOverride.CALL exposed their actual code. The
first attempted repair (fallthrough alone) was insufficient. The temporary
RepairDecompile.java and outputs remain under the P run; no Ghidra project
changes were saved. Virtual functions787d34..7885a4 on table013f1da0 operate
large UI objects, supporting rejection of their cached health fields.

The existing Linux pause/resume controls passed two7-second pauses with a brief
network pump between. Added opt-in --pause-while-thinking to the persistent
Luna harness, with7-second pause windows and0.4-second resume windows during
long decisions. It logs emulation-pauses.jsonl and resumes in finally, including
model/command failures. Four focused cleanup/pump tests passed. First live
paused-driving trial is still underway; it equipped the machine gun correctly.
This assistance is not unmodified real-time play or a stability dwell. Full
mission completion, XP policy, results UI and final video remain unvalidated.

### 07:08 — P controller surveys, timing repair, Q preparation

The paused Luna trials stayed connected through decisions lasting 33–40 seconds.
The first paused combat trial added two real kills without another death; P's
final persisted totals were 13 kills, zero precision and six deaths. Subsequent
navigation repeatedly hit machinery or dark walls. Native trigger47 had already
arrived at06:37:08 during the first-room survey; returning to the earlier corridor
was therefore not evidence of a missing trigger47. No51/14 was reached.

A one-record diagnostic sent native frame46777's `41d61614:1:25` state through
the existing selected-account debug API. It excluded the accompanying player
and statistics rows and used the live epoch/next sequence. No objective change
followed. This association is not promoted to an automatic mission rule.
`controller_sense.go` now strictly decodes complete supported family1 batches;
unknown mixed families and nested80804252 reject the entire input. Raw quantized
values are retained without guessing health/state meanings.

Added capture-backed responses for live interior signals52–55, including runtime
command allowlist and retry/state tests. The story projector and Lunar scene
serializer now preserve the captured S05 frame as a monotonic lower bound, as
already required by Guardian's activation clocks. Previous Dark Within code
compressed those gaps despite retaining embedded activation times. Focused Go
BAP/game tests pass; a new clean run is required to assess the live effect.

P's labeled Marquise grant displayed a machine gun. Added the independently
resolved Year1 Gjallarhorn kind8825 to P's disposable DB and equipped it for Q;
live weapon usability remains unverified. No video is active. P emulator/server
were stopped; Q is a SQLite backup of P with the new binary. The health memory
probes remain rejected as invulnerability controls.

### 07:54 PDT — Q/R equipment diagnosis and paused observation

Q died after a super fired before forward movement activated the first wave;
its failed video was discarded. R moved forward first, then fired the real
Titan super: the live runtime counted 8 kills and 1 death. Neither reached
sensor51/objective14, the Wizard, completion or results. R's video was also
removed after the later equipment probe ended at porpoise.

The database weapon grant was not actually the equipped in-game weapon. Selected
schema80801714 field5 is the full twenty-key equipment array808045da; weapon
slots6/7/8 are primary/special/heavy. Native intro frame1202 confirms primary6.
The inventory projector previously retained this table from the fixture and
materialized new weapons using an armor template when the Khvostov template
was absent. It now chooses matching weapon-bucket templates and overlays DB
weapon equipment while preserving other captured equipment slots.

R exposed a second overwrite: outgoing resource frame22 contained the corrected
heavy60000019d600010e, but later progression frame85 reinstalled the captured
heavy60000019d79aa28a. A central outgoing equipment overlay now prevents that
reset. Regression tests cover the native table, unchanged other slots, duplicate
bucket rejection, later sparse equipment updates and idempotent projection.
Full Go tests passed before this second overlay; targeted tests are recorded
under the ignored R run directory.

A live equipment-only resource probe was sent after R respawn exploration. The
client subsequently showed porpoise; this is not validated live equipment
support. The next S trial applies the overlay from startup and uses the existing
level40 test override to remove level-requirement ambiguity. S leaves primary
selection capture-backed and changes only the DB-equipped heavy weapon.

Luna remained in thread01a09554-1578-7541-8720-2bfcfd1853aa, low/fast. Pauses now
cover screenshot/actor observation as well as model reasoning. Read-only actor
inspection accepts paused gameplay; writes still require running gameplay. The
RPCS3 pause overlay confused Luna into opening the character menu; the route now
explicitly identifies that overlay and forbids START for it. This assistance is
not unmodified realtime play. Remote tooling also received its required
rpcs3_vitals.py dependency. No effective invulnerability has been found.

### 08:45 — S–U equipment isolation and corrected character-state schema

S rendered the Gjallarhorn inventory icon after reusing the captured heavy key,
but the held weapon remained the native machine gun. Fresh T also had an empty
Director, disproving the claim that only an in-world full inventory refresh
caused that symptom. The level40 diagnostic did not apply: its old guard only
matches the Venus level10 row. No level40 or invulnerability proof exists.

U restored the captured loadout, launched Dark Within, crossed into bubble64,
and respawned after an unsafe boundary landing. The experimental
(-541,-564,39.6) crossing activated64 but killed the player; it is not a safe
route checkpoint. The measured safe respawn was
(-548.7880859,-564.2521973,39.6838722), yaw5.6734934. The existing Ghost-door
hop then passed. A minimal `equipment_sync` inventory delta stayed connected
and displayed Gjallarhorn, while the held machine gun did not change.

Static token descriptors resolve the actual mistake:
`30d274d2` descriptor at `01161efc`, embedded root `01161f3c`, handle
`808017fd` (five fields). The selector card `7d473c17` instead uses
`80801954` at `011c99b0` (six fields). The former shares identity/appearance
prefixes but has gameplay progression at root3, not root4. The native intro
frame1201 gun-grant body decodes completely (980 bits plus4 padding) with
808017fd. Root3.6 is a twenty-entry808045d9 array of8080183c equipment
records; slot6 carries Khvostov key60000019d4579372/kind8e0e.

The live registry pointer for1.24 is01896d50, not the legacy resolver's
0175c1f0. Resolving80801954 through that registry explicitly returns
7d473c17, confirming the distinct tokens.

The interleaved trace reader also discarded per-frame conn_index and instead
used the most recently encountered connection declaration. My second manual
U page0 probe therefore reused sequence181 and immediately disconnected.
The first same-key probe had sequence181 and remained connected without
changing the held weapon. These probes do not establish whether a new-key
weapon delta is valid. The reader now honors explicit connection IDs.

U/S/T/R failed videos were discarded. No video is currently recording. V is
starting with generated page0 equipment key/kind overrides alongside the page4
inventory state. This is still an experiment; no Wizard kill or results-screen
proof yet. Full Go tests passed before this latest page0 addition; focused
equipment tests pass after it. Clock updates now use measured gameplay time
and freeze on the award receipt, but the final UI remains unverified.

### 09:20 — W navigation, XP policy, and X live validation

V's corrected sparse808017fd level update visibly set level40 and stayed
connected. The generic level diagnostic now parses the actual gameplay prefix
instead of requiring the old Venus10 byte pattern. Fresh W used the original
loadout and level40; its Director worked and Dark Within launched. The new
Gjallarhorn key60000019d6000110, reference319, plus generated page0/page4
`equipment_sync` stayed connected in-world, but the held weapon still remained
the native empty machine gun. Inventory identity alone is not enough; gameplay
metadata/art arrangement or a separate world loadout path remains unresolved.
Do not claim a usable rocket or god mode.

W's safe-entry replay reached64 alive using
(-548.7880859375,-564.252197265625,39.68387222290039), yaw3pi/2.
The durable condensed proof is
`captures/rpcs3/analysis/20260912-mission-reconciliation/w-safe-entry.json`.
Both the Ghost-door and first-wave-super routes now use this point instead of
the wall-adjacent failed landing. The scripted Ghost interaction worked and
super produced7 kills. Post-super actor acquisition failed transiently, so the
route now retries only that read briefly; memory writes are never retried.
Luna resumed its existing conversation, reached11 kills/no deaths, then stopped
blocked after retreating into a dark corner. Hopping to the measured upper
room(-601.573,-520.425,61.524) found a bright room and close Thralls, but the
character died during the supervisor-to-controller handoff. Failed W video was
deleted. No successful complete playthrough exists yet.

W emitted real controller-trigger incidents48/49/50 at08:58:07, and55 after the
upper-room hop at09:03:12. It did NOT reach the globalff4a0c1a:29:14 objective
trigger or the Wizard. Its state remained enter_hive. Do not repeat the older
claim that no interior triggers other than47 have been reached.

The outer S05 clock is also10Hz: native frames45091/46221 have sequence429/1796
across136.409seconds; see the durable sensor-clock.json. Merely incrementing
once per sparse packet slowed that clock. Story streams now anchor to monotonic
elapsed time while retaining captured activation frames as a lower bound;
other streams remain unchanged. This is undergoing X validation.

The Dark Within XP class policy exactly reproduces all five native snapshots:
35,140,615,655, and4435. Class tags2942→15,1286→20,2633→35,1899→55,
2620→200 total935 over39 kills. The final remainder is3500. All intermediate
snapshots match cumulative incidents at their timestamps, not just the final
sum. This establishes a usable capture-matching policy for this mission, not
all activities or difficulty/level scaling. Unknown/ambiguous classes are not
assigned guessed XP. Combat XP commands now use the durable activity outbox
and generic award receipts; slots3 and5 are persisted and published together.
The completion receipt adds3500 to both alongside its two item grants.

Completion inventory delivery now sends only new runtime rows, membership,
and current progression; it no longer reinstalls the full Director/activity
initialization. Reference allocation considers both captured and DB membership.
The integration test verifies reward identities, no duplicate inventory on
retry, and a single3500 progression increment. The native XP snapshot regression
and full `go test ./...` pass. A new offline `d1-activity-seed` command initializes
explicit balances from `tools/input_examples/dark_within_trial.json`, refusing
existing balances. X starts with those balances and the normal loadout, level40,
latest clock/XP/reward code. Recording begins only after the in-world spawn.

A public route cross-check confirms rear stairs from the dark room to the
upstairs Thrall/Acolyte area and then the Wizard room:
https://www.destinypedia.com/The_Dark_Within/Walkthrough and
https://portforward.com/games/walkthroughs/Destiny/The-Dark-Within-.htm .
These are navigation aids, not protocol evidence.

### 09:30 — X progressive XP and reference-stat isolation

X's seven-hop approach passed in92.90seconds. Seven real Thrall reports each
created a15XP activity receipt; total105 advanced both initialized progression
slots3/5. Luna's lower-room navigation ended in an Acolyte death, correctly
persisted as deaths1. Failed recording347224 was discarded. No completion or
results UI was reached. The same run is being used for upstairs route mapping.

Dynamic story effect fixtures include family15 player statistics/clock records,
including native final counts. Added typed record filtering to remove these
from Dark Within encounter/objective effects while preserving other opaque
records and their headers. Bootstrap identity remains intact; live generated
clock/stats/rewards own subsequent family15 updates. The predicate decodes
wire family/index biases before matching. Focused capture/filter tests pass.

### 09:42 — authoritative vitality-limit probe and first-room kills

The X player-owned component (definition80a6a11f/schema80aabd40) was uniquely
located by current entity owner. Offsets20/24 held82.5 and98/9c held85. Changing
these four limits to8250/8500 persisted; a subsequent grenade event caused the
HUD to report those limits, and sustained Acolyte fire no longer immediately
killed the player. Damage remains possible; no invincibility flag is claimed.
Read-only observation and an opt-in bounded scale/restore helper are in
`tools/rpcs3_vitality_assist.py`; three focused guard tests pass. Durable small
proof: `captures/rpcs3/analysis/20260912-mission-reconciliation/x-vitality-probe.json`.
This modifies only guest runtime memory, with the same baseline EBOOT manifest.

Luna's primary killed one Acolyte; a subsequently recharged real super killed
two more. X now has10kills/0precision/2deaths, the first-room seven-Thrall plus
three-Acolyte reference group count. The script remains enter_hive pending the
actual next objective signal. No mission completion or results UI yet.

### 09:55 — timestamp correction, marker targets and flinch-safe actor identity

The earlier09:42 heading was approximate; exact evidence timestamps take priority.
X's signal47 was delivered at09:39:44.871, just after Luna's eastward strafe from
(-598.826,-566.844,49.571) to(-592.553,-566.331,49.451). It did NOT result from
the later gate walk. The same mistaken gate attribution had already been rejected
in P; do not promote it again. Durable approach proof is
`captures/rpcs3/analysis/20260912-mission-reconciliation/x-trigger47-approach.json`.
The gate walk later traversed stairs alongx≈-565, fromy-597/z39 toy-556/z49,
then found the westward passage near(-578.6,-551.5,49.5). No51/14 yet.

The full family32 decoder finds Search the Complex's active target inframe46419,
resourceff4a0c1a:32:6, at(-601.5956,-520.4633,62.4862). Looking only atframe46345
had inspected the cleared prior Ghost marker. Frame46827's32:9 Wizard target is
(-579.8586,-527.5348,62.6970). These are marker targets, not landing positions.
Durable exact record extracts: `captures/ps3/analysis/20260912-mission-reconciliation/objective-targets.json`.

Damage flinch offsets the cached player head from transformroot+1.65 by roughly
0.2units, causing false actor-discovery failures. Player+DC and+440 both held the
current owner62fb82e0. Added a fallback that requires both references to agree
with the live entity table generation, then retains quaternion/nearby-head/build
checks. Stale generations and disagreement are rejected. Focused player-reference
and existing actor tests pass; the remote helper is updated. A guarded corridor
probe at(-610,-539,61.5) moved forward to(-609.999,-536.824,61.486), with a real
right-side doorway visible. Luna is exploring from that approach. X has12kills,
0precision,2deaths; still no mission completion/results/video.


### September12, Y west-stair trigger breakthrough

Fresh Y used X's persisted DB and a rebuilt server with family15 filtering and
native46409 objective initialization included. The explicit100x vitality helper
applied successfully at outdoor spawn and survived56→48→64. Seven route steps
reached genuine47, but the last super landing failed its orientation settling
guard under flinch; Luna fired the still-charged super separately. Ten kills,
then13kills, zero deaths, yet direct upstairs/office hops still did not emit14.

The decisive evidence came from package definitions, not another blind S05
probe. Runtime global14 object's definition80cb88e1 extracted from025c identifies
`cosmo_m1_phase00_dome_a.obj_m1_o1c._player_trigger` and references58:30.
The referenced runtime registry entry resolves to80cc3a80 (0261), whose third
volume describes the WEST stairwell, x[-637.735,-621.662], y[-582.016,-568.167],
z[50.770,59.770]. Prior office-target teleports bypassed it. A failed probe at
(-619,-575,52) fell outside the building; recovery to(-629.7,-575.1,55.5)
settled at54.8963 and emitted14 and51, advancing the JS phase tocombat without
injected mission progress. The write correctly reported its requested/settled
height mismatch; the measured floor is retained for future routes.

A second live entity briefly shared the player's transform. Actor discovery now
uses the agreeing player-owner references to disambiguate multiple position
matches, validating the selected transform before returning it. A regression
covers both a matching owner and disagreement. Route `preserve_view` supports
position-only relocation under combat flinch; ordinary visual inputs orient
thereafter. Trigger guards have a native fixture and reject other connections
or earlier launches.

Luna's first boss search misread the top player health bar as boss health and
fired at obscured scenery. It was corrected; Y died once before a named Wizard
sighting. Both failed Y videos were discarded. Respawn rebuilt the vitality
component with baseline limits; the helper was reapplied and confirmed100x at
the boss room. Whether the previous long-lived boost reset before death is not
established: its old address had already been reused. Read-only nearby-entity
inspection found an airborne candidate near(-580.3,-516.8,62.8); Luna is now
turning toward it for visual confirmation. Still no completed mission or final
results UI proof.

Package extraction: local Docker was unavailable. Copied the existing tiger-pkg
source plus its runtime into `/tmp/d1-darkwithin-tags` on a7950x, built tag_meta
with the existing rust:latest image, and extracted only025c/0261 tags. Runtime
container package mounts were visible to docker exec but not docker cp, so the
selected packages were copied via /run/shots/dark-y-tags first. Derived game
rows stay ignored under Y/trigger-tags; durable evidence keeps only names,
bounds, hashes and observed packet/pose records. No executable patch was added;
continued baseline manifest is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

### 2026-09-12 11:10 PDT — real Gotra kill, grants, missing results transition

Y reached the west stair trigger14 and generated genuine combat reports. From
(-587.150,-524.888,61.784), yaw0.86/pitch-0.10 named Gotra was visible. Luna
advanced1.2seconds and pressed super0.3seconds, killing an Acolyte and Gotra.
The server recorded15kills/0precision/1death, awarded435combatXP and3500completionXP
per character/class progression, and committed Duke Mk.21 plus Gatewatch Type2.
Both grants and a Level14 notification appeared in the real client. The roster
still has the explicit level40 test override; these are separate surfaces.

The client remained in-world after countdown0 and later died. This is not a
completed end-to-end demo. Native frame53386 includes controller4786c0e0:16:3
in addition to timer0. Schema808008a3 consumes all407bits: root.0 moves from
3 at objective completion to6 during countdown and7 at results. Added this
capture-backed control transition while filtering captured stats and timers;
those continue to use the live instance values. Durable controller rows:
`captures/ps3/analysis/20260912-mission-reconciliation/postgame-controller.json`.

Z starts from X's pre-award DB backup, preserves the super until the named boss,
and records the complete nine-hop route. Results verification is pending.

### 2026-09-12 11:23 PDT — Z combat retry and bounded damage-pool probe

Z's nine-hop route passed in107.9seconds. Reserving the super did not solve
combat: Thralls blocked the last10m approach, the attack killed5 of them, and
Gotra survived. The player died despite100x limit edits. Deleted the failed
full recording. The next AA route lands at measured(-578,-516,61.4), already
within the Wizard's area-attack range, and leaves the final attack to Luna.

A Z respawn grenade changed the unique player component's schema80802c31 first
pool values at+4e0/+4ec from0 to0.60606056, matching50/82.5 shield damage.
Added an optional bounded damage-fraction refresh probe to the vitality helper,
with exact owner/schema checks, a maximum600second lifetime and no continuation
across respawn. Live poison changed the next pair(+508/+514); refresh writes
were recorded, but sustained survival was NOT established. The first run stopped
when actor discovery became unavailable. A later manually paused retry lost its
activity connection; it is not evidence for or against successful regeneration.
This diagnostic is not enabled by the mission runner. Six guard tests pass.

Trimmed Y's retained kill/grant video to42seconds and deleted the long stalled
postgame footage. Only a short confirmed kill/grant segment remains before AA.

### 2026-09-12 11:33 PDT — moving Wizard lookup

AA reached the nine-hop route but its second static boss checkpoint also missed:
Luna's super killed2 nearby enemies. Read-only unit lookup found Gotra at
(-578.35,-505.37,61.34),11m north of the saved checkpoint. Later it returned near
(-578.69,-516.60,61.48). Thus a static spawn coordinate is not an adequate combat
target. AA died; deleted its failed recording. The damage-pool refresh did not
establish sustained survival and remains experimental.

Added `tools/rpcs3_mission_target.py` to resolve the unique definition80cd0476
unit with matching table/component ownership. Added a bounded finisher which
moves only the player beside that live target, waits3seconds, and presses real
L2+R2. Two lookup tests reject Acolytes, stale generations and duplicate bosses.
AB starts fresh from the X DB backup and records this trial from mission spawn.
No enemy health or kill packets are modified/injected.

### 2026-09-12 11:51 PDT — AB results UI, remaining corrections

AB's first finisher failed because its python-c helper omitted `/run/tools` from
sys.path; fixed the actual import error. After one respawn, the unique live
Gotra lookup and real L2+R2 killed Gotra plus an Acolyte/two Thralls. The actual
results UI opened after adding controller state7, showing4kills/0precision/1death,
2:57 time and both item rewards. Durable proof: `captures/rpcs3/analysis/20260912-mission-reconciliation/ab-results.json`
and `ab-activity-rewards.png`. The awards total250combatXP plus3500completionXP.

The Wizard's incident arrived first, followed by three companion kills over the
next2seconds. Do not freeze statistics at that first kill: they must accept the
remaining burst/countdown reports. A later death arrived10.7seconds AFTER the
results transition and changed DB stats to2 while UI remained1. Added a script
postgame guard and regression test; countdown companion kills still count.

The detailed summary retained native primary-weapon-kills2 despite no gun kills.
The first live statistic projection now explicitly initializes all23 player
counters, then sparse updates change supported counters. The mission timer also
used launch elapsed time while opaque activation rows had advanced the S05
clock past4300, so it showed0 immediately. Samples now use the outgoing stream
clock. Added the captured per-player completion row51456(63bytes) to preparation;
AB's Continue button remained inactive, so that correction is being tested in AC.

AC uses eight static travel hops ending on the west stairs, then the moving-boss
lookup/player hop/controller attack. This avoids exposure at the old boss spawn.
No Luna turn is needed to replay the now-recorded attack; its original successful
attack and later visual failures remain in the persistent thread evidence.

### 12:20 PDT — AC/AD completed mission and returned to orbit

AC completed the eight measured travel hops, dynamically resolved Gotra's live
position, moved only the player beside him, waited three seconds and pressed
L2+R2. The real super killed Gotra:1 kill/0 precision/0 deaths,1:52 elapsed,
200combatXP plus3500completionXP, Duke Mk.21 and Gatewatch Type2. The30-second
Mission Complete countdown, Activity Rewards and Mission Summary were recorded.
The timer now samples the outgoing S05 clock after opaque activation clock
advances; wall time from launch had displayed immediate zero. The first live
statistics projection clears all23 inherited counters; later updates are sparse.
Companion kills during the countdown count, but postgame incidents cannot alter
frozen final stats. These changes passed the full Go suite.

AD retained AC's database and both awards across a server/emulator restart.
It adds native final encounter row51261/body46 (41d61614:1:40) and script row
51481/body29 (8bd80dbe:5:10). It completed with7 kills/0 precision/0 deaths and
3800XP (300combat+3500completion), displaying both reward tiles. These extra
opaque terminal rows do not by themselves establish world-simulation shutdown.
Short Triangle presses/holds initially appeared ineffective. Start opened the
character inventory from results, with reward items already present. Returning
to Advancement and holding Triangle four seconds subsequently returned to orbit.
This supersedes the earlier conclusion that Continue was definitively broken;
the exact reason for the earlier ineffective inputs remains unisolated.

Durable AC and AD results receipts/screenshots:
`captures/rpcs3/analysis/20260912-mission-reconciliation/`.
Local run evidence is under `.d1/runlogs/darkwithin-ac/` and
`.d1/runlogs/darkwithin-ad/`. The AC video was cropped only after its final
results display; no mission actions were removed. AD includes more idle
investigation and is awaiting replacement by the clean final recording.
Failed Z/AA/AB/Y videos and remote intermediates were deleted after the AC
success; their small diagnostic metadata remains.

The full runner now validates Solar System, Earth and selected Dark Within
pages with OCR before progressing its deterministic inputs. The dynamically
resolved boss helper requires the current executable, entity generation,
component owner and Gotra definition80cd0476, and never writes enemy state.
`rpcs3_mission_results.py` reviews rewards/summary/advancement with three-second
pauses and holds Continue for four seconds, requiring the orbit UI. The full
runner exposes this as `--finish-results`.

AD replay2 reused the running emulator after spending its super. The second
mission's finishing input consequently failed and the player died; the failed
recording was discarded. Fresh emulator initialization is currently required
for the known charged-super trial baseline. This is not an endlessly repeatable
combat fixture within one client lifetime. Replay3 starts a fresh emulator and
retains the same persisted server DB. Diagnostic100x vitality limits remain
optional assistance, not working god mode; no rocket equip claim is made.

Binary provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No further client binary patch was made for these runs.

### 12:28 PDT — final uninterrupted recorded completion

AD replay3 ran from a fresh emulator with the retained DB. Deterministic OCR
menus selected Dark Within; all eight static route hops passed, the dynamic
Gotra finisher killed the Wizard, and the results helper successfully reviewed
Activity Rewards, Mission Summary and Advancement, then held Triangle four
seconds and verified orbit. The completion screen shows1 kill/0 precision/
0 deaths and1:55 mission time. DB receipts contain200combatXP plus3500completionXP
for each of progression slots3 and5 and the same two item identities projected
onto the reward tiles. The server persisted phase postgame with those counts.

The uninterrupted183.6-second video is
`.d1/runlogs/darkwithin-ad/replay3/the-dark-within-demo.mp4` (video-only).
Its frame at153.5seconds visibly contains both reward tiles; the initial OCR
screenshot was taken before their reveal animation. Future verifier screenshots
are captured again after the three-second page dwell. No actions or waiting
periods were removed from this final recording. The short AC completed demo
also remains; the superseded longer AD investigation video was deleted.
All failed recordings and their remote video intermediates were removed.

Durable final state, receipts, UI input/observation timeline and screenshots:
`captures/rpcs3/analysis/20260912-mission-reconciliation/final-results.json`,
`final-rewards.png`, `final-summary.png`, `final-orbit.png`.
`persistence-check.json` verifies all16 preexisting AC award receipts survived
unchanged in the restarted AD database. The full Go suite, focused mission/
route/super/player-reference/vitality Python tests and git diff whitespace check
passed. The owned emulator and v2 server were stopped after recording export.
