# Restoration boss scalar and later support — September 18, 2026

Read-only native actor audit, with compact decoded observations and wire hashes
in `mission-initialization-20260917-evidence/restoration-actor-field8.json`.
The existing later-support gap remains unresolved; no mission policy changed.

The named actor `sq_amb_fallen_ultra__ultra` is b41e2f1d:2:3. Its sensed
schema808005d9 field8 moves monotonically from raw14 at frame4132 through every
integer to raw0 at the recorded Riksis death5133. Root011bc9b4 describes this
as type11, maximum float1.0, four quantized bits, object offset0x3c. Field9 is
another four-bit normalized scalar at0x40. These are plausible health/shield
channels, but this pass did not establish their runtime producers.

The first omitted sparse boss command4518 follows field8=10 at4514; the second
4898 follows field8=6 at4884. This suggests an actor-threshold lead rather than
a squad-clear gate. Correlation does not recover the exact retail condition,
quantization threshold or supporting encounter lifecycle.

Field1 is a different nine-bit quantized scalar with maximum2048. Its native
values repeatedly alternate511 with small1..8 values while field2 increases.
It is not a simple monotonically decreasing health fraction. Do not substitute
that field for field8 based on its width or the old pickup-report helper.

The extraction used the full Go mixed-batch decoder, with the temporary audit
test removed afterwards. A read-only headless Ghidra address-load scan found
no direct materialization of root011bc9b4; that negative result does not locate
the producer. Static ELF was `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No live memory, controller input, client binary or server state was changed.

## Quantization follow-up

The scalar normalization itself is recoverable independently of the producer.
DecodeSchemaReal32Body e44a28..e44a48 passes descriptor lower/upper floats,
bit width, flag0 and flag1 to bef314. That reader calls bf22c0 with N=2^width.
With these flags, bf22f0..bf2348 returns the exact lower endpoint for code0,
the exact upper endpoint for codeN-1, and otherwise
`lower + (upper-lower) * (code-0.5)/(N-2)`. The midpoint constant at4a970 is0.5.
For this four-bit0..1 field, raw10 decodes to about0.67857 and raw6 to0.39286.
Those normalized values still do not establish a health producer or the server's
threshold comparison. Both headless address-materialization scans (schema
root, then handles808005d9/80800868) returned no matches. No guessed threshold
was added to the mission script.
