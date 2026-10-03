# October 3: inventory order and history-global follow-ups

Continues the semantic recovery in
`progress_logs/2026-10-03-investment-semantics.md`. The earlier SignOn changes
remain part of the working tree; this pass addresses the two implementation
gaps identified after that RE.

## Durable inventory ordering

The selected-character +0x30 value now lives in
`character_inventory_state.next_item_order`, independently of membership rows.
Migration 9 recovers legacy reference headers, entry orders and retained
activity/bounty receipts before any pending older repair can rebuild those
rows. It assigns missing legacy orders once, in stable slot order. Offline DB
copy includes the state, even for empty inventories. Lost legacy history that
predates the migration cannot be recovered.

Grant mutations allocate orders transactionally. Rebuilds, equipment changes,
absolute-state retries and deletions preserve the counter; stack growth gets a
fresh order. Explicit imported orders only advance its lower bound. Exhaustion
fails atomically at signed32 maximum, without guessing a native wrap rule.
Full snapshots use the shared value, replacing the fixed 320 header; 320 remains
the array capacity. SQL/JSON compatibility names are retained.

Reward receipts store the committed assigned orders. Completion publication
uses the current shared header, so retrying an old receipt after a later grant
cannot rewind the client. Delivery publishes current membership, clearing
results slots, with the current header and equipment/history fields.

Review caught and corrected three related cases:

- Explicit references without an order must not allocate again on identical
  absolute-state retries. They preserve the same item's order unless its stack
  grows.
- Quest replacement must remove its predecessor before rebuilding membership,
  or the displaced predecessor looks newly acquired and consumes another order.
- A stale explicit slot must not silently displace another item's reference.
  The unique-slot constraint now rejects that mutation atomically. Showcase
  quests and unrelated API test fixtures use ordinary free-slot allocation.

The old mission reward helper no longer projects and reparses inventory merely
to infer another next-order value. It chooses free slots; the DB owns ordering.

## History-derived activity globals

The four proven package bindings now use the same history loader as character
investment projection. Only native true (wire raw3, merged native enum2) is
true; other nonzero values are not. Obsolete explicit overrides for these four
keys no longer replace history. The other eight source-kind0 inputs retain
explicit assignment until their source is understood.

Admission binds the character named by the join, not a later account selection.
Globals remain fixed for that activity lifetime, including retransmission and
socket recovery; a new admission samples current history. This was chosen over
heartbeat refresh after independent capture comparison: 756 locally owned S01
bodies matched byte-for-byte, including 27 Warmind and 59 Mars publications that
retained old values after history changed. The 86 foreign-owned Tower bodies
were excluded from the local-character oracle using captured ownership identity.
See `captures/ps3/analysis/20261003-investment-semantics/global-history-capture-parity.txt`.
The temporary whole-body comparison test was removed after the one-off audit.

## Native acceptance

One owned a3950x trial used a disposable copy of the earned level40/light335
Titan DB, with history617–620 initialized to raw3/1/3/1 and legacy inventory
header5001 / slot93 order5000 before server startup. No runtime memory writes,
combat assists or forced client behavior were used. PPU and SPU used LLVM.

Signed RPCN login, populated Orbit, character equipment preview, Tower admission
and controller movement all succeeded. A one-off wire audit confirmed header5001,
entry order5000 and both S01 publications carrying true/false/true/false. The
player pose advanced under normal controller input with camera mode0 and the
client remained connected. This is snapshot/admission acceptance, not a mission
completion or general retail-policy claim. Later retry/collision refinements
were tested statically; those mutation paths were not exercised in this trial.

Client patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The custom RPCS3 build, server/trace hashes, wire audit, pose readings and cleanup
verification are recorded in
`captures/rpcs3/analysis/20261003-investment-state/acceptance.json`.
Bulk screenshots/traces remain ignored. Both owned containers were stopped;
the original binary, launch scripts and emulator configuration were restored and
hash-checked. The temporary native audit test was removed.

## Validation

Behavior coverage includes counter migration/receipts, reopen after deleting all
items, copying an empty inventory, concurrent grants, rollback/exhaustion,
explicit-reference retries, stack growth, occupied-slot rejection, a wire header
above capacity, completion retry after another acquisition, history truth and
overlay precedence, admission recovery and character identity isolation.

Full `go test ./...` passes for SQLite and PostgreSQL17. Pinned staticcheck
v0.8.1, tracked/new Go formatting, `git diff --check`, the 11 inventory-model
checks and the disposable inventory browser test pass. The remote source copy
matched all 1,287 implementation/tool/config files; its canonical SHA256 manifest
hash is `ab1443b2d0ddf80d7de33119ff4a83e1ec182778e2f0ca2a1b8368373be59d8f`.
PostgreSQL's owned test container was stopped after completion. The final race
suite also passes for DB, BAP and debug API. Small check outputs and the validation
record are in `captures/rpcs3/analysis/20261003-investment-state/validation.json`.

Unresolved boundaries remain the first eight globals' source semantics, human flag names,
retail write predicates/room aggregation, general mission/bounty event bindings,
and native counter wrap/renormalization.
