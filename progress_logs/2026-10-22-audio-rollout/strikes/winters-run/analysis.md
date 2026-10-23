# Executed comparison and checks

The ledger and reviewed decisions were built before production edits. The baseline driver ran the actual registered JavaScript and production projector, with declared earned-event premises through Results. This is a contract driver, not a retail packet replay. The permanent test logs compact prefixed JSON; offline tooling extracts the archived runtime records.

```sh
# Baseline before script/definition edits (on a3950x exact source copy)
go test ./v2/internal/bap -run '^TestWintersRunAudioFullRuntime$' -count=1 -v
# Final coherent source copy, including parent’s three shared rows
go test ./v2/internal/game ./v2/internal/bap -run 'Winters|OrdinaryStrikePresentationSourceAndColdRegistration' -count=1 -v
```

Both runtime evaluations used the identical `audio-ledger.json.gz` and `trusted-playing-controller-coverage.json`:

```sh
python3 tools/encounter_audio_evidence.py evaluate --ledger progress_logs/2026-10-22-audio-rollout/strikes/winters-run/audio-ledger.json.gz --candidate progress_logs/2026-10-22-audio-rollout/strikes/winters-run/runtime-before.json --coverage progress_logs/2026-10-22-audio-rollout/strikes/winters-run/trusted-playing-controller-coverage.json --out progress_logs/2026-10-22-audio-rollout/strikes/winters-run/feedback-before.json.gz
python3 tools/encounter_audio_evidence.py evaluate --ledger progress_logs/2026-10-22-audio-rollout/strikes/winters-run/audio-ledger.json.gz --candidate progress_logs/2026-10-22-audio-rollout/strikes/winters-run/runtime-after.json --coverage progress_logs/2026-10-22-audio-rollout/strikes/winters-run/trusted-playing-controller-coverage.json --out progress_logs/2026-10-22-audio-rollout/strikes/winters-run/feedback-after.json.gz
```

Evidence queries inspected `md_vns02_020_20` and secondary source seconds 415–430. Both source windows in reviews were visually inspected. The real writer fixture initially omitted its Current when constructing the isolated session; fixing that fixture supplied the explicitly admitted scene, without weakening production readiness guards. Final checks pass. A late-backtracking negative refined the comms producer to the earned travel phase; the final runtime remains identical to graded after output.

Intro/loading/native outro controllers 0/3/4 are outside the playing contract; actual source playback after arrival does not establish that this server driver owns their native initiation. The six remaining missing observations are retained defects/gaps, not scored as successes. Raw media/package state remains on a3950x in approved scratch. No emulator or credentials were used.
