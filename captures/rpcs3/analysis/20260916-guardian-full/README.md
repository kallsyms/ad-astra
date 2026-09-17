# A Guardian Rises live evidence — September 16–17

Headless custom RPCS3 on a7950x, isolated local server and intro Titan.
The client binary uses the existing manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The RPCS3 renderer dependency-cycle correction is separately recorded under
`patches/rpcs3/`; no new mission or enemy client patch was applied.

## Successful playable mission trial R

- `r-route-proof.json`: 87 unique measured checkpoints, with one guarded resume
  at the Breach entrance. The failed first segment is retained, not relabeled.
- `r-final-enemies.png`: final room enemies, including Rahn's shielded figure.
- `r-departure.png`: actual ship departure cinematic.
- `r-rewards.png`: Activity Rewards with 8 kills, 2 precision kills, 0 deaths
  and Arcadia Class Jumpship.
- `r-mission-summary.png`: mission name and matching statistics, 25% precision.
- `r-completion-proof.json`: all five final groups cleared, movie started and
  retired, zero pending initial sensors, and reward state before/after Continue.

Movement used measured player-memory hops with ordinary inputs at boundaries.
Luna used a continuous low-reasoning visual conversation. Final combat also
used supervised camera aiming with normal controller fire, and bounded player
vitality assistance. Enemy health, ammo and mission completion were not poked.
This verifies an assisted mission run, not unattended Luna combat reliability.

Continue delivered/equipped the ship, then selected the separate City arrival
activity1856964953. Its unsupported server fallback timed out. That following
activity/Tower arrival is not verified; the proof explicitly records false.

Earlier G/K/L/N/O/P artifacts preserve narrower checks and failed final loads.
In particular O/P's successful travel and combat are not departure evidence.
See the chronological log `progress_logs/2026-09-16-guardian-full-mission.md`.
