# Idle sensor publication and complete results rows — September 29, 2026

The shared writer now owns per-admission idle S05 publication. This replaces
client-request-driven status echoes after the first owned S05 is queued. Earlier
explicit admission/refresh publications remain separate. No emulator ran in this
checkpoint; the historical native mission matrix remains queued.

## Independent cadence evidence

Seven hardware run files contain1,065 six-byte S05 observations. Of those,1,059
have sequence exactly30 greater than the immediately preceding S05 of the same
connection and service token, including preceding record-bearing publications.
The most recent client kind varies among C0f, C06, C15, C24, C25, incidents and
releases. Thus an immediate C0f echo or C06-only timer does not explain them.

The six remaining rows are in repeated auxiliary startup/refresh neighborhoods:
initial sequence11, acquisition12, a C11/C15 bundle, empty status16 plus
membership/globals, then scene19. They are not used to infer an idle interval or
to introduce a sequence16 serving rule. Existing explicit initialization/refresh
ownership is preserved. The compact proof lists each source hash, distribution
and exceptional frame; all surveyed sensor headers decoded without error.

Read-only native lookup on the CA1.24 ELF confirms001d9440 reads every S05
sequence after its optional authority map. For the active matching epoch it
calls001da358 before record application. That helper stores the received
sequence at activity-client+38 and receive timestamps at+48/+50. Empty and
record-bearing S05 therefore share that receiver boundary. This is client
receiver evidence, not a recovered retail server scheduler or a proof of its
three-second wall-clock implementation.

Native source ELF SHA256:
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Read-only Ghidra logs remain on a7950x under
`/dev/shm/d1-peer-parity-20260929/status-clock-receive.log` and
`status-clock-liveness.log`. The latter's requested001da378 was a middle-of-
function diagnostic and supplies no independent function claim.

## Serving policy and lifecycle

`sensor_idle_publication.go` uses a three-second deadline after the last
successfully written complete S05 batch. This is a deterministic local policy
supported by the cross-run30-tick observation. It does not claim original packet
arrival or dispatch times. Status sequence is the maximum of prior successfully
published sequence+30 and the existing elapsed/reserved world-clock floor. Idle
sampling does not reserve another authored command tick. Running mission-clock
content generation remains independent of the liveness envelope. Completion
already owns a final frozen-clock write and its retry, so idle publications do
not repeatedly serialize that unchanged terminal value.

The common enqueue boundary captures exact core, join object, generation,
service token and connection lifetime. Successful whole-batch `io.Copy` rearms
the deadline; prepare, queue insertion and failed transport writes do not. Queue
rejection from a canceled operation preserves the live connection's deadline.
Late old-core completion cannot mutate a replacement, including same-token
readmission. Retirement/close cancels the exact admission's timer.

Queued S05 batches and `MissionPublishing` prevent an idle status from overtaking
application stages. Frozen-plan completion wakes an overdue idle demand. A
new authored story/Guardian publication processes already-due idle work through
the same queue routine before sampling command clocks or allocating contexts.
This general dispatch priority resolves coincident deadlines without a mission,
frame or result-specific rule. It awaits no writer receipt and preserves the
activity→projection→session lock order. Successful receipt never needs the
activity lock. Shared Tower recipients retain their own deadlines; their existing
clock origin/floor and host room observation remain in use.

Core, shared Tower, strike-guest and legacy Tower keepalives, plus Guardian/story
C06 watchdog responses, defer to this common policy once its writer ownership
exists. Historical local fallback intervals remain for pre-publication paths.
Explicit C11 scene refresh demand is not removed.

## Causal results windows

`TestOfflineStoryResultsFromEarlierLifetime` restores strictly earlier lifetime,
countdown, last scoreboard clock reference, issued credential, response context
and S05 receipt. A declared nonzero completed/start timestamp pair reproduces
the previously published frozen gameplay ticks; the empty status is not an
artifact of an uninitialized gameplay clock. The clock floor
and prior write time are declared at virtual now; they are not recovered retail
dispatch timestamps. The actual independent idle timer and actual scheduled
elapsed-countdown callback run concurrently, through the durable game adapter,
projector and real encrypted writer with test crypto.

The comparator asserts row count, order, full selected-account bytes and outer
context for both output rows. Earlier timer sample+remaining still supplies the
terminal deadline. No target body, context, sequence or timestamp initializes
the scheduler or command generator.

- Restoration target5478: status4781/context458; results4784/context459.
- Dark Within target53386: status4601/context488; results4604/context489.
- Warmind target60901: status7766/context673; results7767/context674.

These are three bounded selected-account windows in one June16 hardware run.
They do not prove captured TCP write grouping, BAP ciphertext/nonce parity,
combat/award causality, or all preceding history. The earlier results checkpoint
remains preserved as the pre-scheduler1-row/context-minus-one result.

## Validation and failures

Normal behavioral tests use actual encrypted writes to cover no-input idle,
record publication postponement, cancellation, partial transport failure,
replacement, command-clock floor, pending stages, completion wakeup and shared
Tower clock retention. Complete payload assertions remain opt-in offlineaudit.

The first compile caught a test-only return-arity mistake. A subsequent test
attempt slept beyond an intentionally blocked queue while a timer waited on
projectionMu: Go synctest does not advance time through a mutex wait. The owned
process was stopped with SIGQUIT and its stack retained in `status-focused.log`;
the scenario now cancels at the exact deadline before waiting for quiescence.
No production timeout changed.

Race validation then found an unguarded test write to MissionPublishing, fixed
by using Session.mu. More importantly, concurrent Warmind callbacks could let
results consume the coincident idle deadline. The shared production dispatch
priority above fixes that nondeterminism. A provisional manually ordered audit
was removed; the actual concurrent timer audit is retained.

Final exact-source check receipts are recorded in the compact proof:
`captures/ps3/analysis/peer-parity-20260929/sensor-idle-publication-proof.json`.
