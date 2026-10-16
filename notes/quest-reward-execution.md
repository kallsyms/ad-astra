# Executable researched rewards

This page describes the retained original reward policies. The October14
catalog now supplies generic progression and native NPC actions for the wider
campaign and side scope; see [quest progression](quest-progression-integration.md)
for current acquisition, eligibility, transaction and native publication limits.
The nine bindings below are a preserved reward subset, not the complete current
NPC action inventory.

The 31 reports in `generated/quest-reward-web-evidence.json` now have executable
policies in `v2/internal/investment/reward_policies.json`:

- 15 normal story activity XP bonuses. `ApplyActivityAward` resolves the stored
  instance activity on `mission-complete`, writes both selected XP counters and
  persists an immutable receipt. Dark Within keeps capture-backed 3500 XP;
  other amounts are explicitly historical-guide preservation defaults. Heroic
  variants, level scaling and inferred random equipment pools are excluded.
- Seven one-time quest-step awards of 20 or 25 Legendary Marks. Completing all
  persisted objectives in `ApplyQuestProgress` awards currency and replaces the
  step with its declared successor in the same transaction. The inventory
  currency is hash `2534352370`, capped at 200; the quest display reward token
  `3510203897` is not an inventory balance.
- Nine native vendor turn-ins, listed below. Generated request `0x0388` selects
  a package-bound event/action/sale. Ownership of the current step is required;
  talking to the vendor completes its single talk objective inside the reward
  transaction. Choices, class restrictions and material costs are enforced.

Claims are once per character and step, including after reacquiring a step.
Duplicate requests return the stored result. Reward grants, cost consumption,
quest replacement, completion flags and the receipt commit atomically in both
SQLite and PostgreSQL. Imported completed parent quests cannot mint these
rewards again. Rewards use the existing package-based initial talent state;
this does not reproduce an unknown retail random-roll algorithm. Insufficient
inventory capacity fails atomically; overflow delivery is not added here.

## Native turn-in bindings

All listed actions use action index 0. Sale -1 is a dialog-only acceptance.
These are PS3 native indices, not positions in the public vendor API.

| Step raw kind | Vendor index | Event | Sale | Award |
| --- | ---: | ---: | --- | --- |
| 38929 | 9 (Zavala) | 12 | 143–145 | Choose one of three TTK weapons; Tristesse |
| 38927 | 30 (Eris) | 12 | 45–47 | Choose one of three Spine shells |
| 38928 | 10 (Cayde) | 24 | 125–130 | Choose a class-compatible class item |
| 39124 | 39 (Petra) | 9 | -1 | Judgment's Right Hand |
| 39125 | 38 (Variks) | 12 | 19 | Royal Amethyst |
| 39129 | 39 (Petra) | 14 | 16 | Vestian Dynasty, Royal Amethyst, Firm Decree |
| 39130 | 38 (Variks) | 5 | 18 | Treasure Key |
| 39090 | 30 (Eris) | 7 | 16 | Murmur |
| 38705 | 21 (Shaxx) | 3 | 95–97 | Choose Arc/Sol/Void Edge; consume its 25 materials |

Fixed additional shaders/emblems are web-sourced policy; a named package offer
corroborates the chosen weapon, not necessarily every additional award or its
retail timing. Royal Amethyst is inventory item `1428782718`, selected from the
native offer rather than identically named display definitions. Sword costs
come from the respective public offers and differ by element. The later repeat
sword category charging additional Marks is not authorized by this policy.
Native sale item levels are preserved (Murmur 14, Vestian 20, shells/class items
38, TTK weapons 40, swords 42); these fields are not character level or Light.

## Wire and package derivation

The `0x0388` payload is 12 bytes: token (u16), vendor (i8), event (i16), action
(i16), sale (i32), final zero byte. Integers use sign-bit-biased big-endian
encoding. Builder `00473088` accepts those four signed arguments. The dialog
path at `007fadec` supplies sale -1; inventory action 10 at `007e1760` supplies
its native sale row. Captured requests corroborate vendor indices:

- `038889802380007fffffff00`: Zavala 9 / event 35 / action 0 / sale -1.
- `038896800180008000004400`: Shipwright 22 / event 1 / action 0 / sale 68.

Active table `80a5f24c`, schema `8080193b`, comes from PS3 investment generation
`0131_4`. Count is at +4; rows at +0x20 have stride 12 (public vendor hash,
reserved word, definition tag). The old `808034ae` table has different ordering.
Do not substitute latest-only `0131_5` handles for these definitions.

Vendor schema `8080171c` has public hash +4, sales count/pointer +0x1c/+0x20,
and events count/pointer +0x24/+0x28. Pointers are relative to their own field.
Array headers are 16 bytes (count, schema, reserved). Events (`80801977`) have
stride 20: condition count/pointer, action count/pointer, category. Conditions
(`80801776`) have stride 8; opcode 10 pushes the u32 scalar at +4. Matching the
quest objective's selector to these operands identifies its event. Single
selected actions (`808019c1`, stride 12) carry an expression at +0 and a
16-bit operand at +10. Older extraction calls the latter `completionFlag`, but
its namespace remains unproven. The October 16 consumer audit found suspicious
cross-feature joins when interpreting it as a runtime unlock ID; see
`notes/unlock-expression-contexts.md`. The current server interpretation is an
implementation assumption, not a recovered retail setter.
Sales (`808016df`, stride 84) carry item level +0x14, compact kind +0x28,
quantity +0x2c, category byte +0x34. Event category plus reward identities binds
native sale indices. The generated policies retain vendor tag and SHA256.

## Sleeper relic and final vendor actions

The installed Banshee vendor25 bindings execute against exact owned items:
DVALIN37353/37355/37357/37359 use event16/1/2/3 and sale240/241/242/243;
reassembled core37372 uses event4/sale245. All use action0. Each relic returns
200 Gunsmith reputation. Four earned hand-in histories enable4803. Core hand-in
sets338 and retains the next09:00UTC reset deadline;5080 becomes earned only
after that committed deadline. Prepared character seeds do not earn these flags.

Native relic/core hand-ins, pre-reset offer absence and post-reset quest
acceptance25/35/0/-1 have been observed. The reset clock was explicitly prepared
for the latter check. Native final turn-in25/9/0/244 consumed prepared39032 and
frame37374, granting one37842 with installed creation level49 and visible290
Attack. Our server wrote1991/source450=3 and scalar793/source72
became-1. The former is not independent retail proof: action+10 contains1991,
but its direct runtime-flag interpretation remains unproven, and source450
also gates Trials armor offers. Flag5978/source1577 appears as a condition; its setter remains
unrecovered. Claims, active membership and scalar stage also prevent repeats.

Sanitized evidence and fixture limits are in
`v2/testdata/research/ps3/analysis/20261015-sleeper/native-relic-turn-ins.json`
and `native-reset-and-final-reward.json`. These isolated UI checks do not establish
natural DVALIN drops, all component gameplay, an actual overnight rollover or
an uninterrupted full quest chain. The quest-specific S.A.B.E.R. frame grant and
vendor missing/wrong-item, retry and reopened-store behavior have static coverage.

## Boundaries

The 15 mission policies execute when a server-authorized completion reaches
`ApplyActivityAward`; their XP policy is independent of the quest transition
catalog. The later combat rollout has separate acceptance evidence. Generic
quest event bindings still require an actual owned source event and do not
invent missing gameplay producers.

Native vendor predicates are compiled into typed current-state requirements,
not interpreted as an unrestricted bytecode VM. The common mutation validates
the exact declared tuple, current ownership, choice, price and prerequisites.
Unknown producer leaves remain unknown, including under NOT; a known true OR
branch may still authorize its declared native offer.

The broad `story_rewards.json` catalog still contains unresolved display-only
rewards. Stranger's Rifle, generic armor upgrades, unknown reputation amounts
and random post-mission loot tables have not been invented. Existing activity
item delivery after Continue is unchanged. See the dated progress log for
verification, including live-trial limitations.
