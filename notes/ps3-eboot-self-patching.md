# PS3 EBOOT SELF Patching Notes

Date: 2026-05-26

This records the working path for producing a patched Destiny 1 PS3 `EBOOT.BIN`
that Evilnat 4.93 PEX will launch. The important lesson is that rebuilding a
new NPDRM SELF with public tools is not equivalent to patching the original
container.

## Context

Target title:

```text
NPUB31202
Content ID: UP0002-NPUB31202_00-DESTINYTHEGAME01
Installed EBOOT: /dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN
```

Updated PS3 dump used locally:

```text
.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.BIN
.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf
.d1/ps3-dump-update/NPUB31202/USRDIR/destiny.edat
```

Stock updated `EBOOT.BIN`:

```text
SHA256 c8f88c3b74ab633256aea19d4736fcaf02a54a767f8474d1c0f000944834c894
```

Stock updated decrypted ELF:

```text
SHA256 e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206
```

## TLS Patch Offsets

The updated EBOOT moved the TLS material relative to the old baseline.

```text
CA bundle VA:      0x012d3740
CA bundle offset:  0x012c3740
CA bundle length:  2390 bytes

TLS verifier callback VA:     0x00b2b640
TLS verifier callback offset: 0x00b1b640
```

The patcher now autodetects both the old and updated layouts:

```text
tools/ps3_capture_patch_elf.py
```

The CA-only patched ELF that launched successfully after in-place SELF wrapping:

```text
.d1/ps3-capture-update/ca/EBOOT.ps3capture.elf
SHA256 c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8
```

## What Failed

Several conventional SELF wrapping approaches produced immediate launch errors.

`make_self_npdrm` candidate:

```text
.d1/ps3-capture-update/ca/EBOOT.BIN
SHA256 fda63a62ecd3f1daf63805fb1e69834aaa22af15e039c6191af8cfeb9c0aca55
Result: 80010007
```

PSL1GHT / fSELF / NPDRM variants:

```text
plain fSELF:       80029530
NPDRM variants:   80029534
```

After adding the title RAP and using scetool with the proper LOCAL NPDRM license,
synthetic scetool-built SELFs still failed:

```text
scetool-1c-450-local-rap-derived-explicit-keyset: 80029530
scetool-0a-local-rap-derived:                    80029530
```

Interpretation:

```text
80029534 was the NPDRM/klicensee path being wrong.
80029530 remained after fixing license data, so the loader was rejecting the
synthetic SELF container shape rather than the patched ELF payload itself.
```

The synthetic scetool output differed from stock in loader-visible ways:

```text
Stock EBOOT size:          0x18f88a0
Synthetic scetool size:    0x18efda0
Stock header length:       0x0a80
Synthetic header length:   0x0b80 or 0x0800 depending options
Stock metadata sections:   7
Synthetic sections:        4 or 9 depending options
Stock SCE version:         present
Synthetic SCE version:     absent
```

## License Material

The `xai_plugin` klicensee command initially pulled a key for `destiny.edat`:

```text
klicensee: REDACTED_KLICENSEE
File: /dev_hdd0/game/NPUB31202/USRDIR/destiny.edat
```

That key is not the right input for the EBOOT NPDRM wrapper.

The correct EBOOT license path used the title RAP:

```text
/dev_hdd0/exdata/UP0002-NPUB31202_00-DESTINYTHEGAME01.rap
```

Local copy:

```text
.d1/ps3-dump-update/exdata/UP0002-NPUB31202_00-DESTINYTHEGAME01.rap
.d1/scetool/data/UP0002-NPUB31202_00-DESTINYTHEGAME01.rap
```

Once the RAP was available, scetool could decrypt the stock EBOOT back to the
same ELF as RPCS3:

```sh
PS3=/Users/nickgregory/dev/d1/.d1/scetool/data \
  .d1/scetool/scetool \
  --decrypt \
  .d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.BIN \
  .d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.scetool-decrypted-from-rap.elf
```

Validation:

```text
EBOOT.scetool-decrypted-from-rap.elf
SHA256 e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206
```

## Tooling Setup

Local scetool:

```text
.d1/scetool/scetool
```

Required data files:

```text
.d1/scetool/data/keys
.d1/scetool/data/ldr_curves
.d1/scetool/data/vsh_curves
```

The missing curve files came from:

```text
.d1/ps3mfw-builder-0.2.1-mod/data/ldr_curves
.d1/ps3mfw-builder-0.2.1-mod/data/vsh_curves
```

The newer PS3MFW keyfile had CRLF line endings; normalize it before scetool use:

```sh
perl -0pi -e 's/\r\n/\n/g' .d1/scetool/data/keys
```

## Working Solution

The accepted approach is to patch the original SELF in place, not rebuild a new
SELF. The script:

```text
tools/ps3_self_patch_in_place.py
```

does this:

```text
1. Reads the original SELF container.
2. Uses the RAP-derived LOCAL NPDRM key to decrypt metadata.
3. Decrypts only the existing payload metadata sections.
4. Replaces changed bytes from the patched ELF into matching original sections.
5. Refreshes affected metadata section HMACs.
6. Updates the digest control info to the patched ELF SHA1.
7. Re-encrypts metadata and payload in the original container.
```

For the CA-only TLS patch, only metadata section `0` changed.

Command used:

```sh
python3 tools/ps3_self_patch_in_place.py \
  --self-in .d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.BIN \
  --original-elf .d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf \
  --patched-elf .d1/ps3-capture-update/ca/EBOOT.ps3capture.elf \
  --rap .d1/ps3-dump-update/exdata/UP0002-NPUB31202_00-DESTINYTHEGAME01.rap \
  --keys .d1/scetool/data/keys \
  --keyset-version 0004005000000000 \
  --self-out .d1/ps3-capture-update/inplace-1c-450-rap/EBOOT.BIN
```

Working output:

```text
.d1/ps3-capture-update/inplace-1c-450-rap/EBOOT.BIN
SHA256 1bdcf25e69d375c9fcf066470bf522bd364a9c4de8f423ef8ef35f8f7949721d
```

This launched on the PS3.

## Validation

The final in-place patched EBOOT preserves the stock container shape:

```text
Key revision:       0x001C
Header length:      0x0000000000000A80
Data length:        0x00000000018F7DE8
Metadata sections:  7
Key count:          0x34
SCE version:        present
FW version:         04.50
NPDRM type:         LOCAL / EXEC
Content ID:         UP0002-NPUB31202_00-DESTINYTHEGAME01
NPDRM CI hash:      A4 36 53 E7 E7 EC F8 35 58 FF B2 34 FF 77 0A 04
```

Validate decrypts back to the patched ELF:

```sh
PS3=/Users/nickgregory/dev/d1/.d1/scetool/data \
  .d1/scetool/scetool \
  --decrypt \
  .d1/ps3-capture-update/inplace-1c-450-rap/EBOOT.BIN \
  .d1/ps3-capture-update/inplace-1c-450-rap/EBOOT.scetool-decrypted.elf

shasum -a 256 \
  .d1/ps3-capture-update/inplace-1c-450-rap/EBOOT.scetool-decrypted.elf \
  .d1/ps3-capture-update/ca/EBOOT.ps3capture.elf
```

Expected result:

```text
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8  .d1/ps3-capture-update/inplace-1c-450-rap/EBOOT.scetool-decrypted.elf
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8  .d1/ps3-capture-update/ca/EBOOT.ps3capture.elf
```

## Upload

Before replacing the console file, keep an original backup. Then upload:

```sh
curl -T .d1/ps3-capture-update/inplace-1c-450-rap/EBOOT.BIN \
  ftp://ps3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN
```

If launch fails, restore the known-good original EBOOT from the PS3 dump or the
console backup.

## Future Rules

Prefer in-place SELF patching for PS3 retail EBOOT changes on this console.

Do not treat a scetool-decryptable synthetic SELF as launchable. Decryptability
only proves the crypto layer is internally consistent; it does not prove the
retail loader will accept the container.

For future patches:

```text
Patch ELF bytes without changing ELF size.
Preserve the original SELF container.
Use the RAP for EBOOT NPDRM, not the EDAT klicensee.
Verify by decrypting the final EBOOT and comparing it to the intended patched ELF.
Runtime-test on hardware before assuming a wrapper format is accepted.
```
