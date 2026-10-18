# Candidate11 lifecycle test repair

Only `v2/internal/bap/mission_player_lifecycle_test.go` changed. Final SHA256: `0e1f8e233cd64d0e60bfee43866b80bc17b0249489f4b079a2d93d934e71488e`. Production code, request deadlines, native profiles and accounts were untouched.

The two Queen cancellation expectations now validate the exact `citadel/approach/32/epoch2` checkpoint target before cancellation and require that journal entry to be absent afterward. The complete remaining encounter/statistics state comparison, failed-publication continuation and duplicate-report assertions remain.

The shared-scene world-respawn fixture previously recorded death at Current occurrence 0. Its first actual F12 initialized occurrence 1 and correctly retired that older scope. The diagnostic log records `0/dead=false → 0/dead=true → 1/dead=false`. The repaired setup establishes Current 64 through the normal C15 handler before death, then asserts the dead F12 preserves that exact participant. The original C12-first wait, personal resurrection, shared encounter preservation and subsequent real Current transition assertions remain.

All 16 leaf tests pass normally in 4.326s and with the race detector in 54.089s. All 3,039 candidate11 parent hashes were checked before testing; only the owned test differed, and the tested context was unchanged afterward. See [receipt.json](receipt.json), the final patch, source proofs and complete logs in this directory.

The first race run and its exact failed-test retry are retained. Both exceeded the unchanged 10-second admission deadline during first-use immutable catalog decoding. A separate diagnostic 10-second package timeout captured `admitSelectedAccountCore → destinationPackageScene → loadPackageScenes → readPackageScenes → encoding/json`. Following the existing Queen auxiliary fixture setup, the final helper error-checks `loadPackageScenes()` before timed protocol requests. Final normal/race passes required no further reruns. The earlier 21b test version captured in candidate12 and all failed diagnostics remain separate evidence.

No full-repository check or native validation was run by this lane for this test-only repair; root owns integrated validation.
