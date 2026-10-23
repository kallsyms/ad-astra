# Shield Brothers analysis — 2026-10-22

The production repair adds tracking, bridge, core-approach and munitions VO and
moves the existing tank VO to the authored tank-volume callback. It preserves
the existing arrival, tank-clear, scan and completion cues and all gameplay
effects. Narrative requests remain once-only across duplicate observations,
reconnect and checkpoint recovery. Ordinary Director node 291 and shotgun quest
292 remain distinct.

## Evidence and causal limits

The package registry is `d1edbe7a`; gameplay uses `db5602f1` with Hold
`eff1b0c8`, Deck `ce021118` and Narthex `fe74a4d7`. The immutable
[mission bundle](../../assets/strikes/shield-brothers/mission-bundle.json.gz)
and [catalogue bundle](../../assets/strikes/shield-brothers/catalog-bundle.json.gz)
preserve source scopes and aliases. Six bounded configuration extractions were
independently checked against manifest-selected package blocks. The five used
F29 triggers contain one bubble-reference or volume source each, rather than
empty source lists. Configuration identity establishes which authored boundary
is being bound; it does not recover its original dialogue callback.

The [bank review](bank-review.json) verifies 36 direct primary-event paths through
`CAkEvent -> CAkActionPlay -> CAkSound.sourceID`. The
[qualified bundle](qualified-bundle.json.gz) marks only these proven start
paths. Generic descriptor membership alone earns no playback-direction credit.
Alternative selection and native speech priority remain unresolved.

The intake supplies primary recording `33TU-Fjgnsc` and secondary
`SdL_wsWfPik`. They show the Taken King strike; platform and exact installed patch
remain qualified. Fingerprints compare decoded installed media with both source
audio tracks. Explicit reviews retain distributed support and per-reference
shuffled-time controls, and were checked against sampled route/subtitle frames.
The ledger retains 501 observations: 17 supported identities, 483 unreviewed
candidates and one unmatched reference. Raw candidates remain visible.

The secondary recording supports tracking `472364520.wav` around 121–127 s,
bridge `292269215.wav` around 451–457 s, core approach `958782817.wav` around
543–547 s, and munitions `45564637.wav` around 557–561 s. Primary bridge support
is around 481–487 s. These are matched-landmark support intervals, not audible
onsets or native activation times. Frames show the early tracking passage,
bridge doorway/combat, core approach and Narthex context. Sparse frames do not
resolve exact trigger crossings. Weak tank waveform peaks were left unreviewed;
the tank timing correction instead uses its distinct authored volume and
independent route/subtitle context.

The independent [Prima walkthrough](https://primagames.com/news/destiny-taken-king-shield-brothers-strike-destroy-goliath-kill-bond-brothers)
describes ship traversal, tank, command deck and the brother fight. The later
[Commons transcript](https://commons.ishtar-collective.net/t/shield-brothers/396)
corroborates the dialogue ordering but is not an installed PS3 trigger oracle.
No observed residual was turned into a server delay.

`38817070.wav` is a strong secondary bridge-clear identity. Its original
Baracus/clear/exit condition remains unresolved, so it is retained as unknown
coverage, rather than being guessed from scene entry. Optional reminders also
remain unresolved.

## Music scope

The review includes the two source-linked global music controllers
`d1edbe7a:5:16/17`, descriptors `81657347/81657348`, banks
`81657356/81657363`, with 20 streams. Both contain music tracks, segments,
sequence/switch containers, state/switch actions and playback actions. Available
controller parameter tables do not establish their native eligibility or state
producers. No supported music identity emerged: the largest distinct-landmark
peaks were two in primary and four in secondary, with scattered support.

The catalogue adds alarm, chest pushback, chants and rupture contexts, with nine
additional unique references and no additional identified music controller.
Both recordings were searched for these references; maxima were one and three
landmarks. These are bounded candidate searches, not absence proof. No new
music mask, timer or playback producer was added.

## Executed runtime feedback

The driver executes the registered JavaScript and production `spec.Effects`
projection. It submits admitted contract events through arrival, Hold, tank
terminal, Deck, Narthex, owned scan, both retreat phases and both joint terminals
to Results. Its synthetic step clock has no registration to video time. Separate
negative tests force the actual destination sensor constructor/serializer, so a
quiet script outbox cannot pass as stopped sequence authority.

The remote final check ran in the isolated source tree at
`a3950x:/tmp/d1-strike-audio-repair-20261022-shield-brothers/source`:

```sh
go test ./v2/internal/game ./v2/internal/bap \
  -run 'Test(ShieldBrothers|AuthoredStrikeVehicleDestruction|OrdinaryStrikePresentationSourceAndColdRegistration)' \
  -count=1 -v
```

The runtime test writes one `D1_AUDIO_RUNTIME_JSON=` line. Offline parsing saves
that JSON; the test has no per-strike report-path flag. The final output has nine
F5 emissions across 27 steps and is byte-for-byte JSON-equivalent to the first
repaired output. The focused checks cover stale epoch/foreign scene/observation,
no cue before the reveal volume, duplicate/reconnect retained age, persistent
store reopen, owned death/retry, ordinary/quest separation, native tank terminal
classification, actor retention, and all 14 cold source registrations.

The feedback commands ran locally with durable inputs, using this shape for
each candidate:

```sh
python3 tools/encounter_audio_evidence.py evaluate \
  --ledger progress_logs/2026-10-22-audio-rollout/strikes/shield-brothers/audio-ledger-final.json.gz \
  --candidate progress_logs/2026-10-22-audio-rollout/strikes/shield-brothers/runtime-final.json.gz \
  --coverage progress_logs/2026-10-22-audio-rollout/strikes/shield-brothers/trusted-controller-coverage.json \
  --out progress_logs/2026-10-22-audio-rollout/strikes/shield-brothers/feedback-final.json.gz
```

| Actual candidate | Compatible | Missing within coverage | Unknown coverage |
| --- | ---: | ---: | ---: |
| Original production | 11 | 5 | 1 |
| Final repair | 16 | 0 | 1 |
| Bridge cue removed | 14 | 2 | 1 |

Each run also retains 484 unscored observations. The original production source
fails the reveal negative test at broad Hold scene admission. The bridge-removal
control completes the declared gameplay flow but loses the two supported bridge
observations. Both controls ran only in isolated remote scratch; final source
was restored and the full focused regression passed afterward. Logs and source
hashes are in [controls](controls/controls.json).

This pass establishes offline controller behavior and declared source-boundary
invariants. It does not establish original retail causality, client audibility,
F5 wire order in a live selected account, native checkpoint traversal or a new
full gameplay acceptance. No emulator or live server was started.
