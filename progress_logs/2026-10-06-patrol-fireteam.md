# 2026-10-06 — Shared Patrol mission progress

Requested: two admitted fireteam members see the same patrol state; either
member's qualifying kill advances both counters. Verify with two real clients.

Initial inspection: `activityInstance` is per selected account and its four
sockets are one player's streams, not four players. Patrol acceptance, serial
deduplication, projection and reward currently belong to that single launch.
Resource7 discovery and shared Tower admission exist, but generated Patrol
admission is account-isolated. Do not mistake nearby players or client-reported
roster rows for authorized membership.

Work plan:

- [ ] Observe native two-client group launch/admission on the current candidate.
- [ ] Establish authenticated shared Patrol ownership and membership lifecycle.
- [ ] Share acceptance/progress/completion with per-member publication/rewards;
      deduplicate reports without conflating independent players' serials.
- [ ] Cover cross-counting, outsiders, retries, departures/rejoins and cancellation
      with behavioral regressions.
- [ ] Verify two-client native acceptance, kills from both players, matching
      counters, completion and durable rewards.
- [ ] Run checks, preserve compact evidence and restore owned test resources.

Baseline is c4bff44 plus the existing uncommitted Patrol/diversity implementation.
Initial native candidate is the previously passing diversity C binary
4283718e353446e102ab655bd58aaab184807ce17334e45564e68916dd81e259.
Uses custom RPCS3 with LLVM PPU/SPU and the game patch manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

## Verification result — October 6, 2026

**Shared Patrol objectives and cross-counting are absent. No production behavior
was changed during this verification.** The existing solo tests passing must not
be presented as fireteam support.

Source inspection established the complete ownership path:

- `activity.go:selectStoryInstance` creates an account/character-owned launch.
  `generated_mission_binding.go:attachGeneratedMission` and
  `story_generation.go:bindStoryWorld` attach that account's streams. The four
  socket slots represent scenario/world roles, not four players.
- `story_generation.go:handleGeneratedStory` calls `patrolMissionInput` only on
  the reporting stream's launch. There is no fireteam dispatcher.
- `patrol_missions.go` stores acceptance, progress and cancellation in that
  launch; `patrol_scan.go` stores its scan interaction and timer there too.
  `creditKill` requires the report's subject to match the admitted character.
- `story_projection.go:projectStoryCommands` publishes through the same
  launch's sockets. Completion in `flushPatrolMission` resolves exactly one
  account/character from `a.owner` and creates one award.
- `fireteam.go` publishes discovery/joinability; client participation rosters
  do not create an authoritative shared Patrol mission. Generated destination
  admission and world publication remain account-isolated.

Do not remove the incident ownership check to make a foreign report count. The
validating member should submit an owned event to a shared mission, which then
publishes the new state to all admitted members. Merely sharing a destination,
seeing somebody in the Game roster, or subscribing to resource7 is not proof
of fireteam membership.

## Two-client attempt

Candidate C ran on a3950x with two custom RPCS3 clients, LLVM PPU/SPU, separate
profiles, and a disposable DB copied from the existing destination fixture.
No health/super assists or gameplay memory writes were used.

The initial preparation script briefly installed the earlier diversity binary;
it was replaced with candidate C before emulator inputs. The durable evidence
records the actual candidate hash. A stale X99 lock in the owned first client
container prevented its initial boot; the absent display process was confirmed
before removing that lock and restarting Xvfb. Existing menu scripts also did
not handle the second account's first-login settings: screen bounds, selecting
brightness, subtitles and the Eververse prompt were completed through normal
controller input. Selecting a brightness value is required; Circle returns to
the preceding setup screen.

The first client reached Tower Plaza. The second independently selected Tower.
The server advertised the first client as the shared Tower host at 07:42:57 UTC,
then rejected the guest's activity join at 07:43:02 with
`tower join has no peer reservation`; the guest returned to title. This trial
therefore did **not** form a fireteam, enter Patrol as a group, or exercise shared
kills/rewards. The reservation failure's root cause was not established; it is
an earlier validation obstacle, not evidence of the patrol counter itself.

Compact non-secret evidence, source hashes and the three relevant server events:
`captures/rpcs3/analysis/20261006-patrol-fireteam/verification.json`.
Bulk traces, trial DB and screenshots remain ignored. A temporary read-only test
also decoded September 16 native formation rosters: both accounts reported two
members, while the unresolved roster tail fields did not expose an established
leader identifier. No new field semantics were inferred from that alone.

## Required implementation and validation

1. Recover/implement generated Patrol group admission using authenticated
   members and native peer reservations; first diagnose the shared Tower
   reservation failure in this trial. Preserve selection-generation isolation.
2. Give the admitted fireteam one mission lifecycle, with per-member transport
   projections and late-join snapshots. Share acceptance, kill/scan progress,
   completion and the defined cancellation policy. Define departure/rejoin and
   leader-loss behavior explicitly.
3. Scope incident sequence tracking by reporting member/admission. Never compare
   another player's serial to the acceptor's serial or collapse equal serials
   from different players. Check whether native combat delivery can report the
   same kill through multiple sources before choosing its deduplication key.
4. Retain independent publication retries and durable reward receipts for each
   eligible character. A failed peer write must not lose another member's award
   or double-count an event.
5. Add behavior tests for both directions of cross-counting, outsiders, duplicate
   delivery, membership changes, completion/reward retries and scan/cancel state.
   Verify native HUD updates from real kills by each player, followed by matching
   completion and persisted rewards. None of these multiplayer checks passed
   in this trial because they were not reached.

Focused existing checks passed on a3950x:
`go test ./v2/internal/bap -run "TestPatrol|Test.*Fireteam|Test.*Reservation" -count=1`.
The temporary roster-inspection test was removed. No permanent tests were added
that enshrine the missing multiplayer behavior.

Teardown: both owned emulators were stopped through `rpcs3ctl.py`, then the
three owned trial containers were stopped. The prior server binary/start script
and both clients' config/launch files were restored; all six SHA-256 comparisons
matched their preflight backups. Other running containers were left alone.
`git diff --check` passed. Existing uncommitted implementation work was preserved.
