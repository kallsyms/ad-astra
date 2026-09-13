# September 13: hunk isolation and standalone RSX repro

## Scope and setup

User requested independent hunk testing at Steppes, renderer-vs-RSX
classification, and a standalone test following the hardware tests in RPCS3
PR #19190. Work started September 12 local time and continued September 13.
Used the custom headless a7950x emulator and `tools/rpcs3ctl.py`; no subagents.

Game ELF provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Used the existing isolated graphics-test DB/server. No server or game patches.
Local working evidence: `.d1/runlogs/graphics-hunks-20260912/`.

## Steppes matrix

Same default spawn, RCB/WCB on, strict options off, 100% scale. Fresh launches
use `tools/rpcs3_dark_within.py --stop-after-load`. The original backup filename
was not recognized by the memory helper as an owned `rpcs3` process, so its
actor gate timed out despite reaching Steppes; its screenshot visibly reproduces
the band. Subsequent candidates used a directory with binary basename `rpcs3`.
One timestamp launch began before the emulator start finished; it was discarded
and repeated. No failed run is claimed as an automatic launch success.

| Shared gather exclusion | Vulkan timestamp preservation | Compiler | Steppes band |
|---|---|---|---|
| No | No | Async | Present |
| Yes | No | Async | Absent |
| No | Yes | Async | Absent |
| No | Yes | Legacy | Absent |
| Yes | Yes | Async | Absent |

Prior testing recorded the band with gather-only + Legacy, and no band with
both + Legacy. See `progress_logs/2026-09-12-rpcs3-scene-artifacts.md`.
All rows in the table above were freshly tested in this pass. Spawn/settled
images are under `captures/rpcs3/analysis/20260913-rsx-alias-repro/steppes/`.

The timestamp-only fix is sufficient for Steppes in both tested compiler modes.
The shared gather hunk is not required for this reference. Its independent
policy merits are not asserted or tested across other games/backends.
The minimal upstream candidate is now
`patches/rpcs3/vulkan-preserve-render-target-read-timestamps.diff`.
It applies cleanly against base `8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`.
The previous two-file diff and patch remain as historical artifacts.

Emulator SHA256:
- Neither: `4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd`.
- Gather-only: `428fca66362ad98b009f776210bd1a7c45e74e421564449551793028d8e01f0d`.
- Timestamp-only: `2fbb4601fd0cb7d72751293bfabbc439c0af515717ffe3de848aaa205492a1ec`.
- Both: `1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`.

## Standalone program

Source: `tools/rsx_alias_repro/`. No game data or patched game executable.
The PR's source attachment uses PSL1GHT and writes explicit result files; its
second attachment is a SELF only. Download URLs are recorded in the test README.

No ready SDK was installed. Obsolete Docker image pulls failed (missing tag /
schema-1 image). Used the published bucanero/ps3toolchain 2020-08-31 Linux archive
plus NVIDIA Cg 3.1 April 2012, isolated under the host `rsx-repro-sdk` directory.
The raw linked ELF initially failed import setup; adding the normal PSL1GHT
`sprxlinker` step fixes startup. Both ELF and signed SELF are built.

A separate `d1-rsx-alias-repro` container isolates configs, PINE state and files
from the Destiny run. It uses the same custom binary candidates, own config
overlay, headless Xvfb, and no network access. Test config: Vulkan, Legacy shader
compiler, RCB on, WCB off, strict flags off, 100% scale. WCB-on makes this small
example pass in the uninstrumented original Vulkan build. This differs from
Destiny's repro configuration and is documented explicitly.

The test initializes red memory, creates an older 120x8 target B at row42,
then a newer 128x48 blue target A. Both use 512-byte pitch. It samples a 128x64
texture into another target, blits into a separate readback allocation, and
writes all pixels to disk. Cases include no mutation, a CPU write outside A
inside B, a genuine CPU overwrite of A, and an NV0039 write outside A inside B.
Version4 waits for a backend completion label before CPU accesses.

Version1 used direct CPU readback. That yielded zeros with WCB off, so it was
replaced with explicit GPU blit readback; its apparent WCB-on CPU-overwrite
failure is not retained as proof of a separate renderer bug. Version3 introduced
that readback; version4 adds explicit backend completion. A temporary small-
surface barrier logger observed B's tag being promoted above A's on a read.
The diagnostic source was removed and the timestamp-only source rebuilt.

Uninstrumented version4 full-pixel comparison:
- Original Vulkan: no-mutation and CPU-overwrite controls pass in the retained
  paired run; CPU-outside and NV0039-outside cases each have720 wrong red pixels
  at x0..119,y42..47. An earlier original run also failed the no-mutation case.
- Timestamp-only Vulkan: all four cases, 32,768 total pixels, match expected.
- OpenGL: relevant outside-write cases and CPU-overwrite case match, but the
  first control is red throughout. OpenGL is therefore NOT claimed to pass the
  entire suite. Used Mesa llvmpipe 23.2.1/LLVM15 because this is headless Xvfb.
  Initial OpenGL startup lacked Qt plugin lookup; setting QT_PLUGIN_PATH plus
  xcb_glx/Mesa selection enabled the run.

OpenGL's analogous memory_barrier initialization already calls `on_write()`
without a fresh tag. This and the minimal Vulkan fix implicate the Vulkan
backend's bookkeeping, not incorrect interpretation of an RSX command.
The synthetic failure occurs without Destiny, networking, async compilation,
or game-specific addresses. A real hardware comparison remains valuable.

Durable evidence: `captures/rpcs3/analysis/20260913-rsx-alias-repro/`.
Version3 exploratory results are identified as such; final paired results are
`original/results-v4.txt`, `timestamp/results-v4.txt`, and the `*-v4/` pixel
reports/images. The verifier exits1 on the original result and0 on the fixed
result; it checks every pixel rather than just the overlap counter.

## Hardware and handoff

`ps3` did not resolve on either host. `192.168.1.195`, the address in earlier
capture tooling, did not respond and had an incomplete ARP entry. An async
question asked the user to power on the console or provide its current IP.
No hardware program was uploaded or executed. Do not describe the expected
image as hardware-confirmed. ELF/SELF and checker are ready for that comparison.

The normal runtime binary remains the earlier verified two-file build; the
minimal one-file candidate is preserved separately. The timestamp-only change
was not independently retested in the Lunar corridor in this pass. All owned
emulator/server/build processes are stopped on handoff; unrelated services and
the normal runtime container are preserved.

### Packaging validation

The first signed SELF failed RPCS3 loading. Repeating the SDK's normal strip,
sprxlinker, then make_self sequence fixes it. The Makefile now performs that
sequence. The signed SELF completed all four cases with the expected overlap
counts on timestamp-only Vulkan. This was tested in a short-lived
`d1-rsx-alias-package` container because the first test container's Xvfb lock
prevented a clean restart; both test containers are stopped at handoff.
The downloadable bundle contains this validated SELF, the tested ELF, source,
full pixel results and minimal diff. No SDK libraries or game data are bundled.

## Hardware availability follow-up (2026-09-12 evening)

After the user powered on the PS3, `http://ps3/` and FTP responded. Uploaded
the identical version-4 signed SELF to `/dev_hdd0/tmp/rsx_alias_repro.self`;
FTP readback SHA-256 matches the validated emulator SELF:
`84f4a8ea5f3ab0867c066df8ca4b3c6ed97f94970437cfb6a307acdc682cdc20`.

The existing PKGLAUNCH application is installed. webMAN
`/mount.ps3/dev_hdd0/tmp/rsx_alias_repro.self` updated its `USRDIR/launch.txt`
to this test; the previous launch file was backed up in the local run directory.
The console was still at the local User 1 / User 2 login screen. Remote pad
Cross/Accept and XMB commands did not advance it; requested local user selection.
No result file exists yet, so hardware execution/validation remains pending.
Working evidence is under `.d1/runlogs/graphics-hunks-20260912/hardware/`.

## Physical PS3 validation completed (2026-09-13)

After the user selected a local console user, webMAN
`/play.ps3/dev_hdd0/tmp/rsx_alias_repro.self` successfully launched the same
version-4 SELF validated in RPCS3 (SHA-256 unchanged from the upload record).
The unmodified program completed all four cases, wrote END, and returned to
XMB. Retrieved the log and four 32,768-byte ARGB files over FTP.

`tools/rsx_alias_repro/verify.py` reports zero mismatches across all 32,768
pixels. All four raw readbacks are byte-for-byte identical to the retained
timestamp-only Vulkan results. Original Vulkan differs in cases 1 and 3,
with 720 stale red pixels in each blue overlap region. Thus the expected
ordered-write result is now hardware-confirmed, supporting the Vulkan
read-initialization timestamp fix without changing shared RSX semantics.

Durable evidence: `captures/rpcs3/analysis/20260913-rsx-alias-repro/hardware-v4/`
(raw readbacks, log, PNGs, checker report); parent `validation.json` records
SELF and readback hashes. The downloadable repro ZIP was updated with this
evidence and the README. The earlier hardware-unavailable statements above
record the previous attempts and are superseded by this result.

Restored PKGLAUNCH's previous `launch.txt` from the saved backup. The console
is back at XMB; the standalone test SELF and result files remain in its tmp
directory for reuse. No emulator or game server was started in this follow-up.
