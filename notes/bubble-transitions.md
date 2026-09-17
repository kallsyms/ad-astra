# Tower bubble transitions

The hardware reference is
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
Its `LOG` records Tower launch at 16:24:13, running to the Hangar at 16:25:23,
Amanda at 16:26:03, claiming a ship at 16:26:13, and Zavala at 16:27:08.
These log times are local Pacific time. Both crossings use BAP connection 1;
they do not open another activity connection.

`v2/internal/bap/bubble.go` handles the solo Tower handoff after the existing
join/bootstrap. This is separate from the older replay server. The implementation
retains live references, member records, membership revision, response contexts,
and the authority epoch for the lifetime of the selected-account session.
Takeover begins with the first current-reference update after the initial
40-member membership, so preparatory requests are acknowledged before reaching
a boundary. Waiting until the boundary itself leaves those requests unanswered
on the legacy fixture path.

## Bootstrap liveness

Tower loading can outlast the six keepalive requests covered by the initial
fixtures. `handleSelectedAccount` answers subsequent polls with the existing
empty sensor update and advances its context and clock, even before
`towerBubble.active` becomes true. This applies to standalone Towers as well
as shared instances. The response does not mark the client loaded or inject a
scene; the client must still publish its current reference normally.

Previously this fallback required a shared-Tower room. A slow standalone load
therefore stopped receiving activity responses after the last fixture and
failed about 20.7 seconds later, despite continued client polls and main-stream
heartbeats. The pre-reward build reproduces this failure. Some loads succeeded
because a later membership reply reset the silent interval.

Sensor/header ordering was investigated as an alternative explanation, but
renumbering headers and reordering the late captured payloads did not resolve
the timeout. Those experimental changes were removed. Comparison history:
`progress_logs/2026-09-15-tower-bootstrap-sensor-clock.md`.

The fixed build completed the formerly failing warm load at +46.801 s on
headless a3950x RPCS3; a second launch after returning to orbit loaded at
+47.781 s. Plaza → Hangar → Plaza passed authority, snapshot,
sensor reacquisition and >60 s dwell checks in both destinations, with Amanda
and Rahool visually confirmed. Sanitized protocol verdict:
`captures/rpcs3/analysis/20260915-tower-bootstrap-roundtrip.json`.

## Captured sequence

Frame numbers below are JSONL `frame_order`, not packet IDs.

| Operation | Plaza → Hangar | Hangar → Plaza |
| --- | --- | --- |
| Client abdicate `0x20` | 1094 | 1399 |
| Client abandon `0x19` | 1096 | absent |
| Server membership `0x0b` + claim `0x17` | 1099 | 1402 |
| Client state 4 + current/requested references `0x15` | 1102 | 1405 |
| Client purge `0x1a` | 1103 | 1406 |
| Server purge `0x18` | 1107 | 1419 |
| Server reference membership `0x0b` | 1123 | 1418 |
| Client state 2 `0x15` | 1131 | 1459 |
| Server full membership `0x0b` | 1132 | 1460 |

The pre-crossing state-3 updates at 1053/1373 receive full membership at
1054/1375. Both bubble members are ready before the handoff; after state 2,
only the current member is ready. In this capture, Plaza is index 24 and Hangar
is index 16. The implementation reads indices and hashes from live requests.

Preparation is also present in the recording: requests 975 and 994 receive
full memberships at 977 and 995. The pending index changes from 0 to 16;
index 0 disappears when superseded. The request's optional byte (currently
named `Flags` in the codec) advances from 2 to 3 and is mirrored in each
active member's group-0 version. The server therefore retains only the current
and requested member and preserves the other fields of surviving records.

`0x20` contains a byte followed by three 4096-bit entity masks. `0x19` contains
the same prefix/masks plus a 3-bit signed enum and padding. The claim reply's
masks equal their bytewise union, or just the abdication masks when there is no
abandonment. `0x17` adds an increasing 8-bit authority epoch at the beginning
and ends with the captured authority-kind bits (`a0`, including padding).
The accompanying membership sets the current reference's ordinal to -1 while
retaining its hash and index. `0x18` inserts the next epoch after the first
three bits of the client's purge body. The two replies share an epoch sequence:
1/2 outbound, 3/4 returning. Replaying those first epochs is insufficient for
another crossing.

The server coalesces the optional abandonment into abdication for 100 ms.
This is an implementation scheduling choice, not a decoded protocol constant;
the capture sends both requests in the same short burst. Return traversal must
also work with abdication alone.

## Sensor snapshots

Membership and authority replies alone do not populate a destination. Full
`sensor_auth_update` (`0x05`) streams are sent at 917 (initial Plaza, 10800
bytes), 1110 (Hangar, 9127 bytes), and 1410 (return to Plaza, 10924 bytes).
`bubble_sensors.go` now builds destination rosters from the embedded Tower
scenario catalog. Explicit named defaults enable ordinary NPCs and supply their
animation tasks; other resources can use native schema resets. Captured common
player/cinematic records remain a bootstrap template and are projected to live
identity. **Crossings do not reset those activity-wide records.** Reusing the
Plaza bootstrap's player/cinematic state on Hangar arrival caused bird on return;
omitting those records on travel passed the complete generated-roster round trip.

Scene delivery still waits for native purge/current-reference ordering. Sensor
epochs and sequences are live. The consumer `001d9440` reads epoch8, optional
ownership map, then sequence32; `001df644` handles the record stream. Schema
constructor resets use auth-reset=true/body-present=false, not serialized zeroes.
See [package-sensor-state.md](package-sensor-state.md) for roster coverage,
activation annotations, tests and remaining replay-backed admission work.

## Sensor ownership lifecycle

Dynamic testing exposed a missing return NPC despite successful membership,
claim/purge, snapshot and dwell checks. The sensor stream has a separate
65-slot ownership map. Its consumer `0x1d9440` reads epoch8, map-presence1,
65 enabled bits, then schema `0x80800cf7` (presence, optional count32 and 65
records of optional owner64, optional generation16 and readiness1).
The sequence follows this variable-length map.

**Correction, September17:** hardware frames1099/1402 withdraw the SOURCE
owner: Plaza map3 on the way to Hangar, Hangar map2 on the way to Plaza.
Frames1106/1408 reinstall that source owner with generation2. The old code
mistook this for an arbitrary destination mapping; it only worked for the
Plaza/Hangar pair. Guardian's previous target96→owner3 and target104→owner12
were the same mistake: source Breach map3 and source Divide map12.

The native handler at001d92b4 compares the ownership slot with the current map
slice-set index; its diagnostic strings explicitly say
`authority-over-current-slice-set` and `false - map slice set index %d`.
Slot64 is `authority-over-domain`. Per-sensor +3c is checked against the same
current map accessor in001df7a0. Evidence:
`captures/ps3/analysis/sensor-catalog-20260917/native-owner-excerpts.txt`.

`sensorSlotForBubble` derives the source map slot from the current wire reference
(`index >> 3`, low three bits select a slice). Valid map slots are0..63;
slot64 remains global. Both Tower and late Guardian release handlers use this
rule. No destination-specific ownership table is needed. Reacquisition advances
the selected slot's generation before the new scene. Scene delivery waits for
both current-reference and client-purge requests, accepting either order.

Readiness can arrive as state 3 in the crossing reference pair rather than
in a separate preload update. If the referenced members are not already
ready, the handler publishes their full ready member table before the scene.
It still omits the echoed state field from the crossing membership, matching
the captured envelope. Repeated handler tests cover both purge/current orders
and coalesced readiness.

State 2 must not gate scene delivery. It may require moving out of the overlap
corridor: live-w stayed connected in state 3 there for over60seconds, then
emitted state 2 immediately after moving deeper into Hangar. The memory runner
checks it after its within-destination inspection relocation.

## Schema boundaries

Selected-account requests have an extra four-byte selector **before** their
length-delimited schema data. The historical `Body`/`Trailer` parser split
misnames this: concatenate both fields, read the first word, then decode the
remaining bytes. The bubble handler supports selector zero without changing
that legacy parser contract.

Client authority (`0x80800c56`) and membership (`0x808009ed`) bodies start with
a presence bit. Use `tools/decode_bap_schema_bits.py --start-bit 1` when decoding
their inner structs. World state is `0x80800d9f`; references are `0x80800d82`.
Member entries are `0x80800c6f`. The solo membership has one group in a fixed
20-group array and an optional fixed array of 40 members. Unchanged identity
fields are omitted, preserving the joined account identity.

The post-handoff reference-pair response omits the client's state field. Echoing the entire
client authority blob is therefore not equivalent to the captured response.
Short memberships are 18, 28 or 38 bytes; the state-2 full memberships in this
round trip are 1680 bytes.

## Validation and scope

`v2/internal/bap/bubble_test.go` compares generated membership, claim and purge
bodies with the tracked recording, exercises two complete round trips, and
changes service tokens and request contexts. Full memberships are compared
byte for byte during preparation and in both directions, including all 40
records. Superseded requests cannot grow the fixed member array.

Dynamic GPU RPCS3 verification covers Plaza 24 -> Hangar 16 -> Plaza 24.
The initial implementation could pass protocol checks while leaving Rahool
absent on return. Sensor-owner generation updates, scene delivery after the
client purge, and readiness handling for coalesced crossing reports restored
both destination NPCs. Fresh live-z passed the complete automated memory
route in 150.7 seconds, with one forward input per crossing, both NPC labels,
and both 60-second dwells:
`captures/rpcs3/analysis/20260910-memory-roundtrip-automated.json`.
The preceding live-x evidence also shows both NPCs through both dwells;
its original OCR crop clipped Rahool, while corrected OCR recognizes the saved
image: `captures/rpcs3/analysis/20260910-memory-roundtrip-coalesced-readiness.json`.

Controller-only trial 12 completed both crossings and displayed Roni and
Rahool through the dwells. It required route clarifications and lost RPCS3 to
the container memory limit during the final model decision/cleanup, so it is
not an unattended reliability or clean runtime pass. Evidence:
`captures/rpcs3/analysis/20260910-visual-roundtrip.json`.
The earlier headless smoke without a crossing is historical evidence in
`progress_logs/2026-09-10-tower-bubble-smoke.json`.

Before the initial-scene correction, a failure was observed after a
2312.87-second Hangar stay: returning
reported 24 and received epochs 3/4, the sensor-owner lifecycle and scene, then
showed `bird` and left activity about 0.44 seconds later. The native emulator
remained running. Subsequent short Amanda visits returned successfully; the
cause and duration dependence are unresolved. A later debugger-free short
Amanda return also failed, so a long stay is not required for failure. That run
photographed `weasel` and retained numeric `0xae` in the world manager; do not
conflate it with the earlier photographed `bird`. Evidence:
`captures/rpcs3/analysis/20260910-am3-amanda-return-weasel.json`. See
`captures/rpcs3/analysis/20260910-ak-long-hangar-return.json`.
Luna's Amanda trial reached the NPC but did not complete controller-only return;
its 98 guided decisions are preserved in
`captures/rpcs3/analysis/20260910-visual-amanda-trial.json`.

This handler is scoped to the solo Tower bootstrap. Other destinations and
multi-player authority election still need their own captured behavior.
The available destination sensor snapshots cover Plaza (24) and Hangar (16);
an unsupported current bubble produces an explicit missing-snapshot error.
Unsupported optional identity/reference extensions retain the existing handler
path. The entity-mask first byte and several member fields remain only partly
understood; this implementation does not claim a general entity simulation.

With initial Plaza scene 917 on every reacquisition, fresh live-ar passed the
Amanda/Rahool route in 150.5 seconds: both one-input crossings, both exact NPC
name checks, reviewed models and both 60-second dwells. Evidence:
`captures/rpcs3/analysis/20260910-ar-initial-plaza-roundtrip.json`.
Long controller-only session stability with this correction remains unverified.

The same activity passed a second automated Amanda/Rahool round trip in
151.3 seconds. A third completed both crossings and both dwells through
sensor generation 4 and epoch 12, with both NPC models visible, but exact-name
OCR misread Rahool and rejected it. RPCS3 subsequently paused on the known
NVIDIA `rsx::thread` null-read fault. The fourth trip never started; generation
5 is not verified. Preserve the distinction between two automated passes and
the third protocol-only pass. Aggregate evidence:
`captures/rpcs3/analysis/20260910-ar-repeat-results.json`.
