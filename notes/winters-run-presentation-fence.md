# Winter's Run presentation wait

The retained Winter7 Current176 stall has a concrete queued graphics fence
dependency. PPU8 was sampled at `00616654`, the 50 microsecond sleep in a loop
that waits while `u32[u32[01add068]] == eeeeeeee`. Two guarded samples 193 seconds
apart retained that value at `33e58000`. The final fixed-field sample joined it
to the native two-word ring at object `01add070`, with ring base `33e58000` and
next index 1.

`0060b064` writes the pending marker and appends a one-word zero transfer through
`0099c838 ->0099d6bc`. The command words select main-memory destination
`FEED0001`, offset `03e58000`, and a 1x1 `NV308A_COLOR` inline transfer.
`0060ab68` promotes the previously submitted marker pointer into `01add068`.
This identifies the expected clearing operation; it does not show whether that
command was published or executed in the stalled run.

The job bodies identify all seven current C callbacks and six incomplete
previous callbacks. Previous ordinal 1 names `0060f97c`; previous ordinals 2–6
retain incoming counter 1. Its raw status is05 and ready counter is 10000. The
status enumeration, dynamic PPU8-to-job binding and any dependency cycle remain
unproved. Advancing SPU PCs and MFC state do not identify the active job payload.

Offline inspection verified the original cycle-L executable at
`/dev/shm/d1-bubble-20260910/guardian-cycle-l-candidate` on a7950x is byte-identical
to the deployed `be149eae…` runtime. Its GNU build ID is
`ed85da0e8c43d59bfff1fa5112dd8df86f0df4df`. The original build and surface-cycle
patch are recorded in `progress_logs/2026-09-17-guardian-city-arrival.md` and
`patches/rpcs3/d1-surface-split-dependency-cycle.patch`. A complete compile-input
manifest remains unavailable; preserved source leaves do not establish every
build input.

The exact executable's `rsx::nv308a::color::impl` at `0477fb50` copies this Y32
main-memory payload into guest memory. Copy admission depends on the output
range, published PUT versus internal GET, available argument span, optional
strict-mode synchronization, IO mapping and reservation locking. A zero count
skips the copy; a failed mapping invokes FIFO recovery. MAIN mapping at
`04750a90` uses IO page `3e` for offset `03e58000`; mapping that page to
`33e00000` would select the retained marker. The actual page mapping was not
captured. This narrows the clearing operation without establishing the cause of
its absence.

The command-context pointer `01be7c38` fell outside the probe's unchanged heap
bound and was preserved without dereference. The native producer proves a
16-byte command context with end pointer at `+4`, write cursor at `+8` and
space-callback pointer at `+c`. The decoder ELF places this address in writable
static zero-fill memory. A separately guarded static-data read is appropriate;
the general heap guard should remain unchanged. There is still no retained
Winter7 FIFO PUT/GET, execution-position or address-mapping sample.

Both archived Winter5 renderer stacks have return addresses matching the exact
executable's `run_FIFO` tail yield for an already empty FIFO, under four
consistent symbol anchors. That branch can follow equal PUT/GET or an unchanged
memory-watch word. The snapshots do not establish which condition applied.
Winter5 lacks the marker and previous-job capture, so this comparison cannot
assign Winter7's cause or exclude waits between samples.

The compact raw spans, 13 guarded job bodies, selected runtime samples and
provenance limits are in
`captures/ps3/analysis/20261009-winter-scheduler-review/presentation-inline-fence-contract.json`
and `presentation-inline-fence-native.txt`. The owner stopped Winter7 after the
final bounded capture. Further work is offline; no forced completion or new
Winter replay follows from this evidence.

Exact executable spans and a bounded follow-up contract are in
`captures/rpcs3/analysis/20261009-winter-fifo-review/`. The first useful read set
is the typed command context, FIFO PUT/internal GET/memory-watch fields and IO
page `3e`, with exact process/build/world guards. If that is inconclusive, a
target-scoped event probe should record producer append/publication and the
unchanged handler's count, mapping, synchronization, lock and copy boundaries.
No GPU fault, specific emulator bug or safe fence modification is established.

The offline-tested read-only collector and bounded owner-run procedure are in
[`winters-run-fifo-diagnostic.md`](winters-run-fifo-diagnostic.md). Native
qualification remains pending; a torn snapshot is retained without causal claims.
