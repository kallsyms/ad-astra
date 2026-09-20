# 2026-09-20: U Walker exit shutter, bounded command candidate

No emulator inputs, memory writes or gameplay changes. Exact metadata:
[receipt](devils-lair-20260918-evidence/u-blast-door-candidate.json).

The closed lower shutter observed after U's actual Walker victory is consistent
with authored Blast door22, `3c3ec728:4:22`. Config80cb8f13 has a typed80800906
attachment at **(19.5,-359.399994,9.400001)**, quaternion
(0,0,-.70710677,.70710677), scale1. This is separate from Lair door26 near
(-5.032,-372.566,24.5). Neither placement is a safe player landing.
The [original D1 guide](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-01-earth-26/strike-01-the-devil-s-lair/)
describes passing through the large door behind the defeated Walker, then
corridors leading to another door at Sepiks. This supports distinguishing the
two doors; it does not identify their wire commands.

Native Blast22 initialization/restoration uses generation1/enabled with
8080279a fields6/7/8 **[1,0,0]**. Thus field6=1 alone must not be called an
open command. Captured Warmind door0 remains generation1/enabled while its
third triplet changes **[0,0,0]→[1,0,1]** at58520, after the pipe squad clears.
The current bounded analogous Blast candidate is **[2,0,1]**, preserving every
other authority field. Incrementing field6 follows observed updates elsewhere;
its exact semantics, and whether field8=1 opens this prefab, remain unproved.
No candidate command was implemented or sent by this audit.

The existing entity80aad73d and attachment80ccb1dc share generic component
808006f9/config80aad785. Base additionally uses808006cd/8080079a; attachment
uses808028ef. Their extracted property descriptors supply numbered component
ports, not names or a proved mapping from authority8080279a to an opening
animation/collision change. Read-only headless Ghidra could not open its
temporary database due `No space left on device`; no analysis script executed.
A bounded raw address-materialization scan found no direct descriptor/handle/
token load and does not establish absence of consumers.

**Next exact edge:** resolve the native object authority dynamic-argument binder
to the concrete updater, then trace its third-triplet consumption. No enum names,
client flag writes, timer policy or automatic door effect are justified from
this negative edge alone. Package extracts remain ignored; only normalized
metadata is saved.

Static clean ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206` at
`.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`; read-only Ghidra project would
have used earlier capture ELF provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Native Blast source July27 primary, Warmind source June16 primary; exact
captured states were previously established in
`notes/mission-player-interaction-state.md` and
`progress_logs/2026-09-18-devils-lair-late-objectives-doors.md`.
U uses serverfdd2ff8 and
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
