# Walker population witness after checkpoint — September 20, 2026

Trial W supplied a positive population report while `sq_tank` remained raw
state3. This is earlier presence evidence, **not a proven permanent stall**:
the unchanged baseline later reached state4 naturally at frame14989/sequence29.
No live server or emulator was changed for this audit.

Source: root's ignored `live-v2.jsonl`, instance
`devils-lair-868884bb425831f1764acc31f381a889`, primary connection4,
Blast scene epoch3, key `634863c2:1:3`. The durable
[fixture](../v2/internal/game/testdata/devils_lair_w_walker_presence.json)
preserves all 27 decoded post-checkpoint reports through frame14725, native
optional fields, times and sequence numbers. It also records the later natural
4→3→4 reports separately. All 1,010 selected C06 batches in the first audit
decoded successfully. Executable provenance is included in the fixture.

| Frame | Timestamp | Sequence | Field3 | Raw field7 |
| --- | --- | --- | --- | --- |
| 13329 | 1789899063.1564357 | 9 | 1 | 1 |
| 13580 | 1789899151.836358 | 15 | absent | 3 |
| 13869 | 1789899255.940448 | 21 | 0 | 3 |
| 13877 | 1789899258.0085864 | 22 | 1 | 3 |
| 14989 | 1789899786.1835766 | 29 | absent | 4 |

The existing adapter already forwards field3 only when present. The script
previously accepted only4 outside Refinery and therefore ignored sequence22's
population evidence. The narrow additional path applies only to Blast
`sq_tank`: raw3 with a positive count in that same report establishes a
population witness. Cached state1 counts cannot establish it. Completion via
this witness requires an observed zero count and raw2; absence is never zero.
The existing4→2 path remains unchanged and is not downgraded by later3 reports.

All current role/admission, scene/epoch, monotonic sequence, interruption and
checkpoint boundaries remain. Death clears the new witness; late reports while
dead cannot establish it. Sepiks/guards, Refinery, NPC lifecycle, rewards and
timing are unchanged. Field3 remains the native accepted-member count, not a
general-purpose living-NPC count or a memory-derived predicate.

Regression: the exact W prefix fails before the patch at frame13877/sequence22
(`active:false`, expected true). The test's completion suffix is explicitly
synthetic; W did not provide a captured3-only victory in this receipt. Tests
cover SQLite reopening/dedup, no count/positive count on clear, delayed zero,
cached startup counts, wrong scene/name/epoch, stale reports, death, checkpoint
invalidation, and retaining the existing4 path. Existing G premature-clear and
other Devils Lair tests pass in the isolated a7950x RAM workspace with
`go test -p 2 -ldflags=-s ./v2/internal/game -run TestDevilsLair -count=1`.
