# Restoration — measured combat and guarded target aim

Supervisor procedure for the generated normal163 Dock encounter, validated in
`captures/rpcs3/analysis/20261010-story-restoration-current40/receipt.json`.
Use the measured Restoration approach routes for travel and actual trigger
crossing. This procedure supplements those routes after native Current104 and
Ready13/Started, with ordinary current-generation squad activation.

Stop the visual controller before another controller or camera helper. Qualify
the current player and renew bounded vitality/super assistance when needed;
loading and respawn require fresh ownership checks. Read the current mission
target list, then resolve the intended living actor by its full owner and exact
entity definition. Do not reuse a previous run's owner or an old enemy position.

For a support actor that is visible and reachable from the current floor, invoke
the existing guarded aim helper:

```sh
python3 tools/rpcs3_mission_aim.py --host <owned-host> \
  --container <owned-container> --control <owned-rpcs3ctl> \
  --trace <current-trace> --selector 08c395f3cf0b10f4b3a6a406 \
  --bubble 104 --owner <fresh-full-owner> --definition 80cd02c5 \
  --height 1 --fire-seconds 3 --output-dir <new-evidence-directory>
```

The helper checks current selection, bubble, camera, target generation and
player/target ownership throughout. It writes only guarded player camera angles
and sends actual L1/R1 controller inputs. Preserve the target observations,
angle journal and before/after views. On an identity or visibility refusal, stop
and re-read; do not adopt a different target or blindly retry the same write.
Confirm actual owned kill feedback and the intended current squad's active4 to
clear2 transition in persisted state before claiming that support cleared.

The current40 run's last two support bodies died immediately with this method.
Earlier visual nudging sometimes aimed left of the moving body, despite a room
view that appeared plausible. Riksis was instead killed during a real moving
Striker super; stationary supers were ineffective when knockback displaced the
player. Guarded aim success, ammo depletion or an empty room alone is not proof
of a kill. No enemy vitality layout reconstruction was needed for this run.

After all required clears, verify Mission Complete, both Results reward tiles,
then use the qualified four-second Triangle hold and independently check settled
Orbit and once-only delivery. Capped level40 XP and absent owned quest credit
must remain separate from the new mission award.
