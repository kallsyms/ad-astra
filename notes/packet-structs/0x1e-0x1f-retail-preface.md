# 0x1E/0x1F Retail Preface

The clear preface precedes C19 login. C1e is 128 bytes; S1f adds a BE16
status and is 130 bytes. Both contain `DESTINY`, version 1, and sixty
big-endian uint16 random padding samples. They are represented by
`RetailPrefaceRequest` and `RetailPrefaceResponse` in
`v2/internal/bap/packets.go`.

| Message | Offset | Type | Meaning |
| --- | ---: | --- | --- |
| C1e | 00 | [7]byte | Magic `DESTINY` |
| C1e | 07 | uint8 | Version 1 |
| C1e | 08 | [60]uint16 BE | RandomPadding |
| S1f | 00 | uint16 BE | Status, 200 on success |
| S1f | 02 | [7]byte | Magic `DESTINY` |
| S1f | 09 | uint8 | Version 1 |
| S1f | 0a | [60]uint16 BE | RandomPadding |

September 26 headless Ghidra RE resolved the former opaque material:

- `008c75a8–008c75b8` copies the eight-byte marker/version into the request.
- `008c75bc–008c75f4` seeds a PRNG and emits sixty 16-bit samples. Each sample
  uses the upper 16 bits of `1664525 * state + 1013904223`.
- C1e serializer `00478708` copies the complete request.
- S1f decoder `00478764` checks its **128-byte body after status** and capacity,
  then copies it. The decompiled body can be obtained at `0047876c`, past the
  register-save thunk which otherwise truncates Ghidra's function.
- Consumer `008c7c94` (body `008c7c9c`) checks status200 and invokes the decoder
  into a temporary stack buffer. Only S1a login material is retained. S1f's
  random padding does not become an identity, encryption key or challenge.

Both `authenticateConnection` and normal clear session dispatch now call
`generateRetailPrefaceResponse`: validate the request, generate fresh random
samples and serialize the response. Using crypto/rand is a local implementation
choice; the client does not compare response samples to its request PRNG.

Independent June8 hardware frames98/99 in
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` remain
parser/serialization evidence. Test-only `LoadRetailPrefaceFixture` is in
`generated_capture_test.go`; neither server path opens it. Behavioral tests
cover fresh padding, malformed marker rejection and preface+C19 authentication.

Program: Ghidra root `destiny`, `EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
The image is CA-only patched; provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Read-only headless analysis left the project and binary unchanged.
