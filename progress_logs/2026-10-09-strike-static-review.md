# Authored strike static review, 2026-10-09

Reviewed the thirteen requested strike scripts, their original/Taken/quest
adapters, and shared authored-strike input, checkpoint, carry, population and
terminal mechanics. The large uncommitted rollout tree is intentional. No
emulators, trial hosts, credentials, local Go builds, commits or pushes were
used in this review. Only the coordinator-authorized resolver change and two
new regression files were authored in the production/test lane.

## Fixed checkpoint integration defects

The checkpoint service reads the script's live `scene` and `phase`
(`v2/internal/bap/checkpoint_session.go:103`) and performs an exact scene-key
lookup (`checkpoint_definition.go:120`). Objective labels cannot substitute
for adapter scene IDs. Before the owners' corrections, these policies could
not arm the intended solo retry:

| Factory | Incorrect policy key | Live adapter scene | Affected encounter |
| --- | --- | --- | --- |
| Sunless Cell | `cell` | `crypts` | `cell_intro`, `darkblade` |
| Shield Brothers | `tank` | `hold` | Goliath |
| Shield Brothers | `brothers` | `narthex` | Scan, solo rounds, joint round |
| Echo Chamber | `arena` | `tracker` | Arena, initial charge, boss |

Dread corrected Sunless/Shield; Venus corrected Echo. Current keys are at
`sunless_cell.go:50`, `shield_brothers.go:49` and `:50`, and
`echo_chamber.go:41`. Surveying every other authored factory found no further
scene-key/index mismatch. Sunless Founts has ordinary respawn and deliberately
has no hard-wipe policy; its missing checkpoint entry is not another alias bug.

`v2/internal/bap/authored_strike_checkpoint_binding_test.go` now derives IDs and
slice indices from the actual authored specs, checks all registered activity
aliases and pending SABER/Echo/Chalice factories, and fails uncovered catalogs.
It does not duplicate a per-strike list of expected scene names. Dread also
added full checkpoint-resolution/lifecycle checks through native Current IDs.

## Fixed terminal-witness adapter defect

The original resolver required a native death witness only when distinct actor
controllers reused a combat identity. Unique fixed actors in Nexus, original
and Taken Winter's Run, Summoning Pits, Sunless Cell, Shield Brothers and
original/Taken Dust Palace consequently emitted `requiresDeathWitness=false`.
Several game tests supplied `true` themselves and did not exercise that metadata.

The producer binds an incident's combat name to a currently enabled actor and
attaches its current authority generation (`authored_strike_input.go:242`).
The incident has no allocation generation. Its event uses the current scene and
observation epochs. `scripts/authored_strike.js:191` accepts a terminal incident
alone when the witness flag is false. A direct Node harness against the current
Nexus/Winter/Shield sources reproduced completion after a current-generation,
nonretired full-vitality sample followed by an adapter-shaped false-flag kill.
A delayed prior-incarnation incident is therefore a lifetime risk; no native
delayed-packet reproduction is claimed.

The authorized correction in `authored_strike.go:112` makes every resolved
family-2 binding with a combat identity require its matching native death
getter. The previous shared-identity-only inference was removed. Family-1 quest
bindings retain their independent terminal-plus-quota semantics.

`authored_strike_terminal_binding_test.go` surveys actual catalog and quest
specs, verifies squad quest admission remains unchanged, and passes a captured
native terminal incident through `authoredStrikeInput` into the real shared
JavaScript mechanics. The test's Nexus controller is independently resolved;
only its test combat identity is adapted to the captured Crota incident.
Healthy vitality, stale-generation zero, retired zero and native full unbound
defaults must not finish; matching nonretired zero finishes once. Dread's
`dreadnaught_terminal_test.go` exercises resolved metadata through full Sunless
and Shield progression.

Formatting is complete. Exact remote Go validation was requested from the
coordinator/Venus owner; it remains pending in this review record.

## Sword quest late-quota integration gap

The legal observation order is an admitted Warden terminal kill, followed by
the boss terminal kill within the configured interval, followed by the
Warden's matching consumed-quota observation. The original script completed
before the last observation and permanently lost the sword-specific credit.
The actual-source Node reproduction completed the strike with only
`sunless.complete` and no Warden credit.

Dread's script correction seals the finite eligible pre-completion kill
generations and scene/observation identities, then admits only their late quota.
Its game tests cover ordering, duplication, stale identity and invalid timing.
Static producer review found a remaining integration barrier:
`sunlessCellSwordQuestEffects` unconditionally appends `wardens_reset` to
`finished` (`sunless_cell.go:132`), zeroing Warden demand. The shared quota
producer rejects all-zero demand before dispatch (`squad_population.go:11` to
`:23`). Consequently a real late quota cannot reach the new script branch.
The JavaScript-only late-quota tests inject positive quota directly.

This was sent to Dread for an owned correction. The regression must project
`finished`, use the resulting current Warden authority with a same-generation
native consumed-quota report, and demonstrate credit through the real producer.
It must preserve immediate ordinary completion, reject new late kills, and
avoid new actor generations or unbounded respawn demand. Broadly weakening
shared zero-demand rejection is unnecessary.

## Required carry loss: confirmed recovery gap, native limits retained

SABER `scripts/fallen_saber.js:125` and Chalice
`scripts/blighted_chalice.js:134` only observe their required pickup and return.
Echo's existing recovery at `scripts/echo_chamber.js:112` is limited to the
active boss charge; southern, northern and initial charges lack that branch.
The shared carry projection withdraws holder/socket authorization when the
pickup is not live and held. It does not replace the pickup. SABER's explicit
pickup restart at `fallen_saber.go:278` occurs only after an earned deposit.

A Node harness reproduced SABER remaining in `carry` without replacement after
a current-generation live pickup followed by a requested bound-death witness.
Native automatic replacement has not been excluded for every pickup, so this
is a confirmed server recovery gap and conditional native softlock, not an
end-to-end gameplay failure claim. Venus owns targeted Echo recovery; root/Earth
own SABER decisions. Chalice remains a corresponding pending case.

Preserve the evidence distinction in
`captures/ps3/analysis/20261008-strike-inventory/object-parent-sense-contract.json`
and the Echo managed-charge retirement capture: exact current-generation
`boundDead` is a destruction witness, while absent initial telemetry or a
transient missing entity is not. A dropped live ball with no parent must never
be replaced merely because holder authority was withdrawn. Regression coverage
should require one replacement for a proven dead active generation, retained
earned gates, rejection of old-generation deposits, and no restart for a live
drop or initial unbound telemetry.

## Deliberate exclusions

Previously known Earth AI attachment, Winter checksum, Sunless Founts/lifecycle,
Heroic reward and Echo intrinsic-shield work was not reported as new. Finite
population counts, grouping and coarse health thresholds are documented
reconstruction policy. Shadow's fresh-health baseline is explicitly documented,
not a newly inferred bug. Physical door polarity, exact retail task predicates,
safe geometry and native pickup replacement still require their owners'
isolated evidence. No speculative wholesale rewrite is proposed.

## Validation and follow-up addendum

Venus ran the exact remote snapshot with manifest SHA-256
`a304d9d76e7476c11b4f383c39d8c9e5471fa083c51d7c7f475a3f81d834cd6d`.
The source manifest was verified before and after the focused BAP/game command.
Both packages passed, with 630 test pass events and no failed tests, including
the resolver, fixed-death, generic checkpoint and Dread terminal regressions.
The compact command/result record is retained in
[the validation JSON](2026-10-09-strike-static-review.validation.json).
This is focused Go validation; normal final whole-tree checks remain the
coordinator's responsibility. No running trial binary was replaced.

Dread subsequently corrected the Sword producer barrier: `finished` preserves
only the existing generation and positive demand of sealed eligible terminal
kills awaiting quota; all other Wardens retire. A matching late quota then
retires that finite demand and credits the quest. The new
`TestSunlessSwordCompletionPreservesOnlyPendingEligibleNativeQuota` projects
completion and passes a real schema-shaped quota through the actual producer
into full production game progression. Dread reports its focused checks pass;
this later change is not included in the 630-pass snapshot claim above.

Bounded carry research found no demonstrated autonomous death-respawn path.
The exact bound-death getter and managed retirement behavior are independently
recorded in `saber-component-contracts.json`, `object-parent-sense-contract.json`
and `venus/managed-carry-retirement-contract.json` beneath
`captures/ps3/analysis/20261008-strike-inventory/`. Echo's actual generation
replacement is in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-managed-charge-retirement.json`.

The safe recovery boundary is an enabled, exact current-generation pickup that
the current phase still requires, with a genuine requested `boundDead` witness
and no earned or accepted pending deposit. Earlier live telemetry from that
same generation is a conservative additional guard. Reset once only, preserving
earned gates. Defer the decision until the complete native C06 batch has been
reconciled: an already-issued valid socket acknowledgement later in that batch
must win before any replacement. Recheck phase and generation at projection.
Generic Echo/SABER deposit activation does not itself consume the charge,
according to `venus/carry-deposit-interaction-contract.json`; the server's
post-acknowledgement lifetime replacement performs consumption. A live drop,
startup without a requested value, transient absence, or an already advancing
delivery cannot establish replacement eligibility. These constraints were sent
to Venus and the coordinator; no carry source change was made by this reviewer.

## Founts bounded static-support addendum

The coordinator delegated a read-only query near `(235,205)`, Z7..11 in
Current0 after Dread proved visible left Wizards and a supported staircase from
authored west spawn `(165.257278,237.545837,4.740487)`. The remaining right
Wizard was observed near `(229.81,208.22,10.08)`. No emulator control or mission
edit occurred in this lane.

The authorized isolated package extraction verified compressed block SHA1
before every dependency read. Of59 base/extra static descriptors,55 have rows
in `8128e0df`; four reference empty roots. Only `8128e069`, row37, intersects
the bounded right-room query. Its identity placement is table `8128e015`
offset5024, initializer `80801aea` at7956, resource field7964. Authored bounds
are `(236.236938,192.726929,3.627398)` through
`(244.295807,205.029236,9.727468)`, joining actual mesh `8129fa02`.

The current `package_static_render.py` rejects that mesh with
`unsupported static position stride or extent`: all three primary streams
report stride4, while the validated decoder accepts8/12. Secondary stream
headers report8/16/20; their presence does not establish that they encode the
documented XYZ profile. The two terrain roots joined by table `8128e019`'s
existing `80801c37`/`trbk` initializers begin at Y255.64 and Y256, outside the
query. No terrain vertex buffers were extracted. This bounded query produced
no qualified upper landing candidate; it does not prove that the floor is
absent. Exact joins, header bytes, hashes, integrity reports and reader failure
are retained in
[the compact query artifact](../captures/rpcs3/analysis/20261008-strike-trials/founts-right-floor-static-query.json).

Gate policy has no dependency on crossing the far-side trigger first.
`sunless_cell.js:170` accepts the three required Wizard squads and invokes
`founts_open` when all are clear; `sunless_cell_population.go:85` closes/opens
the same tower device. The Founts adapter has no `pt_open_door` binding.
The exact logical/physical ID join in
`captures/rpcs3/analysis/20261008-strike-trials/founts-device-origin-joins.json`
places `92fe2532:22:0` at `(281.379456,232.328247,9.878325)`. Known west approach
and right Wizard positions lie west of that origin. This excludes a script
dependency cycle; undecoded door extent and collision prevent a geometric
reachability claim. Dread retains the native traversal/combat proof.

## Cyclops terminal/getter and epoch addendum

The Moon owner's immutable trial5 window was independently decoded using the
native ELF descriptors, with no C06 parse failures. The compact retained
fixture is
`captures/rpcs3/analysis/20261008-strike-trials/undying-cyclops-terminal-getters.json`.
Its source373-row window SHA256 is
`7f620724b3f2dee59a3b74610202678f645ec7d8dd4ca8ef621638247e15c6c0`.
It retains exact selected-request bodies, sparse native fields, event payload
and unknown context fields; no join token is retained.

Cyclops `66dc83e1:2:9` reports generation1 at sequence2. In that same
generation, sequences8/9/10 report body14/9/8 and retired=false. The owned
attacker's native `606/2279/180` report at1791523742.071722 precedes
sequence11 body0/retired=true at1791523742.484616. There is no nonretired zero
in the decoded window. Before bounded positive body preconditioning, actual
rifle fire reduced native health1 to0.93836135; final real rifle fire ended
the native lifetime. This is diagnostic terminal evidence, not a gameplay
completion claim.

Native `00257e88` also publishes default zero after an actor becomes unbound
and retired. `002575f8` can auto-retire an unbound enabled actor, and
`0025774c` performs generic bound-entity release. Consequently retirement or
retired zero alone cannot prove death. The incident's combatant name
`4a7bc317` differs from the current adapter's placement name `19dc003e`;
its native actor+0c/+10 are retained as `2effdae2`/`bffbe674`. Native identity
and special unit-kind event-class producer work is owned independently.
`2279` admission and retired-zero corroboration remain unresolved in this
reviewer's current production change.

A separate confirmed epoch bug was reproduced against the actual shared JS:
`restartObservations` cleared vitality but retained `killReported`, permitting
a later connection's matching zero to reuse an old terminal. The coordinator
authorized clearing both terminal proof fields during observation restart.
`TestAuthoredStrikeObservationRestartDropsTerminalProof` verifies stale-epoch
terminal rejection, fresh getter alone rejection, fresh terminal acceptance
and preservation of the earned boss phase/gate. Gofmt and a direct Node
mechanics reproduction passed; exact remote Go validation is pending the next
coordinated snapshot. No local Go build or emulator control occurred.

The coordinator subsequently approved a narrow contextual fix after the true
trigger entry `00447678` was reconstructed. Its post-application body-class0
pool sum gates `00464164` at exact zero; a separate applied-damage bit admits
the force-kill branch, whose caller policy is not reconstructed. The concise
PPC/getter and true-entry decompiler evidence is
`captures/ps3/analysis/20261008-strike-trials/cyclops-lethal-publication-native.txt`.
A direct static semantic-hash-to-numeric2279 map remains unrecovered.

The authored resolver now validates each fixed actor's normalized member name
against its exact admitted raw candidate roster. Production terminal input
matches both runtime combatant+04 and the Family2 direct-controller/member+10;
the old combatant-only helper was removed. Only the exact captured special
class with its unit-kind flag, zero NPC character context and owned attacker
can use contextual fixed-actor admission. Ordinary player kill statistics
remain unchanged, and Family1 quest terminals retain their separate semantics.

Shared death policy retains one-shot nonretiredzero admission with a matching
terminal. Coalesced retiredzero additionally requires a prior intermediate
live bound witness in the same generation and observation epoch. Both arrival
orders are accepted. Real retirement/defaultzero without terminal, unbound
startup, foreign identities, ambiguous actors, stale getters, generation
changes and observation restarts are rejected by the new immutable-fixture
regression. Direct Node verification against the actual shared JS passed;
gofmt/diff review passed. Exact remote Go integration remains pending this
latest coordinated snapshot.

### Contextual retirement correction and remaining allocation gap

The first combined remote full BAP/game snapshot exposed a policy scope error:
shared `actorDead` accepted prior-bound retiredzero after every ordinary
`killReported`. Existing cleanup-zero, Sunless and Shield regressions correctly
rejected that behavior. No binary was deployed. The reviewed correction adds
`allowsRetiredDeathWitness` only at the independently typed special native
publication producer; ordinary terminals still need matching nonretiredzero.
Observation restart and generation replacement clear this policy proof. The
actual captured Crota terminal now checks that ordinary input cannot acquire
the special proof, even with prior live vitality followed by retiredzero.
Both actual Cyclops orderings remain covered, alongside old-epoch/generation
special-proof rejection. Direct Node checks against the current shared JS
passed; the authoritative corrected full package run is pending remotely.

A legitimate one-shot whose only prior getter is full/unbound-default vitality
and whose final zero coalesces with retirement remains unsupported by the
current policy. This is a production allocation-witness gap, not a requirement
that players deliver an intermediate hit. Nonretiredzero one-shot admission is
preserved. Drivers may use a real intermediate hit for the immediate native
regression, without claiming complete one-shot support. No guard was broadened
without independent current-allocation evidence.

### Founts Wizard damage-layout handoff

The three ordinary Wizard squad definitions `81276432/33/38` resolve all tiers
to entities `81284a55/58`. Their unique component20 damage resources are
`81284de7` and `81284e19`; both pass the unchanged
`rpcs3_enemy_vitality.damage_contract` validator. Each has four pools, a distinct
named body pool0 and body remaining storage offsets1200/1284. Typed placement
arguments affect AI identity and named presentation choices, with no damage
component override. Package compressed block SHA checks passed before the four
bounded dependency reads. Exact typed joins and hashes are retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/founts-wizard-damage-contracts.json`.
Dread received the exact extracted pairs for current live owner/generation
validation. This static handoff performed no native reads/writes or helper
changes and establishes no gameplay pass.

The corrected exact1711-file snapshot passed full BAP/game/investment/DB checks
and the server build remotely. Source manifest SHA256:
`7822ac3d3450965d09485ddc0e97dc951cb2ac57eb84a11dabca8ad08bbf3384`.
Binary SHA256:
`10c4a31136cc819707c13cac4a87a6668184a9be3c36cbfeb982203524d12354`.
The durable receipt is
`captures/rpcs3/analysis/20261009-strike-integrated-build/validation.json`.
The native Cyclops fixture locator used by these tests is
`captures/rpcs3/analysis/20261008-strike-trials/undying-cyclops-terminal-getters.json`;
this corrects the earlier `captures/ps3` fixture locator in this addendum.

The four requested Winter map6 alternatives also pass the unchanged validator:
Minotaur `80ff5374/80ff5450`, Hobgoblin `80ff536f/80ff5371`, Hydra
`80ff50a7/80ff50aa`, Harpy `80ffa29e/80ffa2a2`. Exact source hashes, package
compressed block SHA checks and candidate joins are retained in
`captures/ps3/analysis/20261009-ordinary-enemy-vitality/winters-run-defense-layout-contracts.json`.
Venus received all eight extracted resources; this was static inspection only.

A bounded native allocation candidate is retained in
`captures/ps3/analysis/20261008-strike-trials/fixed-actor-allocation-getter-candidate.json`
and the sibling native-function export. ActorSense+04 defaults to2048f32/raw511,
resets on generation replacement, and refreshes only in the bound-unit branch.
A fresh current-generation raw value below511 could witness allocation without
intermediate health. The scalar's gameplay role remains unnamed; its quantizer
and an independent full-health allocation fixture need corroboration before a
policy change. No frozen shared code was changed. Absence of this or another
allocation witness still leaves the documented one-shot gap unresolved.

### Carry recovery review and capability test dispatch

Independent review of the carry draft found no production blocker. The script
selects a still-required pickup after all records in the native C06 packet, so
an earned deposit takes precedence in either record order. The adapter then
rechecks the declared active pickup, current enabled authority and generation,
requested bound-entity getter, latest sequence, scene and observation epochs,
and full resource-join identity. Prior live proof is discarded across lifetime
and observation replacement. Live drops and absent getters do not restart a
pickup. The explicit Restart also withdraws holder authorization through the
common carry projector. Primary input is serial through the socket read loop,
feedback commit, activity input and drain; a later primary packet cannot
advance its getter during this projection.

The new capability exposed ten legacy Effects-only test loops with a repeated
two-name common-command skip. Their setup now uses
`projectAuthoredStrikeCommonCapability` in the new
`v2/internal/bap/authored_strike_capability_projection_test.go`. It derives
shared capabilities from the production definition and calls the actual
adapter projector with an empty scene. The generic regression covers all17
authored factories and makes any fallback into mission Effects fail. Existing
native-witness tests retain their positive projection checks. These are
test-only changes; no production source or local Go build was changed.
Gofmt and whole-tree diff checks passed. Venus owns the exact remote full-BAP
rerun; its result remains pending for this addendum.

The suggested positive publication regression is now in the new isolated
`v2/internal/bap/authored_strike_carry_recovery_publication_test.go`. Encoded
live attachment and subsequent destruction traverse the real Echo adapter and
transport receipt path. Published bytes show exactly one enabled pickup
generation7→8, an empty holder filter and disabled delivery interaction. Pickup
arguments and the earned gate remain unchanged. Duplicate and fresh-sequence
old-generation death records cannot replace generation8. Managed-object
Restart advances generation without setting the separate authority-reset bit.

The immutable1716-file layered snapshot (accepted integrated base plus Venus's
nine-file carry overlay and twelve test files) passed full BAP27.443s and
game20.694s with2160 test pass events. The run used `GOMAXPROCS=2` and
`go test -json -p 2 -count=1 ./v2/internal/bap ./v2/internal/game`; source hashes
were verified before and after. Manifest SHA256:
`bd81f58f3d3c46e224630df5c6eacc43265f7a111668b8d349c4964540647204`.
The exact manifest, layered overlays and validation receipt are retained under
`captures/rpcs3/analysis/20261009-strike-carry-review/`. No native controls,
production edits, local Go builds or binary deployment occurred in this lane.

### Full-health allocation witness and restoration limit

The independent Ir Yut fixture proves that a fully healthy allocated actor can
publish ActorSense+04 below raw511: a current getter reports raw1 while native
body/shield remain1.0. The scalar's default is2048, and the recovered9-bit
quantizer uses raw0=0, raw511=2048 and interior
`2048*(raw-.5)/510`. Exact schema/default/quantizer exports and the narrowly
selected getter/probe evidence are retained in
`captures/ps3/analysis/20261009-fixed-actor-allocation/`.

This corrects the earlier provisional allocation paragraph: native002582ac
copies the entire initialized72-byte sense image before clearing its bound
unit. Consequently, a below-default scalar can survive restoration without a
current binding. It is historical allocation evidence, not sufficient current
allocation evidence after observation restart. Generation replacement resets
the default, but C12 does not carry that generation. No production policy or
frozen native binary changed, and legitimate one-shot/coalesced death without
an independent current-allocation witness remains an explicit gap.

### Will optional-abandonment checkpoint review

The exact wipe window has C20/source9 followed by C19/source0, while the
admitted Current72 source is9. Native0091f914 emits C20 independently of
optional per-map C19 abandonment. S18's native handler accepts its epoch/mask
without a C19 dependency. The retained native exports and exact schema bodies
are under `captures/ps3/analysis/20261009-checkpoint-release/`; no universal
meaning is assigned to native event15's unresolved callback registration.

Earth owns the source/test changes. Review accepted foreign-source passthrough,
owned-C20 readiness and late mask deltas confined to the withdrawn source
before reacquisition. After acquisition/restoration, owned-source duplicate or
new bits cannot purge a newly allocated epoch. A concrete review defect was
fixed before integration: a pre-preparation delivery failure could retain new
release bits without a frozen batch, causing their retry delta to disappear.
The owner now rolls back release state when preparation fails without pending
delivery; prepared send failures retain the exact batch/mask/epoch for retry.

The subsequent native trial progressed past the original invalid-mask close,
then exposed a separate current-world stream ordering: C0e leaves its admitted
core before an empty C20 drain, causing the old destination owner guard to
close the auxiliary stream and cancel primary retry. Earth owns that new
investigation. This addendum does not claim a completed wipe/reload pass.

### Winter earned door and source spatial join

The exact dock logical object8f025a50:4:9 joins the physical map6 named group
`venus_strike2_fallen_dock_door`, table81004ae0 row160, at
[-341.921265,745.353455,70.616707]. Its channel2 is physical device motion;
channel0 initialization is separate. The exclusive Venus controller then
walked through the earned door and the supported cavern to a real Current48→8
boundary near[-381.60156,753.94617,77.53328], with visible Ash Coves and the
same owned guardian. Driver evidence and route are owned by Venus:
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-earned-door-and-ash-boundary.json`
and `tools/input_examples/routes/winters_run_dock_to_ash_boundary.json`.

The compact door proof and bounded active-source spatial join are retained in
`captures/ps3/analysis/20261009-winter-door/`. A guarded owner-only read stopped
at its original pointer bounds but yielded the exact selected map6 resource
81004bce; native006366f8 resolves entry+4 and returns definition+6c, here
81004c41. Its typed records and named-row join are preserved without deriving
portal extents or treating a READY bit/spawn origin as loaded collision.
All interpreted package dependencies passed compressed block SHA checks.

### Ash Coves bounded render support

Map1's authored spawns provide entry points and arena points459–494m away,
with no intermediate authored spawn inside the existing250m hop cap. Two
nearby static models use unsupported4-byte position stride; their bounds
supplied no floor recommendation. A separate bounded terrain query follows
map81004226→base container8100423b→table8100422d identity placements.

The useful terrain roots81004246/81004242 have header flags12/15 and integer
height carries0..8/0..5. The unchanged recovered quantizer reproduces all six
authored bounds endpoints exactly for both complete buffers. Every restarted
strip index was checked against8838/17518 vertices, producing30854/61692
nondegenerate triangles. The existing checked-in mode3 helper remains
unchanged; the new flags' semantics remain unresolved. The isolated query
reuses its strip, plane, edge clearance and nearby-surface calculations.

The first render-supported trial point is
[-586.776042,824.296875,71.996552], anchored to an almost horizontal triangle
with1.059m XY edge clearance, overlapping detail heights71.88688..71.89655
and no terrain standing-band obstruction within0.5m. It is215m from the last
reported entry position. A conditional second point
[-665.140625,888.744792,74.146916] is101.5m from the first and245.49m from the
authored arena spawn. Exact source hashes, packed vertices/indices, placement
bytes, bounds and qualified trial plan are retained in
`captures/ps3/analysis/20261009-winter-door/ash-coves-render-trial-candidates.json`.

These are render-supported candidates, with collision, activation, other
objects and native player-origin offset still unproved. Venus alone owns each
fresh identity/physics/distance guard and native attempt; failed guards do not
authorize retry or cap relaxation. No controls, guest writes, production
helper edits or local Go builds were performed by this review lane.

The exclusive owner subsequently accepted both specific terrain points with
the unchanged guards, then verified ordinary movement on each floor. The
compact native receipt is
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-assisted-ash-floor-hops.json`.
It separately preserves a view-alignment failure before any position write,
the earlier failed authored-slot height guard and the final authored arena
approach. The static artifact now links that receipt. These two native support
witnesses do not establish broad collision residency or decode the terrain
header flags. Formalizing the extended integer-carry profile into the checked-in
helper still requires a separately reviewed decoder change and independent
fixture; no permanent helper change was made here.

### Chalice same-packet refresh lifetime review

Independent review found an order-dependent replacement bug in the frozen
Chalice policy. Generic authored input copies controller authority once for
the whole C06, dispatches all records and then drains. A Malok health record
that requests refresh followed by an old-generation polyp destruction queues
refresh then clear. The later clear can disable the newly rearmed source and
mark it cleared. Reversing the records queues clear then refresh and resets
the old clear correctly. Direct execution of the actual checked-in mission
and common JS confirmed this difference; the exact scoped events, commands
and source hashes are retained in
`captures/ps3/analysis/20261009-blighted-chalice-review/refresh-order-source-witness.json`.

The Chalice owner is correcting this with a mission-only whole-C06 refresh
boundary and an encoded both-order adapter regression. A per-source fence
must not assume every source generation was previously observed, or require
a live observation before a legitimate one-shot destruction. The otherwise
reviewed four-source/five-holder relationships, both-reactor shared floor,
Shadow Touched eligibility and nine-holder no-target completion demand are
coherent static policy. Native holder detachment, eventual modifier removal
and retail passage refresh timing remain explicit independent gaps. No source
edits or native Chalice acceptance occurred in this reviewer lane.


### Checkpoint auxiliary departure and fresh rebind review

Earth's captured Current-world C0e fully retires its core before the following
empty C20. The narrow immutable departure proof now permits only that parsed,
matching old-source drain and expected auxiliary close during the retained
checkpoint operation. It grants no publication or authority. Review found and
the owner corrected an error-to-close hole: every rejected drain invalidates
the proof so malformed, nonempty, foreign-source or unexpected traffic cannot
suppress normal checkpoint cancellation.

The fresh Current-world rebind validates the new admitted core/resource join
and an explicit new lease Session/Role/Generation/Token, along with the old
account, character, catalog, PlayerCharacterKey, source and exact checkpoint
operation. The retired core graph is not retained or copied. New authority,
seed and clock are independent; replacement consumes the receipt so a later
old close cannot cancel the new owner. Real encoded leave/drain, rejection,
lease-admission, replacement and old-close tests cover these boundaries. The
coordinator reports full BAP/game/wire checks passed in38.529s/17.552s/.008s.
The new targeted native wipe trial remains the owner's separate acceptance.
Captured ordering is retained in
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-leave-drain.json`.

### Chalice deferred batch refresh accepted

The superseding Chalice-only adapter finishes and drains old-generation C06
records before its one coalesced sense-complete refresh. Both wire record
orders, previously observed and unseen sources, repeated thresholds, stale
generation, replay, cancellation/completion, malformed/unbound/auxiliary
input and failed frozen publication retries are covered. The original actor-
first witness fails against the initial policy; the corrected full BAP/game
suite passes in26.398s/20.514s on immutable1724-file source
b5917899dd993340b99a0694ce3c1a69836c13e7be22f7d8aef8dd64db503802.
The durable receipt and manifests are under
`captures/rpcs3/analysis/20261009-blighted-chalice-batch-policy/`.
No further concrete static blocker was found in this correction. Registration,
native holder cleanup and retail passage refresh timing remain unproved.

### Winter frame scheduler wait join

The exact owner-retained Main PPU sample has CIA000fe158, LR000fdfd8 and
r4=a7a8. Correct-entry native export joins the ABI caller002bcd44 to scheduler
002bc3f0, not an interior pseudo-function. It passes a finite42920us timeout
to semaphore syscall92: literal43.0*1000-80. After return it loops to002bc42c.
The43ms branch refuses frame scheduling when deadline delta is at least4 and
the final-job/readiness conjunction is false. A finite timeout parameter does
not itself prove actual timeout progress or identify the blocked work.

The final job handle at timing-context+30 comes from the last node of graph
*01aba378. Completion00101704→00104a20 compares its saved serial against the
current job-table slot. The two additional gates are graphs*01ae4348 and
*01ae4384:0012da50 reads row+58 bits27..28. Exact compact root, context,
slot and flag reads were handed to the exclusive owner. No scheduler patch,
semaphore release, guest call, live read or write was performed by this lane.
Proper native exports, constants, predicates and limits are durable in
`captures/ps3/analysis/20261009-winter-scheduler-review/main-frame-wait-join.json`.
The separately retained changing SPU PCs/MFC fields do not establish a fixed
atomic loop, AI object-list cycle or scheduler deadlock cause.

### Winter pending presentation graph and completed read-only handoff

The exclusive owner's bounded samples now confirm that the scheduler polling
clock advances across51.841s while frame timestamps, final-job handle and all
three graph serials remain unchanged. Final handle00026ceb/slot0120 still equals
its completion-table word. The first two graph flags are8c000000 (ready1), while
the third is a4000000 (ready0). Correct resource pool index000a independently
resolves the third row at31f99560; the initially requested040a read is retained
but not interpreted.

That row retains current serial29f6a and previous serial29f69. All seven current
node handles still equal their own completion-table words, so none completed.
The row's static table0131df1c independently joins seven OPDs to presentation
callback entries0060f94c..0060fab0. This identifies a presentation-side frame
prerequisite, without establishing an individual running callback or GPU fault;
the previous instance and cross-graph dependencies were not sampled. The owner
stopped its emulator and preserved the earned36-kill/Ghost/defense DB. The exact
runtime blocks, corrected pool interpretation, OPDs and raw native wrappers are
now linked by
`captures/ps3/analysis/20261009-winter-scheduler-review/main-frame-wait-join.json`
to its owner receipt and new `pending-presentation-graph-native.txt` sibling.
No readiness mutation, job completion, memory write or emulator control occurred
in this review lane.

### Checkpoint same-transport peer reset supersedes fresh-rebind assumption

Earth's new9a1ef3d7 native trial accepted auxiliary C0e and empty C20, delivered
primary directS18/reacquisition, then sent Requested-only C15 on that same
auxiliary socket without C03. The earlier departure/fresh-rebind tests therefore
did not establish the client's actual continuation. The compact failed native
sequence is
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-reload-control.json`.

Proper bounded native exports now prove that2743fc sends C0e through retained
selected-account transport+df0 and only updates last-send timestamp+de8. The
state machine stores activity slot state7 after leave. World-status producer
33bde0 does not exclude that state: it checks account readiness, snapshot flag100
and external modes4..10, then queues273e50 and sends2720e4 on the same transport.
The plain getter12904 does not increment account+e08. Native field copies do not
decode C0e wire meanings; Word0/Word1/Selector/TailKey remain unknown typed fields.
The complete producer bodies, raw PPC and captured ordering are durable in
`captures/ps3/analysis/20261009-checkpoint-release/peer-leave-control-lifetime.json`
and its `peer-leave-control-lifetime-native.txt` sibling.

The owner's replacement model retains the exact authenticated lease/resource
join while replacing only peer-state core ownership, withdrawing source/membership
and fencing old callbacks by core pointer. Requested may preload globals;
successfully delivered primary purge/acquisition plus owned committed Current
must gate renewed gameplay. Review found a self-lock in the first withdrawal
sender and an admission hole if cancellation removed the proof while leaving a
withdrawn core. The owner is correcting these with the existing frozen publication
path and an independent withdrawn-core guard. Normal abort/Orbit and actual
transport loss retain retirement/cancellation semantics. This is current static
support, not a successful native wipe claim.

## 2026-10-09 current-tree CI and semantic peer-control review

Captured5573 nonignored files into an isolated a3950x copy, excluding unrelated generated oo2core_3_win64.dll and preserving the CLAUDE.md symlink. Local source/docs freeze was released immediately after remote hash verification. Original manifest6b1bdbef17071f39d2ebd043ca3b45b4597e3065230982855caf265cbe06e605 passed formatting, SQLite/PostgreSQL17 tests, all426 pinned Python tests and inventory model/browser checks, but staticcheck0.8.1 found two expression cleanups. Venus simplified the carry boolean predicate; this lane preserved both consecutive Heroic header-bit reads in an explicit loop.

A separately verified two-leaf overlay dae3c9e47bf33b79b5901c6de52eda98b0fbefadb36f39a8731d9e3c2f454b36 passed every required nonpublication CI check: staticcheck27.246s, full SQLite46.763s, PostgreSQL143.848s, Python discovery, inventory model/browser,891 tracked/1077 total-Go formatting, and exact delta whitespace validation. Both5573-file manifests were verified again after testing with zero mismatches. PostgreSQL and browser state used separate disposable containers; host package configuration and live trials were untouched. Original failure and final pass remain distinct in captures/rpcs3/analysis/20261009-strike-ci-integration/validation.json, with source manifests, overlay and compact logs. No push/deployment/native gameplay acceptance is implied.

Independently reviewed Earth’s subsequent four-leaf semantic peer-control patch and active/canceled control tests. Ordinary authenticated identity, revision, telemetry and manager reservations remain separate from withdrawn peer gameplay; polls suppress retired-scene output; sensor/incident mutation and entity-mask reacquisition remain guarded; the finish boundary blocks mission input after checkpoint cancellation. No static blocker found. captures/ps3/analysis/20261009-checkpoint-release/withdrawn-peer-control-audit.json retains the exact reviewed source hashes and handler classification. This patch, later Nightfall work and post-freeze watchdog documentation are outside the CI snapshots above.


### 2026-10-09: auxiliary recipient-view boundary review

The failed Will checkpoint build1512 independently changed auxiliary membership masks from `[1,1,1]` to `[1,1,0]` while keeping its identity, Owner, groups and profile. Native `001dabd0` reads the third mask; `0091ffa4` destroys an already enabled replication view when that predicate becomes false, through `0091f5d0` and `0092d398`. The bounded teardown unregisters view/codec managers. `00274e4c` sends the ordinary C24 acknowledgement through the retained selected-account transport and records its successful send time. This establishes a destructive view reset separate from scene authority, but does not prove the exact TCP-close instruction or a fixed-build native pass.

The owner's narrow correction preserves a deep clone of admitted manager membership while clearing scene references, bubble members and load state. Fresh peer-core identity, PeerWithdrawn admission guards, source ownership withdrawal, framed clocks/epochs and the manager allocation ledger remain required. Ordinary noncheckpoint leave still retires the authenticated owner. The native fixture and bounded raw-byte evidence are in `captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-recipient-reset.json` and `auxiliary-recipient-view-review.json`; both read-only Ghidra batches exited and discarded changes. No production edit, emulator control or local Go build was performed by this review lane.


### 2026-10-09: completed Asylum travel recovery and north-floor support

The production fourth defense wave earns `asylumComplete` and sets phase `travel` before native Current136 leaves Asylum. The prior checkpoint phase set and retry branch therefore omitted an earned interval. Dread’s five-leaf correction preserves the runes/wave completion and restores travel, disabled rune interactions, the open exit and optional corridor population after reconstruction. The actual state-machine regression covers incomplete reset, both checkpoint lifecycle forms, reset/projection and transfer of ownership to Crypts. Independent review accepted the frozen overlay; exact parent7822-plus-five source `ea9c2b4d…` passed focused/full BAP and game checks and built. No fixed-build native checkpoint pass is inferred. Full hashes and limits are in `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-checkpoint-review.json`.

The logical exit83 joins config812768a1 ID50aca8c393b3957a to activity placement812768ab row672, template8128427f and named `door_cell_device_group` at(431.612091,598.641663,31.341948). It is behind the native corridor poses at Y642 and Y658. Map17 itself declares resource1 terrain8129b715, with an upward supporting triangle near(430.5,712.583333,18.945679). Its triangle edge clearance is0.970725m and the closest decoded terrain obstruction in the standing band is2.603762m away. The proposed one-attempt player root is render height+0.10m, under unchanged guards. All full-buffer bounds endpoints and restarted indices validate; ten selected tags verify six compressed package blocks with zero issues. Flag12 is unnamed, other placed objects and loaded collision remain unqualified, and no native controls or writes occurred in this lane. Exact joins/raw triangle bytes, hashes and trial limits are in `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-asylum-exit-support-review.json`.


### 2026-10-09: Winter reinforcement policy, Crypts support and final registry review

The remaining Winter reinforcement controllers route to the authored selector/policy pairs8/6 and9/7. Six selected tags verify two compressed blocks with zero issues. Exact polygon checks place the upper Captain and Vandal within area81; the Captain later moved and the owner observed the Vandal firing. Four low actors near Z1.63 remain below every area assigned to policy7. Two overlap those areas in XY and two do not. Their squad candidate placements are local zero/identity, so the package does not directly explain their native world positions. No named spawn sequence or source-grounded coffin34/circular-door relationship was recovered. This is an unresolved native placement/attachment/navigation lead, not an inaccessible-floor or disabled-AI proof. See `captures/ps3/analysis/20261009-winter-reinforcement-review/authored-policy-and-native-positions.json`.

Current24/map3 declares terrain8128f530 through resource0/table8128f50d. A bounded exact-resource query independently validates all six buffer endpoints and48,205 restarted triangles. The candidate(430.333333,849.333333,18.289046) has1.024067m triangle edge clearance and no decoded terrain obstruction in the standing band. Eight selected tags verify four compressed blocks with zero issues. Unnamed flag15, other objects, collision and runtime settling remain separate qualification; the checked-in mode3 decoder is unchanged. Dread received one unchanged-guard attempt, independent current/owner/physics/movement requirements and no retry/height adjustment. This location is before the bridge trigger and proves no bridge encounter. Exact evidence is `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-crypts-intermediate-floor-review.json`.

The exact six-SABER and four-Echo registration overlays passed independent static review. Remote parent diffs contain only explicit registry rows and the documented stale SABER comment; Echo factory/script/window/carry hashes are unchanged. Fixture identities, levels, descriptors, mode/quest separation, checksums and checkpoint resets remain checked by the owner’s isolated full BAP/focused/pinned staticcheck receipts. Final coverage is70/70. Later Earth notes differ from frozen SABER documentation; no full-CI or native pass is inferred. Review hashes and scope are in `captures/rpcs3/analysis/20261009-strike-registration-review/saber-echo-static-review.json`.


## 2026-10-09 — completed encounter travel checkpoint repair

The cross-strike audit found interrupted completed travel outside the owned policy in Shield Hold, Winter dock, Will Terrestrial, and both SABER Warsat/bunker exits. Each mission was repaired under a narrow owner lease, one at a time. Unfinished fights keep their existing reset; completed gates restore only earned travel/controller effects. Scene and next-epoch retry guards reject stale source events after actual next-zone admission. Other strikes with combat-phase-only interruption were not expanded. Exact retail reset timing remains reconstructed; unsupported lookup alone is not a native closure or respawn proof.

The first Shield test attempted to type-assert an absent disabled actor authority and used a parent without the accepted Sunless travel fix; both test/snapshot assembly defects were corrected. The final immutable copy is a3950x:/home/nickgregory/d1-earned-strike-checkpoints-20261009/final/source, manifest `629051636936998459480c043280d7ff96e6d1ba4a8f6291268174e52623abe8` (5,591 files), based on Echo `d0bca9d4bbf35182aa103ba329bbf9e21313e1fbe2c18122ea2c04b752b338dd` plus 18 explicit leaves, including accepted Sunless repair content. Copied unmanifested AppleDouble metadata was removed only from this owned scratch; the parent stayed untouched.

Full BAP/game passed at39.655s/16.419s; staticcheck0.8.1 passed for those packages. All 5,591 source hashes and all18 local overlay hashes matched after checks. Independent old-policy and old-script controls fail all four new mission checkpoint tests. Source/overlay manifests, exact commands, failures and validation are durable in `captures/ps3/analysis/20261009-strike-earned-checkpoints/`; current policy is in `notes/strike-earned-travel-checkpoints.md`. This is not a whole-repository CI or native recovery pass. No shared transport/input/carry production edits, deployment, push or emulator controls occurred. New Earth expiry and Darkblade contextual-terminal work remains outside this snapshot.
