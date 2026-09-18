# 2026-09-18: route Blast controller before scene admission

The [corridor audit](2026-09-18-devils-lair-refinery-corridor-effects.md)
shows native owned incident2665/49 bytes at July27 primary8731, naming global
`3c3ec728:29:47`, `phase03.obj_s1_phase03_m1._player_trigger`. Native8735
publishes Walker objective23 and controller phase4/map2; Blast initial8770
comes later. Parent independently observed the same owned trigger in trial I
frame13188 at1789768824.0943687 after real traversal, while the server remained
reach_blast/refinery epoch1 and no new C15 followed. This identifies an ordering
gap: waiting for Blast-local gameplay before publishing its phase/controller
could prevent the client from requesting that scene. Causality remains pending
fresh live verification; this change does not claim completed Blast admission.

The adapter now resolves trigger47 through the authored Refinery catalog and
admits its exact incident shape only from the owned primary stream, current
Refinery scene, reach_blast phase, and positive integral current epoch. Existing
stored-character/account identity validation precedes the helper. Foreign
owner, sensor, role, phase, malformed layout, or invalid epoch does not dispatch.
Suspension does not consume the stable event ID.

A `strike.sensor.signal` event named `blast_approach` writes a persisted
`walkerApproachEpoch` latch and emits the existing
`objective.activate/devils_lair_walker` command. Its captured objective/controller
rows are unchanged. This deliberately **retains** reach_blast, Refinery and its
epoch, and emits no encounter activation. The adapter's committed ownership,
purge/new-scene and local squad-report requirements still control actual
`strike.route.arrived`. That arrival installs the Blast lifetime and activates
Walker, omitting a duplicate objective if the approach already published it.
The latch is cleared at scene start so a later checkpoint republishes its own
objective. Existing confirmed-arrival fallback remains valid without a trigger.

Stable event identity and SQLite state/outbox persistence make retries and
reopen idempotent. No wall-clock replay, remote controls, existing-instance
state mutation, or injection endpoint was added. Already-processed trigger
reports in a running old binary are not synthesized by this patch.

Validation uses current main through Go's read-only source overlay, because
this isolated worktree has older unrelated prerequisites. Native8731's exact
schema body is retained as the small Go test fixture. Tests verify the package
binding/owner, role/key/shape/epoch rejection, no early/future/stale publication,
unchanged scene/phase, no early Walker reports, SQLite reopen/dedup, admission
without duplicate publication, and checkpoint latch reset. The new runtime
regression fails against the previous script and passes with this change;
all focused Devils BAP/game tests pass. No production defaults or reward gates
change. No static ELF or patched client was used for this implementation.
