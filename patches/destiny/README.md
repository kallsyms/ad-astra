# Destiny RPCS3 game patches

These are runtime **game** patches, separate from the emulator source patches
in `patches/rpcs3/`. No modified EBOOT or custom RPCS3 build is needed to apply
the certificate patch itself.

## Install the certificate patch

1. Install your original Destiny game files and the **01.24 update** in RPCS3.
   This patch targets **NPUB31202** with its original updated executable.
   Restore the original EBOOT if you previously replaced it with a patched one.
2. Stop the game. Open **Manage → Game Patches** in RPCS3 and drag
   [`ad_astra_tls_patch.yml`](ad_astra_tls_patch.yml) into that window to import
   it. Alternatively, with RPCS3 closed, copy that file into the `patches/`
   directory inside your RPCS3 configuration directory as `NPUB31202_patch.yml`
   if that file does not already exist. Arbitrary `_patch.yml` filenames are
   not auto-loaded. If the title file exists, use the import dialog to merge
   the patch instead of overwriting it.
3. In Game Patches, expand Destiny / NPUB31202 / 01.24, enable
   **Ad Astra - Disable HTTPS certificate validation**, and apply the change.
4. Configure the private-server network/DNS redirection separately and boot the
   game normally. RPCS3 applies the two instructions to guest memory during
   loading; the original game files remain unchanged. To undo, disable the patch
   and restart the game.

This bypass accepts any certificate presented to Destiny's HTTPS verification
callback, not only Ad Astra certificates. It contains no CA certificate, key,
server address, auth bypass, entitlement change, or gameplay modification.
It does not replace other private-server connection configuration.

If it does not apply, check RPCS3.log for `PPU executable hash` and patch-engine
messages. The expected hash is
`PPU-ac58999f254e8d9dc817426c8c84b068ee8caaea`. Do not replace that hash with an
arbitrary one to force application: another executable may have different code
at these addresses. Other serials/updates need separate validation.

## Provenance and verification

The patch reproduces `tools/ps3_capture_patch_elf.py --disable-validation` for
1.24, recorded in
[`EBOOT.1.24.tlsany.elf.patches.json`](../../progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.tlsany.elf.patches.json).
The original decrypted ELF SHA-256 is
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.
At VA `0x00b2b640`, the original `f821ff51 7c0802a6` prologue becomes
`38600000 4e800020` (`li r3,0; blr`). No other bytes change.

The PPU hash was calculated using RPCS3's `ppu_load_exec` algorithm in
`rpcs3/Emu/Cell/PPUModule.cpp`: SHA-1 of each program header's big-endian
type/flags, plus virtual address, memory size and file bytes for each nonempty
PT_LOAD segment. It is **not** a SHA-1 of the entire ELF file.

Offline validation checks the YAML, original image identity and instructions,
then applies its two writes to an in-memory copy. The result matches the
historical TLS-only ELF byte for byte (SHA-256
`be575aad6397d6b97ab02ad8fd6c1e81daa10cf0a09cddd47c62bedccec2d2a7`).
The format and import instructions were checked against RPCS3's
`Utilities/bin_patch.cpp` and `rpcs3/rpcs3qt/patch_manager_dialog.cpp`.
This packaging change has not had a new in-game connection trial.

## Experimental higher-frame-rate patch

[`60fps_experimental_patch.yml`](60fps_experimental_patch.yml) is a three-write
prototype, **not yet a validated 60 FPS gameplay mod**. Import it through Game
Patches as above and enable **Destiny - Experimental 60 FPS presentation**.
It includes separately keyed entries for the original 01.24 executable and the
local SignOn bootstrap executable. The original entry has only been checked
offline; live tests used the bootstrap image. Do not change the PPU hash to
force application to another build.

Use PPU and SPU **Recompiler (LLVM)**, **Frame limit: Infinite**, **Second Frame
Limit: 60**, and **Vblank Rate: 60**. Keep normal clock scale and the game's
required graphics settings. `Off` and `Infinite` have different RSX event
behavior in the tested emulator; `Off` continued presenting about 30 FPS.
The second limiter caps the otherwise uncapped presentation path.

The patch reduces the scheduler's minimum interval and enables elapsed-time
simulation-tick accumulation, preserving the nominal 30 Hz game clock. The
inventory ran above 30 FPS with approximately unchanged cursor travel, but
the fallback host could not render the Tower at 30 FPS, so a proper 30-vs-60
gameplay comparison remains outstanding. See
[`notes/rpcs3-60fps-re.md`](../../notes/rpcs3-60fps-re.md) for measurements and
limits. Disable the patch and restart to restore the original game bytes;
restore your previous emulator frame-limit settings separately.
