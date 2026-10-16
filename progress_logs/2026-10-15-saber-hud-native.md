# S.A.B.E.R. countdown native check — October 15, 2026

This is a bounded follow-up to the HUD audit and the completed offline timer
projection. It does not replay the strike ending or establish exact retail
capture duration. The implementation owner retains the reconstructed 205,000 ms
occupied-defense policy; this lane checks visible countdown, ordinary exit/pause,
reentry/resume and Orbit return. Native capture fraction is a separate 180-second
source contract and is not bound as the timer's `ProgressSource`.

The reserved epyc2 client/server pair is `d1-sleeper-warsats-20261015` /
`d1-sleeper-warsats-server-20261015`, subnet 172.31.241.0/24, RPCN
`RPCS3_vzMFq3fIFZ`, with the existing private profile and Titan 40/+300 character.
A fresh disposable `hud-saber-trial1/server.sqlite` was copied from the accepted
Warsat final SHA256
`af71c89df01d55bb5dfd9b9d02e855a9aa0cb5705ffd65072cb43b125dfabdac`.
Both that final and the earlier three-planet final
`27a3e6cdaafd6ac0325482f93317b46a6d7a260dfb554fb39616056b2f02e6b6`
remain unchanged. The trial serves candidate 3 SHA256
`8bb525a34687e97536102d9b03f033db901d8505cc729b69872deb4767165c73`,
whose S.A.B.E.R. HUD implementation is the tested final behavior. Custom RPCS3
`1f2f79e7c0af5f837973f7a8ca39742b4baa04624766ce08983377adebc80c25`
uses PPU/SPU LLVM and the marker-free signed-manifest client, provenance
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The raw objective source `0x80cc2e11` SHA256
`f28538efcd720ad91e10611df78ddb501b75cb984f259e0efa0c2d9f2706fcdd`
defines category 0 at definition 1124 + 0x4c. Therefore this objective does not
need the reserved GROUP player-mask gate used by patrol category 1. The exact
source receipt is
`captures/rpcs3/analysis/20261015-mission-hud-fixes/source/saber-objective-category.json`.

## Starting fixture correction

The initial Earth Director showed a grey, inert S.A.B.E.R. node. A bounded Cross
press under the observed cursor emitted no activity selector. The character's
level and equipment did not supply the missing owned incomplete entry quest.
The first menu script also assumed a centered cursor; it missed Set Destination.
A generic cursor helper made no useful progress and was stopped by its exact
owned process identity; an observed ordinary stick stroke reached the button.
No mission had launched and no gameplay counter or sensor was changed.

The standing unlocked-fixture authorization permits the existing reviewed
`v2/cmd/d1-strike-quest-setup` helper to add raw kind 39069, objective
`0xc1527dc3`, at value zero and incomplete. The old reviewed binary safely refused
the current schema 16 DB because it supported schema 15; a complete table audit
confirmed no changes. The coordinator built the same current helper from sealed
source candidate 5, binary SHA256
`756f110d5e1c72022c8dc93c661ff2cf1cf81177d61cca60f8ff5dec693d5ad4`.
It ran only after the owned emulator/server were stopped, against the disposable
DB and exact owned account/character.

The helper created incomplete quest key `60000021f00091f7`. Only the seven
expected quest/inventory allocation tables changed. Character progression,
mission instances, prior quest receipts and activity awards were unchanged;
quick-check/FK checks passed. The pre-unlock backup SHA256 is
`e2bf9d70d3c68b31ef88660e2ba7d0815d5cc612b81771916d1baa202294f674`;
the prepared DB SHA256 is
`82f084273d0f1b27ce4944f27ffb151f8327f598b546e4f0e032f15ce573ce01`.
This is starting test preconditioning, not earned mission/quest progression or
a new quest-acceptance claim. A fresh emulator/server login receives it;
unlocked traces use a separate `traces-hud-saber-trial1-unlocked` directory.

## First native result: projected clock works; source text is wrong

The prepared fixture launched ordinary Director normal 285, selector
`08bc94af101087ba8ba80f`. The accepted Shore→Grottos and Warsat platform
routes used guarded resident-bubble hops followed by ordinary controller
crossings. The first 257 m Shore hop was refused before any write by the
unchanged 250 m guard; an ordinary east strafe reduced the measured distance to
248.507 m, after which a fresh guarded attempt passed. The actual authored
Warsat occupancy report is `3e36929d:28:151`, not the scenario-6 monitor
previously supplied for this trial. A real held Square Ghost interaction
advanced the server from `warsat_await_ghost` to `warsat`.

The first run is a **wrong-text negative**, with independent evidence that the
existing reconstructed 205-second occupied-clock projection behaves as written.
The serving F32 reference `cb4a0b0c:32:6` renders `DECRYPT ACCESS CODES` and
`Self-Destruct Timer`. It is not the private Warsat objective. The later source
review identifies `3e36929d:32:87`, config `0x80cc24fa`, category 3/mode 6, with
`DEFEND THE WARSAT`, the expanded stay-near caption, and an empty timer label.
The initial category-0 proof above qualifies only the wrong scenario source; it
does not qualify the correct private objective's publication gate.

The wrong-source clock visibly counted down from 3:07 while occupied. Ordinary
backward input exited the ring; two frames twelve seconds apart both show 3:01
and the decoded source timer is paused at 1817 ticks. Ordinary forward reentry
resumed it: later frames show 2:56 and 2:44 with running samples 1757 and 1627.
This validates the candidate's projection/pause/resume behavior, not exact retail
duration, maximum-deadline semantics, or equality with native capture progress.
The complete selected F32 bodies, source C06 records, timed screenshots and state
audit are retained in
`captures/rpcs3/analysis/20261015-saber-hud-fix/clock-projection-wrong-text-negative.json`.

The native F4 `3e36929d:4:121` emitted interaction schema `0x80802021` only.
No capture `0x8080244d` report or native ownership terminal is claimed from this
run. The later independent consumer review explains that capture method 12
requires a current typed `0x808029fe` argument before emitting this report; see
`captures/ps3/analysis/20261015-saber-capture-contract/native-source-contract.json`.
The center native fraction and the objective clock may be independent; their
different displayed values alone do not demonstrate an error.

A disclosed bounded vitality assist scaled owned player maximum health/shield
100× and refreshed for 180 seconds. Refresh ended before the Ghost/timer
samples, while the scaled pools persisted for that player lifetime. No UI,
capture counter, mission sensor, enemy health, or completion flag was edited.
The trial returned to Orbit with ordinary Select/Triangle, then stopped only its
owned emulator/server and restored the original server start script.

The exact partial final DB SHA256 is
`f64126cafaaa60a357ad3d2a512303481490f60f4c59672967681a219039d9e7`.
Its new instance `fallen-saber-670970fb920eaf5f3521db7f8d6a2bd8` remains in
`warsat`, incomplete, with 48,390 reconstructed download milliseconds and zero
kills/deaths. All 76 prior mission instances, four accepted patrol Warsat
receipts, core/temporary items, and native planet history are unchanged. The
entry quest remains value zero/incomplete; quick-check/FK checks pass. Original
Warsat final DB hashes listed above were independently rechecked unchanged.
The partial DB and source snapshot are retained in the isolated trial and NAS
backup; this lane has not replayed the strike ending or earned a new strike
reward.

## Retail evidence: capture success precedes deadline zero

A bounded original Taken King walkthrough segment resolves the two-clock
relationship independently of the candidate's old policy. Salvajee's
[September 15, 2015 walkthrough](https://www.youtube.com/watch?v=y7S2USkdSrM)
shows center capture **100** while `DEFEND THE WARSAT` still displays **0:53**,
then `OPEN THE BUNKER` appears. The simultaneous fields in one frame establish
that capture completion can precede deadline zero. Therefore decrementing the
whole countdown cannot be the sole successful capture condition.

Compact original full-frame stills and source/hash provenance are retained in
`captures/rpcs3/analysis/20261015-saber-hud-fix/retail-independent-deadline.json`
and its `retail-saber-270s.jpg` / `retail-saber-280s.jpg` frames. Nominal video
positions have HLS seek uncertainty, which does not affect the simultaneously
visible 100 and 0:53. The bounded source video stays ignored.

The early segment shows Ghost already deployed, then 1% capture while the
expanded stay-near caption hides the clock. The first readable remaining value
is 3:25 at nominal 117–118 seconds. This does **not** establish an initial
205-second duration: the clock's first seconds can be hidden by that banner.
Exact initial deadline and all-player-empty behavior remain unqualified here;
this is multiplayer footage and the viewer leaving does not prove the ring is
empty. A [September 18, 2015 Prima guide](https://primagames.com/news/destiny-taken-king-fallen-saber-strike-defend-warsat-destroy-saber-2)
independently directs staying in the ring until progress reaches 100 and then
going to the mine, without resolving the precise deadline or empty-ring policy.

The source owner is correcting the private objective identity and reviewing
capture success separately from timeout. No second native run has started; the
next bounded check will use a tested source revision and preserve this partial
snapshot and all prior earned receipts.

## Candidate 7: corrected heading and capture binding; EPYC timeout negative

The tested production candidate 7 (`e0b36ec4c87e823bdf93c0477ff00f16d808908401531b0b8302a4c9e4839c7f`)
ran in the owned EPYC 241 namespace from the preserved incomplete 39069 entry
fixture. Durable paired samples, full-frame images, binding and state audit are
under `captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-epyc-timeout/`.
The correct private objective displayed **Defend the Warsat**. Before the actual
Ghost ACK, generation 1/reset 4 remained held at code 0/nonlocal owner -2 across
two samples. Real Square interaction released reset 5. Occupied clock images
showed 3:11 then 2:56; an ordinary exit paused at 2:45 in both frames, and
ordinary reentry resumed it. These validate the implemented reconstructed clock
projection and reset boundary, not the exact retail maximum or pause policy.

The enemy-loaded EPYC client rendered about 24–25 FPS. Native progress reached
code 14/nonlocal owner at frame 1835, timestamp 1792120852.5959327. The current
reconstructed maximum expired before a local-owner terminal was observed;
frame 1841 at 1792120854.0173833 reported a fresh generation 2/reset 6 held at
zero for retry. The server correctly remained incomplete and required Ghost
again. No live code 15 or native terminal was observed. This is an explicit
negative completion acceptance, not a successful capture claim or a reason to
change the maximum to force a pass.

One travel mistake preceded the accepted route: after an uncertain landing,
manual continuation translated the route's absolute `face` into a stick turn
and used full forward instead of the authored 0.45 input. The player died.
The failed write was not repeated. On the new player lifetime, only the matching
Current 120 segment was resumed through the standard route helper, including
its actual absolute-face operation; that segment passed. Future prompts should
invoke the standard helper rather than reinterpret its route actions.

The first 100× combined vitality assist requested 360 seconds and stopped on
that real death/lifetime change. A single fresh helper on the respawned owner
requested 300 seconds and ended naturally. Their original journals remain in
the isolated trial. Bounded ordinary R2 input produced one real native kill;
no enemy health, mission sensor or completion counter was written. The final
snapshot (`09a7154a7c003fe13ef7431e7438bd989253029a438ab71b73700bfa08da5d18`)
retains that new combat receipt and its native-value slot 80 change from 0 to
100, one kill and one death. All 76 prior instances, prior fact receipts, and
reward tables are preserved. The new strike remains incomplete at retry.

Ordinary Select/Triangle returned to Orbit. Only the owned emulator/server
were stopped and the original launcher was restored. Original earned Warsat
and prior SABER snapshots were rehashed unchanged. To finish the still-required
native terminal boundary, the coordinator authorized the same immutable binary
on the faster, handed-off a7950x 109 pair. Its old Wolves final remains preserved;
a new qualified EPYC prepared-entry copy changes only `rpcn_identities` to that
host's existing authenticated identity, with a full table audit. No RPCN profile
or credentials are copied. The first attempt to prepare the old Wolves fixture
was rejected by its unrelated ambiguous quest parent and is retained separately.

## Faster-host bounded check: held reset passed; live terminal gap retained

The handed-off a7950x 109 pair ran the identical candidate 7 with its existing
custom LLVM emulator/profile and RPCN identity. The qualified EPYC prepared
entry DB was copied as a fresh disposable fixture, then only its
`rpcn_identities` link changed to the privately qualified identity from the
host's prior audited login. All other table digests matched. The starting
adapted hash was `9fd6eff35d954c5e0ac7eb8a75ae27db6b7f4825475de6abee460022619f2478`.
No RPCN profile or credentials were copied. The old Wolves final and original
earned 20982 fixture retain their exact original hashes.

Ordinary Director controls selected normal S.A.B.E.R. level 36/Easy and exact
selector `08bc94af101087ba8ba80f`; the expected level 40/Light 300 Titan and
fresh playable Current 88 were verified. The first ordinary strafe stopped
short of the hop's distance guard, before any write. Fresh pose verification
allowed the same ordinary approach to continue. The guarded Shore hop then
applied and verified, but its ordinary crossing stopped short; a further two
seconds of the same standard forward/sprint action crossed Current 120. No
uncertain write was repeated. The matching standard platform segment passed
in 22.7 seconds, including its actual absolute-face operation.

Before Ghost, the real native receiver reported generation 1/reset 2 held at
code 0/nonlocal owner -2, with source occupancy one. The correct private
**Defend the Warsat** heading and **Deploy Ghost** prompt were visible. Capture
remained held while performance was assessed. The empty pre-Ghost scene
persisted at roughly 19–20 FPS, slower than the EPYC negative. Read-only checks
found no competing live RPCS3 (other listed processes were zombies), no CPU
quota/cpuset restriction, no active LLVM compilation and normal LLVM/Auto/
Vblank 60 settings. Six SPU threads each used about 92–94% of a CPU, and the
RSX thread about 84%; exact emulator performance cause remains unresolved.
No gameplay clock, maximum, rate, config or binary was adjusted to force a pass.

A bounded Luna fast/low screenshot-only combat survey found no ambient enemies
and emitted no controller actions. Its first harness stopped before a model
conversation or action because the 900-second trace follower had expired;
the follower was renewed and the initial survey rerun in the same live game.
There was nothing to clear before Ghost. The coordinator ended the attempt
before ACK rather than repeating a known likely timeout. The single 100×
combined vitality helper ran for its bounded 360 seconds on owner 83591178,
from 1792122385.5401182 through its last journal at 1792122745.4964736, then
ended naturally. No super refill or actual combat occurred in this attempt.

Ordinary Select/Triangle returned to Orbit. The tracked emulator and owned
server stopped, no helper remained, the original launcher was restored, and
both profile config hashes remain
`f70b0f8173a15cf866472b312891c0f45e8657bf6528f72b49603426479969f7`.
The client container remains up without RPCS3, matching the original handoff.
Final DB hash `847b0f239e912f8ec61e4e1ad09f95b02f7e10836cd9794f31aecc77454a4044`
contains the new incomplete instance
`fallen-saber-44a5e710afc2a9fbc789f5f46aa570f4`, awaiting Ghost with zero download,
zero kills/deaths and no completion. All 76 prior instances, fact receipts,
items, quest progress and reward tables match the prepared starting snapshot.

One native-value slot 80 report changed 0 to 100 despite no combat or new fact
receipt. Its semantic cause is unqualified and the native report is preserved.
This also limits the earlier EPYC audit's attribution: its genuine combat
receipt and coincident slot 80 change are independently observed, but the kill
is not established as the cause of that scalar change. No earned data was
reverted to make the comparison appear unchanged.

Compact binding, full identity table audit, held/native fields, performance
qualification, final audit and Orbit images are retained under
`captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-a795-performance/`.
**Live S.A.B.E.R. ownership terminal → Open the Bunker while the maximum is
positive remains a coverage gap.** The accepted heading/reset/clock/pause
samples and source/offline completion tests must not be reported as that
missing live success. The patrol Warsat's independently accepted native
terminal remains valid.
