# September 12: async flashing follow-up

User requested a code fix instead of selecting the legacy shader compiler.
This follows `progress_logs/2026-09-12-rpcs3-scene-artifacts.md`.

## Diagnostic and first normal run

Restored `Shader Mode: Async Recompiler (multi-threaded)` in the runtime
container. Kept RCB/WCB enabled, strict flags disabled, eager descriptor
updates enabled, and the final render-target patch unchanged. Used the custom
headless build on a7950x and `tools/rpcs3ctl.py` throughout. Game ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The existing isolated graphics-test database was reused; no server changes.

A temporary diagnostic in `VKGSRender::load_program()` logged null pipelines.
The final render-target patch with this diagnostic produced zero bright frames
among 2,231 interior frames. Of the logged null results, 2,828 had shader objects
(pipeline pending), while 2,012,158 had null shader objects (the existing malformed
fragment-program guard rejected them). The final ordinary pending-pipeline miss
was at emulator time 229.840129 seconds. This diagnostic changes timing and is
not itself a fix; it has been removed from the build source.

The normal, uninstrumented final binary
`1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`
with async compilation produced zero bright frames among 2,243 after the indoor
checkpoint, maximum ROI YAVG 30.2162. The five-hop graphics route passed, the
Steppes spawn was visually reviewed, and the normal indoor observation lasted
about 75 seconds including the final hop and 60-second idle interval.

Local working evidence is under `.d1/runlogs/graphics-async-flash-20260912/`.
The previous investigation had only tested the final timestamp fix with legacy
compilation; its async controls used the earlier CPU-only exclusion without
timestamp preservation. A rollback control is needed to separate that code
change from shader-mode effects.

## Rollback result and final deployment

The rollback binary `428fca66362ad98b009f776210bd1a7c45e74e421564449551793028d8e01f0d`
retains the CPU-only shader-read exclusion but lacks timestamp preservation.
With the same async configuration it reproduced **87 bright frames among 2,246**,
maximum ROI YAVG 169.461. Visual review at video time 100.467 seconds confirms
the exact x0..800, y360..645 unshaded rectangle. This supports the timestamp
code fix for both artifacts; there is no need to alter the async compiler or
add an interpreter fallback. The precise indoor GPU copy remains unisolated,
so the earlier missing-async-lighting-draw claim has been corrected in notes.

Durable metrics and before/after images:
- `captures/rpcs3/analysis/20260912-graphics/async-validation.json`
- `captures/rpcs3/analysis/20260912-graphics/async-rollback-flash.jpg`
- `captures/rpcs3/analysis/20260912-graphics/async-fixed-corridor.jpg`

The diagnostic source was restored and rebuilt; the resulting binary matches
final SHA256 `1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`
exactly. `/run/bin/rpcs3` remains this final binary. Async mode is now persisted
in both the runtime overlay config and host `rpcs3-config/config.yml`. RCB/WCB
remain enabled and both strict flags disabled. No additional emulator code
change is required beyond the already tracked two-file timestamp patch.

Stopped the owned emulator, build container and local graphics-test server.
Deleted the new rollback and diagnostic videos after keeping metrics and the
representative rollback frame. Kept the normal successful recording and a
trimmed `async-fixed-demo.mp4` in the ignored run directory. No game patches,
server changes, or unrelated workspace modifications were made in this pass.
