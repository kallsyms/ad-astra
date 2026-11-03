# Quest objective completion and finalization

## September 15 state ownership update

The September 15 state audit replaces captured progression baselines with
persisted character baselines (zero for an uninitialized character). Award/claim
transactions synchronize character level and native completion history. Selected
root.11 is the same 2048-entry array used by Director flags; its values are two
bits, not three. Root.8 emits exactly its declared progression count (37 in the
demo), not the capacity of 127. See [state audit](server-state-audit.md).

September 12 follow-up: generic objective persistence and reprojection are now
implemented. See `notes/quest-progress-persistence.md`. The September 11 trial
below used the older transient probe; finalization/reward observations remain
applicable.

## Live Essential Elements trial, September 11

The Titan's Essential Elements (Arc), raw kind `9738`, was explicitly set to
**9/10 Materials Gathered and 100% Arc Ability Kills** using the bounded
`quest_objective_probe`. A real Mothyards Spinmetal harvest then removed the
node and emitted C12 `[1504,2677]`, frame 2163. For the following **149.88
seconds**, no main resource update followed and the quest remained at 9/10.
This confirms the missing harvest-award handler; it does not establish that
this ordinary Spinmetal would have rolled a rare Zeptocyte Core on retail.

An explicit diagnostic `root.6` update to `[10,500,0,0,0,0,0,0]` followed at
frame 2539. The client immediately:

- Replaced the counter rows in the tooltip with **Completed** and a gold checkmark.
- Removed **Track**; **Details** and **Abandon** remained. There was no claim action.
- Kept Essential Elements in the quest log. Details showed 10/10 and 100%.

During **91.43 seconds** after the final probe, including opening Details and
returning to the world, only periodic generated `02bd/02be` requests appeared.
There was no `0192`, `0196`, `0388`, or other non-poll generated request, and
no further main `7b` resource update. No advancement, removal or reward was
observed. The counter probe is non-persistent; this was not a working loot or
quest-finalization implementation. Essential Elements is one step of A Sword
Reforged, not the end of the entire sword quest.

Evidence: `captures/rpcs3/analysis/20260911-collection/quest-completion-trial.json`
and `quest-finish-*.png`. Input specs:
`tools/input_examples/quests/essential_elements_arc_almost_complete.json` and
`essential_elements_arc_complete.json`, used with `tools/quest_objective_probe.py`.

## Hardware completion comparison

Capture `captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`,
**connection 8**, contains both a completed bounty claim and a final quest
turn-in. Its LOG labels the first event “complete bounty, quest step progress
bounty hunter.” These are selected-account/investment updates, not a sensor
snapshot that awards inventory by itself.

| Event | Client request | Server resource transaction |
| --- | --- | --- |
| Claim completed Eliksni Hunting bounty | frame 10956, `0192`, context 28 | frame 10958: tombstone bounty `60000019d7bca372` (kind `96f3`) and Complete a Bounty `60000019d5b18973` (`972c`); create Talk to Xander 99-40 `60000019d7d7d9d5` (`972d`); replace selected slot 282; update progression and selected state |
| Turn in final Talk to Xander step | frame 11287, `0388`, context 50 | frame 11289: tombstone `60000019d7d7d9d5`; clear slot 282 to kind raw `7fff` (-1), key 0, all metadata 0; no replacement quest; progression and selected-state updates |
| Claim completed Invincible! bounty | frame 25836, `0192`, context 198 | frame 25838: tombstone `60000019d7d7bb09` (`96fe`); progression and selected-state updates |

The corresponding `00c8` completions are frames 10962, 11293 and 25843.
Thus `0192` is not exclusive to reward packages. At the time of the original
quest trial, the local handler granted fixed kind `954b` for every request; no
`0192` was emitted in that trial. The current handler resolves owned completed
bounties and commits a durable claim; only the exact historical keyless
Sterling probe retains the legacy grant. See [bounty reconciliation](bounty-reconciliation.md). The bit-packed runtime key in these
requests begins after the bit-16 presence flag, at bit 17; bytes 2..9 are not
the runtime key. Broader request semantics remain to be mapped.

The final Xander turn-in increments runtime progression row
`60000019d42416a9`, `80801732.root.4.0`, from `[71816,3500,12119]` to
`[72316,4000,12619]`: +500 in each field. The selected-character progression
mirror `root.0.8.1[5]` receives the same values. The item row is Striker subclass XP (kind `82c6`, public hash 2455559914).
The package mapping identified September 14 shows selected slot 5 is instead
`character_level` (hash 1716568313); both advanced together here. It is distinct
from character XP at selected progression slot 3 and quest objective `root.6`.
The full reward policy and accumulation-window meanings remain incomplete. Do not count
three mirrored progression fields as three separate rewards.

Selected child `eb4b8439`, schema `80801743.root.0.11`, also changes a separate
**2048-entry array of presence-gated 2-bit values**, nested handle `80804c21`,
scalar bias 1. The three responses set respectively indices **1480, 18, 1491**
to raw **3** (decoded **2**). This is a completion/claim-state candidate;
its index mapping and enum semantics are not established. The following
`root.0.12` is a 1024-element biased32 array, not part of that 2-bit state.
The corrected decoder consumes all three selected bodies with only 2, 0 and
6 zero padding bits, respectively. Tests cover that full alignment.

## Implementation consequence

A server-owned quest transaction must validate an award or turn-in, persist
objective changes, evaluate the current step, and either replace its runtime
item/reference with the next step or tombstone it and clear the reference on
final completion. Rewards and completed/claimed history need separate durable
state and corresponding projections. Eligible manual claims need an item-aware
`0192` handler; vendor turn-ins need the applicable `0388` handling. Counters
alone are sufficient for the Completed presentation, not for those transactions.
Duplicate harvest/claim events must not repeat awards. The existing story
activity state can produce validated gameplay events, but that does not replace
account/character investment state or its persistence.

## Banshee reward-choice association, October 29

One ordinary Requisition a new Weapon action at Banshee links the local
`QuestVendorBinding.ChoiceHash` value727840013 to the displayed and granted
Marshal-A. The client sends `0388` vendor/event/action/sale25/19/0/249;
it does not send the public ChoiceHash. The exact policy binding chooses the
matching reward, retires step9759 and creates successor975a. Original tooltip,
grant toast, complete publication, success response and committed item/claim
agree. This is an observational policy association, without an isolated
ChoiceHash intervention or coverage of the other choices.

The disposable baseline replaced a same-parent Retrieve Your Ship step with
incomplete Requisition a new Weapon and moved native stage32 from700 to500.
That setup is unearned; the subsequent normal transaction advances it to600.
The separate EPYC attempt ended during character-selection setup and supplies
no vendor result. See the [result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-quest-choicehash-001-result.json)
and [independent root review](../progress_logs/2026-10-26-visual-semantics/equipment/choicehash-root-independent-review002.json).
