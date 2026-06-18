# 2026-06-17 Quests, Cutscenes, Inventory New State, And NPC State

## Inputs

- Primary capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Primary run log:
  `captures/ps3/traffic/20260616-161919/LOG`
- Moon comparison capture:
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`
- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`

## Work Performed

- Seeded the deliverables tracker with concrete success criteria for quests,
  quest notifications, cutscenes, inventory new/shimmer state, and Tower NPC
  state.
- Rechecked the `20260616-161919` log anchors for quest progression, Xander,
  Sterling/new items, and Moon launch/cutscene timing.
- Used `tools/diff_bap_capture.py exchange` to inspect generated exchanges
  around `16:27:17`, `17:14:04`, and `17:17:50`.
- Extracted all `0x0193` generated item-key interactions from the primary
  capture. Each response updates p0 `0x30d274d2` and p4 `0xeb4b8439`, not
  runtime item rows.
- Decoded representative `0x0eb6ac38` rows with
  `tools/decode_bap_schema_bits.py --handle 0x80801732` to preserve root-field
  values for quest/reward rows and Sterling-created item rows.
- Used `tools/diff_bap_capture.py timeline` to compare the Moon launch/cutscene
  windows in `20260616-161919` and `20260616-172247`.
- Added `tools/input_examples/select_titan_quests_page.yml` as the deterministic
  quest-page UI verification flow and documented it in `tools/README.md`.

## Evidence

- Xander quest accept at `17:14:04.663`:
  - C>S generated request token `0x0388`, payload
    `038887800180007fffffff00`.
  - S>C p4 seq `0x161` with selected child
    `0xeb4b8439/0x200000000ef35ec8` len `4361`, sha `a7db66c9`.
  - Same p4 push creates runtime row
    `0x0eb6ac38/0x60000019d5b18973` len `155`, sha `878b84ea`.
- Quest progression at `16:27:17.045`:
  - C>S generated request token `0x0388`, payload
    `038889802380007fffffff00`.
  - S>C p4 seq `0x11` tombstones
    `0x60000019d5b1808f`, updates `0x60000019d42416a9`, creates
    `0x60000019d5a40af6`, and sends selected child `eb4b8439` len `4670`.
- Sterling/new item creation:
  - `17:17:50.126`: `0x0192` creates `0x60000019d5b180f4`, row len `155`.
  - `17:18:07.476`: `0x0192` creates `0x60000019d5a3ede0`, row len `155`.
  - `17:18:14.951`: `0x0192` creates `0x60000019d5b18807`, row len `155`.
  - Each response includes an `eb4b8439` selected-character delta.
- Generated `0x0193` item-key interactions:
  - Requests are `0193 <u64 item_key> 00`.
  - Responses update p0 `0x30d274d2` and p4 `0xeb4b8439`; none include
    `0x0eb6ac38` runtime item-row bodies.
  - The p4 `eb4b8439` bodies are 388-byte selected-character/equipment deltas
    and contain visible runtime item keys at stable offsets such as `0xd1`,
    `0xd9`, `0xe1`, `0xe9`, `0xf1`, `0xf9`, `0x101`, and `0x109`.
  - No later `0x0193` request targets the three Sterling-created keys in this
    capture.
- Representative decoded `0x0eb6ac38` rows:
  - Xander accept row `0x60000019d5b18973`: `root.3 = 0x972c`
    (`decoded=5932`) and `root.2` counters decode as zero.
  - Sterling rows decode `root.3 = 0x954f`/`0x954b`, `root.2.1 = 40`, and
    `root.4.0.3 = 8`.
  - Several quest/reward rows around `17:15`/`17:17` decode `root.3` values in
    the `0x97xx`/`0x98xx` range, while gear-looking rows include values such as
    `0x8145` and `0x8164`.
- Moon launch/cutscene structure:
  - Primary run launch at `17:18:54.022`: `0x2a` activity select, then
    `0x2b`, `0x10/0x11`, activity connection `0x1e/0x1f`, and selected-account
    state bursts.
  - Comparison run launch at `17:24:38.390` has the same structure.
  - No standalone BAP packet appears at the logged cutscene timestamp itself.
- Package name mapping:
  - Local package string search found `The Black Garden` in
    `ps3_investment_globals_012c_0.pkg`, including entry `0x80a580dd`.
  - `static_item_name` for `0x80a580dd` resolves title hash `0x55f93db5` to
    `The Black Garden` and description hash `0x679f807e` to the Black Garden
    mission description.

## Current Interpretation

- Active quests are represented by selected-character p4 deltas plus runtime
  rows, but the exact bit-packed fields in `eb4b8439` are not decoded yet.
- The `0x0388` request/response path is confirmed for quest accept/progression
  interactions, but adding a quest server-side requires reproducing both the
  runtime row and the packed selected-character references.
- The Moon fly-in appears activity launch/state driven. A packet-only cutscene
  trigger remains a negative/unproven hypothesis.
- The inventory new/shimmer state was not isolated in runtime item rows from
  this pass. The strongest next candidates are selected-character deltas
  following `0x0192` item creation and `0x0193` item-key interactions. The
  primary capture does not show later `0x0193` interactions for the three
  Sterling-created item keys.
- Xander's visible quest affordance is not isolated yet. The relevant evidence
  is split between Tower selected-account traffic before interaction and the
  `0x0388` accept exchange.

## Addendum: Selected References, Package Graph, And Item Seen Shape

- Compared the initial selected load in `20260616-161919` frame `703` against
  the Moon-unlocked selected load in `20260616-172247` frame `153` with
  `tools/analyze_resource_list_refs.py --scan-right-only-runtime-items`.
  Every right-only `0x0eb6ac38` runtime row in the Moon snapshot is referenced
  from the full `0xeb4b8439` selected-character blob by the same compact-kind
  plus runtime-key bit pattern.
- Re-scanned the Xander accept response at order `83595`: selected delta
  `0xeb4b8439` contains runtime key `0x60000019d5b18973` at bit `0x5ba`,
  with compact kind `0x972c` starting 17 bits before the key. The same Xander
  row is present in the Moon-unlocked full snapshot at bit `0xc8df`.
- Re-scanned the quest progression response at order `1614`: selected delta
  `0xeb4b8439` contains new runtime key `0x60000019d5a40af6` at bit `0x5a6`,
  with compact kind `0x98b5`. The sparse update to
  `0x60000019d42416a9` decodes as `root.4.0.{0,1,2} =
  5210/2000/2000`, making it the current best objective/progression counter
  candidate.
- Used Docker-backed QuickTag package tools because native Oodle loading failed
  locally. In the merged package set, `The Black Garden` resolves as string row
  `0x80a580dd` in `ps3_investment_globals_012c_5.pkg`, type `0x80`, ref
  `0x810608f3`; title hash `0x55f93db5` maps to `The Black Garden`, and
  description hash `0x679f807e` maps to the mission description.
- Extracted related Black Garden package rows under
  `.d1/quest-analysis/black-garden-tags/` for local follow-up. Row
  `0x810608f3` points at `0x80a580dd` and sibling lows `0x0b70..0x0b75`.
  Rows `0x80a58447` and `0x80a5e920` contain the title/description hashes.
- Negative package finding: the runtime field currently called
  `raw_item_kind` is not a direct package tag. Raw `0x80dd` resolves through
  the active item table as public hash `0x3c1c619b`/row `0x80a6081a`, not the
  Black Garden string row; raw `0x8447` and `0x8920` are only weak low-word
  presentation-row candidates and have not been observed as runtime quest kinds.
- Re-decoded the Sterling-created `0x954b` rows
  `0x60000019d5a3ede0` and `0x60000019d5b18807` against the existing initial
  `0x954b` row `0x60000019d4579a7f`. They decode identically except for
  runtime key, including `root.2.1 = 40` and `root.4.0.3 = 8`, so this capture
  rules out a simple new/shimmer bit in the full runtime item-row body.
- Scanned Sterling selected deltas: created keys are referenced at bits
  `0x1d9` (`0x954f`), `0x1fa` (`0x954b`), and `0x23f` (`0x954b`). The second
  and third deltas also set selected field `root.0.16.0` to `5` and `7`; this
  remains a candidate notification/count field until UI proof.
- Matched all primary-capture `0x0193` requests back to known initial or newly
  created item rows. The request shape is confirmed as
  `0193 <u64 runtime item key> 00`; examples include
  `0x60000019d5aac2d8` created at `17:15:57.905` and targeted at
  `17:16:05.619`, plus `0x60000019d5b19e20` created at `17:15:53.769` and
  targeted at `17:16:17.014`.
- Rechecked the Xander pre-accept vendor window around `17:13:04`: selected
  account client kind `0x15` is followed by server kind `0x0b` len `1701`,
  then client kind `0x24`, a small selected-character refresh, and later a
  large client kind `0x25`. The actual accepted quest mutation remains the
  main BAP `0x0388` exchange at `17:14:04.663`.

Current next engineering targets after this addendum:

- Decode the repeated array behind selected schema field `root.0.3` so compact
  kind/runtime-key references can be emitted intentionally instead of found by
  bit scans.
- Resolve the Black Garden runtime compact kind by following the package graph
  through the relevant quest/record tables or by observing a live client state
  where the quest is active.
- Build a minimal server-side selected-character mutation for active quest
  insertion/progression and verify it in orbit with screenshots.
- Isolate inventory shimmer state from selected summary/client state, since it
  is not present as an obvious full runtime-row field in the checked item rows.
- Split Xander's visible Tower marker from vendor response state by comparing
  selected-account Tower snapshots before and after the available quest is
  accepted.
