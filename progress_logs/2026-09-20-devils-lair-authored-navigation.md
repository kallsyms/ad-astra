# 2026-09-20: U Lair navigation and missing late HUD targets

Read-only package/trace audit; no emulator inputs, memory writes, server changes
or raw game payloads committed. Compact extraction provenance and geometry:
[receipt](devils-lair-20260918-evidence/u-lair-navigation.json).

## Authored entrance landmarks

Scenario80cb80a8 object80cb930d binds the global navpoint config80cc3b82 and
volume config80cc3b83. Validated paired arrays808003e0/808005da supply names,
registry/family/index, map21 and transforms, rather than scanning plausible floats.

| Authored target | Key in3c3ec728 | XYZ |
| --- | --- | --- |
| phase05m1 nav point |44:63|(-2.870086,-375.455811,25.099026)|
| phase05 kill guards area |44:57|(-20.311583,-383.396027,24.355768)|
| phase06 kill boss area |44:71|(-35.627098,-398.546387,24.480883)|

Trigger50 config80cb9392 references volume58:60 at+0x1c0. The existing typed
volume exporter validates its identity transform and map21 polygon: bounds
x[-120.135,15.507], y[-481.926,-352.999], z[17.113,38.113]. Thus the previously
searched Walker-floor region x25..40 is east/below this objective volume.
The nearby dialogue trigger49 references58:56, whose bounds are x[-21.958,25.3],
y[-385.444,-338.900], z[14.1,30.1]. Full vertices are retained in the receipt.

Door26 config80cb93c4's typed80800906 attachment transform is at
(-5.032234,-372.566040,24.500002), beside the navpoint. It references the
previously proved80aad73d/80ccb1dc object/attachment and authored
`dg_cosmo_strike01_shipdoors01`. These are navigation landmarks, **not safe
player landing coordinates**. Its constructor-only authority remains a separate
possible physical-door issue: neither these transforms nor shared Blast-door
content proves which argument opens it or the retail activation timing.

## Concrete missing waypoint publication

U primary connection4 objective27 resets4942/5044/5535/5793/5815 contain ten
neutral field8 entries. Its late activation16462 contains only21bits (`6c0000`),
field0=2. No authored63 target is ever published. The same late helper retires
Walker23 with field0 alone, preserving its earlier marker data. Native8735
retirement instead sets field0=0 **and clears all ten field8 entries**.

The new typed helper emits only schema80802a1b fields0/8: state3 with a populated
marker on presentation, or state0 with ten neutral markers on retirement.
Native8420 establishes route kind1/map19/navpoint86, and4142 establishes area
kind8/map19/area55; tests reproduce both exact records and native8735 retirement.
Late route/guard/boss markers use the actual authored map21/keys/XYZ above.
This is reconstructed late mission policy using verified encoding and authored
locations, not an unavailable native Sepiks capture. No encounter gates, door
commands, player identity or controller phases change.

The own worktree predates root's late-objective files. A small exact integration
patch updates those two files without replacing any unrelated root work:
[patch](devils-lair-20260918-evidence/u-lair-waypoints-integration.patch).

Native source: July27 primary connection1 in
`captures/ps3/traffic/20260727-105633/traffic.pcap`; minimized rows already tracked
in `captures/ps3/analysis/20260918-devils-lair/encounter-effects.jsonl`.
U serverfdd2ff8, client manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Static decoding used the clean update ELF
`.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`, SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`;
package provenance is independent
of client patches. Raw leaf tags remain ignored.

Validation: Go source compiled through the focused overlay test build, but the
linker failed with `no space left on device`; no test results are claimed. Parent
will run the focused native-comparison/integration tests after freeing its own
reproducible artifacts. No retries or broad builds were attempted.
