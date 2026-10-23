# Final strike integration preparation

Preparation only: no unfinished-tree snapshot, compilation or suite was run.
Wait for root to accept all14 strikes, release the exact frozen overlay and end
cache maintenance before execution. Root owns the source freeze and build lane.

[Applicability](applicability.json) compares this pass with the accepted story
receipts, rather than all dirty files against HEAD. The1,136 tool/UI/database/
module/CI files have no additions, changes or missing files. All1,175 prior
Python discovery source and referenced dependency files also match. The current
CI still pins staticcheckv0.8.1, NumPy2.5.3, Pillow12.3.0 and Playwright1.63.0.
These are preparation comparisons; recheck them when root releases the overlay.

1. Root freezes the accepted second-pass delta over the story baseline, including
   accepted shared successors and new tests/testdata. Verify each accepted pin
   against that overlay; keep mission-local report drivers out unless declared.
   Record complete source hashes before/after the run using the existing
   [story runner](../../2026-10-22-story-av-pass/integration-25/runner.py.txt),
   changing its paths and GOMAXPROCS only. Keep source and output separate.
2. Run the complete default-database Go suite, plain production build and pinned
   staticcheck sequentially on that one tree. Retain full logs, exit codes,
   elapsed time and hashes. Count tests/subtests, top-level tests, packages and
   skips separately. A failure requires a reviewed correction and a newly pinned
   successor; never replace the full suite with selected passing packages.
3. Check Go formatting and diff whitespace in the review workspace, including
   accepted new Go files. Recheck the frozen manifest against review bytes at
   completion; preserve the final exact tested archive and restore receipt.

Proposed exact commands after root releases these paths and the build lane:

```sh
integration_root=/tmp/d1-strike-second-pass-20261022/integration-final
integration_assets=/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/integration-final
export GOMAXPROCS=2
export GOCACHE=/home/nickgregory/.cache/go-build
export GOTMPDIR="$integration_root/go-tmp"
export D1_TEST_POSTGRES=
cd "$integration_root/source"
go test ./... -count=1 -json > "$integration_assets/go-tests.log" 2>&1
go build -o "$integration_assets/d1-v2-server" ./v2/cmd/d1-v2-server > "$integration_assets/build.log" 2>&1
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./... > "$integration_assets/staticcheck.log" 2>&1
```

Execute each command only after the preceding exit code succeeds; the existing
runner provides this behavior and records the receipts. Allow the normal pinned
Go toolchain selection; the earlier staticcheck run selected Go1.26.10. Do not
lower the version or prune the shared cache during execution.

In the review workspace, this is CI's tracked-Go formatting check extended to
accepted new nonignored Go files:

```sh
unformatted=$(git ls-files --cached --others --exclude-standard -z -- '*.go' | xargs -0 gofmt -l)
test -z "$unformatted"
git diff --check
```

No additional Python/UI/PostgreSQL suite is warranted by the unchanged pins.
Inherit the prior [Python discovery](../../2026-10-22-story-av-pass/integration-final-python/README.md)
result as655 run,641 passed and14 skipped; it is not a new run. Retain the prior
explicit PostgreSQL and inventory-browser gaps, so this is not claimed as full
CI parity or pre-push validation. No push is requested.

If the released dependency comparison changes, apply the affected current CI
commands. Python discovery uses `python3 -m unittest discover -s tools/tests -v`
with the pinned NumPy/Pillow libraries; reuse the already verified complete
Python source/dependency receipt rather than omitting its five referenced files.
The UI commands are `node --test tools/tests/inventory_model.test.mjs` and
`python3 tools/tests/inventory_browser.py --offline-icons --output-dir <owned-new-dir>`
with Playwright1.63.0 Chromium. The browser helper itself starts a Go fixture, so
it also needs a build lane. An applicable PostgreSQL run uses the same full
`go test ./... -count=1 -json` with CI's disposable PostgreSQL17 database and
`D1_TEST_POSTGRES=postgres://ad_astra:ci-only-password@localhost:5432/ad_astra_test?sslmode=disable`.
These remain conditional commands, not work started by this preparation task.
