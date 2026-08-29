# 2026-08-17 Destiny Retail Freecam Static RE

## Scope

Used headless Ghidra against the existing root `destiny` project and raw PPC
disassembly of `.d1/ps3-capture/EBOOT.1.24.elf` to look for a retained retail
freecam path. Surveyed public Blam-Network work in parallel for alpha-era
terminology and known implementations. Did not modify or restart an RPCS3 run
owned by other ongoing work.

The current-truth synthesis is in `notes/client-freecam.md`.

## Inputs And Method

The analyzed ELF has SHA-256:

```text
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8
```

The existing Ghidra program is `EBOOT.1.24.elf`. Headless queries used the
read-only shape:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath tools -postScript <script> <args> \
  -log /dev/null -scriptlog /dev/null
```

Raw disassembly used LLVM 19 `llvm-objdump`, whose PowerPC decoder was more
useful than Ghidra's incomplete listing around several shared save/restore
stubs. In the main loaded ranges used here, virtual address equals file offset
plus `0x10000`.

Added small reusable headless scripts for reference-only queries, exact word
searches, address materialization, OPD/vtable tracing, scalar-instruction
searches, vtable-family enumeration, and structure-offset clustering. Updated
`GhidraFindAddressLoads.java` so a `lis rA` followed by `addi rB,rA,low` is
recognized even when the destination register changes.

## Search Progression

Initial string inventory recovered the camera-mode names beginning at
`0x01332924`: `following`, `orbiting`, `flying`, first-person, dead, killer,
static, scripted, cinematic, authored, respawning, animated trick, tracked
target, target aligned, game interface, linked flying, and demo.

Direct string references and FNV-1 searches were mostly sterile in the stripped
retail image. Searches included the alpha
`cheat_character_set_debug_state` hash and plausible free/debug/render camera
names; none produced a retail handler.

Two initially plausible local structures were eliminated:

- first-person nondeterministic state at global `0x01ad69a8` is a small
  vector/validity block fitting first-person pose or viewmodel state;
- `player_set_camera_target` stores player `+0x180/+0x1a0` and is consumed as
  a forced player look/aim target, not a view-camera transform.

The productive path was to search for tiny PPC virtuals returning camera-mode
ordinals, follow their OPD descriptors into vtable families, and compare the
candidate method order against inherited Blam camera interfaces.

## Flying Camera Identification

Vtable `0x013eea28` begins with virtuals returning `2` and `3`. Its third
virtual is the large update at `0x00700378`. The following slots implement
target access, vector setters/getters, roll/state changes, and enable bits.
Object fields include a vector at `+0x40`, orientation at `+0x50`, scalar state
at `+0x58..+0x64`, and flags at `+0x68`.

Constructor `0x00700270` installs that vtable after common-camera
initialization, resolves a player index, seeds position/orientation from the
player, and sets flags `0x1c`. Its references at `0x006fc80c` and `0x006fc828`
land in the camera-mode switch. A simpler constructor at `0x00700240` is used
by the initial factory.

The runtime switch at `0x006fc678` indexes table `0x0132a020`. Mode `2` maps to
branch `0x006fc7f8`, which calls the player-aware constructor on the active
director's embedded camera at `director + 0x10`. Wrappers `0x006fcce0` and
`0x006fcd04` select forced and normal switching.

This establishes all of the following without depending on names from a
related engine:

1. retail mode ordinal `2` exists and is named `flying`;
2. a concrete type-2 camera class exists;
3. its update reads input and emits an observer command;
4. the normal director mode setter can construct it from the current player.

## Read-Only Live Check

An RPCS3 process from other ongoing work was briefly available. Only PINE
reads were used. At that instant:

```text
read32(0x01b27fe8) = 0x306e8b70
director vtable    = 0x013eeae8
camera vtable      = 0x013ef1e8
player index       = 0
cached mode        = 9
```

The active camera vtable's first virtual returns `9`, agreeing with the cached
authored-camera mode in that scene and independently validating the recovered
director/camera object layout. The emulator exited before the guarded helper
was ready. A separate v2 server process still belonged to the other run, so no
new emulator was started and no writes were made.

## Experimental Poke Helper

Added `tools/d1_freecam_poke.py` with `status`, `apply`, and `restore` actions.
It validates game ID `NPUB31202`, version `01.24`, and all 18 original dispatch
words before writing. `apply` redirects the table to the native mode-2 branch;
`restore` restores the original words. The helper deliberately does not write
the cached mode or try to invoke PPC code; a normal camera-mode transition is
required to consult the changed table.

The script compiles successfully. Its read-only `status` path was attempted
after the emulator had already exited and correctly failed to connect; no live
write or interactive control result is claimed.

A final whole-ELF displacement scan checked direct `lwz/stw ...,+0x3d8`
accesses. In the recovered camera subsystem, `0x006f9fb0` reads the mode during
initial construction and `0x006fcc88/0x006fccb4` read/write it inside the mode
setter. No independent periodic camera reader was established. The helper was
therefore tightened to leave the cache untouched and to state that an ordinary
camera-mode transition is required after changing the table.

## Public Alpha Survey

No public Blam-Network repository currently contains a Destiny freecam patch,
memory offset, input binding, or handler. `web-tiger` targets alpha build
`36735.13.12.02.1953.alpha` and recovers message NID `1205` / FNV-1
`0x3b43ce9d` as `cheat_character_set_debug_state`, but has no schema or handler
for it. NID `1216` remains unresolved. The retail searches did not find the
known hash or name.

The useful external clue came instead from broader Blam lineage: the camera
enum orders flying as mode `2`, and reconstructed camera interfaces use the
same type/perspective/update/target/vector/enable virtual ordering observed in
the retail vtable. This was treated as a hypothesis generator, then checked
against the actual Destiny PPC implementation.

## Follow-Up

Run the helper in a fresh isolated v2/RPCS3 session, capture before/after
screenshots, and record the controller behavior. If redirecting every mode
breaks UI transitions, reduce the helper to the currently requested mode or a
small gameplay-mode subset based on the observed scene sequence. Once runtime
behavior is confirmed, add a manifest-backed static EBOOT patch rather than
promoting the live table rewrite as validated.
