# Fixed actor combat identity

PS3 1.24 C12 actor `+04` is the resolved AI combatant name. Resolve typed
placement initializer `80801333+10`; when it is the native sentinel `811c9dc5`,
use `808013f3` AI interface `+04`. The candidate `80801348.NameHash` and
initializer `+14` describe other roles and cannot replace this identity.

The native chain is `0021ede4` → `0021f284` → `0021a154` → `00464aec` →
`00e58c40`. The wrapper passes outer runtime `+20` to the constructor. The
constructor writes resolved initializer `+10` to inner `+18`, hence outer
`+38`. The getter reads that value; the applied actor stores it at `+0c`, and
the report builder copies it to C12 actor `+04`.

Initializer `+14` independently falls back to AI interface `+08` and is stored
at outer runtime `+3c`. Getter `0021a1d8` selects `+3c/+40/+44` using owner
`+122`; it is separate from the report combatant name. Initializer `+0c` is
another independent value, read through `0021a2f0` at outer runtime `+34`.

Use initializer component ordinal to select the entity component, then its
typed definition `80801308+190` to select the AI interface. Resource reference
`80800861` alone does not identify an AI or damage component. All package
sources below come from a manifest-selected view; compressed block SHA1s were
checked before extraction.

The fixed binding audit covers 32 authored controllers and all 99 placement
initializers, including all three authored tiers. The following existing
bindings used another identity role:

| Fixed actor | Previous combatant hash | Resolved C12 actor `+04` |
| --- | --- | --- |
| Undying Cyclops | `19dc003e` | `4a7bc317` |
| Taken Necromancer | `4e37f25d` | `177e24da` |
| Cerberus Goliath | `3f067049` | `ddc332db` |
| Nexus | `ced19cf9` | `04d9ce0e` |
| Aksor | `3ab1b672` | `aaa2c1f3` |
| Darkblade | `eaace7c8` | `ca071555` |
| Shield mortar brother | `9b524d6b` | `61668c74` |
| Shield melee brother | `1b154ae8` | `61668c75` |
| Shield tank | `948b5bba` | `6d125842` |

The Undying Mind's explicit initializer override `98628da9` is correct even
though its base AI interface `+04` is `d63d8597`. This override and the three
sentinel fallbacks provide independent regression cases. The audit also
preserves an unbound secondary Necromancer squad member; its base interface
was not needed for any fixed binding and was not extracted.

The generic AI producer also applies to the four nonzero family 1
`QuestCombatantHash` bindings. They likewise used initializer `+14`: Morgath
must use `915f60d2` instead of `3699bd3d`; Sword wardens Thracu, Heolstor and
Adleg must use `8f65f880`, `10a02858` and `66425c1f` instead of `7c1fe0e7`,
`d60c051f` and `dfa4dbbe`. Every authored tier agrees.

C12 actor `+0c` comes from the associated squad controller definition `+34`.
For family 2, `00212b00` uses `00255af8` to reach its family 1 squad. C12 actor
`+10` comes from the direct controller definition `+34` through `00212aa8` →
`00211c84` → `00212964`. For the captured fixed Cyclops this equals the exact
authored member `bffbe674`; the report `+0c` is `2effdae2`.

A fixed actor resolver should require both resolved report `+04` and exact
member/direct controller identity `+10` under the current scene, phase and
enabled actor binding. Preserve actor generation and bound lifetime checks:
these report identity fields are static authored names, and C12 does not
carry an authority generation. Require terminal evidence separately; an
identity match or retired zero vitality snapshot does not establish a kill.
The fixed-member correspondence for `+10` applies to authored family 2 actors.
For a direct family 1 controller, the getter reads that controller's definition
identity; do not apply a global member interpretation to quest reports.

The C12 context vector exposed as `Context.Unknown20` is a victim-derived
location. Native lethal publisher `00464164` passes the victim unit to
`00284f30`, which resolves a transform and stores its returned vector. If that
lookup fails or the publisher rejects its distance, `0013ca68` supplies the
same victim's spatial/parent transform. Instruction `00464324` stores the
chosen vector at source context `+2a0`; both C12 builder families copy it to
report context `+20`. The exact selected bone/pivot and a universal position
tolerance remain unnamed.

This location does not identify a spawn, allocation or authority generation.
Shadow Call's ascent `sq_taken_wizard01` and final-room
`sq_taken_wizard04/05` share the same Taken template and combatant identity;
all three controller definitions have sentinel `811c9dc5` at `+34`. Their
distinct authored placements cannot supply a missing wire identity. A room
position test cannot establish that a surviving ascent Wizard belongs to the
final cohort, and consumed placement quota cannot replace a qualified death.
The [bounded native location audit](../progress_logs/2026-10-23-mission-second-pass/shadow-call/native-location-contract.json)
retains canonical ELF SHA, raw code spans, read-only Ghidra provenance and
limits. It adds no shared decoder rename or admission rule.

Independent fixtures:

- [Core joins and byte spans](../captures/ps3/analysis/20261008-strike-inventory/cyclops-combatant-identity.json)
  preserve Cyclops, Mind, Necromancer and Goliath resource hashes, typed
  ordinals, interface fields, raw bytes and compressed block provenance.
- [All placement initializers](../captures/ps3/analysis/20261008-strike-inventory/fixed-actor-identity-initializers.json)
  preserve per-controller source hashes, raw initializer/schema spans and
  resolved combatant hashes for every fixed binding.
- [Quest placement initializers](../captures/ps3/analysis/20261008-strike-inventory/quest-combatant-identity-initializers.json)
  preserve all four family 1 quest sources, twelve raw initializers and exact
  compressed block provenance.
- [Native identity producer](../captures/ps3/analysis/20261008-strike-inventory/fixed-actor-combat-identity-native.txt)
  preserves the constructor, getter, report copy and controller getter chain.
- [Fixture validator](../captures/ps3/analysis/20261008-strike-inventory/validate_fixed_actor_identity.py)
  checks the named fields against the primary byte spans without reading
  production factory constants.

The captured ordinary Cyclops final rifle report uses schema `80803021`,
1595 payload bits and five zero padding bits. Its victim key is zero, report
`+04=4a7bc317`, `+0c=2effdae2`, `+10=bffbe674`, and tags are `606/2279/180`.
The native identity producer proves the matching rule; the event classification
exports alone do not map numeric tag `2279` to a terminal condition.

## Current-lifecycle terminal corroboration (October11)

The Dark Beyond Temple prefix supplies a separate ordinary-NPC destruction and
owned one-shot proof. After the actual movie return24, the primary publishes
all seven fixed actors enabled at generation1, admits native player
Ready/Started, and observes each actor nonretired in that generation. Three
Thralls then receive ordinary nonplayer `606/1167` lethal reports from the
Knight; the owned Knight and AcolyteC terminals occur without an intermediate
BODY sample. All five reports precede strictly newer matching-generation
retired BODY0 getters. Two other acolytes retain the existing positive-vitality
proof. These are original complete native packets, not synthetic witnesses.

The shared ordinary proof freezes the qualifying preterminal sequence once,
under the current authenticated socket, scene/observation epoch and committed
enabled authority. It accepts only a newer matching-generation retiredzero
after that terminal. First-ever zero, missing prior nonretired observation,
late-after-retirement, disabled/uncommitted authority, reset before or between
the observations, foreign identities and nonterminal reports remain
ineligible. A rejected producer occurrence has a stable serial identity across
reset/reentry and cannot acquire later eligibility. The report still carries
no allocation identifier: neither the serial nor an intermediate BODY sample
is named as one, and an unseen delayed unique report under otherwise identical
later context remains a wire limitation.

NPC destruction advances encounter state only; it produces no personal kill
statistic or quest kill. Vehicle handling and the existing bound-vitality
witness retain their meanings. The common `AuthoredStrikeScript` already
consumes `strike.actor.destroyed`; a second mission listener is unnecessary.
See the [independent shared review](../captures/rpcs3/analysis/20261011-fixed-actor-current-terminal-proof/independent-review.json)
and [actual terminal/publication cases](../captures/rpcs3/analysis/20261011-dark-beyond-native-guardian-temple-prefix/terminal-lifetime-independent-cases.json).
Historical replay must derive any repaired checkpoint from the original input
order before normal Resume; old proofs cannot be transferred into a fresh
observation epoch or replaced by direct cleared-actor edits.
