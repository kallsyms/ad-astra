# 2026-09-17 — The Warmind implementation and live verification

Work is isolated on branch `work/warmind-20260917`. Emulator/server run on
`a3950x`, container `d1-tower-pair-2-20260913`, with own loopback listeners,
SQLite database, traces and tools under `/run/mission-warmind-20260917`.
No other container or existing process was controlled. The initial active
emulator list contained only defunct processes. Existing config/RPCN/IPC
files were backed up before setting both PPU and SPU to LLVM and selecting a
distinct public RPCN identity.

RPCS3 SHA256`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`
includes the surface dependency-cycle fix. EBOOT UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`; patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No gameplay client patches, NPC health edits or completion pokes were made.

The database was copied via SQLite backup from the existing successful
DarkWithinAD Titan demo, preserving its inventory and initial mission unlocks.
The visible character card is Titan40/light8. Initial publicRPCN profile setup
required normal Join-and-Conquer dismissal, screen bounds, brightness and
subtitle choices before reaching character select. LLVM built the existing
SPU cache and reached title normally. A second boot uses that cache.

## Protocol/content work

Mapped native Warmind launch54845 and both initial admission streams, including
an extra duplicate global/clock pair within heartbeat2. Only that unchanged
pair is removed to reuse the existing admission interleave.

Recovered package objective names from mission registry79d97fdd and final
encounter85639451. The mission script is independent from transport and uses
declarative capabilities. Public interaction evidence belongs to role3 for
the vehicle grid, role4 for both amplifiers, and role1 for the final terminal.

Generalized private transitions by activity/content/source role. Focused tests
caught and corrected an initial hand-converted Warmind hash typo:3054488556 is
`b60fcbec`. Tests exercise actual capture reference, preload generation refresh,
source-role4 destination/purge retention and source mapslot calculation.

Private runtime fixture export originally dropped connection markers used by
projection readers. The exporter now preserves minimal markers without endpoint
or key metadata and normalizes explicit connection indices. Three tests cover
grouped and interleaved input plus missing identity rejection.

Whole `v2/internal/bap` and `v2/internal/game` test suites passed before the
next explicit-index projection improvement. Mission-specific live objectives
are not yet verified; record each new result below without overstating it.

## Adapter integration and initial live menu check

Completed authored-name bindings for the vehicle grid, amplifiers, terminal,
array and arrival/guard triggers in the full22-scene catalog. Registry identity
is scoped by activity and scene. Scene serialization remains capture-backed.
The script requires active-then-cleared native evidence for every normal-tier
squad, then the exact array destruction report. Wave2 currently waits for all
wave1 squads; hardware overlapped the last squad, so this is conservative pending
recovery of its authored overlap condition. Tests cover missing interaction
parts, repeated amplifier evidence, premature squad clears, repeated sequence,
premature array events and duplicate completion.

All bap/game tests pass. A live LLVM run reached Titan selection, orbit and the
Earth map. A LevelUp tutorial dims that map; the image alone does not establish
locked missions. No progression edits were made. The server/client were stopped
and restarted to include the completed adapter, still using the isolated copy.
No in-world Warmind objective is yet verified.

## Live launch blocker after tutorial

After opening the subclass menu with Start/Triangle and purchasing the available
Flashbang Grenade via Cross, the tutorial overlay cleared. Earth remained gray
with no mission card or selector change when an exact node was hovered and
Cross held0.5seconds. Evidence:
`progress_logs/warmind-20260917-evidence/earth-node-unavailable.png`.
The parallel Restoration client reproduces this using a fresh demo seed. No
eligibility/progression/entitlement mutation or launch override was applied.
The parent agent is investigating the shared launch state. This evidence is a
menu failure, not Warmind in-world verification.

## Capture-backed combat XP

Integrated the shared Warmind-specific combat XP mapping from all63 native kill
reports (1685XP), separately from mission3700 and owned-quest500. The script's
capability bounds each combat grant to1..55. Tests verify duplicate event
idempotence and rollback above55, alongside the full bap/game suites (pass).
The launch blocker remains under investigation; these are protocol/runtime
checks, not live mission rewards evidence.

## Sparrow objective reward

Decoded main frames 55863–55865 after the role-3 interaction at 55811. Frame
55865 creates kind `8dc9`, selected slot 143, equipped slot 10; its selected body
consumes 5313 bits with seven padding bits. Reduced evidence is
`progress_logs/warmind-20260917-evidence/sparrow-award.json`.
The new bounded DB helper commits the grant, history and receipt atomically.
A character-level receipt prevents duplication across mission instances and
prevents restoring a dismantled Sparrow. Existing vehicle ownership/equipment
is preserved. Focused tests cover wrong mission, first grant, retries, existing
vehicle and a later replay after deletion. The adapter's existing named
`warmind_reach_shore` command publishes current inventory before objective
projection; no arbitrary script item-grant capability was added.

## Combined stored account-state control

Backed up the isolated cloned Titan DB, then explicitly provisioned only its
`local-account` account history and offers from the tracked demo JSON. Every
character progression JSON string was compared before/after and remained
identical. This is diagnostic trial setup, not a normal-user migration or
mission unlock policy. The account hashes and sanitized runtime receipt are
`progress_logs/warmind-20260917-evidence/account-state-provision.json`.

The restarted custom RPCS3 used PPU and SPU LLVM. A read-only PINE byte read
confirmed the BE32 account pointer at `0x01ab6258` and native offer bytes at
`account+0x4f80`: slots 14, 15, 16 and 221 were all decoded true (2). Despite
that, Earth nodes stayed dim; centering the Mothyards star and pressing Cross
opened no activity card. Screenshot:
`progress_logs/warmind-20260917-evidence/account-state-earth-unavailable.png`.
This excludes missing delivery of those account offer flags as the sole
blocker. No character prerequisites were changed in this control.

The Sparrow delta builder includes the four owned history entries and current
equipment. Central stored-progression publication may expand root 11 to full
current persisted history, so the builder test does not assert that final
outbound history contains exactly four entries. The shared post-enqueue tests
verify sparse updates do not inject activity/participation initialization.

## Live Director admission and opening

After the account-state control, explicitly matched the isolated account display
name to its assigned RPCN identity and made the displayed level40 consistent
with the package-defined character-level progression: hash1716568313, slot5,
value0=346000 (sum of the first40 package steps). The previous total was101696.
The initial slot5 baseline was updated to the same total. Existing value1/2,
native history and unlock flags were preserved. The pre-change SQLite backup
remains private; sanitized receipt is
`progress_logs/warmind-20260917-evidence/level-identity-provision.json`.
No mission prerequisites, owned quest or scalar native_values were added.

The restarted trial showed active Earth nodes and the actual **The Warmind**
Level4/Easy card at the northern Forgotten Shore star. Screenshot:
`progress_logs/warmind-20260917-evidence/warmind-director-selectable.png`.
The previous control tested the Mothyards star, not a positively identified
Warmind node; it must not be treated as conclusive Warmind-specific gating.
Identity and coherent XP changed together, so this trial does not isolate which
resolved the all-dim map appearance.

Normal Cross selection and Launch created a Warmind instance, rendered native
fly-in dialogue and delivered `warmind_link_sparrow` on opening readiness.
First-person Steppes spawn was measured at (50.4009,-734.6390,9.6408).
The existing player-only vitality helper applied its bounded100x assistance;
no NPC or mission state was changed. The measured western boundary route then
passed the primary56→48 transition into Mothyards. A single Luna-low controller
conversation began in-world and observed **FIND THE VEHICLE GRID**, with the
visible objective marker. Mission completion and rewards remain unverified.

## Sparrow objective verified live

The actual Deploy Ghost prompt was reached inside the shed at approximately
(-255.23,-823.85,7.20). A four-second physical Square hold at the observed
13–20FPS triggered native incidents2934/2805 and matching object sensor sequence2.
The script advanced to `reach_shore` and delivered the corresponding objective.
The client displayed the Sparrow S-10 reward and Sparrow Training overlay.
The DB contained exactly one `sparrow-link` receipt after dwell, one equipped
Sparrow S-10 and history530/613/617/708=true. Evidence:
`progress_logs/warmind-20260917-evidence/sparrow-live-frames.jsonl`,
`sparrow-live-result.json`, `sparrow-training.png` and `objective-poses.json`
in the same directory. The earlier “Here’s the Sparrow link!” proximity line
was not an interaction or advancement; the controller’s provisional claims
were corrected against native events and persisted phase.

The cloned test DB had no equipped weapon. Its owned Khvostov7G-02
(`60000019d4579372`) was still in the backpack. Normal Character UI hover and
Cross equipped it during the mission, immediately restoring the held weapon
and25/293 ammo HUD. This required no grant, server behavior change or restart.
The server had correctly projected the previously empty equipment slots.

## Shore handoff passed; subsequent travel failed

The measured Mothyards48→Shore88 route passed in93.5seconds, including dwell.
The primary and destination world-role4 received their respective scenes.
A later reuse of the previously measured `broken-boat-overlook` endpoint from
`cosmodrome_shore_survey.json` failed in this Warmind run. The preceding coastal
road endpoint remained playable. At (-319.8364,-74.9815,-6.7196), the view first
showed terrain, then became black with camera mode5. Player actor inspection
correctly rejected further travel. Networking and Character UI remained live.
One normal Cross press did not recover gameplay. No additional player-memory
writes or alive/completion changes were attempted.

The failed route is retained only as negative evidence under
`progress_logs/warmind-20260917-evidence/shore-negative-route.json`, with the
small BAP interval in `shore-failed-hop-frames.jsonl` and summary in
`shore-failed-hop.json`. Primary authority cleared Current to the null reference
(index-1/hash811c9dc5); the original Shore admission had completed before this.
Neither a death nor an initialization defect has yet been established as cause.
Do not reuse this endpoint as Warmind-verified travel.

Opening Character UI also showed that after the first explicit primary equip,
legacy armor/subclass slots disappeared and Light fell8→2, although persisted
armor items remained `container=equipped`. The parent agent is investigating
that shared equipment projection issue; this run is retained for live resync.

### Equipment investigation correction

The parent compared actual outgoing main frame3494, the DB and a later stable
screenshot. All subclass/armor slots0..5 were nonzero, as were Khvostov6,
ship9, Sparrow10, Ghost11 and cosmetics12..15. Only special7/heavy8 and unused
slots16..19 were zero. The icons had been temporarily loading; no equipment
loss or projection defect was found. Light2 correctly recalculates the seed's
actual item powers after equip; the prior cached8 was stale. No shared equipment
code change was made. The client was restarted normally for another mission
attempt, preserving the earned Sparrow and equipped owned Khvostov.

### 2026-09-18 03:58 UTC — restart packetization blocker

G selected the normal Warmind Restart action but remained in flight. This was
not a dead emulator: both activity sockets continued sending requests. The
successful F primary frame786/context33 had a 130-byte C15 containing current
insertion56/hash `ae62b01b`, role2 peer ownership, cleared requested reference,
state0, and identity field4 matching that owner. G split these into frame6075 /
context32 (121 bytes, world reference) and frame6077/context33 (10 bytes,
identity field4). The length-only handoff classifier ignored both, withholding
the opening scene. Screenshot: `warmind-20260917-evidence/g-split-handoff-flight.png`.

The Warmind startup adapter now rendezvous-validates both components, matching
nonzero world and identity owners, after authority5. Either packet order or a
coalesced report is supported. Wrong world/owner, missing admission, secondary
role, malformed input and repeated committed handoffs are rejected in tests.
The separately observed secondary271-byte peer report is also decoded rather
than compared by byte count; that mismatch occurred in both F and G, so it is
not claimed as the distinguishing cause. The original strict scene reference
and peer predicates remain required. Full BAP/game/DB Go tests pass. H is the
next live verification run, with the same owned profile and LLVM emulator.

### 2026-09-18 04:05 UTC — H startup and repeated Sparrow verified

H reproduced the problematic121+10 primary report split. The second owner-only
report now emitted the expected handoff scene; opening-ready followed at
04:01:25.510Z, camera4 first-person, with the owned Khvostov visible. Instance
`warmind-7f8932ff0e3d681a6e23f817c8a54906`. Sanitized resolution evidence:
`warmind-20260917-evidence/h-startup-diagnosis.json`; the F/G comparison is
`warmind-20260917-evidence/g-startup-diagnosis.json`.

The measured Mothyards crossing passed in13.5seconds. The Sparrow terminal pose
reproduced a visible Deploy Ghost prompt, but full-screen OCR missed it against
the bright doorway. Human screenshot verification preceded real Square6seconds;
native completed interactionsequence2 advanced reach_shore at04:04:30.877Z.
The initial draft incorrectly requested a2665 trigger check for this object
interaction; that check failed after actual progression and was removed. The
route therefore still requires explicit before/after mission-phase review and
human prompt fallback; it is not claimed as fully unattended objective proof.
Before/after S-10 ownership remains exactlyone equipped item with the original
runtimekey`6a5ad92bfb41dad1`, with no repeated grant. Durable DB summary:
`warmind-20260917-evidence/h-sparrow-repeat.json`.

### 2026-09-18 04:08 UTC — Shore arrival through ordinary walking

H repeated the Shore boundary route in93.6seconds and coastal road endpoint
in12.4seconds, both playable. The same Luna-low conversation resumed on foot;
its first short movement triggered native shore_arrival at04:08:05.151Z and
advanced to Amplifiers Scanned0of2. Observed checkpoint pose is retained in
`warmind-20260917-evidence/h-shore-arrival-pose.json`. NavMode subsequently
showed both actual floating amplifier waypoints. The screen-fixed diamond beside
the objective header is not a waypoint; controller guidance now distinguishes
those and clarifies Select versus Square and the bounded face helper. No
unverified broken-boat-overlook hop was repeated.

### 2026-09-18 04:21 UTC — first amplifier live completion

Normal on-foot navigation reached the ship-side stairs and actual Deploy Ghost
prompt at approximately(-359.07,-115.69,-2.35). Two bounded Square4second holds
followed by ordinary settling produced native object`96268dc5:4:44` sequence2.
The server emitted `warmind_amplifier_ship` at04:21:02.477Z and the UI changed
to1of2. This establishes the endpoint identity independently of authored
antenna1/2 naming, which is not a reliable ship/coast mapping by itself.
Evidence: `warmind-20260917-evidence/h-first-amplifier.json` and
`warmind-20260917-evidence/h-first-amplifier-1of2.png`. No NPC health, scan state
or completion value was edited. Fallen remained active around the device.

### H second-location bound and fresh I setup

H verified Shore arrival and first amplifier object44 (1/2). Two explicit
package-position-derived placements near the second authored antenna were
performed with parent authorization. Both wrote the requested pose but immediate
verification failed while falling; later reads showed camera4, stationary and
rendered terrain. Neither position yielded a verified Deploy Ghost prompt.
A final bounded camera-only inspection also found no prompt. No second
interaction was attempted, so this is a navigation limit, not proof of a failed
interaction handler. Journals are h-second-derived-placement.json and
h-second-derived-north-placement.json under the evidence directory. These points
are not promoted to safe routes.

For fresh I, the private profile is backed up and explicitly prepared with owned
quest98b7, DarkWithin objective2024917207=1 and Warmind2024917204=0. This replaces
only the test profile's owned Retrieve Your Ship quest60000019d45798ec with
60000019ee0098b7 at slot278. The helper source is preserved in
warmind-20260917-evidence/explicit-quest-prerequisite.go.txt. This is isolated
trial setup, not inference performed by the mission server.

### I repeat opening and first amplifier

The corrected token/rebase build passed the focused Warmind and full BAP/game/DB
checks. I launched normally through Director at04:52:40.847Z, openingready at
04:53:19.578Z, and Sparrow native completion at04:54:46.769Z. The same unique
S-10 remains equipped; quest counters remain the explicit[1,0] baseline. Both
emulator decoders are LLVM. Player vitality100x was applied with the existing
bounded helper; the evidence records exact player-only writes.

Shore admission and measured coastal checkpoints passed. Relocating to the H
post-arrival pose did not itself trigger arrival; the same Luna conversation
then walked forward2seconds, yielding native shore_arrival at04:58:31.949Z.
The measured first-amplifier route reached a real Deploy Ghost prompt; its
Square interaction completed natively at05:00:37.813Z and the HUD showed1/2.
Evidence: warmind-20260917-evidence/i-opening-sparrow.json.

The H east-side second-building pose also replayed with stable terrain, but its
label as an interior point was premature: the west-facing wall blocks access.
Parent read-only entity resolution tied object43 to the second package vector;
Luna is following the wall south to find an actual opening. No second scan is
claimed yet.

### I second amplifier prompt and unresolved scan

Parent's read-only entity probe confirmed object43's actual position and
orientation. Bounded walks around the east and south walls did not reach the
prop. A single explicitly authorized placement directly above that entity
(-249.091415,5.798523,8.168775) wrote successfully but its immediate check was
unverified while falling. No retry was made. A later read found the player
stationary inside the ruined room; turning south revealed the orange amplifier
and actual Deploy Ghost prompt. The prompt screenshot, exact pose and journal
are retained as i-second-amplifier-prompt.png and i-second-above-entity-probe.json.
This derived placement is not a navigated/safe route claim.

Two controller holds of4seconds followed by6second waits, plus one continuous
operator hold of8seconds, did not advance the visible1/2 counter. Full C06 and
incident analysis is pending; first-record-only parsing is insufficient to
conclude that no object43 report exists. The nearest unit from the targeting
helper points at the terminal area and was not identified hostile; no firing
was authorized against it. Only camera angles changed during the zero-fire
review. The helper's hardcoded /run/tools path was parameterized with --control
because the isolated owned emulator registry is under this run's tools path.

### I second amplifier audit and persisted closure candidate

The full primary/world trace audit found 553 C06 batches and 843 decoded records,
including 35 family-4 records. Four family-28 decoding failures occurred before
the second room; none followed the actual prompt probe. Object 43 had only its
initial report; there was no hidden second interaction in a batched message.
The real Square holds therefore did not produce a second server interaction.
I was stopped with one amplifier completed and no mission award.

Native object/cage lifecycle updates omitted by the initial implementation are
now registered as six named, endpoint-specific projections. Their 9/10/11-second
deadlines persist with the accepted scan and rearm after durable outbox draining.
Ship timing is +8.989/+9.989/+10.990 seconds; coast +9.007/+9.811/+10.803 seconds.
Only native interaction evidence creates the timer. Tests cover both endpoint
orders, reopening, early/out-of-order ticks, duplicate stages, and unavailable
or retired streams. This is a capture-grounded candidate for releasing Ghost;
causality remains unverified until J. Both LLVM engines remain required.

J explicitly equips two additional isolated trial weapons through the normal
store grant/equip helpers: power-400 Shadow Price (raw 8914, legendary primary)
and Gjallarhorn (raw 8825, exotic heavy). The previous Khvostov remains owned in
the backpack. This is documented harness provisioning for real client combat,
not an earned mission reward. No ammunition, NPC health, kill counters, or mission
completion state was changed. The source helper and grant receipt are preserved
in `warmind-20260917-evidence/explicit-combat-gear.go.txt` and
`explicit-combat-gear-j.json`; the latter records grant-time backpack state,
followed by successful EquipItem calls. The existing owned 98b7 quest remains.

J's configured power400 exceeds the PS3/TTK335 cap and is explicitly an assisted
combat test value, not a retail equipment baseline. Keep this limitation attached
to J results; subsequent profile preparation should use at most335. The client
was already booted when this correction was identified, so J retains its exact
recorded setup for this release-sequence comparison.

### J both amplifier scans live verified

Normal Director launch created `warmind-9536083d07581f7f7769ab01777633e9`.
Both decoders were LLVM. Sparrow completed05:48:07.587Z and Shore arrival
05:51:17.549Z. At the measured first prompt, real Square4+wait18 completed ship44
05:54:08.815Z. Its persisted release stages delivered05:54:17.815,
18.815,19.815Z while the emulator ran continuously. Replaying the previously
measured actual second prompt passed OCR. The same Luna conversation held
Square4+wait18; object43 completed05:56:09.883Z and Skywatch activated
05:56:09.885Z. Coast release stages delivered05:56:18.883,19.883,20.883Z.

Unlike I, J successfully advanced from the same actual second prompt pose.
The comparison combines missing endpoint closure, sequence-clock rebasing,
and stale completed-endpoint evidence rejection; it does not isolate any single
change as the cause. Durable state, input batches, poses and command timestamps:
`warmind-20260917-evidence/j-amplifiers-complete.json`. The mission is not yet
complete. Continuing to the private Terrestrial admission and real encounters.

J did not reach the private encounter. A post-scan return via two measured Shore
poses finished05:57:50Z with both after-checks camera4 and zero velocity. Later,
before the next driver sent input, camera5/black appeared at the coastal road.
Primary requested empty, then ordinal48 with Shore hash, then88 with empty hash,
and eventually cleared Current. This is not a proven AFK event or an immediately
invalid pose. Backtracking near the Mothyards canyon boundary is under review.
Both scan success and the later failure are preserved separately in
`warmind-20260917-evidence/j-postscan-road-clear.json`. Own client/server stopped.
K includes the captured pipe-room door policy and complete-command validation,
and corrects only the two explicit test weapons from400 to335 in both item power
and talent itemLevel; receipt `gear-k-cap-correction.json`. Existing quest and
mission progression remain untouched. Next travel will avoid returning toward
the Mothyards boundary after the scans and will record normal controller travel.

### K repeated amplifier proof and private approach

K normally launched instance `warmind-7742ce2146bc1a7ff3d39cad1ed6fb8b` with
both LLVM decoders. Sparrow completed 06:13:13.768Z and Shore arrival
06:16:42.481Z. Real Square inputs completed ship44 at 06:18:27.532Z and coast43
at 06:20:00.019Z. Their persisted release stages arrived at +9/+10/+11 seconds;
Skywatch activated at 06:20:00.021Z. Evidence, actual input batches and durable
state are in `warmind-20260917-evidence/k-amplifiers-complete.json`.

K uses the explicit owned test weapons corrected to 335, player-only vitality
assistance and measured player-pose travel. No NPC vitality, ammunition, kills,
or mission state was written. The owned 98b7 quest baseline remains available
for eventual completion verification. The private encounter is not yet reached.

A read-only PINE sampler records transition controller, accepted stage, error
latch and copied diagnostic state once per second without pausing or writing.
It confirms stable stage36, pending36, error0 and unchanged empty error latch
through the second building exit and measured return to the first amplifier and
seawall road. Each measured return was followed by real movement and at least
22 seconds of continuous emulation before further travel. Subsequent navigation
uses the coastal road south around the cliff, following the walkthrough rather
than attempting the direct west-facing retaining wall. These are assisted
navigation checkpoints, not a verified continuous route to the private complex.

K trace review corrected the navigation interpretation: the first southwest climb
from the seawall DID enter private72 preload. Primary and Shore role4 requested
72/b60fcbec generation8 at 06:35:13.648Z, between measured player poses
(-475.995,-128.534,8.233) and (-483.888,-137.963,11.403). Retreating east canceled
it. A second westward approach requested generation9 at 06:35:58.937Z, ending
near (-480.599,-144.898,9.192); another east retreat canceled it. These are
measured preload-boundary brackets, not verified private landing poses.

The shared private generation rewriter skipped 67 bits with a reader limited to
64, silently retaining capture generation10 instead of either requested value.
Root fix897ba3d replaces the skip with bounded reads; focused native-fixture and
Warmind tests pass. The visible rock shelf therefore cannot establish that this
was the wrong route. K's later southward fence gap also requested public48 and
was stopped; no private72 Current or encounter was reached. The error sampler
remained stage36 with no latched error before shutdown. Exact authority events,
poses and bounded wire prefixes are in `k-private-preload.json`.

Own K client342547 and server342522 stopped. L starts with the generation fix,
defense monotonicity follow-up and unchanged capped-gear/quest profile. PPU/SPU
remain LLVM; no private admission or mission completion is claimed yet.

### September 18 addendum: L generation acknowledgement and real road route

L instance `warmind-6115fc4c14aaa94525e2f2a895877b79` normally launched at
06:52:13.720Z with both LLVM decoders, the same capped test gear and explicit
98b7 counters (Dark Within complete, Warmind zero). Sparrow completed at
06:54:24.156Z, Shore arrival at 06:57:09.493Z. Actual ship44 and coast43 scans
completed at 06:58:48.077Z and 07:00:17.750Z; all six persisted release stages
ran at +9/+10/+11 seconds. The phase remains `infiltrate_skywatch`.

The private72 request at 07:03:43.924Z carried generation5, and both source and
primary responses now preserved that live generation. First State2 arrived at
07:10:44.836Z, before the first road fall. Ordinary movement and respawning
subsequently repeated State1/2, then both streams reported State3 at
07:26:12.790Z. Matching generation acknowledgement is established; Current72
and final scene ownership are not yet established at this checkpoint.

The actual route rises west from the coastal road, then bends southwest. Two
straight-west attempts missed the bend and fell below the guardrail. Screens
show Guardian Down / Killed by The Architects and then Misadventure; normal
Square respawn returned to (-517.159,-84.917,10.168) with phase preserved. The
read-only transition sampler retained stage36/error0 and unchanged empty error
latch. These are actual gameplay deaths, not a proven AFK or admission error.
Screens are `l-road-guardian-down.png` and `l-road-misadventure.png` in the
evidence directory. Player-only vitality was refreshed after the first death;
it was not reapplied after the second. No NPC or ammunition state was changed.

The third attempt followed the real bend through (-542.226,-91.244,15.506),
(-568.600,-94.150,22.410), (-605.670,-102.800,34.650), then the covered road
at (-632.260,-109.400,41.280). Turning south around the upper concrete wall
reached (-665.550,-170.790,53.460) and the next bend near
(-653.322,-198.055,55.545). Full measured poses, headings and bounded authority
evidence are in `warmind-20260917-evidence/l-private-loaded-checkpoint.json`.
These are observed controller checkpoints; a fresh deterministic replay of the
whole route has not yet been performed. Continuing toward final scene admission.

L reached the actual covered-vehicle loading boundary with ordinary inputs at
(-609.24,-242.27,61.12). Primary/source sent State4 at 07:38:01.518Z
(frames6555/6557); generated membership acknowledgements6558/6559 were followed
by client revision acknowledgements6563/6564. No abdication or Current72
followed during the next continuous wait. The fresh sampler at07:39:34.517Z
still reports stage36/error0, latch-1/count0. Screenshot, pose and approach are
in `warmind-20260917-evidence/l-private-loading.json` and the adjacent PNG.
Native reference after State3 instead abdicates before Current72; the divergent
ready/membership exchange is being audited. This is a reproducible loading
boundary, and no private actor or combat proof is claimed.

The next M binary includes shared private-stream liveness and mission results
retry/baseline handling (root0ab9a23,59ca8eb,2e3b447). Focused BAP/game checks
passed. L remains unchanged and active while the loading exchange is inspected.

### September18: M private scene admission

Fresh M includes the typed nested member-generation correction. Root decoded
actual primary-ready frame3652: private72 and retained public88 each use
generation5, matching the live request. After the four guarded measured public
route checkpoints, ordinary left/forward/left inputs crossed the covered
vehicle boundary. Source Current72 frame3971 arrived08:21:37.357Z; primary3974
at08:21:37.492Z, followed by both scene streams at.564/.641. The settled
(-606.402,-242.188,61.125) screenshot shows the private interior and Darkness
Zone admission. L’s captured10/live5 mismatch is removed and this boundary now
advances. Evidence: `warmind-20260917-evidence/m-private-admission.json` and PNG.

Post-admission vitality inspection found the same player owner2012972294 and
existing6500/6500/8500/8500 limits in a relocated component. No duplicate assist
was applied. No private enemies had been engaged at this checkpoint. Both PPU
and SPU remain LLVM; ELF provenance is unchanged from the recorded manifest.

The first-amplifier route now includes its real Square action and18-second
release dwell and passed fresh M. The second-amplifier prompt route passed, but
a redundant second pose write failed its post-write orientation guard before
Square; it was not retried. The same Luna conversation then used actual Square
and a continuous18-second dwell, completing the second scan. This action-only
step is not yet claimed as a full deterministic second-route replay. The public
private-approach route now uses the known first-amplifier deck as an intermediate
checkpoint to preserve the250-unit per-hop guard; all four hops passed fresh M.

M first-room combat then produced two genuine Dreg kills using camera-only
aiming plus real L1/R1 bursts and Square reload, with the owned335 Shadow Price.
The visible target label was level4 Dreg. Persisted stats became2kills/0deaths;
squad11’s witnessed clear sequence33 delivered `warmind_pipe_room_door` at
08:31:36.914Z. No NPC vitality, ammo or mission state was written. The remaining
actor was behind a wall, so no firing followed that aim-only inspection. Physical
door traversal is still pending at this checkpoint. Exact assistance receipts,
state and screenshot are `warmind-20260917-evidence/m-first-room-combat.json`
and `m-first-room-dreg.png`.

M’s third initial Dreg then died from real controller firing, yielding3kills and
0deaths. Native squad12 cleared at frame5947/sequence50. Full C06 decoding also
found the exact room02 monitor49 report at frame6103/sequence1,08:39:42.548Z;
M’s old decoder lacks this handler, while prepared N includes it. Normal walking
passed the live door entity vicinity from(-593.29,-285.64,61.40) to
(-589.22,-282.15,61.17). This is physical landmark traversal, not a filmed
door-panel animation claim. Lower-room clutter navigation then stalled.

After the legitimately earned door event, one authorized geometry-derived upper
probe wrote(-609,-286,74). Immediate post-write posture validation failed while
the player fell; the write had occurred, and it was not retried. Independent
reads later showed camera4 and floor z71.403. Both native upper guard triggers
fired08:47:29.254/.258Z; a real level4 Stealth Vandal appeared and attacked.
`m-upper-diagnostic.json` preserves the failed check and later settled state
separately; `m-upper-stealth-vandal.png` shows the actor. This is assisted
placement, not continuous staircase traversal or a passed route replay. The
measured settled candidate is recorded for a fresh guarded N replay only after
owned private admission, door-open state and any active lower encounters clear.

M then genuinely killed one upper Stealth Vandal (total4kills/0deaths), with
normal ammo pickup. A terminal diagnostic approach used the live object47
position(-613.822,-334.911,74.768) to choose nearby(-610,-331,76). Exact helper
accounting is two pre-write camera-angle rejections with absent exclusive
journal, then one actual write. Its post-write stationary check failed during
falling; the existing journal prevented another retry. The initial interpretation
of three printed attempts as three writes was incorrect and was corrected after
reading the summary and guard code. Independent later actor/camera readings
settled at(-610,-331,73.537), with a visible Deploy Ghost prompt.

Actual Square4 plus continuous18-second wait emitted the owned terminal
interaction and activated `warmind_defend_ghost` at08:54:52.190Z and
`warmind_wave_1` at.191Z. Persisted phase is `defend_wave_1`; the screenshot shows
Ghost deployed. Evidence is `m-terminal-interaction.json`, `m-terminal-prompt.png`
and `m-terminal-ghost.png`. No terminal authority or completion was poked. This
is an assisted interaction checkpoint; M omitted room02 and did not clear all
guards, so no full encounter or mission completion is claimed.

The remote memory helper is now updated to root5afd34b, SHA256
`c2bd197dedd7511958a027695ac9ac81da79f668578a1361d14edd80d61150ab`.
Nine actor tests and seven journal-guard route tests pass. The local route helper
already matched main’s exclusive-journal guard; no guard code change was needed.

### September18: canonical N startup readiness

N used canonical combined main68d5d3b, SHA256
`f86652d2fc7f898479e2c05d92e72549bb86ebdef09b73ad2964547d764439af`,
with unchanged isolated profile and captured initialization. Both decoders were
confirmed LLVM. After a delayed manual signup decline, the deterministic
character checkpoint timed out on a black spinner. Read-only sampler showed
stage23/error0 and empty error latch. Runtime audit found the initial account
resource byte-identical to M, and no unanswered BAP request. A bounded Cross
was followed by normal Titan40/2 character selection; Cross versus delayed
loading was not isolated. This is not a demonstrated canonical-server regression.

The operator mistakenly batched viewing that final screenshot with the planned
stop and therefore stopped the already-recovered owned client445272/server445247
before interpreting it. The recovered screenshot and correction are preserved
in `n-character-readiness.json` and `n-character-recovered.png`. N2 restarts the
same canonical binary/profile; no eligibility, inventory or progression edits.
The menu helper now declines only the exact Join and Conquer + Not Now optional
prompt, with one recorded Circle per character checkpoint. Syntax check passed;
N2 will provide the live verification.

N2 verified the new optional-popup guard live: exact signup recognition at
09:11:27Z, one Circle, normal character selection09:12:45Z and orbit09:13:07Z.
The same canonical build/profile works. The complete deterministic menu receipt
is embedded in `n-setup.json`. Normal destination-revealed overlays are then
dismissed through reviewed controller inputs before the Warmind Director launch.

### September18: N2 canonical opening and both scans

Normal Director Restart created `warmind-d1e5f0ee809f6e90be488477f07d7394`
at09:21:48.099Z; opening-ready followed09:22:26.597Z. The measured Mothyards
route passed. Sparrow prompt OCR missed bright white text, but screenshot
review confirmed Deploy Ghost, followed by real Square6 and native
reach_shore09:24:27.166Z. Shore route passed and the real arrival trigger
activated scan_amplifiers09:26:46.203Z.

First amplifier scanned09:27:45.051Z with release stages54.052/55.051/56.052.
Second prompt replay had one proven pre-write angle rejection, then one
successful measured placement. The same continuous Luna-low conversation
confirmed the prompt and used Square4 plus uninterrupted wait18. Native
object43 scan and Skywatch transition arrived09:29:07.524/.525Z, with timed
releases afterward. No mission state or enemy state was written.

The combined private-approach candidate initially failed validation before any
input because its four movements plus four waits exceeded the four-action
limit. The route now retains the four measured movements, runner context checks
and0.5s settling between them, plus final25s dwell. M used3s inter-action waits;
the shorter combined timing remains an explicitly fresh N2 trial until its
result is observed. The existing action bound was not weakened.

N2 combined private approach passed147.53s: sourceCurrent72 frame2556 at
09:32:06.432Z and primaryCurrent72 frame2568 at09:32:06.644Z, then25s dwell.
Settled interior pose(-605.886,-241.484,61.184). The first-room vantage also
replayed successfully. Actual Dreg kills1/2 produced primary counters1/2;
kill1 also precision1. Native squad11 clear opened the door09:35:06.084Z.
The third Dreg required ordinary flanking around cover, then actual fire.

The measured room02 entry replay passed and actual monitor49 seq1 activated
squads13/15 at09:43:19.556Z. Two Vandals plus two Dregs were visible. Real
controller grenade/melee/fire cleared allfour, with both groups' persisted
clear witnesses. Reinforcement16 emitted09:48:48.167Z. Naturalammo pickups
supplied threeheavyrounds; the held Gjallarhorn and2+1HUD were verified.
Actual rockets killedtwo reinforcement units, primaryfire one more. At
10kills/6primary/1precision/0deaths the room was quiet; native squad16 state
was requested for independent audit before the upper hop. Playerlimits remain
6500/6500/8500/8500 afterfirstkill and after10kills, with no reapplication.
Current questbaseline still explicitly[1,0] for98b7, revision1; no profile
mutation occurred. Compact evidence: `n2-lower-encounters.json`.

The quiet-room interpretation at10kills was rejected by full native C06 audit:
squad16 stillstate4/seq50 atframe5461. A remainingDreg was visually found
behind the fallenCaptain and killed with primaryfire, yielding11kills.
The independent decoder then confirmed frame6025/seq51/state2. Only after this
positive witness did the upperguard landing run. Its fresh N2 replay passed;
an ordinary rightstrafe1 afterward moved to(-609.162,-285.648,71.403) and
fired entrance09:59:08.985Z and room09:59:10.115Z. Three closeStealthVandals
were killed with realmelee/fire, total14/0deaths. Root nativeaudit confirms
24/26/28clear2 while20/22remain3; terminal stilluntouched. The route now
records the measured finalstrafe, with combinedreplay explicitlypending.

During the final upper Stealth Vandal approach, target lookup correctly rejected
owner1559986760 because its flags changed from0x9c020 to0x9e020. Read-only
entity row1613535488 retained owner0x5cfb8248 and resource0x26fac40d;
explicit lookup of only that additional value validated definition80ccb8eb and
its current position near the player. The exact observed value was added to
lookup, and bounded camera assistance now shares that set instead of duplicating
it. Five target and two aim tests pass, including stale-owner and unobserved
flag rejection. No NPC state was written. Actual melee/fire killed the Vandal,
bringing the total to15. Parent authorized the already measured terminal-side
pose solely as a combat vantage for the remaining Captain/Dregs, without Square.

N2 completed the initial upper fight with18 kills,10 primary,1 precision and0 deaths. The remaining Dreg owner486244952 was visually alive with a red bar, then killed by real primary fire; the previous aim at retained dead owner1744536145 had wasted ammunition. Native audit confirms squad20 frame10181/seq61/state2 at10:24:47.416Z and squad22 frame8305/seq223/state2 at10:10:30.937Z. Entity-table presence alone is not an alive predicate.

The measured terminal prompt replay passed again at(-610,-331,73.537). The same Luna conversation used actual Square4 followed by uninterrupted wait18. Terminal interaction sequence2 delivered defend_ghost at10:26:27.837Z and wave1 at27.838Z. Ghost was visibly deployed; stored phase became defend_wave_1. A fresh PID450764 read-only transition sampler began around10:24Z; stage36/error0 remained stable. Full defense and completion are still pending.

N2 cleared all ten first-wave actors through actual controller damage. Groups30/31/32 clear sequences216/108/108 advanced to wave2 at28 kills,20 primary,4 precision and0 deaths. The far group needed one bounded diagnostic player placement: requested(-637,-304,74.5), one post-write verification failure and no retry; independent settled camera4/zero velocity/normal floor at(-636.996,-304.024,71.408). Ordinary stairs then reached(-643.68,-303.51,71.99), with visible Dregs and actual primary kills. This is not a successful relocation replay. Wave2 actors spawned and real grenade/rocket/primary damage progressed to43 kills; final group and later completion still pending. Evidence: n2-defense-checkpoints.json.

N2 ended incomplete at43 kills,26 primary,5 precision and0 deaths, with one wave2 squad33 Dreg remaining. The next measured route was rejected before any input or write: steps=[] and activity-left guard. Fresh transition sampler recorded diagnostic timestamp1789728999, stage36/error18/dialog4ca36d9a, then Orbit stage27. Screenshot explicitly says STILL THERE? returned to Orbit because inactive. Ordinary stick movement had stopped during prolonged camera-memory-assisted combat; digital firing continued. The native inactivity predicate takes the minimum of analog and digital change times, so camera writes do not refresh it. This is a confirmed harness inactivity exit, not mission completion or a liveness packet failure. Future combat must include purposeful real-stick movement between a few targets, while retaining actual controller damage. Durable screenshot/state are n2-inactivity-orbit.png and n2-inactivity-state.json.

N3 restarted with clean canonical main9e9831a binarySHA5952d76aadf96f1c9f66245d342e86bec8fb62681de9f029f6543ad5cb52513f, captured initialization default, same custom RPCS3/ELF and both LLVM decoders. This explicitly continues N2 character progression: slot5 XP347230, retained43 earned kills, owned335 weapons and existing Sparrow. It is not an identical starting-XP comparison. Quest98b7 remains explicit[1,0], unchanged. Consistent before-N3 backup saved privately. Preflight passes. Deterministic title/optional-signup/character/orbit setup passed. Reviewed normal Director Restart, Launch and confirmation created fresh warmind-2cc826ec763ae04e566efcdceeffafff at11:16:57.357Z. The generic short-pulse cursor controller was stopped after unreliable Orbit detections; calibrated longer ordinary stick inputs selected the positively identified Warmind card. N3 will use actual analog movement between combat targets. Compact setup receipt: n3-setup.json.

### N3 reverse sensor order and private admission

N3 reused the measured first prompt pose `(-359.069916,-115.685623,-2.349758)` and second prompt pose `(-248.564407,8.024356,5.474186)`. Actual native reports were object43 first, then object44, with both independent timed closures and `infiltrate_skywatch` reached. The historical ship/coast binding names are not treated as a stable physical placement claim. Parent decoded all relevant batches without failures; paired wire/route receipt: `progress_logs/warmind-20260917-evidence/n3-amplifier-wire-and-poses.json`.

The guarded private approach passed in157.29s and first-room route passed in14.59s. Player vitality stayed at the already-authorized100x limits after transfer; two genuine primary kills opened the basement door. Ordinary stick movement is being used during combat to refresh both native input categories and obtain actual firing lanes.

N3 lower encounters finished at11kills/9primary/3precision/0deaths. Monitor49 positively activated room02; both13/15 cleared, then reinforcement16 spawned and its Captain plus three Dregs were defeated by actual inputs. Current decoder confirmed16 field7=2 in primaryframe5851/sequence70 at11:47:57.896Z, with zero decode failures. Receipt: `progress_logs/warmind-20260917-evidence/n3-lower-encounters.json`. Ordinary stick flanks opened the firing lanes through the room’s pillars and door; the stronger owned primary and natural grenade/heavy drops were used without ammunition edits.

N3 cleared all approach guards at18kills/15primary/4precision/0deaths, then actual terminal Square plus uninterrupted18s wait entered defense. During wave1 both measured defense routes passed guarded replay: terminal-side15.60s and far-stairs15.06s. An earlier terminal-side placement was explicitly qualified as a guard-combat diagnostic after lower clears/upper activation, without Ghost deployment. All three defense squads subsequently witnessed active4→clear2; wave2 began at28kills/25primary/7precision/0deaths. Receipt `progress_logs/warmind-20260917-evidence/n3-terminal-wave1.json` preserves route and phase evidence. Ordinary analog movement/camera input is included between combat targets; transition/error sampler renewed in `transition-n3b.jsonl` on the same owned LLVM process.

## September 18 — N3 captured baseline completed and cleaned up

Canonical clean server9e9831a (SHA5952d76aadf96f1c9f66245d342e86bec8fb62681de9f029f6543ad5cb52513f), both PPU/SPU LLVM, completed the entire mission. All lower encounters, upper guards and three defense waves cleared through real controller damage. Final52kills/46primary/9precision/0deaths; the result UI displayed52/9/0,17% precision and1:12:09 elapsed.

After persisted destroy_array, the independent generated run's measured firing pose passed fresh guarded replay in15.77seconds. Two real four-second L1/R1 bursts destroyed the exposed array. Native primary frame13416 sequence3 disabled/no-values destruction at12:29:46.143885Z was followed by sequence4 acknowledgment13432. Parent independently decoded all1879 primary C06 batches with zero failures. Mission Complete and the quest's New Step notification appeared normally.

Consistent before/after Continue backups prove startingXP347230→352765:1335combat+3700mission+500owned-quest. Existing98b7 had the explicit complete Dark Within/zero Warmind baseline; successor98b8 runtime64fefe5bcd8935b6 now exists. Pending Gatewatch6fafec38835fe1bb moved163→backpack55 and Marshal6ca274c6bcaa3d3b moved164→backpack99, preserving identities; pending count2→0. Continue did not add XP. Normal Triangle0.2/2/0.5s attempts were insufficient; holding four seconds returned to stable Orbit40/light2 with ship.

This trial continued N2's earned inventory/XP rather than resetting to an identical preN2 profile. N3's new instance began with zero mission statistics. Assistance remained bounded player-only vitality, measured relocation/camera aim and owned335 gear; actual analog movement between combat targets avoided N2's inactivity exit. No NPC, ammo, kill-event, mission-state or completion writes occurred. The generated comparator had51kills and1300combatXP, exactly one35XP credit fewer; no actor identity or cause is inferred from that difference.

Durable receipt: `progress_logs/warmind-20260917-evidence/n3-completion-receipt.json`, with mission-complete, results, summary and Continue→Orbit screenshots alongside it. The patched executable provenance remains `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`. Bulk traces and consistent DB backups remain private ignored state.

Cleanup stopped only owned RPCS3 PID520113, server520087, sampler557200 and N2/N3 trace mirrors450905/520254 in a3950x container d1-tower-pair-2-20260913. Original config.yml, rpcn.yml and ipc.yml were restored byte-identically from owned backups. rpcs3ctl status reports no running emulator; process inspection found no remaining owned server/helpers. Evidence and private backups were preserved.
