# Controlled authored spawn-group result — 2026-10-27

Root accepted this as `verified-causal` within one native admission context:
`root-environment-spawn-group-council-hall001` (review 129). The runtime case is
`environment::runtime.ActivityLifetimeState.SpawnPointName.crota_council_hall_cold_admission`,
covering only source `sym_1a1a2fbc002a4d14e881091a`.

Changing only the u32 F16 group hash moved the newly admitted player between
the authored Council and Hall candidate sets, then returned to the exact
original Council position and orientation. All landing samples precede
gameplay input or memory writes. Native fitness/collision ranking selected the
actual member; no coordinate was sent by the server.

| Cold admission | Hash | Native feet X / Y / Z |
| --- | --- | --- |
| A1 Council | 73253222 | -727.042175 / 785.496216 / -1146.809570 |
| B Hall | 0c76999d | -643.298279 / 686.074036 / -1134.415894 |
| A2 Council | 73253222 | -727.042175 / 785.496216 / -1146.809570 |

Each ordinary launch has activity 15, normal difficulty, checkpoint ordinal 4,
phase index 4, loaded map 4 and full Current/override slice 32. The original full
F16 records at Initial 0, Ready 1 and Playing 3 consume 341 bits. Independent ELF
decoding finds only native+4cc differs between A and B: 23 bits change inside
the 32-bit group field. Complete A1/A2 record bytes restore exactly at all three
phases. The separate slice field stays at 32; its independent behavior is still
unverified.

The player roots match the selected authored group's X/Y within 0.004 metres;
native feet settle below the table point origin. Quaternion comparisons allow
the equivalent opposite sign. The opposite group is spatially distinct. The
first following-camera sample and the later first-person sample remain at the
same root; automatic camera transition is not a treatment.

A1/B use the byte-identical audited fixture. A2 crosses the weekly reset and
uses the same approved preparation recipe with a current-week checkpoint.
Independent comparison of all 59 tables permits only checkpoint period/launch
timestamps, receipt timestamps and character/fake-instance update timestamps.
Account, character values, native history, equipment/talents and ordinal 4 are
equal; native launch and effective F16 fields are rechecked. This is an explicit
qualification limit, not byte-identical DB provenance or earned progression.

The [review bundle](spawn-group-root-review-bundle.json) contains hashes and
remote paths for all three original landing PNGs, full no-mutation
position/quaternion/physics samples, original wire, independent native proof,
build receipt and cross-week comparison. Root independently hash-verified 18
original artifacts, viewed all three PNGs and decoded nine original F16 records.
All owned client/server processes are stopped. No independent slice effect,
arbitrary hash/coordinate, hot respawn, combat, reward or retail-policy claim is
made.
