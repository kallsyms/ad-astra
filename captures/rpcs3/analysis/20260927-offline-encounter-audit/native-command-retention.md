# Native command storage and publication

Read-only Ghidra analysis used the existing a7950x project copy and
`netbugz/ghidra-mcp:7.0.0`, image SHA256
`c6985e688a1b975634ca3f208d40cb346db00b16117c48c6123b8dc8635ccb7e`.
Analyzed ELF SHA256:
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Provenance: [CA patch manifest](../../../../progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
No game binary was changed. All20 project files still match the original hash
manifest. Each bounded6GiB/4CPU container exited and was removed.

The native branch chain distinguishes these operations:

- `001db1a8 -> 00278d74 -> 00277dec -> 00e30738` decodes schema objects.
  `00e30738` copies source storage to destination when they differ. Its counted
  child traversal reads the active count from the already-decoded parent field.
  For each presence-gated array slot it reads a bit through `00bef1e4`; zero
  advances without invoking the slot decoder or clearing that slot. The loop
  stops at the active count without clearing remaining native-capacity slots.
- A present type38 entry invokes `00e45744`: read key/value selectors, call
  `0028a2a4` to set selectors and clear that slot's payload, then decode the
  selected key/value schemas. An explicit empty command is a present selected
  type; an omitted entry is not that operation.
- `001dbcbc -> 002785e4` resets authority. `002785e4` zeroes schema storage,
  obtains its native type, and invokes recursive construction `0010ed4c` when
  required. Thus an absent slot on reset uses native constructor state, not
  the previous command. The final selector/default of a fresh omitted slot was
  not separately assigned a semantic name in this stage; the server continues
  delegating never-published slots to the native constructor.
- Previously established `00256e30` compares authority+B0 with runtime+118;
  a new revision loads authority+B4 as the starting cursor. `00287cb4` copies
  the fixed command storage and count, then initializes the supplied cursor.
  `00288048` advances it. Revision changes do not reset schema storage; equal
  revisions do not replay the full vector solely because it is retransmitted.

Independent command examples: May28 activationframe2276/unloadframe2366 and
July30 activationframe4439/unloadframe4548. Both activation vectors contain
seven entries, including type80800335 pair(3,3) at slot3. Unload supplies five
entries at revision2 with slot3 absent. That slot remains the prior pair in
native storage. May combines the unload actor and squad update; July's actor
appears separately, another reason not to hard-code packet grouping.

The server now keeps active entries and an inactive tail separately. Shrink or
zero count changes only active length. A later omitted slot can recover its
retained value. Serializing a reset cannot preload the inactive tail without
changing active count; the server therefore retains that tail and explicitly
publishes its values when later growth makes them active. This is an intentional
state projection, not byte equality for native inactive memory.

Full analysis logs remain under task-owned a7950x
`/dev/shm/d1-guardian-ship-re-20260927/scratch/`:

| Log | SHA256 |
| --- | --- |
|`encounter-fields-stdout.log`|`7769930e823b7af87a64e29ea0a5655fe3de0ea4ec38490467bf92892add1db5`|
|`encounter-cursor-stdout.log`|`861089b1ac69da61cbfb0e063a23327cf55e11e1462a43c442f444693370f9af`|
|`encounter-decode-stdout.log`|`15f6b20af682cc1a0e09fbce5f61c7aa853a3fb1b1ac9482d4b02ac9b4fd3234`|
|`encounter-ctor-stdout.log`|`fab983469e5567173e651ba3b47f92a31f505bb55127cf343ae42948aef071a7`|

Command shape: `analyzeHeadless /work/project destiny -readOnly -noanalysis
-process EBOOT.1.24.elf -scriptPath /work/scripts -postScript
PublicWorldDecompile.java ADDRESS...`. That existing helper suppresses the
misclassified ABI register-save call only inside the disposable analysis view;
changes are discarded. Ordinary `GhidraDecompileFunction.java` was sufficient
for the type38 selector/slot reconstruction functions.
