# Spinmetal state probes — September 11, 2026

Work in progress; no Spinmetal visibility control has been identified.

Reference: `captures/ps3/traffic/20260911-192704/`, captured with
`progress_logs/patch_manifests/ps3-capture-update-ca/EBOOT.1.24.ca.p2p-keylog-20260911.patches.json`.
The relevant events are Patrol primary connection 2 at 19:50, Steppes host 3,
and Mothyards host 4: join frame 5186 at 19:50:51, destination frame 5323 at
19:51:07. Earlier Tower and later activities were excluded. Pickup was world
frame 6696 at 19:54:11 (see the separate PS3 Spinmetal reference log).

RPCS3 custom remote build in container `d1-bubble-20260910b` on `a7950x`,
Xvfb display :99. Client provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client patches. Temporary runs are `spinmetal-visibility-a` and `-b`
under ignored `.d1/runlogs/`.

## Comparison and completed run A

Mothyards destination has the same 341 identifiers, with 13 differing
payloads, all in `a2f66e1a`: variant 1 indices 6,7,9,14,16,18,20 and variant 3
indices 8,10,15,17,19,21. Durable exact diff:
`captures/rpcs3/analysis/20260911-collection/mothyards-spinmetal-sensor-diff.json`.
Reference primary Mothyards has 267 records; our shared mission-derived
primary scene sends only 21 in family `4786c0e0`, so 246 records are absent.
Initial Patrol primary snapshots differ in four payloads; Steppes world in
eight. These are differences, not established collectible fields.

Ownership maps enable the same slots (0 through 21 and 64), with generation
1 initially; both disable and reenable slot 7 at generation 2 on crossing.
Owner identity is rewritten for the live session. S02 world globals is
identical (`a164000000`). S01 global activity differs and needs semantic
comparison; S12 also has a later primary update in the reference.

The full four-hop route `tools/input_examples/routes/cosmodrome_patrol_ps3_spinmetal.json`
passed in 62.393 seconds including a 30-second Mothyards dwell. All nine wire
handoff checks passed. Both measured reference spots were visually empty.
The user confirms the first PS3 node was on the ground at the rusty panels.

Using the opt-in `-patrol-sensor-probe-file` flag, after entry:

- `ref13-a`: sent the 13 differing destination records; neither location
  showed a recognized node. Last screenshot of the follow-up two-hop route
  overlapped a revert, so it is not clean evidence for that setting; the
  initial spot-02 screenshot and spot-01 screenshot precede the revert.
- `revert13-a`: restored the original 13 records.
- `primary246-a`: sent the missing 246 primary records. The client displayed
  “PATROLS AVAILABLE,” demonstrating a visible response to this update.
  Neither saved spot showed Spinmetal.
- `combined13-a`: reapplied the 13 destination changes with those primary
  records retained. No node at either spot.
- `pre-pickup-21` and `pre-pickup-24`: sent the actual short world deltas from
  reference frame 6633, roughly ten seconds before pickup. No node at spot 01.
- `post-entry-family4`: sent the 15 observed variant-4 records in `00b02852`
  and `bdf9e3c6`. No recognized node at spot 01.
- `primary-time-a`: sent the primary clock-like record from frame 6685.
  No node at spot 01.

Later probes are cumulative. These negative observations do not prove the
records irrelevant: initialization timing, applicability, dependencies, or
unmapped entities remain possible. No fake inventory grant was used.

## Next comparison (run B)

The diagnostic now supports `phase:"scene"` for role 3 only, replacing the
initial Mothyards destination S05 body before live re-enveloping. Run B uses
all 341 records from reference frame 5323 to test initialization timing.
Result pending. Ordinary server behavior is unchanged unless the diagnostic
file flag and a matching request are supplied.

Run B completed: all 341 reference world records were sent during the
initial handoff (server log confirms `reference-initial341-b`, 32,489 bytes).
Four-hop route passed in 62.326 seconds; both spots remained visually empty.
All nine handoff checks passed. The scene-init-only test did not reveal nodes.

## Global descriptor mismatch and run C

Decoding S01 with static schema `0x80800b8f` found a concrete cross-activity
leak: live Mothyards compact state retained `act_cosmo_m1_dome_a`, index 165,
from the shared Dark Within fixture. PS3 Patrol uses `patrol_deltas_com01`,
index 90. After crossing, live S01 also retained insertion 56 and its old
spawn hash; hardware updates these to 48 / `a9276ae3` on all three streams.
The activity-resource checksum remains role-specific and must be preserved.

`patrolMothyardsGlobal` now projects Patrol's compact identity during host
preparation and updates the insertion reference on crossing. It preserves
clocks, checksums, and the primary's variable map. This is scoped to native
Patrol. A fixture test validates the projected state against the independent
captured Patrol shape guard. Run C tests this correction with ordinary S05
records, without the 341-record diagnostic. Runtime outcome pending.

Primary global variables also differ: key `13bde3ae` and `039c3505` are true
in the new PS3 capture versus false in our baseline. The former contradicts
the old corpus-limited claim that the first eight common booleans had never
been observed true; its meaning remains unknown. The latter already has
provisional progression semantics. Neither is yet a collectible control.

Run C: full route passed in 62.258 seconds with all nine handoff checks;
no Spinmetal at either spot. Additional cumulative probes (15 family-4,
246 primary, 13 differing world records, then the two S01 booleans) also
showed no recognized node. The combined route passed in 16.918 seconds;
the global-flags route in 16.795 seconds.

Read-only runtime validation with the existing `rpcs3_sensor_catalog.py`
resolved 598 live Mothyards sensors. All 15 `bdf9e3c6` / `00b02852` family-4
state objects changed from leading bytes `0000000000000000` to
`0000000101000000` after their exact reference S05 updates. This proves those
specific authoritative fields were applied, not merely sent. Decoding schema
`808007d9` after the two record prefix bits yields integer 1, bool true, an
invalid/default typed reference, and an empty dynamic-value array. These
fields still have no established gameplay names. No raw memory dumps are
tracked.

S00 destination entity mask is also exactly identical (1536 bytes: 1473 zero,
62 ff, one 0f). No UDP packets appear during 19:50:00–19:54:20 in either the
working snapshot or the finalized original pcap. The same capture later
contains the separately documented Vestian peer flow. This narrows the
observed capture but does not independently prove the capture vantage saw
every possible transport.


## 21:20 addendum: run D and decoder correction

Run D injected the missing 246 primary records during the initial crossing,
appended to the 21 live common records. The route passed in 62.496 seconds;
neither reference spot showed Spinmetal. The run also exposed a late descriptor
regression: host membership replay sent the old insertion 56 after the crossing
had sent 48. The worktree now projects according to the current crossed state
in that later path too. D used a live S01 correction for its subsequent probes;
it did not contain that latest code fix.

Correcting the generic schema decoder's two native scalar arrays (`808040b9`,
24 presence-bearing 7-bit elements; `8080411b`, 24 presence-bearing 6-bit
elements) allowed full family-3 records to align exactly. Authoritative schema
`808004fa` ends at bit 227 after the two wrapper bits. Four subsequent flags
are [1,0,1,1], then sensed schema `80800830`, then a 32-bit sequence of zero.
All six differing reference/live pairs end exactly at bit 4601. The old scalar
interpretation shifted every field after those arrays. The new Python test
checks all 12 complete records from the durable sensor diff.

D then sent only the authoritative portions of the 13 world differences,
retaining the client's reflected state. The route passed in 16.859 seconds,
with no recognized node at the truck. After setting all three S01 worldserver
timestamps to the corresponding PS3 values and changing common
`4786c0e0:16:3` field 7 to 34132, both reference screenshots were still empty
(route 16.857 seconds). These are cumulative experiments, not independent
attributions. At 21:11:38 the client returned to Orbit for inactivity; the
21:14 screenshot explicitly says so. This was not an observed Baboon error.

The active kind table independently resolves pickup index 1594 / encoded
`863a` to Spinmetal, public hash `abc94391`, definition tag `80a6136c`.
Small provenance and the exact table entry are preserved in
`captures/ps3/analysis/20260911-spinmetal/item-kind-resolution.json`.
The PS3 counter 13 -> 14 is therefore a Spinmetal stack increment, not merely
an unnamed material-like counter; it does not establish a sword-quest drop.

Read-only headless analysis of **program EBOOT.1.24.elf** in project `destiny`
was independently checked via executable SHA256: `c0961b92...` as above.
A concurrent P2P investigation found a different stale program in that project;
do not infer that all programs there have the same input. Raw PPC confirms
`00c082d0` reads family-16 resource +5cc; caller `003a4ba8` uses the value in a
weighted choice with LCG constants 19660d/3c6ef35f. The selected objects are
not yet named. This does not establish a Spinmetal RNG seed.

Run E tests only the common record's 32-bit field 7 from the first bootstrap,
preserving every other payload field and the live framing. The same value is
preserved through crossing. It also contains the late S01 projection fix.
Outcome pending. This remains an opt-in diagnostic, not default world logic.

## 22:08 addendum: runs E and F, negative results and capture position

Run E's four-hop route passed in 62.622 seconds with all nine handoff checks.
The late S01 projection fix retained Patrol activity index 90 and Mothyards
insertion 48 / spawn a9276ae3 through the subsequent membership update.
The field-7 value 34132 was independently read at the common family-16 state
+4c4 (resource +5cc). Neither Spinmetal reference showed a node.

Run F used ordinary bootstrap values. In the actual PS3 incident 6696,
payload bits 460..555 decode as float32 XYZ
[-277.4079284667969, -684.7291259765625, 7.787230014801025]. The equivalent
Dead Ghost payload position lies about 1.814 m from its recorded player root,
so these should be treated as event/object-associated positions, not player
landing coordinates. The Spinmetal position lies about a metre behind the
first saved emulator view. Looking there explicitly, then stepping back to
look at the ground, still showed no node. Holding Square for two seconds
produced no C12 event 1504. A steep camera pitch of 0.85 caused the route's
post-write actor finder to reject its fixed head-height assumption; the write
had occurred. Controller look input recovered the pose finder. Do not count
that route as a successful guarded replay.

The reference S05 header counter advances about 10 Hz and stays one behind
primary family-15's field-5 counter in the sampled periodic updates. Native
001d9440 passes it as r4 to 001da358, which stores it at context +38 alongside
receipt-time fields. This supports a timing hypothesis, not a named timer or
spawn rule. F tested 120 seconds of matching 10 Hz counters on all three roles
(90 diagnostic responses) without a visible node. Then sending the entire
341-record reference world snapshot live also failed to reveal a node.
The first 224 bytes of 270 sampled area-state objects remained identical;
that limited sample does not establish that every larger state was unchanged.

The native registered-interactable list at *01ad704c contained five entries in
Mothyards, none near either resource reference. A jump to the first entry at
[-258.915680, -828.801025, 8.362651] showed a wall terminal. The other four
entries are unidentified. List registration alone does not establish usability,
and this list may not cover every possible interaction mechanism.

The first ordered-world-update attempt never applied a probe: the client had
already returned to Orbit for inactivity. Its subsequent zero-entry list is
an Orbit observation, not evidence that the attempted timeline removed objects.
A same-session Patrol relaunch reached the Launch card but did not launch after
two presses. F was stopped; G starts a fresh server/emulator pair. G will test
all three changed family-16 field-7 values from initial bootstrap, preserving
all other fields. The visibility controller remains unidentified.

## 22:21 addendum: matched G initialization and ordered-update test

The first G attempt accidentally used a new level-2 database; Patrol was
locked, so that attempt supplies no in-world evidence. The matched retry uses
an SQLite backup of F's level-17 character database and the same custom binary,
container, boot ELF, and patch manifest. Startup requires DISPLAY=:99,
QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms, and stack limit 65536.
No hardware PS3 processes or capture services were stopped.

The three field-7 values from connection 2/frame 4685 are 14236, 3089, and
34132 (0ec11855:16:180, 0ec11855:16:182, 4786c0e0:16:3). The probe preserves
all other bits. Exact records and fixed framing are in
`captures/ps3/analysis/20260911-spinmetal/bootstrap-choice-records.json`;
a Go test checks the three values and exact projection back to the capture.

Matched G's three-hop route to a moderate-pitch ground view passed in 54.680
seconds; all nine Mothyards handoff checks passed. No visible Spinmetal at the
confirmed pickup position. The new read-only `rpcs3_interactables.py` returned
the same five definition/type/position entries as F's prototype. Durable
positions are in
`captures/rpcs3/analysis/20260911-collection/mothyards-registered-interactables.json`.
A read-only search of 133,103,616 mapped guest bytes found no exact float32 X
matching -277.407928; that does not rule out relative/quantized placement data
or establish that the incident position is the resource's static placement.

The ordered trial includes 26 nonempty destination S05 bodies between initial
scene 5323 and pickup 6696, excluding reflected player family eaaf16e2. Several
frames contain multiple S05 bodies, so diagnostic IDs include both frame and
captured sequence; frame alone would silently skip later bodies. Delays are
compressed to one second after each consumed request, with live envelope
counters. Periodic melee input prevents inactivity. Outcome recorded below
when the complete sequence finishes; this is not a natural-timing replay.

## 22:44 resolution: activation controller isolated and clean pickup verified

The completed 26-body G timeline raised the registered interaction list from
5 to 20. The new objects were seven `80ccbef3` and eight `80aaae28`, both type
`808034a1`. No node appeared at the original PS3 ground coordinate. Inspecting
one of the seven `80ccbef3` objects at [-297.252869, -725.674744, 5.490839]
showed **Collect Spinmetal Leaves**. A Dreg killed the character before the
first harvest could complete; no collection was recorded from that attempt.
The character respawned successfully. The eight other objects are not yet
visually identified here and must not be labeled as chests solely by analogy.
The injected S12 3024 incident did not change the 20-entry list; the nodes
already existed before it was sent.

The seven `bdf9e3c6` family-4 authoritative states use schema `808007d9`.
Their 93-bit observed form has both wrapper bits set, biased int32 at bit 2,
boolean at bit 34, an invalid typed reference, empty dynamic arguments, and
no sensed block. Native state inspection verified the boolean writes. Initial
full-record restoration and a same-counter boolean change did not remove
objects. On index 3, counter 2 / false removed exactly the node at
[-326.491394, -547.263916, 8.932467]. Counter 2 / true did not recreate it.
Counter 3 / true created one at [-353.512695, -573.127686, 10.744963].
The compact A/B lists are tracked as
`captures/rpcs3/analysis/20260911-collection/spinmetal-state-toggle.json`.

The latter node's route passed in 8.788 seconds. A short Square hold did not
complete the action during degraded rendering; a later 12-second wall-clock
hold did. G emitted C12 `[1504,2677]` at frame 3646 / 22:31:45.627. The
74-byte payload's bit-460 float XYZ is exactly the node entity's position,
not the player's root two metres away. The node disappeared visually. No
corresponding main inventory update followed. A transient game render slowed
substantially and produced RSX CFG rejection messages, but PINE/controller
angle changes and BAP traffic continued; it was not an established total
emulator freeze. Screenshots and event/pose evidence are tracked beside
`spinmetal-live-pickup.json` in the collection analysis directory.

The hardware capture independently validates the exact tested transitions:
connection 4/frame 7038 counter 2 / false and frame 8076 counter 3 / true,
both index 6. They occur 61.6 and 251.0 seconds after pickup, respectively.
C06 at 7035 reports state 1 / enabled=false before the disable; 7040 reports
state 2 / false afterward; 8080 reports state 3 / true on reactivation. The
sensed placement-like integer changes 17 -> 10, while its words accumulate
00020000 -> 00020400. Other reports similarly match their selected index's
bit. This is evidence for local placement selection/history and a server
lifecycle, not a universal timer or a quest counter. Exact rows are in
`captures/ps3/analysis/20260911-spinmetal/activation-lifecycle.json`.

Clean H removes all speculative choice/timing/global-state/incident overrides.
It uses the same F character DB backup, ordinary Patrol bootstrap, and only
one captured 28-byte fixed S05 body (`bdf9e3c6:4:3`, counter 1 / enabled=true)
after crossing. Its route passed in 54.704 seconds, with all nine handoff
checks. The live catalog contained the five baseline objects plus exactly one
Spinmetal at [-396.218323, -597.832092, 9.281136]. A 13.193-second route
including a six-second Square hold collected it and emitted C12 `[1504,2677]`
at frame 1952. The event position again exactly matches the node. No
corresponding inventory update followed. Clean proof and exact diagnostic
request are in
`captures/rpcs3/analysis/20260911-collection/spinmetal-clean-activation.json`.

`tools/patrol_sensor_probe.py` now supports `--change-counter` and `--enabled`
for only this bounded 93-bit Mothyards Spinmetal form. Its codec test checks
the real hardware off/on payloads and rejects unsupported forms. Activation
records, lifecycle rows, node catalogs, and the two meaningful screenshots
are durable; no raw memory dumps or game binaries were added. Full v2 tests,
the schema-array test, the probe tests, and `git diff --check` passed.

The cause of missing Spinmetal is identified: the server sends the initial
inactive state but omits subsequent family-4 activation/lifecycle updates.
The probe is not a production respawn controller. Harvest inventory credit,
duplicate handling, and quest-specific rare drops remain separate work.

At shutdown, H had 105 seconds of post-harvest trace without a main inventory
update. The emulator and only our test server were stopped; PINE confirms no
RPCS3 process remains. Active G/H probe request files were renamed to disabled
evidence copies. No PS3 capture/MITM process was stopped. The observed H
landing/action route is checked in as
`tools/input_examples/routes/cosmodrome_patrol_spinmetal_observed_h.json`;
its placement must be checked against a live catalog before reuse. Its route
schema validation and final probe-codec tests passed. No changes were staged
or committed, preserving the surrounding user/prior-agent worktree.
