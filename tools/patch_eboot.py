#!/usr/bin/env python3
"""Create a patched Destiny EBOOT ELF for local private-server testing."""

from __future__ import annotations

import argparse
from dataclasses import dataclass, field
import pathlib
import shutil
import sys


DESTINY_GAME_ID = "NPUB31202"
DEFAULT_PATCHED_NAME = "EBOOT.d1patch.elf"

FIRST_LOAD_VADDR = 0x10000


def ppc_branch(source_va: int, target_va: int, *, link: bool = False) -> bytes:
    """Encode a relative PowerPC branch from source_va to target_va."""
    offset = target_va - source_va
    if offset % 4:
        raise ValueError(f"unaligned branch from {source_va:#x} to {target_va:#x}")
    if not -(1 << 25) <= offset < (1 << 25):
        raise ValueError(f"branch from {source_va:#x} to {target_va:#x} is out of range")
    word = 0x48000000 | (offset & 0x03FFFFFC)
    if link:
        word |= 1
    return word.to_bytes(4, "big")


def ppc_cond_branch(
    source_va: int,
    target_va: int,
    *,
    bo: int,
    bi: int,
    link: bool = False,
) -> bytes:
    """Encode a relative PowerPC conditional branch from source_va to target_va."""
    offset = target_va - source_va
    if offset % 4:
        raise ValueError(f"unaligned branch from {source_va:#x} to {target_va:#x}")
    if not -(1 << 15) <= offset < (1 << 15):
        raise ValueError(
            f"conditional branch from {source_va:#x} to {target_va:#x} is out of range"
        )
    if not 0 <= bo <= 31:
        raise ValueError(f"invalid PowerPC BO field {bo}")
    if not 0 <= bi <= 31:
        raise ValueError(f"invalid PowerPC BI field {bi}")
    word = 0x40000000 | (bo << 21) | (bi << 16) | (offset & 0xFFFC)
    if link:
        word |= 1
    return word.to_bytes(4, "big")


def ppc_beq(source_va: int, target_va: int) -> bytes:
    """Encode beq target using CR0 EQ."""
    return ppc_cond_branch(source_va, target_va, bo=12, bi=2)


def ppc_lis(register: int, value: int) -> bytes:
    """Encode lis/addis rD,r0,value."""
    if not 0 <= register <= 31:
        raise ValueError(f"invalid PowerPC register r{register}")
    return (0x3C000000 | (register << 21) | (value & 0xFFFF)).to_bytes(4, "big")


def ppc_li(register: int, value: int) -> bytes:
    """Encode li/addi rD,r0,value."""
    if not 0 <= register <= 31:
        raise ValueError(f"invalid PowerPC register r{register}")
    return (0x38000000 | (register << 21) | (value & 0xFFFF)).to_bytes(4, "big")


def ppc_addi(dest: int, source: int, value: int) -> bytes:
    """Encode addi rD,rA,value."""
    if not 0 <= dest <= 31:
        raise ValueError(f"invalid PowerPC register r{dest}")
    if not 0 <= source <= 31:
        raise ValueError(f"invalid PowerPC register r{source}")
    return (0x38000000 | (dest << 21) | (source << 16) | (value & 0xFFFF)).to_bytes(
        4, "big"
    )


def ppc_ori(dest: int, source: int, value: int = 0) -> bytes:
    """Encode ori rA,rS,value."""
    if not 0 <= dest <= 31:
        raise ValueError(f"invalid PowerPC register r{dest}")
    if not 0 <= source <= 31:
        raise ValueError(f"invalid PowerPC register r{source}")
    return (0x60000000 | (source << 21) | (dest << 16) | (value & 0xFFFF)).to_bytes(4, "big")


def ppc_oris(dest: int, source: int, value: int = 0) -> bytes:
    """Encode oris rA,rS,value."""
    if not 0 <= dest <= 31:
        raise ValueError(f"invalid PowerPC register r{dest}")
    if not 0 <= source <= 31:
        raise ValueError(f"invalid PowerPC register r{source}")
    return (0x64000000 | (source << 21) | (dest << 16) | (value & 0xFFFF)).to_bytes(4, "big")


def ppc_load_u32(register: int, value: int) -> bytes:
    """Load a 32-bit absolute value with lis/ori."""
    return ppc_lis(register, value >> 16) + ppc_ori(register, register, value)


def ppc_add(dest: int, left: int, right: int) -> bytes:
    """Encode add rD,rA,rB."""
    if not 0 <= dest <= 31:
        raise ValueError(f"invalid PowerPC register r{dest}")
    if not 0 <= left <= 31:
        raise ValueError(f"invalid PowerPC register r{left}")
    if not 0 <= right <= 31:
        raise ValueError(f"invalid PowerPC register r{right}")
    return (0x7C000214 | (dest << 21) | (left << 16) | (right << 11)).to_bytes(4, "big")


def ppc_stw(source: int, base: int, offset: int) -> bytes:
    """Encode stw rS,offset(rA)."""
    if not 0 <= source <= 31:
        raise ValueError(f"invalid PowerPC register r{source}")
    if not 0 <= base <= 31:
        raise ValueError(f"invalid PowerPC register r{base}")
    return (0x90000000 | (source << 21) | (base << 16) | (offset & 0xFFFF)).to_bytes(4, "big")


def ppc_lwz(dest: int, base: int, offset: int) -> bytes:
    """Encode lwz rD,offset(rA)."""
    if not 0 <= dest <= 31:
        raise ValueError(f"invalid PowerPC register r{dest}")
    if not 0 <= base <= 31:
        raise ValueError(f"invalid PowerPC register r{base}")
    return (0x80000000 | (dest << 21) | (base << 16) | (offset & 0xFFFF)).to_bytes(4, "big")


def ppc_stb(source: int, base: int, offset: int) -> bytes:
    """Encode stb rS,offset(rA)."""
    if not 0 <= source <= 31:
        raise ValueError(f"invalid PowerPC register r{source}")
    if not 0 <= base <= 31:
        raise ValueError(f"invalid PowerPC register r{base}")
    return (0x98000000 | (source << 21) | (base << 16) | (offset & 0xFFFF)).to_bytes(4, "big")


def ppc_sth(source: int, base: int, offset: int) -> bytes:
    """Encode sth rS,offset(rA)."""
    if not 0 <= source <= 31:
        raise ValueError(f"invalid PowerPC register r{source}")
    if not 0 <= base <= 31:
        raise ValueError(f"invalid PowerPC register r{base}")
    return (0xB0000000 | (source << 21) | (base << 16) | (offset & 0xFFFF)).to_bytes(4, "big")


def ppc_std(source: int, base: int, offset: int) -> bytes:
    """Encode std rS,offset(rA)."""
    if not 0 <= source <= 31:
        raise ValueError(f"invalid PowerPC register r{source}")
    if not 0 <= base <= 31:
        raise ValueError(f"invalid PowerPC register r{base}")
    if offset % 4:
        raise ValueError(f"std offset must be 4-byte aligned: {offset:#x}")
    return (0xF8000000 | (source << 21) | (base << 16) | (offset & 0xFFFC)).to_bytes(4, "big")


PPC_NOP_WORD = bytes.fromhex("60000000")


def ppc_marker_header(base_va: int, tag: int) -> bytes:
    """Write a diagnostic tag to marker_base+0 with r10/r11 scratch regs."""
    return (
        ppc_lis(11, base_va >> 16)
        + ppc_li(10, tag)
        + ppc_stw(10, 11, base_va & 0xFFFF)
    )


def ppc_marker_slot(slot_va: int, body: bytes, return_va: int, slot_size: int = 0x20) -> bytes:
    """Build a fixed-size branch-trampoline slot with a tail branch back."""
    entry = body + ppc_branch(slot_va + len(body), return_va)
    if len(entry) > slot_size:
        raise ValueError(
            f"marker slot at {slot_va:#x} is {len(entry)} bytes; max is {slot_size}"
        )
    return entry + (PPC_NOP_WORD * ((slot_size - len(entry)) // 4))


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
BAP_CONNECTION_STATE_BRANCH_VA = 0x0032AC40
BAP_CONNECTION_STATE_BRANCH_OLD = bytes.fromhex("40820018")  # bne connection-timeout tracking
BAP_CONNECTION_STATE_BRANCH_NEW = bytes.fromhex("60000000")  # nop; accept BAP connection state
BAP_SETUP_FAILURE_BRANCH_VA = 0x0032ABEC
BAP_SETUP_FAILURE_BRANCH_OLD = bytes.fromhex("4082001c")  # bne skip BAP setup cleanup
BAP_SETUP_FAILURE_BRANCH_NEW = bytes.fromhex("4800001c")  # always skip BAP setup cleanup
BAP_TIMEOUT_FAILURE_BRANCH_VA = 0x0032ACB4
BAP_TIMEOUT_FAILURE_BRANCH_OLD = bytes.fromhex("38600018")  # li r3,0x18 before timeout cleanup
BAP_TIMEOUT_FAILURE_BRANCH_NEW = bytes.fromhex("48000014")  # jump to stage-19 success transition
BAP_TASK_ERROR_CLEANUP_BRANCH_VA = 0x00327E38
BAP_TASK_ERROR_CLEANUP_BRANCH_OLD = bytes.fromhex("38600018")  # li r3,0x18 before task-error cleanup
BAP_TASK_ERROR_CLEANUP_BRANCH_NEW = bytes.fromhex("48000014")  # skip cleanup and continue scanning tasks
BAP_SUCCESS_STAGE_VA = 0x0032ACC8
BAP_SUCCESS_STAGE_OLD = bytes.fromhex("38600013")  # li r3,0x13 (investment sign-in)
BAP_SUCCESS_STAGE_PROFILE_NEW = bytes.fromhex("38600014")  # li r3,0x14 (profile setup)
BAP_SUBSTATE_DONE_BRANCH_VA = 0x0032AB8C
BAP_SUBSTATE_DONE_BRANCH_OLD = bytes.fromhex("41820010")  # beq BAP connection-state workflow
BAP_SUBSTATE_DONE_BRANCH_NEW = bytes.fromhex("4182013c")  # beq stage-19 transition
BAP_GLOBAL_FAILURE_BRANCH_VA = 0x0032C9C8
BAP_GLOBAL_FAILURE_BRANCH_OLD = bytes.fromhex("41820010")  # beq BAP failure cleanup
BAP_GLOBAL_FAILURE_BRANCH_NEW = bytes.fromhex("60000000")  # nop; treat completion as success
BAP_CHILD_SUCCESS_BRANCH_VA = 0x0032CF78
BAP_CHILD_SUCCESS_BRANCH_OLD = bytes.fromhex("41820164")  # beq BAP child success transition
BAP_CHILD_SUCCESS_BRANCH_NEW = bytes.fromhex("48000164")  # b BAP child success transition
STAGE8_ERROR7_GATE_BRANCH_VA = 0x0032BBE0
STAGE8_ERROR7_GATE_BRANCH_OLD = bytes.fromhex("4182000c")  # beq continue when FUN_00301c24 is false
STAGE8_ERROR7_GATE_BRANCH_NEW = bytes.fromhex("4800000c")  # always continue instead of mapping local code 7 to error 0x7c
BAP_CHILD_STATE5_ADVANCE_VA = 0x0032CDFC
BAP_CHILD_STATE5_ADVANCE_OLD = bytes.fromhex("4bec78fd")  # bl local async helper in stage-19 substate 5
BAP_CHILD_STATE5_ADVANCE_NEW = bytes.fromhex("48000048")  # jump to substate-6 assignment
BAP_CHILD_STATE6_ADVANCE_VA = 0x0032CF24
BAP_CHILD_STATE6_ADVANCE_OLD = bytes.fromhex("4bec77d5")  # bl local async helper in stage-19 substate 6
BAP_CHILD_STATE6_ADVANCE_NEW = bytes.fromhex("48000010")  # jump to substate-7 assignment
BAP_HMAC_VERIFY_VA = 0x00B0D33C
BAP_HMAC_VERIFY_OLD = bytes.fromhex("7c0802a648178a7d")  # mflr r0; bl prologue/helper
BAP_HMAC_VERIFY_NEW = bytes.fromhex("386000014e800020")  # li r3,1; blr
BAP_RECORD_FAILURE_CLEAR_VA = 0x007C7778
BAP_RECORD_FAILURE_CLEAR_OLD = bytes.fromhex("480d3c05")  # bl zero failed record buffer
BAP_RECORD_FAILURE_CLEAR_NEW = bytes.fromhex("38600000")  # li r3,0; preserve failure return without clearing
BAP14_RAW_1D_TRAMPOLINE_VA = 0x0051CBE0
BAP14_RAW_1D_TRAMPOLINE_OLD = bytes.fromhex(
    "7c0802a6"  # mflr r0
    "487691e9"  # bl prologue/helper
    "f821ff81"  # stdu r1,-0x80(r1)
    "f8010090"  # std r0,0x90(r1)
    "60ff0000"  # ori r31,r7,0
)
BAP14_RAW_1D_TRAMPOLINE_NEW = bytes.fromhex(
    "60e40000"  # mr r4,r7; raw callback wants parsed payload in r4
    "38600000"  # li r3,0
    "4830bd51"  # bl 0x00828938
    "38600001"  # li r3,1
    "4e800020"  # blr
)
BAP14_COMBINED_AUTH_TRAMPOLINE_NEW = bytes.fromhex(
    "4bffff38"  # b 0x0051cb18 combined-auth cave
    "60000000"  # nop
    "60000000"  # nop
    "60000000"  # nop
    "60000000"  # nop
)
BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW = bytes.fromhex(
    "48a10624"  # b 0x00f2d204 preserved-auth cave in zero padding
    "60000000"  # nop
    "60000000"  # nop
    "60000000"  # nop
    "60000000"  # nop
)
BAP14_COMBINED_AUTH_CAVE_VA = 0x0051CB18
BAP14_COMBINED_AUTH_CAVE_OLD = bytes.fromhex(
    "30de001063a40000f981007030e100acf961007863c50000311e0040313e"
    "0050315e00584bd6fcfd"
)
BAP14_COMBINED_AUTH_CAVE_NEW = bytes.fromhex(
    "60e40000"  # mr r4,r7; parsed 0x14 payload for raw 0x1d
    "38600000"  # li r3,0
    "4830be19"  # bl 0x00828938
    "60e60000"  # mr r6,r7; diagnostic data pointer for direct 0x1e
    "38600000"  # li r3,0; account index
    "38800000"  # li r4,0; private selector
    "38a00000"  # li r5,0; current selector
    "4bde8799"  # bl 0x003052cc
    "38600001"  # li r3,1
    "4e800020"  # blr
)
BAP14_PRESERVE_AUTH_CAVE_OLD = bytes.fromhex(
    "0000000000000000000000000000000000000000000000000000000000000000"
    "00000000000000000000000000000000000000000000000000000000"
)
BAP14_PRESERVE_AUTH_CAVE_NEW = bytes.fromhex(
    "7c0802a6"  # mflr r0; start the original BAP 0x14 prologue
    "4bd58bc5"  # bl 0x00c85dcc
    "f821ff81"  # stdu r1,-0x80(r1)
    "f8010090"  # std r0,0x90(r1)
    "60ff0000"  # mr r31,r7; preserve parsed payload pointer across raw auth calls
    "63e40000"  # mr r4,r31
    "38600000"  # li r3,0
    "4b8fb719"  # bl 0x00828938
    "63e60000"  # mr r6,r31; diagnostic data pointer for direct 0x1e bind
    "38600000"  # li r3,0; account index
    "38800000"  # li r4,0; private selector
    "38a00000"  # li r5,0; current selector
    "4b3d8099"  # bl 0x003052cc
    "4b5ef9bc"  # b 0x0051cbf4; resume original BAP 0x14 body after prologue
    "60000000"  # unreachable padding to keep the ELF byte-for-byte aligned
)
BAP14_PRESERVE_AUTH_CAVE_VA = 0x00F2D204
BAP14_PROFILE_UPDATE_CAVE_PREFIX = BAP14_PRESERVE_AUTH_CAVE_NEW[:0x34]
BAP14_PROFILE_UPDATE_PRIMARY_CALL = (
    bytes.fromhex(
        "3c60018f"  # lis r3,0x18f
        "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
        "38630010"  # addi r3,r3,0x10; slot-0 profile object
        "38800000"  # li r4,0
        "38a00000"  # li r5,0
        "38c00000"  # li r6,0
        "38e00000"  # li r7,0
    )
    + ppc_branch(BAP14_PRESERVE_AUTH_CAVE_VA + 0x50, 0x00813D04, link=True)
)
BAP14_PROFILE_UPDATE_SECONDARY_CALL = (
    bytes.fromhex(
        "3c60018f"  # lis r3,0x18f
        "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
        "3c800002"  # lis r4,2
        "60843280"  # ori r4,r4,0x3280
        "7c632214"  # add r3,r3,r4; active secondary profile object
        "38800000"  # li r4,0
        "38a00000"  # li r5,0
        "38c00000"  # li r6,0
        "38e00000"  # li r7,0
    )
    + ppc_branch(BAP14_PRESERVE_AUTH_CAVE_VA + 0x78, 0x00813D04, link=True)
)
BAP14_PROFILE_UPDATE_CAVE_NEW = (
    BAP14_PROFILE_UPDATE_CAVE_PREFIX
    + BAP14_PROFILE_UPDATE_PRIMARY_CALL
    + ppc_branch(BAP14_PRESERVE_AUTH_CAVE_VA + 0x54, 0x0051CBF4)
)
BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW = (
    BAP14_PROFILE_UPDATE_CAVE_PREFIX
    + BAP14_PROFILE_UPDATE_PRIMARY_CALL
    + BAP14_PROFILE_UPDATE_SECONDARY_CALL
    + ppc_branch(BAP14_PRESERVE_AUTH_CAVE_VA + 0x7C, 0x0051CBF4)
)
BAP14_PROFILE_UPDATE_CAVE_OLD_FROM_PRESERVE = (
    BAP14_PRESERVE_AUTH_CAVE_NEW
    + (b"\x00" * (len(BAP14_PROFILE_UPDATE_CAVE_NEW) - len(BAP14_PRESERVE_AUTH_CAVE_NEW)))
)
BAP14_PROFILE_UPDATE_CAVE_OLD_FROM_EMPTY = b"\x00" * len(BAP14_PROFILE_UPDATE_CAVE_NEW)
BAP14_PROFILE_UPDATE_BOTH_CAVE_OLD_FROM_PRESERVE = (
    BAP14_PRESERVE_AUTH_CAVE_NEW
    + (b"\x00" * (len(BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW) - len(BAP14_PRESERVE_AUTH_CAVE_NEW)))
)
BAP14_PROFILE_UPDATE_BOTH_CAVE_OLD_FROM_EMPTY = b"\x00" * len(BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW)
BAP14_PROFILE_UPDATE_BOTH_CAVE_OLD_FROM_PRIMARY = (
    BAP14_PROFILE_UPDATE_CAVE_NEW
    + (b"\x00" * (len(BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP = bytes.fromhex(
    "3c6043c6"  # lis r3,0x43c6
    "60631c00"  # ori r3,r3,0x1c00; observed live profile object for this build
)
BAP14_SELECTED_TUPLE_HANDLE_LOOKUP_SETUP = bytes.fromhex(
    "3c60018f"  # lis r3,0x18f
    "8063a5fc"  # lwz r3,-0x5a04(r3); DAT_018ea5fc account manager
    "806308e0"  # lwz r3,0x8e0(r3); live profile object handle
)
BAP14_SELECTED_TUPLE_SEED_STORE_SETUP = bytes.fromhex(
    "38800001"  # li r4,1; selected id / nonzero tuple values
    "b0836910"  # sth r4,0x6910(r3)
    "38a00000"  # li r5,0; selected variant
    "98a36912"  # stb r5,0x6912(r3)
    "f8836918"  # std r4,0x6918(r3)
    "f8836920"  # std r4,0x6920(r3)
    "90836928"  # stw r4,0x6928(r3)
    "38800000"  # li r4,0
    "38a00000"  # li r5,0
    "38c00000"  # li r6,0
    "38e00000"  # li r7,0
)
BAP14_SELECTED_TUPLE_SECONDARY_SETUP = bytes.fromhex(
    "3c60018f"  # lis r3,0x18f
    "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
    "3c800002"  # lis r4,2
    "60843280"  # ori r4,r4,0x3280
    "7c632214"  # add r3,r3,r4; active secondary profile object
    "38800000"  # li r4,0
    "38a00000"  # li r5,0
    "38c00000"  # li r6,0
    "38e00000"  # li r7,0
)
BAP14_SELECTED_TUPLE_SEED_STORE_VA = (
    BAP14_PRESERVE_AUTH_CAVE_VA
    + len(BAP14_PROFILE_UPDATE_CAVE_PREFIX)
    + len(BAP14_SELECTED_TUPLE_HANDLE_LOOKUP_SETUP)
    + 4
)
BAP14_SELECTED_TUPLE_PRIMARY_SETUP = bytes.fromhex(
    "3c60018f"  # lis r3,0x18f
    "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
    "38630010"  # addi r3,r3,0x10; slot-0 profile object
    "38800000"  # li r4,0
    "38a00000"  # li r5,0
    "38c00000"  # li r6,0
    "38e00000"  # li r7,0
)
BAP14_SELECTED_TUPLE_SEED_SECONDARY_CALL_VA = (
    BAP14_SELECTED_TUPLE_SEED_STORE_VA
    + len(BAP14_SELECTED_TUPLE_SEED_STORE_SETUP)
    + len(BAP14_SELECTED_TUPLE_SECONDARY_SETUP)
)
BAP14_SELECTED_TUPLE_SEED_PRIMARY_SETUP_VA = BAP14_SELECTED_TUPLE_SEED_SECONDARY_CALL_VA + 4
BAP14_SELECTED_TUPLE_SEED_PRIMARY_CALL_VA = (
    BAP14_SELECTED_TUPLE_SEED_PRIMARY_SETUP_VA
    + len(BAP14_SELECTED_TUPLE_PRIMARY_SETUP)
)
BAP14_SELECTED_TUPLE_SEED_RETURN_VA = BAP14_SELECTED_TUPLE_SEED_PRIMARY_CALL_VA + 4
BAP14_SELECTED_TUPLE_SEED_CAVE_BODY_NO_RETURN = (
    BAP14_PROFILE_UPDATE_CAVE_PREFIX
    + BAP14_SELECTED_TUPLE_HANDLE_LOOKUP_SETUP
    + ppc_branch(BAP14_SELECTED_TUPLE_SEED_STORE_VA - 4, 0x001C4994, link=True)
    + BAP14_SELECTED_TUPLE_SEED_STORE_SETUP
    + BAP14_SELECTED_TUPLE_SECONDARY_SETUP
    + ppc_branch(BAP14_SELECTED_TUPLE_SEED_SECONDARY_CALL_VA, 0x00813D04, link=True)
    + BAP14_SELECTED_TUPLE_PRIMARY_SETUP
    + ppc_branch(BAP14_SELECTED_TUPLE_SEED_PRIMARY_CALL_VA, 0x00813D04, link=True)
)
BAP14_SELECTED_TUPLE_SEED_CAVE_NEW = (
    BAP14_SELECTED_TUPLE_SEED_CAVE_BODY_NO_RETURN
    + ppc_branch(BAP14_SELECTED_TUPLE_SEED_RETURN_VA, 0x0051CBF4)
)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_SETUP_VA = BAP14_SELECTED_TUPLE_SEED_RETURN_VA
BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_VA = BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_SETUP_VA + 12
BAP14_SELECTED_TUPLE_TYPE4_BIND_RETURN_VA = BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_VA + 4
BAP14_SELECTED_TUPLE_TYPE4_BIND_PAYLOAD_VA = BAP14_SELECTED_TUPLE_TYPE4_BIND_RETURN_VA + 4
BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_SETUP = (
    (0x3C800000 | ((BAP14_SELECTED_TUPLE_TYPE4_BIND_PAYLOAD_VA >> 16) & 0xFFFF)).to_bytes(4, "big")
    + (0x60840000 | (BAP14_SELECTED_TUPLE_TYPE4_BIND_PAYLOAD_VA & 0xFFFF)).to_bytes(4, "big")
    + bytes.fromhex("38600000")  # li r3,0; handler ignores the object argument
)
BAP14_TYPE4_BIND_PAYLOAD = bytes.fromhex(
    "04"  # parent type 4
    "00000000000000"
    "0000000000000001"  # parent key 1
    "02"  # state arg: put slot into state 2 so BAP 0x7b can snapshot it
    "000000"
)
BAP14_FORCED_RENDER_ENTRY_MARKER_BASE_VA = 0x01A72DE0
BAP14_FORCED_RENDER_ENTRY_KEY = bytes.fromhex("0102030405060708")
BAP14_FORCED_RENDER_ENTRY_DATA = b"".join(
    value.to_bytes(8, "big")
    for value in (
        0x1111111111111111,
        0x2222222222222222,
        0x3333333333333333,
        0x4444444444444444,
        0x5555555555555555,
        0x6666666666666666,
    )
)


def bap14_forced_render_entry_setup(key_va: int, data_va: int) -> bytes:
    return (
        ppc_marker_header(BAP14_FORCED_RENDER_ENTRY_MARKER_BASE_VA, 0x7F52)
        + ppc_lis(3, 0x018F)
        + ppc_lwz(3, 3, -0x5974)  # DAT_018ea68c profile/global table
        + ppc_load_u32(4, 0x11958)  # slot-1 object returned by FUN_00317288(1)
        + ppc_add(3, 3, 4)
        + ppc_li(4, 1)  # slot id
        + ppc_li(5, 0)  # subslot/index
        + ppc_load_u32(6, key_va)
        + ppc_load_u32(7, data_va)
        + ppc_li(8, 1)
        + ppc_li(9, 1)
        + ppc_li(10, 0)
    )


BAP14_FORCED_RENDER_ENTRY_AFTER_CALL_MARKER = (
    ppc_marker_header(BAP14_FORCED_RENDER_ENTRY_MARKER_BASE_VA, 0x7F53)
    + ppc_stw(3, 11, (BAP14_FORCED_RENDER_ENTRY_MARKER_BASE_VA + 0x04) & 0xFFFF)
)


def bap14_forced_render_entry_cave(base_va: int) -> bytes:
    setup_len = len(bap14_forced_render_entry_setup(0, 0))
    key_va = (
        base_va
        + setup_len
        + 4  # render-entry writer call
        + len(BAP14_FORCED_RENDER_ENTRY_AFTER_CALL_MARKER)
        + 4  # branch back to original BAP 0x14 body
    )
    data_va = key_va + len(BAP14_FORCED_RENDER_ENTRY_KEY)
    body = bap14_forced_render_entry_setup(key_va, data_va)
    body += ppc_branch(base_va + len(body), 0x00805288, link=True)
    body += BAP14_FORCED_RENDER_ENTRY_AFTER_CALL_MARKER
    body += ppc_branch(base_va + len(body), 0x0051CBF4)
    body += BAP14_FORCED_RENDER_ENTRY_KEY + BAP14_FORCED_RENDER_ENTRY_DATA
    return body


def synthetic_character_record() -> bytes:
    record = bytearray(0xA30)
    record[0:8] = (1).to_bytes(8, "big")
    record[8:12] = (1).to_bytes(4, "big")  # one local list entry
    record[0x0C:0x14] = BAP14_FORCED_RENDER_ENTRY_KEY
    record[0x30:0x38] = (1).to_bytes(8, "big")
    record[0x38:0x3C] = (1).to_bytes(4, "big")
    record[0x3C:0x40] = (0).to_bytes(4, "big")  # item data index 0
    record[0xA11] = 0
    record[0xA18:0xA20] = (0xD001).to_bytes(8, "big")
    record[0xA20:0xA28] = (1).to_bytes(8, "big")
    record[0x510:0x518] = BAP14_FORCED_RENDER_ENTRY_KEY
    record[0x518:0x548] = BAP14_FORCED_RENDER_ENTRY_DATA
    record[0x548] = 1
    record[0x549] = 1
    record[0x54A] = 0
    return bytes(record)


BAP14_SYNTHETIC_CHARACTER_RECORD = synthetic_character_record()
BAP14_FORCED_RENDER_RECORD_CAVE_VA = 0x01270D04
BAP14_FORCED_RENDER_RECORD_DATA_VA = 0x01A73000


def bap14_synthetic_record_runtime_init(record_va: int, *, table_key: bool = False) -> bytes:
    body = ppc_load_u32(12, record_va)
    body += ppc_li(10, 0)
    for offset in (0x00, 0x08, 0x10, 0x18, 0x20, 0x34, 0x4C, 0x6C, 0xA30):
        body += ppc_std(10, 12, offset)
    body += ppc_stw(10, 12, 0x00)
    if table_key:
        body += ppc_li(10, -2)
        body += ppc_sth(10, 12, 0x12)
        body += ppc_load_u32(11, 0x018D9600)  # DAT_018d95e8 + index0 key bytes.
        for offset in range(0, 0x24, 4):
            body += ppc_lwz(10, 11, offset)
            body += ppc_stw(10, 12, 0x2C + offset)
    else:
        for offset in (0x2C, 0x530):
            body += ppc_load_u32(10, 0x01020304)
            body += ppc_stw(10, 12, offset)
            body += ppc_load_u32(10, 0x05060708)
            body += ppc_stw(10, 12, offset + 4)

    body += ppc_li(10, 1)
    body += ppc_std(10, 12, 0x20)
    body += ppc_stw(10, 12, 0x28)
    body += ppc_std(10, 12, 0x50)
    body += ppc_stw(10, 12, 0x58)
    body += ppc_std(10, 12, 0xA40)

    body += ppc_li(10, 0)
    body += ppc_stw(10, 12, 0x5C)
    body += ppc_li(10, -1)
    for offset in (0x60, 0x64, 0x68):
        body += ppc_stw(10, 12, offset)

    for value, offset in enumerate((0x538, 0x540, 0x548, 0x550, 0x558, 0x560), start=1):
        body += ppc_li(10, value)
        body += ppc_std(10, 12, offset)

    body += ppc_li(10, 1)
    body += ppc_stb(10, 12, 0x568)
    body += ppc_stb(10, 12, 0x569)
    body += ppc_li(10, 0)
    body += ppc_stb(10, 12, 0x56A)
    body += ppc_stb(10, 12, 0xA30)
    body += ppc_stb(10, 12, 0xA31)
    body += ppc_load_u32(10, 0x0000D001)
    body += ppc_std(10, 12, 0xA38)
    return body


def bap14_forced_render_record_cave(
    base_va: int, record_va: int, *, table_key: bool = False
) -> bytes:
    body = (
        bap14_synthetic_record_runtime_init(record_va, table_key=table_key)
        + ppc_marker_header(BAP14_FORCED_RENDER_ENTRY_MARKER_BASE_VA, 0x7F62)
        + ppc_lis(12, 0x018F)
        + ppc_lwz(12, 12, -0x5974)  # DAT_018ea68c profile/global table
        + ppc_load_u32(11, 0x11948)
        + ppc_add(12, 12, 11)
        + ppc_li(10, 9)
        + ppc_stw(10, 12, 0x7EB8)  # profile state accepted by FUN_007fd188
        + ppc_li(10, 1)
        + ppc_stb(10, 12, 0x6570)  # profile+0x64a0 wrapper valid flag
        + ppc_li(10, 3)
        + ppc_stb(10, 12, 0x6572)  # capacity for type-0 character entries
        + ppc_li(10, 1)
        + ppc_stb(10, 12, 0x6574)  # nonzero readiness byte checked by FUN_007fd188
        + ppc_li(10, 0)
        + ppc_stb(10, 12, 0x6576)  # low five bits must stay clear
        + ppc_ori(3, 12)
        + ppc_load_u32(4, record_va + 0x20)
        + ppc_load_u32(5, record_va)
        + ppc_li(6, 0)
    )
    body += ppc_branch(base_va + len(body), 0x007FD628, link=True)
    body += BAP14_FORCED_RENDER_ENTRY_AFTER_CALL_MARKER
    body += ppc_branch(base_va + len(body), 0x0051CBF4)
    return body


BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW = (
    BAP14_SELECTED_TUPLE_SEED_CAVE_BODY_NO_RETURN
    + BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_SETUP
    + ppc_branch(BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_VA, 0x0041C554, link=True)
    + ppc_branch(BAP14_SELECTED_TUPLE_TYPE4_BIND_RETURN_VA, 0x0051CBF4)
    + BAP14_TYPE4_BIND_PAYLOAD
)
BAP14_SELECTED_WRAPPER_STORE_BODY = (
    ppc_li(4, 1)  # selected id / nonzero tuple values
    + ppc_li(5, 0)  # selected variant
    + ppc_li(6, 9)  # profile ready state
    + ppc_stw(6, 3, 0x7EB8)
    + ppc_stb(4, 3, 0x6C78)  # selected wrapper valid flag: profile+0x6ba8+0xd0
    + ppc_sth(4, 3, 0x6C80)  # selected id: profile+0x6ba8+0xd8
    + ppc_stb(5, 3, 0x6C82)  # selected variant
    + ppc_std(4, 3, 0x6C88)  # selected value A
    + ppc_std(4, 3, 0x6C90)  # selected value B
    + ppc_stw(4, 3, 0x6C98)  # selected index/param
)
BAP14_SELECTED_WRAPPER_STORE_BODY_STATE6 = (
    ppc_li(4, 1)  # selected id / nonzero tuple values
    + ppc_li(5, 0)  # selected variant
    + ppc_li(6, 6)  # stage-35 profile-update gate expects slot 1 in state 6
    + ppc_stw(6, 3, 0x7EB8)
    + ppc_stb(4, 3, 0x6C78)  # selected wrapper valid flag: profile+0x6ba8+0xd0
    + ppc_sth(4, 3, 0x6C80)  # selected id: profile+0x6ba8+0xd8
    + ppc_stb(5, 3, 0x6C82)  # selected variant
    + ppc_std(4, 3, 0x6C88)  # selected value A
    + ppc_std(4, 3, 0x6C90)  # selected value B
    + ppc_stw(4, 3, 0x6C98)  # selected index/param
)
BAP14_SELECTED_WRAPPER_SECONDARY_STORE = (
    bytes.fromhex(
        "3c60018f"  # lis r3,0x18f
        "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
        "3c800002"  # lis r4,2
        "60843280"  # ori r4,r4,0x3280
        "7c632214"  # add r3,r3,r4; active secondary profile object
    )
    + BAP14_SELECTED_WRAPPER_STORE_BODY
)
BAP14_SELECTED_TUPLE_SLOT1_SETUP = bytes.fromhex(
    "3c60018f"  # lis r3,0x18f
    "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
    "3c800001"  # lis r4,1
    "60841948"  # ori r4,r4,0x1948; slot-1 profile object at +0x11938+0x10
    "7c632214"  # add r3,r3,r4
    "38800000"  # li r4,0
    "38a00000"  # li r5,0
    "38c00000"  # li r6,0
    "38e00000"  # li r7,0
)
BAP14_SELECTED_WRAPPER_SLOT1_STORE = (
    bytes.fromhex(
        "3c60018f"  # lis r3,0x18f
        "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
        "3c800001"  # lis r4,1
        "60841948"  # ori r4,r4,0x1948; slot-1 profile object at +0x11938+0x10
        "7c632214"  # add r3,r3,r4
    )
    + BAP14_SELECTED_WRAPPER_STORE_BODY_STATE6
)
BAP14_SELECTED_WRAPPER_PRIMARY_STORE = (
    bytes.fromhex(
        "3c60018f"  # lis r3,0x18f
        "8063a68c"  # lwz r3,-0x5974(r3); DAT_018ea68c profile/global table
        "38630010"  # addi r3,r3,0x10; slot-0 profile object
    )
    + BAP14_SELECTED_WRAPPER_STORE_BODY
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_BODY_NO_RETURN = (
    BAP14_SELECTED_TUPLE_SEED_CAVE_BODY_NO_RETURN
    + BAP14_SELECTED_WRAPPER_SECONDARY_STORE
    + BAP14_SELECTED_WRAPPER_PRIMARY_STORE
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CALL_SETUP_VA = (
    BAP14_PRESERVE_AUTH_CAVE_VA
    + len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_BODY_NO_RETURN)
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CALL_VA = (
    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CALL_SETUP_VA
    + len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_SETUP)
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_RETURN_VA = (
    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CALL_VA + 4
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_PAYLOAD_VA = (
    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_RETURN_VA + 4
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CALL_SETUP = (
    (0x3C800000 | ((BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_PAYLOAD_VA >> 16) & 0xFFFF)).to_bytes(4, "big")
    + (0x60840000 | (BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_PAYLOAD_VA & 0xFFFF)).to_bytes(4, "big")
    + bytes.fromhex("38600000")  # li r3,0; handler ignores the object argument
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW = (
    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_BODY_NO_RETURN
    + BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CALL_SETUP
    + ppc_branch(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CALL_VA, 0x0041C554, link=True)
    + ppc_branch(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_RETURN_VA, 0x0051CBF4)
    + BAP14_TYPE4_BIND_PAYLOAD
)


def bap14_preserved_auth_prefix_at(base_va: int) -> bytes:
    body = (
        bytes.fromhex("7c0802a6")  # mflr r0; start the original BAP 0x14 prologue
        + ppc_branch(base_va + 0x04, 0x00C85DCC, link=True)
        + bytes.fromhex(
            "f821ff81"  # stdu r1,-0x80(r1)
            "f8010090"  # std r0,0x90(r1)
            "60ff0000"  # mr r31,r7; preserve parsed payload pointer across raw auth calls
            "63e40000"  # mr r4,r31
            "38600000"  # li r3,0
        )
        + ppc_branch(base_va + 0x1C, 0x00828938, link=True)
        + bytes.fromhex(
            "63e60000"  # mr r6,r31; diagnostic data pointer for direct 0x1e bind
            "38600000"  # li r3,0; account index
            "38800000"  # li r4,0; private selector
            "38a00000"  # li r5,0; current selector
        )
        + ppc_branch(base_va + 0x30, 0x003052CC, link=True)
    )
    if len(body) != 0x34:
        raise ValueError(f"unexpected BAP 0x14 preserved-auth prefix length: {len(body)}")
    return body


def bap14_all_slot_wrapper_type4_bind_cave(
    base_va: int, *, force_render_entry: bool = False
) -> bytes:
    body = (
        bap14_preserved_auth_prefix_at(base_va)
        + BAP14_SELECTED_TUPLE_HANDLE_LOOKUP_SETUP
    )
    body += ppc_branch(base_va + len(body), 0x001C4994, link=True)
    body += BAP14_SELECTED_TUPLE_SEED_STORE_SETUP

    for setup in (
        BAP14_SELECTED_TUPLE_SECONDARY_SETUP,
        BAP14_SELECTED_TUPLE_SLOT1_SETUP,
        BAP14_SELECTED_TUPLE_PRIMARY_SETUP,
    ):
        body += setup
        body += ppc_branch(base_va + len(body), 0x00813D04, link=True)

    body += (
        BAP14_SELECTED_WRAPPER_SECONDARY_STORE
        + BAP14_SELECTED_WRAPPER_SLOT1_STORE
        + BAP14_SELECTED_WRAPPER_PRIMARY_STORE
    )

    render_setup_len = 0
    render_after_marker_len = 0
    if force_render_entry:
        render_setup_len = len(bap14_forced_render_entry_setup(0, 0))
        render_after_marker_len = len(BAP14_FORCED_RENDER_ENTRY_AFTER_CALL_MARKER)

    payload_va = (
        base_va
        + len(body)
        + len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CALL_SETUP)
        + 4  # type-4 bind call
        + render_setup_len
        + (4 if force_render_entry else 0)  # render-entry writer call
        + render_after_marker_len
        + 4  # branch back to original BAP 0x14 body
    )
    key_va = payload_va + len(BAP14_TYPE4_BIND_PAYLOAD)
    data_va = key_va + len(BAP14_FORCED_RENDER_ENTRY_KEY)
    body += (
        (0x3C800000 | ((payload_va >> 16) & 0xFFFF)).to_bytes(4, "big")
        + (0x60840000 | (payload_va & 0xFFFF)).to_bytes(4, "big")
        + bytes.fromhex("38600000")  # li r3,0; handler ignores the object argument
    )
    body += ppc_branch(base_va + len(body), 0x0041C554, link=True)
    if force_render_entry:
        body += bap14_forced_render_entry_setup(key_va, data_va)
        body += ppc_branch(base_va + len(body), 0x00805288, link=True)
        body += BAP14_FORCED_RENDER_ENTRY_AFTER_CALL_MARKER
    body += ppc_branch(base_va + len(body), 0x0051CBF4)
    body += BAP14_TYPE4_BIND_PAYLOAD
    if force_render_entry:
        body += BAP14_FORCED_RENDER_ENTRY_KEY + BAP14_FORCED_RENDER_ENTRY_DATA
    return body


BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA = 0x0120ED90
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_TRAMPOLINE_NEW = (
    ppc_branch(BAP14_RAW_1D_TRAMPOLINE_VA, BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA)
    + (PPC_NOP_WORD * 4)
)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW = bap14_all_slot_wrapper_type4_bind_cave(
    BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA
)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_OLD = (
    b"\x00" * len(BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW)
)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_VA = (
    BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA
    + len(BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW)
    - len(BAP14_TYPE4_BIND_PAYLOAD)
    - 4
)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_OLD = ppc_branch(
    BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_VA,
    0x0051CBF4,
)
BAP14_FORCED_RENDER_ENTRY_CAVE_VA = 0x01270D04
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_RENDER_ENTRY_NEW = ppc_branch(
    BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_VA,
    BAP14_FORCED_RENDER_ENTRY_CAVE_VA,
)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_RENDER_RECORD_NEW = ppc_branch(
    BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_VA,
    BAP14_FORCED_RENDER_RECORD_CAVE_VA,
)
BAP14_FORCED_RENDER_ENTRY_CAVE_NEW = bap14_forced_render_entry_cave(
    BAP14_FORCED_RENDER_ENTRY_CAVE_VA
)
BAP14_FORCED_RENDER_ENTRY_CAVE_OLD = b"\x00" * len(BAP14_FORCED_RENDER_ENTRY_CAVE_NEW)
BAP14_FORCED_RENDER_RECORD_CAVE_NEW = bap14_forced_render_record_cave(
    BAP14_FORCED_RENDER_RECORD_CAVE_VA,
    BAP14_FORCED_RENDER_RECORD_DATA_VA,
)
BAP14_FORCED_RENDER_RECORD_TABLE_KEY_CAVE_NEW = bap14_forced_render_record_cave(
    BAP14_FORCED_RENDER_RECORD_CAVE_VA,
    BAP14_FORCED_RENDER_RECORD_DATA_VA,
    table_key=True,
)
BAP14_FORCED_RENDER_RECORD_CAVE_OLD = b"\x00" * len(BAP14_FORCED_RENDER_RECORD_CAVE_NEW)
BAP14_FORCED_RENDER_RECORD_DATA_NEW = BAP14_SYNTHETIC_CHARACTER_RECORD
BAP14_FORCED_RENDER_RECORD_DATA_OLD = b"\x00" * len(BAP14_FORCED_RENDER_RECORD_DATA_NEW)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RENDER_ENTRY_CAVE_NEW = (
    bap14_all_slot_wrapper_type4_bind_cave(
        BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA,
        force_render_entry=True,
    )
)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RENDER_ENTRY_CAVE_OLD = (
    b"\x00" * len(BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RENDER_ENTRY_CAVE_NEW)
)
BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RENDER_ENTRY_CAVE_OLD_FROM_ALL_SLOT = (
    BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW
    + (
        b"\x00"
        * (
            len(BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RENDER_ENTRY_CAVE_NEW)
            - len(BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW)
        )
    )
)


FUN_007FD188_MARKER_BASE_VA = 0x01A72E20
FUN_007FD188_MARKER_CAVE_VA = 0x01271510
FUN_007FD188_MARKER_SLOT_SIZE = 0x40
FUN_007FD188_RETURN6_SITES = (
    # reason, patched VA, return VA, short label
    (0x7601, 0x007FD204, 0x007FD208, "profile state not 6/7/8/9"),
    (0x7602, 0x007FD548, 0x007FD54C, "profile+0x64a0 wrapper not ready"),
    (0x7603, 0x007FD574, 0x007FD578, "type-0 capacity flag low bits set"),
    (0x7604, 0x007FD5B8, 0x007FD5BC, "mode-1 capacity readiness bytes empty"),
    (0x7605, 0x007FD5E4, 0x007FD5E8, "default capacity readiness byte empty"),
    (0x7606, 0x007FD618, 0x007FD61C, "non-type-0 capacity/readiness failed"),
)


def fun_007fd188_marker_slot(slot_va: int, reason: int, return_va: int) -> bytes:
    body = (
        ppc_marker_header(FUN_007FD188_MARKER_BASE_VA, reason)
        + ppc_stw(25, 11, (FUN_007FD188_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + ppc_stw(19, 11, (FUN_007FD188_MARKER_BASE_VA + 0x08) & 0xFFFF)
        + ppc_stw(22, 11, (FUN_007FD188_MARKER_BASE_VA + 0x0C) & 0xFFFF)
        + ppc_stw(30, 11, (FUN_007FD188_MARKER_BASE_VA + 0x10) & 0xFFFF)
        + ppc_stw(31, 11, (FUN_007FD188_MARKER_BASE_VA + 0x14) & 0xFFFF)
        + ppc_stw(3, 11, (FUN_007FD188_MARKER_BASE_VA + 0x18) & 0xFFFF)
        + ppc_stw(6, 11, (FUN_007FD188_MARKER_BASE_VA + 0x1C) & 0xFFFF)
        + ppc_stw(21, 11, (FUN_007FD188_MARKER_BASE_VA + 0x20) & 0xFFFF)
        + ppc_li(21, 6)
    )
    body += ppc_branch(slot_va + len(body), return_va)
    if len(body) > FUN_007FD188_MARKER_SLOT_SIZE:
        raise ValueError(
            f"FUN_007fd188 marker slot at {slot_va:#x} is {len(body)} bytes; "
            f"max is {FUN_007FD188_MARKER_SLOT_SIZE}"
        )
    return body + (
        PPC_NOP_WORD * ((FUN_007FD188_MARKER_SLOT_SIZE - len(body)) // 4)
    )


FUN_007FD188_MARKER_CAVE_NEW = b"".join(
    fun_007fd188_marker_slot(
        FUN_007FD188_MARKER_CAVE_VA + FUN_007FD188_MARKER_SLOT_SIZE * index,
        reason,
        return_va,
    )
    for index, (reason, _site_va, return_va, _label) in enumerate(FUN_007FD188_RETURN6_SITES)
)
FUN_007FD188_MARKER_CAVE_OLD = b"\x00" * len(FUN_007FD188_MARKER_CAVE_NEW)
FUN_007FD188_RETURN6_OLD = ppc_li(21, 6)

FUN_00804BCC_RETURN_MARKER_SITE_VA = 0x00804D80
FUN_00804BCC_RETURN_MARKER_SITE_OLD = ppc_ori(29, 27)
FUN_00804BCC_RETURN_MARKER_BASE_VA = 0x01A72E80
FUN_00804BCC_RETURN_MARKER_CAVE_VA = 0x01271690


def fun_00804bcc_return_marker_cave(base_va: int) -> bytes:
    marker = FUN_00804BCC_RETURN_MARKER_BASE_VA
    body = (
        ppc_marker_header(marker, 0x84BC)
        + ppc_stw(27, 11, (marker + 0x04) & 0xFFFF)  # return slot index, -1 on miss
        + ppc_stw(30, 11, (marker + 0x08) & 0xFFFF)  # render/list object
        + ppc_stw(28, 11, (marker + 0x0C) & 0xFFFF)  # computed lookup key buffer
        + ppc_lwz(10, 30, 0x08)
        + ppc_stw(10, 11, (marker + 0x10) & 0xFFFF)  # active slot count
        + ppc_lwz(10, 30, 0x2C)
        + ppc_stw(10, 11, (marker + 0x14) & 0xFFFF)  # active slot mask
    )
    for offset in range(0, 0x24, 4):
        body += ppc_lwz(10, 28, offset)
        body += ppc_stw(10, 11, (marker + 0x20 + offset) & 0xFFFF)
    for offset in range(0, 0x24, 4):
        body += ppc_lwz(10, 30, 0x30 + offset)
        body += ppc_stw(10, 11, (marker + 0x60 + offset) & 0xFFFF)
    body += ppc_ori(29, 27)
    body += ppc_branch(base_va + len(body), 0x00804D84)
    return body


FUN_00804BCC_RETURN_MARKER_CAVE_NEW = fun_00804bcc_return_marker_cave(
    FUN_00804BCC_RETURN_MARKER_CAVE_VA
)
FUN_00804BCC_RETURN_MARKER_CAVE_OLD = b"\x00" * len(
    FUN_00804BCC_RETURN_MARKER_CAVE_NEW
)

FUN_007FD628_FINAL_LOOKUP_FAIL_SITE_VA = 0x007FDC70
FUN_007FD628_FINAL_LOOKUP_FAIL_SITE_OLD = bytes.fromhex("fba10170")
FUN_007FD628_FINAL_LOOKUP_BYPASS_MARKER_BASE_VA = 0x01A72F20
FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_VA = 0x0127235C


def fun_007fd628_final_lookup_bypass_cave(base_va: int) -> bytes:
    marker = FUN_007FD628_FINAL_LOOKUP_BYPASS_MARKER_BASE_VA
    body = (
        ppc_marker_header(marker, 0x7F0C)
        + ppc_stw(14, 11, (marker + 0x04) & 0xFFFF)  # slot index just written
        + ppc_stw(3, 11, (marker + 0x08) & 0xFFFF)  # failed lookup result, expected -1
        + ppc_stw(15, 11, (marker + 0x0C) & 0xFFFF)  # render/list object
        + ppc_stw(28, 11, (marker + 0x10) & 0xFFFF)  # lookup key object
        + ppc_ori(3, 14)
    )
    body += ppc_branch(base_va + len(body), 0x007FDBE4)
    return body


FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_NEW = fun_007fd628_final_lookup_bypass_cave(
    FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_VA
)
FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_OLD = b"\x00" * len(
    FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_NEW
)
BAP14_SELECTED_TUPLE_SEED_HARDCODED_CAVE_OLD = (
    BAP14_PROFILE_UPDATE_CAVE_PREFIX
    + BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP
    + BAP14_SELECTED_TUPLE_SEED_STORE_SETUP
    + BAP14_SELECTED_TUPLE_SECONDARY_SETUP
    + ppc_branch(
        BAP14_PRESERVE_AUTH_CAVE_VA
        + len(BAP14_PROFILE_UPDATE_CAVE_PREFIX)
        + len(BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP)
        + len(BAP14_SELECTED_TUPLE_SEED_STORE_SETUP)
        + len(BAP14_SELECTED_TUPLE_SECONDARY_SETUP),
        0x00813D04,
        link=True,
    )
    + BAP14_SELECTED_TUPLE_PRIMARY_SETUP
    + ppc_branch(
        BAP14_PRESERVE_AUTH_CAVE_VA
        + len(BAP14_PROFILE_UPDATE_CAVE_PREFIX)
        + len(BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP)
        + len(BAP14_SELECTED_TUPLE_SEED_STORE_SETUP)
        + len(BAP14_SELECTED_TUPLE_SECONDARY_SETUP)
        + 4
        + len(BAP14_SELECTED_TUPLE_PRIMARY_SETUP),
        0x00813D04,
        link=True,
    )
    + ppc_branch(
        BAP14_PRESERVE_AUTH_CAVE_VA
        + len(BAP14_PROFILE_UPDATE_CAVE_PREFIX)
        + len(BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP)
        + len(BAP14_SELECTED_TUPLE_SEED_STORE_SETUP)
        + len(BAP14_SELECTED_TUPLE_SECONDARY_SETUP)
        + 4
        + len(BAP14_SELECTED_TUPLE_PRIMARY_SETUP)
        + 4,
        0x0051CBF4,
    )
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW)
           - len(BAP14_PROFILE_UPDATE_CAVE_PREFIX)
           - len(BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP)
           - len(BAP14_SELECTED_TUPLE_SEED_STORE_SETUP)
           - len(BAP14_SELECTED_TUPLE_SECONDARY_SETUP)
           - 4
           - len(BAP14_SELECTED_TUPLE_PRIMARY_SETUP)
           - 4
           - 4)
    )
)
_BAP14_SELECTED_TUPLE_BAD_SECONDARY_CALL_VA = (
    BAP14_PRESERVE_AUTH_CAVE_VA
    + len(BAP14_PROFILE_UPDATE_CAVE_PREFIX)
    + len(BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP)
    + len(BAP14_SELECTED_TUPLE_SEED_STORE_SETUP)
)
_BAP14_SELECTED_TUPLE_BAD_PRIMARY_SETUP_VA = _BAP14_SELECTED_TUPLE_BAD_SECONDARY_CALL_VA + 4
_BAP14_SELECTED_TUPLE_BAD_PRIMARY_CALL_VA = (
    _BAP14_SELECTED_TUPLE_BAD_PRIMARY_SETUP_VA
    + len(BAP14_SELECTED_TUPLE_PRIMARY_SETUP)
)
_BAP14_SELECTED_TUPLE_BAD_RETURN_VA = _BAP14_SELECTED_TUPLE_BAD_PRIMARY_CALL_VA + 4
BAP14_SELECTED_TUPLE_SEED_BAD_CAVE_OLD = (
    BAP14_PROFILE_UPDATE_CAVE_PREFIX
    + BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP
    + BAP14_SELECTED_TUPLE_SEED_STORE_SETUP
    + ppc_branch(_BAP14_SELECTED_TUPLE_BAD_SECONDARY_CALL_VA, 0x00813D04, link=True)
    + BAP14_SELECTED_TUPLE_PRIMARY_SETUP
    + ppc_branch(_BAP14_SELECTED_TUPLE_BAD_PRIMARY_CALL_VA, 0x00813D04, link=True)
    + ppc_branch(_BAP14_SELECTED_TUPLE_BAD_RETURN_VA, 0x0051CBF4)
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_CAVE_PREFIX)
           - len(BAP14_SELECTED_TUPLE_HARDCODED_HANDLE_SETUP)
           - len(BAP14_SELECTED_TUPLE_SEED_STORE_SETUP)
           - 4
           - len(BAP14_SELECTED_TUPLE_PRIMARY_SETUP)
           - 4
           - 4)
    )
)
BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_EMPTY = b"\x00" * len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW)
BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_PRESERVE = (
    BAP14_PRESERVE_AUTH_CAVE_NEW
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW) - len(BAP14_PRESERVE_AUTH_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_PRIMARY = (
    BAP14_PROFILE_UPDATE_CAVE_NEW
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_BOTH = (
    BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_EMPTY = b"\x00" * len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_SELECTED = (
    BAP14_SELECTED_TUPLE_SEED_CAVE_NEW
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW) - len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_PRESERVE = (
    BAP14_PRESERVE_AUTH_CAVE_NEW
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW) - len(BAP14_PRESERVE_AUTH_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_PRIMARY = (
    BAP14_PROFILE_UPDATE_CAVE_NEW
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_BOTH = (
    BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW)))
)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_BAD = (
    BAP14_SELECTED_TUPLE_SEED_BAD_CAVE_OLD
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW) - len(BAP14_SELECTED_TUPLE_SEED_BAD_CAVE_OLD)))
)
BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_HARDCODED = (
    BAP14_SELECTED_TUPLE_SEED_HARDCODED_CAVE_OLD
    + (b"\x00" * (len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW) - len(BAP14_SELECTED_TUPLE_SEED_HARDCODED_CAVE_OLD)))
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_EMPTY = (
    b"\x00" * len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW)
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_TYPE4_BIND = (
    BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW) - len(BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW))
    )
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_SELECTED = (
    BAP14_SELECTED_TUPLE_SEED_CAVE_NEW
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW) - len(BAP14_SELECTED_TUPLE_SEED_CAVE_NEW))
    )
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_PRESERVE = (
    BAP14_PRESERVE_AUTH_CAVE_NEW
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW) - len(BAP14_PRESERVE_AUTH_CAVE_NEW))
    )
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_PRIMARY = (
    BAP14_PROFILE_UPDATE_CAVE_NEW
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_CAVE_NEW))
    )
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_BOTH = (
    BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW) - len(BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW))
    )
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_BAD = (
    BAP14_SELECTED_TUPLE_SEED_BAD_CAVE_OLD
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW) - len(BAP14_SELECTED_TUPLE_SEED_BAD_CAVE_OLD))
    )
)
BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_HARDCODED = (
    BAP14_SELECTED_TUPLE_SEED_HARDCODED_CAVE_OLD
    + (
        b"\x00"
        * (len(BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW) - len(BAP14_SELECTED_TUPLE_SEED_HARDCODED_CAVE_OLD))
    )
)
BAP12D_RAW_1E_TRAMPOLINE_VA = 0x0051CA78
BAP12D_RAW_1E_TRAMPOLINE_OLD = bytes.fromhex(
    "7c0802a6"  # mflr r0
    "48769349"  # bl prologue/helper
    "f821ff11"  # stdu r1,-0xf0(r1)
    "f8010100"  # std r0,0x100(r1)
    "60ff0000"  # ori r31,r7,0
)
BAP12D_RAW_1E_TRAMPOLINE_NEW = bytes.fromhex(
    "60e40000"  # mr r4,r7; raw callback wants parsed payload in r4
    "38600000"  # li r3,0
    "4830bef5"  # bl 0x00828974
    "38600001"  # li r3,1
    "4e800020"  # blr
)
BAP12D_DIRECT_1E_TRAMPOLINE_OLD = bytes.fromhex(
    "7c0802a6"  # mflr r0
    "48769349"  # bl prologue/helper
    "f821ff11"  # stdu r1,-0xf0(r1)
    "f8010100"  # std r0,0x100(r1)
    "60ff0000"  # ori r31,r7,0
    "38600012"  # li r3,0x12
    "39600000"  # li r11,0
)
BAP12D_DIRECT_1E_TRAMPOLINE_NEW = bytes.fromhex(
    "38c70010"  # addi r6,r7,0x10; token/data pointer
    "38600000"  # li r3,0; account index
    "38800000"  # li r4,0; private selector
    "38a00000"  # li r5,0; current selector
    "4bde8845"  # bl 0x003052cc
    "38600001"  # li r3,1
    "4e800020"  # blr
)
RAW_1E_MARKER_1_BRANCH_VA = 0x00305128
RAW_1E_MARKER_1_BRANCH_OLD = bytes.fromhex("40820024")  # bne 0x0030514c
RAW_1E_MARKER_1_BRANCH_NEW = bytes.fromhex("4821796c")  # b marker cave 1
RAW_1E_MARKER_2_BRANCH_VA = 0x0030513C
RAW_1E_MARKER_2_BRANCH_OLD = bytes.fromhex("41820010")  # beq 0x0030514c
RAW_1E_MARKER_2_BRANCH_NEW = bytes.fromhex("48217970")  # b marker cave 2
RAW_1E_MARKER_3_BRANCH_VA = 0x0030515C
RAW_1E_MARKER_3_BRANCH_OLD = bytes.fromhex("41820158")  # beq 0x003052b4
RAW_1E_MARKER_3_BRANCH_NEW = bytes.fromhex("4821796c")  # b marker cave 3
RAW_1E_MARKER_4_BRANCH_VA = 0x00305190
RAW_1E_MARKER_4_BRANCH_OLD = bytes.fromhex("41820114")  # beq 0x003052a4
RAW_1E_MARKER_4_BRANCH_NEW = bytes.fromhex("48217954")  # b marker cave 4
RAW_1E_MARKER_5_STORE_VA = 0x00305298
RAW_1E_MARKER_5_STORE_OLD = bytes.fromhex("91e308e0")  # stw r15,0x8e0(r3)
RAW_1E_MARKER_5_STORE_NEW = bytes.fromhex("48217868")  # b marker cave 5
RAW_1E_MARKER_CAVE_VA = 0x0051CA94
RAW_1E_MARKER_BASE_VA = 0x01A72B60
RAW_1E_MARKER_CAVE_OLD = bytes.fromhex(
    "7c6903a6319f001a813f0068616a0000811f006c80df007080bf0074809f"
    "0078807f007c7ceb60147fcbf8147fab081478e700207bbd0020316b0002"
    "8bde001a7d6b07b488e700019bdd00ac98fd00ad4200ffd463fe00009121"
    "0084615f0000910100887c7d07b490c1008c90a100909081009493e10080"
    "4bd6fc113181008431610098"
)
RAW_1E_MARKER_CAVE_NEW = bytes.fromhex(
    "3d6001a7"  # cave 1: lis r11,0x1a7
    "39400001"  # li r10,1
    "914b2b60"  # stw r10,0x2b60(r11)
    "40820008"  # bne local taken stub
    "4bde8688"  # b 0x0030512c
    "4bde86a4"  # b 0x0030514c
    "3d6001a7"  # cave 2: lis r11,0x1a7
    "39400002"  # li r10,2
    "914b2b60"  # stw r10,0x2b60(r11)
    "91eb2b64"  # stw r15,0x2b64(r11)
    "41820008"  # beq local taken stub
    "4bde8680"  # b 0x00305140
    "4bde8688"  # b 0x0030514c
    "3d6001a7"  # cave 3: lis r11,0x1a7
    "39400003"  # li r10,3
    "914b2b60"  # stw r10,0x2b60(r11)
    "93cb2b68"  # stw r30,0x2b68(r11)
    "41820008"  # beq local taken stub
    "4bde8684"  # b 0x00305160
    "4bde87d4"  # b 0x003052b4
    "3d6001a7"  # cave 4: lis r11,0x1a7
    "39400004"  # li r10,4
    "914b2b60"  # stw r10,0x2b60(r11)
    "906b2b6c"  # stw r3,0x2b6c(r11)
    "41820008"  # beq local taken stub
    "4bde869c"  # b 0x00305194
    "4bde87a8"  # b 0x003052a4
    "91e308e0"  # cave 5: original stw r15,0x8e0(r3)
    "3d6001a7"  # lis r11,0x1a7
    "39400005"  # li r10,5
    "914b2b60"  # stw r10,0x2b60(r11)
    "91eb2b70"  # stw r15,0x2b70(r11)
    "4bde8788"  # b 0x0030529c
)
PROFILE_BIND_MARKER_BASE_VA = 0x01A72BA0
PROFILE_BIND_MARKER_CAVE_VA = 0x00F2D240
PROFILE_BIND_MARKER_BRANCH_1_NEW = ppc_branch(
    RAW_1E_MARKER_1_BRANCH_VA,
    PROFILE_BIND_MARKER_CAVE_VA,
)
PROFILE_BIND_MARKER_BRANCH_2_NEW = ppc_branch(
    RAW_1E_MARKER_2_BRANCH_VA,
    PROFILE_BIND_MARKER_CAVE_VA + 0x18,
)
PROFILE_BIND_MARKER_BRANCH_3_NEW = ppc_branch(
    RAW_1E_MARKER_3_BRANCH_VA,
    PROFILE_BIND_MARKER_CAVE_VA + 0x34,
)
PROFILE_BIND_MARKER_BRANCH_4_NEW = ppc_branch(
    RAW_1E_MARKER_4_BRANCH_VA,
    PROFILE_BIND_MARKER_CAVE_VA + 0x50,
)
PROFILE_BIND_MARKER_STORE_NEW = ppc_branch(
    RAW_1E_MARKER_5_STORE_VA,
    PROFILE_BIND_MARKER_CAVE_VA + 0x6C,
)
PROFILE_BIND_MARKER_CAVE_NEW = (
    bytes.fromhex(
        "3d6001a7"  # cave 1: lis r11,0x1a7
        "39400001"  # li r10,1
        "914b2ba0"  # stw r10,0x2ba0(r11)
        "40820008"  # bne local taken stub
    )
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x10, 0x0030512C)
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x14, 0x0030514C)
    + bytes.fromhex(
        "3d6001a7"  # cave 2: lis r11,0x1a7
        "39400002"  # li r10,2
        "914b2ba0"  # stw r10,0x2ba0(r11)
        "91eb2ba4"  # stw r15,0x2ba4(r11)
        "41820008"  # beq local taken stub
    )
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x2C, 0x00305140)
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x30, 0x0030514C)
    + bytes.fromhex(
        "3d6001a7"  # cave 3: lis r11,0x1a7
        "39400003"  # li r10,3
        "914b2ba0"  # stw r10,0x2ba0(r11)
        "93cb2ba8"  # stw r30,0x2ba8(r11)
        "41820008"  # beq local taken stub
    )
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x48, 0x00305160)
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x4C, 0x003052B4)
    + bytes.fromhex(
        "3d6001a7"  # cave 4: lis r11,0x1a7
        "39400004"  # li r10,4
        "914b2ba0"  # stw r10,0x2ba0(r11)
        "906b2bac"  # stw r3,0x2bac(r11)
        "41820008"  # beq local taken stub
    )
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x64, 0x00305194)
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x68, 0x003052A4)
    + bytes.fromhex(
        "91e308e0"  # cave 5: original stw r15,0x8e0(r3)
        "3d6001a7"  # lis r11,0x1a7
        "39400005"  # li r10,5
        "914b2ba0"  # stw r10,0x2ba0(r11)
        "91eb2bb0"  # stw r15,0x2bb0(r11)
        "906b2bb4"  # stw r3,0x2bb4(r11)
    )
    + ppc_branch(PROFILE_BIND_MARKER_CAVE_VA + 0x84, 0x0030529C)
)
PROFILE_BIND_MARKER_CAVE_OLD = b"\x00" * len(PROFILE_BIND_MARKER_CAVE_NEW)
PROFILE_UPDATE_EARLY_MARKER_VA = 0x00317E2C
PROFILE_UPDATE_EARLY_MARKER_OLD = bytes.fromhex("7c1c2800")  # cmpw r28,r5
PROFILE_UPDATE_EARLY_MARKER_CAVE_VA = 0x00F2D260
PROFILE_UPDATE_MARKER_BASE_VA = 0x01A72BA0
PROFILE_UPDATE_EARLY_MARKER_NEW = ppc_branch(
    PROFILE_UPDATE_EARLY_MARKER_VA,
    PROFILE_UPDATE_EARLY_MARKER_CAVE_VA,
)
PROFILE_UPDATE_EARLY_MARKER_CAVE_NEW = (
    bytes.fromhex(
        "3d6001a7"  # lis r11,0x1a7
        "938b2ba0"  # stw r28,0x2ba0(r11); profile pointer argument
        "90ab2ba4"  # stw r5,0x2ba4(r11); computed slot-0 profile pointer
        "90cb2ba8"  # stw r6,0x2ba8(r11); profile/global table
        "908b2bac"  # stw r4,0x2bac(r11); selected profile/global base
        "7c1c2800"  # original cmpw r28,r5
    )
    + ppc_branch(PROFILE_UPDATE_EARLY_MARKER_CAVE_VA + 0x18, 0x00317E30)
)
PROFILE_UPDATE_EARLY_MARKER_CAVE_OLD = b"\x00" * len(PROFILE_UPDATE_EARLY_MARKER_CAVE_NEW)
PROFILE_UPDATE_STATE_MARKER_VA = 0x00317EB4
PROFILE_UPDATE_STATE_MARKER_OLD = bytes.fromhex("2c1f0006")  # cmpwi r31,6
PROFILE_UPDATE_STATE_MARKER_CAVE_VA = 0x00F2D280
PROFILE_UPDATE_STATE_MARKER_NEW = ppc_branch(
    PROFILE_UPDATE_STATE_MARKER_VA,
    PROFILE_UPDATE_STATE_MARKER_CAVE_VA,
)
PROFILE_UPDATE_STATE_MARKER_CAVE_NEW = (
    bytes.fromhex(
        "3d6001a7"  # lis r11,0x1a7
        "93eb2bb0"  # stw r31,0x2bb0(r11); account/profile state helper return
        "93cb2bb4"  # stw r30,0x2bb4(r11); selected/profile pointer helper return
        "938b2bb8"  # stw r28,0x2bb8(r11); profile pointer argument
        "93ab2bbc"  # stw r29,0x2bbc(r11); profile+0x66e8 scratch pointer
        "2c1f0006"  # original cmpwi r31,6
    )
    + ppc_branch(PROFILE_UPDATE_STATE_MARKER_CAVE_VA + 0x18, 0x00317EB8)
)
PROFILE_UPDATE_STATE_MARKER_CAVE_OLD = b"\x00" * len(PROFILE_UPDATE_STATE_MARKER_CAVE_NEW)
RAW_1D_STATE_GUARD_BRANCH_VA = 0x00303F40
RAW_1D_STATE_GUARD_BRANCH_OLD = bytes.fromhex("41820010")  # beq skip account_record+0x8a0 write
RAW_1D_STATE_GUARD_BRANCH_NEW = bytes.fromhex("60000000")  # nop
POST_BAP_UI_WAIT1_ASSIGN_VA = 0x0032E6EC
POST_BAP_UI_WAIT1_ASSIGN_OLD = bytes.fromhex("38600001")  # li r3,1
POST_BAP_UI_WAIT1_ASSIGN_NEW = bytes.fromhex("38600002")  # li r3,2
POST_BAP_UI_WAIT3_ASSIGN_VA = 0x0032E710
POST_BAP_UI_WAIT3_ASSIGN_OLD = bytes.fromhex("38600003")  # li r3,3
POST_BAP_UI_WAIT3_ASSIGN_NEW = bytes.fromhex("38600004")  # li r3,4
POST_BAP_UI_WAIT5_ASSIGN_VA = 0x0032E738
POST_BAP_UI_WAIT5_ASSIGN_OLD = bytes.fromhex("38600005")  # li r3,5
POST_BAP_UI_WAIT5_ASSIGN_NEW = bytes.fromhex("38600006")  # li r3,6
STAGE22_READY_BRANCH_VA = 0x0032F830
STAGE22_READY_BRANCH_OLD = bytes.fromhex("40820030")  # bne wait for readiness code 6
STAGE22_READY_BRANCH_NEW = bytes.fromhex("60000000")  # nop; treat readiness code as satisfied
STAGE22_EARLY_GATE_BRANCH_VA = 0x0032F788
STAGE22_EARLY_GATE_BRANCH_OLD = bytes.fromhex("408200d8")  # bne return while external gate is busy
STAGE22_EARLY_GATE_BRANCH_NEW = bytes.fromhex("60000000")  # nop; continue into local state machine
STAGE22_STATUS_BRANCH_VA = 0x0032F854
STAGE22_STATUS_BRANCH_OLD = bytes.fromhex("4082000c")  # bne return unless status is 5/6
STAGE22_STATUS_BRANCH_NEW = bytes.fromhex("60000000")  # nop; fall through to stage-23 transition
STAGE24_UI_UPDATE_CALL_VA = 0x00330C3C
STAGE24_UI_UPDATE_CALL_OLD = bytes.fromhex("489f5e05")  # bl UI mask/update synchronizer
STAGE24_UI_UPDATE_CALL_NEW = bytes.fromhex("60000000")  # nop
STAGE24_UI_UPDATE_CALL_RESTORE_OLD = STAGE24_UI_UPDATE_CALL_NEW
STAGE24_UI_UPDATE_CALL_RESTORE_NEW = STAGE24_UI_UPDATE_CALL_OLD
STAGE24_UI_MASK_WAIT_BRANCH_VA = 0x00330C4C
STAGE24_UI_MASK_WAIT_BRANCH_OLD = bytes.fromhex("41820010")  # beq transition when current mask matches desired
STAGE24_UI_MASK_WAIT_BRANCH_NEW = bytes.fromhex("48000010")  # always take original transition path
STAGE24_UI_MASK_WAIT_RESTORE_OLD = STAGE24_UI_MASK_WAIT_BRANCH_NEW
STAGE24_UI_MASK_WAIT_RESTORE_NEW = STAGE24_UI_MASK_WAIT_BRANCH_OLD
STAGE24_UI_TARGET_SIGNEXT_VA = 0x00330C64
STAGE24_UI_TARGET_SIGNEXT_OLD = bytes.fromhex("7c6307b4")  # extsw r3,r3
STAGE24_UI_TARGET_SIGNEXT_NEW = bytes.fromhex("2c030004")  # cmpwi r3,4
STAGE24_UI_TARGET_SIGNEXT_RESTORE_OLD = STAGE24_UI_TARGET_SIGNEXT_NEW
STAGE24_UI_TARGET_SIGNEXT_RESTORE_NEW = STAGE24_UI_TARGET_SIGNEXT_OLD
STAGE24_UI_PARAM_SIGNEXT_VA = 0x00330C68
STAGE24_UI_PARAM_SIGNEXT_OLD = bytes.fromhex("7c8407b4")  # extsw r4,r4
STAGE24_UI_PARAM_SIGNEXT_NEW = bytes.fromhex("40810010")  # ble skip transition if target is -1..4
STAGE24_UI_PARAM_SIGNEXT_RESTORE_OLD = STAGE24_UI_PARAM_SIGNEXT_NEW
STAGE24_UI_PARAM_SIGNEXT_RESTORE_NEW = STAGE24_UI_PARAM_SIGNEXT_OLD
STAGE24_PARAM39_MASK_WAIT_CAVE_VA = 0x012724E0
STAGE24_PARAM39_MASK_WAIT_BRANCH_NEW = ppc_branch(
    STAGE24_UI_MASK_WAIT_BRANCH_VA,
    STAGE24_PARAM39_MASK_WAIT_CAVE_VA,
)
STAGE24_PARAM39_MASK_WAIT_CAVE_NEW = (
    ppc_lwz(5, 31, 0x494)  # constructor/current parameter
    + bytes.fromhex("2c050039")  # cmpwi r5,0x39
    + ppc_beq(STAGE24_PARAM39_MASK_WAIT_CAVE_VA + 0x08, STAGE24_PARAM39_MASK_WAIT_CAVE_VA + 0x10)
    + ppc_branch(STAGE24_PARAM39_MASK_WAIT_CAVE_VA + 0x0C, 0x00330C5C)
    + bytes.fromhex("e87f0480")  # ld r3,0x480(r31)
    + bytes.fromhex("e89f0470")  # ld r4,0x470(r31)
    + bytes.fromhex("7c232000")  # cmpd r3,r4
    + ppc_beq(STAGE24_PARAM39_MASK_WAIT_CAVE_VA + 0x1C, STAGE24_PARAM39_MASK_WAIT_CAVE_VA + 0x24)
    + ppc_branch(STAGE24_PARAM39_MASK_WAIT_CAVE_VA + 0x20, 0x00330C50)
    + ppc_branch(STAGE24_PARAM39_MASK_WAIT_CAVE_VA + 0x24, 0x00330C5C)
)
STAGE24_PARAM39_MASK_WAIT_CAVE_OLD = b"\x00" * len(STAGE24_PARAM39_MASK_WAIT_CAVE_NEW)
STAGE24_PARAM39_ROOT_MASK_BITS_VA = 0x00330C40
STAGE24_PARAM39_ROOT_MASK_BITS_OLD = bytes.fromhex("e87f0480")  # ld r3,0x480(r31)
STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA = 0x01272520
STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA = 0x01A73180
STAGE24_PARAM39_ROOT_MASK_BITS_BRANCH_NEW = ppc_branch(
    STAGE24_PARAM39_ROOT_MASK_BITS_VA,
    STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA,
)
def stage24_param39_mask_bits_cave(tag: int, low_mask: int, high_mask: int = 0) -> bytes:
    body = (
        ppc_lwz(5, 31, 0x494)  # constructor/current parameter
        + bytes.fromhex("2c050039")  # cmpwi r5,0x39
        + ppc_beq(
            STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA + 0x08,
            STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA + 0x14,
        )
        + bytes.fromhex("e87f0480")  # ld r3,0x480(r31)
        + ppc_branch(STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA + 0x10, 0x00330C44)
        + ppc_marker_header(STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA, tag)
        + bytes.fromhex("e87f0480")  # ld r3,0x480(r31)
        + bytes.fromhex("e89f0470")  # ld r4,0x470(r31)
        + ppc_std(3, 11, (STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA + 0x08) & 0xFFFF)
        + ppc_std(4, 11, (STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA + 0x10) & 0xFFFF)
    )
    if high_mask:
        body += ppc_oris(3, 3, high_mask)
    if low_mask:
        body += ppc_ori(3, 3, low_mask)
    body += (
        ppc_std(3, 31, 0x480)
        + ppc_li(10, tag + 1)
        + ppc_stw(10, 11, STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA & 0xFFFF)
        + ppc_std(3, 11, (STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA + 0x18) & 0xFFFF)
    )
    return body + ppc_branch(
        STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA + len(body),
        0x00330C44,
    )


STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_NEW = stage24_param39_mask_bits_cave(0x2440, 0x4208)
STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_OLD = b"\x00" * len(
    STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_NEW
)
STAGE24_PARAM39_BLOCKER_MASK_BITS_CAVE_NEW = stage24_param39_mask_bits_cave(
    0x2450,
    0x4228,  # bits 3, 5, 9, and 14
    0x2000,  # bit 29
)
STAGE24_PARAM39_BLOCKER_MASK_BITS_CAVE_OLD = b"\x00" * len(
    STAGE24_PARAM39_BLOCKER_MASK_BITS_CAVE_NEW
)
STAGE24_PARAM0_CONSTRUCTOR_TABLE_VA = 0x011EB540
STAGE24_PARAM0_CONSTRUCTOR_TABLE_OLD = bytes.fromhex("003300d8")  # param 0 handler sets wait bits 4|2
STAGE24_PARAM0_CONSTRUCTOR_TABLE_NEW = bytes.fromhex("003300f0")  # skip those wait-bit stores
STAGE24_PARAM5_CONSTRUCTOR_TABLE_VA = 0x011EB554
STAGE24_PARAM5_CONSTRUCTOR_TABLE_OLD = bytes.fromhex("003300d8")  # param 5 handler sets wait bits 4|2
STAGE24_PARAM5_CONSTRUCTOR_TABLE_NEW = bytes.fromhex("003300f0")  # skip those wait-bit stores
STAGE25_HANDOFF_STAGE_VA = 0x003360A0
STAGE25_HANDOFF_STAGE_OLD = bytes.fromhex("3860001a")  # li r3,0x1a
STAGE25_HANDOFF_STAGE_NEW = bytes.fromhex("3860001b")  # li r3,0x1b
STAGE25_HANDOFF_STAGE_RESTORE_OLD = STAGE25_HANDOFF_STAGE_NEW
STAGE25_HANDOFF_STAGE_RESTORE_NEW = STAGE25_HANDOFF_STAGE_OLD
STAGE26_PROFILE_GATE_BRANCH_VA = 0x003355BC
STAGE26_PROFILE_GATE_BRANCH_OLD = bytes.fromhex("40820828")  # bne return while profile/global gate is busy
STAGE26_PROFILE_GATE_BRANCH_NEW = bytes.fromhex("60000000")  # nop; continue into stage-26 profile flow
STAGE27_MASK_UPDATE_CALL_VA = 0x00333410
STAGE27_MASK_UPDATE_CALL_OLD = bytes.fromhex("489f3f39")  # bl UI/mask updater
STAGE27_MASK_UPDATE_CALL_NEW = bytes.fromhex("60000000")  # nop
STAGE27_MASK_WAIT_BRANCH_VA = 0x00333420
STAGE27_MASK_WAIT_BRANCH_OLD = bytes.fromhex("41820010")  # beq transition path when masks match
STAGE27_MASK_WAIT_BRANCH_NEW = bytes.fromhex("48000010")  # always take transition path
STAGE27_READY_HANDOFF_BRANCH_VA = 0x00333450
STAGE27_READY_HANDOFF_BRANCH_OLD = bytes.fromhex("40820010")  # bne handoff when FUN_00318ed8(1,7) succeeds
STAGE27_READY_HANDOFF_BRANCH_NEW = bytes.fromhex("48000010")  # force handoff instead of parking with +0xdc=2
STAGE34_TIMER_WAIT_BRANCH_VA = 0x003296B8
STAGE34_TIMER_WAIT_BRANCH_OLD = bytes.fromhex("41810014")  # bgt countdown path while stage-34 timer is positive
STAGE34_TIMER_WAIT_BRANCH_NEW = bytes.fromhex("48000044")  # jump to existing FUN_00320ba8(0x23) handoff
STAGE28_FINAL_GATE_BRANCH_VA = 0x00334B14
STAGE28_FINAL_GATE_BRANCH_OLD = bytes.fromhex("41820014")  # beq second state-0x23 check
STAGE28_FINAL_GATE_BRANCH_NEW = bytes.fromhex("4800001c")  # jump directly to stage-29 transition
STAGE29_ASYNC_WAIT_BRANCH_VA = 0x00332F40
STAGE29_ASYNC_WAIT_BRANCH_OLD = bytes.fromhex("41820034")  # beq continue when wait is inactive
STAGE29_ASYNC_WAIT_BRANCH_NEW = bytes.fromhex("48000034")  # always continue past local async/UI wait
STAGE29_FORCE_STAGE30_BRANCH_VA = STAGE29_ASYNC_WAIT_BRANCH_VA
STAGE29_FORCE_STAGE30_BRANCH_OLD = STAGE29_ASYNC_WAIT_BRANCH_OLD
STAGE29_FORCE_STAGE30_BRANCH_NEW = bytes.fromhex("4800023c")  # jump to FUN_00320ba8(0x1e)
STAGE30_SUPPRESS_ERROR_LOOP_BRANCH_VA = 0x00336600
STAGE30_SUPPRESS_ERROR_LOOP_BRANCH_OLD = bytes.fromhex("41860010")  # beq cr1, return when no work/failure flag is set
STAGE30_SUPPRESS_ERROR_LOOP_BRANCH_NEW = bytes.fromhex("48000010")  # always return instead of FUN_00320bd0(0x18,0x36)
STAGE30_FORCE_STAGE31_ON_ACCOUNT_MISS_VA = 0x00336328
STAGE30_FORCE_STAGE31_ON_ACCOUNT_MISS_OLD = bytes.fromhex(
    "3ba00001"  # li r29,1
    "807f0030"  # lwz r3,0x30(r31)
    "2c030001"  # cmpwi r3,1
)
STAGE30_FORCE_STAGE31_ON_ACCOUNT_MISS_NEW = bytes.fromhex(
    "38600003"  # li r3,3
    "907f0030"  # stw r3,0x30(r31)
    "480002b4"  # b stage-30 final state check
)
STAGE32_FORCE_STAGE33_BRANCH_VA = 0x00333D14
STAGE32_FORCE_STAGE33_BRANCH_OLD = bytes.fromhex("4182001c")  # beq continue when slot-0 activity state is 0x23
STAGE32_FORCE_STAGE33_BRANCH_NEW = bytes.fromhex("48000084")  # jump to the original stage-33 transition block
STAGE32_FORCE_SUCCESS_WAIT_BRANCH_VA = STAGE32_FORCE_STAGE33_BRANCH_VA
STAGE32_FORCE_SUCCESS_WAIT_BRANCH_OLD = STAGE32_FORCE_STAGE33_BRANCH_OLD
STAGE32_FORCE_SUCCESS_WAIT_BRANCH_NEW = bytes.fromhex("48000064")  # jump to original stage-32 wait/finalize block
STAGE32_FINAL_WAIT_BRANCH_VA = 0x00333D94
STAGE32_FINAL_WAIT_BRANCH_OLD = bytes.fromhex("40820010")  # bne stay in stage 32 until async/update counter matches
STAGE32_FINAL_WAIT_BRANCH_NEW = bytes.fromhex("60000000")  # fall through to the existing stage-33 transition after one update call
STAGE33_FORCE_STAGE29_TICK_VA = 0x003348A8
STAGE33_FORCE_STAGE29_TICK_OLD = bytes.fromhex("38600000")  # li r3,0 before stage-33 tick reads local profile state
STAGE33_FORCE_STAGE29_TICK_NEW = bytes.fromhex("48000288")  # jump to existing FUN_00320ba8(0x1d) transition block
STAGE33_ASYNC_WAIT_BRANCH_VA = 0x00328200
STAGE33_ASYNC_WAIT_BRANCH_OLD = bytes.fromhex("4082000c")  # bne return until +0x148 reaches +0x138
STAGE33_ASYNC_WAIT_BRANCH_NEW = bytes.fromhex("60000000")  # fall through to FUN_00320ba8(0x22)
PROFILE_WRAPPER_STATE_GATE_VA = 0x00317544
PROFILE_WRAPPER_STATE_GATE_OLD = bytes.fromhex("80857eb8")  # lwz r4,0x7eb8(r5)
PROFILE_WRAPPER_STATE_GATE_NEW = bytes.fromhex("4800002c")  # jump to return profile+0x63b0
PROFILE_READY_CHECK_VA = 0x003170E8
PROFILE_READY_CHECK_OLD = bytes.fromhex("3ca0018f38c00000")  # FUN_003170e8 prologue/body start
PROFILE_HELPER_VALID_FLAG_VA = 0x0080F2F8
PROFILE_HELPER_VALID_FLAG_OLD = bytes.fromhex("886300d0546307fe")  # lbz r3,0xd0(r3); rlwinm r3,r3,0,31,31
PROFILE_HELPER_STATE_READY_VA = 0x0080F304
PROFILE_HELPER_STATE_READY_OLD = bytes.fromhex("6064000038600000")  # mr r4,r3; li r3,0
PROFILE_HELPER_ALT_READY_VA = 0x0080F470
PROFILE_HELPER_ALT_READY_OLD = bytes.fromhex("6065000038600000")  # mr r5,r3; li r3,0
PROFILE_READY_HELPER_NEW = bytes.fromhex("386000014e800020")  # li r3,1; blr
ACTIVITY_SETTER_PROFILE_GATE_BRANCH_VA = 0x00320380
ACTIVITY_SETTER_PROFILE_GATE_BRANCH_OLD = bytes.fromhex("4182001c")  # beq return when FUN_003170e8(slot) is false
ACTIVITY_SETTER_PROFILE_GATE_BRANCH_NEW = bytes.fromhex("60000000")  # use wrapper even before profile_state is 6..9
STAGE35_EARLY_PROFILE_GATE_BRANCH_VA = 0x00329028
STAGE35_EARLY_PROFILE_GATE_BRANCH_OLD = bytes.fromhex("418201a8")  # beq return when FUN_003170e8(0) is false
STAGE35_EARLY_PROFILE_GATE_BRANCH_NEW = bytes.fromhex("60000000")  # continue into stage-35 activity checks
STAGE35_PROFILE_UPDATE_BUSY_BRANCH_VA = 0x00328E38
STAGE35_PROFILE_UPDATE_BUSY_BRANCH_OLD = bytes.fromhex("40820124")  # bne return when FUN_00318480() reports busy
STAGE35_PROFILE_UPDATE_BUSY_BRANCH_NEW = bytes.fromhex("60000000")  # continue into profile update helper
STAGE35_PROFILE_UPDATE_STATE_BRANCH_VA = 0x00328E50
STAGE35_PROFILE_UPDATE_STATE_BRANCH_OLD = bytes.fromhex("4082010c")  # bne return unless slot-1 profile state is 6
STAGE35_PROFILE_UPDATE_STATE_BRANCH_NEW = bytes.fromhex("60000000")  # continue into profile update helper
STAGE35_PROFILE_UPDATE_FORCE_FINAL_VA = STAGE35_PROFILE_UPDATE_STATE_BRANCH_VA
STAGE35_PROFILE_UPDATE_FORCE_FINAL_OLD = STAGE35_PROFILE_UPDATE_STATE_BRANCH_OLD
STAGE35_PROFILE_UPDATE_FORCE_FINAL_NEW = ppc_branch(
    STAGE35_PROFILE_UPDATE_FORCE_FINAL_VA,
    0x00328F48,
)
STAGE35_FORCE_STATE3_SETUP_BRANCH_VA = 0x00329908
STAGE35_FORCE_STATE3_SETUP_BRANCH_OLD = bytes.fromhex("38600000")  # li r3,0 before stage-35 slot/account lookup
STAGE35_FORCE_STATE3_SETUP_BRANCH_NEW = bytes.fromhex("48000218")  # jump to existing state-3 setup path at 0x00329b20
STAGE35_ACTIVITY_HANDOFF_BRANCH_VA = 0x003291F8
STAGE35_ACTIVITY_HANDOFF_BRANCH_OLD = bytes.fromhex("4082001c")  # bne return unless FUN_00320438(0) == 0x1a
STAGE35_ACTIVITY_HANDOFF_BRANCH_NEW = bytes.fromhex("60000000")  # fall through to existing stage-24 handoff
STAGE35_SUPPRESS_ACTIVITY_HANDOFF_BRANCH_NEW = bytes.fromhex("4800001c")  # always skip existing stage-24 handoff
STAGE35_FORCE_ACTIVITY26_BRANCH_VA = 0x00329160
STAGE35_FORCE_ACTIVITY26_BRANCH_OLD = bytes.fromhex("41820070")  # beq end when frontend/activity condition is not ready
STAGE35_FORCE_ACTIVITY26_BRANCH_NEW = bytes.fromhex("48000050")  # jump to existing FUN_00320358(0,0x1a,5) block
STAGE35_FORCE_SELECTED_BLOCK_BRANCH_NEW = bytes.fromhex("48000010")  # jump to selected-data block at 0x00329170
STAGE35_FORCE_ACTIVITY26_STATE_ONLY_BRANCH_OLD = STAGE35_FORCE_ACTIVITY26_BRANCH_NEW
STAGE35_FORCE_ACTIVITY26_STATE_ONLY_BRANCH_NEW = bytes.fromhex("48000064")  # jump to existing FUN_003203a8(0,0x1a) block
STAGE35_ACTIVITY_GATE_RESTORE_NEW = STAGE35_FORCE_ACTIVITY26_BRANCH_OLD
STAGE35_STAGE24_PARAM_MOVE_VA = 0x00329204
STAGE35_STAGE24_PARAM_MOVE_OLD = bytes.fromhex("60640000")  # mr r4,r3; stage-24 param from FUN_00320c9c(0)
STAGE35_STAGE24_PARAM5_NEW = bytes.fromhex("38800005")  # li r4,5
STAGE35_CURRENT_SELECTION_HELPER_VA = 0x003254EC
STAGE35_CURRENT_SELECTION_HELPER_OLD = bytes.fromhex("7c0802a6489608d9f821ff71")
STAGE35_CURRENT_SELECTION_ID1_NEW = bytes.fromhex(
    "38800001"  # li r4,1
    "b0830000"  # sth r4,0(r3)
    "4e800020"  # blr
)
STAGE35_RENDER_MODE_READY_VA = 0x003055D8
STAGE35_RENDER_MODE_READY_OLD = bytes.fromhex("7c0802a6489807f1")
STAGE35_RENDER_MODE_READY_NEW = bytes.fromhex("386000014e800020")
STAGE35_RENDER_SEED_LIST_BRANCH_VA = 0x00329318
STAGE35_RENDER_SEED_LIST_BRANCH_OLD = bytes.fromhex("3b80ffff")  # li r28,-1 after FUN_00317288(1)
STAGE35_RENDER_SEED_LIST_CAVE_VA = 0x01213500
STAGE35_RENDER_SEED_LIST_BRANCH_NEW = ppc_branch(
    STAGE35_RENDER_SEED_LIST_BRANCH_VA,
    STAGE35_RENDER_SEED_LIST_CAVE_VA,
)
STAGE35_RENDER_SEED_LIST_DATA_WRITES = (
    ppc_stw(10, 31, 0x08)  # selected/list slot id: not -1
    + ppc_stw(11, 31, 0x10)  # selected/list index
    + ppc_stw(11, 31, 0x18)  # FUN_004cb108 validator field
    + ppc_stw(11, 31, 0x20)  # FUN_007fb700 selected slot
    + ppc_stw(11, 31, 0x2C)  # make FUN_00807afc(...,7,0) vacuously true
    + ppc_stw(10, 31, 0x3C)  # FUN_007fb700 active-mask bit 0
    + ppc_stw(11, 31, 0x5C)
    + ppc_stw(11, 31, 0x6C)
    + ppc_stw(11, 31, 0x128)  # clear per-slot bit 7 that blocks activity-ready
    + ppc_stw(10, 31, 0x1CF0)  # render-list count
    + ppc_stw(10, 31, 0x1CF4)  # render-list iterator mask bit 0
    + ppc_stw(11, 31, 0x1D04)
    + ppc_stw(11, 31, 0x1D08)
    + ppc_stw(11, 31, 0x1D0C)
    + ppc_stw(11, 31, 0x1D14)
    + ppc_std(11, 31, 0x1D40)
    + ppc_std(11, 31, 0x1D48)
    + ppc_std(11, 31, 0x1D50)
    + ppc_std(11, 31, 0x1D58)
    + ppc_std(11, 31, 0x1D60)
    + ppc_std(11, 31, 0x1D68)
    + ppc_stw(11, 31, 0x5D04)  # selected index mirror checked by render path
    + ppc_stw(11, 31, 0x5D14)  # FUN_007fb700 current slot mirror
)
STAGE35_RENDER_SEED_LIST_PREAMBLE = (
    STAGE35_RENDER_SEED_LIST_BRANCH_OLD
    + ppc_li(10, 1)
    + ppc_li(11, 0)
)
STAGE35_RENDER_SEED_LIST_REARM_WRITES = (
    ppc_std(10, 29, 0x58)  # descriptor pending bit for this render pass
    + ppc_std(11, 29, 0x60)  # descriptor completed mask
    + ppc_std(11, 29, 0x68)  # descriptor busy mask
    + ppc_li(4, 0)  # r4 already holds stage35+0x68; keep the in-flight test clear
)
STAGE35_RENDER_SEED_LIST_CAVE_BODY = (
    STAGE35_RENDER_SEED_LIST_PREAMBLE
    + STAGE35_RENDER_SEED_LIST_REARM_WRITES
    + STAGE35_RENDER_SEED_LIST_DATA_WRITES
)
STAGE35_RENDER_SEED_LIST_CAVE_NEW = (
    STAGE35_RENDER_SEED_LIST_CAVE_BODY
    + ppc_branch(
        STAGE35_RENDER_SEED_LIST_CAVE_VA + len(STAGE35_RENDER_SEED_LIST_CAVE_BODY),
        STAGE35_RENDER_SEED_LIST_BRANCH_VA + 4,
    )
)
STAGE35_RENDER_SEED_LIST_CAVE_OLD = b"\x00" * len(STAGE35_RENDER_SEED_LIST_CAVE_NEW)
STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_BODY = (
    STAGE35_RENDER_SEED_LIST_PREAMBLE
    + STAGE35_RENDER_SEED_LIST_DATA_WRITES
)
STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_NEW = (
    STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_BODY
    + ppc_branch(
        STAGE35_RENDER_SEED_LIST_CAVE_VA + len(STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_BODY),
        STAGE35_RENDER_SEED_LIST_BRANCH_VA + 4,
    )
)
STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_OLD = b"\x00" * len(
    STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_NEW
)
STAGE35_RENDER_SEED_QWORD_PATCHES = tuple(
    (
        STAGE35_RENDER_SEED_LIST_CAVE_VA
        + STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_NEW.find(ppc_std(11, 31, offset)),
        ppc_std(11, 31, offset),
        ppc_std(10, 31, offset),
        offset,
    )
    for offset in (0x1D40, 0x1D48, 0x1D50, 0x1D58, 0x1D60, 0x1D68)
)
STAGE35_RENDER_SEED_QWORD_PRESERVE_PATCHES = tuple(
    (va, old, PPC_NOP_WORD, offset) for va, old, _new, offset in STAGE35_RENDER_SEED_QWORD_PATCHES
)
FRONTEND_ATTACH_SESSION_GATE_VA = 0x00818C54
FRONTEND_ATTACH_SESSION_GATE_OLD = bytes.fromhex("4182024c")  # beq skip frontend attach work
FRONTEND_MODE7_STATE_GATE_VA = 0x00818D00
FRONTEND_MODE7_STATE_GATE_OLD = bytes.fromhex("40820068")  # bne skip unless frontend_mgr+4 == 1
FRONTEND_MODE7_CONTEXT_GATE_VA = 0x00818D0C
FRONTEND_MODE7_CONTEXT_GATE_OLD = bytes.fromhex("4182005c")  # beq skip unless frontend_mgr+0x44 exists
FRONTEND_MODE7_MANAGER_GATE_VA = 0x00818D20
FRONTEND_MODE7_MANAGER_GATE_OLD = bytes.fromhex("41820048")  # beq skip unless frontend_mgr+4 exists
FRONTEND_MODE7_ATTACHED_GATE_VA = 0x00818D2C
FRONTEND_MODE7_ATTACHED_GATE_OLD = bytes.fromhex("4082003c")  # bne skip if DAT_01a04c8b already set
FRONTEND_ATTACH_GATE_NEW = PPC_NOP_WORD
STAGE35_ACTIVITY_DETAIL_READY_VA = 0x00305608
STAGE35_ACTIVITY_DETAIL_READY_OLD = bytes.fromhex("7c0802a6489807bd")
STAGE35_ACTIVITY_DETAIL_READY_NEW = bytes.fromhex("386000014e800020")
STAGE35_BYTE_STATE_LOAD_VA = 0x0032989C
STAGE35_BYTE_STATE_LOAD_OLD = bytes.fromhex("807f0030")  # lwz r3,0x30(r31)
STAGE35_BYTE_STATE_LOAD_NEW = bytes.fromhex("887f0030")  # lbz r3,0x30(r31)
STAGE35_BYTE_STATE_STORE1_VA = 0x003298F4
STAGE35_BYTE_STATE_STORE2_VA = 0x003299A4
STAGE35_BYTE_STATE_STORE3_VA = 0x00329B2C
STAGE35_BYTE_STATE_STORE_OLD = bytes.fromhex("907f0030")  # stw r3,0x30(r31)
STAGE35_BYTE_STATE_STORE_NEW = bytes.fromhex("987f0030")  # stb r3,0x30(r31)
STAGE35_FLOW_MARKER_BASE_VA = 0x01A72B80
STAGE35_FLOW_MARKER_CAVE_VA = 0x00F2D240
STAGE35_MARKER_EARLY_PROFILE_GATE_VA = 0x00329028
STAGE35_MARKER_EARLY_PROFILE_GATE_OLD = STAGE35_EARLY_PROFILE_GATE_BRANCH_OLD
STAGE35_MARKER_EARLY_PROFILE_GATE_NEW = ppc_branch(
    STAGE35_MARKER_EARLY_PROFILE_GATE_VA,
    STAGE35_FLOW_MARKER_CAVE_VA,
)
STAGE35_MARKER_ACTIVITY_READY_GATE_VA = 0x00329160
STAGE35_MARKER_ACTIVITY_READY_GATE_OLD = STAGE35_FORCE_ACTIVITY26_BRANCH_OLD
STAGE35_MARKER_ACTIVITY_READY_GATE_NEW = ppc_branch(
    STAGE35_MARKER_ACTIVITY_READY_GATE_VA,
    STAGE35_FLOW_MARKER_CAVE_VA + 0x14,
)
STAGE35_MARKER_ACTIVITY_DETAIL_GATE_VA = 0x0032916C
STAGE35_MARKER_ACTIVITY_DETAIL_GATE_OLD = bytes.fromhex("41820058")  # beq return when FUN_00305608 is false
STAGE35_MARKER_ACTIVITY_DETAIL_GATE_NEW = ppc_branch(
    STAGE35_MARKER_ACTIVITY_DETAIL_GATE_VA,
    STAGE35_FLOW_MARKER_CAVE_VA + 0x28,
)
STAGE35_MARKER_PROFILE_WRAPPER_CALL_VA = 0x00329170
STAGE35_MARKER_PROFILE_WRAPPER_CALL_OLD = bytes.fromhex("38600000")  # li r3,0 before FUN_003174c8
STAGE35_MARKER_PROFILE_WRAPPER_CALL_NEW = ppc_branch(
    STAGE35_MARKER_PROFILE_WRAPPER_CALL_VA,
    STAGE35_FLOW_MARKER_CAVE_VA + 0x3C,
)
STAGE35_MARKER_SELECTED_DATA_RETURN_VA = 0x00329180
STAGE35_MARKER_SELECTED_DATA_RETURN_OLD = bytes.fromhex("607e0000")  # mr r30,r3 after FUN_00eb1cc8
STAGE35_MARKER_SELECTED_DATA_RETURN_NEW = ppc_branch(
    STAGE35_MARKER_SELECTED_DATA_RETURN_VA,
    STAGE35_FLOW_MARKER_CAVE_VA + 0x58,
)
STAGE35_MARKER_ACTIVITY_SETTER_VA = 0x003291B0
STAGE35_MARKER_ACTIVITY_SETTER_OLD = bytes.fromhex("38600000")  # li r3,0 before FUN_00320358
STAGE35_MARKER_ACTIVITY_SETTER_NEW = ppc_branch(
    STAGE35_MARKER_ACTIVITY_SETTER_VA,
    STAGE35_FLOW_MARKER_CAVE_VA + 0x70,
)
STAGE35_MARKER_STAGE24_TRANSITION_VA = 0x00329200
STAGE35_MARKER_STAGE24_TRANSITION_OLD = bytes.fromhex("4bff7a9d")  # bl FUN_00320c9c
STAGE35_MARKER_STAGE24_TRANSITION_NEW = ppc_branch(
    STAGE35_MARKER_STAGE24_TRANSITION_VA,
    STAGE35_FLOW_MARKER_CAVE_VA + 0x88,
)
STAGE35_FLOW_MARKER_CAVE_NEW = (
    bytes.fromhex(
        "3d6001a7"  # gate 1: lis r11,0x1a7
        "39403501"  # li r10,0x3501
        "914b2b80"  # stw r10,0x2b80(r11)
        "906b2b84"  # stw r3,0x2b84(r11)
    )
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x10, 0x0032902C)
    + bytes.fromhex(
        "3d6001a7"  # gate 2: lis r11,0x1a7
        "39403502"  # li r10,0x3502
        "914b2b80"  # stw r10,0x2b80(r11)
        "906b2b88"  # stw r3,0x2b88(r11)
    )
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x24, 0x00329164)
    + bytes.fromhex(
        "3d6001a7"  # gate 3: lis r11,0x1a7
        "39403503"  # li r10,0x3503
        "914b2b80"  # stw r10,0x2b80(r11)
        "906b2b8c"  # stw r3,0x2b8c(r11)
    )
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x38, 0x00329170)
    + bytes.fromhex("38600000")  # profile wrapper: li r3,0
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x40, 0x003174C8, link=True)
    + bytes.fromhex(
        "3d6001a7"  # lis r11,0x1a7
        "39403504"  # li r10,0x3504
        "914b2b80"  # stw r10,0x2b80(r11)
        "906b2b90"  # stw r3,0x2b90(r11)
    )
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x54, 0x00329178)
    + bytes.fromhex(
        "607e0000"  # selected data: mr r30,r3
        "3d6001a7"  # lis r11,0x1a7
        "39403505"  # li r10,0x3505
        "914b2b80"  # stw r10,0x2b80(r11)
        "906b2b94"  # stw r3,0x2b94(r11)
    )
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x6C, 0x00329184)
    + bytes.fromhex(
        "3d6001a7"  # activity setter: lis r11,0x1a7
        "39403506"  # li r10,0x3506
        "914b2b80"  # stw r10,0x2b80(r11)
        "914b2b98"  # stw r10,0x2b98(r11)
        "38600000"  # li r3,0
    )
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x84, 0x003291B4)
    + bytes.fromhex(
        "3d6001a7"  # stage-24 transition: lis r11,0x1a7
        "39403507"  # li r10,0x3507
        "914b2b80"  # stw r10,0x2b80(r11)
        "914b2b9c"  # stw r10,0x2b9c(r11)
    )
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x98, 0x00320C9C, link=True)
    + ppc_branch(STAGE35_FLOW_MARKER_CAVE_VA + 0x9C, 0x00329204)
)
STAGE35_FLOW_MARKER_CAVE_OLD = b"\x00" * len(STAGE35_FLOW_MARKER_CAVE_NEW)
STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA = 0x01A72BE0
STAGE35_SELECTED_LOOKUP_CAVE_VA = 0x00F2D2E4
STAGE35_SELECTED_ID_MARKER_VA = 0x00329918
STAGE35_SELECTED_ID_MARKER_OLD = bytes.fromhex("a3c30000")  # lhz r30,0(r3)
STAGE35_SELECTED_RECORD_MARKER_VA = 0x0032993C
STAGE35_SELECTED_RECORD_MARKER_OLD = bytes.fromhex("4beca149")  # bl FUN_001f3a84
STAGE35_SELECTED_RECORD_HASH_MARKER_VA = 0x00329950
STAGE35_SELECTED_RECORD_HASH_MARKER_OLD = bytes.fromhex("80c60028")  # lwz r6,0x28(r6)
STAGE35_SELECTED_HASH_LOOKUP_MARKER_VA = 0x0032995C
STAGE35_SELECTED_HASH_LOOKUP_MARKER_OLD = bytes.fromhex("80810074")  # lwz r4,0x74(r1)
STAGE35_SELECTED_ID_MARKER_NEW = ppc_branch(
    STAGE35_SELECTED_ID_MARKER_VA,
    STAGE35_SELECTED_LOOKUP_CAVE_VA,
)
STAGE35_SELECTED_RECORD_MARKER_NEW = ppc_branch(
    STAGE35_SELECTED_RECORD_MARKER_VA,
    STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x1C,
)
STAGE35_SELECTED_RECORD_HASH_MARKER_NEW = ppc_branch(
    STAGE35_SELECTED_RECORD_HASH_MARKER_VA,
    STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x44,
)
STAGE35_SELECTED_HASH_LOOKUP_MARKER_NEW = ppc_branch(
    STAGE35_SELECTED_HASH_LOOKUP_MARKER_VA,
    STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x60,
)
STAGE35_SELECTED_LOOKUP_CAVE_NEW = (
    ppc_lis(11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x3511)
    + ppc_stw(10, 11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA & 0xFFFF)
    + ppc_stw(3, 11, (STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA + 0x04) & 0xFFFF)
    + STAGE35_SELECTED_ID_MARKER_OLD
    + ppc_stw(30, 11, (STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA + 0x08) & 0xFFFF)
    + ppc_branch(STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x18, 0x0032991C)
    + ppc_lis(11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x3512)
    + ppc_stw(10, 11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA & 0xFFFF)
    + ppc_lwz(10, 1, 0x80)
    + ppc_stw(10, 11, (STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA + 0x0C) & 0xFFFF)
    + ppc_lwz(10, 1, 0x84)
    + ppc_stw(10, 11, (STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA + 0x10) & 0xFFFF)
    + ppc_branch(STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x38, 0x001F3A84, link=True)
    + ppc_branch(STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x3C, 0x00329940)
    + bytes.fromhex("60000000")
    + STAGE35_SELECTED_RECORD_HASH_MARKER_OLD
    + ppc_lis(11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x3513)
    + ppc_stw(10, 11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA & 0xFFFF)
    + ppc_stw(6, 11, (STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA + 0x14) & 0xFFFF)
    + ppc_branch(STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x58, 0x00329954)
    + bytes.fromhex("60000000")
    + STAGE35_SELECTED_HASH_LOOKUP_MARKER_OLD
    + ppc_lis(11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x3514)
    + ppc_stw(10, 11, STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA & 0xFFFF)
    + ppc_stw(4, 11, (STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA + 0x18) & 0xFFFF)
    + ppc_branch(STAGE35_SELECTED_LOOKUP_CAVE_VA + 0x74, 0x00329960)
)
STAGE35_SELECTED_LOOKUP_CAVE_OLD = b"\x00" * len(STAGE35_SELECTED_LOOKUP_CAVE_NEW)
STAGE35_RENDER_MARKER_BASE_VA = 0x01A72C20
STAGE35_RENDER_MARKER_CAVE_VA = 0x0120EBF0
STAGE35_RENDER_MARKER_SLOT_SIZE = 0x20
STAGE35_RENDER_FUN317288_RETURN_MARKER_VA = 0x00317368
STAGE35_RENDER_FUN317288_RETURN_MARKER_OLD = bytes.fromhex("63c30000")  # mr r3,r30
STAGE35_RENDER_FUN317288_RETURN_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_FUN317288_RETURN_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA,
)
STAGE35_RENDER_HELPER_RETURN_MARKER_VA = 0x00329314
STAGE35_RENDER_HELPER_RETURN_MARKER_OLD = bytes.fromhex("607f0000")  # mr r31,r3
STAGE35_RENDER_HELPER_RETURN_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_HELPER_RETURN_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 1),
)
STAGE35_RENDER_FRONTEND_RESULT_MARKER_VA = 0x00329368
STAGE35_RENDER_FRONTEND_RESULT_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0
STAGE35_RENDER_FRONTEND_RESULT_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_FRONTEND_RESULT_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 2),
)
STAGE35_RENDER_SLOT_ID_MARKER_VA = 0x00329384
STAGE35_RENDER_SLOT_ID_MARKER_OLD = bytes.fromhex("2c03ffff")  # cmpwi r3,-1 after lwz r3,8(r31)
STAGE35_RENDER_SLOT_ID_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_SLOT_ID_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 3),
)
STAGE35_RENDER_SLOT_VARIANT_MARKER_VA = 0x00329390
STAGE35_RENDER_SLOT_VARIANT_MARKER_OLD = bytes.fromhex("2c04ffff")  # cmpwi r4,-1 after lwz r4,0x10(r31)
STAGE35_RENDER_SLOT_VARIANT_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_SLOT_VARIANT_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 4),
)
STAGE35_RENDER_FALLBACK_READY_MARKER_VA = 0x003293B4
STAGE35_RENDER_FALLBACK_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_008079e8
STAGE35_RENDER_FALLBACK_READY_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_FALLBACK_READY_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 5),
)
STAGE35_RENDER_ACTIVITY_READY_MARKER_VA = 0x003293D4
STAGE35_RENDER_ACTIVITY_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_00807afc
STAGE35_RENDER_ACTIVITY_READY_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_ACTIVITY_READY_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 6),
)
STAGE35_RENDER_LIST_CONTEXT_MARKER_VA = 0x00329404
STAGE35_RENDER_LIST_CONTEXT_MARKER_OLD = bytes.fromhex("607c0000")  # mr r28,r3
STAGE35_RENDER_LIST_CONTEXT_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_LIST_CONTEXT_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 7),
)
STAGE35_RENDER_FIRST_INDEX_MARKER_VA = 0x00329410
STAGE35_RENDER_FIRST_INDEX_MARKER_OLD = bytes.fromhex("607b0000")  # mr r27,r3
STAGE35_RENDER_FIRST_INDEX_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_FIRST_INDEX_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 8),
)
STAGE35_RENDER_NEXT_INDEX_MARKER_VA = 0x003294E4
STAGE35_RENDER_NEXT_INDEX_MARKER_OLD = bytes.fromhex("607b0000")  # mr r27,r3
STAGE35_RENDER_NEXT_INDEX_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_NEXT_INDEX_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 9),
)
STAGE35_RENDER_SORT_RESULT_MARKER_VA = 0x00329510
STAGE35_RENDER_SORT_RESULT_MARKER_OLD = bytes.fromhex("3b800001")  # li r28,1 after FUN_007bb6b4
STAGE35_RENDER_SORT_RESULT_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_SORT_RESULT_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 10),
)
STAGE35_RENDER_PENDING_RESULT_MARKER_VA = 0x0032951C
STAGE35_RENDER_PENDING_RESULT_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_007bb894
STAGE35_RENDER_PENDING_RESULT_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_PENDING_RESULT_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 11),
)
STAGE35_RENDER_FINAL_RESULT_MARKER_VA = 0x00329530
STAGE35_RENDER_FINAL_RESULT_MARKER_OLD = bytes.fromhex("63830000")  # mr r3,r28
STAGE35_RENDER_FINAL_RESULT_MARKER_NEW = ppc_branch(
    STAGE35_RENDER_FINAL_RESULT_MARKER_VA,
    STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 12),
)
STAGE35_RENDER_MARKER_CAVE_NEW = (
    ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA,
        STAGE35_RENDER_FUN317288_RETURN_MARKER_OLD
        + ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3530)
        + ppc_stw(30, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + ppc_stw(31, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x08) & 0xFFFF),
        STAGE35_RENDER_FUN317288_RETURN_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 1),
        STAGE35_RENDER_HELPER_RETURN_MARKER_OLD
        + ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3531)
        + ppc_stw(31, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x0C) & 0xFFFF)
        + ppc_stw(31, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x3C) & 0xFFFF),
        STAGE35_RENDER_HELPER_RETURN_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 2),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3532)
        + ppc_stw(3, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x10) & 0xFFFF)
        + STAGE35_RENDER_FRONTEND_RESULT_MARKER_OLD,
        STAGE35_RENDER_FRONTEND_RESULT_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 3),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3533)
        + ppc_stw(3, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x14) & 0xFFFF)
        + STAGE35_RENDER_SLOT_ID_MARKER_OLD,
        STAGE35_RENDER_SLOT_ID_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 4),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3534)
        + ppc_stw(4, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x18) & 0xFFFF)
        + STAGE35_RENDER_SLOT_VARIANT_MARKER_OLD,
        STAGE35_RENDER_SLOT_VARIANT_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 5),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3535)
        + ppc_stw(3, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x1C) & 0xFFFF)
        + STAGE35_RENDER_FALLBACK_READY_MARKER_OLD,
        STAGE35_RENDER_FALLBACK_READY_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 6),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3536)
        + ppc_stw(3, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x20) & 0xFFFF)
        + STAGE35_RENDER_ACTIVITY_READY_MARKER_OLD,
        STAGE35_RENDER_ACTIVITY_READY_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 7),
        STAGE35_RENDER_LIST_CONTEXT_MARKER_OLD
        + ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3537)
        + ppc_stw(28, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x24) & 0xFFFF),
        STAGE35_RENDER_LIST_CONTEXT_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 8),
        STAGE35_RENDER_FIRST_INDEX_MARKER_OLD
        + ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3538)
        + ppc_stw(27, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x28) & 0xFFFF),
        STAGE35_RENDER_FIRST_INDEX_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 9),
        STAGE35_RENDER_NEXT_INDEX_MARKER_OLD
        + ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x3539)
        + ppc_stw(27, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x2C) & 0xFFFF),
        STAGE35_RENDER_NEXT_INDEX_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 10),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x353A)
        + ppc_stw(3, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x30) & 0xFFFF)
        + STAGE35_RENDER_SORT_RESULT_MARKER_OLD,
        STAGE35_RENDER_SORT_RESULT_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 11),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x353B)
        + ppc_stw(3, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x34) & 0xFFFF)
        + STAGE35_RENDER_PENDING_RESULT_MARKER_OLD,
        STAGE35_RENDER_PENDING_RESULT_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_RENDER_MARKER_CAVE_VA + (STAGE35_RENDER_MARKER_SLOT_SIZE * 12),
        ppc_marker_header(STAGE35_RENDER_MARKER_BASE_VA, 0x353C)
        + ppc_stw(28, 11, (STAGE35_RENDER_MARKER_BASE_VA + 0x38) & 0xFFFF)
        + STAGE35_RENDER_FINAL_RESULT_MARKER_OLD,
        STAGE35_RENDER_FINAL_RESULT_MARKER_VA + 4,
        STAGE35_RENDER_MARKER_SLOT_SIZE,
    )
)
STAGE35_RENDER_MARKER_CAVE_OLD = b"\x00" * len(STAGE35_RENDER_MARKER_CAVE_NEW)
CHARACTER_LIST_UI_MARKER_BASE_VA = 0x01A72D80
CHARACTER_LIST_UI_MARKER_CAVE_VA = 0x01213600
CHARACTER_LIST_UI_MARKER_SLOT_SIZE = 0x30
CHARACTER_LIST_UI_KEY_LOAD_VA = 0x003294F0
CHARACTER_LIST_UI_KEY_LOAD_OLD = bytes.fromhex("809c0008")  # lwz r4,8(r28)
CHARACTER_LIST_UI_KEY_CAVE_VA = 0x01213700
CHARACTER_LIST_UI_KEY_LOAD_NEW = ppc_branch(
    CHARACTER_LIST_UI_KEY_LOAD_VA,
    CHARACTER_LIST_UI_KEY_CAVE_VA,
)
CHARACTER_LIST_UI_KEY_CAVE_NEW = (
    ppc_lis(4, 0x3059)
    + ppc_ori(4, 4, 0x1709)
    + ppc_branch(CHARACTER_LIST_UI_KEY_CAVE_VA + 8, CHARACTER_LIST_UI_KEY_LOAD_VA + 4)
)
CHARACTER_LIST_UI_KEY_CAVE_OLD = b"\x00" * len(CHARACTER_LIST_UI_KEY_CAVE_NEW)
CHARACTER_LIST_UI_ENTRY_MARKER_VA = 0x007BB6D4
CHARACTER_LIST_UI_ENTRY_MARKER_OLD = bytes.fromhex("2c9c0000")  # cmpwi cr1,r28,0
CHARACTER_LIST_UI_ENTRY_MARKER_NEW = ppc_branch(
    CHARACTER_LIST_UI_ENTRY_MARKER_VA,
    CHARACTER_LIST_UI_MARKER_CAVE_VA,
)
CHARACTER_LIST_UI_AFTER_COPY_MARKER_VA = 0x007BB744
CHARACTER_LIST_UI_AFTER_COPY_MARKER_OLD = bytes.fromhex("633d0000")  # mr r29,r25
CHARACTER_LIST_UI_AFTER_COPY_MARKER_NEW = ppc_branch(
    CHARACTER_LIST_UI_AFTER_COPY_MARKER_VA,
    CHARACTER_LIST_UI_MARKER_CAVE_VA + CHARACTER_LIST_UI_MARKER_SLOT_SIZE,
)
CHARACTER_LIST_UI_SLOT_MARKER_VA = 0x007BB778
CHARACTER_LIST_UI_SLOT_MARKER_OLD = bytes.fromhex("63a30000")  # mr r3,r29
CHARACTER_LIST_UI_SLOT_MARKER_NEW = ppc_branch(
    CHARACTER_LIST_UI_SLOT_MARKER_VA,
    CHARACTER_LIST_UI_MARKER_CAVE_VA + (CHARACTER_LIST_UI_MARKER_SLOT_SIZE * 2),
)
CHARACTER_LIST_UI_BUILD_RESULT_MARKER_VA = 0x007BB7AC
CHARACTER_LIST_UI_BUILD_RESULT_MARKER_OLD = bytes.fromhex("307e04a0")  # addic r3,r30,0x4a0
CHARACTER_LIST_UI_BUILD_RESULT_MARKER_NEW = ppc_branch(
    CHARACTER_LIST_UI_BUILD_RESULT_MARKER_VA,
    CHARACTER_LIST_UI_MARKER_CAVE_VA + (CHARACTER_LIST_UI_MARKER_SLOT_SIZE * 3),
)
CHARACTER_LIST_UI_FINAL_STORE_MARKER_VA = 0x007BB888
CHARACTER_LIST_UI_FINAL_STORE_MARKER_OLD = bytes.fromhex("939e0498")  # stw r28,0x498(r30)
CHARACTER_LIST_UI_FINAL_STORE_MARKER_NEW = ppc_branch(
    CHARACTER_LIST_UI_FINAL_STORE_MARKER_VA,
    CHARACTER_LIST_UI_MARKER_CAVE_VA + (CHARACTER_LIST_UI_MARKER_SLOT_SIZE * 4),
)
CHARACTER_LIST_UI_MARKER_CAVE_NEW = (
    ppc_marker_slot(
        CHARACTER_LIST_UI_MARKER_CAVE_VA,
        ppc_marker_header(CHARACTER_LIST_UI_MARKER_BASE_VA, 0x7B60)
        + ppc_stw(31, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + ppc_stw(28, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x08) & 0xFFFF)
        + ppc_stw(5, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x0C) & 0xFFFF)
        + CHARACTER_LIST_UI_ENTRY_MARKER_OLD,
        CHARACTER_LIST_UI_ENTRY_MARKER_VA + 4,
        CHARACTER_LIST_UI_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        CHARACTER_LIST_UI_MARKER_CAVE_VA + CHARACTER_LIST_UI_MARKER_SLOT_SIZE,
        ppc_marker_header(CHARACTER_LIST_UI_MARKER_BASE_VA, 0x7B61)
        + ppc_stw(28, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x10) & 0xFFFF)
        + ppc_lwz(10, 30, 0x2C0)
        + ppc_stw(10, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x14) & 0xFFFF)
        + ppc_lwz(10, 30, 0x2C8)
        + ppc_stw(10, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x18) & 0xFFFF)
        + CHARACTER_LIST_UI_AFTER_COPY_MARKER_OLD,
        CHARACTER_LIST_UI_AFTER_COPY_MARKER_VA + 4,
        CHARACTER_LIST_UI_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        CHARACTER_LIST_UI_MARKER_CAVE_VA + (CHARACTER_LIST_UI_MARKER_SLOT_SIZE * 2),
        ppc_marker_header(CHARACTER_LIST_UI_MARKER_BASE_VA, 0x7B62)
        + ppc_stw(29, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x1C) & 0xFFFF)
        + CHARACTER_LIST_UI_SLOT_MARKER_OLD,
        CHARACTER_LIST_UI_SLOT_MARKER_VA + 4,
        CHARACTER_LIST_UI_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        CHARACTER_LIST_UI_MARKER_CAVE_VA + (CHARACTER_LIST_UI_MARKER_SLOT_SIZE * 3),
        ppc_marker_header(CHARACTER_LIST_UI_MARKER_BASE_VA, 0x7B63)
        + ppc_stw(3, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x20) & 0xFFFF)
        + ppc_lwz(10, 1, 0x70)
        + ppc_stw(10, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x24) & 0xFFFF)
        + CHARACTER_LIST_UI_BUILD_RESULT_MARKER_OLD,
        CHARACTER_LIST_UI_BUILD_RESULT_MARKER_VA + 4,
        CHARACTER_LIST_UI_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        CHARACTER_LIST_UI_MARKER_CAVE_VA + (CHARACTER_LIST_UI_MARKER_SLOT_SIZE * 4),
        ppc_marker_header(CHARACTER_LIST_UI_MARKER_BASE_VA, 0x7B64)
        + ppc_stw(28, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x28) & 0xFFFF)
        + ppc_lwz(10, 30, 0x4A0)
        + ppc_stw(10, 11, (CHARACTER_LIST_UI_MARKER_BASE_VA + 0x2C) & 0xFFFF)
        + CHARACTER_LIST_UI_FINAL_STORE_MARKER_OLD,
        CHARACTER_LIST_UI_FINAL_STORE_MARKER_VA + 4,
        CHARACTER_LIST_UI_MARKER_SLOT_SIZE,
    )
)
CHARACTER_LIST_UI_MARKER_CAVE_OLD = b"\x00" * len(CHARACTER_LIST_UI_MARKER_CAVE_NEW)
STAGE35_UPDATE_MARKER_BASE_VA = 0x01A72C80
STAGE35_UPDATE_MARKER_CAVE_VA = 0x0120EF44
STAGE35_UPDATE_MARKER_SLOT_SIZE = 0x20
STAGE35_UPDATE_PROFILE_READY_MARKER_VA = 0x00328E28
STAGE35_UPDATE_PROFILE_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_003170e8(1)
STAGE35_UPDATE_PROFILE_READY_MARKER_NEW = ppc_branch(
    STAGE35_UPDATE_PROFILE_READY_MARKER_VA,
    STAGE35_UPDATE_MARKER_CAVE_VA,
)
STAGE35_UPDATE_BUSY_MARKER_VA = 0x00328E34
STAGE35_UPDATE_BUSY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_00318480
STAGE35_UPDATE_BUSY_MARKER_NEW = ppc_branch(
    STAGE35_UPDATE_BUSY_MARKER_VA,
    STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 1),
)
STAGE35_UPDATE_SLOT1_STATE_MARKER_VA = 0x00328E4C
STAGE35_UPDATE_SLOT1_STATE_MARKER_OLD = bytes.fromhex("2c030006")  # cmpwi r3,6 after lwz profile1+0x7eb8
STAGE35_UPDATE_SLOT1_STATE_MARKER_NEW = ppc_branch(
    STAGE35_UPDATE_SLOT1_STATE_MARKER_VA,
    STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 2),
)
STAGE35_UPDATE_SLOT1_LIST_MARKER_VA = 0x00328E5C
STAGE35_UPDATE_SLOT1_LIST_MARKER_OLD = bytes.fromhex("607c0000")  # mr r28,r3 after FUN_00317288(1)
STAGE35_UPDATE_SLOT1_LIST_MARKER_NEW = ppc_branch(
    STAGE35_UPDATE_SLOT1_LIST_MARKER_VA,
    STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 3),
)
STAGE35_UPDATE_SLOT0_LIST_MARKER_VA = 0x00328E68
STAGE35_UPDATE_SLOT0_LIST_MARKER_OLD = bytes.fromhex("607e0000")  # mr r30,r3 after FUN_00317288(0)
STAGE35_UPDATE_SLOT0_LIST_MARKER_NEW = ppc_branch(
    STAGE35_UPDATE_SLOT0_LIST_MARKER_VA,
    STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 4),
)
STAGE35_UPDATE_MARKER_CAVE_NEW = (
    ppc_marker_slot(
        STAGE35_UPDATE_MARKER_CAVE_VA,
        ppc_marker_header(STAGE35_UPDATE_MARKER_BASE_VA, 0x3581)
        + ppc_stw(3, 11, (STAGE35_UPDATE_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + STAGE35_UPDATE_PROFILE_READY_MARKER_OLD,
        STAGE35_UPDATE_PROFILE_READY_MARKER_VA + 4,
        STAGE35_UPDATE_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 1),
        ppc_marker_header(STAGE35_UPDATE_MARKER_BASE_VA, 0x3582)
        + ppc_stw(3, 11, (STAGE35_UPDATE_MARKER_BASE_VA + 0x08) & 0xFFFF)
        + STAGE35_UPDATE_BUSY_MARKER_OLD,
        STAGE35_UPDATE_BUSY_MARKER_VA + 4,
        STAGE35_UPDATE_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 2),
        ppc_marker_header(STAGE35_UPDATE_MARKER_BASE_VA, 0x3583)
        + ppc_stw(29, 11, (STAGE35_UPDATE_MARKER_BASE_VA + 0x0C) & 0xFFFF)
        + ppc_stw(3, 11, (STAGE35_UPDATE_MARKER_BASE_VA + 0x10) & 0xFFFF)
        + STAGE35_UPDATE_SLOT1_STATE_MARKER_OLD,
        STAGE35_UPDATE_SLOT1_STATE_MARKER_VA + 4,
        STAGE35_UPDATE_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 3),
        STAGE35_UPDATE_SLOT1_LIST_MARKER_OLD
        + ppc_marker_header(STAGE35_UPDATE_MARKER_BASE_VA, 0x3584)
        + ppc_stw(28, 11, (STAGE35_UPDATE_MARKER_BASE_VA + 0x14) & 0xFFFF),
        STAGE35_UPDATE_SLOT1_LIST_MARKER_VA + 4,
        STAGE35_UPDATE_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_UPDATE_MARKER_CAVE_VA + (STAGE35_UPDATE_MARKER_SLOT_SIZE * 4),
        STAGE35_UPDATE_SLOT0_LIST_MARKER_OLD
        + ppc_marker_header(STAGE35_UPDATE_MARKER_BASE_VA, 0x3585)
        + ppc_stw(30, 11, (STAGE35_UPDATE_MARKER_BASE_VA + 0x18) & 0xFFFF),
        STAGE35_UPDATE_SLOT0_LIST_MARKER_VA + 4,
        STAGE35_UPDATE_MARKER_SLOT_SIZE,
    )
)
STAGE35_UPDATE_MARKER_CAVE_OLD = b"\x00" * len(STAGE35_UPDATE_MARKER_CAVE_NEW)
PROFILE_LIST_HELPER_MARKER_BASE_VA = 0x01A72CC0
PROFILE_LIST_HELPER_MARKER_CAVE_VA = 0x012133F0
PROFILE_LIST_HELPER_MARKER_SLOT_SIZE = 0x20
PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_VA = 0x00317344
PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_004cb108
PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_NEW = ppc_branch(
    PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_VA,
    PROFILE_LIST_HELPER_MARKER_CAVE_VA,
)
PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_VA = 0x00317354
PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_007fb700
PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_NEW = ppc_branch(
    PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_VA,
    PROFILE_LIST_HELPER_MARKER_CAVE_VA + PROFILE_LIST_HELPER_MARKER_SLOT_SIZE,
)
PROFILE_LIST_HELPER_RESULT_MARKER_VA = 0x00317364
PROFILE_LIST_HELPER_RESULT_MARKER_OLD = bytes.fromhex("607e0000")  # mr r30,r3 after FUN_001c9290
PROFILE_LIST_HELPER_RESULT_MARKER_NEW = ppc_branch(
    PROFILE_LIST_HELPER_RESULT_MARKER_VA,
    PROFILE_LIST_HELPER_MARKER_CAVE_VA + (PROFILE_LIST_HELPER_MARKER_SLOT_SIZE * 2),
)
PROFILE_LIST_HELPER_FIRST_VALIDATOR_BRANCH_VA = 0x00317348
PROFILE_LIST_HELPER_FIRST_VALIDATOR_BRANCH_OLD = bytes.fromhex("41820020")  # beq return when FUN_004cb108 is false
PROFILE_LIST_HELPER_FIRST_VALIDATOR_BRANCH_NEW = PPC_NOP_WORD
PROFILE_LIST_HELPER_SECOND_VALIDATOR_BRANCH_VA = 0x00317358
PROFILE_LIST_HELPER_SECOND_VALIDATOR_BRANCH_OLD = bytes.fromhex("41820010")  # beq return when FUN_007fb700 is false
PROFILE_LIST_HELPER_SECOND_VALIDATOR_BRANCH_NEW = PPC_NOP_WORD
PROFILE_LIST_HELPER_MARKER_CAVE_NEW = (
    ppc_marker_slot(
        PROFILE_LIST_HELPER_MARKER_CAVE_VA,
        ppc_marker_header(PROFILE_LIST_HELPER_MARKER_BASE_VA, 0x3171)
        + ppc_stw(31, 11, (PROFILE_LIST_HELPER_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + ppc_stw(3, 11, (PROFILE_LIST_HELPER_MARKER_BASE_VA + 0x0C) & 0xFFFF)
        + PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_OLD,
        PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_VA + 4,
        PROFILE_LIST_HELPER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        PROFILE_LIST_HELPER_MARKER_CAVE_VA + PROFILE_LIST_HELPER_MARKER_SLOT_SIZE,
        ppc_marker_header(PROFILE_LIST_HELPER_MARKER_BASE_VA, 0x3172)
        + ppc_stw(31, 11, (PROFILE_LIST_HELPER_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + ppc_stw(3, 11, (PROFILE_LIST_HELPER_MARKER_BASE_VA + 0x10) & 0xFFFF)
        + PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_OLD,
        PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_VA + 4,
        PROFILE_LIST_HELPER_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        PROFILE_LIST_HELPER_MARKER_CAVE_VA + (PROFILE_LIST_HELPER_MARKER_SLOT_SIZE * 2),
        PROFILE_LIST_HELPER_RESULT_MARKER_OLD
        + ppc_marker_header(PROFILE_LIST_HELPER_MARKER_BASE_VA, 0x3173)
        + ppc_stw(31, 11, (PROFILE_LIST_HELPER_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + ppc_stw(30, 11, (PROFILE_LIST_HELPER_MARKER_BASE_VA + 0x14) & 0xFFFF),
        PROFILE_LIST_HELPER_RESULT_MARKER_VA + 4,
        PROFILE_LIST_HELPER_MARKER_SLOT_SIZE,
    )
)
PROFILE_LIST_HELPER_MARKER_CAVE_OLD = b"\x00" * len(PROFILE_LIST_HELPER_MARKER_CAVE_NEW)
STAGE35_LATE_UPDATE_MARKER_BASE_VA = 0x01A72CE0
STAGE35_LATE_UPDATE_MARKER_CAVE_VA = 0x012127F0
STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE = 0x20
STAGE35_LATE_UPDATE_WRAPPER_MARKER_VA = 0x00328E74
STAGE35_LATE_UPDATE_WRAPPER_MARKER_OLD = bytes.fromhex("3be00000")  # li r31,0 after FUN_003174c8(0)
STAGE35_LATE_UPDATE_WRAPPER_MARKER_NEW = ppc_branch(
    STAGE35_LATE_UPDATE_WRAPPER_MARKER_VA,
    STAGE35_LATE_UPDATE_MARKER_CAVE_VA,
)
STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_VA = 0x00328E88
STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_OLD = bytes.fromhex("2c1c0000")  # cmpwi r28,0
STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_NEW = ppc_branch(
    STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_VA,
    STAGE35_LATE_UPDATE_MARKER_CAVE_VA + STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE,
)
STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_VA = 0x00328F48
STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_OLD = bytes.fromhex("63a30000")  # mr r3,r29 before FUN_007f7d7c
STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_NEW = ppc_branch(
    STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_VA,
    STAGE35_LATE_UPDATE_MARKER_CAVE_VA + (STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE * 2),
)
STAGE35_LATE_UPDATE_MARKER_CAVE_NEW = (
    ppc_marker_slot(
        STAGE35_LATE_UPDATE_MARKER_CAVE_VA,
        STAGE35_LATE_UPDATE_WRAPPER_MARKER_OLD
        + ppc_marker_header(STAGE35_LATE_UPDATE_MARKER_BASE_VA, 0x3591)
        + ppc_stw(3, 11, (STAGE35_LATE_UPDATE_MARKER_BASE_VA + 0x04) & 0xFFFF),
        STAGE35_LATE_UPDATE_WRAPPER_MARKER_VA + 4,
        STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_LATE_UPDATE_MARKER_CAVE_VA + STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE,
        ppc_marker_header(STAGE35_LATE_UPDATE_MARKER_BASE_VA, 0x3592)
        + ppc_stw(28, 11, (STAGE35_LATE_UPDATE_MARKER_BASE_VA + 0x08) & 0xFFFF)
        + STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_OLD,
        STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_VA + 4,
        STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_LATE_UPDATE_MARKER_CAVE_VA + (STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE * 2),
        STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_OLD
        + ppc_marker_header(STAGE35_LATE_UPDATE_MARKER_BASE_VA, 0x3593)
        + ppc_stw(29, 11, (STAGE35_LATE_UPDATE_MARKER_BASE_VA + 0x0C) & 0xFFFF)
        + ppc_stw(28, 11, (STAGE35_LATE_UPDATE_MARKER_BASE_VA + 0x10) & 0xFFFF)
        + ppc_stw(30, 11, (STAGE35_LATE_UPDATE_MARKER_BASE_VA + 0x14) & 0xFFFF),
        STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_VA + 4,
        STAGE35_LATE_UPDATE_MARKER_SLOT_SIZE,
    )
)
STAGE35_LATE_UPDATE_MARKER_CAVE_OLD = b"\x00" * len(STAGE35_LATE_UPDATE_MARKER_CAVE_NEW)
STAGE35_ACTIVE_POST_MARKER_BASE_VA = 0x01A72D20
STAGE35_ACTIVE_POST_MARKER_CAVE_VA = 0x00F2D204
STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE = 0x20
STAGE35_ACTIVE_POST_ENTRY_MARKER_VA = 0x0032901C
STAGE35_ACTIVE_POST_ENTRY_MARKER_OLD = bytes.fromhex("38600000")  # li r3,0 before FUN_003170e8(0)
STAGE35_ACTIVE_POST_ENTRY_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_ENTRY_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA,
)
STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_VA = 0x00329024
STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_003170e8(0)
STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
)
STAGE35_ACTIVE_POST_STAGE_READY_MARKER_VA = 0x00329030
STAGE35_ACTIVE_POST_STAGE_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_00323714
STAGE35_ACTIVE_POST_STAGE_READY_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_STAGE_READY_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 2),
)
STAGE35_ACTIVE_POST_COUNTER_MARKER_VA = 0x00329040
STAGE35_ACTIVE_POST_COUNTER_MARKER_OLD = bytes.fromhex("ebbf0038")  # ld r29,0x38(r31)
STAGE35_ACTIVE_POST_COUNTER_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_COUNTER_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 3),
)
STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_VA = 0x003290CC
STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_OLD = bytes.fromhex("2c1e0000")  # cmpwi r30,0
STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 4),
)
STAGE35_ACTIVE_POST_FLAG31_MARKER_VA = 0x00329120
STAGE35_ACTIVE_POST_FLAG31_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after lbz state+0x31
STAGE35_ACTIVE_POST_FLAG31_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_FLAG31_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 5),
)
STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_VA = 0x0032915C
STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_003055a8
STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 6),
)
STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_VA = 0x00329168
STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_00305608
STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 7),
)
STAGE35_ACTIVE_POST_ACTIVITY_MARKER_VA = 0x003291D8
STAGE35_ACTIVE_POST_ACTIVITY_MARKER_OLD = bytes.fromhex("889f0032")  # lbz r4,0x32(r31)
STAGE35_ACTIVE_POST_ACTIVITY_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_ACTIVITY_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 8),
)
STAGE35_ACTIVE_POST_RENDER_REG_MARKER_VA = 0x00329288
STAGE35_ACTIVE_POST_RENDER_REG_MARKER_OLD = bytes.fromhex("307f0040")  # addic r3,r31,0x40 before UI registration
STAGE35_ACTIVE_POST_RENDER_REG_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_RENDER_REG_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 9),
)
STAGE35_ACTIVE_POST_FINAL_READY_MARKER_VA = 0x00329298
STAGE35_ACTIVE_POST_FINAL_READY_MARKER_OLD = bytes.fromhex("2c030000")  # cmpwi r3,0 after FUN_00819534
STAGE35_ACTIVE_POST_FINAL_READY_MARKER_NEW = ppc_branch(
    STAGE35_ACTIVE_POST_FINAL_READY_MARKER_VA,
    STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 10),
)
STAGE35_ACTIVE_POST_MARKER_CAVE_NEW = (
    ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA,
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A0)
        + ppc_stw(31, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x04) & 0xFFFF)
        + ppc_lwz(10, 31, 0x30)
        + ppc_stw(10, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x08) & 0xFFFF)
        + STAGE35_ACTIVE_POST_ENTRY_MARKER_OLD,
        STAGE35_ACTIVE_POST_ENTRY_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A1)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x0C) & 0xFFFF)
        + STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_OLD,
        STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 2),
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A2)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x10) & 0xFFFF)
        + STAGE35_ACTIVE_POST_STAGE_READY_MARKER_OLD,
        STAGE35_ACTIVE_POST_STAGE_READY_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 3),
        STAGE35_ACTIVE_POST_COUNTER_MARKER_OLD
        + ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A3)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x14) & 0xFFFF),
        STAGE35_ACTIVE_POST_COUNTER_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 4),
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A4)
        + ppc_stw(30, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x18) & 0xFFFF)
        + STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_OLD,
        STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 5),
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A5)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x1C) & 0xFFFF)
        + ppc_stw(4, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x20) & 0xFFFF)
        + STAGE35_ACTIVE_POST_FLAG31_MARKER_OLD,
        STAGE35_ACTIVE_POST_FLAG31_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 6),
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A6)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x24) & 0xFFFF)
        + STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_OLD,
        STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 7),
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A7)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x28) & 0xFFFF)
        + STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_OLD,
        STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 8),
        STAGE35_ACTIVE_POST_ACTIVITY_MARKER_OLD
        + ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A8)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x2C) & 0xFFFF)
        + ppc_stw(4, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x30) & 0xFFFF),
        STAGE35_ACTIVE_POST_ACTIVITY_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 9),
        ppc_marker_header(STAGE35_ACTIVE_POST_MARKER_BASE_VA, 0x35A9)
        + ppc_stw(31, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x34) & 0xFFFF)
        + STAGE35_ACTIVE_POST_RENDER_REG_MARKER_OLD,
        STAGE35_ACTIVE_POST_RENDER_REG_MARKER_VA + 4,
        STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE,
    )
    + ppc_marker_slot(
        STAGE35_ACTIVE_POST_MARKER_CAVE_VA + (STAGE35_ACTIVE_POST_MARKER_SLOT_SIZE * 10),
        ppc_lis(11, STAGE35_ACTIVE_POST_MARKER_BASE_VA >> 16)
        + ppc_stw(3, 11, (STAGE35_ACTIVE_POST_MARKER_BASE_VA + 0x38) & 0xFFFF)
        + STAGE35_ACTIVE_POST_FINAL_READY_MARKER_OLD,
        STAGE35_ACTIVE_POST_FINAL_READY_MARKER_VA + 4,
        0x10,
    )
)
STAGE35_ACTIVE_POST_MARKER_CAVE_OLD = b"\x00" * len(STAGE35_ACTIVE_POST_MARKER_CAVE_NEW)
STAGE35_ACTIVE_POST_MARKER_CAVE_OLD_FROM_BAP14_WRAPPER = (
    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW[: len(STAGE35_ACTIVE_POST_MARKER_CAVE_NEW)]
)
STAGE35_FINAL_READY_BRANCH_VA = 0x0032929C
STAGE35_FINAL_READY_BRANCH_OLD = bytes.fromhex("41820024")  # beq return when FUN_00819534() is false
STAGE35_FINAL_READY_BRANCH_NEW = PPC_NOP_WORD
STAGE35_SUPPRESS_FINAL_HANDOFF_BRANCH_NEW = bytes.fromhex("48000024")  # always skip activity-0x39 handoff
STAGE35_RESTORE_FINAL_HANDOFF_BRANCH_OLD = STAGE35_SUPPRESS_FINAL_HANDOFF_BRANCH_NEW
STAGE35_RESTORE_FINAL_HANDOFF_BRANCH_NEW = STAGE35_FINAL_READY_BRANCH_OLD
STAGE35_FINAL_ACTIVITY_ONLY_VA = 0x003292B0
STAGE35_FINAL_ACTIVITY_ONLY_OLD = bytes.fromhex("38600018")  # li r3,0x18 before manager handoff
STAGE35_FINAL_ACTIVITY_ONLY_NEW = ppc_branch(STAGE35_FINAL_ACTIVITY_ONLY_VA, 0x003292C0)
STAGE35_HANDOFF_MARKER_BASE_VA = 0x01A72FA0
STAGE35_HANDOFF_ACTIVITY_CALL_VA = 0x003292AC
STAGE35_HANDOFF_ACTIVITY_CALL_OLD = ppc_branch(
    STAGE35_HANDOFF_ACTIVITY_CALL_VA,
    0x00320358,
    link=True,
)
STAGE35_HANDOFF_STAGE_CALL_VA = 0x003292BC
STAGE35_HANDOFF_STAGE_CALL_OLD = ppc_branch(
    STAGE35_HANDOFF_STAGE_CALL_VA,
    0x003204A8,
    link=True,
)
STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_VA = 0x01272430
STAGE35_HANDOFF_STAGE_MARKER_CAVE_VA = 0x01272480
STAGE35_HANDOFF_ACTIVITY_CALL_NEW = ppc_branch(
    STAGE35_HANDOFF_ACTIVITY_CALL_VA,
    STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_VA,
)
STAGE35_HANDOFF_STAGE_CALL_NEW = ppc_branch(
    STAGE35_HANDOFF_STAGE_CALL_VA,
    STAGE35_HANDOFF_STAGE_MARKER_CAVE_VA,
)
STAGE35_MANAGER_PTR_VA = 0x018EA5F4


def build_stage35_handoff_activity_marker_cave() -> bytes:
    cave = STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_VA
    body = b""
    body += ppc_branch(cave + len(body), 0x00320358, link=True)
    body += ppc_marker_header(STAGE35_HANDOFF_MARKER_BASE_VA, 0x35B0)
    body += ppc_stw(3, 11, (STAGE35_HANDOFF_MARKER_BASE_VA + 0x04) & 0xFFFF)
    body += ppc_li(3, 0)
    body += ppc_branch(cave + len(body), 0x00320438, link=True)
    body += ppc_lis(11, STAGE35_HANDOFF_MARKER_BASE_VA >> 16)
    body += ppc_stw(3, 11, (STAGE35_HANDOFF_MARKER_BASE_VA + 0x08) & 0xFFFF)
    body += ppc_branch(cave + len(body), STAGE35_HANDOFF_ACTIVITY_CALL_VA + 4)
    return body


def build_stage35_handoff_stage_marker_cave() -> bytes:
    cave = STAGE35_HANDOFF_STAGE_MARKER_CAVE_VA
    body = b""
    body += ppc_branch(cave + len(body), 0x003204A8, link=True)
    body += ppc_marker_header(STAGE35_HANDOFF_MARKER_BASE_VA, 0x35B1)
    body += ppc_stw(3, 11, (STAGE35_HANDOFF_MARKER_BASE_VA + 0x0C) & 0xFFFF)
    body += ppc_load_u32(11, STAGE35_MANAGER_PTR_VA)
    body += ppc_lwz(10, 11, 0)
    body += ppc_lis(11, STAGE35_HANDOFF_MARKER_BASE_VA >> 16)
    body += ppc_stw(10, 11, (STAGE35_HANDOFF_MARKER_BASE_VA + 0x10) & 0xFFFF)
    for marker_offset, manager_offset in (
        (0x14, 0x114),
        (0x18, 0x118),
        (0x1C, 0x128),
        (0x20, 0x12C),
        (0x24, 0x130),
    ):
        body += ppc_lwz(9, 10, manager_offset)
        body += ppc_stw(9, 11, (STAGE35_HANDOFF_MARKER_BASE_VA + marker_offset) & 0xFFFF)
    body += ppc_branch(cave + len(body), STAGE35_HANDOFF_STAGE_CALL_VA + 4)
    return body


STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_NEW = build_stage35_handoff_activity_marker_cave()
STAGE35_HANDOFF_STAGE_MARKER_CAVE_NEW = build_stage35_handoff_stage_marker_cave()
STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_OLD = b"\x00" * len(STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_NEW)
STAGE35_HANDOFF_STAGE_MARKER_CAVE_OLD = b"\x00" * len(STAGE35_HANDOFF_STAGE_MARKER_CAVE_NEW)
BAP7B_CHILD_MARKER_BASE_VA = 0x01A72BC0
BAP7B_CHILD_MARKER_CAVE_VA = 0x00F2D2E4
BAP7B_CHILD_CALL_MARKER_VA = 0x0051C7D4
BAP7B_CHILD_CALL_MARKER_OLD = bytes.fromhex("4beff219")  # bl 0x0041b9ec
BAP7B_CHILD_CLASS_LOOKUP_MARKER_VA = 0x0041BAC8
BAP7B_CHILD_CLASS_LOOKUP_MARKER_OLD = bytes.fromhex("4bfffe61")  # bl 0x0041b928
BAP7B_CHILD_DECODE_MARKER_VA = 0x0041BC80
BAP7B_CHILD_DECODE_MARKER_OLD = bytes.fromhex("4bdae369")  # bl 0x001c9fe8
BAP7B_CHILD_ROW_KEY_MARKER_VA = 0x0041BC8C
BAP7B_CHILD_ROW_KEY_MARKER_OLD = bytes.fromhex("e87c0000")  # ld r3,0(r28)
BAP7B_CHILD_KEY_MISMATCH_MARKER_VA = 0x0041BC98
BAP7B_CHILD_KEY_MISMATCH_MARKER_OLD = bytes.fromhex("63e30000")  # mr r3,r31 via ori
BAP7B_CHILD_CALL_MARKER_NEW = ppc_branch(BAP7B_CHILD_CALL_MARKER_VA, BAP7B_CHILD_MARKER_CAVE_VA)
BAP7B_CHILD_CLASS_LOOKUP_MARKER_NEW = ppc_branch(
    BAP7B_CHILD_CLASS_LOOKUP_MARKER_VA,
    BAP7B_CHILD_MARKER_CAVE_VA + 0x14,
)
BAP7B_CHILD_DECODE_MARKER_NEW = ppc_branch(
    BAP7B_CHILD_DECODE_MARKER_VA,
    BAP7B_CHILD_MARKER_CAVE_VA + 0x30,
)
BAP7B_CHILD_ROW_KEY_MARKER_NEW = ppc_branch(
    BAP7B_CHILD_ROW_KEY_MARKER_VA,
    BAP7B_CHILD_MARKER_CAVE_VA + 0x44,
)
BAP7B_CHILD_KEY_MISMATCH_MARKER_NEW = ppc_branch(
    BAP7B_CHILD_KEY_MISMATCH_MARKER_VA,
    BAP7B_CHILD_MARKER_CAVE_VA + 0x5C,
)
BAP7B_CHILD_MARKER_CAVE_NEW = (
    ppc_lis(11, BAP7B_CHILD_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x7B01)
    + ppc_stw(10, 11, BAP7B_CHILD_MARKER_BASE_VA & 0xFFFF)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x0C, 0x0041B9EC, link=True)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x10, 0x0051C7D8)
    + ppc_lis(11, BAP7B_CHILD_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x7B02)
    + ppc_stw(10, 11, BAP7B_CHILD_MARKER_BASE_VA & 0xFFFF)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x20, 0x0041B928, link=True)
    + ppc_lis(11, BAP7B_CHILD_MARKER_BASE_VA >> 16)
    + ppc_stw(3, 11, (BAP7B_CHILD_MARKER_BASE_VA + 0x04) & 0xFFFF)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x2C, 0x0041BACC)
    + ppc_lis(11, BAP7B_CHILD_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x7B03)
    + ppc_stw(10, 11, BAP7B_CHILD_MARKER_BASE_VA & 0xFFFF)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x3C, 0x001C9FE8, link=True)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x40, 0x0041BC84)
    + BAP7B_CHILD_ROW_KEY_MARKER_OLD
    + ppc_lis(11, BAP7B_CHILD_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x7B04)
    + ppc_stw(10, 11, BAP7B_CHILD_MARKER_BASE_VA & 0xFFFF)
    + ppc_stw(3, 11, (BAP7B_CHILD_MARKER_BASE_VA + 0x08) & 0xFFFF)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x58, 0x0041BC90)
    + ppc_lis(11, BAP7B_CHILD_MARKER_BASE_VA >> 16)
    + ppc_li(10, 0x7B05)
    + ppc_stw(10, 11, BAP7B_CHILD_MARKER_BASE_VA & 0xFFFF)
    + ppc_ori(3, 31, 0)
    + ppc_branch(BAP7B_CHILD_MARKER_CAVE_VA + 0x6C, 0x0041BC9C)
)
BAP7B_CHILD_MARKER_CAVE_OLD = b"\x00" * len(BAP7B_CHILD_MARKER_CAVE_NEW)
INVESTMENT_FAILURE_BRANCH_VA = 0x0032CA70
INVESTMENT_FAILURE_BRANCH_OLD = bytes.fromhex("41820010")  # beq investment failure cleanup
INVESTMENT_FAILURE_BRANCH_NEW = bytes.fromhex("60000000")  # nop; treat completion as success
TRANSITION_PROBE_VA = 0x00320BA8
TRANSITION_PROBE_MARKER_VA = 0x01A72B20
TRANSITION_PROBE_OLD = bytes.fromhex(
    "f821ff91"  # stdu r1,-0x70(r1)
    "7c0802a6"  # mflr r0
    "f8010080"  # std r0,0x80(r1)
    "38800000"  # li r4,0
    "38a00000"  # li r5,0
    "4bfff8ed"  # bl FUN_003204a8
    "e8010080"  # ld r0,0x80(r1)
    "7c0803a6"  # mtlr r0
    "38210070"  # addi r1,r1,0x70
    "4e800020"  # blr
)
TRANSITION_PROBE_NEW = bytes.fromhex(
    "7c0802a6"  # mflr r0
    "3cc001a7"  # lis r6,0x1a7
    "90062b20"  # stw r0,0x2b20(r6)
    "90662b24"  # stw r3,0x2b24(r6)
    "38800000"  # li r4,0
    "38a00000"  # li r5,0
    "4bfff8e8"  # b FUN_003204a8; tail-call with original LR
    "60000000"  # unreachable padding
    "60000000"  # unreachable padding
    "60000000"  # unreachable padding
)
CLEANUP_PROBE_VA = 0x00320BD0
CLEANUP_PROBE_MARKER_VA = 0x01A72B00
CLEANUP_PROBE_OLD = bytes.fromhex(
    "f821ff91"  # stdu r1,-0x70(r1)
    "7c0802a6"  # mflr r0
    "f8010080"  # std r0,0x80(r1)
    "38a00000"  # li r5,0
    "4bfff8c9"  # bl FUN_003204a8
    "e8010080"  # ld r0,0x80(r1)
    "7c0803a6"  # mtlr r0
    "38210070"  # addi r1,r1,0x70
    "4e800020"  # blr
)
CLEANUP_PROBE_NEW = bytes.fromhex(
    "7c0802a6"  # mflr r0
    "3ca001a7"  # lis r5,0x1a7
    "90052b00"  # stw r0,0x2b00(r5)
    "90652b04"  # stw r3,0x2b04(r5)
    "90852b08"  # stw r4,0x2b08(r5)
    "38a00000"  # li r5,0
    "4bfff8c0"  # b FUN_003204a8; preserve LR for tail-call return
    "60000000"  # unreachable padding
    "60000000"  # unreachable padding
)
TRANSITION_HELPER_ENTRY_PROBE_VA = 0x003204A8
TRANSITION_HELPER_ENTRY_PROBE_OLD = bytes.fromhex("7c0802a6")  # mflr r0
TRANSITION_HELPER_ENTRY_PROBE_NEW = bytes.fromhex("4800070c")  # b helper trampoline
TRANSITION_HELPER_TRAMPOLINE_VA = 0x00320BA8
TRANSITION_HELPER_MARKER_VA = 0x01A72B40
TRANSITION_HELPER_TRAMPOLINE_OLD = TRANSITION_PROBE_OLD + CLEANUP_PROBE_OLD
TRANSITION_HELPER_TRAMPOLINE_NEW = bytes.fromhex(
    "38800000"  # FUN_00320ba8 wrapper: li r4,0
    "38a00000"  # li r5,0
    "4bfff8f8"  # b FUN_003204a8
    "7c0802a6"  # trampoline: mflr r0
    "3cc001a7"  # lis r6,0x1a7
    "90062b40"  # stw r0,0x2b40(r6)
    "90662b44"  # stw r3,0x2b44(r6)
    "90862b48"  # stw r4,0x2b48(r6)
    "489651e5"  # bl original prologue helper
    "4bfff8e4"  # b FUN_003204a8+8 after original mflr/prologue call
    "38a00000"  # FUN_00320bd0 wrapper: li r5,0
    "4bfff8d4"  # b FUN_003204a8
    "60000000"  # padding
    "60000000"  # padding
    "60000000"  # padding
    "60000000"  # padding
    "60000000"  # padding
    "60000000"  # padding
    "60000000"  # padding
)
PPC_NOP = bytes.fromhex("60000000")


@dataclass(frozen=True)
class Patch:
    name: str
    va: int
    old: bytes
    new: bytes
    summary: str
    alternative_old: tuple[bytes, ...] = field(default_factory=tuple)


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
    patch_bap_task_error_cleanup: bool,
    patch_bap_child_state5_advance: bool,
    patch_bap_child_state6_advance: bool,
    patch_bap_hmac_verify: bool,
    patch_bap_preserve_failed_record: bool,
    patch_bap_raw_auth_trampolines: bool,
    patch_bap_raw_auth_direct_1e: bool,
    patch_raw_1e_bind_markers: bool,
    patch_bap14_combined_auth: bool,
    patch_bap14_preserve_auth: bool,
    patch_bap14_profile_update: bool,
    patch_bap14_profile_update_secondary: bool,
    patch_bap14_seed_selected_tuple: bool,
    patch_bap14_seed_selected_tuple_type4_bind: bool,
    patch_bap14_seed_selected_wrapper_type4_bind: bool,
    patch_bap14_seed_all_selected_wrapper_type4_bind: bool,
    patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry: bool,
    patch_bap14_seed_all_selected_wrapper_type4_bind_render_record: bool,
    patch_bap14_render_record_table_key: bool,
    patch_fun_007fd188_markers: bool,
    patch_fun_00804bcc_markers: bool,
    patch_fun_007fd628_final_lookup_bypass: bool,
    patch_raw_1d_state_guard: bool,
    patch_profile_bind_markers: bool,
    patch_profile_update_markers: bool,
    patch_stage8_error7_gate: bool,
    patch_post_bap_ui_waits: bool,
    patch_stage22_readiness: bool,
    patch_stage24_ui_wait: bool,
    patch_stage24_restore_ui_mask_wait: bool,
    patch_stage24_restore_ui_wait: bool,
    patch_stage24_restore_ui_sync: bool,
    patch_stage24_param39_mask_wait: bool,
    patch_stage24_param39_root_mask_bits: bool,
    patch_stage24_param39_blocker_mask_bits: bool,
    patch_stage24_param0_clear_wait_flags: bool,
    patch_stage24_param5_clear_wait_flags: bool,
    patch_stage25_skip_stage26: bool,
    patch_stage25_restore_stage26: bool,
    patch_stage26_profile_gate: bool,
    patch_stage27_mask_wait: bool,
    patch_stage27_ready_handoff: bool,
    patch_stage34_timer_handoff: bool,
    patch_stage28_final_gate: bool,
    patch_stage29_async_wait: bool,
    patch_stage29_force_stage30: bool,
    patch_stage30_suppress_error_loop: bool,
    patch_stage30_force_stage31_on_account_miss: bool,
    patch_stage32_force_stage33: bool,
    patch_stage32_force_success_wait: bool,
    patch_stage32_force_after_update: bool,
    patch_stage33_force_stage29: bool,
    patch_stage33_async_wait: bool,
    patch_profile_wrapper_ready: bool,
    patch_profile_ready_helpers: bool,
    patch_activity_setter_profile_gate: bool,
    patch_stage35_early_profile_gate: bool,
    patch_stage35_profile_update_busy_gate: bool,
    patch_stage35_profile_update_gates: bool,
    patch_stage35_profile_update_force_final: bool,
    patch_stage35_force_state3_setup: bool,
    patch_stage35_force_stage24_handoff: bool,
    patch_stage35_suppress_activity_handoff: bool,
    patch_stage35_force_activity26: bool,
    patch_stage35_force_selected_block: bool,
    patch_stage35_force_activity26_state_only: bool,
    patch_stage35_restore_activity_gate: bool,
    patch_stage35_force_stage24_param5: bool,
    patch_stage35_current_selection_id1: bool,
    patch_stage35_render_mode_ready: bool,
    patch_stage35_render_seed_list: bool,
    patch_stage35_render_seed_list_data_only: bool,
    patch_stage35_render_seed_nonzero_qwords: bool,
    patch_stage35_render_seed_preserve_qwords: bool,
    patch_frontend_mode7_attach_gates: bool,
    patch_stage35_activity_detail_ready: bool,
    patch_stage35_byte_state: bool,
    patch_stage35_flow_markers: bool,
    patch_stage35_selected_lookup_markers: bool,
    patch_stage35_render_markers: bool,
    patch_character_list_ui_key: bool,
    patch_character_list_ui_markers: bool,
    patch_stage35_update_markers: bool,
    patch_profile_list_helper_markers: bool,
    patch_profile_list_helper_first_validator_gate: bool,
    patch_profile_list_helper_second_validator_gate: bool,
    patch_stage35_late_update_markers: bool,
    patch_stage35_active_post_update_markers: bool,
    patch_stage35_final_ready_gate: bool,
    patch_stage35_suppress_final_handoff: bool,
    patch_stage35_restore_final_handoff: bool,
    patch_stage35_final_activity_only: bool,
    patch_stage35_handoff_markers: bool,
    patch_bap7b_child_markers: bool,
    keep_bap_substate_workflow: bool,
    patch_bap_to_profile_setup: bool,
    patch_transition_probe: bool,
    patch_cleanup_probe: bool,
    patch_transition_helper_probe: bool,
    dry_run: bool,
) -> None:
    if patch_transition_helper_probe and (patch_transition_probe or patch_cleanup_probe):
        raise RuntimeError(
            "--patch-transition-helper-probe replaces the transition/cleanup wrappers; "
            "do not combine it with --patch-transition-probe or --patch-cleanup-probe"
        )
    if patch_stage25_skip_stage26 and patch_stage25_restore_stage26:
        raise RuntimeError(
            "--patch-stage25-skip-stage26 and --patch-stage25-restore-stage26 "
            "patch the same stage-25 handoff instruction"
        )
    if patch_stage29_async_wait and patch_stage29_force_stage30:
        raise RuntimeError(
            "--patch-stage29-async-wait and --patch-stage29-force-stage30 patch the same branch; "
            "choose one for a given trial"
        )
    if patch_stage24_ui_wait and patch_stage24_restore_ui_mask_wait:
        raise RuntimeError(
            "--patch-stage24-ui-wait and --patch-stage24-restore-ui-mask-wait "
            "patch the same branch; choose one"
        )
    if patch_stage24_ui_wait and patch_stage24_restore_ui_wait:
        raise RuntimeError(
            "--patch-stage24-ui-wait and --patch-stage24-restore-ui-wait "
            "patch overlapping stage-24 UI wait instructions; choose one"
        )
    if patch_stage24_restore_ui_mask_wait and patch_stage24_restore_ui_wait:
        raise RuntimeError(
            "--patch-stage24-restore-ui-mask-wait and --patch-stage24-restore-ui-wait "
            "patch the same branch; choose one"
        )
    if patch_stage24_ui_wait and patch_stage24_restore_ui_sync:
        raise RuntimeError(
            "--patch-stage24-ui-wait and --patch-stage24-restore-ui-sync "
            "patch overlapping stage-24 instructions; choose one"
        )
    if patch_stage24_restore_ui_wait and patch_stage24_restore_ui_sync:
        raise RuntimeError(
            "--patch-stage24-restore-ui-wait and --patch-stage24-restore-ui-sync "
            "patch overlapping stage-24 instructions; choose one"
        )
    if patch_stage24_param39_mask_wait and (
        patch_stage24_ui_wait
        or patch_stage24_restore_ui_mask_wait
        or patch_stage24_restore_ui_wait
    ):
        raise RuntimeError(
            "--patch-stage24-param39-mask-wait patches the stage-24 mask branch; "
            "do not combine it with other stage-24 UI wait branch patch flags"
        )
    if patch_stage24_param39_root_mask_bits and patch_stage24_param39_blocker_mask_bits:
        raise RuntimeError(
            "--patch-stage24-param39-root-mask-bits and "
            "--patch-stage24-param39-blocker-mask-bits patch the same stage-24 instruction; "
            "choose one"
        )
    if sum((
        bool(patch_stage35_profile_update_busy_gate),
        bool(patch_stage35_profile_update_gates),
        bool(patch_stage35_profile_update_force_final),
    )) > 1:
        raise RuntimeError(
            "--patch-stage35-profile-update-busy-gate, --patch-stage35-profile-update-gates, "
            "and --patch-stage35-profile-update-force-final patch overlapping branches; choose one"
        )
    if sum((
        bool(patch_stage35_force_stage24_handoff),
        bool(patch_stage35_suppress_activity_handoff),
    )) > 1:
        raise RuntimeError(
            "--patch-stage35-force-stage24-handoff and "
            "--patch-stage35-suppress-activity-handoff patch the same branch; choose one"
        )
    if sum((
        bool(patch_stage35_force_activity26),
        bool(patch_stage35_force_selected_block),
        bool(patch_stage35_force_activity26_state_only),
        bool(patch_stage35_restore_activity_gate),
    )) > 1:
        raise RuntimeError(
            "--patch-stage35-force-activity26, --patch-stage35-force-selected-block, "
            "--patch-stage35-force-activity26-state-only, and "
            "--patch-stage35-restore-activity-gate patch the same branch; choose one"
        )
    if sum((
        bool(patch_stage35_final_ready_gate),
        bool(patch_stage35_suppress_final_handoff),
        bool(patch_stage35_restore_final_handoff),
    )) > 1:
        raise RuntimeError(
            "--patch-stage35-final-ready-gate, --patch-stage35-suppress-final-handoff, "
            "and --patch-stage35-restore-final-handoff "
            "patch the same branch; choose one"
        )
    if patch_stage35_render_seed_list and patch_stage35_render_seed_list_data_only:
        raise RuntimeError(
            "--patch-stage35-render-seed-list and "
            "--patch-stage35-render-seed-list-data-only patch the same branch; choose one"
        )
    if patch_stage35_render_seed_nonzero_qwords and patch_stage35_render_seed_preserve_qwords:
        raise RuntimeError(
            "--patch-stage35-render-seed-nonzero-qwords and "
            "--patch-stage35-render-seed-preserve-qwords patch the same stores; choose one"
        )
    if patch_bap14_combined_auth and (
        patch_bap14_preserve_auth
        or patch_bap14_profile_update
        or patch_bap14_profile_update_secondary
        or patch_bap14_seed_selected_tuple
        or patch_bap14_seed_selected_tuple_type4_bind
        or patch_bap14_seed_selected_wrapper_type4_bind
        or patch_bap14_seed_all_selected_wrapper_type4_bind
        or patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry
        or patch_bap14_seed_all_selected_wrapper_type4_bind_render_record
    ):
        raise RuntimeError(
            "--patch-bap14-combined-auth patches the same BAP 0x14 entry as the preserved-auth variants; "
            "choose one for a given trial"
        )
    if sum((
        bool(patch_bap14_preserve_auth),
        bool(patch_bap14_profile_update),
        bool(patch_bap14_profile_update_secondary),
        bool(patch_bap14_seed_selected_tuple),
        bool(patch_bap14_seed_selected_tuple_type4_bind),
        bool(patch_bap14_seed_selected_wrapper_type4_bind),
        bool(patch_bap14_seed_all_selected_wrapper_type4_bind),
        bool(patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry),
        bool(patch_bap14_seed_all_selected_wrapper_type4_bind_render_record),
    )) > 1:
        raise RuntimeError(
            "--patch-bap14-preserve-auth and the profile-update variants patch the same BAP 0x14 cave; "
            "choose one for a given trial"
        )
    if patch_raw_1e_bind_markers and not patch_bap_raw_auth_direct_1e:
        raise RuntimeError(
            "--patch-raw-1e-bind-markers uses the bypassed tail of the direct 0x12d trampoline; "
            "combine it with --patch-bap-raw-auth-direct-1e"
        )
    if patch_stage35_flow_markers:
        if not patch_profile_wrapper_ready:
            raise RuntimeError(
                "--patch-stage35-flow-markers forces execution into the selected-data path; "
                "combine it with --patch-profile-wrapper-ready"
            )
        if any((
            patch_stage35_early_profile_gate,
            patch_stage35_force_state3_setup,
            patch_stage35_force_stage24_handoff,
            patch_stage35_suppress_activity_handoff,
            patch_stage35_force_activity26,
            patch_stage35_force_selected_block,
            patch_stage35_force_activity26_state_only,
            patch_stage35_restore_activity_gate,
            patch_stage35_byte_state,
        )):
            raise RuntimeError(
                "--patch-stage35-flow-markers patches the same stage-35 control flow as the "
                "stage-35 force/bypass flags; choose the marker patch or the force flags"
            )
    if patch_profile_bind_markers and patch_stage35_flow_markers:
        raise RuntimeError(
            "--patch-profile-bind-markers and --patch-stage35-flow-markers use the same cave; "
            "choose one marker patch for a given trial"
        )
    if patch_stage35_selected_lookup_markers and patch_bap7b_child_markers:
        raise RuntimeError(
            "--patch-stage35-selected-lookup-markers and --patch-bap7b-child-markers use the same cave; "
            "choose one marker patch for a given trial"
        )
    if (
        patch_bap14_seed_selected_wrapper_type4_bind
        or patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry
    ) and (
        patch_stage35_selected_lookup_markers or patch_bap7b_child_markers
    ):
        raise RuntimeError(
            "--patch-bap14-seed-selected-wrapper-type4-bind extends past the older BAP 0x14 cave "
            "and overlaps the stage-35/BAP7B marker cave; test these in separate runs"
        )
    if (
        patch_bap14_profile_update
        or patch_bap14_profile_update_secondary
        or patch_bap14_seed_selected_tuple
        or patch_bap14_seed_selected_tuple_type4_bind
        or patch_bap14_seed_selected_wrapper_type4_bind
        or patch_bap14_seed_all_selected_wrapper_type4_bind
        or patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry
    ) and (
        patch_profile_bind_markers or patch_stage35_flow_markers
    ):
        raise RuntimeError(
            "the BAP 0x14 profile-update variants extend into the shared marker cave area; "
            "do not combine it with --patch-profile-bind-markers or --patch-stage35-flow-markers"
        )
    if (
        patch_bap14_profile_update_secondary
        or patch_bap14_seed_selected_tuple
        or patch_bap14_seed_selected_tuple_type4_bind
        or patch_bap14_seed_selected_wrapper_type4_bind
        or patch_bap14_seed_all_selected_wrapper_type4_bind
        or patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry
    ) and patch_profile_update_markers:
        raise RuntimeError(
            "the BAP 0x14 secondary/selected-tuple profile update variants overlap "
            "the profile-update marker caves; test them in separate runs"
        )
    if patch_profile_update_markers and (patch_profile_bind_markers or patch_stage35_flow_markers):
        raise RuntimeError(
            "--patch-profile-update-markers uses the same shared cave range as the profile-bind/stage-35 markers; "
            "choose one marker patch for a given trial"
        )
    stage32_patch_count = sum((
        bool(patch_stage32_force_stage33),
        bool(patch_stage32_force_success_wait),
        bool(patch_stage32_force_after_update),
    ))
    if stage32_patch_count > 1:
        raise RuntimeError(
            "--patch-stage32-force-stage33, --patch-stage32-force-success-wait, and "
            "--patch-stage32-force-after-update patch the same branch; "
            "choose one for a given trial"
        )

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
            Patch(
                name="BAP connection state check",
                va=BAP_CONNECTION_STATE_BRANCH_VA,
                old=BAP_CONNECTION_STATE_BRANCH_OLD,
                new=BAP_CONNECTION_STATE_BRANCH_NEW,
                summary="diagnostic: treat primary outbound BAP connection as established",
            ),
            Patch(
                name="BAP setup failure branch",
                va=BAP_SETUP_FAILURE_BRANCH_VA,
                old=BAP_SETUP_FAILURE_BRANCH_OLD,
                new=BAP_SETUP_FAILURE_BRANCH_NEW,
                summary="diagnostic: skip direct BAP setup cleanup with error 0xa0",
            ),
            Patch(
                name="BAP timeout failure branch",
                va=BAP_TIMEOUT_FAILURE_BRANCH_VA,
                old=BAP_TIMEOUT_FAILURE_BRANCH_OLD,
                new=BAP_TIMEOUT_FAILURE_BRANCH_NEW,
                summary="diagnostic: skip direct BAP timeout cleanup with error 0xa0",
            ),
            Patch(
                name="BAP global failure branch",
                va=BAP_GLOBAL_FAILURE_BRANCH_VA,
                old=BAP_GLOBAL_FAILURE_BRANCH_OLD,
                new=BAP_GLOBAL_FAILURE_BRANCH_NEW,
                summary="diagnostic: treat local BAP sign-in completion as success",
            ),
            Patch(
                name="BAP child success branch",
                va=BAP_CHILD_SUCCESS_BRANCH_VA,
                old=BAP_CHILD_SUCCESS_BRANCH_OLD,
                new=BAP_CHILD_SUCCESS_BRANCH_NEW,
                summary="diagnostic: skip BAP child connection/readiness cleanup paths",
            ),
            Patch(
                name="investment sign-in failure branch",
                va=INVESTMENT_FAILURE_BRANCH_VA,
                old=INVESTMENT_FAILURE_BRANCH_OLD,
                new=INVESTMENT_FAILURE_BRANCH_NEW,
                summary="diagnostic: treat local investment sign-in completion as success",
            ),
        ])
        if not keep_bap_substate_workflow:
            patches.append(Patch(
                name="BAP substate-complete transition",
                va=BAP_SUBSTATE_DONE_BRANCH_VA,
                old=BAP_SUBSTATE_DONE_BRANCH_OLD,
                new=BAP_SUBSTATE_DONE_BRANCH_NEW,
                summary="diagnostic: advance directly to investment sign-in once BAP substates complete",
            ))
        if patch_bap_to_profile_setup:
            patches.append(Patch(
                name="BAP success stage target",
                va=BAP_SUCCESS_STAGE_VA,
                old=BAP_SUCCESS_STAGE_OLD,
                new=BAP_SUCCESS_STAGE_PROFILE_NEW,
                summary="diagnostic: skip the BAP child/readiness stage and advance to decimal stage 20",
            ))
    if patch_bap_task_error_cleanup:
        patches.append(Patch(
            name="BAP task-error cleanup branch",
            va=BAP_TASK_ERROR_CLEANUP_BRANCH_VA,
            old=BAP_TASK_ERROR_CLEANUP_BRANCH_OLD,
            new=BAP_TASK_ERROR_CLEANUP_BRANCH_NEW,
            summary="diagnostic: skip direct stage-18 task-error cleanup and continue scanning tasks",
        ))
    if patch_bap_child_state5_advance:
        patches.append(Patch(
            name="BAP child substate-5 advance",
            va=BAP_CHILD_STATE5_ADVANCE_VA,
            old=BAP_CHILD_STATE5_ADVANCE_OLD,
            new=BAP_CHILD_STATE5_ADVANCE_NEW,
            summary="diagnostic: force stage-19 substate 5 to advance to substate 6",
        ))
    if patch_bap_child_state6_advance:
        patches.append(Patch(
            name="BAP child substate-6 advance",
            va=BAP_CHILD_STATE6_ADVANCE_VA,
            old=BAP_CHILD_STATE6_ADVANCE_OLD,
            new=BAP_CHILD_STATE6_ADVANCE_NEW,
            summary="diagnostic: force stage-19 substate 6 to advance to substate 7",
        ))
    if patch_bap_hmac_verify:
        patches.append(Patch(
            name="BAP HMAC/SHA256 verifier",
            va=BAP_HMAC_VERIFY_VA,
            old=BAP_HMAC_VERIFY_OLD,
            new=BAP_HMAC_VERIFY_NEW,
            summary="diagnostic: force BAP encrypted-session record signature verification to succeed",
        ))
    if patch_bap_preserve_failed_record:
        patches.append(Patch(
            name="BAP failed-record clear",
            va=BAP_RECORD_FAILURE_CLEAR_VA,
            old=BAP_RECORD_FAILURE_CLEAR_OLD,
            new=BAP_RECORD_FAILURE_CLEAR_NEW,
            summary="diagnostic: preserve the failed encrypted-session record in memory for inspection",
        ))
    if patch_bap_raw_auth_trampolines:
        if not any((
            patch_bap14_combined_auth,
            patch_bap14_preserve_auth,
            patch_bap14_profile_update,
            patch_bap14_profile_update_secondary,
            patch_bap14_seed_selected_tuple,
            patch_bap14_seed_selected_tuple_type4_bind,
            patch_bap14_seed_selected_wrapper_type4_bind,
            patch_bap14_seed_all_selected_wrapper_type4_bind,
        )):
            patches.append(Patch(
                name="BAP 0x14 raw 0x1d trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_RAW_1D_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: route parsed BAP 0x14 payloads into the raw "
                    "account-state callback 0x00828938"
                ),
            ))
        if not patch_bap_raw_auth_direct_1e:
            patches.append(Patch(
                name="BAP 0x12d raw 0x1e trampoline",
                va=BAP12D_RAW_1E_TRAMPOLINE_VA,
                old=BAP12D_RAW_1E_TRAMPOLINE_OLD,
                new=BAP12D_RAW_1E_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: route parsed BAP 0x12d payloads into the raw "
                    "profile-bind callback 0x00828974"
                ),
            ))
    if patch_bap_raw_auth_direct_1e:
        patches.append(Patch(
            name="BAP 0x12d direct raw 0x1e profile-bind trampoline",
            va=BAP12D_RAW_1E_TRAMPOLINE_VA,
            old=BAP12D_DIRECT_1E_TRAMPOLINE_OLD,
            new=BAP12D_DIRECT_1E_TRAMPOLINE_NEW,
            summary=(
                "diagnostic: call 0x003052cc directly with account/private/current "
                "selectors 0 and parsed payload +0x10"
            ),
        ))
    if patch_bap14_combined_auth:
        patches.extend([
            Patch(
                name="BAP 0x14 combined raw auth trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_COMBINED_AUTH_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: route the known-working BAP 0x14 handler path "
                    "through raw 0x1d and then direct 0x003052cc"
                ),
            ),
            Patch(
                name="BAP 0x14 combined raw auth cave",
                va=BAP14_COMBINED_AUTH_CAVE_VA,
                old=BAP14_COMBINED_AUTH_CAVE_OLD,
                new=BAP14_COMBINED_AUTH_CAVE_NEW,
                summary="diagnostic: combined raw 0x1d plus direct raw 0x1e call body",
            ),
        ])
    if patch_bap14_preserve_auth:
        patches.extend([
            Patch(
                name="BAP 0x14 preserved raw auth trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: route BAP 0x14 through raw auth binding first, "
                    "then resume the original 0x14 handler body"
                ),
            ),
            Patch(
                name="BAP 0x14 preserved raw auth cave",
                va=BAP14_PRESERVE_AUTH_CAVE_VA,
                old=BAP14_PRESERVE_AUTH_CAVE_OLD,
                new=BAP14_PRESERVE_AUTH_CAVE_NEW,
                summary="diagnostic: raw 0x1d plus direct raw 0x1e before original BAP 0x14 logic",
            ),
        ])
    if patch_bap14_profile_update:
        patches.extend([
            Patch(
                name="BAP 0x14 profile-update trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: route BAP 0x14 through raw auth binding and "
                    "a local profile update before resuming the original handler"
                ),
            ),
            Patch(
                name="BAP 0x14 profile-update cave",
                va=BAP14_PRESERVE_AUTH_CAVE_VA,
                old=BAP14_PROFILE_UPDATE_CAVE_OLD_FROM_EMPTY,
                new=BAP14_PROFILE_UPDATE_CAVE_NEW,
                summary=(
                    "diagnostic: after profile bind, call 0x00813d04(profile0,0,0,0,0) "
                    "to let the client build selected/profile state"
                ),
                alternative_old=(BAP14_PROFILE_UPDATE_CAVE_OLD_FROM_PRESERVE,),
            ),
        ])
    if patch_bap14_profile_update_secondary:
        patches.extend([
            Patch(
                name="BAP 0x14 primary+secondary profile-update trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: route BAP 0x14 through raw auth binding and "
                    "primary+secondary local profile updates before resuming the original handler"
                ),
            ),
            Patch(
                name="BAP 0x14 primary+secondary profile-update cave",
                va=BAP14_PRESERVE_AUTH_CAVE_VA,
                old=BAP14_PROFILE_UPDATE_BOTH_CAVE_OLD_FROM_EMPTY,
                new=BAP14_PROFILE_UPDATE_BOTH_CAVE_NEW,
                summary=(
                    "diagnostic: call 0x00813d04 for profile_global+0x10 and "
                    "profile_global+0x23280 before original BAP 0x14 logic"
                ),
                alternative_old=(
                    BAP14_PROFILE_UPDATE_BOTH_CAVE_OLD_FROM_PRESERVE,
                    BAP14_PROFILE_UPDATE_BOTH_CAVE_OLD_FROM_PRIMARY,
                ),
            ),
        ])
    if patch_bap14_seed_selected_tuple:
        patches.extend([
            Patch(
                name="BAP 0x14 selected-tuple seed trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: bind account/profile state, seed the active selected tuple, "
                    "run profile updates, then resume the original BAP 0x14 handler"
                ),
            ),
            Patch(
                name="BAP 0x14 selected-tuple seed cave",
                va=BAP14_PRESERVE_AUTH_CAVE_VA,
                old=BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_EMPTY,
                new=BAP14_SELECTED_TUPLE_SEED_CAVE_NEW,
                summary=(
                    "diagnostic: seed the observed live profile selected tuple "
                    "and run 0x00813d04 on the active and slot-0 profiles"
                ),
                alternative_old=(
                    BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_PRESERVE,
                    BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_PRIMARY,
                    BAP14_SELECTED_TUPLE_SEED_CAVE_OLD_FROM_BOTH,
                    BAP14_SELECTED_TUPLE_SEED_BAD_CAVE_OLD,
                    BAP14_SELECTED_TUPLE_SEED_HARDCODED_CAVE_OLD,
                ),
            ),
        ])
    if patch_bap14_seed_selected_tuple_type4_bind:
        patches.extend([
            Patch(
                name="BAP 0x14 selected-tuple/type4-bind trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: bind account/profile state, seed the active selected tuple, "
                    "bind parent type 4/key 1, then resume the original BAP 0x14 handler"
                ),
            ),
            Patch(
                name="BAP 0x14 selected-tuple/type4-bind cave",
                va=BAP14_PRESERVE_AUTH_CAVE_VA,
                old=BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_EMPTY,
                new=BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_NEW,
                summary=(
                    "diagnostic: seed selected tuple, update profiles, call raw 0x2c "
                    "handler 0x0041c554 with parent type 4/key 1/state 2, then resume 0x14"
                ),
                alternative_old=(
                    BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_SELECTED,
                    BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_PRESERVE,
                    BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_PRIMARY,
                    BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_BOTH,
                    BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_BAD,
                    BAP14_SELECTED_TUPLE_TYPE4_BIND_CAVE_OLD_FROM_HARDCODED,
                ),
            ),
        ])
    if patch_bap14_seed_selected_wrapper_type4_bind:
        patches.extend([
            Patch(
                name="BAP 0x14 selected-wrapper/type4-bind trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: bind account/profile state, seed selected tuple/wrappers, "
                    "bind parent type 4/key 1, then resume the original BAP 0x14 handler"
                ),
                alternative_old=(BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,),
            ),
            Patch(
                name="BAP 0x14 selected-wrapper/type4-bind cave",
                va=BAP14_PRESERVE_AUTH_CAVE_VA,
                old=BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_EMPTY,
                new=BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_NEW,
                summary=(
                    "diagnostic: seed selected tuple, run profile updates, directly mark "
                    "slot-0/active selected-data wrappers valid, call raw 0x2c type4 bind, "
                    "then resume 0x14"
                ),
                alternative_old=(
                    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_TYPE4_BIND,
                    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_SELECTED,
                    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_PRESERVE,
                    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_PRIMARY,
                    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_BOTH,
                    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_BAD,
                    BAP14_SELECTED_TUPLE_WRAPPER_TYPE4_BIND_CAVE_OLD_FROM_HARDCODED,
                ),
            ),
        ])
    if patch_bap14_seed_all_selected_wrapper_type4_bind:
        patches.extend([
            Patch(
                name="BAP 0x14 all-slot selected-wrapper/type4-bind trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: bind account/profile state, seed selected tuple/wrappers "
                    "for slots 0/1/2, bind parent type 4/key 1, then resume 0x14"
                ),
                alternative_old=(BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,),
            ),
            Patch(
                name="BAP 0x14 all-slot selected-wrapper/type4-bind cave",
                va=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA,
                old=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW,
                summary=(
                    "diagnostic: full preserved-auth cave in a larger zero region; "
                    "seeds slot-1 state 6/wrapper in addition to slot-0 and slot-2"
                ),
            ),
        ])
    if patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry:
        patches.extend([
            Patch(
                name="BAP 0x14 all-slot wrapper/type4-bind/render-entry trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: seed selected wrappers, bind parent type 4/key 1, "
                    "force one FUN_00805288 render-list entry, then resume 0x14"
                ),
                alternative_old=(BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,),
            ),
            Patch(
                name="BAP 0x14 all-slot selected-wrapper/type4-bind cave",
                va=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA,
                old=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW,
                summary=(
                    "diagnostic: full preserved-auth cave in a larger zero region; "
                    "seeds slot-1 state 6/wrapper in addition to slot-0 and slot-2"
                ),
            ),
            Patch(
                name="BAP 0x14 render-entry tail branch",
                va=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_VA,
                old=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_RENDER_ENTRY_NEW,
                summary=(
                    "diagnostic: divert the all-slot cave return through the "
                    "forced render-entry cave"
                ),
            ),
            Patch(
                name="BAP 0x14 forced render-entry cave",
                va=BAP14_FORCED_RENDER_ENTRY_CAVE_VA,
                old=BAP14_FORCED_RENDER_ENTRY_CAVE_OLD,
                new=BAP14_FORCED_RENDER_ENTRY_CAVE_NEW,
                summary=(
                    "diagnostic: call FUN_00805288 with a stable key and six "
                    "nonzero qwords, then resume the original BAP 0x14 body"
                ),
            ),
        ])
    if patch_bap14_seed_all_selected_wrapper_type4_bind_render_record:
        render_record_cave_new = (
            BAP14_FORCED_RENDER_RECORD_TABLE_KEY_CAVE_NEW
            if patch_bap14_render_record_table_key
            else BAP14_FORCED_RENDER_RECORD_CAVE_NEW
        )
        patches.extend([
            Patch(
                name="BAP 0x14 all-slot wrapper/type4-bind/render-record trampoline",
                va=BAP14_RAW_1D_TRAMPOLINE_VA,
                old=BAP14_RAW_1D_TRAMPOLINE_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: seed selected wrappers, bind parent type 4/key 1, "
                    "feed one synthetic record through FUN_007fd628, then resume 0x14"
                ),
                alternative_old=(BAP14_PRESERVE_AUTH_TRAMPOLINE_NEW,),
            ),
            Patch(
                name="BAP 0x14 all-slot selected-wrapper/type4-bind cave",
                va=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_VA,
                old=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_CAVE_NEW,
                summary=(
                    "diagnostic: full preserved-auth cave in a larger zero region; "
                    "seeds slot-1 state 6/wrapper in addition to slot-0 and slot-2"
                ),
            ),
            Patch(
                name="BAP 0x14 render-record tail branch",
                va=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_VA,
                old=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_OLD,
                new=BAP14_ALL_SLOT_WRAPPER_TYPE4_BIND_RETURN_BRANCH_RENDER_RECORD_NEW,
                summary=(
                    "diagnostic: divert the all-slot cave return through the "
                    "forced render-record cave"
                ),
            ),
            Patch(
                name="BAP 0x14 forced render-record cave",
                va=BAP14_FORCED_RENDER_RECORD_CAVE_VA,
                old=b"\x00" * len(render_record_cave_new),
                new=render_record_cave_new,
                summary=(
                    "diagnostic: call FUN_007fd628 with a minimal synthetic "
                    "character-list record, then resume the original BAP 0x14 body"
                    + (" using table-derived key" if patch_bap14_render_record_table_key else " using unique key")
                ),
            ),
        ])
    if patch_fun_007fd188_markers:
        for index, (reason, site_va, _return_va, label) in enumerate(FUN_007FD188_RETURN6_SITES):
            patches.append(Patch(
                name=f"FUN_007fd188 return-6 marker {reason:#x}",
                va=site_va,
                old=FUN_007FD188_RETURN6_OLD,
                new=ppc_branch(
                    site_va,
                    FUN_007FD188_MARKER_CAVE_VA
                    + FUN_007FD188_MARKER_SLOT_SIZE * index,
                ),
                summary=f"diagnostic: record {label} before preserving return code 6",
            ))
        patches.append(Patch(
            name="FUN_007fd188 return-6 marker cave",
            va=FUN_007FD188_MARKER_CAVE_VA,
            old=FUN_007FD188_MARKER_CAVE_OLD,
            new=FUN_007FD188_MARKER_CAVE_NEW,
            summary=(
                "diagnostic: record return-code-6 reason and live registers at "
                f"{FUN_007FD188_MARKER_BASE_VA:#x}"
            ),
        ))
    if patch_fun_00804bcc_markers:
        patches.extend([
            Patch(
                name="FUN_00804bcc return marker branch",
                va=FUN_00804BCC_RETURN_MARKER_SITE_VA,
                old=FUN_00804BCC_RETURN_MARKER_SITE_OLD,
                new=ppc_branch(
                    FUN_00804BCC_RETURN_MARKER_SITE_VA,
                    FUN_00804BCC_RETURN_MARKER_CAVE_VA,
                ),
                summary=(
                    "diagnostic: record the final character-list slot lookup state "
                    "before preserving FUN_00804bcc's return value"
                ),
            ),
            Patch(
                name="FUN_00804bcc return marker cave",
                va=FUN_00804BCC_RETURN_MARKER_CAVE_VA,
                old=FUN_00804BCC_RETURN_MARKER_CAVE_OLD,
                new=FUN_00804BCC_RETURN_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: capture computed key, slot-0 key, active count/mask, "
                    f"and result at {FUN_00804BCC_RETURN_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_fun_007fd628_final_lookup_bypass:
        patches.extend([
            Patch(
                name="FUN_007fd628 final lookup miss bypass",
                va=FUN_007FD628_FINAL_LOOKUP_FAIL_SITE_VA,
                old=FUN_007FD628_FINAL_LOOKUP_FAIL_SITE_OLD,
                new=ppc_branch(
                    FUN_007FD628_FINAL_LOOKUP_FAIL_SITE_VA,
                    FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_VA,
                ),
                summary=(
                    "diagnostic: when the final render-list lookup fails, reuse the "
                    "slot index just written instead of returning 0x0c"
                ),
            ),
            Patch(
                name="FUN_007fd628 final lookup miss bypass cave",
                va=FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_VA,
                old=FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_OLD,
                new=FUN_007FD628_FINAL_LOOKUP_BYPASS_CAVE_NEW,
                summary=(
                    "diagnostic: record the fallback at "
                    f"{FUN_007FD628_FINAL_LOOKUP_BYPASS_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_raw_1e_bind_markers:
        patches.extend([
            Patch(
                name="raw 0x1e bind marker branch 1",
                va=RAW_1E_MARKER_1_BRANCH_VA,
                old=RAW_1E_MARKER_1_BRANCH_OLD,
                new=RAW_1E_MARKER_1_BRANCH_NEW,
                summary="diagnostic: marker before the FUN_0066c2d4 profile-bind branch",
            ),
            Patch(
                name="raw 0x1e bind marker branch 2",
                va=RAW_1E_MARKER_2_BRANCH_VA,
                old=RAW_1E_MARKER_2_BRANCH_OLD,
                new=RAW_1E_MARKER_2_BRANCH_NEW,
                summary="diagnostic: marker around the private-handle == -1 branch",
            ),
            Patch(
                name="raw 0x1e bind marker branch 3",
                va=RAW_1E_MARKER_3_BRANCH_VA,
                old=RAW_1E_MARKER_3_BRANCH_OLD,
                new=RAW_1E_MARKER_3_BRANCH_NEW,
                summary="diagnostic: marker around the profile-object == 0 branch",
            ),
            Patch(
                name="raw 0x1e bind marker branch 4",
                va=RAW_1E_MARKER_4_BRANCH_VA,
                old=RAW_1E_MARKER_4_BRANCH_OLD,
                new=RAW_1E_MARKER_4_BRANCH_NEW,
                summary="diagnostic: marker around the current-handle == -1 branch",
            ),
            Patch(
                name="raw 0x1e bind marker success store",
                va=RAW_1E_MARKER_5_STORE_VA,
                old=RAW_1E_MARKER_5_STORE_OLD,
                new=RAW_1E_MARKER_5_STORE_NEW,
                summary="diagnostic: marker at the account_record+0x8e0 success store",
            ),
            Patch(
                name="raw 0x1e bind marker cave",
                va=RAW_1E_MARKER_CAVE_VA,
                old=RAW_1E_MARKER_CAVE_OLD,
                new=RAW_1E_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve original raw 0x1e branch/store behavior "
                    f"while writing markers at {RAW_1E_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_raw_1d_state_guard:
        patches.append(Patch(
            name="raw 0x1d account-state guard",
            va=RAW_1D_STATE_GUARD_BRANCH_VA,
            old=RAW_1D_STATE_GUARD_BRANCH_OLD,
            new=RAW_1D_STATE_GUARD_BRANCH_NEW,
            summary=(
                "diagnostic: let raw 0x1d set account_record+0x8a0=6 even "
                "when FUN_0066c2d4() is false"
            ),
        ))
    if patch_profile_bind_markers:
        patches.extend([
            Patch(
                name="profile-bind marker branch 1",
                va=RAW_1E_MARKER_1_BRANCH_VA,
                old=RAW_1E_MARKER_1_BRANCH_OLD,
                new=PROFILE_BIND_MARKER_BRANCH_1_NEW,
                summary="diagnostic: marker around the FUN_0066c2d4 profile-bind branch",
            ),
            Patch(
                name="profile-bind marker branch 2",
                va=RAW_1E_MARKER_2_BRANCH_VA,
                old=RAW_1E_MARKER_2_BRANCH_OLD,
                new=PROFILE_BIND_MARKER_BRANCH_2_NEW,
                summary="diagnostic: marker around the private-handle == -1 branch",
            ),
            Patch(
                name="profile-bind marker branch 3",
                va=RAW_1E_MARKER_3_BRANCH_VA,
                old=RAW_1E_MARKER_3_BRANCH_OLD,
                new=PROFILE_BIND_MARKER_BRANCH_3_NEW,
                summary="diagnostic: marker around the profile-object == 0 branch",
            ),
            Patch(
                name="profile-bind marker branch 4",
                va=RAW_1E_MARKER_4_BRANCH_VA,
                old=RAW_1E_MARKER_4_BRANCH_OLD,
                new=PROFILE_BIND_MARKER_BRANCH_4_NEW,
                summary="diagnostic: marker around the current-handle == -1 branch",
            ),
            Patch(
                name="profile-bind marker success store",
                va=RAW_1E_MARKER_5_STORE_VA,
                old=RAW_1E_MARKER_5_STORE_OLD,
                new=PROFILE_BIND_MARKER_STORE_NEW,
                summary="diagnostic: marker at the account_record+0x8e0 success store",
            ),
            Patch(
                name="profile-bind marker cave",
                va=PROFILE_BIND_MARKER_CAVE_VA,
                old=PROFILE_BIND_MARKER_CAVE_OLD,
                new=PROFILE_BIND_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve profile-bind branch/store behavior "
                    f"while writing markers at {PROFILE_BIND_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_profile_update_markers:
        patches.extend([
            Patch(
                name="profile-update early marker branch",
                va=PROFILE_UPDATE_EARLY_MARKER_VA,
                old=PROFILE_UPDATE_EARLY_MARKER_OLD,
                new=PROFILE_UPDATE_EARLY_MARKER_NEW,
                summary="diagnostic: record the profile pointer match before the selected-state helper path",
            ),
            Patch(
                name="profile-update early marker cave",
                va=PROFILE_UPDATE_EARLY_MARKER_CAVE_VA,
                old=PROFILE_UPDATE_EARLY_MARKER_CAVE_OLD,
                new=PROFILE_UPDATE_EARLY_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve the profile-slot compare while writing "
                    f"markers at {PROFILE_UPDATE_MARKER_BASE_VA:#x}"
                ),
            ),
            Patch(
                name="profile-update state marker branch",
                va=PROFILE_UPDATE_STATE_MARKER_VA,
                old=PROFILE_UPDATE_STATE_MARKER_OLD,
                new=PROFILE_UPDATE_STATE_MARKER_NEW,
                summary="diagnostic: record the selected-state helper values before the r31 == 6 gate",
            ),
            Patch(
                name="profile-update state marker cave",
                va=PROFILE_UPDATE_STATE_MARKER_CAVE_VA,
                old=PROFILE_UPDATE_STATE_MARKER_CAVE_OLD,
                new=PROFILE_UPDATE_STATE_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve the r31 == 6 compare while writing "
                    f"markers at {PROFILE_UPDATE_MARKER_BASE_VA + 0x10:#x}"
                ),
            ),
        ])
    if patch_stage8_error7_gate:
        patches.append(Patch(
            name="stage-8 error-7 gate branch",
            va=STAGE8_ERROR7_GATE_BRANCH_VA,
            old=STAGE8_ERROR7_GATE_BRANCH_OLD,
            new=STAGE8_ERROR7_GATE_BRANCH_NEW,
            summary="diagnostic: ignore the local predicate that maps stage 8 to stage-24 error 0x7c",
        ))
    if patch_post_bap_ui_waits:
        patches.extend([
            Patch(
                name="post-BAP UI wait-1 assignment",
                va=POST_BAP_UI_WAIT1_ASSIGN_VA,
                old=POST_BAP_UI_WAIT1_ASSIGN_OLD,
                new=POST_BAP_UI_WAIT1_ASSIGN_NEW,
                summary="diagnostic: skip stage-20 local wait state 1",
            ),
            Patch(
                name="post-BAP UI wait-3 assignment",
                va=POST_BAP_UI_WAIT3_ASSIGN_VA,
                old=POST_BAP_UI_WAIT3_ASSIGN_OLD,
                new=POST_BAP_UI_WAIT3_ASSIGN_NEW,
                summary="diagnostic: skip stage-20 local wait state 3",
            ),
            Patch(
                name="post-BAP UI wait-5 assignment",
                va=POST_BAP_UI_WAIT5_ASSIGN_VA,
                old=POST_BAP_UI_WAIT5_ASSIGN_OLD,
                new=POST_BAP_UI_WAIT5_ASSIGN_NEW,
                summary="diagnostic: skip stage-20 local wait state 5",
            ),
        ])
    if patch_stage22_readiness:
        patches.extend([
            Patch(
                name="stage-22 early gate branch",
                va=STAGE22_EARLY_GATE_BRANCH_VA,
                old=STAGE22_EARLY_GATE_BRANCH_OLD,
                new=STAGE22_EARLY_GATE_BRANCH_NEW,
                summary="diagnostic: continue into the stage-22 local state machine while external gate is busy",
            ),
            Patch(
                name="stage-22 readiness branch",
                va=STAGE22_READY_BRANCH_VA,
                old=STAGE22_READY_BRANCH_OLD,
                new=STAGE22_READY_BRANCH_NEW,
                summary="diagnostic: treat stage-22 readiness code 6 as satisfied",
            ),
            Patch(
                name="stage-22 final status branch",
                va=STAGE22_STATUS_BRANCH_VA,
                old=STAGE22_STATUS_BRANCH_OLD,
                new=STAGE22_STATUS_BRANCH_NEW,
                summary="diagnostic: fall through to the original stage-23 transition",
            ),
        ])
    if patch_stage24_ui_wait:
        patches.extend([
            Patch(
                name="stage-24 UI update call",
                va=STAGE24_UI_UPDATE_CALL_VA,
                old=STAGE24_UI_UPDATE_CALL_OLD,
                new=STAGE24_UI_UPDATE_CALL_NEW,
                summary="diagnostic: skip the stage-24 UI mask update/synchronizer call",
            ),
            Patch(
                name="stage-24 UI mask wait branch",
                va=STAGE24_UI_MASK_WAIT_BRANCH_VA,
                old=STAGE24_UI_MASK_WAIT_BRANCH_OLD,
                new=STAGE24_UI_MASK_WAIT_BRANCH_NEW,
                summary="diagnostic: force stage-24 through the original next-stage transition path",
            ),
            Patch(
                name="stage-24 low target compare",
                va=STAGE24_UI_TARGET_SIGNEXT_VA,
                old=STAGE24_UI_TARGET_SIGNEXT_OLD,
                new=STAGE24_UI_TARGET_SIGNEXT_NEW,
                summary="diagnostic: check whether the forced stage-24 transition target is title/reset-ish",
            ),
            Patch(
                name="stage-24 low target branch",
                va=STAGE24_UI_PARAM_SIGNEXT_VA,
                old=STAGE24_UI_PARAM_SIGNEXT_OLD,
                new=STAGE24_UI_PARAM_SIGNEXT_NEW,
                summary="diagnostic: skip the forced stage-24 transition call when the target is <= 4",
            ),
        ])
    if patch_stage24_restore_ui_mask_wait:
        patches.append(Patch(
            name="stage-24 restore UI mask wait branch",
            va=STAGE24_UI_MASK_WAIT_BRANCH_VA,
            old=STAGE24_UI_MASK_WAIT_RESTORE_OLD,
            new=STAGE24_UI_MASK_WAIT_RESTORE_NEW,
            summary=(
                "diagnostic: restore only stage-24's original conditional mask wait "
                "branch after a derived build forced the transition path"
            ),
        ))
    if patch_stage24_restore_ui_wait:
        patches.extend([
            Patch(
                name="stage-24 restore UI update call",
                va=STAGE24_UI_UPDATE_CALL_VA,
                old=STAGE24_UI_UPDATE_CALL_RESTORE_OLD,
                new=STAGE24_UI_UPDATE_CALL_RESTORE_NEW,
                summary=(
                    "diagnostic: restore stage-24's original UI mask update/synchronizer "
                    "call after a derived build NOPed it"
                ),
            ),
            Patch(
                name="stage-24 restore UI mask wait branch",
                va=STAGE24_UI_MASK_WAIT_BRANCH_VA,
                old=STAGE24_UI_MASK_WAIT_RESTORE_OLD,
                new=STAGE24_UI_MASK_WAIT_RESTORE_NEW,
                summary=(
                    "diagnostic: restore stage-24's original conditional mask wait "
                    "branch after a derived build forced it"
                ),
            ),
            Patch(
                name="stage-24 restore target sign extension",
                va=STAGE24_UI_TARGET_SIGNEXT_VA,
                old=STAGE24_UI_TARGET_SIGNEXT_RESTORE_OLD,
                new=STAGE24_UI_TARGET_SIGNEXT_RESTORE_NEW,
                summary="diagnostic: restore stage-24's original target sign extension",
            ),
            Patch(
                name="stage-24 restore param sign extension",
                va=STAGE24_UI_PARAM_SIGNEXT_VA,
                old=STAGE24_UI_PARAM_SIGNEXT_RESTORE_OLD,
                new=STAGE24_UI_PARAM_SIGNEXT_RESTORE_NEW,
                summary="diagnostic: restore stage-24's original param sign extension",
            ),
        ])
    if patch_stage24_restore_ui_sync:
        patches.extend([
            Patch(
                name="stage-24 restore UI update call",
                va=STAGE24_UI_UPDATE_CALL_VA,
                old=STAGE24_UI_UPDATE_CALL_RESTORE_OLD,
                new=STAGE24_UI_UPDATE_CALL_RESTORE_NEW,
                summary=(
                    "diagnostic: restore stage-24's UI mask update/synchronizer "
                    "while leaving the current mask-wait branch patch in place"
                ),
            ),
            Patch(
                name="stage-24 restore target sign extension",
                va=STAGE24_UI_TARGET_SIGNEXT_VA,
                old=STAGE24_UI_TARGET_SIGNEXT_RESTORE_OLD,
                new=STAGE24_UI_TARGET_SIGNEXT_RESTORE_NEW,
                summary="diagnostic: restore stage-24's original target sign extension",
            ),
            Patch(
                name="stage-24 restore param sign extension",
                va=STAGE24_UI_PARAM_SIGNEXT_VA,
                old=STAGE24_UI_PARAM_SIGNEXT_RESTORE_OLD,
                new=STAGE24_UI_PARAM_SIGNEXT_RESTORE_NEW,
                summary="diagnostic: restore stage-24's original param sign extension",
            ),
        ])
    if patch_stage24_param39_mask_wait:
        patches.extend([
            Patch(
                name="stage-24 param-39 mask wait branch",
                va=STAGE24_UI_MASK_WAIT_BRANCH_VA,
                old=STAGE24_UI_MASK_WAIT_BRANCH_NEW,
                new=STAGE24_PARAM39_MASK_WAIT_BRANCH_NEW,
                summary=(
                    "diagnostic: keep the forced stage-24 transition for other params "
                    "but use the original mask wait when constructor param is 0x39"
                ),
            ),
            Patch(
                name="stage-24 param-39 mask wait cave",
                va=STAGE24_PARAM39_MASK_WAIT_CAVE_VA,
                old=STAGE24_PARAM39_MASK_WAIT_CAVE_OLD,
                new=STAGE24_PARAM39_MASK_WAIT_CAVE_NEW,
                summary=(
                    "diagnostic: param-gated stage-24 mask wait trampoline at "
                    f"{STAGE24_PARAM39_MASK_WAIT_CAVE_VA:#x}"
                ),
            ),
        ])
    if patch_stage24_param39_root_mask_bits:
        patches.extend([
            Patch(
                name="stage-24 param-39 root mask branch",
                va=STAGE24_PARAM39_ROOT_MASK_BITS_VA,
                old=STAGE24_PARAM39_ROOT_MASK_BITS_OLD,
                new=STAGE24_PARAM39_ROOT_MASK_BITS_BRANCH_NEW,
                summary=(
                    "diagnostic: route the post-sync stage-24 mask load through "
                    "a param-39-only root-bit shim"
                ),
            ),
            Patch(
                name="stage-24 param-39 root mask cave",
                va=STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA,
                old=STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_OLD,
                new=STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_NEW,
                summary=(
                    "diagnostic: for stage-24 param 0x39, record masks at "
                    f"{STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA:#x} and OR "
                    "bits 3/9/14 into the current mask"
                ),
            ),
        ])
    if patch_stage24_param39_blocker_mask_bits:
        patches.extend([
            Patch(
                name="stage-24 param-39 blocker mask branch",
                va=STAGE24_PARAM39_ROOT_MASK_BITS_VA,
                old=STAGE24_PARAM39_ROOT_MASK_BITS_OLD,
                new=STAGE24_PARAM39_ROOT_MASK_BITS_BRANCH_NEW,
                summary=(
                    "diagnostic: route the post-sync stage-24 mask load through "
                    "a param-39-only blocker-bit shim"
                ),
            ),
            Patch(
                name="stage-24 param-39 blocker mask cave",
                va=STAGE24_PARAM39_ROOT_MASK_BITS_CAVE_VA,
                old=STAGE24_PARAM39_BLOCKER_MASK_BITS_CAVE_OLD,
                new=STAGE24_PARAM39_BLOCKER_MASK_BITS_CAVE_NEW,
                summary=(
                    "diagnostic: for stage-24 param 0x39, record masks at "
                    f"{STAGE24_PARAM39_ROOT_MASK_BITS_MARKER_BASE_VA:#x} and OR "
                    "bits 3/5/9/14/29 into the current mask"
                ),
            ),
        ])
    if patch_stage24_param0_clear_wait_flags:
        patches.append(Patch(
            name="stage-24 param-0 constructor wait flags",
            va=STAGE24_PARAM0_CONSTRUCTOR_TABLE_VA,
            old=STAGE24_PARAM0_CONSTRUCTOR_TABLE_OLD,
            new=STAGE24_PARAM0_CONSTRUCTOR_TABLE_NEW,
            summary=(
                "diagnostic: for stage-24 param 0, skip the constructor block "
                "that sets wait flags 4|2 while leaving normal target computation intact"
            ),
        ))
    if patch_stage24_param5_clear_wait_flags:
        patches.append(Patch(
            name="stage-24 param-5 constructor wait flags",
            va=STAGE24_PARAM5_CONSTRUCTOR_TABLE_VA,
            old=STAGE24_PARAM5_CONSTRUCTOR_TABLE_OLD,
            new=STAGE24_PARAM5_CONSTRUCTOR_TABLE_NEW,
            summary=(
                "diagnostic: for stage-24 param 5, skip the constructor block "
                "that sets wait flags 4|2 while leaving normal target computation intact"
            ),
        ))
    if patch_stage25_skip_stage26:
        patches.append(Patch(
            name="stage-25 handoff target",
            va=STAGE25_HANDOFF_STAGE_VA,
            old=STAGE25_HANDOFF_STAGE_OLD,
            new=STAGE25_HANDOFF_STAGE_NEW,
            summary="diagnostic: hand off from stage 25 directly to decimal stage 27",
        ))
    if patch_stage25_restore_stage26:
        patches.append(Patch(
            name="stage-25 restore stage-26 handoff target",
            va=STAGE25_HANDOFF_STAGE_VA,
            old=STAGE25_HANDOFF_STAGE_RESTORE_OLD,
            new=STAGE25_HANDOFF_STAGE_RESTORE_NEW,
            summary=(
                "diagnostic: restore stage 25's original handoff from decimal "
                "stage 27 back to decimal stage 26"
            ),
        ))
    if patch_stage26_profile_gate:
        patches.append(Patch(
            name="stage-26 profile gate branch",
            va=STAGE26_PROFILE_GATE_BRANCH_VA,
            old=STAGE26_PROFILE_GATE_BRANCH_OLD,
            new=STAGE26_PROFILE_GATE_BRANCH_NEW,
            summary="diagnostic: continue past the stage-26 profile/global busy gate",
        ))
    if patch_stage27_mask_wait:
        patches.extend([
            Patch(
                name="stage-27 mask update call",
                va=STAGE27_MASK_UPDATE_CALL_VA,
                old=STAGE27_MASK_UPDATE_CALL_OLD,
                new=STAGE27_MASK_UPDATE_CALL_NEW,
                summary="diagnostic: skip stage-27 current-mask recomputation",
            ),
            Patch(
                name="stage-27 mask wait branch",
                va=STAGE27_MASK_WAIT_BRANCH_VA,
                old=STAGE27_MASK_WAIT_BRANCH_OLD,
                new=STAGE27_MASK_WAIT_BRANCH_NEW,
                summary="diagnostic: force stage-27 through the existing transition path",
            ),
        ])
    if patch_stage27_ready_handoff:
        patches.append(Patch(
            name="stage-27 ready handoff branch",
            va=STAGE27_READY_HANDOFF_BRANCH_VA,
            old=STAGE27_READY_HANDOFF_BRANCH_OLD,
            new=STAGE27_READY_HANDOFF_BRANCH_NEW,
            summary=(
                "diagnostic: force the stage-27 post-mask ready check through "
                "the existing stage-28 handoff instead of parking with local state 2"
            ),
        ))
    if patch_stage34_timer_handoff:
        patches.append(Patch(
            name="stage-34 timer handoff branch",
            va=STAGE34_TIMER_WAIT_BRANCH_VA,
            old=STAGE34_TIMER_WAIT_BRANCH_OLD,
            new=STAGE34_TIMER_WAIT_BRANCH_NEW,
            summary=(
                "diagnostic: skip the stage-34 countdown/readiness wait and "
                "jump to the existing stage-35 transition"
            ),
        ))
    if patch_stage28_final_gate:
        patches.append(Patch(
            name="stage-28 final gate branch",
            va=STAGE28_FINAL_GATE_BRANCH_VA,
            old=STAGE28_FINAL_GATE_BRANCH_OLD,
            new=STAGE28_FINAL_GATE_BRANCH_NEW,
            summary="diagnostic: force stage 28 to advance to decimal stage 29",
        ))
    if patch_stage29_async_wait:
        patches.append(Patch(
            name="stage-29 async wait branch",
            va=STAGE29_ASYNC_WAIT_BRANCH_VA,
            old=STAGE29_ASYNC_WAIT_BRANCH_OLD,
            new=STAGE29_ASYNC_WAIT_BRANCH_NEW,
            summary="diagnostic: continue past stage-29 local async/UI wait",
        ))
    if patch_stage29_force_stage30:
        patches.append(Patch(
            name="stage-29 force stage-30 branch",
            va=STAGE29_FORCE_STAGE30_BRANCH_VA,
            old=STAGE29_FORCE_STAGE30_BRANCH_OLD,
            new=STAGE29_FORCE_STAGE30_BRANCH_NEW,
            summary="diagnostic: force stage 29 to transition to decimal stage 30",
        ))
    if patch_stage30_suppress_error_loop:
        patches.append(Patch(
            name="stage-30 suppress error-loop branch",
            va=STAGE30_SUPPRESS_ERROR_LOOP_BRANCH_VA,
            old=STAGE30_SUPPRESS_ERROR_LOOP_BRANCH_OLD,
            new=STAGE30_SUPPRESS_ERROR_LOOP_BRANCH_NEW,
            summary="diagnostic: keep stage 30 ticking instead of looping back to stage 24 with error 0x36",
        ))
    if patch_stage30_force_stage31_on_account_miss:
        patches.append(Patch(
            name="stage-30 force stage-31 on account miss",
            va=STAGE30_FORCE_STAGE31_ON_ACCOUNT_MISS_VA,
            old=STAGE30_FORCE_STAGE31_ON_ACCOUNT_MISS_OLD,
            new=STAGE30_FORCE_STAGE31_ON_ACCOUNT_MISS_NEW,
            summary=(
                "diagnostic: when stage 30's initial account-string lookup fails, "
                "mark the stage successful so the original stage-31 transition fires"
            ),
        ))
    if patch_stage32_force_stage33:
        patches.append(Patch(
            name="stage-32 force stage-33 branch",
            va=STAGE32_FORCE_STAGE33_BRANCH_VA,
            old=STAGE32_FORCE_STAGE33_BRANCH_OLD,
            new=STAGE32_FORCE_STAGE33_BRANCH_NEW,
            summary=(
                "diagnostic: bypass stage 32's local activity-state gate and "
                "jump to its existing decimal stage-33 transition"
            ),
        ))
    if patch_stage32_force_success_wait:
        patches.append(Patch(
            name="stage-32 force success wait branch",
            va=STAGE32_FORCE_SUCCESS_WAIT_BRANCH_VA,
            old=STAGE32_FORCE_SUCCESS_WAIT_BRANCH_OLD,
            new=STAGE32_FORCE_SUCCESS_WAIT_BRANCH_NEW,
            summary=(
                "diagnostic: bypass stage 32's slot-0 activity-state cleanup "
                "but keep its original wait/finalization before stage 33"
            ),
        ))
    if patch_stage32_force_after_update:
        patches.extend([
            Patch(
                name="stage-32 force after-update branch",
                va=STAGE32_FORCE_SUCCESS_WAIT_BRANCH_VA,
                old=STAGE32_FORCE_SUCCESS_WAIT_BRANCH_OLD,
                new=STAGE32_FORCE_SUCCESS_WAIT_BRANCH_NEW,
                summary=(
                    "diagnostic: bypass stage 32's slot-0 activity-state cleanup "
                    "but still run its original wait/finalization helper"
                ),
            ),
            Patch(
                name="stage-32 final wait branch",
                va=STAGE32_FINAL_WAIT_BRANCH_VA,
                old=STAGE32_FINAL_WAIT_BRANCH_OLD,
                new=STAGE32_FINAL_WAIT_BRANCH_NEW,
                summary=(
                    "diagnostic: after the stage-32 finalization helper runs once, "
                    "fall through to the existing stage-33 transition"
                ),
            ),
        ])
    if patch_stage33_force_stage29:
        patches.append(Patch(
            name="stage-33 force stage-29 transition",
            va=STAGE33_FORCE_STAGE29_TICK_VA,
            old=STAGE33_FORCE_STAGE29_TICK_OLD,
            new=STAGE33_FORCE_STAGE29_TICK_NEW,
            summary=(
                "diagnostic: branch early in the stage-33 tick to its existing "
                "decimal stage-29 transition block"
            ),
        ))
    if patch_stage33_async_wait:
        patches.append(Patch(
            name="stage-33 async wait branch",
            va=STAGE33_ASYNC_WAIT_BRANCH_VA,
            old=STAGE33_ASYNC_WAIT_BRANCH_OLD,
            new=STAGE33_ASYNC_WAIT_BRANCH_NEW,
            summary=(
                "diagnostic: force the live stage-33 async/progress wait through "
                "to its existing decimal stage-34 transition"
            ),
        ))
    if patch_profile_wrapper_ready:
        patches.append(Patch(
            name="profile wrapper state gate",
            va=PROFILE_WRAPPER_STATE_GATE_VA,
            old=PROFILE_WRAPPER_STATE_GATE_OLD,
            new=PROFILE_WRAPPER_STATE_GATE_NEW,
            summary=(
                "diagnostic: make FUN_003174c8 return profile+0x63b0 even when "
                "profile_state is still 0"
            ),
        ))
    if patch_profile_ready_helpers:
        patches.extend([
            Patch(
                name="profile ready check helper",
                va=PROFILE_READY_CHECK_VA,
                old=PROFILE_READY_CHECK_OLD,
                new=PROFILE_READY_HELPER_NEW,
                summary="diagnostic: force FUN_003170e8 to report the profile slot ready",
            ),
            Patch(
                name="profile wrapper valid-flag helper",
                va=PROFILE_HELPER_VALID_FLAG_VA,
                old=PROFILE_HELPER_VALID_FLAG_OLD,
                new=PROFILE_READY_HELPER_NEW,
                summary="diagnostic: make FUN_0080f2f8 treat wrapper objects as valid",
            ),
            Patch(
                name="profile wrapper state-ready helper",
                va=PROFILE_HELPER_STATE_READY_VA,
                old=PROFILE_HELPER_STATE_READY_OLD,
                new=PROFILE_READY_HELPER_NEW,
                summary="diagnostic: make FUN_0080f304 treat wrapper profile state as ready",
            ),
            Patch(
                name="profile wrapper alternate-ready helper",
                va=PROFILE_HELPER_ALT_READY_VA,
                old=PROFILE_HELPER_ALT_READY_OLD,
                new=PROFILE_READY_HELPER_NEW,
                summary="diagnostic: make FUN_0080f470 treat alternate wrapper state as ready",
            ),
        ])
    if patch_activity_setter_profile_gate:
        patches.append(Patch(
            name="activity setter profile-ready gate",
            va=ACTIVITY_SETTER_PROFILE_GATE_BRANCH_VA,
            old=ACTIVITY_SETTER_PROFILE_GATE_BRANCH_OLD,
            new=ACTIVITY_SETTER_PROFILE_GATE_BRANCH_NEW,
            summary=(
                "diagnostic: let FUN_00320358 write activity state through the "
                "profile wrapper before FUN_003170e8 reports ready"
            ),
        ))
    if patch_stage35_early_profile_gate:
        patches.append(Patch(
            name="stage-35 early profile/context gate",
            va=STAGE35_EARLY_PROFILE_GATE_BRANCH_VA,
            old=STAGE35_EARLY_PROFILE_GATE_BRANCH_OLD,
            new=STAGE35_EARLY_PROFILE_GATE_BRANCH_NEW,
            summary=(
                "diagnostic: continue past the early FUN_003170e8(0) wait in "
                "the active stage-35 tick"
            ),
        ))
    if patch_stage35_profile_update_busy_gate:
        patches.append(Patch(
            name="stage-35 profile update busy gate",
            va=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_VA,
            old=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_OLD,
            new=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_NEW,
            summary=(
                "diagnostic: continue through the stage-35 profile update helper "
                "when FUN_00318480 reports busy, but keep the slot-1 state gate"
            ),
        ))
    if patch_stage35_profile_update_gates:
        patches.extend([
            Patch(
                name="stage-35 profile update busy gate",
                va=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_VA,
                old=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_OLD,
                new=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_NEW,
                summary=(
                    "diagnostic: continue through the stage-35 profile update "
                    "helper when FUN_00318480 reports busy"
                ),
            ),
            Patch(
                name="stage-35 profile update slot-1 state gate",
                va=STAGE35_PROFILE_UPDATE_STATE_BRANCH_VA,
                old=STAGE35_PROFILE_UPDATE_STATE_BRANCH_OLD,
                new=STAGE35_PROFILE_UPDATE_STATE_BRANCH_NEW,
                summary=(
                    "diagnostic: continue through the stage-35 profile update "
                    "helper even when slot-1 profile state is not 6"
                ),
            ),
        ])
    if patch_stage35_profile_update_force_final:
        patches.extend([
            Patch(
                name="stage-35 profile update busy gate for final call",
                va=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_VA,
                old=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_OLD,
                new=STAGE35_PROFILE_UPDATE_BUSY_BRANCH_NEW,
                summary=(
                    "diagnostic: let the forced final-call probe pass the early "
                    "FUN_00318480 busy check"
                ),
            ),
            Patch(
                name="stage-35 profile update force final call",
                va=STAGE35_PROFILE_UPDATE_FORCE_FINAL_VA,
                old=STAGE35_PROFILE_UPDATE_FORCE_FINAL_OLD,
                new=STAGE35_PROFILE_UPDATE_FORCE_FINAL_NEW,
                summary=(
                    "diagnostic: jump from the slot-1 state check directly to "
                    "FUN_007f7d7c(profile1, -1, 2, 1)"
                ),
            ),
        ])
    if patch_stage35_force_state3_setup:
        patches.append(Patch(
            name="stage-35 force state-3 setup",
            va=STAGE35_FORCE_STATE3_SETUP_BRANCH_VA,
            old=STAGE35_FORCE_STATE3_SETUP_BRANCH_OLD,
            new=STAGE35_FORCE_STATE3_SETUP_BRANCH_NEW,
            summary=(
                "diagnostic: skip the stage-35 slot/account record lookup and "
                "jump to its existing state-3 setup block"
            ),
        ))
    if patch_stage35_force_stage24_handoff:
        patches.append(Patch(
            name="stage-35 force stage-24 handoff",
            va=STAGE35_ACTIVITY_HANDOFF_BRANCH_VA,
            old=STAGE35_ACTIVITY_HANDOFF_BRANCH_OLD,
            new=STAGE35_ACTIVITY_HANDOFF_BRANCH_NEW,
            summary=(
                "diagnostic: bypass the active stage-35 activity-state wait and "
                "fall through to its existing stage-24 handoff"
            ),
        ))
    if patch_stage35_suppress_activity_handoff:
        patches.append(Patch(
            name="stage-35 suppress activity handoff",
            va=STAGE35_ACTIVITY_HANDOFF_BRANCH_VA,
            old=STAGE35_ACTIVITY_HANDOFF_BRANCH_OLD,
            new=STAGE35_SUPPRESS_ACTIVITY_HANDOFF_BRANCH_NEW,
            summary=(
                "diagnostic: keep active stage 35 from taking the existing "
                "stage-24 handoff when slot-0 activity state is 0x1a"
            ),
        ))
    if patch_stage35_force_activity26:
        patches.append(Patch(
            name="stage-35 force activity-26 setter",
            va=STAGE35_FORCE_ACTIVITY26_BRANCH_VA,
            old=STAGE35_FORCE_ACTIVITY26_BRANCH_OLD,
            new=STAGE35_FORCE_ACTIVITY26_BRANCH_NEW,
            summary=(
                "diagnostic: route the not-ready path to the existing "
                "FUN_00320358(0, 0x1a, 5) activity setter"
            ),
        ))
    if patch_stage35_force_selected_block:
        patches.append(Patch(
            name="stage-35 force selected-data block",
            va=STAGE35_FORCE_ACTIVITY26_BRANCH_VA,
            old=STAGE35_FORCE_ACTIVITY26_BRANCH_OLD,
            new=STAGE35_FORCE_SELECTED_BLOCK_BRANCH_NEW,
            summary=(
                "diagnostic: route the active stage-35 not-ready path through "
                "the selected-data wrapper block before the activity setter"
            ),
            alternative_old=(
                STAGE35_FORCE_ACTIVITY26_BRANCH_NEW,
                STAGE35_FORCE_ACTIVITY26_STATE_ONLY_BRANCH_NEW,
            ),
        ))
    if patch_stage35_force_activity26_state_only:
        patches.append(Patch(
            name="stage-35 force activity-26 state-only setter",
            va=STAGE35_FORCE_ACTIVITY26_BRANCH_VA,
            old=STAGE35_FORCE_ACTIVITY26_STATE_ONLY_BRANCH_OLD,
            new=STAGE35_FORCE_ACTIVITY26_STATE_ONLY_BRANCH_NEW,
            summary=(
                "diagnostic: retarget an existing stage-35 force-activity patch "
                "from FUN_00320358(0, 0x1a, 5) to the nearby FUN_003203a8(0, 0x1a) path"
            ),
        ))
    if patch_stage35_restore_activity_gate:
        patches.append(Patch(
            name="stage-35 restore activity-ready gate",
            va=STAGE35_FORCE_ACTIVITY26_BRANCH_VA,
            old=STAGE35_FORCE_ACTIVITY26_STATE_ONLY_BRANCH_NEW,
            new=STAGE35_ACTIVITY_GATE_RESTORE_NEW,
            summary=(
                "diagnostic: restore the original stage-35 activity-ready branch "
                "after earlier force-activity trials"
            ),
            alternative_old=(
                STAGE35_FORCE_ACTIVITY26_BRANCH_NEW,
                STAGE35_FORCE_SELECTED_BLOCK_BRANCH_NEW,
            ),
        ))
    if patch_stage35_force_stage24_param5:
        patches.append(Patch(
            name="stage-35 force stage-24 param 5",
            va=STAGE35_STAGE24_PARAM_MOVE_VA,
            old=STAGE35_STAGE24_PARAM_MOVE_OLD,
            new=STAGE35_STAGE24_PARAM5_NEW,
            summary=(
                "diagnostic: force the active stage-35 handoff to stage 24 to use "
                "parameter 5 instead of the current activity parameter"
            ),
        ))
    if patch_stage35_current_selection_id1:
        patches.append(Patch(
            name="stage-35 force current selection id 1",
            va=STAGE35_CURRENT_SELECTION_HELPER_VA,
            old=STAGE35_CURRENT_SELECTION_HELPER_OLD,
            new=STAGE35_CURRENT_SELECTION_ID1_NEW,
            summary=(
                "diagnostic: make FUN_003254ec return selected id 1 so "
                "FUN_00305608 can exercise selected-record validation"
            ),
        ))
    if patch_stage35_render_mode_ready:
        patches.append(Patch(
            name="stage-35 render-mode ready helper",
            va=STAGE35_RENDER_MODE_READY_VA,
            old=STAGE35_RENDER_MODE_READY_OLD,
            new=STAGE35_RENDER_MODE_READY_NEW,
            summary=(
                "diagnostic: force FUN_003055d8 to return true so active "
                "stage 35 arms its render/list descriptor bit before UI registration"
            ),
        ))
    if patch_stage35_render_seed_list:
        patches.extend([
            Patch(
                name="stage-35 render list seed branch",
                va=STAGE35_RENDER_SEED_LIST_BRANCH_VA,
                old=STAGE35_RENDER_SEED_LIST_BRANCH_OLD,
                new=STAGE35_RENDER_SEED_LIST_BRANCH_NEW,
                summary=(
                    "diagnostic: seed the profile/list render object returned by "
                    "FUN_00317288(1) with one synthetic selected/list entry"
                ),
            ),
            Patch(
                name="stage-35 render list seed cave",
                va=STAGE35_RENDER_SEED_LIST_CAVE_VA,
                old=STAGE35_RENDER_SEED_LIST_CAVE_OLD,
                new=STAGE35_RENDER_SEED_LIST_CAVE_NEW,
                summary=(
                    "diagnostic: populate profile+0x18, profile+0x20, "
                    "profile+0x5d14, and render-list mask fields before "
                    "the character-list render gates"
                ),
            ),
        ])
    if patch_stage35_render_seed_list_data_only:
        patches.extend([
            Patch(
                name="stage-35 render list data seed branch",
                va=STAGE35_RENDER_SEED_LIST_BRANCH_VA,
                old=STAGE35_RENDER_SEED_LIST_BRANCH_OLD,
                new=STAGE35_RENDER_SEED_LIST_BRANCH_NEW,
                summary=(
                    "diagnostic: seed the profile/list render object returned by "
                    "FUN_00317288(1) without forcing the descriptor pending mask"
                ),
            ),
            Patch(
                name="stage-35 render list data seed cave",
                va=STAGE35_RENDER_SEED_LIST_CAVE_VA,
                old=STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_OLD,
                new=STAGE35_RENDER_SEED_LIST_DATA_ONLY_CAVE_NEW,
                summary=(
                    "diagnostic: populate profile+0x18, profile+0x20, "
                    "profile+0x5d14, and render-list fields while preserving "
                    "the scheduler masks"
                ),
            ),
        ])
    if patch_stage35_render_seed_nonzero_qwords:
        for va, old, new, offset in STAGE35_RENDER_SEED_QWORD_PATCHES:
            patches.append(Patch(
                name=f"stage-35 render seed qword {offset:#x}",
                va=va,
                old=old,
                new=new,
                summary=(
                    "diagnostic: keep the synthetic render-list item data nonzero "
                    "after the stage-35 seed cave runs"
                ),
            ))
    if patch_stage35_render_seed_preserve_qwords:
        for va, old, new, offset in STAGE35_RENDER_SEED_QWORD_PRESERVE_PATCHES:
            patches.append(Patch(
                name=f"stage-35 render seed preserve qword {offset:#x}",
                va=va,
                old=old,
                new=new,
                summary=(
                    "diagnostic: preserve item-data qwords already written by "
                    "the normal render-list record path"
                ),
                alternative_old=(ppc_std(10, 31, offset),),
            ))
    if patch_frontend_mode7_attach_gates:
        patches.extend([
            Patch(
                name="frontend attach session gate",
                va=FRONTEND_ATTACH_SESSION_GATE_VA,
                old=FRONTEND_ATTACH_SESSION_GATE_OLD,
                new=FRONTEND_ATTACH_GATE_NEW,
                summary=(
                    "diagnostic: continue into FUN_00818bb0 frontend attach logic "
                    "even when FUN_0066c1fc reports not ready"
                ),
            ),
            Patch(
                name="frontend mode-7 state gate",
                va=FRONTEND_MODE7_STATE_GATE_VA,
                old=FRONTEND_MODE7_STATE_GATE_OLD,
                new=FRONTEND_ATTACH_GATE_NEW,
                summary="diagnostic: let the mode-7 attach block run regardless of frontend_mgr+4",
            ),
            Patch(
                name="frontend mode-7 context gate",
                va=FRONTEND_MODE7_CONTEXT_GATE_VA,
                old=FRONTEND_MODE7_CONTEXT_GATE_OLD,
                new=FRONTEND_ATTACH_GATE_NEW,
                summary="diagnostic: let the mode-7 attach block run even when frontend_mgr+0x44 is empty",
            ),
            Patch(
                name="frontend mode-7 manager gate",
                va=FRONTEND_MODE7_MANAGER_GATE_VA,
                old=FRONTEND_MODE7_MANAGER_GATE_OLD,
                new=FRONTEND_ATTACH_GATE_NEW,
                summary="diagnostic: let the mode-7 attach block run even when frontend_mgr+4 is zero",
            ),
            Patch(
                name="frontend mode-7 already-attached gate",
                va=FRONTEND_MODE7_ATTACHED_GATE_VA,
                old=FRONTEND_MODE7_ATTACHED_GATE_OLD,
                new=FRONTEND_ATTACH_GATE_NEW,
                summary=(
                    "diagnostic: force the real mode-7 attach side effects, "
                    "including DAT_01a04c98=7 and FUN_0082c37c(frontend_mgr)"
                ),
            ),
        ])
    if patch_stage35_activity_detail_ready:
        patches.append(Patch(
            name="stage-35 activity-detail ready helper",
            va=STAGE35_ACTIVITY_DETAIL_READY_VA,
            old=STAGE35_ACTIVITY_DETAIL_READY_OLD,
            new=STAGE35_ACTIVITY_DETAIL_READY_NEW,
            summary=(
                "diagnostic: force FUN_00305608 to return true so the active "
                "stage-35 selected-data block can run"
            ),
        ))
    if patch_stage35_byte_state:
        patches.extend([
            Patch(
                name="stage-35 byte state load",
                va=STAGE35_BYTE_STATE_LOAD_VA,
                old=STAGE35_BYTE_STATE_LOAD_OLD,
                new=STAGE35_BYTE_STATE_LOAD_NEW,
                summary="diagnostic: read stage-35 local state as a byte",
            ),
            Patch(
                name="stage-35 byte state store 1",
                va=STAGE35_BYTE_STATE_STORE1_VA,
                old=STAGE35_BYTE_STATE_STORE_OLD,
                new=STAGE35_BYTE_STATE_STORE_NEW,
                summary="diagnostic: write stage-35 local state 1 as a byte",
            ),
            Patch(
                name="stage-35 byte state store 2",
                va=STAGE35_BYTE_STATE_STORE2_VA,
                old=STAGE35_BYTE_STATE_STORE_OLD,
                new=STAGE35_BYTE_STATE_STORE_NEW,
                summary="diagnostic: write stage-35 local state 2 as a byte",
            ),
            Patch(
                name="stage-35 byte state store 3",
                va=STAGE35_BYTE_STATE_STORE3_VA,
                old=STAGE35_BYTE_STATE_STORE_OLD,
                new=STAGE35_BYTE_STATE_STORE_NEW,
                summary="diagnostic: write stage-35 local state 3 as a byte",
            ),
        ])
    if patch_stage35_flow_markers:
        patches.extend([
            Patch(
                name="stage-35 early profile gate marker",
                va=STAGE35_MARKER_EARLY_PROFILE_GATE_VA,
                old=STAGE35_MARKER_EARLY_PROFILE_GATE_OLD,
                new=STAGE35_MARKER_EARLY_PROFILE_GATE_NEW,
                summary=(
                    "diagnostic: record FUN_003170e8(0)'s return value and continue "
                    f"through stage 35, writing markers at {STAGE35_FLOW_MARKER_BASE_VA:#x}"
                ),
            ),
            Patch(
                name="stage-35 activity-ready gate marker",
                va=STAGE35_MARKER_ACTIVITY_READY_GATE_VA,
                old=STAGE35_MARKER_ACTIVITY_READY_GATE_OLD,
                new=STAGE35_MARKER_ACTIVITY_READY_GATE_NEW,
                summary="diagnostic: record FUN_003055a8's return value and continue to the next gate",
            ),
            Patch(
                name="stage-35 activity-detail gate marker",
                va=STAGE35_MARKER_ACTIVITY_DETAIL_GATE_VA,
                old=STAGE35_MARKER_ACTIVITY_DETAIL_GATE_OLD,
                new=STAGE35_MARKER_ACTIVITY_DETAIL_GATE_NEW,
                summary="diagnostic: record FUN_00305608's return value and continue to selected-data lookup",
            ),
            Patch(
                name="stage-35 profile wrapper marker",
                va=STAGE35_MARKER_PROFILE_WRAPPER_CALL_VA,
                old=STAGE35_MARKER_PROFILE_WRAPPER_CALL_OLD,
                new=STAGE35_MARKER_PROFILE_WRAPPER_CALL_NEW,
                summary="diagnostic: record FUN_003174c8's returned profile-wrapper pointer",
            ),
            Patch(
                name="stage-35 selected-data marker",
                va=STAGE35_MARKER_SELECTED_DATA_RETURN_VA,
                old=STAGE35_MARKER_SELECTED_DATA_RETURN_OLD,
                new=STAGE35_MARKER_SELECTED_DATA_RETURN_NEW,
                summary="diagnostic: record FUN_00eb1cc8's returned selected-data pointer",
            ),
            Patch(
                name="stage-35 activity setter marker",
                va=STAGE35_MARKER_ACTIVITY_SETTER_VA,
                old=STAGE35_MARKER_ACTIVITY_SETTER_OLD,
                new=STAGE35_MARKER_ACTIVITY_SETTER_NEW,
                summary="diagnostic: record whether the FUN_00320358(0,0x1a,5) setter block runs",
            ),
            Patch(
                name="stage-35 stage-24 transition marker",
                va=STAGE35_MARKER_STAGE24_TRANSITION_VA,
                old=STAGE35_MARKER_STAGE24_TRANSITION_OLD,
                new=STAGE35_MARKER_STAGE24_TRANSITION_NEW,
                summary="diagnostic: record whether the stage-24 handoff block runs",
            ),
            Patch(
                name="stage-35 flow marker cave",
                va=STAGE35_FLOW_MARKER_CAVE_VA,
                old=STAGE35_FLOW_MARKER_CAVE_OLD,
                new=STAGE35_FLOW_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: stage-35 marker trampoline that records gate returns "
                    f"at {STAGE35_FLOW_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_stage35_selected_lookup_markers:
        patches.extend([
            Patch(
                name="stage-35 selected id marker",
                va=STAGE35_SELECTED_ID_MARKER_VA,
                old=STAGE35_SELECTED_ID_MARKER_OLD,
                new=STAGE35_SELECTED_ID_MARKER_NEW,
                summary="diagnostic: record selected-data pointer and selected halfword",
            ),
            Patch(
                name="stage-35 selected record marker",
                va=STAGE35_SELECTED_RECORD_MARKER_VA,
                old=STAGE35_SELECTED_RECORD_MARKER_OLD,
                new=STAGE35_SELECTED_RECORD_MARKER_NEW,
                summary="diagnostic: record FUN_002885b0 result object and record pointer",
            ),
            Patch(
                name="stage-35 selected record hash marker",
                va=STAGE35_SELECTED_RECORD_HASH_MARKER_VA,
                old=STAGE35_SELECTED_RECORD_HASH_MARKER_OLD,
                new=STAGE35_SELECTED_RECORD_HASH_MARKER_NEW,
                summary="diagnostic: record record+0x28 before FUN_001f3a90",
            ),
            Patch(
                name="stage-35 selected hash lookup marker",
                va=STAGE35_SELECTED_HASH_LOOKUP_MARKER_VA,
                old=STAGE35_SELECTED_HASH_LOOKUP_MARKER_OLD,
                new=STAGE35_SELECTED_HASH_LOOKUP_MARKER_NEW,
                summary="diagnostic: record FUN_001f3a90 lookup result",
            ),
            Patch(
                name="stage-35 selected lookup marker cave",
                va=STAGE35_SELECTED_LOOKUP_CAVE_VA,
                old=STAGE35_SELECTED_LOOKUP_CAVE_OLD,
                new=STAGE35_SELECTED_LOOKUP_CAVE_NEW,
                summary=(
                    "diagnostic: stage-35 selected lookup markers at "
                    f"{STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_stage35_render_markers:
        patches.extend([
            Patch(
                name="stage-35 render helper return marker",
                va=STAGE35_RENDER_FUN317288_RETURN_MARKER_VA,
                old=STAGE35_RENDER_FUN317288_RETURN_MARKER_OLD,
                new=STAGE35_RENDER_FUN317288_RETURN_MARKER_NEW,
                summary="diagnostic: record FUN_00317288's returned profile/list object pointer",
            ),
            Patch(
                name="stage-35 render entry return marker",
                va=STAGE35_RENDER_HELPER_RETURN_MARKER_VA,
                old=STAGE35_RENDER_HELPER_RETURN_MARKER_OLD,
                new=STAGE35_RENDER_HELPER_RETURN_MARKER_NEW,
                summary="diagnostic: record the stage-35 render path's FUN_00317288(1) result",
            ),
            Patch(
                name="stage-35 frontend-ready result marker",
                va=STAGE35_RENDER_FRONTEND_RESULT_MARKER_VA,
                old=STAGE35_RENDER_FRONTEND_RESULT_MARKER_OLD,
                new=STAGE35_RENDER_FRONTEND_RESULT_MARKER_NEW,
                summary="diagnostic: record FUN_003016a8(3) before preserving its compare",
            ),
            Patch(
                name="stage-35 selected id result marker",
                va=STAGE35_RENDER_SLOT_ID_MARKER_VA,
                old=STAGE35_RENDER_SLOT_ID_MARKER_OLD,
                new=STAGE35_RENDER_SLOT_ID_MARKER_NEW,
                summary="diagnostic: record r31+8 selected id before preserving its -1 compare",
            ),
            Patch(
                name="stage-35 selected variant result marker",
                va=STAGE35_RENDER_SLOT_VARIANT_MARKER_VA,
                old=STAGE35_RENDER_SLOT_VARIANT_MARKER_OLD,
                new=STAGE35_RENDER_SLOT_VARIANT_MARKER_NEW,
                summary="diagnostic: record r31+0x10 selected variant before preserving its -1 compare",
            ),
            Patch(
                name="stage-35 fallback-ready result marker",
                va=STAGE35_RENDER_FALLBACK_READY_MARKER_VA,
                old=STAGE35_RENDER_FALLBACK_READY_MARKER_OLD,
                new=STAGE35_RENDER_FALLBACK_READY_MARKER_NEW,
                summary="diagnostic: record FUN_008079e8(r31,0x80) before preserving its compare",
            ),
            Patch(
                name="stage-35 activity-ready result marker",
                va=STAGE35_RENDER_ACTIVITY_READY_MARKER_VA,
                old=STAGE35_RENDER_ACTIVITY_READY_MARKER_OLD,
                new=STAGE35_RENDER_ACTIVITY_READY_MARKER_NEW,
                summary="diagnostic: record FUN_00807afc(r31,7,0) before preserving its compare",
            ),
            Patch(
                name="stage-35 list context marker",
                va=STAGE35_RENDER_LIST_CONTEXT_MARKER_VA,
                old=STAGE35_RENDER_LIST_CONTEXT_MARKER_OLD,
                new=STAGE35_RENDER_LIST_CONTEXT_MARKER_NEW,
                summary="diagnostic: record the FUN_007ab23c(0) list context",
            ),
            Patch(
                name="stage-35 first list index marker",
                va=STAGE35_RENDER_FIRST_INDEX_MARKER_VA,
                old=STAGE35_RENDER_FIRST_INDEX_MARKER_OLD,
                new=STAGE35_RENDER_FIRST_INDEX_MARKER_NEW,
                summary="diagnostic: record the first FUN_00805008(r31) list index",
            ),
            Patch(
                name="stage-35 next list index marker",
                va=STAGE35_RENDER_NEXT_INDEX_MARKER_VA,
                old=STAGE35_RENDER_NEXT_INDEX_MARKER_OLD,
                new=STAGE35_RENDER_NEXT_INDEX_MARKER_NEW,
                summary="diagnostic: record the most recent FUN_00804fbc(r31,r27) next index",
            ),
            Patch(
                name="stage-35 list sort result marker",
                va=STAGE35_RENDER_SORT_RESULT_MARKER_VA,
                old=STAGE35_RENDER_SORT_RESULT_MARKER_OLD,
                new=STAGE35_RENDER_SORT_RESULT_MARKER_NEW,
                summary="diagnostic: record FUN_007bb6b4's return before setting final result 1",
            ),
            Patch(
                name="stage-35 pending-list result marker",
                va=STAGE35_RENDER_PENDING_RESULT_MARKER_VA,
                old=STAGE35_RENDER_PENDING_RESULT_MARKER_OLD,
                new=STAGE35_RENDER_PENDING_RESULT_MARKER_NEW,
                summary="diagnostic: record FUN_007bb894's return before preserving its compare",
            ),
            Patch(
                name="stage-35 final render result marker",
                va=STAGE35_RENDER_FINAL_RESULT_MARKER_VA,
                old=STAGE35_RENDER_FINAL_RESULT_MARKER_OLD,
                new=STAGE35_RENDER_FINAL_RESULT_MARKER_NEW,
                summary="diagnostic: record final r28 before returning it from the render path",
            ),
            Patch(
                name="stage-35 render marker cave",
                va=STAGE35_RENDER_MARKER_CAVE_VA,
                old=STAGE35_RENDER_MARKER_CAVE_OLD,
                new=STAGE35_RENDER_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve stage-35 render/list behavior while writing "
                    f"markers at {STAGE35_RENDER_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_character_list_ui_key:
        patches.extend([
            Patch(
                name="character-list UI key override",
                va=CHARACTER_LIST_UI_KEY_LOAD_VA,
                old=CHARACTER_LIST_UI_KEY_LOAD_OLD,
                new=CHARACTER_LIST_UI_KEY_LOAD_NEW,
                summary="diagnostic: pass a non-sentinel key to FUN_007bb6b4",
            ),
            Patch(
                name="character-list UI key override cave",
                va=CHARACTER_LIST_UI_KEY_CAVE_VA,
                old=CHARACTER_LIST_UI_KEY_CAVE_OLD,
                new=CHARACTER_LIST_UI_KEY_CAVE_NEW,
                summary="diagnostic: synthesize key 0x30591709 before character-list UI build",
            ),
        ])
    if patch_character_list_ui_markers:
        patches.extend([
            Patch(
                name="character-list UI builder entry marker",
                va=CHARACTER_LIST_UI_ENTRY_MARKER_VA,
                old=CHARACTER_LIST_UI_ENTRY_MARKER_OLD,
                new=CHARACTER_LIST_UI_ENTRY_MARKER_NEW,
                summary="diagnostic: record FUN_007bb6b4 key/count/item-data pointer",
            ),
            Patch(
                name="character-list UI builder after-copy marker",
                va=CHARACTER_LIST_UI_AFTER_COPY_MARKER_VA,
                old=CHARACTER_LIST_UI_AFTER_COPY_MARKER_OLD,
                new=CHARACTER_LIST_UI_AFTER_COPY_MARKER_NEW,
                summary="diagnostic: record copied first item pointer/score before free-slot search",
            ),
            Patch(
                name="character-list UI builder slot marker",
                va=CHARACTER_LIST_UI_SLOT_MARKER_VA,
                old=CHARACTER_LIST_UI_SLOT_MARKER_OLD,
                new=CHARACTER_LIST_UI_SLOT_MARKER_NEW,
                summary="diagnostic: record the UI slot chosen for the character list",
            ),
            Patch(
                name="character-list UI builder result marker",
                va=CHARACTER_LIST_UI_BUILD_RESULT_MARKER_VA,
                old=CHARACTER_LIST_UI_BUILD_RESULT_MARKER_OLD,
                new=CHARACTER_LIST_UI_BUILD_RESULT_MARKER_NEW,
                summary="diagnostic: record the list object returned by FUN_00a27ca4",
            ),
            Patch(
                name="character-list UI builder final marker",
                va=CHARACTER_LIST_UI_FINAL_STORE_MARKER_VA,
                old=CHARACTER_LIST_UI_FINAL_STORE_MARKER_OLD,
                new=CHARACTER_LIST_UI_FINAL_STORE_MARKER_NEW,
                summary="diagnostic: record the final character-list count/object store",
            ),
            Patch(
                name="character-list UI builder marker cave",
                va=CHARACTER_LIST_UI_MARKER_CAVE_VA,
                old=CHARACTER_LIST_UI_MARKER_CAVE_OLD,
                new=CHARACTER_LIST_UI_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve FUN_007bb6b4 behavior while writing "
                    f"markers at {CHARACTER_LIST_UI_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_stage35_update_markers:
        patches.extend([
            Patch(
                name="stage-35 update profile-ready marker",
                va=STAGE35_UPDATE_PROFILE_READY_MARKER_VA,
                old=STAGE35_UPDATE_PROFILE_READY_MARKER_OLD,
                new=STAGE35_UPDATE_PROFILE_READY_MARKER_NEW,
                summary="diagnostic: record FUN_003170e8(1) before preserving its compare",
            ),
            Patch(
                name="stage-35 update busy marker",
                va=STAGE35_UPDATE_BUSY_MARKER_VA,
                old=STAGE35_UPDATE_BUSY_MARKER_OLD,
                new=STAGE35_UPDATE_BUSY_MARKER_NEW,
                summary="diagnostic: record FUN_00318480 before preserving its compare",
            ),
            Patch(
                name="stage-35 update slot-1 state marker",
                va=STAGE35_UPDATE_SLOT1_STATE_MARKER_VA,
                old=STAGE35_UPDATE_SLOT1_STATE_MARKER_OLD,
                new=STAGE35_UPDATE_SLOT1_STATE_MARKER_NEW,
                summary="diagnostic: record slot-1 profile pointer and +0x7eb8 state before the state-6 gate",
            ),
            Patch(
                name="stage-35 update slot-1 list marker",
                va=STAGE35_UPDATE_SLOT1_LIST_MARKER_VA,
                old=STAGE35_UPDATE_SLOT1_LIST_MARKER_OLD,
                new=STAGE35_UPDATE_SLOT1_LIST_MARKER_NEW,
                summary="diagnostic: record FUN_00317288(1)'s result inside stage-35 profile update",
            ),
            Patch(
                name="stage-35 update slot-0 list marker",
                va=STAGE35_UPDATE_SLOT0_LIST_MARKER_VA,
                old=STAGE35_UPDATE_SLOT0_LIST_MARKER_OLD,
                new=STAGE35_UPDATE_SLOT0_LIST_MARKER_NEW,
                summary="diagnostic: record FUN_00317288(0)'s result inside stage-35 profile update",
            ),
            Patch(
                name="stage-35 update marker cave",
                va=STAGE35_UPDATE_MARKER_CAVE_VA,
                old=STAGE35_UPDATE_MARKER_CAVE_OLD,
                new=STAGE35_UPDATE_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve stage-35 update gates while writing markers at "
                    f"{STAGE35_UPDATE_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_profile_list_helper_first_validator_gate:
        patches.append(Patch(
            name="profile list helper first-validator gate",
            va=PROFILE_LIST_HELPER_FIRST_VALIDATOR_BRANCH_VA,
            old=PROFILE_LIST_HELPER_FIRST_VALIDATOR_BRANCH_OLD,
            new=PROFILE_LIST_HELPER_FIRST_VALIDATOR_BRANCH_NEW,
            summary="diagnostic: continue past a false FUN_004cb108(profile) result inside FUN_00317288",
        ))
    if patch_profile_list_helper_second_validator_gate:
        patches.append(Patch(
            name="profile list helper second-validator gate",
            va=PROFILE_LIST_HELPER_SECOND_VALIDATOR_BRANCH_VA,
            old=PROFILE_LIST_HELPER_SECOND_VALIDATOR_BRANCH_OLD,
            new=PROFILE_LIST_HELPER_SECOND_VALIDATOR_BRANCH_NEW,
            summary="diagnostic: continue past a false FUN_007fb700(profile) result inside FUN_00317288",
        ))
    if patch_profile_list_helper_markers:
        patches.extend([
            Patch(
                name="profile list helper first-validator marker",
                va=PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_VA,
                old=PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_OLD,
                new=PROFILE_LIST_HELPER_FIRST_VALIDATOR_MARKER_NEW,
                summary="diagnostic: record FUN_004cb108(profile) before preserving its compare",
            ),
            Patch(
                name="profile list helper second-validator marker",
                va=PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_VA,
                old=PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_OLD,
                new=PROFILE_LIST_HELPER_SECOND_VALIDATOR_MARKER_NEW,
                summary="diagnostic: record FUN_007fb700(profile) before preserving its compare",
            ),
            Patch(
                name="profile list helper result marker",
                va=PROFILE_LIST_HELPER_RESULT_MARKER_VA,
                old=PROFILE_LIST_HELPER_RESULT_MARKER_OLD,
                new=PROFILE_LIST_HELPER_RESULT_MARKER_NEW,
                summary="diagnostic: record FUN_001c9290(profile) result before the helper returns",
            ),
            Patch(
                name="profile list helper marker cave",
                va=PROFILE_LIST_HELPER_MARKER_CAVE_VA,
                old=PROFILE_LIST_HELPER_MARKER_CAVE_OLD,
                new=PROFILE_LIST_HELPER_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve FUN_00317288 validators while writing markers at "
                    f"{PROFILE_LIST_HELPER_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_stage35_late_update_markers:
        patches.extend([
            Patch(
                name="stage-35 late update wrapper marker",
                va=STAGE35_LATE_UPDATE_WRAPPER_MARKER_VA,
                old=STAGE35_LATE_UPDATE_WRAPPER_MARKER_OLD,
                new=STAGE35_LATE_UPDATE_WRAPPER_MARKER_NEW,
                summary="diagnostic: record FUN_003174c8(0)'s wrapper result in stage-35 update",
            ),
            Patch(
                name="stage-35 late update slot-1 object marker",
                va=STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_VA,
                old=STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_OLD,
                new=STAGE35_LATE_UPDATE_SLOT1_OBJECT_MARKER_NEW,
                summary="diagnostic: record the slot-1 object pointer before the update matching loop",
            ),
            Patch(
                name="stage-35 late update final-call marker",
                va=STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_VA,
                old=STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_OLD,
                new=STAGE35_LATE_UPDATE_FINAL_CALL_MARKER_NEW,
                summary="diagnostic: record when stage-35 reaches FUN_007f7d7c(profile1,-1,2,1)",
            ),
            Patch(
                name="stage-35 late update marker cave",
                va=STAGE35_LATE_UPDATE_MARKER_CAVE_VA,
                old=STAGE35_LATE_UPDATE_MARKER_CAVE_OLD,
                new=STAGE35_LATE_UPDATE_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve late stage-35 update behavior while writing markers at "
                    f"{STAGE35_LATE_UPDATE_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_stage35_active_post_update_markers:
        patches.extend([
            Patch(
                name="stage-35 active post-update entry marker",
                va=STAGE35_ACTIVE_POST_ENTRY_MARKER_VA,
                old=STAGE35_ACTIVE_POST_ENTRY_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_ENTRY_MARKER_NEW,
                summary="diagnostic: record active stage-35 object state after profile update returns",
            ),
            Patch(
                name="stage-35 active profile-ready marker",
                va=STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_VA,
                old=STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_PROFILE_READY_MARKER_NEW,
                summary="diagnostic: record active stage-35 FUN_003170e8(0) result",
            ),
            Patch(
                name="stage-35 active stage-ready marker",
                va=STAGE35_ACTIVE_POST_STAGE_READY_MARKER_VA,
                old=STAGE35_ACTIVE_POST_STAGE_READY_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_STAGE_READY_MARKER_NEW,
                summary="diagnostic: record active stage-35 FUN_00323714 result",
            ),
            Patch(
                name="stage-35 active counter marker",
                va=STAGE35_ACTIVE_POST_COUNTER_MARKER_VA,
                old=STAGE35_ACTIVE_POST_COUNTER_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_COUNTER_MARKER_NEW,
                summary="diagnostic: record active stage-35 FUN_0032380c result",
            ),
            Patch(
                name="stage-35 active counter gate marker",
                va=STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_VA,
                old=STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_COUNTER_GATE_MARKER_NEW,
                summary="diagnostic: record active stage-35 counter gate value",
            ),
            Patch(
                name="stage-35 active flag31 marker",
                va=STAGE35_ACTIVE_POST_FLAG31_MARKER_VA,
                old=STAGE35_ACTIVE_POST_FLAG31_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_FLAG31_MARKER_NEW,
                summary="diagnostic: record active stage-35 +0x31 flag and stage-ready value",
            ),
            Patch(
                name="stage-35 active selected-ready marker",
                va=STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_VA,
                old=STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_SELECTED_READY_MARKER_NEW,
                summary="diagnostic: record active stage-35 FUN_003055a8 result",
            ),
            Patch(
                name="stage-35 active detail-ready marker",
                va=STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_VA,
                old=STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_DETAIL_READY_MARKER_NEW,
                summary="diagnostic: record active stage-35 FUN_00305608 result",
            ),
            Patch(
                name="stage-35 active activity marker",
                va=STAGE35_ACTIVE_POST_ACTIVITY_MARKER_VA,
                old=STAGE35_ACTIVE_POST_ACTIVITY_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_ACTIVITY_MARKER_NEW,
                summary="diagnostic: record active stage-35 FUN_00320438(0) result and +0x32 flag",
            ),
            Patch(
                name="stage-35 active render-registration marker",
                va=STAGE35_ACTIVE_POST_RENDER_REG_MARKER_VA,
                old=STAGE35_ACTIVE_POST_RENDER_REG_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_RENDER_REG_MARKER_NEW,
                summary="diagnostic: record when active stage-35 reaches UI/render registration",
            ),
            Patch(
                name="stage-35 active final-ready marker",
                va=STAGE35_ACTIVE_POST_FINAL_READY_MARKER_VA,
                old=STAGE35_ACTIVE_POST_FINAL_READY_MARKER_OLD,
                new=STAGE35_ACTIVE_POST_FINAL_READY_MARKER_NEW,
                summary="diagnostic: record active stage-35 FUN_00819534 result after render registration",
            ),
            Patch(
                name="stage-35 active post-update marker cave",
                va=STAGE35_ACTIVE_POST_MARKER_CAVE_VA,
                old=STAGE35_ACTIVE_POST_MARKER_CAVE_OLD,
                new=STAGE35_ACTIVE_POST_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve active stage-35 post-update gates while writing markers at "
                    f"{STAGE35_ACTIVE_POST_MARKER_BASE_VA:#x}"
                ),
                alternative_old=(STAGE35_ACTIVE_POST_MARKER_CAVE_OLD_FROM_BAP14_WRAPPER,),
            ),
        ])
    if patch_stage35_final_ready_gate:
        patches.append(Patch(
            name="stage-35 final-ready gate",
            va=STAGE35_FINAL_READY_BRANCH_VA,
            old=STAGE35_FINAL_READY_BRANCH_OLD,
            new=STAGE35_FINAL_READY_BRANCH_NEW,
            summary=(
                "diagnostic: continue through the existing activity-0x39/stage-24 "
                "handoff setters when FUN_00819534() is false"
            ),
        ))
    if patch_stage35_suppress_final_handoff:
        patches.append(Patch(
            name="stage-35 suppress final-ready handoff",
            va=STAGE35_FINAL_READY_BRANCH_VA,
            old=STAGE35_FINAL_READY_BRANCH_OLD,
            new=STAGE35_SUPPRESS_FINAL_HANDOFF_BRANCH_NEW,
            summary=(
                "diagnostic: keep active stage 35 from calling the "
                "activity-0x39/stage-24 handoff even when FUN_00819534() is true"
            ),
        ))
    if patch_stage35_restore_final_handoff:
        patches.append(Patch(
            name="stage-35 restore final-ready handoff",
            va=STAGE35_FINAL_READY_BRANCH_VA,
            old=STAGE35_RESTORE_FINAL_HANDOFF_BRANCH_OLD,
            new=STAGE35_RESTORE_FINAL_HANDOFF_BRANCH_NEW,
            summary=(
                "diagnostic: restore the original final-ready branch after a "
                "derived build suppressed the activity-0x39/stage-24 handoff"
            ),
        ))
    if patch_stage35_final_activity_only:
        patches.append(Patch(
            name="stage-35 final activity-only handoff",
            va=STAGE35_FINAL_ACTIVITY_ONLY_VA,
            old=STAGE35_FINAL_ACTIVITY_ONLY_OLD,
            new=STAGE35_FINAL_ACTIVITY_ONLY_NEW,
            summary=(
                "diagnostic: let the final-ready block set slot-0 activity "
                "0x1a/0x39 but skip its manager stage-24 request"
            ),
        ))
    if patch_stage35_handoff_markers:
        patches.extend([
            Patch(
                name="stage-35 activity handoff call marker",
                va=STAGE35_HANDOFF_ACTIVITY_CALL_VA,
                old=STAGE35_HANDOFF_ACTIVITY_CALL_OLD,
                new=STAGE35_HANDOFF_ACTIVITY_CALL_NEW,
                summary=(
                    "diagnostic: record the final activity setter return and "
                    "slot-0 activity state during the stage-35 handoff"
                ),
            ),
            Patch(
                name="stage-35 manager handoff call marker",
                va=STAGE35_HANDOFF_STAGE_CALL_VA,
                old=STAGE35_HANDOFF_STAGE_CALL_OLD,
                new=STAGE35_HANDOFF_STAGE_CALL_NEW,
                summary=(
                    "diagnostic: record the final manager handoff return and "
                    "manager request fields during the stage-35 handoff"
                ),
            ),
            Patch(
                name="stage-35 activity handoff marker cave",
                va=STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_VA,
                old=STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_OLD,
                new=STAGE35_HANDOFF_ACTIVITY_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: marker cave for stage-35 activity setter state at "
                    f"{STAGE35_HANDOFF_MARKER_BASE_VA:#x}"
                ),
            ),
            Patch(
                name="stage-35 manager handoff marker cave",
                va=STAGE35_HANDOFF_STAGE_MARKER_CAVE_VA,
                old=STAGE35_HANDOFF_STAGE_MARKER_CAVE_OLD,
                new=STAGE35_HANDOFF_STAGE_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: marker cave for stage-35 manager handoff state at "
                    f"{STAGE35_HANDOFF_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_bap7b_child_markers:
        patches.extend([
            Patch(
                name="BAP 0x7b child handler call marker",
                va=BAP7B_CHILD_CALL_MARKER_VA,
                old=BAP7B_CHILD_CALL_MARKER_OLD,
                new=BAP7B_CHILD_CALL_MARKER_NEW,
                summary="diagnostic: record when the 0x7b child replay path calls 0x0041b9ec",
            ),
            Patch(
                name="BAP 0x7b child class lookup marker",
                va=BAP7B_CHILD_CLASS_LOOKUP_MARKER_VA,
                old=BAP7B_CHILD_CLASS_LOOKUP_MARKER_OLD,
                new=BAP7B_CHILD_CLASS_LOOKUP_MARKER_NEW,
                summary="diagnostic: record the child class lookup result from 0x0041b928",
            ),
            Patch(
                name="BAP 0x7b child schema decode marker",
                va=BAP7B_CHILD_DECODE_MARKER_VA,
                old=BAP7B_CHILD_DECODE_MARKER_OLD,
                new=BAP7B_CHILD_DECODE_MARKER_NEW,
                summary="diagnostic: record when the child body reaches schema decode",
            ),
            Patch(
                name="BAP 0x7b child row-key marker",
                va=BAP7B_CHILD_ROW_KEY_MARKER_VA,
                old=BAP7B_CHILD_ROW_KEY_MARKER_OLD,
                new=BAP7B_CHILD_ROW_KEY_MARKER_NEW,
                summary="diagnostic: record the decoded row key before it is compared with the child key",
            ),
            Patch(
                name="BAP 0x7b child key-mismatch marker",
                va=BAP7B_CHILD_KEY_MISMATCH_MARKER_VA,
                old=BAP7B_CHILD_KEY_MISMATCH_MARKER_OLD,
                new=BAP7B_CHILD_KEY_MISMATCH_MARKER_NEW,
                summary="diagnostic: record when the decoded row key mismatch error path is taken",
            ),
            Patch(
                name="BAP 0x7b child marker cave",
                va=BAP7B_CHILD_MARKER_CAVE_VA,
                old=BAP7B_CHILD_MARKER_CAVE_OLD,
                new=BAP7B_CHILD_MARKER_CAVE_NEW,
                summary=(
                    "diagnostic: preserve BAP 0x7b child behavior while writing "
                    f"markers at {BAP7B_CHILD_MARKER_BASE_VA:#x}"
                ),
            ),
        ])
    if patch_transition_probe:
        patches.append(Patch(
            name="bootflow transition probe",
            va=TRANSITION_PROBE_VA,
            old=TRANSITION_PROBE_OLD,
            new=TRANSITION_PROBE_NEW,
            summary=(
                "diagnostic: record success-transition LR/stage at "
                f"{TRANSITION_PROBE_MARKER_VA:#x} and tail-call original helper"
            ),
        ))
    if patch_cleanup_probe:
        patches.append(Patch(
            name="bootflow cleanup probe",
            va=CLEANUP_PROBE_VA,
            old=CLEANUP_PROBE_OLD,
            new=CLEANUP_PROBE_NEW,
            summary=(
                "diagnostic: record cleanup LR/state/error at "
                f"{CLEANUP_PROBE_MARKER_VA:#x} and tail-call original helper"
            ),
        ))
    if patch_transition_helper_probe:
        patches.extend([
            Patch(
                name="bootflow transition helper entry probe",
                va=TRANSITION_HELPER_ENTRY_PROBE_VA,
                old=TRANSITION_HELPER_ENTRY_PROBE_OLD,
                new=TRANSITION_HELPER_ENTRY_PROBE_NEW,
                summary="diagnostic: branch every transition-helper call through the marker trampoline",
            ),
            Patch(
                name="bootflow transition helper trampoline",
                va=TRANSITION_HELPER_TRAMPOLINE_VA,
                old=TRANSITION_HELPER_TRAMPOLINE_OLD,
                new=TRANSITION_HELPER_TRAMPOLINE_NEW,
                summary=(
                    "diagnostic: record transition-helper LR/stage/error at "
                    f"{TRANSITION_HELPER_MARKER_VA:#x} while preserving wrapper entry points"
                ),
            ),
        ])
    data = bytearray(source.read_bytes())
    changed = False

    for patch in patches:
        offset = va_to_file_offset(patch.va)
        old_variants = (patch.old, *patch.alternative_old)
        actual = bytes(data[offset : offset + len(patch.old)])
        if actual not in old_variants and actual != patch.new:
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
    parser.add_argument(
        "--patch-bap-task-error-cleanup",
        action="store_true",
        help="diagnostic: skip direct stage-18 task-error cleanup from the BAP task aggregator",
    )
    parser.add_argument(
        "--patch-bap-child-state5-advance",
        action="store_true",
        help="diagnostic: force stage-19 BAP child substate 5 to advance to substate 6",
    )
    parser.add_argument(
        "--patch-bap-child-state6-advance",
        action="store_true",
        help="diagnostic: force stage-19 BAP child substate 6 to advance to substate 7",
    )
    parser.add_argument(
        "--patch-bap-hmac-verify",
        action="store_true",
        help="diagnostic: force the BAP encrypted-session record HMAC/SHA256 verifier to succeed",
    )
    parser.add_argument(
        "--patch-bap-preserve-failed-record",
        action="store_true",
        help="diagnostic: keep a failed BAP encrypted-session record in memory instead of zeroing it",
    )
    parser.add_argument(
        "--patch-bap-raw-auth-trampolines",
        action="store_true",
        help=(
            "diagnostic: route BAP 0x14/0x12d handlers into raw auth callbacks "
            "0x1d/0x1e for local server experiments"
        ),
    )
    parser.add_argument(
        "--patch-bap-raw-auth-direct-1e",
        action="store_true",
        help=(
            "diagnostic: route BAP 0x12d directly into 0x003052cc with fixed "
            "selector args, bypassing the raw 0x1e wrapper"
        ),
    )
    parser.add_argument(
        "--patch-raw-1e-bind-markers",
        action="store_true",
        help=(
            "diagnostic: write branch/progress markers from 0x003050dc to "
            f"{RAW_1E_MARKER_BASE_VA:#x}; requires --patch-bap-raw-auth-direct-1e"
        ),
    )
    parser.add_argument(
        "--patch-bap14-combined-auth",
        action="store_true",
        help=(
            "diagnostic: make BAP 0x14 call raw 0x1d and then direct 0x003052cc, "
            "using the known-working 0x14 handler path"
        ),
    )
    parser.add_argument(
        "--patch-bap14-preserve-auth",
        action="store_true",
        help=(
            "diagnostic: make BAP 0x14 bind raw account/profile state, then resume "
            "the original 0x14 handler body instead of returning early"
        ),
    )
    parser.add_argument(
        "--patch-bap14-profile-update",
        action="store_true",
        help=(
            "diagnostic: make BAP 0x14 bind account/profile state, call the local "
            "profile update helper, then resume the original 0x14 handler body"
        ),
    )
    parser.add_argument(
        "--patch-bap14-profile-update-secondary",
        action="store_true",
        help=(
            "diagnostic: make BAP 0x14 bind account/profile state, call the local "
            "profile update helper for both profile_global+0x10 and profile_global+0x23280, "
            "then resume the original 0x14 handler body"
        ),
    )
    parser.add_argument(
        "--patch-bap14-seed-selected-tuple",
        action="store_true",
        help=(
            "diagnostic: make BAP 0x14 bind account/profile state, seed "
            "the resolved live profile object's +0x6910 selected tuple, "
            "update active and slot-0 profiles, "
            "then resume the original 0x14 handler body"
        ),
    )
    parser.add_argument(
        "--patch-bap14-seed-selected-tuple-type4-bind",
        action="store_true",
        help=(
            "diagnostic: extend --patch-bap14-seed-selected-tuple by calling "
            "the raw 0x2c parent-bind handler for type 4/key 1/state 2 before "
            "resuming the original BAP 0x14 handler body"
        ),
    )
    parser.add_argument(
        "--patch-bap14-seed-selected-wrapper-type4-bind",
        action="store_true",
        help=(
            "diagnostic: extend --patch-bap14-seed-selected-tuple-type4-bind by "
            "directly marking slot-0 and active selected-data wrappers valid before "
            "resuming the original BAP 0x14 handler body"
        ),
    )
    parser.add_argument(
        "--patch-bap14-seed-all-selected-wrapper-type4-bind",
        action="store_true",
        help=(
            "diagnostic: seed selected-data wrappers for slot 0, slot 1, and slot 2 "
            "from a larger BAP 0x14 cave; slot 1 is left in state 6 for stage-35 update"
        ),
    )
    parser.add_argument(
        "--patch-bap14-seed-all-selected-wrapper-type4-bind-render-entry",
        action="store_true",
        help=(
            "diagnostic: extend --patch-bap14-seed-all-selected-wrapper-type4-bind "
            "by calling FUN_00805288 with a synthetic character-list entry"
        ),
    )
    parser.add_argument(
        "--patch-bap14-seed-all-selected-wrapper-type4-bind-render-record",
        action="store_true",
        help=(
            "diagnostic: extend --patch-bap14-seed-all-selected-wrapper-type4-bind "
            "by calling FUN_007fd628 with a minimal synthetic character-list record"
        ),
    )
    parser.add_argument(
        "--patch-bap14-render-record-table-key",
        action="store_true",
        help=(
            "diagnostic: make the synthetic render-record cave use the runtime "
            "DAT_018d95e8 table key instead of the default unique key"
        ),
    )
    parser.add_argument(
        "--patch-fun-007fd188-markers",
        action="store_true",
        help=(
            "diagnostic: record which FUN_007fd188 return-code-6 validator gate fires "
            f"at {FUN_007FD188_MARKER_BASE_VA:#x} without changing the returned code"
        ),
    )
    parser.add_argument(
        "--patch-fun-00804bcc-markers",
        action="store_true",
        help=(
            "diagnostic: record the final FUN_00804bcc slot lookup state at "
            f"{FUN_00804BCC_RETURN_MARKER_BASE_VA:#x} without changing the returned slot"
        ),
    )
    parser.add_argument(
        "--patch-fun-007fd628-final-lookup-bypass",
        action="store_true",
        help=(
            "diagnostic: when FUN_007fd628's final local render-list lookup misses, "
            "record the event and continue using the slot index just written"
        ),
    )
    parser.add_argument(
        "--patch-raw-1d-state-guard",
        action="store_true",
        help=(
            "diagnostic: force raw auth callback 0x1d to write account state "
            "even while FUN_0066c2d4() is false"
        ),
    )
    parser.add_argument(
        "--patch-profile-bind-markers",
        action="store_true",
        help=(
            "diagnostic: write branch/progress markers from 0x003050dc to "
            f"{PROFILE_BIND_MARKER_BASE_VA:#x} without replacing the BAP 0x12d handler"
        ),
    )
    parser.add_argument(
        "--patch-profile-update-markers",
        action="store_true",
        help=(
            "diagnostic: record profile-update helper values at "
            f"{PROFILE_UPDATE_MARKER_BASE_VA:#x} around the 0x00317db8 selected-data gates"
        ),
    )
    parser.add_argument(
        "--patch-stage8-error7-gate",
        action="store_true",
        help="diagnostic: ignore the stage-8 local predicate that maps to stage-24 error 0x7c",
    )
    parser.add_argument(
        "--patch-post-bap-ui-waits",
        action="store_true",
        help="diagnostic: skip stage-20 post-BAP UI wait substates 1, 3, and 5",
    )
    parser.add_argument(
        "--patch-stage22-readiness",
        action="store_true",
        help="diagnostic: force stage-22 readiness/status checks through to the stage-23 transition",
    )
    parser.add_argument(
        "--patch-stage24-ui-wait",
        action="store_true",
        help="diagnostic: skip the stage-24 UI mask wait and force its original next-stage transition",
    )
    parser.add_argument(
        "--patch-stage24-restore-ui-mask-wait",
        action="store_true",
        help=(
            "diagnostic: restore only stage-24's original conditional UI mask wait "
            "branch in a build where --patch-stage24-ui-wait was already applied"
        ),
    )
    parser.add_argument(
        "--patch-stage24-restore-ui-wait",
        action="store_true",
        help=(
            "diagnostic: restore all stage-24 UI wait instructions changed by "
            "--patch-stage24-ui-wait in a derived build"
        ),
    )
    parser.add_argument(
        "--patch-stage24-restore-ui-sync",
        action="store_true",
        help=(
            "diagnostic: restore stage-24's UI update call and original sign "
            "extensions while leaving the current mask-wait branch patch in place"
        ),
    )
    parser.add_argument(
        "--patch-stage24-param39-mask-wait",
        action="store_true",
        help=(
            "diagnostic: keep stage-24's forced transition for most params, but "
            "restore the original mask wait when the constructor param is 0x39"
        ),
    )
    parser.add_argument(
        "--patch-stage24-param39-root-mask-bits",
        action="store_true",
        help=(
            "diagnostic: after the real stage-24 UI-mask sync, OR root bits 3/9/14 "
            "into the current mask only for constructor param 0x39"
        ),
    )
    parser.add_argument(
        "--patch-stage24-param39-blocker-mask-bits",
        action="store_true",
        help=(
            "diagnostic: after the real stage-24 UI-mask sync, OR bits 3/5/9/14/29 "
            "into the current mask only for constructor param 0x39"
        ),
    )
    parser.add_argument(
        "--patch-stage24-param0-clear-wait-flags",
        action="store_true",
        help=(
            "diagnostic: retarget stage-24 param 0's constructor table entry so it "
            "does not set wait flags 4|2"
        ),
    )
    parser.add_argument(
        "--patch-stage24-param5-clear-wait-flags",
        action="store_true",
        help=(
            "diagnostic: retarget stage-24 param 5's constructor table entry so it "
            "does not set wait flags 4|2"
        ),
    )
    parser.add_argument(
        "--patch-stage25-skip-stage26",
        action="store_true",
        help="diagnostic: change the stage-25 handoff target from decimal stage 26 to 27",
    )
    parser.add_argument(
        "--patch-stage25-restore-stage26",
        action="store_true",
        help="diagnostic: restore the stage-25 handoff target from decimal stage 27 back to 26",
    )
    parser.add_argument(
        "--patch-stage26-profile-gate",
        action="store_true",
        help="diagnostic: skip the early stage-26 profile/global busy gate",
    )
    parser.add_argument(
        "--patch-stage27-mask-wait",
        action="store_true",
        help="diagnostic: skip stage-27 mask recomputation/wait and force its transition path",
    )
    parser.add_argument(
        "--patch-stage27-ready-handoff",
        action="store_true",
        help=(
            "diagnostic: force stage 27 past the post-mask FUN_00318ed8(1,7) "
            "gate that otherwise parks local state 2"
        ),
    )
    parser.add_argument(
        "--patch-stage34-timer-handoff",
        action="store_true",
        help="diagnostic: skip the stage-34 timer/readiness wait and jump to the existing stage-35 transition",
    )
    parser.add_argument(
        "--patch-stage28-final-gate",
        action="store_true",
        help="diagnostic: force stage 28 past its final state-0x23 gate into decimal stage 29",
    )
    parser.add_argument(
        "--patch-stage29-async-wait",
        action="store_true",
        help="diagnostic: force stage 29 past its local async/UI wait branch",
    )
    parser.add_argument(
        "--patch-stage29-force-stage30",
        action="store_true",
        help="diagnostic: force stage 29 through its decimal stage-30 transition",
    )
    parser.add_argument(
        "--patch-stage30-suppress-error-loop",
        action="store_true",
        help="diagnostic: keep stage 30 ticking instead of looping back to stage 24 with error 0x36",
    )
    parser.add_argument(
        "--patch-stage30-force-stage31-on-account-miss",
        action="store_true",
        help=(
            "diagnostic: force the stage-30 success transition when its initial "
            "account-string lookup fails"
        ),
    )
    parser.add_argument(
        "--patch-stage32-force-stage33",
        action="store_true",
        help="diagnostic: bypass stage 32's local activity-state gate and force its stage-33 transition",
    )
    parser.add_argument(
        "--patch-stage32-force-success-wait",
        action="store_true",
        help=(
            "diagnostic: bypass stage 32's slot-0 activity-state cleanup while "
            "keeping its original wait/finalization before the stage-33 transition"
        ),
    )
    parser.add_argument(
        "--patch-stage32-force-after-update",
        action="store_true",
        help=(
            "diagnostic: bypass stage 32's slot-0 activity-state cleanup, run its "
            "finalization helper once, then force the existing stage-33 transition"
        ),
    )
    parser.add_argument(
        "--patch-stage33-force-stage29",
        action="store_true",
        help=(
            "diagnostic: branch early in stage 33's tick to its existing decimal "
            "stage-29 transition block"
        ),
    )
    parser.add_argument(
        "--patch-stage33-async-wait",
        action="store_true",
        help=(
            "diagnostic: force the live stage-33 async/progress wait through to "
            "its existing decimal stage-34 transition"
        ),
    )
    parser.add_argument(
        "--patch-profile-wrapper-ready",
        action="store_true",
        help=(
            "diagnostic: make FUN_003174c8 return the slot/profile wrapper even "
            "while profile_state is still 0"
        ),
    )
    parser.add_argument(
        "--patch-profile-ready-helpers",
        action="store_true",
        help=(
            "diagnostic: stub profile/wrapper readiness helpers so stage-35 "
            "activity proof paths can run without live PINE data writes"
        ),
    )
    parser.add_argument(
        "--patch-activity-setter-profile-gate",
        action="store_true",
        help=(
            "diagnostic: let FUN_00320358 write activity state through the profile "
            "wrapper before FUN_003170e8 reports ready"
        ),
    )
    parser.add_argument(
        "--patch-stage35-early-profile-gate",
        action="store_true",
        help="diagnostic: continue past stage 35's early FUN_003170e8(0) wait",
    )
    parser.add_argument(
        "--patch-stage35-profile-update-busy-gate",
        action="store_true",
        help=(
            "diagnostic: bypass only stage 35's FUN_00318480 busy exit while "
            "leaving the slot-1 state-6 gate intact"
        ),
    )
    parser.add_argument(
        "--patch-stage35-profile-update-gates",
        action="store_true",
        help=(
            "diagnostic: bypass the early busy/state exits in stage 35's "
            "profile update helper at 0x00328e10"
        ),
    )
    parser.add_argument(
        "--patch-stage35-profile-update-force-final",
        action="store_true",
        help=(
            "diagnostic: jump directly to stage 35's final profile update helper "
            "call after resolving slot-1 profile"
        ),
    )
    parser.add_argument(
        "--patch-stage35-force-state3-setup",
        action="store_true",
        help=(
            "diagnostic: skip stage 35's slot/account lookup and jump to its "
            "existing state-3 setup path"
        ),
    )
    parser.add_argument(
        "--patch-stage35-force-stage24-handoff",
        action="store_true",
        help=(
            "diagnostic: bypass stage 35's active activity-state wait and fall "
            "through to its existing stage-24 handoff path"
        ),
    )
    parser.add_argument(
        "--patch-stage35-suppress-activity-handoff",
        action="store_true",
        help=(
            "diagnostic: keep stage 35 from taking its existing stage-24 handoff "
            "when slot-0 activity state is already 0x1a"
        ),
    )
    parser.add_argument(
        "--patch-stage35-force-activity26",
        action="store_true",
        help=(
            "diagnostic: force stage 35's not-ready branch through the existing "
            "slot-0 activity 0x1a / param 5 setter"
        ),
    )
    parser.add_argument(
        "--patch-stage35-force-selected-block",
        action="store_true",
        help="diagnostic: force stage 35's not-ready branch through the selected-data block",
    )
    parser.add_argument(
        "--patch-stage35-force-activity26-state-only",
        action="store_true",
        help=(
            "diagnostic: retarget an already-applied stage-35 force-activity26 patch "
            "to the existing state-only slot-0 activity 0x1a setter"
        ),
    )
    parser.add_argument(
        "--patch-stage35-restore-activity-gate",
        action="store_true",
        help="diagnostic: restore stage 35's original activity-ready branch after force-activity trials",
    )
    parser.add_argument(
        "--patch-stage35-force-stage24-param5",
        action="store_true",
        help="diagnostic: force stage 35's active handoff to stage 24 to use parameter 5",
    )
    parser.add_argument(
        "--patch-stage35-current-selection-id1",
        action="store_true",
        help="diagnostic: make stage 35's current-selection helper return selected id 1",
    )
    parser.add_argument(
        "--patch-stage35-render-mode-ready",
        action="store_true",
        help="diagnostic: force stage 35's render/list mode-7 predicate to return true",
    )
    parser.add_argument(
        "--patch-stage35-render-seed-list",
        action="store_true",
        help=(
            "diagnostic: seed the stage-35 render object with one synthetic "
            "selected/list entry after FUN_00317288(1)"
        ),
    )
    parser.add_argument(
        "--patch-stage35-render-seed-list-data-only",
        action="store_true",
        help=(
            "diagnostic: seed the stage-35 render object with one synthetic "
            "selected/list entry without forcing descriptor masks back to pending"
        ),
    )
    parser.add_argument(
        "--patch-stage35-render-seed-nonzero-qwords",
        action="store_true",
        help=(
            "diagnostic: change the existing stage-35 render seed cave so the "
            "synthetic item-data qwords are nonzero"
        ),
    )
    parser.add_argument(
        "--patch-stage35-render-seed-preserve-qwords",
        action="store_true",
        help=(
            "diagnostic: nop the existing stage-35 render seed cave item-data "
            "qword stores so an earlier writer's qwords survive"
        ),
    )
    parser.add_argument(
        "--patch-frontend-mode7-attach-gates",
        action="store_true",
        help=(
            "diagnostic: bypass FUN_00818bb0 mode-7 frontend attach gates while "
            "preserving the real attach side effects"
        ),
    )
    parser.add_argument(
        "--patch-stage35-activity-detail-ready",
        action="store_true",
        help="diagnostic: force stage 35's activity-detail predicate to return true",
    )
    parser.add_argument(
        "--patch-stage35-byte-state",
        action="store_true",
        help="diagnostic: make the stage-35 state switch and stores use the byte at +0x30",
    )
    parser.add_argument(
        "--patch-stage35-flow-markers",
        action="store_true",
        help=(
            "diagnostic: record stage 35 gate return values and selected-data pointers "
            f"at {STAGE35_FLOW_MARKER_BASE_VA:#x}; requires --patch-profile-wrapper-ready"
        ),
    )
    parser.add_argument(
        "--patch-stage35-selected-lookup-markers",
        action="store_true",
        help=(
            "diagnostic: record stage 35 selected halfword, resolved record pointer, "
            f"record+0x28, and lookup result at {STAGE35_SELECTED_LOOKUP_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-stage35-render-markers",
        action="store_true",
        help=(
            "diagnostic: record stage 35 character-list render helper returns, "
            f"selected ids, iterator indices, and final result at {STAGE35_RENDER_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-character-list-ui-key",
        action="store_true",
        help="diagnostic: pass a non-sentinel key into the character-list UI builder",
    )
    parser.add_argument(
        "--patch-character-list-ui-markers",
        action="store_true",
        help=(
            "diagnostic: record FUN_007bb6b4 character-list UI builder inputs, "
            f"slot choice, and object creation at {CHARACTER_LIST_UI_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-stage35-update-markers",
        action="store_true",
        help=(
            "diagnostic: record stage 35 profile-update readiness, busy, slot-state, "
            f"and FUN_00317288 results at {STAGE35_UPDATE_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-profile-list-helper-markers",
        action="store_true",
        help=(
            "diagnostic: record FUN_00317288 validator returns and final object "
            f"at {PROFILE_LIST_HELPER_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-profile-list-helper-first-validator-gate",
        action="store_true",
        help="diagnostic: bypass FUN_00317288's first validator branch after FUN_004cb108(profile)",
    )
    parser.add_argument(
        "--patch-profile-list-helper-second-validator-gate",
        action="store_true",
        help="diagnostic: bypass FUN_00317288's second validator branch after FUN_007fb700(profile)",
    )
    parser.add_argument(
        "--patch-stage35-late-update-markers",
        action="store_true",
        help=(
            "diagnostic: record late stage-35 update wrapper/object/final-call markers "
            f"at {STAGE35_LATE_UPDATE_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-stage35-active-post-update-markers",
        action="store_true",
        help=(
            "diagnostic: record active stage-35 post-update readiness/activity gates "
            f"at {STAGE35_ACTIVE_POST_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-stage35-final-ready-gate",
        action="store_true",
        help=(
            "diagnostic: force active stage 35 through the existing activity-0x39 "
            "handoff path even when FUN_00819534 returns false"
        ),
    )
    parser.add_argument(
        "--patch-stage35-suppress-final-handoff",
        action="store_true",
        help=(
            "diagnostic: keep active stage 35 from taking the activity-0x39 "
            "handoff when FUN_00819534 returns true"
        ),
    )
    parser.add_argument(
        "--patch-stage35-restore-final-handoff",
        action="store_true",
        help=(
            "diagnostic: restore the original active stage-35 final-ready branch "
            "in a build that already has --patch-stage35-suppress-final-handoff"
        ),
    )
    parser.add_argument(
        "--patch-stage35-final-activity-only",
        action="store_true",
        help=(
            "diagnostic: keep the final-ready activity setter but skip its "
            "manager stage-24 handoff request"
        ),
    )
    parser.add_argument(
        "--patch-stage35-handoff-markers",
        action="store_true",
        help=(
            "diagnostic: record the final stage-35 activity setter and manager "
            f"handoff state at {STAGE35_HANDOFF_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-bap7b-child-markers",
        action="store_true",
        help=(
            "diagnostic: record BAP 0x7b child replay, class lookup, schema decode, "
            f"and row-key compare progress at {BAP7B_CHILD_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--keep-bap-substate-workflow",
        action="store_true",
        help=(
            "with --patch-bap-resource-waits, keep the original branch into the "
            "stage-18 BAP connection workflow instead of jumping directly to stage 19"
        ),
    )
    parser.add_argument(
        "--patch-bap-to-profile-setup",
        action="store_true",
        help=(
            "diagnostic: make the BAP success path skip the child/readiness stage "
            "and transition to decimal stage 20"
        ),
    )
    parser.add_argument(
        "--patch-transition-probe",
        action="store_true",
        help=(
            "diagnostic: record bootflow success-transition caller/stage at "
            f"{TRANSITION_PROBE_MARKER_VA:#x}, then tail-call the original transition helper"
        ),
    )
    parser.add_argument(
        "--patch-cleanup-probe",
        action="store_true",
        help=(
            "diagnostic: record bootflow cleanup caller/state/error at "
            f"{CLEANUP_PROBE_MARKER_VA:#x}, then tail-call the original transition helper"
        ),
    )
    parser.add_argument(
        "--patch-transition-helper-probe",
        action="store_true",
        help=(
            "diagnostic: record every bootflow transition-helper caller/stage/error at "
            f"{TRANSITION_HELPER_MARKER_VA:#x}; replaces the transition/cleanup wrapper probes"
        ),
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
            args.patch_bap_task_error_cleanup,
            args.patch_bap_child_state5_advance,
            args.patch_bap_child_state6_advance,
            args.patch_bap_hmac_verify,
            args.patch_bap_preserve_failed_record,
            args.patch_bap_raw_auth_trampolines,
            args.patch_bap_raw_auth_direct_1e,
            args.patch_raw_1e_bind_markers,
            args.patch_bap14_combined_auth,
            args.patch_bap14_preserve_auth,
            args.patch_bap14_profile_update,
            args.patch_bap14_profile_update_secondary,
            args.patch_bap14_seed_selected_tuple,
            args.patch_bap14_seed_selected_tuple_type4_bind,
            args.patch_bap14_seed_selected_wrapper_type4_bind,
            args.patch_bap14_seed_all_selected_wrapper_type4_bind,
            args.patch_bap14_seed_all_selected_wrapper_type4_bind_render_entry,
            args.patch_bap14_seed_all_selected_wrapper_type4_bind_render_record,
            args.patch_bap14_render_record_table_key,
            args.patch_fun_007fd188_markers,
            args.patch_fun_00804bcc_markers,
            args.patch_fun_007fd628_final_lookup_bypass,
            args.patch_raw_1d_state_guard,
            args.patch_profile_bind_markers,
            args.patch_profile_update_markers,
            args.patch_stage8_error7_gate,
            args.patch_post_bap_ui_waits,
            args.patch_stage22_readiness,
            args.patch_stage24_ui_wait,
            args.patch_stage24_restore_ui_mask_wait,
            args.patch_stage24_restore_ui_wait,
            args.patch_stage24_restore_ui_sync,
            args.patch_stage24_param39_mask_wait,
            args.patch_stage24_param39_root_mask_bits,
            args.patch_stage24_param39_blocker_mask_bits,
            args.patch_stage24_param0_clear_wait_flags,
            args.patch_stage24_param5_clear_wait_flags,
            args.patch_stage25_skip_stage26,
            args.patch_stage25_restore_stage26,
            args.patch_stage26_profile_gate,
            args.patch_stage27_mask_wait,
            args.patch_stage27_ready_handoff,
            args.patch_stage34_timer_handoff,
            args.patch_stage28_final_gate,
            args.patch_stage29_async_wait,
            args.patch_stage29_force_stage30,
            args.patch_stage30_suppress_error_loop,
            args.patch_stage30_force_stage31_on_account_miss,
            args.patch_stage32_force_stage33,
            args.patch_stage32_force_success_wait,
            args.patch_stage32_force_after_update,
            args.patch_stage33_force_stage29,
            args.patch_stage33_async_wait,
            args.patch_profile_wrapper_ready,
            args.patch_profile_ready_helpers,
            args.patch_activity_setter_profile_gate,
            args.patch_stage35_early_profile_gate,
            args.patch_stage35_profile_update_busy_gate,
            args.patch_stage35_profile_update_gates,
            args.patch_stage35_profile_update_force_final,
            args.patch_stage35_force_state3_setup,
            args.patch_stage35_force_stage24_handoff,
            args.patch_stage35_suppress_activity_handoff,
            args.patch_stage35_force_activity26,
            args.patch_stage35_force_selected_block,
            args.patch_stage35_force_activity26_state_only,
            args.patch_stage35_restore_activity_gate,
            args.patch_stage35_force_stage24_param5,
            args.patch_stage35_current_selection_id1,
            args.patch_stage35_render_mode_ready,
            args.patch_stage35_render_seed_list,
            args.patch_stage35_render_seed_list_data_only,
            args.patch_stage35_render_seed_nonzero_qwords,
            args.patch_stage35_render_seed_preserve_qwords,
            args.patch_frontend_mode7_attach_gates,
            args.patch_stage35_activity_detail_ready,
            args.patch_stage35_byte_state,
            args.patch_stage35_flow_markers,
            args.patch_stage35_selected_lookup_markers,
            args.patch_stage35_render_markers,
            args.patch_character_list_ui_key,
            args.patch_character_list_ui_markers,
            args.patch_stage35_update_markers,
            args.patch_profile_list_helper_markers,
            args.patch_profile_list_helper_first_validator_gate,
            args.patch_profile_list_helper_second_validator_gate,
            args.patch_stage35_late_update_markers,
            args.patch_stage35_active_post_update_markers,
            args.patch_stage35_final_ready_gate,
            args.patch_stage35_suppress_final_handoff,
            args.patch_stage35_restore_final_handoff,
            args.patch_stage35_final_activity_only,
            args.patch_stage35_handoff_markers,
            args.patch_bap7b_child_markers,
            args.keep_bap_substate_workflow,
            args.patch_bap_to_profile_setup,
            args.patch_transition_probe,
            args.patch_cleanup_probe,
            args.patch_transition_helper_probe,
            args.dry_run,
        )
    except Exception as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
