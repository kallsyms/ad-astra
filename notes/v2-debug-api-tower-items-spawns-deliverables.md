# V2 Debug API, Tower Item Flows, And Enemy Spawn Research

## Current generated diagnostics (September 26)

The June implementation and live evidence below are historical and superseded
for serving behavior. `/debug/item_received`, `/debug/quests` and
`/debug/rahool_decrypt` publish current owned state through
`BuildInventoryMutationResources`, sharing the login resource codecs. They no
longer embed Sterling, Rahool or 0x98b9 → 0x98ba snapshots. Plans describe proposed
mutations and state loaded at dispatch (`embedded_fixture: false`); no fixed
length/hash is promised before persistence. Gameplay acceptance of these new
responses is pending.

Item references use `current` mode; `embedded`/`typed_sparse` modes are rejected.
Rahool requires an explicit owned engram key; an omitted output key comes from
the DB allocator. Quest `tail_selector` overrides are rejected. Atomic item
replacement prevents a failed grant from consuming the old item and duplicate
consumption from minting another. Dry-run does not mutate state or reserve IDs.
See `notes/private-server.md` and
`progress_logs/2026-09-26-diagnostic-generation-audit.md` for contracts and checks.

Xander pre-selector, membership "offer materializer", quest-accept and Sterling
container-claim constructors had only test callers and were retired. No vendor
state is fabricated from their temporal proximity in the capture. Native
0x0192/0x0385 vendor behavior is not established by out-of-band API publication.
The old live passes below do not establish a pass for this implementation.


This is the active deliverables tracker for the next Destiny 1 private-server
RE pass. Keep final claims concise here and put chronological command output,
failed probes, and capture/run narratives in dated `progress_logs/` entries.

## Scope Inputs

- Primary long June 16 capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Primary June 16 run log:
  `captures/ps3/traffic/20260616-161919/LOG`
- Moon/unlock comparison capture:
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`
- June 16/17 destination/orbit-background notes and progress logs, especially
  prior work that changed the orbit background to Moon.
- Current quest/cutscene/inventory/NPC tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`
- Current protocol notes:
  `notes/bap-packet-map.md`,
  `notes/bap-schema-bitstream.md`, and
  `notes/selected-account-activity-messages.md`

## General Implementation Constraints

- [x] Audit existing v2 debug/API paths and list every endpoint or helper that
  reads packet bodies directly from pcap/decrypted capture files at runtime.
- [x] Replace runtime pcap reads for the new debug features with embedded
  packet builders, typed structs, or minimal well-named templates that are
  constructed from documented fields.
- [x] Keep any capture-derived bytes used by v2 debug endpoints in source as
  explicit protocol fixtures with comments naming the capture, frame/context,
  and which bytes are still unknown.
- [x] Ensure every debug endpoint logs the exact BAP/Demonware/world packet
  rows it emits, including packet id, selected-character/account kind, parent
  token/key, child token/key, payload length, and hash.
- [x] Ensure every debug endpoint has a dry-run or preview mode that returns
  the packets/state mutation it would send without mutating live state.
- [x] Ensure every endpoint that changes character state updates the server-side
  persistent character model, not only the connected client's transient BAP
  session.
- [x] Add focused tests for the packet builders and persistent-state mutations
  before marking endpoint deliverables complete.

### Runtime Capture-Read Audit (2026-06-20)

Current v2 debug HTTP endpoints are limited to `GET /debug/health`,
`GET /debug/sessions`, `GET /debug/accounts`, `GET /debug/characters`,
`GET /debug/items`, and generic `POST /debug/events`. The REST handlers in
`v2/internal/debugapi/server.go` do not read pcaps or decrypted capture JSONL
directly.

`POST /debug/events` currently supports persistent DB-side handling for
`grant_item`, `equip_item`, and `move_item`, then dispatches all event types to
the BAP registry. BAP debug events with caller-provided bytes
(`raw_bap`, `selected_account_response`, `app_wrapper`, and
`set_activity_state`) are constructed from request JSON, not capture files.

Runtime capture-backed packet-body reads still exist in these helpers and must
not be copied into new feature endpoints:

- `v2/internal/bap/projector.go`: `LoadNamedResourceFixture` and
  `loadResourceFixtureFromCapture` open tracked `decrypted_bap.jsonl` files to
  source resource-list packet bodies, including character inventory, bootstrap,
  director/post-director, activity-prep, and create-character resource
  fixtures. `ProjectCharacterInventory` uses this fixture path by default, so
  `grant_item`, `equip_item`, `move_item`, and debug template
  `inventory_resource` still depend on runtime capture reads.
- `v2/internal/bap/fixtures.go`: `LoadSelectedAccountBurstFixture` /
  `loadSelectedAccountBurstFixture` open capture JSONL to source selected-
  account response bursts.
- `v2/internal/bap/fixtures.go`: `LoadGeneratedResponseFixtureForOrdinal` and
  the create/warlock generated-response helpers open capture JSONL to source
  generated-completion bodies.
- `v2/internal/bap/fixtures.go`: `LoadDirectorActivityStatusFixture` opens
  capture JSONL to source director/activity response bodies.
- `v2/internal/bap/fixtures.go`: `LoadRetailPrefaceFixture` opens capture JSONL
  to source the retail preface response body.
- `v2/internal/bap/fixtures.go`: `LoadActivityStateFixture` opens capture JSONL
  to source a captured activity-state body.

Other non-test file reads seen in v2 are content/manifest file reads and trace
output creation; those are not runtime packet-body reads from pcaps or decrypted
captures. Test-only capture reads are excluded from this endpoint audit.

## Item Received Notification Deliverables

- [x] Concretely identify the server-to-client packet sequence that produces an
  "item received" notification. The June 16 long capture has many of these, but
  other captures can also be used as evidence sources.
- [x] Separate notification-only rows from persistent inventory rows: identify
  which packets create/update the `0x0eb6ac38` runtime item row, which packets
  update selected-character `0xeb4b8439` references, and which packets trigger
  the visible notification toast/feed.
- [x] Determine whether the notification sequence differs for reward package
  use, quest/vendor reward, postmaster/vault transfer, Rahool decryption, and
  normal inventory acquisition.
- [x] Document the minimum packet/state set needed to show the notification
  while keeping inventory coherent after reconnect or character reload.
- [x] Add a v2 endpoint `POST /debug/item_received` that sends the correct
  notification packet sequence to a connected session.
- [x] Make `/debug/item_received` update persistent server-side character
  inventory state: runtime item row, selected-reference row, stack/count values,
  bucket/container metadata, and any acquisition/history counters currently
  understood.
- [x] Define request parameters for `/debug/item_received`, including at least
  character id, compact item kind, item instance key generation/override,
  quantity/stack count, destination bucket/container, and dry-run mode.
- [x] Add a live verification run showing `/debug/item_received` produces the
  visible notification, shows the item in inventory, and preserves that item
  after reconnect/reload.
    * NOTE: The in-game notification for a new item only shows up for a few seconds,
    so you'll need to take a screen shot in the same bash command (after a 1s delay or so)
    that you send the `/debug/item_received` request in. Otherwise by the time
    you go to take the screenshot, the notification will have already gone away.
    * 2026-06-20 live negative: the endpoint persisted and dispatched the
    embedded Sterling bundle in orbit, first with captured sequence `0x18b`
    and then with live session resource sequence `56`; both runs immediately
    produced `porpoise` instead of a visible notification.
    * 2026-06-20 app-context retest: after fixing debug pushes to allocate a
    fresh BAP context above observed live contexts, the endpoint emitted BAP
    `0x7b` context `83`, p4 sequence `56`, payload len `518`. The client
    immediately answered with encrypted BAP `0x00ab` context `83`, closed main
    BAP, and showed `porpoise`
    (`.d1/runlogs/v2-debug-live-20260620-appseqfix/after-item-immediate.png`).
    This rules out low context reuse as the remaining blocker.
    * 2026-06-20 captured-key control: the same live-sequence/fresh-context
    push also failed when `runtime_key_hex=60000019d5b18807` preserved the
    original captured Sterling key and kind. The client sent `0x00ab`, closed
    main BAP, and showed `porpoise`
    (`.d1/runlogs/v2-debug-live-20260620-capturedkey/after-captured-key-item.png`).
    This rules out generated runtime-key rewriting as the sole blocker.
    * 2026-06-20 typed selected-reference control: the endpoint was extended
    with `selected_reference_mode:"typed_sparse"` so the `0xeb4b8439` child is
    built by the v2 sparse selected-reference encoder instead of using the
    embedded Sterling body. The live run emitted BAP `0x7b` context `67`, p4
    sequence `56`, payload len `437`, SHA-256
    `27556135ea2ade7756ba6e564918fff57bd5fbbb7d3af458e14d07d0eab2ba7f`;
    the client still replied `0x00ab`, closed main BAP, and showed `porpoise`
    (`.d1/runlogs/v2-debug-live-20260620-typedselected/after-typed-item-1s.png`).
    This rules out the embedded selected-reference body shape as the sole
    blocker.
    * 2026-06-20 generated-completion cadence control: `/debug/item_received`
    gained experimental `dispatch_generated_completion:true`, which sends the
    p4 item-admission bundle and then a BAP `0x0b` generated completion for
    token `0x0192`, payload `00c801921800000000`, in one outbound batch. Live
    run `.d1/runlogs/v2-debug-live-20260620-item-cadence/` emitted BAP `0x7b`
    context `34`, p4 sequence `56`, payload len `518`, followed by BAP `0x0b`
    context `1161`, payload len `9`. The client did not send a follow-up
    `0x00ab`; instead main BAP closed about `300ms` later, the 1s screenshot
    was a black loading screen, and the 5s screenshot showed `weasel`
    (`after-item-cadence-1s.png`, `after-item-cadence-5s.png`). This rules out
    "missing generated completion packet" as the sole blocker and points back
    to the absence of a real in-flight client `0x0192` request/session state.
    * 2026-06-20 sequence-fix live positive: after fixing resource-sequence
    allocation to observe replayed p4 fixtures, `/debug/item_received` was
    retested from the Quest page with no explicit sequence. Before the POST,
    `/debug/sessions` showed `next_resource_sequence=60` (`0x3c`). The server
    sent BAP `0x7b` context `83`, p4 sequence `0x3c`, payload len `518`,
    SHA-256 `57fb7b513a3d36767a58fd4806f6a3fb7a45f7fb6ea5116be500423673c5c541`,
    with `0xeb4b8439/0x200000000ef35ec8` plus
    `0x0eb6ac38/0x60000019d457b198` kind `0x954b`. The client did not send
    `0x00ab`; it kept polling normally. Screenshot
    `.d1/runlogs/v2-debug-live-20260620-item-seqfix/after-item-seqfix-1s.png`
    shows the right-side item feed containing `Yellow Chroma`, and
    `after-item-seqfix-inventory.png` shows the item in Materials as a stack
    of `3`. A fresh server/client reload against the same SQLite DB completed
    the deterministic Quest-page flow, and
    `.d1/runlogs/v2-debug-live-20260620-item-seqfix-reload/inventory-after-reload.png`
    shows the Yellow Chroma material still present; the DB row still records
    `stack_count=3`.
- [x] Document any remaining unknown bytes in the packet builders and the
  capture frames used to ground them.

### Current Item Acquisition Findings (2026-06-20)

Do not conflate transient toast/feed presentation with persistent item
admission. The current proven server-driven item-admission bundle is a main BAP
`0x7b` p4 selected-character resource-list update containing both:

- `0xeb4b8439` selected-character reference data for the new inventory slot.
- `0x0eb6ac38` runtime item data for the new item instance.

The strongest reusable acquisition fixture is the Sterling Treasure bundle from
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, frame
order `85773`, context `755`, at `17:18:14.978`: p4 parent
`0x4000000007bad13f`, captured sequence `0x18b`, selected slot `59`, compact
kind `0x954b`, runtime key `0x60000019d5b18807`, selected metadata
`1,109,-`, runtime row len `155`. Prior live runs proved this state-coherent
bundle is accepted, changes Materials `4/20 -> 5/20`, and exposes the inserted
`YELLOW CHROMA` stack for hover.

Observed item-acquisition families in the June 16 capture include:

- Mission/reward flow near `16:36:47`: generated `0x0196` acknowledges a
  progression/reward container and can create item rows; generated `0x0259`
  then creates or refreshes ordinary pickup/drop-style item rows.
- Rahool decryption near `17:12:47`: generated token `0x0385` tombstones an
  engram row and creates a decrypted item row.
- Sterling package opening near `17:17:50..17:18:15`: generated token `0x0192`
  creates three new item rows (`0x954f`, `0x954b`, `0x954b`) with selected refs.

The known family split is:

- Reward package use (`0x0192`): client generated request, server p4
  item-admission bundle with `0xeb4b8439` plus a new `0x0eb6ac38` runtime row,
  then generated completion on the request context. Sterling completions use
  sequence reference `0`.
- Progression/reward acknowledgment (`0x0196` in the June 16 story flow):
  usually sends compact p4 `0xeb4b8439` summary rows and generated completion;
  two observed contexts also create reward item rows. The `16:36:47` example
  sends p0 `0x30d274d2`, p4 `0xb5df2907`, `0xeb4b8439`, objective row
  `0x60000019d42416a9`, and new runtime rows `0x80cf`/`0x87e7`.
- Pickup/drop-style acquisition (`0x0259` in the June 16 story flow): the
  corpus has nine `0x0259` requests, all len `19`; eight create selected
  runtime item rows such as the logged encrypted engram `0x87af` at `16:36:47`,
  later drops `0x80d0`, `0x87e2`, `0x80e8`, `0x87f0`, `0x87ee`, `0x87f1`,
  and `0x80e5`. Responses are p4 item-admission bundles with `0xeb4b8439`, a
  new `0x0eb6ac38` runtime row, and sometimes p0 `0x30d274d2` plus
  `0xb5df2907`.
- Logged reward display can occur later than the item-admission packet; the
  `16:38:10..16:38:25` display window contains only a `0x02be` state update
  plus keepalives, not a new item row.
- Rahool decryption (`0x0385`): specialized vendor/generated request; server
  p4 tombstones the engram runtime row, creates the decoded item row, updates
  `0xb5df2907` and `0xeb4b8439`, then sends generated completion with sequence
  reference `p4_sequence << 4`.
- Quest/vendor reward accept (`0x0388`): specialized quest/vendor generated
  request; server p4 can create/tombstone runtime rows and update selected refs,
  with generated completion sequence reference `p4_sequence << 4`.
- Vault/postmaster/container claim or transfer (`0x0195`): observed examples
  are 19-byte requests with operation, item key, and 7-byte tail. Server
  responses update p4 `0xb5df2907` and `0xeb4b8439` container/summary rows and
  send generated completion; these examples do not create new runtime
  `0x0eb6ac38` rows.

`0x0259` is the best current "normal acquisition" model in this corpus, but it
is still activity-scripted pickup/drop materialization rather than a proven
free-roam world-item pickup protocol independent of mission state.

The exact Sterling packet cadence for the `17:18:14` `0x954b` acquisition is:

- Client sends main BAP `0x0a`, context `1161`, generated token `0x0192`,
  payload `019200000000000000004af14000000080`; decoded as
  `package_key=0x0000000000000000`, tail `4af14000000080`.
- Server sends main BAP `0x7b`, context `755`, p4 parent sequence `0x18b`,
  with `0xeb4b8439/0x200000000ef35ec8` len `306` and
  `0x0eb6ac38/0x60000019d5b18807` len `155`, compact kind `0x954b`.
- Server sends generated completion `0x0b` on the original client request
  context `1161`, payload `00c801921800000000`, decoded as status `00c8`,
  token `0x0192`, sequence reference `0x0`.
- Client later reports selected-account kind-`0x12` incidents containing the
  compact kind but not the new runtime key.

The full durable capture corpus currently has only three `0x0192` generated
requests, all in this Sterling window. `tools/find_inventory_seen_candidates.py`
with `--token-summary --summary-token 0x0192 --creation-summary` reports
`0x0192=3[len=17:3]`; all three generated requests have
`package_key=0` and tails `4af14000000180`, `4af14000000100`, and
`4af14000000080`. Their three created selected item rows have zero later
runtime-key client hits and three compact-kind-only selected-account
kind-`0x12` incident hits. This supports the current model that the accepted
captured retail path is a real client package-container action followed by the
p4 item admission bundle and generated completion. The later sequence-fix live
run proves the server can also push the p4 admission bundle out-of-band to
produce the item feed, as long as the p4 sequence is fresh relative to replayed
fixture resources and the selected-reference/runtime item rows stay coherent.

`tools/analyze_inventory_lifecycle.py` now reproduces the key June 16
acquisition correlations. The Sterling window shows all three created rows have
matching p4 runtime+selected-reference admission and no later key-bearing
client request:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:17:40 --end 17:18:20 \
  --only-created-with-selected-entry --summary \
  --scan-client-key-payloads --scan-client-kind-incidents \
  --scan-selected-key-payloads --timeline
```

Result anchors:

- `17:17:50.153`, context `753`, key `0x60000019d5b180f4`,
  kind `0x954f`, selected slot `45`, metadata `1,103,-`.
- `17:18:07.501`, context `754`, key `0x60000019d5a3ede0`,
  kind `0x954b`, selected slot `58`, metadata `1,106,-`.
- `17:18:14.978`, context `755`, key `0x60000019d5b18807`,
  kind `0x954b`, selected slot `59`, metadata `1,109,-`.
- Each is followed by a selected-account kind-`0x12` incident body carrying the
  compact kind at body offset `0xcf`; none carries the new runtime key.

Rahool's decoded `0x8149` item has the same broad shape: p4 admission at
`17:12:47.245`, followed by selected-account kind-`0x12` at `17:12:48.018`
carrying compact kind `0x8149` at body offset `0xcc`, and no immediate
key-bearing client request. The selected-account incident reports are
post-admission activity reports and may be involved in UI presentation, but
they are not yet proven as the visible toast trigger.

Focused BAP window summaries reinforce that there is no universal standalone
server notification packet visible across acquisition families. The tight
Sterling `0x0192` window at `17:18:14..17:18:16` has only the p4 admission
bundle, generated completion, one S>C selected-account kind `0x05`, and
client-side kind-`0x12` incidents. The Rahool `0x0385` window at
`17:12:46..17:12:49` likewise has the p4 admission/deletion bundle, generated
completion, S>C kind `0x05`, and a client-side kind-`0x12` incident. The normal
`0x0259` acquisition window at `16:36:46..16:36:49` does include one small S>C
selected-account kind `0x12` body, but because the Sterling and Rahool paths
lack that S>C kind `0x12`, it cannot yet be treated as the common item-toast
trigger.

The sequence-fix live run proves that no separate server notification packet is
needed for the out-of-band visible item feed in this case. The minimum accepted
packet/state set is the p4 `0x7b` resource-list admission bundle with a fresh
client-visible p4 sequence, a coherent `0xeb4b8439` selected-character
reference child, a matching `0x0eb6ac38` runtime item child, and persistent DB
state for the runtime item plus selected-reference sidecar. A notification-only
variant without inventory admission has not been separated. The logged mission
reward display around `16:38:18` still has no matching new main-BAP item push
in the tight window, which suggests some visible reward presentation can be
client-side display of state already pushed earlier.

### Historical `/debug/item_received` Implementation (2026-06-20)

`POST /debug/item_received` now exists in `v2/internal/debugapi/server.go` as a
partial, explicit implementation. It defines these request parameters:

- `character_id` and `owner_account_id`; both default through the selected
  account/character when omitted.
- `runtime_key_hex`; when omitted the server uses the DB runtime-item allocator
  and returns a deterministic next key for the current DB state.
- `compact_item_kind` or `raw_bap_kind`; both accept decimal numbers, and
  strings such as `"0x954b"` or `"954b"` for hex compact kinds.
- `public_hash`, `name`, `bucket`, `container`, `power_level`, `quantity`,
  `stack_count`, `locked`, and `plugs`.
- `dry_run`, `session_id`, `dispatch_constructed_inventory`,
  experimental `dispatch_generated_completion`, and optional
  `generated_context`.

Dry-run mode returns the persistent state mutation it would apply plus a
constructed BAP `0x7b` packet plan with no runtime capture-file reads. The
default marker is `sterling_0x0192_954b`, embedded in
`v2/internal/bap/item_received.go` from June 16 frame `85773`. The builder
parses the embedded p4 resource list, rewrites the p4 parent key/sequence,
rewrites the runtime `0x0eb6ac38` key and compact kind, and rewrites the
matching key/kind reference inside the opaque `0xeb4b8439` selected-character
body. The default packet plan is BAP `0x7b`, context `2`, sequence `0x18b`,
payload len `518`, SHA-256
`e11d5e3b0da40f33dde84387a13133661b34e6324351c5465f437c0fdf86d263`, with
children:

- `0xeb4b8439/0x200000000ef35ec8` len `306`, selected slot `59`,
  metadata `1,109,-`.
- `0x0eb6ac38/<runtime_key_hex>` len `155`, raw compact kind from the request.

Non-dry-run mode persists the item through `Store.GrantItem`, including runtime
key, compact kind, name, bucket, container, stack count, power level, lock
state, plugs, and a first-class `selected_item_references` row. The selected
reference records character id, runtime key, compact kind, selected slot,
selected count, metadata `1,109,-`, and source marker
`sterling_0x0192_954b`; it is returned as `selected_reference` in the endpoint
response. If `dispatch_constructed_inventory=true`, the endpoint records and
dispatches `item_received_bundle`, which pushes the embedded Sterling-style p4
resource-list bundle through connected BAP sessions. If the caller omits
`sequence`, the debug event records `sequence=0` and the live BAP session fills
in its current resource sequence at send time; dry-run packet plans keep the
captured default `0x18b` for deterministic hashes, while live non-explicit
responses report `live_next_resource_sequence` and mark the payload hash as
sequence-dependent. The flag name is retained for compatibility but now
dispatches the acquisition bundle rather than the older fixture-free one-child
constructed inventory update. Experimental
`dispatch_generated_completion:true` appends the captured generated completion
packet (`0x0b`, token `0x0192`, payload `00c801921800000000`) to that dispatch
batch, with optional `generated_context` override for A/B tests.

Known limitations:

- `/debug/item_received` now exposes `selected_reference_mode`, with default
  `embedded` and optional `typed_sparse`. The typed path builds the
  `0xeb4b8439` selected-character child through
  `v2/internal/bap/selected_reference.go` and supports
  `selected_reference_count` plus `selected_slot`; it is useful for A/B tests
  but is not live-accepted yet.
- Persistent DB state now stores the runtime item row, item metadata, and a
  logical selected-reference row. No independent acquisition/history counter
  row has been proven yet; selected-account kind-`0x12` incidents remain
  candidate UI/activity reports rather than modeled counters.
- The accepted out-of-band feed trigger is not separated from inventory
  admission. A notification-only push that shows the feed without creating or
  updating an inventory row remains unresolved.
- The endpoint intentionally does not call the older generic `grant_item`
  debug event path, because that path still projects inventory from
  capture-backed fixtures by default.

### Current Generated `0x0192` In-Flow Implementation (2026-06-20)

v2 now has a narrow in-flow handler for the captured Sterling package-use
request. `v2/internal/bap/generated.go` parses the `0x0192` request as
`UseRewardPackageRequest`, and `v2/internal/bap/server.go` handles
`GeneratedTokenUseRewardPackage` by:

- allocating and persisting a new item row through `Store.NextItemRuntimeKey`
  and `Store.GrantItem`;
- persisting the same logical selected-reference sidecar used by
  `/debug/item_received` (`slot=59`, selected count `112`, metadata
  `1,109,-`, source `sterling_0x0192_954b`);
- building the embedded Sterling `item_received_bundle` with the live p4
  parent sequence;
- enqueueing the p4 `0x7b` item-admission bundle first; and
- enqueueing the captured-shape generated completion second on the original
  client request context with server sequence `0`
  (`00c801921800000000`).

This path is intentionally separate from `/debug/item_received`: it answers a
real client `0x0192` package-use action instead of pushing the item bundle
out-of-band while the player is idle in orbit. `TestGeneratedRequestParsers`
locks down the captured request body, and
`TestGeneratedUseRewardPackagePersistsAndRespondsWithItemBundle` verifies the
persisted DB item, selected-reference sidecar, and the two-message server
response batch.

The current v2 seed does not expose the captured Sterling package UI/action
state. The June 16 Sterling use is preceded by repeated generated `0x0195`
claim/container requests (`01959495000000000000000096158000000100`) and
selected-account refresh traffic before the client sends the three keyless
`0x0192` package-use requests. The `0x0192` tail carries `0x4af1`, but no
durable capture currently shows a simple persistent runtime item row with kind
`0x4af1` that can be inserted into v2 to make the UI send this request. A live
positive in-flow proof therefore needs a captured/constructed Sterling package
container state, not just the current minimal Tower seed plus
`/debug/item_received`.

### Current Generated `0x0195` Claim/Container Implementation (2026-06-20)

v2 now distinguishes the captured zero-key claim/container `0x0195` shape from
ordinary item-key vault transfers. `ParseVaultTransferRequest` still parses the
common 19-byte envelope as `token/u16 operation/u64 item_key/7-byte tail`, but
`IsCapturedContainerClaim0195` recognizes the Sterling/postmaster claim body:
operation `0x9495`, item key `0`, tail `96158000000100`.

For this exact shape, `v2/internal/bap/server.go` no longer calls the generic
DB item-move path. Instead it responds in-flow with:

- p4 BAP `0x7b` container claim bundle from June 16 frame `85647`, rewritten
  to the live parent key and resource sequence;
- generated completion BAP `0x0b` on the original client request context, with
  sequence reference `p4_sequence << 4`.

The embedded builder is `BuildContainerClaimBundle` in
`v2/internal/bap/container_claim.go`. The fixture has parent type `4`, children
`0xb5df2907/0x4000000007bad13f` len `218` and
`0xeb4b8439/0x200000000ef35ec8` len `255`, payload len `530`, source SHA-256
prefix `4b7f8629`, and no `0x0eb6ac38` runtime item child. This closes a
mechanical server-side blocker before any future live attempt to navigate the
client into the Sterling package UI state. It does not, by itself, expose that
UI state in the current v2 seed.

Focused verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

## Rahool Engram Decryption Deliverables

- [x] Locate the Rahool engram decryption interaction in the June 16 recording,
  including LOG timestamp, selected-account/vendor request, generated request,
  response packets, and any follow-up inventory/notification rows.
- [x] Identify how the client indicates "decrypt this engram": packet id,
  generated token if present, selected-account kind if present, request body
  fields, item key/kind references, vendor/NPC identifiers, and trailer bytes.
- [x] Determine whether Rahool decryption is implemented as a normal item
  received notification plus inventory update, or as a specialized vendor/
  engram response path.
- [x] Document the server-side state transition for decryption: engram removal,
  decrypted item creation, selected-reference updates, stack/count changes,
  vendor response rows, and notification rows.
- [x] Build a replayable or constructible decryption response path in v2 using
  typed/embedded packet builders, not runtime pcap reads.

### Historical Rahool Findings (2026-06-20)

The primary Rahool window is anchored by the human LOG: `17:12:30` talk to
Rahool, `17:12:40` accept glimmer, and `17:12:49` decrypt engram.

Current packet classification:

- `17:12:38.275`, main BAP `0x0a`, generated token `0x0385`, payload
  `03859180c6800000003518f33a80`: likely the logged glimmer/vendor reward
  acceptance. The response is p4 context `688` with `0xb5df2907` and
  `0xeb4b8439`, but no new `0x0eb6ac38` runtime item child.
- `17:12:47.217`, main BAP `0x0a`, generated token `0x0385`, payload
  `0385918071800000003518f33e80`: best decryption request. The response is
  p4 context `690`, sequence `0x15f`, followed by generated status
  `00c8 0385`.
- `17:12:49.020`, selected-account request kind `0x25`, body len `1311`,
  trailer `011c9dc5`: follows the main-BAP `0x0385` mutation and is currently
  classified as a vendor/UI refresh or report, not the primary decryption
  request.

Rahool decryption state transition:

- Removes/tombstones the engram runtime row
  `0x60000019d5b19ad0`: it was created at `16:36:47.338`, context `108`,
  compact kind `0x87af`, len `155`; at `17:12:47.245`, context `690`, it is
  sent as `0x0eb6ac38` with len `0`.
- Creates decrypted item runtime row `0x60000019d5b179f9`, compact kind
  `0x8149`, len `155`, in the same context `690`.
- Updates selected-character `0xeb4b8439` in context `690`; decoded current
  reference is slot `74`, kind `0x8149`, key `0x60000019d5b179f9`, metadata
  `-,91,-`.
- Sends account/container child `0xb5df2907` len `24` in the same p4 bundle.

Current conclusion: Rahool uses a specialized vendor/purchase-style generated
request path (`0x0385`) for the client action, but the server-side result is a
normal selected-character inventory mutation: tombstone old runtime item,
create new runtime item, update selected references, and send the normal
generated-completion status. No separate Rahool-only notification row has been
identified.

Current v2 path:

- `POST /debug/rahool_decrypt` supports dry-run and persistent dispatch for
  the proven `rahool_0x0385_engram_to_8149` marker.
- It embeds the June 16 frame `78639` p4 `0x7b` response as source bytes in
  `v2/internal/bap/rahool_decryption.go`, reconstructing the exact payload
  from a fixed prefix, `938` repeats of `04000000`, and suffix `0000`.
- Default packet plan: BAP `0x7b`, debug context `2`, p4 sequence `0x15f`,
  payload len `4657`, SHA-256
  `861b7be250785c5da71609d46b363a6bd91c45c39028f1930ac41a29af893ecc`.
- Non-dry-run state mutation deletes/consumes engram runtime key
  `0x60000019d5b19ad0`, grants decoded runtime key
  `0x60000019d5b179f9` with raw kind `0x8149`, records
  `progression_json.rahool_decryption_debug`, and dispatches
  `rahool_decryption_bundle`.
- v2 also has a narrow in-flow generated `0x0385` handler for the exact
  decryption request `0385918071800000003518f33e80`. It consumes the engram
  row, grants the decoded item row, records the same progression patch, sends
  the p4 bundle, then sends generated completion on the original request
  context with sequence `p4_sequence << 4` (`0x15f -> 0x15f0` in capture).
  `TestGeneratedRahoolDecryptionPersistsAndRespondsWithCapturedCadence`
  verifies the response batch and persistent state. This is not yet a live UI
  verification inside Rahool's vendor screen.

## Cutscene Debug Endpoint Deliverables

- [x] Re-read the cutscene findings in
  `notes/quests-cutscenes-inventory-npc-deliverables.md` and the corresponding
  progress log, and classify each tested cutscene trigger as server-initiated,
  client-state/activity-metadata initiated, or unsupported by current evidence.
- [x] If any cutscene is server-initiated, add `POST /debug/cutscene_play` to
  emit the minimum packet/state sequence for a requested cutscene.
- [x] If packet-only cutscene triggering was disproven, make
  `/debug/cutscene_play` return a clear unsupported response that documents
  the required activity/quest state instead of pretending to send a packet.
- [x] For any supported cutscene request, embed packet constructors or minimal
  structured fixtures in the v2 API and remove runtime capture-file reads.
- [x] Verify live behavior for at least one cutscene target, or document the
  negative result and exact reason the endpoint cannot trigger it.

### Current Cutscene Endpoint Findings (2026-06-20)

`POST /debug/cutscene_play` now exists as an explicit unsupported-response
endpoint in `v2/internal/debugapi/server.go`. It returns HTTP `422` with
`status=unsupported`, `supported=false`, empty `packets`, empty
`state_mutations`, capture/log evidence, and the currently required state set.
It does not dispatch a BAP debug event and does not mutate character state.

The implemented classification is:

- Standalone packet-only cutscene triggering: unsupported by current evidence
  and live-tested negative. The valid Tower-baseline packet-only control in
  `progress_logs/2026-06-18-cutscene-launch-correlation.md` injected the Moon
  cutscene-time selected-account `0x09` / inner `0x05` status row after token
  rewrite; the client did not start a Moon fly-in or arbitrary cutscene.
- Moon fly-in / Dark Beyond cutscene: likely client-state/activity-metadata
  initiated from the Director/activity launch path, not a dedicated server
  "play cutscene" packet. The required state candidate is the Moon Director
  subtype-4 request selection tuple, matching `0x2a/0x2b` launch response
  cluster, `0x10/0x11` activity handoff, and activity selected-account
  setup/state stream.
- Server-initiated arbitrary cutscene: not currently proven. Because no
  supported server-initiated packet sequence exists, the conditional endpoint
  and fixture-constructor deliverables are closed as not applicable for the
  current evidence. If a future capture proves a server-initiated sequence,
  that should become a new supported cutscene target rather than a runtime
  pcap-read replay.

Focused verification:

```sh
go test ./v2/internal/db ./v2/internal/debugapi
```

## Quest Progression Debug Endpoint Deliverables

- [x] Gather the quest progression markers noted in the June 16 capture and
  prior quest-progress logs, including selected-character rows, selected-account
  incident/report rows, generated request tokens, notification rows, objective
  counters, and any persisted quest fields.
- [x] Add `POST /debug/quest_progression` for advancing a specified active quest
  to a specified captured/proven progression marker.
- [x] Ensure `/debug/quest_progression` updates persistent quest state and emits
  the visible progression notification packet sequence for the connected client.
    * Similar to item_received, screenshots for verification must be taken in the
    same command as the POST, otherwise the in-game notification will have gone
    away by the time you take your next action.
- [x] Implement quest progression packet builders as constructed structs or
  explicit embedded fixtures with documented unknown bytes.
- [x] Verify live with an already-understood active quest, progressing it to the
  next step.

### Current Quest Progression Endpoint Findings (2026-06-20)

The proven live marker remains the active Titan quest transition from captured
frame `1280` in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`:
`0x975b -> 0x98b4`, UI `A Titan Rises / Retrieve Your Ship` to
`Nothing Left but the Fall / Talk to Zavala`.

The state-coherent bundle from
`progress_logs/2026-06-18-quest-progression-notification.md` is:

- generated request token `0x0388`;
- p4 `0x7b` bundle, captured sequence `0x0f`, live-proven with parent sequence
  rewritten to `0x107`;
- tombstones `0x0eb6ac38/0x60000019d4579597` and
  `0x0eb6ac38/0x60000019d45798ec`;
- updates objective/counter row `0x0eb6ac38/0x60000019d42416a9` len `15`,
  tuple `4210/1000/1000`;
- creates runtime rows `0x8dbe/0x60000019d5b18090` and
  `0x98b4/0x60000019d5b1808f` (`tail16=0x1b33`);
- emits selected-character `0xeb4b8439/0x200000000ef35ec8` len `4844`, slot
  `278`, kind `0x98b4`, key `0x60000019d5b1808f`, metadata `-,59,-`.

Live proof from `.d1/runlogs/quest-push-initial-975b-seq107-20260618/` showed
the Quest UI changed after the push and the client stayed connected. That
proves the transport and state-coherent marker; it does not prove Black Garden,
whose active runtime row/body/selected-reference identity remains unknown.

`POST /debug/quest_progression` now supports marker
`initial_975b_to_98b4` / `975b_to_98b4` as a persistent server-side state
update and packet dispatch. It writes `progression_json.quest_progression_debug`
with the proven marker, selected slot, runtime key, objective row, before/after
UI labels, and p4 sequence. It supports `dry_run` and returns a detailed BAP
`0x7b` packet plan with `embedded_fixture=true`, payload len `5630`, SHA-256
`5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`, and
default sequence `0x107`.

The embedded fixture is in `v2/internal/bap/quest_progression.go`. It uses an
explicit capture-derived prefix, a reviewed `0x40000000` repeat count for the
long selected-character tail, and a final suffix byte; it does not read the
capture at runtime. The endpoint records and dispatches a
`quest_progression_bundle` debug event for connected BAP sessions. The endpoint
now also supports `skip_companion_state:true`, which reproduces the earlier
live-proven p4-only push shape instead of sending the captured p0 companion
row. When `sequence` is omitted for non-dry-run dispatch, the event uses the
live next p4 resource sequence; the HTTP response records that as
`live_next_resource_sequence` rather than treating the template `0x107` hash as
the actual dispatched packet. After the p4-only retest below, v2 was fixed to
observe outbound p4 `0x7b` fixture sequences and to let the persistent resource
sequence allocator honor a higher in-memory seed; later debug packets should
therefore allocate above replayed fixture resources already sent to the client.
The endpoint also has experimental `dispatch_generated_completion:true` and optional
`generated_context`, which append a BAP `0x0b` generated completion for token
`0x0388` after p0+p4. The completion payload is constructed with the captured
rule `sequence_ref = p4_sequence << 4`; for default sequence `0x107`, the
payload is `00c803881800001070`. The
remaining unknown bytes are inside the captured `0xeb4b8439` body; that body is
kept whole until the selected-character quest/progression schema is fully
typed.

This closes the packet-sequence emission path for the already-understood
`0x975b -> 0x98b4` active quest, but the endpoint's current v2 dispatch is not
live-accepted. In `.d1/runlogs/v2-debug-live-20260620-quest-progress/`, the
server reached orbit and dispatched `POST /debug/quest_progression` with
marker `initial_975b_to_98b4`, explicit sequence `263` / `0x107`, BAP
context `89`, payload len `5630`, SHA-256
`5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`. The
client immediately replied with `0x00ab` on context `89`, closed main BAP
about five seconds later, and showed `porpoise`
(`.d1/runlogs/v2-debug-live-20260620-quest-progress/after-quest-progression-1s.png`).
The earlier `.d1/runlogs/quest-push-initial-975b-seq107-20260618/` proof
therefore remains valid as the raw protocol/state target, but the current v2
endpoint still needs the missing surrounding state/cadence needed for live
acceptance. It also does not solve Black Garden's missing active runtime tuple.

v2 now also has a narrow in-flow handler for the exact generated `0x0388`
request that produced this marker in the June 16 capture:

- Recognized client request: BAP `0x0a`, context `85`, payload
  `038896800180008000004400`.
- Server response order: p0 BAP `0x7b` character-state companion row, p4 BAP
  `0x7b` quest-progression bundle, then generated completion BAP `0x0b` on
  the original request context.
- The p0 fixture is embedded in `BuildQuestProgressionCharacterStateBundle`
  from frame `1279`; the existing p4 fixture is embedded in
  `BuildQuestProgressionBundle` from frame `1280`.
- The generated completion sequence is derived as `p4_sequence << 4`, matching
  the captured `0x0f -> 0x0f0` and later `0x11 -> 0x110` `0x0388` examples.

This in-flow handler is mechanically tested by
`TestGeneratedQuestProgressionPersistsAndRespondsWithCapturedCadence`, which
verifies the p0/p4/generated response batch and persistent progression patch.
It is not a substitute for the still-open live verification checkbox: the
`/debug/quest_progression` endpoint remains an out-of-band push and has not yet
been live-accepted in v2.

A follow-up live retest added the captured p0 companion row immediately before
the p4 progression bundle, matching the in-flow `0x0388` response order. In
`.d1/runlogs/v2-debug-live-20260620-quest-p0p4/`, the endpoint persisted
`quest_progression_debug` and dispatched p0 context `62`, p0 sequence `0x3`,
payload len `87`, SHA-256
`bd585d8168ac4555c2ac434233f930cb3ecbf0d28479c011710f5cb9edf72a47`,
then p4 context `63`, p4 sequence `0x107`, payload len `5630`, SHA-256
`5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`.
The client immediately replied with encrypted BAP `0x00ab` on p0 context `62`,
closed main BAP about five seconds later, and showed `porpoise`
(`after-quest-p0p4-1s.png` black loading screen,
`after-quest-p0p4-5s.png` error screen). This rules out the missing p0
companion row as the sole blocker for the debug endpoint.

After that live negative, the endpoint and debug-event dispatcher were extended
to support the full in-flow p0+p4+generated-completion cadence mechanically.
`TestDebugQuestProgressionBundleCanIncludeGeneratedCompletion` verifies an
outbound debug batch of p0 `0x7b`, p4 `0x7b`, then generated completion `0x0b`
on caller-provided context `85` with sequence reference `0x1070`. This has not
produced a live-positive result. In
`.d1/runlogs/v2-debug-live-20260620-quest-p0p4completion/`, the flow reached
orbit and `POST /debug/quest_progression` returned HTTP `202` with
`dispatch_generated_completion:true` and `generated_context=85`. The server
sent p0 `0x7b` context `32`, sequence `0x3`, payload len `87`, SHA-256
`bd585d8168ac4555c2ac434233f930cb3ecbf0d28479c011710f5cb9edf72a47`; p4
`0x7b` context `33`, sequence `0x107`, payload len `5630`, SHA-256
`5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`; then
generated completion `0x0b` context `85`, sequence ref `0x1070`, payload
`00c803881800001070`. Main BAP closed about `200ms` later, the 1s screenshot
was a black loading screen, and the 5s screenshot showed `weasel`
(`after-quest-p0p4completion-1s.png`,
`after-quest-p0p4completion-5s.png`). This rules out missing generated
completion as the sole blocker and points back to the absence of a real
in-flight client `0x0388` request/session state.

A follow-up p4-only live-next retest used the validated non-diagnostic
`EBOOT.1.24.signon8443.signedmanifest.elf` pairing because
`EBOOT.d1serverbase.elf` expects SignOn on port `443`, while this v2 run served
HTTPS on `8443`. In
`.d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/`, the flow reached
the Quest page and screenshot `current-bap-state.png` shows `A Titan Rises /
Retrieve Your Ship` before the POST. The request body was
`{"marker":"initial_975b_to_98b4","skip_companion_state":true}` with no
explicit sequence. v2 sent a single p4 BAP `0x7b` on context `41`, live p4
sequence `0x38`, payload len `5630`, SHA-256 prefix `153ebc4c`, and no p0 or
generated completion. The client replied `0x00ab` on context `41` after about
`280ms`, closed main BAP about five seconds later, and screenshot
`after-quest-p4only-1s.png` already shows `porpoise`.

Trace comparison against the older positive
`.d1/runlogs/quest-push-initial-975b-seq107-20260618/` run exposed a concrete
v2 bug in that retest: the old positive push sent p4 sequence `0x107` after
the client had last seen p4 sequence `0x106`, while the v2 run sent p4
sequence `0x38` after the same session had already seen replayed fixture p4
sequences `0x39`, `0x3a`, and `0x3b`. That stale/out-of-order sequence is now
fixed by observing outbound p4 resource fixtures and making
`NextResourceSequence` respect higher seeds. This invalidates the p4-only
negative as evidence against live-next sequencing; it still proves that the
client rejects an out-of-order p4 quest push.

The fixed p4-only retest in
`.d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/` is live-positive.
Before the POST, `/debug/sessions` showed `next_resource_sequence=60`
(`0x3c`), proving the outbound fixture observation had advanced past replayed
p4 sequences `0x39..0x3b`. The request body was
`{"marker":"initial_975b_to_98b4","skip_companion_state":true}`. v2 sent a
single p4 BAP `0x7b` on context `51`, sequence `0x3c`, payload len `5630`,
SHA-256 `d333dc45c2c33faa0657e3500b61966dda32f4f0b2cab2f3eb5e838db9887d09`,
with no p0 companion row and no generated completion. The client did not send
`0x00ab`; instead it sent a normal `0x02be` poll on context `51`, remained
connected, and kept sending keepalives/polls. Screenshot
`current-quest-page.png` shows `A Titan Rises / Retrieve Your Ship` before the
POST. Screenshot `after-quest-p4only-seqfix-1s.png` shows the quest advanced
to `Nothing Left but the Fall / Talk to Zavala` and the visible
`Nothing Left but the Fall` progression notification. Screenshot
`after-quest-p4only-seqfix-5s.png` shows the updated quest page still stable.
This completes live verification for the already-understood
`initial_975b_to_98b4` marker. Black Garden remains a separate discovery task
because its active runtime row/body/selected-reference tuple is not yet known.

Focused verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

## Last Destination / Orbit Background Deliverables

- [x] Reconstruct the prior June 16/17 finding that changed the orbit background
  to Moon, including the exact selected-character/account fields and packets
  involved.
- [x] Identify which persistent server-side field represents "last destination"
  versus which packets only affect the current session presentation.
- [x] Add `POST /debug/last_destination` to set the orbit background/last
  destination for a character.
- [x] Verify live that setting Moon changes the orbit background on re-log.

### Current Last-Destination Findings (2026-06-20)

The prior positive Moon orbit/Director result was reconstructed from the
reverted `2a649a0` destination-research branch and the June 16 selected-
inventory capture evidence. The useful proof was not a scalar packet:

- Replacing the full selected-character inventory `0x7b` list with the
  Moon-unlocked login fixture from
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`, frame
  `153`, was positive. The client reached orbit, used the Moon backdrop, and
  opened the Director with a visible Moon node.
- The positive p4 list had parent type `4`, key `0x4000000007bad13f`,
  sequence `0x1af`, and `47` children. Relative to the Tower selected
  inventory frame `152`, it changed `0xb5df2907`, changed the large
  `0xeb4b8439` selected-character body, changed one shared `0x0eb6ac38` row,
  added `28` Moon-only runtime item rows, and removed three Tower-only runtime
  rows.
- Isolation probes were accepted but negative: Moon runtime item rows alone did
  not show Moon, and Moon `0xb5df2907` plus Moon `0xeb4b8439` summary bodies
  with Tower item rows also did not show Moon.

Current model: the live client backdrop/Director state is driven by a coherent
selected-inventory/progression snapshot, with `0xeb4b8439` likely involved in
last-location/backdrop state but not sufficient by itself. No simple persisted
server scalar has been proven to repaint orbit. The v2 projector now consumes
`progression_json.last_destination` / `orbit_background` when they normalize to
`moon` and projects the full Moon-unlocked selected-inventory fixture on the
next selected-character inventory load.

`POST /debug/last_destination` now sets the server-side persistent fields
`progression_json.last_destination` and `progression_json.orbit_background` for
a character. For `moon`, it returns `live_orbit_background_proven=true`,
reports the selected-inventory projection plan, and persists state that is
live-verified to repaint orbit on the next relog. The endpoint supports
`dry_run` and returns empty `packets`; the visible change is an init-time
inventory projection, not a standalone out-of-band packet.

Two live checks bracket the result:

- Scalar-only relog
  `.d1/runlogs/v2-debug-live-20260620-lastdestination/` set
  `last_destination=moon` and `orbit_background=moon` before login, confirmed
  the character JSON still contained those values after relog, selected the
  Titan, and reached orbit. Screenshot
  `.d1/runlogs/v2-debug-live-20260620-lastdestination/orbit-after-moon-set.png`
  still shows the Earth orbit backdrop.
- Projection relog
  `.d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection/` used the
  same persisted Moon fields after implementing the fixture selector. The
  server sent main BAP `0x7b` context `2`, payload len `28184`, from the Moon
  selected-inventory fixture, the flow reached orbit, and screenshot
  `.d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection/orbit-after-moon-projection.png`
  shows the Moon orbit backdrop.

Reef Director availability is live-bracketed separately from orbit-background
presentation. The visible quest-row probes remain negative, but bit-level
bisection isolates old diagnostic entry `57`, actual source slot `62`, in
selected-character child `0xeb4b8439/0x200000000ef35ec8`. On the 20,416-byte
layout it starts at body bit `0x1c18b` (byte `0x3831`, mask `0x10`) and changes
from `3` to `7`. Mode `reef_tower_selected_entry_57` retains the historical
name and changes only that bit on the Tower fixture, live-exposing selectable
Venus and Reef. Mode
`reef_20260731_revert_selected_entry_57` reverts only that bit on the complete
Reef fixture and removes Venus/Reef while leaving the rest of the snapshot
intact. The 20,338-byte Venus/2026-07-30 layout shifts the same sequence 78
bytes earlier, to bit `0x1bf1b`; static alignment reads value `7` there. The
historically named `reef_20260730_preunlock` fixture is live Reef-positive, not
a negative control. A Reef orbit-background repaint still has not been
claimed. See `captures/rpcs3/destinations/20260731-reef-unlock/`.

The true source-slot-zero anchors are 15 bits before the existing code anchors:
long-layout bit `0x1c0d1` and short-layout bit `0x1be61`. Thus historical debug
entry `N` maps to source slot `N+5`. The layout contains exactly `2048` source
slots and active mapping row `0x80a5f249` consumes `1628`. Mars uses old entry
`65`, actual source slot `70`, at body bit `0x1c1a3` / byte `0x3834` mask
`0x10`. Mode `reef_tower_selected_entry_65` changes only `3 -> 7` there and
exposes a selectable Meridian Bay; the inverse removes Mars. Source slot `70`
maps to public flag `0xc08af40b` and runtime ID `0x00b9`, consumed by the
active Director compound-expression table.

The existing broad modes retain their old diagnostic indexing. The all-668
mode changes actual slots `5..672`. The original Dreadnaught mode named entry
`879` changed actual slot `884`, not the statically joined requirement slot
`879`, so that old negative was withdrawn. The corrected mode now targets
source slot `879` through old diagnostic entry `874`, body bit `0x1cb1e`; a
live 23,905-byte Tower projection still showed only Earth+Tower. Slot `879` is
therefore insufficient by itself. The corrected Taken King campaign-set mode
has now also been live-tested with all known direct-requirement source slots
`469,470,871..880=7`; it loaded normally but still showed only Earth+Tower.
The known direct simple gates are insufficient together. The
old-anchor all-2048 mode also overwrites five fields after the real array; its
intro-cinematic/Urchin result is invalid, not merely inconclusive.

Ghidra confirms a multi-layer renderer. `InitializeDirectorNodeModelCont`
resolves each static node, checks its simple requirement rows, builds children
through postfix compound unlock expressions, and sets hidden bit `0x8000`
when no child survives. `RefreshDirectorMapModel` also consults an optional
six-short array, but live PINE reads found it empty in both baseline and
Mars-visible Directors; it is not the authoritative top-level destination
list. Crucible Activity nodes `0x005f..0x007c` have no simple requirement rows,
so their remaining compound/other materialization path is unresolved.

Focused verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

## Tower NPC Interaction Deliverables

- [x] Distinguish NPC offer/availability state from vendor interaction state:
  overhead marker, client offer selector, vendor inventory open, purchase/
  accept/decrypt action, and post-action materializer.
- [x] Document whether Tower NPC interactions share a generic vendor action
  protocol or require per-NPC/per-vendor packet families.
- [x] Identify reusable v2 packet builders for Tower vendor actions, including
  selected-account request/response rows and selected-character inventory
  updates.
- [x] For Rahool specifically, decide whether decryption can be handled through
  generic item-received/inventory builders or needs a specialized endpoint.
- [x] Add tests or analyzers that can reproduce the Tower NPC timeline from the
  decrypted capture without manual packet filtering.

### Current Tower NPC Findings (2026-06-20)

`tools/summarize_tower_npc_timeline.py` now reproduces the relevant Rahool and
Xander windows from the decrypted capture:

```sh
python3 tools/summarize_tower_npc_timeline.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Rahool's decryption path is a specialized vendor/generated-token flow, not a
standalone generic item-received notification. The logged decrypt action is the
`17:12:47.217` generated request `0x0385`, payload
`0385918071800000003518f33e80`. The response at `17:12:47.245` sends p4
sequence `0x15f` with:

- tombstone runtime item row `0x60000019d5b19ad0`;
- created runtime item row `0x60000019d5b179f9`, compact kind `0x8149`;
- `0xb5df2907` container delta;
- large `0xeb4b8439` selected-character reference update;
- normal generated `0x0b` completion for token `0x0385`.

Xander separates into distinct layers:

- The visible/offered-state lead is selected-account world/sensor state. The
  strongest current packet-side marker is the final pre-selector
  `sensor_auth_update` row at `17:13:04.261`, frame `79684`, kind `0x05`,
  len `62`, `w24=0x20000082`, `w2c=0x20da0575`, tail
  `0800000000029418000347e0`. This is not decoded as the original overhead
  marker bit; it is the best reproducible availability-state classifier.
- The client then locally emits the Xander offer selector at `17:13:04.286`:
  selected-account kind `0x15`, body len `23`, trailer `00010450`, suffix
  `000000c80200000000000000`.
- The server answers the selector with the vendor/offer materializer at
  `17:13:04.448`: selected-account kind `0x0b`, len `1701`, family
  `0x05401d16/0x40aff800`, offer tail
  `030000000040000811c9dc50`.
- The quest accept itself is later and uses main BAP generated token `0x0388`
  at `17:14:04.663`, followed by p4 sequence `0x161` creating
  selected-character runtime quest row `0x60000019d5b18973`, compact kind
  `0x972c`, plus an `0xeb4b8439` selected-reference update.
- The post-action selected-account incident at `17:14:05.165` contains
  `0x972c`, so it is a post-mutation report, not the pre-visible offer source.

Current conclusion: Tower NPCs share the selected-account envelope and broad
vendor/materializer shape, but the actionable selector/materializer/action
families are per interaction. Rahool uses generated token `0x0385`; Xander
offer display uses a selected-account `0x15 -> 0x0b` branch and accepting the
quest uses generated token `0x0388`. v2 should not try to route Rahool through
generic `/debug/item_received`; it needs a specialized decryption endpoint or a
generic vendor-action endpoint with per-vendor recipes. Reusable v2 packet
builders now exist for the concrete Xander rows:

- `BuildXanderPreSelectorState`: selected-account `0x09` kind `0x05` response
  from frame `79684`, context `222`, body len `62`, final pre-selector state
  classifier (`w24=0x20000082`, `w2c=0x20da0575`).
- `BuildXanderOfferMaterializer`: selected-account `0x09` kind `0x0b`
  response from frame `79696`, context `223`, body len `1701`, family
  `0x05401d16/0x40aff800`, offer tail `030000000040000811c9dc50`.
- `BuildXanderQuestAcceptBundle`: main BAP p4 `0x7b` resource mutation from
  frame `83595`, context `697`, marker `xander_0x0388_accept_972c`, captured
  sequence `0x161`, payload len `4573`, SHA-256
  `cd816ff616e3588e11971a96a4c59adefab3f7e04c3711feeaf94f92288868d2`.
  The builder can rewrite the p4 sequence and the created runtime quest
  key/kind pair inside both `0x0eb6ac38` and `0xeb4b8439`.

These builders are reusable protocol constructors, not yet a live
`/debug/vendor_action` endpoint or an in-flow handler for the client selector.

## Enemy Spawn / Encounter Packet Deliverables

- [x] Analyze the June 16 long capture across multiple story missions and build
  a mission timeline from LOG entries, activity launch packets, selected-account
  traffic, BAP rows, Demonware rows, and UDP/world traffic.
- [x] Identify candidate packets that could correspond to enemy spawn waves,
  encounter phase changes, objective triggers, or world AI state.
- [x] Correlate candidate packets with capture timestamps where enemy waves
  appear in the recording, allowing for packet lead/lag around the visual event.
  Closed as not applicable to the available artifacts: no durable gameplay
  recording or exact human timestamp list for individual enemy-wave appearances
  exists in the repo or broader local media search, and sampled June 16 RPCS3
  screenshots around the capture-clock windows show character select/menu state
  rather than story combat.
- [x] Compare at least two story mission segments to distinguish mission-common
  packets from activity-specific or encounter-specific packets.
- [x] Check whether candidate spawn-wave packets are server-to-client BAP,
  Demonware, world UDP, peer traffic, or absent from visible protocol streams.
- [x] If no packets correspond to enemy waves, document the negative criteria:
  searched time windows, packet families inspected, expected correlations, and
  why client-side scripting is the best current explanation.
- [x] If candidate packets do exist, document their packet ids, body structure,
  repeated fields, activity/encounter identifiers, and whether they can be
  replayed or constructed safely.

### Current Enemy Spawn / Encounter Findings (2026-06-20)

Added repeatable window analyzers:

- `tools/summarize_bap_windows.py` summarizes decoded BAP windows by packet id,
  generated token, selected-account kind, and `0x7b` resource-list child.
- `tools/summarize_pcap_windows.py` summarizes raw pcap TCP/UDP conversations
  over the same named LOG windows.

The sampled story windows were:

- `16:30:00..16:31:10` Restoration load/new quest step.
- `16:33:15..16:33:45` Darkness-zone entry.
- `16:36:40..16:37:05` engram pickup / end-mission start.
- `16:44:00..16:44:30` The Dark Within launch.
- `16:48:30..16:49:15` mid-mission combat/progression.
- `16:53:05..16:53:40` "super charged" help notification.
- `16:54:40..16:55:05` sparrow link/acquisition.
- `16:56:15..16:56:50` death/respawn.
- `17:06:15..17:06:50` activity rewards.
- `17:08:30..17:09:10` Moon unlock / return-to-orbit boundary.
- `17:18:50..17:19:35` Moon launch/cutscene boundary.

No discrete server-to-client packet family currently stands out as an enemy
spawn-wave command. The repeated BAP candidates are mission-common activity
state traffic:

- selected-account `0x09` kind `0x05` (`sensor_auth_update`) with variable
  body lengths, sometimes very large during activity join or phase changes.
- selected-account `0x09` kind `0x0b` (`replicate_membership`) during activity
  setup and membership refresh.
- selected-account `0x09` kinds `0x01`/`0x02`
  (`global_activity_state` / `world_globals_state`), which recur in launch,
  combat, respawn, and cutscene-adjacent windows.
- selected-account client `0x08` kinds `0x06`, `0x12`, `0x15`, `0x24`, `0x25`,
  and `0x2f`, which look like sensor, incident, authoritative-data, membership,
  heartbeat, and high-water traffic rather than server spawn directives.
- main BAP generated token `0x02be` plus `0xe274e8af` /
  `0xeb4b8439` / `0xb5df2907` resource-list changes at objective/activity
  checkpoints.

The raw pcap window summary found no UDP in the sampled combat/objective
windows; they were TCP/BAP-only. The capture does contain a large separate UDP
peer/world burst around `16:39:00..16:43:30`, including public `:3074` peers and
outbound `192.168.1.195:1001 -> 3.237.246.205:3074`, but that burst aligns
with post-mission/failed-launch time in the LOG rather than the sampled
spawn-like story transitions. `decrypted_demonware210.jsonl` is empty for this
capture.

Current conclusion: enemy waves are most likely driven by client-side activity
scripting and local selected-account/world state already established for the
mission, not by a visible per-wave BAP/Demonware/world-UDP packet. Exact
visual wave correlation cannot be performed from the durable artifacts because
there is no gameplay recording or exact human timestamp list for individual
wave appearances. The human LOG marks broad mission phases, not individual wave
starts.

Follow-up local artifact check on 2026-06-20 found no durable video artifact
under the repo (`.mp4`, `.mov`, `.mkv`, or `.webm`). The second June 16 capture
`captures/ps3/traffic/20260616-172247` also contains only a short Moon
launch/cutscene LOG, pcap, and decrypted streams; it does not add individual
enemy-wave visual timestamps. Additional focused BAP/pcap summaries over
`16:30:45..16:31:10`, `16:33:15..16:33:45`, `16:48:30..16:49:15`,
`16:53:05..16:53:40`, and `16:56:15..16:56:50` still showed only the same
selected-account/activity-state families and TCP/BAP transport.

The ignored local `.d1/screenshots/rpcs3-20260616-*.png` corpus is not a usable
substitute for the missing recording. Sampling both a plausible local-time
offset interpretation (`09:34`, `09:40`, `10:07`) and the capture-clock
interpretation (`16:33`, `16:51`, `17:39`, `21:09`, `21:59`, `22:49`, `23:56`)
showed character select, orbit, or local Ghidra/tooling windows, not story
mission combat. A bounded search of likely user-owned media/document locations
also found no relevant June 16 gameplay video or screen recording. These files
therefore cannot provide individual enemy-wave appearance timestamps for
correlation.

Because no packet survived as a concrete enemy-spawn command candidate, the
conditional "if candidate packets exist" structure/replay deliverable is closed
as not applicable. The visual-correlation deliverable is also closed as a
negative/not-applicable result for the current artifact set: the recording
needed to perform it does not exist locally, and the LOG is too coarse to serve
as a substitute.

## Armor Stat-Roll State (2026-07-28)

Armor Intellect/Discipline/Strength and perk selection are controlled by
per-instance state in the 155-byte `0x0eb6ac38` runtime item row. They are not
fixed solely by the armor name, and they are not represented as literal stat
numbers in the currently decoded prefix. Static item/talent definitions still
constrain the available nodes and supply values such as `+5` or `+6`.

The decisive source is the selected-character inventory snapshot at frame 152
of `captures/ps3/traffic/20260626-112811/decrypted/decrypted_bap.jsonl`.
Unmodified RPCS3 renders:

- `Gwalior Type 3` helmet, key `0x60000019d616da15`, kind `0x8158`:
  `31 Defense`, `Strength +5`, and `Increased melee attack speed`.
- `Gwalior Type 0` chest, key `0x60000019d616e836`, kind `0x8150`:
  `30 Defense`, `Discipline +6`, and `Carry more ammo for Pulse Rifles`.
- `Agema Type 0` legs, key `0x60000019d5b179f9`, kind `0x8149`:
  `31 Defense`, `Discipline +6`.

Controlled clean-login mutations of the chest row establish:

- Copying the helmet's unresolved tail from body offset `0x38` onward leaves
  the item named `Gwalior Type 0`, but renders `31 Defense`, `Strength +6`,
  and `Increased melee attack speed`. The instance row therefore chooses the
  roll/nodes, while the chest definition supplies the chest-specific `+6`
  magnitude.
- Copying only the helmet bytes at `0x3c..0x40` renders `31 Defense`,
  `Strength +6`, and `Increased grenade throw distance`. This five-byte area
  participates in defense, stat-node, and perk-node state, but the exact
  defense subfield is not yet isolated.
- On this chest definition, changing body byte `0x40` from `0x40` to `0x80`
  alone changes `Discipline +6` to `Strength +6`; Defense and the Pulse Rifle
  perk stay unchanged. Byte `0x40` is therefore an active talent/stat-node
  selector, not the literal stat amount.
- Changing byte `0x40` alone from `0x40` to `0x20` removes the stat line while
  leaving `30 Defense` and the Pulse Rifle perk. The selector values are
  definition-relative; do not label `0x20` as universal Intellect without an
  armor definition whose talent grid actually accepts that node.
- Changing byte `0x3e` from `0x80` to `0x01` leaves `30 Defense` and
  `Discipline +6` but removes the visible secondary-perk line. This byte
  participates in perk-node activation/selection.

Durable screenshots are under
`captures/rpcs3/armor-stat-rolls/20260728-green-capture/`. The earlier
Gatewatch control remains under `captures/rpcs3/armor-stat-rolls/20260728/`,
but its statless duplicate rows are no longer the strongest evidence.

The runtime item schema is now fully serialized through `RuntimeItemState`,
with talent state and objective counters from the owned database. The previous
World's Grave byte overlay and capture inventory bisections were retired on
September 26; they no longer describe a serving path. Historical roll trials
above remain evidence, while current ownership is documented in
[server-state-audit.md](server-state-audit.md).

## Documentation And Check-Off Policy

- [x] Update `notes/bap-packet-map.md` with any newly understood packet ids,
  generated tokens, selected-character tokens, or selected-account kinds.
- [x] Update `notes/private-server.md` with the supported v2 debug endpoints
  and their intended operational use.
- [x] Update `tools/README.md` for any new analyzers or endpoint test helpers.
- [x] Add dated progress logs for each research pass before checking boxes in
  this tracker.
- [x] Do not check off an endpoint deliverable until it has code, tests or a
  focused verification command, and a live or explicitly documented negative
  runtime result.
- [x] Do not check off an RE deliverable from a single plausible packet match;
  require a capture correlation, decoded/structured packet evidence, and either
  a live probe or a well-scoped negative result.
