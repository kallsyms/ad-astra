**Independent shared presentation review — 2026-10-17**

The TTK worker reviewed the shared serving wrapper and retirement implementation
read-only. The shared worker owned all fixes. Five findings were resolved before
the final combined test run:

| Finding | Correction | Passing behavioral control |
| --- | --- | --- |
| A failed cue followed by reset could lose its transient earned predicate before the wrapper retired it, blocking the outbox in `Effects`. | `preflightMissionPresentation` checks source supersession before activity `Effects`. | `TestMissionPresentationStaleOutboxPrecedesClearedEarnedPredicate` retains a failed cue, clears its earned state, retires it and delivers the following recovery command. |
| Missing native Current was treated as proof that the cue's scene had retired. | Absent/negative Current remains pending; a positive different occurrence can retire the cue. | `TestMissionPresentationColdReadinessDoesNotRetireFirstCue` covers absent Current, incomplete/Ready-only player feedback and successful matching Started. |
| Receipt retirement and `written` sampling could race a late writer already inside its commit lock, rolling back a successful prefix. | Both retirement and written-prefix sampling now occur under the owner's same `Session.mu` used by receipt commit. | `TestMissionPresentationRetirementPreservesLateWrittenPrefix` holds the writer lock, verifies retirement cannot mark the receipt early, then preserves the late written authority. |
| The generic adapter could append carry F4/F33 changes to a presentation burst that intentionally permits only F5. | Presentation commands bypass carry augmentation; ordinary commands retain it. | `TestMissionPresentationDeadOwnedPlayerAndCarryChangesRemainSeparate` keeps the narrative independent and retains the failing ordinary carry control. |
| Interaction readiness required a living player; a posthumous final-boss cue ahead of completion could wait indefinitely. | `missionAdmittedPlayerReady` preserves Current/load/Started/epoch/freshness guards while presentation permits the admitted dead player. Interactions still require a living player. | The same dead-player/carry test discriminates presentation from interaction admission. |

The wrapper revalidates its source under the second session lock before reading
the scene and attaches the guard to the actual frozen writer batch. The writer
does not reacquire the runtime lock. Retirement keeps `storyApplied` separate,
preserves written stages and later matching authority, retires the exact frozen
receipt, and retains deferred constructor demand. The queued-crossing test
proves no old-room bytes reach the writer and a following ordinary command can
still publish. The helper alias forwards the optional ownership argument.

[checks.json](checks.json) records the independently rerun combined source:
518 tests/subtests passed, zero failed; `game` 1.501s and `bap` 8.305s. It includes
all seven shared BAP controls and three durable-game helper controls alongside
the TTK activity/source cases. Shared source hashes and exact test names are
pinned there. The coordinator/shared worker owns the race-enabled and final
whole-repository runs. No blocking finding remained in this reviewed version;
this review does not claim native audible playback or retail queue priority.

**2026-10-17 addendum — cold startup admission**

The coordinator's whole-repository run exposed an additional readiness defect:
arrival narration reused interaction gates (`active`, initial idle Goal and the
restriction constructor floor) after the source scene had already been admitted.
That pending cue could hold its opening encounter and objectives in the outbox.
The shared worker replaced only presentation readiness with a pure inspection
of the admitted primary scene, matching Current/occurrence/reset epoch,
Ready/Started/map/load epoch, authored Current freshness and retained clock world.
Resumed scenes still require the existing completed Goal. Interactions retain
their original active-life/load/floor gates. No command skipping or outbox
reordering was introduced.

The independent read review checked `reconcileAuthoredStrikeScene`, retained
scene observations, actual Current admission and the legacy Lair source route.
Lair admits arrival through exact Current/hash/purge and local controller
feedback; protocol Current also records its player freshness floor. A paused
cumulative scoreboard remains admissible because F5 activation age uses the
sensor publication clock. Missing, unstarted, terminal or mismatched clock
worlds remain pending. Existing in-scene combat fixtures may supply their omitted
bootstrap proof with an explicit nonzero fixture identity; cold-start and
readiness-negative fixtures must retain their actual admission path.

`TestMissionPresentationUsesAdmittedSceneInsteadOfInteractionPrerequisites`
delivers narration with an admitted source while the stronger interaction guard
stays false, including a paused scoreboard. Ten cases in
`TestMissionPresentationRetainsClockAndSourceReadinessGuards` verify that missing
scoreboard/reference/Playing, terminal/wrong-world clock, old player reset epoch,
Current freshness floor, mismatched occurrence/reset and unfinished resumed load
neither publish, consume nor retire the cue.

The same focused command recorded in `checks.json` was rerun independently on
the isolated a3950x checkout after these changes: **195 top-level tests, 533
including subtests, zero failures**; `game` 1.402s and `bap` 9.836s. Exact reviewed
shared SHA-256 values were:

- `mission_presentation.go`: `8c6a138c4cd6f82c6798e92a0f7c590ebd3fa44ec819d81f08ffef57a3401958`
- `mission_presentation_test.go`: `04455324ab089ca4addcd754f18fbbd636a247c61db7d52cdded7b73ebe5a133`
- `mission_interaction_participant.go`: `c4e2195a8c60c385289c5e7408d1aa9f68ee191383004f7ef0895730bc0cfa48`

No blocking finding remained in this readiness revision. The coordinator/shared
worker retains ownership of the complete repository and race-enabled runs.
