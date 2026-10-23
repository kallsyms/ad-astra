# Echo Chamber audio repair — 2026-10-22

Completed ordinary Director node 294 review. The existing capacitor narrative
was produced on arena re-entry, but omitted when the player normally cleared
the two initial harpy squads. The production change adds the existing
`presentation/capacitor` after the earned `initial_charge` activation demand.
All five existing cue bindings remain; no shared binding, music mask, native
sequence delay, timer, reward, actor or wall policy changes.

The unchanged script failed the new earned-release check and projected four
cues on the complete synthetic route. The repaired script projects five and
passes 106 focused tests/subcases, plus 11 launch/retry alias tests/subcases.
This is an offline registered-script and production-effect validation, with
synthetic admitted observations. It is not retail audio playback, a native
full-mission replay, or a gameplay completion claim.

## Source and full-activity review

The [inventory row](../inventory.json) identifies scenario 80fe014b,
activity 4328fcca, ordinary 294 and primary registry de6a20d5. The
[worker contract](../../strike-worker-contract.md) governed this pass.
The [mission bundle](../../assets/strikes/echo-chamber/mission-bundle.json.gz)
contains 11 non-null mission controllers, 26 banks and 23 decoded unique WAVs.
The [catalogue bundle](../../assets/strikes/echo-chamber/catalog-bundle.json.gz)
retains 295 controllers and 135 references, including 14 ambient/public-event
music controllers. Membership does not establish ordinary mission activation.
[Controller review](controller-review.json) covers every mission controller,
the complete catalogue joins for its media, and the music inventory.

Primary [hW721RU7giI](https://www.youtube.com/watch?v=hW721RU7giI) has
1452.431383s analyzed audio. Reviewed 49 uniformly spaced frames at 0, 30, ...1440
seconds across the entire recording, then 21 focused frames around the first
capacitor release and a later retry. The
[full contact sheet](contact-full-a.jpg) and [frame hashes](context-full-a.json)
show the opening traversal, three southern barriers, northern ascent, arena
harpies, first deposit, boss combat, deaths/retries and final mission ending.
This coarse review does not establish events between samples.

Secondary [v6CfRhPcgeE](https://www.youtube.com/watch?v=v6CfRhPcgeE) supplies
an independent 13-frame focused arena comparison. Both recordings appear to be
the original TTK strike; exact console, installed patch and voice edition are
unverified. Secondary audio 863.480453s/video 862.63s both start at zero but differ
by 0.85s at their total boundary. Only their common paired interval is used;
no internal offset or native clock registration is inferred. The assets'
[primary scan receipt](../../assets/strikes/echo-chamber/scan-receipt.json) and
[secondary receipt](../../assets/strikes/echo-chamber/recordings/v6CfRhPcgeE/scan-receipt.json)
pin source and query hashes. [Input hashes](input-hashes.json) pin this review.

The [2015 Prima guide](https://primagames.com/news/destiny-taken-king-echo-chamber-strike-find-relics-beat-restorative-mind)
describes the arena harpies preceding the summoning relic/capacitor, then the
boss. The [2017 transcript](https://www.ishtar-collective.net/transcripts/echo-chamber)
places the capacitor instruction before the initial deposit response. These
sources corroborate the sequence, not PS3 patch identity or exact trigger
volumes. The later transcript's ordinary variant and version remain qualified.

## Audio and causal decision

The existing cue maps to de6a20d5:5:8, sequence 80feb063, config 80feb056,
descriptor 80feb086 and media 82013947.wav. Its WAV hash is
ad32e1fc2706879c17f3fe248b0c9f13297909308126fc0802aaebe1a232545c.
The full catalogue has the same unique controller candidate for that media.

- A: 7 landmarks support903.558–905.532s on a retry. The matching subtitle is
  visible at 903/905, before carrying and the deposit response at 915.
- B: 35 landmarks support579.617–581.544s. Initial harpy combat precedes the
  Disrupt objective at 579 and matching subtitle at 581; the deposit response
  follows at 590.
- A's first attempt has only 3 fingerprint landmarks at 553.680–554.260s and
  remains a candidate. The subtitle at 555 independently places the instruction
  after the charge becomes available and before the initial deposit.

See [A focused frames](contact-capacitor-a.jpg),
[B focused frames](contact-capacitor-b.jpg), their hash manifests
([A](context-capacitor-a.json), [B](context-capacitor-b.json)), and
[review decisions](audio-reviews.json). These intervals are measured landmark
support, not audible onset or server activation. The exact native
predicate/event volume remains unrecovered. Emitting at the already implemented
earned charge release is an explicit reconstruction within this observed
sequence, using the same existing cue as re-entry.

Existing arrival, Arc-source, initial-deposit and completion producers remain.
The initial-deposit sequence's authored 2s delay stays native-owned. Organic-Vex,
ascent and bridge-entry audio have positive package/media evidence, but exact
activation volumes are unresolved; Taken/Wolves branches also lack native
variant predicates. No new producer is added for those cases. No absent match
was used to delete a cue. Native speech priority, deferral and drop-budget
[findings](../cerberus-vae-iii/native-queue-findings.json) do not justify
simultaneous new ending calls or an invented serialization delay. Retry audio
can repeat in retail; the existing durable narrative-once policy is retained
and its difference is recorded rather than asserted to be native-equivalent.

## Actual runtime and feedback

The new test reuses earned-checkpoint helpers, the registered JavaScript,
SQLite persistence and production `echoChamberEffects`. It checks partial,
stale-generation and zero-demand harpy observations, an actual nonempty arena
projection without future F5, earned charge-before-narrative command order,
VM reopen, observation restart, checkpoint retry without duplicate narrative,
restoration of the actual carry object, and a cold constructor with stopped
marker 255 and StartTick -1. The full synthetic route uses accepted interaction
revisions, current-life fixed-actor death evidence and the actual Results
transition. It projects retained presentation commands and logs compact JSON;
there is no report-path environment flag or shadow simulator.

Owned remote workspace: a3950x:/tmp/d1-strike-audio-repair-20261022-echo-chamber.
The [source receipt](remote-source-receipt.json) pins tested source and raw log
hashes; [script hashes](script-hashes.json),
[baseline source](baseline-echo-chamber.js.txt) and
[production diff](production-diff.patch) isolate the single-line repair.

| Check | Result | Evidence |
| --- | --- | --- |
| Unchanged script + three new tests |2 pass, 1 expected boundary failure; 4 emitted cues|[raw log](before-tests.jsonl.gz), [runtime](runtime-before.json)|
| Repaired `TestEcho\|TestOrdinaryStrikeArrivals` in game+bap |106 tests/subcases pass; 5 emitted cues|[raw log](after-tests.jsonl.gz), [runtime](runtime-after.json)|
| Existing Venus alias launch/completion/retry identities |11 tests/subcases pass|[raw log](alias-tests.jsonl.gz)|
| Sound query and evaluator |226 observations, 2 manually supported identities|[query](query-capacitor.json.gz), [ledger](audio-ledger.json.gz)|

`encounter_audio_evidence.py evaluate` consumes each actual runtime artifact
and the separate [trusted coverage](trusted-controller-coverage.json) for the
five existing producers. The [before feedback](audio-feedback-before.json.gz)
has 2 `unknown_audio_action_role` observations; the
[after feedback](audio-feedback-after.json.gz) has 2
`possible_binding_emitted_unresolved_action_role` observations. The other 224
unreviewed identities remain unscored. An initial evaluator invocation used an
unaccepted coverage-object shape; its output is retained separately as
[unaccepted coverage feedback](audio-feedback-before-unaccepted-coverage-object.json.gz).
The reported comparison uses the corrected fixed list for both candidates.

The gain is implemented controller presence at the reconstructed earned
boundary. Primary versus secondary Wwise event reachability, audible
compatibility, precise timing and native trigger equivalence remain unknown.
There is no qualified retail F5 boundary for this strike in the supplied
capture audit. [Hypotheses](hypotheses.json) and
[validation](validation.json) preserve these limits and exact commands.
No emulator, commit or push was performed.
