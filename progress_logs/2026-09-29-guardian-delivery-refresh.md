# Guardian delivery and deferred mission snapshots — September 29, 2026

This follows the accepted frozen-story checkpoint. It fixes the same early
delivery latch in Guardian and prevents owned-role refresh/initialization from
publishing final authority ahead of pending intermediate application stages.
It is behavioral recovery evidence, not a new native gameplay or retail-wire
parity claim.

## Implementation and ownership

Guardian prepares and commits typed command state once, then uses the existing
activity-owned frozen transport batches and exact core/generation write receipts.
The activity outbox calls the locked entry; direct incident/timer callers release
admission locks before taking the activity lock and revalidate the exact core.
The ship-ready continuation starts its load once and retains its own immutable
batch/pending receipt. A failed continuation does not set `restorationSent`.
Replacement requires the preceding baseline reset even after every effect stage
has succeeded and only the continuation remains.

Successful ordinary selected-account handling opportunistically drains pending
plans for the exact admitted owner. `TryLock` avoids waiting behind an active
publisher. This permits a replacement C24 acknowledgement to resume a one-shot
Guardian incident without the original incident/effect being invoked again.
An incomplete auxiliary registration remains pending without converting normal
traffic into an admission failure.

The shared destination snapshot boundary retains typed publication demand while
stages remain due. C11, C15 scene construction, initial publication and Guardian
full-state requests cannot leak final affected records. Repeated requests merge
reset/initialization obligations; a new scene supersedes scene-specific flags
while preserving activity-wide initial/Guardian demand. Scene, initial and
Guardian obligations are not mutually exclusive. No empty S05 is emitted when
construction is deferred. Deferred snapshots are constructed after stages and
continuations finish, rather than freezing an earlier snapshot.

Immediate and deferred C15 paths reuse `destinationSceneRowsLocked` for visited
state, release/handoff, stream-start and ownership-ready composition. Frozen
metadata batches reconcile pending selected-account membership once before
freezing, using the existing shared reconciliation helper. A failed deferred
snapshot retains its batch on the same admission and its typed demand across
replacement; the new admission regenerates framing/receipt after its baseline.
No session mutex is held while waiting for a writer receipt.

Strike guest fanout remains explicitly best effort and uses its existing
independent snapshot policy. A copied guest snapshot does not create an
untracked deferred demand. This checkpoint does not claim all-peer receipts,
protocol acknowledgement, exact retail dispatch timing or complete encrypted
transport equivalence.

## Behavioral evidence

`guardian_delivery_test.go` exercises the real encrypted writer:

- Hold the Guardian ship-ready effect write; actual C11 and C15 handlers plus a
  Guardian full-state request return without another publication or prematurely
  marking the scene initialized. After the effect write, partially fail the
  continuation's `io.Copy`. A real issued replacement admission receives its
  baseline before continuation, then the mixed scene/full-state publication.
  Normal top-level C24 traffic triggers recovery; the original effect is never
  manually replayed. Goal105 and the delivery latch survive; the replacement
  remains uncommitted because it has not reported its own Current.
- Deliver a story effect, fail its deferred refresh write, then replace the
  admission. The new reset precedes the regenerated snapshot with a new-core
  receipt and typed Playing lifetime state. No old receipt strands recovery.

Existing story tests retain first/middle failures, repeated-key stages,
cancellation/late success, same-token replacement, constructor baselines and
auxiliary registration coverage. The full suite initially found one minimal
Guardian cinematic fixture without an activity owner; it now explicitly binds
its core/socket and joins its test writer. No production ownership fallback or
timeout was added. An earlier new-test assertion incorrectly expected committed
Current on a replacement that had not reported it; the assertion was corrected
to preserve that ownership boundary.

## Exact checked source

1218-file manifest `source-guardian-delivery-final-manifest.json` SHA256
`f867e7dbc2a791b92c133aa8986cb20d068ff2f45b4b31186cfaea860448d39e`.
The remote source archive/manifest and logs are under
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.
Every transferred file was verified; notes and this evidence are outside the
build-source manifest. The compact proof lists source and log hashes.

- Full BAP: passed,17.093s, `guardian-delivery-final-full.log`.
- Affected race (Guardian/story delivery/shared Tower/strike/entity/results):
  passed,12.119s, `guardian-delivery-final-race.log`.
- Pinned staticcheck v0.8.1 with offlineaudit BAP: passed,
  `guardian-delivery-final-static.log`.
- Prior actual timer/drain results audit: passed,0.978s,
  `guardian-delivery-final-results.log`. Three selected-account payloads and
  sensor headers still match; outer context/window remains0/3 because the
  independent adjacent status demand remains unresolved. Clock origin retains
  the preceding declared-state limitation from the results checkpoint.
- All693 current Go files formatted; `git diff --check` passed.

No emulator was started. Full mission causal windows, retained dependencies,
earlier lifetime resets, Lair passenger scalar, complete framing, and native
Guardian→City→Tower/Restoration/Dark Within/Warmind/Lair completion remain queued.
