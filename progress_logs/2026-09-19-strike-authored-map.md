# Devils' Lair authored map and partial hardware coverage

Read-only package/capture audit. Scenario `80cb80a8` is named
`cosmo_portal_1:scenario_client`, entry scenario hash `19971ce8`, from
`ps3_cosmo_activities_activity_025c_5.pkg`, block530 offset0x3370, size2222.
The existing package exporter resolves all22 selected states with zero missing
entries:57 objects,4368 declared slots,2059 descriptors. The runtime export is
`.d1/audit/devils_lair_sensor_catalog.json` in the mission-runtime worktree;
reproduce with `tools/package_sensor_catalog.py --tags <merged-tag-directory>
--scenario 80cb80a8 --output <full.json> --runtime-output <runtime.json>`.
The full dependency closure was extracted using the existing tag_meta helper,
not a new unpacker. No game binaries are committed.

| Scene | map index/state | local registry/object | Important bindings |
|---|---|---|---|
| Rocketyard |20/16ef45fe|public groups, split residency|295 selected descriptors|
| Refinery |19/aa58dac2|4c63792c/80cb99a1|73 locals; laserweb objects0–10, Ghost cages11/12; squads24–49 objective groups|
| Walker/Blast |2/e54193d4|634863c2/80cb80ab|25 locals; squad3 and actor4 tank; squad5/actor6 dropship; squads7–20 support|
| Sepiks |21/9c04bad4|fe8501fa/80cb930e,80ccb321|boss squad3/actor4; reinforcement5/6; arena trigger29:37|

Global objective registry `3c3ec728` uses different object aliases per scene;
retain scene/registry/variant/index scope. Family32 objective indices0,3,6,9,16,
19,23,27,30,34,37 correspond to authored phases00,01m1,01m2,
`po_repel_fallen01`,02m1,03m1,04m1,05m1,05m2,06m1,07m1.
Family4 indices22/26/33 are strike door, hangar door, Sepiks stim.
Family29 indices40–50 are named route/objective triggers. Names establish
bindings, not recovered completion predicates or safe player landing poses.

Hardware sources are tracked `captures/ps3/traffic/20260727-105633/traffic.pcap`
and `20260729-221514/traffic.pcap`. Existing decrypted files are under root
`.d1/runlogs/strike-matchmaking-20260914/<capture>/decrypted_bap.jsonl`.
July27 primaryconn1 frame3145 contains all73 refinery locals; frames8770,
9799,9839,11352,11393 contain all25 Walker locals. July29 primaryconn2 frames
2396,5478,5531 contain all73 refinery locals. Global retained objects make a
full snapshot larger than the selected local scene set.

July27 family32 objective9 target field6 becomes3 at4154; counter field5 is
1 at5174,2 at6178,3 at8391. Frame8412 clears that objective and activates19;
8735 activates23. The companion JSON preserves decoded desired-count changes
from schema8080071e. Reused groups40/41 and42/43 and mixed Hive/Fallen mean
three disjoint all-groups-clear gates are not established. Captain group44
shows raw sensed4 then2 at8378 (sequence256), shortly before8391. This is a
candidate causal boundary, not proof of the retail predicate.

Walker squad3 reports raw4 at9211, raw3 at9719, raw2 at9772, raw3 at9775,
raw2 at9776, followed by full reinitialization9799/9839 and objective23 again.
Do not treat every tank clear as victory: cleanup/retry is present. Additional
full initializations11352/11393 and objective23 at11424 still do not establish
Walker completion. No reviewed non-bootstrap objective27/30/34/37 update or
Sepiks-local initialization proves later fight, checkpoint or rewards policy.

Decoder limitation at audit time: July27conn1 has5487 C06 batches,4582 decoded
and905 rejected:863 prefix2,38 prefix4,one each514/516,two family37. Therefore
sensed histories here are a successful subset, not exhaustive evidence of
absence. This is the next bounded decoder task.

Schema walking used `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
patch provenance: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Only structural numeric fields were decoded; no speculative enum names added.
