# Offline integration receipts

All checks ran on approved `a3950x` copies with `GOMAXPROCS=2`, `GOFLAGS=-p=2`,
the shared Go build cache and private temporary directories. The immutable
`integration-final/source` seed from the preceding mission pass was never
modified or hardlinked. Each staged source is an exact manifest union; private
diagnostic probes and bulk captures are excluded.

| Source snapshot | Validation |
| --- | --- |
| Initial 3,870-file harness/test integration | 11,184 Go cases passed, two skipped; server build; staticcheck v0.8.1; formatting; Python discovery: 658 run, 644 passed, 14 skipped |
| [Guarded Dread v5](dreadnaught-v5/checks.json), 3,875 files | Full Go suite: 11,195 passed, two skipped; server build; pinned staticcheck; formatting |
| [Final source-owned Dread v6](final-v6/checks.json), 3,875 files | All 133 changed-scope Dread/MissionPresentation cases passed; server build; pinned staticcheck; all 2,021 Go files formatted |

The v5 full suite includes the extracted shared publication-retirement behavior.
The final v6 successor adds the narrowly opted-in committed-object identity,
source handoff and two-receiver guards. Its focused run covers the changed Dread
and shared presentation scopes. The final full game collection and all-policy
replay are recorded separately in the [replay report](../replay/README.md).
Unchanged Go scopes inherit the explicit v5 full-suite result. All Python source
and test inputs match the preceding manifest; Python inherits its pinned
Python 3.12.3/NumPy 2.5.3/Pillow 12.3.0 result.

Every source and pinned Python-library manifest is unchanged before/after its
run. [Final staging](final-v6/snapshot-receipt.json) records the exact 42-file
overlay, and [local comparison](final-v6/local-overlay-stability.json) confirms
the tested overlay still matches the shared workspace. The immutable seed and
earlier validated copies remain separate. Bulk logs and source copies are under
`/mnt/nas/srv/tmp/d1-solvability-20261023/integration*` and
`/tmp/d1-solvability-20261023/integration*` respectively; compact manifests,
results and runner sources are retained here.

PostgreSQL and inventory UI code were unchanged. No RPCS3, native gameplay,
commit, push, deployment or external message was performed.

Final root review rehashed 3,477 local implementation/tool/note files against the
validated v6 manifest: [final source check](final-v6/final-local-source-check.json).
There are no missing files or changed code/tool inputs. Five note differences
are pre-existing documentation retained from the earlier immutable seed; the
sixth is the root's current-result update to `notes/offline-mission-regression.md`.
These documentation differences do not alter the tested code, fixtures or
source-bound door contract inputs. The earlier exact-overlay receipt remains a
record of its original check; this later comparison states the final boundary.
