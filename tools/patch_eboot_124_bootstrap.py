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
CONTENT_VERIFICATION_SKIP_BRANCH_VA = 0x00363154
CONTENT_PACKAGE_REGISTRATION_COUNT_COPY_VA = 0x00366BD8
CONTENT_STATUS_BUSY_THRESHOLD_VA = 0x000E65F4
CONTENT_WORKER_MANAGER_READY_LOAD_VA = 0x00366DF8
CONTENT_WORKER_C82F4_4_WAIT_BRANCH_VA = 0x00366E18
CONTENT_WORKER_C82F4_5_WAIT_BRANCH_VA = 0x00366E28
CONTENT_WORKER_STATE2_DELAY_BRANCH_VA = 0x00366ED8
CONTENT_WORKER_POST_PACKAGE_STATUS_CALL_VA = 0x00366EF4
CONTENT_PACKAGE_DISPATCHER_HANDLER_CALL_VA = 0x000E48F4
CONTENT_PACKAGE_SECONDARY_BLOCK_READ_CALL_VA = 0x000EB1A0
CONTENT_PACKAGE_BLOCK_CHECK_CALL_VA = 0x000EB1B4
CONTENT_PACKAGE_RESOURCE_OPEN_CALL_VA = 0x000EB2C4
CONTENT_PACKAGE_PAYLOAD_PATH_BRANCH_VA = 0x000EB630
CONTENT_PACKAGE_PAYLOAD_READ_CALL_VA = 0x000EB6B0
CONTENT_PACKAGE_PAYLOAD_VERIFY_CALL_VA = 0x000EB6D8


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
    if args.patch_content_verification_skip:
        results.append(apply_exact(
            data,
            name="content verification bootflow diagnostic branch",
            va=CONTENT_VERIFICATION_SKIP_BRANCH_VA,
            old=bytes.fromhex("41820010"),
            new=bytes.fromhex("48000010"),
            summary=(
                "diagnostic branch hook at the 1.24 post-content gate; RPCS3 "
                "runtime verification showed this does not remove the visible "
                "content-verification wait"
            ),
        ))
    if args.patch_content_package_registration_limit is not None:
        limit = args.patch_content_package_registration_limit
        if limit < 0 or limit > 0x7FFF:
            raise ValueError("--patch-content-package-registration-limit must be 0..0x7fff")
        results.append(apply_exact(
            data,
            name="content package registration loop limit",
            va=CONTENT_PACKAGE_REGISTRATION_COUNT_COPY_VA,
            old=bytes.fromhex("607d0000"),
            new=bytes.fromhex(f"3ba0{limit:04x}"),
            summary=(
                "cap the package-registration state-0 enqueue loop to the "
                f"first {limit:#x} manifest packages while preserving handler "
                "side effects for those packages"
            ),
        ))
    if args.patch_content_verification_busy_threshold is not None:
        threshold = args.patch_content_verification_busy_threshold
        if threshold < 0 or threshold > 0x7FFF:
            raise ValueError("--patch-content-verification-busy-threshold must be 0..0x7fff")
        results.append(apply_exact(
            data,
            name="content verification busy threshold",
            va=CONTENT_STATUS_BUSY_THRESHOLD_VA,
            old=bytes.fromhex("2c04000040820010"),
            new=bytes.fromhex(f"2c04{threshold:04x}41810010"),
            summary=(
                "make the shared content-status helper report busy only "
                f"while its busy counter is greater than {threshold:#x}"
            ),
        ))
    if args.patch_content_worker_manager_ready:
        results.append(apply_exact(
            data,
            name="content worker manager ready gate",
            va=CONTENT_WORKER_MANAGER_READY_LOAD_VA,
            old=bytes.fromhex("80830094"),
            new=bytes.fromhex("38800001"),
            summary=(
                "force the package-registration state-1 manager/status gate "
                "ready after the content-status helper releases the busy path"
            ),
        ))
    if args.patch_content_worker_c82f4_join_skip:
        results.append(apply_exact(
            data,
            name="content worker c82f4(4) wait branch skip",
            va=CONTENT_WORKER_C82F4_4_WAIT_BRANCH_VA,
            old=bytes.fromhex("4182008c"),
            new=bytes.fromhex("60000000"),
            summary=(
                "still call c82f4(4), but do not branch to the state-5 wait/done "
                "path when it reports not-ready"
            ),
        ))
        results.append(apply_exact(
            data,
            name="content worker c82f4(5) wait branch skip",
            va=CONTENT_WORKER_C82F4_5_WAIT_BRANCH_VA,
            old=bytes.fromhex("4082007c"),
            new=bytes.fromhex("60000000"),
            summary=(
                "still call c82f4(5), but do not branch to the state-5 wait/done "
                "path when it reports not-ready"
            ),
        ))
    if args.patch_content_worker_state2_delay_skip:
        results.append(apply_exact(
            data,
            name="content worker state-2 delay skip",
            va=CONTENT_WORKER_STATE2_DELAY_BRANCH_VA,
            old=bytes.fromhex("418001b0"),
            new=bytes.fromhex("60000000"),
            summary=(
                "after package registration joins, skip the fixed state-2 "
                "five-second delay before the post-package status poll"
            ),
        ))
    if args.patch_content_worker_post_package_status_success:
        results.append(apply_exact(
            data,
            name="content worker post-package status success",
            va=CONTENT_WORKER_POST_PACKAGE_STATUS_CALL_VA,
            old=bytes.fromhex("4bd7f92d"),
            new=bytes.fromhex("38600001"),
            summary=(
                "after package registration reaches state 3, bypass the "
                "secondary content/download status poll by returning success"
            ),
        ))
    if args.patch_content_package_dispatcher_noop:
        results.append(apply_exact(
            data,
            name="content package dispatcher handler no-op",
            va=CONTENT_PACKAGE_DISPATCHER_HANDLER_CALL_VA,
            old=bytes.fromhex("48006679"),
            new=bytes.fromhex("38600001"),
            summary=(
                "skip the type-0x0f package handler body while reporting "
                "success to the dispatcher; expected to be unsafe because it "
                "also skips package registry/resource side effects"
            ),
        ))
    if args.patch_content_package_secondary_block_read_skip:
        results.append(apply_exact(
            data,
            name="content package secondary block read skip",
            va=CONTENT_PACKAGE_SECONDARY_BLOCK_READ_CALL_VA,
            old=bytes.fromhex("4bfe0f2d"),
            new=bytes.fromhex("38600001"),
            summary=(
                "skip reading the 0x100-byte secondary per-package block; "
                "intended to be paired with the secondary block-check skip"
            ),
        ))
    if args.patch_content_package_block_check_skip:
        results.append(apply_exact(
            data,
            name="content package secondary block check skip",
            va=CONTENT_PACKAGE_BLOCK_CHECK_CALL_VA,
            old=bytes.fromhex("480020e5"),
            new=bytes.fromhex("38600001"),
            summary=(
                "preserve package header parsing but treat the secondary "
                "per-package block check helper as successful"
            ),
        ))
    if args.patch_content_package_resource_open_skip:
        results.append(apply_exact(
            data,
            name="content package resource open skip",
            va=CONTENT_PACKAGE_RESOURCE_OPEN_CALL_VA,
            old=bytes.fromhex("4bfd22f1"),
            new=bytes.fromhex("38600000"),
            summary=(
                "preserve header parsing but skip opening the resource handle "
                "stored in package registry field +0x17c"
            ),
        ))
    if args.patch_content_package_payload_path_skip:
        results.append(apply_exact(
            data,
            name="content package payload path skip",
            va=CONTENT_PACKAGE_PAYLOAD_PATH_BRANCH_VA,
            old=bytes.fromhex("41820110"),
            new=bytes.fromhex("48000110"),
            summary=(
                "skip the late per-package payload read/verify block at its "
                "control-flow gate instead of faking a successful read"
            ),
        ))
    if args.patch_content_package_payload_read_skip:
        results.append(apply_exact(
            data,
            name="content package payload read skip",
            va=CONTENT_PACKAGE_PAYLOAD_READ_CALL_VA,
            old=bytes.fromhex("4bfe0a1d"),
            new=bytes.fromhex("38600001"),
            summary=(
                "preserve package registry work but treat the late per-package "
                "payload read before verification as successful"
            ),
        ))
    if args.patch_content_package_payload_verify_skip:
        results.append(apply_exact(
            data,
            name="content package payload verification helper skip",
            va=CONTENT_PACKAGE_PAYLOAD_VERIFY_CALL_VA,
            old=bytes.fromhex("48001d81"),
            new=bytes.fromhex("38600001"),
            summary=(
                "preserve 1.24 package registration/header parsing but treat the "
                "late per-package payload verification helper as successful"
            ),
        ))
    if args.patch_signon_port:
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
    parser.add_argument(
        "--patch-content-verification-skip",
        action="store_true",
        help="apply the failed/diagnostic 1.24 content-verification branch hook",
    )
    parser.add_argument(
        "--patch-content-package-registration-limit",
        type=lambda value: int(value, 0),
        help=(
            "experimental: cap the package-registration state-0 enqueue loop "
            "to the first N manifest packages"
        ),
    )
    parser.add_argument(
        "--patch-content-verification-busy-threshold",
        type=lambda value: int(value, 0),
        help="experimental: report content busy only while the busy counter is greater than this value",
    )
    parser.add_argument(
        "--patch-content-worker-manager-ready",
        action="store_true",
        help=(
            "experimental: after the content-status helper leaves busy state, "
            "force the package-registration worker's manager/status gate ready"
        ),
    )
    parser.add_argument(
        "--patch-content-worker-c82f4-join-skip",
        action="store_true",
        help=(
            "experimental: keep the package-registration worker's c82f4(4/5) "
            "calls but skip their wait/done branches"
        ),
    )
    parser.add_argument(
        "--patch-content-worker-post-package-status-success",
        action="store_true",
        help=(
            "experimental: after package registration enters state 3, force the "
            "secondary content/download status poll to success"
        ),
    )
    parser.add_argument(
        "--patch-content-worker-state2-delay-skip",
        action="store_true",
        help=(
            "experimental: skip the package-registration worker's fixed "
            "state-2 five-second delay after package join"
        ),
    )
    parser.add_argument(
        "--patch-content-package-secondary-block-read-skip",
        action="store_true",
        help=(
            "experimental: skip reading the 0x100-byte secondary per-package "
            "block before the secondary block/check helper"
        ),
    )
    parser.add_argument(
        "--patch-content-package-dispatcher-noop",
        action="store_true",
        help=(
            "experimental: skip the type-0x0f package handler body while "
            "reporting success to the dispatcher"
        ),
    )
    parser.add_argument(
        "--patch-content-package-block-check-skip",
        action="store_true",
        help=(
            "experimental: skip the secondary per-package block/check helper "
            "after header parsing"
        ),
    )
    parser.add_argument(
        "--patch-content-package-resource-open-skip",
        action="store_true",
        help=(
            "experimental: skip opening the per-package resource handle after "
            "header validation"
        ),
    )
    parser.add_argument(
        "--patch-content-package-payload-path-skip",
        action="store_true",
        help=(
            "experimental: bypass the late per-package payload read/verify "
            "block at the branch gate"
        ),
    )
    parser.add_argument(
        "--patch-content-package-payload-read-skip",
        action="store_true",
        help=(
            "experimental: skip the late per-package payload read before the "
            "payload verification helper"
        ),
    )
    parser.add_argument(
        "--patch-content-package-payload-verify-skip",
        action="store_true",
        help=(
            "experimental: skip the late per-package payload verification helper "
            "while keeping package registration side effects"
        ),
    )
    parser.add_argument(
        "--no-patch-signon-port",
        dest="patch_signon_port",
        action="store_false",
        help="do not rewrite the SignOn HTTPS URL/path formats",
    )
    parser.set_defaults(
        patch_content_manifest_signature=True,
        patch_content_manifest_defaults=True,
        patch_netctl_connected=True,
        patch_signon_port=True,
    )
    parser.add_argument("--dry-run", action="store_true")
    return patch_elf(parser.parse_args())


if __name__ == "__main__":
    raise SystemExit(main())
