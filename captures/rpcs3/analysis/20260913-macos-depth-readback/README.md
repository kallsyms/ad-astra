# Tower fog: headless Mac versus Linux

- `mac-before.png`: same-session source-depth correction disabled. The Tower
  is obscured by white rectangles and blue-grey haze.
- `mac-after.png`: correction enabled again without character movement. The
  plaza is visible.
- `linux-reference.png`: live native NVIDIA/Vulkan Tower spawn. RenderDoc's
  capture overlay is visible. This is a separate session/frame, not a pixel-
  identical control for animation or lighting time.
- `depth-before.json`, `depth-after.json`: eight PINE float32 samples from the
  derived distance texture at guest `0x341bf000`, 1024 × 624. Each tuple is
  `[pixel_x, pixel_y, distance]`. The `mode` field records the temporary hook
  gate; it is not a user-facing RPCS3 setting.
- `distance-statistics.json`: full-buffer quantiles, distinct-value counts,
  encodings, and raw-buffer SHA-256 hashes for the separate stage captures.
- `depth-final.json`: the same eight positions after rebuilding with the
  temporary source-hook disable gate removed and starting a fresh game.
- `mac-final.png`: the cleaned build in a fresh headless session, 65 seconds
  after reaching Tower spawn, with no GPU dump probes enabled.

At pixel `(512,550)`, disabling the correction gives about `56005`; enabling
it gives `5.442`. The change is in the input to lighting, before presentation.

Mac: Apple M2, custom RPCS3 based on commit
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`, default installed MoltenVK ICD
(reported driver 0.2.161), native offscreen/headless Vulkan screenshots, legacy
shader recompiler. No desktop login. No material YAML workaround enabled.
Linux: a7950x RTX 3060 Ti, existing custom RPCS3 in
`d1-bubble-20260910b`, Vulkan/Xvfb. Both run Destiny 1.24 and load the Tower.

Client patch provenance:
[`EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`](../../../../progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
Tower spawn position: `[0.09643185,-44.82763672,0.41579264]`, camera mode 0.

The full RenderDoc capture and raw intermediate buffers remain ignored local
working data. Linux frame 7618's main lighting draw is event 10541; distance
input 01 is R32F resource 271662. Mac's equivalent is texture slot 2. The local
run directory is `.d1/runlogs/macos-tower-20260913/`. RSX replay captures were
not valid controls: they failed even on the working Linux backend.

For depth statistics, implementation, and limitations, see
[`notes/rpcs3-macos-depth-readback.md`](../../../../notes/rpcs3-macos-depth-readback.md).
The patch includes earlier local prerequisites; the new source-metadata hook
was isolated by the off/on test. A clean-tree build of the consolidated patch
has not been performed. Remaining character-preview speckling is outside this
verified Tower fog correction.
