# A Guardian Rises

The isolated v2 `guardian-intro` seed uses the original level-one Titan
(`200000000ef35ec8`) with no weapon granted in the DB. The explicit demo seed materializes the starter inventory and talent state
once in the database; outbound snapshots cannot recreate deleted or moved items. Fresh game-created characters now
also enter this adapter, with DB identity, appearance and class-specific starter
items generated into the typed admission state. Live creation through
playable intro entry was verified on September14 (see
`progress_logs/2026-09-14-character-creation.md`). The regular seed is unchanged. Activity selector: `0889ddb6f00610f4b3a6a406` (public hash 1846390409).

## Generated serving state (September 26)

Guardian and City now use typed admission, authored scene catalogs and retained
mission authority. All runtime capture readers/fixture registrations for these
families are removed. Frame numbers below identify historical evidence only.
`guardianEffectCommands` maps named mission cues to shared typed operations;
active clocks, identities, generations, spawn seeds, statistics and rewards
belong to the current mission. Refresh/reentry retain progress. A validated
replacement primary inherits the same in-memory mission before its first
snapshot and revokes the closed owner's lease; a new selection starts fresh.

Guardian startup now retains observed Ready/Started and cinematic incidents
separately from published authority. The shared frozen writer commits only the
matching observed revision, retains newer one-shot input, and transfers the last
successfully written baseline on replacement. Intro Playing starts the shared
world scoreboard clock on its successful publication; intro movies do not start
or pause gameplay time. New cinematic activations bind Unknown00 to their final
S05 sequence minus one. A validated Ended incident after a partial activation
write retains that frozen sample through an earlier replacement baseline.

The named intro phase object `skeleton_static_1` publishes before the first
movie, using retained generation rather than a replayed value. This ordering is
observed in two captures; a direct dependency reference has not been recovered.
The causal sensor audit matches the Ready two-record and Cinematic seventeen-
record handshakes, the complete 93-bit object record, and one complete 55-byte
selected movie response from an earlier applied startup boundary. The C06-only
Ready audit omits the same-frame C24/C15 inputs and remains a narrower record
comparison. The subsequent full-handler audit restores earlier typed membership,
load and scene state, then delivers every ordered input in the Ready frame.
May's five responses and July30's one response match completely when the
simulation dispatch clock is supplied explicitly. At the immediate prior-clock
boundary, four of May's five responses and neither complete July30 response
match; both Ready records match in each run, with only S05 sequence differing.
This is conditional state-plus-dispatch parity, not recovery of retail scheduling,
ciphertext or TCP framing. See [ordered Ready evidence](../captures/ps3/analysis/peer-parity-20260929/guardian-load-publication-evidence.json).

Client load observation and server goal application now occupy distinct typed
publication stages. Ready may precede load completion. The Guardian coordinator
can include cinematic/gameplay startup inside the same owned operation before
its final applied-membership row; published authority and clock commit only
when the entire write succeeds. Unrelated startup remains gated. Other adapters
resume retained Started and valid City fly-in acknowledgement after the load
receipt pending their typed compound-stage integration. Failed/late writes
and same-lifetime replacement preserve ordered pending goals behind an exact
replacement-baseline receipt; new manager sensing is required. Explicit admission
retirement clears this state. Guardian ship completion readiness latches only
after successful completion publication, and its coordinator retry resumes the
remaining player/movie work without another client report.

Sparse client authority must survive cancellation of an obsolete deferred scene.
The shared selected-account handler stages that membership demand in the common
publication coordinator before deferring an owned scene. A separately reported
Requested/load observation must still replicate when a later Current withdrawal
retires the old scene. Both combined and split forms have a behavioral regression.
The October 4 fresh-character trial reproduced the split-only loss; its repaired
retry observed Requested105 in frame 8920, withdrawal in 8921, Current105 in 8941
and ship movie29 in 8970. See the [negative control](../captures/rpcs3/analysis/20261004-gameplay-acceptance/guardian-split-handoff.json)
and [accepted fresh-character evidence](../captures/rpcs3/analysis/20261004-gameplay-acceptance/guardian-fresh.json).
Native creation and first-weapon acquisition preceded the repair; the same
character retried without DB mutations, earned nine kills with zero deaths,
received/equipped the ship, completed both City movies and entered playable
Tower. Travel, player vitality and camera assistance are explicitly recorded;
the fresh Striker had no unlocked super. This is acceptance across a repaired
retry, not an uninterrupted first attempt.

The original encounter window is now accounted for by the shared coordinator:
May732/733 contexts77–80 are observation, globals and applied Goal3; May739
contexts81–85 are Goal0 observation, globals, Playing, then applied Goal0.
Restoring earlier globals730 and outstanding C15 input728, then delivering every
ordered C12/C06/C24/C15 through739 produces nine exact complete selected
responses with explicit simulation dispatch388. Immediate prior-clock dispatch
matches eight, with only Playing's S05 sequence different. The wider cutoff728
still produces nine rows against eleven: standalone globals730 remain an open
publication boundary, not filtered from that diagnostic. A separate audit
explicitly declares an earlier queued globals refresh, freezes its typed717
state before Current728, and drives the existing flush afterward. With that
additional prior-state input and dispatch388, all eleven responses match.
July30's equivalent Current transition has no old-global pair; no universal
retransmission rule is inferred. The historical source of May's extra queued
refresh remains unknown. See [prior queued-state audit](../captures/ps3/analysis/peer-parity-20260929/guardian-prior-global-queue-audit.json).
Failed whole bursts,
newer movie incidents, late receipts and same-lifetime replacement are covered;
a lost world invalidates the frozen operation without automatic retry. See
[compound encounter evidence](../captures/ps3/analysis/peer-parity-20260929/guardian-compound-load-evidence.json).

The first intro movie's successful Retired publication makes the second movie
eligible through the existing owned drain. They remain separate frozen writes;
failed/late writes and replacement retain pending intent. Two capture windows
match all four complete 55-byte selected responses with explicit simulation
dispatch inputs; no 11/15-tick delay is encoded. July's intervening C0f is an
activity-client keepalive. The audit queues it between receipt stages and awaits
completion, but does not constrain its exact processing order relative to the
successor write. May has no intervening selected-account request. See
[intro chronology evidence](../captures/ps3/analysis/peer-parity-20260929/guardian-intro-chronology-evidence.json).

Final outro retirement now retains a same-lifetime completion intent until its
exact publication receipt, frozen zero countdown and results outbox finish.
Ordinary admitted traffic resumes failed or late writes and replacement without
another C12. The countdown samples its original reserved S05 sequence and keeps
that sample when replacement framing advances. Results recovery can restore an
affected resident global from an earlier authored slice: `seq_m_ascent` belongs
to Dock104 (map13/state0), while the current movie105 (map13/state1) omits it.
The shared recovery helper requires matching authored global definitions and
prior scene/sensor registration-preparation history; that history alone is not
a writer receipt. Frozen baseline authority remains the restoration source.
Unknown globals and former locals do not become registered through this rule.
Eight actual-writer recovery cases pass. Native completion and City/Tower
acceptance are documented in the October 2 validation below. See
[outro checkpoint](../captures/ps3/analysis/peer-parity-20260929/guardian-outro-continuation-checkpoint.json).

Cinematic events structurally validate both player identities, sensor, serial
and the active phase. Guardian's departure requires matching C11 content and
player readiness, then movie retirement. City commits history41 idempotently,
starts its second movie after load-ready/C24 and unloads before the ordinary
Tower selection. Its auxiliary catalog is authored80c4e003 with world checksum
d56dca6e; primary80c3e00a retains captured14cda256. No City auxiliary capture is
available to validate that role dynamically.

September27 generated-state acceptance has verified the actual UI-created
female Awoken Titan's natural opening, playable exterior/Breach, Ghost lighting,
owned Khvostov acquisition and controller firing (25→24 rounds), real Fallen
rendering/attacks and ordinary death/respawn. A scoped in-mission inventory grant
preserved selected participation fields and equipped inventory. Full Guardian
completion, rewards and automatic City/Tower acceptance were pending then; the
first long measured travel attempt hit the client's explicit inactivity exit.
Earlier full-playthrough results below predate this conversion. See the
[generation log](../progress_logs/2026-09-26-guardian-city-generation.md) and
[current acceptance log](../progress_logs/2026-09-26-generated-guardian-city-acceptance.md)
for RE evidence, exact builds, assistance and remaining limits.

September 29 trial B reached departure/results and delivered the equipped ship,
but did not automatically select City. Its first Dock group clear follows a
validated kill; later clears follow an unclassified incident and a player-state
lifecycle flag, so they do not establish full combat completion. Ordinary C06
full-scene refreshes were removed in the accepted sparse-feedback checkpoint;
lighting and cleanup causality still require validation. The ship's full typed
state, equipment reference and pre-City history values match the successful
historical P run modulo owned identities. P used richer seeded starting history
than fresh B. The preserved pre-gameplay Q database matches all 2,048 initial
hardware history values and provides the next historical-baseline comparison.
See [the bounded diagnosis](../progress_logs/2026-09-29-guardian-b-causal-diagnosis.md).

## Reference integrity

Use `captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl` for the
complete mission, or `reassembled-through-first-weapon.jsonl` in that directory
for the bounded pickup excerpt of the May 28 23:59:22 hardware capture. Its README records
provenance. The old decrypted output silently stopped after 32 activity S09
messages because TCP partial-overlap reassembly duplicated bytes. Correct
reassembly recovers 655 S09 messages before bounding. Frame timestamps must also
respect delivery of the complete TCP prefix; first-byte timestamps alone
misorder application frames. Do not infer server silence from the old output.

## Current protocol model

- Fresh game-created characters persist a 2048-entry native history baseline:
  source index673 is true (initial Restoration eligibility), other entries are
  known false. It was isolated by changing only the saved baseline and restarting;
  it is not a borrowed list of the captured character’s completed quests.
- Family12 admission uses its actual ready/started bits, independently of
  auxiliary metadata. A pre-build report carries enum1; the initialized Warlock
  carries4. Treating that auxiliary enum as readiness caused a loading stall
  only when P0 arrived before the client admission report. Its exact semantic
  mapping is not yet confirmed.
- Main C02be is decoded through schema8080193c. Its live phase/state/ready
  tuple controls preparation stages; repeated reports during movies are
  acknowledged without advancing. Skipped transient stages are caught up in
  order. Request ordinal alone is not a loading state.
- World ability slots come from equipped item talent selections and native
  ability definitions. The alternate subclass is an inventory item, not a
  second active build. Unsupported modifier/stat vectors are omitted.

- Main-connection bootstrap and selected inventory precede activity admission.
  Typed C03 admission supplies the current identity and service bindings;
  S04/S05/S12 are serialized from the admitted mission state.
- The initial cinematic slice is bubble 113/hash `eaec2335`. Ready/started
  family-12 C06 messages release common activity states 1 and 4. Two cinematic
  sensor instances `992bb471:6:1` and `:6:2` report ended (1393) and retired (734)
  events; skipping can omit the ended event.
- Retirement leads to playable outside bubble 112 with the same hash, a new
  ownership generation, transfer completion and scene snapshot. C12 event 2665
  from `ecf574b5:29:31` identifies the loaded outside encounter. The captured
  common activity state 3 update creates a first-person player actor. Adjacent
  S0b host load/status updates must echo the live C15 load-goal value (schema
  `80800d9e`), rather than the captured value 984. Send goal state 3 on encounter
  load, then wait for the client goal-state-0 acknowledgment before sending
  state 0 and the spawn group. Collapsing these stages or retaining the captured
  value left a black screen and ultimately a `pumpkin` timeout. Run T verified
  visible scenery and actual controller-driven movement with this handshake.
- Mission sensors `992bb471:29:42` and `:29:30` precede outside/inside objective
  updates. The wall handoff requests slice 24 and the reference client reports current 24.
  Run W verified the measured approach, current slice 24, and live encounter
  sensors `fc0e45a3:29:105` / `:29:122`, followed by a red radar contact.
  The dark corridor turns right at the red barrel before the beam dead end,
  then left up stairs and left again onto Ghost's catwalk. Run Z validated
  these measured hops and live `fc0e45a3:29:120/121`, then mission `29:37/34`.
- The room lighting is server-driven. In run Z, supplying the missing
  family-40 scene updates made the previously dark room and Fallen visible.
  This resolves the earlier suspicion of stale visibility from memory hops
  for this particular dark room; it does not establish every rendering issue.
- Family `fc0e45a3:4:0` is part of the scripted sequence, not a demonstrated
  player pickup. Server frames1111/1117 caused client reports with no input;
  live Z frame1404 exactly matched hardware1122 (typed `80802a74`, real values
  `[1,0,1]`). The bounded scene implementation starts relative cue timings at
  live mission29:34, waits for that family-4 acknowledgment, then plays the
  lighting and pickup-activation rows. Timings are reconstructed from one
  capture; the underlying entity command/animation semantics remain partial.
  Those historical mixed reports now use the shared structural C06 decoder,
  with package-derived sensed-schema bindings rather than observed-prefix
  alternatives. The Boolean-linked chain is bounded by its input framing, not
  a64-record ceiling; generated Breach initialization produced76 valid records.
  All ten reporter families in the current catalogs are supported, including
  holder24's independent sensed layout. Complete parsing precedes atomic scene
  ownership validation; unknown schemas and malformed tails still reject. See
  [package sensor state](package-sensor-state.md) for the common contract.
- First pickup in hardware is C12 event 2665 from `992bb471:29:35` (frame 1199),
  followed by main resource pages 0, 4, 4 (1201/1202/1204). They add the selected
  reference, grant Khvostov and equip it. The later event 2280 already contains
  the weapon key; it is not the initiating grant request.

October 3 native RE confirms why active C06 suppresses idle requests: successful
sense sends update the same last-send timestamp that gates C0f. This is a general
activity transport condition; the receiving watchdog remains unrecovered. See
[workaround research](server-workaround-research.md).

Run AA reproduced lighting without debug injection but hit Baboon after about
20 seconds without an activity reply (controller error `0x68`). Dense C06
traffic suppressed idle client keepalives. The handler now sends a paced empty
S05 status during that traffic. AB stayed connected but stalled on a combined
acknowledgment. AC validated the combined decoder, lighting and pickup without
debug injection, and remained connected through acquisition and firing.

Fresh trigger/cinematic/sequence commands use the current owned sensor clock;
refresh retains their age. Family5 same-marker argument changes retain the
original start tick, and stop markers preserve−1. Native tick frequency belongs
to the activity; the server's monotonic100ms policy remains subject to remote
verification. Historical minimum-frame repairs are removed.

The handler persists an idempotent grant/equip transaction for raw kind `8e0e`,
public hash `1cba8a98`. The instance key is derived from account and character
identity; an already-owned legacy instance retains its key. A durable receipt
prevents duplicate triggers or deletion from granting it again. References,
item state and equipment are synthesized from the owned DB inventory. Objective serializers use typed current mission state and live events. AC verified live acquisition and usability:
walking toward the crate emitted mission29:35, and a brief R1 input reduced
visible ammunition from 25/184 to 24/184. No interaction button was required.
The grant occurred about 13 milliseconds after the incident. Standing at Ghost
after pickup activation did not grant the weapon.

## Live cue map for this demo

These are observed mission/encounter identifiers, not general names for every
sensor of the same family. Family 29 incidents use C12 event 2665; family 4
acknowledgments use C06.

| Client cue | Server consequence |
| --- | --- |
| `992bb471:29:42` | Outside objective updates |
| `992bb471:29:30` | Inside objective updates |
| `fc0e45a3:29:105` / `:29:122` | Enemy introduction and encounter entry |
| `fc0e45a3:29:121` | Weapon encounter available |
| `992bb471:29:37` / `:29:34` | Rifle approach, objective and Ghost sequence |
| `fc0e45a3:4:0`, typed value `[1,0,1]` | Release Ghost sequence; lighting/activation follow |
| `992bb471:29:35`, after activation | Persist, publish and equip Khvostov |

## Validation and tooling

Use `tools/rpcs3_guardian_intro.py` for deterministic title/character/cinematic
setup, then the Luna fast continuous-conversation harness with
`tools/input_examples/routes/guardian_first_weapon.md`. A playable camera (mode0 or4) and a
resolved actor are required before movement or waypoint recording. Cinematic
camera coordinates must not become replay waypoints.

The first-weapon run history is in
`progress_logs/2026-09-10-guardian-first-weapon.md`. Full-mission work is tracked
in `progress_logs/2026-09-16-guardian-full-mission.md`; its live completion
verification is still in progress.

## Reproduced endpoint

The September 11 AC run completed the requested demo with a fresh DB, normal
server handlers and the custom headless GPU emulator. Deterministic setup and
19 measured hops reached Ghost; the same resumed Luna fast/low conversation
navigated to the rifle and fired it. No packet injection or new guest-code
patch was used in this successful run. The original executable provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Durable evidence is under
`captures/rpcs3/analysis/20260911-guardian-first-weapon/`: before/after firing
screenshots, the pickup/grant wire slice, DB verification and measured poses.
The approach to the trigger is `[409.086731,-791.004089,17.452669]`, yaw 5.549234,
in bubble 24. Walking forward 1.5 seconds reaches the rifle. The route includes
these measured poses and separate ammunition checks; full mission completion
is deliberately outside this endpoint. Family40 scene commands and objectives were capture-backed in that trial;
the September26 generation stage replaces them. General encounter AI,
mission scripting and reward recovery were outside that first-weapon endpoint.
Intro admission, cinematic events, mission incidents and the first-gun grant
now bind the selected DB character and owned inventory.


A second fresh run, AD, passed all 24 saved hops in 337.09 seconds without
visual driving or packet injection. Loaded ammunition changed from 25 to 24
after R1; the independent wire/DB check confirmed the new grant and primary
equip. Reserve ammunition differed (293 in AD versus 184 in AC), so the route
checks only the loaded magazine count. This does not establish deterministic
reserve-ammo initialization. AD evidence and final screenshots are saved beside
the AC evidence with the `replay-` prefix.


### September15 owned weapon gameplay initialization

World build weapon fields13/14/15 require raw gameplay stats, not API display
bars. Omitting them produced a12-round Khvostov despite successful acquisition.
Active package item80a61be2 (public1cba8a98) contains the8080178b/8080190c base
stat array; its12 non-Light values match the hardware grant, using stored Attack.
The selected native talent contributes passive perk417 to build field9.
`weapon_stats.json` and `talent_grids.json` supply these definitions; current
owned equipment and talents select them. Candidate39 cold-reconnected with the
owned gun, displayed25 rounds and fired to24. Additional talent-stat arithmetic
is not yet implemented. See the September15 state audit for evidence.

## Full mission extension (verified September 17)

The playable mission now runs through the first gun, Breach encounters, both
Divide dropships, Dock 13, Rahn, ship departure and results. Trial R completed
all 87 measured checkpoints in the same mission with one guarded route resume,
8 actual controller kills, 2 precision kills and 0 deaths. Movie 29 reported
started and retired, and the results screen displayed those exact statistics.
Continue delivered and equipped Arcadia Class Jumpship. Durable screenshots
and compact receipts are in `captures/rpcs3/analysis/20260916-guardian-full/`;
its README distinguishes successful R evidence from earlier failed trials.

Post-gun family29 volumes activate client-simulated NPC groups through S05
updates. Entering the world alone does not start every encounter. The route
winds south from the gun, then east and north. A normal Khvostov kill in the
garage produced a C12 report and persisted 20 XP in progression slots3/5.
The hardware capture's52 kills reconcile to1155 combat XP before the500
completion award. R bypasses optional kills; it does not reproduce that total.
Encounter and scene commands now use named typed policy gated by live inputs;
this does not decode the game's general mission scripting language.

The late sequence is Breach24 → Divide96 → Dock13/104 → ship movie105.
C20/C19 entity-release masks must be accumulated by source; final departure
has two source groups and receives two S17 responses. Membership, epochs,
player identity, counters and inventory are projected from live state. Global
activity schema80800b8f fields6/7 must track the current bubble independently
of membership. A hardware-golden test matches native3340→3355 for these fields.

The Divide dropships need independent path/passenger acknowledgments. Family2
field2 advances the path; field7 advances passengers. Ships5/11 report path2
before boarding/deployment updates for NPC groups14 and15/16. Passenger2
releases them; path3 starts departure. These acknowledgments can arrive in
either order. R verified deployment, unloading and departure for both ships.
The fan tunnel exits through the north/right doorway near
[360.28,-676.28,7.99], crouching; the grille itself is blocked. A low pipe route
caused an Architects death in N and is explicitly excluded from replay.

Dock13's five groups8..12 must each report active4 and then cleared2. The
instance script tracks guards before the boss-volume cue, requires all five
groups, and waits for ship movie29 retirement before results. Reinforcement
timing (4.3 seconds) remains a bounded reconstruction of the hardware scene.

Final cinematic admission needs the live C11 content ordinal and C06 player
readiness. Movie activation is rebased to the outgoing S05 clock. In addition,
client001df358 blocks all queued sensor updates while any applicable sensor
has its initial-state byte+0x15 set. The scene filter had removed 17 required
records: common15:0, timer17:2 and unused players12:6..20. Generated records now
supply live identity/counters, an inactive timer and unassigned player slots.
R observed zero pending initial records and the actual85-second departure
movie. Retirement enables a generated zero-remaining results timer.

The completion reward is Arcadia Class Jumpship (raw8dbd, public2390487994).
It stays hidden from normal inventory until Continue, then moves from results
slot163 to the package's ship range123..132. It equips only if no ship is
equipped. Delivery persists ship discovery/history610 and publishes equipment
and history. Playable completion is history40; history41 belongs to the next
cinematic activity and must not be inferred from completing combat.

### City arrival and automatic Tower handoff

After Continue delivers the ship, the client selects the separate public
activity1856964953 (`cine_reveal`, runtime162), selector
`08d992bcf50610ae90e2eb04`. This now has a dedicated activity instance and
typed generated adapter with its own cinematic/load lifecycle.

`captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl` is the
hardware reference. It loads cinematic bubbles25 then26, both using
EmptyDefinitionHash811c9dc5. Resource2fe7dbe6 family6 movies0 and1 report
started2120 and retired734. The reference also has1393 before retirement
when the movie is skipped/stopped; natural live playback omits1393. Retirement
requires a preceding owned movie start, not the optional1393 event. Native frame3686 publishes history41
at the second scene's load-goal-ready cue, before movie1 starts. The server
persists that change idempotently, separately from combat history40 and the
ship reward. Movie1 starts in a separate S05 after the scene's C24 acknowledgement;
it is not part of the preceding ready-response burst. Both retirements precede
unload and the client's ordinary Tower selection, native frame3755.

City now shares the owned typed cinematic publisher. Valid phase0 Ready can
precede load completion; cinematic activation remains gated. Phase1 fly-in
requires C24 acknowledging the actual applied-load publication for that scene.
Hardware3683/context73 and historical P4514/context90 explicitly publish server
Goal0 at revision20; the preceding revision19 only echoes client state. Revision20
is evidence, not a serving constant. Replacement binds its own frozen admission
revision/load after the baseline write, including when no failed load remains.
C30 is not the fly-in trigger.

Observed movies remain separate from published authority. Exact retirement
receipts release next-scene, Countdown and unload stages. Failed writes and
replacement preserve pending incidents and bound activation lineage; timer
sampling occurs before S05 framing. History41 refresh runs outside that owned
sensor drain and now waits for its existing whole-batch write result before
releasing the movie. Its durable award remains idempotent.

The bounded [City checkpoint](../captures/ps3/analysis/peer-parity-20260929/city-owned-publication-checkpoint.json)
proves separate selected S05 stages with declared prior state and dispatch:
Ready after the preceding coordinator rows, the seventeen-record Cinematic
handshake, the first movie after that handshake, and phase1 C24→movie in hardware
and historical P. The immediate Ready handler still has a context gap; the full
initial Cinematic handler still emits movie sequence71 against72 at the declared
first-stage dispatch. The later
[activity-event checkpoint](../captures/ps3/analysis/peer-parity-20260929/city-activity-events-checkpoint.json)
adds the shared incident envelope and three descriptor-backed payload layouts.
City's first retirement now publishes next-phase2938/Goal1, then installs the
next lifetime/Goal2 only after the announcement receipt. With declared dispatch
inputs its complete five-row window matches; the final retirement's separate
Retired, Countdown and Phase8 rows match three of three. Immediate-clock results
remain three of five and zero of three respectively. Final Phase8 does not
manufacture a new load goal or S01/S0b companion.

The actual second-scene C24/C15 load operation now generates all five rows,
including result789/2305/1620/509 before applied membership, exactly without a
dispatch adjustment. Setup2426 follows a matching published member-entry
obligation, independently of C30. Its oracle compares the envelope/context and
431 non-serial payload bits plus padding from an explicitly published member;
the initial32-bit retail serial seed is unknown, so this is not full-row equality.
Live serials are allocated once and frozen through retries. Failed replacement
membership cannot release an unpublished entry until its own matching receipt.
Player identity is captured from current validated membership at event occurrence;
preserving that identity through replacement is server policy, not native receiver
proof. Unknown payload fields remain named by offset where semantics are unresolved.

The [original-site inventory](../captures/ps3/analysis/peer-parity-20260929/activity-event-original-sites.json)
finds21 S12 occurrences in19 of331 registered pre-removal burst definitions, all
using these three layouts. Only City's three event producers are integrated here;
other setup/phase producers and direct projection loaders remain required work.
The separate six-capture survey has187 total S12 rows, of which164 use these
layouts. Other retail families are not automatically replay-conversion omissions.
September30: the original unload loader's frame3736 is a lower boundary, not
its end. Its complete five-row window ends at3740: ownership S05, membership,
entity claim S17, then S01/S02 globals. The claim was already byte-exact; the
previous two-row diagnostic incorrectly classified it as extra by stopping early.
The shared source-qualified withdrawal now preserves that order, and C0e drains
already-owned pending replication before retiring the exact admission. Complete
selected-response bytes and contexts match5/5 with an explicit simulation dispatch
input; immediate dispatch matches4/5, differing only in the S05 clock. The clock
input does not recover retail scheduling. Same-world replacement rebuilds retained
release intent after its fresh C03/baseline receipt, preserving processed masks
and pending globals. Ishtar empty C20 remains ownership-only; its broader handoff
diagnostic is still open. This September 30 static checkpoint did not establish
native City/Tower behavior; the October 2 validation below supplies that evidence.

C15 scene/current and load-goal fields may be split or combined differently
from hardware. Process independent changes in order; do not require a captured
packet boundary. Tests cover split unassignment and coalesced Current26/goal3.
The two live variants are preserved in
`captures/rpcs3/analysis/20260917-guardian-city-arrival/authority-ordering.json`.
Player identity/level/content state and active cinematic clocks are projected.
City common-family15 uses empty statistics/reward vectors. Some optional
admission fields remain experimental under shared constructor policy. City F
below validates natural loading and automatic Tower arrival within its stated
fixture scope; it does not establish every optional admission field.

Activity-preparation clocks are located through the selected-character schema:
field9 children2/3 are biased32-bit ticks, child4 and field14 child0 are64-bit
Unix seconds. Fixed offsets could corrupt presence bits when field8 changes
length. The general prep helper now traverses the schema and preserves other
fields. The separate late-Venus compact clock codec is unchanged.

The main connection requests another generated `0x00cd` summary after City.
This is a typed36-byte response on later requests too, not a bare completion.
The previous lookup covered only two captured occurrences; the third request
fell through to a9-byte acknowledgement, followed by Weasel in live trial O.
Later occurrences now reuse the typed layout with a projected current clock.
The differing packets are recorded in
`captures/rpcs3/analysis/20260917-guardian-city-arrival/summary-third-request.json`.

Tower's first two C25 acknowledgements now follow an accepted join and the
account's explicit Tower selection, not byte equality with the captured
character's opaque report. That equality stalled admission after City arrival.
The scope excludes other accounts, activities and malformed report extents.
Existing shared and solo Tower initialization follows those acknowledgements.

Live trial P verified the entire handoff from actual mission completion:9kills,
3precision,0deaths, one ordinary Continue hold, both movies naturally started
and retired, automatic Tower selection/current24, over90seconds of live Tower
traffic and7.1metres of ordinary controller movement. The ship is equipped,
history40/41/610 is persisted, and no reward remains pending. Travel used an
abbreviated measured route with guarded resumes; combat used Luna and
supervised camera/vitality assistance. No activity-selection or completion
state was forced. See
`captures/rpcs3/analysis/20260917-guardian-city-arrival/p-completion-proof.json`
and `progress_logs/2026-09-17-guardian-city-arrival.md`. Use a custom RPCS3 build
including `patches/rpcs3/d1-surface-split-dependency-cycle.patch`: the older
remote inventory binary lacks its complete fix and can overflow the RSX stack
at the Divide exterior or City reveal. The previously verified remote build
is `/run/guardian-full-20260916/cycle-l/rpcs3`; its binary hash is in that log.

Guardian/City no longer need runtime capture files. Capture mounts remain only
for the other families until their conversion and final deployment cleanup.

### Replay and assistance limits

`tools/rpcs3_guardian_complete.py` composes deterministic setup, measured travel
and one continuous Luna conversation in low reasoning mode. The reusable route
is `tools/input_examples/routes/guardian_complete.json`. Earlier O/P traversed
85 checkpoints uninterrupted; R's87-checkpoint proof includes a resume after a
strict camera-settle guard. The Breach entrance checkpoint now preserves the
preceding corridor view. The runner refuses unsafe or partial writes.

Health assistance uses bounded100x player vitality limits plus damage refresh;
it is not a discovered invincibility flag and cannot prevent every physics
death. R used supervised camera aiming with ordinary L1/R1 in addition to
Luna's controls. No NPC health, ammunition, encounter state or completion flag
was written. This establishes an assisted playable run, not fully autonomous
Luna combat reliability. Rahn's observed definition is80cd05c0; flags9cc20 can
mean teleporting, so unit-table flags alone are not kill evidence.

### Prior death/completion regression (2026-09-29)

Trial C used the verified historical Q pre-gameplay DB with both LLVM decoders
and the accepted sparse-feedback source. It reached real Dock combat and
produced one owned precision kill. Explicit player death2184 then preceded the
remaining squad clear reports and incorrectly triggered ship departure while
Rahn was still alive in the preceding image. Guardian's active4→clear2
completion predicate was unchanged from69fe05b. The checked correction now
routes owned death/respawn through the existing squad interruption helpers;
cleanup cannot earn a clear, and later fresh activity can reopen and complete
groups. An actual-input/whole-writer regression fails with the old script and
passes with the correction. Native respawn/re-entry was unvalidated then; this
does not establish conversion causality. Cleanup is not proof of combat victory.
See `progress_logs/2026-09-29-guardian-death-lifecycle.md` and
`captures/rpcs3/analysis/20260929-native-guardian-c/lifecycle-checkpoint.json`.

C also reached shipless Orbit after ordinary Continue, despite persisted ship
delivery/equipment and no pending reward. Historical starting history alone
therefore does not explain fresh B's handoff failure; the death/completion
state still differs from successful P. Both City movies and automatic Tower
were unverified on that candidate. Matched P/C rifle/catwalk images
show no demonstrated lighting difference at those viewpoints. See
`captures/rpcs3/analysis/20260929-native-guardian-c/proof.json` and
`progress_logs/2026-09-29-native-mission-matrix.md` for exact source, evidence,
assistance and teardown. No full Guardian parity pass is claimed.

### Current generated validation (2026-10-02)

Trial D validates actual Guardian combat with ten kills and two deaths, retained
earned progress across respawn, fresh activation of unfinished groups, natural
ship departure/results, ordinary Continue and both City movies. No NPC health,
sensor or completion counter was edited. Guarded measured travel and bounded
player vitality assistance are disclosed in the
[D proof](../captures/rpcs3/analysis/20261002-native-guardian-d/proof.json).
D isolated the missing City activity-successor edge: history41 and the final
unload were present, but the client stayed in Orbit.

City now publishes that edge through the shared exact-owner whole-write
completion receipt together with its phase-1 history refresh. Hardware3686 and
successful P4509 establish this timing before the second movie; moving it to
final retirement would be incorrect. The already-awarded DB path still delivers
the edge after a failed write, without awarding history41 twice.

Isolated trial F starts from legitimate historical post-Guardian state with
history41=1 and no City award. Ordinary Gateway Launch, despite its Guardian UI
label, produced an actual client City selector. The disclosed diagnostic server
overlay never matched any request. Both movies retired naturally; successor=true
at376 preceded second Started379, then the client selected Tower461 and reported
Current24 at530. The rendered player walked 7.630 metres using ordinary inputs
and remained connected for 91.932 seconds. History41 became 3 once, no rewards
remained pending, and the ship stayed equipped. See the
[F proof](../captures/rpcs3/analysis/20261002-native-city-f/proof.json) for selector
decoding, exact source/builds, images, DB evidence and restored runtime hashes.

D and F establish the Guardian→City→Tower behavior in complementary runs, not
one uninterrupted rerun. F used no player assistance or movie skips. Its frozen
source excludes the subsequent scripted-startup retry fix; that separate fix
has actual-handler partial-write, dispatch/outbox and ordinary-input retry tests,
focused race and full BAP coverage. Other destination/Lair adapters and the
remaining mission native matrix are still separate work.

The October4 native Dock failure also exposed a combat-admission error: actual
Vandal deaths report1662/2185, while the old tag predicate required2184. The
shared typed combat decoder now identifies the owned victim before dispatching
death, so subsequent encounter teardown cannot count as a victory. See
[combat attribution](combat-checkpoint-protocol.md#october4-owned-death-attribution)
and the independent native lifecycle fixture. The failed trial remains a negative
control. A continuous October 4 retest on the final repair candidate now passes
actual enemy death, ordinary respawn, fresh observations of all five groups,
nine real kills, natural departure retirement, ship results, both City movies
and automatic playable Tower arrival. Results show nine kills, five precision
kills and one death. The existing rifle identity is reused without a duplicate;
one mission-complete receipt grants the ship. Measured travel, bounded player
vitality and supervised camera aiming assisted real controller combat; no enemy
or progression state was written. See [the exact evidence and scope](../captures/rpcs3/analysis/20261004-review-repairs/guardian-combat/README.md).
