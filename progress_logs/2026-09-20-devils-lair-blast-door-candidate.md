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

## 2026-09-20 implementation addendum

The parent authorized an explicit empirical trial. New scoped
`devilsLairWalkerDoor` handles only `objective.complete/devils_lair_walker` and
builds the named22 authority with generation1/enabled, null source and the
same single typed8080279a argument. Only fields6/8 change to2/1; field7 remains0.
Schema/name/key/local-placement checks reject foreign definitions. No sensed
state is sent, no NPC/player state is changed, and retries repeat identical
operation values rather than incrementing them.

The small [integration patch](devils-lair-20260918-evidence/u-blast-door-integration.patch)
appends that S05 to the same persisted Walker-completion command's normal
clock/identity projection. Shared projection source was not edited directly.
Checkpoint inspection establishes that Blast resets admit only phase`walker`;
phase`reach_lair` is excluded. Thus current checkpoint recovery cannot overwrite
a cleared exit with the native closed-door baseline. The regression makes this
boundary explicit: future reach_lair reset support must preserve an opened exit.
No checkpoint policy or JS gate was broadened here.

Tests compare the typed closed record exactly to native9868/11424's414bits,
allow changes only in fields6/8, check schema/identity rejection, single-key
scope, retry stability and checkpoint phase scope. Local Go execution was not
retried because the parent requested no more local builds after disk exhaustion;
the parent will validate the isolated files on its test host before deployment.
This remains an opening **candidate pending live evidence**, not a proven enum.
