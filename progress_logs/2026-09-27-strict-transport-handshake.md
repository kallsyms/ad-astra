# 2026-09-27 strict transport and handshake review

Scope: remaining-review groups 3/4 only. No game runtime, deployment, commit,
or push. Prior correctness/account changes are preserved. Starting remote
checkout `a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-correctness-account`
was copied to `check-strict-transport`; baseline manifest is
`e8809129e8d4c2697aface580259030965814e5cc392a9ff672391e681663c97`.

## Strict codec checkpoint

Live `decryptData` and offline `DecodeCapturedP2P` now share
`internal/stunwire.DecodeBDDTLSData`: one established key derivation, native
Murmur MAC input, Tiger sequence/tag IV, bounded framing, and byte-1 padding.
Removed live research candidate scanning, plaintext scoring, and fallback.
Native serialize `0x00b5a97c` also revealed that the existing sender's zero
padding was wrong; the shared sender now uses byte 1. Its output is independently
checked against the entire hardware corpus, not just a round trip.

The native MAC excludes the tag. Endpoint/tag session routing remains required;
a full-block ciphertext has no padding with which to detect an altered IV.
Tests cover opaque zeros including full blocks, malformed framing, bad MAC,
invalid keys, authenticated invalid lengths/padding, encoder bounds, and live
wrong endpoint/unknown tag/other-session tag rejection.

- Focused `go test ./internal/stunwire ./v2/internal/stun`: passed remotely.
- Hardware `captures/ps3/traffic/20260911-214510/traffic.pcap`: all **13,659**
  packets authenticate and decrypt identically to the old strict export.
- Full decoded JSONL SHA256:
  `f56eabc0bb8fdf8a3c3ad6c940f529071948e8a5c10d400ebbb9e456884f5677`.
- One-off private audit calls the live session decrypt and encrypt methods:
  all **13,659** packets re-encode byte exactly, including **3,738** full-block
  plaintexts. Four key-session/directional streams (6,442 / 7,197 / 17 / 3)
  share two endpoint directions. No shape criterion is used.
- Audit initially used current sequence instead of prior send sequence, then
  corrected the harness's `encryptData` pre-increment setup. It also initially
  counted endpoints rather than key-session directions. Neither required a
  production correction.
- Audit source/results and full exports stay ignored in the owned workspace;
  no permanent corpus-golden test was added.
- Codec source checkpoint:
  `captures/ps3/analysis/20260927-strict-transport/codec-source-manifest.json`,
  SHA256 `ea5c7c39074981ad9d638ba00218f2af159945d261ba1a610729f15ef43ea66f`.

## Private prerequisite cleanup

The session-key log unexpectedly was tracked. It was copied, hash verified,
then removed from the working tree's tracked path, with a narrow `.gitignore`
entry. Git history was not rewritten. Private prerequisite now:
`.d1/runlogs/strict-transport-20260927/retail-20260911-session-keys.bin`, SHA256
`f22b7d65cb7559a1710270661fbe0e53700b835c1992676bc4ac273b1f3d9170`.
Names-only search found no other binary keylogs tracked; other matching names
are patch-provenance JSON manifests, retained. No key bytes were logged.

## Native handshake investigation (in progress)

Owned read-only headless Ghidra on a7950x uses
`/dev/shm/d1-guardian-ship-re-20260927/project`, project `destiny`,
`EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Only owned `d1-transport-re-20260927` containers are created, `--rm`, read-only
project mode; unrelated containers and host registration settings are untouched.

Known anchors: key derivation `0x00b55430`, IV `0x00b5a7a0`, send padding
`0x00b5a97c`. CookieAck receive is `0x00b563bc`: decode, compare local tag at
association `+0x1262`, require state 2, derive keys, then set state 3; state 3
recognizes duplicate acknowledgement without another derivation. CookieEcho
receive containing the three other KDF callsites begins `0x00b57b80`.
Initial decompiles started at interior callsites; these were discarded and the
real function prologues recovered before interpreting parameters/state.

Pending: native cookie construction/validation, tag/private-key ownership,
CookieEcho common-address suffix, native retry/pump timing, and application
control response state. No broad handshake edit yet. The old synthetic
48-byte OpenPayload has no established native meaning. The hardware corpus
contains four 56-byte plaintexts with kind 5 / native size 52, matching the
existing typed ConnectResponse descriptor; whole-packet parsing and transaction
relationships are the next check, not a full-replication claim.

### Native/corpus follow-up

`0x00b5505c` is `checkCookieValidity` (native diagnostic string): accepts
cookie age below 60 seconds, checks peer address, then verifies cookie HMAC
via `0x00b59638`. The timestamp is the InitAck wire word at +0x08, replacing
the old unexplained constant 3. `0x00b5a040` decodes five uint16 values after
the 16-byte MAC. The constructor/tie-tag and MAC-input details are still under
review before changing production generation.

Whole typed parsing and byte re-encoding of all four corpus 56-byte packets
succeeded: frames 508, 518, 12944, 12955. Each is ConnectResponse kind 5 with
native size 52. Its first two uint32s equal the recipient's preceding
ConnectRequest pair; its second pair equals the sender's preceding request;
its full address equals the sender's request address. The audit filters by
message kind as well as length; other 48-byte world packets are not assumed
to be connection requests. This is control-state evidence, not replication.

### MAC-input terminology correction

The earlier checkpoint text saying the routing tag is excluded was incorrect.
Direct helper inspection and the byte-exact corpus show MAC input is
`packet[:8] + packet[16:]`: the routing tag IS included; only the eight-byte
authentication tag (MAC) is omitted. The ambiguous helper name was replaced
with `BDDTLSAuthenticationInput`; current comments/tests are corrected.
Endpoint/tag selection remains independent ownership enforcement.

## Completed handshake/control implementation and final checks

This addendum supersedes the earlier pending/no-handshake-edit checkpoint.
The shared typed layouts now own Init, InitAck, CookieEcho, CookieAck and the
31-byte common address. Live session setup uses fresh P224 key material,
nonzero session tags and opaque random cookies; no historical private scalar,
cookie, timestamp constant or seven-byte address tail remains. Common-address
conversion preserves the current 36-byte PeerAddress's shared first 31 bytes.
Independent clear CookieEcho frames 501, 12937 and 15881 match the same
sender's decoded control address in those 31 bytes; the remaining five control
bytes are not renamed or discarded.

Native anchors in the verified ELF above:

- `0x00b5a040` InitAck parse / `0x00b59bcc` constructor: header, timestamp,
  16-byte cookie, Init/local/peer/local-tie/peer-tie tags, endpoint, security ID.
- `0x00b58cfc` response construction: initial ties zero; established restart
  creates a fresh tag and retains prior tags as ties. Getters
  `0x00b595c8/0x00b595d0/0x00b595d8/0x00b595e0` distinguish those roles.
- `0x00b56b10` InitAck receive copies its envelope opaquely before Echo;
  `0x00b54920` parses the exact 199-byte Echo.
- `0x00b27948/0x00b28214` common-address serialize/parse; constructor
  `0x00b27b24` initializes its last six bytes to zero and final value to 1.
  No proven machine-ID/NAT-type naming is assigned to these fields.
- `0x00b5505c` cookie validity checks age below 60s, endpoint and cookie MAC;
  `0x00b5998c/0x00b59638` sign/verify. Native inputs include timestamp, five
  tags and endpoint. The exact native stateless HMAC configuration remains
  unreconstructed. Our stateful server instead compares a fresh opaque issued
  challenge in constant time and validates its entire saved envelope, endpoint,
  security ID, tags and expiry. This deliberately does not claim native cookie
  HMAC parity. The client opaquely echoes the cookie and issuer clock.
- `0x00b56048/0x00b5686c` Init/Echo counters allow six total sends;
  `0x00b56d7c` pump retries each pending phase after one second.
  Capture-derived 631/202/1400/267/1469ms spacings and 33ms initial-data gap
  are deleted. Passive QoS responses remain; measurement probe traffic is not
  a prerequisite of the bdDTLS state machine.

The per-association loop owns an epoch, sends under the session lock and stops
on cancellation, replacement or admission retirement. New Init alone cannot
replace an established key. Validated restart changes key/tag/send sequence
atomically; application transaction IDs survive transport rekey. Duplicate
Echo/Ack does not reset keys, sequence or emit initial data again. Crossed
handshake completion retires the old initiator loop. There are no cached old
ciphertext queues. The timer path also detects an already-sent Echo transition
before a delayed notification, resets its deadline and does not immediately
retransmit from the old Init timer.

Synthetic 48-byte Open, ordinal Ack/AckPair/Ready builders and sequence-driven
response state were removed. The actual 56-byte ConnectResponse is generated
from both current request pairs and the sender address. Incoming-only endpoints
create the required reciprocal connection transaction without inventing an
outgoing join. Duplicate/reordered requests and wrong/stale response pairs or
addresses are covered. **Compact six-byte data-plane acknowledgements,
reliable-channel state and full world replication remain unsupported.** The
new control reply cannot be cited as successful world admission or a Venus
playability pass. No PS3/emulator run occurred in this lane; a focused current
client transport trial remains the dynamic validation boundary.

Meaningful tests cover authenticated opaque blocks, malformed crypto/framing,
endpoint/tag ownership, cookie tamper/freshness/expiry, bad public keys,
duplicates, established restart and stale encrypted packets, real UDP
four-message exchange plus both sides' typed control messages, one-loop
ownership/cancellation, crossed Init and virtual-time six-send exhaustion. The
old-Init-deadline test dispatches a real InitAck while delaying its notification
and verifies that no extra Echo is sent before the retry interval. Its first
harness setup omitted the initiator role flag and correctly failed the tag/role
guard; setting that prerequisite made the intended timing regression execute.

Final exact source is 1,147 present files (tracked plus untracked, with deletions)
in `a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-strict-transport`.
Manifest `source-strict-transport-final-manifest.json` SHA256:
`057b9f6b3469b9810d4cc9ff3d1e6beb8434f3cc952c5e597f48bb1af6cfc79a`.
Archive `source-strict-transport-final.tar.gz` SHA256:
`19b24887d7dcc4f7d76d29c9b76bd2b8a603ee08d66dc1464ec3158f8737cb52`.
The earlier 9a5ab437 snapshot passed full Go but staticcheck caught three obsolete
helpers left by the deletion; they were removed and all checks rerun. Seven
owned AppleDouble transfer sidecars were identified by magic and removed from
the isolated checkout before exact-source verification; no fixtures were pruned.

Final commands on that exact source all pass:

```
go test ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go test -race ./internal/stunwire ./v2/internal/stun
```

All present source Go files are gofmt-clean. Full tests retain independent
capture/progress fixtures in the test checkout. PostgreSQL/UI checks were not
repeated for this protocol-only lane; prior account-lane checks remain scoped
there. Final private one-off audit again exercises live session decode/encode
on all 13,659 packets and removes its temporary package test afterward.

Heavy logs and source archives remain in the owned a3950x workspace. Read-only
native stdout/decompile logs were archived there under
`strict-transport-private/evidence/native-transport-logs.tar.gz`; an initial
attempt to include root-owned duplicate Ghidra log files encountered permissions,
so the final archive contains the complete readable stdout logs only. No
project permission or unrelated container was changed. All owned read-only
Ghidra jobs have completed and their `--rm` container is absent. No server,
client, assist, controller or host registration was started/modified. No commit,
push or deploy. Compact final hashes/check receipts are in
`captures/ps3/analysis/20260927-strict-transport/final-summary.json`.
