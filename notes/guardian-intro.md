# A Guardian Rises: first weapon

The isolated v2 `guardian-intro` seed uses the original level-one Titan
(`200000000ef35ec8`) with no weapon granted in the DB. The explicit demo seed materializes the starter inventory and talent state
once in the database; outbound fixtures cannot recreate deleted or moved items. Fresh game-created characters now
also enter this adapter, with DB identity, appearance and class-specific starter
items projected into the bounded admission fixtures. Live creation through
playable intro entry was verified on September14 (see
`progress_logs/2026-09-14-character-creation.md`). The regular seed is unchanged. Activity selector: `0889ddb6f00610f4b3a6a406` (public hash 1846390409).

## Reference integrity

Use `captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl`,
a bounded derivative of the May 28 23:59:22 hardware capture. Its README records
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
  Service references in large S05 and S12 messages need bit-aligned rewriting;
  full S04 setup echoes must be rewritten before partial token substitutions.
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
  The Guardian adapter also recognizes the complete bounded combined report
  seen in AB (family2:87 followed by4:0), with the optional short family1:77
  prefix seen in AA. The September15 Warlock also sends family1:77
  followed directly by4:0, without family2. A second live Warlock report batches
  family1:86 and a compact family2:87 before4:0 (111/137-bit auxiliary records,
  including their sequence words). Each prefix is independently
  validated; other unknown mixed records remain unsupported.
- First pickup in hardware is C12 event 2665 from `992bb471:29:35` (frame 1199),
  followed by main resource pages 0, 4, 4 (1201/1202/1204). They add the selected
  reference, grant Khvostov and equip it. The later event 2280 already contains
  the weapon key; it is not the initiating grant request.

Run AA reproduced lighting without debug injection but hit Baboon after about
20 seconds without an activity reply (controller error `0x68`). Dense C06
traffic suppressed idle client keepalives. The handler now sends a paced empty
S05 status during that traffic. AB stayed connected but stalled on a combined
acknowledgment. AC validated the combined decoder, lighting and pickup without
debug injection, and remained connected through acquisition and firing.

S05 sequence gaps must not be compressed in these capture-backed effects:
family29's `80800463` payload includes an activation frame. Hardware1194 uses
1732 in S05 frame1733; AA incorrectly sent it in frame1464. Effects now preserve
the captured frame as a monotonic lower bound, matching admission serialization.
This is a bounded replay-clock repair, not a general clock codec for every schema.

The handler persists an idempotent grant/equip transaction for raw kind `8e0e`,
public hash `1cba8a98`. The instance key is derived from account and character
identity; an already-owned legacy instance retains its key. A durable receipt
prevents duplicate triggers or deletion from granting it again. References,
item state and equipment are synthesized from the owned DB inventory. Objective serializers
remain capture-backed and triggered by live events. This is not yet a general
sensor scripting implementation. AC verified live acquisition and usability:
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

Run history is in
`progress_logs/2026-09-10-guardian-first-weapon.md`. The required stopping point
is the first gun acquired and fired, not full mission completion.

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
is deliberately outside this endpoint. Family 40 scene commands and several
objective payloads still use bounded capture fixtures. General encounter AI,
mission scripting and reward recovery remain separate work. Intro admission,
cinematic events and mission incidents now bind the selected DB character, but
the first-gun grant still has a capture-specific weapon key/account assumption.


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
