# Mission death accounting — October 15, 2026

The Results audit preserved one owned native death in each of The Black Garden
and The Garden's Spire despite saved Results 26/0/0 and 63/1/0 (kills, precision,
deaths). This work fixes the shared death ingress without assigning ambient
managers authored mission, kill, quest, or checkpoint authority. Working HEAD
is `621ca384`; existing Guardians Linked and other concurrent edits are preserved.

## Evidence and diagnosis

`progress_logs/2026-10-15-hud-audit-results.md` and
`notes/hud-presentation-audit.md` provide the original screen, decoded event and
continuation review. Both exact native death bodies have tags
606/1165/1662/2658/2184 and owned victim `2000000011f35ec8`. Black Garden frame 4012
is on public connection 3, serial `1c4a3192`, payload SHA256
32458152c8be60df3d132f4c9e5ed631a41b8cadd752ca653579323bc4c66047.
Spire frame 1433 is on connection 2, serial `262bfa01`, complete incident-body SHA256
fd6048fd64060b7e8ed5b70f8f79746c20758f1ebd1634bbc2ce436dd9ade5cf.

The current source has a reproducible routing gap. Public scenes with only a
primary player binding need no authored mission socket (Black Scablands 8 and
Spire Barrens 144). Their ambient manager enters public events and the unscripted
quest observer, which rejects scripted missions, bypassing mission statistics.
The classifier, durable JavaScript death increment and Results 20/22 projection
already work for admitted events. Original exact C03/service lease roles are
unavailable: the durable compact exports intentionally omit service/auth
headers. Historical routing causality remains a source-supported inference.
Black's later earned restores preserve the original zero; Spire has no such
restart, so restore policy does not explain its omission.

The small hash-locked fixture at
`testdata/research/rpcs3/analysis/20261015-mission-death-accounting/native-player-deaths.json`
extracts six byte-identical safe bodies from the reviewed exports: Black
spawn 675/death 4012/respawn 4076 and Spire 465/1433/1677. It records original source
paths and compressed hashes. Current tests construct fresh authenticated leases
around these bodies; they do not claim to reconstruct omitted original leases.

## Implementation

- `story_generation.go` invokes a separate death-only observer on an unbound
  ambient manager. Its existing public-event and unscripted quest paths retain
  their own admission and authority.
- `mission_death_input.go` joins that source to the live primary's exact scene,
  account, character, selection, catalog and Ready/Started player observation.
  Both services must retain their current authenticated leases. Closed,
  withdrawn, uninitialized, pending-load, different-scene and stale-generation
  sources contribute no death.
- `mission_stats.go` gives personal statistics one durable receipt scoped
  to the primary's immutable C03 admission and activity generation plus native
  player-producer serial. Primary, authored auxiliary and ambient copies share
  that statistic receipt. Attached streams separately retain their original
  `combat.report` receipts and solo/personal failure effects, with a trusted
  server-created `statisticsRecorded` flag to avoid recounting. Already attached
  adapters keep their established combat admission contract; the stricter scene/lease join applies only to the new
  unbound ambient observer. Socket identity, scene handoff and transport retries cannot
  create another count. Legacy cores without a primary admission identity retain
  their existing receipt path.

A serial is an identity, not a freshness highwater. A first delivery delayed
until after respawn still belongs in historical activity totals. Native
spawn/respawn reports do not clear death receipts or require a new witness;
there is no guessed death-nonce/life-field meaning or timer-based admission.
The ambient observer rejects retired leases; existing attached adapters
retain their own admission guards. Primary C03 identities scope serial restarts. Kill
serial restart handling and quest acquisition rules are unchanged.

## Verification status

The coordinator's remote focused BAP suite passed (23.310 seconds), and focused
PostgreSQL death/ambient/auxiliary tests passed (15.713 seconds). Staticcheck
v0.8.1 passed across the source tree before the final Guardian compatibility
correction; final full-tree validation is coordinated separately. The regressions cover actual generated-story dispatch,
primary/authored/ambient duplicates, no-spawn-witness admission, respawn-before-
first-death order, publication failure/retry, persisted event receipts,
save/reopen, owned F15 death 20/22 projection, and ownership/scene/lease negatives.
The publication retry test requires the real durable increment and pending
projection to survive a failed send, then drain once without incrementing again.

Native reservation: epyc2, independent 246 network, profile and DB at
`/home/nickgregory/d1-mission-deaths-20261015`. The initial DB is a consistent
copy of the qualified unlocked clean Orbit baseline, with no game instances
and no death-counter mutation. Its RPCN identity is used sequentially after the
Last Rites owner releases it; no concurrent login or third GPU client is allowed.
The approved boundary is one ordinary public-area death, persisted deaths 1,
real respawn, the same native F15 deaths 1, unchanged reward state and normal
exit. This does not require replaying a whole mission or claiming a new visible
Results screenshot. Native validation has not started yet.

The first full-suite run caught an actual compatibility regression: Guardian
uses a generated selected-account core with its separate native admission
lifecycle, so applying modern story readiness to every attached source dropped
its owned death. The correction preserves established attached-adapter admission
and only shares the canonical receipt. Both unchanged native Guardian cleanup
fixtures are required in the final validation. No fixture readiness was altered
to make the stricter guard pass.


The further authority review found a real ordering hazard in a single shared
`combat.report` receipt: an ambient-first event with solo/personal false could
suppress the primary's later solo wipe or personal death effects. The final
split above avoids it rather than treating every death-stat observer as a
mission authority. S.A.B.E.R. semantic regressions establish that the ambient
statistic leaves its Warsat download running, while the later primary's solo
death pauses it and interrupts the encounter without another death count.
Crota's established Finale combat setup separately verifies personal party
Oversoul creation and solo interruption, with neither effect authorized by the
ambient statistic. These semantic tests passed remotely (0.452 seconds).

The common statistic handler initializes every numeric counter, including
primary, so death-before-first-primary-kill cannot make a strict strike counter
nonnumeric. It freezes totals at `completed=true` or `postgame`. Modern authored
missions set completed at their mission-complete/complete transitions. The older
Lair additionally retains its ready-handshake and mission_complete guard.
Guardian, Restoration, Dark Within and Warmind retain their original window
until postgame; their pre-Results phase names alone do not imply a new freeze.
Raw native payloads never supply the internal statisticsRecorded flag.

Publication failure after the shared statistic commits returns before the
attached authority event. Replaying the same report drains its existing stat
receipt, then applies the still-unseen authority receipt. Both statistics and
failure effects therefore remain retryable independently; neither is inferred
from a successful controller command or from a restored counter.

## Native bounded acceptance — October 15, 2026, 18:24–18:48 PDT

The later status supersedes the earlier reservation note: native acceptance is
complete. Candidate 2 was built from the coordinator's sealed exact source,
server SHA256 `55f4ef7b4677b907723dbf6988be7aa1fa66264b26411dece12870c91e7e0c8b`.
Its focused BAP/game suites and full `go test ./...` passed; the coordinator also
reported candidate 3 full-suite and staticcheck success, with the same death
implementation. Final integration checks remain with the coordinator.

The trial used the independent epyc2 246 network and disposable DB/profile above,
with sequential RPCN `RPCS3_3c8hMRy3CA` after Last Rites fully stopped. Both LLVM
recompilers and the custom qualified emulator were used. The runtime executable
SHA256 was `1f2f79e7c0af5f837973f7a8ca39742b4baa04624766ce08983377adebc80c25`;
the game ELF was `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
with provenance at
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No activity/death/progression counters were edited. The initial consistent clean
Orbit DB copy had no game instances. Native Director launch selected normal
The Garden's Spire `088089b69d0510f4b3a6a406`; primary connection 1 and ambient
connection 2 actually admitted Current 144, with BREACH THE WARBASE visible.
Before death, revision 7 persisted Barrens and all four statistics zero.

The checked-in bounded route is
`tools/input_examples/routes/mission_death_public_barrens.md`. One continuous
Luna fast/low conversation controlled the entire in-world session. A short
ordinary search found no reachable enemies or safe visible drop; it stopped
without a death. The supervisor normally equipped the character's already owned
Gjallarhorn. Heavy ammunition was empty and no Heavy Ammo Synthesis was owned.
The existing opt-in `rpcs3_ammo_assist.py --fill` then made one guarded reserve
refill with a fresh journal. Its first attempt failed before writes because the
runtime-log cache environment differed; pointing it at the actual owned profile
log restored the original ownership/generation checks. It filled equipped
primary/special/heavy reserves to observed capacities, with heavy 0→5. There was
no maintenance loop, vitality/super/teleport/enemy/health/counter write. Native
Square reload and one close rocket shot caused the sole actual death. This is
an ammo-assisted statistics probe, not an unaided combat claim.

At 2026-10-16 01:41:12.214336 UTC, ambient C12 frame 1827 reported tags
606/534/1662/2835/2184, serial `72b6c34e`, owned subject, attacker and victim
`2000000011f35ec8`. Incident-body SHA256 is
`2dc6d96441233320ffa706caef3cf6e29d6352d6d72fc3dbb22e33171d26ab0b`.
The visible screen showed GUARDIAN DOWN / Misadventure. The visual harness
correctly stopped at its camera guard; that exception was not the acceptance
receipt. Before respawn or process restart, SQLite revision 9 independently
persisted deaths 1/kills 0/precision 0/primary 0, pending empty, interrupted false,
phase travel and scene Barrens. There was exactly one combat.death-statistics
receipt and no authored combat.report from this unbound ambient observer.

Primary S05 frame 1828 at 01:41:12.218299 UTC published the full 23-float F15
scoreboard, with deaths at both indices 20 and 22 equal to 1; all other values
were zero. Displayed Square respawn produced a new native spawn report at frame
1976 and restored playable camera 4. The same Luna conversation then performed
one actual one-second walk: independent read-only pose changed from
[739.911,-391.016,25.965] to [737.307,-393.611,25.729]. A first driver response
incorrectly attached movement to done, which the harness does not execute;
its missing input journal/unchanged pose were rejected, and the continued
conversation supplied the actual input and changed view. After respawn the
scoreboard's clock-only sparse F15 delta (frame 1996) has reset false and no
player vector, retaining the previously published deaths 1; it is not a second
full statistic vector. SQLite remained revision 9/deaths 1 throughout.

Normal Ghost Return to Orbit, held Triangle four seconds and released, produced
actual departure and settled ship/SET DESTINATION. Opening Start after arrival
also showed the responsive character UI, then closing restored Orbit. Activity
awards, pending activity rewards/stacks and reward progressions remained zero;
weekly award claims remained the two inherited receipts. An Early Days current-
conditions claim occurred at 01:24:44 UTC during title/selection, nearly sixteen
minutes before the death; it was not caused by this observer or an activity
completion. Ordinary weapon equip remained only in the disposable trial DB.
A cursor helper attempted optional equipment restoration in Orbit, misdetected
gear icons, and was stopped without selecting anything; it did not affect the
completed death/respawn/exit acceptance.

Compact safe evidence is
`captures/rpcs3/analysis/20261015-mission-death-accounting/native-receipt.json`,
with hashed Guardian Down/respawn/Orbit JPEGs, exact C12 and F15 bodies, decoded
ownership/statistics, before/after persisted state, actual movement timing,
and the guarded ammo journal. Raw service/auth envelopes, full traces, DBs and
profile remain private ignored state. A new visible mission Results screen was
not rerun: existing Results column mapping plus exact production projection
regressions cover that boundary. The probe does not claim a new mission clear.

Teardown stopped only the owned 246 emulator/server containers and the local
trace tail. `rpcs3ctl.py stop/status` reported no remaining RPCS3 process in that
container. No helper loop or controller remains active; the Warsat/other trials
were not touched.

## Ambient native replay test barrier — October 15, 2026, 18:52 PDT

The coordinator's later full integration run exposed an intermittent preexisting
ambient loot replay-test failure; ten isolated repeats passed. The fixture has
an earlier native ambient terminal kill at frame 2500 before its measured
allocation reports 2501/2504. Its fixed 500+20ms sleep after C03 assumed that the
asynchronous auxiliary initializer had written by a timer deadline. Under full-
suite scheduling load, a late initializer can reject the earlier source, moving
its ordinary combat-quest acquisition into the later reports. A combined quest
acquisition legitimately takes the full inventory publication path, whereas the
test expects allocation-only field 10. Relaxing that assertion or modifying
production mutation policy would conceal the setup ordering error.

`quest_ambient_combat_test.go` now waits for the exact auxiliary initial-
publication batch's completed `writeMessages` receipt before replaying the next
native input. It neither synthesizes Published/readiness nor changes captured
packets. Fresh primary admission does not owe this auxiliary baseline and does
not wait. A deterministic delayed-writer positive case holds the actual initial
batch, verifies it has not reported a completed write, releases it, then waits
for the real receipt before the unchanged fixture. The existing ownership and
narrow allocation assertions remain; failure output contains bounded child
metadata rather than full inventory byte arrays. Remote repeated validation is
coordinated separately before final integration.

At 18:55 PDT the coordinator reported the corrected ambient replay regression
passed ten exact repetitions in 81.511 seconds
(`candidate5-ambient-repeat.log` on the remote build host), including the held-
writer case. The final combined candidate 5 full suite is being run by the
coordinator. There are no production death changes after the accepted native
candidate 2; candidate 5 adds only this deterministic test barrier in this lane.
The coordinator independently verified the native artifact hashes and Guardian
Down image and accepted the bounded native death lane.
