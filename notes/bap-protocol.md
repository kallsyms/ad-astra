# BAP Protocol Notes

These notes consolidate the stable BAP findings from the chronological progress
log. Addresses are Ghidra virtual addresses from the PS3 `EBOOT.elf`.

## Current Model

The missing account/profile/character data is not delivered by the early HTTPS
SignOn response, bdAuth, `/m`, Demonware 210 type-4 lobby ready, or Demonware
210 type-2 outer lobby pushes.

The likely path is:

```text
BAP socket/server message
  -> decoded BAP header/payload
  -> 0x0051bdf4 network push handler
  -> 0x00824d18 queues simulation event type 0x12
  -> 0x00824f60 applies event
  -> BAP state/parser handlers
  -> raw message queue
  -> 0x00262a80 registered raw-message dispatcher
```

The later boot stages need raw registered messages `0x1d` and `0x1e`, plus
selected character/activity data, before the character-list path can become
valid.

## Character-List Lobby Tasks

The black-spinner character-list path also uses Demonware lobby service `0x8a`,
but current evidence says those tasks are downstream checks of local profile
state, not the primary source of character data.

Task `0x8a/1` starts from:

```text
FUN_00bb8e68 -> FUN_00a26de4(..., slot+0x5a0, slot+0x868)
             -> FUN_00a35d0c(task, slot+0x868, 1)
```

Its response output object is the small 0x0c-byte object at `slot+0x868`, which
deserializes one 8-byte blob. In a Demonware type-5 completion payload, the
first typed UInt32 is a result count. A zero result count makes the client skip
output-object deserialization.

Task `0x8a/9` is emitted by the character-list UI/status helper after local
entry data exists. `_opd_FUN_003292f4` copies six qwords from the render-list
entry, but the task object serializer sends only:

```text
FUN_00a21964(buffer, object+0x08)  # UInt64 handle, copied from the sixth qword
FUN_00a21a24(buffer, object+0x10)  # timestamp/int from FUN_0088a70c()
```

Task `0x8a/9` has no known output deserializer attached in this path, so the
server currently returns an empty-result completion. Changing the task-9 handle
from zero to one proves the local entry writer affects the request, but does not
by itself make the character list visible.

With the stage-35 final handoff restored after UI/render registration, the same
task `0x8a/9` request is reissued continuously with handle `6`. This suggests
the task is part of a downstream character-list/status loop after local record
creation, while the remaining blocker is probably the stage-35 handoff consumer
or the richer profile/activity state that should stop the loop.

## BAP Push Handler

`0x0051bdf4` is the live network push handler. ABI:

```text
r4 = pointer to 0x84-byte decoded BAP header/message metadata
r5 = pointer to { u32 payload_len, u32 payload_ptr }
```

It reads `lhz header+0` as the BAP message id, validates the parser/state
tables, caps payloads at `0x20000`, and queues simulation event type `0x12`.

Known BAP state IDs in the push table:

```text
6, 8, 9, 0x14, 0x1b, 0x1c, 0x64, 0x7b, 0x7c, 0xa0, 0xa1, 0x12d
```

Runtime table `0x017601f8` points at the concrete state objects. The lookup
helper `0x0051c174(id)` walks this 12-entry table and calls each object's
slot-0 id method:

```text
id 0x7b  state handler 0x0051ca08
id 0x7c  state handler 0x0051ca30
id 9     state handler 0x0051c2e0
id 0x1b  state handler 0x0051c554
id 0xa0  no-op success handler
id 0xa1  state handler 0x0051c3b8
id 0x64  state handler 0x0051c5a4
id 6     no-op success handler
id 8     state handler 0x0051c31c
id 0x12d state handler 0x0051ca78
id 0x14  state handler 0x0051cbe0
id 0x1c  state handler 0x003d7e94
```

Direct BAP id `0x1d` is not the raw registered-message `0x1d` below. The parser
table has an entry for BAP `0x1d`, but the BAP push state table does not include
that id.

Interesting handlers:

```text
id 9    -> 0x0051c2e0 -> 0x00305484
          uses parsed byte 0, u64 at +1, u32 at +9, then updates selected
          account record state through 0x0042a498.

id 0x1b -> 0x0051c554 -> 0x00305510
          copies a string/buffer into account manager +0x640 and notifies the
          profile subsystem through 0x00313c70.

id 0x64 -> 0x0051c5a4
          checks BAP connection state through 0x00414540 and can send a local
          update through 0x00414da4 when state is 3.

id 0x7b -> 0x0051ca08 -> 0x0051c7ec
          parses a list of activity/investment-style records and calls
          0x0041b75c / 0x0041b8c0.

id 0x12d -> 0x0051ca78
           consumes a 0x80-byte parsed structure and calls character/activity
           selection helpers including 0x0028c838, 0x00314d88, and 0x00318780.
```

## Parser Table Notes

`0x0041501c(id)` indexes the parser table at `0x0175fba8`. Runtime table reads
show that `0x12d` has its own parser object and vtable entry:

```text
id 0x12d parser 0x01906844 vt 0x012b98d0
  slot0 -> 0x00416b24 returns id 0x12d
  slot1 -> 0x000c7be0 returns 4
  slot2 -> 0x0007de30 returns 0
  slot3 -> 0x00416b2c payload parser/decoder
```

By contrast, candidate wrapper id `0x11` has a fixed 16-byte parser:

```text
id 0x11 parser 0x0190685c vt 0x012b9970
  slot0 -> 0x00416e7c returns id 0x11
  slot1 -> 0x00025e98 returns 2
  slot2 -> 0x00416e84 copies 16 bytes
  slot3 -> 0x00416f14
```

The first runtime `0x0011/0x12d` wrapper trials both failed the BAP connection
with state/result `8` and error `0x12`. That makes direct encrypted BAP pushes
using ids such as `0x12d`, `0x1b`, `9`, and `0x7b` the stronger next hypothesis
than wrapping those ids inside `0x0011`.

`0x7b` is a structured list, not a plain count-only payload. A four-byte zero
count fails because the parser requires at least one record. The next valid
minimal shape is:

```text
u32be record_count = 1
record:
  u32be record_id
  u64be record_key
  s32be record_index
  u8    flags
  u32be child_count    # unaligned; starts immediately after flags
```

Current experimental payloads:

```text
direct-7b-one-zero:
00000001000000000000000000000000000000000000000000

direct-7b-one-account:
00000001000000010000000000000001000000000000000000
```

For type4/class2 children, the child header token is `0x264e4bef`. The
descriptor handle/checksum `0x80801732` is used to resolve the schema object,
but sending it as the child header makes `0x0041b928` return `-1`. The current
minimal accepted child row is:

```text
parent record:
  record_id    = 4
  record_key   = 1
  sequence     = 1 for the child delta trial
  flags        = 0 for delta, 1 for snapshot/promotion
  child_count  = 1

child record:
  child_type   = 0x264e4bef
  child_key    = 1
  child_len    = 9
  child_body   = 80 00 00 00 00 00 00 00 80
```

Runtime markers showed this reaches the schema decoder and writes row0 key `1`
at the corrected type4/class2 row base:

```text
table = *(u32*)0x019068c4
desc  = table + 0x2a4e0
rows  = table + 0x2298 + *(u32*)(desc + 0x00)
```

The decoded type4/class2 schema root is a five-field row with stride `0x78`:

```text
schema root 0x00f89c68, token 0x80801732

field 0: off 0x00, type 6/u64, present, bits 64, bias 0
field 1: off 0x08, type 1/nested 0x80801920, present
field 2: off 0x18, type 1/nested 0x80801711, present
field 3: off 0x24, type 4/s16-ish, present, bits 16, bias 0x8000
field 4: off 0x28, type 1/nested 0x80801846, present
```

The bitstream is sequential. For each present-gated field, emit a one-bit
presence flag; if set, emit that field's scalar bits or recursively emit the
nested schema. The field descriptor bit offsets are for the client's internal
presence mask, not absolute wire positions.

Nested schemas used by the current trial:

```text
0x80801920 @ 0x01061a34, stride 0x10
  field 0: off 0x00, type 6/u64, no presence, bits 64, bias 0
  field 1: off 0x08, type 3/u8-ish, no presence, bits 2, bias 1

0x80801711 @ 0x00fdf980, stride 0x0c
  field 0: off 0x00, type 5/u32, present, bits 32, bias 0x80000000
  field 1: off 0x04, type 5/u32, present, bits 32, bias 0x80000000
  field 2: off 0x08, type 4/s16-ish, present, bits 16, bias 0x8000

0x80801846 @ 0x01034680, stride 0x50
  field 0: off 0x00, type 1/nested 0x8080176b, present
  field 1: off 0x10, type 1/nested 0x80804629, present
  field 2: off 0x20, type 4/s16-ish, present, bits 16, bias 0x8000
  field 3: off 0x22, type 1/nested 0x808043c6, present
  field 4: off 0x46, type 1/nested 0x8080405e, present
  field 5: off 0x4e, type 7/u8-ish, present, bits 8, bias 0
```

Server mode `direct-bootstrap-valid-14bind-7b4-childschema-full-delta` encodes
all known scalar-friendly fields with value `1` and omits the still-unknown
nested leaves under `0x80801846`. Runtime accepted the row and produced:

```text
row0:
00000000 00000001 00000000 00000001
01000000 00000000 00000001 00000001
00010000 00010000 00000000 00000000
...
```

This is progress over the minimal key row, but it still leaves the game in the
black-screen stage loop rather than character select.

Later stage-35 diagnostics showed the scalar type4/class2 row is not enough to
populate the character-list render object. The render helper expects profile
slot 1's `profile+0x10` object to have selected/list fields and a list bitmask:

```text
profile+0x18 != -1
profile+0x20 != -1
profile+0x5d14 == profile+0x20
profile+0x10+0x1cf4 has at least one bit set
profile+0x10+0x1cf8 + index*0xe0 contains the rendered entry
```

`--patch-stage35-render-seed-list` can synthesize these fields and make the
stage-35 render helper return `1`, but the real server-side fix likely needs a
BAP/profile-list payload that reaches the client helpers around `0x00802650`
and `0x00805288`, which populate slot/list records from structured profile
data. Later trials with the forced mode-7 frontend attach gates present showed
`DAT_01a04c8b` set, mode `7`, and `FUN_00819534()` returning true while the
screen still stayed on the black spinner. Treat frontend attach as necessary
but not sufficient; stage 35 still does not hand off to a visible character
list after render/task completion.

`0x12d` is a compact/parser-specific mode payload. The current parser-valid
mode-4 trial payload is 0x74 bytes, all zero except:

```text
raw payload +0x18 u16be = 0x0024
raw payload +0x6a u16be = 0x0004
```

## BAP Connection Manager

Global and layout:

```text
init:    0x007c6110 / 0x007c613c
global:  0x019e6e3c
size:    0x79e8
entries: 4 entries, 0x1e78 bytes each
ctor:    0x007c24d4
setup:   0x007c2720
```

`0x007c2720(entry, connection_id, context)` stores:

```text
entry+0x1114 = connection id
entry+0x10ec = context
entry+0x10f0 = current state/result, cleared during setup
```

`0x007c3080(entry, mode, envelope)` copies a 0x40-byte connection envelope into
`entry+8` and stores the caller's slot/mode at `entry+4`. It then reads the
low 32 bits of the first eight envelope bytes, effectively the word at
`envelope+4` in the currently observed wrappers:

```text
envelope+4 == 0 or 1 -> 0x007c2e04(entry, 1), then state/result 1 if ok
envelope+4 == 2      -> 0x007c2e04(entry, 3), then state/result 3 if ok
```

`0x007c2e04` is a transition helper used throughout the BAP state machine. It
is not the only state driver. The active tick/switch is at `0x007c5cf4`:

```text
state 1 -> 0x007c5b64: socket setup/bind/connect prep, then state 2 on success
state 2 -> 0x007c5a04: socket readiness/options, then state 4/5/7
state 3 -> 0x007c57c0: queued-message/alternate transition path
state 4 -> 0x007c56a0
state 5 -> 0x007c5588
state 6 -> 0x007c5318
state 7 -> 0x007c5d70 receive/dispatch path
state 8 -> error/closed
```

The state-1 handler `0x007c5b64` is the first confirmed socket setup path. If
the envelope flags byte at `entry+8` has bit `0x02` set, it copies
`entry+0x10` and `entry+0x14` into `entry+0x11d8` and `entry+0x11dc`; these
come from `envelope+0x8` and `envelope+0xc`. Otherwise it uses local helpers
`0x0012156c` and `0x0012157c`.

It then builds a sockaddr-like structure at `entry+0x11e0`:

```text
entry+0x11e0 = IPv4 address
entry+0x11f0 = port
entry+0x11f2 = 4 / IPv4-family marker
```

`0x001147dc -> 0x00115bb0` converts that structure into a platform sockaddr and
goes through the socket connect path. This means `envelope+0x8/+0xc`, and the
fallback helpers, are remote BAP endpoint data, not local bind data.

Default endpoint helpers:

```text
0x0012156c -> returns signon_global+0x41e4, the byte-swapped SignOn
              success.field6 IPv4 address
0x0012157c -> returns DAT_0176c550 override port if nonzero, otherwise
              signon_global+0x41e8, SignOn success.field7 as a halfword
```

Known envelope builders:

```text
0x0041481c(slot) -> zeroes a 0x40-byte stack envelope, sets flags byte only,
                    leaves envelope+4 zero, then calls 0x00414664.

0x00414774(slot, envelope) -> zeroes 0x40 bytes, stores 0 at envelope+4,
                              sets the same flag style as 0x0041481c.

0x00429be8-ish method -> chooses/saves BAP slot at object+0x58, calls
                         0x00414774, sets flag bit 0x02, stores object+0x30
                         into envelope+0x8, stores object+0x40 as halfword
                         into envelope+0xc, may set flag bit 0x10 and copy an
                         8-byte context into envelope+0x10, then calls
                         0x00414664(slot, envelope).
```

Only two callers of `0x00414664` are known so far: `0x0041481c` and the
`0x00429be8` method. Neither directly sets `envelope+4 == 2` in the observed
static path.

SignOn link:

```text
0x00126744 parses the SignOn root response.
root.field1 == 0 and root.field2 present -> 0x0012655c(signon_global, success)
success.field6 at +0x248 -> byte-swapped and stored at signon_global+0x41e4
success.field7 at +0x24c -> stored as halfword at signon_global+0x41e8
```

For the local server, to make the client connect to `127.0.0.1`, field 6 should
be encoded as `0x0100007f`, because the client byte-swaps it before storing the
network-order IPv4 value `0x7f000001`.

## Socket Frame Reader

The inbound reader around `0x007c3784` has a two-layer frame shape.

The first observed live client frame after advertising a local BAP endpoint in
SignOn was:

```text
01020000004a0019000000000a40...
```

This confirms the outer client frame starts with:

```text
+0  u8     0x01
+1  u8     0x02
+2  u32be  inner/body length
+6  body bytes
```

For the observed frame, outer length `0x4a` covered a 6-byte inner BAP header
plus a 68-byte payload:

```text
+6  u16be  BAP message id = 0x0019
+8  u32be  zero/context observed for this login message
+12 payload = 0x0a 0x40 followed by the 64-byte SignOn authority blob
```

This matches the expected first BAP login/registration send after the SignOn
success endpoint is present.

First, `0x007c3fbc` appears to read a 16-byte container header into
`entry+0x1248` while `entry+0x1230 == 2`. It then calls helpers including:

```text
0x007c743c copies the first 16 bytes into entry+0x1258
0x007c74f0 validates/allocates from entry+0x17e0, output entry+0x1394
entry+0x1240 = total container length
entry+0x1390 = entry+0x1240 - 0x10
```

When that succeeds, `entry+0x1230 = 6`.

Next, `0x007c3784` reads `entry+0x1390` bytes into the buffer at
`entry+0x1394`. Once the body is complete:

```text
copy first 6 bytes of body to entry+0x126c
0x007c7218(header_bytes, 6, out_header=entry+0x12f0)
lookup parser with 0x0041501c(message_id)
parser decoded-size vmethod -> entry+0x12ec
decode first entry+0x12ec bytes into entry+0x12f8
verify decoded first 6 bytes match entry+0x12f0
entry+0x137c = remaining payload length
entry+0x1380 = pointer to remaining payload bytes
entry+0x1230 = 7
```

`0x007c7218` treats header bytes `0..1` as a big-endian halfword BAP message
id, requires the id to be nonzero, and accepts ids `< 0x130`.

After state `7`, `0x007c3a84` continues reading `entry+0x137c` bytes into
`entry+0x1380`. `0x007c3bac` then dispatches the fully decoded message:

```text
entry+0x1384 == 1 -> tracked request handler
entry+0x1384 == 2 -> registered consumer at entry+0x10e8
```

The consumer call shape in the push case is:

```text
r3 = entry+0x10e8
r4 = entry+0x137c payload length
r5 = &entry+0x1380 payload pointer
call consumer vslot +0x04
```

This shape is consistent with the upstream route into `0x0051bdf4`, but the
exact 16-byte container header and parser-specific encoded headers are still
not fully mapped.

## Tracked Response `0x1a`

The tracked response handler around `0x007c6c64..0x007c6e70` maps a pending
request class through `0x007c6b94`; class `1` expects response id `0x1a`.

For `0x1a`, `0x0041501c(0x1a)` returns parser object `0x019067b4`. Its vtable
shape explains the response body:

```text
vslot +0x04 -> 0x00025e98 returns 2
              parser-specific header size is 2 bytes
vslot +0x0c -> 0x0041676c extracts the remaining payload
```

The status decoder object selected by `0x0051aad8(2)` reports bitmask `0x18`,
so the tracked handler checks a halfword status through vslot `+0x3c`
(`0x0051ae30`) and requires status `0xc8` / decimal `200`.

After that, the `0x1a` parser extraction function requires the remaining
payload, after the 2-byte status header, to be:

```text
+0x00  u32be payload_blob_len
+0x04  payload_blob_len bytes
```

It accepts only:

```text
remaining_payload_len <= 0x60
payload_blob_len == remaining_payload_len - 4
payload_blob_len <= 0x5c
```

The successful wire shape for the current mock is therefore:

```text
outer:
  01 02
  u32be body_len

inner:
  u16be message id = 0x001a
  u32be context/sequence = request context, currently observed as 0
  u16be status = 0x00c8
  u32be payload_blob_len = 0x50
  0x50-byte session/auth record body
```

The previous `0x1a` mock used status followed directly by a padded ASCII blob,
so the extractor would have read the first four ASCII bytes as the length
prefix and rejected the response.

Runtime result with the corrected shape:

```text
*(0x019e6e3c) = heap pointer to the 4 BAP entries
entry0+0x10f0 = 8
entry0+0x17dc = 0x25
entry0+0x1e50/+0x1e51/+0x1e61 contain copied mock blob bytes
```

So the corrected frame is accepted by the parser. The downstream state-3
handler (`0x007c57c0`) then fails semantic validation of the arbitrary session
blob:

```text
0x007c6a4c -> entry+0x1035 copied blob
0x007c75c8
0x007c75f8
0x007c7660
failure -> entry+0x17dc = 0x25, state 8
```

The next protocol requirement is a valid 0x5c-byte blob for this
`0x007c75c8/0x007c75f8/0x007c7660` path, not another change to the outer BAP
frame.

First field check inside `0x007c7660`:

```text
r4 = entry+0x1035 copied blob
r5 = *(entry+0x1035 + 0x5c)
u32 blob_len = *(entry+0x1035)
require blob_len + 4 <= r5
```

For the current parser shape, `blob_len` is `0x5c`, so the last copied word at
`entry+0x1091`-adjacent `blob+0x5c` must be at least `0x60`. The next mock
response sets that trailer word to `0x00000060`; deeper checks still likely
need real cryptographic/session contents.

Correction: `entry+0x1091` is written by the response handler as the copied
length. If the parser copies the maximum `0x60` bytes, that length write
overlaps the final four bytes of the copied record. A more coherent shape is:

```text
remaining_payload_len = 0x54
u32be blob_len        = 0x50
cipher_len            = blob_len - 0x30 = 0x20
signature offset      = blob + 0x14 + cipher_len = blob + 0x34
copied length word    = entry+0x1091, outside the copied 0x54 bytes
```

The mock now uses `blob_len = 0x50` as the next diagnostic. It still needs a
valid encrypted body and signature for `0x007c7660` to pass.

Important implementation detail: the parser length word is also the first word
of the encrypted record. The Go server must send:

```text
status(0x00c8) + u32be(0x50) + IV + ciphertext + HMAC
```

Do not send `status + u32be(0x50) + sessionRecord`, where `sessionRecord` also
starts with `u32be(0x50)`. That duplicate-length shape shifts the IV by four
bytes and truncates the HMAC tail; a preserved-failure diagnostic confirmed it
still ends in BAP error `0x25`.

With the corrected single-length shape, the unmodified crypto path accepts the
`0x1a` response and the client sends the next observed BAP frame:

```text
010100000016c3486628987510353689c5b060be6285b504eb4e1518
```

This is an outer prefix `01 01` frame with body length `0x16`. The current
server does not yet parse it. Runtime then reports BAP error `0x0b`, so this
post-session container is the next protocol blocker.

Disassembly and a Go AES-GCM regression test identified this `01 01` frame as
an encrypted BAP request:

```text
outer:
  01 01
  u32be body_len
body:
  16-byte AES-GCM tag
  encrypted inner BAP bytes
```

The session setup call is `0x007c7550(entry+0x17e0, plaintext+0x0c,
plaintext)`, which reaches `0x00b0cd30`. With the current mock plaintext:

```text
nonce base = plaintext[0x00:0x0c] = "d1-local-bap"
AES key    = plaintext[0x0c:0x1c]
client transmit nonce = nonce base with the last byte XOR 1
server transmit nonce = nonce base
```

The first observed `01 01` frame decrypts to:

```text
00 79 00 00 00 01
id      = 0x79
context = 1
payload = empty
```

`0x007c6b94` maps request class `3` to response id `0x7a`. Parser `0x7a` is
status-only, so the server should answer with encrypted inner bytes:

```text
00 7a <same u32 context> 00 c8
```

After that response is accepted, the next observed encrypted request is:

```text
id      = 0x12e
context = 2
payload = 40 bytes of NAT/address data
```

`0x007c6b94` maps request class `4` to response id `0x12f`. Parser `0x12f` is
also status-only, so the current server answers:

```text
01 2f <same u32 context> 00 c8
```

The next observed encrypted request is:

```text
00 fa <same u32 context>
```

`0x007c6b94` maps request class `2` to response id `0xfb`. Parser `0xfb` is
status-only, so the current server answers `00 fb <context> 00 c8`.

Crypto interpretation from the local mock keys:

```text
SignOn success field 2 -> 16-byte "d1-local-token-b"
  used by 0x007c75f8 -> 0x00b0ca68 as the AES object key

SignOn success field 3 -> 16-byte "d1-local-token-c"
  used by 0x007c75f8 -> 0x00b0d280 as the HMAC object key
```

`0x007c7660` first verifies:

```text
HMAC-SHA256(record[0 : 0x14+cipher_len]) == record[0x14+cipher_len : +0x20]
```

through `0x00b0d33c`, then decrypts the ciphertext through `0x00b0cb30` and
checks PKCS#7-style padding on the plaintext. The current Go mock generates
AES-128-CBC ciphertext and an HMAC-SHA256 signature with these local SignOn
keys.

## Outgoing Client Messages

One endpoint-like parser exists near the outgoing-message helpers but is not
yet tied to the BAP connection-manager envelope:

```text
0x0042a5a0(object, bytes, length)
  requires length == 0x10
  copies the first 16 bytes to object+0x18..0x27
  passes bytes+8 and low16(bytes+0xc) to 0x001dac14(object+0x28, ip, port)
  sets object+4 = 2
```

This may be a remote endpoint parser, but the surrounding vtable/global cluster
appears separate from the `0x01906780` BAP wrapper. Treat it as a lead, not a
confirmed BAP socket source.

The outgoing helper around `0x0042a34c` builds an application payload shape:

```text
+0   u8     0x01
+1   u32be  message id/type
+5   u32be  payload length
+9   u32be  request/sequence/context
+13  bytes  caller payload
```

It then calls:

```text
0x00414da4(slot, 0x11, header_struct, payload, payload_len+13, context_u64)
```

Outgoing BAP generators seen so far:

```text
0x007c648c -> BAP id 0x19
0x007c668c -> BAP id 0xfa, class/type 2, payload sentinel 0xdeadbeef
0x007c6794 -> BAP id 0x79, class/type 3, payload sentinel 0xdeaddead
0x007c689c -> BAP id 0x12e, class/type 4-ish, about 0x28-byte payload
```

## Raw Message Producers Needed Later

Registered raw-message table:

```text
0x01743c20 -> parser 0x00eb4c64, callback 0x00828844  // msg 0x19
0x01743c30 -> parser 0x00eb4cc4, callback 0x00828878  // msg 0x1a
0x01743c40 -> parser 0x00eb4d1c, callback 0x008288d0  // msg 0x1b
0x01743c50 -> parser 0x00eb4dc8, callback 0x00828908  // msg 0x1c
0x01743c60 -> parser 0x00eb4e20, callback 0x00828938  // msg 0x1d
0x01743c70 -> parser 0x00eb4e78, callback 0x00828974  // msg 0x1e
0x01743c80 -> parser 0x00eb4ed0, callback 0x008289b4  // msg 0x1f
```

Effects:

```text
raw msg 0x1d -> 0x00828938 -> 0x00303ef8(msg[0], msg[1], msg[2])
  writes account_record+0x8a0 = 6 and calls 0x0030ad38(selector1, selector2)

raw msg 0x1e -> 0x00828974 -> 0x003052cc(msg[0], msg[1], msg[2], msg+0x10)
  allocates/binds live profile object through 0x003050dc
  stores handle at account_record+0x8e0 and clears account_record+0x8e4
```

The stage-35 wait consumes selected character/investment state, including:

```text
FUN_003174c8(0) + 0x7f8 -> FUN_00eb1cc8() -> lhz +0
0x00329928 FUN_00287f18()
0x00329938 FUN_002885b0(out, investment_mgr, selected_halfword)
0x00329950 reads record+0x28
0x00329958 FUN_001f3a90(out, FUN_001f3a84(), &record+0x28)
0x0032995c..64 require lookup result != -1
```

The live active stage-35 tick first uses the profile selected-data wrapper,
not the `0x00329908` sibling state machine:

```text
0x00329170 FUN_003174c8(0)
0x00329178 wrapper + 0x7f8       // profile+0x6ba8 selected-data wrapper
0x0032917c FUN_00eb1cc8(wrapper) // returns wrapper+0xd8 if wrapper+0xd0 valid
0x00329188 selected id
0x00329194 selected variant
0x003291a4 FUN_0041eec8(global_selected, packed_id_variant, 1)
0x003291ac FUN_00322fb8(selected_data)
0x003291b0 FUN_00320358(0, 0x1a, 5)
```

The latest diagnostic proof seeded both selected wrappers and a type4/class2
row successfully, but the game still looped on the black loading screen. Treat
wrapper validity as necessary but not sufficient.

## Demonware 210 Is Not The BAP Transport

Encrypted Demonware 210 type-2 records route to `0x00a33b50`, the bdLobby outer
push dispatcher. Its first field is a typed u32:

```text
08 <u32le outer_push_event_type>
```

Explicit valid outer event ids include `0x1d` and `0x1e`, but those are not the
raw-message ids above. Static tracing found no path from `0x00a33b50` to:

```text
0x001e3054, 0x001e34ac, 0x001e3510, 0x00262a80, 0x0051bdf4, 0x00824d18
```

The earlier `0xab` experiment was therefore the wrong layer: `0xab` is the BAP
handler/registration id returned by `0x0041a078`, not a bdLobby outer event id.

## Demonware Lobby Service 0x8a Task 9

The character-list UI path issues a bdLobby service task through
`FUN_007bb6b4`. The observed decrypted request payload is:

```text
8a0309100008091759300a000000000000000009000000000000000000
```

Current field interpretation:

```text
service id      0x8a
task id         9
list key        0x30591709
object fields   zero-ish placeholder payload
```

Generic pending-task completions use encrypted 210 message type `0x05`, not a
typed 210 message type `0x01` service reply. The accepted empty completion
payload is:

```text
u64le(transaction_id) || 08 <u32le result_count>

0100000000000000 0800000000  // tx=1, result_count=0
```

The Go server's generic path now sends this type-5 completion. Service `0x8a`
task `9` is configurable with `-lobby-hold-character-list-task`. Completing it
with an empty result is accepted by the task object (`status=2`, result `0`),
but `FUN_007baee4` then frees the task wrapper and clears `DAT_019d75c8`; the
stage-35 render/list helper returns result `2` and the screen remains on the
black spinner. Holding it open keeps `DAT_019d75c8=1` and render result `1`,
but also leaves the UI waiting. The same behavior holds after the synthetic
`FUN_007fd628` writer path is forced past its final lookup miss and task `9`
uses handle `6`. The remaining blocker is the account/profile list data or
stage-35 handoff state that should make the render/list entry meaningful, not
just the 210 task completion envelope itself.

Service `0x8a` task `1` is reachable once the slot table target id is `0`
(the active Demonware account index). Task `1` uses the staging object at
`slot+0x5a0`; its serialized object body uses typed signed int32 (`0x07`),
float32 (`0x0d`), string (`0x10`), and blob (`0x13`) fields. Task `9` is
different: `FUN_00a27ca4` starts the pending task but does not attach an output
deserializer with `FUN_00a35d0c`, so the client appears to treat task `9` as a
status confirmation for data already copied out of the local render-list entry.

An echo-style trial for task `1` returned a type-5 completion with result code
`0` plus the serialized request body after the leading
`8a 03 01 10 00` fields. The task completed at the wire level but did not
populate the slot staging object or character-list state. Treat task `1` as a
profile-slot service call with a non-echo response schema still unknown; it is
not currently evidence that task `9` expects a rich response body.

Static tracing later identified the small task-1 output object:

```text
FUN_00bb8e68 -> FUN_00a26de4(..., slot+0x5a0, slot+0x868)
             -> FUN_00a35d0c(task, slot+0x868, 1)
```

`slot+0x868` is a 0x0c-byte result object that consumes exactly one 8-byte
blob. The current server response is:

```text
u64le(tx)
08 01000000              # result_count = 1
08 00000000              # secondary u32
13 08 08000000 <8 bytes> # blob result object
```

This response is accepted at the task layer, but it has not made the character
list render. Keep task `0x8a/9` as an empty result completion unless a real
client output object is found; no task-9 output deserializer is currently known.

Task `0x8a/9` request serialization is narrower than the render entry itself.
The render descriptor copies six qwords from each local entry, but
`FUN_007bb6b4` stores only:

```text
object+0x08 = FUN_00113204(six_qword_stack)  # qword at stack+0x28
object+0x10 = timestamp/int from FUN_0088a70c()
```

The per-entry serializer then emits:

```text
0a <u64>  # selected item/list handle
09 <i64>  # timestamp/check value
```

Forcing the synthetic entry qwords from zero to one changed the live request to:

```text
8a0309100008091759300a010000000000000009000000000000000000
```

The UI still remained at the black loading spinner, so the remaining issue is
local render/frontend state or upstream BAP/profile data, not a missing
multi-qword task-9 response body.

The later natural-writer trial, where the client itself called
`FUN_007fd628 -> FUN_00805288` for a synthetic record, changed the same task to
handle `6`:

```text
8a0309100008091759300a060000000000000009000000000000000000
```

The server still completed task `0x8a/9` with the accepted empty type-5 result,
and the screen stayed on the black spinner. This strengthens the current model:
task `9` is keyed by a local render/list handle, while the actual visible
character-list transition depends on later local state or on richer upstream
profile/list data rather than on a task-9 response body.

Retesting the same path with BAP pushes sent on `post-nat` instead of
`first-keepalive` matters. In one `d1param39sync` run the client stopped before
the first `0xfa` keepalive, so the server never sent any configured pushes when
`-bap-push-trigger first-keepalive` was used. With:

```text
-bap-push-trigger post-nat
-bap-push-cadence burst
```

the server sent the current six-push sequence immediately after the `0x12e` NAT
report:

```text
0x1b profile buffer
0x09 selected account
0x12d activity/status
0x14 compact auth/profile bind
0x7b parent snapshot
0x7b child schema full delta
```

The client accepted enough of this to reach the natural task `0x8a/9` request
with handle `6` and the active character-list render markers, but it still
parked in stage 24's param-39 UI mask wait. This makes the remaining blocker
more likely to be frontend/content mask state, or a richer local profile/list
record consumed by that frontend path, rather than BAP push timing alone.

## Open Questions

- What populates the endpoint/envelope passed to
  `0x0041481c -> 0x00414664 -> 0x007c3080`?
- Does the endpoint come from SignOn `success.field4`, SignOn `field3` detail,
  `/m`, a Demonware task result, or a local constant?
- What is the exact 16-byte BAP container header emitted by the server?
- Which server-originated BAP ids and payload bodies are needed before raw
  messages `0x1d` and `0x1e` are emitted?
