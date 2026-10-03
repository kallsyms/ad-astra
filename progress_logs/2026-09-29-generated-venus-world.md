# September 29: generated Venus world entry and movement

One baseline Ishtar Collective launch restored the historical Venus world/HUD
milestone with the generated server. The character remained connected for
397.489 seconds after Launch, rendered terrain and a first-person rifle/ammo
HUD, and moved 3.245 metres through a measured 1.2-second controller input.
The Level Up tutorial overlay remained visible. This is entry and movement
acceptance, not mission completion or full retail wire parity.

The Director request selected activity3399843403/type1686739444 at frame175.
The first auxiliary committed Current80 at frame301; the primary followed at
frame309. A second auxiliary carried foreign Current80 and its own Requested224
without the previous competing-scene rejection. Current224 was not exercised:
standing at the spawn with Requested224 can be ordinary future preload, and
is not evidence of a stalled transition. The final trace contains94 C06 reports
on the source auxiliary and two on the primary. Read-only native inspection
found350 sensors and zero initial_pending sensors.

Measured pose before controller movement was
[-79.66891479492188,-677.9973754882812,11.026928901672363], and afterward
[-79.66873931884766,-674.7772216796875,10.625177383422852]. Screenshots independently
show changed viewpoint/position. No memory writes, assists, force patches,
fabricated peer participants or diagnostic peer flags were used.

## Exact provenance and evidence

Compact evidence: `captures/ps3/analysis/peer-parity-20260929/venus-generated-world-proof.json`.
Checked source manifest:
`64a05dcb6a2bf7ea69526a957bfb2b03b300865094dd781437c50cf6501dcbd8`.
Candidate server SHA256:
`c005c76778807f4a7d5d0940e50c8f60ecd4f591eb363104b78a3cd5b4425800`.
Starting DB backup SHA256:
`3b36b5dd008736b065584aa53c7b00def2f2d3f4633c0f6818c64920b53faa86`.
This is the same destination baseline as the preceding two trials, with the
imported level40/light8 Titan2000000011f35ec8; its progression was provisioned.
Custom RPCS3 used both PPU and SPU LLVM. Runtime binary hashes and restoration
hashes are in the compact evidence. ELF patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Bulk ignored evidence is preserved on a3950x under
`/home/nickgregory/d1-generated-acceptance-20260926/venus-monitor-20260929/`:
`first-attempt.jsonl`, `first-world.png`, `after-measured-move.png`, `final.png`,
`pose-before.json`, `pose-after.json`, `native-sensors.json`,
`native-goal-member2.json`, `RPCS3.log`, `server.log`, `post-trial.sqlite`,
`runtime-provenance.json` and `cleanup-receipt.json`. Trace SHA256:
`cb1a501650fc2fe4695459582bc460474b8c33235774d63b625f045b2dfbe12a`.
The parent reviewer independently viewed the first-world and measured-movement
images. Local current.png from the failed ENOSPC transfer is stale and is not
trial evidence.

Small JPEG derivatives are retained at
`captures/rpcs3/analysis/20260929-generated-venus/venus-first-world.jpg` and
`captures/rpcs3/analysis/20260929-generated-venus/venus-after-move.jpg`.
The compact JSON records both derivative and original PNG hashes. Its `source`
object identifies the tested candidate; `restored_baseline_files` separately
identifies the files restored after teardown.

Setup failures were not gameplay attempts: a provisioning-DB hash mismatch
stopped preflight before changing runtime; an RPCS3 process exited before boot
because docker exec omitted the existing Qt plugin path; a menu helper timed
out during LLVM compilation and was resumed against the same running game.
There was one actual activity launch. All control used tools/rpcs3ctl.py and
the existing measured menu helper, followed by bounded ordinary stick inputs.

Both owned containers were stopped. Server binary/start script and client
configuration/launch script were restored and their baseline hashes verified.
No unrelated emulator/container was controlled. Static full-window parity,
other full local sensor states and mission results acceptance remain queued.
