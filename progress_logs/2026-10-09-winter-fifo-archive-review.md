# 2026-10-09 Winter fence archive review

Continued the bounded offline review of the Winter7 presentation stall. No
emulator attach, controller action, memory write, native call, configuration
change, source patch or Winter replay was performed. Venus retained sole
ownership of her separate active Nexus trial.

Verified SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`
for both the immutable deployed emulator at
`a7950x:/home/nickgregory/d1-generated-acceptance-20260926/rpcs3` and its original
`/dev/shm/d1-bubble-20260910/guardian-cycle-l-candidate` copy. GNU build ID is
`ed85da0e8c43d59bfff1fa5112dd8df86f0df4df`. The executable is an unstripped
x86-64 PIE with no DWARF sections. Historical cycle-L provenance is in
`progress_logs/2026-09-17-guardian-city-arrival.md`; its surface dependency fix
is `patches/rpcs3/d1-surface-split-dependency-cycle.patch`. The bounded inspected
paths retain source comparisons but no complete compile-input manifest. No
claim that the current dirty RPCS3 workspace reproduces this executable follows.

Used symbol-bounded `nm`, `readelf` and `objdump`, plus an ELF section parser, to
retain ten exact code spans totaling 7,037 bytes. This directly grounds the
NV308A inline-copy path, MAIN mapper, FIFO span/skip operations, optional
synchronization and the archived renderer return sites. Raw span bytes and
hashes are independently retained; full emulator or game binaries were not
copied into tracked evidence.

The handler copies the expected native zero into guest MAIN memory after
checking output range, PUT/read limit, available span, optional synchronization,
mapping and reservation lock. It can skip a zero-count transfer or recover a
failed mapping without clearing the marker. The native producer can also abort
its append when its command-space callback fails; the retained run did not
sample that callback or command cursor. These are distinguishable paths, not
identified causes.

The original command-context rejection remains valid history. A separate
16-byte static-data contract is now grounded by the native producer and decoder
ELF writable PT_LOAD extent. No general heap bound was widened. MAIN IO page
`3e` would need to map to EA page `33e00000` for the expected offset
`03e58000` to clear marker `33e58000`; the actual map is absent from the archive.

Both Winter5 host stacks resolve under four consistent return anchors to the
FIFO-empty tail yield. No pending marker or FIFO values exist for that run, so
this neither proves the same dependency as Winter7 nor excludes transient
host/GPU waits between its two samples.

Durable evidence is under
`captures/rpcs3/analysis/20261009-winter-fifo-review/`:

- `be149-code-spans.json`, SHA256
  `61dbd0294649b99f487d18fb9c3efd2c16340d608700660aaef9615e25315b91`.
- `be149-inline-transfer-native.txt`, SHA256
  `84020e94d2e182dce04ebd40a2bb833fc92d7c0014597c6e8399606310606bde`.
- `fifo-diagnostic-contract.json` preserves the typed read set, separate Winter5
  excerpts and proposed target-scoped event experiment. It explicitly separates
  expected commands from observed FIFO contents and IO offsets from EA cursors.

Validated all ten raw span lengths/hashes, four archived return anchors, linked
artifact hashes and owned diff formatting. No runtime qualification or causal
fix is claimed. The next bounded observation should establish command
publication, FIFO position and mapping before another full strike replay.
