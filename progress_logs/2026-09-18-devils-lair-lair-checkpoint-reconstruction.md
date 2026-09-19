# Lair guard-entry checkpoint reconstruction — 2026-09-18

This extends the existing isolated-solo, same-session checkpoint policy to
Lair168/37565730, registryfe8501fa. It is not a native Sepiks reload recording or
live recovery proof. Captured Blast remains the evidence for the common reload
handshake; Refinery and Lair checkpoint selection are explicit preservation
policies. No emulator/server controls or memory writes were used in this work.

`devilsLairCheckpointScene()` combines the existing package-derived local Lair
constructors and global boss filter with the authored phase05/map21 controller,
the native199-bit idle wipe record, and retirement of boss objective34. A death
during either `sepiks_guards` or `sepiks` returns to the guard stage. The phase6
boss objective is global, so local constructors alone would not retire it.
Controller tail fields remain the validated strike baseline; the phase tuple
uses the existing package-backed late-phase helper, not Walker's phase4.

The session still supplies all16 generated520-bit player resets, current owned
statistics and timer, then requires fresh matching C11/C06 before player resume
and `strike.checkpoint.retry`. Existing solo ownership, process/session closure,
scene/sensor lifetime, release source-kind, member masks, generation and sparse
operation-counter guards remain unchanged. The actual initial/reset scene has
no player records before the owned supplement. No mid-boss health, previous
squad clear, active route, or reward state is copied into the regenerated scene.
The existing JS retry handler starts guards in a fresh scene epoch and retains
combat totals/deaths. No production JS change is needed.

## Integration hook

Only add this arm-time scene generator branch in
`v2/internal/bap/devils_lair_checkpoint_hooks.go`:

```go
case "lair":
    return devilsLairCheckpointScene()
```

The policy admits only the two encounter phases, never reach_lair, completed
mission or postgame. Generated Lair retains the existing experimental guard
counts and holder/AI policy. Door26, visual shield holders, boss routing and
retail respawn point/checkpoint placement remain unverified; a coherent reload
protocol cannot establish those gameplay mechanics or a safe player spawn.

## Evidence and validation

The phase05/map21 placement and named guard/boss objective distinction are in
`progress_logs/devils-lair-20260918-evidence/late-controller-placements.json`
and `progress_logs/mission-player-state-20260917-evidence/devils-lair-late-objectives-doors.json`.
The generated roster is documented in
`progress_logs/2026-09-18-devils-lair-sepiks-experiment.md`. Native common reload
and controller/wipe provenance remains July27 primary9799/9839/9866 in
`progress_logs/mission-player-state-20260917-evidence/devils-lair-checkpoint.json`.
The full neutral player reset is documented separately in
`progress_logs/2026-09-18-devils-lair-p-checkpoint-player-reset.md`.

Focused tests validate the exact constructor roster, phase5/hash/map21 tuple,
unchanged controller tail, retired objective34, wrong-phase/reference rejection,
complete serialized same-session handshake with an injected delivery failure,
live-owned slot21 versus raw release kind2, and fresh player admission. An
unchanged production-JS test proves death cleanup cannot finish the boss,
checkpoint preserves81kills/3primary/2precision/1death, old-epoch reports cannot
clear guards, all four guards need fresh witnesses, and initial boss clear2
cannot finish the mission.
