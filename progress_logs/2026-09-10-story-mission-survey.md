# 2026-09-10: story mission survey

User requested natural quest progression into the next story mission, enemy
spawn observations, wire/sensor comparison against hardware, and deterministic
multi-hop objective routes. Work is ongoing; do not treat this log as a mission
success report.

Read current server/bubble/world-driving/packet/architecture notes before run
history. Existing June20 spawn analysis has broad human LOG timestamps but no
individual-wave gameplay video. Current fresh tower-solo-gold Titan is level2,
light8, A Titan Rises / step7 Retrieve Your Ship and Legend of the Titan / Early
Days. Earth nodes were grey and did not select; Restoration is the next mission
in captures/ps3/traffic/20260616-161919/LOG after Amanda and Zavala.

Owned remote container d1-bubble-20260910b, Xvfb:99, custom /run/bin/rpcs3
SHA4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd.
Same signedmanifest ELF as bubble work, provenance:
progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json.
D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1, MALLOC_ARENA_MAX=4, stack65536,
nofile65536. Local live-a server used .d1/bin/d1-v2-bubble-freshscene,
LAN192.168.1.196 listeners and fresh SQLite. Raw evidence under
.d1/runlogs/story-20260910. Title/menus used deterministic rpcs3ctl pad inputs.
The cursor helper misdetected the moving/panning Director screen and timed out;
its remote process was checked and finished before manual inputs resumed.

New tools:
- analyze_story_sensors.py: strict envelope/header/map/record framing from Tower
  consumer, applied across Earth missions. Keys/type-code/index and opaque
  payload digests retained; no speculative enemy-type labels.
- rpcs3_mission_route.py: record poses and replay ordered guarded memory/controller
  hops, activity selector/UUID/bubble checks, checkpoint OCR, new evidence files,
  controller cleanup, no automatic mission-completion claim.
- tower_retrieve_ship.json: measured Hangar boundary + Amanda inspection and
  interaction poses. Initial full-image OCR false negative retained; cropped
  exact-name check passed on replay from Amanda. Crossing had succeeded.
- rpcs3_visual_drive.py objective-survey mode: same Luna fast conversation,
  per-objective/marker checkpoint observations paired with hidden parent-read
  poses; configurable initial bubbles and required activity selector. Prepared,
  not yet live-used at this log point.
- rpcs3_tower_setup.py --stop-at-orbit for deterministic mission prelude.

Live-a normal Amanda interaction at [110.50772857666016,65.60070037841797,
0.006929516792297363], yaw0.10973295569419861,pitch0. Claim generated request
frame724 payload038896800180008000004400 matched hardware1278. Server sent
p0/p4 then completion frame727, payload00c8038818000003f0. Screenshot showed
Arcadia Class Jumpship and Nothing Left but the Fall / Talk to Zavala.

Return single-forward crossing reached Plaza, but the next relocation to spawn
was unverified because RPCS3 paused with its known NVIDIA rsx::thread null read
at0xf0 (PC0x72d02e959852). Stopped containerPID80802 and serverPID74767. No
Luna driver had started. Preserved failed memory-write evidence; no retry while
paused. Live-b copied the SQLite through SQLite backup into a fresh trace dir
and restarted custom RPCS3 PID82999. Relogged quest UI reverted to Retrieve
Your Ship despite quest_progression_debug metadata describing Talk to Zavala.
Code search confirms the generated handler writes diagnostic progression JSON,
while selected-character login projection does not consume that marker.

Hardware analyzer parsed all399/376/568 server sensor rows on conns2/9/13
(Restoration, Dark Within, subsequent Earth story). No script_state/event/update
kinds26/27/28 in those connections. Client sense counts1020/1444/1253. Shared
record4786c0e0:15:0 changes mostly as41-bit deltas; its meaning is not yet known.
Reset snapshots contain73/62/77initial records, plus later100/117/124record
snapshots. Other record families differ by mission. Do not infer that the lack
of named script_event packets proves all progression is local: opaque sensor
records change throughout play.

Read-only ELF disassembly: consumer1df644 resolves schema808004b1 record keys
through27a1f8/155c50, checks object+3c against current activity, reads schema
handles at object+0c and+08, and decodes two conditional payload branches using
1db34c. Unknown/non-current keys can be skipped using the record bit length.
This supports typed, content-registered state endpoints, not a universal
proximity-sensor model. Actual class-name/schema mapping is still missing.

## Addendum: guarded routes and Zavala implementation

Live-b full tower_retrieve_ship.json (three hops) passed in26.13s, normal ship
claim was repeated, then two-hop return/Plaza route passed in21.48s. Luna fast
used one thread01a08daa-3b78-7662-959e-8b13a6d08759 for27 decisions, reaching
Vanguard room approach [0.1172818318,67.7786483765,-6.6483750343],
yaw1.662300706,pitch0. It did not interact with Zavala. At347.74s the harness
stopped on PINE paused; renderer again faulted reading0xf0 (NVIDIA module
PC0x7a6ed4f59852). This was not a photographed Destiny disconnect. Recorded
landmarks are visual-agent observations, not verified mission objective changes.

Stopped ownedPID82999/server75248. Added capture-backed normal Zavala turn-in
038889802380007fffffff00: hardware1613p0,1614p4,1618completion. Only the
captured Titan after the Amanda marker is accepted; repeat/out-of-order calls
send no resources. Integration test compares the entire captured response,
rewritten live parent versions and completion context. Quest persistence remains
diagnostic-only; this does not fix login reprojection. All Go tests and14Python
tests passed. Restarted PID86165/live-c with new .d1/bin/d1-v2-story. Menus remain
deterministic. No game executable patch added.

Sensor analyzer now calls the stream flag stream_start rather than reset:
1df674 sets the consumer active byte, but clearing/reset semantics are unproven.

## Addendum: live-c retry and live-d Restoration launch

Live-c route initially stopped at Amanda because direct python3 lacked Pillow;
no quest claim was attempted by that route. Added inline uv dependencies and a
pre-write OCR dependency check. Resuming from Amanda through uv passed16.65s.
Normal ship claim again produced Talk to Zavala. The three-hop return/Plaza/
Vanguard approach route passed27.91s. Resumed the same Luna thread (fast/low):
two decisions, then the same NVIDIA rsx null read0xf0 atPC0x7d54e4f59852. It
stopped before interacting, with no runtime proof of normal Zavala turn-in.
Stopped PID86165 and server77313.

Live-d (RPCS3 PID88037) deliberately separates launch diagnosis from normal
quest progression. Deterministic title-to-orbit passed. Two existing /debug/events
quest_progression_bundle dispatches (Amanda then zavala_restoration), no generated
completion, advanced the live UI to level3 and Restoration. Exact request bodies
and responses are retained in captures/rpcs3/analysis/20260910-story. This was a
prerequisite bypass; it is not normal gameplay completion or a persistence fix.

Normal Director controls selected Restoration and launched at1789084563.037251.
Live selector08c395f3cf0b10f4b3a6a406 exactly matches hardware1885. Activity joined,
then left at1789084569.569 (about6.5seconds); photographed urchin / You do not
have access to this activity. Emulator stayed running. First global-activity row
live198 is Venus index184/scenarioact_venus_m02_southern_tides, bubbles29,
insertion80, spawn bac57d4b, checksum31a42294. Reference1928 is Restoration
index163/scenarioact_cosmo_m0_5_hangar, bubbles22, insertion56, spawn2ea8fb98,
checksum31429b32. Server logs explicitly select Venus-silent handling for client
11/15. Do not call this an enemy-spawn failure: world entry never occurred.

Preserved compact wire/sensor comparisons, measured poses, both Luna summaries,
initial/relogin/claimed quest screenshots and the launch error under
captures/rpcs3/analysis/20260910-story. Current model in
notes/story-mission-survey.md. No new EBOOT/ELF patch used.

Final checks: go test ./... passed after the Go changes;14Python tests passed
again after the driver/route guard updates; Amanda menu wrapper dry-run passed;
git diff --check passed. Stopped owned RPCS3 PID88037 (status shows no process)
and live-d server PID77807. No Luna controller remains running. No files staged
or committed; pre-existing bubble/rendering work was preserved.
