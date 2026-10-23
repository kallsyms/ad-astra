# Bounded resume correction — 2026-10-22

Reopened the original close for one integration-review issue: matching checkpoint
cancellation and same-epoch ordinary respawn cleared interrupted state without
requesting music restoration. Both handlers now emit the existing ordinary
music-state effect after accepting the resume. No phase, source timing, mask,
audio identity, native release or prior feedback claim changes.

The actual-primary replacement test now dispatches these events and projects
only the new commands emitted by the handler through the selected writer. A
forced current-state projection would have concealed the missing effect.
Cancellation while its stop remains undelivered preserves StartTick. After an
accepted stop, matching cancellation and same-epoch normal respawn produce a
fresh activation; stale/foreign resumes keep stopped state. Duplicate accepted
cancellation retains the resumed age. Deterministic sensor-clock advances make
new-age assertions independent of test execution speed. Existing departure,
replacement and wipe/retry checks remain.

The new regression fails against the preserved pre-correction script:
`accepted resume omitted the music refresh pending-stop-cancel`
([before](resume-before-tests.jsonl.gz)). The final targeted run passes51
tests/subcases, including ordinary/Taken/Hunger Pangs checks:

```
go test -json ./v2/internal/game ./v2/internal/bap -run 'TestUndyingMind|TestTakenUndyingMind|TestHungerPangs|TestOrdinaryStrikeArrivals' -count=1 -v
```

[Final log](resume-final-tests.jsonl.gz), [two-line production patch](production-diff.patch)
and [source receipt](source-receipt.json) close this reopened issue. Scratch
remains `a3950x:/tmp/d1-music-trigger-20261022-undying-mind`. Prior report,
receipts, audio feedback and logs remain unchanged. No RPCS3, commit or push.
