# 2026-10-08 installed-strike inventory and reconstruction preparation

Starting server revision: `e9d970bee63ca290030d7b745cd8e619c2b1cf07`.
This pass is static research and export preparation, with no emulator control,
no gameplay acceptance claims and no Ghidra project mutation.

Read the current notes first, including the newly recovered native encounter
semantics. Joined all338 active PS3 Activity nodes to the existing Bungie public
manifest, filtering the installed nodes before labeling them. The result is
14 distinct strike names across18 scenarios and70 activity aliases. The early
21-row result counted only direct Strike-category activities; it omitted
Nightfall and playlist-child nodes. That distinction matters because the latter
contain the Taken revisions of the three Mars strikes and Winter's Run.

The normalized matrix is tracked at
`captures/ps3/analysis/20261008-strike-inventory/activity-matrix.json`.
It retains exact source hashes, node offsets, selectors, direct requirement
runtime IDs and selected-character source slots. Native scalar values are kept
raw: node+48 is not established as a literal displayed character level.

The descriptor word at+5c equals the formerly Lair-specific `b9d966e7` for all
direct Strike-category nodes. Shared this with the mission-adapter agent so
admission can use typed per-activity metadata. Independent story, cinematic,
social and patrol descriptors have their matching category hashes at the same
offset; no broader field44 ordering is inferred.

Enumerated type80 entries from the registered package view on a3950x, validated
compressed blocks against their recorded SHA1, and parsed scenario-client
structures. Joined scenario metadata names to the activity identifiers. Exact
scenario identities and version-aware guide references are in
`notes/strike-reconstruction.md`.

For this run the bulk extraction resides, ignored/untracked, on a3950x under
`/home/nickgregory/d1-destination-core-20260926/strike-inventory-20261008/`.
The registered package source is the sibling `manifest-packages` directory.
The extraction loop follows structured scenario entries, resource lists, object
tables, indirect placements, configuration tags and squad definitions; it does
not treat raw tag-looking words as behavior edges. Every newly requested block
is checked before decompression. Raw packages/extracts remain untracked.

Current durable understanding and limitations are in the note; implementation
and native acceptance are separate subsequent work.

## October8: shared adapter and first Earth implementation

Exported all18 scenario catalogs, compact runtime catalogs and candidate
metadata. Every target's catalog completed without missing tags. Scenario
metadata now preserves authored phase-array order, raw startup words, registry
membership and controller names in the durable inventory directory. Resource
groups0 and2 both participate in mission-owned placement research; restricting
the graph to group0 omitted important Earth strike encounters.

The shared authored-strike adapter validates the committed scene, service owner,
controller authority/generation, incident ownership and observation epoch before
dispatching typed script events. It reuses existing structured C06, trigger,
interaction and combat decoders. Exact named controllers feed the established
mission publication and checkpoint services. Common JS handles quota clears,
actor observations and transport replacement; each strike retains its own
progression state machine. Generated player-ready and opening-objective effects
are intercepted centrally so startup reaches Playing before the mission selects
its first objective.

Implemented an initial Will of Crota route from original Dark Below guides and
the complete mission graph. The first static pass exposed the need to authorize
the Ghost token on players[0], separately from its object filter. Native door
motion, insertion/spawn choice and exact population/timing remain trial gates,
not asserted recovered behavior. See `notes/earth-strikes.md` for policy limits.

Static review identified shared combat identity between introductory and final
Omnigul. Read-only Ghidra analysis of `00257e88`/`002581e0`, independently checked
against PPC disassembly, recovered the bound and unbound vitality defaults. This
allows a real one-shot final death to be corroborated by matching-generation
zero/nonretired feedback without requiring a prior intermediate health sample.
The durable proof is `captures/ps3/analysis/20261008-strike-inventory/actor-terminal-vitality.json`.
Binary provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The local read-only project was not saved or left locked.

Focused tests passed:
`go test ./v2/internal/bap ./v2/internal/game -run 'TestAuthoredStrike|TestWillOfCrota' -count=1`.
These include the shared adapter's actual startup publication, package/controller
validation, complete scripted defense-to-results flow, premature/future input,
re-entry, Ghost authorization, final-incarnation corroboration, and checkpoint
epoch recovery. No native Will gameplay pass is claimed by these tests.

The following re-entry audit found a shared omission in the three new strikes:
native cohort consumption did not zero retained demand. Added a common durable
cleanup capability and projection, used only after accepted current-generation
quota clear. The sparse zero-demand command retains routing and generation;
old witnesses cannot erase a new cohort. Updated Will, Pits and Nexus through
their owners' coordination. Focused tests cover idempotence, wrong generation,
wrong scene and retained routing. The root agent's independent generated
admission/startup test also passes Will, including combined Ready/Started.

## October8: shared controller contracts and S.A.B.E.R. reconstruction

Corrected the remaining fixed activity-entry allowlist to use the exact admitted
installed Strike definition and its authored entry metadata. The regression
builds admitted entry incidents for the enabled aliases and excludes unregistered
selections. Root ran it on the remote integration copy together with generated
startup tests. Subsequent parent fixes reconcile initial scene readiness and
completed readmission references; those changes are retained in the shared
adapter.

Exported the entity-root80800906 component binding array:44-byte8080054e rows
contain input/output interface views and output ordinals. The exporter preserves
inherited view resources separately from the enclosing component slot. An
independent SABER fixture covers the boss scalar connection and inherited deposit
interface. Eighteen focused Python tests passed; the full extracted set of187
entities decoded15,954 bindings without failures. Framework subsequently added
the distinct writable/native expression indexes, which disprove the initial
assumption that every named expression input can be assigned by actor command.

Read-only Ghidra recovered the native deposit interaction acknowledgement.
Sensed80802021 carries active plus accepted authority revision. Added a typed
accessor and shared script event fields; the regression decodes a real June16
Restoration request and checks sparse omission, malformed values, duplicates,
explicit inactivity and stale authority. Parent ran the ObjectInteraction,
AuthoredStrike, InstalledStrike and Nexus checks remotely successfully. No
native SABER carry/deposit completion is claimed yet.

Centralized the common strike scene constructor states in
`authoredStrikeBaseline`, preserving explicit registries, lifetime and trigger
policy. Will's objective presentation now uses family32 phase3 and authored
family44 navigation points. Their compact extracted evidence is tracked under
`captures/ps3/analysis/20261008-strike-inventory/`. These changes still require
their next native trial.

The current SABER research separates three unresolved gates instead of guessing
them: carry-holder eligibility, coolant destruction versus native entity
disappearance, and the producer of the read-only boss_phase input. Echo Chamber
and Blighted Chalice share the carry/deposit classes; the Venus agent is tracing
the native holder selector so the same predicate can be reused. Native binary
provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Current findings and limitations are in `notes/earth-strikes.md`; durable compact
evidence is `captures/ps3/analysis/20261008-strike-inventory/saber-component-contracts.json`.

The subsequent scalar investigation resolved the boss phase write path. A direct
reference search from the808006f7 interface found001fe500; its only direct
caller is actor authority processing0025697c. PPC disassembly past the VMX
instructions that truncate Ghidra showed two distinct calls for every retained
name/vector: expression setter001fe454, then scalar setter001fe500. The latter's
808003ce lookup/write callbacks map to00c6d3e8/00c6d628. Read-only decompilation
of00256e30 confirms the arguments are applied on each authority update without
a route-counter change. Added the shared ActorArguments command operation and
behavioral regression for phase changes that preserve an existing actor's
generation, routing, unrelated variables, executable commands and passengers.
Shared the same mechanism with the Malok and Echo Chamber lanes. The native
setter contract is solved; encounter phase thresholds still require separate
guide/package evidence.


### Bound object death and reusable deposit witnesses

Read-only native inspection resolved a corroboration path for coolant and other
destructible objects. Getter `0021546c` clears its dynamic values before checking
for a valid, nonremoved entity. It appends requested `80800478` only in that bound
branch, including when the independently computed live/death bit is false.
Authority request `8080063a` is empty; sensed response `80800478` has a mandatory
bool and uint64 whose meanings remain unresolved. Added typed request/response,
strict presence/ambiguity validation, and generation-scoped `boundDead` routing.
No capture payload or arbitrary disappearance is used as a destruction event.

Added `AuthoredStrikeCommon.observeObject` for exact armed interaction revisions
and bound-death observations. It rejects stale scene/connection epochs, object
generations and sequences; distinguishes sparse values from explicit inactive
state; clears old interaction evidence on rearm; and excludes authority active
echoes. Retry and reconnection clear native witnesses. Mission scripts retain
responsibility for earned waves, the current deposit lock and exactly-once
progression. Native terminal-value delivery/coalescing remains a trial gate.

The native binary uses the CA-only manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

### Family22 existing-device controller

Recovered native runtime80803087/definition8080297b through registry
18bfe14+c78, callback table136e2e0. Apply00c8ad34 tests positive/newer int16
revisions and calls device setters005bca7c/005bc92c/005bc9d4. The mandatory
80803217 authority has three float target/int16 revision/bool immediate triples;
80803167 sensed state reports current values and applied int32 revisions.
Further setter inspection confirmed[0,1] clamping and immediate versus
interpolated movement. Added typed DeviceControllerState plus transactional
DeviceTargets merging, with reopen/retry/unrelated-channel/exhaustion tests.
Physical channel polarity remains per-template. This provides the missing
transport for SABER's many authored map-device controllers without recreating
those devices as object spawners.

### Will of Crota native trial preparation

The a7950x strike profile was handed over after Nexus build5 admission and
initial objective evidence was archived. RPCS3 and the isolated server were
stopped before the disposable game database was reset from its baseline and
the existing explicit destination-unlock fixture applied. The distinct RPCN
identity and authentication database were preserved. Client patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Preflight review found Will's doors still reused literal command revisions.
Their initial typed states now remain separate from later `DeviceTargets`
updates, so an open/close/reopen checkpoint sequence retains allocation and
advances the native revision. A production-projection regression verifies the
reopening and an idempotent retry. Native launch waits for the shared
scene-reference correction found during the simultaneous Moon trial.

## Earth lane and Undying Mind addendum

The Earth lane resumed the preserved Will/SABER work and took original/Taken
Undying Mind ownership from the Moon/Mars lane. New Undying game/BAP adapters,
finite population policy and focused tests are now present. Ordinary303 and
Taken/Hunger Pangs297 remain distinct; registration is coordinated separately.
Current contracts are in `notes/undying-mind.md` and
`captures/ps3/analysis/20261008-strike-inventory/undying-mind-contracts.json`.

A bounded native device batch recovered concrete808028ef constructor005ba0a8,
update005bb07c and replication005bb578. Setter005ba408 exclusively routes
physical sequence motion through005e4840/005e4868. Object argument channel2
and family22 controller channel0 map to that same native motion channel;
channel0 in the object argument is not sufficient to open a door. Placement
808028fa+8 is a relative string pointer to the named device group, correcting
an early mistaken interpretation as a numeric device ID. Native provenance
remains `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

Focused `go test ./v2/internal/game ./v2/internal/bap -run
'Test(UndyingMind|WillOfCrota|FallenSaber|Devils)' -count=1` passed. Undying
checks include all declared effect serializers/controller lookups, both
catalogs, fixed actor single allocation, checkpoint generation, original
waves, Taken blight bound death, Hunger Pangs named knight, exact boss death,
ordinary stage re-entry, and stale observations after retry. These are static
acceptance, not native gameplay completion.

Will build3 reproduced a whole-client stall during actual vehicle-bay walking:
all three BAP streams stopped, measured pose/velocity froze, and GDB stacks
showed SPU reservation writer-lock/process_mfc_cmd paths. Its preceding actual
death recovered with an ordinary Square respawn; the later stall was not
claimed as a failed mission wipe. Build4 preserves both LLVM recompilers but
disables Accurate SPU Reservations in addition to the prior RSX reservation
experiment. A fresh ordinary Director launch, first-person movement/jumping,
scoped guarded hops to prior measured ground, proactive bounded player
health/ammo/super assists, and a new continuous Luna visual conversation are
recorded locally. Build4 reached visible Track Omnigul and continues the
Terrestrial approach; defense and strike completion are still unverified.
The experimental configuration must be restored to the archived original
baseline during teardown. No gameplay or completion sensor was written.

Devils' Lair retains its October3 post-cleanup AC full native acceptance and
AD isolated solo Refinery recovery; their exact scope is in
`notes/devils-lair-runtime.md`. This review does not claim Sepiks teleport or
other still unrecovered retail combat policies are implemented.

### Typed strike modifier conversion and projection

Continued the native initializer search through Director function00c3653c,
which visits conditional variable lists and passes specialized declarations to
00c35ce8. Guarded live registration reads joined its globals018df260/018df264
to package classes808041be/80804726. Searching those actual consumer globals
located converter002139dc. It copies byte+4 to runtime activity-tier8080443f
or AI-aggression80804616; both descriptors are signed-byte values with two wire
bits and bias1. Byte+5 is independently read by Director00c35ce8, so it is not
padding or part of a packed integer value. Its final semantic name remains open.

Native merge00e49ab8, through wrapper002863e4, preserves an existing key's slot
and replaces its typed value, appending otherwise. The generated installed
catalog now includes each node's ordered additional variable resources and the
normalized typed declarations. Shared admission applies those lists after the
node's base initializer. The generator rejects unknown schemas, out-of-range
values and nonzero conditional record fields. Absent ffffffff resource entries
remain no-ops. This does not implement a rotating Nightfall skull schedule.

The integer and two enum codecs were added to both the hand-written activity
value projection and the maintained structural schema roots. Tests compare all
16 package initializer lists, exercise quest faction/tier behavior and keyed
replacement without shared mutation, and check signed boundary/truncation/range
behavior against independent native-descriptor wire fixtures. Focused BAP tests
passed2.271s. Future ordinary Sunless/Shield/SABER/Chalice native trials must use
the updated binary because their installed nodes also contain extra variables.

Durable native joins are in
`captures/ps3/analysis/20261008-strike-inventory/initializer-conversion.json`.
Static ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No activity variables or gameplay memory were written during this RE.

### Earth continuation: Warsat deployment and repeated approach stall

Fallen SABER now arms the Warsat object `3e36929d:4:121` only upon arrival and waits for its current inactive-authority `80802021` interaction acknowledgement before the first wave or occupancy download. Its installed entity `80cc25d6` includes generic interaction `80aa856c`; the intrinsic predicate list has zero entries. This Ghost deployment does not authorize the carried-charge socket. Tests reject early ring samples, old attempt revisions, and server-owned active values. Native Ghost prompt/deployment remains unverified. The exact static record is in `captures/ps3/analysis/20261008-strike-inventory/saber-component-contracts.json`.

Will build4, with both LLVM recompilers and the bounded RSX/SPU reservation switches disabled, again stopped all client streams before entering Terrestrial Complex. The frozen airborne pose was approximately `(-607.04, -240.08, 63.10)`. A symbolized native backtrace again showed `vm::writer_lock` under SPU `do_putllc` / `process_mfc_cmd`; no defense or completion was counted. Original emulator configuration was restored before the next trial. Compact stream evidence is in `captures/rpcs3/analysis/20261008-strike-trials/will-build4-stall-streams.json`; grounded pre-stall travel is preserved in `will-approach-travel.json` beside it and `tools/input_examples/routes/will_of_crota_approach_travel.json`. These paths prove travel only. The next trial uses one authored player-spawn candidate beyond the crossing, guarded from a fresh grounded player; it does not bypass the mandatory defense.

Will build5 launched ordinary level16 from the Director with the original emulator configuration. A guarded authored map9 player-spawn request to `(-577.2549, -294.6440, 61.2071)` took effect but failed immediate post-write physics verification during native collision correction. It was not retried. Fresh read-only ownership/physics checks found the same player stationary on visible floor at `(-598.0483, -276.9543, 60.8138)`. The visual driver then made real jumps and ordinary walking through a doorway/passage. At `(-602.59, -264.41, 61.63)` a native LOADING indicator appeared and all three new client streams ceased; primary/world still reported index88. No Terrestrial defense, completion or rewards were counted. Compact stream evidence is `captures/rpcs3/analysis/20261008-strike-trials/will-build5-stall-streams.json`. The a7950x client/server and owned assists were stopped and the host released to Venus for other ordinary strikes. Account/DB state and safe SQLite trial backups were retained.
