# 2026-06-08 Replay Hardening

## Context

Three June 8 hardware captures were classified as no-peer Tower attempts:

- `captures/ps3/traffic/20260608-231100`
- `captures/ps3/traffic/20260608-231354`
- `captures/ps3/traffic/20260608-231701`

All three have no `0x12d` activity endpoint pushes, no peer records in BAP
`0x2b`, and no sustained UDP beyond DNS in the checked pcaps.

## Changes

- Updated replay aliases so `tower-solo-gold` points at
  `captures/ps3/traffic/20260608-231100/decrypted/decrypted_bap.jsonl`.
- Kept `tower-solo-gold-20260604` as a compatibility alias to the new gold
  capture so old commands do not silently select the peerful June 4 capture.
- Added explicit aliases for `tower-solo-20260608-231100`,
  `tower-solo-20260608-231354`, and `tower-solo-20260608-231701`.
- Updated `tools/ps3_custom_server_capture.py` to default to
  `tower-solo-gold`.
- Wired selected-account request-span rewriting into the real encrypted replay
  send path, not only the isolated helper tests.
- Added `-bap-replay-selected-account-rewrite` with default `request-spans`;
  retained `-bap-replay-selected-account-rewrite-mode` as a deprecated alias.
- Added content-keyed selected-account replay matching for understood request
  kinds, especially `sensor_sense_update`/`0x06`, while preserving broad
  compatibility for run-local setup and batching-sensitive `0x15` requests.

## Remaining TODOs

- Decode/generate the large selected-account `0x05` and `0x0b` state rows.
- Identify the source of the run-local `global_activity_state` `0x01` bytes
  seen in the June 8 solo diffs.
- Replace replay fallbacks with structured selected-account handlers as field
  meanings become known.

## Verification

`go test ./...` passes after the replay hardening changes.

## 2026-06-09 Addendum: Hardware Run 20260609-003645

The `captures/ps3/traffic/20260609-003645` server log diverged from
`tower-solo-gold` before the previously observed second ship-fly-in loop. A
byte/content diff of selected-account traffic showed:

- The run used `captures/ps3/traffic/20260608-231100` as its gold replay source.
- The live stream sent an extra no-response `0x16` request after the first
  `0x25`; that request appears in older peerful-ish traces and is not present
  in the June 8 no-peer gold captures.
- After a live `0x15`, the client sent a `0x25` whose content matches the
  corresponding `20260608-231701` request and is compatible with the
  `20260608-231100` request under the current normalized `0x25` matcher.
- Replay still deferred because the cursor was parked on a captured short
  no-response `0x15` before the compatible captured `0x25` response.

Code change:

- Added a narrow selected-account fallback that lets a live `0x25` cross one
  captured short no-response `0x15` only after the session has already seen a
  live `0x15`, and only when the future captured `0x25` payload matches via the
  existing selected-account payload matcher.
- Kept the older guard that prevents premature `0x25` from skipping a pending
  `0x15` before the live `0x15` branch has occurred.

Verification:

- `go test ./internal/bap -run 'SelectedAccount25.*NoResponse15|SelectedAccountFallbackDoesNotConsumeDifferentKindBurst'`
- `go test ./internal/bap`
- `go test ./...`

## 2026-06-09 Addendum: Hardware Run 20260609-114740

The follow-up hardware run `captures/ps3/traffic/20260609-114740` reached past
the previous selected-account cursor blocker. The new
`selected-account crossed no-response 0x15 to compatible 0x25` path fired on
the activity connection.

The next divergence was response partitioning:

- Live activity selected-account sequence:
  `03 11 25 16 15 25 30 25 0e`
- The live post-`0x15` large `0x25` body matches the
  `20260608-231701` branch shape (`...000002a...`) rather than the active
  `20260608-231100` replay base.
- `20260608-231100` attaches the selected-account `0x12/62` state response to
  the post-`0x15` large `0x25` burst.
- `20260608-231701` sends that `0x12/62` response after the following `0x30`,
  which matches the current hardware branch.

Code/docs change:

- Moved `tower-solo-gold` and compatibility alias `tower-solo-gold-20260604`
  to `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`.
- Kept `tower-solo-20260608-231100` as comparison evidence, not the active
  default replay base.
- Added a regression test that requires active `tower-solo-gold` to keep the
  post-`0x15` large `0x25` burst free of the `0x12` response and to return that
  `0x12` response from the following `0x30`.

## 2026-06-09 Addendum: Hardware Run 20260609-120032

The follow-up hardware run `captures/ps3/traffic/20260609-120032` still
porpoised after the first ship animation. Its selected-account sequence reached
the `0x30` branch but then diverged as:

`03 11 25 16 15 25 15 30 25 0e`

The critical replay bug was that a live post-`0x30` `0x25` heartbeat was being
treated as compatible with the next captured post-`0x30` `0x0f` poll rows. The
server sent captured `0x0f` poll responses against the live `0x25`, then the
client immediately sent `0x0e` leave/disconnect.

Code change:

- Removed default promotion of a live post-`0x30` selected-account `0x25` into
  captured `0x0f` poll responses.
- The default now accepts that live `0x25` as deferred/no-response at a captured
  poll boundary and leaves the captured `0x0f` rows available for real `0x0f`
  requests.
- The diagnostic `SelectedAccountPost30NoResponse25` path still consumes a
  shape-compatible captured no-response `0x25` when explicitly enabled.
- Made the pre-`0x30` short `0x15` branch preserve the next captured `0x30`
  request whether that `0x30` has a response or not.

Regression coverage:

- A premature post-`0x30` live `0x25` now returns no frames and preserves the
  captured `0x0f` poll responses.
- A sequence shaped like the latest hardware branch,
  `0x25 -> short 0x15 -> 0x30 -> post-0x30 0x25 -> real 0x0f`, preserves the
  captured `0x30` and later poll response.

Verification:

- `go test ./internal/bap -run 'TestCaptureReplaySelectedAccount(ExactNoResponse30|Short15|Post30NoResponse25|Pre30Short15|25Skips|25DoesNotSkip)'`
- `go test ./internal/bap`
- `go test ./...`

## 2026-06-09 Addendum: Hardware Run 20260609-123100 And Compatibility Profile

The follow-up hardware run `captures/ps3/traffic/20260609-123100` still
porpoised after the first ship animation. The previous bug fix fired:

`bap capture replay selected-account deferred post-0x30 live 0x25 at captured poll boundary`

The client then sent selected-account kind `0x0e` about 31 ms later. The
activity selected-account sequence was still short:

`03 11 25 16 15 25 30 25 0e`

The pcap had no world/peer UDP beyond DNS, and the activity BAP connection
closed after about 1.6 seconds, so this remains a BAP selected-account branch
problem rather than UDP/world traffic. Byte diffs showed that the final live
post-`0x30` `0x25` is a hybrid branch shape: it preserves the newer post-poll
tail but carries a `0x2e`/phase word seen on pre-`0x30` branches in other
captures. The body does not exactly occur in the clean no-peer gold captures.

The older custom-server hardware run `captures/ps3/traffic/20260605-233003`
reached the long selected-account poll/update stream and visually got to the
second ship fly-in. That run used an older mixed-capture command shape and
several diagnostic selected-account replay flags. To make that branch
reproducible without manually rebuilding the command line:

- Restored `d1-server` flags `-bap-replay-activity-capture` and
  `-bap-replay-activity-connection`.
- Added `tools/ps3_custom_server_capture.py --compat-profile
  tower-20260605-flags` to keep the current gold capture but enable the old
  selected-account compatibility switches.
- Added `--compat-profile tower-20260605` to recreate the old mixed June 4
  main/activity replay profile, activity connection `1`, `0x12d` endpoint policy
  `drop`, no deferred launch-tail suppression, and the same selected-account
  flags.

Use `tower-20260605-flags` first when trying to identify whether the old
selected-account compatibility switches alone steer the client out of the early
`0x0e` branch. Use `tower-20260605` only as a deliberate compatibility probe;
it is not the current no-peer source-of-truth baseline.

## 2026-06-09 Addendum: Hardware Tower Load 20260609-145012

Run `captures/ps3/traffic/20260609-145012` is the first confirmed physical PS3
Tower load against the local custom server.

Capture metadata:

- PS3 `192.168.1.195`, Mac/server `192.168.1.196`, interface `en7`.
- Server binary `.d1/bin/d1-server-current`.
- BAP listeners `192.168.1.196:7501` and `192.168.1.196:30001`.
- Replay `-bap-replay-capture tower-solo-gold` with activity connection `1`.
- Endpoint policy `-bap-replay-peer-udp-endpoint none` and
  `-bap-replay-activity-state-udp-endpoint none`.
- Compatibility profile `tower-20260605-flags`.
- Selected-account terminal mode `minimal-poll-post15-state`.

Server log highlights:

- Main BAP used replay connection `0` and rewrote the activity endpoint to
  `192.168.1.196:30001`.
- Activity BAP used replay connection `1`.
- The activity selected-account setup path rewrote kind `0x04` and kind `0x0b`
  responses from the live setup request fields. Kind `0x05` did not log a
  rewrite because the token-derived bytes already matched the live run.
- The activity stream continued through long selected-account `0x06` polling
  up to context `120`, consistent with being in the loaded activity rather than
  the earlier immediate `0x0e`/Porpoise path.
- The capture has no disconnect/session summary because the server was shut
  down manually at the end of the successful observation window. The last main
  keepalive replay miss happened at shutdown time and should not be treated as
  the load failure.

Network sanity:

- IP conversations: `192.168.1.195 <-> 192.168.1.196` had 640 frames /
  about 241 kB over 156 seconds; `192.168.1.195 <-> 44.239.193.158` had
  14 frames / 2719 bytes.
- TCP conversations to the local server were sign-on HTTPS `:443`, content HTTP
  `:80`, main BAP `:7501`, and activity BAP `:30001`.
- UDP was only local DNS for `www1.signon.deadorbit.net`.
- The only non-local flow was `192.168.1.195:58253` to
  `44.239.193.158:5223`. It had no DNS query or captured TCP handshake and did
  not use Destiny BAP/content/world ports, so it is most likely console/PSN
  background traffic, not an unexpected Destiny server dependency.

Current interpretation:

- The physical client can reach Tower with the single `tower-solo-gold` corpus,
  no peer UDP records, no `0x12d` world endpoint, and the selected-account
  setup-derived rewriters.
- This is still not a clean semantic server. The compatibility profile and
  replay fallbacks remain scaffolding; future work should shrink them by
  generating selected-account state rows from decoded fields.

## 2026-06-09 Addendum: Postmaster/Vault Demo Item Probe

Follow-up analysis of `captures/ps3/traffic/20260609-145012/d1-server.log`
looked at the Tower interaction window where the physical client opened
postmaster twice and vault once. The activity BAP connection was remote
`192.168.1.195:58226`. The three interactions map to the only three activity
selected-account inner kind `0x12` (`incident`) requests in the run:

- Context `44` at `14:52:20.375-07:00`, body length `83`, trailer
  `00000000`: postmaster #1.
- Context `56` at `14:52:24.747-07:00`, body length `57`, trailer
  `d6cccd00`: postmaster #2.
- Context `112` at `14:52:49.554-07:00`, body length `57`, trailer
  `00000000`: vault.

All three were replay-deferred; there was no immediate kind-matched selected
account response. The current interpretation is that the empty UI was satisfied
by existing selected/account resource state plus no item rows arriving, not by
an explicit empty-container response we currently understand.

Implementation work:

- Added opt-in server flag `-bap-demo-vault-gjallarhorn`.
- Added `-bap-demo-vault-gjallarhorn-incident-ordinal`, default `3`, so the
  current physical run order means postmaster, postmaster, then vault.
- Added a synthetic `0x7b` resource-row push on the configured activity
  selected-account kind-`0x12` ordinal. The row uses parent type `4`, parent key
  `0x4000000007bad13f`, child token `0x0eb6ac38`, and runtime item key
  `0x60000019d43119c4`.
- The 155-byte child body is capture-shaped from existing
  `0x0eb6ac38` inventory item rows and patches the bit-packed leading u64 so
  the child header key and body key agree.
- Added per-parent `0x7b` sequence tracking so the synthetic row uses the next
  sequence after replayed resource frames when known.

Content/manifest findings:

- Public Gjallarhorn hash `3559987652` is `0xd43119c4`.
- `tiger-pkg named_tags` did not resolve `Gjallarhorn`, `Wolfpack`, or
  `0xd43119c4`; this is expected if the value is an investment item definition
  hash rather than a Tiger package tag.
- Raw byte scans found `d43119c4`/`c41931d4` in package data, but the exact
  field inside the 155-byte item row that causes the
  client to render a specific definition is not decoded yet.

Verification:

- `go test ./internal/bap`

Important limitation: this is demo scaffolding, not a complete vault protocol.
It proves structured resource-row synthesis and gives hardware a candidate
item-row update to consume. If the UI shows a generic/incorrect item or ignores
the row, the next task is to decode schema `0x80801732` further and identify
the embedded item definition hash/reference field.

## 2026-06-09 Addendum: Vault Demo First Hardware Retry

`captures/ps3/traffic/20260609-152222/d1-server.log` confirms the opt-in demo
path did trigger during the first hardware retry with
`--demo-vault-gjallarhorn`:

- The third activity selected-account kind-`0x12` request arrived on remote
  `192.168.1.195:58222` at `15:25:03.394-07:00`, context `115`.
- The server immediately logged `bap demo vault gjallarhorn push` and sent a
  synthetic BAP `0x7b` `record-list` with `send_reason=demo-vault-gjallarhorn`.

The user reported no visible Gjallarhorn in the vault. Two concrete issues were
found and fixed before the next retry:

- The decimal/hex conversion was wrong. The public hash `3559987652` is
  `0xd43119c4`, not `0xd42b72c4`, so the synthetic runtime item key is now
  `0x60000019d43119c4`.
- The synthetic `0x7b` row was sent with BAP context `0`, duplicating earlier
  activity-connection server response contexts. `noteCapturedServerFrame` now
  advances the synthetic server-context cursor for every replayed server frame,
  not only replayed `0x7b` frames.

Verification after the fixes:

- `go test ./internal/bap -run 'TestDemoVault|TestCapturedServerFramesAdvanceSyntheticContext|TestWriteMSBUint64Bits'`
- `go test ./internal/bap`
- `go test ./...`
- `python3 -m py_compile tools/ps3_custom_server_capture.py`
- Rebuilt `.d1/bin/d1-server-current`.

## 2026-06-09 Addendum: Vault Demo Second Hardware Retry

`captures/ps3/traffic/20260609-153859/d1-server.log` confirms the second
hardware retry also triggered the opt-in path:

- The capture metadata has `demo_vault_gjallarhorn: true` and the server
  command includes `-bap-demo-vault-gjallarhorn` and
  `-bap-demo-vault-gjallarhorn-incident-ordinal 3`.
- The third activity selected-account kind-`0x12` request arrived on remote
  `192.168.1.195:58181` at `15:40:32.890-07:00`, context `110`, with vault
  trailer `00000000`.
- The server logged `bap demo vault gjallarhorn push` and sent a synthetic BAP
  `0x7b` `record-list` with `send_reason=demo-vault-gjallarhorn`,
  context `51`, runtime item key `0x60000019d43119c4`, and public definition
  hash `3559987652`.

The user still did not see Gjallarhorn in the vault UI. Re-checking older
capture `LOG` files found postmaster reward and inventory/equipment captures,
but no confirmed vault-with-item capture. Differential inspection of those
item-bearing `0x7b` captures showed the synthetic row was still attached to the
wrong resource parent:

- Real runtime item rows use parent type `4`, parent key `0x4000000007bad13f`,
  child token `0x0eb6ac38`, and runtime item keys beginning with `0x600...`.
- The selected-character companion row uses child token `0xeb4b8439` and key
  `0x200000000ef35ec8`; that key should not be used as the parent key for a
  standalone item row.

The demo item parent key was corrected to `0x4000000007bad13f`. The next
limitation is likely semantic rather than transport-level: real item-bearing
captures also update companion/container state, especially the large
`0xeb4b8439` selected-character row, so a standalone `0x0eb6ac38` child may
still be ignored by the vault UI until that index/container state is decoded or
capture-backed.

## 2026-06-09 Addendum: Vault Transfer Gold Capture 20260609-154432

The user captured a physical PS3 vault interaction in
`captures/ps3/traffic/20260609-154432`. The local `LOG` describes:

- `15:48:05`: deposit armor in the vault and view it.
- `15:48:16`: deposit gun in the vault and view it.
- Shortly after: reopen vault, pull gun, then pull armor.

The capture initially only had pcap/HTTPS/DNS material, so
`tools/ps3_decrypt_capture.py` was run against it:

```sh
python3 tools/ps3_decrypt_capture.py \
  --pcap captures/ps3/traffic/20260609-154432/traffic.pcap \
  --https-log captures/ps3/traffic/20260609-154432/https_flows.jsonl \
  --out-dir captures/ps3/traffic/20260609-154432/decrypted \
  --ps3-ip 192.168.1.195
```

That produced 686 decrypted BAP frames and no Demonware 210 frames.

New item/container transfer findings:

- Vault transfers use generated request token `0x0195`, not selected-account
  kind `0x12` directly.
- In vault contexts, the payload shape is `u16 token`, `u16 transfer_op`,
  `u64 runtime item key`, then a 7-byte tail.
- The four vault transfer requests were:
  - `9a89/60000019d42416a6/80c88000000100`: armor deposit.
  - `9a82/60000019d4579372/8e0e8000000100`: gun deposit.
  - `9a98/60000019d4579372/8e0e8000000100`: gun withdrawal.
  - `9a96/60000019d42416a6/80c88000000100`: armor withdrawal.
- `0x0195` is not vault-specific. A postmaster claim in
  `captures/ps3/traffic/20260604-192149` uses payload
  `01959495000000000000000096158000000100`, with the same p4
  `b5df2907`/`eb4b8439` response shape but a zero item-key slot. Current
  interpretation is generic item/container transfer, claim, or receive
  completion.
- No new `0x0eb6ac38` item rows were sent during these transfers. The moved
  item rows were already present in the initial inventory snapshot.
- Each deposit/withdraw response sent a p4 `0x7b` under parent
  `0x4000000007bad13f` with `b5df2907` and `eb4b8439` children, followed by a
  compact generated `0x0b` acknowledgement for token `0x0195`.
- Bit scanning found the moved item key in deposit `b5df2907` bodies and in
  withdrawal `eb4b8439` bodies. For the captured gun deposit row, the item key
  is bit-packed in the `b5df2907` body at bit offset `1059`.

Server demo update:

- The `-bap-demo-vault-gjallarhorn` scaffold now sends a composite p4
  resource update: captured weapon-deposit-style `b5df2907`, its paired
  `eb4b8439`, and a synthetic `0x0eb6ac38` item row.
- The synthetic Gjallarhorn runtime key `0x60000019d43119c4` is patched into
  the item row at bit offset `1` and into the captured weapon-deposit
  `b5df2907` body at bit offset `1059`.

This is still a capture-shaped scaffold, not a decoded vault implementation.
The important correction is that vault visibility needs container/summary rows,
not just a standalone item row.

## 2026-06-10 Addendum: Captured Weapon Vault Replay

Hardware retry `captures/ps3/traffic/20260610-002345` showed that the previous
demo scaffold triggered but still did not render a visible vault item:

- The synthetic `0x7b` fired on the activity/selected-account BAP connection,
  not the main BAP connection.
- Its p4 parent sequence fell back to `0x22`, while the current replay baseline
  had already advanced parent `4/0x4000000007bad13f` past that sequence on the
  main connection.
- The extra synthetic `0x0eb6ac38` row was speculative. In the real vault
  transfer capture, the weapon row was already present in the initial inventory
  snapshot; deposit/withdraw visibility came from the `b5df2907`/`eb4b8439`
  container deltas.

Server update:

- Kept the legacy flag name `-bap-demo-vault-gjallarhorn` for wrapper
  compatibility, but changed its behavior to replay the captured weapon deposit
  update from `captures/ps3/traffic/20260609-154432`.
- Registered the live main BAP connection in the shared `ReplayCoordinator` so
  an activity selected-account marker can send the demo update over the main
  connection with the main connection's current context and p4 sequence state.
- Added generated token `0x0195` parsing and an in-flow handler: if the client
  sends a real vault/item transfer request, the server sends the captured p4
  update followed by the matching generated `0x0b` completion shape
  `00c8 0195 18 <p4-sequence<<4>`.
- Removed the synthetic standalone Gjallarhorn item row from the demo frame.
  The current demo p4 update has exactly the captured weapon-deposit container
  children: `b5df2907` and `eb4b8439`, for runtime item key
  `0x60000019d4579372`.
- Rebuilt `.d1/bin/d1-server-current` after the code change.

Verification:

- `go test ./internal/bap -run 'TestDemoVault|TestParseVaultTransfer|TestCapturedServerFramesAdvanceSyntheticContext'`
- `go test ./internal/bap`
- `go test ./...`

This gives a real captured weapon-in-vault baseline for byte poking. The next
hardware run should check for `send_reason=demo-vault-captured-weapon-marker`
or `send_reason=demo-vault-captured-weapon-transfer` on the main BAP remote and
then inspect whether the captured weapon appears in the vault UI.

## 2026-06-10 Addendum: Hardware Vault Demo Confirmed

The user confirmed the captured-weapon vault replay now renders the gun in the
physical PS3 vault UI. The item is the captured Khvostov 7G-02, with UI values:
attack `5`, magazine `25`, rate of fire about `60`, impact `20`, range `10`,
stability `30`, and reload `50`.

The successful server path is the corrected main-connection replay:

- Activity selected-account kind `0x12`, default ordinal `3`, is only a marker.
- The server sends a main BAP p4 `0x7b` record-list with parent
  `4/0x4000000007bad13f`, current main resource sequence, and exactly the
  captured weapon-deposit children from `20260609-154432`:
  `b5df2907/0x4000000007bad13f` length `249` and
  `eb4b8439/0x200000000ef35ec8` length `238`.
- The successful payload length is `544`, payload SHA prefix
  `feb362be4e16a465`, and captured weapon runtime key
  `0x60000019d4579372`.
- The previously attempted synthetic standalone `0x0eb6ac38` Gjallarhorn row
  was removed from this demo frame.

Byte analysis of the Khvostov runtime row:

- Source row:
  `/tmp/d1-vault-real-154432/order-0153_ctx-02_p4_seq-00000062_c11_tok-0eb6ac38_key-60000019d4579372_len-00155_sha-4c48a2e1.bin`
  from `captures/ps3/traffic/20260609-154432`.
- Decoder command shape:
  `tools/decode_bap_schema_bits.py --elf-image .d1/ps3-capture/EBOOT.1.24.elf --handle 0x80801732`.
  It decodes `root.0` as the runtime item key `0x60000019d4579372`.
- The fixed fields currently decoded look like runtime state and sentinels:
  small values `1/1/0`, `root.3 = 3598` from raw `0x8e0e`, then default-ish
  values such as `-1`, `0xfd`, `0xfb`, and `0xf7`.
- The visible UI stats do not appear in any coherent byte-aligned or common
  biased form in either the 155-byte `0x0eb6ac38` row or the replayed
  `b5df2907`/`eb4b8439` deltas. Direct scans found no byte-aligned `5`, `25`,
  `60`, `20`, `10`, or `50` in the item row. The only `30`/`0x1e` match is at
  offset `0x10`, but every 155-byte item row in the same snapshot has that
  value, so it cannot be the Khvostov stability stat.

Current conclusion: the captured bytes are enough to prove and demo vault
membership, but visible weapon stats are probably static
investment/definition data referenced elsewhere, while `0x0eb6ac38` stores the
runtime item instance key and per-instance state.

### 2026-06-10 Khvostov package ID follow-up

Package inspection used the local `tiger-pkg` tooling against
`.d1/blus31181-packages` with version/platform `d1_ttk`/`ps3`.

Findings:

- `tag_meta` does not resolve public hash `0x1cba8a98` or compact raw value
  `0x00008e0e` as direct Tiger tags.
- The BAP-decoded compact value does map naturally to a real tag when treated
  as a package entry index: `0x80aa8e0e` is
  `ps3_globals_0154_0.pkg`, package `0x0154`, entry `0x0e0e`/`3598`, type
  `0x10`, subtype `0`, ref/class `0x80801a5a`, size `0x4c`.
- `unpack_refs 0x80801a5a` prints `0154/3598`, exactly matching decoded
  `root.3 = 3598` from the BAP item row.
- The extracted `0x80aa8e0e` payload is a 76-byte length-prefixed row of
  18 big-endian floats:
  `0.75, 1.5, 10, 2, 3, 0, 0, 0.5, 2, 1, 0.1, 0.75, 0.035, 0.065,
  0.75, 0.4, 2, 1`. This looks like static tuning/definition data, not a BAP
  runtime container.
- A raw package-data scan found `0x80aa8e0e` inline inside neighboring tag
  `0x80aa8de6` at offset `0x1c8`, but no direct link from the investment
  Khvostov row to `0x80aa8e0e` was found.
- The public/API Khvostov hash `481987224`/`0x1cba8a98` appears in investment
  globals:
  - `0x80a5e02f` in `ps3_investment_globals_012f_0.pkg`, ref/class
    `0x80801806`, size `0x1da`, with the hash at offset `0x20`.
  - `0x80a58051` in `ps3_investment_globals_012c_0.pkg`, ref/class
    `0x80801933`, contains an index row where `0x1cba8a98` is adjacent to
    `0x80a5e02f`.
- The likely Khvostov investment row `0x80a5e02f` has a tail block of
  key/value stat-like pairs:
  `0x0a=0`, `0x1b=15`, `0x0b=20`, `0x0c=80`, `0x0d=20`, `0x11=34`,
  `0x13=40`, `0x16=30`, `0x14=30`, `0x15=30`, `0x19=50`, `0x1a=70`.
  These align better with static weapon stat/display data than the 155-byte
  runtime item row, but the exact UI normalization remains unmapped.

Current best model: the captured BAP item row carries runtime state plus a
compact item-kind/static reference (`root.3 = 3598` -> Tiger tag `0x80aa8e0e`).
The public item definition hash identifies the investment row
`0x80a5e02f`. The missing link is how the client maps between those two
package-side definitions, or whether they are independent references consumed
by different systems.

### 2026-06-10 Item-kind mutation probe

Added a server-side replay mutation for the captured Khvostov runtime item row.
When `-bap-demo-vault-gjallarhorn` is enabled and
`-bap-demo-vault-item-kind <raw16>` is nonzero, replayed `0x7b` resource-list
payloads are parsed and the matching child
`0x0eb6ac38/0x60000019d4579372` has schema `root.3` rewritten from captured raw
`0x8e0e` to the requested value. The current wrapper default is
`--demo-vault-item-kind 0x8e0f` for the next physical PS3 probe; pass `0` to
preserve the captured Khvostov value. Server logs now include
`demo_vault_item_kind_rewritten=true` when a frame was changed.

### 2026-06-10 Coherent item-kind rewrite follow-up

The first physical probe with `--demo-vault-item-kind 0x8e0f` still rendered a
Khvostov in the vault, but the UI item was visibly corrupt and showed no normal
stats. Re-checking `captures/ps3/traffic/20260609-154432` showed that the
primary-only rewrite was incomplete:

- No match for public/API hash `0x1cba8a98`, likely investment row
  `0x80a5e02f`, or full Tiger tag `0x80aa8e0e` was found in decoded BAP,
  Demonware, or HTTPS artifacts in byte-aligned, endian-swapped, varint,
  zigzag-varint, or bit-packed forms.
- Compact raw `0x8e0e` remains the only wire-visible item-kind candidate.
- The same compact value appears in multiple p4 contexts for runtime item key
  `0x60000019d4579372`: the initial `0x0eb6ac38` item row, the large
  `eb4b8439` selected/summary row, the `b5df2907` vault-transfer delta, and the
  smaller `eb4b8439` selected/summary delta. In the container/summary rows, the
  16-bit compact value starts 17 bits before the runtime item key.

Updated the demo mutation so `-bap-demo-vault-item-kind <raw16>` now rewrites
both the primary `0x0eb6ac38/0x60000019d4579372` row field and any compact
`0x8e0e` value found 17 bits before the same runtime key in parsed `0x7b`
child bodies. Added unit tests for the primary row rewrite, the captured
`b5df2907` account/vault-transfer delta, and a synthetic non-byte-aligned item
reference. Verification: `go test ./...`.

### 2026-06-10 RPCS3 Tower replay iteration

Goal: retest Tower launch in RPCS3 now that the same server reaches Tower on
real hardware, using deterministic input flow
`tools/input_examples/select_titan_launch_tower.yml`.

Implemented a narrow replay option for the current RPCS3 pacing divergence:
`-bap-replay-activity-selected-account-release-nonstatus-06-after-polls`.
When post-`0x25` status-only replay is parked at a captured responding
selected-account `0x06` branch and the live client sends `0x0f` polls instead
of the matching `0x06`, the activity listener can release that captured
non-status `0x06` response burst after the configured number of repeated polls.
Default remains `0`, so the path is opt-in. Added regression coverage in
`TestCaptureReplaySelectedAccountPost25PollCanReleaseResponding06AfterRepeatedPolls`.

RPCS3 run:
`.d1/runlogs/rpcs3-tower-20260610-release06poll/`

Server-specific flag added for this run:
`-bap-replay-activity-selected-account-release-nonstatus-06-after-polls 1`

Results:

- RPCS3 reached Director, the input YAML selected Tower, and an activity BAP
  connection opened on the second listener.
- Activity trace grew to 208 frames / 147 selected-account events:
  `.d1/runlogs/rpcs3-tower-20260610-release06poll/decrypted_bap.jsonl`.
- This is materially past the prior strict-`0x06` run, which stalled around
  146 total frames and never produced the later activity sequence.
- The new release path fired at `07:37:05`: a live selected-account `0x0f`
  poll received the captured `0x0b`, `0x01`, `0x02` burst that had previously
  been skipped indefinitely.
- The renderer stayed black through the post-launch screenshots, then the
  client eventually displayed `weasel`.

Current blocker after this improvement: the client does not reach the gold
terminal activity tail. Gold proceeds toward selected-account
`0x15`, `0x20`, `0x19`, `0x12`, `0x25`, `0x0e`; the RPCS3 run instead keeps
sending extra `0x0f` polls and `0x06` requests, then sends selected-account
`0x10` plus keepalives before weasel. The next likely work item is to identify
whether the missing terminal tail is another poll-release boundary or a deeper
RPCS3/account identity rewrite issue in the setup-derived selected-account
state.

### 2026-06-10 RPCS3 clean one-pass Tower load

Ran a clean RPCS3 Tower launch using the hardware-working server profile and
only deterministic YAML remote-pad input. The key run artifact is:

- `.d1/runlogs/rpcs3-tower-20260610-cleanlaunch-onepass/`

Important setup details:

- server baseline: `tower-solo-gold`
- activity endpoint rewrite: `127.0.0.1:30001`
- peer UDP endpoint: `none`
- activity-state UDP endpoint: `none`
- compatibility profile behavior matched the hardware-working command line
- selected-account rewrite mode: `request-spans-zero-identity`
- input flow:
  - title advance, rerun once because the first title press fired before the
    title screen accepted input
  - content-verification wait
  - Titan select to orbit
  - calibrated Director cursor path to Tower
  - calibrated Tower Launch button path

This time the Launch button was visibly focused before Cross was pressed, so the
run is a clean protocol sample rather than another missed-input false negative.

Result:

- main BAP connection reached the activity handoff:
  `0x12 -> 0x13 -> 0x2a/0x2b cluster -> 0x10/0x11`.
- activity BAP connection opened on `127.0.0.1:30001`.
- after an additional wait, RPCS3 displayed an in-world HUD: radar/minimap,
  weapon/ammo bar, lower-left spinner, and right-side navigation marker.
- the 3D scene itself remained black, matching the earlier suspicion that
  RPCS3 may have a render/content issue even after the server-side Tower path is
  viable.

Trace summary from
`.d1/runlogs/rpcs3-tower-20260610-cleanlaunch-onepass/decrypted_bap.jsonl`:

- connection 0: 251 frames, including 5 client `0x2a`, 5 server `0x2b`, and
  final `0x10/0x11` activity wrapper handoff.
- connection 1: 466 frames before shutdown, including 206 client
  selected-account `0x8` requests, 130 server `0x9` responses, 53 keepalives,
  and 1 `0x2a/0x2b` pair.
- no activity retry connection appeared during the observed run.

This supersedes the earlier local `rpcs3-tower-20260610-zeroid-release15` and
`resource-parent-zeroid-clean` runs as the current RPCS3 baseline. Remaining
gap: determine whether the black world scene is purely an RPCS3 graphics/content
issue or a late selected-account starvation where the client is in-world but
still waiting on entity/render-ready state from repeated `0x06`/`0x0f`
selected-account traffic.

### 2026-06-10 RPCS3 Tower replay follow-up

Added replay handling for a later RPCS3 divergence where the main BAP
connection repeats a nonzero `0x10` activity-endpoint request after the
captured `0x10/0x11` handoff has already been consumed. The new path
synthesizes a `0x11` response from the live 8-byte token without advancing the
capture timeline. Regression coverage:

- `TestCaptureReplaySynthesizesRepeatedActivityEndpointWithoutAdvancingTimeline`
- `TestCaptureReplayDoesNotSynthesizeActivityEndpointBeforeCapturedEndpoint`

Focused verification passed with `go test ./internal/bap`, including the new
tests and the existing replay continuation tests.

RPCS3 run outcomes:

- `.d1/runlogs/rpcs3-tower-20260610-repeat10compat/`: the repeated nonzero
  main-connection `0x10` miss was fixed; the client got past launch but later
  ended in `baboon` after opening activity retry sessions.
- `.d1/runlogs/rpcs3-tower-20260610-activityfull/`: allowing full/burst
  activity post-`0x25` continuation was worse and regressed to `porpoise`.
- `.d1/runlogs/rpcs3-tower-20260610-statusburst/`: reached a terminal-looking
  selected-account response cluster, but sent it on a live poll rather than
  the terminal request; still ended in `baboon`, so this is not a safe path.
- `.d1/runlogs/rpcs3-tower-20260610-nozeroid/`: using plain
  `request-spans` instead of `request-spans-zero-identity` was worse for
  RPCS3. The activity stream diverged early into `0x0c/0x0d` probes and never
  reached the rich `0x06` sequence.
- `.d1/runlogs/rpcs3-tower-20260610-zeroid-release15/`: current best RPCS3
  run. With zero-identity rewriting plus activity-only nonstatus-`0x15`
  release, RPCS3 reached a black in-world view with radar/HUD visible and a
  single long activity BAP connection. The trace grew to 1106 frames, with
  connection 1 carrying 711 frames / 705 selected-account events and no
  activity retry connection. The live stream became repeated `0x06/0x0f`
  selected-account traffic with periodic high-water `0x2f` requests. The client
  did not display an error before the run was stopped.
- `.d1/runlogs/rpcs3-tower-20260610-synth2f-explicit/`: answering live
  selected-account `0x2f` directly with the existing synthetic minimal status
  was worse. The run opened multiple activity retry connections by 494 frames,
  matching the older failure shape more than the single-connection best run.

Current model: keep `request-spans-zero-identity`; do not enable synthetic
`0x2f` status for the Tower baseline. The best RPCS3 state is likely either a
successful server-side Tower load with an RPCS3 rendering/content issue, or a
late selected-account state starvation where repeated `0x06/0x0f` and `0x2f`
polling never receives the same world/render-ready state that real hardware
derives. The next useful work is to compare the long
`rpcs3-tower-20260610-zeroid-release15` steady-state selected-account loop
against the successful hardware custom-server log
`captures/ps3/traffic/20260609-145012/d1-server.log`, especially the absence
of `0x2f` high-water requests in the hardware run and the differing counts of
post-load `0x06` sensor/entity requests.

### 2026-06-10 RPCS3 zero-identity resource-key follow-up

Added a structured resource-key identity rewrite for `0x7b` record-list
payloads. The prior zero-identity rewriting handled selected-account request
spans and bit-packed resource child bodies, but left some parsed
`ResourceParent.Key` / `ResourceChild.Key` values carrying the captured PS3
identity suffix, e.g. `0x4000000007bad13f`. The new rewrite patches byte-aligned
6-byte identity suffixes inside those parsed keys before reserializing the
record-list. Regression coverage:

- `TestServerResourceZeroIdentityRewritesStructuredKeys`
- existing selected-account and bit-packed row rewrite tests

Focused verification passed with:

```sh
go test ./internal/bap -run 'TestServerResourceZeroIdentityRewrites|TestServerSelectedAccount.*Identity'
go test ./internal/bap
```

RPCS3 run:

- local run directory:
  `.d1/runlogs/rpcs3-tower-20260610-resource-parent-zeroid-clean/`
- replay baseline:
  `tower-solo-gold`
- selected-account rewrite mode:
  `request-spans-zero-identity`
- activity endpoints:
  BAP activity endpoint rewritten to `127.0.0.1:30001`, peer UDP endpoint
  `none`, activity-state UDP endpoint `none`

Operational notes:

- RPCS3 startup was initially blocked by stale generated runtime state:
  `$TMPDIR/rpcs3.sock` and `~/Library/Caches/rpcs3/RPCS3.buf`. Removing those
  allowed the custom build to start cleanly again.
- The custom build spent about a minute preloading cached shaders before the
  title screen accepted input. Input scripts should wait for the title or an
  equivalent screen sample before sending the title-cross step.
- The standard YAML input scripts were used for title advance and
  character-select-to-Tower launch.

Result:

- RPCS3 reached Director, the YAML selected Tower, and the activity BAP
  connection opened.
- Trace summary from
  `.d1/runlogs/rpcs3-tower-20260610-resource-parent-zeroid-clean/decrypted_bap.jsonl`:
  586 total BAP frames, with conn1 carrying 224 frames / 160 selected-account
  events. Conn2, conn3, and conn4 then appeared as retry/reconnect activity
  sessions.
- Visual state after launch was a black in-world/loading view with HUD/radar
  elements and spinner visible, not a clean Tower render. This is still
  consistent with the earlier suspicion that RPCS3 may have a rendering/content
  issue after the server-side Tower path becomes viable.

Important remaining gap:

- The structured resource-key rewrite only fired for one record-list in this
  run. Several later main-connection `0x7b` payloads still logged parent-key
  heads containing `0000000007bad13f` and
  `resource_identity_rewritten=false`. These may be emitted before the replay
  has learned the live RPCS3 account identity, or they may need a capture-derived
  fallback identity source instead of relying on the selected-account setup
  request. This is the next concrete place to inspect if RPCS3 continues to
  diverge from successful hardware behavior.

### 2026-06-10 RPCS3 live-0x06 deferred branch follow-up

Refined the activity selected-account non-status `0x06` release behavior. The
earlier diagnostic option could release a captured non-status `0x06` response
burst to a live `0x0f` poll after the poll threshold. That progressed past one
stall but is semantically wrong: the captured branch is a response to a
selected-account `0x06` request, not to the poll. The updated behavior now lets
the poll threshold arm the deferred branch, then releases it only when a
compatible live `0x06` request arrives.

Regression coverage:

- `TestCaptureReplaySelectedAccountPost25PollArmsResponding06ForLive06`

Verification:

```sh
go test ./internal/bap
go test ./...
```

RPCS3 run artifact:

- `.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/`

Important setup details for this run:

- boot ELF:
  `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- local HTTPS port: `127.0.0.1:8443`
- TLS cert/key:
  `.d1/certs/capture-local/signon-wildcard.crt` and
  `.d1/certs/capture-local/signon-wildcard.key`
- input flow:
  `tools/input_examples/select_titan_launch_tower.yml`

Operational note: the clean `EBOOT.BIN` still rejects the local cert, and
`EBOOT.1.24.localbootstrap8443.elf` got through TLS but hit `nightingale`
during configuration/manifest startup. For this RPCS3 replay path, use the
`signon8443.signedmanifest` ELF plus the capture-local wildcard cert/key above.

Result:

- The deterministic YAML flow completed title, character select, Director,
  Tower select, and Launch.
- Main BAP reached the activity handoff. The server sent `0x11`
  `application-wrapper` to `127.0.0.1:30001` at `15:28:37`.
- The activity BAP connection opened on `127.0.0.1:30001` at `15:28:38`.
- The new deferred-`0x06` logic fired as intended:
  - armed at captured event index `118` after one live `0x0f` poll;
  - released the captured non-status `0x06` branch to a compatible live `0x06`
    request at event index `121`.
- The trace summary for
  `.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl`
  showed 286 frames total: connection 0 had 101 frames, and connection 1 had
  185 frames / 135 selected-account events.
- Screenshot
  `.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/004-after-flow.png`
  showed the same black in-world view with radar/minimap, weapon HUD, spinner,
  and navigation marker.

This run satisfies the "activity/second connection opened" success criterion
for the RPCS3 automation task, but it does not supersede
`.d1/runlogs/rpcs3-tower-20260610-cleanlaunch-onepass/` as the best stability
baseline. After the first activity connection, the client opened additional
selected-account retry sessions. Treat the live-`0x06` gating as a correctness
fix for a specific replay boundary, not as proof that the remaining black-HUD
RPCS3 behavior is solved.

### 2026-06-10 RPCS3 combined 0x15/0x06 activity gating

Goal: keep iterating against RPCS3 now that the same server profile reaches
Tower on real hardware, with attention on RPCS3-specific account/identity
rewrites and selected-account pacing. All runs used the deterministic input
flow `tools/input_examples/select_titan_launch_tower.yml` and the local
`signon8443.signedmanifest` ELF/cert setup described above.

Code note:

- Extended structured `0x7b` resource-key identity rewriting so it is active
  for both `request-spans-zero-identity` and
  `request-spans-zero-setup-identity`.
- Extended `TestServerResourceZeroIdentityRewritesStructuredKeys` to cover both
  modes.

Verification:

```sh
go test ./internal/bap -run 'TestServerResourceZeroIdentityRewritesStructuredKeys|TestServerResourceZeroIdentityRewritesCapturedResourceRows|TestServerResourceZeroIdentityRewritesIdentityLookupResponse|TestServerSelectedAccount.*Identity'
go test ./internal/bap
```

Control run:

- `.d1/runlogs/rpcs3-tower-20260610-zero-identity-confirm/`
- Used `-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls 1`
  but not the deferred live-`0x06` release.
- Regressed to a short activity stream and a plain black screen. The last
  useful divergence was a live selected-account `0x06` request whose captured
  response branch stayed deferred, matching the earlier standalone `0x06`
  pacing problem.

Bad branch confirmed:

- `.d1/runlogs/rpcs3-tower-20260610-zeroid-release15-after-confirm/`
- Used `-bap-replay-activity-selected-account-release-nonstatus-15-after-polls 1`.
- This is not safe for Tower replay. The server released the captured large
  selected-account `0x15` response to a live `0x0f` poll, not to the later live
  `0x15` request. The trace then stayed short
  (`187` frames total, activity connection `86` frames / `59`
  selected-account events) and the screenshot ended at `porpoise`.

Best combined RPCS3 run:

- `.d1/runlogs/rpcs3-tower-20260610-15tolive-plus06/`
- Relevant flags:
  - `-bap-replay-capture tower-solo-gold`
  - `-bap-replay-activity-endpoint 127.0.0.1:30001`
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-activity-state-udp-endpoint none`
  - `-bap-replay-suppress-launch-skipped-promotion`
  - `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state`
  - `-bap-replay-preserve-pre-activity-launch-records`
  - `-bap-replay-selected-account-probe-mode defer`
  - `-bap-replay-selected-account-promote-post-probe-25`
  - `-bap-replay-selected-account-promote-post-probe-15`
  - `-bap-replay-selected-account-allow-post-2f-poll-continuation`
  - `-bap-replay-selected-account-allow-post-25-poll-continuation`
  - `-bap-replay-selected-account-post-25-poll-status-only`
  - `-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls 1`
  - `-bap-replay-activity-selected-account-release-nonstatus-06-after-polls 1`
  - `-bap-replay-selected-account-strict-06-response-burst-match`
  - `-bap-replay-activity-selected-account-strict-06-response-burst-match`
  - `-bap-replay-selected-account-rewrite request-spans-zero-identity`

Result:

- The YAML flow selected Titan, opened Director, selected Tower, and launched.
- At the final scripted checkpoint, screenshot
  `.d1/runlogs/rpcs3-tower-20260610-15tolive-plus06/flow/046-screenshot.png`
  showed the black in-world view with HUD/radar/ammo/spinner/navigation marker.
- Activity trace initially reached `324` total frames:
  connection `0` had `103` frames, connection `1` had `221` frames and `161`
  selected-account events.
- The important selected-account sequence was branch-correct:
  - live `0x15` with declared body length `22` received the captured large
    `0x15` response;
  - subsequent live `0x06` requests received the captured `0x06` burst;
  - the large `0x15` response was not sent to a live `0x0f` poll.
- After roughly another minute the client opened retry activity sessions and
  displayed `baboon`. The later trace had connection `1` at `228` frames /
  `164` selected-account events plus new retry connections `2`, `3`, and `4`.

Current interpretation:

- The earlier account-id rewrite suspicion is still worth tracking, but the
  immediate reproducible RPCS3 launch divergence was selected-account response
  release timing, not a missing top-level PSN identity rewrite.
- The best RPCS3 state is again the same black in-world HUD state seen in
  earlier good runs. This is probably past the initial Tower-load gate, but it
  is not a stable session because the activity stream eventually starves or
  reaches a retry condition and the client shows `baboon`.
- Next useful analysis is not more blind trial count. Diff
  `.d1/runlogs/rpcs3-tower-20260610-15tolive-plus06/decrypted_bap.jsonl`
  against `.d1/runlogs/rpcs3-tower-20260610-cleanlaunch-onepass/decrypted_bap.jsonl`
  and the hardware success log around the end of activity connection `1`, just
  before the extra activity `0x10/0x11` handoff and retry selected-account
  sessions appear. The target is the late in-world `0x06`/`0x0f`/`0x2f` state
  loop, not the initial Director/Tower-launch input path.

### 2026-06-10 RPCS3 late 0x06 fallback and identity-mode check

Goal: continue RPCS3 Tower-load iteration using the known-good hardware server
profile, with the working theory that RPCS3's zero PSN/account-like identity
fields might be driving a replay state mismatch.

Code change:

- Added a narrow late selected-account `0x06` fallback in
  `internal/bap/replay.go`.
- When the activity stream is already past the promoted `0x25` branch, has
  answered the large `0x15` continuation, is in post-`0x25` status-only mode,
  and sees a small live `0x06` request with no compatible future captured
  request, the replay now answers with a minimal selected-account status instead
  of letting the request go unanswered.
- Added tests:
  - `TestCaptureReplaySelectedAccountLatePost25Small06UsesMinimalStatus`
  - `TestCaptureReplaySelectedAccountLatePost25Small06DefersToCompatibleFutureCapture`
  - `TestCaptureReplaySelectedAccountLatePost25Small06WaitsForLarge15Response`

Verification:

```sh
go test ./internal/bap
```

Best run from this pass:

- `.d1/runlogs/rpcs3-tower-20260611-late06-rerun13/`
- Used the same Tower profile as the prior best run plus
  `-bap-replay-activity-selected-account-post-25-poll-burst-continuation`.
- Deterministic input flow
  `tools/input_examples/select_titan_launch_tower.yml` completed successfully.
- Final screenshot
  `.d1/runlogs/rpcs3-tower-20260611-late06-rerun13/current.png` still showed a
  black loading screen with the lower-right spinner, so visual Tower render was
  not confirmed in RPCS3.
- Protocol-wise this was the strongest RPCS3 result so far:
  - trace length reached `499` BAP frames before shutdown;
  - activity connection `1` reached `237` frames and `177` selected-account
    events;
  - three later selected-account/liveness-style retry connections opened
    (`conn2`, `conn3`, `conn4`);
  - the new late-`0x06` fallback fired repeatedly instead of leaving those
    requests unanswered.
- This satisfies the "activity on the second connection" completion criterion,
  but it still appears to settle into an unresolved selected-account poll/status
  loop rather than a stable rendered Tower session.

Differential findings:

- Gold solo captures all carry nonzero selected-account setup identity material
  in the first activity `0x03` body, including
  `00248d7586d40000` at setup body offset `0x10`.
- RPCS3 sends zeros in that same span:
  `0000000000000000`.
- With the normal working mode
  `-bap-replay-selected-account-rewrite request-spans-zero-identity`, those
  zero identity fields are reflected into early selected-account responses, and
  the run gets relatively far.
- A diagnostic rerun with
  `request-spans-zero-identity-preserve-setup-identity` tried preserving the
  captured PS3 setup identity instead of zeroing it.

Negative diagnostic run:

- `.d1/runlogs/rpcs3-tower-20260611-preserve-identity-rerun14/`
- Final screenshot
  `.d1/runlogs/rpcs3-tower-20260611-preserve-identity-rerun14/current.png`
  showed `baboon` at the Director overlay.
- Trace length was only `225` frames. Activity connection `1` reached `120`
  frames and `55` selected-account events.
- The selected-account request sequence regressed into the local probe branch:
  `03 11 25 0c 0d 15 25 ...`.
- Conclusion: blindly preserving captured PS3 setup identity is worse for
  RPCS3. The zero-identity profile remains the best current RPCS3 profile.

Current interpretation:

- RPCS3 really does present zero-filled identity/account-like data where the
  hardware PS3 has stable nonzero values, but the client appears to expect the
  server to stay consistent with that zero identity rather than echoing the
  captured PS3 identity back.
- The remaining RPCS3-only failure is now later than the initial activity
  connection gate: after the first full activity selected-account stream, the
  client opens retry selected-account sessions and loops on `0x0f`/small `0x06`
  status traffic before the visual state resolves.
- Next useful work is to compare rerun13's activity tail against the real
  hardware success trace and identify why the client starts additional
  selected-account sessions instead of proceeding or staying in-world.

### 2026-06-11 RPCS3 preserved non-status 0x15 poll status run

Goal: resume RPCS3 Tower-load iteration after the physical PS3 successfully
loaded Tower, with attention on the suspected RPCS3 zero-identity/account
divergence and the late selected-account poll loop.

Run artifact:

- `.d1/runlogs/rpcs3-tower-20260611-preserved15-status/`

Server profile:

- `-bap-replay-capture tower-solo-gold`
- `-bap-replay-activity-endpoint 127.0.0.1:30001`
- `-bap-replay-peer-udp-endpoint none`
- `-bap-replay-activity-state-udp-endpoint none`
- `-bap-replay-suppress-launch-skipped-promotion`
- `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state`
- `-bap-replay-preserve-pre-activity-launch-records`
- `-bap-replay-selected-account-probe-mode defer`
- `-bap-replay-selected-account-promote-post-probe-25`
- `-bap-replay-selected-account-promote-post-probe-15`
- `-bap-replay-selected-account-allow-post-2f-poll-continuation`
- `-bap-replay-selected-account-allow-post-25-poll-continuation`
- `-bap-replay-selected-account-post-25-poll-status-only`
- `-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls 1`
- `-bap-replay-activity-selected-account-release-nonstatus-06-after-polls 1`
- `-bap-replay-activity-selected-account-status-on-preserved-nonstatus-15-polls`
- `-bap-replay-selected-account-strict-06-response-burst-match`
- `-bap-replay-activity-selected-account-strict-06-response-burst-match`
- `-bap-replay-selected-account-rewrite request-spans-zero-identity`

Automation:

- Booted
  `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
  with the custom RPCS3 build.
- Drove the whole flow with
  `tools/input_examples/select_titan_launch_tower.yml`.
- Added a temporary remote-pad probe script under the run directory:
  `hud_probe.d1script`, which sent left-stick forward for 2s and right-stick
  turn for 1s.

Result:

- The YAML flow completed successfully.
- Final flow screenshot
  `.d1/runlogs/rpcs3-tower-20260611-preserved15-status/flow/046-screenshot.png`
  showed the black in-world HUD/radar/ammo/spinner/navigation-marker state.
- After an additional idle window and the scripted movement probe, screenshot
  `.d1/screenshots/rpcs3-20260610-202942.png` showed the radar/nav-marker
  layout had changed. That means RPCS3 was accepting in-world remote-pad input
  even though the 3D scene was black.
- The activity connection stayed alive for several minutes with no immediate
  retry activity connection:

```sh
uv run tools/diff_bap_traces.py summary \
  .d1/runlogs/rpcs3-tower-20260611-preserved15-status/decrypted_bap.jsonl
```

Final trace summary after shutdown:

- total frames: `1091`
- main connection `0`: `107` frames
- activity connection `1`: `984` frames, `702` selected-account events
- selected-account client stream had many live `0x0f` polls and small live
  `0x06` requests, but stayed on the same activity connection.

Differential notes:

- Comparing against the correct current `tower-solo-gold` alias
  (`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`) shows
  the expected RPCS3 zero-identity setup bytes:
  hardware has `00248d7586d40000` at selected-account setup body offset
  `0x10`; RPCS3 has `0000000000000000`.
- The setup-derived rewrite path keeps responses consistent with those RPCS3
  zero bytes. Prior `request-spans-zero-identity-preserve-setup-identity`
  testing regressed, so the zero-identity profile remains correct.
- The key new mitigation is not account-id rewriting. It is answering late
  live `0x0f` polls parked at a preserved captured non-status `0x15` branch
  with minimal generated `0x05` status frames. The previous current-pass run
  without this flag starved at that branch until disconnect.
- This does not make RPCS3 render the Tower world; it makes the protocol state
  look far more like a successful server-side Tower entry with an RPCS3
  rendering/content-output problem.

Current interpretation:

- For RPCS3, treat `.d1/runlogs/rpcs3-tower-20260611-preserved15-status/` as
  the new best baseline.
- Future protocol work should still replace selected-account replay fallbacks
  with generated state rows, but the immediate RPCS3 Tower-load blocker is no
  longer the initial activity handshake or a hard PSN account-id mismatch.
- If the goal is visual fidelity in RPCS3, investigate RSX/content rendering
  next while preserving this server profile.

### 2026-06-11 RPCS3 Write Color Buffers rendering probe

Goal: continue the overnight RPCS3 Tower-load work after confirming that the
server profile works on physical PS3, using deterministic input scripts only.

Config change:

- Backed up RPCS3 global config to
  `.d1/runlogs/rpcs3-config-before-wcb-20260611.yml`.
- Set `Video: Write Color Buffers = true` in
  `~/Library/Application Support/rpcs3/config.yml`.

Initial diagnostic run:

- Artifact: `.d1/runlogs/rpcs3-tower-20260611-wcb/`
- The standard `tools/input_examples/select_titan_launch_tower.yml` timed out
  at the orbit `SET DESTINATION` image gate because the old reference expected
  the previous black-screen rendering.
- A resume-from-orbit YAML did select Tower and press Launch, but this was
  after a long idle/stale main-connection period. The client sent a late
  `0xab` on the main BAP connection, the server deferred it, and the client
  disconnected before opening the activity BAP connection.
- Treat this as a stale-run artifact, not as a protocol verdict.

Clean WCB run:

- Artifact: `.d1/runlogs/rpcs3-tower-20260611-wcb-clean/`
- Temporary WCB-aware input script:
  `.d1/runlogs/rpcs3-tower-20260611-wcb/select_titan_launch_tower_wcb.yml`
- After the run, `tools/rpcs3ctl.py flow` was extended so `wait_image` can take
  an `images:` list and select the best similarity match. The canonical
  `tools/input_examples/select_titan_launch_tower.yml` now uses both the old
  black-screen orbit reference and the WCB-rendered orbit reference, with
  threshold `0.84`.
- Server profile matched
  `.d1/runlogs/rpcs3-tower-20260611-preserved15-status/`, including
  `request-spans-zero-identity`,
  `-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls 1`,
  `-bap-replay-activity-selected-account-release-nonstatus-06-after-polls 1`,
  and
  `-bap-replay-activity-selected-account-status-on-preserved-nonstatus-15-polls`.
- The updated image gate passed at orbit with similarity `0.861553` against the
  WCB-rendered `SET DESTINATION` prompt.
- The main BAP connection followed the expected Tower handoff path, including
  the `0x12 -> 0x13`, `0x2a/0x2b`, and `0x10/0x11` sequence.
- The activity BAP connection opened on the second listener and processed
  selected-account traffic.

Trace summary:

- `.d1/runlogs/rpcs3-tower-20260611-wcb-clean/decrypted_bap.jsonl`
- main connection `0`: `171` frames
- activity connection `1`: `166` frames
- activity selected-account requests/responses: `97` client `0x08` frames and
  `63` server `0x09` frames
- The activity connection closed around the end of the 45s observation window,
  so this run is not as stable as
  `.d1/runlogs/rpcs3-tower-20260611-preserved15-status/`.

Visual results:

- `flow/042-screenshot.png`: first ship fly-off rendered.
- `flow/044-screenshot.png`: second fly-in rendered but with black/geometry
  corruption.
- `flow/046-screenshot.png`: Tower in-world state reached with radar/HUD/level
  visible, but framebuffer/geometry output was severely corrupted
  (overbright white and partial scene geometry).

Current interpretation:

- WCB moves RPCS3 from "protocol likely in Tower but black 3D output" to
  "visibly in an in-world Tower state, but badly rendered."
- For protocol stability, keep using
  `.d1/runlogs/rpcs3-tower-20260611-preserved15-status/` as the best baseline.
- For renderer/visual work, keep WCB enabled and investigate RSX/rendering
  settings or emulator patches using `.d1/runlogs/rpcs3-tower-20260611-wcb-clean/`
  as the visual evidence run.

### 2026-06-11 RPCS3 Tower confirmed with WCB plus clean Destiny cache

Follow-up after the WCB-clean run:

- Checked `patches/rpcs3/d1-rsx-invalid-fragment-shader-tolerance.patch`
  against `.d1/rpcs3-src`; the patch hunks are already applied in the local
  source tree.
- The local RPCS3 config had `Write Color Buffers: true`, `Read Color Buffers:
  false`, `Read Depth Buffer: false`, and `Write Depth Buffer: false`.
- Tried changing `SPU Decoder` to `Recompiler (ASMJIT)` because the public
  RPCS3 Destiny settings recommend it, but this custom macOS build aborts with
  `Unsupported spu decoder 'Recompiler (ASMJIT)'`. Restored the prior
  `Interpreter (dynamic)` setting from
  `.d1/runlogs/rpcs3-tower-20260611-spu-asmjit/config-before.yml`.

Confirmed run:

- Artifact: `.d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/`
- Before launching, moved the existing RPCS3 Destiny cache directory
  `~/Library/Application Support/rpcs3/dev_hdd1/caches/NPUB31202_NPUB31202` to
  `.d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/cache-backup-NPUB31202_NPUB31202`.
  The first boot then spent about 90 seconds CPU-bound rebuilding cache before
  PINE reported `running`.
- Used the same hardware-working server profile as the prior WCB run:
  `tower-solo-gold`, activity endpoint `127.0.0.1:30001`, no peer/activity UDP
  endpoint, `request-spans-zero-identity`, strict activity `0x06` matching, and
  the post-`0x15`/post-`0x06` activity selected-account continuation flags.
- Drove the client only with the canonical deterministic YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/flow`.
- The flow selected the Titan, opened the Director, selected Tower, pressed
  Launch, and opened the activity BAP connection.
- At user confirmation time, trace
  `.d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/decrypted_bap.jsonl` had
  `517` plaintext BAP frames and PINE still reported the game running.
- Saved confirmation screenshot:
  `.d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/tower-confirmed-live.png`.

Result:

- The user confirmed RPCS3 was in the Tower.
- Graphics are still badly corrupted, but this is now a separate RPCS3
  RSX/rendering fidelity problem. The Tower-entry protocol path works in RPCS3
  with the current server profile.
- For future RPCS3 protocol work, keep this run as the Tower-entry milestone
  and avoid more broad replay-splicing changes unless a new trace shows a
  protocol-side regression.

Diff audit, excluding the temporary vault/Gjallarhorn demo scaffold:

- Replay identity handling had to become RPCS3-aware. The working profile uses
  `request-spans-zero-identity`, which reflects the live RPCS3 zero identity
  fields from the selected-account setup request instead of replaying the PS3
  account identity. This includes narrowed setup-derived rewrite spans,
  bit-level identity replacement, resource-key/root-key rewriting for `0x7b`
  rows, and identity lookup/resource payload handling for the zero-identity
  case.
- The main/activity coordination had to track when the activity replay has
  started so root resource-key rewriting can be applied to the launch main
  connection only after the activity side is actually active.
- Selected-account continuation handling had to become stricter around `0x06`.
  The successful profile requires strict `0x06` response-burst matching and the
  `release-nonstatus-06-after-polls 1` behavior: preserve captured non-status
  `0x06` branches while the live client is polling with `0x0f`, then release
  that branch only to a compatible live `0x06` request.
- Late selected-account polling needed a generated status escape hatch. The
  `status-on-preserved-nonstatus-15-polls` option answers live `0x0f` polls
  parked at a preserved non-status `0x15` branch with minimal generated `0x05`
  status frames, without consuming the preserved captured branch. This was the
  change that kept the RPCS3 activity connection alive instead of starving into
  retry/disconnect behavior.
- Repeated activity endpoint requests needed a synthetic response path. After
  the captured `0x10/0x11` activity endpoint handoff has already been consumed,
  a later compatible live `0x10` can receive a synthetic `0x11` response without
  advancing the replay timeline.
- The plaintext BAP trace writer was added as diagnostic infrastructure
  (`-bap-trace-jsonl`). It was active in the final run and produced
  `.d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/decrypted_bap.jsonl`; it is
  not itself protocol behavior, but it made the final run auditable.
- RPCS3 input automation had to accept two visual baselines. With Write Color
  Buffers enabled, the orbit/Director prompt rendered differently enough that
  the old image gate timed out. `tools/rpcs3ctl.py flow` now supports
  `wait_image.images`, and the canonical Tower YAML accepts both the older
  black-screen prompt and the WCB-rendered prompt.
- Local emulator state mattered. The final confirmed run used WCB enabled and a
  cold rebuild of `NPUB31202_NPUB31202` under RPCS3's `dev_hdd1/caches`.
  Trying SPU ASMJIT was not part of the fix on this Mac/custom build; it
  aborted with `Unsupported spu decoder 'Recompiler (ASMJIT)'`, so the config
  was restored to `SPU Decoder: Interpreter (dynamic)`.
- The local custom RPCS3 source already had the
  `d1-rsx-invalid-fragment-shader-tolerance` patch applied. That patch is part
  of the emulator-side environment for these Tower runs because it lets invalid
  Destiny fragment-program paths fail soft instead of hard-pausing RPCS3.

### 2026-06-11 Selected-character inventory item-kind probe

Goal: prove that the selected-character `0x7b` inventory response can be
mutated to control actual weapon identity, not just plug/socket state, and then
revisit the mapping between public item hashes and compact item-kind IDs.

Code changes:

- Added direct `d1-server` flags:
  - `-bap-demo-character-item-target-key`
  - `-bap-demo-character-item-source-kind`
  - `-bap-demo-character-item-kind`
  - `-bap-demo-character-item-rewrite-mode`
- Refactored the vault item-kind rewrite into a generic resource-list item-kind
  rewriter. It can rewrite the runtime `0x0eb6ac38/<item-key>` row field and
  any bit-packed summary/container references where the 16-bit kind appears 17
  bits before the same 64-bit runtime item key.
- Added rewrite modes: `coherent`, `runtime-only`, and `references-only`.
- Added `tools/input_examples/select_titan_inventory_primary.yml` to boot to
  Titan character selection, open the Director, press Start, and capture the
  character inventory screen.

Capture/schema evidence:

- Source capture:
  `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`.
- Selected-character request: client generated `0x0a` token `0x01f8`, selected
  character key `0x200000000ef35ec8`.
- Selected-character inventory response: server `0x7b` context `2`, parent
  type `4`, parent key `0x4000000007bad13f`, sequence `0x62`, 22 children.
- Khvostov backpack runtime row:
  `0x0eb6ac38/0x60000019d4579372`, compact kind `0x8e0e`.
- Equipped/visible primary runtime row:
  `0x0eb6ac38/0x60000019d4484597`, compact kind `0x8e17`.
- In the selected-character `0xeb4b8439/0x200000000ef35ec8` body:
  - Khvostov key starts at bit `0x433e`, kind at bit `0x432d`.
  - Equipped primary key starts at bit `0x43f3`, kind at bit `0x43e2`.

RPCS3 proof runs:

- Baseline no-rewrite run:
  `.d1/runlogs/item-kind-probes/rpcs3-baseline-hoverproof`.
  Manual inventory screenshot `manual-after-downleft.png` showed the original
  equipped primary as `MARSHAL-A`, Auto Rifle, 12 Attack, Magazine 22, with a
  full normal item card.
- Backpack Khvostov rewrite run:
  `.d1/runlogs/item-kind-probes/rpcs3-kind8e17-coherent-v3`.
  Rewrote `0x60000019d4579372` from `0x8e0e` to `0x8e17` coherently. Inventory
  screenshot still showed the same equipped primary icon, confirming this key
  is not the visible/equipped slot.
- Equipped primary rewrite run:
  `.d1/runlogs/item-kind-probes/rpcs3-equipped-8e17-to-8e0e-hoverproof`.
  Rewrote `0x60000019d4484597` from `0x8e17` to `0x8e0e` coherently. Manual
  inventory screenshot `manual-after-stick2-primary-hover.png` changed the
  equipped primary from `MARSHAL-A` to `KHVOSTOV 7G-02`, Auto Rifle, 12 Attack,
  Magazine 25, with a full normal item card. This is the strongest current
  proof that the compact kind field controls actual item identity when runtime
  rows and selected-character references are kept coherent, rather than only
  changing plug/socket state or corrupting an existing item.

Package ID follow-up:

- Extracted and inspected candidate tags under
  `.d1/runlogs/item-kind-probes/pkg-extract` using the local `tiger-pkg` Docker
  path with `d1_ttk`/`ps3`.
- Public/API Khvostov hash `0x1cba8a98` maps through index row `0x80a58051`:
  entries are shaped as `public_hash, zero, investment_tag`, and the index has
  `0x1cba8a98, 0, 0x80a5e02f` at offsets `0x9434..0x943f`.
- Investment tag `0x80a5e02f`
  (`ps3_investment_globals_012f_0.pkg`, `0x012f/0x002f`) contains the same
  public hash at offset `0x20` plus the previously observed stat-like tail.
- Wire compact kind `0x8e0e` maps directly to globals tag `0x80aa8e0e`
  (`ps3_globals_0154_0.pkg`, `0x0154/0x0e0e`) by package/entry expansion. The
  row has class/ref `0x80801a5a` and size `0x4c`.
- A full-tag package payload scan found:
  - `0x80a5e02f` in the expected index row `0x80a58051`.
  - `0x80aa8e0e` in neighboring globals row `0x80aa8de6` at offset `0x1c8`.
  - only incidental little-endian byte patterns in geometry/asset blobs.
- Current conclusion: public hash/name-to-investment-tag is understood, and
  compact-kind-to-globals-tag is understood. The direct bridge from investment
  tag `0x80a5e02f` to compact kind/tag `0x8e0e`/`0x80aa8e0e` is still not a
  simple package-reference lookup. For arbitrary item synthesis, either reverse
  the client/package resolver that connects those IDs or build an empirical
  compact-kind catalog from captured inventory rows.

Additional follow-up:

- Added pass-through flags to `tools/ps3_custom_server_capture.py` so hardware
  runs can use the same selected-character item rewrite without raw
  `--server-arg` entries:
  - `--demo-character-item-target-key`
  - `--demo-character-item-source-kind`
  - `--demo-character-item-kind`
  - `--demo-character-item-rewrite-mode`
- Parsed all tracked decrypted BAP captures for `0x0eb6ac38` runtime item rows.
  Current durable captures contain 23 distinct compact values. Nontrivial rows
  consistently expand to `0x80aa0000 | compact_kind` in
  `ps3_globals_0154_0.pkg`.
- Direct package metadata examples:
  - `0x8e0e` -> `0x80aa8e0e`, ref/class `0x80801a5a`, type `0x10`, size
    `0x4c`.
  - `0x8e17` -> `0x80aa8e17`, ref/class `0x808005f7`, type `0x10`, size
    `0x374`.
- `0x80aa8e0e` and `0x80aa8e17` both have zero package-level
  `refs-to-tag` hits. The extracted `0x80aa8e17` payload does not embed
  `0x1cba8a98`, `0x80a5e02f`, `0x80aa8e0e`, or `0x80aa8e17`.
- The captured content manifest under `captures/ps3/content/` is package
  registration data, not an item-definition database, so it does not provide a
  public API hash/name to compact-kind bridge.

Follow-up on 2026-06-11:

- Tightened `tools/input_examples/select_titan_inventory_primary.yml` so that
  it waits for the bottom-right orbit menu prompt before pressing Start, then
  uses deterministic dpad/stick inputs to move from the character screen to the
  primary-weapon slot and save review screenshots. The earlier version could
  falsely match a black loading frame and press Start too early.
- Rebuilt `.d1/bin/d1-server-current` and attempted fresh RPCS3 proof runs with
  the equipped-primary rewrite:
  `0x60000019d4484597 0x8e17 -> 0x8e0e`.
- The first run used unprivileged `127.0.0.1:8080/8443`; RPCS3 DNS/connect logs
  showed the client connecting to `127.0.0.1:443`, so SignOn never reached that
  server.
- Retried on privileged `127.0.0.1:80/443` with the default ephemeral server
  cert, `.d1/certs/d1-local.crt`, and
  `.d1/certs/capture-local/signon-wildcard.crt`. In each case the server saw
  TLS accepts followed by `remote error: tls: unknown certificate`. The
  installed RPCS3 EBOOT in this workspace therefore was not the same trusted-CA
  setup used by the earlier successful inventory screenshots. Do not treat
  these failed runs as item-rewrite regressions.
- Confirmed the raw base package set is under
  `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/packages`
  while update packages are under `USRDIR/a0000001/packages`. The base package
  set is the one that matches the earlier Khvostov ID mapping rows.
- Extracted base rows with `tiger-pkg` Docker and `--features ignore_caches`:
  `80a58051`, `80a58060`, `80a5e02f`, `80aa8e0e`, `80aa8e17`, and
  `80aa8de6`.
- Programmatic base-row checks:
  - `0x80a58051` has `(public_hash, zero, investment_tag)` tuples starting at
    `0x20`; Khvostov tuple at `0x9434` is
    `1cba8a98 00000000 80a5e02f`.
  - `0x80a58060` has public hash `0x1cba8a98` at offset `0x2a60`, list index
    `0x0a90`.
  - `0x80a5e02f` has public hash `0x1cba8a98` at offset `0x20` and packed list
    index `0a901600` at offset `0x9c`; it does not embed `0x8e0e`,
    `0x80aa8e0e`, or `0x80aa8de6`.
  - `0x80aa8de6` embeds full compact tag `0x80aa8e0e` at offset `0x1c8`.
- Targeted base-package scan over packages `0x012c`, `0x012f`, and `0x0154`
  for `1cba8a98`, `0a901600`, `80a5e02f`, and `80aa8e0e` found only the
  expected public-hash/index/investment hits and the expected neighboring
  globals-row hit. This reinforces that the public hash/investment ID to
  compact kind bridge is not a simple full-tag reference.

Verification:

- `go test ./internal/bap`
- `go test ./...`
- `python3 -m py_compile tools/ps3_custom_server_capture.py tools/rpcs3ctl.py`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_inventory_primary.yml --dry-run`

Follow-up on 2026-06-11:

- Added `tools/item_kind_catalog.py`, an empirical catalog generator for BAP
  `0x0eb6ac38` runtime item rows. It parses tracked decrypted `0x7b` captures,
  extracts the `root.3` compact item-kind field at bit `217`, and reports the
  expanded globals tag as `0x80aa0000 | compact_kind`.
- Current catalog over `captures/ps3/traffic` finds 23 distinct compact values.
  `0x0001` is a sentinel with no `0x80aa0001` package tag. Every other observed
  value has package metadata in `ps3_globals_0154_0.pkg`.
- Known UI/package-backed rows in the catalog:
  - `0x8e0e` -> `0x80aa8e0e` -> `KHVOSTOV 7G-02`, public hash
    `0x1cba8a98`, investment tag `0x80a5e02f`.
  - `0x8e17` -> `0x80aa8e17` -> `MARSHAL-A`, public hash `0x6873ae9c`,
    investment tag `0x80a5dbb0`.
- Ran bounded package metadata over all observed compact tags. This confirmed
  the compact-tag rule for all non-sentinel observed values and preserved the
  earlier distinction that `0x80aa8e0e` and `0x80aa8e17` are package tags, not
  public API hashes.
- Searched the current ELF bytes for big- and little-endian forms of the two
  public hashes, investment tags, full compact tags, and runtime item token.
  None were present as straightforward constants. The short 16-bit raw kinds
  appear incidentally many times and are not useful by themselves.
- Targeted package scans also showed that the tail values in investment rows
  such as `018c0000 808017bd 0131` and `018f0000 808017bd 0131` are reused by
  multiple investment rows, so they are not unique compact-kind encodings.

Current item-control boundary:

- The server can fully control a captured character item when given the runtime
  item key and compact kind by rewriting the `0x0eb6ac38` runtime row and all
  matching selected-character references coherently.
- The direct `public_hash/name -> compact_kind` resolver remains unresolved.
  The proven paths are `public_hash -> investment_tag` through `0x80a58051` and
  `compact_kind -> globals_tag` through `0x80aa0000 | kind`; no simple package
  reference links those two spaces for Khvostov or Marshal-A.

Final follow-up on 2026-06-11:

- Tightened `tools/item_kind_catalog.py` to import its sibling BAP parser by
  script path so it works from arbitrary current directories.
- Added lookup modes:
  - `--lookup-name <label>`
  - `--lookup-public-hash <hash>`
  - `--lookup-compact-kind <kind>`
- Verified known empirical lookup:
  `python3 tools/item_kind_catalog.py --lookup-name Khvostov captures/ps3/traffic`
  returns compact kind `0x8e0e`, expanded compact tag `0x80aa8e0e`, public hash
  `0x1cba8a98`, investment tag `0x80a5e02f`, observed runtime key
  `0x60000019d4579372`, and the packet/coherency rewrite rule.
- Verified unknown public-hash lookup fails closed. For example, Gjallarhorn's
  claimed public hash `0xd43119c4` is not mapped by the current empirical
  catalog because no observed runtime item row has been connected to that
  public definition yet.
- Checked Ghidra/runtime-ELF evidence for a direct constant bridge:
  exact constants such as `0x80aa8e0e`, `0x80aa8e17`, `0x80a5e02f`,
  `0x80a5dbb0`, and the public hashes are not present as straightforward
  big-endian constants in the ELF; there is also no aligned `lis *,0x80aa`
  construction that obviously builds `0x80aa0000 | compact_kind`. This does
  not prove there is no resolver, but it rules out the easy static-constant
  route.
- Cross-checked Bungie public API docs for plug terminology. Public plug fields
  such as `plugItemHash` are `uint32` hashes mapped to
  `DestinyInventoryItemDefinition`. That is a different ID space from the
  16-bit BAP runtime compact kind. The RPCS3 item-card proof is therefore not
  changing a public plug hash; it is changing the base runtime item identity.

Additional package resolver follow-up on 2026-06-11:

- Extended `tools/item_kind_catalog.py` with `--lookup-investment-tag` and
  `--lookup-compact-tag`. Known lookups now print
  `resolver_status=empirical_known_mapping`; observed-but-unknown compact kinds
  print `resolver_status=observed_capture_kind_only`.
- Ran a targeted decompressed package scan over packages where a raw byte scan
  had found item-related constants:
  `0x0204`, `0x01cf`, `0x01e3`, `0x025c`, `0x0270`, `0x029b`, `0x02bb`,
  `0x03f0`, and `0x0409`, for patterns `1cba8a98`, `6873ae9c`,
  `80a5e02f`, `80a5dbb0`, `80aa8e0e`, and `80aa8e17`.
- Decompressed hits:
  - `0x80cb82e9` (`ps3_cosmo_activities_activity_025c_0.pkg`,
    ref `0x80800861`, size `0x57c`) contains `0x80aa8e17` at offset `0x2dc`
    only. It does not contain Marshal's public hash `0x6873ae9c` or investment
    tag `0x80a5dbb0`.
  - `0x80ce1ca6` (`ps3_cosmo_destination_0270_0.pkg`, ref `0x80800861`,
    size `0x248`) contains `0x80aa8e0e` at offset `0x1c8` only. It does not
    contain Khvostov's public hash `0x1cba8a98` or investment tag
    `0x80a5e02f`.
  - `0x80d36a30` (`ps3_mars_destination_029b_0.pkg`, size `0x20000`) contains
    a single `0x80a5e02f` occurrence at offset `0x1d5c8`, with no compact tags.
  - `0x80d76ebd` (`ps3_moon_destination_02bb_0.pkg`, size `0x333168`)
    contains a single `0x6873ae9c` occurrence at offset `0x6fc8e`, with no
    compact tags.
  - `0x80fe1f10` (`ps3_venus_activities_activity_03f0_0.pkg`, size
    `0x25c7fc`) contains a single `0x80a5e02f` occurrence at offset
    `0x16b579`, with no compact tags.
- Prior small-row checks also found `0x809d8635` and `0x80a6a667` containing
  Marshal compact tag `0x80aa8e17` at offset `0x10`, without public/investment
  identifiers; `0x80aa8e0e` has only three same-reference rows, all short
  float-like payloads with no public/investment identifiers.
- Current resolver conclusion is unchanged but better supported: name/public
  hash to investment tag is understood for observed examples, and BAP compact
  kind to `0x80aa....` globals tag is understood, but the bridge between those
  spaces is not a direct co-located package reference in the rows checked so
  far.
- Compared the extracted Khvostov and Marshal-A investment rows directly:
  - Khvostov: `0x80a5e02f`, `ps3_investment_globals_012f_0.pkg`, ref
    `0x80801806`, size `0x1da`.
  - Marshal-A: `0x80a5dbb0`, `ps3_investment_globals_012e_0.pkg`, ref
    `0x80801806`, size `0x1da`.
  - Differences are the public hash at `0x20`, the list-index field at `0x9c`
    (`0a901600` versus `0a770500`), several stat/perk-like bytes, and tail
    values `0x018c`/`0x018f`; neither row contains compact kind
    `0x8e0e`/`0x8e17` or full compact tag `0x80aa8e0e`/`0x80aa8e17`.
- Targeted searched packages `0x011e`, `0x012c`, `0x012e`, `0x012f`, `0x0135`,
  `0x013a`, and `0x0154` for both public hashes, both investment tags, both
  compact tags, and the two list-index fields. Besides the expected
  investment/index rows, `0a901600` appeared repeatedly in two
  `ps3_gear_weapons_011e_0.pkg` type-`0x01` asset rows and `0a770500` appeared
  once in a large `ps3_investment_assets_013a_0.pkg` blob, but those rows did
  not contain either compact tag. Treat those as incidental or lower-level asset
  payload hits until a stronger structural link is found.

Correction/addendum on 2026-06-11:

- Later Ghidra RE tightens the wording above. The BAP `root.3` value should be
  modeled first as a 16-bit client item-definition table index, not as a direct
  package tag. Observed non-sentinel indices still correlate with
  `0x80aa0000 | kind` globals rows, so `0x80aa8e0e` remains a useful static
  anchor for Khvostov, but it is not yet the public-hash/name resolver.
- Item-card lookup path:
  - `0x0046bae8` is reached from item-card/details code and accepts the compact
    kind. It resolves the manager at `DAT_01899968`, calls
    `0x002a2fc8(manager, sign_extend(kind))`, and returns a definition pointer
    derived from the resolved table entry.
  - `0x002a2fc8` obtains the lookup table from `0x002a2ee4`, reads the table
    count at `table+0`, and indexes a relative-offset array by the 16-bit kind.
  - `0x002a2ee4` lazily resolves/caches the manager root and the second-level
    table pointer under `DAT_01ab5150`.
  - Setup stores seed `0x6f7125cb` at `DAT_01ab514c`; `0x002a293c` and
    `0x00c35488` resolve that seed through the registry object returned by
    `0x002086cc` (`0x01a26188`), with `0x002086d8` doing the registry/table
    lookup.
- Practical result: for server mutations, write the known 16-bit table index
  into `0x0eb6ac38.root.3` at bit `217` and rewrite all matching
  selected-character/container references 17 bits before the runtime item key.
  This is proven for `0x8e17` Marshal-A -> `0x8e0e` Khvostov. Arbitrary
  public hash/name -> table index remains unsolved; the next useful step is a
  runtime dump of `DAT_01899968`, `DAT_01ab5150`, and table entries around
  `0x8e0e`/`0x8e17`, then a scan of resolved rows for public hashes,
  investment tags, or reverse-map structures.

Additional RE addendum on 2026-06-11:

- Direct branch-call scanning of `.d1/ps3-capture/EBOOT.1.24.elf` found 11
  callers into resolver registration `0x00209110`. The item-manager relevant
  path is `0x002a17f8`: it resolves a package row from the passed tag, stores
  that tag in the manager slot at `0x01899960`, loads the resolved row's word at
  `+0x08`, then calls `0x00209110(resolver, row+8 word, 0, 0, 0)`.
- That registration path is invoked from generic package-state handlers around
  `0x00531e5c` and `0x005326ec` after package rows become available. This
  explains why the static ELF shows the resolver object at `0x01a26188` with an
  initially empty count even though item definitions resolve during UI use.
- A sibling lookup `0x002a66dc` uses the same compact kind as an index into a
  related manager table whose entries are 0x18 bytes. Item-card/UI callers
  around `0x0046ee3c` and `0x0046f560` take word 0 from that entry and resolve
  it through the global registry. This is separate from the plug/socket system
  and reinforces that coherent runtime-row plus selected-character-reference
  rewrites swap item identity.
- Updated `tools/item_kind_catalog.py` wording: known items now report
  `resolver_status=known_runtime_table_index`, include the client table-index
  rule, and explicitly warn that unknown public hashes still fail closed until
  observed inventory rows or further resolver RE provide the mapping.

Additional strict package bridge check:

- Ran Docker-backed `tiger-pkg` decompressed co-occurrence scans over the base
  package families that contain the known IDs: `0x012c`, `0x012e`, `0x012f`,
  and `0x0154`.
- Khvostov checks required both `1cba8a98` and `80aa8e0e`, then both
  `80a5e02f` and `80aa8e0e`; both returned `rows=0`.
- Marshal-A checks required both `6873ae9c` and `80aa8e17`, then both
  `80a5dbb0` and `80aa8e17`; both returned `rows=0`.
- Individual searches did hit the expected separate rows:
  `1cba8a98`/`80a5e02f` in investment rows `0x80a58051` and `0x80a5e02f`,
  `6873ae9c`/`80a5dbb0` in `0x80a58051` and `0x80a5dbb0`, and full compact
  tag `80aa8e0e` only in neighboring globals row `0x80aa8de6` at offset
  `0x1c8` within package `0x0154`.
- This tightens the current boundary: the client table index is proven for
  known items, but the public/investment ID space and BAP compact table-index
  space still do not join through a simple co-located base-package row.
- Also checked for a practical name-table shortcut. `named_tags` only exposes
  package/activity-style names, not inventory item display names, and targeted
  searches of English globals package `0x0153` for ASCII and UTF-16-like
  `KHVOSTOV 7G-02`/`MARSHAL-A` strings returned zero hits. This does not rule
  out localized item text elsewhere, but it did not reveal a simple
  `name -> compact kind` table path.

Runtime table tooling follow-up:

- Added `tools/dump_item_definition_tables.py`, a read-only RPCS3/PINE helper
  for the current Ghidra-derived item-definition table path.
- The tool reads `DAT_01899968`, `DAT_01ab5150`, and `DAT_01ab5150+8`, then
  computes the `0x002a2fc8` relative-offset slot for compact kinds such as
  `0x8e0e` and `0x8e17`.
- It also reports a best-effort `DAT_01ab5150+0xbc` sibling metadata-table
  entry guess for the `0x002a66dc` path. That sibling-table header is still less
  certain than the primary definition table and should be treated as diagnostic
  output.
- The intended next runtime command, once RPCS3 is at the character inventory or
  item-card UI, is:
  `python3 tools/dump_item_definition_tables.py --kind 0x8e0e --kind 0x8e17`.

Runtime probe addendum on 2026-06-11:

- Rebuilt `.d1/bin/d1-server-current` and ran the selected-character inventory
  rewrite again with:
  `0x60000019d4484597 0x8e17 -> 0x8e0e`,
  `-bap-demo-character-item-rewrite-mode coherent`.
- Run artifact:
  `.d1/runlogs/item-kind-probes/rpcs3-live-table-dump-20260611/`.
- The deterministic YAML
  `tools/input_examples/select_titan_inventory_primary.yml` completed
  successfully and produced review screenshots under the run directory.
- The server log showed the expected large selected-character `0x7b` rewrite:
  `demo_character_item_kind_rewritten=true`, context `2`, payload length
  `23929`, target key `0x60000019d4484597`, source kind `0x8e17`, replacement
  kind `0x8e0e`. This confirms the current code path still mutates the
  selected-character resource-list response, not only the older vault replay.
- In this specific run the YAML/manual cursor steps did not open the item
  details card; the selection stayed on the subclass/character tile until the
  cursor helper moved the screen. The earlier screenshot
  `.d1/runlogs/item-kind-probes/rpcs3-equipped-8e17-to-8e0e-hoverproof/manual-after-stick2-primary-hover.png`
  remains the strongest visual proof because it showed the equipped primary
  card as `KHVOSTOV 7G-02` with normal weapon stats after the same coherent
  rewrite.
- A live PINE dump while inventory state was still resident showed:
  `manager ptr=0x33d9c080`, `active_tag=0x33d9bf80`,
  `cache_root=0x700f8890`, `second_level=0`, and
  `metadata_table=0x700dac80`. The best-effort metadata rows were:
  - `0x8e0e`: `80a58086 811c9dc5 811c9dc5 0365ffff 00000005 00001c4c`
  - `0x8e17`: `811c9dc5 00010000 3ef8819d 00000000 80a58088 811c9dc5`
- A later dump after the client hit `weasel` returned zeroed table/cache roots,
  matching the UI-state-sensitive model: once the BAP replay session ends and
  the client unloads the inventory manager, the runtime table pointers are no
  longer useful evidence.
- Updated `tools/dump_item_definition_tables.py` with `--scan-tables`, which
  scans bounded manager/cache pointer blocks for plausible relative-offset
  compact-kind tables when the static `DAT_01ab5150+8` slot is zero. This is
  diagnostic only; rerun it while the item-card/details UI is actually open to
  inspect candidate primary definition rows.

Validation addendum after context restore:

- Re-ran the static schema resolver for `0x0eb6ac38` with handle `0x80801732`
  against `.d1/ps3-capture/EBOOT.1.24.elf`. The runtime item row schema is
  still seven fields, and `root.3` is the 16-bit `s16-ish` field with field
  tag `0xb`, row offset `0x28`, ref `0x20`, and decoded bit position `0xd8`
  within the schema path. In captured rows this reports values such as
  `0x8e0e` and `0x8e17`; this matches the server rewrite bit offset `217` once
  the leading presence/path bits are counted in the body.
- Re-ran `tools/decode_bap_schema_bits.py --handle 0x80801732` on
  `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`,
  context `2`, token `0x0eb6ac38`. The decoded rows confirm the character-load
  inventory snapshot carries the observed compact kinds in `root.3`, not in a
  plug/socket list.
- Queried the RPCS3 base package set with `tiger-pkg tag_meta` for
  `0x80aa8e0e`, `0x80aa8e17`, `0x80a5e02f`, `0x80a5dbb0`, `0x80a58051`, and
  `0x80a58060`. The compact globals tags still have zero direct
  `referenced-by` hits; the public/investment rows are separate index and
  definition rows. This keeps the current boundary unchanged: coherent packet
  mutation is understood for known compact table indices, but a generic public
  hash/name to compact-kind resolver is not solved by a simple package
  reference join.
- A Ghidra MCP batch decompile attempt for the older noted item-card addresses
  resolved several inputs into an adjacent `_opd_FUN_002a26b0` extent or did
  not find functions. Treat the earlier Ghidra-derived resolver model as the
  current source of truth, but future RE should re-anchor those functions in
  the active `EBOOT.elf` project before renaming or extending them.

Additional runtime-metadata/package follow-up:

- Extended `tools/item_kind_catalog.py` with `--public-index-row`. When pointed
  at an extracted base `0x80a58051` row, it reports the package-side
  `public_hash, zero, investment_tag` tuple in addition to known compact-kind
  lookup results. This deliberately does not infer a compact kind for unknown
  hashes.
- Verification examples:
  - `0x1cba8a98` with the base `0x80a58051` row reports tuple offset `0x9434`,
    investment tag `0x80a5e02f`, and known compact kind `0x8e0e`.
  - `0x6873ae9c` reports tuple offset `0x5e40`, investment tag `0x80a5dbb0`,
    and known compact kind `0x8e17`.
  - Claimed Gjallarhorn hash `0xd43119c4` does not appear in the extracted base
    `0x80a58051` row used here, and the tool reports `resolver_status=unknown`
    with no compact kind.
- Followed the runtime metadata-table tags observed from the live PINE dump:
  - `0x8e0e` metadata row referenced `0x80a58086`.
  - `0x8e17` metadata row referenced `0x80a58088`.
- `tiger-pkg tag_meta` shows both rows in
  `ps3_investment_globals_012c_0.pkg`, reference/class `0x808034cf`, sizes
  `0x1b4` and `0x1c4`. Docker-backed extraction with
  `d1-tiger-docker.sh` worked after setting
  `OODLE3_DLL=/Users/nickgregory/dev/d1/oo2core_3_win64.dll`.
- Extracted `0x80a58086` and `0x80a58088` do not contain the Khvostov/Marshal
  public hashes, investment tags, compact tags, or raw compact kinds. They
  point onward to `0x80a58527` and `0x80a58529`; those child rows are
  `0x808008b9` rows and likewise contain no public/investment/compact IDs.
  Their byte diff is mostly repeated float-like values (`0x41b00000` versus
  `0x41e00000`), so these are probably UI/stat/tuning metadata rather than the
  missing resolver.
- Extracted `0x80a58003` after a strict co-occurrence scan found it contains
  both runtime metadata tags. Its payload starts with count `0x1d4` and then
  468 eight-byte entries shaped as `(zero, metadata_tag)`. The Khvostov
  metadata tag `0x80a58086` is at row offset `0x104`, list index `28`; the
  Marshal-A metadata tag `0x80a58088` is at row offset `0x114`, list index
  `30`.
- A strict decompressed co-occurrence scan over package families `0x012c`,
  `0x012e`, `0x012f`, and `0x0154`, using full tags only, produced exactly two
  rows:
  - `0x80a58003`: contains `0x80a58086` and `0x80a58088`.
  - `0x80a58051`: contains public hashes `0x1cba8a98`/`0x6873ae9c` and
    investment tags `0x80a5e02f`/`0x80a5dbb0`.
  This is stronger evidence that the public/investment side and runtime compact
  metadata side are separate package tables for these known weapons.
- Extended `tools/item_kind_catalog.py` again with `--metadata-list-row`.
  Known lookups can now print the current empirical full chain. For Khvostov:
  public hash `0x1cba8a98`, investment tag `0x80a5e02f`, compact kind
  `0x8e0e`, candidate globals tag `0x80aa8e0e`, runtime metadata tag
  `0x80a58086`, metadata child tag `0x80a58527`, and metadata-list index `28`.
  The tool still fails closed for unknown public hashes.

2026-06-11 continuation after context restore:

- Tried to rerun the live RPCS3 inventory/table probe with the current
  selected-character rewrite (`0x60000019d4484597 0x8e17 -> 0x8e0e`), using
  the deterministic `tools/input_examples/select_titan_inventory_primary.yml`
  flow and a local privileged server on `127.0.0.1:80/443`.
- The installed default `EBOOT.BIN`,
  `EBOOT.1.24.ca.manifestsig.netctl.elf`, and
  `EBOOT.1.24.tlsany.elf` all failed before BAP with local server log entries
  `remote error: tls: unknown certificate`. Treat this as local patch-state
  drift in the RPCS3 install, not as an item rewrite regression; the earlier
  UI proof screenshots remain the valid proof artifacts.
- Re-ran `tiger-pkg tag_meta` through
  `.d1/tiger-pkg/d1-tiger-docker.sh` with explicit
  `OODLE3_DLL=/Users/nickgregory/dev/d1/oo2core_3_win64.dll` for the proven
  Khvostov/Marshal tags:
  `80a5e02f`, `80aa8e0e`, `80a58086`, `80a58527`, `80a5dbb0`, `80aa8e17`,
  `80a58088`, and `80a58529`.
- `tag_meta` extracted the expected rows and reported `referenced-by count=0`
  for each queried tag. The package-side rows remain split:
  `0x80a5e02f`/`0x80a5dbb0` are investment rows,
  `0x80aa8e0e`/`0x80aa8e17` are compact/globals rows, and
  `0x80a58086`/`0x80a58088` are runtime metadata rows. This is another negative
  result for a direct package-reference bridge from public/API item hash to BAP
  compact kind.

Final byte-order co-occurrence check:

- Ran Docker-backed `cooccur_patterns` over the package families already known
  to contain the relevant rows: `0x012c`, `0x012e`, `0x012f`, and `0x0154`.
- Checked Khvostov public hash `1cba8a98`/`988aba1c` against compact tag
  `80aa8e0e`/`0e8eaa80`: `rows=0`.
- Checked Khvostov investment tag `80a5e02f`/`2fe0a580` against compact tag
  `80aa8e0e`/`0e8eaa80`: `rows=0`.
- Checked Marshal-A public hash `6873ae9c`/`9cae7368` against compact tag
  `80aa8e17`/`178eaa80`: `rows=0`.
- Checked Marshal-A investment tag `80a5dbb0`/`b0dba580` against compact tag
  `80aa8e17`/`178eaa80`: `rows=0`.

### 2026-06-11 Public manifest boundary

Rechecked the public/Bungie manifest side after the selected-character
inventory proof. The official manifest model exposes static
`DestinyInventoryItemDefinition` rows keyed by public `hash` values, which is
the same ID space as Khvostov `0x1cba8a98` and Marshal-A `0x6873ae9c`.
The D1 manifest endpoint now returns `ApiKeyMissingFromRequest` without an API
key, while the D2 endpoint still responds publicly. This means a fresh public
D1 SQLite/JSON manifest is useful future input for labels and public hash
metadata, but it is not itself evidence that the BAP `root.3` field takes a
public hash or plug/socket hash.

The current proven control field remains the 16-bit client item-definition
table index in `0x0eb6ac38.root.3`. The coherent `0x60000019d4484597`
`0x8e17 -> 0x8e0e` rewrite changed the rendered equipped primary from
Marshal-A to Khvostov with a normal item card. The unresolved bridge is the
client/runtime resolver from public hash or investment tag to compact table
index for arbitrary items.
- This rules out the obvious missed-endian variant of the public/investment to
  compact-tag bridge for the two known weapons.

2026-06-11 bounded package co-occurrence rerun:

- Re-audited `tools/item_kind_catalog.py`, `tools/dump_item_definition_tables.py`,
  and the item-control notes after context restore.
- Improved `tools/item_kind_catalog.py` so lookups now print the raw compact
  kind, candidate globals package, and candidate package entry index. For
  Khvostov, this makes the encoding explicit: wire raw kind `0x8e0e` is the
  16-bit client table index and anchors to candidate package
  `0x0154`/entry `0x0e0e` (`0x80aa8e0e`), while the public/API hash side is
  `0x1cba8a98 -> 0x80a5e02f`.
- Ran a Docker-backed `cooccur_patterns` pass over known relevant package
  families `0x012c`, `0x012e`, `0x012f`, and `0x0154` with full 32-bit
  Khvostov/Marshal-A public hashes, investment tags, and compact tags. The
  only co-location row was `0x80a58051`, containing public hashes and
  investment tags:
  - Khvostov: `kh_pub` at row offset `37940`, `kh_inv` at `37948`.
  - Marshal-A: `mar_pub` at row offset `24128`, `mar_inv` at `24136`.
- The bounded scan completed with `done rows=1 read_errors=0`; no compact tag
  (`0x80aa8e0e` or `0x80aa8e17`) co-located with either public hash or
  investment tag in those package families.
- A separate `search_patterns` pass over the same package families found
  `0x80aa8e0e` only inside `0x80aa8de6` at offset `456`, matching the earlier
  neighbor-row finding. It found no `0x80aa8e17` full-tag reference in those
  families.

### 2026-06-11 Gjallarhorn compact-kind resolver audit

Continued the item ID mapping work from the selected-character inventory proof.
The goal was to determine whether Gjallarhorn's public hash/name can be
converted into the 16-bit BAP compact kind written to `0x0eb6ac38.root.3`.

Confirmed public/investment-side data:

- The earlier speculative Gjallarhorn hash `0xd43119c4` is not useful for the
  local D1/Taken King base package set. Targeted base and update package scans
  found no hits for that value or its endian-swapped bytes.
- The D1 Year-1 Gjallarhorn public hash used for this audit is
  `1274330687`/`0x4bf4be3f`.
- Targeted base-package `search_patterns` for `4bf4be3f` found:
  - `0x80a5804a` hits at offsets `0x51d8` and `0x232e4`.
  - `0x80a58051` hit at offset `0x6164`.
  - `0x80a58060` hit at offset `0x13cc`.
  - investment row `0x80a5dbf3` hit at offset `0x20`.
- Extracted investment row `0x80a5dbf3` has ref/class `0x80801806`, size
  `0x1b6`, public hash `4bf4be3f` at offset `0x20`, and stat-like tail values
  consistent with Gjallarhorn being handled by the same investment definition
  row family as Khvostov and Marshal-A.

Tested resolver hypotheses:

- `0x80a58051` is a public-hash to investment-tag index. Its tuple for
  Gjallarhorn is at offset `0x6164`:
  `4bf4be3f 00000000 80a5dbf3`.
- Listing the `0x80801806` same-reference investment item class shows the
  `0x80a58051` tuple index is just the investment ordinal:
  - Marshal-A `0x80a5dbb0`: tuple index `2008`, same-reference line `2009`.
  - Gjallarhorn `0x80a5dbf3`: tuple index `2075`, same-reference line `2076`.
  - Khvostov `0x80a5e02f`: tuple index `3159`, same-reference line `3160`.
  Therefore the tuple index/ordinal is not the packet compact kind.
- Investment row offset `0x9c` is not the packet compact kind either:
  - Khvostov has `0a901600`; high halfword `0x0a90` points to
    `0x80a58060` offset `0x2a40`, with the Khvostov public hash at `+0x20`.
  - Gjallarhorn has `04eb2a00`; high halfword `0x04eb` points to
    `0x80a58060` offset `0x13ac`, with the Gjallarhorn public hash at `+0x20`.
  - Marshal-A has `0a770500`, but the same `+0x20` position contains
    `0x3b9d63cd`, not Marshal-A's public hash. This confirms the field is
    public-list/presentation data rather than a reliable identity resolver.
- Known Khvostov and Marshal-A investment rows contain no raw compact-kind
  bytes (`0x8e0e`/`0x8e17`) and no full compact tags
  (`0x80aa8e0e`/`0x80aa8e17`) in either endian. This rules out a simple
  embedded compact ID in the investment row.
- A naive linear hypothesis from investment tag order also failed:
  Marshal-A investment tag `0x80a5dbb0` has compact kind `0x8e17`; applying the
  `+0x43` delta to Gjallarhorn `0x80a5dbf3` suggests `0x8e5a`, but extracted
  candidate row `0x80aa8e5a` is a tiny type-`0x20`/subtype-`0x09` row pointing
  at `0x80aa8e5b`, not shaped like either proven item row.

Tooling/doc updates:

- Extended `tools/item_kind_catalog.py` with `--investment-row` and
  `--public-list-row`. Lookup output now reports:
  - investment-row public hash at `0x20`
  - packed public-list word at `0x9c`
  - optional `0x80a58060` list/hash correlation
  - raw compact-kind and full compact-tag byte hits in both endian forms
- Updated `tools/dump_item_definition_tables.py` to print the manager tag
  fields that feed the cached tables: manager offsets `0x20`, `0x188`, and
  `0x190`, plus both metadata cache slots `DAT_01ab5150+0xb8` and
  `DAT_01ab5150+0xbc`.
- Extended `tools/dump_item_definition_tables.py` again with a read-only live
  scanner:
  - `--scan-kind-range START:END`
  - `--scan-row-bytes`
  - `--scan-metadata`
  - `--search-word` and `--search-bytes`
  The intended Gjallarhorn probe is to scan the loaded compact range
  `0x8000:0xa000` for `0x4bf4be3f` and `0x80a5dbf3`, with Khvostov/Marshal-A
  public and investment IDs as controls. A match would report the compact
  table index to test in `0x0eb6ac38.root.3`.
- Added partial Gjallarhorn lookup support:
  `--lookup-name Gjallarhorn` and `--lookup-public-hash 0x4bf4be3f` report
  `0x80a5dbf3` but fail closed with no compact kind.
- Updated `notes/private-server.md`, `notes/bap-packet-map.md`,
  `notes/bap-schema-bitstream.md`, `notes/packet-structs/0x7b-resource-list.md`,
  and `tools/README.md` with the corrected Gjallarhorn public hash and denied
  resolver shortcuts.

Current boundary:

The server can coherently rewrite known compact kinds and has UI proof for
`0x8e17 -> 0x8e0e`, but the arbitrary public hash/name to compact-kind bridge
is still unresolved. The best next step is runtime table inspection while the
item UI is live: dump or scan the loaded manager/definition tables and search
resolved rows for public hashes, investment tags, metadata tags, or other
stable row IDs that can join `0x80a5dbf3` to a 16-bit compact table index.

Follow-up after the audit:

- Rechecked the value-space terminology. The BAP field stores raw wire bits
  such as `0x8e0e`, while the schema decoder reports Khvostov as
  `0x0e0e`/`3598`. The packet rewrite must still write raw `0x8e0e`, but the
  client table lookup likely sees the decoded value. Updated
  `tools/item_kind_catalog.py`, `tools/dump_item_definition_tables.py`, and
  current notes to print both raw and decoded/table-candidate values.
- Extracted `0x80a58000` after a targeted search found it references
  `0x80a58003`. This row is named `investment_globals`, ref/class
  `0x8106014c`, and its layout matches the manager/cache offsets from RE:
  offset `0x20` is `0x80a58003`, offset `0x188` is `0x80a58030`, and offset
  `0x190` is `0x80a58031`.
- Extracted `0x80a58030` and `0x80a58031`. `0x80a58030` is a large
  `0x80803471` table with count `0x7c4` and 20-byte entries; simple masked
  indexing of known raw compact values did not produce Khvostov/Marshal
  metadata tags. `0x80a58031` is a small `0x808034ae` table of hash/tag-like
  rows. Neither row directly contains Khvostov/Marshal/Gjallarhorn public
  hashes, investment tags, known metadata tags, or compact tags.
- Updated the live scan command to scan both decoded/package-entry range
  `0x0000:0x2000` and raw range `0x8000:0xa000`; if a decoded hit is found, the
  known raw wire form appears to be `0x8000 | decoded_value`.

### 2026-06-11 Resolver continuation: package and descriptor probes

Continued the public-hash/name to compact-kind resolver work.

Extracted all observed non-sentinel compact candidate tags from the tracked
capture catalog into
`.d1/runlogs/item-kind-probes/pkg-extract-observed-compact-tags/`:

- Observed compact rows split across several broad package ref/classes. The
  known weapons are both `type=0x10`, but not the same ref/class:
  - Khvostov `0x80aa8e0e`: ref `0x80801a5a`, size `0x4c`.
  - Marshal-A `0x80aa8e17`: ref `0x808005f7`, size `0x374`.
- This weakens any resolver hypothesis that assumes all weapons share one
  obvious compact-row class. `0x808005f7` has a very large same-reference set
  across gear, globals, race, and fallback packages.

Ran targeted co-occurrence probes over package families `0x012e`, `0x012f`,
and `0x0154..0x0156`:

- Gjallarhorn public/investment IDs plus broad `0x80aa` prefix:
  `done rows=0 read_errors=0`.
- Khvostov/Marshal control public hashes, investment tags, compact tags, and
  broad `0x80aa` prefix found only the already-known Khvostov neighbor row
  `0x80aa8de6` containing `0x80aa8e0e` at offset `456`; it found no public or
  investment bridge for either control.
- Investment-row descriptor/subtype pairs:
  - Khvostov: `05001c2d`/`06001c2e`.
  - Marshal-A: `05001c13`/`06001c14`.
  - Gjallarhorn: `05000fd3`/`06000fd4`.
  The scan found those pairs in investment rows only. It did not find a row
  that co-locates the descriptor pairs with compact tags, so these are
  descriptors/fingerprints, not the compact-kind resolver.

Updated `tools/item_kind_catalog.py` to parse and print investment-row
descriptor pairs at offsets `0x100/0x104` and stat-like tails at `0x150`.
The new Gjallarhorn output confirms the public/investment row:

```text
investment_row_subtype_pair_a=0x05000fd3
investment_row_subtype_pair_b=0x06000fd4
investment_row_stat_pairs=0x0a=0x0 0x1b=0x14 0x0b=0x28 0x10=0x28 0x0f=0x64 0x11=0x32 0x13=0x64 0x16=0x37 0x14=0x3c 0x15=0x32 0x19=0x32 0x1a=0x50
```

Rechecked the Ghidra/r2 side:

- Ghidra MCP still gives poor function boundaries around some item lookup
  addresses, folding `0x002a2fc8`/`0x002a2ee4` into a larger surrounding
  function and missing sibling addresses. Treat those Ghidra decompiles as
  weak evidence unless boundaries are manually corrected.
- A local radare2 instruction-window check still supports the current model:
  by the time item-card code reaches the lookup path, the compact value is
  already the table selector. No public hash or investment tag conversion is
  visible in that late path.

Current boundary after this continuation:

- We have stronger negative evidence against static package co-location,
  investment ordinal, `0x9c` public-list field, `0x100/0x104` descriptor pairs,
  and `0x150` stat tails as compact-kind resolvers.
- The best next probe remains live/runtime table inspection while item UI is
  open, or building a larger empirical inventory-row catalog from captures that
  contain the target item.

### 2026-06-11 Resolver continuation: public hash bridge row check

Continued probing the public-hash/name to compact-kind resolver.

Runtime cleanup:

- Stopped the leftover local RPCS3 process and `d1-server-current` process from
  the failed live-table probe before running offline package scans.
- The live probe did not produce useful table output because the client hit the
  title-screen `termite` configuration-download error before BAP/item UI state.

Tiger package tooling:

- Native macOS `tiger-pkg` examples cannot load the available D1 Oodle shim
  because `liblinoodle3.so` is Linux ELF. Running the already-built
  `d1-tiger-pkg-amd64` Docker image directly works for `cooccur_patterns`,
  `search_patterns`, and `tag_meta` when `liblinoodle3.so` is copied into the
  Linux example binary directory.

New package-side lead:

- A full package search for Gjallarhorn public hash `0x4bf4be3f` found it in:
  - `0x80a5804a`, `ps3_investment_globals_012c_0.pkg`, ref/class
    `0x80800659`, offsets `0x51d8` and `0x232e4`.
  - `0x80aa3d57`, `ps3_globals_0151_0.pkg`, ref/class `0x80800659`, offsets
    `0x51d8` and `0x3d314`.
- `tag_meta --same-reference` showed those are the only two rows with
  ref/class `0x80800659`.
- The first hash-table entry is structurally identical between the rows except
  for pointer-like fields shifted by `0x8960`, e.g. Gjallarhorn
  `0x12140 -> 0x1aaa0` and the next hash entry `0x12150 -> 0x1aab0`.
- Khvostov public hash `0x1cba8a98` was found only in the expected
  investment-side rows (`0x80a58002`, `0x80a58051`, `0x80a58060`,
  `0x80a5e02f`) during the scan window. Marshal-A public hash `0x6873ae9c`
  was found in expected investment rows and an unrelated large moon destination
  row, not in `0x80aa3d57`.
- `0x80aa3d57`/`0x80a5804a` therefore look like public-definition/cache rows,
  not the generic compact-kind resolver.

Additional denied probes:

- Package `0x0154` co-occurrence scans for Gjallarhorn descriptors/stat values
  (`05000fd3`, `06000fd4`, `00000064`, `00000050`) produced many unrelated
  type-`0x41`, asset, and tuning-row hits. These constants are not distinctive
  enough to identify compact-kind rows.
- Package `0x0154` searches for raw two-byte values `8e0e`/`8e17` are also too
  noisy: they occur in many large rows unrelated to the known Khvostov/Marshal
  compact rows.
- The naive investment-order candidate `0x8e5a` remains denied. Extracted
  `0x80aa8e5a` is a 12-byte type-`0x20`/subtype-`0x09` row pointing at
  `0x80aa8e5b`; `0x80aa8e5b` is a large type-`0x03`/subtype-`0x09` content row,
  not item-definition-shaped like the known compact control rows.

Current boundary:

- The public/investment graph has more public-definition/cache rows than
  previously documented, but none currently joins to the known compact-kind
  table.
- The strongest remaining path is still runtime inspection: get RPCS3 to a live
  inventory/item-card UI state, then scan the loaded compact-kind tables with
  known Khvostov/Marshal controls and Gjallarhorn public/investment IDs.

### 2026-06-11 Resolver continuation: update-package public rows and live metadata rows

Answered the practical question "can we find the Gjallarhorn equip id with the
current evidence?" with more targeted package/runtime probing. The answer is
still "not safely yet", but the search space is narrower.

RPCS3 live-table probe:

- Booted the working local server and used
  `tools/input_examples/select_titan_inventory_primary.yml` to reach the
  character inventory/item UI once.
- `tools/dump_item_definition_tables.py` confirmed the sibling metadata table
  cached at `DAT_01ab5150+0xbc` is indexed by raw compact kind with stride
  `0x18`.
- Raw compact `0x8e0e` produced metadata tags
  `0x80a600f6`, `0x80a600f7`, `0x80a600f8`.
- Raw compact `0x8e17` produced metadata tags
  `0x80a60111`, `0x80a60112`, `0x80a60113`.
- Extracting those tags with cache-bypassed tiger-pkg showed they live in
  `ps3_investment_globals_0130_5.pkg`, ref/class `0x80803484`.
- Their payloads do not contain the control public hashes, investment tags,
  raw compact kinds, or full `0x80aa....` compact tags, so they are runtime
  metadata rows, not the final public-hash resolver.

Update-package public-definition rows:

- Running tiger-pkg with `--features ignore_caches` was required. The normal
  package cache key ignores the package base path when the platform is supplied,
  which can make an update-only directory look like the stale base package set.
- A package payload search of `ps3_investment_globals_0130_5.pkg` found:
  - Khvostov public hash `0x1cba8a98` in row `0x80a61553`, offset `0x30`.
  - Marshal-A public hash `0x6873ae9c` in row `0x80a60f1e`, offset `0x30`.
  - Gjallarhorn public hash `0x4bf4be3f` in row `0x80a60f62`, offset `0x30`.
- These rows all have ref/class `0x80801806` and are the strongest current
  public-definition rows for the update package set.
- No payload reference was found from those public rows to the known compact
  metadata rows (`0x80a600f6..f8`, `0x80a60111..113`) or known compact values
  (`0x8e0e`, `0x8e17`, `0x80aa8e0e`, `0x80aa8e17`).

Tooling caveats:

- Docker later returned `unexpected EOF` and then `Docker Desktop is unable to
  start`, so later package extraction had to stop.
- Native macOS tiger-pkg can do header lookup, but extraction that requires
  Oodle still fails because the available shim is Linux ELF/Windows DLL based.
- The compact-family header lookup still showed `0x80aa8e0e` and
  `0x80aa8e17` as real rows, but this remains a static correlation, not the
  public-hash-to-compact-kind resolver.

### 2026-06-11 Resolver continuation: direct answer and RE correction

Rechecked whether the current evidence is enough to name the compact kind needed
to equip Gjallarhorn. The answer remains no, not reliably.

Confirmed again:

- The packet field to write is proven: `0x0eb6ac38.root.3` stores a raw 16-bit
  compact item kind, and coherent selected-character rewrites must also update
  matching container/reference occurrences for the same runtime item key.
- Known controls still resolve only empirically:
  - Khvostov 7G-02: raw compact kind `0x8e0e`, public hash `0x1cba8a98`,
    investment tag `0x80a5e02f`.
  - Marshal-A: raw compact kind `0x8e17`, public hash `0x6873ae9c`,
    investment tag `0x80a5dbb0`.
- Gjallarhorn is identified on the public/investment side:
  public hash `0x4bf4be3f`, base investment tag `0x80a5dbf3`, and update
  public row `0x80a60f62`, but no compact kind is known.

Corrected an over-specific Ghidra claim in the notes:

- Raw disassembly around `0x0046bae8` shows item-card/details code that
  materializes package descriptors from fields already present on the item
  object, then calls generic descriptor/UI helpers.
- Raw disassembly around `0x002a2fcc -> 0x002a3174` shows a similar descriptor
  materializer followed by a virtual/helper call.
- These late paths consume an already-selected item kind. They explain why a
  coherent `0x8e17 -> 0x8e0e` packet rewrite renders Khvostov, but they do not
  show how a public hash/name becomes the compact kind.
- The apparent ELF literal hit for `0x80a600f8` at `0x00be9b10` was instruction
  encoding (`lwz r5,0xf8(r6)`), not an embedded metadata-tag table.

Rechecked the descriptor-pair shortcut:

- Gjallarhorn's base investment descriptor pair
  `05000fd3`/`06000fd4` lines up with existing globals rows
  `0x80aa9fd3`/`0x80aa9fd4`.
- Khvostov's equivalent pair `05001c2d`/`06001c2e` lines up with
  `0x80aa9c2d`/`0x80aa9c2e`, but the proven Khvostov wire compact kind is
  `0x8e0e`, not `0x9c2d` or `0x9c2e`.
- Marshal-A's equivalent pair `05001c13`/`06001c14` likewise does not match the
  proven `0x8e17` compact kind.
- Therefore the descriptor-pair low words are useful public/investment
  descriptors/fingerprints, not the equip packet compact kind.

Practical conclusion:

- With the current captures and package evidence, the server can equip items
  whose compact kinds have been observed or empirically cataloged.
- It cannot yet derive Gjallarhorn's compact kind from `Gjallarhorn`,
  `0x4bf4be3f`, `0x80a5dbf3`, or `0x80a60f62` without guessing.
- The best ways to close this are still either:
  - capture any inventory/vault/postmaster row containing Gjallarhorn and read
    its `0x0eb6ac38.root.3` value directly; or
  - get a live RPCS3 inventory/item-card state and scan/dump the loaded
    compact-kind resolver tables using Khvostov/Marshal-A as controls, then
    look for the Gjallarhorn public/investment IDs or a table entry that points
    to the `0x80a60f62`/`0x80a5dbf3` definition.

### 2026-06-11 Resolver continuation: cache-path correction

Follow-up static RE found that the old `DAT_01ab5150+8` live-table probe was
described too strongly. The initializer around `0x00428afc..0x00428b34`
constructs a lazy global object: `DAT_01ab5150` receives the object value and
`DAT_01ab5150+8` is also used as a constructed flag. `tools/dump_item_definition_tables.py`
now prints this as a warning and the notes describe that path as a provisional
probe only. Any useful dump from it must validate against known controls in the
same UI state.

Additional rejected Gjallarhorn leads:

- `0x92dc` came from an arithmetic coincidence between known compact kinds and
  runtime metadata rows (`meta0 = 0x80a456cc + 3 * raw`). Applying the same
  formula to Gjallarhorn's update public row would imply raw kind `0x92dc`, but
  `0x80aa92dc` is absent from the compact globals rows.
- `0x9fb7` remains only a weak package-neighborhood candidate. It shares the
  `0x808005f7` ref/class with Marshal-A's `0x80aa8e17` row, but extracted
  payloads did not contain Gjallarhorn's public hash, investment tag,
  descriptor tags, or known compact controls.
- One-sided bridge rows such as `0x80a6a667 -> 0x80aa8e17` and
  `0x80aa8de6 -> 0x80aa8e0e` help prove that compact tags are referenced by
  static content, but they do not yet show the public hash/name to compact-kind
  resolver needed for Gjallarhorn.

### 2026-06-11 Runtime candidate item-kind probes

Ran the current local server against RPCS3 with the deterministic
`tools/input_examples/select_titan_inventory_primary.yml` flow to test the
remaining Gjallarhorn compact-kind candidates empirically. Server setup used
`EBOOT.1.24.signon8443.signedmanifest.elf`, the capture-local SignOn cert, the
`tower-solo-gold` replay profile, no peer/activity UDP endpoints, and the
coherent character rewrite flags:

- `-bap-demo-character-item-target-key 0x60000019d4484597`
- `-bap-demo-character-item-source-kind 0x8e17`
- `-bap-demo-character-item-rewrite-mode coherent`

The known-positive control remained the previous `0x8e17 -> 0x8e0e` run, which
changed the equipped primary to Khvostov. The first `0x9fb7` run exposed a
tooling issue: full-screen image matching can fire while RPCS3 is still doing
PPU analysis. Subsequent runs waited for actual RPCS3 window bounds before
starting the YAML flow.

Candidate verdicts:

- `0x9fb7`: rewrite fired in
  `.d1/runlogs/item-kind-candidate-probes/20260611-9fb7-probe3/server.log`.
  Screenshot
  `.d1/runlogs/item-kind-candidate-probes/20260611-9fb7-probe3/flow/024-screenshot.png`
  shows a blank/loading primary slot, not Gjallarhorn.
- `0x9fd3`: rewrite fired in
  `.d1/runlogs/item-kind-candidate-probes/20260611-9fd3-probe-windowwait/server.log`.
  Screenshot
  `.d1/runlogs/item-kind-candidate-probes/20260611-9fd3-probe-windowwait/flow/024-screenshot.png`
  shows a blank/loading primary slot.
- `0x9fd4`: rewrite fired in
  `.d1/runlogs/item-kind-candidate-probes/20260611-9fd4-probe-windowwait/server.log`.
  Screenshot
  `.d1/runlogs/item-kind-candidate-probes/20260611-9fd4-probe-windowwait/flow/024-screenshot.png`
  shows a blank/loading primary slot.
- `0x92dc`: rewrite fired in
  `.d1/runlogs/item-kind-candidate-probes/20260611-92dc-probe-windowwait/server.log`.
  Screenshot
  `.d1/runlogs/item-kind-candidate-probes/20260611-92dc-probe-windowwait/flow/024-screenshot.png`
  shows a green placeholder-like icon, not a weapon.
- `0x8e5a`: rewrite fired in
  `.d1/runlogs/item-kind-candidate-probes/20260611-8e5a-probe-windowwait/server.log`.
  Screenshot
  `.d1/runlogs/item-kind-candidate-probes/20260611-8e5a-probe-windowwait/flow/024-screenshot.png`
  shows an armor/helmet-looking icon in the primary weapon slot.
- `0xbd57`: rewrite fired in
  `.d1/runlogs/item-kind-probes/rpcs3-candidate-bd57-20260611-174023/server.log`.
  Screenshot
  `.d1/runlogs/item-kind-probes/rpcs3-candidate-bd57-20260611-174023/flow/027-screenshot.png`
  shows the character inventory primary slot as a corrupted/loading placeholder
  rather than Gjallarhorn. This candidate was derived from the low halfword of
  the `0x80aa3d57` public-hash bridge row, so that row is not the compact-kind
  resolver either.

Conclusion: the current package-derived Gjallarhorn guesses are runtime-negative.
The coherent rewrite path is still valid, but Gjallarhorn's compact kind remains
unresolved. Continue with live resolver-table dumping or capture an actual
Gjallarhorn inventory row rather than retesting these IDs.

### 2026-06-11 Resolver continuation: compact table RE follow-up

Continued the compact-kind resolver audit after the `0xbd57` probe.

- Re-anchored around the current `EBOOT.elf` item table/cache code because
  several older function addresses now land in tiny trap/thunk functions.
- Ghidra decompilation of `FUN_002a185c` and nearby instruction context shows
  the generic package-row lookup shape: a tag-like value is split into a table
  selector and low `0x1fff` row index, then resolved through the global package
  table descriptor at `DAT_0175c1f0`.
- `FUN_002a2330` performs a similar low-`0x1fff` row lookup using a value at
  object offset `0x4c0`.
- This reinforces the current model that the BAP compact kind is already a
  client/package table selector by the time item UI code consumes it. It does
  not reveal a public hash or investment tag to compact-kind bridge.
- A selected-character summary scan of the gold capture confirmed the proven
  equipped-primary references are adjacent in the `0xeb4b8439` body:
  Khvostov `0x8e0e` at bit `17197` and Marshal-A `0x8e17` at bit `17378`.
  The coherent rewrite path is therefore targeting the intended visible primary
  item reference, not a plug/socket field.

### 2026-06-11 Additional runtime item-kind candidate probes

Tested the remaining corrected descriptor/raw-form candidates using the same
RPCS3 deterministic flow and coherent character-item rewrite path:

- Source item key: `0x60000019d4484597`.
- Source kind: `0x8e17` (Marshal-A).
- Rewrite mode: `coherent`.
- Input flow:
  `tools/input_examples/select_titan_inventory_primary.yml`.

Results:

- `0x8fd3`: run directory
  `.d1/runlogs/item-kind-candidate-probes/20260611-8fd3-probe-windowwait/`.
  The rewrite fired in the live server console before the interruption, but the
  server output was not redirected to a durable log. Screenshots
  `flow/024-screenshot.png` and `flow/027-screenshot.png`, plus user visual
  confirmation, showed Taroudant Type 0 leg armor with 12 defense in the
  primary weapon slot. This rejects the corrected raw-form candidate derived
  from Gjallarhorn investment descriptor low `0x0fd3`.
- `0x8fd4`: server log
  `.d1/runlogs/item-kind-candidate-probes/20260611-8fd4-probe-windowwait/server.log`
  contains `demo_character_item_kind_rewritten=true`. Screenshots
  `flow/024-screenshot.png` and `flow/027-screenshot.png` showed an
  armor-looking item in the primary slot, not Gjallarhorn. This rejects the
  corrected raw-form candidate derived from descriptor low `0x0fd4`.
- `0x84eb`: server log
  `.d1/runlogs/item-kind-candidate-probes/20260611-84eb-probe-windowwait/server.log`
  contains `demo_character_item_kind_rewritten=true`. Screenshots
  `flow/024-screenshot.png` and `flow/027-screenshot.png` showed a changed slot
  icon/model, but not Gjallarhorn or a valid Gjallarhorn item card. This rejects
  the weak public-list-index-derived candidate.

The UI script is good enough to prove slot/icon/model mutation but does not
reliably leave the cursor over the primary item card; treat screenshots as
identity/slot evidence, not a card-hover oracle. These negatives strengthen the
current conclusion: the coherent rewrite path is correct, but Gjallarhorn's
compact kind still needs a real inventory/vault/postmaster row containing
Gjallarhorn or a better live resolver-table dump.

### 2026-06-11 Resource-entity framing update

The user clarified that a full Bungie public-hash-to-wire resolver is not
strictly required for the current server authoring goal. It is sufficient to
identify the package/runtime resource entity and know how to encode it on the
wire.

Updated the model accordingly:

- If package analysis identifies a `ps3_globals_0154_0.pkg` resource entity in
  the `0x80aaNNNN` family, the BAP raw wire kind is directly `0xNNNN`.
- The schema-decoded/table value is `0xNNNN & 0x7fff`.
- Proven controls remain:
  - `0x80aa8e0e -> 0x8e0e` renders Khvostov 7G-02.
  - `0x80aa8e17 -> 0x8e17` renders Marshal-A.
- This reframes the unresolved Gjallarhorn task from "derive the wire ID from
  public hash `0x4bf4be3f`" to "find the correct Gjallarhorn runtime resource
  entity, probably a `0x80aa....` row; once found, write its low 16 bits."

Added `tools/item_kind_resolver_matrix.py` to print the current side-by-side
evidence for Khvostov, Marshal-A, and Gjallarhorn. The matrix confirms that the
public-index tuple ordinal, investment `0x9c` public-list index, and investment
descriptor lows do not match the known control wire IDs. Its current output
shows:

- Khvostov: tuple raw `0x8c57`, list raw `0x8a90`, descriptor raws
  `0x9c2d/0x9c2e`, known raw `0x8e0e`.
- Marshal-A: tuple raw `0x87d8`, list raw `0x8a77`, descriptor raws
  `0x9c13/0x9c14`, known raw `0x8e17`.
- Gjallarhorn: tuple raw `0x881b`, list raw `0x84eb`, descriptor raws
  `0x8fd3/0x8fd4`, all now rejected or unsupported as equip IDs.

Updated `tools/item_kind_catalog.py` with `--lookup-resource-tag` as an alias
for the practical resource-entity workflow. Example:

```sh
python3 tools/item_kind_catalog.py --lookup-resource-tag 0x80aa8e0e captures/ps3/traffic
```

For known controls this prints `resolver_status=known_runtime_table_index`.
For a syntactically valid but unproven resource entity such as `0x80aa8fd3`, it
prints `resolver_status=resource_tag_wire_conversion_only` and exits
successfully, making clear that the conversion is known but the item identity is
not proven by captures.
