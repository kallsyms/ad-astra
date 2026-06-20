# 2026-06-18 Inventory Selected-Reference And Seen-State Pass

## Inputs

- Primary capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`
- Schema note:
  `notes/bap-schema-bitstream.md`

## Work Performed

- Added `tools/summarize_selected_refs.py`, a focused parser for
  `0xeb4b8439.root.0.3.1` selected-reference entries.
- Rechecked the generated `0x0193` item-key exchanges around `17:16:05` through
  `17:16:17`.
- Extracted the bounded generated-request token list from `17:15:30` through
  `17:18:10` to separate item creation, equip/apply, refresh, and transfer
  actions.
- Compared creation responses for two newly created item rows against later
  `0x0193` responses that target those rows.
- Checked nearby generated `0x0196`, `0x02be`, and `0x0321` responses for a
  separate selected-reference seen-state update.

## Evidence

- Created-then-equipped item `0x60000019d5aac2d8`:
  - Created at `17:15:57.905`, context `733`.
  - Selected reference: slot `44`, kind `0x8145`, key
    `0x60000019d5aac2d8`, metadata `1/98/-`.
  - Later `0x0193` at `17:16:05.619` targets the same key.
  - Response context `737` updates selected-reference slot `43` metadata
    `-/98/-` and slot `44` metadata `-/1/-`.
- Created-then-equipped item `0x60000019d5b19e20`:
  - Created at `17:15:53.769`, context `731`.
  - Selected reference: slot `85`, kind `0x8164`, key
    `0x60000019d5b19e20`, metadata `1/96/-`.
  - Later `0x0193` at `17:16:17.014` targets the same key.
  - Response context `743` updates selected-reference slot `84` metadata
    `-/96/-` and slot `85` metadata `-/5/-`.
- Controls:
  - Intervening `0x0193` responses follow the same compact pattern:
    context `739` updates slots `73`/`74` with `91`/`4`, and context `741`
    updates slots `55`/`57` with `88`/`2`.
  - The immediate `0x0196` response at context `734` touches only slot `278`
    metadata `entry.4 = 2`; it does not touch the created item slot `44`.
  - The `0x02be` response at context `744` has `root.0.3` absent.
  - The `0x0321` response at context `746` has `root.0.3` absent and updates
    `0x0eb6ac38/0x60000019d42416a9` under `root.4.3.0 = 1`.
- Bounded generated-request timeline:
  - `17:15:53.740` and `17:15:57.878`: `0x0388` actions create the rows later
    targeted by `0x0193`.
  - `17:16:05.619`: `0x0193 60000019d5aac2d8 00`.
  - `17:16:08.522`: `0x0193 60000019d5b179f9 00`.
  - `17:16:14.194`: `0x0193 60000019d5aa9d50 00`.
  - `17:16:17.014`: `0x0193 60000019d5b19e20 00`.
  - Nearby non-equip tokens are `0x0196`, `0x02be`, `0x0321`, `0x0195`, and
    `0x0192`; none gives a clean hover-only selected-reference clear.

## Current Interpretation

`0x0193 <u64 runtime-key> 00` is confirmed as equip/apply-by-runtime-item-key
for these examples. The selected-reference deltas look like equipment-slot or
container metadata movement: the target item's slot receives a small `entry.3`
value, while an adjacent slot receives the previous high metadata value. These
responses do not prove a server-side "item seen" clear, and this capture does
not expose a distinct hover-only generated request.

The earlier strongest new/shimmer candidate was
`root.0.3.1[*].entry.2 = 1` on creation entries, because the field is present
for created inventory rows and absent from the later pure equipment movement
deltas. Later full-snapshot evidence weakens that interpretation: equipped
created items still carry `entry.2 = 1` after their `0x0193` equip/apply
requests. Treat `entry.2` as a selected-reference/acquisition-present flag
candidate, not a proven seen/shimmer bit.

## Verification

- `python3 -m py_compile tools/summarize_selected_refs.py`
- `python3 tools/summarize_selected_refs.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 731 --context 733 --context 734 --context 737 --context 743`
- `python3 tools/summarize_selected_refs.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 737 --context 739 --context 741 --context 743`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_inventory_primary.yml --dry-run`

## Next Targets

- Live toggle `entry.2` on a known inventory slot and compare Quest/loadout UI
  shimmer before and after.
- Capture or synthesize a hover-only path so equip metadata movement can be
  separated from any item-seen side effect.
- Extend the selected-reference emitter only if UI proof confirms
  `entry.2 = 1` controls the new/shimmer state.

## Addendum: Sterling And Full `0x0193` Timeline Recheck

- Re-ran the generated-token scan across the full primary capture:

  ```sh
  python3 tools/diff_bap_capture.py exchange --token 0x0193 --scan-keys \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
  ```

  The last `0x0193 <item-key> 00` request is at `17:16:17.014`, before the
  Sterling package openings at `17:17:50`, `17:18:07`, and `17:18:14`.
  Therefore this capture does not contain a post-Sterling hover/equip/seen
  request for the three Sterling-created item keys.
- Decoded the Sterling selected-character contexts `753..755` with the
  array-aware schema walker. The new item refs are:
  - ctx `753`, slot `45`, kind `0x954f`, key `0x60000019d5b180f4`,
    metadata `1/103/-`.
  - ctx `754`, slot `58`, kind `0x954b`, key `0x60000019d5a3ede0`,
    metadata `1/106/-`.
  - ctx `755`, slot `59`, kind `0x954b`, key `0x60000019d5b18807`,
    metadata `1/109/-`.
- The Sterling acquisition deltas also include `root.0.4`, `root.0.9`, and
  `root.0.10`:
  - `root.0.4.0/1` steps `3/67`, `6/70`, and `9/73`.
  - `root.0.10.0` steps `45`, `48`, and `51`.
  - `root.0.9.{2,3,4}` changes every acquisition, likely carrying
    acquisition/history/event counters or hashes.
- Rechecked equip-style contexts `737` and `743`. They update only selected
  reference `entry.3` for adjacent slots, omit `root.0.4`, `root.0.9`, and
  `root.0.10`, and carry `root.0.5`/`root.0.7` instead. That separation makes
  Sterling a good acquisition/new-item bundle but still does not isolate a
  hover-seen clear bit.

Updated interpretation: `entry.2 = 1` remains associated with acquisition
entries, but it is no longer a strong standalone seen/shimmer-bit candidate.
The visible "new item" UI may depend on another field or on the acquisition
bundle around `root.0.4`/`root.0.9`/`root.0.10`. UI proof or a true hover-only
capture is still required.

## Addendum: Raw Metadata In Later Full Snapshot

Extended `tools/summarize_selected_refs.py --raw-scan-runtime-keys` to print
the three optional selected-reference metadata fields following the runtime
key in full load snapshots. This lets full snapshots be compared to sparse
creation/equip deltas.

- In the later Moon-unlocked full selected-character snapshot
  `captures/ps3/traffic/20260616-172247` context `2`, the Xander row decodes
  as:
  - bit `0xc8df..0xc982`, kind `0x972c`, key
    `0x60000019d5b18973`, metadata `1/92/0`.
- Created-then-equipped item keys from the primary capture are still present
  in that later full snapshot with `entry.2 = 1`:
  - `0x60000019d5aac2d8`: kind `0x8145`, metadata `1/1/0`.
  - `0x60000019d5b19e20`: kind `0x8164`, metadata `1/5/0`.
- The three Sterling-created keys are also present:
  - `0x60000019d5b180f4`: kind `0x954f`, metadata `1/103/0`.
  - `0x60000019d5a3ede0`: kind `0x954b`, metadata `1/106/0`.
  - `0x60000019d5b18807`: kind `0x954b`, metadata `1/109/0`.

Implication: if equipping a newly received item marks it seen, the seen bit is
not simply `entry.2`, because `entry.2` remains `1` in the later full snapshot.
The `entry.3` value tracks the post-equip slot/container index (`1` and `5` in
the equipped examples), matching the earlier sparse `0x0193` deltas. The
remaining shimmer candidates are a different selected-reference metadata field,
one of the acquisition/history groups, or a UI-local state not represented in
the captured selected-character row.

Additional verification commands:

- `python3 -m py_compile tools/summarize_selected_refs.py`
- `python3 tools/summarize_selected_refs.py captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl --context 2 --raw-scan-runtime-keys --key 0x60000019d5aac2d8 --key 0x60000019d5b19e20 --key 0x60000019d5b180f4 --key 0x60000019d5a3ede0 --key 0x60000019d5b18807`

## Addendum: Pre-Sterling `0x0195` And Runtime-Row Control Check

- Printed the normalized BAP exchange window from `17:15:30` through
  `17:18:20` with `tools/diff_bap_capture.py exchange --scan-keys`.
  The window confirms:
  - `0x0193 <runtime-key> 00` equip/apply requests end at `17:16:17.014`.
  - The only Sterling item actions are three `0x0192` requests at
    `17:17:50.126`, `17:18:07.476`, and `17:18:14.951`.
  - A later `0x02be` refresh at `17:18:19.255` follows the Sterling opens,
    but there is no post-Sterling `0x0193` or other item-key hover/seen
    request in the capture.
- Decoded the two repeated `0x0195` requests just before Sterling:
  - `17:17:37.713`, context `750`, payload
    `01959495000000000000000096158000000100`.
  - `17:17:38.580`, context `751`, same payload.
  Existing packet notes classify `0x0195` as a generic item/container
  transfer, claim, or receive-completion token. These two responses update
  `b5df2907` plus selected-character `eb4b8439`, but create no
  `0x0eb6ac38` item row.
- The `0x0195` selected-character deltas also carry `root.0.4`,
  `root.0.9`, and `root.0.10`:
  - context `750`: `root.0.4.0/1 = 15/63`, `root.0.10.0 = 41`,
    selected slot `20` metadata `2/101/-`.
  - context `751`: `root.0.4.0/1 = 0/64`, `root.0.10.0 = 42`,
    selected slot `20` metadata `3/102/-`.
  This weakens those groups as a Sterling/new-shimmer-specific bit; they look
  like broader acquisition/claim/history event state.
- Decoded Sterling-created `0x954b` runtime item rows
  `0x60000019d5a3ede0` and `0x60000019d5b18807` and compared them to the
  pre-existing initial `0x954b` row `0x60000019d4579a7f`. The schema outputs
  match except for the runtime key: `root.2.1 = 40`, `root.3 = 0x954b`,
  and `root.4.0.3 = 8` in all three rows. This rules out a simple
  `0x0eb6ac38` runtime-row shimmer bit for this same-kind control.

Current update: the best-supported packet claim is negative. The capture
shows acquisition/claim event bundles and equip/apply movements, but no
standalone hover-only seen request and no per-item runtime-row new bit. The
server can probably reproduce the acquisition "new item received" event by
replaying the selected-character `root.0.4`/`root.0.9`/`root.0.10` bundle plus
the created item reference, but the persistent shimmer/unseen clear still
requires UI proof or a capture with a true hover-only action.

## Addendum: Post-Sterling Selected-Account Incident Check

- Printed the full BAP timeline from `17:17:40` through `17:18:25` to check
  for non-generated client packets after the Sterling opens.
- Each Sterling `0x0192` acquisition is followed by selected-account client
  `0x08` kind `0x12` incident reports:
  - First open, `17:17:50.459`: contexts `401`, `402`, and `403`; context
    `403` body len `220`, trailer `d69a5000`, includes `0x954f` at body
    offset `0xcf`.
  - Second open, `17:18:07.910`: contexts `423`, `424`, and `425`; context
    `425` body len `220`, trailer `d69a5000`, includes `0x954b` at body
    offset `0xcf`.
  - Third open, `17:18:15.387`: contexts `434`, `436`, and `437`; context
    `437` body len `220`, trailer `d69a5000`, includes `0x954b` at body
    offset `0xcf`.
- Exact scans of those incident bodies did not find the Sterling runtime keys
  `0x60000019d5b180f4`, `0x60000019d5a3ede0`, or
  `0x60000019d5b18807`; they carry compact-kind/report suffixes instead.

Interpretation: the selected-account `0x12` rows are post-acquisition client
reports, analogous to the post-quest-mutation incidents observed for Xander,
Zavala, and Ikora. They are not a server-side item-seen toggle and do not give
a hover-only clear packet.

## Addendum: Whole-Capture `0x0193` Shape Aggregation

- Aggregated every generated `0x0193 <runtime-item-key> 00` request in
  `20260616-161919`, not just the pre-Sterling equip examples.
- There are 13 total `0x0193` requests:
  `16:35:49.785`, `16:44:49.105`, `16:44:55.696`, `16:52:15.557`,
  `16:52:29.772`, `16:53:47.402`, `16:57:28.932`, `16:58:45.374`,
  `17:08:00.939`, `17:16:05.619`, `17:16:08.522`, `17:16:14.194`, and
  `17:16:17.014`.
- Every response has the same structural shape:
  - p0 child `0x30d274d2/0x200000000ef35ec8`, with body length varying by
    equipment/container operation (`42`, `50`, `60`, `65`, `82`, `102`,
    `119`, or `120` bytes).
  - p4 child `0xeb4b8439/0x200000000ef35ec8`, always body len `388`.
  - no `0x0eb6ac38` runtime item child.
- The same `0xeb4b8439` len-`388` selected-character row is the movement/apply
  delta decoded earlier: it updates selected-reference metadata for slots, not
  the runtime item row itself.

Updated interpretation: if hover/equip/inspect clears a persistent
new/shimmer flag, that clear is not visible as a dedicated runtime item-row
mutation in this capture's `0x0193` responses. The run still lacks a true
hover-only packet, but the whole-capture aggregation makes `0x0193` itself a
weaker "seen toggle" candidate and strengthens the view that it is
equip/apply/container movement.

## Addendum: Full Selected Delta Group Pattern Check

Decoded every `0x0193` selected-character response context with the array-aware
schema decoder:

```sh
python3 tools/decode_bap_schema_bits.py \
  --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --handle 0x80801743 --child-token 0xeb4b8439 \
  --child-key 0x200000000ef35ec8 \
  --context 94 --context 285 --context 287 --context 396 --context 400 \
  --context 415 --context 440 --context 454 --context 598 --context 737 \
  --context 739 --context 741 --context 743 --max-depth 4
```

Across all 13 `0x0193` response contexts, the top-level selected-character
group pattern is identical: `root.0.4`, `root.0.9`, and `root.0.10` are absent,
while `root.0.5` and `root.0.7` are present. The created-then-equipped controls
at contexts `737` and `743` follow the same pattern as the rest, so their
responses do not expose a special selected-row clear distinct from ordinary
movement/apply state.

For comparison, decoded the two pre-Sterling `0x0195` claim contexts and three
Sterling `0x0192` acquisition contexts:

```sh
python3 tools/decode_bap_schema_bits.py \
  --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --handle 0x80801743 --child-token 0xeb4b8439 \
  --child-key 0x200000000ef35ec8 \
  --context 750 --context 751 --context 753 --context 754 --context 755 \
  --max-depth 4
```

Those contexts have the inverse pattern: `root.0.4`, `root.0.9`, and
`root.0.10` are present, while `root.0.5` and `root.0.7` are absent. This makes
`root.0.4`/`0.9`/`0.10` a broader acquisition/claim/history bundle, not a
Sterling-specific shimmer bit and not a hover/seen clear.

## Addendum: Item Lifecycle Aggregation

Added `tools/analyze_inventory_lifecycle.py` to correlate runtime item rows,
selected-reference metadata at creation, generated `0x0193` item-key actions,
and later full-snapshot selected-reference metadata.

The targeted-created run:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --only-targeted
```

reports 58 item/quest-shaped runtime rows in the primary capture's selected
runtime range, 13 total `0x0193` generated item actions, and 12 rows that are
both present as runtime rows and later targeted by `0x0193`. The missing one is
not a new later-created control; it is outside the filtered runtime-row set.

For every targeted item row that is visible in the later full selected snapshot,
the first selected-reference metadata field remains `1`; the field that changes
is the second metadata value, matching slot/container placement:

- `0x60000019d5aac2d8`: created at `17:15:57.905`, kind `0x8145`, slot `44`,
  creation metadata `1/98/-`; `0x0193` at `17:16:05.619` moves slot `44` to
  metadata `-/1/-`; later full snapshot is `1/1/0`.
- `0x60000019d5b19e20`: created at `17:15:53.769`, kind `0x8164`, slot `85`,
  creation metadata `1/96/-`; `0x0193` at `17:16:17.014` moves slot `85` to
  metadata `-/5/-`; later full snapshot is `1/5/0`.
- `0x60000019d5b191fc`: created at `16:57:22.981`, kind `0x80e8`, slot `84`,
  creation metadata `1/80/-`; `0x0193` at `16:57:28.932` moves slot `84` to
  metadata `-/5/-`; later full snapshot is `1/96/0`.
- `0x60000019d5b17c05`: created at `16:58:29.816`, kind `0x87f0`, slot `105`,
  creation metadata `1/81/-`; `0x0193` at `16:58:45.374` moves slot `105` to
  metadata `-/68/-`; later full snapshot is `1/68/0`.

The focused Sterling-plus-control run:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --key 0x60000019d5b180f4 \
  --key 0x60000019d5a3ede0 \
  --key 0x60000019d5b18807 \
  --key 0x60000019d5aac2d8 \
  --key 0x60000019d5b19e20
```

confirms the three Sterling-created rows are not targeted by any later `0x0193`
in this capture and have unchanged later full metadata:

- `0x60000019d5b180f4`: kind `0x954f`, slot `45`, creation `1/103/-`, later
  `1/103/0`.
- `0x60000019d5a3ede0`: kind `0x954b`, slot `58`, creation `1/106/-`, later
  `1/106/0`.
- `0x60000019d5b18807`: kind `0x954b`, slot `59`, creation `1/109/-`, later
  `1/109/0`.

Updated interpretation: the lifecycle table turns the earlier `entry.2` theory
into a stronger negative. `entry.2 = 1` persists across later full snapshots
after `0x0193` equip/apply actions, while `entry.3` tracks slot/container
movement. The capture still supports replaying acquisition bundles to reproduce
"new item received" state, but it does not identify a persistent shimmer/seen
bit or a hover-only client request.

## Addendum: Static Selected-Reference Clear Live Probe

Added `tools/build_selected_ref_push.py`, a narrow offline payload builder for
selected-character `0xeb4b8439.root.0.3.1` sparse deltas wrapped as a BAP
`0x7b` resource-list payload. It is meant for controlled row-admission probes
without adding another bespoke live mutation hook.

Validation examples:

```sh
python3 tools/build_selected_ref_push.py \
  --check --sequence 0x345 --count 94 \
  --entry 283:0x94b7:0x60000019d5b194b7:1,93,-
```

The Black Garden-shaped example round-trips through the `0x7b` parser as one
selected child with count `94`, slot `283`, kind `0x94b7`, key
`0x60000019d5b194b7`, and metadata `1/93/-`.

For the inventory control, generated several selected-reference payloads:

- Sterling current: slot `59`, kind `0x954b`, key
  `0x60000019d5b18807`, count `110`, metadata `1/109/0`, payload len `270`.
- Sterling clear-first-metadata candidate: same row with metadata `-/109/0`,
  payload len `266`.
- Equipped control current: slot `44`, kind `0x8145`, key
  `0x60000019d5aac2d8`, count `98`, metadata `1/1/0`, payload len `270`.
- Equipped control clear-first-metadata candidate: same row with metadata
  `-/1/0`, payload len `266`.

Live RPCS3 probes used the wrapper with BAP/HTTP on `127.0.0.1`, STUN on
`127.0.0.2`, no tcpdump, and
`tools/input_examples/select_titan_inventory_primary.yml` for the deterministic
UI path.

First run:
`.d1/runlogs/inventory-selected-ref-entry2-clear-primary-20260618/`

- Payload: equipped control slot `44`, metadata `-/1/0`.
- Trigger: `post-keepalive-45`.
- Result: invalid setup run. The main connection reached only keepalive index
  `23` before teardown, so `push_count=0` and the selected-reference clear was
  never sent.

Second run:
`.d1/runlogs/inventory-selected-ref-entry2-clear-primary-post10-20260618/`

- Payload: same equipped control slot `44`, metadata `-/1/0`.
- Trigger: `post-keepalive-10`.
- Server log shows the trigger fired exactly once. The sent packet was BAP
  `0x7b`, seq `31`, payload len `266`, SHA prefix `bba6ac3987f1feee`, and
  resource-list head `00000001000000044000000007bad13f`.
- The client replied with BAP `0xab` context `31`, len `557`, for which the
  server had no replay match, then disconnected about five seconds later.
- UI screenshots show `porpoise` rather than a usable loadout before/after
  comparison.

Interpretation: a blind static sparse selected-reference delta clearing the
first metadata field for a known equipped control item is not a safe server-side
shimmer toggle. The push path and payload shape are useful for row-admission
experiments, but this result strengthens the negative around `entry.2` as a
standalone seen bit. The next proof needs either a state-coherent
acquisition/selected-reference bundle or a capture with a true hover-only
seen/clear action.

Additional verification:

- `python3 -m py_compile tools/build_selected_ref_push.py`

## Addendum: Client Payload Key Scan

Extended `tools/analyze_inventory_lifecycle.py` with
`--scan-client-key-payloads`, which scans every client-to-server BAP payload for
the selected runtime item keys in both big- and little-endian form. This makes
the client-side seen/equip request claim reproducible without assuming that
every relevant packet is generated token `0x0193`.

Focused Sterling/control command:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --key 0x60000019d5aac2d8 \
  --key 0x60000019d5b19e20 \
  --key 0x60000019d5b180f4 \
  --key 0x60000019d5a3ede0 \
  --key 0x60000019d5b18807 \
  --scan-client-key-payloads
```

Result:

- Created-then-equipped control `0x60000019d5aac2d8` appears in exactly one
  client-to-server key-bearing payload: frame order `85259`,
  `17:16:05.619`, BAP `0x0a`, context `1126`, token `0x0193`, payload
  `019360000019d5aac2d800`.
- Created-then-equipped control `0x60000019d5b19e20` appears in exactly one
  client-to-server key-bearing payload: frame order `85310`,
  `17:16:17.014`, BAP `0x0a`, context `1130`, token `0x0193`, payload
  `019360000019d5b19e2000`.
- Sterling-created rows `0x60000019d5b180f4`, `0x60000019d5a3ede0`, and
  `0x60000019d5b18807` have no client-to-server key hits in the primary
  capture.

Whole-targeted command:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --only-targeted \
  --scan-client-key-payloads
```

Result: all client-to-server key hits for the 12 created rows later targeted by
item actions are big-endian generated requests shaped
`0x0193 <runtime-key> 00` at payload offset `0x2`. There are no additional
client packets carrying the runtime keys, and no little-endian hits.

Interpretation: the client request mapped by this capture is
`0x0193 <item-runtime-key> 00`, and its selected-character response moves
slot/container metadata. If hover or inspection clears a persistent shimmer bit
without equip/apply, that behavior is not visible in the primary capture as a
distinct client-to-server key-bearing packet. The three Sterling rows remain
good acquisition/new-item notification candidates, but not hover/equip clear
evidence.

Verification:

- `python3 -m py_compile tools/analyze_inventory_lifecycle.py`

## Addendum: Compact Inventory-Only Window Summary

Extended `tools/analyze_inventory_lifecycle.py` with `--start`, `--end`,
`--only-created-with-selected-entry`, and `--summary`. This gives a concise
view of the high-signal new/equip window without replaying the full verbose
lifecycle output.

Focused command:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-max 0x95ff \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --start 17:15:30 --end 17:18:20 \
  --only-created-with-selected-entry \
  --summary \
  --scan-client-key-payloads
```

Result: after excluding quest/objective-shaped `0x97xx`/`0x98xx` rows, the
window contains only five item-looking creations:

- `17:15:53.769`, key `0x60000019d5b19e20`, kind `0x8164`, slot `85`,
  metadata `1/96/- -> 1/5/0`, one client hit:
  `17:16:17.014:0x0193:off0x2:be`.
- `17:15:57.905`, key `0x60000019d5aac2d8`, kind `0x8145`, slot `44`,
  metadata `1/98/- -> 1/1/0`, one client hit:
  `17:16:05.619:0x0193:off0x2:be`.
- `17:17:50.153`, key `0x60000019d5b180f4`, kind `0x954f`, slot `45`,
  metadata `1/103/- -> 1/103/0`, no client key hit.
- `17:18:07.501`, key `0x60000019d5a3ede0`, kind `0x954b`, slot `58`,
  metadata `1/106/- -> 1/106/0`, no client key hit.
- `17:18:14.978`, key `0x60000019d5b18807`, kind `0x954b`, slot `59`,
  metadata `1/109/- -> 1/109/0`, no client key hit.

Interpretation: this is the cleanest current item-only falsifier for
`entry.2` as the persistent new/shimmer/seen bit. The created-then-equipped
controls retain `entry.2 = 1` in the later full snapshot, while only
`entry.3` moves to the equipped/container value. The Sterling-created rows are
good acquisition/new-item notification candidates, but the capture does not
show them being hovered, equipped, inspected, or cleared.

## Addendum: Selected-Summary Key Table Scan

Extended `tools/analyze_inventory_lifecycle.py` with
`--scan-selected-key-payloads`, which scans server-to-client selected-character
`eb4b8439` child payloads for selected runtime item keys in both big- and
little-endian byte order. This targets the 388-byte selected-summary rows sent
after `0x0193` item actions.

Focused command:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-max 0x95ff \
  --start 17:15:30 --end 17:18:20 \
  --only-created-with-selected-entry \
  --scan-client-key-payloads \
  --scan-selected-key-payloads \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl
```

Result:

- Created-then-equipped control `0x60000019d5aac2d8` appears in its
  `0x0193` response selected-summary row at `17:16:05.644`, context `737`,
  sequence `0x17d`, payload len `388`, byte offset `0xd9`, big-endian. It
  remains at the same offset in later 388-byte selected-summary rows at
  contexts `739`, `741`, and `743`.
- Created-then-equipped control `0x60000019d5b19e20` appears in its
  `0x0193` response selected-summary row at `17:16:17.038`, context `743`,
  sequence `0x180`, payload len `388`, byte offset `0xf9`, big-endian.
- Sterling-created rows `0x60000019d5b180f4`, `0x60000019d5a3ede0`, and
  `0x60000019d5b18807` have no selected-summary key-table hits in the primary
  capture, matching their lack of later `0x0193` client key requests.

Whole targeted-created scan:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-max 0x95ff \
  --only-targeted \
  --only-created-with-selected-entry \
  --scan-selected-key-payloads \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl
```

Result: action-response selected-summary hits appear only as big-endian keys
inside the 388-byte `eb4b8439` rows, at stable table-like offsets
`0xd9`, `0xe1`, `0xe9`, `0xf1`, `0xf9`, `0x101`, and `0x109`. Keys persist at
the same offset in later selected-summary rows until displaced by later
equipment/container changes. Example offsets:

- `0x60000019d5b19eee`: offset `0xe1`.
- `0x60000019d593af0b`: offset `0x101`.
- `0x60000019d5a3ea3b`: offset `0xe9`.
- `0x60000019d5b191fc`: offset `0xf9`.
- `0x60000019d5b17c05`: offset `0x109`.
- `0x60000019d5b179f9`: offset `0xf1`.
- `0x60000019d5aac2d8`: offset `0xd9`.

Interpretation: `0x0193 <runtime-key> 00` responses update a selected-character
summary key table for equip/apply/container state. This is separate from the
bit-packed selected-reference creation metadata and does not identify a
standalone persistent shimmer/seen bit. Together with the later full-snapshot
metadata, this makes the current capture a stronger negative for `0x0193` as a
hover-only seen clear. A positive shimmer proof still needs either a true
hover-only capture or a state-coherent acquisition/new-item bundle that can be
replayed into the UI.

Verification:

- `python3 -m py_compile tools/analyze_inventory_lifecycle.py`

## Addendum: Checklist Closure For Capture Diff And Client Request Shape

Re-ran the focused Sterling/control lifecycle summary:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --kind-max 0x95ff \
  --start 17:15:30 --end 17:18:20 \
  --only-created-with-selected-entry \
  --summary \
  --scan-client-key-payloads
```

The two created-then-equipped controls are the useful before/after diff:

- `0x60000019d5b19e20`: created at `17:15:53.769`, kind `0x8164`, slot `85`,
  selected metadata `1/96/-`; later full snapshot metadata is `1/5/0`.
  The only key-bearing client payload is `17:16:17.014:0x0193:off0x2:be`.
- `0x60000019d5aac2d8`: created at `17:15:57.905`, kind `0x8145`, slot `44`,
  selected metadata `1/98/-`; later full snapshot metadata is `1/1/0`.
  The only key-bearing client payload is `17:16:05.619:0x0193:off0x2:be`.

The three Sterling-created rows are acquisition controls, not seen-clear
examples in this capture:

- `0x60000019d5b180f4`: metadata `1/103/- -> 1/103/0`, no client key hit.
- `0x60000019d5a3ede0`: metadata `1/106/- -> 1/106/0`, no client key hit.
- `0x60000019d5b18807`: metadata `1/109/- -> 1/109/0`, no client key hit.

Also re-ran the generated-request window:

```sh
python3 tools/diff_bap_capture.py exchange \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:17:30 --end 17:18:55 --scan-keys
```

The post-Sterling main-BAP sequence contains `0x0192` acquisitions,
`0x0195` claim/receive actions, `0x02be` refreshes, launch/activity setup
tokens, and generated completion statuses, but no `0x0193` and no
Sterling-runtime-key-bearing client payload. Therefore the active checklist can
close the capture-diff and equip/apply request-shape bullets with a negative
caveat:

- The mapped client request for equipped/applied created items is
  `0x0193 <runtime-key> 00`.
- This capture does not contain a separate hover/inspect-only seen request.
- The persistent shimmer/new bit is still not identified. The `entry.2` theory
  remains falsified by the created-then-equipped controls retaining
  `entry.2 = 1` in the later full snapshot.

## Addendum: Corpus Key-Bearing Seen-Clear Scan

Added `tools/find_inventory_seen_candidates.py`, a focused corpus scanner for
created selected-character item rows whose runtime keys appear in later
client-to-server BAP packets. The intent is to make the current negative claim
reproducible outside the single Sterling/control window: if hover, inspect, or
seen-clear actions use the item runtime key, this tool should find a client
payload shape other than the known equip/apply request.

Verification:

```sh
python3 -m py_compile tools/find_inventory_seen_candidates.py
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl \
  --suspicious-only
```

The durable decrypted BAP corpus currently contains 24 created selected item
rows in the `0x8000..0x95ff` compact-kind range. Ten of those rows later have
client-to-server key-bearing payloads, and every one is the already-mapped
big-endian generated request shape `0x0193 <runtime-key> 00`. The suspicious
scan reports zero rows with repeated key hits or non-`0x0193` key-bearing
payloads:

- `20260528-235922`: 2 created selected item rows, 0 later key hits.
- `20260616-161919`: 22 created selected item rows, 10 later key hits, 0
  suspicious.
- All other tracked decrypted BAP captures: 0 created selected item rows in
  this scanner's item range.

Detailed primary-capture pass:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Relevant result:

- The ten later key-bearing client hits are all single
  `0x0193 <runtime-key> 00` equip/apply requests.
- The three Sterling acquisition rows remain key-hit negative:
  `0x60000019d5b180f4` (`0x954f`, slot `45`, metadata `1/103/-`),
  `0x60000019d5a3ede0` (`0x954b`, slot `58`, metadata `1/106/-`), and
  `0x60000019d5b18807` (`0x954b`, slot `59`, metadata `1/109/-`).

Current interpretation: across the durable corpus, there is no key-bearing
client-side seen-clear candidate for newly created items. This strengthens the
negative around `0x0193` and `entry.2`, but it still does not identify the
positive persistent shimmer field. The remaining paths are a true hover-only
capture, UI proof from a state-coherent acquisition/new-item replay, or static
client RE of the inventory new-item presentation path.

## Addendum: Static Generated-Token Neighbor Check

Used local Capstone disassembly of
`.d1/ps3-dump/NPUB31202/USRDIR/EBOOT.elf` after the Ghidra MCP could read
memory but did not expose function boundaries at the generated-token wrapper
cluster. A focused scan of `li r5, <token>` sites in `0x00411800..0x00413100`
shows the v1.24 generated-request wrapper cluster includes:

```text
0x00411ba8: li r5, 0x0193
0x00411ce0: li r5, 0x0192
0x00411e10: li r5, 0x0194
0x00411f4c: li r5, 0x0195
0x00412090: li r5, 0x01f7
0x004121ec: li r5, 0x01f8
0x00412330: li r5, 0x0259
0x004125d8: li r5, 0x02bd
0x00412748: li r5, 0x02be
0x00412ae8: li r5, 0x01f9
0x00412c20: li r5, 0x0385
0x00412d5c: li r5, 0x0387
0x00412e90: li r5, 0x0321
0x00412fc4: li r5, 0x0322
```

Then counted generated request tokens across every durable decrypted BAP
capture. Relevant totals:

```text
0x0192: 3
0x0193: 17
0x0194: 0
0x0195: 7
0x0196: 6
0x0259: 9
0x0321: 5
0x0322: 0
0x0385: 2
0x0387: 0
0x0388: 10
```

Focused capture checks also show `20260616-161919` has no `0x0194`,
`0x0322`, or `0x0387` requests. The observed `0x0259` requests are
creation/purchase-style 19-byte bodies that create selected-character item
rows and sometimes account/container deltas.

Interpretation: static adjacency makes `0x0194` an item-family generated
token worth watching for, but not a hover/seen clear candidate yet. The
durable packet corpus has zero examples of it, while all observed later
runtime-key-bearing item interactions remain `0x0193 <runtime-key> 00`.

## Addendum: Generic Task-18 "Seen" Probe Is Not Item Shimmer

Rechecked the old static probe label in `tools/rpcs3_rsp_probe.py`:
`task18-dispatch-row1c-gate` includes a breakpoint named "generic row dispatch
marks row seen" at `0x00D26B38`. This name looked relevant to inventory
shimmer, so I traced its local context before treating it as evidence.

The probe is conditioned on task row `0x1c`, dumps `task+0x470` state and the
current stride-`0x18` row entry, and is part of a generic task-18 dispatcher,
not an item-row parser. The v1.24 ELF is available locally as
`.d1/EBOOT.current.elf`; Ghidra headless and Apple LLVM PowerPC disassembly
were not available in PATH, but `rasm2` could decode the window directly:

```sh
rasm2 -d -a ppc -b 64 -e -s 0x00d26a50 <dispatcher-window-hex>
```

Relevant decoded control flow:

```text
0x00d26a70: li r27, 1
0x00d26a74: sld r27, r27, r30
...
0x00d26b10: cmpwi cr1, r3, 1
0x00d26b14: cmpwi r3, 2
0x00d26b18: bne 0xd26b38
0x00d26b1c: ld r3, 0x440(r28)
0x00d26b20: ld r4, 0x448(r28)
0x00d26b24: or r3, r3, r27
0x00d26b28: or r4, r4, r27
0x00d26b2c: std r3, 0x440(r28)
0x00d26b30: std r4, 0x448(r28)
...
0x00d26b38: bne cr1, 0xd26b48
0x00d26b3c: ld r3, 0x440(r28)
0x00d26b40: or r3, r3, r27
0x00d26b44: std r3, 0x440(r28)
0x00d26b48: addic r30, r30, 1
0x00d26b4c: addic r31, r31, 0x18
0x00d26b50: cmpwi r30, 0x2d
0x00d26b54: blt 0xd26a70
```

Interpretation: this "seen" is task-dispatch row bookkeeping. Callback return
`1` sets the row bit in task bitmask `+0x440`; return `2` sets both `+0x440`
and `+0x448`, matching row-attempt/row-complete style state. It does not point
at an inventory runtime row, selected-reference entry, hover action, or
server-controlled item shimmer flag. The inventory positive remains unknown;
the current packet evidence is still only acquisition/claim bundles and
`0x0193 <runtime-key> 00` equip/apply movement.

## Addendum: Post-Sterling Timeline Recheck

Rechecked the primary `20260616-161919` post-Sterling window without assuming
that the three newly created runtime keys must be the only relevant evidence.
The run log has only this inventory note after Xander:

```text
17:17:50 use "sterling treasure" mystery bag to get item
17:18:54 launch to moon...
```

There is no run-log note for hovering, inspecting, or equipping the Sterling
results after acquisition. The packet timeline from `17:17:30..17:18:55` shows
the Sterling-related item creations and then only refresh/launch-shaped traffic:

```text
17:17:37.713  client 0x0195, context 750
17:17:38.580  client 0x0195, context 751
17:17:49.225  client 0x02be, context 752
17:17:50.126  client 0x0192, context 753 -> slot 45, kind 0x954f, key 0x60000019d5b180f4
17:18:07.476  client 0x0192, context 754 -> slot 58, kind 0x954b, key 0x60000019d5a3ede0
17:18:14.951  client 0x0192, context 755 -> slot 59, kind 0x954b, key 0x60000019d5b18807
17:18:19.255  client 0x02be, context 756
17:18:37.358  client 0x00cd, context 757
17:18:39.591  client 0x02be, contexts 758/759
17:18:41.327  client 0x0068, contexts 760/761
17:18:42.529  client 0x02be, contexts 762/763
17:18:54.022  client 0x002a
17:18:54.544  client 0x0011
17:18:54.957  new activity connection 0x001e/0x001f
```

`tools/summarize_selected_refs.py` reports selected-character item reference
entries only for the three creation responses:

```text
ctx=753 slot=45 kind=0x954f key=0x60000019d5b180f4 meta=1,103,-
ctx=754 slot=58 kind=0x954b key=0x60000019d5a3ede0 meta=1,106,-
ctx=755 slot=59 kind=0x954b key=0x60000019d5b18807 meta=1,109,-
```

The later selected-character p4 contexts in the same window are selected-ref
negative:

```text
ctx=756 entries=0
ctx=759 entries=0
ctx=761 entries=0
ctx=763 entries=0
```

There is also no later `0x0193` after the last known equip/apply at
`17:16:17.014`, and the post-acquisition selected-account `0x12` incident
reports do not carry the Sterling runtime keys. This means the capture does not
actually contain a demonstrated hover/inspect/equip clear for the Sterling
items. The earlier "subsequently hovered or equipped" assumption is not
supported by the durable log or BAP stream. The positive shimmer/new field is
still unresolved; this capture only proves the three Sterling rows were created
and then not touched by a visible selected-reference or key-bearing client
clear before Moon launch.

## Addendum: Static `0x0194` Item-Action Dispatch

Re-anchored the static generated-request check on the current RPCS3 default
boot ELF:

```text
/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN
sha256 81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c
```

This is the SignOn/local-bootstrap build from
`progress_logs/2026-06-18-rpcs3-elf-stability-check.md`; the adjacent
`EBOOT.elf` has the older `0x00411...` layout, while the booted `EBOOT.BIN`
and `.d1/ps3-capture/EBOOT.1.24.elf` use the current `0x00471...` layout.

Scanning current-layout `li r5,<token>` instructions shows the item-family
wrapper cluster:

```text
0x00471ddc: li r5, 0x0192
0x00471ca4: li r5, 0x0193
0x00471f0c: li r5, 0x0194
0x00472048: li r5, 0x0195
```

Direct branch-reference checks and disassembly identify a single direct caller
for the `0x0194` wrapper:

```text
0x007e167c -> 0x00471c6c  item action code 5 calls 0x0193 wrapper
0x007e1698 -> 0x00471ed4  item action code 6 calls 0x0194 wrapper
```

The caller dispatches on `lwz r7, 0x64(r27)` through the jump table at
`0x0133ec40`:

```text
case 5 -> 0x007e166c -> 0x0193
case 6 -> 0x007e1688 -> 0x0194
case 7 -> 0x007e16a4 -> 0x0195
```

The `0x0194` wrapper is structurally the same item-key request shape as the
observed `0x0193` equip/apply wrapper: it receives the same 64-bit item key in
`r4`, loads generated token `0x0194`, stores the high/low key words, writes a
zero tail byte/field, and submits through the common helper at `0x0047676c`.
The expected packet shape is therefore:

```text
0194 <u64 runtime item key> 00
```

This is a stronger static lead than the earlier "adjacent token" note:
`0x0194` is a real item-action dispatcher branch next to the observed `0x0193`
equip/apply action. It still is not captured evidence of
hover/inspect/new-clear behavior. Across durable decrypted captures, token
`0x0194` has zero observed client requests, and the primary Sterling window
does not contain a later key-bearing clear. The next hover/shimmer capture
should run the `generated-request-builder-v124` RPCS3 probe, which now has
breakpoints for `0x0192..0x0195` token loads/submits plus the item action-code
`5` and `6` callsites.

## Addendum: Invalid Live `0x0194` RSP Probe

Attempted the live follow-up with the current local server and RPCS3 default
boot ELF, arming only the generated item-family breakpoints and the item
action-code `5`/`6` callsites:

```text
0x00471ca4  token 0x0193 load
0x00471d90  token 0x0193 submit-side site
0x00471f0c  token 0x0194 load
0x00471ff8  token 0x0194 submit-side site
0x007e167c  action code 5 -> 0x0193 call
0x007e1698  action code 6 -> 0x0194 call
```

The probe connected to RPCS3's GDB stub and inserted the breakpoints, but
RPCS3 closed the remote connection immediately after continue. The emulator
then exited before the inventory input flow could run:

```text
remote closed during continue: remote closed while reading
```

The server trace for the run was still zero bytes, and the screenshot captured
after the close was the host desktop rather than a Destiny frame. RPCS3's logs
show multiple SPU segfaults followed by:

```text
Verification failed (object: 0x0)
.../rpcs3/util/atomic.cpp:479[:3] in cond_free(...)
Build: 0.0.40-19351-c61cc7e5 Alpha | master | local_build
```

Interpretation: this run is invalid for item behavior. It provides no evidence
that hover/inspect emits or does not emit `0x0194`, because the client crashed
before the UI path and before any useful BAP traffic. The static `0x0194`
action-code lead remains open, but the current RSP breakpoint placement is too
unstable to use as-is; the next live probe should either arm later after the
inventory screen is already loaded, use a single one-shot breakpoint, or rely
on packet/UI capture without the GDB/RSP breakpoints.

## Addendum: Clean No-RSP Hover/Open Control

Ran a follow-up without GDB/RSP breakpoints or diagnostic client hooks, using
the marker-free main-built server binary `.d1/bin/d1-server-current` and the
deterministic inventory flow:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_inventory_primary.yml \
  --output-dir .d1/runlogs/inventory-no-rsp-hover-open-20260618/flow
```

Run directory:
`.d1/runlogs/inventory-no-rsp-hover-open-20260618/`

The flow status is `ok`. It reached the primary-slot hover checkpoint at step
`24` and the opened primary item-card checkpoint at step `27`:

```text
.d1/runlogs/inventory-no-rsp-hover-open-20260618/flow/024-screenshot.png
.d1/runlogs/inventory-no-rsp-hover-open-20260618/flow/027-screenshot.png
```

Trace checks:

```sh
python3 tools/diff_bap_capture.py exchange \
  .d1/runlogs/inventory-no-rsp-hover-open-20260618/decrypted_bap.jsonl \
  --scan-keys
python3 tools/diff_bap_capture.py exchange \
  .d1/runlogs/inventory-no-rsp-hover-open-20260618/decrypted_bap.jsonl \
  --token 0x0193 --scan-keys
python3 tools/diff_bap_capture.py exchange \
  .d1/runlogs/inventory-no-rsp-hover-open-20260618/decrypted_bap.jsonl \
  --token 0x0194 --scan-keys
```

The generated-request timeline contains only:

```text
15:02:43.555  0x01f7
15:02:43.681  0x00ce
15:03:21.448  0x01f8  character_key=0x200000000ef35ec8
15:03:24.064  0x02be
15:03:24.064  0x00cd
15:03:27.884  0x02be
15:03:33.069  0x0068
15:04:21.929  0x02be
```

Both focused token scans return no rows: there is no `0x0193` and no `0x0194`
in this live trace.

Interpretation: clean primary-slot hover/open of an already-visible equipped
item does not emit the static `0x0194 <runtime-key> 00` candidate, nor the
known `0x0193 <runtime-key> 00` equip/apply action. This is a useful packet
negative for that UI path and removes the unstable RSP probe from the result,
but it is not a positive shimmer/seen-clear proof because the target item was
not newly acquired or visibly shimmering at the start of the flow.

## Addendum: Reproducible Current-ELF Item-Action Check

Added `tools/analyze_item_action_dispatch.py` so the static `0x0194` lead can
be checked against the booted ELF without relying on the stale Ghidra-loaded
`EBOOT.elf`.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
```

The script validates the default RPCS3 boot ELF hash
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c` and
confirms:

```text
0x0133ec0c  cui::c_item_progression_reward_item_container
0x007e1394  lwz r7,0x64(r27)
0x0133ec40  item-action jump table
case 5      -> 0x007e166c -> 0x00471c6c token 0x0193
case 6      -> 0x007e1688 -> 0x00471ed4 token 0x0194
case 7      -> 0x007e16a4 -> 0x00472004 token 0x0195
```

The new component-string anchor changes the interpretation of the static lead.
`0x0194` is still a real item-key action branch next to the observed
`0x0193`, but the surrounding component is a progression/reward item
container. With zero durable `0x0194` packets and no UI proof, this should be
tracked as an unobserved progression/reward item-container action candidate,
not as a proven ordinary hover/inspect seen-clear path.

## Addendum: Compact-Kind Incident Scan

Extended `tools/analyze_inventory_lifecycle.py` with
`--scan-client-kind-incidents`, which scans client selected-account kind-`0x12`
incident bodies for the compact item kind of each selected runtime row. This
is deliberately separate from `--scan-client-key-payloads`: kind-only hits are
ambiguous for duplicate item kinds and are not runtime-key seen-clear proof.
The per-item summary defaults to a two-second post-create window to reduce
same-kind duplicate noise.

Verification:

```sh
python3 -m py_compile tools/analyze_inventory_lifecycle.py
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --kind-max 0x95ff \
  --start 17:15:30 --end 17:18:20 \
  --only-created-with-selected-entry \
  --summary \
  --scan-client-key-payloads \
  --scan-client-kind-incidents
```

Focused result:

```text
17:15:53.769 0x8164 key 0x60000019d5b19e20
  key hit: 17:16:17.014 0x0193 offset 0x2
  kind incident: 17:15:53.975 selected-account kind 0x12 body+0xcc
17:15:57.905 0x8145 key 0x60000019d5aac2d8
  key hit: 17:16:05.619 0x0193 offset 0x2
  kind incident: 17:15:58.179 selected-account kind 0x12 body+0xcc
17:17:50.153 0x954f key 0x60000019d5b180f4
  no key hit
  kind incident: 17:17:50.459 selected-account kind 0x12 body+0xcf
17:18:07.501 0x954b key 0x60000019d5a3ede0
  no key hit
  kind incident: 17:18:07.910 selected-account kind 0x12 body+0xcf
17:18:14.978 0x954b key 0x60000019d5b18807
  no key hit
  kind incident: 17:18:15.387 selected-account kind 0x12 body+0xcf
```

Interpretation: selected-account kind-`0x12` incidents are not a
Sterling-specific hover or seen-clear path. The two created-then-equipped
controls emit the same kind-only incident pattern immediately after creation,
before their later `0x0193 <runtime-key> 00` equip/apply requests. The Sterling
rows also emit immediate kind-only incidents but no runtime-key client packet.
Treat these incidents as post-acquisition client reports analogous to the
post-quest-mutation incidents, not as persistent new/shimmer state.

## Addendum: Root-Level Seen-Candidate Corpus Scan

Updated `tools/find_inventory_seen_candidates.py` so directory inputs expand
to canonical `decrypted/decrypted_bap.jsonl` files. This makes the durable
capture corpus scan reproducible without shell glob expansion:

```sh
python3 -m py_compile tools/find_inventory_seen_candidates.py
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --suspicious-only
```

Result summary:

```text
TOTAL created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
```

Interpretation: across the canonical tracked PS3 capture set, every created
selected item row that later appears in a client-to-server key-bearing packet
uses the known `0x0193 <runtime-key> 00` equip/apply shape. There are still
zero repeated-key or non-`0x0193` candidates for a hover/inspect seen-clear
request.

## Addendum: State-Coherent Sterling Acquisition Diagnostic Mode

Added a narrow server push mode for the remaining live UI proof path:
`inventory-acquisition-diagnostic`. The mode preserves the captured Sterling
Treasure acquisition resource list from
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, BAP
`0x7b` context `755` at `17:18:14.978`, but rewrites the p4 parent sequence
from the live session before sending.

Captured packet shape:

```text
parent type=4 key=0x4000000007bad13f captured_seq=0x18b children=2
  child0 token=0xeb4b8439 key=0x200000000ef35ec8 len=0x132
    selected slot=59 kind=0x954b key=0x60000019d5b18807 meta=1,109,-
  child1 token=0x0eb6ac38 key=0x60000019d5b18807 len=0x9b
    runtime kind=0x954b
```

Implementation:

- Added `internal/bap/inventory_acquisition.go` with the captured payload and
  live `state.nextResourceSequence(...)` rewrite.
- Wired the explicit `-bap-push-mode inventory-acquisition-diagnostic` mode in
  `internal/bap/server.go`.
- Added `internal/bap/inventory_acquisition_test.go` to pin the two-child
  resource-list shape, runtime item kind/key, and live sequence rewrite.

Verification:

```sh
go test ./internal/bap
```

Result:

```text
ok  	github.com/kallsyms/d1-server/internal/bap	1.102s
```

Live follow-up:

- Ran `.d1/bin/d1-server-current` with
  `-bap-push-mode inventory-acquisition-diagnostic`,
  `-bap-push-trigger post-keepalive-75`, replay baseline `titan-light8`, and
  trace output
  `.d1/runlogs/inventory-acquisition-diagnostic-20260618/decrypted_bap.jsonl`.
- Drove `tools/input_examples/select_titan_inventory_primary.yml` to the
  inventory hover/open screenshots, then let the keepalive trigger fire.
- The server built and sent exactly one BAP `0x7b` acquisition push at
  keepalive `75`, local context `101`, payload len `518`, sha256 prefix
  `535f8881af86025d`, rewritten live p4 sequence `97`, item key
  `0x60000019d5b18807`.
- The client stayed connected after the push, continued sending keepalives, and
  later emitted normal large `0x0a` generated-completion refresh requests; no
  immediate `porpoise` or write-side disconnect occurred before manual
  shutdown.
- Captured screenshots:
  `.d1/runlogs/inventory-acquisition-diagnostic-20260618/pre-push.png` and
  `.d1/runlogs/inventory-acquisition-diagnostic-20260618/post-push.png`.

Interpretation: this is not a solved shimmer/new bit. It gives the next live
run a safer way to replay the complete captured acquisition/new-item bundle
without stale p4 sequencing, and the first live run shows that packet is
accepted without immediate session failure. The positive proof still requires
isolating which field controls the persistent shimmer/seen presentation.

## Addendum: Optional Third Metadata Follow-Up Diagnostic

Added a second narrow inventory push mode for the next live UI proof:
`inventory-acquisition-meta3-diagnostic`. This mode keeps the accepted
Sterling acquisition bundle from context `755`, then follows it with a
selected-only `0xeb4b8439` sparse delta using the next p4 resource sequence.

The follow-up preserves the four selected-reference entries from captured
context `755`:

```text
slot 3   kind=-      key=-                  meta=3,111,-
slot 5   kind=0x9623 key=-                  meta=1,110,-
slot 20  kind=0x7fff key=-                  meta=0,0,-
slot 59  kind=0x954b key=0x60000019d5b18807 meta=1,109,0
```

The only semantic change relative to the captured acquisition selected row is
slot `59`'s optional third metadata field: `meta=1,109,-` becomes
`meta=1,109,0`. This matches the later full selected-character snapshot for
the same row while preserving `entry.2` and `entry.3`.

Implementation:

- Added mode constant `inventory-acquisition-meta3-diagnostic`.
- `inventoryAcquisitionMeta3DiagnosticPushes` emits two BAP `0x7b` pushes:
  acquisition at live p4 sequence `N`, then selected-only metadata follow-up
  at sequence `N+1`.
- The selected-only child body is `0x101` bytes and contains no duplicate
  runtime item row.
- Wired the mode through state-aware push handling so both packets use the
  live connection's p4 sequence tracker, not fixed raw-hex sequence values.

Verification:

```sh
go test ./internal/bap
```

Result:

```text
ok  	github.com/kallsyms/d1-server/internal/bap	1.036s
```

Interpretation: this is still not a completed shimmer/new proof. It makes the
`entry.4 absent vs zero` hypothesis runnable with a state-coherent packet pair.
The next live run should use
`-bap-push-mode inventory-acquisition-meta3-diagnostic` and the deterministic
inventory flow, then compare before/acquisition/follow-up screenshots for the
target item or any inventory new/shimmer marker.

## Addendum: Live Meta3 Follow-Up Diagnostic

Ran the `inventory-acquisition-meta3-diagnostic` live probe against RPCS3 with
the local capture wrapper output in
`.d1/runlogs/inventory-meta3-diagnostic-20260619/`.

Command shape:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir .d1/runlogs/inventory-meta3-diagnostic-20260619 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture titan-light8 \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --bap-push-mode inventory-acquisition-meta3-diagnostic \
  --bap-push-trigger post-keepalive-75
```

Input script:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_inventory_primary.yml \
  --output-dir .d1/runlogs/inventory-meta3-diagnostic-20260619/flow
```

Result:

- The deterministic flow completed successfully and produced the expected
  primary-slot hover/open screenshots.
- The push fired exactly at keepalive `75`.
- Server log lines `443` through `445` show the two-packet plan and both sent
  frames:
  - acquisition `0x7b`, payload len `518`, sha256 prefix
    `535f8881af86025d`, live p4 sequence `101`;
  - selected-only follow-up `0x7b`, payload len `298`, sha256 prefix
    `4d0121b2282524c2`, live p4 sequence `102`.
- The BAP session remained alive through keepalive `78` and later generated
  refresh traffic, then was stopped manually. The session summary records
  `pushes_sent="#1:bap=0x7b(record-list)/len=518 #2:bap=0x7b(record-list)/len=298"`.
- Screenshots:
  - pre-trigger idle:
    `.d1/runlogs/inventory-meta3-diagnostic-20260619/idle-keepalive-check.png`
  - post-trigger:
    `.d1/runlogs/inventory-meta3-diagnostic-20260619/post-trigger.png`

Visual outcome: the visible character/loadout screen did not change between
the idle and post-trigger captures. No obvious new/shimmer marker appeared on
the visible equipment grid.

Interpretation: this is a useful negative for the isolated
`slot 59 meta=1,109,- -> meta=1,109,0` selected-reference follow-up as a
visible loadout shimmer toggle. It does prove the two-packet acquisition plus
follow-up shape is accepted by the client with live p4 sequencing. The
persistent inventory new/shimmer bit remains unidentified.

## Addendum: Neighbor UI Tables Are Not Generated Requests

Extended the current-ELF item-action check so the neighboring UI callback
tables are printed by the same reproducible command:

```sh
python3 tools/analyze_item_action_dispatch.py
```

Verification still uses the current RPCS3 boot ELF:

```text
sha256 81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c
```

The extra tables are:

```text
0x0133e8a0  cui::c_investment_item_widget nearby table
  case 0 -> 0x007d6fc8
  case 1 -> 0x007d6fd0
  case 2 -> 0x007d6fd8
  case 3 -> 0x007d6fe0
  case 4 -> 0x007d6fd0
  case 5 -> 0x007d6fe8

0x0133a6c0  c_cui_loot_pickup_item_server_message_component nearby table
  case 0 -> 0x00776034
  case 1 -> 0x00776040
  case 2 -> 0x0077604c
  case 3 -> 0x00776058
  case 4 -> 0x00776064
  case 5 -> 0x00000000

0x0133a6e0  loot-pickup display/state table
  case 0 -> 0x00776094
  case 1 -> 0x007760a0
  case 2 -> 0x007760a0
  case 3 -> 0x007760ac
  case 4 -> 0x007760ac
```

Manual disassembly of those targets shows local UI enum/display state writes
such as `stb r5,0(r3)`, `stb r6,1(r31)`, and `stb r3,0(r31)`. They do not load
generated request tokens and do not call the common submit helper
`0x0047676c`. This makes them useful false leads to rule out: the nearby
investment item widget and loot-pickup tables are not packet-emitting
hover/seen-clear paths.

`tools/elf_ppc_refs.py` now also reports allocated big-endian 64-bit
literal/pointer hits (`be64_hits`) in addition to direct branch and 32-bit
word hits. That helped distinguish pointer-table data around the UI strings
from executable generated-request wrappers.

## Addendum: Inventory-Tab Acquisition UI Proof

Added a deterministic inventory-tab flow:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_inventory_tab.yml \
  --output-dir .d1/runlogs/inventory-acquisition-inventory-tab-trigger20-20260619/flow
```

The flow starts at title, selects the Titan, opens the Start menu, presses
`R1`, and captures the inventory tab. Dry-run parsing passed before the live
probe, and the live `flow-summary.json` completed with status `ok`.

Live probe:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir .d1/runlogs/inventory-acquisition-inventory-tab-trigger20-20260619 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture titan-light8 \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --bap-push-mode inventory-acquisition-diagnostic \
  --bap-push-trigger post-keepalive-20
```

Result:

- The inventory tab was visible before the push. Screenshot
  `.d1/runlogs/inventory-acquisition-inventory-tab-trigger20-20260619/flow/020-screenshot.png`
  shows Materials `4/20`, Consumables `0/20`, Mission `0/10`.
- The push fired exactly at keepalive `20`. Server log lines `183..184` show
  the built and sent BAP `0x7b` record-list push: payload len `518`, sha256
  prefix `535f8881af86025d`, captured context `755`, captured sequence `395`,
  item key `0x60000019d5b18807`, local sequence `41`.
- Post-push screenshot
  `.d1/runlogs/inventory-acquisition-inventory-tab-trigger20-20260619/inventory-tab-post-push.png`
  shows Materials `5/20`; the Materials row now contains one additional stack.
- The client continued through later keepalives and generated refreshes until
  manual shutdown. RPCS3 and the capture wrapper were stopped cleanly after
  the screenshots and log evidence were captured.

Interpretation: this is a live UI proof that the server can send the
state-coherent Sterling acquisition bundle and cause the inventory page to
admit a new material item. It still does not identify the persistent
new/shimmer/seen bit. The visible change is item acquisition/count admission,
not a demonstrated toggle between unseen and seen states for an existing item.

## Addendum: Fresh Material Hover Negative

Ran a follow-up live probe to hover the newly admitted material stack after the
accepted Sterling acquisition bundle, using the deterministic inventory-tab
flow:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_inventory_tab.yml \
  --output-dir .d1/runlogs/inventory-acquisition-hover-new-material-20260619/flow
```

Server wrapper:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir .d1/runlogs/inventory-acquisition-hover-new-material-20260619 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture titan-light8 \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --bap-push-mode inventory-acquisition-diagnostic \
  --bap-push-trigger post-keepalive-20
```

Result:

- The flow completed with status `ok` and reached the inventory tab before the
  push.
- The push fired at keepalive `20`. Server log lines `182..183` record the
  built and sent BAP `0x7b` record-list push: payload len `518`, sha256 prefix
  `535f8881af86025d`, captured context `755`, captured sequence `395`, item
  key `0x60000019d5b18807`, local sequence `41`.
- Pre-push screenshot
  `.d1/runlogs/inventory-acquisition-hover-new-material-20260619/inventory-before-acquisition-push.png`
  shows the inventory page before the extra material stack.
- Post-push screenshot
  `.d1/runlogs/inventory-acquisition-hover-new-material-20260619/inventory-after-acquisition-push-before-hover.png`
  shows Materials `5/20` with the fifth stack inserted.
- Hover screenshot
  `.d1/runlogs/inventory-acquisition-hover-new-material-20260619/inventory-hover-new-material.png`
  shows the fifth stack hovered with the `YELLOW CHROMA` tooltip and stack
  count `3`.
- After the hover, the client stayed connected until manual shutdown. RPCS3
  and the wrapper were stopped cleanly.

Parsed every client `generated-completion-request` in the server log. None
contained the newly acquired item key:

```text
18:59:07 ctx=4 token=0x01f7 len=47 keyhit=false
18:59:07 ctx=5 token=0x00ce len=11 keyhit=false
18:59:41 ctx=15 token=0x01f8 len=11 keyhit=false
18:59:43 ctx=16 token=0x02be len=2403 keyhit=false
18:59:44 ctx=17 token=0x00cd len=3 keyhit=false
18:59:48 ctx=22 token=0x02be len=2403 keyhit=false
18:59:53 ctx=25 token=0x0068 len=3 keyhit=false
19:00:40 ctx=36 token=0x02be len=2403 keyhit=false
19:01:28 ctx=46 token=0x02be len=2403 keyhit=false
19:02:17 ctx=56 token=0x02be len=2403 keyhit=false
19:03:17 ctx=68 token=0x02be len=2403 keyhit=false
19:04:07 ctx=78 token=0x02be len=2403 keyhit=false
19:05:00 ctx=89 token=0x02be len=2403 keyhit=false
```

The post-acquisition `0x02be` refresh bodies were stable before the hover.
Contexts `46`, `56`, `68`, and `78` all had the same normalized body sha256
prefix `d3418326f3a4b608`; context `89` changed only one generic refresh byte
after hover and still had no key hit. The later byte-level helper pins this as
`+0x0429:0b->09`. The BAP session summary likewise showed only normal
keepalives and generated refreshes after the push, with no `0x0193`/`0x0194`
item action for `0x60000019d5b18807`.

Interpretation: hover over the newly acquired `YELLOW CHROMA` material does
not emit a key-bearing seen-clear request in this run, and the generated
`0x02be` changes do not carry the item key or identity. This is a fresh
negative for hover-driven packet clearing, not a positive identification of
the persistent new/shimmer/seen field.

## Addendum: Static Item-Action Caller Split

Extended `tools/analyze_item_action_dispatch.py` so it reports callers of the
item-key generated-request wrappers that sit outside the
`cui::c_item_progression_reward_item_container` action jump table.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
```

The current boot ELF still matches the expected marker-free hash
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
The new caller split is:

```text
wrapper_callers_outside_action_table:
  token 0x0193: 0x007755d4
  token 0x0194: <none>
  token 0x0195: <none>
```

Interpretation: `0x0194` is still a real item-key wrapper, but all currently
known direct callers enter it through the progression reward-container action
table. The observed equip/apply wrapper `0x0193` has both that table path and
an additional direct caller outside the table. This strengthens the negative
for `0x0194` as an ordinary hover/inspect seen-clear path; keep it as an
unobserved progression/reward-container action until a capture actually emits
`0194 <runtime-key> 00`.

## Addendum: Gear Acquisition Packet-Admission Proof

Added a second narrow acquisition push mode:
`inventory-gear-acquisition-diagnostic`. It reconstructs the captured gear
grant from `captures/ps3/traffic/20260616-161919`, BAP `0x7b` context `733`
at `17:15:57.905`, using live p4 sequencing:

```text
selected slot=44 kind=0x8145 key=0x60000019d5aac2d8 meta=1,98,-
runtime item child token=0x0eb6ac38 key=0x60000019d5aac2d8 len=0x9b
```

Static lookup through the active `0x80a5f178` kind table maps raw compact kind
`0x8145` to decoded index `0x0145`, public hash `0xc19e7409`, and investment
row `0x80a60882`; the readable item label is not resolved yet.

The first live attempt used `post-keepalive-20` and did not fire before the
session was stopped, so it is not evidence. The valid follow-up used:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir .d1/runlogs/inventory-gear-acquisition-trigger10-20260619 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture titan-light8 \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --bap-push-mode inventory-gear-acquisition-diagnostic \
  --bap-push-trigger post-keepalive-10
```

Input flow:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_inventory_primary.yml \
  --output-dir .d1/runlogs/inventory-gear-acquisition-trigger10-20260619/flow
```

Result:

- The flow completed with status `ok`.
- The push fired at keepalive `10`. Server log lines `142..145` show one
  BAP `0x7b` push, payload len `437`, sha256 prefix `0050e05fdc396caf`,
  captured context `733`, captured sequence `378`, and item key
  `0x60000019d5aac2d8`.
- The client continued after the push through keepalives `11..19`, sent a
  later generated `0x02be` refresh at context `43`, and then disconnected only
  after the scripted flow ended and the run was stopped.
- Session summary records
  `pushes_sent="#1:bap=0x7b(record-list)/len=437"`.
- Screenshots
  `.d1/runlogs/inventory-gear-acquisition-trigger10-20260619/flow/017-screenshot.png`
  and `flow/024-screenshot.png` show the character/loadout screen. They do
  not expose the carried-item list for slot `44`, so this run is packet
  admission/stability proof, not visible shimmer proof.

Interpretation: the gear acquisition bundle is accepted when fired early
enough, and `post-keepalive-10` is the reliable trigger for this flow. This
does not identify or toggle the persistent inventory new/shimmer bit.

## Addendum: Inventory-Tab Meta3 Follow-Up

Ran the two-packet `inventory-acquisition-meta3-diagnostic` probe again, this
time with the inventory tab already open and a 20 second delay between the
accepted acquisition bundle and the selected-only metadata follow-up. This
tested whether the optional third selected-reference metadata field has an
inventory-tab visible effect that was missed by the earlier loadout-screen
probe.

Setup:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir .d1/runlogs/inventory-meta3-inventory-tab-delay-20260619 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture titan-light8 \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --bap-push-mode inventory-acquisition-meta3-diagnostic \
  --bap-push-trigger post-keepalive-20 \
  --bap-push-delay 20s
```

RPCS3 was started through the default installed `EBOOT.BIN`, which byte-matches
the marker-free local-bootstrap
`EBOOT.1.24.signon8443.signedmanifest.elf` (`sha256
81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`).
The flow command was:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_inventory_tab.yml \
  --output-dir .d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/flow
```

Result:

- The flow completed with status `ok` and reached the inventory tab.
- Pre-push screenshot
  `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/pre-push-inventory-tab.png`
  shows Materials `4/20`.
- The first push fired at keepalive `20` at `20:01:53.600`. Server log line
  `186` records BAP `0x7b`, local sequence `41`, payload len `518`, sha256
  prefix `535f8881af86025d`, captured context `755`, captured sequence `395`,
  item key `0x60000019d5b18807`.
- Intermediate screenshot
  `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/after-acquisition-before-meta3-clear.png`
  was captured at `20:02:10`, before the second push, and shows Materials
  `5/20` with the fifth `YELLOW CHROMA` stack count `3`.
- The selected-only metadata follow-up fired at `20:02:13.602`. Server log
  line `188` records BAP `0x7b`, local sequence `42`, payload len `298`,
  sha256 prefix `4d0121b2282524c2`, changing the slot-`59`
  `0x60000019d5b18807` sparse selected ref from `meta=1,109,-` to
  `meta=1,109,0`.
- Final screenshots
  `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/after-meta3-clear.png`
  and
  `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/after-meta3-clear-late.png`
  were captured at `20:02:44` and `20:04:42`; both show the same Materials
  `5/20` state.
- The client stayed connected through later generated `0x02be` refreshes and
  keepalive `67`; it disconnected only when RPCS3/server teardown began.

Pixel comparison of the inventory screenshots shows `pre -> acquisition`
changes in the Materials count and fifth slot, as expected. `acquisition ->
meta3` changes the Materials strip, but the acquisition-only control run
`.d1/runlogs/inventory-acquisition-inventory-tab-trigger20-20260619/inventory-tab-post-push.png`
already shows the same stable fifth-stack presentation without any meta3
follow-up. The stable `meta3 -> late` diff is small and localized to normal
UI/cursor/text antialiasing.

Interpretation: the optional third metadata field is still only an accepted
state-delta candidate, not a proven shimmer/new field. The live run proves the
two-packet acquisition plus `meta=1,109,- -> 1,109,0` sequence is packet-safe
on the inventory tab and persists through generated refreshes, but it does not
isolate a visible server-side seen/new toggle.

## Addendum: Corpus Generated Token Summary

Added `--token-summary` to `tools/find_inventory_seen_candidates.py` so the
item-family generated request token inventory can be reproduced from the same
created-item corpus scan instead of from one-off packet searches.

Verification:

```sh
python3 -m py_compile tools/find_inventory_seen_candidates.py
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --suspicious-only \
  --token-summary
```

The standard durable capture expansion printed:

```text
TOTAL created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7]
```

Interpretation: durable captures contain the observed `0x0193` equip/apply
shape and some neighboring generated item-family requests, but still no
`0x0194` packets. This strengthens the negative for `0x0194` as an ordinary
hover/inspect seen-clear path; keep it as an unobserved progression/reward
container action until a capture exercises it.

## Addendum: Compact-Kind Client Payload Scan

Extended `tools/find_inventory_seen_candidates.py` with optional
`--scan-kind-payloads` and `--kind-hit-window`. The existing runtime-key scan
remains the main seen-clear signal; this new mode only reports later
client-to-server payloads containing the created row's 16-bit compact kind, so
it can catch keyless reports without treating common short-word hits as item
instance proof.

Verification:

```sh
python3 -m py_compile tools/find_inventory_seen_candidates.py
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-min 0x954b --kind-max 0x954f \
  --scan-kind-payloads \
  --kind-hit-window 90
```

Focused Sterling result:

```text
created_selected=3 with_later_client_key_hits=0 suspicious=0
17:17:50.153 key=0x60000019d5b180f4 kind=0x954f kind_hits=1
  17:17:50.459 selected-account 0x08 ctx403 kind=0x954f off=0xe0
17:18:07.501 key=0x60000019d5a3ede0 kind=0x954b kind_hits=2
  17:18:07.910 selected-account 0x08 ctx425 kind=0x954b off=0xe0
  17:18:15.387 selected-account 0x08 ctx437 kind=0x954b off=0xe0
17:18:14.978 key=0x60000019d5b18807 kind=0x954b kind_hits=1
  17:18:15.387 selected-account 0x08 ctx437 kind=0x954b off=0xe0
```

These kind-only hits are the same post-acquisition selected-account incident
reports already noted from the timeline; they do not carry the Sterling
runtime keys and are not a hover/equip/inspect clear. The duplicate
`0x954b` hit at `17:18:15.387` naturally matches both same-kind Sterling
creations, which is why compact-kind hits are weaker than runtime-key hits for
per-item seen-state mapping.

Current interpretation: the primary capture has compact-kind client reports
after Sterling acquisition, but still no item-instance key-bearing packet and
no later selected-reference/runtime-row mutation that would isolate a
persistent shimmer clear. The shimmer/new positive remains unresolved.

## Addendum: Non-BAP Surface Check For Sterling Seen State

Rechecked the other durable artifacts in the primary Sterling capture before
continuing to treat BAP as the only useful protocol surface for item-seen state.

Commands:

```sh
wc -l \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_demonware210.jsonl \
  captures/ps3/traffic/20260616-161919/https_chunks.jsonl \
  captures/ps3/traffic/20260616-161919/https_flows.jsonl \
  captures/ps3/traffic/20260616-161919/dns.jsonl \
  captures/ps3/traffic/20260616-161919/LOG
rg -n "d5b180f4|d5a3ede0|d5b18807|954f|954b|Sterling|hover|seen|equip|equipped|inspect|item" \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_demonware210.jsonl \
  captures/ps3/traffic/20260616-161919/https_chunks.jsonl \
  captures/ps3/traffic/20260616-161919/https_flows.jsonl \
  captures/ps3/traffic/20260616-161919/dns.jsonl \
  captures/ps3/traffic/20260616-161919/LOG
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:17:40 --end 17:18:40 \
  --only-created-with-selected-entry \
  --summary --scan-client-key-payloads --scan-client-kind-incidents \
  --client-kind-window-seconds 90
```

Result:

- `decrypted_demonware210.jsonl` has zero lines.
- HTTPS has one SignOn flow/two chunks from `16:20:01`, before gameplay and
  unrelated to Sterling/inventory seen state.
- Only the human `LOG` mentions Sterling or equip text outside BAP.
- The BAP lifecycle rerun still shows the three Sterling creations at
  `17:17:50.153`, `17:18:07.501`, and `17:18:14.978` with zero
  client-to-server runtime-key hits and only the selected-account kind-`0x12`
  compact-kind incidents.

Current interpretation: this specific capture does not hide a decrypted
Demonware/HTTPS item-seen request. For Sterling, the unresolved seen/shimmer
state must be local client state, BAP state already inspected, or a server
field that is not exercised by this run.

## Addendum: Later Full-Snapshot Metadata Calibration

Rechecked the strongest selected-reference metadata candidate against the next
full selected-character snapshot instead of only within the acquisition capture.
The important comparison is between the Sterling acquisition rows in
`captures/ps3/traffic/20260616-161919` and the later initial load in
`captures/ps3/traffic/20260616-172247`.

Commands:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:17:40 --end 17:18:40 \
  --only-created-with-selected-entry \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --summary --scan-client-key-payloads --scan-client-kind-incidents \
  --client-kind-window-seconds 90

python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 16:36:00 --end 17:16:30 \
  --only-created-with-selected-entry --only-targeted \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --summary --scan-client-key-payloads

python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 16:36:00 --end 17:18:40 \
  --only-created-with-selected-entry --only-untargeted \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --summary --scan-client-key-payloads

python3 tools/analyze_runtime_row_templates.py \
  captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl \
  --kind 0x954b --kind 0x954f \
  --show-examples --example-limit 20 --show-group-diffs
```

Focused Sterling result:

```text
17:17:50.153 key=0x60000019d5b180f4 kind=0x954f slot=45 create_meta=1,103,- later_meta=1,103,0 actions=0 client_key_hits=-
17:18:07.501 key=0x60000019d5a3ede0 kind=0x954b slot=58 create_meta=1,106,- later_meta=1,106,0 actions=0 client_key_hits=-
17:18:14.978 key=0x60000019d5b18807 kind=0x954b slot=59 create_meta=1,109,- later_meta=1,109,0 actions=0 client_key_hits=-
```

Controls:

- Created-then-equipped rows also move from sparse selected-reference
  `entry.4 = -` to later full-snapshot `entry.4 = 0`, while carrying the
  expected `0x0193 <runtime-key> 00` key-bearing request.
- Passive untargeted rows with no key-bearing item action do the same
  sparse-absent to full-zero transition when they survive into the later full
  snapshot.
- The three Sterling runtime rows reappear in the later `20260616-172247`
  full snapshot with the same normalized runtime bodies as acquisition time.
  Across the durable corpus, `0x60000019d5a3ede0`,
  `0x60000019d5b18807`, and `0x60000019d5b180f4` each keep their own
  normalized `0x0eb6ac38` template after embedded key, compact kind, and
  tail selector are normalized.

Interpretation: selected-reference `entry.4 = 0` is not a persistent
new/shimmer/seen clear. It is the normal full-snapshot/default representation
for rows that were sparse-created with `entry.4` absent, regardless of whether
the item was later equipped/applied, passively carried, or Sterling-created
with no client key hit. The runtime row body also does not expose a Sterling
clear field in these captures. This leaves the shimmer positive unresolved
but removes the strongest remaining selected-reference metadata candidate.

## Addendum: Acquisition History Ring Decode

Decoded the selected-character child with the actual selected key
`0x200000000ef35ec8` and schema handle `0x80801743`. This was a control for
the remaining top-level acquisition/history-looking groups in `eb4b8439`.

Commands:

```sh
python3 tools/decode_bap_schema_bits.py \
  --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --context 753 --context 754 --context 755 \
  --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 \
  --handle 0x80801743 --array-entry-limit 330 | \
  rg "^==|root\\.0\\.3\\.0|root\\.0\\.3\\.1\\[[0-9]+\\]\\.[0-4]|root\\.0\\.4\\.[0-2]|root\\.0\\.4\\.2\\[[0-9]+\\]\\.[0-4]|root\\.0\\.9\\.[0-7]|root\\.0\\.10\\.0|end_bit"

python3 tools/decode_bap_schema_bits.py \
  --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --context 750 --context 751 \
  --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 \
  --handle 0x80801743 --array-entry-limit 330 | \
  rg "^==|root\\.0\\.3\\.0|root\\.0\\.3\\.1\\[[0-9]+\\]\\.[0-4]|root\\.0\\.4\\.[0-2]|root\\.0\\.4\\.2\\[[0-9]+\\]\\.[0-4]|root\\.0\\.9\\.[0-7]|root\\.0\\.10\\.0|end_bit"

python3 tools/decode_bap_schema_bits.py \
  --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --context 737 --context 743 \
  --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 \
  --handle 0x80801743 --array-entry-limit 330 | \
  rg "^==|root\\.0\\.3\\.0|root\\.0\\.3\\.1\\[[0-9]+\\]\\.[0-4]|root\\.0\\.4|root\\.0\\.5|root\\.0\\.7|root\\.0\\.9|root\\.0\\.10|end_bit"
```

Result:

- Equip/apply contexts `737` and `743` carry no `root.0.4`, `root.0.9`, or
  `root.0.10`. They move only `root.0.3.1[*].entry.3` for the affected
  slots and include `root.0.5/root.0.7` summary state.
- `0x0195` claim contexts `750` and `751` do carry the same
  `root.0.4/root.0.9/root.0.10` family even though they create no runtime item
  row. Their `root.0.4.0` values are `15` then `0`, `root.0.4.1` values are
  `63` then `64`, `root.0.4.2` touches ring entries `14` then `15`, and
  `root.0.10.0` values are `41` then `42`.
- Sterling acquisition contexts `753`, `754`, and `755` continue the same
  event stream: `root.0.4.0` is `3/6/9`, `root.0.4.1` is `67/70/73`,
  `root.0.4.2` touches ring entries `0..2`, `3..5`, and `6..8`, and
  `root.0.10.0` is `45/48/51`. The created material rows remain ordinary
  `root.0.3.1` entries: slots `45`, `58`, and `59` with metadata
  `1,103,-`, `1,106,-`, and `1,109,-`.
- The `root.0.9` fields also advance monotonically across claim/acquisition
  contexts, for example `root.0.9.4` moves from `0x6a31e7a1`/`a2` in the
  `0x0195` claim pair to `0x6a31e7ae`/`bf`/`c6` in the Sterling triplet.

Interpretation: `root.0.4`, `root.0.9`, and `root.0.10` are acquisition or
claim history/counter state, not a per-item persistent new/shimmer bit. The
ring behavior explains why they accompany new-item admission packets and still
rules them out as a hover/equip seen-clear field. The open shimmer proof still
needs either a capture with a true hover-only state transition or a live packet
that visibly toggles the UI.

## Addendum: Broad Compact-Kind Scan Negative

Re-ran the corpus scanner with compact-kind payload matching enabled over the
whole item-kind range so the Sterling-focused result is not overfit to the
`0x954b/0x954f` rows.

Commands:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --kind-min 0x8000 --kind-max 0x95ff \
  --scan-kind-payloads \
  --suspicious-only \
  --token-summary

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-min 0x8000 --kind-max 0x95ff \
  --scan-kind-payloads
```

Corpus result:

```text
TOTAL created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7]
```

The primary capture prints all 22 created selected-item rows. The key-bearing
hits are still only the known `0x0193 <runtime-key> 00` equip/apply shape.
Compact-kind-only hits are noisy:

- Sterling rows have only selected-account incident hits immediately after
  acquisition: `0x954f` at `17:17:50.459` and `0x954b` at
  `17:18:07.910`/`17:18:15.387`.
- Created-then-equipped controls also have acquisition-adjacent kind-only
  selected-account incidents before their later `0x0193` requests, for
  example `0x8164` at `17:15:53.975` and `0x8145` at `17:15:58.179`.
- Other common item kinds appear in broad world/vendor traffic, sometimes many
  times and long after creation, without the runtime item key.

Interpretation: kind-only client payloads are useful for finding reports that
mention the same compact kind, but they are not per-instance seen-clear proof.
They do not carry item runtime keys, duplicate same-kind rows collide, and the
same pattern appears around ordinary acquisitions before any equip/apply
action. The best current packet model remains acquisition bundle plus optional
`0x0193` equip/apply; the persistent inventory shimmer/new bit remains
unidentified.

## Addendum: Expanded Current-ELF Reward Action Table And `0x0196`

Updated `tools/analyze_item_action_dispatch.py` to cover the full current
boot-ELF `cui::c_item_progression_reward_item_container` action table instead
of only cases `5..7`.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
python3 tools/find_inventory_seen_candidates.py captures/ps3/traffic \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709 \
  --suspicious-only
```

The clean installed boot ELF still matches SHA-256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
The expanded table maps action codes:

```text
0 -> 0x0385
1 -> 0x0387
2 -> 0x0389
3/4 -> 0x0192
5 -> 0x0193
6 -> 0x0194
7 -> 0x0195
8/9/11/12 -> 0x0196
10 -> 0x0388
13/14 -> 0x0709
```

Corpus token summary:

```text
TOTAL created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7] 0x0196=6[len=17:6] 0x0389=0[len=-] 0x0709=0[len=-]
```

The six `0x0196` packets all come from `20260616-161919`:

```text
16:28:41.362 ctx=125 payload=0196b000000cead2057b4c5ac000000100
16:36:47.211 ctx=254 payload=0196b000000cead8cfe2cc5b4000000100
16:43:32.113 ctx=514 payload=0196b000000cead8c32f4c5bc000000100
17:05:11.201 ctx=874 payload=0196b000000ceacdd9d14c5c4000000100
17:15:57.979 ctx=1123 payload=0196b000000cead55657cc5cc000000100
17:17:15.991 ctx=1145 payload=0196b000000cead8c921cc5d4000000100
```

Each response is a compact `00c8 0196` acknowledgement plus a p4
`0xeb4b8439/0x200000000ef35ec8` selected-character summary row. The first
response summary has body length `224`; the other five have body length `207`.
None includes a `0x0eb6ac38` runtime item row, and
`summarize_selected_refs.py --raw-scan-runtime-keys` finds no selected-reference
runtime-key hits in those response contexts.

Interpretation: `0x0196` is a real observed neighbor in the reward/progression
item-container table, but the primary-capture timestamps put it after quest
tracking/reward/accept moments and its server response is selected-summary
only. It is not a persistent per-item hover/new/shimmer clear in current
evidence. The open inventory proof remains unchanged: find the persistent
new/shimmer field or get a live UI-visible toggle.

## Addendum: Selected-Summary Key Table Windows

Rechecked the remaining 388-byte selected-summary possibility by extracting
bytes around the created item runtime keys. This was the last plausible
server-visible place where `0x0193` could have carried a per-key seen flag
without changing the `root.0.3.1` selected-reference entry or the
`0x0eb6ac38` runtime item row.

Focused lifecycle command:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --kind-max 0x95ff \
  --start 17:15:30 --end 17:18:20 \
  --only-created-with-selected-entry \
  --summary \
  --scan-client-key-payloads \
  --scan-selected-key-payloads
```

The window still reduces to five item-looking creations:

```text
17:15:53.769 0x60000019d5b19e20 kind=0x8164 slot=85 create_meta=1,96,- later_meta=1,5,0 action=0x0193
17:15:57.905 0x60000019d5aac2d8 kind=0x8145 slot=44 create_meta=1,98,- later_meta=1,1,0 action=0x0193
17:17:50.153 0x60000019d5b180f4 kind=0x954f slot=45 create_meta=1,103,- later_meta=1,103,0 action=-
17:18:07.501 0x60000019d5a3ede0 kind=0x954b slot=58 create_meta=1,106,- later_meta=1,106,0 action=-
17:18:14.978 0x60000019d5b18807 kind=0x954b slot=59 create_meta=1,109,- later_meta=1,109,0 action=-
```

Verbose checks for the two controls:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --key 0x60000019d5aac2d8 \
  --scan-client-key-payloads \
  --scan-selected-key-payloads

python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --key 0x60000019d5b19e20 \
  --scan-client-key-payloads \
  --scan-selected-key-payloads
```

Results:

```text
0x60000019d5aac2d8:
  0x0193 17:16:05.619 ctx=1126 p0_len=60 selected_ctx=737 touched=slot43:-,98,- slot44:-,1,-
  selected_child_key_hits at ctx=737/739/741/743 offset=0xd9 in 388-byte selected summaries

0x60000019d5b19e20:
  0x0193 17:16:17.014 ctx=1130 p0_len=42 selected_ctx=743 touched=slot84:-,96,- slot85:-,5,-
  selected_child_key_hit at ctx=743 offset=0xf9 in the same 388-byte selected summary
```

Raw byte windows around the key hits show a contiguous key table:

```text
ctx=737 key=0x60000019d5aac2d8 off=0xd9
  ...000000000000000160000019d42416a960000019d5aac2d860000019d5b19eee60000019d5a3ea3b
ctx=743 key=0x60000019d5b19e20 off=0xf9
  ...60000019d5a3ea3b60000019d5b179f960000019d5b19e2060000019d5aa9eee60000019d5b17c05
```

The later full selected-character snapshot in
`20260616-172247` context `2` carries the same kind of key table:

```text
0x60000019d5aac2d8 off=0x1cf6
  ...cd4960000019d42416a960000019d5aac2d860000019d5aa9d5060000019d5a3ea3b60000019d5b179f9
0x60000019d5b19e20 off=0x1d16
  ...60000019d5aa9d5060000019d5a3ea3b60000019d5b179f960000019d5b19e2060000019d5aa9eee...
```

The three Sterling-created keys have no byte-aligned hits in that later full
selected-child payload. Combined with the earlier live material-hover negative
and the corpus `0x0194=0` result, this makes the current inventory conclusion
stricter:

- no `0x0eb6ac38` runtime-body field differs for the Sterling new material;
- `root.0.3.1` `entry.2` and optional `entry.4` are not visible
  server-controlled shimmer toggles in live probes;
- `0x0193` is equipment/container state, reflected by a selected-summary key
  table and metadata movement, not a persistent per-item seen clear;
- no durable capture has a repeated or non-`0x0193` key-bearing seen-clear
  request, and no durable capture sends the static neighbor `0x0194`;
- hovering the newly inserted material stack produced no key-bearing BAP
  action and no changed generated refresh body.

Therefore the server-side persistent inventory shimmer/seen field remains
unidentified. The only server-driven control proven so far is acquisition/new
item admission (`Materials 4/20 -> 5/20` with the `YELLOW CHROMA` stack), not a
visible seen/unseen toggle.

## Addendum: Acquisition-Adjacent Kind Incidents Reproduced

Re-ran the focused primary-capture inventory window with selected-account
kind-only incident scanning enabled:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --kind-max 0x95ff \
  --start 17:15:30 --end 17:18:20 \
  --only-created-with-selected-entry \
  --summary \
  --scan-client-key-payloads \
  --scan-client-kind-incidents \
  --client-kind-window-seconds 2.0
```

The five item-looking creations still reduce to the two equip/apply controls
and three Sterling rows:

```text
17:15:53.769 0x60000019d5b19e20 kind=0x8164 slot=85 meta 1,96,- -> 1,5,0   key hit 0x0193 at 17:16:17.014
17:15:57.905 0x60000019d5aac2d8 kind=0x8145 slot=44 meta 1,98,- -> 1,1,0   key hit 0x0193 at 17:16:05.619
17:17:50.153 0x60000019d5b180f4 kind=0x954f slot=45 meta 1,103,- -> 1,103,0 no key hit
17:18:07.501 0x60000019d5a3ede0 kind=0x954b slot=58 meta 1,106,- -> 1,106,0 no key hit
17:18:14.978 0x60000019d5b18807 kind=0x954b slot=59 meta 1,109,- -> 1,109,0 no key hit
```

Every row has an acquisition-adjacent selected-account kind `0x12` incident
within the two-second window:

```text
0x8164 at +0.206s, body offset 0xcc, body len 217
0x8145 at +0.274s, body offset 0xcc, body len 217
0x954f at +0.306s, body offset 0xcf, body len 220
0x954b at +0.409s, body offset 0xcf, body len 220
0x954b at +0.409s, body offset 0xcf, body len 220
```

This keeps the compact-kind-only incident hits classified as acquisition/report
traffic rather than per-item persistent seen state. The controls and Sterling
rows share the incident pattern, but only the controls later send the
key-bearing `0x0193` equip/apply requests.

The root-level durable-corpus scanner with kind-payload scanning still reports
no suspicious key-bearing seen-clear candidates:

```sh
python3 tools/find_inventory_seen_candidates.py captures/ps3/traffic \
  --kind-max 0x95ff \
  --suspicious-only \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 --summary-token 0x0194 \
  --summary-token 0x0195 --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709 \
  --scan-kind-payloads \
  --kind-hit-window 2.0
```

Corpus total:

```text
TOTAL created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7] 0x0196=6[len=17:6] 0x0389=0[len=-] 0x0709=0[len=-]
```

Current interpretation is unchanged but more tightly bounded: compact-kind
incidents are acquisition reports, key-bearing requests are only the known
`0x0193` equip/apply shape, and no durable capture currently exposes a
server-visible hover/seen-clear packet.

## Addendum: Selected-Reference Slot Timeline Mode

Added `--timeline` and `--timeline-neighbor-slots` to
`tools/analyze_inventory_lifecycle.py` so selected-character reference
appearances can be checked chronologically, including metadata-only slot
updates that do not repeat the runtime key.

Focused command:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --key 0x60000019d5b180f4 \
  --key 0x60000019d5a3ede0 \
  --key 0x60000019d5b18807 \
  --key 0x60000019d5aac2d8 \
  --key 0x60000019d5b19e20 \
  --scan-client-key-payloads \
  --scan-client-kind-incidents \
  --client-kind-window-seconds 120 \
  --timeline --timeline-neighbor-slots 1
```

The two equipped controls show the `0x0193` selected-response slot movement
without repeating the runtime key:

```text
0x60000019d5aac2d8:
  create ctx=733 slot=44 key=0x60000019d5aac2d8 meta=1,98,-
  0x0193 response ctx=737 slot=43 key=- meta=-,98,-
  0x0193 response ctx=737 slot=44 key=- meta=-,1,-
  later full snapshot slot=44 meta=1,1,0

0x60000019d5b19e20:
  create ctx=731 slot=85 key=0x60000019d5b19e20 meta=1,96,-
  0x0193 response ctx=743 slot=84 key=- meta=-,96,-
  0x0193 response ctx=743 slot=85 key=- meta=-,5,-
  later full snapshot slot=85 meta=1,5,0
```

The three Sterling-created rows have no post-create selected-reference
timeline entry in the primary capture:

```text
0x60000019d5b180f4 create ctx=753 slot=45 meta=1,103,- later_full=1,103,0
0x60000019d5a3ede0 create ctx=754 slot=58 meta=1,106,- later_full=1,106,0
0x60000019d5b18807 create ctx=755 slot=59 meta=1,109,- later_full=1,109,0
```

This makes the `meta2=0` later-full-snapshot pattern weaker as a seen-clear
candidate: it appears after equip/apply, but it also appears for passive
Sterling rows that have no captured key-bearing request and no selected slot
update after creation. The visible shimmer field remains unidentified.

## Addendum: Kind-Payload Offset Clarification

Updated `tools/find_inventory_seen_candidates.py --scan-kind-payloads` so
kind-only client hits report both the full BAP payload offset and, for
selected-account `0x08`/`0x09` envelopes, the selected-account kind/body
offset. This makes its output line up with
`tools/analyze_inventory_lifecycle.py --scan-client-kind-incidents`.

Commands:

```sh
python3 -m py_compile tools/find_inventory_seen_candidates.py

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-max 0x95ff \
  --scan-kind-payloads \
  --kind-hit-window 3
```

Focused result:

```text
17:15:53.769 control 0x8164 -> 17:15:53.975 sa_kind=0x12 body_off=0xcc
17:15:57.905 control 0x8145 -> 17:15:58.179 sa_kind=0x12 body_off=0xcc
17:17:50.153 Sterling 0x954f -> 17:17:50.459 sa_kind=0x12 body_off=0xcf
17:18:07.501 Sterling 0x954b -> 17:18:07.910 sa_kind=0x12 body_off=0xcf
17:18:14.978 Sterling 0x954b -> 17:18:15.387 sa_kind=0x12 body_off=0xcf
```

Interpretation is unchanged: the kind-only matches are selected-account
incident/report echoes immediately after acquisition-like item creation. They
do not carry runtime item keys, and the durable corpus still has zero
suspicious key-bearing seen-clear candidates.

## Addendum: Meta3 Inventory-Tab Visual Crop Check

Rechecked the accepted `inventory-acquisition-meta3-diagnostic` run with the
Materials inventory tab already visible:

- `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/after-acquisition-before-meta3-clear.png`
- `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/after-meta3-clear.png`
- `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/after-meta3-clear-late.png`

The candidate server-side follow-up was the selected-only
`meta=1,109,- -> 1,109,0` update for slot `59` /
`0x60000019d5b18807` after the accepted acquisition packet inserted the fifth
Materials tile.

Using `tools/rpcs3ctl.py`'s built-in PNG decoder, I compared the tile crops from
the pre-clear frame to the immediate and late post-clear frames. Tile boxes were
the five Materials cells across `x=270..610`, `y=245..314`.

```text
tile1 after mean_abs=29.984 nonzero=3095/4692 max_channel=161
tile1 late  mean_abs=29.115 nonzero=2978/4692 max_channel=161
tile2 after mean_abs=32.377 nonzero=3095/4692 max_channel=159
tile2 late  mean_abs=31.508 nonzero=2978/4692 max_channel=159
tile3 after mean_abs=25.470 nonzero=3095/4692 max_channel=159
tile3 late  mean_abs=24.602 nonzero=2978/4692 max_channel=159
tile4 after mean_abs=31.467 nonzero=3095/4692 max_channel=159
tile4 late  mean_abs=30.598 nonzero=2978/4692 max_channel=159
tile5 after mean_abs=25.121 nonzero=3071/4692 max_channel=159
tile5 late  mean_abs=24.505 nonzero=2861/4692 max_channel=159
```

The inserted fifth tile changes no more than the existing tiles. The visible
difference is therefore consistent with row-wide animation/cursor-light phase,
not a fifth-tile-only shimmer clear caused by the selected-reference meta3
follow-up. This is additional negative evidence for `entry.4`/the optional
third selected-reference metadata field as a server-controlled persistent
new/shimmer bit.

I also re-ran the focused packet scanner:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --kind-max 0x95ff \
  --start 17:15:30 --end 17:18:20 \
  --only-created-with-selected-entry \
  --summary \
  --scan-client-key-payloads \
  --scan-client-kind-incidents \
  --client-kind-window-seconds 2.0

python3 tools/find_inventory_seen_candidates.py captures/ps3/traffic \
  --kind-max 0x95ff \
  --suspicious-only \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 --summary-token 0x0194 \
  --summary-token 0x0195 --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709 \
  --scan-kind-payloads \
  --kind-hit-window 2.0
```

The focused scan still reduces to the two `0x0193` equip/apply controls and
three Sterling acquisition rows. Corpus total is unchanged:

```text
TOTAL created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7] 0x0196=6[len=17:6] 0x0389=0[len=-] 0x0709=0[len=-]
```

## Addendum: Current ELF String And Dispatch Recheck

Rechecked the current default RPCS3 boot ELF without running the emulator:

```sh
strings -a "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" |
  rg -i "seen|unseen|shimmer|new item|new_item|newitem|hover|inspect|viewed|viewed_item|item.*seen|seen.*item|reward_item|progression_reward|loot_pickup|investment_item"

python3 tools/analyze_item_action_dispatch.py
```

The string probe found no direct `seen`/`unseen`/`shimmer`/`new item`/
`hover`/`viewed` item-state names. The only relevant current-ELF component
names in that probe were:

```text
investment_item_definition_loader
c_cui_loot_pickup_item_server_message_component
cui::c_currency_reward_item_container
cui::c_investment_item_lock_event_handler
cui::c_investment_item_widget
cui::c_item_progression_reward_item_container
cui::c_loot_reward_item_container
cui::c_progression_reward_item_container
cui::c_quest_step_reward_item_container
cui::c_record_completion_reward_item_container
cui::c_reward_item_container
```

The dispatch analyzer still verifies the installed ELF as clean:

```text
sha256: 81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c
ok: sha256 matches current default RPCS3 boot ELF
```

It also reproduces the important negative around the remaining static lead:

```text
case 6 callsite 0x007e1698 branches to wrapper 0x00471ed4 token 0x0194
meaning: unobserved adjacent item-key action
wrapper_callers_outside_action_table:
  token 0x0193: 0x007755d4
  token 0x0194: <none>
```

Interpretation is unchanged but tighter: `0x0194` remains a real generated
item-key action under `cui::c_item_progression_reward_item_container`, but the
current ELF has no matching direct "seen/shimmer/new/hover/viewed" string and
no direct `0x0194` caller outside the progression/reward action table. Treat
the static/string path as a negative for an ordinary hover/inspect seen-clear
mechanism, not as the persistent inventory shimmer bit.

## Addendum: Primary LOG Bounds Sterling Seen-Clear Evidence

Rechecked the human run log against the focused Sterling packet window. The
only relevant LOG lines after the Xander/Zavala work are:

```text
17:17:50 use "sterling treasure" mystery bag to get item
17:18:54 launch to moon for mission "the dark beyond"
```

The LOG does not record a post-Sterling hover, inspect, or equip step for the
three newly created Sterling rows. A tight packet scan over that interval:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-max 0x95ff \
  --start 17:17:50 --end 17:18:54 \
  --summary \
  --scan-client-key-payloads \
  --scan-client-kind-incidents \
  --client-kind-window-seconds 65
```

reduces to the three Sterling creations:

```text
17:17:50.153 key=0x60000019d5b180f4 kind=0x954f slot=45 meta=1,103,- actions=0 client_key_hits=-
17:18:07.501 key=0x60000019d5a3ede0 kind=0x954b slot=58 meta=1,106,- actions=0 client_key_hits=-
17:18:14.978 key=0x60000019d5b18807 kind=0x954b slot=59 meta=1,109,- actions=0 client_key_hits=-
```

The only client-side correlations are compact-kind-only selected-account
`0x12` incidents at body offset `0xcf`; no client-to-server payload carries
any of the three Sterling runtime keys, and no `0x0193` equip/apply request
occurs after the Sterling bag. This means the primary Sterling window should
be used as acquisition-report evidence, not as proof that a hover/equip
seen-clear packet is absent after a known hover/equip action. The separate live
`inventory-acquisition-hover-new-material-20260619` probe remains the cleaner
negative for hover over a newly inserted Materials stack.

## Addendum: Server-Log Summary For Fresh Hover Negative

Extended `tools/summarize_server_bap.py` with:

- `--key <u64>` to scan client plaintext for a runtime key in both byte orders;
- `--generated-summary` to group generated-completion client requests by token
  and payload length;
- `--generated-body-summary <token>` to print per-request generated payload
  hashes and successive byte diffs;
- `--needle-hex` and `--needle-ascii` to search those generated payload bodies
  for item keys, compact kinds, names, or other probes;
- `--summary-only` to suppress the full timeline.

This makes live RPCS3 runs without a decrypted BAP sidecar easier to cite. The
fresh material hover run has no `decrypted_bap.jsonl`, so the authoritative
packet evidence is the server log plus screenshots.

Verification:

```sh
python3 -m py_compile tools/summarize_server_bap.py

python3 tools/summarize_server_bap.py \
  .d1/runlogs/inventory-acquisition-hover-new-material-20260619/d1-server.log \
  --key 0x60000019d5b18807 \
  --generated-summary --summary-only

python3 tools/summarize_server_bap.py \
  .d1/runlogs/inventory-acquisition-hover-new-material-20260619/d1-server.log \
  --generated-body-summary 0x02be \
  --needle-hex 60000019d5b18807 \
  --needle-hex 954b \
  --needle-ascii "YELLOW CHROMA" \
  --summary-only
```

Result:

```text
127.0.0.1:52887 generated-completion-summary
  token=0x02be len=2403 count=8 key_hits=0 contexts=16,22,36,46,56,68,78,89
  token=0x0068 len=3 count=1 key_hits=0 contexts=25
  token=0x00cd len=3 count=1 key_hits=0 contexts=17
  token=0x00ce len=11 count=1 key_hits=0 contexts=5
  token=0x01f7 len=47 count=1 key_hits=0 contexts=4
  token=0x01f8 len=11 count=1 key_hits=0 contexts=15
```

Timeline check:

```sh
python3 tools/summarize_server_bap.py \
  .d1/runlogs/inventory-acquisition-hover-new-material-20260619/d1-server.log \
  --key 0x60000019d5b18807 \
  --ids 0x0a --limit 20
```

The filtered timeline lists every client `0x0a` generated request from setup
through hover and disconnect, with no `keyhit=` annotations. This does not
identify the persistent shimmer bit, but it makes the hover negative
reproducible: after server-driven insertion of the `YELLOW CHROMA` stack and a
deterministic hover over it, the client emitted only normal generated refreshes
and no key-bearing seen-clear request.

The generated-body summary also makes the prior manual byte comparison
reproducible:

```text
ctx=36 -> ctx=46: diff_prev=2 at +0x0429:03->0b and +0x042a:c0->c2
ctx=46 -> ctx=56 -> ctx=68 -> ctx=78: byte-identical
ctx=78 -> ctx=89: diff_prev=1 at +0x0429:0b->09
needle hex:60000019d5b18807 hits=0
needle hex:954b hits=0
needle ascii:YELLOW CHROMA hits=0
```

Interpretation: the post-acquisition and post-hover `0x02be` requests carry a
tiny generic refresh change, not an item-keyed seen-clear or item-identity
payload. Hover over the inserted material remains a useful negative, but it
does not identify the persistent shimmer field.

## Addendum: Current-ELF UI State Table Decode

Extended `tools/analyze_item_action_dispatch.py` so the nearby
`cui::c_investment_item_widget` and
`c_cui_loot_pickup_item_server_message_component` tables decode beyond raw
entry addresses. This makes the previous UI-table negative reproducible from
the current boot ELF.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
```

The run still verifies the default RPCS3 boot ELF hash
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
maps item action code `6` to the unobserved `0x0194` wrapper, and reports no
direct `0x0194` callers outside the progression/reward action table.

New decoded UI-table output:

```text
nearby_ui_state_decodes:
  investment_item_widget_state_table:
    case  0 -> 0x007d6fc8 state_byte=0x02 via stb r5,0(r3)
    case  1 -> 0x007d6fd0 state_byte=0x00 via stb r5,0(r3)
    case  2 -> 0x007d6fd8 state_byte=0x02 via stb r5,0(r3)
    case  3 -> 0x007d6fe0 state_byte=0x01 via stb r5,0(r3)
    case  4 -> 0x007d6fd0 state_byte=0x00 via stb r5,0(r3)
    case  5 -> 0x007d6fe8 state_byte=0x03 via stb r5,0(r3)
  loot_pickup_state_table:
    case  0 -> 0x00776034 state_byte=0x00 via stb r6,1(r31)
    case  1 -> 0x00776040 state_byte=0x01 via stb r6,1(r31)
    case  2 -> 0x0077604c state_byte=0x02 via stb r6,1(r31)
    case  3 -> 0x00776058 state_byte=0x03 via stb r6,1(r31)
    case  4 -> 0x00776064 state_byte=0x04 via stb r6,1(r31)
  loot_pickup_display_table:
    case  0 -> 0x00776094 display_byte=0x00 via stb r3,0(r31)
    case  1 -> 0x007760a0 display_byte=0x01 via stb r3,0(r31)
    case  2 -> 0x007760a0 display_byte=0x01 via stb r3,0(r31)
    case  3 -> 0x007760ac display_byte=0x02 via stb r3,0(r31)
    case  4 -> 0x007760ac display_byte=0x02 via stb r3,0(r31)
```

Interpretation: these nearby investment/loot UI tables are local byte
enum/display stores. They are not generated request builders, do not carry a
runtime item key, and do not identify a persistent selected/runtime item-row
shimmer bit. The static packet-emitting lead remains the unobserved
progression/reward `0x0194` action branch; current evidence keeps it negative
for ordinary hover/inspect seen-clear behavior.

## Addendum: Created-Item Request-Token Grouping

Extended `tools/find_inventory_seen_candidates.py` with `--creation-summary`.
The scanner now groups selected item creations by the generated request token
immediately preceding the runtime row, plus later key-bearing hits, compact-kind
incident hits, item kinds, slots, and selected metadata.

Verification:

```sh
python3 -m py_compile tools/find_inventory_seen_candidates.py

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --token-summary --scan-kind-payloads --kind-hit-window 30 \
  --creation-summary --suspicious-only

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --scan-kind-payloads --kind-hit-window 30 \
  --creation-summary --suspicious-only
```

Focused `20260616-161919` result:

```text
created_selected=22 with_later_client_key_hits=10 suspicious=0
create_tok created with_key_hits key_hit_tokens with_kind_hits kinds slots metas suspicious
0x0192 3 0 - 3 0x954b/5451:2,0x954f/5455:1 45:1,58:1,59:1 1,103,-:1,1,106,-:1,1,109,-:1 0
0x0388 3 2 0x0193:2 3 0x8145/325:1,0x8164/356:1,0x8dbe/3518:1 123:1,44:1,85:1 1,96,-:1,1,98,-:1,-,60,-:1 0
```

Corpus-level result:

```text
TOTAL created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: creation_summary
0x0192 3 0 - 3 0x954b/5451:2,0x954f/5455:1 45:1,58:1,59:1 1,103,-:1,1,106,-:1,1,109,-:1 0
```

Interpretation: the three Sterling `0x0192` creations are now cleanly separated
from the equip/apply controls. They have no later key-bearing client payloads,
but they do have compact-kind-only selected-account incident reports. Every
later key-bearing hit in the focused capture and durable corpus remains the
known `0x0193 <runtime-key> 00` shape. This narrows the acquisition-report
profile and keeps the hover/inspect seen-clear and persistent shimmer-bit
deliverables open.

## Addendum: `0x0194` Wrapper Template Check

Extended `tools/analyze_item_action_dispatch.py` with normalized
generated-request wrapper grouping. The helper now normalizes branch
displacements and the token immediate inside each static wrapper body, then
groups wrappers by serializer template and reports a simple stack-shape marker.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709 \
  --suspicious-only
```

New static grouping:

```text
wrapper_template_groups:
  group 1: tokens=0x0192,0x0196 wrappers=0x00471d9c,0x00472140 stack_shapes=other
  group 2: tokens=0x0193,0x0194 wrappers=0x00471c6c,0x00471ed4 stack_shapes=u64_arg_from_r27_r28
  group 3: tokens=0x0195 wrappers=0x00472004 stack_shapes=other
  group 4: tokens=0x0385 wrappers=0x00472f50 stack_shapes=other
  group 5: tokens=0x0387 wrappers=0x00473304 stack_shapes=other
  group 6: tokens=0x0388 wrappers=0x00473088 stack_shapes=other
  group 7: tokens=0x0389 wrappers=0x004731d0 stack_shapes=other
  group 8: tokens=0x0709 wrappers=0x00472bf8 stack_shapes=other
  note: tokens 0x0193 and 0x0194 share the same normalized wrapper template and both stage a u64 argument from r27/r28
```

The corpus token summary still has no `0x0194` requests:

```text
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7] 0x0196=6[len=17:6] 0x0389=0[len=-] 0x0709=0[len=-]
```

Interpretation: the static `0x0194` body shape is now confirmed rather than
inferred. It is the same u64-key serializer shape as observed
`0x0193 <runtime-key> 00`, so the expected request body is
`0x0194 <runtime-key> 00`. That does not make it a hover/inspect seen-clear
path: the wrapper still has no caller outside the
`cui::c_item_progression_reward_item_container` action table, no durable
capture sends it, and the known new-item hover run did not exercise it. This
narrows the remaining inventory proof to a future capture/live UI action that
actually emits `0x0194`, or a different UI/local-state shimmer mechanism.

## Addendum: Runtime-Body Snapshot Equality

Added `tools/compare_inventory_runtime_snapshots.py` to compare created
inventory `0x0eb6ac38` runtime item bodies against a later full snapshot while
also carrying selected-reference metadata and `0x0193` action counts. This
turns the previous spot checks into a reproducible full-table comparison.

Verification:

```sh
python3 -m py_compile tools/compare_inventory_runtime_snapshots.py

python3 tools/compare_inventory_runtime_snapshots.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 --only-created-with-selected-entry --only-targeted

python3 tools/compare_inventory_runtime_snapshots.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 --only-created-with-selected-entry
```

Targeted-only result:

```text
compared=10 targeted=10 untargeted=0 body_diffs=0 later_context=2
```

All surviving created selected-item rows:

```text
compared=28 targeted=10 untargeted=18 body_diffs=0 later_context=2
```

The ten targeted controls are the created rows later touched by
`0x0193 <runtime-key> 00`, including:

```text
0x60000019d5aac2d8 kind=0x8145 create_meta=1,98,- later_meta=1,1,0 body_equal=True
0x60000019d5b179f9 kind=0x8149 create_meta=-,91,- later_meta=1,4,0 body_equal=True
0x60000019d5b19e20 kind=0x8164 create_meta=1,96,- later_meta=1,5,0 body_equal=True
```

The untargeted set includes the Sterling rows:

```text
0x60000019d5b180f4 kind=0x954f create_meta=1,103,- later_meta=1,103,0 body_equal=True
0x60000019d5a3ede0 kind=0x954b create_meta=1,106,- later_meta=1,106,0 body_equal=True
0x60000019d5b18807 kind=0x954b create_meta=1,109,- later_meta=1,109,0 body_equal=True
```

Interpretation: this is now a raw-body equality result, not just a normalized
comparison. Across every created selected item from the primary capture that
survives into the later full snapshot, the `0x0eb6ac38` runtime body is
byte-identical. The known equip/apply controls and passive Sterling acquisition
rows therefore do not move a persistent runtime-row shimmer bit. The remaining
inventory possibilities are selected-reference state not captured by these
metadata fields, an unobserved packet path such as `0x0194`, or a UI-local
shimmer state.

## Addendum: Local Runlog Seen-Clear Sweep

Extended `tools/find_inventory_seen_candidates.py` so directory inputs recurse
over any `decrypted_bap.jsonl` file, not only the tracked
`decrypted/decrypted_bap.jsonl` capture layout. Added `--totals-only` to keep
wide corpus checks readable.

Verification:

```sh
python3 -m py_compile tools/find_inventory_seen_candidates.py

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic --kind-max 0x95ff --suspicious-only \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709 --totals-only

python3 tools/find_inventory_seen_candidates.py \
  .d1/runlogs --kind-max 0x95ff --suspicious-only \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709 --totals-only
```

Durable capture result:

```text
TOTAL files=22 created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7] 0x0196=6[len=17:6] 0x0389=0[len=-] 0x0709=0[len=-]
```

Ignored local runlog result:

```text
TOTAL files=506 created_selected=10 with_later_client_key_hits=0 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=0[len=-] 0x0193=0[len=-] 0x0194=0[len=-] 0x0195=0[len=-] 0x0196=0[len=-] 0x0389=0[len=-] 0x0709=0[len=-]
```

Interpretation: the local live-runlog corpus does not contain a missed
key-bearing hover/seen clear or an exercised `0x0194` path. It adds ten local
created selected item rows to the packet-negative set, all with no later
client key hits. This broadens the negative result but still leaves the
persistent visible shimmer field unidentified.

## Addendum: Durable Corpus Negative Re-run

Re-ran the durable corpus and primary-capture item lifecycle checks:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic --suspicious-only --totals-only --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709

python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 --only-targeted --scan-client-key-payloads

python3 tools/compare_inventory_runtime_snapshots.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 --only-targeted
```

Results:

- Durable captures: `files=22`, `created_selected=24`,
  `with_later_client_key_hits=10`, `suspicious=0`.
- Token summary: `0x0192=3`, `0x0193=17`, `0x0194=0`, `0x0195=7`,
  `0x0196=6`, `0x0389=0`, `0x0709=0`.
- Every key-bearing targeted hit in the primary capture is exactly
  `0x0193 <runtime-key> 00`.
- All 12 targeted created item rows compared against the later full snapshot
  have byte-identical `0x0eb6ac38` runtime bodies.

Interpretation: the packet/runtime evidence remains negative for a simple
server-side seen-clear bit. The shimmer/new-state row/field is still
unidentified and needs either a true hover/inspect-only capture or a live UI
toggle that changes visible shimmer without causing an equip/apply movement.

## Addendum: Focused June 16 Window Re-run With Kind Incidents

Re-ran the focused `17:15:30..17:18:20` item window after restoring the
research branch, including client key scans, selected-account compact-kind
incident scans, selected-summary key scans, and the later full selected
snapshot comparison:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:15:30 --end 17:18:20 \
  --summary --scan-client-key-payloads \
  --scan-client-kind-incidents --client-kind-window-seconds 5 \
  --scan-selected-key-payloads \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 --only-created-with-selected-entry

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --creation-summary --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0388 \
  --summary-token 0x0389 \
  --scan-kind-payloads --kind-hit-window 8

python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic --suspicious-only --totals-only \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0388 \
  --summary-token 0x0389 \
  --scan-kind-payloads --kind-hit-window 8
```

Focused results:

- The window has 11 selected created rows. The two item controls that later
  get user-applied are still the only key-bearing client hits:
  `0x60000019d5aac2d8` at `17:16:05.619` and
  `0x60000019d5b19e20` at `17:16:17.014`, both exactly
  `0x0193 <runtime-key> 00`.
- The three Sterling rows created by `0x0192` at `17:17:50.153`,
  `17:18:07.501`, and `17:18:14.978` have no later client key hits and no
  selected-summary key-table hits in this capture window. Their later full
  snapshot metadata stays `1,103,0`, `1,106,0`, and `1,109,0`.
- Compact-kind-only selected-account kind-`0x12` incidents still follow both
  controls and Sterling rows: the controls use body offset `0xcc`; the
  Sterling rows use body offset `0xcf`. Since only the controls later emit
  `0x0193`, these incidents are acquisition/report correlation, not a
  persistent seen clear.
- The primary capture token summary is now `0x0192=3`, `0x0193=13`,
  `0x0194=0`, `0x0195=2`, `0x0196=6`, `0x0388=10`, and `0x0389=0`.
  Across all durable captures the corresponding totals are `0x0192=3`,
  `0x0193=17`, `0x0194=0`, `0x0195=7`, `0x0196=6`, `0x0388=10`, and
  `0x0389=0`.

Interpretation: this rerun keeps the same boundary. The durable corpus still
has no generated `0x0194` request and no non-`0x0193` key-bearing packet that
could be a hover/inspect seen clear. The selected-account compact-kind
incidents are useful acquisition reports, but they do not carry runtime keys
or isolate a persistent shimmer field. The inventory deliverables remain open
until a visible shimmer toggle or a true hover/inspect-only capture exposes a
server-controllable field.

## Addendum: Local Inventory Visual/Server-Log Rerun

Rechecked the local inventory acquisition and meta3-clear runlogs that were
captured to test visible shimmer behavior:

```text
.d1/runlogs/inventory-acquisition-hover-new-material-20260619/
.d1/runlogs/inventory-acquisition-inventory-tab-20260619/
.d1/runlogs/inventory-acquisition-inventory-tab-trigger20-20260619/
.d1/runlogs/inventory-gear-acquisition-trigger10-20260619/
.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/
```

Screenshot review shows the server-side acquisition push working: the
Materials grid changes from four entries to five entries, and the added
`YELLOW CHROMA` stack is hoverable. The before/after hover screenshots in
`inventory-acquisition-hover-new-material-20260619` do not show a distinct
new/shimmer affordance clearing on hover. The delayed meta3-clear screenshots
in `inventory-meta3-inventory-tab-delay-20260619` likewise show the fifth
Materials tile remaining visually stable after the sparse selected-reference
follow-up; the visible changes match row-wide screen lighting/transition
rather than a fifth-tile-only clear.

The local BAP logs match that visual negative. A focused suspicious/key scan
over the acquisition/no-RSP traces found only one created selected item row and
no later client key hits:

```text
inventory-0194-action-probe-20260618: token counts all 0, created_selected=0
inventory-acquisition-diagnostic-20260618: token counts all 0,
  created_selected=1, with_key_hits=0, suspicious=0
inventory-no-rsp-hover-open-20260618: token counts all 0, created_selected=0
TOTAL files=3 created_selected=1, with_later_client_key_hits=0, suspicious=0
```

Lifecycle analysis of
`.d1/runlogs/inventory-acquisition-diagnostic-20260618/decrypted_bap.jsonl`
found the created row at `17:14:36.415`, context `97`, runtime key
`0x60000019d5b18807`, kind `0x954b/5451`, slot `59`, and metadata
`1,109,-`, with no `0x0193` action, no client key hit, and no selected-account
kind incident. Running `tools/summarize_server_bap.py --generated-summary
--summary-only` against the five server logs above showed only normal
`0x02be` refreshes plus startup/selection tokens
`0x0068/0x00cd/0x00ce/0x01f7/0x01f8`; none generated `0x0193`, `0x0194`, or
a key-bearing seen-clear request.

Interpretation: these local UI and packet controls prove the acquisition
bundle can add a visible inventory stack, but they do not expose a
server-controllable persistent shimmer bit. The inventory deliverables stay
open until a capture shows a true hover/inspect-only clear or a live mutation
produces an unambiguous before/after shimmer UI difference.

## Addendum: Investment Widget Static Presentation Path

Extended `tools/analyze_item_action_dispatch.py` again so the static inventory
UI path is preserved in tooling rather than only in ad hoc disassembly notes.
The script now reports the deeper `cui::c_investment_item_widget`
presentation/update path, helper callers, runtime-initialized UI hash globals,
and key instruction checks.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
```

The installed boot ELF still matches the expected clean hash
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
The new static output pins these anchors:

```text
investment_widget_static_path:
  render_or_update: 0x007d70a8
  state_mapper: 0x007d6fa0
  hash_initializer: 0x007d7000
  helper_callers:
    render_or_update: target=0x007d70a8 callers=<none>
    state_mapper: target=0x007d6fa0 callers=0x007ad298, 0x007baf14, 0x007c3050, 0x007d71c4, 0x007df4c8
    fallback_item_lookup: target=0x004703c4 callers=0x007ad270, 0x007d70f8
    status_helper: target=0x004704e0 callers=0x007ad28c, 0x007baf08, 0x007c3044, 0x007d71b8, 0x007df4bc, 0x00827cc8
    flag_helper: target=0x00470554 callers=0x007a9fec, 0x007ad46c, 0x007c2fb4, 0x007d7118, 0x007df528
    deferred_clear_helper: target=0x0046ff4c callers=0x007d7358
    deferred_clear_tick: target=0x007d7304 callers=<none>
```

The render/update routine calls `0x00470554`, which writes a two-bit stack
flag byte from client-global/UI predicates; tests of that byte select UI
resources through runtime-initialized hashes at `0x01b42d20..0x01b42d34`.
The routine also stages a deferred item-id update by setting widget byte
`+0x72 = 1` and halfword `+0x70 = item_id`; the later tick path
`0x007d7358 -> 0x0046ff4c` consumes that item id.

Interpretation: this narrows a plausible client-local presentation/update path
for visible investment item affordances, but it still does not identify a
server-controlled selected-reference field or `0x0eb6ac38` runtime-row bit.
The inventory new/shimmer deliverables remain open.

## Addendum: Investment Widget Helper Label Correction

Rechecked the apparent contradiction between a radare2 window and
`tools/analyze_item_action_dispatch.py` for the current installed boot ELF:

```sh
python3 tools/analyze_item_action_dispatch.py

python3 tools/elf_ppc_refs.py \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  0x0046ff4c 0x007d7358 0x0046ff4c
```

The analyzer still verifies the clean installed ELF hash
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`, and
the branch scanner reports one direct branch hit:

```text
target 0x0046ff4c
  direct_branch_hits=1
    0x007d7358 bl word=0x4bc98bf5 section=
```

So the `0x007d7358 -> 0x0046ff4c` edge is real in the current EBOOT. The
tooling label was too strong, though: the surrounding `0x0046fdc0..0x00470060`
code is an item/status cache synchronization path keyed by item id, not a
proven persistent hover/seen-clear mutator. I renamed the analyzer output from
`deferred_clear_helper`/`deferred clear/update` to neutral
`deferred_item_status_sync_helper`/`deferred item status/update`. The static
finding remains useful as a client-local investment widget presentation path,
but it still does not solve the server-controlled shimmer/new field.

## Addendum: Investment Widget Helper Internals

Traced the installed clean EBOOT helper windows around the investment-widget
presentation path:

```sh
r2 -q -e scr.color=false -c 'pd 90 @ 0x00470554' -c q \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

r2 -q -e scr.color=false -c 'pd 90 @ 0x004704e0' -c q \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

r2 -q -e scr.color=false -c 'pd 90 @ 0x004703c4' -c q \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

r2 -q -e scr.color=false -c 'pd 100 @ 0x007d7284' -c q \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

python3 tools/analyze_item_action_dispatch.py
```

`tools/analyze_item_action_dispatch.py` now pins the relevant internal words
directly. The new verified checks show:

- `0x004704e0` reads byte `+0x50d0` from an item/status object, calls local
  classifier `0x00491ad0`, and maps classifier ranges to display enum `1` or
  `2`.
- `0x00470554` initializes an output byte and sets bit `0` through a local
  predicate object (`0x332bbc -> 0x131028`). It sets bit `1` only after global
  client/UI gates (`0x2a2a84`, `0x2a8288(4)`) and selector/hash
  `0x01ad5da4` pass through `0x00c5d128`.
- The widget deferred path stores `+0x72 = 1` and `+0x70 = item_id`; the later
  path at `0x007d7304` tests `+0x72`, reloads `+0x70`, calls
  `0x0046ff4c`, then clears `+0x72`.
- `0x00470628`, reached from item status builder call sites
  `0x00481dac` and `0x00481dec`, compares item-definition/status structures
  loaded via the item-definition manager calls around `0x2a2930` and
  `0x2a2fc8`.

Interpretation: this static path now looks even more client-local. It explains
how the item widget chooses local display resources and refreshes an item-id
status cache, but it still does not identify a BAP selected-reference field,
`0x0eb6ac38` row bit, or generated hover/inspect seen-clear packet. The
inventory new/shimmer proof remains open.

## Addendum: Direct `+0x50d0` Status-Byte Write Check

Scanned the clean installed EBOOT for direct instructions using displacement
`0x50d0` and then disassembled the direct write/read sites:

```sh
python3 -c "... scan text words whose low 16 bits are 0x50d0 ..."

r2 -q -e scr.color=false -c 'pd 100 @ 0x00c44680' -c q \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

r2 -q -e scr.color=false -c 'pd 100 @ 0x0047f760' -c q \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

python3 tools/analyze_item_action_dispatch.py
```

The direct-displacement scan found 19 words using `0x50d0`. The only direct
byte store in that set is:

```text
0x00c446fc li r3,5
0x00c44700 stb r3,0x50d0(r26)
```

The nearby code is a local status aggregation path; it increments
`+0x50d4` counters and, when an internal loop has no matching result, stores
status enum `5` to `+0x50d0`. A separate comparison path reads the same byte
and checks enum `4`:

```text
0x0047f7e0 lbz r3,0x50d0(r24)
0x0047f7e8 addic r3,r3,-4
```

`tools/analyze_item_action_dispatch.py` now checks those words alongside the
investment-widget helper words.

Interpretation: this weakens `+0x50d0` as the server-controlled inventory
new/shimmer field. The direct byte store visible in the static slice writes a
local constant status enum, not a value decoded from a BAP item row. Indirect
copies may still move the status object around, but this is not a positive
selected-reference or runtime-row shimmer bit.

## Addendum: Current Corpus Seen-Candidate Refresh

Re-ran the focused seen-candidate scanners against the current durable and
ignored local corpora:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --suspicious-only --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0388 \
  --summary-token 0x0389 --summary-token 0x0709 \
  --totals-only

python3 tools/find_inventory_seen_candidates.py \
  .d1/runlogs --kind-max 0x95ff \
  --suspicious-only --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0388 \
  --summary-token 0x0389 --summary-token 0x0709 \
  --totals-only
```

Durable result:

```text
TOTAL files=22 created_selected=24 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7] 0x0196=6[len=17:6] 0x0388=10[len=12:10] 0x0389=0[len=-] 0x0709=0[len=-]
```

Ignored local result:

```text
TOTAL files=507 created_selected=10 with_later_client_key_hits=0 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=0[len=-] 0x0193=0[len=-] 0x0194=0[len=-] 0x0195=0[len=-] 0x0196=0[len=-] 0x0388=0[len=-] 0x0389=0[len=-] 0x0709=0[len=-]
```

Interpretation: the current local corpus count is now 507 decrypted JSONLs,
but the item-seen result did not change. There is still no suspicious
key-bearing hover/inspect clear, no observed `0x0194`, `0x0389`, or `0x0709`
item-family request, and no server-controlled shimmer field.

## Addendum: `+0x50d0` Status-Byte Provenance In Tooling

Extended `tools/analyze_item_action_dispatch.py` so the `+0x50d0` status-byte
negative is reproducible without re-running ad hoc disassembly. The analyzer
now reports `investment_status_byte_static_path` in addition to the widget
presentation path:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
```

The installed default RPCS3 boot ELF still matches:

```text
sha256: 81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c
ok: sha256 matches current default RPCS3 boot ELF
```

The new static report separates the broad low-16-bit scan from true memory
uses:

```text
investment_status_byte_static_path:
  membership_helper: 0x00c44060
  event_builder: 0x00c440f8
  status_aggregation: 0x00c44204
  status_enum_table: 0x013c27b0
  direct_callers:
    membership_helper: target=0x00c44060 callers=0x0047f878, 0x007baee0, 0x007df498, 0x00c3df1c, 0x00c3e8c8, 0x00c3ef1c, 0x00c3f03c, 0x00c3f2d0
    event_builder: target=0x00c440f8 callers=0x00c3e9a4, 0x00c3eff8, 0x00c3f33c
    status_aggregation: target=0x00c44204 callers=<none>
  direct_low16_0x50d0_scan: total=19 memory_uses=12
    memory_by_mnemonic: lbz=5 lwz=3 stb=1 stw=3
    byte_stores:
      0x00c44700 stb r3,+0x50d0(r26) word=0x987a50d0
```

Pinned instruction checks confirm the store at `0x00c44700` writes constant
enum `5` inside local status aggregation. The same routine increments local
`+0x50cc/+0x50d4` counters, reloads `+0x50d0`, copies the enum to an event
byte at `+0x10`, maps it through table `0x013c27b0`, stores the mapped display
enum in the event body, and emits the event through `0x00c4fdc4`.

Interpretation: this further weakens `+0x50d0` as a server-controlled
inventory new/shimmer bit. It behaves like a local item/status-object enum and
event/cache presentation path in current static evidence. The positive
shimmer proof still needs either a true newly acquired hover/inspect capture or
a live mutation that visibly changes one known item's new affordance.

## Addendum: Flag-Helper Caller Context Provenance

Extended `tools/analyze_item_action_dispatch.py` again so the caller context
for the two-bit investment-widget flag helper is reproducible from the clean
installed boot ELF.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
```

The analyzer confirms the same clean boot hash:

```text
sha256: 81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c
ok: sha256 matches current default RPCS3 boot ELF
```

The new `investment_flag_helper_caller_contexts` section verifies that the
only direct callers of `0x00470554` are:

```text
0x007a9fec, 0x007ad46c, 0x007c2fb4, 0x007d7118, 0x007df528
```

Pinned checks classify those contexts as:

- `0x007a9fec`: stores projected helper bits into local object bytes
  `+0x8b` and `+0x8c` and invalidates local UI/object state.
- `0x007ad46c`: uses the helper output while allocating/building local render
  objects.
- `0x007c2fb4`: selects local display resources from helper bits or falls back
  through the local status helper and state mapper.
- `0x007d7118`: main `cui::c_investment_item_widget` render/update path,
  choosing local affordance display globals or the local status enum.
- `0x007df528`: projects helper success/bit state into local object halfword
  flags at `+0x5c`.

Interpretation: this keeps the two-bit flag-helper path on the client-local
presentation/object-state side. It explains visible affordance selection, but
does not expose a generated hover/inspect request, a BAP selected-reference
field, or a persistent `0x0eb6ac38` runtime-item shimmer bit. The inventory
new/shimmer deliverable remains open.

## Addendum: Parameterized Acquisition Selected-Reference Probe Surface

Added a narrow parameterized live probe for the remaining
selected-reference-metadata hypotheses without restoring broad replay mutation
hooks.

New mode:

```sh
-bap-push-mode 'inventory-acquisition-selected-diagnostic?meta=1,109,0'
```

Behavior:

- Emits the same captured Sterling acquisition bundle used by
  `inventory-acquisition-diagnostic` for item
  `0x60000019d5b18807`, kind `0x954b`, selected slot `59`.
- Emits a second selected-character-only `0x7b` resource-list at the next live
  p4 sequence, preserving the sparse context-`755` selected-reference cluster
  while setting slot `59` to the requested three-field `meta=` tuple.
- Accepts `-`/`nil`/`none` for absent metadata fields and
  `acquisition=false` for follow-up-only packet construction checks.

Useful next live variants:

```sh
-bap-push-mode 'inventory-acquisition-selected-diagnostic?meta=-,109,-'
-bap-push-mode 'inventory-acquisition-selected-diagnostic?meta=0,109,-'
-bap-push-mode 'inventory-acquisition-selected-diagnostic?meta=1,-,-'
-bap-push-mode 'inventory-acquisition-selected-diagnostic?meta=1,0,-'
```

Verification:

```sh
go test ./internal/bap
```

The tests parse the emitted selected-reference body and confirm the default
mode is equivalent to the old accepted meta3 probe
`meta=1,109,0`, while the parameterized form can emit a follow-up-only
`meta=-,109,-` packet. This is an enabling probe surface only. The prior
`meta=1,109,- -> 1,109,0` live screenshots remain negative for a visible
fifth-tile-only shimmer clear, and no inventory deliverable checkbox should be
marked until one of these variants produces an isolated before/after UI
difference or a new capture exposes the real hover/inspect clear.

## Addendum: Invalid Live Probe Due SignOn Cert Mismatch

Tried to run the first parameterized live variant in
`.d1/runlogs/inventory-selected-meta0-clear-20260619`:

```sh
-bap-push-mode 'inventory-acquisition-selected-diagnostic?meta=-,109,-'
```

This run is invalid as inventory evidence. RPCS3 reached the Destiny SignOn
attention dialog before character select, and the local server never accepted a
BAP connection. The server log repeatedly showed:

```text
http: TLS handshake error ... remote error: tls: unknown certificate
```

The wrapper used the default `.d1/ps3-capture-ca/ca.pem` capture CA to generate
the run leaf certificate, while the current clean/default RPCS3 boot ELF only
works with the patched local HTTPS/cert pairing documented in
`notes/private-server.md`. No `0x7b` selected-reference push reached the client,
so this does not prove or disprove any `meta=` tuple.

## Addendum: Fixed-Cert RPCS3 Live Diagnostic Runs

- Added `tools/ps3_custom_server_capture.py --server-cert/--server-key` so
  RPCS3 runs can reuse the fixed local SignOn TLS certificate instead of a
  wrapper-generated leaf. This fixed the earlier TLS `unknown certificate`
  blocker for the default installed RPCS3 EBOOT:
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
- Run
  `.d1/runlogs/inventory-selected-meta0-clear-fixedcert-20260619/` reached
  SignOn, content manifest fetch, and BAP. It sent the
  `inventory-acquisition-selected-diagnostic?meta=-,109,-` bundle for
  `0x60000019d5b18807` as two `0x7b` pushes at `12:48:14` and `12:48:34`
  (`sha=535f8881af86025d` and `sha=8a7e242b0faf7f71`). The deterministic
  UI flow reached the inventory tab only after those pushes had already been
  delivered, so the screenshot set is not an isolated before/after proof.
- Delayed retry
  `.d1/runlogs/inventory-selected-meta0-clear-delayed30-20260619/` reached
  SignOn and BAP, then stopped making BAP progress on character select after
  keepalive 15 at `12:55:35`. The screenshots named
  `inventory-before-push.png`, `inventory-after-first-window.png`, and
  `inventory-after-followup.png` all show character select, not inventory.
  Because the configured `post-keepalive-30` trigger never fired, the session
  summary has `push_count=0` and `pushes_sent=""`.

Current interpretation: fixed-cert RPCS3 networking is repaired, and the
selected-reference diagnostic push can be delivered live, but there is still
no server-side proof of a visible new/shimmer toggle. The delayed run is
evidence for the current character-select freeze path, not an inventory
state result.

## Addendum: Strong-Orbit Fixed-Cert `meta=-,109,-` Live Probe

Run:

```sh
.d1/runlogs/inventory-selected-meta0-clear-strongorbit-20260619/
```

Used the fixed local SignOn certificate pair with:

```sh
--server-cert .d1/certs/capture-local/signon-wildcard.crt \
--server-key .d1/certs/capture-local/signon-wildcard.key \
--bap-push-mode 'inventory-acquisition-selected-diagnostic?meta=-,109,-' \
--bap-push-trigger post-keepalive-45 \
--bap-push-delay 35s
```

The deterministic title-to-inventory flow reached character select, selected
the character, waited on a stronger orbit `Set Destination` region, opened the
inventory page, and captured `inventory-before-push.png` before the trigger.
That screenshot shows the Materials inventory at `4/20` with the selector away
from the material tiles. The early `inventory-after-acquisition-window.png`
was also before the trigger and still shows `4/20`.

Server-side timing:

- `13:15:32.527` keepalive `45` fired the trigger and built a two-push plan for
  item `0x60000019d5b18807`.
- `13:15:32.531` sent the accepted acquisition `0x7b` push, payload len `518`,
  live p4 sequence `61`, sha256 prefix `535f8881af86025d`.
- `13:16:07.533` sent the delayed selected-only `0x7b` follow-up with
  `meta=-,109,-`, payload len `290`, live p4 sequence `62`, sha256 prefix
  `8a7e242b0faf7f71`.
- The client stayed connected through later keepalives and disconnected only
  when RPCS3 was stopped. The session summary lists both pushed `0x7b`
  payloads.

UI result:

- `inventory-after-followup-window.png` was taken after the first push but
  before the delayed follow-up. It shows Materials `5/20` and the inserted
  fifth `YELLOW CHROMA` stack with count `3`.
- `inventory-after-second-push-manual.png` was captured after the delayed
  selected-only follow-up. It still shows the same `5/20` fifth-stack
  presentation and no isolated visible clear/change on that tile.

Interpretation: this is a valid isolated live negative for the
`meta=-,109,-` selected-reference follow-up as the visible new/shimmer/seen
toggle. Together with the earlier `meta=1,109,- -> 1,109,0` inventory-tab
negative, the selected-reference optional metadata tuple remains unlikely to
be the UI shimmer clear field. The inventory deliverable stays open until a
variant produces a visible before/after difference or a capture exposes a real
hover/inspect/equip seen-clear request for a newly acquired item.

## Addendum: `+0x50d0` Enum-5 Store Flow Provenance

Extended `tools/analyze_item_action_dispatch.py` again so the status-byte
negative covers the control-flow path into the only direct `+0x50d0` byte
store, not just the store instruction itself.

Verification:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py
python3 tools/analyze_item_action_dispatch.py
```

The analyzer still runs against the clean installed RPCS3 boot ELF:

```text
sha256: 81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c
ok: sha256 matches current default RPCS3 boot ELF
```

New pinned checks include the surrounding local flow:

```text
0x00c44354 lbz r3,+0x50d0(r26)
0x00c44370 skip prior-status notification unless enum was 3
0x00c44414 lwz r3,+0x50d4(r18)
0x00c44420 skip work when progress counter is complete
0x00c445a4 branch to enum-5 fallback after partial progress
0x00c446f4 test local match/progress flag
0x00c446f8 skip enum-5 store when that flag is set
0x00c446fc li r3,5
0x00c44700 stb r3,+0x50d0(r26)
0x00c4470c reload +0x50d0 for event copy
0x00c44778 emit local status/event update via 0x00c4fdc4
```

Interpretation: the `+0x50d0 = 5` write is a local fallback/status path after
progress/search loops fail. It is then copied into a local event payload and
sent through a local event/update helper. This makes `+0x50d0` weaker, not
stronger, as a server-controlled inventory shimmer bit: the static evidence
still does not tie it to BAP decode, selected-reference metadata, or an
`0x0eb6ac38` runtime-item row field. The inventory deliverable remains open.

## Addendum: `0x0193` Action Response Row Audit

Added `tools/analyze_inventory_action_responses.py` to summarize the server
rows returned after generated `0x0193 <runtime-key> 00` item actions. This
checks the remaining possibility that the seen/new clear rides in the p0
`0x30d274d2` response row rather than the p4 selected-reference delta.

Focused June 16 controls:

```sh
python3 tools/analyze_inventory_action_responses.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --key 0x60000019d5aac2d8 \
  --key 0x60000019d5b19e20 \
  --key 0x60000019d5b18807
```

Result:

- Created gear key `0x60000019d5aac2d8` has a later `0x0193` action at
  `17:16:05.619`. The response has p0 `0x30d274d2` len `60`, sha
  `5ee67aec`, no full target key, no target key low32, no compact kind, no
  runtime item children, and p4 selected metadata-only updates
  `slot43:-,98,-` and `slot44:-,1,-`.
- Created gear key `0x60000019d5b19e20` has a later `0x0193` action at
  `17:16:17.014`. The response has p0 `0x30d274d2` len `42`, sha
  `fd0f28b5`, no full target key, no target key low32, no compact kind, no
  runtime item children, and p4 selected metadata-only updates
  `slot84:-,96,-` and `slot85:-,5,-`.
- Sterling material key `0x60000019d5b18807` has no `0x0193` action in this
  capture.

Durable corpus summary:

```sh
python3 tools/analyze_inventory_action_responses.py \
  --traffic-root captures/ps3/traffic \
  --summary-only
```

Result:

```text
TOTAL: action_responses=17 created_targets=10 p0_30d274d2_children=17 p0_with_full_key=9 p0_with_kind=0 responses_with_runtime_children=0
```

Interpretation: observed `0x0193` responses consistently pair a p0
`0x30d274d2` character-state delta with p4 selected-reference movement, not a
runtime item row update. The p0 row is not a good current seen-clear field
candidate because it never carries the compact item kind, never creates or
updates an `0x0eb6ac38` runtime item child, and the two newly created gear
controls do not even carry their full target key in p0. This keeps the
new/shimmer field open.

## Addendum: Widened Runtime-Row Scanner Pass

Updated `tools/analyze_inventory_lifecycle.py` and
`tools/find_inventory_seen_candidates.py` so `--length 0` accepts all
`0x0eb6ac38` runtime payload lengths instead of only the known 155-byte item
row shape. This checks whether the prior seen/shimmer scan missed item-like
rows because of the length filter.

Focused primary command:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --length 0 --kind-min 0x8000 --kind-max 0xffff \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0388 \
  --summary-token 0x0389 --summary-token 0x0709 \
  --creation-summary --suspicious-only
```

Result:

```text
created_selected=38 with_later_client_key_hits=10 suspicious=0
0x0192=3 0x0193=13 0x0194=0 0x0195=2 0x0196=6 0x0388=10 0x0389=0 0x0709=0
```

The widened June 16 set adds quest/progression-like selected rows such as
`0x972c`, `0x9775`, `0x97c2`, `0x9887`, and `0x98xx`, but no new
key-bearing client packet shape. The only later key hits remain the ordinary
`0x0193 <runtime-key> 00` actions.

Durable corpus command:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --length 0 --kind-min 0x8000 --kind-max 0xffff \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0388 \
  --summary-token 0x0389 --summary-token 0x0709 \
  --suspicious-only --totals-only
```

Result:

```text
TOTAL files=22 created_selected=41 with_later_client_key_hits=10 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=3[len=17:3] 0x0193=17[len=11:17] 0x0194=0[len=-] 0x0195=7[len=19:7] 0x0196=6[len=17:6] 0x0388=10[len=12:10] 0x0389=0[len=-] 0x0709=0[len=-]
```

Ignored local runlog command:

```sh
python3 tools/find_inventory_seen_candidates.py \
  /Users/nickgregory/dev/d1/.d1/runlogs \
  --length 0 --kind-min 0x8000 --kind-max 0xffff \
  --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0388 \
  --summary-token 0x0389 --summary-token 0x0709 \
  --suspicious-only --totals-only
```

Result:

```text
TOTAL files=507 created_selected=35 with_later_client_key_hits=0 suspicious=0 printed=0
TOTAL: generated_token_summary 0x0192=0[len=-] 0x0193=0[len=-] 0x0194=0[len=-] 0x0195=0[len=-] 0x0196=0[len=-] 0x0388=0[len=-] 0x0389=0[len=-] 0x0709=0[len=-]
```

Interpretation: the previous inventory packet negative was not an artifact of
the 155-byte item-row length filter. Widening to all runtime payload lengths
finds more selected runtime rows, but no hover/inspect-shaped key-bearing
clear, no observed `0x0194`, and no server-controlled shimmer field. The
inventory deliverables remain open.
