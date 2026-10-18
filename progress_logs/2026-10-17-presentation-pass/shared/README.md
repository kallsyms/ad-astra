# Shared presentation implementation — October 17

Baseline `4e7477728ec64e38763280a72814762070f498fe`; no commit or push. This lane
owns common cue publication/lifecycle code and focused tests. Activity lanes own
the installed controller/event policies. Current semantics are in
[`notes/mission-presentation.md`](../../../notes/mission-presentation.md).

Implemented a small typed family 5 command interface and targeted stopped
initializers, plus durable one-shot script intent and guarded serving. The
existing sequence clocks, marker semantics, staged serialization, durable
outbox and whole-write receipts remain the transport. Narrative does not acquire
a new speech queue, per-player hearing history or synthetic playback ACK.

Independent review found five useful lifecycle controls during implementation:

1. Retire superseded narrative before running a mutable earned predicate, so a
   reset clearing that predicate cannot block recovery commands behind it.
2. Missing Current and incomplete player readiness wait; absence is not evidence
   that the source was crossed.
3. Serialize cancellation/receipt sampling with the writer's session lock, so a
   late whole write cannot be rolled back as an uncertain prefix.
4. Keep unrelated carry/filter restoration outside the family 5 narrative burst.
5. Require admitted Current/Started/freshness for narration while preserving
   living-player restrictions specifically for interactions.

The focused BAP suite passed seven tests in 1.473 seconds on
`a3950x:~/d1-presentation-pass-20261017/shared/source`. Three durable script tests
passed in 0.216 seconds. These exercise the actual adapter/outbox and writer
paths, including a failed cue followed by reset, cleared earned state and a
successfully served recovery command. The TTK lane independently reviewed the
five fixes and reran its shared/activity suite: 518 test/subtest passes, game
1.501 seconds and BAP 8.305 seconds, with no blocking finding. The current shared
race selection passed BAP 17.153 seconds and game 2.829 seconds, including the
existing interaction-readiness regression. A final added serving test separately
verified observation-only retry versus same-map native reset with the race
detector (13.378 seconds). [`checks.json`](checks.json) records the exact ten
shared leaf hashes, verified against the tested remote snapshot. Root owns
coherent whole-tree validation.

An intermediate mixed remote snapshot retained Queen's earlier landing producer
at `activity.ready`; the strict scene-source helper rejected it before binding.
The activity lane moved landing to the qualified initial scene observation. The
resynchronized current tree passes that original interaction-readiness control.
No guard was weakened to accommodate the stale fixture.

Read-only native follow-up used the existing Ghidra 12.0.4 `destiny` project with
`-readOnly -noanalysis`; normalization was discarded and no game was launched.
The analysis ELF hash is
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, qualified by
[`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`](../../patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
Bounded callback/executor/argument inspection confirms marker change-token
semantics; configuration, authored parameters and native readiness remain
separate gates. Event registry `001ee294` copies 44-byte rows into
`01a21330+kind*44`: kind 5 registers OPD `018584b8`→`00455008`, and kind 2 registers
`0185fbf0`→`005f9548`. Reusable payload findings were handed to the assets lane,
which owns the full dependency/parameter joins.

No new common family 6, actor/VFX or environment automatic producer was invented.
The family 6 cinematic lifecycle and existing native actor/performance/event
paths remain distinct. No complete audio, subtitle, VFX or outro playback pass is
claimed by this shared static suite. Several final sequences fit the existing
30-second Results window only with prompt delivery; Wolves' Gambit's 29.717-second
final controller is particularly close. Late audio already executed from an
uncertain prefix cannot be retracted by a cancellation receipt. Root's targeted
native trials and per-activity reports own those remaining acceptance claims.

## October 17 integration addendum: presentation admission

The first coherent whole-tree run exposed a real startup regression: presentation
had inherited interaction-only transport-active, idle initial Goal and
restriction-constructor freshness requirements. Arrival narration could therefore
hold the ordered outbox ahead of its opening encounter despite the source scene
having already admitted its own fresh Started. The fix uses that scene's exact
Current/Started/reset/freshness proof and the owning nonterminal Playing clock;
resumed-load Goal qualification remains. It neither skips an unsatisfied cue nor
changes outbox ordering. Missing Current remains pending, rather than retired.

The focused normal run passed all 140 installed strike startup subtests across
combined and separate publication (BAP 7.675 seconds), plus shared serving tests.
Ten new negative controls retain missing/stopped/wrong-world clock and stale
authored floor/occurrence/reset/load qualifications. A positive control separates
the sensor publication clock used by family 5 from the scoreboard's cumulative
gameplay pause. The TTK lane independently reran the candidate shared/activity
suite: 522 test/subtest passes, game 1.375 seconds and BAP 7.078 seconds. Its final
independent rerun with the ten negative controls passed 533 test/subtests (game
1.402 seconds, BAP 9.836 seconds). The exact-source race selection passed BAP
117.677 seconds, including all 140 installed startup variants and the ten new
negative controls, with no race warnings. `checks.json` keeps this correction's
source hashes separate from the earlier lifecycle receipts. Root owns the full
coherent suite and separate native acceptance.
