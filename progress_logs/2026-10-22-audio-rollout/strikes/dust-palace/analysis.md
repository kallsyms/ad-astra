# Execution record — Dust Palace

Owned remote scratch: `/tmp/d1-strike-audio-repair-20261022-dust-palace` on the
authorized research host. `repo/` is an exact intake copy of `internal`, `v2`,
root `testdata`, `go.mod` and `go.sum`; the extra test is the retained offline
driver. [runtime-source-sha256.json.gz](runtime-source-sha256.json.gz) records
the restored scratch source hashes. Shared integration continued separately;
the executed source-fixture cohort is 62, not later coordinator counts.

Commands executed remotely from `repo/`:

```sh
GOMAXPROCS=4 go test ./v2/internal/bap -run TestDustPalaceAudioFullMissionRuntime -count=1 -v > ../baseline-runtime.log 2>&1
GOMAXPROCS=4 go test ./v2/internal/game -run DustPalace -count=1 -v > ../final-game.log 2>&1
GOMAXPROCS=4 go test ./v2/internal/bap -run 'DustPalace|TestOrdinaryStrikePresentationSourceAndColdRegistration' -count=1 -v > ../final-bap.log 2>&1
```

The driver is gofmt formatted in the scratch tree. Parse the JSON following
`DUST_AUDIO_RUNTIME ` in the verbose log into a new runtime JSON artifact.
Baseline/final registered emissions are identical because production is
preserved. The control edits only the owned scratch script, runs the exact same
driver, and restores the original bytes in `finally`, including on failure.
Its command is the same focused BAP command with the anchored test name.

The ledger build and evaluation commands use the checked-in tools. Substitute a
fresh output filename on rerun: the tool refuses overwrites.

```sh
python3 tools/encounter_audio_evidence.py build \
  --bundle progress_logs/2026-10-22-audio-rollout/strikes/dust-palace/qualified-bundle.json.gz \
  --matches 5QarYOwCsmE=progress_logs/2026-10-22-audio-rollout/assets/strikes/dust-palace/mission-matches.json.gz \
  --matches LY4brD02Xbc=progress_logs/2026-10-22-audio-rollout/assets/strikes/dust-palace/recordings/LY4brD02Xbc/mission-matches.json.gz \
  --reviews progress_logs/2026-10-22-audio-rollout/strikes/dust-palace/reviews-current.json \
  --out /tmp/dust-review-rerun.json.gz
python3 tools/encounter_audio_evidence.py evaluate \
  --ledger /tmp/dust-review-rerun.json.gz \
  --candidate progress_logs/2026-10-22-audio-rollout/strikes/dust-palace/final-runtime.json \
  --coverage progress_logs/2026-10-22-audio-rollout/strikes/dust-palace/trusted-controller-coverage.json \
  --out /tmp/dust-feedback-rerun.json.gz
```

Actual outputs: `baseline-feedback.json.gz`, `final-feedback.json.gz`,
`removed-complete-feedback.json.gz`, then readable-review revision outputs
`reviewed-final-feedback.json.gz` and `reviewed-control-feedback.json.gz`.
Original `reviews.json` is retained byte-for-byte; `reviews-current.json`
improves prose spacing without changing decisions. Input hashes in both ledger
chains are checked. Superseded formatting-path attempts remain ignored.

Source extraction used copied `tag_meta`, `liblinoodle3.so` and
`oo2core_3_win64.dll` in `source-evidence/extractor/`. The package view was
`/home/nickgregory/d1-nexus-population-20261016/packages`. Each bounded cohort
first called `verify_package_tag_blocks.verify` and required zero issues, then:

```sh
LD_LIBRARY_PATH=<owned-extractor> <owned-extractor>/tag_meta <package-view> \
  -v d1_ttk -p ps3 --extract-dir <owned-tags> <explicit-tag-ids>
```

Cohorts: object `80d019ec`; its 37 declared placed handles; their F29 configs
`80d01d9c..80d01dab` and volume config `80d01dac`. Existing
`package_sensor_catalog`, `package_component_graph` and copied
`package_trigger_volumes` readers preserve typed schemas and offsets. Integrity
receipts remain alongside the report; raw binaries remain remote.

Bank review copied six banks and their matching XML roots into owned scratch.
`wwise_music_semantics.py` checks raw tree topology; direct voice event/action
IDs and Sound media IDs are independently read from raw bytes. Compact bank
hashes/offsets are durable; raw Wwise banks/media are not tracked.

No test expectation, trusted coverage, frozen source match or production cue was
changed to obtain a passing result. Synthetic step time is never compared with
recording seconds. The tests establish this declared traversal and source
contract, without client physics, selected-account delivery or audible playback.
