# Will of Crota audio repair — 2026-10-22

Completed ordinary Director node 300 review. Moved the existing boss instruction
from final-arena admission to the first Omnigul appearance during pursuit. The
new input binds the authored Jovian player trigger `pt_spawn_boss_init`
(74d68dd5:29:136), guarded by the earned Ghost door, pursuit phase and Jovian
scene. All three cue bindings remain. Actor allocation, final-boss admission,
doors, waves, native sequence delays, music, rewards and variant policies stay
as before. There are no shared presentation-map changes.

The unchanged source failed two new tests. The repaired source passes 70
focused tests/subcases. Both complete synthetic routes project the same three
controllers; stage observations improve from 1/3 to 3/3. This is a causal
producer correction, with no increase in the sound evaluator's controller
presence score and no claim of native playback or exact retail timing.

## Whole-activity evidence

The [inventory row](../inventory.json) identifies activity fbfdf053,
scenario 80cb8120 and primary registry 63a7c9c8. This pass followed the
[worker contract](../../strike-worker-contract.md).
The [mission bundle](../../assets/strikes/will-of-crota/mission-bundle.json.gz)
contains 24 controllers, 23 sequences, 31 descriptors/banks and 41 decoded
unique WAVs, with 44 source stream tags retained as aliases. The
[full catalogue](../../assets/strikes/will-of-crota/catalog-bundle.json.gz)
retains 529 controllers and 168 references. The
[controller review](controller-review.json) enumerates every mission controller,
action/delay, shared-media candidate and music argument table.

Reviewed the entire primary
[9i3btfPN3WI](https://www.youtube.com/watch?v=9i3btfPN3WI) at 36 deterministic
frames, 0, 25, ...875 seconds of its 899.053424-second source audio. The
[contact sheet](contact-full-a.jpg) and [frame hashes](context-full-a.json)
cover Forgotten Shore, indoor defense, outdoor Fallen defense, Skywatch,
Ghost door, pursuit Omnigul, hill combat, final room, boss death and Mission End.
The source shows a level-40 player and later equipment; exact patch and console
are unverified. Coarse samples are not continuous gameplay or exact event-time
proof. Twenty focused [A frames](contact-pursuit-a.jpg) and their
[manifest](context-pursuit-a.json) cover the Ghost door, first appearance and
later final objective. Sixteen focused secondary
[MteuwLxAqLI](https://www.youtube.com/watch?v=MteuwLxAqLI)
[frames](contact-pursuit-b.jpg), with [hashes](context-pursuit-b.json),
corroborate the first appearance and subsequent hill travel.

The secondary is a pre-TTK recording, with 1316.316009 seconds of analyzed
audio. Older Ghost performance, waves, balance and choreography may differ
from installed 1.24; none are transferred. The specific Eris waveform and
first-appearance route invariant are independently joined to installed
content. Original untrimmed recording clocks remain separate from synthetic
runtime and native clocks. The
[primary receipt](../../assets/strikes/will-of-crota/scan-receipt.json),
[secondary receipt](../../assets/strikes/will-of-crota/recordings/MteuwLxAqLI/scan-receipt.json)
and [input hashes](input-hashes.json) pin provenance.

The [original-route guide](https://www.cheatcc.com/guides/destiny-guide-walkthrough/expansion-i-the-dark-below-26/strike-01-the-will-of-crota/)
describes the Ghost door, an initial Omnigul encounter, hill enemies and a
separate final arena. Its displayed publication date predates the DLC and is
not reliable build evidence. The
[2017 transcript](https://www.ishtar-collective.net/transcripts/will-of-crota)
places the short boss instruction at her appearance. This later transcript
supplies narrative order only, not PS3 patch identity or numeric controllers.

## Positive contradiction and selected boundary

The existing boss cue is 63a7c9c8:5:15, `md_020_70`, sequence 80cc3d59,
config 80cc3d42, descriptor 80cc3d87 and media 558413737.wav. The installed
WAV SHA256 is 4bef870064da23545440a40f057925ff5684600c862a292cc97b2526f6ddd4eb.
All full-catalogue candidates are retained in the review; this waveform joins
the same unique mission controller. Its authored action delay remains zero;
no server delay is fitted.

Secondary audio has seven distributed matching landmarks at
587.209–588.579 seconds. The matching Eris subtitle is visible at 588/590,
during the first pursuit room, before the hill fight at 650/675. Primary A
independently shows the Ghost at 510/515, the first named Omnigul at 535 and
the Eris speaker icon at 540; the final Kill objective occurs much later at
640. A's boss fingerprint remains unreviewed rather than being promoted from
weak support. This positively contradicts the previous final-chamber producer.

Fresh package extraction independently verifies four tags over two source
blocks, with no integrity issues. Config 80cb9f84, SHA256
517f93d294468a4beea0f1ea12053d9c6237c36732864df6c7c3c94eb82d8e82,
binds F29:136 to F58:210 `tv_spawn_boss_init` at definition words +448/+452.
Its Y extent is -439.692..-431.318, distinct from the final chamber's
F29:141 →F58:213 extent -397.711..-375.232. The
[independent fixture](../../../../v2/internal/bap/testdata/strike-audio/will-of-crota.json),
[config words](trigger-configs.json), [integrity receipt](integrity.json) and
[bounded extractor](extract_trigger_evidence.py) preserve this source join.
Geometry establishes a source-qualified first-appearance boundary, not a safe
teleport point or the exact native callback that activates this voice sequence.
That callback remains unrecovered; using this concrete volume is an explicit
reconstruction supported by the observed route and existing cue identity.

All other controller decisions are explicit in the review. Existing arrival
and completion stay. Other positive VO matches lack precise native activation
or version/alternate predicates. Music choices retain opaque IDs, predicates
and all mask bits; weak matches do not select a bit. No new music producer,
guessed mask, simultaneous ending call or invented speech-gap timer is added.
Native queue priority/defer/drop-budget
[findings](../cerberus-vae-iii/native-queue-findings.json) do not prove FIFO
serialization. No unmatched cue is deleted.

## Runtime comparison and feedback

Tests use the registered JavaScript, existing earned-checkpoint/lifecycle
helpers, real SQLite state and `willOfCrotaEffects`. They check the independent
trigger binding, cold stopped F5 construction, no cue before the Ghost door,
an actual nonempty door-objective projection without future F5, foreign scene,
stale scene/observation epochs, one first-appearance cue without final-boss
admission, VM reopen, repeated input, observation restart, no new final-entry
cue, and checkpoint restoration of the real closed door without narrative
replay. Existing tests cover fixed pursuit actors, hillside cohorts, source
aliases and generic trigger admission. The full route uses earned defense
clears, the Ghost interaction, native-volume input premises and qualified
current-life final actor death, then reaches the actual Results transition.

Owned workspace: a3950x:/tmp/d1-strike-audio-repair-20261022-will-of-crota.
Exact commands and test-source hashes are in
[validation](validation.json) and the [source receipt](remote-source-receipt.json).
[Baseline JavaScript](baseline-will_of_crota.js.txt),
[baseline adapter](baseline-will_of_crota.go.txt) and
[production diff](production-diff.patch) isolate the change.

| Check | Unchanged source | Repaired source |
| --- | --- | --- |
| New source/runtime tests |1 pass, 2 expected failures|All pass within 70 focused tests/subcases|
| Actual full-route controller emissions |3|3|
| Cue absent at Ghost-door opening |Pass|Pass|
| Cue emitted at first appearance |Fail|Pass|
| No new cue at final entry |Fail|Pass|

Raw logs: [before](before-tests.jsonl.gz), [after](after-tests.jsonl.gz).
Actual projected runtime: [before](runtime-before.json),
[after](runtime-after.json). These contain compact logged JSON, not a
per-strike report environment flag. Causal check values come from actual
retained command counts at each milestone. The audio evaluator copies these
declared observations; it does not independently verify their retail premise.

The [final ledger](audio-ledger-v2.json.gz) retains 330 observations, with three
reviewed identities: one boss line and the same completion waveform in A/B.
Both [before](audio-feedback-v2-before.json.gz) and
[after feedback](audio-feedback-v2-after.json.gz) have three
`possible_binding_emitted_unresolved_action_role` observations and 327
unscored identities. The separate [trusted coverage](trusted-controller-coverage.json)
covers only the three existing producers. The
[controller query](query-boss-v2.json.gz),
[reviews](audio-reviews-v2.json) and [hypotheses](hypotheses.json) preserve
source support and alternatives. Initial ledger/reviews/feedback remain
historical; v2 adds the frozen intake's explicit pre-TTK secondary qualification,
with unchanged detections and evaluator counts.

Primary/secondary Wwise event reachability, audible compatibility, native
activation timing and exact predicate equivalence remain unknown. No qualified
retail F5 boundary or original full-mission input replay was supplied. Music
selection and later/remastered/quest choreography are outside this result.
No emulator, commit or push was performed.
