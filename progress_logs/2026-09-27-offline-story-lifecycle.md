# Offline Dark Within causal lifecycle audit — September 27, 2026

This bounded follow-up to the mission-scene audit makes no production change.
It replaces isolated-delta comparison with a complete adapter/results sequence
and reconstructs all earlier retail authority publications for the compared
control sensors. Scope narrowed to Dark Within before undertaking more Lair
work. No emulator, serving process, FTP, assist, commit or push was performed.

## Evidence and findings

Durable evidence and exact limits:
`captures/rpcs3/analysis/20260927-offline-story-lifecycle/README.md`,
`dark-causal-summary.json` and `dark-phase-inputs.jsonl` in that directory.
The single independently identified completion source is June16 connection9,
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, SHA256
`f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099`.
Other extracts of this run are not independent. No second completion was found
in the inspected catalog/logs; this does not prove no such capture exists.

`TestOfflineDarkWithinLifecycleAudit` exercises owned admission, explicit
adapter domain events, actual durable outbox/projectors and queued payloads,
runtime reopen and duplicate retries. The production results timer runs under
`testing/synctest`, reaching postgame without a wall-clock wait. No expected
server authority is injected. The independent resource parser verifies emitted
account parents and selected-character children. Reward checks preserve the
same two-item receipt and3500 XP in progression slots3/5 after retries; this
tests the current reward policy's persistence/idempotency, not retail awards.

`audit_story_lifecycle.py` independently decodes native descriptors, reconstructs
39 preceding retail transitions and compares generated reset/re-entry snapshots
for lifetime and four objective sensors. After opening publication, lifetime
values match except unresolved `Unknown4C4` (retail45228/generated0). Populated
waypoint arrays match. Hive objective `ff4a0c1a:32:9` remains generated phase2
until completion; retail promotes2→3 in a21-bit delta between frames46827 and
46849, timestamp gap1.995739 seconds. All18 intervening C06 messages decode;
families1,2,3,4,12 cover squads/actors, AI objective, door and player state.
C12 incidents also occur at46837 but their relation was not established.
Do not infer a two-second timer from this observation. At results,110 objective
structural differences are55 pairs of present retail versus absent generated
root fields. Individual native constructor defaults remain unresolved; absence
is not normalized to retail, and preceding retail deltas were not forgotten.

The reusable decoder now handles type23 optional schema handles and type41
dynamic schemas, retaining the explicit null handle. Unsupported types34/38
remain errors in this generic diagnostic (the actor diagnostic is separate).
No serving codec metadata or production generator changed.

## Publication architecture and next scope

`projectStoryCommands` serializes the fully merged state returned from
`applyMissionSensorCommand`, also stored in `MissionAuthority`. Ordinary command
publication is therefore not separated from retained authority. A future typed
apply result can carry retained state and sparse publication separately, but
must preserve newly resolved clocks/seeds/generations, performance and actor
revisions, starting cursor/cohort state, and omission-retained array slots.
Fresh reset/re-entry must use retained active state. Native00256e30/00287cb4
show equal-revision full actor command vectors do not replay, and00256788 gates
cohort generation; that is not all-family full/sparse equivalence. No redesign
was attempted here. Root will schedule this shared boundary separately.

Restoration/Warmind complete causal sequences, actual Continue/return delivery,
Lair late Sepiks/checkpoint orchestration, passenger-scalar consumer semantics
and transition dependency retention remain uncovered. The first Guardian drop
failure remains unexplained.

## Bounded native analysis and teardown

CA1.24 ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
patch provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The owned a7950x read-only Ghidra project was used with
`netbugz/ghidra-mcp:7.0.0` and disposable container
`d1-story-phase-re-20260927`. All20 project file hashes were reverified unchanged
and the container was removed. Seven unrelated Ghidra containers were preserved.

Debug string `objective sensor client update state` at012da210 is loaded by
001993a0, which constructs a0x6a0-byte update-state pool and initializes global
01a1f370. Writer reference00199c7c lies in00199c44. These pointers identify a
follow-up entry point, not phase consumer semantics or objective defaults.
Descriptor011b88bc/schema80802a1b reference/immediate scans found no direct
consumer. No production correction is justified by this bounded trace.
Read-only output remains under a7950x
`/dev/shm/d1-guardian-ship-re-20260927/`: `story-objective-consumer.log` SHA256
`23e3ab28a1d8c98916260041282f0314024720351727d115f56f18a948a25822`,
`story-objective-pool.log`
`22d2ff5e7bcba5f68d07e6dbe33173cd6b93001871d31f1f2c16292812aaf88b`,
`story-objective-refs.log`
`4d9992e52ee4764f8349cf80b44ba1288dd3f18bf1f22b491c73fa0893313347`.

## Exact source and checks

All heavy work stayed in the owned a3950x workspace
`/home/nickgregory/d1-generated-acceptance-20260926/check-story-causal`.
Baseline1135-file manifest SHA256
`f3dfec1ef64af0e5dad82a8392334d4193c5179c4079377856095cbe4dd07d29`.
Checked/delivered source is `source-story-causal-checked.tar.gz`,1137 files,
manifest SHA256
`aebd4ae2ea6546eeb78909b4cd6716fbbbde34485fa12015f10281cb1e8cfbb4`.
Every remote manifest file was hash-verified: zero mismatches. The snapshot
contains actual dirty/untracked source and surviving paths, not HEAD alone;
notes/progress/evidence are outside its source-only manifest. Baselines and
other worktrees were preserved.

Successful checks:

```sh
D1_AUDIT_OUTPUT=/absolute/dark-lifecycle.jsonl go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineDarkWithinLifecycleAudit$' -count=1 -timeout 30s
go test ./v2/internal/bap -run 'Test(MissionCompletionPublishesCommittedRewardIdentities|MissionResultsCountdown|MissionCompletionWithUnresolvedQuestBaseline)' -count=1
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 -tags offlineaudit ./v2/internal/bap
python3 -m py_compile tools/audit_story_lifecycle.py tools/offline_schema_record.py
git diff --check
```

The report-producing lifecycle run took0.452s; exact delivered-source rerun
took0.474s. All manifest Go files pass `gofmt -l`. Independent retained-state
analysis completed; full outputs remain remote: `dark-lifecycle.jsonl` SHA256
`308ed4e5a8b6f1ed6a3a2ccc0591b6435c2548938f980fea2537d174efed8bcd`,
`dark-causal-comparison.json`
`8f625197e9770017ff82a1cd151da91fdc1c73c41d9ff09cdb8c8a25943398ec`.
The intervening C06 extract SHA256 is
`80ab04ecf88d64ac62c387e92e682fb5cf3ac7428b63d2435f7f26bb5f7f7071`.
A temporary remote C06 extraction test was removed before the final snapshot.
No full Go/race/UI/PostgreSQL suite was repeated for diagnostic-only changes;
prior full-suite validation remains the production baseline.
