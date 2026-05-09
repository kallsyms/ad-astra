# PS3 Ghidra Workflow

## Binary Preparation

The installed Destiny executable is a PS3 SELF container:

```text
dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN
```

It starts with `SCE\0`, so it is not directly useful as a raw ELF in Ghidra. RPCS3 can decrypt it with its CLI:

```sh
/Applications/RPCS3.app/Contents/MacOS/rpcs3 --decrypt "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

This produced:

```text
dev_hdd0/game/NPUB31202/USRDIR/EBOOT.elf
```

`file` identifies the output as:

```text
ELF 64-bit MSB executable, 64-bit PowerPC or cisco 7500, Unspecified or Power ELF V1 ABI, statically linked, stripped
```

## Ghidra Import

`Ps3GhidraScripts/README.md` says to import decrypted PS3 ELF/PRX files as:

```text
PowerISA-Altivec-64-32addr
```

Use the big-endian variant. The scripts expect big-endian data.

Recommended Ghidra order:

1. Import `EBOOT.elf`.
2. Before auto-analysis, run `AnalyzePs3Binary.java`.
3. Run Ghidra auto-analysis.
4. Run `DefinePS3Syscalls.java`.

The current `EBOOT.elf` project has already had this analyzer workflow run. For any additional binaries/libraries, import through the Ghidra GUI with Computer Use, choose the same language, do not auto-analyze first, then run `AnalyzePs3Binary.java`.

The scripts currently do not support relocations, so imported PRX/SPRX modules may need extra care.

Reference links:

- https://github.com/clienthax/Ps3GhidraScripts
- https://emulationrevival.github.io/guides/wipapps/chonkystation3-guide/
