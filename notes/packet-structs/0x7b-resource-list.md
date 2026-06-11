# BAP 0x7b Resource List Structure

## Scope and Capture Examples

This note covers the server-to-client BAP `0x7b` resource-list packet and the
highest-priority child bodies currently used by the replay server:

- `b5df2907`: parent type 4 account/root resource.
- `eb4b8439`: parent type 4 selected-account/activity resource.
- `e274e8af`: parent type 2 compact activity/roster-state resource.
- `30d274d2`: parent type 0 character snapshot/settings resource.
- `0eb6ac38`: parent type 4 runtime item row.
- `1d7bb8f6`: parent type 0 account/selected-character link row.
- `3e3ace74`: parent type 2 account/selected-character link row.

Primary evidence:

- Current replay/server model: `internal/bap/resource.go`,
  `internal/bap/schema_bits.go`, `internal/bap/demo_vault.go`.
- Schema/descriptor tooling: `tools/decode_bap_schema_bits.py`,
  `tools/resolve_bap7b_descriptors.py`,
  `tools/analyze_bap7b_capture.py`.
- Current notes: `notes/bap-packet-map.md`,
  `notes/bap-schema-bitstream.md`,
  `notes/bap-structification-inventory.md`.
- Ghidra MCP against `EBOOT.1.24.elf`: `FUN_0047dc04`,
  `FUN_0047dcc8`, `FUN_0047dbfc`, `0x005b40e8`,
  `FUN_00bee3a8`, `FUN_00bee484`, and side-effect calls near
  `0x0047dfa8` and `0x0047dfe0`.

Ghidra status for this pass:

- `FUN_0047dcc8` is the best recovered 1.24 child applicator. It takes parent
  type/key plus a child-header pointer and child-body pointer, resolves the
  token to a schema class, finds or allocates the keyed row, runs the generic
  schema decoder, validates the decoded row key, then emits changed/new row
  side effects.
- `FUN_0047dbfc` is the child-token-to-class resolver. Decompiling address
  `0x0047dc04` in the current MCP session lands inside this same function
  body, so this note cites `FUN_0047dbfc` for that logic.
- `0x005b40e8` currently decompiles as a short OPD/stub-like call through
  `FUN_00d98a10`, so it is not used as evidence for field offsets.
- `FUN_001db1a8` decompiles as a generic stub/call-through to
  `FUN_00278d6c` in this session. This confirms the schema-engine call site
  from `FUN_0047dcc8`, but not the internal per-scalar decode switch.

Important capture examples inspected with `tools/analyze_bap7b_capture.py`:

| Capture | File | Useful 0x7b examples |
| --- | --- | --- |
| `titan-light8` | `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl` | 17 `0x7b` frames. Parent type 4/account key `0x4000000007bad13f` carries the initial `b5df2907` body (`17244` bytes), the initial selected-account `eb4b8439` body (`20416` bytes), and twenty `0eb6ac38` item rows. Parent type 2 carries `3e3ace74` and `e274e8af`. Parent type 0 carries `1d7bb8f6` and `30d274d2`. |
| `tower-solo-gold` | `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` | 25 `0x7b` frames. Same initial parent type 4 inventory/resource burst as `titan-light8`, plus many small `e274e8af`, `b5df2907`, and `eb4b8439` deltas during Tower entry. |
| `vault-demo` | `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl` | 62 `0x7b` frames. Transfer contexts 55-58 carry paired parent type 4 `b5df2907` account deltas (`249`, `249`, `246`, `226` bytes) and `eb4b8439` selected-account deltas (`238`, `238`, `261`, `261` bytes). The demo weapon runtime key is `0x60000019d4579372`. |
| Derived solo Tower branch | `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl` | 33 `0x7b` frames. Launch-tail examples: context 32 parent type 2 `e274e8af` body `600040`; context 33 parent type 4 `eb4b8439` length `48`; contexts 34 and 35 parent type 4 `b5df2907` lengths `30` and `8`. Teardown examples: context 47 `30d274d2` length `0`; context 48 `e274e8af` length `0`; context 49 `eb4b8439` and all `0eb6ac38` item rows length `0`. |

The observed values above are examples, not invariants. The current captures are
narrow: the same account, a small number of characters, and related
activities. Builders should expose fields even when every observed instance has
the same default value.

## Outer 0x7b Parent/Child Envelope

The decrypted `0x7b` payload is a count-prefixed list of parent resource
records. Each parent has a count-prefixed list of child resource records. The
current captures do not use the older tolerated `00 c8` status prefix; the
analyzer keeps that tolerance only for historical decryptor output.

`internal/bap/resource.go` names this structure `ResourceList`, with
`resourceListParentHeaderLen = 21` and `resourceListChildHeaderLen = 16`. The
parser reads all integer fields big-endian and treats child body bytes as
opaque until schema decoding. `tools/analyze_bap7b_capture.py` independently
parses the same offsets into `ParentRecord` and `ChildRecord`.

### Packet Payload

| Offset | Type | Name | Meaning | Citations |
| --- | --- | --- | --- | --- |
| `0x00` | `u32be` | `parent_count` | Number of parent records in this `0x7b` payload. | `internal/bap/resource.go` parses `count := binary.BigEndian.Uint32(payload[:4])`; `tools/analyze_bap7b_capture.py` uses the same leading count. |
| `0x04` | `ResourceParent[parent_count]` | `parents` | Parent records, each 21 bytes plus child records. | `internal/bap/resource.go` advances by `resourceListParentHeaderLen` and then by child record sizes; `tools/analyze_bap7b_capture.py` parses the same framing. The recovered 1.24 Ghidra evidence starts at child application in `FUN_0047dcc8`, after this outer loop has supplied parent type/key and a child header pointer. |

### Parent Header

Parent header length is `21` bytes (`0x15`).

| Parent-relative offset | Type | Name | Meaning | Citations |
| --- | --- | --- | --- | --- |
| `+0x00` | `u32be` | `type` | Parent resource type/class. Observed high-value types are `0`, `2`, and `4`. | `internal/bap/resource.go` reads `Type` from parent header offset `0`; Ghidra `FUN_0047dcc8` compares `param_2` against `*(char *)(slot+0x60)` while locating the parent resource slot, so the child applicator receives this parent type as a separate selector. |
| `+0x04` | `u64be` | `key` | Parent resource key. The primary account/root key in the captures is `0x4000000007bad13f`; selected character key examples include `0x200000000ef35ec8`. | `internal/bap/resource.go` reads `Key` from parent header offset `4`; Ghidra `FUN_0047dcc8` compares `*(longlong *)param_3` against `*(longlong *)(slot+0x80)`, proving the parent key is a distinct 64-bit selector. |
| `+0x0c` | `u32be` | `sequence` | Monotonic per-parent sequence used by the client and mirrored by the replay server. | `internal/bap/resource.go` reads `Sequence` from offset `12`; `internal/bap/demo_vault.go` parses `ResourceList` and tracks the next sequence per `(Type, Key)` for vault-transfer responses. |
| `+0x10` | `u8` | `flags` | Parent flags. Observed replay examples normally use zero; do not hard-code as a constant. | `internal/bap/resource.go` reads `Flags` from offset `16` and marshals it as a single byte. |
| `+0x11` | `u32be` | `child_count` | Number of child records following this parent header. | `internal/bap/resource.go` reads the child count from offset `17`; `tools/analyze_bap7b_capture.py` uses the same field to delimit child parsing. |

### Child Header

Child header length is `16` bytes (`0x10`), followed by `body_len` bytes of
schema bitstream body.

| Child-relative offset | Type | Name | Meaning | Citations |
| --- | --- | --- | --- | --- |
| `+0x00` | `u32be` | `token` | Runtime child token. This is not the schema handle; the client maps it to a child class and schema descriptor. | `internal/bap/resource.go` reads `Token` from child header offset `0`; Ghidra `FUN_0047dcc8` loads `*puVar4` and passes it to `FUN_0047dbfc`; Ghidra `FUN_0047dbfc` compares the token against the token word at schema object `+4`. |
| `+0x04` | `u64be` | `key` | Child row key. For keyed rows this must match the decoded key stored in the row body. | `internal/bap/resource.go` reads `Key` from offset `4`; Ghidra `FUN_0047dcc8` uses `*(longlong *)(puVar4+1)` as the row key for lookup/allocation and later validates the decoded row first qword against this same key near `0x0047df74`. |
| `+0x0c` | `u32be` | `body_len` | Number of bytes in the child body. `0` is meaningful in captures, but the recovered child applicator does not expose a separate delete opcode at this layer. | `internal/bap/resource.go` reads `bodyLen` from offset `12` and slices exactly that many body bytes; Ghidra `FUN_0047dcc8` passes `puVar4[3]` into `FUN_00bee3a8` as the bitstream length; derived solo Tower contexts 47-49 contain zero-length `30d274d2`, `e274e8af`, `eb4b8439`, and `0eb6ac38` rows. |
| `+0x10` | `byte[body_len]` | `body` | MSB-first schema bitstream. The exact schema is selected by parent type plus child token. | `internal/bap/resource.go` stores this as `Child.Body`; Ghidra `FUN_0047dcc8` passes the body pointer and length to `FUN_00bee3a8`, calls `FUN_00bee484`, then calls the schema decoder `FUN_001db1a8` around `0x0047df64`. |

### Ghidra 1.24 Child Apply Path

`FUN_0047dcc8` is the strongest current client-side citation for the child
header fields:

| Ghidra evidence | Structural consequence |
| --- | --- |
| At entry it casts `param_4` to `undefined4 *puVar4`, calls `FUN_00bee3a8(auStack_7160, param_5, puVar4[3])`, and stores `lVar7 = *(longlong *)(puVar4 + 1)`. | Child header word `+0x0c` is body length and child header bytes `+0x04..+0x0b` are the 64-bit child row key. `param_5` is the body pointer supplied separately from the 16-byte header. |
| It scans up to `0x101` slots, comparing `*(char *)(slot+0x60)` to `param_2` and `*(longlong *)(slot+0x80)` to `*(longlong *)param_3`; failure reports code `2` via `FUN_002a8704`. | Parent type and parent key are separate selectors used before token/schema selection. |
| It calls `FUN_0047dbfc(lVar5, param_2, *puVar4)`; failure reports code `3`. `FUN_0047dbfc` loops up to six child classes for the parent type and compares the resolved schema metadata token word at offset `+4` with the child header token. | Child header word `+0x00` is the runtime child token. It is not interchangeable with the schema handle. |
| It derives row stride from `DAT_000493a0`, searches existing rows for `child_key`, then searches for a zero-key slot and initializes it with `FUN_001dbcbc` if absent; failure reports code `4`. | Child key is the keyed-row lookup identity; zero keys in client row storage mark available slots. |
| It copies an existing row with `_opd_FUN_0099e380`, preloads the bitreader with `FUN_00bee484`, calls `FUN_001db1a8(schema, bitreader, row, row, 1)`, finalizes with `FUN_00bee6ec`, then compares `*(longlong *)row` to `child_key`; mismatch reports code `5`. | A decoded keyed row must keep its first qword coherent with the child header key. Existing rows are decoded in place after a copy snapshot. |
| If the row existed and changed, it calls `FUN_0048024c(old_row, row, schema, parent_type, parent_key, class_index)`; if the row was newly allocated, it calls `FUN_0047efb0(row, schema, parent_type, parent_key, class_index)`. | Changed-row and new-row side effects are distinct. This is why builders should preserve row identity rather than treating child bodies as standalone blobs. |

## Child Body Encoding Summary

The child body is not byte-aligned field-by-field. It is an MSB-first schema
bitstream driven by static client schema descriptors.

Confirmed encoding rules:

- Bits are read and written most-significant-bit first within each byte.
  `internal/bap/schema_bits.go` writes bit `7 - (bitPos % 8)` and reads the
  same order; `FUN_00bee3a8` initializes the client bit reader and
  `FUN_00bee484` preloads bytes into the client bit-buffer before
  `FUN_001db1a8` decodes the schema.
- Schema descriptors are addressed by handles such as `0x80801803`. The child
  header carries a 32-bit token such as `b5df2907`; `FUN_0047dbfc` maps token to
  a child class by comparing against a token word in resolved schema metadata.
- Fields are read in descriptor order. Most fields have a one-bit presence flag
  before their value. Some wrapper/root fields have no presence bit and enter a
  nested schema immediately. `tools/decode_bap_schema_bits.py` records
  `has_presence`, nested handles, scalar type ids, bit widths, and row offsets.
- Scalar signed-looking fields use descriptor-specific biases. The current
  decoder treats common 8/16/32-bit values as biased values when the descriptor
  type indicates that form, for example raw `0x8001` as decoded signed value
  `1` for a 16-bit field.
- Keyed rows are validated after decode. Ghidra `FUN_0047dcc8` searches or
  allocates a row by child header key, decodes the body into that row, then
  checks the decoded first qword against the child header key near
  `0x0047df74`. A mismatch reports error code `5`.
- Existing rows are decoded into a temporary/copy and compared before update
  notification; new rows run the new-row side-effect path. Ghidra shows the
  changed-row notification path around `0x0047dfa8` and the new-row path around
  `0x0047dfe0`.
- A zero-length body reaches the same generic path in the recovered child
  applicator: `FUN_0047dcc8` still initializes a bitreader with length zero and
  calls the schema decoder. The local decoder immediately hits EOF for
  presence-gated schemas such as `30d274d2`, `e274e8af`, and `0eb6ac38`; the
  no-presence wrapper on `eb4b8439` can enter the nested schema before it also
  lacks bits. Captures correlate these zero-length children with teardown or
  invalidation, but this Ghidra pass did not recover a separate delete or
  invalidation branch at the child-applicator layer. Represent them explicitly
  as zero-length updates, not as decoded empty rows.
- Several descriptor scalar type ids currently decode as width-zero or opaque
  fields in `tools/decode_bap_schema_bits.py` (`type_id` examples include
  `2`, `10`, and `11`). These leave large trailing bit ranges. Builders should
  preserve raw body bytes or raw tail slices until those descriptor kinds are
  understood.

## High-Value Child Tokens

### `b5df2907`: Parent Type 4 Account/Root Resource

Observed role:

- Initial account/root resource: `titan-light8` and `tower-solo-gold` context 1
  carry a `17244` byte `b5df2907` body under parent type `4`, key
  `0x4000000007bad13f`.
- Small Tower launch deltas: derived solo Tower contexts 34 and 35 carry
  `30` byte and `8` byte `b5df2907` bodies.
- Vault transfer deltas: `vault-demo` contexts 55-58 carry `249`, `249`,
  `246`, and `226` byte `b5df2907` bodies paired with `eb4b8439` selected
  account deltas.

Descriptor mapping:

| Item | Value | Citation |
| --- | --- | --- |
| Child token | `0xb5df2907` | Child token observed in captures and replay code; `internal/bap/demo_vault.go` names `demoVaultAccountChildToken`. |
| Token metadata address | `0x0117f2e8` | Static scan of `EBOOT.1.24.elf` with `tools/resolve_bap7b_descriptors.py` located the token word here. |
| Root/wrapper schema handle | `0x80801803` | Static descriptor scan found the handle at token metadata `+0x3c`; `tools/decode_bap_schema_bits.py --handle 0x80801803` decodes observed bodies. |
| Root/wrapper schema root | `0x0117f324` | `tools/resolve_bap7b_descriptors.py --elf-image .d1/ps3-capture/EBOOT.1.24.elf --dump-handle 0x80801803`. |
| Nested body schema | `0x808018c7` | `tools/resolve_bap7b_descriptors.py` resolves wrapper handle `0x80801803` as a one-field no-presence nested schema. |
| Nested body schema root | `0x011e3bd8` | Same resolver output; this root has 26 fields. |
| Nested schema shape | 26 fields, stride `0x7050` | `tools/resolve_bap7b_descriptors.py` descriptor output. |

Top-level nested field inventory for `0x808018c7`:

| Field | Row/ref location | Type | Nested handle or width | Evidence |
| --- | --- | --- | --- | --- |
| `0` | `off=0x0008` | optional `u64` | 64 bits | Resolver field 0; Ghidra row-key validation makes this the key field when present. |
| `1` | `off=0x0060` | optional nested | `0x80804621` | Resolver field 1. |
| `2` | `off=0x0068` | optional scalar | type 9, 32 bits | Resolver field 2. |
| `3` | `off=0x0070` | optional `u64` | 64 bits | Resolver field 3. |
| `4` | `off=0x0080` | optional nested | `0x808019c6` | Resolver field 4. |
| `5` | `off=0x04c0` | optional nested | `0x80801716` | Resolver field 5. |
| `6` | `off=0x2d88 ref=0x2d84` | optional nested/ref | `0x80801087` | Resolver field 6. |
| `7` | `off=0x2e4c ref=0x2e48` | optional nested/ref | `0x808019ff` | Resolver field 7. |
| `8` | `off=0x304c ref=0x3048` | optional nested/ref | `0x8080472b` | Resolver field 8. |
| `9` | `off=0x383c ref=0x3836` | optional nested/ref | `0x80804745` | Resolver field 9. |
| `10` | `off=0x423c ref=0x4238` | optional nested/ref | `0x80804b0c` | Resolver field 10. |
| `11` | `off=0x4640 ref=0x4638` | optional nested/ref | `0x80805bb9` | Resolver field 11. |
| `12` | `off=0x4978 ref=0x4948` | optional nested/ref | `0x80801eb0` | Resolver field 12. |
| `13` | `off=0x4f78 ref=0x4f48` | optional nested/ref | `0x80801ea6` | Resolver field 13. |
| `14` | `off=0x5080 ref=0x5050` | optional nested/ref | `0x80801807` | Resolver field 14. |
| `15` | `off=0x5082 ref=0x5052` | optional scalar | type 3, 3 bits | Resolver field 15. |
| `16` | `off=0x50b8 ref=0x5088` | optional nested/ref | `0x80805af2` | Resolver field 16. |
| `17` | `off=0x50c4 ref=0x5094` | optional nested/ref | `0x80804712` | Resolver field 17. |
| `18` | `off=0x50d4 ref=0x50a4` | optional nested/ref | `0x80801a20` | Resolver field 18. |
| `19` | `off=0x54d4 ref=0x54a4` | optional nested/ref | `0x80804625` | Resolver field 19. |
| `20` | `off=0x54d8 ref=0x54a8` | optional scalar | type 4, 16 bits, bias `0x8000` | Resolver field 20. |
| `21` | `off=0x54e0 ref=0x54b0` | optional scalar | type 9, 32 bits | Resolver field 21. |
| `22` | `off=0x6d48 ref=0x6c28` | optional nested/ref | `0x8080174f` | Resolver field 22. |
| `23` | `off=0x6f48 ref=0x6e28` | optional nested/ref | `0x80805fb4 -> 0x80801eb7` | Resolver field 23; derived solo Tower context 34 sets this field. |
| `24` | `off=0x7048 ref=0x6f28` | optional nested/ref | `0x808002d5` | Resolver field 24; derived solo Tower context 34 decodes nested field `0` as a 64-bit value. |
| `25` | `off=0x0084 ref=0xb1b16f8c` | optional scalar/ref | type 9, 32 bits | Resolver field 25; derived solo Tower context 35 has only this field present and decodes raw `0x0f9cb8d7`. |

Known decoded fields:

| Schema path | Type | Meaning/hypothesis | Evidence |
| --- | --- | --- | --- |
| `root.0` | no-presence nested `0x808018c7` | Wrapper enters account/root body immediately. | Descriptor output for handle `0x80801803`; decoded `b5df2907` bodies begin without an outer presence bit for the wrapper. |
| `root.0.0` | optional `u64` at row offset `0x08` | Account/root key field when present. | Descriptor output for `0x808018c7`; keyed-row validation in Ghidra `FUN_0047dcc8` proves first decoded qword is compared with the child header key when the row is decoded. |
| `root.0.23` | optional nested `0x80805fb4` leading to `0x80801eb7` | Launch-tail nested state block. | Derived solo Tower context 34 sets this field after 23 absent presence bits. Static descriptor output gives `off=0x6f48 ref=0x6e28`; local decode enters nested `0x80801eb7` but this pass did not name its internal values at the selected max depth. |
| `root.0.24` | optional nested `0x808002d5` | Launch-tail nested state block. | Derived solo Tower context 34 has field 24 present and decodes nested `root.0.24.0` as `u64 0x808ed8ffc9a3a2eb` at bit `0x19`. |
| `root.0.25` | optional 32-bit scalar/ref | Launch-tail scalar/update id. | Derived solo Tower context 35 has only field 25 present and decodes raw `0x0f9cb8d7`; static descriptor location is `off=0x0084 ref=0xb1b16f8c`. |
| bit `1059` in vault account delta | 64-bit item runtime key occurrence | Runtime item reference key inside captured vault account delta. | `internal/bap/demo_vault.go` constants `demoVaultWeaponDepositItemKeyBit = 1059` and `demoVaultItemReferenceKindBeforeKey = 17`; bit scan of `demoVaultCapturedWeaponAccountBody` finds key `0x60000019d4579372` at bit 1059 and 16-bit kind `0x8e0e` at bit 1042. |

Builder guidance:

- Do not model the initial `17244` byte body as a fixed account blob forever;
  it is the account/root row under schema `0x808018c7`.
- For now, the practical builder should support:
  - a raw-body initializer for the large initial body;
  - a small launch-tail builder for fields 23-25;
  - a vault-account-delta builder that patches the item reference kind and
    runtime key at the known bit positions while preserving the opaque tail.
- Because the client validates decoded key against the child header key, any
  full encoder for `root.0.0` must write the same account key as the child key.

### `eb4b8439`: Parent Type 4 Selected-Account/Activity Resource

Observed role:

- Initial selected-account/resource state: context 2 in `titan-light8` and
  `tower-solo-gold` carries a `20416` byte body.
- Tower launch/transition deltas: multiple smaller bodies, including derived
  solo Tower context 33 length `48`.
- Vault transfer deltas: `vault-demo` contexts 55-58 carry `238`, `238`,
  `261`, and `261` byte bodies paired with account/root `b5df2907` deltas.

Descriptor mapping:

| Item | Value | Citation |
| --- | --- | --- |
| Child token | `0xeb4b8439` | Observed in captures and named `demoVaultSelectedChildToken` in `internal/bap/demo_vault.go`. |
| Token metadata address | `0x01189dd4` | Static scan with `tools/resolve_bap7b_descriptors.py`. |
| Root/wrapper schema handle | `0x80801743` | Static descriptor scan and `tools/decode_bap_schema_bits.py` handle used for observed bodies. |
| Root/wrapper schema root | `0x01189e10` | Resolver output for `--dump-handle 0x80801743`. |
| Nested body schema | `0x80801714` | Descriptor output shows `0x80801743` as a one-field no-presence wrapper. |
| Nested body schema root | `0x011d7d7c` | Resolver output for nested handle. |
| Nested schema shape | 18 fields, stride `0x6db8` | `tools/resolve_bap7b_descriptors.py` descriptor output. |

Top-level nested field inventory for `0x80801714`:

| Field | Row/ref location | Type | Nested handle or width | Evidence |
| --- | --- | --- | --- | --- |
| `0` | `off=0x0008` | optional `u64` | 64 bits | Resolver field 0; keyed row field when present. |
| `1` | `off=0x000c` | optional nested | `0x808017fc` | Resolver field 1; same three-byte schema appears in `30d274d2`. |
| `2` | `off=0x0030` | optional nested | `0x8080181a` | Resolver field 2; same numeric block appears in `30d274d2`. |
| `3` | `off=0x2838 ref=0x2834` | optional nested/ref | `0x80804a18` | Resolver field 3. |
| `4` | `off=0x2900 ref=0x28f8` | optional nested/ref | `0x808019ff` | Resolver field 4. |
| `5` | `off=0x29a0 ref=0x2998` | optional nested/ref | `0x808045da` | Resolver field 5. |
| `6` | `off=0x29c0 ref=0x29b8` | optional nested/ref | `0x808017b9` | Resolver field 6; derived solo Tower context 33 sets this field. |
| `7` | `off=0x33a0 ref=0x3398` | optional nested/ref | `0x8080193c` | Resolver field 7. |
| `8` | `off=0x3b98 ref=0x3b90` | optional nested/ref | `0x808047a7` | Resolver field 8. |
| `9` | `off=0x3bd0 ref=0x3bc8` | optional nested/ref | `0x80801755` | Resolver field 9. |
| `10` | `off=0x5000 ref=0x4df8` | optional nested/ref | `0x80801701` | Resolver field 10; derived solo Tower context 33 sets this field. |
| `11` | `off=0x5800 ref=0x55f8` | optional nested/ref | `0x80804c21` | Resolver field 11. |
| `12` | `off=0x6800 ref=0x65f8` | optional nested/ref | `0x80805bc7` | Resolver field 12. |
| `13` | `off=0x6a00 ref=0x67f8` | optional nested/ref | `0x80801082` | Resolver field 13. |
| `14` | `off=0x6a10 ref=0x6808` | optional nested/ref | `0x80801724` | Resolver field 14. |
| `15` | `off=0x6ba4 ref=0x699c` | optional nested/ref | `0x808018bb` | Resolver field 15. |
| `16` | `off=0x6da4 ref=0x6b9c` | optional nested/ref | `0x8080472b` | Resolver field 16. |
| `17` | `off=0x0084 ref=0x9b3c141e` | optional nested/ref | `0x808016f8` | Resolver field 17; absent in context 33. |

Known decoded fields:

| Schema path | Type | Meaning/hypothesis | Evidence |
| --- | --- | --- | --- |
| `root.0` | no-presence nested `0x80801714` | Wrapper enters selected-account/activity body immediately. | Descriptor output for handle `0x80801743`. |
| `root.0.0` | optional `u64` at row offset `0x08` | Selected-account row key when present. | Descriptor output for `0x80801714`; Ghidra keyed-row validation near `0x0047df74`. |
| `root.0.1` | optional nested `0x808017fc` | Small three-byte/account appearance or class-like block when present. | Descriptor output; same nested schema appears in `30d274d2` and decodes three biased 8-bit values in that row. |
| `root.0.2` | optional nested `0x8080181a` | Activity/character numeric block. | Descriptor output; same nested schema appears in `30d274d2` with many level/light/progression-looking numeric values. |
| `root.0.6` | optional nested `0x808017b9` | Selected activity/account transition block. | Derived solo Tower context 33 has this field present; decoded values include signed 16-bit `1`, signed 16-bit `-1`, `u32 -1`, `u32 0`, and 64-bit `0xf1346a31cbca`. |
| `root.0.10.2` | optional nested `0x80801936` under `0x80801701` | Launch-tail state sub-block. | Context 33 sets `root.0.10`, then `root.0.10.2`; the local decoder reaches `0x80801936` at bit `0xae`. Earlier tooling summarized one nested value as raw `0x1399`, but this pass keeps the boundary at the nested schema unless decoded with greater depth. |
| `root.0.17` | optional nested/ref `0x808016f8` | Selected-account referenced state block. | Resolver field 17 gives `off=0x0084 ref=0x9b3c141e`; context 33 has it absent. |

Builder guidance:

- Treat `0xeb4b8439` as the selected-account/activity peer of `b5df2907`.
- The `20416` byte initial body is still mostly opaque because descriptor type
  ids with generated/repeated semantics are not decoded.
- A useful current builder shape is:
  - `RawSelectedAccountInitial(body []byte)`;
  - `BuildSelectedLaunchTail48(...)`, with named knobs for the decoded
    `root.0.6` values and the `root.0.10` nested block, plus a raw tail for
    undecoded bits;
  - `BuildVaultSelectedDelta(...)`, preserving the captured body but exposing
    only item-reference bit positions isolated by this pass.

### `e274e8af`: Parent Type 2 Compact Activity State

Observed role:

- Parent type 2 compact activity/roster-state row.
- `titan-light8` context 4 carries length `39`; later examples include short
  deltas of lengths `5`, `4`, and `3`.
- Derived solo Tower context 32 is the cleanest minimal body:
  `60 00 40`, length `3`.
- Derived solo Tower context 48 has a zero-length `e274e8af` body during
  teardown.

Descriptor mapping:

| Item | Value | Citation |
| --- | --- | --- |
| Child token | `0xe274e8af` | Observed under parent type 2 in captures; named as high priority in `notes/bap-structification-inventory.md`. |
| Token metadata address | `0x01187eb0` | Static scan with `tools/resolve_bap7b_descriptors.py`. |
| Root schema handle | `0x80801810` | Static descriptor scan and `tools/decode_bap_schema_bits.py` handle. |
| Root schema root | `0x01187eec` | Resolver output for `--dump-handle 0x80801810`. |
| Schema shape | 5 fields, stride `0x30`, bit span `0x29` | `tools/resolve_bap7b_descriptors.py` descriptor output. |

Known decoded fields:

| Schema path | Type | Meaning/hypothesis | Evidence |
| --- | --- | --- | --- |
| `root.0` | optional `u64`, row offset `0x08` | Key field when present. | Descriptor output for `0x80801810`; Ghidra keyed-row validation after schema decode. |
| `root.1` | optional 16-bit biased signed scalar, row offset `0x0a` | Compact state value. In context 32 raw `0x8001` decodes to `1`. | `tools/decode_bap_schema_bits.py` on derived solo Tower context 32 body `600040`: field 0 absent, field 1 present, raw `0x8001`, decoded `1`. |
| `root.2` | optional 8-bit biased scalar, row offset `0x0c` | Unknown small state value. | Descriptor output for `0x80801810`; absent in minimal body `600040`. |
| `root.3` | optional nested `0x808016f8`, row offset `0x20` | Unknown nested state block with two presence-gated biased 32-bit fields and a nested/ref `0x80801923` field. | Resolver output for `0x80801810` and nested `0x808016f8`; absent in minimal body `600040`. |
| `root.4` | optional nested/ref `0x808018db`, ref/tag `0xe2c69531`, row offset/ref `0x7c` | Unknown referenced/generated block containing nested `0x808018e5`, biased 32-bit scalar, and u8-ish ref field. | Resolver output for `0x80801810` and nested `0x808018db`; absent in minimal body `600040`. |

Builder guidance:

- This is the best candidate for the first fully structured child encoder.
- Minimal context 32 body `600040` can be generated by writing:
  field 0 absent, field 1 present, 16-bit raw `value + 0x8000` with value `1`,
  fields 2-4 absent, in MSB-first bit order.
- Keep the key field optional. Some small deltas omit it, but full rows or
  initial snapshots can include it and must match the child header key.

### `30d274d2`: Parent Type 0 Character Snapshot/Settings Resource

Observed role:

- Parent type 0 character snapshot/settings row.
- `titan-light8` context 5 carries a large `1954` byte initial body; later
  examples include `119`, `50`, and zero-length teardown bodies.
- Derived solo Tower context 47 sends zero-length `30d274d2` during teardown.

Descriptor mapping:

| Item | Value | Citation |
| --- | --- | --- |
| Child token | `0x30d274d2` | Observed under parent type 0 in captures; documented in `notes/bap-packet-map.md`. |
| Token metadata address | `0x01161f00` | Static scan with `tools/resolve_bap7b_descriptors.py`. |
| Root schema handle | `0x808017fd` | Static descriptor scan and decoder handle. |
| Root schema root | `0x01161f3c` | Resolver output for `--dump-handle 0x808017fd`. |
| Schema shape | 5 fields, stride `0x908`, bit span `0x902` | `tools/resolve_bap7b_descriptors.py` descriptor output. |

Known decoded fields:

| Schema path | Type | Meaning/hypothesis | Evidence |
| --- | --- | --- | --- |
| `root.0` | optional `u64`, row offset `0x08` | Selected character/resource key. Initial examples decode `0x200000000ef35ec8`. | `tools/decode_bap_schema_bits.py` on `titan-light8` context 5; Ghidra keyed-row validation. |
| `root.1` | optional nested `0x808017fc`, row offset `0x0c` | Three small biased 8-bit values. Likely class/gender/race or appearance-adjacent state, but not named yet. | `tools/decode_bap_schema_bits.py` decodes values `2`, `0`, `0` in the initial body; descriptor output for `0x808017fd`. |
| `root.2` | optional nested `0x8080181a`, row offset `0x30` | Character numeric/progression block. | Decoder output for initial body includes signed 16-bit `572`, small values `2`, `0`, `2`, signed 16-bit values `2091`, `2117`, `2009`, later `2136`, and raw `0x7fff7fff`. |
| `root.3` | optional nested `0x80801855`, row offset `0x8f8` | Large nested settings/equipment/progression block. | Resolver shows 16 fields, including field 0 biased 32-bit and fields 1-3 as type-11 width-zero opaque values with aux `0x20`; this explains why the current decoder stops preserving a raw tail here. |
| `root.4` | optional nested/ref `0x80801923`, ref/tag `0x3115cf14`, row offset/ref `0xac` | Unknown referenced/generated block. | Resolver shows nested `0x80801923` with type-11 width-zero field 0, biased 32-bit field 1, and biased 16-bit ref field 2; absent in the inspected large initial body prefix. |

Builder guidance:

- Keep this mostly raw for now. The initial body contains large opaque or
  generated sections that the current descriptor decoder does not split.
- A useful struct should expose the key and the currently decoded prefix
  (`root.1`, `root.2`, `root.3` entry), then retain `RawTail` from the first
  undecoded bit onward.
- Zero-length builder should be explicit:
  `BuildCharacterSnapshotZeroLengthUpdate`.

### `0eb6ac38`: Parent Type 4 Runtime Item Row

Observed role:

- Runtime item rows under parent type 4/account key `0x4000000007bad13f`.
- Initial inventory bursts in `titan-light8` and `tower-solo-gold` context 2
  carry about twenty `0eb6ac38` item children, often length `155`.
- The vault demo weapon item key is `0x60000019d4579372`.
- Derived solo Tower context 49 sends zero-length `0eb6ac38` rows for item
  teardown.

Descriptor mapping:

| Item | Value | Citation |
| --- | --- | --- |
| Child token | `0x0eb6ac38` | Observed in initial inventory bursts and named `demoVaultItemChildToken` in `internal/bap/demo_vault.go`. |
| Token metadata address | `0x0115b2c4` | Static scan with `tools/resolve_bap7b_descriptors.py`. |
| Root schema handle | `0x80801732` | Static descriptor scan and decoder handle. |
| Root schema root | `0x0115b300` | Resolver output for `--dump-handle 0x80801732`. |
| Schema shape | 7 fields, stride `0xa8`, bit span `0xa0` | `tools/resolve_bap7b_descriptors.py` descriptor output. |

Known decoded fields:

| Schema path | Type | Meaning/hypothesis | Evidence |
| --- | --- | --- | --- |
| `root.0` | optional `u64`, row offset `0x08` | Runtime item key. In the demo weapon row this is `0x60000019d4579372`. | `tools/decode_bap_schema_bits.py` on `demoVaultCapturedWeaponItemBody`; bit-level body starts with presence bit followed by the 64-bit key; Ghidra validates decoded key against child header key. |
| `root.1` | optional nested `0x80801920` | Small ownership/bucket/count-like block. | Decoder output for the demo weapon row shows `u64 0` and a 2-bit small value `1`. |
| `root.2` | optional nested `0x80801711` | Quantity/state-like block. | Decoder output shows raw `0x80000001` decoded `1`, another raw `0x80000001` decoded `1`, and signed 16-bit zero. |
| `root.3` | optional 16-bit biased signed scalar, row offset/ref `0x28/0x20` | Best current candidate for item kind/static definition hash low bits or item-type selector. Demo weapon raw `0x8e0e` decodes to `3598`; other inspected inventory rows decode values such as `710`, `711`, `204`, `198`, `5451`, and `200`. | Resolver output for `0x80801732`; decoder output on `vault-demo` context 2; `internal/bap/demo_vault.go` names the primary item-kind patch as bit `217`, width `16`. |
| `root.4` | optional nested `0x80801846` | Large nested item state block. | Resolver shows nested fields `0x8080176b`, `0x80804629`, biased 16-bit field 2, nested `0x808043c6`, nested `0x8080405e`, and a u8-ish ref field. Decoder output shows many zero/default/sentinel values, but nested fields remain mostly unnamed. |
| `root.5` | optional nested `0x80805a08` | Unknown scalar-like block. | Resolver shows a one-field nested schema with no-presence biased 16-bit field at `off=0x7c ref=0x9a94762d`; inspected context 2 row `0x60000019d42416a9` decodes `0x9158` to `4440`. |
| `root.6` | optional nested `0x80804ea5` | Unknown scalar-like block. | Resolver shows a one-field nested schema with no-presence biased 32-bit field at `off=0x7c ref=0x4afb8e24`; absent in the inspected context 2 rows printed during this pass. |

Builder guidance:

- This is the most important item-row struct to make ergonomic.
- A practical builder should expose:
  - `RuntimeKey uint64`;
  - decoded `root.1` and `root.2` small state values;
  - `ItemKindRaw uint16` or `ItemKind int16` for the 16-bit field at bit 217
    in the captured demo row;
  - raw nested/tail bytes for `root.4` through `root.6`.
- `internal/bap/demo_vault.go` already has a narrowly scoped bit patcher for
  item kind:
  `demoVaultPrimaryItemKindBit = 217`,
  `demoVaultItemKindBitWidth = 16`. A general encoder should replace that with
  schema-field writes once `root.3` is fully named.
- The zero-length item bodies in derived solo Tower context 49 should be
  represented as explicit zero-length updates, not as default item rows with
  key zero.

### `1d7bb8f6`: Parent Type 0 Account/Selected-Character Link Row

Observed role:

- Parent type 0 link/state row paired with `30d274d2` in initial character
  state.
- `titan-light8` context 5 carries length `81`; derived solo Tower context 47
  carries length `9` while the companion `30d274d2` has a zero-length update.

Descriptor mapping:

| Item | Value | Citation |
| --- | --- | --- |
| Child token | `0x1d7bb8f6` | Observed under parent type 0 and documented in `notes/bap-packet-map.md`. |
| Token metadata address | `0x0119af48` | Static scan with `tools/resolve_bap7b_descriptors.py`. |
| Root schema handle | `0x80801921` | Static descriptor scan and decoder handle. |
| Root schema root | `0x0119af84` | Resolver output for `--dump-handle 0x80801921`. |
| Schema shape | 4 fields, stride `0x50`, bit span `0x50` | `tools/resolve_bap7b_descriptors.py` descriptor output. |

Known decoded fields:

| Schema path | Type | Meaning/hypothesis | Evidence |
| --- | --- | --- | --- |
| `root.0` | optional `u64`, row offset `0x08` | Account/root key, `0x4000000007bad13f` in inspected initial body. | Decoder output on `titan-light8` context 5; Ghidra keyed-row validation. |
| `root.1` | optional `u64`, row offset `0x10` | Selected character/resource key, `0x200000000ef35ec8` in inspected initial body. | Decoder output on `titan-light8` context 5. |
| `root.2` | optional nested `0x80805af2`, row offset `0x46` | Small state value. Initial body decodes signed 16-bit zero. | Descriptor output and decoder output. |
| `root.3` | optional nested/ref `0x80804712`, ref/tag `0x1d85867c`, row offset/ref `0xa4` | Unknown referenced/generated value. Initial body decodes a 16-bit raw value `0x0001`, which the current signed-bias heuristic reports as `-32767`; treat this type interpretation as not final. | Descriptor output and decoder output; large remaining trailing bits mean this field family is not fully decoded. |

Builder guidance:

- Model the first two qwords as real fields. They are stable boundaries and
  correspond to the account key and selected character key in examples.
- Preserve trailing bits after the currently decoded prefix.
- Use a separate small-delta builder for the length `9` teardown companion body
  and keep the semantic name conservative.

### `3e3ace74`: Parent Type 2 Account/Selected-Character Link Row

Observed role:

- Parent type 2 sibling of `1d7bb8f6`, paired with `e274e8af`.
- `titan-light8` context 4 carries length `81`.
- Derived solo Tower context 48 carries length `9` while the companion
  `e274e8af` has a zero-length update.

Descriptor mapping:

| Item | Value | Citation |
| --- | --- | --- |
| Child token | `0x3e3ace74` | Observed under parent type 2 and documented in `notes/bap-packet-map.md`. |
| Token metadata address | `0x011ab7cc` | Static scan with `tools/resolve_bap7b_descriptors.py`. |
| Root schema handle | `0x808018b7` | Static descriptor scan and decoder handle. |
| Root schema root | `0x011ab808` | Resolver output for `--dump-handle 0x808018b7`. |
| Schema shape | 4 fields, stride `0x50`, bit span `0x50` | `tools/resolve_bap7b_descriptors.py` descriptor output. |

Known decoded fields:

| Schema path | Type | Meaning/hypothesis | Evidence |
| --- | --- | --- | --- |
| `root.0` | optional `u64`, row offset `0x08` | Account/root key, `0x4000000007bad13f` in inspected initial body. | Decoder output on `titan-light8` context 4; Ghidra keyed-row validation. |
| `root.1` | optional `u64`, row offset `0x10` | Selected character/resource key, `0x200000000ef35ec8` in inspected initial body. | Decoder output on `titan-light8` context 4. |
| `root.2` | optional nested `0x80805af2`, row offset `0x46` | Small state value. Initial body decodes signed 16-bit zero. | Descriptor output and decoder output. |
| `root.3` | optional nested/ref `0x80804712`, ref/tag `0x3e6e159a`, row offset/ref `0x84` | Unknown referenced/generated value. Same body shape as `1d7bb8f6`, but the descriptor ref/tag differs. | Descriptor output and decoder output. |

Builder guidance:

- Implement with the same high-level struct as `1d7bb8f6`, parameterized by
  token/handle/ref tag.
- Preserve raw trailing bits after the decoded prefix.

## Proposed Go Structs and Builders

These are intended as packet-model sketches. They mirror the current replay
types where possible, but name the child body schema boundary so later encode
and decode code can replace raw blobs without changing call sites.

```go
type ResourceListPacket struct {
	Parents []ResourceParent
}

type ResourceParent struct {
	Type     uint32
	Key      uint64
	Sequence uint32
	Flags    uint8
	Children []ResourceChild
}

type ResourceChild struct {
	Token            uint32
	Key              uint64
	Body             ResourceChildBody
	ZeroLengthUpdate bool // true when the observed/generator body length is zero
}

type ResourceChildBody interface {
	Token() uint32
	SchemaHandle() uint32
	MarshalSchemaBits(*SchemaBitWriter)
	RawFallback() []byte
}
```

Outer marshal layout should stay byte-for-byte compatible with
`internal/bap/resource.go`:

```go
func MarshalResourceList(p ResourceListPacket) []byte {
	// u32be parent count
	// for each parent:
	//   u32be Type
	//   u64be Key
	//   u32be Sequence
	//   u8    Flags
	//   u32be child count
	//   for each child:
	//     u32be Token
	//     u64be Key
	//     u32be len(body)
	//     body bytes
	panic("sketch")
}
```

Token-specific builders:

```go
type AccountRootB5DF struct {
	AccountKey uint64

	// Schema 0x80801803 -> 0x808018c7.
	Field23 *AccountLaunchNested23
	Field24 *AccountLaunchNested24
	Field25 *uint32

	// Needed for initial 17244-byte bodies and vault deltas because generated
	// descriptor fields remain width-zero/opaque in this pass.
	Raw []byte
}

func BuildAccountRootLaunchTail(accountKey uint64, f23 *AccountLaunchNested23, f24 *AccountLaunchNested24, f25 *uint32) ResourceChild
func BuildVaultAccountDeltaFromCapture(accountKey uint64, itemKind uint16, itemKey uint64) ResourceChild
func BuildAccountRootZeroLengthUpdate(accountKey uint64) ResourceChild
```

```go
type SelectedActivityEB4B struct {
	AccountKey uint64

	// Schema 0x80801743 -> 0x80801714.
	Field6  *SelectedLaunchField6
	Field10 *SelectedLaunchField10
	Raw     []byte
}

func BuildSelectedInitialFromCapture(accountKey uint64, raw []byte) ResourceChild
func BuildSelectedLaunchTail48(accountKey uint64, f6 SelectedLaunchField6, f10 SelectedLaunchField10, rawTail []byte) ResourceChild
func BuildVaultSelectedDeltaFromCapture(accountKey uint64, raw []byte) ResourceChild
```

```go
type CompactActivityE274 struct {
	Key    uint64
	HasKey bool

	// Schema 0x80801810.
	State16 *int16 // root.1, encoded as raw uint16(value + 0x8000)
	Small8  *int8  // root.2, biased form not fully named
	Nested3 []byte // root.3 raw nested 0x808016f8
	Nested4 []byte // root.4 raw nested/ref 0x808018db
}

func BuildCompactActivityState(key uint64, state int16) ResourceChild
func BuildCompactActivityZeroLengthUpdate(key uint64) ResourceChild
```

```go
type CharacterSnapshot30D struct {
	CharacterKey uint64

	// Schema 0x808017fd.
	SmallClassBlock CharacterSmallBlock // root.1 / 0x808017fc
	Progression     CharacterProgression // root.2 / 0x8080181a
	LargeStatePrefix []byte              // root.3 / 0x80801855 prefix
	RawTail          []byte
}

func BuildCharacterSnapshotFromCapture(characterKey uint64, raw []byte) ResourceChild
func BuildCharacterSnapshotZeroLengthUpdate(characterKey uint64) ResourceChild
```

```go
type RuntimeItem0EB6 struct {
	RuntimeKey uint64

	// Schema 0x80801732.
	Root1OwnerState ItemOwnerState
	Root2QuantityState ItemQuantityState
	ItemKindRaw uint16 // root.3, captured demo primary bit 217 width 16
	Root4Raw []byte
	Root5Raw []byte
	Root6Raw []byte
}

func BuildRuntimeItemRow(item RuntimeItem0EB6) ResourceChild
func BuildRuntimeItemFromCapture(itemKey uint64, raw []byte) ResourceChild
func BuildRuntimeItemZeroLengthUpdate(itemKey uint64) ResourceChild
```

```go
type AccountCharacterLink struct {
	Token        uint32 // 0x1d7bb8f6 or 0x3e3ace74
	SchemaHandle uint32 // 0x80801921 or 0x808018b7
	AccountKey   uint64
	CharacterKey uint64
	SmallState   int16
	RefRaw       []byte
	RawTail      []byte
}

func BuildType0AccountCharacterLink(v AccountCharacterLink) ResourceChild
func BuildType2AccountCharacterLink(v AccountCharacterLink) ResourceChild
```

## Field Boundary Citation Notes

- Outer parent and child byte offsets are established by
  `internal/bap/resource.go` and independently by
  `tools/analyze_bap7b_capture.py`.
- Client-side child header interpretation is established by Ghidra
  `FUN_0047dcc8`: token at child header `+0x00`, key at `+0x04`, length at
  `+0x0c`, body pointer after the 16-byte header.
- Token-to-class/schema selection is established by Ghidra `FUN_0047dbfc` and
  its call from `FUN_0047dcc8` at `0x0047dda4`: it resolves schema metadata and
  compares the child token against the metadata token word at offset `+4`.
- `0x005b40e8` is a candidate dispatch/applicator anchor from earlier notes,
  but its Ghidra decompile is a short OPD/stub form in the current MCP
  decompile (`mfspr r0,LR; bl 0x00d98a10`), so exact child field offsets are
  cited to `FUN_0047dcc8`, the recovered child applicator used by this pass.
- Child payload decode is established by Ghidra `FUN_00bee3a8`,
  `FUN_00bee484`, and the schema decode call to `FUN_001db1a8` around
  `0x0047df64`.
- Decoded row key validation is established by the comparison near
  `0x0047df74` in `FUN_0047dcc8`.
- Changed-row and new-row side effects are established by calls around
  `0x0047dfa8` and `0x0047dfe0`; `FUN_0048024c` is the visible update
  notification helper.
- MSB-first bit order is established both by `internal/bap/schema_bits.go` and
  the client bitreader setup/preload behavior in `FUN_00bee3a8` and
  `FUN_00bee484`.
- Schema handles, field order, presence bits, row offsets, nested handles, and
  descriptor ref tags above come from `tools/resolve_bap7b_descriptors.py` and
  `tools/decode_bap_schema_bits.py` run against `EBOOT.1.24.elf` and the
  capture bodies listed in this note.

## RE Coverage and Remaining Unknowns

This pass followed the previously open `0x7b` questions far enough to define
which bytes are structurally modeled and which bytes must still remain opaque
inside the current builders.

| Area | Explored evidence | Structification result |
| --- | --- | --- |
| Parent/child envelope | `internal/bap/resource.go` and `tools/analyze_bap7b_capture.py` agree on the 4-byte parent count, 21-byte parent header, 16-byte child header, and big-endian integer fields. Ghidra `FUN_0047dcc8` consumes a child-header pointer as `undefined4 *puVar4`, reads `*puVar4` as token, `*(longlong *)(puVar4+1)` as key, and `puVar4[3]` as length. | The outer envelope is fully structifiable as `ResourceList`, `ResourceParent`, and `ResourceChild`. Builders should not concatenate this header by hand anymore. |
| Token to schema/class mapping | Ghidra `FUN_0047dbfc` loops up to six candidate child classes for the parent type, resolves static metadata through `DAT_01896d50`, and compares the metadata token word at offset `+4` with the child header token. `FUN_0047dcc8` reports error code `3` through `FUN_002a8704` if no class matches. | Child `Token` is a real 32-bit selector distinct from the schema handle. The doc keeps token-specific builder functions and cites descriptor handles separately. |
| Parent type/key slot selection | `FUN_0047dcc8` scans up to `0x101` parent slots, comparing `*(char *)(slot+0x60)` with the parent type and `*(longlong *)(slot+0x80)` with the parent key. Failure reports error code `2`. | Parent `Type` and `Key` are separate selectors. The narrow capture set only shows parent types `0`, `2`, and `4`, but the struct must keep the full fields variable. |
| Row lookup/allocation | After schema class resolution, `FUN_0047dcc8` computes row stride from descriptor metadata, searches rows for the child key, searches again for an empty key slot if absent, and initializes a new row with `FUN_001dbcbc`. If no slot is available it reports error code `4`. | Child `Key` is a row key, not just a payload duplicate. Zero-key row slots are available-space markers in client state. |
| Body bitstream setup | `FUN_00bee3a8(bitreader, body_ptr, body_len)` stores begin pointer, end pointer, and length. `FUN_00bee484` preloads either up to 8 bytes into a left-shifted 64-bit buffer or reads an aligned 8-byte word, matching the MSB-first bit order in `internal/bap/schema_bits.go`. | Child `Body` must remain a bitstream, not a byte-field struct, until a token-specific schema decoder is used. Raw byte preservation is required for opaque tails. |
| Schema decode and key validation | `FUN_0047dcc8` calls `FUN_001db1a8(schema, bitreader, row, row, 1)`, then verifies `*(longlong *)row == child_key`. Mismatch reports error code `5`. Existing rows are copied before decode and compared with `FUN_009a7540`; changed rows notify via `FUN_0048024c`, while newly allocated rows notify via `FUN_0047efb0`. | For keyed tokens in this file, the first decoded qword is the child row key when present. Builders should set the header key and decoded key coherently rather than patching only one copy. |
| Zero-length bodies | The decompiled `FUN_0047dcc8` has no separate high-level delete branch before bitreader setup: it still calls `FUN_00bee3a8` with `body_len == 0`, runs the schema decode path, and then enforces the row-key check. Local zero-length decodes hit EOF immediately for presence-gated roots and enter only the no-presence wrapper for `eb4b8439`. Captures show zero-length `30d274d2`, `e274e8af`, `eb4b8439`, and `0eb6ac38` rows during teardown. | Treat zero-length bodies as capture-proven zero-length teardown/invalidation-correlated frames, but not as decoded empty schema rows and not as a proved delete opcode. The safest Go representation is an explicit `ZeroLengthUpdate`/`BodyLen == 0` branch that bypasses token-specific field builders. |
| Width-zero descriptor kinds | `tools/resolve_bap7b_descriptors.py` and `tools/decode_bap_schema_bits.py` were already run against `EBOOT.1.24.elf` and show scalar type ids such as `2`, `10`, and `11` for which the current local decoder cannot assign a width. Ghidra confirms the client routes all bodies through the generic `FUN_001db1a8` schema engine, but the decompile of `FUN_001db1a8` in this MCP session collapses to a call through `FUN_00278d6c`, so the per-scalar decoder switch is not recovered here. | Token builders in this note expose decoded fields only where descriptor tooling gives stable bit offsets. Large `b5df2907`, `eb4b8439`, `30d274d2`, and `0eb6ac38` bodies must keep raw body bytes or raw tail bit ranges after known fields. This is an explored decoder limitation, not an omitted step. |
| Nested schemas | Descriptor output identifies nested schemas including `0x808018c7`, `0x80801714`, `0x80801855`, and `0x80801846`. The Ghidra path proves these are consumed by the generic schema engine after token/class resolution, but the scalar/nested switch body was not recovered from `FUN_001db1a8` in the loaded decompile. | The proposed Go structs keep named nested handles and known key/reference fields, then preserve undecoded nested bytes. Vault-transfer mutation should write the known runtime-key bits only when the bit offset is cited, otherwise preserve the captured body. |
| Item references in vault deltas | `internal/bap/demo_vault.go` and bit scans identify the captured weapon key `0x60000019d4579372` at account-delta bit `1059` and compact kind `0x8e0e` at bit `1042`. Equivalent selected-account delta references were searched by exact key scanning in existing tooling and this pass did not isolate a stable bit offset. | The account-delta builder may expose the known item-reference patch point. The selected-account delta builder should not invent a field; keep that region raw in the current struct model. |
| Stale structural analogs | The stale `EBOOT.elf` analog remains useful only as a sanity check for the same parent/child/list shape. The current authoritative evidence is the loaded `EBOOT.1.24.elf` child path: `FUN_0047dbfc`, `FUN_0047dcc8`, `FUN_00bee3a8`, `FUN_00bee484`, and `FUN_001db1a8`. | This file no longer relies on stale-program handler names for struct boundaries. |
