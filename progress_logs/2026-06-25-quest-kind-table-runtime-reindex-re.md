# 2026-06-25 Quest Kind-Table Runtime Reindex Static RE

## Goal

Follow up `progress_logs/2026-06-24-quest-character-load-encoding.md` and
determine why quest compact-kind wire indices are slightly offset from the
package-side `0x80a5f178` `(public_hash, 0, investment_row_tag)` table.

## Inputs

- `progress_logs/2026-06-24-quest-character-load-encoding.md`
- `tools/item_kind_catalog.py`
- `tools/resolve_merged_kind_table.py`
- `notes/private-server.md`
- `notes/bap-schema-bitstream.md`
- Ghidra MCP over the loaded `EBOOT.elf`
- Package table extract:
  `.d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin`
- Boundary def-row extracts:
  `.d1/runlogs/quest-kind-reindex-boundary-20260625/`

## Package Tuple Scan Result

The known June 16 quest public hashes are in the package table. They are not in
a second kind table, and they are not absent from the Taken King packages. In
the local `0x80a5f178` extract, the known tuples are unique and appear at
package indices lower than the wire indices:

| raw kind | wire idx | public | package idx | shift | def row |
| --- | ---: | --- | ---: | ---: | --- |
| `0x972c` | `0x172c` | `0x62c1fca6` | `0x1619` | `+0x113` | `0x80a6275e` |
| `0x975b` | `0x175b` | `0x170ac85d` | `0x1648` | `+0x113` | `0x80a627bd` |
| `0x9773` | `0x1773` | `0x04c9d6f2` | `0x1660` | `+0x113` | `0x80a627e7` |
| `0x9775` | `0x1775` | `0x80bd66e5` | `0x1662` | `+0x113` | `0x80a627e9` |
| `0x97c2` | `0x17c2` | `0x96f3548a` | `0x16af` | `+0x113` | `0x80a6283f` |
| `0x9887` | `0x1887` | `0xe878a5ca` | `0x1774` | `+0x113` | `0x80a62913` |
| `0x98b5` | `0x18b5` | `0x311c2f0a` | `0x17a6` | `+0x10f` | `0x80a62945` |
| `0x98ba` | `0x18ba` | `0x311c2f0e` | `0x17ab` | `+0x10f` | `0x80a6294a` |
| `0x98c1` | `0x18c1` | `0x986ee4a3` | `0x17b2` | `+0x10f` | `0x80a62951` |
| `0x98f3` | `0x18f3` | `0x71d1aeda` | `0x17e4` | `+0x10f` | `0x80a62983` |

This changes the interpretation from "high quests require a second kind table"
to "wire/runtime order is a reindexed view of the package table."

## Boundary Rows Explain The Four-Index Shift Change

The shift changes from `+0x113` to `+0x10f` between package index `0x1774`
(`0x9887`/`A Lay of the Land`) and package index `0x17a6`
(`0x98b5`/`Restoration`). Extracting rows `0x80a62913..0x80a6294a` shows exactly
four rows in that interval with bodies smaller than `0xa0` bytes:

| package idx | def row | len | public | shape |
| ---: | --- | ---: | --- | --- |
| `0x1776` | `0x80a62915` | `0x90` | `0xbaf4e361` | alternate `0x808019e0` body |
| `0x1786` | `0x80a62925` | `0x90` | `0x4447be25` | alternate `0x808019e0` body |
| `0x1789` | `0x80a62928` | `0x90` | `0xa0933112` | alternate `0x808019e0` body |
| `0x1795` | `0x80a62934` | `0x98` | `0x247e1bf6` | alternate `0x808019e0` body |

All four have the alternate quest-support shape: `+0x1c=0x34`,
`+0x4c=0x808019e0`, link words such as `(next_idx << 16)` at `+0x84`, and no
normal quest-step fields at `+0x28/+0x2c`. Normal emitted quest-step rows in
this range have `+0x4c=0x80801916`, `+0x88=0x808018b5`, and body offsets around
`0xa0`/`0xd0`.

So the observed `0x113 -> 0x10f` drop is not random and is not a package lookup
mistake. It is exactly explained if the runtime/wire table builder skips those
four small alternate-shape rows before assigning wire indices.

Important caveat: there are larger alternate-shape rows in the same interval,
so the final predicate is probably not simply "`+0x4c == 0x808019e0`." The
best package-visible approximation from this boundary is "definition rows with
insufficient body/field layout for active quest-step inventory entries are not
emitted into the wire-ordered table."

## Ghidra Static Findings

The old addresses in earlier notes should be treated carefully in the current
Ghidra import. `0x001d0b68` is not a clean standalone decompile here; the
instruction window is part of a manager/object initialization path and Ghidra
has bad boundaries around several shared-prologue thunk calls.

Useful static points:

- `FUN_001d057c` resolves package tags through `DAT_0175c1f0`: family index,
  row-base, row stride, row header mask, then another tag at row `+0xc8`. This
  is generic package-row indirection, not a hardcoded quest table.
- `FUN_001ce4a4` is an investment runtime-list builder. It resolves rows
  through `DAT_0175c1f0`, checks fields including `row+0x3c` and `row+0x42`,
  and emits a filtered 16-byte runtime list. This is not the 12-byte
  `(public,0,def)` kind table, but it proves the investment subsystem builds
  runtime views from package rows using row predicates.
- `FUN_000e5860` is generic package loading for `packages/%s.pkg`; it does
  package header/version/block work, not investment-specific kind mapping.
- `FUN_000f4544` is generic schema registration. The `"investment"` string
  anchor calls `FUN_000f4544("investment", &DAT_01a1dad8, 0x569)`.
- The `"Investment Globals Client Interface"` path around `0x00287434` is
  manager/interface registration and allocation; it did not expose the kind
  reindex loop in this pass.
- Focused instruction scans for tuple-shaped stores of `row+0x30` into a
  12-byte `(hash,zero,tag)` destination produced only incidental record-copy
  sites, not a convincing builder.

Static conclusion: the in-memory table is not a second static package row and
not a direct raw view of `0x80a5f178`. It is a runtime-built, wire-ordered view
over the package table and definition rows. The package-side evidence pins at
least one concrete filter boundary; the exact function that emits the final
`0x199d` table was not conclusively identified in Ghidra during this pass.

## Local Live-Dump Caveat

`tools/resolve_merged_kind_table.py validate --table
.d1/quest-analysis/kind_table_live_merged_20260624.bin` reports header count
`0x199d` and validates item anchors, but the quest region is zero locally
(`quest_slot_0x172c=0`, `nonzero=4092`; `PASS=2 FAIL=10`). Treat that file as a
partial dump, not as complete proof of quest-region live mappings. The package
tuple scan above is the reproducible static evidence for the quest public
hashes and reindex offsets.

## Current Model

- Compact quest kinds use the same investment kind mechanism as items:
  `raw = decoded_index | 0x8000`.
- Package table `0x80a5f178` contains the known quest `(public, 0, def)` tuples.
- The wire/runtime decoded index is not always the package tuple index.
- The runtime builder/reindexer inserts earlier rows and skips at least some
  alternate/support definition rows before assigning wire indices.
- The `+0x113 -> +0x10f` shift transition is explained by four skipped
  small alternate-shape rows between package indices `0x1774` and `0x17a6`.

## Addendum: Full Live Table Dump Via RSP

The PINE word-by-word full dump path is unsafe for this table on the local
RPCS3 build: it opened enough IPC requests that RPCS3 hit PINE timeouts and
then SPU/atomic failures. I added `tools/dump_kind_table_rsp.py`, which attaches
to RPCS3's GDB/RSP stub after the inventory UI has loaded, reads
`DAT_01a208b8`, and dumps the table with normal `mADDR,LEN` memory packets. It
does not set breakpoints or continue the target.

Run used:

```sh
python3 tools/rpcs3ctl.py start \
  --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" \
  --wait-pine 15

uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_inventory_tab.yml \
  --output-dir .d1/runlogs/quest-kind-live-table-20260625/flow-select-titan-inventory-rspdump

python3 tools/dump_kind_table_rsp.py \
  --out .d1/runlogs/quest-kind-live-table-20260625/kind_table_live_after_inventory_rsp.bin \
  --lookup 0x972c 0x975b 0x9773 0x9775 0x97c2 0x9887 0x98b5 0x98ba 0x98c1 0x98f3
```

The new dump is complete:

- path:
  `.d1/runlogs/quest-kind-live-table-20260625/kind_table_live_after_inventory_rsp.bin`
- sha256:
  `e1de9b27f654a87ba2b7b74384d375f1b73f2dcd5aefef61d0cc877c777ea415`
- header: size `0x1337c`, count `0x199d`
- `tools/resolve_merged_kind_table.py validate --table ...`:
  `PASS=12 FAIL=0`

Quest lookups from the live dump:

| raw kind | public | live third word |
| --- | --- | --- |
| `0x972c` | `0x62c1fca6` | `0x80a62e14` |
| `0x975b` | `0x170ac85d` | `0x80a62e43` |
| `0x9773` | `0x04c9d6f2` | `0x80a62e5b` |
| `0x9775` | `0x80bd66e5` | `0x80a62e5d` |
| `0x97c2` | `0x96f3548a` | `0x80a62eaa` |
| `0x9887` | `0xe878a5ca` | `0x80a62f6f` |
| `0x98b5` | `0x311c2f0a` | `0x80a62f9d` |
| `0x98ba` | `0x311c2f0e` | `0x80a62fa2` |
| `0x98c1` | `0x986ee4a3` | `0x80a62fa9` |
| `0x98f3` | `0x71d1aeda` | `0x80a62fdb` |

Important correction: the live third word is a runtime package-manager handle,
not a tag that can be resolved naively with static `tag_meta`. For example,
the package tuple hit for `0x62c1fca6` is `(0x62c1fca6, 0, 0x80a6275e)` at
package index `0x1619`, while the live wire entry is
`(0x62c1fca6, 0, 0x80a62e14)` at live index `0x172c`; static `tag_meta` cannot
extract `0x80a62e14`. Likewise, resolving low-item live handles such as
`0x80a61be2` through static packages finds unrelated row bytes. So the runtime
package manager is not just copying `0x80a5f178`; it is producing a merged
resource with runtime-rebased handles.

## Addendum: Exact Live-vs-Package Diff

Diffing the complete live table against the package `0x80a5f178` table by
public hash gives:

- live entries: `0x199d` / 6557
- package entries: `0x187e` / 6270
- matched publics: 6261
- live-only publics: 296
- package-only dropped publics: 9
- net delta: `296 - 9 = 287`, exactly the count delta.

Live-only insertion ranges:

| live idx range | count | notes |
| --- | ---: | --- |
| `0x1267..0x1267` | 1 | handle `0x80a628b7`, `ps3_investment_globals_0131_5`, ref `0x80801806` |
| `0x151a..0x1626` | 269 | handles are not one contiguous monotonic run in live order, but all are in `0x80a62bfd..0x80a62d0e`; source rows are `ps3_investment_globals_0131_5` refs `0x80801963` (186 live rows), `0x80801806` (1), `0x8080171c` (43), and `0x808008be` (39) |
| `0x1721..0x172a` | 10 | runtime-generated handles `0x80a62e09..0x80a62e12`; these are `pkg_id=0x0131` entry indices beyond the static package entry table and do not resolve through current `tag_meta` |
| `0x198d..0x199c` | 16 | runtime-generated handles `0x80a631d4..0x80a631e3`; likewise beyond the static package entry table |

Package-only dropped ranges:

| package idx range | count | package defs/publics |
| --- | ---: | --- |
| `0x153a..0x153e` | 5 | `0x80a62677..0x80a6267a`, `0x80a6267d`; all ref `0x80801806`, size `0x130`, public at `+0x30` |
| `0x1795..0x1798` | 4 | `0x80a62934..0x80a62937`; all ref `0x80801806`, sizes `0x98`, `0xf8`, `0xf8`, `0x130` |

Public-hash shift runs:

| live idx range | matching package shift |
| --- | ---: |
| `0x0000..0x1266` | `+0` |
| `0x1268..0x1519` | `+1` |
| `0x1627..0x1647` | `+270` / `0x10e` |
| `0x1648..0x1720` | `+265` / `0x109` |
| `0x172b..0x18a7` | `+275` / `0x113` |
| `0x18a8..0x198c` | `+271` / `0x10f` |

This exactly reconciles the earlier quest offset observations:

- the `0x972c..0x9887` quest anchors sit in the `+0x113` run;
- the `0x98b5..0x98f3` anchors sit after the `0x1795..0x1798` package-only
  dropped band, so their shift is `+0x10f`;
- the shift is not due to reading a wrong package or wrong hash tuple.

Current construction model after the full dump:

1. Static `0x80a5f178` is the base package table, but not the final runtime
   resource.
2. At load/resolve time, the package manager returns a merged `0x80a5f178`
   resource with `0x199d` entries.
3. That merged resource preserves most public-hash order from the package table,
   inserts four blocks of additional entries, drops two small package blocks,
   and rewrites entry word 2 to runtime package-manager handles. Some handles
   are normal static `0x0131` package entries; others are runtime-generated
   package-manager entries beyond the static `0x0131` entry count.
4. Therefore the wire ID is the index in the runtime-merged resource, not the
   index in the statically extracted package row.

## Addendum: Insertion Source Mapping

The earlier note that the `0x151a..0x1626` insertion block had handles
`0x80a62c0b..0x80a62d0e` was incomplete. The block is contiguous by live table
index and live-only public hash, but the third-word handles are reordered in
live order:

| live idx range | count | handle range | source ref |
| --- | ---: | --- | --- |
| `0x151a..0x15cb` | 178 | `0x80a62c0b..0x80a62cb8` in live-spliced order | `0x80801963` |
| `0x15cc..0x15cc` | 1 | `0x80a62cb9` | `0x80801806` |
| `0x15cd..0x15cf` | 3 | `0x80a62cba..0x80a62cbc` | `0x80801963` |
| `0x15d0..0x15fa` | 43 | `0x80a62cbd..0x80a62ce7` | `0x8080171c` |
| `0x15fb..0x1601` | 7 | `0x80a62ce8..0x80a62cee` | `0x808008be` |
| `0x1602..0x1605` | 4 | `0x80a62c51..0x80a62c54` | `0x80801963` |
| `0x1606..0x1613` | 14 | `0x80a62cef..0x80a62cfc` | `0x808008be` |
| `0x1614..0x1614` | 1 | `0x80a62c62` | `0x80801963` |
| `0x1615..0x1626` | 18 | `0x80a62cfd..0x80a62d0e` | `0x808008be` |

Grouping those same handles by static package order gives the cleaner source
runs:

| handle range | count | source |
| --- | ---: | --- |
| `0x80a628b7` | 1 | `ps3_investment_globals_0131_5`, ref `0x80801806` |
| `0x80a62bfd..0x80a62cb8` | 188 | `ps3_investment_globals_0131_5`, ref `0x80801963` |
| `0x80a62cb9` | 1 | `ps3_investment_globals_0131_5`, ref `0x80801806` |
| `0x80a62cba..0x80a62cbc` | 3 | `ps3_investment_globals_0131_5`, ref `0x80801963` |
| `0x80a62cbd..0x80a62ce7` | 43 | `ps3_investment_globals_0131_5`, ref `0x8080171c` |
| `0x80a62ce8..0x80a62d0e` | 39 | `ps3_investment_globals_0131_5`, ref `0x808008be` |

The five `0x80801963` handles `0x80a62c04` and `0x80a62c06..0x80a62c09`
are present in the live table before the live-only block (`0x150a..0x150e`) and
match existing package public hashes at shift `+1`; they are not new
live-only publics. This proves the builder is filtering/reordering source rows,
not just appending one contiguous tag range.

`ps3_investment_globals_0131_5` has static entries only through
`0x80a62df4` (`entry_index=0x0df4`). Handles such as `0x80a62e14`
for quest raw kind `0x972c`, `0x80a62f9d` for `0x98b5`, and
`0x80a631d4..0x80a631e3` are still syntactically `pkg_id=0x0131` handles, but
they are beyond that static package entry table. Static `tag_meta` therefore
cannot resolve them because they are runtime-created package-manager entries.
This explains why known quest public hashes have valid package tuples but live
third words that look "missing" in package scans.

## Addendum: Static Consumer Path Is Pinned

Ghidra's decompiler did not define the old `0x001d0b68` address as a clean
function in this import, but PPC disassembly confirms it is the manager
accessor for this table:

- `0x001d0b68` calls the manager root vfunc, uses cache base `0x01a2081c`,
  reads/writes cache slot `+0x9c` (`DAT_01a208b8`), reads the active root
  field at `root+0x144`, resolves that tag through `DAT_01896d50`, stores the
  resolved body pointer in the cache, and returns `cached_pointer + 4`.
- The extracted active root `0x80a58001/ref=0x80801750` from
  `ps3_investment_globals_012c_5.pkg` has `+0x144 = 0x80a5f178`, so the
  package-side root selector is the expected kind-table tag.
- `0x001cca50` is the compact-kind resolver. It calls vfunc `+0xb4` (the
  accessor above), treats the returned pointer as `count` at `+0` and relative
  entry offset at `+4`, bounds-checks the signed compact kind, computes
  `entry = returned + rel + kind * 12 + 0x14`, reads `entry+8`, and resolves
  that package-manager handle through the global package table.

So the quest offset is not introduced by BAP decoding or by a later
quest-specific resolver. The wire ID is used directly as the index into the
already-materialized runtime resource returned for active root `+0x144`.

The lower static site is generic package materialization. In `FUN_000e9c3c`,
the package/resource loader relocates tag bodies into runtime memory and then
updates the corresponding `DAT_0175c1f0` tag-table entry's `+8` backpointer /
body offset. That is the layer where the body returned for `0x80a5f178` becomes
the live `0x199d` merged resource instead of the raw `0x187e` package extract.
The final source/overlay subroutine that decides the four insertions and two
drops is still not isolated to one function; RSP tracepoints, breakpoints, and
even non-stopping `Qd1MemTraceAdd` freeze or crash this RPCS3 build before the
relevant package-materialization path can be backtraced. But the static
consumer path, root tag, and package-manager materialization boundary are now
pinned, and the full table dump gives the deterministic insert/drop map for
this content version.

## Addendum: Resolver Tool Update

Updated `tools/resolve_quest_step_kinds.py` to remove the old two-kind-table
assumption and resolve quest compact kinds against the complete runtime
`0x80a5f178` dump. Verification command:

```sh
python3 tools/resolve_quest_step_kinds.py \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --context 2 \
  --kind-table-row .d1/runlogs/quest-kind-live-table-20260625/kind_table_live_after_inventory_rsp.bin
```

It resolves all seven post-playthrough quest rows through the runtime table:
`0x972c -> (0x62c1fca6, 0x80a62e14)`,
`0x9775 -> (0x80bd66e5, 0x80a62e5d)`,
`0x97c2 -> (0x96f3548a, 0x80a62eaa)`,
`0x9887 -> (0xe878a5ca, 0x80a62f6f)`,
`0x98ba -> (0x311c2f0e, 0x80a62fa2)`,
`0x98c1 -> (0x986ee4a3, 0x80a62fa9)`, and
`0x98f3 -> (0x71d1aeda, 0x80a62fdb)`.

## Addendum: Lower Patch Variants Explain The "Missing" Live Handles

The earlier "runtime-created package-manager entries" wording was too strong.
The miss came from tooling scope, not from synthetic handles. `tiger-pkg`
`PackageManager::new` filters to one latest package path per package id before
building `tag32_entries_by_pkg`, so pkg `0x0131` becomes
`ps3_investment_globals_0131_5.pkg`. That latest file has only `0x0df5`
entries. Live table handles such as `0x80a62e14` (`pkg=0x0131`,
`entry=0x0e14`) therefore look absent to `tag_meta`, but lower patch variants
for the same package id still contain those entry indices.

Added `tools/inspect_d1_patch_tag_variants.py`, a metadata-only D1 legacy
package header/entry-table inspector. It checks all patch variants for a tag
handle without decompressing the row body:

```sh
python3 tools/inspect_d1_patch_tag_variants.py \
  .d1/runlogs/pkg-merged-packages-hard \
  0x80a62e09 0x80a62e14 0x80a62f9d 0x80a631d4 0x80a631e3
```

Key results:

- `0x80a62e09`, `0x80a62e14`, and `0x80a62f9d` are missing from
  `_0131_1` and `_0131_5`, but resolve in `_0131_2`, `_0131_3`, and
  `_0131_4` with ref `0x80801806`.
- `0x80a631d4` and `0x80a631e3` are missing from `_0131_1` and `_0131_5`,
  but resolve in `_0131_2`, `_0131_3`, and `_0131_4`. `_0131_2` reports ref
  `0x80801963`; `_0131_3`/`_0131_4` report ref `0x80801806` for these
  endpoint samples.
- Range-level classification of all live-only insertion handles:
  - live `0x1267..0x1267`: present in `_0131_2/_3/_4/_5`, missing in `_1`,
    ref `0x80801806` in each present variant.
  - live `0x151a..0x1626`: present in `_0131_2/_3/_4/_5`, missing in `_1`.
    `_5` gives the previously recorded mixed refs (`0x80801963`,
    `0x80801806`, `0x8080171c`, `0x808008be`); `_2/_3/_4` report
    `0x80801806` for these same entry indices.
  - live `0x1721..0x172a`: present in `_0131_2/_3/_4`, missing in `_1/_5`,
    ref `0x80801806`.
  - live `0x198d..0x199c`: present in `_0131_2/_3/_4`, missing in `_1/_5`.
    `_2` reports ref `0x80801963`; `_3/_4` report ref `0x80801806`.

This updates the construction model:

1. The static consumer path remains unchanged: `0x001d0b68` returns the
   materialized body for active root `+0x144 = 0x80a5f178`, and `0x001cca50`
   indexes that body directly by decoded compact kind.
2. The raw `0x80a5f178` package extract from `012f_5` is still only the
   `0x187e` package-order body. The loaded body at `DAT_01a208b8` is the
   `0x199d` runtime wire-order table with insertions and drops.
3. Live third-word handles are package-manager handles in the normal
   `0x80aNNNN` namespace. Some of them point into lower patch variants for the
   same package id, so latest-only static lookup is not an absence proof.

Ghidra MCP rechecked the generic materialization boundary in `FUN_000e9c3c`.
The relevant assembly around `0x000ea52c..0x000ea538` calls `FUN_000db088`,
computes the relocated body delta, and stores it at `tag_table_entry+0x8`.
That remains the client-side boundary where the loaded `0x80a5f178` body
becomes the runtime table seen by the investment resolver.

Checked `0x80a5f178` itself across `ps3_investment_globals_012f_*` variants:

```sh
python3 tools/inspect_d1_patch_tag_variants.py \
  .d1/runlogs/pkg-merged-packages-hard \
  0x80a5f178
```

Results:

- `_012f_5`: `ref=0x80801933 type=0x10 subtype=0x00 size=0x12608`, the raw
  `0x187e` kind-table body that tiger-pkg extracts.
- `_012f_2`, `_012f_3`, `_012f_4`: same entry index, but
  `ref=0xffffffff type=0x01 subtype=0x01 size=0x4000`.
- Extracting those type-1 chunks by making each variant the latest package in a
  temporary package directory produced identical payloads with SHA256
  `03cee4fda3efc39f38b39a8f22e9a5046993a7b565231784cf9085b136edd286`.
  The payload is not a direct table segment: it has no `0x199d` header, no
  live quest anchor bytes, and no `0x80a62e14` handle bytes.

So the strongest current model is package-manager patch materialization:
`0x80a5f178` starts from the latest ordinary `012f_5` table body, then type-1
patch material from lower `012f` variants (and ordinary/lower `0131` entry
metadata for third-word handles) is applied before the investment resolver
indexes the table. The exact type-1 patch opcode format is still undecoded in
the local tooling, but the client-side consumer/materialization boundary and
the final live insert/drop map are pinned.

## Addendum: Exact Static Source Row Found

The type-1 patch-material interpretation above is superseded. The live
`DAT_01a208b8` table is not a runtime expansion of `0x80a5f178`; it is
byte-identical to a different package kind-table row:

- tag: `0x80a5f241`
- package variant: `ps3_investment_globals_012f_4.pkg`
- ref/class: `0x80801933`
- size: `0x1337c`
- count: `0x199d`
- sha256:
  `e1de9b27f654a87ba2b7b74384d375f1b73f2dcd5aefef61d0cc877c777ea415`

Extraction command used a temporary package directory containing
`ps3_investment_globals_012f_2.pkg`, `_3.pkg`, and `_4.pkg`, with stale
tiger-pkg lookup caches removed:

```sh
python3 tools/inspect_d1_patch_tag_variants.py \
  .d1/runlogs/pkg-merged-packages-hard \
  0x80a5f241
```

`inspect_d1_patch_tag_variants.py` shows:

- `_012f_2`: `0x80a5f241/ref=0x80801933`, size `0x13304`, count `0x1993`.
- `_012f_3` and `_012f_4`: `0x80a5f241/ref=0x80801933`, size `0x1337c`,
  count `0x199d`.
- `_012f_5`: same entry index is a different `0x80803484` row, so latest-only
  package lookup is actively misleading here.

The exact byte comparison:

```text
0x80a5f241 _012f_4 sha256 = e1de9b27f654a87ba2b7b74384d375f1b73f2dcd5aefef61d0cc877c777ea415
live DAT_01a208b8 sha256  = e1de9b27f654a87ba2b7b74384d375f1b73f2dcd5aefef61d0cc877c777ea415
byte_equal = True
```

The root selector is also corrected:

- `0x80a58000/ref=0x8106014c` has `+0x144 = 0x80a5f241`.
- `0x80a58001/ref=0x80801750` has `+0x144 = 0x80a5f178`.

The compact-kind resolver path is therefore the manager root
`0x80a58000 -> +0x144 -> 0x80a5f241`, then index
`decoded_kind = raw_kind & 0x7fff`. The older `0x80a5f178` row is a stale
`0x187e` table from `ps3_investment_globals_012f_5`; comparing quests against
that stale row creates the apparent offset. No quest-specific reindex is
needed once `0x80a5f241` is used.

The separate live third-word handle issue remains a package-entry-table merge
issue: handles such as `0x80a62e14` are real `pkg=0x0131` entries that resolve
in lower patch variants (`_0131_2/_3/_4`) even though latest `_0131_5` is too
short. Use patch-variant inspection before treating those handles as absent.
