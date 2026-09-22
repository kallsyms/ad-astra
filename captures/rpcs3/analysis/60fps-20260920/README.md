# Native frame-rate patch trials, September 20, 2026

These are compact derived measurements from RPCS3, **not hardware PS3
captures**. The prototype is not yet a validated 60 FPS gameplay mod.

- `cursor.json`, `jump.json`, `look.json`, `walk.json`: output of
  `tools/rpcs3_timing_compare.py`. Each comparison reports no Core/Video
  configuration differences. The three guest patch writes are the A/B variable.
- `cursor.jpg`: fixed-wall-clock screenshot pairs, stock on the left,
  patched on the right. Cursor travel is approximately equal at 30 versus
  45.5 presented frames/sec. Character animation and tutorial timing differ;
  RGB image difference is not itself a correctness criterion.
- `environment.json`: non-secret Core/Video settings, emulator SHA256,
  and the separate uncapped patched title-screen trial. The title trial used
  Second Frame Limit 0; the paired action trials used 60. The high title FPS
  is not evidence of 60 FPS in-world behavior.

All paired runs use A3950X, an RTX 2060 SUPER, an isolated NVIDIA Xorg display,
1280x720 output, custom RPCS3 0.0.42-19737, PPU/SPU LLVM, and the same disposable
server DB / level-2 Titan. Server binary revision:
`9e9831aeac0d603e2dbed9cf9e7bd4dbf6fde7d5`. The local current Go build ran out of
Mac disk space, so both arms deliberately used that previously built binary.

Game image: `EBOOT.1.24.signon8443.signedmanifest.elf`, SHA256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`;
PPU key `16bfd19e9cba9a54ef537362c565c6b22e70b07a`. Existing bootstrap provenance:
[`manifest`](../../../../progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
The FPS modification was applied using native YAML, without rewriting that ELF.

The baseline world comparison is the clean repeat after guarded restoration
to Tower spawn `(-0.439083457, -42.50377655, -1.365134001)`, yaw
`1.547254443`, pitch `0`. Discovery and physics ownership checks succeeded;
no hard-coded actor allocation was assumed. The preceding baseline jump
coincided with sampling-profiler diagnostics and is excluded from these files.
The candidate uses a fresh natural Tower spawn and the same jump/turn/walk
sequence. Inputs are Cross for 0.12 seconds, right stick X=200 for two seconds,
and left stick Y=0 for two seconds; neutral byte is 128. Inventory uses left
stick X=200 for 0.6 seconds. Every trial starts input at t=2 seconds.

The scripts acquired 40 screenshots/800 telemetry samples for each eight-second
world action, and 25 screenshots/500 samples for each five-second cursor test.
Largest screenshot capture time was under 94 ms. Frame files and absolute-time
sampling records remain in the ignored/private remote run archive; each JSON
preserves selected screenshot timestamps and comparison statistics.

Important limits:

- Tower rendering only reached roughly 19–21 FPS. Stock simulation also ran at
  21 ticks/sec, while the patch advanced about 30 ticks/sec. Therefore these
  world trials diagnose clock behavior; they do not prove equal movement speed
  between sustained 30 and 60 FPS.
- Jump height is nearly identical; yaw change differs by about 0.7% in the clean
  repeat. Walking reaches farther under the patched clock, including stairs.
- Cursor position was assessed visually. The existing generic cursor detector
  confused armor/stat widgets with the cursor, so no false precise pixel result
  is included.
- The completed-buffer sequence may skip numbers and is not a frame counter.
  Sampled flip-request changes are a lower bound, cross-checked against the
  emulator FPS overlay. Neither proves interpolation at every presented frame.
- A separate title trial overlapped menu automation and was marked invalid.
  Early ImageMagick screenshot trials missed 0.2-second cadence. Neither is
  used in these comparisons.

See [`current RE notes`](../../../../notes/rpcs3-60fps-re.md) and
[`patch`](../../../../patches/destiny/60fps_experimental_patch.yml).
