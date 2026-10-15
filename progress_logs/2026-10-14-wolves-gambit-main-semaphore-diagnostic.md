# Wolves220: exact main semaphore and finite frame scheduler join, 2026-10-14

Root assigned one finite read-only diagnostic of the preserved earned Wolves220
finale on epyc2. The sole controller reported all six Oracles earned and a later
native traffic/input-clock stall. Her bounded 0.4-second strafe returned normally
while both native input clocks stayed unchanged. No gameplay input, source,
configuration, DB, semaphore or job state was changed by this diagnostic lane.

The exact current host process was PID 2949027/start 967887339/NSpid 66, custom
RPCS3 SHA256 `1f2f79e7c0af5f837973f7a8ca39742b4baa04624766ce08983377adebc80c25`.
The game was the signed-manifest ELF SHA256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`, whose
tracked patch provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The owner paused only her three identity-qualified assistance helpers and
reported no inactivity helper. The pause receipt retains their exact identities
and confirms no restoration writes. The observer had exclusive access.

Offline disassembly of the exact 1f2f binary established the main HLE frame:
`r14` retains the PPU pointer, `r15` the timeout and `rbx` the held semaphore
object. The semaphore value/queue offsets and the ID-table lookup were derived
from these compiled instructions; no be149 ABI offsets were imported. The
single focused GDB capture detached after 0.227291 seconds, completed overall
in 0.565447 seconds and returned with unchanged process identity and TracerPid 0.
The watchdog did not trigger. There were no inferior calls, writes or breakpoints.
The live-process hold was immediately released to the sole controller, who then
reported stopping owned 66 and preserving the earned finale state separately.

The actual held semaphore is ID `0x96013f00`, recovered by matching the object
pointer to its exact ID-table entry. Its value is -1, its queue contains only
Main PPU 0, its maximum is 10 and its mutex word is 0. The held timeout is 42,920 μs;
the saved sleep interval independently agrees. GPR3 is 0 because the syscall
overwrites it with CELL_OK before waiting, not because it supplies the semaphore
identity.

The guest CIA `000fe158`, LR `000fdfd8` and saved ABI caller chain
`000fdfd8 →002bcd44 →002bb478 →0001229c →00012618` match the prior Winter
frame scheduler investigation. That study identifies proper scheduler entry
`002bc3f0`, syscall 92 and the finite timeout 43.0*1000-80=42,920 μs, followed by
re-entry at `002bc42c`. The scheduler waits for a final-job/graph-readiness
conjunction before starting another frame. Producer`002bb684` builds the frame
graphs and saves the final-node handle at timing-context +0x30.

This join is qualified across the actual images: six bounded scheduler,
wrapper, producer and predicate ranges in the current installed 81d ELF exactly
match the c096 RE ELF used by
`captures/ps3/analysis/20261009-winter-scheduler-review/main-frame-wait-join.json`.
Both 96-byte live wrapper excerpts also independently match that reference ELF.
All comparisons after release used files only, with no subsequent process read.

The current sample establishes a finite frame-timing wait and its held object;
it does not prove repeated timeout progress or identify a blocked producer.
Current graph rows, final-job completion slots and polling-clock deltas were
not captured before owner teardown. The previous Winter graph-C/presentation
finding is not attributed to this Wolves run. No reservation, VM-lock, timer,
GPU or general emulator deadlock is established.

The compact frozen packet is
`captures/rpcs3/analysis/20261014-wolves-gambit-main-semaphore-diagnostic/receipt.json`
(SHA256 `fe8c3f485e54040da6e0e58cf69383a6d013628f33197c5f4e710b4ee32ef22b`;
10 payloads/34,557 bytes). Its unexecuted `next-bounded-owner-query.json` records
the single useful future read-only PINE discriminator: compare timing-context
polling clocks, final-job completion and the two scheduler readiness gates
under a newly qualified lifetime. No second attach, arbitrary settings sweep,
semaphore release or forced task completion was performed or requested.
