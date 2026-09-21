# Quest order and advertised reward definitions

The client contains programmatic quest ordering and reward metadata. Generic
advancement does not need a hand-written successor for every quest. This is
separate from deciding that an event is eligible, authorizing a vendor turn-in,
and committing the replacement/reward transaction.

## Sources and coverage

`tools/analyze_quest_rules.py` joins the official final D1 manifest to the active
1.24 compact-kind table `80a5f241` and checks supplied `80801806` item rows.
The durable derived catalog is
`captures/ps3/analysis/20260912-quest-rules/catalog.json`; it records source
SHA256 values and per-package-row hashes without storing extracted game rows.

- 96 active questline definitions contain 510 ordered steps. Every step maps
  to an active compact kind.
- 884 active quest/bounty/questline definitions have their advertised reward
  metadata included; 247 have at least one nonzero numeric value.
- 41 distinct extracted item definitions match the manifest's reward values;
  their quest ordering also matches wherever the questline component exists.
- The manifest is a final D1 dataset, while the compact table selects the
  active 1.24 identities. Only the 41 rows were package-cross-checked in this
  pass; do not describe all 884 metadata records as independently validated.

Package extraction must use the correct patch generation: the observed
`80a62xxx` handles resolve against investment package `0131_4`, not latest-only
`0131_5`. The analyzer rejects mismatched public hashes and conflicting extracts.

A subsequent base-campaign pass checked all three parents and all 31 steps
of Nothing Left but the Fall, Against the Hive and Fruit of the Garden. Its
separate embedded catalog also joins concrete vendor offers; see
[story-rewards.md](story-rewards.md). This does not extend package validation
to all 884 records in the earlier research catalog.

## Ordered successors

Public `questlineItemHash` links a step to its parent inventory definition.
The parent's `setItemHashes` lists the steps in order. The extractor requires
all members to link back to that parent; arbitrary inventory sets are not
classified as questlines.

In the extracted package format, root field `+0x1c` is a relative pointer to
component `808019e0`. Its ordered array has element schema `80801a1b`:
`u32 order, u16 compact_kind_index, u16 reserved`. Observed order keys are
100,200,...; kinds are resolved through the active table. This independently
confirms the public order; it is not inferred from consecutive item IDs.

Examples:

- Bounty Hunter (`972b`): Complete a Bounty (`972c`) → Talk to Xander99-40
  (`972d`) → end of this declared chain. Hardware July30 frames10958/11289
  show exactly that replacement followed by a tombstone/no successor.
- A Sword Reforged, Arc branch (`9737`): Essential Elements (`9738`) →
  In Good Temper (`9739`) → Armsday Alloys (`973a`) → Take Up Arms (`973b`) →
  Sealing the Blade (`973c`) → A Blade Reborn (`973d`).

The runtime can select the successor from this catalog after an authorized
completion, replace the runtime item and its selected reference, initialize the
next objectives, and persist history/receipt atomically. Reaching a numeric
threshold does not itself prove that the step should be redeemed immediately:
manual bounty claims and vendor turn-ins remain distinct triggers. The ordered
list also does not prove there are no additional unlock effects, branch grants,
or follow-on questlines outside that list.

Sandbox `POST /Sandbox/quests` with `action: "next_step"` now uses
`investment.QuestChainStepByKind`, covering the three embedded story chains
and ten reward-policy chains. It resolves the declared successor hash through
the active item catalog and checks its parent chain, rather than incrementing
the wire kind. An end-of-chain successor (zero) removes the item/reference,
dispatches a tombstone, and returns `chain_complete: true`; it does not award
rewards or record an authorized gameplay completion. `dry_run` previews that
removal without applying it. Missing successor definitions are rejected without
mutation. The broader 96-chain research catalog is not all embedded at runtime.

## Reward component

Extracted item root field `+0x2c` is a relative pointer to `80801908`. It holds
a count (up to six), followed by six fixed slots of
`u16 compact_kind_index, u16 reserved, u32 value`. Unused slots have kindffff
and value0. Reserved halfwords in the checked rows are zero.

| Definition | Raw kind | Declared values, package and manifest agree |
| --- | --- | --- |
| Invincible! | 96fe | Experience2500, Vanguard Reputation50 |
| Eliksni Hunting | 96f3 | Experience3000, Vanguard Reputation65 |
| Bounty Hunter parent | 972b | Experience2500, Vanguard Reputation50 |
| Complete a Bounty / Talk to Xander | 972c /972d | Experience0 |
| Essential Elements, Arc | 9738 | Experience0, Vanguard0, Crucible0 |
| A Blade Reborn, Arc | 973d | Bolt-Caster0 |
| A Blade Reborn, Solar | 9744 | Raze-Lighter0 |
| A Blade Reborn, Void | 974b | Dark-Drinker0 |

Experience is compact8318/public3006793116; Vanguard Reputation is
831c/public3110575382. These match the two implemented bounty reward policies.
Those amounts are now generated from the packages into the embedded bounty
reward catalog. All261 active bounty reward definitions were subsequently
package-checked. Live claims remain gated by supported history and progression
mappings; see `notes/bounty-reconciliation.md`.

Public `values` reproduces this block; `rewardItemHash` is zero for every one
of the884 cataloged records, so it is not the useful reward selector here.
A zero numeric value must not be silently converted to a quantity of one. The
sword entry identifies an advertised reward item but does not establish its
runtime grant quantity, rolled item state, or eligibility conditions.

The distinction matters in a ground-truth comparison: the final Xander
turn-in (July30 frame11289) advances cumulative selected XP fields from
3500/12119 to4000/12619 (+500), mirrored in subclass progression. Its individual
step declares0XP, and the parent advertises2500XP/50reputation. Applying the
parent's display values unconditionally at each step would therefore not
reproduce that transaction. The exact context-dependent award rule remains
unresolved; the catalog deliberately does not execute it.

## Scope of this change

This pass adds a reusable read-only extractor, derived catalog, package-layout
regression tests and source notes. It does not silently expand live bounty claim
support or turn objective-counter completion into an automatic reward grant.
Existing persistence is reusable for the generic transaction, but live quest
replacement, history-index mapping, vendor authorization and reward execution
still need integration and validation.
