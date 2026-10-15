# Queen’s Ransom upper stall: bounded native wait diagnosis, 2026-10-14

Root assigned Mars a read-only diagnosis of Venus’s preserved fresh upper8
Queen’s Ransom trial on a7950x. Native input clocks and C06/FA had stopped
while PINE, rendering and server S05 continued. No source, profile, settings,
DB or gameplay input was changed by this diagnostic lane. The healthy Mars
112 session on a3950x remained untouched.

The container PID 1348975 was not the host PID. A refused host `/proc` lookup
had no effect; namespace/NSpid and the exact executable digest qualified host
PID 11277, start 18080356, container PID 1348975 and custom binary be149eae.
Venus suspended only her already-applied inactivity observer from a qualified
zero-FD sleep before each debugger window and resumed it afterward. Its
43200000 ms duration and unchanged native clocks were independently read back.

The first GDB snapshot attached for 0.013147 seconds and detached with
TracerPid zero. It omitted an explicit executable symbol load, so deeper
unwinding was invalid. Offline symbolization of the exact ELF qualified only
the sampled function/instruction addresses. An RSX I/O-map lock instruction
was its ordinary shared-lock acquisition, not its blocking branch; the
PUTLLC instruction followed CMPXCHG16B. Those instructions did not prove a
reservation deadlock. The preparation permission and shell-quoting refusals
are retained separately; none attached to or wrote the inferior.

Root authorized one improved symbol-aware snapshot. It attached for 0.072434
seconds, completed in 0.263977 seconds overall, and detached with TracerPid
zero without triggering the watchdog. All 22 PPU threads were in ordinary
HLE waits: five lightweight conditions, eight event queues, three semaphores,
four event flags, one SPU-group join and one timer sleep. The main PPU was in
`sys_semaphore_wait` through `lv2_obj::wait_timeout`. Their state 0x224 is
compatible with ordinary suspend/wait/memory bookkeeping: retained
`ppu_thread::cpu_sleep` adds wait and memory while sleeping. It is not proof
that a global VM lock suspended them.

All six sampled SPUs had state zero and varied local PCs in MFC/PUTLLC/JIT
paths. The three sampled reservation addresses had low seven bits zero;
the exclusive VM range-lock bits were zero. Shared range-slot allocation was
0x3f. This did not demonstrate a held common reservation/store lock. It also
did not prove that game work was completing, nor exclude a transient earlier
condition. Reservation buckets alias by low address bits, reported PPU guest
CIA/LR can be stale under LLVM, and anonymous JIT frames remain unqualified.

The independent serving review found one upper activation and no repeated
publication/generation churn in either upper7 or upper8. Upper8’s health and
inactivity writes occurred after its final native traffic, and its far-floor
hop had no steps, marker or write. These facts narrow the chronology without
assigning a cause. Both native captures and source corroboration are frozen
in `captures/rpcs3/analysis/20261014-queens-ransom-native-wait-diagnostic/receipt.json`
(SHA256 deddae544df301dc5544fa235432417ff659837200e0744af709bd887c705eba;
23 payloads, 152498 bytes, five references). The live upper8 inspection hold
was explicitly released to Venus before offline comparison finished.

Dread then took one exact-build, symbol-aware stack-only snapshot of stalled
Wolves110 on epyc2, omitting all unqualified be149 field offsets. Its 22 PPU
wait classes and counts matched Queen’s Ransom; its main PPU also waited on
a semaphore while SPU MFC/PUTLLC/JIT paths and RSX yielding remained present.
All nine payloads in the independent110 packet were rehashed. The comparison
is `cross-host-comparison-addendum.json` beside the Queen packet (SHA256
1114daec4c61af9305c855364ff2fe4a3af486502ae44de8a8c5a77bf0d971fc).
A recurring wait pattern is established; a common deadlock, LLVM defect or
population cause is not. No healthy-state baseline was sampled.

Root’s unchanged runtime recovery with immediate real input/combat proceeds
without another diagnostic hold. If it repeats, the next single useful
question is the main PPU’s held semaphore, timeout and guest work producer,
using exact compiled frame/object qualification. Current GPR3 cannot supply
the semaphore ID: the retained syscall implementation sets it to CELL_OK
before waiting. No arbitrary settings sweep, semaphore mutation, guest call
or repeated broad stack capture is justified by these observations.

User-requested harness pause addendum: after both diagnostic live-process
holds were released, Root authorized stopping the owned Mars112 emulator/server.
The stop, unchanged installedprivate9663/configuration and exact acceptedfinal
all49/fulltrace preservation are recorded in
`progress_logs/2026-10-14-mars-worker-harness-pause-handoff.md`.
No further diagnostic experiment or attach was performed.
