# Trial Y verifies the independent state4 witness — 2026-09-20

The fix from `6f7a39a` is live-verified for the exact X failure: hive02 reports
no sensed field3 but now earns and retains a valid raw4→2 completion witness.
See [the X regression/native producer analysis](2026-09-20-refinery-independent-four.md).

The [compact Y receipt](devils-lair-20260918-evidence/refinery-y-hive02-independent-four.json)
contains the authoritative activation, changed sensed fields, exact first4 and
final2 C06 bodies, and one read-only SQLite snapshot by explicit instance ID.
Parent reports server source `8e4a393`, binary SHA256 prefix`4d5117e0`, same
custom client and EBOOT manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

For owned primary `4c63792c:1:47` (`sq_objective_hive02`):

| Evidence | Frame / sequence | Unix time |
|---|---|---|
|103-bit authority demand|2606 / S05 10247|1789906042.2907481|
|First sensed raw4|2686 /19|1789906060.9735057|
|Sensed raw2|2747 /31|1789906068.1035051|

Every matching report omits field3; the primary snapshot decodes1128 C06
batches without failures. At1789906166.2449431, exact instance
`devils-lair-39f5185c63adb74064eff8ffcb1a7daf`, revision1192, remains stage3a
awaiting other groups (47 kills,3 primary,0 deaths). Hive02 is persisted as
`active:true, cleared:true, populationWitness:false, sequence:31, state:2`
with **no memberCount property**. This proves the group-level fix; it does not
claim stage3a or the whole mission completed at that snapshot.

Only existing local trace decoding and a single `mode=ro` SQLite query were
used. Parent retained all controller ownership; no PINE, memory writes,
controller input, server change, or runtime code change was performed.
