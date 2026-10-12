# Dreadnaught native trial lane, 2026-10-09

## Independent fourth session

The fourth strike worker took exclusive Sunless Cell and Shield Brothers source
ownership from the Venus worker. Dynamic acceptance targets are ordinary Director
nodes 288 (Sunless Cell level 36) and 291 (Shield Brothers level 36); aliases,
level 40 selections and quest variants require static behavior checks. The
coordinator retains shared registration and the Venus worker retains common
carry and managed-object retirement code.

The new epyc2 trial uses its own profile, tools, auth database, game database,
RPCN identity and network. It uses the existing custom AMD RPCS3 runtime image,
read-only game/firmware/executable mounts, LLVM for PPU and SPU, UID 1000 and
renderD128 only. Both existing Earth containers and llama-server remain outside
this lane. Durable setup provenance is
`captures/ps3/analysis/20261009-dreadnaught-trials/host-setup.json`; exact source
hashes are in the adjacent `setup-source-manifest.json`. The accepted ELF is
covered by
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Native signed SignOn verified the independently owned RPCN identity before an
atomic binding to an independently backed-up unlocked Titan level 40/Light 300
fixture. Missing incomplete Director quest items 39066 and 39060 were granted
through Store.GrantItem and Store.ApplyQuestProgress, with all-zero objective
values. This account preparation is not earned gameplay progression. SQLite
integrity and foreign keys passed after preparation. The setup evidence records
two corrected disposable-fixture/mountpoint mistakes; neither establishes a
production gameplay defect.

Focused remote Sunless/Shield/Dreadnaught tests passed against the frozen setup
source. Initial simultaneous-session samples showed roughly eight CPU cores per
client, 30 FPS in the new orbit, and 30–33 FPS reported by Earth. The first Sunless
world rendered around 21–22 FPS. These samples do not establish sustained dual
boss-combat performance.

## First ordinary Sunless Cell launch

The actual level 36 Sunless Cell Director card was selected. The native client
played the activity introduction and loaded Mausoleum (Current 152). Persistent
instance `sunless-cell-8c57e1bd542f5a05a91e98258af553f5` reached approach phase,
scene epoch 1, revision 4. Selection bytes were `08dbd0b590091087ba8ba80f`.
No encounter, checkpoint, completion, reward or return-to-orbit pass is claimed
at this boundary.

The first Luna fast/low visual decision followed a Level Up tutorial and opened
the character screen despite the route prohibiting menus. The playable-camera
guard stopped immediately. The supervisor closed that screen, clarified the
route to ignore the tutorial, and resumed the same controller conversation;
RPCS3 was not restarted. Bounded player vitality assistance uses the owned
component guard, fixed 100x limits and measured player damage-pool refresh,
with a new write journal for each 600-second window. No enemy or mission state
was modified at this starting boundary.

A real Select/Nav Mode input later showed the correct native objective,
“FIND THE DARKBLADE — Follow the Darkblade’s signal through the Hive prison,”
and the Mausoleum area label. Earlier objective absence was HUD visibility,
not a demonstrated projection defect. The same Luna conversation was resumed
with read-only navigation telemetry after the initial visual survey repeatedly
met raised walkways/walls. This telemetry uses ordinary bounded controller
pulses for heading changes.

The durable destination map export joins player-spawn group ad197109 in
Mausoleum map 19 (table 8129e803, spawn table 8129e81a) near
(208.428,146.365,14.859) and Founts map 0 near (270,151,10.379). The supervisor
used one guarded same-bubble relocation to the Mausoleum spawn candidate,
retaining the native activity, Current 152 and original player lifetime. The
standard route helper passed its selector, traffic, executable, posture,
physics ownership and write verification guards, preserving a write receipt.
A later read showed stationary owned physics and the screenshot showed a
visible corridor with descending steps. This established a candidate approach,
not a Founts transition or any encounter credit; actual corridor movement is
still required.

Actual corridor walking crossed Mausoleum→Founts at measured
(259.63,149.68,10.01). The client displayed THE FOUNTS / DARKNESS ZONE and both
primary/world streams changed Current152→0 at 1791514237.20. The game snapshot
entered Founts, scene epoch2, with incomplete optional squads and zero earned
combat kills. Compact milestones are retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial1.json`.

The next same-bubble Founts spawn candidate from group66b48d5a failed its
post-write settling check. The requested (350.773,246.067,10.836) corrected
natively to floor Z10.5696. PINE returned; the journal remained unverified and
was never retried. The durable receipt is
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-spawn-unverified.json`.
A later independent read confirmed stationary owned physics and unchanged
player/PID at the corrected location; the screenshot showed an open uphill
corridor. The lane continues with ordinary movement from that observed landing.
This is not a successful guarded-route replay, and no source/guard change was
made to accommodate it.

Founts→Asylum admission was then proved by ordinary uphill movement: native
THE ASYLUM / DARKNESS ZONE at (418.04,314.84,27.28) and primary Current136 at
1791514610.73. Persistent phase became runes, scene epoch3. Both rune controllers
bound live at generation1/interaction revision1, inactive/unaccepted. A nearby
Asylum default player-spawn probe also failed Z settling: 31.395 corrected to
31.0345. No retry occurred; its separate durable receipt is
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-spawn-unverified.json`.
The native arena approach remained physically reachable by ordinary movement;
its platform rail required a jump or side descent, and the first driver stopped
prematurely while still far from a rune. Route wording now scopes a missing
prompt stop to actual object reach.

A subsequent authored main-arena player-spawn group1d29a6a6 at
(430.521,460.161,23.671) passed the complete standard guarded route. Native
adjacent Hive units were visible in the screenshot. The reusable approach is
`tools/input_examples/routes/sunless_asylum_main_approach.json`; it stops at the
arena and makes no interaction/defeat claim. Striker super refill is guarded,
bounded to600 seconds and journaled. Separate l2/r2 driver presses did not cast;
the route now names the simultaneous `super` alias. Real rune acknowledgements
and earned combat remain pending at this boundary.

The actual main-arena combat then showed a level36 Acolyte, successful
simultaneous Striker super and orb-generation HUD. Persistent stats at
revision1115 recorded three earned kills, zero deaths and zero rune ACKs.
No enemy health or mission sensor was changed for these kills.

The lower west-platform attempt caused a real death at client combat frame5468
(1791515685.060), after four earned kills. The visual driver and Striker helper
stopped on the ended camera lifetime. The server published an actual hard-wipe
40-tick/four-second countdown, reset the Asylum, and returned the native player
at (416.347,311.833,26.567) with owner1056669697 instead of1039892481. Camera4,
new physics ownership, real jump input and bounded forward input were observed;
the latter moved (416.260,311.763,26.568)→(418.414,313.702,26.989). Scene epoch
increased3→4, interrupted cleared, and both Rune ACKs remained unaccepted. This
accepts the in-instance solo Asylum retry, not Director persistence or a fireteam
wipe. Trimmed combat/countdown/lifecycle frames are durable in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-retry-frames.json`.

A replay of the known main-arena approach passed with the new lifetime. Fresh
bounded vitality/Striker journals were created only after ownership validation.
Another short ordinary west jump returned to the lower floor. The driver was
instructed to stop before repeating the fatal route; the lane next inspects an
independently authored north-side player-spawn candidate. No Rune or mission
progress was injected. The copied subclass talent state already contains the
jump ability selection; the Level Up ribbon alone is not evidence it is absent.

The north-side authored spawn (431.052,502.158,26.854) passed guarded settling
but was enclosed by the sealed-exit geometry; no Rune route was accepted. The
southern central-platform survey reached measured floor poses near
(429.78,439.45,19.04), (429.08,418.99,19.11), (435.98,419.14,19.10), then an
obstructed curved edge near(438.36,429.19,19.07). Nav Mode natively showed
UNSEAL THE DOORS: remove the rune batteries via transmat, with both markers.
A separate-SSH two-Cross/forward action batch caused a second actual death.
Native retry returned a new owner117145617 and scene epoch5, preserving four
kills and zero Rune ACKs. Its raw combat/reset frames are retained separately
as `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-retry2-frames.json`.
These failed lower approaches are not accepted routes and were not repeated.

A stationary input calibration at the verified entry floor compared one Cross
press with two presses in one standard ctl script. The single jump rose about
1.4m; the local two-press sequence rose about6.8m and safely landed with the same
owner. This proves installed Lift. The visual driver's separate SSH/docker
calls do not preserve that short airborne inter-press interval. Root authorized
and reviewed an explicit `--lift-jump`/`press lift_jump` preset using the existing
ctl replay in one remote process, total duration0.36..4sec. Ordinary Cross stays
unchanged. Completed/unverified receipts retain the script and hash; no failed
input is automatically retried. Nine focused remote/navigation/preset tests
passed. The actual stationary preset rose about6.4m and safely landed, recorded
in `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-lift-control.json`.
This calibrates input only; traversal and Rune acceptance remain unproved.

At root's direction, the lane stopped further lower-edge route exploration and
handed exact placements/spawns/failed poses to the offline `strike_safe_landings`
worker. It is tracing Rune-platform support geometry before another hop; this
lane retains sole native controller ownership. Sunless/Shield global checksum
constants were also compared with their exported catalog provenance:
b8780178/3608a83b and2e6a6c60/3608a83b respectively, matching exactly. The live
server binary was not changed by that audit.

The paused trial returned to Orbit through the native inactivity watchdog while
static landing geometry was being derived. The explicit Still There? screenshot
is retained in the ignored run directory; this is not mission completion. All
controllers and bounded assists were already stopped. Next-encounter interaction
and nonlethal vitality contracts were prepared independently in
`captures/ps3/analysis/20261009-dreadnaught-trials/dreadnaught-next-encounter-contracts.json`.
The existing helper accepts exact named body contracts for Darkblade, both
Brothers and the Goliath, but no enemy vitality write has been made. Raw positive
preconditioning must be followed by actual attacks through native phase/death
gates. Sunless helmet phase2 is reconstructed near15%, not a50% threshold.

Second ordinary288 launch created instance ffbb3878d83e87d587b71f42ee0d43fe.
The known Mausoleum landing passed; its east-facing version avoided the preserved
west view. Real movement crossed primary3/world4 to Founts at frames9461/9464.
A new approach based on the independent previously grounded Founts pose
(350.7678,246.0676,10.5696) passed unchanged guards, without upgrading or retrying
the original failed authored-Z receipt. Actual uphill movement crossed Asylum
at frame9785. Main spawn passed. Real simultaneous L2+R2 super/attacks earned
five kills before the collision probe.

The static outer Rune collision candidate initially rejected before any write
because combat flinch changed the camera. After attacks, its one actual write
returned but failed unchanged settling: XY moved about1m, while native Z19.586
matched the decoded support. The unverified receipt remains
`sunless-west-outer-unverified.json`. Neutral pad observations then showed the
player being carried around the rotating ring at about1.4m/s with constant
Z19.587. This is collision qualification, not a successful guarded landing or
Rune interaction. A bounded Luna Lift used the wrong south-facing heading from
(372.20,447.62) rather than aiming northwest toward the console; it caused a
real death and normal retry, new owner771457025, sceneEpoch4, kills5/deaths1.
No repeat jump was attempted. The separate base/mesh collision analysis continues
for an actual near-console floor. Compact native qualification is retained in
`sunless-rotating-support-native.json`.


### Founts opening gate and lifecycle correction

Auditing the zero-kill opening crossing exposed the initial adapter's
unconditionally open Founts door. Retail Taken King guides require clearing the
Hallowed Wizards before Asylum. The authored normal controllers are
62f33e56:1:22/23/28, candidate definitions81276432/33/38 and distinct
left/right/anchor AI policies. The new explicit reconstruction admits all three
Wizard cohorts (desired category counts1+1/1/1, candidate tier0) and requires
current matching-generation positive-quota exhaustion before opening
92fe2532:22:0. No incidental trash-clear requirement was added. Definitions and
policy rows are authored; chosen counts, tier and gate membership remain finite
reconstruction. Exact source hashes, bindings, guide URLs and limits are in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-gate.json`.

The constructor now closes the gate. Incomplete re-entry/retry retires/rearms
the opening and rejects stale cohort evidence; an earned opening is restored
without downgrading later runes/travel. Adjacent lifecycle guards now require
current scene/observation epochs for scene arrival and interrupted+same scene+
next scene epoch for actual checkpoint retries. The shared retry event carries
no observation epoch, so none was required. Founts ordinary owned respawn
resumes observations, without inventing a new hard-wipe checkpoint. Focused
local game/BAP Sunless/Shield/Dreadnaught and scene tests passed.

While source research/tests ran, the trial2 inactivity watchdog returned to
Orbit. Fresh playable-camera discovery failed before any central-pedestal
write; screenshot showed STILL THERE? and the native inactivity explanation.
The persisted mission remains runes/Asylum, epoch4, kills5/deaths1, zeroRuneACKs
and completed=false. Compact boundary is
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial2-idle-orbit.json`.
The first two runs are assisted/incomplete traversal research. A new coherent
source snapshot is being built for the corrected ordinary trial.


### Third trial: Founts geometry, ordinary respawn, source review fixes

Fresh Sunless288 level36 instance678d1d7fa25fc4deee9b396a2081ec7a uses frozen
servercfeccea/source manifest4b3c9120. Actual eastward movement crossed Founts;
all three required Wizard controllers remained admitted generation2/uncleared.
The native entry showed Respawning Restricted. A bounded return walk from the
previous measured uphill approach fell into a gap, real Misadventure (kills0,
deaths1). Square countdown/prompts completed and actual Square restored the player
at(276.515625,146.356842,10.022045); interrupted cleared and observationEpoch
advanced0→1, sceneEpoch2 retained. This is ordinary respawn proof, not hard-wipe
acceptance and not mission completion.

Offline geometry exact-ID-joined tower_door_device to authored origin281.379456,
232.328247,9.878325. Current0 authored player spawns294.199738/230.775925/9.996222
and234.342621/222.700455/5.060890 passed unchanged guards and settling. The first
is east/outside the correct closed exit; real movement reached283.88/235.67/9.89
and stopped at its wall. The second is lower than the flying Wizards, with real
walking to228.94/216.24/4.25 beneath architecture. Read-only roster verified the
four admitted Wizard entities at left191..193/255/Z10, right229.81/208.22/Z10,
anchor275.46/235.05/Z12.36; these are not safe player landing claims. A distinct
upper south approach268.627411/180.709732/10.025738 also passed. Visual fight is
pending; no Wizard quota or door-opening credit is claimed from these hops.
Player health/shield100x refresh and Striker refill revalidated after respawn;
reserve ammunition maintenance subsequently enabled within observed capacities.
Actual reloads/attacks remain controller actions. Assists stop on ownership loss.

Static review corrected checkpoint keys cell→crypts, tank→hold and brothers→
narthex, and added real adapter→policy→generated-scene lifecycle checks. Shared
resolver review now forces fixed actor terminal incidents to require a native
bound nonretired matching-generation zero; scoped Dreadnaught tests use resolved
metadata and actual sense/terminal producers through full production scripts.
Shield scene arrival/retry now rejects stale epochs/interrupted arrival and
requires actual interrupted+same-scene+next-epoch checkpoint handshake.

Sword quest late-quota ordering also required projection correction: finish
seals finite already-terminal-killed eligible facts, retains only those existing
positive demand generations without restart, accepts their matching native quota
then retires. It never admits new late kills or lets quota substitute for a kill.
Production projection→squadPopulationData→script regression covers this path.
Local focused game/BAP tests pass; exact remote snapshot for these newer source
changes is still pending. The live native server is unchanged.

Exact newer1221-file source snapshot subsequently passed bounded6-core epyc2
focusedgame(.652s)/BAP(1.244s) tests and builtserver45736e8a7592b8e7e04a4876a169b0104887fff9714bf32feea4a9f7e6370ecf.
Manifest02af57703452e01cdd6cc0905be16a4732380a1c5a2a1683a63b594f77122779;
archiveb8230d252487ae5115194db1434220a146b929eab160e62cd6f41fee8b0a45df.
Tracked dreadnaught-lifecycle-build/source-manifest retain exactprovenance.
This isolated binary is NOT yet deployed; trial3 frozenruntime remainscfeccea.

The third trial subsequently qualified authored west-room spawn165.257278/237.545837/4.740487, exposing two actual Wizards across a wide visible staircase. Real controller ascent measured185.93/253.07/7.01; that pose independently passed unchanged Current0 relocation/settling guards after respawn. Actual Cross plus L2+R2 produced a visible blue Striker cast and one native incidental kill; all three Wizard cohorts remained uncleared. The combined health helper twice stopped before writing when poison changed observed limits; journals remain preserved and no guard was weakened. Actual combat deaths advanced observation epochs and replaced player owners while sceneEpoch2 persisted. A black rendered view after ordinary respawn responded to Start with real CharacterUI (Light300), and Circle restored the world. Camera/owned physics, actual bounded movement, state/traffic and changing UI establish recovery rather than FPS alone. Existing separate health maintenance and damage refresh were then enabled after fresh owned-layout validation; they retain their original checks. No Founts hard-wipe policy or Wizard-clear acceptance follows from these findings.


### Trial3 archived; combined identity/respawn source boundary

Trial3 ended as incomplete research with2nativekills/5deaths, Current0/founts,
sceneEpoch2/observationEpoch5. Actual ordinary stair ascent established a grounded
upper passage194.144257/255.105087/10.094440; two independent guarded relocations
passed and the checked-in route now skips rediscovery. Actual Thunderlord fire
dealt792damage, then ordinary close movement/Cross0.3/L2+R2.3 killed the remaining
left Wizard. Its roster became0 and exact fresh C06 quota was consumed[1,1], but
the gate did not open. Five owned ordinary respawns had erased the script's
generation observation; later native reports omitted generation. The first
native generation2 came0.435seconds AFTER Core Current0, so an earlier claim
that this preceded Current was corrected. Exact697B/106B request bodies, source
frame times and persisted uncleared state are retained in the sparse-generation
native artifact. No quota/generation was injected to repair the live run.

The narrow combined vitality helper now discards complete prewrite observations
on a known baseline↔own fixed100x limit transition and reacquires the same bound
OwnedComponentProbe at most4times. Unknown pairs/owner/lifetime changes and every
possibly applied write failure still stop it.55focused helper tests passed. The
exact deployed script650189d258a0565a01bb53117e55b79f6e77482f286134de04fa3b076984011a
ran600seconds normally: one guarded boost→baseline reacquisition,10actual
super-camera suspensions, no failure. Compact native proof is in
captures/ps3/analysis/20261009-dreadnaught-trials/vitality-known-limit-native.json.
Prior failed combined/separate helper receipts remain preserved, not retried.

Independent native AI→C12 tracing corrected owned fixedboss and SwordWarden
bindings to initializer+10 instead of+14. All-tier raw fixture regressions now
check the identities, exact fixedactor MemberNameHash and wrong-role/member
rejection. The old Warden identity artifact preserves former values under
initializer_14_role_hash. Static next-encounter contracts also corrected reversed
Shield melee/mortar labels: mortar81276bca/damage81276be0,
melee81276bcb/damage81276bf7. No enemy-health write had occurred.

These changes are newer than both livecfeccea and isolated45736. Owned source
was frozen for the coordinator's combined remote snapshot. The local focused
attempt compiled source/tests, then linker failed errno28(No space left on
device); it provides no behavioral pass. Required tests are assigned to the exact
remote snapshot owner. Only own RPCS3PID22 and named Dreadnaught containers were
stopped; DB copied through SQLitebackup and owntraces archived under
/home/nickgregory/d1-dreadnaught-20261009/server/research-trial3-20261009.
Earth/llama-server/sharedimmutable runtime remained untouched.

The combined regression subsequently caught an overbroad shared coalesced
retirement predicate: an ordinary terminal plus intermediate live vitality must
still reject retiredzero. The reviewer narrowed this to the independently proven
special native terminal producer and its explicit typedcoalescedDeathWitness.
Owned Dreadbrother tests were restored to reject ordinaryterminal→retiredzero
even afterbody7, then accept matchingnonretiredzero. No specialproducer flag is
synthesized by that test. Updatedsource is frozen for the refreshed exactcheck.

The bounded reviewer Wizard query independently joined both all-tier templates
81284a55→81284de7 and81284a58→81284e19. Unchanged enemyvitality.damage_contract
passes fourpools/body0, two writable positivebody offsets1200/1284; otherpools
remain untouched. Four verifiedresources copied only to ownruntime read-only
resource directory. founts-wizard-damage-contracts.json preserves exactsource
hashes/placements/layout evidence. No live enemywrite has yet occurred.


### Fourth ordinary trial: combined validated source deployed

Coordinator exact combined1711-file source manifest
7822ac3d3450965d09485ddc0e97dc951cb2ac57eb84a11dabca8ad08bbf3384 passed
fullBAP33.677s/game14.610s/investment.190s/DB9.561s(-count=1), then builtserver
10c4a31136cc819707c13cac4a87a6668184a9be3c36cbfeb982203524d12354.
Both source manifest and binary hashes independently verified before and after
copy into the stopped own epyc2 session. Oldcfeccea backed up under its hash; no
sharedruntime replaced. The snapshot includes Dreadidentities/checkpointlifecycle/
Swordproducer/sparsegeneration/specialterminal fixes, excludes carrydraft work.
Fresh trial4 baseline clone uses SQLitebackup/FKONbeforetransaction/FKcheck0,
0sessions/instances. Runtime/ELF hashes unchanged and LLVMboth verified.

DefaultGameID startup failed before gameplay because this mounted patchedgame
has no EBOOT.BIN. Standardctl stopped ownedPID65, and its exactly identified
fataldialog child75 was stopped only inside owncontainer. Explicit existing
patchedELF path booted newPID143; title input passed, externalemail popup was
declined withCircle. Character loading then advanced normally. New trace mirror
session29194 writes owntrial4trace. Native mission acceptance remains pending;
provenance is captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial4-provenance.json.


### Trial4 earned right Wizard clear and admission boundary

Frozen10c4 ordinary288 reached Founts Current0, then reused the guarded known
upper passage and authored lower-room floor. Right cohort23 had a real Hallowed
Wizard, full owner2113634437/entity81284a58. The validated four-pool body helper
made one strictly positive.01 precondition, preserved the other pools, then
actual L1+R1 Thunderlord fire from the lower floor with aim-height3 killed it.
The native terminal and fresh C06 correspond to one persisted kill, no deaths,
right consumed[1]/completedGeneration2. Aim stopped on ordinary enemy retirement;
its ownership failure receipt remains preserved and was not retried. Compact
raw terminal/sense frames and the positive body journal hash are retained in
sunless-trial4-right-wizard-earned.json. No tower opening or full pass follows.

Left22 and anchor28 remained empty with positive generation2 demand. Exact
published S05, native received authority, runtime quotas and reservations were
read independently. Correct static-resource resolution through the native signed
handle-table arithmetic and32-bit wrap found loaded bubble0, expected definitions
81276432/33/38, placement arrays and tier0 member headers for allthree. Early
ignored reader experiments rejected incomplete generic pointer arithmetic, made
no writes and are not evidence of missing definitions. The final read-only
survey is sunless-trial4-candidate-native.json; no allocator branch was observed.
Qd1TraceAdd returnedE03 before arming: custom add_d1_tracepoint delegates to
ppu_breakpoint, which explicitly rejects PPU LLVM. The probe resumed the target;
subsequent purposeful pad changed real pose. No interpreter or emulator change.

During further RE the native inactivity watchdog returned this incomplete run
to Orbit. Screenshot explicitly reports inactivity; final persisted state remains
founts, completedfalse, kills1/deaths0, two required cohorts uncleared. All bounded
player assists ended normally; no driver active. The coordinator authorized a
quick fresh LLVM admission comparison before any interior hop, with a guarded
real-movement controller during read-only intervals. An ignored helper now binds
PID/starttime, full player/physics owner, fresh selector/Current/traffic and one
known floor, verifies meaningful bounded alternating movement, journals results,
and clears/relinquishes pad on stop/failure. It must stop before route/aim/Luna.

### 09:00 UTC allocation diagnostic and LLVM restart

A scoped PPU static interpreter continuation traced the opening allocation block without editing client or mission state. Left Wizard's positive native demand produces two concrete candidates but gets no shared allocation allowance. The initial Thrall cohort receives that allowance with roster2/demand4 and is rejected by1651e4's actor occupancy test for dynamic reference22fbc075; no squad-count predicate was identified. Raw scalar disassembly qualifies a misleading optimized decompile of the indirect-output budget reset. Exact native branch/candidate receipts, limits and config restoration are in captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-allocation-starvation-native.json. This identifies a scheduling blocker, not a completed encounter or justification to reduce demand.

All tracepoints were removed and the owned interpreter process was stopped. Original config bytes SHA ba0f7a6f5aa485a38613c15ccdc460da1b49aa83dcf129c8ace6cc9c130a6913 were restored, independently verifying PPU and SPU LLVM. A fresh own SQLite baseline was backed up/restored through the API with FK validation; frozen server10c4a311 is unchanged. Fresh LLVM PID52659/start920110443 selected ordinary Sunless288 through the Director for a real opening Thrall kill comparison.

The supervised movement keeper produced real bounded movement but did not prevent the native Still There inactivity return to Orbit. The durable sunless-re-movement-native.json now retains that negative qualification; it is not an accepted AFK prevention method.

### Trial6 earned Founts gate

Fresh LLVM trial6 initially had opening Thrall roster1/demand4, leftWizard0/right1/anchor0. A guarded authored west row608 landing and ordinary movement into the lower-room approach restored initialThrall4/left2/right1/anchor1 with the same authority generation2 and unchanged demand. Exact before/after ownership, native authority, and movement limits are in captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-wizard-admission-restored.json. This proves ordinary spatial movement and restored allocation; exact occupancy recipients/release causality remains qualified. No population-policy patch or reduced quota was made.

Actual primary/heavy attacks killed both left Wizards, right Wizard, and anchor Wizard. Each body was positively preconditioned to0.01 using its independently validated entity/damage contract and exact live owner; other pools stayed unchanged. Player100x health/refresh, reserve-ammunition refill, guarded known-floor travel and camera aim were enabled. The server recorded4kills/0deaths and all three cohort clears at matching generation2, opening the Founts gate. Four native C12combat events, persisted state, assistance details and actual ordinary gate crossing (266.318/227.432/Z9.885→287.638/231.334/Z9.895) are retained in captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-founts-gate-earned.json. Target-lifecycle guard failures after actual kills were preserved; no uncertain writes were retried. This is gate acceptance only; run continues toward actual rune ACKs and later encounters.

### Trial 6: Rune ACKs and first defense wave

On the frozen `10c4a31136cc819707c13cac4a87a6668184a9be3c36cbfeb982203524d12354` server, both static-render-qualified central pedestal candidates passed unchanged Current136 identity/physics/settling guards. Actual held Square interaction accepted each live generation1/revision1 Rune device; persisted `runes.rune_left` and `runes.rune_right` became true and defense began. Geographical west/east labels are retained separately from authored controller names. Compact evidence: `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-rune-interactions-native.json`.

The first defense wave then completed through actual Striker supers and gunfire: `sq_terrace_left` and `sq_terrace_right` each reported matching generation2 consumed `[4]`, and the server admitted wave2. Native stats were14 kills/0 deaths. The last Acolyte's guarded camera helper stopped on actual target retirement; its failed receipt and write journal remain in the ignored trial directory. Player health100x refresh, bounded Striker super refill and owned weapon reserve assistance were enabled; these encounters did not use enemy-health preconditioning. Full strike completion, later defense cohorts, boss, rewards/results and orbit remain pending.

The read-only inactivity probe also observed actual useful Square reload, stick movement and super input. Digital/analog/combined native timestamps advanced from2945752/2942969/2942969 to3023936/3022969/3022969, and all three feedback flags were true. The explicit input-clocks-only mode leaves current age/deadline unknown under the legitimate uncached clock path. After18 accepted rows the strict ready-clock race guard stopped the probe (`before1`, `after0`); the failure receipt is preserved. This proves input feedback, not a duration of inactivity prevention.

Defense wave2 also earned matching generation2 consumed `[1,3]` on both suppressor groups; stats22/0 and wave3 admitted. A Phalanx repeatedly knocked the player away, so its independently verified four-pool component was preconditioned to strictly positive body0.01, then actual leg gunfire killed it. The last right Acolyte received the same positive body-only assist followed by actual fire. Other pools were unchanged. An intended write to an already killed left Acolyte was rejected during initial lifetime lookup before any write; the subsequent aim command also rejected before writing. Both failures are preserved, with no retry against that retired owner. Independent contract evidence: `captures/ps3/analysis/20261009-ordinary-enemy-vitality/sunless-rune-defense-layout-contracts.json`; compact wave1/2 state: `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-defense-waves1-2-native.json`.

Defense wave3 completed through actual supers/gunfire and admitted wave4: strong gen2 consumed[2], weak gen2 consumed[5]. Two Phalanxes and four remaining Acolytes received strictly positive body-only0.01 assistance using independently audited exact entity layouts; all other pools stayed unchanged. Actual ordinary movement reached the lower floor429.063812/551.840820/27.353781; three native physics positions and player owner matched there, and the reusable ignored route preserves Current136 residency and unchanged guards. Wave4 Bouncer and Enforcer have now cleared through actual fire/super; final Guardian remains. Its five-pool damage component81284ddb and Enforcer81284d84 were independently extracted/verified; ordinal20 shared81284e32 is a different component and was not used for writes. Durable layout evidence: captures/ps3/analysis/20261009-ordinary-enemy-vitality/sunless-asylum-final-layout-contracts.json.

### Trial6 earned gate/Rune/defense milestone

The last Guardian died under actual aimed gunfire after a strictly positive body-only assist. All four required Asylum defense waves completed with matching generation2 quotas: terraces[4]/[4], suppressors[1,3]/[1,3], stormers weak[5]/strong[2], and Bouncer/Enforcer/Guardian[1] each. Persisted `asylumComplete=true` and phase `travel`, with after-door cohorts admitted. Reported stats28/0. Coherent evidence combining earned Founts gate, both actual Rune ACKs and defense is `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-gates-runes-defense-earned.json` (SHA2568f511a90d0444de45094177312067bd2e3ac1bd3d9246aeb5f15ab1a192e3299). This remains a partial ordinary strike acceptance: Crypts, Darkblade, checkpoint behavior, rewards/results and Orbit are pending. No sensors, quotas, zero vitality or completion state were written.


### Trial6 completed-Asylum travel recovery and source correction

Ordinary backward movement reached the northern corridor at432.067/641.864/Z31.221 with matching actor/physics ownership. A west strafe found the bend, and a later north segment from415/658 caused native Misadventure followed by a separate combat death after ordinary respawn. Exact death/respawn packets and persisted earned state are retained in `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-asylum-travel-recovery-native.json` (SHA2565bd7e2dc8fa0a3794f345287cb6ba95f6a187c4cda852897df5246c4070b96b9). All assist processes stopped on their strict camera/lifetime guards. Actual held Square3seconds restored playable camera4/new full owner771457820 on the west Rune pedestal. The black view was recoverable, not a demonstrated deadlock. Reported stats later became28/2; the earlier coherent28/0 defense milestone retains its original timing.

A real source gap remained separate from ordinary respawn: completed Asylum/travel did not resolve its checkpoint, and the retry handler could not restore earned traversal. The owned source correction adds travel to the actual Asylum policy and restores crypts objective, completed Rune disabling, exit opening and optional after-door demand after reconstruction, retaining rune/wave credit. Incomplete Asylum reset and actual Crypts checkpoint ownership remain distinct. A new production-state-machine regression drives real runes/waves through completion, classifies the native death fixture, calls actual lookup/Generate/lifecycle/Reset, dispatches the shared retry shape, and verifies the projected native authorities plus old-Asylum retry rejection after Crypts admission.

The exact10c4 parent plus five frozen files was copied to isolated a3950x workspace `/home/nickgregory/d1-dread-checkpoint-travel-20261009`, with1713 hashes independently verified. Source manifestSHA ea9c2b4d708ee98d274b21f853816275b7adaa51a93fefc6c54bb1f72b0344e9. go1.26.3/GOMAXPROCS4/-p4 focused checks passed (BAP0.918s/game0.213s), then full BAP36.580s/game16.628s -count1 passed. New serverSHA11ecdf11a873559a3cea6fdaaeeb67223d20576a95cf59503dbdc1210631d27b was built but NOT deployed. Tracked exact manifest/validation: `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-checkpoint-{source-manifest,validation}.json`. Static review accepted the change; fixed native checkpoint acceptance remains pending.

The current10c4 trial recovered and reused the verified upper terrace. A new measured corridor-center hop failed post-write verification because its old physics component address compacted to a different entity. The write receipt is preserved; independent rediscovery then found the same live full owner771457820 at the exact requested floor, using the relocated component. No retry or guard relaxation followed. A bounded9second read-only input trace around one actual2.7second right-stick hold then showed rapid yaw wraps during input, and exactly unchanged yaw3.8283968 for the final5seconds after release. Earlier apparent Southward recentering was an excessive turn-duration interpretation, not proved native/server behavior. Durable proof: `sunless-trial6-camera-turn-feedback-native.json` SHA b26f1fa5fc14a4f5a428672d3ae3d89dcd9d8295e4eb03a209f84b64d2123c01. The initial scratch observer tuple-shape error happened before any input; the successful corrected sample is separate.

Independent static review physically joins the earned exit83 to431.612/598.642/Z31.342; native positions north of that gate demonstrate passage beyond it. No supporting direct corridor route through the Hanging Crypts gap is assumed. Current-map17 supporting geometry is being qualified before another hop. Darkblade, rewards/results/Orbit and fixed-build checkpoint acceptance remain pending; no full ordinary pass is claimed.


### Trial6: supported north-floor hop and actual Crypts admission

Reviewer extracted actual map17-declared resource1 terrain `8129b715` and
qualified triangle1052/1058/1059 at `430.5/712.583333/19.045679` with endpoint,
strip/index, upward normal and edge-clearance evidence. See
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-exit-support-review.json`.
One guarded same-Current136 write applied. The route then stopped because its
expected destination136 was replaced by actual Crypts24, native frame16828 at
1791544086.2276578. No retry was made. Independent actor/physics retained
owner771457820. Four real backward movement samples advanced north from712.583
through714.085,718.341,728.982 to739.462, with native floor Z~19. Production
state entered `crypts/cell_intro`, sceneEpoch4, retaining Asylum completion,
both Runes/wave4 and stats28/2. Health/shield, super and ammo assistance renewed
with new journals; guarded position/view assistance disclosed. Darkblade,
results/rewards and Orbit remain pending. Compact proof:
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-crypts-admission-native.json`
SHA48ae3e685cbd0b0028e1d06c00094573181d3dbc5daf31ce669ac39f4e803d00.
New later reusable route encodes136→24; it has not been re-executed in this
trial. The original failed expected136 receipt remains ignored with all writes.


### Trial6: assisted Crypts approach, real Darkblade death, terminal-admission gap

The reviewer-qualified Current24 terrain candidate at430.333/849.333/Z18.289
passed the unchanged route guards after two proved prewrite posture rejections
with no write evidence. The one applied write and independent full physics plus
actual0.5s forward movement are retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-crypts-intermediate-floor-native.json`
SHA32363813abab80302d13679045de90910ffe8d8b47435a52b7f277fd0bec636b.
The authored same-map spawn360.888/1048.701/Z-20.173 passed. Ordinary corridor
walking reached306.228/1077.923/Z-20.058. The declared lower-pit spawn307.646/
1079.658/Z-35.856 applied once and failed postwrite stationarity while the player
fell onto the native floor nearZ-40.57. No retry or guard weakening was made;
`descended=true/phase=darkblade` came from native observations. This vertical
travel is explicitly assisted; optional bridge trigger/population remains
unproved.

Darkblade fullowner737902977/entity8127653e/damage81276551 was independently
identified. Guarded positive0.1 body preconditioning changed only the two body
fraction copies; all other pools stayed unchanged. Actual heavyfire, melee and
four L2R2 Striker casts reduced body fraction to0.03446067 then0.002021987 before
the real terminal. Player health/shield, super andammo assists were enabled.
Native actor reports body2→1 with matchinggen1/boundWitness, support admissions
and requested helmet phase. Real boss death raised stats35/2 and left boss
body0/retiredtrue/killReportedtrue, but current completedfalse because typed
`allowsRetiredDeathWitness=false`. No completion/sensor/zerohealth injection.
Exact proof
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-darkblade-positive-assist-combat.json`
SHA9e3fd36668e022faa961c69b93d6d399d27bbbda0ab850ba936808f822e3a61d.

Terminalframe21134/time1791546060.5775554 has observed event list606,1484,1893,
1073,1411,1910,402,942,2886,787 and canonical80803021 victimca071555/member5cfe4c22
as independently decoded by the identity reviewer. The first raw window
SHA0e2ac076… had only boss-first C06 requests, which omitted the final getter and
some earlier vitality deltas. Corrected exact all-C06 bounded supplement
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-darkblade-all-getters-native-supplement.json`
SHA6adc5cde23c34ad7a4414b02998d594a12f5c906b943ed3dfa63050e4594f6f7
contains the initial Current24 records and every C06 through terminal+20s.
Independent final getter/order review is pending; JSON state alone is not used
to infer the raw producer contract. The live trial is retained for possible
fixed-code recovery with actual bounded useful input; results/rewards/Orbit
remain unearned.

### Trial6: independent final getter order and native input feedback

The independent canonical decoder isolated seven exact raw frames from the
all-C06 supplement: generation1 seed, live body14→2→1, last live sequence299,
ordinary terminal C12 and final sequence300. All300 actor records decode with
zero errors. No nonretired body0 appears; the terminal precedes retired body0
by16.252ms. The compact fixture is
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-darkblade-terminal-getters.json`.
The decoder's source ELF is distinct from the active trial's signed-manifest
ELF; actual trial SHA81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c
uses `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No hot mutation, completion replay or synthetic sensor delivery is allowed.
The shared ordinary publisher fix and exact-sequence production regression
are assigned to the identity reviewer; current frozen trial remains incomplete.

A fresh read-only12-second input probe around actual Square1.5s and left
stick(.6,0)2s accepted25 rows. Digital/analog/combined native timestamps all
advanced from10963620/10324769/10324769 to11218252/11220719/11218252.
Independent full owned physics retained owner771457820 and measured1.38m
displacement. Ready0 leaves current ages/deadlines unknown; this establishes
input feedback only. Health and super helpers completed normally; ammo helper
stopped on the following-camera guard, with its receipt retained. No helper
renewal or second controller was introduced. Compact evidence:
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-darkblade-wait-input-feedback-native.json`
SHAeb0a30c736a72dfaa3b380637b4f820aec7bfdb57e8ee1f9ca8cb98a7e474c47.

Root directed teardown after confirming no supported hot delivery or Director
resume for the already-rejected terminal. Standard ctl stopped only RPCS3
PID52659; only the two Dreadnaught containers were stopped. The owned SSH trace
mirror PID37737 was terminated after exact command verification. Stopped own
DB was archived through SQLite backup API with foreign keys enabled; FK0 and
quick_check passed. The48.34MB DB hash is
e94b8fe7495920ee07e44fe2b8c04147a80286921615888dfe194348af45b845;
full18.88MB trace archive remains ignored and private. Nonsecret durable receipt:
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-stopped-archive.json`.
The real kill remains incomplete native acceptance; no result, reward or Orbit
was forced. A fresh ordinary run will use the reviewed typed terminal fix and
saved routes after exact static completion/reward validation.

### Trial7 preparation: exact terminal regression and measured arena floor

The production Sunless regression
`v2/internal/bap/sunless_cell_darkblade_native_terminal_test.go` is frozen at
SHA86a6070147b4e739ed998721c00c420527315298f0729b16a49c02b7a45bc0f6.
Cyclops' isolated focused attempt2 passed the seven unchanged captured packets
through whole-batch native C06 commit, the actual authored adapter, production
Sunless state machine and SQLite award/results projection. The test aligns a
disposable seeded character to the captured owned runtime identity and includes
the actual Crypts admission layout. Duplicate C12/final C06 leave the same
ordinary two-item deferred award and no pending outbox. Fixture-only main
session persistence warnings remain accurately recorded; this test does not
claim a full live wire or client result. Cyclops owns the combined full BAP/game
checks/build on checkpoint parent629051; no duplicate build was started here.

The fresh own trial7 baseline is staged with SQLite foreign keys enabled,
FK0/quick_check ok, no activity sessions/instances/awards, and both incomplete
required quests owned. Database SHAc448a2592d68049fea226fd2698ce9053f04f2986cb23692a68d5e29be17e923.
The original profile SHAba0f7a6f5aa485a38613c15ccdc460da1b49aa83dcf129c8ace6cc9c130a6913
retains LLVM PPU and SPU. Both own containers remain stopped.

A distinct later measured arena floor is retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-darkblade-arena-measured-floor.json`
SHAaf13c6d2746ccab120f180c917b7c850cf8326b66e261b835f309f7de873a1a1.
The native pose302.718079/1109.663208/-41.629253 has full matching owned physics,
zero camera velocity and actual1.38m ordinary movement. New route
`tools/input_examples/routes/sunless_crypts_darkblade_arena_measured_floor.json`
uses this distinct grounded position, required Current24 and unchanged guards;
it does not repeat the failed authored lower-pit write. Standard route validation
passed after correcting required action fields. Fresh replay remains pending.
An actual Cross jump must publish descent458998cb:58:44 before claiming boss
admission. No bridge, checkpoint, completion or reward pass is inferred.

The offline Shield assist preflight's two brother labels were reversed. Exact
all-tier candidate and independent interface joins establish mortar entity81276bca
with damage81276be0/hash61668c74, and melee81276bcb with damage81276bf7/hash61668c75.
The corrected preflight SHA8bea2b801e9a813394d3ceb1c9de88941785bb05f63fec8edfa516a0e212c9b3
retains the earlier ac7d007 hash and the correction provenance. Contract
bytes/guards and copied resources are unchanged; production factory bindings
already used the correct hashes. No native Shield write or acceptance occurred.

### Fresh trial7 ordinary288 gate and input feedback

Accepted checkpoint/typed-terminal binary24cf076d8401e17bbf911c43c987227b7be2d3a9056199eca14aa3c89bd5ef95 is running only in the network111 trial. Fresh Director level36 Normal loaded Mausoleum then actual east-corridor movement admitted Founts. Right Wizard was positively preconditioned to body0.01 through its validated four-pool component, followed by actual primary attacks: persisted current-generation sq_wizard2 consumed[1]/clearedtrue and stats1/0. Left/anchor initially had empty rosters; known western row608 travel and ordinary movement near the lower-room mound restored initialThrall1→4/left0→2/anchor0→1 with unchanged generation2 demand. No spawn-policy, population or completion mutation was made. Further actual combat is pending.

The unchanged read-only inactivity probe produced25 guard-clean samples around useful held Square1.5 and left(.7,0)1.5 on the validated upper passage. Native digital/analog/combined clocks1506385/1542119/1506385 advanced to1621552/1623469/1621552, all three flags true. Ready0 leaves current age/deadline unknown; this is input feedback, not a watchdog-prevention claim. Compact evidence: captures/rpcs3/analysis/20261009-client-inactivity/sunless-trial7-upper-input-feedback-native.json. Earlier short stick(.15,-.3) advanced digital/combined only; its partial receipt is retained separately.

### Trial7 second defense wave posture qualification

The upper-floor relocation43 applied once, then the unchanged postwrite check
rejected unsettled posture. No blind retry occurred. Subsequent ordinary actor
reads and 4.33m of real movement showed an alive player and connected mission;
automatic physics lookup still reported zero qualifying candidates. Independent
review traced the rejection to a steep downward pitch (~1.06rad): camera eye
height1.5767m fell outside the helper's existing first-person posture tolerance.
After ordinary right-stick raising and useful Square1.5s, an unchanged auto
physics read passed with the same player owner687570945/body845552384,
eyeheight1.64961m/pitch.15168. The freshly found component is1614203264.
This does not establish body loss or a physics stall. Original applied-write,
failed checks and independent recovery are preserved in
`captures/rpcs3/analysis/20261009-dreadnaught-trials/sunless-trial7-posture-guard-recovery.json`.

Actual primary attacks on the last left and penultimate right Acolytes raised
player kills9→11, with left requiredquota[1,3] clear and right[1,2] pending.
Target-retirement guard failures stopped their aim helpers and remain retained;
they were not retried against retired owners. The primary rifle remained
equipped (HUD33/72); this was checked after the prior visual-driver handoff.
One remaining right Acolyte is behind cover. Known lower-floor route50 passed
fresh guards; real approach movement and attacks continue rather than declaring
completion from an empty view. Read-only input probe7 stopped on clock_ready0→1;
that interval is unqualified and the guard was preserved.

### Trial7 ordinary Sunless completion, rewards and Orbit

Fresh ordinary288 on accepted server24cf076d earned the three Founts Wizard
cohorts and tower crossing, both real Rune ACKs and all four Asylum defense
waves. The coherent gate/rune/defense milestone is
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial7-gate-runes-defense-native.json`.
Guarded measured Crypts/pit/arena travel skipped the bridge. The north route
failed postwrite verification on the old component after actual Current24
admission; fresh owned physics and ordinary3.387m movement qualified recovery,
without retry. Arena route's expected-trigger matcher failed, but actual Cross
published descended=true and admitted the boss. Both failures are retained.

Darkblade owner570130827 received audited strictly-positive body.1 assistance,
then native generation1/body2/boundWitness before attacks. Actual close Striker
reduced native body2→1 and killed support units. Later positive body.01 and
actual attacks produced a classified terminal plus matching retiredbody0
sequence256; accepted typed admission completed the strike. No zero-health,
sensor/quota/completion write or terminal replay occurred. Final stats23/0 with
1precision; native incidental cohort consumptions beyond player kills remain
unattributed. Results loaded the same23/0/1 row and two loot icons. SQLite
receipt selected Shingen-C and AgemaType0 once. Held Triangle4s returned to
settled Orbit, pending deferred rewards2→0 and both selected inventory slots
96/56, awards stayed2/FK0. Initial Cross/Circle did not return; their bounded
failed controls remain retained. Native fixed checkpoint wipes remain pending
separately; no further Sunless replay is planned before Shield291.

Exact frozen build/ELF provenance, prior intermediate witness, terminal raw
window, final state, reward receipts, settled Orbit and two small native
screenshots are retained in
`captures/rpcs3/analysis/20261009-dreadnaught-trials/sunless-trial7-native-completion-rewards-orbit.json`.

### Shield trial1 partial and fresh trial2

Ordinary291 reached native Current96/Hold through measured Mausoleum floor and
actual controller boundary movement. Real primary/heavy attacks reduced the
Goliath tank body to .9951296 and one engine to .8588036; no engine destruction
or tank death was observed and no enemy health writes were used. The native
STILL THERE overlay returned the client to Orbit during the local trace/disk
interruption. Preserved failed prewrite aim guard and independent empty roster;
no completion, reward or whole-strike claim. Compact receipt:
`captures/rpcs3/analysis/20261009-dreadnaught-trials/shield-trial1-incomplete-inactivity.json`.
Stopped only own network111 containers, archived DB with SQLite backup API
(FK0/quick_check ok), and prepared a fresh independent FKON-cleaned runtime.
Trial2 deploys accepted a9902869fa server/source056b with unchanged custom emulator,
both LLVM and the measured approach routes. The existing sole-controller
`rpcs3_gameplay_liveness.py` is now available for analysis intervals; every cycle
requires actual native digital/analog/combined feedback, and it is cleared before
other controller work. Ready0 clock ages remain unknown.

### Shield trial2 engine break and rejected vehicle terminal

Ordinary291 on accepted a990/source056b passed the measured Mausoleum-to-Hold
crossing and the native-qualified tank-room landing. Repeated actual heavy
attacks damaged one Goliath engine before assistance. The audited engine
`c172fc31` uniquely owns kind0/pool2 in damage812774d2. A reviewed extension to
`rpcs3_enemy_vitality.py` selected that exact section, lowered both serialized
copies to positive .01, and verified all32 other pool words and owner/component
lifetime fields unchanged. Fourteen focused behavior tests and an independent
raw-resource review passed. Actual subsequent heavy attacks broke the engine:
engine .3327549→.01→0, body .9751484→.7097865, agreeing with the authored
26-point body response plus bullet damage. This mechanic is earned after the
disclosed assist; the helper itself does not execute the native part-break event.

Later positive body .001 assistance preceded actual heavy firing. Independent
canonical decode established that this positive float already quantized to
wire body0 in nonretired sequence116,4.281s before the final C12. The incident
has exact tank victim6d125842/memberbf231591 and events606/1385, but its attacker
57f377ec is an NPC; the owned reporting subject is not evidence of an owned
attacker. Retirement119 followed the incident6.371ms later, retaining the
earlier zero. The frozen adapter rejected the incident and remains phase tank,
tankComplete=false, stats0/0, awards0. No earned-zero transition, player final
blow, tank-clear, results or whole-strike acceptance is claimed. Future body
assists should remain above wire quantization where possible so real attacks
provide the observed zero transition.

The engine milestone, exact journals, helper hashes and remaining limits are in
`captures/rpcs3/analysis/20261009-dreadnaught-trials/shield-trial2-hold-engine-native.json`.
Fresh generation and final native windows are retained under
`captures/ps3/analysis/20261009-dreadnaught-trials/`. Their `request_body_hex`
contains the full request payload; canonical selected-account body starts at
byte21. The independent vehicle publisher audit is pending; the live instance
has not been mutated or replayed to force completion.

The superseding inactivity-duration helper49fe80a1 passed one30s native
qualification on the same PID/config: independent reads900000→43200000→900000,
journal applied/restored and useful actual pad movement during the interval.
The original clock-ready maintenance refusal/early restoration remains separate.
Compact qualification is
`captures/rpcs3/analysis/20261009-dreadnaught-trials/shield-inactivity-duration-native-qualification.json`.
This proves observed installation/restoration, not long-term prevention. A bounded
run-long duration assist and sole-controller feedback-checked local reload/strafe
continue during the publisher audit. No input-clock, sensor or completion write
occurs, and other epyc2 sessions remain untouched.

### Shield trial3 ordinary end-to-end acceptance

Fresh ordinary291/level36 used accepted59927e1a/sourcea84cdf56 on the independent
epyc2 network111, LLVM both, owned Titan40/Light300. Actual tank engine break and
NPC-attributed destruction opened Hold; the destruction path awarded no player
kill or quest credit. Actual travel entered Deck and Narthex. Initial quotas,
held-Square Ghost scan, both half-health retreats (real fire body8→7), both
intermissions and joint admission completed. The two brothers retained their
original actor owners/native generation1 throughout. Actual melee death requested
survivor empowerment on the same mortar actor; subsequent heavy attacks after
positive body assistance killed the survivor. Results showed29 kills/0 deaths
and two reward tiles. Held Triangle4 returned to settled Orbit. The one
mission-complete receipt deferred two items until return; pending rewards2→0,
Jigoku SR3 and Agema Type0 each appeared once, FK0/quick_check ok.

Player health/shield, Striker super and reserve ammo assistance, guarded floor
hops, positive exact enemy-body/engine preconditioning and the reviewed diagnostic
inactivity deadline extension were disclosed. No mission sensor/completion writes
were used. The deadline restored43200000→900000 on Orbit stage change and an
independent same-config read verified it before owned emulator teardown. One
intermission body-write verification failed during combat; its uncertain journal
was retained and never retried. Two route prewrite posture refusals caused no
position write. No variant or native wipe pass is inferred.

Durable acceptance:
`captures/rpcs3/analysis/20261009-dreadnaught-trials/shield-trial3-native-completion-rewards-orbit.json`
(SHA74d1d26f078ef8417c7b62af98795ba2cbc9dffb292846231e490cded4e69ea1).
The exact final24-frame terminal window is retained in the same directory.
Stopped full SQLite/traces archive remains independently on epyc2; SQLite SHA
86f8a8ba64c18853089435fe7aa17cd4fcada61b05f2ff225f92e2f3362a7b9b.

Next assigned native lane is Dust301 then Cerberus302. Fresh stopped runtime
preparation used SQLite backup and FKON before child-first cleanup, preserving
owned auth/character/items/quests. Its first scratch cleanup rolled back on the
absent optional game_outbox table after archive creation; a separately checked
continuation completed with FK0/quickok. This fixture-only mistake does not imply
a gameplay defect. Owned selected account offers222/223/248 were already3; the
fully unlocked disposable fixture now records3 for all its accounts. Verified
accepted stats build eab3f829/sourcebb214652 on b632 departure parent is deployed
only for the new Dust trial, without an Echo diagnostic overlay.

### 2026-10-11 — Cayde climb cue correction and clean earned park

After the independently accepted real power scan, trial5 retained climb,
bridgePowered=true, car-b arrival and seven kills/five deaths. An ordinary
centered west climb reached the measured landing
[-155.211075,-489.116180,366.013733]. South/east routes around the blue chamber
returned to curved walls with no further height gain; the retail red pipe exit
was not visually matched. No gap jump or checkpoint credit was inferred.
A single original guarded return to that measured landing passed, followed by
separate stationary fullphysics. No controller remained active afterward.

The exact four nearby cached convex resources produced no qualifying
checkpoint-height face in the bounded query. One Python tuple handling error
refused offline before any candidate or native action. The one refused
compressed mesh matched the unchanged reviewed 06000000 decoder and yielded
308 triangles across three retained instances, again no qualifying face.
These subset negatives do not reject the whole area or qualify another landing.
Root stopped further support scans and prioritized the independently grounded
checkpoint presentation omission.

The mission-only correction projects installed F32:21 only in actual Spire.
Phase3 requires earned climb, bridgePowered=true and no earned checkpoint;
other resident phases reset0. No JS state, F16, trigger, checkpoint credit or
native prerequisite was added. The ordinary quota/arrival/Ghost fixture and
fresh Resume→Current8/player-ready restoration pass, retaining gantry recovery
and rejecting old checkpoint/monitor observations. Thirteen focused cases pass;
old production fails semantically on the missing checkpoint command.
Source acceptance and minimized artifacts are in
`captures/ps3/analysis/20261011-cayde-stash-checkpoint-objective/`.

Owned111 was parked before its actual bounded duration deadline at revision461.
The stopped consistent backup retains all49 tables, pending0, events461,
receipts422, awards0, power/climb/7-5 and no climbCheckpoint. The new inactive
clone is byte-identical; no script/capability hash migration is required.
Health restore refused before writing because its original component had
changed; same-owner100x limits remained until owned emulator shutdown discarded
that process memory. The duration helper was terminated only after native stop
and refused restoration on absent PINE. No in-world threshold contraction or
persistent configuration edit occurred. A preliminary packaging expectation
incorrectly anticipated a health-restored artifact; that packager stopped and
the final receipt retains the actual refusal. Native restored cue, ordinary
checkpoint/route, Echo, cache, quest credit, Results and exit remain pending.


### 2026-10-11 Cayde238 restored checkpoint cue and ordinary occurrence

Released exact earned power/climb child036991/68d39 preserved revision461/7kills5deaths and all49 tables; trial6 fresh strict admission reached actual8 with a new owned body. Initial manually reconstructed container ELF path failed before authentication, then the last known-good owned-profile path booted canonical NPUB31202. No source change was needed. The original cursor schema refusal and later armor-icon mismatch were retained, pad cleared, and menu launch completed with ordinary inputs. Three actual input clocks advanced, then original bounded21600s duration protection applied43200000ms and independently read back before research; no in-world threshold contraction.

Four complete S05 payloads independently retain F32:21 Phase3 under schema80802a1b and the displayed Ascend the Colony Ship/Find a way to the top cue. One original guarded resident row368 call and separate stationary fullphysics passed. Ordinary West2.5s generated owned checkpoint2665 C12 frame1832 at1791745897.630466, before the later North/right.6s action. Persisted revision512 now has climbCheckpointtrue, powertrue,7-5,pending0. Foot-point polygon screening does not replace native actor overlap, and no F32-to-F29 dependency/cause is asserted. Durable owner packet: captures/ps3/analysis/20261011-cayde-stash-first-lift/native-checkpoint-approach/receipt.json SHA630d4ab0276c7dfd0793ac2cf6f0d984635047685536d18c22f2d4c677115e65; independent review pending without native hold.

The earned-checkpoint condition then permitted reviewed resident row80 upper travel. Original one-call and later independent settlement passed at[-139.075287,-525.892883,512.352112]. OrdinaryWest1s activated the boss; one fullphysics sample refused during that transition, followed by a separate stationary same-owner/body pass. Fresh100x player health limits were actually applied/read back before this encounter; no enemy vitality or progress write. Live target listing uniquely joined Echo owner1107002271 to80cc0ef6, and real guarded L1/R1 rifle attacks are underway. Completion remains pending.

### October11, 19:30–19:40UTC — Cayde238 real cache completion, credit and failed successor exit

Trial6's real rifle Echo terminal frame2654 was followed by retired-zero2657.
A later optional Psion rifle kill raised the final result to9kills/5deaths/
1precision. No enemy vitality write occurred in this238 combat. A visible
Deploy Ghost prompt at the physical cache accepted ordinary Square4s and
produced owned2805 serial168017488/tokenff5d1914 at frame3532, then Mission End
and Results. The earlier Square2s did not complete; damage-interruption causality
was not proven. Player100x limit assistance and guarded camera aim remain
explicit. The complete retained306 C06 batches decoded without refusals;
27 selected Echo/cache batches and three exact combat/interaction incidents
are stripped-safe inner bodies.

The [immutable completed Results package](../captures/ps3/analysis/20261011-cayde-stash-native-completion/completed-results-owner-receipt.json)
(SHA4364a0dc) freezes first Results revision690 and consistent backup693.
Owned38915 objectivefeaf6922 changed0→1/revision1→2; native history914 changed
baseline unlocked1→completed3. One mission receipt and one distinct quest
receipt retain pending0, unchanged items/talents and no guessed XP/gear.
Two empty Results reward outlines were placeholders.

Normal Triangle4 Continue requested installed node226 Hangar Stakes/cine_hangar
hash0f0a84cb/category833234ad. Activity frame3903 refused its missing admitted
owner at19:34:54.930; the main subtype4 resource request frame3908 then refused
unregistered successor identity at19:34:57.443. Client Weasel is retained;
there is no settled Orbit claim or combat replay. The shared reviewer owns that
concrete handoff. Peer-bearing inventory bodies remain ignored/remote; tracked
exit evidence contains only safe schema bodies, hash domains and metadata.

The duration helper automatically restored900000ms after the gameplay-stage
change. A health restore with the current runtime log refused retired actor
references before any write. Only owned111 client/server were stopped;
containers false/PID0 and the complete trace local=remote SHA
`d0e47f79006959868eb34ccce5cea5243c7f3f95d3f6b34ce985f69c2dade1d4`
are pinned in the [additive teardown](../captures/ps3/analysis/20261011-cayde-stash-native-completion/owned-teardown-addendum.json).
Earth110/profile/GPU/llama remained untouched. The reusable
[lift/climb/cache route](../tools/input_examples/routes/caydes_stash_lift_climb_cache.md)
retains physical ride and real interaction requirements; its combined JSON was
schema-validated offline but not replayed as a new end-to-end run.
