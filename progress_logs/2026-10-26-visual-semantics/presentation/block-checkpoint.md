# Native case block checkpoint

2026-10-26. Required before every new small live case block. A confirmed R1
shot proves firing; it does not establish that the inactivity watchdog was reset.
Two stationary lifetimes returned to Orbit at about fifteen minutes, and their
later guarded requests were refused rather than applied to another admission.

1. Confirm the leased client, custom RPCS3 executable/UUID, actual in-world
   frame, and fresh private-probe session/Current/epoch/occurrence. Stop an old
   pending request before accepting a new admission; never reuse its baseline.
2. On the visually qualified safe Restoration starting floor, close Nav Mode.
   Read the owned player pose with `actor_snapshot(PineClient(28012),
   discover_actor_address(client))` from the current repo helpers. Supply
   `RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log` and
   `XDG_CONFIG_HOME=/run/client`. Preserve the timestamped UUID, owner reference,
   transform position, view and current admission. This is read-only inspection.
3. Use one bounded left-stick pulse, initially lateral x=0.45, y=0 for 0.25s,
   on that known safe floor. Clear input and take a second read-only pose and
   full screenshot. Require a finite, observed position change (at least 0.05m,
   at most 2m); a controller call returning success is insufficient. If the
   guard, ownership, floor or displacement is not qualified, stop the block.
4. A bounded opposite pulse may return toward the starting point after the
   first displacement is confirmed. Clear input and record the actual settled
   position. Do not blindly repeat corrections or write position/idle memory.
   A real bounded jump can additionally demonstrate movement, with an observed
   intermediate height change and subsequent settled landing. R1 fire/reload
   may be used toward the qualified empty view; confirm the ammo change when
   claiming firing. These inputs occur between comparisons.
5. Re-establish the fixed camera and actual HUD acceptance precondition. Capture
   a new A frame after movement. Every A/B/A within the following small block
   keeps that view and admission fixed. Complete the block promptly (normally
   under 60s), then repeat this measured checkpoint before another block.
6. A private runner must require a matching checkpoint for its session and
   Current, with the measured-pose evidence less than 90s old. Missing/stale
   checkpoint, no measured movement, changed admission or a refused publication
   stops the runner. No fake inputs, disabled inactivity checks or idle-memory
   writes are permitted.

All captures use the full case ID, stage and attempt in their filenames. Check
that each destination is absent before invoking rpcs3ctl, then record the
original SHA-256 and capture timing immediately. Refuse existing paths. Copy or
package a screenshot only when its recorded hash matches; never silently
replace a lost supporting frame. The earlier naming loss remains documented in
`P02-active-capture-recovery-002.json` and the frozen-result integrity addendum.
