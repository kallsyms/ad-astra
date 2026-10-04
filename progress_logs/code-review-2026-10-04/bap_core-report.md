# BAP core review — 2026-10-04

Reviewed all 126 files / 25,348 lines in `bap_core-coverage.json`, including handwritten tests, offline audit tests, fixture catalogs and the three testdata files. Every manifest hash still matches the source at completion. This is a read-only review: no production changes or retained test changes. Coverage details are in `bap_core-coverage.json`.

Context: current notes/private-server, BAP packet/schema maps, investment/auth/storage and Guardian research were consulted before the October 3 review. Findings below distinguish new defects from already documented research gaps. Current dirty source/research was preserved. Parent's baseline Go, SQLite, race and staticcheck results were not repeated. Three bounded one-off probes passed; source/output are `bap-core-probes.go.txt` and `bap-core-probe-results.txt`. The temporary `_test.go` was removed. No RPCS3, Ghidra or load-flood experiment was performed.

## Confirmed defects

### BC-01 — P1: a slow subscriber can block another session and prevent its own retirement

**New; high confidence; independently cross-checked by the root reviewer.**

Locations: `v2/internal/bap/server.go:779`, `:822`, `:832`, `:868`, `:594`, `:610`; cross-session callers in `v2/internal/bap/fireteam.go:145` and `v2/internal/bap/public_peers.go:190`.

The post-authentication writer performs `io.Copy` without a write deadline. A foreign publisher queues to the subscriber using the publisher's context. `enqueueBatchLocked` holds the subscriber's `outboundMu.RLock` while waiting on a full queue and only watches that caller context; it does not watch the target session's lifetime. After the target read loop exits, cleanup waits for `outboundMu.Lock` before closing the target connection. Its own `cancel()` is deferred until after this cleanup. A client that stops consuming output can therefore leave its writer blocked, a foreign producer holding the read lock, and retirement waiting for that same lock. The foreign producer can also hold a fireteam/publication lock, increasing the affected scope. Root/world review additionally found Tower publication holds the activity event lock over peer fanout.

The bounded probe filled a target queue, started one foreign enqueue, observed its read lock, marked the target closed and canceled its own lifetime, then attempted retirement. Both enqueue and retirement remained blocked until the **origin** context was canceled. This establishes the queue/lifetime failure independently of client timing; it is not a network saturation benchmark.

Correction: close/cancel the target before waiting on publisher locks; make enqueue and receipt waits observe target lifetime; set bounded transport writes; isolate slow subscribers from shared fanout. Merely moving the target cancellation earlier is insufficient while the enqueue select ignores it.

### BC-02 — P2: ordinary quest progress sends initialization participation after any historical quest claim

**New; high confidence in incorrect projection; client-visible reset not dynamically tested.**

Locations: `v2/internal/bap/quest_persistence.go:34`, `v2/internal/bap/server.go:2103`, `v2/internal/bap/projector.go:40`, `v2/internal/bap/resource_state.go:91`, `v2/internal/bap/activity_participation.go:12`; normal gameplay caller `v2/internal/bap/bounties.go:235` through `:258`.

`pushPersistedQuestProgress` switches to `pushCharacterInventory` whenever `ListQuestRewardClaims` returns any receipt. These are durable historical claims, not newly pending deliveries: `v2/internal/db/quest_rewards.go:258` lists all receipt rows, and there is no normal delivery acknowledgement removing them. The full projection unconditionally passes `initializeParticipation=true`. Its selected-character field 7 explicitly writes the initialization transform: zero vector/position, four zero words, unit scale. The network-participation subfield is absent, so this finding does **not** claim that the packet explicitly clears that network block.

Ordinary patrol Invincible bounty kills/deaths call this synchronization path, including retransmission retries. Thus an unrelated previously completed quest permanently changes future progress updates into full initialization snapshots. The API path already documents the opposite invariant (`api_inventory.go:12`) and tests require selected fields 6/7 absent on a live mutation (`resource_state_test.go:131`). The actual field emitted by this particular full projection is field **7**; field 6 is absent.

Probe: create/complete a real auto-reward quest, verify one saved claim, invoke actual `pushPersistedQuestProgress`, parse the queued resource packet, and observe selected field 7 present. The probe's artificial session lacked a persisted sequence row and logged sequence fallback warnings; these affect counters, not the demonstrated field shape. No teleport/disconnect was observed or claimed.

Correction: separate initial installation from live investment synchronization, use a projection that omits participation initialization, and preserve membership/history/new item/tombstone effects explicitly. Audit the vendor quest-claim full projection in `quest_rewards.go:42` for the same invariant.

### BC-03 — P2: public-page caching accumulates sparse history indefinitely, including foreign pages

**New; high confidence; independently cross-checked by the root reviewer.**

Locations: `v2/internal/bap/public_peers.go:61`, especially `:88`; subscription serialization `:130` through `:179`; `v2/internal/bap/server.go:847`; unsubscribe `v2/internal/bap/public_peers.go:210`.

With SharedTower enabled, every sparse page 0/2 update appends its children to the cached full page. Repeated updates to the same child are never folded into the current state. Later subscribers receive the entire accumulated history, serialized while holding the peer session mutex. The one-off probe applied 1,000 updates to one child and retained 1,001 children. Long lived players therefore produce growing memory, serialization work and response packets. The existing cache test correctly checks that a sparse update must retain earlier absent fields, but only covers one update and a full reset; replacing the old child wholesale would break that invariant.

The outgoing-resource hook also caches responses about other accounts. `outboundMessage.publicPeerResource` is written by peer senders but never read. Unsubscribe only deletes the active subscription; `publicResources` and `resourceSequences` retain the foreign account key. The 256 active subscription limit consequently does not bound historical peer-page/sequence retention under churn. Actual serving lookup still verifies the requested account: this is retention/performance, not a demonstrated private-page disclosure.

Correction: maintain a bounded current-state projection through schema-aware sparse merging or authoritative regeneration, cache only the session's own pages where appropriate, and retire foreign page/sequence state with subscriptions. Keep deletion and absent-field semantics.

### BC-04 — P2: frame tracing leaks one file descriptor per connection until process shutdown

**New; high confidence; also reported as ROOT-01.**

Locations: `v2/internal/bap/trace.go:82` through `:113`, `:64`; integration at `v2/internal/bap/server.go:540` and cleanup `:594`.

Every recorded connection opens `connection-NNN.bap.jsonl` and stores the file in `connFiles`. The only close path is tracer-wide shutdown. Session disconnect has no tracer retirement call. Reconnect churn therefore consumes descriptors indefinitely, eventually affecting unrelated sockets/files. Traces also grow without rotation, but the concrete defect is descriptor retention. In secure mode tracing begins **after authentication**, so this is not an unauthenticated file-opening path. Parent verified tracing defaults on in the CLI/container image and is explicitly disabled in the VM deployment.

Correction: close/remove per-connection handles on retirement (including failures after recording but before registry registration), retain global trace ownership separately, and make long-term tracing bounded/explicit.

### BC-05 — P2: six unauthenticated bytes can reserve an 8 MiB frame buffer

**New; high confidence from serving path; no flood probe.**

Locations: `v2/internal/bap/frame.go:12`, `:24` through `:36`; `v2/internal/bap/auth.go:21` through `:26`; `v2/internal/bap/server.go:444` through `:452`.

The secure login path uses the same default 8 MiB frame limit as normal traffic. After a six-byte frame header, `ReadFrame` allocates the entire declared body before receiving it. Accepted connections have no pending-handshake admission limit. An unauthenticated connection can reserve an 8 MiB Go buffer by sending only the header and withholding the body; repeated connections amplify this without a valid credential. The 15-second authentication deadline **does exist** and limits each reservation's duration, but does not bound aggregate concurrent allocation.

Correction: use a small login/preface-specific maximum and bound pending authentication work. No claim is made that all server traffic should share that smaller limit.

## Additional failure-handling concern

### BC-06 — P2 candidate: Guardian weapon delivery failures become a completed one-shot

**New observation; source-confirmed missing retry; medium confidence in end-to-end gameplay impact. Outside manifest cross-reference requested by parent.**

At `v2/internal/bap/guardian.go:137` through `:158`, a successful DB grant is followed by a best-effort main-stream lookup/publication. Lookup errors, publication errors and no matching main all flow to `restorationSent["guardian-weapon-granted"] = true` and the `weapon-acquired` effect. Subsequent pickup cues return at `:105` through `:108`, preventing retry. A transient projection/DB lookup failure can therefore leave the item durably owned while suppressing its live publication for that activity. This differs from bounty progress, where duplicate incidents intentionally retry delivery (`bounties.go:252`). Main reconnect can recover inventory from DB, so it is not permanent item loss. No in-game failure was induced, and not every transport error leaves the activity alive. The concrete review concern is acknowledging and latching successful delivery when delivery was not established. Retain a delivery-pending state or retryable publication receipt independently from the idempotent DB grant.

Do not conflate this with the already documented captured-key/Fatebringer collision at `guardian.go:119` through `:124`; the latter belongs to the story lane and current notes.

## Duplicated implementations and test-era production artifacts

### BC-D1 — P3: shared equipment wire records have two independent serializers

**New specific duplication; high confidence.** `v2/internal/bap/roster_equipment.go:20` and `v2/internal/bap/equipment_projection.go:208` separately assemble twenty `8080183c` records: runtime key, raw kind, pattern, arrangement, nested metadata and dyes. The roster path checks ownership and visual bounds and provides key-zero vehicle previews; the world path uses caller-scoped items and explicitly clears empty dye slots. Those policies need not be identical. Share the typed equipment record serializer and common item-to-record resolution while keeping caller policy explicit. Do not merge defaults blindly.

### BC-D2 — P3: selected-reference prefix decoding is duplicated with subtly different filtering

**New specific duplication; high confidence.** `v2/internal/bap/api_inventory.go:173` and `v2/internal/bap/equipment_projection.go:171` independently parse the same presence-tagged order/reference array after appearance. The API decoder must preserve explicit zero keys/removals; the equipment lookup filters them. A shared typed decoder can return all entries, with map/filter policy applied afterward. This would avoid future decoding drift without changing removal semantics.

### BC-D3 — P3: duplicate item serializers survive solely for tests

**New reachability confirmation of a broader already known cleanup category.** `v2/internal/bap/bounties.go:18` hand-serializes the entire `80801732` item row for just two bounty kinds, including anonymous bias constants and repeated bit patterns. Its only caller is `bounties_test.go:123`; serving uses the typed `RuntimeItemState` path. `v2/internal/bap/import_talents.go:8` and `:43` likewise have only test callers, and the imported-item helper splices a hard-coded 617-bit talent delta. These are parallel test-era implementations, not a remaining live capture dependency. Delete obsolete codecs/tests or explicitly relocate a genuinely useful offline codec and share its schema implementation.

`v2/internal/bap/resource.go:58` through `:141` also retains opaque facade structs/builders whose semantic fields are not serialized: `Raw` alone becomes the body. Their only callers are tests; production now uses the real typed resource builders. This is already called out by the previous review and should not be counted as a newly introduced live bug.

## Already documented gaps and stale artifacts still present

- `server.go:1294` retains the two-request ACK gate with no subscription identity or duplicate tracking. The ordinary streaming integration test sends two identical malformed one-byte subscriptions to trigger it. Current comments now disclose the missing readiness semantics. This is the previous review's timing workaround, not new evidence establishing the correct native replacement.
- Director `0x20`/`0x0068` publication still waits for configuration `0x12`. Existing comments correctly distinguish application batch ordering from TCP atomicity, while `writeMessages` still describes a single transport write as avoiding a partial-burst issue. The single-write test is an implementation assertion, not evidence of an atomic remote receive.
- `generated.go:27` through `:29` still carries captured 12/14-byte request arrays compared exactly solely to label logs (`server.go:1151`, `:1158`). These are small stale diagnostics, not huge replay payloads. Quest execution already uses `ParseQuestVendorRequest`; remove/structurally decode the logging labels rather than keeping captured identities. Previously identified in October 3 §3.
- `packets.go:250` has an unread `SelectedAccountResponse.generated` flag claiming to skip transitional capture projections. `server.go:67` has the unread `publicPeerResource` flag discussed above. Remove stale assurances or implement the intended behavior where still relevant.
- `projector.go:25` through `:35` and `:102` retain public mode names such as `moon_p0_p2_p4` and dated Venus/Reef capture labels. They now choose activity adapters rather than inventory capture projection; current comments state that correctly. Retired byte-bisection modes are already rejected. This is old compatibility/development naming, not proof replay remains.
- `quest_update.go` retains the debug-only quest definition table noted by the earlier review. No new production mission binding defect established here.
- `offline_resident_scene_audit_test.go:27` depends on ignored `.d1/runlogs/strike-matchmaking-20260914/...` fixtures. This is a reproducibility limitation of an explicit offline audit, not a serving dependency. Capture fixture readers/catalogs elsewhere in this lane are `_test.go` and appropriately remain outside the server binary.

No additional giant opaque production byte-array payload was found in this lane. Named structured unknowns and offline/capture test fixtures were not treated as defects merely because their semantics or bytes come from reverse engineering. Several existing tests are verbose fixture/catalog metadata checks or historical names rather than strong behavior tests, but they are clearly test-only; the strongest unnecessary implementation tests are those keeping BC-D3's unreachable serializers alive.

## Limits

The coverage claim is a line-by-line source/test review, not a proof of all native protocol semantics. Already assigned world/story/checkpoint findings are intentionally not duplicated. The three probes establish local behavior only. BC-02's resulting in-game symptom and BC-06's recovery behavior require focused client/fault validation if fixes are undertaken. No production source changed during this lane; all 126 manifest hashes matched at completion.
