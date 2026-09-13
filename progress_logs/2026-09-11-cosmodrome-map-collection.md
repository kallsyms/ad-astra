# 2026-09-11: expanded Cosmodrome collection survey

User requested renewed Luna exploration beyond the Steppes, checking load-zone
transitions and actual Spinmetal/quest accounting. The current candidate remains
A Sword Reforged / Essential Elements (Arc), raw kind 9738. Ordinary Spinmetal
and the rare Zeptocyte Core quest drop must be tracked separately; neither a
Square press nor a disappearing object alone proves an award.

Read current collection, story, bubble, protocol and RPCS3 notes before the prior
collection/VNC logs. Earlier exploration never verified Spinmetal and the user
reported a subsequent stuck load zone/Baboon. The Restoration adapter is still
scoped to startup and its first Ghost objective, with unknown later authority
messages swallowed. The former survey description explicitly forbade leaving
the Steppes; updated it to prioritize other named areas, checkpoint each area,
wait 30 seconds after entry, inspect return crossings where practical, and pause
after the first Spinmetal harvest for independent accounting review.

Fresh run `collection-map-a` uses the current server binary and fresh
`tower-solo-gold` database. Deterministic orbit setup and the existing explicit
Amanda/Zavala debug progression bundles unlock Restoration; the known debug
quest fixture inserts Essential Elements. These bypasses do not establish
normal prerequisite completion. Baseline DB items and quest endpoint output
were saved before exploration.

The current database roster contains only the Titan. The old deterministic menu
helper waited for both Titan and Warlock, then aimed above the newly centered
single card. Updated its OCR requirement and added a single-card correction to
the calibrated pad sequence. During this run, bounded cursor feedback reached
the card but did not converge to its target; it stopped before a separate Cross
press selected the card. Orbit was independently verified by OCR. No Luna menu
driving was used.

Remote emulator remains the custom headless RPCS3 on `a7950x`, container
`d1-bubble-20260910b`, Xvfb :99, baseline signedmanifest ELF. Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The first-person camera and fresh Restoration traffic were checked before Luna
started. Luna is gpt-5.6-luna, fast tier, low reasoning, resuming the original
collection conversation `01a08e60-1121-71b0-b295-0742f2d5bb2d`. Its only outputs
are bounded controller actions; the supervisor records poses and wire traffic.
The user's Spinmetal reference image is attached to the run-specific route.

Navigation references consulted: [Prima's Silent Fang route](https://primagames.com/news/destiny-silent-fang)
describes proceeding forward-left from the Steppes across the canyon to the
Mothyards; [players' farming routes](https://www.bungie.net/en/Forums/Post/157164443)
identify Mothyards, Forgotten Shore, Divide and Rocketyard as useful places to
search. These are navigation hints, not evidence that this server has activated
those areas or their resource nodes.

Work is ongoing. No collection or full-map coverage result is claimed here.

## First expanded attempt and restart

Run A recorded 21 Luna observations across three resumed segments, with no
Square collection attempts and no new area entered. One pause was caused by a
transient Codex `list_turns is not supported yet` resume error; retrying the
same conversation later succeeded. Local disk space then ran out. Cleared
reproducible Go build cache, recovering about 2.6 GiB; root-owned cache entries
were left untouched after permission errors. UV pruning was cancelled when it
reported another process using the cache. No capture, source, DB or user artifact
was deleted.

During the pause the Titan died to a Dreg Shock Grenade. A normal .3-second
Square press at the explicit Respawn prompt restored camera mode 4 without a
reconnect. Later Luna misidentified distant scenery beyond a cliff as an open
aircraft field and walked off; the client displayed Misadventure. The same
normal respawn worked again. These deaths are separate from load-zone failures.
Incident groups included [606,1484,1662,2184] and
[606,1165,1662,2658,2184]; individual fields/IDs remain unassigned.

Revisited the previously measured crashed-ship prompt. The first write reached
the requested actor/camera pose but its post-write old-physics-owner check failed.
After independently checking the stable pose and Deploy Ghost screenshot, the
repeated guarded hop passed in 8.65 seconds. No Ghost interaction was sent.
Luna then started to retrace east toward the old yard; the supervisor corrected
that direction. Before the correction could execute, the screenshot froze and
both activity streams stopped. PINE still reported running and native CPU
remained busy; the log showed repeated illegal fragment opcode rejections at
19:51 emulator time. This correlates with a renderer/game stall, not a proven
server handoff failure or proven memory-write cause. The last actor remained
in the Steppes.

Stopped the owned emulator and server; run B uses a SQLite backup of A and a
normal new boot. The corrected single-card deterministic setup reached orbit
automatically in B, validating that menu fix. Returning directly to the measured
ship prompt will avoid another spawn-area retrace; further first exploration
continues through Luna controller input.

Run B initially retraced the old shed despite supervisor directions. After 24
observations the controller SSH command failed with exit 255; the game remained
live, pose unchanged by that camera input, and normal traffic continued. Resumed
the same Luna thread after checking the actual pose. Added optional
`--navigation-telemetry` to the visual wrapper: measured actor position, camera
angles and forward vector are supplied alongside screenshots. Inputs remain
controller-only; the default visual-only mode remains available. This survey
uses the assisted mode because repeated direction errors prevented reaching a
new area. This is not evidence of a successful map crossing or harvest.

Run B also stalled after about twenty minutes, with activity traffic stopping
and repeated fragment-program errors. The driver stopped before sending the
next input. No handoff or harvest had occurred. Saved its final frame and native
log tail, then stopped the owned emulator/server. Run C starts normally without
a memory hop, both to avoid the industrial trench dead end and to separate the
renderer failure from the ship-position write. Luna continues in the same chat,
with the optional navigation telemetry.

Run C
-----

Normal-spawn Luna driving followed the outer road to roughly (3,-730,9),
then stopped against a rock while avoiding a visible enemy and died to a
Vandal Shock Rifle. Square respawn worked again. No resource prompt or pickup
was observed. The run did not reach twenty minutes without a memory write, so
it does not resolve the renderer-stall cause.

Revisited the user-recorded boundary position (-182.789612,-713.612183,-3.382320),
yaw 2.834202 from the durable manual-exploration artifact. The position and
camera reached the target, but post-write verification of the *old* physics
component failed its owner check. Do not report that memory operation as a
fully verified hop. The screenshot independently showed LOADING; both streams
sent C15 state 4 (frames 1449/1450) without changing current reference 56.
The new checked-in `steppes_west_loading_probe.json` is explicitly a failure
reproduction, not a successful crossing route.

Protocol comparison
-------------------

The earlier manual run C had C15 state 3 at frames 1526/1527 after requested
reference 48 (hash a9276ae3), then state 4 at 1751/1752. The server treated the
new state-3 report as its already-sent insertion `restoration-authority-4`
fixture and sent no new peer preparation. Reference Dark Within frames
45250/45251 show the equivalent state-3 input; primary 45252/45262 and secondary
45266 publish membership/global/world state, then a third host joins at 45269.
Host admission remains explicitly rejected by the current two-stream activity
implementation.

Implemented the first, still incomplete preparation phase in `mothyards.go`,
gated on requested reference 48 and completed initial Steppes preparation.
It preserves the live Restoration global descriptor (the reference names
The Dark Within), advances membership revision, and applies live setup/peer
rewrites. A state-4 readiness retry is also permitted because a direct recorded
hop can omit state 3. This is not yet a verified handoff implementation.
Run D is testing that preparation before adding the host/ownership phases.
Focused Restoration and Mothyards tests passed before the state-4 retry was
added; final checks and dynamic results follow below.

Run D preparation probe failed before sending the new membership: the shared
wire observer cached only Tower global descriptors, so the new Restoration
path had none to preserve. Both sockets closed on that error and later sockets
were reconnect attempts, NOT proof of successful new-host admission. Fixed
the observer to retain every global descriptor while keeping the Tower-only
activation predicate. The regression test now goes through the real outbound
observer. Also retained the reference primary preparation wave separation
(298 ms between membership and global/world), and added a strict public-world
authority decoder including identity fields 4/5 and bounded peer records.
Hardware request anchors 45012, 45263, 45453 and 45454 pass; malformed/truncated
tails are rejected. Focused tests passed. Run E tests this corrected first phase.

The memory helper now re-discovers auto-selected actor and physics components
after the write/released frame, then reuses the strict owner/unique-body/pose
checks. Explicit addresses keep their previous lifetime behavior. All six
actor-control tests pass. The remote helper was compared with the local file;
its only differences were this reviewed change, then it was updated atomically.
This does not turn a loading pause into a successful crossing or skip checks.

Run E: the updated automatic relocation passed all pose/physics checks in
10.16 seconds. The screenshot still showed LOADING (the probe does not assert
crossing success). The corrected preparation emitted new membership/global/world
rows on both original sockets, which stayed live. Client frames 492/495 then
advertised a new 78-byte peer record for reference 48 with role 1/owner zero.
A separate third socket opened and reached service selection, where existing
`attachStoryInstance` rejected mission-host admission. Unlike D, this is a real
new-host request with the original streams alive. Emulator stopped for the next
implementation phase.

Added the scoped third-host admission and capture-anchored peer authorization
stages for a first Mothyards entry. A third stream requires the primary
Mothyards preparation and active request; a fourth/unprepared stream remains
rejected. The secondary waits for both peer data and its *live* membership
acknowledgement, accepting either arrival order. Foreign capture service
references are projected through all admitted live sockets, and the host uses
the primary public peer transport record. Ownership transfer is still pending
as of this edit; the next live run checks host bootstrap first.

Run F: all three streams joined and remained active. The client reported current48/requested56 (live Restoration hash retained), and the loading overlay cleared. The older probe correctly failed its stale expected56 assertion. Luna resumed the same fast/low conversation, walked into the aircraft-wreck field, and completed a 30-second dwell. No Spinmetal prompt or award. Release traffic C20 on all three roles and C19 on the Steppes host remained unanswered; therefore this is terrain/connection progress, not a complete entity handoff. Added the first-entry handoff using live ORed masks, epochs, references, sensor owner and sequence; only destination scene records are capture-backed. Codec round-trip and live-mask/purge tests passed. Next run G tests the new handoff before continuing collection.

Run G: boundary replay expecting current48 passed in 11.56 seconds. Live trace:
C20 frames461/464/466, source C19 467 -> S05 withdrawal468/S17claim470;
C1a481 -> S18purged482, source owner restore483 and scene484 (4310bytes).
Primary withdrawal504/restore506/scene507 (4054bytes); new host withdrawal516/
restore518/scene519 (32489bytes). No errors or socket closures at this check.
The loading overlay cleared. This validates first-entry packet flow; return
handoff and collectible accounting remain unverified. Full `go test ./...`
passed after adding the new capture family to provenance assertions; six actor
control tests and five bubble-driving tests passed too.

G's measured wreck-field revisit passed in35.88s including30s dwell. Luna
resumed the same conversation and entered the first fuselage. Sensor registry
inspection confirms all341 records of the new host scene match live keys;
only21/56 primary records match (the others belong to the reference's private
Dark Within mission). Added a strict S05 record-framing filter so subsequent
runs project only the shared primary player family4786c0e0, preserving opaque
payloads. The old Steppes host still receives its own retiring scene. This
filter was not present in run G's already-sent scene. Full Go tests pass with
the filter, including exact56-record round-trip and21-record filtering tests.
The release handler is also scoped to an active requested48/hash/kind1, so a
later private104 request cannot consume the Mothyards claim path.

G stopped after 25 Luna decisions: the fresh-traffic guard detected all activity
streams stopped. No pickup was attempted. Native log at emulator14:04 showed
a mass illegal-fragment-opcode burst; PINE stayed running, screenshot/pose
froze and RSX/SPUs remained busy. Host GDB attached read-only for backtraces
and detached, with NO inferior calls or writes. Symbols resolve RSX to
sched_yield -> rsx::thread::on_task, like the earlier AJ stall. Cause remains
unresolved; do not assign it to the server or teleport writes from correlation.
The owned emulator/server were stopped. H uses the filtered primary scene,
the measured boundary/wreck-field route and a north-facing camera so Luna can
search new ground instead of circling the first blue aircraft.

Added verify_mothyards_handoff.py: live G passes masks/purge/three references,
scenes and per-stream sequence checks; earlier F fails missing claim/scenes.
Compact G result is tracked as mothyards-handoff-verification.json in the
September11 collection analysis directory. Its scope explicitly excludes the
later renderer stall, return traversal and collection. Navigation telemetry now
also supplies the current forward and right-strafe world vectors to counter
Luna's repeatedly reversed strafe directions; controller capability unchanged.

H: combined boundary/wreck-field route passed in 46.36 seconds, including
30-second dwell. Wire verifier passes; the primary scene is exactly21 records
of4786c0e0, with no private Dark Within families. Compact filtered verification
and G's native RSX backtrace excerpt are now in the tracked September11
collection directory. Luna resumed the same fast/low thread with north-facing
camera and the new movement vectors; next objective is new northern terrain.

H reached new northern ground in three forward inputs. An actual Vandal at the
northern aircraft fired and killed the Titan (Shock Rifle, recommended Light15;
Titan Light8). This is visual enemy evidence in the newly admitted Mothyards
host, not merely a red radar sector. Tracked `mothyards-vandal-death.png`.
The driver stopped on camera mode1 before further input. A normal0.3s Square
respawn returned camera4 at the most recent memory-revisit position
(-268.796,-801.961,1.556), with all streams live and verifier still passing.
Do not infer that this is the normal retail Mothyards respawn point. Same
Luna thread resumed with instructions to sprint toward the northeast shelter
and avoid the exposed Vandal lane. No pickup/count evidence yet.

H continued: the same Luna thread reached the northeast pipeline wall and
inspected a shelter near(-238,-679,10.5), but repeatedly reversed incomplete
turns and retraced the same interior. Added the optional telemetry-only `face`
controller action, which closes the heading loop with ordinary right-stick
pulses and read-only camera measurements. Live receipts show north reached
with0.035rad error in three pulses; west/east turns also completed. This improves
turn execution, not path planning: Luna still needed guidance to leave the
shelter. Six bubble-driving tests and two Guardian recording tests pass. The
unconfirmed greenish shelter glow has no resource prompt; no collection claim.

H heading phase ended after26 decisions on a second Vandal death. Shortly
afterwards all activity traffic stopped (last1789156487), the screen froze,
and Square could not respawn. Native invalid-fragment burst at26:32.241.
Thus filtering the private primary scene does NOT eliminate the emulator
stall. No new collection, no other named area. Only Marshal-A and Khvostov
are available as DB weapons; no stronger existing loadout to equip. Preserved
measured shelter-exterior pose in mothyards-northeast-survey.json, stopped owned
emulator/server, and prepared run I to revisit that pose instead of repeating
initial field and shelter navigation. No game-state strength/health modification.

I: first entry passed again. Luna crossed the northern wreck field, became
trapped against a tree/fuselage, and stopped. Measured recovery passed8.91s.
A southwest detour then reached the western ravine and Lunar Complex entrance
approach (poses tracked in September11 collection evidence). The old Steppes
host retired at13:07:09 while primary/public host remained active; do not require
all three streams indefinitely after the first handoff. At13:07:10 the client
requested56/a9276ae3/kind1/state1; no new current reference followed. Its meaning
is unresolved, not a completed new physical area.

Vandals killed the Titan during model latency at the doorway. Immediate
controller runs from measured yard positions reached the entrance and then
interior(-530.675,-536.948,39.497), but continued fire killed it before cover.
One revisit to a corpse-adjacent pose applied its writes then correctly refused
post-write auto-selection because two transforms matched. No uniqueness check
was weakened; subsequent attempt used an earlier clear measured yard pose.
Normal respawns in I returned near(-559.271,-625.299,39.267), rather than the
last memory landing, evidence of a later in-world respawn checkpoint.

Added Linux tracked-window pause/resume commands to rpcs3ctl using the existing
Ctrl+P game-window shortcut and PINE state verification. The manual pause lasted
39.2s; the public host closed on resume at13:28:51 and reconnects were rejected
as unimplemented Restoration mission-host/resume admission. Do NOT use long
pauses for visual decisions in live network tests. Automatic pause mode was
not added. Stopped I and prepared J to revisit the controller-measured interior.
Still no Spinmetal prompt/harvest/count evidence or completed further crossing.

J: deterministic setup succeeded. The direct boundary-to-interior jump exceeded
the250-unit limit and was rejected before a write. Added the already measured
second-wreck intermediate; resumed two-hop sequence passed10.54s. The route is
tracked as cosmodrome_lunar_approach.json, explicitly exposed to enemy fire.
Fixed the route runner so a missing evidence file from a pre-write rejection
cannot mask the original remote guard error. Six story-route tests pass.

The interior still attracted the guards; Luna could not start before another
death. A four-second R1 trial from the earlier yard emptied the22-round magazine
but did not demonstrate a kill or clear the guard group. Switched the survey
toward Forgotten Shore. An exposed pipeline revisit passed10.60s, but the Titan
died during Luna's first35-second decision before any new movement. Returned
through normal respawn at(-331.469,-615.301,10.098), turned camera northeast with
controller, and resumed the SAME thread with32K compaction threshold. Routine
navigation replies now requested shorter; positions/inputs remain separately
logged. No automatic pause mode or character health/equipment changes.

Read-only reference waypoint decoder on Warmind primary connection13 found
marker frame55924 at(-330.011,-105.993,-2.246), after Mothyards entry and before
public88 entry. This is a navigation direction hint, NOT a safe landing pose.
Next survey follows the northeastern cliff/canyon toward that area. Still no
Spinmetal prompt, award, or numeric quest progress verified.

J later: east industrial wall remained blocked. Revisited I's measured western
incline(-415.985,-645.337,8.422), north-facing; guarded relocation passed5.77s.
Restored Luna compaction threshold98304 in the SAME thread; most decisions
returned in8–16s, with one30s outlier. Northern cliff exploration advanced
through(-412,-595),(-400.6,-574),(-352.5,-561), then beneath a dark rock
opening to(-368.6,-532.5). Several close-wall views caused mistaken cave-entry
or dead-end interpretations; supervisor corrections also briefly understated
the23m measured advance. No Spinmetal prompt was seen. Southward exit returned
through second aircraft(-354.7,-599.1). Next survey branch is beside the foot
of the satellite-building hill. No verified next named area or return crossing.

Added durable northern-cliff/western-incline pose evidence and the six-hop
cosmodrome_northern_cliff.json route. Format validation passes; the combined
route has not been replayed end to end. Current J first-entry wire verifier
passes all masks, purge, references, scenes and sequences. Reclaimed owned Go
build cache space when local available disk fell below1GiB; no source/capture
evidence deleted. No Go changes after the previously passing full suite.

J finally reached the waterfall canyon through the diagonal northwest ramp
from(-410,-630), via(-425.65,-611.70),(-445.38,-593.74),
(-446.97,-564.78), then a short east strafe and north advance to
(-436.30,-535.24). Earlier eastern-wall/tree routes were detours. Luna continued
past the waterfall and up the winding stream to(-445.01,-332.72,-7.37).
The final boundary stayed on LOADING for30seconds; Luna stopped atstep72.
No harvest, no rare-material increment, no completed next named area.

Live primary/public requested88/86308fe4 at frames5992/5993, then sent
state-only2 at6105/6104. The Warmind reference first emits preload membership
56319/56327, empty-peer membership56352/56353, then readiness56392/56396.
Our server previously sent none of this. Durable evidence:
shore-loading-boundary.json, mothyards-waterfall-canyon.json and
mothyards-hill-road.json in September11 collection analysis. The four-hop
cosmodrome_forgotten_shore_entry.json route is format-valid and ends with a
controller advance into this measured boundary; full replay pending.

Added shore.go: scoped preload/empty-peer/readiness, peer+mapped-ack gating,
fourth-host admission, captured-source-to-live token/descriptor/revision
projection, and live mask/epoch claim/purge for first48->88 entry. Primary
retains its existing sensor scene; old/new public scenes use Warmind captures.
Role4 locator is Tue_06162026_152357_686596@x64@tiger.service@N15C03VM0332.
Return/resume/fifth-host admission remain unimplemented. Focused shore/Mothyards
tests and full go test ./... pass (go-tests-shore.log under runJ). Built
.d1/bin/d1-v2-shore. No live success claim yet. Stopping owned J processes and
preparing K with a SQLite backup for the new route. Same Luna thread retained.

K reached orbit with deterministic setup. Before world launch, the new shore
verifier caught a source-specific ownership detail: all three Warmind streams
withdraw/restore slot6 at56545/56533/56541/56543, not the first Mothyards
entry's slot7. Corrected shore.go and its tests before the live crossing.
The complete hardware reference now passes the shore verifier, including
primary ownership restoration; the old J stuck trial fails, and J's first
Mothyards verifier still passes. Focused tests pass after correction. Rebuilt
shore binary, stopped owned K emulator/server, and started L for the live test.
No shore arrival or collection claim yet.

L first route attempt stopped because monitoring selected the last-speaking
Steppes stream, which retired normally after Mothyards entry. The primary
activity stream remained alive. Updated both visual and memory-route drivers
to bind the launch's lowest-index activity stream; a dead/stale primary remains
a failure even when another world host is alive. Fifteen focused Python tests
pass, including source-retirement and stale-primary regressions.

L resumed route reached the canyon approach but never current88. Its C15
frames747/748 changed requested88 with an empty role0 peer and omitted state;
state2 had already been sent at729/732. The previous walking run J included
state1 with the initial request. Added a scoped preload classifier for this
observed reference-only delta; focused Shore/Mothyards tests pass. Evidence is
captures/rpcs3/analysis/20260911-collection/shore-request-reference-delta.json.
Stopped L processes, backed up its DB, rebuilt, and started M. No completed
Shore transition or collection yet. No diagnostic game patches introduced;
EBOOT provenance remains the signon8443/signedmanifest manifest cited above.

M completed deterministic menus and the four measured hops, but the Shore
boundary again did not reach current88. Both streams now received preload;
C15 frames654/656 changed requested peer to role1 with empty record and omitted
state. Added that second observed delta shape with the same preload prerequisite.
Focused tests pass. Full Go suite and 15 Python tests had passed immediately
before this second delta edit. Evidence: shore-empty-peer-delta.json under the
same collection analysis directory. Stopped M cleanly and started N with a DB
backup; emulator pid227850, same custom binary/ELF.

N progressed through primary/source preparation and admitted the fourth socket,
but no host state followed. Its frame711 is a full identity+authority packet:
80800c56 at bit1, 80800b1f identity includes fixed128-byte locator and8-byte
identity arrays, plus scalars; current48/requested88 peer role1 owner0. Static
schema decoding consumed3014 of3016bits with zero padding. The old strict
subset rejected all but identity fields4/5, losing this embedded first peer
report. Frame713 then reported role2, whose state prerequisite had never fired.
Extended Go/Python identity readers to the schema's complete fixed fields and
roundtrip writer; tests preserve both arrays, exact body, and reject every
truncation/extra tail. Shore host-state accepts the initial role1 peer after
setup even before owner assignment; authorize still requires nonzeroowner.
Durable packet: shore-host-initial-state.json in collection analysis. Focused
Go tests pass. Stopped N and began O cleanly (emulator229450). Still no verified
Shore entry, resource prompt, or count progression.

O completed all16 Shore preparation phases. The route's first0.5second forward
input stopped just before the boundary, so its passive current88 wait failed.
An additional controller-forward1second moved to(-445.22,-329.09,-7.48),
photographed FORGOTTEN SHORE, and produced current88 on primary/source/newhost
at912/907/913. More than60seconds of fresh traffic and a reviewed screenshot
confirmed continued connection. Durable shore-first-entry.json preserves pose
and the verifier's incomplete result, not a full handoff success claim.

The source sent C20frame899 but no optional C19; its missing claim/purge kept
the source scene gated. Tower notes already establish abdication-only claims
and100ms coalescing. Added the same bounded wait for the Shore source, keeping
live masks/epochs and handling optional C19 first without double claiming.
Focused tests pass, including a real timer-triggered abdication-only response
and duplicate-flush guard. Revised route waits30seconds then repeats the
observed1second forward input; complete replay of this revision remains pending.
Luna resumed its same fast/low thread in O's Shore canyon while this server
change is tested; O still runs the pre-coalescing binary. No Spinmetal yet.

O Luna reached the coastal road(-421,-260) with a rusted ship hull visible
(step8), then all activity traffic stopped during the30second dwell. PINE
still reported running; screenshots stopped progressing. Native log has the
same invalid fragment-program burst at emulator09:07 as earlier public-area
stalls. Durable shore-coastal-road.json and shore-coast-stall.json preserve
measured pose and a bounded log excerpt. No prompt/collection occurred.
Added cosmodrome_shore_coast.json for this measured revisit. Full Go suite
passes after coalescing;16 focused driver tests passed in aggregate (the new
identity regression was run separately with the7-test bubble driver module).
Stopped owned O processes and started P (emulator231869) with coalescing binary,
fresh run directory/DB backup and the revised five-hop coastal route.

P's revised five-hop route passed end to end in101.4086seconds, including the
second controller advance, current88 dwell30seconds, and the measured coastal
road revisit. The live Shore verifier passes all checks: three current refs,
claim mask, purge mask/epoch, source/new-host scenes, monotonic sequences, and
primary owner restoration. Durable shore-handoff-verification.json and
shore-route-verification.json preserve the result. Luna resumed the same
fast/low thread at the coastal road; no return crossing or harvest yet.

P Luna reached(-386,-250) but died to a Dreg during a38.7second decision.
Reviewed GUARDIAN DOWN screen identifies Dreg/House of Devils/Shock Pistol,
recommended Light20. Streams stayed live. The model incorrectly called the
health/shield bar a progress bar; its instructions were corrected. Square
respawn restored camera4, and the measured coast-only replay passed in8.83s.
Durable shore-dreg-death.json/png preserve this entity evidence.

A second visual attempt made short moves east to(-376,-233) and again died
under fire. Square respawn remained connected; the coast-only replay passed
again in8.83s. This does not validate the retail respawn location: live return
positions matched prior memory relocation points. Updated the same Luna thread
with a north-facing route and longer runs toward cover, avoiding the repeatedly
lethal eastern cliff shelves. No resource prompt or count change was observed.

P's third Luna continuation reached the pillar road near(-403,-213) but died
again to a Dreg. The attempted respawn subsequently did not advance: every live
activity stream stopped while PINE still reported running. Native log repeats
illegal fragment-program rejection at emulator19:15. A host-GDB sample (host
PID4111550, container PID231869) shows the main PPU in semaphore wait, RSX in
on_task/sched_yield, and SPUs active in DMA/atomic paths. This does not isolate
why the game stalled. Detached after sampling. Durable shore-late-stall.json
and shore-pillar-approach.json preserve bounded evidence. The collection
incident analyzer decoded all envelopes without errors; no Square collection
attempt occurred. Distinct incident groups remain semantically unassigned.

Current result: first Steppes->Mothyards and Mothyards->Shore entry are verified;
P's complete five-hop coastal replay passed101.4seconds and two coast-only
revisits passed8.8seconds. No return, further public-host admission, whole-map
coverage, Spinmetal prompt, harvest award or quest increment was verified.
Luna remains too vulnerable during decision pauses on this low-level Titan.
Requested optional user landmarks from the entrance stream/pillars into cover.
Stopping the wedged owned P emulator/server; no settings or game patches changed
in these Shore trials. Code remains uncommitted among the preexisting worktree
changes; unrelated notes/client-world-debug-tripwires.md was preserved.

## 2026-09-11 — Q manual memory survey after user steering

User requested manual memory hops after the new load zone, with emphasis on
cliff recesses while they looked for a resource route. Restarted the same custom
headless GPU-host emulator and unchanged Shore server binary, using a SQLite
backup of P. Deterministic menus and the five-hop Shore entry passed in
101.085 seconds, including the 30-second current-88 dwell. All nine first-entry
wire checks passed again. Durable verification:
`captures/rpcs3/analysis/20260911-collection/shore-manual-entry-verification.json`.

Runtime: a7950x / d1-bubble-20260910b, /run/bin/rpcs3, the existing
EBOOT.1.24.signon8443.signedmanifest.elf. Patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Ignored detailed evidence is in `.d1/runlogs/collection-map-q`. Cleared the
reproducible local `.d1/gocache` because the host had only 283 MiB free; did not
remove captures or other builds. No emulator/server source changes or rebuild.

The run-local `.d1/shore-probe.py` wrapped live activity/UUID checks and standard
`rpcs3ctl.py memory actor --physics-component auto` writes, retaining expected
pose checks, unique actor/physics discovery, and the 250-unit limit. Requested
and actual positions were recorded separately. A helper error after a write is
not proof that no relocation occurred: gravity can settle at another height,
and discovery can fail while falling. Each available landing screenshot was
reviewed manually before deciding the next target. This was manual root-agent
exploration; Luna was not running.

27 probe/inspection attempts are summarized in the durable artifact
`captures/rpcs3/analysis/20260911-collection/shore-manual-survey-q.json`.
Inspected the eastern snowy cliff base, hull exteriors, a sheltered hull
interior, broken-boat deck, open bank overlooking the boats, and western seawall
rocks and road. No Spinmetal node/prompt was recognized. The open bank around
(-319.8364, -74.9815, -6.7196) and seawall road around
(-470.0578, -120.1389, 7.6400) were revisited successfully. Rocketyard was not
reached. No additional load-zone or return-handoff claim follows from this.

Failures/exclusions: a Shank killed the Titan at the eastern slope. Guessed
cliff height (-190,-20,-6) and south-road target (-470,-170,7.7) landed beneath
terrain. (-330,30,0) and (-480,-60,12) led to the sea's TURN BACK region.
These targets are excluded, not evidence of empty collectible locations.
Several misadventure deaths followed. The final south-road target became a
repeated falling respawn; standard actor discovery refused live recovery while
falling/dead. A short attempted controller road-bend measurement happened after
recovery had failed and produced no valid coordinates. Stopped rather than
weakening the guards. No emulator-stall diagnosis was made for Q.

Added `tools/input_examples/routes/cosmodrome_shore_survey.json`: five previously
verified entry hops plus four measured endpoints (hull, open bank, seawall base,
road). Format validation passes; the full nine-hop sequence has NOT been run.
It makes no collection assertion. Keep the excluded probe list when extending
it; nearby coordinates do not imply the same ground height or collision safety.

The collection traffic decoder reported zero envelope errors. Incident groups
were 469/2841/1623 (1), 2665 (1), 606/1484/1662/2184 (2), 469/2952/174 (7),
606/1165/1662/2658/2184 (6), 1432 (1), 1432/2214 (1). Their payload semantics
remain unassigned. Square inputs were respawns, not harvest attempts. No item
award or rare-material counter change was verified; absence of a found node
does not prove resource spawning is absent.

Owned emulator PID 235412 and server PID 46004 stopped. Final remote status had
no emulator process. No staging/commits; unrelated worktree edits preserved.

## 2026-09-11 — R VNC handoff at user's request

Relaunched the same Cosmodrome entry via Restoration (clarified that standalone
Patrol launch remains unsupported), using a SQLite backup of Q, unchanged
Shore server binary and custom headless emulator. Run evidence:
`.d1/runlogs/collection-handoff-r`. Deterministic title/character/orbit/Director
inputs completed. Verified playable camera mode 4, fresh primary traffic,
selector 08c395f3cf0b10f4b3a6a406 and current reference 56. Handoff pose was
(-8.931621,-682.488159,8.717772). No memory relocation in this run.

Cleared all remote pad overrides and focused the tracked game window for VNC.
Existing x11vnc remains on a7950x loopback port 5999, reached with
`ssh -N -L 15999:127.0.0.1:5999 a7950x`; no VNC password. Deliberately left
emulator PID 238644, server PID 46789 and VNC running for the user. No automated
movement driver is active. Packet trace continues; user will navigate to the
Spinmetal location they found. Patch provenance is unchanged from Q.

### R: first user-matched retail Spinmetal position

User reports Spinmetal at this corresponding location on their real system in
Patrol. Read-only emulator snapshot: (-98.619339,-677.807556,8.415588),
yaw/pitch (1.340261,0.351707), current reference 56, Restoration. Screenshot
shows a rusted two-post sign and rocks; no emulator node/prompt visible. Saved
`captures/rpcs3/analysis/20260911-collection/spinmetal-reference-01.json` and
matching PNG, plus the first endpoint in
`tools/input_examples/routes/cosmodrome_spinmetal_reference_locations.json`.
User retains VNC control; no inputs or memory writes sent.

### R: second user-matched retail Spinmetal position

Read-only camera reference [2.3332200050354004, -648.6981811523438, 9.285874366760254], current reference 56.
Screenshot beside a rusted vehicle cab shows no node/prompt. Actor discovery
failed four reads (no matching local-player transform); saved camera basis
instead and did not weaken the guards or invent a root pose. Durable JSON/PNG:
`captures/rpcs3/analysis/20260911-collection/spinmetal-reference-02.json`.
Added to pending camera references in the comparison route, not executable
hops. User retains VNC control; no input or memory writes.

## 2026-09-11 — Native Patrol comparison, runs S/T/U

User requested a normal Cosmodrome Patrol launch and visits to both retail
Spinmetal reference locations. R was stopped. S uses a SQLite backup of R;
its isolated Titan fixture is level 17 with `last_destination=mars` and
`last_destination_debug_set=true`, exposing the existing Mars full-companion
Director catchup. This is test setup, not earned progression. The original
save is preserved. No activity override flag is used.

S selected PATROL THE COSMODROME with native selector
08f4baea4f10d7e5ee830d, but the old selected-account fallback loaded TOWER
PLAZA. The absence of a native Patrol bootstrap was confirmed visually and
on the wire. S was stopped. New `v2/internal/bap/patrol.go` uses initial
July 30 hardware streams 10/11 from
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`.
It binds two streams to a Patrol launch instance, uses separate service
locators/tokens, emits capture-derived setup/scene/ownership phases, and
retires the instance on another selection. It does not implement arbitrary
Patrol host transitions or resource awards. Explicit research carrier
launches retain their earlier path.

T reached both stream commits and the first player sensors, but missed the
world sensor-ready burst: RPCS3 coalesced C06 differently (1086/354/257 bytes,
first indices 17/21/17) from hardware (1057/340/312, with the last beginning
at index 25). Both send the later d7f68da0/1/46 readiness record. The handler
now flushes the pending sensor-ready response on that final readiness record
before its final membership response. This is a bootstrap sequencing
inference, not a general sensor decoder. The ordered/idempotent behavior has
a focused regression test. T closed its secondary stream before rendering
and was stopped. U is the retry with that fix.

All Go packages passed `go test -p 1 ./...` after updating fixture-source
checks for Patrol. The first broader run exhausted local disk space;
reproducible stale Go build-cache entries were removed and the serial retry
passed. The later focused Patrol tests also passed. Patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`;
custom headless GPU RPCS3 binary and client are unchanged.

### U outcome: playable Patrol, both references inspected

U completed all 16 bootstrap phases and rendered the normal Cosmodrome Patrol
world, with a playable actor at (47.222626,-738.731384,10.271240). Initial
black screenshots preceded rendering; later Circle dismissed the tutorial.
The first saved root matched the sign exactly, with no node/prompt. A Dreg
killed the Titan during the longer inspection; Square respawn succeeded.

A bounded above-ground landing probe at reference 02's camera X/Y reached the
cab. The write returned unverified after applying because actor rediscovery
failed. Three/four retries encountered the existing evidence-file guard and
did not overwrite the evidence. A later level-pitch read independently
validated settled root (2.382932,-648.711914,7.630956). A steep-pitch rewrite
also returned unverified; controller looking reproduced the user's reference
view, with no Spinmetal or harvest prompt. The issue is camera/root matching
at steep pitch, not a lost location. A stronger upward controller input
restored discovery. No guard was relaxed.

The new native-Patrol two-hop route then passed in 16.654 seconds with 3 seconds
at each endpoint. The earlier combined replay attempt failed before writes
because actor discovery was still outside tolerance. Both observations and
the passing replay are preserved under
`captures/rpcs3/analysis/20260911-collection/patrol-spinmetal-comparison.json`
and `patrol-spinmetal-route-verification.json`, with native spawn and both
matched-location PNGs. Inventory rows and progression JSON matched the
pre-launch save. No collection or rare-material count increment was observed.

Final `go test -p 1 ./...` passed, as did the focused coalesced-readiness test
and route validation. Owned U emulator PID 242204 and server PID 47702 stopped;
remote status confirms no emulator process. Original saves and all local
run evidence remain preserved. No game/emulator patch changes or commits.


## 2026-09-11 — V native Patrol VNC handoff

User corrected the earlier retail comparison: the assumed Steppes spots were
not confirmed on Xbox One; they found a resource in Mothyards instead. The
empty Steppes views do not establish a spawning defect. New hardware capture
`captures/ps3/traffic/20260911-190224/` was noted but not analyzed in this
handoff pass. Current notes now reflect the correction.

Run `.d1/runlogs/patrol-handoff-v` uses a SQLite backup of U and unchanged
`.d1/bin/d1-v2-patrol`, started by `.d1/patrol-serve.sh` with the existing LAN
listeners and no activity override. Server PID is 51016. Client binary and
patch provenance remain unchanged:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Launch detail for future runs: “headless” here means the custom no-GUI game
window on Xvfb :99, not RPCS3's strict `--headless` flag (which yielded no VNC
view). The first no-GUI retry lacked the Qt plugin environment and exited;
the established container launch environment fixed it. Successful invocation:

```sh
ssh a7950x 'docker exec -e DISPLAY=:99 -e QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms d1-bubble-20260910b bash -c "ulimit -s 65536
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcs3 --boot-path /root/.config/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 20"'
```

Successful emulator PID 244998. Standard deterministic menu setup passed
character selection and orbit; no Luna driver or memory relocation was used.
The run-local launch script reuses U's calibrated native Patrol menu inputs.

V reached the native Patrol first-person spawn (camera mode 4), with camera
position (47.222626,-738.731384,11.921240). The initial transient rendering
artifacts cleared in the handoff screenshot. Dismissed the Super Charged
hint, cleared all remote pad overrides, and focused game window 2097159 using
`xdotool windowfocus` (the window manager does not support windowactivate).
Both deterministic scripts have exited; no automated movement remains active.
Server 51016, emulator 244998 and existing loopback VNC 5999 are deliberately
left running for the user's requested exploration. Packet tracing continues
under the run directory. VNC tunnel remains
`ssh -N -L 15999:127.0.0.1:5999 a7950x`, with no VNC password.
