# Executed checks and retained limits

All Go work ran in the owned remote copy
`a3950x:/tmp/d1-strike-audio-repair-20261022-cerberus/repo`.
The source copy contains current `go.mod`, `go.sum`, `internal`, `v2` and root
`testdata`; no local Go build consumed the Mac's remaining disk space.

```sh
GOMAXPROCS=4 go test ./v2/internal/game -run 'TestCerberus' -count=1 -v
D1_CERBERUS_AUDIO_OUT=/tmp/d1-strike-audio-repair-20261022-cerberus/final-runtime.json \
  GOMAXPROCS=4 go test ./v2/internal/bap \
  -run 'TestCerberus|TestOrdinaryStrikePresentationSourceAndColdRegistration' -count=1 -v
```

The report's `full-mission-runtime_test.go.txt` was copied into the remote
`v2/internal/bap/cerberus_audio_review_test.go` before the second command.
Logs are [baseline-game.log](baseline-game.log) and [final-bap.log](final-bap.log).
An earlier BAP run failed on six missing root-fixture dependencies; the exact
same cohort passed after copying unmodified `testdata`.

The real-runtime control removes one `present("arrival")` call in that scratch
tree, runs `^TestCerberusAudioFullMissionRuntime$` with a separate output path,
and restores the original bytes in `finally`. The receipt checks the restored
SHA256 against the original. [removed-arrival-control.log](removed-arrival-control.log)
records that all seven gameplay checks still passed.

Audio build/evaluation used these commands with repo-relative report paths:

```sh
python3 tools/encounter_audio_evidence.py build \
  --bundle progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/qualified-bundle.json.gz \
  --matches DsjkZGQxn0g=progress_logs/2026-10-22-audio-rollout/assets/strikes/cerberus-vae-iii/mission-matches.json.gz \
  --reviews progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/reviews-current.json \
  --out progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/reviewed-audio-ledger.json.gz
python3 tools/encounter_audio_evidence.py query \
  --ledger progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/audio-ledger.json.gz \
  --controller mss02_030_010_trigger._dialog_sequence
python3 tools/encounter_audio_evidence.py evaluate \
  --ledger progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/reviewed-audio-ledger.json.gz \
  --candidate progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/final-runtime.json \
  --coverage progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/trusted-controller-coverage.json \
  --out progress_logs/2026-10-22-audio-rollout/strikes/cerberus-vae-iii/reviewed-final-feedback.json.gz
```

The control evaluation substitutes `removed-arrival-runtime.json` and writes
`reviewed-control-feedback.json.gz`. The initial conservative bundle gave
unresolved action roles; independently checking three raw voice-bank chains
enabled compatible/missing output grading. That is evidence qualification,
not a production repair or a timing improvement. The current review also
corrects its initial frame-count wording to the actual 64 distinct samples.
The original reviews and evaluation artifacts remain as history.

Music verification executed `tools/wwise_music_semantics.py` against raw bank
`81657363.bnk`, the corrected 404-bank XML dump and the immutable Cerberus
mission bundle, writing `music-verified.json` in owned remote scratch. Its
compressed export retains the raw indexed tree and explicit choice joins.

Read-only Ghidra used the existing `destiny` project and analyzed ELF qualified
by `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Existing `GhidraDecompileRanges.java`, `GhidraDecompileFunction.java`,
`GhidraFindRefsOnly.java` and `GhidraForceDisasmDump.java` ran with
`-readOnly -noanalysis`; temporary normalization was discarded. One combined
normalization encountered ENOSPC. Smaller raw-disassembly checks completed;
the partial output was not treated as complete queue proof. The bounded
findings and unresolved global defaults are in `native-queue-findings.json`.

No production file was edited. No shared presentation-map entry is requested.
The remaining missing cue and music policy are findings, not silently waived
tests or evidence of complete retail presentation parity.
