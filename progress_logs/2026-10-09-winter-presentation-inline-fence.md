# 2026-10-09 Winter7 pending presentation dependency

Investigated the owner's retained Current176 simulation stall after two guarded
native graph samples 83.503683 seconds apart. Frame serial2872c remained fixed,
A/B were ready, C was unready, and the main PPU repeatedly performed finite
semaphore polling. All six sampled SPU PCs and MFC fields changed. This did not
identify a particular SPU job or establish GPU failure.

Bounded read-only/noanalysis Ghidra exports recovered the job-body ABI:
`manager + slot*80` and metadata `manager+10000+slot*10`. Venus sampled 13 job
bodies with exact serial/metadata/lifecycle bracketing. They identify the seven
presentation callbacks and six incomplete previous callbacks. Previous C
ordinal 1 uses OPD0185ff78→0060f97c, raw status 05 and ready-counter 10000; later
previous nodes retain counter 1. Scheduling flags and a cycle were left unknown.

The retained PPU8 CIA00616654/LR0061665c led to a specific pending-marker loop.
Venus independently read the same marker33e58000 twice, 193 seconds apart, with
value eeeeeeee and stable process/user/world/roots. Native0060b064 initializes
that word and appends the zero inline transfer through0099c838/0099d6bc.
0060ab68 promotes the previous marker pointer. The final read at 1791556069.654
joined ring base 33e58000, next index 1 and main-memory base 30000000. The command
context 01be7c38 was rejected by the unchanged heap bound without dereference.
The owner then stopped the emulator/server and advanced to other work.

Native exports used canonical decoder ELF SHA256
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8,
with patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
This decoder provenance remains distinct from the owner's live trial ELF
provenance. The actual custom emulator binary was
be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a;
the prior 8c36 label was embedded source/version information. Ghidra discarded
all in-memory changes and the lease was released to Earth/reviewer.

Frozen evidence:

- `captures/ps3/analysis/20261009-winter-scheduler-review/presentation-inline-fence-contract.json`
  SHA256 58b4378b89e0290738590bb48f4a5be836e99417787d4bf873f74dbdbe8811d9.
- `captures/ps3/analysis/20261009-winter-scheduler-review/presentation-inline-fence-native.txt`
  SHA256 9ef4b227b0cd005dc89ee388f05d492f8d6f506e20b95d1f4711d151690171de.
- `notes/winters-run-presentation-fence.md` states current findings and limits.

The contract retains 16 native spans, 13 job bodies, selected guarded samples
and expected command words. Expected words are reconstructed from native
producers and retained inputs; they are not a live FIFO capture. The local
RPCS3 nv308a implementation explains the memory copy but is not independently
joined to the exact live binary build inputs. FIFO publication/execution,
upstream command dependencies, mapping errors and later overwrites remain
unresolved. No source change, guest call/write, control, marker clearing,
forced completion or native mission-completion claim was made.
