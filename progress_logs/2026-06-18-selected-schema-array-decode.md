# 2026-06-18 Selected-Character Array Decode

## Inputs

- Primary capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`
- Schema note:
  `notes/bap-schema-bitstream.md`

## Work Performed

- Added inline array-wrapper decoding to `tools/decode_bap_schema_bits.py`.
  The detector recognizes v1.24 inline schemas whose root metadata names an
  array capacity, child stride, duplicate child stride, and child field count,
  then consumes the child schema once per fixed slot.
- Re-decoded selected-character `0xeb4b8439/0x200000000ef35ec8` deltas for
  quest progression, Xander quest accept, and Sterling-created item rows.
- Updated the active tracker and schema note to replace raw bit-scan-only
  reference claims with concrete `root.0.3.1[index]` paths.

## Evidence

- The selected-character root is still
  `0x80801743 -> 0x80801714`. The active reference block is
  `root.0.3`:
  - `root.0.3.0`: present `u32-ish` count/high-water-like value.
  - `root.0.3.1`: `0x8080547d` array wrapper, capacity `0x140` slots.
  - Array child schema `0x808016e0`: optional compact kind, optional runtime
    key, and three optional metadata/counter fields.
- Xander quest accept, context `697`, selected delta:
  - `root.0.3.0 = 93`.
  - `root.0.3.1[282]`: raw kind `0x972c`, runtime key
    `0x60000019d5b18973`, `entry.2 = 1`, `entry.3 = 92`.
  - This explains the previous raw scan hit: the runtime key starts at bit
    `0x5b9`, with the kind field starting 17 bits earlier.
- Quest progression, context `24`, selected delta:
  - `root.0.3.0 = 62`.
  - `root.0.3.1[278]`: raw kind `0x98b5`, runtime key
    `0x60000019d5a40af6`, `entry.3 = 61`.
  - `root.0.8.1[3]` carries `2000/2000/2000`.
  - `root.0.8.1[5]` carries `5210/2000/2000`, matching the sparse runtime
    update to `0x60000019d42416a9`.
- Sterling item creation selected deltas:
  - Context `753`: `root.0.3.1[45]` raw kind `0x954f`, runtime key
    `0x60000019d5b180f4`, `entry.2 = 1`, `entry.3 = 103`.
  - Context `754`: `root.0.3.1[58]` raw kind `0x954b`, runtime key
    `0x60000019d5a3ede0`, `entry.2 = 1`, `entry.3 = 106`.
  - Context `755`: `root.0.3.1[59]` raw kind `0x954b`, runtime key
    `0x60000019d5b18807`, `entry.2 = 1`, `entry.3 = 109`.
- Corrected negative:
  - The earlier `root.0.16.0 = 5/7` candidate was caused by the old decoder
    reading top-level fields before consuming all 320 array slots.
  - With array-wrapper decoding enabled, `root.0.16` is absent in contexts
    `753`, `754`, and `755`.

## Verification

- `python3 -m py_compile tools/decode_bap_schema_bits.py`
- `python3 tools/decode_bap_schema_bits.py --handle 0x80801743 --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 697 --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 --max-depth 8 --array-entry-limit 20`
- `python3 tools/decode_bap_schema_bits.py --handle 0x80801743 --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 24 --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 --max-depth 8 --array-entry-limit 20`
- `python3 tools/decode_bap_schema_bits.py --handle 0x80801743 --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 753 --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 --max-depth 8 --array-entry-limit 30`
- `python3 tools/decode_bap_schema_bits.py --handle 0x80801743 --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 754 --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 --max-depth 8 --array-entry-limit 30`
- `python3 tools/decode_bap_schema_bits.py --handle 0x80801743 --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 755 --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 --max-depth 8 --array-entry-limit 30`

## Next Targets

- Build an encoder for `root.0.3.1` entries so selected-character references
  can be emitted deliberately instead of cloned or raw-bit patched.
- Resolve Black Garden's runtime compact kind and row shape, then add a
  selected reference plus matching `0x0eb6ac38` runtime row in the character
  load snapshot.
- Use the corrected selected decode to revisit inventory shimmer; the full
  runtime item rows and `root.0.16` are now weak candidates, while
  `root.0.3.1` metadata and selected-summary side effects remain active
  candidates.

## Addendum: Minimal Go Emitter

- Added `internal/bap/selected_refs.go`, which emits a minimal
  selected-character `root.0.3` delta:
  - `root.0.0..2` absent.
  - `root.0.3` present.
  - `root.0.3.0` present with the biased count/high-water value.
  - `root.0.3.1` present with all 320 fixed array slots encoded.
  - `root.0.4..17` absent.
- The emitter can currently build a complete `0x7b` selected-character frame
  through `selectedReferenceDeltaFrame`, using parent
  `4/0x4000000007bad13f` and child
  `0xeb4b8439/0x200000000ef35ec8`.
- Unit tests verify capture-derived slot positions:
  - Xander accept shape: slot `282`, kind `0x972c`, key
    `0x60000019d5b18973`, metadata `1/92`, body length `225`.
  - Quest progression shape: slot `278`, kind `0x98b5`, key
    `0x60000019d5a40af6`, metadata `61`, body length `221`.
  - Sterling item shape: frame wrapper around slot `59`, kind `0x954b`, key
    `0x60000019d5b18807`.
- Corrected bit wording: for Xander slot `282`, `entry.1` has its presence
  bit at `0x5b9`; the 64-bit runtime key value begins at bit `0x5ba`. For
  quest progression slot `278`, `entry.1` has its presence bit at `0x5a5`; the
  runtime key value begins at bit `0x5a6`.

Verification after the emitter addendum:

- `go test ./internal/bap`

Updated next targets:

- Wire the selected-reference frame helper behind a narrow diagnostic flag or
  controlled quest-progress hook, then verify whether the client accepts a
  server-generated selected-reference delta without copied capture tail fields.
- Resolve Black Garden's runtime compact kind and row shape, then pair the
  emitted selected reference with a matching `0x0eb6ac38` runtime row.
- Use the emitted delta path for live Quest-page and orbit notification tests.

## Addendum: Full Snapshot Raw Scanner

After restoring this research branch from the cleanup stash, I added
`--raw-scan-runtime-keys` to `tools/summarize_selected_refs.py`.

The schema decoder is still the right tool for sparse selected-character
deltas, but the full selected-character load snapshots behave differently:
decoding `20260616-161919` context `2` or `20260616-172247` context `2` through
handle `0x80801743` consumes only the early bitstream fields, reports
`root.0.3.1` absent, and leaves the large residual body unconsumed. The raw
scanner handles that case by collecting runtime keys from `0x0eb6ac38` children
in the same capture, scanning selected `0xeb4b8439` bodies bit-by-bit for those
64-bit keys, and decoding the 18 preceding bits as the optional compact-kind
field. By default it only prints hits with both presence bits set and a compact
kind in `0x8000..0x9fff`.

Reproducible checks:

- `python3 -m py_compile tools/summarize_selected_refs.py`
- `python3 tools/summarize_selected_refs.py captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl --context 2 --raw-scan-runtime-keys --kind 0x972c`
- `python3 tools/summarize_selected_refs.py captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl --context 2 --raw-scan-runtime-keys --kind 0x98ba --kind 0x9775 --kind 0x98c1 --kind 0x97c2 --kind 0x972c --kind 0x98f3 --kind 0x9887`
- `python3 tools/summarize_selected_refs.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 2 --raw-scan-runtime-keys --kind 0x975b --kind 0x9773`

Evidence:

- Initial `20260616-161919` selected load context `2`, sequence `0x3`, has 20
  ref-like raw hits.
- Initial `20260616-172247` selected load context `2`, sequence `0x1af`, has 45
  ref-like raw hits.
- The Moon-unlocked/full comparison snapshot carries the quest-like cluster:
  `0x98ba/0x60000019d5b19243`, `0x9775/0x60000019d5b19e1f`,
  `0x98c1/0x60000019d5b18597`, `0x97c2/0x60000019d5b19b57`,
  `0x972c/0x60000019d5b18973`, `0x98f3/0x60000019d5aac2d9`, and
  `0x9887/0x60000019d5b17f56` at bits `0xc60b..0xca49`.
- The Xander accepted quest row is reproduced in the full snapshot:
  bit `0xc8df`, kind `0x972c`, key `0x60000019d5b18973`.
- Initial `20260616-161919` carries older left-only quest-like rows
  `0x975b/0x60000019d45798ec` and `0x9773/0x60000019d457a51a` at the same
  compact region where the later snapshot carries newer accepted rows.
- Direct byte scans of those seven later quest-like `0x0eb6ac38` runtime row
  bodies found no big- or little-endian occurrences of Black Garden's current
  package/title/activity anchors: `0x01da0000`, `0x000001da`, `0x80a616cb`,
  `0x55f93db5`, `0x679f807e`, `0x8639835c`, `0x80d00005`, or `0x80d000a4`.

Interpretation: full selected-character snapshots contain the same
compact-kind/runtime-key references as sparse deltas, but not through the sparse
schema path currently decoded by `decode_bap_schema_bits.py`. This strengthens
the selected-reference model for quests, inventory, and vendor mutations, but
it still does not identify the Black Garden runtime row. No observed full
snapshot row has been tied to Black Garden's `0x01da` package family yet.
