# 2026-06-12 Item Kind Neighbor Sweep

Context: swept character inventory runtime item kinds around the UI-proven
Khvostov kind `0x8e0e` by rewriting the Titan primary item row in the character
resource response and inspecting the character inventory in RPCS3.

## Setup

- Server target item key: `0x60000019d4484597`.
- Captured source kind: `0x8e17`.
- Rewrite mode: coherent character-item rewrite.
- Replay baseline: `tower-solo-gold`.
- Inspection flow: deterministic RPCS3 input to select Titan, open character
  inventory, and hover the primary weapon slot.
- Scratch evidence:
  `.d1/runlogs/item-kind-neighbor-sweep-20260611/fixedstick1/`.
- Per-candidate screenshot: `kind-0xNNNN/flow/019-screenshot.png`.
- Each candidate server log contained exactly one
  `demo_character_item_kind_rewritten=true` hit.

## Results

| wire kind | decoded low value | displayed item | UI type | package index | public hash | investment tag | string row |
| --- | --- | --- | --- | ---: | --- | --- | --- |
| `0x8e0c` | `0x0e0c` | Upgraded S-32C | Vehicle | `3157` | `0x53ff076d` | `0x80a5e02d` | `0x80a5d2cb` |
| `0x8e0d` | `0x0e0d` | Marshal-A0 | Auto Rifle | `3158` | `0xdbaa857b` | `0x80a5e02e` | `0x80a5d2cc` |
| `0x8e0e` | `0x0e0e` | Khvostov 7G-02 | Auto Rifle | `3159` | `0x1cba8a98` | `0x80a5e02f` | `0x80a5d2cd` |
| `0x8e0f` | `0x0e0f` | Tengoku FR2 | Fusion Rifle | `3160` | `0x4c9eb9c3` | `0x80a5e030` | `0x80a5d2ce` |
| `0x8e10` | `0x0e10` | Duke Mk. 20 | Hand Cannon | `3161` | `0x224575ad` | `0x80a5e031` | `0x80a5d2cf` |

Package-side rows came from the Charm-style Taken King tables:

- Public hash/index row: `0x80a58051`, tuple layout
  `0x20 + index * 12 -> public_hash, 0, investment_tag`.
- Item string row: `0x80a5801a`, tuple layout
  `0x20 + index * 8 -> 0, item_string_row`.

## Conclusions

- Every swept value changed the displayed item. In this neighborhood, the low
  bit is part of the item selector; it is not ignored as a flag.
- The runtime wire kinds are contiguous and display in the same order as the
  package-side item indexes for this local cluster.
- The relation observed here is:
  `wire kind 0x8e0c..0x8e10 -> decoded 0x0e0c..0x0e10 -> package indexes 3157..3161`.
- This argues against a shuffled lookaside table for this specific range, but
  still implies a translation/offset layer between decoded compact kind and the
  public investment item index.
- Slot category is not enforced by the primary weapon slot. A vehicle, fusion
  rifle, and hand cannon all rendered in the primary weapon slot when the row
  was coherently rewritten, so the compact kind is controlling the actual item
  identity rather than only plugs/sockets or display attributes.

## Gjallarhorn Offset Test

Tested whether the local Khvostov-neighborhood offset generalizes to
Gjallarhorn.

- Local table row for Gjallarhorn: package index `2075`, public hash
  `0x4bf4be3f`, investment tag `0x80a5dbf3`.
- Offset inferred from Khvostov neighborhood:
  `decoded_kind 0x0e0e - package_index 3159 = 439` (`0x1b7`).
- Candidate Gjallarhorn decoded kind:
  `2075 + 439 = 2514` (`0x09d2`).
- Candidate raw wire kind with the observed high bit set: `0x89d2`.
- RPCS3 test used the same coherent character-item rewrite path as the sweep,
  targeting item key `0x60000019d4484597`.
- Server log confirmed exactly one rewrite hit for `0x89d2`:
  `demo_character_item_kind_rewritten=true`.
- Result screenshot:
  `.d1/runlogs/gjallarhorn-offset-test-20260612/kind-0x89d2/flow/019-screenshot.png`.
- Observed UI result: `Willbreaker's Watch`, helmet, legendary,
  `12 DEFENSE`.

Conclusion: the simple `decoded kind = package index + 0x1b7` relation is local
to the `0x8e0c..0x8e10` cluster. It does not resolve Gjallarhorn. The compact
kind still needs a proper resolver or lookup table rather than a single global
offset from package item index.

## Static Table Shape Check

Searched decoded package rows for a table-shaped bridge between the proven
Khvostov-neighborhood compact values and package-side investment tags.

The scanner did find the five increasing investment tags in
`ps3_investment_globals_012c_0.pkg` row `0x80a58051`, the known
`public_hash, 0, investment_tag` index:

- Pattern: `0x80a5e02d..0x80a5e031`.
- Row: `0x80a58051`, ref/class `0x80801933`.
- Layout: big-endian `u32` investment tag every 12 bytes.
- Investment-tag field for the five-row run starts at offset `0x9424`;
  Khvostov's investment tag is at `0x943c`.
- Looking backward from Khvostov by public-index/package-entry distance:
  `-0x285` entries lands on `0x80a5ddaa` (the item rendered by raw
  `0x89d2`/Willbreaker's Watch), and `-0x43c` entries lands on
  `0x80a5dbf3` (Gjallarhorn).
- Looking `-0x1b7` entries lands on `0x80a5de78`, not Willbreaker or
  Gjallarhorn.

That means the table is useful for public/investment ordinal lookup but does
not explain the runtime compact kind. The failed Gjallarhorn candidate used the
local `decoded compact kind - package index = 0x1b7` relation; the actual
public-index distances around Khvostov are different (`0x285` to Willbreaker,
`0x43c` to Gjallarhorn).

Also extracted and checked compact-side rows:

- `0x80aa89d2` exists in `ps3_globals_0154_0.pkg` at entry `0x09d2`, ref/class
  `0x80800734`, type `0x10`, subtype `0x00`, size `0x384`.
- The `0x80aa8e0c..0x80aa8e10` neighboring compact tags exist in the same
  package, but they are not homogeneous rows; refs/types/sizes vary
  (`0x10`, `0x20`, `0x41` rows).
- Direct payload checks of the compact rows did not find Khvostov,
  Willbreaker, or Gjallarhorn public hashes or investment tags.

Current conclusion: the compact wire value appears to be interpreted as, or
near-directly converted into, a `0x80aa....` globals tag. The identity/name path
then likely flows through the contents/references of that compact-side row
rather than through a single obvious flat `compact -> investment` table.

## Ghidra/Disassembly Check Of `0x80aa` Theory

Followed the v1.24 client lookup path in Ghidra plus local PowerPC disassembly
from `.d1/ps3-capture/EBOOT.1.24.elf`.

Relevant path:

- `0x0046bae8` is an item-card/details lookup wrapper. It sign-extends the
  16-bit compact kind and calls `0x002a2fc8`.
- `0x002a2ee4` resolves/caches the item manager root at `DAT_01ab5150` and
  then resolves the manager row's `+0x20` table source into `DAT_01ab5150+8`.
- `0x002a2fc8` calls `0x002a2ee4`, bounds-checks `extsh(kind)` against the
  table count, then computes `table + table_rel + 0x14 + kind * 4`. The word at
  that slot is a relative pointer to the definition row returned to the UI path.
- `0x002a66dc` is the sibling metadata lookup. It resolves the manager row's
  `+0x190` table source into `DAT_01ab5150+0xbc`, bounds-checks the same
  signed compact kind, then computes `table + table_rel + 0x14 + kind * 0x18`.
- UI callers around `0x0046ee3c` and `0x0046f560` take word 0 from that
  metadata entry and resolve it through the global registry helper
  `0x002086d8`.

Verdict: the hot lookup path does not visibly construct
`0x80aa0000 | compact_kind`. It treats the compact kind as an index into
manager-sourced runtime tables. The package fact that known controls correlate
with `ps3_globals_0154_0.pkg` tags `0x80aaNNNN` remains useful for authoring
once a resource entity is known, but the client lookup itself is table-index
based. This weakens the "near-directly converted into `0x80aa....`" wording:
the resource/entity graph is still the likely naming route, but the actual
runtime lookup may be populated from manager rows and relative-pointer tables
rather than a direct bitwise tag construction.

## 2026-06-12 Live Runtime Table Dump

Ran another live RPCS3 inventory probe against the local server with coherent
selected-character rewrite:

- target key: `0x60000019d4484597`
- source kind: `0x8e17`
- replacement kind: `0x8e0e`
- input flow: `tools/input_examples/select_titan_inventory_primary.yml`
- scratch output:
  `.d1/runlogs/item-kind-probes/live-transform-20260612/`

The first broad dump used `--scan-tables` and wedged PINE after touching bad
candidate pointers. After restarting RPCS3, reran a direct metadata-table dump
without speculative table scans:

```sh
python3 tools/dump_item_definition_tables.py \
  --timeout 10 \
  --kind 0x8e0e --kind 0x8e17 --kind 0x0e0e --kind 0x0e17 \
  --words 6 \
  --dump-metadata-range 0x8e00:0x8e30 \
  --dump-metadata-range 0x0e00:0x0e30
```

Artifacts:

- `.d1/runlogs/item-kind-probes/live-transform-20260612/table-dump-direct.txt`
- `.d1/runlogs/item-kind-probes/live-transform-20260612/table-dump-direct.json`
- `.d1/runlogs/item-kind-probes/pkg-extract-live-direct-20260612/`

Direct live results in the character inventory UI state:

- manager pointer: `0x33d9c080`
- manager tag: `0x80a58000`
- `DAT_01ab5150+0xb8`: `metadata_a = 0x700ff000`
- `DAT_01ab5150+0xbc`: `metadata_b = 0x700dac80`
- `metadata_b[0x8e0e]` window:
  `80a58086 811c9dc5 811c9dc5 0365ffff 00000005 00001c4c`
- `metadata_b[0x8e17]` window:
  `811c9dc5 00010000 3ef8819d 00000000 80a58088 811c9dc5`
- `metadata_a[0x8e0e]` window:
  `00000000 80a58698 811c9dc5 811c9dc5 00800000 d98aaaf7`
- `metadata_a[0x8e17]` window:
  `00800000 342a95ea 00000000 80a586a8 811c9dc5 811c9dc5`

Package extraction:

- `0x80a58086`: `ps3_investment_globals_012c_0.pkg`, ref/class
  `0x808034cf`, size `0x1b4`, contains child tag `0x80a58527`.
- `0x80a58088`: `ps3_investment_globals_012c_0.pkg`, ref/class
  `0x808034cf`, size `0x1c4`, contains child tag `0x80a58529`.
- `0x80a58527`/`0x80a58529`: ref/class `0x808008b9`, stat/tuning-shaped rows;
  no public hash, investment tag, compact raw kind, or `0x80aa....` compact tag.
- `0x80a58698`/`0x80a586a8`: type-`0x80` rows in
  `ps3_investment_globals_012c_0.pkg`; no public hash, investment tag, compact
  raw kind, or `0x80aa....` compact tag.
- Manager list row `0x80a58003` contains `0x80a58086` at list index `28` and
  `0x80a58088` at list index `30` as `(zero, metadata_tag)` entries.

This supersedes the earlier provisional wording that treated
`0x80a600f6..0x80a600f8` / `0x80a60111..0x80a60113` as the primary stable
mapping. Those update-package rows were observed in a different/detail table
state and remain useful evidence that the compact kind reaches presentation
metadata, but they also do not contain public hashes, investment tags, compact
raw kinds, or `0x80aa....` compact tags.

Current conclusion: for known controls, the full chain is empirical and split
across two correlated ID spaces:

- public/name side:
  `name/public hash -> 0x80a58051 tuple index -> investment tag -> string row`
- runtime/control side:
  `BAP raw compact kind -> schema decoded low value -> runtime metadata table
  index -> metadata rows such as 0x80a58086/0x80a58527`

No direct package reference, co-occurrence row, or arithmetic transform from
`0x8e0e` to investment tag `0x80a5e02f` has been found. The known Khvostov and
Marshal-A mappings are UI-proven correlations between the two spaces, not a
general resolver for arbitrary public hashes such as Gjallarhorn.

## 2026-06-12 Static Runtime Table Generation Follow-Up

Kept RPCS3 running and continued with static disassembly/package work only.

Corrected the earlier live-table interpretation:

- `0x002a2ee4` resolves the `0x80a58000` investment-globals root through the
  global package manager at `0x01896d50`, caches it at `DAT_01ab5150`, resolves
  root offset `+0x20` (`0x80a58003`), and returns that child row plus four
  bytes.
- `0x002a2fc8` calls `0x002a2ee4`, bounds-checks the signed input against the
  `0x80a58003` count (`0x1d4`/468), then indexes
  `table + rel + 0x14 + index * 4`.
- `0x002a65f8` resolves root offset `+0x190` (`0x80a58031`) into
  `DAT_01ab5150+0xbc`; `0x002a66dc` bounds-checks against that child count
  (`0x1f`/31), then indexes `table + rel + 0x14 + index * 0x18`.
- Therefore raw `0x8e0e` and decoded `0x0e0e` are not direct valid indices into
  those observed child rows. The previous live dump windows likely read
  adjacent/out-of-bounds package memory and should be treated as weak evidence
  unless known controls validate in the same state.

Package extraction for the manager root remains useful:

- `0x80a58000` (`investment_globals`, ref/class `0x8106014c`) is the static root.
- Root offset `+0x20` is `0x80a58003`; header count is `0x1d4`.
- Root offset `+0x188` is `0x80a58030`.
- Root offset `+0x190` is `0x80a58031`; header count is `0x1f`.
- `0x80a58003` contains metadata tags `0x80a58086` and `0x80a58088` as
  `(0, tag)` pairs, but does not contain the public hashes, investment tags, or
  compact tags for the Khvostov/Marshal controls.

Static loader/materializer callback evidence:

- Function descriptor list `0x01374520` is referenced by the outer callback
  registry table at `0x018c1570` with count `5`.
- Its first entries point at descriptors `0x01886c70`, `0x01886c78`,
  `0x01886c80`, `0x01886c88`, and `0x0187bf28`.
- Descriptor `0x01886c70` points at code `0x00cc1310`.
- `0x00cc1310` resolves a package row from the incoming `(tag, rel)`, reads
  `lhz row+0x40`, increments it, and passes that halfword to `0x0109fbb4`.
- `0x0109fbb4` walks a table at `row+0x20`/`row+0x24` with stride `0x48`;
  each entry resolves a target package row from `entry+0x34` plus `entry+0x38`
  and writes the supplied halfword to target offset `+0x28`.

That proves at least one relevant runtime field/table family is generated by
package loader callbacks from static package rows, not by hard-coded constants.
It does not yet prove the exact BAP compact-kind-to-item-name bridge.

Built a temporary ignored scanner,
`.d1/tiger-pkg/examples/scan_item_bridge_pairs.rs`, to test for simple static
bridge rows. It checks whether several known weapons share one local byte
relationship between BAP compact kind and public index/public hash/investment
tag.

Linux/Oodle-backed scan:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1:/repo \
  -v '/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/packages:/packages:ro' \
  -w /repo/.d1/tiger-pkg \
  -e LD_LIBRARY_PATH=/repo/.d1/tiger-pkg/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/tiger-pkg/target-linux-amd64/debug/examples/scan_item_bridge_pairs \
  -v d1_ttk -p ps3 /packages \
  --pkg 012c --pkg 012e --pkg 012f --pkg 0154 --pkg 0151 \
  --max-distance 256 --min-pairs 3 --max-rows 80 --progress-every 500
```

Result:

```text
done rows=0 scanned_rows=34963
```

This rules out the obvious co-located static bridge shape in the likely package
families: no row had three or more known weapons sharing a fixed local
relationship between compact kind (`0x8e0c..0x8e10`, `0x8e17`) and public index,
public hash, or investment tag. The best next static target is now earlier
client normalization: trace from the decoded `0x0eb6ac38.root.3`/inventory item
state into the small table selector consumed by `0x002a2fc8` and
`0x002a66dc`.

## 2026-06-12 Runtime Table Generation Addendum

Continued the static pass while leaving RPCS3 running.

Key correction: `0x002a2fc8` does an unsigned `cmplw` after `extsh`. A raw BAP
kind such as `0x8e0e` becomes `0xffff8e0e` and cannot pass the
`0x80a58003` count check (`0x1d4`). Decoded `0x0e0e` is also out of range. The
late item-card path therefore cannot consume raw BAP kind values directly.

Static generation model:

- `0x80a58003` is a package row under the `0x80a58000` investment-globals root.
- `0x002a2ee4` caches the root/child row, and `0x002a2fc8` calls the package
  manager vfunc at `+0x188` before resolving the selected slot as a relative
  pointer. The "runtime" lookup table is static tag data plus lazy package
  resolution, not a hard-coded array.
- The static `0x80a58003` row alternates zero/tag words. Khvostov metadata tag
  `0x80a58086` appears at byte offset `0x104`, selector slot `0x39`.
  Marshal-A metadata tag `0x80a58088` appears at byte offset `0x114`, selector
  slot `0x3d`.
- A read-only PINE check against the currently running emulator found the old
  cache slots zero in the current state, so no runtime conclusion was drawn from
  that probe.

Package scans:

- `search_tag_payloads --pkg 012c` found `0x80a58086` and `0x80a58088` only in
  `0x80a58003` plus related `0x808034cf` metadata rows; compact-resource tags
  were not present in `012c`.
- `search_tag_payloads --pkg 0154` found Khvostov compact-resource tag
  `0x80aa8e0e` in `0x80aa8de6` at offset `0x1c8`; the same scan did not expose
  the runtime metadata tags.
- Targeted co-occurrence scans over `012c/012e/012f/0151/0154` found no row
  containing both a known compact-resource tag (`0x80aa8e0e`/`0x80aa8e17`) and
  the matching runtime metadata tag (`0x80a58086`/`0x80a58088`) or child tag
  (`0x80a58527`/`0x80a58529`).
- Public-hash/investment co-occurrence still resolves through `0x80a58051`;
  the scan found the expected Khvostov public hash/investment pair there, not a
  compact/resource bridge.

Current conclusion: the runtime table-generation question is mostly answered:
the tables are generated from static package rows and lazily resolved by the
package manager. The remaining unknown is earlier normalization from BAP
`0x0eb6ac38.root.3` raw values into the small item-card selector slots.

## 2026-06-12 Static Table Follow-up

Kept RPCS3 running and did not restart or drive the emulator. Rechecked the
runtime-table question against the extracted package rows and local disassembly.

Useful confirmed model:

- The item-card lookup tables are not generated by a dynamic synthesizer. They
  are static package rows under the `0x80a58000` investment-globals root, then
  lazily resolved/cached by the package manager.
- In the local ELF, the initializer around `0x00418afc..0x00418b38` sets up
  `DAT_01ab5150` as a lazy object slot and `DAT_01ab5150+8`/`0x01ab5158` as a
  constructed flag. Do not treat `+8` as a child-row pointer; child rows are
  reached by resolving package tags through the manager.
- The known primary child row is `0x80a58003`, selected from root offset
  `+0x20`; the sibling metadata row is `0x80a58031`, selected from root offset
  `+0x190`.
- `0x80a58003` has count `0x1d4`, so raw BAP kind `0x8e0e` and decoded low
  value `0x0e0e` cannot be direct table indices. The validated controls land at
  much smaller selector slots: Khvostov metadata tag `0x80a58086` at slot
  `0x39`, and Marshal-A metadata tag `0x80a58088` at slot `0x3d`.
- `0x80a58031` has count `0x1f`, which further confirms that the late
  `0x002a66dc` card path is selector-based, not raw-kind-based.

This answers the user's static-generation question for the runtime tables:
they are package-authored rows plus lazy package-manager resolution. The still
unresolved bridge is earlier: the client must convert BAP item state, including
raw `0x0eb6ac38.root.3` values such as `0x8e0e`/`0x8e17`, into the normalized
selector or item-object fields consumed by the late UI/card helpers.

One caution from this pass: multiple ELF copies in `.d1/` do not all line up
with the address labels in the notes, and Ghidra/R2 can disagree around OPD or
containing-function boundaries. Future static work should first anchor the
exact clean v1.24 ELF loaded as `EBOOT.elf` in Ghidra before naming new
addresses. The package-row evidence above does not depend on that ambiguity.

Also updated `tools/dump_item_definition_tables.py` so its default direct dump
no longer treats `DAT_01ab5150+8` as a table pointer. The helper now labels that
word as the lazy object's constructed flag and frames raw BAP values as
diagnostic probes only; a future live table dump needs a real child-row pointer
anchor or explicit selector range.

## 2026-06-12 Static Selector/Generation Pass

Kept RPCS3 running and did not restart, drive, or kill the emulator. Continued
with Ghidra MCP plus raw PowerPC disassembly from
`.d1/ps3-capture/EBOOT.1.24.elf`.

Ghidra caveat: the current database has bad function boundaries around several
small helpers, so the decompiler often folds the addresses into neighboring
thunks. Raw disassembly is the reliable source for the addresses below.

Confirmed late table-generation path:

- `0x002a2ee4` lazily resolves and caches the `0x80a58000` root and root
  offset `+0x20` (`0x80a58003`) through the global package manager at
  `0x01896d50`.
- `0x002a2fc8` calls `0x002a2ee4`, package-manager vfunc `+0x188`, then
  bounds-checks and indexes the `0x80a58003` child row.
- `0x002a3980`, `0x002a6474`, `0x002a65a8`, `0x002a6818`, and `0x002a66dc`
  have the same shape for sibling rows rooted at `0x80a58000` offsets `+0x48`,
  `+0x170`, `+0x178`, `+0x188`, and `+0x190`.
- This is package-authored table data plus lazy package resolution. It is not a
  runtime table synthesized from BAP payload bytes.

Confirmed selector consumption path:

- `0x0046bae8` accepts a signed halfword selector and passes it directly to
  `0x002a2fc8`. Its callers are already passing a resolved item/card selector,
  not a BAP `0x0eb6ac38.root.3` raw kind.
- `0x0046ed4c` and `0x0046f4bc` copy three tuple bytes from an item/card object.
  They pass byte `+2` through `extsb` into `0x002a3980`.
- If `0x002a3980` returns a row, these callers read `lhz row+4`, sign-extend
  it, and pass that value into `0x002a66dc`.
- `0x0046e780` then consumes a richer tuple/body: it reads `lhz +0` and calls
  `0x002a6474`, and later uses tuple bytes `+0`, `+1`, `+8`, `+9`, `+0xa`
  when populating the card result structure.

That explains the mismatch between large BAP raw kinds and small package table
counts: by the time these helpers run, the client is no longer indexing by raw
`0x8e0e`/decoded `0x0e0e`. It is operating on an item/card object with
normalized selector bytes/halves. The remaining static target is the builder
that turns decoded inventory item state into this tuple.

Static BAP schema/token anchors:

- The `0x0eb6ac38` resource token has a static descriptor at `0x0115b2c4` and
  schema root handle `0x80801732` around `0x0115b300`.
- The sorted token-to-runtime-slot map includes
  `0x0135e658: 0x01bc2830, 0x0eb6ac38`. `0x01bc2830` is BSS and is initialized
  by generic schema registration at runtime.
- This anchors the BAP item-row schema statically, but it does not expose the
  public-name-to-compact-kind resolver.

Package scan evidence:

- Extracted `0x80a58084..0x80a58088` are `0x808034cf` metadata rows. They point
  at child rows such as `0x80a58527`/`0x80a58529`, but neither the metadata rows
  nor the children contain the public hashes, investment tags, compact raw
  kinds, or `0x80aa....` compact tags for the known controls.
- `0x80aa8de6`, `0x80ce1ca6`, and `0x809d8635` contain compact-side tags such
  as `0x80aa8e0e`/`0x80aa8e17`, but they are ordinary content rows and do not
  contain the corresponding public hashes or investment tags.
- A package-family scan over `012c/0130/0154` found no bridge row with three or
  more known weapons matching a fixed local relationship between compact kind
  and public index/hash/investment tag.
- A package-wide looser scan found many apparent relationships in UI/art rows
  such as `ps3_ui_social_003b_0.pkg`, `ps3_ui_bootflow_unpatchable_0.pkg`, and
  `ps3_arch_cabal_0059_0.pkg`. Inspection shows these are dense `u16`
  index-buffer-like payloads with `0xffff` separators and many monotonic small
  values. Treat them as false positives, not resolver tables.

Current conclusion: the runtime tables are generated statically from package
rows under `0x80a58000` and lazily resolved by package-manager helpers. The
remaining hard problem is not table generation; it is the earlier static
normalization path from BAP item row `root.3` plus surrounding item state into
the small tuple selectors consumed by the card/UI helpers.

## 2026-06-12 Static Generation Finalization

Kept RPCS3 running; verified the process was still the custom local build and
did not restart or drive it. A Ghidra batch decompile timed out, so this pass
used targeted raw PowerPC disassembly for the small helper family.

Static helper map:

- `0x002a2ee4`/`0x002a2fc8`: root `0x80a58000` offset `+0x20`
  (`0x80a58003`), cache `DAT_01ab5150+0x08`, selector count `0x1d4`, 4-byte
  slots. `0x002a2fc8` calls package-manager vfunc `+0x188` before resolving the
  selected slot as a relative pointer.
- `0x002a389c`/`0x002a3980`: root offset `+0x48` (`0x80a58008`), cache
  `DAT_01ab5150+0x20`, byte selector path, 0x20-byte entries.
- `0x002a6390`/`0x002a6474`: root offset `+0x170` (`0x80a5802e`), cache
  `DAT_01ab5150+0xac`, halfword selector path, 0x10-byte entries.
- `0x002a64c4`/`0x002a65a8`: root offset `+0x178`, cache
  `DAT_01ab5150+0xb4`, sibling selector path.
- `0x002a6734`/`0x002a6818`: root offset `+0x188` (`0x80a58030`), cache
  `DAT_01ab5150+0xb8`, byte selector sibling path.
- `0x002a65f8`/`0x002a66dc`: root offset `+0x190` (`0x80a58031`), cache
  `DAT_01ab5150+0xbc`, selector count `0x1f`, 0x18-byte entries.

This is the static table-generation answer: the apparent runtime tables are
package-authored rows under `0x80a58000`, lazily resolved and cached through the
global package manager at `0x01896d50`. They are not synthesized from BAP
payload bytes.

The `0x0eb6ac38` schema check keeps the wire side separate: handle
`0x80801732` field `root.3` is only a presence-gated signed 16-bit field at row
offset `0x28`, field tag `0x0b`. It decodes compact wire values such as
`0x8e0e`, but it does not describe the public item/name resolver.

The next static target is upstream of these table readers. `0x0046ed4c` and
`0x0046f4bc` consume an item/card tuple already containing normalized selector
bytes, while `0x00c57b98` appears to build per-character presentation state
from decoded item/account rows and package metadata before those tuples reach
the card helpers. The unresolved bridge is therefore: decoded BAP item state
and container/equipment rows -> normalized tuple fields -> static package table
selectors.

## 2026-06-12 Active Item-Kind Table Resolution

Kept RPCS3 running and did not drive, restart, or kill the emulator. Continued
with Ghidra annotations plus package extraction.

The static public-hash/name to BAP-kind resolver is now identified. Earlier
sections in this log correctly ruled out several false bridges, but the missing
table is not a `0x80aaNNNN` row. It is the active investment manager kind table:

- `0x001cdec4` constructs the `Investment Globals Interface` manager, stores
  the allocated object at `0x01897cf0`, and sets vtable `0x013e6478`.
- `0x001ced44` installs the active manager by copying `0x01897cf0` to
  `0x01897cec`, stores init args, and calls vfunc `+8`.
- Startup helper `0x002a1518` initializes active root `0x80a58001` from the
  interface/root row path. The interface row `0x80a58000` has word `+8`
  pointing at `0x80a58001`.
- Vtable slot `+0xb4` (`0x013e652c` -> OPD `0x0184ef78` -> code
  `0x001d0b68`) resolves active root `0x80a58001`, reads `root+0x144`, and
  resolves/caches tag `0x80a5f178`.
- Vtable slot `+0x1fc` (`0x013e6674` -> OPD `0x0184ecd0` -> code
  `0x001cca50`) calls the `+0xb4` accessor, bounds-checks the signed item kind,
  indexes `table + rel + 0x14 + kind*12`, reads entry `+8`, and resolves that
  package tag through the global package table at `0x01896d50`.
- Item constructor `0x00c40688` stores descriptor halfword `+0` at item object
  `+0x24`, stores descriptor qword `+8` at object `+0`, and resolves the
  descriptor halfword through the investment manager vfunc `+0x1fc`.
- Caller `0x008219cc` builds that descriptor from decoded/wrapped inventory
  data (`lhz 0x30(r23)` -> stack descriptor `+0`).

Package extraction details:

- Active root row: tag `0x80a58001`, `ps3_investment_globals_012c_5.pkg`
  entry `300:0001`, ref `0x80801750`, type `0x10`, size `0x2a8`.
- Active root row word at offset `+0x144` is `0x80a5f178`.
- Kind table row: tag `0x80a5f178`, `ps3_investment_globals_012f_5.pkg`
  entry `303:1178`, ref `0x80801933`, type `0x10`, size `0x12608`.
- The `tag_meta --extract-dir` output has a four-byte file prefix. The client
  row starts at file offset `+4`, has count `0x187e`, relative offset `0x8`,
  and entries begin at file offset `0x20`.
- Entry format is 12 bytes:

```text
u32 public_hash
u32 zero
u32 investment_item_row_tag
```

The static extraction can be reproduced locally without live emulator memory:

```sh
PACKAGES="$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/a0000001/packages" \
OUT=.d1/runlogs/item-kind-probes/pkg-extract-active-kind-table \
.d1/tiger-pkg/d1-tiger-docker.sh 80a58001 80a5f178
```

Those extracted package rows are local derived game data; keep them under `.d1`
or `/tmp`, not git.

Table samples:

- decoded index `0x0e0e` / raw `0x8e0e`: offset `0x0a8c8`, public hash
  `0x1cba8a98`, row tag `0x80a61553` (`KHVOSTOV 7G-02`).
- public hash `0x4bf4be3f`: offset `0x061dc`, decoded index `0x0825`, raw
  BAP kind `0x8825`, row tag `0x80a60f62` (`Gjallarhorn`).
- public hash `0x6873ae9c`: offset `0x05eac`, decoded index `0x07e1`, raw
  BAP kind `0x87e1`, row tag `0x80a60f1e`. This conflicts with the older
  empirical `0x8e17` Marshal-A label and needs follow-up reconciliation.

Updated `tools/item_kind_catalog.py` with `--kind-table-row` so this is
reproducible from the extracted package row:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-public-hash 0x4bf4be3f \
  --kind-table-row /tmp/d1-item-static/tag_meta/80a5f178_ref-80801933_type-10_subtype-00.bin \
  captures/ps3/traffic
```

The tool reports `compact_kind_raw=0x8825`, `decoded_index=0x0825`, and
`row_tag=0x80a60f62`.

Follow-up tool work added reverse paths and the package string-row chain to
`tools/item_kind_catalog.py`:

- `--lookup-kind-row-tag`: resolve an active `0x80a5f178` entry row tag back to
  raw BAP kind.
- `--lookup-investment-tag` with `--public-index-row`: resolve a base
  `0x80a58051` investment item tag to public hash, then through the active kind
  table to raw BAP kind.
- `--item-string-index-row` and `--item-string-row-dir`: follow
  `public_hash -> item_index -> 0x80803484 string row` and print the string
  reference pairs.
- `--lookup-string-row-tag`: inspect a known per-item string row tag directly.

Verified controls:

- Gjallarhorn public hash `0x4bf4be3f`, base investment tag `0x80a5dbf3`, and
  active kind-row tag `0x80a60f62` all resolve to raw BAP kind `0x8825`.
- The same Gjallarhorn path resolves base public-index tuple/item index `2075`,
  string-row table entry offset `0x40f8`, and per-item string row
  `0x80a5ceac`.
- Gjallarhorn string row `0x80a5ceac` contains a name reference at offset
  `0x24`: `index_word=0x008d0000`, `string_hash=0x4cf4d660`.
- Khvostov compact-kind control `0x8e0e` still resolves through the active table
  to public hash `0x1cba8a98`, active row tag `0x80a61553`, base item index
  `3159`, and string row `0x80a5d2cd`.

The Python tool now reaches string-row references, but does not yet render those
string hashes to English. The existing QuickTag helper can validate that final
layer statically when run in the Docker/Linux environment with the base package
set mounted. Running `static_item_name /packages 0x80a5ceac --depth 0` printed
localized candidates for `0x4cf4d660` including `Gjallarhorn`; running it on
Khvostov string row `0x80a5d2cd` printed localized candidates for `0x57cd8ab5`
including `Khvostov 7G-02`. The remaining work for first-class Python tooling
is to apply the row's bank/container discriminator instead of printing all
candidate strings for a reused string hash.

Ghidra comments were added and saved at `0x001cca50`, `0x001d0b68`,
`0x001ced44`, `0x001cdec4`, `0x00c40688`, and `0x008219cc` to preserve the
resolver chain in `EBOOT.elf`.
