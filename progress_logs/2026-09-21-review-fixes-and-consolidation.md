# Review fixes and consolidation — 2026-09-21

Follow-up to `2026-09-21-clean-server-api-review.md`. The review and its coverage
ledger describe the pre-fix revision; they remain historical evidence.

## Five reproduced defects

Commit `3218dd5` fixes activity-preparation ownership, native inventory capacity,
destination equip actions, occupied quest successor keys, and scoped-account
helmet preference inheritance. Quest rewards and mission advancement use an
insert-only operation; failed completion rolls back instead of adopting an
existing item. Duplicate authenticated main connections are treated as ambiguous
and receive no cross-stream preparation.

Destination UI actions use the definition's equippable flag when transferring;
the destination mutation remains authoritative for class, level and exotic
restrictions. The browser test now drops directly from vault to the equip zone.

Validation: full `go test ./...` using SQLite and PostgreSQL 17;
`staticcheck@v0.8.1 ./...`; tracked Go formatting and diff checks; inventory Node
model tests; Playwright 1.63.0 browser integration against disposable servers.
Behavior tests exercise account isolation/ambiguity, the twentieth and twenty-first
material slots, collision rollback, and a helmet preference differing from the
source appearance. No emulator trial was required for these server/API defects.

## Sequential consolidation queue

Each area is reviewed and verified separately. Protocol/policy differences are
preserved unless evidence establishes they are accidental.

1. STUN wire/crypto operations and shared diagnostic algorithms.
2. HTTP tickets, auth envelope, content and fallback handling.
3. BAP generated request/protobuf codecs, mode-16 records, shared bit operations.
4. Character appearance codec and helmet field handling.
5. Progression transaction operations.
6. Transition rewriting primitives and explicit sequence policy.
7. Mission squad observations, combat completion policy and liveness scheduling.
8. Common listener wiring, UI bucket metadata and character enum normalization.
9. Remaining exact research/helper duplication, with explicit evidence limits.

The opaque payload and unrecovered mission-policy findings are separate from
this consolidation request. Sharing an implementation does not establish retail
semantics for a reconstructed policy.

## STUN consolidation

Both listeners now use `internal/stunwire` for binding/NAT records, P-224 DER,
Murmur/Tiger/MAC and IV algorithms, CBC packet encryption, and diagnostic
candidate/IV enumeration and scoring. The strict capture reader shares the
crypto primitives while retaining strict authentication and padding validation.
Legacy and v2 retain their different observed-hash input preparation; v2 keeps
its preferred canonical candidate. Listener I/O, identity, response schedules
and diagnostic acceptance policy remain local. Send sequence advancement still
occurs only after successful encryption.

Validation: both STUN suites and the shared package pass; pinned staticcheck
passes for all three packages. Existing framing, tampering, derivation, NAT and
session behavior tests exercise the shared implementation. This refactor does
not resolve the separate live heuristic-decoder RE finding.

## HTTP consolidation

Both generations share auth-envelope parsing and typed client/server ticket
serialization in `internal/demonware`, plus content/fallback routing, bounded
body reads, JSON responses and status recording in `internal/httpcommon`.
Legacy still explicitly selects user ID 1 and its fixed/token-key behavior;
v2 still verifies RPCN identity and issues independent random session keys.
Their oversized-body and SignOn authentication policies remain distinct.

Both HTTP suites, Demonware tests and pinned staticcheck pass. A disposable
comparison against the pre-refactor ticket builders verified byte-identical
serialization for fallback, explicit and overlong Unicode usernames, populated
keys and nontrivial IDs/seeds. That comparison test was removed afterward.

## BAP codec and bit-operation consolidation

Equip/transfer/select/change parsing and diagnostic activity records now live in
`internal/bapwire`. Both generations use `internal/wire` for raw protobuf field
selection/replacement, sharing its decoder and rejecting truncated/overflowing
lengths and varints before indexing. New behavior tests preserve unrelated
fields/noncanonical varint bytes and reject malformed prefixes.

`internal/bitstream` now owns fixed-width big-endian shifts, byte/bit replacement
and MSB field access. Legacy selected-reference/bootstrap writers reuse its
SchemaBitWriter; small BAP adapters keep established call sites readable.
This consolidation deliberately does not turn whole-bitstream identity searches
into structural rewrites; that remains a separate review finding.

The two BAP suites, shared wire/bit packages and pinned staticcheck pass. A
one-off comparison against the old mode-4/mode-16 builders produced identical
bytes; the temporary comparison was removed. Existing capture expectations
remain, with focused boundary tests for the shared helpers.

## Appearance consolidation

`internal/bapwire.Appearance` owns schema8080181a encoding, decoding, field
consumption, extraction and bounded replacement. DB import translates asset
hashes into its typed selectors; API view translates them back. Helmet updates
preserve all other channels through the codec. BAP prefix walkers and appearance
projection consume the same layout instead of maintaining another width table.

SQLite DB/BAP suites, PostgreSQL DB suite and pinned staticcheck pass. Existing
capture-based import assertions still pass. Disposable comparisons with the old
serializer matched import-like and signed/extreme/unknown-channel inputs; only
small padding/truncation/channel-preservation behavior tests remain permanent.

## Progression transaction consolidation

Bounties, activity awards and mission quests share baseline initialization,
layout-bounded counter loading, overflow checking and persistence. Callers retain
reward amounts, receipts and transaction ownership. Mission quest XP now applies
the same layout-bound check as other awards, rejecting counters outside the
projected layout. SQLite and PostgreSQL DB suites and pinned staticcheck pass,
including late-failure rollback and concurrent retry behavior.

## Transition consolidation

Shore and Mothyards share setup/global/membership rewriting and peer-token
translation. Their socket exemptions, patrol transformation, peer selection and
revision maps remain explicit. Solo Tower and story/strike scenes share identity
projection. Sensor rebasing shares one primitive with named equal-sequence
policies: Shore advances, Tower retains equality and observes newer rows during
final send. This preserves existing behavior without claiming those lifecycle
policies have been independently recovered from the client.

The BAP suite, pinned staticcheck and diff checks pass, including focused
sequence-boundary/input-preservation tests. Initial linking exhausted disk;
clearing disposable Go build cache enabled the successful rerun. No capture or
run evidence was removed. Structural identity rewriting remains separate work.

## Sensed-traffic liveness consolidation

Guardian and admitted mission streams share scheduling and status construction.
Lifecycle callers retain ownership/admission checks and their existing explicit
cadences. Optional mission-clock content has its own builder. The common gate
rejects unrelated requests and closed streams; Guardian's cadence test now
checks those boundaries too. Focused Guardian/liveness/clock tests and pinned
BAP staticcheck pass. Native watchdog timing remains unrecovered.

## Mission mechanics consolidation

Five scripts share combat accounting with named story/strike policies. Phase
gates, death interruption ordering and reward choices remain in their callers.
Squad sequence observation, earned-clear interruption/resume and population
witness handling share primitives; refinery, Walker and lair policies remain
explicit, including the independent state4 witness and population-gated state3.
Restoration and pipe-room models retain their distinct persisted state shapes.

Shared source is included in each mission's actual source/hash, so persisted
instances cannot silently resume under changed helper behavior. Existing mission
suites covering stale observations, lifetime ownership, death/respawn, restart,
countdown accounting and durable outbox behavior pass, as does pinned staticcheck.
No new implementation-mirroring tests were added. Native explanation of the
remaining witness-policy differences is still separate RE work.

## Listener wiring and character normalization

Main/activity listeners are constructed from one option block with per-listener
role/address; each still owns a separate Server instance. DB normalization uses
investment enum parsing with the same invalid-input defaults. App/DB suites and
pinned staticcheck pass. These straightforward refactors add no mirror tests.

## Inventory metadata consolidation

The browser resolves item bucket names through public definitions and loads the
full Vault response for server-owned grouping, counts and capacities. Investment
metadata supplies all three vault groups, including empty groups. Standard
raceType replaces the browser's second race-hash catalog. UI presentation labels
and slot ordering remain presentation choices, not duplicated capacity policy.

Investment/API/accountservice tests, pinned staticcheck, all 11 Node model tests
and Playwright browser integration pass. The model fixture uses arbitrary hashes
to check definition-driven behavior; API/proxy tests cover empty grouped vaults
and the newly used public route. No custom metadata endpoint was introduced.

## Remaining shared research helpers

BAP generations share deterministic local login-envelope creation and setup-
derived bit-pattern formulas; each retains its request-validation boundary.
Legacy replay's identical mode/poll predicates now have one implementation.
Sandbox packet-plan sequence marking and quest-name normalization are shared.

STUN listeners also share typed cookie-echo parsing/ack encoding, world-packet
classification/diagnostic attributes, echo and ACK/open/ready payloads and
candidate scoring. Session ownership/key derivation and the send-sequence
wrapper remain local around the already shared encrypted packet codec.

Both BAP/STUN suites, debug API/shared packages and pinned staticcheck pass.
Cookie tests cover malformed bounds/headers and tail-relative extension layout.
These helpers retain diagnostic semantics; they do not establish missing native
key derivation or resolve ambiguous sandbox quest names.

## Legacy bootstrap assembly consolidation

Research bootstrap helpers own repeated profile/account and activity/gate
prefixes, minimal-bootstrap followups and ordered multi-step composition.
Named experiment variants and dynamic-parser precedence remain explicit. Every
build creates fresh payloads; no captured outputs become mutable global state.

A disposable before/after comparison covered all 165 known modes and 3,569
ordered pushes, including BAP/app IDs, wrapper flags, raw payloads, errors and
panic outcomes. Both canonical outputs had SHA-256
`2a8e9396a720e00867c9c7bacd6a200259d2d212c5e4daadc1b56f11c5a49ff8`.
The comparison test was removed. Focused legacy BAP tests and pinned staticcheck
pass; this preserves the experiments without claiming their policies are native.

## Final validation and remaining boundaries

All tracked/new Go files are formatted. Full `staticcheck@v0.8.1 ./...`,
`go test -p 1 ./...` with SQLite and PostgreSQL 17, all 11 inventory model tests,
Playwright 1.63.0 browser integration and `git diff --check` pass on the final
source tree. Package execution was serialized to limit temporary build storage.
The owned disposable PostgreSQL cluster was stopped and removed after validation.

The final exact-body scan reports four cross-generation adapters: world-packet
logging, cookie/session handling, send-state validation/advancement, and setup-
rewrite decoding/type conversion. Their packet codecs, cryptography, pattern
formulas and diagnostic operations now have shared implementations. The local
adapters keep generation-specific session types and validation policy separate.

All nine consolidation areas above have been addressed. The original review's
opaque-payload cleanup, structural replacement of remaining identity searches,
unknown native mission/watchdog semantics and sandbox ambiguity/allocation
findings remain outside this five-defect-plus-duplication change set. No emulator
playthrough or new retail-fidelity claim is made. Changes are committed locally;
no push was requested for this work.
