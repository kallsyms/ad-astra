# 2026-12-01 native RoI Director map gates

The corrected inventory references made Kovik's Sin/The Wretched Eye visible
in the ordinary native Quest tab, including its parent rollup, while the normal
Earth Director still omitted Wretched and Wrath. This distinguishes the owned
journal repair from map visibility. No parent item, completion history or guessed
scalar was added to obtain the journal result.

The independent public Earth book places Wretched at `(1079,328)`. Five visible
nodes in strike's first 1280×720 map screenshot align with translation
`(-256,-254)`: Last Array, Dark Within, Warmind, Restoration and Ruling House.
Wretched's expected point `(823,74)` is visible and empty. The northeast view
also covers the expected point. Repeated panning is not a useful next experiment.

## Active installed source

`tools/ps4/director_groups.py` follows the same source family as the established
PS3 `package_director_groups.py`, with independently checked native layouts.
Client root `80a58001` points at books `80a5ffb7` from `+128`, the group index
`80a5e221` from `+38`, and activities `80a63a73` from `+48`.

The Earth book `a15e9435`, row `48` in `80a5ffb7`, selects group index 10.
Index 10, row `120` in `80a5e221`, resolves `80a5ffff`. All three resources are
selected from `ps4_investment_globals_012f_6.pkg`. The older Earth group
`80a5fff8` remains installed and contains an unconditional state-3 Wrath alias;
the active book does not select it. This alias is a concrete negative control
against simply finding the first installed member with node index 380.

Native groups use `80801918` (40 bytes), members `8080177d` (24 bytes), and
states `80801791` (24 bytes). The exported source preserves original offsets,
all members and expressions, full NOT/OR/scalar trees, persistent source joins,
and unresolved scope-zero inputs. No flag is assigned a persistent slot merely
because its runtime number fits an array.

## Exact state selection and source joins

All addresses and offsets below are hexadecimal unless a decimal runtime ID or
slot is explicitly stated. The exact normalized ELF SHA256 is
`672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`.

`267640` reads the active book byte at `+4` and dispatches interface `+330`.
Its target `25a730` resolves the selected resource from the group index;
`25cdd0` obtains that index through client-root `+38`. `264360` scans each
group's state array backwards in 24-byte steps and returns the first empty or
true expression's state, defaulting to 0. `58fd40`, call at `590244`, evaluates
that selector; `5902c4..5902c8` skips member enumeration for states below 3.

Wretched group `f58ad78e` is at `710` in `80a5ffff`, with normal node 426 and
variant 428. Its ordered states, from first to last, are:

| State | Source predicate |
| --- | --- |
| 2 | empty |
| 3 | NOT flag5731 |
| 4 | flag5731 |
| 0 | scalar1448 ≥0 AND scalar1448 <200 |
| 0 | NOT (scalar1473 == −1) |
| 0 | flag6037 |
| 3 | flag6036 |
| 3 | flag6038 |

The main-quest row is at `3840`; the Kovik stage row is at `3828`. Scalar1448
joins character source slot156/public1977789875 (Kovik's Sin), and scalar1473
joins slot159/public408185636 (Rise of Iron). The owned-step fixture's qualified
156=200 removes the earlier Kovik gate; its main159=0 still selects state0.
Flag5731 joins character history slot1290. Flags6036/6037/6038 are scope0,
source `ffff`, and remain unresolved computed inputs. Their later precedence
must be preserved.

Wrath group `2abaeb83` is at `530`, with members 380, 381 and 626. Its final
state0 row at `27b8` reads scalar1473 ≥0. Earlier state3 rows test Metal and
Flesh scalar1468 ==100 AND NOT flag7697, or flag2566 AND main1473 ==−1.
An earlier state4 reads flag5910, followed by state0 on
flag6036 OR flag6037 OR flag6038. Flag2566 is also an unresolved computed
input, not an account-history slot. This source proves the campaign requirement;
it does not independently prove every other live operand's value.

## Validation and next comparison

`roi-native-director-gates.json.gz` is the reproducible source/consumer report.
Its validation companion records seven rejected source mutations and eight
ordered-selector controls, including incomplete main quest, completed main
quest/current Kovik step, earlier Bad Blood stage, and computed override cases.
Those computed flags are explicit offline model inputs, not grants.

Campaign owns the ordinary main-quest transition fixture and qualified native
baseline producer. The next comparison must retain actual terminal quest
receipts and the source-derived main value −1, preserve the owned Wretched
step/objective0 and unrelated raid/strike awards, then use normal OAuth,
character selection and the Director. An adopted zero baseline or an accepted
journal item alone does not establish that main-campaign prerequisite. No game
check, entitlement or arbitrary history flag is changed by this exporter.

The CUI activity-container trace through `9daf40` and UI globals `80a5ff93`
was retained privately as a distinct path. It is not promoted as the Earth-map
state chooser; the `808017ae` source and `264360` consumer above are the relevant
contract.

## Native prerequisite comparison result

Strike's subsequent parent-authorized copied-fixture comparison used the
ordinary quest-policy transitions to retain thirteen main-campaign claims and
the terminal main159=−1. The owned Wretched source156=200/objective0, provider,
equipment, server `875fde...` and unrelated activity awards were retained.
Wretched then appeared at the predicted position, with genuine Level38
Strike/Easy hover. This confirms the main-scalar visibility gate in the native
client; the fixture is disclosed prerequisite setup, not a claimed campaign
playthrough.

Ordinary Cross reached a distinct platform dialog: PlayStation Plus was needed
for cooperative matchmaking. The controller owner canceled it without making a
purchase. RoI/TTK public AppContent keys remained positive. No further quest,
history or scalar change is supported by that platform message. The provider
owner is responsible for the supported subscription boundary; this lane changes
no client checks or platform license. The controller's compact visible/Plus
evidence is retained as `roi-strike-native-visible.png` and
`roi-strike-native-plus-requirement.png` under its run evidence.
