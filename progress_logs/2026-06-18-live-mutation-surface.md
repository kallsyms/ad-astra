# 2026-06-18 Live Mutation Surface For Quest/Inventory Follow-Up

## Inputs

- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`
- Selected-reference emitter:
  `internal/bap/selected_refs.go`
- Existing v2 mutation plumbing:
  `v2/internal/bap/resource_mutation.go`
- Existing mutation tests:
  `v2/internal/bap/resource_mutation_test.go`

## Work Performed

- Audited the current server mutation hooks after the selected-reference decode
  pass.
- Compared what the existing env-driven v2 resource mutation system can change
  with what the quest/Black Garden demonstrations require.
- Recorded the precise blocker before wiring any diagnostic flag.

## Evidence

- `internal/bap/selected_refs.go` can emit a schema-shaped selected-character
  `0xeb4b8439/0x200000000ef35ec8.root.0.3` delta with:
  - biased `root.0.3.0` count/high-water value,
  - the fixed 320-slot `root.0.3.1` array,
  - optional compact kind, runtime key, and three metadata fields per slot,
  - absent tail fields `root.0.4..17`.
- Unit tests prove that the emitter matches capture-derived
  `root.0.3.1` slot positions and field encodings for:
  - Xander accept slot `282`, kind `0x972c`, key
    `0x60000019d5b18973`, metadata `1/92`;
  - quest-progression slot `278`, kind `0x98b5`, key
    `0x60000019d5a40af6`, metadata `-/61/-`;
  - Sterling item slot `59`, kind `0x954b`, key
    `0x60000019d5b18807`, metadata `1/109/-`.
- The helper does not reproduce the full captured selected-character bodies:
  real Xander/progression frames also carry later fields such as `root.0.4`
  and route/progression groups. That is why the current helper is only a
  minimal diagnostic delta until live Quest-page validation proves which tail
  fields must accompany a standalone mutation.
- v2 already has env-driven fixture/resource mutation through
  `D1_V2_RESOURCE_MUTATIONS`. Existing operations can replace bodies, copy
  ranges, merge/remove children, add cloned runtime item rows from fixture
  bodies, and mutate known route/progression blocks.
- That v2 system does not yet have a semantic operation for "append selected
  `root.0.3.1` quest reference and matching quest runtime row". The closest
  pieces are raw body/range mutation, `merge-children-from-fixture`, and
  `add-runtime-items-from-fixture`.

## Current Interpretation

The selected-reference half of a live quest push is no longer the hard part.
The remaining Black Garden blocker is data, not bit-packing: we still need the
real Black Garden `0x0eb6ac38` compact kind, runtime row body, selected slot,
and metadata/count values. Without those, wiring a flag would only make it easy
to emit a syntactically valid but semantically ungrounded quest-like row.

The practical next implementation path is:

1. Resolve or capture the Black Garden runtime row.
2. Add a narrow fixture-backed mutation that creates that
   `0x0eb6ac38/<runtime-key>` child and emits the matching selected-reference
   delta.
3. Use `tools/input_examples/select_titan_quests_page.yml` for Quest UI proof.
4. Reuse the same selected-reference/runtime-row path for orbit progression
   notification tests once the active quest row is valid.

## Addendum: Post-Revert Branch Correction

After the exploratory v2 destination/server patch was branched off and reverted
from `main`, the active research branch is based on cleaned `main` plus the
offline RE artifacts. In this branch, `v2/internal/bap/resource_mutation.go`
and `D1_V2_RESOURCE_MUTATIONS` are not present. They remain available only as
historical context on `exploratory/wip-v2-destination-research-20260618`.

Current implementation reality:

- `internal/bap/selected_refs.go` is present and test-backed.
- The broad v2 fixture/range/list mutation system should not be assumed
  available for live proof unless it is reintroduced as a narrow, audited
  change.
- This correction strengthens the earlier blocker: live quest, shimmer, and
  NPC toggles need both grounded row data and a stable injection surface.
