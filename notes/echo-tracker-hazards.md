# Echo Tracker volume defaults

Tracker's authored map-volume setup requests creation of all 35 volumes when
context index 25 loads. This includes the 31 entities with the added contact
component and four query/spawn entities. Every row selects context 25 and has
its creation byte set to 1. Native `00158f30` tests that byte and calls
`00158e34`; creation retains an entity handle and is inert while that handle is
already present. `00159364` removes the entity and clears both retained handle
words. These defaults are independent of Family30 controller source validity.

The [default-lifetime contract](../captures/ps3/analysis/20261009-echo-initial-harpy-review/tracker-volume-default-lifetime.json)
retains the exact rows, runtime registration, method OPDs and native spans.
Its [native excerpts](../captures/ps3/analysis/20261009-echo-initial-harpy-review/tracker-volume-default-lifetime-native.txt)
show the constructor and context setup. This proves creation requests, rather
than successful current allocation or contact membership for every volume.
The containing high-level scene callback schedule remains unassigned.

All 29 authored Family30 controllers have no initial-state block. Their encoded
Family30 references identify their own slots; they do not assign a Family58
source. A scan limited to 421 already-cached Tracker resources found no
additional encoded Family30 reference. Matching controller/volume names do not
prove a source binding. The shared shape source `80feaa57/827e41f8` is a Havok
packfile. The value 32 at the start of the shape initializer is the next linked
initializer offset, not an activation flag.

The [native baseline contract](../captures/ps3/analysis/20261009-echo-initial-harpy-review/tracker-hazard-baseline-contract.json)
separately proves that Family30 validates its source before creating or removing
a Family58 entity. The observed null-source operation 0 therefore removes
nothing. The added contact component initializes mode 0, registers a contact
node and can queue empty message `80800f3f` for an active AI/player target. Its
terminal receiver and each live volume's contact membership remain unproved.

[Prima's guide](https://primagames.com/news/destiny-taken-king-echo-chamber-strike-find-relics-beat-restorative-mind)
requires the initial Harpy fight and describes later arena rotation, but gives
no controller keys or safe-sector schedule. It describes initial immunity;
[Twinfinite's guide](https://twinfinite.net/general/destiny-ttk-how-to-unlock-and-beat-echo-chamber-strike/)
describes a brief initial damage opportunity and moving hologram walls. That
timing conflict remains explicit. Neither establishes when individual radial
volumes should be suppressed, created or rotated.

The separately reviewed kv80 removal build is an isolated diagnostic. A positive
result can qualify that exact entity's contribution to the observed death; it
does not establish a retail policy for every sector. Initial Harpy cleanup is
not accepted as a fight. The native defaults alone do not recover the required
retail suppression schedule.

The [isolated kv80 comparison](../captures/rpcs3/analysis/20261009-echo-kv80-causality/contact-comparison.json)
retains a delivered Family30 source `9a907e17:58:294` with operation 0. A
guarded post-death census of the exact map runtime finds kv80's retained entity
and allocation words empty; the other 34 volume slots retain handles. These
slots have a **20-byte** stride. The
[slot contract](../captures/rpcs3/analysis/20261009-echo-kv80-causality/retained-slot-contract.json)
grounds the activity registry's provider bank and exact authored row identity.
Retained handles alone do not establish live contact-manager membership.

The original one-second forward move still caused a death. Its reported context
lies 0.278 m outside adjacent kv90, so point exclusion does not exclude body
contact. A later 0.12-second backward input on the qualified plinth moved the
same owned player about 0.099 m deeper into kv80 and survived, with kv80 empty
before and after. The earlier slot state, actual capsule dimensions and death
foot position were not sampled. This supports an interior-versus-boundary
discriminator; it does not establish the retail sector schedule or qualify the
initial Harpy fight, capacitor delivery or boss damage.

The production `initial-safe-arena` reconstruction explicitly binds the 29
named arena controllers to the 27 radial volumes, center and stairs, then sends
typed removal operations. Tracker initialization and opening-fight admission
both apply this policy; initial-capacitor availability and boss reentry retain
it. The independent fall-pit 284, transition 285 and four query/spawn volumes
remain under their authored defaults. No phase restores all radial primitives
around the player. This implements a safe opening required by the guides; the
exact retail moving-wall and sector schedule remains unfinished. Static serving
and checkpoint tests are separate from native fight, pickup and boss acceptance.
The [production build receipt](../captures/rpcs3/analysis/20261009-echo-initial-safe-arena/README.md)
keeps this policy separate from the
[later-deposit remover diagnostic](../captures/rpcs3/analysis/20261009-echo-initial-safe-remover-diagnostic/README.md).
The [wall source review](../captures/rpcs3/analysis/20261009-echo-sector-policy-review/README.md)
joins both wall spawners to their physical controllers, but leaves motion-angle
and contact-sector coupling unassigned. A deposit leaves the player at the old
socket, so a future sector transition must also preserve that player's path to
the next pickup.

Ordinary Echo12 now has an assisted core completion pass on diagnostic06b4:
the safe opening admitted eight actual Harpy kills, pickup and summon, then
real later deliveries and finite commands admitted rifle BODY damage and the
boss terminal. [Completion, rewards and manual Orbit](../captures/rpcs3/analysis/20261010-echo-finite-remover-native/completion-results-rewards-orbit.json)
remain separate from retail hazard parity. All29 arena removals stayed in force;
wall45/46 remained unbound after real shots reached roughly0.619 and0.306 BODY
fractions, with no retreat or add wave credited. These were measurement points,
not recovered retail phase gates. The remaining wall/phase policy must establish
actual spawn, motion and safe sector transitions before reintroducing hazards.

The [wall motion boundary](../captures/ps3/analysis/20261010-echo-wall-motion-review/README.md)
now retains the named animation resources and exact interpolation helpers.
Both walls select a 60-second interpolation duration; the recovered path stops
at its target rather than reversing it. All three clips have zero timeline
event records. Profile callbacks are self-component event outputs, not null
resource references, so external listeners remain a separate question.
Compressed bone poses and target-to-world-angle mapping are still unresolved.
Boss BODY0 has only a zero-health response; observed two-thirds and one-third
crossings are not authored response thresholds. No wall activation or hazard
restoration follows from this static boundary.

The [callback addendum](../captures/ps3/analysis/20261010-echo-wall-callback-review/README.md)
now follows the positive-range events to three audio-class resources and two
opaque descriptors. No decoded action sets a wall target or boss phase; the
opaque consumers and external listeners remain unjoined. The
[mechanics proposal](../captures/ps3/analysis/20261010-echo-wall-callback-review/phase-policy-proposal.md)
records exact unused add cohorts and a bounded isolated wall-allocation test.
Wall allocation, safe movement, party clearance and later phase scheduling
remain separate qualification steps. The safe29 removal policy stays in force.

The [optional reinforcement change](../captures/ps3/analysis/20261010-echo-optional-adds/README.md)
adds a small reconstructed Goblin wave at earned boss summon and one selected
wave at each current owned pickup/accepted delivery. Attempt/cycle/route markers
survive observation restart and reentry; optional quotas gate neither the next
capacitor nor terminal completion. Raw authored candidates/routes and actual
adapter publication/retry tests qualify the source. Echo17's
[recurring support receipt](../captures/rpcs3/analysis/20261010-echo17-recurring-support-native/receipt.json)
now records actual route0 pickup and delivery Goblins, real primary kills,
fresh native generation1/quota1 retirement and stats13→15 with zero deaths.
Actual pickup/drop/regrasp and Place Relic delivery advanced cycle3→4/route1;
cleared support was retained. Player assistance and known guarded endpoint
travel are disclosed; no enemy vitality writes were used.

The [allocation/default review](../captures/rpcs3/analysis/20261010-echo16-wall-allocation/review.json)
and [single endpoint review](../captures/rpcs3/analysis/20261010-echo17-wall45-endpoint-native/review.json)
separately qualify both wall allocations and wall45's normalized target1
interpolation while wall46 stays0. Current evaluated bone1/body transforms
agree within0.1 mm and separate the two current hulls from the used pickup,
socket and plinth endpoints; this is not connecting-floor or moving-wall
safety. All29 removals, independent fallpit/transition and finite-window policy
remain unchanged. A same-wall endpoint0 baseline and measured in-flight body
series are the next targeted comparison. Continuous retail rotation, safe
sector/party transitions, boss retreat and final cover behavior remain open.
