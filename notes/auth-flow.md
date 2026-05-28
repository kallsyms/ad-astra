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
- The current best generated `0x0b` response,
  `id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term`, now
  promotes the selected row to status byte `3` while avoiding the old type-5
  descriptor miss. The selected row has `row+0x10 = 0x0000000100000000` and
  `row+0x18 = 0`.
- Static and runtime traces show `row+0x18` is the remaining ready byte. The
  stage-19 worker at `0x00294100` calls `0x00293108(row+0x10)` for status-`3`
  rows; that helper reaches a category-4/type-0 resource scan at `0x0041c14c`
  and stores the result into `row+0x18`.
- The exact ready-byte lookup returns through `0x00293150` and originally
  scanned one zero-key row at `0x700ded50` while comparing against
  `0x0000000100000000`. The type-4/class-2 `0x7b` push burst populates a
  different resource table, so it cannot satisfy task13.
- Resource-manager traces corrected the usable `0x7b` shape: the type-4 parent
  descriptor key is `0x0000000100000000`, and the child must target
  parent4/class0, not class2. Parent4/class0 resolves to handle `0x80801803`,
  token `0x88190fe1`, base `0x700ded50`, count `1`, stride `0x1ff8`.
- The current clean server modes for task13 and the next gate are
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply` and
  `direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-apply`. They write the
  category-4/type-0 row key at `0x700ded50`, make the ready lookup return that
  row, avoid the timeout branch (`0032d06c=0`), reach `0032d0d4`, request task
  `0x14` through `0x0032d10c`, and avoid the stale stage-case `0x10` cleanup
  caused by the older `compactNinePayload(0, 0)` BAP `0x14` payload.
- The clean `14clear` runtime reaches decimal stage 20 and requests local
  action `0x16` once. Trace
  `.d1/runlogs/rsp-20260517-171305-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-action-plumbing.log`
  shows `0032e6e0=1`, `00322474=15`, `00325b40=15`, but
  `0032e810=0`. The server-side BAP/resource gates are therefore past the
  previous blocker; the current stop is the client-local action completion
  event that should deliver progress code `0x23` to the stage20 handler and
  advance `state+0x34` from `1` to `2`.
- Follow-up trace
  `.d1/runlogs/rsp-20260517-175537-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-event-slots-immediate-prearm.log`
  confirms the progress dispatcher itself is cold: `006d1464=0`,
  `006d149c=0`, `006d14c0=0` while `0032e6a4=1363`. Static vtable mapping
  corrects the stage20 registered-subobject handler to slot `+0x18`
  (`0x0032e880`), with alternate slot `+0x1c` at `0x0032e940`.
- The local broadcaster is not completely idle. Trace
  `.d1/runlogs/rsp-20260517-182122-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-broadcaster-prearm.log`
  shows `006a4904=3186`, matched-listener callsite `006a493c=2`, and listener
  entry `006a8308=90`, but still `006d1464=0`. A conditional hit in
  `.d1/runlogs/rsp-20260517-183237-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-listener-r4-1f-hit.log`
  captured the rare matched listener as `r3=0x43758b40`, vptr `0x012be140`,
  `r4=0x1f`, `lr=0x006a4944`. That is the generic local
  listener/controller path, not the registered stage20 dispatcher object.
- Bridge-count trace
  `.d1/runlogs/rsp-20260517-184545-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-bridge-counts.log`
  narrows that correction further: the progress dispatch bridge static
  registration runs (`006d13b8=1`, `006d1438=1`), but its constructor stays
  cold (`006d1570=0`) and the bridge event method stays cold (`006d1450=0`).
  The current boundary is therefore the activity/world-controller or related
  server-visible state that causes the bridge object to be instantiated and
  installed into the local listener path.
- Bridge-source trace
  `.d1/runlogs/rsp-20260517-190106-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-bridge-source.log`
  confirms activity/world init is not absent: `0030b098=1`, `00812bc4=1`,
  `0081a124=1`, `0066c23c=1`, and slice/activity vslot `00123a08=2`. The
  missing transition is later: route-enable lifecycle callback `00818794=0`,
  route enable setter `0066c31c=0`, first-person route wrappers `002d4848=0`
  and `002d4880=0`, and bridge constructors `006d1570=0`/`006d18dc=0`.
- Appending the existing mode-16 `0x12d` activity push after the working
  `14clear`/type4-class0 sequence does not change that boundary. Trace
  `.d1/runlogs/rsp-20260517-190846-header3ffffff-7b4-keyhi-class0-min-14clear-12d16-stage20-bridge-source.log`
  still has `00818794=0`, `0066c31c=0`, `002d4848=0`, `002d4880=0`,
  `006d1570=0`, and `0032e800=0`.
- A follow-up clean-baseline dispatcher trace added the phase-loop breakpoints
  themselves. `.d1/runlogs/rsp-20260517-191645-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-lifecycle-dispatcher.log`
  shows `0068c4b0=0`, `0068c4d4=0`, `0068c4e4=0`, `0068b638=0`,
  `0068b678=0`, and `0068b968=0`. The route-enable callback is cold because
  the 31-entry lifecycle dispatcher is not entered, not because table entry 8
  is skipped after dispatch begins.
- The adjacent 6-entry lifecycle loop is also cold on the clean baseline.
  `.d1/runlogs/rsp-20260517-194313-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-dispatcher-split.log`
  shows `0068c450=0`, `0068c480=0`, and `0068c490=0` alongside
  `0068c4b0=0`. This moves the missing transition upstream of both lifecycle
  tables.
- The client sends encrypted BAP `0x0c` after the two generated `0x0a`
  exchanges. The server now replies with encrypted status `0x0d`/200 and logs
  the pair as `generated-completion-ack-request/status`. Validation
  `.d1/runlogs/server-20260517-194901-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-stage20-dispatcher-split.log`
  confirms the response is accepted, but
  `.d1/runlogs/rsp-20260517-194901-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-stage20-dispatcher-split.log`
  still has `0032e800=0`, `0032e880=0`, `0068c450=0`, `0068c4b0=0`,
  `00818794=0`, and `006d1450=0`. This closes a protocol gap but does not
  unlock stage20.
- A route-phase-map rerun with `0x0c -> 0x0d` confirms normal first-person
  polling is active while lifecycle admission is still cold:
  `.d1/runlogs/rsp-20260517-195708-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-route-phase-map.log`
  has hot route-ish slots such as `0012368c=959`, `001238a4=552`,
  `001238dc=629`, `00123920=1205`, `002d48a4=1`, `002d48c4=2`,
  `002d49b4=552`, `002d4a18=1205`, and `002d4a60=1`, but
  `002d4848=0`, `002d4880=0`, `00123a08=0`, `002d4a84=0`, `0068b638=0`,
  `0068b968=0`, `0068c4b0=0`, and `00818794=0`. The next blocker is therefore
  the guard/owner that admits the first-person lifecycle/slice slots, not the
  BAP ack itself.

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
- Decimal stage 20 (`0x0032e6a4`) sequences UI/flow substeps through local field `state+0x34`, calls `FUN_00322480(0x16/0x15/0x17)`, and eventually transitions to decimal stage 21 at `0x0032e800`. With post-generated-ack push timing, events `0x23` and `0x22` reach registered handler `0x0032e880` and advance `1 -> 2` and `3 -> 4`. Action `0x17` then publishes progress code `0x24`; `0x24` reaches the matching listener entry, the default listener dispatch callsite at `0x006a828c`, dispatch core `0x006b5758`, and scalar row construction/copy at `0x006b5bec`. Later traces refine the local-event boundary: the generic vcall layer at `0x0076fe20` is hot globally, but its observed vcall objects are not the Stage20 `0x24`/row-`0x2c` object. The failing Stage20 class (`vtable=0x012bf4f0`, `desc=0x017a6638`, row40/r24 `0x2c`) reaches generic dispatch entry `0x0076fd80` and exits at the no-current gate `0x0076fda4` because `object+0x60` is null. Successful `0x22`/`0x23` events reach the vcall layer and select bridge method `0x006d1450`; Stage20 `0x24` does not, so handler branch `0x0032e8e8`, substate `7`, and `0x0032e800` stay cold.
  Static disassembly corrected `0x006b5bec`: its callee `0x008921d4` is a
  memcpy-style byte copy helper, not a work-submit callsite. The active
  boundary is now row admission into the local-event consumer after
  `0x006b5758`.
  The latest local-vcall gate trace refines this again: global progress `0x24`
  reaches generic dispatch entry `0x0076fd80`, then exits at `0x0076fda4`
  because the dispatch object's current-row pointer at `object+0x60` is null.
  Helper `0x007712d4` is the row create/update path for `object+0x60..0x70`,
  but a perturbing helper trace did not observe a cap-`0x24` row update.
  A milestone-positive route-admission trace then confirmed
  `0x00761ed4 -> 0x00762114 -> 0x007712d4` only ran for caps `0x13`, `0x1a`,
  `0x20`, and `0x23`, using row `0x0d`/decoded row id `0x0c`; global `0x24`
  never reached that row-update path.
  A later local-slot trace showed `0x24` does pass the recursive local-mask
  test at `0x006b65c0` and reaches the direct recursive call at `0x006b6604`
  13 times, split across slots `0`, `9`, and `0xa` with `r30=0x91a2`.
  A follow-up recursive-core trace showed `0x24` also reaches descriptor-result
  site `0x006b649c` and submit-worker call `0x006b6514` 21 times. The
  later submit-output trace showed the row-`0x34` route result `0x1f4` reaches
  the submit worker and copies `40fb9d24` rows into the worker output list. The
  remaining boundary is after submit-worker output generation and before the
  route-admission method. A counts-only probe of the suspected owner pump
  showed `0x006ffba4` and selected inner sites stayed cold in a
  milestone-positive stage20 window, so that pump is not the current handoff.
  A later submit-output trace shows the worker does append `0x24` scalar
  output rows (`0x006b5f14`: 86 under global `0x24`; vector output
  `0x006b62c0`: 0), so the missing step is a downstream consumer of that
  output list, not row production. All direct `bl 0x0076fd80` callsites stayed
  cold while `0x0076fd80` itself was hot, which makes the active generic
  dispatch path indirect/vtable-based and before the first logged
  `stage20_0a_index=1` marker. A filtered prearmed trace then showed every
  retained `0x0076fd80` entry returned to `lr=0x006a0458`, right after the
  indirect `0x006a0454 bdnzctrl` owner/list-walker call.
  A one-hit breakpoint on that same entry while global progress was still
  `0x24` captured dispatch object `0x4375e330` with `object+0x60 == 0`,
  directly explaining the early `0x0076fda4` exit before the handler vcall.
  Stage20 generated-response outer status `0` is not a viable shortcut:
  no-RSP controls that changed only the first large `02bd...` response to
  `0000 + 02bd...` or `0000 + 01f7...` both reached `payload_len=1080` and
  then disconnected immediately, without the next stage20 ack or second large
  generated request. Keep outer status `0xc8` for stage20 response probes.
  A later target trace shows the `0x24` descriptor callback itself is hot:
  `0x006b8984` and `0x006b899c` each fire 50 times, but the create path
  `0x006b89b4`, helper call `0x006b89e8`, and lookup/create helper
  `0x00d769a4` stay cold. The captured `0x24/0x0006` target object keeps an
  active object pointer at `+0xcc` (`0x43779634` in that run), so
  `0x006b8984` returns before creating/updating the local-event object. The
  current boundary is the lifecycle/state of that existing `+0xcc` object.
  Two bounded push modes tested the class0 field-8 bitmap against this boundary:
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-24-apply` marks
  only index `0x24` present with scalar value `1`, and
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-all1-apply`
  marks all 256 entries present with scalar value `1`. Both reached the same
  stage20 target slice and kept `0x006b8984=50`, `0x006b899c=50`,
  `0x006b89b4=0`, `0x00d769a4=0`, and `0x006b8a34=50`, so field 8 is negative
  as the missing server-side switch. A later current-object trace captured
  `0x24/0x0006` targets whose `+0xcc` objects all had byte `+0x12 == 0x01`,
  directly confirming the active-object skip branch.
  A same-run producer trace shows the known generic object helper at
  `0x007712d4` is not the direct producer of those `0x24/0x0006` current
  objects: it hit only five times for other objects, while `0x006b8a34` hit 50
  times and `0x0076fe20` still saw only non-`0x24` idents. Dynamic watchpoints
  can now be armed from the `0x006b8a34` exit, but the breakpoint must land
  during or just before the first large stage20 generated request; pre-arming
  from RPCS3 start perturbs bootflow, and attaching after `payload_len=1080` is
  too late.
  The scalar-only class0 variant
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply` sets
  fields 2, 4, 12, and 13 to value `1` and leaves nested fields plus field8
  absent. It still kept `0x006b89b4=0`, `0x006b89e8=0`, `0x006b8a34=50`, and
  `0x0076fe20=7`, so those scalar fields are also negative. A later
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply`
  trial filled class0 field6's 128 biased-u32 entries plus field9/field10's
  biased-s16 vectors with value `1`; it reached repeated large stage20
  requests but kept the same target counts (`0x006b89b4=0`, `0x006b89e8=0`,
  `0x006b8a34=50`, `0x0076fe20=7`). Class0 fields 6, 9, and 10 are also
  negative. Handle `0x80804595` now validates as class0 field7: a present-gated
  1024-entry, 2-bit, bias-1 array. The
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply`
  probe fills it on top of fields 6/9/10 and keeps the same stage20 counts
  (`0x006b89b4=0`, `0x006b89e8=0`, `0x006b8a34=50`, `0x0076fe20=7`), so
  field7 is negative too. Follow-up field1, field11, field5, and bounded
  field3 probes also reached repeated large stage20 requests and kept the same
  blocked counts (`0x006b89b4=0`, `0x006b89e8=0`, `0x006b8a34=50`,
  `0x0076fe20=7`). The unresolved side of field3 through schemas `0x808017f0`
  and `0x808018c5` is now represented by:
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply`
  plus the delayed variants
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-stage20-request-sibling-apply`
  and
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-sibling-apply`.
  Runtime made all of these negative: they reach repeated large Stage20
  requests, but keep `0x0032e8e8=0` and `0x0032e800=0`. The known encodable
  class0 field3 shapes are no longer the direct missing stage20 switch. The
  current offline tooling now favors correlating the existing `0x006b8a34`
  target-current object path
  with the owner/list no-current gate: `stage20-target-current-row-gap` combines
  those PCs, and `tools/rsp_trace_summary.py --stage20-target-current` groups
  target/current/list identity from trace logs. On the older targetmap log this
  already separates direct targets `0x012be408/0x017a5f38` from mapping targets
  `0x012bef00/0x017a6378`; the next trace should capture `r30+0x00..0x3f` and
  `r4+0x00..0x3f` at `0x006b8a34` so `target+0x10/+0x14` can be decoded without
  a live memory read. It should also trace-condition `0x0076fda4:r24:0x2c` and
  capture `r3+0x00..0x7f` there, tying the same run to the row-`0x2c` no-current
  dispatch object. Summarize that combined log with
  `tools/rsp_trace_summary.py --stage20-row-gap`.
  The 2026-05-18 row-gap traces pinned that object. A broad target/current run
  reached `payload_len=1080` and captured 83 hits at `0x006b8a34`, including
  active current rows for `target_event=0x80822007/0x80822009` with
  `target_ident=0x00240006` and `current_vtable=0x012be448`. The same broad
  run saw 2,286 `0x0076fda4` hits but timed out while dumping those memory
  caps, so future tracing should split the dump in two. A focused after-wait
  sample of only `0x0076fda4` with `r24=0x2c` finished cleanly and produced
  189 no-current hits against one stable dispatch object:
  `vtable=0x012bf4f0`, `desc=0x017a6638`, `object+0x10=0x80822009`,
  `object+0x14=0x003c0000`, `object+0x40=0x0080002c`,
  `object+0x50=0x00002c17`, and `object+0x60=0`. The remaining server-side
  target is the payload/state that populates the current pointer for this
  `80822009/003c0000` dispatch object when it is invoked for row `0x2c`; the
  handler class itself is already present and used by successful same-class
  rows. The 2026-05-18 22:43 row-object summary makes the row identity more
  precise: the hot no-current object is `object_row=0x3c`, not literally a
  row-`0x2c` object, while `object+0x40/r24` select incoming row `0x2c`. The
  final tuple source list captured at `0x00738c68` has row `0x3b` and row
  `0x3d`, but no source row `0x3c`; neighboring row `0x3d` uses the same
  `0x012bf4f0/0x017a6638` class and `obj54=0x01aba5a8`. That shifts the next
  static/runtime target to the producer or table state that should create or
  current-bind the `0x3c` dispatch object for row `0x2c`. The constructor
  preset now includes the `0x017a6638` dispatch-object constructor checkpoints
  at `0x00db1ba0`, `0x00db1bb8`, `0x00db1be8`, `0x00db1bec`, and `0x00db1c04`,
  so the next narrow runtime trace can correlate constructed `0x012bf4f0`
  objects with the later row-`0x3c` no-current hit. A dynamic memtrace attempt
  from the constructor return successfully armed `object+0x10..0x6f` for the
  first constructed object, but the software-breakpoint single-step/rearm flow
  perturbed boot enough to miss the keepalive milestone. Static disassembly is
  now the better guide for that path: helper `0x007712d4` is the create/update
  writer for `object+0x60..0x70`, generic dispatch `0x0076fd80` consumes
  `object+0x60` and clears it after successful dispatch, and the route-admission
  branch at `0x00761ed4..0x00762140` contains the special `0x2b/0x2c`
  dependency test before the `0x007712d4` call. Prior milestone-positive traces
  saw that final admission call for row `0x0c`, but not for row `0x2c`. A
  same-address-space submit/current trace now confirms the producer side is
  still alive in the blocked baseline: `0x006b5f14` copies 38 scalar rows into
  output list `0x43753080`, including `row1=0x40fb9d24` and final
  `row3=0xe8d34c93`, while the same run keeps route admission at four hits and
  route fallback at zero. The missing edge is therefore the consumer between
  submit-worker return and route admission/current-row installation. Static
  disassembly identifies the immediate post-submit gate at `0x006b6518..0x006b6570`:
  after `0x006b6514` returns, the dispatcher checks the `r23` enable byte and
  walks `object+0x64`, recursively calling `0x006b6378` for each child. The next
  counts-only trace showed that path is active (`0x006b653c`, `0x006b6564`, and
  `0x006b6570` each hit 223 times), while route admission remains at four hits
  and fallback remains zero. A focused child-call dump then showed the loop is
  walking an `event=0x80822007` graph. It includes row `0x2c` as
  `vtable=0x012bef00`/`desc=0x017a6378` and row `0x3c` as
  `vtable=0x012be070`/`desc=0x017a5e70`, but it does not touch
  `event=0x80822009`, `desc=0x017a6638`, or the failing
  `object+0x40=0x0080002c` dispatch object. The post-submit child loop is
  therefore live but not the missing binding. The next target is the
  producer/registration path that creates or current-binds the
  `0x012bf4f0/0x017a6638`, `80822009/003c0000` registered-subobject object for
  incoming row `0x2c`. A follow-up route-current lifecycle trace confirmed the
  route boundary more sharply: `0x00761ed4` still only admits decoded row id
  `0x0c`, `0x007620b4` for the row-`0x2c` dependency branch stays cold, and the
  row installer creates generic `0x012bf114/0x017a7728` current objects for row
  `0x0d`/`0x25` style entries, not the blocked
  `0x012bf4f0/0x017a6638` registered-subobject. A later accessor trace corrected
  the dependency-bit interpretation: in the current Stage20-off baseline the
  `0x4c` and `0x4e` setters are hot, the active `0x017a7368` route owners enter
  admission with the expected row-`0x0d` bits set, and the `0x4d`/`0x4f` setter
  rows stay cold because the run never produces a row-`0x2c` route-admission
  input. The default bootflow probe mode currently suppresses the large
  Stage20 `0x02bd...` generated responses, so the next server-side target is
  the response or push/state sequence that causes the client to emit row `0x2c`
  into route admission, or otherwise installs the
  `0x012bf4f0/0x017a6638` current row before the owner/list walker reaches the
  no-current gate. A delayed post-Stage20 key-high-9 row-`0x34` follow-up was
  accepted without disconnecting, but left the route-bitset counts unchanged and
  did not exercise the row-`0x2c` admission branch. Static route-admission
  decode now distinguishes direct row-bit admission at `0x00761f98/0x00761fa0`
  from the dependency fallback at `0x007620b4`; the next route-bitset runtime
  should count both before drawing conclusions from row-`0x0d` installs. The
  first direct-bit runtime kept row `0x2c` cold (`00e813dc/00e81400=0`,
  `007620b4=0`) and showed the observed installs are row-`0x0c`/`0x0d`
  companion-bit admissions, not the missing final Stage20 route input. A
  follow-up registered-target trace showed the hot `0x006b8984..0x006b8a34`
  target-current helper only services already-active `0x017a5f38`/`0x017a6378`
  targets with `0x012be448` current rows; the failing `0x012bf4f0/0x017a6638`
  class never enters that helper. The `0x017a6638` constructor fires, but the
  richer `0x006d1570` registered-subobject list builder remains cold, so the
  remaining boundary is still upstream of current-row replacement. A narrowed
  `0x00737824:r26=0x1e` row-object binding trace captured the missing target
  windows and showed the active `0x800355f0` manager binding source rows
  `0x19`/`0x1d` into target row `0x1e`; row `0x2c` still does not appear at
  that gate, keeping the actionable boundary on the descriptor builder/final
  key-table path rather than the row-object binding list. A delayed type-4
  route-bit follow-up for the row `0x0c`/`0x0d` companion keys (`0x4c`
  `e5ad5231721d2d43`, `0x4e` `39103557c456a048`) changes the active route
  state: `80822009/0032` maps to row id `0x0d` with `dep=1`, calls
  `0x00762114 -> 0x007712d4`, and installs current object `43750c80`. That
  object then lets `80822009/003d` on the `0x012bf4f0/0x017a6638` family reach
  `0x0076fda8` and the vcall at `0x0076fe20`. The same trace still leaves
  `003c` in the no-current dispatch path and does not show a `0x006b8a0c`
  target-current store. A follow-up action-plumbing trace confirmed the
  current-bound `003d` object still sends progress `0x24` through
  `0x006d14c0 -> 0x0032e940`; `0x0032e8e8` and `0x0032e800` remain cold. The
  current boundary is therefore handler/vslot selection for active
  `80822009/003d`, or the missing `003c` current binding that changes which
  object carries the final event. A conditional one-shot RSP mutation at
  `0x006d1450` proved the active `003d` fields matter: forcing `object+0x6c`
  high byte to `1` and `current+0x68` to `0` suppresses the large Stage20
  `0x02bd` request loop and reaches keepalive, but post-mutation traces still
  show `0x0032e8e8`, `0x0032e800`, `0x006d149c`, `0x006d14c0`, and
  `0x0032e940` all cold. So the mutation avoids the bad loop but is not itself
  the normal completion path; the upstream producer of those fields remains the
  next target. Static bridge inspection now explains that result: `0x006d1450`
  first calls `0x00325b84` to fetch the registered progress-handler target, and
  only then reads `object+0x6c` at `0x006d1474` to choose vslot `+0x18`
  (`0x006d149c`) versus `+0x1c` (`0x006d14c0`). A post-lookup breakpoint at
  `0x006d1474` captured the same active `003d` object with row
  `0d,0,1,ff`; forcing the fields there stalled before keepalive. Treat the
  field mutation as proof of the broken state, not as a viable server behavior.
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
