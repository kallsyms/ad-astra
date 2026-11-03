# Static native encounter semantics (PS3 1.24)

This is the deeper decoding companion to
[static encounter reconstruction](static-encounter-reconstruction.md). It covers
Crota's End and the original Devil's Lair, using registered package resources and
read-only Ghidra analysis. Later sections identify additional native and live
corroboration explicitly. Existing implementations are comparison cases, not
proof of a package field.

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

Actor retained configuration and executable actor commands have different named
input semantics. `ActorArgumentCommand` reaches `001fe454`, which updates only
the expression component's writable-name index. In contrast,
`ActorRouteState.Arguments` is processed by `0025697c`: actor authority+5c is
the count, and each20-byte row has a name at+60 and vector at+64. The native
loop calls `001fe454` at00256bdc, then `001fe500` at00256c04. The second helper
enumerates interface808003ce, looks up the name through00292f24 and writes the
resolved scalar through00292fa0. Component808006f7 registers these as named
lookup00c6d3e8 and indexed/clamped setter00c6d628. Thus a read-only expression
getter can still read a scalar written through actor authority. SABER and Malok
`boss_phase` are examples; they must not be labeled writable expression inputs.
Consumer00256e30 applies this configuration on authority update to an enabled,
nonretired, bound actor. Retained restoration reapplies it, without requiring a
new executable command or actor generation. See
`captures/ps3/analysis/20261008-strike-inventory/saber-component-contracts.json`.

The first-Taniks trial confirms one executable named-input/UI path. With
`ActorArgumentCommand.Name=ddb0f48b` held, `Values[0]`0→0.5→0 propagated through
writable slot7/output26, the registered unit UI request and its current instance.
A white upper strip appeared across half the named Taniks bar at0.5 and disappeared
at0. Original commands, native reads and A/B/A2 views are retained in
[trial054](../progress_logs/2026-10-26-visual-semantics/environment/taniks-expression039/result054.json).
This establishes the scoped numeric/UI appearance role; it does not name shield,
health or damage semantics, other vector components, or the F40/retained-route paths.

`ActorRouteState.ParameterIndex` retains the historical JSON key `Operation`.
Native route `80800836+2c` is full actor authority `80800868+58`; it is queued
with the referenced sensor and later selects a float at table index `i` through
`002563ec → 00241814`. That float feeds transform evaluation in `00241990`.
The native `-1` check leaves no pending parameter. This is a parameter-table
index contract, with authored bounds and visible route behavior still open;
it is not an action enum. Exact spans and original retail body compatibility
are recorded in
`progress_logs/2026-10-26-visual-semantics/infrastructure/actor-route-parameter-index001/`.

Entity root `80800906` also contains a component wiring array at `+0x0c`:
`8080054e` rows are 44 bytes. Each row has an input view at `+0`, an output view
at `+20`, and a signed output/channel ordinal at `+40`. A view preserves a scope
hash, resource, resource-relative offset, schema, u16 component ordinal and an
unresolved u16. The enclosing resource's component table independently validates
the ordinals. A view resource can name an inherited component interface rather
than the enclosing component resource; retain both identities.

`package_component_graph.entity_bindings` exports these as `component_bindings`
on entity definitions. This fills a gap between separately decoded event inputs
and expression channels. For S.A.B.E.R.-2, event `80cc20e0` input at `+0xcbc`
reads expression component `80cc20c8`, channel26 (`ed8750e2`, lexical FNV-1 name
`boss_phase`). Its input view at `+0x1668` reads the named-variable component
`80cc20e5`'s `8080053b` getter at `+0x12c`. That component is definition
`808005a8`, runtime `808006f7`. The ordinary actor callback gates retained
argument application on a changed route marker; the corrected producer and
same-owner scalar `0 → 1 → 0` are documented in
[the SABER findings](earth-strikes.md). The phase schedule and visible response
remain separate obligations. The compact contract and native interaction findings
are in [S.A.B.E.R. component contracts](../captures/ps3/analysis/20261008-strike-inventory/saber-component-contracts.json).

## Placements and specialized component arguments

The received `SquadMemberSelection.CandidateSet=0` now has a bounded rendered
association in the Crota finale fixture: the authored category selects template
`810964df`, the same full-owned member resolves independently to that content
root, and the bracketed original shows the armored sword Knight with the native
“32 Knight” label. The complete original F1 authority and pristine native spans
are reproduced in
[association402](../progress_logs/2026-10-26-visual-semantics/actors/squad-candidate-set007/association402-proposal.json),
accepted by root495. Earlier inconclusive trials remain preserved. This does not
establish a causal0→1 swap, rendered Wizard, per-integer enumeration, or any
initial-state/placement/seed alias.

The Source70 and Patrol97 packages are prepared, with no new native field result.
Source375 closed before its full recipient read because a five-second wait after
Current publication expired during normal loading; no field request was written.
The shared `tools/rpcs3_load_gate.py` now separates up to120 seconds of ordinary
loading from short experiment deadlines, after an accepted launch is witnessed.
It verifies the owned process/PINE peer, first-person camera and client-scoped
ordinary traffic; full player/source checks still follow separately. The exact
prepared packages and remaining AIObjective, Route and trigger-source obligations
are retained in the
[wind-down handoff](../progress_logs/2026-10-26-visual-semantics/actors/object-source275/wind-down406.json).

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
Conditional `80802a17` stores its all/any operator as a signed byte at payload
`+8`: `005dd100` passes payload `+4` to `00c0d92c`, which reads list `+4`.
Neighboring bytes `+9..+b` remain unresolved. Per-predicate inversion is record
byte `0`, read by `00c0d8dc` (0 direct, 1 negated). Exact code and original-tag
evidence is in
`progress_logs/2026-10-26-visual-semantics/identity/conditional-operator-byte-source-review.json`.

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
through0022fc48 and the actor's AI interface. A failed category/task lookup
returns0 and jumps directly to the generation acknowledgement at0021e9dc..e4.
For a resolved task, it checks the second command hash through0095e320's
performance-interface predicate; a false result leaves the command pending.
For retained Skolas template `80fe78dc`, that predicate's +238/+23c method
resolves through provider `816e246c` to `003b8fec`. It tests cached category,
task (including stored -1 wildcard) and status-hash membership. Its fallback
selects category 3's declared child `808023e6`; the exact template export and
native class registration resolve component `816e2479` to `00cac0d0`.
That child requires an active task entry and membership of the requested hash
in the entry's supplied status list. `PerformanceCommand.State`, also copied
by `PerformanceInitialState.State`, is therefore a requested authored status
hash used as a predicate operand; it does not directly set that list. See the
[concrete receiver](../progress_logs/2026-10-26-visual-semantics/environment/performance-child056/native-source056.json).

Acknowledgement alone proves neither successful task resolution nor visible
animation. The bounded
[State source role](../progress_logs/2026-10-26-visual-semantics/environment/performance-state057/adjudication057.json)
is a task-status predicate before conditional acknowledgement. Actual status
production, satisfaction and pending-command retransmission effects remain
unqualified; acknowledgement changes may still have downstream consequences.
Individual status-string meanings, other categories and argument-pair labels
retain their separate limits.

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
AI definition `80801308` also contains the named value getter array at
`+0x1a0` (`80800927`, 28-byte rows), shared with event-component inputs.
The exporter preserves these **consumer** ordinals separately from the
entity binding's **producer** output ordinal. Malok AI input5 (`boss_phase`,
`ed8750e2`) is wired by entity80d580b7 to expression80d580b9 output1;
its retained scalar is80d580d1. Equality predicate3e/operator4 dispatches
through00239e7c and jump-table012e1250[4] to0023a044. Interface `+0x10` names
fallback graph110; graph1401 belongs to a named input and is not the default.
`00233b98` admits the fallback unless an admitted named-input graph has the
replacement flag. Interface `+0x1c` contains16-byte `80801485` sequence rows:
name hash, unknown word, relative path and resource tag. The exporter preserves
these alongside performance categories.

Fallback graph110 reaches the phase1 branch at node5384 and its phase-two
transition sequence `80d58106` (`fe73c0a9`) at node5386. Its next branch selects
Taken Knight fire-breath `80d55ddc` (`eb9afc50`). Phase2 at node5379 selects
phase-three transition `80d58104` (`0ccd4632`) at node5381. These joins establish
the transition numbering independently of the guide's health thresholds.
The exact Boomer/Axion projectile behavior remains unqualified. See
`captures/ps3/analysis/20261008-strike-inventory/malok-ai-value-contract.json`.

An isolated fixed-boss trial observed Malok's scalar 0→1→0 and matching consumed
route markers 1→2→3 over three 20-second holds, with full body and the same actor
generation held. Root402 accepts enum0/1 as observational only. Discrete blue
attacks preceded treatment; a sustained stream and burning overlay were recorded
after restoration, but the recording omitted the treatment hold. This does not
establish matched visualABA, fire-breath onset, damage element or health gates.
The source-qualified F2 controller prefix is80d576d3/+a64/80800904;80d57644 is its
containing object table. See
`progress_logs/2026-10-26-visual-semantics/actors/malok-phase001/actual-proof114.json`.

A second isolated comparison observed scalar0→2→0 with consumed markers1→2→3
over20/30/20-second holds. One continuous original covers the complete block:
after2, a large upper-body flare is followed by a wispy head plume and cast
posture. The plume persists after input0 restoration. Root412 accepts enum2 as
an observational transition role, without isolated renderer causality, immediate
AI reversal, exact attack/element labels, or natural health-gate policy. All764
qualified samples retain the same full-body boss; disclosed player vitality
assistance was restored before clean closure. See
`progress_logs/2026-10-26-visual-semantics/actors/malok-phase002/actual-proof066.json`.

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


### Entity interface exports and carry sensed-data limit

Native interface lookup uses the entity definition's GUID hash descriptor at
`+0x28`, separate from component serialized views and inheritance.
`tools/package_component_graph.py:entity_interface_exports` follows native
`00284e28` / `002049e0` and preserves the entire encoded contiguous export
range. Echo's charge `80feae9d` and SABER's `80cc27a0` each export interface
`80800568` / GUID `bd097d7a` three times, through pickup, carry and model
components. Their shared view metadata is `80aaf3be`, `80aaf354`, `80aabcc3`.

ObjectSense producer `0021546c` enumerates these exports through wrapper
`00290b64`, method offset `+0x38`. Guarded live bindings resolve the first two
to `0002bb60`, and the third to `0106c940`; all return without producing sensed
data. This path therefore does not expose charge carrier ownership. Neither
an empty attached-effect ID nor the existence of these exports authorizes a
deposit. Compact evidence is in
`captures/ps3/analysis/20261008-strike-inventory/venus/echo-saber-object-sense-exports.json`.

Static negative resource handles require the native signed namespace formula:
`shifted = arithmetic_signed(handle) >> 13`, then
`index = shifted & ((unsigned(shifted) >> 18) | 0x3ff)`.
For example, builtin `8080206f` uses pool 1025, whereas positive runtime handles
use the familiar low 10-bit class-pool index.

The generic sensor predicates `808006d7` and `808006e5` do not add a carrier
lookup. Their registered callbacks `00286bac` and `00286bf4` call the shared
sensor entity resolver `00210a20` with capacities one and 32 respectively.
For a family-4 reference, the resolver calls `002141d8`, which returns the
Object controller's own spawned entity at runtime `+0x2e4`. It does not read
the carried attachment's `8080279b` source field or its linked components.
Using a charge Object reference in either predicate therefore selects the
charge, not the player carrying it. The independently captured registry and
consumer join is in
`captures/ps3/analysis/20261008-strike-inventory/venus/carry-sensor-entity-filters.json`.

### Object attachment-parent feedback

Family4 request `8080063a` asks producer `0021546c` for dynamic value
`80800478`: `HasParent` and `ParentCharacterKey`. The producer reads the bound
entity's attachment parent at `+2c`, sets the boolean for any non-null parent,
then resolves that direct parent through `00136e58`. A player parent supplies
its character runtime key from player-table bytes `+18..1f`; a non-player
parent leaves the key zero. Native detach `00140540` clears `+2c` and unlinks
the child through parent `+34` / sibling `+30`. Live equipped weapons confirmed
this relation to the guardian, whose player key matched its DB runtime key.

The pickup component getter `004d4fdc` reads the same parent while its state
at `+2b0` is nonzero. This is a candidate charge-carrier witness when joined to
an exact authored pickup and generation, not a general claim that all attached
objects are carried charges. Actual charge pickup/drop and wire feedback still
require validation before authorizing deposits. An omitted dynamic value is
distinct from an explicit detached report. The existing bound-death check uses
the value's presence, independently of either attachment field.

Evidence: `captures/ps3/analysis/20261008-strike-inventory/object-parent-sense-contract.json`.

### Exact player sensor filter

`PlayerSensorReferenceFilterPredicate` serializes native `808005f2`: a two-bit
include/remove operation followed by mandatory `808004b1` SensorReference.
The PS3 1.24 descriptor is included in the maintained schema roots. Native
`00286a28` resolves the referenced family12 controller through `002106c0`, then
uses its `+0x130` player handle through `00158b20` to obtain one unit. A missing
player produces no match. This selects a player controller, not any entity
attached to the player; carry authorization must independently validate the
object's attachment report and map its full CharacterKey to that controller.

The independent descriptor vector and offsets are recorded in
`captures/ps3/analysis/20261008-strike-inventory/player-sensor-filter-contract.json`.
This is a constructed codec vector, not evidence of a retail pickup.
