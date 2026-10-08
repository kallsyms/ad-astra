# Static encounter semantics — October8,2026

Objective: recover the authored expression, event, placement, performance and
damage relationships needed to reconstruct Crota's End and Devil's Lair from
registered packages and native code, without new gameplay observations. External
guides may define intended encounter policy; they are not evidence for protocol
field meanings. Existing live findings are comparison evidence, not discovery
requirements for the new technique.

Work queue:

- [ ] Decode expression VM instructions, program layouts, inputs and outputs.
- [ ] Join event triggers/actions to pattern bindings and target contexts.
- [ ] Resolve component inheritance, placement arguments and overrides.
- [ ] Recover performance task/state dispatch and controller relationships.
- [ ] Complete static damage/death gate paths with independent mission examples.
- [ ] Export inspectable semantic chains for both Crota and Devil's Lair.
- [ ] Validate against independent package fixtures and document static limits.

The Ghidra MCP discovery reported no running instance. Analysis uses the existing
read-only headless `destiny` project / `EBOOT.1.24.elf`, with established isolated
Java scripts and analysis-only register-save normalization. No RPCS3 run, guest
write, server change, commit or push is part of this research setup.

## First static decoding pass

Recovered the complete63-entry VM dispatch address table at012e2fb0 and
instruction framing in00266470. Added an explicit instruction/symbolic-expression
module, used by the encounter exporter. It supports every opcode occurring in
all71 nonempty channel programs currently extracted across both datasets:
Crota26 components/287 channels/37 programs; Devil's Lair20 components/170
channels/34 programs. This does not claim all63 arithmetic handlers are named.
Unsupported operations remain opaque and stop symbolic evaluation. Empty
programs write nothing; native evaluator indices are kept distinct.

The shared contextual evaluator00c0be88 binds at most eight named float4 inputs
from the current target or context actor8/c, then invokes the same VM. Expression
predicate005de240 evaluates both operands and compares lane0. Equality uses
absolute tolerance0.001 (native float0.0010000000474974513); mode3 is >=.
Darkness's bytecode independently reproduces max(0, value-1) and min(10, value+1),
and its comparisons with1 and10. Diagnostic strings are exported as evidence,
never evaluated as code. Preview arithmetic is mathematical, not PPU rounding
parity. Behavior tests cover the authored clamps and malformed/unknown bytecode.

Native action registration is0057cea0 calling00285d68, not00285d7c (an interior
instruction mistaken for a function in earlier analysis). Its21 registrations
link runtime type globals, vtables, OPDs, and handlers. Predicate registration
at0057f548 uses00c0d7c0.00c0d82c is the generic single-predicate dispatcher and
00c0d92c the all/any list evaluator, not specific player/effect predicates.
The decompiler loses Cell vector load-left/load-right instructions; follow
individual instructions and source registers rather than trusting resulting
zero-valued pseudocode. Both Ghidra and Capstone currently miss these opcodes.

Added typed trigger/sustained/one-shot event graph parsing. It accepts73 Crota
and27 Devil's Lair extracted event components without errors. Namespace and
bounds validation prevents confusing trigger indices with action indices.
Crota8108e4cb reconstructs range trigger0 -> sequential trigger1 -> sustained0
(4.5 seconds) -> impulse8108e520 -> pattern8108e5b5. One-shot kind42/schema80800445
holds the pattern reference at+24; kind24/schema80802402 holds an impulse there.
Other payloads remain explicitly unresolved. Inputs retain named channel/getter
identity. This is package analysis, with no new gameplay observations.

Devil's Lair's scoped catalog is80cb80a8. Its boss squad80cb93b3 selects entity
80cb9a2d in each candidate tier. Extracted its51 component references from the
registered manifest view. Sepiks damage80cb9a54 has a ordinary-damage body,
no shield sections, and one once-only descending-zero response requesting death.
Its response also includes five80802894 actions still to decode; death flagbit1
is also unresolved. These are useful independent comparisons with Crota's
sword-only body, shield priority and upward recovery response.

Remaining active work: finish the native pattern-container and dispatch links,
performance graph invocation, component/placement joins, and independent
mechanic contracts for both missions. Do not treat this interim pass as a claim
that complete original server scripts have been recovered.

## October 8 addendum: native index, placement joins and independent strike gates

The native executable contains the missing schema bridge: a GUID-sorted index
at010a8140 with14,621 eight-byte entries. Entry-relative pointers and bank/index
pairs recover every schema's GUID, parent, native size and flags. All parents
resolve and no ancestry cycles exist. This corrected an important false shortcut:
component definition+8 names its runtime type, not a superclass. Added a guarded
ELF reader and independent sparse descriptor fixtures. Static class registry
pairs then connect GUIDs to class objects, globals, callback registrations and
native consumers, without searching for8080 literals in code.

Decoded placement+78 as an ordered relative linked list, with argument node+4
selecting an entity component ordinal.001f7724 copies/selects the component
initializer;001f8560 inserts arguments.80801333 derives from80801354 and supplies
AI identity hashes;0021f284 establishes fallback to the base identity and then
successive fallback for remaining names.80802b15 supplies named slot/choice pairs;
004a742c validates choices and applies defaults.808003de supplies a player spawn
table. The encounter exporter preserves candidate tiers/arguments and checks
initializer ancestry when metadata and referenced components are available.
Missing components remain missing. Shared collectible/public-world exporters use
the same placement parser while preserving their compact output schemas. Their
synthetic candidate fixture was expanded to valid full placement records.

The range-event input is payload+38, not+28.001efbb0 and001efc78/90 establish the
inclusive lane0 interval and entry latch. Crota's shield recovery resource gives
the sequence and4.5-second delay independently of gameplay. Relic callbacks were
mapped through runtime class80802ab9's native registration: register/unregister,
active-owner check, typed binding dispatch and pattern execution with owner/actor
context. Exact names of the two key fields remain unknown; matching8b87fa8a alone
still does not justify naming a callback "pickup".

Family40's command is installed in actor AI+48/+4c.0021e4e0 translates a fresh
generation into inputs83/84 under categoryafb11a12;0021e730 resolves category/task,
checks the second hash through the performance interface predicate and only then
acknowledges generation. This joins Crota's graph96 actions to the performance
mechanism. It remains distinct from named ActorToggle inputs used for graph
admission. Sepiks's interface independently contains the same category. Full
compiled AI opcode coverage was not claimed from float4-expression coverage.

Extracted Sepiks's body/death responses and the Walker's46 component references.
Walker80ccb8f9 has six once-only leg-zero responses8080245d, each subtracting17
percentage points from body6dfe676d.00442468/00442330 prove the subtraction/clamp;
body zero has its own death response. Sepiks80cb9a54 has ordinary body damage,
no native shield sections, one once-only zero death response and five80802894
spawn responses.0043d3c0 creates the response entities at owner/bone transforms.
External holders remain a separate protection mechanism.

A provisional interpretation of004319b8 as a protection gate was rejected after
following its writer.0043b620 marks death via0043e020;004319b8 tests the already-dead
bitmap.80802375 bit0 is therefore a death request suppressed on an already-dead
owner, not unconditional force-death and not newly found invulnerability.
The exporter now says request_death/suppress_if_already_dead. Other flags retain
unknown labels. Leg destruction, actor death, visual cleanup and mission rewards
remain different events.

The expanded strike extracts exposed VM opcode15 in Walker channel54. Handler
00266ef4 uses vandc with the80000000 sign mask loaded from002663f4: absolute value.
After decoding it, all97 nonempty channel programs in the available combined
extracts translate symbolically: Crota37/287 channels/26 components, Lair60/240
channels/21 components. All106 event components decode structurally (73/33).
Preview math is not PPU bit parity, and this is not all installed-content coverage.

### Durable output and validation

- Current technique and per-encounter reconstruction matrix:
  `notes/encounter-native-semantics.md`, linked from the revised workflow note.
- Small reproducible semantic evidence, source hashes, native consumer addresses,
  type ancestry and coverage:
  `captures/ps3/analysis/20261008-static-encounter-semantics/`.
- Independent package/native fixtures and behavioral tests for Darkness clamps,
  Walker body transfer, Sepiks specialization/death, shield scheduling, malformed
  pointers, namespaces, inheritance and unknown expressions.
- 40 package tests plus2 public-world tests pass. Python compilation and
  `git diff --check` pass. Crota export:475 controllers/1004 definitions/212
  unresolved references. Cosmodrome/Lair export:2190/2925/926. The latter includes
  other destination activities; neither unresolved count is a claim of full
  semantic decoding. Missing explicit dependencies and depth limits stay visible.
- No server behavior changes, gameplay run, guest memory write, commit or push.
  Existing large dirty worktree preserved. Bulk Ghidra output stays ignored.

Research queue disposition for this pass:

- [x] VM framing, bindings and every operation used by available encounter programs.
- [x] Event scheduling/pattern execution and native context paths.
- [x] Actual component inheritance and per-placement argument selection/fallback.
- [x] Performance generation/task/interface dispatch and graph admission joins.
- [x] Native damage/death chains with Crota, Sepiks and Walker contrasts.
- [x] Exported inspectable mechanism chains for both missions.
- [x] Independent fixture validation and documented static reconstruction limits.

This is an understanding of how to reconstruct the native mechanisms and author
mission policy statically, not recovery of the original remote server script.
Remaining semantic labels include some message keys, performance status/pair
names, spatial-query filter/ranking meanings and damage response flag/filter bits.
The complete compiled AI predicate language is separate and only selected chains
are decoded. Guide-derived server cadence/population, retail Sepiks teleport
policy and navigation acceptance cannot be proved by available interface names.
Existing successful mission runs are not promoted to proof of those policies.
Future implementation should use the documented contracts and test reset, stale
reports, actor reuse and multi-player transitions before targeted acceptance.
