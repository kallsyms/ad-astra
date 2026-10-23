# Final Python tool validation

The current CI unittest discovery completes successfully: **655 tests run,
641 pass and 14 skip**, with no failures or errors. The skips are existing
private immutable restoration-fixture checks and local v1.24 schema-ELF checks;
they are listed individually in [the complete results](test-results.json.gz).
No skipped test is counted as passing.

The [exact command and environment](validation.json) use Python3.12.3 with
NumPy2.5.3 and Pillow12.3.0, matching the current authoritative
`tools/tests/requirements.txt`. The command is
`python3 -m unittest discover -s tools/tests -v`; `-v` adds reporting detail to
the unchanged CI discovery selection. It runs in the exclusive
`a3950x:/tmp/d1-story-av-20261022/integration-final-python/source` tree, with
an owned `tmp/` directory and the hash-pinned integration25 Python libraries.
The tests use their existing mocks; no RPCS3 or gameplay trial was launched.

All 951 current tracked or nonignored tool files are copied, including the
uncommitted new analysis/audio helpers and tests. Ignored caches and private
local state are excluded. The copied tools are byte-identical to integration25's
already pinned Python source; [the comparison](current-versus-integration25.json)
has no changed or removed tools. The current CI workflow is also pinned.

The snapshot includes 218 exact supporting capture/testdata/replay files and
five additional referenced schema/catalogue/module files. All equal both their
seed and current durable repository bytes. The
[final 1175-file source manifest](source-manifest-after.json.gz) equals its
[pre-test manifest](source-manifest-before.json.gz). The
[1576-file library manifest](python-library-manifest.json.gz) is also unchanged
across testing. [Local source stability](local-source-stability.json) verifies
that every tested source still equals the review tree. No tool, evaluator,
fixture or original capture bytes were edited.

The initial minimal snapshot omitted five referenced files, producing five
missing-file errors in a 650-test run. The complete
[initial log](python-tests-attempt1.log.gz) and
[initial validation](validation-attempt1.json) are preserved. The
[added dependency receipt](referenced-dependency-source-receipt.json) identifies
the unchanged schema, two sensor catalogues, Devils' Lair script and RPCN ticket
helper needed by discovery. This was a snapshot preparation correction; the
failed attempt is not included in the successful total.

The [passing verbose log](python-tests.log.gz) retains every test result and the
existing dry-run diagnostic output. Bulk source, logs and pinned dependencies
remain on the authorized host/NAS; no media or game executable was copied.
Root owns the separate final Go snapshot and full repository integration.
