# 2026-06-19 RPCS3 Clean ELF And Branch Check

## Context

The game appeared frozen during the quest/inventory/NPC research pass, so I
checked whether the active local setup was accidentally running a marker EBOOT,
RPCS3 hook build variant, or unreverted exploratory server state.

## Branch State

- `main` points at `684ff92 Revert "WIP v2 destination research"`.
- The active research branch is
  `research/quests-cutscenes-inventory-npc-20260618`, with `main` as an
  ancestor. The exploratory changes are isolated on the research branch.
- `git status --short` was clean after the documentation checkpoint
  `07e41b5 Record quest package runtime split`.

## RPCS3/ELF Checks

Non-invasive RPCS3 checks:

```sh
python3 tools/rpcs3ctl.py discover
python3 tools/rpcs3ctl.py status
```

Results:

- RPCS3 binary:
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app/Contents/MacOS/rpcs3`
- Default Destiny boot target:
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN`
- Final status after the static commands finished:
  RPCS3 is not running, no tracked PID, no detected RPCS3 processes.

Hash check:

```sh
shasum -a 256 \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.elf" \
  .d1/ps3-capture/EBOOT.1.24.elf
```

Results:

```text
81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c  .../EBOOT.BIN
e14e1cedaf85a10ef08a3d4b86d86ff942f222cd27fde9a68d612947169846c6  .../EBOOT.elf
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8  .d1/ps3-capture/EBOOT.1.24.elf
```

`EBOOT.d1serverbase.elf` is not present in the RPCS3 install directory. The
default boot path is therefore the explicitly named `EBOOT.BIN`, not the old
serverbase artifact.

Static current-boot check:

```sh
python3 tools/analyze_item_action_dispatch.py \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  --dump-table-cases 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14
```

Result: the script accepted `EBOOT.BIN` as the current default RPCS3 boot ELF
with sha256 `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
The inventory action table and token wrapper anchors matched the expected
clean/static addresses. This does not prove all possible client code is
unmodified, but it rules out the marker/RSP inventory-dispatch EBOOT variants
as the default boot target for the current setup.

## Interpretation

The immediate freeze suspicion is more likely server/replay state or ordinary
RPCS3/runtime instability than an accidentally running diagnostic marker EBOOT.
For future live private-server behavior checks, use the default
`EBOOT.BIN` unless a narrowed marker question explicitly requires a named
patched EBOOT.
