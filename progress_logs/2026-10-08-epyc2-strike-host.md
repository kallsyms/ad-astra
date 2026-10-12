# October 8: additional AMD strike validation host

Prepared `epyc2` as a third isolated Docker game/server pair. The original
configured SSH key was rejected; the user added it, after which the configured
`nickgregory` login worked. No alternative usernames or passwords were tried.

The host has an EPYC 7532, 503 GiB RAM, about 1.4 TiB free disk, and an AMD
`1002:7551` GPU with 32 GiB VRAM. Its existing `llama-server` workload was left
running. Immutable source game/firmware and the custom RPCS3 runtime were read
from a3950x at a bounded rate; no source client profile or live database was
copied. The game copy contains 2,743 files / 18,592,677,606 bytes, excluding two
historical diagnostic EBOOT variants. The accepted ELF matches
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The older Ubuntu 22 runtime lacked appropriate AMD userspace. Added
`tools/strike_trials/Dockerfile.amd` to retain the custom Qt/FFmpeg/SDL/OpenCV
libraries in Ubuntu 24.04 with Mesa 25.2.8. Native Docker enumeration finds
`AMD Radeon Graphics (RADV GFX1201)` / Vulkan 1.4.318. The client passes only
`renderD128`, runs as UID1000, drops all capabilities, and uses independent
writable configuration plus read-only game/firmware mounts. No privileged
container or host display is needed. `launch_amd_client.sh` starts Xvfb and
records enumeration before RPCS3 boot. ImageMagick and xdotool were added after
the first smoke exposed the absent standard screenshot utility.

The local Mac RPCN profile matched an active source client; no unused identity
was available there. The user supplied a private owned-account list and
authorized its rpcn2 identity. Configured it privately, reserved rpcn3, and
confirmed ordinary native signed SignOn before binding the verified identity
to the cloned unlocked account. The schema permits one identity per issuer and
account, so the two local mappings were exchanged atomically without removing
accounts, identities, characters or investment state. Enabled the exact
Dark Below / House of Wolves / Taken King account offers in this disposable
copy. No credentials or private account files are tracked.

The supplied SQLite backup already contained 26 orphan `activity_awards`
receipts whose `game_instances` were absent. Historical attribution is
uncertain; this is an inherited trial fixture issue, not a proved server
lifecycle defect. After coordinator approval, kept the original and a new
precleanup backup, privately archived exactly those 26 rows, checked that they
had no pending reward/stack children, and removed only those orphan receipts.
Foreign-key and integrity checks now pass; hashes of all 46 other data tables
are unchanged, including character, inventory, progression and reward state.

Native setup smoke reached the Taken King title, a rendered level 40 / light 300
Titan, and settled populated Orbit at about 30–32fps. Actual Cross, Circle and
left-stick input worked; PINE reports `NPUB31202` / `01.24` / UUID `16bfd19e`
and custom revision `8c36f4a6`. Both PPU and SPU use LLVM, the log selects the
intended RADV adapter, and RPCS3/QtXCB dependency checks are clean. No assists
were used. This proves the environment, not a completed strike.

The compact nonsecret proof, exact image/binary/source hashes, screenshot
hashes and fixture checks are in
`captures/ps3/analysis/20261008-strike-trials/epyc2-host-setup.json`.
Reproduction and lifecycle commands are in `tools/strike_trials/README.md`.
Next ordinary dynamic target is The Will of Crota (node300).

## CLI restart pause

The native Director selected ordinary Will of Crota node300, level16, exact
selection `08d3e0f7df0f1087ba8ba80f`. Its normal matchmaking search expired after
60 seconds and admitted the client into Forgotten Shore, bubble88. The final
reviewed screenshot renders the first-person weapon, `TRACK OMNIGUL`, and
`FORGOTTEN SHORE`. The instance reached `reach_terrestrial` / `route-11`,
scene epoch1, revision4, with zero kills and deaths. No in-world movement,
Luna driver, assists, encounter completion or rewards were tested before the
user requested another CLI restart. The earlier vehicle-bay problem has not
been reached or reproduced on this host.

Cleared all pad inputs, stopped owned RPCS3 PID1364 through `rpcs3ctl.py`, and
stopped both owned containers. PINE/process status then reported no emulator;
both containers are exited. The existing `llama-server` remains healthy.
Stopped the owned local trace mirror. No Ghidra lease or helper remained.
RPCN rpcn3 remains unused and reserved for a dedicated fourth worker.

Preserved a consistent stopped database as
`server/epyc2-will-paused-20261008.sqlite` on epyc2. It passes integrity and
foreign-key checks. Compact build/selection/scene/teardown evidence is in
`captures/ps3/analysis/20261008-strike-trials/epyc2-will-launch.json`.
The ignored detailed resume instructions are
`.d1/handoffs/epyc2-earth-20261008-cli-restart.md`. Resume with a fresh Director
launch; the paused database preserves evidence, not a cross-process checkpoint
claim.

## Resume after CLI restart

Preserved the paused database and original database/WAL files, archived the old
trace, and cloned the clean unlocked Orbit baseline into the stopped own trial.
Fresh database integrity and foreign-key checks passed. The AMD container
retained an X99 lock/socket whose old Xvfb PID was reused on restart. The
launcher now verifies pgrep/xdpyinfo availability, rejects a reachable display
or a live Xvfb, and only then removes the isolated display’s stale files.
The image already provides both commands; procps is now explicit in its recipe.
The updated launcher restarted successfully, with native title/roster at30fps.
No other host/container/GPU operation was performed. The new Dreadnaught worker
received separate namespace/network/profile/identity guidance and safe read-only
immutable source paths. Earth retains the original172.29.110 trial exclusively.

Native Will300 resumed launch selected the exact ordinary16 identity again.
The first guarded travel replay rejected the250-unit distance limit before
any write. After actual Luna movement westward, the same two measured floor
hops passed every guard and reached the reviewed vehicle-bay ground. No
limit was weakened. The continuous Luna thread was paused, pad neutralized,
and resumed across this supervised travel in the same emulator session.
Combined100x player vitality/refresh and Striker super refills are enabled
with bounded600-second journals; no enemy/progression writes were used.
Linux helper scans initially assumed a root cache log; an explicit
RPCS3_RUNTIME_LOG now selects the observed own profile log while preserving
legacy defaults. Path, health, probe and super tests passed48; earlier
memory/target checks passed17 with one existing NumPy-dependent skip.


### October 9: Will vehicle-bay native stall

The same continuous Luna thread recovered after two model timeouts. Ordinary controller movement advanced to the bay at `[-604.1875,-237.5025,61.5971]`, where all three client streams stopped. The pose and nonzero velocity stayed unchanged despite a real Cross input. PINE explicitly reported running and resume returned unchanged; the renderer continued presenting around30FPS. A scoped, detached native backtrace shows three SPUs in `vm::writer_lock` → `do_putllc` → `process_mfc_cmd` and three in its yield path. Current pause-assisted observations are a diagnostic confound, so the next smallest reproduction removes pause and background assists near the crossing. No defense, terminal event, completion or reward was counted. The compact witness is `captures/ps3/analysis/20261008-strike-trials/epyc2-will-bay-stall.json`; the consistent private DB backup has integrity OK and zero FK violations. No other emulator or host process was changed.

### October 9: unpaused reproduction and public-AI policy self-cycle

The fresh ordinary300/16 run used three guarded measured floor hops followed
by actual bounded controller movement at the same bay. It used no emulator
pause, health/super helper, Luna driver or background memory sampling. All
streams and player motion again stopped. Read-only native GDB captures showed
changing reservation lock bits and the main PPU executing guest00198bf0 through
00198c8c; the earlier SPU stacks therefore did not establish an emulator
deadlock. Main PPU was traversing a zero-handle self-cycle while unlinking a
squad from policy0. Native owner/parent headers identify the exact public
`amb_smpl_pikes01` squad and objective. The verified objective has one selector
but zero policies. The public producer assigned attachment0 unconditionally.
Native0020b7a4 skips this unlink for attachment−1.

Root approved the shared public producer/exporter/catalog fix and regressions.
Regenerated all four catalogs from verified manifest-selected tags; stripping
the new AI metadata leaves every existing scene, candidate and member field
identical. Zero-policy objectives stay detached without suppressing member
demand; valid rows preserve their authored routing index and reset that row.
No emulator lock workaround was created. The separate isolated emulator source
copy contains only the already tracked surface-cycle overlay and was not built
or substituted into a live trial. Native fixed-build retry remains pending.

Compact nonsecret proof:
`captures/ps3/analysis/20261008-strike-trials/epyc2-will-ambient-policy-cycle.json`.
Current contract: `notes/public-world-ai-routing.md`. Raw disassembly, native
samples, screenshots and source tag copies remain ignored. One read-only
Ghidra normalization batch encountered local scratch ENOSPC in
LocalBufferFile/AddressRangeMapDB; output did not identify the scratch pathname.
Read-only changes were discarded and the lease released. No additional
headless run was needed for this contract.

### October 9: isolated routing fix passes native bay crossing

Focused extractor tests passed5; the exact frozen source with the public fix
passed all public-world tests1.685s, including all91 authored scene initializations.
Local Go compilation was abandoned after ENOSPC; its identified temporary
go-build directory was already removed by Go. The bounded6-core remote build
produced serverSHA3d9330a8ba7c19678bb71800444079bde73f289458dfde7c94c1acd98a9a1f42.
The exact source manifestSHA298649d2a57bf1e8ec29d09052c49da253b93345ee65c66b6964a6055a89a5f0
asserts only the public producer and four catalogs changed in production;
the new regression and existing independent fixture are test support.

Archived the stalled own database with integrityOK/FK0, stopped only Earth
containers, and cloned the clean owned Orbit fixture using FK-on session
cascades. Native Director Will300/16 launched again with no pause, player
health/super assistance or background memory sampling for the reproduction.
The same three guarded floor hops passed. Ordinary forward2.5s,
Cross+forward0.7s, forward2.5s crossed the old failure position. Both primary
and current-world streams moved88→72 at1791518857.143, the player settled at
[-600.290466,-241.656357,61.664822], and all streams remained live. The mission
entered terrestrial/indoor_initial with sceneEpoch2. This accepts the shared
routing fix without an emulator replacement or teleport past the defect.

Compact proof: `captures/ps3/analysis/20261008-strike-trials/epyc2-will-ambient-policy-fix.json`.
The reusable approach now includes the measured west-Shore intermediate hop
and explicit Current88 residency. A bounded trace mirror expiry later caused
an evidence freshness assertion to reject before any landing write; renewing
the own mirror restored fresh observations. A subsequent guarded authored
player-spawn trial at map9 row608 settled at[-635.955811,-341.311951,81.400002]
with matching eye height and zero velocity. Only after the bay proof, bounded
600-second player vitality and Striker super assistance began for actual
combat. No kill, terminal result or reward is inferred from either hop.

### October 9: Terrestrial lower-floor combat

The exact authored lower player spawn, map9 group `ea589f46` row368,
passed the normal stationary, owner, physics and resident Current72 guards.
The player settled at `[-616.200684,-333.799835,73.480057]` with a 1.65m
standing head offset. Ordinary movement then reached the lower arena floor
at `[-620.290222,-329.430054,71.347565]`. The route is preserved in
`tools/input_examples/routes/will_of_crota_indoor_travel.json`.

Actual attacks recorded six kills, including matching native clearance of
all four Shanks. The original upper balcony and shots into central cover
were ineffective. A closer authored row1040 hop also passed. A short
L2+R2 input visibly started a blue, third-person Striker cast; subsequent
ordinary lower-floor movement and a close cast raised accounted kills to
eight and consumed two `sq_fallen_initial03` members. This proves the
current control mapping and real combat, not the complete defense or strike.

The same Luna conversation was retained across bounded harness stops.
Repeated stationary fire and distant casts were stopped before supervised
close-range controller movement. Player health/super assistance is bounded
and renewed only after the previous helpers completed, with separate
`will-public-health-{2,3}.jsonl` and `will-public-super-{2,3}.jsonl` journals.
No enemy health, sensors, quota values or terminal counters have been edited.
Compact partial proof:
`captures/ps3/analysis/20261008-strike-trials/epyc2-will-terrestrial-combat.json`.

### October 9: indoor defense clears; outdoor defense starts

Close ordinary movement and real Striker casts cleared all eighteen initial
Fallen and twenty mandatory Hive, reaching 38 owned kills and zero deaths.
The unchanged source-derived enemy helper accepted exact three-pool
`80cd0142`/`80cd014b` and five-pool `80cd045c`/`80cd093f` contracts.
Together with the earlier `80cd059b`/`80cd02c7` enemy, seven enemies received
strictly positive remaining body fractions of 0.01. Each journal changed only
the two body storages and preserved every other pool; real attacks followed.
The armoured Hive were visibly Knights on raised platforms, not an established
flight behavior. This clarifies earlier informal position descriptions.

A replay to an already measured west floor returned a post-write posture
verification failure. The unverified receipt was retained, no write was
retried, and a fresh read-only root/capsule observation confirmed normal
paired positions before actual approach, jump and attack finished the wave.

The final indoor stage consumed twelve quotas and advanced naturally to
`outdoor_initial`, but only five further owned kills were reported (43 total).
Captain/stealth/early Hive allocation and lifecycle history is saved for a
separate read-only audit; quota clear alone does not prove every member appeared.
An exact authored outdoor player spawn, map9 row176, passed the normal
Current72 residency and stationary owner/physics guards. The outdoor enemies
are visible and actual combat continues. Final boss, results and rewards
remain pending. Updated compact evidence:
`captures/ps3/analysis/20261008-strike-trials/epyc2-will-terrestrial-combat.json`.

### 2026-10-09 Will outdoor initial defense

The same fixed-build run reached56 owned kills and zero deaths. Twelve ground Fallen cleared through actual close attacks, then lower sniper66 cleared through sustained L1+R1 fire from previously traversed ground at(-648.109558,-290.153320,81.394669). Exact positive body preconditions preserved other pools; three compact receipts and their differing terminal status are retained in captures/ps3/analysis/20261008-strike-trials/epyc2-will-terrestrial-combat.json. Elevated sniper65 remains alive above the canopy. Missed/occluded primary and heavy-machinegun shots do not establish a damage or spawning defect. Authored row176 and row320 support passed native guards but their covered interiors did not supply a clear firing lane.

The final-indoor twelve quota consumptions versus five owned kills were independently reconciled as seven NPC combat terminals plus five player kills, with zero demands following native clear. See captures/rpcs3/analysis/20261008-strike-trials/will-final-indoor-allocation-audit.json. No mission spawning change was made.

### 2026-10-09 SABER factory identity preparation

fallenSaberDefinitionFor now captures the selected installed node and manifest level; default285 remains36. A focused isolated copy of the accepted public-routing source with only fallen_saber.go and fallen_saber_variants_test.go overlaid passed the new factory/admission/completion/checkpoint and independent authored-checksum tests in1.126s on epyc2. Nodes72/280/285/287/319 retain exact selections and levels42/36/36/40/41. No live binary or permanent registration changed. Quest286 remains separate pending its exact Sleeper objective39032/1921936865, distinct from discovery39069. Shared integration remains the coordinator’s subsequent check.

### 2026-10-09 Sleeper mapping correction before registration

Independent read-only queries of the exact public manifest found raw39032
(The Sleeper Simulant) describes Return to the Tower. Objective1921936865 has
contentIdentifier `r1_s4_quests.epl5.visit_banshee_reliquary_complete.banshee`,
not a strike completion identifier. A provisional exact286 completion credit
and its self-derived tests were removed from shared source and the isolated
remote test copy before any registration or deployment. Passing those tests
was not semantic evidence. Raw39031/objective2094613315 instead names
`r1_s4_quests.epl5.reliquary.activity_complete`, while its item name/description
refer to The First Firewall/Vault RAS-2; this still needs the package join.
Discovery39069 remains independently joined and separate. No Weapon Frame,
quest successor, XP or Banshee turn-in policy was invented. Compact evidence:
`captures/ps3/analysis/20261008-strike-inventory/saber-sleeper-quest-binding.json`.

The ordinary SABER test now also rejects stale-generation bound zero after a
terminal incident, and verifies credit appears only after matching final death.
Will's frozen runtime remains unchanged, at56 owned kills/0 deaths with the
upper sniper pending geometry-supported access.

### 2026-10-09 Exact Sleeper strike step joined independently

A manifest-gated extraction of 80a62f5e/5f/60 verified three tags and two blocks
with zero issues. Director group723d4afd in80a5e244 contains only node286;
its state3 flag0e14 maps uniquely to objective680/hash2094613315/selector794,
target1. Active raw39031 item80a62f5f owns objective680. Parent80a62f5e orders
39031 at100 and39032 at200. The later step's objective681 is Banshee return.
A contemporary Bungie forum walkthrough (last edited2015-10-09) also describes
the special SABER quest as investigating Vault RAS-2, corroborating the otherwise
confusing final-manifest display text.

The implemented `saber.sleeper` policy requires exact activity31a01db8, owned
raw39031, earned completed state and a persisted command. It uses existing
quest-credit receipts, keeps discovery39069 separate, and grants no reward or
automatic successor. Independent package-fixture derivation plus wrong step39032,
wrong activity/hash, incomplete state, missing outbox, idempotency and unchanged
inventory/XP tests pass. Remote frozen-public-routing base with only owned leaf
changes: game0.266s, BAP1.226s, DB0.483s, investment0.194s. The live Will binary
remains frozen; quest286 remains unregistered pending ordinary native readiness.
Compact proof: `captures/ps3/analysis/20261008-strike-inventory/saber-sleeper-quest-binding.json`.
Guide: https://www.bungie.net/ne/Forums/Post/159209688 .


### 2026-10-09 Will native wipe exposes independent release sources

One source-qualified upper collision candidate applied but failed the unchanged
settle guard: requested root95.98, observed root95.647842. The receipt remains
unverified; no retry, tolerance change or landing pass followed. At
1791529054.716525 the client reported the owned death serial4da18288, with empty
attacker identity and no applied-hit tags. That does not independently identify
a kill volume or establish the geometry as the cause. Native statistics are now
56 owned kills and one death; the upper sniper remains uncredited.

The server published the wipe countdown and reload. Native C15 then reported
reset1/transition1 for Current72, followed by C20 source9 and independent C19
source0. The frozen server rejected C19 with `invalid checkpoint release mask`
and closed the primary at06:57:39.073Z. Replacement primaries join but the client
remains on Darkness/reconnect; no retry event persisted. A consistent read-only
SQLite backup preserves the earned run on the owned host. No emulator freeze is
claimed, and no server/client reset has occurred.

The narrow checkpoint fix parses valid source masks before intercepting them.
Independent slots go through the existing authority handler; they cannot extend
the owned checkpoint mask, advance its lifecycle or withdraw its Current. The
captured native regression and existing checkpoint suite pass remotely1.937s.
Owned C20-only readiness remains under native review because abandonment is
optional; this static pass does not establish complete native wipe recovery.
Compact durable witness:
`captures/ps3/analysis/20261008-strike-trials/epyc2-will-wipe-release.json`.

SABER now calls the reviewed shared required-carry recovery only at the end of a
native batch, with seraph_carry selected only in its required carry phase.
Behavior checks retain earned coolant, reject initial absence/live drops/stale
sequences, require prior same-generation live proof, prevent duplicate requests,
and let a same-batch earned deposit win in both record orders. No common carry
code or current frozen Will binary changed.


### 2026-10-09 Reviewed checkpoint release build and fresh Will trial

The previous Will run ended on the native inactivity return to Orbit after
the independent-source checkpoint error. Both owned containers, all assists,
and the old trace mirror were stopped; its original DB, binary and traces were
archived on the owned host. The final consistent backup remains integrity/FK
clean with 56 owned kills and one death. No full checkpoint recovery occurred.

The reviewed fix retains source separation and makes same-source C19 optional
after validated owned C20 and the existing same-operation readiness checks.
Late new bits before reacquisition receive a separately frozen purge. Duplicate
bits and old-operation fragments after reacquisition cannot purge new entity
allocations. Unprepared failures restore the unsent mask; prepared failures
retry the same delivery and epoch. The event0x15 callback registry join remains
unresolved; exact producer and next-epoch purge-consumer exports are preserved
in the checkpoint-release artifact. These are static findings, not a native
recovery pass.

The accepted 10c4 integrated source/manifest7822 was copied and all 1,711 parent
files verified. Only nine reviewed checkpoint source/test/fixture leaves were
overlaid. Full BAP/game/wire checks passed 48.889s/20.528s/0.032s and the build
passed. New binary40358baf5542f3275a6c647ed6df158bcbac614ac115edd9d21d463a0cf048c3,
source manifest e354bac6d967b5908a58f27fc90155202ff152cfba4157ce255407ba9aaf5e5e.
The exact manifest and validation are tracked in
`captures/rpcs3/analysis/20261009-earth-checkpoint-build/`.

The new fixture removed nine old runtime activity sessions plus their three
dependent resource-sequence rows. An initial FK assertion caught the dependent
rows before deployment. All other table hashes, including rewards, inventory
and progression, remain identical; integrity is ok and FK check empty. Exact
reset proof is in the build directory. No source account or other trial changed.
The unchanged custom RPCS3 be149 now boots under own PID43, LLVM PPU/SPU and the
same AMD container. Fresh ordinary Will300 launch and a targeted real wipe are
next; no SABER-specific new leaves were included in this runtime.

### October 9: auxiliary leave during the native wipe

Ordinary Will300 on binary 40358 selected 08d3e0f7df0f1087ba8ba80f and reached
Current72/Terrestrial without the previous public-AI freeze. Known travel and
the lower authored floor passed the existing guards. No assists were active
when a real Fallen attack killed the player; the combat decoder independently
validated the owned death, NPC attacker and terminal tags. State was 0 kills,
1 death. The full closed trial and consistent clean backup remain ignored on
the Earth host, separate from the earlier56kill run.

The captured wipe sent auxiliary C0e at1791533183.2879715 then an empty
source9 C20 less than a millisecond later. C0e had correctly retired the core;
the following admission check raised `destination lost its admitted owner`.
Auxiliary closure canceled the primary checkpoint, so the later generic
S17/C1a/S18 exchanges cannot be called checkpoint completion. The compact
schema-only witness is
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-leave-drain.json`.

The reviewed fix captures a bounded departure identity before C0e and installs
it only after complete leave publication and retirement. Only a fully parsed
empty C20 for that old source can drain; rejection invalidates the exemption.
Expected closure preserves the live primary checkpoint. A real C03/account/
lease admission regression also exposed the deterministic nil-old-core rebind
failure. Its narrow replacement path verifies the fresh lease and original
same-operation identity, then binds a fresh core without inheriting authority,
seed or clock. Cancellation/rearm/replacement invalidate the old receipt.

Full isolated BAP/game/wire checks passed 38.529s/17.552s/0.008s and build passed.
Binary 9a1ef3d719281e0c43114b8f0a2700659da0e8955c3e8532bc96a03405bbb5e0,
manifest 0bdc000fa9c9b435887f105839e2d8214c583df448bfe6abdb08d3cf14c19d2d.
Exactly seven source/test/fixture leaves differ from the frozen40358 source.
Provenance is tracked in
`captures/rpcs3/analysis/20261009-earth-checkpoint-auxiliary-build/`.
The stopped prior trial was archived and the same clean unlocked fixture
copied into this own session; all table hashes remain identical, integrityok,
FK0. Other hosts and the Dreadnaught session were untouched. Fresh native wipe
and auxiliary replacement remain the acceptance boundary; no gameplay pass
is claimed by these static checks.

### October9: correction of the peer-leave lifetime model

The9a1ef3 ordinary Will300 run reached Current72 and strict lower-floor travel,
then an actual unassisted NPC death (0kills/1death). Auxiliary C0e and empty C20
passed; the primary delivered its checkpoint S18 and acquired its source. The
same auxiliary transport then sent C15 Requested72 atframe1358 without C03.
Our departure-only guard rejected it and its close canceled the checkpoint.
This is partial purge evidence, not wipe completion. Consistent stopped-copy
backup SHA bb90b17850755e651edad1b30c190ee34653f18a4424a621682070c22001682a is
retained privately on epyc2; integrityok/FK0. Both owned containers are stopped.

The previous section's phrase "correctly retired the core" was an interpretation
that the new native sequence disproved for this reset. Bounded native producer
RE shows C0e and C15 share selected-account+df0 and C0e does not destroy account
or transport authentication. Exact safe schemas/native bodies are in
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-reload-control.json`
and `peer-leave-control-lifetime.json` with its native-export sibling.

The revised production model preserves the authenticated service lease while
replacing withdrawn peer state. Old sensed/controller state is dropped, pointer-
bound queued receipts retire, and framed epochs/clock stay monotonic. Source and
membership withdrawal uses a frozen existing publication receipt. Requested-only
C15 remains preload; primary delivered purge/acquisition plus actual committed
Current and completed new source publication gate gameplay. Real socket loss
still cancels; old close/fresh-auth replacement exceptions have been removed.
Meaningful tests cover captured same-socket C0e/C20/C15, foreign/stale inputs,
failed old-publication drain, frozen failed withdrawal retry, canceled waiter
with completed writer, failed Current publication and old queued callbacks.
Full relevant BAP/game/wire checks passed38.603s/18.147s/.031s on the isolated
40358/e354 parent overlay. Native same-socket recovery remains pending.

The final review also retained C13's allocation reservation bitmap by value.
It belongs to the same authenticated manager, not sensed peer authority; starting
it empty would regrant still-reserved entity slots. An independent two-reservation
fixture followed by real C13 proves allocation of the distinct intervening slot.
Focused tests pass2.015s; the final full BAP suite passes39.062s and build passes.
The unchanged game/wire source passed18.147s/.031s in the preceding combined
check. Exact binary9fb03a91e4938c4db6b2080fc0a9cab12e3101e21f17945a359824ad7b75ff8a,
manifest7e1e9f3a1cc016c6d84fc7543589c308523307efa33df124df335cefa884f21a;
all13 changed/new leaves against40358/e354 are reviewed source/tests/safe fixtures.
Provenance: `captures/rpcs3/analysis/20261009-earth-peer-reload-build/`.

The stopped9a1 trial was archived intact. SQLite's consistent backup copied the
same clean fixture into the new disposable DB with every table hash identical,
integrityok/FK0. A root-owned old trace directory required only a scoped sudo
move into that owned archive; no source account or other session changed. The
unchanged custom emulator now boots PID35 in the same LLVM/AMD configuration.
Fresh ordinary Will300 and a targeted actual NPC-caused wipe are next.

### October 9: authenticated membership acknowledgement during peer reset

The reviewed 9fb03a91 / 7e1e9f3a build launched ordinary Will300 through the
Director with exact selection 08d3e0f7df0f1087ba8ba80f. All three approach hops
passed, actual vehicle-bay movement admitted Current72 on both connections,
and the previously validated lower-floor route passed. Assists were off. An
independently decoded NPC attack caused the owned death at frame1594; the
wipe screen showed zero player kills. The primary emitted S18 and source
acquisition, but the auxiliary acknowledged withdrawn membership with C24
body 0000000f before any C15. Our withdrawn-peer gate rejected that control
message and closed the transport. This is not a completed wipe or respawn.

The safe schema sequence and independent owned-death report are preserved in
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-membership-ack.json`.
The stopped consistent DB backup has SHA256
988f0f2b202d7f2fed4d86cc8b22d8bda83c0481a937044612f0646278255fb0,
integrity check ok and no FK violations. Only our Earth containers were stopped.

The next fix audits the entire existing generated selected-account switch,
separating authenticated bookkeeping from scene publication and gameplay
mutation. C24 only records a bounded membership revision; C16 identity, C2f
telemetry, C30 inspiration metadata and C13 manager reservations keep their
normal admitted-owner handlers. Heartbeat, keepalive and refresh requests must
not publish a retired scene. C06 and incidents must not mutate sensed/mission
state until the owned Current reload commits. Source release/reload controls
remain bound to the same checkpoint operation. Tests and review are pending.

The semantic control audit and exact four-Go-leaf patch were independently
reviewed with no remaining static blocker. The active/canceled control table
includes every existing generated bookkeeping handler, retransmitted C03 and
manager C13 reservations. It preserves normal malformed/foreign/unknown
rejection and separates all release-mask paths from ordinary bookkeeping.
Focused tests pass 3.385s; full BAP/game/wire pass 40.430s/18.670s/.008s; build
passes. Binary 1512d0b2bee67c973b52fcf254c189770e7187712d6a305443f2cdf0c447bf03,
manifest ac42b777deee387415ad61b553f1679873691c72f571688d8b376d387eebd59a.
Provenance: `captures/rpcs3/analysis/20261009-earth-peer-control-build/`.
The failed native run is archived; the new disposable DB is a consistent clean
fixture copy with all 48 table hashes unchanged. A fresh ordinary Will300 run
is booting under the unchanged custom LLVM emulator. Wipe recovery is pending.

## October9: scene withdrawal must retain the admitted replication view

Binary1512 ordinary Will300 launch and Current88→72 crossing passed with the
unchanged custom LLVM emulator. The source-qualified lower-floor hop passed;
actual unassisted NPC attacks caused an owned death at1791540884.9816258
(frame934, attackerf0b819f4, zero player kills). Auxiliary C0e, empty owned C20,
primary purge/acquisition and auxiliary C24 followed. The auxiliary then closed
at1791540889.510 without a server handling error. No respawn or wipe pass.
The schema-only fixture is
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-recipient-reset.json`.
Both owned containers were stopped; no controller/assists remained active.
The final consistent backup is private ignored hostpath
`server/will-peer-recipient-reset-final-20261009.sqlite`, SHA256
`db83269bc5b4bb1e98dc1343a7ac986303164bcffc33421d651a7bdd40c41839`,
integrityok/FK0. The original trace and failed run remain preserved.

Decoded native preleave S0b revision13 has masks1/1/1. Fresh-core withdrawal
revision14 changed only the third admitted mask to0 in addition to retiring
scene references/members/load. Independent native consumer tracing proves that
recipient=false destroys an enabled replication view through
0091ffa4→0091f5d0→0092d398; no direct TCP-close instruction was established.
The production correction clones the admitted manager ledger and clears only
scene membership. PeerWithdrawn, fresh-core receipt retirement, sourceS05
withdrawal, input guards, framing epochs and C13 reservations remain intact.
The captured preleave→withdraw→Requested→Current regression passes with
recipient0/unrelated-bit/deep-copy and lost/ambiguous ownership negatives.
Focused isolated1512+two-Go-leaf+fixture tests PASS3.503s; broader checks and the
next same-transport native wipe remain pending.

The exact recipient-ledger overlay passed full BAP40.730s/game18.909s/wire.008s
and build. Independent source/fixture hash review found no remaining static
blocker. Binarya14e924e118f094adf42563467af4fcf99e26c614f9d169a5428d290d882dfe5,
manifest2e9fbce196eea29e69f98d6e5f98d315a9e1785bacbc83947779e5cba920c2be
(1722files; exactly two Go leaves plus the safe native reset fixture differ
from1512). Durable provenance is
`captures/rpcs3/analysis/20261009-earth-peer-recipient-build/`.
Only the Earth containers restarted after preserving the failed1512 archive
and resetting from a clean consistent fixture; all48tablehashes are unchanged.
Native same-transport wipe continuation remains pending.
