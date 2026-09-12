#!/usr/bin/env python3
"""Minimal Destiny PS3 EBOOT ELF patcher for capture runs.

This intentionally avoids the RPCS3/local-private-server patch profile in
tools/patch_eboot.py. It changes HTTPS trust and optionally logs locally
negotiated P2P keys to disk, preserving normal network behavior.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from datetime import datetime, timezone
import hashlib
import json
import pathlib
import shutil
import textwrap

from ps3_p2p_keylog import DEFAULT_LOG_PATH


FIRST_LOAD_VADDR = 0x10000

TLS_CERT_VERIFY_CALLBACK_VAS = (0x00A3C93C, 0x00B2B640)
TLS_CERT_VERIFY_BODY_MARKER = bytes.fromhex("54600528")
TLS_CERT_VERIFY_REQUIRED_MARKERS = (
    bytes.fromhex("57ff98fe57ff683e"),
    bytes.fromhex("39000218"),
    bytes.fromhex("3900021c"),
    bytes.fromhex("3900022e"),
    bytes.fromhex("39000232"),
)
TLS_CERT_VERIFY_CALLBACK_NEW = bytes.fromhex("386000004e800020")

TLS_CA_BUNDLE_VAS = (0x011B7218, 0x012D3740)
TLS_CA_BUNDLE_MAX_LEN = 2390
PEM_BEGIN = b"-----BEGIN CERTIFICATE-----"


@dataclass
class PatchResult:
    name: str
    va: int
    file_offset: int
    summary: str
    status: str
    old_sha256: str | None = None
    new_sha256: str | None = None


def va_to_file_offset(va: int) -> int:
    if va < FIRST_LOAD_VADDR:
        raise ValueError(f"VA {va:#x} is below first load VA {FIRST_LOAD_VADDR:#x}")
    return va - FIRST_LOAD_VADDR


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def normalize_pem(raw: bytes) -> bytes:
    """Return a CRLF-terminated certificate PEM suitable for the embedded slot."""
    raw = raw.strip()
    if not raw.startswith(PEM_BEGIN):
        try:
            from cryptography import x509
            from cryptography.hazmat.primitives import serialization
        except Exception as exc:  # pragma: no cover - depends on environment
            raise RuntimeError(
                "certificate is not PEM, and cryptography is unavailable for DER conversion"
            ) from exc
        cert = x509.load_der_x509_certificate(raw)
        raw = cert.public_bytes(serialization.Encoding.PEM).strip()

    text = raw.replace(b"\r\n", b"\n").replace(b"\r", b"\n")
    lines = [line.rstrip() for line in text.split(b"\n") if line.strip()]
    return b"\r\n".join(lines) + b"\r\n"


def apply_bytes_patch(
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
    return PatchResult(
        name=name,
        va=va,
        file_offset=offset,
        summary=summary,
        status=status,
        old_sha256=sha256(old),
        new_sha256=sha256(new),
    )


def offset_to_va(offset: int) -> int:
    return offset + FIRST_LOAD_VADDR


def locate_ca_bundle(data: bytearray) -> tuple[int, int]:
    for va in TLS_CA_BUNDLE_VAS:
        offset = va_to_file_offset(va)
        if bytes(data[offset : offset + len(PEM_BEGIN)]) == PEM_BEGIN:
            return va, offset

    candidates: list[int] = []
    cursor = 0
    while True:
        offset = data.find(PEM_BEGIN, cursor)
        if offset < 0:
            break
        terminator = data.find(b"\x00", offset, offset + TLS_CA_BUNDLE_MAX_LEN + 1)
        if terminator == offset + TLS_CA_BUNDLE_MAX_LEN:
            candidates.append(offset)
        cursor = offset + 1

    if len(candidates) != 1:
        raise RuntimeError(
            f"could not uniquely locate embedded CA bundle; found {len(candidates)} candidate(s)"
        )
    return offset_to_va(candidates[0]), candidates[0]


def locate_cert_verify_callback(data: bytearray) -> tuple[int, int]:
    for va in TLS_CERT_VERIFY_CALLBACK_VAS:
        offset = va_to_file_offset(va)
        current = bytes(data[offset : offset + len(TLS_CERT_VERIFY_CALLBACK_NEW)])
        if current == TLS_CERT_VERIFY_CALLBACK_NEW:
            return va, offset
        if current[4:8] == bytes.fromhex("7c0802a6") and current[:3] == bytes.fromhex("f821ff"):
            return va, offset

    candidates: list[int] = []
    cursor = 0
    while True:
        marker_offset = data.find(TLS_CERT_VERIFY_BODY_MARKER, cursor)
        if marker_offset < 0:
            break
        start = marker_offset - 0x10
        window = bytes(data[start : start + 0x220]) if start >= 0 else b""
        current = bytes(data[start : start + len(TLS_CERT_VERIFY_CALLBACK_NEW)])
        has_prologue = (
            current == TLS_CERT_VERIFY_CALLBACK_NEW
            or (current[4:8] == bytes.fromhex("7c0802a6") and current[:3] == bytes.fromhex("f821ff"))
        )
        if has_prologue and all(marker in window for marker in TLS_CERT_VERIFY_REQUIRED_MARKERS):
            candidates.append(start)
        cursor = marker_offset + 1

    if len(candidates) != 1:
        raise RuntimeError(
            "could not uniquely locate TLS certificate verification callback; "
            f"found {len(candidates)} candidate(s)"
        )
    return offset_to_va(candidates[0]), candidates[0]


def replace_ca_bundle(data: bytearray, ca_cert: pathlib.Path) -> PatchResult:
    cert_bytes = normalize_pem(ca_cert.read_bytes())
    if len(cert_bytes) + 1 > TLS_CA_BUNDLE_MAX_LEN:
        raise RuntimeError(
            f"{ca_cert} is {len(cert_bytes)} bytes; embedded CA slot only has "
            f"{TLS_CA_BUNDLE_MAX_LEN - 1} usable bytes"
        )

    va, offset = locate_ca_bundle(data)
    current = bytes(data[offset : offset + TLS_CA_BUNDLE_MAX_LEN])
    replacement = cert_bytes + b"\x00"
    replacement += b"\x00" * (TLS_CA_BUNDLE_MAX_LEN - len(replacement))

    if current == replacement:
        status = "already"
    else:
        header = current[: len(PEM_BEGIN)]
        if header != PEM_BEGIN:
            raise RuntimeError(
                f"unexpected embedded CA bundle bytes at VA {va:#x}: "
                f"{header.hex()}"
            )
        data[offset : offset + TLS_CA_BUNDLE_MAX_LEN] = replacement
        status = "applied"

    return PatchResult(
        name="TLS CA bundle",
        va=va,
        file_offset=offset,
        summary=f"replace embedded HTTPS trust root with {ca_cert}",
        status=status,
        old_sha256=sha256(current),
        new_sha256=sha256(replacement),
    )


def disable_cert_verification(data: bytearray) -> PatchResult:
    va, offset = locate_cert_verify_callback(data)
    old = bytes(data[offset : offset + len(TLS_CERT_VERIFY_CALLBACK_NEW)])
    if old == TLS_CERT_VERIFY_CALLBACK_NEW:
        status = "already"
    else:
        data[offset : offset + len(TLS_CERT_VERIFY_CALLBACK_NEW)] = TLS_CERT_VERIFY_CALLBACK_NEW
        status = "applied"

    return PatchResult(
        name="TLS certificate verification callback",
        va=va,
        file_offset=offset,
        summary="return success from Destiny's HTTPS certificate verification callback",
        status=status,
        old_sha256=sha256(old),
        new_sha256=sha256(TLS_CERT_VERIFY_CALLBACK_NEW),
    )


def result_doc(result: PatchResult) -> dict[str, object]:
    return {
        "name": result.name,
        "va": f"{result.va:#x}",
        "file_offset": f"{result.file_offset:#x}",
        "summary": result.summary,
        "status": result.status,
        "old_sha256": result.old_sha256,
        "new_sha256": result.new_sha256,
    }


def patch_elf(args: argparse.Namespace) -> int:
    source = args.source.expanduser()
    output = args.output.expanduser()
    if not source.exists():
        raise FileNotFoundError(source)
    if not args.ca_cert and not args.disable_validation and not args.p2p_keylog:
        raise SystemExit("choose --ca-cert, --disable-validation, or --p2p-keylog")

    data = bytearray(source.read_bytes())
    original_hash = sha256(data)
    results: list[PatchResult] = []

    if args.p2p_keylog:
        from ps3_p2p_keylog import patches
        for name, va, old, new in patches(bytes(data), args.p2p_keylog_path):
            results.append(apply_bytes_patch(data, name=name, va=va, old=old, new=new,
                summary=f"log successful local bdDTLS session derivation to {args.p2p_keylog_path}"))

    if args.ca_cert:
        results.append(replace_ca_bundle(data, args.ca_cert.expanduser()))

    if args.disable_validation:
        results.append(disable_cert_verification(data))

    changed = any(result.status == "applied" for result in results)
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
        "purpose": "ps3-capture-tls-and-p2p-keylog" if args.p2p_keylog else "ps3-capture-tls-only",
        "source": str(source),
        "output": str(output),
        "source_sha256": original_hash,
        "output_sha256": final_hash,
        "patches": [result_doc(result) for result in results],
    }
    manifest_path = args.manifest.expanduser() if args.manifest else pathlib.Path(str(output) + ".patches.json")
    manifest_path.write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")

    if changed:
        print(f"wrote patched ELF: {output}")
    else:
        print(f"{output} already contained the requested capture patch(es)")
    print(f"wrote patch manifest: {manifest_path}")
    print(f"output sha256: {final_hash}")
    return 0


def main() -> int:
    default_source = pathlib.Path(
        "~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.elf"
    ).expanduser()
    parser = argparse.ArgumentParser(
        description=__doc__,
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog=textwrap.dedent(
            """\
            Examples:
              tools/ps3_capture_patch_elf.py --ca-cert .d1/ps3-capture/ca.pem \\
                --source "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.elf" \\
                --output .d1/ps3-capture/EBOOT.ps3capture.elf

              tools/ps3_capture_patch_elf.py --disable-validation \\
                --source EBOOT.elf --output EBOOT.ps3capture.elf
            """
        ),
    )
    parser.add_argument("--source", type=pathlib.Path, default=default_source)
    parser.add_argument("--output", type=pathlib.Path, required=True)
    parser.add_argument("--ca-cert", type=pathlib.Path, help="PEM or DER CA cert to embed in Destiny's trust slot")
    parser.add_argument(
        "--disable-validation",
        action="store_true",
        help="patch the TLS verification callback to accept any certificate",
    )
    parser.add_argument("--manifest", type=pathlib.Path, help="optional JSON manifest path")
    parser.add_argument("--p2p-keylog", action="store_true",
                        help="log locally negotiated bdDTLS session keys on disk (verified 1.24 ELF only)")
    parser.add_argument("--p2p-keylog-path", default=DEFAULT_LOG_PATH,
                        help="PS3 append-only log file path; parent must exist")
    parser.add_argument("--dry-run", action="store_true")
    return patch_elf(parser.parse_args())


if __name__ == "__main__":
    raise SystemExit(main())
