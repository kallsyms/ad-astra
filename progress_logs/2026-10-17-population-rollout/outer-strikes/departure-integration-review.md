# October 17 integration departure review

The coordinator paused native rollout after integrated candidate1 failed
`TestDepartedFireteamConsumesNativeIdleCleanupWithoutAuthority` at its full-wire
inertness comparison. The failure was a stale membership publication, not a
gameplay event or a population change. The original departure test is unchanged
(`ef5dace54b7565ecf3ed47ad6bf345c12f89a648af8c26a4826f5efad5b0ca93`).

Instrumentation in an isolated copy reproduced two failures in 100 integrated
trials, with the retired auxiliary's response context advancing from9 to10.
An independent copy of the preserved October16 baseline reproduced one failure
in100, with its retired wire membership revision changing from0 to5. In every
observed failure, selected core and resource join remained nil, the transport
remained open, the old allocation mask remained unchanged, and the entire game
Snapshot remained identical at revision1, phase `loading`. A separate publisher
trace confirmed `publishMissionMembership` reserving a context after seeing nil
selected core and a completed departure receipt.

The publisher previously captured only Session pointers from the room, then
built and immediately observed membership using whichever core existed later.
An asynchronous publisher already holding that peer list could therefore alter
the cleared wire state after leave, or use a replacement admission on the same
transport. The coordinator approved a production fix after reviewing this path;
neither immutable baseline nor frozen integration candidate was modified.

`mission_group.go` now captures the exact room core, releases the room lock, and
revalidates that core and group under the session lock before reserving a context.
Its standalone peer snapshot carries the existing exact-core/generation receipt
and goes directly to the serial writer. The existing membership writer refreshes
canonical peer state and commits the successful revision. There is no premature
membership observation or reconciliation against another admission.

`server.go` treats only an obsolete standalone, forwarded peer
`SAReplicateMembership` snapshot as an empty successful transport operation when
the exact mission receipt fails with `errStoryStreamPending`. The check precedes
encryption and I/O and requires no new join baseline, selected publication,
activity completion or sensor-write receipt. Other message kinds, owned control,
mixed batches and errors retain their normal failure path. This narrow skip is
necessary because a normal writer error terminates the connection and would
otherwise close a valid replacement admission.

The new dedicated tests use concrete queued-batch receipts as barriers; there
are no synchronization sleeps or loosened comparisons. They cover retired,
replacement, closed and foreign-group plans before context reservation; queued
retirement, replacement and generation changes; unchanged crypto nonce, transport,
wire state, allocation and unwritten receipt; the actual serial writer processing
a following valid refresh on the same open transport; current canonical peers
with preserved own scene/load; and the unchanged failure path for owned control,
mixed output and other receipt obligations. The original terminal cleanup and
negative tests continue to exercise the real handler with their complete game
Snapshot comparisons.

The isolated validation tree is
`epyc2:/home/nickgregory/d1-population-departure-review-20261017/checktree`, based
on frozen integration candidate1 with only these three named overlays. Focused
`GOMAXPROCS=4 go test ./v2/internal/bap -run 'MissionGroup|Departed' -count=1 -v`
passed in8.431s. The unchanged original failing test plus all new deterministic
families passed100 repeats in17.551s. The coordinator owns the subsequent full
candidate2 checks and native reservation; no game was booted for this review.

Pinned staticcheck v0.8.1 passed for BAP on the same exact tree; the only log
output was its expected Go1.26.9 toolchain selection. Formatting, local/remote
source hashes and scoped `git diff --check` also passed. The complete three-file
hash and check receipt is `departure-integration-review.json`.
