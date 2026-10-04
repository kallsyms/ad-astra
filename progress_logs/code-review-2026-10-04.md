# Server code review — 2026-10-04

Reviewed the current working tree at HEAD `826f797888952d63f1a5d840240957c31a9367fe`, including the pre-existing research-backed source naming/comment changes. This was a review, not a repair pass. No application changes were made. Seven fresh reviewers were run sequentially, as required by `AGENTS.md`, with parent cross-checks and temporary local reproducers.

## New correctness and availability findings

The detailed reports contain the exact triggers, source locations, confidence, scope and correction direction. P1 denotes a high-impact correctness or availability failure; P2 a concrete normal or edge-case correctness/availability defect; P3 lower-impact integrity, diagnostics or maintainability work. Scope matters: findings marked Sandbox require the explicitly enabled operator API.

| ID | Priority | Finding | Evidence / scope |
| --- | --- | --- | --- |
| BC-01 | P1 | A blocked subscriber queue can stall a foreign publisher and prevent its own connection cleanup. | Full queue plus target cancellation leaves enqueue and retirement blocked until origin cancellation; reproduced. |
| WIRE-01 | P1 | A successful bdDTLS rekey leaves the session indexed under its old routing tag. | New-tag traffic cannot find the session; retirement leaves a stale entry. Reproduced. |
| WIRE-02 | P2 | DER padding removal rejects valid public keys ending in zero. | Deterministic on-curve scalar-38 key rejected. |
| WIRE-03 | P2 | Unknown world security IDs consume the shared handshake admission budget. | Unusable requests receive allocation and expensive key generation; source-proven. |
| WIRE-04 | P2 | Production UDP handling unconditionally dumps packet plaintext at Info. | Independent of trace/body logging controls. |
| API-01 | P2 | Account service returns from main before graceful shutdown drains active requests. | Source-proven lifecycle defect. |
| API-02 | P2 | Game HTTP eagerly reads bodies without a body deadline. | Unauthenticated slow requests can retain connections indefinitely. |
| API-03 | P2 | Stateless auth requests create persisted browser sessions. | Three public/rejected service requests created three DB sessions. |
| API-04 | P2 | Sandbox reports a committed mutation as failed when live delivery fails. | Two retried HTTP-400 grants created two items. |
| API-05 | P2 | Concurrent Sandbox unlock changes overwrite independent flags. | 32 successful changes left three flags. |
| API-06 | P2 | Debug event insertion failure causes nil-map panic after mutation commit. | Four source-proven call sites. |
| PERSIST-01 | P2 | Accepted imports with missing level XP can lose earned levels on the next award. | Level 40 became level 2 after 1,000 XP. |
| PERSIST-02 | P2 | Existing-key item grant can leave equipment and references on the previous character. | Reproduced same-account relocation through the grant store operation; Sandbox reachable. |
| PERSIST-03 | P3 | Generic progression edits round unrelated large JSON integers. | Exact metadata corruption reproduced; incidence depends on stored unknown metadata. |
| PERSIST-04 | P3 | Scoped reward store methods inconsistently enforce account scope. | Foreign award through scoped store reproduced; no serving exploit established. |
| W-01 | P2 | Solo Tower retains arbitrary unowned sensor identities. | Actual admitted C06 path retained 128 unknown registry keys. |
| W-02 | P2 | Public peer descriptors retain unbounded full-reference history. | Actual admitted C15 path retained 128 descriptors for one scene index. |
| W-03 | P2 | Shared Tower's fixed-size decoder drops valid player arrays and batches. | 43-byte baseline accepted; structurally valid 51/84-byte variants rejected. |
| W-04 | P2 | Managed Tower crossings omit new scene membership/publication and retain stale host current. | Requested/Current Hangar updates emit membership without Hangar or sensor snapshots; no visual failure claimed. |
| ST-01 | P2 | Three mission adapters discard structurally valid nonzero C06 headers. | Warmind event admission reproduced with unchanged native record body and prefixes 0/2/512. |
| ST-02 | P2 | Guardian's duplicate parser rejects a valid object report when it shares a batch. | Shared decoder accepts both records; mission-specific parser rejects them. |
| ST-03 | P2 | Shared-Tower configuration disables recovery for actual solo strike instances. | Current matchmaker creates single-player groups; normal VM configs enable the unrelated Tower flag. |
| CP-02 | P2 | Checkpoint delivery loses an explicit door override from retained state. | Actual delivery followed by a resetting snapshot produces constructor state instead; gameplay effect not dynamically tested. |
| BC-02 | P2 | Any historical quest reward claim changes later quest progress into full inventory initialization. | Actual sync emits selected participation initialization field 7; client effects not dynamically tested. |
| BC-03 | P2 | Public-page caching retains every sparse update and historical foreign peer pages. | 1,000 updates to one child leave 1,001 retained children; subscription churn also retains page/sequence state. |
| BC-05 | P2 | Pre-authentication frame headers can reserve 8 MiB each without a concurrent admission bound. | Six-byte header triggers full allocation; a 15-second deadline exists, but aggregate reservations remain unbounded. |
| ROOT-01 / BC-04 | P2 | BAP tracing retains one file descriptor per historical connection. | Enabled by CLI/image defaults; explicitly disabled in VM Compose. |

Smaller API defects: **API-07** rejects valid SQLite URI DSNs in the offline DB-copy command; **API-08** mislabels implemented Activities requests as unmatched metrics. See the API report.

## Remaining policy, maintenance and qualified findings

- **BC-06:** Guardian marks the first-weapon delivery one-shot complete even when main-stream lookup/publication fails. The item is durably owned and a reconnect can recover it; missing retry is source-confirmed, while the end-to-end interruption scenario remains untested.
- **BC-D1 / BC-D2 / BC-D3:** Equipment record writers and selected-reference decoders remain duplicated. Unreachable bounty/import serializers and opaque Raw-only resource facades survive through tests. Centralize wire structure while preserving distinct caller policies, especially explicit zero-key removals.
- The core report also identifies the still-unrecovered two-request ACK readiness gate, small captured request arrays used only for log labels, unread transitional flags, and an offline audit requiring ignored local fixtures. These are distinct from serving capture replay.
- **ST-04:** Warmind infiltration encounter witnesses lack the death interruption used elsewhere, allowing admitted cleanup sequences to trigger progression. The source discrepancy is established; a native Warmind infiltration death sequence should validate the correction.
- **ST-05:** The known Guardian legacy item-key collision still lets the first-weapon path select showcase Fatebringer using ownership alone.
- **ST-06:** The completed mission results timer is tied to its original primary stream and is not re-armed on replacement. Restart rediscovery is a broader unsupported lifecycle path.
- **ST-07 / ST-08:** Alternative Dock/Guardian helpers, duplicate waypoint/death bookkeeping, and capture-inspection tests that never call the serving generator remain.
- **CP-01:** Devils’ Lair coalesced recovery still assumes equal reset/slice-transition start ticks and a fixed reference byte of 1, despite current native/capture evidence. Existing tests encode that false restriction.
- **CP-03 / CP-04:** Some live checkpoint/sequence codecs still duplicate existing typed codecs. Several older Sepiks, door, results and waypoint builders remain in production source but are exercised only by tests, alongside different serving builders.
- **WIRE-05:** SignOn emits literal retail UDP endpoints and an upload hostname. Serialization is confirmed; whether the client needs or even uses those fields remains unresolved. This requires consumer analysis, not blindly substituting local IPs.
- The transport research algorithm matrix and synthetic non-retail SignOn remain cleanup candidates. Full arbitrary server-hosted reliable replication and party checkpoint recovery are still outside supported scope; startup transport tests do not establish those features.
- The world lane also found duplicated S05 traversal, ownership and purge writers, an empty success branch, and a standalone-state4 suppression assumption that still depends on subsequent reference traffic. The last is a research question, not a separately reproduced failure.
- **ROOT-02:** `v2/IMPLEMENTATION_PLAN.md` presents obsolete replay-era requirements and run history as current guidance. Current notes and implementation have moved on.

## Coverage and validation

Scope covers **875 files / 738,612 physical lines**, including `v2/`, shared `internal/`, deployment configuration, workflows, module metadata, and the two deployment support scripts. Exact per-file hashes and review methods are retained with the reports. Handwritten implementation and tests received complete source reads. Large authored/generated catalogs received whole-file parsing and all-entry structural/cross-reference checks; that is not a claim that every content identifier's gameplay meaning was independently reverse engineered.

Checks passed: all tracked Go formatting, `go test ./...` with the default SQLite configuration, pinned staticcheck v0.8.1, `go test -race ./v2/internal/...`, `go mod verify`, and all 11 inventory model tests. Temporary defect reproducers are preserved as evidence rather than installed as permanent tests. PostgreSQL, browser automation, Docker runtime and RPCS3 gameplay validation were not run in this review; the local Docker daemon was unavailable. Passing existing checks does not invalidate the independently reproduced edge cases.

### Detailed reports and complete file coverage

| Area | Files | Lines | Findings | Per-file coverage |
| --- | ---: | ---: | --- | --- |
| API, auth and commands | 82 | 16,368 | [Report](code-review-2026-10-04/api_auth-report.md) | [Coverage](code-review-2026-10-04/api_auth-coverage.json) |
| Persistence and investment | 142 | 53,818 | [Report](code-review-2026-10-04/persistence-report.md) | [Coverage](code-review-2026-10-04/persistence-coverage.json) |
| Shared wire codecs and transport | 86 | 16,755 | [Report](code-review-2026-10-04/wire_transport-report.md) | [Coverage](code-review-2026-10-04/wire_transport-coverage.json) |
| Checkpoint and strike | 72 | 14,855 | [Report](code-review-2026-10-04/missions_checkpoint-report.md) | [Coverage](code-review-2026-10-04/missions_checkpoint-coverage.json) |
| Story and mission runtime | 171 | 30,762 | [Report](code-review-2026-10-04/missions_story-report.md) | [Coverage](code-review-2026-10-04/missions_story-coverage.json) |
| World, bubbles and Tower | 153 | 30,421 | [Report](code-review-2026-10-04/world-report.md) | [Coverage](code-review-2026-10-04/world-coverage.json) |
| BAP core and resource publication | 126 | 25,348 | [Report](code-review-2026-10-04/bap_core-report.md) | [Coverage](code-review-2026-10-04/bap_core-coverage.json) |
| Deployment and support | 24 | 3,278 | [Report](code-review-2026-10-04/root-report.md) | [Coverage](code-review-2026-10-04/deployment-coverage.json) |
| Authored BAP catalogs | 19 | 547,007 | [Report](code-review-2026-10-04/root-report.md) | [Coverage](code-review-2026-10-04/catalogs-coverage.json) |

The [evidence guide](code-review-2026-10-04/README.md) explains how to reproduce the bounded probes. Their passing assertions demonstrate the existing defects; they are not tests asserting corrected behavior. [Coverage reconciliation](code-review-2026-10-04/coverage-summary.json) checks that every scoped file appears exactly once and that its reviewed hash matches the final source tree.

### Findings deliberately not repeated

This review found no renewed runtime capture replay or large opaque runtime payload requiring wholesale struct conversion. Existing typed unknown fields, cryptographic constants, content catalogs and independent capture fixtures have different purposes and should not be deleted indiscriminately. Remaining duplicated/partial decoding and trial-specific mission policies are listed above and in the detailed reports.

Several October 3 problems are already repaired, including script-version pinning across reload and earlier ownership, cryptographic and metrics fixes. Public vault visibility is explicit API policy, not a demonstrated authorization bypass. The dead-code tool's 129 candidates are not 129 defects: offline tooling and reverse-direction codecs legitimately account for some of them.

Standalone operation also retains documented deployment limitations: backups on the same host without a restore drill, alerts without a notification receiver, and image rollback without database-migration rollback. These are existing operational gaps, not newly discovered application regressions.

## Suggested repair order

1. Fix transport rekey routing and connection queue/retirement cancellation, then bound pre-authentication admission and retained connection/resource state.
2. Correct inventory update versus initialization semantics and the persistence/API commit-and-delivery boundaries. Add behavior tests for interrupted delivery, retry, concurrent independent edits and incomplete imports.
3. Consolidate C06 parsing and repair shared-Tower crossing publication and checkpoint retained state. Validate structurally different legal inputs, then use targeted gameplay checks for client effects that the probes do not establish.
4. Resolve the remaining checkpoint clock/reference assumptions and mission interruption/results lifecycle. Keep uncertain native semantics explicitly documented until supported by RE/captures.
5. Remove obsolete alternative helpers and misleading tests, centralize the remaining codecs, gate detailed diagnostics and mark replay-era guidance historical. Preserve independent fixture tests that actually exercise serving behavior.

This ordering separates bounded correctness repairs from research work. It does not require starting every verification attempt in RPCS3: the saved probes already provide static entry points for most new findings.
