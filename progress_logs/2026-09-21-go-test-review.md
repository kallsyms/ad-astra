# Go test quality review — 2026-09-21

Reviewed the current working tree, including the shared-codec, structural-routing,
and equipment-eligibility changes from this session. No production or test code
was changed during this review.

## Scope and method

The inventory contains 274 Go test files, approximately 78,018 lines including
helpers, and 1,648 top-level test declarations found by a textual inventory.
The two BAP packages account for 1,296 of those declarations. All files were
inventoried; suspicious tests and representative behavior tests were inspected
with their implementations. This is targeted manual review across the inventory,
not a claim that every assertion was individually audited.

Four deliberately incorrect implementations were tested using Go's `-overlay`
option. Overlays left the actual working tree untouched. Findings below record
the changes and outcomes so the evidence does not depend on local probe files.

## Confirmed findings

### 1. SignOn duplicates codec coverage while missing its own clock behavior

`v2/internal/signon/signon_test.go:13` and the rest of that file substantially
repeat `internal/signon/signon_test.go`. Following consolidation, the v2 package
mostly forwards to the canonical codec; its distinct responsibility is supplying
live defaults and translating options.

Every v2 test explicitly supplies `ServerTime`. Changing the default assignment
in `liveOptions` from `time.Now()` to `time.Unix(0, 0)` left **all 13 v2 SignOn
tests passing**. The suite does not protect that important adapter behavior.

Recommendation: retain wire-layout, request parsing, and response-mode contracts
in the canonical package. Replace redundant v2 cases with adapter behavior:
default time within a bounded interval, derived expiry, explicit expiry and
refresh overrides, and explicitly zero feature flags. Keep a small public-entry
integration check. Do not delete the adapter suite wholesale.

### 2. The player-stat removal test uses the production policy as its oracle

`v2/internal/bap/sensor_records_test.go:10`,
`TestDarkWithinEffectsCannotReplayReferencePlayerStats`, computes both forbidden
input records and forbidden output records with `keepLiveMissionEffect`.
It checks consistency with that predicate, not whether the predicate is right.

Changing the predicate to exclude variant 15 but **allow variant 17** still passed
this test. The adjacent
`TestMissionResultsRetainControllerTransitionWithoutCapturedClock` failed with
`replayed mission clock/statistics`, because it independently names the forbidden
families. This is a weakness of the individual test, not proof that the whole
suite misses the bug.

Recommendation: replace the circular assertions with explicit expected sensor
identities, demonstrate that forbidden records exist in the input, and compare
the retained records' bits/order independently. Consolidate with the existing
controller-transition and opaque-record tests where their cases overlap.

### 3. The inventory initialization test passes with no inventory

`v2/internal/bap/api_inventory_test.go:10`,
`TestAPIInventoryDeltaHasNoMissionInitialization`, only loops over returned
parents and children, checking for forbidden content.

Changing `BuildAPIInventoryUpdate`'s final return to
`(ResourceList{}).MarshalPayload()` still passed this test.
`TestAPIInventoryProjectsLock` in the same file failed with `missing item
reference`, so the suite already contains a stronger positive check.

Recommendation: combine the no-initialization assertions with explicit expected
inventory content. Check item references, equipment/account information as
applicable, and absence of gameplay initialization in the same scenario. The
current negative-only test contributes little as a standalone case.

### 4. A legacy serializer test checks only output width

`internal/bap/server_test.go:6910`,
`TestWriteParent0Class1Field3Field3Block`, asserts 265 bits and 34 bytes.
Changing the helper's first 64-bit value from 1 to 0 left the test passing.
No broad mutation run was performed for this legacy change.

Recommendation: if this experimental serializer remains supported, assert
decoded field values or an independently grounded wire vector as well as width.
If the associated bootstrap mode is retired, remove the implementation and its
tests together. Adjacent leaf tests with independent expected bytes should not
be discarded merely because they are short.

### 5. Destination experiment tests reproduce the patch recipe

`v2/internal/bap/projector_test.go:2422`,
`TestProjectDestinationThreeBitCandidateModes`, repeats production's candidate
entry lists, anchor arithmetic, and bit-writing helpers to build the expected
body. Compare `reefSelectedBodyExactThreeBitEntries` in `projector.go:1964`.
An incorrect shared anchor or bit-writing interpretation can affect both sides.

`TestDreadnaughtProjectionTargetsCorrectedSourceSlot879` at line 2482 only checks
constant arithmetic; it never calls the projection. It cannot establish that the
named projection actually updates slot 879.

Recommendation: keep an independently decoded projection test that checks the
intended slot and preservation of neighboring entries. Consolidate generic
copy/set/bounds behavior instead of restating each experiment's recipe. Retire
bisection-mode tests together with unused modes after checking their callers.
The fixture comparison matrices nearby remain useful RE evidence; retain that
evidence even if it moves out of the normal unit suite.

### 6. The resource round-trip test is subsumed by stronger codec tests

`v2/internal/bap/frame_test.go:103`, `TestResourceListRoundTrip`, marshals a
constructed list, parses it, then compares the second serialization with the
first. It does not even compare the decoded fields with its input structure.
This is a legitimate stability invariant, but weak evidence for wire correctness.

Both paths now use `internal/bapwire`. `internal/bap/resource_test.go` already
checks independent bytes, decoded fields, truncation, impossible allocation
counts, and captured resource frames.

Recommendation: remove this redundant single example when moving common codec
coverage to its owning package. Preserve the independent vectors, capture
regressions, and malformed-input cases. A broader round-trip property test could
be useful, but is not needed merely to replace one deleted test.

## Additional consolidation opportunities

- `TestAccountDispatcherDoesNotBroadcast` (`api_inventory_test.go:47`) correctly
  tests exclusion of a different account, but would also pass if dispatch always
  selected nobody. Pair it with a valid event delivered to the matching account
  and observable non-delivery to the other account; retain account/session/closed
  session edge cases. This is missing positive coverage, not a reason to delete
  isolation assertions.
- Normalizing test names, whitespace, and line comments found 24 duplicate-body
  groups: 18 STUN, five HTTP, and one SignOn. HTTP/STUN still have separate
  implementations, so removing one side's tests now would remove coverage of
  that implementation. Consolidate contracts when consolidating the code.
- `TestPrimaryTowerFixtureSourcesUseNoPeerGoldCapture` (`fixtures_test.go:15`)
  contains the tautology `assertGoldSource("tower-solo-gold",
  towerSoloGoldFixtureSource)` and a long mapping of names to production source
  constants. Provenance matters, but this maps configuration more than it tests
  peer-free output. Preserve fixture integrity checks and actual peer-exclusion
  behavior; remove the tautology and centralize repetitive catalog validation.

## Coverage worth keeping

Examples inspected that exercise meaningful contracts:

- Mission state transitions, non-clear values, stale event ordering, admission
  gates, and virtual-clock liveness (`v2/internal/game/warmind_test.go`,
  `v2/internal/bap/mission_liveness_test.go`). Tiny wrapper tests call substantial
  shared assertion helpers; line count alone would misclassify them.
- Concurrent room capacity, seat reuse, reservations, and batch atomicity
  (`v2/internal/bap/world_capacity_test.go`).
- Account/character isolation, idempotent rewards, stale revision rejection, and
  reopen persistence (`v2/internal/db/state_audit_test.go`,
  `v2/internal/db/announcements_test.go`).
- Independent capture/schema comparisons and absent-versus-explicit-zero
  boundaries (`v2/internal/bap/squad_member_initialization_test.go`).
- Recent Director field-order/malformed-input tests and selected-account
  capture truncation, duplicate/missing records, nested-state, and coalescing
  tests. These target the failure modes behind the structural-parsing change.
- Recent equipment eligibility tests specify expected reasons independently of
  the shared checker, exercise mutations, and check exotic swaps and rollback.
  They are not merely assertions that two callers of one helper agree.

## Validation and priorities

`go test -json -count=1 ./...` passed for all 25 packages with tests. The opt-in
`TestInventoryBrowserFixture` was skipped. This was the ordinary SQLite run;
it does not establish PostgreSQL or browser validation. BAP package elapsed
times were approximately 13.9 seconds (legacy) and 21.9 seconds (v2). The longest
individual test observed was `TestSelectedAccountLargeOpaqueRowsStayFixtureBacked`
at approximately 5.9 seconds. These are one-run observations, not benchmarks.

The first cleanup should consolidate overlapping assertions and strengthen
oracles, especially SignOn's defaults and the circular stats test. Next, place
shared-codec tests with their implementation. The large historical experimental
test families require decisions about their corresponding production modes;
deleting those tests alone would hide that maintenance burden.

The audit supports specific removals and rewrites, not a defensible estimate
that some large percentage of the suite is useless.
