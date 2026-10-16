# October 16 review follow-ups

Scope: the five items selected by the user from
[the review hand-off](code-review-2026-10-16/followups.md), sections 4, 5, 8,
10 and 11. Other hand-off items are not included in this pass.

## Entity allocation and return

The missing operation is client C14 `free_entity_indices`, already named in
`notes/selected-account-activity-messages.md`. Purging replicated entity
authority with C1a/S18 is a different operation and does not authorize reuse.

Read-only headless Ghidra inspection of the 1.24 ELF established:

- ELF SHA-256:
  `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
- `00272e60` copies 0xc0 pairs of 32-bit words from its mask argument into
  the request, serializes using the descriptor referenced at `018dede8`, and
  sends message kind 0x14. It updates its send timestamp only on success.
- `008df400` counts the 0x3000 bits in the manager's unused-index cache at
  `+0x12060`. The low/high watermarks are at `+0x12660` and `+0x12664`.
  Above the high watermark it selects enough cached indices to approach the
  midpoint, sends C14, then clears precisely those bits only after success.
  Below the low watermark it requests more indices with C13.
- This matches the 0x600-byte, three-pool allocation mask already handled by
  S00. It explains why a recovered host can shed excess unused allocation;
  indiscriminately freeing every departed manager's indices is unsafe.

Implemented a typed `EntitySlotMask` and C14 handling for solo, shared Tower,
and mission-room managers. Shared pools track the recipient of each grant.
Returns are checked atomically against that ownership: an already returned
bit is harmless, but a bit currently allocated to another manager is rejected.
The solo Tower host also returns to the shared pool before a guest joins.
The old mission C13 path allocated locally before allocating in its shared
room; the shared pool is now the single allocation source.

Tower recovery transfers return rights for the exact mask in a successfully
written S17 claim. A failed claim does not transfer those rights. Departure
and purge alone do not release slots. Existing recovery tests now follow the
claim with a C14 return; new tests exercise 100 allocation/return rounds,
resident-slot preservation, malformed/foreign returns, and repeated returns.

Limits: this is native static RE and offline handler testing, not a new
multi-client RPCS3 churn run. Mission rooms accept explicit C14 returns but
still lack Tower's query/claim recovery for abrupt departures. That separate
mission recovery limitation is not fixed by this change.

## Remove obsolete destination surveys

Removed the duplicate Moon/Mars/Venus built-in definitions, their selection
flags, the catalog-switch startup fallback, the legacy objective branch, and
the fallback lifetime accessor. Ordinary story registration now rejects an
existing selection instead of silently replacing it. The selection constants
remain because real missions use those activity identities.

Tests use registered startup profiles. Transport-only tests temporarily
isolate the real profile from the game script; cinematic integration tests
explicitly retain that same profile. Removed the test comparing the configured
Moon constructor to a second obsolete constructor and the flag-only tests.

Dark Beyond's playable slice 8 now uses `0x87875158` rather than the empty
definition sentinel. The retained native startup trace at
`testdata/research/rpcs3/analysis/20261010-story-cinematic-startup/native-moon-startup.json`
provides an independent cinematic-to-playable input sequence (original native
run October 3; see its embedded provenance). Configured startup now handles
that sequence through frame 323. Mars and Venus already had the corresponding
nonempty playable hashes and retain their captured startup checks.

## Stateless incoming bdDTLS admission

Initial Init now produces a truncated HMAC-SHA256 cookie over the complete
InitAck, with a random per-server secret and the admitted world key. The MAC
binds endpoint, security ID, tags and timestamp. Validation enforces a
nonnegative age below 60 seconds and constant-time MAC comparison. Only a
validated CookieEcho with a valid peer public key can allocate the incoming
session and local P-224 key. The initial Init path retains no endpoint state.

Native `00b56b10`/`00b54c6c` treats the responder envelope as opaque and echoes
it; this is a compatible server-side admission policy, not a claim that retail
uses our MAC algorithm. Existing-session restart challenges and accepted Echo
retries retain their prior stateful/idempotent handling. Server-initiated
outgoing associations still allocate before sending their own Init.
Credential replacement retires the old association without immediately
allocating a new one; the replacement also requires a fresh valid cookie.

Session and allocation-rate limits now aggregate by IP across source ports:
32 sessions and 32 allocations/second per IP, with 1024 sessions and 64
allocations/second globally. Admission rejection metrics use bounded operation
labels. Routing-tag collisions are rejected rather than overwriting another
association's index.

Tests cover 2,000 port-rotating Inits without session/key admission, envelope
tampering, endpoint substitution, credential changes, expiration/future
timestamps, valid Echo admission, and duplicate Echo idempotency. Existing
restart, transport, routing and admission tests remain in the STUN suite.
No fresh native gameplay handshake trial was run in this pass.

## Finite actor-cohort readiness gaps

The suggested ordinary "packet arrives halfway through publication" race is
not established: `handleGeneratedStory` and publication delivery serialize
through the activity mutex. A direct test setting `MissionPublishing` does not
prove that timing is reachable in normal native play. Deferred snapshot demand
can retain a publication pause beyond a write, but scene/generation changes
often also invalidate the old proof legitimately.

There is nevertheless a reproducible collector-level loss: accept one kill,
observe a same-generation readiness pause during C06, then accept the remaining
kills and explicit retired-zero getters. The old collector discarded the first
kill while its durable terminal receipt prevented counting it again. An
overlay test against the old implementation failed with four durable receipts
and zero cohort completions.

The narrow fix separates transient readiness from scope identity. Earned kills
and explicit retired-zero observations survive a same-scope readiness pause;
emission waits until ready. New terminals received unready still receive an
ineligible receipt, and replay cannot upgrade them. Ownership, session/core,
join, scene/observation epoch, actor generation and authoritative-group changes
still invalidate partial proof. Existing rejection tests and the new partial
cohort/pause/completion regression pass. This is defensive retention of earned
evidence, not a claim that a live gameplay softlock was observed. Shrine's core
and A Kell Rising's Walker reuse the admission helper; their terminal paths
explicitly require readiness after the split. The existing Shrine negative
controls caught this dependency during the full-suite run.

## Remove dead inventory mutation methods

Repository call-site review found no remaining production users of
`Store.EquipItem` or `Store.MoveItem`. Removed both and their private attempt
helpers. Meaningful tests now call account-scoped `APIMutate` with `EquipItem`
or `TransferItem`; foreign-account and pending-reward rejection checks remain.
Fixtures now use real item definitions and unequip items before vaulting.
The old cross-character direct-equip regression was specific to the removed
administrative bypass and was deleted. Shared equipment-maintenance helpers
remain because production grant/import paths use them.

The API reconciles equipment quest progress inside its transaction, so the
tutorial behavior test now checks the resulting next quest and idempotent
subsequent reconciliation instead of requiring a second manual claim.

## Validation

Local package enumeration uses `./v2/... ./internal/... ./tools/...` because
ignored capture directories contain unrelated Go snapshots; these are all
tracked Go source roots. Checks:

- Full Go suite with SQLite.
- Full DB suite against an isolated PostgreSQL 17 cluster: passed, 69.551s.
- STUN suite under the race detector, including credential replacement: passed.
- Pinned staticcheck v0.8.1 across all source packages.
- Formatting of tracked and newly authored Go files; `git diff --check`.

An initial broad run exhausted local disk during linking. Cleared disposable
Go build cache and this work's stopped temporary PostgreSQL data, then reran.
The temporary PostgreSQL server was stopped and its data removed after the
successful database run. No RPCS3 run, commit or push was performed.
