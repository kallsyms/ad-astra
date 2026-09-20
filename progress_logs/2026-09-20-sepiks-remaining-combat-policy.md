# Sepiks combat policy after fixed-actor routing — September 20, 2026

Bounded static review of root490dfcc. No live process, controller, server,
memory write or production source edit was used. The routing and duplicate
prevention changes are already separate reviewed commits; this audit adds no
further behavior.

## What (3,6) establishes

The selected boss squad attaches to AI80cb93a5 policy6, hash slot3, whose area
set is fe8501fa:42:102 →41:59 `fa_bossbattle_boss01`. That is one authored
area-policy selection, not a complete combat program. Consumer20c978..20c98c
copies squad fields12/13 to runtime+348/+34c;20c84c→199b58 attaches the squad
to the selected AI policy list. The normalized source, all21 policy rows and27
matching native Warmind updates are in
[the routing receipt](2026-09-20-sepiks-ai-routing.json).

Native Walker8813 uses squad routing while dynamic demand is[0] and its fixed
actor is enabled. Therefore keeping Sepiks demand[0] does not remove the need
for squad AI assignment. AA's fixed actor was stationary while its accidentally
additional dynamic actor moved; this motivates the current test but does not
prove the area selection alone makes the fixed actor move or fire. The complete
field12 consumer and the entity's local combat behavior were not recovered.

## Separate authored behavior remains unimplemented

All keys below use Lair registryfe8501fa in scene9c04bad4/map21. The catalog
`v2/internal/bap/content/devils-lair_sensor_catalog.json` proves sensor names and
indices. The routing receipt proves policy-to-area joins. Matching reinforcement
names to AI slot preimages remains a candidate assignment, not recovered retail
command timing.

| Behavior | Authored sensors / route candidates | Current server behavior |
| --- | --- | --- |
| Initial guards | squad1:16..19 | Positive demands, fresh presence/clear gates; complete before boss |
| Fixed boss | squad1:3 and actor2:4, pair(3,6) | Guard-stage actor; boss-stage demand[0]/field5=1 plus holder detachment and authored area selection |
| Retreat | pair(2,0) → fa_bossbattle_retreat01 | Not selected |
| Five teleport areas | pairs(5,1),(6,2),(7,3),(8,4),(9,5) → fa_teleport01..05 | No policy changes or teleport schedule |
| Reinforcements | squads1:5/6; name-aligned pairs(12,8)/(13,9) → fallen01a/fallen02a | Constructor-only demand; no activation or replenishment events |
| Dropship / passengers | squad1:7, fixed pilot2:8, squads1:9/10; candidate passenger pairs(16,11)/(17,12) | No dropship actor scripts, passenger demands or report-driven routes |
| Sweeper | squad1:11 | No positive demand or proven routing assignment |
| Shanks | squads1:12..15; name-aligned pairs(19,15)..(22,18) | No positive demands or replenishment |
| Anticheese | squads1:20/21; pairs(23,19)/(24,20), tests28:35/36 | No condition handlers or activation |
| Additional visual/behavior assets | object4:0 o_sepix_stim; holders24:30..32/34; soul sequences5:22..29 | Neutral constructors only; no proof that any is required for attacks or victory |

Squad population is independent from area-policy attachment. Existing native
consumer20c344..20c3a4 reads positive member deficits and proceeds through
20c43c/20c44c to248704/247300. The routing consumer instead attaches a squad to
an AI policy list. Current generated initializers supply AI references but no
positive demand for the unused add squads; the boss event changes only squad3.
Current `devils_lair.js` neither listens for their clears nor emits commands to
activate them. Selecting boss pair(3,6) does not express these populations.
Supporting them requires explicit server encounter policy unless future evidence
proves another authored actor script supplies the demand autonomously.

## Exact limits and next evidence

A teleport-named firing area is a destination constraint, not proof of a
teleport instruction. No current evidence selects an order, cadence, health
threshold, cooldown or repeat count for the five rows. Similarly, the package
slots provide neither reinforcement population counts nor activation gates.
The independently identified actor field8 vitality getter permits future
health observations, but does not supply retail threshold values; actor-specific
overrides must also be checked. No inferred timer or health policy is added.

The next useful observation is whether the single fixed actor acquires ordinary
combat behavior with(3,6), and whether its exact squad reports4→2 after actual
combat. If stationary, distinguish missing actor script/stimulus, AI-objective
state and area selection before adding a teleport loop. A successful boss clear
would establish the implemented minimal encounter, not the missing native add
and teleport policy. No additional code change is justified by this audit.

Static provenance: the existing consumer audit used ELF SHA256
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8 and
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Package extraction hashes and layouts are preserved in the linked routing
receipt; no raw package or executable files are added here.
