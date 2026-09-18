# 2026-09-17 Restoration implementation and live verification

Dedicated worktree `work/restoration-20260917`; exclusive emulator container
`a7950x:d1-tower-pair-2-20260913`. Local server bound to 192.168.1.196 ports
8080/8443/10000/30001 and UDP 3478/3074. Other agents use separate hosts,
processes and databases. Shared captures are read-only.

Used the RPCS3 control skill and `tools/rpcs3ctl.py`. Custom emulator is
`/run/guardian-full-20260916/cycle-l/rpcs3`, SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`.
Runtime log confirms both PPU and SPU Recompiler (LLVM). Game provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No gameplay client patches, NPC-health edits or completion-flag memory writes.

Walkthrough consulted:
https://www.gamerguides.com/destiny/guide/walkthrough/earth/restoration
The authored mission sequence is ship scan, network scan, Dock 13 Fallen,
Riksis and support, Warp Drive/results.

Package extraction merged read-only base and update package roots before
following the Restoration scenario, scene/resource roots, placed objects and
configuration tags. A base-only initial extraction was stale; replaced only
private extracted tags with current update versions. Final catalog extraction
has zero missing dependencies. Warmind's separate scenario was also exported
for its assigned agent. No raw package assets are committed.

Implemented the named objective/encounter adapter and native private Dock
admission. The hardware progression test consumes real Ghost incidents and
squad state reports sorted by captured frame order. It validates completion at
5315 after the final supporting Vandal group, not at Riksis death 5133.
Shared reward integration comes from the parent: 1800 mission XP, history42,
activity163/value2, Scoutmail arms and Calcutta-LR1 special weapon staged until
Continue; a matching owned quest can separately advance for 500 XP.

Live run A cloned the previous Titan demo DB through SQLite backup. The
client reached Earth Director but showed gray mission nodes. Run B uses a
fresh explicit tower-solo-gold seed, level40 test progression and the normal
Flashbang upgrade/tutorial sequence. No native history or eligibility flags
were changed. The fresh demo has identical native history to the original
clone. Gray mission nodes remain after all tutorial overlays are cleared;
parent is investigating normal Tower quest prerequisites. This is not live
mission-completion evidence.

Experimental package initialization builds all 96 Dock scene sensors with
constructor defaults, one typed trigger annotation and retained instance
values. Native admission contains 100 sensors and an authority map; the four
extra sensors are resident timer/response state. Baseline still uses captured
initial values, and the generated candidate is not yet activated live.

Follow-up: complete `go test ./v2/internal/game ./v2/internal/bap
./v2/internal/db` passes after adding a real owned Store to the old story
socket test and updating the shared Warmind reward expectation. Explicit
Restoration combat permission now permits the measured Riksis award of 250;
the shared classifier verifies all 22 retail kills total 850 combat XP.

The old `/debug/events` route returned HTTP404 and applied no bundle. An
isolated, backed-up prerequisite comparison instead changes only native
character history entries154/691 from1 to3, matching Amanda/Zavala evidence.
These are test prerequisites, not normal quest-completion proof. Run C uses
the same DB, updated mission binary, and confirmed PPU/SPU LLVM. The exact
edit is recorded in `progress_logs/restoration-20260917-evidence/prerequisite-history-test.json`.

Character-history-only comparison did not restore Director nodes. Restored
154/691 to1. Run D temporarily preserves account investment field10 in the
local login sanitizer, leaving all character history unchanged. This is an
uncommitted diagnostic; it will be reverted after the comparison.

The generated Dock candidate now retains only currently provided globals
that are declared by the same scenario. The four extra native keys resolve
to `obj_placement_ch4_m03._object_filter`,
`amb_hive_small_cave01._respawn_timer`,
`amb_fallen_snowyhall01._respawn_timer`, and
`wave_encounter_fallen_blast_transition._respawn_timer`. The complete candidate
is96 records without retained residents, or100 with those four; no neighboring
local placements are initialized. Constructor-only candidate is1096 bytes,
versus9588 for native admission with current state and authority header.

Run D process ownership: server started by this agent's isolated execution
session12356, emulator433887. Its only source diagnostic is preserving account
field10; account offer field14 is still stripped. This keeps the account-history
and account-offer hypotheses separate. No production code changes are inferred
from a screenshot alone.

Run D account-field10-only comparison reached Director with the cursor directly
on the Restoration star and a normal Cross input. No tooltip or selection;
small orange offer badges appeared but missions remained disabled. Screenshot:
`progress_logs/restoration-20260917-evidence/director-account-history-only.png`.

Run E changes only the temporary sanitizer exception from field10 to field14;
character history is back to baseline. Account field14 is the256-entry two-bit
offer array, including PlayStation14, Online Enabled15 and Full Purchase16.
Server execution session64871 and RPCS3 PID434330 are exclusively owned here.

### Combined prerequisites F and coherent quest setup G

Integrated production account history/offer storage (b789997, d77a03d) and sparse mission publication fix81c6d2c; removed temporary sanitizer bypass before rebuilding. Full game/BAP/DB tests pass. F explicitly initialized demo account history10/offers14 and character native history154/691=3 after SQLite backup; this is test setup, not earned live progression. Runtime PINE account pointer0x01ab6258 read0x600e3b58; decoded offer bytes14/15/16/221 all2. The cursor over Restoration plus Cross still produced no panel/selector. Evidence: `progress_logs/restoration-20260917-evidence/combined-prerequisite-setup.json`, `combined-runtime-offers.json`, `director-combined-prerequisites.png`.

F orbit screenshot at12seconds showed level0/light0 despite character selection40/8. Root is inspecting the wire projection. Before G, backed up DB and replaced owned975b with98b5 via existing GrantItem plus zero-valued objective726714903 through ApplyQuestProgress, retaining selected slot278 and metadata. This explicit coherent prerequisite setup is recorded in `progress_logs/restoration-20260917-evidence/explicit-quest-prerequisite.go.txt`; no completion/reward receipt was inserted. G will first check stable orbit and character screens.

Before G title Cross/SignOn, root identified the actual profile mismatch: database local-account display_name was User_1 but exclusive RPCN identity is RPCS3_7KCJ0UIUcU. Current strict self-lookup binds account identity, unlike old implicit behavior. Updated only local-account display_name to the authorized RPCN name before first authentication. This is a harness identity correction, not an eligibility override. Prior individual prerequisite failures do not isolate prerequisite necessity while this identity mismatch existed.

G matched identity now shows stable orbit40/light8 and ship, and Restoration is normally selectable (Level2StoryEasy). The node is in The Divide, not the gray Gateway node used for earlier failed hover attempts. Preserved `orbit-matched-identity.png` and `restoration-director-selectable.png` in the evidence directory. Launch selected through controller. Prior prerequisite trials were confounded by the identity mismatch, so no necessity claim is made for account history/offers or character flags from those failures.

Live G reached Steppes through normal launch, both logged decoders LLVM. Existing player-only vitality helper appliedscale100 with exactUUID/ownership baseline65/85; receipt `live-player-vitality-scale.json`. Measured route reached crashed-ship DeployGhost prompt. Redundant final relocation was rejected before write by physics-owner guard; used realSquare5seconds at the confirmed prompt instead. UI and persisted revision7 both show Access Cosmodrome Network (`live-ship-objective.png`). Single Luna low in-world controller started in g-drive1 after a pre-API missing steering-file failure; no conversation was created by the failed harness.

G stalled during network navigation at player[-64.05,-664.87,7.72]. At20:05:15 allfourBAPclientstreams ceased; PINE remainedrunning, FPSoverlay and scene stayed pixel-identical and realSelectinput had no effect. Bounded hostGDB snapshot (correctcontainerPID mapping) shows RSX sched_yield in on_task, PPU9 waiting sys_event_flag_wait, no fatal/cycleerror. Evidence `live-network-navigation-stall.png` and `live-stall-thread-snapshot.txt`. Stopped owned client/server cleanly; no mission completion claim. H will restart using known ship/cavewaypoints and same Luna conversation; defer vitality assist until combat to distinguish the navigation stall from that optional helper.

### H baseline recovery and navigation

Rebuilt with stored native values and sparse publication fixes d63e0e7 / 8d7e274. Focused game, BAP and DB tests passed. H launched Restoration normally, with both logged PPU/SPU decoders LLVM. Real Square interaction at the measured ship prompt again advanced to Access Cosmodrome Network. H stayed responsive through extended surface navigation without the vitality helper, so G’s stall was not reproduced.

The same Luna conversation resumed in H. Travel used only previously measured ship, cave-junction and surface approach positions; the cave-junction name describes an outdoor junction, not the basement entrance. Surface collision caused repeated navigation failures around rocks and the shed. The native network objective marker is not an observed player position, and was not treated as a measured route. Private walkthrough doorway images were supplied to the controller without adding third-party images to tracked evidence.

After a visible critical-health warning during the perimeter search, the controller paused and the existing bounded player vitality helper increased owned baseline limits65/85 to6500/8500. Receipt: `progress_logs/restoration-20260917-evidence/live-h-player-vitality-scale.json`. This does not alter NPCs or mission progression. H remained in access_cosmodrome_network; no network interaction, Dock admission, combat completion or reward delivery is claimed by this checkpoint.

H network diagnostic: after the surface controller repeatedly misread the shed orientation, parent authorized a bounded unverified placement near the decoded marker at[-15.683627,-706.1745,2]. The existing ownership guard performed the relocation but correctly rejected its settling tolerance as the player fell onto the basement floor. This is not a validated measured hop. The actual basement was stable; a real camera turn south revealed the network map, and a real backward movement reached Deploy Ghost. Recorded actual player[-15.710691,-703.830139,-0.522546], yaw4.725824 in `tools/input_examples/routes/restoration_network_terminal.json`. The durable diagnostic journal and actual prompt screenshot distinguish requested marker coordinates from the measured interaction pose.

Real Square holds5/8/1.8 seconds hid the prompt while held but produced no Ghost incidents or network endpoint sense; persisted phase remained access_cosmodrome_network revision7. Select displayed the correct objective while the rifle stayed visible and Ghost did not appear in hand. Native comparison identifies omitted world controller/ship-endpoint closure rows between initial ship deployment and network activation; investigating those before the next baseline. This checkpoint proves terminal location and prompt only, not successful network interaction.

The missing controller release is concrete in native and live decoded state: authored `o_m1_crash_ship_cage_1` (`d7f68da0:4:0`) receives generation1/enabledtrue in native2644 and H frame745, but H never receives native2843 generation2/enabledfalse. Added only world-role frame2843/body69 to the owned ship→network transition. A native regression test checks reset/auth bits, exact package identity, generation/enabled values, and unchanged source/dynamic-argument bits. The separate ship endpoint52 updates2823/2873 remain excluded because their necessity is unproved. Fresh I will test the narrow release. Root’s generated Dock comparison modes are compiled with the captured default unchanged.

I narrow cage-close trial: normal Director launch and both logged LLVM decoders. The authored cage object is not an established global Ghost controller; earlier shorthand was too strong. Outbound native decoding confirms generation0/disabled→generation1/enabled→generation2/disabled (`live-i-cage-state.json`). Ghost was still visibly scanning the wreck15 seconds after the real ship interaction (`live-i-ghost-still-at-ship.png`). The new measured network route then passed in9.34 seconds (`network-terminal-replay.json`), but real Square5 seconds still produced no network interaction and phase remained access_cosmodrome_network revision7. Therefore cage closure alone is insufficient. Starting ammunition was22/189 before any firing, so the unchanged22/189 at the terminal is not evidence of a partial magazine. No vitality helper was used in I.

J adds the two omitted authoritative rows for the actual named ship endpoint `obj_placement_m0_5_o1._object` (`d7f68da0:4:52`), native2823/body84 and2873/body84, before/after the existing network transition respectively. The537-bit schema test verifies generation1/enabledtrue throughout, empty source reference, authored filter71, argument schema IDs80802140/8080279a, field6 changing1→2 and field8 changing1.0→0.0, with every other bit unchanged. The exact meanings of those dynamic fields remain unproved; the candidate preserves the native ordered lifecycle under actual owned ship interaction evidence rather than assigning semantics or emitting completion from elapsed time. Focused native tests passed; J uses the same unchanged profile and captured Dock baseline.

J endpoint-pair trial remained blocked: outbound endpoint52 lifecycle values match the added native rows, but Ghost still scanned the wreck and real Square at the replayed network prompt produced no interaction. The decoded world player record `eaaf16e2:12:0` remained stale while the primary player record had interaction token de0933db. Package descriptors identify that token as network object53; prior ship token6607d3fa belongs to object52. Native world rows2654/body47 and2851/body51 mirror the primary list clearing then network-token publication. K adds those scoped world rows and tests their single-record scope, exact32-bit token insertion and live character-key rewriting.

K world-token trial: normal Director launch and both logged LLVM decoders. Real ship Square advanced the owned instance6fd9346017069e882fc2df497c6190de to revision7/access_cosmodrome_network. The measured terminal relocation reached the clearly visible Deploy Ghost prompt; route OCR reported a false negative despite the screenshot. A real Square5seconds followed by6seconds waiting still produced no network interaction. `live-k-world-tokens.json` verifies the outgoing role2 player record clears at frame699 and publishes network tokende0933db at704, both with correct selected owner200000000ef35ec8, with no later overwrite. Therefore world token mirroring alone is insufficient; this is not a successful network scan. Evidence screenshot: `progress_logs/restoration-20260917-evidence/live-k-network-still-blocked.png`. No vitality helper or gameplay client patch was used in K.

L added native2832 objective/sequence starts before2840. Both authored sequences7/9 reached the wire with outerclock1293 and embedded activation1292; the genuine terminal prompt and Square5 still left revision7/access_cosmodrome_network. Evidence: `progress_logs/restoration-20260917-evidence/live-l-sequence-starts.json`, `live-l-network-still-blocked.png`, and read-only `live-l-sequence-metadata.json`. Thus the added starts alone did not fix interaction.

M timing comparison: the adapter had compressed native ship start, return and endpoint closure into one dispatch. Added a ship_scan phase after actual owned Ghost evidence, with persisted deadlines at28/30/36seconds for return sequences, network objective/token publication, and final ship endpoint closure. Timer callbacks are scoped to the same live instance, reject retired/canceled/missing streams, and use stable event IDs. Actual network completion cancels any remaining ship closure. No transport sleeps, grants, or network completion from timers. Focused tests exercise early events, reopen/retry persistence, no duplicate transitions, cancellation and unavailable streams; full local game/BAP passes with the three known missing-Warmind-asset tests excluded. Live causality remains pending M.

M successful network checkpoint: server instancec565b879f0b4cd8e51bc5350a7f652e6, owned RPCS3 PID448687, both logged LLVM decoders. Stage commands delivered at28.004/30.004/36.004seconds after accepted ship evidence. Ghost was visibly absent from wreck after transition. The known terminal hop again had an OCR false negative despite a clear prompt; realSquare5 then produced incidents2934/2805 in liveframes944/945 and network endpoint53 sense946. Durable runtime revision17 is find_warp_drive. Proof: `live-m-ship-returned.png`, `live-m-network-scan.png`, `live-m-network-input.json`, `live-m-network-state.json` under the evidence directory. No vitality helper used. Returned through the previously measured facility-road pose and resumed the same Luna-low conversation for actual Dock13 entrance navigation; memory explicitly corrected that network is complete.


### M activity inactivity return after the successful network scan

M completed both actual Ghost interactions and reached `find_warp_drive`, but returned to Orbit at 22:30:14 Pacific before Dock admission. The screen explicitly reported inactivity; main BAP and RPCS3 remained healthy. The last Luna pad movement was real, so the exact inactivity input predicate remains unresolved. Evidence: `progress_logs/restoration-20260917-evidence/live-m-inactivity-orbit.png`. The measured exterior landing in `tools/input_examples/routes/restoration_dock_entry.json` is a navigation checkpoint only. Luna's claimed upper platform at [86.93,-603.49,6.49] was underneath the structure and is not an entry checkpoint. N will reuse the proven ship/network/exterior poses with fresh sequence-clock rebasing and follow the visible stairs.


### N repeated Ghost success and explicit Dock loading state

N normally selected Restoration and repeated both actual Ghost interactions with fresh-start sequence clock rebasing. The network map scan and dialogue were visible; the durable instance reached revision17/find_warp_drive. Evidence: `progress_logs/restoration-20260917-evidence/live-n-network-scan.png` and `live-n-network-state.json`.

Dock preload succeeded at the measured exterior landing. On subsequent ordinary movement near [85.29,-608.88], both original activity streams explicitly sent state2 (`a160`, frames1450/1451) and failed because the adapter sought nonexistent `restoration-dock-*-loaded` fixtures. Black loading and public-host admission retries followed; the public-host errors are downstream fallout, not grounds to weaken admission. Native June16 frames3507/3509 then3563/3565 instead coalesce preload to ready. The scoped fix acknowledges a separately reported state2 with the existing typed sparse membership serializer/live service token, preserves the coalesced path, and never emits a scene before ownership admission. Tests exercise both roles, explicit0→2→3, duplicates, stale2 after3, and coalesced0→3. Live post-fix verification remains pending. Boundary requests: `progress_logs/restoration-20260917-evidence/live-n-dock-boundary-requests.json`.


### O loaded-state acknowledgment and ordinary stair/door traversal

O repeated normal launch and both Ghost scans. Actual state2 requests1356/1357 received sparse typed acknowledgments1358/1359 and both streams continued without error (`progress_logs/restoration-20260917-evidence/live-o-loaded-ack.json`). Ordinary supervisor controls then reached a visible grated stair landing [86.205,-603.121,6.047], climbed toZ10 and passed the doorway to [97.150,-616.887,10.040]. Both measured poses and before/after input receipts are included in `tools/input_examples/routes/restoration_dock_entry.json`. This is exterior/entrance navigation proof, not yet private Dock scene admission. Same continuous Luna thread resumed inside the corridor.


### O ordinary corridor boundary and rejected cross-mission landing assumption

After the corridor driver stalled, supervisor ordinary controls navigated the rubble and shelving rooms to actual [111.1403,-591.6521,10.0805], where the HUD displayed persistent LOADING. Measured breadcrumbs, input receipts and screenshots are in `tools/input_examples/routes/restoration_dock_entry.json` and `progress_logs/restoration-20260917-evidence/live-nav-*.json/png`. No Current104 or ownership release was sent by this checkpoint.

Before that traversal, two explicitly authorized probes used Guardian's exact measured Dock landing. Both wrote successfully but failed post-write settling: physics displaced the player and each ended in Misadventure. They are NOT safe Restoration route points before admission. The first error was initially misreported as a pre-write rejection; the full write receipt corrects that interpretation. Both probes canceled Requested104 to empty/state0, and ordinary respawn renewed Requested104/state3. Evidence: `live-o-known-pose-negative.json` and `live-o-known-pose-authority.json`. No further cross-mission position probes were used.

The shared transition audit then found `rewritePrivateTransitionFlags` attempted a67-bit read through a reader limited to64bits, leaving captured readiness flags4 instead of live flags3/5. This is a concrete coherence defect; causal live verification awaits a fresh trial with the shared fix. The current LOADING boundary was reached entirely by ordinary input after respawn, and remains distinct from the failed pose probes.

O read-only LLVM-compatible transition sampler verified the owned PID and exact UUID for12samples while at the ordinary loading wall. All samples had current/pendingstage36, pendingerror0, latcherror-1/count0 and diagnosticerror-1/stage0. This is absence of a latched transition error at this checkpoint, not proof of successful admission. Receipt: `progress_logs/restoration-20260917-evidence/live-o-loading-error-samples.jsonl`.


### P native Dock admission and capture-backed spawn baseline (September18)

Fresh P used the bounded generation rewrite fix, normal Director selection, both real Ghost scans, and only measured Restoration approach poses. Ordinary movement north from the shelving room crossed into Current104 at23:55:41Pacific (September17); both native scene streams delivered and the HUD showed Dock13/Respawning Restricted. P's initial requested generation was4, equal to the original capture, so this success alone does not isolate the generation fix from fresh loading/route conditions.

The owned entry trigger dispatched `restoration_dock_entry` at23:55:41.820. Both ambient groups subsequently supplied actual active4 witnesses, and the combat-room screenshot shows Shanks/Dregs/Vandals. Thus the capture-backed baseline has proven admission, entry signal/effect and actual spawned actors. Named generated modes remain untested. Durable evidence: `live-p-dock-baseline.json`, `live-p-dock-admitted.png`, `live-p-dock-enemies.png`, and ordinary pose receipts under `progress_logs/restoration-20260917-evidence/`.

Ordinary interior route: descend southwest from admission, go to the WEST exit beside the orange machine, then north through the doorway; wandering underneath the stairs is unnecessary. Actual measured combat entrance[92.0144,-580.4963,7.4056] was added to the route. Before combat, the authorized player-only vitality helper scaled owned65/85limits to6500/8500, with reversible receipt `live-p-player-vitality-scale.json`. No enemy health or completion fields changed. Same Luna-low conversation resumed combat; the first actual kill is recorded, but full completion/results/Continue are still pending.


### P actual Archon activation, bounded camera assistance, and interruption

The same Luna conversation produced five kills, then stalled tracking moving targets. After its clean pause, the supervisor used existing camera-only aim helpers on visibly identified Vandals/Shanks, followed by bounded real L1/R1 fire. Target identity was rediscovered for this run; runtime owners are evidence, not route constants. No enemy vitality, ammunition, incident or completion field was written. The ninth actual kill cleared the second ambient squad and emitted the three Archon command groups at00:26:48.638–642Pacific. `live-p-riksis-spawn.png` shows the actual Riksis, Devil Archon nameplate and multiple supporting actors firing. All four squads subsequently reported active4.

Riksis took visible17/18-point weapon damage through five bounded magazines. One support enemy died during combat, taking persisted totals to10kills/0deaths and clearing archon_4. Before the next shot, both activity streams closed at00:30:31.113/238 and the HUD entered black loading. Later public-host admission retries are downstream fallout. No mission completion, reward, results or Continue was observed.

Actual L2 and left-stick input at1789716607.183 moved the player from[80.1373,-570.5457,6.2292] to[80.2186,-571.8331,6.1923], about24seconds before closure, followed by normal ADS fire. Thus this is not explained by the prior M stick-only15-minute pattern. Six read-only PINE samples preserved diagnosticstage36/error104/dialog36632a87, previouserror104/count1, and current/pendingstage27. Its recorded diagnostic timestamp1789716692 is later than the first close, so it is not yet proof of the initiating error. Compact events, state, input receipts and screenshots are `live-p-combat-interruption.json`, `live-p-interruption-state.jsonl`, `live-p-last-movement.json`, `live-p-riksis-damaged.png`, and `live-p-interrupted.png` under `progress_logs/restoration-20260917-evidence/`.


### Q actual mission completion, results and Continue (September18)

Fresh Q used both logged LLVM decoders, the same custom renderer-fixed emulator and signed-manifest ELF (manifest `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`), normal Director selection, measured Restoration routes and actual Ghost interactions. The shared private-scene C06 liveness fix kept the primary stream alive through the complete fight. Bounded camera aiming selected visibly verified enemies, then ordinary L1/R1 fire killed9ambient enemies, Riksis and3supporting Vandals. Ordinary movement collected primary ammunition; no NPC health, ammo, incident or completion fields were written. Player-only vitality scale100 was the existing authorized assistance.

Riksis death produced the actual NLSDrive toast. The final supporting Vandal produced MISSION END29 and LevelUp15. Results showed13kills,5precision,0deaths and both reward icons. XP increased101941→104806:565combat+1800mission+500for the owned98b5→98b6 quest transition. The native22kill recording also contains6later supporting Vandals and3incidental public enemies; later reinforcements remain outside this adapter's current proven scope.

Triangle0.12s and1.5s did nothing. The previously established4second hold immediately returned to Orbit. BeforeContinue, both reward identities occupied pending slots163/164; afterward the same Scoutmail/Calcutta-LR1 identities occupied55/103 and pending awards were empty. The untouched pre-Q profile is retained privately for a matched fresh members initializer comparison. Durable Q receipts/screenshots are under `progress_logs/restoration-20260917-evidence/`, including before/after reward state, actual input duration and bounded liveness statistics.

Two visible limitations were preserved and reported: the Mission Summary secondary PRIMARY WEAPON KILLS field remains1 despite13actual primary kills, and the character/Orbit card retains14 despite the earned15toast and stored level15. Root owns those shared projection corrections. Continue itself required no server fix.


### R named generated local Dock initialization and full encounter completion

R cloned the untouched pre-Q SQLite backup to a separate DB; character/progression and selected-item comparisons matched. Both logged decoders remained LLVM. Normal menus, both actual Ghost scans and measured Restoration routes reached the native104 admission. At01:31:17.917Pacific, the server applied `members` to33local Dock sensors, preserving the ownership header/order and67remaining records. The owned entry trigger dispatched at01:31:18.347. Ordinary left-strafe corrected one corridor wall approach; no forced membership or event input was used.

All96 live scene sensors had initial_pending=false in the read-only catalog. Nine actual ambient actors appeared and fired at the player. After the first real Shank kill, both ambient squads reported active4; all9 actual kills then cleared both groups and spawned actualRiksis with3supporting Vandals. All4Archon groups likewise supplied active4. The generated policy used named AI-objective references/vectors, explicit north2/south1 member counts and field5reset, with constructor-default PRNGseed0; captured random seeds were not copied.

Bounded visible-target camera assistance plus ordinary rifle fire completed all13kills with4precision and0deaths. Riksis visibly died and awarded the NLSDrive; the last support kill produced mission completion. XP and reward creation exactly matched Q:565combat+1800mission+500ownedquest, ending104806XP and2pending items. This proves the33local generated initialization supports the current encounter lifecycle, while67other initial records and later activation/effect payloads remain capture-backed. It does not prove later reinforcement waves or that constructor/bindings-only modes suffice.

R actual results showed13/4/0 and both rewards. The established4second Triangle hold returned to Orbit; both exact pending identities moved163→55 and164→103 and pending awards became empty. Durable evidence includes `live-r-members-initial.json`, `live-r-members-completion.json` and corresponding screenshots.

### S bounded client stall; T matched retry

S incorporated the shared primary-kill and earned-level publication fixes and retained `members` with the untouched pre-Q profile. Both actual decoder logs were LLVM. The ship scan produced its owned event, but client traffic stopped at02:05:07Pacific before combat; the server still delivered the28/30/36second lifecycle rows. The terminal route rejected before a write because activity traffic was stale. Three screenshots, including one after real Select, were pixel-identical (FPS26.13 and the same ship dialogue). PINE still reported running and the owned process consumed CPU. No vitality assistance, combat, XP publication or completion occurred. This resembles the earlier G stall but does not establish its cause. Durable receipt/screenshot: `live-s-stall.json` and `live-s-stall.png` in the mission evidence directory.

Stopped only S's owned RPCS3/server and launched T with the same build, baseline and members mode. The isolated remote control overlay now includes the current memory helper's post-write failure-phase labels; the local route already had the journal-presence guard against retry after a write. No gameplay or mission-policy change accompanied the restart.

T again completed both scans and reached nativeDock104/realentry with generated33locals. All96scene sensors had initial_pending=false and nine ambient actors appeared. The first real Shank rifle kill at1789723118.054094 (conn1/frame1412) correctly persisted kills1/primary1. At1789723139.704468 (frame1470), an actual death incident arrived; the UI showed GuardianDown, killed by Shank. Both ambient squads then reported clear2, causing the current adapter to activate Archon after onlyonekill. This is a newly exposed cleanup-versus-combat-clear bug; Q/R no-death completion remains proven, but wipe/recovery is not.

Player-only vitality100 had been applied and verified beforecombat, with the same actorowner as the firing receipt. Its old component address was freed/reused afterdeath, so a later rawread does not establish post-kill vitality values. The newly added level publication is being audited separately; causal attribution is pending. T remained on GuardianDown without further input for that audit. Durable firstkill/deathreceipt andscreenshots are `live-t-first-kill-death.json`, `live-t-first-primary-kill.png` and `live-t-guardian-down.png`.

At root's request, used the visible SquareRespawn prompt once: heldSquare2seconds, then waited10seconds. T emitted owned incident469/2952/174 at1789723529.015576 (conn1/frame3547), followed by both streams' C15. A new playable actor appeared at[97.808,-599.174,7.270], with actual first-person corridor view. With no subsequent gameplay inputs the player died again underfire at1789723558.823833. Archon groups had onlystate3 witnesses and theircleanup2 reports did not awardcompletion. This supplies realrespawn evidence, not a repaired encounter or validcompletion. See `live-t-respawn.json/png` in the mission evidence directory.


### U generated-local recovery and assistance audit

U retained the matched pre-Q profile, both LLVM decoders and members mode, adding conditional integer-level publication and the owned death/respawn gate. A valid same-owner/component read immediately before and after the first actual kill proves the artificial limits changed from6500/6500/8500/8500 back to65/65/85/85. This does not establish corrupt native vitality; earned progression resets the assist even without redundant integer-level publication.

Actual deaths and normal Square respawns were retained. The guard prevented death cleanup from advancing the ambient encounter, and surviving actors remained after respawn. Fresh active4→clear2 witnesses after recovery eventually allowed Archon activation following nine real ambient kills. Repeated player-only assistance was bounded to600seconds and exact identity/schema/camera guards; helper failures exited rather than writing across changed identities. Added fixed-limit maintenance with no compounding, then an eight-attempt read-only retry for the exact component-compaction race. A distinct transform-root guard still stopped the helper during relocation; subsequent helpers started only after the stable combat-floor route.

U then killed two real supporting Vandals (owners1710982108 and737903562), giving11kills/11primary/5precision. Death5 occurred after both support clear reports. The guard erased even these completed witnesses: groups6/8 remained state2 with activefalse after normal respawn, while the boss and last support still existed. This exposed a recovery softlock. No completion, rewards, or fake clear events were injected. Root is correcting preservation of already-proven clears; U is negative evidence, not completion proof. The isolated run and all owned helper processes were stopped after receipts. Durable state/events, same-component vitality reads, limit write journals and screenshot are under `progress_logs/restoration-20260917-evidence/live-u-*`.


### V generated-local completion after intentional ordinary death

Fresh V used unchanged pre-Q profile14/light8/XP101941, members mode, server4753f39 (SHA2560d087962ebaacabe35421b8e84a63651325cce8dad2bc69c604c0558e1b8d578), and both logged LLVM decoders. Normal Director selection and actual timed ship/network Square interactions led to nativeDock104 admission. The33generated locals retained all67other initial records/header/order. The boundary relocation reported a post-write verification failure and was not retried; a fresh stable actor read and native scene receipts established admission before the next distinct interior hop.

Both bounded player-only helpers started after the stable combat floor. Nine ambient kills produced Archon and three supports. After support8 actualactive4→clear2, explicitly stopped both helpers, then existing --restore validated originalPID/owner/currentlimits and restored the original65/65/85/85 baseline. Ordinary Vandal Shock Rifle damage caused one death. The new guard retained completed support8 while invalidating only survivinggroups. NormalSquare2seconds respawn created a new actor; the actual measured interior route passed, then new bounded helpers started on that owner. Boss/support4/6 provided fresh active4; actual kills cleared both remaining supports and Riksis.

V completed13kills/13primary/4precision/1death,565combatXP, mission1800 and ownedquest500, endingXP104806/level15. Actual Activity Rewards showed13/4/1 andlevel15, Mission Summary primary13. HoldingTriangle4seconds returned to Orbit15; StartCharacter also showed15. Exact reward identities66d5221ff2f98d0a (Scoutmail) and64bdee71aaa39747 (Calcutta-LR1) moved163→55 and164→103; pending rewards0. The previously observed Q primary1 and stalelevel14 display gaps are now live-resolved.

The helpers were explicitly stopped after Riksis; ownedRPCS3489163 and server15622 stopped after final receipts. Main deferred restoring the prior remote config/RPCN until its newly assigned isolated Warmind objects comparison finishes on this same exclusive endpoint. Durable evidence: `progress_logs/restoration-20260917-evidence/live-v-members-recovery-completion.json`, fixed-limit/restore journals and six screenshots. Scope remains33generatedlocals,67retainedinitialrecords, capture-backed later effects and firstsupportwave only; this is assisted solo partial-clear recovery, not generic checkpoint restoration or unassisted survival.
