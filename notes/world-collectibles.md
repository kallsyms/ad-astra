# World resources and chests

The PS3 1.24 authored catalogs are exported by `tools/package_collectibles.py`
into `v2/internal/bap/content/*_world_collectibles.json`. They contain exact
scenario scopes, controller identities, candidate positions, entity templates,
interaction targets, component hashes, and fixed discovery placements.

| World | Material controllers | Ordinary chest controllers | Gold chests |
| --- | ---: | ---: | ---: |
| Earth | 36 | 37 | 5 |
| Moon | 20 | 25 | 5 |
| Venus | 31 | 30 | 5 |
| Mars | 34 | 38 | 5 |

These controllers contain 4,853 candidate placements. Candidate count is not
simultaneous population. The client selects a placement from each enabled
controller and reports its index through C06. Authored resource names retain
older terminology: `thorium_` is Spinmetal, `coils_` Helium, `bloom_` Spirit
Bloom, and `iron_` Relic Iron. Runtime eligibility uses exported identities,
not name-prefix searches or capture files.

A component-level audit of the other 1,189 object-controller bindings found no
additional ambient materials or ordinary chests. It found one separate Mars
House of Wolves quest treasure (`pf_quest_house_of_wolves.o_treasure[0]`,
`844f6b71:4:7`, target `95f76c5f`). That encounter reward is outside the ambient
respawn policy and is not enabled by this implementation. Audit evidence is
`captures/ps3/analysis/20261005-collectibles/controller-coverage-audit.json`.

`8080092e` contains an `80800406` array of 128-byte entity placements at sensor
descriptor +0x44. Template class `80800734` references its component definitions.
`808034a1` extends the ordinary interactable `808033f2` and supplies the target
at definition root +0x194. Gold-chest component `808034ad` extends `8080343d`:
root +0x188 supplies its target, and +0x18c supplies the character discovery flag.
Scene resource membership resolves global placements (map index -1), including
placements shared by adjacent zones.

Native code resolves that flag through the investment registry's **source
slot**, tests the local character history, and removes already discovered
entities. It also disables interaction after a local collection. The incident
producer supplies target, object position and current map ordinal. Reproducible
Ghidra evidence is in `captures/ps3/analysis/20261005-collectibles/`; patch
provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

The current interaction decoder covers the observed 74-byte form. The actor's
runtime reference remains an opaque 25-bit field; the native general reference
codec has dynamic dispatch and is not claimed to have this width universally.
The September 11 hardware Spinmetal report independently matches candidate 17
of controller `bdf9e3c6:4:6` exactly. See the existing
[initialization findings](collectible-initialization.md) for generation-change
experiments and the separate loot-bauble protocol.

The implementation grants one material per harvest, merges owned inventory
stacks up to their manifest limit, and allocates new identities for overflow.
Ordinary chests grant two destination materials and 50 Glimmer. Each controller
is re-enabled four minutes after collection, with generation changes for both
removal and recreation. These quantities and timers are explicit preservation
policy; the original server's random loot odds and scheduling tables are not
recovered.

Gold-chest rewards follow a class-specific, per-world discovery sequence in
`v2/internal/investment/gold_chest_rewards.json`, reconstructed from the
[historical reward guide](https://destiny.fandom.com/wiki/Golden_Loot_Chests)
and resolved to active PS3 item definitions. The [location guide](https://www.destinygamewiki.com/wiki/Gold_Chest)
also documents the five-per-world layout and milestone rewards. Conflicting
guide details and the chosen replacements are recorded in the policy metadata.
Equipment creation level follows the existing character-level grant policy.
This is not an extracted retail loot table.

Discovery eligibility, sequence position, inventory grant, receipt, and native
history update commit in one transaction under the character mutation lock.
Existing imported history counts even without a server receipt. Travel,
reconnect, deletion of the awarded item, or another character's discovery does
not authorize a second reward for the same character.

Native Patrol validation confirms Spinmetal harvesting, actual inventory
credit, and timed recreation; a Mothyards ordinary chest granted two Spinmetal
and 50 Glimmer; Dock 13 gold-chest opening granted equipment and persisted
discovery. After a full client/server restart with the same DB, the gold chest
was absent from both the rendered room and native interactable registry; a
further Square hold left inventory, currencies, and the single reward receipt
unchanged. Discovery history remained true. Static coverage of authored placements
does not establish an in-game pass in every zone. See
`progress_logs/2026-10-05-world-collectibles.md` for current evidence.
