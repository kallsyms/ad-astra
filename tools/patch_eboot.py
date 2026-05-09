#!/usr/bin/env python3
"""Create a patched Destiny EBOOT ELF for local private-server testing."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import pathlib
import shutil
import sys


DESTINY_GAME_ID = "NPUB31202"
DEFAULT_PATCHED_NAME = "EBOOT.d1patch.elf"

FIRST_LOAD_VADDR = 0x10000
DEMONWARE_BIND_PORT_VA = 0x00A44748
DEMONWARE_BIND_PORT_OLD = bytes.fromhex("7c7d1b78")  # or r29,r3,r3
VOICE_BIND_PORT_INIT_VA = 0x00116F1C
VOICE_BIND_PORT_INIT_OLD = bytes.fromhex("388003e9")  # li r4,1001
TLS_CERT_VERIFY_CALLBACK_VA = 0x00A3C93C
TLS_CERT_VERIFY_CALLBACK_OLD = bytes.fromhex("f821ff617c0802a6")  # stdu r1,-0xa0(r1); mflr r0
TLS_CERT_VERIFY_CALLBACK_NEW = bytes.fromhex("386000004e800020")  # li r3,0; blr
TLS_CA_BUNDLE_VA = 0x011B7218
TLS_CA_BUNDLE_MAX_LEN = 2390
DEMONWARE_PS3_AUTH_INFO_VALIDATOR_VA = 0x00A26294
DEMONWARE_PS3_AUTH_INFO_VALIDATOR_OLD = bytes.fromhex("f821fec17c0802a6")  # stdu r1,-0x13f(r1); mflr r0
DEMONWARE_PS3_AUTH_INFO_VALIDATOR_NEW = bytes.fromhex("386000014e800020")  # li r3,1; blr
DEMONWARE_AUTH_SUCCESS_SHORTCUT_VA = 0x00A24CC8
DEMONWARE_AUTH_SUCCESS_SHORTCUT_OLD = bytes.fromhex("3ae100983a410078")  # addi r23,r1,0x98; addi r18,r1,0x78
DEMONWARE_AUTH_SUCCESS_SHORTCUT_NEW = bytes.fromhex("386002bc4bffffa4")  # li r3,700; b epilogue
DEMONWARE_210_DERIVE_FAILURE_CLOSE_VA = 0x00A3B2B0
DEMONWARE_210_DERIVE_FAILURE_CLOSE_OLD = bytes.fromhex("4bffd5ad")  # bl close after derive failure log
DEMONWARE_210_CLIENT_AUTH_FAILURE_CLOSE_VA = 0x00A3BB4C
DEMONWARE_210_CLIENT_AUTH_FAILURE_CLOSE_OLD = bytes.fromhex("4bffcd11")  # bl close after client_auth frame log
CONTENT_MANIFEST_SIGNATURE_FLAG_VA = 0x0179D5F4
CONTENT_MANIFEST_SIGNATURE_FLAG_OLD = b"\x01"
CONTENT_MANIFEST_SIGNATURE_FLAG_NEW = b"\x00"
DIRTY_DISC_CHECK_VA = 0x00B44F24
DIRTY_DISC_CHECK_OLD = bytes.fromhex("7c0802a648140ea5")  # mflr r0; bl content install/status helper
DIRTY_DISC_CHECK_NEW = bytes.fromhex("386000004e800020")  # li r3,0; blr
CONTENT_READY_CHECK_VA = 0x00B734FC
CONTENT_READY_CHECK_OLD = bytes.fromhex("7c0802a6481128cd")  # mflr r0; bl prologue helper
CONTENT_READY_CHECK_NEW = bytes.fromhex("386000014e800020")  # li r3,1; blr
DISC_READ_DIALOG_HELPER_VA = 0x007D1A5C
DISC_READ_DIALOG_HELPER_OLD = bytes.fromhex("7c0802a6484b4369")  # mflr r0; bl prologue helper
DISC_READ_DIALOG_HELPER_NEW = bytes.fromhex("386000004e800020")  # li r3,0; blr
CONTENT_PACKAGE_RANGE_GATE_VA = 0x000E5C6C
CONTENT_PACKAGE_RANGE_GATE_OLD = bytes.fromhex("3b20ffaa48000330")  # li r25,-0x56; b failure cleanup
CONTENT_PACKAGE_RANGE_GATE_NEW = bytes.fromhex("6000000060000000")  # nop; nop
CONTENT_LOAD_ERROR_STORE_VA = 0x000DFE74
CONTENT_LOAD_ERROR_STORE_OLD = bytes.fromhex("3c8001829064e9d8")  # lis r4,0x182; stw r3,status
CONTENT_LOAD_ERROR_STORE_NEW = bytes.fromhex("6000000060000000")  # nop; nop
CONTENT_UNLOAD_ERROR_STORE_VA = 0x000DFEB8
CONTENT_UNLOAD_ERROR_STORE_OLD = bytes.fromhex("3c8001829064e9d8")  # lis r4,0x182; stw r3,status
CONTENT_UNLOAD_ERROR_STORE_NEW = bytes.fromhex("6000000060000000")  # nop; nop
NETCTL_STATE_CHECK_VA = 0x008BCF80
NETCTL_STATE_CHECK_OLD = bytes.fromhex("80810070")  # lwz r4,0x70(r1)
NETCTL_STATE_CHECK_NEW = bytes.fromhex("38800003")  # li r4,3 (CELL_NET_CTL_STATE_IPObtained)
BAP_SLOT3_START_STATE_VA = 0x0032A918
BAP_SLOT3_START_STATE_OLD = bytes.fromhex("3860000c")  # li r3,0xc
BAP_SLOT3_START_STATE_NEW = bytes.fromhex("3860000d")  # li r3,0xd
BAP_RESOURCE_MISS_STATE_VA = 0x004B2168
BAP_RESOURCE_MISS_STATE_OLD = bytes.fromhex("38600005")  # li r3,5
BAP_RESOURCE_MISS_STATE_NEW = bytes.fromhex("38600000")  # li r3,0
BAP_RESOURCE_SCHEDULE_FAIL_STATE_VA = 0x004B2174
BAP_RESOURCE_SCHEDULE_FAIL_STATE_OLD = bytes.fromhex("38600004")  # li r3,4
BAP_RESOURCE_SCHEDULE_FAIL_STATE_NEW = bytes.fromhex("38600000")  # li r3,0
PPC_NOP = bytes.fromhex("60000000")


@dataclass(frozen=True)
class Patch:
    name: str
    va: int
    old: bytes
    new: bytes
    summary: str


def default_usrdir() -> pathlib.Path:
    return (
        pathlib.Path.home()
        / "Library/Application Support/rpcs3/dev_hdd0/game"
        / DESTINY_GAME_ID
        / "USRDIR"
    )


def encode_li(register: int, value: int) -> bytes:
    if not 0 <= value <= 0x7FFF:
        raise ValueError("the current one-instruction patch only supports ports 0..32767")
    if not 0 <= register <= 31:
        raise ValueError(f"invalid PowerPC register r{register}")
    word = 0x38000000 | (register << 21) | value  # addi rD,r0,value
    return word.to_bytes(4, "big")


def va_to_file_offset(va: int) -> int:
    return va - FIRST_LOAD_VADDR


def patch_eboot(
    source: pathlib.Path,
    output: pathlib.Path,
    demonware_port: int,
    voice_port: int,
    ca_cert: pathlib.Path | None,
    patch_tls_callback: bool,
    patch_demonware_auth: bool,
    patch_demonware_auth_result: bool,
    patch_demonware_210_no_close: bool,
    patch_content_manifest_signature: bool,
    patch_content_checks: bool,
    patch_disc_read_dialog: bool,
    patch_content_package_gate: bool,
    patch_content_load_errors: bool,
    patch_netctl_state: bool,
    patch_bap_resource_waits: bool,
    dry_run: bool,
) -> None:
    patches = [
        Patch(
            name="Demonware local UDP bind",
            va=DEMONWARE_BIND_PORT_VA,
            old=DEMONWARE_BIND_PORT_OLD,
            new=encode_li(29, demonware_port),
            summary=f"force Demonware bind to UDP {demonware_port}",
        ),
        Patch(
            name="voice-adjacent local UDP bind",
            va=VOICE_BIND_PORT_INIT_VA,
            old=VOICE_BIND_PORT_INIT_OLD,
            new=encode_li(4, voice_port),
            summary=f"initialize second local socket port as UDP {voice_port}",
        ),
    ]
    if patch_tls_callback:
        patches.append(Patch(
            name="TLS certificate verification callback",
            va=TLS_CERT_VERIFY_CALLBACK_VA,
            old=TLS_CERT_VERIFY_CALLBACK_OLD,
            new=TLS_CERT_VERIFY_CALLBACK_NEW,
            summary="accept redirected local HTTPS certificates",
        ))
    if patch_demonware_auth:
        patches.append(Patch(
            name="Demonware PS3 auth-info validator",
            va=DEMONWARE_PS3_AUTH_INFO_VALIDATOR_VA,
            old=DEMONWARE_PS3_AUTH_INFO_VALIDATOR_OLD,
            new=DEMONWARE_PS3_AUTH_INFO_VALIDATOR_NEW,
            summary="accept locally generated bdAuth PS3 ticket metadata",
        ))
    if patch_demonware_auth_result:
        patches.append(Patch(
            name="Demonware auth success result",
            va=DEMONWARE_AUTH_SUCCESS_SHORTCUT_VA,
            old=DEMONWARE_AUTH_SUCCESS_SHORTCUT_OLD,
            new=DEMONWARE_AUTH_SUCCESS_SHORTCUT_NEW,
            summary="return bdAuth success for local HTTP 200 replies",
        ))
    if patch_demonware_210_no_close:
        patches.extend([
            Patch(
                name="Demonware 210 derive-failure close",
                va=DEMONWARE_210_DERIVE_FAILURE_CLOSE_VA,
                old=DEMONWARE_210_DERIVE_FAILURE_CLOSE_OLD,
                new=PPC_NOP,
                summary="diagnostic: keep lobby TCP open after derive failure",
            ),
            Patch(
                name="Demonware 210 client_auth-failure close",
                va=DEMONWARE_210_CLIENT_AUTH_FAILURE_CLOSE_VA,
                old=DEMONWARE_210_CLIENT_AUTH_FAILURE_CLOSE_OLD,
                new=PPC_NOP,
                summary="diagnostic: keep lobby TCP open after client_auth serialization failure",
            ),
        ])
    if patch_content_manifest_signature:
        patches.append(Patch(
            name="content manifest signature flag",
            va=CONTENT_MANIFEST_SIGNATURE_FLAG_VA,
            old=CONTENT_MANIFEST_SIGNATURE_FLAG_OLD,
            new=CONTENT_MANIFEST_SIGNATURE_FLAG_NEW,
            summary="accept raw local content manifest schema without signed retail envelope",
        ))
    if patch_content_checks:
        patches.extend([
            Patch(
                name="dirty-disc/content error check",
                va=DIRTY_DISC_CHECK_VA,
                old=DIRTY_DISC_CHECK_OLD,
                new=DIRTY_DISC_CHECK_NEW,
                summary="diagnostic: report no dirty-disc/content-read error",
            ),
            Patch(
                name="content readiness check",
                va=CONTENT_READY_CHECK_VA,
                old=CONTENT_READY_CHECK_OLD,
                new=CONTENT_READY_CHECK_NEW,
                summary="diagnostic: report package content ready",
            ),
        ])
    if patch_disc_read_dialog:
        patches.append(Patch(
            name="disc-read dialog helper",
            va=DISC_READ_DIALOG_HELPER_VA,
            old=DISC_READ_DIALOG_HELPER_OLD,
            new=DISC_READ_DIALOG_HELPER_NEW,
            summary="diagnostic: suppress the terminal dirty-disc message dialog",
        ))
    if patch_content_package_gate:
        patches.append(Patch(
            name="content package range gate",
            va=CONTENT_PACKAGE_RANGE_GATE_VA,
            old=CONTENT_PACKAGE_RANGE_GATE_OLD,
            new=CONTENT_PACKAGE_RANGE_GATE_NEW,
            summary="diagnostic: allow local manifest package ranges through loader flag checks",
        ))
    if patch_content_load_errors:
        patches.extend([
            Patch(
                name="content load error status store",
                va=CONTENT_LOAD_ERROR_STORE_VA,
                old=CONTENT_LOAD_ERROR_STORE_OLD,
                new=CONTENT_LOAD_ERROR_STORE_NEW,
                summary="diagnostic: keep package-load failures from replacing global content status",
            ),
            Patch(
                name="content unload error status store",
                va=CONTENT_UNLOAD_ERROR_STORE_VA,
                old=CONTENT_UNLOAD_ERROR_STORE_OLD,
                new=CONTENT_UNLOAD_ERROR_STORE_NEW,
                summary="diagnostic: keep package-unload failures from replacing global content status",
            ),
        ])
    if patch_netctl_state:
        patches.append(Patch(
            name="cellNetCtlGetState result",
            va=NETCTL_STATE_CHECK_VA,
            old=NETCTL_STATE_CHECK_OLD,
            new=NETCTL_STATE_CHECK_NEW,
            summary="diagnostic: force network state to IPObtained after libnet state query",
        ))
    if patch_bap_resource_waits:
        patches.extend([
            Patch(
                name="BAP slot-3 substate advance",
                va=BAP_SLOT3_START_STATE_VA,
                old=BAP_SLOT3_START_STATE_OLD,
                new=BAP_SLOT3_START_STATE_NEW,
                summary="diagnostic: advance BAP sign-in after starting optional async resource slot 3",
            ),
            Patch(
                name="BAP missing resource state",
                va=BAP_RESOURCE_MISS_STATE_VA,
                old=BAP_RESOURCE_MISS_STATE_OLD,
                new=BAP_RESOURCE_MISS_STATE_NEW,
                summary="diagnostic: ignore missing optional BAP async resource instead of entering failure state",
            ),
            Patch(
                name="BAP resource schedule failure state",
                va=BAP_RESOURCE_SCHEDULE_FAIL_STATE_VA,
                old=BAP_RESOURCE_SCHEDULE_FAIL_STATE_OLD,
                new=BAP_RESOURCE_SCHEDULE_FAIL_STATE_NEW,
                summary="diagnostic: ignore optional BAP async scheduling failure instead of entering failure state",
            ),
        ])
    data = bytearray(source.read_bytes())
    changed = False

    for patch in patches:
        offset = va_to_file_offset(patch.va)
        actual = bytes(data[offset : offset + len(patch.old)])
        if actual != patch.old and actual != patch.new:
            raise RuntimeError(
                f"unexpected bytes for {patch.name} at VA {patch.va:#x} "
                f"(file offset {offset:#x}): {actual.hex()}"
            )

        if actual == patch.new:
            print(f"{patch.name}: already patched ({patch.summary})")
            continue

        changed = True
        print(
            f"{patch.name}: VA {patch.va:#x} "
            f"{actual.hex()} -> {patch.new.hex()} ({patch.summary})"
        )
        data[offset : offset + len(patch.old)] = patch.new

    if ca_cert is not None:
        cert_bytes = normalize_pem(ca_cert.read_bytes())
        if not cert_bytes.startswith(b"-----BEGIN CERTIFICATE-----\r\n"):
            raise RuntimeError(f"{ca_cert} does not look like a PEM certificate")
        if len(cert_bytes) + 1 > TLS_CA_BUNDLE_MAX_LEN:
            raise RuntimeError(
                f"{ca_cert} is {len(cert_bytes)} bytes; embedded CA slot only has "
                f"{TLS_CA_BUNDLE_MAX_LEN - 1} usable bytes"
            )

        offset = va_to_file_offset(TLS_CA_BUNDLE_VA)
        actual = bytes(data[offset : offset + len("-----BEGIN CERTIFICATE-----")])
        if actual != b"-----BEGIN CERTIFICATE-----":
            raise RuntimeError(
                f"unexpected embedded CA bundle bytes at VA {TLS_CA_BUNDLE_VA:#x}: {actual.hex()}"
            )
        replacement = cert_bytes + b"\x00"
        replacement += b"\x00" * (TLS_CA_BUNDLE_MAX_LEN - len(replacement))
        data[offset : offset + TLS_CA_BUNDLE_MAX_LEN] = replacement
        changed = True
        print(
            f"TLS CA bundle: VA {TLS_CA_BUNDLE_VA:#x} "
            f"embedded trust root -> {ca_cert} ({len(cert_bytes)} bytes)"
        )

    if dry_run:
        return

    if source.resolve() != output.resolve():
        shutil.copy2(source, output)

    output.write_bytes(data)
    if changed:
        print(f"wrote patched EBOOT: {output}")
    else:
        print(f"{output} already contains all requested patches")


def normalize_pem(data: bytes) -> bytes:
    text = data.decode("ascii").strip()
    lines = [
        line.rstrip()
        for line in text.replace("\r\n", "\n").replace("\r", "\n").split("\n")
    ]
    return ("\r\n".join(lines) + "\r\n").encode("ascii")


def main() -> int:
    usrdir = default_usrdir()
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=pathlib.Path, default=usrdir / "EBOOT.elf")
    parser.add_argument("--output", type=pathlib.Path, default=usrdir / DEFAULT_PATCHED_NAME)
    parser.add_argument(
        "--demonware-port",
        "--port",
        dest="demonware_port",
        type=int,
        default=10001,
        help="replacement local UDP port for the Demonware game socket",
    )
    parser.add_argument(
        "--voice-port",
        type=int,
        default=10002,
        help="replacement local UDP port for the voice-adjacent socket pair",
    )
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument(
        "--ca-cert",
        type=pathlib.Path,
        help="optional PEM certificate to replace Destiny's embedded SignOn CA bundle",
    )
    parser.add_argument(
        "--patch-tls-callback",
        action="store_true",
        help="also stub Destiny's HTTP TLS verification callback; normally prefer --ca-cert first",
    )
    parser.add_argument(
        "--patch-demonware-auth",
        action="store_true",
        help="also stub Destiny's PS3 bdAuth ticket metadata validator for local fake tickets",
    )
    parser.add_argument(
        "--patch-demonware-auth-result",
        action="store_true",
        help="also force the bdAuth HTTP 200 response handler to return success",
    )
    parser.add_argument(
        "--patch-demonware-210-no-close",
        action="store_true",
        help="diagnostic: do not close the lobby TCP socket on 210 derive/client_auth failures",
    )
    parser.add_argument(
        "--patch-content-manifest-signature",
        action="store_true",
        help="accept raw local content manifest schema without the signed retail envelope",
    )
    parser.add_argument(
        "--patch-content-checks",
        action="store_true",
        help="diagnostic: bypass dirty-disc/content readiness checks after local manifest parsing",
    )
    parser.add_argument(
        "--patch-disc-read-dialog",
        action="store_true",
        help="diagnostic: suppress the terminal dirty-disc message dialog",
    )
    parser.add_argument(
        "--patch-content-package-gate",
        action="store_true",
        help="diagnostic: allow local manifest package ranges through loader flag checks",
    )
    parser.add_argument(
        "--patch-content-load-errors",
        action="store_true",
        help="diagnostic: keep package-load failures from replacing global content status",
    )
    parser.add_argument(
        "--patch-netctl-state",
        action="store_true",
        help="diagnostic: force cellNetCtlGetState caller to see IPObtained",
    )
    parser.add_argument(
        "--patch-bap-resource-waits",
        action="store_true",
        help="diagnostic: skip failed optional BAP async package/resource waits during sign-in",
    )
    args = parser.parse_args()

    try:
        patch_eboot(
            args.source.expanduser(),
            args.output.expanduser(),
            args.demonware_port,
            args.voice_port,
            args.ca_cert.expanduser() if args.ca_cert else None,
            args.patch_tls_callback,
            args.patch_demonware_auth,
            args.patch_demonware_auth_result,
            args.patch_demonware_210_no_close,
            args.patch_content_manifest_signature,
            args.patch_content_checks,
            args.patch_disc_read_dialog,
            args.patch_content_package_gate,
            args.patch_content_load_errors,
            args.patch_netctl_state,
            args.patch_bap_resource_waits,
            args.dry_run,
        )
    except Exception as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
