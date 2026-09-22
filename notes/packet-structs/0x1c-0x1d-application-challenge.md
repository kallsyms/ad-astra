# 0x1c/0x1d Application Challenge

## Current model

These messages have a BE32 body length followed by an authenticated encrypted
record. The server challenge uses an IV, AES-CBC ciphertext with PKCS#7 padding,
and a MAC. `internal/bapwire` owns the shared record sealing implementation.
The outer `ApplicationChallenge` and `ApplicationChallengeResponse` wrappers in
`v2/internal/bap/packets.go` still preserve opaque encrypted bodies and validate
lengths.

The reconstructed server plaintext is a protobuf request represented by
`bapwire.ApplicationMemoryChallenge`:

| Field | Wire type | Current interpretation |
| --- | --- | --- |
| 1 | Varint | Challenge kind (observed 2) |
| 2 | Varint | Nonce/request value |
| 3 | Length-delimited | Parameters: unknown field 1, length, unknown field 3, unknown field 4 |
| 5 | Length-delimited | Memory range: address and length |

The May 28 reference requests address `0x18511c`, length 11775. The Venus
reference in `captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`,
frame 13911, requests `0x51e720`, length 384. The former is regenerated using
its historical envelope values for the legacy replay path; v2 seals the latter
with current SignOn token keys and a fresh IV. Reconstructing the request does
not remove the surrounding activity-state requirements or prove every possible
challenge kind.

These inner boundaries are grounded in authenticated capture decryption and
protobuf parsing. A fresh Ghidra inspection at the formerly cited `007c3784`
did not confirm a challenge parser in the current 1.24 project, so that old
address is not evidence for the plaintext field meanings. Some parameter
semantics remain unknown; no speculative meanings were assigned to them.

## Observed Captures

| Capture | Direction | Context | Payload length | Prefix | Evidence |
| --- | --- | ---: | ---: | --- | --- |
| `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`, frame order `557` | server `0x1c` | `12` | `68` | `00000040` | 64-byte challenge body follows the prefix. |
| `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`, frame order `559` | client `0x1d` | `32` | `68` | `00000040` | 64-byte response body follows the prefix. |
| `captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`, frame order `3822` | server `0x1c` | `177` | `84` | `00000050` | 80-byte challenge body follows the prefix; this is the reference reproduced by `noPeerApplicationChallengeFrame20260528`. |
| `captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`, frame order `3824` | client `0x1d` | `168` | `84` | `00000050` | 80-byte response body follows the prefix. |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `11462` | server `0x1c` | `62` | `84` | `00000050` | `000000502f03f54e...f9979669c8af783b`. |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `11464` | client `0x1d` | `138` | `84` | `00000050` | `00000050000000006a193e00...f107df0d0163400f`. |

Tracked-corpus scan counts for decrypted captures under `captures/ps3/traffic`
show one 68-byte server/client pair and four 84-byte server/client pairs. The
three required captures include the May 29 84-byte pair; the June 8 and June 9
required captures do not contain `0x1c/0x1d`.

## Replay constraints and verification

The legacy replay path selects endpoint exchanges containing a server `0x1c`
and queues the subsequent client `0x1d` exchange. Generic replay promotion
still excludes standalone challenges. The May 29 server context 62 and client
context 138 demonstrate that the response is a separate client request, not a
same-context RPC reply.

Forcing the later `0x10 -> 0x11 + 0x1c` branch previously caused the client to
close without `0x1d`; this remains historical evidence about the surrounding
state, not a reason to preserve a hardcoded ciphertext template. See
`progress_logs/2026-05-30-tower-load.md`.

One-off checks authenticated/decrypted the May 28 reference and reproduced its
84 encrypted bytes exactly. The v2 29-byte plaintext also matched exactly.
Those temporary full-payload assertions were removed after passing. See
`notes/embedded-payload-layouts.md` and
`progress_logs/2026-09-21-embedded-payload-reconstruction.md`.
