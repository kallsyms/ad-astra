# Garden’s Spire implementation review

Reviewed all 361 event records across all 12 video-A chunks, including overlapping observations, plus video B, full controller/sequence package metadata, source bindings, native Iron Line ledger, controller choices and actual audio match/bank evidence. Image annotations remain fallible. Ledger clocks are local to Iron Line; A/B file-zero offsets are not onset or activation deadlines. No evidence files changed.

## Concrete edits

- Tower action now releases seq_d_o1_s08, not the Eye uncertainty line. Wake action releases seq_d_o3_s08. Existing exact capabilities and source schema registration cover both; no shared helper changes.
- Earned wave2/3 demand releases seq_wave_announce2/3 through the durable presentation helper. Existing typed sequence projection preserves marker0, empty arguments and sources db9e22b4:44:94/95 (e002/e030). Named source/health constants clarify existing values.
- Removed seq_music_warbase mask1 injection on primus/claim/refresh. Content is acoustically supported, but activation predicate and mask-to-segment interpretation are unknown. This intentionally leaves a music gap.

## Phase review

### insertion_travel

A chunks 0–3: cinematic briefing, Barrens insertion, Scablands fighting, Rubicon travel. Retain route triggers, insertion 144 and inherited populations; first visibility and loot never become gates.

Evidence: A0:e01–e31; A1:all; A2:all; A3:e05–e28.

Implemented: . Withheld: seq_music_intro, seq_d_o1_s01, seq_d_o1_s02, seq_d_o1_s03.

Unknown content: cinematic VO producer and movie performance. Unknown predicate: startup landing/cinematic ownership; route VO producers versus trigger or proximity. Unknown timing: no synchronization from either recording to native ledger.

### tower

A3:e29–e34 and A4:all: tower approach, defenders, prompt, Ghost scan, search response and alarm remark. Correct wrong Eye line to tower response at the existing accepted tower action. Interaction remains owned and durable; no added scan timer.

Evidence: A3:e29–e34; A4:e17–e25; 3d68033c:5:11 / 80d0bb91 / 80d00a6e.

Implemented: seq_d_o1_s08. Withheld: seq_d_o1_s06, seq_d_o1_s07, seq_d_o1_s09, seq_alarm_mesa, seq_ambient_music.

Unknown content: alarm media identity is shared, ambient music payload. Unknown predicate: terminal proximity VO; tower alarm activation versus narrative continuation. Unknown timing: native scan response release may follow action; no inferred 6-second delay.

### iron_line

A5–6 all events and A7:e03–e22; B420–648. Preserve first fixed actors plus squad quota gates, all three waves, real gate interaction and optional post-gate cohorts. Release wave2/3 announcements durably at their earned demand transitions. Exact co-publication is stronger than camera visibility. No wave1 cue inferred from matching random media. No door-warning producer added from wording.

Evidence: ledger e000/e001/e002; ledger e028/e029/e030; ledger e051–e066; A6:e24–e32; B570–600.

Implemented: seq_wave_announce2, seq_wave_announce3. Withheld: seq_wave_announce1, seq_alarm, seq_d_o2_s01, seq_d_o2_s02, seq_d_o2_s025, seq_d_o2_s03, seq_d_o2_s04, seq_d_o2_s05, seq_d_o2_s06, seq_d_o2_s065, seq_d_o2_s07, seq_d_o2_s08, seq_d_o3_s01.

Unknown content: null/silent narrative slots; o2_s07 has no decoded audio actions; not a replacement for o2_s065. Unknown predicate: alarm start; stop e053 follows quota but producer chain unresolved; o2_s065 e054 precedes accepted gate action e057; gate-action producer is contradicted; o2_s07 e059 follows action but exact native prerequisite unresolved; o3_s01 e066 not proven miniboss release or corridor entry. Unknown timing: no 3.29s/1.73s/6.23s residuals promoted to server delays; wave release does not prove audible onset.

### warbase_bridge_preboss_ascent

A7:e23–e34, A8:all and A9:all. Preserve bridge passage/population, preboss quotas and early recorded ascent without early Eye access. Music refresh/boss/claim injection removed: forced mask1 and predicate unsupported. No music beats become server timers.

Evidence: A7:e23–e34; A8:e05–e37; A9:e03–e24; audio WEM195351545 in A and B; controller-parameters 3d68033c:5:1.

Implemented: remove speculative seq_music_warbase replay. Withheld: seq_music_warbase, seq_music_ascent, seq_d_o3_s02, seq_d_o3_s03, seq_d_o3_s04, seq_d_o3_s05, seq_d_o3_s06, seq_d_o3_s07, warbase spatial announcements.

Unknown content: music mask1/2/4 to segment mapping; bank24byte unresolved. Unknown predicate: bridge/conduit VO proximity versus phase or fight completion; music activation and choice F55:54. Unknown timing: client switch/exit-marker/beat transitions; B acoustic time is independent of A and ledger.

### eye_boss

A9:e25–e33 and A10:all. Move Eye uncertainty VO to accepted wake interaction, after preboss and ascent. Preserve cage/props, immediate inherited boss release, health milestones and current-life boss retirement. Pillar breakup, beam and key disappearance are observed but cannot be accurately reconstructed from generic enabled flags.

Evidence: A9:e25–e33; A10:e03–e34; 3d68033c:5:30 / 80d0bba4 / 80d00a81.

Implemented: seq_d_o3_s08. Withheld: seq_d_o3_s09, seq_d_o3_s10, seq_d_o3_s11, seq_ogreroar_close, seq_wave_announce_drop1, seq_wave_announce_drop2.

Unknown content: exact pillar/cable animation commands. Unknown predicate: charging VO and visual producers; native boss entry after Eye sequence versus current immediate reconstruction. Unknown timing: no measured 50-second boss timer; wake VO native release may await scan state.

### claim_completion_results

A11 all events: prompt, deployment, console changes, mission complete, countdown and fade. Preserve owned claim after current-life boss death, single completion and countdown-driven results. No arena-wide-clear gate. No guessed completion VO despite matching text.

Evidence: A10:e28–e34; A11:e06–e27; 3d68033c:5:34 / 80d00a85; 3d68033c:5:37 / 80d00a88.

Implemented: . Withheld: seq_d_o3_s12, seq_d_o3_s13, seq_d_o3_s14, seq_d_o3_s15.

Unknown content: s12 and s15 share descriptor80d00ac4/eventd9de6a57; image text cannot distinguish producer; results screen not observed beyond fade. Unknown predicate: claim acceptance versus animation completion native producer; final VO producer. Unknown timing: no inferred claim 13-second delay; recovery across lost scene/sequence playback has no native evidence.

## Acoustic evidence and alternatives

Raw match peaks: WEM434121284 SHA256 778e4ee34b4760f0d111596eed68cee5d8a5078bc4807ecc59276e029becbd43 has A support674.795–677.814 (21 landmarks,7 bins), B569.841–572.209 (14,4). Bank80d060cb links event708e0904 to this WEM; descriptor80d00abc and sequence80d00a77 identify seq_d_o2_s065 (MS05_0190_gho). B inventory at570 conceals gameplay but independently shows the subtitle in the targeted observations. This changes the content decision from image-only uncertainty to positive occurrence; it cannot prove clearance versus native sequence/proximity prerequisites. Native e054 is before gate acceptance e057, falsifying production solely by accepted gate action in that capture. Therefore withheld rather than incorrectly moved onto that action.

WEM195351545 SHA256566458fe38b06ff6351384b2fa748a14aada411f61a2126fba5875b6ebe2c6fa: A983.365–1019.008 (35 landmarks,17 bins), B796.677–828.140 (52,18). A also supports WEM32257437 at1034.728–1092.127 and456461211 at1095.959–1099.743. Payload tags80d019e7/e8/e9 and bank80d00ac7 link these to descriptor80d00aaf/event14177eb1, seq_music_warbase 3d68033c:5:1/resource80d00a66/config80d0bb87. This strengthens music identity while exposing the unsupported forced mask and refresh release. Parameter masks1/2/4 reference F55:54; unresolved bank24byte region prevents exact mask-to-segment mapping. Client segment transitions must stay client-owned.

WEM352461209 SHA256417d5bd3beb729871f7624dac60a2df70c4cdba83e38f3fbd7745f18b2a65b22 supports A532.457–537.426 and626.869–628.309. All three gatehouse controllers share sequence80d00aca/component80d00acb/descriptor80d00acc/event8f29e00a/bank81657355, with choices288229705,592913197,352461209 (payload80d00acf/ad1/ad0). Four warbase controllers share it too. Acoustic identity cannot select a wave or imply a new wave1 release. e002/e030 establish wave2/3 release association independently. Alarm descriptor80d00ad5/event6b7be756/bank80d00ad7 is shared by narrative seq_alarm_mesa and gatehouse seq_alarm; no acoustic/controller choice invented.

The synthetic control recovers a known offset within9ms with14 landmarks versus1 for unrelated noise; the initially proposed30-landmark threshold was uncalibrated. Full peaks, support ranges, hashes and available null data are retained in hypotheses.json. Low support or absent match is unknown, not contradiction.

## Causal alternatives, falsifiers and recovery

For route, bridge, conduit and charge VO: phase entry, proximity and sequence continuation remain alternatives. A native controller-state trace with input prerequisites can falsify each. No line was added merely because its wording suits the phase. Multiple delayed actions may belong to one controller; children and decoded durations are retained in the JSON inventory, never flattened into server timers. Null resource narrative slots do not establish missing audio.

For tower/Eye VO, the accepted action is the existing reconstruction-level producer, justified by the unique content and interaction context. Exact native scan completion timing remains unknown. Evidence of a later qualified scan prerequisite would require relocating release without inventing a video-derived delay. For wave cues, authority co-publication establishes release association, not audible onset. Native evidence of an additional quota prerequisite would falsify the chosen demand boundary.

Durable activity cue receipts survive scene epochs, observation restart and checkpoint retry. No refresh creates an extra one-shot. Whether a cold client needs replay/resume after missing playback is unknown; no acknowledgment or recovery protocol is fabricated. Existing population, ownership, gate interactions, boss health gates, completion and results mechanics remain intact. Warbase animation/boss and claim animation timing are inherited reconstruction limitations, explicitly not repaired using measured offsets.

## Verification and controls

node --check succeeded; gofmt applied. Targeted local JS execution used supplied read-only MissionCommon/AuthoredStrikeCommon references to check corrected tower/Eye identity, duplicate interaction suppression and a single wave2 cue across repeated observation restores. No full Go build or real effect-projector run was performed. Proposed coordinator controls in hypotheses.json include stale/wrong-owner events, incomplete wave quotas, fixed-actor proof, repeated restores/retries, random Cabal choice ambiguity, and claim/countdown completion boundaries. No self-grading or evaluator inputs were used.

The exact controller keys, resources, source definitions/configs, auth schema, action descriptors/subtitle IDs, child links, implemented/withheld status, alternatives and falsifiers for all46 package controllers are in hypotheses.json. Every chunk’s event references and limitations are also retained there.
