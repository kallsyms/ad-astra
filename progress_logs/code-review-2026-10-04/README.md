# Review evidence

The main review is [../code-review-2026-10-04.md](../code-review-2026-10-04.md).
Detailed reports and per-file coverage records live here. Coverage hashes
describe the reviewed source, including the pre-existing uncommitted research
changes; they do not imply those changes belong to this review.

The `*.go.txt` files preserve temporary probes, formatted for readability.
They are deliberately outside Go package discovery. Their assertions/logs
demonstrate the observed defects; a passing probe is not a passing regression
test for the corrected behavior. No permanent application tests were added.

To reproduce a probe, copy it temporarily into the package listed below with
a unique `_test.go` filename, run the named tests from the repository root,
then remove that temporary file. Use the reviewed source hashes when comparing
results. The API concurrency case is scheduling-dependent. All probes use
disposable local state; none requires a physical console.

| Evidence source | Package | Test selector |
| --- | --- | --- |
| `api-debugapi-probes.go.txt` | `v2/internal/debugapi` | `TestReview1004` |
| `api-accountservice-probes.go.txt` | `v2/internal/accountservice` | `TestReview1004` |
| `persistence-probe-source.go.txt` | `v2/internal/db` | `TestReviewPersistence` |
| `stun-rekey-probe.go.txt` | `v2/internal/stun` | `TestReview1004RekeyRouting` |
| `wire-p224-probe.go.txt` | `internal/stunwire` | `TestReview1004ValidTrailingZeroPublicKey` |
| `checkpoint-probe.go.txt` | `v2/internal/bap` | `TestReview1004CheckpointRetainedScene` |
| `story-review-probe.go.txt` | `v2/internal/bap` | `TestReview(StoryPrefix\|GuardianMixedObject\|AllStoryTableEntries)` |
| `world-probes.go.txt` | `v2/internal/bap` | `TestReview1004(UnknownTowerSensors\|SharedTowerPlayerShapes\|PublicPeerHistory\|SharedTowerCrossing)` |
| `bap-core-probes.go.txt` | `v2/internal/bap` | `TestReview1004(ForeignEnqueueBlocksRetirement\|PublicCacheHistory\|QuestSyncReinitializesParticipation)` |

For example, after copying the relevant source into its package:

```sh
go test ./internal/stunwire -run '^TestReview1004ValidTrailingZeroPublicKey$' -count=1 -v
```

Full-entry catalog audits and their results are also retained. Run Python
audits from the repository root; their original output location is the ignored
`.d1/review-2026-10-04/` directory. The generated Go AST audit is saved as
`persistence-generated-audit.go.txt`; copy it to a temporary `.go` path to run
it. Bulk read transcripts, local build caches, and broad dead-code triage
output are intentionally not retained here. The reports identify concrete
cleanup candidates rather than treating every unreachable helper as a defect.

`go-test.txt`, `race-test.txt`, and `validation.json` summarize the baseline
checks. Optional PostgreSQL/browser/emulator/image validation was not run.
