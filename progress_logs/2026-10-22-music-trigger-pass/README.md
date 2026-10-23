# Music trigger reconstruction — October 22

Follow-up to the audio rollout: infer practical music policies from recorded
objective, interaction, wave and travel events. A justified reconstruction need
not wait for recovery of the exact retail callback. Implementation and tests
must retain the distinction between that policy and proven native behavior.

Scope: all14 ordinary Director strikes; music only, offline execution of actual
mission logic. Existing source recordings, fingerprints and packages are reused.
No RPCS3, commit or push. See [worker contract](worker-contract.md) and
[coordination](coordination.json) for current ownership and progress.

## Result

All 14 ordinary Director strikes now have a music policy based on earned
gameplay events and qualified recording context. The
[per-strike synthesis](synthesis.md) lists each policy and its evidence limits;
individual reports preserve alternatives, unused branches, source versions,
matched passages and before/after runtime evidence.

Nine strikes use the existing Family 5 sequence machinery. The five newer
strikes use their actual Family 11 music controller, recovered during this pass:

- [Blighted Chalice](blighted-chalice/README.md)
- [Echo Chamber](echo-chamber/README.md)
- [FALLEN SABER](fallen-saber/f11/README.md)
- [Sunless Cell](sunless-cell/f11/README.md)
- [Shield Brothers](shield-brothers/FINAL.md)

The provisional legacy music paths for SABER, Sunless and Shield were replaced,
not enabled alongside F11. Existing narration, rewards, encounter mechanics
and distinct quest variants retain their policies. Music starts or changes at
earned interactions, wave/objective transitions, boss admission and existing
combat phases. Native assets retain responsibility for intros, loops, fades
and authored endings; no video-derived mission timers were added.

## Evidence and checks

The [native contract](shared-f11-native/README.md),
[five-controller asset inventory](shared-f11-audio/README.md) and
[typed codec/publication report](shared-f11-codec/README.md) establish F11
identity, complete argument vectors, explicit-zero release and descriptor-based
handle retention. The [independent review](independent-f11-review.md) records
reachable intro/ending restoration bugs found and fixed before integration.

Mission checks execute the registered runtime and real projector/writer,
including withheld prerequisites, duplicate/stale inputs, wipe/cancel/retry,
supported replacement, completion and rewards. Removal controls detect missing
music even when gameplay still completes. The
[shared-test reconciliation](shared-test-reconciliation/README.md) preserves
strict gameplay and command-queue checks while recognizing specific music
cleanup/restoration effects.

The exact combined source, commands, results and retained initial-failure
evidence are recorded in [integration validation](integration/validation.json).
Final `go build ./...`, `go test ./...`, pinned staticcheck v0.8.1 and the Python
suite pass (654 tests, including 14 optional-fixture skips). All 1,809 Go
files checked are formatted, `git diff --check` is clean, and all 3,384 tested
source/fixture hashes match the workspace. Python used the documented existing
host dependencies; this is not a claim about a new GitHub Actions run.
Focused per-worker counts overlap; they are not summed into a misleading
unique-test total. No in-game audible validation was performed.

## Remaining uncertainty

The selected gameplay triggers are best-effort reconstruction, not recovered
retail callbacks. Some authored choices still lack a defensible event anchor.
Shared waveforms and native playlists can leave multiple explanations for a
recording; a missing fingerprint does not establish silence. F11 observations
are tested separately and remain ungraded by the older F5 acoustic scorer.
Complete soundtrack coverage, beat-perfect timing and audible playback are
therefore not claimed.

The [worker prompt](../../tools/encounter_audio_worker_prompt.md) now carries
these lessons forward: enumerate all component families, distinguish trigger
uncertainty from command identity, use event-relative video evidence, preserve
native transitions, and test fresh/retained/historical presentation separately.

Closed scratch workspaces were archived with hashes and restoration receipts in
[the archive inventory](closed-workspace-archives.json). Active source media,
packages and current integration workspaces were retained.
