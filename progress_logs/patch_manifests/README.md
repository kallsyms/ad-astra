# Patch Manifests

This directory preserves JSON sidecar manifests for generated or patched EBOOT
ELF files that remain local under `.d1` or the RPCS3 game directory.

The manifests record offsets, old/new bytes or hashes, source/output paths, and
patch intent. They are provenance records only; the corresponding patched game
binaries are intentionally not tracked in Git.

## Layout

- `d1-root/`: older local RPCS3 ELF patch manifests emitted directly under
  `.d1`.
- `ps3-capture/`: 1.24/Taken King capture and local replay patch manifests.
- `ps3-capture-update-ca/`: physical PS3 updated-binary TLS capture patch
  manifest from the update CA workflow.
