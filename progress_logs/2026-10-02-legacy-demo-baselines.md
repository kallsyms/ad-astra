# Legacy explicit demo baseline migration — 2026-10-02

The earlier inventory materializer recognized legacy `titan-light8` demo
appearance but omitted character native values and account history/offers that
fresh explicit seeds initialize. Already materialized databases had no pending
migration to supply those missing inputs.

Added game-schema migration8, `missing-legacy-demo-baselines`, and shared
fill-missing helpers with fresh `seedDefault`. The migration only supplies an
absent `native_values` key and absent account rows. Present null/empty/zero or
custom native data remains unchanged; `CharacterNativeValues` treats null as
no trusted baseline. Raw JSON messages preserve unrelated large integers.
Existing account rows, inventory, character history, counters and earned
receipts are not reseeded.

Eligibility requires explicit demo appearance and no `created_by` key or
account/character import provenance. Import receipts remain authoritative even
when the imported character was deleted. Missing `guardian_intro` chooses the
old tower seed; malformed/null flags are ambiguous and skipped. Account rows
are initialized only for an account with exactly one character. Multiple/mixed
accounts deliberately retain missing account state; independently eligible demo
characters can still receive their own absent native baseline. This is an
additive versioned upgrade, not repair on every open, and does not normalize
the historical level/XP inconsistency or restore destination profile replay.

Behavior checks exercise unversioned and already materialized version7 stores,
both explicit seeds, preserved dismantled inventory/earned receipts/custom
large integers, explicit native null/empty/zero/invalid values, account zero and
custom arrays, created/imported provenance, deleted-import receipts, ambiguous
and mixed accounts, and reopen idempotence. An initial test compared raw nested
JSON ordering across the pre-existing inventory migration; its assertion now
compares JSON values using exact JSON numbers. No production defect was inferred
from object property order.

Validation on the exact source snapshot:

- Local SQLite `go test ./v2/internal/db ./v2/internal/investment -count=1`:
  PASS, 4.150s / 0.470s.
- PostgreSQL17 same packages/command: PASS, 76.600s / 0.186s.
  Used the CI `postgres:17-alpine` image in an owned container on a3950x,
  loopback port15438, isolated test schemas. Removed that container and its
  owned anonymous volume after checks; no server or emulator was started.
- Remote SQLite `go test -race` for the same packages: PASS,
  121.390s / 2.667s.
- Pinned `staticcheck@v0.8.1` for both packages, changed-file gofmt and
  `git diff --check`: PASS.

Source manifest SHA256:
`fb5369fdec473632912ec54a054f3792c8eb239e16345d9ef985e7c979dcce0e`,
1287 files, verified locally and remotely. Exactly four source files differ
from the accepted authored-initialization snapshot: new `demo_baseline.go`
and `demo_baseline_test.go`, plus `migrations.go` and `store.go`, all under
`v2/internal/db/`. Root independently verified the same manifest. No commit
or push was made.

Local operational logs remain ignored; commands/results above are the durable
record. Their SHA256 digests, in SQLite/PostgreSQL/SQLite-race order, are:

- `afbe964efcc75e271d43dfc5c4a49407cff9df101e89313ddfd6d2e0e049fcb2`
- `f6e3605187b29225830a69fff7f1b4775b0d57dfe9345b4947bd63601448ea17`
- `7029f4f0e3d1030a054fc72914b5af54cd5e7c6e1f656ca6794a3f4f1efbefb1`

No unresolved defect remains in this bounded migration. Multiple-character
account provenance remains deliberately insufficient for inferred account
baselines, and inherited level/XP normalization is outside this change.
