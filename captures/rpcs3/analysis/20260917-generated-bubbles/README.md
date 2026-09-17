# Generated bubble initialization — RPCS3 evidence

These are private-server/emulator trials, **not hardware captures**.
Headless custom RPCS3 0.0.42-1-8c36f4a6 on a7950x, PS3 Destiny 1.24,
UUID `PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`. Existing executable provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client gameplay patches were used.

- `tower-generated-trials.json`: generated-roster Hangar and North round trips,
  protocol checks and exact NPC OCR. North's old byte-size verifier rejected
  its991-byte/75-record initialization; decoded-record reanalysis passes. The
  original driver verdict is retained, not relabeled.
- `tower-generated-*.jpg`: Amanda after Hangar dwell, Eva after repeated North
  entry, and Rahool after returning from North.
- `guardian-generated-trial.json`: reset-only outdoor loading stall with139
  initialized sensors, four-trigger intervention, successful 24-hop rifle route,
  and four subsequent encounter-trigger checkpoints.
- `guardian-reset-loading.jpg` / `guardian-trigger-spawn.jpg`: before and after
  the server-only trigger intervention, before any position write.
- `guardian-rifle-fired.jpg`: acquired rifle after a real controller test fire.
- `guardian-dreg.jpg`: level 1 Dreg approaching/attacking after the corridor route.

Tower used the isolated seeded Titan; Guardian used `guardian-intro` and its
`titan-intro` character. Travel used measured guarded physics relocation plus
controller inputs. The Guardian enemy trial used bounded vitality assistance;
it was restored afterward. No full-mission completion or new multiplayer trial
is claimed. Full traces/temporary databases remain ignored; normalized verdicts
include trace hashes. See `progress_logs/2026-09-17-generated-bubble-initialization.md`
for exact implementation limits and reproduction.
