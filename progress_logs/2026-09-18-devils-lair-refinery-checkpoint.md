# 2026-09-18 reconstructed Refinery entry checkpoint

The checkpoint adapter now admits a verified solo owned death in Refinery
`barrier` or `refinery_wave_1/2/3`. It deliberately restarts at the console and
first encounter, with a new scene epoch. It does not preserve an arbitrary
subwave or claim the original retail checkpoint selection policy. Blast remains
capture-backed; Lair remains rejected.

## Validated scene baselines

The mapping binds scene, current ordinal/index, entrance hash, local registry
and controller field3:

| Scene | Current index/hash | Registry | Controller field3 |
| --- | --- | --- | --- |
| Refinery |152/3b7ef6f6 |4c63792c |1 |
| Blast |16/f70c9918 |634863c2 |4 |

The new Refinery loader reads the existing tracked
`captures/ps3/analysis/20260918-devils-lair/refinery-transition.jsonl`, primary
connection2 entry2396 (request2384/context73). No new bulk capture is added.
`guardianBubbleSnapshot` removes the captured ownership header, player/stat/
reward-timer families12/15/17 and other local scene registries. The established
snapshot contract keeps the current registry and common global dependencies.
The cached baseline is immutable; callers receive independent bytes.

The exact native341-bit controller and199-bit wipe authority are retained in
[checkpoint-source-kind.json](devils-lair-20260918-evidence/checkpoint-source-kind.json).
Lifecycle validation now takes the scene explicitly, checks its field3, empty
variable maps, both required globals and a current-registry record before reset.
It changes controller root0 raw4→1 for reload and back to4 for resume, preserving
all other controller bits. Resume emits only controller/wipe, not another NPC
snapshot. The existing Blast lifecycle/membership/Extra/Goal ordering is reused
with live Refinery references; that reuse is an explicit reconstruction and
still needs a live death/reload trial. S18 rawkind2 remains separate from source
slot19 as established in the prior descriptor audit.

The existing guards remain: authenticated solo proof rechecked at Arm/Begin/
handling, primary session ownership, actual persisted death interruption,
context/closed/retired cancellation, epoch and phase ordering, current-reference
matching, exact pending-batch retry after write failure, and one durable retry
event only after ready. An ordinary respawn before Begin cancels the countdown;
a respawn during reload cannot skip the ready/new-lifetime event. No timer or
server command alone declares the encounter complete.

## Owner-retention correction

An additional regression test installed an unrelated enabled sensor slot with
a different owner. On source withdrawal, shared `observeSensorMap` legitimately
selects a remaining enabled owner for its generic `sensorOwner` convenience
field. The old checkpoint acquire then incorrectly used that unrelated owner.
This adapter now validates that its current source slot is enabled and has a
nonzero owner at Arm, retains that owner, and explicitly uses it at reacquire.
It does not change the shared map observer or other travel implementations.
Tests prove the source owner/generation advances correctly while the unrelated
owner, readiness and generation remain unchanged. A generic nonzero owner cannot
substitute for a missing/disabled current slot.

## Root integration hook

This isolated branch predates `devils_lair_checkpoint_hooks.go`; the parent
owns its small change in `armDevilsCheckpoint`:

```go
scene, _ := state["scene"].(string)
phase, _ := state["phase"].(string)
if !devilsCheckpointPhase(scene, phase) {
    return nil
}
// Existing verified-solo callback stays unchanged.
// Scene callback passed to arm:
func(scene string, _ byte) ([]byte, error) {
    switch scene {
    case "blast":
        return devilsBlastScene()
    case "refinery":
        return devilsRefineryCheckpointScene()
    default:
        return nil, fmt.Errorf("unsupported checkpoint scene %q", scene)
    }
}
```

All internal lifecycle call sites now pass the scene. No game-script, mission
projection, live profile, emulator or memory mutation is included.

## Validation and limits

Focused tests cover exact2396 controller/wipe bytes, unchanged unrelated scene
records, wrong-scene/root3 rejection, private copy of the cached entry, phase/
reference scope, source19 versus purgekind2, recipient masks/unrelated members,
the full reconstructed session exchange, failed-write retry preserving exact
contexts/clocks, solo-proof cancellation, and ownership retention. Existing
Blast native fixtures still pass unchanged. The Refinery session test begins
in wave2 and emits one new-epoch retry; the existing game retry contract resets
Refinery to `barrier`, clears squad witnesses, and reactivates its console.

No live checkpoint has yet validated NPC respawn, player placement or Ghost
controller recovery. This is same-session recovery only; no party/all-dead or
process-restart recovery is inferred. If native Refinery emits a different
Extra/Goal/release path, current strict decoding fails rather than inventing an
acknowledgement. No new static ELF work was needed beyond the provenance in the
preceding checkpoint source-kind audit.
