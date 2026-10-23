# Cerberus Vae III audio review, October 22

This is an **evidence-based no-production-change result**. The ordinary strike's
six owned production files match their intake hashes. The existing arrival and
Zavala completion cues remain. A missing Ghost post-boss cue is positively
identified, but neither its safe ordering with Zavala nor a music-mask policy
is sufficiently recovered to change production.

The [current reviewed ledger](reviewed-audio-ledger.json.gz),
[registered runtime output](final-runtime.json), and
[sound feedback](reviewed-final-feedback.json.gz) distinguish that missing
producer from successful gameplay completion: **two compatible voice
controllers, one missing Ghost controller**. Timing and causal predicates are
ungraded. This report does not claim that the strike's presentation is complete.

## Source and media evidence

The primary is [DsjkZGQxn0g](https://www.youtube.com/watch?v=DsjkZGQxn0g), an
explicit PS3 recording with Fabian Strategy visible at 60 seconds, independently
qualifying TTK-era content. English subtitles and the ordinary Cabal guards,
Goliath and Valus route are visible. Sixty-four coarse whole-flow and selected
cue-context frames were inspected; this is not continuous playback review.
[Frame hashes and sample times](visual-frame-receipt.json) retain that boundary.
Secondary `JqSMhtyrIws` identifies PS3 in its description; `ZU4oSGR6hBE` is a
2014 PS4 recording. Neither supplies a second audio timing trial here.

The [2014 walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-04-mars-26/strike-05-cerberus-vae-iii/)
supports the garage, guards, Goliath, land-tank and Valus ordering. The later
[Ishtar transcript](https://www.ishtar-collective.net/transcripts/cerberus-vae-iii)
corroborates the Ghost-then-Zavala ending, with its 2017 recording date retained
as a version limit. Neither source supplies native IDs or a timer.

| Primary evidence | Landmark support interval | Controller | Result |
| --- | --- | --- | --- |
| Landing Ghost, media `13191e2b` | 239.839–242.486 s | `83f52850:5:3` | Existing producer compatible; 10 landmarks, shuffled null 2, matching subtitle at 242 s |
| Post-boss Ghost, media `3209f36b` | 1525.551–1527.316 s | `83f52850:5:11` | Missing runtime producer; 8 landmarks, null 1, matching Ghost subtitle at 1524/25/27 s |
| Zavala completion, media `1474e7f7` | 1529.847–1539.088 s | `83f52850:5:12` | Existing producer compatible; sparse 5 landmarks, null 1, independently matching subtitle/speaker at 1530/34/40 s |

These are matched-landmark intervals, not onset or server activation times.
The full catalog has one F5 producer for each of these three voice assets.
[bank-review.json](bank-review.json) independently checks raw HIRC event →
`0x0403` Play action → Sound → source media for all three banks. The
[qualified derived bundle](qualified-bundle.json.gz) adds only those proven
primary start paths; the frozen asset bundle and every other unresolved action
role remain intact. The first conservative evaluation remains in the history.

The installed controllers `5:4` through `5:9` have empty child/action lists in
their recognized event components. Their names alone do not justify restoring
older guide dialogue. Unknown base-component behavior is not declared absent.

## Why the ending and music were preserved

[Native queue findings](native-queue-findings.json) establish scheduled pending
insertion and priority-dependent deferral, followed by a finite deferral budget
that can discard a node. Equal-time insertion order does not establish audible
serialization. The global resource supplying kind-5 priority/delay/gap/budget
defaults remains unjoined. Simultaneously adding Ghost and the existing Zavala
cue would therefore claim an unproved ordering. No delay was fitted to the video.
The fully sourced Ghost binding is retained as **deferred**, not active, in
[shared-map-entries.json](shared-map-entries.json).

The independently checked [music bank](music-verified.json.gz), `81657363`, joins
`cue1` argument 0 to Switch group `a26a34dd`: bit 1 selects a null audio node,
bit 2 container `02f2bf3d`, bit 4 `2a9f42ff`, and bit 8 `273a7ee8`.
All explicit branches require State `556e3739=2ca33bdb`. Choice 0 references
`83f52850:55:34`; choices 1–3 reference `83f52850:58:37`.
Their inner native eligibility and original producer remain unresolved.
The primary music candidates include overlapping passages across bits 4 and 8;
they do not distinguish a complete allowed mask or its mission trigger.
No new music, arbitrary all-bits mask, restart or server timer was introduced.

## Actual runtime and controls

[full-mission-runtime_test.go.txt](full-mission-runtime_test.go.txt) runs the
registered JavaScript, capability checks and production `cerberusEffects`
projection in an isolated copy on `a3950x`. Its admitted inputs are reconstructed
contract premises. Seven checks cover garage ownership, guards-before-Goliath,
earned outdoor progress, premature Valus refusal, completion, duplicate
completion/results and postgame. All pass, with two actual F5 emissions.

The ordinary/Taken game cohort passes **4 top-level tests**. The focused BAP
cohort passes **13 top-level tests, 94 including subtests**, including the
independent native Goliath/dependency fixtures and the existing 53-binding cold
presentation-source cohort. The first BAP run lacked root `testdata`; copying
those unchanged fixtures fixed the six missing-file failures. No test or guard
was relaxed. [validation.json](validation.json) retains hashes and counts.

A scratch-only control removes exactly the arrival call and reruns the actual
registered runtime. Gameplay still passes 7/7, while
[audio feedback](reviewed-control-feedback.json.gz) changes to **one compatible,
two missing**. This demonstrates why ordinary gameplay success does not establish
presentation coverage. The exact production source was restored and rehashed:
[control-receipt.json](control-receipt.json).

No RPCS3, live audio validation, original retail F5 replay, selected-account
delivery simulation or native/video clock registration was performed.
The existing cold registration and source tests cover their declared serving
boundaries; this synthetic driver does not extend them into an audible pass.

The [hypothesis ledger](hypotheses.json) and [commands](analysis.md) retain the
remaining gaps. Ghidra ownership was released after the bounded read-only pass.
