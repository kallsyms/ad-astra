# Z checkpoint Lair guard witness — 2026-09-20

Z installed source1a286fb reached Lair and completed the first guard fight. After
an owned death and Lair checkpoint, parent observed actual rapid guard kills but
the script stalled: `sq_bossbattle_fallen02` never reported4. The exact primary
wire fixture is `v2/internal/game/testdata/devils_lair_z_lair_presence.json`.
Instance `devils-lair-da9c5a777d5b21643160748c0950f920`, script epoch4, same custom
RPCS3 and `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Checkpoint resets11495/11517 precede the eight-record guard authority11531 at
1789913715.402427 (wire epoch1/sequence45048). Guard `fe8501fa:1:17` reports:

| Frame | Sequence | State7 | Field3 |
|---|---:|---:|---:|
|11521|1|1|absent (pre-demand default)|
|11606|22|1|1|
|11635|34|1|3|
|11927|59|3|absent|
|11928|60|3|absent|
|12039|64|3|2|
|12084|67|3|1|
|12163|68|2|0|

The distinguishing proof is **same-report3 plus positive field3**, then a later
explicit zero with2. Cached state1 population followed by sparse3 is insufficient,
as established by G. Z guard03 also supplies same-report3/count1 at12084/52;
guard04 supplies3/count1 at12039/58. No total-kill threshold or guessed delay is
needed. Field3 remains an AI-reference-filtered count, not total members or
health: see native `20d668`/`21c20c` and activity producer `245640` in
[the independent4 investigation](2026-09-20-refinery-independent-four.md).

Extend the already-used strict population fallback to exactly the four named
Lair guards. Keep fresh4 independently sufficient; a later3 must not downgrade
that witness. Reopening a completed/preserved guard via fresh3/4 discards its
old witness/count. Maintain stage, sequence, epoch, death and checkpoint guards.
Boss victory policy remains unchanged. This is a conservative server encounter
policy supported by Z's reports, not a recovered complete retail Sepiks script.

Validation in isolated a7950x RAM:

- Exact-Z regression fails before the change at12039/sequence64, `active:false`.
- Exact raw C06 bodies decode to all expected fields and preserve optional count
  absence. SQLite reopen and duplicate events retain the new witness and emit
  boss activation exactly once at the explicit clear.
- Tests cover all four guards, default/cached-startup/zero3 negatives, wrong
  scene/epoch, stale events, death/late-dead reports, checkpoint reset, sparse
  zero before clear, reopened preserved groups, stronger4 retention and unchanged
  boss scope. Existing G/F/J/X/W regressions remain included.
- All `TestDevilsLair` tests passed: game0.920s, BAP0.278s.

The bounded snapshot decoded4567/4570 primary C06 batches. Three unrelated
batches9418/11069/11533 fail on unsupported sensed family24. None contains the
later witness/clear frames used above. That decoder coverage gap is separate;
this change does not skip unknown schemas or infer missing reports.

`game.Instance.Reload` exists internally but only tests call it; there is no
production reload endpoint or watched script file. Built-in scripts are embedded.
Opening the same stored instance under a different source hash is rejected.
No deployed process, live state, controller or memory was modified by this work.
