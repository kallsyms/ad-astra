# Research findings reflected in server names and comments

Follow-up to `2026-10-03-workaround-research.md` and
`2026-10-03-combat-checkpoint-research.md`. This pass changes source names and
documentation; protocol encoding and mission policy remain unchanged.

- Renamed shared `WorldAuthorityExtra`/`WorldAuthorityGoal` to
  `WorldResetState`/`WorldSliceTransitionState`, their authority fields to
  `ResetState`/`SliceTransitionState`, and the transition parser accordingly.
  Renamed both typed `Counter` fields to `StartTick`. All serving and test
  callers now use these names.
- The checkpoint adapter still retains biased wire scalars. Named these
  `resetStartTickWire`/`sliceTransitionStartTickWire`, the opaque reset byte
  `resetUnknown01`, and its outgoing publication timestamp `publicationClock`.
  Documented native producers, separate clock domains, phase conditions, and
  the independently sampled start ticks. S04 membership fields were not
  relabeled based on evidence about the different C15 schemas.
- Documented the variable reference byte and remaining checkpoint restrictions
  where the adapter currently requires reference byte1 and equal start ticks.
  Those restrictions are still outstanding behavior fixes.
- Updated combat/spawn and interaction comments with descriptor candidates,
  actor-key direction, authored target evidence, unresolved producer bindings,
  and the existing classifiers' actual limits. Removed the incorrect claim
  that Restoration decodes every mission input fully.
- Documented repeated FX-object triplets without inventing door-state enums;
  corrected Blast22's stale pending-validation comment using the recorded W
  trial, preserving the distinction from unisolated hangar26 behavior.
- Distinguished empirical Guardian/Restoration wall-time schedules from
  sequence activation ticks, checkpoint waits, and server performance output.
  Added native evidence for C06 suppressing idle requests without presenting
  the historical20-second observation as a recovered timeout constant.
- Documented resource request identity versus the legacy count gate, TCP
  batching limits, durable identity allocation constraints, and the reproduced
  legacy Khvostov/Fatebringer key collision at the affected source locations.

Validation: `go test ./v2/internal/bap ./v2/internal/game` passed; Go edits were
formatted and `git diff --check` passed. Existing capture and behavior tests
were updated for names; no new implementation-mirroring tests were added.
No emulator trial, commit or push was performed for this source-only pass.
