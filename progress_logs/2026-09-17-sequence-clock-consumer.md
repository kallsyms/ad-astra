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


## Saved L metadata follow-up

Restoration's read-only post-trial L resource dump confirms that resource+0 is
the configuration tag (`80cc3a3e` for sequence7, `80cc3a40` for sequence9),
not a C++ vtable. Both resources contain this callback descriptor at+0x64:
class handle `808026b9`, method index3, live resource handle, target offset0.
Therefore the concrete handler must be resolved through the registered type
method table, not inferred from the first resource word.

`0x19a690` calls `0x12acc8` to resolve that class/method pair.
`0x12ad2c` reads the class object's registration index at+0x16;
`0x12ad38..0x12adac` uses registry `0x01a1d3b0` to obtain the corresponding
method-table resource; `0x12adf0..0x12ae10` indexes its function entries at
16-byte stride using method index3. This narrows the missing live evidence to
the resolved class header and registry metadata. The L resource-only dump does
not contain them, so no concrete consumer or unit conversion is claimed yet.

Source metadata was supplied by the Restoration owner after matched trial L,
which remained blocked. The owner preserved the full non-secret dump as
`progress_logs/restoration-20260917-evidence/live-l-sequence-metadata.json`.
No additional live read was performed by this audit. A follow-up read of the
resolved `808026b9` class object's first0x40 bytes and registry `01a1d3b0`'s
first0x50 bytes was requested only after the next matched M trial.

## Concrete consumer resolved during Warmind I

The owner authorized a read-only lookup on the already loaded Warmind client.
PINE reported running, NPUB31202, UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`. Runtime provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`;
static disassembly below uses the analysis ELF/hash recorded above. No guest
functions, inputs, writes, pause, or process control were used. Metadata is in
`progress_logs/mission-sequence-20260917-evidence/warmind-method-registry.json`.

The native handle resolver uses a 14-bit pool index for handles with bit31 set,
and a 10-bit pool index otherwise (`12acd0..12ace4`). Applying only the latter
to class tags gives an unrelated object. The correct class registration index
is701; method3 resolves through descriptor `01885b78` to code `00c8e164`.

- `c8e1b0..c8e1b8` compares incoming authoritative byte+4 (wire field1)
  against resource+`10c`. `c8e234..c8e248` copies all32 bytes of authority
  into resource+`108`. `c8e250..c8e270` only considers starting when that
  byte changed and is not255. Rewriting field0 alone does not retrigger an
  already applied identical field1. Field1 is therefore a start/change marker;
  this does not establish every possible byte's gameplay meaning.
- Classifier `c8dff0`: configuration+`44` must reference a sequence. Unless
  config byte+`54` is2 or duration float+`48` is nonpositive, it multiplies
  duration by clock frequency (`c8e0b0..c8e0d4`), adds authoritative field0
  (`c8e0e0..c8e0ec`), and rejects when current activity clock is strictly
  greater (`c8e0f0..c8e100`). Additional authored-reference availability gates
  remain at `c8e104..c8e148`; this is not a universal unconditional start.
- Executor `c8d988` computes
  `float(currentActivityClock - authoritativeField0) / clockFrequency`
  at `c8dae0..c8db4c`. It places this elapsed offset in the constructed
  sequence parameters before creation. A stale clock can seek into a sequence
  even when its authored mode bypasses expiry rejection.
- `20fb58` resolves the owning activity via resource+`24` and returns its
  clock through `1da668`. `20fc00` resolves the same activity and returns
  `trunc(1000.0 / activityFloatAt14)` (`20fc90..20fcb4`); fallback without an
  activity is30. The activity float is a millisecond tick interval, not a
  universal hardcoded10Hz clock. `1da668` also uses that interval in its
  real-time interpolation of the activity clock.

Restoration config tags `80cc3a3e` (sequence7) and `80cc3a40` (sequence9)
have component base file offset`194`, sequence references `80cb9336` and
`80cb9338`, durations approximately3.249 and1.910 seconds at component+`48`,
and byte2 at component+`54`. Thus these two bypass the expiry rejection but
still receive elapsed offsets. Their package roots agree with saved L resource
configuration references. Do not claim they are discarded by the duration test.

Restoration subsequently reported matched M success after timed28/30/36-second
ship stages: a real network Square interaction advanced to find_warp_drive.
That proves timing mattered in this trial, not that embedded-clock age is
irrelevant. New effect starts whose native field0 equals their source outer
clock minus1 can preserve that relationship to the final outgoing outer
clock. Retained older active snapshots must preserve age; stop markers must
remain unchanged. The observed duplicate-byte guard also means clock rebasing
must not be presented as a restart mechanism for already applied starts.

## Full authoritative layout coverage

Integration coverage exposed native Restoration3317/body207 sequence
`0de80b0d:5:1`, which carries an argument and needs131 bits. The complete
`808029a1` descriptor at`011ed98c` has four mandatory fields: int32 clock,
byte marker, nested`80805cf5`, and reference`808004b1`.
`80805cf5` at`01188224` holds a2-bit count followed by `80805c64` at`0116ebbc`,
a capacity-three uint32 array. Reference`808004b1` at`0115a90c` contains
key32/family7/index16. There are no optional-presence bits or sensed tail in
these complete authoritative records. Exact extent is99+32*argumentCount bits.

A read-only scan of all native S05 frames2500..5479 and55000 onward found37
fresh reset-authority starts whose nonnegative clock equals source outer−1
and whose marker is not255. All consumed exactly that full schema:

| Shape | Count | First example |
| --- | --- | --- |
| No arguments, empty reference,99 bits |32|2652/body59|
| One argument, empty reference,131 bits |3|3317/body207, argument3|
| No arguments, nonempty reference,99 bits |1|59212/body68, reference85639451:44:137|
| No arguments, nonempty reference,99 bits |1|60822/body29, reference82945a01:44:26|

The helper now validates this complete bounded layout rather than requiring
empty arguments/references. Tests cover native rich examples and capacities0..3,
including truncated arrays, while proving only field0 changes. Arguments and
references retain their exact bits; their contents are not interpreted as
mission commands or resource permissions. Catalog and new-effect scoping
remain the caller's responsibility.

## Server integration

The effect projector now records the source S05 clock before choosing the
outgoing transport clock, then rebases only fresh sequence starts after that
choice. Complete package catalogs resolve the sequence key and authoritative
schema for Restoration and Warmind. Conflicting or unknown bindings fail
explicitly; unrelated missions keep their existing projection.

Integration tests cover selected native effect rows from both missions with
an outgoing clock advanced by50000 ticks, checking every unchanged bit outside
the activation clock. The richer3317 arguments and nonempty references retain
their exact encoding. Live M/I predate this integration, so their outcomes
must not be attributed to this change.
