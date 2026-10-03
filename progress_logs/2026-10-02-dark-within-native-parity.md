# 2026-10-02 — Dark Within native parity

The acceptance boundary is the first HUD objective/waypoint, actual Skywatch
trigger replacement and Ghost interaction, real Gotra combat, results/rewards,
and ordinary Continue to Orbit. Numeric phase/clock/serial equality is not an
acceptance requirement. This run does not investigate the independent ambient
300-tick timer or other missions.

Frozen source is the startup-semantics snapshot `bf2f4d7d760f7f0eaf5acca020b2b3d3426dc8b370d26d48dd8d72dbc1a12273`;
production is unchanged from the accepted preceding delivery fixes. Linux server
SHA256 is `4c968e50a8b5f11ef1bdfab0833bc88d8a2515aaa36e859e5f00e10137e43c04`.
The custom RPCS3 build uses PPU and SPU LLVM. The existing client manifest is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No selector overlay, new client patch, or serving edit is used.

## Trial G: preparation mismatch, no mission admission

A SQLite backup of historical AD was copied through the current normal versioned
migration. Its explicit `appearance.source=titan-light8` qualified for the legacy
demo inventory migration. All 26 prior award receipt JSONs remained unchanged.
The current trial RPCN identity was bound to the existing account; no identity
was imported from a capture. Ordinary screen bounds, brightness4, language-based
subtitles, and visible notices were handled through controller inputs. The same
runtime reached Orbit, but Earth mission icons were inactive, weapon slots were
locked, and Striker displayed the early upgrade tutorial. No talent purchase,
equip action, player-memory write, mission admission, kill, or reward occurred.

The cause is a starting-state mismatch: old `69fe05b` projector selected the
Mars inventory capture from `last_destination=mars`, while the old database
stored no native history/talents and only ten owned items. The replacement
migration deliberately materializes the small tower demo, not destination-picked
inventory. G's Striker has3210XP; historical AD's client had68316XP and an enabled
super. Runtime destination-to-capture inventory selection must not return.

A separate migration completeness observation remains queued: the explicit
normal demo initializer writes native_values and account history/offers, while
the legacy migration omits those fields. Filling those omissions alone would
not recreate the mature historical AD client state.

G was stopped using rpcs3ctl; both owned containers stopped, and server binary,
start script, client configuration/launch script and tools restored to baseline.
The original historical database and stopped, prepared G database are preserved.

## Trial H: explicit earlier client-state fixture

AD's initial resource frame7177 on connection7 precedes its Dark selection7753.
The original projector's declared source is retail July30 frame10848 in
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`. Its67 typed
items/talents exactly match AD7177's corresponding items; AD history70 reflects
the old explicit Mars setting. These are earlier inputs, not H outputs.

An offline fixture operation on a copy of stopped G restores only the16 equipped
items/talents and the exact earlier character history/native values. Normal
owned-item grant/reference helpers rebuild membership. All original ten item
rows and26 award receipts are preserved, as are G's ordinary preferences. There
are39 owned items/39 references, no duplicate equipment buckets and no pending
rewards. The51 source backpack items are intentionally omitted. Existing
identity, level/light and award-derived counters remain authoritative.

Offline preflight checks actual generated equipment/talent output and owned
reference integrity. An independent ELF-descriptor reader confirms generated
selected-character fields5/11/12 match the earlier AD equipment/history/native
values. The normal fresh-demo control confirms that its early talent/history
state is different from AD; this is not a mission admission regression.

H uses the same production binary with no serving changes. Its first server
start failed before login because container STUN aliases were not yet restored;
the aliases were restored before starting the server again. The initial emulator
launch lacked the container Qt plugin path and exited before login. The corrected
custom launch compiles its LLVM caches normally. Native acceptance is pending.

### October 2 — H initial admission failure and shared scene correction

The reconstructed earlier-state fixture passed offline preflight and exposed
colored Earth story/Patrol choices in H, unlike G. Ordinary Dark selection
(`08c295f3cf0b10f4b3a6a406`) reached primary admission, then returned to Orbit with
anteater before the first playable HUD. No route, assist, interaction or combat
ran. Primary context 37 failed with `phase scene has no retained lifetime` at
03:13:59.148 UTC October 3; the subsequent secondary `story event lacks admission`
followed primary closure.

The decoded primary prefix establishes an Initial lifetime with phase index −1
and null phase hash, followed by requested Steppes 56. Frame 343/context 37 first
commits Current 56 and clears Requested. No manager Ready/Started preceded it.
The common admission constructor generates this null-phase lifetime without
retaining a selected mission lifetime in `MissionAuthority`. The new shared
phase-scene publisher had incorrectly made that later state a prerequisite for
initial scene delivery.

The correction separates phase-notice eligibility from scene delivery. It emits
a phase incident only when retained typed authority selects a phase, while the
whole scene write still consumes the Current occurrence. Thus initial scenes
load without invented Ready or phase state, duplicate Current does not reset the
scene, and later distinct scenes can publish the selected phase normally.
Tests first reproduced the fatal error for Dark, Restoration and Warmind, then
passed after the correction. They decode the initial lifetime, inject a failed
real writer and retry identical rows, inspect receipt/duplicate behavior, and
exercise the normal player-ready projection followed by a later authored Current.
The first test iteration accidentally reused Restoration's current phase map as
a new scene; it was corrected to that mission's next private authored slice.
Existing Guardian replacement/purge cases remain unchanged and pass.

Focused checks passed in 1.045 s, full BAP in 14.142 s and focused race in 7.048 s.
Source manifest `557ea482c82ad17d601528c998157b70891b22ad4e64ce80782dbf8e28d41cc6`
contains the same 1,280 files as H; only the shared phase-scene producer and its
behavior test differ. H's owned emulator/server were stopped, full trace and DB
preserved, and all four baseline files restored with verified hashes. The accepted
starting fixture remains unchanged for the targeted retry.

### October 2 — I opening HUD pass, omitted Lunar phase triggers

I used corrected source `557ea482…`, server binary
`864b9d8bcca37a8b6c9b28ab67b974813c80e5d5f2bfd603bdc2ea72f1134b58`,
with the unchanged explicit fixture and no overlay. A stale X99 lock prevented
initial display startup before login. After proving no Xvfb process, the owned
container's stale lock/socket were removed, Xvfb/xdpyinfo verified and the custom
emulator started. This sequence is consolidated in the owned launch preflight
artifact; its inspect mode was checked against live I. The first preflight-less
attempts made no game or DB inputs.

I passed initial admission and displayed **HEAD TO SKYWATCH**, its description
and waypoint in the Steppes before movement or assistance. Frame333/context54
publishes Phase3 and waypoint map8 / target `ff4a0c1a:44:16`. The opening
presentation works with Phase3; no numeric-phase compatibility fix is needed.
The first combined audit expected an unrelated ambient timer absent from this
prefix; the objective-only audit correctly separates that scope.

Measured travel reached Lunar64. The fourth hop's post-write guard detected a
changed physics owner; fresh inspection found the intended pose exactly and a
playable actor in Current64. The write was not repeated. Its ordinary forward
input then ran, followed by the remaining door hop. Door movement included
forward1s/right0.6s and a later bounded back/forward check. No arrival2665 signal
appeared; the HUD retained HEAD TO SKYWATCH, and no second objective was emitted.
No Ghost interaction, kill, reward, super or vitality write occurred.

The actual Lunar publication at frame965 reset objective triggers13/14 without
explicit authority (two bits). Retail46221 and successful AD8228 initialize both
enabled with signed time-like fields428/0. Their later14 records at46419/8336 keep
enabled and change the signed field to2140. The existing codec names it
ActivationTick; no additional native semantic claim is made here. The authored
catalog identifies these as **local** map8 placements in registryff4a0c1a,
resource group0, not resident globals. Existing Lunar annotations covered
encounter registry41d61614 but omitted these two named phase placements.

The bounded correction adds only the named o1a/o1c player triggers to the
existing first-entry scene annotation policy. Shared command application supplies
live timing; retained authority prevents refresh/re-entry from restoring earlier
enabled state. Focused coverage decodes the actual fresh Lunar C15 response and
verifies later disabled/tick state survives refresh and actual departure/re-entry.
I's emulator/server were stopped and baseline restored. The accepted fixture
remains unchanged for the next targeted native check.

### October 2 — J functional pass, death/respawn and ordinary Orbit return

J ran the accepted fixed source manifest `49e17b0e…` / production binary
`33c5400a…`, unchanged explicit mature fixture, custom RPCS3 LLVM both and no
selector overlay. Consolidated owned preflight started the emulator without
repeating display/Qt setup failures. First HUD again showed HEAD TO SKYWATCH
and its waypoint. Actual initial Lunar frame747 published both enabled local
phase triggers. Ordinary movement produced arrival13, and frame884/context127
retired objective0 and enabled objective3/door waypoint: UNLOCK THE GATE.
The first audit mistakenly guessed objective index1; catalog resolution corrected
the one-off audit to index3, without a serving change.

The fourth measured route hop wrote successfully before the physics owner
changed. Fresh inspection found the exact intended pose/current64; that write
was not repeated. Only its remaining ordinary movement and subsequent measured
hop resumed. Actual Square Ghost interaction reached enter_hive. First-room
trigger47 spawned active Thrall. A one-time100× vitality-limit scaling did not
prevent damage/death. Ordinary R2 melee killed one Thrall (frame2073), then real
death frame2111 interrupted movement. Both stair attempts stopped before writing
on unsettled/dead actor guards. The saved state retained enter_hive/Ghost with
one kill/one death and no false completion.

Ordinary Square respawn frame4132 established a new actor with baseline vitality
limits. Bounded combined100×/damage refresh adopted only that validated owner.
The measured stair hop plus ordinary input then produced real14 and phasecombat.
The existing Gotra helper found the live boss, performed guarded player-only
relocation and pressed real L2+R2 using the naturally charged super (no refill).
Frame5038 carried owned kill121c88e5 with tags402/2620; the normal bridge recorded
encounterdark_wizard. The super also killed two incidental enemies. Mission-end
countdown appeared; no NPC, sensor, counter or progression edits were used.
The vitality helper was explicitly stopped at the mission-end boundary.

Settled results showed four kills, zero precision, one death and two items.
The standard results helper inspected summary/advancement and held Triangle4s.
The client returned normally to populated Orbit. Final DB is postgame with
results-countdown seen, all commands drained, mission-complete receipt and zero
pending rewards. Server confirms both rewards delivered afterresults. TotalXP
was3755 (15+200+20+20 combat,3500 mission). Original/reconstructed AD retained
level40 despite XPslot3 `[11930,33380,41999]`; actual first award reconciled to
level14 and final3755XP yielded15. This inherited inconsistency is documented,
not corrected mid-run or misrepresented as exact historical profile equivalence.

Both owned containers were stopped and four baseline files/hash identities
restored. Durable compact proof, state/receipt excerpts, controls, screenshots,
fixture/preflight sources, route/assist journals and remaining audit handoff:
`captures/rpcs3/analysis/20261002-native-dark-j/proof.json` and its README.
No subsequent mission was started. September27 already reported family29
mismatches; the missed issue was failure to classify absent required enable
as behavior-critical and exercise its actual gate, not proof of native-default
equivalence. Remaining mission audits must inspect those explicit state/ownership
obligations before another expensive native loop.

## October 3 evidence correction — character level source

Review identified a narrative mix-up in the J package: native progression slot3
is display XP, while slot5 is CharacterLevel XP. Historical/reconstructed slot5
was `[101696,33380,41999]`, final J `[105451,37135,45754]`. The inherited persisted
level40 contradicted slot5's level14; the first earned XP reconciled that scalar.
The3755XP total and finallevel15 remain unchanged. Updated the durable README and
final-state explanatory note, then rebound all33 artifact hashes in proof
`captures/rpcs3/analysis/20261002-native-dark-j/proof.json`, SHA256
`263a661d8e055400a2f4bf005e679d81258527d8bfa06a448e0f74fbf636a72b`.
This is a documentation correction only, with no gameplay or production change.
