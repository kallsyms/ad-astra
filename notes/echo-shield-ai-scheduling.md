# Echo Chamber intrinsic-shield scheduling

The Restorative Mind's native shield removal depends on active AI states, not
only the server's named invulnerability holder or an empty boss-phase branch.
This is a static PS3 1.24 contract; arena damage and repeat-deposit behavior still
require a native trial. The complete resource hashes, selected records and
consumer addresses are in
`captures/ps3/analysis/20261008-strike-inventory/venus/echo-shield-ai-scheduling-contract.json`.
Small native excerpts are beside it in `echo-shield-ai-native-consumers.txt`.

`80feab58` selects compiled AI `80ffb427` with fallback graph107. Native
`002332cc` assigns slots by visiting the current node, then its child, then its
sibling. Graph107 expands to64 runtime instances from63 authored nodes:
authored node5890 appears at distinct slots54 and58. These references are not
`root_node + local_slot`. `tools/package_compiled_ai.py` reproduces the traversal,
checks descriptor bounds and cycles, and preserves repeated instances. Its
independent fixture is `tools/tests/fixtures/echo-compiled-ai-slice.json`.

Native predicate `0d` in `002346bc` consumes exactly one argument-pool word. It
maps a graph-local slot through runtime `+0x1608`, then tests that node's active
bit at runtime `+0x15e4`. It does not test the node's child. Echo leaves468,456
and436 therefore refer to slots55,52 and51, respectively. The neighboring
argument-pool words, including floats35/40 beside leaf456, are not operands.
The slots join authored nodes5891/state3206,5888/state3203 and5887/state3202.

Node5843/state3180, the shield-remover node at slot1, has admission condition
4115: `!active(55) && !active(52) && !active(51)`. Its exit condition4117 is
`deadline0b(0.5,0.5,clock0) && (active(55) || active(52))`. Shield application
state3184 admits on `active(55) || active(52)`.

Predicate `0b` consumes three operands: dynamic float minimum/maximum seconds
and a graph-local clock slot. `00232ec8` samples the interval, converts seconds
to ticks through `0012fccc`, stores a deadline and tests `deadline <= now`.
The reset check uses the node's **exit tick**, not its entry tick: callers pass
the node's `+0x108` view and this consumer reads `param2 +4` (`+0x10c`). It also
resets when its previous evaluation predates the AI reset epoch. The half-second
predicate belongs to the remover's exit condition; it does not establish the
retail deposit damage-window duration.

State3203 at slot52 has a necessary admission gate `boss_phase >=1` plus
additional combat predicates. Its only authored exit condition4160 is
`active(51)`. Gaze state3202 at slot51 admits only when slot53 is active,
slot51 has been inactive for more than5 seconds, and scalar AI input7 equals1.
Its own exit condition4158 contains a5-second deadline. Native elapsed consumer
`10` returns elapsed time since exit while the referenced node is inactive and
`-1` while it is active; the null-node fallback alone is `FLT_MAX`. Parent or
graph lifecycle control may also stop states, but a retail use of that path has
not been proved here.

Scalar input7's hash `414b0bff` joins its authored `8080077d` getter in
`80feab2e` to entity `80feab12`'s `80800927` binding, expression `808005ab` output54 in
`80feab23`, and writable slot6 under scope hash `811c9dc5`. The expression
channel has empty bytecode, constants and input dependencies, native evaluator0
and no stores. Its serialized retained vector at resource offset `0xd90` and
output54 vector at `0xc50` are both zero. Initial state `808008d2` has zero named
overrides. Initializer `001ff70c` applies those overrides through writable-name
lookup and setter. Registry row `018993c8` joins expression class `80800594` to
the twelve method records starting at `012e80b0`; `0028f300` fills the class
identity. Generic runtime construction and callback dispatch remain unjoined,
so this is an authored default rather than an observed live value.

Native `002000a0` reads a channel's writable slot, loads the retained float4
vector and stores its output vector. The existing `ActorArgumentCommand` key8
path and retained `ActorRouteState.Arguments` path both reach `001fe454` and
`001fe344`. Thus the typed name `414b0bff` with float4 first lane1.0 is a real
consumer control for gaze admission. The retail writer and deposit schedule
remain unrecovered. Holding this input at0 disables gaze admission and can
block state3203's only authored exit. It is not a proved removal control.

State3206 at slot55 has no boss-phase condition. One necessary gate is the
negation of named input `25c97cfc`, interface input10 selecting graph7256.
Predicate `06` resolves this name through the compiled name pool and tests the
interface admission bitmap at runtime `+0x1d48`; it is not a scalar getter.
The name's gameplay meaning and several other combat predicates remain
unclassified. `00237718` computes the admission bitmap from a merged named-hash
set built by `0023208c`. Actor key7 toggles alter one source of that set. Retained
actor route state also supplies a six-hash set: `0025697c` copies it to actor
`+0x9e0`, returned by `0025880c`. Another source is gated on the actor route
iterator having a pending entry (`00258a1c` / `00287da8`); this getter returns a
boolean, not the added hash. A changed
mask rebuilds graph runtime state through `00233b98`/`00233adc`. Graph7256's
descriptor byte1 equals3; fallback is suppressed only when this byte equals1,
so graph107 remains admitted. Automatic actor/squad/context producers and
attachment cleanup on rebuild still need a join. Its exit condition includes
several combat alternatives and a gated7200-second deadline, so a short bounded
exit is not established.

State3180's `4d:27` action is in the sustained bucket, proved by collector
`00233ef0` and the separate entry/exit collectors. Native parameter consumer
`002378e0` resolves bank field `0x7c + opcode*8`, a typed `80804567` array of
signed relative pointers. Parameter27 points to `808012db` payload
`ffffffff9d6e81b6`; the second word joins interface sequence `80feac3c`,
`ultra_harpy_shield_remover`. Queue dispatch `00254344` deduplicates or enqueues
the action. Actor update `003b0af0` compares the AI action revision, performs a
persistent-action diff and drains the separate one-shot queue. Its apply/remove
callbacks `003b656c` and `003b799c` route opcode `4d` to subsystem9, whose
dispatchers are `0058398c` and `005845d8`. The apply consumer resolves the
`808012db` payload through `002558e8`. A first word of `ffffffff` selects lookup
by the second-word sequence hash in the actor's AI interface; a nonnegative
first word selects an indexed squad sequence. Echo uses the named lookup.
Both shield sequences have interface type0, which starts directly through
`00583810` / `0058357c`. Eight sequence slots retain the selected sequence hash
and a persistent flag; missing actions call `00584464` to find and reset the
matching slot.

A separate conditional path accepts the hash-only actor command, wire selector2
and native key1. Predicate `61` consumes one expected-key word and tests the
current retained command key through `0023c200` / `002589f8` / `00288528`.
Echo state83 admits key1 and exits when that test becomes false; its sustained
action `3f` obtains the command payload hash through the command's virtual
getter. This action occurs in interface graphs1354 (`cbfdca32`) and901
(`4cbdad99`), which suppress fallback107 and contain no shield `4d` actions.
Graph899 (`7eee3a67`) has no `3f` action. The pending-command admission path
selects graph1354 through Echo's normal actor definition and initialized AI
globals; it does not require a forced named-graph or boss-phase command.

The actor `3f` consumer resolves that hash against the squad or AI interface
sequence table and calls `00583810` in mode `1e`. The descriptor supplies its
hash at `+0`, type byte at `+4` and sequence resource at `+0xc`. Mode `1e` queues
a native `80802568` request rather than starting the sequence immediately.
Queue consumer `00584fb8` creates an actor action context; virtual method
`00539c70` starts the queued sequence through `0058357c`. Opcode lookup
`0038585c` selects table `01899d28[1e]`, whose interface constructor installs
that method's vtable; generic action start `00376750` invokes its start slot.
Queue guard `002874a8` tests the opcode's active bit in actor route state at
`+0x230 +4*opcode`. Native action callback `003b568c` sets it on state0 and clears
it on state2 through `002874ec`. State0 also marks the opcode in subsystem
`+0xaf0`; the queue drops a marked persistent request, preventing duplicate
delivery after start. Runtime delivery and repeated-command behavior still need
validation.

Automatic admission `0023208c` tests whether a retained command is pending and
inserts processing-runtime `+0x20`. A sentinel value falls back to AI globals
`+0xa8`. Wrapper `0021ee2c` passes its embedded runtime at `+0x20` to `0021f9dc`,
then `0015bbd0` and `0021b53c`. The latter copies definition `+0xb4` to processing
runtime `+0x20`. Echo's embedded definition in `80feab2e` at `0xeac` supplies
sentinel `811c9dc5` at `0xf60`. Getter `0015a7fc` returns loaded AI globals or
default object `01a1df68`. Normal initializer `0015a534` writes `cbfdca32` to
default `+0xa8`; the earlier static constructor's sentinel is overwritten.
A loaded globals resource can override this default. Echo11 independently
qualified the loaded `816564a9` resource and its live `+0xa8=cbfdca32`, matching
graph1354. The separate processing object, current actor route and retained
command were also qualified; the wrapper's `+0x40` is metadata, not the pending
graph selector. See
`captures/rpcs3/analysis/20261009-echo-remover-execution-audit/native-processing-and-retained-command.json`.

With value `ActorEmptyValue{Schema:0x808007b3}`, native value-key0, command expiry
`0028817c` uses the hash command's virtual `+0x28` duration15.0, converted to
ticks, added to command-context `+8`. Constructor `002879e4` initializes that
tick. Callback `00287dc8` can refresh it; its only direct caller in this ELF is
`002574f8`, gated by a newly active activity bubble (`0020f858` / `001d8e5c`).
Advancement also requires the byte at the second argument's `+0xc` to be zero.
The cursor advances through `00288048`, and an empty iterator removes the
pending-command admission source. This is a native command timeout, not a
proved15-second deposit damage window. Graph retirement, intrinsic shield
reapplication and gameplay time under loading or pause still need observation.
When sustained `3f` disappears, removal dispatcher `005845d8` resolves its
retained descriptor, passes the sequence hash to `00584464`, then clears the
retained handle and offset. This stops the matching sequence slot. It does not
itself establish shield reapplication after the remover effect has run.

Echo11 emitted the exact one-entry hash/empty command at two genuine combat
deposits, with revisions1 and2 and cursor0. The named priority99 holder was null
throughout each server window. Native C06 acknowledged each revision, then
reported cursor1 only1.120 and1.405 seconds after publication. A later guarded
read retained the same hash, revision2 and index1/count1. A subsequent corrected
post-retirement read found the named-input mask clear. These are command receipt and
retirement observations, not sequence or attachment-removal proof. The second
visible Immune attack occurred after this reported retirement. Exact selected
authority records, seven raw C06 bodies and presence distinctions are retained
in
`captures/rpcs3/analysis/20261009-echo-remover-execution-audit/outgoing-authority-and-command-progress.json`.

Graph1354 also contains explicit command-advance actions: state81 emits exit
opcode01 and state84, below hash state83, emits entry opcode13. Both dispatch
through `0021a4e4` → `00e2aa2c` → `0021df48` → `00258908`.
State81 tests the normal completion/timeout predicate5f. State84 requires
`!predicate60`, a one-native-clock-tick gate0c and `!predicate72`; the last
predicate's qualified callback `003b49bc` tests whether the current hash has a
running sequence or a queued sequence request. `00585320` checks eight slots
with `0xf0` stride; `00585398` checks queued opcodes `1e`, `21` or `22` for the
same hash. A false result can follow successful rapid completion as well as a
failure to bind, queue or load. This gives additional retirement paths without
proving which fired in Echo11.

A third genuine deposit was sampled with cursor 0 at revision 3, followed by
cursor 1 after 175 ms. No shot was fired: the release watcher rejected a replaced
socket generation. Its admission probe read the wrong field, processing
`+0x1d48`. Native `0023208c` passes processing `+0x128` to `00237718`, which
reads and writes its view `+0x1d48`; the actual processing mask is `+0x1e70`.
The original raw word remains evidence, but its graph-admission inference is
withdrawn. A corrected current read was clear after retirement and cannot
recover admission during that deposit. The exact tuple for predicate72 selects
interface adapter `809de8c7`, initializer method index `0x4c`; its converted
runtime pair `01856e48/0` joins canonical callback `003b49bc`. A guarded current
clock-rate read returned30, which would make the default15-second duration450
ticks; the observed command context advanced by only three ticks. The actual
historical advancing branch remains unobserved. The
independent native spans and timing correction are retained in
`captures/rpcs3/analysis/20261009-echo-remover-execution-audit/command-admission-base-and-early-retirement.json`.
Further blind deposits are not a discriminator. No command cursor, queue, AI
graph or clock write is justified by these observations.

The source lookup is present: compiled `80ffb427` has35 sorted squad-sequence
rows with no `9d6e81b6`; interface `80feab58` has one matching row at `0x9b0`,
type0 and sequence `80feac3c`. Actor constructor `003b1fac` initializes the action
root's subsystem at `+0x1430`; `0058339c` stores the full source component handle
and full root handle at subsystem `+0/+4`. Echo11's current guarded read matched
`62fac523/51f52007`. Its post-retirement census retained only shield-application
hash `1d3e3511` in a sequence slot. The one current queue entry had opcode `25`.
`00573634` copies only the opcode-specific record size; opcode25's size is12
bytes, so its apparent remover hash/resource at `+0x24/+0x2c` were stale backing
bytes outside the active record. They do not establish a queued remover.
Exact source rows, constructor/callback spans, owner-read hashes and this
correction are in
`captures/rpcs3/analysis/20261009-echo-remover-execution-audit/running-sequence-predicate-and-action-root.json`.

The existing finite duration value, native key2, makes predicate60 true before
its deadline and therefore prevents state84's early advance while preserving
normal expiry. Native value-key1 has no normal timeout and is excluded. The
finite execution and damage qualification below establishes the useful
difference from the rapidly retiring empty value.

Echo12 qualified the same hash through ordinary publication with finite
`ActorQuantizedValue{Code:60}`. The native descriptor `8080046b` has bounds
0..511.75 and eleven bits. Its endpoint-preserving single-precision decoder
produces `0x416e1dc7`, about 14.88227 seconds, for this code; the observed native
rate30 converts it to446 ticks. The corrected graph-admission mask became true,
and the live sequence slot and opcode `1e` request matched hash `9d6e81b6`,
sequence `80feac3c` and the current boss actor. The request and slot cleared
while cursor0 and graph admission remained active. Actual rifle fire inside
that interval reduced BODY from1 to0.99152, and a longer burst reduced it to
0.97754, without prior enemy conditioning. The later stable command observation
retained revision1/cursor1 and a446-tick context advance. Real fire after the
closed window showed Immune with unchanged vitality. Holder restoration overlaps
that observation; native attachment reapplication was not separately read.
The independent receipt and its exact lifetime, guard-stop and assistance limits
are in
`captures/rpcs3/analysis/20261010-echo-finite-remover-native/review.json`.

Production projects the finite command from the existing earned `boss_window`
effect alongside named-holder withdrawal. It requires a true window, current
Tracker boss phase and a positive integral earned cycle. One named20,000ms
reconstruction parameter governs both the bound script deadline and the derived
native value: nearest interior code80 decodes to about19.884714 seconds and597
native ticks at rate30. Quantization and tick rounding account for the small
policy difference; this is not recovered retail timing or clock synchronization.
Initial summon, close, ordinary reentry, observation restart and expiry do not
issue a new command; the normal effect receipt prevents duplicate revision
advances. Lifetime reset and terminal completion fence queued effects. Static
behavior, encoding, expiry and negative-control evidence is in
`captures/rpcs3/analysis/20261010-echo-finite-production/README.md`.
The native code60 qualification remains distinct from this code80 policy.
Moving-wall, retreat and reinforcement behavior is not established by the
vulnerability change.

Reset `002d0658` releases its running sequence handle and removes its owned
group through `00141538`. Activation `002d0814` stores that group after loading
the sequence resource. Whether cancelling the application sequence also removes
the separately attached shield entity `80fead60` remains unjoined. Generic AI
diff callbacks `0021c41c` and `0021c5d4` are a different pair and both no-op for
opcode `4d`; their behavior does not establish actor sequence cleanup.
The downstream remover pattern and effect receiver are already joined in
`echo-native-contracts.json`: identifier `1d3e3511` matches and removes the
attached group through `00141538`.

The attached shield's damage component `80fead96` has priority0 and default
damage scale0. The separate named server holder `ho_boss_invulnerability`
(`80fe7c48`) has priority99. Withdrawing that holder alone does not prove removal
of the intrinsic shield. Nor do phase3/4's empty child branches prove removal
of an existing attachment. A real arena deposit must show the active-state
transition, disappearance of the intrinsic attachment and an actual boss
vitality reduction. Repeated deposits, lost carry and retry must preserve the
gaze exit path and restore shielding. The authored command graph is now an execution-qualified control path for
finite deposit windows. Its exact retail deposit producer, moving-wall schedule,
retreats and reinforcements remain unrecovered.
Forced phase3/4 and input7=0 remain hypotheses.
