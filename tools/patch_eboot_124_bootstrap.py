#!/usr/bin/env python3
"""Patch Destiny PS3 1.24 EBOOT ELF for the local /m bootstrap path."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import shutil


FIRST_LOAD_VADDR = 0x10000

CONTENT_MANIFEST_SIGNATURE_FLAG_VA = 0x018DCA64
CONTENT_MANIFEST_URL_DEFAULT_VA = 0x012FDF60
CONTENT_MANIFEST_URL_DEFAULT_SIZE = 0x100
CONTENT_MANIFEST_TOKEN_DEFAULT_VA = 0x012FE061
CONTENT_MANIFEST_TOKEN_DEFAULT_SIZE = 0x25
SIGNON_URL_FORMAT_VA = 0x012E6328
SIGNON_URL_FORMAT_SIZE = 0x18
SIGNON_PATH_FORMAT_VA = 0x012E6340
SIGNON_PATH_FORMAT_SIZE = 0x20
NETCTL_CONNECTED_STATE_VA = 0x009C6290


@dataclass
class PatchResult:
    name: str
    va: int
    file_offset: int
    old: bytes
    new: bytes
    summary: str
    status: str


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def va_to_file_offset(va: int) -> int:
    if va < FIRST_LOAD_VADDR:
        raise ValueError(f"VA {va:#x} is below first load VA {FIRST_LOAD_VADDR:#x}")
    return va - FIRST_LOAD_VADDR


def padded_ascii(value: str, size: int) -> bytes:
    data = value.encode("ascii") + b"\x00"
    if len(data) > size:
        raise ValueError(f"{value!r} is {len(data)} bytes including NUL; max is {size}")
    return data + (b"\x00" * (size - len(data)))


def apply_exact(
    data: bytearray,
    *,
    name: str,
    va: int,
    old: bytes,
    new: bytes,
    summary: str,
) -> PatchResult:
    offset = va_to_file_offset(va)
    current = bytes(data[offset : offset + len(old)])
    if current == new:
        status = "already"
    elif current == old:
        data[offset : offset + len(new)] = new
        status = "applied"
    else:
        raise RuntimeError(
            f"{name}: unexpected bytes at VA {va:#x} offset {offset:#x}: "
            f"got {current.hex()}, expected {old.hex()} or {new.hex()}"
        )
    return PatchResult(name, va, offset, current, new, summary, status)


def apply_slot(
    data: bytearray,
    *,
    name: str,
    va: int,
    size: int,
    new: bytes,
    allowed_prefix: bytes,
    summary: str,
) -> PatchResult:
    offset = va_to_file_offset(va)
    current = bytes(data[offset : offset + size])
    if current == new:
        status = "already"
    elif current == b"\x00" * size or current.startswith(allowed_prefix):
        data[offset : offset + size] = new
        status = "applied"
    else:
        raise RuntimeError(
            f"{name}: unexpected slot bytes at VA {va:#x} offset {offset:#x}: "
            f"head={current[:32].hex()}"
        )
    return PatchResult(name, va, offset, current, new, summary, status)


def result_doc(result: PatchResult) -> dict[str, object]:
    return {
        "name": result.name,
        "va": f"{result.va:#x}",
        "file_offset": f"{result.file_offset:#x}",
        "old": result.old.hex(),
        "new": result.new.hex(),
        "summary": result.summary,
        "status": result.status,
    }


def patch_elf(args: argparse.Namespace) -> int:
    source = args.source.expanduser()
    output = args.output.expanduser()
    if not source.exists():
        raise FileNotFoundError(source)

    data = bytearray(source.read_bytes())
    original_hash = sha256(data)
    manifest_url = f"https://www1.signon.deadorbit.net:{args.local_https_port}/m"

    results = []

    if args.patch_content_manifest_signature:
        results.append(apply_exact(
            data,
            name="content manifest signature flag",
            va=CONTENT_MANIFEST_SIGNATURE_FLAG_VA,
            old=b"\x01",
            new=b"\x00",
            summary="accept raw local content manifest schema without signed retail envelope in Destiny 1.24",
        ))
    if args.patch_content_manifest_defaults:
        results.append(apply_slot(
            data,
            name="content manifest URL default",
            va=CONTENT_MANIFEST_URL_DEFAULT_VA,
            size=CONTENT_MANIFEST_URL_DEFAULT_SIZE,
            new=padded_ascii(manifest_url, CONTENT_MANIFEST_URL_DEFAULT_SIZE),
            allowed_prefix=b"https://www1.signon.deadorbit.net",
            summary="seed the 1.24 engine-config default content manifest URL",
        ))
        results.append(apply_slot(
            data,
            name="content manifest token default",
            va=CONTENT_MANIFEST_TOKEN_DEFAULT_VA,
            size=CONTENT_MANIFEST_TOKEN_DEFAULT_SIZE,
            new=padded_ascii("d1-local-config", CONTENT_MANIFEST_TOKEN_DEFAULT_SIZE),
            allowed_prefix=b"d1-local-config",
            summary="seed the 1.24 engine-config default content manifest token",
        ))
    if args.patch_netctl_connected:
        results.append(apply_exact(
            data,
            name="netctl connected state",
            va=NETCTL_CONNECTED_STATE_VA,
            old=bytes.fromhex("80810070"),
            new=bytes.fromhex("38800003"),
            summary="force netctl link/state value to connected for Destiny 1.24",
        ))
    results.extend([
        apply_exact(
            data,
            name="SignOn HTTPS URL format port",
            va=SIGNON_URL_FORMAT_VA,
            old=padded_ascii("https://www%d.%s/%s", SIGNON_URL_FORMAT_SIZE),
            new=padded_ascii(f"https://www%d.%s:{args.local_https_port}%s", SIGNON_URL_FORMAT_SIZE),
            summary="route 1.24 SignOn HTTPS traffic to the local unprivileged port",
        ),
        apply_exact(
            data,
            name="SignOn HTTPS path format leading slash",
            va=SIGNON_PATH_FORMAT_VA,
            old=padded_ascii("SignOn?platform=%s&build=%s", SIGNON_PATH_FORMAT_SIZE),
            new=padded_ascii("/SignOn?platform=%s&build=%s", SIGNON_PATH_FORMAT_SIZE),
            summary="keep SignOn request path absolute after moving '/' out of the URL format",
        ),
    ])

    if args.dry_run:
        print(json.dumps([result_doc(result) for result in results], indent=2))
        return 0

    output.parent.mkdir(parents=True, exist_ok=True)
    if source.resolve() != output.resolve():
        shutil.copy2(source, output)
    output.write_bytes(data)
    final_hash = sha256(data)

    manifest = {
        "generated_at": datetime.now(timezone.utc).isoformat(),
        "purpose": "destiny-1.24-local-bootstrap",
        "source": str(source),
        "output": str(output),
        "source_sha256": original_hash,
        "output_sha256": final_hash,
        "patches": [result_doc(result) for result in results],
    }
    manifest_path = Path(str(output) + ".patches.json")
    manifest_path.write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")

    print(f"wrote patched ELF: {output}")
    print(f"wrote patch manifest: {manifest_path}")
    print(f"output sha256: {final_hash}")
    return 0


def main() -> int:
    default_source = Path(".d1/ps3-capture/EBOOT.1.24.ca.elf")
    default_output = Path(".d1/ps3-capture/EBOOT.1.24.localbootstrap8443.elf")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=default_source)
    parser.add_argument("--output", type=Path, default=default_output)
    parser.add_argument("--local-https-port", type=int, default=8443)
    parser.add_argument(
        "--no-patch-content-manifest-signature",
        dest="patch_content_manifest_signature",
        action="store_false",
        help="leave the signed retail content-manifest envelope requirement intact",
    )
    parser.add_argument(
        "--no-patch-content-manifest-defaults",
        dest="patch_content_manifest_defaults",
        action="store_false",
        help="do not seed the engine-config default manifest URL/token",
    )
    parser.add_argument(
        "--no-patch-netctl-connected",
        dest="patch_netctl_connected",
        action="store_false",
        help="do not force the netctl connected-state value",
    )
    parser.set_defaults(
        patch_content_manifest_signature=True,
        patch_content_manifest_defaults=True,
        patch_netctl_connected=True,
    )
    parser.add_argument("--dry-run", action="store_true")
    return patch_elf(parser.parse_args())


if __name__ == "__main__":
    raise SystemExit(main())
