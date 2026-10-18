# Story mission survey

Current status, October10: use [the story rollout ledger](story-rollout-status.md)
for installed campaign scope, current implementation and native acceptance.
Guardian/City, Restoration, Dark Within and Warmind now have generated serving
paths and later bounded completion/reward/exit proofs. Moon/Mars/Ishtar arrival
proofs do not establish their campaign completion. The September10 sections
below remain historical sensor/bootstrap evidence; their replay/debug-event and
pending-completion statements do not describe current serving behavior.

October 17 presentation work now joins selected dialogue and music sequences to
installed assets and earned mission events. See [mission presentation](mission-presentation.md)
for native playback semantics, durable cue ownership and validation limits, and
the [activity review](../progress_logs/2026-10-17-presentation-pass/README.md)
for coverage. The older statement below about absent dialogue describes the
September 10 prototype; it is not the current implementation. Full retail cue
coverage, speech priority and exact audiovisual timing remain separate questions.

## Current live result (September 10)

**Restoration now advances from RECON THE CRASH SITE to ACCESS COSMODROME
NETWORK after a real Ghost deployment.** The new shared activity instance
correlates the two incidents with the decoded ship sensor, runs an event-based
JavaScript script and emits the authoritative state rows. The next HUD reads
“Descend into the Cosmodrome tunnels and use Ghost to link to the information
hub.” See `captures/rpcs3/analysis/20260910-story/restoration-script-transition.json`
and `restoration-access-network.png` beside it. An independent fresh four-hop
run passed in 100.71 seconds, including the 60-second live-traffic dwell and
next-objective OCR. Both activity sockets shared one instance and stayed open.

The first opening survey saw no enemies, but a later collection survey
visually found humanoid enemies in the Steppes industrial yard. See
`captures/rpcs3/analysis/20260910-collection/steppes-yard-enemies.png`.
The user independently confirmed enemies during subsequent VNC exploration
and reported dying, then becoming stuck at a load boundary. The death cause
and individual incident meanings are not established; see the manual trial in
`notes/collection-survey.md`. Red radar sectors alone are not proof of enemies.
Combat details, darkness-zone progression and mission completion/rewards remain
unverified. Retail scan/dialogue timing is not implemented: the first script
activates the next objective immediately after validated interaction evidence.

For the collection quest candidate, first Dead Ghost pickup, and novel incident
traffic, see `notes/collection-survey.md`. A successful pickup animation is not
proof of an inventory award, quest increment, or persistence.

The `tower-solo-gold` Titan starts at level 2/light 8 with **A Titan Rises /
Retrieve Your Ship** and **Legend of the Titan / Early Days**. Claiming Amanda's
ship works and changes the UI to **Nothing Left but the Fall / Talk to Zavala**.
The next captured mission is Restoration. NVIDIA descriptor crashes prevented
normal Zavala interaction, so the story runs explicitly dispatch Amanda and
Zavala quest bundles through `/debug/events` in orbit. The resulting level-3 UI
and selectable Restoration node validate those resource updates, not normal
vendor completion or persistent quest progress. Relogging still loses this
quest progression: login projection does not apply `quest_progression_debug`.

All runs use the custom headless RPCS3 build on `a7950x`, with game patch manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Menus use deterministic inputs. In-world surveying uses `gpt-5.6-luna`, fast
service tier, low reasoning, one resumed conversation. See the chronological
`progress_logs/2026-09-10-restoration-launch.md` for failed and successful runs.

## What the startup fix supplies

The arbitrary Venus experiment is preserved at commit `6112513` and local branch
`research/arbitrary-activity-load-20260910-preserved`. Restoration selector
`08c395f3cf0b10f4b3a6a406` now chooses its own profile in
`v2/internal/bap/restoration.go`: activity 163, scenario
`act_cosmo_m0_5_hangar`, 22 bubbles, insertion reference 56, spawn `2ea8fb98`,
checksum `31429b32`. Exact experimental selectors remain available.

Primary and secondary connections have distinct tokens and capture-backed
membership/authority state. The secondary gets the 30,863-byte scene. Client
`0f` receives ongoing `05` liveness responses, with monotonic sequence/context
rebasing across slow loads. The primary's two 43-byte `06` messages are distinct:
`4786c0e0:12:5` with the stream-start bit set is initial sensed state; with that
bit clear it is player readiness. Treating both as an already-sent startup
fixture suppressed the player-ready response and left the game loading.

Run H isolated two missing server updates:

- Reference frame 2221's three primary `05` packets (732/68/58 bytes), plus
  secondary frame 2222, released the first-person player into the Steppes.
- After reference-48 admission/membership, primary frame 2286's three `05`
  packets (22/363/750 bytes) activated the first objective and white diamond.

Fresh run J reached first-person play and the opening objective without raw
activity-packet injection; the quest prerequisite bypass remains. See
`restoration-automatic-startup.json` and `restoration-automatic-objective.png`
in the evidence directory.

These responses are now tied to player-ready, authority and membership requests,
not a timer or the count of arbitrary requests. Secondary initial readiness uses the 19-byte `d7f68da0:1:30` report; counting
fragments failed when RPCS3 coalesced them differently. This remains a narrow
capture-backed bootstrap, not a general sensor/state implementation. Reference indices 56 and 48 in this trace are
insertion/world references of kind 1, **not decoded physical bubble numbers**.
The older verifier/route fields still call them `bubble`.

## First interaction: exact hardware/live match

Reference: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
and the neighboring human `LOG`. The capture records Restoration launch at
16:29:17, loaded/quest at 16:30:05, Ghost deployment near 16:30:55, darkness at
16:33:30, and the end timer at 16:36:54.

At the live crashed-ship prompt, holding Square deploys Ghost. The client sends
secondary `12` incidents with 17- and 62-byte schema bodies, followed by a
78-byte `06` beginning with **`d7f68da0:4:52`**. That entire 78-byte sensed body
is byte-for-byte identical to reference connection 3, frame **2637**. Incident
bodies differ in live identity/counter fields, but have the same sizes and
structure. These are selected-account inner kinds, not outer BAP IDs.

Reference primary **2642** clears waypoint sensor `1200a031:32:1`; primary
**2646** and secondary **2644** contain further authoritative updates. The
initial survey stalled here because the inputs were unhandled; the new scripted
transition now emits those state rows, primary 2652, and the next-objective rows
at 2840 with live tokens, epochs and sequence numbers. Baseline evidence including
payloads:
`captures/rpcs3/analysis/20260910-story/restoration-ghost-interaction.json`.

The reference also performs an authority/membership handoff at 2522–2613 and
opens a third activity connection at 2567, **before** the matched Ghost incident.
The live run did not perform that handoff. Its precise hosting role and trigger
are not decoded; do not claim that Ghost directly opens this connection. The
current implementation rejects a third Restoration activity socket explicitly.
It must be understood before replaying the rest of the mission as if only two
independent streams existed.

## Sensors: established model and limits

Sensors are **typed, content-registered state endpoints**, not exclusively
geometric trigger volumes. A sensed input may report local state or an action;
authoritative updates can assign player state, update objectives, or distribute
other content state. This does not yet identify every class or prove that the
server must simulate enemy AI. Local content already drives movement, interaction
prompts and Ghost animation. Ownership and authoritative mission/encounter state
still need server mediation, even in this solo mission.

Server `05` framing: epoch, optional 65-slot ownership/readiness map, sequence,
stream-start flag, then length-delimited records. Each identifier comprises a
32-bit key, biased 7-bit variant, and biased 16-bit index. These are resource
identifiers, not names such as “enemy” or “volume”. Client `06` has a different
grammar: the first identifier starts after 11 bits; its payload has no matching
`05` record-length prefix. The Go story decoder now handles complete family-4 records and their sequence
tail, including multiple records; unsupported mixed families are rejected as a
whole. Other families still only have an identifier-level survey decoder.

Native `0x001df644` resolves typed keys through `0x0027a1f8 -> 0x00155c50 ->
0x00e23548`. Runtime registry resources resolve a sensor handle at `+0x104` via
`0x0020f368`. The sensor stores sensed schema at `+0x08`, authoritative schema
at `+0x0c`, and activity association at `+0x3c`. Unknown records can be skipped
by length. The authoritative consumer decodes reset/presence and schema state;
sensors with a sensed schema have additional client-state/counter handling.
Do not blindly echo `06` as `05`.

`tools/rpcs3_sensor_catalog.py` resolved **351 sensors in 17 schema families**
from the live Restoration registry; 178 other registry resources did not resolve
as sensors. Durable inventory:
`captures/rpcs3/analysis/20260910-story/restoration-sensor-catalog.json`.

| Variant | Sensed schema | Authoritative schema | Live count | Established interpretation |
|---|---|---|---:|---|
| 1 | `80800357` | `8080071e` | 28 | Bidirectional; movement/interaction-correlated deltas |
| 3 | `80800830` | `808004fa` | 23 | Bidirectional; varying local-state reports |
| 4 | `80800387` | `808007d9` | 107 | Includes the exact Ghost interaction report at index 52 |
| 5 | none | `808029a1` | 104 | Authoritative only; semantics unresolved |
| 12 | `80802c30` | `808022a5` | 32 | Includes player readiness; schema contains state and an opaque 64-bit field |
| 15 | none | `808008d0` | 1 | Common 41-bit delta updates nested field-5 counter; counter meaning unresolved |
| 28 | `808005c3` | `808006eb` | 15 | Bidirectional; local-state reports |
| 29 | none | `80800463` | 14 | Authoritative only; semantics unresolved |
| 32 | none | `80802a1b` | 9 | Verified objective waypoint array with 3D positions |

Remaining families are retained in the inventory. Type 34 is a dynamically
schema-tagged value, not a fixed opaque integer. Native `0x00e45604` reads an
optional schema handle via `80800046`, then decodes that schema at object+0x10.
The Ghost report carries `80802021` (bool and biased int32) followed by
`80802a74` (three pairs of biased int32 and float32). Its final sensed sequence
is 2. `v2/internal/bap/story_decode.go` validates the complete 78-byte body.

Incident schema `8080097d` has a 5-bit event count (maximum 25), 12-bit IDs,
an optional group of up to 25 uint32 arguments, and a 9-bit payload byte length
(maximum 500). The Ghost pair has IDs 2934 and 2805, with opaque payloads of 13
and 58 bytes. These payloads are not yet assigned guessed event field names.

Type-13/aux-0x80 vector3 and observed type-35 64-bit decoding remain in
`decode_bap_schema_bits.py`. Type 35 is not universally fixed-width: native
`0x00e45664` selects a schema using runtime state. The Python fallback is only
validated for the observed family-12 payloads.

`tools/analyze_story_waypoints.py` strictly decodes the observed family-32
field-8 delta: ten waypoint entries, including source/target typed references,
kind/mode and float XYZ. It rejects other delta shapes. Reference changes:

| Frame | Sensor | Change | First nonzero marker XYZ |
|---:|---|---|---|
| 2286 | `1200a031:32:1` | First crash-site objective | `[-83.913254, -651.806091, 8.775662]` |
| 2642 | same | Clears after Ghost report | none |
| 2840 | `1200a031:32:4` | Access Cosmodrome Network (verified live) | `[-15.683627, -706.174500, 0.868348]` |
| 3265 | same | Clears/state 0 | none |

These are **server marker targets**, not validated player landing positions.
Four canonical changes decode; 30 other family-32 deltas remain unsupported.
The authoritative snapshot at frame 3640 adds 100 records near the logged
first darkness-zone entry. That correlation is not an identified spawn command.

The broader capture inventory (`hardware-sensors.json` beside the other evidence)
parses all 1,343 server sensor packets across Restoration connection 2, The Dark
Within connection 9, and a subsequent Earth mission connection 13 (title not
verified). No selected-account kinds `07/26/27/28` appear there. Their absence
does not imply all mission logic is local: authoritative sensor deltas continue
throughout play, and secondary/hosting connections also matter.

## Current implementation and remaining verification

The September17 adapters extend this opening survey through the network scan,
private Dock admission, squad state reports and mission completion. The Warmind
has a separate event-driven adapter using the same instance/outbox runtime.
Owned quest advancement, XP and deferred reward delivery are implemented and
tested; these are separate from client encounter simulation. See
`restoration-mission.md`, `warmind-mission.md` and `mission-scripting.md` for
the current implementations and their live validation limits.

Both missions now launch normally in isolated live trials. Restoration's ship
interaction is verified again, but full live mission completion remains pending.
Remaining work is to verify each later interaction, enemy activation, bubble
boundary and reward publication; reconstruct initializer dependencies beyond
sensor roster coverage; and implement explicit reconnect/resume lifetimes.
Durable script state/outbox alone does not recover the client socket handshake.

Package catalogs and typed annotations can describe squad-to-AI-objective
bindings, but names alone do not supply the members, dynamic object arguments
or activation state. See `mission-initialization-review.md` for the scoped
constructor/binding experiments. Capture-backed entity serializers remain
where a typed replacement has not been verified.

## Deterministic revisits

`tools/rpcs3_mission_route.py` replays ordered measured poses with executable
UUID, exact activity selector, fresh activity traffic, guarded actor/physics
writes, bounded controller inputs and optional objective OCR. Actor and physics
lookup now discover the live entity slot and validate its owner, instead of
assuming Tower's allocation. Both following-camera mode 0 and story mode 4 are
supported. Physics ownership comes from the entity table, not an accessory slot.

`tools/input_examples/routes/restoration_opening_revisit.json` contains measured
facility-road, cave-junction and **Deploy Ghost** approach poses. The first two
passed a live two-hop replay in 18.56 seconds; all three passed in fresh run J
in **25.77 seconds**, including OCR verification of Deploy Ghost. The first
three-hop attempt reached the prompt but full-frame OCR missed its text; the
route now checks a cropped HUD region. See `restoration-revisit-result.json`. The ship pose is
`[-79.352333, -653.929626, 6.629634]`, yaw/pitch
`[2.282483, 0.000000193]`. It stops at the prompt; Square is a separate action.
A hop pass or deployed Ghost is not objective completion.

Visual checkpoint history, measured poses and explicit nulls where actor lookup
was not yet available are in `restoration-waypoints.json` beside the evidence.
The crash-site transition is now verified at the same measured ship pose.
`restoration_ghost_transition.json` adds a five-second Square hold, navigation
mode, next-objective OCR and a 60-second live-traffic dwell. It tests this first
transition, not whole-mission completion. A normal input after a pose write is preferable to landing beyond
a trigger's entry condition.
