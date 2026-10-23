# Executed comparison and checks

The baseline test runs the real registered ordinary definition and production effect projector. It supplies explicit reconstructed cohort/scene/actor premises, including bound nonretired zero plus terminal proof. It is not a replay or a second mission simulator. Final production source hashes are identical to intake, and final logged runtime equals both archived trial outputs.

```sh
go test ./v2/internal/bap -run '^TestUndyingMindAudioFullRuntime$' -count=1 -v
go test ./v2/internal/game ./v2/internal/bap -run 'Undying|OrdinaryStrikePresentationSourceAndColdRegistration' -count=1 -v
```

Both runtime outputs were evaluated against the same `audio-ledger.json.gz` and `trusted-playing-controller-coverage.json` using `tools/encounter_audio_evidence.py evaluate`, writing separate `feedback-before.json.gz` and `feedback-after.json.gz`. The runnable query inspected `seq_mars_portal3_cue2`, retaining all source candidates and visual events. Compatible controller count remains 2; missing music remains 10. No proposal was implemented merely to improve that count.

The immutable reviews distinguish media identity from event ownership, original voice/build differences and synthetic/source clocks. The primary already shows lower gameplay at its start; full launch prefix is unproven. Weak arrival evidence cannot justify deleting its existing producer. Nine empty named slots and the populated action/source hashes are retained independently.

The broader final command includes the existing captured terminal/reward test and ordinary/Taken/quest controls. Native fixtures remain under the exact copied `testdata/` tree; no additional capture/progress-log files were required. Bulk media and source-only bank parsing remain on a3950x. There was no live emulator or credential access.

```sh
python3 tools/encounter_audio_evidence.py query --ledger progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/audio-ledger.json.gz --controller seq_mars_portal3_cue2
python3 tools/encounter_audio_evidence.py evaluate --ledger progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/audio-ledger.json.gz --candidate progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/runtime-before.json --coverage progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/trusted-playing-controller-coverage.json --out progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/feedback-before.json.gz
python3 tools/encounter_audio_evidence.py evaluate --ledger progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/audio-ledger.json.gz --candidate progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/runtime-after.json --coverage progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/trusted-playing-controller-coverage.json --out progress_logs/2026-10-22-audio-rollout/strikes/undying-mind/feedback-after.json.gz
```
