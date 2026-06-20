# 2026-06-18 Black Garden Package And Runtime Split

## Inputs

- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`
- Prior destination unlock log:
  `progress_logs/2026-06-14-v2-destination-unlock.md`
- Package extracted rows:
  `.d1/quest-analysis/black-garden-tags/`
- Named package tags:
  `.d1/runlogs/destination-unlock/named-tags-20260617.txt`

## Work Performed

- Rechecked the extracted Black Garden package rows and named activity tags
  against the current selected-character runtime findings.
- Compared the package rows to observed runtime `0x0eb6ac38.root.3` compact
  kinds from the selected-character Quest/progression captures.
- Rechecked the prior broad `0x9700..0x9910` compact-kind probes to avoid
  treating accepted-but-visual-negative row clones as a valid add-quest path.

## Evidence

- Package string/presentation side:
  - `0x80a580dd_ref-810608f3_type-80_subtype-00.bin` is the Black Garden
    string row anchor.
  - `0x810608f3_ref-80800148_type-10_subtype-00.bin` points at `0x80a580dd`
    and sibling lows `0x0b70..0x0b75`.
  - `0x80a58447_ref-8080035a_type-10_subtype-00.bin` contains title hash
    `0x55f93db5` and description hash `0x679f807e`.
- Package activity side:
  - `ps3_mars_activities_activityo_0280_5.pkg` names
    `act_mars_m07_lowergarden` as row `0x80d00005`.
  - The scenario client row is `0x80d000a4`.
  - The named Mars spaceflight rows for this activity are
    `0x80d00161`, `0x80d00162`, and `0x80d00163`, but those lows are shared
    by many Mars activities in the same package.
- Runtime selected-character side:
  - Observed quest/progression rows are `0x0eb6ac38/<runtime-key>` bodies
    referenced from selected-character `0xeb4b8439.root.0.3.1` entries.
  - The Xander accept row uses compact kind `0x972c`.
  - The captured quest-progression-created row uses compact kind `0x98b5`.
  - Runtime compact kinds in the captures do not include the full package
    activity tags (`0x80d00005`, `0x80d000a4`, `0x80d00161..0x80d00163`) or
    the Black Garden string-row low word (`0x80dd`).
- Negative/correction:
  - `0x80aa972c` extracts as RIFX/WAVE audio, so the Xander runtime kind is
    not a direct package tag.
  - `0x80aa98b5` extracts as a `0x80801b4c` activity/support-looking row with
    child refs and float-heavy data, not as a direct quest card definition.
  - Prior chunked probes over `0x9700..0x9910` compact kinds were accepted by
    the client but did not expose additional Director destinations. Blindly
    cloning Moon-shaped `0x0eb6ac38` rows is therefore not sufficient evidence
    for a valid quest/destination unlock.

## Current Interpretation

`The Black Garden` currently has two package-side anchors: the readable
string/presentation graph around `0x80a580dd`, and the mission/activity graph
around `act_mars_m07_lowergarden` / `0x80d00005`. Neither is yet the compact
runtime selector needed for selected-character quest insertion.

The active add-quest blocker is therefore specific: selected-reference
encoding is understood, but the real Black Garden `0x0eb6ac38` compact kind,
runtime row body, and selected metadata slot/count values remain unresolved.

## Next Targets

- Follow the package graph from the Black Garden presentation/activity rows to
  the progression/quest table that feeds runtime compact kinds, or capture a
  client with that quest already active.
- Decode more of the `0x0eb6ac38` row body and selected
  `root.0.3.1` metadata for known quest/progression rows before adding a
  synthetic Black Garden row.
- Reuse the selected-reference emitter only after the compact kind and runtime
  body are grounded in package or capture evidence.

## Addendum: One-Hop Package Graph And Observed Compact-Kind Cluster

- Re-ran direct package metadata through the Docker-backed `tag_meta` tool
  using `.d1/runlogs/pkg-merged-packages-hard` so the reported `_5` package
  names are real files instead of symlink targets.
- Fresh binary extraction through both `tag_meta --extract-dir` and
  `unpack_tag` reaches the correct package rows but aborts inside the native
  decompressor with `fatal runtime error: Rust cannot catch foreign
  exceptions`. Existing extracted rows under `.d1/quest-analysis/` and
  `.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617/` remain
  the usable payload corpus for this pass.
- The Black Garden manifest row `0x810608f3` contains the exact sibling bundle
  `00dd 0b70 0b71 0b72 0b73 0b74 0b75`.
  Direct metadata for those siblings:
  - `0x80a58b70` and `0x80a58b71`: type `0x10`, ref `0x80802070`,
    84-byte rows.
  - `0x80a58b72` and `0x80a58b73`: type `0x20`, subtype `0x01`,
    forwarding to `0x80a58b74` and `0x80a58b75`.
  - `0x80a58b74` and `0x80a58b75`: type `0x01`, subtype `0x01` leaves.
  - Shared-manifest siblings `0x81060b70/71/73/74` are referenced by
    `0x80a58340..0x80a58343` presentation rows; `0x81060b72/75` are
    referenced by tiny asset rows `0x80a72643/0x80a72644`.
- None of those Black Garden sibling rows appears in the observed
  selected-character compact-kind cluster or in the immediate child refs of
  `0x80aa98b5`.
- Direct metadata for the Moon/right-only high compact-kind cluster:
  - `0x80aa98b5`, `0x80aa98ba`, and `0x80aa98c1`: type `0x10`,
    ref `0x80801b4c`, size `0x198`. The extracted `0x98b5` and `0x98ba`
    payloads differ only in the `0x80aad6af` vs `0x80aad6b1` child ref.
  - `0x80aa98f3`: type `0x10`, ref `0x80801b4c`, size `0x2c2`, a larger
    two-part variant with refs `0x80aad693`, `0x80aad714`, `0x80aad731`, and
    `0x80aac7ed`.
  - `0x80aa9887`: type `0x03`, subtype `0x08`, referenced by
    `0x80aa985b`.
  - `0x80aa97c2`: type `0x20`, subtype `0x01`, ref `0x80aac842`; that target
    is a globals support row also referenced by ambient/activity packages.
  - `0x80aa9775`: type `0x10`, ref `0x8080058a`, a broad generic row class.
  - `0x80aa972c`: type `0x08`, subtype `0x15`, RIFX/WAVE audio.
- QuickTag `static_item_name` over `0x80aa98b5`, `0x80aa98ba`,
  `0x80aa98c1`, and `0x80aa98f3` emitted zero localized string rows. The
  lowergarden activity rows do emit Mars activity/location strings, but not
  `The Black Garden` title/quest-card strings.

Current conclusion: the observed `0x97xx/0x98xx` compact-kind cluster is
real selected-character runtime state, but package metadata still classifies
it as globals/support content rather than the readable Black Garden quest
definition. The Black Garden readable graph is now followed one hop deeper and
still remains separate from the BAP runtime compact-kind graph.

## Addendum: Known Title Family IDs Versus Runtime Selectors

- Built/used the QuickTag `find_localized_values` example through the Linux
  Docker path after the host binary failed to load Oodle. The scan covered
  903390 tags and returned exact title hits for:
  - `Restoration`: `0x80a615e1`, plus global table `0x80a5e1b5`.
  - `The Dark Beyond`: `0x80a61604`, `0x80a584a5`, plus global table
    `0x80a5e1b5`.
  - `The Black Garden`: `0x80a616cb`, plus global table `0x80a5e1b5`.
  - `Nothing Left but the Fall`: 399 repeated hits, including the compact
    package-0130 row `0x80a615de`.
- The `0x80803484` title rows expose a package-side mission family in the
  high 16 bits of several words. Known captured progression target
  `Nothing Left but the Fall` is family `0x01ec`; Black Garden is family
  `0x01da`.
- Extracted the `0x01ec0000` package-0130 family for the known captured title:
  title rows `0x80a60555..0x80a60557` and `0x80a615de`, plus
  `0x80801806` rows `0x80a60f5b`, `0x80a61463`, `0x80a61493`,
  `0x80a614a0`, and `0x80a61ba6`.
- Extracted the `0x01da0000` package-0130 family for Black Garden:
  title rows `0x80a60589`, `0x80a6058e..0x80a60590`,
  `0x80a60594..0x80a60595`, `0x80a61643`, and `0x80a616c5..0x80a616cb`,
  plus `0x80801806` rows `0x80a61334`, `0x80a61346`, and `0x80a61769`.
- The row families are structurally parallel, but they still do not bridge
  directly to selected-character runtime compact kinds:
  - Search for `0x80aa9895` found the runtime table/index row and loose refs
    in large UI/world/activity payloads, not in the package-0130 title family.
  - Search for `0x80aa98b5` found the runtime index row itself and loose refs
    in unrelated large assets, not a quest-title row.
  - Search for `0x80a616cb` found a title-table reference in
    `0x80a5e1cb` and loose refs in orbit assets, not the runtime table.
- Parsed the captured p4 `0x0eb6ac38` child bodies around the
  `Nothing Left...` progression. The tombstoned row
  `0x60000019d5b1808f`, created row `0x60000019d5a40af6`, and updated
  counter row `0x60000019d42416a9` contain no byte-aligned `0x01ec0000` or
  `0x000001ec`. The package family ID is therefore not simply copied into the
  runtime row body.

Current update: package readable mapping is much better grounded:
`Nothing Left...` is package family `0x01ec` and Black Garden is family
`0x01da`. The unresolved part is still the client/runtime conversion from a
package family to the generated `0x0eb6ac38.root.3` compact kind/body and the
selected `root.0.3.1` metadata values.

## Addendum: Support-Table Family Marker Scan

- Added `tools/scan_pkg_row_refs.py` so exact package-row/tag scans are
  reproducible instead of one-off Python fragments. The tool checks filename
  tag/ref hits plus big- and little-endian 32-bit payload occurrences.
- Scanned the existing extracted destination-unlock corpus:

  ```sh
  python3 tools/scan_pkg_row_refs.py .d1/runlogs/destination-unlock \
    --target-row-dir .d1/quest-analysis/black-garden-idda-family-20260618 \
    --target 0x01da0000 --target 0x000001da \
    --target 0x55f93db5 --target 0x679f807e --target 0x8639835c \
    --target 0x80d00005 --target 0x80d000a4 \
    --target 0x80d00161 --target 0x80d00162 --target 0x80d00163
  ```

  Result: `scanned_files=1122 targets=28 hit_files=0`.
- The parallel `Nothing Left...` family scan found exactly four support-row
  hits:

  ```sh
  python3 tools/scan_pkg_row_refs.py .d1/runlogs/destination-unlock \
    --target 0x01ec0000 --target 0x000001ec
  ```

  Result:
  - `0x80aa9731_ref-80800861_type-10_subtype-00.bin` at payload offset
    `0x124`/`0x126`.
  - `0x80aa9732_ref-80800861_type-10_subtype-00.bin` at payload offset
    `0x124`/`0x126`.
  - `0x80aa97f8_ref-80801a6a_type-10_subtype-00.bin` at payload offset
    `0x24`/`0x26`.
  - `0x80aa9828_ref-80800861_type-10_subtype-00.bin` at payload offset
    `0xe34`/`0xe36`.
- Hex windows show those are normal big-endian table values, not accidental
  byte noise:
  - `0x80aa9731/32` around `+0x120`:
    `00000001 000001ec 00000001 00000204`.
  - `0x80aa97f8` around `+0x20`:
    `00000013 000001ec 00000000 00110020`.
  - `0x80aa9828` around `+0xe30`:
    `00000190 000001ec 00000248 000002a4`.
- Checked whether those support-table kinds are selected-character refs in the
  two relevant full load snapshots:

  ```sh
  python3 tools/summarize_selected_refs.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    --context 2 --raw-scan-runtime-keys \
    --kind 0x9731 --kind 0x9732 --kind 0x97f8 --kind 0x9828

  python3 tools/summarize_selected_refs.py \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
    --context 2 --raw-scan-runtime-keys \
    --kind 0x9731 --kind 0x9732 --kind 0x97f8 --kind 0x9828
  ```

  Both returned `raw_hits=0`.

Current update: package support tables do contain the captured quest family
marker `0x01ec`, so there is now a concrete package-side bridge candidate.
However, those table rows are not active selected-character refs in the
captured snapshots, and the same extracted corpus has no Black Garden
`0x01da`/title/hash/activity hits. This is a better next lead, but it still is
not the missing Black Garden `0x0eb6ac38` runtime row.

## Addendum: Broader Merged-Package Black Garden Marker Scan

- Ran the Docker-backed QuickTag `search_patterns` example over the merged
  package set for Black Garden family/title/activity anchors across
  `012c/012e/012f/0130/0151/0154/0280/0430`.
- The broader scan found Black Garden-family hits outside the earlier
  destination-unlock extracted support corpus. The most relevant rows extracted
  to `.d1/quest-analysis/black-garden-broader-row-hits-20260618/` are:
  - `0x80a61334`, `0x80a61346`, `0x80a61769`: `ref=0x80801806`,
    474-byte package progression/state-shaped rows. All start with
    `000001da`.
  - `0x80aa8e07`: `ref=0x80801b4c`, 474 bytes, starts with
    `000001da`.
  - `0x80aa94b7`: `ref=0x80801b4c`, 602 bytes. It carries
    `000001da` at offsets `0x0c` and `0x70`.
  - `0x80a5e729`: `ref=0x808008be`, 2208 bytes. It carries
    `000001da` at offsets `0x1c` and `0x520`.
  - `0x80d001d8` and `0x80d001da`: Mars activity rows with repeated
    `01da0000` mission-family entries.
- The `0x08/0x15` globals hits such as `0x80aa2fe7`, `0x80aa2fea`, and
  `0x80aa32bb` have WAVE-like `data` chunks near the marker and are weak quest
  candidates despite containing `0x01da` bytes.
- Compared the Black Garden `0x80801806` rows with the captured
  `Nothing Left...` `0x80801806` rows. The Black Garden rows start with
  `0x000001da`; the captured-title rows start with `0x00000242` and carry
  `0x000001ec` later at offset `0x28`. The shared layout refs include
  `0x8080178b`, `0x8080190c`, and `0x80804628`, but the family words are not
  copied byte-aligned into BAP runtime rows.
- Verified that all `0x0eb6ac38` child payloads in
  `20260616-161919` and `20260616-172247` contain no byte-aligned
  `0x00000242`, `0x02420000`, `0x000001ec`, `0x01ec0000`,
  `0x000001da`, or `0x01da0000`.
- Compared `0x80801b4c` support rows:
  - `0x80aa94b7` is structurally closest to observed active row
    `0x80aa98f3`: `0x80aa98f3` carries `0x00000242` at offsets `0x0c`
    and `0x70`, while `0x80aa94b7` carries `0x000001da` at the same
    offsets.
  - Observed active rows `0x80aa98b5`, `0x80aa98ba`, and `0x80aa98c1`
    carry `0x00000118` at those offsets instead.
  - `tag_meta --refs-to-tag` reports no package rows referencing
    `0x80aa94b7`, `0x80aa8e07`, `0x80aa98f3`, or `0x80aa98b5`; these look
    like table entries selected by code/index, not ordinary tagged graph
    children.
- Followed `0x80aa94b7` child refs one hop:
  `0x80aa94d1 -> 0x80aa94e6`, `0x80aa94d2 -> 0x80aa94e7`,
  `0x80aa94d3 -> 0x80aa94e8`, and `0x80aad57e -> 0x80aad57f`.
  Those leaves do not contain the Black Garden title row, title/description
  hashes, or Mars activity anchors directly.
- Checked selected-character full snapshots for candidate raw kinds
  `0x8e07` and `0x94b7`:

  ```sh
  python3 tools/summarize_selected_refs.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    --context 2 --raw-scan-runtime-keys --kind 0x8e07 --kind 0x94b7

  python3 tools/summarize_selected_refs.py \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
    --context 2 --raw-scan-runtime-keys --kind 0x8e07 --kind 0x94b7
  ```

  Both returned `raw_hits=0`.

Current update: `0x80aa94b7` is the best package-side Black Garden support-row
candidate so far because it is a `0x80801b4c` row in the same class as
observed active compact kinds and uses the same family-word offsets as
`0x80aa98f3`. It is not yet proven to be a valid selected-character runtime
kind: it is absent from the observed snapshots, has no incoming package refs,
and does not directly point at the readable title/activity graph.

## Addendum: Support-Row Uniqueness And Runtime Tail Selector

- Broadened the fixed-offset `0x80801b4c` support-row scan across local
  extracted rows under `.d1/runlogs` and `.d1/quest-analysis`.
- The workspace-local extracted set has 307 unique `ref=0x80801b4c` tags
  across 551 files. Relevant fixed-offset groups are:
  - `w0c=0x00000118`, `w70=0x00000118`, len `0x198`: 162 tags, including
    observed active rows `0x80aa98b5`, `0x80aa98ba`, and `0x80aa98c1`.
  - `w0c=0x00000242`, `w70=0x00000242`, len `0x2c2`: 81 tags, including
    observed active row `0x80aa98f3`.
  - `w0c=0x000001da`, `w70=0x000001da`, len `0x25a`: exactly one tag,
    `0x80aa94b7`.
- This makes `0x80aa94b7` a stronger package-side Black Garden candidate than
  the earlier note, but it still does not prove the live runtime selector. It
  says "the unique extracted `0x80801b4c` support row with Black Garden's
  family-word layout is raw kind candidate `0x94b7`."
- Decoded and byte-compared three captured 155-byte `0x0eb6ac38` quest-like
  runtime rows:
  - `0x98b5/0x60000019d5a40af6` from context `24`, seq `0x11`.
  - `0x972c/0x60000019d5b18973` from context `697`, seq `0x161`.
  - `0x98f3/0x60000019d5aac2d9` from `20260616-172247` context `2`, seq
    `0x1af`.
- The schema-visible values are the runtime key at bit `0x1` and compact kind
  at bit `0xd9` (`0x0eb6ac38.root.3`). Rewriting only those bits from the
  `0x98b5` template reproduces the target rows except for two bytes at offsets
  `0x6b..0x6c`.
- That residual field is a stable per-kind tail selector across captured
  155-byte quest-like rows:
  - `0x972c -> 0x0d93`
  - `0x9775 -> 0x1013`
  - `0x97c2 -> 0x129b`
  - `0x9887 -> 0x1974`
  - `0x98b5 -> 0x1b3b`
  - `0x98ba -> 0x1b6b`
  - `0x98c1 -> 0x1ba3`
  - `0x98f3 -> 0x1d8b`
- Scanning the extracted Black Garden/support rows for observed tail selector
  words found no useful bridge back to the `0x80aa` support rows. Only
  little-endian `0x00000d93` appeared in two unrelated-looking rows.
- Added `tools/summarize_runtime_rows.py` so the `0x0eb6ac38` compact-kind and
  tail-selector mapping is reproducible from decrypted captures. Validation
  command:

  ```sh
  python3 tools/summarize_runtime_rows.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
    --length 155 --kind 0x98b5 --kind 0x98f3 --kind 0x972c \
    --group-by-kind-tail
  ```

  It reports stable groups `0x98b5/0x1b3b`, `0x98f3/0x1d8b`, and
  `0x972c/0x0d93`.

Current update: a Black Garden add experiment can now be described precisely
but is still not fully grounded. The best candidate selected-reference kind is
`0x94b7`, with package support row `0x80aa94b7`; however, an exact 155-byte
runtime row also needs the unknown tail selector corresponding to `0x94b7`.
Using a captured quest runtime template with only key/kind rewrites would be a
diagnostic clone, not a proven Black Garden row.

## Addendum: Two-Part Support Row Tail Candidate

- Re-ran runtime tail grouping over both June 16 captures without filtering
  only the three headline quest kinds. Additional non-default 155-byte runtime
  rows show the tail field is structured, not arbitrary:
  - `0x975b -> 0x0f43`
  - `0x9773 -> 0x1003`
  - `0x9774 -> 0x100b`
  - `0x9775 -> 0x1013`
  - `0x97c1 -> 0x1293`
  - `0x97c2 -> 0x129b`
  - `0x9887 -> 0x1974`
  - `0x98b4 -> 0x1b33`
  - `0x98b5 -> 0x1b3b`
  - `0x98b6 -> 0x1b43`
  - `0x98b7 -> 0x1b4c`
  - `0x98b8 -> 0x1b5b`
  - `0x98b9 -> 0x1b63`
  - `0x98ba -> 0x1b6b`
  - `0x98c0 -> 0x1b9b`
  - `0x98c1 -> 0x1ba3`
  - `0x98f3 -> 0x1d8b`
- For each row, `tail >> 3` acts like a table index and `tail & 7` acts like
  low flags. Example contiguous groups preserve a stable
  `kind - (tail >> 3)` base: `0x98b4..0x98b7` use base `0x954e`, while
  `0x98b8..0x98c1` use base `0x954d`.
- A broad direct raw package scan for adjacent observed `kind/tail` pairs was
  interrupted after it produced only isolated hits in unrelated large package
  blobs. Those hits are not useful evidence of a package table; the structured
  capture-derived table-index pattern is the stronger lead.
- Added `tools/analyze_quest_tail_selectors.py` to make the runtime/support-row
  comparison reproducible:

  ```sh
  python3 tools/analyze_quest_tail_selectors.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
    --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
    --pkg-row-dir .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
    --candidate-kind 0x94b7
  ```

- The tool verifies the observed two-part support-row relation on active kind
  `0x98f3`. Support row `0x80aa98f3` has
  `w34 = 0x01b00002` and `w48 = 0x0200000b`; computing
  `(((0x01b0 + 0x0200 + 1) << 3) | (0x000b & 7))` gives `0x1d8b`, exactly
  the captured runtime tail for `0x98f3`.
- The Black Garden candidate support row `0x80aa94b7` is also a two-part
  `0x80801b4c` row. It has `w34 = 0x01600002` and
  `w48 = 0x01b00007`; the same diagnostic relation gives tail candidate
  `0x188f`.

Current update: Black Garden's best diagnostic selected-character tuple is now
`kind=0x94b7`, `tail16=0x188f`, backed by package support row `0x80aa94b7`.
This still is not a proven live quest row. A live add/progression test should
label it as a diagnostic candidate until the client displays The Black Garden
in the Quest UI or an active Black Garden capture confirms the tuple.

## Addendum: Diagnostic Server Push Surface

- Added a narrow server push mode on the cleaned research branch:
  `-bap-push-mode black-garden-quest-diagnostic`.
- The mode builds a p4 `0x7b` resource-list bundle at trigger time, so it uses
  the live connection's next sequence for parent type `4`, key
  `0x4000000007bad13f`.
- The emitted resource-list parent contains two children, matching the captured
  quest-accept ordering:
  1. selected-character `0xeb4b8439/0x200000000ef35ec8` delta;
  2. runtime row `0x0eb6ac38/0x60000019d5b194b7`.
- Candidate runtime row values:
  - runtime key: `0x60000019d5b194b7`
  - selected/runtime raw kind: `0x94b7`
  - runtime tail selector: `0x188f`
  - template: captured 155-byte `0x98f3/0x60000019d5aac2d9` row from
    `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`
    context `2`, sequence `0x1af`
  - rewritten fields: embedded key at bit `0x1`, compact kind at bit `0xd9`,
    and bytes `0x6b..0x6c`
- Candidate selected-reference values:
  - slot `279`
  - selected count `94`
  - metadata `entry.2 = 1`, `entry.3 = 93`, `entry.4` absent
- These slot/count/metadata values remain diagnostic assumptions. The mode is
  intended to test whether the package-derived `0x94b7/0x188f` tuple renders a
  Black Garden quest card, not to claim that the mapping is already proven.
- Added tests in `internal/bap/quest_black_garden_test.go` for:
  - runtime row key/kind/tail rewriting;
  - resource-list parent/child shape;
  - selected-reference entry decode;
  - use of the next tracked p4 parent sequence;
  - push-mode discoverability.
- Verification:

  ```sh
  go test ./internal/bap -run 'BlackGarden|KnownPushModesAreBuildableAndDiscoverable|PostIDPushTrigger|SelectedReferenceDelta' -count=1
  go test ./...
  ```

  Both passed after adding the fallback `buildPushes` path for mode
  discoverability. The full-suite run passed across the repo.

## Addendum: Live Diagnostic Push Result

- Built the cleaned-branch research server from the current worktree:

  ```sh
  go build -o .d1/bin/d1-server-current ./cmd/d1-server
  go test ./...
  ```

  The full suite passed before the live run.
- Started a contained local server run:

  ```sh
  .d1/bin/d1-server-current \
    -https-accept-cleartext \
    -cert .d1/certs/capture-local/signon-wildcard.crt \
    -key .d1/certs/capture-local/signon-wildcard.key \
    -signon-retail-content-config \
    -signon-retail-content-base-url http://127.0.0.1:8080/retail/v1 \
    -content-manifest-file captures/ps3/content/cdn-manifest-51273.pb \
    -stun 127.0.0.2:3478,127.0.0.2:3074,127.0.0.2:3075 \
    -lobby-tcp 127.0.0.1:3074 \
    -bap-replay-capture titan-light8 \
    -bap-replay-peer-udp-endpoint none \
    -bap-push-mode black-garden-quest-diagnostic \
    -bap-push-trigger post-keepalive-45 \
    -bap-trace-jsonl .d1/runlogs/black-garden-diagnostic-20260618-014904/decrypted_bap.jsonl
  ```

- Launched RPCS3 through `tools/rpcs3ctl.py start --wait-pine 10` and used
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_quests_page.yml
  --output-dir .d1/runlogs/black-garden-diagnostic-20260618-014904/flow-select-titan-quests`.
  The flow completed successfully and reached the Quest page.
- At keepalive 45, the server logged:
  - `bap black garden quest diagnostic push plan built`
  - `bap push sent`
  - BAP id `0x7b`, context `65`, payload length `437`, payload sha256 prefix
    `e7776958656a84ba`
- The decrypted trace confirms the packet was emitted at frame order `146`.
  Runtime summary:

  ```text
  ctx=65 seq=0x107 child=1 key=0x60000019d5b194b7 len=155
  kind=0x94b7 tail16=0x188f embedded_key_match=true
  ```

  Selected-reference summary:

  ```text
  ctx=65 seq=0x107 len=225 count=94 entries=1
    slot=279 bit=0x599..0x62e kind=0x94b7/5303
    key=0x60000019d5b194b7 meta=1,93,-
  ```

- UI result was negative for this tuple:
  - `post-push-quests.png`, `post-push-quests-2.png`, and
    `post-push-refresh.png` all show the Quest page still at `2/32`.
  - Visible quests remain `Gloves of the Jade Rabbit` and `A Titan Rises`.
  - `The Black Garden` does not render.
  - The page spinner remains visible.
- Stability result was positive for the cleaned branch:
  - The client kept sending keepalives after the push through at least
    keepalive 70.
  - No `porpoise` or disconnect occurred until RPCS3 was stopped manually.
  - This run did not reproduce the earlier frozen-game symptom.

Current update: transport, sequence selection, and bit-level encoding are
working on the cleaned branch, but the current package-derived
`0x94b7/0x188f` runtime row plus selected slot `279` is not sufficient to make
the Quest UI admit/render The Black Garden. The next add/progression attempt
needs a better runtime row/body/metadata tuple or an active Black Garden
capture; repeating this packet is not useful evidence.

## Addendum: Support Parent-Table Extraction

- Extracted the immediate package parent rows for the active and candidate
  support tags into local workspace analysis state:

  ```sh
  OUT=.d1/quest-analysis/support-parent-tables-20260618 \
  PACKAGES=.d1/runlogs/pkg-merged-packages-hard \
  OODLE3_DLL=.d1/oodle-copy/oo2core_3_win64.dll \
  .d1/tiger-pkg/d1-tiger-docker.sh 80aa9895 80aa94a3 80aa9701 80aa8df6
  ```

  The first attempt with the default Oodle DLL mount failed because the Docker
  copy source and destination resolved to the same file; the alternate
  `OODLE3_DLL` path above avoided that local bind issue.
- Added `tools/analyze_pkg_support_parent_tables.py` to summarize these rows.
  It reports embedded `0x80aa....` tag references, flat consecutive support
  tag lists, and fixed `0x24`-byte record tables.
- Active captured rows `0x80aa98b5` and `0x80aa98f3` are both referenced by
  parent `0x80aa9895` (`ref=0x80801b37`, len `0x1c4`). That parent is a flat
  run at offset `0x80` with 81 consecutive support tags:
  `0x80aa98a5..0x80aa98f5`. `0x80aa98b5` is at offset `0xc0`;
  `0x80aa98f3` is at offset `0x1b8`.
- Black Garden candidate support row `0x80aa94b7` is referenced by parent
  `0x80aa94a3` (`ref=0x80801ab5`, len `0x970`). This parent is not a flat
  support list. It has one fixed `0x24`-byte record table starting at offset
  `0x100`, with 60 records and 17 unique support tags.
- `0x80aa94b7` appears as a three-record group in that table:

  ```text
  record@0x16c 80aa94b7 ffff0005 0000000f 0000007c 00000008 0000ffff 00000006 00200008 01000000
  record@0x190 80aa94b7 ffff0005 0000008c 00000133 0000003a 0000ffff 00000008 00200004 01000000
  record@0x1b4 80aa94b7 ffff0005 000001c0 00000133 0000003a 0000ffff 0000000a 00200000 01000000
  ```

- Xander/quest-accept runtime kind `0x972c` is referenced by small parent
  `0x80aa9701` (`ref=0x8080080a`, len `0x54`) at offset `0x50`. That parent
  also references `0x80aa972a` and `0x80aa972b`.
- Weaker candidate `0x8e07` is referenced by tiny parent `0x80aa8df6`
  (`ref=0x80801c40`, len `0x24`) at offset `0x10`, alongside
  `0x80aa8e16` and `0x80aad2af`. Combined with the cache graph showing
  activity/world support parents, treat `0x8e07` as a different support class
  rather than a current best selected-character quest-runtime candidate.

Interpretation: the live `0x94b7/0x188f` diagnostic push remains useful as a
transport and bit-encoding negative, but it specifically disproves only the
single cloned `0x98f3` runtime body plus selected-reference hypothesis. The
package parent evidence now points at a broader table-derived state shape for
Black Garden; the next live attempt should account for the three `0x94b7`
records, not repeat the same one-row packet.

## Addendum: Runtime Template And Selected Slot Correction

Added `tools/analyze_runtime_row_templates.py` to group
`0x0eb6ac38` runtime rows after normalizing the embedded runtime key,
`root.3` compact kind, and the residual tail selector at body offsets
`0x6b..0x6c`.

Validation command:

```sh
python3 tools/analyze_runtime_row_templates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --non-default-tail --show-examples --show-group-diffs
```

Result: the 25 non-default-tail 155-byte rows in the two June 16 captures form
three normalized templates.

- Main quest-like template: 22 rows, normalized sha `50a3a9ba`, including
  `0x972c`, `0x975b`, `0x9773`, `0x9774`, `0x9775`, `0x97c1`,
  `0x97c2`, `0x98b4`, `0x98b5`, `0x98b6`, `0x98b8`, `0x98b9`,
  `0x98ba`, `0x98c0`, `0x98c1`, and `0x98f3`.
- `0x9887` template: normalized sha `654053a9`, two rows, differing from the
  main template at offsets `0x6d..0x76`.
- `0x98b7` template: normalized sha `1ff2644f`, one row, differing from the
  main template at offsets `0x6d..0x6e`.

Including the failed live diagnostic trace:

```sh
python3 tools/analyze_runtime_row_templates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  .d1/runlogs/black-garden-diagnostic-20260618-014904/decrypted_bap.jsonl \
  --non-default-tail --show-examples --example-limit 4 --show-group-diffs
```

adds `0x94b7/0x188f` to the main normalized template group. That means the
failed packet's runtime body is not missing an obvious known schema/body field
relative to the common quest-like template after key/kind/tail normalization.

The sharper bug is in the selected-reference tuple used by the first
diagnostic. The observed sparse row whose runtime body was used as the
template is:

```sh
python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --context 726 --kind 0x98f3
```

It reports count `94`, slot `283`, metadata `1,93,-`. The first Black Garden
diagnostic used count `94`, slot `279`, metadata `1,93,-`:

```text
ctx=65 seq=0x107 len=225 count=94 entries=1
  slot=279 ... kind=0x94b7 key=0x60000019d5b194b7 meta=1,93,-
```

Updated `internal/bap/quest_black_garden.go` so the current diagnostic tuple
uses slot `283` with the same count/meta shape as the observed `0x98f3`
sparse selected-reference row. The old live negative remains valid for the
slot-`279` tuple, but should not be treated as a negative for the corrected
slot-`283` tuple.

## Addendum: Same-Reference Parent-Class Recheck

- Updated `tools/analyze_pkg_support_parent_tables.py` so `0x24` record-table
  detection scans the whole extracted row payload, not only early offsets.
  This matters for larger `0x80801ab5` rows where record groups start after
  offset `0x200`.
- Re-ran package metadata same-reference lookup for Black Garden parent row
  `0x80aa94a3`:

  ```sh
  python3 -c '... cargo run --quiet --example tag_meta -- \
    ../runlogs/pkg-merged-packages-hard 80aa94a3 \
    -v d1_ttk -p ps3 --same-reference ...'
  ```

  Result: same reference `0x80801ab5` has 129 `0x80aa` rows / 128 unique
  rows. `0x80aa94a3` appears twice in package metadata. Interesting rows:
  `0x80aa94a3` len `0x970`, `0x80aa9270` len `0x990`,
  `0x80aa9530` len `0xbd0`, and `0x80aa97a5` len `0x12f0`.
  Direct child/runtime-support tags `0x80aa94b7`, `0x80aa98b5`,
  `0x80aa98f3`, `0x80aa972c`, and `0x80aa8e07` are not members of this
  same-reference set.
- Scanned the current extracted row corpus for `ref=0x80801ab5` rows. Only
  three are locally extracted right now:
  - `0x80aa94a3`, len `0x970`, Black Garden candidate parent.
  - `0x80aa97a5`, len `0x12f0`, destination-unlock comparator.
  - `0x80aa9822`, len `0x148`, small comparator with four embedded tags.
- The improved parent-table summarizer now detects multiple later
  `0x24`-record groups inside `0x80aa97a5`, including groups at offsets
  `0x484`, `0xa6c`, and `0xde0`. Those groups use unrelated child tags such
  as `0x80aad566`, `0x80aad567`, `0x80aaeeb5..bd`, and
  `0x80aafa8e..93`; they do not contain `0x80aa94b7` or the observed active
  runtime-support rows.
- Payload scan over the current extracted support corpus shows the active and
  candidate child rows remain separated by parent class:

  ```sh
  python3 tools/scan_pkg_row_refs.py \
    .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
    .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
    .d1/quest-analysis/support-parent-tables-20260618 \
    --target 0x80aa94b7 --target 0x80aa98b5 --target 0x80aa98f3 \
    --target 0x80aa972c --target 0x80aa8e07 \
    --target 0x80aa97c2 --target 0x80aa9775 --target 0x80aa9887 \
    --target 0x80aa98ba --target 0x80aa98c1 --max-offsets 16
  ```

  Result: 623 files scanned, 19 hit files. `0x80aa98b5`,
  `0x80aa98ba`, `0x80aa98c1`, and `0x80aa98f3` appear in parent
  `0x80aa9895`; `0x80aa94b7` appears in parent `0x80aa94a3`;
  `0x80aa972c` appears in `0x80aa9701`; and `0x80aa8e07` appears in
  `0x80aa8df6`.

Current update: `0x80801ab5` should be described as a broad parent-table
schema class. The observed active selected-character compact kinds are
payload children of other parent shapes, not same-reference `0x80801ab5`
rows. The Black Garden candidate still points at `0x80aa94a3`'s three
`0x94b7` records as the next package-side clue, but the failed live packet did
not exercise those record-table fields.

## Addendum: Black Garden Parent Child-Row Set

- Extracted additional large `0x80801ab5` parent rows for comparison:

  ```sh
  OUT=.d1/quest-analysis/support-parent-tables-20260618-more \
  PACKAGES=.d1/runlogs/pkg-merged-packages-hard \
  OODLE3_DLL=.d1/oodle-copy/oo2core_3_win64.dll \
  .d1/tiger-pkg/d1-tiger-docker.sh \
    80aa9270 80aa9530 80aa3f6d 80aa8295 80aa85d8 \
    80aa8bff 80aa8d13 80aa8ebc 80aaa3b2 80aac6e2
  ```

  The rows extracted cleanly. Compact summarization shows the same
  `0x24`-record table style but no overlap with `0x80aa94b7` or observed
  active runtime-support children. Examples: `0x80aa9270` has groups at
  `0x190` and `0x2d0`; `0x80aa9530` has groups at `0x190` and `0x2d0`;
  `0x80aaa3b2` has a 156-record group at `0x808`.
- Extracted every child row referenced by the `0x80aa94a3` Black Garden parent
  table:

  ```sh
  OUT=.d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  PACKAGES=.d1/runlogs/pkg-merged-packages-hard \
  OODLE3_DLL=.d1/oodle-copy/oo2core_3_win64.dll \
  .d1/tiger-pkg/d1-tiger-docker.sh \
    80aa94b6 80aa94b7 80aa94b8 80aa94b9 80aa94ba \
    80aa94bb 80aa94bc 80aa94bd 80aa94be 80aa94bf \
    80aa94c0 80aa94c1 80aa94c2 80aa94c3 80aa94c4 \
    80aa94c5 80aa94c6
  ```

  All 17 rows are `ref=0x80801b4c`.
- Added `tools/analyze_pkg_support_child_rows.py` to summarize those child
  rows. It reports fixed words `+0x04`, `+0x0c`, `+0x34`, `+0x48`, `+0x70`,
  exact target hits, and the diagnostic two-part tail candidate only when the
  row matches the two-part `0x80801b4c` layout (`+0x04 = 2`).
- Running the child-row summarizer over
  `.d1/quest-analysis/black-garden-94a3-child-rows-20260618` with targets
  `0x000001da`, Black Garden title hashes, and Mars activity anchors shows:
  - `0x80aa94b7` is the only child row with `0x000001da`, at offsets `0x0c`
    and `0x70`.
  - `0x80aa94b7` has `+0x04 = 2`, `+0x34 = 0x01600002`, and
    `+0x48 = 0x01b00007`, so the two-part diagnostic relation gives
    `tail=0x188f` (`index=0x0311`, flags `0x7`).
  - No child row contains title hashes `0x55f93db5`, `0x679f807e`,
    `0x8639835c`, or activity tags `0x80d00005` / `0x80d000a4`.
- The same summarizer on observed active support rows keeps the relation
  honest: `0x80aa98f3` is two-part and derives its observed tail `0x1d8b`,
  while `0x80aa98b5` carries family `0x0118` but is not two-part and does not
  get a tail candidate from this relation.

Current update: package evidence for the selected Black Garden support child
is now stronger, not weaker. The child set says `0x94b7` is uniquely tied to
family `0x01da` inside `0x80aa94a3`, and the two-part layout independently
reproduces the previously tested `0x188f` tail candidate. The remaining gap is
not the package-side child choice; it is the BAP runtime row/body and selected
metadata needed to make the client admit that state into the Quest UI.

## Addendum: Slot-283 Live Admission, Wrong Display Identity

- Built and ran the current research-branch server with
  `-bap-push-mode black-garden-quest-diagnostic`,
  `-bap-push-trigger post-keepalive-45`, and trace output at
  `.d1/runlogs/black-garden-diagnostic-slot283-20260618-030934/decrypted_bap.jsonl`.
- Launched RPCS3 through `tools/rpcs3ctl.py start --wait-pine 10`. Status
  confirmed the intended custom build path and Destiny `NPUB31202` version
  `01.24`.
- Replayed `tools/input_examples/select_titan_quests_page.yml`; the pre-push
  Quest page screenshot showed `2/32` with `A Titan Rises` and
  `Legend of the Titan`.
- The server emitted the diagnostic resource-list push at local trace context
  `64`, sequence `0x107`. Runtime summary:

  ```text
  ctx=64 seq=0x107 child=1 key=0x60000019d5b194b7 len=155
  kind=0x94b7 tail16=0x188f embedded_key_match=true
  ```

  Selected-reference summary:

  ```text
  ctx=64 seq=0x107 len=225 count=94 entries=1
    slot=283 kind=0x94b7 key=0x60000019d5b194b7 meta=1,93,-
  ```

- The post-push screenshot
  `.d1/runlogs/black-garden-diagnostic-slot283-20260618-030934/post-push-quests.png`
  shows the Quest page at `3/32`, so slot `283` plus the sparse
  selected-reference shape is a positive client-admission proof.
- The admitted card did not render `The Black Garden`. It rendered an empty
  title area with objective text `Gloves of the Jade Rabbit`. Runtime template
  grouping confirms the pushed `0x94b7/0x188f` row normalizes into the same
  main quest-like template as the source `0x98f3` row.
- Decoding both rows with schema handle `0x80801732` shows the pushed row
  differs from the source in decoded `root.0` runtime key and `root.3` compact
  kind, with the empirical tail selector as the remaining known rewritten
  field. This makes the live result a negative for the
  `0x94b7/0x188f + selected slot 283/meta 1,93,-` identity mapping, not just
  for packet transport.
- QuickTag/static checks did not find localized strings directly on
  `0x80aa94b7`; the support child still has no title-hash payload hits. The
  title is therefore not resolved from that support child alone.

Current update: the live result is better than the slot-`279` negative because
the client accepts and displays the added row, but it disproves the narrower
`0x94b7/0x188f + slot 283` Black Garden hypothesis. The missing Black Garden
piece is now specifically the correct runtime kind/tail and selected-reference
metadata tuple, or an observed active Black Garden capture; it is not the BAP
push transport or selected-reference bit packing.

## Addendum: Merged Package Recheck And Parameterized Diagnostic Mode

Created local scratch directory
`.d1/runlogs/black-garden-jade-package-20260618/` and used the Docker/Oodle
package path with a container-local merged base/update `/packages` view. This
avoids the broken absolute symlinks in `.d1/pkg-combined/packages` when mounted
inside Docker.

Extracted `0x80aa94a3`, all `0x80aa94b6..94c6` children, and observed active
support rows into local `.d1` row dumps. Re-running
`tools/analyze_pkg_support_child_rows.py` confirms:

- `0x80aa94b7` remains the only `0x80aa94a3` child carrying family
  `0x000001da`, at offsets `0x0c` and `0x70`.
- `0x80aa94b7` is still a two-part `0x80801b4c` row with
  `+0x34 = 0x01600002` and `+0x48 = 0x01b00007`, deriving tail candidate
  `0x188f` (`index=0x0311`, flags `0x7`).
- Observed active `0x80aa98f3` is the matching positive control:
  `+0x34 = 0x01b00002`, `+0x48 = 0x0200000b`, derived tail `0x1d8b`.
- Observed active kinds are not all the same package class:
  `0x972c` is audio, `0x9775` is `0x8080058a`, `0x97c2` forwards to
  `0x80aac842`, `0x9887` is subtype `0x03/0x08`, while only
  `0x98ba`, `0x98c1`, and `0x98f3` are `0x80801b4c` support rows.

QuickTag checks over the merged package view resolve `The Black Garden` to
`0x80a616cb` and `0x80a5e1b5`. Exact searches for `Jade Rabbit`,
`Gloves`, and `Gloves of the Jade Rabbit` return zero hits, and
`static_item_name` depth-0 scans of `0x80aa94b7` and `0x80aa98f3` emit zero
localized string rows. Therefore the wrong live objective text is not a direct
localized string payload on the package support child.

Implementation update: `black-garden-quest-diagnostic` now accepts a narrow
query suffix for tuple probes without code edits, for example:

```sh
-bap-push-mode 'black-garden-quest-diagnostic?tail=0x188b&meta=1,93,0'
```

Supported keys are `key`, `kind`, `tail`, `slot`, `count`, and `meta`.
`meta` controls the three optional selected-reference metadata fields; use
`-`, `nil`, or `none` to omit a field. The default mode remains the failed
`0x94b7/0x188f`, slot `283`, metadata `1,93,-` tuple.

Next live probes should first test the narrow identity variants:

- `black-garden-quest-diagnostic?meta=1,93,0`
- `black-garden-quest-diagnostic?tail=0x188b&meta=1,93,0`

The second variant preserves the package-derived tail index `0x0311` but
changes the low flags from `0x7` to the common observed quest low flags
`0x3`. If both still render the wrong card, the evidence points away from
tail-low-bit/metadata omissions and toward a different runtime kind/selected
history state or the need for an active Black Garden capture.

## Addendum: Narrow Live Tuple Variants Are Jade Rabbit Negatives

Ran the two pending parameterized Black Garden diagnostic probes on the cleaned
research branch with the same baseline used by the slot-`283` admission run:

- `-bap-replay-capture titan-light8`
- `-bap-replay-peer-udp-endpoint none`
- `-bap-push-trigger post-keepalive-45`
- deterministic Quest UI flow
  `tools/input_examples/select_titan_quests_page.yml`
- default marker-free installed RPCS3 boot target `EBOOT.BIN`, which matches
  `EBOOT.1.24.signon8443.signedmanifest.elf`

First run:

- Mode:
  `black-garden-quest-diagnostic?meta=1,93,0`
- Run directory:
  `.d1/runlogs/black-garden-meta0-20260618-continue1/`
- Pre-push Quest screenshot:
  `.d1/runlogs/black-garden-meta0-20260618-continue1/pre-push-quests.png`
- Post-push Quest screenshot:
  `.d1/runlogs/black-garden-meta0-20260618-continue1/post-push-quests-final.png`
- Trace:
  `.d1/runlogs/black-garden-meta0-20260618-continue1/decrypted_bap.jsonl`

Decoded emitted row:

```text
ctx=68 seq=0x107 frame_order=146 runtime key=0x60000019d5b194b7
kind=0x94b7 tail16=0x188f len=155 sha=ce5c4234
selected len=229 slot=283 kind=0x94b7 key=0x60000019d5b194b7 meta=1,93,0
```

Result: the Quest UI changed from `2/32` to `3/32`, but the admitted third
card still rendered a blank title area with objective text
`Gloves of the Jade Rabbit`. This rejects the hypothesis that the missing
third selected-reference metadata field was the Black Garden identity blocker.

Second run:

- Mode:
  `black-garden-quest-diagnostic?tail=0x188b&meta=1,93,0`
- Run directory:
  `.d1/runlogs/black-garden-tail188b-meta0-20260618-continue1/`
- Pre-push Quest screenshot:
  `.d1/runlogs/black-garden-tail188b-meta0-20260618-continue1/pre-push-quests.png`
- Post-push Quest screenshot:
  `.d1/runlogs/black-garden-tail188b-meta0-20260618-continue1/post-push-quests.png`
- Trace:
  `.d1/runlogs/black-garden-tail188b-meta0-20260618-continue1/decrypted_bap.jsonl`

Decoded emitted row:

```text
ctx=57 seq=0x107 frame_order=144 runtime key=0x60000019d5b194b7
kind=0x94b7 tail16=0x188b len=155 sha=a74dff3f
selected len=229 slot=283 kind=0x94b7 key=0x60000019d5b194b7 meta=1,93,0
```

Result: this also changed the Quest UI from `2/32` to `3/32`, but the third
card again rendered `Gloves of the Jade Rabbit`. This rejects the narrower
hypothesis that the package-derived tail index was right but the low flag bits
needed the common observed quest value.

Current conclusion: the BAP transport, selected-reference encoding,
slot/count choice, explicit third metadata field, and tested `0x188f`/`0x188b`
tail variants are all sufficient for UI admission but insufficient for Black
Garden identity. Repeating `0x94b7` with those selected-reference variants is
not useful. The next Black Garden proof needs either a different runtime
kind/body, missing selected-character history/notification state outside the
single sparse reference, or an active Black Garden capture.

## Addendum: Post-Live Static Constraint Recheck

Rechecked the live negatives against captured runtime templates and selected
references before scheduling another probe.

Runtime body grouping:

```sh
python3 tools/analyze_runtime_row_templates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  .d1/runlogs/black-garden-meta0-20260618-continue1/decrypted_bap.jsonl \
  .d1/runlogs/black-garden-tail188b-meta0-20260618-continue1/decrypted_bap.jsonl \
  --kind 0x94b7 --kind 0x98f3 --show-examples --show-group-diffs
```

Output summary:

```text
rows=4 groups=1 normalize_key=True normalize_kind=True normalize_tail=True
group=0 rows=4 len=155 normalized_sha=50a3a9ba
  kind_tail_pairs=3 0x94b7/0x188b 0x94b7/0x188f 0x98f3/0x1d8b
```

This means the failed live `0x94b7` probes are in the same normalized common
runtime template as captured `0x98f3`. The live negative is no longer well
explained by a missing arbitrary body byte in that common 155-byte row. The
remaining blockers are identity/state-level: the real compact kind/tail, the
selected-reference/history context around the row, or an observed active Black
Garden capture.

Selected-reference check:

```sh
python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --context 2 --raw-scan-runtime-keys \
  --kind 0x98f3 --kind 0x98ba --kind 0x98c1 --kind 0x972c --kind 0x9887
```

Key rows:

```text
0x98ba key=0x60000019d5b19243 meta=1,100,2
0x98c1 key=0x60000019d5b18597 meta=1,90,0
0x972c key=0x60000019d5b18973 meta=1,92,0
0x98f3 key=0x60000019d5aac2d9 meta=1,93,0
0x9887 key=0x60000019d5b17f56 meta=1,99,0
```

The sparse `20260616-161919` context `726` creation for `0x98f3` remains
`meta=1,93,-`, and the later full snapshot is `meta=1,93,0`. Both forms have
now been tested live with `0x94b7`, and both rendered the Jade Rabbit card.
Therefore the missing third metadata field is not the display-identity blocker.

The later full snapshot's high-slot quest cluster is contiguous. Given the
known sparse slot for Xander (`0x972c` at slot `282`), the cluster maps to:

- slot `278`: `0x98ba`
- slot `279`: `0x9775`
- slot `280`: `0x98c1`
- slot `281`: `0x97c2`
- slot `282`: `0x972c`
- slot `283`: `0x98f3`
- slot `284`: `0x9887`

The failed diagnostic used the correct relative `0x98f3` slot (`283`) but
inserted it into the earlier two-quest selected-character state as a one-row
sparse delta. A follow-up should consider replaying a coherent high-slot
cluster/history state or obtaining an active Black Garden capture, rather than
only mutating the single selected-reference entry again.

Corpus scan:

```sh
python3 tools/summarize_runtime_rows.py \
  captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl \
  --kind 0x94b7 --kind 0x94b6 --kind 0x94b8 --kind 0x8e07 --show-hex
```

No rows were emitted. None of the currently tracked decrypted PS3 captures
contains an observed `0x94b7`, nearby `0x94b6`/`0x94b8`, or `0x8e07`
quest-like runtime row. Current Black Garden work still lacks an observed
active row from retail traffic.

## Addendum: High-Slot Cluster Diagnostic Implemented

Added a narrow diagnostic mode for the remaining selected-history hypothesis.
`black-garden-quest-diagnostic` now supports:

- `cluster=observed`: emits the later Moon-unlocked high-slot quest cluster
  from `20260616-172247` context `2`, slots `278..284`, with matching runtime
  children.
- `cluster=replace-98f3`: emits that same cluster but replaces captured slot
  `283` / kind `0x98f3` / key `0x60000019d5aac2d9` with the candidate Black
  Garden row from the existing diagnostic options.

The cluster rows are:

```text
slot 278 kind=0x98ba key=0x60000019d5b19243 meta=1,100,2 tail=0x1b6b
slot 279 kind=0x9775 key=0x60000019d5b19e1f meta=1,95,0  tail=0x1013
slot 280 kind=0x98c1 key=0x60000019d5b18597 meta=1,90,0  tail=0x1ba3
slot 281 kind=0x97c2 key=0x60000019d5b19b57 meta=1,94,0  tail=0x129b
slot 282 kind=0x972c key=0x60000019d5b18973 meta=1,92,0  tail=0x0d93
slot 283 kind=0x98f3 key=0x60000019d5aac2d9 meta=1,93,0  tail=0x1d8b
slot 284 kind=0x9887 key=0x60000019d5b17f56 meta=1,99,0  tail=0x1974
```

Most cluster runtime rows are synthesized from the common normalized 155-byte
quest template by rewriting key, kind, and tail. `0x9887` is not in that common
template group, so the diagnostic uses the exact captured `0x9887` body from
`20260616-172247` context `2`.

The intended live probe is:

```sh
-bap-push-mode 'black-garden-quest-diagnostic?cluster=replace-98f3&meta=1,93,0'
```

This tests a different hypothesis from the prior live negatives. It does not
claim `0x94b7` is Black Garden; it checks whether the client needs the
surrounding high-slot quest cluster/history state before the candidate row can
resolve correctly.

Verification:

```sh
go test ./internal/bap -count=1
```

Result: passed.

## Addendum: High-Slot Cluster Live Result

Ran the surrounding-state diagnostic live from a clean stopped emulator/server
state.

Run directory:

```text
.d1/runlogs/black-garden-cluster-replace98f3-20260618/
```

Server mode:

```sh
-bap-push-mode 'black-garden-quest-diagnostic?cluster=replace-98f3&meta=1,93,0'
-bap-push-trigger post-keepalive-45
-bap-trace-jsonl .d1/runlogs/black-garden-cluster-replace98f3-20260618/decrypted_bap.jsonl
```

Input/UI proof:

- `flow-select-titan-quests/020-screenshot.png`: pre-push Quest page at
  `2/32`.
- `post-trigger-current.png`: post-push Quest page at `7/32`, page `1/2`.
- `post-trigger-page2.png`: page `2/2`.

Decoded pushed selected-character packet:

```text
ctx=61 seq=0x107 len=361 raw_hits=7
  slot 278 kind=0x98ba key=0x60000019d5b19243 meta=1,100,2
  slot 279 kind=0x9775 key=0x60000019d5b19e1f meta=1,95,0
  slot 280 kind=0x98c1 key=0x60000019d5b18597 meta=1,90,0
  slot 281 kind=0x97c2 key=0x60000019d5b19b57 meta=1,94,0
  slot 282 kind=0x972c key=0x60000019d5b18973 meta=1,92,0
  slot 283 kind=0x94b7 key=0x60000019d5b194b7 meta=1,93,0
  slot 284 kind=0x9887 key=0x60000019d5b17f56 meta=1,99,0
```

Runtime children decoded from the same push:

```text
0x98ba key=0x60000019d5b19243 tail=0x1b6b sha=466072d5
0x9775 key=0x60000019d5b19e1f tail=0x1013 sha=255b4038
0x98c1 key=0x60000019d5b18597 tail=0x1ba3 sha=dc7e30dc
0x97c2 key=0x60000019d5b19b57 tail=0x129b sha=667c192d
0x972c key=0x60000019d5b18973 tail=0x0d93 sha=98662788
0x94b7 key=0x60000019d5b194b7 tail=0x188f sha=ce5c4234
0x9887 key=0x60000019d5b17f56 tail=0x1974 sha=e4e0364c
```

Quest UI result:

- Page 1 shows `Nothing Left but the Fall / The Last Array`,
  `Patrols 101 / A Lay of the Land`, `Legend of the Titan / Front Lines`,
  `Path of the Striker / Slay Enemies`, `Bounty Hunter / Complete a Bounty`,
  and a title-less card whose visible objective text is
  `Gloves of the Jade Rabbit`.
- Page 2 shows only `Against the Hive / The Dark Beyond`.

Verdict: the high-slot cluster/history hypothesis is negative for the current
candidate Black Garden row. The packet is structurally accepted and the Quest
page admits the full cluster without a disconnect, but replacing captured
slot `283`/`0x98f3` with candidate `0x94b7` still does not render
`The Black Garden`. The unknown is no longer just sparse-vs-cluster selected
state; it is likely the real Black Garden compact kind/body/tail, package
identity mapping, or missing state outside the active quest reference cluster.

Cleanup: RPCS3 was stopped with `tools/rpcs3ctl.py stop`, the server was
interrupted, `tools/rpcs3ctl.py status` reported no RPCS3 process, and the
checked local server ports had no listeners.

## Addendum: Live Cluster Slot-To-Card Map

Visual inspection of the high-slot cluster screenshots pins the accepted
selected-reference rows to rendered Quest cards:

```text
slot 278 kind=0x98ba key=0x60000019d5b19243 -> Nothing Left but the Fall / The Last Array
slot 279 kind=0x9775 key=0x60000019d5b19e1f -> Patrols 101 / A Lay of the Land
slot 280 kind=0x98c1 key=0x60000019d5b18597 -> Legend of the Titan / Front Lines
slot 281 kind=0x97c2 key=0x60000019d5b19b57 -> Path of the Striker / Slay Enemies
slot 282 kind=0x972c key=0x60000019d5b18973 -> Bounty Hunter / Complete a Bounty
slot 283 kind=0x94b7 key=0x60000019d5b194b7 -> <blank title> / Gloves of the Jade Rabbit
slot 284 kind=0x9887 key=0x60000019d5b17f56 -> Against the Hive / The Dark Beyond
```

Evidence paths:

- `.d1/runlogs/black-garden-cluster-replace98f3-20260618/post-trigger-current.png`
  shows page `1/2` with slots `278..283` rendered.
- `.d1/runlogs/black-garden-cluster-replace98f3-20260618/post-trigger-page2.png`
  shows page `2/2` with slot `284` rendered.

This makes the live negative more specific: the client accepts the slot
cluster and materializes every observed row with stable visible names, but the
candidate replacement for slot `283` resolves to the Jade Rabbit objective, not
`The Black Garden`.

## Addendum: Cluster Card Text Package Lookup

Ran the Docker-backed QuickTag `find_localized_values` example against the
visible card titles/objectives from the live cluster screenshot. The merged
package directory is a symlink farm, so the successful Docker invocation needed
three read-only mounts: `.d1/merged-packages` as `/packages` plus the base and
`a0000001` RPCS3 package directories at their original absolute symlink target
paths. Earlier attempts that mounted only `/packages` failed because those
symlinks were broken inside the container.

The successful run scanned `903390` tags and produced these summaries:

```text
Nothing Left but the Fall: 399 hits
The Last Array: 3 hits
Patrols 101: 399 hits
A Lay of the Land: 2 hits
Legend of the Titan: 399 hits
Front Lines: 6 hits
Path of the Striker: 399 hits
Slay Enemies: 6 hits
Bounty Hunter: 399 hits
Complete a Bounty: 1 hit
Against the Hive: 399 hits
The Dark Beyond: 9 hits
Gloves of the Jade Rabbit: 0 hits
```

Representative exact rows for the less-ambiguous objective strings:

```text
The Last Array -> 0x80a615e4 offset 0x34 hash 0x76211e37
The Last Array -> 0x80a5e1b5 offset 0x69fc hash 0x1cd146de
A Lay of the Land -> 0x80a60531 offset 0x34 hash 0xe414fc74
A Lay of the Land -> 0x80a5e9a5 offset 0x84 hash 0xe414fc74
Front Lines -> 0x80a604bf/0x80a60486/0x80a601d1 offset 0x34 hash 0xcb0bc1a7
Front Lines -> 0x80a58b4e/0x80a5fa85/0x80a606e4 hash 0x90da9011
Slay Enemies -> 0x80a604b6/0x80a6052e/0x80a6163e/0x80a60511/0x80a60522/0x80a604ff hash 0x923483ac
Complete a Bounty -> 0x80a6048f offset 0x34 hash 0x5363dcee
The Dark Beyond -> 0x80a61604 offset 0x34 hash 0x4a6b8e46
The Dark Beyond -> 0x80a584a5 and 0x80a5e1b5 hash 0x42393807
```

The title strings in the six observed real cards are not uniquely resolved by
this exact lookup. `Nothing Left but the Fall`, `Patrols 101`,
`Legend of the Titan`, `Path of the Striker`, `Bounty Hunter`, and
`Against the Hive` all report the same broad `399`-hit row set with localized
hash `0x9b331752`. This is useful evidence that the rendered title text is
bank/container-dependent, but it is not a one-to-one package row mapping.

`Gloves of the Jade Rabbit` still has zero exact package hits, now confirmed
with the full visible phrase from the live wrong card. That keeps the wrong
`0x94b7` rendering unexplained by a direct localized string row on the
candidate support child or the merged package text corpus.

## Addendum: Parent-Table Record-Class Check

Rechecked the Black Garden package parent-table lead against known observed
runtime kinds instead of treating the `0x80801ab5` table class as automatically
non-runtime.

Focused Black Garden parent summary:

```sh
python3 tools/analyze_pkg_support_parent_tables.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa94b7 --show-records
```

Key output:

```text
record_group start=0x100 stride=0x24 records=60 unique_tags=17
record@0x16c 80aa94b7 ffff0005 0000000f 0000007c 00000008 0000ffff 00000006 00200008 01000000
record@0x190 80aa94b7 ffff0005 0000008c 00000133 0000003a 0000ffff 00000008 00200004 01000000
record@0x1b4 80aa94b7 ffff0005 000001c0 00000133 0000003a 0000ffff 0000000a 00200000 01000000
```

The adjacent `0x80aa94b6..94b9` child rows confirm only `0x80aa94b7` carries
Black Garden family `0x000001da`; the neighbors carry other family words:

```text
0x94b6: w0c/w70=0x0000008e
0x94b7: w0c/w70=0x000001da, two_part_tail_candidate=0x188f
0x94b8: w0c/w70=0x0000027e
0x94b9: w0c/w70=0x00000132, two_part_tail_candidate=0x0e0f
```

Control check against known observed inventory kinds:

```sh
python3 tools/analyze_pkg_support_parent_tables.py \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa954b --target-tag 0x80aa954f --show-records
```

This shows the same `0x80801ab5` record-table class contains observed runtime
item compact kinds:

```text
record_group start=0x2d0 stride=0x24 records=64 unique_tags=14
record_tag=0x80aa954b count=4
record_tag=0x80aa954f count=4
```

`tools/item_kind_catalog.py captures/ps3/traffic` confirms `0x954b` and
`0x954f` appear in selected-character runtime traffic, while `0x94b6`,
`0x94b7`, `0x94b8`, and `0x94b9` do not appear in durable captures.

Interpretation: the `0x80801ab5` parent-table class does not disqualify a child
low word from being a runtime compact kind; known inventory kinds use it. The
Black Garden lead is therefore still plausibly `0x94b7`, but the failed live
Quest-card result is not explained by choosing the wrong adjacent child:
`0x94b7` is the only sibling with the Black Garden family word. The three
parent-table records are now the concrete missing-state lead. The next Black
Garden attempt should investigate whether those record words or their implied
substate are represented in selected-character history/objective fields,
rather than repeating adjacent-kind or `0x94b7/0x188f` tuple probes.

## Addendum: Parent Records Are Not Direct Runtime Or Selected Fields

Added `tools/analyze_pkg_record_runtime_links.py` to connect parent-table
records to decrypted BAP evidence. The tool extracts target `0x80aa....`
records from `0x24`-stride parent tables, then reports:

- observed `0x0eb6ac38` runtime rows whose `root.3` compact kind matches the
  target low word;
- sparse selected-reference entries whose `entry.0` kind matches that low word;
- byte-aligned record-word hits in matching runtime row bodies;
- direct record-word matches against selected-reference slot/metadata values.

Black Garden run:

```sh
python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa94b7 \
  --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --ignore-word 0x00000004 --ignore-word 0x00000006 \
  --ignore-word 0x00000008 --ignore-word 0x0000000a \
  --ignore-word 0x00200000 --ignore-word 0x00200004 \
  --ignore-word 0x00200008
```

Result:

```text
records=3 target_tags=1 runtime_rows=257 selected_refs=95
tag=0x80aa94b7 kind=0x94b7 record_count=3
  runtime_rows=0
  selected_refs=0
  record_word_hits=none-in-runtime-bodies
  record_word_selected_hits=none-in-slot-or-metadata
```

Control run for known observed runtime item kinds:

```sh
python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa954b --target-tag 0x80aa954f \
  --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --ignore-word 0x00000004 --ignore-word 0x00000006 \
  --ignore-word 0x00000008 --ignore-word 0x0000000a \
  --ignore-word 0x00200000 --ignore-word 0x00200004 \
  --ignore-word 0x00200007 --ignore-word 0x00200009
```

Control result summary:

```text
0x954b: runtime_rows=6, selected_refs=2, tails=0xfffb
       selected refs slot/meta: 58 / 1,106,- and 59 / 1,109,-
0x954f: runtime_rows=2, selected_refs=1, tails=0xfffb
       selected ref slot/meta: 45 / 1,103,-
```

After filtering generic small words and `0x0020000x` record flags, the
distinctive `0x954b`/`0x954f` parent-record words do not appear in matching
runtime row bodies, and none match selected-reference slot or metadata values.
The unfiltered run only found low-information hits such as `0x00000006`,
`0x00000032`, and `0x00200000`.

Interpretation: even for known observed compact kinds that live under an
`0x80801ab5` parent table, parent-record columns are not copied directly into
the runtime row body or sparse selected-reference metadata. For Black Garden,
that means the three `0x80aa94b7` parent records remain a real package-side
lead, but not a direct recipe for constructing `0x0eb6ac38` or `eb4b8439`
fields. The next mapping step should look for the client-side materialization
path from parent-table record to runtime/quest state, or for an active Black
Garden capture, rather than pushing those record words as selected metadata.

## Addendum: All-Durable-Capture Parent-Record Link Check

Extended `tools/analyze_pkg_record_runtime_links.py` with two reproducibility
options:

- `--traffic-root <dir>` recursively adds every `decrypted_bap.jsonl` under a
  capture root.
- `--ignore-small-word-max <n>` suppresses generic tiny record constants during
  record-word hit checks.

Re-ran the Black Garden parent-table candidate across every durable decrypted
BAP capture:

```sh
python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa94b6 --target-tag 0x80aa94b7 \
  --target-tag 0x80aa94b8 --target-tag 0x80aa94b9 \
  --traffic-root captures/ps3/traffic \
  --ignore-small-word-max 0xff \
  --max-rows 2
```

Summary:

```text
records=12 target_tags=4 jsonl_paths=22 runtime_rows=625 selected_refs=113
0x94b6: runtime_rows=0 selected_refs=0
0x94b7: runtime_rows=0 selected_refs=0
0x94b8: runtime_rows=0 selected_refs=0
0x94b9: runtime_rows=0 selected_refs=0
```

The calibrated control over observed `0x80801ab5` child kinds:

```sh
python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa954b --target-tag 0x80aa954f \
  --traffic-root captures/ps3/traffic \
  --ignore-word 0x00200000 --ignore-word 0x00200004 \
  --ignore-word 0x00200008 \
  --ignore-small-word-max 0xff \
  --max-rows 2
```

Summary:

```text
records=8 target_tags=2 jsonl_paths=22 runtime_rows=625 selected_refs=113
0x954b: runtime_rows=15 selected_refs=2 tails=0xfffb
0x954f: runtime_rows=2 selected_refs=1 tails=0xfffb
record_word_hits=none-in-runtime-bodies
record_word_selected_hits=none-in-slot-or-metadata
```

Interpretation: the absence of `0x94b7` is now full-durable-corpus evidence,
not just a June 16 comparison. The control proves the tool sees real runtime
rows and sparse selected refs for observed `0x80801ab5` child kinds, while the
filtered record-word check still finds no distinctive parent-record fields
copied into runtime row bodies or selected-reference slot/metadata values.
This keeps `0x80aa94b7` as a package-side candidate that lacks observed
materialized runtime state; it still does not provide a direct wire recipe.

## Addendum: Observed Quest Parent-Class Contrast

Rechecked whether observed active quest runtime kinds use the same
`0x80801ab5` record-table parent class as the Black Garden package lead.

Command over the local quest-analysis extracts:

```sh
python3 tools/scan_pkg_row_refs.py .d1/quest-analysis \
  --target 0x80aa98f3 --target 0x80aa98b5 \
  --target 0x80aa98ba --target 0x80aa98c1 \
  --target 0x80aa972c --target 0x80aa9775 \
  --target 0x80aa97c2 --target 0x80aa9887 \
  --target 0x80aa94b7 --max-offsets 16
```

Output summary:

- `0x80aa94b7` appears as a filename tag in the Black Garden child-row extracts
  and as three payload references in
  `80aa94a3_ref-80801ab5_type-10_subtype-00.bin`.
- Observed active quest support tags `0x80aa98b5`, `0x80aa98ba`,
  `0x80aa98c1`, and `0x80aa98f3` appear together in
  `80aa9895_ref-80801b37_type-10_subtype-00.bin`, a flat-list parent rather
  than the `0x80801ab5` record-table class.
- `0x80aa972c` appears in
  `80aa9701_ref-8080080a_type-10_subtype-00.bin`, not under
  `0x80801ab5`.
- In this extract set, `0x80aa9775`, `0x80aa97c2`, and `0x80aa9887` have
  child rows but no parent-reference hits matching the Black Garden
  `0x80801ab5` shape.

Merged-row check:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/runlogs/black-garden-jade-package-20260618/rows-combined \
  .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  .d1/runlogs/black-garden-jade-package-20260618/observed-rows \
  --target 0x80aa98f3 --target 0x80aa98b5 \
  --target 0x80aa98ba --target 0x80aa98c1 \
  --target 0x80aa972c --target 0x80aa9775 \
  --target 0x80aa97c2 --target 0x80aa9887 \
  --target 0x80aa94b7 --max-offsets 16
```

This again finds `0x80aa94b7` referenced from
`80aa94a3_ref-80801ab5_type-10_subtype-00.bin`, while observed active quest
support rows appear as extracted child rows (`0x80aa9775`, `0x80aa97c2`,
`0x80aa9887`, `0x80aa98ba`, `0x80aa98c1`, `0x80aa98f3`) without a matching
`0x80801ab5` parent-table reference in that merged row set.

Interpretation: this does not disprove `0x80aa94b7` as a Black Garden package
row; it strengthens that package-side link. It does weaken the assumption that
the low word `0x94b7` should be pushed directly as a selected-character active
quest row. The package parent path for known active quest runtime rows in the
current extracts is flat-list or other parent classes, while the Black Garden
lead is a three-record entry in an `0x80801ab5` table. Future package work
should follow the materialization path from that table to a selected-character
active quest row, not repeat direct `0x94b7/0x188f` pushes.

## Addendum: Weaker `0x8e07` Candidate Check

Re-ran the existing support-row and tail-selector helpers to compare
`0x94b7` against the weaker Black Garden-family package hit `0x8e07`:

```sh
python3 tools/analyze_quest_tail_selectors.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --candidate-kind 0x94b7 \
  --candidate-kind 0x8e07 \
  --candidate-kind 0x80dd \
  --candidate-kind 0x8447 \
  --candidate-kind 0x8920
```

Result:

- `0x94b7` resolves to support row `0x80aa94b7/ref=0x80801b4c`, len
  `0x25a`, fixed family words `w0c=0x000001da` and `w70=0x000001da`, and the
  same two-part diagnostic tail candidate `0x188f`.
- `0x8e07` resolves to `0x80aa8e07/ref=0x80801b4c`, len `0x1da`, but its
  fixed words are `w0c=0x0000014a`, `w70=0x00000000`, and it has no two-part
  tail candidate. Its only direct `0x01da` hit is at payload offset `0x0`.
- Black Garden low-word candidates from string/presentation rows (`0x80dd`,
  `0x8447`, `0x8920`) have no support rows in this candidate corpus.

Parent-table checks also keep the candidates in different classes:
`0x80aa94b7` appears as a three-record group in
`0x80aa94a3/ref=0x80801ab5`; `0x80aa8e07` is only referenced by tiny parent
`0x80aa8df6/ref=0x80801c40` alongside `0x80aa8e16` and `0x80aad2af`.
Across the two June 16 BAP captures, `0x94b7`, its siblings
`0x94b6/0x94b8/0x94b9`, and `0x8e07` have zero observed runtime rows and zero
sparse selected refs.

Interpretation: `0x8e07` should stay documented as a weak package/activity
family hit, not as the next active-quest runtime candidate. The strongest
package-side Black Garden lead remains `0x80aa94b7`, but the live UI negatives
mean the missing piece is the client materialization/state relation, not
another direct push of the same cloned `0x94b7/0x188f` row.

## Addendum: All `0x80aa94a3` Child Tail Candidates

Re-ran the tail-selector helper against the extracted child-row directory for
the full `0x80aa94b6..94c6` group:

```sh
python3 tools/analyze_quest_tail_selectors.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --candidate-kind 0x94b6 --candidate-kind 0x94b7 \
  --candidate-kind 0x94b8 --candidate-kind 0x94b9 \
  --candidate-kind 0x94ba --candidate-kind 0x94bb \
  --candidate-kind 0x94bc --candidate-kind 0x94bd \
  --candidate-kind 0x94be --candidate-kind 0x94bf \
  --candidate-kind 0x94c0 --candidate-kind 0x94c1 \
  --candidate-kind 0x94c2 --candidate-kind 0x94c3 \
  --candidate-kind 0x94c4 --candidate-kind 0x94c5 \
  --candidate-kind 0x94c6
```

Result:

- `0x94b7` remains the only child with Black Garden family words:
  `w0c=0x000001da`, `w70=0x000001da`, and tail candidate `0x188f`.
- Other two-part children have diagnostic tail candidates but different
  family words: `0x94b9 -> 0x0e0f` (`0x0132`), `0x94ba -> 0x100d`
  (`0x0176`), `0x94bb -> 0x110e` (`0x018c`), `0x94bc -> 0x1f0e`
  (`0x026c`), and `0x94c5 -> 0x0a0a` (`0x00d4`).
- The one-part or three-part siblings have no diagnostic tail candidate under
  the current two-part relation and also carry non-Black-Garden family words.

Interpretation: this closes the obvious adjacent-child guess. Testing
`0x94b9`, `0x94ba`, `0x94bb`, `0x94bc`, or `0x94c5` as Black Garden would be
less grounded than the already-failed `0x94b7` direct push because their fixed
family words do not match `0x01da`.

## Addendum: Quest Support Mapping Synthesis

Added `tools/analyze_quest_support_mapping.py` to join the previously separate
views:

- selected-character `eb4b8439.root.0.3.1` refs,
- `0x0eb6ac38` runtime rows and tail selectors,
- extracted `0x80aa....` support child rows,
- extracted support parent-table membership.

Focused command:

```sh
python3 tools/analyze_quest_support_mapping.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/observed-rows \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --candidate-kind 0x94b7 \
  --kind 0x972c --kind 0x9775 --kind 0x97c2 --kind 0x9887 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3
```

High-signal rows:

- `0x94b7`: label `Black Garden package candidate; live-negative/Jade Rabbit`;
  selected refs `-`; runtime rows `-`; support row
  `0x80aa94b7/ref=0x80801b4c/len=0x25a`, `w04=2`,
  `w0c=0x000001da`, `w70=0x000001da`, tail candidate `0x188f`;
  parent membership is three records under `0x80aa94a3/ref=0x80801ab5` at
  offsets `0x16c`, `0x190`, and `0x1b4`.
- `0x98b5`: selected slot `278`, metadata `-/61/-`; one runtime row, tail
  `0x1b3b`; support row `0x80aa98b5/ref=0x80801b4c/len=0x198`,
  `w0c/w70=0x00000118`; flat parent `0x80aa9895/ref=0x80801b37` index
  `16/81`.
- `0x98ba`: selected slot `278`, later full metadata `1/100/2`; two runtime
  rows, tail `0x1b6b`; support row `0x80aa98ba/ref=0x80801b4c/len=0x198`,
  `w0c/w70=0x00000118`; flat parent `0x80aa9895` index `21/81`.
- `0x98c1`: selected slot `280`, later full metadata `1/90/0`; two runtime
  rows, tail `0x1ba3`; support row `0x80aa98c1/ref=0x80801b4c/len=0x198`,
  `w0c/w70=0x00000118`; flat parent `0x80aa9895` index `28/81`.
- `0x98f3`: selected slot `283`, later full metadata `1/93/0`; two runtime
  rows, tail `0x1d8b`; support row `0x80aa98f3/ref=0x80801b4c/len=0x2c2`,
  `w04=2`, `w0c/w70=0x00000242`, tail candidate `0x1d8b`; flat parent
  `0x80aa9895` index `78/81`.

Interpretation: this does not solve the Black Garden runtime identity. It does
make the negative sharper: the best package-side Black Garden candidate has a
good support child row and a plausible tail candidate, but it lacks the two
things every observed active quest support kind in this table has: selected
refs and runtime rows. It also sits under the `0x80aa94a3` `0x80801ab5`
record table, while observed active `0x98xx` support rows sit under flat
parent `0x80aa9895/ref=0x80801b37`. The next useful package path is following
the `0x80aa94a3` materialization relation into an observed active-quest
support row, not repeating a direct cloned `0x94b7/0x188f` push.

Verification:

- `python3 -m py_compile tools/analyze_quest_support_mapping.py`
- `git diff --check`

## Addendum: Compact Localized Name Hit Summary

Added `tools/summarize_localized_query_hits.py` to summarize saved QuickTag
`find_localized_values` output. This keeps the package-name evidence usable in
notes without pasting hundreds of repeated localized-string rows.

Quest-cluster command:

```sh
python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/quest-localized-cluster-20260618/find-localized-values.txt \
  --query "Nothing Left but the Fall" --query "The Last Array" \
  --query "Patrols 101" --query "A Lay of the Land" \
  --query "Legend of the Titan" --query "Front Lines" \
  --query "Path of the Striker" --query "Slay Enemies" \
  --query "Bounty Hunter" --query "Complete a Bounty" \
  --query "Against the Hive" --query "The Dark Beyond" \
  --query "Gloves of the Jade Rabbit" --max-examples 3
```

High-signal package-name results:

- `The Last Array`: 3 hits, hashes `0x76211e37` and `0x1cd146de`;
  representative rows `0x80a615e4@0x34` and `0x80a5e1b5@0x69fc`.
- `A Lay of the Land`: 2 hits, hash `0xe414fc74`; rows
  `0x80a60531@0x34` and `0x80a5e9a5@0x84`.
- `Complete a Bounty`: 1 hit, hash `0x5363dcee`; row
  `0x80a6048f@0x34`.
- `The Dark Beyond`: 9 hits, hashes `0x4a6b8e46` and `0x42393807`;
  representative rows `0x80a61604@0x34`, `0x80a584a5@0x50`, and
  `0x80a5e1b5@0x5964`.
- The visible title strings `Nothing Left but the Fall`, `Patrols 101`,
  `Legend of the Titan`, `Path of the Striker`, `Bounty Hunter`, and
  `Against the Hive` each have 399 hits under shared hash `0x9b331752`; this
  confirms package-backed text presence but remains too bank/container-broad
  for one-to-one runtime-kind mapping.
- `Gloves of the Jade Rabbit`: 0 exact hits in this saved lookup, reinforcing
  that the failed `0x94b7` live card's objective text is not explained by a
  direct localized string row on the candidate support child.

Black Garden command:

```sh
python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/find-localized-values-quests-20260618.txt \
  --query "Restoration" --query "The Dark Beyond" \
  --query "The Black Garden" --query "Nothing Left but the Fall" \
  --max-examples 4
```

Result: `The Black Garden` has 3 hits: row `0x80a616cb@0x34` with title hash
`0x8639835c`, and global table `0x80a5e1b5@0x6c60` with hash `0x55f93db5`.
This is now the clearest compact package-name evidence for the readable Black
Garden title.

Interpretation: the readable package-name side is substantially clearer, but
this still does not satisfy the full "map quest IDs to readable package
names" deliverable for Black Garden. The observed active quest runtime kinds
can be tied to rendered Quest UI text and package-localized strings, while
Black Garden is currently only a package-side readable title/support-row lead.
The missing proof remains the active selected-character runtime kind/body/tail
and selected-reference metadata for a real Black Garden quest row.

## Addendum: Corrected Support-Mapping Rerun

Reran `tools/analyze_quest_support_mapping.py` with the merged Black
Garden/Jade package row extract, so the `support_row` column includes both the
Black Garden candidate and observed active controls:

```sh
python3 tools/analyze_quest_support_mapping.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --candidate-kind 0x94b7 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 --kind 0x972c \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618
```

Result:

- `0x94b7` still has no selected refs and no runtime rows. Its support row is
  `0x80aa94b7/ref=0x80801b4c`, len `0x25a`, `w04=2`,
  `w0c/w70=0x000001da`, tail candidate `0x188f`, and it appears in three
  record-table memberships under `0x80aa94a3/ref=0x80801ab5`.
- Active controls still have runtime/selected evidence:
  `0x98b5` tail `0x1b3b`, `0x98ba` tail `0x1b6b`,
  `0x98c1` tail `0x1ba3`, `0x98f3` tail `0x1d8b`, and `0x972c` tail
  `0x0d93`.
- Observed `0x98b5`/`0x98ba`/`0x98c1`/`0x98f3` package support rows use the
  active flat-list parent `0x80aa9895/ref=0x80801b37`. The `0x94b7`
  candidate remains under the `0x80801ab5` record-table parent.

Interpretation: no new runtime identity candidate surfaced. The corrected
command strengthens the existing blocker: direct `0x94b7/0x188f` active-quest
pushes are not worth repeating without either a decoded materialization path
from `0x80aa94a3` or a capture where Black Garden is genuinely active.

## Addendum: Support-Row Static String Walk Depth Check

Ran Docker-backed QuickTag `static_item_name` against the hard-linked merged
package mirror for observed active support tags and the Black Garden
candidate:

```sh
./static_item_name /packages \
  0x80aa98ba 0x80aa9775 0x80aa98c1 0x80aa97c2 \
  0x80aa972c 0x80aa98f3 0x80aa9887 0x80aa94b7 \
  --depth <0|1|2|3>
```

Depth `0` and `1` emitted zero localized string rows for all eight tags.
Depth `2` did not reach any quest-card title or objective strings:

- `0x80aa98ba`, `0x80aa98c1`, and `0x80aa98f3` reached only generic
  inventory/economy strings such as `Space Bucks` and `Light`.
- `0x80aa9775` reached broad blank/location/control strings such as blank
  space, `Mars`, `Ishtar Sink, Venus`, `Ride Sparrow`, `Flip Sparrow`, weapon
  type labels, and `Hard`.
- `0x80aa97c2`, `0x80aa972c`, `0x80aa9887`, and `0x80aa94b7` emitted no
  localized rows at depth `2`.

Depth `3` is too broad for quest-name mapping. For example, starting from
`0x80aa9775` walks into large shared graphs with dozens of Black Garden
dialogue strings even though the accepted UI card for slot `279` renders
`Patrols 101 / A Lay of the Land`. Treat depth-3 localized hits as shared
content reachability, not a one-to-one runtime-kind-to-readable-title bridge.

Interpretation: QuickTag graph walking still does not directly map the active
`0x97xx/0x98xx` runtime support tags to their Quest UI names, and it does not
explain the failed `0x94b7` row's `Gloves of the Jade Rabbit` objective text.
The strongest package-readable mapping remains exact localized-title lookup
plus live UI rendering for observed active rows; Black Garden remains
package-side only until the active runtime row/materialization path is found.

## Addendum: Broader Exact-Reference Bridge Negative

Ran one more exact-reference scan over the broader extracted package workspace,
combining destination-unlock rows, Black Garden rows, known title rows, support
parents, and runtime-support child extracts:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/runlogs/destination-unlock .d1/quest-analysis \
  --target 0x000001da --target 0x01da0000 \
  --target 0x80a616cb --target 0x80a5e1b5 \
  --target 0x55f93db5 --target 0x679f807e --target 0x8639835c \
  --target 0x80d00005 --target 0x80d000a4 \
  --target 0x80aa94b7 --target 0x80aa9895 \
  --target 0x80aa98f3 --target 0x80aa98b5 \
  --max-offsets 4
```

Result summary:

- `scanned_files=1247`, `targets=13`, `hit_files=56`.
- Observed active runtime support remains isolated under
  `0x80aa9895/ref=0x80801b37`, which contains active tags such as
  `0x80aa98b5` at offset `0xc0` and `0x80aa98f3` at offset `0x1b8`.
- Black Garden package identity remains split across known presentation and
  support rows: `0x80aa94b7` has `0x000001da` at offsets `0x0c` and `0x70`;
  `0x80a616cb` carries title hash `0x8639835c`; `0x80a5e1b5` carries the
  canonical `0x55f93db5`/`0x679f807e` title/description pair; Mars activity
  rows remain separate.
- No scanned row contains a bridge between the Black Garden title/activity
  anchors or `0x80aa94b7` and the observed active runtime-support parent
  `0x80aa9895`/active tags `0x80aa98b5`/`0x80aa98f3`.

Interpretation: this does not disprove `0x80aa94b7` as the best package-side
Black Garden support child, but it closes the "one more exact 32-bit reference
will connect it to the active quest-support parent" path for the current
extracted corpus. The remaining proof still needs the real runtime row/body
materialization path or an active Black Garden capture.

## Addendum: Aligned Short-Word Bridge Negative

Ran a follow-up package scan for aligned 16-bit low-word evidence after the
32-bit exact-reference scan, because some package tables store low words or
family IDs rather than full tags. The scan was restricted to extracted
package/table rows in:

- `.d1/runlogs/destination-unlock`
- `.d1/quest-analysis`
- `.d1/runlogs/black-garden-jade-package-20260618/rows-merged`

The search targets were the low words for the Black Garden support child and
parent (`0x94b7`, `0x94a3`), active support tags and parent (`0x98f3`,
`0x98b5`, `0x98ba`, `0x98c1`, `0x9895`), families (`0x01da`, `0x0118`,
`0x0242`), and title/string lows (`0x16cb`, `0xe1b5`, `0x80dd`).

Result: the unrestricted short-word scan was very noisy in large payload rows.
After tightening to aligned 16-bit offsets and package-like row classes, no
credible bridge emerged. The only candidate worth manual inspection was:

```text
.d1/quest-analysis/black-garden-broader-row-hits-20260618/
  80a5fa9a_ref-8080189f_type-10_subtype-00.bin
```

Manual xxd around the hits showed the apparent Black Garden family hit at
offset `0x304` is part of a hash/ordinal sequence:

```text
00000300: b2415668 01da0000 b241566b 01db0000
```

The apparent active `0x98f3` hit at offset `0x14c2` is the low half of a hash
word, not a tag reference:

```text
000014c0: 61f298f3 04600000 40442357 04610000
```

Interpretation: the current extracted package corpus still has no credible
16-bit or 32-bit reference bridge from Black Garden title/activity/support
evidence to the observed active runtime support class. The next Black Garden
proof needs either the decoded materialization path or a capture with the
quest genuinely active.

## Addendum: Parent Record Column Join Check

Added `tools/analyze_pkg_parent_record_columns.py` as a column-visible
companion to the runtime-link and support-mapping helpers. The tool keeps the
full `0x24`-byte parent-table record words visible, groups by parent/group
offset, and joins each child tag to extracted `0x80801b4c` support-row fixed
words plus runtime and sparse selected-reference counts from decrypted BAP
captures.

Focused command:

```sh
python3 tools/analyze_pkg_parent_record_columns.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --support-row-dir .d1/runlogs/item-kind-probes/pkg-extract-observed-compact-tags \
  --support-row-dir .d1/runlogs/destination-unlock/pkg-extract-moon-high-20260617 \
  --traffic-root captures/ps3/traffic \
  --target-kind 0x94b7 --target-kind 0x954b --target-kind 0x954f \
  --show-all
```

Result summary:

- Parsed `132` parent-table records, `51` support rows, and `22` durable
  decrypted BAP captures. The BAP corpus contained `68` observed runtime kinds
  and `45` observed sparse selected-reference kinds.
- Control parent `0x80aa9530/ref=0x80801ab5` keeps observed `0x954b` and
  `0x954f` entries in a 64-record group at `0x2d0`. `0x954b` has `15`
  runtime rows and `2` sparse selected refs; `0x954f` has `2` runtime rows
  and `1` sparse selected ref. Both use one-part `0x80801b4c` support rows,
  and their record groups include the four `word7` states
  `0x00200009`, `0x00200007`, `0x00200004`, and `0x00200000`.
- Black Garden parent `0x80aa94a3/ref=0x80801ab5` has a 60-record group at
  `0x100`; its `word7` states are only `0x00200008`, `0x00200004`, and
  `0x00200000`. Candidate `0x94b7` appears in three records and has support
  row `0x80aa94b7/ref=0x80801b4c`, len `0x25a`, `w04=2`,
  `w0c/w70=0x000001da`, `w34=0x01600002`, `w48=0x01b00007`, and diagnostic
  tail `0x188f`.
- Across the same durable capture corpus, `0x94b7` still has zero runtime rows
  and zero sparse selected refs.

Interpretation: the check strengthens the distinction between package-only
Black Garden evidence and observed materialized state. The same parent-table
class can contain real runtime compact kinds (`0x954b`/`0x954f`), but the
Black Garden `0x94b7` record group still has no durable BAP materialization.
This keeps `0x94b7` as a package-side materialization-path clue, not a
completed active-quest runtime selector.

## Addendum: Workspace-Wide Black Garden Anchor Recheck

Re-ran a broader exact-reference scan over the extracted package workspace to
make sure the current negative was not an artifact of using only the smaller
destination-unlock row corpus:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/quest-analysis \
  .d1/runlogs/black-garden-jade-package-20260618 \
  .d1/runlogs/destination-unlock \
  --target 0x000001da --target 0x01da0000 \
  --target 0x80a616cb --target 0x55f93db5 \
  --target 0x679f807e --target 0x8639835c \
  --target 0x80d00005 --target 0x80d000a4 \
  --target 0x80aa94b7 --target 0x80aa9895 \
  --target 0x80aa98f3 --max-offsets 4
```

Result: `scanned_files=1274`, `targets=11`, `hit_files=57`.

The hits still split by role:

- Black Garden title/family rows:
  `0x80a616cb`, `0x80a5e1b5`, `0x80a61334`, `0x80a61346`,
  `0x80a61769`, and related `0x80803484` title rows.
- Black Garden package-support lead:
  `0x80aa94b7/ref=0x80801b4c`, with `0x000001da` at offsets `0x0c`
  and `0x70`, and parent-table refs from `0x80aa94a3`.
- Observed active support path:
  `0x80aa9895/ref=0x80801b37`, carrying `0x80aa98f3` at offset
  `0x1b8`.

No scanned row contains a credible exact bridge between the Black Garden
title/activity/support anchors and the observed active support parent
`0x80aa9895` or active runtime tag `0x80aa98f3`. The broader rows with
`0x01da` hits, such as `0x80aa8e07`, `0x80d001d8`, and `0x80d001da`, remain
activity/support-family evidence rather than observed selected-character
runtime selectors.

## Addendum: Docker QuickTag Recheck From 0x94b7

Re-ran the Docker-backed Linux QuickTag examples against the hard-linked merged
package mirror after the parent/runtime-link checks, using the saved raw lookup
output for deterministic summaries:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1:/repo \
  -w /repo \
  -e LD_LIBRARY_PATH=/repo/.d1/quicktag-src/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/quicktag-src/target-linux-amd64/debug/examples/find_localized_values \
  /repo/.d1/runlogs/pkg-merged-packages-hard \
  "The Black Garden" "Nothing Left but the Fall" "The Last Array" \
  "A Lay of the Land" "The Dark Beyond" "Gloves of the Jade Rabbit" \
  > .d1/runlogs/black-garden-localized-lookup-20260619.txt

python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/black-garden-localized-lookup-20260619.txt \
  --max-examples 6
```

Summary:

- `The Black Garden`: 3 hits, including
  `0x80a616cb@0x34/0x8639835c` and
  `0x80a5e1b5@0x6c60/0x55f93db5`.
- `Gloves of the Jade Rabbit`: 0 hits.
- `The Last Array`: 3 hits, including `0x80a615e4@0x34/0x76211e37`.
- `A Lay of the Land`: 2 hits, including `0x80a60531@0x34/0xe414fc74`.
- `The Dark Beyond`: 9 hits, including `0x80a61604@0x34/0x4a6b8e46`.
- `Nothing Left but the Fall`: 399 hits, all using hash `0x9b331752`.

Then ran the support-row graph walk from the Black Garden candidate:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1:/repo \
  -w /repo \
  -e LD_LIBRARY_PATH=/repo/.d1/quicktag-src/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/quicktag-src/target-linux-amd64/debug/examples/static_item_name \
  /repo/.d1/runlogs/pkg-merged-packages-hard \
  0x80aa94b7 \
  --depth 3 \
  > .d1/runlogs/black-garden-static-94b7-depth3-20260619.txt
```

The saved walk has `10987` lines and `emitted_string_rows=591`, but no matches
for `The Black Garden`, `0x8639835c`, or `0x55f93db5`. The localized output is
a broad shared-content graph with generic destination/UI rows such as `Phobos`,
`Dreadnaught, Rings of Saturn`, `Ishtar Sink, Venus`, `Meridian Bay, Mars`,
`Space Bucks`, `Quest: Disciples of Crota`, `The Devils' Lair`,
`Court of Oryx`, `Detain`, `The First Curse`, and `Skyburner Keep`.

Interpretation: `0x80aa94b7` remains the best package-side support child for
Black Garden's `0x01da` family word, but even a depth-3 static graph walk does
not bridge that support child to the readable Black Garden title rows or title
hashes. This is another negative for direct package-graph mapping and does not
provide a new live active-quest tuple to push.

## Addendum: Title-Side Quest Step Graph Recheck

Ran the Docker-backed QuickTag graph walk in the opposite direction, starting
from the readable Black Garden title row instead of the support-row candidate:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1:/repo \
  -w /repo \
  -e LD_LIBRARY_PATH=/repo/.d1/quicktag-src/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/quicktag-src/target-linux-amd64/debug/examples/static_item_name \
  /repo/.d1/runlogs/pkg-merged-packages-hard \
  0x80a616cb \
  --depth 2
```

The row itself is a real Quest-step presentation row:

- `0x80a616cb/ref=0x80803484`, title hash `0x8639835c`,
  localized title `The Black Garden`.
- Offset `0x3c` resolves to `Quest Step`/`Quest`.
- Offsets `0x30`, `0x40`, `0x48`, and `0xa0` carry family word
  `0x01da0000`.

The depth-2 title-side walk also exposes the readable Black Garden quest-chain
family under the same `0x01da0000` word, including rows such as:

- `0x80a616c5` `The Awoken`
- `0x80a61643` `A Stranger's Call`
- `0x80a6058e` `Eye of a Gatelord`
- `0x80a6058f` `A Key Awaits`
- `0x80a60590` `Exclusion Zone`
- `0x80a616c9` `The Garden's Spire`
- `0x80a616cb` `The Black Garden`

Then filtered a depth-3 title-side graph for the candidate and observed
runtime-support tag ranges:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1:/repo \
  -w /repo \
  -e LD_LIBRARY_PATH=/repo/.d1/quicktag-src/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/quicktag-src/target-linux-amd64/debug/examples/static_item_name \
  /repo/.d1/runlogs/pkg-merged-packages-hard \
  0x80a616cb \
  --depth 3 |
  rg "80aa94|80aa98|80aa97|80aa96|80aa95|80aa8e07|0x94b7|0x98f3|0x972c"
```

Result: the filter produced no runtime-support hits after QuickTag scanned
`903390` tags. A separate exact co-occurrence scan over the extracted
`.d1/quest-analysis`, `.d1/runlogs/black-garden-jade-package-20260618`, and
`.d1/runlogs/destination-unlock` row corpora also found
`cooccurrence_rows=0` when requiring any readable title row/tag/hash/family
anchor and any active or candidate support tag in the same row.

Interpretation: the package-readable side is now stronger, not weaker:
`The Black Garden` is definitely a Quest-step row in family `0x01da`, and the
title graph exposes the surrounding Black Garden quest chain. The unresolved
piece is still the materialization bridge from those `0x80a....` presentation
rows to a selected-character `0x0eb6ac38` runtime kind/body/tail. The depth-3
title graph does not reach `0x80aa94b7`, `0x80aa98f3`, or the other observed
active support tags, so this still does not provide a corrected live
Black Garden active-quest tuple.

## Addendum: Recursive Quest-Support Synthesis Check

Updated `tools/analyze_quest_support_mapping.py` with `--traffic-root`, then
reran the synthesis table across the recursive durable capture corpus instead
of only the two June 16 focus captures:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --kind 0x94b7 --kind 0x98f3 --kind 0x98b5 --kind 0x98ba \
  --kind 0x98c1 --kind 0x972c --kind 0x9887
```

Result: the wider synthesis still reports no selected refs and no runtime rows
for `0x94b7`. It does preserve the package evidence:
`0x80aa94b7/ref=0x80801b4c`, `w0c/w70=0x000001da`, tail candidate `0x188f`,
and three parent-table records under `0x80aa94a3/ref=0x80801ab5`. Observed
active controls still carry selected/runtime evidence and, for the `0x98xx`
controls, flat-list parent membership under `0x80aa9895/ref=0x80801b37`.

Interpretation: this makes the "no active Black Garden runtime identity in the
durable corpus" claim easier to reproduce, but it does not change the
deliverable status. The Black Garden readable/package mapping is strong; the
live selected-character runtime kind/body/tail remains unresolved.

## Addendum: Focused Support-Child Row Recheck

Added `--kind` and `--tag` filters to
`tools/analyze_pkg_support_child_rows.py` so focused support-child comparisons
do not dump the full extracted row directories.

Verification:

```sh
python3 -m py_compile tools/analyze_pkg_support_child_rows.py
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --kind 0x94b7 --kind 0x98b5 --kind 0x98ba --kind 0x98c1 \
  --kind 0x98f3 --kind 0x972c --kind 0x9887 \
  --target 0x55f93db5 --target 0x679f807e --target 0x8639835c \
  --target 0x000001da --target 0x000001ec \
  --target 0x00000242 --target 0x00000118
```

Focused result:

- `0x80aa94b7/ref=0x80801b4c` remains the Black Garden support lead:
  len `0x25a`, `w04=2`, `w0c/w70=0x000001da`, diagnostic tail
  `0x188f`, and exact `0x000001da` hits only at offsets `0x0c` and `0x70`.
- Observed active support rows `0x80aa98b5`, `0x80aa98ba`, and
  `0x80aa98c1` remain the one-part `0x80801b4c` family with
  `w0c/w70=0x00000118`; `0x80aa98f3` remains the two-part family with
  `w0c/w70=0x00000242` and tail candidate `0x1d8b`.
- None of the focused support rows contains Black Garden title hashes
  `0x55f93db5`, `0x679f807e`, or `0x8639835c`, and none contains the captured
  known-title family word `0x000001ec`.

Sibling-filter rerun over
`.d1/quest-analysis/black-garden-94a3-child-rows-20260618` keeps the same
contrast: `0x94b7` is the only inspected `0x94a3` child with fixed
`0x000001da` family hits; adjacent siblings have other family words
(`0x008e`, `0x027e`, `0x0132`, `0x0176`, `0x018c`, `0x026c`, `0x00d4`) and no
Black Garden title/hash/activity hits.

Interpretation: this makes the support-child negative easier to reproduce but
does not change the state of the quest deliverables. The package-side readable
mapping is solid, and `0x94b7` is still the best Black Garden support-row
candidate, but the selected-character runtime compact kind/body/tail and
selected-reference metadata needed for a live Black Garden Quest card remain
unresolved.

## Addendum: Quest-Support Parent Membership De-Dupe

Tightened `tools/analyze_quest_support_mapping.py` so parent-table memberships
are de-duplicated by parent tag/ref/kind/shape/detail. The same extracted
parent rows can exist in multiple `.d1` row directories, and the previous
synthesis output could show artificial `+N` suffixes for duplicate
memberships. This was only presentation noise, but it made the Black Garden
candidate row harder to read.

Verification:

```sh
python3 -m py_compile tools/analyze_quest_support_mapping.py
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/observed-rows \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --parent-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --candidate-kind 0x94b7 --candidate-kind 0x98b5 \
  --candidate-kind 0x98ba --candidate-kind 0x98c1 \
  --candidate-kind 0x98f3 --candidate-kind 0x972c \
  --candidate-kind 0x9887
```

The `0x94b7` row now reports exactly the three `0x80aa94a3/ref=0x80801ab5`
record memberships:

```text
offset=0x16c words=0000000f/0000007c/00000008/0000ffff/00000006
offset=0x190 words=0000008c/00000133/0000003a/0000ffff/00000008
offset=0x1b4 words=000001c0/00000133/0000003a/0000ffff/0000000a
```

The semantic result is unchanged: `0x94b7` still has no selected refs and no
runtime rows anywhere under `captures/ps3/traffic`, while observed active
quest controls retain selected/runtime evidence and, for the `0x98xx` rows,
flat-parent membership under `0x80aa9895/ref=0x80801b37`.

## Addendum: Recursive Runtime False-Lead Check

Extended `tools/summarize_runtime_rows.py` with `--traffic-root`, matching the
newer recursive corpus scanners.

Verification:

```sh
python3 -m py_compile tools/summarize_runtime_rows.py
python3 tools/summarize_runtime_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x94b7 --kind 0x94f5 --kind 0x954b \
  --kind 0x954f --kind 0x95ba --kind 0x8e07 \
  --group-by-kind-tail
python3 tools/summarize_runtime_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x94b7 --length 155
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --kind 0x94b7 --kind 0x94f5 --kind 0x954b \
  --kind 0x954f --kind 0x95ba --kind 0x8e07 \
  --target 0x000001da --target 0x55f93db5 \
  --target 0x679f807e --target 0x8639835c
```

Runtime result:

```text
0x94b7: no rows
0x8e07: no rows
0x94f5: tail16=0xfffb len=155 rows=18
0x954b: tail16=0xfffb len=155 rows=15
0x954f: tail16=0xfffb len=155 rows=2
0x95ba: tail16=0xfffb len=155 rows=11
```

Focused support-child scan result: only `0x80aa94b7/ref=0x80801b4c` appears
in the focused row set, with `w0c/w70=0x000001da` and tail candidate
`0x188f`. The runtime-observed nearby `0x94f5`, `0x954b`, `0x954f`, and
`0x95ba` rows have no support-child row in these extracts and no Black Garden
title/hash hits. Treat them as unrelated runtime noise, not adjacent Black
Garden active-quest candidates.

## Addendum: Immediate Support-Child Graph Scan

Rechecked the immediate child tags referenced by the observed active support
rows and by the Black Garden support lead. The focused tags were:

- active support children: `0x80aad68a`, `0x80aad6af`, `0x80aad6b1`,
  `0x80aad6b7`, `0x80aad714`, `0x80aad731`, and `0x80aac7ed`;
- Black Garden support children: `0x80aa94d1`, `0x80aa94d2`,
  `0x80aa94d3`, and `0x80aad57e`;
- their extracted `ref` rows where present, such as `0x80aa94e6`,
  `0x80aa94e7`, `0x80aa94e8`, `0x80aad57f`, `0x80aad72d`,
  `0x80aad730`, and `0x80aac7ee`.

Verification:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/quest-analysis/runtime-support-child-tags-20260618 \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  .d1/runlogs/destination-unlock/pkg-extract-98-family-children-20260617 \
  --target 0x9b331752 --target 0x76211e37 \
  --target 0xe414fc74 --target 0x4a6b8e46 \
  --target 0x8639835c --target 0x55f93db5 \
  --target 0x80a60565 --target 0x80a615e4 \
  --target 0x80a60531 --target 0x80a61604 \
  --target 0x80a616cb --target 0x80a5e1b5 \
  --target 0x80aa94b7 --target 0x80aa9895 \
  --target 0x80aa98f3 --target 0x80aa98ba \
  --target 0x80aa98b5 --target 0x000001da \
  --target 0x00000118 --target 0x00000242 \
  --max-offsets 16

python3 tools/analyze_pkg_support_child_rows.py \
  .d1/quest-analysis/runtime-support-child-tags-20260618 \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  .d1/runlogs/destination-unlock/pkg-extract-98-family-children-20260617 \
  --tag 0x80aad68a --tag 0x80aad6af --tag 0x80aad6b1 \
  --tag 0x80aad6b7 --tag 0x80aad714 --tag 0x80aa94d3 \
  --tag 0x80aad57e --tag 0x80aa94d1 --tag 0x80aa94d2 \
  --tag 0x80aad731 --tag 0x80aac7ed \
  --target 0x9b331752 --target 0x76211e37 \
  --target 0xe414fc74 --target 0x4a6b8e46 \
  --target 0x8639835c --target 0x55f93db5 \
  --target 0x000001da --target 0x00000118 \
  --target 0x00000242
```

Result:

- The immediate support-child rows do not contain the known readable title
  hashes, known title row tags, Black Garden title rows, active parent
  `0x80aa9895`, or observed active support tags.
- The short `type-20/subtype-09` identity-looking rows are only 12 bytes long:
  active rows such as `0x80aad6af`/`0x80aad6b1` carry `w04=0x00004105`,
  while active `0x80aad6b7`/`0x80aad714` carry `w04=0x0000410d`.
  Black Garden `0x80aad57e` also carries `w04=0x00004105`.
- The `type-20/subtype-01` rows distinguish local structure but not readable
  names: active shared `0x80aac7ed` has `w04=0x0000aae4`,
  active `0x80aad731` has `w04=0x0000aa6c`, and Black Garden
  `0x80aa94d1`/`0x80aa94d2` have `w04=0x0000aae4`/`0x0000090c`.
- The one Black Garden-specific family hit in this focused graph remains the
  original support row `0x80aa94b7` at offsets `0x0c` and `0x70`; broader
  family rows such as `0x80d001d8`/`0x80d001da` still do not co-occur with
  observed active parent/tag anchors.

Interpretation: the missing selected-character Black Garden runtime identity
is not in the immediate support-child/ref graph as an exact package reference.
The current split remains: readable Black Garden title/package rows are known,
`0x80aa94b7` remains the best package-side support lead, and observed active
quest support rows remain under `0x80aa9895`, but the bridge from package
support to live runtime kind/body/tail is still absent.

## Addendum: Rendered Active-Quest Title Bridge Control

Ran a narrower exact-reference scan that included the active Quest UI controls,
not only Black Garden. Targets included the observed active support parent and
support tags (`0x80aa9895`, `0x80aa98ba`, `0x80aa9775`, `0x80aa98c1`,
`0x80aa97c2`, `0x80aa972c`, `0x80aa98f3`, `0x80aa9887`) plus package rows
and title hashes for rendered objective/title strings (`The Last Array`,
`A Lay of the Land`, `The Dark Beyond`, and `Complete a Bounty`).

Verification:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  .d1/quest-analysis \
  --target 0x80aa9895 --target 0x80aa98ba \
  --target 0x80aa9775 --target 0x80aa98c1 \
  --target 0x80aa97c2 --target 0x80aa972c \
  --target 0x80aa98f3 --target 0x80aa9887 \
  --target 0x80a615e4 --target 0x80a60531 \
  --target 0x80a61604 --target 0x80a6048f \
  --target 0x76211e37 --target 0xe414fc74 \
  --target 0x4a6b8e46 --max-offsets 32
```

Result:

- Active package support remains local to support rows and parents:
  `0x80aa9895/ref=0x80801b37` references `0x80aa98ba` at offset `0xd4`,
  `0x80aa98c1` at `0xf0`, and `0x80aa98f3` at `0x1b8`; small parent
  `0x80aa9701/ref=0x8080080a` references Xander kind `0x80aa972c` at
  `0x50`.
- Known rendered title/objective package rows remain local to the title/global
  table side. `0x80a5e1cb/ref=0x808034c7` references rows for
  `Complete a Bounty` (`0x80a6048f`), `A Lay of the Land` (`0x80a60531`),
  `The Last Array` (`0x80a615e4`), and `The Dark Beyond`
  (`0x80a61604`).
- No scanned row co-contained an active support anchor and one of those known
  rendered package title/objective rows or title hashes.

Interpretation: the absence of a Black Garden exact bridge now has a stronger
control. Even for active Quest cards whose rendered text is known from the UI,
the selected-character runtime/support tags do not exact-reference their
localized title rows in the extracted package corpus. The currently missing
mapping is an indirect package/runtime materialization relation, not just one
undiscovered 32-bit title pointer near the active support tags.

## Addendum: Support Parent And Active-Row Family Control

Re-ran the support mapping with the exact Black Garden parent table and the
observed active controls in one view:

```sh
python3 tools/analyze_quest_support_mapping.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --candidate-kind 0x94b7 \
  --kind 0x94b6 --kind 0x94b7 --kind 0x94b8 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --kind 0x972c --kind 0x9887
python3 tools/analyze_pkg_parent_record_columns.py \
  .d1/quest-analysis/support-parent-tables-20260618 \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --target-kind 0x94b7 \
  --traffic-root captures/ps3/traffic
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --candidate-kind 0x94b7 \
  --kind 0x94b6 --kind 0x94b7 --kind 0x94b8
```

Key rows:

```text
0x94b6: support 0x80aa94b6 family w0c/w70=0x008e, no runtime rows, no selected refs,
  parent 0x80aa94a3 records at 0x100/0x124/0x148
0x94b7: support 0x80aa94b7 family w0c/w70=0x01da, tail candidate 0x188f,
  no runtime rows, no selected refs,
  parent 0x80aa94a3 records at 0x16c/0x190/0x1b4
0x94b8: support 0x80aa94b8 family w0c/w70=0x027e, no runtime rows, no selected refs,
  parent 0x80aa94a3 records at 0x1d8/0x1fc/0x220
0x98b5: support 0x80aa98b5 family w0c/w70=0x0118, selected/runtime present,
  flat parent 0x80aa9895 index 16
0x98ba: support 0x80aa98ba family w0c/w70=0x0118, selected/runtime present,
  flat parent 0x80aa9895 index 21
0x98c1: support 0x80aa98c1 family w0c/w70=0x0118, selected/runtime present,
  flat parent 0x80aa9895 index 28
0x98f3: support 0x80aa98f3 family w0c/w70=0x0242, tail 0x1d8b,
  selected/runtime present, flat parent 0x80aa9895 index 78
```

Interpretation: the parent-table/ordinal control does not provide a new Black
Garden runtime kind. It sharpens the existing split:

- `0x94b7` remains the only `0x80aa94a3` child with the Black Garden family
  word `0x01da`, but it has zero durable BAP materialization across the 22
  tracked captures.
- Adjacent parent siblings such as `0x94b6` and `0x94b8` are weaker candidates,
  not alternates to try, because their fixed support-family words differ and
  they also have no selected/runtime evidence.
- Observed active support rows that do materialize (`0x98b5`, `0x98ba`,
  `0x98c1`, `0x98f3`) sit under the flat active parent `0x80aa9895` and carry
  selected/runtime rows in the same command output. Black Garden's support row
  is still package-readable evidence, not a solved active runtime identity.

## Addendum: Full 0x80aa94a3 Parent-Group Materialization Check

Expanded the parent-record check from the nearest siblings to the entire
`0x80aa94a3/ref=0x80801ab5` record group and kept a same-reference parent-table
control in the same run:

```sh
python3 tools/analyze_pkg_parent_record_columns.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --traffic-root captures/ps3/traffic \
  --target-kind 0x94b6 --target-kind 0x94b7 --target-kind 0x94b8 \
  --target-kind 0x954b --target-kind 0x954f --show-all

python3 tools/analyze_pkg_parent_record_columns.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --traffic-root captures/ps3/traffic \
  --show-all

python3 tools/analyze_pkg_support_child_rows.py \
  .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --target 0x000001da --target 0x01da0000 \
  --target 0x80a616cb --target 0x55f93db5 \
  --target 0x679f807e --target 0x8639835c \
  --target 0x80d00005 --target 0x80d000a4 \
  --target 0x80d00161 --target 0x80d00162 \
  --target 0x80d00163
```

Result:

- The Black Garden parent has 60 parsed `0x24`-byte records. Every child under
  that group, covering the extracted `0x80aa94b6..0x80aa94c6` support rows, has
  zero selected-reference hits and zero `0x0eb6ac38` runtime rows across the 22
  durable decrypted captures.
- The same command keeps the `0x80801ab5` control honest: parent
  `0x80aa9530` contains observed kinds `0x954b` and `0x954f`, with `0x954b`
  showing 15 runtime rows / 2 selected refs and `0x954f` showing 2 runtime rows
  / 1 selected ref. The `0x80801ab5` class itself can contain materialized
  runtime kinds; the absence is specific to the `0x80aa94a3` Black Garden
  support group in the durable corpus.
- Several non-Black-Garden siblings have diagnostic two-part tails
  (`0x94b9 -> 0x0e0f`, `0x94ba -> 0x100d`, `0x94bb -> 0x110e`,
  `0x94bc -> 0x1f0e`, `0x94c5 -> 0x0a0a`), but none carry the `0x01da`
  family word. Only `0x94b7` carries Black Garden family `0x000001da` at the
  fixed support-row offsets, and it still has no observed runtime/selected
  materialization.

Interpretation: the next Black Garden attempt should not be another direct
`0x94b7` or adjacent `0x94b6..0x94c6` runtime push. The useful remaining paths
are to find an observed active Black Garden quest capture, decode the
package/materialization layer that converts this support group into live
selected-character state, or find another non-exact runtime bridge outside the
current extracted row corpus.

## Addendum: Definition-Row Bridge And ELF Literal Check

Rechecked the package definition rows and the clean/current v1.24 ELFs before
doing another runtime push.

Definition-row summary command:

```sh
python3 - <<'PY'
from pathlib import Path
import re, struct
roots = [
    Path('.d1/quest-analysis/nothing-left-idec-family-20260618'),
    Path('.d1/quest-analysis/black-garden-idda-family-20260618'),
    Path('.d1/quest-analysis/observed-kind-definition-tags'),
    Path('.d1/runlogs/black-garden-jade-package-20260618/rows-merged'),
    Path('.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617'),
]
want = {'80a60f5b','80a61463','80a61493','80a614a0','80a61ba6',
        '80a61334','80a61346','80a61769'}
rows = []
for root in roots:
    if not root.exists():
        continue
    for p in root.rglob('*_ref-80801806_*.bin'):
        m = re.match(r'([0-9a-fA-F]{8})_', p.name)
        if not m or m.group(1).lower() not in want:
            continue
        data = p.read_bytes()
        words = [struct.unpack('>I', data[i:i+4])[0]
                 for i in range(0, min(len(data), 64), 4)]
        rows.append((m.group(1).lower(), len(data), words, p))
for tag, length, words, p in sorted(rows):
    print(f'0x{tag}: len=0x{length:x} '
          f'w00=0x{words[0]:08x} w28=0x{words[10]:08x} path={p}')
PY
```

Result:

```text
0x80a60f5b: len=0x242 w00=0x00000242 w28=0x000001ec
0x80a61463: len=0x242 w00=0x00000242 w28=0x000001ec
0x80a61493: len=0x242 w00=0x00000242 w28=0x000001ec
0x80a614a0: len=0x242 w00=0x00000242 w28=0x000001ec
0x80a61ba6: len=0x242 w00=0x00000242 w28=0x000001ec
0x80a61334: len=0x1da w00=0x000001da w28=0x00000000
0x80a61346: len=0x1da w00=0x000001da w28=0x00000000
0x80a61769: len=0x1da w00=0x000001da w28=0x00000000
```

The observed `Nothing Left but the Fall` definition rows are `0x0242`
definitions with the known readable title family `0x01ec` in the secondary
word at payload offset `0x28`. The Black Garden definition rows are smaller
`0x01da` definitions and have zero at `+0x28`. That confirms the `0x0242`
support family is not itself the `Nothing Left...` title family; it bridges to
`0x01ec` through this package definition-row field. The equivalent Black Garden
definition rows do not expose a second family word to try as a selected runtime
kind.

Checked the clean/current v1.24 ELFs for hard-coded package refs/tags:

```sh
rabin2 -I .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -nn \
  -c '/x 80801b4c' -c '/x 80801ab5' -c '/x 80801b37' \
  -c '/x 80aa94b7' -c '/x 80aa98f3' -c '/x 80a616cb' \
  -c '/x 000001da' -c '/x 00000242' -c q \
  .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -nn \
  -c '/x 80801b4c' -c '/x 80801ab5' -c '/x 80801b37' \
  -c '/x 80aa94b7' -c '/x 80aa98f3' -c '/x 80a616cb' \
  -c '/x 000001da' -c '/x 00000242' -c q \
  .d1/ps3-dump/NPUB31202/USRDIR/EBOOT.elf
```

Result: both ELFs are PPC64 big-endian. Neither ELF contains exact 32-bit hits
for the package refs/tags `0x80801b4c`, `0x80801ab5`, `0x80801b37`,
`0x80aa94b7`, `0x80aa98f3`, or `0x80a616cb`. Small family constants
`0x000001da` and `0x00000242` do appear, but only as generic constants/data.

Aligned PPC materialization scan:

```sh
python3 - <<'PY'
from pathlib import Path
import struct

def reg_lis(insn):
    if (insn >> 26) == 15 and ((insn >> 16) & 0x1f) == 0:
        return ((insn >> 21) & 0x1f, insn & 0xffff)
    return None

def low_imm_for_reg(insn):
    op = insn >> 26
    imm = insn & 0xffff
    if op == 24:
        rs = (insn >> 21) & 0x1f
        ra = (insn >> 16) & 0x1f
        if rs == ra:
            return ra, imm
    if op == 14:
        rd = (insn >> 21) & 0x1f
        ra = (insn >> 16) & 0x1f
        if rd == ra:
            return rd, imm
    return None

targets = {
    0x8080: {0x1b4c, 0x1ab5, 0x1b37},
    0x80aa: {0x94b7, 0x98f3, 0x9895, 0x94a3},
    0x80a6: {0x16cb, 0x1334, 0x1346, 0x1769},
}
for path in [Path('.d1/ps3-capture/EBOOT.1.24.elf'),
             Path('.d1/ps3-dump/NPUB31202/USRDIR/EBOOT.elf')]:
    data = path.read_bytes()
    words = [struct.unpack('>I', data[i:i+4])[0]
             for i in range(0, len(data)-3, 4)]
    matches = []
    lis_count = 0
    for i, insn in enumerate(words):
        lis = reg_lis(insn)
        if not lis:
            continue
        reg, hi = lis
        if hi not in targets:
            continue
        lis_count += 1
        for j in range(i + 1, min(i + 9, len(words))):
            low = low_imm_for_reg(words[j])
            if low and low[0] == reg and low[1] in targets[hi]:
                matches.append((i * 4, j * 4, hi, low[1]))
    print(path)
    print(f'  aligned_lis_with_target_hi={lis_count}')
    print(f'  materialized_target_refs={len(matches)}')
PY
```

Result:

```text
.d1/ps3-capture/EBOOT.1.24.elf
  aligned_lis_with_target_hi=7
  materialized_target_refs=0
.d1/ps3-dump/NPUB31202/USRDIR/EBOOT.elf
  aligned_lis_with_target_hi=7
  materialized_target_refs=0
```

Interpretation: there is no static evidence that the client hard-codes the
candidate support tags, parent refs, or title rows in simple literal form or
direct `lis` plus low-immediate address materializations. The package-to-BAP
runtime mapping is still most likely data-driven through parsed package rows or
a table layer not yet extracted, rather than a client constant lookup for
`0x80aa94b7` or the Black Garden title row.

## Addendum: Append-Cluster Live Probe

Added an `append` cluster mode to the narrow Black Garden diagnostic push
instead of replacing an observed quest row. The new mode emits the captured
Moon-unlocked high-slot cluster, preserves the observed `0x98f3` slot `283`
entry, and appends the current `0x94b7/0x188f` candidate as a new selected
reference. Unit coverage:

```sh
go test ./internal/bap -run 'TestBlackGardenQuest|TestKnownPushModesIncludesBlackGardenDiagnostic' -count=1
```

The live run used a direct cleaned-branch server because the wrapper defaults
to HTTPS `:443` while the current RPCS3 ELF connects to `127.0.0.1:8443` for
SignOn. The accepted run directory is:

```text
.d1/runlogs/black-garden-cluster-append-slot285-direct-20260619/
```

Command shape:

```sh
.d1/bin/d1-server-current \
  -https-accept-cleartext \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -signon-retail-content-config \
  -signon-retail-content-base-url http://127.0.0.1:8080/retail/v1 \
  -content-manifest-file captures/ps3/content/cdn-manifest-51273.pb \
  -stun 127.0.0.2:3478,127.0.0.2:3074,127.0.0.2:3075 \
  -lobby-tcp 127.0.0.1:3074 \
  -bap-replay-capture titan-light8 \
  -bap-replay-peer-udp-endpoint none \
  -bap-push-mode 'black-garden-quest-diagnostic?cluster=append&slot=285&meta=1,100,0' \
  -bap-push-trigger post-keepalive-45 \
  -bap-trace-jsonl .d1/runlogs/black-garden-cluster-append-slot285-direct-20260619/decrypted_bap.jsonl
```

The deterministic Quest-page flow reached orbit and captured the pre-push
Quest UI at
`.d1/runlogs/black-garden-cluster-append-slot285-direct-20260619/flow-select-titan-quests/020-screenshot.png`.
It showed `2/32` with the baseline `A Titan Rises` and `Legend of the Titan`
cards. The push fired at keepalive `45` as BAP `0x7b`, payload len `1792`,
sha256 prefix `057e67c66b491bcc`.

Decoded selected-character rows:

```text
ctx=61 seq=0x107 len=383 count=101 entries=8
  slot=278 kind=0x98ba key=0x60000019d5b19243 meta=1,100,2
  slot=279 kind=0x9775 key=0x60000019d5b19e1f meta=1,95,0
  slot=280 kind=0x98c1 key=0x60000019d5b18597 meta=1,90,0
  slot=281 kind=0x97c2 key=0x60000019d5b19b57 meta=1,94,0
  slot=282 kind=0x972c key=0x60000019d5b18973 meta=1,92,0
  slot=283 kind=0x98f3 key=0x60000019d5aac2d9 meta=1,93,0
  slot=284 kind=0x9887 key=0x60000019d5b17f56 meta=1,99,0
  slot=285 kind=0x94b7 key=0x60000019d5b194b7 meta=1,100,0
```

Runtime row summary for the appended candidate:

```text
ctx=61 seq=0x107 child=8 key=0x60000019d5b194b7 len=155 kind=0x94b7 tail16=0x188f
```

UI result:

- `post-trigger-current.png` shows the Quest page at `8/32`, so the client
  accepted and materialized the appended cluster.
- The appended card still renders as a blank-title/`Gloves of the Jade Rabbit`
  row, not `The Black Garden`.

Interpretation: the current `0x94b7/0x188f` runtime tuple is not saved by
placing it immediately after the known high-slot cluster. Black Garden remains
open: the package-side readable mapping and `0x80aa94b7` support lead are
strong, but the active selected-character runtime kind/body/tail or required
history state is still missing.

## Addendum: Support Child Graph Analyzer

Added `tools/analyze_quest_support_children.py`, a read-only package helper
that follows the main child-reference slots in quest-like `0x80801b4c`
support rows:

- `+0x18` and `+0x1c`, the first two support-row child references;
- `+0x60` and `+0x64`, the later child references used by the larger
  two-part rows;
- one additional resolved row from each child, when that referenced row is
  already available in the local extract cache.

Verification:

```sh
python3 -m py_compile tools/analyze_quest_support_children.py
python3 tools/analyze_quest_support_children.py \
  .d1/quest-analysis \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --kind 0x94b7 \
  --anchor 0x80a616cb --anchor 0x80a5e1b5 --anchor 0x80a580dd \
  --anchor 0x55f93db5 --anchor 0x8639835c --anchor 0x679f807e \
  --anchor 0x80d00005 --anchor 0x80d000a4 --anchor 0x80aa9895 \
  --anchor 0x80aa94b7 --anchor 0x80a615e4 --anchor 0x80a60531 \
  --anchor 0x80a6048f --anchor 0x80a61604 --anchor 0x80a584a5
```

Focused result:

- Observed active rows `0x98b5`, `0x98ba`, and `0x98c1` share the one-part
  support shape (`len=0x198`, `w04=1`, `w0c/w70=0x0118`) and resolve through
  active child rows such as `0x80aad68a`, `0x80aad6af`,
  `0x80aad6b1`, `0x80aad6b7`, and `0x80aac7ed`.
- Observed active row `0x98f3` has the two-part support shape
  (`len=0x2c2`, `w04=2`, `w0c/w70=0x0242`, tail candidate `0x1d8b`) and
  resolves child rows `0x80aad693`, `0x80aad714`, `0x80aad731`, and
  `0x80aac7ed`.
- Black Garden support lead `0x94b7` has the analogous two-part support shape
  (`len=0x25a`, `w04=2`, `w0c/w70=0x01da`, tail candidate `0x188f`) and
  resolves child rows `0x80aa94d3`, `0x80aad57e`, `0x80aa94d1`, and
  `0x80aa94d2`.
- None of those immediate children or resolved terminal rows contains the
  Black Garden title/global/string rows, Black Garden title hashes, Mars
  activity rows, known rendered active title rows, active parent
  `0x80aa9895`, or `0x80aa94b7` as exact payload anchors.

Interpretation: the missing active-quest mapping is still indirect. The
support-child graph exposes parallel active-vs-Black-Garden presentation/effect
descriptors, but it does not bridge a support row to a readable quest title or
produce a different active runtime compact kind.

## Addendum: `0x80801ab5` Schema-Class Correction

Local Charm D1 Rise of Iron schema source changes the interpretation of the
`0x80aa94a3/ref=0x80801ab5` parent-record lead:

- `.d1/charm-eof/Tiger/Schema/Entity/EntityStructs.cs` labels
  `B51A8080` as `SEntityModel`, which corresponds to row ref
  `0x80801ab5`.
- `.d1/charm-eof/Tiger/Schema/Investment/InvestmentStructs.cs` labels
  `06188080` as the D1 inventory item definition row class, corresponding to
  row ref `0x80801806`. That keeps the Black Garden readable title/definition
  rows classified as package quest/item-definition rows.
- The same local source labels `33198080`, `BD168080`, `84348080`, and
  `C7348080` as the surrounding inventory-definition/string table classes used
  by the package title scan tooling.

The payload shape agrees with the schema label. The Black Garden parent row
starts with model/asset-like data before the repeated child-record area:

```text
00000000: 00000970 00000000 00000001 00000034
00000010: 46ef3964 46ef3965 4695a55e 4695a55c
...
00000080: 80aa94af 80aa94b0 ffffffff ffffffff
...
00000100: 80aa94b6 ffff0005 00000000 00000004
00000124: 80aa94b6 ffff0005 00000005 00000004
```

Interpretation update:

- `0x80aa94a3/ref=0x80801ab5` should now be treated as
  `SEntityModel`/asset-table context and a likely false-positive
  materialization-parent lead, not as a semantically strong quest
  materialization table.
- `0x80aa9530/ref=0x80801ab5` still contains observed `0x954b`/`0x954f`
  inventory runtime kinds, so `SEntityModel` rows can co-occur with observed
  runtime compact tags. That does not make the entity-model record columns a
  direct runtime metadata source.
- `0x80aa94b7/ref=0x80801b4c` remains the narrower package-side Black Garden
  support lead because it is a quest-like support row carrying
  `w0c/w70=0x000001da` and the derived two-part tail candidate `0x188f`.
  The active runtime identity still remains unsolved because no durable capture
  contains selected refs or `0x0eb6ac38` runtime rows for `0x94b7`.

Tooling update:

- `tools/scan_pkg_row_refs.py` now carries a small local `REF_LABELS` table
  for the schema classes above.
- The parent/support analyzers import that table and print labels such as
  `ref=0x80801ab5(D1 SEntityModel/B51A8080)` and
  `ref=0x80801806(D1 InventoryItemDefinition/06188080)` in summaries. This
  makes future output less likely to overinterpret entity-model rows as quest
  materialization parents.

## Addendum: Quest Definition Row Analyzer

Added `tools/analyze_quest_definition_rows.py`, a read-only helper for keeping
package readable-name/family evidence separate from BAP runtime identity. It
summarizes:

- D1 `0x80801806` inventory/quest-definition rows, including the family word
  at `+0x00` and the variable `0x808018ea` quest-index block;
- `0x80803484` display rows, including the title/type/description hash words;
- compact u16-array rows such as `0x81060798`.

Validation:

```sh
python3 -m py_compile tools/analyze_quest_definition_rows.py
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618/80a61334_ref-80801806_type-10_subtype-00.bin \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618/80a61346_ref-80801806_type-10_subtype-00.bin \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618/80a61769_ref-80801806_type-10_subtype-00.bin \
  .d1/quest-analysis/black-garden-idda-family-20260618/80a616cb_ref-80803484_type-10_subtype-00.bin \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618/81060798_ref-80800148_type-10_subtype-00.bin \
  --target-u16 0x01da --target-u16 0x1d4c --target-u16 0x188f
```

Focused result:

- Black Garden `0x80801806` rows:
  - `0x80a61334`: family `0x01da`, `0x808018ea` quest-index block
    `0x010019c4`, `0x000019c3`, `0x020019c5`.
  - `0x80a61346`: family `0x01da`, quest-index block
    `0x010019fd`, `0x000019fc`, `0x020019fe`.
  - `0x80a61769`: family `0x01da`, quest-index block
    `0x01001d4b`, `0x00001d4a`, `0x02001d4c`.
- Black Garden display row `0x80a616cb/ref=0x80803484` reports
  `title hash=0x8639835c(The Black Garden)` and
  `type hash=0xbbf83b1e(Quest Step/Quest)`.
- Compact-list row `0x81060798/ref=0x80800148` has u16 arrays containing
  `0x01da`, `0x1d4c`, and a larger 33-entry list ending
  `... 0x1774 0x188f 0x1890`.
- Docker-backed QuickTag `static_item_name` resolved `0x80a6188f` as
  `Siphoning Strike`, so the `0x188f` value in title/list contexts is a
  collision with a different title row and must not be treated as proof that
  package row `0x81060798` contains the BAP runtime tail selector.

Comparison with the observed `Nothing Left...` definition family shows the
row shape varies by family: those `0x80801806` rows are family `0x0242`,
length `0x242`, and their `0x808018ea` quest-index blocks have two entries
with lanes `5` and `6`. Black Garden's three-entry lanes `0`, `1`, and `2`
are therefore meaningful package-definition structure, but they still do not
identify the selected-character `0x0eb6ac38` compact kind/body/tail.

## Addendum: Package-Local Active Support Bands

Rechecked the support-row class at package scope instead of using an
unfiltered same-reference scan. `tag_meta --same-reference` for
`0x80801b4c` is too broad for this question: it reports 197,645 entries
across the package set, so future queries need package/range/shape filters.

Focused listing of `ps3_globals_0154_5.pkg` with
`.d1/tiger-pkg/examples/list_pkg_entries` shows the observed active support
area is a structured `0x80aa98xx/0x80aa99xx` band:

```text
0x80aa98a5..0x80aa98da: ref=0x80801b4c, len=0x198, family w0c/w70=0x0118
0x80aa98db..0x80aa98f5: ref=0x80801b4c, len=0x2c2, family w0c/w70=0x0242
0x80aa98f6..0x80aa992b: ref=0x80801b4c, len=0x198, family w0c/w70=0x0118
0x80aa992c..0x80aa9946: ref=0x80801b4c, len=0x2c2, family w0c/w70=0x0242
0x80aa9895 and 0x80aa989d: ref=0x80801b37, len=0x1c4 flat-list parents
```

Known active controls line up with that band:

- `0x98ba` and `0x98c1` are selected/runtime-observed one-part
  `0x0118` rows under flat parent `0x80aa9895`.
- `0x98f3` is the selected/runtime-observed two-part `0x0242` row under the
  same flat parent, with tail candidate `0x1d8b`.
- Other rows in the same two-part band, such as `0x98db`, `0x98dc`,
  `0x98dd`, `0x992c`, and `0x9930`, share the `0x0242` family/tail shape
  but are not selected/runtime-observed in the checked Moon-unlocked capture.

The existing extracted active-support corpus contains many `0x80aa98xx`
rows, but this recheck did not surface a `0x01da` Black Garden-family row in
the active `0x98a5..0x9946` flat-parent band. The Black Garden lead remains
`0x80aa94b7/ref=0x80801b4c`, with `w0c/w70=0x000001da` and tail candidate
`0x188f`, but it is outside the observed active parent band and still has no
selected refs or `0x0eb6ac38` runtime rows in the durable captures.

Added `--only-target-hits` to `tools/analyze_pkg_support_child_rows.py` to
make this absence check direct:

```sh
python3 -m py_compile tools/analyze_pkg_support_child_rows.py
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --target 0x000001da --target 0x01da0000 \
  --target 0x55f93db5 --target 0x679f807e --target 0x8639835c \
  --only-target-hits
```

The active-support corpus printed no rows for those targets. Running the same
filtered scan over `.d1/runlogs/black-garden-jade-package-20260618/rows-merged`
printed exactly `0x80aa94b7/ref=0x80801b4c`, with `w0c/w70=0x000001da` and
tail candidate `0x188f`.

Current interpretation: this narrows the search space. It argues against an
untried adjacent `0x98xx/0x99xx` active-parent sibling carrying Black Garden
family in the current extracted corpus, and it makes direct `0x94b7/0x188f`
pushes even less attractive without a new package-to-runtime bridge or an
active Black Garden capture.

## Addendum: Full `ps3_globals_0154_5` Support-Family Scan

Extracted every `ref=0x80801b4c` support-row payload from
`ps3_globals_0154_5.pkg` under
`.d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c/`.
The package index listed 1,593 matching rows and the Oodle-backed extractor
wrote 1,593 `.bin` files.

The broad raw target scan:

```sh
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --target 0x000001da --target 0x01da0000 \
  --only-target-hits
```

finds two rows:

- `0x80aa8e07/ref=0x80801b4c`, len `0x1da`, with raw `0x000001da`
  only at offset `+0x00`;
- `0x80aa94b7/ref=0x80801b4c`, len `0x25a`, with `0x000001da`
  at offsets `+0x0c` and `+0x70`.

`0x80aa8e07` is a false positive for Black Garden support-family matching:
its first word equals the row length (`0x1da`), while the fixed support-family
slots are `w0c=0x0000014a` and `w70=0`. Following its children
(`0x80aa8e58`, `0x80aa8e5a`, `0x80aac8b4`, `0x80aa8e53`) and their referenced
rows found no Black Garden title/global rows or title hashes.

Added `--family` and `--only-family-hits` to
`tools/analyze_pkg_support_child_rows.py` so fixed-family scans do not count
unrelated raw words. The precise support-family command:

```sh
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --family 0x000001da --only-family-hits
```

prints only:

```text
0x80aa94b7/ref=0x80801b4c len=0x25a kind=0x94b7
w0c=0x000001da w70=0x000001da tail_candidate=0x188f
family_hits=+0xc=0x000001da,+0x70=0x000001da
```

Current interpretation: this makes the package-side Black Garden support lead
more exclusive, not more live-proven. Across the complete local
`ps3_globals_0154_5.pkg` `0x80801b4c` support payload set, `0x80aa94b7` is
the only row with Black Garden's `0x01da` in the fixed support-family fields.
Because direct `0x94b7/0x188f` pushes already render Jade Rabbit/blank, the
remaining blocker is still the package-to-runtime materialization bridge,
required surrounding state, or an active Black Garden capture.

## Addendum: Live Probe With Definition-Index Tail `0x1d4c`

Ran a narrow follow-up using the readable Black Garden definition/index lead
instead of the package support-row tail candidate:

```sh
.d1/bin/d1-server-current \
  -https-accept-cleartext \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -signon-retail-content-config \
  -signon-retail-content-base-url http://127.0.0.1:8080/retail/v1 \
  -content-manifest-file captures/ps3/content/cdn-manifest-51273.pb \
  -stun 127.0.0.2:3478,127.0.0.2:3074,127.0.0.2:3075 \
  -lobby-tcp 127.0.0.1:3074 \
  -bap-replay-capture titan-light8 \
  -bap-replay-peer-udp-endpoint none \
  -bap-push-mode 'black-garden-quest-diagnostic?tail=0x1d4c&meta=1,93,0' \
  -bap-push-trigger post-keepalive-45 \
  -bap-trace-jsonl .d1/runlogs/black-garden-tail1d4c-meta0-20260619/decrypted_bap.jsonl
```

The deterministic Quest-page flow succeeded:

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_quests_page.yml \
  --output-dir .d1/runlogs/black-garden-tail1d4c-meta0-20260619/flow-select-titan-quests
```

Before the push, the Quest page showed the original two cards:
`A Titan Rises / Retrieve Your Ship` and
`Legend of the Titan / Early Days`
(`.d1/runlogs/black-garden-tail1d4c-meta0-20260619/post-push-quests.png` was
captured before the deferred trigger fired). The push fired at keepalive 45:

```text
bap black garden quest diagnostic push plan built ... mode="black-garden-quest-diagnostic?tail=0x1d4c&meta=1,93,0" ... #1:bap=0x7b(record-list)/len=441
bap push sent ... bap_id=123 bap_name=record-list ... payload_len=441 payload_sha256_8=0167998de49297e8
```

Trace decoding confirms the pushed row:

```sh
python3 tools/summarize_runtime_rows.py \
  .d1/runlogs/black-garden-tail1d4c-meta0-20260619/decrypted_bap.jsonl \
  --kind 0x94b7 --show-hex
python3 tools/summarize_selected_refs.py \
  .d1/runlogs/black-garden-tail1d4c-meta0-20260619/decrypted_bap.jsonl \
  --kind 0x94b7 --raw-scan-runtime-keys --raw-kind-min 0x9000 --raw-kind-max 0x9fff
python3 tools/analyze_quest_support_mapping.py \
  .d1/runlogs/black-garden-tail1d4c-meta0-20260619/decrypted_bap.jsonl \
  --pkg-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --candidate-kind 0x94b7 --kind 0x94b7
```

Focused decoded result:

```text
runtime ctx=63 seq=0x107 key=0x60000019d5b194b7 len=155 kind=0x94b7 tail16=0x1d4c sha=795cef7a
selected ctx=63 seq=0x107 kind=0x94b7 key=0x60000019d5b194b7 meta=1,93,0 runtime_refs=ctx=63/seq=0x107/len=155
support 0x80aa94b7/ref=0x80801b4c w0c=0x000001da w70=0x000001da tail_candidate=0x188f
```

After the push, the Quest page changed from `2/32` to `3/32`, proving the
packet was structurally admitted, but the new card again rendered an empty
title with objective text `Gloves of the Jade Rabbit`:
`.d1/runlogs/black-garden-tail1d4c-meta0-20260619/post-push-quests-final.png`.

Current interpretation: `0x1d4c` is not the missing Black Garden runtime tail
when paired with compact kind `0x94b7` and selected metadata `1,93,0`. This
rules out the simplest use of the `0x80a61769` step-2 quest-index value as
the BAP tail selector. The remaining blocker is still the selected-character
runtime identity/materialization bridge, not transport, sequence, slot, or
Quest-page admission.

## Addendum: `0x94a3` Sibling Recheck Against Runtime Corpus

Re-ran the package child-row and runtime/selected-ref controls for the
`0x80aa94a3` sibling set to verify that no adjacent row is a stronger Black
Garden runtime identity than the already-tested `0x94b7`.

Child-row summary command:

```sh
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --target 0x000001da --target 0x01da0000 \
  --target 0x55f93db5 --target 0x679f807e --target 0x8639835c \
  --target 0x80d00005 --target 0x80d000a4
```

Result: `0x80aa94b7/ref=0x80801b4c` remains the only sibling with Black
Garden's `0x01da` marker. It carries `0x000001da` at offsets `0x0c` and
`0x70`, plus the derived two-part tail candidate `0x188f`. The adjacent
siblings carry other support families (`0x008e`, `0x027e`, `0x0132`,
`0x0176`, and so on) and no Black Garden title hashes or Mars activity tags.

Runtime/selected-ref corpus checks:

```sh
python3 tools/analyze_quest_support_mapping.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --pkg-row-dir .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --kind-min 0x94b0 --kind-max 0x94c8 --length 155

python3 tools/summarize_runtime_rows.py \
  captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl \
  --length 155 \
  --kind 0x94b6 --kind 0x94b7 --kind 0x94b8 --kind 0x94b9 \
  --kind 0x94ba --kind 0x94bb --kind 0x94bc --kind 0x94bd \
  --kind 0x94be --kind 0x94bf --kind 0x94c0 --kind 0x94c1 \
  --kind 0x94c2 --kind 0x94c3 --kind 0x94c4 --kind 0x94c5 \
  --kind 0x94c6 --group-by-kind-tail
```

The support-mapping join prints only the header for this band, and
`summarize_runtime_rows.py` emits no rows. The sibling set therefore has zero
observed 155-byte `0x0eb6ac38` runtime rows across the durable decrypted PS3
corpus.

Parent-record/runtime-link control:

```sh
python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618 \
  .d1/quest-analysis/support-parent-tables-20260618-more \
  --traffic-root captures/ps3/traffic \
  --target-tag 0x80aa94b7 --target-tag 0x80aa98f3 \
  --target-tag 0x80aa98b5 --target-tag 0x80aa98ba \
  --target-tag 0x80aa98c1 --target-tag 0x80aa972c \
  --target-tag 0x80aa9887 \
  --ignore-small-word-max 0xff --max-rows 8
```

Result summary:

```text
records=3 target_tags=1 jsonl_paths=22 runtime_rows=625 selected_refs=113
tag=0x80aa94b7 kind=0x94b7 record_count=3
  runtime_rows=0
  selected_refs=0
  record_word_hits=none-in-runtime-bodies
  record_word_selected_hits=none-in-slot-or-metadata
```

The important control is that structured `0x24` parent records were found only
for the Black Garden candidate row among this target set. Observed active
quest controls such as `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3` calibrate
through other parent shapes, especially flat parent `0x80aa9895`, not through
the `0x80801ab5` record table. This keeps `0x94b7` as the best package-side
Black Garden support-row lead while weakening the idea that the surrounding
`0x94a3` record table alone provides the selected-character runtime identity.

## Addendum: Consolidated Observed Runtime To Readable Mapping

Consolidated the live UI mapping from the high-slot cluster run with the
saved QuickTag localized-name summary. This is not a package-derived
materialization table, but it is the strongest current mapping from observed
selected-character runtime IDs to readable Quest UI names.

Localized package summary command:

```sh
python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/quest-localized-cluster-20260618/find-localized-values.txt \
  --query "Nothing Left but the Fall" --query "The Last Array" \
  --query "Patrols 101" --query "A Lay of the Land" \
  --query "Legend of the Titan" --query "Front Lines" \
  --query "Path of the Striker" --query "Slay Enemies" \
  --query "Bounty Hunter" --query "Complete a Bounty" \
  --query "Against the Hive" --query "The Dark Beyond" \
  --query "Gloves of the Jade Rabbit" --max-examples 4
```

Runtime/UI/package table:

```text
slot 278 kind=0x98ba key=0x60000019d5b19243 tail=0x1b6b
  UI: Nothing Left but the Fall / The Last Array
  package objective: The Last Array -> 0x80a615e4@0x34 hash 0x76211e37

slot 279 kind=0x9775 key=0x60000019d5b19e1f tail=0x1013
  UI: Patrols 101 / A Lay of the Land
  package objective: A Lay of the Land -> 0x80a60531@0x34 hash 0xe414fc74

slot 280 kind=0x98c1 key=0x60000019d5b18597 tail=0x1ba3
  UI: Legend of the Titan / Front Lines
  package objective: Front Lines -> representative 0x80a604bf@0x34 hash 0xcb0bc1a7

slot 281 kind=0x97c2 key=0x60000019d5b19b57 tail=0x129b
  UI: Path of the Striker / Slay Enemies
  package objective: Slay Enemies -> representative 0x80a604b6@0x34 hash 0x923483ac

slot 282 kind=0x972c key=0x60000019d5b18973 tail=0x0d93
  UI: Bounty Hunter / Complete a Bounty
  package objective: Complete a Bounty -> 0x80a6048f@0x34 hash 0x5363dcee

slot 284 kind=0x9887 key=0x60000019d5b17f56 tail=0x1974
  UI: Against the Hive / The Dark Beyond
  package objective: The Dark Beyond -> 0x80a61604@0x34 hash 0x4a6b8e46

slot 283 replacement kind=0x94b7 key=0x60000019d5b194b7 tail=0x188f/0x188b/0x1d4c variants
  UI: blank title / Gloves of the Jade Rabbit
  package lookup: Gloves of the Jade Rabbit -> 0 exact hits
```

The visible high-level title strings in the cluster (`Nothing Left but the
Fall`, `Patrols 101`, `Legend of the Titan`, `Path of the Striker`,
`Bounty Hunter`, and `Against the Hive`) are weaker package anchors because
the saved QuickTag lookup gives each 399 hits under shared hash `0x9b331752`.
The objective strings are less ambiguous and provide the package-row anchors
shown above.

Interpretation: observed active runtime IDs now have a concise readable UI
mapping with package-backed objective-string rows. Black Garden remains open:
the readable package side maps to `The Black Garden` rows
`0x80a616cb@0x34/0x8639835c` and `0x80a5e1b5@0x6c60/0x55f93db5`, while no
observed selected-character runtime row/body/tail maps those package rows to
an active Black Garden quest.

## Addendum: Package-Wide `0x01da` Support-Family Scan

Rechecked the fixed support-family lead against the full hard-linked merged
package set through the Docker/Oodle path. The host `search_tag_payloads`
binary still fails to load Oodle, so the successful run used the linux/amd64
example binary already built under `.d1/tiger-pkg/target-linux-amd64`:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1:/repo \
  -w /repo \
  -e LD_LIBRARY_PATH=/repo/.d1/tiger-pkg/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/tiger-pkg/target-linux-amd64/debug/examples/search_tag_payloads \
  /repo/.d1/runlogs/pkg-merged-packages-hard \
  -v d1_ttk -p ps3 --entry-type 16 --min-size 400 --max-size 800 \
  --word 1da
```

Calibration detail: `--word` wants bare hex-like text. Passing `--word 474`
searched for `0x00000474`, not decimal `474`/`0x01da`.

The corrected package-wide scan produced 742 data rows. Restricting those rows
to `ref=0x80801b4c`, size `0x25a`, and paired big-endian hits at fixed
support-family offsets `+0x0c` and `+0x70` yields 165 unique package rows /
low-word selector candidates. Examples include:

```text
0x809de691,0x00ef,0x0691,0x80801b4c,0x25a,+0xc,+0x70
0x80aa94b7,0x0154,0x14b7,0x80801b4c,0x25a,+0xc,+0x70
0x80b9fb3c,0x01cf,0x1b3c,0x80801b4c,0x25a,+0xc,+0x70
0x80ca08d8,0x0250,0x08d8,0x80801b4c,0x25a,+0xc,+0x70
```

That means `0x80aa94b7` is unique only inside `ps3_globals_0154_5.pkg`; the
fixed `0x01da` support-family shape is not globally unique in the merged
package view.

Checked all 165 low-word candidates against every durable traffic
`decrypted_bap.jsonl` file for selected-character references:

```sh
bash -lc 'kinds=$(awk -F, '\''NR>1 && $4=="0x80801b4c" && $7=="0x25a" && $9=="be" && ($10=="0xc" || $10=="0x70") {key=$1; count[key]++} END {for (k in count) if (count[k]==2) print "--kind 0x" substr(k,length(k)-3)}'\'' .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv | sort -u); find captures/ps3/traffic -name decrypted_bap.jsonl -print | sort | while read -r f; do hits=$(python3 tools/summarize_selected_refs.py "$f" --raw-scan-runtime-keys $kinds | rg -A2 -B1 "raw_hits=[1-9]|kind=0x" || true); if [ -n "$hits" ]; then echo "==== $f"; printf "%s\n" "$hits"; fi; done'
```

Result: no output. None of the 165 selectors appears as a selected-character
reference across the 22 durable traffic captures.

Checked the same selector set against parsed `0x0eb6ac38` runtime rows:

```sh
bash -lc 'kinds=$(awk -F, '\''NR>1 && $4=="0x80801b4c" && $7=="0x25a" && $9=="be" && ($10=="0xc" || $10=="0x70") {key=$1; count[key]++} END {for (k in count) if (count[k]==2) print "--kind 0x" substr(k,length(k)-3)}'\'' .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv | sort -u); python3 tools/summarize_runtime_rows.py --traffic-root captures/ps3/traffic --length 155 $kinds'
```

Result: no output. None of the 165 selectors appears as a length-155
`0x0eb6ac38` runtime row across the 22 durable traffic captures.

Also checked Black Garden title/description hash co-occurrence in the same
type/size window:

```sh
search_tag_payloads ... --entry-type 16 --min-size 400 --max-size 800 \
  --word 8639835c
search_tag_payloads ... --entry-type 16 --min-size 400 --max-size 800 \
  --word 55f93db5
search_tag_payloads ... --entry-type 16 --min-size 400 --max-size 800 \
  --word 679f807e
```

Results:

```text
0x8639835c: no rows
0x55f93db5: 0x80a58447/ref=0x8080035a at +0xf8
0x679f807e: 0x80a58447/ref=0x8080035a at +0x118
```

Current interpretation: package-wide scanning does not surface a better
runtime selector than the already live-negative `0x94b7`, and it weakens
`family word == runtime identity` as a rule. Keep `0x80aa94b7` as a
package-local Black Garden support clue, but require either an observed active
Black Garden capture or a separate materialization bridge before another
live add-quest push.

## Addendum: Reproducible Package/Runtime Split Controls

Re-ran the narrow package-name/support split after restoring `main` and
continuing on `research/quests-cutscenes-inventory-npc-20260618`.

Package definition rows:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/known-quest-title-tags-20260618 \
  .d1/quest-analysis/black-garden-idda-family-20260618 \
  --kind 0x15de --kind 0x15e1 --kind 0x1604 --kind 0x1607 \
  --kind 0x16cb --kind 0x1334 --kind 0x1346 --kind 0x1769
```

Result: the readable Black Garden package side is still reproducible. The
definition rows are `0x80a61334/ref=0x80801806`,
`0x80a61346/ref=0x80801806`, and `0x80a61769/ref=0x80801806`, all carrying
family `0x000001da`. The display/title row is
`0x80a616cb/ref=0x80803484` with title family `0x01da0000`, title hash
`0x8639835c` (`The Black Garden`), and type hash `0xbbf83b1e`
(`Quest Step/Quest`). The definition rows expose neighboring
quest-index-like values `0x19c3..0x19c5`, `0x19fc..0x19fe`, and
`0x1d4a..0x1d4c`, but these are not proven runtime selectors.

Localized lookup summaries over saved QuickTag logs:

```sh
python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/quest-localized-cluster-20260618/find-localized-values.txt \
  --max-examples 6

python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/black-garden-localized-lookup-20260619.txt \
  --max-examples 8
```

Result: observed active objective strings map to specific package rows, while
the high-level title strings in the cluster remain weak package anchors
because each has 399 hits under shared hash `0x9b331752`. `The Black Garden`
maps to `0x80a616cb@0x34/0x8639835c` and
`0x80a5e1b5@0x6c60/0x55f93db5`. `Gloves of the Jade Rabbit` has zero exact
localized hits in these saved logs, so the wrong live UI text from the
`0x94b7` diagnostic push is not explained by a direct package-localized row
named that way.

Support/runtime mapping rerun:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/observed-rows \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --candidate-kind 0x94b7 \
  --kind 0x972c --kind 0x9775 --kind 0x97c2 --kind 0x9887 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3
```

Result: observed active kinds `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3`
all have selected-reference evidence, parsed `0x0eb6ac38` runtime rows, tail
selectors, and flat parent `0x80aa9895` membership. Candidate `0x94b7` has
support row `0x80aa94b7/ref=0x80801b4c`, `w0c/w70=0x000001da`, and derived
tail candidate `0x188f`, but zero selected refs and zero runtime rows across
the durable capture corpus. Its parent evidence remains the
`0x80aa94a3/ref=0x80801ab5` entity-model context, not the observed active
flat-parent band.

Immediate/two-hop child controls:

```sh
python3 tools/analyze_quest_support_children.py \
  .d1/runlogs/black-garden-jade-package-20260618/observed-rows \
  .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  .d1/quest-analysis/known-quest-title-tags-20260618 \
  .d1/quest-analysis/black-garden-idda-family-20260618 \
  --kind 0x94b7 --kind 0x98f3 --kind 0x98ba --kind 0x98c1 \
  --anchor 0x80a616cb --anchor 0x8639835c --anchor 0x55f93db5 \
  --anchor 0x679f807e --anchor 0x80a615e4 --anchor 0x80a60531 \
  --anchor 0x80a6048f --anchor 0x80a61604 --anchor 0x01da0000 \
  --anchor 0x000001da --depth 2
```

Result: `0x80aa94b7` itself contains only the `0x01da` family anchors
(`0x01da0000` at `+0x0e`, `0x000001da` at `+0x0c` and `+0x70`). Its resolved
one-hop/two-hop child rows, including `0x80aa94d1 -> 0x80aa94e6`,
`0x80aa94d2 -> 0x80aa94e7`, `0x80aa94d3 -> 0x80aa94e8`, and
`0x80aad57e -> 0x80aad57f`, do not contain the Black Garden title hashes,
readable title rows, known active objective/title rows, or observed active
support anchors. The same negative holds for the checked observed active
support children.

Runtime corpus control:

```sh
python3 tools/summarize_runtime_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x94b7 --kind 0x8e07 \
  --kind 0x98f3 --kind 0x98ba --kind 0x98c1 --kind 0x98b5
```

Result: durable runtime rows appear for observed `0x98b5`, `0x98ba`,
`0x98c1`, and `0x98f3`, including the known `20260616-161919` Quest-page
cluster and `20260616-172247` full snapshot. No runtime row appears for
`0x94b7` or `0x8e07`.

Current interpretation: package-side readable mapping for `The Black Garden`
is reproducible, but the runtime selector/body that the client will render as
that quest is still unsolved. The `0x94b7` support lead should remain a package
clue, not a proven active quest ID.

## Addendum: Extracted Row Graph Reachability Check

Added `tools/analyze_pkg_row_graph.py` to build a reference graph from
extracted package row `.bin` files. The script scans payloads for 32-bit row
tags already present in the extracted corpus and adds filename `ref` edges when
the referenced row tag is also extracted. It can search directed or undirected
paths between explicit row tags or all row tags in a directory.

Primary Black Garden to active-support check:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80a616cb --source 0x80a5e1b5 --source 0x80aa94b7 \
  --source-row-dir .d1/quest-analysis/black-garden-idda-family-20260618 \
  --target 0x80aa9895 --target 0x80aa98b5 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 8 --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80a616cb --source 0x80a5e1b5 --source 0x80aa94b7 \
  --source-row-dir .d1/quest-analysis/black-garden-idda-family-20260618 \
  --target 0x80aa9895 --target 0x80aa98b5 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 8 --undirected --show-reachable-targets
```

Results:

```text
rows=3141 graph_edges=4680 sources=20 targets=5 mode=directed scan=aligned
shortest_paths=0 max_depth=8
reachable_targets=0

rows=3141 graph_edges=9360 sources=20 targets=5 mode=undirected scan=aligned
shortest_paths=0 max_depth=8
reachable_targets=0
```

The smaller focused corpus under `.d1/quest-analysis`,
`.d1/runlogs/black-garden-jade-package-20260618`, and
`.d1/runlogs/destination-unlock` gave the same result (`955` unique row tags,
zero directed/undirected paths through depth `6`). Unaligned scanning on that
focused corpus also produced zero paths through depth `8`. The Mars activity
anchors `0x80d00005` and `0x80d000a4` are not currently extracted anywhere
under `.d1`, so they cannot participate in this row-graph check yet.

Specific support-lead sanity check:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80aa94b7 \
  --target 0x80aa94a3 --target 0x80aa9895 --target 0x80aa98f3 \
  --target 0x80a616cb --target 0x80a5e1b5 \
  --max-depth 6 --undirected --show-reachable-targets
```

Result: the only reached target is the known entity-model parent
`0x80aa94a3/ref=0x80801ab5`, reached by three reverse payload references at
offsets `0x16c`, `0x190`, and `0x1b4`. No path reaches the active
`0x80aa9895` parent, active support `0x80aa98f3`, or readable title/global
rows.

Known rendered quest-family control:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80a615de \
  --source-row-dir .d1/quest-analysis/nothing-left-idec-family-20260618 \
  --target 0x80aa98ba --target 0x80aa98b5 --target 0x80aa9895 \
  --max-depth 8 --undirected --show-reachable-targets
```

Result: zero paths. This matters because `0x98ba` is a rendered active control
for `Nothing Left but the Fall / The Last Array`. The graph negative is
therefore not unique to Black Garden; it says the currently extracted rows do
not include the indirect materialization table from readable quest/title
content to active selected-character support rows.

Current interpretation: this closes another simple package-graph route to a
Black Garden runtime kind. The next useful path is still a real active Black
Garden capture or a different package extraction/materialization class, not
another direct `0x94b7/0x188f` push.

## Addendum: Mars Activity Anchor Extraction

Extracted the previously missing Mars activity anchors from the hard-linked
merged package set with a direct Docker `tag_meta` run, bypassing the helper's
copy-on-itself Oodle path:

```sh
docker run --rm --platform linux/amd64 \
  -e CARGO_TARGET_DIR=/work/target-linux-amd64 \
  -v /Users/nickgregory/dev/d1/.d1/tiger-pkg:/work \
  -v /Users/nickgregory/dev/d1/.d1/runlogs/pkg-merged-packages-hard:/packages:ro \
  -v /Users/nickgregory/dev/d1/.d1/quest-analysis/black-garden-activity-rows-20260619:/out \
  -w /work d1-tiger-pkg-amd64 \
  bash -lc 'set -euo pipefail; export PATH=/usr/local/cargo/bin:$PATH; cargo build --examples; cp -f liblinoodle3.so target-linux-amd64/debug/examples/; cp -f oo2core_3_win64.dll target-linux-amd64/debug/examples/; ./target-linux-amd64/debug/examples/tag_meta /packages 80d00005 80d000a4 80d00161 80d00162 80d00163 -v d1_ttk -p ps3 --refs-to-tag --extract-dir /out'
```

Output rows:

```text
0x80d00005 ref=0x81062d8e size=0x38  name=act_mars_m07_lowergarden
0x80d000a4 ref=0x81062d97 size=0xb7d name=act_mars_m07_lowergarden:scenario_client
0x80d00161 ref=0x81062d9c size=0x24  name=act_mars_m01_valley:spaceflight_filler
0x80d00162 ref=0x81062d9d size=0x24  name=act_mars_m01_valley:spaceflight_out
0x80d00163 ref=0x81062d9e size=0x24  name=act_mars_m01_valley:same_dest_filler
```

The exact reference scan over the new rows shows only the activity-local
scenario/common-map links:

```text
0x80d00005/ref=0x81062d8e: 0x80d000a4:be@0x30
0x80d00005/ref=0x81062d8e: 0x80d0000a:be@0x34
0x80d0000a/ref=0x80800499: 0x80d00161:be@0x8, 0x80d00162:be@0xc, 0x80d00163:be@0x14
```

Reran the graph with title/global/support/activity anchors as sources and the
observed active support parent/tags as targets:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80a616cb --source 0x80a5e1b5 --source 0x80aa94b7 \
  --source 0x80d00005 --source 0x80d000a4 --source 0x80d00161 \
  --source 0x80d00162 --source 0x80d00163 \
  --source-row-dir .d1/quest-analysis/black-garden-idda-family-20260618 \
  --source-row-dir .d1/quest-analysis/black-garden-activity-rows-20260619 \
  --target 0x80aa9895 --target 0x80aa98b5 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 8 --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80a616cb --source 0x80a5e1b5 --source 0x80aa94b7 \
  --source 0x80d00005 --source 0x80d000a4 --source 0x80d00161 \
  --source 0x80d00162 --source 0x80d00163 \
  --source-row-dir .d1/quest-analysis/black-garden-idda-family-20260618 \
  --source-row-dir .d1/quest-analysis/black-garden-activity-rows-20260619 \
  --target 0x80aa9895 --target 0x80aa98b5 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 8 --undirected --show-reachable-targets
```

Results:

```text
rows=3146 graph_edges=4685 sources=25 targets=5 mode=directed scan=aligned
shortest_paths=0 max_depth=8
reachable_targets=0

rows=3146 graph_edges=9370 sources=25 targets=5 mode=undirected scan=aligned
shortest_paths=0 max_depth=8
reachable_targets=0

rows=3146 graph_edges=9392 sources=25 targets=5 mode=undirected scan=unaligned
shortest_paths=0 max_depth=8
reachable_targets=0
```

Adding nearby common row `0x80d0000a` as an activity-side source also produced
zero paths to active support rows:

```text
rows=3146 graph_edges=9370 sources=26 targets=5 mode=undirected scan=aligned
shortest_paths=0 max_depth=8
reachable_targets=0
```

Current interpretation: the Black Garden Mars rows now participate in the
local extracted-row graph, and they stay isolated in activity-content space.
They do not bridge readable package content or `0x80aa94b7` to the observed
selected-character active quest support parent/tag band.

## Addendum: Focused Parent-Table Target Filter

Added `--only-target-hits` to `tools/analyze_pkg_support_parent_tables.py` so
broad extracted-row scans can suppress unrelated package rows and show only
rows whose filename tag, embedded `0x80aa....` references, or record-table tags
match the supplied targets.

Concise rerun:

```sh
python3 tools/analyze_pkg_support_parent_tables.py \
  .d1/quest-analysis/support-parent-tables-20260618 \
  .d1/quest-analysis/runtime-support-child-tags-20260618 \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --target-tag 0x80aa94b7 --target-tag 0x80aa8e07 \
  --target-tag 0x80aa9895 --target-tag 0x80aa98b5 \
  --target-tag 0x80aa98ba --target-tag 0x80aa98c1 \
  --target-tag 0x80aa98f3 \
  --only-target-hits --show-records
```

Relevant output:

```text
0x80aa8df6/ref=0x80801c40 contains target 0x80aa8e07 at +0x10.

0x80aa94a3/ref=0x80801ab5 contains target 0x80aa94b7 in a 60-record
0x24-stride table at +0x16c, +0x190, and +0x1b4.

0x80aa9895/ref=0x80801b37 contains an 81-tag flat run
0x80aa98a5..0x80aa98f5. Observed active tags are in that run:
0x80aa98b5 at +0xc0, 0x80aa98ba at +0xd4, 0x80aa98c1 at +0xf0, and
0x80aa98f3 at +0x1b8.
```

The same current extracted corpus fixed-family scan still reports only
duplicate copies of `0x80aa94b7` for support rows whose fixed family fields
`+0x0c/+0x70` equal `0x000001da`.

Current interpretation: the focused parent-table view reproduces the existing
split with less noise. It did not find a parent row that puts the Black Garden
support clue inside the observed active quest flat-parent band, so it does not
advance the active Black Garden runtime identity.

## Addendum: Black Garden Quest-Index Rows In Active Kind Table

Extracted the Black Garden quest-index target rows from the merged package view:

```sh
docker run --rm --platform linux/amd64 \
  -e CARGO_TARGET_DIR=/work/target-linux-amd64 \
  -v /Users/nickgregory/dev/d1/.d1/tiger-pkg:/work \
  -v /Users/nickgregory/dev/d1/.d1/runlogs/pkg-merged-packages-hard:/packages:ro \
  -v /Users/nickgregory/dev/d1/.d1/quest-analysis/black-garden-kind-table-targets-20260619:/out \
  -w /work d1-tiger-pkg-amd64 \
  bash -lc 'set -euo pipefail; export PATH=/usr/local/cargo/bin:$PATH; cargo build --examples; cp -f liblinoodle3.so target-linux-amd64/debug/examples/; cp -f oo2core_3_win64.dll target-linux-amd64/debug/examples/; ./target-linux-amd64/debug/examples/tag_meta /packages 80a619c3 80a619c4 80a619c5 80a619fc 80a619fd 80a619fe 80a61d4a 80a61d4b 80a61d4c -v d1_ttk -p ps3 --refs-to-tag --extract-dir /out'
```

Extraction result:

```text
0x80a619c3/ref=0x80801806 size=0x108
0x80a619c4/ref=0x80801806 size=0x108
0x80a619c5/ref=0x80801806 size=0x108
0x80a619fc/ref=0x80801806 size=0x0c0
0x80a619fd/ref=0x80801806 size=0x0c0
0x80a619fe/ref=0x80801806 size=0x0c0
0x80a61d4a/ref=0x808008be size=0x818
0x80a61d4b/ref=0x808008be size=0x560
0x80a61d4c/ref=0x808008be size=0x1b78
```

Updated `tools/analyze_quest_definition_rows.py` to label `0x80801806`
word `+0x00` as `shape_or_size_00` instead of `family`, because it matches the
row length for the relevant Black Garden rows (`0x1da`, `0x108`, etc.). The
tool can now annotate rows present in active kind table `0x80a5f178`:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  .d1/quest-analysis/black-garden-kind-table-targets-20260619 \
  --kind 0x1334 --kind 0x1346 --kind 0x1769 \
  --kind 0x19c3 --kind 0x19c4 --kind 0x19c5 \
  --kind 0x19fc --kind 0x19fd --kind 0x19fe \
  --kind 0x1d4a --kind 0x1d4b --kind 0x1d4c \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin
```

Relevant active kind-table mapping:

```text
0x80a61334 -> raw kind 0x8bf7, public hash 0x487e56bd
0x80a61346 -> raw kind 0x8c09, public hash 0xd6800f92
0x80a61769 -> raw kind 0x9016, public hash 0xe4ff884a
0x80a619c3 -> raw kind 0x9270, public hash 0x6448776b
0x80a619c4 -> raw kind 0x9271, public hash 0x12d8d4b3
0x80a619c5 -> raw kind 0x9272, public hash 0x70578ed9
0x80a619fc -> raw kind 0x92c6, public hash 0x3092dcc6
0x80a619fd -> raw kind 0x92c7, public hash 0x3092dcd3
0x80a619fe -> raw kind 0x92c8, public hash 0x48bcc8f1
0x80a61d4a/0x80a61d4b/0x80a61d4c -> not found in 0x80a5f178
```

Runtime checks:

```sh
python3 tools/summarize_runtime_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x8bf7 --kind 0x8c09 --kind 0x9016 \
  --kind 0x9270 --kind 0x9271 --kind 0x9272 \
  --kind 0x92c6 --kind 0x92c7 --kind 0x92c8
```

This produced no output: there are no `0x0eb6ac38` runtime rows for those nine
package-side raw kinds in the durable decrypted PS3 capture corpus.

Selected-reference range scans of the June 16 quest captures:

```sh
python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --raw-scan-runtime-keys --raw-kind-min 0x8bf7 --raw-kind-max 0x92c8

python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --raw-scan-runtime-keys --raw-kind-min 0x8bf7 --raw-kind-max 0x92c8
```

Those scans show nearby inventory/equipment kinds such as `0x8e0e`, `0x8e17`,
`0x8dbe`, `0x8dc9`, `0x8d70`, and `0x9176`, but no exact hit for
`0x8bf7`, `0x8c09`, `0x9016`, `0x9270`, `0x9271`, `0x9272`, `0x92c6`,
`0x92c7`, or `0x92c8`.

Control lookup through the same `0x80a5f178` table for observed active quest
runtime kinds `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3` returns
`kind_table_hits=0`, while the capture runtime rows and selected references for
those active quest kinds remain present and still calibrate through support
parent `0x80aa9895`.

Current interpretation: this strengthens the readable package/investment side
of the Black Garden map and gives concrete package raw-kind candidates, but it
also shows those candidates are not the observed selected-character active
quest runtime ID class. Do not treat `0x8bf7/0x8c09/0x9016` or
`0x9270..0x9272`/`0x92c6..0x92c8` as working active quest IDs until a capture
or live UI probe proves selected refs plus runtime rows for them.

## Addendum: Known Rendered Quest Control Also Splits Package Raw Kinds From Runtime IDs

Checked whether the active kind-table result above is a Black-Garden-only
artifact by applying the same `0x80a5f178` lookup to known rendered
`Nothing Left but the Fall` package rows.

Command:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis .d1/runlogs \
  --kind 0x0f5b --kind 0x1463 --kind 0x1493 --kind 0x14a0 \
  --kind 0x1ba6 --kind 0x15e4 \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin
```

Result:

```text
0x80a60f5b/ref=0x80801806 -> raw kind 0x881e, public hash 0xbca036d5
0x80a61463/ref=0x80801806 -> raw kind 0x8d26, public hash 0xec1801d1
0x80a61493/ref=0x80801806 -> raw kind 0x8d56, public hash 0x2b978d53
0x80a614a0/ref=0x80801806 -> raw kind 0x8d63, public hash 0xe75f54ac
0x80a61ba6/ref=0x80801806 -> raw kind 0x93dd, public hash 0x91e0b931
0x80a615e4/ref=0x80803484 -> not an active kind-table row
```

None of those package-side raw kinds appears as a durable runtime row:

```sh
python3 tools/summarize_runtime_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x881e --kind 0x8d26 --kind 0x8d56 --kind 0x8d63 --kind 0x93dd
```

That command produced no rows.

Widened support-mapping join:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --kind-min 0x8000 --kind-max 0x98ff \
  --kind 0x881e --kind 0x8d26 --kind 0x8d56 --kind 0x8d63 --kind 0x93dd \
  --kind 0x8bf7 --kind 0x8c09 --kind 0x9016 \
  --kind 0x9270 --kind 0x9271 --kind 0x9272 \
  --kind 0x92c6 --kind 0x92c7 --kind 0x92c8 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir .d1/quest-analysis/nothing-left-idec-family-20260618 \
  --pkg-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --pkg-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more
```

The table makes the split explicit:

```text
0x881e, 0x8bf7, 0x8c09, 0x8d63, 0x9016, 0x9271, 0x9272:
  no selected refs, no runtime rows, no support-row evidence in the supplied corpus

0x8d26, 0x8d56, 0x9270, 0x92c6, 0x92c7, 0x92c8, 0x93dd:
  package/support-row evidence only; no selected refs or runtime rows

0x98b5, 0x98ba, 0x98c1, 0x98f3:
  selected refs, runtime rows, support rows, and flat 0x80aa9895 parent membership
```

Current interpretation: active kind table `0x80a5f178` maps quest package
definition rows to raw item/investment kinds, but those are still not the
selected-character active quest runtime IDs. This control makes the Black
Garden result more general: even for a rendered known quest, package definition
raw kinds are not what the Quest UI active-state rows use on BAP.

## Addendum: Reproducible Package-Wide 0x01da Family CSV Join

Added `tools/analyze_pkg_family_scan_csv.py` to turn the saved package-wide
family-word CSV scan into a reproducible support-candidate table and join the
candidate low-word kinds against observed selected refs and runtime rows.

Command:

```sh
python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --traffic-root captures/ps3/traffic \
  --summary-only
```

Result:

```text
candidates=165 pkgs=29 sizes=0x25a:165 runtime_kinds=0 selected_kinds=0
candidate_counts_by_pkg:
  0x00ef: 1
  0x0154: 1
  0x01cf: 1
  0x0250: 2
  0x0261: 1
  0x0265: 27
  0x0268: 1
  0x026d: 2
  0x0270: 7
  0x0271: 3
  0x0272: 1
  0x0277: 5
  0x0284: 28
  0x0292: 9
  0x0295: 3
  0x02af: 27
  0x02b2: 1
  0x030b: 2
  0x0341: 1
  0x0369: 1
  0x0384: 1
  0x03fa: 28
  0x0496: 1
  0x052e: 1
  0x0538: 1
  0x054f: 2
  0x0561: 4
  0x05c5: 2
  0x05f9: 1
```

`--only-observed` prints no candidate rows, confirming that none of the 165
low-word candidate kinds appears as a selected ref or 155-byte `0x0eb6ac38`
runtime row anywhere under `captures/ps3/traffic`.

A short candidate sample shows the old lead is just the one `ps3_globals_0154`
member of this broader fixed-slot family:

```text
tag=0x809de691 pkg=0x00ef index=0x0691 kind=0xe691 ...
tag=0x80aa94b7 pkg=0x0154 index=0x14b7 kind=0x94b7 ...
tag=0x80b9fb3c pkg=0x01cf index=0x1b3c kind=0xfb3c ...
```

Current interpretation: paired `0x01da` words at support-row offsets
`+0x0c/+0x70` are a package-side family classifier, not a runtime identity
bridge. This weakens direct `0x94b7` Black Garden pushes further: it remains a
local package clue, but no longer has global uniqueness even among rows with
the exact same `0x80801b4c`/`0x25a` support shape.

Checked the nearby paired-offset variant visible in the same CSV:

```sh
python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --size 0x26a --require-offset 0xc --require-offset 0x80 \
  --traffic-root captures/ps3/traffic
```

Result:

```text
candidates=3 pkgs=3 sizes=0x26a:3 runtime_kinds=0 selected_kinds=0
candidate_counts_by_pkg:
  0x0135: 1
  0x0156: 1
  0x065b: 1
candidates:
  tag=0x80a6a557 pkg=0x0135 index=0x0557 kind=0xa557 ...
  tag=0x80aac6eb pkg=0x0156 index=0x06eb kind=0xc6eb ...
  tag=0x814b6ac1 pkg=0x065b index=0x0ac1 kind=0x6ac1 ...
```

The first row is close to the Black Garden definition-package band, so it is a
reasonable package-side lead to record. It still has no selected-reference or
runtime-row evidence, so it should not be tested as a live active quest ID
without an additional materialization bridge.

## 2026-06-19 Exact Definition-Row Filter

Added repeated `--tag <full-row-tag>` filtering and opt-in `--dedupe-tags` to
`tools/analyze_quest_definition_rows.py` so exact package definition/display
rows can be reproduced from mixed row directories without relying on low-word
kind filters.

Verification:

```sh
python3 -m py_compile tools/analyze_quest_definition_rows.py

python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis .d1/runlogs \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --tag 0x80a61334 --tag 0x80a61346 --tag 0x80a61769 --tag 0x80a616cb \
  --dedupe-tags
```

Result:

```text
row 0x80a61334/ref=0x80801806 len=0x1da raw_kind=0x8bf7 public_hash=0x487e56bd quest_index=0x19c3..0x19c5
row 0x80a61346/ref=0x80801806 len=0x1da raw_kind=0x8c09 public_hash=0xd6800f92 quest_index=0x19fc..0x19fe
row 0x80a61769/ref=0x80801806 len=0x1da raw_kind=0x9016 public_hash=0xe4ff884a quest_index=0x1d4a..0x1d4c
row 0x80a616cb/ref=0x80803484 title_hash=0x8639835c(The Black Garden) type_hash=0xbbf83b1e(Quest Step/Quest)
```

This is a reproducible package/readable-name mapping only. It does not change
the active selected-character runtime conclusion: those package raw kinds still
have no durable selected refs or `0x0eb6ac38` runtime rows in the PS3 capture
corpus.

## Addendum: Package Scan Title/Support Co-Occurrence Check

Added `tools/analyze_pkg_scan_cooccurrence.py` to join the saved package-wide
scan CSVs by full row tag and by package. This checks whether the fixed
support-family candidates also carry, or at least sit in the same package as,
known Black Garden title/description hash hits.

Verification:

```sh
python3 -m py_compile tools/analyze_pkg_scan_cooccurrence.py

python3 tools/analyze_pkg_scan_cooccurrence.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --secondary title55=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word55f93db5.csv \
  --secondary desc679=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word679f807e.csv \
  --secondary title863=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word8639835c.csv \
  --secondary word474=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word474.csv

python3 tools/analyze_pkg_scan_cooccurrence.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --primary-size 0x26a --primary-require-offset 0xc --primary-require-offset 0x80 \
  --secondary title55=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word55f93db5.csv \
  --secondary desc679=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word679f807e.csv \
  --secondary title863=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word8639835c.csv \
  --secondary word474=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word474.csv
```

Fixed `ref=0x80801b4c`, size-`0x25a`, `+0x0c/+0x70` primary result:

```text
primary_rows=165 primary_pkgs=29 source_rows=456
title55: rows=1 tag_intersections=0 pkg_intersections=0
desc679: rows=1 tag_intersections=0 pkg_intersections=0
title863: rows=0 tag_intersections=0 pkg_intersections=0
word474: rows=13 tag_intersections=0 pkg_intersections=1 pkg_intersection_rows=2
```

The only same-package `word474` hits are unrelated rows in package `0x0272`;
there are still no same-tag hits and no title/description hash package
co-occurrences.

Nearby size-`0x26a`, `+0x0c/+0x80` variant:

```text
primary_rows=3 primary_pkgs=3 source_rows=456
title55: tag_intersections=0 pkg_intersections=0
desc679: tag_intersections=0 pkg_intersections=0
title863: tag_intersections=0 pkg_intersections=0
word474: tag_intersections=0 pkg_intersections=0
```

Current interpretation: the saved package-wide scan window has no direct
support-family row/title-hash co-occurrence bridge for Black Garden. This does
not prove no materialization bridge exists elsewhere, but it closes the obvious
"same row or same package as title hash" route for the fixed `0x01da` support
candidates and the nearby `0x26a` lead.

## Addendum: Broad Raw Family-Scan BAP Join

Extended `tools/analyze_pkg_family_scan_csv.py` with `--any-ref`,
`--any-size`, `--no-required-offsets`, and `--endian any` so the saved raw
package scans can be joined against BAP observations without the default
`ref=0x80801b4c`, size-`0x25a`, `+0x0c/+0x70` support-row filter. This keeps
the fixed support-row check as the default, but allows a corpus-wide sanity
check for other low-word candidates in the same saved scan.

Verification:

```sh
python3 -m py_compile tools/analyze_pkg_family_scan_csv.py

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --traffic-root captures/ps3/traffic \
  --summary-only

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --traffic-root captures/ps3/traffic \
  --any-ref --any-size --no-required-offsets --endian any --only-observed

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word474.csv \
  --traffic-root captures/ps3/traffic \
  --any-ref --any-size --no-required-offsets --endian any --only-observed

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word474.csv \
  --traffic-root captures/ps3/traffic \
  --ref 0x80801b4c --any-size --no-required-offsets --endian any --only-observed
```

Results:

```text
# Fixed default 0x01da support-row filter
candidates=165 pkgs=29 sizes=0x25a:165 runtime_kinds=0 selected_kinds=0

# Broad raw 0x01da scan
candidates=456 pkgs=108 sizes=... runtime_kinds=0 selected_kinds=0
candidates:

# Broad raw 0x0474 scan
candidates=13 pkgs=12 sizes=... runtime_kinds=0 selected_kinds=0
candidates:

# 0x0474 restricted back to ref=0x80801b4c
candidates=0 pkgs=0 sizes= runtime_kinds=0 selected_kinds=0
candidates:
```

Interpretation: broadening the saved `0x01da` package scan from the fixed
support-row shape to every raw row in the CSV still finds no low-word kind that
appears as a selected-character ref or 155-byte `0x0eb6ac38` runtime row in
the durable PS3 BAP corpus. The nearby saved `0x0474` scan also has no BAP
observation and no `0x80801b4c` support-row candidate. This does not solve the
Black Garden runtime identity, but it removes another obvious low-word
candidate route from the saved package-wide scan window.

## Addendum: Raw Selected-Load Quest Window Comparator

Added `tools/compare_selected_ref_windows.py` to compare raw selected-character
reference windows between two full selected-load snapshots. This is for the
full-load case where `decode_bap_schema_bits.py` leaves the compact
`root.0.3.1` reference table in the residual body and
`tools/summarize_selected_refs.py --raw-scan-runtime-keys` is the reliable
path.

Verification:

```sh
python3 -m py_compile tools/compare_selected_ref_windows.py

python3 tools/compare_selected_ref_windows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --left-label initial --right-label moon \
  --left-context 2 --right-context 2 \
  --max-diff-spans 8
```

Focused result:

```text
initial: ctx=2 seq=0x3 len=20338 raw_hits=2
  bit=0xc60b byte=0x18c1 kind=0x975b meta=1,31,0
  bit=0xc6c0 byte=0x18d8 kind=0x9773 meta=1,20,0
moon: ctx=2 seq=0x1af len=20416 raw_hits=7
  bit=0xc60b byte=0x18c1 kind=0x98ba meta=1,100,2
  bit=0xc6c0 byte=0x18d8 kind=0x9775 meta=1,95,0
  bit=0xc775 byte=0x18ee kind=0x98c1 meta=1,90,0
  bit=0xc82a byte=0x1905 kind=0x97c2 meta=1,94,0
  bit=0xc8df byte=0x191b kind=0x972c meta=1,92,0
  bit=0xc994 byte=0x1932 kind=0x98f3 meta=1,93,0
  bit=0xca49 byte=0x1949 kind=0x9887 meta=1,99,0
diff: spans=4157 common_len=20338 right_extra=78
initial_window: bytes=0x18a1..0x190d len=0x6c
moon_window: bytes=0x18a1..0x197e len=0xdd
```

Interpretation: the Moon-unlocked snapshot's high-slot quest cluster lives in
the same raw bit band as the initial two quest-like refs and expands that local
window from `0x6c` to `0xdd` bytes. The full selected bodies differ in 4,157
small byte spans plus a 78-byte longer right tail, so a broad body diff is too
noisy to identify a simple top-level history field. This narrows the remaining
Black Garden "selected history" hypothesis: the direct clone attempts are not
missing an obvious decoded sparse `root.0.4/0.5/0.7/0.8` companion field in
these full loads; the unresolved state is either the real runtime tuple, raw
ref-table/window contents, or an active Black Garden capture.

## Addendum: Package-Scan Nearest Pair Check

Extended `tools/analyze_pkg_scan_cooccurrence.py` with `--nearest`. The helper
already reported exact same-row and same-package joins between a filtered
primary scan and secondary title/hash scans; the new mode reports nearest
primary/secondary pairs by package id and row index, which helps determine
whether a negative exact join still leaves an obvious adjacent package clue.

Verification:

```sh
python3 -m py_compile tools/analyze_pkg_scan_cooccurrence.py

python3 tools/analyze_pkg_scan_cooccurrence.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --primary-word 0x1da \
  --secondary title=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word55f93db5.csv \
  --secondary desc=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word679f807e.csv \
  --secondary title2=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word8639835c.csv \
  --nearest 8 --limit 5
```

Focused result:

```text
primary_rows=165 primary_pkgs=29 source_rows=456

secondary=title rows=1 pkgs=1 tag_intersections=0 pkg_intersections=0 pkg_intersection_rows=0
nearest_pairs_by_pkg_index:
  pkg_delta=0x28 index_delta=0x1070 tag_delta=0x51070 primary=0x80aa94b7/pkg=0x0154/idx=0x14b7/ref=0x80801b4c secondary=0x80a58447/pkg=0x012c/idx=0x0447/ref=0x8080035a/word=0x55f93db5

secondary=desc rows=1 pkgs=1 tag_intersections=0 pkg_intersections=0 pkg_intersection_rows=0
nearest_pairs_by_pkg_index:
  pkg_delta=0x28 index_delta=0x1070 tag_delta=0x51070 primary=0x80aa94b7/pkg=0x0154/idx=0x14b7/ref=0x80801b4c secondary=0x80a58447/pkg=0x012c/idx=0x0447/ref=0x8080035a/word=0x679f807e

secondary=title2 rows=0 pkgs=0 tag_intersections=0 pkg_intersections=0 pkg_intersection_rows=0
```

I also rechecked the saved `0x0474` low-word scan:

```sh
python3 tools/analyze_pkg_scan_cooccurrence.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word474.csv \
  --primary-word 0x474 \
  --primary-ref 0x80801b4c --primary-size 0x25a \
  --primary-require-offset 0x0c --primary-require-offset 0x70 \
  --secondary title=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word55f93db5.csv \
  --secondary desc=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word679f807e.csv \
  --nearest 5 --limit 5
```

That restricted `0x0474` pass has `primary_rows=0`, so there are no nearest
support/title pairs for that candidate.

Interpretation: `0x80aa94b7` remains the nearest fixed-slot `0x01da`
support-family clue to the saved Black Garden title/description hash row, but
it is still in a different package (`0x0154` versus `0x012c`) and the helper
finds no same-tag or same-package title/hash co-occurrence. Combined with the
existing `runtime_kinds=0` and `selected_kinds=0` corpus joins, this keeps
`0x94b7` as a package-side lead only. The saved scans still do not expose the
package-to-active-runtime materialization bridge needed to add Black Garden as
a real active quest.

## Addendum: Parent-Band Support Family Join

Added `tools/analyze_pkg_support_parent_families.py` to join parent-table
memberships to extracted `ref=0x80801b4c` support child-row family fields. This
turns the active-band contrast into one reproducible command instead of
combining parent-table and support-child outputs manually.

Verification:

```sh
python3 -m py_compile tools/analyze_pkg_support_parent_families.py

python3 tools/analyze_pkg_support_parent_families.py \
  --support-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-tag 0x80aa9895 --parent-tag 0x80aa94a3 \
  --target-family 0x000001da \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x98c1 \
  --mark-kind 0x98f3 --mark-kind 0x94b7

python3 tools/analyze_pkg_support_parent_families.py \
  --support-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --target-family 0x000001da --only-target-family
```

Focused result:

```text
support_rows=1593 parent_rows=2 target_families=0x000001da
parent=0x80aa94a3/ref=0x80801ab5(D1 SEntityModel/B51A8080)
  record_group start=0x100 stride=0x24 unique_children=17 records=60
  support_rows=17 missing=0 target_family_hits=1 marked_hits=1
  target_children 0x80aa94b7
  marked_children 0x80aa94b7
parent=0x80aa9895/ref=0x80801b37
  flat_run start=0x80 count=81 first=0x80aa98a5 last=0x80aa98f5
  unique_children=81 records=81 support_rows=81 missing=0
  target_family_hits=0 marked_hits=4
  family_counts 0x00000118/0x00000118:54,0x00000242/0x00000242:27
  marked_children 0x80aa98b5,0x80aa98ba,0x80aa98c1,0x80aa98f3
```

The broad target-family scan over both current parent-table directories also
finds only `0x80aa94a3 -> 0x80aa94b7` for fixed family `0x01da`.

Interpretation: the active flat parent band has no Black Garden-family support
row. `0x80aa94b7` remains the only current parent-table child with fixed
`0x01da` family fields, but it sits in `0x80801ab5` entity-model context, not
in the active `0x80aa9895/ref=0x80801b37` flat run that contains observed
active quest controls. This strengthens the current negative for direct
`0x94b7/0x188f` active-quest pushes and does not solve the Black Garden
runtime identity.

## Addendum: Same-Reference Active Parent-Class Sweep

Broadened the previous `0x80aa9895/ref=0x80801b37` active-band check from the
single known parent row to the `0x80aa...` subset of rows sharing that parent
class in the merged package set.

First, `tag_meta --same-reference` from active parent row `0x80aa9895` reports
`643` rows in class `0x80801b37`; filtering the listing to `0x80aa...` tags
gives `50` relevant parent rows:

```sh
.d1/tiger-pkg/target/debug/examples/tag_meta \
  .d1/runlogs/pkg-merged-packages-hard 80aa9895 \
  -v d1_ttk -p ps3 --same-reference |
  rg -c '^    .*tag=0x80aa'
```

Extracted those 50 parent rows to
`.d1/quest-analysis/active-parent-sameref-80aa-20260619/` with the
Docker/Oodle `tag_meta` path, then added
`tools/analyze_pkg_support_parent_tables.py --child-tags-only` to derive the
support-child extraction set from flat runs and record groups:

```sh
python3 -m py_compile tools/analyze_pkg_support_parent_tables.py

python3 tools/analyze_pkg_support_parent_tables.py \
  .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --child-tags-only | wc -w
```

That prints `2916`. Extracting those 2,916 children to
`.d1/quest-analysis/active-parent-sameref-child-support-20260619/` succeeded
and produced 11 MB of local support-row payloads.

The target-family checks are both empty:

```sh
python3 tools/analyze_pkg_support_parent_families.py \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --target-family 0x000001da --only-target-family

python3 tools/analyze_pkg_support_child_rows.py \
  .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --family 0x000001da --only-family-hits
```

The first command prints only:

```text
support_rows=2916 parent_rows=50 target_families=0x000001da
```

The second command prints no rows. Raw target-word scanning for
`0x000001da`/`0x01da0000` over the same child set also prints zero rows.

Interpretation: the currently extracted `0x80aa.../0x80801b37`
active-parent-class row family does not contain a Black Garden-family support
child. This is broader than the earlier `0x80aa9895` band check and closes the
obvious sibling-parent route in the merged package set. It still does not
solve Black Garden's selected-character runtime kind/body/tail; it makes an
active Black Garden capture, a different package materialization class, or a
non-`0x80801b37` mapping route more likely than another direct `0x94b7`
variant.

## Addendum: Package Raw Kind vs Active Runtime Join

Extended `tools/analyze_quest_definition_rows.py` so `--kind-table-row` can be
paired with `--traffic-root` or `--jsonl`. The active kind-table annotation now
prints selected-reference and runtime-row counts for each package-side raw kind
resolved through `0x80a5f178`.

Verification:

```sh
python3 -m py_compile tools/analyze_quest_definition_rows.py

python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/black-garden-idda-family-20260618 \
  .d1/quest-analysis/black-garden-kind-table-targets-20260619 \
  .d1/quest-analysis/known-quest-title-tags-20260618 \
  .d1/quest-analysis/observed-kind-definition-tags \
  --tag 0x80a61334 --tag 0x80a61346 --tag 0x80a61769 \
  --tag 0x80a616cb \
  --tag 0x80a619c3 --tag 0x80a619c4 --tag 0x80a619c5 \
  --tag 0x80a619fc --tag 0x80a619fd --tag 0x80a619fe \
  --tag 0x80a61d4a --tag 0x80a61d4b --tag 0x80a61d4c \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic

python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/nothing-left-idec-family-20260618 \
  .d1/quest-analysis/known-quest-title-tags-20260618 \
  --tag 0x80a60f5b --tag 0x80a61463 --tag 0x80a61493 \
  --tag 0x80a614a0 --tag 0x80a61ba6 --tag 0x80a615e4 \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --kind-min 0x8000 --kind-max 0x98ff \
  --kind 0x8bf7 --kind 0x8c09 --kind 0x9016 \
  --kind 0x9270 --kind 0x9271 --kind 0x9272 \
  --kind 0x92c6 --kind 0x92c7 --kind 0x92c8 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --kind 0x94b7
```

Focused Black Garden rows:

```text
0x80a61334 -> raw_kind=0x8bf7 selected_refs=0 runtime_rows=0
0x80a61346 -> raw_kind=0x8c09 selected_refs=0 runtime_rows=0
0x80a61769 -> raw_kind=0x9016 selected_refs=0 runtime_rows=0
0x80a619c3..0x80a619c5 -> raw_kind=0x9270..0x9272 selected_refs=0 runtime_rows=0
0x80a619fc..0x80a619fe -> raw_kind=0x92c6..0x92c8 selected_refs=0 runtime_rows=0
```

Known rendered `Nothing Left but the Fall` controls resolve package-side raw
kinds `0x881e`, `0x8d26`, `0x8d56`, `0x8d63`, and `0x93dd`; each also reports
`selected_refs=0` and `runtime_rows=0`.

The support/runtime join keeps the contrast sharp: the package-side Black
Garden and known rendered package raw kinds have no selected/runtime evidence,
while observed active runtime kinds `0x98b5`, `0x98ba`, `0x98c1`, and
`0x98f3` still have selected refs, runtime rows, and flat
`0x80aa9895/ref=0x80801b37` parent membership. Interpretation: the active
`0x80a5f178` table identifies package/investment rows for quests, not the
selected-character active quest runtime IDs the server must emit. Future Black
Garden work should look for a materialization bridge or an active capture, not
try package raw kinds as direct active quest IDs.

## Addendum: Package CSV Parent-Group Join

Extended `tools/analyze_pkg_family_scan_csv.py` with:

- repeated `--parent-row-dir` to join saved package-wide CSV candidate kinds
  against extracted support parent rows;
- repeated `--mark-kind` to mark parent groups that contain observed active
  quest controls;
- `--only-parented` and `--only-parent-with-mark` filters for focused output.

Verification:

```sh
python3 -m py_compile tools/analyze_pkg_family_scan_csv.py

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --word 0x1da --any-ref --any-size --no-required-offsets --endian any \
  --traffic-root captures/ps3/traffic \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x9775 \
  --mark-kind 0x98c1 --mark-kind 0x98f3 --mark-kind 0x972c \
  --mark-kind 0x9887 \
  --summary-only

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --ref 0x80801b4c --size 0x25a --word 0x1da --endian be \
  --traffic-root captures/ps3/traffic \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x9775 \
  --mark-kind 0x98c1 --mark-kind 0x98f3 --mark-kind 0x972c \
  --mark-kind 0x9887 \
  --only-parent-with-mark --limit 20
```

Results:

```text
# Broad raw 0x01da scan
candidates=456 pkgs=108 ... runtime_kinds=0 selected_kinds=0 parent_kinds=23 marked_parent_kinds=0

# Fixed support-row filter
candidates=165 pkgs=29 sizes=0x25a:165 runtime_kinds=0 selected_kinds=0 parent_kinds=2 marked_parent_kinds=0
candidates:
```

Printing `--only-parented` confirms that `0x80aa94b7` still appears only in
the `0x80aa94a3/ref=0x80801ab5` SEntityModel record group, with no marked
active quest controls in that group:

```text
tag=0x80aa94b7 pkg=0x0154 index=0x14b7 kind=0x94b7
  parent=record:0x80aa94a3/0x80801ab5(D1 SEntityModel/B51A8080):...:marks=-
```

Interpretation: broadening from the fixed Black Garden support lead to every
saved package-wide `0x01da` candidate, then joining those candidates to the
currently extracted parent-table rows, still finds no candidate that shares a
parent group with observed active quest runtime controls
`0x98b5/0x98ba/0x9775/0x98c1/0x98f3/0x972c/0x9887`. This closes the current
"same parent group as an active quest control" route for the saved extracts;
it does not solve the missing active Black Garden runtime ID.

## Addendum: `0x94b7` Active Item-Kind Collision

Checked the direct low-word Black Garden candidate against the active item-kind
table:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-compact-kind 0x94b7 \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin
```

Result:

```text
compact_kind=0x94b7
schema_decoded_package_entry_value=0x14b7
candidate_globals_tag=0x80aa94b7
candidate_globals_package=0x0154
candidate_globals_entry_index=0x14b7
kind_table_hits=1
  row_offset=0xf8b4 row_base=0x4 decoded_index=0x14b7
  compact_kind_raw=0x94b7 public_hash=0x4b7a2b71 row_tag=0x80a625ef
observed_runtime_keys=0 captures=0
```

Extracted the resolved row with `tag_meta`:

```text
ps3_investment_globals_0131_5.pkg 305:05ef tag=0x80a625ef ref=0x80801806 type=0x10 subtype=0x00 block=62 offset=0x20270 size=0x152/338
  referenced-by count=0
  extracted 338 bytes to /repo/.d1/quest-analysis/item-kind-94b7/80a625ef_ref-80801806_type-10_subtype-00.bin
```

Then decoded it with the quest-definition helper:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/item-kind-94b7 \
  --tag 0x80a625ef --dedupe-tags \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic
```

Focused output:

```text
row 0x80a625ef/ref=0x80801806(D1 InventoryItemDefinition/06188080) len=0x152
  shape_or_size_00=0x00000152(matches_len) hash_or_id_30=0x4b7a2b71 hash_or_id_34=0x811c9dc5 word70=0xb2084c93
  active_kind_table=raw_kind=0x94b7:decoded=0x14b7:public_hash=0x4b7a2b71:offset=0xf8b4:selected_refs=0:runtime_rows=0
```

Interpretation: low-word `0x94b7` is not a clean active-quest selector. It is
a real active item-kind-table entry resolving to an
`InventoryItemDefinition`-shaped row (`0x80a625ef`) with public hash
`0x4b7a2b71`. That collision explains why live `0x94b7` Quest UI probes can
materialize item-like/Jade Rabbit content and further weakens the direct
`0x94b7/0x188f` and `0x94b7/0x188b` push route. Keep
`0x80aa94b7/ref=0x80801b4c` as package-side Black Garden support evidence,
but do not treat raw `0x94b7` as the selected-character Black Garden runtime
kind without a materialization bridge or an active Black Garden capture.

## Addendum: Observed Active-Quest Runtime Mapping Table

Re-ran the active support/runtime join for the current observed quest-like
runtime kinds:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --kind 0x94b7 --kind 0x972c --kind 0x975b --kind 0x9773 \
  --kind 0x9775 --kind 0x97c2 --kind 0x9887 --kind 0x98b5 \
  --kind 0x98b9 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --kind-min 0x9400 --kind-max 0x98ff
```

Focused result:

```text
0x94b7 Black Garden package candidate; live-negative/Jade Rabbit
  selected_refs=- runtime_rows=- support=0x80aa94b7/ref=0x80801b4c parent=0x80aa94a3/ref=0x80801ab5
0x972c Bounty Hunter / Complete a Bounty
  selected_refs=ctx697 slot282 meta1,92,- plus full snapshot runtime_rows=2 tails=0x0d93
0x975b initial selected snapshot quest-like unknown
  selected_refs=raw initial rows runtime_rows=10 tails=0x0f43
0x9773 initial selected snapshot quest-like unknown
  selected_refs=raw initial rows runtime_rows=10 tails=0x1003 support=0x80aa9773/ref=0x80801b4c
0x9775 Patrols 101 / A Lay of the Land
  selected_refs=ctx731 slot279 meta-,95,- plus full snapshot runtime_rows=2 tails=0x1013
0x97c2 Path of the Striker / Slay Enemies
  selected_refs=ctx729 slot281 meta-,94,- plus full snapshot runtime_rows=2 tails=0x129b
0x9887 Against the Hive / The Dark Beyond
  selected_refs=ctx735 slot284 meta1,99,- plus full snapshot runtime_rows=2 tails=0x1974
0x98b5 Nothing Left but the Fall progression row
  selected_refs=ctx24 slot278 meta-,61,- runtime_rows=1 tails=0x1b3b support=0x80aa98b5 parent=0x80aa9895
0x98b9 observed transient slot-278 quest-like row before 0x98ba
  selected_refs=ctx733 slot278 meta-,97,0 runtime_rows=1 tails=0x1b63 support=0x80aa98b9 parent=0x80aa9895
0x98ba Nothing Left but the Fall / The Last Array
  selected_refs=ctx748 slot278 meta-,100,0 plus full snapshot runtime_rows=2 tails=0x1b6b support=0x80aa98ba parent=0x80aa9895
0x98c1 Legend of the Titan / Front Lines
  selected_refs=ctx607 slot280 meta-,90,- plus full snapshot runtime_rows=2 tails=0x1ba3 support=0x80aa98c1 parent=0x80aa9895
0x98f3 observed high-slot unknown; not proven Black Garden
  selected_refs=ctx726 slot283 meta1,93,- plus full snapshot runtime_rows=2 tails=0x1d8b support=0x80aa98f3 parent=0x80aa9895
```

Interpretation: the active runtime side is clearer for observed quests than it
is for Black Garden. The readable mapping for several active runtime kinds is
supported by selected-reference/runtime observations and, for the `0x98xx`
band, active parent membership under `0x80aa9895/ref=0x80801b37`. Black Garden
still lacks the required selected/runtime observation; its package support lead
remains `0x80aa94b7`, while direct low-word `0x94b7` is now both unobserved in
retail active state and contaminated by active item-kind resolution.

## Addendum: Local Runlog Black Garden Candidate Join

Re-ran the package-wide fixed support-family join over both durable captures
and ignored local runlogs:

```sh
python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --ref 0x80801b4c --size 0x25a --word 0x1da --endian be \
  --traffic-root captures/ps3/traffic --summary-only

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --ref 0x80801b4c --size 0x25a --word 0x1da --endian be \
  --traffic-root .d1/runlogs --summary-only

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --ref 0x80801b4c --size 0x25a --word 0x1da --endian be \
  --traffic-root .d1/runlogs --only-observed --limit 20

python3 tools/summarize_runtime_rows.py \
  --traffic-root .d1/runlogs --kind 0x94b7 --length 155
```

Durable capture result stays fully negative:

```text
candidates=165 pkgs=29 sizes=0x25a:165 runtime_kinds=0 selected_kinds=0 parent_kinds=0 marked_parent_kinds=0
```

Local runlogs show one observed candidate:

```text
candidates=165 pkgs=29 sizes=0x25a:165 runtime_kinds=1 selected_kinds=1 parent_kinds=0 marked_parent_kinds=0
candidates:
  tag=0x80aa94b7 pkg=0x0154 index=0x14b7 kind=0x94b7 ref=0x80801b4c size=0x25a word=0x000001da offsets=be@0xc,be@0x70 label=Black_Garden_package_candidate;_live-negative_Jade_Rabbit runtime=rows=7 tails=0x188b,0x188f,0x1d4c selected=sparse:ctx61:slot285;raw:ctx61:slot-;sparse:ctx61:slot283;+11 parent=-
```

Those runtime rows are exactly the known synthetic diagnostic rows:

```text
.d1/runlogs/black-garden-cluster-append-slot285-direct-20260619/decrypted_bap.jsonl: kind=0x94b7 tail16=0x188f key=0x60000019d5b194b7
.d1/runlogs/black-garden-cluster-replace98f3-20260618/decrypted_bap.jsonl: kind=0x94b7 tail16=0x188f key=0x60000019d5b194b7
.d1/runlogs/black-garden-diagnostic-20260618-014904/decrypted_bap.jsonl: kind=0x94b7 tail16=0x188f key=0x60000019d5b194b7
.d1/runlogs/black-garden-diagnostic-slot283-20260618-030934/decrypted_bap.jsonl: kind=0x94b7 tail16=0x188f key=0x60000019d5b194b7
.d1/runlogs/black-garden-meta0-20260618-continue1/decrypted_bap.jsonl: kind=0x94b7 tail16=0x188f key=0x60000019d5b194b7
.d1/runlogs/black-garden-tail188b-meta0-20260618-continue1/decrypted_bap.jsonl: kind=0x94b7 tail16=0x188b key=0x60000019d5b194b7
.d1/runlogs/black-garden-tail1d4c-meta0-20260619/decrypted_bap.jsonl: kind=0x94b7 tail16=0x1d4c key=0x60000019d5b194b7
```

Interpretation: broadening the Black Garden support-family join to local
runlogs does not reveal an active Black Garden capture or an alternate
candidate. It only rediscovers our synthetic `0x94b7` probes, which are
already live-negative or diagnostic. The Black Garden runtime identity remains
unproven.

## Addendum: Current Runtime-Kind Name Map Rerun

Re-ran the package definition and support/runtime joins that separate readable
package rows from selected-character active quest runtime rows.

Commands:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/black-garden-idda-family-20260618 \
  .d1/quest-analysis/black-garden-kind-table-targets-20260619 \
  .d1/quest-analysis/known-quest-title-tags-20260618 \
  .d1/quest-analysis/observed-kind-definition-tags \
  --tag 0x80a61334 --tag 0x80a61346 --tag 0x80a61769 \
  --tag 0x80a616cb \
  --tag 0x80a619c3 --tag 0x80a619c4 --tag 0x80a619c5 \
  --tag 0x80a619fc --tag 0x80a619fd --tag 0x80a619fe \
  --tag 0x80a61d4a --tag 0x80a61d4b --tag 0x80a61d4c \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic

python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/nothing-left-idec-family-20260618 \
  .d1/quest-analysis/known-quest-title-tags-20260618 \
  --tag 0x80a60f5b --tag 0x80a61463 --tag 0x80a61493 \
  --tag 0x80a614a0 --tag 0x80a61ba6 --tag 0x80a615e4 \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --kind-min 0x8000 --kind-max 0x98ff \
  --kind 0x8bf7 --kind 0x8c09 --kind 0x9016 \
  --kind 0x9270 --kind 0x9271 --kind 0x9272 \
  --kind 0x92c6 --kind 0x92c7 --kind 0x92c8 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --kind 0x94b7
```

Readable Black Garden package rows still resolve cleanly:

```text
0x80a616cb title hash 0x8639835c = The Black Garden
0x80a61334 -> raw_kind=0x8bf7 selected_refs=0 runtime_rows=0
0x80a61346 -> raw_kind=0x8c09 selected_refs=0 runtime_rows=0
0x80a61769 -> raw_kind=0x9016 selected_refs=0 runtime_rows=0
0x80a619c3..0x80a619c5 -> raw_kind=0x9270..0x9272 selected_refs=0 runtime_rows=0
0x80a619fc..0x80a619fe -> raw_kind=0x92c6..0x92c8 selected_refs=0 runtime_rows=0
```

Known rendered package rows such as `Nothing Left but the Fall` likewise map
through active `0x80a5f178` to package raw kinds (`0x881e`, `0x8d26`,
`0x8d56`, `0x8d63`, `0x93dd`) with zero selected refs/runtime rows. The
support/runtime join still maps the observed active rows instead:

```text
0x98b5 Nothing Left but the Fall progression row slot278 tail=0x1b3b
0x98ba Nothing Left but the Fall / The Last Array slot278 tail=0x1b6b
0x98c1 Legend of the Titan / Front Lines slot280 tail=0x1ba3
0x98f3 observed high-slot unknown; not proven Black Garden slot283 tail=0x1d8b
0x94b7 Black Garden package candidate; live-negative/Jade Rabbit selected_refs=0 runtime_rows=0
```

Interpretation: the readable package-name layer is now well separated from the
runtime active-quest layer. Existing durable captures map several active
runtime kinds to readable labels, but Black Garden remains package-only
evidence without a selected-character runtime identity.

## Addendum: Support-Graph Bridge From `0x80aa94b7`

Revisited the package row graph after noticing the README's older graph
negative was too broad. The current extracted graph has `5,337` unique rows
from `.d1/quest-analysis` and `.d1/runlogs`.

Readable Black Garden title/display rows still do not bridge to the active
support band:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80a616cb --source 0x80a5e1b5 \
  --target 0x80aa94b7 --target 0x80aa94b8 \
  --target 0x80aa98b9 --target 0x80aa98d4 --target 0x80aa9895 \
  --max-depth 12 --max-paths 10 --undirected --show-reachable-targets
```

Result:

```text
rows=5337 graph_edges=17956 sources=2 targets=5 mode=undirected scan=aligned
shortest_paths=0 max_depth=12
reachable_targets=0
```

But the Black Garden support lead does have a support-graph path into the
observed active parent band:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b5 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 10 --max-paths 10 --undirected --show-reachable-targets
```

Shortest path examples:

```text
0x80aa94b7/ref=0x80801b4c
  --reverse:be@0x16c--> 0x80aa94a3/ref=0x80801ab5
  --be@0x1d8--> 0x80aa94b8/ref=0x80801b4c
  --be@0x60--> 0x80aac83d/ref=0x80aac83e
  --reverse:be@0x64--> 0x80aaa050/ref=0x80801b4c
  --be@0x1c--> 0x80aad7e5/ref=0x80aad7e7
  --reverse:be@0x1c--> 0x80aa98b9/ref=0x80801b4c
  --reverse:be@0xd0--> 0x80aa9895/ref=0x80801b37

0x80aa94b7/ref=0x80801b4c
  --reverse:be@0x16c--> 0x80aa94a3/ref=0x80801ab5
  --be@0x1d8--> 0x80aa94b8/ref=0x80801b4c
  --be@0x60--> 0x80aac83d/ref=0x80aac83e
  --reverse:be@0x64--> 0x80aaa06b/ref=0x80801b4c
  --be@0x1c--> 0x80aad7e6/ref=0x80aad7e8
  --reverse:be@0x1c--> 0x80aa98d4/ref=0x80801b4c
  --reverse:be@0x13c--> 0x80aa9895/ref=0x80801b37
```

The explicit reachable-target check reports:

```text
reachable_targets=5
  depth=7 0x80aa9895/ref=0x80801b37
  depth=8 0x80aa98b5/ref=0x80801b4c
  depth=8 0x80aa98ba/ref=0x80801b4c
  depth=8 0x80aa98c1/ref=0x80801b4c
  depth=8 0x80aa98f3/ref=0x80801b4c
```

Support/runtime check for the bridge rows:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --kind 0x94b7 --kind 0x94b8 --kind 0x98b9 --kind 0x98d4 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3
```

Relevant output:

```text
0x94b7 Black_Garden_package_candidate;_live-negative/Jade_Rabbit
  selected_refs=- runtime_rows=- support=0x80aa94b7 ... tail_candidate=0x188f
  parent=record:0x80aa94a3/0x80801ab5 offsets 0x16c/0x190/0x1b4
0x94b8
  selected_refs=- runtime_rows=- support=0x80aa94b8 ... w0c/w70=0x0000027e
  parent=record:0x80aa94a3/0x80801ab5 offsets 0x1d8/0x1fc/0x220
0x98b9 observed_transient_slot-278_quest-like_row_before_0x98ba
  selected_refs=ctx733 slot278 meta-,97,0 runtime_rows=1 tail=0x1b63
  parent=flat:0x80aa9895/0x80801b37 index=20 offset=0xd0
0x98d4
  selected_refs=- runtime_rows=- support=0x80aa98d4
  parent=flat:0x80aa9895/0x80801b37 index=47 offset=0x13c
```

Interpretation: this is the first extracted-row bridge from the Black Garden
support lead into the active quest support family, but it is not a readable
title bridge and not yet an active Black Garden runtime identity. It suggests
future Black Garden probes should inspect the `0x94b8 -> 0x98b9/0x98d4`
support-family relation and the `0x80aac83d`/`0x80aad7e5`/`0x80aad7e6`
materializer-like rows, rather than repeating direct `0x94b7` pushes.

## Addendum: Re-run Support Bridge And `0x98d4` Candidate

Re-ran the row graph and runtime/support mapping after the current tracker
updates:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b9 --target 0x80aa98d4 \
  --target 0x80aa98ba --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 10 --undirected --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80a616cb --source 0x80a5e1b5 \
  --target 0x80aa9895 --target 0x80aa98b9 --target 0x80aa98d4 \
  --max-depth 12 --undirected --show-reachable-targets

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x94b7 --kind 0x94b8 --kind 0x98b9 --kind 0x98d4 \
  --pkg-row-dir .d1/quest-analysis --pkg-row-dir .d1/runlogs \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619
```

Current result:

- `0x80aa94b7` reaches `0x80aa98b9` and `0x80aa98d4` at graph depth `6`,
  and reaches active flat parent `0x80aa9895` at depth `7`.
- The readable Black Garden title rows `0x80a616cb` and `0x80a5e1b5` still
  reach zero active support targets through depth `12`.
- Support mapping still shows no durable selected refs or runtime rows for
  `0x94b7`, `0x94b8`, or `0x98d4`. `0x98b9` remains the only observed bridge
  row in that local band, with a transient selected ref/runtime row and tail
  `0x1b63`.

Interpretation: `0x98d4` is now the most precise support-family runtime probe
candidate produced by the package graph, but it is not a solved Black Garden
runtime identity. The Black Garden add-quest deliverables stay open until a
runtime row/title mapping or live UI proof exists.

## Addendum: `0x98d4` Support-Child And Tail Recheck

Compared `0x98d4` against nearby observed active-family support rows:

```sh
python3 tools/analyze_quest_support_children.py \
  .d1/quest-analysis .d1/runlogs \
  --kind 0x98b9 --kind 0x98d4 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --anchor 0x80a616cb --anchor 0x80a5e1b5 --anchor 0x8639835c \
  --anchor 0x55f93db5 --anchor 0x679f807e --anchor 0x80aa94b7 \
  --depth 2

python3 tools/analyze_quest_tail_selectors.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir .d1/quest-analysis --pkg-row-dir .d1/runlogs \
  --candidate-kind 0x98d4 --candidate-kind 0x98b9 \
  --candidate-kind 0x98ba --candidate-kind 0x98c1 --candidate-kind 0x98f3

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80aa98d4 \
  --target 0x80a616cb --target 0x80a5e1b5 --target 0x80d00005 \
  --target 0x80d000a4 --target 0x80aa94b7 --target 0x80aa94b8 \
  --max-depth 8 --undirected --show-reachable-targets
```

Current result:

- `0x80aa98d4` is a `0x198`-byte `0x80801b4c` support row with
  `w0c/w70=0x118`, matching the normal active-family `0x98b9/0x98ba/0x98c1`
  support shape.
- Its main children are `0x80aad68d`, `0x80aad7e6`, and shared
  `0x80aac7ed`; none contain the known Black Garden title rows/hashes or
  `0x80aa94b7` as an immediate anchor.
- The row graph from `0x80aa98d4` reaches `0x80aa94b8` at depth `4` and
  `0x80aa94b7` at depth `6`, confirming the support-family bridge is
  bidirectional in the extracted graph but still indirect.
- Observed tail selectors in the durable captures place `0x98b9`, `0x98ba`,
  and `0x98c1` in a `kind - (tail >> 3) = 0x954d` band with low flags `3`.
  If `0x98d4` follows that band, the runtime tail hypothesis is `0x1c3b`.

Ignored local runlogs already contain synthetic `0x98d4` rows, but they are
not usable identity evidence:

```sh
find .d1/runlogs -path '*decrypted_bap.jsonl' -print0 |
  xargs -0 python3 tools/summarize_runtime_rows.py \
    --kind 0x98d4 --length 155
```

Those rows come from June 17 destination-unlock synthetic/focused sweeps such
as `v2-dest-unlock-synthetic-98b0-98da-20260617` and
`v2-dest-unlock-broad-family-sweep-20260617-055328`. They use artificial keys
like `0x60000019d60098d4` and tail `0x1ba3`, so they are diagnostic history,
not a durable active Black Garden capture.

Interpretation: the next targeted Black Garden probe should use the package
support-family candidate `kind=0x98d4` with a tail grounded in the observed
selector band (`0x1c3b` hypothesis), not the earlier synthetic sweep tail
`0x1ba3`. This remains a hypothesis until live Quest UI proof or a real active
Black Garden capture confirms the readable title.

## Addendum: Live `0x98d4` Append Result

Ran the next support-family candidate live from a clean stopped RPCS3/server
state. The run directory was:

```text
.d1/runlogs/black-garden-98d4-tail1c3b-append-20260619/
```

Server mode:

```sh
-bap-push-mode 'black-garden-quest-diagnostic?cluster=append&kind=0x98d4&tail=0x1c3b&slot=285&meta=1,100,0'
-bap-push-trigger post-keepalive-45
-bap-trace-jsonl .d1/runlogs/black-garden-98d4-tail1c3b-append-20260619/decrypted_bap.jsonl
```

Transport result:

- The deterministic Quest-page flow reached the baseline `2/32` Quest page.
- The push fired at keepalive `45` as BAP `0x7b`, payload len `1792`, sha256
  prefix `dd4c0c4c13c94db3`, local context `60`, sequence `0x107`.
- RPCS3 and the client stayed connected through later keepalives until manual
  shutdown. This candidate is packet-safe; it is not a freeze trigger.

Decoded selected-character rows from the emitted packet:

```text
ctx=60 seq=0x107 len=383 count=101 entries=8
  slot=278 kind=0x98ba key=0x60000019d5b19243 meta=1,100,2
  slot=279 kind=0x9775 key=0x60000019d5b19e1f meta=1,95,0
  slot=280 kind=0x98c1 key=0x60000019d5b18597 meta=1,90,0
  slot=281 kind=0x97c2 key=0x60000019d5b19b57 meta=1,94,0
  slot=282 kind=0x972c key=0x60000019d5b18973 meta=1,92,0
  slot=283 kind=0x98f3 key=0x60000019d5aac2d9 meta=1,93,0
  slot=284 kind=0x9887 key=0x60000019d5b17f56 meta=1,99,0
  slot=285 kind=0x98d4 key=0x60000019d5b194b7 meta=1,100,0
```

Runtime children decoded from the same push:

```text
0x98ba key=0x60000019d5b19243 tail=0x1b6b sha=466072d5
0x9775 key=0x60000019d5b19e1f tail=0x1013 sha=255b4038
0x98c1 key=0x60000019d5b18597 tail=0x1ba3 sha=dc7e30dc
0x97c2 key=0x60000019d5b19b57 tail=0x129b sha=667c192d
0x972c key=0x60000019d5b18973 tail=0x0d93 sha=98662788
0x98f3 key=0x60000019d5aac2d9 tail=0x1d8b sha=daa45571
0x9887 key=0x60000019d5b17f56 tail=0x1974 sha=e4e0364c
0x98d4 key=0x60000019d5b194b7 tail=0x1c3b sha=b46f8e59
```

UI result:

- `current-screen.png` shows the pre-push baseline `2/32` Quest page with
  `A Titan Rises / Retrieve Your Ship` and
  `Legend of the Titan / Early Days`.
- `post-push-quests.png` shows the Quest page at `8/32`, page `1/2`. It adds
  accepted cards including `House of Wolves / Talk to Petra`,
  `Nothing Left but the Fall / The Last Array`,
  `Patrols 101 / A Lay of the Land`,
  `Legend of the Titan / Front Lines`,
  `Path of the Striker / Slay Enemies`,
  `Crucible Forged / Staking a Claim`, and the side bounty overlay
  `Bounty Hunter / Complete a Bounty`.
- The final cursor probe hovered `Legend of the Titan / Front Lines`; page 2
  was not successfully captured in this run. The candidate append is still a
  live negative for `The Black Garden` because no visible page-1 card, tooltip,
  or notification showed that title, and the new bottom-right main-grid card is
  consistent with the appended `0x98d4` row rendering as
  `Crucible Forged / Staking a Claim`.

Verdict: the `0x98d4/0x1c3b` support-family append is structurally accepted
and appears to render an ordinary Crucible quest card, not `The Black Garden`.
The support graph bridge through `0x80aa98d4` is therefore useful package
context, but still not the active Black Garden runtime identity.

## Addendum: Regenerated Package/Runtime Constraint Check

After returning `main` to the clean reverted server state, I restored this
research branch and reran the package/runtime analyzers against the current
local extracts and the 22 durable decrypted traffic captures.

Commands:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis .d1/runlogs \
  --tag 0x80a61334 --tag 0x80a61346 --tag 0x80a61769 \
  --tag 0x80a616cb --tag 0x80a5f178 --dedupe-tags \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic \
  --traffic-kind-min 0x8bf0 --traffic-kind-max 0x9900 \
  --target-u16 0x01da --target-u16 0x188f --target-u16 0x1d4c \
  --target-u16 0x94b7 --target-u16 0x98d4 \
  --target-u16 0x98ba --target-u16 0x98c1 --target-u16 0x98f3

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --candidate-kind 0x94b7 --candidate-kind 0x98d4 \
  --candidate-kind 0x98ba --candidate-kind 0x98c1 --candidate-kind 0x98f3 \
  --kind-min 0x9400 --kind-max 0x9900 --length 155

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --ref 0x80801b4c --size 0x25a --word 0x000001da \
  --require-offset 0x0c --require-offset 0x70 \
  --traffic-root captures/ps3/traffic --runtime-length 155 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --mark-kind 0x98ba --mark-kind 0x98c1 --mark-kind 0x98f3 \
  --mark-kind 0x98d4 --mark-kind 0x94b7 --limit 80

python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  .d1/quest-analysis/support-parent-tables-20260618-more \
  --traffic-root captures/ps3/traffic \
  --target-tag 0x80aa94b7 --target-tag 0x80aa98d4 \
  --target-tag 0x80aa98ba --target-tag 0x80aa98c1 \
  --target-tag 0x80aa98f3 --ignore-small-word-max 0xff \
  --max-rows 20 --max-hits 12
```

Regenerated results:

- The exact Black Garden readable/package rows are still reproducible:
  `0x80a61334`, `0x80a61346`, and `0x80a61769` are
  `0x80801806` definition rows with shape/size word `0x01da`, raw active
  kind-table entries `0x8bf7`, `0x8c09`, and `0x9016`, and zero selected refs
  or runtime rows in the durable corpus. Display row
  `0x80a616cb/ref=0x80803484` still carries title hash `0x8639835c =
  The Black Garden`.
- The active support mapping still separates observed active rows from the
  Black Garden package lead. `0x98ba`, `0x98c1`, and `0x98f3` have selected
  refs, runtime rows, and active flat-parent membership. `0x94b7` has only
  support row `0x80aa94b7/ref=0x80801b4c/len=0x25a` with family words
  `0x01da`; it has zero selected refs and zero runtime rows. `0x98d4` has
  active flat-parent membership through `0x80aa98d4`, but still has zero
  selected refs and zero durable runtime rows.
- The saved package-wide fixed-family scan for `0x000001da` at offsets
  `+0x0c/+0x70` is broad at corpus scope: 165 size-`0x25a`
  `ref=0x80801b4c` candidates across 29 package IDs. None has observed
  runtime or selected refs; only one candidate is parented in the supplied
  parent rows, and no candidate shares a parent group with the marked active
  kinds. This confirms that `0x80aa94b7` is a strong package-local lead, but
  the fixed `0x01da` pattern is not globally unique enough to become a runtime
  selector.
- `analyze_pkg_record_runtime_links.py` found zero structured parent records
  in the supplied active/support parent directories for the target set. That
  keeps the missing bridge unchanged: the current extracts do not connect
  Black Garden's readable/package rows to a proven active selected-character
  runtime row.

Current interpretation: no new live candidate is justified by these reruns.
The next Black Garden proof still needs an active Black Garden capture, a
deeper package materialization bridge, or a different selected-reference
cluster/history model; repeating `0x94b7`, `0x98d4`, or the direct
`0x01da` fixed-family scan as an active quest ID would be redundant.

## Addendum: Parent-Family Bridge Constraint

Re-ran the parent/support table helpers with the Black Garden family
`0x000001da`, observed active families `0x00000118` and `0x00000242`, the
known Black Garden support lead `0x80aa94b7`, and observed active quest runtime
kinds.

Commands:

```sh
python3 tools/analyze_pkg_support_parent_families.py \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --target-family 0x000001da --target-family 0x00000118 \
  --target-family 0x00000242 \
  --mark-kind 0x94b7 --mark-kind 0x98d4 --mark-kind 0x98b5 \
  --mark-kind 0x98ba --mark-kind 0x98c1 --mark-kind 0x98f3 \
  --only-target-family --show-children

python3 tools/analyze_pkg_parent_record_columns.py \
  .d1/quest-analysis/support-parent-tables-20260618 \
  .d1/quest-analysis/support-parent-tables-20260618-more \
  .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --traffic-root captures/ps3/traffic \
  --target-kind 0x94b7 --target-kind 0x98d4 --target-kind 0x98b5 \
  --target-kind 0x98ba --target-kind 0x98c1 --target-kind 0x98f3 --show-all

python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618 \
  .d1/quest-analysis/support-parent-tables-20260618-more \
  .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --traffic-root captures/ps3/traffic \
  --target-tag 0x80aa94b7 --target-tag 0x80aa98d4 \
  --target-tag 0x80aa98b5 --target-tag 0x80aa98ba \
  --target-tag 0x80aa98c1 --target-tag 0x80aa98f3 \
  --ignore-small-word-max 0xff --max-rows 6 --max-hits 8
```

Important results:

- `0x80aa94b7` is the only `0x000001da` child in parent
  `0x80aa94a3/ref=0x80801ab5`. It appears as three 0x24-byte records at
  offsets `0x16c`, `0x190`, and `0x1b4`, with word7 values
  `0x00200008`, `0x00200004`, and `0x00200000`.
- The same records still have zero selected refs, zero runtime rows, and no
  nontrivial record words copied into observed runtime bodies or
  selected-reference slot/metadata fields.
- Observed active quest runtime kinds such as `0x98b5`, `0x98ba`,
  `0x98c1`, and `0x98f3` calibrate through flat
  `0x80801b37` parent bands such as `0x80aa9895`, not through the
  `0x80801ab5` record parent shape that contains `0x94b7`.
- `0x98d4` is in the same active flat parent band as the observed
  `0x98xx` controls, but it is family `0x0118`, not Black Garden family
  `0x01da`, and its direct live append already rendered
  `Crucible Forged / Staking a Claim`.

Interpretation: the current extracted parent tables separate two things that
earlier probes were conflating. `0x94b7` is a strong package-local Black Garden
support row, but it lives in a record-parent family that does not appear to be
the selected-character active-quest runtime materialization path. The observed
active quest IDs live in flat `0x80801b37` parent bands. This makes another
direct `0x94b7` selected-ref/runtime push redundant unless a new bridge shows
how the `0x80801ab5` records are consumed or a real active Black Garden capture
provides the emitted runtime row.

## Addendum: Support-Graph Bridge Provenance Recheck

Re-ran the package-row graph checks to separate the current curated extracts
from older ignored bridge-row extracts:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  --source 0x80a616cb --source 0x80a5e1b5 \
  --source 0x80a61334 --source 0x80a61346 --source 0x80a61769 \
  --target 0x80aa9895 --target 0x80aa98b9 --target 0x80aa98d4 \
  --target 0x80aa94b7 \
  --undirected --unaligned --max-depth 10 --max-paths 12 \
  --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b9 --target 0x80aa98d4 \
  --undirected --max-depth 8 --max-paths 12 --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  .d1/runlogs/black-garden-family-scan-20260619/8e07-children \
  .d1/runlogs/destination-unlock/pkg-extract-98-family-children-20260617 \
  --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b9 --target 0x80aa98d4 \
  --target 0x80aa98ba --target 0x80aa98c1 --target 0x80aa98f3 \
  --undirected --max-depth 8 --max-paths 12 --show-reachable-targets
```

Results:

- Using only the current curated `.d1/quest-analysis` row corpus
  (`3,094` parsed rows), readable Black Garden rows and definitions have
  zero path to `0x80aa94b7`, `0x80aa9895`, `0x80aa98b9`, or
  `0x80aa98d4`, even with unaligned 32-bit reference scanning. The same
  curated-only graph also finds no path from `0x80aa94b7` to the active
  support band.
- Adding the two older ignored bridge-row extracts reproduces the earlier
  support-family path. `0x80aa94b7 -> 0x80aa94a3 -> 0x80aa94b8 ->
  0x80aac83d -> 0x80aaa050/0x80aaa06b -> 0x80aad7e5/0x80aad7e6` reaches
  `0x80aa98b9` and `0x80aa98d4` at graph depth `6`, active parent
  `0x80aa9895` at depth `7`, and observed active rows `0x80aa98ba`,
  `0x80aa98c1`, and `0x80aa98f3` at depth `8`.
- The readable Black Garden title/display/definition rows still do not reach
  either the package support lead or active support band, even when those
  ignored bridge extracts are included.
- The active-support comparison remains structurally split: `0x94b7` is the
  lone `0x01da` child under `0x80aa94a3/ref=0x80801ab5`, while
  `0x98b9`, `0x98ba`, `0x98c1`, and `0x98d4` are `0x0118` children in
  flat `0x80aa9895/ref=0x80801b37`; `0x98f3` is a larger `0x0242`
  child with an observed tail candidate.

Interpretation: the graph bridge is real only when non-durable ignored
bridge extracts are in the input set, and it remains broad package-neighborhood
evidence rather than a readable-title or runtime-materialization proof. It
should not justify another direct `0x94b7`, `0x94b8`, `0x98d4`,
`0xa050`, or `0xa06b` push without a regenerated durable bridge or an active
Black Garden capture.

## Addendum: Bridge Connector Genericity Check

Extended `tools/scan_pkg_row_refs.py` with `--summary-only` so broad package
connector rows can be counted without dumping every per-file hit.

Verification:

```sh
python3 -m py_compile tools/scan_pkg_row_refs.py

python3 tools/scan_pkg_row_refs.py \
  .d1/quest-analysis .d1/runlogs \
  --target 0x80aac83d --target 0x80aad7e5 --target 0x80aad7e6 \
  --target 0x80aaa050 --target 0x80aaa06b \
  --target 0x80aa94b7 --target 0x80aa98b9 --target 0x80aa98d4 \
  --summary-only --ref-summary-limit 8

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80aac83d --source 0x80aad7e5 --source 0x80aad7e6 \
  --source 0x80aaa050 --source 0x80aaa06b \
  --target 0x80a616cb --target 0x80a5e1b5 --target 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b9 --target 0x80aa98d4 \
  --max-depth 5 --undirected --show-reachable-targets
```

Focused counts across `.d1/quest-analysis` plus `.d1/runlogs`:

```text
scanned_files=8906 targets=8 hit_files=178
0x80aac83d: hit_files=83 (82 ref=0x80801b4c, 1 own row)
0x80aad7e5: hit_files=42 (41 ref=0x80801b4c, 1 own row)
0x80aad7e6: hit_files=42 (41 ref=0x80801b4c, 1 own row)
0x80aa94b7: hit_files=7
0x80aa98b9: hit_files=10
0x80aa98d4: hit_files=10
0x80aaa050: hit_files=2
0x80aaa06b: hit_files=2
```

Raw row checks show the broad connector shape directly:

- `0x80aad7e5` and `0x80aad7e6` are both the identical 12-byte payload
  `00000000 00004105 00000000`.
- `0x80aac83d/ref=0x80aac83e` is a compact 0x58-byte type-20 child row used
  by many `0x80801b4c` support rows.
- `0x80aaa050` and `0x80aaa06b` are ordinary broad `0x80801b4c` support rows
  under another active flat parent (`0x80aaa030`) and reference
  `0x80aac83d` plus the generic `0x80aad7e5/e6` pair.

The graph check still reaches `0x80aa98b9` and `0x80aa98d4` immediately from
`0x80aad7e5/e6`, active parent `0x80aa9895` at depth 2, and `0x80aa94b7` at
depth 3. The new count summary changes how that bridge should be read:
`0x80aac83d` and `0x80aad7e5/e6` are broad support connectors, not specific
Black Garden materialization rows.

Interpretation: the support graph bridge remains useful package-neighborhood
context, but its connector rows are too generic to justify another direct
runtime push. The next Black Garden proof still needs either an active Black
Garden capture or a materialization bridge that is specific to the readable
Black Garden title/support rows and to observed active selected-character
runtime rows.

## Addendum: Quest Mapping Deliverable Split

Re-ran the compact package-readable and runtime/support joins used by the
deliverables tracker:

```sh
python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/quest-localized-cluster-20260618/find-localized-values.txt \
  --query "The Last Array" --query "A Lay of the Land" \
  --query "Front Lines" --query "Slay Enemies" \
  --query "Complete a Bounty" --query "The Dark Beyond" \
  --query "Gloves of the Jade Rabbit" --max-examples 3

python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/black-garden-localized-lookup-20260619.txt \
  --query "The Black Garden" --query "The Last Array" \
  --query "The Dark Beyond" --max-examples 4

python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis .d1/runlogs \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic \
  --tag 0x80a61334 --tag 0x80a61346 --tag 0x80a61769 \
  --tag 0x80a616cb --dedupe-tags

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis --pkg-row-dir .d1/runlogs \
  --parent-row-dir .d1/quest-analysis --parent-row-dir .d1/runlogs \
  --candidate-kind 0x94b7 --candidate-kind 0x94b8 \
  --candidate-kind 0x98d4 \
  --kind 0x972c --kind 0x9775 --kind 0x97c2 \
  --kind 0x9887 --kind 0x98b5 --kind 0x98ba \
  --kind 0x98c1 --kind 0x98f3 \
  --kind-min 0x9000 --kind-max 0x98ff

python3 tools/summarize_runtime_rows.py \
  --traffic-root captures/ps3/traffic --length 155 \
  --kind 0x94b7 --kind 0x94b8 --kind 0x98d4 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 \
  --kind 0x98f3 --group-by-kind-tail
```

Results:

- Observed quest objective rows remain package-readable:
  `The Last Array -> 0x80a615e4@0x34/0x76211e37`,
  `A Lay of the Land -> 0x80a60531@0x34/0xe414fc74`,
  `Front Lines -> 0x80a604bf@0x34/0xcb0bc1a7`,
  `Complete a Bounty -> 0x80a6048f@0x34/0x5363dcee`, and
  `The Dark Beyond -> 0x80a61604@0x34/0x4a6b8e46`.
- Black Garden is package-readable:
  `The Black Garden -> 0x80a616cb@0x34/0x8639835c`, with the same lookup also
  hitting global table `0x80a5e1b5@0x6c60/0x55f93db5`.
- Black Garden definition rows `0x80a61334`, `0x80a61346`, and
  `0x80a61769` map through the active kind table to raw package kinds
  `0x8bf7`, `0x8c09`, and `0x9016`, each with `selected_refs=0` and
  `runtime_rows=0`.
- Durable runtime rows still exist for active controls
  `0x98b5/tail=0x1b3b`, `0x98ba/tail=0x1b6b`,
  `0x98c1/tail=0x1ba3`, and `0x98f3/tail=0x1d8b`.
  No durable runtime rows were found for `0x94b7`, `0x94b8`, or `0x98d4`.
- The support join keeps `0x94b7` package-only:
  support row `0x80aa94b7/ref=0x80801b4c`, family `0x01da`, diagnostic tail
  candidate `0x188f`, and only `0x80801ab5` model/asset parent membership.
  It still has no selected refs and no runtime rows.

I split the quest mapping deliverable accordingly: observed active runtime IDs
to readable UI/package objective rows is checked; readable Black Garden
package rows are checked; the Black Garden package-to-active runtime bridge is
still open.

## Addendum: Ignored Local Runtime-Candidate Scan

Scanned all ignored local decrypted BAP logs for Black Garden package raw-kind
candidates and the known support candidates:

```sh
find .d1/runlogs -path '*/decrypted_bap.jsonl' -type f | wc -l

python3 tools/summarize_runtime_rows.py \
  --traffic-root .d1/runlogs --length 155 \
  --kind 0x8bf7 --kind 0x8c09 --kind 0x9016 \
  --kind 0x9270 --kind 0x9271 --kind 0x9272 \
  --kind 0x92c6 --kind 0x92c7 --kind 0x92c8 \
  --kind 0x94b7 --kind 0x94b8 --kind 0x98d4 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 \
  --kind 0x98f3 --group-by-kind-tail

python3 tools/summarize_runtime_rows.py \
  --traffic-root .d1/runlogs --length 155 \
  --kind 0x94b7 --kind 0x98d4 \
  --kind 0x8bf7 --kind 0x8c09 --kind 0x9016 \
  --kind 0x9270 --kind 0x9271 --kind 0x9272 \
  --kind 0x92c6 --kind 0x92c7 --kind 0x92c8
```

The local tree has `507` decrypted BAP logs. The package raw-kind candidates
`0x8bf7`, `0x8c09`, `0x9016`, `0x9270..0x9272`, and `0x92c6..0x92c8` produced
no 155-byte runtime rows. The only `0x94b7` rows are the named Black Garden
diagnostic probes:

```text
black-garden-cluster-append-slot285-direct-20260619: 0x94b7/0x188f
black-garden-cluster-replace98f3-20260618: 0x94b7/0x188f
black-garden-diagnostic-20260618-014904: 0x94b7/0x188f
black-garden-diagnostic-slot283-20260618-030934: 0x94b7/0x188f
black-garden-meta0-20260618-continue1: 0x94b7/0x188f
black-garden-tail188b-meta0-20260618-continue1: 0x94b7/0x188b
black-garden-tail1d4c-meta0-20260619: 0x94b7/0x1d4c
```

The only `0x98d4/0x1c3b` row is the explicit
`black-garden-98d4-tail1c3b-append-20260619` probe. Other local `0x98d4`
rows are older synthetic destination-unlock sweeps with artificial keys and
tail `0x1ba3`.

Interpretation: even the ignored local runlog corpus does not contain an
accidental active Black Garden tuple. It only records synthetic probes and
known active controls, so the remaining bridge still requires new semantic
package materialization evidence or an actual active Black Garden capture.

## Addendum: Package-Wide Co-occurrence Rerun

Re-ran the saved package-wide CSV joins to check whether any Black Garden
support-family hit co-occurs with title/hash rows or active-parent groups:

```sh
python3 tools/analyze_pkg_scan_cooccurrence.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --secondary title55=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word55f93db5.csv \
  --secondary desc679=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word679f807e.csv \
  --secondary title863=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word8639835c.csv \
  --nearest 8

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --word 0x1da --any-ref --any-size --no-required-offsets --endian any \
  --traffic-root captures/ps3/traffic \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x9775 \
  --mark-kind 0x98c1 --mark-kind 0x98f3 --mark-kind 0x972c \
  --mark-kind 0x9887 \
  --summary-only
```

Results are unchanged:

- Fixed `0x01da` support-family candidates: `primary_rows=165`,
  `primary_pkgs=29`, zero same-tag and zero same-package intersections with
  saved title/description hash scans. The closest saved title/description hash
  row to a fixed support-family row is still `0x80aa94b7/pkg=0x0154`, at
  package distance `0x28` from `0x80a58447/pkg=0x012c`.
- Broad `0x01da` candidates: `candidates=456`, `pkgs=108`,
  `runtime_kinds=0`, `selected_kinds=0`, `parent_kinds=23`, and
  `marked_parent_kinds=0`.

Interpretation: the saved package-wide scans still do not supply a
Black-Garden-specific materialization bridge. The active runtime tuple remains
blocked on new package semantics or an active Black Garden capture.

## Addendum: Parent-Record Control Join Rerun

Re-ran the `0x80801ab5` parent-record column/link tools against the Black
Garden parent table and observed same-parent-class controls:

```sh
python3 tools/analyze_pkg_parent_record_columns.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --traffic-root captures/ps3/traffic \
  --target-kind 0x94b7 --target-kind 0x954b --target-kind 0x954f \
  --show-all

python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa94b6 --target-tag 0x80aa94b7 \
  --target-tag 0x80aa94b8 --target-tag 0x80aa94b9 \
  --traffic-root captures/ps3/traffic \
  --ignore-small-word-max 0xff --max-rows 4

python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa954b --target-tag 0x80aa954f \
  --traffic-root captures/ps3/traffic \
  --ignore-word 0x00200000 --ignore-word 0x00200004 \
  --ignore-word 0x00200008 \
  --ignore-small-word-max 0xff --max-rows 4
```

Result:

- `0x80aa94b7` has three records in `0x80aa94a3`, with record payload words
  `0000000f/0000007c/00000008/0000ffff/00000006`,
  `0000008c/00000133/0000003a/0000ffff/00000008`, and
  `000001c0/00000133/0000003a/0000ffff/0000000a`.
- Siblings `0x94b6`, `0x94b7`, `0x94b8`, and `0x94b9` still have
  `runtime_rows=0`, `selected_refs=0`, and no filtered parent-record word hits
  in durable runtime bodies or selected metadata.
- Same parent-ref controls `0x954b` and `0x954f` do have durable runtime rows
  and selected refs, but all of their observed runtime tails are `0xfffb`, and
  their parent-record words likewise do not appear in runtime bodies or
  selected metadata.

Interpretation: the `0x80aa94a3/ref=0x80801ab5` record-table words are not a
direct selected-character active quest metadata bridge. This further argues
against another direct `0x94b7` selected/runtime push; the missing Black Garden
materialization is still outside the currently decoded parent-record columns.

## Addendum: Compact Support-Column Comparison

Extended `tools/analyze_quest_support_mapping.py` with repeated
`--support-word-offset` columns and extended the shared support-row indexer in
`tools/analyze_quest_tail_selectors.py` to retain child-pointer words
`+0x60/+0x64`. This gives one compact selected/runtime/package table for
observed controls and the Black Garden support lead:

```sh
python3 -m py_compile \
  tools/analyze_quest_support_mapping.py \
  tools/analyze_quest_tail_selectors.py

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis --pkg-row-dir .d1/runlogs \
  --parent-row-dir .d1/quest-analysis --parent-row-dir .d1/runlogs \
  --candidate-kind 0x94b7 --candidate-kind 0x98f3 \
  --candidate-kind 0x98b5 --candidate-kind 0x98ba \
  --candidate-kind 0x98c1 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 \
  --kind 0x98f3 --kind 0x94b7 \
  --support-word-offset 0x14 --support-word-offset 0x18 \
  --support-word-offset 0x1c --support-word-offset 0x28 \
  --support-word-offset 0x2c --support-word-offset 0x30 \
  --support-word-offset 0x34 --support-word-offset 0x48 \
  --support-word-offset 0x60 --support-word-offset 0x64
```

Result:

- Observed one-part active controls `0x98b5`, `0x98ba`, and `0x98c1` have
  `w04=1`, `w0c=w70=0x0118`, `w2c=0x104`, shared `w60=0x80aac7ed`,
  and flat parent `0x80aa9895/ref=0x80801b37` membership.
- Observed high-slot row `0x98f3` has selected/runtime evidence, flat
  `0x80aa9895` membership, and a two-part row shape:
  `w04=2`, `w0c=w70=0x0242`, `w2c=0x206`,
  `w60=0x80aad731`, `w64=0x80aac7ed`, tail `0x1d8b`.
- Black Garden support lead `0x94b7` also has the two-part row shape
  (`w04=2`, `w2c=0x206`) but diverges in family and child refs:
  `w0c=w70=0x01da`, `w60=0x80aa94d1`, `w64=0x80aa94d2`, tail candidate
  `0x188f`, and only record parent `0x80aa94a3/ref=0x80801ab5` membership.
  It still has no selected refs and no runtime rows.

Interpretation: `0x94b7` is structurally closer to a two-part/high-slot
support row than to the one-part active quest rows, but the comparison does
not produce a materialization bridge. The missing Black Garden identity is not
just the two-part support-row class; it still needs the active flat parent
membership or a captured selected/runtime tuple.

## Addendum: One-Command Bridge Audit

Added `tools/audit_black_garden_bridge.py` as a focused synthesis command for
the remaining package-to-active gap. It prints the readable Black Garden
display row, the three package definition rows and their active kind-table raw
kinds, zero selected/runtime counts for package-side raw kinds, the
`0x80aa94b7` support lead, and observed active controls in one output.

Command:

```sh
python3 tools/audit_black_garden_bridge.py \
  --row-dir .d1/quest-analysis \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --support-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --traffic-root captures/ps3/traffic \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --extra-kind 0x972c --extra-kind 0x9775 \
  --extra-kind 0x97c2 --extra-kind 0x9887
```

Result across 22 durable decrypted BAP captures:

- Display row `0x80a616cb/ref=0x80803484` still resolves to
  `title_family=0x01da0000`, `title_hash=0x8639835c`.
- Definition rows `0x80a61334`, `0x80a61346`, and `0x80a61769` map through the
  active kind table to raw package kinds `0x8bf7`, `0x8c09`, and `0x9016`;
  each has `selected=0` and `runtime=0`.
- The package-side raw kind set `0x8bf7`, `0x8c09`, `0x9016`,
  `0x9270..0x9272`, and `0x92c6..0x92c8` still has zero selected refs and
  zero runtime rows.
- Support lead `0x94b7` reports
  `support=0x80aa94b7/ref=0x80801b4c`, `w0c=w70=0x000001da`, tail candidate
  `0x188f`, and the three `0x80aa94a3/ref=0x80801ab5` parent records, but
  still has zero selected refs and zero runtime rows.
- Observed controls such as `0x98ba`, `0x98c1`, and `0x98f3` still have
  selected refs, runtime rows, runtime tails, and active parent evidence.

Interpretation: the audit does not close the Black Garden add/progression
deliverables, but it makes the current split reproducible. Package definition
IDs, the unique `0x01da` support lead, and observed active selected-character
runtime rows remain three separate evidence channels. The next closing proof
still needs a new materialization bridge or an active Black Garden capture,
not another direct `0x94b7` or package-raw-kind push.

## Addendum: Active Parent-Band Anchor Check

Extended `tools/audit_black_garden_bridge.py` so the same one-command bridge
audit also summarizes the active `0x80aa9895/ref=0x80801b37` flat parent band
and searches every child support row in that band for Black Garden anchors.
The command is the same bridge audit, with `--extra-kind 0x98d4` included to
keep the already-negative active-band candidate visible:

```sh
python3 -m py_compile tools/audit_black_garden_bridge.py

python3 tools/audit_black_garden_bridge.py \
  --row-dir .d1/quest-analysis \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --support-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --traffic-root captures/ps3/traffic \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --extra-kind 0x98d4
```

New active-band output:

```text
active_parent_band:
  parent=0x80aa9895/ref=0x80801b37 run_start=0x80 count=81 first=0x80aa98a5 last=0x80aa98f5 support_missing=0
    family_counts 0x00000118/0x00000118:54,0x00000242/0x00000242:27
    black_garden_anchor_check family_0x01da_children=0 anchor_word_children=0
```

The observed active children in that band remain the durable controls:
`0x98b4..0x98c1` style rows with family `0x0118`, plus high-slot `0x98f3`
with family `0x0242`; requested-but-unobserved `0x98d4` is also family
`0x0118`. No child support row in the active flat parent band contains the
Black Garden family word `0x01da`, definition tags `0x80a61334`,
`0x80a61346`, `0x80a61769`, display row `0x80a616cb`, or known Black Garden
title/description hashes.

Interpretation: the active flat parent band itself does not hide an obvious
Black Garden package anchor. This strengthens the boundary between the
readable package chain (`0x01da` / `0x80a61334` / `0x80a61769`), the package
support lead (`0x94b7` under record parent `0x80aa94a3`), and the observed
active selected-character band (`0x98a5..0x98f5` under flat parent
`0x80aa9895`). It still does not close the materialization bridge; the next
positive proof needs a decoded cross-table materializer or an active Black
Garden capture.

## Addendum: 0x9309 Low-Word Collision Check

Rechecked the saved package-wide Black Garden `0x01da` scan against the active
parent-band extracts to avoid missing a lower active-band candidate. The fixed
support-row filter still returns 165 package-side candidates and no durable
selected/runtime observations, but one row deserves an explicit warning:
`0x80d09309` is a package-wide `0x01da` hit with low word `0x9309`, and the
same low word has an active-parent membership through `0x80aa9309`.

Commands:

```sh
python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --traffic-root captures/ps3/traffic \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x98c1 \
  --mark-kind 0x98f3 --mark-kind 0x98d4 \
  --only-parented --limit 120

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --candidate-kind 0x9309 --candidate-kind 0x94b7 \
  --candidate-kind 0x98d4 --candidate-kind 0x98ba \
  --candidate-kind 0x98c1 --candidate-kind 0x98f3 \
  --kind-min 0x9300 --kind-max 0x9900 --length 155 \
  --support-word-offset 0x04 --support-word-offset 0x0c \
  --support-word-offset 0x2c --support-word-offset 0x34 \
  --support-word-offset 0x38 --support-word-offset 0x70

python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --any-ref --any-size --no-required-offsets --endian any \
  --traffic-root captures/ps3/traffic \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x98c1 \
  --mark-kind 0x98f3 --mark-kind 0x98d4 \
  --summary-only
```

Focused results:

- Fixed support-row filter: `candidates=165`, `runtime_kinds=0`,
  `selected_kinds=0`, `parent_kinds=2`, and `marked_parent_kinds=0`.
- The only active-parent-looking low-word collision is
  `tag=0x80d09309 pkg=0x0284 kind=0x9309 ref=0x80801b4c size=0x25a
  word=0x000001da`, which joins by low word to active-parent child
  `0x80aa9309`.
- The actual active-parent support row `0x80aa9309/ref=0x80801b4c` has
  `len=0x15e`, `w0c=w70=0x000000de`, no derived tail candidate, and zero
  selected/runtime observations. It is under
  `0x80aaf119/ref=0x80801b37`, not under the observed active
  `0x80aa9895/ref=0x80801b37` quest band.
- Broad raw `0x01da` scan with no ref/size/offset/endian filter:
  `candidates=456`, `runtime_kinds=0`, `selected_kinds=0`,
  `parent_kinds=23`, and `marked_parent_kinds=0`.

Interpretation: `0x9309` is a low-word collision between a package-side
Black-Garden-family row and a different active-parent support row. It should
not be live-pushed as a new Black Garden candidate without a fuller
materialization bridge. More generally, low 16-bit co-occurrence between a
package scan row and an active-parent child is not enough; the full package
tag/high word and support-row family must agree.

## Addendum: All-Active-Parent And Rendered-Control Graph Check

After restoring the research WIP in an isolated worktree, reran the compact
Black Garden audit with the new all-`0x80801b37` active-parent family scan:

```sh
python3 tools/audit_black_garden_bridge.py \
  --row-dir .d1/quest-analysis \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --support-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --traffic-root captures/ps3/traffic \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --extra-kind 0x98d4
```

Focused output:

```text
all_active_parent_family_scan:
  parent_rows=0x32 flat_runs=0x39 children=0xbb5 support_missing=0x0 observed_or_requested_children=0xb
  black_garden_anchor_check family_0x01da_parent_rows=0 family_0x01da_children=0 anchor_word_parent_rows=0 anchor_word_children=0
```

Interpretation: the negative is broader than the single observed
`0x80aa9895` band. Across 50 distinct extracted `0x80801b37` active-parent
rows, 57 flat runs, and 2,997 joined support children, none carries the fixed
Black Garden family `0x01da` or the current Black Garden title/definition/hash
anchors. This strengthens the proof boundary, but it is still not a positive
materialization bridge.

Also extracted missing rendered-control title rows into the ignored local
analysis directory with the Docker-backed `tag_meta` workflow:

```sh
PACKAGES=.d1/runlogs/pkg-merged-packages-hard \
OUT=.d1/quest-analysis/control-title-extracts-20260619 \
OODLE3_DLL=.d1/oodle-copy/oo2core_3_win64.dll \
  .d1/tiger-pkg/d1-tiger-docker.sh \
  80a615e4 80a6048f 80a61604 80a60531 80a604bf 80a604b6
```

Then reran package-row graph checks with known rendered controls and observed
active support rows in the same corpus:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  .d1/quest-analysis/control-title-extracts-20260619 \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --source 0x80a615e4 --target 0x80aa98ba \
  --undirected --unaligned --max-depth 12 --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  .d1/quest-analysis/control-title-extracts-20260619 \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --source 0x80a6048f --target 0x80aa972c \
  --undirected --unaligned --max-depth 12 --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  .d1/quest-analysis/control-title-extracts-20260619 \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --source 0x80a61604 --target 0x80aa9887 \
  --undirected --unaligned --max-depth 12 --show-reachable-targets

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  .d1/quest-analysis/control-title-extracts-20260619 \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --source 0x80a616cb \
  --target 0x80aa94b7 --target 0x80aa9895 --target 0x80aa98d4 \
  --undirected --unaligned --max-depth 12 --show-reachable-targets
```

Each check had `shortest_paths=0` and `reachable_targets=0`. This means the
current exact-reference/unaligned graph cannot recover even known rendered
control mappings such as `The Last Array -> 0x98ba`, `Complete a Bounty ->
0x972c`, or `The Dark Beyond -> 0x9887`. The absence of a Black Garden graph
path is therefore useful as a boundary, but the graph method is not a positive
materialization oracle.

The support-row structure comparison stayed consistent with that split:

```sh
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --tag 0x80aa94b7 --tag 0x80aa98ba --tag 0x80aa98c1 \
  --tag 0x80aa98d4 --tag 0x80aa98f3 --tag 0x80aa972c \
  --tag 0x80aa9775 --tag 0x80aa9887
```

Focused rows:

- `0x80aa98ba`, `0x80aa98c1`, and `0x80aa98d4` are same-shape active-family
  rows: `ref=0x80801b4c`, `len=0x198`, `w04=1`, `w0c=w70=0x0118`.
- `0x80aa98f3` is an observed two-part active-family row:
  `len=0x2c2`, `w04=2`, `w0c=w70=0x0242`, tail candidate `0x1d8b`.
- `0x80aa94b7` remains a different two-part package-side row:
  `len=0x25a`, `w04=2`, `w0c=w70=0x01da`, tail candidate `0x188f`, with no
  selected refs or runtime rows.

Interpretation: `0x94b7` is still the best package-side Black Garden support
lead, but its support-row class differs from the observed active quest rows
that the client actually materializes. Repeating direct `0x94b7` or graph-only
candidate pushes remains unjustified without a new semantic bridge or an
active Black Garden capture.

## Addendum: Direct Tail-Selector Package Rows

Extracted direct `0x80a6....` package rows for the observed quest-tail values
and Black Garden candidates into the ignored local analysis directory
`.d1/quest-analysis/tail-selector-direct-rows-20260619/`:

```sh
PACKAGES=.d1/runlogs/pkg-merged-packages-hard \
OUT=.d1/quest-analysis/tail-selector-direct-rows-20260619 \
OODLE3_DLL=.d1/oodle-copy/oo2core_3_win64.dll \
  .d1/tiger-pkg/d1-tiger-docker.sh \
  80a60d93 80a60f43 80a61013 80a6129b 80a61974 80a61b3b \
  80a61b6b 80a61ba3 80a61d8b 80a6188f 80a61d4c
```

Then updated `tools/analyze_quest_definition_rows.py` so exact `--tag` probes
print a generic summary for unknown row refs instead of silently skipping
them. The focused rerun was:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/tail-selector-direct-rows-20260619 \
  --tag 0x80a60d93 --tag 0x80a60f43 --tag 0x80a61013 \
  --tag 0x80a6129b --tag 0x80a61974 --tag 0x80a61b3b \
  --tag 0x80a61b6b --tag 0x80a61ba3 --tag 0x80a61d8b \
  --tag 0x80a6188f --tag 0x80a61d4c --dedupe-tags \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic \
  --traffic-kind-min 0x8000 --traffic-kind-max 0x9fff \
  --target-u16 0x1b3b --target-u16 0x1b6b --target-u16 0x1ba3 \
  --target-u16 0x1d8b --target-u16 0x188f --target-u16 0x1d4c \
  --target-u16 0x01da --target-u16 0x01ec --target-u16 0x0242 \
  --target-u16 0x0118
```

Result:

- Observed direct rows such as `0x80a61b3b` and `0x80a61ba3` are package-side
  `0x80801806` rows with active kind-table entries, but still report
  `selected_refs=0` and `runtime_rows=0`.
- `0x80a61b6b/ref=0x80801963`, the direct package row for observed runtime
  tail `0x1b6b`, is all zeroes.
- `0x80a61d8b/ref=0x808008be` and `0x80a61d4c/ref=0x808008be` are large
  table-like rows. Neither contains direct u16 hits for `0x1d8b`, `0x1d4c`,
  `0x01da`, `0x0242`, or `0x0118`.
- `0x80a6188f/ref=0x80803484` is still a readable Quest display row, and the
  prior QuickTag lookup resolves it as `Siphoning Strike`, so the `0x188f`
  collision from the Black Garden support lead is not a BAP runtime-tail
  proof.

Interpretation: runtime tail selectors can coincide with package row lows, but
the direct `0x80a6....` row is not the selected-character active quest tuple.
This closes another Black Garden false lead; the materialization bridge,
add-quest proof, and Black Garden step-progression proof remain open.

## Addendum: `0x98d4` Rendered-Title Graph Control

I checked whether the live `0x98d4/0x1c3b` append's visible
`Crucible Forged / Staking a Claim` result could become a positive
package-title bridge control for the support-row graph.

First, I resolved the rendered title strings with QuickTag:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1:/repo \
  -w /repo \
  -e LD_LIBRARY_PATH=/repo/.d1/quicktag-src/target-linux-amd64/debug/examples \
  ubuntu:24.04 \
  /repo/.d1/quicktag-src/target-linux-amd64/debug/examples/find_localized_values \
  /repo/.d1/runlogs/pkg-merged-packages-hard \
  "Crucible Forged" "Staking a Claim" "The Black Garden" \
  > /repo/.d1/runlogs/quest-localized-crucible-98d4-20260619.txt

python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/quest-localized-crucible-98d4-20260619.txt \
  --max-examples 12
```

Summary:

- `Staking a Claim` resolves uniquely to
  `0x80a605a1@0x34/0x97c7c189`.
- `Crucible Forged` is broad, with `399` hits under hash `0x9b331752`.
- `The Black Garden` remains the known title/global pair
  `0x80a616cb@0x34/0x8639835c` and `0x80a5e1b5@0x6c60/0x55f93db5`.

Then I extracted the unique `Staking a Claim` row plus representative
`Crucible Forged` rows from the merged package mirror:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1/.d1/tiger-pkg:/work \
  -v /Users/nickgregory/dev/d1/.d1/runlogs/pkg-merged-packages-hard:/packages:ro \
  -v /Users/nickgregory/dev/d1/.d1/quest-analysis/crucible-98d4-title-extracts-20260619:/out \
  -v /Users/nickgregory/dev/d1/.d1/tiger-pkg/oo2core_3_win64.dll:/oodle/oo2core_3_win64.dll:ro \
  -w /work d1-tiger-pkg-amd64 \
  bash -lc 'set -euo pipefail; cp -f /oodle/oo2core_3_win64.dll target-linux-amd64/debug/examples/; cp -f liblinoodle3.so target-linux-amd64/debug/examples/; LD_LIBRARY_PATH=target-linux-amd64/debug/examples ./target-linux-amd64/debug/examples/tag_meta /packages "$@" -v d1_ttk -p ps3 --extract-dir /out' \
  bash 80a605a1 80a60565 80a605de 80a604c9
```

The exact-reference scan with those title rows included shows separate
title/support hits:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/quest-analysis \
  .d1/runlogs/destination-unlock \
  .d1/runlogs/black-garden-jade-package-20260618 \
  .d1/quest-analysis/crucible-98d4-title-extracts-20260619 \
  --target 0x80a605a1 --target 0x97c7c189 \
  --target 0x9b331752 --target 0x80aa98d4 \
  --summary-only --max-offsets 12
```

Result:

- `0x80a605a1` has three hit files after extraction, only in string/display
  rows.
- `0x97c7c189` has two string/display hit files.
- `0x80aa98d4` still has nine support/parent hit files:
  five `ref=0x80801b37` and four `ref=0x80801b4c`.

Graph checks with the new title rows included:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  .d1/runlogs/destination-unlock \
  .d1/runlogs/black-garden-jade-package-20260618 \
  .d1/quest-analysis/crucible-98d4-title-extracts-20260619 \
  --source 0x80aa98d4 --target 0x80a605a1 \
  --max-depth 10 --max-paths 20 --show-paths

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  .d1/runlogs/destination-unlock \
  .d1/runlogs/black-garden-jade-package-20260618 \
  .d1/quest-analysis/crucible-98d4-title-extracts-20260619 \
  --source 0x80aa98d4 --target 0x80a605a1 \
  --undirected --max-depth 10 --max-paths 20 --show-paths
```

Both report `sources=1 targets=1` and `shortest_paths=0`. A representative
`Crucible Forged` title row (`0x80a60565`) also has zero undirected paths from
`0x80aa98d4` through depth `10`.

Finally, the support mapping still keeps `0x98d4` as a package/support-only
active-band sibling:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --kind 0x98d4 --kind 0x98b9 --kind 0x98ba --kind 0x98c1 \
  --kind 0x98f3 --support-word-offset 0x0c --support-word-offset 0x70
```

`0x98d4` reports support row `0x80aa98d4/ref=0x80801b4c/len=0x198`,
`w0c=w70=0x0118`, active parent `0x80aa9895/ref=0x80801b37` index `47`, and
zero durable selected refs/runtime rows.

Interpretation: the live `0x98d4` render is a useful negative control but not
a package-title materialization oracle. Even when the rendered `Staking a
Claim` title row is present in the graph corpus, it does not connect to the
`0x80aa98d4` support row. This reinforces the current Black Garden boundary:
support-row graph proximity and live title rendering do not by themselves
provide the selected-character runtime tuple.

## Addendum: Full Active-Band Support Range

I added `--include-support-range` to `tools/analyze_quest_support_mapping.py`
so the support/runtime join can include unobserved support rows inside the
requested kind range, not only observed selected/runtime rows or explicitly
listed candidates.

Verification:

```sh
python3 -m py_compile tools/analyze_quest_support_mapping.py

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --parent-row-dir /Users/nickgregory/dev/d1/.d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --kind-min 0x98a5 --kind-max 0x98ff \
  --include-support-range \
  --support-word-offset 0x04 --support-word-offset 0x0c \
  --support-word-offset 0x34 --support-word-offset 0x48 \
  --support-word-offset 0x70
```

Result:

- `0x98a5..0x98da` are uniform `0x80801b4c` support rows with
  `w04=1`, `w0c=w70=0x0118`, and active parent membership under
  `0x80aa9895/ref=0x80801b37`.
- `0x98db..0x98f5` are uniform `0x80801b4c` two-part support rows with
  `w04=2`, `w0c=w70=0x0242`, `w34=0x01b00002`,
  `w48=0x0200000b`, and the current diagnostic tail candidate `0x1d8b`.
- Only `0x98f3` in the two-part high-slot band has selected refs and runtime
  rows across the durable captures: slot `283`, metadata `1,93,-/0`, tail
  `0x1d8b`.
- Neighbor `0x98eb` has the same two-part support words and active-parent
  membership as `0x98f3`, but zero selected refs and zero runtime rows.
  `0x98f6` begins the next `0x0118` support run and is not in the active
  parent row.

I also checked the same support-row corpus for Black Garden anchors:

```sh
python3 tools/scan_pkg_row_refs.py \
  /Users/nickgregory/dev/d1/.d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  /Users/nickgregory/dev/d1/.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --target 0x00001d4c --target 0x000001da \
  --target 0x8639835c --target 0x80a616cb \
  --summary-only --max-offsets 20
```

Result: zero hit files for all four targets. A control scan for the observed
high-slot support anchor finds `0x80aa98f3` only in support/parent rows and no
direct `0x1d8b`, `0x98f3`, or `0x80a61d8b` hits:

```sh
python3 tools/scan_pkg_row_refs.py \
  /Users/nickgregory/dev/d1/.d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  /Users/nickgregory/dev/d1/.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --target 0x00001d8b --target 0x80a61d8b \
  --target 0x000098f3 --target 0x80aa98f3 \
  --summary-only --max-offsets 20
```

Interpretation: the full active-parent support range does not expose a hidden
Black Garden sibling. The `0x0242` high-slot band is a broad support class
where the observed `0x98f3` row is one selected/runtime-active member; sharing
that support shape is not enough to infer Black Garden identity.

## Addendum: Diagnostic Tail-Run Probe Surface

The runtime-template grouping split means the old primary-tail-only diagnostic
surface is too narrow for one captured control: `0x9887/0x1974` carries
secondary selector halfwords `0x197c,0x1984,0x198c,0x1994,0x199b` after the
primary tail, while most observed quest-like rows retain `0xfffb` defaults
there. I extended the narrow Black Garden diagnostic push mode with an opt-in
`tail-run=` query option that rewrites the contiguous halfword run starting at
runtime body offset `0x6b`.

Example candidate shape:

```sh
-bap-push-mode 'black-garden-quest-diagnostic?cluster=replace-98f3&tail-run=0x188f,0x1d4a,0x1d4b,0x1d4c&meta=1,93,0'
```

This keeps the default diagnostic packet unchanged and only gives the next
live probe a way to test adjacent selector-run hypotheses. It is not evidence
that `0x94b7` is the active Black Garden runtime identity.

Verification:

```sh
gofmt -w internal/bap/quest_black_garden.go internal/bap/quest_black_garden_test.go
go test ./internal/bap
```

Result: `go test ./internal/bap` passed.

## Addendum: Selector-Run Package Correlation

Added `tools/analyze_quest_runtime_selector_indices.py` to correlate the
runtime selector halfword run at body offset `0x6b` with structured package
rows. The helper reports runtime selector use by index and structured package
hits in quest-index blocks or recognized u16 arrays.

Focused run:

```sh
python3 tools/analyze_quest_runtime_selector_indices.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/quest-analysis \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/runlogs/black-garden-jade-package-20260618 \
  --kind 0x9887 --kind 0x98b7 --kind 0x98f3 \
  --target 0x188f --target 0x1d4a --target 0x1d4b --target 0x1d4c \
  --target 0x1974 --target 0x197c --target 0x1984 --target 0x198c --target 0x1994 --target 0x199b \
  --target 0x1b4c --target 0x1b53 \
  --max-hits-per-target 10
```

Result:

- `0x9887` has selector run
  `0x1974,0x197c,0x1984,0x198c,0x1994,0x199b,0xfffb` in two rows, but those
  six non-default values have zero structured package hits in the scanned row
  extracts.
- `0x98b7` has selector run
  `0x1b4c,0x1b53,0xfffb,0xfffb,0xfffb,0xfffb,0xfffb` in one row, with zero
  structured package hits for `0x1b4c` or `0x1b53`.
- Black Garden package values `0x1d4a`, `0x1d4b`, and `0x1d4c` hit the
  quest-index block in `0x80a61769/ref=0x80801806`; `0x1d4c` and `0x188f`
  also hit the `0x81060798/ref=0x80800148` u16 array. None have runtime uses
  in the two June 16 captures.

Durable-corpus Black Garden audit:

```sh
python3 tools/analyze_quest_runtime_selector_indices.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/quest-analysis \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/runlogs/black-garden-jade-package-20260618 \
  --target 0x188f --target 0x1d4a --target 0x1d4b --target 0x1d4c \
  --only-targets --hide-runs \
  --max-hits-per-target 8
```

Result: all four Black Garden candidate selector values still have
`runtime_uses=0` across the tracked PS3 traffic corpus, while retaining the
package hits listed above.

Control durable-corpus audit:

```sh
python3 tools/analyze_quest_runtime_selector_indices.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/quest-analysis \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir /Users/nickgregory/dev/d1/.d1/runlogs/black-garden-jade-package-20260618 \
  --target 0x1974 --target 0x197c --target 0x1984 --target 0x198c --target 0x1994 --target 0x199b \
  --only-targets --hide-runs \
  --max-hits-per-target 8
```

Result: each `0x9887` selector-run value has two runtime uses under kind
`0x9887` and zero structured package hits. Interpretation: exact package u16
co-occurrence is not the active-runtime materialization bridge; it can produce
both package-only Black Garden values and runtime-only observed selector
values.
