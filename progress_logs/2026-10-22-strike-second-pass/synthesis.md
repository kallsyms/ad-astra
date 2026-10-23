# Second strike pass: findings and limits

All fourteen ordinary Director strikes received a fresh Sol 6.1 review. Each
worker challenged the prior implementation against package resources, retained
recordings, guides and actual server input/projection paths. This was an offline
pass: no new RPCS3 or audible-playback acceptance is claimed.

## What another pass found

| Strike | Accepted improvement | Evidence that stayed unresolved |
| --- | --- | --- |
| [Devil's Lair](devils-lair/README.md) | Accept a successfully published console acknowledgement despite unrelated pending output. | Adding the missing line at the existing music anchor would overlap earlier speech; rejected. |
| [Summoning Pits](summoning-pits/README.md) | Preserve music during a cancellable checkpoint proposal; stop on committed retry. | Unused narration producers and transport alternatives do not establish safe new triggers. |
| [Nexus](nexus/README.md) | Music cancellation policy and recovery of a qualified unavailable Sekrion life; real C03 exposed a shared admission-order defect. | Exact support thresholds and unused warpstorm producers remain unqualified. |
| [Shadow Thief](shadow-thief/README.md) | Restore the pre-Walker travel objective until its source doorway; recover unavailable required lives without granting kills. | Objective visibility does not establish allocation timing; hidden actors were not delayed. |
| [FALLEN S.A.B.E.R.](fallen-saber/README.md) | Preserve surviving/cleared Arc Hall population on repeated area reconciliation. | Proposed bunker speech and Sniper Shank activation lacked a sufficiently specific producer. |
| [Shield Brothers](shield-brothers/README.md) | Restore Find Siege Team staging, earned checkpoint reveal, and surviving support lifetimes. | The apparent living Centurion could be a death animation; the proposed VO change was withdrawn. |
| [Winter's Run](winters-run/README.md) | Preserve music across pending proposals, including commands first projected after a failed earlier write; explicitly stop committed retries. | The nearby reporting volume is not the approach line's prerequisite volume. |
| [Undying Mind](undying-mind/README.md) | Retain music during pending proposals and queued projection; stop before committed retry. | Dense frames corrected boss first-sight descriptions, but did not identify a new music callback. |
| [Cerberus Vae III](cerberus-vae-iii/README.md) | Preserve Valus music during pending proposals; correct misleading mask-selection comments. | Two ending recordings establish speech order, not a safe producer for the missing Ghost line. |
| [Dust Palace](dust-palace/README.md) | Recover a qualified unavailable Flayer independently of earned deaths and living peers. | Ending dialogue sequencing and omitted ordinary population activation remain unresolved. |
| [Will of Crota](will-of-crota/README.md) | Checkpoint music, final Omnigul recovery, and the Fallen-warning narration at earned outdoor encounter progression. | A nearby outdoor-entry callback remains an alternative to the reconstructed VO anchor. |
| [Sunless Cell](sunless-cell/README.md) | Preserve the F11 handle during cancellable proposals and recover a qualified unavailable ordinary Darkblade life. | Quest variants, optional populations and missing speech producers were not inferred from ordinary footage. |
| [Echo Chamber](echo-chamber/README.md) | F11/finite-intro checkpoint handling and three narration anchors: second southern deposit, northern deposit, and earned tracker entrance. | Finer volume callbacks and native alternate speech selection remain unresolved. |
| [Blighted Chalice](blighted-chalice/README.md) | Pending F11 retention and committed retry ordering. | Two videos show a doorway Cursed Thrall burst, but the source sibling, quota and route join are not yet resolved. |

The pass added four narration triggers. It did not add speculative enemy groups
or new music identities. Most improvements concern when existing authority is
preserved, retired or restored. These are meaningful behavior changes even when
an aggregate audio-presence score remains identical.

Echo's separately reviewed supplemental ledger gains five identity-compatible
observations with the new controllers. Its original ledger remains unchanged.
Swapping the new triggers preserves the aggregate score but fails the actual
event-order check. This is evidence for improved controller coverage, not a
percentage of audible retail accuracy. Other reports distinguish their unchanged
scores from successful lifecycle counterexamples.

## Shared follow-up and integration

A separate cross-review found another valid order: a checkpoint proposal holds
script progression, a required actor becomes unavailable, then revival cancels
the proposal. The receiver can accept the actor getter while ordinary script
processing is held. Dust's real-ingress counterexample demonstrated that replaying
the same getter and resuming did not repair that missing proof.

The accepted [shared follow-up](shared-actor-availability/README.md) separates
passive, successfully published actor availability from active combat/kill
bookkeeping. It handles ordered sparse updates, first observations received
during a hold, cancellation, direct Resume and a newly published life becoming
unavailable before the previous recovery request is acknowledged. It grants no
kill, preserves earned peers, and retains compatibility with older independently
qualified journals. The five integrations have separate receipts:

- [Dust Palace](dust-palace/interrupted-order/README.md)
- [Nexus](nexus/passive-integration/validation.json)
- [Will of Crota](will-of-crota/passive-integration/validation.json)
- [Shadow Thief](shadow-thief-passive-proof/README.md)
- [Sunless Cell](sunless-cell/interrupted-order/README.md)

The [coordination ledger](coordination.json) distinguishes their focused
acceptance from final coherent-tree validation. Initial report hashes remain
historical receipts and are not silently rewritten for later integration.

## Lessons for another iteration

- Test actual reconnect admission, including unknown Current and Ready before
  Started. A direct script Resume can conceal a serving-loop deadlock.
- Place a real failed writer ahead of a later unprepared command. Fixing the
  event emitter alone does not prevent projection against the wrong later state.
- Separate a proposed wipe, its cancellation, a committed retry and legacy
  interruption. Stopping a native handle is not a neutral refresh.
- Keep objective visibility, allocation, living actors, quota consumption and
  terminal proof distinct. Video rarely proves all of them at once.
- Review dense context around disputed boundaries. Camera absence, a dead body,
  an edited recording or a previous wipe can invalidate a causal inference.
- Compare actual cue identities at earned events. Final cue counts and aggregate
  waveform matches can pass with missing, premature or swapped triggers.
- Verify schema presence before inventing sparse-field behavior. Fixed retirement
  bits and optional vitality fields require different treatment.
- A second model opinion is not new evidence. Accept no-change results, record
  rejected hypotheses, and avoid fitted timers or invented speech queues.

The detailed [review lessons](review-lessons.md) preserve concrete examples.

## Final validation

The combined full Go suite passed 11,063 tests/subtests across 31 tested packages,
with two existing default-environment skips; the plain production server build
also passed. That run includes the corrected ordinary Undying checkpoint test
expectation for its committed music stop, while preserving Taken expectations.

Staticcheck then identified one redundant test failure-message formatting call.
The final tree changes only that `t.Fatal(fmt.Sprintf(...))` call to `t.Fatalf(...)`
relative to the successful full-suite/build tree. Its affected Echo tests and
full pinned staticcheck v0.8.1 pass. No production file differs between those
two trees. Formatting, diff whitespace, source stability and unchanged dependency
checks are recorded in the [integration receipt](integration-final/README.md).
The unchanged Python/UI/database areas retain their prior verification and
explicit applicability limits; no new RPCS3, push or CI deployment is claimed.
