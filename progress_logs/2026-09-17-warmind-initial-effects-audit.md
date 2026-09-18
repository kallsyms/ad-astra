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
