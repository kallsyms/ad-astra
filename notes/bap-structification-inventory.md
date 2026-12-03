# BAP Structification Inventory

This is a triage map for replacing replay-only BAP packet blobs with Go
structs, parsers, or at least named byte builders. It combines the current
notes, `internal/bap` replay/server code, and a scan of decrypted PS3 BAP JSONL
captures under `captures/ps3/traffic/`.

Use this as a status inventory, not as a protocol spec. Packet semantics are
grounded in the packet-specific struct notes under `notes/packet-structs/`,
the tracked captures, and the current v1.24 ELF citations recorded there.

## Ghidra Status

Update: the Ghidra MCP project now has `EBOOT.1.24.elf` loaded and open. The
packet-specific notes cite the current selected-account variant gate at
`0x005b3ca0`, the response-kind dispatch walk at `0x00272ca4`, the selected
account string table at `0x01898168`, the generated-token builder sites, the
control-packet descriptor getters, and the `0x7b` child applicator path.

The older `EBOOT.elf` program is still useful for structural analogs:

- `0x0051bdf4` (`HandleBapPushInsertSimEvent`) confirms BAP `0xab` is an
  inner-id container. The handler reads the first two payload bytes as another
  BAP id, resolves codec/handler tables for that inner id, optionally decodes
  the inner payload, and inserts a simulation queue event. It is not Demonware
  service 210.
- `0x0051c7ec` (`ParseBap7bResourceList`) confirms the `0x7b` outer resource
  framing now modeled by `internal/bap/resource.go`: `u32 parent_count`,
  repeated `u32 type, u64 key, u32 sequence, u8 flags, u32 child_count`, then
  repeated `u32 token, u64 key, u32 body_len, body`.
- `0x004198d0` returns BAP id `0x7b`; `0x0041a078` returns BAP id `0xab`.

For current v1.24 selected-account work, keep the envelope structure from
`notes/bap-packet-map.md` and the dispatch/string-table addresses cited in
`notes/packet-structs/0x08-0x09-selected-account.md`.

## Capture Coverage

The tracked decrypted BAP corpus currently shows these outer IDs:

```text
0x006/0x007  service select
0x008/0x009  selected-account envelope
0x00a/0x00b  generated completion
0x00c/0x00d  generated completion ack/status
0x00e/0x00f  small unknown status pair
0x010/0x011  eight-byte request/status, plus server app-wrapper use of 0x11
0x012/0x013  client-configuration request/response
0x015/0x016  identity/capability status pair
0x017/0x018  identity/key lookup
0x019/0x01a  clear session login
0x01c/0x01d  application challenge/response branch
0x01e/0x01f  clear retail preface
0x020/0x021  empty request / four-byte status
0x02a/0x02b  director/activity tagged-field family
0x079/0x07a  encrypted handshake/status
0x07b        resource-list push
0x0ab        client status/container push
0x0fa/0x0fb  keepalive/status
0x12c/0x12d  activity-state request/push pair in newer Tower/vault captures
0x12e/0x12f  NAT report/status
```

Server code also has historical or synthetic support for direct `0x14`,
`0x1b`, `0x64`, `0x7c`, `0xa1`, and app-wrapper inner app ids `0x09`,
`0x1b`, `0x1d`, `0x1e`, `0x2c`, `0x7b`, and `0x12d`. These are mostly old
bootstrap/probe surfaces unless a current replay profile uses them. Their
local payload builders are cataloged in
`notes/packet-structs/server-local-push-surfaces.md`.

## Outer Packet Triage

| IDs | Current structure | Server state | Structification priority |
| --- | --- | --- | --- |
| `0x1e/0x1f` | Clear retail preface. Captures show 128-byte request and 130-byte response. Payloads contain `DESTINY` marker material plus opaque session/auth bytes. | Replayed through clear replay path. | Low. Keep capture-backed unless login/preface generation becomes necessary. |
| `0x19/0x1a` | Clear session login. Request is 253-261 bytes; response is `00c8` plus 84 bytes. It establishes BAP crypto/session state. | Replayed or substituted by `loginResponseForContext`. | Low/medium. Struct only if replacing replay login. |
| `0x79/0x7a` | Empty encrypted request, `00c8` status response. | Generic status stub. | None. |
| `0xfa/0xfb` | Empty keepalive request, `00c8` status response. | Generic status stub and replay trigger. | None. |
| `0x12e/0x12f` | 40-byte NAT report request, `00c8` response. | Generic status stub. | Low. Parse for logging if NAT branch matters. |
| `0x06/0x07` | Service-select request/response. Tower captures show 4111-byte client request and 139-byte response. Current synthetic response is `00c8`, byte `0x02`, selected-account token, and a 128-byte service locator string. | `sendGeneratedServiceSelectResponse` can synthesize a response from replay token. | Medium. Existing builder is narrow but useful; parse the request when replacing activity replay. |
| `0x08/0x09` | Selected-account envelope. Request: `u64 service_token`, `u8 variant`, `u32 inner_kind`, `u32 body_len`, body, then 4-byte trailer. Response: `u8 variant`, `u64 service_token`, `u32 row_kind`, `u32 body_len`, body. Variant observed as `1`. | Replay matcher and token/field rewriters know the envelope but most bodies remain opaque. | Highest. This is the main remaining Tower/activity state gap. |
| `0x0a/0x0b` | Generated completion. Request starts with `u16 token`; body is token-specific. Common response is `00c8`, token, `0x18`, and `u32 server_sequence`. Early tokens have larger response bodies. | Token logging/parsing exists for several tokens; many responses still replayed. | High. Token-specific structs are tractable and unblock generated mutations. |
| `0x0c/0x0d` | 9-byte request around key `07bad13f`; response is `00c8`. | Generic status stub. | Low. Use a small named request struct for clarity. |
| `0x0e/0x0f` | 9-byte request, `00c8` status response in captures. | Generic status stub. | Low until a branch proves semantic weight. |
| `0x10/0x11` | Captured pair is an 8-byte client request and 18-byte response: `00c8`, 8-byte token, and a qword such as `ac61387500007531`. Server code also uses outer `0x11` as an application-wrapper push with `u8 variant`, `u32 app_id`, `u32 app_payload_len`, `u32 seq`, payload. | Replay rewrites activity endpoint tokens; synthetic push helper builds app-wrapper form. | Medium. Split into `ActivityEndpointStatus` and `AppWrapper` structs. |
| `0x12/0x13` | 8-byte token request. Response is `00c8` plus protobuf-like fields: field `1` mirrors token and field `2` is zero. | Capture replay; simple enough to build. | Low/medium. Good early protobuf-like builder candidate. |
| `0x15/0x16` | 842-byte identity/capability protobuf-like request, `00c8` response. Payload includes duplicated binary identity/capability blobs with PS3/user/build strings. | Capture replay or status. | Medium. Struct enough to name the repeated blobs; generation can stay static. |
| `0x17/0x18` | Identity/key lookup. Common request is 40 bytes; response is `00c8`, request material, and parent key `4000000007bad13f`. Newer vault capture has longer variants too. | `generated.go` has `buildIdentityLookupResponse` for the 40-byte form. | Low/medium. Extend parser for longer variants before broad use. |
| `0x1c/0x1d` | Application challenge/response branch, 68-84 byte bodies in captures. Some no-peer Tower paths send server `0x1c` and expect client `0x1d`, but replaying it without surrounding state is rejected. | Replay only. | Medium. Parse after `0x10/0x11` and `0x2a/0x2b` activity endpoint state are clearer. |
| `0x20/0x21` | Empty request; response body `00c82000`. | Generic replay/status behavior. | Low. Replace blob with a named four-byte status builder. |
| `0x2a/0x2b` | Protobuf-like director/activity family. Requests commonly have field `1=2`, field `2=subtype`, field `3=session token`, plus subtype-specific nested fields. Captures show subtypes `1..4`. `0x2b` responses begin with `00c8` and mirror subtype/session fields. The fixed 60-byte peer record now has a statically confirmed native layout: `BdSecurityId8`, private/public Demonware peer address and metadata (36 bytes), then `BdSecurityKey16`. | Replay rewrites subtype token and peer UDP records; can synthesize no-peer subtype-1 response. | High. Needed for launch, peer/no-peer, endpoint, and status branch control. |
| `0x7b` | Resource-list parent/child envelope is structured. Child bodies are schema-directed MSB-first bitstreams keyed by child token/schema. | `ResourceList` parse/marshal exists; demo-vault path mutates known bit ranges. | Highest for child bodies. Outer struct is done; child schemas need per-token builders. |
| `0xab` | Client status/container. Ghidra confirms first two bytes can be an inner BAP id for push-container handling; retail client payloads are protobuf-like and include session/network/status strings such as `NO CONNECTION`. | Usually replay-miss/no direct response; branch diagnostic. | Medium. Parse for diagnostics; do not treat as a missing direct response by default. |
| `0x12c/0x12d` | `0x12c` is an exact 40-byte report. The real v1.24 `0x12d` decoder splits 16/8/report40/16/8/16-byte common blocks, then `u16 prefix + i16 mode`; mode 4 carries one `u32` plus a final `u32` (116 bytes total), while mode 16 carries eight `u16` plus the final word (128 bytes). Captured `0x0c020004` is prefix `0x0c02`, mode `4`; its following words are world IP and UDP token/cookie. The apply path maintains 38 keyed `0x6c`-byte records and matches the full 36-byte report span. | Replay can rewrite or zero/drop activity/world endpoint fields. Synthetic old builders emit the decoder-proven mode-4/mode-16 lengths, but most common-block semantics remain fixture-backed. Endpoint-only projection does not replace the 36-byte key, server-added common blocks, mode words, or token. | High for peerful/world branches; lower for current no-peer gold path. |

## Selected-Account Inner Kinds

Outer `0x08/0x09` is the largest opaque area. Across tracked captures the
observed request kinds are:

```text
0x03, 0x06, 0x0d, 0x0e, 0x0f, 0x11, 0x12, 0x13, 0x15, 0x16,
0x19, 0x1a, 0x1c, 0x1e, 0x1f, 0x20, 0x23, 0x24, 0x25, 0x2c,
0x2d, 0x2f, 0x30
```

Observed response row kinds are:

```text
0x00, 0x01, 0x02, 0x04, 0x05, 0x0b, 0x12, 0x17, 0x18,
0x1b, 0x1d, 0x2a
```

The current packet map records a v1.24 dispatch table with handlers for
additional response kinds `0x07`, `0x0a`, `0x26`, `0x27`, and `0x2b`; those
did not appear in the current tracked capture scan but should stay in the
parser enum.

Structification order:

1. Envelope struct and common request metadata: token, variant, kind, body
   length, body, trailer. This is already implicit in replay code and should
   become explicit Go types.
2. Response kind `0x05`: small status/latch row. It is not a full state install
   and should not be used as a generic Tower-progress substitute.
3. Response kind `0x0b`: large selected-account/profile snapshot materializer.
   This is the highest-value opaque body for Tower/activity semantics.
4. Response kinds `0x00`, `0x01`, `0x02`, and `0x04`: setup typed row updates
   that appear in every Tower baseline.
5. Request kinds `0x03`, `0x15`, `0x25`, `0x30`, `0x2f`, and terminal `0x0e`:
   these drive current branch matching and should get named body fields even
   before all fields are understood.
6. Interaction request kind `0x12`: postmaster/vault interactions use this
   kind, but current evidence says empty UI state comes from existing replayed
   rows rather than a dedicated immediate response.

### Venus/world inner-row debt update

The 2026-08-10 static and fixture audit tightened several entries:

| Inner row | Recovered structure | Remaining opaque debt |
| --- | --- | --- |
| `0x04 join_result` | Fixed 398-byte success body: 234-byte exact echo of join request body `[4:238]`, `u32` result word, 160-byte server-added host/session tail. The decoder materializes 424 bytes. | Split the 160-byte tail into fireteam/current-group/target-group session and endpoint fields. |
| `0x00 entity_slots_allocated` | Exactly three contiguous 4096-bit masks. | Name each mask role from descriptor/call-site evidence. |
| `0x01 global_activity_state` | Exact `0x658` decoded bytes: `0x68`-byte header/globals, 50 records at 24-byte stride, and `0x140`-byte tail. | Record fields, revision, and initial activity/slice-set state. |
| `0x02 world_globals_state` | Five wire bytes materialize a 76-byte decoded object. | Compact/default field values and world/slice-set selectors. |
| `0x05 sensor_auth_update` | Raw length-delimited row forwarded to the activity-client layer. | Snapshot/delta header, sensor/bubble/authority epoch, and record schema. |
| `0x0b replicate_membership` | Schema delta applied over an exact `0x5038`-byte persistent object: 8-byte header, 20×`0x250` records, 40×`0xd8` records, and a `0x30`-byte tail. | Inner group/member fields, revision, endpoints, and removal semantics. |

The Venus fixture bursts combine several of these row kinds in one captured
response batch. That is a phase timeline, not evidence that request ordinal is
part of any row schema. See `notes/venus-world-loading-fixture-audit.md`.

Static runtime types also constrain how those rows are consumed. The activity
client keeps current and previous 65-bit bubble masks (indices `0..63` plus
domain index `0x40`) and computes a newly-active mask across all 65 indices.
Its 1024-entry replication storage pool maps entity-slot and parent-slot
handles to typed primary/secondary component payloads and accumulated change
masks. This does not by itself assign semantics to the three 4096-bit wire
masks, but it rules out treating bubble metadata, parent/root slot ownership,
and replication epochs as disposable replay padding.

## Generated `0x0a` Tokens

Observed tracked-capture tokens:

```text
0x0068, 0x0069, 0x00cd, 0x00ce, 0x0193, 0x0195,
0x01f7, 0x01f8, 0x01f9, 0x02bd, 0x02be, 0x0321
```

Additional tokens cataloged in current notes but not present in the scan above:
`0x0192`, `0x0385`, and `0x0388`.

Known request structs:

- `0x0193`: `u16 token`, `u64 item_key`, `u8 tail`.
- `0x0195`: `u16 token`, `u16 operation`, `u64 item_key`, `7-byte tail`.
- `0x01f8`: `u16 token`, `u64 character_key`, `u8 tail`.
- `0x01f9`: `u16 token`, `u8 tail`; captured teardown is `01 f9 00`.

High-priority response families:

- `0x01f8`, because it gates selected character load and inventory row install.
- `0x0195`, because the vault/postmaster demo proves container deltas can be
  replayed coherently when paired with the matching completion.
- `0x02be`, because it is a recurring refresh/poll boundary and participates
  in launch-tail release fallback.

## `0x7b` Child Tokens

Outer `0x7b` framing is already structured. Per-child schema bitstream
generation status is recorded in `notes/packet-structs/0x7b-resource-list.md`.
Highest-value child tokens from current captures:

| Child token | Common key | Current role |
| --- | --- | --- |
| `0xb5df2907` | `0x4000000007bad13f` | Account/container summary rows; vault movement updates this with `0xeb4b8439`. |
| `0xeb4b8439` | `0x200000000ef35ec8` | Broad selected-character/activity row; very large snapshots and compact deltas. |
| `0xe274e8af` | `0x200000000ef35ec8` | Compact selected-character/activity state row; launch-tail examples flip small state fields. |
| `0x30d274d2` | `0x200000000ef35ec8` | Selected-character/settings/gameplay deltas; appears in character and settings flows. |
| `0x0eb6ac38` | `0x60000019...` item keys | Runtime inventory item rows; 155-byte item rows decode first field as runtime item key. |
| `0x1d7bb8f6` | `0x4000000007bad13f` | Account/root typed row in character/inventory snapshots. |
| `0x3e3ace74` | `0x4000000007bad13f` | Account/root typed row seen in newer snapshots/deltas. |

Venus frames 13798/13799 add a concrete cross-row relationship: child bodies
for `0xe274e8af` and `0xeb4b8439` both reach nested schema `0x808018db ->
0x808018e5` and write the same tuple `(0,0,2,1)`. Treat it as a conservatively
named activity-preparation phase tuple. The pair is duplicated logical state,
not two independent opaque resource blobs.

Recommended Go split:

- Keep `ResourceList`, `ResourceParent`, and `ResourceChild` as the outer
  envelope.
- Add typed builders under child-token names only after `decode_bap_schema_bits`
  can explain the changed fields for that token/body pair.
- Preserve raw child body bytes inside typed structs until all trailing
  generated/repeated bits are decoded.

## Packet Struct Note Coverage

The packet-specific struct notes now cover the current implementation-facing
split:

- `notes/packet-structs/README.md`: common BAP frame/plaintext wrapper and the
  observed outer-id list.
- `notes/packet-structs/0x06-0x07-service-select.md`: service-selection request
  anchors and generated response shape.
- `notes/packet-structs/0x08-0x09-selected-account.md`: selected-account
  request/response envelopes, full string-table enum `0x00..0x30`, observed
  request bodies, response rows, dispatch-only rows, and Go skeletons.
- `notes/packet-structs/0x0a-0x0b-generated-completion.md`: generated-token
  wrappers, observed/static token enum, compact and long completion bodies.
- `notes/packet-structs/0x0c-0x0d-generated-ack.md`: generated ack selector/key
  request and status response.
- `notes/packet-structs/0x0e-0x0f-small-status.md`: nine-byte keyed request and
  status response.
- `notes/packet-structs/0x10-0x11-activity-handoff.md`: direct activity handoff
  status and outer `0x11` app-wrapper envelope.
- `notes/packet-structs/0x12-0x13-token-status.md`: eight-byte token request and
  protobuf-like status body.
- `notes/packet-structs/0x15-0x16-identity-capability.md`: purchased-offers refresh
  protobuf-like request and status response.
- `notes/packet-structs/0x17-0x18-identity-key-lookup.md`: counted identity
  lookup records and echoed-key response.
- `notes/packet-structs/0x19-0x1a-session-login.md`: clear session-login
  protobuf-like request and generated crypto/session response.
- `notes/packet-structs/0x1c-0x1d-application-challenge.md`: challenge branch
  and compact raw `0x1d` selector helper.
- `notes/packet-structs/0x1e-0x1f-retail-preface.md`: clear retail preface
  request/response.
- `notes/packet-structs/0x20-0x21-empty-status.md`: empty request and
  four-byte status response.
- `notes/packet-structs/0x2a-0x2b-director-activity.md`: director/activity
  tagged-field family, subtype enum observed in captures, and peer records.
- `notes/packet-structs/0x79-0x7a-encrypted-handshake.md`: encrypted empty
  handshake/status pair.
- `notes/packet-structs/0x7b-resource-list.md`: `0x7b` parent/child envelope,
  child-token-to-schema mapping, selected high-value child tokens, zero-length
  update semantics, and Go skeletons that preserve undecoded bitstream tails.
- `notes/packet-structs/0xab-push-container.md`: current push-container handler
  evidence and observed client status reports.
- `notes/packet-structs/0xfa-0xfb-keepalive.md`: encrypted empty keepalive and
  status response.
- `notes/packet-structs/0x12c-0x12d-activity-state.md`: fixed `0x12c` endpoint
  request and endpoint-bearing `0x12d` activity-state push.
- `notes/packet-structs/0x12e-0x12f-nat-report.md`: 40-byte NAT report and
  status response.
- `notes/packet-structs/server-local-push-surfaces.md`: local direct/app-wrapper
  scaffold ids used by `buildPushes`.
