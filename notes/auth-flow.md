# Destiny 1 PS3 Login/Auth Flow Notes

These notes are from the decrypted/analyzed `EBOOT.elf` in Ghidra. Addresses are Ghidra virtual addresses.

## Orientation

The client has two distinct early auth paths:

- Bungie SignOn over HTTPS to `wwwN.signon.deadorbit.net`.
- Demonware bdAuth over HTTPS to `panther-ps3-auth3.<env>.demonware.net`.

The Bungie SignOn path is the first private-server target. It uses Bungie's binary field serializer, not JSON. Demonware bdAuth is JSON-wrapped but still expects opaque PSN/Demonware ticket material.

## Bungie Binary Format

Serializer: `FUN_00b1ba60` / `BinarySchemaSerializeBody`.
Deserializer: `FUN_00b1b1c0`.

The wire format is protobuf-like:

- each field starts with a varint tag: `(field_number << 3) | wire_type`;
- varints use 7-bit continuation bytes;
- low schema type `0`/`1` maps to wire type `0` (varint);
- low schema type `2` maps to wire type `5` (fixed32);
- low schema type `3` maps to wire type `1` (fixed64);
- low schema type `4`/`5`/`6` maps to wire type `2` (length-delimited);
- high schema nibble `0x10` means optional/presence-gated;
- high schema nibble `0x20` means repeated/array;
- high schema nibble `0x30` means callback/custom field writer.

Schema entries are `0x13` bytes each and are delta-offset encoded. The tables below list the resolved struct offsets after applying the same offset logic as the serializer.

## Bungie SignOn Request

Request builder: `FUN_00125fc4`.

Confirmed URL format:

```text
https://www%d.signon.deadorbit.net/SignOn?platform=ps3_ppu&build=<build>
```

The same code can also select `signon.gravityshavings.net`; the normal retail path observed in RPCS3 is `www6.signon.deadorbit.net`.

The request body is serialized with schema `DAT_011ca1c0` via `FUN_00b1ba60`. The body is posted by `FUN_00107194` with a `0x4000` response buffer.

Schema `DAT_011ca1c0` fields:

| Field | Type | Struct Off | Size | Source |
| --- | --- | ---: | ---: | --- |
| 1 | scalar | `0x000` | `0x4` | default/unknown |
| 2 | scalar64 | `0x004` | `0x8` | default/unknown |
| 3 | bytes/string | `0x00c` | `0x8` | `signon + 0x4778` |
| 4 | scalar64 | `0x017` | `0x8` | default/unknown |
| 5 | bytes/string | `0x01f` | `0x40` | `DAT_0175c228` via `FUN_0010f900()` |
| 6 | bytes/string | `0x05f` | `0x40` | `signon + 0x4788` |
| 7 | bool | `0x09f` | `0x1` | default/unknown |
| 8 | bool | `0x0a0` | `0x1` | default/unknown |
| 11 | bytes/string | `0x0a1` | `0xff` | `signon + 0x4471`, if present |
| 12 | bytes/string | `0x1a0` | `0x104` | `signon + 0x4358`, if present |
| 13 | scalar64 | `0x2a4` | `0x8` | default/unknown |
| 15 | repeated/u32 array | `0x2ac` | `0x40 * 4` | optional caller-provided data |
| 17 | bytes/string | `0x3ac` | `0x40` | `FUN_0010f330(FUN_0010f138())` |
| 18 | bytes/string | `0x3ec` | `0x100` | `FUN_0010f360(FUN_0010f138())` |
| 19 | bytes/string | `0x4ec` | `0x8` | `signon + 0x4780` |

The offsets are the serializer struct offsets. String/bytes payloads carry local presence/length metadata, so the raw byte payload starts a few bytes after the listed struct offset.

## Bungie SignOn Response

Response parser: `FUN_00126744`.

Confirmed root response schema: `DAT_011ca300`, deserialized by `FUN_00b1b1c0`.

Root fields:

| Field | Type | Struct Off | Size | Meaning |
| --- | --- | ---: | ---: | --- |
| 1 | scalar | `0x000` | `0x4` | response result enum |
| 2 | message | `0x004` | `0x270` | success payload, schema `DAT_011ca3f0` |
| 3 | message | `0x274` | `0x21c` | account/sign-on detail payload |
| 4 | message | `0x490` | `0x18` | small timing/version payload |
| 5 | scalar64 | `0x4a8` | `0x8` | silo id, stored at `signon + 0x41f0` (`DAT_018a86e8`) |
| 6 | bytes/string | `0x4b0` | `0x40` | reported content version, stored at `signon + 0x4204` (`DAT_018a86fc`) |
| 7 | message | `0x4f0` | `0x118` | feature/config flags |
| 8 | scalar | `0x608` | `0x4` | flag bitfield |
| 10 | message | `0x60c` | `0x104` | extra sign-on data |
| 12 | scalar64 | `0x710` | `0x8` | optional value stored near `signon + 0x4460` |

Result enum handling:

- `field 1 == 0`: success path. The parser expects field 2 and calls `FUN_0012655c`, which sets internal sign-on status `3`. `FUN_00b6b8a4` later treats status `3` as signed in.
- `field 1 == 1`: account/sign-on detail path. It copies field 3 details and sets status `2`.
- `field 1 == 2`: error-denial path. It maps a nested reason enum to statuses `7`, `8`, `9`, `12`, `13`, `14`, or `15`.
- `field 1 == 3`: commercialization/version-type path. It sets status `10` and feature flags.

Success payload schema `DAT_011ca3f0`:

| Field | Type | Struct Off | Size | Observed use |
| --- | --- | ---: | ---: | --- |
| 1 | bytes/string | `0x000` | `0x14` | copied into success state |
| 2 | bytes/string | `0x014` | `0x14` | copied into success state |
| 3 | bytes/string | `0x028` | `0x14` | copied into success state |
| 4 | bytes/string | `0x03c` | `0x204` | required session/game-authority blob copied through `FUN_0012655c` |
| 5 | scalar64 | `0x240` | `0x8` | absolute expiry/refresh timestamp fallback |
| 6 | scalar | `0x248` | `0x4` | BAP IPv4 address; stored byte-swapped near `signon + 0x41e4` |
| 7 | scalar | `0x24c` | `0x4` | BAP port; stored as a halfword near `signon + 0x41e8` |
| 9 | message | `0x250` | `0x0c` | optional float/vector config |
| 11 | scalar64 | `0x25c` | `0x8` | relative expiry seconds; parser adds current time if present |

Minimal inferred successful response:

```text
root.field1 = 0
root.field2 = success payload, present
root.field5 = nonzero silo id
root.field6 = content version string, optional but useful

success.field4 = non-empty session/game-authority blob
success.field6 = BAP IPv4 address encoded so byte-swap yields network order
success.field7 = BAP TCP port
success.field5 or success.field11 = refresh/expiry time
```

`FUN_0012655c` copies `success.field4` into a SignOn-owned heap buffer. The parsed struct stores the field length at success offset `0x03c` and the bytes at `0x040`. The function writes the length into `signon + 0x402c`, allocates/caches a buffer at `signon + 0x4028`, and copies the blob there. If allocation fails, it sets status `6` and returns failure. This means a mock SignOn server cannot just return `field1 = 0`; it must include root field 2 with a non-empty field 4 payload.

The same function also stores the BAP endpoint. `success.field6` is byte-swapped
before storage and later read by `0x0012156c`; `success.field7` is stored as a
halfword and later read by `0x0012157c`. For a local endpoint of `127.0.0.1`,
emit field 6 as `0x0100007f` so the client stores and formats `0x7f000001`.

The server encoder should emit the protobuf-like wire format above using these field numbers and nested schemas. Plain JSON will not work for Bungie SignOn.

## Demonware bdAuth

Main state machine: `FUN_0042c9d8`.

PS3 bdAuth object construction:

- Constructor: `FUN_00a26ba8`.
- Title/service id: `UP0002-BLUS30843_00`.
- Auth hosts selected from `panther-ps3-auth3.dev.demonware.net`, `.cert.`, or `.prod.`.
- Request start: `FUN_00a26510`.
- Request serializer: `_opd_FUN_00a267e8`.

The PS3 bdAuth HTTP request is JSON:

```json
{
  "token": "<encoded Sony NP ticket>"
}
```

There is optional `version` support in `_opd_FUN_00a267e8`, but the observed caller passes `0`, so the normal request is just `token`.

Response handler: `FUN_00a24b94`.

Required successful JSON response:

```json
{
  "auth_task": 19,
  "code": 700,
  "iv_seed": <integer>,
  "client_ticket": "<base64/encoded ticket>",
  "server_ticket": "<base64/encoded ticket>"
}
```

Confirmed checks:

- HTTP status must be `200`.
- `auth_task` must equal `0x13`.
- `code` must equal `0x2bc` (`700`).
- decoded `client_ticket` length must be `0x91`.
- decoded `server_ticket` length must be `0x80`.
- decoded client ticket must begin with magic `0xEFBDADDE`; otherwise the client logs `Auth ticket magic number mismatch`.
- on success it logs `Cross Authentication completed`.

Because we do not have valid Sony/Demonware ticket material, the private server will probably need either a client patch that bypasses ticket validation or a synthetic ticket generator that satisfies the local structural checks.

## TLS Note

`EBOOT.elf` embeds certificate material and SignOn uses HTTPS. The deadorbit path likely uses a custom trust root. Local DNS redirection is not enough by itself; we will need either:

- install/serve a certificate chain the client accepts, or
- patch the client's certificate/trust verification in RPCS3/Ghidra.

## Runtime Flow After `/m`

With the current clean baseline EBOOT, the observed login sequence is:

```text
title -> Cross
POST /SignOn
POST /auth/ on panther-ps3-auth3.prod.demonware.net
Demonware lobby TCP 210 header/client-auth/auth-done
GET /m
bootflow:package_registration
bootflow:bap_signin
bootflow:investment_signin
cleanup
```

Current clean baseline patches are limited to local TLS trust, the Demonware
auth structural bypass, raw local content manifest acceptance, and static
content-manifest defaults. The BAP/stage skip patches listed in
`notes/client-patches.md` are diagnostic only and are not part of the clean
runtime claim.

Manifest details needed to leave `bootflow:package_registration`:

- package field 1: local package ID
- package field 2: local package name without `.pkg`
- package field 3: local package ID again
- package field 4: varint package header qword from local package header offset
  `+0x08`

Returning field 3 as the package header value at offset `0x18` (`0x0000a181`)
instead caused the client to stay in package registration and display
`CHECKING STORAGE SPACE`. Emitting every locale variant also fails because many
locale packages share one package ID; the server now emits one selected locale
package per ID.

Current investment/BAP blocker:

- Stage 18 is `bootflow:bap_signin`.
- Stage 18 object is normally at `0x018eae38` in the current run.
- Stage 18 vtable is `0x012b8148`.
- Stage 18 tick is `0x0032ab70`; its internal substate function is `0x0032a6d0`.
- Clean runtime reaches substate `0x15` without BAP skip patches. At that point
  stage 18's direct connection workflow checks `FUN_00414540(0)`, starts work
  through `FUN_00414af8(0)`, checks `FUN_0041481c(0)`, and can queue cleanup
  param `0xa0` at `0x0032abf0`.
- The client sends encrypted BAP ids `0x79`, `0x12e`, and `0x0a`. A direct
  `0x0a -> 0x0b` status reply is invalid because parser table entries for
  `0x0a`/`0x0b` are zero; that trial disconnected immediately.
- The existing synthetic `direct-bootstrap-valid` BAP push set is also not a
  clean solution on the baseline EBOOT. Sent post-NAT, it disconnects before
  stage 19 and cleans up with param `0xa0`.
- Stage 19 (`bootflow:investment_signin`) is now the first clean blocker. The
  live stage-19 object reaches `state+0x30 == 7` and `state+0x34 == 2`, then
  times out through cleanup `0xa1`. The success path requires
  `state+0x34 == 3`.
- The stage-19 readiness predicate `FUN_00294a5c` scans the table at
  `DAT_018da7cc+4` and requires the selected entry to be status byte `3` with a
  nonzero qword at entry `+0x10`. Clean runtime leaves the table empty.
- Single BAP `0x7b` trials sent on the first keepalive create/prepare the first
  investment entry and move its status byte to `2`, but the plain type-4
  snapshot and the current type-4/class-2 child-schema payload do not promote it
  to `3`. The next target is the callback path
  `0x00bb8a40 -> 0x00295794`, which appears to perform that state-2-to-state-3
  promotion when supplied with the right server-originated message.

Runtime stage-table mapping:

`FUN_00320ba8(stage)` stores the requested decimal stage directly in the bootflow manager. The manager pointer is published at `0x018ea5f4`; its stage object table is `manager + 0x80`, and the current/next request fields are `manager+0x114` and `manager+0x128`.

The runtime table corrected an earlier static mislabel: immediate `0x14` is decimal stage 20, not the unrelated vtable whose function names happen to live near `0x0032d14c`.

Known manager stages in the observed login flow:

- Decimal 4: start/title-ish stage.
- Decimal 8: account sign-in.
- Decimal 12: content check.
- Decimal 17: package registration. Object tick is `0x0032d6b8`; worker `0x0032d450` enumerates local package records and transitions to decimal 18 when done.
- Decimal 18: BAP sign-in. Object tick is `0x0032ab70`.
- Decimal 19: BAP child/readiness. Object tick is `0x0032cf44`; success path is `0x0032d0dc`.
- Decimal 20 (`0x14`): post-BAP path entered when `FUN_00424a64() == 0`. Start is `0x0032e678`, tick is `0x0032e6a4`.
- Decimal 21 (`0x15`): alternate post-BAP path entered when `FUN_00424a64() != 0`. Start is `0x0032e21c`, tick is `0x0032e608`.
- Decimal 22 (`0x16`): reached from decimal 21 when `state+0x134 == 5`.
- Decimal 24: cleanup/error reset stage. Object tick is `0x00330b68`.

Actual BAP child success mapping:

- `0x0032d0dc` calls `FUN_00323ccc(0)`, then `FUN_00424a64()`.
- If `FUN_00424a64()` returns zero, `0x0032d108` loads `0x14` and transitions to decimal stage 20.
- If it returns nonzero, `0x0032d114` loads `0x15` and transitions to decimal stage 21.
- Decimal stage 20 (`0x0032e6a4`) appears to sequence UI/flow substeps through local field `state+0x34`, calls `FUN_00322480(0x16/0x15/0x17)`, and eventually transitions to decimal stage 21 at `0x0032e800`.
- Decimal stage 21 (`0x0032e608`) runs worker `0x0032e250` until local `state+0x30 == 4`, then checks `state+0x134`: value `5` transitions to decimal stage 22; value `6` cleans up with source stage 24 and error `0x37`.

The latest reset happened after `/m` and after lobby auth, with no additional HTTP routes observed. That points to a client-side BAP/resource/state-machine blocker or unimplemented post-auth Demonware lobby service frames, not another obvious HTTPS endpoint.

## Account/Profile Event Producers

Stage 30's account-string lookup is not satisfied by the current HTTP SignOn or
bdAuth stubs. Static RE found the relevant account-record producers behind a
message/event dispatch table:

- `FUN_00303ef8` sets `record+0x8a0 = 6` and marks an index-table entry active.
  It is called from a handler around `0x00828938` that reads three selector bytes
  from a small message (`msg[0]`, `msg[1]`, `msg[2]`) before calling
  `0x00303ef8`.
- `FUN_003050dc` writes `record+0x8e0 = handle`; wrapper `FUN_003052cc` is
  called from a handler around `0x00828974`, which reads selector bytes and a
  payload pointer at `msg+0x10`.
- `FUN_00303a10` initializes adjacent account fields and may set `record+0x8a0`
  to `0` or `1`, but not the final `6` required by stage 30.
- `FUN_00304038` is the reset/destructor path that releases `record+0x8e0` and
  resets `record+0x8a0 = -1`.

This means a server-correct fix probably needs the Demonware/Bungie event stream
that reaches those dispatch handlers. A raw poke of `record+0x8a0 = 6` is not
enough: `record+0x8e0` must be a real live handle, and the object resolved by
`FUN_002597ac` must have the expected flag at `+0x128`, a valid `+0xbac`, and a
non-empty string at the returned object's `+0x994` area.
