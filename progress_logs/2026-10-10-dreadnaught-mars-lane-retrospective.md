# October 10: Dreadnaught and Mars lane retrospective input

This is the completed lane's contribution to the final rollout retrospective,
not a claim that all fourteen strikes are finished. Sunless Cell, Shield Brothers,
Dust Palace and Cerberus Vae III have assisted ordinary core acceptance. Their
remaining native parity limits stay in the individual receipts and rollout note.

The custom LLVM trials used local
`/run/.config/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`;
patch provenance is
[the signed-manifest sidecar](patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
Offline schema decoding used a separate ELF, explicitly pinned in each fixture.

Verified implementation defects and repairs:

| Finding | Evidence and correction | Prevention |
| --- | --- | --- |
| Fixed actor and Sword quest hashes selected initializer +14 instead of the actual C12 +04 producer's +10 | [Independent raw initializer fixtures](../captures/ps3/analysis/20261008-strike-inventory/quest-combatant-identity-initializers.json) and native producer joins drove narrow bindings/tests. | Derive both combatant and direct-member identity from independent bytes; do not bless existing semantic labels. |
| Family2 completion lacked a current fixed-member death fence; ordinary AI could publish terminal before coalesced retired-zero | [Terminal admission](../notes/fixed-actor-terminal-admission.md) and independent Darkblade/Mind production replay tests establish exact typed terminal, earlier live witness, epochs and later zero. | Feed original C06/C12 through the production adapter; include reset, stale, missing-member and duplicate negatives. |
| Sunless sparse C06 generation did not survive fresh quota projection | [Native sparse-generation fixture](../captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-sparse-generation-native.json) drove a cache of genuinely received generation under unchanged authority, without consumed-counter replay. | Separate observed native generation from authority fallback and stale event admission. |
| Sword completion retired the quota producer before an already eligible kill's late corroboration | The reviewed owned producer correction retains only sealed eligible demand, then retires it after matching quota; actual sense-producer regression covers the full projection. | Tests must pass native-shaped reports through the producer, rather than manually supplying a convenient positive quota. |
| Completed Asylum/Hold travel lost earned checkpoint restoration | [Earned checkpoint review](../captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-checkpoint-review.json) covers completion→travel death→real lookup/reset/retry. | Model ownership through the interval until the next checkpoint; adding a phase string alone is insufficient. Native parity remains separately scoped. |
| Shield's NPC-attributed tank destruction was wrongly treated as owned-player kill credit | [Independent destruction review](../captures/rpcs3/analysis/20261009-shield-destruction-review/focused-review.json) and actual later tank trial validate separate destruction proof and subsequent retirement. | Preserve player statistics/quests; subscribe the common mission consumer, deduplicate the first publication and require a fresh post-terminal getter. |
| Cerberus primary initialization omitted 23 declared constructor dependencies | [Dependency review](../captures/ps3/analysis/20261010-cerberus-dependencies/review.json) verifies exact catalog/snapshot repair; fresh native admission created the player. | Compare sent constructor inventory with actual pending resource headers before changing player assignment. |
| Cerberus Goliath emitted another narrowly typed lethal vehicle class | [Recorded-input review](../captures/ps3/analysis/20261010-cerberus-goliath-terminal/review.json) and [offline earned reprocessing](../captures/rpcs3/analysis/20261010-cerberus-goliath-continuation/offline-reprocess-review.json) preserve real earned state. | Use exact typed actor/member/current witness fences and original ordered packets; never inject mission completion. |

Operational and reasoning errors were a substantial separate cost:

| Mistake or premature inference | What resolved it | Concrete prevention |
| --- | --- | --- |
| Repeated Founts/guard3 empty-roster investigations drifted toward policy changes | Ordinary movement/combat admitted actors under unchanged demand; the [guard3 audit](../captures/rpcs3/analysis/20261010-cerberus-guard3-allocation/audit.json) stops short of assigning a proximity/occupancy cause. | First distinguish served authority, received authority, allocation and visibility. Try one discriminating ordinary retreat before another RE chain; preserve unknown cause. |
| Dust's correct bound console was approached from the wrong physical side | Retail front/rear comparison and actual two-flight stairs produced the prompt and real ACK. Intrinsic token/filter checks were already correct. | Compare encounter order and front-side landmarks early. A valid object/usepoint and a nearby marker do not prove LOS or a safe floor. |
| Render artifacts and a close soft-textured rock surface were treated as persistent UI blur | Earlier clear screenshots still had the streaks; a turned view showed sharp exposed space beside the close surface. | Compare same-session clear/turned views before menu loops or renderer RE. Do not drive into opaque foreground geometry. |
| Public208 stage2/no-peer polls were prematurely treated as discovery failure | Four cold Patrol controls showed Ready→descriptor→fresh C03 without peers. Actual later spatial stage3 did the same in Cerberus. | Compare genuine cold controls and client spatial stages before adding a server offer/peer or forcing Ready. |
| Long analysis let authentication expire before genuine208 hosting | The first corrected canyon approach reached Ready/descriptor but C03 was rejected after lease expiry. Fresh authentication admitted the auxiliary normally. | Track auth deadlines alongside helper deadlines; renew through a supported fresh authenticated earned restart, never relax auth. The old operational expiry is not a discovery bug. |
| Sticking to weak movement/ad hoc digital pulses still lost trials to STILL THERE | Native watchdog clocks require both digital and analog categories. [Guarded duration qualification](../captures/rpcs3/analysis/20261009-dreadnaught-trials/shield-inactivity-duration-native-qualification.json) supplies explicit diagnostic support. | Use sole-controller `rpcs3_gameplay_liveness.py` for bounded waits, read actual dual-clock feedback, and track guarded duration teardown. Movement alone is not prevention. |
| A .001 positive enemy body assist quantized to wire zero before tank death | Independent getter chronology separated assist-origin zero from the later real terminal. Cerberus used .10 and real attacks supplied zero. | Keep positive assistance visibly above wire quantization where possible; retain prior live witness and exact terminal order. |
| A follow-up body lookup returned {} and was initially treated as lost physics | Saved eye height/pitch failed the unchanged posture guard. Ordinary settling qualified the same owner/body. | Inspect the exact refusal and view posture; never broaden guards or retry the prior write. |
| Repeated async helper/controller handoffs could proceed before inspecting failure | Later orchestration inspected completed command and journal before fresh targets; failed prewrite attempts stayed separate. | Gate dependent actions on exit code and paired planned/written receipts; refuse uncertain outcomes and resolve a fresh roster. |
| PPC address/branch assumptions were wrong: signed addic base, omitted caller +88, CR6/CR7 branch selection and a briefly proposed input-index mismatch | Each withdrawal preserved original raw reads; full-chain ledgers and independent arithmetic corrected addresses/roles before further access. | Machine-check lis/addic signed arithmetic and every caller adjustment. Decode CR fields explicitly; show the full root→row→object ledger and bounds before sampling. Raw zeros at a wrong address have no causal meaning. |
| Metadata/test preparation had avoidable mechanical errors | Old final2 metadata root, wrong guard1 group, wrong HLS segment URL, selected-envelope kind offset, stale standing-band prefilter and copied primary-array offsets were caught by review or exact assertions. | Verify current workspace/path pins; derive groups/arrays from typed bindings; view a video frame before using it; parse selected headers with established big-endian offsets; screen the exact candidate box and independently recompute it. |
| Controller/heading/weapon assumptions could invalidate an attack | Actual HUD/ammo/hit feedback distinguishes primary, special, heavy and PS3 L1/R1 rifle mapping. | Verify slot and hit feedback after Triangle; use target-minus-camera for heading and measured displacement for movement. Treat a driver's done summary as advisory only. |

The preserved handoff documents ongoing source80 search investigation from at
least 07:31 through 10:48 UTC, including a later expiry. This is chronology, not
a claim that all of that time was attributable to one defect. Fresh trial4
authentication and the known canyon approach were qualified by 11:08 UTC. Real Valus death occurred 13:01:59 UTC and reward return settled around
13:03:34 UTC. Repeated canyon and interior navigation were a large part of that
later interval; bounded reviewed support queries finally shortened them. The
artifacted trial receipts retain individual measured step durations and refusals.
Exact per-error totals have not been reconstructed, so no invented time savings
are assigned.

[Final Cerberus evidence](../captures/rpcs3/analysis/20261010-cerberus-completion/native-completion-rewards-orbit.json)
records the approved original earned continuation, actual remaining travel,
Valus rounds/death, Results, both rewards once and Orbit. The receipt separately
discloses two travel deaths, positive BODY/player/ammo/super assists, static
profile limitations and incomplete optional/variant/checkpoint parity. All owned
network111 processes stopped; the duration configuration was independently
restored. Earth110 and llama were untouched. The slot may be reused only for a
concrete reviewed next setup with its own fresh authentication and identity.

## October 10, 16:10 UTC: Will continuation completed

The free network111 slot took the independently reviewed genuine 72-kill Will
snapshot while Earth110 continued S.A.B.E.R. The
[composition and strict launch review](../captures/rpcs3/analysis/20261010-will-lifecycle-composition/native-release-review.json)
pinned source6e617/binary8eb9 and one auth-identity-only migration to the owned111
RPCN user. Schema and all48 nonidentity tables, original snapshot and history
were unchanged. No identity or emulator profile was borrowed from Earth110.

Fresh native72 admission was followed by real0→80 boundaries, Ghost ACK, final
Omnigul admission and attacks. The
[final receipt](../captures/rpcs3/analysis/20261010-will-completion/native-completion-rewards-orbit.json)
records 78 kills/0 deaths, Results with two reward tiles, Galahad-E and Agema
Type0 helmet each once in backpack, deferred rewards2→0 and actual Triangle4s
return to Orbit. The original72 kills were retained rather than replayed. The
remaining gameplay needed no new mission-policy or terminal-admission patch.

| Will-specific mistake or limit | Discriminator and prevention |
| --- | --- |
| Tall windows/cabinet and lower-pipe routes were repeatedly mistaken for the onward staircase | A bounded source72 triangle query and independent raw-vertex review supplied one safe diagnostic candidate. Native settlement and real crossing proved Skywatch0; named source0 geometry then suggested north-centering around the blocked west line. Keep source navigation vectors separate from floors and ordered waypoints. |
| The east Jovian shutter was treated as the earned exit | The actual bound gate was south of the Ghost entrance. Returning through that open gate resolved the route; do not keep sweeping a side obstruction after the real controller is identified. |
| A driver described the crystal room as the final encounter | The supervisor rejected the label because phase remained pursuit and final actor108 was absent. Resident authored row416 settled once; ordinary east movement then genuinely allocated108. Require phase, exact actor and current-generation getter evidence at every visual milestone. |
| Lower-robe aim and an initial short burst had no verified damage | Read-only full vitality showed the first burst missed. A higher visible target supplied actual damage before any enemy assist; later heavy bursts also required measured damage feedback. HUD ammo consumption alone proves firing, not a hit. |
| Heavy swap initially showed zero magazine during reload animation | Actual Square reload and unchanged ammo inspection qualified active_slot2/heavy49 before final bursts. Recheck equipped slot after every Triangle transition and let the animation settle. |
| Helper expiry could have raced the last encounter | Owned await supervisors verified six clean prior episodes, then renewed before combat without overlap. Every renewal3 write was paired; all helpers stopped on the Orbit unload guard. Track deadlines and inspect completed results before handing off controls. |
| An aim helper's exit1 after the lethal burst could be misclassified as encounter failure | The exact reason was target ownership/lifecycle change. Real owned C12 followed last-live BODY1, then sequence708 retired-zero410.455ms later; persisted completion and Results independently agreed. Classify expected retirement exits before considering another attack. |
| A gameplay-clock probe refused Orbit | Its stage36 requirement correctly excluded the non-gameplay UI. The existing configuration-only same-instance reader confirmed900000 restoration before stopping; no clock or sensor guard was relaxed. |

Positive BODY.65/.30/.10 produced native10/5/2 and assisted the three boss policy
rounds. Actual controller attacks supplied the lethal transition; all189 retained
BODY1 samples were nonretired and there was no nonretired-zero sample. Third-round
squad64 had five native members while squad67 was empty at that sample, so full
third-round allocation remains unverified. Native wipe/re-entry and exhaustive
pursuit/add clearing also remain outside this core acceptance.

The trial reached actual72 around13:52 UTC, Jovian/Ghost around15:09, real final
death15:58:47 and settled Orbit16:04:22. These are recorded milestones, not a
per-error time allocation. Navigation and target acquisition consumed much of
the interval; resident authored-player diagnostics reduced the final approach.
The final helper duration restored automatically on leaving gameplay and was
independently read before shutdown. The owned emulator, both containers and
trace mirror ended. The consistent stopped backup is pinned in the receipt;
original earned/auth-prepared DBs and Earth110/llama remained unchanged.

## Ranked reusable tool improvements

This ranking uses observed failure cost and repeated work, without estimating
unmeasured minutes saved. These are concrete follow-up proposals; no generic
tool implementation was made during receipt closure.

| Rank | Improvement | Avoided failure or repeated work |
| --- | --- | --- |
| 1 | Add one owned trial supervisor around the existing health/ammo/super renewal, `rpcs3_gameplay_liveness.py` and duration tools. Record authentication and helper deadlines, exact process starts, controller ownership and pending journal plans; renew before combat and conditionally restore on teardown. | Sunless/Shield inactivity losses and Cerberus's expired authentication consumed earned runs. Weak stick movement or an isolated Square pulse was insufficient. The existing Will await-renewal protocol avoided a final-fight expiry without overlapping writers. It must never extend production auth or alter clocks. |
| 2 | Make visual-driver milestones require a supervisor receipt containing actual Current, phase, expected actor/object identity and fresh physics before the driver proceeds. Prefer a saved resident route or one supported-floor query after a named blocker, with an explicit one-attempt settling boundary. | Dust wrong-side consoles, Cerberus canyon/dead-end loops and Will's incorrectly labeled final room consumed prolonged navigation. Driver prose, markers and enemy origins were poor substitutes for real scene/trigger admission. Keep floor support and real boundary crossing separate. |
| 3 | Provide a sequential controller/assist command wrapper that inspects exit status and planned/written journals, clears the pad, classifies expected target-retirement exits and requires a fresh roster/weapon slot before the next action. | Repeated asynchronous handoffs risked acting on failed or retired targets. Will's final exit1 was successful target retirement, while early bursts merely consumed ammo. The wrapper must refuse uncertain writes and retain the sole-controller lock rather than retry. |
| 4 | Promote the existing exact typed placement/shape query into a reproducible candidate-report workflow: full source hashes, transforms, raw vertices, normal/edge margin, exact standing-box screens and explicit missing/refused profiles. Require a machine-checked PPC address ledger for any native follow-up. | Bounds-only floors, copied primary-array offsets, signed-addic mistakes and omitted caller offsets repeatedly invalidated RE claims. One bounded independent report shortened Cerberus/Will travel safely; silent decoder or guard widening would defeat that benefit. |
| 5 | Add a reusable interaction diagnosis receipt joining served/received filter and token, native eligibility/final availability, simultaneous camera/use point, physical-side screenshot and actual ACK. Stop after a bounded failed side test and consult a retail landmark before another RE chain. | Dust already had the correct object, token and intrinsic mode; the access side and stairs were wrong. Root+0.2Z was not an aim defect. Preserve unsupported LOS-hit-owner limits instead of bypassing LOS or guessing an enable flag. |
| 6 | Add a combat proof recorder around the unchanged enemy validator: verify full-health real damage, both-copy positive decrease and unchanged other pools, read the resulting native BODY value, then preserve owned terminal plus later retired-zero. Record equipped slot after Triangle and actual hit feedback. | Shield's .001 precondition quantized to zero before the terminal; Will .10 retained native2 and actual heavy fire supplied death. Fraction-to-wire values vary, so a universal guessed minimum is insufficient. Separate assisted policy thresholds, native cohort allocation and player kill credit. |
| 7 | Automate the final receipt join from actual Results/Continue/Orbit screenshots and read-only award/item queues, including duplicate counts, FK/quick checks, helper restoration and original snapshot hashes. | Core kill, populated Results, deferred item grant and actual exit were different boundaries. The same held-Triangle4s pattern worked after tutorial dismissal, but screenshots and persistent queues were still necessary. This would reduce repeated manual closure work without synthesizing an award or UI event. |

The useful primitives already exist. The next improvement is reliable
orchestration and evidence joins, not a new headless host, an unguarded memory
interface or broader terminal acceptance.

## October 10, 17:22 UTC: Chalice lower-route support

Read-only support for Moon's Circle40→Hall104 travel supplied another concrete
navigation discriminator. Retail footage showed the rubble-filled Hive side
leaf remaining closed while the route continued past a railing into a lower
chamber. Repeated upper Circle views near Z−52.54 were approximately11.53m
above the eventual boundary floor at Z−64.07; matching a rib or orange texture
did not identify that lower route. The three source40 connection vectors and
the paired104 arrival gave a south/east displacement and lower-height hypothesis,
without establishing ordered waypoints, floor heights or a portal plane.

The independently checked second source tuple was
`[-92.77425384521484, -48.40011215209961, -58.69025421142578]`.
Root authorized one source-local diagnostic with support explicitly unproved.
Its original post-write verification failed because the player was falling;
the journal remains **unverified**, and there was no retry or guard bypass.
A later independent read qualified the same living owner/body naturally settled
at `[-92.642036, -48.465992, -62.675529]`, about3.99m below the tuple. This is
separate settlement evidence and does not convert the nominal tuple into a
safe-floor or successful-relocation claim.

From that new lower strip, Moon alone supplied three actual3s controller
movements along exposed cobbles. The third reached actual104 at
`[-81.214233, -65.355988, -64.070503]`; the Hall of Wisdom title, original C15
frame4136 and persisted Wisdom scene agreed. The actor/body/owner remained the
same, but the physics component changed from1614663760 to1614207120 at the
boundary, requiring fresh component qualification before further actions.
Revision5230 retained49kills/0deaths/3locks and remained in hunt; no final
encounter or reward acceptance is implied. The
[independent navigation review](../captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/native-circle-to-wisdom/independent-navigation-review.json)
pins the failed original journal, separate natural floor, three ordinary steps,
Hall image/state and source review. Moon retained sole control throughout.

The reusable lesson is to compare source-space displacement and height with
the actual measured floor early, then test one visible continuation. A closed
retail side leaf need not be the onward door. Preserve a failed write's status,
inspect its natural outcome once rather than retrying, and treat a real bubble
boundary as a new physics-component lifetime even when the body/owner survives.

## October 10: Chalice closure and SABER attack comparison

Chalice's remaining Hall104→Shrine72 route also kept nominal relocation and
actual support separate. Resident104 authored row608 at `[-190.5, 52, -53]`
failed the original post-write verification; a later independent read qualified
the naturally settled floor at Z−53.681709. Ordinary movement through the
visible tunnel then admitted72. Resident72 row176 subsequently passed its
original guarded settlement and shortened the entrance-blight approach. Moon
supplied every input, encounter kill and reward interaction. The
[final independent review](../captures/ps3/analysis/20261010-chalice-native-completion/review.json)
verified the original terminal/getter order, six worshipers, positive BODY
assistance journals, quest credit, two delivered items, Results, Orbit and
stopped backup. This is completion acceptance with the disclosed assistance
and allocation limits, not a revision of the earlier failed journals.

SABER supplied a different physical-path discriminator. A retained lower-hull
ray avoided the immune hull after an ordinary NW movement, but it projected
through the visible deck and the actual shot produced no coolant calls.
Own-target geometry exposure alone did not establish scene access. The
[retail Titan addendum](../captures/ps3/analysis/20261010-saber-coolant-side-aim-review/retail-titan-grenade-path-addendum.json)
then preserved continuous later Destiny 1 Titan footage: a left-hand grenade throw
toward the open rear diamond, unchanged primary ammunition, descending trail,
explosion and normal objective advancement. The exact Sunbreaker grenade
talent remains unproved. Earlier Flashbang attempts had a closed blocker;
open-blocker attempts used Pulse. A normal Flashbang throw with the blocker
open therefore tests a real unresolved confound; the retail control does not
predeclare its outcome or prove version1.24 parity. Record blocker state,
equipped ability, actual projectile trajectory and named contact together
before treating repeated attacks as equivalent trials.

## October 11: Coming War normal232 accepted

The [independent completion review](../captures/ps3/analysis/20261011-coming-war-native-completion/independent-review.json)
accepts original normal25→24 startup, seven real kills, earned airfield escape,
exfil/outro retirement, owned38913 objective credit, Results and settled Orbit.
Final7kills/4deaths/3precision retain every earned death across reviewed exact
snapshot continuations. Positive Syrok BODY.10 and player assistance are
disclosed; six required Psions were not preconditioned. History910 started at
unlocked1 and finished3. Two distinct mission/quest receipts granted no guessed
XP or gear, and empty Results cubes were placeholders. The normal post-mission
film was allowed to finish before Orbit was claimed. Healthy own111 remains
available; all assists ended and idle configuration independently restored.

Two implementation/preflight lessons were concrete. The initial adapter omitted
the airfield's physical F22 controller even though its HUD/trigger objectives
were correct. A unique config GUID→placed template→physical component join and
the earned arena prerequisite grounded a narrow phase-derived channel0 target1
candidate. Reentry and partial-write tests preserved its revision; fresh native
opening and ordinary passage then qualified the endpoint polarity. Inventory
physical motion channels beside objectives before the next mission launch.

Navigation caused three avoidable travel deaths. The exact authored exfil row
was outside the unchanged250m guard; yellow geometry and jump animation did not
prove a gap landing. After stopping variants, the bounded current-platform
query found no candidate. Querying the destination platform's near side instead
found an actual transformed top face with2.795405m edge margin. Its reviewed
root was231.881672m from the freshly qualified source player, passed exactly one
original guarded write and independent settlement, and ordinary north movement
earned exfil. Preserve this [source-supported route](../tools/input_examples/routes/the_coming_war.md)
and its declared refused-resource/layer limits. Never weaken distance/physics
guards or treat an arbitrary interpolated point as a decoded face.

A long geometry review also exhausted gameplay liveness despite planned helper
renewal. The resumed ship trial required actual digital and analog clock
advances, a completed43200000ms duration write, independent readback and a
tracked3600s helper deadline before research holds. A fourth actual combat death
then showed that fresh health assistance must also have a completed write on
the current respawn owner before returning into fire. The initial candidate
pre-read refusal made zero writes; a later fresh qualified attempt is distinct
from retrying an uncertain write. Apply and verify protection before the hold,
not when a deadline has already expired.

Receipt review caught hash-domain and history assumptions without changing
earned evidence: outgoing normalized MSB payload bytes differed from the
right-aligned integer hash domain, and unlocked history1 was expected to become
completed3. Add explicit scope metadata and compare intended before/after rows;
do not force a read-only assertion to an assumed unchanged value.


## October 11 — Cayde named recovery must match the admitted scene

The first recovery test matrix supplied an earned objective and checkpoint flag
but omitted the actual scene. It therefore accepted a lower Spire named group
for the ordinary Blast goto-ship event, which advances the objective before
Current8. The two-leaf correction requires the admitted Spire scene and tests
actual adapter reconciliation at 16 → 168 → 8, retaining phase/map progression.
The old-production control fails the precise foreign-spawn assertion. The
[source review](../captures/ps3/analysis/20261011-cayde-stash-spawn-scene-scope/independent-review.json)
and [exact chronology](../captures/ps3/analysis/20261011-cayde-stash-spawn-scene-scope/native-lifetime-current-chronology.json)
are durable; corrected native recovery and ride remain pending.

The same trial subsequently stopped advancing digital input/camera and client
traffic while PINE/rendering/server heartbeats continued. The stale-traffic
guard stopped the next route action. No causal claim connects that stall to the
spawn mismatch. Actual extended-duration readback remained active. Teardown
ended the native memory lifetime before terminating the duration helper, whose
conditional restore correctly refused the absent tracked process. The parked
0-kill/0-death state and all49 tables were preserved for a fresh normal starting
clone; no private continuation or fabricated progress was needed.

Prevention: checkpoint tests must include source scene, intermediate scenes,
and real destination admission, not only an objective string. Continue using
measured digital/analog/combined clocks and fresh traffic as independent gates;
rendering is insufficient. Unique one-shot journals and completed helper output
remain mandatory before dependent actions.

## October11 — Cayde238 source producers, navigation and completion boundaries

Three concrete mission omissions needed distinct fixes: named recovery lacked
actual resident-scene scope; the first-lift policy omitted Ball car/door
allocation and the qualified occupancy ingress; and the separate F32 checkpoint
objective was not projected. Actual car b then rode23→310m with fresh bottom/top
occupancy and ordinary top exit. The unchanged physics reader refused moving
support and later qualified the stationary body. A cold constructor test also
caught a serving-only empty PlayerTokens update with nil State; omit only that
initial update, retaining cold F4/F33 and later phase authorization. Preserve
these producer/lifecycle fixes separately from endpoint polarity and travel.

Switchback stair searching consumed too much time. Continuous retail views and
source-supported/previously measured floors shortened the console/checkpoint
approach. After actual power, ordinary west2.5s generated the owned checkpoint
callback. The independently accepted F32 presentation fix restored the cue, but
there is no proven F32→F29 causal prerequisite. Foot samples outside a volume do
not supersede a genuine native actor-overlap callback. Only then was resident
upper row80 used. Actual rifle fire killed Echo without enemy health writes;
visible Deploy Ghost plus ordinary Square4s completed the cache. No empty room,
hop or driver description was treated as completion.

The [completed Results receipt](../captures/ps3/analysis/20261011-cayde-stash-native-completion/completed-results-owner-receipt.json)
retains9kills/5deaths/1precision, exact owned38915 credit once, native history914
1→3 and two distinct award receipts with no guessed XP/gear. Results Continue
then requested installed226/cine_hangar and failed the server's successor
owner/resource boundary. Full exit remains pending; no settled Orbit claim or
combat replay is justified. Next-mission preflight must inventory automatic
successors as well as Director launches.

A repeated idle renewal error restored the short threshold while current clock
ages were unknown. Trial6 instead applied and independently verified a bounded
six-hour helper before research; it conditionally restored on normal gameplay
unload. Health restoration later refused retired ownership before writing,
and only the owned failed emulator was stopped to discard the temporary memory.
Use a lifetime covering the expected session, restore after gameplay, and do
not contract the threshold during a research hold.

Evidence review also caught full account-envelope bytes in a checkpoint package.
The additive safe-inner supersession preserved the frozen original hash and
ignored originals while removing only tracked outer bytes. Final evidence uses
selector/inner bytes with explicit original-envelope hashes; peer inventories
are omitted. Put this minimization in the extractor, rather than relying on a
reviewer to catch it after publication. Exact normalized versus right-aligned
record hash domains must remain named.

## October11 — completed exit replay must initialize its protocol baseline

The completed238 exit-only child keeps both awards and the completed snapshot
unchanged. Its first actual leased lifecycle fixture exposed the normal Results
guard requiring an owned countdown. A private cold baseline now adds a fresh
expired typed timer alongside saved statistics while keeping lifetime Initial;
Ready alone cannot present Results. Presentation waits for fresh Current8,
settled load, owned Started and whole baseline success. The per-core delivery
latch commits only after the whole Results write and does not transfer during
replacement. No completion or reward event is repeated.

The replacement fixture initially omitted the new native load, then reported
load3/4/0 without draining the normal coordinator. Both refusals were preserved.
The final fixture exercises the ordinary coordinator and fresh Started instead
of manually marking the core ready. All15 focused cases pass, including failed
baseline, frozen Results retry and fresh replacement. These are protocol setup
checks; actual Hangar226 film and settled exit remain pending. Automatic
successor inventory and cold leased lifecycle tests belong in the first mission
preflight, before a completed native session depends on them.

## October11 — clean leave and automatic successor are separate boundaries

The completed693 Results-only trial now passed normal Continue4s to settled
Orbit without Weasel. Its compact safe-inner packet and all49-table audit are
in `captures/ps3/analysis/20261011-cayde-stash-completed-exit-continuation/native-results-to-orbit/`.
Both awards, owned38915, history and saved9/5/1 counters remain exact; runtime695
adds only two ordinary observer Resume events. No226 request or film was seen.
That positive leave result must not be presented as Hangar validation.

The normal completed-status resource has a separate tagged whole-write receipt
that commits the current selected activity's Activated edge. The Results-only
private wrapper omitted it despite correctly publishing Results lifetime. The
next authorized private diagnostic restores only this already-earned status,
using the current leased main/primary and normal commit path before Results;
it does not rerun mission completion, quest credit, awards or history.

A new partial-write test initially assumed one Schedule attempt. The actual
ordinary Started drain scheduled two failures, both leaving Activated false.
The original failure/log/source were retained; the corrected assertion checks
every observed packet and requires no commit or Results before a successful
whole write. The actual leased replacement test rejects the old same-token
receipt and requires fresh load/Ready/Started. All17 focused cases now pass.


## October11 — completed status restores the automatic film presentation

The [final independent238 review](../captures/ps3/analysis/20261011-cayde-stash-completed-status-exit-continuation/native-automatic-hangar-and-orbit/independent-review.json)
accepts the full actual Continue→automatic226→visible Hangar Started/Retired→
terminal→Orbit chain. The earlier Results-only replay already proved clean
leave but omitted the main completed-status whole-write receipt. Restoring that
already-earned presentation under fresh Current8/Ready/Started committed
Activated=true and let the client request its authored successor normally. No
forced selection, cache/combat replay, quest award or history mutation was
needed. The original completed693 database and two receipts remain intact; the
final consistent backup adds only ordinary observer restart/scene-ready events
and a separate retired cinematic instance. Healthy111 remains available, with
no full teardown claim.

Preflight successor inventory must cover the selected-character resource edge
as well as the movie definition and activity leave. A lifetime Results packet
and persisted completion alone do not reproduce every transient native
presentation prerequisite. Test existing whole-write completion receipts and
fresh-core replacement before guessing a phase flag or replaying a reward.
