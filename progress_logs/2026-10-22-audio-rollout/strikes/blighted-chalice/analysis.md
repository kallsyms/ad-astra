# Execution record — Blighted Chalice

Authorized remote scratch:
`/tmp/d1-strike-audio-repair-20261022-blighted-chalice` on the research host.
`repo/` contains the exact copied Go source, scripts, content and root fixtures,
plus the retained offline runtime driver. Heavy builds/media remain remote.
Final shared presentation/source files were synced from coordinator integration.
No shared file was edited by this worker.

Executed remotely from `repo/`:

```sh
GOMAXPROCS=4 go test ./v2/internal/bap -run TestBlightedChaliceAudioFullMissionRuntime -count=1 -v > ../baseline-runtime.log 2>&1
GOMAXPROCS=4 go test ./v2/internal/game -run BlightedChalice -count=1 -v > ../candidate-game.log 2>&1
GOMAXPROCS=4 go test ./v2/internal/bap -run 'BlightedChalice|TestOrdinaryStrikePresentationSourceAndColdRegistration' -count=1 -v > ../candidate-bap.log 2>&1
```

Initial candidate cohorts passed. Root review identified that an old late-stage
save could gain historical travel narration on return. The production refinement
arms both optional intents only at a newly qualified third deposit, consumes
them at earned boundaries and retires a skipped approach at Shrine entry. Four
focused lifecycle cases now cover other alias, normal Director, old late Malok
snapshot and skipped approach. The same focused commands ran into
`final-game.log` / `final-bap.log`; all pass. No test expectation or source
fixture was changed to turn a failure into a pass.

The offline driver opens
`activityDefinitions[installedStrikeActivities[335].Selection].Mission.Definition()`
and projects actual emitted commands. Read the JSON after
`CHALICE_AUDIO_RUNTIME ` in the verbose logs into new runtime artifacts.
Synthetic step time is not a recording/server clock registration.

Ledger build executed locally:

```sh
python3 tools/encounter_audio_evidence.py build \
  --bundle progress_logs/2026-10-22-audio-rollout/strikes/blighted-chalice/qualified-bundle.json.gz \
  --matches wxIokoKtOTI=progress_logs/2026-10-22-audio-rollout/assets/strikes/blighted-chalice/mission-matches.json.gz \
  --matches gRMuv8Ikcfw=progress_logs/2026-10-22-audio-rollout/assets/strikes/blighted-chalice/recordings/gRMuv8Ikcfw/mission-matches.json.gz \
  --reviews progress_logs/2026-10-22-audio-rollout/strikes/blighted-chalice/reviews.json \
  --out progress_logs/2026-10-22-audio-rollout/strikes/blighted-chalice/audio-ledger.json.gz
```

Actual query commands select `--controller mix_kng_030_010_30` and
`--recording wxIokoKtOTI --start 550 --end 575` (pass separate flag/value arguments).
[query-summary.json](query-summary.json) records exact command arrays, selected
supported IDs and event IDs. Reviewed frames include every listed positive
context and both recordings' whole route at 30-second resolution.

For baseline, initial candidate, final guarded candidate and scratch control,
the following evaluation ran with corresponding runtime/output paths:

```sh
python3 tools/encounter_audio_evidence.py evaluate \
  --ledger progress_logs/2026-10-22-audio-rollout/strikes/blighted-chalice/audio-ledger.json.gz \
  --candidate progress_logs/2026-10-22-audio-rollout/strikes/blighted-chalice/final-runtime.json \
  --coverage progress_logs/2026-10-22-audio-rollout/strikes/blighted-chalice/trusted-controller-coverage.json \
  --out progress_logs/2026-10-22-audio-rollout/strikes/blighted-chalice/final-feedback.json.gz
```

Use new output filenames on rerun. The control removes exactly one
`presentDirector("hunt")` call in owned scratch, runs only the same full-runtime
test, then restores original bytes in `finally`. It does not modify local
production or trusted coverage. All12 gameplay checks still pass; audio
compatibility changes 12→9, missing 0→3. Final source SHA agrees with local
production and the restoration receipt.

Bank review copies all28 selected banks and exact matching XML roots into owned
scratch. It reads raw HIRC boundaries, event/action fields and XML-located raw
Sound sourceID, checking every reference/controller/event/media combination,
including identical-waveform alternate descriptors. Frozen asset bundles stay
unchanged. The derived qualification is limited to these proven Play paths.

Source extraction copied tag_meta and its libraries into owned scratch, used
the existing manifest-selected
`/home/nickgregory/d1-nexus-population-20261016/packages` view, and verified
compressed blocks before each explicit object/placed/config cohort. There was
one registry object, 11 placed handles and 11 config targets. Integrity receipts
retain zero issues; raw binaries stay remote. The source slot table does not
recover original narration triggers or a native music policy.

`runtime-source-sha256.json.gz` records the exact restored scratch source,
including Go module files. Local Go edits are gofmt formatted; report JSON,
gzip, ledger provenance, owned/restored hashes and diff whitespace are checked.
The selected-account writer/outbox and audible client are not new validation
claims of this direct projection driver. Existing common-source checks and the
coordinator's integrated suite cover broader runtime infrastructure separately.
