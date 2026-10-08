# Static native encounter semantics (PS3 1.24)

This is the deeper decoding companion to
[static encounter reconstruction](static-encounter-reconstruction.md). It covers
Crota's End and the original Devil's Lair, using registered package resources and
read-only Ghidra analysis. No new gameplay observation was used for this pass.
The existing implementations are comparison cases, not proof of a package field.

We can reconstruct a mission by combining its scoped controller/geometry graph,
placed entity initializers, native behavior graph and a guide-derived encounter
state machine. These are separate inputs. The client contains executable local
mechanisms and command interfaces; it does not establish the original remote
server's complete decision policy. In particular, a candidate list does not
specify population, a timer field does not establish who starts it, and several
valid AI policies do not specify when the server selects each one. Static
reconstruction can be credible without pretending those choices were recovered.

## Native type identity and inheritance

`tools/package_native_types.py` decodes all **14,621** entries of the embedded
GUID-sorted index at010a8140. It requires the analyzed ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
This is not the different hardware-original ELF. Addresses here are virtual;
this profile's inspected sections have file offset=address-10000.

Each8-byte index entry has a signed entry-relative descriptor pointer and a
packed bank/index. Schema=`80800000 | bank<<13 | index`. Descriptor+4 is GUID,
+c parent schema,+10 native size,+14 flags. The complete index has ordered unique
GUIDs, resolvable parents and no inheritance cycles. Its name tokens are often0;
a zero token is not a recovered class name. Descriptor+28/+2c refer to
serialization/fixup and default initialization descriptions, not ordinary tags.

To find native consumers, resolve schema to GUID, find `(class-object pointer,
GUID)` pairs in the executable's static class registry, find globals pointing to
that class object, then follow registrations/consumers. PS3 vtables hold OPDs:
read the OPD's code pointer before decompiling. This works where searching code
for an8080 schema literal fails. A compact type/ancestor subset is in
`captures/ps3/analysis/20261008-static-encounter-semantics/native-types.json`.

A component80800861 has separate relative roots: +4 initial arguments, +8 runtime
object, +c definition. **Definition+8 is its runtime schema, not its parent.**
For example, performance runtime808003c0 inherits404→3a7→83d→39b;
its definition80800386 inherits489→73a→38f→480. These parallel hierarchies must
not be flattened. Interface views at+18 use80800930 rows of12 bytes with a
relative offset, schema and unresolved final word. `package_component_graph.py`
exports these roots and checks native sizes when the verified type index is given.

## Placements and specialized component arguments

Placement80800406 is128 bytes. Its first12 bytes reference the entity's80800906
root by tag/offset/schema; +10 is quaternion, +20 position. The entity wrapper
80800734 resolves its root through+4 and lists components in80800715 rows at+10.
These component rows are not arbitrary tag/offset/schema triples.

**Placement+78 points to a relative linked list of initial arguments.** Each
node's preceding word names its schema, node+0 points to the next node, and
node+4 is the entity component ordinal.001f7724 finds or copies the selected
component's initial argument object;001f8560 inserts nodes in component order.
Thus this is typed per-instance initialization, not a byte overlay on a shared
entity. Preserve candidate tier, component ordinal and argument type together.

`package_placement.py` exports the lists, rejects cycles/duplicate ordinals and
joins each argument to the target component. With native types it verifies that
an argument type inherits that component's base initializer. Missing components
stay missing; the exporter does not silently claim an inheritance check passed.

- 80801333→80801354→8080080f→808008f7 supplies AI identity initialization.
  Native0021f284 reads five hashes at+c/+10/+14/+18/+1c. The+10/+14 values fall
  back to base AI identity fields+4/+8 when811c9dc5; +18 then inherits the resolved
  +14 value, and+1c inherits resolved+18. The+c value has a separate destination.
  Preserve these roles instead of assigning all five the same name. Sepiks's
  squad80cb93b3 arguments select component30=80cb93dd on entity80cb9a2d. Ir Yût's
  squad8108e33e supplies her encounter identity rather than generic wizard identity.
- 80802b15 carries an80802a4e array of named slot/choice hash pairs at+8, with a
  selector at+10.004a742c joins slots against definition+60, validates choices
  against the slot's allowed values and falls back to defaults. The exact
  presentation roles of individual names are not all recovered. Do not treat
  these hash pairs as numeric damage scales or named AI inputs.
- 808003de supplies a player-spawn-table resource at+8, consumed by00c15e40.
  Spawn groups and their positions are decoded separately; an authored spawn
  candidate still does not prove arbitrary player teleport collision safety.

## Expression VM and contextual variables

Interpreter00266470 dispatches63 opcodes through012e2fb0. Programs are32 bytes:
bytecode array at+0 (80800009, bytes), float4 constant pool at+8 (80800090,
16-byte rows), three retained control words, native evaluator ordinal at+1c.
A nonzero ordinal uses a native evaluator table and must not be interpreted as
an ordinary bytecode program. An empty program writes nothing.

`package_expression_vm.py` retains instruction framing, symbolic outputs and
unknown operations. It covers all **97 nonempty channel programs** in the current
combined extracts: Crota37 programs/287 channels/26 components, Lair60 programs/
240 channels/21 components. This is coverage of these extracted resources, not
all installed content or all63 arithmetic handlers. Opcode15 at00266ef4 clears
the80000000 sign mask: absolute value, used by Walker channel54. Mathematical
preview evaluation is not a bit-exact PPU emulator (rounding, reciprocal estimates
and NaN behavior are different).

Expression component808008f6 has64-byte channel rows80800883 at root+70:
name+0, program+4, input indices+24. Contextual expressions used by patterns bind
up to8 named inputs through00c0be88: context0=current target,1=context actor08,
2=context actor0c;001fe074 resolves the named getter. The same VM then evaluates.

8080247d assigns a named variable via005dcdcc/005ddc2c.8080292c compares two
contextual lane0 values via005de240: modes0/1 approximately equal/not equal,
2/3 <=/>=,4/5 </>. Equality tolerance is native float0.0010000000474974513.
Darkness's actual bytecode produces `max(0, value-1)` and `min(10, value+1)`;
the packaged diagnostic strings independently agree. Never execute those strings.

The native pattern registry is initialized by0057cea0→00285d68. Entries are
44 bytes at01aa4838;00285e78 dispatches through the registered action. Containers
retain target context:8080286a rebinds targets/context;80802157 performs a spatial
query (sphere808028b1 exposes radius and center);808024cf partitions a quota
into selected, remaining and insufficient branches. Query filter categories,
optional ranking and an alternate quota registration remain unresolved. Keep
that uncertainty attached to the operation rather than silently flattening its
children. Generic predicate dispatch00c0d82c and list evaluation00c0d92c are not
player-specific functions; an empty list succeeds, including the any case.

## Events, patterns and timers

Event component80800610 keeps **three independent index namespaces**:
root+b0 triggers,+b8 sustained actions,+c0 one-shots. Arrays80800629 contain
relative payload pointers. Trigger children at payload+20 use8080052c rows:
namespace byte0 (0/1/2), unknown byte1, u16 ordinal+2.00e28d28 dispatches these
namespaces;001efa50 advances sequential triggers only after a child completes.
Common payload timing fields are delay min/max+c/+10 and duration min/max+14/+18.

Range trigger80800757 reads lower/upper+30/+34 and **input ordinal+38**, not+28.
001efbb0 reads the corresponding runtime expression binding;001efc78/90 tests
`lower <= value.x <= upper`. A latch fires on entry and resets outside the range;
remaining inside does not restart its children every tick. Definition inputs at
root+d0 are80800927 rows of28 bytes with typed getter reference and channel hash.
One-shot80800445/kind42 holds a pattern at+24;80802402/kind24 holds an impulse.
The exporter checks namespace/input bounds and retains opaque action kinds.
All106 extracted event components pass structural decoding (73 Crota,33 Lair).

Crota8108e4cb is an independently authored chain:
shield input→range0→sequence1→sustained0 for4.5 seconds→impulse8108e520→pattern8108e5b5.
The impulse restores0 body/750 shield. The pattern selects matching entities and
attaches recovery immunity. The immunity entity8108e670 lasts4.5 seconds and
contains shield8108e671, priority99, damage multiplier0. Neither interval needs
to be discovered by waiting in-game or duplicated as a server damage timer.

Relic binding8109635c/80802b8f points at root+38 to808026da, whose+4 references
pattern810963c1. Runtime class80802ab9 callbacks are registered through00971450:
00c86714 subscribes,00c86844 unsubscribes,00c86d98 executes,00c86f0c/00c86fac
return the two typed hash keys. Execution checks active owner state;00c86970
constructs an owner/actor context and invokes00286128. Alternate binding80802ad8
uses00c86a5c and must not be parsed as026da. Interface-method resource80ad28c7
maps callback ordinals; it is not a textual type definition.

The exact semantic labels for root+30/+34 remain unknown.8b87fa8a also appears
in80802761 action8109640f;005dd35c publishes a typed named message. This proves
message-to-handler-to-pattern machinery, not that every such message means
"pickup". The bound timer pattern switches the two existing timer rates, without
resetting their authored30/45-second durations. Local timer expiry8166a3a1 removes
the entity. Server swordbearer replenishment is a separate policy.

## Performance commands and AI graph admission

Family40 runtime808003c0, definition80800386, binds an actor/squad resource at
root+44.00287280 installs its handle/offset in the actor AI state+48/+4c. The
48-byte command at runtime+108 has task hash, state/status hash, generation,
argument count and pairs.002873c0 returns it only if task is not811c9dc5.

0021e4e0 emits AI input83 (hex53) only for a generation newer than AI state+978,
under fixed category**afb11a12**, carrying the task hash. Argument pairs become
input84 (hex54), using the same category.0021e730 resolves the category/task
through0022fc48 and the actor's AI interface. It checks the second command hash
through0095e320's performance interface predicate before acknowledging generation;
if the resolved task fails the predicate, it remains pending. Acknowledgement
is not merely "packet received" or "animation was visible". Exact human-readable
status names and argument pair labels remain partially unresolved.

AI component80801308 root+190 selects interface808013f3; +194 selects compiled
AI80801497. Interface+14 has named inputs mapped to primary graph ordinals;
+24 has category/action hash lists. This is exported by
`package_component_graph.py`. Compiled AI action4e corresponds to task requests,
50 to the additional performance state/action request. Do not conflate this with
ActorToggleCommand:002892bc updates a named input set,00237718 matches its mask,
and00233b98 admits its primary graphs.

Crota's `temper_shield_stun` (1702f77d), interface8108e51c row41, admits compiled
graph96 in81096252. Its states418/419 test shield value input0 ==0 and >0 and
issue categoryafb11a12 actions. The complete static condition/action offsets
are in `captures/ps3/analysis/20261007-encounter-workflow/crota-shield-stun-ai-contract.json`.
Ir Yût's `temper_dark_procession` admits graph26 and its spell bindings. Sepiks
interface80cb93e6 independently exposes the same performance category with action
28992a3a. An interface listing proves an available action, not a teleport schedule.
The compiled AI predicate/action language is separate from the float4 expression VM;
do not report full AI opcode coverage based on the97 expression programs.

## Damage, phase gates and death

Damage definition80aabd40 holds sections808029bc (140 bytes) at root+110.
Ordered rules80802b6a combine separate include/exclude category and property
bitsets;005ab704/00450d54 use the **first matching rule**, otherwise the section's
default scale. Priority shields are indexed at root+1c4 by80802130 entries
(s16 priority,u16 section).00444730/00444a00 process descending priority;
a zero-multiplier shield consumes incoming damage rather than passing it through.

Section responses at+44 are808029b6,136 bytes: name+0, threshold+8, mode byte+c,
actions+7c, response ordinal+84.0043926c modes0/1 cross downward,2/3 upward;
1/3 latch once per component. Names alone are misleading: Crota's response
named `shield_depleted` actually crosses **upward** through0.01 during restoration.
Damage filter blocks on responses remain opaque; do not discard them in a new
server-side damage interpreter. The native client already evaluates them.

80802375 bit0 requests native death.00442468 suppresses it if004319b8 already
reports the owner dead. This is **duplicate-death suppression**, not a newly
identified invulnerability mechanic:0043b620 sets the bitmap through0043e020.
Other response flag bits remain explicit unknowns. Death is distinct from visual
removal, corpse cleanup, squad clear, score notification and server rewards.

Independent mission contrasts:

- Crota's body default multiplier0 accepts relic property67, while his shield
  accepts ordinary damage and rejects that property. The relic attack chain
  supplies category4 and properties9/67. Damage gates and shield recovery are
  native; the server must admit the shield-stun graph and enable the right actors.
- Sepiks80cb9a54 has ordinary-damage body and no shield sections. Its once-only
  zero crossing requests death and runs five80802894 spawn responses.0043d3c0
  creates the pieces at owner/bone transforms. Body removal alone is not the
  mission terminal condition. External holder effects may still protect him.
- Devil Walker80ccb8f9 has24 sections and six leg-depletion responses. Each
 8080245d targets body6dfe676d with**17 percentage points**.00442468 subtracts
  percent/100 from current vitality fraction, clamps at0 (tiny values become0),
  and applies00442330. Six legs total102%; the body has its own once-only zero
  death response. This independently explains the guide's all-six-legs kill
  route, without treating a leg's local destruction as the entire Walker dying.

## Building both missions without discovering events in gameplay

Use original D1 guides, not revised D2 raid/strike rules. References for intended
behavior: [contemporary Crota guide](https://destinytracker.com/guides/13/crotas-end-guide)
and [official Devil's Lair strategy guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/strike-the-devils-lair).
The guide describes goals; package/native chains identify available mechanisms.

| Encounter | Static mechanism contract | Server policy to supply explicitly |
| --- | --- | --- |
| Abyss | Lamp placements/volumes; Darkness VM clamps; light variables; bridge geometry and squads | Lamp activation/explosion order, bridge construction and population cadence |
| Bridge | Side occupancy/plate volumes; totem contacts; poison predicates; relic timers; Gatekeeper damage rules | Quota and side-transition rules, replenishment, durable completion |
| Hall | Shrieker/barrier entities, damage responses, exit volumes and chest timer controllers | Door progression and chest-window start/cancel policy |
| Ir Yût | Specialized placed identity; named graph input; spell→event→pattern lethal chain; ward/barrier controllers | Required add kills, admission/cancellation of Deathsong, checkpoint completion |
| Crota | Property67 sword gate, shield graph admission/recovery, position policies/firing areas, Oversoul object/death chain | Position cadence, Swordbearers/Ogres, enrage, wipe lifecycle, final reward transaction |
| Refinery | Ghost interaction target, three mesh objects, staged squad identities and objective policies | Three-layer wave ordering/populations and reset/re-entry rules |
| Walker | Squad/actor/transport dependencies, authored placement, leg→body damage responses | Arrival sequence and post-death objective transition |
| Sepiks | Boss placement/identity, arena volumes, holder effects, AI policies, ordinary body/death chain | Guard clear, reinforcement cadence, movement/teleport policy, results/rewards |

For each row, write a contract with (1) scoped resource identities, (2) required
native initialization/activation inputs, (3) producer-defined observations,
(4) legal transitions, (5) reset/cancellation behavior. Test absent/stale/duplicate
reports, late joins, multiple players, actor reuse and wipe during every pending
transition. Validate named inputs against the actor interface and target policies
against actual firing-area sets before emitting commands. Do not require a native
event that has no reachable producer under the selected initialization.

Static checks can prove the native mechanism chain and server invariants. They
cannot establish exact original remote-server policy when several policies fit
the same client graph. Current Lair reinforcement thresholds and wave populations,
for example, are reconstructed choices; existing Lair does not implement Sepiks
teleportation. Preserve that gap instead of promoting a successful strike finish
to proof of complete retail mechanics. Guides support a sensible new policy but
are not evidence that an arbitrary hash is a teleport command.

The reusable approach is to reconstruct and test the controller state machine
from these contracts, leaving the proven native mechanics native. Gameplay can
then be a small acceptance check for integration, collision/navigation and
presentation, rather than the method for discovering every event and timer.
