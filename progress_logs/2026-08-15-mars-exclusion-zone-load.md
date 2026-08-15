# Mars Exclusion Zone Server-Driven Load

Date: 2026-08-15

## Goal

Demonstrate a server-driven RPCS3 load into Mars after the workstation crash,
using the retail Exclusion Zone capture rather than an activity or destination
client patch.

## Starting State

The v2 main server already exposed Mars and projected the exact Exclusion Zone
Director/resource family from
`captures/ps3/traffic/20260730-222358`. The activity listener replayed
connection `20` from that capture with `request-spans-zero-identity`, silent
selected-account probes, no peer UDP, and no activity-state UDP. The client was
the existing SignOn/signed-manifest compatibility ELF:

`EBOOT.1.24.signon8443.signedmanifest.elf`

No activity, destination, or slice-selection ELF patch was used.

## Authority Ordering Findings

Fresh runs exposed three forms of the first host-authority boundary:

1. The capture sends kind `0x15` with body length `171`, receives
   `0x05/8568`, `0x01/342`, and `0x02/5`, then later sends no-response kind
   `0x30`.
2. Some local runs send the same 171-byte update after kind `0x30`. The replay
   cursor has already passed the captured request by then, so the server now
   recovers only its large host-state burst without moving the cursor
   backwards.
3. Other local runs send a compact 163-byte update at the original boundary.
   It omits the optional eight-byte local endpoint record. The replay now maps
   only this exact first compact request, when the next captured request is the
   171-byte authority exchange with a large kind-`0x05` response, onto that
   host-state burst and advances the cursor past it.

Focused tests cover both reordered forms. `go test ./internal/bap` passed.

## Live Runs

Run directory:

`.d1/runlogs/mars-exclusion-fullstate-live-20260815/`

The early authoritative attempts reached Mars ship flight but returned
`baboon`. Comparing activity connection `20` with the live trace isolated the
remaining divergence immediately after the initial kind-`0x12/62` completion:
the capture sends a no-response kind `0x30`, whereas the live client sometimes
sends an extra kind `0x0f` poll. Without adaptation, later requests shifted
against the capture timeline.

The successful launch used:

```text
-bap-replay-selected-account-allow-0f-as-30
```

The first live `0x0f` at that boundary consumed the capture's no-response
`0x30`; the next two polls consumed the captured poll responses, and the later
`0x25/0x24/0x15/0x15` membership cluster realigned. RPCS3 transitioned from
generic ship flight to the orange Meridian Bay terrain fly-in. The bounded
replay later stopped advancing and the client returned `weasel`; as with the
Moon demonstration, that is a post-load session-lifetime limitation rather
than a destination-selection failure.

## Durable Evidence

`captures/rpcs3/mars/20260815-exclusion-zone-local-authority/` contains:

- `exclusion-zone-launch-card.png`, SHA-256
  `f8453fd89ba23571fd292cbad66f6667f428148605592698b3827c1f663476dd`;
- `mars-flyin.png`, SHA-256
  `d72ff6fe04f20b9cc07d87371ce29354b805cb2e7618109f074ae4e9f9c4a191`;
- `main-bap.jsonl`, SHA-256
  `5a8656c9812b40b3a49886b12fda24823c6081648058985c8a08c51c6a71f6fb`;
- `activity-bap.jsonl`, SHA-256
  `245e95dc55292e6b0563a88640675ac245a2fd1457d586e27f8018178e41dd9e`.

## Current Boundary

Mars destination loading is proven server-side. The remaining work is to keep
the activity replay aligned beyond the fly-in (or replace its finite captured
tail with generated state) so the client reaches and remains in a playable HUD
session.
