# PS3 capture ELF with local P2P session-key logging

`tools/ps3_capture_patch_elf.py --p2p-keylog` adds a disk logger to the
verified updated ELF, alongside the existing capture CA change. It logs keys
negotiated by this client after successful bdDTLS derivation. It does not
change peer selection, endpoints, handshakes, or authentication results.

The first two September 11 hardware builds used
`/dev_hdd0/d1-p2p-keys.bin` and `/dev_hdd0/tmp/d1-p2p-keys.bin`. Both survived
a complete peer handshake and sustained bidirectional encrypted traffic, but
neither created a file. The failure is consistent with title filesystem
permissions: the console reports `/dev_hdd0` as root-owned mode `0755` and
`/dev_hdd0/tmp` as root-owned mode `0700`. CFW FTP access to those paths does
not mean the retail game process can create a file there.

The corrected build logs to **`/dev_hdd1/d1-p2p-keys.bin`**. Destiny mounts
`/dev_hdd1` as its writable syscache during boot; on the same failed run it
created `/dev_hdd1/iaa.txt` at the current boot time. This proves the intended
process has write access there. The corrected SELF was installed and download-verified. The September 11
`20260911-214510` capture subsequently produced a usable key log. Its SELF SHA256 is
`2c3630daccb3719538f118b64f31511a6967eb4060d6a294d4d17ed78e80832a`.
Provenance is the `p2p-keylog-hdd1-20260911` manifest pair under
`progress_logs/patch_manifests/ps3-capture-update-ca/`. On September 13, the native bdDTLS decoder authenticated all 13,659 data
packets in that capture across four directional streams. The accompanying BAP
trace includes a Tower world-host migration; see `notes/shared-tower.md` and
`captures/ps3/analysis/20260913-continuity/README.md`.

## Build and retrieve

```sh
python3 tools/ps3_capture_patch_elf.py \
  --source .d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf \
  --output .d1/ps3-capture-update/p2p-keylog-20260911/EBOOT.elf \
  --ca-cert .d1/ps3-capture-ca/ca.pem \
  --p2p-keylog \
  --manifest progress_logs/patch_manifests/ps3-capture-update-ca/EBOOT.1.24.ca.p2p-keylog-20260911.patches.json
```

The input must be the verified updated ELF, optionally with only its CA bundle
changed. Complete non-CA content is checked against a known hash. Reapplying
the identical logger is supported; unrelated patches, an occupied cave, and
a different existing logger path are rejected. The new build uses the same
CA bytes as the working CA-only capture ELF, without disabling certificate
validation or applying local-server bootstrap patches.

The log appends to **`/dev_hdd1/d1-p2p-keys.bin`**. Destiny has already mounted
that syscache before P2P negotiation. `--p2p-keylog-path` can select another
absolute `/dev_hdd0/` or `/dev_hdd1/` path whose parent exists, but hardware
shows that arbitrary HDD0 paths may be inaccessible to the title. Each
successful derivation opens, writes one 112-byte record, and closes the file.
No record appears until a P2P/bdDTLS derivation succeeds; a solo activity may
produce none. Repeated negotiations can produce multiple records for a
security ID. Retrieve HDD1 logs before a later cache clear.

Keep the file with its corresponding pcap and HTTPS/BAP logs under ignored
local state. Retrieve and decode it after the session:

```sh
curl --fail ftp://ps3/dev_hdd1/d1-p2p-keys.bin \
  --output .d1/runlogs/<capture>/d1-p2p-keys.bin
python3 tools/ps3_p2p_keylog.py .d1/runlogs/<capture>/d1-p2p-keys.bin \
  --output .d1/runlogs/<capture>/d1-p2p-keys.json
```

The reader creates a new JSON file with mode 0600 and rejects malformed or
partial records. Raw and decoded logs contain session secrets and stay
untracked. Archive/remove the console log between captures if a separate file
per run is desired; the logger intentionally never truncates it.

For physical installation, use the original-container wrapping procedure in
`notes/ps3-eboot-self-patching.md`, not a synthetic fSELF. This build also has
a prepared `EBOOT.BIN` next to the ELF. At the user's subsequent request it
was installed on PS3 and download-verified, with the previous executable kept
as `EBOOT.BIN.pre-p2p-20260911-192616`. That earlier hardware launch reached Tower but did not write the HDD0 log;
the subsequent HDD1 build above produced the verified session log. See the deployment and inspection addenda in
`progress_logs/2026-09-11-ps3-p2p-keylog.md`.

## Current binary addresses and record format

Stock updated ELF SHA256:
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.
The commonly analyzed `EBOOT.1.24.elf` with SHA256 `c0961b92…` already contains
the capture CA change; it is not the pristine input.

The current bdDTLS derivation is **`0x00b55430`**, reached from callers at
`0x00b565c4`, `0x00b57f44`, `0x00b5837c`, and `0x00b5863c`.
Historical notes' `0x00a68c9c` does not identify that routine in this ELF.
The function is resolved independently through the `cypherKeySuffix` and
`SuffixForHMACKey` string pointers and raw PPC instructions.

An audit after the failed hardware runs found that the longstanding `destiny`
Ghidra project points at an RPCS3-side ELF with SHA256 `e14e1c…`, not this
hardware input. At the four addresses above that stale program contains
unrelated instructions. The exact `e7f100…` hardware ELF was therefore
imported separately into the headless project `.d1/ghidra-p2p-audit`; forced
disassembly there confirms all four calls, the `0x1f0` derivation frame, key
buffers, success hook, and cave mapping. The synthetic logger test remains
useful, but it never validated console filesystem permission.

- At `0x00b554b8`, a NOP becomes `std r29,0x98(r1)`. This preserves the
  security-ID pointer in an otherwise unused slot in the derivation frame.
  Original outgoing arguments end before this slot; locals resume at `+0xa0`.
- At `0x00b55a40`, the final success instruction branches to a verified zero
  cave at `0x010d8ec0`, size `0x300`, within an executable PT_LOAD segment.
  It then executes the displaced `li r3,1` and returns to `0x00b55a44`.
- The logger uses its own stack frame, preserves volatile GPRs and
  CR/XER/CTR/LR, and leaves the original frame and session unchanged. It uses
  LV2 file syscalls 801/803/804 with append/create/write flags. Open/write
  failures do not change the derivation's successful return value. It makes
  no retries; a partial write remains a detectable malformed record.

All numeric fields are big-endian; byte strings preserve their memory order:

| Offset | Size | Meaning/source |
| --- | ---: | --- |
| `0x00` | 8 | Magic/version `D1PKLOG1` |
| `0x08` | 4 | Record length, 112 |
| `0x0c` | 4 | Session object address, `r16` |
| `0x10` | 8 | Raw processor timebase ticks; not a Unix timestamp |
| `0x18` | 8 | Original caller return address |
| `0x20` | 8 | `bdSecurityID` bytes |
| `0x28` | 16 | Looked-up `bdSecurityKey`, original SP `+0xa8` |
| `0x38` | 16 | Actual key passed to cipher initialization, original SP `+0xf8` |
| `0x48` | 4 | HMAC key length, session `+0x30` |
| `0x4c` | 32 | HMAC key storage, session `+0x10`, zero-padded |
| `0x6c` | 4 | Cipher digest length, original SP `+0xa4` |

The log records final cipher/HMAC keys, so offline experimentation need not
reconstruct the ECC private key. It does not itself decrypt packets or decode
multiplayer replication. Match security IDs to the captured handshake/BAP
records and keep keys with the capture from which they came.

## Validation

`tools/GhidraTestP2PKeylog.java` runs the actual generated instruction bytes
in Ghidra's PPC64 p-code emulator. Synthetic input includes an unaligned
security-ID pointer and distinct key buffers. Mocked LV2 calls check path,
flags, mode, FD, record bytes, close-after-write-failure behavior, and normal
return after open failure. The harness deliberately clobbers volatile state
at syscall boundaries and verifies all GPRs, special registers, the parent
frame, and session contents afterward. Timebase reads and filesystem syscalls
are mocked. Exact hardware-ELF disassembly now validates the hook context
separately; HDD1 file creation and handshake timing still require the next
hardware run.

```sh
python3 -m unittest discover -s tools/tests -p test_ps3_p2p_keylog.py
python3 -c 'import sys; from pathlib import Path; sys.path.insert(0,"tools"); from ps3_p2p_keylog import logger_code; Path(".d1/runlogs/p2p-keylog-build/logger.bin").write_bytes(logger_code())'
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless .d1 ghidra-p2p-audit \
  -readOnly -noanalysis -process EBOOT.scetool-decrypted-from-rap.elf -scriptPath tools \
  -postScript GhidraTestP2PKeylog.java .d1/runlogs/p2p-keylog-build/logger.bin \
  -log /dev/null -scriptlog /dev/null
```

Current patch provenance:
`progress_logs/patch_manifests/ps3-capture-update-ca/EBOOT.1.24.ca.p2p-keylog-hdd1-20260911.patches.json`.

## Strict decoder regression prerequisite

The September 27 review uses the same September 11 hardware corpus, not a new
capture. The private keylog is now ignored at
`.d1/runlogs/strict-transport-20260927/retail-20260911-session-keys.bin`
(SHA256 `f22b7d65cb7559a1710270661fbe0e53700b835c1992676bc4ac273b1f3d9170`).
Its accidentally tracked copy was removed without rewriting history. Keep raw
and decoded keys private. See the compact corpus provenance in
`captures/ps3/analysis/20260913-continuity/README.md` and current transport
contract in `notes/network-observations.md`.
