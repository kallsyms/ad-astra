# 2026-06-24 Quest Character-Load Encoding And Kind-Table Resolution

## Goal

Understand how active character quests are represented on the wire during
character load, specifically for the quests played through in the June 16
captures, and connect it to the existing public-item-ID -> wire-ID kind-table
work.

## Inputs

- Session play capture (quests advanced live):
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl` + `LOG`.
- Later fresh login, post-playthrough state (rank 6, Moon unlocked):
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl` + `LOG`.
- Extracted base kind table:
  `.d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin`.
- Docker-backed QuickTag Linux build under `.d1/quicktag-src/target-linux-amd64`
  over a rebuilt merged package mirror `.d1/runlogs/pkg-merged-packages-hard`.

## Character-Load Quest Encoding (confirmed model)

The character-load `0x7b` push (parent type 4, context 2) encodes active
quests two ways, kept coherent by the runtime key:

1. Selected-character summary child `0xeb4b8439`
   (schema `0x80801743 -> 0x80801714`). Field `root.0.3.1` is a fixed
   320-slot sparse array; each active quest occupies a slot (278..284 in the
   post-playthrough capture). Each entry is
   `(entry.0=compact kind, entry.1=u64 runtime key, entry.2/3/4=metadata)`.
2. One runtime row child `0x0eb6ac38` (schema `0x80801732`, 155 bytes) per
   active quest, keyed by the same runtime key: `root.0`=runtime key,
   `root.3`=compact kind, with a trailing "tail selector" + counter region
   carrying step/objective state (left undecoded by the schema walk).

Quest rows vs ordinary inventory rows are separable by the tail selector:
inventory/gear rows carry the sentinel `tail16=0xfffb`; quest-step rows carry a
real tail such as `0x1b6b`.

The snapshot refs and the runtime rows are 1:1 in both captures, verified with
`tools/summarize_runtime_rows.py --context 2 --group-by-kind-tail` and
`tools/analyze_quest_state_refs.py`:

- Session start (`20260616-161919` ctx 2): exactly 2 active quest steps
  `0x975b` (tail `0x0f43`, meta 1,31,0) and `0x9773` (tail `0x1003`, meta
  1,20,0).
- Post-playthrough (`20260616-172247` ctx 2): exactly 7 active quest steps
  `0x972c`, `0x9775`, `0x97c2`, `0x9887`, `0x98ba`, `0x98c1`, `0x98f3`
  in slots 278..284.

The 2 -> 7 growth matches the LOG: the two early steps were completed and the
Titan campaign / Xander / Moon-unlock steps were picked up.

## Key Correction: Quest Steps Use The Same Investment Kind Table As Items

Destiny models quest steps as inventory items. The `root.3` compact kind is the
same field as for weapons/armor: `raw = decoded_index | 0x8000`, indexing the
active investment kind table. New work this pass:

- Base-content steps (`0x972c`/`0x9775`/`0x97c2`/`0x975b`/`0x9773`, indices
  `0x172c`..`0x17c2`) resolve cleanly through `0x80a5f178` to
  `(public_hash, 0, def_row)`, exactly like items. Examples:
  `0x972c -> public 0x353bb72c`, `0x9775 -> public 0xd8f23870`,
  `0x975b -> public 0xd9ab0d3c`, `0x9773 -> public 0x4f690a44`.
  The definition row is linear: `def_row = 0x80a6119f + index`
  (e.g. `0x972c -> 0x80a628cb`, `0x975b -> 0x80a628fa`).
- The local `0x80a5f178` extract is the complete base row, not a truncated
  dump: its header at +0x04 self-declares `0x187e` (6270) entries, the file is
  exactly 6270 12-byte entries with no trailing bytes, ending at decoded index
  `0x187d` (raw `0x987d`).
- The `0x98xx` steps (`0x9887`/`0x98b5`/`0x98ba`/`0x98c1`/`0x98f3`, indices
  `0x1887`..`0x18f3`) fall past the base table's end, so they show 0 hits in
  `0x80a5f178`. This is why prior notes called them "absent from 0x80a5f178."
  They are NOT absent from the mechanism: their `def_row = 0x80a6119f + index`
  rows exist and reference a SECOND kind table `0x80a5e1ec` (the merged/update
  investment globals), confirmed by a QuickTag depth-1 walk
  (`0x80a62a59`/`0x80a62a26` -> `0x80a5e1ec`, while `0x80a628fa`/`0x80a62912`
  -> `0x80a5f178`). `0x80a5e1ec` is a kind/perk table (reaches perk strings
  such as "Oracle Disruptor"/"Upgrade Defense"), the high-index analog of
  `0x80a5f178`.

Net: the live investment manager resolves quest-step compact kinds through a
merged base+update kind table; the local base-only `0x80a5f178` extract just
does not cover the `0x98xx` half. To resolve `0x98xx` public hashes, extract
`0x80a5e1ec` (or dump the merged table from RPCS3 memory).

`tools/resolve_quest_step_kinds.py` reproduces all of the above in one command.

## Quest-Step Names (locally resolved where reachable)

QuickTag `static_item_name` depth-0 on the `0x80803484` display rows resolves
clean quest-step names with type "Quest Step" and objective/flavor text:

- `0x80a615e1` = "Restoration" ("Complete the mission Restoration.")
- `0x80a615e4` = "The Last Array" ("Complete mission The Last Array.")
- `0x80a61604` = "The Dark Beyond" ("Complete mission The Dark Beyond.")

`find_localized_values` ground truth for the user's start-step candidates:
- "The Warmind" has NO `0x80803484` quest-step display row (only global string
  tables `0x80a5e1b5`/`0x80a5fa83`); it is a mission/destination name, not a
  tracked quest-step item.
- "The Last Array" is compact kind `0x98ba`, which is a POST-playthrough step,
  not present at session start.

Limitation: the def row references its display row by public hash (FNV), not by
a tag pointer, so QuickTag's reference scanner does not traverse
def-row <-> display-row in either direction (verified: "The Last Array" display
`0x80a615e4` reaches 8988 tags but not its own def row `0x80a62a59`). Mapping a
specific compact kind to its readable name therefore needs the def row's raw
bytes (RPCS3 memory dump of the merged table, or a working package extractor;
the QuickTag native Oodle path still aborts here) or a Bungie D1 manifest
lookup of the public hash (`InventoryItem` endpoint requires an API key).

## Start-Step Conclusion For The June 16 Session

Session start had two active base-content quest steps: `0x975b`
(public `0xd9ab0d3c`) and `0x9773` (public `0x4f690a44`). Of the user's three
candidates, "The Warmind" and "The Last Array" are ruled out (see above), so
"Restoration" is the only consistent candidate; it is a base-content
`0x97xx`-tier step matching the two observed start kinds. The LOG shows
"Nothing Left but the Fall" progressing at 16:27 and "Restoration" becoming the
tracked step at ~16:30, so at 16:19 the active step was Restoration or its
immediate predecessor in that questline. Exact `0x975b`/`0x9773` -> name still
needs one def-row/manifest resolution as described above.

## Addendum: Def-Row Byte Extraction (start steps)

Extracted the two session-start def rows with tiger-pkg `tag_meta` over the
merged mirror (image `d1-tiger-pkg-amd64`; the `d1-tiger-docker.sh` wrapper now
aborts on a same-file `cp` of the oodle dll, so run `tag_meta` directly):

- `0x80a628fa` (`0x975b`): `ref=0x80801806`, 304 bytes,
  `ps3_investment_globals_0131_5.pkg`. Public hash `0xd9ab0d3c` at body
  offset `0x30` (confirms the kind-table public hash). Embeds adjacent kind
  index `0x1755` at `0x9c`.
- `0x80a62912` (`0x9773`): `ref=0x80801806`, 144 bytes. Public hash
  `0x4f690a44` at `0x30`. Embeds adjacent kind indices `0x1774`/`0x1775` at
  `0x84`/`0x8c` (quest-chain structure).

Neither def row carries a `0x80a5xxxx`/`0x80a6xxxx` tag reference to its
`0x80803484` display row, confirming the def->display link is the public hash
(FNV), resolved through an index, not a tag pointer. So reading def-row bytes
does not by itself yield the English step name; that still needs the
public-hash -> display index for the kind space (RPCS3 merged-table memory dump,
or a Bungie D1 manifest lookup of `0xd9ab0d3c`/`0x4f690a44`).

Name-level note for the start step: in these packages "A Titan Rises" and
"Nothing Left but the Fall" are the SAME quest-name string (shared hash
`0x9b331752`, 399 hits on the same rows), so at the quest level the start step
belongs to that one quest family. "The Hope"/"I Am Awoken" have no rows;
"The Warmind" has no quest-step display row. Exact `0x975b`/`0x9773` step names
remain pending the public-hash lookup above.

## Addendum: Live Merged Kind-Table Dump (local Mac)

The merged kind table can be read live from RPCS3 memory. From `EBOOT.1.24.elf`,
`FUN_001d0b68` (the kind-table resolver) resolves active root `0x80a58001`,
reads the kind-table tag at root+0x144, resolves it through the global package
manager (`DAT_01896d50`), and caches the loaded buffer pointer at
`DAT_01a208b8` (returns `DAT_01a208b8 + 4`). Buffer layout matches the package
extract: +0x00 size, +0x04 count, +0x20 entries of 12 bytes
`(public_hash, 0, def_row)`, raw BAP kind = `index | 0x8000`. Tool:
`tools/dump_kind_table_live.py`.

`DAT_01a208b8` is 0 until the client resolves an item kind (character/inventory
UI loaded); it clears on game reload. On the local Mac (logged in) the live
table reports **count `0x199d` (6557 entries, max raw kind `0x999c`)** — the
runtime-MERGED table, which DOES cover the `0x98xx` quest steps the base-package
extract (`0x187e`) stops short of. Item anchors validate the read
(`0x8e0e`->`0x1cba8a98` Khvostov, `0x8825`->`0x4bf4be3f` Gjallarhorn). The live
merged public hashes differ from the base extract at quest indices (patches
override them); the live values are authoritative. June 16 quest steps resolved
(60/60 consensus) are recorded in
`.d1/quest-analysis/june16-quest-live-public-hashes-20260624.md`; notably
`0x98b5`->`0x311c2f0a` and `0x98ba`->`0x311c2f0e` are consecutive hashes
(consecutive "Nothing Left but the Fall" steps), and `0x98f3` (Black Garden
candidate) resolves to public hash `0x71d1aeda`. Resolving these Bungie D1
`DestinyInventoryItemDefinition` hashes to English names still needs a manifest
key or in-game displayProperties resolution.

## Addendum: Static Recreation Of The Merged Kind Table (open)

Question: recreate the runtime-merged kind table from `.pkg` files without the
live game. Findings:

- It IS the same mechanism as items: the investment kind table (class ref
  `0x80801933`, tag `0x80a5f178`), resolved from the active investment root
  +0x144, indexed by `idx = raw_kind & 0x7fff` (`raw = idx | 0x8000`); each
  12-byte entry = `(public_hash, 0, def_row)`. This is exactly the item
  ID->wire-ID table from `notes/bap-schema-bitstream.md` and
  `progress_logs/2026-06-11/2026-06-12`. Quest steps are inventory items, so the
  same table resolves them.
- BUT static extraction is stale: tiger-pkg resolves `0x80a5f178` to package
  `ps3_investment_globals_012f_5` and yields **0x187e (6270)** entries (ends at
  raw kind `0x987d`), even from the full NPUB31202 base+a0000001 merged mirror.
  The LIVE runtime table has **0x199d (6557)** entries (live header confirms the
  same class refs `0x80800184`/`0x808016bd`, larger size `0x1337c`), reaching
  `0x999c` and covering the `0x98xx` quest steps. Live and the `012f_5` extract
  AGREE on low indices (items, e.g. Khvostov `0x0e0e->0x1cba8a98`) but DIFFER on
  high indices (quests, e.g. `0x172c`: live `0x62c1fca6` vs extract
  `0x353bb72c`).
- So tiger-pkg's tag resolution (naive "highest patch" -> `012f_5`) does not
  reproduce the runtime's package-manager block/patch resolution for this row;
  `0x80a5f178` lives in `012f_5` per the package index, yet the loaded row is
  bigger, so the runtime is merging/loading blocks tiger-pkg isn't.
- Practical recreate today: dump the runtime-merged table via
  `tools/dump_kind_table_live.py` (reads `DAT_01a208b8` from a logged-in
  client) — authoritative, covers all kinds. A pure-package recreate still needs
  the D1 patch/block merge fixed (or identifying the exact package row that
  holds the `0x199d` version). Note the live state on a shared box is unstable
  if another session is cycling the game (cache clears on reload).

## Addendum 2: Static Recreation Is A Runtime Table Build (localized)

Worked the pure-package recreation. Findings (NPUB31202 merged base+a0000001):

- Items DO recreate statically (user's recollection is right): the extracted
  `0x80a5f178` (012f_5, `0x187e`/6270 entries) matches the live table at item
  indices (Khvostov `0x0e0e->0x1cba8a98`, Gjallarhorn `0x0825->0x4bf4be3f`).
- Quests do NOT: at the SAME index the package and live tables hold different
  items. Package `0x80a5f178[0x172c]` public `0x353bb72c` = "The Nightstalker's
  Trail"; live `[0x172c]` `0x62c1fca6` = "Complete a Bounty". Package `[0x175b]`
  `0xd9ab0d3c` = "Talk to Zavala"; live `0x170ac85d` = "Retrieve Your Ship".
  So the package's `0x80a5f178` is an OLDER investment layout for the quest
  region; the live game uses a different (newer) one.
- It is NOT a different package row: `--same-reference 0x80801933` finds exactly
  one kind table (`0x80a5f178`, 012f_5, `0x187e`). `0x80a5e1ec` is ref
  `0x808018c2` (a perk/stat table, `0x43b` entries), not a kind table.
  BLUS31181 is base-only. The latest `012c_5` investment root `0x80a58001`
  `+0x144` STILL points to `0x80a5f178` (and manager `0x80a58000 +0x144` =
  `0x80a5f241`, another table).
- Conclusion: the runtime LOADS `0x80a5f178` (`0x187e`) and then
  rebuilds/expands it in place to the merged `0x199d` table — item indices
  preserved, quest region overwritten and extended — and `DAT_01a208b8` caches
  that rebuilt buffer. tiger-pkg's static extraction of the tag returns the
  pre-rebuild `0x187e` row, which is why quests don't recreate statically.
- So a pure-package recreate needs RE of the runtime investment-table build:
  what source data overwrites/extends the quest region (candidates: the ~60
  table pointers in `0x80a58001`, the `0x80a5f241` manager table, or quest item
  defs) and how it indexes them. That is a real sub-project; until then the
  live dump (`tools/dump_kind_table_live.py`) is the authoritative source.

## Addendum 3: RE Of The Reindex (right packages; runtime shifts indices)

RE result for the static recreate (using `search_patterns` + `tag_meta` on the
NPUB31202 merged set):

- We ARE reading the right TTK packages. The live quest public hashes all live
  in the package kind table `0x80a5f178` (012f_5), and the package entries point
  to the CURRENT TTK def rows in family 0131 (e.g. Complete a Bounty entry =
  `(public 0x62c1fca6, 0, def 0x80a6275e)`; Retrieve Your Ship `0x170ac85d` ->
  `0x80a627bd`; The Last Array `0x311c2f0e` -> `0x80a6294a`). The def rows carry
  the public hash at +0x30; the kind-table entry middle word is always 0 (no
  embedded wire kind).
- The ONLY difference between package and runtime is the INDEX. All 10 June 16
  quests are present in the package table, at a piecewise-constant shift from
  their wire index: `0x972c..0x9887` are wire_idx = pkg_idx + 275 (0x113);
  `0x98b5..0x98f3` are wire_idx = pkg_idx + 271 (0x10f). The runtime builds the
  wire-ordered `0x199d` table from the `0x187e` package table by inserting (~287
  net) / removing entries at block boundaries; items (low idx) are unshifted.
- Implications:
  - The kind-table cache `DAT_01a208b8` is touched only by the resolver
    `FUN_001d0b68` (a package-manager lookup), so the wire-ordered buffer is what
    the package manager returns for tag `0x80a5f178` — i.e. the rebuild happens
    in package load/registration, not a separately-cached build.
  - Practical static recreate (reliable): dump the live wire-ordered table once
    (`tools/dump_kind_table_live.py`) to get wire_idx -> public_hash, then JOIN
    with the package `0x80a5f178` extract on public_hash to get
    wire_kind -> (public_hash, def_row) for everything. Names via the def row /
    Bungie manifest.
  - Pure-package-only recreate: still needs the exact insert/delete remap the
    runtime applies (the shift breakpoints). Deriving it needs either the full
    live table to diff against the package table, or RE of the package
    load/registration that produces the wire order. Not solved yet.

## Addendum 4: How The Runtime Build Works (deep RE)

Pushed the pure-package RE further. The runtime kind table is a BUILT, ranked
merge of investment item definitions, not a copy of any package row:

- There are exactly 6270 (0x187e) investment item def rows (class `0x80801806`),
  equal to the package kind table `0x80a5f178` entry count. The package kind
  table is one entry per def row, `(public, 0, def_row)`.
- The live wire table is 6557 (0x199d) entries = the def rows PLUS ~287 extra
  entries (other class, or def rows tiger-pkg's block resolution misses).
- Within a contiguous run of def rows the wire index tracks the def-row tag
  1:1 (e.g. defs `0x80a62945/4a/51` deltas +5,+7 == wire `0x18b5/ba/c1` deltas
  +5,+7), so the wire index is the def row's RANK in the build's merged list,
  same relative order as def-row tags. But it is not a clean formula: across the
  quest region the def-row rank and wire index diverge (rank 0x159a vs wire
  0x172c for Complete a Bounty; gap shrinks 402->382 up the range), i.e. the
  build SKIPS some defs and INSERTS ~287 others. So it has real
  selection/insertion logic, not a fixed offset.
- The wire data is all present in the static packages: package `0x80a5f178`
  (012f_5) entries already carry the current public hashes and point at the TTK
  def rows in family 0131 (`0x80a6275e`/`0x80a627bd`/... at +0x30). The build
  only reorders/selects; it does not invent data. So the right packages are
  being read.
- The build entry point is virtual: the resolver `FUN_001d0b68` is reached only
  via vtable slot `0x0184ef78` (no direct callers), and the kind-table class
  `0x80801933` is not a contiguous code constant (PPC split-immediate / loaded
  from the row's ref field, data-driven dispatch). So decompiling the exact
  build needs vtable archaeology from `0x0184ef78` or a live debugger trace of
  the investment-manager init that registers the `0x199d` buffer in the package
  manager (`DAT_01896d50`) under tag `0x80a5f178`.

Net: pure-package recreation is reduced to "replicate the build's def-row
selection + ranking." Concretely recreatable once the build's selection rule is
RE'd (which def classes, what filter, what order) — the per-entry data
(public_hash, def_row, name) is already statically available. The remaining
unknown is purely the index assignment, which needs the build function decompiled
(vtable `0x0184ef78`) or a one-time full live-table dump to derive the exact
ordering empirically.

## Addendum 5: GDB Trace Attempt (blocked by RPCS3 debugger behavior)

Tried to RE the runtime build live via the custom RPCS3 GDB stub
(`127.0.0.1:2345`) + the build's non-disruptive D1 tracepoints
(`Qd1TraceAdd:<addr>`, captures r3/r4 + memory + LR per hit). Resolver code
entry is `0x1d0b68`; the cache write (buffer in r4, PM entry in r3) is at
`0x1d0bf4`. Findings/obstacles on this build:

- The Ghidra MCP debugger is x86/dbgeng — useless for the PPU stub; must use
  `gdb` (`powerpc:common64`, big-endian) or the repo RSP tools
  (`rpcs3_rsp_probe.py`, `Remote` class).
- Whole-process resume requires `vCont;c` (all threads). Plain `c`/`Hc0` or a
  gdb `detach` ("D") leaves the PPU paused; the game also pauses on RSP
  disconnect, so the connection must be HELD.
- The custom build crashes (SPURS SPU segfault) if left idle at the title
  screen for minutes; drive input promptly.
- DECISIVE BLOCKER: arming any PPU tracepoint/breakpoint switches the PPU out
  of the recompiler (interpreter/stopped mode). With a tracepoint armed +
  `vCont;c`, the emulation clock does not advance at all (frozen 20s+); without
  it the clock advances. So the game cannot be driven from title to the
  character-select inventory load (where the kind table first builds) with a
  tracepoint armed. A just-in-time arm is impractical because the same freeze
  blocks the build from executing. `rpcs3ctl status` exposes state at
  `pine.emulator.status` (not `pine.status`).

So the live build capture is blocked by RPCS3-debugger limitations on this
build, not by the analysis.

## Addendum 6: Build Is A SELECTIVE Reindex (not a simple sort)

The package kind table `0x80a5f178` IS already sorted by `def_row` tag (package
idx ascending == def_row ascending), and the wire table is too. But the wire
table is not simply "all investment defs sorted by tag": comparing
consecutive June 16 quests, within a run the package-index gap equals the
wire-index gap (e.g. Complete a Bounty pkg `0x1619`->Retrieve `0x1648` gap
`0x2f` == wire `0x172c`->`0x175b` gap `0x2f`), but the OFFSET (wire - pkg)
steps `+275` then `+271` between blocks — i.e. ~4 package entries in
`[0x1774,0x17a6)` are DROPPED from the wire table, and ~287 net others are
inserted elsewhere. So the build SELECTS (includes/excludes) and merges
investment defs with non-trivial rules; the exact rule still needs the build
function (blocked GDB trace) or the full live table diff.

## Addendum 7: Wire Table Is NOT Stored In Packages (triple-confirmed)

Tested whether the runtime `0x199d` wire-ordered table exists byte-verbatim in
the `.pkg` set (it would be a packed array of 12-byte `(public,0,def)` tuples).
Three independent tiger-pkg searches over the merged TTK mirror
(`.d1/runlogs/pkg-merged-packages-hard`, 1655 pkgs):

1. `list_by_ref 80801933` -> exactly ONE kind-table row exists: `0x80a5f178`
   (012f_5), size `0x12608` (`0x187e`/6270 entries). No `0x1337c`/`0x199d` row.
2. Header signature search (`0000199d0000000880800184`, count+ref) -> not found.
3. Full 12-byte tuple search across ALL pkgs:
   `62c1fca60000000080a6275e` and `311c2f0e0000000080a6294a` each hit EXACTLY
   ONCE, both only in `0x80a5f178`, at PACKAGE-order offsets (off 67916 = idx
   0x1619 etc.), never at the wire-order index (0x172c). Def rows hold the
   public hash at +0x30 but not as a `(public,0,def)` tuple, so no false match.

Conclusion: the wire `0x199d` table is genuinely built at runtime; there is no
package resource to extract or reorder into. A pure-package static recreate is
impossible without replicating the build. Static-resolver routes: (a) RE the
build (GDB, blocked per Addendum 5) or (b) one live read of the `0x199d` table
to derive the fixed insert/drop/reindex map vs package `0x187e`, then bake that
map in (deterministic for this content version; no ongoing runtime dependency).

## Commands

```sh
python3 tools/resolve_quest_step_kinds.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --context 2 \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin

# rebuild merged package mirror (hard links; cleaned between sessions)
RP="$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR"
M=.d1/runlogs/pkg-merged-packages-hard; mkdir -p "$M"
for s in "$RP/packages" "$RP/a0000001/packages"; do for f in "$s"/*.pkg; do ln -f "$f" "$M/$(basename "$f")"; done; done

# name from a 0x80803484 display row
docker run --rm --platform linux/amd64 -v "$PWD":/repo -w /repo \
  -e LD_LIBRARY_PATH=/repo/.d1/quicktag-src/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/quicktag-src/target-linux-amd64/debug/examples/static_item_name \
  /repo/.d1/runlogs/pkg-merged-packages-hard 0x80a615e1 --depth 0
```
