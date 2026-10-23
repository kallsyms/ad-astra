# Last Array integration fixture correction — October 22

The final combined run exposed outdated shared test fixtures, not a new mission
defect. This append-only supplement preserves the accepted Last Array report and
its original evidence manifest. Only three leased test files changed; production
code is unchanged. The existing unrelated World's Grave fixture correction in
`earth_moon_presentation_test.go` was preserved.

## Corrected boundaries

- The terminal/retry and defense/cancellation fixtures now earn the current
  source-qualified station monitor before clearing the two mandatory station
  groups, with their source-positive vectors `[3,2]` and `[1,1]`. The defense
  fixture verifies wave 0 after the console, then earns the fresh post-console
  assault monitor and verifies wave 1 before exercising cancellation. It does not
  make optional pressure groups mandatory.
- Both cancellation helpers retain their phase/epoch/population checks and use
  the existing strict `assertStrikeCheckpointEffectsAppend` helper. Last Array
  alone requires exactly one retained `music-state` refresh; every other caller
  still requires an empty append. Unexpected speech, gameplay effects or changes
  to previously queued commands still fail.
- The JavaScript presentation test now explicitly rejects duplicate Go-owned
  startup/landing effects in all original activity/scene ordering combinations.
  Its positive counterpart is the independently capture-backed actual-writer
  `TestLastArrayAVOriginalPlayingBatchAndLandingAreSeparatedBy25Ticks`.
  That test retains the accepted original ordinal 6 versus canonical current
  insertion readiness qualification; this is not a byte-faithful startup replay.
- The explorer mutation uniquely selects Last Array's own respawn handler,
  rather than also matching the newly shared cancelled-cohort handler. The
  original completion, trap and complete-finite-graph assertions are unchanged.

## Executed evidence

The original focused run reproduces all reported failures. The first correction
passes those boundaries but reveals the two stale cancellation outbox-length
assertions; that failed run is retained. The final targeted cohort passes 16
test/subtest events. In each legacy/modern explorer case, the baseline has 2 goals
and 0 trapped states; disabling the actual mission recovery handler has 0 goals
and 5 trapped states, with a complete finite graph.

The complete `game` and `missionexplore` package suites pass 1,158 test/subtest
events. Two existing actual-BAP writer positives also pass: original Playing to
landing separation of 25 ticks, and pending cancellation/committed retry preserving
or renewing the appropriate music lifetime. These are offline protocol/runtime
checks, not audible playback or native gameplay acceptance.

The first full package attempt failed only the stale Wolves test fixtures.
Root's reviewed Wolves test successor SHA `252c81a5...` and Promethean compile
helper successor SHA `9caee669...` were then overlaid exactly. The final coherent
run passes. [Source hashes](source-hashes.json) pin those dependencies and the
three owned test files; [results](results.json) summarize every retained run.
[The review patch](owned-test-changes.patch) excludes the pre-existing Grave
change. Its explicitly reconstructed baseline is described in
[patch provenance](patch-provenance.json), not presented as an immutable
whole-tree intake snapshot.

## Reproduction

The isolated source workspace was copied from root's final integration tree to
`a3950x:/tmp/d1-story-av-20261022/integration-array-fix/source`, then overlaid only
with the three owned tests and the two reviewed root successors.

```sh
cd /tmp/d1-story-av-20261022/integration-array-fix/source
export GOMAXPROCS=4
export GOCACHE=/home/nickgregory/.cache/go-build
export GOTMPDIR=/tmp/d1-story-av-20261022/integration-array-fix/go-tmp
go test -json ./v2/internal/game ./v2/internal/missionexplore \
  -count=1 -v -timeout=180s
go test -json ./v2/internal/bap \
  -run 'TestLastArrayAVOriginalPlayingBatchAndLandingAreSeparatedBy25Ticks|TestLastArrayAVPendingCancellationAndAcceptedRetryKeepDistinctMusicLifetimes' \
  -count=1 -v -timeout=120s
```

`gofmt` and `git diff --check` pass. Root's complete coherent repository checks
remain the final integration authority. No RPCS3, commit or push was performed.
