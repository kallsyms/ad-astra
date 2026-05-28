#!/usr/bin/env python3
"""Patch an NPDRM SELF payload while preserving the original SELF container.

This is intentionally narrow: it uses the original SELF's decrypted metadata
layout and only replaces ELF program-header payload bytes that differ between
an original ELF and a patched ELF. It then refreshes the affected section HMACs
and re-encrypts the existing SELF in-place.
"""

from __future__ import annotations

import argparse
import hashlib
import hmac
import struct
from pathlib import Path

from cryptography.hazmat.primitives.ciphers import Cipher, algorithms, modes


SCE_HEADER_SIZE = 0x20
METADATA_INFO_SIZE = 0x40
METADATA_HEADER_SIZE = 0x20
METADATA_SECTION_HEADER_SIZE = 0x30

METADATA_SECTION_TYPE_PHDR = 2
METADATA_SECTION_ENCRYPTED = 3
CONTROL_INFO_TYPE_DIGEST = 2
SELF_TYPE_NPDRM = "NPDRM"

NP_KLIC_KEY_NAME = "NP_klic_key"

RAP_INIT_KEY = bytes.fromhex("869F7745C13FD890CCF29188E3CC3EDF")
RAP_PBOX = [0x0C, 0x03, 0x06, 0x04, 0x01, 0x0B, 0x0F, 0x08, 0x02, 0x07, 0x00, 0x05, 0x0A, 0x0E, 0x0D, 0x09]
RAP_E1 = bytes.fromhex("A93E1FD67C55A329B75FDDA62A95C7A5")
RAP_E2 = bytes.fromhex("67D45DA3296D006A4E7C537BF5538C74")


def aes_ecb_decrypt(key: bytes, data: bytes) -> bytes:
    dec = Cipher(algorithms.AES(key), modes.ECB()).decryptor()
    return dec.update(data) + dec.finalize()


def aes_cbc_decrypt(key: bytes, iv: bytes, data: bytes) -> bytes:
    dec = Cipher(algorithms.AES(key), modes.CBC(iv)).decryptor()
    return dec.update(data) + dec.finalize()


def aes_cbc_encrypt(key: bytes, iv: bytes, data: bytes) -> bytes:
    enc = Cipher(algorithms.AES(key), modes.CBC(iv)).encryptor()
    return enc.update(data) + enc.finalize()


def aes_ctr_xcrypt(key: bytes, iv: bytes, data: bytes) -> bytes:
    ctx = Cipher(algorithms.AES(key), modes.CTR(iv)).encryptor()
    return ctx.update(data) + ctx.finalize()


def parse_keys(path: Path) -> list[dict[str, str]]:
    entries: list[dict[str, str]] = []
    cur: dict[str, str] | None = None
    for raw in path.read_text().splitlines():
        line = raw.strip()
        if not line:
            continue
        if line.startswith("[") and line.endswith("]"):
            if cur:
                entries.append(cur)
            cur = {"name": line[1:-1]}
            continue
        if cur is not None and "=" in line:
            k, v = line.split("=", 1)
            cur[k.strip()] = v.strip()
    if cur:
        entries.append(cur)
    return entries


def get_other_key(entries: list[dict[str, str]], name: str) -> bytes:
    for e in entries:
        if e.get("name") == name and "key" in e:
            return bytes.fromhex(e["key"])
    raise KeyError(f"missing key entry {name}")


def get_npdrm_keyset(entries: list[dict[str, str]], revision: int, preferred_version: str | None) -> tuple[bytes, bytes]:
    def entry_revision(e: dict[str, str]) -> int:
        return int(e.get("revision", "0").split()[0], 16)

    matches = [
        e
        for e in entries
        if e.get("type") == "SELF"
        and e.get("self_type") == SELF_TYPE_NPDRM
        and entry_revision(e) == revision
        and "erk" in e
        and "riv" in e
    ]
    if not matches:
        raise KeyError(f"missing NPDRM SELF keyset revision {revision:04X}")
    if preferred_version:
        for e in matches:
            if e.get("version", "").upper() == preferred_version.upper():
                return bytes.fromhex(e["erk"]), bytes.fromhex(e["riv"])
    matches.sort(key=lambda e: int(e.get("version", "0"), 16), reverse=True)
    return bytes.fromhex(matches[0]["erk"]), bytes.fromhex(matches[0]["riv"])


def rap_to_klicensee(rap: bytes) -> bytes:
    if len(rap) != 0x10:
        raise ValueError("RAP must be 16 bytes")
    buf = bytearray(aes_ecb_decrypt(RAP_INIT_KEY, rap))
    for _ in range(5):
        for i in range(16):
            p = RAP_PBOX[i]
            buf[p] ^= RAP_E1[p]
        for i in range(15, 0, -1):
            p = RAP_PBOX[i]
            pp = RAP_PBOX[i - 1]
            buf[p] ^= buf[pp]
        carry = 0
        for i in range(16):
            p = RAP_PBOX[i]
            kc = buf[p] - carry
            ec2 = RAP_E2[p]
            if carry != 1 or kc != 0xFF:
                carry = 1 if kc < ec2 else 0
                buf[p] = (kc - ec2) & 0xFF
            elif kc == 0xFF:
                buf[p] = kc & 0xFF
    return bytes(buf)


def parse_sce_header(buf: bytes) -> dict[str, int]:
    magic, version, key_revision, header_type, metadata_offset, header_len, data_len = struct.unpack_from(">IIHHIQQ", buf, 0)
    if magic != 0x53434500:
        raise ValueError("not an SCE file")
    return {
        "version": version,
        "key_revision": key_revision,
        "header_type": header_type,
        "metadata_offset": metadata_offset,
        "header_len": header_len,
        "data_len": data_len,
    }


def parse_self_header(buf: bytes) -> dict[str, int]:
    vals = struct.unpack_from(">QQQQQQQQQQ", buf, SCE_HEADER_SIZE)
    keys = [
        "header_type",
        "app_info_offset",
        "elf_offset",
        "phdr_offset",
        "shdr_offset",
        "section_info_offset",
        "sce_version_offset",
        "control_info_offset",
        "control_info_size",
        "padding",
    ]
    return dict(zip(keys, vals))


def parse_metadata(meta_tail: bytes) -> tuple[dict[str, int], list[dict[str, int]], int]:
    sig_input_length, unknown0, section_count, key_count, opt_header_size, unknown1, unknown2 = struct.unpack_from(">QIIIIII", meta_tail, 0)
    metah = {
        "sig_input_length": sig_input_length,
        "unknown0": unknown0,
        "section_count": section_count,
        "key_count": key_count,
        "opt_header_size": opt_header_size,
        "unknown1": unknown1,
        "unknown2": unknown2,
    }
    sections = []
    off = METADATA_HEADER_SIZE
    for _ in range(section_count):
        fields = struct.unpack_from(">QQIIIIIIII", meta_tail, off)
        sections.append(
            {
                "data_offset": fields[0],
                "data_size": fields[1],
                "type": fields[2],
                "index": fields[3],
                "hashed": fields[4],
                "sha1_index": fields[5],
                "encrypted": fields[6],
                "key_index": fields[7],
                "iv_index": fields[8],
                "compressed": fields[9],
            }
        )
        off += METADATA_SECTION_HEADER_SIZE
    return metah, sections, off


def elf64_program_headers(elf: bytes) -> list[dict[str, int]]:
    if elf[:4] != b"\x7fELF" or elf[4] != 2 or elf[5] != 2:
        raise ValueError("expected big-endian ELF64")
    e_phoff = struct.unpack_from(">Q", elf, 0x20)[0]
    e_phentsize = struct.unpack_from(">H", elf, 0x36)[0]
    e_phnum = struct.unpack_from(">H", elf, 0x38)[0]
    phdrs = []
    for i in range(e_phnum):
        off = e_phoff + i * e_phentsize
        p_type, p_flags = struct.unpack_from(">II", elf, off)
        p_offset, p_vaddr, p_paddr, p_filesz, p_memsz, p_align = struct.unpack_from(">QQQQQQ", elf, off + 8)
        phdrs.append(
            {
                "type": p_type,
                "flags": p_flags,
                "offset": p_offset,
                "vaddr": p_vaddr,
                "paddr": p_paddr,
                "filesz": p_filesz,
                "memsz": p_memsz,
                "align": p_align,
            }
        )
    return phdrs


def patch_digest_control_info(out: bytearray, selfh: dict[str, int], patched_elf: bytes) -> bool:
    off = selfh["control_info_offset"]
    end = off + selfh["control_info_size"]
    digest = hashlib.sha1(patched_elf).digest()
    while off + 16 <= end:
        ci_type, ci_size, ci_next = struct.unpack_from(">IIQ", out, off)
        if ci_type == CONTROL_INFO_TYPE_DIGEST:
            out[off + 16 + 20 : off + 16 + 40] = digest
            return True
        if ci_size == 0 or ci_next == 0:
            break
        off += ci_size
    return False


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--self-in", required=True, type=Path)
    ap.add_argument("--original-elf", required=True, type=Path)
    ap.add_argument("--patched-elf", required=True, type=Path)
    ap.add_argument("--rap", required=True, type=Path)
    ap.add_argument("--keys", required=True, type=Path)
    ap.add_argument("--keyset-version", default=None, help="Preferred SELF keyset version, e.g. 0004005000000000")
    ap.add_argument("--self-out", required=True, type=Path)
    args = ap.parse_args()

    src = args.self_in.read_bytes()
    out = bytearray(src)
    original_elf = args.original_elf.read_bytes()
    patched_elf = args.patched_elf.read_bytes()
    if len(original_elf) != len(patched_elf):
        raise ValueError("original and patched ELF sizes differ")

    entries = parse_keys(args.keys)
    sceh = parse_sce_header(out)
    selfh = parse_self_header(out)
    erk, riv = get_npdrm_keyset(entries, sceh["key_revision"], args.keyset_version)
    np_klic_key = get_other_key(entries, NP_KLIC_KEY_NAME)
    klicensee = rap_to_klicensee(args.rap.read_bytes())
    npdrm_key = aes_ecb_decrypt(np_klic_key, klicensee)

    metai_off = SCE_HEADER_SIZE + sceh["metadata_offset"]
    metah_off = metai_off + METADATA_INFO_SIZE
    metai_wrapped = bytes(out[metai_off : metai_off + METADATA_INFO_SIZE])
    metai_after_np = aes_cbc_decrypt(npdrm_key, b"\0" * 16, metai_wrapped)
    metai_plain = aes_cbc_decrypt(erk, riv, metai_after_np)
    meta_key = metai_plain[:16]
    meta_iv = metai_plain[32:48]

    meta_tail = bytearray(aes_ctr_xcrypt(meta_key, meta_iv, bytes(out[metah_off : sceh["header_len"]])))
    metah, sections, keys_off = parse_metadata(meta_tail)
    keys_len = metah["key_count"] * 0x10
    keys = bytearray(meta_tail[keys_off : keys_off + keys_len])

    phdrs = elf64_program_headers(patched_elf)
    changed_sections = []
    for idx, sec in enumerate(sections):
        size = sec["data_size"]
        if size == 0:
            continue
        data_off = sec["data_offset"]
        plain = bytes(out[data_off : data_off + size])
        if sec["encrypted"] == METADATA_SECTION_ENCRYPTED:
            key = bytes(keys[sec["key_index"] * 0x10 : sec["key_index"] * 0x10 + 0x10])
            iv = bytes(keys[sec["iv_index"] * 0x10 : sec["iv_index"] * 0x10 + 0x10])
            plain = aes_ctr_xcrypt(key, iv, plain)

        new_plain = plain
        if sec["type"] == METADATA_SECTION_TYPE_PHDR and sec["index"] < len(phdrs):
            ph = phdrs[sec["index"]]
            if ph["filesz"] == size:
                new_plain = patched_elf[ph["offset"] : ph["offset"] + size]

        if new_plain != plain:
            changed_sections.append(idx)
            if sec["encrypted"] == METADATA_SECTION_ENCRYPTED:
                key = bytes(keys[sec["key_index"] * 0x10 : sec["key_index"] * 0x10 + 0x10])
                iv = bytes(keys[sec["iv_index"] * 0x10 : sec["iv_index"] * 0x10 + 0x10])
                out[data_off : data_off + size] = aes_ctr_xcrypt(key, iv, new_plain)
            else:
                out[data_off : data_off + size] = new_plain
            plain = new_plain

        hmac_key_off = (sec["sha1_index"] + 2) * 0x10
        digest_off = sec["sha1_index"] * 0x10
        keys[digest_off : digest_off + 0x20] = b"\0" * 0x20
        digest = hmac.new(bytes(keys[hmac_key_off : hmac_key_off + 0x40]), plain, hashlib.sha1).digest()
        keys[digest_off : digest_off + len(digest)] = digest

    if not changed_sections:
        raise RuntimeError("no SELF payload sections changed")

    if not patch_digest_control_info(out, selfh, patched_elf):
        raise RuntimeError("could not find digest control info")

    meta_tail[keys_off : keys_off + keys_len] = keys
    out[metah_off : sceh["header_len"]] = aes_ctr_xcrypt(meta_key, meta_iv, bytes(meta_tail))
    metai_after_app = aes_cbc_encrypt(erk, riv, metai_plain)
    out[metai_off : metai_off + METADATA_INFO_SIZE] = aes_cbc_encrypt(npdrm_key, b"\0" * 16, metai_after_app)

    args.self_out.parent.mkdir(parents=True, exist_ok=True)
    args.self_out.write_bytes(out)
    print(f"changed metadata sections: {changed_sections}")
    print(f"wrote {args.self_out} ({len(out)} bytes)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
