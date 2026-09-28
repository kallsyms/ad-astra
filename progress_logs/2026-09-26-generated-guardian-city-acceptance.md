# Generated Guardian and City acceptance — 2026-09-26

Sequential gameplay validation after the bootstrap and runtime identity allocator
stages. This lane uses the actual UI-created female Awoken Titan/Striker
`2000000010f35fc8`, account `rpcn-32d26521a513290b9925b9056f0c6c08`, parent
`4b8a96f857f17b77`. The untouched creation backup SHA256 is
`0e9dc0af1c3217b29733c22a2d2847d93dcefda956c38d13ec8596fd915dd99d`.

## Initial trial setup

Owned a3950x workspace: `/home/nickgregory/d1-generated-acceptance-20260926`.
Copied `server/fresh-created-before-intro.sqlite` to new
`server/guardian-city.sqlite`; the original backup and Tower/destination databases
remain unchanged. Saved baseline `server/start-before-guardian-city.sh`, selected
the new DB and separate `server/guardian-city-traces` in owned `start.sh`.
Archived previous trace directory as `server/traces-before-guardian-city` before
starting. Server and client2 were stopped before setup. Available host resources:
190 GiB disk and 49 GiB RAM. Unrelated containers remain untouched.

Installed previously validated allocator binary
`d1-v2-server-runtime-keys-receipts`, SHA256
`d6bb8dbccf67bf1fad5fa0ea8f0bbd4e91c9ed847b9926a41a5d9ac2ad663802`.
Its exact 1111-file source manifest is
`321cc53064f47be5793fd634b4c989573ccaeb6a2bf98db0353f0852026a9f5d`,
with complete independent fixture prerequisites in remote `check-runtime-keys`.
The runtime has only binary/cert/state mounts, no captures or source checkout.
Strict RPCN authentication, generated default signed manifest, shared Tower and
Sandbox retain the earlier acceptance setup. No new client patches.

Client2 uses the preserved private overlay and custom cycle-l RPCS3 build with
PPU and SPU LLVM, Vulkan and dedicated Xvfb. Boot ELF provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`
(actual ELF SHA256 `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`).
The client public identity is `RPCS3_zW1vui6EYA`. Only this trial controls client2.
Bulk evidence stays remote; compact verified findings will be retained separately.

No gameplay milestone is accepted merely from setup or a helper's exit status.
Opening cinematic, weapon ownership, real combat, results/rewards and automatic
City/Tower progression remain to be observed on this exact candidate.

The stopped client container retained a stale Xvfb lock; after confirming no
X server existed, removed only its owned lock/socket and restarted Xvfb99 and
matchbox. Persisted3950 configs also still contained old CPU modes and network
swaps despite previously corrected effective overlays. Initial preflight caught
interpreter mode before login; a subsequent LLVM login attempt reached no trial
BAP because the swaps still targeted old172.30.13.2. Corrected both owned3950
persisted configs (client1 remains stopped), with a provenance correction appended
to the bootstrap log. No mission mutation or protocol pass came from these attempts.

Consolidated client2 preflight now records matching persisted/effective PPU/SPU
LLVM, Vulkan, ZCull disabled, public RPCN host/NPID, isolated172.29.26.10 server and
.11 STUN swaps, exact emulator and boot ELF hashes. PINE and remote-pad caps pass;
ports8080/8443/10000/30001 are reachable from the isolated client. Server owns UDP
.10:3074 and STUN .11:3074/3478. On-disk shader cache is enabled in this effective
config; earlier blanket wording claiming it disabled does not describe this trial.
Remote `client2/shots/guardian-preflight.json` contains only whitelisted public
configuration fields. Private RPCN/console values were neither changed nor included
in that evidence.

## September27 — native opening

Strict login reached the actual-created level1 female Awoken Titan roster.
After observed Select Character hover, ordinary Cross selected it. The initial
Mars discovery video played naturally, followed by generated Guardian admission.
Current113 → explicit Current=-1 → Current113 was observed at frames223/228/240.
Movie `992bb471/6/1` started at252 and retired naturally at391; movie `/6/2`
started395 and rendered Ghost's resurrection scene. No cinematic skip, movement
or assist input had been sent. Durable screenshots are under
`captures/rpcs3/analysis/20260926-generated-guardian-city/`.

For the later optional sparse API mutation, the previous synthetic guest token
had expired. A one-off helper using the actual accountservice Store issued a new
24-hour isolated `validation`/`destiny` token for that existing synthetic user;
the token remains private remote. Updated only the disposable Guardian DB's
`generated-validation`/`guest` mapping to this trial's created account. Native
signed RPCN identity is unchanged. The helper source is retained remote as
`guardian-city/mint-token.go.txt`; its temporary Go command directory was removed
from `check-runtime-keys` immediately after compilation. No production auth path
or checked-in source was changed for test provisioning.

### Breach large sensed batch regression

The second native movie retired at459. Current112 committed484; encounter
`ecf574b5/29/31` fired492 and the first-person camera rendered the exterior.
The measured first-weapon route completed ten hops, then stopped at the known
Breach boundary: its four-second forward input advanced to x353.7 at roughly
16fps without reaching Current24. A further ordinary four-second forward input
on the visible catwalk crossed into24 at967. No relocation guard was bypassed.

After generated full snapshots969/973, native C06 frame990 caused a server
`too many sensed records` error and visible anteater. Client and server were
stopped. This is a parser regression, distinct from the earlier bounded movement
duration failure. Raw trace retained remote as `guardian-city/breach-rejection.jsonl`,
SHA256 `baa71cc3906ff4966a4343b4ab5edb92e58317aa1200d1874fbd00e413d862b4`.
The independent1289-byte C06 body is retained as a small test fixture with its
identity envelope excluded and adjacent provenance metadata.

The former64-record cap rejected at record65's key start, bit8467. Complete
structural decoding yields76 records, all sequence1:30 family1,45 family2,
one family3 in `fc0e45a3`, with exact termination/padding. Ghidra read-only
analysis of native `001decb0` confirms registry iteration with per-record true
continuation and a final false bit; `0x40` comparisons operate on the64-bit
bit-writer reservoir. No64-record limit is imposed there. Analysis used the
existing `EBOOT.1.24.elf` project and no client patch.
Its CA-only analysis-image provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`,
distinct from the signed-manifest runtime ELF listed above.

Replaced arbitrary64-record caps in the shared story decoder and the older
controller-only decoder with a common bound derived from supplied bytes and
minimum89-bit record framing, excluding ten-bit prefix and terminator. True
schema-array, entity-slot and map64 capacities remain unchanged. Regression
coverage accepts all76 native observations through common dispatch, rejects
the same batch atomically when scene113 owns the stream, accepts it for24,
preserves observations on malformed trailing data and rejects every truncated
prefix. Empty/truncated header behavior has explicit coverage. No server
serialization golden or capture replay was introduced.

One-off structural inspection of the preceding generated responses found:
frame969 epoch0/stream-start=true/249 records,141 Breach authority resets;
frame973 epoch0/stream-start=false/249 records with no Breach resets. All76
native observed keys belong to both snapshots. This isolates a valid first
local initialization batch; ordinary refresh did not reset the scene.

The1114-file source snapshot `source-sensed-batch-manifest.json` SHA256 is
`50e153d9c381b56bae0c9b58c30f0d5deee9b4c407e8855d394e9c9a8027254d`.
Remote `check-sensed-batch` passed full `go test ./...`, pinned staticcheckv0.8.1
and focused BAP race coverage;623 Go files are formatted and diff checks pass.
Binary `d1-v2-server-sensed-batch` SHA256 is
`244d02e793fb635e06bf0bf44389b3935d783a48939f2b6d1ba098c14c56788d`.
Temporary diagnostic tests were removed and prior `check-runtime-keys` restored
to its original source. No commit/push occurred.

Retry B uses another copy of the immutable backup, `server/guardian-city-b.sqlite`,
with only the explicit synthetic API mapping reapplied, and separate
`server/guardian-city-b-traces`. Installed244d with server stopped. First-run
flags remain true-to-backup (`guardian_intro=true`, movie-played=false), so normal
cinematic skip controls may be used on this retry; the earlier natural opening
remains evidence on d6bb and is not relabeled as the new binary.

### September 27 — Retry B holder observation rejection and shared schema coverage

Retry B reached Current24 at749, accepted its large initial C06 at770 and
subsequent batches, and advanced through the measured upper_walkway hop. The
route then stopped on loss of playable camera at257.9seconds; screenshot shows
anteater. At07:27:57Z server rejected native C06 frame973 with `unsupported
sensed family24`. No weapon grant/fire occurred. Owned client/server stopped.
Raw trace retained as remote `guardian-city/holder-rejection.jsonl`, SHA256
`17ec4144718a2f8e9b2cfc4fa26370a6a8a71d0d871be53ff69e8e1acdc4130f`.
The17-byte transport-independent body is a durable independent fixture.

Audited every normalized sensor catalog: ten sensed families, with22,24,39
missing from the old decoder subset. Read-only Ghidra descriptor dumps and
static ELF schema traversal confirm24=8080048a/root01202e00 (signed32+00,
bool+04),22=80803167/root011dcf48 (six optional alternating real32/signed32),
39=80802b18/root0117b070 (independent counted16-entry vector). Existing nested
vector metadata already agrees. Holder native0/true differs from historical
1127's0/false; no authority/filter semantics assigned to these unknown fields.

C06 now resolves schema bindings through the existing normalized package
catalogs, with startup conflict/unknown-root rejection. All fields remain
structural scalar/nested observations; selected-scene ownership remains an
atomic whole-batch check. Independent native holder regression exercises actual
dispatch, incorrect scene rejection, retention of both values/sequence and
malformed/truncated rejection. Mixed22/39/24 coverage checks sparse presence,
present-zero array entries, empty/full vectors, native capacity rejection and
trailing-record alignment. Focused tests pass. Full remote checks pending.

Full remote Go suite, pinned staticcheckv0.8.1 and focused BAP race all passed;
623 Go files formatted and diff check clean. Exact1116-source manifest
`12157f0e070b542f5492390b987196e4925fc139966775b8c9c2ebea4462de1a`,
remote `source-sensed-families-manifest.json`, matches `check-sensed-families`;
all2241 independent test prerequisites also verified. New binary
`d1-v2-server-sensed-families` SHA256
`8d2aeb5c9f87e69b21f51b1e9ab62eb3dacca25b0eea19da5bed1c015c104e34`.
Retry C copies the same untouched pre-intro backup into guardian-city-c.sqlite,
preserving the actually created character identity; no prior earned weapon,
combat progress or completion exists to retain from the failed trials. Separate
trace directory preserves both previous failures.

### September 27 — Retry C first weapon passes

On8d2a, native Breach registry has249 sensors and zero initial_pending. All28
batches at the first crossing decoded completely. Ghostlight C06frame991 now
passes as0/true/sequence1, then reports0/false/sequence2 at1073, without changing
the authority layout. All363 batches through pickup decoded (588records,
families12/1/2/3/4/24/28), no failures. Full reports/native catalog remain remote
under guardian-city/c-senses-*.json and c-breach-catalog.json.

The guarded24-hop route passed in469.9seconds. Actual-created character
2000000010f35fc8 emitted weapon pickup cue1736; main-resource publication1738
followed. DB verifier confirms fresh runtime item6dc0510af45e9055 equipped as
primary, public hash1cba8a98. Independent screenshots show magazine25 before
ordinaryR1 and24 after. No assistance was active during acquisition.
Durable evidence: `captures/rpcs3/analysis/20260926-generated-guardian-city/`
`weapon-acquisition.json`, `rifle-pickup.png`, `rifle-fired.png`.

Continued same-session measured route from south_corridor with existing
rpcs3_guardian_complete.py --god-mode --tower-arrival. This enables documented
100x owned-player vitality scaling/20-second guarded refreshes only; journals
are retained, no enemy health/counters/sensors altered. The standard Luna
fast/low driver will own combat after measured travel; no driver thread existed
before that point. City movies are not configured to skip.

The first completion route stopped at fallen_corridor after103.5seconds:
three-second strafe endedx461.57, short of cue110. Another ordinary1.2second
left strafe reachedx464.79 and produced native2665/cue110 at2431. Vitality
had been restored when the wrapper stopped. A Vandal then killed the player;
`breach-vandal-death.png` preserves model/name/ShockRifle/Respawn. Resume1's
assist guard rejected before any planned receipt existed; the helper journals
before writing, so no failed write was retried. NormalSquare respawn2653
returned to rifle checkpoint[409.09,-791.00,17.46],Current24, camera4, new actor
1613564048/owner2029748956. Death-adjacent2528 reports606/1484/1662/2185,
192bytes; respawn2653 reports469/2952/174,76bytes. Existing classifier uses2184;
2185's meaning/stat effect remains unproven and is not changed from adjacency.

Resume2 restarted from south_corridor using the existing explicit movement-time
scale1.5 for observed~18fps, with bounded split pulses and all guards intact.
It passed cue110, then stopped on the4second heading gate at
vandal_north_corridor (actor at correct measured position, yaw1.295 instead of
north1.571). One ordinary feedback turn reached1.477/error0.094 within the
unchanged0.1 tolerance; resume3 independently revalidated ownership and advanced
through cue118 to vandal_north_corner. No Luna thread has started yet: these
stops occurred during measured travel, before the standard combat driver.
All assist receipts and restoration records remain with their attempt outputs.

During this active mission, scoped Sandbox item_received dry-run returned200
without changing owned items or runtime highwater. One real Spinmetal4 grant
returned202, persisted6dc0510af45e9056 and dispatched an item_received_bundle
(event10,sessions2). Native resource frame3544 contains the matching owned item
and selected-character resource; independent schema decode confirms root.6 and
root.7 absent. Trace and DB retain equipped Khvostov. Continued scene24 travel
and cue118 follow the mutation. Full API results live remote as
server/guardian-c-api-{dryrun,grant}.json; inventory UI confirmation is pending.

### September 27 — Guarded travel resumes and tooling throughput

Resume3 passed melee cue111, lower grated room and east exit. The screenshot
`breach-enemy-fire.png` shows an actual Fallen firing at the equipped Titan with
incoming damage indicators. All1162 sensed batches at this phase decode1494
records, no failures. Kills are not inferred from travel or empty rooms.

The growing trace exposed a harness bottleneck: each live_context reparses old
S05 records, using the shared bit-by-bit reader even for large payload fields.
On one immutable23,180,535-byte trace, analyze took11.023seconds before and
1.134seconds after byte-window extraction. Complete returned objects are equal,
canonical JSON SHA256357369f645d2e86089c248ea178c47c750513f0efc94e91aaff8e0022d5642e0.
Raw benchmark trace is remote guardian-city/bit-reader-benchmark.jsonl, SHA256
4f64d633dc5ad059f7e6d930f84ebe9a428c395cd0629b6e52282f1dd777e30a.
All valid windows in a nonuniform64-bit input agree in one-off old/new checks;
zero-width, full-width, unaligned and truncated reads preserve position rules.
Negative widths/positions now reject explicitly. A small behavior regression
covers cross-byte values and failed-read position retention, not implementation
parity.13 bubble-driving and7 mission-route tests pass.

Full tooling command `uv run --with Pillow --with PyYAML python -m unittest
discover -s tools/tests` ran275 tests,1skipped,1error: preflight's
`test_readonly_and_no_auth_column_reads`, mission_trial_preflight.py:18,
`sqlite3.OperationalError: unable to open database file`. Repeating its9-test
module with the old reader loaded reproduces the same sole error. This existing
URI/open_readonly issue is queued for final tooling cleanup, not silently passed.
No broad test failure was attributed to the reader without baseline comparison.

Old helper resume3 naturally stopped after575.2seconds at fourth_room_north_turn:
post-write verification reported posture not settled. Journal says unverified
but confirms the requested relocation applied. Read-only actor/camera checks
then aligned at[533.256,-818.841,16.355] with same owner2029748956. The write was
not repeated. Bounded ordinary feedback turn reached north within0.054radians,
then the remaining3second walk completed. Resume4 starts the next measured
pipe_room_north_passage with normal relocation/physics guards and the optimized
reader. Serving8d2a/source12157f0e are unchanged; only local tooling source changed.

### September 27 — Explicit inactivity departure and normal reselection

Resume4 advanced13 measured hops in388seconds through garage_north_exit, then
the camera guard stopped. The reviewed live screenshot explicitly said
“returned to Orbit because you were inactive”; after normal Circle dismissal
the actual screen was character selection. This is an observed client idle
watchdog boundary, not a parser rejection or mission completion. The temporary
screenshot was overwritten during subsequent menu inspection; the raw trace
and route/assist journals remain in retry-c/remote guardian-city-c-traces.
Cues104/114/115/116/117/106/107 had arrived, Current24 remained last committed.
The helper correctly refused stale vitality restoration after player removal.

Normal character-card selection retains the earned visible rifle and starts
the opening again in the same running emulator/server. No persistent state
was reset. Subsequent travel will stop at real encounters for Luna-controlled
combat, not insert periodic wall shots or mutate idle state. Full mission
acceptance remains outstanding.

### September 27 — Reselection, first real kill, and retained state

The same running emulator and DB reselected the existing Titan, creating activity
connection 2. Both opening movies retired, Current 112 became playable, and the
normal measured route crossed into Current 24. Repeated pickup cue 12613 kept
exactly one Khvostov at 6dc0510af45e9055: all 14 owned item rows, equipment and the
mission grant receipt were unchanged. Spinmetal 6dc0510af45e9056 remained four.
`reselection-inventory-idempotence.json` is durable evidence. The new first-weapon
route and two-hop encounter approach passed their full guards. The combined
trace decoded 3,654 C06 batches / 5,702 records with no failures at this point.

The first Luna fast/low conversation for this running game is
`01a0e209-cf3d-7e72-90d0-e0a20df9df68`; it must be resumed for later segments.
The driver initially sent two unsupported empty-corridor bursts, and later fired
while moving past real targets. These are disclosed driving mistakes, not kill
or clearance evidence. Supervisor guidance required visible targets and neutral
stick axes for stationary fire. Ordinary travel reached actual attacking Fallen
in the north corridor. `early-fallen-engagement.png` preserves those models and
Dreg label. Stationary aimed bursts then reduced a Vandal from full health to a
sliver, followed by its visible body. Native C12 frame 14152 contains
606/1484/1893/2396/1990/2633/3044/667, 200 bytes. Durable before/damaged/after
screenshots establish one actual Vandal kill; remaining red radar sectors mean
this is not a whole-encounter clearance claim.

The driver subsequently died to Dreg/Shock Pistol. It stopped at 572 seconds on
its camera guard, rather than ordinary budget expiration. `early-dreg-death.png`
preserves the death. Bounded refresh then rejected the missing playable actor;
stale-owner restoration was correctly skipped. A successor route was attempted
before its full predecessor summary had been inspected; its assist preflight
rejected before receipt creation, and no route write or controller travel ran.
The absent planned receipt was independently checked. Subsequent handoffs now
inspect both result and restore journal first.

Normal Square respawn returned the south-corridor checkpoint with new owner
1593541370 and baseline limits 65/65/85/85. Two measured hops to the melee
approach passed, and restoration was verified before resuming the same Luna
thread. This new bounded segment explicitly uses the documented combined
100x-limit maintenance plus damage refresh, at most 600 seconds, with a 500-second
driver limit and fresh journals. These assists do not guarantee survival; no
enemy health, mission counters or sensor state are written.

A read-only examination of the emitted scoreboard's first-player statistics
shows kills and primary kills becoming 1 at frame 14153, retained through later
refresh and normal respawn. Death frame 14220 again reports 606/1484/1662/2185,
192 bytes; emitted death counters remain zero. The meaning of 2185 and whether
retail Guardian statistics should count this variant remain open; no classifier
policy was changed from temporal adjacency alone.

The frozen inactivity trace lives on a3950x at
`/home/nickgregory/d1-generated-acceptance-20260926/guardian-city/inactivity-departure.jsonl`,
53,374,996 bytes, SHA256
`334e81a952efdd36046055747b91a62ab10678ca8196eb0e42891b8fd6718a78`.
The durable `inactivity-departure.json` indexes main departure/resource frames
10426–10438 and activity C20 at 10432. It records the observed dialog versus
actual post-dismissal character selection, and explicitly states the overwritten
screenshot limitation. This does not establish a common cause with the separate
Mars departure stall. Owned earlier route media were archived remotely under
`guardian-city/route-c-archives`; all 139 files were hash verified before deleting
only local PNG copies to relieve disk pressure.

### September 27 — second real kill and guarded bridge travel

The same Luna conversation stopped cleanly for a supervisor camera handoff;
its bounded vitality helper restored the current player's original limits.
Read-only target discovery identified the visible Dreg (owner 721126103,
definition 80cd0142). The existing guarded `rpcs3_mission_aim.py` first produced
an aim-only screenshot, then used ordinary L1/R1 for 2.5 seconds. It changed
only the local player camera; enemy health, ammo, mission state and counters
were not edited. Visible collapse/+55, ten consumed rounds and native kill
incident frame 16358 establish the second actual primary-weapon kill.
`captures/rpcs3/analysis/20260926-generated-guardian-city/melee-dreg-before.png`
and `melee-dreg-after.png` preserve the visual comparison, reviewed by root.
The separate 300-second combined vitality maintenance/refresh helper was stopped
and its guarded restoration completed before travel resumed.

A shortened diagnostic route retained each distinct asserted trigger between
melee and Divide, but did not claim traversal of every room. It passed cues111
and112, then stopped at `bridge_upper_room`: relocation was already applied,
but post-write verification found the former physics component had changed
ownership. No write was retried. Subsequent read-only discovery found the same
player owner1593541370 at the requested landing with a newly located matching
physics component. The travel helper restored vitality. Ordinary facing and
walking reached the measured upper-pipe position, but cue113 was absent.
The preceding measured `breach_bridge` connector was therefore restored; the
assertion remains required. These are controller/route boundaries, not evidence
of a server failure or successful completion. Bulk journals remain in the owned
ignored `retry-c/breach-to-divide` and `bridge-resume` trial directories.

The restored bridge connector emitted113; tripmine115/116 and garage117 also
passed. The route then stopped after an applied `garage_lower_floor` relocation
because post-write posture validation failed. Restoration completed before the
next preflight; no relocation was repeated. A real Dreg killed the now-unassisted
player in the garage (frame20329, 192-byte606/1484/1662/2185 incident).
`captures/rpcs3/analysis/20260926-generated-guardian-city/garage-dreg-death.png`
shows the actual death/attacker. Normal Square respawn20793 produced a new owned
player251364135 at the bridge checkpoint [531,-767,16], so checkpoint progress
had advanced from the earlier rifle-room respawn. The same Luna conversation
resumed ordinary travel/combat with a newly guarded bounded combined vitality
helper. This is the third observed ordinary death across the current trial,
including its two activity connections; no2185 policy change was made.

Completed early/melee combat and reselection-route files were copied into the
owned remote `guardian-city/route-c-archives` directory. All199 file SHA256s
matched before removing only38,223,928 bytes of their local PNG copies.
`retry-c/combat-archive-manifest.json` retains those hashes; compact milestone
screenshots remain tracked. No unrelated artifacts were removed.

### September 27 — live trace freshness correction

The next established route passed garage106/107 and reached the Breach exit,
then stopped at the unchanged15-second activity-traffic guard while the game
still showed live first-person play and attacking enemies. The whole-file rsync
mirror lagged5–10seconds before a further~7seconds of analysis. There was no
observed server rejection/leave at this stop. A fourth real Dreg death followed
the helper's automatic restoration; no death statistic interpretation was added.

Added reusable `tools/rpcs3_trace_mirror.py`: it verifies the existing complete
prefix, reads complete JSONL suffixes with stable inode/monotonic offset checks,
validates all completed rows before publication, and fails closed on transport,
rotation/truncation, or resume mismatch. It preserves the full authoritative
remote capture. The documented contract assumes an append-only writer within
one server lifetime: same-inode truncate-and-regrow between polls cannot be
universally detected. Stop the mirror before server restart/rewrite. Three
behavioral tests cover partial-row completion, rotation/truncation/resume
rejection and nonmutation for malformed transfers. `git diff --check` passed.
One-off equality covered145,627,124 bytes and27,791 decoded frames:
raw SHA256208b0d4983d530d11be77e845841e6ae2c21c258f7dd1e43c998c887941dfc0a,
decoded SHA256ef8463f1537b71c7ce22f50f3c2a26a1b3343593919c385029c54fd514d5dbb5.
Full analysis took6.850seconds and client age at return was7.461seconds, below
unchanged15seconds. This is tooling-only; serving8d2a binary/source is unchanged.

Normal respawn produced owner1039893294. Separate bounded600-second combined
vitality maintenance now spans controller handoffs, with route `--god-mode`
disabled so a route/tooling stop does not restore protection mid-encounter.
An initial scaling preflight failed before creating its receipt during settling;
a subsequently baseline-validated scaling succeeded. A prematurely started route
was stopped; its exit relocation had already applied, so only remaining ordinary
west-facing/walking actions were completed, confirming cue119. Do not repeat that
relocation. The next route start explicitly required the applied receipt, fresh
native matching-owner/limits readback and a current same-owner helper journal.
This prerequisite is mandatory for subsequent controller starts, not merely a
helper process existence check. Journals: `retry-c/exit-supervised-*`,
`fan-route-assist-preflight.json`, and `exit-remaining-actions.json`.

### September 27 — Divide accepted; guard-reader separation

Ordinary fan crossing produced Current24→96 at frame30424. Native catalog had
136 resolved sensors, zero initial_pending; all136 identities exactly matched
package map-bubble12. The112 unresolved resource-slot candidates (22 activity,
36 global,54 Divide) matched zero authored sensor identities in any Guardian
catalog scene. They are reported separately, not counted as initialized.
Frame30437 started the stream with34 new Divide auth resets and three trigger
activation resets, retaining existing player/scoreboard reset bits=false.
Durable `divide-admission.json`/`.png` record this scoped admission.

The objective-tunnel hop stopped with38 missing while the player remained
crouched behind a barrel. Bounded ordinary strafe, Circle to stand and forward
movement reached [361.54,-655.43,9.97], produced activity29:38 at30888, and kept
all trigger assertions. Ketch arrival24 followed at31185 and native cinematic
9243dffb:6:22 began (2120 at31191). `divide-ketch-arrival.png` preserves the
outdoor view; no extra kill was inferred. Same-thread Luna ordinary sprinting
then reached the central yard stair-top before its240-second budget ended.
The independent sensor inspector accepted10,865/10,865 C06 batches through this
milestone,17,431 records, no failures; live families1/2/3/4/12/24/28.

At the safe controller handoff, split shared `read_activity_sessions` from full
round-trip acceptance. Route/visual guards still read all connection/current,
departure, entity-ownership exchange and freshness metadata across the whole
trace, omitting only expensive S05 payload detail unused by those guards.
Full `analyze()` and final acceptance remain unchanged. Exact one-off equality
on164,660,673 bytes held for full output and all guard metadata across3
connections. Full decoding7.633s versus guard metadata0.367s (~21x faster).
Raw prefix SHA256cc2048b573e4fcfc2e34d045ab4621972fb5527b00e6e856bc151fd38ee74a64;
full output4ad6f6bae39e386a160d4b119483bb80c7eb6e5fc2e571e0c151545a5a72b6d9;
guard output296158ea92a62c23be61c67411346fa8257cab43657980d6cfc5bb4bdf019a48.
Exact remote raw prefix is `guardian-city/session-reader-benchmark.jsonl`.
The independent retail behavior test checks24→16→24, claim/purge epochs1–4,
and departure only after the incomplete final row becomes complete.
Focused14bubble/7route/1remote/2Guardian tests and diff check passed.

Assistance renewal stopped the prior process before starting another bounded
600-second combined helper, checked the same owner1039893294 and100x limits,
and retained the ORIGINAL exit-supervised baseline receipt (65/65/85/85).
Renewal does not rescale or adopt boosted values as baseline. Current helper is
`guardian-central-supervised-refresh.jsonl`; no overlapping vitality writers.
Serving Go/source8d2a/12157 remain unchanged; these are tooling-only changes.

### September 27 — Divide dropship boundary and focused native review

The current 8d2a runtime reached ship5 sensed path1/frame31648 and path2/31705;
the generated divide-first-drop command followed. No later passenger-field7
acknowledgement or ground-troop spawn has been established. Central trigger30
also remained absent after the bounded measured landing and ordinary movement;
that navigation failure is separate from the ship observation. The authored
HUD does display FIGHT THROUGH THE FALLEN and the Dock waypoint:
`captures/rpcs3/analysis/20260926-generated-guardian-city/divide-objective-check.png`.
Neither that HUD nor the overhead Ketch proves troop creation.

Before analysis, current-owner vitality limits were restored successfully to
65/65/85/85, with the full restore receipt retained. No controller or assist
was left active. Read-only examination then outlasted the game's inactivity
watchdog; this time the explicit dialog has a unique durable screenshot,
`captures/rpcs3/analysis/20260926-generated-guardian-city/divide-analysis-inactivity.png`.
No periodic input or idle-state writes were used to evade that boundary.
The pre-idle complete raw trace is retained on a3950x at
`/home/nickgregory/d1-generated-acceptance-20260926/guardian-city/divide-drop-boundary.jsonl`,
SHA256 `48c5ae8038231d2e63c25de8c51235aff9fbc817d64c800f8133f6267db41a5d`;
a consistent SQLite backup is beside it as `divide-drop-boundary.sqlite`.

Local scratch capacity was insufficient for further Ghidra use. Focused RE
uses task-owned a7950x `/dev/shm/d1-guardian-ship-re-20260927`, container name
`d1-guardian-ship-re-20260927`, image `netbugz/ghidra-mcp:7.0.0`, immutable image
ID `sha256:c6985e688a1b975634ca3f208d40cb346db00b16117c48c6123b8dc8635ccb7e`,
with 6 GiB memory/4 CPU limits. All20 copied project files matched the local
hash manifest (`14e5116bc0362bdb533847a33d3a59ead6afcb910ec07e00097442d54dd62d0a`).
The project is opened with `-readOnly -noanalysis`; disposable decompiler
analysis edits are discarded, and no emulator ELF is modified. Ghidra's
executable hash is `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
matching the CA-only analyzed ELF and
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
This differs intentionally from the runtime's signed-manifest ELF. Initial
root-UID project-owner mismatch was corrected with Java user.name=nickgregory;
all copied project data still hash-matched afterward. Seven unrelated Ghidra
containers were untouched.

Descriptor011efa68 confirms passenger37 authority80802213 has native+00
31-bit scalar and+04 reference; semantics remain unresolved. Independent
hardware2339 and generated31710 decode to the same squad14 demand[3,1],
routing6/5 and state0/3, with actor cohort1. Generated initial squad+40 tuple
is absent, but the already decoded zero-fill/default constructor establishes
logical zeros there, matching the explicit hardware tuple; this is not evidence
for adding a special-case initializer. Remaining review follows actor route,
command and attached-cohort consumers, including whether full retained updates
have distinct execution effects from native sparse updates.

Native actor authority consumer256e30, command loader287cb4 and command
advance288048 establish command native+B4 (nested+04) as the starting command
cursor when revision+B0 changes. Equal-revision refresh resumes runtime+114;
a full retained list does not inherently restart it. Cohort consumer256788
compares authority+904 with runtime+138 and validates enabled actor/current
carrier interface; deferred256144 resolves squad references and invokes the
transport attachment callback, or adjusts squad reservations when the carrier
interface is unavailable. Equal cohort generation alone does not rearm it.
These findings rule out changing retained publication solely because retail
uses shorter deltas. Compound-effect batching remains a hypothesis, requiring
live readiness/demand observations. AI-objective3 authority also independently
matches all24 values and Field1; its longer retail row is sensed content.

A same-build, same-DB relaunch is being prepared with a read-only watcher of
validated actor5/squad14 resources, manager authority buffers (1de520), cohort
revision/stage, actor handles and squad demand/members. No production change
has been made from these hypotheses. The parked game still used the same Luna
conversation; normal character selection restarts the activity, preserving
owned rifle/API item. To avoid ENOSPC,288 owned old bootstrap PNGs/helper
binaries were archived at a3950x
`guardian-city/bootstrap-owned-archive`, every file SHA256 verified, then
291,852,432 local bytes removed. Manifest remains at ignored
`retry-c/bootstrap-archive-manifest.json`; compact tracked evidence and current
live mirror were retained. No unrelated files were removed.

The same-process retry selected the retained character into activity connection3.
The ordinary wake-up movie reached playable exterior112/camera4; the established
route then physically crossed112→24 and reached the barrel stairs without a new
server rejection. The direct Python route command rejected missing Pillow before
any write; the required uv invocation ran normally. The complete measured Breach
connector sequence is retained for this retry, including113. The read-only ship
watcher is staged beside PINE and will bind validated native catalog resources
before the Divide entry trigger; no production protocol change is under trial.

Connection3's26-hop early route passed in550seconds. A bounded8-step Luna
continuation cleared the pipe but saw no enemy; no shots or kills were credited.
The established110 strafe again needed2seconds of additional ordinary input
after its3second route action; no relocation was repeated. North118 followed
a remaining-actions-only heading/walk recovery. The visible Vandal was then
identified (owner368804575, definition80cd02c5), and a4second guarded camera
assist supplied ordinary L1/R1. Rifle24→8, collapsed body/+35 and native2396
incident at1790506656.8899298 confirm one actual retry kill. Durable screenshots
are `captures/rpcs3/analysis/20260926-generated-guardian-city/retry-vandal-before.png`
and `retry-vandal-after.png`. The original activity's two kills are not counted
as this activity's statistics.

Bounded assistance uses current owner1341882831, original baseline65/65/85/85.
The first600second combined helper was intentionally stopped during its sleep
and reviewed before a new600second invocation; existing100x limits were not
scaled again. The original baseline receipt remains the final restoration
source. A task-only preflight wrapper was corrected to read the scaler's whole
JSON receipt as well as prior JSONL receipts; its failed parse prevented any
controller start. Complete measured connectors resume at vandal_north_corner,
with110/118 already independently observed.

### September27 — watched first-drop retry

Complete Breach connectors passed111/112/113 and garage106/107/119. Short
measured actions again needed ordinary-input completion at the fan (additional
2seconds) and objective tunnel (additional2seconds); no relocation was repeated.
Connection3 crossed24→96 at frame43170. The read-only watcher bound actor2:5
and squad1:14 before entry29, with exact schemas and no pending initialization.
Four same-thread Luna decisions walked/sprinted across the snowy yard and
triggered actual entry29. Its initial 'respawned' wording was inaccurate: the
owner1341882831 stayed unchanged, and no death/respawn occurred in this retry.

Actor5 enabled with generation1 and carrier handle552960018; execution cursor
advanced2→4→7. At1790507861.6661081, cohort authority/runtime became1 and squad14
demand[3,1] reached native runtime, but cohort active0/stage255, zero reservations
and zero members remained. Fresh independent readback at1790508116.1349328
confirms the same condition254.47seconds later. Durable `drop-native-watch.jsonl`
and `drop-native-settled.jsonl` under the stage evidence directory retain both
observations. The bounded900second watcher completed normally. The frozen full
raw trace is a3950x `guardian-city/drop-retry-settled.jsonl`, SHA256
`9b5b2a600470bfbafb53974bc25dd94d4ce7cb25ccea5eb501e024b4d0e5698f`.

Focused native1fc408/1fbbe0/1fb910/2049e0/284e28 lookup reconstructed the
carrier's current interface registry without guest calls or writes. Static
negative resource handles use14-bit pool indexes, unlike ordinary runtime
handles'10-bit pool; package definitions can reside beyond the entity arena
(the observed definition base is7357d6f0). Initial task-reader guard failures
were diagnosed before correcting that model. Current component exposes
interface80801404/hashbf6d978d; `drop-carrier-interface.json` preserves the
matched record and full actor/entity ownership checks. This rules out current
interface absence, but does not observe availability at the earlier callback.
No batching, generation or spawn policy was changed from these observations.

All four explicitly bounded maintenance invocations were stopped/reviewed
between controllers; the original player limits65/65/85/85 were finally restored
and verified at1790508215.5575285. No assistance was renewed to keep analysis
alive, no controller is active, and no progression/enemy/sensor data was written.

### September 27 — carrier callback and observation preflight

Read-only interface reconstruction resolved the actual carrier attachment OPD
(code `00c962f0`, TOC `01891b98`); durable `drop-carrier-method.json` preserves
its owned component binding. Native attachment stores squad references at
component `+100`, phase at `+f8`, previous phase at `+f9`, deadline at `+fc`,
and pending members at `+144`. Phase 1/2 delays come from authored definition
`+90/+b0`. Phase 3 (`00c94638`) first obtains available attachment slots through
`0109f004`, then requests candidates through `0020da00`: desired counts minus
reserved counts and unattached members, bounded by available slots and authored
unit-type count. This adds concrete native gates to the next diagnostic; the
previous actor/squad samples alone do not determine which branch failed.

The parked client reached the explicit inactivity dialog; durable
`drop-retry-inactivity.png` records it. A subsequent guarded component read
rejected the retired sensor registry, rather than reading the old addresses.
The frozen DB alongside the trace is `guardian-city/drop-retry-settled.sqlite`,
SHA256 `6bdc3b0529857e6e3daf6b4474a345163de73867ab07f04c8e11c0cf891a76c5`.

Before another live retry, the existing custom GDB/RSP endpoint was tested with
non-stopping `Qd1TraceAdd` and ordinary `Z0` at `00c962f0`; both returned `E03`.
Both probes resumed the target on exit. The matching remote RPCS3 source shows
`ppu_breakpoint` explicitly rejects LLVM, and `add_d1_tracepoint` uses that
same function. No client binary, emulator binary, server behavior or CPU mode
was changed. The next observation uses batched, guarded PINE sampling under
LLVM; it must distinguish persistent observations from sub-sample callback
transients. Probe setup/logs remain in the owned remote `guardian-city` folder.

The first relaunch helper invocation mistakenly used its fresh-trace-only
`--from-screen setup` path against the full reused trace. It inferred an old
movie and sent Circle while the actual screen was character select. The helper
was interrupted and its cleanup cleared controls. No new activity had launched;
the initial progress message claiming a cinematic was corrected immediately.
A task wrapper now records the attempt timestamp and old connection set,
withholds trace-derived input until a new stream exists, and yields only frames
newer than the attempt. The current Titan card was independently confirmed with
its visible Select Character / Log In prompt before one Cross press. This is a
harness precondition failure, not a generated-server regression.
