# Sequence clock consumer audit — 2026-09-17

Bounded read-only inspection; no transport changes, emulator control, runtime
writes, or client patches. The family5 component class is `808026b9`, and its
authoritative schema is `808029a1`. The known start values and stop sentinel
are evidence, not an established complete enum model.

Native primary sequence row2832 has field0=1292, byte field1=0, empty argument
list, and empty reference. Its S05 outer clock is1293. Row2652 similarly has
field0=1017 with outer1018. Native3265 stops sequence `0de80b0d:5:9` using
field0=-1 and byte255. This supports an activation-clock interpretation for
nonnegative field0; the exact consumer comparison remains unresolved.

| Native frame/body | Timestamp | Primary outer clock |
| --- | --- | --- |
|2642/365|1781652659.834574|1006|
|2832/82|1781652688.519080|1293|
|2840/343|1781652690.333220|1313|
|2840/750|1781652690.333220|1314|
|3265/1070|1781652752.833238|1939|

The approximately10Hz relation is capture-supported. Multiple rows can
increment the counter at the same timestamp; it is not an exact conversion
from packet timestamp to one universal frame number. Existing server
`advanceSensorClock` uses100ms ticks plus monotonically increasing sends.
That implementation is not independent proof of native consumer units.

Static dispatch anchors in the analysis ELF:

- `0x1e0a94` handles dirty authoritative state; `0x1e0b84` calls `0x1de520`
  to obtain the authoritative data and `0x1e0b98` calls `0x27a304`.
- In `0x27a304`'s entity path, `0x27a448` loads the runtime resource,
  `0x27a45c` selects callback descriptor `resource+0x64`, and `0x27a46c`
  invokes `0x29093c` with the authoritative payload.
- `0x29093c` resolves that descriptor through `0x19a690`, resolves the target
  resource handle/offset, supports virtual member dispatch, and loads/calls
  the resulting code descriptor at `0x290a14..0x290a1c`.

These are generic dispatch anchors, not the concrete sequence consumer.
A saved family5 resource header through `+0xa0`, especially its callback
record at`+0x64`, can identify the concrete handler without assuming a
vtable or scanning arbitrary code for matching field offsets. The live owner
was asked to collect this read-only metadata after the matched L trial;
no interruption or memory write was requested. No safe activation-clock
rebasing rule is claimed before the handler is resolved.

ELF provenance: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
matching `output_sha256` in
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`
(TLS CA bundle only). Wire source:
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
