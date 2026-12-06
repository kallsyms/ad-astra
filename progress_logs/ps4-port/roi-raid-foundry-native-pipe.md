# Wrath Foundry pipe traversal, 2026-12-02

This continues the genuine three-station retreat documented in
[the combat receipt](roi-raid-foundry-coalesced-damage.md) and
[the door projection receipt](roi-raid-foundry-retreat-door.md). It is an
internal earned-state test continuation, not a claim of retail checkpoint
parity. The preceding encounter used the disclosed combat assists. The new
traversal observations below use ordinary keyboard-to-pad input and read-only
player observations; no position, enemy, sensor or progression writes were used.

The owned epyc2 client is `d1ps4-roi-raid-titan-solo-earned-retreat-door`, PID
3399037, start ticks 48647151. Its unchanged private server has SHA-256
`d74ef3567e0e17e40f7a4751587b54df02c7419146acd635eae48bbeb3dfc4be`.
The original handoff activity had already left for inactivity. A normal
Director selection created
`wrath-of-the-machine-a4ab21777590cdb2022401b6e5943aa5`, preserving the audited
retreat, twelve station attributions, stations `[4,4,4]`, one kill and thirteen
deaths. Fresh Current 168/hash `811c9dc5`, scene epoch 4, connection 2, admission
frame 1821 and body `68fac059` were independently rebound before further input.
No copied historical client event was replayed.

Bulk controller journals and screenshots remain in the owned remote trial
`runs/roi-raid-titan-solo-earned-retreat-door`. Private helper names below are
evidence locators, not portable tooling interfaces.

## Accepted native traversal

The earlier F22:72 channel-0 endpoint 1 is separate from physical passage. The
new normal walking run reached the lower courtyard through the ring, then
reached a raised scaffold using an ordinary running Titan Lift:

| Observation | Settled native position | Private journal |
| --- | --- | --- |
| Running Lift takeoff | (479.048, -228.576, 3.619) | `temple-use-running-scaffold-lift.jsonl` |
| First scaffold landing | (494.212, -244.813, 9.077) | Same journal |
| Upper route endpoint | (514.896, -266.583, 9.013) | `wrathnative-foundry-move-temple-use-pipe-center.jsonl` |
| Later ordinary descent to courtyard | (484.826, -235.702, 2.747) | `temple-use-scaffold-descent-settled.jsonl` |
| Second running Lift landing | (492.947, -245.030, 9.078) | `temple-use-running-scaffold-lift-2.jsonl` |
| First exact exit-polygon point | (513.909, -275.553, 9.076) | `wrathnative-foundry-move-temple-use-first-exact-exit-polygon.jsonl` |
| Upper southern continuation | (514.571, -279.659, 9.035) | `wrathnative-foundry-move-temple-use-retail-pipe-ledge-approach.jsonl` |

The final two rows followed the independently screened standing connector
through (513, -266.25), (512.25, -267), (511.5, -267.75), then
(513.75, -275.25). No crouch or jump was needed on those legs. The controller
rechecked current body, process lifetime, native admission, owned socket,
activity phase and scene epoch between bounded inputs. Short pulses and fresh
per-pulse headings replaced an earlier coarse cardinal approach that overshot a
curved prop. Failed attempts stopped before another route was selected.

Repeated identical Lift input did not give identical trajectories. The second
run sampled a peak at 10.644 from a 3.630 takeoff and settled farther west than
the first. Source jump envelopes are candidates; actual trajectory and settled
floor must be measured each time. Air motion also continued after releasing
forward input during the courtyard descent.

## Exit trigger and negative controls

Installed F29 `2abaeb83:29:222`, `foundry_phase.pt_complete_phase`, config
`8179ee54`, descriptor 552, binds the distinct F58:335. Its typed source volume
is retained in [the volume contract](roi-raid-vosik-travel-volumes.json.gz).
The horizontal polygon vertices are (530.313, -261.245), (527.209, -258.221),
(510.391, -276.266), (513.141, -279.133), with source Z 3.268–7.268 and an
identity transform. Its bounding rectangle is substantially broader than the
actual strip.

The early point (514.896, -266.583) was inside that rectangle but outside the
polygon. It was not a crossing test. The later ordinary path to
(513.909, -275.553, 9.076) genuinely entered the horizontal polygon while
remaining on the upper deck. It produced no phase or Current change. A scoped
Orbis sensor inspection then decoded all 37 available C06 batches without
failure and found zero records for F29:222. This is a negative at that actual
height, not proof that the controller is broken or that the source trigger is
mandatory on the retail pipe route. No alternate event was fabricated.

A lower source route also disagreed with native collision. Ordinary movement
stopped near (507.288, -245.020, 2.322), then slid along a precise
`x + y ≈ 262.267` line. A short jump did not pass. A wider east bypass did pass
through (507.327, -243.648, 2.342), (509.895, -245.317, 2.787) and the ramp to
(513.047, -249.351, 4.221). The next point was blocked even after correcting the
heading and comparing crouching; standing was restored. These negatives do not
establish a missing server-controlled door or its polarity.

The independent source pass recovered the three previously omitted
`80cdb65c` placements after isolating a 0.278-unit declared/decoded bound
discrepancy. Their actual lowest Z values are 12.263, 12.753 and 28.573. They
cannot explain the observed lower obstruction. Sparse side rays also omit the
player's complete capsule and can miss low ankle obstacles; static clearance
must remain distinct from native passage.

At this dated boundary the activity is still the earned Foundry retreat at
revision 6, epoch 4, with unchanged stations and statistics. The next work is
ordinary transit on the source-screened upper pipe continuation and inspection
of its genuine client request or bubble transition. No next encounter, reward,
result or orbit completion is claimed here.

## Addendum: high ledge and the separate world door group

The [compact source connector](roi-raid-foundry-pipe-source-route.json) retains
the mesh hashes, recovered omitted placements, exact F29 definition join,
sweeps and Lift candidates. Its source-only claims do not replace the native
observations above.

From (514.547, -279.661, 8.957), an ordinary in-place Lift followed by a delayed
forward pulse and a third Cross reached a sampled peak of 15.049. It settled
at (514.852, -280.801, 12.911), north of the intended target. The helper's
predeclared landing-box Boolean was therefore false. The actual stable pose
was retained and checked separately; it was not relabelled as the intended
landing. A short ordinary step then reached (515.198, -282.784, 13.108).
Private journals are `temple-use-retail-pipe-lift-1.jsonl` and
`wrathnative-foundry-move-temple-use-high-pipe-plate-step.jsonl`.

This small plate was not shown to be the retail exit. Searches found no
credible simple continuation southeast, so further movement on that branch
stopped. Turning toward the actual world door group and looking upward still
showed a dark overhang with a small sky edge. It did not establish aperture
access or passage.

The [separate door-group source receipt](roi-raid-foundry-door-group-source.json)
corrects an important spatial assumption. The F22 target at
(466.881, -211.502, 10.054) is a generic motion/expression router. Its exact
`raid_door` placement group also joins a world frame in table `817e8399`,
template `817e83ad`, identity `5b9a5a0c470dac95`, and eight radial world members
in table `817e839d`, template `817e83b0`. All share the pivot
(523.732, -266.191, 43.134). Their local Y axes agree at approximately
(0.802877, -0.274007, 0.529442); local X is not the common disk axis.

The independent render-buffer decode places the eight unposed leaf meshes
between world Z 30.206 and 56.617. Those values include the authored placement
transform but do not qualify bone/bind transforms, the current open animation,
rigid-body collision or a safe aperture floor. The frame's much broader
Z 3.277–149.485 bounds likewise do not identify an entrance. Animation bundles
and clips were explicitly separated from the still-unqualified rigid-body
resource. No model-role guess is used as a collision or endpoint proof.

The client subsequently returned to Orbit for inactivity during this longer
source audit. The next west-flank input guard failed before sending input;
the guard was not bypassed. The warning was dismissed through the ordinary UI,
and the client was left in Orbit while source work continued. No west-flank
jump or subsequent sensor is claimed. A read-only SQLite backup of the whole
owned database passed `quick_check`; its SHA-256 is
`6fe85e20b9ea2c4778e5f7c7102f111bec75c9a4b85889f741c63551248e6370`.
The selected runtime still held revision 6, epoch 4, `[4,4,4]`, one kill and
thirteen deaths. The frozen server and borrowed provider/catalog services were
unchanged. The next admission must use the normal Director flow and fresh
body/admission binding after the source route is ready.

## Addendum: northwest source ascent and isolated lab cutover

The [northwest ascent receipt](roi-raid-foundry-nw-pipe-source.json) includes
the pipe component omitted by the earlier southern search domains. Its selected
source-only chain is (505.5, -251.25, 14.214), (510, -256, 18.244),
(518, -264, 24.130), and (529, -269, 29.949). Each selected landing has five
positive floor probes and standing headroom. Sparse body rays screen the three
ascent envelopes; they do not establish native Lift timing, capsule clearance,
the current door pose, or passage. The source receipt SHA-256 is
`2406453cedad2ba3209802ab14bd8e49850529c6739cbfba6bb9f1de82617609`.
The earlier conditional negatives remain valid within their recorded domains.

While the client was out of the activity, an isolated copy of the frozen door
candidate received the approved lab-only authored-spawn overlay. Raid script
content stayed byte-identical. The tagged raid/travel cohort, focused travel
race tests, pinned staticcheck, untagged private-earned fixture tests, and build
passed. The new private binary SHA-256 is
`07b93a5100ad057ce922baf03aa34bcfa52b52f6326a0e52ba8a8f4ca8770a4c`.
This is not a full CI claim or a production checkpoint-parity claim.

The owned server alone was replaced, retaining its original container stopped
under the `-before-lab` suffix. New server PID 3668885 and its read-only binary
mount were independently verified. The same database remained mounted; the
selected earned snapshot hash stayed
`2cd986c728c57f5d6c862cdac9b05ea38f430b9647d584ac9492ff470e9b108a`.
Client PID 3399037, provider PID 1782926 and catalog PID 1783122 did not change.
The private cutover receipt records the backup, exact binary/config digests,
and unchanged binding. No database restore or client restart occurred. The
client displayed Weasel after losing its old server connection; ordinary
Dismiss returned it to the title screen for fresh authentication and admission.

## Addendum: fresh authentication and actual northwest climb

The retained client initially retried SignOn with its old grant and received
HTTP 401. Relaunching only that exact client container/profile obtained a fresh
normal OAuth exchange and SignOn, both HTTP 200. Grant validation and provider
configuration stayed unchanged. The new client PID is 3676488, start ticks
49562161. Ordinary Titan selection and Director countdown created a fresh raid
runtime with body `71fac059`, admission frame 118, Current frame 167, Current
168 and hash `811c9dc5`. The private helper restored only the already-earned
retreat. Revision 6, `[4,4,4]`, one kill and thirteen deaths remained unchanged.

The [native ascent receipt](roi-raid-foundry-nw-native-ascent.json) retains
actual starts, sampled peaks, settled poses, negative attempts and journal
hashes. Normal movement repeated the ground approach and running scaffold
Lift. The northwest climb then reached (501.276, -253.374, 12.932),
(504.484, -253.510, 13.955), (505.459, -251.306, 14.220), and
(510.746, -256.132, 18.144). The next Lift settled short at
(515.442, -259.776, 23.749); ordinary walking reached the proposed 24 m
takeoff, but a jump there hit an overhead or side obstruction and returned to
the lower floor. Sparse source rays did not explain that native collision.

Returning to the earlier 23.75 m ledge changed the takeoff materially. The
first attempt cleared that obstruction and sampled a 29.938 m peak, but
arrived short of the upper shelf. A source-screened comparison with earlier
forward input settled at (520.988, -261.914, 29.272). A short Cross with
insufficient forward input did not clear the next lip. A longer bounded
ordinary hop settled at (521.434, -264.329, 30.151), beyond the intended
landing box. That actual surface was retained separately from the failed
predeclared candidate Boolean. The [midledge source receipt](roi-raid-foundry-iris-midledge-source.json)
retains the larger body-ray checks and their limits.

Ordinary walking continued through (523.664, -264.930, 30.580) and
(529.036, -268.947, 31.258). Native floor heights here differed from the
unposed static floor by up to approximately 1.3 m. Walking passed the authored
iris plane but stopped at the next rise. A normal Cross then settled at
(532.544, -270.167, 32.681), approximately 2.6 m on its far side. Walking and
a short Lift continued to (533.986, -269.991, 33.576),
(536.569, -270.962, 35.373), and (542.216, -273.035, 36.001).
The [source follow-through receipt](roi-raid-foundry-iris-followthrough-source.json)
records the plane, floor candidates and low-foot contacts; it is separate from
these actual native observations.

On the fresh connection, the original F22:72 feedback interpolated through
17 records to current position 1.0 at native frame 220. The sensor inspector
decoded every available C06 batch without failure. F29:222 still had no native
record after this climb, and Current stayed 168. Nav mode visibly identified
Foundry 113. Passage relative to the authored door plane does not establish the
Nest transition or settle the meaning of the lower F29 volume.

No position, enemy-health, progression or sensor writes were used in this
traversal. No health/super helper or authored-spawn move was started. Native
body, admission, scene, socket, owner and controller-lease guards remained in
effect. One reused scaffold screenshot name was overwritten during the helper
copy; its distinct original trajectory journals remain intact. Subsequent
evidence filenames are unique. The separate [door source v2 receipt](roi-raid-foundry-door-group-source-v2.json)
adds the bind-transform and leaf Havok checks; it does not supply the active
animation pose or replace the native passage evidence.

## Addendum: actual adjacent request and offline ingress repair

Ordinary walking beyond the upper pipe emitted the original sparse C15
Requested 192 / hash `7892b07e` at native frame 3418. The measured player was
(544.027, -272.629, 36.436); the movement guard stopped as soon as the request
appeared. The [compact native packet fixture](roi-raid-foundry-native-nest-request.json)
retains its thirteen-byte body and source admission context. It carries no
Current field. The old server retained Current 168 and did not admit Nest.
F29:222 remained unreported. The immutable private SQLite and trace backups
preserve the fully earned retreat with `[4,4,4]`, one kill and thirteen deaths;
no Nest gate was credited. During investigation the idle client returned to
Orbit, where the inactivity notice was dismissed normally.

The scoped serving repair accepts that newly received adjacent request only
from the fully earned Foundry retreat and its current authenticated player
admission. It uses the ordinary frozen scene-load publisher. Completion still
requires the written load receipt, exact target Current, idle Goal, settled
initialization/purge, and fresh destination Ready plus Started. Only then may
the existing phase-exit event enter Nest; its upper travel monitor and arena
remain separate genuine requirements. Reconnects, canceled requests, foreign
admissions, Current excursions, duplicate input and failed writes have explicit
negative controls.

Two shared lifecycle corrections are exercised by the same regressions. A
written manager transition establishes a new player-sequence domain, allowing
the new scene's real sequence one while requiring fresh post-write feedback.
A same-map load cannot reseed it. Retrying an already prepared frozen batch
also preserves the actual newly received Current rather than observing its old
serialized Current again. Optional publication guards leave ordinary callers
unchanged.

The isolated private candidate passed the focused request, cinematic,
scripted-player, transient-withdrawal and scene-observation cohorts, including
race checks. The broader raid and campaign run executed 926 test cases with no
failures (BAP 21.008 s, game 11.841 s). Pinned staticcheck v0.8.1 passed with
the private travel build tag. These are offline checks; native destination
admission remains to be tested with a fresh request after the candidate build.

## Addendum: fresh native target load and loader-continuation defect

Private candidate `08858d70a7752313e2c3c61cb4b85626a871409247047385d0d0716ed45d435b`
replaced only the owned raid server. Its immutable backup and cutover receipt
verified the same database and byte-identical earned retreat. The provider and
catalog processes were unchanged. Relaunching the same owned Titan client and
profile obtained ordinary OAuth and SignOn HTTP 200. A fresh Director admission
restored only the original `[4,4,4]`, one kill, thirteen deaths and no pending
awards. Current 168, admission frame 112 and body `70fac059` were independently
bound before movement.

The ordinary running Lift and northwest pipe route passed again. The midledge
jump landed higher than the prior intermediate pose, at
(521.006, -262.753, 30.083); the strict landing check stopped the batch. A
separate source ray check from that actual stable floor found the connector to
(524, -265) clear at side offsets ±0.65 m and heights through 1.9 m. Guarded
ordinary walking continued without another lip jump. The next normal hop
settled beyond the iris at (532.526, -270.149, 32.660), followed by the short
Lift to (536.029, -270.856, 35.376).

The fresh client emitted Requested 192 at frame 839, and actual Current 192 /
hash `7892b07e` at frame 868. The movement guard stopped at the request. The
sensor inspector decoded all 39 C06 batches without failure and retained
actual Map24 F12 Ready plus Started at sequences 1, 2 and 3. Nav mode visibly
identified Splicer's Den. The reducer nevertheless remained in Foundry, and
the client later requested the old slice. No Nest travel or combat gate was
credited.

The [native load fixture](roi-raid-foundry-native-nest-load.json) retains the
eleven original C15/C06 bodies in order, with hashes and the private trace
digest. Service and authentication headers are excluded. Replaying those
bodies through the ordinary test admission reproduced premature cancellation
at Current withdrawal: the loader retained the same target but added the
optional scalar `Extra=1`, then `Extra=0`. The initial request predicate had
incorrectly treated these continuing transport references as a new destination.
The scalar's meaning remains unknown.

The scoped correction retains only those observed same-target continuations.
They cannot create an initial request; unknown scalar values still cancel it.
The actual-order replay now waits through target Current and native Ready /
Started, and enters only Nest at the final Goal-idle acknowledgement, frame
881. Independent controls omit Current, player reports or the acknowledgement,
or mutate the transport scalar. These are offline regressions; the corrected
continuation has not yet passed a second native load. Exact private SQLite and
trace backups preserve the failed native boundary, and normal Nav plus held
Triangle returned the Titan to Orbit before further builds.

The corrected candidate passed the expanded 933-case raid/campaign cohort
(BAP 21.103 s, game 11.184 s), the 103-case focused race cohort (64.733 s),
and pinned staticcheck v0.8.1. Its binary SHA-256 is
`b233ed391d7a0f08f4f36b8183b01d90b3794a60e76e1735653ce1b8239ebfd4`.
The fail-closed owned rollout retained the prior server, preserved the same
database without a restore, and verified the failed runtime's stored state
unchanged across replacement. A separate read-only comparison found no missing
final Nest implementation in this private source; its raid-script difference
is only the previously approved earned-retreat test-continuation hook. A fresh
Director admission for the next native check again restored `[4,4,4]`, one
kill and thirteen deaths before ordinary movement.

## 2026-12-03 UTC: source withdrawal, asynchronous publication, and native Nest admission

The next native retry reached Requested 192 at frame 3736, actual Current 192
at 3771, and native F12 Ready/Started at 3778. The reducer still remained in
Foundry. The retained C20 at frame 3741 explained an additional ordering case:
membership withdrawal cleared the source wire ordinal before the later C15
Current=-1. The source's native Current tuple and occurrence were still exact.
The narrow request proof now accepts this released membership only with its
whole-written receipt, exact source tuple, unchanged actual scene, withdrawn
membership, and a nonempty claimed mask. A separate asynchronous test recovered
a publication race: a queued final Goal-idle write must be awaited through its
existing completion receipt before committing the phase exit. Neither fix
creates a destination request or credits an unwritten response.

The isolated R3 candidate has binary SHA-256
`7cbcb17506a18184f87f9343282ed7ff8d925a182f665aecd5b5069cf41f8bdc`.
Its final tagged cohort ran 1,146 selected cases, with 1,145 passes and one
opt-in fixture skip; that fixture separately passed against a disposable clone.
The ordinary-build cohort passed 493 cases, the focused race cohort passed 299,
and pinned staticcheck v0.8.1 passed. The existing shared-source lab travel
corrections were ported into this private candidate without adopting unrelated
observation-storage changes. The original database, provider and catalog were
preserved during the owned-server replacement; the previous server remains
stopped for review.

A fresh normal Director admission restored only the earned Foundry retreat.
The approved coordinate-travel assist then temporarily changed the six eligible
`04eb550b` spawn positions, performed an ordinary same-map reload, and restored
the exact source table. The native landing was
(537.955872, -271.874542, 35.447693), one centimetre above the target previously
occupied during ordinary traversal. The private journal records prepared,
accepted, landed and restored in order. The new body, same instance, fresh
occurrence, settled Goal-idle/readiness and restored eligible offers were
independently checked. This is assisted travel, not another ordinary ascent.

Subsequent ordinary guarded walking crossed the real pipe doorway. The client
sent Requested 192 at frame 725 and actual Current 192/hash `7892b07e` at 762.
Native readiness completed and the same runtime persisted revision 10,
phase `nest`, scene epoch 5 and `started=true`. The original one kill,
thirteen deaths and empty pending awards were unchanged. No upper-approach,
arena or combat gate was credited by this admission. The actual Nest body
settled at (616.431152, -329.855011, 101.779785).

The immutable private admitted-state backup has SHA-256
`4b5a28555951b0ca8962191e8d4f1bba6a76c5303dcc3d1d07d0fe84e9688e7d`;
the persisted runtime JSON has SHA-256
`231c3d1df35f462a238849d7cee140a54fd7c7d8eff7bbccb57bb412323af491`.
Bulk trace, coordinate-write journal and SQLite remain private on the approved
host. This closes the native Foundry-to-Nest loading boundary; the independent
Nest upper approach, arena and encounter remain subsequent gameplay gates.
