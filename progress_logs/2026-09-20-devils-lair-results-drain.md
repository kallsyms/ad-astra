# Devils' Lair results drain mutex correction — 2026-09-20

Static review of root `813c8a6` found a deterministic ending deadlock:
`activityInstance.drain` calls `game.Instance.Drain`, which holds the game
mutex throughout its delivery callback. Both `completeMission`'s
`results.prepare` and the `activity.results` projection called
`projectDevilsLair`, whose completion-marker validation called `game.Snapshot`
and attempted to acquire the same mutex. The XP/history transaction could
already have committed before preparation blocked. No live ending was needed
to establish this Go locking defect.

The adapter now binds a projection closure to its existing pre-drain snapshot
and passes that closure through completion. Direct callers retain their normal
snapshot acquisition. Marker validation, authored end phase8, controller bytes,
reward policy, game handlers, and the runtime's outbox mutex are unchanged.
No held boss-routing candidate is included.

`TestDevilsLairDrainCompletionAndResults` seeds only the starting state and
executes the production Devils' Lair boss-clear/countdown handlers, actual
`a.drain`, SQLite awards, and acknowledged outbound batches. It checks ordered
countdown/results controller states7/8 and end phase8, empty delivered outbox,
2200 XP only once, duplicate-event suppression, and rejection/retention of a
results command without the persisted completion marker.

Validation used an isolated a7950x RAM workspace copied from the existing
fixture-equipped validation tree, with **current root v2 source** overlaid.
No emulator, controller, live server, or NPC state was accessed.

- Before fix: all three cases (`completion`, `results`, `missing-marker`)
  hit their explicit two-second drain deadline. Test process exited normally
  in6.125s; no unbounded hang.
- After fix: focused regression plus existing Devils completion/postgame and
  generic results-countdown retry tests passed in0.203s.
- Command: `GOCACHE=/dev/shm/devils-u-validation-cache GOTMPDIR=/dev/shm
  GOTOOLCHAIN=auto go test -p 2 -ldflags=-s ./v2/internal/bap -run
  'Test(DevilsLairDrainCompletionAndResults|DevilsLairCompletion|DevilsLairPostgame|MissionResultsCountdown)'
  -count=1 -timeout 60s`.

Integration: preceding worktree commit1895558 is a **local-only baseline** of
three current root files; do not cherry-pick it. Cherry-pick only the following
focused fix commit. No capture overlays or unrelated worktree changes are staged.
Actual Sepiks combat and client results presentation remain live-test work.
