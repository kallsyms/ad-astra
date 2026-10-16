# Offline client event constraints

October 16, 2026. The reusable constraint layer is
`v2/internal/missionconstraints`. It evaluates whether the prerequisites for one
proposed client event are established independently of the mission script that
accepts that event. It does not run RPCS3 or assert complete physical playability.
The [input inventory](offline-mission-inventory.md) accounts for every implemented
strike and main-story runtime; the [fault model](mission-regression-retrospective.md)
maps the historical defects to existing adapter/source regressions.

## Evaluation and evidence

`LoadCatalog` reads the reviewed JSON catalog. Before reporting source-qualified
results, callers run `ValidateSources(repositoryRoot, models)`, which resolves
and hashes every declared source fixture. `Model.Evaluate(actionID, state)` then
returns `allowed`, `blocked` or `unknown`, retaining each unmet prerequisite.
`allowed` means the local event's declared prerequisites hold in the supplied
state. It does not establish the connecting route or every other objective.

Facts keep four evidence tiers: **extracted**, **proven**, **reconstruction** and
**unknown**. Extracted source identities and proven captured/native observations
can satisfy the particular facts they support. Reconstruction and unknown values
remain unknown. A missing action contract, missing fact, unknown endpoint or
unsupported geometry is never silently possible. Excluding those unknown actions
from a bounded search cannot establish a proven deadlock.

Each evidence entry names its SHA256, exact supported fact keys, claim and limits.
A valid timer/placement source cannot qualify `platform.support`; a generic
runtime command cannot qualify an endpoint acknowledgement. Only actual runtime
snapshot facts under `state.` and command facts under `command.` accept their
respective runtime witnesses. Unknown evidence paths and known paths used for an
unsupported fact become unknown. Lifetime and actor identity comparisons retain
full-width integer precision, including adjacent values above 2^53.

This checks provenance and the scope of a claim. It does **not** automatically
extract or authenticate arbitrary caller-supplied state values. The supervising
adapter/explorer must derive those values from the actual current observation,
retain scene/lifetime/revision ownership and label scenario assumptions. A past
native endpoint is evidence for that recorded occurrence; it cannot seed a later
device revision as already acknowledged. The lower-level `Evaluate(Action,
State)` predicate helper expects a previously reviewed/bound action; reports
should use `Model.Evaluate` and validated sources.

## Current compact coverage

The catalog contains **six models and fourteen actions**: eight reusable
lifecycle templates and six activity-scoped actions across five missions. The
templates reject violated invariants but cannot alone allow a concrete activity
event; their activity is deliberately `*` until independently bound. These
counts are not whole-mission feasibility coverage.

| Model / action | Independent boundary | Explicit remaining gap |
| --- | --- | --- |
| Shadow Thief / `enter-final` | Existing raw placement fixture supplies typed group/template/pose and quaternion-sign alias equivalence for depot30/40/44. Original earned approach54/183 remains distinct from the later canonical40 crossing and actual final187. | Current source registration, single active controller, actual published opening and current physical endpoint are separate facts. Every other route and variant remains unmodeled. |
| Last Array / `recover-ghost` | Existing installed catalog binds F35 `ead551eb:35:6`; the original complete callback supplies separate target `da728072`, map0 and serial. Actual adapter decoding verifies the original layout. | Producer enable/readiness, current ownership, occurrence/serial eligibility and pickup proximity must be supplied separately. Kills and exhausted quota cannot supply a pickup. Full Skywatch-to-Array travel remains unmodeled. |
| Echo Chamber / `renew-walls` | Preserved complete inner bodies supply the paired commands, separate ACKs and sparse endpoint samples. The actual decoder independently reconstructs both own-revision barriers; sampled full native owners independently qualify the recorded allocation. | The F22 bodies do not supply F4 authority/report generations, so full renewal remains unknown until that binding is qualified separately. Equal revisions across devices are not required. No swept carry path, contact, party safety, exact retail range or timing follows. |
| The Dreadnaught / `ghost-highlight`, `cross-platform` | Existing raw traversal fixture supplies two scoped F63 highlights, F28 monitors and their source maps. | Highlight/occupancy differs from held Deploy/Hack. Bridge collision, endpoint polarity and support are unknown, so `cross-platform` remains unknown even with matching assumed values. |
| Queen's Ransom / `timed-platform` | Existing source/native fixture supplies ten distinct platform bindings and original absent-authority/no-entity observations. | Local phase/timer meanings, start/pause, current physical presence and support remain unknown. Lower/upper chasm traversal remains unknown. |
| Common / admission, construction, F1 member death/quota, F2 destruction, held interaction, timer expiry, checkpoint reentry | Existing original admission, sparse generation, terminal lifecycle, interaction, checkpoint and declared-dependency fixtures anchor distinct requirements. The timer entry preserves prerequisite shape with an explicit unknown binding. | These are templates, not fifty mission-specific route models. Candidate alternatives are not desired population; demand is not allocation; allocation is not visibility/damageability/death; quota is not personal kills; destruction is not pickup. |

`testdata/catalog.json` reuses the existing extraction/catalog system. It adds no
parallel package extractor. `testdata/reviewed-boundaries.json` preserves only a
small selection from three original local reviews: the Shadow final crossing
identities, Echo's sampled full native owners and its complete safe inner
authority/feedback bodies. Each
selection records the original path and digest. The originals were already
local, untracked corroboration; those original paths are not required by the
tests. The selected compact fixture and existing tracked testdata are sufficient.

## Coverage expansion

Every inventory row remains an open physical feasibility boundary. The five
models above cover local prerequisites only; all remaining **twelve ordinary
strikes and thirty-three main stories** have no activity-specific action model.
The inventory records those rows explicitly, including alias identities and
source catalog hashes. No row receives a closed-world or whole-mission pass from
the common lifecycle templates.

For each mission, bind source registration/admission first, then enumerate all
mandatory room entries, controller families/channels, typed alias groups,
physical gate endpoints and reporting-service ownership. Next bind required F1
population/allocated actors, F2 terminals, interactions and F35 producers. Finally
add timer start/pause, checkpoint spawn/objective/gate/trigger restoration and
results/rewards/successor receipt boundaries. Retain unknown rows until a source
or preserved original observation supports the missing claim. Marker, enemy,
spawn and firing-area coordinates cannot supply floor support or LOS.

The immediate discriminating cases are the historical Shadow circular gate,
Pits physical-channel error, Cerberus/Scourge missing constructor declarations,
Nexus/Sunless sparse generations, Last Array actual pickups, Dreadnaught traversal
producer ordering, Queen's shield/lift/timed-platform stages and Wolves checkpoint
generations. The inventory and retrospective retain exact source/test references
for the remaining per-mission work rather than asserting absent coverage merely
because a new model has not yet been written.

## Regression controls

Run `go test ./v2/internal/missionconstraints -count=1`. Controls refuse a locked
Shadow room despite satisfied script prerequisites; distinguish command intent
from unknown current passage; require both Echo own-revision ACKs; reject stale
F2 lifetimes and zero without terminal; separate enabled/proximity from held
interaction; check paused/not-yet-expired timer predicate invariants without
claiming an activity-specific start binding; and reject checkpoint
restoration without gates. A known timed-platform source used to claim floor
support remains unknown. Original raw placement and complete captured bodies
are decoded independently before their constraints are exercised.

The runtime explorer owns the bounded actual-script gate-cycle mutation. Its
policy must still accept an injected final-room event, while the independently
constrained path refuses to produce it until the upstream door opening is
earned. A search stopped by an unknown endpoint reports that gap rather than a
proven deadlock. None of these controls adds native acceptance or changes
production mission policy.
