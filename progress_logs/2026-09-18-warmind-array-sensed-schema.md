# 2026-09-18 Warmind array sensed dynamic value

N2's sole rejected C06 batch in the initial audit was primary frame2577 at
1789723927.029109 (09:32:07.029109Z), just after private admission. The decoder
failed on `808014b3` in object `85639451:4:48`, the38th and final record.
`warmindMissionInput` drops the entire batch when decoding returns an error;
it did not apply the37 preceding records either. These include squad16's
initial sequence1/raw field7=1. Squad16 subsequently independently reported
sequence2/raw1 at frame2586; this was not a lost encounter clear.

The static schema descriptor at `01179240` defines exactly one mandatory
scalar: type3, width6, bias3, object offset0. N2's raw3 therefore decodes numeric0.
The scalar begins at bit7145, ends7151, followed by sequence1 and an end marker;
all7184 bits are consumed exactly, with no trailing records or padding.
No semantic name or predicate is inferred for this numeric value.

The same layout appears in native primary frames:

| Frame | Records | Array sequence | Numeric argument |
| --- | ---: | ---: | ---: |
| 58431 | 38 | 1 | 0 |
| 60658 | 2 (terminal47, array48) | 2 | 0 |
| 60666 | 1 (array48) | 3 | 1 |

Native final destruction60744 uses no dynamic values and was already supported;
60752 is the subsequent acknowledged state. The live N2 pilot need not restart
for this coverage improvement. Unknown values in future coalesced batches could
otherwise suppress valid neighboring reports, so the decoder now handles this
known six-bit scalar while keeping strict whole-batch admission. It adds no
completion predicate and accepts no additional unknown schemas.

Tests decode all four exact native/live bodies; verify initial squad16 is
retained; reject every byte truncation; and append a native destruction record
after the argument-bearing record to verify full traversal and unchanged
completion filtering. That appended case is deliberately synthetic coalescing,
not a claim that the original initial batch had trailing reports.

Compact source bodies and expected numeric results:
[warmind-array-sensed-values.json](mission-player-state-20260917-evidence/warmind-array-sensed-values.json).
The hardware source is
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
Only the live C06 schema body is retained, without its transport/authentication
envelope. Static analysis used local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, with provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No live controls, profile mutation, or deployment occurred.
