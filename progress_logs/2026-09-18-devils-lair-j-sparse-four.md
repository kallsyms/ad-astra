# 2026-09-18: J's sparse state4 population witness

This narrowly revises the same-report restriction in
[the earlier population audit](2026-09-18-devils-lair-refinery-population.md).
No emulator input, process control, memory write, or server/profile change.

Read-only SQLite `game_events` for trial J confirms Hive03 published field3
only in rawstate1: sequence26/count1,27/count2. Sequences28..30 were sparse3;
31..50 were sparse4. Sequence51 then reported count0/state2. The previous
policy never armed Hive03 despite its observed population. Hive04 had a valid
same-report state3/count2 at28, later counts3/4, and cleared at57. J stayed3b
because Hive03's cleared report lacked the earlier witness.

The exact ordered admitted events, including repeated sparse reports and
optional count absence, are embedded in the small
[test fixture](../v2/internal/game/testdata/devils_lair_j_sparse_four.json).
They were read from the latest instance with SQLite URI `mode=ro` on the
owner-specified a3950x container. Only the two named squads' events at revisions
1492..1563 are retained; no account state or credentials. DB events do not have
frame timestamps, so none are invented. The fixture records the live client's
patch manifest `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

For Refinery only, rawstate4 may now establish presence using the latest
explicit positive count retained **within the current active stage/lifetime**.
Rawstate3 still requires a positive count in the same report: G's cached
state1/count followed by sparse3→2 remains invalid. A subsequent clear still
requires state2 and the latest explicit count0. No total-kill threshold, timer,
new enum meaning, or general claim that field3 counts every living actor is
introduced. Walker/Sepiks policies are unchanged.

Existing stage/reset/epoch/sequence/ownership/death checks remain. Death drops
counts and witnesses; positive reports while interrupted cannot re-arm them.
Reopening a completed group also discards its cached count. The adapter still
supplies `memberCount` only for an actually present native field3.

The J regression checks no witness at sparse3/sequence30, witness at sparse4/
sequence31, no stage advance at Hive03's clear alone, and exactly one3c
activation at Hive04's final clear. It reopens SQLite both before and after
state4 and redelivers every event. The test fails against the old script at
sequence31. G/F/hardware fixtures stay unchanged and pass. Added negative
cases cover absent/zero/stale count, before-stage and wrong-epoch reports,
death, reopened clear, and a real checkpoint lifetime reset. Validation uses
current main through a read-only Go overlay; no root source files were edited.
