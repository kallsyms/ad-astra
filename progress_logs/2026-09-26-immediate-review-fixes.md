# Immediate review fixes — 2026-09-26

Scope: the eight immediate defects accepted in the follow-up review of
`2026-09-26-server-review-remaining-issues.md`, starting from `69fe05b`.
The v1 server has already been removed. Runtime replay replacement is a
separate follow-up; this work does not change that scope.

## Work checklist

- [x] Include retired quest keys in automatic item-key allocation.
- [x] Remove the mission event lifetime ceiling while retaining durable deduplication.
- [x] Preserve equipment and selected-reference consistency in sandbox equip.
- [x] Prevent idle mixed HTTP/HTTPS clients from blocking other accepts.
- [x] Repair ambiguous legacy membership identities and enforce uniqueness.
- [x] Synchronize STUN sessions and select them by protocol identity.
- [x] Construct complete 18-byte Venus probes with explicit fields.
- [x] Generate InitAck observed endpoints from the requesting peer.
- [x] Run focused behavioral/race checks and applicable broader validation.

Implementation evidence and validation results will be appended below.


## Implementation

- Automatic item identities advance past both bounty and quest reward receipts,
  including deleted quest steps and successors.
- Mission deduplication uses an indexed `game_event_receipts` table committed
  atomically with state, the event journal and the outbox. The snapshot retains
  only a recent-ID cache. Legacy snapshot histories migrate on the next
  successful save; failures retain the history for retry. Receipt lookup is
  bounded by the VM's revision so stale writers still fail compare-and-swap.
  Offline DB copies include the receipt table. In-memory missions retain their
  full dedupe set outside the bounded snapshot.
- Sandbox equip rejects a bucket different from the stored item bucket, removes
  previous equipment rows, and rebuilds both characters' selected references
  in the same transaction. Research eligibility remains separate from live API
  eligibility.
- Mixed HTTP/HTTPS classification runs in independent connection workers with
  a sniff deadline. The listener tracks and closes unclassified connections;
  TLS clients still reach `net/http` as TLS connections.
- Startup repairs duplicate legacy membership keys deterministically, reserves
  the demo key for `local-account`, and installs a unique index. Existing
  account IDs and ownership links remain stable. API membership lookup queries
  the indexed parent key instead of returning the first table-scan match.
- STUN session fields have per-session synchronization. Distinct security IDs
  at one endpoint receive distinct local packet tags; data lookup matches both
  endpoint and tag. InitAck/CookieAck handling validates the local tag, and
  CookieEcho requires an existing session. The paced initial send uses a timer
  and queues later replies behind it, preserving packet sequence order without
  sleeping in the UDP receive loop.
- Venus probes use explicit wire fields and always serialize all 18 bytes.
  All five were checked byte-for-byte against
  `captures/ps3/traffic/20260728-122404/traffic.pcap` hardware frames
  21081/21086/21089/21091/21094. The full comparison was disposable; retained
  checks exercise peer response selection and session behavior.
- InitAck is an explicit wire record with the live observed IPv4/UDP endpoint.
  Independent hardware frames 1196 and 3904 contain their respective recipients'
  endpoints, 73.230.226.127:3074 and 172.59.233.99:51940. The unknown word at
  offset 8 retains its prior diagnostic value of 3; changing its meaning,
  remaining captured handshake constants, KDF search and replay replacement
  are outside these eight fixes.

## Validation

Focused tests cover deleted quest identities, cross-character equip rollback
and references, stable legacy membership repair, idle HTTP/TLS clients,
8,300-event missions with restart and old-event retries, migration of an
8192-entry legacy history, concurrent STUN handshakes, endpoint/tag selection,
and ordering of paced initial data and later replies.

Final broader validation results are recorded below when complete. No game
binary or client patch was used, and no emulator playthrough is claimed.


Final checks pass:

- All tracked and new Go files formatted; `git diff --check` clean.
- `staticcheck@v0.8.1 ./...`.
- Full `go test -p 1 ./...` with SQLite and the CI `D1_TEST_POSTGRES`
  configuration against an owned disposable PostgreSQL 17 cluster.
- Race checks for STUN, mixed listeners and the mission runtime. The final
  STUN checks include paced packet ordering.
- All 11 inventory model tests and Playwright 1.63.0 browser integration.

The independent review log is preserved unchanged. No commit or push was
requested in this phase.
