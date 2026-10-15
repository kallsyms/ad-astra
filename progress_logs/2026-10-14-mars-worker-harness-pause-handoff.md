# Mars worker harness pause handoff, 2026-10-14

User requested a graceful harness pause. Root explicitly authorized stopping
only the owned Mars112 emulator and server after final preservation. The
worker is cleanly paused: no new experiment, attach, launch, build, commit or
push remains in flight.

All five assigned Mars missions (193/195/197/199/201) are independently
accepted. Their final reviews are pinned by
`captures/rpcs3/analysis/20261014-mars112-harness-pause/receipt.json`
(SHA256 defce5d6204c09478400452885d3ed58a70adda66e0415f9b2f4b4993b48f248). Do not replay gameplay or awards. The final Black Garden
acceptance is `captures/ps3/analysis/20261014-black-garden-native-completion/independent-final-review.json`
(4e3119f9). It includes the once-earned201 completion and natural own203 film
ending followed by responsive Orbit, with all disclosed assistance limits.

Owned a3950x112 runtime root remains
`/home/nickgregory/d1-mars-exclusion-ordinary-trial1-20261012`.
The client `d1-mars-exclusion-client1-20261012` (1aebc303…) remains running
without RPCS3. Standard ctl stopped only the qualified emulator1250452,
start350303572; its historical process is Z and no executable/trackedlive
process remains. The server `d1-mars-exclusion-server1-20261012` (103b42db…)
is exited with PID0. No owned live helper or debugger remains. Other workers
and networks were untouched.

Installed private server `ROOT/bin/d1-v2-server` stays
9663add4d1a31c95736e3f6a296555aed24f7e130138d134634f0c1b2ab03b67,
151680557 bytes, inode6573741. Launcher remains2b7ef335… and the checked global,
RPCN and game configuration bytes are unchanged. No normal restoration was
performed. The private completed201 source is993e2f27/0f12717d on normal203
59cce07f; the installed unused quest helper was not invoked.

Full final preservation is under
`/home/nickgregory/d1-black-garden201-static-20261013-mars/harness-pause-20261014-mars1`.
Its `stopped-server.sqlite` is byte-identical to the accepted final Orbit DB:
a0fb33ddd71483f41e8a19de9fa36832c131c798c06263d4ff67f6fb178cbfcc,
48336896 bytes. All49 tables including sqlite_sequence match exactly,
integrity is ok and foreign-key violations are0.
`original-full-stopped-trace.jsonl` retains the full stopped private trace:
25a57f5b3ee124de1a5ac0b1a6b88b1662574331e4214ddce677f1a3ae1e0494,
950283 bytes. Original files remain in their existing runtime directories.
The compact owned-pause receipt isd50129c7 and contains exact remote paths.
No raw authentication trace, database or private profile was downloaded into
tracked evidence.

Two readonly preservation checks refused after the stop: hashing exe for a
correctly stopped zombie, and counting48 because sqlite_sequence was omitted.
Both assumptions were corrected through readonly verification. Stop and
backup were each performed once; no runtime action was repeated.

The finite Queen215 native wait diagnosis is complete and both diagnostic
process holds were released before this pause. Evidence is
`captures/rpcs3/analysis/20261014-queens-ransom-native-wait-diagnostic/receipt.json`
(deddae54), with cross-host addendum1114daec. Both215 and220 show ordinary main
PPU semaphore/HLE waits with busy SPU MFC/PUTLLC/JIT paths. Queen’s sampled
reservation low bits and exclusive VM range lock were clear. This proves no
common deadlock or LLVM/source cause. All debugger snapshots detached and
owner inactivity observers were resumed; the respective owners then handle
their own pause/recovery state.

If an unchanged active recovery later repeats the stall, the single next
question is the main PPU’s held semaphore/native frame timeout and guest work
producer. CurrentGPR3 is overwritten with CELL_OK before sys_semaphore_wait
sleeps, so it cannot be treated as a semaphore ID. Qualify the exact new
build/process/lifetime before a bounded read. Historical scripts contain old
PIDs and must not be executed unchanged. No random settings sweep or new
production change is justified by the frozen observations.
