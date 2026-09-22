# Go test cleanup — 2026-09-21

Removed the redundant or unnecessary cases identified in
`progress_logs/2026-09-21-go-test-review.md`, following the user's request to
delete them rather than expand the suite.

- Removed ten duplicate v2 SignOn tests. Retained the success adapter smoke
  test with explicit refresh, retail default expiry/refresh coverage, and the
  explicit-zero feature-flag override. Canonical SignOn retains codec coverage.
- Removed the circular player-stat filter test; retained independent forbidden
  sensor-family, controller-transition, and opaque-record tests.
- Removed the negative-only inventory initialization test; retained lock
  projection coverage with expected item presence and absent gameplay fields.
- Removed the legacy serializer length-only test.
- Removed the destination candidate patch-recipe test and the constant-only
  Dreadnaught slot arithmetic test. Preserved capture comparison matrices.
- Removed the redundant resource-list round-trip test. Canonical resource codec
  coverage retains wire vectors, captured frames, and malformed-input cases.
- Removed two unused assertion helpers, two unused SignOn fixture constants,
  and the Tower source constant's self-equality assertion.

Total: 16 test functions removed. No production behavior changed. HTTP/STUN
tests for distinct implementations, account-dispatch isolation checks, and
independent capture/behavior tests remain. This deletion pass does not fill the
additional coverage gaps documented in the review.

Validation: focused affected-package tests, staticcheck v0.8.1 on those packages,
the full `go test ./...` suite, Go formatting, and `git diff --check` passed.
The full suite used its ordinary local configuration; this was not a PostgreSQL
or browser validation run.
