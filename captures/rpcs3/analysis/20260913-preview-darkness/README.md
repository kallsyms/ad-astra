# Character-preview lighting investigation (2026-09-13)

`hardware-stencil-v7.txt` is the physical PS3 result of the asset-free program
in `tools/rsx_stencil_repro/`. `linux-original-stencil-v7.txt` records the
original legacy shader decoder. `linux-fixed-stencil-v7.txt` adds the KIL
control-bit correction and matches hardware byte-for-byte. The additional
`linux-nooutputs-stencil-v7.txt` includes the no-output program bypass and
also matches. Validate each with that tool's `verify.py`.

The earlier unversioned results are version 4; v6 is preserved as intermediate
evidence. Use v7 for the current comparison. An abandoned null-program depth
write variant hung hardware; the checked-in test uses valid shaders only.

`replay-discard.png` / `replay-return.png` isolate the stencil failure in an
older Linux RenderDoc capture. That capture predates the atlas fix, so it has
unrelated material corruption. `linux-stencil-states.json` records its original
pipeline state. Replacing only the invalid fallback shader's OpKill with
OpReturn lets the light pass write through the correct stencil mask.

`linux-return-preview.png` is a live run with that diagnostic override.
`linux-nooutputs-preview.png` is the subsequent live run with the generic
no-output shader path, without the diagnostic override. Both include the
prior atlas readback fix. `mac-return-preview.png` remains dark despite
corrected stencil; the separate copied-depth format mismatch is demonstrated below.

These are separate live sessions, not pixel-identical synchronized frames.
Game ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

`mac-copy-format-fixed-a.png`, `mac-copy-format-old-b.png`, and
`mac-copy-format-fixed-c.png` form a same-process A/B/A comparison. Only the
deferred copy's descriptor format was toggled. Source-format metadata gives
the dark preview; allocated destination-format metadata gives correct lighting.
Shared stencil and prior atlas/depth-readback fixes stayed enabled. No new
shader-side depth conversion or copy barrier was enabled. See
`notes/rpcs3-preview-lighting.md` for the full explanation.

`mac-final-preview.png`, `mac-final-rotated.png`, and `mac-final-stable.png`
are a fresh run after removing the new diagnostic gates and rebuilding.
The final image follows right/left rotation and a further 30-second idle.
PINE remained running. Binary provenance and exact controls are in
`provenance.json`.
