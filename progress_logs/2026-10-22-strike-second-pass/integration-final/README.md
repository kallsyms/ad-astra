# Coherent strike second-pass integration

Status: validation complete; root final review pending. The complete Go suite
and production server build pass on the exact [immediate predecessor](attempt2/tested-source-manifest.json.gz).
The final source differs by one reviewed, equivalent test failure-message
formatting line; it passes the affected Echo tests and full pinned staticcheck.
Every production byte is identical to that full-Go/build predecessor. This
boundary is explicit in [validation.json](validation.json).

| Check | Exact source and result |
| --- | --- |
| Complete `go test ./... -count=1 -json` | Immediate predecessor: **11,063 passing tests/subtests**, **3,552 top-level tests**, **31 passing packages**; two existing tests skipped and ten packages contain no tests. 410.50s. |
| Plain `go build ./v2/cmd/d1-v2-server` | Same predecessor: pass, 2.66s. Built binary is byte-identical to the final retained production artifact. |
| Final affected Echo tests | Final source: 13 tests/subtests, seven top-level, pass. 38.55s including compilation. |
| `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...` | Final source: pass, 68.14s; normal Go1.26.10 toolchain selection retained. |
| Go formatting / whitespace | All 1,984 tracked and accepted new Go files formatted; `git diff --check` passes. |
| Source / archive stability | All 3,820 final files unchanged across final checks; all 2,599 copied review files match. Archive contents and actual extraction both match every final hash. |

The source starts with the immutable, manifest-verified 3,795-file story
integration-final. The [local overlay](local-overlay-manifest.json) copies exact
final nonignored `internal/`, `v2/` and `testdata/` bytes. The final
[baseline delta](baseline-delta.json) has 61 modified and 27 new files, with
[all 88 hashes pinned](recorded-pin-crosscheck.json) by accepted reports or the
two root-reviewed test successors. No remote-only worker report driver was
included. Two ignored baseline Python bytecode files under
`v2/internal/accountservice/downloads/__pycache__/` are explicitly omitted;
they are generated cache, not a source correction. Root reviewed the omission
before any compilation.

The [snapshot receipt](snapshot-receipt.json), [final tested manifest](tested-source-manifest.json.gz)
and [post-check manifest](source-manifest-after.json.gz) retain exact source
identity. The [current-review comparison](current-review-source-stability.json)
checks every copied code/testdata file. [Formatting](gofmt.json) excludes one
root-reviewed historical, untracked capture experiment outside both baseline
and final source. Its original bytes remain intact; the initial broader
[preflight result](broad-gofmt-preflight.json) is preserved. No historical
capture was reformatted to obtain a passing result.

The original full runner is retained in [runner.py.txt](runner.py.txt).
It runs full Go, plain build and pinned staticcheck sequentially with
`GOMAXPROCS=2`, the owned Go temp directory, the shared cache and explicit empty
`D1_TEST_POSTGRES`. The final [successor runner](lint-successor-runner.py.txt)
uses the same hashing/receipt mechanism with root-approved focused Echo and
full staticcheck commands. The [final command receipts](checks.json),
[predecessor full receipts](attempt2/checks.json), [full Go log](attempt2/go-tests.log.gz),
[final Echo log](focused-go-tests.log.gz) and [final staticcheck log](staticcheck.log.gz)
are preserved. All source snapshots and full raw logs remain on NAS.

Two reviewed integration corrections are retained transparently. The
[first full run](attempt1/checks.json) failed one ordinary Undying restriction
subcase plus its parent: an old exact restored-command list omitted the accepted
committed `music-stop`. Root reviewed the actual script and approved only the
[expected-slice correction](test-successor.patch). Ordinary now expects
`music-stop → lower-finished → upper objective`; Taken and Taken-quest stay
unchanged. All state, gate, door, map/lifetime, waypoint and population assertions
remain. The focused three variants passed, then the full suite and build passed.
The [failed source/archive receipt](attempt1/archive-receipt.json),
[assertion output](attempt1/failure-undying-restriction.txt) and
[reviewed successor](root-approved-test-successor.json) are preserved.

That predecessor's full staticcheck then found one S1038 in an Echo test.
Root approved only [this one-line patch](lint-successor.patch):
`t.Fatal(fmt.Sprintf(...))` becomes `t.Fatalf(...)`, with the same format and
argument. The condition, fatal result, successful path, imports and production
bytes do not change. Root directed focused affected tests plus full staticcheck
on the final source, avoiding another eight-minute full suite for a failure-message
formatting change. [The review/validation boundary](root-approved-lint-successor.json)
and [predecessor source/archive](attempt2/archive-receipt.json) record that
choice. The final result does not claim a new complete Go run on the final
one-line test-message successor.

[Applicability recheck](applicability-recheck.json) confirms all 1,136 selected
tool/UI/database/module/CI files unchanged. [Python dependency recheck](python-applicability-recheck.json)
confirms all 1,175 prior discovery-source/dependency files unchanged. The prior
Python result—655 run, 641 pass, 14 skip—is inherited, not a new run. No new
PostgreSQL or inventory-browser run was warranted by these unchanged pins.
The Go skips remain explicit: the inventory browser fixture is opt-in, and the
independent concurrent-writer test requires PostgreSQL rather than SQLite's
single writer. Neither is counted as passing. This is offline integration,
not full CI parity or new native gameplay/audio acceptance.

The final NAS archive is
`/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/integration-final/final-tested-source.tar.gz`,
SHA256 `ff4b810f8d9978183fce6617582687a38e31adc1bd4c468824f666f2621a27f6`.
[Archive restoration receipt](archive-restoration-receipt.json) verifies every
archived regular file and a real extraction of all 3,820 files. The built server
SHA256 is `a6eb6d894e958bf89fbdf578235cc5d91ed1ce4fabf49b89b752880d3693c104`.
[Artifact hashes](artifact-hashes.json) cover the complete small report, including
both attempt histories. Source and owned temp remain preserved pending root's
cleanup boundary. No RPCS3, gameplay memory operation, commit or push ran.
