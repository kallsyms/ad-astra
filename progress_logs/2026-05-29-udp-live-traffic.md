# 2026-05-29 UDP Live Traffic RE

Sources:

- `captures/ps3/traffic/20260529-001245/traffic.pcap`
- `captures/ps3/traffic/20260529-001245/LOG`
- `/tmp/d1-capture-decrypt/20260529-001245/decrypted_bap.jsonl`
- `captures/ps3/traffic/20260528-235922/traffic.pcap`
- `captures/ps3/traffic/20260528-235922/LOG`
- `/tmp/d1-capture-decrypt/20260528-235922/decrypted_bap.jsonl`
- `captures/ps3/traffic/20260529-002037/traffic.pcap`
- `captures/ps3/traffic/20260529-002037/LOG`

Tooling:

- Added protocol-aware summaries to `tools/probe_udp_capture.py`.
- Verification: `python3 -m py_compile tools/probe_udp_capture.py`.

## Host Selection

The UDP world peers are not the BAP TCP hosts. BAP TCP uses `172.97.56.*`, while
the Tower run contacts:

- `66.44.24.102:3074`
- `72.24.209.196:3074`
- one-way candidates `3.237.246.205:3074`, `192.168.18.8:3074`,
  `176.107.26.62:3074`

In `20260529-001245`, server BAP `0x2b ctx=80` at `00:17:37.281` contains the
security/session id `cb270b4d732282da`, private endpoint
`192.168.0.248:3074`, and public endpoint `66.44.24.102:3074`. UDP starts to
`66.44.24.102:3074` at `00:17:37.391`.

In `20260528-235922`, server BAP `0x2b ctx=162` at `00:11:18.105` contains
security/session id `71a4b7e787f071c3`, private endpoint `192.168.1.49:3074`,
and public endpoint `177.227.194.239:5282`. UDP starts at `00:11:18.215`.

The second Tower peer `72.24.209.196:3074` was not found as cleartext in the
decrypted BAP searched so far.

## Clear UDP Wrapper

Tower run `66.44.24.102` summary:

- packets: 7729, bytes: 1614080
- first: `00:17:37.391`, last: `00:20:14.215`
- `0x0d` out / `0x0c` in address-introduction packets
- `0x28` out / `0x29` in probe packets
- `0x01` out / `0x02` in / `0x03` out / `0x04` in setup
- `0x06` data packets with clear tag+sequence header

For `66.44.24.102`, data tags/sequences:

- out tag `1225`, seq `1..2585`
- out tag `4cb6`, seq `1..1272`
- in tag `c964`, seq `1..2564`
- in tag `cbe8`, seq `1..1274`

For `72.24.209.196`, data tags/sequences:

- out tag `bcaa`, seq `1..2333`
- out tag `66a5`, seq `1..975`
- in tag `5e6c`, seq `1..2484`
- in tag `89df`, seq `1..1076`

The common `0x06` lengths in the loaded Tower window are regular and
encrypted-looking: 162-byte outbound packets dominate, with common inbound
lengths around 130, 306, and 322 bytes depending on peer.

## Crypto

The UDP traffic aligns with Demonware bdDTLS/unicast, not BAP TCP crypto.
Relevant 1.24 ELF strings include:

- `demonware_encryption_enabled`
- `bdSecurityID`
- `bdSecurityKey`
- `bdDTLSInit`
- `bdDTLSInitAck`
- `bdDTLSData`
- `HMac Verification failed.`
- `Shared key: %08x ...`
- `SuffixForHMACKey`
- `pk\ecc\ecc_shared_secret.c`

Ghidra anchors found useful functions around:

- `FUN_00a5e664`: `bdSecurityID` lookup/logging.
- `FUN_00a7e058`: cookie HMAC verification path.
- `FUN_00a6e058`: HMAC/tag generation around packet construction.

Current inference: BAP `0x2b` provides a bd security/session record, including
the `bdSecurityID`, but the actual `bdSecurityKey` and per-peer shared key need
the bdDTLS key schedule. Existing SignOn/BAP token-pair capture is not enough to
decrypt UDP `0x06` payloads by itself.

Follow-up RE on the 1.24 `EBOOT.elf` confirmed the basic bdDTLS dispatch and
key schedule:

- `FUN_00a6cacc` is the clear bdDTLS packet dispatcher. Type `0x01` routes to
  `0x00a6c958`, type `0x02` to `0x00a6a2b8`, type `0x03` to `0x00a6b2f0`,
  type `0x04` to `0x00a69b94`, and type `0x06` to `0x00a6aa04`.
- `0x01` is `bdDTLSInit`: common 8-byte header, a 2-byte local tag, then the
  8-byte `bdSecurityID`.
- `0x03` is `bdDTLSCookieEcho`. It serializes the association/cookie fields
  plus a 100-byte client ECC public key exported by `FUN_00c6b824`.
- `0x02` is the init-ack step. It carries the peer tag/cookie material that the
  client echoes back in `0x03`.
- `0x04` is the cookie-ack step. It is shaped as a common header, a 100-byte
  peer ECC public key, then the 8-byte `bdSecurityID`.
- `FUN_00a68c9c` is the shared-key derivation routine reached from both cookie
  echo and cookie ack handling. It looks up the `bdSecurityKey` by
  `bdSecurityID`, imports the peer public key, calls the ECC shared-secret path
  (`FUN_00c6b958`, wrapping libtomcrypt ECC import/shared-secret functions),
  then derives cipher/HMAC material using the suffix strings `cypherKeySuffix`
  and `SuffixForHMACKey`.
- `FUN_00a6e058` builds encrypted `0x06` data. It pads/encrypts the data area,
  calls `FUN_00a6de7c` for the per-packet cipher input, and calls
  `FUN_00a6db90` for the 8-byte HMAC/tag.

This changes the offline-decrypt assumption: retail P2P captures expose both
public keys but not either ECC private key. The BAP sign-on/token material plus
`bdSecurityKey` is not sufficient for post-fact UDP decrypt unless we also log a
client/peer private key or the derived shared key. For a local replacement
server, this is still tractable because the server can choose its own ECC
private key and derive the same material from the client's `0x03` public key.

The likely `bdSecurityKey` bytes in BAP `0x2b` are the final 16 bytes of the
60-byte endpoint/security record. Examples:

- `20260529-001245` / `cb270b4d732282da` / `66.44.24.102:3074`:
  `41f4a260cc5968903ed83ec371bcc00f`
- `20260528-235922` / `71a4b7e787f071c3` / `177.227.194.239:5282`:
  `7c0c03f997a52c701c4f887950639c08`

This key offset is inferred from the repeated `0x2b` record layout and still
needs runtime confirmation against the client's key-map insert/lookup path.

## Action Correlation

The available action timestamps do not yet identify movement/action UDP:

- `20260528-235922` has no UDP packets around first movement, crouch, sprint,
  shot, melee, reload, or jump. The intro mission is likely local/offline-like
  for these events.
- `20260529-002037` has no live world UDP around Zavala/Banshee/Eververse/emote
  timestamps; it only shows DNS/multicast/NAT discovery.
- `20260529-001245` has heavy Tower UDP after launch, but no clean logged
  per-action windows after landing.

Next useful capture: load Tower, stand still 20-30 seconds, then perform one
isolated action every 10 seconds: walk, sprint, jump, crouch, emote, fire if
possible, interact with an NPC. Keep the same capture running so sequence deltas
can be compared within one bdDTLS session.
