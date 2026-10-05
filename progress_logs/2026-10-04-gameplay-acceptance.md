# October 4 gameplay acceptance follow-up

Starting revision: `c5ca412` (review repairs, research and native evidence committed).
User requested additional native validation and production fixes, with each fix
committed independently. No push requested.

## Work checklist

- [x] Commit completed review repairs and preserved research changes.
- [x] Reuse post-cleanup Tower zone-crossing acceptance: October 4 host/guest
  Plaza/Hangar roundtrips, vendor rendering and reciprocal visibility. See
  `captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/README.md`.
- [ ] Earth, Moon, Venus and Mars **patrol** selections: Director launch,
  correct world, playable HUD/actor, actual movement, stable traffic and Orbit.
  October 3 story selections do not substitute for these patrol checks.
- [ ] Reef social destination: normal launch, playable arrival/movement and return.
- [ ] Native engram decryption: owned input consumed once, valid owned output
  granted, live inventory refreshed and persistence/retry behavior checked.
  Current normal generated-token handler explicitly rejects this action;
  examine recovered vendor semantics and reuse transactional item helpers.
- [ ] Native vault deposit/withdraw: correct owner/container and count, live UI
  update, no duplication, retained state after reconnect. September 15 proof
  predates the requested cleanup cutoff, so repeat it.
- [ ] Fresh-character Guardian Rises: native character creation, initial weapon,
  measured travel, real encounters/mini-boss, results/ship and initial Tower.
  Prior October 4 completion reused an earned rifle, so repeat the complete
  fresh-character path rather than treating it as identical coverage.
- [ ] Validate and independently commit any production fixes; remove temporary
  development behavior from serving code. Preserve compact evidence and restore
  only owned trial environment/processes.

Use the existing custom RPCS3 LLVM setup on a3950x, signed RPCN, deterministic
menu scripts, guarded measured routes, one Luna fast/low conversation per game
session and bounded player vitality/super assistance. No enemy/sensor/progression
writes may establish a gameplay pass. Temporary fixture setup and assistance
must be disclosed separately from observed gameplay.

## Patrol admission investigation

Native Earth Patrol on the committed review tree reached a settled initial
bubble and reported player Ready, but remained in the arrival ship. The old
Patrol branch waited for Started and never acknowledged Ready. The first
candidate reused scripted lifetime Ready/Playing and remained stalled.
Independent hardware comparison corrected that assumption: July 30 primary
connection 10 frames 13742/13917 acknowledge player Ready/Started without
advancing the activity lifetime from Initial. The revised candidate uses the
existing frozen command publication and admitted player state. It resolves
commands against the admitted catalog (`patrol`), rather than the gameplay
controller name (`cosmodrome-patrol`). Native acceptance remains pending.

Additional Moon/Venus/Mars patrol and Reef catalogs were extracted from the
verified manifest package chain. Source verification checked 13,070 tags across
158 blocks without an integrity issue. These catalog files are not yet serving
code; destination definition and native validation remain outstanding.

The player-only primary acknowledgement matches hardware but is insufficient:
native primary and auxiliary managers both report Ready. Hardware frame13744
also acknowledges the auxiliary admitted player; generated auxiliary feedback
had been retained silently. Selective feedback now emits changed ambient player
shared fields through the existing ownership/scene/deferred-publication path,
without accepting identity or instance ownership from C06. The existing native
Venus ownership test also checks this acknowledgement and duplicate suppression.
All BAP tests pass for this candidate; dynamic acceptance is still pending.

The auxiliary acknowledgement alone did not release arrival. A full record-set
comparison then found ten omitted primary globals declared by other scene
slices. The Patrol catalog also lacked current public/private and object-token
metadata; regenerating it with the existing package extractor restores those
fields. The final-snapshot key set now matches all 246 hardware keys (July30
frame13700). Constructor-only neutral records and live identities/clocks remain
intentional payload differences. The shared global collector also serves the
existing bounded Lair scene union; private Cosmodrome initialization is reused.

A separate concrete clock omission was found: the definition described Patrol
as running, but only paused mission admissions ever established a clock world
reference. The candidate publishes that reference at the first scene and commits
its origin on successful write, then uses the existing sampled clock companion
and idle-publication paths. No scripted Playing transition is required. The
admission behavior test verifies that preparation alone cannot start this clock.
The updated tag inventory verifies 18,046 tags in 211 package blocks without
issues. Full Go tests pass. Native acceptance remains pending; the latest trial
retains the existing emulator and reconnects normally after replacing the server,
avoiding another emulator boot/compiler wait.

The running-clock candidate still stopped at Ready. Read-only native inspection
found 521 resolved registry sensors and no initial-pending records; a separate
scan of all 750 allocated sensor slots also found none pending. The actual wire
acknowledgement carries the admitted identity and Ready observation, and clock
companions advance. Ownership headers match the hardware slot/generation shape.
These checks rule out those initialization and publication omissions as the
remaining blocker; they do not establish successful Patrol arrival.

A separate authored Patrol controller lifetime (`0ec11855:16:180`) is Playing in
hardware initial frames13498/13700 while the common lifetime remains Initial.
The neutral generator omitted this distinction. A typed retained initializer now
establishes that controller and its separate initially idle since-last lifetime;
it reuses the shared lifetime constructor and does not copy unknown capture
seeds. Full BAP passes23.158s. The next native candidate is under test with the
existing read-only world-controller transition sampler. Native acceptance is
still pending. Fresh game login was necessary after replacing the server; the
cached-ticket reconnect attempt returned SignOn401 and is not a gameplay pass.

Earth Patrol now passes native load-in: both player managers report Started,
world-controller stage36 remains stable without a latched error, the live actor
moves4.33 units under a two-second controller input, and normal Nav-mode Return
to Orbit reaches stage27. The candidate differs from the preceding stalled run
by the retained Patrol-specific lifetime initialization. Compact source hashes,
positions, stage samples and checks are in
`captures/rpcs3/analysis/20261004-gameplay-acceptance/earth-patrol.json`.
Full Go tests and staticcheckv0.8.1 pass. Green/pink sky artifacts remain visible
in this custom emulator; this is load-in acceptance, not a graphics pass.
Earth is complete; the other destination, inventory and fresh-Guardian checks
remain pending. The owned emulator/server stay running for the next checks.

## October 4, 20:17 UTC — remaining Patrol arrivals

- [x] Earth, Moon, Venus and Mars Patrol load-in, movement, dwell and Orbit return.
- [ ] Reef, native decryption, vault and genuinely fresh Guardian Rises remain.

Moon, Venus and Mars lacked activity definitions. Added their active PS3 Director
identities, authored resource checksums, normalized primary sensor catalogs and
controller lifetime bindings. Explicit world-catalog identity replaces suffix
inference. The existing common admission/readiness/publication path handles all
four Patrols; no captured responses or serving switches were introduced. The
Moon/Mars ambient catalogs were regenerated with resource/public/global metadata
and use the existing public-world lifetime and population implementation. Existing
behavior tests now cover all Patrol admissions and combined/separate readiness.

All three arrived through native Director inputs on a3950x, custom RPCS3 with
PPU/SPU LLVM and the unchanged signed-manifest EBOOT recorded earlier. Moon used
binary5af576752b87e80581d06ffd68bf351d39d08eda781b818969087f1fc05661ae;
Venus/Mars used9bcb5d0e86372062179987c35ff8a8de98cfbae159afdfbdc1bf81f9fc102314.
No memory writes or gameplay assists. Each primary/ambient manager reported
Ready+Started. Moon movement4.307m, Venus3.471m, Mars5.033m, each followed by more
than60s in-world and normal Select/held-Triangle return to native stage27. Exact
positions, times, stream observations and environment are preserved under
`captures/rpcs3/analysis/20261004-gameplay-acceptance/`. Visible Mars sky artifacts
remain an emulator graphics limitation; this is protocol/gameplay arrival proof.

The first Venus trial successfully loaded Ishtar Cliffs because it used the story
insertion80. That is excluded from the final Patrol acceptance: the corrected
Headlands160 entry passed separately. The initial actor probe preceded the end
of materialization; the later movement probe also ran too early. The ignored
verifier now waits for actor/physics ownership and a settled spawn before input.
It does not change the game state to satisfy the checks. Recorded repeatable
menu scripts supplement the existing Director and Launch helpers.

Full Go tests and staticcheckv0.8.1 passed on the final source. The final changes
after the native build only share identical initial-variable construction, name
first_play, and extend tests/menu documentation. The baseline character retains
its prepared progression/inventory. Reef capture review independently confirms
social registry40aebf90, lifetimePlaying and primary player4 Ready/Started
acknowledgments; its implementation is next. Native vendor purchase research
also recovered engram cost34735, reward proxy34506 and its advertised uncommon/
rare reward declarations. Retail reward weights remain unresolved.

### 2026-10-04 20:58 UTC — Reef private social ownership and native acceptance

Reef now has normalized primary/ambient catalogs and generated social admission.
The common layout and scoreboard clock reuse the shared helpers; Reef's empty
NUE state does not inherit Tower's tutorial. Named resident actor/performance
defaults reuse the Tower loader and existing typed serializers. Sources are
July30 frame37247 and active package scenarios81194008/811a8003. Xur stays off;
no recorded sensed buffers or event schedules are replayed.

The first native attempt remained in stage34. Independent S05 comparison found
only34 common sensors versus the captured101. All67 private controllers were in
resource group1 and the primary ownership gate excluded them. Reef's explicit
private-area hosting policy now admits local controllers as well as globals.
Tests assert the independent101-sensor admission and preserve the distinction
between scene-local residents and the eight globals on a map-slice change.

The second run passed: Vestian Outpost slice0, visible NPCs, Ready/Started on
40aebf90/player4, actual controller movement3.4629m,69.93s stable stage36, and
ordinary Select/Triangle return to stage27. No latched error or assistance.
The title-to-orbit helper undershot the character card on this restart; its
controller was stopped and a bounded, visually confirmed card selection resumed
login. The checked-in Reef Director script then opened the correct card.

Durable results and hashes:
`captures/rpcs3/analysis/20261004-gameplay-acceptance/reef.json` and
`reef-checks.txt`. Full Go tests and pinned staticcheckv0.8.1 passed; the final
map-slice regression passed after the native build. This completes all requested
destination arrivals. Tower crossings reuse the post-cleanup Oct4 shared-world
acceptance; native vault, cryptarch and genuinely fresh Guardian remain next.

### 2026-10-04 — Native vault round trip after Reef repair

On revision4480764's native build, the existing Tower admission and guarded
Plaza approach opened the native vault. Position/physics guards passed. Whole-
screen OCR missed the visible VAULTS title; cropped OCR on the original image
passed. The reusable route now includes that region, with no repeat memory
write needed to validate the changed OCR check.

Native0195/9a82 deposited Khvostov60000019d7579372. DB moved the identical item
from the selected character's backpack to its account vault, and UI showed1/108.
Native0195/9a98 withdrew it. DB restored the same key and the complete item list
matches before the round trip. The native UI removed the item; its count
repainted to0/108 after returning through character inventory, also seen in the
September15 reference trial. No server change was required. Durable evidence:
`captures/rpcs3/analysis/20261004-gameplay-acceptance/vault.json`.

### 2026-10-04, 21:37 UTC — Native cryptarch purchase and vault reconnect

Implemented generated0385 as a structural vendor purchase, with the authored
vendor/sale/cost/proxy mappings for Rahool and the Reef cryptarch. The package
mappings differ: the captured87af exchange is Rahool113, Reef105. See
`notes/cryptarch.md` for the recovered layout and explicit preservation loot
policy; retail roll weights and randomized attack/perk rolls remain unknown.
No serving flag or captured fixed reward was added.

The account-scoped transaction consumes one unlocked carried engram, grants a
fresh durable identity through existing item/talent/reference helpers, and
persists a session/RPC-context receipt. Timestamp is not treated as a nonce.
Retries preserve the receipt and project current inventory; failed grants roll
back the cost. Receipt identities participate in DB copies, allocator recovery
and retired-key protection.

Native RPCS3 acceptance used one explicitly prepared87af engram via the normal
offline Store grant path. Rahool offered Decode1/1. Cross sent0385/vendor17/
sale113, consumed60000019d757b330 and granted60000019d757b331/814a (Agema Type1).
The native prompt disappeared and the acquisition toast appeared. DB item and
selected-reference ownership matched, with one receipt and no consumed item.
Evidence: `captures/rpcs3/analysis/20261004-gameplay-acceptance/cryptarch.json`.
Normal movement/interaction followed one guarded measured Rahool relocation.

The same fresh login also re-projected the previously withdrawn vault item
60000019d7579372; its entire saved item row remained unchanged in backpack.
The earlier vault evidence now includes the reconnect frame.

Full Go tests passed on SQLite and PostgreSQL17 and staticcheck0.8.1 passed.
Additional edge tests cover full-bucket replacement, exhausted-allocator
rollback, invalid ownership/location/lock/stack, request retries and concurrent
last-engram purchases on both databases. Final receipt uniqueness constraints
and named policy types passed focused SQLite/PostgreSQL tests; those two final
changes do not alter the native purchase behavior. The package extractor
reproduced its normalized JSON byte-for-byte.

Before finalizing that commit, also verified upgrades with pending legacy
inventory repairs: their current grant helper needs the new receipt table
before the later named migration runs. The migration wrapper prepares this
dependency first. A pre-receipt database with pending repairs reopens cleanly
on SQLite and PostgreSQL; migration/legacy tests and staticcheck passed.

### 2026-10-04, 22:24 UTC — Concurrent screenshot isolation

During fresh Guardian travel, a read-only supervisory screenshot overlapped the
route screenshot. Both Remote.shot calls used `/run/shots/driver.png`; the copied
PNG failed its IDAT CRC and the OCR guard correctly stopped the route. The game
and independently maintained player health continued. Resumed at the next
measured hop after inspecting the completed relocation, without repeating it.

Remote.shot now uses a unique remote filename per capture and removes it after
copying. A concurrent-observation regression verifies that each caller receives
its own image and that temporary captures are removed. Both remote-helper tests
and both Guardian orchestration tests pass. This is a tooling correction, not a
server protocol change.

### 2026-10-04 — Fresh Guardian exposes a split scene-handoff loss

Created a genuinely new Awoken feminine Titan through native01f5 in a previously
nonexistent `-seed none` database. Its initial12 items contained no weapon or
ship. Ordinary rifle pickup1332 produced one new equipped Khvostov; publication
1335 and visual25→24 ammunition prove native delivery and firing. The measured
route required slightly longer corner/trigger movements, now recorded without
relaxing any signal guard. Two Dreg deaths occurred while the original route
orchestrator restored health after guard stops; normal respawns retained the
same character and weapon. Separate bounded vitality maintenance then remained
independent of route pauses.

Luna used one continuous conversation. The fresh subclass has no owned supported
super component: only jump/melee are initially selected. No talent/progression
unlock was injected. Visual rifle/melee driving earned one kill, but repeatedly
lost aim. Brief decision-pause assistance was also slow, so the driver was
stopped and the existing guarded `rpcs3_mission_aim.py` performed real controller
rifle bursts against visually identified current units. Only player camera
angles and player vitality were assisted. No NPC health, ammunition, mission
sensor or completion state was written. Native descriptor decoding independently
confirms eight owned-attacker kills and two owned-victim deaths, with no decode
errors. All five final groups reached cleared2 and the server entered `ship`.

The ship scene then timed out with native pumpkin77 before movie29 began; this
is **not** a completed fresh-character acceptance. The initial hypothesis that
a missing inventory ship blocked loading was rejected: retail awards it after
the cinematic/results. A static comparison found the actual ordering defect.
The fresh run separated Requested105/flags/load observation8558 from withdrawal
8559. A deferred old-scene snapshot consumed the first observation without
retaining its membership publication; response8560 omitted it. The earlier
successful run combined both observations in5079 and echoed them in5080.

A behavioral regression passes the combined form and fails the split form on
the old code. The shared selected-account path now stages the authority delta
before deferring scene publication, so cancellation of the obsolete scene does
not discard the observation. Immediate coupled publications reconcile it using
the existing coordinator. Focused publication/Guardian/withdrawal tests pass.
The filtered negative control is
`captures/rpcs3/analysis/20261004-gameplay-acceptance/guardian-split-handoff.json`.
Reward ordering and fresh inventory remain unchanged.

RE provenance for the earlier cryptarch and the native-descriptor combat audit:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json` describes
the local1.24 RE ELF; native gameplay uses
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

### October4 PDT — repaired fresh-character acceptance and teardown

Committed the shared sparse-authority repair independently as `e9cd382`.
The repaired binary SHA256 is
`8e75a09086c1ec0694be8ab32aa80ed9dbfa28b63d5d9675384da637a7f891f0`.
All 495 tracked non-test implementation/module files compared identically between
that remote build source and the committed tree. Full `go test ./...` and
staticcheck v0.8.1 passed before the build. The regression's combined input
already passed on the old code; split input failed there and passes with the fix.

The same natively created character reselected Guardian after restarting the
server and custom LLVM/LLVM emulator. Its earned rifle and progression were
retained; no DB items, completion flags, sensors or enemy state were written to
advance the retry. This started a new normal mission instance, not a continuation
of the abandoned instance's already-cleared encounter. Native first-weapon proof
belongs to the original fresh run; this retry exercised the repaired later flow.

Travel used measured checkpoints and ordinary trigger crossings. A shortened
bridge route omitted an earlier trigger volume; restoring its original
intermediate checkpoints satisfied the unchanged check. One bounded heading
turn stopped short and was completed with ordinary input after inspection.
The garage 107 volume starts at z 9.0575, above the saved exit landing z 8.9535;
reapproaching from the measured higher floor and walking west passed it. The
reusable route now crosses it before the lower landing. No failed relocation was
blindly repeated and no heading/trigger guard was waived. The original full
route's corner/Divide continuations and this garage correction are retained.

Combat used the earned Khvostov, real controller attacks, guarded player-camera
aiming and one Luna fast/low conversation for this new boot. Captain cover and
shield regeneration made the first short firing attempts inefficient; clearing
supporting enemies and closing around cover resolved the fight. An intermediate
seven-kill count did not establish completion: live squad 12 still held one Dreg.
Final independent native-descriptor decoding confirms nine owned-attacker kills,
zero owned-victim deaths, all groups 8–12 in cleared state 2, and no decode failures.
The fresh Striker had no unlocked super; no talent unlock or super write was
injected. Five bounded player-only vitality loops maintained 100x limits and
refreshed measured damage fractions, with documented gaps between loops. They
retained the same player owner. The last loop stopped on the cinematic lifetime
guard; no stale restoration was attempted after that player lifetime retired.

The repaired retry reproduced the important split packet ordering:
Requested105/flags/load observation in frame 8920, withdrawal in 8921, then accepted Current105
in 8941. Movie29 began in 8970 and retired normally. Native Continue selected City in frame 9131;
both City movies started and retired, followed by automatic Tower selection in 9344
and Current24 in 9415. The helper verified more than 60 seconds of connected Tower
traffic and a playable actor. Subsequent ordinary two-second forward input moved
5.02696 metres; live traffic spanned161.15 seconds after Tower Current, without a
leave during the accepted window. The DB contains one completion receipt, the
normal deferred Arcadia Class Jumpship grant equipped in the ship slot,
`guardian_intro=false`, `first_run_cinematics_played=true`, and completed native
history 40/41. Reward timing was not changed.

Compact evidence, selected handoff bodies without authentication/routing headers,
source equivalence, assistance journals' hashes, first-weapon proof, persisted
state and teardown are in
`captures/rpcs3/analysis/20261004-gameplay-acceptance/guardian-fresh.json`.
Reviewed durable images are `guardian-results.jpg` and `guardian-tower.jpg` in
that directory. The corrected route validates all 87 hops; both focused Guardian
route tests pass. Bulk media, disposable DBs and raw traces remain ignored.

Owned emulator/server/client containers were stopped. All six saved baseline
files and 533 baseline tool files were restored and their hashes verified.
Unrelated containers were untouched. No health, aiming or visual controller
helper remains active. No push was requested or performed.
