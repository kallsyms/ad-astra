# Vulkan atlas readback correction

`mac-before.png` is the original Mac inventory preview after a fresh shader
cache. `mac-after.png` and `mac-after-rotated.png` are the corrected clean Mac
build. Both use the same level-2 Titan; the old preview shader workaround and
Force CPU Blit are disabled. The prior Tower depth fix remains enabled.

The synthetic test requires no game assets. `linux-original/` and `mac-fixed/`
contain all four output buffers (gzip-compressed big-endian ARGB), guest logs,
and independent verifier results. Decompress each directory's `.argb.gz` files
and run `python3 tools/rsx_blit_pitch_repro/verify.py <directory>`.
Expected exits: Linux original 1; corrected Mac 0. The original Mac atlas and
guest log are also retained at this directory's root.

The old atlas loses 12,288 of 131,072 pixels on both platforms. The corrected
Mac loses none; three simpler controls pass in both versions.
No physical PS3 or corrected Linux binary was tested for this new repro.

`metadata.json` records the emulator base, patch, executable hashes, and settings.
The full custom source tree has preexisting local modifications; the supplied
upstream diff isolates this correction. Source/build instructions live in
`tools/rsx_blit_pitch_repro/README.md` and
`notes/rpcs3-preview-atlas-readback.md`.

The live validation helper is retained as the exact run recipe. It assumes the
run-directory paths and orbit checkpoint created during this investigation,
captures while rotating in both directions, and rejects stale screenshots.
`mac-live-validation.jsonl` records eight alternating five-second sweeps and
the 30-second final idle hold, with a new screenshot timestamp at each checkpoint.
`mac-after-rotation8.png` and `mac-after-idle30.png` retain the final checks.
Game binary provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

These results establish the atlas corruption fix, not hardware-correct overall
preview lighting. The remaining dark armor is visible in the after images.
An optional Tower regression launch ended with `baboon` during loading, so
there is no new in-world Tower comparison in this evidence set.
