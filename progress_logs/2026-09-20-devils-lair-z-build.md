# Z corrected Lair stream trial

Root source1a286fb incorporates the one-bit Lair stream-start fix. Full BAP and
game tests on a7950x RAM passed15.706s/1.447s. The deployed binary SHA256 is
`fc061cde51880ba87184d7aea3d9fbf69ed10ee61e9f0818f8211a0e3f31751f`.
The held Sepiks routing candidate is not included.

Z starts a fresh strike through the normal Titan/Director/matchmaking flow,
using the same isolated a3950x container and DB. ServerPID2169497 and custom
RPCS3PID2169508 were started by the owned restart helper. PPU/SPU are both
LLVM; emulator is headless on its existing Xvfb display. The patched ELF's
provenance remains
`patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Y's stopped database was backed up and its remote traces preserved before
rotation. Its local trace mirror was gzip-verified. Eight stale followers of
this run's trace path were terminated; the Z follower is separate.

This records build provenance and trial start only. No Z gameplay or Lair
completion is implied.
