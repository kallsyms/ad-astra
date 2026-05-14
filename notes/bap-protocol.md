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
valid. A direct app-wrapper probe that sent BAP `0x11` pushes for app ids
`0x1d` and `0x1e` did not reach the `0x003050dc` activity-state marker, so the
current raw-message hypothesis still needs the app-wrapper/raw-dispatch boundary
mapped before adding more payload guesses.

## Route/Profile Handler Registry

The route/source-object builder family uses an 18-slot registry returned by
`FUN_0011f690()` (`DAT_018a4328`). Setup at `0x00302100` repeatedly calls
`FUN_0011f80c(registry, id, opd, formatter, r7, r8)`.

Important entries:

```text
id 0x03 -> OPD 0x01724b90 -> 0x00302728
id 0x0a -> OPD 0x01724bb8 -> 0x00302f14
id 0x0b -> OPD 0x01724bc0 -> 0x00303108
```

`0x00302f14` is the route-enabled source builder. It is registered, but the
current runtime does not reach it before centipede. The dispatcher
`FUN_0011faf0` scans slots, runs only entries with a nonzero OPD pointer and
state `2`, transitions them through state `3`, and calls the target with
`slot_data + 0x15c`. The next runtime discriminator is whether id `0x0a` is
never materialized, never ready, or ready but skipped/blocked elsewhere.

The corrected route-dispatch marker runtime (`EBOOT.d1routedispatch3.elf`)
shows that, in the current server flow, the dispatcher repeatedly runs id `3`:

```text
id 3 -> OPD 0x01724b90 -> 0x00302728
post-call count = 5
```

No id `0x0a` dispatch or `0x00302f14` route-source marker was observed before
centipede. This narrows the missing state to whatever chooses/materializes
registry slot `0x0a` instead of the default/generic slot `3`.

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

Diagnostic `--patch-bap-push-dispatch-markers` records the live boundary before
more app-wrapper guesses. It writes tag `0x0dc0` at the `0x0051bdf4` push-handler
entry after the id is loaded, including the BAP id, payload descriptor,
payload first words, and BAP `0x11` first words. It writes tag `0x0dc1` after
`0x0051c174(id)` returns, including the state-object pointer and a BAP
`0x11`-specific state slot. It also writes tag `0x0dc2` after the parser vslot
`+0x0c` call and tag `0x0dc3` after the state-handler vslot `+0x0c` call,
including the parser return, raw `r1+0x70` stack word, parsed object
pointer/first words, and handler return. The `r1+0x70` word is not currently
verified as a consumed length. If `0x11` records a null state pointer here, then
server pushes using BAP id `0x11` are rejected before any raw app payload can
reach the registered raw-message dispatcher; if a direct id records a parser
failure, isolate the marker hook before treating it as payload-shape proof.
Do not use the discarded readiness-marker variants around `0x0051BE60`,
`0x0051BE64`, `0x0051BEDC`, or `0x0051BEE0`: both the wrapped-call and
pre-call forms perturbed control flow and crashed/null-PC before producing
reliable protocol evidence.

Diagnostic `--patch-bap-1b-parser-markers` adds a narrower direct-profile
probe. It records fixed `0x1b` parser entry at `0x00416288`, then records the
`0x0051c554` state handler from inside the handler body at `0x0051c560` and
after the `0x00305510` helper returns at `0x0051c568`. Avoid wrapping the
queued virtual-call sites at `0x0051bbd4` or `0x0051bc2c`: that changes the
callee's observed LR and produced misleading "entered but did not return"
results.

Direct `0x1b` now has two server payload modes:

```text
direct-1b-profile          0x100 bytes with "d1-local-profile" at byte 0
direct-1b-counted-profile  0x100 bytes with length byte 0x10, string at byte 1
```

The counted form matches the fixed parser output better: runtime markers show
the counted payload reaches parser entry, state-handler entry, and the helper
return with parsed first byte `0x10`. The current blocker is downstream of the
`0x1b` parser/handler return, not the `0x1b` state lookup or parser entry.
Internal markers in `0x00305510` also show the counted push reaches both the
account-copy path and the profile-notification path (`copy_count=1`,
`notify_count=1`).

Corrected marker layout removed an overlap between the helper-entry chunk and
the account-lookup chunk. With that fixed, the counted payload is applied
directly: the helper keeps `r31=0x40130300`, copies from `parsed+1`, and calls
`0x00313c70(target=0x40739460, parsed=0x40130300)`. The notify body copies
length `0x10` and the bytes begin `64 31 2d 6c 6f` (`d1-lo`). Older notes that
show `parsed=0x0190ae18`, length `1`, or copied byte `0x2b` were marker-overlap
artifacts.

Direct `0x09` / `0x64` use parser `0x00416064`. The parser-valid empty-blob
selected-account shape is 17 bytes, not 13:

```text
u8    variant = 1
u64be account/key
u32be type_or_record
s32be blob_len = 0
```

The parser reads the signed blob length at payload offset `0x0d` and, if
nonnegative, copies `blob_len` bytes from offset `0x11`. The old 13-byte
payload only worked when bytes after the payload happened to read as zero; in a
burst it could read into the next queued push and fail before the state handler.
With the 17-byte shape, a counted `0x1b -> 0x09 -> 0x7b -> 0x12d -> 0x14`
burst reaches the `0x09` state handler reliably. The remaining boundary is that
`0x00305484` returns zero because its account/profile slot lookup does not find
a matching live slot; changing the parsed u32 from `1` to `4` did not unblock
that handler.

For ad hoc app-wrapper probes, the Go server accepts:

```text
-bap-push-mode hex -bap-push-hex app:<app-id>:<payload-hex>
```

That emits an encrypted BAP `0x11` wrapper with the supplied app id, payload
length, push sequence, and payload bytes.

Hex mode also accepts comma-separated entries and `mode:<built-in>` expansion,
which lets a trial combine a known bootstrap push sequence with one direct or
app-wrapper probe:

```text
-bap-push-mode hex -bap-push-hex mode:direct-bootstrap-valid,app:0x24:0xaabb
```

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

## Generated `0x0b` Class-1 Handler

The pending stage-19 request that expects generated response id `0x0b` uses
class/table index `1`. Runtime vtable dump for class object `0x0190ad84`:

```text
slot +0x08 -> 0x000eaef8  id/source helper, returns 0x0a
slot +0x10 -> 0x0051b908  decoded-result validator
slot +0x14 -> 0x0051b97c  field-1 dispatch through 0x0051cd48
slot +0x18 -> 0x000614a0  generated response/route id helper, returns 0x0b
slot +0x1c -> 0x000a62a0  commit gate helper, returns 1
slot +0x28 -> 0x0007de30  secondary callback, returns 0
```

`0x0051b908` validates the decoded-result object, not the raw generated
server body:

```text
r4 = decoded result object
r5 = consumed length
field_id = lhz(result+0)
lookup = 0x00411048(field_id)
if lookup == -1: valid
descriptor = 0x0041109c(field_id)
valid = 0x0051cc98(descriptor, field_id, *(result+4))
```

The current decoded-result object begins with `0x00300000`, so the observed
validator field id is `0x30`; the field lookup returned `0x80803485`. A bad
validator-marker runtime did not reach the generated-`0x0b` path because the
client never sent encrypted `0x0a`; use only logs that show `0x0a` context `3`
followed by generated encrypted id `0x0b` for this handler.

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

Clean stage-19 focused trials are now using a stricter milestone than the older
stage-35/bootstrap experiments. With no stage skips and pushes delayed until
the first BAP keepalive, both `direct-7b-type4-snapshot` and
`direct-7b-type4-childschema-full` are accepted far enough to change the first
`DAT_018da7cc+4` investment entry from status `0` to status `2`. Neither push
writes entry `+0x10` or promotes the row to status `3`, so stage 19 times out
through cleanup `0xa1`.

The next clean target is therefore not a wider stage skip. BAP `0x7b` appears
to create or prepare an investment row, and the missing server message should
hit the promotion/update path at `0x00bb8a40 -> 0x00295794`. That helper
promotes an existing status-`2` row to status `3` only when it receives a
message with first byte `0`, validates the incoming handle, and stores the
message qword at `message+0x08` into entry `+0x10`.

## BAP `0x0a` Request/Response

The client sends encrypted BAP id `0x0a` with context `3` during the clean
stage-18/19 flow. The same-id parser route exists, but it is the direct idx-0
field-1 path. The clean stage-19 request is sent through local table idx `1`;
that entry's response-id slot returns BAP id `0x0b`, and its queued completion
path reaches the field-2 promotion callback. The earlier status-style `0x0b`
probe still remains invalid because it was not encoded as the generated idx-1
payload.

Static parser mapping:

```text
parser registration loop: 0x00414fb4..0x00415010
parser list:              0x0175faf4
id 0x0a object:           0x01906790
id 0x0a vtable:           0x012b9a18
slot0 id method:          OPD 0x01728650 -> 0x000eaef8 returns 0x0a
slot2 request encoder:    OPD 0x01728660 -> 0x00419f20 -> 0x00b4e208(..., variant 0)
slot3 response decoder:   OPD 0x01728668 -> 0x00419f54 -> 0x00b4e444(..., variant 0)
```

There are at least two `0x0a` builder paths. `0x00429df8` explicitly looks up
parser id `0x0a` and builds a generated object through internal token `0x517`,
but the observed investment sign-in request is produced by the row state machine
at `0x00294100 -> 0x00412044`, which loads literal generated token `0x1f7`:

```text
0x0029420c calls 0x00412044
0x00412090 li r5,0x1f7
```

The live encrypted BAP `0x0a` payload begins with wire bytes `01 f7`, matching
the `0x00412044` path. Treat `0x00429df8` as a separate `0x0a` family path
until runtime proves it participates in the stage-19 investment flow.

The generic response path around `0x004181cc..0x00418270` parses received
payloads through the local table entry associated with the in-flight request.
For the queued idx-1 `0x0a` request, the response-id vslot `+0x18` returns
`0x0b`, and the queued consumer `0x004182c8` parses that id before calling the
field-2 completion handler. This corrects the earlier same-id assumption: a
plain/generated same-context BAP `0x0a` reply exercises the immediate field-1
route, while the queued field-2 completion route expects BAP id `0x0b`.

The Go server now implements `-bap-0a-response`:

```text
off              do not respond
echo             same id/context, response payload equals the client request payload
zero16           same id/context, 16 zero bytes
token1f7-zero8   same id/context, schema token 0x01f7 plus eight zero bytes
token1f8-zero8   same id/context, schema token 0x01f8 plus eight zero bytes
token1f8-zero8-term same id/context, 0x01f8 plus eight zero bytes and one terminal bit byte
token1f7-msg0-handle1-raw8-term same id/context, 0x01f7 plus a candidate message-type/handle body
token1f7-msg0-handle1-raw9-term same id/context, 0x01f7 plus a shifted candidate message-type/handle body
hex:<payload>    same id/context, literal response payload bytes for bounded parser trials
id0b-token1f7-msg0-handle1-term same context, BAP id 0x0b, direction-1 0x1f7 parser probe
id0b-hex:<payload> same context, BAP id 0x0b, literal response payload bytes
```

The default is `off`, because both same-id trial payloads tested so far are
invalid:

```text
echo             immediate BAP/lobby disconnect, stage-24 cleanup +0x494 = 0xa0
zero16           immediate BAP/lobby disconnect, stage-24 cleanup +0x494 = 0xa0
token1f7-zero8   immediate BAP/lobby disconnect before first keepalive; visible centipede
token1f8-zero8   immediate BAP/lobby disconnect before first keepalive; visible centipede
token1f8-zero8-term immediate BAP/lobby disconnect before first keepalive; visible centipede
```

Same-id `0x0a` is still useful as a direct parser/field-1 diagnostic, but it is
not the queued stage-19 completion id. The live request payload captured on
2026-05-10 was:

```text
01 f7 52 50 43 53 33 5f 37 4b 43 4a 30 55 49 55 63 55
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00
c3 84 73 a5 3c 17 a7 9e 00
```

Interpreting the first two bytes as schema/token `0x01f7`, the next 16 bytes
are the local label string `RPCS3_7KCJ0UIUcU`, followed by zeroed fields and a
trailing packed/nonzero region. A temporary length-prefix diagnostic was tried
and removed; this should be treated as a structured request object, not as a
length-prefixed blob.

The client-side generator for this request is `0x00412044`. It looks up
generated token `0x1f7`, prepares a local object through `0x00b5f70c`, then
enqueues it through `0x00414da4`. `0x00b5f70c` uses schema global
`*(0x017aa7b4)` and copies a 0x30-byte local object into the encoded outgoing
object. The adjacent generated path at `0x004121a0` uses token `0x1f8`.

The `0x0a` response parser goes through `0x00419f54 -> 0x00b4e444`. It reads a
16-bit generated token from the wire, resolves the generated schema object, and
writes a compact decoded result object. The 16-byte decoded result is not the
wire body. If the parse succeeds, the decoded result can flow through
`0x0051b97c -> 0x0051cd48 -> 0x0086c154`, which is the same generated callback
dispatch machinery that can invoke the investment callbacks. The remaining task
is to encode a valid generated response object selecting entry 18, not to append
zero padding after `0x01f7` or `0x01f8`.

The token-registry direction is now bounded more tightly. The outbound
`0x00412044` request builder calls token-manager vslot `+0x130`
(`0x001bbe58`) with internal token `0x1f7`; that function scans the table
returned by vslot `+0xe4` and returns the local 16-bit entry whose entry token
matches. The inbound `0x00b4e444` response decoder reads a 16-bit wire token,
calls `0x00b602fc` to scan the same registry through vslot `+0x1f0`, and maps
the wire token back to a local entry index before decoding. The same-id `0x0a`
parser wrapper `0x00419f54` passes decode direction `0`, so the resolved
descriptor's `+0x0c` schema slot is used. The first two response bytes choose a
registry descriptor, but the useful dispatch row is still selected by the
decoded object contents, not by the raw token value alone.

A corrected stage-19 runtime dump shows the exact descriptor selected by the
live `0x1f7` request. The token-manager object is still
`*(0x0175cbcc) = 0x43f10d00`, but the descriptor table is reached by resolving
the manager's encrypted inner pointer at `tm+8` and then the encrypted
`inner+0x20c` table pointer:

```text
tm+8 -> inner 0x80076f40
inner+0x20c -> descriptor base 0x80206ee0
table = 0x80206eec
count = 0x42
row_offset = 0x10
row(i) = table + row_offset + i*0x24
desc(i) = row(i) + 0x14
```

Local descriptor `0x30` is the live same-id `0x0a` response descriptor:

```text
idx 0x30 desc=802075d0:
  word0 0x0c662090
  word1 0x00000000
  word2 0x01f70000  # wire hword 0x01f7
  word3 0x80801726  # decode-direction-0 schema
  word4 0x80801825

idx 0x31 desc=802075f4:
  word2 0x01f80000
  word3 0x808017ce
  word4 0x80801845
```

For same-id `0x00419f54 -> 0x00b4e444`, decode direction is `0`, so a direct
field-1 diagnostic body after `01 f7` must encode schema `0x80801726`. The
previous raw
`01 f7 ... message bytes ...` trials selected the correct descriptor but did
not encode that schema, which explains the immediate BAP/lobby disconnects.
For queued BAP id `0x0b`, the parser wrapper is `0x0041a00c`, which passes
decode direction `1`; descriptor word4 (`0x80801825`) is the schema slot for
the `0x01f7` response payload.

First-level inspection of `0x80801825` currently maps the generated-completion
payload as:

```text
field 0: object+0x00, nested 0x80801796, no presence flag
field 1: object+0x08, type 0x06, 64-bit scalar
field 2: object+0x10, type 0x09, 32-bit scalar
field 3: object+0x14, type 0x09, 32-bit scalar
field 4: object+0x18, nested 0x80801941, no presence flag
```

The `0x80801796` descriptor instances inspected around this table appear to
have zero fields, so the leading nested base probably consumes no payload bits.
The built-in `id0b-token1f7-msg0-handle1-term` diagnostic therefore emits:

```text
01 f7
00 00 00 00 00 00 00 01   # field 1 qword
00 00 00 00               # field 2
00 00 00 00               # field 3
00                        # zero trailing 0x80801941 presence/extension probe
```

This remains a parser-boundary probe, not protocol proof. The unresolved part
is whether the selected `0x80801941` nested descriptor is the zero-field view or
the six-field optional view seen elsewhere in the binary.

Runtime result: invalid. The short `id0b-token1f7-msg0-handle1-term` probe
disconnects immediately after the generated BAP id `0x0b` response is sent,
both with and without a preceding `direct-7b-type4-snapshot` push. This keeps
idx-1/`0x0b` as the right static route but rules out the current field-1/qword-1
body as a candidate server answer. A follow-up `id0b-echo` diagnostic, which
reused the exact client request payload under response id `0x0b`, also
disconnects immediately, so the generated completion body is not a simple echo
of the request object.

A narrower `id0b-token1f7-request-id-term` diagnostic copied only the three
identity-looking fields from the live request under schema `0x80801825`:

```text
01 f7
52 50 43 53 33 5f 37 4b   # field 1, copied from request
43 4a 30 55               # field 2, copied from request
49 55 63 55               # field 3, copied from request
00                        # zero trailing 0x80801941 optional/extension byte
```

Runtime result: invalid. `.d1/logs/server-id0b-request-id-20260510-192707.log`
reached the same clean bootflow point, queued the 19-byte payload, sent BAP id
`0x0b` context `3` after the first `0xfa` keepalive, then BAP/lobby closed
immediately at `2026-05-10T19:28:11.960-07:00`. Final screenshot:
`.d1/screenshots/rpcs3-20260510-192942.png` (centipede). This rules out a
minimal identity-only completion; the next useful target is still the exact
`0x80801941` nested payload and/or another required generated-completion field.

A repeat run sampled the investment manager flags after centipede:
`.d1/logs/server-id0b-request-id-flags-20260510-193539.log`,
`.d1/screenshots/rpcs3-20260510-193711.png`. The client sent and received the
same generated BAP id `0x0b` payload, then BAP/lobby closed at
`2026-05-10T19:36:43.117-07:00`. PINE reads after the failure showed
`manager+0x12c == 0` and `manager+0x12d == 0`. That means the payload likely
fails before `0x00295794` executes its message-type error branches; it is not
merely reaching the promotion helper with the wrong `message[0]`.

Static schema inspection currently maps the first level of `0x80801726` as a
single nested field:

```text
0x80801726 root at 0x00fc426c:
  count 1, stride 0x30
  field 0: object+0x00, nested 0x80800b1a, no presence flag
```

The referenced `0x80800b1a` schema appears in multiple roots. The instance
adjacent to `0x80801726` expands to a nested `0x8080148a` object at object
offset `0x00`, then scalar-like data around offsets `0x18`, `0x20`, and
`0x24`. A separate `0x80800b1a` root at `0x010060f4` has a clearer two-field
shape:

```text
0x80800b1a root at 0x010060f4:
  count 2, stride 0x30
  field 0: object+0x00, nested 0x808043c6, no presence flag
  field 1: object+0x28, type 0x0a, 64-bit scalar, no presence flag
```

`0x808043c6` is a 0x24-byte identity-like schema made of byte-width scalar
fields. This explains why the live request body after `01 f7` looks like a
36-byte local identity/string object followed by an 8-byte nonzero field and a
terminal bit byte. The adjacent `0x8080148a` at `0x00fc42b8` is the next
generated descriptor header after the `0x80801726` field block, not the nested
root for this path.

The structurally valid body template is therefore:

```text
01 f7
<36 identity/body bytes>
<8 scalar bytes>
00  # no-extension flag bit, byte-aligned in this schema
```

It does not mean the response can echo the request. A delayed echo trial after
the `0x7b` status-2 row-prep push was rejected with an immediate BAP/lobby close
and visible `centipede`. The response needs different semantic selector/span
contents; another concrete payload trial is guessing unless the values are tied
to the generated entry-18 dispatch path and the status-2 investment row
identity.

Do not confuse this token-registry descriptor table with the generated
dispatch row table rooted at `0x80076d90`/`0x80133884`. They both have 66 local
entries in this flow, but the registry table maps wire hwords to schema
handles, while the generated dispatch table maps local rows to runtime types
and callbacks. In the generated dispatch table, local row `0x30` is the row
whose runtime type is `0x8080345b` and whose callbacks include the entry-18
investment promotion path.

The generated dispatch table descriptor at `0x0125d310` points at
`0x01781f18` with 21 entries. Each entry is 12 bytes:
`{runtime_type_ptr, field_rows, row_count}`. The investment-relevant row is
entry 18:

```text
entry 18 runtime type 0x8080345b, fields 0x0125d278, count 3
  0x0174fc78 -> 0x000a62a0
  0x0174fc80 -> 0x00bb89a8
  0x0174fc88 -> 0x00bb8a40

entry 19 runtime type 0x80803418, fields 0x0125d2a8, count 3
  0x0174fc98 -> 0x000a62a0
  0x0174fca0 -> 0x00bb8b24
  0x0174fca8 -> 0x00ed5d54
```

Entry 18 uses the identity/body callbacks needed for investment sign-in.
`0x00bb89a8` copies the six-qword identity into `*(0x017ba76c)`, while
`0x00bb8a40` decodes the message-body schema `*(0x017aa7b8)` and calls
`0x00295794`, the status-2 to status-3 investment row promotion helper.

Entry selection is not driven directly by the BAP id `0x0a`, token `0x01f7`,
or the three callback spans passed to `0x0086c154`. A live initialized-memory
read showed:

```text
0x0176c1f0 -> 0x01abc8c0  # generated dispatch hash/table base
0x01879628 -> 0x00000006  # registered descriptor count
0x0187962c list:
  0x01238440
  0x0123dda0
  0x012407f0
  0x01252430
  0x0125d310  # descriptor containing entry 18/19
  0x011d7070
```

`0x00885ff8` fills `0x01781f18` from runtime schema globals and registers
`0x0125d310` by calling `0x0010df8c`. The callback resolver
`0x0086c154` then selects a function pointer from the decoded generated
object's selector fields:

```text
r3 = generated dispatch object + 0x20
r4 = span A
r5 = span B
r6 = span C

selector key  = *(u32 *)(object + 0x08)
selector bias = *(u32 *)(object + 0x0c)
tag/off pair  = result of 0x00188aa8(object)
table base    = *(0x0176c1f0)
```

The three spans are callback arguments. They do not choose entry 18. The
unresolved server-side problem is the response wire object whose decoded
selector fields resolve to runtime type `0x8080345b` and field row
`0x0125d278`.

Runtime schema reads on 2026-05-10 showed:

```text
*(0x017aa7b4) = 0x01a22068  # 0x1f7 helper path
*(0x017aa7b8) = 0x01a22078  # 0x00bb8a40 message-body schema global
*(0x017aa7bc) = 0x01a22088  # adjacent 0x1f8 helper path
*(0x017ba71c) = 0x01a3e9d8  # middle span schema
*(0x017ba76c) = 0x01a3ed58  # identity/selection object
```

The schema roots use a relative field-list pointer at `root+0x54`. Parsing the
initialized roots showed:

```text
0x1f7 root 0x00fc420c: one nested field at object offset 0x0; object stride 0x30
0x1f8 root 0x00fdb2c4: one scalar field at object offset 0x0; width 64 bits; object stride 0x08
message-body root 0x00f764dc: five fields at offsets 0x0, 0x8, 0x10, 0x14, 0x18
```

The `0x00b4e208` encoder writes the generated token, calls the schema encoder,
then writes a final extension/no-extra-data flag bit. That means the rejected
ten-byte `token1f8-zero8` payload may have ended before this terminal bit. This
does not make `0x1f8` a known-good response schema; it only gives a narrow
parser-boundary test.

The server can also delay a configured same-id `0x0a` reply until after the
first encrypted `0xfa` keepalive with:

```text
-bap-0a-trigger first-keepalive
```

This is a diagnostic only. The immediate zero-body `0x0a` responses disconnected
before the first keepalive, so they could not be combined with the known
status-2-producing `0x7b` investment row push. Delaying the response lets the
server send the first `0x7b` row-preparation push before testing a candidate
`0x0a` response payload. If a delayed payload works, the next step is to prove
whether real servers also send the response at that point or whether this is
only masking an ordering dependency in the local trial setup.

The two `token1f7-msg0-handle1-*` modes are bounded parser trials derived from
the current stage-19 promotion model, not protocol facts. They try to provide a
message type `0` plus a nonzero handle-like qword for the
`0x00bb8a40 -> 0x00295794` path after a `0x7b` push has prepared the investment
row:

```text
token1f7-msg0-handle1-raw8-term: 01 f7 00 00 00 00 00 00 00 01 00
token1f7-msg0-handle1-raw9-term: 01 f7 00 00 00 00 00 00 00 00 01 00
```

Do not broaden these into a large brute-force matrix. If both fail, return to
mapping the generated token/dispatch object that reaches entry 18.

Runtime result for both `token1f7-msg0-handle1-*` modes: rejected. With RPCS3
`Bind address` restored to `0.0.0.0`, the client reached the clean flow and
sent encrypted BAP `0x0a`:

```text
000a0000000301f752504353335f374b434a305549556355...
```

The server queued the same-id response, replied to the first `0xfa` keepalive,
sent `direct-7b-type4-snapshot`, then sent the queued `0x0a` payload. The two
tested payloads were:

```text
raw8: 01 f7 00 00 00 00 00 00 00 01 00
raw9: 01 f7 00 00 00 00 00 00 00 00 01 00
```

In both cases, the client immediately closed BAP/lobby and entered cleanup with
`stage24+0x494 = 0xa0`. A transient investment table read before cleanup showed
the `0x7b` push had begun affecting the investment table, but the invalid
`0x0a` response caused cleanup before any promotion could complete. This rules
out both handle-position candidates and reinforces that the response must be a
real generated object selected through the token/dispatch registry, not a raw
message-body fragment after `0x01f7`.

The adjacent `0x1f8` generator at `0x004121a0` uses `0x00b5f828`, whose helper
copies only 8 bytes from the local object. The server has one narrow diagnostic
mode based on that static shape:

```text
-bap-0a-response token1f8-zero8
payload: 01 f8 00 00 00 00 00 00 00 00
```

This is not the final protocol contract; it is a bounded test candidate for
whether the same-id `0x0a` parser accepts the adjacent generated response token.
The follow-up terminal-bit variant is:

```text
-bap-0a-response token1f8-zero8-term
payload: 01 f8 00 00 00 00 00 00 00 00 00
```

Runtime result: rejected. In
`.d1/logs/server-token1f8term-20260510-141312.log`, the client reached the same
flow (`/SignOn`, Demonware `/auth/`, `/m`, BAP login, `0x79`, `0x12e`) and then
closed BAP/lobby immediately after receiving the same-id encrypted `0x0a`
response with this 11-byte payload. The screenshot
`.d1/screenshots/token1f8term-20260510-141312-after.png` shows `centipede`. No
`0xfa` keepalive occurred after the `0x0a` response. This rules out the missing
terminal-bit-byte theory for raw `0x1f8` zero-body responses.

Runtime result: rejected. In
`.d1/logs/server-token1f8-20260510-135527.log`, the client accepted sign-on,
Demonware auth, `/m`, BAP login, `0x79`, and `0x12e`, then disconnected
immediately after the same-id encrypted `0x0a` response using this payload. The
screenshot `.d1/screenshots/token1f8-20260510-135527-after.png` shows
`centipede`. No `0xfa` keepalive occurred after the `0x0a` response, so no
`0x7b` push was sent. Do not keep iterating on raw `0x01f8` plus zero padding
as the stage-19 answer.

## Raw Investment Messages

Static tracing of the raw registered-message table ties two raw IDs directly to
the investment managers:

```text
0x00295a74 constructor near strings:
  0x011dd7ec "investment_user_manager"
  0x011dd804 "investment_presence_manager"

0x00295b60 register raw id 0x24 with object 0x018da7d8
0x00295b70 register raw id 0x2b with object 0x018da7dc
```

The raw `0x24` wrapper uses schema pointer `*(0x017ba7d8)` and the raw `0x2b`
wrapper uses `*(0x017ba7dc)`. The corresponding schema object tokens are:

```text
raw 0x24 schema object 0x01a3f9a8 -> token 0x99038e11
raw 0x2b schema object 0x01a3f9b8 -> token 0xdd7caa75
```

The generated investment callbacks receive already-decoded span/pointer pairs.
`0x00bb89a8` decodes an identity-like object and a `*(0x017ba76c)` object, then
copies six qwords from the first decoded object into the second object's
`+0x08..+0x30` identity fields. `0x00bb8a40` then decodes its message-body
object through `*(0x017aa7b8)` and another `*(0x017ba76c)` object, uses the
small accessor at `0x0001290c` to recover each span's data pointer, and calls
`0x00295794` when the investment manager is live:

```text
0x017aa7b8 -> object 0x01a22078
0x017ba76c -> object 0x01a3ed58 -> token 0xae1df3a3
```

`0x00295794` is the stage-19 promotion path:

```text
message[0] == 4:
  manager+0x12d = 1, which makes stage 19 clean up with param 0xa7

message[0] != 0 && message[0] != 4:
  manager+0x12c = 1

message[0] == 0:
  find an existing investment row with status 2
  compare the incoming six-qword identity with the selected identity
  set replacement row status to 3
  copy qword message+0x08 into row+0x10
  publish the updated row through 0x00295588
```

This makes raw `0x24`/`0x2b` the current high-signal area for a clean stage-19
fix. The unresolved piece is the upstream BAP/Demonware carrier that causes the
client to dispatch the decoded payload into `0x00bb8a40`.

The generic event queue consumer at `0x001e3054` first gives a registered
external handler at `DAT_018bed70` a chance to consume an event. If that handler
does not consume it, the consumer switches on event byte `event[0]` with jump
table base `0x011cb478`:

```text
0x001e30bc read event[0]
0x001e30d4 table base 0x011cb478
0x001e30ec call 0x00262a80(raw-event dispatcher)
0x001e30f4 mark event consumed without raw dispatch
```

The earlier `0x011db478` address was a `+0x10000` mistake. The real table shows
that raw/event IDs `0x24` and `0x2b` land at `0x001e30ec`, so they are allowed
to reach `0x00262a80` and the investment registered-message objects. BAP
network pushes are different: `0x0051bdf4` queues simulation event `0x12`,
which is consumed by the BAP/event handler path and applied at
`0x00824f60 -> 0x00417270`, rather than falling through the raw dispatcher.

A live PINE scan of the BAP `0x7b` parent/child descriptor table
`*(0x019068c4)` did not find `0xae1df3a3` or `0x99038e11` in the parent
child-class descriptors for parent IDs `0..15`. The previous scan also looked
for `0x72a170b6`, but that target came from the now-corrected
`0x017ba7b8`/`0x017aa7b8` address mistake. The known
type4/class2 token `0x264e4bef` appears at parent `1` class `2` and parent `4`
class `2`, matching the earlier working type4/class2 child trials. This argues
that the stage-19 promotion callback is probably not a plain BAP `0x7b` child
under the currently known parent classes.

The promotion callback itself is referenced through a generated schema/dispatch
table, not as a direct BAP state handler:

```text
0x0174fc88 OPD -> 0x00bb8a40
0x01781f18 variant table includes entry 18 -> fields at 0x0125d278, count 3
```

Entry 18's three fields are:

```text
0x0125d278 token 0xb114e44c, flags 0x01000001 -> OPD 0x0174fc78 -> 0x000a62a0
0x0125d288 token 0xcd5140f9, flags 0x03000001 -> OPD 0x0174fc80 -> 0x00bb89a8
0x0125d298 token 0xcd5140f9, flags 0x03000001 -> OPD 0x0174fc88 -> 0x00bb8a40
```

This is the strongest current hint that the missing stage-19 message is a
data-driven profile/investment notification carried by some BAP/app layer, not
a hard-coded BAP id like `0x7b` by itself.

Because BAP id `0xa1` is a state-table handler with a variable-blob parser and
it calls into the BAP app/update path (`0x0051c3b8 -> 0x00414da4`), the server
has a narrow diagnostic mode for the next runtime check:

```text
-bap-push-mode direct-7b-type4-snapshot-a1-emptyblob
```

It sends the known status-2-producing `0x7b` type-4 snapshot, followed by a
parser-valid empty kind-2 `0xa1` blob:

```text
02 00 00 00 00 00 00 00 00
```

This is only a carrier probe. It should either be replaced with a real
notification payload once the table walker is mapped, or removed if runtime
shows it disconnects or has no useful effect.

Runtime result: the empty `0xa1` blob had no useful effect. Sent after the
known status-2-producing `0x7b` snapshot on the first `0xfa` keepalive, it did
not immediately hard-fail the parser, but the client still closed BAP/lobby a
few seconds later with visible error `chicken`. PINE showed manager cleanup
`0xa1`, stage 19 still at local `7` with `+0x34 == 2`, and stage 24
`+0x494 == 0xa1`. Treat this as evidence that a real `0xa1` body, if `0xa1` is
involved at all, must carry a structured app/update notification rather than an
empty variable blob.

## Raw Event Queue / Registered Message Probe

The raw registered-message dispatcher is downstream of decoded simulation-event
queues, not the same layer as bdLobby type-2 outer pushes or direct BAP push
ids. Current static landmarks:

```text
0x001e3200  generic event enqueue/allocation helper
0x001e3510  generic event submit helper
0x001e3054  processes one queued raw message and switches on msg[0]
0x001e30ec  accepted switch cases call 0x00262a80(msg)
0x00262a80  registered raw-message table lookup and handler call
```

`tools/patch_eboot.py --patch-raw-event-queue-markers` records these boundaries
under marker tags `0x0dd0` through `0x0dd4`. Combine it with
`--patch-bap-push-dispatch-markers` when testing whether a candidate server push
both enters the live BAP push handler and later materializes as a queued raw
`0x1d`/`0x1e` registered message.

## BAP Parser/State Dispatch Lead

The BAP parser/state path has two related registration tables:

```text
0x0051c1e0 initializes state-handler object pointers at 0x0190ae0c...
0x0051b460 initializes a larger parser/object pointer table at 0x0190ad84...
0x0051b448 indexes a pointer table at 0x01760194
```

Runtime mapping previously identified the smaller state-handler table order:

```text
0x017601f8[0]  -> id 0x7b
0x017601f8[1]  -> id 0x7c
0x017601f8[2]  -> id 9
0x017601f8[3]  -> id 0x1b
0x017601f8[4]  -> id 0xa0
0x017601f8[5]  -> id 0xa1
0x017601f8[6]  -> id 0x64
0x017601f8[7]  -> id 6
0x017601f8[8]  -> id 8
0x017601f8[9]  -> id 0x12d
0x017601f8[10] -> id 0x14
0x017601f8[11] -> id 0x1c
```

The larger table beginning at `0x01760194` is also indexed through
`0x0051b448`. The high-signal entries are now mapped enough to identify the
generic `0x0a` family:

```text
idx 00: objptr 0x0190ad88, vtable 0x012bc9a0
  id slot returns 0x0a
  sibling id slot returns 0x0b
  generic helpers 0x0051b908 / 0x0051b97c / 0x0051b9d8

idx 01: objptr 0x0190ad84, vtable 0x012bc968
  id slot returns 0x0a
  sibling id slot returns 0x0b
  generic helpers 0x0051b908 / 0x0051b97c / 0x0051b9d8
```

Other nearby rows from the same pass:

```text
idx 02 id 0x06/0x07       idx 03 id 0x07
idx 04 id 0xa1/0xa2       idx 05 id 0xa2
idx 08 id 0x6e/0x70       idx 15 id 0x12/0x13
idx 20 id 0x28/0x12e/0x12f
```

The `0x0a` family vtables feed these generic dispatch helpers:

```text
0x0051b908 -> validates parser slot through 0x00411048/0x0041109c,
              then calls 0x0051cc98.
0x0051b97c -> validates parser slot through 0x00411048/0x0041109c,
              then calls 0x0051cd48.
0x0051b9d8 -> validates parser slot through 0x00411048/0x0041109c,
              then calls 0x0051ce6c.
```

These are the strongest current candidates for the path that takes a decoded
BAP payload and turns it into data-driven callbacks. One confirmed downstream
edge is:

```text
0x0051cd48
  -> extracts up to three decoded spans via 0x00410fa0, 0x00411048,
     and 0x00412178(schema *(0x017ba71c))
  -> calls 0x0086c154(object+0x20, span_a, span_b, span_c)
```

`0x0086c154` and sibling helper `0x00886190` dynamically call a generated
callback selected through `*(0x0176c1f0)`. The promotion callback
`0x00bb8a40` is present in the generated descriptor table initialized by
`0x00885ff8`:

```text
0x00885ff8 fills table 0x01781f18
0x0125d310: table=0x01781f18, count=0x15
0x0088617c passes descriptor 0x0125d310 to 0x0010df8c
```

The current model for `0x0086c154` is:

```text
0x0051cd48 calls 0x0086c154(object+0x20, span_a, span_b, span_c)

0x0086c154:
  0x00188aa8(object) copies object+4 and derives a tag/off pair
  key     = *(u32 *)(object+0x08)
  bias    = *(u32 *)(object+0x0c)
  bucket  = key hash/split through *(0x0176c1f0)
  record  = bucket record + bias + derived offset
  target  = function pointer selected through the derived tag
  target(span_a, span_b, span_c)
```

Therefore, after `0x00b4e444` accepts a same-id BAP `0x0a` response, the
decoded response token and schema object must produce the correct dispatch
object. The callback spans are still important for `0x00bb89a8` and
`0x00bb8a40`, but they are not enough to reach those callbacks unless the
selector object first resolves to entry 18.

Follow-up disassembly tightened this boundary:

```text
0x0051b97c
  lhz decoded_result+0
  0x00411048(token) must return a valid table row
  0x0041109c(token) resolves the same token to the generated dispatch object
  0x0051cd48(dispatch_object, token, decoded_result, schema)

0x0051cd48
  span A = decoded_result+4 interpreted through schema from 0x00410fa0(token)
  span B = decoded_result+8/+0xc interpreted through *(0x017ba71c), if present
  span C = caller/schema-derived span from 0x00411048(token)
  0x0086c154(dispatch_object+0x20, span_a, span_b, span_c)
```

So the first halfword of a successful same-id `0x0a` response is not merely a
schema selector for payload decoding. It also drives `0x0041109c`, which chooses
the generated dispatch object whose `+0x20` selector is used by `0x0086c154`.
The remaining clean task is to identify the response token whose dispatch object
routes to entry 18 (`0x8080345b`) and then encode spans that satisfy
`0x00bb89a8` and `0x00bb8a40`.

This ties the stage-19 promotion callback to the generic data-driven BAP
dispatch machinery, but it still does not identify the exact BAP id or wire
shape. The next high-signal static task is to finish mapping
`0x01760194`/`0x0190ad84` entries back to concrete BAP ids, then inspect the
parser vtable slot that feeds the `0x0051b97c -> 0x0051cd48 -> 0x0086c154`
path.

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

## Stage-19 `0x1f7` Response Semantics

The same-id encrypted BAP `0x0a` response token `01 f7` resolves through
`0x0041109c` to generated row `0x30`, whose runtime type is `0x8080345b`.
That is the entry-18 generated dispatch object with callbacks
`0x00bb89a8` and `0x00bb8a40`; no new response token is currently indicated.

`0x00bb89a8` and `0x00bb8a40` both call `0x0001290c` on their span argument.
For this path `0x0001290c` simply returns the span pointer at `span+4`; it does
not perform schema conversion. The primary decoded `0x1f7` object is therefore
used directly as both:

```text
identity source copied by 0x00bb89a8 into *(0x017ba76c)
message body consumed by 0x00bb8a40 -> 0x00295794
```

This explains the delayed echo rejection: the request object begins with ASCII
`R` (`0x52`), while `0x00295794` treats message byte `0` as the only promotion
path. Byte `4` sets cleanup `+0x12d`; other nonzero values set error byte
`+0x12c`.

The next focused candidate is:

```text
-bap-0a-response token1f7-msg0-id1-handle1-term
```

It encodes the full structural `0x1f7` body, not the older truncated raw body:

```text
01 f7
00 00 00 00 00 00 00 00  # message type 0 in byte 0
00 00 00 00 00 00 00 01  # qword at message+8 / identity+8
00 ...                   # remaining 20 identity bytes
00 00 00 00 00 00 00 01  # scalar at decoded +0x28
00                       # no-extension bit
```

This is still a diagnostic candidate, but it is tied to the real entry-18
callback semantics. If it fails, the next likely unknown is the selected
identity object returned by `0x00298774`/`DAT_018ea990`, not the response token
or the outer `0x1f7` schema.

Runtime result on 2026-05-10: rejected. The client closed BAP and the
Demonware lobby immediately after the delayed `0x7b` snapshot and this queued
same-id `0x0a` response; screenshot
`.d1/screenshots/rpcs3-20260510-174843.png` showed `centipede`. Do not retry
the all-zero identity plus qword-1 body as a likely fix. The next unknown is
the route that invokes the field-2 selector for `0x00bb8a40`.

Follow-up static pass confirmed `0x0086c154` selects exactly one generated
field callback. The same-id encrypted BAP `0x0a` slot-3 path
`0x0051b97c -> 0x0051cd48` passes `dispatch_object+0x20`, whose live object
for row `0x30` is:

```text
8080345b 00000001 80a583df 00000050
```

The first word selects generated entry 18 and the second word selects field
index 1:

```text
0x0125d288 -> OPD 0x0174fc80 -> 0x00bb89a8
```

`0x0086c154` has a single indirect call site and no loop over the three fields.
The promotion callback would be selected by the adjacent field-2 object at
`dispatch_object+0x34`:

```text
8080345b 00000002 ...
0x0125d298 -> OPD 0x0174fc88 -> 0x00bb8a40
```

The sibling helper `0x0051ce6c` dispatches through that selector. The next
clean protocol task is to identify the BAP/raw carrier that reaches
`0x0051ce6c` or another equivalent field-2 dispatch, not to keep changing the
outer `0x1f7` response body.

## Stage-19 Table-Index Dispatch Split

`0x00414da4` preserves its `r4` argument as a local table index and passes it to
`0x00417f30`. `0x00417f30` then calls `0x0051b448(index)` and uses the returned
object's vtable to decide whether a decoded message is processed immediately or
queued as a simulation event.

The important split for the `0x0a`/investment family is:

```text
idx 0 -> object 0x0190ad88, vtable 0x012bc9a0
  id slot returns 0x0a
  vslot +0x0c -> 0x0007de30 returns 0
  path stays immediate and reaches the same-id response field-1 selector

idx 1 -> object 0x0190ad84, vtable 0x012bc968
  id slot returns 0x0a
  response-id slot +0x18 returns 0x0b
  vslot +0x0c -> 0x000a62a0 returns 1
  path queues through 0x008244d0
  queued consumer 0x004182c8 calls vslot +0x2c
  vslot +0x2c -> 0x0051b9d8 -> 0x0051ce6c -> field-2 selector
```

This makes table index `1`, not just BAP id `0x0a`, the natural route to
`0x00bb8a40`. The same-id encrypted `0x0a` response trials reached the direct
field-1 selector (`0x0051b97c -> 0x0051cd48`) and therefore could copy identity
state but could not promote the status-2 investment row on their own. The
queued completion candidate is now BAP id `0x0b` with the same request context
and a generated payload that decodes through the direction-1 `0x01f7`
descriptor schema (`0x80801825`).

The xrefs into `0x00414da4` also explain why the previous `0xa1` empty-blob
trial was not a route to promotion:

```text
0x0051c520  BAP 0xa1 handler passes table idx 5
0x0051c674  sibling BAP handler passes table idx 9
```

Neither is the queued idx-1 `0x0a` family object.

The stage-19 request builder is the high-signal idx-1 caller:

```text
0x00294100 -> 0x00412044
0x00412090  li r5,0x1f7
0x00412188  li r4,1
0x00412194  bl 0x00414da4
```

`0x00294100` is also the clearest status-state map for this stage. It scans the
single investment row and branches on the row's leading status byte:

```text
status 0: no active row; wait
status 1: build/send the 0x1f7 idx-1 request through 0x00412044,
          then copy the row locally as status 2
status 2: request is in flight; wait for promotion
status 3: ready path; consume the row's handle/data and publish local state
```

That makes the encrypted BAP `0x0a` request the client's real stage-19 request,
not just a random keepalive-side probe. The server-side response needs to
complete/promote that in-flight row from status `2` to status `3`.

The adjacent generated handler uses the direct idx-0 route:

```text
0x004121a0
0x004121ec  li r5,0x1f8
0x004122cc  li r4,0
0x004122d8  bl 0x00414da4
```

Other idx-1 generated callers found in the same table family are:

```text
0x004115f4 token 0x068 -> idx 1
0x00411750 token 0x069 -> idx 1
0x004119f4 token 0x131 -> idx 1
0x0041258c token 0x2bd -> idx 1
0x004126e8 token 0x2be -> idx 1
```

They share the same pattern: build a generated local object, ask the
token-manager vslot `+0x130` for the wire halfword, require
`FUN_00414540(0) == 3`, and call `0x00414da4` with table index `1`. The
stage-19 live path is still the `0x1f7` caller above, but these siblings are
useful for understanding the broader queued-message family.

Follow-up static work confirms the queued completion route really is BAP id
`0x0b`, not a same-id `0x0a` response:

```text
0x004182c8
  object = 0x0051b448(idx)
  response_id = object.vslot+0x18()      # idx 1 returns 0x0b
  parser = 0x0041501c(response_id)
  parser.vslot+0x0c(payload, len, out)   # 0x0b direction-1 generated decode
  object.vslot+0x2c(...)                 # idx 1 field-2 dispatcher
```

The relevant `0x0b` parser vtable starts at `0x01728688`. Its parse slots are
the direction-1 wrappers:

```text
0x00419fd8 -> 0x00b4e208(..., direction=1)
0x0041a00c -> 0x00b4e444(..., direction=1)
```

`0x00b4e444` first reads a 16-bit token from the payload. For the live
stage-19 request this is `0x01f7`; descriptor row `0x30` maps decode direction
1 to schema token `0x80801825`.

## Generated 0x0b Completion Schema

The static `0x80801825` root at `0x00f7653c` has object/stride size `0xe0`:

```text
field 0: +0x00 nested 0x80801796, no presence, zero-field root, consumes 0 bits
field 1: +0x08 type 6/u64, no presence, 64 bits
field 2: +0x10 type 9/u32, no presence, 32 bits
field 3: +0x14 type 9/u32, no presence, 32 bits
field 4: +0x18 nested 0x80801941, no outer presence
```

The selected `0x80801941` root at `0x01100030` has object/stride size `0xc8`
and six optional fields:

```text
field 0: +0x00 type 6/u64, presence bit, 64 bits if present
field 1: +0x08 type 6/u64, presence bit, 64 bits if present
field 2: +0x10 nested 0x808045f0, presence bit
field 3: +0x3c nested 0x808046e7, presence bit
field 4: +0x90 nested 0x808047ad, presence bit
field 5: +0xc4 type 9/u32, presence bit, 32 bits if present
```

A minimal absent `0x80801941` trailer is therefore six zero presence bits plus
the generated decoder's trailing no-extra-data bit, byte padded as `00`.

The minimal structural `0x0b` payload after the token is:

```text
01 f7
00 00 00 00 00 00 00 01   # 0x80801825 field 1, qword at message+0x08
00 00 00 00               # field 2
00 00 00 00               # field 3
00                         # six absent 0x80801941 bits + terminal bit
```

This is exactly what the existing server mode
`id0b-token1f7-msg0-handle1-term` sends. Runtime still disconnects immediately
after receiving it, so the next blocker is not simply missing the obvious
optional-field terminator. The most likely remaining causes are:

```text
- the queued response arrives with the wrong BAP context or timing;
- the direction-1 generated parse succeeds, but the follow-up queue/matching
  check rejects the decoded object before 0x00295794;
- span C does not decode to the six-qword identity for the in-flight status-2
  row, so the field-2 callback cannot promote the row cleanly.
```

Before more payload guessing, the next high-signal diagnostic is a narrow client
marker around `0x004182c8`: record whether parser vslot `+0x0c` returns true,
whether object vslot `+0x2c` is called, and whether `0x00295794` is reached.
That keeps the patch diagnostic scoped to parser/dispatch observation rather
than forcing bootflow progress.

That marker now exists as `tools/patch_eboot.py
--patch-bap0b-completion-markers`. It writes to `0x01a72f60`:

```text
+0x00 last tag:
      0x0b10 inbound response path entered
      0x0b11 response-path state gate reached
      0x0b12 inbound response payload parsed
      0x0b13 decoded event applied through 0x00417740
      0x0b01 queued-completion parser boundary
      0x0b02 queued-completion dispatcher returned
      0x0b03 promotion helper entered
+0x04 parser return
+0x08 parser consumed length
+0x0c dispatcher return
+0x10..+0x28 r3..r9 at 0x00295794 entry
+0x34 response-path manager state
+0x38 inbound response parser return
+0x3c inbound response consumed length
+0x40 decoded event table index
+0x44 decoded event payload length
+0x48..+0x60 r4..r10 before 0x00417740
+0x64/+0x68 inbound response entry r3/r4
+0x6c 0x00417740 return
```

Runtime with `EBOOT.d1bap0bmark.elf` and server mode
`id0b-token1f7-msg0-handle1-term` reached SignOn, bdAuth, lobby auth, `/m`,
BAP login/NAT, sent BAP id `0x0b` context `3`, then disconnected. The marker
result was:

```text
tag                  = 0x0b13
response_state       = 1
response_parser_ret  = 1
response_consumed    = 0x40
event_index          = 1
event_payload_len    = 0x2f
apply args r4..r10   = 0, 1, 0x40130280, 0x40, 0x40110210, 0x2f, 0x40130210
apply_ret            = 0x43db1500
queued completion    = not reached: +0x04/+0x08/+0x0c and +0x10..+0x28 stayed zero
```

This changes the next blocker. The generated id `0x0b` payload parses through
the inbound response path and becomes a table-index-1 event, but `0x00417740`
does not lead into `0x004182c8` before disconnect. The next target is the
event application/simulation queue path at `0x00417740` and its callees, not
another generated `0x80801825` payload guess.

`0x00bb8a40` does not depend on the field-1 identity-copy callback as an
external side effect. It decodes both inputs in the same field-2 callback:

```text
span A -> *(0x017aa7b8) -> message body pointer
span C -> *(0x017ba76c) -> six-qword identity object
0x00bb8a40 -> 0x00295794(investment_mgr, identity qwords, message_ptr)
```

`0x00295794` then reads `message[0]`. Value `0` is the promotion path, value
`4` sets cleanup `+0x12d`, and other nonzero values set error `+0x12c`. On the
promotion path it scans status-2 rows, compares the supplied identity, writes
the qword at `message+0x08` into the row, and promotes the row to status `3`.

So a clean server fix must reach `0x0051ce6c` or an equivalent field-2 dispatch
with both spans present. A better field-1 same-id `0x0a` response can at most
exercise `0x00bb89a8`; it cannot promote the row by itself.

### 2026-05-10 Follow-Up: Event Apply Queue State

The `--patch-bap0b-completion-markers` patch was extended to observe
`0x00417740`'s queue path without forcing any bootflow state. The latest stable
marker layout additionally records:

```text
+0x70 apply validator return
+0x74/+0x78/+0x7c primary queue count/capacity/cursor at validation
+0x80 allocation return
+0x84/+0x88 primary queue count/cursor at allocation
+0x8c commit virtual-call return
+0x90 queued row pointer
+0x94/+0x98/+0x9c optional in-function process gate/count/cursor
+0xa0/+0xa4 optional in-function process-loop type/index
+0xa8 optional final callback return
+0xac/+0xb0/+0xb4 outer dispatcher manager/row/state
+0xb8..+0xd4 queued completion entry r3..r10
+0xd8..+0xe8 readiness predicate manager/count/cursor/return
+0xec..+0x114 queue-drain entry args/counters and return/cursor
```

Two runs with the existing
`id0b-token1f7-msg0-handle1-term` response, one delayed until the first
keepalive and one immediate, produced the same marker shape:

```text
last tag             = 0x0b23
response_state       = 1
response_parser_ret  = 1
response_consumed    = 0x40
event_index          = 1
event_payload_len    = 0x2f
apply_validator_ret  = 1
apply_alloc_ret      = nonzero row pointer
apply_commit_ret     = nonzero
apply_row_ptr        = nonzero
outer_dispatch_mgr   = 0
outer_dispatch_row   = 0
outer_dispatch_state = 0
completion entry     = not reached
completion parser    = not reached
promotion helper     = not reached
```

The accepted row had the expected table index/type `1` and preserved the
original 0x2f-byte generated request context, but the normal queued completion
consumer at `0x004182c8` still did not run before the client closed BAP and the
Demonware lobby. This makes the current `id0b-token1f7-msg0-handle1-term`
payload a useful parser-boundary proof, not a valid stage-19 answer.

Static follow-up through Ghidra:

```text
0x004185b8  primary-queue readiness/age check
0x0041865c  drain one primary queue row and advance manager+0x2124
0x004188bc  move/reset primary rows and optionally mirror to secondary queue
0x00418d80  process secondary queue rows and can call 0x008248cc
0x004192c8  cleanup/reset both queues and finally clear manager+0x8c
0x00419774  returns whether manager+0x8c is nonzero
0x00419dcc  simulation event handler; chooses 0x00418530 or 0x0041849c
```

`0x004192c8` is especially important: the decompiler shows it walks the primary
queue, clears row memory, drains the secondary queue, frees `manager+0x41c0`,
and then writes `manager+0x8c = 0`. If markers are read after the centipede
cleanup, zeroed queue counters can be cleanup aftermath rather than proof the
row was never created. The stable runtime markers still prove the dispatcher
was not reached before cleanup because all entry/dispatch marker slots stayed
zero.

A broader event-handler marker was briefly prototyped around `0x00419dcc`, but
the first generated EBOOT paused RPCS3 before SignOn with an SPU fatal
(`Unknown STOP code: 0x5`). That probe was removed from `tools/patch_eboot.py`
and should not be used as evidence about the protocol. Future marker expansion
needs a smaller, separately dry-run/runtime-verified cave rather than adding
many branch sites at once.

### 2026-05-10 Follow-Up: Queue Drain Proof

A later single run with `EBOOT.d1bap0bqueue.elf` and the same
`id0b-token1f7-msg0-handle1-term` server response proved the accepted row is
also drained from the primary queue:

```text
last tag                          = 0x0b41
readiness latest manager          = 0x405b5b30
readiness latest return           = 0
drain manager                     = 0x405b5b30
drain args r4/r5/r6/r7            = 3, 0xd01927a8, 0xd01927ac, 0xd01927a0
drain entry queue count           = 1
drain entry processed cursor      = 0
drain entry queue cursor          = 0
drain return                      = 1
drain after queue count           = 1
drain after processed cursor      = 1
```

`0x0041865c` is therefore reached and returns success for this generated
`0x0b` row. The current blocker is downstream of the primary response queue:
simulation-event delivery into `0x00419dcc`/`0x0041849c`, or the actual
completion parser/dispatcher once that delivery happens. Because the final tag
can be overwritten by a later readiness poll, the next runtime read must include
the full marker window, especially `+0xac..+0xd4` and `+0x04..+0x2c`, before
claiming whether outer dispatch or completion did or did not run in that trial.

The promotion-entry marker was also corrected to preserve and record `r10`.
That matters because `0x00295794` copies `r10` into `r31` immediately after the
prologue and then reads `message[0]` through it.

Static mapping after the queue-drain proof:

```text
0x0041865c  drains one primary row into an event serialization buffer and
            advances manager+0x2124
0x004188bc  retires the processed primary row; when the row/object requires it,
            mirrors a 0x78-byte copy into the secondary queue at manager+0x21bc
0x00418d80  processes one secondary row, rebuilds the generated object, and
            calls 0x008248cc with an event struct at stack+0x78
0x008248cc  serializes/inserts simulation event type 0x11
0x00824be0  applies/decodes simulation event type 0x11 and calls 0x00419dcc
0x00419dcc  routes to 0x0041849c, which can call the queued completion consumer
            at 0x004182c8
```

The next best marker target is therefore `0x004188bc`/`0x00418d80` and the
`0x0041912c -> 0x008248cc` call, not the generated BAP payload. This should show
whether the drained primary row is mirrored into the secondary queue and whether
the simulation event type `0x11` insertion succeeds before BAP closes.

### 2026-05-10 Correction: Real Secondary Queue Processor

The previous paragraph is superseded by a later Ghidra pass and runtime marker
trial. `0x00418d80` was a bad target for the next diagnostic. Ghidra's decompile
of `0x004192c8` shows the real queue processing/cleanup function for this
manager:

```text
0x004192c8  enter queue processor/cleanup
0x00419318  primary-row pointer load path
0x00419498  primary queue drain/clear loop
0x00419510  secondary queue count check
0x00419524  secondary queue cursor load
0x00419544  secondary-row class/message id load
0x00419550  class handler lookup result
0x00419590  secondary callback target before bctrl
0x00419598  secondary callback return value
0x004196c0  secondary queue drain/clear loop
```

The latest runtime with corrected markers proved:

```text
id0b-token1f7-msg0-handle1-term parses as BAP id 0x0b
the response event is accepted as table index 1
the primary response queue drains successfully
0x004188bc retires the primary row
the row is mirrored into the secondary queue: manager+0x21b8 changes 0 -> 1
0x004192c8 did not run before RPCS3 paused on a null-PC PPU fault
queued completion 0x004182c8 and investment promotion 0x00295794 were not reached
```

That means the current blocker is no longer "can we make a parseable `0x0b`
response?" It is now either:

```text
1. the scheduler/caller that should invoke 0x004192c8 is not running before BAP
   teardown,
2. the mirrored secondary row is malformed enough that a later callback would
   jump through a null/invalid target,
3. a diagnostic marker is still perturbing state, although the latest null-PC
   fault also occurs after clean primary drain/mirror evidence.
```

For the next session, inspect callers/scheduler state for `0x004192c8` in
Ghidra before adding more server payload variants. Also build tooling to dump
the marker window with labels automatically; reading raw `read32` output by hand
is now too error-prone.

### 2026-05-10 Generated 0x0b Dispatcher Span Model

Later static inspection of the idx-1 generated completion path shows that the
`0x0b` wire body is only one of the callback inputs. The response object route
is:

```text
idx 1 response id slot -> 0x0b
vslot +0x2c -> 0x0051b9d8
0x0051b9d8 -> 0x0051ce6c
0x0051ce6c -> 0x0086c154(dispatch_object+0x34, spanA, spanB, spanC)
field-2 callback -> 0x00bb8a40
0x00bb8a40 -> 0x00295794
```

`0x0051ce6c` builds the callback spans separately:

```text
span A  generated message body decoded from the response payload
span B  optional payload span from the intermediate event object
span C  original row/header pointer decoded through the descriptor returned by
        0x00411048
```

This matters for the current minimal generated response:

```text
01 f7 00 00 00 00 00 00 00 01 00 00 00 00 00 00 00 00 00
```

That body is structurally valid for the root token `0x01f7` /
descriptor `0x80801825` and can be accepted into the queue, but it does not
directly encode the identity object consumed by `0x00bb8a40`. That identity is
expected through span C. The next protocol question is therefore whether the
server's request/response ordering leaves a valid original row/header for span
C by the time the secondary event is dispatched.

### 2026-05-10 Response Queue/Event Path Correction

Static inspection of the request/response queue path corrected one older
assumption: `0x004192c8` is not the normal generated-completion dispatcher for
the stage-19 `0x0b` response. The normal path is split into three phases:

```text
0x00414da4  original generated request setup
0x00417f30  outgoing generated request packager/dispatcher
0x004181cc  incoming response/event parser
0x00417740  accepted response queue insert
0x0041865c  queued-row serializer/drain
0x00419dcc  simulation event replay
0x0041849c  replay route for manager+0x8c == 1
0x004182c8  generated response completion consumer
```

For the stage-19 request, `0x00414da4` builds an 88-byte original request header
on stack. It copies 74 bytes from the request argument at header offset `0`, then
writes the high/low halves of the token argument into header offsets `0x50` and
`0x54`. That header becomes the original-row/span-C source for later completion.

`0x00417f30` is reached from the original generated request setup. If the idx-1
object says it needs queued handling (`vslot +0x0c -> 1`), it allocates a large
request/event object, stores:

```text
+0x00 current event/sequence from manager+0x41c4
+0x04 manager+0x90
+0x08 response id/index argument
+0x0c decoded payload handle
+0x10.. original 88-byte request header
```

and then serializes that object through `0x008244d0`. If the object does not
require queued handling, `0x00417f30` calls `0x00417740` directly with the same
original header. The inbound response/event replay path around `0x004181cc`
parses a returned event and also calls `0x00417740` with the original header and
decoded payload handle.

`0x00417740` is the queue insert function. It allocates a 0x78-byte queue row,
copies a compact row header plus the original request header into that row, and
increments the primary pending count at manager offset `0x120`. The row layout
observed from the insert/drain code is:

```text
+0x00 event sequence
+0x04 generated table index / response object id
+0x08 response id/index argument
+0x0c decoded payload handle
+0x10 allocation/helper field
+0x18 flags byte
+0x20 optional qword field 1
+0x28 optional qword field 2
+0x30 optional qword field 3
+0x38 optional u32 field 4
+0x3c optional u16 field 5
+0x3e optional blob/string field 6
+0x70 queue timestamp/sentinel
```

`0x0041865c` drains a pending row into an outgoing event. It writes the row's
generated index and response id/index back to its output parameters, serializes
the optional fields according to the flags byte at `+0x18`, stores the serialized
payload handle at the output event's `+0x80`, and advances the drain cursor at
manager offset `0x2124`.

`0x00419dcc` then replays simulation events. If the live/network gate
`0x66c1fc && 0x66c2d4` is false, it picks the per-manager instance from
global `0x019068a0 + event[1] * 16840` and calls `0x0041849c`. That route
requires manager `+0x8c == 1` before it calls `0x004182c8`. The alternate route
`0x00418530` uses a null placeholder argument in place of the manager pointer,
so it is unlikely to be the normal stage-19 promotion path.

Ghidra decompilation shows those two gates are game-instance/simulation state,
not response-body fields:

```c
0x0066c1fc:
  DAT_0197ede0 != 0 &&
  DAT_0197ede0[0x2740] != 0 &&
  DAT_0197ede0[0] == 0 &&
  DAT_0197ede0[1] != 0

0x0066c2d4:
  DAT_0197ede0 != 0 &&
  (DAT_0197ede0[0] != 0 || DAT_0197ede0[1] != 0) &&
  *DAT_0197ede4 != 0
```

The next GDB probe should read `DAT_0197ede0`, `DAT_0197ede4`, the bytes at
`DAT_0197ede0+0/+1/+0x2740`, event words `+0/+4/+8/+0xec/+0x200f0`, and
manager `+0x8c` using base `0x019068a0` at the first `0x00419dcc` hit after
sending generated `0x0b`. A hit at `0x00419dfc` means both gates were true and
the client is taking the alternate `0x00418530` path; a hit at `0x00419e20`
means fallback manager replay into `0x0041849c`. This will distinguish "wrong
replay branch" from "right replay branch but manager state rejects completion".

This keeps the current server-side question narrow: our `0x0b` payload can parse,
but the client closes before the queue/event replay demonstrably reaches
`0x004182c8 -> 0x0051b9d8 -> 0x0051ce6c -> 0x00bb8a40`. The next runtime probe
should verify the actual branch through `0x00419dcc` and the decoded event row
fields, rather than adding more guessed optional fields to `0x80801941`.

2026-05-10 runtime caveat: the first GDB probe accepted software breakpoints at
`0x00419dcc`, `0x00419dfc`, and `0x00419e20`, but none fired before the
generated `0x0b` response led to BAP/lobby close. Hardware breakpoints were
rejected by RPCS3's stub, and attaching GDB itself stops the emulator until
`continue`. This does not prove `0x00419dcc` is impossible, but it makes the
next useful reverse-engineering target the upstream event producer/decoder
around `0x00824be0` rather than more response-body guessing.

Follow-up static correction: `0x00824be0` is the type-`0x11` decode/apply side,
but the generated response path also has a serialize/local-dispatch side:

```text
0x008248cc  serializes/inserts type-0x11 object
0x008248b0  calls 0x00419d90 if serialization status is clean
0x00419d90  derives manager from object[1] through DAT_019068a0
0x004181cc  parses the generated response object when manager+0x8c == 1
0x00418270  schema parser return check
0x004182b4  call into 0x00417740 queue insert on parse success
0x00417740  queue insert
0x0041865c  primary queue drain/serialize
0x004182c8  generated completion consumer
```

This route explains why `0x00419dcc` may not be the first useful live
breakpoint for the generated `0x0b` response. The next runtime probe should use
`tools/rpcs3_gdb_probe.py response-dispatch --continue-after-hit` and capture
which of these addresses fires after the server sends the delayed `0x0b`.

The first live response-dispatch attempt was inconclusive because RPCS3's GDB
stub stopped on the recurring `SIGTRAP` at `0x000f7cf8` immediately after
continue. No watched dispatch address printed. `tools/rpcs3_gdb_probe.py` now
emits `handle SIGTRAP nostop noprint pass`; rerun the probe before treating
`0x004181cc` or `0x004182c8` as ruled out.

Practical update: GDB attach/continue is still not reliable enough on the
current RPCS3/macOS build, so the active runtime diagnostic is now
`tools/patch_eboot.py --patch-bap0b-secondary-markers`. It instruments only the
post-primary-queue area already identified as the blocker:

```text
0x004188bc  primary-row retire entry
0x00418b50  primary-row retire return/mirror result
0x004192c8  secondary queue processor entry
0x00419544  secondary row before generated handler lookup
0x00419550  generated handler lookup result
0x00419590  callback target before bctrl
0x00419598  callback return
```

Use `tools/read_bap0b_markers.py` to decode the marker window at `0x01a72f60`.
This is marker-only instrumentation; it should not be interpreted as a clean
server success path by itself.

First run of this restored marker patch hit the null-PC fault after the client
sent BAP `0x0a` but before the server sent generated BAP `0x0b`; no BAP `0xfa`
keepalive arrived to trigger the queued response. The marker window showed
`0x0b51` primary-row retire/mirror, but that cannot be attributed to the
generated `0x0b` row because the generated response had not gone out. Refine
the marker to record/predicate row identity before using the retire/secondary
markers as protocol evidence.

2026-05-10 correction after row-identity and parser-wrapper markers:

```text
server mode:
  -bap-0a-trigger immediate
  -bap-0a-response id0b-token1f7-msg0-handle1-term

observed:
  generated encrypted BAP id 0x0b context 3 is sent
  RPCS3 pauses on null-PC immediately afterward
  primary-row retire marker row contains the live outgoing 0x0a request body
  0x0041a00c BAP 0x0b parser wrapper marker does not fire
  0x004182c8 generated-completion consumer markers do not fire
```

So the current short generated `0x0b` body is **not** proven to parse or enqueue
in this clean marker-only setup. The known-good conclusion is narrower: the
client accepts the session far enough to send the real encrypted `0x0a` request,
and the server can send an encrypted BAP id `0x0b` response, but the client
faults before the static `0x0b` generated parser wrapper is entered.

Treat previous rows saying "`id0b-token1f7-msg0-handle1-term` parses/enqueues"
as historical/ambiguous until reproduced with one of:

```text
0x0041a00c parser-wrapper entry marker hit
0x004181cc response-path parser marker hit with row identity
0x004182c8 generated-completion consumer marker hit
```

The next protocol/RE target is the BAP response id dispatch layer that resolves
the received encrypted id `0x0b` to the parser OPD. A null parser object, null
OPD, or wrong table index there would explain the null-PC fault while leaving
the parser-wrapper marker untouched.

2026-05-11 parser-lookup correction: the BAP parser table itself is not the
null target for generated id `0x0b`.

Live marker values after the server sent generated encrypted BAP id `0x0b`:

```text
parser_lookup_shifted_index = 0x2c  # id 0x0b
parser_lookup_table_base    = 0x0175fba8
parser_lookup_result        = 0x01906794
parser_lookup_lr            = 0x00418ce4
```

`0x00418ce4` is in the primary queue drain path, immediately after
`bl 0x0041501c`. That caller then loads parser object vtable slot `+0`:

```text
0x00418ce0  bl 0x0041501c
0x00418ce4  lwz r4,0(r3)
0x00418ce8  lwz r4,0(r4)
0x00418cec  lwz r4,0(r4)
0x00418cf0  mtctr r4
0x00418cf4  bctrl
```

The live parser object chain is non-null:

```text
table[0x0b]      = 0x01906794
object[0]        = 0x012b9a40
vtable[0] OPD    = 0x01728688
OPD code         = 0x000614a0  # decompiles to "return 0xb"
vtable[0x0c] OPD = 0x017286a0
OPD code         = 0x0041a00c
```

So the current null-PC is not explained by a missing id-table entry or null
slot-0 OPD. The `0x0041a00c` wrapper marker also did not fire because the live
caller used slot `+0`, while `0x0041a00c` is behind another vtable slot. The
post-retire marker run then recorded that this caller and the next outer BAP
pump layer return normally:

```text
primary_drain_slot0_target        = 0x000614a0
primary_drain_slot0_ret           = 0x0000000b
primary_ret_epilogue_saved_lr     = 0x007c4950
caller_epilogue_return_r3         = 1
caller_epilogue_saved_lr          = 0x007c4de0
outer_virtual_target              = 0x004185b8
outer_virtual_ret                 = 0
outer_epilogue_return_r3          = 1
outer_epilogue_saved_lr           = 0x007c53c8
```

Current fault boundary:

```text
server sends generated encrypted BAP id 0x0b
0x00418cf4 slot-0 id method returns normally
0x007c47d8 caller returns normally
0x007c4c7c outer BAP pump caller returns normally
0x007c5318 high BAP/profile tick returns 0
0x007c5cf4 state-machine tick returns 0 with state 7
client later null-PC faults after returning to 0x00414a70
```

The next protocol/RE target is therefore the higher-level caller loop around
`0x00414a70`, not the parser table or immediate BAP retirement path. Static
context shows this loop resolves BAP/profile state-machine objects from
`manager+0x6780` and calls `0x007c5cf4` after the `0x007c5f94` and
`0x007c2b04` checks pass.

2026-05-11 scheduler correction: the fault boundary moved past the bootflow
caller loop and into normal scheduler/event processing after return to
`0x0079740c`.

The marker-only EBOOT now records scheduler callbacks. Latest live values:

```text
scheduler_global_target      = 0x00693a6c
scheduler_global_ret         = 0
scheduler_event_target       = 0x00122090
scheduler_inner_target       = 0x002fef8c
scheduler_inner_ret          = 1
bootflow_caller_epilogue_lr  = 0x0079740c
```

So the null-PC is not explained by:

```text
BAP id 0x0b parser table lookup
BAP primary drain slot-0 OPD
outer BAP pump virtual callback
high BAP/profile tick
0x00414940 bootflow loop return
first scheduler event callback target
first inner callback inside 0x00122090
```

The current BAP response is still semantically wrong for investment sign-in:
promotion markers and generated-completion markers stay zero, and stage 19
remains at local state `+0x30=7`, `+0x34=2`. But do not spend more time on
parser table null hypotheses; the parser/scheduler markers have ruled those
out.

`id0b-token1f7-entry18-selector-term` is also an invalid candidate. It was a
diagnostic response based on the generated callback resolver reading
`object+0x08/+0x0c` and the suspected entry-18 type `0x8080345b`; runtime
behavior was unchanged from `id0b-token1f7-msg0-handle1-term`.

2026-05-11 scheduler follow-up: the post-inner/completion markers show that
`0x00122090` sometimes reaches the completion block and calls `0x00121e40`, but
the observed queue-pop return was `0`:

```text
scheduler_completion_event_field10 = 0x00812001
scheduler_completion_event_field14 = 0x03ff4002
scheduler_lookup_arg_r3            = 0x4423af80
scheduler_lookup_arg_r4            = 0x4423af98
scheduler_lookup_ret               = 0
```

Static disassembly says `0x00121e40` is a ring/queue pop helper. In this caller,
a zero return branches back to the normal exit at `0x00122100`; it is not a
null function pointer call by itself.

The final marker before the null-PC crash was still `last_tag=0x0bf2`, with
`scheduler_inner_target=0x002fef8c`. The `0x0bf3`-`0x0bf5` slots were populated
by earlier scheduler events, but the crashing event appears to enter the
`0x002fef8c` inner callback and never reach the post-inner marker. The next BAP
diagnostic should narrow the call chain inside `0x002fef8c` rather than chase
the already-ruled-out parser table, BAP pump, or empty completion queue paths.

2026-05-11 scheduler/callee update: fixed-point markers in `0x0079666c` show the null-PC after generated BAP `0x0b` reaches the large init block and passes the first init call. The last marker is `0x0c1a` at `0x0079671c`; the client does not reach the coarse marker at `0x00796798`. The next protocol/RE target is the init-call group from `0x00796724` through `0x00796794`, not the BAP parser table or the empty scheduler completion queue.

2026-05-11 correction: clean baseline after generated BAP `0x0b` is Centipede, not a null-PC crash. Server log `.d1/runlogs/server-baseline-20260511-023525.log` shows the implemented path completes through `0x0a`, first keepalive `0xfa`, and generated encrypted `0x0b`; the client then closes BAP/lobby and the UI shows `centipede`. The next BAP work should focus on the semantic contents/timing of the investment/profile response, not the diagnostic scheduler null-PC path.

## 2026-05-11 Correction: Stage19 Callback Hypothesis Needs Revalidation

A narrow marker around the suspected `0x00bb8a40` generated-completion callback did not fire during a clean centipede run, even though the server sent the generated encrypted BAP id `0x0b` response. The wrapped sites were:

```text
0x00bb8aac -> 0x0028d1d0 lookup gate
0x00bb8b04 -> 0x00295794 stage-row processor
```

Because those markers stayed zero, do not assume that `0x00bb8a40` is the live consumer for the current `id0b-token1f7-msg0-handle1-term` response. Older notes about this path should be treated as a hypothesis from marker-heavy runs.

The marker-free baseline still reaches centipede after generated `0x0b`; that remains the important server blocker. Before changing payload semantics further, re-map the fresh id `0x0b` drain/dispatch chain from the runtime-supported path: primary drain slot-0 target `0x000614a0` returns id `0x0b`, outer virtual target `0x004185b8` drains queued rows, and then control returns to bootflow/scheduler.

2026-05-11 follow-up: a narrower dispatch-only marker EBOOT reproduced the
clean centipede flow but did not hit `0x0041a00c` or `0x004182c8` at all.
Server log `.d1/runlogs/server-dispatch-20260511-030541.log` shows the
generated encrypted BAP id `0x0b` context `3` was sent immediately after the
`0xfa -> 0xfb` keepalive response, then the client closed BAP/lobby. Marker
readout had `last_tag=0x0000` and all dispatch/parser slots zero.

Current interpretation: the active failure is earlier than the generated
completion consumer for this server response, but not necessarily earlier than
the encrypted frame parser. Older ingress markers showed `0x004181cc` can parse
and apply the same frame as a table-index-1 event. The next useful target is
the handoff from `0x004181cc`/`0x00417740` into whatever queue or scheduler path
should later invoke `0x004182c8`.

Also re-check response ordering: the server sends delayed context-`3` after it
has already answered keepalive context `4`. That may be valid for the wire
channel but invalid for this table-index-1 completion path. Do not spend another
pass changing the `0x01f7` generated body until the handoff from event apply to
queued consumption is understood.

2026-05-11 ingress+dispatch marker result: `--patch-bap0b-ingress-markers`
combined with `--patch-bap0b-dispatch-markers` reconfirmed the exact boundary.
The generated encrypted BAP id `0x0b` response reached:

```text
0x004181cc entry
0x004181e8 manager state == 1
0x00418270 parser returned 1, consumed 0x40
0x004182b4 / 0x00417740 event apply returned 0x43db1500
```

The generated-completion consumer still did not run:

```text
0x004182c8 entry marker stayed zero
0x0041a00c parser-wrapper marker stayed zero
completion/selected-callback slots stayed zero
```

Run artifacts:

```text
.d1/runlogs/server-ingressdispatch-20260511-031350.log
.d1/screenshots/rpcs3-20260511-031602.png
```

Therefore the current response is structurally parseable as a table-index-1
inbound event, but it is not semantically becoming the pending generated
completion for the stage-19 `0x0a` request. The high-signal static/runtime target
is now inside `0x00417740` and the queue predicates it uses before work reaches
`0x004182c8`.

2026-05-11 event-apply follow-up: `--patch-bap-event-apply-markers` shows the
response gets one step farther than the prior boundary. The validator returns
`1`, allocation returns row `0x43db1500`, and the row is inserted with queue
count becoming `1`:

```text
last_tag                         = 0x0b24
apply_validator_ret              = 1
apply_alloc_ret                  = 0x43db1500
apply_row_ptr                    = 0x43db1500
apply_process_count              = 1
apply_loop_type                  = 1
apply_loop_index                 = 0
```

The generated-completion dispatcher still does not run (`0x004182c8` and
`0x0041a00c` markers stay zero). The inserted row begins:

```text
43db1500: 00000000 00000001 43d31550 0000002f
43db1510: 43d31500 00000038 00000000 00000000
```

This changes the working model: the current server response is structurally
accepted and queued, but it is not drained into generated-completion handling
before the client closes BAP/lobby. Investigate `0x004185b8`/`0x0041865c`
readiness/drain predicates and response ordering before changing the
`0x01f7` body again.

2026-05-11 ordering follow-up: server flag
`-bap-0a-first-keepalive-order before-status` was added and tested against
`EBOOT.d1bapapply.elf`. It sends the queued generated `0x0b` response for the
original `0x0a` context before the `0xfa -> 0xfb` keepalive ack. Runtime still
ended in `centipede`, and event-apply markers stayed at the same boundary:
parsed, validated, row allocated/inserted, no `0x004182c8` drain/dispatch.

This rules out simple response ordering around the first keepalive as the
primary cause. The generated row's table-index/state-id pairing or the drain
readiness predicate is now the higher-signal target.

2026-05-11 secondary queue processor follow-up: the generated `0x0b` response
does get drained into the secondary queue processor at `0x004192c8`. Runtime
markers show one secondary row, row word `+0x04 == 1`, handler lookup
`0x0051b448(1) -> 0x0190ad84`, callback target `0x0007de30`, and callback
return `0`.

The generated-completion dispatcher still does not run. A follow-up parser
object marker corrected the interpretation of this route: after the current
`id0b-token1f7-msg0-handle1-term` response, the object passed to
`0x00417740` has table/event index `1`, payload length `0x2f`, and payload
bytes beginning `01 f7 52 50 43 53 33 5f`. Those bytes are the original client
stage-19 `0x0a` request payload (`01 f7 RPCS3_...`), not the 19-byte server
response body.

Current interpretation: the response parser accepts the server frame enough to
select or resurrect the pending request as a table-index-1 event, then
secondary queue processing routes that event to object `0x0190ad84` and vslot
target `0x0007de30`, which returns `0`. The missing protocol piece is therefore
not basic encryption, framing, or table-index parsing; it is the response fields
or route flags needed to convert the pending stage-19 request into a generated
completion path (`0x004182c8` / suspected callback family around `0x00bb8a40`)
instead of the secondary empty-stub path.

2026-05-11 primary-route check: the combined ingress/event-apply/router marker
EBOOT `EBOOT.d1routerprimary.elf` also instrumented primary queue callback sites
`0x00419368` and `0x00419370`. In the current `id0b-token1f7-msg0-handle1-term`
run, those primary markers stayed zero while the secondary queue markers fired:

```text
secondary_router_primary_count   = 0
secondary_router_secondary_count = 1
secondary_router_row_word_04     = 1
secondary_router_callback_target = 0x0007de30
primary_router_callback_target   = 0
```

So the current response is not briefly passing through the primary queue before
secondary cleanup. The protocol/server problem is earlier: the generated `0x0b`
payload is selecting the wrong event route for the pending stage-19 `0x0a`
request.

Follow-up route-decision instrumentation was added to the existing
`--patch-bap-event-apply-markers` set. It wraps `0x00418910` inside
`0x004188bc`, preserving the original virtual call, and records:

```text
retire_route_target
retire_route_arg_r4
retire_route_row_ptr
retire_route_row_word_00/+04/+08/+10/+14
retire_route_primary_count
retire_route_secondary_count
retire_route_ret
retire_secondary_alloc_ret
retire_copied_secondary_row_ptr
retire_copied_secondary_word_00/+04/+08/+10/+14
```

This marker is observational: it should identify the vtable target and predicate
that converts a primary row into a secondary row, not force the generated
completion route.

Runtime result: the route vcall target was `0x00418b60` via OPD
`0x017285c0`, called with `r4 == 0` while the primary row had:

```text
row+0x00 = 0
row+0x04 = 1
row+0x08 = 0x43d31550
row+0x10 = 0x43d31500
row+0x14 = 0x38
```

`0x00418b60` returned `0x0b`, so `0x004188bc` copied the 0x78-byte primary row
into the secondary queue. The copied secondary row then looked up class/index
`1` and called vslot `+0x28`, target `0x0007de30`, which returned `0`.

This makes the current failure more concrete: the server response is producing
a valid-but-wrong queued row. It selects the original stage-19 request row and
routes it to class/index `1` cleanup, not to a stage-19 success completion path.

The event-apply call also receives a fixed sidecar pointer at `r10 =
response_object + 0x20010`. For the current generated `0x0b` response, the
first 32 bytes of that sidecar are all zero. Static outer-parser context around
`0x008244d0`/`0x00824750` suggests this object contains four leading 32-bit
fields, a variable `field3 * 8` bit block at object+0x10, and a fixed
`0x2c0`-bit (`0x58` byte) sidecar at object+0x20010. The current server
response leaves the decoded sidecar empty, so the next protocol target is the
outer generated-response object shape, not the inner stage-19 token alone.

2026-05-11 outer-object decoder probe: `--patch-bap0b-ingress-markers` now
also records the entry to `0x00824750` and the decoded object at `0x008248b0`
before `0x00419d90` dispatches it. In a clean `id0b-token1f7-msg0-handle1-term`
centipede run, the serialized source object was already request-shaped:

```text
outer_source_len      = 0x97
outer_source_word_00  = 0
outer_source_word_04  = 0
outer_source_word_08  = 1
outer_source_word_0c  = 0x2f
outer_source_word_10  = 0x01f75250
outer_source_word_14  = 0x4353335f
outer_source_word_18  = 0x374b434a
outer_source_word_1c  = 0x30554955

outer_decoded_word_00 = 0
outer_decoded_word_04 = 0
outer_decoded_word_08 = 1
outer_decoded_word_0c = 0x2f
outer_decoded_word_10 = 0x01f75250
outer_decoded_word_14 = 0x4353335f
```

The `0x97` length equals four u32 fields, the 47-byte pending request payload,
and the 88-byte sidecar. This proves the object handed to `0x004181cc` is not a
direct copy of the 19-byte server response body with data lost later; it is the
pending outer event/request object as serialized before `0x00824750`. The next
reverse-engineering target is therefore the upstream builder/serializer path
that feeds `0x008244d0` and decides the sidecar/row fields, plus the response
parser state that should convert the pending `0x0a` request into the generated
`0x0b` completion route.

2026-05-11 sidecar correction: the earlier "sidecar empty" note only sampled
the first 32 bytes. Static inspection shows the sidecar is 0x58 bytes, with
`0x00414da4` writing token halves at sidecar `+0x50/+0x54` before `0x00417f30`
copies it into the outer object. A refined marker run with
`EBOOT.d1outerobject2.elf` showed:

```text
response_extra_word_00 = 0
response_extra_word_04 = 0
response_extra_word_08 = 0
response_extra_word_0c = 0
response_extra_word_40 = 0
response_extra_word_44 = 0
response_extra_word_50 = 1
response_extra_word_54 = 0x00876000
```

The current response therefore preserves the sidecar token tail, but still
routes the pending stage-19 request to class/index `1` secondary callback
`0x0007de30`. Next protocol question: what `0x00414da4` inputs or `0x00417f30`
queue/object fields should differ for a successful stage-19 completion.

2026-05-11 builder probe: instrumentation at `0x00417f30` entry and
`0x00418138` before the `0x008244d0` serializer showed the bad object already
exists before serialization:

```text
builder_arg_r4              = 1
builder_arg_r7              = 0x10
builder_sidecar_word_50     = 1
builder_sidecar_word_54     = 0x00876000

serialize_object_word_08    = 1
serialize_object_word_0c    = 0x2f
serialize_object_word_10    = 0x01f75250
serialize_object_word_14    = 0x4353335f
serialize_object_word_18    = 0x374b434a
serialize_object_word_1c    = 0x30554955
serialize_sidecar_word_50   = 1
serialize_sidecar_word_54   = 0x00876000
serialize_ret               = 1
```

This moves the working boundary one step earlier: the serializer/decoder pair
is behaving consistently. The active question is which caller/parser state
chooses `0x00414da4 -> 0x00417f30` arguments for the generated `0x0b`
completion, especially class/index `1`, payload pointer/length, and the token
tail.

A direct-call scan found the runtime class/index and length constants in a
small subset of `0x00414da4` callers:

```text
r4 == 1, r7 == 0x10 callers:
0x00411744
0x004118a4
0x00411b64
0x00412194
0x004126dc
0x00412848
```

Those call sites are now better targets than the serializer. They should reveal
which branch/parser result interprets the generated `0x0b` as the current
class/index-1 pending request route.

2026-05-11 enqueue caller probe: a runtime marker at `0x00414da4` captured the
actual caller for the current generated `0x0b` run:

```text
enqueue_caller_lr = 0x00412198
enqueue_arg_r4    = 1
enqueue_arg_r7    = 0x10
enqueue_arg_r8    = 0x00000001_00876000
```

The call site is `0x00412194`, inside the `FUN_00412044` stage-19 request
builder that loads generated token `0x1f7`. This means the outer object seen
by `0x00824750 -> 0x004181cc` is the pending request object created when the
client sent BAP `0x0a`, not a response object built after the server reply.

The protocol boundary is now: encode a BAP id `0x0b` body that causes the
pending `FUN_00412044` request to complete through its generated-completion
path, instead of retiring the pending class/index-1 row into secondary callback
`0x0007de30`.

2026-05-11 optional-scalar response probe: the server mode
`id0b-token1f7-msg0-handle1-opt-scalars-term` populated the scalar-looking
optional fields of nested `0x80801941`:

```text
01f7
0000000000000001
00000000
00000000
8000000000000000
c000000000000000
4400000004
```

This did not change the runtime route. The client still showed centipede after
generated BAP id `0x0b`, `retire_route_ret` stayed `0x0b`, the secondary
callback target stayed `0x0007de30`, and row words `+0x18..+0x2c` stayed zero.
The object being retired still exposed the original stage-19 request payload
starting at `0x01f75250` with payload length `0x2f`; the generated 39-byte
response body is not what is copied into the queued row sidecar.

The next useful marker is not another guessed `0x80801941` payload. Capture the
decoded result object/manager state passed from `0x004181cc` into
`0x00417740`, then inspect the state used by `0x004188bc -> 0x00418b60` when
the pending row is retired. That boundary should reveal whether the server body
is decoded into a separate result object, rejected by class/index-1 matching, or
only used as an acknowledgement to retire the original pending request.

2026-05-11 decoded-result marker: the `r6` object passed from `0x004181cc` to
`0x00417740` is request-derived. With the optional-scalar response mode, the
recorded words were:

```text
response_result_ptr      = 0x40130280
response_result_word_00  = 0x00300000
response_result_word_04  = 0x40130290
response_result_word_08  = 0
response_result_word_0c  = 0
response_result_word_10  = 0x52504353  # "RPCS"
response_result_word_14  = 0x335f374b  # "3_7K"
response_result_word_18  = 0x434a3055  # "CJ0U"
response_result_word_1c  = 0x49556355  # "IUcU"
response_result_word_38  = 0xc38473a5
response_result_word_3c  = 0x3c17a79e
```

So neither the queued row nor the decoded-result object contains the generated
39-byte optional-scalar response body. The body appears to be used earlier to
match/unblock the pending request; then `0x00417740` applies the original
stage-19 request object/result tuple. The active protocol question is now the
class/index-1 pending-request completion contract: what must the BAP id `0x0b`
body contain so the class vslot `+0x10`, parser vslot `+0x1c`, or route helper
`0x00418b60` vslot `+0x18` returns a success/completion path instead of
`retire_route_ret = 0x0b` and secondary callback `0x0007de30`.

2026-05-11 validator-marker split: `--patch-bap0b-ingress-markers` now records
only the inbound parser, decoded-result, and outer response dispatch markers.
The class-1 validator at `0x0051b908` has a separate
`--patch-bap0b-validator-markers` flag. Use that only after reproducing a clean
generated-`0x0b` run without it; the first combined validator build failed
before the encrypted `0x0a` request and therefore did not exercise the pending
request completion path.

2026-05-11 parser-object probe: class/index `1` uses parser object
`0x01906790`, vtable `0x012b9a18`. Its slot `+0x14` target is `0x00419f90`,
which forwards to `0x00b19810` and returns the leading `u16` from the decoded
result object. Its slot `+0x1c` target is `0x0007de30`, the empty callback.
This means the current generated `0x0b` body is not reaching a rich
generated-completion parser; it releases the pending stage-19 row, then the row
is retired through the class/index-1 secondary path. Next focus: why
`0x008248b0`/the event dispatcher does not select
`0x00419dcc -> 0x00418530` generated-completion routing for this response.

2026-05-11 simulation-event boundary probe: the direct encrypted `0x0b`
inbound response path is `0x00824750 -> 0x00419d90 -> 0x004181cc`. The
type-`0x11` replay path is separate: `0x008248cc` serializes/inserts the replay
event, while `0x00824be0 -> 0x00419dcc` decodes/replays it. The new
`--patch-bap-sim-event-markers` flag records those four boundaries so we can
tell whether the queued row ever becomes the replay event that reaches
`0x0041849c`/`0x004182c8`.

Runtime result for that probe: after the generated encrypted BAP `0x0b`
context `3` response, the direct inbound parser returned success and the row
retired through `0x00418b60` with return `0x0b`. The secondary queue callback
target was still `0x0007de30`. All type-`0x11` simulation-event markers stayed
zero, including the serialize entry, insert return, replay decoder entry, and
`0x00419dcc` dispatch. This proves the current server response is not merely
taking the wrong replay branch; it never creates/replays the type-`0x11` event
before BAP teardown.

Static check of `0x00418b60`: it scans manager primary and secondary queues for
a row whose `word_00` matches its `r4` argument, resolves the class handler from
`row+0x04`, then calls handler vslot `+0x18` and parser slot `+0x00`. For the
current class/index-1 row that returns id `0x0b`; it is not the type-`0x11`
builder. The type-`0x11` builder is `0x00418d80`, reaching
`0x0041912c -> 0x008248cc`, and the current row does not select that OPD.

2026-05-11 type-`0x11` builder entry probe: added
`--patch-bap-type11-builder-markers` to record whether `0x00418d80` is reached
and, if it is, where it exits before `0x008248cc`. Marker tags:

```text
0x0d70  0x00418d80 entry/generic args and secondary queue count/cursor/table
0x0d71  selected secondary row pointer and key row words
0x0d72  class vslot +0x18 route id and parser object from 0x0041501c
0x0d73  parser flag byte before the `0x10` branch
0x0d74  parser status halfword before the `0xc8` branch
0x0d75  object passed to `0x008248cc` and serializer return
```

The current expected diagnostic result is binary: if these stay zero while
`0x0d40..0x0d45` secondary no-op markers still fire, the generated `0x0b` row is
only taking the cleanup/secondary-callback processor and never enters the
type-`0x11` replay builder.

2026-05-11 type-`0x11` builder runtime correction: the builder markers did fire.
The current generated encrypted BAP `0x0b` response reaches `0x00418d80`, selects
the secondary row, resolves route id `0x0b`, and gets parser object
`0x01906794`. The branch blocker is the status gate inside the builder:

```text
type11_builder_flag_byte       = 0x18
type11_builder_status_halfword = 0x01f7
```

The flag byte has bit `0x10` set, so the first gate passes. The status halfword
is compared against `0x00c8`; because the current response produces `0x01f7`,
execution takes the non-success path and the serializer marker at
`0x0041912c -> 0x008248cc` does not fire. That makes the active protocol
question narrower: the BAP `0x0b` generated-completion body must decode a
success/status value of `0x00c8` at this parser accessor, instead of surfacing
the root `0x01f7` token as the status.

2026-05-11 status-prefixed BAP `0x0b` result: the new server mode
`id0b-statusc8-token1f7-msg0-handle1-term` prepends `00 c8` to the existing
direction-1 generated-completion payload:

```text
00c8 01f7 0000000000000001 00000000 00000000 00
```

Runtime markers show this is the right status-wrapper convention:

```text
type11_builder_status_halfword = 0x00c8
type11_builder_serialize_obj   = nonzero
sim_serialize_entry_arg_r3     = nonzero
sim_serialize_insert_handle    = nonzero
```

The client now passes the type-`0x11` builder status gate and inserts a
simulation event. It still closes BAP/lobby about five seconds later, and the
type-`0x11` replay markers (`0x00824be0`, `0x00824cfc`, `0x00419dcc`) remain
zero. The next protocol boundary is therefore event replay/queue consumption,
not the top-level BAP `0x0b` status field.

Caveat: a follow-up global event-queue marker wrapping `0x001e3510` and
`0x001e3620` paused before SignOn with an SPU illegal instruction after only an
unrelated early event type `0x48` submit. Treat that marker build as too
invasive. The reliable evidence remains the prior status-prefixed run, which
reached `0x008248cc` and returned a nonzero handle from `0x001e3200`.

2026-05-11 insert/gate caveat: the first post-`0x001e3200` copy-gate marker
patched both `0x00824b84` and `0x00824b88`, which are adjacent load/compare
instructions. That run recorded a nonzero stack handle at insert return but
zero at the following gate, with no original instruction in between. Treat that
as marker-interference until reproduced. The active marker now patches only
`0x00824b84`, replays both original instructions in one cave, and records:

```text
type11_insert_gate_marker_hit
type11_insert_gate_loaded_r4
type11_insert_gate_stack_handle
```

Use those values, plus the copy-start and submit markers, to decide whether the
status-prefixed `0x0b` response really produces a type-`0x11` event handle that
is copied/submitted for replay.

2026-05-11 replay-router result: the tightened insert/gate run confirmed the
status-prefixed generated BAP `0x0b` body now reaches all the way through event
submit and replay decode:

```text
type11_copy_handle_ptr     = nonzero
type11_submit_ptr          = nonzero
sim_replay_entry_arg_r3    = nonzero
sim_replay_dispatch_arg_r3 = 0x40110200
router_entry_arg_r3        = 0x40110200
```

The remaining `centipede` is no longer explained by failing to create or replay
the type-`0x11` event. `0x00419dcc` runs, but selects fallback route
`0x0041849c` instead of generated-completion route `0x00418530`:

```text
router_gate1_ret = 1
router_gate2_ret = 0
```

The route decision is:

```text
if 0x0066c1fc() && 0x0066c2d4():
    0x00418530(event)  # calls 0x004182c8 generated-completion path
else:
    0x0041849c(manager, event)  # fallback path
```

Static summaries:

```text
0x0066c1fc:
  DAT_0197ede0 != NULL
  *(DAT_0197ede0 + 0x2740) != 0
  *(DAT_0197ede0 + 0) == 0
  *(DAT_0197ede0 + 1) != 0

0x0066c2d4:
  DAT_0197ede0 != NULL
  (*(DAT_0197ede0 + 0) != 0 || *(DAT_0197ede0 + 1) != 0)
  *DAT_0197ede4 != 0
```

Since gate1 passed, gate2 most likely failed because `*DAT_0197ede4` was zero.
The known setter `0x0066c31c(arg)` writes that value; xrefs at `0x008187e8`
and `0x008187f4` set it to `0` or `1` based on a caller state word. This is now
the next protocol/state boundary: find what legitimate server/account/profile
state should make the client set that route-enable value before replay, rather
than forcing `0x00419dcc` to take the generated route.

2026-05-11 route-state probe result: `--patch-bap-route-state-markers` confirmed
that the route-enable setter did not run during the status-prefixed `0x0b`
trial. The direct router markers are still:

```text
router_gate1_ret = 1
router_gate2_ret = 0
```

The route-state gate marker at `0x0066c2d4` is broad and can be overwritten by
other callers after the router decision, so use the router markers above as the
reliable boundary. Static follow-up found that the setter is reached from the
callback around `0x00818794`, which reads `*(FUN_007988f8() + 4)` and calls
`0x0066c31c(1)` for mode `1` or `0x0066c31c(0)` for mode `2`. That callback
appears to be referenced from a profile/account lifecycle table rather than as
a direct call. The next server-side question is what account/profile/activity
message sequence makes that lifecycle state become mode `1` before generated
completion replay.

The valid bootstrap-push rerun with `direct-bootstrap-valid-14-zero` did send
the five existing bootstrap pushes before generated encrypted `0x0b`, but the
route setter still did not run and `router_gate2_ret` stayed zero. This rules
out that current bootstrap push set as sufficient route-state initialization;
it does not rule out a better-formed profile/account/activity push.

2026-05-11 live descriptor resolver update: `tools/resolve_bap7b_descriptors.py`
now resolves BAP `0x7b` child descriptor handles through the live schema
registry. The registry pointer at `0x0175c1f0` is an owner pointer and must be
dereferenced twice. The bucket calculation is the PowerPC hash sequence from
the resolver, not just `handle >> 13`.

Current resolved descriptors:

```text
parent 0 class 0: handle 0x80801921 -> schema 0x01022ed8 token 0x1d7bb8f6
parent 0 class 1: handle 0x808017fd -> schema 0x00fd0b04 token 0xa0a1bc80
parent 1 class 2: handle 0x80801732 -> schema 0x00f89c08 token 0x264e4bef
parent 4 class 2: handle 0x80801732 -> schema 0x00f89c08 token 0x264e4bef
parent 4 class 1: handle 0x80801743 -> schema 0x00f88a18 token 0x242b2f61
parent 5 class 3: handle 0x80801941 -> schema 0x010fffd0 token 0xf3eabc94
```

Parent `0`, class `1` schema object `0x00fd0b04` has root `0x00fd0b64`,
handle token `0x808017fd`, stride `0x7b0`, and five top-level fields. Field 0
is a present 64-bit scalar; fields 1-4 are nested handles:

```text
field0: type 6/u64, width 64
field1: nested 0x808017fc
field2: nested 0x8080181a
field3: nested 0x80801855
field4: nested 0x80801923
```

The active parent0/class1 server probe uses the resolved child header token
`0xa0a1bc80`, child key `1`, and a minimal bitstream body that sets only the
first qword to `1`:

```text
800000000000000080
```

Runtime with push mode `direct-bootstrap-valid-14-zero-7b0c1` proved that this
is not enough to initialize generated-completion routing. The status-prefixed
generated `0x0b` still reaches type-`0x11` replay and router entry, but
`router_gate2_ret` stays `0` and `route_setter_*` stays unhit.

2026-05-11 route-state initializer/activation update: the marker set now also
records `FUN_0082a698` at `0x0082a6d4` and `FUN_0066c23c` at `0x0066c254`.
The valid long run in `.d1/runlogs/markers-routeinit3-20260511.txt` showed:

```text
route_init_mode_arg       = 0
route_activate_value      = 1
route_activate_byte_01    = 1
route_activate_byte_2740  = 0
route_gate_global_value   = 0
router_gate1_ret          = 1
router_gate2_ret          = 0
```

`FUN_0081a124` initializes the world/profile route object by calling
`FUN_0066c2c0()` and passing its return value to `FUN_0082a698`. Since
`FUN_0066c2c0()` just returns `*DAT_0197ede4`, the current clean flow starts
with route word `0`, initializes object mode `2`, and never runs the
`0x00818794` callback that would call `FUN_0066c31c(1)`. The activation wrapper
`0x006885d4` does run and calls `FUN_0066c23c`, which sets
`DAT_0197ede0+0x2740 = 1`, but that only calls `FUN_008193e8`; it is not the
route-enable setter path. The next protocol target is the registered lifecycle
or server message path that makes the world/profile object mode become `1` and
invokes callback `0x00818794`.

2026-05-11 lifecycle dispatcher update: `0x00818794` is callback index `8` in
the 31-entry game-state lifecycle phase dispatched by `0x0068c4b0` from table
`0x01764664`.

```text
0x01764684 -> OPD 0x01743a68 -> target 0x00818794
```

An extra phase-entry marker at `0x0068c4c0` (`tag 0x0d95`) was briefly added
using cave `0x01273cb0`, but the resulting `EBOOT.d1routestate.elf` stalled
after manifest `/m` and never opened BAP. Since the hook did not fire in that
run, the cave write itself is the suspect. The route-state marker flag has been
returned to the prior non-lifecycle marker set; only retry this lifecycle probe
after moving it to a proven-safe cave.

Rollback validation:

```text
.d1/runlogs/server-route-validate-20260511-103227.log
.d1/runlogs/markers-route-validate-20260511-103227.txt
```

The rebuilt non-lifecycle route-state EBOOT reaches BAP again and displays
`centipede` after the generated encrypted `0x0b` response. Markers confirm the
response parses and queues (`response_parser_ret=1`,
`apply_ret=0x43db1500`), reaches type-`0x11` replay, and still falls back at
the route gate (`router_gate1_ret=1`, `router_gate2_ret=0`,
`route_setter_* = 0`). This remains the current clean server/protocol boundary.

## 2026-05-11 - Route Lifecycle Call Chain Notes

After restoring the non-lifecycle route-state marker build, static follow-up traced the route lifecycle machinery further:

```text
FUN_0068b678 main lifecycle builder/transition helper
  0x0068b6a4 calls FUN_0066c2d4 route gate
  if gate false, calls 0x0081867c
  0x0068b6c0 calls FUN_0068c2e8 (phase 3 table at 0x01764624)
  ...
  0x0068b918 calls FUN_0068c368 (phase clear table at 0x0176462c)

FUN_0068b968(param)
  calls FUN_0068b678(1, 1, 0, 0, param, 0)

0x002d4880 wrapper
  calls FUN_0068b968(r4)
  OPD at 0x01723f70
  pointer table around 0x012b7ae0 references 0x01723f70
```

The route-enable callback itself is still `0x00818794`, table index 8 of the 31-entry dispatcher `0x0068c4b0` (`0x01764664`). Direct xrefs to `0x0068c4b0` are absent, and raw data searches found `0x00818794` only in its OPD slot (`0x01743a68`). That suggests this phase is reached through an engine lifecycle/object table rather than a simple stored pointer to `0x0068c4b0`.

Current interpretation: we should locate the owner/registration path for the table around `0x012b7ae0` / OPD list `0x01723f30..0x01723ff0`, then identify what game-state transition or server response drives the later 31-callback phase. This is preferable to adding another broad marker in an unproven cave.

Concrete slot to chase next:

```text
0x012b7b40 -> 0x01723f70
0x01723f70 OPD -> 0x002d4880
0x002d4880 -> 0x0068b968(r4)
0x0068b968 -> 0x0068b678(1, 1, 0, 0, r4, 0)
```

The surrounding table at `0x012b7a20` appears to be a broad engine
object/vtable surface. Identifying the owner of this table should be more
productive than more socket/BAP instrumentation for the current route-state
blocker.

## 2026-05-11 - Route-State Source Copy Probe

Static follow-up on the route gate found the route-word owner:

```text
FUN_0066b730(param)
  DAT_0197ede0[0] = 1
  memcpy(DAT_0197ede0 + 0x10, param, 0x2730)
  memcpy(DAT_0197ede4, param + 0x2730, 0x10)
  ...
  DAT_0197ede0[0] = 0
  DAT_0197ede0[1] = 1

0x00d340fc wrapper:
  FUN_0066b730(object + 0x10)
```

For the wrapper object, the route-state source block copied into `DAT_0197ede4`
is therefore `object+0x2740`. The current route-copy probe records this source
and destination without changing behavior:

```text
tools/patch_eboot.py --patch-bap-route-copy-markers

0x0066b778 tag 0x0da8 records param, DAT_0197ede0, DAT_0197ede4, source words
0x0066b784 tag 0x0da9 records DAT_0197ede4 words after the copy
```

Runtime with the usual baseline server mode reached the normal BAP disconnect
boundary. The copied source block was all zero:

```text
route_copy_source_ptr            = 0x01ab5500
route_copy_state_ptr             = 0x700000a0
route_copy_global_ptr            = 0x404b5360
route_copy_source_word_00        = 0
route_copy_source_word_04        = 0
route_copy_source_word_08        = 0
route_copy_source_word_0c        = 0
route_copy_global_word_00_after  = 0
route_copy_global_word_04_after  = 0
route_copy_global_word_08_after  = 0
route_copy_global_word_0c_after  = 0
```

This proves `FUN_0066b730` is not discarding a valid route word. The upstream
object feeding it never received/populated the route-state 16-byte block before
the copy. The next target is not `DAT_0197ede4` itself; it is the writer or
server-driven message that should populate wrapper object `+0x2740` before
`0x00d340fc` runs.

## 2026-05-11 - Route Builder Source Object

The upstream object copy path is now:

```text
0x00302728  builds a 0x2740-byte stack object at r1+0x70
0x00302bb0  calls 0x004282d4(0x2740, r1+0x70)
0x004282d4  copies that object into the global wrapper at 0x01ab5500
0x00d340fc  later passes object+0x10 to FUN_0066b730
FUN_0066b730 copies param+0x2730 into DAT_0197ede4
```

The route source block is therefore stack `r1+0x27a0` during `0x00302728` and
global wrapper `0x01ab5500+0x2730` after `0x004282d4`.

The first route-build marker trial captured the source object after
`0x0066be30` but before the local byte clear at `0x003029f4`:

```text
source word0 = 0x1590
source +0x1581 = 0
source +0x0a51 = 0
source +0x0a50 = 0
stack route block +0x2730..+0x273c = all zero
```

Static flow explains the zero block:

```text
0x003027fc  require source+0x1581 == 0
0x00302808  require source+0x0a51 != 0
0x00302814  optionally copy source+0x0a60 when source+0x0a68 != 0
0x00302828  optionally copy source+0x0a58 when source+0x0a5c != 0
...
0x003029f0  calls 0x0066be30(1, 0, stack_object)
0x003029f4  clears byte stack+0x2734
```

Because the live source object has `+0x0a51 == 0`, the builder skips the route
construction branch before the stack route block is ever populated. The current
server work should focus on the BAP/profile/activity message that sets those
source-object fields before this builder runs; forcing `DAT_0197ede4`,
`FUN_0066c31c`, or the router branch would hide the actual missing protocol
state.

## 2026-05-11 - Route-Enabled Builder Selection

Static analysis found a second path into the route object builder:

```text
0x00302f14  route-enabled source path
  0x00302f24  call 0x0066c1fc
  0x00302f6c  call 0x0066b948, read global route wrapper
  0x003030c4  set source +0x0a51 = 1 and related flags
  0x003030fc  call 0x00302728
```

This differs from the fallback/default path through `0x00301708`, which calls
the `0x1590` constructor `0x00d24a4c` with `r6 = 0`, causing source
`+0x0a51 = 0`.

The new `--patch-bap-route-source-markers` probe records the `0x00302f14` gate
and the source object passed into `0x00302728`. With the usual baseline server
mode (`direct-bootstrap-valid-14-zero`, first-keepalive pushes, generated
`0x0b`) the client reached centipede and none of those route-source slots were
hit. That means the current server responses do not yet trigger the
route-enabled builder path; the client is still using the fallback/default path
that cannot populate the route block.

Important failed instrumentation note: hooking the generic constructor
`0x00d24a4c` perturbed the run and crashed after BAP `0x12e/0x12f` but before
the first `0xfa` keepalive. Do not use that constructor hook as part of the
normal diagnostic EBOOT.
