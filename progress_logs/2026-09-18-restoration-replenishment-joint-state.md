# Restoration replenishment joint state — September 18, 2026

A bounded follow-up adds a useful timing constraint without recovering a retail
reinforcement predicate. No mission policy, client state, or runtime code changed.
Read the earlier actor producer/threshold notes for the unresolved scalar meaning.

The full mixed-batch decoder was rerun over native4100..4950, retaining all
sensed reports for boss `b41e2f1d:2:3` and supports `b41e2f1d:1:4/6/8`.
Latest-state tracking establishes:

| Refresh | Latest support clear2 reports by squad4/6/8 | Boss rawfield8 when all became clear | Time after final clear | Time after raw10/raw6 report |
| --- | --- | --- | --- | --- |
| Boss command4518 | 4252 /4316 /4391 | 13 | 17.677339s | 0.594783s after4514/raw10 |
| Boss command4898 | 4561 /4771 /4736 | 8 | 17.127262s | 0.726800s after4884/raw6 |

No intervening support clear triggers either command. Thus neither is an
**immediate** response to the final support-clear report. The scalar change is
closer to each refresh than the final clear. However, the two approximately17s
clear-to-command intervals also leave a delayed-clear/timer hypothesis open;
player attack order can correlate both timings. This single run does not
separate threshold-plus-clear, boss-alive, delayed clear, or combined conditions.
It does not justify mandatory replenishments in Q/R's different kill order.

Exact frames, sequences, timestamps and raw values are in
`mission-initialization-20260917-evidence/restoration-replenishment-joint-state.json`.
Source is the June16 hardware capture named there. The temporary focused Go
fixture audit passed and was removed. JSON validation and whitespace checks
passed; no production code was edited.

The static installation revisit did not resolve a concrete actor getter.
Getter21f6cc is exactly `component+840`; its only direct branch caller is
21b710. Bounded inspection of nearby component initialization21f284..21f6c8
and direct+840 stores/address calculations did not identify installation of
the interface table used by95ec50. The proven dynamic dispatch at table
+3a8/+3ac therefore remains the stopping boundary. Matching an unrelated
+840 store or generic interface-registration table would not be evidence of
this component's getter, and none was adopted as one.

Static ELF: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Tools were `elf_ppc_refs.py`, `disasm_ppc_elf.py`, and bounded instruction scans.
No live process, interface pointer, or emulator control was accessed.
