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
