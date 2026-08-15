# Venus Mission Load Resume — 2026-08-06

## Scope And Recovery

Work resumed from the preserved snapshot branch
`research/venus-mission-load-20260802-snapshot` at commit `70f2c6d`. The main
worktree contained unrelated current work, so all Venus changes and runs used
the dedicated worktree `.d1/venus-mission-worktree` and the custom RPCS3 build
required by `AGENTS.md`.

The prior durable history is
`progress_logs/2026-07-31-venus-mission-load.md`, especially its final
cross-activity peer-prep addendum. Hardware ground truth remains
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`.

## Reconstructed Hardware Boundary

Hardware emits the same exact 13-byte kind-`0x15` authority on the primary and
world activity sockets at frames `14094` and `14095`. The world socket also
sends a kind-`0x06` state request. The response families are role-specific:

```text
primary: 0b/1769, 01/342, 02/5
world:   05/47, 0b/29, 01/195, 02/5
```

Hardware sends the primary head about `+137 ms`, the primary tail at about
`+434 ms`, and the world batch about `11 ms` after the primary tail. The
peer-prep response's embedded peer record is byte-for-byte equal across all 60
bytes to the peer record the hardware client published earlier; this is an
echo/projection boundary, not a response-owned partial membership record.

## Server Changes

The experimental `-venus-peer-reservation-sequence` path now:

- avoids waiting on early primary heartbeats before a world-secondary socket
  exists;
- arms peer prep from the late world sensor and can also prepare it lazily at
  native authority;
- claims the primary and world responses independently and sends each family
  on its matching TCP session;
- projects the complete live 60-byte peer record into peer-prep rows, while
  leaving ordinary membership projection's response-owned bytes `32:44`
  unchanged;
- accepts both compact `43/20` and expanded `56/90` late-prelude sensor shapes;
- recognizes the first post-authority world kind-`0x06` semantically rather
  than requiring hardware's 126-byte body (live bodies varied through 43, 57,
  64, 85, 112, and 126 bytes);
- keeps the world read loop free after its authority request and reserves the
  response asynchronously;
- gates the world response on primary-tail completion, with a context-aware
  completion signal;
- uses the already established local `148 ms` head-to-tail interval in the
  final diagnostic configuration, then preserves the hardware `11 ms`
  tail-to-world interval.

Focused tests cover the role claims, early-heartbeat guard, late-sensor shapes,
native state-request shapes, full peer-record rewrite, response planning, and
primary-tail barrier. `go test ./v2/internal/bap` passes.

## Live Runs

Local run directories below are ignored evidence under `.d1/runlogs/`; the
hardware capture and this log are the durable anchors.

- `resume150` through `resume160` rebuilt the snapshot path and separated the
  primary/world authority responses. `resume160` put the exact native
  authorities about 2 ms apart, but a live 43-byte world state request missed
  the old 126-byte matcher and the deadline response arrived too late.
- `resume161` and `resume162` were invalid controls for the experimental path
  because the server was accidentally started without
  `-venus-peer-reservation-sequence`. They followed the older mission-host
  retry/baboon branch and are not protocol verdicts.
- `resume163` enabled the flag but exposed an expanded `56/90` late sensor; the
  narrow compact matcher missed it. `resume164` accepted that form and restored
  exact authority, but a hardware-relative world deadline raced ahead of the
  native request when the two local authority sockets were skewed.
- `resume165` extended the fallback deadline to 1.2 seconds. Live post-authority
  kind-`0x06` bodies were 85 and 64 bytes rather than 126, proving body length
  was not the phase discriminator.
- `resume166-first-post-authority-state` used the authority latch plus the first
  world kind-`0x06`. It answered the 64-byte request with the intended four-row
  batch. The batch landed between the primary head and tail; the client
  immediately emitted world `0x20/0x19` and returned `porpoise`.
- `resume167-primary-tail-before-world` held the world response for the primary
  tail. With captured pacing, the client closed at about `+448 ms` from the
  world request just as the primary tail write began, so neither the tail nor
  world batch completed.
- `resume168-early-ordered-world` shortened the second primary delay by 22 ms,
  but the close window moved to about `+415 ms`; captured timing was not a
  stable local acceptance window.
- `resume169-ordered-fast-tail` used the local 148 ms completion interval. This
  is the clean final boundary: primary head, primary `01/02` tail, and the four
  world rows were all written successfully, with the world batch 12 ms after
  the tail. Immediately after the primary tail—and before the world batch—the
  client sent primary kind `0x20`, heartbeat `0x25`, and peer-leave `0x0e`.
  After the world batch it sent world `0x20/0x19`. No fourth activity socket or
  world UDP appeared, and the UI returned `porpoise`.

## Payload-Diff Result

The successful `resume169` primary head has only 41 differing bytes versus
hardware frame `14098`:

- 4 bytes in the live outer service-token variant;
- 8 bytes in the embedded live world-token variant;
- 29 non-equal bytes inside the exact projected 60-byte live peer record.

The remaining bytes are identical. Each primary tail row differs from hardware
only in the four live outer-token bytes. The exact peer record is intentional:
hardware likewise echoes all 60 bytes of its client's prior record. This rules
out accidental fixture drift and the earlier partial peer-record rewrite as
the remaining explanation.

## Current Boundary

There is still no playable Venus load. Timing, post-authority body length,
per-role routing, token projection, and complete peer-record projection are no
longer the primary unknowns. The client deliberately chooses its
`0x20`/heartbeat/peer-leave branch as soon as the primary tail commits, before
it can observe the world batch 11–12 ms later. The next investigation should
identify the earlier peer/reservation state which makes retail defer that
decision and continue with primary `0x24/0x15` and world `0x15` after frame
`14106`. Another raw response mixture, ordinal trigger, or captured-delay A/B
would repeat live-negative work already recorded here and in the July 31 log.

## 2026-08-10 Addendum: First RPCS3 Venus World Load

Work resumed in the same snapshot worktree and kept the experimental
`-venus-peer-reservation-sequence` path. The missing reservation action was an
inbound peer simulation on the world UDP listener. v2 now consumes the live
60-byte peer record published by BAP, waits for the retail-relative install
window, sends the Venus peer-introduction packet and five captured-shape probes,
then initiates bdDTLS with the live security ID/key. The full client-side
Init/InitAck/CookieEcho/CookieAck exchange completes against unpatched RPCS3.

The decisive crypto reconstruction is:

- use the final 16 bytes of the live peer record as `bdSecurityKey`;
- use the local P-224 private key and client public key for the 28-byte shared
  secret;
- reproduce the client's 64-byte overwrite-buffer KDF with NUL-terminated
  suffix storage;
- hash cipher/HMAC key buffers with Tiger;
- authenticate with the recovered Demonware Murmur-HMAC variant; and
- build the CBC IV from Tiger over little-endian sequence plus big-endian tag.

The first correct client responder plaintexts were
`c6000c0000000000000c4540` and
`cd0018cb270b4d732282da4134b404be8e49ba10`. The run also established two
important transport requirements from the hardware pcap: pace the initial
48- and 196-byte initiator payloads by about 33 ms, and ignore rather than
replay them on a duplicate CookieAck.

Run directory
`.d1/runlogs/venus-mission-20260810-resume227-nul-paced` is the clean positive.
With the two paced initial packets and one recovered 48-byte control repeat at
peer sequence 3, RPCS3 rendered the Guardian view on Venus with radar, reticle,
ammo HUD, and the `Super Charged` tutorial. The durable screenshot is
`captures/rpcs3/venus/20260810-ishtar-venus-world-hud.png`, SHA-256
`f6d812e7ff346346902867d4cfb41b10612419c2a3a1d1206a90031acdb0cd78`.
This is the first demonstrated local Venus world load.

It is still transient. The final current implementation deliberately stops
after that control repeat because hardware's peer sequence 3 has a distinct
56-byte plaintext that is not yet recovered. The client closes its activity
session and returns `baboon` after roughly 15 seconds. A diagnostic follow-up
sent the unrelated recovered 242-byte local state payload after client sequence
3 and then alternated 48/196-byte templates. It produced valid authenticated
traffic through client sequence 57, proving that transport, tags, sequence IVs,
HMAC, and bidirectional encryption remain correct, but it still timed out and
did not improve the render. That artificial loop was removed from the final
branch. The next work is to recover/model the retail 56-byte transition and
subsequent compact ack/replication payloads, not to reopen the earlier BAP
reservation ordering investigation.
