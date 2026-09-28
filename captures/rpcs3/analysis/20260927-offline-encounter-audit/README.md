# Guardian encounter publication audit

This offline stage compares the same independent May28 and July30 retail runs
used by the [prior whole-response audit](../20260927-offline-guardian-audit/README.md).
Source capture hashes and full drop neighborhoods are already recorded there.
July30 is an additional validation sample, not newly held-out evidence.

`comparison.json` retains changed actor/squad publications, complete record
inventories for those S05 packets, and strict retained-field differences at the
loaded/unloaded boundaries. Before/after report and actual-handler audit hashes
identify the complete remote streams. It does not hide unknown defaults, combine
separate messages, or assert that publication order is equivalent.

`refresh-comparison.json` independently decodes the actual generated scene-reset
snapshot before/after the correction: command slot3 was absent in the842-bit
actor record; it now explicitly carries the retained pair(3,3) in858bits.
Both snapshots reset authority. This is the observed serialization consequence
of fixing retained command state, not a claim of full retail packet equality.

May publishes the first drop route/cohort in308/104-bit records; July combines
them into398bits. Both maintain command revision1/start cursor0 and put cohort
and squad demand in one S05. Generated snapshots repeat that unchanged command
state in separate S05 messages within one transport batch. Native revision
checks establish that repetition alone does not restart command execution.
Grouping/callback timing remains unresolved.

The demonstrated bug occurs later: both unload updates omit command entry3 at
revision2, preserving the earlier pair. The server previously retained nil and
lost it on a fresh reset snapshot. This is not the demonstrated cause of missing
troops at the first drop. See [native evidence](native-command-retention.md) and
the [stage log](../../../../progress_logs/2026-09-27-offline-encounter-publication.md)
for behavior, limits, commands and exact validation provenance.
