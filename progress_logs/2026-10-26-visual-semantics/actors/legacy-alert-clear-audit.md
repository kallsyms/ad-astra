# Legacy squad-clear policy audit, 2026-10-26

The six current calls to `observeSimpleClear` and `observePopulationClear` are
live mission policy. Their `event.state` is the raw, biased native field 7;
these adapters do not translate it into a population lifecycle enum. Raw 4 and
2 therefore mean alert codes 3 and 1 in `SquadSenseState.AlertState`. Neither
numeric value has an independently qualified behavioral label in this audit.

Native `0020d668` reads the sensed alert byte; `00245640` aggregates actor
alert levels with retained flags and hysteresis. The producer is independent
of vitality. The recorded Bridge Wizard kill with no alert transition is a
counterexample to a universal death or depletion interpretation. The current
native model and its capture references are in
[`notes/crotas-end.md`](../../../notes/crotas-end.md#squad-alert-state-and-consumed-spawn-quota).

| Current consumer | Source path | Policy and scope |
| --- | --- | --- |
| Guardian Dock | `guardian.js:68` ← `guardian_activity.go:64` | All five named groups must have reported raw 4 and later raw 2, while the owned encounter is uninterrupted. Separate quota events handle the corridor and initial Dock cohort. |
| Restoration initial Dock/Archon | `restoration.js:241` ← `restoration_mission.go:143`, `restoration_population.go:123` | Raw 4 arms a named group; raw 2 earns its local clear. Dock admission and Archon committed-generation guards qualify ownership, but do not change alert semantics. |
| Restoration support refill | `restoration.js:58` ← `restoration_population.go:123` | The same predicate runs after the required refill generation is actually received. Its result can retire the support group and release the next prepared refill. |
| Warmind defense | `warmind.js:269` ← `warmind_defense.go:27` | Raw 4 then raw 2 for every required named wave group releases the next wave or array objective. Interruption and sequence guards prevent several stale/cleanup paths. |
| Lair Refinery | `devils_lair.js:265` ← `devils_lair_objectives.go:200`, `devils_lair_squad_data.go:7` | Raw 4 is an independent arm; raw 3 can arm only with a retained positive field-3 witness. Every received count is retained, and positive retained counts block a clear. |
| Lair Blast/Lair | `devils_lair.js:274` ← the same adapter | Most groups require raw 4. The Walker and selected Lair groups may arm on raw 3 plus a same-report positive field 3; that path requires an observed zero before raw 2. |

Two additional live Warmind predicates inline the same assumption:
`warmind.js:201–202` opens the first pipe-room door after raw 4 then 2, and
`warmind.js:240–245` accepts raw 3 or 4 then 2 for the two room-02 groups.
Their adapters are `warmind_piperoom.go:16` and
`warmind_pipe_encounters.go:32`. The latter source explicitly describes a
capture-supported local route policy rather than a recovered retail predicate.

These are supported legacy policies in specific recorded encounters, with
historical combat/capture evidence referenced by the mission notes. They remain
lifecycle assumptions when interpreted beyond those contexts. Ownership,
generation, interruption, and sparse-count fences reduce false admission;
they cannot turn alert transitions into death, total population, or consumed
quota. Field 3 itself is reference-filtered and cannot establish total living
population. The F1 quota trials in this audit do not validate these predicates.

No mission policy was changed. Each consumer remains linked to the unresolved
source case `actors::source.legacy_alert_state_clear_policy`; source inventory
acceptance does not promote its clear condition. A future change needs a
qualified counterexample in the actual caller context and a separately
supported replacement predicate. The raw field-7 passenger acknowledgment in
`guardian_dropships.go` is family 2 and is excluded from this family-1 audit.
