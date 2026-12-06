# Destiny 1 PS3 Auth Flow

> Historical PS3 research. For the PS4 build and current service configuration, see the [PS4 port notes](ps4-port.md).

This is the current source-of-truth note for early HTTP auth formats. It keeps
stable SignOn/bdAuth facts only; old post-`/m` and Stage20 progress notes were
removed from the live reference set.

## Overview

The PS3 client has two early HTTPS auth paths:

- Bungie SignOn: `https://wwwN.signon.deadorbit.net/SignOn?...`
- Demonware bdAuth: `https://panther-ps3-auth3.<env>.demonware.net/...`

SignOn uses Bungie's binary tagged-field serializer. Demonware bdAuth is JSON
wrapped, but includes opaque ticket material and local validation checks.

## Bungie Binary Format

Known functions in the analyzed ELF:

- Serializer: `FUN_00b1ba60` / `BinarySchemaSerializeBody`
- Deserializer: `FUN_00b1b1c0`

The wire format is protobuf-like, not necessarily stock Google protobuf:

- each field starts with a varint tag: `(field_number << 3) | wire_type`
- varints use 7-bit continuation bytes
- low schema type `0`/`1` maps to protobuf wire type `0` / varint
- low schema type `2` maps to wire type `5` / fixed32
- low schema type `3` maps to wire type `1` / fixed64
- low schema type `4`/`5`/`6` maps to wire type `2` / length-delimited
- high schema nibble `0x10` means optional/presence-gated
- high schema nibble `0x20` means repeated/array
- high schema nibble `0x30` means callback/custom field writer

This is separate from the BAP `0x7b` schema bitstream. See
`notes/bap-schema-bitstream.md`.

## SignOn Request

Request builder: `FUN_00125fc4`.

Confirmed URL form:

```text
https://www%d.signon.deadorbit.net/SignOn?platform=ps3_ppu&build=<build>
```

The same code can also select `signon.gravityshavings.net`. Redirect both
families during local capture/private-server runs.

The request body is serialized with schema `DAT_011ca1c0` via
`FUN_00b1ba60`.

Stable request fields:

| Field | Type | Struct Off | Size | Source |
| --- | --- | ---: | ---: | --- |
| 3 | bytes/string | `0x00c` | `0x8` | `signon + 0x4778` |
| 5 | bytes/string | `0x01f` | `0x40` | `DAT_0175c228` via `FUN_0010f900()` |
| 6 | bytes/string | `0x05f` | `0x40` | `signon + 0x4788` |
| 11 | bytes/string | `0x0a1` | `0xff` | `signon + 0x4471`, if present |
| 12 | bytes/string | `0x1a0` | `0x104` | `signon + 0x4358`, if present |
| 15 | repeated/u32 array | `0x2ac` | `0x40 * 4` | optional caller-provided data |
| 17 | bytes/string | `0x3ac` | `0x40` | `FUN_0010f330(FUN_0010f138())` |
| 18 | bytes/string | `0x3ec` | `0x100` | `FUN_0010f360(FUN_0010f138())` |
| 19 | bytes/string | `0x4ec` | `0x8` | `signon + 0x4780` |

String/bytes fields carry local presence/length metadata in the serializer
struct, so raw payload bytes start after the listed struct offset.

## SignOn Response

Response parser: `FUN_00126744`.

Root response schema: `DAT_011ca300`, deserialized by `FUN_00b1b1c0`.

Important root fields:

| Field | Type | Struct Off | Meaning |
| --- | --- | ---: | --- |
| 1 | scalar | `0x000` | response result enum |
| 2 | message | `0x004` | success payload, schema `DAT_011ca3f0` |
| 3 | message | `0x274` | account/sign-on detail payload |
| 4 | message | `0x490` | small timing/version payload |
| 5 | scalar64 | `0x4a8` | silo id |
| 6 | bytes/string | `0x4b0` | content version string |
| 7 | message | `0x4f0` | feature/config flags |
| 8 | scalar | `0x608` | flag bitfield |
| 10 | message | `0x60c` | extra sign-on data |
| 12 | scalar64 | `0x710` | optional stored value |

Result enum behavior:

- `field 1 == 0`: success. Requires field 2 and calls `FUN_0012655c`.
- `field 1 == 1`: account/sign-on detail path.
- `field 1 == 2`: denial/error path.
- `field 1 == 3`: commercialization/version-type path.

Success payload schema `DAT_011ca3f0`:

| Field | Type | Struct Off | Meaning |
| --- | --- | ---: | --- |
| 1 | bytes/string | `0x000` | copied into success state |
| 2 | bytes/string | `0x014` | copied into success state |
| 3 | bytes/string | `0x028` | copied into success state |
| 4 | bytes/string | `0x03c` | required session/game-authority blob |
| 5 | scalar64 | `0x240` | absolute expiry/refresh timestamp fallback |
| 6 | scalar | `0x248` | BAP IPv4 address, byte-swapped before storage |
| 7 | scalar | `0x24c` | BAP TCP port |
| 9 | message | `0x250` | optional float/vector config |
| 11 | scalar64 | `0x25c` | relative expiry seconds |

Minimal successful local SignOn response:

```text
root.field1 = 0
root.field2 = success payload
root.field5 = nonzero silo id
root.field6 = content version string

success.field4 = non-empty session/game-authority blob
success.field6 = BAP IPv4 address encoded so byte-swap yields network order
success.field7 = BAP TCP port
success.field5 or success.field11 = refresh/expiry time
```

For local BAP endpoint `127.0.0.1`, emit success field 6 as `0x0100007f`; the
client byte-swaps it into `0x7f000001`.

## Demonware bdAuth

Main state machine: `FUN_0042c9d8`.

PS3 bdAuth facts:

- Constructor: `FUN_00a26ba8`
- Title/service id: `UP0002-BLUS30843_00`
- Auth hosts: `panther-ps3-auth3.dev.demonware.net`, `.cert.`, or `.prod.`
- Request start: `FUN_00a26510`
- Request serializer: `_opd_FUN_00a267e8`

Normal request body:

```json
{
  "token": "<encoded Sony NP ticket>"
}
```

Required successful JSON response shape:

```json
{
  "auth_task": 19,
  "code": 700,
  "iv_seed": 1,
  "client_ticket": "<base64/encoded ticket>",
  "server_ticket": "<base64/encoded ticket>"
}
```

Observed checks:

- HTTP status must be `200`.
- `auth_task` must equal `0x13`.
- `code` must equal `0x2bc` / `700`.
- decoded `client_ticket` length must be `0x91`.
- decoded `server_ticket` length must be `0x80`.
- decoded client ticket must begin with magic `0xEFBDADDE`.

The current local path uses a client patch for Demonware auth validation rather
than trying to synthesize real Sony/Demonware ticket material.
