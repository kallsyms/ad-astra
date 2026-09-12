#!/usr/bin/env python3
"""Local PS3 bdDTLS session-key logging patch and binary-log reader (v1.24).

Use ps3_capture_patch_elf.py --p2p-keylog to build an ELF. This module emits
only the local file logger; it does not redirect or alter network traffic.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import struct

from patch_eboot import (
    ppc_addi, ppc_bdnz, ppc_bne, ppc_branch, ppc_branch_link, ppc_cmpwi,
    ppc_ld, ppc_li, ppc_load_imm32, ppc_lbz, ppc_lwz, ppc_mflr, ppc_mtlr,
    ppc_mtctr, ppc_std, ppc_stdu, ppc_stb, ppc_stw, ppc_words,
)

# Destiny mounts /dev_hdd1 as its writable syscache during boot. Retail title
# processes cannot create arbitrary files at /dev_hdd0 or its root-owned tmp
# directory on hardware, even though a CFW FTP server can access those paths.
DEFAULT_LOG_PATH = '/dev_hdd1/d1-p2p-keys.bin'
MAGIC = b'D1PKLOG1'
RECORD_SIZE = 112
CAVE_VA = 0x010D8EC0
CAVE_SIZE = 0x300
SAVE_ID_VA = 0x00B554B8
SUCCESS_VA = 0x00B55A40
CA_OFFSET = 0x012C3740
CA_SIZE = 2390
# Pristine updated ELF with only the CA slot zeroed. Allows a changed CA,
# while rejecting other versions, force patches, or an occupied code cave.
BASE_SHA256 = '8327f58fe1df47b061f05a63439a3ba9949c767e854cab7db83927f1a6722118'


def logger_code(log_path: str = DEFAULT_LOG_PATH) -> bytes:
    """Preserve volatile state, append one record, restore, and return success.

    The existing derivation frame has an unused aligned slot at +0x98, where
    the SAVE_ID hook preserves r29 (the security-ID pointer). At success r16
    still names the session; cipher bytes remain at old SP+0xf8. Nothing is
    stored in a global scratch buffer, so simultaneous sessions are independent.
    """
    path = log_path.encode('ascii') + b'\0'
    allowed_roots = ('/dev_hdd0/', '/dev_hdd1/')
    if (not log_path.startswith(allowed_roots) or '..' in log_path.split('/')
            or '\0' in log_path or len(path) > 96):
        raise ValueError(
            'log path must be an absolute /dev_hdd0/ or /dev_hdd1/ file path, '
            'at most 95 ASCII bytes'
        )
    words: list[int] = []
    labels: dict[str, int] = {}
    fixups = []

    def emit(*values):
        words.extend(values)

    def label(name):
        labels[name] = CAVE_VA + 4 * len(words)

    def branch(name, encoder):
        fixups.append((len(words), name, encoder))
        emit(0)

    # 0x200-byte aligned stack frame; register saves, syscall outputs, record.
    emit(ppc_stdu(1, 1, -0x200))
    saved = [0, *range(2, 13)]
    for i, reg in enumerate(saved):
        emit(ppc_std(reg, 1, 0x80 + i * 8))
    for instruction, offset in [(0x7C000026, 0xE0),  # mfcr r0
                                (0x7C0102A6, 0xE8),  # mfxer r0
                                (0x7C0902A6, 0xF0),  # mfctr r0
                                (ppc_mflr(0), 0xF8)]:
        emit(instruction, ppc_std(0, 1, offset))
    record = 0x120
    for off in (0, 4):
        emit(*ppc_load_imm32(3, int.from_bytes(MAGIC[off:off+4], 'big')),
             ppc_stw(3, 1, record + off))
    emit(ppc_li(3, RECORD_SIZE), ppc_stw(3, 1, record + 8),
         ppc_stw(16, 1, record + 12),
         0x7C6C42E6, ppc_std(3, 1, record + 16),  # mftb r3 (raw ticks)
         ppc_ld(3, 1, 0x400), ppc_std(3, 1, record + 24))  # original caller LR

    def copy(source, destination, size):
        emit(source, ppc_addi(4, 1, record + destination), ppc_li(5, size))
        branch('copy', ppc_branch_link)

    copy(ppc_ld(3, 1, 0x298), 32, 8)       # bdSecurityID
    copy(ppc_addi(3, 1, 0x2A8), 40, 16)   # looked-up bdSecurityKey
    copy(ppc_addi(3, 1, 0x2F8), 56, 16)   # actual cipher initialization key
    emit(ppc_lwz(3, 16, 0x30), ppc_stw(3, 1, record + 72))
    copy(ppc_addi(3, 16, 0x10), 76, 32)   # HMAC key plus zero padding
    emit(ppc_lwz(3, 1, 0x2A4), ppc_stw(3, 1, record + 108))

    path_load_index = len(words)
    emit(0, 0)  # lis/ori r3, embedded path address
    emit(ppc_li(4, 0o2101),  # O_WRONLY | O_CREAT | O_APPEND; never truncate
         ppc_addi(5, 1, 0x100), ppc_li(6, 0o600), ppc_li(7, 0), ppc_li(8, 0),
         ppc_li(11, 801), 0x44000002, ppc_cmpwi(3, 0))  # sys_fs_open
    branch('restore', ppc_bne)
    emit(ppc_lwz(3, 1, 0x100), ppc_addi(4, 1, record),
         ppc_li(5, RECORD_SIZE), ppc_addi(6, 1, 0x108),
         ppc_li(11, 803), 0x44000002,  # sys_fs_write (one append)
         ppc_lwz(3, 1, 0x100), ppc_li(11, 804), 0x44000002)  # always close
    label('restore')
    for offset, instruction in [(0xE0, 0x7C0FF120),  # mtcrf 0xff,r0
                                (0xE8, 0x7C0103A6),  # mtxer r0
                                (0xF0, ppc_mtctr(0)), (0xF8, ppc_mtlr(0))]:
        emit(ppc_ld(0, 1, offset), instruction)
    for i, reg in enumerate(saved):
        emit(ppc_ld(reg, 1, 0x80 + i * 8))
    emit(ppc_addi(1, 1, 0x200), ppc_li(3, 1))  # displaced instruction
    emit(ppc_branch(CAVE_VA + 4 * len(words), SUCCESS_VA + 4))

    label('copy')
    emit(ppc_mtctr(5))
    label('copy_loop')
    emit(ppc_lbz(9, 3, 0), ppc_stb(9, 4, 0),
         ppc_addi(3, 3, 1), ppc_addi(4, 4, 1))
    branch('copy_loop', ppc_bdnz)
    emit(0x4E800020)
    path_va = CAVE_VA + len(words) * 4
    words[path_load_index:path_load_index+2] = ppc_load_imm32(3, path_va)
    for index, name, encoder in fixups:
        words[index] = encoder(CAVE_VA + index * 4, labels[name])
    code = ppc_words(*words) + path
    if len(code) > CAVE_SIZE:
        raise ValueError(f'logger exceeds verified code cave: {len(code)} > {CAVE_SIZE}')
    return code.ljust(CAVE_SIZE, b'\0')


def patches(data: bytes, log_path: str = DEFAULT_LOG_PATH):
    """Validate the complete non-CA base and return reviewed replacement spans."""
    spans = [
        ('P2P security-ID scratch slot', SAVE_ID_VA, bytes.fromhex('60000000'),
         ppc_words(ppc_std(29, 1, 0x98))),
        ('P2P successful derivation hook', SUCCESS_VA, bytes.fromhex('38600001'),
         ppc_words(ppc_branch(SUCCESS_VA, CAVE_VA))),
        ('P2P local file logger', CAVE_VA, bytes(CAVE_SIZE), logger_code(log_path)),
    ]
    normalized = bytearray(data)
    for name, va, old, new in spans:
        off = va - 0x10000
        if data[off:off+len(old)] not in (old, new):
            raise ValueError(f'{name}: unexpected bytes at {va:#x}; refusing patch')
        normalized[off:off+len(old)] = old
    normalized[CA_OFFSET:CA_OFFSET+CA_SIZE] = bytes(CA_SIZE)
    if hashlib.sha256(normalized).hexdigest() != BASE_SHA256:
        raise ValueError('P2P logger requires the verified updated ELF, optionally CA-patched only')
    return spans


def read_records(data: bytes):
    if len(data) % RECORD_SIZE:
        raise ValueError(f'truncated key log: {len(data)} bytes is not a multiple of {RECORD_SIZE}')
    for offset in range(0, len(data), RECORD_SIZE):
        r = data[offset:offset+RECORD_SIZE]
        if r[:8] != MAGIC or struct.unpack_from('>I', r, 8)[0] != RECORD_SIZE:
            raise ValueError(f'invalid key log record at offset {offset}')
        length = struct.unpack_from('>I', r, 72)[0]
        if not 0 < length <= 32:
            raise ValueError(f'invalid HMAC key length {length} at offset {offset}')
        yield dict(offset=offset, session=f'0x{struct.unpack_from(">I", r, 12)[0]:08x}',
                   timebase_ticks=struct.unpack_from('>Q', r, 16)[0],
                   caller=f'0x{struct.unpack_from(">Q", r, 24)[0]:08x}',
                   security_id=r[32:40].hex(), security_key=r[40:56].hex(),
                   cipher_key=r[56:72].hex(), hmac_key=r[76:76+length].hex(),
                   cipher_digest_length=struct.unpack_from('>I', r, 108)[0])


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description='Decode a local D1 P2P key log into JSON.')
    parser.add_argument('log', type=Path)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    records = list(read_records(args.log.read_bytes()))
    # The output contains session secrets; keep it in ignored local state.
    with args.output.open('x', encoding='utf-8') as output:
        args.output.chmod(0o600)
        json.dump(records, output, indent=2)
        output.write('\n')
    print(f'wrote {len(records)} session records to {args.output}')
