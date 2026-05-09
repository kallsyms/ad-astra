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
| 6 | scalar | `0x248` | `0x4` | stored byte-swapped near `signon + 0x41e4` |
| 7 | scalar | `0x24c` | `0x4` | stored as a halfword near `signon + 0x41e8` |
| 9 | message | `0x250` | `0x0c` | optional float/vector config |
| 11 | scalar64 | `0x25c` | `0x8` | relative expiry seconds; parser adds current time if present |

Minimal inferred successful response:

```text
root.field1 = 0
root.field2 = success payload, present
root.field5 = nonzero silo id
root.field6 = content version string, optional but useful

success.field4 = non-empty session/game-authority blob
success.field5 or success.field11 = refresh/expiry time
```

`FUN_0012655c` copies `success.field4` into a SignOn-owned heap buffer. The parsed struct stores the field length at success offset `0x03c` and the bytes at `0x040`. The function writes the length into `signon + 0x402c`, allocates/caches a buffer at `signon + 0x4028`, and copies the blob there. If allocation fails, it sets status `6` and returns failure. This means a mock SignOn server cannot just return `field1 = 0`; it must include root field 2 with a non-empty field 4 payload.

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
