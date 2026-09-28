# September 27, 2026 — Shared mission application stages

Implemented the bounded publication change proposed by the
[spawn lifecycle RE](2026-09-27-spawn-lifecycle-re.md). Native `001df644`
decodes the complete S05 chain before its authority passes and deferred callbacks.
Several messages in one enqueue batch do not share this application boundary.
The new shared builder preserves ordered distinct keys in a stage and starts
another stage on a repeated key or role switch. Guardian, story and Lair all use
it. The first Divide drop consequently applies cohort and demand together while
preserving route-before-cohort. No encounter timer or generation workaround was
introduced. The native indirect registration gap and live causal proof remain
unresolved; restoring actual enemies is the next validation task.

The common ordered record encoder backs both the existing sorted-map path and
staged publication. Common response-header construction preserves existing
single-message callers. Logical clocks still reserve one tick per command;
stage headers use the final reserved sequence and consume one response context.
The existing wall-time high-water clock already permits sequence gaps. Complete
effect preflight precedes state/counter commitment. Story reacquires all relevant
session locks, validates leases, and reserves against fresh wire counters rather
than replacing live wire state with stale prepared copies. Only those counters
and prepared changed authority are committed. Guardian keeps its existing
admission lock. Oversized dependent stages and exhausted counters fail atomically.

Reviewed strike secondary publication: player projection rewrites records within
the same incoming boundary, and fan-out forwards each complete row. First-guest
full snapshots remain their existing separate initialization policy. No new
secondary record splitting was introduced. Guardian intro already uses a
multi-record initializer; unrelated stats/results publishers were not rewritten.

## Offline results

The [durable report](../captures/rpcs3/analysis/20260927-mission-application-stages/README.md)
contains counts, explicit raw seed differences, emitted first-drop headers and
retained-state comparisons. Both full Guardian input sources were previously
audited, not withheld runs. Current actual handlers were driven through their
first 1,200 inputs without injecting expected server authority. May and July
each produce two first-drop stages instead of four singleton messages; final
per-input sequences and loaded/unloaded retained encounter state are unchanged.
All raw record differences are independently explained by issued-token-derived
squad seeds, with exact values retained in `summary.json`; none are silently
masked. Lair's 18 effects preserve every ordered record and every refresh/re-entry
byte. Dark Within's 10 structural milestone comparisons equal the previous
report, including its unresolved differences.

Regressions exercise actual projectors and independently decode emitted records.
They cover same-message cohort/demand, role changes, intermediate repeated-key
objective phases, duplicate no-op, retained reset state, late invalid commands,
counter exhaustion after a prepared earlier stage, and oversized-stage rejection.
The updated Guardian behavior test was copied alone onto the prior implementation
and failed as intended: `drop must preserve route boundary then apply cohort and
demand together: 4 messages`.

## Exact provenance and checks

Remote base: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.
Candidate checkout: `check-mission-stages`. Exact dirty/untracked/deleted source
was captured with `snapshot.py mission-stages-checked`, with all 1,141 file hashes
verified remotely. Manifest SHA-256:
`0542c6ddb2b00fed1474dfc77ea9ef197ae4f316a7cbfe9a253b04e4fcab7b5c`.
Archive SHA-256:
`c80a274d122f538634dce625fa621ff6286b20716f6389e306c4fb4496aea76a`.
Names are `source-mission-stages-checked-manifest.json` and
`source-mission-stages-checked.tar.gz`.

Baseline `check-deployment-final` manifest
`13b733a4b6ba36cc80752f6d7a2f2007f23d7a5c24fbcc65a736e3201c4377fc`
has identical production Go hashes to sparse-publication snapshot
`b247c995febd6d6c6e21152e36537937ff2bc95a1199e9c13dc44b3ea4e474b2`.
Its cached `delta-after-*.jsonl` outputs are the singleton baseline. New outputs
are `stages-after-{may28,july30,lair,dark}.jsonl`; full reports are
`stages-comparison-{may28,july30,lair,dark}.json`. Their hashes and check-log
hashes are preserved in the durable summary.

Passed on the exact candidate:

```sh
go test ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go test -race ./v2/internal/bap -run 'Test(StoryStages|StoryStageCounter|OversizedMissionStage|GuardianEffectPublishes|StoryObjectiveDelta|MissionCommandPreparation|StoryProjection|ActorCommands|GuardianCommandRefresh|StoryPlayerToken|LairRefresh)' -count=1
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 -tags offlineaudit ./v2/internal/bap
python3 -m py_compile tools/audit_mission_stages.py
```

All manifest Go files were checked with `gofmt -l`; output was empty. Focused
tests and all four opt-in audits passed before the full checks. Audit commands
use the documented `D1_AUDIT_*` variables and actual-handler/projector tests in
`tools/README.md`. Guardian uses connection 1, limit 1,200, and May's corrected
full-mission source or July 30's decrypted input. The audit runs preceded only
test readability/analyzer updates; production hashes were unchanged. No unrelated
PostgreSQL/UI builds were repeated for this protocol-only change. No commit or
push was performed.

Independent schema decoding uses CA 1.24 ELF SHA-256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with provenance in
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No new native analysis or gameplay process was started. Initial transform and
squad-default omissions, retail whole-message grouping differences, Dark phase
and constructor questions, and actual enemy allocation remain explicit limits.
