# 2026-08-10 Venus Fixture-Debt Static RE

## Scope

Audited the ongoing Venus loading experiments for places where request
ordinals, timing barriers, cross-capture packet substitution, or packet
omission were standing in for unknown protocol state. Inspected the current v2
server read-only; changed only Ghidra metadata and Markdown.

## Inputs

- Current notes listed by `AGENTS.md` plus packet-specific struct notes.
- Durable captures:
  - `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`;
  - `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`;
  - `captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`.
- Current v2 fixture and server paths.
- Approximately 250 ignored `.d1/runlogs/venus-mission-*` directories through
  `resume220`. These remain local/ignored; durable conclusions were extracted
  into `notes/venus-world-loading-fixture-audit.md`.
- `.d1/ps3-capture/EBOOT.1.24.elf` in the live Ghidra project.

## Run-History Audit

The late Venus experiment labels clustered around peer-prep barriers,
world-authority waits, primary response heads, atomic paired commits, resource
barriers, ordered initialization, and preparation/version projection. Trace
aggregation showed that these barriers were moving whole selected-account
bursts containing several state domains at once.

Key captured Venus activity burst shapes:

- join: `0x04/398 + 0x05/261 + 0x00/1536 + 0x0b/7297`;
- heartbeat 1: `0x01/342 + 0x02/5 + 0x05/339`;
- heartbeat 2: `0x05/6736 + 0x01/342 + 0x02/5 + 0x0b/26 +
  0x01/342 + 0x02/5 + 0x12/62`;
- later authority and membership triggers: small or full `0x0b` rows followed
  by repeated `0x01/0x02` state.

Experimental world-role traces also carried setup masks/membership, a
29,108-byte sensor row, small membership deltas, and an abandoned-entity-slot
authority claim. Verdict: the ordinal fixture map is selecting captured
activity phases, not implementing request/response semantics.

## Join Result Split

A small capture comparer paired selected-account request kind `0x03` with
response row kind `0x04`. It checked the Tower join and six Venus joins. Every
pair produced:

```text
request_body=238
result_body=398
result[0:234] == request[4:238]
result[234:238] == 00000000
remaining server tail = 160 bytes
```

Static sender analysis at `0x002742dc` showed the client serializes the native
join request using `PTR_DAT_018dedd4`, sends kind `0x03`, copies `0xfe` bytes of
native request state into selected-account offset `+0xb38`, and marks the join
outstanding. The function is now named `SendSelectedAccountJoinRequest` in
Ghidra. Together with the existing result consumer at `0x00270e4c`, this
supports `JoinResult398 = request echo + result word + host/session tail`.

## Venus Activity-Preparation Resource Pair

Extracted retail Venus resource frames:

```text
frame 13798 ctx70: type2, token e274e8af, body 0e020104
frame 13799 ctx71: type4, token eb4b8439, body 01780804100000
```

Decoded with:

```sh
python3 tools/decode_bap_schema_bits.py \
  --elf-image .d1/ps3-capture/EBOOT.1.24.elf \
  --handle 0x80801810 --payload-hex 0e020104 --max-depth 8

python3 tools/decode_bap_schema_bits.py \
  --elf-image .d1/ps3-capture/EBOOT.1.24.elf \
  --handle 0x80801743 --payload-hex 01780804100000 --max-depth 12
```

Both paths reach `0x808018db -> 0x808018e5` and decode the same four leaf
values `(0,0,2,1)`. The compact path is `root.4`; the broad selected-row path
is `root.0.7.1.0`. This is duplicated logical activity-preparation state. Exact
enum names remain unproven.

The current checked-in world-mission path omits these frames because they
trigger `NO CONNECTION` without a coherent local world/session transition.
That is a phase-coherence failure, not evidence that the rows are disposable.

## Invalidated `0x12d` Marker Attribution

The old activity-state note and patch marker comments claimed direct builder
and handler sites. Current Ghidra bytes contradict the expected originals:

```text
0x003050dc = 908306f0 = stw r4,0x6f0(r3), not mflr r0
0x003052b8 = 7c0802a6 = a different function entry, not the claimed exit
0x0051ca88 = 54843032 = rlwinm ..., not ori r31,r7,0
```

The surrounding functions were re-read statically and named:

- `AppendUniqueResolvedThreeWordRecord` at `0x00305014`: resolves an object,
  de-duplicates up to eight 12-byte records, appends at `+0x6f0`, updates count
  at `+0x6ec`.
- `ApplyResolvedSubrecords68And74` at `0x0051ca48`: resolves a handle-backed
  object, applies subrecords from `+0x68`/`+0x74` in modes 0/2, sets byte
  `+0x115`.

Neither proves the `0x12d` codec. Ghidra plate comments now warn about the
stale marker attribution.

### Fresh `0x12c/0x12d` dispatch trace

Searched for the exact PPC ID-getter sequences and followed their two vtable
xrefs:

```text
0x00478acc GetBapIdActivityStateReport12c
0x00478ad4 EncodeBapActivityStateReport40
0x00478b20 DecodeBapActivityStateReport40
0x00478b78 GetBapIdActivityState12d
0x00478b80 DecodeBapActivityState12d
0x005b2eb0 HandleBapActivityStateReport12c
0x005b45a0 HandleBapActivityState12d
```

The `0x12c` helpers copy exactly 40 bytes. The `0x12d` decoder consumes these
wire fields in order:

```text
16 bytes, 8 bytes, u16 marker 0x24, 36 bytes, u16,
16 bytes, 8 bytes, 16 bytes, u16 prefix, i16 mode,
mode 4:  u32
mode 16: eight u16
final u32
```

It accepts only mode `4` or `16`. Mode 4 totals 116 bytes; mode 16 totals 128
bytes. In the decoded 0x80-byte object the union is stored at `+0x68`, the
prefix at `+0x78`, mode at `+0x7a`, and final word at `+0x7c`. Therefore the
captured raw `0x0c020004` field is concretely `u16 prefix 0x0c02 + i16 mode 4`.
The following mode-4 word is the captured world IPv4 address and the final word
is the UDP token/cookie correlated in network captures.

The apply handler copies the 36-byte span at decoded `+0x1a`, gathers union and
control words at `+0x68..+0x7c`, and passes common blocks at `+0x00`, `+0x10`,
`+0x1a`, `+0x40`, `+0x50`, and `+0x58` to `FUN_002a78f0`. Ghidra names and
plate comments were added for the whole path.

Decompiling `0x002a78f0` recovered the persistent table it updates. The helper
is now named `FindOrAddBapActivityStateRecordByKey36`; it searches or allocates
one of 38 records at global `0x01ab5238`. Each record is `0x6c` bytes and the
active mask starts at `+0x1008`, exactly `38 * 0x6c`. Record layout:

```text
+00 final/token u32
+04 five mode/control u32 words
+18 key36
+3c block00 head [8]
+44 block10 [8]
+4c block40 head [8]
+54 block50 [8]
+5c block58 [16]
```

The full 36-byte span is used as the lookup key. Ghidra data types
`BapActivityStateRecord` and `BapActivityStateRecordTable` were created and the
table type applied at the renamed global `g_bap_activity_state_record_table`.
Wire/native types `BapActivityStateReport40`,
`BapActivityStateMode4Wire116`, `BapActivityStateMode16Wire128`, and
`BapActivityStateDecoded128` were also added.

A capture comparer then matched embedded server reports against client
reports. All six checked 116-byte `0x12d` rows contained an exact 40-byte
`0x12c` report at `[0x18:0x40]`: May 29 server frames 7345/11717/15949 match
client frame 11712, and June 9 server frames 723/724/3554 match client reports
from 716/716/3541. The persistent key is report bytes `[2:38]`; the final two
report bytes are separately decoded and excluded. An aggregate scan found 23
tracked `0x12c` reports and every one ends in `u16 2`.

This changes the architecture model: `0x12c` publishes a client peer/activity
report and `0x12d` distributes that report with server-added state, mode/world
endpoint, and UDP token. It is not a generic world-load blob.

Followed the handle consumer as well:

- `ResolveBapActivityStateRecordKey36` `0x002a7da8` validates slot `<38` and
  sentinel `-2`, then copies the record key;
- `ResolveActivityClientForBapActivityStateHandle` `0x008995f8` scans up to 38
  live client objects at stride `0x2628` for that key at `+0x1bcc`;
- `ProcessBapActivityStateHandleForClientSlot` `0x008998c0` invokes the
  connection object at `+0x1b98` and updates connection state.

All three were named/commented in Ghidra. This is a static mechanism for the
observed failure: a foreign fixture can decode and cache but still have no
matching local activity-client connection.

## Static Bounds for Blind Rows

- `entity_slots_allocated`: exactly three 4096-bit masks.
- `global_activity_state`: about `0x5f0` decoded bytes, including 50 records at
  24-byte stride initialized with sentinel `0x811c9dc5`.
- `world_globals_state`: five wire bytes decode into a 76-byte object.
- `join_result`: 398 wire bytes, 424 decoded bytes, now externally split.
- `sensor_auth_update`: raw body/length forwarded to the activity-client
  layer; wire families range from tiny statuses to multi-kilobyte updates.
- `replicate_membership`: schema delta applied over an exact `0x5038`-byte
  persistent object. `DecodeAndApplyReplicatedMembership` (`0x00271494`)
  begins from the prior object, decodes through the descriptor behind
  `0x018ded98`, commits it, calls activity-client bridge `0x0012f474`, and sets
  readiness bit `0x0100`. The fixed boundary is an 8-byte header, 20 records
  at stride `0x250`, 0x20 bytes of inter-array state, 40 records at stride
  `0xd8`, and a 0x30-byte tail. This explains why 18-byte deltas and 7-KiB
  snapshots can share row kind `0x0b`; they are not truncated forms of one
  flat wire roster.

## Documentation and Ghidra Changes

- Added `notes/venus-world-loading-fixture-audit.md`.
- Corrected and structurally expanded
  `notes/packet-structs/0x12c-0x12d-activity-state.md`.

- Expanded `notes/packet-structs/0x08-0x09-selected-account.md`.
- Added the Venus resource-pair decode to `notes/bap-schema-bitstream.md`.
- Updated `notes/client-world-architecture-static-re.md` and
  `notes/bap-structification-inventory.md`.
- Added the conservative Ghidra names and plate comments above. Also named
  `DecodeAndApplyReplicatedMembership` and
  `HandleSelectedAccountReplicateMembership`, and defined
  `BapMembershipGroupRecord`, `BapMembershipMemberRecord`, and
  `BapReplicatedMembershipDecoded20536` for the bounded membership object.

No d1-server source files were edited in this pass.

## 2026-08-10 Addendum: Decoded-Object Boundary Corrections

A later structification pass created the shared-save continuation at
`0x0027149c` and typed its large stack object. This corrected the membership
boundary recorded above:

```text
0x0000  header                         0x0008
0x0008  group-like[20], stride 0x250  0x2e40
0x2e48  member-like[40], stride 0xd8  0x21c0
0x5008  tail                           0x0030
total                                  0x5038
```

There is no `0x20` inter-array state. The previous layout added up to
`0x5058`, not `0x5038`; its Ghidra composite had consequently omitted the
group array and placed later fields `0x20` bytes early. The corrected
`BapReplicatedMembershipDecoded20536` now contains
`BapMembershipHeader8`, 20 group records, 40 member records, and the tail at
the exact offsets above. The typed local makes the initialization loops resolve
directly to known record fields.

The same pass corrected `global_activity_state` from “about `0x5f0`” to an
exact `0x658` decoded object: `0x68` bytes of header/globals, 50 records at
stride `0x18`, and a `0x140`-byte tail. `world_globals_state` remains an
exact but internally opaque 76-byte object. Current notes were updated; this
addendum preserves the chronological correction without rewriting the earlier
log entry.
