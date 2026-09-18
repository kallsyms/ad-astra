# Warmind initializer versus encounter effects

Read-only comparison of June16 initial58400 and primary squad authority updates
through60299. Reused the existing initial annotation table and decoded only
later records with the full schema walker. Source ELF and patch provenance:
`.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No emulator access or initialization/runtime edits.

The37 later squad records all have reset=false and authority present; the
8080071e walk ends exactly one bit before each record ends, followed by the
absent sensed-state bit. No undecoded field/EOF was accepted. No field0 AI
reference and no local family3 update appears in this bounded interval.
Selected effect frames were compared with current Warmind travel/defense rows.

The compact result and all27 initial named bindings are preserved in
`progress_logs/mission-initialization-20260917-evidence/warmind-initial-versus-effects.json`.
The current experiment recommendation is in
`notes/mission-initialization-review.md`: bindings for all references, then
initial pipe11/12 counts+Field5 for an actor-spawn checkpoint. Native zero
vector arity and initial-only wave routing constrain any broader experiment.
Neither constructor seed validity nor typed member annotations prove complete
spawn policy. Persistent door/terminal/array objects remain separate work.

A further policy gap is visible but was not implemented: native pipe13/15
activation58536 and reinforcement16 activation58597 are not currently selected
script effects. Their trigger/clear causality has not been recovered here.
No automatic timed replay or invented kill predicate was added.


## 2026-09-17 implementation addendum

Added explicit opt-in `bindings` and `members` modes alongside constructor and
triggers. Bindings enables the two existing named triggers, all 27 squad-to-AI
references and both native zero AI vectors. Members adds only pipe11[2] and
pipe12[1], both with Field5=1. Seed and routing remain absent annotations, so
the constructor supplies their values. No later guard arities, wave routing,
interaction object defaults or activation policy were added. Default admission
still uses the captured initial state.

Tests compare the native58400 packet's full ordered roster of124 records,
42-bit header, 71 unchanged nonlocals, all27 reference prefixes and both AI
vectors. Members differs from bindings in exactly two records; an independent
wire decode verifies those counts/Field5 and absent seed/routing fields.
App tests exercise accepted modes and reject typos before any database or
listener opens. Partial public ownership rejection remains covered. These
checks do not establish live spawn behavior; first-room visible actors and
native active reports remain the bounded A/B endpoint.

Validation passed: `go test ./v2/internal/bap ./v2/internal/app
./v2/cmd/d1-v2-server`. No emulator access or live trial was performed here.
