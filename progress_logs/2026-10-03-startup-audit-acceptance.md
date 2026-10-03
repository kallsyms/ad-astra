# Dark startup audit acceptance — October 3, 2026

Test-only cleanup of `TestOfflineScriptedStartupFromPriorState` in
`v2/internal/bap/offline_startup_feedback_test.go`. No production code, runtime
operations, commits or pushes. The user's revised acceptance allows different
serials and dispatch clocks when state, ownership, causality and gameplay work;
Dark J already completed the mission through Orbit.

The prior audit passed its17-record startup handshake, then failed solely because
it demanded four generated rows equal three retail rows, including contexts and
whole bodies. Those comparisons now log diagnostics. They are not replaced with
packet normalization, blanket skips or missing-output masks.

The independent fixture remains June16 `20260616-161919/decrypted/decrypted_bap.jsonl`,
connection9, real input44997. Only earlier rows initialize the server. Comparison
rows45006 and resolved presentation45091 are opened after generation and successful
writer receipts. The later presentation is a reference for objective/tutorial
content, not a claimed time or trigger for dispatching them.

Enforced behavior:

- Original ordered17-record handshake remains exact, including lifetime and all
  admitted-player slots. Later player updates preserve the character identity.
- Every generated response has the admitted service token, response variant and
  sensor-update kind, monotonically ordered samples/contexts, and authored primary
  ownership. Absolute captured samples/contexts are not required.
- All six independently captured controller identities must be delivered with
  their marker, argument values and source. Each new activation starts one tick
  before its own publication, and written activation values remain retained.
- The named opening sequence and gameplay clock must be delivered. Both resolved
  opening objective and tutorial records must match their independent target.
- Sparse clock samples may omit WorldID only when the preceding nonnil world
  identity exists and no reset clears it. Final retained identity is compared
  symmetrically. This does not let a missing world identity pass.
- The unrelated running timer remains unchanged, and its prior deadline must be
  later than the generated window. The coincident retail rearm is not fabricated.
  Other unmodified retained authority must survive as well.
- Startup must finish at `reach_skywatch`, with `opening-ready` committed and its
  outbox drained. Duplicate readiness produces no new writes or revision.

The test now uses `testing/synctest` for its declared immediate clock floor so
slow test hosts do not accidentally advance the unrelated timer's deadline.
Sequence argument comparison treats nil/empty zero-length vectors equally;
wire values are checked, not Go allocation shape.

The neighboring prior-Playing controller-stage oracle remains exact and passes.
Both Venus prior-state cases also pass unchanged; their existing diagnostic for
Phase2 versus resolved Phase3 remains visible. No unrelated audit was relaxed.

Checks on the final test source:

```
go test -tags offlineaudit ./v2/internal/bap -run '^TestOffline(ScriptedStartupFromPriorState|ScriptedControllerStageFromPriorPlaying|StartupFeedbackFromPriorState)$' -count=1
```

Passed1.583s. Existing behavior tests covering startup dispatch/projection/outbox
failures, entry gates, private-global registration, replacement baseline writes,
and duplicate player readiness passed1.078s. Exact selector:

```
go test ./v2/internal/bap -run '^Test(StoryStartupRetriesObservedDemandOnOrdinaryTraffic|MissionEntryPublishesAndRetainsTriggerGates|StoryAdmissionOwnsPrivateGlobals|StoryReplacementResetPrecedesFrozenIntermediateStages|StartupFeedbackKeepsTransitionSnapshotAndSilencesUnchangedPlayer)$' -count=1
```

`gofmt` and `git diff --check` pass. Logs:
`.d1/runlogs/generated-acceptance-20260926/startup-acceptance-final-20261003.log`
and `startup-acceptance-behavior-20261003.log`.
Final test-file SHA256:
`bf687dcc0b5b21e5fbbdab395b333b85a9a131710c5d79d50ae58e8a7a9ab32f`.
The root agent owns final whole-tree validation. No new native validation was
needed or claimed for this test-only change.
