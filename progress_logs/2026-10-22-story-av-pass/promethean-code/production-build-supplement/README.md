# Promethean production-build repair

Final integration exposed a production compile failure: the restoration path in
`promethean_code_population.go` called `enemyOfMyEnemyHasDemand`, defined only
in `enemy_of_my_enemy_startup_test.go`. Focused BAP tests could resolve that
symbol through test files; the server production build could not.

The one-file repair imports standard-library `slices` and uses the existing
nil-safe production demand idiom from `passenger_squad_identity.go`:
`DesiredMemberCounts != nil && slices.ContainsFunc(counts, count > 0)`.
No helper was duplicated or promoted, and no cross-mission restoration policy
was borrowed. Nil/empty/all-zero demand stays false; any positive category stays
true. Error propagation, `Restart=false`, `ResumeAllocation` policy and non-F1
commands remain unchanged.

The tested copy is
`/tmp/d1-story-av-20261022/integration-promethean-fix/source`, seeded from root's
`integration-final/source`. Only the owned population file was overlaid.

```sh
GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/integration-promethean-fix/go-tmp \
go build -o /tmp/d1-story-av-20261022/integration-promethean-fix/d1-v2-server \
  ./v2/cmd/d1-v2-server

GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/integration-promethean-fix/go-tmp \
go test -json ./v2/internal/bap ./v2/internal/game \
  -run PrometheanCode -count=1
```

Both commands pass. The focused cohort contains77 cases /27 top-level tests,
including current/cold observer restoration, cleared-cohort reentry, retained
clears/challenges, retry/cancellation, actual collectors/writer and Results.
`validation.json` pins commands, toolchain, executable hash and exact results;
`source-hashes.json` pins seven relevant source/fixture files and the compressed
full-source manifest pins3795 files. Formatting and diff checks pass.

The fixed production file SHA256 is
`9caee66977568290be174013c11713ae234b37c579e58c1da3935816b410ce84`, replacing
the accepted predecessor `e23ba07c83cdd8b43705ac36dff2d61bf9d7f786d4da95aa416a39a8aef3b42c`.
The earlier accepted logs/manifests remain unchanged; this supplement records
the subsequent compile repair. No new tests, controls, AV policy, source assets,
native trial, commit or push were needed. Root owns the complete coherent rerun.
