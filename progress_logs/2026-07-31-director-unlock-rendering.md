# 2026-07-31 Director Unlock And Rendering Analysis

## Goal

Trace the Destiny 1.24 client code that decides which Director destinations
and child activities are rendered, then use the active package tables to test
the missing Dreadnaught and Crucible controls in RPCS3.

## Static Tables

The byte-level reconstruction procedure, relative-pointer rules, record
layouts, and postfix opcode table are preserved in
`notes/director-unlock-tables.md`.

The active 1.24 package rows used in this investigation are:

- `0x80a5f249`, `ps3_investment_globals_012f_4`: `1628` selected-character
  source-slot to runtime-unlock mappings.
- `0x80a5f24b`, `ps3_investment_globals_012f_4`: `121` runtime-value mappings.
- `0x80a60d9f`, `ps3_investment_globals_0130_4`: `0x152` Activity-node rows.
- `0x80a5f219`, `ps3_investment_globals_012f_4`: active Director child-group /
  compound-expression table handle.

The extracted child-group row remains local exploratory evidence at
`.d1/runlogs/director-unlock-package-scan-20260731/active-compound-table/80a5f219_ref-808033f3_type-10_subtype-00.bin`.
It was extracted with the repo's existing package tooling and local
`oo2core_3_win64.dll`; it is intentionally not promoted as a durable capture.

The selected-character wire schema reserves `2048` three-bit source slots.
The active flag map consumes slots `0..1627`; capture differences continue
past the previously assumed `0..667` prefix and reach at least slot `1501`.

## Ghidra Call Path

The `EBOOT.1.24.elf` Ghidra project now has the following continuation
functions named and annotated:

| Address | Name | Role |
| --- | --- | --- |
| `0x007a3fbc` | `RefreshDirectorMapModel` | Rebuilds the top-level Director model from the player's live Activity-node short-ID list. |
| `0x0035a148` | `GetDirectorNodeShortIdListCont` | Retrieves the live top-level short-ID list from the player-state object. |
| `0x00798f34` | `InitializeDirectorNodeModelCont` | Resolves one static node, evaluates requirements, builds visible children, and marks empty/hidden models. |
| `0x00c3d61c` | `CheckDirectorNodeSimpleRequirementsCont` | Applies the node's direct simple requirement rows. |
| `0x00887550` | `BuildVisibleActivityNodeChildren` | Enumerates children and retains those whose compound expressions pass. |
| `0x002a33e8` | `GetActivityNodeChildGroupTable` | Resolves the active child-group table. |
| `0x00c5cfd8` | `CheckUnlockExpressionCont` | Checks a compound unlock expression. |
| `0x00c5cbd4` | `EvaluateUnlockExpressionCont` | Evaluates the postfix expression bytecode. |
| `0x00c5be74` | `CheckRuntimeUnlockFlagCont` | Reads a runtime unlock flag from merged progression state. |
| `0x00c5b9d0` | `BuildMergedUnlockRuntimeState` | Builds the merged runtime state used by unlock checks. |
| `0x00c5b068` | `ApplyUnlockSourceToMergedState` | Applies one source into that merged state. |
| `0x001cbaf8` | `LookupActivityNodeDefinitionCont` | Resolves an Activity-node definition. |

`RefreshDirectorMapModel` gets the live list through player state rooted at
`FUN_0034b9e0(0)` and its field at object offset `0x530`. It allocates a
`0x248`-byte model for each short ID and drops models carrying bit `0x8000`.
The per-node initializer can set that bit after the node has no surviving
children. Thus a static destination row and a passing direct flag do not by
themselves guarantee that the destination is present on the map.

The compound evaluator is postfix bytecode. Observed opcode classes include
runtime flag (`1`), runtime value (`10`), constant (`11`), boolean NOT/OR/AND/
NOR/NAND (`2..5,7`), equality/inequality (`6,8,9`), comparisons (`12..15`),
arithmetic (`16..20`), and negation (`21`). Exact expressions for the missing
top-level nodes are not yet safely assigned to source slots.

## Dreadnaught And Crucible Joins

Activity node `0x0110`, public hash `0xbe2a2b4d`, is `The Dreadnaught`. Its
direct simple requirement runtime ID `0x0ecf` maps to selected-character source
slot `879`. Other decoded Taken King campaign nodes use slots `871..880`, with
Regicide using `469` and `470`. King's Fall normal uses `882..889`; hard mode
uses `891..898`.

Crucible Activity nodes `0x005f..0x007c` share destination hash `2777041980`
and have no direct simple requirement rows. Their absence therefore cannot be
fixed by finding one analogous campaign flag in `0x80a5f249`; their top-level
list membership and/or compound child expressions must be satisfied.

## Live RPCS3 Results

Two new projection modes were added on the known Tower selected-character
fixture:

- `reef_tower_selected_entry_879_dreadnaught` changes only slot `879` to `7`.
- `reef_tower_selected_taken_king_campaign_entries_7` changes
  `469,470,871..880` to `7`.

Both were accepted by the client in clean custom-build RPCS3 sessions. Both
Directors remained Earth+Tower; neither Dreadnaught nor Crucible appeared.
Durable screenshots:

- `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-879-dreadnaught-negative.png`
- `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-ttk-simple-requirements-negative.png`

The broader `reef_tower_selected_all_2048_entries_7` diagnostic caused the
intro cinematic to replay and then ended with Urchin. It is unsafe and
inconclusive for Director visibility, not an all-unlocked preset:

- `captures/rpcs3/destinations/20260731-reef-unlock/tower-all-2048-entries-7-activity-rejected-urchin.png`

## Debugger Safety Finding

An RSP-backed runtime read paused the guest. The probe's
`--resume-target-on-exit` path did not reliably restore execution, and a later
restart exposed RPCS3's abnormal-termination dialog while stale PINE state
still reported `running`. The emulator was stopped and restarted from scratch;
the final two negative tests were performed without RSP access. Prefer PINE
`read32` for non-invasive address checks, and stop/restart RPCS3 after any RSP
Director probe before trusting another run.

## Current Model

The client-rendered Director is the intersection of three controls:

1. a live top-level Activity-node short-ID list;
2. direct simple requirements evaluated against merged progression state; and
3. per-child postfix compound expressions.

This preserves the proven simple packed gates for Venus/Reef (`57`) and Mars
(`65`) but rules out a universal one-flag model. The next useful experiment is
to identify the source of the live top-level list or decode the compound rows
for node `0x0110` and the Crucible group, then project only those exact inputs.

## Verification

The implementation added exact projection tests for slot `879` and the Taken
King simple-gate set. The focused test command passed during development:

```sh
go test ./v2/internal/bap ./v2/internal/debugapi
```

The Ghidra database was saved after the function names and plate comments were
added.

## 2026-07-31 Addendum: Mars Path And Five-Entry Wire-Anchor Correction

A non-invasive PINE A/B disproved the earlier interpretation of the
count-plus-six-short-ID character-state array. In both a clean Tower baseline
and a fresh `reef_tower_selected_entry_65` run:

- `DAT_01abca14` resolved to `0x30650150`;
- selected character index was `0` and character state was `6`;
- the object `+0x530` presence byte was zero;
- the array at object `+0x638` had count zero and all six shorts were zero.

The baseline Director visibly rendered Earth and Tower. The projected run
visibly rendered Earth, Tower, and Mars. The six-short array is therefore not
the authoritative top-level destination list. It may still carry optional
objective/marker state, but its exact semantics remain unresolved. Ghidra
function `0x0035a148` was renamed from
`GetDirectorNodeShortIdListCont` to `GetCharacterStateSixShortIdListCont`, and
its comment plus `RefreshDirectorMapModel`'s comment were corrected.

The Mars mystery came from a raw-wire indexing error. The historical packed
sequence anchor at long-body bit `0x1c0e0` begins at static source slot `5`,
not slot `0`. The true source-slot-zero bit is `0x1c0d1`, 15 bits earlier.
Thus historical diagnostic entry `N` maps to active source-table slot `N+5`.

For Mars:

```text
historical diagnostic entry 65
physical bit 0x1c1a3
active source slot 70
public flag hash 0xc08af40b
runtime unlock ID 0x00b9
```

`ApplyUnlockSourceToMergedState` case 3 walks the active source mapping table,
reads decoded selected-character status bytes, and writes them by runtime ID.
The parsed active compound-expression set contains runtime flag `0x00b9` once,
at expression index `116`; it is conjoined with runtime flag `0x01b3` and two
checks of runtime value `0x037a`. The public Meridian Bay/Mars Director-book
expression independently uses public flag `0xc08af40b`. The existing one-bit
live A/B therefore follows the normal source-map/runtime-expression path; the
previous search for runtime `0x00af` had joined diagnostic entry `65` to the
wrong table record.

The same correction maps historical diagnostic entry `57` to source slot `62`
(`0x8e61ff49`, runtime `0x00aa`), matching the Venus/Reef exposure bit.

Reading 2048 statuses from the corrected source-slot-zero bit yields only
`3`, `5`, and `7`, ends with eight `3` values in all three checked long-layout
snapshots, and is followed by `4,0,0,0,0`. The old all-2048 mode therefore
changed actual source slots `5..2047` and five following fields while leaving
slots `0..4` intact. Its intro-cinematic/Urchin outcome is explained as an
out-of-bounds projection and is invalid, not an inconclusive all-unlocked test.

This also withdraws the earlier Dreadnaught isolated-slot negative as a test of
the decoded requirement. `reef_tower_selected_entry_879_dreadnaught` changed
static source slot `884`; a correct probe for the Dreadnaught node's source
slot `879` must change historical diagnostic entry `874`. The prior screenshot
remains valid evidence for what that old mode did, but not for source slot
`879`.

## 2026-07-31 Addendum: Corrected Dreadnaught Source-Slot-879 Retry

The Dreadnaught projection was corrected to use the true source-slot-zero
anchor. Mode `reef_tower_selected_entry_879_dreadnaught` now sets actual source
slot `879` to `7` through historical diagnostic entry `874`:

```text
true source-slot-zero bit: 0x1c0d1
source slot:               879
physical start bit:        0x1cb1e
legacy diagnostic entry:   874
projected value:           7
```

Unit coverage checks both equal address forms and requires the projected
selected-character body to differ from the Tower fixture only at that slot.
The broader Taken King campaign mode was corrected to use source-slot
numbering as well, but it was not live-retested in this addendum.

A fresh v2 server used `tower-solo-gold`, persisted only the corrected
Dreadnaught mode, and sent the selected-character init as BAP `0x007b`
context `2`, payload length `23905`. RPCS3 used the custom
`0.0.41-19545` build and
`EBOOT.1.24.signon8443.signedmanifest.elf`. The first attempt with
`EBOOT.d1serverbase.elf` reached only the STUN path and displayed “Destiny
servers are not available”; it is a setup failure and contributes no unlock
evidence.

The corrected run reached orbit and opened the Director normally. The map
contained only Earth and Tower: no Dreadnaught node and no destination-reveal
card. Durable evidence:

- `captures/rpcs3/destinations/20260731-reef-unlock/corrected-source-slot-879-dreadnaught-negative.png`
- SHA-256 `8196ade3c89fa9dffbe5fc97a68f8b69edf4a675b43629223a503de31b8f9481`

This restores the isolated-slot negative at the corrected semantic address:
actual source slot `879` is insufficient by itself. It does not show that the
simple requirement is irrelevant; `InitializeDirectorNodeModelCont` can still
reject the node when its child compound expressions produce no visible
children, and another path may still omit it from the live node set. The next
probe should target those additional inputs rather than shifting the direct
simple-requirement slot again.

## 2026-07-31 Addendum: Evidence-Qualified Slot Catalog

The complete active Director expression/node pass was converted into a
reproducible catalog rather than leaving only a few hand-labelled destination
slots. `tools/generate_director_unlock_slot_catalog.py` now validates and
parses:

- all 144 expressions in active row `0x80a5f219`;
- the two inline expressions in the 22 active `0x80801e7b` Director group-ref
  rows;
- 128 simple-requirement records reached from all 338 nodes in active row
  `0x80a60d9f`; and
- flag-named consumers in the local Bungie world manifest, excluding the bare
  `DestinyUnlockFlagDefinition` rows because those contain no semantic names.

Runtime flag operands are joined through the active selected-character source
map in `0x80a5f249`. Public node hashes are labelled through both
`DestinyActivityBundleDefinition`/Director books and
`DestinyActivityDefinition`; this corrected several initially unnamed hashes,
including The Coming War, Lost to Light, Vault of Glass, and Crota's End.

The generated result labels 339 of the 1,628 selected-character source slots
with 655 structured usage records. It also preserves 94 runtime IDs referenced
by active Director expressions but absent from the selected-character mapping;
those likely come from another merged progression source and are listed in the
catalog appendix instead of being discarded. The current human-readable table
is `notes/director-unlock-slot-catalog.md`; the generated server metadata is
`v2/internal/investment/unlock_flag_usages_generated.go`.

The debug registry now exposes derived `name`, `usage_count`, and `usages`
fields and supports `used_only=true`. Text search covers names, descriptions,
and exact evidence strings, so queries such as `q=regicide` find both the
Regicide node requirements (slots `469`/`470`) and its activity completion flag
(slot `935`). These labels are explicitly "used by" descriptions, not claims
that a slot exclusively controls the named feature.
