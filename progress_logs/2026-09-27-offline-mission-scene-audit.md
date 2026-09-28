# Bounded offline story/public/Lair scene audit

September 27, 2026. Follow-up to the offline admission and actor-publication
stages. Root remained orchestrator; this was the sole repo subagent. No live
emulator/server, controller, assists, commit or push. No production changes.

The bounded result is in
`captures/rpcs3/analysis/20260927-offline-mission-scenes/README.md`, with compact
scene/effect reports and exact six-run pcap/decryption provenance. Full outputs
stay on a3950x under `/home/nickgregory/d1-generated-acceptance-20260926/`.

## Work and findings

Added opt-in `TestOfflineMissionSceneAudit`: actual owned admission followed
by current scene builders for nine authored scenes, initial/refresh/re-entry,
plus three Lair checkpoint templates. It does not reconstruct prior gameplay
or bypass missing historical companion-lease inputs. Added a separate bounded
Lair common-projector trace covering18 policy effects with actual queued
publications; its sink acknowledges batches without a network write observer.

Added `tools/audit_mission_scenes.py` and `tools/offline_schema_record.py`.
The latter reads descriptor layouts from the native ELF; it does not use Go
codec output as its expected fields. Complete raw mismatches and structural
fields remain in the full reports. Dynamic type34/38/41 values outside the
existing actor decoder are explicit unsupported boundaries. No new Ghidra
session was needed or started. Existing ELF/manifest provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.

Compared ten scene snapshots across six independent retail runs. June16 gives
all three story scenes, not three independent runs. Refinery genuinely overlaps
between July27 and July29; only July27 supplies this stage's Blast/Walker
evidence. Venus has one run. September11 Patrol was newly decrypted, its retail
7501/30001 SYN destinations checked, and then evaluated unchanged as the stage
holdout. It is no longer unseen. Steppes285/285, Mothyards341/341 and Venus280/280
show complete authored roster coverage. Two independent Refinery entries have
the same170/179 coverage. Missing records are listed exactly in the evidence;
we did not add retained global-union entries indiscriminately to every scene.

The18 Lair effects emitted all113 per-effect target records from the independent
July27 command extract. Retained authority, reset differences, generated clocks
and seeds prevent a whole-output parity claim. Independently decoded emitted
objective fields+30/+34 retain1/3,2/3,3/3 on commands, nonreset refreshes, and
fresh reset re-entry. This is publication evidence, not inspection of the Go
state map. The initial/refreshed passenger scalar discrepancy is documented:
fresh initialization emits1 then attach/release2/3, versus retail0→1→2 and
checkpoint-template0. The consumer remains unknown; no numeric-only fix was
made. Initial-default omission, retained globals, dynamic parameters and
publication grouping remain explicit gaps. The existing Guardian drop failure
was not investigated or claimed fixed.

Prior migration one-offs (249 story authority records,155 Lair effect records,
88 checkpoint globals) remain historical evidence, not repeated codec tests.
This stage adds current builder/projector composition and independent-run
coverage. Story effects/results, full checkpoint orchestration, late Sepiks,
Shore retail comparison and remaining full-client dispatch belong subsequent
bounded work; see the evidence README's scope list.

## Source and checks

Baseline exact dirty-tree snapshot `source-mission-corpus-before.tar.gz`,1132
files, manifest SHA256
`954fc9fd0c0b10dc351b6c7ae30945bf6fc53158d8576c6446fab15722a39bf2`.
Own checkout: `check-mission-corpus`; existing baselines were preserved.

Checked source snapshot `source-mission-corpus-checked.tar.gz`,1135 files,
manifest SHA256
`0daf3cf473067e50a8cc537ec989909f9cc5ed42fc296feb684e9e74985749f8`.
Every manifest file was hash-verified against the remote checkout, zero
mismatches. Delivery differs only by the tool README addition:
`source-mission-corpus-delivery.tar.gz`,1135 files, manifest SHA256
`f3dfec1ef64af0e5dad82a8392334d4193c5179c4079377856095cbe4dd07d29`;
again zero remote file-hash mismatches. The snapshot helper includes exact
dirty/untracked source and current deletions, not HEAD alone.

Successful commands (full output remains remote):

```sh
D1_AUDIT_OUTPUT=/absolute/mission-scenes.jsonl go test -tags offlineaudit ./v2/internal/bap -run TestOfflineMissionSceneAudit -count=1
D1_AUDIT_OUTPUT=/absolute/mission-effects.jsonl go test -tags offlineaudit ./v2/internal/bap -run TestOfflineMissionEffectsAudit -count=1
go test ./v2/internal/bap -run 'Test(StorySceneReentry|StoryPlayerToken|StoryWorldReplacement|PublicWorldPopulation|LairRefresh|DevilsLairCompletionIdentity|DevilsCheckpointGeneratedPlayers|DevilsLairSepiksInitialRoster|GeneratedMissionsBind)' -count=1
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 -tags offlineaudit ./v2/internal/bap
python3 -m py_compile tools/audit_mission_scenes.py tools/offline_schema_record.py
git diff --check
```

Scene generation0.806s; final effect generation0.475s; focused behavior tests
1.055s. Go edits formatted remotely with `gofmt`. Staticcheck/byte compilation
passed. No production file changed, so the immediately preceding full Go/race
suite was not repeated. No unrelated PostgreSQL/UI/image checks were run.
Heavy builds/output stayed remote; only compact nonsecret evidence was copied.

Full scene report SHA256
`a3c1e36c8c59f721fb9a65426c91707d8aa48b9967ab8f0dfcce07c2e463e2d0`;
full effect report SHA256
`16015ec2100b375bbd09483ca8fcbadf17d245e6c13709be8d540241b7fd3aa4`.
Their generated-input hashes and per-source hashes are retained in compact
reports. No secret decryption summaries, keys or binaries were copied into
tracked evidence. Gameplay containers and serving binary remain untouched.
