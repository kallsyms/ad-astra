# Pending checkpoint cohort recovery — 2026-10-22

The Wakening's actual native collector control exposed a shared failure: a normal
C06 during a cancellable wipe changed `eligible` to false and discarded a prior
partial finite-cohort proof. Cancellation retained retired actors whose required
terminal proof could no longer finish. The original failing control and receipt
are preserved in `../the-wakening/cancel-investigation.json.gz`.

Explicit `RecoverCancelledCheckpoint` declarations now preserve the existing
same-scene/generation proof during a classified modern proposal, with `ready=false`
refusing new terminal admission and emission. Legacy interruption, forced reset,
scene/observer/join/generation changes retain their existing invalidation. An
unseen owned rejected terminal or a new explicit current-generation retired-zero
records a durable recovery request. An already-proven retired member's repeated
getter does not request a refight. No-input cancellation preserves the old proof.

The shared wrapper emits one common outbox effect on matching cancellation. Its
projector rechecks current owner/selection/character/join/scene/epochs, enabled
published group and disabled peers, complete F2 vectors and unfinished collection.
It restarts only that declared F2 group. Fixed zero-demand F1 parents and supports
are retained. Nil/empty command vectors are valid no-command actors; sparse
vectors cannot reconstruct authority. An obsolete request is a no-op; an owned
valid request with transiently unavailable current readiness remains queued.
An unrelated frozen publication must settle before the recovery plan. Failed
writes retain the same immutable plan and cannot earn a published generation.
The recovery creates no death proof, quest credit, personal kills or progression.

Opt-ins are limited to Wakening Wakers, Eye/Rising transfer gates, Firewall's
existing finite formations and Wolves captains. Source insertion/dependency
receipts preserve the four accepted consumers and their exact one-field variance.
The source-qualified gate-object class and Firewall disabled-peer policy remain
unchanged. New tests use actual registered missions/native-shaped input and the
selected writer, with accepted prerequisite fixtures. They are offline checks,
not new console/emulator or audible acceptance.
