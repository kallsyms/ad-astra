# Final generated-server validation and provenance — October 3, 2026

Validated the current generated implementation without native replay, publishing,
committing or pushing. Production code did not change in this slice. The source,
test, tool and packaging manifest is
`d1c7a4a48161d3680a89a1d8eb28e98c1b3e4360a68bc01a2c1c395afe1b14d4`
(1288 files); it is **not** a hash of the complete dirty worktree. Current notes
and evidence are bound separately by the
[validation record](../captures/rpcs3/analysis/20261003-final-validation/validation.json).

The [durable source index](../captures/rpcs3/analysis/source-manifests/index.json)
preserves six hash-keyed manifests and resolves nine accepted native proofs.
Compared with the latest native production source `e3c217a0`, only three test
files differ: the already accepted behavioral startup audit and this slice's
`devils_lair_entry_phase_test.go` / `squad_initialization_test.go` readability
fixes. Pinned staticcheck flagged repeated side-effecting `r.bit()` operands;
named reset/authority/vector reads now make the distinct consumed fields clear.
No assertion was removed or production behavior changed.

## Final checks

All checks use the exact manifested source on a3950x. The fresh validation tree
contains exactly the intended 760 Go files and 34 discoverable packages; no
unmanifested Go harness or package is present. Separately hashed evidence inputs
are test fixtures only. They are excluded from Docker build contexts and images.

| Check | Result |
| --- | --- |
| All intended tracked/new Go formatting; diff whitespace | PASS |
| `staticcheck@v0.8.1 ./...` | PASS |
| `go test -count=1 ./...`, SQLite | PASS; BAP22.749s, DB7.165s |
| Same full suite, PostgreSQL17 | PASS; BAP22.559s, DB77.009s |
| Python tools requirements + unittest discovery | PASS;289 tests,6 optional skips |
| Node inventory model | PASS;11 tests |
| Playwright1.63.0 Chromium headless shell, `--offline-icons` | PASS |
| Game and auth images, AMD64 and ARM64 | All four build and smoke checks PASS |

Go tests/builds use Go1.26.3; the pinned staticcheck command selected Go1.26.8.
Node is18.19.1 and Python3.12.3. PostgreSQL uses CI's `postgres:17-alpine` and
credentials with an isolated loopback port15439 and per-test schemas. Test
commands are the workflow commands, with `-count=1` added to force execution.
The browser's system libraries/headless shell were already available; its exact
Playwright version was installed in an owned isolated Python environment.
System Python lacked ensurepip, so existing pip bootstrapped that environment
without changing system packages.

The six Python skips require a local proprietary v1.24 schema ELF: quantized
actor-sense extent; statistics/reward record extents; quest completion response
tails; mission completion XP/history alignment; cinematic character-array
alignment; and full family3 framing. Hardware fixtures are present, and the
hardware-only reconciliation test runs. No game binary was copied merely to
remove these optional skips. This is the same bounded CI behavior, not a claim
that every optional RE check executed.

## Validation setup corrections

The first remote pass reused an old working directory containing unmanifested
Lair/Warmind preflight harness packages. Those unrelated files were preserved;
validation moved to a fresh source directory. The source-only snapshot omitted
capture/progress fixtures, so early fresh-tree runs failed on missing inputs.
A separate fixture manifest now binds2243 files (including the renamed Warmind
proof/harness); all hashes match the local tree. The final full SQLite and
PostgreSQL runs pass with complete required inputs. Earlier incomplete runs are
not counted as successful acceptance. No production fix was inferred from those
setup failures.

## Evidence filename supersession

The intended Warmind X evidence included an untagged `preflight_test.go`, which
would become an invalid package during a real checkout's `go test ./...`.
With root approval it was renamed to `preflight_test.go.txt`. Its bytes and
SHA256 remain `3be8137a3e41407a01ab4ee714dec11cf3d3ad5590c05295a528bd145bf5b82d`.
Only that artifact path changed inside the accepted proof; all native assertions
and other artifacts are identical. Explicit proof supersession:

- Previous: `e28eb9a545aa4ade5fc26b7e745094e8ef3e39c7be26a919b462650f4d1c461f`
- Current: `77753b60d06e00868d2e047d93900dd15d156bcdb860089aa4689d2fe5592c65`

The source index records both hashes and the reason. No other accepted proof was
rewritten. Scanning all intended `.go` files found no other evidence package;
the corrected `.go.txt` and proof were included in final file-set verification.

## Packaging and cleanup

Both targets are scratch/non-root images containing their compiled binary and
CA bundle. Game images additionally contain701 original commit objects, HEAD
and minimal bare configuration, with no tree/blob objects, remotes or credentials.
History HEAD is `a0a50198bef1f778ee9e912e5012039cd5f6a6c3`. Image export inspection
checked every regular file and each history object; Docker-injected hosts,
resolver, hostname, console and dockerenv files were distinguished from image
payload. There are no captures, source trees, databases, emulator state or keys.

ARM64 smoke used the existing static userspace QEMU via `--qemu-static`; no host
binfmt registration changed. All smoke containers and the owned PostgreSQL
container/anonymous volume were removed. Running-container names exactly match
preflight: `tf2-archive-steam-client-ipc`, `keen_zhukovsky`, both existing
`d1-tower-pair-*-20260913`, `palworld_tasks_1`, and the existing BuildKit container.
No native game/server processes were started. Browser fixtures and server
processes were disposable and cleaned by the harness. Built image tags remain
local to the remote host for review; nothing was published.

Final note hygiene updates the private-server overview, Guardian/City optional
admission wording, public-world migration status and the initialization review.
It states accepted D/F,J,W,X,AC/AD,Tower/destination coverage while retaining
limits on full retail coverage, revisits, shared mission completion, Moon/Mars
objectives and audible Ishtar preload music. Historical append-only logs were
not rewritten. Root-owned plan/completion logs remain under root ownership.
