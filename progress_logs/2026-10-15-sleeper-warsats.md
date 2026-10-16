# Patrol Warsats and IKELOS components — 2026-10-15

## Source and initial implementation

This lane owns the patrol public-event runtime and Earth/Moon/Mars component
credit. Shared relic inventory/talent/vendor behavior belongs to the Sleeper
inventory lane. First Firewall and Shadow Call belong to the mission lane.
No complete native Warsat or Sleeper quest pass is claimed by this entry.

Registered PS3 1.24 scenarios are ambient Cosmodrome `80cca6a0`, Moon
`80d5e13d`, and Mars `80d12225`. The initial old Cosmodrome raw scenario was
zero-filled and was rejected. The historical manifest view also contained
broken links to a retired local emulator profile. A separate ignored Warsat
view retained all 855 registered package filenames and resolved them through
the current shared immutable game installation; all compressed blocks were
verified before fresh extraction. Three separate depth-two encounter exports
resolved their explicit typed references with zero unresolved entries. This
is not a claim that every native component field is understood.

`tools/package_public_events.py` selects source-qualified objectives, spawners,
Ghost/beacon/cover objects, occupancy monitors, filters, AI policy rows,
sequences, and squad member categories. The compact runtime contract and
source hashes are `v2/internal/bap/content/public_events.json`. It covers all
13 Warsat placements in these installed ambient scenarios:

- Earth: map0/registryd2c22dcf, map6/358ebae1 (two sites), map11/0eac8b67.
- Moon: map1/25211add (three sites), map2/e95e66c4, map6/c37ff456 (two sites).
- Mars: map1/a15f3eaf, map18/9f5429a5, map24/c46e75ef.

Each family28 monitor explicitly names its own family4 Warsat spawner. The
runtime consumes the native object's inactive→active Ghost acknowledgement
under its published generation and interaction revision, then real monitor
presence under the current occurrence echo. It does not invent a2805 token.
Empty `AllMatched`, stale generation/revision, another scene/owner and stale
native sequence cannot start or progress the event. A fresh admission clears
transient occupancy and acknowledgement while retaining earned progress.

The original retail scheduler and complete population rules have not been
recovered. Preservation policy starts an event30 seconds after initialized
Current first visits its authored scene, rotates that scene's source sites,
and schedules its next occurrence10 minutes after the preceding terminal.
The Ghost window is60 seconds; the active deadline is240 seconds, and180
seconds of real ring occupancy is required. The latter rate, cadence, bounded
one-actor-per-source-member population, first source AI routing row and wave
replacement at progress fractions are reconstructed choices. Object/entity
placements and four/eight tier controller identities are installed facts;
candidate alternatives are not interpreted as population counts.

Guide references distinguish the shared event mechanics and quest requirement:

- <https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/patrol-patrol-the-cosmodrome>
- <https://gamefaqs.gamespot.com/ps3/995873-destiny/faqs/70310>
- <https://www.destinygamewiki.com/wiki/Moon_Public_Events>
- <https://www.destinygamewiki.com/wiki/IKELOS_Fusion_Core>

Prima describes a one-minute deployment window; the older GameFAQs guide
reports45 seconds. The former is the selected preservation policy. Neither
reference establishes the server's wire fields or exact download rate.

The current patrol transport deliberately admits independent solo public
worlds per selected character/generation. It has no general cooperative patrol
matchmaking/controller-sharing implementation. This event uses the existing
owned Current, scene claims, retained world authority, command preparation,
and destination feedback publisher. It adds no fabricated remote players.
Cooperative multi-account event participation remains a separate transport gap.

Typed checkpoints live in the unscripted `game_instances` snapshot under
`state.public_events`, with independent compare-and-swap revision, account/
character locks, and the activity snapshot's revision/event journal. Reload
hydrates the controller state and never hydrates native occupancy. Terminal
clock and participation are frozen before the component transaction. The
inventory lane's `ApplyRelicWarsatCompletion` independently requires the exact
owned patrol/planet, original37366 core created by the terminal time, and a
canonical once-only occurrence receipt. A pre-core completion retains EMPTY;
service/publication retries cannot gain later eligibility. Successful rewards
are37369/history5096,37370/5097,37371/5098. A S.A.B.E.R. mission Warsat has no
entry in this catalog and cannot enter this reward producer.

## Trial reservation and checks

The user authorized parallel workers and later enabled epyc2 GPU validation.
This lane reserves container/network `d1-sleeper-warsats-20261015`, subnet
172.31.241.0/24, server.10, STUN.11/.12, client.20, and independent
RPCN `RPCS3_vzMFq3fIFZ`. The client uses its own mutable profile/display/PINE
namespace and the existing immutable custom LLVM RPCS3/game mounts. No unrelated
process was stopped. PPU and SPU use LLVM.

Pinned custom RPCS3 SHA256:
`1f2f79e7c0af5f837973f7a8ca39742b4baa04624766ce08983377adebc80c25`.
Marker-free ELF SHA256:
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Initial focused DB checkpoint and Warsat reward tests passed on a3950x. The
first BAP compilation found a missing ephemeral field and lack of a typed live
AI-objective serializer; both were corrected. The coordinator owns subsequent
coherent source sync/build/test receipts. Native first allocation, Ghost,
ring/progress/pause, failure/retry, enemy combat and each planet component UI
remain to be exercised.

## 2026-10-15 preflight addendum

The compact verification receipt is
`v2/testdata/research/ps3/analysis/20261015-sleeper/warsat-source-contract.json`:
three scenario hashes,25 clean block-verification batches,855 registered files,
and three complete typed graphs. The runtime contract retains666 source-tag
hashes. Bulk extracted tags and graphs remain ignored.

The first integrated BAP run found the new JSON missing from the existing
selective embedded filesystem. A dedicated `go:embed` fixes this without
widening unrelated content loading. The new live AI-objective serializer also
requires its absent-sense tail: the independent existing hardware/native
contract has228 bits. A focused regression now checks the complete boundary.
The event publisher freezes rows and cohort authority on the first attempted
write. A failed write retries those exact rows and generation; replacement
admissions rebuild the retained scene baseline. Final managed-object cleanup
advances disabled generations so the prior Warsat/Ghost/beacon/cover entities
can actually retire.

The private copied base contains six accounts. An initial insecure SignOn plan
was rejected because its issuer correctly refuses an unscoped multi-account DB.
A private-copy account removal attempt failed its foreign-key checks and rolled
back intact. The trial instead uses signed RPCN, with this lane's own UID423109
mapped to the copied pair-leader fixture. Its original core was granted through
`Store.GrantItem`; only the prepared transceiver37362 was retired first. These
are disclosed prerequisites, not earned quest progress. The native emulator
remains unbooted pending the coordinator's coherent tested binary.

## Native Moon allocation and physical boundary — 16:08–16:38 UTC

The owned epyc2 trial authenticated through signed RPCN, selected the prepared
Titan and launched real Moon Patrol. Native Current8 and first-person camera4
were established. The first deployment began16:23:15UTC; initial travel from
spawn was not qualified, missed the one-minute window, and reached a Turn Back
boundary. Normal Square respawn recovered. This is a retained negative, not an
event success. A second deployment also expired before the interaction.

The October4 patrol trial already contained an exact native road floor25m
south of the first authored Warsat. Its pose/frame and Current8 provenance were
retained compactly under `captures/rpcs3/analysis/20261015-sleeper-warsats/`.
Guarded replay passed, then ordinary controller movement measured a floor3.6m
northeast of the source center and another11m north. The reusable route is
`tools/input_examples/routes/moon_patrol_warsat_approach.json`; its final wait
point uses the latter measurement, not an authored marker as floor.

The read-only `d1-sensor-inspect` helper decoded68/68 native sense batches with
zero failures. `25211add:4:41` reported a live enabled object and inactive
interaction revision1 during each first deployment, then disabled with a new
generation on expiry. `moon-spawner-lifetime-history.json` preserves those
original decoded reports. There was no evidence of a missing object command.

A third deployment at16:36:56UTC visibly dropped/landed the actual Warsat.
The character waiting3.6m from its center was crushed: native Guardian Down /
Misadventure and the landed object are visible in
`moon-warsat-landed-crush.jpg`. This proves physical spawn/presentation, and
qualifies a necessary route correction: wait outside the footprint until the
object has landed, then approach its edge normally. Normal Square respawn
recovered. No Ghost start, ring defense or component credit is claimed yet.
A fourth fresh real occurrence is staged from the measured11m outer floor.
The same Luna fast/low driver conversation is retained throughout PID225.

## Native Ghost and occupancy fix — 16:48–17:03 UTC

The prepared test used the persisted event clock and a live native F4 preflight, then real bounded walking and a four-second Square hold. An early cached camera was rejected by the standard new-launch Current guard before any write; the same occurrence continued after actual primary9/Current8 and the Moon spawn were established. Native source10 reported generation9 / interaction revision1. Controller input began16:48:29; Square ended16:48:37, before the original16:48:49 deployment deadline. Defend began16:48:36, participation was recorded, authored enemies appeared and actual gunfire occurred. Bounded health assistance was journaled.

F28 had already reported Any=1, All=1, count1, occurrence1 at16:48:19 while still deploying. The runtime discarded pre-start presence, and unchanged native occupancy did not repeat on Ghost start. Actual exit16:49:57 and re-entry16:50:27 produced the expected0→1 reports and started progress too late for180s before16:52:36. The terminal snapshot retained128565ms/71%, and the occurrence failed. Only the original37366 core remained and there was no Warsat source receipt. Compact proof is moon-native-start-occupancy-negative.json and moon-failed-5-checkpoint.json under captures/rpcs3/analysis/20261015-sleeper-warsats/.

The fix retains qualified pre-start presence ephemerally, begins earning at actual Ghost acknowledgement, and clears it on traffic gaps or ownership/scene departures. It never credits deployment time or restores native presence from storage. Regression cases cover17s of owned traffic with no repeated monitor, absent/stale/empty-All reports, a gap, replacement admission and checkpoint reload. The gap test initially used the exact accepted boundary; its expectation was corrected to one millisecond beyond the bound. Focused PublicEvent/Warsat tests then passed1.392s; the coordinator owns the combined build receipt. The native body Transmitting number is separate from authoritative server percent and alone is not success proof.

The owned game PID225 and server were stopped for the corrected build. Original bulk trial evidence remains remote; local duplicate PNGs were mirrored with checksum verification and removed after compact evidence was retained. Final defense success and planet component publication remain pending.

## Corrected native Moon success — 17:14–17:18 UTC

The corrected shared build170328 (SHA256 `9e7c5f3d4f3a25cf69bbec9c0b8f45a63ac24f2ce9d02e68386087785f22ff66`) restarted only this lane's client/server. The real first Moon occurrence in `moon-patrol-91454908fa2c1f80447c8bd2e2ac6972` reached Ghost start before the deployment deadline. Already-reported ring presence immediately earned11676ms/6% by17:14:59 without requiring an artificial exit/re-entry. A subsequent ordinary walk outside retained76799ms/42% across4.302s; normal return resumed to79881ms/44%. Actual source enemies, gunfire, melee and grenades were present; player health assistance and guarded travel were disclosed.

The source event completed at17:17:56.856UTC with180000ms/100%, actual participation and once-only reward state. The original37366 core stayed owned. The atomic Moon receipt granted37370 key `60000021f00091f4` at17:17:57.312839359. Compact terminal, pause and return snapshots are `moon-success-6.json`, `moon-pause-start-6.json`, `moon-pause-end-6.json` and `moon-pause-returned-6.json` in `captures/rpcs3/analysis/20261015-sleeper-warsats/`. The native body transmission display disappeared at conclusion; a distinct results banner was not captured. The source receipt and component history remain authoritative completion evidence. A component uses the disabled temporary notification bucket; it is not an ordinary visible inventory tile. Final native core talent inspection is deferred until all planets are complete.

## Native Mars deployment and combat displacement — 17:26–17:43 UTC

The first Mars deployment reached real Current144 and visibly landed the source Warsat, but the18.6m approach floor used before landing was displaced. Actual heldSquare ended17:27:04 before deadline; native F4 stayed inactive and no participation was recorded. The measured actor afterward was28m from the source center. The same physical landing-footprint issue seen on Moon therefore requires waiting for the landing before the guarded final hop.

An independently measured October4 Current144 floor8.46m southwest of the source center supplies the corrected route; compact pose, frame and provenance are `mars-postlanding-qualified-pose.json`, `mars-postlanding-qualified-pose.jpg` and `mars-postlanding-provenance.json` in the same capture directory. `tools/input_examples/routes/mars_patrol_warsat_approach.json` waits for an actual live deployment and26s of landing time, then uses that qualified floor followed by ordinary short walking and heldSquare. The17:35 occurrence successfully started defense, published source enemies and recorded participation. Cabal combat subsequently displaced the player outside the ring; a long driver run failed to recover before17:39:46.750. The source retained55618ms/30% and granted no Mars component or receipt. This is a negative, not success.

The next real Mars occurrence again passed the postlanding route and Ghost interaction. Its controller is now leased for only two combat steps at a time, with independent source occupied-time and actor-distance checks between leases. This permits an authorized guarded return to the already qualified in-ring floor if a Phalanx shove displaces the player; all occupied time still comes from native ring reports and actual wall-clock defense.

## Mars grounded-body correction — 17:49–17:56 UTC

A later one-step lease run reached100820ms/56%. The player was displaced17m onto an obstructed/raised cover edge; the automatic body guard then found no unique matching physics body and rejected the return before creating its write journal. A separately revalidated read showed the actor unchanged. Ordinary two-second forward movement recovered a matching grounded body immediately, demonstrating that the guard must be retained and the character grounded normally rather than forcing a write. The event ultimately expired101824ms/56% with no Mars award.

Repeated super use is stopped for subsequent defense. Native aiming/fire and health assistance continue. The private bounded supervisor checks source progress and actor distance after each single Luna combat step; a short ordinary ground movement precedes any needed return. The return calls the unchanged memory-actor API with fresh selector/Current/traffic, explicit loaded-floor qualification, exact executable/player/physics/expected-position guards, exclusive write journal and normal postwrite verification. Screenshot/OCR waits are omitted from this return-only harness; the separate Luna lease still captures and reviews native combat. No failed or unverified write is blindly repeated. This reduces controller delay without bypassing ownership, floor or physics checks.

## Native Earth owned-socket dispatch correction — 18:04–18:36 UTC

Earth Patrol entered real Current56 and all three managers crossed normally to Mothyards Current48. The actual saved activity had empty script_hash and remained revision1 with no public-event checkpoint. An initial hypothesis that Earth was game-VM backed was explicitly retracted before any persistence or game-runtime change. A synthetic admitted-world regression passed all three planets, but manually seeded publication/current flags and omitted native C03 world binding, so it did not reproduce the live path.

Bounded read-only inspection of the owned server during fresh native activity traffic identified the difference: the initialized patrol_world service had real activity ownership and restorationSocket3. Cosmodrome bindStoryWorld assigns its older authored public-area sockets; Moon/Mars ambient managers remain unbound. The public-event hook existed only in the unbound a==nil branch. The fix adds the same hook immediately after the existing exact owned-socket guard in the other branch. Exact patrol-kind, unscripted activity, initialized owned Current/public-world claim and reward checks are retained. No persistence/VM expansion, alternate role or timer change is needed. Compact proof is `earth-owned-socket-dispatch-negative.json` in the same capture directory.

The replacement regression uses actual baseline whole-write publication and C03 Current through the real adapters without preinitializing Published, ClientSceneInitialized or scene ownership. It checks the actual Earth socket3 binding, all three patrols, durable checkpoint reload and foreign-socket rejection. Focused PublicEvent/Warsat tests including this cold-admission regression passed1.481s; the coordinator owns the combined tested build receipt.

During the earlier inspection delay the client returned to orbit from the native idle watchdog, so that stale inspection was discarded. The fresh trial installed the existing bounded duration assist with exact PID/user/stage/config guards:900000→43200000,30min helper lifetime. Purposeful native walking and digital reload input continued. Ordinary1.2s walking moved the measured player4.9m on the qualified Mothyards ground. Debugger state was detached (TracerPid0). The duration assist changes no input clocks, mission state or rewards, and will follow its documented same-instance teardown rules.

The first combined suite found that the new owned-branch hook also routed primary startup traffic (role0, no public world) into event persistence. This was a production routing error exposed by TestStoryStartupCombinedAndSeparateFeedback, not merely an incomplete DB fixture. The new hook now admits only SelectedAccountCurrentWorldStream, matching the event controller's existing producer scope, after the same exact activity-socket ownership guard. Primary startup follows its original path and does not open a world checkpoint. The existing combined/separate startup regression for all three patrols remains intact; the new cold-C03 regression independently exercises the actual Earth current-world producer and persistence reload.

## Sealed Earth-hook native restart — 18:48 UTC

The coordinator's184648 build passed the focused startup/event regressions and all four core packages; deployed `/proc/1/exe` SHA256 is `0a6fade53d2657df9a0ff11c1dbbc9b4654a5ab6a9e4ea36f1b28afc39c9047b`. The owned stopped database was backed up before deployment, retaining the original core and Moon reward. Fresh evidence uses the separate `traces-ownedbranch` namespace. A mistaken literal RPCS3 `--headless` launch created no game frame; it was stopped before gameplay. The corrected existing custom build uses `--no-gui --input-config Default` on the dedicated Xvfb99 display, and its exact start command is frozen in the private run wrapper. Native signup notice/content verification were cleared before the settled Titan selection script; controller input sent during cache loading was discarded and supplies no trial evidence.

## Native Earth success — 19:03–19:07 UTC

The real cold Earth admission persisted the first Mothyards schedule in `cosmodrome-patrol-fbe54a2d9819a44b9ec760cdd2e5d02c`, Current48, source `patrol_world/6/358ebae1/pf_event_countdown_dropship_only[0]`. The verified native F4 baseline was live/inactive at19:03:25.513; the clock wait admitted the postlanding approach after26s. Ordinary short movement and heldSquare started defense at19:04:12.419 before19:04:25.065 deployment expiry. Already-inside occupancy immediately accrued without a fabricated extra report.

The bounded one-step visual conversation and independent position/checkpoint monitor retained the player3.5–4m from the source center. Native enemy pressure, projectiles and damage indicators were visible; early camera turns faced the Warsat body, so ordinary aim correction was necessary. This profile's visible right-Y response is inverted relative to the initial steering note; screenshots, rather than that note, determined correction. A proposed0.6s camera action was rejected by the existing0.4s controller safety guard with no input sent, then corrected. Player health and reserve-ammo assists, process-scoped inactivity duration assistance, guarded travel and ordinary controller attacks are disclosed. No enemy/event state was edited.

Terminal time19:07:12.419 recorded180000ms/100% and once-only reward. Earth37369 key `60000021f00091f5` was granted19:07:13.503406661. Original37366 key91f3 is unchanged; the documented temporary FIFO retired Moon37370 key91f4 while retaining its source receipt and repair history. Compact proof is `earth-live-deployment.json`, `earth-settled-defense-floor.json`, `earth-native-defense.jpg` and `earth-success.json` in `captures/rpcs3/analysis/20261015-sleeper-warsats/`.

Fresh orbit notices initially left the cursor in a different position from the relaunch script's assumed center. The tutorial footer remained visible but did not block the Director: the bounded measured SetDestination move(-.8,+.6,.7s), Cross.35s opened it after a normal character-menu close. Actual selection wire08f4baea4f10d7e5ee830d, not the footer or script exit status, was accepted as launch evidence. The corrected private Mars menu continuation uses the same bounded opening and will be checked independently.

## Mars short-supervision timing correction — 19:10–19:14 UTC

Attempt6 used a fresh real instance `mars-patrol-f1e7207325f8155aa3197623606312b1`; native Ghost started19:10:51.433 and the initial guarded move onto the measured settled6m floor passed. Source Cabal with visible health bars and weapon fire were captured along with ordinary aimed firing in `mars-native-combat.jpg` and `mars-native-combat-inputs.jsonl`. Independent checks caught Phalanx displacement and guarded returns passed without bypassing physics, including14.23m and42.51m displacement.

Despite single-step leasing, each model review still consumed15–20s. Repeated shoves therefore exhausted more than the available60s outside-ring allowance before the deterministic handoff was prepared. The source correctly expired19:14:51.433 at135717ms/75% with no Mars receipt or component. `mars-failed-6.json` retains the negative. The stopped supervisor was suspended at its current step boundary; its child finished, then the parent was terminated before any replacement controller started.

The next private bounded controller uses actual0.6s L1+R1 bursts, native Square reloads, and fresh owned selection/Current/player plus persisted phase/progress and distance checks every roughly1–2s. A shove uses the same ordinary ground step and unchanged guarded return API; no unique body causes read-only settling and suspension, never a bypass. Native combat has already been visually qualified; model review is reserved for occasional target checks rather than inserted into every timing-sensitive defense step. Source timers, occupancy sensors and rewards are unchanged.

## Mars postwrite reconciliation — 19:21–19:28 UTC

Attempt7's fast controller maintained real progress to159142ms/88% with enough remaining deadline. Return59 then wrote the qualified settled position but its released-frame physics discovery failed. The helper correctly left its journal UNVERIFIED, write_call_returned=true, failure_phase=verification, with an after-actor witness exactly at the requested floor. The controller failed closed and did not repeat the write. Inspection later found the same original process/UUID/owner with matching current physics at a naturally displaced position; the event expired169986ms/94% without credit. `mars-failed-7.json`, `mars-postwrite-unverified.json` and `mars-readonly-reconciliation.json` retain this boundary.

The coordinator approved a narrow automatic recovery for that exact applied-position/body-discovery case. It never changes the original journal or marks the original return verified. Bounded read-only reacquisition must recover the original PID/start time, executable UUID, full owner generation, first-person actor and unique matching current physics. Only then can normal monitoring/input resume; any later relocation uses a new live observation, new expected position and exclusive new journal through the unchanged helper. Replacement identity, persistent ambiguity, write-call failures, unknown errors, angle changes or absent applied-position evidence still stop the controller. Two offline tests exercise these positive/negative journal and identity/body branches; an actual read-only reacquisition of return59 passed with writes=0. Ordinary bounded melee and grenade inputs supplement firing/reloads in the fresh attempt; no production timer, occupancy or reward change was made.

## Mars current-state recovery and ordinary steering — 19:30 UTC onward

Attempt8 exercised a different postwrite case: the acknowledged write's released-frame after-actor had already moved0.94m from the requested floor during a shove. The exact-position predicate rejected it, preserving UNVERIFIED status. The same original owner later had matching current physics, but no retry was made; the window expired110013ms/61% with no Mars award. `mars-failed-8.json` and `mars-postwrite-displaced-unverified.json` retain the negative.

The coordinator approved current-state-only reconciliation for an acknowledged, finished position helper with verification-only missing-body outcome. It asserts no original target settlement. An independent scan rejects in-flight position writers; bounded read-only requalification requires the original PID/start time/UUID/full owner and unique matching finite current actor/body, with the same live Current/scene/traffic guard before and after. Original journals remain UNVERIFIED. New input or a new guarded operation can start only from that observed state, never by replaying the old operation. Three offline tests also reject in-flight writes, wrong scene and ambiguous bodies in addition to prior identity/journal negatives.

The next controller removes lunging melee/grenade input. For modest displacement it reuses the existing visual driver's measured camera-relative movement vectors to walk toward the qualified settled floor in0.7s native steps; every step is followed by fresh source/pose inspection. Larger displacement retains the fully guarded fallback. Ordinary crouch and firing are used; no super, event timer, sensor, enemy vitality or reward modification is introduced. The reusable measured floor is checked in as `tools/input_examples/routes/mars_patrol_warsat_defense_floor.json` and validates through the standard route helper.

## Mars ordinary damage qualification — 19:42–20:18 UTC

Attempt9's current-state-only recovery succeeded three times and ordinary steering returned the player from modest displacement, but blind rotating fire did not suppress close enemies. The occurrence expired160809ms/89% without a component or receipt. Its negative does not change the production timer or occupancy requirements. Earlier references to the individual shoving unit as Phalanx were visual inference; source squad membership alone does not identify a unit's native name.

Attempt10 was a bounded combat diagnostic. Fresh source F1 membership joined exact full-generation owners to native entity definitions. Aim-only inspection showed80d1389d as Legionary and80d0bf9b as Colossus. A separately observed80d1389e showed the native Phalanx label and shield. The existing guarded aim helper then sent ordinary heavy L1+R1 attacks for8s at each of the Legionary and Phalanx. Read-only damage-component inspection verified both authority/local body pools decreasing0.9466667→0 for owner771457559/80d1389d and0.6867868→0 for owner184254994/80d1389e. The Phalanx shot used head height2.1m; its body contract remains source-qualified80d1ad5e. No enemy state was written. Compact source hashes, before/after vitality and assist disclosure are `mars-native-heavy-damage.json`; the exact shielded native nameplate is `mars-native-phalanx.jpg` in the same capture directory.

The next private supervisor replaces blind rotating fire with bounded1.4s guarded native aim bursts at freshly resolved living targets, prioritizing the qualified Phalanx definition. Each burst retains exact target ownership, executable, player and damage-layout guards; target retirement stops that burst, with any next target selected from a new observation. Source occupied time, position and ordinary floor-return checks remain between bursts. This is a driving change only; production event logic is unchanged.

## Native Mars success and three planet histories — 20:18–20:26 UTC

Fresh instance `mars-patrol-1cb9fa016e2940e24d7ecdd17fcdb54f` admitted Current144 and source occurrence1 at `mars_world/18/9f5429a5/pf_event_countdown_dropship[0]`. Ordinary heldSquare started Ghost defense20:18:59.647. The initial fully guarded hop used the measured settled6m floor; the final deterministic supervisor then needed no further relocation. It sampled actual persisted occupancy and current actor position between short guarded native heavy bursts. Read-only before/after pools verified seven kills in the actual defense, including four Phalanxes, two Legionaries and a Colossus. A newly verified Colossus entity bound the already verified80d13901 damage component; its exact binding and native identity, rather than a template name guess, determined targeting. Every target record states enemy_writes=0.

The source reached180000ms/100% and terminal20:21:59.647UTC, retaining participation and once-only reward. Atomic Mars37371 key `60000021f00091f6` was created20:21:59.950646944. Its canonical receipt is `relic-warsat/15dde3b01f0cc08e6b39b56f440997dc4d745543a78c80d2df9c47c9faf20abf`; the temporary FIFO retired Earth91f5 and preserved both earlier planet histories/receipts. Original37366 key91f3, created15:46:56.050652654, remains unchanged. Native sources1228/1229/1230 now all equal3. `mars-success-11.json`, `mars-success-supervision.json` and `all-planets-core-history.json` retain this compact proof. `mars-success-native-interaction-ring.json` includes the actual successful occurrence's F4 interaction and F28 occupancy changes, with zero decode failures; `earth-native-interaction-ring.json` retains the corresponding Earth positive.

The final run disclosed owned-player health, reserve-ammo, camera aiming, guarded initial travel and bounded inactivity-duration assistance. No enemy health, event counters, mission sensors or rewards were edited. Ordinary targeted attacks solved the repeated displacement that blind firing had not suppressed. The process-scoped inactivity setting was restored900000ms in orbit at20:22:25.996; no assist processes remained. The final native core inspection uses only hover and Triangle, with no repair Cross input.

All three original-core native repair tooltips visibly showed enabled Select: WARSAT//MK19/TERRA/RSPN, LUNA/RSPN and MARS/CHLM. The cursor used screenshot feedback at each node; no Cross or repair mutation was sent. `core-earth-select.jpg`, `core-moon-select.jpg` and `core-mars-select.jpg` retain these witnesses. `all-planets-core-history-after-hover.json` confirms the original core, planet histories and receipts unchanged after inspection.

Teardown stopped only this lane's tracked RPCS3 PID69705, its dedicated client/server containers and local trace-sync PID86645. PINE then reported not running, with no tracked RPCS3 process; both owned containers reported exited. No assist process remained, and the inactivity duration had already restored in orbit. A consistent final database backup and private full trial logs remain on remote NAS; compact source/runtime/UI proof stays tracked. Only hash-verified remote duplicates may be removed from local ignored bulk state.

## 2026-10-15 HUD request and player gate negative

The targeted countdown check preserved the already accepted three-planet quest
completion. Build 215758 (`9ea7f3f1163a4566c2e2bc9907ae12311acc3186d3c55d41cbf93fe93c03e5b2`)
requested F32 ShowTimer on both deployment and defense. Recovery found that the
interrupted harness had stopped before route replay because its exclusive output
directory already existed; the native idle watchdog later returned the client
to Orbit. No old controller or assist remained. A fresh namespace and actual
expanded-path preflight preceded another launch.

Moon instance `moon-patrol-5b69b69ed5b7f52803021bd76b0e2b3c` retained deployment
deadline 1792104040574. Two native frames were 9.988 s apart, with about 32 and 22 s
remaining. Ordinary approach and held Square started Ghost defense 22:40:26.523 UTC,
retaining deadline 1792104266523. Defense frames 11.260 s apart had about 238 and 227 s
remaining; native Transmitting WARSAT 9→15 and persisted occupied time 2333→13849 ms
proved the real interaction and continued progress. None of the four frames
showed objective countdown digits. Eleven running F32 publications independently
decoded ShowTimer=true and PlayerMask=0.

Native pool row 0 mapped the full owned entity; its membership index+04 was 0.
A decoded GROUP 0 identity prefix matched the row's network identity+08 and actual
CharacterKey+18. The attempted F32 memory subsection used the transport sensor
metadata base instead of the runtime controller base and is explicitly invalid;
none of those F32 memory values are used as evidence. The source wire, native
player join, frames and timestamps remain qualified. Compact proof is
`captures/rpcs3/analysis/20261015-hud-countdown-warsats/negative-observations.json`
and its four sibling JPEGs. The client patch manifest remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Ordinary Ghost/heldTriangle input returned to Orbit after the brief sample.
The bounded vitality helper ended; no full defense or new reward was attempted.
Original core 37366, all three history values and all three canonical receipts
matched the accepted after-hover receipt exactly. Guarded measured-floor travel
and a 120 s player vitality refresh were the only assists for this display check.
The zero-mask negative was accepted, so it will not be repeated.

## 2026-10-15 HUD player-mask correction accepted

Build 224308 (`c0a965ecff5d50b351b32a01d12a58df49c5bb031621f1a661166cea90f677f0`)
selects the admitted player's actual reserved GROUP in F32 PlayerMask. The
coordinator sealed the build after focused mask/objective/Shadow/Warsat tests
passed in 1.702 s. This lane backed up the stopped DB locally, passed quick/FK
checks, then hash-copied it to NAS; the deployed `/proc/1/exe` matched the seal.
The negative trace namespace was preserved. Both PPU and SPU used LLVM in the
same custom emulator, profile and exact client patch manifest cited above.

Fresh Moon instance `moon-patrol-8f96b8c28d26a2dec01ef637c15f5cad` visibly showed
DEFEND THE WARSAT with deployment 0:31→0:21 across 10.002 s. Its original deployment
deadline was 1792104964150. Ordinary held Square began real Ghost defense
22:55:50.165 UTC with deadline 1792105190165. Defense frames 11.285 s apart showed
3:58→3:47. Native Transmitting WARSAT 9→15 and persisted occupied time 0→13302 ms
independently confirmed advancement. Twelve running F32 publications decoded
ShowTimer=true and PlayerMask=1; the actual wire GROUP 0 identified the owned
character. The four digits agree with the original deadlines within their
recorded screenshot capture intervals; exact rounding boundaries remain
unqualified.

The optional read-only runtime sample failed its resource/schema header guard
and emitted no objective memory values. It is excluded: this check does not
claim live runtime+404 observation. All positive frames also display Guardians
Linked:0. That adjacent counter's semantics and retail parity are unqualified;
the accepted boundary is the countdown, not full HUD parity. No further trial
was run for either diagnostic. Compact pixels, original clock/mask records,
interaction history and canonical unchanged earned state are in
`captures/rpcs3/analysis/20261015-hud-countdown-warsats/positive-observations.json`
and its sibling positive JPEGs.

Ordinary Ghost/heldTriangle input returned to settled Orbit; later main
keepalives confirmed connection. Original core 37366, three native history
values and three canonical receipts remained exactly equal to the accepted
after-hover record. The brief check used the same disclosed guarded travel
and 120 s vitality refresh, with no event, enemy, counter or reward writes.
RPCS3 PID 36, both owned containers and the local trace follower stopped. Final
local SQLite backup passed quick/FK checks, then its NAS copy matched SHA256
`22596a3607fd7d9655e412275dc9333429c20b9652d9a83b83f6cd3c21515797`.
All twelve raw trace files across the negative and positive namespaces were
archived remotely and hash-verified.

Menu preflight lesson: this prepared character displays several Destination
Revealed notices on a cold restart. Clear those native notices before centering
Orbit through character-menu open/close; visually confirm cursor 640,360 before
the saved Moon launch. The whole-frame cursor detector mistook armor features
for the cursor. The right-hand card ROI 650,0,600,600 isolated the real pointer,
and the qualified Titan card target was 850,338 at 1280×720. Stop a mistaken
controller before replacement input; bounded native movement can finish a
known card selection without repeating an unchanged timing-only script.

## 2026-10-15 Guardians Linked publication negative

The user requested a separate repair of the visible Guardians Linked counter.
Sealed build `643709c2246cfa9d385c76acb005856f3d9f44f6deeb97b9f901fc148d7745be`
published the qualified F28 occupancy in F32+2c4. The accepted quest DB/profile
and custom LLVM client were reused; no quest, full defense or reward was replayed.
Fresh Moon instance `moon-patrol-9de798e797dcb8d52c95d38f9c4de546` reached its
first deployment, then actual ordinary approach and held Square began defense
with original deadline 1792107834990. Four ordinary 1.6 s back/forward crossings
produced fresh F28 sequences 4/5/6/7 and matched F32+2c4 values 0→1→0→1.
Each screenshot was bracketed by matching source and publication observations,
with the same owned native player lifetime, occurrence, phase and deadline.

All four native captions nevertheless remained Guardians Linked:0. Countdown
3:52→3:45→3:39→3:32 continued against the original deadline. Persisted occupied
progress paused outside (5383→5383 and 12304→12304 ms) and advanced inside
(6897→9883 and 14370→17124 ms), so actual ring input was independently qualified.
This is a display negative, not counter acceptance. Initial deployment and
subsequent Ghost defense both published phase3; native RE is investigating
refresh behavior for unchanged objective identity/phase. No direct runtime F32
memory observation is claimed. Compact input, exact C06/F28/F32 rows, pixels and
unchanged earned-state proof are in
`captures/rpcs3/analysis/20261015-warsat-linked-players/counter-publication-negative.json`.

Ordinary Ghost/heldTriangle returned to settled Orbit. Original core, all three
history values and canonical receipts exactly matched the accepted after-hover
record. Saved guarded floor travel and bounded 120 s player vitality refresh
were disclosed assists; the latter ended on the Orbit camera/lifetime change.
RPCS3 PID41, both owned containers and trace follower stopped. The consistent
local-filesystem SQLite backup passed quick/FK checks and its NAS copy matched
SHA256 `eab8bd0c0422c5bb575eeaaddc2e8917d57a6bdd36793dd11909b0ed6a429d4d`.
Four raw trace files were separately hash-verified on NAS. The unchanged run
will not be repeated; the same DB/profile and proven route remain ready for a
qualified refresh correction.

Offline UI follow-up copied only the six actual installed
`ps3_ui_menus_0018_0..5.pkg` files to shared NAS for the approved extraction
worker, preserving their USRDIR layout and verifying each source/copy SHA256.
The installed runtime sources were regular epyc2 files, not NAS symlinks.
`captures/rpcs3/analysis/20261015-warsat-linked-players/installed-ui-manifest.json`
retains path/hash provenance; no package binaries or new native trial were added.

## 2026-10-15 Guardians Linked native correction accepted

Sealed build `f22f1083e197b5ee407b3a809e4ea514b79333e31ceb42f118a2ad36976abe42`
binds active F32 ProgressSource (legacy Unknown38, native+38) to the actual Warsat
spawner `25211add:4:41`. Native interface `d868ec81` method19 computes the HUD
count from live filtered contacts. The failed F32+2c4 count policy was removed;
that unrelated field correctly remains zero. The coordinator sealed this source
after focused tests passed in 1.706 s; the serving executable hash matched.

A fresh output namespace reused the accepted DB/profile, saved Moon floor route,
actual held-Square Ghost interaction and four ordinary 1.6 s back/forward inputs.
The sampler required the actual source reference, fresh native F28 sequences,
ShowTimer, PlayerMask and the same occurrence/player/deadline; it did not treat
+2c4 as the visible count. Four native frames visibly showed Guardians Linked
0→1→0→1, matching fresh F28 sequences 4/5/6/7. Countdown 3:53→3:46→3:39→3:32
continued against original defense deadline 1792110043915. Occupied progress
paused outside (4466→4466 and 11299→11299 ms), and advanced inside (7265→9273 and
14337→16371 ms). No timer reset, full defense, new reward or multiplayer trial
was needed. Exact rounding boundaries and broader HUD parity remain outside
this check; failed earlier native memory reads remain excluded.

Compact exact C06/F28/F32 records, input times, four crossing JPEGs, normal Orbit
exit and unchanged earned-state proof are in
`captures/rpcs3/analysis/20261015-warsat-linked-players/counter-native-positive.json`
(SHA256 `3eef25104a1d54b581c401ca0896f7710311e327d8b944f8bd32752676df02c2`).
The exact client patch manifest remains the one cited above. The same disclosed
saved guarded travel and bounded player vitality refresh were used. The refresh
ended on the ordinary Orbit player-lifetime transition; no event, HUD, counter,
enemy or reward writes were used to establish the pass.

Original core, all three planet history values and all three canonical receipts
exactly matched the accepted after-hover record. RPCS3 PID 41, both owned
containers and the trace follower stopped; PINE reported not running with no
tracked process. A consistent local-filesystem final SQLite backup passed
quick/FK checks, then its NAS copy matched SHA256
`27a3e6cdaafd6ac0325482f93317b46a6d7a260dfb554fb39616056b2f02e6b6`.
All four new raw trace files were hash-verified on NAS. No further native trial
was started. Replaying the previously recorded bounded Titan-card inputs reached
the native Log In hover directly, avoiding another cursor-feedback loop.
