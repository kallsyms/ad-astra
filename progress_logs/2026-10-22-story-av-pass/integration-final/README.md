# Final combined story validation

The coherent tree passes the complete default-database Go suite, server build,
staticcheck v0.8.1, and formatting. The separate
[Python discovery run](../integration-final-python/README.md) passes 641 tests
with 14 existing skips. No RPCS3, PostgreSQL, inventory-browser run, commit or
push was performed in this final integration.

## Executed checks

| Check | Result |
|---|---|
| `go test ./... -count=1 -json` | 10,874 passing test/subtest events, including 3,467 top-level tests; 31 passing packages |
| Server command build | Pass |
| `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...` | Pass |
| `gofmt -l` over 1,957 Go files | No unformatted files |
| `git diff --check` in the review workspace | Pass |

Two Go tests retain their existing skips: the inventory-browser fixture and the
PostgreSQL independent-account writer check. Ten packages have no tests. Skips
are not counted as passes. Staticcheck selected Go 1.26.10 through the normal
toolchain mechanism because its pinned version requires Go 1.26 or later.

[Validation](validation.json), [commands](checks.json), the complete compressed
[Go results](go-tests.log.gz), [build output](build.log.gz), and
[staticcheck output](staticcheck.log.gz) retain the execution evidence.

## Exact tree

The dedicated source tree is
`a3950x:/tmp/d1-story-av-20261022/integration-final/source`; its owned temporary
directory is alongside it. Bulk outputs remain under
`/mnt/nas/srv/tmp/d1-story-av-20261022/assets/integration-final` on that host.

The [final overlay](final-tested-overlay-hashes.json) pins all 2,574 current
code, testdata and module files under `v2/`, `internal/`, `testdata/`, `go.mod`
and `go.sum`. Every one matches both the current review tree and the
[tested snapshot](tested-source-manifest.json.gz). The 3,795-file snapshot is
unchanged across execution. Its ancillary seed includes 196 ignored Python
bytecode files, which are not source evidence; four notes have documented
successors in the current tree. All other 3,595 non-cache files match current
bytes. See [the comparison](current-tree-comparison.json) and
[execution stability](source-check.json). The separate Python receipt pins its
own exact current source and libraries.

## Preserved failures and repairs

[Attempt 1](attempt1/checks.json) exposed a production call to a helper defined
only in a test file, plus stale shared Last Array and Wolves fixtures. The
[Promethean repair](../promethean-code/production-build-supplement/README.md)
uses the existing nil-safe positive-demand idiom. The
[Last Array](../last-array/integration-fixture-supplement/README.md) and
[Wolves](../wolves-gambit/integration-presentation-fix/README.md) fixture
corrections earn the source-qualified prerequisites and retain their original
recovery, duplicate-suppression and mutation assertions.

[Attempt 2](attempt2/checks.json) passes the full Go suite and build, then fails
staticcheck. The [final lint overlay](lint-repair-overlay.json) changes 14
error-message prefixes, removes one unused Ruling House test helper, and makes
Last Array's two stateful bit reads explicit before checking their values.
It neither removes a wire assertion nor changes mission predicates. These 12
files are declared successors to the earlier per-mission source receipts.
The complete tests, build and staticcheck were rerun successfully after these
edits; the earlier failed runs remain separate.

This validates registered logic, adapters, projections and wire writers offline.
It does not prove audible playback, recover every native callback, or establish
complete retail parity. Per-mission evidence and remaining gaps are linked from
the [coverage index](../coverage.md).
