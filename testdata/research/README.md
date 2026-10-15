# Independent regression fixtures

These are the small, self-contained research extracts needed by Go and Python
regression tests. Tests must work from a clean checkout without local trial
directories or new bulk captures. Existing tracked hardware captures remain in
`captures/`; new regression inputs belong here (or in package-local `testdata`).

`manifest.json` records each extract's original archive path, byte count and
SHA-256. The extracts retain their original bytes, including provenance and
hash pins. Archive paths inside them describe their origin; they are not runtime
dependencies. Only fixture files actually consumed by tests are included, not
whole trials, screenshots, emulator state, or executable game binaries.

Expected values must remain independent of the implementation being tested.
When promoting a new regression, retain the smallest sufficient raw packet,
resource span, or decoded contract and its provenance. Do not regenerate the
expected result with the production encoder or suppress failures when a
required fixture is absent. Keep any additional files read by a fixture beside
it and include them in the manifest.

The Docker build allowlist excludes this directory and package-local testdata.
