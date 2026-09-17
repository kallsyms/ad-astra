# PS3 TTK static resource / sensor pilot

`guardian-catalog.json` is normalized metadata extracted from the active
Cosmodrome activity package `ps3_cosmo_activities_activity_025c_5.pkg`. It contains
no package binaries, memory dumps, account identities, keys or captured state
bodies. Every used object, placement root and matching configuration has its
individual extract hash in `sources`.

The comparisons derive from read-only RPCS3 registry snapshots during the
September 16 successful Guardian Rises trial: R Breach, G Divide, R Dock 13,
R final movie. Only resource identity, schema handles and comparison results
are retained. These are emulator observations, not claimed hardware snapshots.
The hardware mission baseline remains
`captures/ps3/traffic/20260528-235922/`; see the Guardian mission progress log
for exact record selection and trial provenance.

Generate with `tools/package_sensor_catalog.py`, selecting object tags
`80cb8165`, `80cb8167`, `80cb83df`, `80cb8685`. Schema comparison is optional;
without local live snapshots the static inventory can still be reproduced from
matching package extracts. Source filenames/hashes identify the extraction.

## Verified raw PS3 layouts

All scalar words here are big-endian; relative pointers are signed 32-bit and
relative to the pointer field itself. Offsets refer to raw size-prefixed tags.

`8080076e` object:

- `+00` byte size, `+08` registry key.
- `+10` slot count, `+14` relative pointer to array header.
- `+1c` placement count, `+20` relative pointer to array header.

Array headers have marker `80800184` immediately before the target, then count,
element-class, zero, zero. Data starts at **header+16**. The two zero words
are header padding, not a slot. Slot array class `808007d3` has stride 8:
family in the high byte of word 0, then relative UTF-8 NUL-terminated name.
The actual zero-based ordinal is the resource index.

Placement array class `808005e9` has stride 24: signed map-bubble at +0,
phase hash +4, entity-placement tag +12, count/pointer +16/+20 to `80804222` tag handles
(stride 4). Common placements can use map-bubble -1. Observed map indices
3/12/13 correspond to wire slices 24/96/104; this is not a universal index
conversion until the activity/scenario graph is resolved.

The verified direct `808003f6` root form is 48 bytes with configuration tag at
+12. Other root forms are explicitly unsupported. `80800861` configurations
contain aligned descriptors with self tag +0, prefix marker `3c` or `40` +4,
component class +8, registry key +36, packed family/index +40, signed map-bubble
+44, sensed schema +56, auth schema +60. `ffffffff` means no schema.
The middle byte of packed family/index is reserved zero.

Do not identify descriptors by self tag/prefix alone: internal relocation
records produce false positives. The tool also requires declared key/family/
index, a component class and plausible schema handles. This is a bounded
scanner, not yet a complete component-tree parser.

`native-reset-excerpts.txt` contains targeted disassembly documenting native
schema reset and optional-body decoding. Its header records the exact binary
hash and existing patch manifest; no new executable patch was made.

## Complete scenario follow-up

`complete-scene-comparison.json` compares the scenario-selected runtime catalogs
in `v2/internal/bap/content/` with nine saved live registries. Every identity and
schema pair matches. `complete-scene-sources.json` records hashes for all object,
root/configuration and scenario/entry/resource-list dependencies used by these
exports. It contains no raw assets or memory. The original `guardian-catalog.json`
is retained as the historical four-object pilot, not the current complete roster.

Additional validated layouts: scenario name pointer +0x28, bubble array +0x34
(`8080060c`, stride12), each group's state array +4 (`808006a8`, stride60),
state hash +4 and entry tag +52. Scene entry `808008f0` has name pointer +4,
scenario hash +8, map index +12 and resource-list tag +16. Resource-list arrays
at +4/+12/+20 have element class `808040d3`, stride4. All use the same array
header convention above. Type0x80 scenario/resource-list files have no stable
8080 class ID; validate structure instead of guessing from the reference word.

`native-owner-excerpts.txt` establishes source map slice-set ownership and the
separate global domain. Dynamic generated-state trials and screenshots are in
`captures/rpcs3/analysis/20260917-generated-bubbles/`, explicitly separated from
hardware capture evidence.
