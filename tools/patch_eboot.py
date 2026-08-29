#!/usr/bin/env python3
"""Create a minimally patched Destiny EBOOT ELF for local private-server testing."""

from __future__ import annotations

import argparse
from dataclasses import dataclass, field
from datetime import datetime, timezone
import hashlib
import json
import pathlib
import shutil
import sys


DESTINY_GAME_ID = "NPUB31202"
DEFAULT_PATCHED_NAME = "EBOOT.d1patch.elf"

# Destiny's decrypted EBOOT maps its first PT_LOAD at VA 0x10000 in this build.
FIRST_LOAD_VADDR = 0x10000


def padded_ascii(value: str, size: int) -> bytes:
    data = value.encode("ascii") + b"\x00"
    if len(data) > size:
        raise ValueError(f"{value!r} is {len(data)} bytes including NUL; max is {size}")
    return data + (b"\x00" * (size - len(data)))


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
DEMONWARE_PS3_AUTH_INFO_VALIDATOR_OLD = bytes.fromhex("f821fec17c0802a6")  # stdu r1,-0x140(r1); mflr r0
DEMONWARE_PS3_AUTH_INFO_VALIDATOR_NEW = bytes.fromhex("386000014e800020")  # li r3,1; blr
DEMONWARE_AUTH_SUCCESS_SHORTCUT_VA = 0x00A24CC8
DEMONWARE_AUTH_SUCCESS_SHORTCUT_OLD = bytes.fromhex("3ae100983a410078")  # addi r23,r1,0x98; addi r18,r1,0x78
DEMONWARE_AUTH_SUCCESS_SHORTCUT_NEW = bytes.fromhex("386002bc4bffffa4")  # li r3,700; b epilogue

CONTENT_MANIFEST_SIGNATURE_FLAG_VA = 0x0179D5F4
CONTENT_MANIFEST_SIGNATURE_FLAG_OLD = b"\x01"
CONTENT_MANIFEST_SIGNATURE_FLAG_NEW = b"\x00"
CONTENT_MANIFEST_URL_DEFAULT_VA = 0x011BD200
CONTENT_MANIFEST_URL_DEFAULT_SIZE = 0x100
CONTENT_MANIFEST_URL_DEFAULT_OLD = b"\x00" * CONTENT_MANIFEST_URL_DEFAULT_SIZE
CONTENT_MANIFEST_URL_DEFAULT_NEW = padded_ascii(
    "https://www1.signon.deadorbit.net/m",
    CONTENT_MANIFEST_URL_DEFAULT_SIZE,
)
CONTENT_MANIFEST_TOKEN_DEFAULT_VA = 0x011BD301
CONTENT_MANIFEST_TOKEN_DEFAULT_SIZE = 0x25
CONTENT_MANIFEST_TOKEN_DEFAULT_OLD = b"\x00" * CONTENT_MANIFEST_TOKEN_DEFAULT_SIZE
CONTENT_MANIFEST_TOKEN_DEFAULT_NEW = padded_ascii(
    "d1-local-config",
    CONTENT_MANIFEST_TOKEN_DEFAULT_SIZE,
)

# ContinueProcessActivityWorldTransition calls the local activity-DLC predicate,
# compares its boolean result at 0x0036ea20, then branches around the existing
# error-0x17 path when that result is false.  Replacing only the conditional
# branch preserves the predicate call and the rest of the transition state
# machine while treating its result as admitted.  This is an owned-content
# compatibility patch for local preservation work, not a server entitlement.
WORLD_TRANSITION_DLC_REJECTION_BRANCH_VA = 0x0036EA24
WORLD_TRANSITION_DLC_REJECTION_BRANCH_OLD = bytes.fromhex("4182001c")  # beq 0x0036ea40
WORLD_TRANSITION_DLC_REJECTION_BRANCH_NEW = bytes.fromhex("4800001c")  # b   0x0036ea40

# The activity permission expression separately tests runtime unlock 0x138b,
# which maps to local account-offer slot 248 ("The Taken King").  An owned
# physical copy without its digital RAP decodes that offer as status 1, while
# CheckRuntimeUnlockFlagCont accepts only status 2.  Keep the compatibility
# bypass scoped to this one entitlement operand: all other account offers,
# progression flags, rank checks, and node requirements still use the retail
# evaluator.
TTK_ACCOUNT_OFFER_RUNTIME_ID = 0x138B
RUNTIME_UNLOCK_FLAG_CHECK_VA = 0x00C5BE34
RUNTIME_UNLOCK_FLAG_CHECK_OLD = bytes.fromhex("7c840734")  # extsh r4,r4
TTK_ACCOUNT_OFFER_BYPASS_CAVE_VA = 0x010D8EC0
TTK_ACCOUNT_OFFER_BYPASS_CAVE_SIZE = 0x20

SIGNON_URL_FORMAT_VA = 0x011BA1A0
SIGNON_URL_FORMAT_SIZE = 0x18
SIGNON_URL_FORMAT_OLD = padded_ascii("https://www%d.%s/%s", SIGNON_URL_FORMAT_SIZE)
SIGNON_PATH_FORMAT_VA = 0x011BA1B8
SIGNON_PATH_FORMAT_SIZE = 0x20
SIGNON_PATH_FORMAT_OLD = padded_ascii(
    "SignOn?platform=%s&build=%s",
    SIGNON_PATH_FORMAT_SIZE,
)
SIGNON_GRAVITY_DOMAIN_VA = 0x011BA1D8
SIGNON_DEADORBIT_DOMAIN_VA = 0x011BA1F8
SIGNON_GRAVITY_DOMAIN_SIZE = 0x20
SIGNON_DEADORBIT_DOMAIN_SIZE = 0x18
SIGNON_GRAVITY_DOMAIN_OLD = padded_ascii("signon.gravityshavings.net", SIGNON_GRAVITY_DOMAIN_SIZE)
SIGNON_DEADORBIT_DOMAIN_OLD = padded_ascii("signon.deadorbit.net", SIGNON_DEADORBIT_DOMAIN_SIZE)

DEMONWARE_AUTH_HTTPS_PORT_VA = 0x0042CC08
DEMONWARE_AUTH_HTTPS_PORT_OLD = bytes.fromhex("38e001bb")  # li r7,443

BAP0B_MARKER_BASE_VA = 0x01A72F60
BAP0B_SECONDARY_QUEUE_CAVE_VA = 0x01271510
BAP0B_GENERATED_DISPATCH_CAVE_VA = 0x0120EBF0
BAP0B_OUTER_CALLER_CAVE_VA = 0x012133F0
SCHEDULER_INNER_TRACE_CAVES = (
    0x01270D10,
    0x01272430,
    0x01272C00,
    0x01273440,
    0x01273CB0,
)
SCHEDULER_INNER_TRACE_CAVE_SIZE = 0x240
SCHEDULER_INNER_STEP_CAVES = (
    0x01270D10,
    0x01272430,
)
SCHEDULER_INNER_STEP_CAVE_SIZE = 0x240
SCHEDULER_79666C_STEP_CAVES = (
    0x01270D10,
    0x01272430,
)
SCHEDULER_79666C_STEP_CAVE_SIZE = 0x240
SCHEDULER_79666C_BULK_CALL_CAVES = (
    (BAP0B_GENERATED_DISPATCH_CAVE_VA, 0x400),
    (BAP0B_OUTER_CALLER_CAVE_VA, 0x400),
    (BAP0B_SECONDARY_QUEUE_CAVE_VA, 0x250),
)
BAP0B_CALLBACK_ARGS_CAVE_VA = BAP0B_SECONDARY_QUEUE_CAVE_VA
BAP0B_CALLBACK_ARGS_CAVE_SIZE = 0x250
BAP0B_DISPATCH_ONLY_CAVE_VA = BAP0B_GENERATED_DISPATCH_CAVE_VA
BAP0B_DISPATCH_ONLY_CAVE_SIZE = 0x400
BAP_SECONDARY_ROUTER_CAVE_VA = BAP0B_GENERATED_DISPATCH_CAVE_VA
BAP_SECONDARY_ROUTER_CAVE_SIZE = 0x400
BAP0B_INGRESS_CAVE_VA = BAP0B_SECONDARY_QUEUE_CAVE_VA
BAP0B_INGRESS_CAVE_SIZE = 0x250
BAP0B_RESPONSE_RESULT_CAVE_VA = 0x01272430
BAP0B_RESPONSE_RESULT_CAVE_SIZE = 0x200
BAP0B_VALIDATOR_CAVE_VA = 0x01272C00
BAP0B_VALIDATOR_CAVE_SIZE = 0x240
BAP_SIM_EVENT_CAVE_VA = BAP0B_VALIDATOR_CAVE_VA
BAP_SIM_EVENT_CAVE_SIZE = 0x240
BAP_TYPE11_BUILDER_CAVE_VA = 0x01273440
BAP_TYPE11_BUILDER_CAVE_SIZE = 0x240
BAP_EVENT_APPLY_CAVE_VA = BAP0B_OUTER_CALLER_CAVE_VA
BAP_EVENT_APPLY_CAVE_SIZE = 0x400
BAP_EVENT_QUEUE_CAVE_VA = 0x01273CB0
BAP_EVENT_QUEUE_CAVE_SIZE = 0x100
RAW_EVENT_QUEUE_CAVE_VA = BAP_EVENT_QUEUE_CAVE_VA
RAW_EVENT_QUEUE_CAVE_SIZE = 0x200
BAP_WORLD_GOAL_CAVE_VA = 0x01273CB0
BAP_WORLD_GOAL_CAVE_SIZE = 0x200
BAP_SIM_EVENT_COPY_CAVE_VA = BAP_EVENT_APPLY_CAVE_VA
BAP_SIM_EVENT_COPY_CAVE_SIZE = 0x100
BAP_BUILDER_CALLSITE_CAVE_VA = 0x01270D10
BAP_BUILDER_CALLSITE_CAVE_SIZE = 0x80
BAP_ROUTE_STATE_CAVE_VA = 0x01270D10
BAP_ROUTE_STATE_CAVE_SIZE = 0x240
BAP_ROUTE_COPY_CAVE_VA = BAP0B_RESPONSE_RESULT_CAVE_VA
BAP_ROUTE_COPY_CAVE_SIZE = 0x200
BAP_ROUTE_BUILD_CAVE_VA = BAP0B_VALIDATOR_CAVE_VA
BAP_ROUTE_BUILD_CAVE_SIZE = 0x200
BAP_ROUTE_SOURCE_CAVE_VA = BAP_ROUTE_COPY_CAVE_VA
BAP_ROUTE_SOURCE_CAVE_SIZE = 0x200
BAP_ROUTE_DISPATCH_CAVE_VA = BAP_TYPE11_BUILDER_CAVE_VA
BAP_ROUTE_DISPATCH_CAVE_SIZE = 0x240
BAP_ID0B_DIRECT_GATE_CAVE_VA = BAP_BUILDER_CALLSITE_CAVE_VA
BAP_ID0B_DIRECT_GATE_CAVE_SIZE = 0x100
BAP_ID0B_THRESHOLD_VA = 0x0175EA28
BAP_ID0B_THRESHOLD_DEFAULT = (0xFFFFFFFF).to_bytes(4, "big")
BAP_ID0B_THRESHOLD_ZERO = (0).to_bytes(4, "big")
BAP_ROUTE_PROGRESS_CALLBACK_CAVE_VA = BAP_BUILDER_CALLSITE_CAVE_VA
BAP_ROUTE_PROGRESS_CALLBACK_CAVE_SIZE = 0x80
BAP_ROUTE_PROGRESS_TICK_CAVE_VA = BAP_BUILDER_CALLSITE_CAVE_VA
BAP_ROUTE_PROGRESS_TICK_CAVE_SIZE = 0x100
BAP_ROUTE_SELECTION_CAVE_VA = BAP_BUILDER_CALLSITE_CAVE_VA
BAP_ROUTE_SELECTION_CAVE_SIZE = 0x100
BAP_SLICE_DISPATCH_CAVE_VA = 0x01270D10
BAP_SLICE_DISPATCH_CAVE_SIZE = 0x80
BAP_ACTIVITY_STATE_CAVE_VA = 0x01270D10
BAP_ACTIVITY_STATE_CAVE_SIZE = 0x100
BAP_ACTIVITY_STATE6_WRITER_CAVE_VA = 0x010D8F40
BAP_ACTIVITY_STATE6_WRITER_CAVE_SIZE = 0x100
# The full four-writer probe above predates the live Venus work. Populating its
# 0x010d8f40 region perturbs the first selected-account setup even when neither
# late writer executes. The adjacent 0x010d8ec0..0x010d8f3f region has been
# exercised successfully by the terminal-helper probe, so keep the two-writer
# Venus diagnostic wholly inside that independently proven cave.
BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_VA = 0x010D8EC0
BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_SIZE = 0x80
BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_VA = 0x010D9040
BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_SIZE = 0x100
BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_VA = 0x010D9140
BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_SIZE = 0x80
BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_VA = 0x010D96C0
BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_SIZE = 0x80
BAP_ACTIVITY_TRANSPORT_SEND_CAVE_VA = 0x010D9740
BAP_ACTIVITY_TRANSPORT_SEND_CAVE_SIZE = 0x80
BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_VA = 0x010D97C0
BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_SIZE = 0x40
ACTIVITY_RESOURCE_IDENTITY_HOOK_VA = 0x002096A4
ACTIVITY_RESOURCE_IDENTITY_HOOK_OLD = bytes.fromhex("f821ff61")  # stdu r1,-0xa0(r1)
ACTIVITY_RESOURCE_IDENTITY_RESUME_VA = 0x002096A8
ACTIVITY_RESOURCE_IDENTITY_SOURCE = "act_venus_m02_southern_tides"
ACTIVITY_IDENTITY_OVERRIDE_JOIN_VA = 0x0036EAF4
ACTIVITY_IDENTITY_OVERRIDE_JOIN_OLD = bytes.fromhex("38600003")  # li r3,3
ACTIVITY_RESOURCE_IDENTITY_CAVE_VA = BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_VA
ACTIVITY_IDENTITY_OVERRIDE_CAVE_VA = BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_VA
ACTIVITY_IDENTITY_WORLD_CAVE_VA = ACTIVITY_IDENTITY_OVERRIDE_CAVE_VA
ACTIVITY_IDENTITY_OVERRIDE_DATA_VA = ACTIVITY_IDENTITY_OVERRIDE_CAVE_VA + 0x20
ACTIVITY_RESOURCE_IDENTITY_SOURCE_DATA_VA = ACTIVITY_IDENTITY_OVERRIDE_DATA_VA + 0x28
ACTIVITY_IDENTITY_SIZE = 0x28
ACTIVITY_IDENTITY_MEMCPY_VA = 0x000BAAEC
ACTIVITY_INITIAL_SLICE_TRANSITION_LOAD_VA = 0x0033374C
ACTIVITY_INITIAL_SLICE_TRANSITION_LOAD_OLD = bytes.fromhex("80bf0004")  # lwz r5,4(r31)
ACTIVITY_INITIAL_SLICE_NOTIFY_LOAD_VA = 0x0033377C
ACTIVITY_INITIAL_SLICE_NOTIFY_LOAD_OLD = bytes.fromhex("807f0004")  # lwz r3,4(r31)
BAP_DIRECT12D_CAVE_VA = 0x01270D10
BAP_DIRECT12D_CAVE_SIZE = 0x160
BAP_PUSH_DISPATCH_CAVE_VA = 0x01270D10
BAP_PUSH_DISPATCH_CAVE_SIZE = 0x240
BAP_RAW_1D_GATE_CAVE_VA = 0x010D8EC0
BAP_RAW_1D_GATE_CAVE_SIZE = 0x300
BAP_RAW_1D_STATE_MACHINE_CAVE_VA = BAP_RAW_1D_GATE_CAVE_VA
BAP_RAW_1D_STATE_MACHINE_CAVE_SIZE = 0x180
BAP_ACTIVITY_TERMINAL_HELPER_CAVE_VA = BAP_RAW_1D_GATE_CAVE_VA
BAP_ACTIVITY_TERMINAL_HELPER_CAVE_SIZE = 0x80
BAP_09_HANDLER_CAVE_VA = BAP_EVENT_QUEUE_CAVE_VA
BAP_09_HANDLER_CAVE_SIZE = 0x240
BAP_1B_PARSER_CAVE_VA = BAP0B_RESPONSE_RESULT_CAVE_VA
BAP_1B_PARSER_CAVE_SIZE = 0x260
BAP_1B_NOTIFY_CAVE_VA = BAP0B_VALIDATOR_CAVE_VA
BAP_1B_NOTIFY_CAVE_SIZE = 0x240
BAP_1B_COPY_RETURN_CAVE_VA = BAP_TYPE11_BUILDER_CAVE_VA
BAP_1B_COPY_RETURN_CAVE_SIZE = 0x80
BAP_1B_RAW_ENTRY_CAVE_VA = BAP_1B_COPY_RETURN_CAVE_VA + 0x80
BAP_1B_RAW_ENTRY_CAVE_SIZE = 0x100
SIGNON_SUCCESS_CAVE_VA = BAP0B_RESPONSE_RESULT_CAVE_VA
SIGNON_SUCCESS_CAVE_SIZE = 0x100
SIGNON_PUMP_CAVE_VA = BAP0B_RESPONSE_RESULT_CAVE_VA
SIGNON_PUMP_CAVE_SIZE = 0x260
BOOTFLOW_TRANSITION_CAVE_VA = BAP_BUILDER_CALLSITE_CAVE_VA
BOOTFLOW_TRANSITION_CAVE_SIZE = 0x240
SIGNON_AUTH_CONSUMER_CAVE_VA = BAP_BUILDER_CALLSITE_CAVE_VA
SIGNON_AUTH_CONSUMER_CAVE_SIZE = 0x240
SIGNON_AUTH_MACHINE_CAVE_VA = BAP_BUILDER_CALLSITE_CAVE_VA
SIGNON_AUTH_MACHINE_CAVE_SIZE = 0x240
SIGNON_PUBLIC_FLAG_GATE_CAVE_VA = BAP0B_SECONDARY_QUEUE_CAVE_VA
SIGNON_PUBLIC_FLAG_GATE_CAVE_SIZE = 0x120
SIGNON_STAGE6_DETAIL_CAVE_VA = BAP0B_VALIDATOR_CAVE_VA
SIGNON_STAGE6_DETAIL_CAVE_SIZE = 0x100
SIGNON_DETAIL_PARSE_CAVE_VA = BAP_TYPE11_BUILDER_CAVE_VA
SIGNON_DETAIL_PARSE_CAVE_SIZE = 0x100
# Disabled for normal builds: a 2026-05-11 trial using 0x01273cb0 for a
# lifecycle marker stalled after /m before BAP. Keep the generator below only as
# a relocation template for a future proven-safe cave.
BAP_ROUTE_LIFECYCLE_CAVE_VA = BAP_EVENT_QUEUE_CAVE_VA
BAP_ROUTE_LIFECYCLE_CAVE_SIZE = 0x80


@dataclass(frozen=True)
class Patch:
    name: str
    va: int
    old: bytes
    new: bytes
    summary: str
    alternative_old: tuple[bytes, ...] = field(default_factory=tuple)


def world_transition_dlc_rejection_bypass_patches() -> list[Patch]:
    cave_va = TTK_ACCOUNT_OFFER_BYPASS_CAVE_VA
    cave_words = [
        ppc_extsh(4, 4),
        ppc_cmpwi(4, TTK_ACCOUNT_OFFER_RUNTIME_ID),
        ppc_bne(cave_va + 0x08, cave_va + 0x14),
        ppc_li(3, 1),
        0x4E800020,  # blr
        ppc_branch(cave_va + 0x14, RUNTIME_UNLOCK_FLAG_CHECK_VA + 4),
    ]
    cave = ppc_words(*cave_words).ljust(TTK_ACCOUNT_OFFER_BYPASS_CAVE_SIZE, b"\x00")
    return [
        Patch(
            name="world-transition DLC rejection branch",
            va=WORLD_TRANSITION_DLC_REJECTION_BRANCH_VA,
            old=WORLD_TRANSITION_DLC_REJECTION_BRANCH_OLD,
            new=WORLD_TRANSITION_DLC_REJECTION_BRANCH_NEW,
            summary=(
                "always take the existing admitted path after the local activity-DLC "
                "predicate; preserve server-selected activity and world state"
            ),
        ),
        Patch(
            name="Taken King account-offer predicate hook",
            va=RUNTIME_UNLOCK_FLAG_CHECK_VA,
            old=RUNTIME_UNLOCK_FLAG_CHECK_OLD,
            new=ppc_words(
                ppc_branch(RUNTIME_UNLOCK_FLAG_CHECK_VA, TTK_ACCOUNT_OFFER_BYPASS_CAVE_VA)
            ),
            summary=(
                "route runtime unlock checks through a narrow compatibility shim for "
                "The Taken King account-offer operand 0x138b"
            ),
        ),
        Patch(
            name="Taken King account-offer predicate shim",
            va=TTK_ACCOUNT_OFFER_BYPASS_CAVE_VA,
            old=b"\x00" * TTK_ACCOUNT_OFFER_BYPASS_CAVE_SIZE,
            new=cave,
            summary=(
                "return true only for runtime unlock 0x138b, then preserve the retail "
                "runtime-unlock evaluator for every other operand"
            ),
        ),
    ]


def add_bap0b_row_identity_marker(cave: bytes) -> bytes:
    cave_with_slack = bytearray(cave)
    if len(cave_with_slack) < 0x250:
        cave_with_slack.extend(b"\x00" * (0x250 - len(cave_with_slack)))
    # Runs after the primary row pointer has been loaded into r27 at 0x00418910.
    row_identity_marker = bytes.fromhex(
        "3d6001a7"  # lis r11,0x1a7
        "39400b53"  # li r10,0xb53
        "914b2f60"  # stw r10,0x2f60(r11)
        "936b30e8"  # stw r27,0x30e8(r11)
        "819b0000"  # lwz r12,0(r27)
        "918b30ec"  # stw r12,0x30ec(r11)
        "819b0004"  # lwz r12,4(r27)
        "918b30f0"  # stw r12,0x30f0(r11)
        "819b0008"  # lwz r12,8(r27)
        "918b30f4"  # stw r12,0x30f4(r11)
        "3fc0017d"  # lis r30,381 (original instruction)
        "4b1a71c8"  # b 0x00418918
    )
    cave_with_slack[0x214 : 0x214 + len(row_identity_marker)] = row_identity_marker
    return bytes(cave_with_slack)


def ppc_words(*words: int) -> bytes:
    return b"".join(word.to_bytes(4, "big") for word in words)


def activity_identity_override_patches(activity_name: str) -> list[Patch]:
    identity = padded_ascii(activity_name, ACTIVITY_IDENTITY_SIZE)
    source_identity = padded_ascii(ACTIVITY_RESOURCE_IDENTITY_SOURCE, ACTIVITY_IDENTITY_SIZE)
    resource_cave_va = ACTIVITY_RESOURCE_IDENTITY_CAVE_VA
    world_cave_va = ACTIVITY_IDENTITY_WORLD_CAVE_VA
    data_va = ACTIVITY_IDENTITY_OVERRIDE_DATA_VA
    source_data_va = ACTIVITY_RESOURCE_IDENTITY_SOURCE_DATA_VA
    resume_va = ACTIVITY_IDENTITY_OVERRIDE_JOIN_VA + 4
    return [
        Patch(
            name="activity resource identity request hook",
            va=ACTIVITY_RESOURCE_IDENTITY_HOOK_VA,
            old=ACTIVITY_RESOURCE_IDENTITY_HOOK_OLD,
            new=ppc_words(
                ppc_branch(ACTIVITY_RESOURCE_IDENTITY_HOOK_VA, resource_cave_va)
            ),
            summary=(
                "rewrite the activity-manager request identity at the validated "
                "resource-lookup function entry"
            ),
        ),
        Patch(
            name="activity resource identity request cave",
            va=resource_cave_va,
            old=b"\x00" * 136,
            new=ppc_words(
                ppc_stdu(1, 1, -0x60),
                ppc_std(0, 1, 0x10),
                ppc_std(5, 1, 0x18),
                ppc_std(6, 1, 0x20),
                ppc_std(7, 1, 0x28),
                ppc_std(8, 1, 0x30),
                ppc_lis(5, (source_data_va >> 16) & 0xFFFF),
                ppc_ori(5, 5, source_data_va & 0xFFFF),
                ppc_addi(5, 5, -4),
                ppc_addi(6, 4, -4),
                ppc_li(0, ACTIVITY_IDENTITY_SIZE // 4),
                ppc_mtctr(0),
                ppc_lwzu(7, 5, 4),
                ppc_lwzu(8, 6, 4),
                ppc_cmpw(7, 8),
                ppc_bne(resource_cave_va + 0x3C, resource_cave_va + 0x68),
                ppc_bdnz(resource_cave_va + 0x40, resource_cave_va + 0x30),
                ppc_lis(5, (data_va >> 16) & 0xFFFF),
                ppc_ori(5, 5, data_va & 0xFFFF),
                ppc_addi(5, 5, -4),
                ppc_addi(6, 4, -4),
                ppc_li(0, ACTIVITY_IDENTITY_SIZE // 4),
                ppc_mtctr(0),
                ppc_lwzu(0, 5, 4),
                ppc_stwu(0, 6, 4),
                ppc_bdnz(resource_cave_va + 0x64, resource_cave_va + 0x5C),
                ppc_ld(0, 1, 0x10),
                ppc_ld(5, 1, 0x18),
                ppc_ld(6, 1, 0x20),
                ppc_ld(7, 1, 0x28),
                ppc_ld(8, 1, 0x30),
                ppc_addi(1, 1, 0x60),
                ppc_stdu(1, 1, -0xA0),  # displaced instruction at 0x002096a4
                ppc_branch(resource_cave_va + 0x84, ACTIVITY_RESOURCE_IDENTITY_RESUME_VA),
            ),
            summary=(
                f"when r4 exactly matches {ACTIVITY_RESOURCE_IDENTITY_SOURCE!r}, copy "
                "the requested 40-byte activity identity into the activity-manager "
                "request buffer, then tail-call its original lookup"
            ),
        ),
        Patch(
            name="activity transition identity common-path hook",
            va=ACTIVITY_IDENTITY_OVERRIDE_JOIN_VA,
            old=ACTIVITY_IDENTITY_OVERRIDE_JOIN_OLD,
            new=ppc_words(ppc_branch(ACTIVITY_IDENTITY_OVERRIDE_JOIN_VA, world_cave_va)),
            summary=(
                "override the requested identity after either source path in "
                "ContinueProcessActivityWorldTransition"
            ),
        ),
        Patch(
            name="activity transition identity override cave",
            va=world_cave_va,
            old=b"\x00" * 28,
            new=ppc_words(
                ppc_lis(4, (data_va >> 16) & 0xFFFF),
                ppc_ori(4, 4, data_va & 0xFFFF),
                ppc_addi(3, 31, 0x600),
                ppc_li(5, ACTIVITY_IDENTITY_SIZE),
                ppc_branch_link(world_cave_va + 0x10, ACTIVITY_IDENTITY_MEMCPY_VA),
                ppc_li(3, 3),  # displaced instruction
                ppc_branch(world_cave_va + 0x18, resume_va),
            ),
            summary=(
                "copy the requested 40-byte activity identity to transition "
                "owner+0x600 and resume the common path"
            ),
        ),
        Patch(
            name="activity transition identity data",
            va=data_va,
            old=b"\x00" * ACTIVITY_IDENTITY_SIZE,
            new=identity,
            summary=f"force activity transition identity to {activity_name!r}",
        ),
        Patch(
            name="activity resource identity source-filter data",
            va=source_data_va,
            old=b"\x00" * ACTIVITY_IDENTITY_SIZE,
            new=source_identity,
            summary=(
                "only rewrite the activity-manager resource request that exactly "
                f"matches {ACTIVITY_RESOURCE_IDENTITY_SOURCE!r}"
            ),
        ),
    ]


def activity_initial_slice_index_patches(slice_index: int) -> list[Patch]:
    if not 0 <= slice_index <= 0x7FFF:
        raise ValueError(
            f"activity initial slice index {slice_index} is outside li's 0..32767 range"
        )
    return [
        Patch(
            name="activity initial slice transition index",
            va=ACTIVITY_INITIAL_SLICE_TRANSITION_LOAD_VA,
            old=ACTIVITY_INITIAL_SLICE_TRANSITION_LOAD_OLD,
            new=ppc_words(ppc_li(5, slice_index)),
            summary=(
                "force TransitionActivitySliceSet's initial activity-local "
                f"slice index to {slice_index}"
            ),
        ),
        Patch(
            name="activity initial slice notification index",
            va=ACTIVITY_INITIAL_SLICE_NOTIFY_LOAD_VA,
            old=ACTIVITY_INITIAL_SLICE_NOTIFY_LOAD_OLD,
            new=ppc_words(ppc_li(3, slice_index)),
            summary=(
                "report the forced initial activity-local slice index "
                f"{slice_index} on successful instantiation"
            ),
        ),
    ]


def ppc_branch(src: int, dst: int) -> int:
    offset = dst - src
    if offset % 4:
        raise ValueError(f"unaligned branch from {src:#x} to {dst:#x}")
    if not -(1 << 25) <= offset < (1 << 25):
        raise ValueError(f"branch from {src:#x} to {dst:#x} is out of range")
    return 0x48000000 | (offset & 0x03FFFFFC)


def ppc_branch_link(src: int, dst: int) -> int:
    return ppc_branch(src, dst) | 1


def ppc_beq(src: int, dst: int) -> int:
    offset = dst - src
    if offset % 4:
        raise ValueError(f"unaligned conditional branch from {src:#x} to {dst:#x}")
    if not -(1 << 15) <= offset < (1 << 15):
        raise ValueError(f"conditional branch from {src:#x} to {dst:#x} is out of range")
    return 0x41820000 | (offset & 0xFFFC)


def ppc_bne(src: int, dst: int) -> int:
    offset = dst - src
    if offset % 4:
        raise ValueError(f"unaligned conditional branch from {src:#x} to {dst:#x}")
    if not -(1 << 15) <= offset < (1 << 15):
        raise ValueError(f"conditional branch from {src:#x} to {dst:#x} is out of range")
    return 0x40820000 | (offset & 0xFFFC)


def ppc_lis(rd: int, imm: int) -> int:
    return 0x3C000000 | (rd << 21) | (imm & 0xFFFF)


def ppc_li(rd: int, imm: int) -> int:
    return 0x38000000 | (rd << 21) | (imm & 0xFFFF)


def ppc_load_imm32(rd: int, value: int) -> list[int]:
    return [
        ppc_lis(rd, (value >> 16) & 0xFFFF),
        ppc_ori(rd, rd, value & 0xFFFF),
    ]


def ppc_addi(rd: int, ra: int, imm: int) -> int:
    return 0x38000000 | (rd << 21) | (ra << 16) | (imm & 0xFFFF)


def ppc_addic(rd: int, ra: int, imm: int) -> int:
    return 0x30000000 | (rd << 21) | (ra << 16) | (imm & 0xFFFF)


def ppc_ori(ra: int, rs: int, imm: int) -> int:
    return 0x60000000 | (rs << 21) | (ra << 16) | (imm & 0xFFFF)


def ppc_stw(rs: int, ra: int, disp: int) -> int:
    return 0x90000000 | (rs << 21) | (ra << 16) | (disp & 0xFFFF)


def ppc_lwz(rt: int, ra: int, disp: int) -> int:
    return 0x80000000 | (rt << 21) | (ra << 16) | (disp & 0xFFFF)


def ppc_lwzu(rt: int, ra: int, disp: int) -> int:
    return 0x84000000 | (rt << 21) | (ra << 16) | (disp & 0xFFFF)


def ppc_stwu(rs: int, ra: int, disp: int) -> int:
    return 0x94000000 | (rs << 21) | (ra << 16) | (disp & 0xFFFF)


def ppc_bdnz(src: int, dst: int) -> int:
    offset = dst - src
    if offset % 4:
        raise ValueError(f"unaligned conditional branch from {src:#x} to {dst:#x}")
    if not -(1 << 15) <= offset < (1 << 15):
        raise ValueError(f"conditional branch from {src:#x} to {dst:#x} is out of range")
    return 0x42000000 | (offset & 0xFFFC)


def ppc_lhz(rt: int, ra: int, disp: int) -> int:
    return 0xA0000000 | (rt << 21) | (ra << 16) | (disp & 0xFFFF)


def ppc_cmpwi(ra: int, imm: int, cr: int = 0) -> int:
    return 0x2C000000 | (cr << 23) | (ra << 16) | (imm & 0xFFFF)


def ppc_cmpw(ra: int, rb: int, cr: int = 0) -> int:
    return 0x7C000000 | (cr << 23) | (ra << 16) | (rb << 11)


def ppc_extsh(ra: int, rs: int) -> int:
    return 0x7C000734 | (rs << 21) | (ra << 16)


def ppc_stdu(rs: int, ra: int, disp: int) -> int:
    if disp % 4:
        raise ValueError(f"stdu displacement must be 4-byte aligned: {disp:#x}")
    return 0xF8000001 | (rs << 21) | (ra << 16) | (disp & 0xFFFC)


def ppc_ld(rt: int, ra: int, disp: int) -> int:
    if disp % 4:
        raise ValueError(f"ld displacement must be 4-byte aligned: {disp:#x}")
    return 0xE8000000 | (rt << 21) | (ra << 16) | (disp & 0xFFFC)


def ppc_std(rs: int, ra: int, disp: int) -> int:
    if disp % 4:
        raise ValueError(f"std displacement must be 4-byte aligned: {disp:#x}")
    return 0xF8000000 | (rs << 21) | (ra << 16) | (disp & 0xFFFC)


def ppc_lbz(rt: int, ra: int, disp: int) -> int:
    return 0x88000000 | (rt << 21) | (ra << 16) | (disp & 0xFFFF)


def ppc_stb(rs: int, ra: int, disp: int) -> int:
    return 0x98000000 | (rs << 21) | (ra << 16) | (disp & 0xFFFF)


def ppc_stbx(rs: int, ra: int, rb: int) -> int:
    return 0x7C0001AE | (rs << 21) | (ra << 16) | (rb << 11)


def ppc_lbzx(rt: int, ra: int, rb: int) -> int:
    return 0x7C0000AE | (rt << 21) | (ra << 16) | (rb << 11)


def ppc_lwzx(rt: int, ra: int, rb: int) -> int:
    return 0x7C00002E | (rt << 21) | (ra << 16) | (rb << 11)


def ppc_addc(rt: int, ra: int, rb: int) -> int:
    return 0x7C000014 | (rt << 21) | (ra << 16) | (rb << 11)


def ppc_mflr(rd: int) -> int:
    return 0x7C0802A6 | (rd << 21)


def ppc_mtlr(rs: int) -> int:
    return 0x7C0803A6 | (rs << 21)


def ppc_mtctr(rs: int) -> int:
    return 0x7C0903A6 | (rs << 21)


def bap0b_dispatch_call_marker(
    cave_va: int,
    return_va: int,
    tag: int,
    target_reg: int,
    stores: list[tuple[int, int]],
) -> bytes:
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, tag),
        ppc_stw(12, 11, 0x2F60),
    ]
    for reg, marker_offset in stores:
        words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    words.extend([
        ppc_mtctr(target_reg),
        ppc_branch(cave_va + 4 * (len(words) + 1), return_va),
    ])
    return ppc_words(*words)


def add_bap0b_generated_dispatch_markers(cave: bytes) -> bytes:
    cave_with_slack = bytearray(cave)
    if len(cave_with_slack) < 0x400:
        cave_with_slack.extend(b"\x00" * (0x400 - len(cave_with_slack)))

    marker_specs = [
        (0x000, 0x00418320, 0x0B60, 4, [(4, 0x198), (25, 0x19C)]),
        (0x030, 0x00418380, 0x0B61, 9, [(9, 0x1A0), (20, 0x1A4), (21, 0x1A8), (22, 0x1AC), (26, 0x1B0)]),
        (0x060, 0x004183B8, 0x0B62, 9, [(9, 0x1B4), (25, 0x1B8), (28, 0x1BC), (26, 0x1C0), (29, 0x1C4), (30, 0x1C8)]),
        (0x090, 0x00418450, 0x0B63, 6, [(6, 0x1CC), (3, 0x1D0), (4, 0x1D4), (5, 0x1D8), (26, 0x1DC)]),
        (0x0C0, 0x00418484, 0x0B64, 7, [(7, 0x1E0), (24, 0x1E4), (23, 0x1E8)]),
    ]
    for cave_offset, return_va, tag, target_reg, stores in marker_specs:
        cave_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + cave_offset
        chunk = bap0b_dispatch_call_marker(cave_va, return_va, tag, target_reg, stores)
        cave_with_slack[cave_offset : cave_offset + len(chunk)] = chunk

    parser_entry_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x100
    parser_entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B70),
        ppc_stw(12, 11, 0x2F60),
    ]
    for reg, marker_offset in zip(range(3, 11), range(0x1F0, 0x210, 4)):
        parser_entry_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    parser_entry_words.append(0xF821FF91)  # stdu r1,-0x70(r1)
    parser_entry_words.append(ppc_branch(parser_entry_va + 4 * len(parser_entry_words), 0x0041A010))
    parser_entry = ppc_words(*parser_entry_words)
    cave_with_slack[0x100 : 0x100 + len(parser_entry)] = parser_entry

    parser_return_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x150
    parser_return_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B72),
        ppc_stw(12, 11, 0x2F60),
    ]
    for reg, marker_offset in zip(range(3, 11), range(0x210, 0x230, 4)):
        parser_return_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    parser_return_words.append(0xE8010080)  # ld r0,0x80(r1)
    parser_return_words.append(ppc_branch(parser_return_va + 4 * len(parser_return_words), 0x0041A03C))
    parser_return = ppc_words(*parser_return_words)
    cave_with_slack[0x150 : 0x150 + len(parser_return)] = parser_return

    parser_lookup_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B80),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x230),
        ppc_stw(4, 11, 0x2F60 + 0x234),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x23C),
        ppc_lwzx(3, 4, 3),
        ppc_stw(3, 11, 0x2F60 + 0x238),
        0x4E800020,  # blr
    ]
    parser_lookup = ppc_words(*parser_lookup_words)
    cave_with_slack[0x190 : 0x190 + len(parser_lookup)] = parser_lookup

    scheduler_post_inner_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x1C0
    scheduler_post_inner_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BF3),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(29, 11, 0x2F60 + 0x3C8),
        ppc_stw(30, 11, 0x2F60 + 0x3CC),
        ppc_lwz(12, 30, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x3D0),
        ppc_lwz(12, 30, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x3D4),
        ppc_lwz(12, 30, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x3D8),
        ppc_lwz(12, 29, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x3DC),
        0x807E0008,  # original lwz r3,8(r30) at 0x001220e8
    ]
    scheduler_post_inner_words.append(
        ppc_branch(scheduler_post_inner_va + 4 * len(scheduler_post_inner_words), 0x001220EC)
    )
    scheduler_post_inner = ppc_words(*scheduler_post_inner_words)
    cave_with_slack[0x1C0 : 0x1C0 + len(scheduler_post_inner)] = scheduler_post_inner

    primary_drain_slot0_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x200
    primary_drain_slot0_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B90),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x240),
        ppc_stw(4, 11, 0x2F60 + 0x244),
        ppc_stw(5, 11, 0x2F60 + 0x248),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x264),
        ppc_lwz(12, 5, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x24C),
        ppc_lwz(12, 5, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x250),
        ppc_lwz(12, 5, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x254),
        ppc_lwz(12, 5, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x258),
        ppc_lwz(12, 5, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x25C),
        0x4E9E0421,  # original bctrl variant at 0x00418cf4
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x260),
        ppc_lis(12, 0x0041),
        ppc_ori(12, 12, 0x8CF8),
        ppc_mtlr(12),
    ]
    primary_drain_slot0_words.append(
        ppc_branch(primary_drain_slot0_va + 4 * len(primary_drain_slot0_words), 0x00418CF8)
    )
    primary_drain_slot0 = ppc_words(*primary_drain_slot0_words)
    cave_with_slack[0x200 : 0x200 + len(primary_drain_slot0)] = primary_drain_slot0

    primary_ret_epilogue_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x280
    primary_ret_epilogue_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BA0),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x268),
        ppc_stw(1, 11, 0x2F60 + 0x26C),
        ppc_lwz(12, 1, 0xB4),
        ppc_stw(12, 11, 0x2F60 + 0x270),
        ppc_stw(31, 11, 0x2F60 + 0x274),
        ppc_stw(28, 11, 0x2F60 + 0x278),
        ppc_stw(29, 11, 0x2F60 + 0x27C),
        ppc_addi(1, 1, 0xA0),
    ]
    primary_ret_epilogue_words.append(
        ppc_branch(primary_ret_epilogue_va + 4 * len(primary_ret_epilogue_words), 0x00418B5C)
    )
    primary_ret_epilogue = ppc_words(*primary_ret_epilogue_words)
    cave_with_slack[0x280 : 0x280 + len(primary_ret_epilogue)] = primary_ret_epilogue

    scheduler_completion_entry_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x2C0
    scheduler_completion_entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BF4),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(29, 11, 0x2F60 + 0x3F0),
        ppc_stw(30, 11, 0x2F60 + 0x3F4),
        ppc_lwz(12, 29, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x3F8),
        ppc_lwz(12, 29, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x3FC),
        ppc_lwz(12, 30, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x400),
        ppc_lwz(12, 30, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x404),
        0x809D0010,  # original lwz r4,0x10(r29) at 0x0012210c
    ]
    scheduler_completion_entry_words.append(
        ppc_branch(scheduler_completion_entry_va + 4 * len(scheduler_completion_entry_words), 0x00122110)
    )
    scheduler_completion_entry = ppc_words(*scheduler_completion_entry_words)
    cave_with_slack[0x2C0 : 0x2C0 + len(scheduler_completion_entry)] = scheduler_completion_entry

    caller_after_retire_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x300
    caller_after_retire_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BB0),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x280),
        ppc_stw(1, 11, 0x2F60 + 0x284),
        ppc_stw(26, 11, 0x2F60 + 0x288),
        ppc_stw(27, 11, 0x2F60 + 0x28C),
        ppc_stw(28, 11, 0x2F60 + 0x290),
        ppc_stw(31, 11, 0x2F60 + 0x294),
        ppc_lwz(12, 1, 0x70),
        ppc_stw(12, 11, 0x2F60 + 0x298),
        ppc_lwz(10, 26, 0x122C),
        ppc_stw(10, 11, 0x2F60 + 0x29C),
        ppc_lwz(12, 10, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x2A0),
        ppc_lwz(12, 10, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x2A4),
        ppc_lwz(12, 10, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x2A8),
        0x2C030000,  # original cmpwi r3,0 at 0x007c4950
    ]
    caller_after_retire_words.append(
        ppc_branch(caller_after_retire_va + 4 * len(caller_after_retire_words), 0x007C4954)
    )
    caller_after_retire = ppc_words(*caller_after_retire_words)
    cave_with_slack[0x300 : 0x300 + len(caller_after_retire)] = caller_after_retire

    caller_cleanup_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x360
    caller_cleanup_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BB1),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(31, 11, 0x2F60 + 0x2AC),
        ppc_lwz(12, 1, 0x70),
        ppc_stw(12, 11, 0x2F60 + 0x2B0),
        ppc_lwz(10, 26, 0x122C),
        ppc_stw(10, 11, 0x2F60 + 0x2B4),
        ppc_lwz(12, 10, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x2B8),
        ppc_lwz(12, 10, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x2BC),
        ppc_lwz(12, 10, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x2C0),
        0x82FA122C,  # original lwz r23,0x122c(r26) at 0x007c4aa0
    ]
    caller_cleanup_words.append(
        ppc_branch(caller_cleanup_va + 4 * len(caller_cleanup_words), 0x007C4AA4)
    )
    caller_cleanup = ppc_words(*caller_cleanup_words)
    cave_with_slack[0x360 : 0x360 + len(caller_cleanup)] = caller_cleanup

    caller_epilogue_va = BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x3B0
    caller_epilogue_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BB2),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x2C4),
        ppc_stw(4, 11, 0x2F60 + 0x2C8),
        ppc_stw(1, 11, 0x2F60 + 0x2CC),
        ppc_lwz(12, 1, 0xD4),
        ppc_stw(12, 11, 0x2F60 + 0x2D0),
        ppc_stw(31, 11, 0x2F60 + 0x2D4),
        ppc_addi(1, 1, 0xC0),
    ]
    caller_epilogue_words.append(
        ppc_branch(caller_epilogue_va + 4 * len(caller_epilogue_words), 0x007C4B98)
    )
    caller_epilogue = ppc_words(*caller_epilogue_words)
    cave_with_slack[0x3B0 : 0x3B0 + len(caller_epilogue)] = caller_epilogue
    return bytes(cave_with_slack)


def add_bap0b_dispatch_only_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP0B_DISPATCH_ONLY_CAVE_SIZE)

    marker_specs = [
        (0x000, 0x00418320, 0x0B60, 4, [(4, 0x198), (25, 0x19C)]),
        (0x030, 0x00418380, 0x0B61, 9, [(9, 0x1A0), (20, 0x1A4), (21, 0x1A8), (22, 0x1AC), (26, 0x1B0)]),
        (0x060, 0x004183B8, 0x0B62, 9, [(9, 0x1B4), (25, 0x1B8), (28, 0x1BC), (26, 0x1C0), (29, 0x1C4), (30, 0x1C8)]),
        (0x090, 0x00418450, 0x0B63, 6, [(6, 0x1CC), (3, 0x1D0), (4, 0x1D4), (5, 0x1D8), (26, 0x1DC)]),
        (0x0C0, 0x00418484, 0x0B64, 7, [(7, 0x1E0), (24, 0x1E4), (23, 0x1E8)]),
    ]
    for cave_offset, return_va, tag, target_reg, stores in marker_specs:
        cave_va = BAP0B_DISPATCH_ONLY_CAVE_VA + cave_offset
        chunk = bap0b_dispatch_call_marker(cave_va, return_va, tag, target_reg, stores)
        cave[cave_offset : cave_offset + len(chunk)] = chunk

    parser_entry_va = BAP0B_DISPATCH_ONLY_CAVE_VA + 0x100
    parser_entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B70),
        ppc_stw(12, 11, 0x2F60),
    ]
    for reg, marker_offset in zip(range(3, 11), range(0x1F0, 0x210, 4)):
        parser_entry_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    parser_entry_words.append(0xF821FF91)  # stdu r1,-0x70(r1)
    parser_entry_words.append(ppc_branch(parser_entry_va + 4 * len(parser_entry_words), 0x0041A010))
    parser_entry = ppc_words(*parser_entry_words)
    cave[0x100 : 0x100 + len(parser_entry)] = parser_entry

    parser_return_va = BAP0B_DISPATCH_ONLY_CAVE_VA + 0x150
    parser_return_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B72),
        ppc_stw(12, 11, 0x2F60),
    ]
    for reg, marker_offset in zip(range(3, 11), range(0x210, 0x230, 4)):
        parser_return_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    parser_return_words.append(0xE8010080)  # ld r0,0x80(r1)
    parser_return_words.append(ppc_branch(parser_return_va + 4 * len(parser_return_words), 0x0041A03C))
    parser_return = ppc_words(*parser_return_words)
    cave[0x150 : 0x150 + len(parser_return)] = parser_return

    entry_va = BAP0B_DISPATCH_ONLY_CAVE_VA + 0x300
    entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0D10),
        ppc_stw(12, 11, 0x2F60),
    ]
    for reg, marker_offset in zip(range(3, 11), range(0x600, 0x620, 4)):
        entry_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    entry_words.extend([
        ppc_stw(1, 11, 0x2F60 + 0x620),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x624),
        0xF821FF21,  # stdu r1,-0xe0(r1)
    ])
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x004182D4))
    cave[0x300 : 0x300 + len(ppc_words(*entry_words))] = ppc_words(*entry_words)

    return bytes(cave)


def bap0b_dispatch_only_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP 0x0b generated dispatch entry marker",
            va=0x004182D0,
            old=bytes.fromhex("f821ff21"),
            new=ppc_words(ppc_branch(0x004182D0, BAP0B_DISPATCH_ONLY_CAVE_VA + 0x300)),
            summary="diagnostic: record entry into generated BAP completion dispatcher 0x004182c8",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 0 marker",
            va=0x0041831C,
            old=bytes.fromhex("7c8903a6"),
            new=ppc_words(ppc_branch(0x0041831C, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x000)),
            summary="diagnostic: record the first generated-completion virtual call target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 1 marker",
            va=0x0041837C,
            old=bytes.fromhex("7d2903a6"),
            new=ppc_words(ppc_branch(0x0041837C, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x030)),
            summary="diagnostic: record the generated-completion schema decode call target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 2 marker",
            va=0x004183B4,
            old=bytes.fromhex("7d2903a6"),
            new=ppc_words(ppc_branch(0x004183B4, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x060)),
            summary="diagnostic: record the generated-completion handler call target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 3 marker",
            va=0x0041844C,
            old=bytes.fromhex("7cc903a6"),
            new=ppc_words(ppc_branch(0x0041844C, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x090)),
            summary="diagnostic: record the generated dispatch selected callback target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch fallback call marker",
            va=0x00418480,
            old=bytes.fromhex("7ce903a6"),
            new=ppc_words(ppc_branch(0x00418480, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x0C0)),
            summary="diagnostic: record the generated-completion fallback callback target",
        ),
        Patch(
            name="BAP 0x0b parser wrapper entry marker",
            va=0x0041A00C,
            old=bytes.fromhex("f821ff91"),
            new=ppc_words(ppc_branch(0x0041A00C, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x100)),
            summary="diagnostic: record BAP 0x0b parser wrapper entry arguments",
        ),
        Patch(
            name="BAP 0x0b parser wrapper return marker",
            va=0x0041A038,
            old=bytes.fromhex("e8010080"),
            new=ppc_words(ppc_branch(0x0041A038, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x150)),
            summary="diagnostic: record BAP 0x0b parser wrapper return value and volatile registers",
        ),
        Patch(
            name="BAP 0x0b generated dispatch marker cave",
            va=BAP0B_DISPATCH_ONLY_CAVE_VA,
            old=b"\x00" * BAP0B_DISPATCH_ONLY_CAVE_SIZE,
            new=add_bap0b_dispatch_only_markers(),
            summary="diagnostic: narrow generated-completion dispatch markers",
        ),
    ]


def add_bap_secondary_router_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_SECONDARY_ROUTER_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        chunk = ppc_words(*words)
        cave[offset : offset + len(chunk)] = chunk

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    entry_va = BAP_SECONDARY_ROUTER_CAVE_VA
    entry_words = prefix(0x0D30)
    entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x628),
        ppc_stw(1, 11, 0x2F60 + 0x62C),
        0x607F0000,  # ori r31,r3,0 at 0x00419ddc
    ])
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x00419DE0))
    write_chunk(0x000, entry_words)

    gate1_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x040
    gate1_words = prefix(0x0D31)
    gate1_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x630),
        0x2C030000,  # cmpwi r3,0 at 0x00419de4
    ])
    gate1_words.append(ppc_branch(gate1_va + 4 * len(gate1_words), 0x00419DE8))
    write_chunk(0x040, gate1_words)

    gate2_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x080
    gate2_words = prefix(0x0D32)
    gate2_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x634),
        0x2C030000,  # cmpwi r3,0 at 0x00419df0
    ])
    gate2_words.append(ppc_branch(gate2_va + 4 * len(gate2_words), 0x00419DF4))
    write_chunk(0x080, gate2_words)

    generated_route_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x0C0
    generated_route_words = prefix(0x0D33)
    generated_route_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0x638),
    ])
    generated_route_words.append(
        ppc_branch_link(generated_route_va + 4 * len(generated_route_words), 0x00418530)
    )
    generated_route_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x63C),
    ])
    generated_route_words.extend(ppc_load_imm32(12, 0x00419E00))
    generated_route_words.extend([
        ppc_mtlr(12),
    ])
    generated_route_words.append(
        ppc_branch(generated_route_va + 4 * len(generated_route_words), 0x00419E00)
    )
    write_chunk(0x0C0, generated_route_words)

    fallback_route_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x120
    fallback_route_words = prefix(0x0D34)
    fallback_route_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x640),
        ppc_stw(4, 11, 0x2F60 + 0x644),
    ])
    fallback_route_words.append(
        ppc_branch_link(fallback_route_va + 4 * len(fallback_route_words), 0x0041849C)
    )
    fallback_route_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x648),
    ])
    fallback_route_words.extend(ppc_load_imm32(12, 0x00419E24))
    fallback_route_words.extend([
        ppc_mtlr(12),
    ])
    fallback_route_words.append(
        ppc_branch(fallback_route_va + 4 * len(fallback_route_words), 0x00419E24)
    )
    write_chunk(0x120, fallback_route_words)

    secondary_entry_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x180
    secondary_entry_words = prefix(0x0D40)
    secondary_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x64C),
        ppc_lwz(12, 3, 0x008C),
        ppc_stw(12, 11, 0x2F60 + 0x650),
        ppc_lwz(12, 3, 0x0120),
        ppc_stw(12, 11, 0x2F60 + 0x654),
        ppc_lwz(12, 3, 0x21B8),
        ppc_stw(12, 11, 0x2F60 + 0x658),
        0x607B0000,  # ori r27,r3,0 at 0x004192d8
    ])
    secondary_entry_words.append(
        ppc_branch(secondary_entry_va + 4 * len(secondary_entry_words), 0x004192DC)
    )
    write_chunk(0x180, secondary_entry_words)

    secondary_count_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x1E0
    secondary_count_words = prefix(0x0D41)
    secondary_count_words.extend([
        ppc_stw(27, 11, 0x2F60 + 0x65C),
        ppc_lwz(12, 27, 0x0120),
        ppc_stw(12, 11, 0x2F60 + 0x660),
        ppc_lwz(12, 27, 0x21B4),
        ppc_stw(12, 11, 0x2F60 + 0x664),
        0x807B21B8,  # lwz r3,0x21b8(r27) at 0x00419510
        ppc_stw(3, 11, 0x2F60 + 0x668),
    ])
    secondary_count_words.append(
        ppc_branch(secondary_count_va + 4 * len(secondary_count_words), 0x00419514)
    )
    write_chunk(0x1E0, secondary_count_words)

    secondary_row_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x240
    secondary_row_words = prefix(0x0D42)
    secondary_row_words.extend([
        ppc_stw(29, 11, 0x2F60 + 0x66C),
        ppc_lwz(12, 29, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x670),
        ppc_lwz(12, 29, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x674),
        ppc_lwz(12, 29, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x678),
        ppc_lwz(12, 29, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x67C),
        ppc_lwz(12, 29, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x680),
        ppc_lwz(12, 29, 0x18),
        ppc_stw(12, 11, 0x2F60 + 0x858),
        ppc_lwz(12, 29, 0x1C),
        ppc_stw(12, 11, 0x2F60 + 0x85C),
        ppc_lwz(12, 29, 0x20),
        ppc_stw(12, 11, 0x2F60 + 0x860),
        ppc_lwz(12, 29, 0x24),
        ppc_stw(12, 11, 0x2F60 + 0x864),
        ppc_lwz(12, 29, 0x28),
        ppc_stw(12, 11, 0x2F60 + 0x868),
        ppc_lwz(12, 29, 0x2C),
        ppc_stw(12, 11, 0x2F60 + 0x86C),
        0x807D0004,  # lwz r3,4(r29) at 0x00419544
    ])
    secondary_row_words.append(
        ppc_branch(secondary_row_va + 4 * len(secondary_row_words), 0x00419548)
    )
    write_chunk(0x240, secondary_row_words)

    secondary_lookup_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x2C0
    secondary_lookup_words = prefix(0x0D43)
    secondary_lookup_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x684),
        ppc_stw(29, 11, 0x2F60 + 0x688),
        0x60770000,  # ori r23,r3,0 at 0x00419550
    ])
    secondary_lookup_words.append(
        ppc_branch(secondary_lookup_va + 4 * len(secondary_lookup_words), 0x00419554)
    )
    write_chunk(0x2C0, secondary_lookup_words)

    callback_target_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x300
    callback_target_words = prefix(0x0D44)
    for reg, marker_offset in ((8, 0x68C), (3, 0x690), (4, 0x694), (5, 0x698), (6, 0x69C), (7, 0x6A0), (9, 0x6A4)):
        callback_target_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    callback_target_words.extend([
        0x7D0903A6,  # mtctr r8 at 0x00419590
    ])
    callback_target_words.append(
        ppc_branch(callback_target_va + 4 * len(callback_target_words), 0x00419594)
    )
    write_chunk(0x300, callback_target_words)

    callback_return_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x370
    callback_return_words = prefix(0x0D45)
    callback_return_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x6A8),
        0x2C030000,  # cmpwi r3,0 at 0x00419598
    ])
    callback_return_words.append(
        ppc_branch(callback_return_va + 4 * len(callback_return_words), 0x0041959C)
    )
    write_chunk(0x370, callback_return_words)

    primary_callback_target_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x390
    primary_callback_target_words = prefix(0x0D50)
    for reg, marker_offset in (
        (29, 0x6CC),
        (8, 0x6D0),
        (23, 0x6D4),
        (4, 0x6D8),
        (5, 0x6DC),
        (6, 0x6E0),
        (7, 0x6E4),
    ):
        primary_callback_target_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    for row_offset, marker_offset in (
        (0x00, 0x6E8),
        (0x04, 0x6EC),
        (0x08, 0x6F0),
        (0x10, 0x6F4),
        (0x14, 0x6F8),
    ):
        primary_callback_target_words.extend([
            ppc_lwz(12, 29, row_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    primary_callback_target_words.extend([
        0x7D0903A6,  # mtctr r8 at 0x00419368
    ])
    primary_callback_target_words.append(
        ppc_branch(primary_callback_target_va + 4 * len(primary_callback_target_words), 0x0041936C)
    )
    write_chunk(0x390, primary_callback_target_words)

    primary_callback_return_va = BAP_SECONDARY_ROUTER_CAVE_VA + 0x3E8
    primary_callback_return_words = prefix(0x0D51)
    primary_callback_return_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x6FC),
        0x2C030000,  # cmpwi r3,0 at 0x00419370
    ])
    primary_callback_return_words.append(
        ppc_branch(primary_callback_return_va + 4 * len(primary_callback_return_words), 0x00419374)
    )
    write_chunk(0x3E8, primary_callback_return_words)

    return bytes(cave)


def bap_secondary_router_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP simulation event router entry marker",
            va=0x00419DDC,
            old=bytes.fromhex("607f0000"),
            new=ppc_words(ppc_branch(0x00419DDC, BAP_SECONDARY_ROUTER_CAVE_VA)),
            summary="diagnostic: record entry into the generated-event router 0x00419dcc",
        ),
        Patch(
            name="BAP simulation event router first gate marker",
            va=0x00419DE4,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00419DE4, BAP_SECONDARY_ROUTER_CAVE_VA + 0x40)),
            summary="diagnostic: record first 0x00419dcc route-gate result",
        ),
        Patch(
            name="BAP simulation event router second gate marker",
            va=0x00419DF0,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00419DF0, BAP_SECONDARY_ROUTER_CAVE_VA + 0x80)),
            summary="diagnostic: record second 0x00419dcc route-gate result",
        ),
        Patch(
            name="BAP simulation event generated-completion route marker",
            va=0x00419DFC,
            old=bytes.fromhex("4bffe735"),
            new=ppc_words(ppc_branch(0x00419DFC, BAP_SECONDARY_ROUTER_CAVE_VA + 0x0C0)),
            summary="diagnostic: record when 0x00419dcc routes to 0x00418530",
        ),
        Patch(
            name="BAP simulation event fallback route marker",
            va=0x00419E20,
            old=bytes.fromhex("4bffe67d"),
            new=ppc_words(ppc_branch(0x00419E20, BAP_SECONDARY_ROUTER_CAVE_VA + 0x120)),
            summary="diagnostic: record when 0x00419dcc routes to 0x0041849c",
        ),
        Patch(
            name="BAP secondary queue processor entry marker",
            va=0x004192D8,
            old=bytes.fromhex("607b0000"),
            new=ppc_words(ppc_branch(0x004192D8, BAP_SECONDARY_ROUTER_CAVE_VA + 0x180)),
            summary="diagnostic: record manager state at 0x004192c8 entry after its prologue",
        ),
        Patch(
            name="BAP secondary queue count marker",
            va=0x00419510,
            old=bytes.fromhex("807b21b8"),
            new=ppc_words(ppc_branch(0x00419510, BAP_SECONDARY_ROUTER_CAVE_VA + 0x1E0)),
            summary="diagnostic: record secondary queue count before processing",
        ),
        Patch(
            name="BAP secondary row marker",
            va=0x00419544,
            old=bytes.fromhex("807d0004"),
            new=ppc_words(ppc_branch(0x00419544, BAP_SECONDARY_ROUTER_CAVE_VA + 0x240)),
            summary="diagnostic: record secondary queue row words before handler lookup",
        ),
        Patch(
            name="BAP secondary class lookup marker",
            va=0x00419550,
            old=bytes.fromhex("60770000"),
            new=ppc_words(ppc_branch(0x00419550, BAP_SECONDARY_ROUTER_CAVE_VA + 0x2C0)),
            summary="diagnostic: record handler lookup result for secondary row",
        ),
        Patch(
            name="BAP secondary callback target marker",
            va=0x00419590,
            old=bytes.fromhex("7d0903a6"),
            new=ppc_words(ppc_branch(0x00419590, BAP_SECONDARY_ROUTER_CAVE_VA + 0x300)),
            summary="diagnostic: record secondary callback target before bdnzctrl",
        ),
        Patch(
            name="BAP secondary callback return marker",
            va=0x00419598,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00419598, BAP_SECONDARY_ROUTER_CAVE_VA + 0x370)),
            summary="diagnostic: record secondary callback return value",
        ),
        Patch(
            name="BAP primary queue callback target marker",
            va=0x00419368,
            old=bytes.fromhex("7d0903a6"),
            new=ppc_words(ppc_branch(0x00419368, BAP_SECONDARY_ROUTER_CAVE_VA + 0x390)),
            summary="diagnostic: record primary queue row, callback target, and callback arguments",
        ),
        Patch(
            name="BAP primary queue callback return marker",
            va=0x00419370,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00419370, BAP_SECONDARY_ROUTER_CAVE_VA + 0x3E8)),
            summary="diagnostic: record primary queue callback return value",
        ),
        Patch(
            name="BAP secondary router marker cave",
            va=BAP_SECONDARY_ROUTER_CAVE_VA,
            old=b"\x00" * BAP_SECONDARY_ROUTER_CAVE_SIZE,
            new=add_bap_secondary_router_markers(),
            summary="diagnostic: narrow generated-event router and secondary queue markers",
        ),
    ]


def add_bap_sim_event_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_SIM_EVENT_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP simulation-event marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    serialize_entry_va = BAP_SIM_EVENT_CAVE_VA
    serialize_entry_words = prefix(0x0D60)
    serialize_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x930),
    ])
    for source_offset, marker_offset in (
        (0x00, 0x934),
        (0x04, 0x938),
        (0x08, 0x93C),
        (0x0C, 0x940),
        (0x10, 0x944),
        (0x14, 0x948),
    ):
        serialize_entry_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    serialize_entry_words.extend([
        ppc_mflr(0),  # original mflr r0 at 0x008248cc
        ppc_branch(serialize_entry_va + 4 * (len(serialize_entry_words) + 1), 0x008248D0),
    ])
    write_chunk(0x000, serialize_entry_words)

    serialize_insert_return_va = BAP_SIM_EVENT_CAVE_VA + 0x80
    serialize_insert_return_words = prefix(0x0D61)
    serialize_insert_return_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x94C),
        ppc_lwz(12, 1, 0x118),
        ppc_stw(12, 11, 0x2F60 + 0x950),
        ppc_li(12, 0x0D61),
        ppc_stw(12, 11, 0x2F60 + 0xAB4),
        ppc_lwz(4, 1, 0x118),  # original lwz r4,0x118(r1) at 0x00824b84
        ppc_stw(4, 11, 0x2F60 + 0xAB8),
        ppc_lwz(12, 1, 0x118),
        ppc_stw(12, 11, 0x2F60 + 0xABC),
        ppc_cmpwi(4, 0),  # original cmpwi r4,0 at 0x00824b88
        ppc_branch(
            serialize_insert_return_va + 4 * (len(serialize_insert_return_words) + 1),
            0x00824B8C,
        ),
    ])
    write_chunk(0x080, serialize_insert_return_words)

    replay_entry_va = BAP_SIM_EVENT_CAVE_VA + 0x100
    replay_entry_words = prefix(0x0D62)
    replay_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x954),
    ])
    for source_offset, marker_offset in (
        (0x00, 0x958),
        (0x04, 0x95C),
        (0x08, 0x960),
        (0x0C, 0x964),
        (0x10, 0x968),
        (0x14, 0x96C),
    ):
        replay_entry_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    replay_entry_words.extend([
        ppc_mflr(0),  # original mflr r0 at 0x00824be0
        ppc_branch(replay_entry_va + 4 * (len(replay_entry_words) + 1), 0x00824BE4),
    ])
    write_chunk(0x100, replay_entry_words)

    replay_dispatch_va = BAP_SIM_EVENT_CAVE_VA + 0x180
    replay_dispatch_words = prefix(0x0D63)
    replay_dispatch_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x970),
    ])
    for source_offset, marker_offset in (
        (0x00, 0x974),
        (0x04, 0x978),
        (0x08, 0x97C),
        (0x0C, 0x980),
        (0x10, 0x984),
        (0x14, 0x988),
        (0xEC, 0x98C),
    ):
        replay_dispatch_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    replay_dispatch_words.append(
        ppc_branch_link(replay_dispatch_va + 4 * len(replay_dispatch_words), 0x00419DCC)
    )
    replay_dispatch_words.append(
        ppc_branch(replay_dispatch_va + 4 * len(replay_dispatch_words), 0x00824D00)
    )
    write_chunk(0x180, replay_dispatch_words)

    type11_submit_va = BAP_SIM_EVENT_CAVE_VA + 0x1D0
    type11_submit_words = prefix(0x0D64)
    type11_submit_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xA40),
        ppc_lbz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xA44),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xA48),
        (0x04, 0xA4C),
        (0x08, 0xA50),
        (0x0C, 0xA54),
        (0x10, 0xA58),
        (0x14, 0xA5C),
    ):
        type11_submit_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    type11_submit_words.append(
        ppc_branch_link(type11_submit_va + 4 * len(type11_submit_words), 0x001E3510)
    )
    type11_submit_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xA60),
    ])
    type11_submit_words.append(
        ppc_branch(type11_submit_va + 4 * len(type11_submit_words), 0x00824BCC)
    )
    write_chunk(0x1D0, type11_submit_words)

    return bytes(cave)


def add_bap_sim_event_copy_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_SIM_EVENT_COPY_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP simulation-event copy marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    copy_start_va = BAP_SIM_EVENT_COPY_CAVE_VA
    copy_start_words = prefix(0x0D65)
    copy_start_words.extend([
        ppc_stw(4, 11, 0x2F60 + 0xA64),
        ppc_stw(30, 11, 0x2F60 + 0xA68),
        ppc_stw(1, 11, 0x2F60 + 0xA6C),
        ppc_lwz(12, 4, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0xA70),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xA74),
        (0x04, 0xA78),
        (0x08, 0xA7C),
        (0x0C, 0xA80),
        (0x10, 0xA84),
        (0x14, 0xA88),
    ):
        copy_start_words.extend([
            ppc_lwz(12, 4, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    copy_start_words.extend([
        ppc_ori(3, 4, 0),  # original ori r3,r4,0 at 0x00824bb0
        ppc_branch(copy_start_va + 4 * (len(copy_start_words) + 1), 0x00824BB4),
    ])
    write_chunk(0x000, copy_start_words)

    copy_return_va = BAP_SIM_EVENT_COPY_CAVE_VA + 0x80
    copy_return_words = prefix(0x0D66)
    copy_return_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xA8C),
        ppc_stw(4, 11, 0x2F60 + 0xA90),
        ppc_stw(5, 11, 0x2F60 + 0xA94),
        ppc_lwz(12, 1, 0x118),
        ppc_stw(12, 11, 0x2F60 + 0xA98),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xA9C),
        (0x04, 0xAA0),
        (0x08, 0xAA4),
        (0x0C, 0xAA8),
        (0x10, 0xAAC),
        (0x14, 0xAB0),
    ):
        copy_return_words.extend([
            ppc_lwz(12, 12, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
            ppc_lwz(12, 1, 0x118),
        ])
    copy_return_words.extend([
        ppc_lwz(3, 1, 0x118),  # original lwz r3,0x118(r1) at 0x00824bc4
        ppc_branch(copy_return_va + 4 * (len(copy_return_words) + 1), 0x00824BC8),
    ])
    write_chunk(0x080, copy_return_words)

    return bytes(cave)


def bap_sim_event_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP simulation event serialize entry marker",
            va=0x008248CC,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x008248CC, BAP_SIM_EVENT_CAVE_VA)),
            summary="diagnostic: record type-0x11 simulation-event serialize/insert entry",
        ),
        Patch(
            name="BAP simulation event insert return marker",
            va=0x00824B84,
            old=bytes.fromhex("80810118"),
            new=ppc_words(ppc_branch(0x00824B84, BAP_SIM_EVENT_CAVE_VA + 0x80)),
            summary="diagnostic: record type-0x11 simulation-event insert result",
        ),
        Patch(
            name="BAP simulation event type-0x11 copy start marker",
            va=0x00824BB0,
            old=ppc_words(ppc_ori(3, 4, 0)),
            new=ppc_words(ppc_branch(0x00824BB0, BAP_SIM_EVENT_COPY_CAVE_VA)),
            summary="diagnostic: record type-0x11 event handle, destination, and serialized length before copy",
        ),
        Patch(
            name="BAP simulation event type-0x11 copy return marker",
            va=0x00824BC4,
            old=ppc_words(ppc_lwz(3, 1, 0x118)),
            new=ppc_words(ppc_branch(0x00824BC4, BAP_SIM_EVENT_COPY_CAVE_VA + 0x80)),
            summary="diagnostic: record type-0x11 event handle after serialized bytes are copied",
        ),
        Patch(
            name="BAP simulation event replay decoder entry marker",
            va=0x00824BE0,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x00824BE0, BAP_SIM_EVENT_CAVE_VA + 0x100)),
            summary="diagnostic: record type-0x11 simulation-event replay decoder entry",
        ),
        Patch(
            name="BAP simulation event replay dispatch marker",
            va=0x00824CFC,
            old=bytes.fromhex("4bbf50d1"),
            new=ppc_words(ppc_branch(0x00824CFC, BAP_SIM_EVENT_CAVE_VA + 0x180)),
            summary="diagnostic: record decoded type-0x11 event before 0x00419dcc replay",
        ),
        Patch(
            name="BAP simulation event type-0x11 submit marker",
            va=0x00824BC8,
            old=ppc_words(ppc_branch_link(0x00824BC8, 0x001E3510)),
            new=ppc_words(ppc_branch(0x00824BC8, BAP_SIM_EVENT_CAVE_VA + 0x1D0)),
            summary="diagnostic: record type-0x11 event handle at its submit callsite",
        ),
        Patch(
            name="BAP simulation event marker cave",
            va=BAP_SIM_EVENT_CAVE_VA,
            old=b"\x00" * BAP_SIM_EVENT_CAVE_SIZE,
            new=add_bap_sim_event_markers(),
            summary="diagnostic: type-0x11 simulation-event boundary markers",
        ),
        Patch(
            name="BAP simulation event type-0x11 copy marker cave",
            va=BAP_SIM_EVENT_COPY_CAVE_VA,
            old=b"\x00" * BAP_SIM_EVENT_COPY_CAVE_SIZE,
            new=add_bap_sim_event_copy_markers(),
            summary="diagnostic: type-0x11 simulation-event serialized-copy markers",
        ),
    ]


def add_bap_route_state_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_STATE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-state marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    mode_va = BAP_ROUTE_STATE_CAVE_VA
    mode_words = prefix(0x0D90)
    mode_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xAC0),
        ppc_stw(30, 11, 0x2F60 + 0xAC4),
        ppc_stw(3, 11, 0x2F60 + 0xAC8),
        ppc_ld(12, 1, 0xA0),
        ppc_stw(12, 11, 0x2F60 + 0xACC),
        ppc_lwz(4, 31, 0x04),  # original lwz r4,4(r31) at 0x008187b8
        ppc_stw(4, 11, 0x2F60 + 0xAD0),
        ppc_lwz(12, 31, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xAD4),
        ppc_lwz(12, 31, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0xAD8),
    ])
    mode_words.append(ppc_branch(mode_va + 4 * len(mode_words), 0x008187BC))
    write_chunk(0x000, mode_words)

    setter_va = BAP_ROUTE_STATE_CAVE_VA + 0x80
    setter_words = prefix(0x0D91)
    setter_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xADC),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xAE0),
        ppc_lis(12, 0x0198),
        ppc_lwz(12, 12, -0x121C),
        ppc_stw(12, 11, 0x2F60 + 0xAE4),
        ppc_li(10, 0),
        ppc_stw(10, 11, 0x2F60 + 0xAE8),
        ppc_cmpwi(12, 0),
    ])
    setter_skip_load_index = len(setter_words)
    setter_words.append(0)
    setter_words.extend([
        ppc_lwz(10, 12, 0x00),
        ppc_stw(10, 11, 0x2F60 + 0xAE8),
    ])
    setter_after_load = setter_va + 4 * len(setter_words)
    setter_words[setter_skip_load_index] = ppc_beq(
        setter_va + 4 * setter_skip_load_index,
        setter_after_load,
    )
    setter_words.extend([
        ppc_ori(4, 3, 0),  # original ori r4,r3,0 at 0x0066c31c
        ppc_branch(setter_va + 4 * (len(setter_words) + 1), 0x0066C320),
    ])
    write_chunk(0x080, setter_words)

    gate_va = BAP_ROUTE_STATE_CAVE_VA + 0x100
    gate_words = prefix(0x0D92)
    gate_words.extend([
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xAEC),
        ppc_li(10, 0),
        ppc_stw(10, 11, 0x2F60 + 0xAF4),
        ppc_stw(10, 11, 0x2F60 + 0xAF8),
        ppc_stw(10, 11, 0x2F60 + 0xAFC),
        ppc_stw(10, 11, 0x2F60 + 0xB04),
        ppc_stw(10, 11, 0x2F60 + 0xB08),
        ppc_lis(4, 0x0198),
        ppc_lwz(12, 4, -0x1220),
        ppc_stw(12, 11, 0x2F60 + 0xAF0),
        ppc_cmpwi(12, 0),
    ])
    gate_skip_state_index = len(gate_words)
    gate_words.append(0)
    gate_words.extend([
        ppc_lbz(5, 12, 0x00),
        ppc_stw(5, 11, 0x2F60 + 0xAF4),
        ppc_lbz(5, 12, 0x01),
        ppc_stw(5, 11, 0x2F60 + 0xAF8),
        ppc_lbz(5, 12, 0x2740),
        ppc_stw(5, 11, 0x2F60 + 0xAFC),
    ])
    gate_after_state = gate_va + 4 * len(gate_words)
    gate_words[gate_skip_state_index] = ppc_beq(
        gate_va + 4 * gate_skip_state_index,
        gate_after_state,
    )
    gate_words.extend([
        ppc_lis(4, 0x0198),
        ppc_lwz(5, 4, -0x121C),
        ppc_stw(5, 11, 0x2F60 + 0xB00),
        ppc_cmpwi(5, 0),
    ])
    gate_skip_route_index = len(gate_words)
    gate_words.append(0)
    gate_words.extend([
        ppc_lwz(12, 5, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xB04),
        ppc_lbz(12, 5, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0xB08),
    ])
    gate_after_route = gate_va + 4 * len(gate_words)
    gate_words[gate_skip_route_index] = ppc_beq(
        gate_va + 4 * gate_skip_route_index,
        gate_after_route,
    )
    gate_words.extend([
        ppc_lis(4, 0x0198),  # original lis r4,0x198 at 0x0066c2d4
        ppc_branch(gate_va + 4 * (len(gate_words) + 1), 0x0066C2D8),
    ])
    write_chunk(0x100, gate_words)

    init_va = BAP_ROUTE_STATE_CAVE_VA + 0x190
    init_words = prefix(0x0D93)
    init_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xB50),
        ppc_stw(26, 11, 0x2F60 + 0xB54),
        ppc_stw(25, 11, 0x2F60 + 0xB58),
        ppc_stw(30, 11, 0x2F60 + 0xB5C),
        ppc_stw(29, 11, 0x2F60 + 0xB60),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xB64),
        ppc_lwz(12, 31, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xB68),
        ppc_lwz(12, 31, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0xB6C),
        ppc_stw(25, 31, 0x00),  # original stw r25,0(r31) at 0x0082a6d4
        ppc_branch(init_va + 4 * (len(init_words) + 1), 0x0082A6D8),
    ])
    write_chunk(0x190, init_words)

    activate_va = BAP_ROUTE_STATE_CAVE_VA + 0x1D0
    activate_words = prefix(0x0D94)
    activate_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xB70),
        ppc_stw(4, 11, 0x2F60 + 0xB74),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xB78),
        ppc_lbz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xB7C),
        ppc_lbz(12, 3, 0x01),
        ppc_stw(12, 11, 0x2F60 + 0xB80),
        ppc_lbz(12, 3, 0x2740),
        ppc_stw(12, 11, 0x2F60 + 0xB84),
        ppc_stb(4, 3, 0x2740),  # original stb r4,0x2740(r3) at 0x0066c254
        ppc_branch(activate_va + 4 * (len(activate_words) + 1), 0x0066C258),
    ])
    write_chunk(0x1D0, activate_words)

    slot_va = BAP_ROUTE_STATE_CAVE_VA + 0x210
    slot_words = prefix(0x0D96)
    slot_words.extend([
        ppc_stw(4, 11, 0x2F60 + 0xB98),
        ppc_lis(12, 0x018E),
        ppc_lwz(12, 12, 0x678C),
        ppc_stw(12, 11, 0x2F60 + 0xB9C),
        ppc_ori(3, 4, 0),  # original ori r3,r4,0 at 0x002d488c
        ppc_branch(slot_va + 4 * (len(slot_words) + 1), 0x002D4890),
    ])
    write_chunk(0x210, slot_words)

    return bytes(cave)


def add_bap_route_lifecycle_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_LIFECYCLE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route lifecycle marker cave space")
        cave[offset : offset + len(marker)] = marker

    phase_entry_va = BAP_ROUTE_LIFECYCLE_CAVE_VA
    phase_entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0D95),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0xB88),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xB8C),
        ppc_lis(12, 0x0198),
        ppc_lwz(12, 12, 0x2C80),
        ppc_stw(12, 11, 0x2F60 + 0xB90),
        ppc_li(10, 0),
        ppc_stw(10, 11, 0x2F60 + 0xB94),
        ppc_cmpwi(12, 0),
    ]
    phase_skip_word_index = len(phase_entry_words)
    phase_entry_words.append(0)
    phase_entry_words.extend([
        ppc_lwz(10, 12, 0x00),
        ppc_stw(10, 11, 0x2F60 + 0xB94),
    ])
    phase_after_load = phase_entry_va + 4 * len(phase_entry_words)
    phase_entry_words[phase_skip_word_index] = ppc_beq(
        phase_entry_va + 4 * phase_skip_word_index,
        phase_after_load,
    )
    phase_entry_words.extend([
        ppc_li(28, 0),  # original li r28,0 at 0x0068c4c0
        ppc_branch(phase_entry_va + 4 * (len(phase_entry_words) + 1), 0x0068C4C4),
    ])
    write_chunk(0x000, phase_entry_words)

    return bytes(cave)


def bap_route_state_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route-state mode decision marker",
            va=0x008187B8,
            old=ppc_words(ppc_lwz(4, 31, 0x04)),
            new=ppc_words(ppc_branch(0x008187B8, BAP_ROUTE_STATE_CAVE_VA)),
            summary="diagnostic: record the frontend mode object field that drives generated-event route enablement",
        ),
        Patch(
            name="BAP route-state setter marker",
            va=0x0066C31C,
            old=ppc_words(ppc_ori(4, 3, 0)),
            new=ppc_words(ppc_branch(0x0066C31C, BAP_ROUTE_STATE_CAVE_VA + 0x80)),
            summary="diagnostic: record calls that set the generated-event route gate",
        ),
        Patch(
            name="BAP route-state gate input marker",
            va=0x0066C2D4,
            old=ppc_words(ppc_lis(4, 0x0198)),
            new=ppc_words(ppc_branch(0x0066C2D4, BAP_ROUTE_STATE_CAVE_VA + 0x100)),
            summary="diagnostic: record the global fields read by generated-event route gate 0x0066c2d4",
        ),
        Patch(
            name="BAP route-state mode initializer marker",
            va=0x0082A6D4,
            old=ppc_words(ppc_stw(25, 31, 0x00)),
            new=ppc_words(ppc_branch(0x0082A6D4, BAP_ROUTE_STATE_CAVE_VA + 0x190)),
            summary="diagnostic: record initialization arguments for the object whose mode drives route enablement",
        ),
        Patch(
            name="BAP route-state activation marker",
            va=0x0066C254,
            old=ppc_words(ppc_stb(4, 3, 0x2740)),
            new=ppc_words(ppc_branch(0x0066C254, BAP_ROUTE_STATE_CAVE_VA + 0x1D0)),
            summary="diagnostic: record game-instance activation before it calls the route-state callback helper",
        ),
        Patch(
            name="BAP route-state lifecycle slot marker",
            va=0x002D488C,
            old=ppc_words(ppc_ori(3, 4, 0)),
            new=ppc_words(ppc_branch(0x002D488C, BAP_ROUTE_STATE_CAVE_VA + 0x210)),
            summary="diagnostic: record first-person component vslot +0x238 before it calls the route lifecycle helper",
        ),
        Patch(
            name="BAP route-state marker cave",
            va=BAP_ROUTE_STATE_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_STATE_CAVE_SIZE,
            new=add_bap_route_state_markers(),
            summary="diagnostic: generated-event route state and mode markers",
        ),
    ]


def add_bap_route_copy_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_COPY_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-copy marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    pre_va = BAP_ROUTE_COPY_CAVE_VA
    pre_words = prefix(0x0DA8)
    pre_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xC68),
        ppc_stw(31, 11, 0x2F60 + 0xC6C),
        ppc_stw(29, 11, 0x2F60 + 0xC70),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xC74),
    ])
    for source_offset, marker_offset in (
        (0x2730, 0xC78),
        (0x2734, 0xC7C),
        (0x2738, 0xC80),
        (0x273C, 0xC84),
    ):
        pre_words.extend([
            ppc_lwz(12, 30, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    for source_offset, marker_offset in (
        (0x00, 0xC88),
        (0x04, 0xC8C),
        (0x08, 0xC90),
        (0x0C, 0xC94),
    ):
        pre_words.extend([
            ppc_lwz(12, 29, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    pre_words.extend([
        ppc_addic(4, 30, 0x2730),  # original addic r4,r30,0x2730 at 0x0066b778
        ppc_branch(pre_va + 4 * (len(pre_words) + 1), 0x0066B77C),
    ])
    write_chunk(0x000, pre_words)

    post_va = BAP_ROUTE_COPY_CAVE_VA + 0x100
    post_words = prefix(0x0DA9)
    post_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xC98),
        ppc_stw(31, 11, 0x2F60 + 0xC9C),
        ppc_stw(29, 11, 0x2F60 + 0xCA0),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xCA4),
        (0x04, 0xCA8),
        (0x08, 0xCAC),
        (0x0C, 0xCB0),
    ):
        post_words.extend([
            ppc_lwz(12, 29, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    post_words.extend([
        ppc_lwz(3, 31, 0x14),  # original lwz r3,0x14(r31) at 0x0066b784
        ppc_branch(post_va + 4 * (len(post_words) + 1), 0x0066B788),
    ])
    write_chunk(0x100, post_words)

    return bytes(cave)


def bap_route_copy_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route-copy source marker",
            va=0x0066B778,
            old=ppc_words(ppc_addic(4, 30, 0x2730)),
            new=ppc_words(ppc_branch(0x0066B778, BAP_ROUTE_COPY_CAVE_VA)),
            summary="diagnostic: record source words before 0x0066b730 copies route state into DAT_0197ede4",
        ),
        Patch(
            name="BAP route-copy result marker",
            va=0x0066B784,
            old=ppc_words(ppc_lwz(3, 31, 0x14)),
            new=ppc_words(ppc_branch(0x0066B784, BAP_ROUTE_COPY_CAVE_VA + 0x100)),
            summary="diagnostic: record DAT_0197ede4 words after route state copy",
        ),
        Patch(
            name="BAP route-copy marker cave",
            va=BAP_ROUTE_COPY_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_COPY_CAVE_SIZE,
            new=add_bap_route_copy_markers(),
            summary="diagnostic: 0x0066b730 route-state copy source/result markers",
        ),
    ]


def add_bap_route_build_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_BUILD_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-build marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    after_init_va = BAP_ROUTE_BUILD_CAVE_VA
    after_init_words = prefix(0x0DAA)
    after_init_words.extend([
        ppc_addic(10, 1, 0x70),
        ppc_stw(10, 11, 0x2F60 + 0xC68),
        ppc_stw(31, 11, 0x2F60 + 0xC6C),
        ppc_stw(25, 11, 0x2F60 + 0xC70),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xC74),
    ])
    for stack_offset, marker_offset in (
        (0x27A0, 0xC78),
        (0x27A4, 0xC7C),
        (0x27A8, 0xC80),
        (0x27AC, 0xC84),
    ):
        after_init_words.extend([
            ppc_lwz(12, 1, stack_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    after_init_words.extend([
        ppc_lbz(12, 1, 0x27A4),
        ppc_stw(12, 11, 0x2F60 + 0xC88),
        ppc_lwz(12, 31, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xC8C),
        ppc_lbz(12, 31, 0x1581),
        ppc_stw(12, 11, 0x2F60 + 0xC90),
        ppc_lbz(12, 31, 0x0A51),
        ppc_stw(12, 11, 0x2F60 + 0xC94),
        ppc_lbz(12, 31, 0x0A50),
        ppc_stw(12, 11, 0x2F60 + 0xC98),
        ppc_stb(25, 1, 0x27A4),  # original stb r25,0x27a4(r1) at 0x003029f4
        ppc_branch(after_init_va + 4 * (len(after_init_words) + 1), 0x003029F8),
    ])
    write_chunk(0x000, after_init_words)

    snapshot_va = BAP_ROUTE_BUILD_CAVE_VA + 0x100
    snapshot_words = prefix(0x0DAB)
    snapshot_words.extend([
        ppc_addic(10, 1, 0x70),
        ppc_stw(10, 11, 0x2F60 + 0xC68),
        ppc_stw(31, 11, 0x2F60 + 0xC6C),
        ppc_stw(30, 11, 0x2F60 + 0xC70),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xC74),
    ])
    for stack_offset, marker_offset in (
        (0x27A0, 0xC78),
        (0x27A4, 0xC7C),
        (0x27A8, 0xC80),
        (0x27AC, 0xC84),
    ):
        snapshot_words.extend([
            ppc_lwz(12, 1, stack_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    snapshot_words.extend([
        ppc_lbz(12, 1, 0x27A4),
        ppc_stw(12, 11, 0x2F60 + 0xC88),
        ppc_lbz(12, 31, 0x1580),
        ppc_stw(12, 11, 0x2F60 + 0xC8C),
        ppc_lbz(12, 31, 0x0A68),
        ppc_stw(12, 11, 0x2F60 + 0xC90),
        ppc_lbz(12, 31, 0x0A5C),
        ppc_stw(12, 11, 0x2F60 + 0xC94),
        ppc_lwz(12, 31, 0x0A58),
        ppc_stw(12, 11, 0x2F60 + 0xC98),
        ppc_li(3, 0x2740),  # original li r3,0x2740 at 0x00302ba8
        ppc_branch(snapshot_va + 4 * (len(snapshot_words) + 1), 0x00302BAC),
    ])
    write_chunk(0x100, snapshot_words)

    return bytes(cave)


def bap_route_build_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route-build after-init marker",
            va=0x003029F4,
            old=ppc_words(ppc_stb(25, 1, 0x27A4)),
            new=ppc_words(ppc_branch(0x003029F4, BAP_ROUTE_BUILD_CAVE_VA)),
            summary="diagnostic: record stack route block after 0x0066be30 and before byte 0x2734 is cleared",
        ),
        Patch(
            name="BAP route-build snapshot marker",
            va=0x00302BA8,
            old=ppc_words(ppc_li(3, 0x2740)),
            new=ppc_words(ppc_branch(0x00302BA8, BAP_ROUTE_BUILD_CAVE_VA + 0x100)),
            summary="diagnostic: record stack route block before 0x004282d4 snapshots it into the global route object",
        ),
        Patch(
            name="BAP route-build marker cave",
            va=BAP_ROUTE_BUILD_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_BUILD_CAVE_SIZE,
            new=add_bap_route_build_markers(),
            summary="diagnostic: route-object builder source and stack route-block markers",
        ),
    ]


def add_bap_route_source_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_SOURCE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-source marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    gate_va = BAP_ROUTE_SOURCE_CAVE_VA
    gate_words = prefix(0x0DB0)
    gate_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xC68),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xC6C),
        ppc_lis(12, 0x0198),
        ppc_lwz(12, 12, -0x1220),
        ppc_stw(12, 11, 0x2F60 + 0xC70),
        ppc_li(10, 0),
        ppc_stw(10, 11, 0x2F60 + 0xC74),
        ppc_stw(10, 11, 0x2F60 + 0xC78),
        ppc_stw(10, 11, 0x2F60 + 0xC7C),
        ppc_cmpwi(12, 0),
    ])
    gate_skip_state_index = len(gate_words)
    gate_words.append(0)
    gate_words.extend([
        ppc_lbz(10, 12, 0x00),
        ppc_stw(10, 11, 0x2F60 + 0xC74),
        ppc_lbz(10, 12, 0x01),
        ppc_stw(10, 11, 0x2F60 + 0xC78),
        ppc_lbz(10, 12, 0x2740),
        ppc_stw(10, 11, 0x2F60 + 0xC7C),
    ])
    gate_after_state = gate_va + 4 * len(gate_words)
    gate_words[gate_skip_state_index] = ppc_beq(
        gate_va + 4 * gate_skip_state_index,
        gate_after_state,
    )
    gate_words.extend([
        ppc_lis(12, 0x0198),
        ppc_lwz(12, 12, -0x121C),
        ppc_stw(12, 11, 0x2F60 + 0xC80),
        ppc_li(10, 0),
        ppc_stw(10, 11, 0x2F60 + 0xC84),
        ppc_cmpwi(12, 0),
    ])
    gate_skip_route_index = len(gate_words)
    gate_words.append(0)
    gate_words.extend([
        ppc_lwz(10, 12, 0x00),
        ppc_stw(10, 11, 0x2F60 + 0xC84),
    ])
    gate_after_route = gate_va + 4 * len(gate_words)
    gate_words[gate_skip_route_index] = ppc_beq(
        gate_va + 4 * gate_skip_route_index,
        gate_after_route,
    )
    gate_words.extend([
        ppc_cmpwi(3, 0),  # original cmpwi r3,0 at 0x00302f28
        ppc_branch(gate_va + 4 * (len(gate_words) + 1), 0x00302F2C),
    ])
    write_chunk(0x000, gate_words)

    setup_va = BAP_ROUTE_SOURCE_CAVE_VA + 0x80
    setup_words = prefix(0x0DB1)
    setup_words.extend([
        ppc_addic(10, 1, 0x70),
        ppc_stw(10, 11, 0x2F60 + 0xC88),
        ppc_stw(30, 11, 0x2F60 + 0xC8C),
        ppc_stw(29, 11, 0x2F60 + 0xC90),
        ppc_stw(28, 11, 0x2F60 + 0xC94),
        ppc_stw(27, 11, 0x2F60 + 0xC98),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xC9C),
        ppc_li(4, 1),  # original li r4,1 at 0x003030c4
        ppc_branch(setup_va + 4 * (len(setup_words) + 1), 0x003030C8),
    ])
    write_chunk(0x080, setup_words)

    call_va = BAP_ROUTE_SOURCE_CAVE_VA + 0x100
    call_words = prefix(0x0DB2)
    call_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xCA4),
        ppc_lwz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xCA8),
        ppc_lbz(12, 3, 0x0A51),
        ppc_stw(12, 11, 0x2F60 + 0xCAC),
        ppc_lbz(12, 3, 0x0A52),
        ppc_stw(12, 11, 0x2F60 + 0xCB0),
        ppc_lbz(12, 3, 0x0A53),
        ppc_stw(12, 11, 0x2F60 + 0xCB4),
        ppc_lbz(12, 3, 0x0A54),
        ppc_stw(12, 11, 0x2F60 + 0xCB8),
        ppc_lbz(12, 3, 0x0A55),
        ppc_stw(12, 11, 0x2F60 + 0xCBC),
        ppc_lbz(12, 3, 0x0A56),
        ppc_stw(12, 11, 0x2F60 + 0xCC0),
        ppc_lwz(12, 3, 0x0A58),
        ppc_stw(12, 11, 0x2F60 + 0xCC4),
        ppc_lwz(12, 3, 0x0A64),
        ppc_stw(12, 11, 0x2F60 + 0xCC8),
    ])
    call_words.append(ppc_branch_link(call_va + 4 * len(call_words), 0x00302728))
    call_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xCCC),
        ppc_branch(call_va + 4 * (len(call_words) + 1), 0x00303100),
    ])
    write_chunk(0x100, call_words)

    ctor_va = BAP_ROUTE_SOURCE_CAVE_VA + 0x180
    ctor_words = prefix(0x0DB3)
    for reg, marker_offset in zip(range(3, 11), range(0xCD0, 0xCF0, 4)):
        ctor_words.append(ppc_stw(reg, 11, 0x2F60 + marker_offset))
    ctor_words.extend([
        ppc_lbz(12, 1, 0x77),
        ppc_stw(12, 11, 0x2F60 + 0xCF0),
        ppc_lwz(12, 1, 0x7C),
        ppc_stw(12, 11, 0x2F60 + 0xCF4),
        ppc_lbz(12, 1, 0x87),
        ppc_stw(12, 11, 0x2F60 + 0xCF8),
        ppc_lwz(12, 1, 0x8C),
        ppc_stw(12, 11, 0x2F60 + 0xCFC),
        ppc_lbz(12, 1, 0x97),
        ppc_stw(12, 11, 0x2F60 + 0xD00),
        ppc_lwz(12, 1, 0x9C),
        ppc_stw(12, 11, 0x2F60 + 0xD04),
        ppc_lbz(12, 1, 0xA7),
        ppc_stw(12, 11, 0x2F60 + 0xD08),
        ppc_mflr(0),  # original mflr r0 at 0x00d24a4c
        ppc_branch(ctor_va + 4 * (len(ctor_words) + 1), 0x00D24A50),
    ])
    write_chunk(0x180, ctor_words)

    return bytes(cave)


def bap_route_source_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route-enabled builder gate marker",
            va=0x00302F28,
            old=ppc_words(ppc_cmpwi(3, 0)),
            new=ppc_words(ppc_branch(0x00302F28, BAP_ROUTE_SOURCE_CAVE_VA)),
            summary="diagnostic: record whether route-enabled builder 0x00302f14 passes 0x0066c1fc",
        ),
        Patch(
            name="BAP route-enabled source setup marker",
            va=0x003030C4,
            old=ppc_words(ppc_li(4, 1)),
            new=ppc_words(ppc_branch(0x003030C4, BAP_ROUTE_SOURCE_CAVE_VA + 0x80)),
            summary="diagnostic: record the route-enabled source flags before 0x00302728",
        ),
        Patch(
            name="BAP route-enabled source build call marker",
            va=0x003030FC,
            old=ppc_words(ppc_branch_link(0x003030FC, 0x00302728)),
            new=ppc_words(ppc_branch(0x003030FC, BAP_ROUTE_SOURCE_CAVE_VA + 0x100)),
            summary="diagnostic: record the source object passed into route-object builder 0x00302728",
        ),
        Patch(
            name="BAP route-source marker cave",
            va=BAP_ROUTE_SOURCE_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_SOURCE_CAVE_SIZE,
            new=add_bap_route_source_markers(),
            summary="diagnostic: route-enabled builder gate and source-object markers",
        ),
    ]


def add_bap_route_dispatch_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_DISPATCH_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-dispatch marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    init_va = BAP_ROUTE_DISPATCH_CAVE_VA
    init_words = prefix(0x0DB4)
    init_words.extend([
        ppc_stw(4, 11, 0x2F60 + 0xD10),
        ppc_stw(5, 11, 0x2F60 + 0xD14),
        # Original caller LR was saved as a 64-bit value by the function
        # prologue before this hook; record the low word.
        ppc_lwz(12, 1, 0xA4),
        ppc_stw(12, 11, 0x2F60 + 0xD18),
        0x548A103A,  # slwi r10,r4,2
        ppc_addi(10, 10, 0x2F60 + 0xD80),
        ppc_addc(10, 11, 10),
        ppc_lwz(12, 10, 0x00),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 10, 0x00),
        ppc_ori(29, 4, 0),  # original ori r29,r4,0 at 0x0011f92c
        ppc_ori(4, 5, 0),  # original ori r4,r5,0 at 0x0011f930
        0x7BA61764,  # original sldi r6,r29,2 at 0x0011f934
    ])
    init_words.append(ppc_branch(init_va + 4 * len(init_words), 0x0011F938))
    write_chunk(0x000, init_words)

    pre_va = BAP_ROUTE_DISPATCH_CAVE_VA + 0x80
    pre_words = prefix(0x0DB5)
    pre_words.extend([
        ppc_stw(28, 11, 0x2F60 + 0xD1C),
        ppc_stw(29, 11, 0x2F60 + 0xD20),
        ppc_stw(30, 11, 0x2F60 + 0xD24),
        ppc_lwz(12, 30, 0x114),
        ppc_stw(12, 11, 0x2F60 + 0xD28),
        ppc_lwz(12, 30, 0x80),
        ppc_stw(12, 11, 0x2F60 + 0xD2C),
        ppc_lwz(10, 12, 0x00),
        ppc_stw(10, 11, 0x2F60 + 0xD30),
        ppc_lwz(4, 30, 0x80),  # original lwz r4,0x80(r30) at 0x0011fb8c
        ppc_addic(3, 29, 0x15C),  # original addic r3,r29,0x15c at 0x0011fb90
        ppc_lwz(4, 4, 0x00),  # original lwz r4,0(r4) at 0x0011fb94
    ])
    pre_words.append(ppc_branch(pre_va + 4 * len(pre_words), 0x0011FB98))
    write_chunk(0x080, pre_words)

    post_va = BAP_ROUTE_DISPATCH_CAVE_VA + 0x100
    post_words = prefix(0x0DB6)
    post_words.extend([
        ppc_stw(28, 11, 0x2F60 + 0xD34),
        ppc_stw(3, 11, 0x2F60 + 0xD38),
        ppc_lwz(12, 11, 0x2F60 + 0xD3C),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xD3C),
        0x7C2004AC,  # original lwsync at 0x0011fba0
    ])
    post_words.append(ppc_branch(post_va + 4 * len(post_words), 0x0011FBA4))
    write_chunk(0x100, post_words)

    available_va = BAP_ROUTE_DISPATCH_CAVE_VA + 0x180
    available_words = prefix(0x0DB7)
    available_words.extend([
        ppc_stw(4, 11, 0x2F60 + 0xD40),
        ppc_stw(3, 11, 0x2F60 + 0xD44),
        0x78841764,  # original sldi r4,r4,2 at 0x0011fa88
        ppc_addc(4, 3, 4),  # original addc r4,r3,r4 at 0x0011fa8c
        ppc_li(3, 0),  # original li r3,0 at 0x0011fa90
    ])
    available_words.append(
        ppc_branch(available_va + 4 * len(available_words), 0x0011FA94)
    )
    write_chunk(0x180, available_words)

    scheduler_entry_va = BAP_ROUTE_DISPATCH_CAVE_VA + 0x1A8
    scheduler_entry_words = prefix(0x0DB8)
    scheduler_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xD48),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xD4C),
        ppc_lwz(4, 4, -0x15D8),  # original lwz r4,-0x15d8(r4) at 0x00302410
        ppc_stw(4, 11, 0x2F60 + 0xD50),
        ppc_lwz(12, 11, 0x2F60 + 0xD60),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xD60),
    ])
    scheduler_entry_words.append(
        ppc_branch(scheduler_entry_va + 4 * len(scheduler_entry_words), 0x00302414)
    )
    write_chunk(0x1A8, scheduler_entry_words)

    scheduler_call_va = BAP_ROUTE_DISPATCH_CAVE_VA + 0x1D8
    scheduler_call_words = prefix(0x0DB9)
    scheduler_call_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xD54),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xD58),
        ppc_lwz(12, 11, 0x2F60 + 0xD64),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xD64),
    ])
    scheduler_call_words.append(
        ppc_branch_link(scheduler_call_va + 4 * len(scheduler_call_words), 0x00301AF0)
    )
    scheduler_call_words.append(ppc_stw(3, 11, 0x2F60 + 0xD5C))
    scheduler_call_words.append(
        ppc_branch(scheduler_call_va + 4 * len(scheduler_call_words), 0x00302428)
    )
    write_chunk(0x1D8, scheduler_call_words)

    handler_entry_va = BAP_ROUTE_DISPATCH_CAVE_VA + 0x208
    handler_entry_words = prefix(0x0DBA)
    handler_entry_words.extend([
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xD6C),
        ppc_lwz(12, 11, 0x2F60 + 0xD74),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xD74),
    ])
    handler_entry_words.append(
        ppc_branch_link(handler_entry_va + 4 * len(handler_entry_words), 0x00302728)
    )
    handler_entry_words.append(ppc_stw(3, 11, 0x2F60 + 0xD70))
    handler_entry_words.append(
        ppc_branch(handler_entry_va + 4 * len(handler_entry_words), 0x0030311C)
    )
    write_chunk(0x208, handler_entry_words)

    return bytes(cave)


def bap_route_dispatch_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route registry slot-init marker",
            va=0x0011F92C,
            old=ppc_words(ppc_ori(29, 4, 0)),
            new=ppc_words(ppc_branch(0x0011F92C, BAP_ROUTE_DISPATCH_CAVE_VA)),
            summary="diagnostic: record route/profile registry slot materialization calls",
        ),
        Patch(
            name="BAP route registry availability-check marker",
            va=0x0011FA88,
            old=ppc_words(0x78841764),
            new=ppc_words(ppc_branch(0x0011FA88, BAP_ROUTE_DISPATCH_CAVE_VA + 0x180)),
            summary="diagnostic: record route/profile registry slot readiness checks",
        ),
        Patch(
            name="BAP route registry dispatch pre-call marker",
            va=0x0011FB8C,
            old=ppc_words(ppc_lwz(4, 30, 0x80)),
            new=ppc_words(ppc_branch(0x0011FB8C, BAP_ROUTE_DISPATCH_CAVE_VA + 0x80)),
            summary="diagnostic: record route/profile slot handler before indirect dispatch",
        ),
        Patch(
            name="BAP route registry dispatch post-call marker",
            va=0x0011FBA0,
            old=ppc_words(0x7C2004AC),
            new=ppc_words(ppc_branch(0x0011FBA0, BAP_ROUTE_DISPATCH_CAVE_VA + 0x100)),
            summary="diagnostic: record route/profile slot handler return after indirect dispatch",
        ),
        Patch(
            name="BAP id0b scheduler threshold marker",
            va=0x00302410,
            old=ppc_words(ppc_lwz(4, 4, -0x15D8)),
            new=ppc_words(ppc_branch(0x00302410, BAP_ROUTE_DISPATCH_CAVE_VA + 0x1A8)),
            summary="diagnostic: record id0b scheduler wrapper arg and threshold",
        ),
        Patch(
            name="BAP id0b materializer call marker",
            va=0x00302424,
            old=ppc_words(ppc_branch_link(0x00302424, 0x00301AF0)),
            new=ppc_words(ppc_branch(0x00302424, BAP_ROUTE_DISPATCH_CAVE_VA + 0x1D8)),
            summary="diagnostic: record when id0b materialization is requested",
        ),
        Patch(
            name="BAP id0b handler entry marker",
            va=0x00303118,
            old=ppc_words(ppc_branch_link(0x00303118, 0x00302728)),
            new=ppc_words(ppc_branch(0x00303118, BAP_ROUTE_DISPATCH_CAVE_VA + 0x208)),
            summary="diagnostic: record whether the id0b registry handler runs",
        ),
        Patch(
            name="BAP route-dispatch marker cave",
            va=BAP_ROUTE_DISPATCH_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_DISPATCH_CAVE_SIZE,
            new=add_bap_route_dispatch_markers(),
            summary="diagnostic: route/profile registry init, readiness, and dispatch markers",
        ),
    ]


def bap_id0b_threshold_patches(value: int) -> list[Patch]:
    if not 0 <= value <= 0xFFFFFFFF:
        raise ValueError(f"id0b threshold must fit in u32: {value:#x}")
    return [
        Patch(
            name="BAP id0b scheduler threshold",
            va=BAP_ID0B_THRESHOLD_VA,
            old=BAP_ID0B_THRESHOLD_DEFAULT,
            new=value.to_bytes(4, "big"),
            summary=(
                f"diagnostic: force the static id0b scheduler threshold from -1 to {value:#x} "
                "so progress ticks can materialize route/profile slot 0x0b"
            ),
        ),
    ]


def bap_id0b_threshold_zero_patches() -> list[Patch]:
    return bap_id0b_threshold_patches(0)


def add_bap_id0b_direct_gate_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ID0B_DIRECT_GATE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP id0b direct-gate marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    pre_va = BAP_ID0B_DIRECT_GATE_CAVE_VA
    pre_words = prefix(0x0DBB)
    pre_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xD78),
        ppc_stw(29, 11, 0x2F60 + 0xD7C),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xD80),
        ppc_lwz(12, 11, 0x2F60 + 0xD84),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xD84),
    ])
    pre_words.append(ppc_branch_link(pre_va + 4 * len(pre_words), 0x000CB628))
    pre_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xD88),
    ])
    pre_words.append(ppc_branch(pre_va + 4 * len(pre_words), 0x0029E714))
    write_chunk(0x000, pre_words)

    done_va = BAP_ID0B_DIRECT_GATE_CAVE_VA + 0x80
    done_words = prefix(0x0DBC)
    done_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xD90),
        ppc_stw(29, 11, 0x2F60 + 0xD94),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xD98),
        ppc_lwz(12, 11, 0x2F60 + 0xDA0),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xDA0),
    ])
    done_words.append(ppc_branch_link(done_va + 4 * len(done_words), 0x00302438))
    done_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xD9C),
    ])
    done_words.append(ppc_branch(done_va + 4 * len(done_words), 0x0029E720))
    write_chunk(0x080, done_words)

    return bytes(cave)


def bap_id0b_direct_gate_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP id0b direct pre-gate marker",
            va=0x0029E710,
            old=ppc_words(ppc_branch_link(0x0029E710, 0x000CB628)),
            new=ppc_words(ppc_branch(0x0029E710, BAP_ID0B_DIRECT_GATE_CAVE_VA)),
            summary="diagnostic: record direct id0b materializer local gate before 0x000cb628",
        ),
        Patch(
            name="BAP id0b direct done-gate marker",
            va=0x0029E71C,
            old=ppc_words(ppc_branch_link(0x0029E71C, 0x00302438)),
            new=ppc_words(ppc_branch(0x0029E71C, BAP_ID0B_DIRECT_GATE_CAVE_VA + 0x80)),
            summary="diagnostic: record direct id0b materializer 0x00302438 result",
        ),
        Patch(
            name="BAP id0b direct-gate marker cave",
            va=BAP_ID0B_DIRECT_GATE_CAVE_VA,
            old=b"\x00" * BAP_ID0B_DIRECT_GATE_CAVE_SIZE,
            new=add_bap_id0b_direct_gate_markers(),
            summary="diagnostic: direct id0b materializer gate markers",
        ),
    ]


def add_bap_route_progress_callback_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_PROGRESS_CALLBACK_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-progress callback marker cave space")
        cave[offset : offset + len(marker)] = marker

    marker_va = BAP_ROUTE_PROGRESS_CALLBACK_CAVE_VA
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0DBD),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0xDA8),
        ppc_stw(4, 11, 0x2F60 + 0xDAC),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xDB0),
        ppc_lwz(12, 11, 0x2F60 + 0xDB4),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xDB4),
        ppc_lis(10, 0x018E),
        ppc_lwz(10, 10, -0x55D0),
        ppc_stw(10, 11, 0x2F60 + 0xDB8),
        ppc_li(12, 0),
        ppc_stw(12, 11, 0x2F60 + 0xDBC),
        ppc_stw(12, 11, 0x2F60 + 0xDC0),
        ppc_cmpwi(10, 0),
    ]
    skip_state_index = len(words)
    words.append(0)
    words.extend([
        ppc_lbz(12, 10, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xDBC),
        ppc_lwz(12, 10, 0x0C),
        ppc_stw(12, 11, 0x2F60 + 0xDC0),
    ])
    after_state = marker_va + 4 * len(words)
    words[skip_state_index] = ppc_beq(
        marker_va + 4 * skip_state_index,
        after_state,
    )
    words.append(ppc_stdu(1, 1, -0x70))  # original stdu r1,-0x70(r1)
    words.append(ppc_branch(marker_va + 4 * len(words), 0x002D289C))
    write_chunk(0x000, words)

    return bytes(cave)


def bap_route_progress_callback_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route-progress callback setter wrapper marker",
            va=0x002D2898,
            old=ppc_words(ppc_stdu(1, 1, -0x70)),
            new=ppc_words(ppc_branch(0x002D2898, BAP_ROUTE_PROGRESS_CALLBACK_CAVE_VA)),
            summary="diagnostic: record callback calls that write DAT_018daa30+0x0c",
        ),
        Patch(
            name="BAP route-progress callback marker cave",
            va=BAP_ROUTE_PROGRESS_CALLBACK_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_PROGRESS_CALLBACK_CAVE_SIZE,
            new=add_bap_route_progress_callback_markers(),
            summary="diagnostic: route-progress setter wrapper arguments",
        ),
    ]


def add_bap_route_progress_tick_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_PROGRESS_TICK_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-progress tick marker cave space")
        cave[offset : offset + len(marker)] = marker

    marker_va = BAP_ROUTE_PROGRESS_TICK_CAVE_VA
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0DBE),
        ppc_stw(12, 11, 0x2F60),
        ppc_ori(10, 3, 0),
        ppc_stw(10, 11, 0x2F60 + 0xDC8),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xDCC),
        ppc_lwz(12, 11, 0x2F60 + 0xDD0),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xDD0),
        ppc_lhz(12, 10, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0xDD4),
        ppc_lwz(12, 10, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0xDD8),
        ppc_lwz(12, 10, 0x0C),
        ppc_stw(12, 11, 0x2F60 + 0xDDC),
        ppc_lis(12, 0x0176),
        ppc_lwz(12, 12, -0x15D8),
        ppc_stw(12, 11, 0x2F60 + 0xDEC),
        ppc_lis(4, 0x018E),  # original lis r4,0x18e at 0x0029c5ec
        ppc_lwz(4, 4, -0x55D0),  # original lwz r4,-0x55d0(r4)
        ppc_stw(4, 11, 0x2F60 + 0xDE0),
        ppc_lbz(12, 4, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xDE4),
        ppc_lwz(12, 4, 0x0C),
        ppc_stw(12, 11, 0x2F60 + 0xDE8),
        0xC02A0008,  # original lfs f1,8(r3), with saved arg in r10
        ppc_lwz(3, 10, 0x0C),  # original lwz r3,0xc(r3)
        ppc_lwz(5, 4, 0x0C),  # original lwz r5,0xc(r4)
        0xD0240010,  # original stfs f1,0x10(r4)
        ppc_stw(3, 4, 0x14),  # original stw r3,0x14(r4)
        ppc_addic(3, 5, 1),  # original addic r3,r5,1
        ppc_stw(3, 4, 0x0C),  # original stw r3,0xc(r4)
        ppc_stw(3, 11, 0x2F60 + 0xDF0),
        0x4E800020,  # original blr at 0x0029c610
    ]
    write_chunk(0x000, words)
    return bytes(cave)


def bap_route_progress_tick_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route-progress tick marker",
            va=0x0029C5EC,
            old=ppc_words(ppc_lis(4, 0x018E)),
            new=ppc_words(ppc_branch(0x0029C5EC, BAP_ROUTE_PROGRESS_TICK_CAVE_VA)),
            summary="diagnostic: record direct route-progress counter ticks before id0b scheduler",
        ),
        Patch(
            name="BAP route-progress tick marker cave",
            va=BAP_ROUTE_PROGRESS_TICK_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_PROGRESS_TICK_CAVE_SIZE,
            new=add_bap_route_progress_tick_markers(),
            summary="diagnostic: route-progress tick values and id0b threshold",
        ),
    ]


def add_bap_route_selection_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ROUTE_SELECTION_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP route-selection marker cave space")
        cave[offset : offset + len(marker)] = marker

    marker_va = BAP_ROUTE_SELECTION_CAVE_VA
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0DCF),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x494),
        ppc_stw(4, 11, 0x2F60 + 0x498),
        ppc_stw(5, 11, 0x2F60 + 0x49C),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x4A0),
        ppc_li(12, 0),
    ]
    for marker_offset in range(0x4A4, 0x4D4, 4):
        words.append(ppc_stw(12, 11, 0x2F60 + marker_offset))
    words.append(ppc_cmpwi(3, 0))
    skip_null_object_index = len(words)
    words.append(0)
    words.extend([
        ppc_lwz(10, 3, 0x04),
        ppc_stw(10, 11, 0x2F60 + 0x4A4),
        ppc_cmpwi(10, 0),
    ])
    skip_null_record_index = len(words)
    words.append(0)
    words.extend([
        ppc_lbz(12, 10, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x4A8),
        ppc_lbz(12, 10, 0x148),
        ppc_stw(12, 11, 0x2F60 + 0x4AC),
        ppc_lwz(12, 10, 0x104),
        ppc_stw(12, 11, 0x2F60 + 0x4B0),
        ppc_lwz(12, 10, 0x108),
        ppc_stw(12, 11, 0x2F60 + 0x4B4),
        ppc_lwz(12, 10, 0x110),
        ppc_stw(12, 11, 0x2F60 + 0x4B8),
        ppc_lwz(12, 10, 0x13C),
        ppc_stw(12, 11, 0x2F60 + 0x4BC),
        ppc_lwz(12, 10, 0x24C),
        ppc_stw(12, 11, 0x2F60 + 0x4C0),
        ppc_lwz(12, 10, 0x250),
        ppc_stw(12, 11, 0x2F60 + 0x4C4),
        ppc_lwz(12, 10, 0x258),
        ppc_stw(12, 11, 0x2F60 + 0x4C8),
        ppc_lwz(12, 10, 0x284),
        ppc_stw(12, 11, 0x2F60 + 0x4CC),
    ])
    before_call_va = marker_va + 4 * len(words)
    words[skip_null_object_index] = ppc_beq(
        marker_va + 4 * skip_null_object_index,
        before_call_va,
    )
    words[skip_null_record_index] = ppc_beq(
        marker_va + 4 * skip_null_record_index,
        before_call_va,
    )
    words.append(ppc_branch_link(marker_va + 4 * len(words), 0x001F4864))
    words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x4D0),
    ])
    words.append(ppc_branch(marker_va + 4 * len(words), 0x00331874))
    write_chunk(0x000, words)
    return bytes(cave)


def bap_route_selection_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP route/profile selection predicate marker",
            va=0x00331870,
            old=ppc_words(ppc_branch_link(0x00331870, 0x001F4864)),
            new=ppc_words(ppc_branch(0x00331870, BAP_ROUTE_SELECTION_CAVE_VA)),
            summary="diagnostic: record route/profile candidate record fields before generic slot-3 fallback",
        ),
        Patch(
            name="BAP route/profile selection marker cave",
            va=BAP_ROUTE_SELECTION_CAVE_VA,
            old=b"\x00" * BAP_ROUTE_SELECTION_CAVE_SIZE,
            new=add_bap_route_selection_markers(),
            summary="diagnostic: 0x001f4864 route/profile predicate inputs and result",
        ),
    ]


def add_bap_slice_dispatch_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_SLICE_DISPATCH_CAVE_SIZE)

    marker_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0D97),
        ppc_stw(12, 11, 0x2F60),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xBB0),
        ppc_lwz(3, 3, -0x34E4),  # original lwz r3,-0x34e4(r3) at 0x00123a18
        ppc_stw(3, 11, 0x2F60 + 0xBA0),
        ppc_lwz(4, 3, 0x00),
        ppc_stw(4, 11, 0x2F60 + 0xBA4),
        ppc_lwz(4, 4, 0x274),
        ppc_stw(4, 11, 0x2F60 + 0xBA8),
        ppc_lwz(4, 4, 0x00),
        ppc_stw(4, 11, 0x2F60 + 0xBAC),
        ppc_branch(BAP_SLICE_DISPATCH_CAVE_VA + 4 * 13, 0x00123A28),
    ]
    marker = ppc_words(*marker_words)
    if len(marker) > len(cave):
        raise RuntimeError("not enough BAP slice-dispatch marker cave space")
    cave[: len(marker)] = marker
    return bytes(cave)


def bap_slice_dispatch_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP slice/activity dispatch vslot marker",
            va=0x00123A18,
            old=ppc_words(ppc_lwz(3, 3, -0x34E4)),
            new=ppc_words(ppc_branch(0x00123A18, BAP_SLICE_DISPATCH_CAVE_VA)),
            summary="diagnostic: record DAT_0175cb1c vslot +0x274 dispatch target",
        ),
        Patch(
            name="BAP slice/activity dispatch marker cave",
            va=BAP_SLICE_DISPATCH_CAVE_VA,
            old=b"\x00" * BAP_SLICE_DISPATCH_CAVE_SIZE,
            new=add_bap_slice_dispatch_markers(),
            summary="diagnostic: slice/activity lifecycle dispatch markers",
        ),
    ]


def add_bap_activity_state_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ACTIVITY_STATE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP activity-state marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    entry_va = BAP_ACTIVITY_STATE_CAVE_VA
    entry_words = prefix(0x0D98)
    entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xBB4),
        ppc_stw(4, 11, 0x2F60 + 0xBB8),
        ppc_stw(5, 11, 0x2F60 + 0xBBC),
        ppc_stw(6, 11, 0x2F60 + 0xBC0),
        ppc_stw(7, 11, 0x2F60 + 0xBC4),
        ppc_mflr(0),  # original mflr r0 at 0x003050dc
        ppc_stw(0, 11, 0x2F60 + 0xBC8),
    ])
    for marker_offset in (0xBCC, 0xBD0, 0xBD4, 0xBD8, 0xBDC, 0xBE0, 0xBE4, 0xBE8):
        entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_words.append(ppc_cmpwi(7, 0))
    entry_skip_payload_index = len(entry_words)
    entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xBCC),
        (0x04, 0xBD0),
        (0x08, 0xBD4),
        (0x0C, 0xBD8),
    ):
        entry_words.extend([
            ppc_lwz(12, 7, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    for source_offset, marker_offset in (
        (0x58, 0xBDC),
        (0x5A, 0xBE0),
        (0x5C, 0xBE4),
        (0x5E, 0xBE8),
    ):
        entry_words.extend([
            ppc_lhz(12, 7, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    entry_after_payload = entry_va + 4 * len(entry_words)
    entry_words[entry_skip_payload_index] = ppc_beq(
        entry_va + 4 * entry_skip_payload_index,
        entry_after_payload,
    )
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x003050E0))
    write_chunk(0x000, entry_words)

    exit_va = BAP_ACTIVITY_STATE_CAVE_VA + 0xC0
    exit_words = prefix(0x0D99)
    exit_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xBEC),
        ppc_stw(15, 11, 0x2F60 + 0xBF0),
        ppc_stw(16, 11, 0x2F60 + 0xBF4),
        ppc_stw(17, 11, 0x2F60 + 0xBF8),
        ppc_stw(23, 11, 0x2F60 + 0xBFC),
        ppc_ori(3, 31, 0),  # original ori r3,r31,0 at 0x003052b8
        ppc_branch(exit_va + 4 * (len(exit_words) + 1), 0x003052BC),
    ])
    write_chunk(0x0C0, exit_words)

    return bytes(cave)


def bap_activity_state_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP 0x12d activity-state entry marker",
            va=0x003050DC,
            old=ppc_words(ppc_mflr(0)),
            new=ppc_words(ppc_branch(0x003050DC, BAP_ACTIVITY_STATE_CAVE_VA)),
            summary="diagnostic: record 0x12d activity-state builder entry arguments and payload fields",
        ),
        Patch(
            name="BAP 0x12d activity-state exit marker",
            va=0x003052B8,
            old=ppc_words(ppc_ori(3, 31, 0)),
            new=ppc_words(ppc_branch(0x003052B8, BAP_ACTIVITY_STATE_CAVE_VA + 0xC0)),
            summary="diagnostic: record 0x12d activity-state builder result",
        ),
        Patch(
            name="BAP 0x12d activity-state marker cave",
            va=BAP_ACTIVITY_STATE_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_STATE_CAVE_SIZE,
            new=add_bap_activity_state_markers(),
            summary="diagnostic: 0x12d activity-state builder markers",
        ),
    ]


def add_bap_direct12d_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_DIRECT12D_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP direct-0x12d marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    entry_va = BAP_DIRECT12D_CAVE_VA
    entry_words = prefix(0x0D9A)
    entry_words.extend([
        ppc_stw(7, 11, 0x2F60 + 0xC00),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xC04),
    ])
    for marker_offset in (0xC08, 0xC0C, 0xC10, 0xC14, 0xC18, 0xC1C, 0xC20, 0xC24):
        entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_words.append(ppc_cmpwi(7, 0))
    entry_skip_payload_index = len(entry_words)
    entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xC08),
        (0x10, 0xC0C),
        (0x40, 0xC10),
        (0x50, 0xC14),
        (0x58, 0xC18),
        (0x68, 0xC1C),
        (0x6C, 0xC20),
        (0x7C, 0xC24),
    ):
        entry_words.extend([
            ppc_lwz(12, 7, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    entry_after_payload = entry_va + 4 * len(entry_words)
    entry_words[entry_skip_payload_index] = ppc_beq(
        entry_va + 4 * entry_skip_payload_index,
        entry_after_payload,
    )
    entry_words.extend([
        ppc_ori(31, 7, 0),  # original ori r31,r7,0 at 0x0051ca88
        ppc_branch(entry_va + 4 * (len(entry_words) + 1), 0x0051CA8C),
    ])
    write_chunk(0x000, entry_words)

    state_return_va = BAP_DIRECT12D_CAVE_VA + 0xB0
    state_return_words = prefix(0x0D9B)
    state_return_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xC30),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0xC34),
    ])
    for source_offset, marker_offset in (
        (0x80, 0xC38),
        (0x84, 0xC3C),
        (0x88, 0xC40),
        (0x8C, 0xC44),
        (0x90, 0xC48),
        (0x94, 0xC4C),
        (0x98, 0xC50),
        (0x9C, 0xC54),
        (0xA8, 0xC58),
    ):
        state_return_words.extend([
            ppc_lwz(12, 1, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    state_return_words.extend([
        ppc_cmpwi(3, 0),  # original cmpwi r3,0 at 0x0051cb40
        ppc_branch(state_return_va + 4 * (len(state_return_words) + 1), 0x0051CB44),
    ])
    write_chunk(0x0B0, state_return_words)

    final_va = BAP_DIRECT12D_CAVE_VA + 0x130
    final_words = prefix(0x0D9C)
    final_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xC60),
        ppc_stw(3, 11, 0x2F60 + 0xC64),
        ppc_cmpwi(31, 0, cr=1),  # original cmpwi cr1,r31,0 at 0x0051cb84
        ppc_branch(final_va + 4 * (len(final_words) + 1), 0x0051CB88),
    ])
    write_chunk(0x130, final_words)

    return bytes(cave)


def bap_direct12d_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP direct 0x12d handler entry marker",
            va=0x0051CA88,
            old=ppc_words(ppc_ori(31, 7, 0)),
            new=ppc_words(ppc_branch(0x0051CA88, BAP_DIRECT12D_CAVE_VA)),
            summary="diagnostic: record direct BAP 0x12d handler payload fields",
        ),
        Patch(
            name="BAP direct 0x12d record-update return marker",
            va=0x0051CB40,
            old=ppc_words(ppc_cmpwi(3, 0)),
            new=ppc_words(ppc_branch(0x0051CB40, BAP_DIRECT12D_CAVE_VA + 0xB0)),
            summary="diagnostic: record 0x0028c838 return and output record for direct BAP 0x12d",
        ),
        Patch(
            name="BAP direct 0x12d final result marker",
            va=0x0051CB84,
            old=ppc_words(ppc_cmpwi(31, 0, cr=1)),
            new=ppc_words(ppc_branch(0x0051CB84, BAP_DIRECT12D_CAVE_VA + 0x130)),
            summary="diagnostic: record direct BAP 0x12d post-registration result",
        ),
        Patch(
            name="BAP direct 0x12d marker cave",
            va=BAP_DIRECT12D_CAVE_VA,
            old=b"\x00" * BAP_DIRECT12D_CAVE_SIZE,
            new=add_bap_direct12d_markers(),
            summary="diagnostic: direct BAP 0x12d handler markers",
        ),
    ]


def add_bap_push_dispatch_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_PUSH_DISPATCH_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP push-dispatch marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    def increment_marker(marker_offset: int) -> list[int]:
        return [
            ppc_lwz(12, 11, 0x2F60 + marker_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ]

    entry_va = BAP_PUSH_DISPATCH_CAVE_VA
    entry_words = prefix(0x0DC0)
    entry_words.extend([
        ppc_lhz(26, 27, 0),  # original lhz r26,0(r27) at 0x0051be18
        *increment_marker(0xD10),
        ppc_stw(26, 11, 0x2F60 + 0xD14),
        ppc_stw(27, 11, 0x2F60 + 0xD18),
        ppc_stw(28, 11, 0x2F60 + 0xD1C),
        ppc_lwz(10, 28, 0),
        ppc_stw(10, 11, 0x2F60 + 0xD20),
        ppc_lwz(12, 28, 4),
        ppc_stw(12, 11, 0x2F60 + 0xD24),
    ])
    for marker_offset in (0xD28, 0xD2C, 0xD30, 0xD34):
        entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_words.append(ppc_cmpwi(12, 0))
    entry_skip_payload_index = len(entry_words)
    entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xD28),
        (0x04, 0xD2C),
        (0x08, 0xD30),
        (0x0C, 0xD34),
    ):
        entry_words.extend([
            ppc_lwz(10, 12, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_after_payload = entry_va + 4 * len(entry_words)
    entry_words[entry_skip_payload_index] = ppc_beq(
        entry_va + 4 * entry_skip_payload_index,
        entry_after_payload,
    )
    entry_words.append(ppc_cmpwi(26, 0x11))
    entry_beq_app11_index = len(entry_words)
    entry_words.append(0)
    entry_branch_done_index = len(entry_words)
    entry_words.append(0)
    entry_app11_va = entry_va + 4 * len(entry_words)
    entry_words.extend([
        *increment_marker(0xD38),
        ppc_lwz(10, 28, 0),
        ppc_stw(10, 11, 0x2F60 + 0xD3C),
        ppc_lwz(12, 28, 4),
        ppc_stw(12, 11, 0x2F60 + 0xD40),
    ])
    for marker_offset in (0xD44, 0xD48, 0xD4C, 0xD50):
        entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_words.append(ppc_cmpwi(12, 0))
    entry_skip_app11_payload_index = len(entry_words)
    entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xD44),
        (0x04, 0xD48),
        (0x08, 0xD4C),
        (0x0C, 0xD50),
    ):
        entry_words.extend([
            ppc_lwz(10, 12, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_done_va = entry_va + 4 * len(entry_words)
    entry_words[entry_beq_app11_index] = ppc_beq(
        entry_va + 4 * entry_beq_app11_index,
        entry_app11_va,
    )
    entry_words[entry_branch_done_index] = ppc_branch(
        entry_va + 4 * entry_branch_done_index,
        entry_done_va,
    )
    entry_words[entry_skip_app11_payload_index] = ppc_beq(
        entry_va + 4 * entry_skip_app11_payload_index,
        entry_done_va,
    )
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x0051BE1C))
    write_chunk(0x000, entry_words)

    state_va = BAP_PUSH_DISPATCH_CAVE_VA + 0x120
    state_words = prefix(0x0DC1)
    state_words.extend([
        ppc_ori(25, 3, 0),  # original ori r25,r3,0 at 0x0051be24
        *increment_marker(0xD60),
        ppc_stw(26, 11, 0x2F60 + 0xD64),
        ppc_stw(3, 11, 0x2F60 + 0xD68),
        ppc_stw(27, 11, 0x2F60 + 0xD6C),
        ppc_lwz(10, 28, 0),
        ppc_stw(10, 11, 0x2F60 + 0xD70),
        ppc_lwz(12, 28, 4),
        ppc_stw(12, 11, 0x2F60 + 0xD74),
        ppc_cmpwi(26, 0x11),
    ])
    state_beq_app11_index = len(state_words)
    state_words.append(0)
    state_branch_done_index = len(state_words)
    state_words.append(0)
    state_app11_va = state_va + 4 * len(state_words)
    state_words.extend([
        *increment_marker(0xD78),
        ppc_stw(3, 11, 0x2F60 + 0xD7C),
    ])
    state_done_va = state_va + 4 * len(state_words)
    state_words[state_beq_app11_index] = ppc_beq(
        state_va + 4 * state_beq_app11_index,
        state_app11_va,
    )
    state_words[state_branch_done_index] = ppc_branch(
        state_va + 4 * state_branch_done_index,
        state_done_va,
    )
    state_words.append(ppc_branch(state_va + 4 * len(state_words), 0x0051BE28))
    write_chunk(0x120, state_words)

    parser_return_va = BAP_PUSH_DISPATCH_CAVE_VA + 0x180
    parser_return_words = prefix(0x0DC2)
    parser_return_words.extend([
        0x4E9E0421,  # original bdnzctrl at 0x0051bf44
        *increment_marker(0xD80),
        ppc_lhz(10, 27, 0),
        ppc_stw(10, 11, 0x2F60 + 0xD84),
        ppc_stw(3, 11, 0x2F60 + 0xD88),
        ppc_stw(24, 11, 0x2F60 + 0xD8C),
        ppc_stw(25, 11, 0x2F60 + 0xD90),
        ppc_stw(26, 11, 0x2F60 + 0xD94),
        ppc_lwz(10, 1, 0x70),
        ppc_stw(10, 11, 0x2F60 + 0xD98),
        ppc_lwz(10, 28, 0),
        ppc_stw(10, 11, 0x2F60 + 0xD9C),
        ppc_lwz(12, 28, 4),
        ppc_stw(12, 11, 0x2F60 + 0xDA0),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xDA4),
        (0x04, 0xDA8),
        (0x08, 0xDAC),
        (0x0C, 0xDB0),
    ):
        parser_return_words.extend([
            ppc_lwz(10, 26, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    parser_return_words.append(ppc_branch(parser_return_va + 4 * len(parser_return_words), 0x0051BF48))
    write_chunk(0x180, parser_return_words)

    handler_return_va = BAP_PUSH_DISPATCH_CAVE_VA + 0x200
    handler_return_words = prefix(0x0DC3)
    handler_return_words.extend([
        0x4E9E0421,  # original bdnzctrl at 0x0051bf70
        *increment_marker(0xDC0),
        ppc_lhz(10, 27, 0),
        ppc_stw(10, 11, 0x2F60 + 0xDC4),
        ppc_stw(3, 11, 0x2F60 + 0xDC8),
        ppc_stw(25, 11, 0x2F60 + 0xDCC),
        ppc_stw(26, 11, 0x2F60 + 0xDD0),
        ppc_lwz(10, 1, 0x70),
        ppc_stw(10, 11, 0x2F60 + 0xDD4),
    ])
    handler_return_words.append(ppc_branch(handler_return_va + 4 * len(handler_return_words), 0x0051BF74))
    write_chunk(0x200, handler_return_words)

    return bytes(cave)


def bap_push_dispatch_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP push handler entry marker",
            va=0x0051BE18,
            old=ppc_words(ppc_lhz(26, 27, 0)),
            new=ppc_words(ppc_branch(0x0051BE18, BAP_PUSH_DISPATCH_CAVE_VA)),
            summary="diagnostic: record BAP push handler id, payload descriptor, and 0x11 wrapper bytes",
        ),
        Patch(
            name="BAP push state lookup result marker",
            va=0x0051BE24,
            old=ppc_words(ppc_ori(25, 3, 0)),
            new=ppc_words(ppc_branch(0x0051BE24, BAP_PUSH_DISPATCH_CAVE_VA + 0x120)),
            summary="diagnostic: record BAP push state-table lookup result for the current push id",
        ),
        Patch(
            name="BAP push parser return marker",
            va=0x0051BF44,
            old=ppc_words(0x4E9E0421),
            new=ppc_words(ppc_branch(0x0051BF44, BAP_PUSH_DISPATCH_CAVE_VA + 0x180)),
            summary="diagnostic: record BAP push parser return value, parsed object, and payload descriptor",
        ),
        Patch(
            name="BAP push state handler return marker",
            va=0x0051BF70,
            old=ppc_words(0x4E9E0421),
            new=ppc_words(ppc_branch(0x0051BF70, BAP_PUSH_DISPATCH_CAVE_VA + 0x200)),
            summary="diagnostic: record BAP push state-handler return value after a successful parse",
        ),
        Patch(
            name="BAP push-dispatch marker cave",
            va=BAP_PUSH_DISPATCH_CAVE_VA,
            old=b"\x00" * BAP_PUSH_DISPATCH_CAVE_SIZE,
            new=add_bap_push_dispatch_markers(),
            summary="diagnostic: BAP push handler, parser, and state-handler markers",
        ),
    ]


def add_raw_1d_gate_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_RAW_1D_GATE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough raw 0x1d gate marker cave space")
        cave[offset : offset + len(marker)] = marker

    def snapshot(tag: int, block_offset: int, owner_reg: int, global_reg: int | None = None) -> list[int]:
        marker_base = 0x2F60 + block_offset
        words = [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, marker_base + 0x00),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, marker_base + 0x00),
            ppc_stw(owner_reg, 11, marker_base + 0x04),
        ]
        for source_offset, marker_offset in ((0x80, 0x08), (0x88, 0x0C)):
            words.extend([
                ppc_lwz(12, owner_reg, source_offset),
                ppc_stw(12, 11, marker_base + marker_offset),
            ])
        if global_reg is None:
            words.extend([
                ppc_li(12, -1),
                ppc_stw(12, 11, marker_base + 0x10),
            ])
        else:
            words.extend([
                ppc_lbz(12, global_reg, 0x02),
                ppc_stw(12, 11, marker_base + 0x10),
            ])
        return words

    def lifecycle_snapshot(tag: int, block_offset: int, mode_reg: int, owner_reg: int) -> list[int]:
        marker_base = 0x2F60 + block_offset
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, marker_base + 0x00),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, marker_base + 0x00),
            ppc_stw(mode_reg, 11, marker_base + 0x04),
            ppc_stw(owner_reg, 11, marker_base + 0x08),
            ppc_lwz(12, owner_reg, 0x80),
            ppc_stw(12, 11, marker_base + 0x0C),
            ppc_lwz(12, owner_reg, 0x88),
            ppc_stw(12, 11, marker_base + 0x10),
        ]

    outer_gate_va = BAP_RAW_1D_GATE_CAVE_VA
    outer_gate_words = snapshot(0x1D10, 0x1030, 3)
    outer_gate_words.extend([
        ppc_lbz(4, 3, 0x88),  # original lbz r4,0x88(r3) at 0x00355768
        ppc_branch(outer_gate_va + 4 * (len(outer_gate_words) + 1), 0x0035576C),
    ])
    write_chunk(0x000, outer_gate_words)

    outer_call_va = BAP_RAW_1D_GATE_CAVE_VA + 0x50
    outer_call_words = snapshot(0x1D11, 0x1050, 3)
    outer_call_words.append(ppc_branch_link(outer_call_va + 4 * len(outer_call_words), 0x00355258))
    outer_call_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_lwz(3, 11, 0x2F60 + 0x1050 + 0x04),
    ])
    outer_call_words.extend(snapshot(0x1D12, 0x1070, 3))
    outer_call_words.append(ppc_branch(outer_call_va + 4 * len(outer_call_words), 0x00355798))
    write_chunk(0x050, outer_call_words)

    producer_global_va = BAP_RAW_1D_GATE_CAVE_VA + 0xC0
    producer_global_words = snapshot(0x1D13, 0x1090, 26, 25)
    producer_global_words.extend([
        ppc_lbz(27, 25, 0x02),  # original lbz r27,2(r25) at 0x00355274
        ppc_branch(producer_global_va + 4 * (len(producer_global_words) + 1), 0x00355278),
    ])
    write_chunk(0x0C0, producer_global_words)

    producer_busy_va = BAP_RAW_1D_GATE_CAVE_VA + 0x100
    producer_busy_words = snapshot(0x1D14, 0x10B0, 26, 25)
    producer_busy_words.append(ppc_branch_link(producer_busy_va + 4 * len(producer_busy_words), 0x003402D0))
    producer_busy_words.append(ppc_branch(producer_busy_va + 4 * len(producer_busy_words), 0x00355374))
    write_chunk(0x100, producer_busy_words)

    state8_a_va = BAP_RAW_1D_GATE_CAVE_VA + 0x140
    state8_a_words = snapshot(0x1D20, 0x10D0, 29)
    state8_a_words.extend([
        ppc_stb(3, 29, 0x89),  # original stb r3,0x89(r29) at 0x003542a0
    ])
    state8_a_words.extend(snapshot(0x1D21, 0x10F0, 29))
    state8_a_words.append(ppc_branch(state8_a_va + 4 * len(state8_a_words), 0x003542A4))
    write_chunk(0x140, state8_a_words)

    state8_b_va = BAP_RAW_1D_GATE_CAVE_VA + 0x1B0
    state8_b_words = snapshot(0x1D22, 0x1110, 30)
    state8_b_words.extend([
        ppc_stb(3, 30, 0x89),  # original stb r3,0x89(r30) at 0x00354f54
    ])
    state8_b_words.extend(snapshot(0x1D23, 0x1130, 30))
    state8_b_words.append(ppc_branch(state8_b_va + 4 * len(state8_b_words), 0x00354F58))
    write_chunk(0x1B0, state8_b_words)

    init_copy_va = BAP_RAW_1D_GATE_CAVE_VA + 0x240
    init_copy_words = lifecycle_snapshot(0x1D30, 0x1150, 3, 31)
    init_copy_words.extend([
        ppc_stb(3, 31, 0x89),  # original stb r3,0x89(r31) at 0x00350224
        ppc_branch(init_copy_va + 4 * (len(init_copy_words) + 1), 0x00350228),
    ])
    write_chunk(0x240, init_copy_words)

    setter_owner_va = BAP_RAW_1D_GATE_CAVE_VA + 0x280
    setter_owner_words = lifecycle_snapshot(0x1D31, 0x1170, 30, 3)
    setter_owner_words.extend([
        ppc_ori(31, 3, 0),  # original ori r31,r3,0 at 0x003504fc
        ppc_branch(setter_owner_va + 4 * (len(setter_owner_words) + 1), 0x00350500),
    ])
    write_chunk(0x280, setter_owner_words)

    setter_store_va = BAP_RAW_1D_GATE_CAVE_VA + 0x2C0
    setter_store_words = lifecycle_snapshot(0x1D32, 0x1190, 30, 31)
    setter_store_words.extend([
        ppc_stb(30, 31, 0x88),  # original stb r30,0x88(r31) at 0x00350588
        ppc_branch(setter_store_va + 4 * (len(setter_store_words) + 1), 0x0035058C),
    ])
    write_chunk(0x2C0, setter_store_words)

    return bytes(cave)


def add_raw_1d_state_machine_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_RAW_1D_STATE_MACHINE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough raw 0x1d state-machine marker cave space")
        cave[offset : offset + len(marker)] = marker

    def state_result_marker(
        cave_offset: int,
        tag: int,
        block_offset: int,
        patched_va: int,
        cmp_imm: int,
    ) -> None:
        marker_base = 0x2F60 + block_offset
        chunk_va = BAP_RAW_1D_STATE_MACHINE_CAVE_VA + cave_offset
        words = [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, marker_base + 0x00),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, marker_base + 0x00),
            ppc_stw(3, 11, marker_base + 0x04),
            ppc_stw(18, 11, marker_base + 0x08),
            ppc_stw(19, 11, marker_base + 0x0C),
            ppc_stw(24, 11, marker_base + 0x10),
            ppc_stw(28, 11, marker_base + 0x14),
            ppc_cmpwi(3, cmp_imm),
        ]
        words.append(ppc_branch(chunk_va + 4 * len(words), patched_va + 4))
        write_chunk(cave_offset, words)

    state_result_marker(0x000, 0x1D40, 0x11B0, 0x00536978, 6)
    state_result_marker(0x040, 0x1D41, 0x11D0, 0x0053699C, 0)
    state_result_marker(0x080, 0x1D42, 0x11F0, 0x00536A3C, 6)
    state_result_marker(0x0C0, 0x1D43, 0x1210, 0x00536A60, 1)
    state_result_marker(0x100, 0x1D44, 0x1230, 0x00536ACC, 6)
    state_result_marker(0x140, 0x1D45, 0x1250, 0x00536B18, 6)

    return bytes(cave)


def raw_1d_gate_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="raw 0x1d outer owner gate marker",
            va=0x00355768,
            old=ppc_words(ppc_lbz(4, 3, 0x88)),
            new=ppc_words(ppc_branch(0x00355768, BAP_RAW_1D_GATE_CAVE_VA)),
            summary="diagnostic: record raw 0x1d owner gate bytes before +0x88/+0x89/+0x80 checks",
        ),
        Patch(
            name="raw 0x1d producer call marker",
            va=0x00355794,
            old=ppc_words(ppc_branch_link(0x00355794, 0x00355258)),
            new=ppc_words(ppc_branch(0x00355794, BAP_RAW_1D_GATE_CAVE_VA + 0x50)),
            summary="diagnostic: record raw 0x1d producer call entry and return owner bytes",
        ),
        Patch(
            name="raw 0x1d producer global marker",
            va=0x00355274,
            old=ppc_words(ppc_lbz(27, 25, 0x02)),
            new=ppc_words(ppc_branch(0x00355274, BAP_RAW_1D_GATE_CAVE_VA + 0xC0)),
            summary="diagnostic: record raw 0x1d producer owner bytes plus global flag byte",
        ),
        Patch(
            name="raw 0x1d producer busy-path marker",
            va=0x00355370,
            old=ppc_words(ppc_branch_link(0x00355370, 0x003402D0)),
            new=ppc_words(ppc_branch(0x00355370, BAP_RAW_1D_GATE_CAVE_VA + 0x100)),
            summary="diagnostic: record raw 0x1d producer path that sets busy/state bits",
        ),
        Patch(
            name="raw 0x1d state8 store A marker",
            va=0x003542A0,
            old=ppc_words(ppc_stb(3, 29, 0x89)),
            new=ppc_words(ppc_branch(0x003542A0, BAP_RAW_1D_GATE_CAVE_VA + 0x140)),
            summary="diagnostic: record helper path that stores owner +0x89=8",
        ),
        Patch(
            name="raw 0x1d state8 store B marker",
            va=0x00354F54,
            old=ppc_words(ppc_stb(3, 30, 0x89)),
            new=ppc_words(ppc_branch(0x00354F54, BAP_RAW_1D_GATE_CAVE_VA + 0x1B0)),
            summary="diagnostic: record helper path that stores owner +0x89=8",
        ),
        Patch(
            name="raw 0x1d init-copy lifecycle marker",
            va=0x00350224,
            old=ppc_words(ppc_stb(3, 31, 0x89)),
            new=ppc_words(ppc_branch(0x00350224, BAP_RAW_1D_GATE_CAVE_VA + 0x240)),
            summary="diagnostic: record owner state after backing copy during raw 0x1d lifecycle init",
        ),
        Patch(
            name="raw 0x1d setter owner lifecycle marker",
            va=0x003504FC,
            old=ppc_words(ppc_ori(31, 3, 0)),
            new=ppc_words(ppc_branch(0x003504FC, BAP_RAW_1D_GATE_CAVE_VA + 0x280)),
            summary="diagnostic: record raw 0x1d activation setter mode and owner state after owner lookup",
        ),
        Patch(
            name="raw 0x1d setter +0x88 lifecycle marker",
            va=0x00350588,
            old=ppc_words(ppc_stb(30, 31, 0x88)),
            new=ppc_words(ppc_branch(0x00350588, BAP_RAW_1D_GATE_CAVE_VA + 0x2C0)),
            summary="diagnostic: record raw 0x1d activation setter before storing owner +0x88",
        ),
        Patch(
            name="raw 0x1d gate marker cave",
            va=BAP_RAW_1D_GATE_CAVE_VA,
            old=b"\x00" * BAP_RAW_1D_GATE_CAVE_SIZE,
            new=add_raw_1d_gate_markers(),
            summary="diagnostic: raw 0x1d owner gate and state8 marker trampolines",
        ),
    ]


def raw_1d_state_machine_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="raw 0x1d state machine state-6 check A marker",
            va=0x00536978,
            old=ppc_words(ppc_cmpwi(3, 6)),
            new=ppc_words(ppc_branch(0x00536978, BAP_RAW_1D_STATE_MACHINE_CAVE_VA + 0x000)),
            summary="diagnostic: record helper state before first raw 0x1d mode-1 transition gate",
        ),
        Patch(
            name="raw 0x1d state machine mode check A marker",
            va=0x0053699C,
            old=ppc_words(ppc_cmpwi(3, 0)),
            new=ppc_words(ppc_branch(0x0053699C, BAP_RAW_1D_STATE_MACHINE_CAVE_VA + 0x040)),
            summary="diagnostic: record current raw 0x1d mode before mode-1 setter gate",
        ),
        Patch(
            name="raw 0x1d state machine state-6 check B marker",
            va=0x00536A3C,
            old=ppc_words(ppc_cmpwi(3, 6)),
            new=ppc_words(ppc_branch(0x00536A3C, BAP_RAW_1D_STATE_MACHINE_CAVE_VA + 0x080)),
            summary="diagnostic: record helper state before raw 0x1d mode-2 transition gate",
        ),
        Patch(
            name="raw 0x1d state machine mode check B marker",
            va=0x00536A60,
            old=ppc_words(ppc_cmpwi(3, 1)),
            new=ppc_words(ppc_branch(0x00536A60, BAP_RAW_1D_STATE_MACHINE_CAVE_VA + 0x0C0)),
            summary="diagnostic: record current raw 0x1d mode before mode-2 setter gate",
        ),
        Patch(
            name="raw 0x1d state machine state-6 check C marker",
            va=0x00536ACC,
            old=ppc_words(ppc_cmpwi(3, 6)),
            new=ppc_words(ppc_branch(0x00536ACC, BAP_RAW_1D_STATE_MACHINE_CAVE_VA + 0x100)),
            summary="diagnostic: record helper state before raw 0x1d mode-4 transition gate",
        ),
        Patch(
            name="raw 0x1d state machine state-6 check D marker",
            va=0x00536B18,
            old=ppc_words(ppc_cmpwi(3, 6)),
            new=ppc_words(ppc_branch(0x00536B18, BAP_RAW_1D_STATE_MACHINE_CAVE_VA + 0x140)),
            summary="diagnostic: record helper state before late raw 0x1d activity branch",
        ),
        Patch(
            name="raw 0x1d state machine marker cave",
            va=BAP_RAW_1D_STATE_MACHINE_CAVE_VA,
            old=b"\x00" * BAP_RAW_1D_STATE_MACHINE_CAVE_SIZE,
            new=add_raw_1d_state_machine_markers(),
            summary="diagnostic: raw 0x1d activity state-machine gate markers",
        ),
    ]


def add_activity_terminal_helper_markers() -> bytes:
    runtime_force_false = 0x2F60 + 0x127C
    marker_base = 0x2F60 + 0x1280
    cave_va = BAP_ACTIVITY_TERMINAL_HELPER_CAVE_VA
    return_va = 0x00272918
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x2E10),
        ppc_stw(12, 11, 0x2F60),
        ppc_lwz(12, 11, marker_base + 0x00),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, marker_base + 0x00),
        ppc_stw(30, 11, marker_base + 0x04),
        ppc_stw(31, 11, marker_base + 0x08),
        ppc_stw(29, 11, marker_base + 0x0C),
        ppc_stw(28, 11, marker_base + 0x10),
        ppc_lwz(12, 30, 0x0DF0),
        ppc_stw(12, 11, marker_base + 0x14),
        ppc_lwz(12, 30, 0x0DF4),
        ppc_stw(12, 11, marker_base + 0x18),
        ppc_lhz(12, 30, 0x0128),
        ppc_stw(12, 11, marker_base + 0x1C),
        ppc_lbz(12, 30, 0x6442),
        ppc_stw(12, 11, marker_base + 0x20),
        ppc_lwz(12, 11, runtime_force_false),
        ppc_cmpwi(12, 0),
        ppc_beq(cave_va + 4 * 20, cave_va + 4 * 23),
        ppc_li(3, 0),
        ppc_branch(cave_va + 4 * 22, return_va),
        ppc_ori(3, 31, 0),  # original instruction at 0x00272914
        ppc_branch(cave_va + 4 * 24, return_va),
    ]
    marker = ppc_words(*words)
    if len(marker) > BAP_ACTIVITY_TERMINAL_HELPER_CAVE_SIZE:
        raise RuntimeError("not enough activity terminal helper marker cave space")
    return marker + (b"\x00" * (BAP_ACTIVITY_TERMINAL_HELPER_CAVE_SIZE - len(marker)))


def activity_terminal_helper_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="activity terminal helper return marker",
            va=0x00272914,
            old=ppc_words(ppc_ori(3, 31, 0)),
            new=ppc_words(ppc_branch(0x00272914, BAP_ACTIVITY_TERMINAL_HELPER_CAVE_VA)),
            summary=(
                "diagnostic: record selected-account 0x0027284c return gates "
                "before activity state advances to cleanup; runtime word "
                "0x01a741dc forces subsequent returns false when nonzero"
            ),
        ),
        Patch(
            name="activity terminal helper marker cave",
            va=BAP_ACTIVITY_TERMINAL_HELPER_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_TERMINAL_HELPER_CAVE_SIZE,
            new=add_activity_terminal_helper_markers(),
            summary="diagnostic: selected-account terminal helper return snapshot",
        ),
    ]


def add_activity_state6_writer_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ACTIVITY_STATE6_WRITER_CAVE_SIZE)

    def write_writer(
        cave_offset: int,
        return_va: int,
        counter_offset: int,
        site_id: int,
        slot_reg: int,
        context_reg: int,
        original_instruction: int,
    ) -> None:
        cave_va = BAP_ACTIVITY_STATE6_WRITER_CAVE_VA + cave_offset
        words = [
            ppc_lis(11, 0x01A7),
            ppc_lwz(12, 11, 0x2F60 + counter_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + counter_offset),
            ppc_stw(slot_reg, 11, 0x2F60 + counter_offset + 4),
            ppc_stw(context_reg, 11, 0x2F60 + counter_offset + 8),
            ppc_li(12, site_id),
            ppc_stw(12, 11, 0x4250),
            original_instruction,
            ppc_branch(cave_va + 0x24, return_va),
        ]
        marker = ppc_words(*words)
        cave[cave_offset : cave_offset + len(marker)] = marker

    # Direct activity/world callback writer. At this store r3 is the slot base,
    # r4 is the state value 6, and r31 is the callback's activity table entry.
    write_writer(0x00, 0x00335360, 0x12A4, 1, 3, 31, ppc_stw(4, 3, 0x04E0))
    # Slot initialization/restore writer. r30 is the slot base and r31 is the
    # global mapping row whose +0x14 value selected the state-6 path.
    write_writer(0x40, 0x00338014, 0x12B0, 2, 30, 31, ppc_stw(3, 30, 0x04E0))
    # State-5 external-mode/account-flag writer. r23 is the slot base and r30
    # is the selected-account object passed to helper 0x002721bc.
    write_writer(0x80, 0x00339260, 0x12BC, 3, 23, 30, ppc_stw(3, 23, 0x04E0))
    # State-5 terminal-helper writer. This remains distinct from the helper
    # return marker so a run can prove which store actually committed state 6.
    write_writer(0xC0, 0x00339444, 0x12C8, 4, 23, 30, ppc_stw(3, 23, 0x04E0))
    return bytes(cave)


def activity_state6_writer_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="activity state-6 direct callback writer marker",
            va=0x0033535C,
            old=ppc_words(ppc_stw(4, 3, 0x04E0)),
            new=ppc_words(
                ppc_branch(0x0033535C, BAP_ACTIVITY_STATE6_WRITER_CAVE_VA + 0x00)
            ),
            summary="diagnostic: count direct callback transitions into activity state 6",
        ),
        Patch(
            name="activity state-6 restore writer marker",
            va=0x00338010,
            old=ppc_words(ppc_stw(3, 30, 0x04E0)),
            new=ppc_words(
                ppc_branch(0x00338010, BAP_ACTIVITY_STATE6_WRITER_CAVE_VA + 0x40)
            ),
            summary="diagnostic: count initialization/restore transitions into activity state 6",
        ),
        Patch(
            name="activity state-6 mode writer marker",
            va=0x0033925C,
            old=ppc_words(ppc_stw(3, 23, 0x04E0)),
            new=ppc_words(
                ppc_branch(0x0033925C, BAP_ACTIVITY_STATE6_WRITER_CAVE_VA + 0x80)
            ),
            summary="diagnostic: count external-mode/account-flag transitions into activity state 6",
        ),
        Patch(
            name="activity state-6 terminal-helper writer marker",
            va=0x00339440,
            old=ppc_words(ppc_stw(3, 23, 0x04E0)),
            new=ppc_words(
                ppc_branch(0x00339440, BAP_ACTIVITY_STATE6_WRITER_CAVE_VA + 0xC0)
            ),
            summary="diagnostic: count terminal-helper transitions into activity state 6",
        ),
        Patch(
            name="activity state-6 writer marker cave",
            va=BAP_ACTIVITY_STATE6_WRITER_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_STATE6_WRITER_CAVE_SIZE,
            new=add_activity_state6_writer_markers(),
            summary="diagnostic: distinguish all four known activity state-6 writers",
        ),
    ]


def activity_state6_late_writer_marker_patches() -> list[Patch]:
    """Instrument only the two state-5 writers immediately before the epilogue."""
    cave = bytearray(b"\x00" * BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_SIZE)

    def write_writer(
        cave_offset: int,
        return_va: int,
        counter_offset: int,
        site_id: int,
    ) -> None:
        cave_va = BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_VA + cave_offset
        words = [
            ppc_lis(11, 0x01A7),
            ppc_lwz(12, 11, 0x2F60 + counter_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + counter_offset),
            ppc_stw(23, 11, 0x2F60 + counter_offset + 4),
            ppc_stw(30, 11, 0x2F60 + counter_offset + 8),
            ppc_li(12, site_id),
            ppc_stw(12, 11, 0x4250),
            ppc_stw(3, 23, 0x04E0),
            ppc_branch(cave_va + 0x24, return_va),
        ]
        encoded = ppc_words(*words)
        cave[cave_offset : cave_offset + len(encoded)] = encoded

    write_writer(0x00, 0x00339260, 0x12BC, 3)
    write_writer(0x40, 0x00339444, 0x12C8, 4)

    return [
        Patch(
            name="activity state-6 mode writer marker",
            va=0x0033925C,
            old=ppc_words(ppc_stw(3, 23, 0x04E0)),
            new=ppc_words(
                ppc_branch(0x0033925C, BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_VA)
            ),
            summary="diagnostic: identify external-mode/account-flag transitions into state 6",
        ),
        Patch(
            name="activity state-6 terminal-helper writer marker",
            va=0x00339440,
            old=ppc_words(ppc_stw(3, 23, 0x04E0)),
            new=ppc_words(
                ppc_branch(
                    0x00339440, BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_VA + 0x40
                )
            ),
            summary="diagnostic: identify terminal-helper transitions into state 6",
        ),
        Patch(
            name="activity state-6 late-writer marker cave",
            va=BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_STATE6_LATE_WRITER_CAVE_SIZE,
            new=bytes(cave),
            summary=(
                "diagnostic: instrument only the two state-5-to-state-6 writers "
                "that immediately branch to the function epilogue"
            ),
        ),
    ]


def add_activity_peer_leave_runtime_hold() -> bytes:
    cave = bytearray(b"\x00" * BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_SIZE)

    def write_callsite(
        cave_offset: int,
        return_va: int,
        hold_exit_va: int,
        site_id: int,
        slot_reg: int,
        selected_account_reg: int,
        normal_counter_offset: int,
    ) -> None:
        cave_va = BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_VA + cave_offset
        # Marker base is 0x01a72f60. These displacements therefore map to
        # reader offsets 0x12d4..0x12ec while keeping r3/r4 intact for the
        # normal FUN_002743fc call.
        words = [
            ppc_lis(11, 0x01A7),
            ppc_lwz(12, 11, 0x4234),
            ppc_cmpwi(12, 0),
            ppc_beq(cave_va + 0x0C, cave_va + 0x38),
            ppc_lwz(12, 11, 0x4238),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x4238),
            ppc_li(12, site_id),
            ppc_stw(12, 11, 0x423C),
            ppc_stw(slot_reg, 11, 0x4240),
            ppc_stw(selected_account_reg, 11, 0x4244),
            ppc_li(3, 6),
            ppc_branch(cave_va + 0x30, hold_exit_va),
            0,
            ppc_lwz(12, 11, 0x2F60 + normal_counter_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + normal_counter_offset),
            ppc_branch_link(cave_va + 0x44, 0x002743FC),
            ppc_branch(cave_va + 0x48, return_va),
        ]
        marker = ppc_words(*words)
        cave[cave_offset : cave_offset + len(marker)] = marker

    # FUN_003351fc: r31 is the slot and r27 the selected-account object.
    write_callsite(0x00, 0x003352C0, 0x003352F8, 1, 31, 27, 0x12E8)
    # FUN_003355b4: r27 is the slot and r31 the selected-account object.
    write_callsite(0x80, 0x00335758, 0x00335790, 2, 27, 31, 0x12EC)
    return bytes(cave)


def activity_peer_leave_runtime_hold_patches() -> list[Patch]:
    return [
        Patch(
            name="activity peer-leave callsite 1 runtime hold",
            va=0x003352BC,
            old=bytes.fromhex("4bf3f141"),
            new=ppc_words(
                ppc_branch(0x003352BC, BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_VA)
            ),
            summary=(
                "diagnostic: optionally skip peer_leave_request and the state-7 "
                "advance at the first proven state-6 sender callsite"
            ),
        ),
        Patch(
            name="activity peer-leave callsite 2 runtime hold",
            va=0x00335754,
            old=bytes.fromhex("4bf3eca9"),
            new=ppc_words(
                ppc_branch(0x00335754, BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_VA + 0x80)
            ),
            summary=(
                "diagnostic: optionally skip peer_leave_request and the state-7 "
                "advance at the second proven state-6 sender callsite"
            ),
        ),
        Patch(
            name="activity peer-leave runtime hold cave",
            va=BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_PEER_LEAVE_HOLD_CAVE_SIZE,
            new=add_activity_peer_leave_runtime_hold(),
            summary=(
                "diagnostic: runtime-gated peer-leave callsite hold with counters "
                "and last slot/selected-account snapshot"
            ),
        ),
    ]


def activity_peer_leave_force_hold_patches() -> list[Patch]:
    """Unconditionally suppress peer-leave sends and their state-7 stores."""
    return [
        Patch(
            name="activity peer-leave callsite 1 forced hold",
            va=0x003352BC,
            old=bytes.fromhex("4bf3f141"),
            new=ppc_words(ppc_branch(0x003352BC, 0x003352F8)),
            summary=(
                "diagnostic: unconditionally skip peer_leave_request and the "
                "immediate state-7 advance at the first state-6 callsite"
            ),
        ),
        Patch(
            name="activity peer-leave callsite 2 forced hold",
            va=0x00335754,
            old=bytes.fromhex("4bf3eca9"),
            new=ppc_words(ppc_branch(0x00335754, 0x00335790)),
            summary=(
                "diagnostic: unconditionally skip peer_leave_request and the "
                "immediate state-7 advance at the second state-6 callsite"
            ),
        ),
    ]


def add_activity_peer_leave_entry_markers() -> bytes:
    cave_va = BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_VA
    words = [
        ppc_mflr(12),
        ppc_lis(11, 0x01A7),
        ppc_li(0, 0x2E20),
        ppc_stw(0, 11, 0x2F60),
        ppc_stw(12, 11, 0x4254),
        ppc_lwz(12, 11, 0x4250),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x4250),
        ppc_stw(3, 11, 0x4258),
        ppc_stw(4, 11, 0x425C),
        ppc_stw(5, 11, 0x4260),
        ppc_mflr(0),  # original instruction at 0x002743fc
        ppc_branch(cave_va + 0x30, 0x00274400),
    ]
    marker = ppc_words(*words)
    if len(marker) > BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_SIZE:
        raise RuntimeError("not enough activity peer-leave entry marker cave space")
    return marker + (b"\x00" * (BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_SIZE - len(marker)))


def activity_peer_leave_entry_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="activity peer-leave sender entry marker",
            va=0x002743FC,
            old=ppc_words(ppc_mflr(0)),
            new=ppc_words(
                ppc_branch(0x002743FC, BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_VA)
            ),
            summary=(
                "diagnostic: count every selected-account kind-0x0e sender entry "
                "and record its dynamic caller LR plus r3/r4/r5 arguments"
            ),
        ),
        Patch(
            name="activity peer-leave sender entry marker cave",
            va=BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_PEER_LEAVE_ENTRY_CAVE_SIZE,
            new=add_activity_peer_leave_entry_markers(),
            summary="diagnostic: selected-account kind-0x0e sender entry snapshot",
        ),
    ]


def add_activity_send_kind_callsite_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_SIZE)

    def add_stub(cave_offset: int, count_offset: int, kind: int, return_va: int) -> None:
        cave_va = BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_VA + cave_offset
        words = [
            ppc_lis(11, 0x01A7),
            ppc_lwz(12, 11, count_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, count_offset),
        ]
        if kind == 0x0F:
            words.extend(
                [
                    ppc_stw(3, 11, 0x426C),
                    ppc_lwz(12, 3, 0),
                    ppc_stw(12, 11, 0x4270),
                    ppc_lwz(12, 12, 0x18),
                    ppc_stw(12, 11, 0x4274),
                    ppc_lwz(12, 12, 0),
                    ppc_stw(12, 11, 0x4278),
                ]
            )
        words.extend(
            [
            ppc_li(5, kind),
            ppc_branch(cave_va + (len(words) + 1) * 4, return_va),
            ]
        )
        stub = ppc_words(*words)
        cave[cave_offset : cave_offset + len(stub)] = stub

    # The keepalive sender is a positive control because every mission-host
    # attempt emits several kind-0x0f polls. The second stub probes the sole
    # statically identified constant-kind-0x0e transport callsite.
    add_stub(0x00, 0x4264, 0x0F, 0x002725E0)
    add_stub(0x40, 0x4268, 0x0E, 0x002745B4)
    return bytes(cave)


def activity_send_kind_callsite_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="activity keepalive send callsite control marker",
            va=0x002725DC,
            old=ppc_words(ppc_li(5, 0x0F)),
            new=ppc_words(
                ppc_branch(0x002725DC, BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_VA)
            ),
            summary=(
                "diagnostic: count the known selected-account kind-0x0f send "
                "callsite as a positive control and record its transport vtable target"
            ),
        ),
        Patch(
            name="activity peer-leave send callsite marker",
            va=0x002745B0,
            old=ppc_words(ppc_li(5, 0x0E)),
            new=ppc_words(
                ppc_branch(
                    0x002745B0, BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_VA + 0x40
                )
            ),
            summary=(
                "diagnostic: count the sole statically identified constant-kind-0x0e "
                "selected-account transport callsite"
            ),
        ),
        Patch(
            name="activity send-kind callsite marker cave",
            va=BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_SEND_KIND_CALLSITE_CAVE_SIZE,
            new=add_activity_send_kind_callsite_markers(),
            summary="diagnostic: paired kind-0x0f control and kind-0x0e send counters",
        ),
    ]


def add_activity_transport_send_markers() -> bytes:
    cave_va = BAP_ACTIVITY_TRANSPORT_SEND_CAVE_VA
    words = [
        ppc_mflr(12),
        ppc_lis(11, 0x01A7),
        ppc_lwz(0, 11, 0x427C),
        ppc_addi(0, 0, 1),
        ppc_stw(0, 11, 0x427C),
        ppc_stw(12, 11, 0x4280),
        ppc_stw(5, 11, 0x4284),
        ppc_stw(6, 11, 0x4288),
        ppc_stw(7, 11, 0x428C),
        ppc_stw(8, 11, 0x4290),
        ppc_cmpwi(5, 0x0E),
        0,  # bne original-instruction restore
        ppc_lwz(0, 11, 0x4294),
        ppc_addi(0, 0, 1),
        ppc_stw(0, 11, 0x4294),
        ppc_stw(12, 11, 0x4298),
        ppc_stw(3, 11, 0x429C),
        ppc_stw(4, 11, 0x42A0),
        ppc_stw(6, 11, 0x42A4),
        ppc_stw(7, 11, 0x42A8),
        ppc_stw(8, 11, 0x42AC),
        ppc_mflr(0),  # original instruction at 0x0048e7f0
        ppc_branch(cave_va + 0x58, 0x0048E7F4),
    ]
    words[11] = ppc_bne(cave_va + 0x2C, cave_va + 0x54)
    marker = ppc_words(*words)
    if len(marker) > BAP_ACTIVITY_TRANSPORT_SEND_CAVE_SIZE:
        raise RuntimeError("not enough activity transport send marker cave space")
    return marker + (b"\x00" * (BAP_ACTIVITY_TRANSPORT_SEND_CAVE_SIZE - len(marker)))


def activity_transport_send_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="activity transport send entry marker",
            va=0x0048E7F0,
            old=ppc_words(ppc_mflr(0)),
            new=ppc_words(
                ppc_branch(0x0048E7F0, BAP_ACTIVITY_TRANSPORT_SEND_CAVE_VA)
            ),
            summary=(
                "diagnostic: record every send_message_via_bap call and preserve "
                "the caller/arguments for selected-account kind 0x0e"
            ),
        ),
        Patch(
            name="activity transport send marker cave",
            va=BAP_ACTIVITY_TRANSPORT_SEND_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_TRANSPORT_SEND_CAVE_SIZE,
            new=add_activity_transport_send_markers(),
            summary="diagnostic: lower-level selected-account transport send snapshot",
        ),
    ]


def add_activity_transport_kind0e_lr_body_probe() -> bytes:
    """Encode the dynamic caller LR into the first word of kind-0x0e bodies."""
    cave_va = BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_VA
    words = [
        ppc_mflr(12),
        ppc_cmpwi(5, 0x0E),
        0,  # bne original-instruction restore
        ppc_stw(12, 6, 0),
        ppc_mflr(0),  # original instruction at 0x0048e7f0
        ppc_branch(cave_va + 0x14, 0x0048E7F4),
    ]
    words[2] = ppc_bne(cave_va + 0x08, cave_va + 0x10)
    probe = ppc_words(*words)
    if len(probe) > BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_SIZE:
        raise RuntimeError("not enough activity transport kind-0x0e LR-body cave space")
    return probe + (
        b"\x00" * (BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_SIZE - len(probe))
    )


def activity_transport_kind0e_lr_body_probe_patches() -> list[Patch]:
    return [
        Patch(
            name="activity transport kind-0x0e caller LR body probe",
            va=0x0048E7F0,
            old=ppc_words(ppc_mflr(0)),
            new=ppc_words(
                ppc_branch(
                    0x0048E7F0, BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_VA
                )
            ),
            summary=(
                "diagnostic: overwrite the first outbound kind-0x0e body word "
                "with the dynamic send_message_via_bap caller LR"
            ),
        ),
        Patch(
            name="activity transport kind-0x0e caller LR body probe cave",
            va=BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_SIZE,
            new=add_activity_transport_kind0e_lr_body_probe(),
            summary="diagnostic: selected-account kind-0x0e caller LR body encoder",
        ),
    ]


def add_activity_transport_state6_writer_body_probe() -> bytes:
    cave_va = BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_VA
    words = [
        ppc_mflr(0),  # original instruction at 0x0048e7f0
        ppc_cmpwi(5, 0x0E),
        0,  # bne normal transport entry
        ppc_lis(11, 0x01A7),
        ppc_lwz(12, 11, 0x4250),
        ppc_stw(12, 6, 0),
        ppc_branch(cave_va + 0x18, 0x0048E7F4),
    ]
    words[2] = ppc_bne(cave_va + 0x08, cave_va + 0x18)
    cave = ppc_words(*words)
    if len(cave) > BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_SIZE:
        raise RuntimeError("not enough activity transport state-6 writer body cave space")
    return cave + (
        b"\x00" * (BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_SIZE - len(cave))
    )


def activity_transport_state6_writer_body_probe_patches() -> list[Patch]:
    return [
        Patch(
            name="activity transport kind-0x0e state-6 writer body probe",
            va=0x0048E7F0,
            old=ppc_words(ppc_mflr(0)),
            new=ppc_words(
                ppc_branch(
                    0x0048E7F0, BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_VA
                )
            ),
            summary=(
                "diagnostic: overwrite the first outbound kind-0x0e body word "
                "with the most recent instrumented activity state-6 writer id"
            ),
        ),
        Patch(
            name="activity transport kind-0x0e state-6 writer body probe cave",
            va=BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_TRANSPORT_KIND0E_LR_BODY_CAVE_SIZE,
            new=add_activity_transport_state6_writer_body_probe(),
            summary="diagnostic: selected-account kind-0x0e state-6 writer id encoder",
        ),
    ]


def activity_terminal_helper_force_false_patches() -> list[Patch]:
    return [
        Patch(
            name="activity terminal helper force false",
            va=0x00272914,
            old=ppc_words(ppc_ori(3, 31, 0)),
            new=ppc_words(ppc_li(3, 0)),
            summary=(
                "diagnostic: hold the activity slot in state 5 by forcing "
                "selected-account helper 0x0027284c to return false"
            ),
        ),
    ]


def add_activity_terminal_helper_force_false_after_first() -> bytes:
    """Allow the first true helper result, then force later true results false."""
    cave_va = BAP_ACTIVITY_TERMINAL_HELPER_CAVE_VA
    return_va = 0x00272918
    counter_disp = 0x4234
    words = [
        ppc_ori(3, 31, 0),  # original instruction at 0x00272914
        ppc_cmpwi(3, 0),
        ppc_beq(cave_va + 0x08, cave_va + 0x2C),
        ppc_lis(11, 0x01A7),
        ppc_lwz(12, 11, counter_disp),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, counter_disp),
        ppc_cmpwi(12, 1),
        ppc_beq(cave_va + 0x20, cave_va + 0x2C),
        ppc_li(3, 0),
        ppc_branch(cave_va + 0x28, return_va),
        ppc_branch(cave_va + 0x2C, return_va),
    ]
    cave = ppc_words(*words)
    if len(cave) > BAP_ACTIVITY_TERMINAL_HELPER_CAVE_SIZE:
        raise RuntimeError("not enough activity terminal helper cave space")
    return cave + (b"\x00" * (BAP_ACTIVITY_TERMINAL_HELPER_CAVE_SIZE - len(cave)))


def activity_terminal_helper_force_false_after_first_patches() -> list[Patch]:
    return [
        Patch(
            name="activity terminal helper force false after first true return",
            va=0x00272914,
            old=ppc_words(ppc_ori(3, 31, 0)),
            new=ppc_words(ppc_branch(0x00272914, BAP_ACTIVITY_TERMINAL_HELPER_CAVE_VA)),
            summary=(
                "diagnostic: allow the first true selected-account helper "
                "0x0027284c return, then hold later activity slots in state 5"
            ),
        ),
        Patch(
            name="activity terminal helper force false after first cave",
            va=BAP_ACTIVITY_TERMINAL_HELPER_CAVE_VA,
            old=b"\x00" * BAP_ACTIVITY_TERMINAL_HELPER_CAVE_SIZE,
            new=add_activity_terminal_helper_force_false_after_first(),
            summary=(
                "diagnostic: count true helper returns at 0x01a74234 and force "
                "the second and subsequent true returns false"
            ),
        ),
    ]


def add_bap_09_handler_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_09_HANDLER_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP 0x09 handler marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    def increment_marker(marker_offset: int) -> list[int]:
        return [
            ppc_lwz(12, 11, 0x2F60 + marker_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ]

    handler_entry_va = BAP_09_HANDLER_CAVE_VA
    handler_entry_words = prefix(0x0DE0)
    handler_entry_words.extend([
        *increment_marker(0xF80),
        ppc_stw(7, 11, 0x2F60 + 0xF84),
    ])
    for marker_offset in (0xF88, 0xF8C, 0xF90, 0xF94, 0xF98, 0xF9C, 0xFA0):
        handler_entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    handler_entry_words.append(ppc_cmpwi(7, 0))
    handler_entry_skip_parsed_index = len(handler_entry_words)
    handler_entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xF88),
        (0x08, 0xF8C),
        (0x09, 0xF90),
        (0x0A, 0xF94),
        (0x0B, 0xF98),
        (0x0C, 0xF9C),
        (0x0D, 0xFA0),
    ):
        handler_entry_words.extend([
            ppc_lbz(10, 7, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    handler_entry_after_parsed = handler_entry_va + 4 * len(handler_entry_words)
    handler_entry_words[handler_entry_skip_parsed_index] = ppc_beq(
        handler_entry_va + 4 * handler_entry_skip_parsed_index,
        handler_entry_after_parsed,
    )
    handler_entry_words.append(ppc_ori(3, 7, 0))  # original ori r3,r7,0 at 0x0051c2ec
    handler_entry_words.append(ppc_branch(handler_entry_va + 4 * len(handler_entry_words), 0x0051C2F0))
    write_chunk(0x000, handler_entry_words)

    account_mgr_return_va = BAP_09_HANDLER_CAVE_VA + 0x0A0
    account_mgr_return_words = prefix(0x0DE1)
    account_mgr_return_words.extend([
        *increment_marker(0xFA4),
        ppc_stw(3, 11, 0x2F60 + 0xFA8),
        ppc_stw(31, 11, 0x2F60 + 0xFAC),
        ppc_ori(30, 3, 0),  # original ori r30,r3,0 at 0x003054a0
    ])
    account_mgr_return_words.append(
        ppc_branch(account_mgr_return_va + 4 * len(account_mgr_return_words), 0x003054A4)
    )
    write_chunk(0x0A0, account_mgr_return_words)

    lookup_return_va = BAP_09_HANDLER_CAVE_VA + 0x0D0
    lookup_return_words = prefix(0x0DE2)
    lookup_return_words.extend([
        *increment_marker(0xFB0),
        ppc_stw(3, 11, 0x2F60 + 0xFB4),
        ppc_stw(30, 11, 0x2F60 + 0xFB8),
        ppc_stw(31, 11, 0x2F60 + 0xFBC),
    ])
    for marker_offset in (0xFC0, 0xFC4, 0xFC8):
        lookup_return_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    lookup_return_words.append(ppc_cmpwi(31, 0))
    lookup_return_skip_parsed_index = len(lookup_return_words)
    lookup_return_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xFC0),
        (0x08, 0xFC4),
        (0x0C, 0xFC8),
    ):
        lookup_return_words.extend([
            ppc_lbz(10, 31, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    lookup_return_after_parsed = lookup_return_va + 4 * len(lookup_return_words)
    lookup_return_words[lookup_return_skip_parsed_index] = ppc_beq(
        lookup_return_va + 4 * lookup_return_skip_parsed_index,
        lookup_return_after_parsed,
    )
    lookup_return_words.append(ppc_cmpwi(3, -1))  # original cmpwi r3,-1 at 0x003054d0
    lookup_return_words.append(ppc_branch(lookup_return_va + 4 * len(lookup_return_words), 0x003054D4))
    write_chunk(0x0D0, lookup_return_words)

    lookup_entry_va = BAP_09_HANDLER_CAVE_VA + 0x140
    lookup_entry_words = prefix(0x0DE3)
    lookup_entry_words.extend([
        *increment_marker(0xFD0),
        ppc_stw(3, 11, 0x2F60 + 0xFD4),
        ppc_stw(4, 11, 0x2F60 + 0xFD8),
        ppc_stw(5, 11, 0x2F60 + 0xFDC),
        0x54BC063E,  # original clrlwi r28,r5,0x18 at 0x00304c3c
    ])
    lookup_entry_words.append(ppc_branch(lookup_entry_va + 4 * len(lookup_entry_words), 0x00304C40))
    write_chunk(0x140, lookup_entry_words)

    lookup_slot_va = BAP_09_HANDLER_CAVE_VA + 0x170
    lookup_slot_words = [
        ppc_branch_link(lookup_slot_va, 0x0030E048),  # original bl at 0x00304c58
        *prefix(0x0DE4),
        *increment_marker(0xFE0),
        ppc_stw(29, 11, 0x2F60 + 0xFE4),
        ppc_stw(30, 11, 0x2F60 + 0xFE8),
        ppc_stw(31, 11, 0x2F60 + 0xFEC),
        ppc_stw(25, 11, 0x2F60 + 0xFF0),
        ppc_stw(26, 11, 0x2F60 + 0xFF4),
        ppc_stw(3, 11, 0x2F60 + 0xFF8),
    ]
    lookup_slot_words.append(ppc_branch(lookup_slot_va + 4 * len(lookup_slot_words), 0x00304C5C))
    write_chunk(0x170, lookup_slot_words)

    lookup_final_va = BAP_09_HANDLER_CAVE_VA + 0x1B0
    lookup_final_words = prefix(0x0DE5)
    lookup_final_words.extend([
        *increment_marker(0x1000),
        ppc_stw(27, 11, 0x2F60 + 0x1004),
        ppc_stw(29, 11, 0x2F60 + 0x1008),
        ppc_stw(30, 11, 0x2F60 + 0x100C),
        ppc_stw(31, 11, 0x2F60 + 0x1010),
        ppc_ori(3, 27, 0),  # original ori r3,r27,0 at 0x00304e58
    ])
    lookup_final_words.append(ppc_branch(lookup_final_va + 4 * len(lookup_final_words), 0x00304E5C))
    write_chunk(0x1B0, lookup_final_words)

    apply_return_va = BAP_09_HANDLER_CAVE_VA + 0x1F0
    apply_return_words = [
        ppc_branch_link(apply_return_va, 0x0042A498),  # original bl at 0x003054fc
        *prefix(0x0DE6),
        *increment_marker(0x1014),
        ppc_stw(3, 11, 0x2F60 + 0x1018),
        ppc_stw(30, 11, 0x2F60 + 0x101C),
        ppc_stw(31, 11, 0x2F60 + 0x1020),
    ]
    apply_return_words.append(ppc_branch(apply_return_va + 4 * len(apply_return_words), 0x00305500))
    write_chunk(0x1F0, apply_return_words)

    return bytes(cave)


def bap_09_handler_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP 0x09 state handler entry marker",
            va=0x0051C2EC,
            old=ppc_words(ppc_ori(3, 7, 0)),
            new=ppc_words(ppc_branch(0x0051C2EC, BAP_09_HANDLER_CAVE_VA)),
            summary="diagnostic: record direct BAP 0x09 handler entry and parsed payload bytes",
        ),
        Patch(
            name="BAP 0x09 helper account-manager marker",
            va=0x003054A0,
            old=ppc_words(ppc_ori(30, 3, 0)),
            new=ppc_words(ppc_branch(0x003054A0, BAP_09_HANDLER_CAVE_VA + 0x0A0)),
            summary="diagnostic: record BAP 0x09 account-manager getter return",
        ),
        Patch(
            name="BAP 0x09 helper lookup-return marker",
            va=0x003054D0,
            old=ppc_words(ppc_cmpwi(3, -1)),
            new=ppc_words(ppc_branch(0x003054D0, BAP_09_HANDLER_CAVE_VA + 0x0D0)),
            summary="diagnostic: record direct BAP 0x09 account lookup return",
        ),
        Patch(
            name="BAP 0x09 slot lookup entry marker",
            va=0x00304C3C,
            old=ppc_words(0x54BC063E),
            new=ppc_words(ppc_branch(0x00304C3C, BAP_09_HANDLER_CAVE_VA + 0x140)),
            summary="diagnostic: record direct BAP 0x09 slot lookup inputs",
        ),
        Patch(
            name="BAP 0x09 slot lookup iteration marker",
            va=0x00304C58,
            old=ppc_words(ppc_branch_link(0x00304C58, 0x0030E048)),
            new=ppc_words(ppc_branch(0x00304C58, BAP_09_HANDLER_CAVE_VA + 0x170)),
            summary="diagnostic: record BAP 0x09 slot lookup iteration handles after account-manager getter",
        ),
        Patch(
            name="BAP 0x09 slot lookup final marker",
            va=0x00304E58,
            old=ppc_words(ppc_ori(3, 27, 0)),
            new=ppc_words(ppc_branch(0x00304E58, BAP_09_HANDLER_CAVE_VA + 0x1B0)),
            summary="diagnostic: record direct BAP 0x09 slot lookup final return",
        ),
        Patch(
            name="BAP 0x09 account apply return marker",
            va=0x003054FC,
            old=ppc_words(ppc_branch_link(0x003054FC, 0x0042A498)),
            new=ppc_words(ppc_branch(0x003054FC, BAP_09_HANDLER_CAVE_VA + 0x1F0)),
            summary="diagnostic: record direct BAP 0x09 account apply return",
        ),
        Patch(
            name="BAP 0x09 handler marker cave",
            va=BAP_09_HANDLER_CAVE_VA,
            old=b"\x00" * BAP_09_HANDLER_CAVE_SIZE,
            new=add_bap_09_handler_markers(),
            summary="diagnostic: direct BAP 0x09 handler, lookup, and apply markers",
        ),
    ]


def add_bap_1b_parser_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_1B_PARSER_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP 0x1b parser marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    def increment_marker(marker_offset: int) -> list[int]:
        return [
            ppc_lwz(12, 11, 0x2F60 + marker_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ]

    entry_va = BAP_1B_PARSER_CAVE_VA
    entry_words = prefix(0x0DC4)
    entry_words.extend([
        *increment_marker(0xDE0),
        ppc_stw(3, 11, 0x2F60 + 0xDE4),
        ppc_stw(4, 11, 0x2F60 + 0xDE8),
        ppc_stw(5, 11, 0x2F60 + 0xDEC),
        ppc_stw(6, 11, 0x2F60 + 0xDF0),
        ppc_stw(7, 11, 0x2F60 + 0xDF4),
        ppc_stw(8, 11, 0x2F60 + 0xDF8),
        ppc_stw(0, 11, 0x2F60 + 0xDFC),
    ])
    for marker_offset in (0xE00, 0xE04, 0xE08, 0xE0C):
        entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_words.append(ppc_cmpwi(4, 0))
    skip_payload_index = len(entry_words)
    entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xE00),
        (0x04, 0xE04),
        (0x08, 0xE08),
        (0x0C, 0xE0C),
    ):
        entry_words.extend([
            ppc_lwz(10, 4, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_after_payload = entry_va + 4 * len(entry_words)
    entry_words[skip_payload_index] = ppc_beq(
        entry_va + 4 * skip_payload_index,
        entry_after_payload,
    )
    entry_words.append(ppc_stdu(1, 1, -0x80))  # original stdu r1,-0x80(r1) at 0x00416288
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x0041628C))
    write_chunk(0x000, entry_words)

    handler_entry_va = BAP_1B_PARSER_CAVE_VA + 0x90
    handler_entry_words = prefix(0x0DC5)
    handler_entry_words.extend([
        *increment_marker(0xE10),
        ppc_stw(7, 11, 0x2F60 + 0xE14),
        ppc_stw(3, 11, 0x2F60 + 0xE18),
        ppc_ld(10, 1, 0x80),
        ppc_stw(10, 11, 0x2F60 + 0xE1C),
    ])
    for marker_offset in (0xE20, 0xE24, 0xE28, 0xE2C, 0xE30):
        handler_entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    handler_entry_words.append(ppc_cmpwi(7, 0))
    skip_parsed_index = len(handler_entry_words)
    handler_entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xE20),
        (0x04, 0xE24),
        (0x08, 0xE28),
        (0x0C, 0xE2C),
    ):
        handler_entry_words.extend([
            ppc_lwz(10, 7, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    handler_entry_words.extend([
        ppc_lbz(10, 7, 0),
        ppc_stw(10, 11, 0x2F60 + 0xE30),
    ])
    handler_entry_after_parsed = handler_entry_va + 4 * len(handler_entry_words)
    handler_entry_words[skip_parsed_index] = ppc_beq(
        handler_entry_va + 4 * skip_parsed_index,
        handler_entry_after_parsed,
    )
    handler_entry_words.append(ppc_ori(3, 7, 0))  # original ori r3,r7,0 at 0x0051c560
    handler_entry_words.append(ppc_branch(handler_entry_va + 4 * len(handler_entry_words), 0x0051C564))
    write_chunk(0x090, handler_entry_words)

    handler_return_va = BAP_1B_PARSER_CAVE_VA + 0x120
    handler_return_words = prefix(0x0DC6)
    handler_return_words.extend([
        *increment_marker(0xE34),
        ppc_stw(3, 11, 0x2F60 + 0xE38),
        ppc_ld(10, 1, 0x80),
        ppc_stw(10, 11, 0x2F60 + 0xE3C),
        ppc_li(3, 1),  # original li r3,1 at 0x0051c568
    ])
    handler_return_words.append(ppc_branch(handler_return_va + 4 * len(handler_return_words), 0x0051C56C))
    write_chunk(0x120, handler_return_words)

    helper_entry_va = BAP_1B_PARSER_CAVE_VA + 0x150
    helper_entry_words = prefix(0x0DC7)
    helper_entry_words.extend([
        *increment_marker(0xE40),
        ppc_stw(3, 11, 0x2F60 + 0xE44),
    ])
    for marker_offset in (0xE48, 0xE4C, 0xE50, 0xE54, 0xE58):
        helper_entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    helper_entry_words.append(ppc_cmpwi(3, 0))
    helper_skip_parsed_index = len(helper_entry_words)
    helper_entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xE48),
        (0x04, 0xE4C),
        (0x08, 0xE50),
        (0x0C, 0xE54),
    ):
        helper_entry_words.extend([
            ppc_lwz(10, 3, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    helper_entry_words.extend([
        ppc_lbz(10, 3, 0),
        ppc_stw(10, 11, 0x2F60 + 0xE58),
    ])
    helper_entry_after_parsed = helper_entry_va + 4 * len(helper_entry_words)
    helper_entry_words[helper_skip_parsed_index] = ppc_beq(
        helper_entry_va + 4 * helper_skip_parsed_index,
        helper_entry_after_parsed,
    )
    helper_entry_words.append(ppc_ori(31, 3, 0))  # original ori r31,r3,0 at 0x00305520
    helper_entry_words.append(ppc_branch(helper_entry_va + 4 * len(helper_entry_words), 0x00305524))
    write_chunk(0x150, helper_entry_words)

    account_lookup_va = BAP_1B_PARSER_CAVE_VA + 0x1D0
    account_lookup_words = prefix(0x0DC8)
    account_lookup_words.extend([
        *increment_marker(0xE60),
        ppc_stw(3, 11, 0x2F60 + 0xE64),
        ppc_stw(31, 11, 0x2F60 + 0xE68),
        ppc_ori(29, 3, 0),  # original ori r29,r3,0 at 0x00305528
    ])
    account_lookup_words.append(ppc_branch(account_lookup_va + 4 * len(account_lookup_words), 0x0030552C))
    write_chunk(0x1D0, account_lookup_words)

    profile_lookup_va = BAP_1B_PARSER_CAVE_VA + 0x200
    profile_lookup_words = prefix(0x0DC9)
    profile_lookup_words.extend([
        *increment_marker(0xE70),
        ppc_stw(3, 11, 0x2F60 + 0xE74),
        ppc_stw(29, 11, 0x2F60 + 0xE78),
        ppc_stw(31, 11, 0x2F60 + 0xE7C),
        ppc_addic(4, 31, 1),  # original addic r4,r31,1 at 0x00305540
    ])
    profile_lookup_words.append(ppc_branch(profile_lookup_va + 4 * len(profile_lookup_words), 0x00305544))
    write_chunk(0x200, profile_lookup_words)

    copy_call_va = BAP_1B_PARSER_CAVE_VA + 0x230
    copy_call_words = prefix(0x0DCA)
    copy_call_words.extend([
        *increment_marker(0xE80),
        ppc_stw(29, 11, 0x2F60 + 0xE84),
        ppc_stw(4, 11, 0x2F60 + 0xE88),
        ppc_stw(30, 11, 0x2F60 + 0xE8C),
    ])
    copy_call_words.append(ppc_addic(3, 29, 0x640))  # original addic r3,r29,0x640 at 0x00305550
    copy_call_words.append(ppc_branch(copy_call_va + 4 * len(copy_call_words), 0x00305554))
    write_chunk(0x230, copy_call_words)
    return bytes(cave)


def add_bap_1b_notification_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_1B_NOTIFY_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP 0x1b notification marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    def increment_marker(marker_offset: int) -> list[int]:
        return [
            ppc_lwz(12, 11, 0x2F60 + marker_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ]

    entry_va = BAP_1B_NOTIFY_CAVE_VA
    entry_words = prefix(0x0DCC)
    entry_words.extend([
        *increment_marker(0xEA8),
        ppc_stw(3, 11, 0x2F60 + 0xEAC),
        ppc_stw(4, 11, 0x2F60 + 0xEB0),
    ])
    for marker_offset in (0xEB4, 0xEB8, 0xEBC, 0xEC0, 0xEC4, 0xEC8):
        entry_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_words.append(ppc_cmpwi(4, 0))
    entry_skip_parsed_index = len(entry_words)
    entry_words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xEB4),
        (0x01, 0xEB8),
        (0x02, 0xEBC),
        (0x03, 0xEC0),
        (0x04, 0xEC4),
    ):
        entry_words.extend([
            ppc_lbz(10, 4, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    entry_words.extend([
        ppc_lwz(10, 4, 0),
        ppc_stw(10, 11, 0x2F60 + 0xEC8),
    ])
    entry_after_parsed = entry_va + 4 * len(entry_words)
    entry_words[entry_skip_parsed_index] = ppc_beq(
        entry_va + 4 * entry_skip_parsed_index,
        entry_after_parsed,
    )
    entry_words.append(ppc_stdu(1, 1, -0x70))  # original stdu r1,-0x70(r1) at 0x00313c70
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x00313C74))
    write_chunk(0x000, entry_words)

    flag_store_va = BAP_1B_NOTIFY_CAVE_VA + 0xA0
    flag_store_words = prefix(0x0DCD)
    flag_store_words.extend([
        *increment_marker(0xED0),
        ppc_stw(3, 11, 0x2F60 + 0xED4),
        ppc_stw(4, 11, 0x2F60 + 0xED8),
        ppc_stw(9, 11, 0x2F60 + 0xEE4),
    ])
    for marker_offset in (0xEDC, 0xEE0, 0xEE8):
        flag_store_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    flag_store_words.append(ppc_cmpwi(3, 0))
    flag_skip_target_index = len(flag_store_words)
    flag_store_words.append(0)
    flag_store_words.extend([
        ppc_lbzx(10, 3, 8),
        ppc_stw(10, 11, 0x2F60 + 0xEDC),
        ppc_lbz(10, 7, 0),
        ppc_stw(10, 11, 0x2F60 + 0xEE0),
    ])
    flag_after_target = flag_store_va + 4 * len(flag_store_words)
    flag_store_words[flag_skip_target_index] = ppc_beq(
        flag_store_va + 4 * flag_skip_target_index,
        flag_after_target,
    )
    flag_store_words.append(ppc_cmpwi(4, 0))
    flag_skip_parsed_index = len(flag_store_words)
    flag_store_words.append(0)
    flag_store_words.extend([
        ppc_lbz(10, 4, 0),
        ppc_stw(10, 11, 0x2F60 + 0xEE8),
    ])
    flag_after_parsed = flag_store_va + 4 * len(flag_store_words)
    flag_store_words[flag_skip_parsed_index] = ppc_beq(
        flag_store_va + 4 * flag_skip_parsed_index,
        flag_after_parsed,
    )
    flag_store_words.append(ppc_stbx(6, 3, 8))  # original stbx r6,r3,r8 at 0x00313c9c
    flag_store_words.append(ppc_branch(flag_store_va + 4 * len(flag_store_words), 0x00313CA0))
    write_chunk(0x0A0, flag_store_words)

    copy_return_va = BAP_1B_NOTIFY_CAVE_VA + 0x120
    copy_return_words = prefix(0x0DCE)
    copy_return_words.extend([
        *increment_marker(0xEF0),
        ppc_stw(3, 11, 0x2F60 + 0xEF4),
        ppc_lwz(12, 11, 0x2F60 + 0xED4),
        ppc_stw(12, 11, 0x2F60 + 0xEF8),
        ppc_lwz(10, 11, 0x2F60 + 0xED8),
        ppc_stw(10, 11, 0x2F60 + 0xEFC),
    ])
    for marker_offset in (0xF00, 0xF04, 0xF08, 0xF0C, 0xF10, 0xF14, 0xF18):
        copy_return_words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    copy_return_words.append(ppc_cmpwi(12, 0))
    copy_skip_target_index = len(copy_return_words)
    copy_return_words.append(0)
    copy_return_words.extend(ppc_load_imm32(9, 0xFE80))
    for index, marker_offset in enumerate((0xF00, 0xF04, 0xF08, 0xF0C, 0xF10, 0xF14)):
        copy_return_words.extend([
            ppc_lbzx(10, 12, 9),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
        if index != 5:
            copy_return_words.append(ppc_addi(9, 9, 1))
    copy_after_target = copy_return_va + 4 * len(copy_return_words)
    copy_return_words[copy_skip_target_index] = ppc_beq(
        copy_return_va + 4 * copy_skip_target_index,
        copy_after_target,
    )
    copy_return_words.extend([
        ppc_ld(10, 1, 0x80),
        ppc_stw(10, 11, 0x2F60 + 0xF18),
        ppc_ld(0, 1, 0x80),  # original ld r0,0x80(r1) at 0x00313cb0
    ])
    copy_return_words.append(ppc_branch(copy_return_va + 4 * len(copy_return_words), 0x00313CB4))
    write_chunk(0x120, copy_return_words)

    callsite_args_va = BAP_1B_NOTIFY_CAVE_VA + 0x1F0
    callsite_args_words = prefix(0x0DDF)
    callsite_args_words.extend([
        *increment_marker(0xF20),
        ppc_ori(4, 31, 0),  # original ori r4,r31,0 at 0x00305568
        ppc_stw(3, 11, 0x2F60 + 0xF24),
        ppc_stw(4, 11, 0x2F60 + 0xF28),
        ppc_stw(30, 11, 0x2F60 + 0xF2C),
        ppc_stw(31, 11, 0x2F60 + 0xF30),
    ])
    callsite_args_words.append(ppc_branch(callsite_args_va + 4 * len(callsite_args_words), 0x0030556C))
    write_chunk(0x1F0, callsite_args_words)

    return bytes(cave)


def add_bap_1b_account_copy_return_marker() -> bytes:
    cave = bytearray(b"\x00" * BAP_1B_COPY_RETURN_CAVE_SIZE)

    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0DDE),
        ppc_stw(12, 11, 0x2F60),
        ppc_lwz(12, 11, 0x2F60 + 0xF34),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xF34),
        ppc_stw(3, 11, 0x2F60 + 0xF38),
        ppc_stw(29, 11, 0x2F60 + 0xF3C),
        ppc_stw(30, 11, 0x2F60 + 0xF40),
        ppc_stw(31, 11, 0x2F60 + 0xF44),
        ppc_addic(10, 29, 0x640),
        ppc_lbz(12, 10, 0),
        ppc_stw(12, 11, 0x2F60 + 0xF48),
        ppc_cmpwi(30, 0),  # original cmpwi r30,0 at 0x0030555c
    ]
    words.append(ppc_branch(BAP_1B_COPY_RETURN_CAVE_VA + 4 * len(words), 0x00305560))
    marker = ppc_words(*words)
    if len(marker) > len(cave):
        raise RuntimeError("not enough BAP 0x1b account-copy return marker cave space")
    cave[: len(marker)] = marker
    return bytes(cave)


def add_bap_1b_helper_raw_entry_marker() -> bytes:
    cave = bytearray(b"\x00" * BAP_1B_RAW_ENTRY_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP 0x1b raw helper entry marker cave space")
        cave[offset : offset + len(marker)] = marker

    helper_raw_entry_va = BAP_1B_RAW_ENTRY_CAVE_VA
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0DD5),
        ppc_stw(12, 11, 0x2F60),
        ppc_lwz(12, 11, 0x2F60 + 0xF50),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xF50),
        ppc_stw(3, 11, 0x2F60 + 0xF54),
        ppc_stw(1, 11, 0x2F60 + 0xF58),
        ppc_stw(7, 11, 0x2F60 + 0xF5C),
    ]
    for marker_offset in (0xF60, 0xF64, 0xF68, 0xF6C, 0xF70):
        words.extend([
            ppc_li(10, 0),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    words.append(ppc_cmpwi(3, 0))
    skip_arg_index = len(words)
    words.append(0)
    for source_offset, marker_offset in (
        (0x00, 0xF60),
        (0x04, 0xF64),
        (0x08, 0xF68),
        (0x0C, 0xF6C),
    ):
        words.extend([
            ppc_lwz(10, 3, source_offset),
            ppc_stw(10, 11, 0x2F60 + marker_offset),
        ])
    words.extend([
        ppc_lbz(10, 3, 0),
        ppc_stw(10, 11, 0x2F60 + 0xF70),
    ])
    after_arg = helper_raw_entry_va + 4 * len(words)
    words[skip_arg_index] = ppc_beq(
        helper_raw_entry_va + 4 * skip_arg_index,
        after_arg,
    )
    words.append(ppc_mflr(0))  # original mflr r0 at 0x00305510
    words.append(ppc_branch(helper_raw_entry_va + 4 * len(words), 0x00305514))
    write_chunk(0, words)

    notify_call_va = BAP_1B_RAW_ENTRY_CAVE_VA + 0x90
    notify_call_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0DCB),
        ppc_stw(12, 11, 0x2F60),
        ppc_lwz(12, 11, 0x2F60 + 0xE98),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xE98),
        ppc_stw(30, 11, 0x2F60 + 0xE9C),
        ppc_stw(31, 11, 0x2F60 + 0xEA0),
        ppc_stw(29, 11, 0x2F60 + 0xEA4),
        ppc_ori(3, 30, 0),  # original ori r3,r30,0 at 0x00305564
    ]
    notify_call_words.append(ppc_branch(notify_call_va + 4 * len(notify_call_words), 0x00305568))
    write_chunk(0x90, notify_call_words)
    return bytes(cave)


def bap_1b_parser_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP 0x1b parser entry marker",
            va=0x00416288,
            old=ppc_words(ppc_stdu(1, 1, -0x80)),
            new=ppc_words(ppc_branch(0x00416288, BAP_1B_PARSER_CAVE_VA)),
            summary="diagnostic: record direct BAP 0x1b parser entry arguments and payload words",
        ),
        Patch(
            name="BAP 0x1b parser marker cave",
            va=BAP_1B_PARSER_CAVE_VA,
            old=b"\x00" * BAP_1B_PARSER_CAVE_SIZE,
            new=add_bap_1b_parser_markers(),
            summary="diagnostic: direct BAP 0x1b parser and handler-body markers",
        ),
        Patch(
            name="BAP 0x1b notification marker cave",
            va=BAP_1B_NOTIFY_CAVE_VA,
            old=b"\x00" * BAP_1B_NOTIFY_CAVE_SIZE,
            new=add_bap_1b_notification_markers(),
            summary="diagnostic: direct BAP 0x1b profile-notification internals",
        ),
        Patch(
            name="BAP 0x1b account-copy return marker cave",
            va=BAP_1B_COPY_RETURN_CAVE_VA,
            old=b"\x00" * BAP_1B_COPY_RETURN_CAVE_SIZE,
            new=add_bap_1b_account_copy_return_marker(),
            summary="diagnostic: direct BAP 0x1b account-copy return registers",
        ),
        Patch(
            name="BAP 0x1b raw helper entry marker cave",
            va=BAP_1B_RAW_ENTRY_CAVE_VA,
            old=b"\x00" * BAP_1B_RAW_ENTRY_CAVE_SIZE,
            new=add_bap_1b_helper_raw_entry_marker(),
            summary="diagnostic: raw BAP 0x1b helper argument before the helper prologue",
        ),
        Patch(
            name="BAP 0x1b state handler entry marker",
            va=0x0051C560,
            old=ppc_words(ppc_ori(3, 7, 0)),
            new=ppc_words(ppc_branch(0x0051C560, BAP_1B_PARSER_CAVE_VA + 0x90)),
            summary="diagnostic: record direct BAP 0x1b state-handler entry and parsed payload words",
        ),
        Patch(
            name="BAP 0x1b state handler subcall return marker",
            va=0x0051C568,
            old=ppc_words(ppc_li(3, 1)),
            new=ppc_words(ppc_branch(0x0051C568, BAP_1B_PARSER_CAVE_VA + 0x120)),
            summary="diagnostic: record return from the direct BAP 0x1b profile-apply helper",
        ),
        Patch(
            name="BAP 0x1b profile helper raw entry marker",
            va=0x00305510,
            old=ppc_words(ppc_mflr(0)),
            new=ppc_words(ppc_branch(0x00305510, BAP_1B_RAW_ENTRY_CAVE_VA)),
            summary="diagnostic: record raw BAP 0x1b helper argument before the helper prologue",
        ),
        Patch(
            name="BAP 0x1b profile helper entry marker",
            va=0x00305520,
            old=ppc_words(ppc_ori(31, 3, 0)),
            new=ppc_words(ppc_branch(0x00305520, BAP_1B_PARSER_CAVE_VA + 0x150)),
            summary="diagnostic: record entry into the direct BAP 0x1b profile-apply helper",
        ),
        Patch(
            name="BAP 0x1b profile helper account lookup marker",
            va=0x00305528,
            old=ppc_words(ppc_ori(29, 3, 0)),
            new=ppc_words(ppc_branch(0x00305528, BAP_1B_PARSER_CAVE_VA + 0x1D0)),
            summary="diagnostic: record the account manager pointer used by the BAP 0x1b helper",
        ),
        Patch(
            name="BAP 0x1b profile helper profile-target marker",
            va=0x00305540,
            old=ppc_words(ppc_addic(4, 31, 1)),
            new=ppc_words(ppc_branch(0x00305540, BAP_1B_PARSER_CAVE_VA + 0x200)),
            summary="diagnostic: record the profile notification target used by the BAP 0x1b helper",
        ),
        Patch(
            name="BAP 0x1b profile helper account copy marker",
            va=0x00305550,
            old=ppc_words(ppc_addic(3, 29, 0x640)),
            new=ppc_words(ppc_branch(0x00305550, BAP_1B_PARSER_CAVE_VA + 0x230)),
            summary="diagnostic: record the account-manager copy path for the BAP 0x1b helper",
        ),
        Patch(
            name="BAP 0x1b profile helper account copy return marker",
            va=0x0030555C,
            old=ppc_words(ppc_cmpwi(30, 0)),
            new=ppc_words(ppc_branch(0x0030555C, BAP_1B_COPY_RETURN_CAVE_VA)),
            summary="diagnostic: record BAP 0x1b helper registers immediately after the account-manager copy",
        ),
        Patch(
            name="BAP 0x1b profile helper notification marker",
            va=0x00305564,
            old=ppc_words(ppc_ori(3, 30, 0)),
            new=ppc_words(ppc_branch(0x00305564, BAP_1B_RAW_ENTRY_CAVE_VA + 0x90)),
            summary="diagnostic: record the profile notification call path for the BAP 0x1b helper",
        ),
        Patch(
            name="BAP 0x1b profile notification callsite args marker",
            va=0x00305568,
            old=ppc_words(ppc_ori(4, 31, 0)),
            new=ppc_words(ppc_branch(0x00305568, BAP_1B_NOTIFY_CAVE_VA + 0x1F0)),
            summary="diagnostic: record BAP 0x1b notification call arguments immediately before the direct call",
        ),
        Patch(
            name="BAP 0x1b profile notification entry marker",
            va=0x00313C70,
            old=ppc_words(ppc_stdu(1, 1, -0x70)),
            new=ppc_words(ppc_branch(0x00313C70, BAP_1B_NOTIFY_CAVE_VA)),
            summary="diagnostic: record BAP 0x1b profile-notification entry arguments",
        ),
        Patch(
            name="BAP 0x1b profile notification flag-store marker",
            va=0x00313C9C,
            old=ppc_words(ppc_stbx(6, 3, 8)),
            new=ppc_words(ppc_branch(0x00313C9C, BAP_1B_NOTIFY_CAVE_VA + 0xA0)),
            summary="diagnostic: record BAP 0x1b profile-notification target before flag/copy",
        ),
        Patch(
            name="BAP 0x1b profile notification copy-return marker",
            va=0x00313CB0,
            old=ppc_words(ppc_ld(0, 1, 0x80)),
            new=ppc_words(ppc_branch(0x00313CB0, BAP_1B_NOTIFY_CAVE_VA + 0x120)),
            summary="diagnostic: record BAP 0x1b profile-notification target after copy",
        ),
    ]


def add_signon_success_markers() -> bytes:
    cave = bytearray(b"\x00" * SIGNON_SUCCESS_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough SignOn success marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    entry_va = SIGNON_SUCCESS_CAVE_VA
    entry_words = prefix(0x0DE0)
    entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xF00),
        ppc_stw(4, 11, 0x2F60 + 0xF04),
        ppc_li(12, 0),
        ppc_stw(12, 11, 0x2F60 + 0xF08),
        ppc_stw(12, 11, 0x2F60 + 0xF0C),
        ppc_stw(12, 11, 0x2F60 + 0xF10),
        ppc_stw(12, 11, 0x2F60 + 0xF14),
        ppc_cmpwi(4, 0),
    ])
    entry_skip_index = len(entry_words)
    entry_words.append(0)
    entry_words.extend([
        ppc_lwz(12, 4, 0x3C),
        ppc_stw(12, 11, 0x2F60 + 0xF08),
        ppc_lwz(12, 4, 0x248),
        ppc_stw(12, 11, 0x2F60 + 0xF0C),
        ppc_lwz(12, 4, 0x24C),
        ppc_stw(12, 11, 0x2F60 + 0xF10),
        ppc_lbz(12, 4, 0x260),
        ppc_stw(12, 11, 0x2F60 + 0xF14),
    ])
    entry_after_load = entry_va + 4 * len(entry_words)
    entry_words[entry_skip_index] = ppc_beq(
        entry_va + 4 * entry_skip_index,
        entry_after_load,
    )
    entry_words.extend([
        ppc_ori(29, 3, 0),  # original ori r29,r3,0 at 0x0012656c
        ppc_branch(entry_va + 4 * (len(entry_words) + 1), 0x00126570),
    ])
    write_chunk(0x000, entry_words)

    status_va = SIGNON_SUCCESS_CAVE_VA + 0x80
    status_words = prefix(0x0DE1)
    status_words.extend([
        ppc_stw(29, 11, 0x2F60 + 0xF20),
        ppc_stw(27, 11, 0x2F60 + 0xF24),
        ppc_stw(28, 11, 0x2F60 + 0xF28),
        ppc_lwz(12, 29, 0x402C),
        ppc_stw(12, 11, 0x2F60 + 0xF2C),
        ppc_lwz(12, 29, 0x41E4),
        ppc_stw(12, 11, 0x2F60 + 0xF30),
        ppc_lhz(12, 29, 0x41E8),
        ppc_stw(12, 11, 0x2F60 + 0xF34),
        ppc_lwz(12, 29, 0x4034),
        ppc_stw(12, 11, 0x2F60 + 0xF38),
        ppc_addic(3, 28, -2),  # original addic r3,r28,-2 at 0x00126724
    ])
    status_words.append(ppc_branch(status_va + 4 * len(status_words), 0x00126728))
    write_chunk(0x080, status_words)

    return bytes(cave)


def signon_success_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn success-copy entry marker",
            va=0x0012656C,
            old=ppc_words(ppc_ori(29, 3, 0)),
            new=ppc_words(ppc_branch(0x0012656C, SIGNON_SUCCESS_CAVE_VA)),
            summary="diagnostic: record SignOn parsed success payload fields before manager copy",
        ),
        Patch(
            name="SignOn success-copy status marker",
            va=0x00126724,
            old=ppc_words(ppc_addic(3, 28, -2)),
            new=ppc_words(ppc_branch(0x00126724, SIGNON_SUCCESS_CAVE_VA + 0x80)),
            summary="diagnostic: record SignOn manager fields just before publishing status",
        ),
        Patch(
            name="SignOn success-copy marker cave",
            va=SIGNON_SUCCESS_CAVE_VA,
            old=b"\x00" * SIGNON_SUCCESS_CAVE_SIZE,
            new=add_signon_success_markers(),
            summary="diagnostic: narrow SignOn success parser/status markers",
        ),
    ]


def add_signon_pump_markers() -> bytes:
    cave = bytearray(b"\x00" * SIGNON_PUMP_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough SignOn pump marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int, count_offset: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, 0x2F60 + count_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + count_offset),
        ]

    switch_va = SIGNON_PUMP_CAVE_VA
    switch_words = prefix(0x0DE2, 0xF40)
    switch_words.extend([
        ppc_stw(26, 11, 0x2F60 + 0xF44),
        ppc_lwz(12, 26, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0xF48),
        ppc_lwz(12, 26, 0x0C),
        ppc_stw(12, 11, 0x2F60 + 0xF4C),
        ppc_lwz(12, 26, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0xF50),
        ppc_lwz(12, 26, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0xF54),
        ppc_lwz(3, 26, 0x18),  # original lwz r3,0x18(r26) at 0x00b6ba1c
        ppc_stw(3, 11, 0x2F60 + 0xF58),
        ppc_stw(28, 11, 0x2F60 + 0xF5C),
    ])
    switch_words.extend(ppc_load_imm32(12, 0x018A852C))
    switch_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xF60),
        ppc_cmpwi(3, 0),
    ])
    switch_skip_index = len(switch_words)
    switch_words.append(0)
    switch_words.extend([
        ppc_lwz(12, 11, 0x2F60 + 0xF40),
        ppc_stw(12, 11, 0x2F60 + 0xF64),
        ppc_stw(3, 11, 0x2F60 + 0xF68),
        ppc_stw(28, 11, 0x2F60 + 0xF6C),
    ])
    switch_after_nonzero = switch_va + 4 * len(switch_words)
    switch_words[switch_skip_index] = ppc_beq(
        switch_va + 4 * switch_skip_index,
        switch_after_nonzero,
    )
    switch_words.append(ppc_branch(switch_va + 4 * len(switch_words), 0x00B6BA20))
    write_chunk(0x000, switch_words)

    case3_va = SIGNON_PUMP_CAVE_VA + 0x80
    case3_words = prefix(0x0DE3, 0xF70)
    case3_words.extend([
        ppc_stw(26, 11, 0x2F60 + 0xF74),
        ppc_lwz(12, 26, 0x18),
        ppc_stw(12, 11, 0x2F60 + 0xF78),
        ppc_stw(28, 11, 0x2F60 + 0xF7C),
    ])
    case3_words.extend(ppc_load_imm32(12, 0x018A852C))
    case3_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xF80),
        ppc_li(31, 0),  # original li r31,0 at 0x00b6ba48
    ])
    case3_words.append(ppc_branch(case3_va + 4 * len(case3_words), 0x00B6BA4C))
    write_chunk(0x080, case3_words)

    publish_va = SIGNON_PUMP_CAVE_VA + 0x0C0
    publish_words = prefix(0x0DE4, 0xF84)
    publish_words.extend([
        ppc_stw(26, 11, 0x2F60 + 0xF88),
        ppc_stw(3, 11, 0x2F60 + 0xF8C),
        ppc_lwz(12, 26, 0x18),
        ppc_stw(12, 11, 0x2F60 + 0xF90),
        ppc_stw(30, 11, 0x2F60 + 0xF94),
    ])
    publish_words.extend(ppc_load_imm32(12, 0x01A727E8))
    publish_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xF98),
    ])
    publish_words.extend(ppc_load_imm32(12, 0x018A852C))
    publish_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xF9C),
        ppc_cmpwi(3, 0),  # original cmpwi r3,0 at 0x00b6bbbc
    ])
    publish_words.append(ppc_branch(publish_va + 4 * len(publish_words), 0x00B6BBC0))
    write_chunk(0x0C0, publish_words)

    post_switch_va = SIGNON_PUMP_CAVE_VA + 0x140
    post_switch_words = prefix(0x0DE5, 0xFA0)
    post_switch_words.extend([
        ppc_stw(26, 11, 0x2F60 + 0xFA4),
        ppc_lwz(12, 26, 0x18),
        ppc_stw(12, 11, 0x2F60 + 0xFA8),
    ])
    post_switch_words.extend(ppc_load_imm32(12, 0x01A727E8))
    post_switch_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xFAC),
    ])
    post_switch_words.extend(ppc_load_imm32(12, 0x018A852C))
    post_switch_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xFB0),
        ppc_lis(3, 0x01A7),  # original lis r3,0x1a7 at 0x00b6bee4
    ])
    post_switch_words.append(ppc_branch(post_switch_va + 4 * len(post_switch_words), 0x00B6BEE8))
    write_chunk(0x140, post_switch_words)

    listener_call_va = SIGNON_PUMP_CAVE_VA + 0x1A0
    listener_call_words = prefix(0x0DE6, 0xFB4)
    listener_call_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xFB8),
        ppc_stw(31, 11, 0x2F60 + 0xFBC),
        ppc_stw(28, 11, 0x2F60 + 0xFC0),
        ppc_stw(3, 11, 0x2F60 + 0xFC4),
        ppc_stw(4, 11, 0x2F60 + 0xFC8),
        ppc_lwz(12, 30, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xFCC),
        ppc_lwz(12, 30, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0xFD0),
        0x4E9E0421,  # original bdnzctrl at 0x00b6bf50
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xFD4),
    ])
    listener_call_words.extend(ppc_load_imm32(12, 0x01A727E8))
    listener_call_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xFD8),
    ])
    listener_call_words.extend(ppc_load_imm32(12, 0x018A852C))
    listener_call_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xFDC),
    ])
    listener_call_words.append(ppc_branch(listener_call_va + 4 * len(listener_call_words), 0x00B6BF54))
    write_chunk(0x1A0, listener_call_words)

    direct_auth_gate_va = SIGNON_PUMP_CAVE_VA + 0x210
    direct_auth_gate_words = prefix(0x0DE7, 0xFE0)
    direct_auth_gate_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xFE4),
        ppc_stw(31, 11, 0x2F60 + 0xFE8),
        ppc_stw(29, 11, 0x2F60 + 0xFEC),
        ppc_lbz(3, 30, 0x81),  # original lbz r3,0x81(r30) at 0x0032a608
        ppc_stw(3, 11, 0x2F60 + 0xFF0),
        ppc_lwz(12, 30, 0x84),
        ppc_stw(12, 11, 0x2F60 + 0xFF4),
        ppc_lwz(12, 30, 0x90),
        ppc_stw(12, 11, 0x2F60 + 0xFF8),
    ])
    direct_auth_gate_words.append(
        ppc_branch(direct_auth_gate_va + 4 * len(direct_auth_gate_words), 0x0032A60C)
    )
    write_chunk(0x210, direct_auth_gate_words)

    return bytes(cave)


def signon_pump_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn pump switch marker",
            va=0x00B6BA1C,
            old=ppc_words(ppc_lwz(3, 26, 0x18)),
            new=ppc_words(ppc_branch(0x00B6BA1C, SIGNON_PUMP_CAVE_VA)),
            summary="diagnostic: record SignOn pump globals before switching on result code",
        ),
        Patch(
            name="SignOn pump case-3 marker",
            va=0x00B6BA48,
            old=ppc_words(ppc_li(31, 0)),
            new=ppc_words(ppc_branch(0x00B6BA48, SIGNON_PUMP_CAVE_VA + 0x80)),
            summary="diagnostic: record when the SignOn pump reaches authenticated state case 3",
        ),
        Patch(
            name="SignOn pump case-3 publish marker",
            va=0x00B6BBBC,
            old=ppc_words(ppc_cmpwi(3, 0)),
            new=ppc_words(ppc_branch(0x00B6BBBC, SIGNON_PUMP_CAVE_VA + 0x0C0)),
            summary="diagnostic: record immediately after SignOn pump publishes public state 3",
        ),
        Patch(
            name="SignOn pump post-switch marker",
            va=0x00B6BEE4,
            old=ppc_words(ppc_lis(3, 0x01A7)),
            new=ppc_words(ppc_branch(0x00B6BEE4, SIGNON_PUMP_CAVE_VA + 0x140)),
            summary="diagnostic: record SignOn pump state after the result-code switch",
        ),
        Patch(
            name="SignOn pump listener-call marker",
            va=0x00B6BF50,
            old=ppc_words(0x4E9E0421),
            new=ppc_words(ppc_branch(0x00B6BF50, SIGNON_PUMP_CAVE_VA + 0x1A0)),
            summary="diagnostic: record public-state listener callback input and return",
        ),
        Patch(
            name="SignOn direct callback auth-gate marker",
            va=0x0032A608,
            old=ppc_words(ppc_lbz(3, 30, 0x81)),
            new=ppc_words(ppc_branch(0x0032A608, SIGNON_PUMP_CAVE_VA + 0x210)),
            summary="diagnostic: record the direct SignOn callback gate before stage-6 transition",
        ),
        Patch(
            name="SignOn pump marker cave",
            va=SIGNON_PUMP_CAVE_VA,
            old=b"\x00" * SIGNON_PUMP_CAVE_SIZE,
            new=add_signon_pump_markers(),
            summary="diagnostic: narrow SignOn state-machine pump markers",
        ),
    ]


def signon_direct_auth_gate_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn direct auth gate",
            va=0x0032A610,
            old=ppc_words(0x4182000C),
            new=ppc_words(ppc_ori(0, 0, 0)),
            summary="diagnostic: allow SignOn success callback to request stage 6 even when arg+0x81 is clear",
        ),
    ]


def add_signon_stage6_detail_markers() -> bytes:
    cave = bytearray(b"\x00" * SIGNON_STAGE6_DETAIL_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough SignOn stage-6 detail marker cave space")
        if any(cave[offset : offset + len(marker)]):
            raise RuntimeError("overlapping SignOn stage-6 detail marker cave chunk")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int, count_offset: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, 0x2F60 + count_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + count_offset),
        ]

    detail_va = SIGNON_STAGE6_DETAIL_CAVE_VA
    detail_words = prefix(0x0DF3, 0xC00)
    detail_words.extend([
        ppc_stw(29, 11, 0x2F60 + 0xC04),
        ppc_stw(31, 11, 0x2F60 + 0xC08),
        ppc_lwz(12, 1, 0x90),
        ppc_stw(12, 11, 0x2F60 + 0xC0C),
        ppc_lwz(12, 1, 0x94),
        ppc_stw(12, 11, 0x2F60 + 0xC10),
        ppc_lbz(12, 1, 0x98),
        ppc_stw(12, 11, 0x2F60 + 0xC14),
        ppc_lbz(12, 1, 0x99),
        ppc_stw(12, 11, 0x2F60 + 0xC18),
        ppc_lbz(5, 1, 0x9A),  # original lbz r5,0x9a(r1) at 0x00329fe0
        ppc_stw(5, 11, 0x2F60 + 0xC1C),
        ppc_lbz(12, 1, 0x9B),
        ppc_stw(12, 11, 0x2F60 + 0xC20),
        ppc_lwz(12, 1, 0x9C),
        ppc_stw(12, 11, 0x2F60 + 0xC24),
        ppc_lwz(12, 1, 0xA0),
        ppc_stw(12, 11, 0x2F60 + 0xC28),
    ])
    detail_words.extend(ppc_load_imm32(12, 0x01A727E8))
    detail_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xC2C),
    ])
    detail_words.extend(ppc_load_imm32(12, 0x018A852C))
    detail_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xC30),
    ])
    detail_words.append(ppc_branch(detail_va + 4 * len(detail_words), 0x00329FE4))
    write_chunk(0x000, detail_words)

    ready_va = SIGNON_STAGE6_DETAIL_CAVE_VA + 0xA0
    ready_words = prefix(0x0DF4, 0xC40)
    ready_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xC44),
        ppc_stw(3, 11, 0x2F60 + 0xC48),
        ppc_stb(3, 31, 0x81),  # original stb r3,0x81(r31) at 0x0032a098
        ppc_lbz(12, 31, 0x81),
        ppc_stw(12, 11, 0x2F60 + 0xC4C),
        ppc_lwz(12, 31, 0x84),
        ppc_stw(12, 11, 0x2F60 + 0xC50),
        ppc_lwz(12, 31, 0x88),
        ppc_stw(12, 11, 0x2F60 + 0xC54),
        ppc_lwz(12, 31, 0x90),
        ppc_stw(12, 11, 0x2F60 + 0xC58),
    ])
    ready_words.append(ppc_branch(ready_va + 4 * len(ready_words), 0x0032A09C))
    write_chunk(0x0A0, ready_words)

    return bytes(cave)


def signon_stage6_detail_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn stage-6 detail buffer marker",
            va=0x00329FE0,
            old=ppc_words(ppc_lbz(5, 1, 0x9A)),
            new=ppc_words(ppc_branch(0x00329FE0, SIGNON_STAGE6_DETAIL_CAVE_VA)),
            summary="diagnostic: record account-detail buffer bytes before the stage-6 status branch",
        ),
        Patch(
            name="SignOn stage-6 ready flag marker",
            va=0x0032A098,
            old=ppc_words(ppc_stb(3, 31, 0x81)),
            new=ppc_words(ppc_branch(0x0032A098, SIGNON_STAGE6_DETAIL_CAVE_VA + 0xA0)),
            summary="diagnostic: record when account-detail status promotes the stage-6 callback arg",
        ),
        Patch(
            name="SignOn stage-6 detail marker cave",
            va=SIGNON_STAGE6_DETAIL_CAVE_VA,
            old=b"\x00" * SIGNON_STAGE6_DETAIL_CAVE_SIZE,
            new=add_signon_stage6_detail_markers(),
            summary="diagnostic: SignOn account-detail stage-6 markers",
        ),
    ]


def add_signon_detail_parse_markers() -> bytes:
    cave = bytearray(b"\x00" * SIGNON_DETAIL_PARSE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough SignOn detail-parse marker cave space")
        cave[offset : offset + len(marker)] = marker

    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0DF5),
        ppc_stw(12, 11, 0x2F60),
        ppc_lwz(12, 11, 0x2F60 + 0xB00),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xB00),
        ppc_lbz(3, 1, 0x2E8),  # original lbz r3,0x2e8(r1) at 0x001268ec
        ppc_stw(3, 11, 0x2F60 + 0xB04),
        ppc_lwz(12, 1, 0x2EC),
        ppc_stw(12, 11, 0x2F60 + 0xB08),
        ppc_lwz(12, 1, 0x2F0),
        ppc_stw(12, 11, 0x2F60 + 0xB0C),
        ppc_lwz(12, 1, 0x2F4),
        ppc_stw(12, 11, 0x2F60 + 0xB10),
        ppc_lwz(12, 1, 0x2F8),
        ppc_stw(12, 11, 0x2F60 + 0xB14),
        ppc_lwz(12, 1, 0x3F8),
        ppc_stw(12, 11, 0x2F60 + 0xB18),
        ppc_lbz(12, 1, 0x3F8),
        ppc_stw(12, 11, 0x2F60 + 0xB1C),
        ppc_lbz(12, 1, 0x3F9),
        ppc_stw(12, 11, 0x2F60 + 0xB20),
        ppc_lbz(12, 1, 0x3FA),
        ppc_stw(12, 11, 0x2F60 + 0xB24),
        ppc_lbz(12, 1, 0x3FB),
        ppc_stw(12, 11, 0x2F60 + 0xB28),
        ppc_lbz(12, 1, 0x400),
        ppc_stw(12, 11, 0x2F60 + 0xB2C),
        ppc_lwz(12, 1, 0x404),
        ppc_stw(12, 11, 0x2F60 + 0xB30),
    ]
    words.append(ppc_branch(SIGNON_DETAIL_PARSE_CAVE_VA + 4 * len(words), 0x001268F0))
    write_chunk(0x000, words)
    return bytes(cave)


def signon_detail_parse_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn detail parsed-object marker",
            va=0x001268EC,
            old=ppc_words(ppc_lbz(3, 1, 0x2E8)),
            new=ppc_words(ppc_branch(0x001268EC, SIGNON_DETAIL_PARSE_CAVE_VA)),
            summary="diagnostic: record parsed account-detail fields before copying them to globals",
        ),
        Patch(
            name="SignOn detail parse marker cave",
            va=SIGNON_DETAIL_PARSE_CAVE_VA,
            old=b"\x00" * SIGNON_DETAIL_PARSE_CAVE_SIZE,
            new=add_signon_detail_parse_markers(),
            summary="diagnostic: SignOn parsed account-detail object markers",
        ),
    ]


def add_signon_auth_consumer_markers() -> bytes:
    cave = bytearray(b"\x00" * SIGNON_AUTH_CONSUMER_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough SignOn auth-consumer marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int, count_offset: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, 0x2F60 + count_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + count_offset),
        ]

    flag_va = SIGNON_AUTH_CONSUMER_CAVE_VA
    flag_words = prefix(0x0DEC, 0xD00)
    flag_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xD04),
        ppc_stw(31, 11, 0x2F60 + 0xD08),
        ppc_stw(4, 11, 0x2F60 + 0xD0C),
        ppc_lwz(12, 31, 0x1FC),
        ppc_stw(12, 11, 0x2F60 + 0xD10),
        ppc_lwz(12, 31, 0x200),
        ppc_stw(12, 11, 0x2F60 + 0xD14),
        ppc_lwz(12, 31, 0x204),
        ppc_stw(12, 11, 0x2F60 + 0xD18),
        ppc_lwz(12, 1, 0x70),
        ppc_stw(12, 11, 0x2F60 + 0xD3C),
        ppc_stw(3, 11, 0x2F60 + 0xD5C),
        ppc_stb(4, 31, 0x208),  # original stb r4,0x208(r31) at 0x0042ae28
        ppc_lbz(12, 31, 0x208),
        ppc_stw(12, 11, 0x2F60 + 0xD1C),
    ])
    flag_words.append(ppc_branch(flag_va + 4 * len(flag_words), 0x0042AE2C))
    write_chunk(0x000, flag_words)

    final_va = SIGNON_AUTH_CONSUMER_CAVE_VA + 0x60
    final_words = prefix(0x0DED, 0xD20)
    final_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xD24),
        ppc_lwz(12, 31, 0x1FC),
        ppc_stw(12, 11, 0x2F60 + 0xD28),
        ppc_lbz(12, 31, 0x208),
        ppc_stw(12, 11, 0x2F60 + 0xD2C),
        ppc_lwz(12, 31, 0x200),
        ppc_stw(12, 11, 0x2F60 + 0xD30),
        ppc_stw(30, 31, 0x200),  # original stw r30,0x200(r31) at 0x0042ae30
        ppc_lwz(12, 31, 0x200),
        ppc_stw(12, 11, 0x2F60 + 0xD34),
        ppc_lwz(12, 31, 0x204),
        ppc_stw(12, 11, 0x2F60 + 0xD38),
    ])
    final_words.append(ppc_branch(final_va + 4 * len(final_words), 0x0042AE34))
    write_chunk(0x060, final_words)

    tick_va = SIGNON_AUTH_CONSUMER_CAVE_VA + 0xB0
    tick_words = [
        ppc_branch_link(tick_va, 0x0042AAF4),  # original bl at 0x004105a4
    ]
    tick_words.extend(prefix(0x0DEE, 0xD40))
    tick_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xD44),
    ])
    tick_words.extend(ppc_load_imm32(12, 0x01906D00))
    tick_words.extend([
        ppc_lwz(10, 12, 0x1FC),
        ppc_stw(10, 11, 0x2F60 + 0xD48),
        ppc_lbz(10, 12, 0x208),
        ppc_stw(10, 11, 0x2F60 + 0xD4C),
        ppc_lwz(10, 12, 0x200),
        ppc_stw(10, 11, 0x2F60 + 0xD50),
        ppc_lwz(10, 12, 0x204),
        ppc_stw(10, 11, 0x2F60 + 0xD54),
    ])
    tick_words.append(ppc_branch(tick_va + 4 * len(tick_words), 0x004105A8))
    write_chunk(0x0B0, tick_words)

    kickoff_va = SIGNON_AUTH_CONSUMER_CAVE_VA + 0x100
    kickoff_words = prefix(0x0DEF, 0xD60)
    kickoff_words.extend(ppc_load_imm32(12, 0x01906D00))
    kickoff_words.extend([
        ppc_lwz(10, 12, 0x1FC),
        ppc_stw(10, 11, 0x2F60 + 0xD64),
        ppc_lbz(10, 12, 0x208),
        ppc_stw(10, 11, 0x2F60 + 0xD68),
        ppc_lwz(10, 12, 0x200),
        ppc_stw(10, 11, 0x2F60 + 0xD6C),
    ])
    kickoff_words.append(
        ppc_branch_link(kickoff_va + 4 * len(kickoff_words), 0x0042A9B0)
    )  # original bl at 0x004105b0
    kickoff_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xD7C),
    ])
    kickoff_words.extend(ppc_load_imm32(12, 0x01906D00))
    kickoff_words.extend([
        ppc_lwz(10, 12, 0x1FC),
        ppc_stw(10, 11, 0x2F60 + 0xD70),
        ppc_lbz(10, 12, 0x208),
        ppc_stw(10, 11, 0x2F60 + 0xD74),
        ppc_lwz(10, 12, 0x200),
        ppc_stw(10, 11, 0x2F60 + 0xD78),
    ])
    kickoff_words.append(ppc_branch(kickoff_va + 4 * len(kickoff_words), 0x004105B4))
    write_chunk(0x100, kickoff_words)

    request_va = SIGNON_AUTH_CONSUMER_CAVE_VA + 0x180
    request_words = prefix(0x0DF0, 0xD80)
    request_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xD84),
        ppc_stw(4, 11, 0x2F60 + 0xD88),
        ppc_lbz(12, 4, 0x208),
        ppc_stw(12, 11, 0x2F60 + 0xD8C),
        ppc_lwz(12, 4, 0x1FC),
        ppc_stw(12, 11, 0x2F60 + 0xD90),
        ppc_stw(3, 4, 0x1FC),  # original stw r3,0x1fc(r4) at 0x0042aa5c
        ppc_lwz(12, 4, 0x1FC),
        ppc_stw(12, 11, 0x2F60 + 0xD94),
    ])
    request_words.append(ppc_branch(request_va + 4 * len(request_words), 0x0042AA60))
    write_chunk(0x180, request_words)

    start_va = SIGNON_AUTH_CONSUMER_CAVE_VA + 0x1C0
    start_words = prefix(0x0DF1, 0xDA0)
    start_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xDA4),
        ppc_stw(31, 11, 0x2F60 + 0xDA8),
        ppc_lhz(12, 31, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xDAC),
        ppc_lbz(12, 31, 0x208),
        ppc_stw(12, 11, 0x2F60 + 0xDB0),
        ppc_stw(3, 31, 0x1FC),  # original stw r3,0x1fc(r31) at 0x0042aebc
        ppc_lwz(12, 31, 0x1FC),
        ppc_stw(12, 11, 0x2F60 + 0xDB4),
    ])
    start_words.append(ppc_branch(start_va + 4 * len(start_words), 0x0042AEC0))
    write_chunk(0x1C0, start_words)

    reset_va = SIGNON_AUTH_CONSUMER_CAVE_VA + 0x200
    reset_words = prefix(0x0DF2, 0xDB8)
    reset_words.extend([
        ppc_stw(4, 11, 0x2F60 + 0xDBC),
        ppc_lwz(12, 31, 0x1FC),
        ppc_stw(12, 11, 0x2F60 + 0xDC0),
        ppc_lbz(12, 31, 0x208),
        ppc_stw(12, 11, 0x2F60 + 0xDC4),
        ppc_stb(4, 31, 0x208),  # original stb r4,0x208(r31) at 0x0042aad4
        ppc_lbz(12, 31, 0x208),
        ppc_stw(12, 11, 0x2F60 + 0xDC8),
    ])
    reset_words.append(ppc_branch(reset_va + 4 * len(reset_words), 0x0042AAD8))
    write_chunk(0x200, reset_words)

    return bytes(cave)


def signon_auth_consumer_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn auth listener ready-flag marker",
            va=0x0042AE28,
            old=ppc_words(ppc_stb(4, 31, 0x208)),
            new=ppc_words(ppc_branch(0x0042AE28, SIGNON_AUTH_CONSUMER_CAVE_VA)),
            summary="diagnostic: record the SignOn listener auth-ready flag assignment",
        ),
        Patch(
            name="SignOn auth listener final-state marker",
            va=0x0042AE30,
            old=ppc_words(ppc_stw(30, 31, 0x200)),
            new=ppc_words(ppc_branch(0x0042AE30, SIGNON_AUTH_CONSUMER_CAVE_VA + 0x60)),
            summary="diagnostic: record final SignOn listener auth state and public-state mirror",
        ),
        Patch(
            name="SignOn auth tick gate marker",
            va=0x004105A4,
            old=ppc_words(ppc_branch_link(0x004105A4, 0x0042AAF4)),
            new=ppc_words(ppc_branch(0x004105A4, SIGNON_AUTH_CONSUMER_CAVE_VA + 0xB0)),
            summary="diagnostic: record the periodic auth kickoff readiness check",
        ),
        Patch(
            name="SignOn auth kickoff call marker",
            va=0x004105B0,
            old=ppc_words(ppc_branch_link(0x004105B0, 0x0042A9B0)),
            new=ppc_words(ppc_branch(0x004105B0, SIGNON_AUTH_CONSUMER_CAVE_VA + 0x100)),
            summary="diagnostic: record gated entry to the auth kickoff function",
        ),
        Patch(
            name="SignOn auth kickoff request-result marker",
            va=0x0042AA5C,
            old=ppc_words(ppc_stw(3, 4, 0x1FC)),
            new=ppc_words(ppc_branch(0x0042AA5C, SIGNON_AUTH_CONSUMER_CAVE_VA + 0x180)),
            summary="diagnostic: record auth kickoff request result before storing the auth state",
        ),
        Patch(
            name="SignOn auth reset ready-flag marker",
            va=0x0042AAD4,
            old=ppc_words(ppc_stb(4, 31, 0x208)),
            new=ppc_words(ppc_branch(0x0042AAD4, SIGNON_AUTH_CONSUMER_CAVE_VA + 0x200)),
            summary="diagnostic: record auth consumer reset clearing the ready flag",
        ),
        Patch(
            name="SignOn auth start state marker",
            va=0x0042AEBC,
            old=ppc_words(ppc_stw(3, 31, 0x1FC)),
            new=ppc_words(ppc_branch(0x0042AEBC, SIGNON_AUTH_CONSUMER_CAVE_VA + 0x1C0)),
            summary="diagnostic: record the auth-start function when it advances to state 2",
        ),
        Patch(
            name="SignOn auth consumer marker cave",
            va=SIGNON_AUTH_CONSUMER_CAVE_VA,
            old=b"\x00" * SIGNON_AUTH_CONSUMER_CAVE_SIZE,
            new=add_signon_auth_consumer_markers(),
            summary="diagnostic: SignOn auth listener/tick/kickoff markers",
        ),
    ]


def add_signon_auth_machine_markers() -> bytes:
    cave = bytearray(b"\x00" * SIGNON_AUTH_MACHINE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough SignOn auth-machine marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int, count_offset: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, 0x2F60 + count_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + count_offset),
        ]

    state2_va = SIGNON_AUTH_MACHINE_CAVE_VA
    state2_words = prefix(0x0DA4, 0xA00)
    state2_words.extend([
        ppc_stw(22, 11, 0x2F60 + 0xA04),
        ppc_stw(3, 11, 0x2F60 + 0xA08),
        ppc_lwz(12, 22, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xA0C),
        ppc_cmpwi(3, 700),  # original cmpwi r3,700 at 0x0042d054
    ])
    state2_words.append(ppc_branch(state2_va + 4 * len(state2_words), 0x0042D058))
    write_chunk(0x000, state2_words)

    state3_va = SIGNON_AUTH_MACHINE_CAVE_VA + 0x40
    state3_words = prefix(0x0DA5, 0xA20)
    state3_words.extend([
        ppc_stw(22, 11, 0x2F60 + 0xA24),
        ppc_stw(3, 11, 0x2F60 + 0xA28),
        ppc_lwz(12, 22, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xA2C),
        ppc_cmpwi(3, 700),  # original cmpwi r3,700 at 0x0042d0dc
    ])
    state3_words.append(ppc_branch(state3_va + 4 * len(state3_words), 0x0042D0E0))
    write_chunk(0x040, state3_words)

    stage11_auth_gate_va = SIGNON_AUTH_MACHINE_CAVE_VA + 0x80
    stage11_auth_gate_words = [
        ppc_branch_link(stage11_auth_gate_va, 0x0042AB04),  # original bl at 0x0032c894
    ]
    stage11_auth_gate_words.extend(prefix(0x0DA6, 0xA60))
    stage11_auth_gate_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xA64),
        ppc_stw(3, 11, 0x2F60 + 0xA68),
        ppc_lwz(12, 31, 0x38),
        ppc_stw(12, 11, 0x2F60 + 0xA6C),
        ppc_lbz(12, 31, 0x48),
        ppc_stw(12, 11, 0x2F60 + 0xA70),
    ])
    stage11_auth_gate_words.append(
        ppc_branch(stage11_auth_gate_va + 4 * len(stage11_auth_gate_words), 0x0032C898)
    )
    write_chunk(0x080, stage11_auth_gate_words)

    stage11_done_gate_va = SIGNON_AUTH_MACHINE_CAVE_VA + 0x0B0
    stage11_done_gate_words = [
        ppc_branch_link(stage11_done_gate_va, 0x0042AB20),  # original bl at 0x0032c8a0
    ]
    stage11_done_gate_words.extend(prefix(0x0DA7, 0xA30))
    stage11_done_gate_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xA34),
        ppc_stw(3, 11, 0x2F60 + 0xA38),
        ppc_lwz(12, 31, 0x38),
        ppc_stw(12, 11, 0x2F60 + 0xA3C),
        ppc_lbz(12, 31, 0x48),
        ppc_stw(12, 11, 0x2F60 + 0xA40),
    ])
    stage11_done_gate_words.append(
        ppc_branch(stage11_done_gate_va + 4 * len(stage11_done_gate_words), 0x0032C8A4)
    )
    write_chunk(0x0B0, stage11_done_gate_words)

    entry_va = SIGNON_AUTH_MACHINE_CAVE_VA + 0xE0
    entry_words = prefix(0x0DA0, 0xA80)
    entry_words.extend([
        ppc_stw(22, 11, 0x2F60 + 0xA84),
        ppc_stw(3, 11, 0x2F60 + 0xA88),
        ppc_lwz(27, 22, 0x00),  # original lwz r27,0(r22) at 0x0042cb0c
        ppc_stw(27, 11, 0x2F60 + 0xA8C),
        ppc_lwz(12, 22, 0x49C),
        ppc_stw(12, 11, 0x2F60 + 0xA90),
        ppc_lwz(12, 22, 0x4A0),
        ppc_stw(12, 11, 0x2F60 + 0xA94),
        ppc_lwz(12, 22, 0x4A4),
        ppc_stw(12, 11, 0x2F60 + 0xA98),
    ])
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x0042CB10))
    write_chunk(0x0E0, entry_words)

    state0_va = SIGNON_AUTH_MACHINE_CAVE_VA + 0x130
    state0_words = prefix(0x0DA1, 0xAA0)
    state0_words.extend([
        ppc_stw(22, 11, 0x2F60 + 0xAA4),
        ppc_lwz(12, 22, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xAA8),
        ppc_stw(30, 11, 0x2F60 + 0xAAC),
        ppc_stw(28, 11, 0x2F60 + 0xAB0),
        ppc_lwz(12, 22, 0x49C),
        ppc_stw(12, 11, 0x2F60 + 0xAB4),
        ppc_lwz(12, 22, 0x4A0),
        ppc_stw(12, 11, 0x2F60 + 0xAB8),
        ppc_lwz(12, 22, 0x4A4),
        ppc_stw(12, 11, 0x2F60 + 0xABC),
        ppc_ori(3, 28, 0),  # original ori r3,r28,0 at 0x0042cb60
    ])
    state0_words.append(ppc_branch(state0_va + 4 * len(state0_words), 0x0042CB64))
    write_chunk(0x130, state0_words)

    construct_va = SIGNON_AUTH_MACHINE_CAVE_VA + 0x190
    construct_words = prefix(0x0DA2, 0xAC0)
    construct_words.extend([
        ppc_stw(22, 11, 0x2F60 + 0xAC4),
        ppc_stw(31, 11, 0x2F60 + 0xAC8),
        ppc_stw(3, 11, 0x2F60 + 0xACC),
        ppc_lwz(12, 22, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xAD0),
        ppc_ori(30, 31, 0),  # original ori r30,r31,0 at 0x0042cc10
    ])
    construct_words.append(ppc_branch(construct_va + 4 * len(construct_words), 0x0042CC14))
    write_chunk(0x190, construct_words)

    stage11_va = SIGNON_AUTH_MACHINE_CAVE_VA + 0x1D0
    stage11_words = [
        ppc_branch_link(stage11_va, 0x003224DC),  # original bl at 0x0032c844
    ]
    stage11_words.extend(prefix(0x0DA3, 0xAE0))
    stage11_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xAE4),
        ppc_lwz(12, 31, 0x34),
        ppc_stw(12, 11, 0x2F60 + 0xAE8),
        ppc_lwz(12, 31, 0x38),
        ppc_stw(12, 11, 0x2F60 + 0xAF0),
        ppc_stw(3, 11, 0x2F60 + 0xAEC),
        ppc_lwz(12, 31, 0x3C),
        ppc_stw(12, 11, 0x2F60 + 0xAF4),
        ppc_lbz(12, 31, 0x48),
        ppc_stw(12, 11, 0x2F60 + 0xAF8),
    ])
    stage11_words.append(ppc_branch(stage11_va + 4 * len(stage11_words), 0x0032C848))
    write_chunk(0x1D0, stage11_words)

    return bytes(cave)


def signon_auth_machine_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn bdAuth state2 result marker",
            va=0x0042D054,
            old=ppc_words(ppc_cmpwi(3, 700)),
            new=ppc_words(ppc_branch(0x0042D054, SIGNON_AUTH_MACHINE_CAVE_VA)),
            summary="diagnostic: record bdAuth state-2 HTTP result before success comparison",
        ),
        Patch(
            name="SignOn bdAuth state3 result marker",
            va=0x0042D0DC,
            old=ppc_words(ppc_cmpwi(3, 700)),
            new=ppc_words(ppc_branch(0x0042D0DC, SIGNON_AUTH_MACHINE_CAVE_VA + 0x40)),
            summary="diagnostic: record bdAuth state-3 completion result before success comparison",
        ),
        Patch(
            name="bootflow stage11 auth-gate marker",
            va=0x0032C894,
            old=ppc_words(ppc_branch_link(0x0032C894, 0x0042AB04)),
            new=ppc_words(ppc_branch(0x0032C894, SIGNON_AUTH_MACHINE_CAVE_VA + 0x80)),
            summary="diagnostic: record stage-11 auth-ready gate result before auth progress checks",
        ),
        Patch(
            name="bootflow stage11 auth-done marker",
            va=0x0032C8A0,
            old=ppc_words(ppc_branch_link(0x0032C8A0, 0x0042AB20)),
            new=ppc_words(ppc_branch(0x0032C8A0, SIGNON_AUTH_MACHINE_CAVE_VA + 0xB0)),
            summary="diagnostic: record the stage-11 auth-complete gate result",
        ),
        Patch(
            name="SignOn bdAuth tick entry marker",
            va=0x0042CB0C,
            old=ppc_words(ppc_lwz(27, 22, 0x00)),
            new=ppc_words(ppc_branch(0x0042CB0C, SIGNON_AUTH_MACHINE_CAVE_VA + 0xE0)),
            summary="diagnostic: record whether the bdAuth state machine is being ticked",
        ),
        Patch(
            name="SignOn bdAuth state0 entry marker",
            va=0x0042CB60,
            old=ppc_words(ppc_ori(3, 28, 0)),
            new=ppc_words(ppc_branch(0x0042CB60, SIGNON_AUTH_MACHINE_CAVE_VA + 0x130)),
            summary="diagnostic: record state-0 entry before constructing the bdAuth request",
        ),
        Patch(
            name="SignOn bdAuth construct return marker",
            va=0x0042CC10,
            old=ppc_words(ppc_ori(30, 31, 0)),
            new=ppc_words(ppc_branch(0x0042CC10, SIGNON_AUTH_MACHINE_CAVE_VA + 0x190)),
            summary="diagnostic: record that the bdAuth request object was constructed",
        ),
        Patch(
            name="bootflow stage11 tick helper marker",
            va=0x0032C844,
            old=ppc_words(ppc_branch_link(0x0032C844, 0x003224DC)),
            new=ppc_words(ppc_branch(0x0032C844, SIGNON_AUTH_MACHINE_CAVE_VA + 0x1D0)),
            summary="diagnostic: record the active stage-11 tick helper and object state",
        ),
        Patch(
            name="SignOn bdAuth machine marker cave",
            va=SIGNON_AUTH_MACHINE_CAVE_VA,
            old=b"\x00" * SIGNON_AUTH_MACHINE_CAVE_SIZE,
            new=add_signon_auth_machine_markers(),
            summary="diagnostic: bdAuth state-machine and bootflow stage-11 markers",
        ),
    ]


def add_signon_public_flag_gate_markers() -> bytes:
    cave = bytearray(b"\x00" * SIGNON_PUBLIC_FLAG_GATE_CAVE_SIZE)
    words: list[int] = []
    labels: dict[str, int] = {}
    fixups: list[tuple[int, int, str, str]] = []

    def current_va() -> int:
        return SIGNON_PUBLIC_FLAG_GATE_CAVE_VA + 4 * len(words)

    def emit(word: int) -> None:
        words.append(word)

    def label(name: str) -> None:
        labels[name] = current_va()

    def branch(kind: str, target: str) -> None:
        src = current_va()
        words.append(0)
        fixups.append((len(words) - 1, src, kind, target))

    emit(ppc_lis(11, 0x01A7))
    emit(ppc_li(12, 0x0DF3))
    emit(ppc_stw(12, 11, 0x2F60))
    emit(ppc_lwz(12, 11, 0x2F60 + 0xB40))
    emit(ppc_addi(12, 12, 1))
    emit(ppc_stw(12, 11, 0x2F60 + 0xB40))
    emit(ppc_stw(3, 11, 0x2F60 + 0xB44))
    emit(ppc_lis(4, 0x01A7))
    emit(ppc_lwz(5, 4, 0x265C))
    emit(ppc_stw(5, 11, 0x2F60 + 0xB48))
    emit(ppc_lwz(6, 4, 0x2660))
    emit(ppc_stw(6, 11, 0x2F60 + 0xB4C))
    emit(ppc_lwz(7, 4, 0x27E8))
    emit(ppc_stw(7, 11, 0x2F60 + 0xB50))
    emit(ppc_lwz(8, 4, 0x2840))
    emit(ppc_stw(8, 11, 0x2F60 + 0xB54))
    emit(ppc_lwz(9, 4, 0x2968))
    emit(ppc_stw(9, 11, 0x2F60 + 0xB58))
    emit(ppc_li(10, 0))
    emit(ppc_li(12, 0))

    emit(ppc_cmpwi(5, 0))
    branch("beq", "active_ok")
    emit(ppc_li(12, 1))
    branch("b", "finish")

    label("active_ok")
    emit(ppc_cmpwi(6, 0))
    branch("beq", "target_ok")
    emit(ppc_li(12, 2))
    branch("b", "finish")

    label("target_ok")
    emit(ppc_cmpwi(7, 3))
    branch("bne", "not_public3")
    emit(ppc_li(12, 3))
    branch("b", "use_flags")

    label("not_public3")
    emit(ppc_cmpwi(7, 2))
    branch("beq", "public2")
    emit(ppc_li(12, 6))
    branch("b", "finish")

    label("public2")
    emit(ppc_cmpwi(8, 2))
    branch("bne", "not_deadline2")
    emit(ppc_li(12, 4))
    branch("b", "use_flags")

    label("not_deadline2")
    emit(ppc_cmpwi(8, 4))
    branch("bne", "deadline_other")
    emit(ppc_li(12, 5))
    branch("b", "use_flags")

    label("deadline_other")
    emit(ppc_li(12, 7))
    branch("b", "finish")

    label("use_flags")
    emit(ppc_ori(10, 9, 0))

    label("finish")
    emit(ppc_stw(10, 11, 0x2F60 + 0xB5C))
    emit(ppc_stw(12, 11, 0x2F60 + 0xB60))
    emit(ppc_stw(10, 3, 0))
    emit(0x4E800020)  # blr

    for index, src, kind, target in fixups:
        dst = labels[target]
        if kind == "b":
            words[index] = ppc_branch(src, dst)
        elif kind == "beq":
            words[index] = ppc_beq(src, dst)
        elif kind == "bne":
            words[index] = ppc_bne(src, dst)
        else:  # pragma: no cover - defensive guard for future edits
            raise ValueError(f"unknown branch kind {kind!r}")

    marker = ppc_words(*words)
    if len(marker) > len(cave):
        raise RuntimeError("not enough SignOn public-flag gate marker cave space")
    cave[: len(marker)] = marker
    return bytes(cave)


def signon_public_flag_gate_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="SignOn public-flag gate marker",
            va=0x00B6C5EC,
            old=ppc_words(ppc_lis(4, 0x01A7)),
            new=ppc_words(ppc_branch(0x00B6C5EC, SIGNON_PUBLIC_FLAG_GATE_CAVE_VA)),
            summary="diagnostic: record SignOn public-flag gate inputs and returned flags",
        ),
        Patch(
            name="SignOn public-flag gate marker cave",
            va=SIGNON_PUBLIC_FLAG_GATE_CAVE_VA,
            old=b"\x00" * SIGNON_PUBLIC_FLAG_GATE_CAVE_SIZE,
            new=add_signon_public_flag_gate_markers(),
            summary="diagnostic: SignOn public-flag gate marker trampoline",
        ),
    ]


def add_bootflow_transition_markers() -> bytes:
    cave = bytearray(b"\x00" * BOOTFLOW_TRANSITION_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough bootflow transition marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int, count_offset: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, 0x2F60 + count_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + count_offset),
        ]

    entry_va = BOOTFLOW_TRANSITION_CAVE_VA
    entry_words = prefix(0x0DE8, 0xE00)
    entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xE04),
        ppc_lwz(12, 1, 0x94),
        ppc_stw(12, 11, 0x2F60 + 0xE08),
        ppc_cmpwi(3, 6),
    ])
    entry_skip_stage6_index = len(entry_words)
    entry_words.append(0)
    entry_words.extend([
        ppc_lwz(12, 11, 0x2F60 + 0xE84),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xE84),
        ppc_stw(3, 11, 0x2F60 + 0xE88),
        ppc_lwz(12, 1, 0x94),
        ppc_stw(12, 11, 0x2F60 + 0xE8C),
    ])
    entry_stage6_after = entry_va + 4 * len(entry_words)
    entry_words[entry_skip_stage6_index] = ppc_bne(
        entry_va + 4 * entry_skip_stage6_index,
        entry_stage6_after,
    )
    entry_words.extend([
        ppc_ori(31, 3, 0),  # original ori r31,r3,0 at 0x00322490
    ])
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x00322494))
    write_chunk(0x000, entry_words)

    gate_va = BOOTFLOW_TRANSITION_CAVE_VA + 0x80
    gate_words = prefix(0x0DE9, 0xE10)
    gate_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xE14),
        ppc_stw(31, 11, 0x2F60 + 0xE18),
        ppc_lwz(12, 30, 0x80),
        ppc_stw(12, 11, 0x2F60 + 0xE20),
    ])
    gate_words.extend(ppc_load_imm32(12, 0x018EA5F4))
    gate_words.extend([
        ppc_lwz(12, 12, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xE24),
        ppc_lwz(3, 30, 0x84),  # original lwz r3,0x84(r30) at 0x00322230
        ppc_stw(3, 11, 0x2F60 + 0xE1C),
    ])
    gate_words.append(ppc_cmpwi(31, 6))
    gate_skip_stage6_index = len(gate_words)
    gate_words.append(0)
    gate_words.extend([
        ppc_lwz(12, 11, 0x2F60 + 0xE70),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xE70),
        ppc_stw(30, 11, 0x2F60 + 0xE74),
        ppc_stw(31, 11, 0x2F60 + 0xE78),
        ppc_stw(3, 11, 0x2F60 + 0xE7C),
        ppc_lwz(12, 30, 0x80),
        ppc_stw(12, 11, 0x2F60 + 0xE80),
    ])
    gate_stage6_after = gate_va + 4 * len(gate_words)
    gate_words[gate_skip_stage6_index] = ppc_bne(
        gate_va + 4 * gate_skip_stage6_index,
        gate_stage6_after,
    )
    gate_words.append(ppc_branch(gate_va + 4 * len(gate_words), 0x00322234))
    write_chunk(0x080, gate_words)

    map_va = BOOTFLOW_TRANSITION_CAVE_VA + 0x100
    map_words = prefix(0x0DEA, 0xE30)
    map_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xE34),
        ppc_stw(31, 11, 0x2F60 + 0xE38),
        ppc_stw(28, 11, 0x2F60 + 0xE3C),
        ppc_stw(29, 11, 0x2F60 + 0xE48),
        ppc_lwz(12, 30, 0x80),
        ppc_stw(12, 11, 0x2F60 + 0xE40),
        ppc_lwz(12, 30, 0x84),
        ppc_stw(12, 11, 0x2F60 + 0xE44),
        ppc_ori(3, 28, 0),  # original ori r3,r28,0 at 0x003222bc
    ])
    map_words.append(ppc_cmpwi(31, 6))
    map_skip_stage6_index = len(map_words)
    map_words.append(0)
    map_words.extend([
        ppc_lwz(12, 11, 0x2F60 + 0xE90),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xE90),
        ppc_stw(30, 11, 0x2F60 + 0xE94),
        ppc_stw(31, 11, 0x2F60 + 0xE98),
        ppc_stw(28, 11, 0x2F60 + 0xE9C),
        ppc_lwz(12, 30, 0x80),
        ppc_stw(12, 11, 0x2F60 + 0xEA0),
        ppc_lwz(12, 30, 0x84),
        ppc_stw(12, 11, 0x2F60 + 0xEA4),
        ppc_stw(29, 11, 0x2F60 + 0xEA8),
    ])
    map_stage6_after = map_va + 4 * len(map_words)
    map_words[map_skip_stage6_index] = ppc_bne(
        map_va + 4 * map_skip_stage6_index,
        map_stage6_after,
    )
    map_words.append(ppc_branch(map_va + 4 * len(map_words), 0x003222C0))
    write_chunk(0x100, map_words)

    final_va = BOOTFLOW_TRANSITION_CAVE_VA + 0x180
    final_words = prefix(0x0DEB, 0xE50)
    final_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xE54),
        ppc_stw(31, 11, 0x2F60 + 0xE58),
        ppc_stw(28, 11, 0x2F60 + 0xE5C),
        ppc_stw(30, 11, 0x2F60 + 0xE60),
        ppc_lwz(12, 30, 0x80),
        ppc_stw(12, 11, 0x2F60 + 0xE68),
        ppc_lwz(12, 30, 0x84),
        ppc_stw(12, 11, 0x2F60 + 0xE6C),
    ])
    final_words.append(ppc_cmpwi(31, 6))
    final_skip_stage6_index = len(final_words)
    final_words.append(0)
    final_words.extend([
        ppc_lwz(12, 11, 0x2F60 + 0xEB0),
        ppc_addi(12, 12, 1),
        ppc_stw(12, 11, 0x2F60 + 0xEB0),
        ppc_stw(3, 11, 0x2F60 + 0xEB4),
        ppc_stw(31, 11, 0x2F60 + 0xEB8),
        ppc_stw(28, 11, 0x2F60 + 0xEBC),
        ppc_stw(30, 11, 0x2F60 + 0xEC0),
        ppc_lwz(12, 30, 0x80),
        ppc_stw(12, 11, 0x2F60 + 0xEC4),
        ppc_lwz(12, 30, 0x84),
        ppc_stw(12, 11, 0x2F60 + 0xEC8),
    ])
    final_stage6_after = final_va + 4 * len(final_words)
    final_words[final_skip_stage6_index] = ppc_bne(
        final_va + 4 * final_skip_stage6_index,
        final_stage6_after,
    )
    final_words.extend([
        ppc_branch_link(final_va + 4 * len(final_words), 0x00325B18),  # original bl at 0x00322474
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xE64),
    ])
    final_words.append(ppc_cmpwi(31, 6))
    final_skip_stage6_return_index = len(final_words)
    final_words.append(0)
    final_words.append(ppc_stw(3, 11, 0x2F60 + 0xECC))
    final_stage6_return_after = final_va + 4 * len(final_words)
    final_words[final_skip_stage6_return_index] = ppc_bne(
        final_va + 4 * final_skip_stage6_return_index,
        final_stage6_return_after,
    )
    final_words.append(ppc_branch(final_va + 4 * len(final_words), 0x00322478))
    write_chunk(0x180, final_words)

    return bytes(cave)


def bootflow_transition_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="bootflow request wrapper marker",
            va=0x00322490,
            old=ppc_words(ppc_ori(31, 3, 0)),
            new=ppc_words(ppc_branch(0x00322490, BOOTFLOW_TRANSITION_CAVE_VA)),
            summary="diagnostic: record stage requests entering the bootflow transition wrapper",
        ),
        Patch(
            name="bootflow transition current-stage marker",
            va=0x00322230,
            old=ppc_words(ppc_lwz(3, 30, 0x84)),
            new=ppc_words(ppc_branch(0x00322230, BOOTFLOW_TRANSITION_CAVE_VA + 0x80)),
            summary="diagnostic: record bootflow manager current/requested stage before the no-op gate",
        ),
        Patch(
            name="bootflow transition mapped-group marker",
            va=0x003222BC,
            old=ppc_words(ppc_ori(3, 28, 0)),
            new=ppc_words(ppc_branch(0x003222BC, BOOTFLOW_TRANSITION_CAVE_VA + 0x100)),
            summary="diagnostic: record the requested-stage to bootflow-group mapping",
        ),
        Patch(
            name="bootflow transition progress-code marker",
            va=0x00322474,
            old=ppc_words(ppc_branch_link(0x00322474, 0x00325B18)),
            new=ppc_words(ppc_branch(0x00322474, BOOTFLOW_TRANSITION_CAVE_VA + 0x180)),
            summary="diagnostic: record the final progress code published for a bootflow transition",
        ),
        Patch(
            name="bootflow transition marker cave",
            va=BOOTFLOW_TRANSITION_CAVE_VA,
            old=b"\x00" * BOOTFLOW_TRANSITION_CAVE_SIZE,
            new=add_bootflow_transition_markers(),
            summary="diagnostic: narrow bootflow transition helper markers",
        ),
    ]


def add_bap_world_goal_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_WORLD_GOAL_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP world-goal marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    decode_va = BAP_WORLD_GOAL_CAVE_VA
    decode_words = prefix(0x0DA0)
    decode_words.extend([
        ppc_stw(30, 11, 0x2F60 + 0xB0C),
        ppc_stw(31, 11, 0x2F60 + 0xB10),
        ppc_stw(3, 11, 0x2F60 + 0xB14),
        ppc_stb(3, 30, 0x08),  # original stb r3,8(r30) at 0x008129e0
        ppc_lwz(12, 30, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xB18),
        ppc_lwz(12, 30, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0xB1C),
        ppc_lbz(12, 30, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0xB20),
    ])
    decode_words.append(ppc_branch(decode_va + 4 * len(decode_words), 0x008129E4))
    write_chunk(0x000, decode_words)

    current_va = BAP_WORLD_GOAL_CAVE_VA + 0x70
    current_words = prefix(0x0DA1)
    current_words.extend([
        ppc_stw(29, 11, 0x2F60 + 0xB24),
        ppc_lwz(12, 29, 0xD4),
        ppc_stw(12, 11, 0x2F60 + 0xB28),
        ppc_lwz(12, 29, 0xD8),
        ppc_stw(12, 11, 0x2F60 + 0xB2C),
        ppc_lbz(12, 29, 0xDC),
        ppc_stw(12, 11, 0x2F60 + 0xB30),
        ppc_branch_link(current_va + 4 * 10, 0x0080F9E0),
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xB34),
    ])
    current_words.append(ppc_branch(current_va + 4 * len(current_words), 0x00812A74))
    write_chunk(0x070, current_words)

    next_va = BAP_WORLD_GOAL_CAVE_VA + 0xE0
    next_words = prefix(0x0DA2)
    next_words.extend([
        ppc_stw(29, 11, 0x2F60 + 0xB38),
        ppc_lwz(12, 29, 0xE0),
        ppc_stw(12, 11, 0x2F60 + 0xB3C),
        ppc_lwz(12, 29, 0xE4),
        ppc_stw(12, 11, 0x2F60 + 0xB40),
        ppc_lbz(12, 29, 0xE8),
        ppc_stw(12, 11, 0x2F60 + 0xB44),
        ppc_branch_link(next_va + 4 * 10, 0x0080FAD8),
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0xB48),
    ])
    next_words.append(ppc_branch(next_va + 4 * len(next_words), 0x00812AE4))
    write_chunk(0x0E0, next_words)

    return bytes(cave)


def bap_world_goal_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP world-controller-goal-data decode marker",
            va=0x008129E0,
            old=ppc_words(ppc_stb(3, 30, 0x08)),
            new=ppc_words(ppc_branch(0x008129E0, BAP_WORLD_GOAL_CAVE_VA)),
            summary="diagnostic: record decoded world-controller-goal-data fields",
        ),
        Patch(
            name="BAP world-controller-goal-data current callback marker",
            va=0x00812A70,
            old=ppc_words(ppc_branch_link(0x00812A70, 0x0080F9E0)),
            new=ppc_words(ppc_branch(0x00812A70, BAP_WORLD_GOAL_CAVE_VA + 0x70)),
            summary="diagnostic: record current-state apply callback for world-controller-goal-data",
        ),
        Patch(
            name="BAP world-controller-goal-data pending callback marker",
            va=0x00812AE0,
            old=ppc_words(ppc_branch_link(0x00812AE0, 0x0080FAD8)),
            new=ppc_words(ppc_branch(0x00812AE0, BAP_WORLD_GOAL_CAVE_VA + 0xE0)),
            summary="diagnostic: record pending-state apply callback for world-controller-goal-data",
        ),
        Patch(
            name="BAP world-controller-goal-data marker cave",
            va=BAP_WORLD_GOAL_CAVE_VA,
            old=b"\x00" * BAP_WORLD_GOAL_CAVE_SIZE,
            new=add_bap_world_goal_markers(),
            summary="diagnostic: world-controller-goal-data decode/apply markers",
        ),
    ]


def add_bap_event_queue_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_EVENT_QUEUE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP event-queue marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    submit_entry_va = BAP_EVENT_QUEUE_CAVE_VA
    submit_entry_words = prefix(0x0D80)
    submit_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xA00),
        ppc_lbz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xA04),
    ])
    for source_offset, marker_offset in (
        (0x04, 0xA08),
        (0x08, 0xA0C),
        (0x0C, 0xA10),
    ):
        submit_entry_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    submit_entry_words.extend([
        ppc_mflr(0),  # original mflr r0 at 0x001e3510
        ppc_branch(submit_entry_va + 4 * (len(submit_entry_words) + 1), 0x001E3514),
    ])
    write_chunk(0x000, submit_entry_words)

    poll_entry_va = BAP_EVENT_QUEUE_CAVE_VA + 0x80
    poll_entry_words = prefix(0x0D81)
    poll_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xA20),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xA24),
        (0x04, 0xA28),
        (0x08, 0xA2C),
        (0x0C, 0xA30),
        (0x10, 0xA34),
        (0x14, 0xA38),
    ):
        poll_entry_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    poll_entry_words.extend([
        ppc_mflr(0),  # original mflr r0 at 0x001e3620
        ppc_branch(poll_entry_va + 4 * (len(poll_entry_words) + 1), 0x001E3624),
    ])
    write_chunk(0x080, poll_entry_words)

    return bytes(cave)


def bap_event_queue_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP event queue submit entry marker",
            va=0x001E3510,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x001E3510, BAP_EVENT_QUEUE_CAVE_VA)),
            summary="diagnostic: record type-0x11 event handle as it is submitted to the event queue",
        ),
        Patch(
            name="BAP event queue poll entry marker",
            va=0x001E3620,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x001E3620, BAP_EVENT_QUEUE_CAVE_VA + 0x80)),
            summary="diagnostic: record event queue iterator entry and queue header fields",
        ),
        Patch(
            name="BAP event queue marker cave",
            va=BAP_EVENT_QUEUE_CAVE_VA,
            old=b"\x00" * BAP_EVENT_QUEUE_CAVE_SIZE,
            new=add_bap_event_queue_markers(),
            summary="diagnostic: event submit/poll markers for the post-type11-insert boundary",
        ),
    ]


def add_raw_event_queue_markers() -> bytes:
    cave = bytearray(b"\x00" * RAW_EVENT_QUEUE_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough raw event-queue marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int, count_offset: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
            ppc_lwz(12, 11, 0x2F60 + count_offset),
            ppc_addi(12, 12, 1),
            ppc_stw(12, 11, 0x2F60 + count_offset),
        ]

    enqueue_entry_va = RAW_EVENT_QUEUE_CAVE_VA
    enqueue_entry_words = prefix(0x0DD0, 0xE00)
    enqueue_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xE04),
        ppc_stw(4, 11, 0x2F60 + 0xE08),
        ppc_stw(5, 11, 0x2F60 + 0xE0C),
        ppc_stw(6, 11, 0x2F60 + 0xE10),
        ppc_lis(12, 0x018B),
        ppc_lwz(12, 12, -0x1294),
        ppc_stw(12, 11, 0x2F60 + 0xE14),
        ppc_mflr(0),  # original mflr r0 at 0x001e3200
        ppc_branch(enqueue_entry_va + 4 * (len(enqueue_entry_words) + 1), 0x001E3204),
    ])
    write_chunk(0x000, enqueue_entry_words)

    raw_dispatch_entry_va = RAW_EVENT_QUEUE_CAVE_VA + 0x70
    raw_dispatch_entry_words = prefix(0x0DD1, 0xE20)
    raw_dispatch_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xE24),
        ppc_lbz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xE28),
        ppc_lbz(12, 3, 0x01),
        ppc_stw(12, 11, 0x2F60 + 0xE2C),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xE30),
        (0x04, 0xE34),
        (0x08, 0xE38),
        (0x0C, 0xE3C),
    ):
        raw_dispatch_entry_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    raw_dispatch_entry_words.extend([
        ppc_mflr(0),  # original mflr r0 at 0x001e3054
        ppc_branch(
            raw_dispatch_entry_va + 4 * (len(raw_dispatch_entry_words) + 1),
            0x001E3058,
        ),
    ])
    write_chunk(0x070, raw_dispatch_entry_words)

    raw_switch_accept_va = RAW_EVENT_QUEUE_CAVE_VA + 0xE0
    raw_switch_accept_words = prefix(0x0DD2, 0xE40)
    raw_switch_accept_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0xE44),
        ppc_lbz(12, 31, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xE48),
        ppc_lbz(12, 31, 0x01),
        ppc_stw(12, 11, 0x2F60 + 0xE4C),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xE50),
        (0x04, 0xE54),
        (0x08, 0xE58),
        (0x0C, 0xE5C),
    ):
        raw_switch_accept_words.extend([
            ppc_lwz(12, 31, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    raw_switch_accept_words.extend([
        ppc_ori(3, 31, 0),  # original ori r3,r31,0 at 0x001e30ec
        ppc_branch(
            raw_switch_accept_va + 4 * (len(raw_switch_accept_words) + 1),
            0x001E30F0,
        ),
    ])
    write_chunk(0x0E0, raw_switch_accept_words)

    handler_lookup_va = RAW_EVENT_QUEUE_CAVE_VA + 0x150
    handler_lookup_words = prefix(0x0DD3, 0xE60)
    handler_lookup_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xE64),
        ppc_stw(4, 11, 0x2F60 + 0xE68),
        ppc_lbz(12, 4, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xE6C),
        ppc_lbz(12, 4, 0x01),
        ppc_stw(12, 11, 0x2F60 + 0xE70),
        ppc_lwz(12, 4, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xE74),
        ppc_cmpwi(3, 0),  # original cmpwi r3,0 at 0x00262ab0
        ppc_branch(handler_lookup_va + 4 * (len(handler_lookup_words) + 1), 0x00262AB4),
    ])
    write_chunk(0x150, handler_lookup_words)

    submit_entry_va = RAW_EVENT_QUEUE_CAVE_VA + 0x1A8
    submit_entry_words = prefix(0x0DD4, 0xE80)
    submit_entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0xE84),
        ppc_lbz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0xE88),
        ppc_lbz(12, 3, 0x01),
        ppc_stw(12, 11, 0x2F60 + 0xE8C),
    ])
    for source_offset, marker_offset in (
        (0x00, 0xE90),
        (0x04, 0xE94),
        (0x08, 0xE98),
        (0x0C, 0xE9C),
    ):
        submit_entry_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    submit_entry_words.extend([
        ppc_mflr(0),  # original mflr r0 at 0x001e3510
        ppc_branch(submit_entry_va + 4 * (len(submit_entry_words) + 1), 0x001E3514),
    ])
    write_chunk(0x1A8, submit_entry_words)

    return bytes(cave)


def raw_event_queue_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="raw event enqueue entry marker",
            va=0x001E3200,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x001E3200, RAW_EVENT_QUEUE_CAVE_VA)),
            summary="diagnostic: record generic simulation-event queue allocation parameters",
        ),
        Patch(
            name="raw queued-message dispatch entry marker",
            va=0x001E3054,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x001E3054, RAW_EVENT_QUEUE_CAVE_VA + 0x70)),
            summary="diagnostic: record queued raw-message bytes before switch dispatch",
        ),
        Patch(
            name="raw queued-message accepted-case marker",
            va=0x001E30EC,
            old=ppc_words(ppc_ori(3, 31, 0)),
            new=ppc_words(ppc_branch(0x001E30EC, RAW_EVENT_QUEUE_CAVE_VA + 0xE0)),
            summary="diagnostic: record raw-message IDs accepted by the switch for registered dispatch",
        ),
        Patch(
            name="raw registered-message handler lookup marker",
            va=0x00262AB0,
            old=ppc_words(ppc_cmpwi(3, 0)),
            new=ppc_words(ppc_branch(0x00262AB0, RAW_EVENT_QUEUE_CAVE_VA + 0x150)),
            summary="diagnostic: record registered raw-message handler lookup result",
        ),
        Patch(
            name="raw event submit entry marker",
            va=0x001E3510,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x001E3510, RAW_EVENT_QUEUE_CAVE_VA + 0x1A8)),
            summary="diagnostic: record generic simulation-event queue submission",
        ),
        Patch(
            name="raw event queue marker cave",
            va=RAW_EVENT_QUEUE_CAVE_VA,
            old=b"\x00" * RAW_EVENT_QUEUE_CAVE_SIZE,
            new=add_raw_event_queue_markers(),
            summary="diagnostic: generic event enqueue and raw-message dispatch markers",
        ),
    ]


def add_bap_type11_builder_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_TYPE11_BUILDER_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP type-0x11 builder marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    entry_va = BAP_TYPE11_BUILDER_CAVE_VA
    entry_words = prefix(0x0D70)
    entry_words.extend([
        ppc_stw(0, 11, 0x2F60 + 0x990),
        ppc_stw(3, 11, 0x2F60 + 0x994),
        ppc_stw(5, 11, 0x2F60 + 0x998),
        ppc_stw(6, 11, 0x2F60 + 0x99C),
        ppc_lwz(12, 3, 0x21B8),
        ppc_stw(12, 11, 0x2F60 + 0x9A0),
        ppc_lwz(12, 3, 0x21B4),
        ppc_stw(12, 11, 0x2F60 + 0x9A4),
        ppc_lwz(12, 3, 0x21BC),
        ppc_stw(12, 11, 0x2F60 + 0x9A8),
        0xF821FF41,  # stdu r1,-0xc0(r1) at 0x00418d88
        ppc_branch(entry_va + 4 * 14, 0x00418D8C),
    ])
    write_chunk(0x000, entry_words)

    row_va = BAP_TYPE11_BUILDER_CAVE_VA + 0x70
    row_words = prefix(0x0D71)
    row_words.extend([
        ppc_stw(31, 11, 0x2F60 + 0x9AC),
    ])
    for source_offset, marker_offset in (
        (0x00, 0x9B0),
        (0x04, 0x9B4),
        (0x08, 0x9B8),
        (0x10, 0x9BC),
        (0x14, 0x9C0),
    ):
        row_words.extend([
            ppc_lwz(12, 31, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    row_words.extend([
        ppc_lwz(3, 31, 0x04),  # original lwz r3,4(r31) at 0x00418dc4
        ppc_branch(row_va + 4 * (len(row_words) + 1), 0x00418DC8),
    ])
    write_chunk(0x070, row_words)

    route_va = BAP_TYPE11_BUILDER_CAVE_VA + 0xE0
    route_words = prefix(0x0D72)
    route_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x9C4),
    ])
    route_words.append(ppc_branch_link(route_va + 4 * len(route_words), 0x0041501C))
    route_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x9C8),
    ])
    route_words.append(ppc_branch(route_va + 4 * len(route_words), 0x00418DEC))
    write_chunk(0x0E0, route_words)

    flags_va = BAP_TYPE11_BUILDER_CAVE_VA + 0x130
    flags_words = prefix(0x0D73)
    flags_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x9CC),
        ppc_lbz(12, 1, 0x7E),
        ppc_stw(12, 11, 0x2F60 + 0x9D0),
        ppc_lbz(3, 1, 0x7E),  # original lbz r3,0x7e(r1) at 0x00418e24
    ])
    flags_words.append(ppc_branch(flags_va + 4 * len(flags_words), 0x00418E28))
    write_chunk(0x130, flags_words)

    status_va = BAP_TYPE11_BUILDER_CAVE_VA + 0x180
    status_words = prefix(0x0D74)
    status_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x9D4),
        ppc_lhz(12, 1, 0x7C),
        ppc_stw(12, 11, 0x2F60 + 0x9D8),
        ppc_lhz(3, 1, 0x7C),  # original lhz r3,0x7c(r1) at 0x00418e54
    ])
    status_words.append(ppc_branch(status_va + 4 * len(status_words), 0x00418E58))
    write_chunk(0x180, status_words)

    serialize_va = BAP_TYPE11_BUILDER_CAVE_VA + 0x1D0
    serialize_words = prefix(0x0D75)
    serialize_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x9DC),
    ])
    for source_offset, marker_offset in (
        (0x00, 0x9E0),
        (0x04, 0x9E4),
        (0x08, 0x9E8),
        (0x0C, 0x9EC),
        (0x10, 0x9F0),
        (0x14, 0x9F4),
        (0xEC, 0x9F8),
    ):
        serialize_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    serialize_words.append(
        ppc_branch_link(serialize_va + 4 * len(serialize_words), 0x008248CC)
    )
    serialize_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x9FC),
    ])
    serialize_words.append(ppc_branch(serialize_va + 4 * len(serialize_words), 0x00419130))
    write_chunk(0x1D0, serialize_words)

    return bytes(cave)


def bap_type11_builder_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP type-0x11 builder entry marker",
            va=0x00418D88,
            old=bytes.fromhex("f821ff41"),
            new=ppc_words(ppc_branch(0x00418D88, BAP_TYPE11_BUILDER_CAVE_VA)),
            summary="diagnostic: record entry into 0x00418d80 secondary type-0x11 builder",
        ),
        Patch(
            name="BAP type-0x11 builder row marker",
            va=0x00418DC4,
            old=bytes.fromhex("807f0004"),
            new=ppc_words(ppc_branch(0x00418DC4, BAP_TYPE11_BUILDER_CAVE_VA + 0x70)),
            summary="diagnostic: record selected secondary row before class lookup",
        ),
        Patch(
            name="BAP type-0x11 builder route marker",
            va=0x00418DE8,
            old=ppc_words(ppc_branch_link(0x00418DE8, 0x0041501C)),
            new=ppc_words(ppc_branch(0x00418DE8, BAP_TYPE11_BUILDER_CAVE_VA + 0xE0)),
            summary="diagnostic: record route id and parser object selected by 0x00418d80",
        ),
        Patch(
            name="BAP type-0x11 builder flags marker",
            va=0x00418E24,
            old=ppc_words(ppc_lbz(3, 1, 0x7E)),
            new=ppc_words(ppc_branch(0x00418E24, BAP_TYPE11_BUILDER_CAVE_VA + 0x130)),
            summary="diagnostic: record parser flag byte before the 0x10 branch",
        ),
        Patch(
            name="BAP type-0x11 builder status marker",
            va=0x00418E54,
            old=ppc_words(ppc_lhz(3, 1, 0x7C)),
            new=ppc_words(ppc_branch(0x00418E54, BAP_TYPE11_BUILDER_CAVE_VA + 0x180)),
            summary="diagnostic: record parser status halfword before the 0xc8 branch",
        ),
        Patch(
            name="BAP type-0x11 builder serialize marker",
            va=0x0041912C,
            old=ppc_words(ppc_branch_link(0x0041912C, 0x008248CC)),
            new=ppc_words(ppc_branch(0x0041912C, BAP_TYPE11_BUILDER_CAVE_VA + 0x1D0)),
            summary="diagnostic: record event object before 0x008248cc serialization",
        ),
        Patch(
            name="BAP type-0x11 builder marker cave",
            va=BAP_TYPE11_BUILDER_CAVE_VA,
            old=b"\x00" * BAP_TYPE11_BUILDER_CAVE_SIZE,
            new=add_bap_type11_builder_markers(),
            summary="diagnostic: 0x00418d80 secondary type-0x11 builder markers",
        ),
    ]


def add_bap0b_ingress_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP0B_INGRESS_CAVE_SIZE)

    entry_va = BAP0B_INGRESS_CAVE_VA
    entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B10),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x064),
        ppc_stw(4, 11, 0x2F60 + 0x068),
        0x7C0802A6,  # original mflr r0 at 0x004181cc
    ]
    entry_words.append(ppc_branch(entry_va + 4 * len(entry_words), 0x004181D0))
    cave[0x000 : 0x000 + len(ppc_words(*entry_words))] = ppc_words(*entry_words)

    state_va = BAP0B_INGRESS_CAVE_VA + 0x40
    state_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B11),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x034),
        0x2C030001,  # original cmpwi r3,1 at 0x004181e8
    ]
    state_words.append(ppc_branch(state_va + 4 * len(state_words), 0x004181EC))
    cave[0x040 : 0x040 + len(ppc_words(*state_words))] = ppc_words(*state_words)

    parser_return_va = BAP0B_INGRESS_CAVE_VA + 0x80
    parser_return_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B12),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x038),
        ppc_lwz(12, 1, 0x70),
        ppc_stw(12, 11, 0x2F60 + 0x03C),
        0x2C030000,  # original cmpwi r3,0 at 0x00418270
    ]
    parser_return_words.append(
        ppc_branch(parser_return_va + 4 * len(parser_return_words), 0x00418274)
    )
    cave[0x080 : 0x080 + len(ppc_words(*parser_return_words))] = ppc_words(
        *parser_return_words
    )

    apply_va = BAP0B_INGRESS_CAVE_VA + 0xC0
    apply_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B13),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(30, 11, 0x2F60 + 0x6AC),
        ppc_lwz(12, 30, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x6B0),
        ppc_lwz(12, 30, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x6B4),
        ppc_lwz(12, 30, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x6B8),
        ppc_lwz(12, 30, 0x0C),
        ppc_stw(12, 11, 0x2F60 + 0x6BC),
        ppc_lwz(12, 30, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x6C0),
        ppc_lwz(12, 30, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x6C4),
        ppc_lwz(12, 30, 0x18),
        ppc_stw(12, 11, 0x2F60 + 0x6C8),
        ppc_stw(4, 11, 0x2F60 + 0x040),
        ppc_stw(9, 11, 0x2F60 + 0x044),
        ppc_stw(4, 11, 0x2F60 + 0x048),
        ppc_stw(5, 11, 0x2F60 + 0x04C),
        ppc_stw(6, 11, 0x2F60 + 0x050),
        ppc_stw(7, 11, 0x2F60 + 0x054),
        ppc_stw(8, 11, 0x2F60 + 0x058),
        ppc_stw(9, 11, 0x2F60 + 0x05C),
        ppc_stw(10, 11, 0x2F60 + 0x060),
    ]
    for source_offset, marker_offset in (
        (0x00, 0x75C),
        (0x04, 0x760),
        (0x08, 0x764),
        (0x0C, 0x768),
        (0x40, 0x76C),
        (0x44, 0x770),
        (0x50, 0x774),
        (0x54, 0x778),
    ):
        apply_words.extend([
            ppc_lwz(12, 10, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    apply_words.append(ppc_branch_link(apply_va + 4 * len(apply_words), 0x00417740))
    apply_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x06C),
    ])
    apply_words.extend(ppc_load_imm32(12, 0x004182B8))
    apply_words.extend([
        ppc_mtlr(12),
    ])
    apply_words.append(ppc_branch(apply_va + 4 * len(apply_words), 0x004182B8))
    cave[0x0C0 : 0x0C0 + len(ppc_words(*apply_words))] = ppc_words(*apply_words)

    outer_decoder_entry_va = BAP0B_INGRESS_CAVE_VA + 0x190
    outer_decoder_entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B14),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x780),
        ppc_lwz(12, 3, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x784),
        ppc_lwz(10, 3, 0x08),
        ppc_stw(10, 11, 0x2F60 + 0x788),
    ]
    for source_offset, marker_offset in (
        (0x00, 0x78C),
        (0x04, 0x790),
        (0x08, 0x794),
        (0x0C, 0x798),
        (0x10, 0x79C),
        (0x14, 0x7A0),
        (0x18, 0x7A4),
        (0x1C, 0x7A8),
    ):
        outer_decoder_entry_words.extend([
            ppc_lwz(12, 10, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    outer_decoder_entry_words.extend([
        0x7C0802A6,  # original mflr r0 at 0x00824750
        ppc_branch(outer_decoder_entry_va + 4 * (len(outer_decoder_entry_words) + 1), 0x00824754),
    ])
    cave[0x190 : 0x190 + len(ppc_words(*outer_decoder_entry_words))] = ppc_words(
        *outer_decoder_entry_words
    )

    outer_dispatch_va = BAP0B_INGRESS_CAVE_VA + 0x200
    outer_dispatch_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B15),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(30, 11, 0x2F60 + 0x7AC),
    ]
    for source_offset, marker_offset in (
        (0x00, 0x7B0),
        (0x04, 0x7B4),
        (0x08, 0x7B8),
        (0x0C, 0x7BC),
        (0x10, 0x7C0),
        (0x14, 0x7C4),
    ):
        outer_dispatch_words.extend([
            ppc_lwz(12, 30, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    outer_dispatch_words.append(
        ppc_branch_link(outer_dispatch_va + 4 * len(outer_dispatch_words), 0x00419D90)
    )
    outer_dispatch_words.append(
        ppc_branch(outer_dispatch_va + 4 * len(outer_dispatch_words), 0x008248B4)
    )
    cave[0x200 : 0x200 + len(ppc_words(*outer_dispatch_words))] = ppc_words(
        *outer_dispatch_words
    )

    return bytes(cave)


def add_bap0b_response_result_marker() -> bytes:
    cave = bytearray(b"\x00" * BAP0B_RESPONSE_RESULT_CAVE_SIZE)
    marker_va = BAP0B_RESPONSE_RESULT_CAVE_VA
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B16),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(30, 11, 0x2F60 + 0x6AC),
        ppc_lwz(12, 30, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x6B0),
        ppc_lwz(12, 30, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x6B4),
        ppc_lwz(12, 30, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x6B8),
        ppc_lwz(12, 30, 0x0C),
        ppc_stw(12, 11, 0x2F60 + 0x6BC),
        ppc_lwz(12, 30, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x6C0),
        ppc_lwz(12, 30, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x6C4),
        ppc_lwz(12, 30, 0x18),
        ppc_stw(12, 11, 0x2F60 + 0x6C8),
        ppc_stw(4, 11, 0x2F60 + 0x040),
        ppc_stw(9, 11, 0x2F60 + 0x044),
        ppc_stw(4, 11, 0x2F60 + 0x048),
        ppc_stw(5, 11, 0x2F60 + 0x04C),
        ppc_stw(6, 11, 0x2F60 + 0x050),
        ppc_stw(7, 11, 0x2F60 + 0x054),
        ppc_stw(8, 11, 0x2F60 + 0x058),
        ppc_stw(9, 11, 0x2F60 + 0x05C),
        ppc_stw(10, 11, 0x2F60 + 0x060),
        ppc_stw(6, 11, 0x2F60 + 0x870),
    ]
    for source_offset, marker_offset in (
        (0x00, 0x874),
        (0x04, 0x878),
        (0x08, 0x87C),
        (0x0C, 0x880),
        (0x10, 0x884),
        (0x14, 0x888),
        (0x18, 0x88C),
        (0x1C, 0x890),
        (0x20, 0x894),
        (0x24, 0x898),
        (0x28, 0x89C),
        (0x2C, 0x8A0),
        (0x30, 0x8A4),
        (0x34, 0x8A8),
        (0x38, 0x8AC),
        (0x3C, 0x8B0),
    ):
        words.extend([
            ppc_lwz(12, 6, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    for source_offset, marker_offset in (
        (0x00, 0x75C),
        (0x04, 0x760),
        (0x08, 0x764),
        (0x0C, 0x768),
        (0x40, 0x76C),
        (0x44, 0x770),
        (0x50, 0x774),
        (0x54, 0x778),
    ):
        words.extend([
            ppc_lwz(12, 10, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    words.append(ppc_branch_link(marker_va + 4 * len(words), 0x00417740))
    words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x06C),
    ])
    words.extend(ppc_load_imm32(12, 0x004182B8))
    words.append(ppc_mtlr(12))
    words.append(ppc_branch(marker_va + 4 * len(words), 0x004182B8))

    marker = ppc_words(*words)
    if len(marker) > len(cave):
        raise RuntimeError("not enough BAP 0x0b response-result marker cave space")
    cave[0 : len(marker)] = marker
    return bytes(cave)


def add_bap0b_validator_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP0B_VALIDATOR_CAVE_SIZE)

    def write_chunk(offset: int, words: list[int]) -> None:
        marker = ppc_words(*words)
        if offset + len(marker) > len(cave):
            raise RuntimeError("not enough BAP 0x0b validator marker cave space")
        cave[offset : offset + len(marker)] = marker

    def prefix(tag: int) -> list[int]:
        return [
            ppc_lis(11, 0x01A7),
            ppc_li(12, tag),
            ppc_stw(12, 11, 0x2F60),
        ]

    entry_va = BAP0B_VALIDATOR_CAVE_VA
    entry_words = prefix(0x0B17)
    entry_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x8B4),
        ppc_stw(4, 11, 0x2F60 + 0x8B8),
        ppc_stw(5, 11, 0x2F60 + 0x8BC),
    ])
    for source_offset, marker_offset in (
        (0x00, 0x8C0),
        (0x04, 0x8C4),
        (0x08, 0x8C8),
        (0x0C, 0x8CC),
    ):
        entry_words.extend([
            ppc_lwz(12, 4, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    entry_words.extend([
        ppc_mflr(0),  # original instruction at 0x0051b908
        ppc_branch(entry_va + 4 * (len(entry_words) + 1), 0x0051B90C),
    ])
    write_chunk(0x000, entry_words)

    field_lookup_va = BAP0B_VALIDATOR_CAVE_VA + 0x60
    field_lookup_words = prefix(0x0B18)
    field_lookup_words.extend([
        ppc_lhz(12, 31, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x8D0),
        ppc_stw(3, 11, 0x2F60 + 0x8D4),
        ppc_addic(3, 3, 1),  # original instruction at 0x0051b934
        ppc_branch(field_lookup_va + 4 * (len(field_lookup_words) + 1), 0x0051B938),
    ])
    write_chunk(0x060, field_lookup_words)

    descriptor_va = BAP0B_VALIDATOR_CAVE_VA + 0xA0
    descriptor_words = prefix(0x0B19)
    descriptor_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x8D8),
        ppc_lwz(12, 31, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x8F4),
    ])
    for source_offset, marker_offset in (
        (0x00, 0x8DC),
        (0x04, 0x8E0),
        (0x08, 0x8E4),
        (0x0C, 0x8E8),
        (0x10, 0x8EC),
        (0x14, 0x8F0),
    ):
        descriptor_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    descriptor_words.extend([
        ppc_lhz(4, 31, 0x00),  # original instruction at 0x0051b954
        ppc_branch(descriptor_va + 4 * (len(descriptor_words) + 1), 0x0051B958),
    ])
    write_chunk(0x0A0, descriptor_words)

    validator_return_va = BAP0B_VALIDATOR_CAVE_VA + 0x120
    validator_return_words = prefix(0x0B1A)
    validator_return_words.extend([
        ppc_stw(3, 11, 0x2F60 + 0x8F8),
        ppc_cmpwi(3, 0),  # original instruction at 0x0051b964
        ppc_branch(
            validator_return_va + 4 * (len(validator_return_words) + 1),
            0x0051B968,
        ),
    ])
    write_chunk(0x120, validator_return_words)

    return bytes(cave)


def bap0b_ingress_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP inbound response entry marker",
            va=0x004181CC,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x004181CC, BAP0B_INGRESS_CAVE_VA)),
            summary="diagnostic: record inbound response parser entry arguments",
        ),
        Patch(
            name="BAP inbound response manager-state marker",
            va=0x004181E8,
            old=bytes.fromhex("2c030001"),
            new=ppc_words(ppc_branch(0x004181E8, BAP0B_INGRESS_CAVE_VA + 0x40)),
            summary="diagnostic: record inbound response manager state before parser gate",
        ),
        Patch(
            name="BAP inbound response parser return marker",
            va=0x00418270,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00418270, BAP0B_INGRESS_CAVE_VA + 0x80)),
            summary="diagnostic: record inbound response parser return and consumed length",
        ),
        Patch(
            name="BAP inbound response event-apply marker",
            va=0x004182B4,
            old=bytes.fromhex("4bfff48d"),
            new=ppc_words(ppc_branch(0x004182B4, BAP0B_RESPONSE_RESULT_CAVE_VA)),
            summary="diagnostic: record event-apply arguments, decoded result object, and return value",
        ),
        Patch(
            name="BAP outer response decoder entry marker",
            va=0x00824750,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x00824750, BAP0B_INGRESS_CAVE_VA + 0x190)),
            summary="diagnostic: record serialized outer response buffer before 0x00824750 decodes it",
        ),
        Patch(
            name="BAP outer response decoded-object dispatch marker",
            va=0x008248B0,
            old=bytes.fromhex("4bbf54e1"),
            new=ppc_words(ppc_branch(0x008248B0, BAP0B_INGRESS_CAVE_VA + 0x200)),
            summary="diagnostic: record decoded outer response object before 0x00419d90 dispatch",
        ),
        Patch(
            name="BAP inbound response marker cave",
            va=BAP0B_INGRESS_CAVE_VA,
            old=b"\x00" * BAP0B_INGRESS_CAVE_SIZE,
            new=add_bap0b_ingress_markers(),
            summary="diagnostic: inbound response parser/event-apply markers",
        ),
        Patch(
            name="BAP inbound response decoded-result marker cave",
            va=BAP0B_RESPONSE_RESULT_CAVE_VA,
            old=b"\x00" * BAP0B_RESPONSE_RESULT_CAVE_SIZE,
            new=add_bap0b_response_result_marker(),
            summary="diagnostic: decoded result object before 0x00417740 event apply",
        ),
    ]


def bap0b_validator_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP response validator entry marker",
            va=0x0051B908,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x0051B908, BAP0B_VALIDATOR_CAVE_VA)),
            summary="diagnostic: record class-1 validator arguments",
        ),
        Patch(
            name="BAP response validator field lookup marker",
            va=0x0051B934,
            old=bytes.fromhex("30630001"),
            new=ppc_words(ppc_branch(0x0051B934, BAP0B_VALIDATOR_CAVE_VA + 0x60)),
            summary="diagnostic: record validator field-id lookup result",
        ),
        Patch(
            name="BAP response validator descriptor marker",
            va=0x0051B954,
            old=bytes.fromhex("a09f0000"),
            new=ppc_words(ppc_branch(0x0051B954, BAP0B_VALIDATOR_CAVE_VA + 0xA0)),
            summary="diagnostic: record validator descriptor pointer and fields",
        ),
        Patch(
            name="BAP response validator return marker",
            va=0x0051B964,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x0051B964, BAP0B_VALIDATOR_CAVE_VA + 0x120)),
            summary="diagnostic: record validator return before branch decision",
        ),
        Patch(
            name="BAP response validator marker cave",
            va=BAP0B_VALIDATOR_CAVE_VA,
            old=b"\x00" * BAP0B_VALIDATOR_CAVE_SIZE,
            new=add_bap0b_validator_markers(),
            summary="diagnostic: class-1 BAP response validator marker cave",
        ),
    ]


def add_bap_event_apply_markers() -> bytes:
    cave = bytearray(b"\x00" * BAP_EVENT_APPLY_CAVE_SIZE)

    validator_va = BAP_EVENT_APPLY_CAVE_VA
    validator_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B21),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x070),
        ppc_lwz(12, 26, 0x120),
        ppc_stw(12, 11, 0x2F60 + 0x074),
        ppc_lwz(12, 26, 0x118),
        ppc_stw(12, 11, 0x2F60 + 0x078),
        ppc_lwz(12, 26, 0x11C),
        ppc_stw(12, 11, 0x2F60 + 0x07C),
        0x2C030000,  # original cmpwi r3,0 at 0x004179dc
    ]
    validator_words.append(
        ppc_branch(validator_va + 4 * len(validator_words), 0x004179E0)
    )
    cave[0x000 : 0x000 + len(ppc_words(*validator_words))] = ppc_words(*validator_words)

    commit_gate_va = BAP_EVENT_APPLY_CAVE_VA + 0x40
    commit_gate_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B23),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x08C),
        ppc_lwz(12, 26, 0x120),
        ppc_stw(12, 11, 0x2F60 + 0x084),
        ppc_lwz(12, 26, 0x11C),
        ppc_stw(12, 11, 0x2F60 + 0x088),
        0x2C030000,  # original cmpwi r3,0 at 0x00417a18
    ]
    commit_gate_words.append(
        ppc_branch(commit_gate_va + 4 * len(commit_gate_words), 0x00417A1C)
    )
    cave[0x040 : 0x040 + len(ppc_words(*commit_gate_words))] = ppc_words(*commit_gate_words)

    alloc_va = BAP_EVENT_APPLY_CAVE_VA + 0x80
    alloc_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B22),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x080),
        ppc_lwz(12, 26, 0x120),
        ppc_stw(12, 11, 0x2F60 + 0x084),
        ppc_lwz(12, 26, 0x11C),
        ppc_stw(12, 11, 0x2F60 + 0x088),
        0x2C030000,  # original cmpwi r3,0 at 0x00417a68
    ]
    alloc_words.append(ppc_branch(alloc_va + 4 * len(alloc_words), 0x00417A6C))
    cave[0x080 : 0x080 + len(ppc_words(*alloc_words))] = ppc_words(*alloc_words)

    insert_va = BAP_EVENT_APPLY_CAVE_VA + 0xC0
    insert_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B24),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x090),
        ppc_lbz(12, 26, 0x2128),
        ppc_stw(12, 11, 0x2F60 + 0x094),
        ppc_lwz(12, 26, 0x120),
        ppc_stw(12, 11, 0x2F60 + 0x098),
        ppc_lwz(12, 26, 0x11C),
        ppc_stw(12, 11, 0x2F60 + 0x09C),
        ppc_stw(25, 11, 0x2F60 + 0x0A0),
        ppc_stw(27, 11, 0x2F60 + 0x0A4),
        ppc_stw(3, 18, 0x124),  # original stw r3,0x124(r18) at 0x00417aa8
    ]
    insert_words.append(ppc_branch(insert_va + 4 * len(insert_words), 0x00417AAC))
    cave[0x0C0 : 0x0C0 + len(ppc_words(*insert_words))] = ppc_words(*insert_words)

    final_va = BAP_EVENT_APPLY_CAVE_VA + 0x120
    final_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B26),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x0A8),
        ppc_lwz(12, 26, 0x120),
        ppc_stw(12, 11, 0x2F60 + 0x098),
        ppc_lwz(12, 26, 0x11C),
        ppc_stw(12, 11, 0x2F60 + 0x09C),
        0x2C030000,  # original cmpwi r3,0 at 0x00417ef0
    ]
    final_words.append(ppc_branch(final_va + 4 * len(final_words), 0x00417EF4))
    cave[0x120 : 0x120 + len(ppc_words(*final_words))] = ppc_words(*final_words)

    decode_result_va = BAP_EVENT_APPLY_CAVE_VA + 0x148
    decode_result_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B20),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(28, 11, 0x2F60 + 0x8FC),
    ]
    for source_offset, marker_offset in (
        (0x00, 0x900),
        (0x04, 0x904),
        (0x08, 0x908),
        (0x0C, 0x90C),
    ):
        decode_result_words.extend([
            ppc_lwz(12, 28, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    decode_result_words.extend([
        ppc_lwz(4, 26, 0x120),  # original lwz r4,0x120(r26) at 0x004177c4
        ppc_branch(decode_result_va + 4 * (len(decode_result_words) + 1), 0x004177C8),
    ])
    cave[0x148 : 0x148 + len(ppc_words(*decode_result_words))] = ppc_words(
        *decode_result_words
    )

    retire_route_va = BAP_EVENT_APPLY_CAVE_VA + 0x180
    retire_route_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B27),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(31, 11, 0x2F60 + 0x700),
        ppc_stw(30, 11, 0x2F60 + 0x704),
        ppc_stw(5, 11, 0x2F60 + 0x708),
        ppc_stw(4, 11, 0x2F60 + 0x70C),
        ppc_stw(27, 11, 0x2F60 + 0x710),
        ppc_lwz(12, 27, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x714),
        ppc_lwz(12, 27, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x718),
        ppc_lwz(12, 27, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x71C),
        ppc_lwz(12, 27, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x720),
        ppc_lwz(12, 27, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x724),
        ppc_lwz(12, 31, 0x0120),
        ppc_stw(12, 11, 0x2F60 + 0x728),
        ppc_lwz(12, 31, 0x21B8),
        ppc_stw(12, 11, 0x2F60 + 0x72C),
        0x4E9E0421,  # original bdnzctrl at 0x00418910
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B28),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x730),
    ]
    retire_route_words.append(
        ppc_branch(retire_route_va + 4 * len(retire_route_words), 0x00418914)
    )
    cave[0x180 : 0x180 + len(ppc_words(*retire_route_words))] = ppc_words(
        *retire_route_words
    )

    retire_alloc_va = BAP_EVENT_APPLY_CAVE_VA + 0x220
    retire_alloc_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B29),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x734),
        ppc_lwz(12, 31, 0x21B8),
        ppc_stw(12, 11, 0x2F60 + 0x738),
        ppc_lwz(12, 31, 0x21B4),
        ppc_stw(12, 11, 0x2F60 + 0x73C),
        ppc_lwz(12, 31, 0x21B0),
        ppc_stw(12, 11, 0x2F60 + 0x740),
        0x2C030000,  # original cmpwi r3,0 at 0x0041895c
    ]
    retire_alloc_words.append(
        ppc_branch(retire_alloc_va + 4 * len(retire_alloc_words), 0x00418960)
    )
    cave[0x220 : 0x220 + len(ppc_words(*retire_alloc_words))] = ppc_words(
        *retire_alloc_words
    )

    retire_copy_va = BAP_EVENT_APPLY_CAVE_VA + 0x280
    retire_copy_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B2A),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x744),
        ppc_lwz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x748),
        ppc_lwz(12, 3, 0x04),
        ppc_stw(12, 11, 0x2F60 + 0x74C),
        ppc_lwz(12, 3, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x750),
        ppc_lwz(12, 3, 0x10),
        ppc_stw(12, 11, 0x2F60 + 0x754),
        ppc_lwz(12, 3, 0x14),
        ppc_stw(12, 11, 0x2F60 + 0x758),
    ]
    retire_copy_words.append(
        ppc_branch(retire_copy_va + 4 * len(retire_copy_words), 0x00418ACC)
    )
    cave[0x280 : 0x280 + len(ppc_words(*retire_copy_words))] = ppc_words(
        *retire_copy_words
    )

    builder_entry_va = BAP_EVENT_APPLY_CAVE_VA + 0x2C0
    builder_entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B2B),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x7C8),
        ppc_stw(4, 11, 0x2F60 + 0x7CC),
        ppc_stw(5, 11, 0x2F60 + 0x7D0),
        ppc_stw(6, 11, 0x2F60 + 0x7D4),
        ppc_stw(7, 11, 0x2F60 + 0x7D8),
    ]
    for source_offset, marker_offset in (
        (0x00, 0x7DC),
        (0x04, 0x7E0),
        (0x08, 0x7E4),
        (0x0C, 0x7E8),
        (0x40, 0x7EC),
        (0x44, 0x7F0),
        (0x50, 0x7F4),
        (0x54, 0x7F8),
    ):
        builder_entry_words.extend([
            ppc_lwz(12, 5, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    builder_entry_words.extend([
        0x7C0802A6,  # original mflr r0 at 0x00417f30
        ppc_branch(builder_entry_va + 4 * (len(builder_entry_words) + 1), 0x00417F34),
    ])
    cave[0x2C0 : 0x2C0 + len(ppc_words(*builder_entry_words))] = ppc_words(
        *builder_entry_words
    )

    serialize_call_va = BAP_EVENT_APPLY_CAVE_VA + 0x340
    serialize_call_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B2C),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x800),
    ]
    for source_offset, marker_offset in (
        (0x00, 0x804),
        (0x04, 0x808),
        (0x08, 0x80C),
        (0x0C, 0x810),
        (0x10, 0x814),
        (0x14, 0x818),
        (0x18, 0x81C),
        (0x1C, 0x820),
    ):
        serialize_call_words.extend([
            ppc_lwz(12, 3, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    for source_offset, marker_offset in (
        (0x20010, 0x824),
        (0x20014, 0x828),
        (0x20060, 0x82C),
        (0x20064, 0x830),
    ):
        serialize_call_words.extend(ppc_load_imm32(10, source_offset))
        serialize_call_words.extend([
            ppc_lwzx(12, 3, 10),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])
    serialize_call_words.append(
        ppc_branch_link(serialize_call_va + 4 * len(serialize_call_words), 0x008244D0)
    )
    serialize_call_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x834),
    ])
    serialize_call_words.append(
        ppc_branch(serialize_call_va + 4 * len(serialize_call_words), 0x0041813C)
    )
    cave[0x340 : 0x340 + len(ppc_words(*serialize_call_words))] = ppc_words(
        *serialize_call_words
    )

    return bytes(cave)


def add_bap_builder_callsite_marker() -> bytes:
    cave = bytearray(b"\x00" * BAP_BUILDER_CALLSITE_CAVE_SIZE)
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B2D),
        ppc_stw(12, 11, 0x2F60),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x838),
        ppc_stw(3, 11, 0x2F60 + 0x83C),
        ppc_stw(4, 11, 0x2F60 + 0x840),
        ppc_stw(5, 11, 0x2F60 + 0x844),
        ppc_stw(6, 11, 0x2F60 + 0x848),
        ppc_stw(7, 11, 0x2F60 + 0x84C),
        ppc_std(8, 11, 0x2F60 + 0x850),
        0x7C0802A6,  # original mflr r0 at 0x00414da4
        ppc_branch(BAP_BUILDER_CALLSITE_CAVE_VA + 4 * 12, 0x00414DA8),
    ]
    cave[0 : len(ppc_words(*words))] = ppc_words(*words)

    parser_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0B2E),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x910),
        ppc_lwz(12, 3, 0x00),
        ppc_stw(12, 11, 0x2F60 + 0x914),
        ppc_lwz(10, 12, 0x14),
        ppc_stw(10, 11, 0x2F60 + 0x918),
        ppc_lwz(10, 10, 0x00),
        ppc_stw(10, 11, 0x2F60 + 0x91C),
        ppc_lwz(10, 12, 0x1C),
        ppc_stw(10, 11, 0x2F60 + 0x920),
        ppc_lwz(10, 10, 0x00),
        ppc_stw(10, 11, 0x2F60 + 0x924),
        ppc_ori(29, 3, 0),  # original ori r29,r3,0 at 0x004177a4
        ppc_branch(BAP_BUILDER_CALLSITE_CAVE_VA + 0x40 + 4 * 15, 0x004177A8),
    ]
    cave[0x40 : 0x40 + len(ppc_words(*parser_words))] = ppc_words(*parser_words)
    return bytes(cave)


def bap_event_apply_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP event-apply decode-result marker",
            va=0x004177C4,
            old=ppc_words(ppc_lwz(4, 26, 0x120)),
            new=ppc_words(ppc_branch(0x004177C4, BAP_EVENT_APPLY_CAVE_VA + 0x148)),
            summary="diagnostic: record parser vslot +0x14 decoded object before queue checks",
        ),
        Patch(
            name="BAP event-apply parser object marker",
            va=0x004177A4,
            old=ppc_words(ppc_ori(29, 3, 0)),
            new=ppc_words(ppc_branch(0x004177A4, BAP_BUILDER_CALLSITE_CAVE_VA + 0x40)),
            summary="diagnostic: record runtime parser object and vtable slots before parser decode",
        ),
        Patch(
            name="BAP event-apply validator marker",
            va=0x004179DC,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x004179DC, BAP_EVENT_APPLY_CAVE_VA)),
            summary="diagnostic: record 0x00417740 validator result and queue counters",
        ),
        Patch(
            name="BAP event-apply commit-gate marker",
            va=0x00417A18,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00417A18, BAP_EVENT_APPLY_CAVE_VA + 0x40)),
            summary="diagnostic: record parser-manager commit gate before queue allocation",
        ),
        Patch(
            name="BAP event-apply allocation marker",
            va=0x00417A68,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00417A68, BAP_EVENT_APPLY_CAVE_VA + 0x80)),
            summary="diagnostic: record 0x00417740 queue-row allocation result",
        ),
        Patch(
            name="BAP event-apply queue-insert marker",
            va=0x00417AA8,
            old=ppc_words(ppc_stw(3, 18, 0x124)),
            new=ppc_words(ppc_branch(0x00417AA8, BAP_EVENT_APPLY_CAVE_VA + 0xC0)),
            summary="diagnostic: record queue row pointer and slot index as it is inserted",
        ),
        Patch(
            name="BAP event-apply final callback marker",
            va=0x00417EF0,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x00417EF0, BAP_EVENT_APPLY_CAVE_VA + 0x120)),
            summary="diagnostic: record final 0x00417740 parser-manager callback result",
        ),
        Patch(
            name="BAP primary-row route decision marker",
            va=0x00418910,
            old=bytes.fromhex("4e9e0421"),
            new=ppc_words(ppc_branch(0x00418910, BAP_EVENT_APPLY_CAVE_VA + 0x180)),
            summary="diagnostic: record the 0x004188bc route vcall target, row, and return",
        ),
        Patch(
            name="BAP primary-row secondary allocation marker",
            va=0x0041895C,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x0041895C, BAP_EVENT_APPLY_CAVE_VA + 0x220)),
            summary="diagnostic: record secondary queue allocation while mirroring primary rows",
        ),
        Patch(
            name="BAP primary-row secondary copy marker",
            va=0x00418A20,
            old=ppc_words(ppc_branch(0x00418A20, 0x00418ACC)),
            new=ppc_words(ppc_branch(0x00418A20, BAP_EVENT_APPLY_CAVE_VA + 0x280)),
            summary="diagnostic: record copied secondary row words before primary row retirement continues",
        ),
        Patch(
            name="BAP outer-object builder entry marker",
            va=0x00417F30,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x00417F30, BAP_EVENT_APPLY_CAVE_VA + 0x2C0)),
            summary="diagnostic: record 0x00417f30 builder arguments and source sidecar",
        ),
        Patch(
            name="BAP outer-object enqueue caller marker",
            va=0x00414DA4,
            old=bytes.fromhex("7c0802a6"),
            new=ppc_words(ppc_branch(0x00414DA4, BAP_BUILDER_CALLSITE_CAVE_VA)),
            summary="diagnostic: record 0x00414da4 caller LR and enqueue arguments",
        ),
        Patch(
            name="BAP outer-object serialize call marker",
            va=0x00418138,
            old=ppc_words(ppc_branch_link(0x00418138, 0x008244D0)),
            new=ppc_words(ppc_branch(0x00418138, BAP_EVENT_APPLY_CAVE_VA + 0x340)),
            summary="diagnostic: record outer object fields immediately before 0x008244d0 serialization",
        ),
        Patch(
            name="BAP event-apply marker cave",
            va=BAP_EVENT_APPLY_CAVE_VA,
            old=b"\x00" * BAP_EVENT_APPLY_CAVE_SIZE,
            new=add_bap_event_apply_markers(),
            summary="diagnostic: internal markers for event apply 0x00417740",
        ),
        Patch(
            name="BAP outer-object enqueue caller marker cave",
            va=BAP_BUILDER_CALLSITE_CAVE_VA,
            old=b"\x00" * BAP_BUILDER_CALLSITE_CAVE_SIZE,
            new=add_bap_builder_callsite_marker(),
            summary="diagnostic: 0x00414da4 caller LR/argument marker",
        ),
    ]


def add_bap0b_outer_caller_markers(cave: bytes) -> bytes:
    cave_with_slack = bytearray(cave)
    if len(cave_with_slack) < 0x400:
        cave_with_slack.extend(b"\x00" * (0x400 - len(cave_with_slack)))

    scheduler_global_call_va = BAP0B_OUTER_CALLER_CAVE_VA + 0xC0
    scheduler_global_call_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BF0),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(5, 11, 0x2F60 + 0x39C),
        ppc_stw(3, 11, 0x2F60 + 0x3A0),
        ppc_mtctr(3),
        0x4E9E0421,  # original bdnzctrl at 0x0010ba0c
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x3A4),
    ]
    scheduler_global_call_words.append(
        ppc_branch(scheduler_global_call_va + 4 * len(scheduler_global_call_words), 0x0010BA10)
    )
    scheduler_global_call = ppc_words(*scheduler_global_call_words)
    cave_with_slack[0xC0 : 0xC0 + len(scheduler_global_call)] = scheduler_global_call

    scheduler_completion_lookup_va = BAP0B_OUTER_CALLER_CAVE_VA + 0xF0
    scheduler_completion_lookup_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BF5),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x408),
        ppc_stw(4, 11, 0x2F60 + 0x40C),
    ]
    scheduler_completion_lookup_words.append(
        ppc_branch_link(
            scheduler_completion_lookup_va + 4 * len(scheduler_completion_lookup_words),
            0x00121E40,
        )
    )
    scheduler_completion_lookup_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x410),
    ])
    scheduler_completion_lookup_words.append(
        ppc_branch(scheduler_completion_lookup_va + 4 * len(scheduler_completion_lookup_words), 0x00122178)
    )
    scheduler_completion_lookup = ppc_words(*scheduler_completion_lookup_words)
    cave_with_slack[0xF0 : 0xF0 + len(scheduler_completion_lookup)] = scheduler_completion_lookup

    outer_virtual_call_va = BAP0B_OUTER_CALLER_CAVE_VA
    outer_virtual_call_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BC0),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x2D8),
        ppc_stw(4, 11, 0x2F60 + 0x2DC),
        ppc_stw(28, 11, 0x2F60 + 0x2E0),
        ppc_stw(24, 11, 0x2F60 + 0x2E4),
        ppc_stw(30, 11, 0x2F60 + 0x2E8),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x2F0),
        ppc_mtctr(4),
        0x4E9E0421,  # original bdnzctrl at 0x007c4e28
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x2EC),
        ppc_lis(12, 0x007C),
        ppc_ori(12, 12, 0x4E2C),
        ppc_mtlr(12),
    ]
    outer_virtual_call_words.append(
        ppc_branch(outer_virtual_call_va + 4 * len(outer_virtual_call_words), 0x007C4E2C)
    )
    outer_virtual_call = ppc_words(*outer_virtual_call_words)
    cave_with_slack[: len(outer_virtual_call)] = outer_virtual_call

    outer_epilogue_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x80
    outer_epilogue_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BC1),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x2F4),
        ppc_lwz(12, 1, 0xD4),
        ppc_stw(12, 11, 0x2F60 + 0x2F8),
        ppc_stw(31, 11, 0x2F60 + 0x2FC),
        ppc_addi(1, 1, 0xC0),
    ]
    outer_epilogue_words.append(
        ppc_branch(outer_epilogue_va + 4 * len(outer_epilogue_words), 0x007C4E98)
    )
    outer_epilogue = ppc_words(*outer_epilogue_words)
    cave_with_slack[0x80 : 0x80 + len(outer_epilogue)] = outer_epilogue

    high_after_outer_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x120
    high_after_outer_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BD0),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x300),
        ppc_stw(1, 11, 0x2F60 + 0x304),
        ppc_stw(30, 11, 0x2F60 + 0x308),
        ppc_lwz(12, 1, 0x70),
        ppc_stw(12, 11, 0x2F60 + 0x30C),
        ppc_lwz(12, 1, 0xB4),
        ppc_stw(12, 11, 0x2F60 + 0x310),
        0x2C030000,  # original cmpwi r3,0 at 0x007c53c8
    ]
    high_after_outer_words.append(
        ppc_branch(high_after_outer_va + 4 * len(high_after_outer_words), 0x007C53CC)
    )
    high_after_outer = ppc_words(*high_after_outer_words)
    cave_with_slack[0x120 : 0x120 + len(high_after_outer)] = high_after_outer

    high_profile_call_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x180
    high_profile_call_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BD1),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x314),
        ppc_stw(4, 11, 0x2F60 + 0x318),
        ppc_lwz(12, 1, 0x70),
        ppc_stw(12, 11, 0x2F60 + 0x31C),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x324),
    ]
    high_profile_call_words.append(
        ppc_branch_link(high_profile_call_va + 4 * len(high_profile_call_words), 0x007C42C0)
    )
    high_profile_call_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x320),
        ppc_lis(12, 0x007C),
        ppc_ori(12, 12, 0x53DC),
        ppc_mtlr(12),
    ])
    high_profile_call_words.append(
        ppc_branch(high_profile_call_va + 4 * len(high_profile_call_words), 0x007C53DC)
    )
    high_profile_call = ppc_words(*high_profile_call_words)
    cave_with_slack[0x180 : 0x180 + len(high_profile_call)] = high_profile_call

    high_epilogue_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x200
    high_epilogue_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BD2),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x338),
        ppc_lwz(12, 1, 0xB4),
        ppc_stw(12, 11, 0x2F60 + 0x328),
        ppc_lwz(12, 1, 0x70),
        ppc_stw(12, 11, 0x2F60 + 0x32C),
        ppc_stw(30, 11, 0x2F60 + 0x330),
        ppc_stw(31, 11, 0x2F60 + 0x334),
        ppc_addi(1, 1, 0xA0),
    ]
    high_epilogue_words.append(
        ppc_branch(high_epilogue_va + 4 * len(high_epilogue_words), 0x007C5584)
    )
    high_epilogue = ppc_words(*high_epilogue_words)
    cave_with_slack[0x200 : 0x200 + len(high_epilogue)] = high_epilogue

    scheduler_event_call_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x240
    scheduler_event_call_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BF1),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(24, 11, 0x2F60 + 0x3A8),
        ppc_lwz(12, 24, 0x50),
        ppc_stw(12, 11, 0x2F60 + 0x3AC),
        ppc_stw(4, 11, 0x2F60 + 0x3B0),
        ppc_mtctr(4),
        0x4E9E0421,  # original bdnzctrl at 0x0010ba74
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x3B4),
    ]
    scheduler_event_call_words.append(
        ppc_branch(scheduler_event_call_va + 4 * len(scheduler_event_call_words), 0x0010BA78)
    )
    scheduler_event_call = ppc_words(*scheduler_event_call_words)
    cave_with_slack[0x240 : 0x240 + len(scheduler_event_call)] = scheduler_event_call

    state_machine_epilogue_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x280
    state_machine_epilogue_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BE0),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x33C),
        ppc_stw(1, 11, 0x2F60 + 0x340),
        ppc_lwz(12, 1, 0x94),
        ppc_stw(12, 11, 0x2F60 + 0x344),
        ppc_stw(31, 11, 0x2F60 + 0x348),
        ppc_lwz(12, 31, 0x10F0),
        ppc_stw(12, 11, 0x2F60 + 0x34C),
        ppc_lwz(12, 31, 0x17DC),
        ppc_stw(12, 11, 0x2F60 + 0x350),
        ppc_addi(1, 1, 0x80),
    ]
    state_machine_epilogue_words.append(
        ppc_branch(state_machine_epilogue_va + 4 * len(state_machine_epilogue_words), 0x007C5E30)
    )
    state_machine_epilogue = ppc_words(*state_machine_epilogue_words)
    cave_with_slack[0x280 : 0x280 + len(state_machine_epilogue)] = state_machine_epilogue

    scheduler_event_inner_call_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x2C0
    scheduler_event_inner_call_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BF2),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(29, 11, 0x2F60 + 0x3B8),
        ppc_stw(30, 11, 0x2F60 + 0x3BC),
        ppc_stw(3, 11, 0x2F60 + 0x3C0),
        ppc_mtctr(3),
        0x4E9E0421,  # original bdnzctrl at 0x001220e4
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x3C4),
    ]
    scheduler_event_inner_call_words.append(
        ppc_branch(scheduler_event_inner_call_va + 4 * len(scheduler_event_inner_call_words), 0x001220E8)
    )
    scheduler_event_inner_call = ppc_words(*scheduler_event_inner_call_words)
    cave_with_slack[0x2C0 : 0x2C0 + len(scheduler_event_inner_call)] = scheduler_event_inner_call

    first_entry_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x300
    first_entry_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BE1),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(31, 11, 0x2F60 + 0x354),
        ppc_stw(29, 11, 0x2F60 + 0x358),
        ppc_stw(30, 11, 0x2F60 + 0x35C),
        ppc_lwz(3, 31, 0x6780),
        ppc_stw(3, 11, 0x2F60 + 0x360),
        ppc_addc(12, 3, 30),
        ppc_stw(12, 11, 0x2F60 + 0x364),
        ppc_lwz(12, 12, 0x08),
        ppc_stw(12, 11, 0x2F60 + 0x368),
    ]
    first_entry_words.append(
        ppc_branch(first_entry_va + 4 * len(first_entry_words), 0x00414A20)
    )
    first_entry = ppc_words(*first_entry_words)
    cave_with_slack[0x300 : 0x300 + len(first_entry)] = first_entry

    first_tick_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x340
    first_tick_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BE3),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(28, 11, 0x2F60 + 0x37C),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x384),
    ]
    first_tick_words.append(
        ppc_branch_link(first_tick_va + 4 * len(first_tick_words), 0x007C5CF4)
    )
    first_tick_words.extend([
        ppc_lis(11, 0x01A7),
        ppc_stw(3, 11, 0x2F60 + 0x380),
        ppc_lis(12, 0x0041),
        ppc_ori(12, 12, 0x4A70),
        ppc_mtlr(12),
    ])
    first_tick_words.append(
        ppc_branch(first_tick_va + 4 * len(first_tick_words), 0x00414A70)
    )
    first_tick = ppc_words(*first_tick_words)
    cave_with_slack[0x340 : 0x340 + len(first_tick)] = first_tick

    first_increment_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x390
    first_increment_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BE4),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x388),
        ppc_stw(29, 11, 0x2F60 + 0x38C),
        ppc_stw(30, 11, 0x2F60 + 0x390),
        ppc_stw(28, 11, 0x2F60 + 0x394),
        ppc_stw(31, 11, 0x2F60 + 0x398),
        0x33BD0001,  # original addic r29,r29,1 at 0x00414a70
    ]
    first_increment_words.append(
        ppc_branch(first_increment_va + 4 * len(first_increment_words), 0x00414A74)
    )
    first_increment = ppc_words(*first_increment_words)
    cave_with_slack[0x390 : 0x390 + len(first_increment)] = first_increment

    loop_epilogue_va = BAP0B_OUTER_CALLER_CAVE_VA + 0x3C0
    loop_epilogue_words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BE9),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x3E0),
        ppc_stw(1, 11, 0x2F60 + 0x3E4),
        ppc_lwz(12, 1, 0xA4),
        ppc_stw(12, 11, 0x2F60 + 0x3E8),
        ppc_stw(31, 11, 0x2F60 + 0x3EC),
        ppc_addi(1, 1, 0x90),
    ]
    loop_epilogue_words.append(
        ppc_branch(loop_epilogue_va + 4 * len(loop_epilogue_words), 0x00414AF4)
    )
    loop_epilogue = ppc_words(*loop_epilogue_words)
    cave_with_slack[0x3C0 : 0x3C0 + len(loop_epilogue)] = loop_epilogue
    return bytes(cave_with_slack)


SCHEDULER_INNER_SUBCALLS = [
    (0x002FEF9C, 0x0002BF20),
    (0x002FEFD8, 0x0029CFA4),
    (0x002FEFE4, 0x001BA42C),
    (0x002FEFE8, 0x00558F90),
    (0x002FEFF4, 0x005BE940),
    (0x002FF010, 0x0012F624),
    (0x002FF014, 0x00687364),
    (0x002FF018, 0x000CB628),
    (0x002FF01C, 0x0068720C),
    (0x002FF020, 0x000CB5D8),
    (0x002FF024, 0x00796E38),
    (0x002FF028, 0x000A62A0),
    (0x002FF034, 0x007968EC),
    (0x002FF038, 0x0079666C),
    (0x002FF040, 0x0012F788),
    (0x002FF044, 0x00818BB0),
    (0x002FF054, 0x00819498),
    (0x002FF060, 0x000CB628),
    (0x002FF074, 0x00687638),
    (0x002FF078, 0x000CB5D8),
    (0x002FF080, 0x001BA8A8),
    (0x002FF088, 0x0029D038),
    (0x002FF098, 0x00819498),
    (0x002FF0A4, 0x00818A4C),
    (0x002FF0B0, 0x0066C2D4),
    (0x002FF0D0, 0x00819604),
    (0x002FF0D8, 0x008196B0),
]


def scheduler_inner_trace_wrapper(
    cave_va: int,
    call_va: int,
    target_va: int,
    return_va: int,
) -> bytes:
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0BF6),
        ppc_stw(12, 11, 0x2F60),
    ]
    words.extend(ppc_load_imm32(12, call_va))
    words.append(ppc_stw(12, 11, 0x2F60 + 0x414))
    words.extend(ppc_load_imm32(12, target_va))
    words.append(ppc_stw(12, 11, 0x2F60 + 0x418))
    words.extend(ppc_load_imm32(12, return_va))
    words.append(ppc_stw(12, 11, 0x2F60 + 0x41C))
    words.extend(
        [
            ppc_stw(3, 11, 0x2F60 + 0x420),
            ppc_stw(4, 11, 0x2F60 + 0x424),
            ppc_stw(5, 11, 0x2F60 + 0x428),
            ppc_stw(31, 11, 0x2F60 + 0x42C),
            ppc_stw(30, 11, 0x2F60 + 0x430),
        ]
    )
    words.append(ppc_branch_link(cave_va + 4 * len(words), target_va))
    words.extend(
        [
            ppc_lis(11, 0x01A7),
            ppc_li(12, 0x0BF7),
            ppc_stw(12, 11, 0x2F60),
            ppc_stw(3, 11, 0x2F60 + 0x434),
        ]
    )
    words.append(ppc_branch(cave_va + 4 * len(words), return_va))
    return ppc_words(*words)


def scheduler_inner_trace_layout() -> tuple[dict[int, bytearray], dict[int, int]]:
    cave_blobs = {
        cave_va: bytearray(b"\x00" * SCHEDULER_INNER_TRACE_CAVE_SIZE)
        for cave_va in SCHEDULER_INNER_TRACE_CAVES
    }
    call_wrappers: dict[int, int] = {}
    cave_index = 0
    cursor = 0

    for call_va, target_va in SCHEDULER_INNER_SUBCALLS:
        if cursor % 0x10:
            cursor += 0x10 - (cursor % 0x10)
        if cave_index >= len(SCHEDULER_INNER_TRACE_CAVES):
            raise RuntimeError("not enough scheduler inner trace cave space")

        cave_va = SCHEDULER_INNER_TRACE_CAVES[cave_index]
        wrapper_va = cave_va + cursor
        wrapper = scheduler_inner_trace_wrapper(wrapper_va, call_va, target_va, call_va + 4)
        if cursor + len(wrapper) > SCHEDULER_INNER_TRACE_CAVE_SIZE:
            cave_index += 1
            cursor = 0
            if cave_index >= len(SCHEDULER_INNER_TRACE_CAVES):
                raise RuntimeError("not enough scheduler inner trace cave space")
            cave_va = SCHEDULER_INNER_TRACE_CAVES[cave_index]
            wrapper_va = cave_va
            wrapper = scheduler_inner_trace_wrapper(wrapper_va, call_va, target_va, call_va + 4)

        cave_blobs[cave_va][cursor : cursor + len(wrapper)] = wrapper
        call_wrappers[call_va] = wrapper_va
        cursor += len(wrapper)

    return cave_blobs, call_wrappers


def scheduler_inner_trace_patches() -> list[Patch]:
    cave_blobs, call_wrappers = scheduler_inner_trace_layout()
    patches = []
    for index, (call_va, target_va) in enumerate(SCHEDULER_INNER_SUBCALLS):
        wrapper_va = call_wrappers[call_va]
        patches.append(
            Patch(
                name=f"scheduler inner 0x002fef8c call {index} trace marker",
                va=call_va,
                old=ppc_words(ppc_branch_link(call_va, target_va)),
                new=ppc_words(ppc_branch(call_va, wrapper_va)),
                summary="diagnostic: record direct subcall progress inside scheduler inner callback 0x002fef8c",
            )
        )

    for cave_index, (cave_va, blob) in enumerate(cave_blobs.items()):
        patches.append(
            Patch(
                name=f"scheduler inner 0x002fef8c trace marker cave {cave_index}",
                va=cave_va,
                old=b"\x00" * SCHEDULER_INNER_TRACE_CAVE_SIZE,
                new=bytes(blob),
                summary="diagnostic: direct-call wrappers for scheduler inner callback 0x002fef8c",
            )
        )
    return patches


SCHEDULER_INNER_STEP_SITES = [
    # Entry after the TOC thunk and frame setup begins. r31 is not initialized yet.
    (0x002FEFA0, 0x0BF8, bytes.fromhex("3c60018e"), False),
    # First observed state gate after the scheduler row pointer has been computed.
    (0x002FEFF8, 0x0BF9, bytes.fromhex("887f001d"), True),
    # Entry to the hot nonzero +0x1d block; this block crashed before 0x002ff048.
    (0x002FF004, 0x0C00, bytes.fromhex("30610071"), True),
    # After the first direct-call cluster in the +0x1d block.
    (0x002FF02C, 0x0C01, bytes.fromhex("2c030000"), True),
    # After the conditional 0x007968ec/0x0079666c calls, before final two calls.
    (0x002FF03C, 0x0C02, bytes.fromhex("30610071"), True),
    # Return from FUN_00818bb0, before the second gate checks row flag +0x1d.
    (0x002FF048, 0x0BFA, bytes.fromhex("887f001d"), True),
    # Immediately before the notable FUN_0029d038 call, without wrapping the call.
    (0x002FF084, 0x0BFB, bytes.fromhex("30610070"), True),
    # Immediately after FUN_0029d038 returns.
    (0x002FF08C, 0x0BFC, bytes.fromhex("887f001c"), True),
    # Before the final optional completion branch.
    (0x002FF0BC, 0x0BFD, bytes.fromhex("3c60018e"), True),
    # Function epilogue.
    (0x002FF0EC, 0x0BFE, bytes.fromhex("38210090"), True),
]


def scheduler_inner_step_marker(
    cave_va: int,
    site_va: int,
    tag: int,
    original: bytes,
    include_r31_fields: bool,
) -> bytes:
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, tag),
        ppc_stw(12, 11, 0x2F60),
    ]
    words.extend(ppc_load_imm32(12, site_va))
    words.extend([
        ppc_stw(12, 11, 0x2F60 + 0x438),
        ppc_stw(1, 11, 0x2F60 + 0x43C),
        ppc_stw(31, 11, 0x2F60 + 0x440),
        ppc_stw(30, 11, 0x2F60 + 0x444),
        ppc_stw(3, 11, 0x2F60 + 0x448),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x44C),
    ])
    if include_r31_fields:
        words.extend([
            ppc_lbz(12, 31, 0x1C),
            ppc_stw(12, 11, 0x2F60 + 0x450),
            ppc_lbz(12, 31, 0x1D),
            ppc_stw(12, 11, 0x2F60 + 0x454),
            ppc_lbz(12, 31, 0x1E),
            ppc_stw(12, 11, 0x2F60 + 0x458),
            ppc_lwz(12, 31, 0x14),
            ppc_stw(12, 11, 0x2F60 + 0x45C),
        ])
    for index in range(0, len(original), 4):
        words.append(int.from_bytes(original[index : index + 4], "big"))
    words.append(ppc_branch(cave_va + 4 * len(words), site_va + len(original)))
    return ppc_words(*words)


def scheduler_inner_step_patches() -> list[Patch]:
    cave_blobs = {
        cave_va: bytearray(b"\x00" * SCHEDULER_INNER_STEP_CAVE_SIZE)
        for cave_va in SCHEDULER_INNER_STEP_CAVES
    }
    patches = []
    cave_index = 0
    cursor = 0
    for index, (site_va, tag, original, include_r31_fields) in enumerate(SCHEDULER_INNER_STEP_SITES):
        if cursor % 0x20:
            cursor += 0x20 - (cursor % 0x20)
        if cave_index >= len(SCHEDULER_INNER_STEP_CAVES):
            raise RuntimeError("not enough scheduler inner step marker cave space")

        cave_va = SCHEDULER_INNER_STEP_CAVES[cave_index]
        wrapper_va = cave_va + cursor
        marker = scheduler_inner_step_marker(wrapper_va, site_va, tag, original, include_r31_fields)
        if cursor + len(marker) > SCHEDULER_INNER_STEP_CAVE_SIZE:
            cave_index += 1
            cursor = 0
            if cave_index >= len(SCHEDULER_INNER_STEP_CAVES):
                raise RuntimeError("not enough scheduler inner step marker cave space")
            cave_va = SCHEDULER_INNER_STEP_CAVES[cave_index]
            wrapper_va = cave_va
            marker = scheduler_inner_step_marker(wrapper_va, site_va, tag, original, include_r31_fields)

        cave_blobs[cave_va][cursor : cursor + len(marker)] = marker
        patches.append(
            Patch(
                name=f"scheduler inner 0x002fef8c step marker {index}",
                va=site_va,
                old=original,
                new=ppc_words(ppc_branch(site_va, wrapper_va)),
                summary=(
                    "diagnostic: record fixed-point progress inside scheduler inner "
                    "callback 0x002fef8c without wrapping direct calls"
                ),
            )
        )
        cursor += len(marker)

    for cave_index, (cave_va, cave) in enumerate(cave_blobs.items()):
        patches.append(
            Patch(
                name=f"scheduler inner 0x002fef8c step marker cave {cave_index}",
                va=cave_va,
                old=b"\x00" * SCHEDULER_INNER_STEP_CAVE_SIZE,
                new=bytes(cave),
                summary="diagnostic: fixed-point scheduler inner callback markers",
            )
        )
    return patches


SCHEDULER_79666C_STEP_SITES = [
    # Entry after the TOC helper returns and before this function builds its frame.
    (0x00796674, 0x0C10, bytes.fromhex("f821ff81")),
    # After the early status helper pair, before the first branch gate.
    (0x00796684, 0x0C11, bytes.fromhex("2c030000")),
    # Optional timing/progress block entry.
    (0x0079668C, 0x0C12, bytes.fromhex("38600000")),
    # Return from 0x00687ab8, before saving r31.
    (0x00796694, 0x0C13, bytes.fromhex("607f0000")),
    # Return from 0x001213f0, before reading field +0x1408.
    (0x007966A4, 0x0C14, bytes.fromhex("80631408")),
    # Return from 0x0030ff48, before its zero/nonzero gate.
    (0x007966C0, 0x0C15, bytes.fromhex("2c030000")),
    # Return from 0x00121518, before its null gate.
    (0x007966D4, 0x0C16, bytes.fromhex("2c230000")),
    # Return from 0x007985d8, before preparing the 0x0079d8a4 argument.
    (0x007966E4, 0x0C17, bytes.fromhex("30630fa0")),
    # Global 0x019b71a0 init gate.
    (0x007966F0, 0x0C18, bytes.fromhex("3c60019b")),
    # Large init block entry when 0x019b71a0 is nonzero.
    (0x00796700, 0x0C19, bytes.fromhex("3c60019b")),
    # Return from the first init-block call, before storing its result.
    (0x0079671C, 0x0C1A, bytes.fromhex("309e44d8")),
    # After the bulk init call group, before the final two setup calls.
    (0x00796798, 0x0C1B, bytes.fromhex("3c6001a7")),
    # After the final two setup calls, before clearing init flags.
    (0x007967B0, 0x0C1C, bytes.fromhex("38600000")),
    # Epilogue after the final helper call.
    (0x007967C0, 0x0C1D, bytes.fromhex("38210080")),
]


def scheduler_79666c_step_marker(
    cave_va: int,
    site_va: int,
    tag: int,
    original: bytes,
) -> bytes:
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, tag),
        ppc_stw(12, 11, 0x2F60),
    ]
    words.extend(ppc_load_imm32(12, site_va))
    words.extend([
        ppc_stw(12, 11, 0x2F60 + 0x460),
        ppc_stw(1, 11, 0x2F60 + 0x464),
        ppc_stw(3, 11, 0x2F60 + 0x468),
        ppc_stw(30, 11, 0x2F60 + 0x46C),
        ppc_stw(31, 11, 0x2F60 + 0x470),
        ppc_mflr(12),
        ppc_stw(12, 11, 0x2F60 + 0x474),
    ])
    for index in range(0, len(original), 4):
        words.append(int.from_bytes(original[index : index + 4], "big"))
    words.append(ppc_branch(cave_va + 4 * len(words), site_va + len(original)))
    return ppc_words(*words)


def scheduler_79666c_step_patches() -> list[Patch]:
    cave_blobs = {
        cave_va: bytearray(b"\x00" * SCHEDULER_79666C_STEP_CAVE_SIZE)
        for cave_va in SCHEDULER_79666C_STEP_CAVES
    }
    patches = []
    cave_index = 0
    cursor = 0
    for index, (site_va, tag, original) in enumerate(SCHEDULER_79666C_STEP_SITES):
        if cursor % 0x20:
            cursor += 0x20 - (cursor % 0x20)
        if cave_index >= len(SCHEDULER_79666C_STEP_CAVES):
            raise RuntimeError("not enough scheduler 0x0079666c step marker cave space")

        cave_va = SCHEDULER_79666C_STEP_CAVES[cave_index]
        wrapper_va = cave_va + cursor
        marker = scheduler_79666c_step_marker(wrapper_va, site_va, tag, original)
        if cursor + len(marker) > SCHEDULER_79666C_STEP_CAVE_SIZE:
            cave_index += 1
            cursor = 0
            if cave_index >= len(SCHEDULER_79666C_STEP_CAVES):
                raise RuntimeError("not enough scheduler 0x0079666c step marker cave space")
            cave_va = SCHEDULER_79666C_STEP_CAVES[cave_index]
            wrapper_va = cave_va
            marker = scheduler_79666c_step_marker(wrapper_va, site_va, tag, original)

        cave_blobs[cave_va][cursor : cursor + len(marker)] = marker
        patches.append(
            Patch(
                name=f"scheduler callee 0x0079666c step marker {index}",
                va=site_va,
                old=original,
                new=ppc_words(ppc_branch(site_va, wrapper_va)),
                summary=(
                    "diagnostic: record fixed-point progress inside scheduler hot "
                    "callee 0x0079666c without wrapping direct calls"
                ),
            )
        )
        cursor += len(marker)

    for cave_index, (cave_va, cave) in enumerate(cave_blobs.items()):
        patches.append(
            Patch(
                name=f"scheduler callee 0x0079666c step marker cave {cave_index}",
                va=cave_va,
                old=b"\x00" * SCHEDULER_79666C_STEP_CAVE_SIZE,
                new=bytes(cave),
                summary="diagnostic: fixed-point scheduler hot-callee markers",
            )
        )
    return patches


SCHEDULER_79666C_BULK_CALLS = [
    (0x00796724, 0x0002BF20),
    (0x00796728, 0x007B420C),
    (0x0079672C, 0x007AF0B4),
    (0x00796730, 0x007AADC8),
    (0x00796734, 0x007B32D4),
    (0x00796738, 0x007D5158),
    (0x0079673C, 0x007F2400),
    (0x00796740, 0x0042B4A8),
    (0x00796744, 0x0042BF18),
    (0x00796748, 0x0042A750),
    (0x0079674C, 0x00B6F338),
    (0x00796750, 0x00B71088),
    (0x00796754, 0x00111AB0),
    (0x00796758, 0x00B6A588),
    (0x0079675C, 0x00123D00),
    (0x00796760, 0x00B69AB8),
    (0x00796764, 0x007D27CC),
    (0x00796768, 0x00B73534),
    (0x0079676C, 0x00B723DC),
    (0x00796770, 0x00B70124),
    (0x00796774, 0x00B70B70),
    (0x00796778, 0x0002BF20),
    (0x0079677C, 0x0002BF20),
    (0x00796780, 0x007BAEE4),
    (0x00796784, 0x0002BF20),
    (0x00796788, 0x00817780),
    (0x0079678C, 0x0002BF20),
    (0x00796790, 0x007D2500),
    (0x00796794, 0x007D250C),
]


def scheduler_79666c_bulk_call_wrapper(
    cave_va: int,
    call_va: int,
    target_va: int,
    index: int,
) -> bytes:
    return_va = call_va + 4
    entry_tag = 0x0C20 + index
    return_tag = 0x0C60 + index
    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, entry_tag),
        ppc_stw(12, 11, 0x2F60),
    ]
    words.extend(ppc_load_imm32(12, call_va))
    words.extend([
        ppc_stw(12, 11, 0x2F60 + 0x484),
    ])
    words.extend(ppc_load_imm32(12, target_va))
    words.extend([
        ppc_stw(12, 11, 0x2F60 + 0x488),
        ppc_stw(3, 11, 0x2F60 + 0x48C),
    ])
    words.append(ppc_branch_link(cave_va + 4 * len(words), target_va))
    words.extend([
        ppc_lis(11, 0x01A7),
        ppc_li(12, return_tag),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x490),
    ])
    words.extend(ppc_load_imm32(12, return_va))
    words.extend([
        ppc_mtlr(12),
    ])
    words.append(ppc_branch(cave_va + 4 * len(words), return_va))
    return ppc_words(*words)


def scheduler_79666c_bulk_call_patches() -> list[Patch]:
    cave_blobs = {
        cave_va: bytearray(b"\x00" * cave_size)
        for cave_va, cave_size in SCHEDULER_79666C_BULK_CALL_CAVES
    }
    patches = []
    cave_index = 0
    cursor = 0
    cave_va, cave_size = SCHEDULER_79666C_BULK_CALL_CAVES[cave_index]
    for index, (call_va, target_va) in enumerate(SCHEDULER_79666C_BULK_CALLS):
        if cursor % 0x10:
            cursor += 0x10 - (cursor % 0x10)
        wrapper_va = cave_va + cursor
        wrapper = scheduler_79666c_bulk_call_wrapper(wrapper_va, call_va, target_va, index)
        if cursor + len(wrapper) > cave_size:
            cave_index += 1
            if cave_index >= len(SCHEDULER_79666C_BULK_CALL_CAVES):
                raise RuntimeError("not enough scheduler 0x0079666c bulk-call cave space")
            cave_va, cave_size = SCHEDULER_79666C_BULK_CALL_CAVES[cave_index]
            cursor = 0
            wrapper_va = cave_va
            wrapper = scheduler_79666c_bulk_call_wrapper(wrapper_va, call_va, target_va, index)

        cave_blobs[cave_va][cursor : cursor + len(wrapper)] = wrapper
        patches.append(
            Patch(
                name=f"scheduler callee 0x0079666c bulk call marker {index}",
                va=call_va,
                old=ppc_words(ppc_branch_link(call_va, target_va)),
                new=ppc_words(ppc_branch(call_va, wrapper_va)),
                summary=(
                    "diagnostic: record entry/return for init-block direct calls "
                    "inside scheduler hot callee 0x0079666c"
                ),
            )
        )
        cursor += len(wrapper)

    for cave_index, (cave_va, cave_size) in enumerate(SCHEDULER_79666C_BULK_CALL_CAVES):
        patches.append(
            Patch(
                name=f"scheduler callee 0x0079666c bulk call marker cave {cave_index}",
                va=cave_va,
                old=b"\x00" * cave_size,
                new=bytes(cave_blobs[cave_va]),
                summary="diagnostic: init-block call wrappers for scheduler hot callee",
            )
        )
    return patches


def local_https_port_patches(port: int) -> list[Patch]:
    if port < 1 or port > 0xFFFF:
        raise ValueError(f"local HTTPS port out of range: {port}")
    if len(str(port)) > 4:
        raise ValueError(
            "SignOn URL format slot only fits local HTTPS ports up to 9999 "
            "while preserving signon.* hostnames"
        )

    patches = [
        Patch(
            name="SignOn HTTPS URL format port",
            va=SIGNON_URL_FORMAT_VA,
            old=SIGNON_URL_FORMAT_OLD,
            new=padded_ascii(f"https://www%d.%s:{port}%s", SIGNON_URL_FORMAT_SIZE),
            summary=(
                f"route SignOn HTTPS traffic to local TCP {port} while preserving "
                "signon.* hostnames"
            ),
        ),
        Patch(
            name="SignOn HTTPS path format leading slash",
            va=SIGNON_PATH_FORMAT_VA,
            old=SIGNON_PATH_FORMAT_OLD,
            new=padded_ascii(
                "/SignOn?platform=%s&build=%s",
                SIGNON_PATH_FORMAT_SIZE,
            ),
            summary="keep SignOn request path absolute after moving '/' out of the URL format",
        ),
        Patch(
            name="Demonware bdAuth HTTPS port",
            va=DEMONWARE_AUTH_HTTPS_PORT_VA,
            old=DEMONWARE_AUTH_HTTPS_PORT_OLD,
            new=ppc_words(ppc_li(7, port)),
            summary=f"route Demonware bdAuth HTTPS traffic to local TCP {port}",
        ),
    ]
    return patches


def bap0b_stage19_callback_arg_marker() -> bytes:
    cave_va = BAP0B_CALLBACK_ARGS_CAVE_VA
    call_va = 0x00BB8B04
    target_va = 0x00295794
    return_va = call_va + 4

    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0D00),
        ppc_stw(12, 11, 0x2F60),
    ]
    words.extend(ppc_load_imm32(12, call_va))
    words.extend([
        ppc_stw(12, 11, 0x2F60 + 0x500),
        ppc_stw(3, 11, 0x2F60 + 0x504),
        ppc_stw(10, 11, 0x2F60 + 0x508),
        ppc_stw(30, 11, 0x2F60 + 0x50C),
        ppc_stw(31, 11, 0x2F60 + 0x510),
    ])

    for reg, marker_offset in zip(range(4, 10), range(0x518, 0x548, 8)):
        words.append(ppc_std(reg, 11, 0x2F60 + marker_offset))

    for source_offset, marker_offset in zip(range(0, 0x38, 8), range(0x548, 0x580, 8)):
        words.extend([
            ppc_ld(12, 31, source_offset),
            ppc_std(12, 11, 0x2F60 + marker_offset),
        ])

    for source_offset, marker_offset in zip(range(0, 0x20, 4), range(0x580, 0x5A0, 4)):
        words.extend([
            ppc_lwz(12, 10, source_offset),
            ppc_stw(12, 11, 0x2F60 + marker_offset),
        ])

    words.append(ppc_branch_link(cave_va + 4 * len(words), target_va))
    words.extend([
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0D01),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x5A0),
    ])
    words.extend(ppc_load_imm32(12, return_va))
    words.extend([
        ppc_mtlr(12),
        ppc_branch(cave_va + 4 * len(words), return_va),
    ])
    return ppc_words(*words)


def bap0b_stage19_lookup_marker() -> bytes:
    cave_va = BAP0B_CALLBACK_ARGS_CAVE_VA + 0x100
    call_va = 0x00BB8AAC
    target_va = 0x0028D1D0
    return_va = call_va + 4

    words = [
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0CF0),
        ppc_stw(12, 11, 0x2F60),
    ]
    words.extend(ppc_load_imm32(12, call_va))
    words.extend([
        ppc_stw(12, 11, 0x2F60 + 0x5A8),
        ppc_stw(3, 11, 0x2F60 + 0x5AC),
        ppc_stw(30, 11, 0x2F60 + 0x5B0),
        ppc_stw(31, 11, 0x2F60 + 0x5B4),
    ])
    for source_offset, marker_offset in zip(range(0, 0x38, 8), range(0x5B8, 0x5F0, 8)):
        words.extend([
            ppc_ld(12, 31, source_offset),
            ppc_std(12, 11, 0x2F60 + marker_offset),
        ])
    words.append(ppc_branch_link(cave_va + 4 * len(words), target_va))
    words.extend([
        ppc_lis(11, 0x01A7),
        ppc_li(12, 0x0CF1),
        ppc_stw(12, 11, 0x2F60),
        ppc_stw(3, 11, 0x2F60 + 0x5F0),
    ])
    words.extend(ppc_load_imm32(12, return_va))
    words.extend([
        ppc_mtlr(12),
        ppc_branch(cave_va + 4 * len(words), return_va),
    ])
    return ppc_words(*words)


def bap0b_stage19_callback_arg_patches() -> list[Patch]:
    cave = bytearray(b"\x00" * BAP0B_CALLBACK_ARGS_CAVE_SIZE)
    callback_marker = bap0b_stage19_callback_arg_marker()
    lookup_marker = bap0b_stage19_lookup_marker()
    cave[0 : len(callback_marker)] = callback_marker
    cave[0x100 : 0x100 + len(lookup_marker)] = lookup_marker

    return [
        Patch(
            name="BAP 0x0b stage-19 callback lookup marker",
            va=0x00BB8AAC,
            old=ppc_words(ppc_branch_link(0x00BB8AAC, 0x0028D1D0)),
            new=ppc_words(ppc_branch(0x00BB8AAC, BAP0B_CALLBACK_ARGS_CAVE_VA + 0x100)),
            summary=(
                "diagnostic: record the lookup gate inside generated-completion "
                "stage-19 callback before it can skip row promotion"
            ),
        ),
        Patch(
            name="BAP 0x0b stage-19 callback argument marker",
            va=0x00BB8B04,
            old=ppc_words(ppc_branch_link(0x00BB8B04, 0x00295794)),
            new=ppc_words(ppc_branch(0x00BB8B04, BAP0B_CALLBACK_ARGS_CAVE_VA)),
            summary=(
                "diagnostic: record decoded generated-completion arguments before "
                "the investment/profile stage-row processor"
            ),
        ),
        Patch(
            name="BAP 0x0b stage-19 callback argument marker cave",
            va=BAP0B_CALLBACK_ARGS_CAVE_VA,
            old=b"\x00" * BAP0B_CALLBACK_ARGS_CAVE_SIZE,
            new=bytes(cave),
            summary="diagnostic: wrapper for generated-completion stage-row processor",
        ),
    ]


def bap0b_secondary_marker_patches() -> list[Patch]:
    return [
        Patch(
            name="BAP 0x0b primary-row retire entry marker",
            va=0x004188BC,
            old=bytes.fromhex("7c0802a6"),
            new=bytes.fromhex("48e58c54"),
            summary="diagnostic: record when the drained primary response row enters retirement/mirroring",
        ),
        Patch(
            name="BAP 0x0b primary-row retire return marker",
            va=0x00418B50,
            old=bytes.fromhex("63a30000"),
            new=bytes.fromhex("48e58a10"),
            summary="diagnostic: record whether primary-row retirement mirrors into the secondary queue",
        ),
        Patch(
            name="BAP 0x0b primary-row identity marker",
            va=0x00418914,
            old=bytes.fromhex("3fc0017d"),
            new=bytes.fromhex("48e58e10"),
            summary="diagnostic: record row pointer and first row words during primary-row retirement",
        ),
        Patch(
            name="BAP 0x0b secondary queue entry marker",
            va=0x004192C8,
            old=bytes.fromhex("7c0802a6"),
            new=bytes.fromhex("48e582f8"),
            summary="diagnostic: record when secondary queue processing starts",
        ),
        Patch(
            name="BAP 0x0b secondary row marker",
            va=0x00419544,
            old=bytes.fromhex("807d0004"),
            new=bytes.fromhex("48e580dc"),
            summary="diagnostic: record the secondary queue row before handler lookup",
        ),
        Patch(
            name="BAP 0x0b secondary class lookup marker",
            va=0x00419550,
            old=bytes.fromhex("60770000"),
            new=bytes.fromhex("48e58130"),
            summary="diagnostic: record the generated handler lookup result for the secondary row",
        ),
        Patch(
            name="BAP 0x0b secondary callback target marker",
            va=0x00419590,
            old=bytes.fromhex("7d0903a6"),
            new=bytes.fromhex("48e58130"),
            summary="diagnostic: record the secondary row callback target before bctrl",
        ),
        Patch(
            name="BAP 0x0b secondary callback return marker",
            va=0x00419598,
            old=bytes.fromhex("2c030000"),
            new=bytes.fromhex("48e58178"),
            summary="diagnostic: record the secondary row callback return value",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 0 marker",
            va=0x0041831C,
            old=bytes.fromhex("7c8903a6"),
            new=bytes.fromhex("48df68d4"),
            summary="diagnostic: record the first generated-completion virtual call target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 1 marker",
            va=0x0041837C,
            old=bytes.fromhex("7d2903a6"),
            new=bytes.fromhex("48df68a4"),
            summary="diagnostic: record the generated-completion schema decode call target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 2 marker",
            va=0x004183B4,
            old=bytes.fromhex("7d2903a6"),
            new=bytes.fromhex("48df689c"),
            summary="diagnostic: record the generated-completion handler call target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch call 3 marker",
            va=0x0041844C,
            old=bytes.fromhex("7cc903a6"),
            new=bytes.fromhex("48df6834"),
            summary="diagnostic: record the generated dispatch selected callback target",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch fallback call marker",
            va=0x00418480,
            old=bytes.fromhex("7ce903a6"),
            new=bytes.fromhex("48df6830"),
            summary="diagnostic: record the generated-completion fallback callback target",
        ),
        Patch(
            name="BAP 0x0b parser wrapper entry marker",
            va=0x0041A00C,
            old=bytes.fromhex("f821ff91"),
            new=ppc_words(ppc_branch(0x0041A00C, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x100)),
            summary="diagnostic: record BAP 0x0b parser wrapper entry arguments",
        ),
        Patch(
            name="BAP 0x0b parser wrapper return marker",
            va=0x0041A038,
            old=bytes.fromhex("e8010080"),
            new=ppc_words(ppc_branch(0x0041A038, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x150)),
            summary="diagnostic: record BAP 0x0b parser wrapper return value and volatile registers",
        ),
        Patch(
            name="BAP parser table lookup marker",
            va=0x0041502C,
            old=bytes.fromhex("7c64182e"),
            new=ppc_words(ppc_branch(0x0041502C, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x190)),
            summary="diagnostic: record BAP parser table lookup index, table base, and result pointer",
        ),
        Patch(
            name="BAP primary drain parser slot0 call marker",
            va=0x00418CF4,
            old=bytes.fromhex("4e9e0421"),
            new=ppc_words(ppc_branch(0x00418CF4, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x200)),
            summary="diagnostic: record primary drain slot0 call target, row fields, and return value",
        ),
        Patch(
            name="BAP primary retire epilogue return-address marker",
            va=0x00418B58,
            old=bytes.fromhex("382100a0"),
            new=ppc_words(ppc_branch(0x00418B58, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x280)),
            summary="diagnostic: record the saved caller LR before primary-row retire returns",
        ),
        Patch(
            name="BAP 0x0b caller after primary retire marker",
            va=0x007C4950,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x007C4950, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x300)),
            summary="diagnostic: record the caller state immediately after primary-row retirement returns",
        ),
        Patch(
            name="BAP 0x0b caller cleanup entry marker",
            va=0x007C4AA0,
            old=bytes.fromhex("82fa122c"),
            new=ppc_words(ppc_branch(0x007C4AA0, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x360)),
            summary="diagnostic: record whether the post-retire caller reaches its cleanup block",
        ),
        Patch(
            name="BAP 0x0b caller epilogue marker",
            va=0x007C4B94,
            old=bytes.fromhex("382100c0"),
            new=ppc_words(ppc_branch(0x007C4B94, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x3B0)),
            summary="diagnostic: record whether the post-retire caller returns normally",
        ),
        Patch(
            name="BAP 0x0b outer caller virtual call marker",
            va=0x007C4E24,
            old=bytes.fromhex("7c8903a6"),
            new=ppc_words(ppc_branch(0x007C4E24, BAP0B_OUTER_CALLER_CAVE_VA)),
            summary="diagnostic: record the next outer caller virtual target after BAP 0x0b handling",
        ),
        Patch(
            name="BAP 0x0b outer caller epilogue marker",
            va=0x007C4E94,
            old=bytes.fromhex("382100c0"),
            new=ppc_words(ppc_branch(0x007C4E94, BAP0B_OUTER_CALLER_CAVE_VA + 0x80)),
            summary="diagnostic: record whether the outer BAP pump caller returns normally",
        ),
        Patch(
            name="BAP 0x0b high caller after outer pump marker",
            va=0x007C53C8,
            old=bytes.fromhex("2c030000"),
            new=ppc_words(ppc_branch(0x007C53C8, BAP0B_OUTER_CALLER_CAVE_VA + 0x120)),
            summary="diagnostic: record the higher bootflow caller after the outer BAP pump returns",
        ),
        Patch(
            name="BAP 0x0b high caller profile/status call marker",
            va=0x007C53D8,
            old=bytes.fromhex("4bffeee9"),
            new=ppc_words(ppc_branch(0x007C53D8, BAP0B_OUTER_CALLER_CAVE_VA + 0x180)),
            summary="diagnostic: record the 0x007c42c0 call/return after the BAP pump succeeds",
        ),
        Patch(
            name="BAP 0x0b high caller epilogue marker",
            va=0x007C5580,
            old=bytes.fromhex("382100a0"),
            new=ppc_words(ppc_branch(0x007C5580, BAP0B_OUTER_CALLER_CAVE_VA + 0x200)),
            summary="diagnostic: record whether the higher BAP/profile caller returns normally",
        ),
        Patch(
            name="BAP 0x0b state-machine epilogue marker",
            va=0x007C5E2C,
            old=bytes.fromhex("38210080"),
            new=ppc_words(ppc_branch(0x007C5E2C, BAP0B_OUTER_CALLER_CAVE_VA + 0x280)),
            summary="diagnostic: record the saved LR when the BAP/profile state machine tick returns",
        ),
        Patch(
            name="BAP 0x0b bootflow first loop entry marker",
            va=0x00414A1C,
            old=bytes.fromhex("807f6780"),
            new=ppc_words(ppc_branch(0x00414A1C, BAP0B_OUTER_CALLER_CAVE_VA + 0x300)),
            summary="diagnostic: record the caller loop slot selected after the state-machine tick returns",
        ),
        Patch(
            name="BAP 0x0b bootflow first loop tick marker",
            va=0x00414A6C,
            old=bytes.fromhex("483b1289"),
            new=ppc_words(ppc_branch(0x00414A6C, BAP0B_OUTER_CALLER_CAVE_VA + 0x340)),
            summary="diagnostic: record the first bootflow loop object tick call and return",
        ),
        Patch(
            name="BAP 0x0b bootflow first loop increment marker",
            va=0x00414A70,
            old=bytes.fromhex("33bd0001"),
            new=ppc_words(ppc_branch(0x00414A70, BAP0B_OUTER_CALLER_CAVE_VA + 0x390)),
            summary="diagnostic: record first bootflow loop state immediately after an object tick returns",
        ),
        Patch(
            name="BAP 0x0b bootflow caller epilogue marker",
            va=0x00414AF0,
            old=bytes.fromhex("38210090"),
            new=ppc_words(ppc_branch(0x00414AF0, BAP0B_OUTER_CALLER_CAVE_VA + 0x3C0)),
            summary="diagnostic: record whether the bootflow caller exits normally after the loop",
        ),
        Patch(
            name="scheduler optional global callback marker",
            va=0x0010BA08,
            old=bytes.fromhex("7c6903a6"),
            new=ppc_words(ppc_branch(0x0010BA08, BAP0B_OUTER_CALLER_CAVE_VA + 0xC0)),
            summary="diagnostic: record the scheduler/global indirect callback target before calling it",
        ),
        Patch(
            name="scheduler event callback marker",
            va=0x0010BA70,
            old=bytes.fromhex("7c8903a6"),
            new=ppc_words(ppc_branch(0x0010BA70, BAP0B_OUTER_CALLER_CAVE_VA + 0x240)),
            summary="diagnostic: record the scheduler event callback target before calling it",
        ),
        Patch(
            name="scheduler event inner callback marker",
            va=0x001220E0,
            old=bytes.fromhex("7c6903a6"),
            new=ppc_words(ppc_branch(0x001220E0, BAP0B_OUTER_CALLER_CAVE_VA + 0x2C0)),
            summary="diagnostic: record the first indirect target inside the scheduler event callback",
        ),
        Patch(
            name="scheduler event post-inner state marker",
            va=0x001220E8,
            old=bytes.fromhex("807e0008"),
            new=ppc_words(ppc_branch(0x001220E8, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x1C0)),
            summary="diagnostic: record scheduler event state after its first inner callback returns",
        ),
        Patch(
            name="scheduler event completion entry marker",
            va=0x0012210C,
            old=bytes.fromhex("809d0010"),
            new=ppc_words(ppc_branch(0x0012210C, BAP0B_GENERATED_DISPATCH_CAVE_VA + 0x2C0)),
            summary="diagnostic: record scheduler event completion block entry state",
        ),
        Patch(
            name="scheduler event completion lookup marker",
            va=0x00122174,
            old=bytes.fromhex("4bfffccd"),
            new=ppc_words(ppc_branch(0x00122174, BAP0B_OUTER_CALLER_CAVE_VA + 0xF0)),
            summary="diagnostic: record the scheduler event completion lookup arguments and return",
        ),
        Patch(
            name="BAP 0x0b secondary queue marker cave",
            va=BAP0B_SECONDARY_QUEUE_CAVE_VA,
            old=b"\x00" * 0x250,
            new=add_bap0b_row_identity_marker(bytes.fromhex(
                "3d6001a739400b50914b2f60906b307881830120918b307c81832124918b3080818321b8918b3084"
                "7c0802a64b1a73846000000060000000600000006000000060000000600000006000000060000000"
                "3d6001a739400b51914b2f6093ab3088819f0120918b308c819f2124918b3090819f21b8918b3094"
                "819f21b4918b309863a300004b1a75c0600000006000000060000000600000006000000060000000"
                "600000006000000060000000600000003d6001a739400b52914b2f60906b309c81830120918b30a0"
                "818321b8918b30a4818321b4918b30a88183008c918b30ac7c0802a64b1a7cd86000000060000000"
                "60000000600000006000000060000000600000006000000060000000600000003d6001a739400b54"
                "914b2f6093ab30b0819d0004918b30b4819d0008918b30b8819d0010918b30bc819d0014918b30c0"
                "807d00044b1a7ef46000000060000000600000006000000060000000600000006000000060000000"
                "60000000600000003d6001a739400b55914b2f60906b30c493ab30c84b1a7ec06000000060000000"
                "60000000600000006000000060000000600000006000000060000000600000003d6001a739400b56"
                "914b2f60910b30cc912b30d090cb30d492eb30d893ab30dc7d0903a64b1a7eb06000000060000000"
                "60000000600000006000000060000000600000006000000060000000600000003d6001a739400b57"
                "914b2f60906b30e04b1a7e7c60000000600000006000000060000000600000006000000060000000"
                "60000000600000006000000060000000"
            )),
            summary="diagnostic: preserve secondary queue behavior while writing markers at 0x1a72f60",
        ),
        Patch(
            name="BAP 0x0b generated completion dispatch marker cave",
            va=BAP0B_GENERATED_DISPATCH_CAVE_VA,
            old=b"\x00" * 0x400,
            new=add_bap0b_generated_dispatch_markers(b""),
            summary="diagnostic: preserve generated-completion virtual calls while writing call-target markers",
        ),
        Patch(
            name="BAP 0x0b outer caller marker cave",
            va=BAP0B_OUTER_CALLER_CAVE_VA,
            old=b"\x00" * 0x400,
            new=add_bap0b_outer_caller_markers(b""),
            summary="diagnostic: preserve outer/high/stage-loop callers while writing post-retire markers",
        ),
    ]


def default_usrdir() -> pathlib.Path:
    return (
        pathlib.Path.home()
        / "Library/Application Support/rpcs3/dev_hdd0/game"
        / DESTINY_GAME_ID
        / "USRDIR"
    )


def encode_li(register: int, value: int) -> bytes:
    if not 0 <= value <= 0x7FFF:
        raise ValueError("the current one-instruction patch only supports values 0..32767")
    if not 0 <= register <= 31:
        raise ValueError(f"invalid PowerPC register r{register}")
    word = 0x38000000 | (register << 21) | value  # addi rD,r0,value
    return word.to_bytes(4, "big")


def va_to_file_offset(va: int) -> int:
    return va - FIRST_LOAD_VADDR


def normalize_pem(data: bytes) -> bytes:
    text = data.decode("ascii").strip()
    lines = [
        line.rstrip()
        for line in text.replace("\r\n", "\n").replace("\r", "\n").split("\n")
    ]
    return ("\r\n".join(lines) + "\r\n").encode("ascii")


def apply_patches(data: bytearray, patches: list[Patch]) -> tuple[bool, list[dict[str, object]]]:
    changed = False
    manifest_patches: list[dict[str, object]] = []

    for patch in patches:
        if len(patch.old) != len(patch.new):
            raise RuntimeError(
                f"patch {patch.name} has mismatched sizes: "
                f"old={len(patch.old)} new={len(patch.new)}"
            )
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
            status = "already"
        else:
            changed = True
            print(
                f"{patch.name}: VA {patch.va:#x} "
                f"{actual.hex()} -> {patch.new.hex()} ({patch.summary})"
            )
            data[offset : offset + len(patch.old)] = patch.new
            status = "applied"

        manifest_patches.append({
            "name": patch.name,
            "va": f"{patch.va:#x}",
            "file_offset": f"{offset:#x}",
            "old": patch.old.hex(),
            "new": patch.new.hex(),
            "summary": patch.summary,
            "status": status,
        })

    return changed, manifest_patches


def replace_ca_bundle(
    data: bytearray,
    ca_cert: pathlib.Path,
) -> tuple[bool, dict[str, object]]:
    cert_bytes = normalize_pem(ca_cert.read_bytes())
    if not cert_bytes.startswith(b"-----BEGIN CERTIFICATE-----\r\n"):
        raise RuntimeError(f"{ca_cert} does not look like a PEM certificate")
    if len(cert_bytes) + 1 > TLS_CA_BUNDLE_MAX_LEN:
        raise RuntimeError(
            f"{ca_cert} is {len(cert_bytes)} bytes; embedded CA slot only has "
            f"{TLS_CA_BUNDLE_MAX_LEN - 1} usable bytes"
        )

    offset = va_to_file_offset(TLS_CA_BUNDLE_VA)
    replacement = cert_bytes + b"\x00"
    replacement += b"\x00" * (TLS_CA_BUNDLE_MAX_LEN - len(replacement))
    current = bytes(data[offset : offset + TLS_CA_BUNDLE_MAX_LEN])

    if current == replacement:
        status = "already"
        changed = False
        print(f"TLS CA bundle: already patched ({ca_cert})")
    else:
        header = bytes(data[offset : offset + len("-----BEGIN CERTIFICATE-----")])
        if header != b"-----BEGIN CERTIFICATE-----":
            raise RuntimeError(
                f"unexpected embedded CA bundle bytes at VA {TLS_CA_BUNDLE_VA:#x}: {header.hex()}"
            )
        data[offset : offset + TLS_CA_BUNDLE_MAX_LEN] = replacement
        status = "applied"
        changed = True
        print(
            f"TLS CA bundle: VA {TLS_CA_BUNDLE_VA:#x} "
            f"embedded trust root -> {ca_cert} ({len(cert_bytes)} bytes)"
        )

    return changed, {
        "name": "TLS CA bundle",
        "va": f"{TLS_CA_BUNDLE_VA:#x}",
        "file_offset": f"{offset:#x}",
        "source": str(ca_cert),
        "bytes": len(cert_bytes),
        "summary": "replace embedded SignOn trust root",
        "status": status,
    }


def patch_eboot(
    source: pathlib.Path,
    output: pathlib.Path,
    demonware_port: int,
    voice_port: int,
    local_https_port: int | None,
    ca_cert: pathlib.Path | None,
    patch_tls_callback: bool,
    patch_demonware_auth: bool,
    patch_demonware_auth_result: bool,
    patch_content_manifest_signature: bool,
    patch_content_manifest_defaults: bool,
    patch_world_transition_dlc_rejection: bool,
    patch_bap0b_secondary_markers: bool,
    patch_bap0b_dispatch_markers: bool,
    patch_bap_secondary_router_markers: bool,
    patch_bap_sim_event_markers: bool,
    patch_bap_type11_builder_markers: bool,
    patch_bap_route_state_markers: bool,
    patch_bap_route_copy_markers: bool,
    patch_bap_route_build_markers: bool,
    patch_bap_route_source_markers: bool,
    patch_bap_route_dispatch_markers: bool,
    patch_bap_id0b_threshold_zero: bool,
    patch_bap_id0b_threshold: int | None,
    patch_bap_id0b_direct_gate_markers: bool,
    patch_bap_route_progress_callback_markers: bool,
    patch_bap_route_progress_tick_markers: bool,
    patch_bap_route_selection_markers: bool,
    patch_bap_slice_dispatch_markers: bool,
    patch_bap_activity_state_markers: bool,
    patch_bap_direct12d_markers: bool,
    patch_bap_push_dispatch_markers: bool,
    patch_bap_09_handler_markers: bool,
    patch_bap_1b_parser_markers: bool,
    patch_signon_success_markers: bool,
    patch_signon_pump_markers: bool,
    patch_signon_direct_auth_gate: bool,
    patch_signon_stage6_detail_markers: bool,
    patch_signon_detail_parse_markers: bool,
    patch_signon_auth_consumer_markers: bool,
    patch_signon_auth_machine_markers: bool,
    patch_signon_public_flag_gate_markers: bool,
    patch_bootflow_transition_markers: bool,
    patch_bap_world_goal_markers: bool,
    patch_bap_event_queue_markers: bool,
    patch_raw_event_queue_markers: bool,
    patch_bap0b_ingress_markers: bool,
    patch_bap0b_validator_markers: bool,
    patch_bap_event_apply_markers: bool,
    patch_raw_1d_gate_markers: bool,
    patch_raw_1d_state_machine_markers: bool,
    patch_activity_terminal_helper_markers: bool,
    patch_activity_state6_writer_markers: bool,
    patch_activity_state6_late_writer_markers: bool,
    patch_activity_peer_leave_runtime_hold: bool,
    patch_activity_peer_leave_force_hold: bool,
    patch_activity_peer_leave_entry_markers: bool,
    patch_activity_send_kind_callsite_markers: bool,
    patch_activity_transport_send_markers: bool,
    patch_activity_transport_kind0e_lr_body: bool,
    patch_activity_transport_state6_writer_body: bool,
    patch_activity_terminal_helper_force_false: bool,
    patch_activity_terminal_helper_force_false_after_first: bool,
    patch_scheduler_inner_markers: bool,
    patch_scheduler_inner_step_markers: bool,
    patch_scheduler_79666c_step_markers: bool,
    patch_scheduler_79666c_bulk_call_markers: bool,
    patch_bap0b_stage19_arg_markers: bool,
    activity_identity_override: str | None,
    activity_initial_slice_index: int | None,
    skip_local_port_patches: bool,
    dry_run: bool,
    manifest: pathlib.Path | None,
) -> None:
    terminal_helper_patch_count = sum(
        (
            patch_activity_terminal_helper_markers,
            patch_activity_terminal_helper_force_false,
            patch_activity_terminal_helper_force_false_after_first,
        )
    )
    if terminal_helper_patch_count > 1:
        raise ValueError(
            "activity terminal-helper diagnostics patch the same instruction; "
            "enable only one"
        )
    if activity_identity_override and (
        patch_raw_1d_gate_markers
        or patch_raw_1d_state_machine_markers
        or patch_activity_terminal_helper_markers
        or patch_activity_terminal_helper_force_false_after_first
        or patch_activity_state6_late_writer_markers
    ):
        raise ValueError(
            "--activity-identity-override reuses the proven 0x010d8ec0 "
            "activity diagnostic cave; enable it separately from raw-1d, "
            "terminal-helper, and late state-6 writer marker sets"
        )
    transport_entry_patch_count = sum(
        (
            patch_activity_transport_send_markers,
            patch_activity_transport_kind0e_lr_body,
            patch_activity_transport_state6_writer_body,
        )
    )
    if transport_entry_patch_count > 1:
        raise ValueError(
            "activity transport-entry diagnostics patch the same instruction; "
            "enable only one"
        )
    if patch_activity_transport_state6_writer_body and not patch_activity_state6_writer_markers:
        if not patch_activity_state6_late_writer_markers:
            raise ValueError(
                "--patch-activity-transport-state6-writer-body requires a "
                "state-6 writer marker set"
            )
    if patch_activity_state6_writer_markers and patch_activity_state6_late_writer_markers:
        raise ValueError(
            "full and late-only activity state-6 writer markers patch the same sites"
        )
    if patch_activity_peer_leave_runtime_hold and patch_activity_peer_leave_force_hold:
        raise ValueError(
            "--patch-activity-peer-leave-runtime-hold and "
            "--patch-activity-peer-leave-force-hold patch the same callsites"
        )
    if (patch_activity_state6_writer_markers or patch_activity_state6_late_writer_markers) and (
        patch_raw_1d_gate_markers or patch_raw_1d_state_machine_markers
    ):
        raise ValueError(
            "activity state-6 writer markers reuse raw-1d marker cave space; "
            "enable them separately from raw-1d marker sets"
        )
    if patch_activity_state6_late_writer_markers and (
        patch_activity_terminal_helper_markers
        or patch_activity_terminal_helper_force_false_after_first
    ):
        raise ValueError(
            "--patch-activity-state6-late-writer-markers reuses the terminal-helper "
            "cave at 0x010d8ec0; enable those diagnostics separately"
        )
    if patch_activity_peer_leave_runtime_hold and (
        patch_raw_1d_gate_markers or patch_raw_1d_state_machine_markers
    ):
        raise ValueError(
            "--patch-activity-peer-leave-runtime-hold reuses raw-1d marker cave "
            "space at 0x010d9040; enable it separately from raw-1d marker sets"
        )
    if patch_scheduler_inner_markers and (
        patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
        or patch_bap0b_stage19_arg_markers
    ):
        raise ValueError(
            "--patch-scheduler-inner-markers reuses the fixed-point marker caves; "
            "enable either broad wrapping or fixed-point markers, not both"
        )
    if patch_scheduler_inner_step_markers and patch_scheduler_79666c_step_markers:
        raise ValueError(
            "--patch-scheduler-inner-step-markers and --patch-scheduler-79666c-step-markers "
            "reuse the same known-good cave space; enable only one"
        )
    if patch_bap0b_secondary_markers and patch_scheduler_79666c_bulk_call_markers:
        raise ValueError(
            "--patch-bap0b-secondary-markers and --patch-scheduler-79666c-bulk-call-markers "
            "reuse BAP marker cave space; enable only one"
        )
    if patch_bap0b_dispatch_markers and (
        patch_bap0b_secondary_markers
        or patch_scheduler_79666c_bulk_call_markers
        or patch_bap_secondary_router_markers
    ):
        raise ValueError(
            "--patch-bap0b-dispatch-markers reuses BAP generated-dispatch cave space; "
            "enable it separately from secondary, secondary-router, or bulk-call marker sets"
        )
    if patch_bap_secondary_router_markers and (
        patch_bap0b_secondary_markers
        or patch_scheduler_79666c_bulk_call_markers
    ):
        raise ValueError(
            "--patch-bap-secondary-router-markers reuses BAP generated-dispatch cave space; "
            "enable it separately from secondary or bulk-call marker sets"
        )
    if patch_bap0b_stage19_arg_markers and (
        patch_bap0b_secondary_markers or patch_scheduler_79666c_bulk_call_markers
    ):
        raise ValueError(
            "--patch-bap0b-stage19-arg-markers reuses BAP marker cave space; "
            "enable it separately from secondary or bulk-call marker sets"
        )
    if patch_bap0b_ingress_markers and (
        patch_bap0b_secondary_markers
        or patch_scheduler_79666c_bulk_call_markers
        or patch_bap0b_stage19_arg_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap0b-ingress-markers reuses BAP ingress and fixed-point cave space; "
            "enable it separately from secondary, scheduler, bulk-call, or stage19 marker sets"
        )
    if patch_bap0b_validator_markers and (
        patch_bap_sim_event_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap0b-validator-markers reuses a fixed-point marker cave; "
            "enable it separately from simulation-event or scheduler marker sets"
        )
    if patch_bap_sim_event_markers and (
        patch_bap0b_validator_markers
        or patch_bap0b_secondary_markers
        or patch_bap_event_apply_markers
        or patch_bap_event_queue_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
        or patch_scheduler_79666c_bulk_call_markers
    ):
        raise ValueError(
            "--patch-bap-sim-event-markers reuses fixed-point marker caves; "
            "enable it separately from validator, secondary, event-apply, "
            "event-queue, or scheduler marker sets"
        )
    if patch_bap_type11_builder_markers and patch_scheduler_inner_markers:
        raise ValueError(
            "--patch-bap-type11-builder-markers reuses a fixed-point marker cave; "
            "enable it separately from broad scheduler-inner markers"
        )
    if patch_bap_event_queue_markers and patch_scheduler_inner_markers:
        raise ValueError(
            "--patch-bap-event-queue-markers reuses a fixed-point marker cave; "
            "enable it separately from broad scheduler-inner markers"
        )
    if patch_raw_event_queue_markers and (
        patch_bap_event_queue_markers
        or patch_bap_world_goal_markers
        or patch_scheduler_inner_markers
    ):
        raise ValueError(
            "--patch-raw-event-queue-markers reuses the event-queue marker cave; "
            "enable it separately from event-queue, world-goal, or broad scheduler-inner markers"
        )
    if patch_bap_world_goal_markers and (
        patch_bap_event_queue_markers
        or patch_raw_event_queue_markers
        or patch_scheduler_inner_markers
    ):
        raise ValueError(
            "--patch-bap-world-goal-markers reuses a fixed-point marker cave; "
            "enable it separately from event-queue/raw-event or broad scheduler-inner markers"
        )
    if patch_bap_world_goal_markers:
        raise ValueError(
            "--patch-bap-world-goal-markers is disabled: the current trampoline "
            "build crashed before SignOn/BAP traffic during the 2026-05-11 runtime "
            "probe. Rework it before using this marker set again."
        )
    if patch_bap_09_handler_markers and (
        patch_bap_event_queue_markers
        or patch_raw_event_queue_markers
        or patch_bap_world_goal_markers
        or patch_scheduler_inner_markers
    ):
        raise ValueError(
            "--patch-bap-09-handler-markers reuses the event-queue marker cave "
            "at 0x01273cb0; enable it separately from event-queue, raw-event, "
            "world-goal, or broad scheduler-inner marker sets"
        )
    if patch_bap_event_apply_markers and (
        patch_bap0b_secondary_markers
        or patch_scheduler_79666c_bulk_call_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-event-apply-markers reuses BAP outer-caller and fixed-point cave space; "
            "enable it separately from secondary, scheduler, or bulk-call marker sets"
        )
    if patch_bap_route_state_markers and (
        patch_bap_event_apply_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-state-markers reuses fixed-point "
            "marker cave space; enable it separately from event-apply, "
            "slice-dispatch, 0x12d, activity-state, push-dispatch, or scheduler marker sets"
        )
    if patch_bap_route_copy_markers and (
        patch_bap0b_ingress_markers
        or patch_bap_route_source_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-copy-markers reuses the decoded-result/fixed-point "
            "marker cave at 0x01272430; enable it separately from ingress, "
            "route-source, or scheduler marker sets"
        )
    if patch_bap_route_build_markers and patch_bap_route_copy_markers:
        raise ValueError(
            "--patch-bap-route-build-markers and --patch-bap-route-copy-markers "
            "share the compact route marker slots; enable only one at a time"
        )
    if patch_bap_route_build_markers and (
        patch_bap0b_validator_markers
        or patch_bap_sim_event_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-build-markers reuses the validator/fixed-point "
            "marker cave at 0x01272c00; enable it separately from validator, "
            "simulation-event, or scheduler marker sets"
        )
    if patch_bap_route_dispatch_markers and (
        patch_bap_type11_builder_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-dispatch-markers reuses the type11-builder/fixed-point "
            "marker cave at 0x01273440; enable it separately from type11-builder "
            "or scheduler marker sets"
        )
    if patch_bap_id0b_direct_gate_markers and (
        patch_bap_event_apply_markers
        or patch_bap_route_state_markers
        or patch_bap_route_progress_callback_markers
        or patch_bap_route_progress_tick_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-id0b-direct-gate-markers reuses fixed-point "
            "marker cave space at 0x01270d10; enable it separately from "
            "event-apply, route-state, route-progress, route-progress-tick, slice-dispatch, "
            "0x12d, activity-state, push-dispatch, or scheduler marker sets"
        )
    if patch_bap_route_progress_callback_markers and (
        patch_bap_route_state_markers
        or patch_bap_route_progress_tick_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-progress-callback-markers reuses fixed-point "
            "marker cave space; enable it separately from route-state, "
            "route-progress-tick, slice-dispatch, 0x12d, activity-state, push-dispatch, or "
            "scheduler marker sets"
        )
    if patch_bap_route_progress_tick_markers and (
        patch_bap_route_state_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-progress-tick-markers reuses fixed-point "
            "marker cave space; enable it separately from route-state, "
            "slice-dispatch, 0x12d, activity-state, push-dispatch, or scheduler marker sets"
        )
    if patch_bap_route_selection_markers and (
        patch_bap_event_apply_markers
        or patch_bap_route_state_markers
        or patch_bap_id0b_direct_gate_markers
        or patch_bap_route_progress_callback_markers
        or patch_bap_route_progress_tick_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_bootflow_transition_markers
        or patch_signon_auth_consumer_markers
        or patch_signon_auth_machine_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-selection-markers reuses fixed-point marker cave "
            "space at 0x01270d10; enable it separately from event-apply, "
            "route-state, id0b-direct-gate, route-progress, slice-dispatch, "
            "0x12d, activity-state, push-dispatch, bootflow, SignOn auth, or "
            "scheduler marker sets"
        )
    if patch_raw_1d_state_machine_markers and (
        patch_raw_1d_gate_markers
        or patch_activity_terminal_helper_markers
        or patch_bap_event_apply_markers
        or patch_bap_route_state_markers
        or patch_bap_id0b_direct_gate_markers
        or patch_bap_route_progress_callback_markers
        or patch_bap_route_progress_tick_markers
        or patch_bap_route_selection_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_bootflow_transition_markers
        or patch_signon_auth_consumer_markers
        or patch_signon_auth_machine_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-raw-1d-state-machine-markers reuses fixed-point marker "
            "cave space; enable it separately from raw-1d-gate, event-apply, "
            "route-state, id0b-direct-gate, route-progress, slice-dispatch, "
            "0x12d, activity-state, push-dispatch, bootflow, SignOn auth, or "
            "scheduler marker sets"
        )
    if patch_activity_terminal_helper_markers and patch_raw_1d_gate_markers:
        raise ValueError(
            "--patch-activity-terminal-helper-markers reuses the raw-1d marker "
            "cave at 0x010d8ec0; enable it separately from raw-1d-gate markers"
        )
    if patch_bap_route_source_markers and (
        patch_bap0b_ingress_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-route-source-markers reuses the decoded-result/fixed-point "
            "marker cave at 0x01272430; enable it separately from ingress or "
            "scheduler marker sets"
        )
    if patch_bap_slice_dispatch_markers and (
        patch_bap_event_apply_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-slice-dispatch-markers reuses fixed-point marker cave space; "
            "enable it separately from event-apply, 0x12d, activity-state, push-dispatch, or scheduler marker sets"
        )
    if patch_bap_activity_state_markers and (
        patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or
        patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-activity-state-markers reuses fixed-point marker cave space; "
            "enable it separately from direct-0x12d, push-dispatch, or scheduler marker sets"
        )
    if patch_bap_direct12d_markers and (
        patch_bap_push_dispatch_markers
        or
        patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-direct12d-markers reuses fixed-point marker cave space; "
            "enable it separately from push-dispatch or scheduler marker sets"
        )
    if patch_bap_push_dispatch_markers and (
        patch_bap_event_apply_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-push-dispatch-markers reuses fixed-point marker cave space; "
            "enable it separately from event-apply or scheduler marker sets"
        )
    if patch_bap_1b_parser_markers and (
        patch_bap0b_ingress_markers
        or patch_bap0b_validator_markers
        or patch_bap_sim_event_markers
        or patch_bap_route_build_markers
        or patch_bap_route_dispatch_markers
        or patch_bap_type11_builder_markers
        or patch_bap_route_copy_markers
        or patch_bap_route_source_markers
        or patch_signon_success_markers
        or patch_signon_pump_markers
        or patch_signon_stage6_detail_markers
        or patch_signon_detail_parse_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bap-1b-parser-markers reuses decoded-result/validator "
            "marker caves at 0x01272430, 0x01272c00, and 0x01273440; "
            "enable it separately from ingress, validator, simulation-event, "
            "route-build/dispatch/copy/source, type11-builder, SignOn "
            "success/pump/stage6-detail/detail-parse, or scheduler marker sets"
        )
    if patch_bootflow_transition_markers and (
        patch_bap_route_state_markers
        or patch_bap_id0b_direct_gate_markers
        or patch_bap_route_progress_callback_markers
        or patch_bap_route_progress_tick_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-bootflow-transition-markers reuses fixed-point marker "
            "cave space at 0x01270d10; enable it separately from route-state, "
            "id0b-direct-gate, route-progress, slice-dispatch, 0x12d, "
            "activity-state, push-dispatch, or scheduler marker sets"
        )
    if patch_signon_auth_consumer_markers and (
        patch_bootflow_transition_markers
        or patch_signon_auth_machine_markers
        or patch_bap_route_state_markers
        or patch_bap_id0b_direct_gate_markers
        or patch_bap_route_progress_callback_markers
        or patch_bap_route_progress_tick_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-signon-auth-consumer-markers reuses fixed-point marker "
            "cave space at 0x01270d10; enable it separately from auth-machine, "
            "bootflow, route-state, id0b-direct-gate, route-progress, "
            "slice-dispatch, 0x12d, activity-state, push-dispatch, or scheduler "
            "marker sets"
        )
    if patch_signon_auth_machine_markers and (
        patch_bootflow_transition_markers
        or patch_signon_public_flag_gate_markers
        or patch_bap0b_secondary_markers
        or patch_bap0b_ingress_markers
        or patch_bap0b_stage19_arg_markers
        or patch_scheduler_79666c_bulk_call_markers
        or patch_bap_route_state_markers
        or patch_bap_id0b_direct_gate_markers
        or patch_bap_route_progress_callback_markers
        or patch_bap_route_progress_tick_markers
        or patch_bap_slice_dispatch_markers
        or patch_bap_activity_state_markers
        or patch_bap_direct12d_markers
        or patch_bap_push_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-signon-auth-machine-markers reuses fixed-point marker "
            "cave space at 0x01270d10; "
            "enable it separately from bootflow, public-flag-gate, secondary, "
            "ingress, stage19-arg, bulk-call, route-state, id0b-direct-gate, "
            "route-progress, slice-dispatch, 0x12d, activity-state, "
            "push-dispatch, or scheduler marker sets"
        )
    if patch_signon_stage6_detail_markers and (
        patch_bap0b_validator_markers
        or patch_bap_sim_event_markers
        or patch_bap_route_build_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-signon-stage6-detail-markers reuses fixed-point marker "
            "cave space at 0x01272c00; enable it separately from validator, "
            "simulation-event, route-build, or scheduler marker sets"
        )
    if patch_signon_detail_parse_markers and (
        patch_bap_type11_builder_markers
        or patch_bap_route_dispatch_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-signon-detail-parse-markers reuses fixed-point marker "
            "cave space at 0x01273440; enable it separately from type11-builder, "
            "route-dispatch, or scheduler marker sets"
        )
    if patch_signon_public_flag_gate_markers and (
        patch_bap0b_secondary_markers
        or patch_bap0b_ingress_markers
        or patch_bap0b_stage19_arg_markers
        or patch_scheduler_79666c_bulk_call_markers
    ):
        raise ValueError(
            "--patch-signon-public-flag-gate-markers reuses BAP marker cave "
            "space at 0x01271510; enable it separately from secondary, ingress, "
            "stage19-arg, or bulk-call marker sets"
        )
    if patch_bap_id0b_threshold_zero and patch_bap_id0b_threshold is not None:
        raise ValueError(
            "--patch-bap-id0b-threshold-zero and --patch-bap-id0b-threshold "
            "both patch the same static threshold word; enable only one"
        )
    if (patch_signon_success_markers or patch_signon_pump_markers) and (
        patch_bap0b_ingress_markers
        or patch_bap_route_copy_markers
        or patch_bap_route_source_markers
        or patch_scheduler_inner_markers
        or patch_scheduler_inner_step_markers
        or patch_scheduler_79666c_step_markers
    ):
        raise ValueError(
            "--patch-signon-success-markers and --patch-signon-pump-markers reuse "
            "the decoded-result/fixed-point "
            "marker cave at 0x01272430; enable it separately from ingress, "
            "route-copy, route-source, or scheduler marker sets"
        )
    if patch_signon_success_markers and patch_signon_pump_markers:
        raise ValueError(
            "--patch-signon-success-markers and --patch-signon-pump-markers "
            "share the SignOn diagnostic cave; enable only one at a time"
        )

    patches = []

    if not skip_local_port_patches:
        patches.extend([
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
        ])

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
    if patch_content_manifest_signature:
        patches.append(Patch(
            name="content manifest signature flag",
            va=CONTENT_MANIFEST_SIGNATURE_FLAG_VA,
            old=CONTENT_MANIFEST_SIGNATURE_FLAG_OLD,
            new=CONTENT_MANIFEST_SIGNATURE_FLAG_NEW,
            summary="accept raw local content manifest schema without signed retail envelope",
        ))
    if patch_content_manifest_defaults:
        manifest_url = "https://www1.signon.deadorbit.net/m"
        if local_https_port is not None:
            manifest_url = f"https://www1.signon.deadorbit.net:{local_https_port}/m"
        patches.extend([
            Patch(
                name="content manifest URL default",
                va=CONTENT_MANIFEST_URL_DEFAULT_VA,
                old=CONTENT_MANIFEST_URL_DEFAULT_OLD,
                new=padded_ascii(manifest_url, CONTENT_MANIFEST_URL_DEFAULT_SIZE),
                summary="seed engine-config default content manifest URL",
            ),
            Patch(
                name="content manifest token default",
                va=CONTENT_MANIFEST_TOKEN_DEFAULT_VA,
                old=CONTENT_MANIFEST_TOKEN_DEFAULT_OLD,
                new=CONTENT_MANIFEST_TOKEN_DEFAULT_NEW,
                summary="seed engine-config default content manifest token",
            ),
        ])
    if patch_world_transition_dlc_rejection:
        patches.extend(world_transition_dlc_rejection_bypass_patches())
    if local_https_port is not None:
        patches.extend(local_https_port_patches(local_https_port))
    if patch_bap0b_secondary_markers:
        patches.extend(bap0b_secondary_marker_patches())
    if patch_bap0b_dispatch_markers:
        patches.extend(bap0b_dispatch_only_marker_patches())
    if patch_bap_secondary_router_markers:
        patches.extend(bap_secondary_router_marker_patches())
    if patch_bap_sim_event_markers:
        patches.extend(bap_sim_event_marker_patches())
    if patch_bap_type11_builder_markers:
        patches.extend(bap_type11_builder_marker_patches())
    if patch_bap_route_state_markers:
        patches.extend(bap_route_state_marker_patches())
    if patch_bap_route_copy_markers:
        patches.extend(bap_route_copy_marker_patches())
    if patch_bap_route_build_markers:
        patches.extend(bap_route_build_marker_patches())
    if patch_bap_route_source_markers:
        patches.extend(bap_route_source_marker_patches())
    if patch_bap_route_dispatch_markers:
        patches.extend(bap_route_dispatch_marker_patches())
    if patch_bap_id0b_threshold_zero:
        patches.extend(bap_id0b_threshold_zero_patches())
    if patch_bap_id0b_threshold is not None:
        patches.extend(bap_id0b_threshold_patches(patch_bap_id0b_threshold))
    if patch_bap_id0b_direct_gate_markers:
        patches.extend(bap_id0b_direct_gate_marker_patches())
    if patch_bap_route_progress_callback_markers:
        patches.extend(bap_route_progress_callback_marker_patches())
    if patch_bap_route_progress_tick_markers:
        patches.extend(bap_route_progress_tick_marker_patches())
    if patch_bap_route_selection_markers:
        patches.extend(bap_route_selection_marker_patches())
    if patch_bap_slice_dispatch_markers:
        patches.extend(bap_slice_dispatch_marker_patches())
    if patch_bap_activity_state_markers:
        patches.extend(bap_activity_state_marker_patches())
    if patch_bap_direct12d_markers:
        patches.extend(bap_direct12d_marker_patches())
    if patch_bap_push_dispatch_markers:
        patches.extend(bap_push_dispatch_marker_patches())
    if patch_bap_09_handler_markers:
        patches.extend(bap_09_handler_marker_patches())
    if patch_bap_1b_parser_markers:
        patches.extend(bap_1b_parser_marker_patches())
    if patch_signon_success_markers:
        patches.extend(signon_success_marker_patches())
    if patch_signon_pump_markers:
        patches.extend(signon_pump_marker_patches())
    if patch_signon_direct_auth_gate:
        patches.extend(signon_direct_auth_gate_patches())
    if patch_signon_stage6_detail_markers:
        patches.extend(signon_stage6_detail_marker_patches())
    if patch_signon_detail_parse_markers:
        patches.extend(signon_detail_parse_marker_patches())
    if patch_signon_auth_consumer_markers:
        patches.extend(signon_auth_consumer_marker_patches())
    if patch_signon_auth_machine_markers:
        patches.extend(signon_auth_machine_marker_patches())
    if patch_signon_public_flag_gate_markers:
        patches.extend(signon_public_flag_gate_marker_patches())
    if patch_bootflow_transition_markers:
        patches.extend(bootflow_transition_marker_patches())
    if patch_bap_world_goal_markers:
        patches.extend(bap_world_goal_marker_patches())
    if patch_bap_event_queue_markers:
        patches.extend(bap_event_queue_marker_patches())
    if patch_raw_event_queue_markers:
        patches.extend(raw_event_queue_marker_patches())
    if patch_bap0b_ingress_markers:
        patches.extend(bap0b_ingress_marker_patches())
    if patch_bap0b_validator_markers:
        patches.extend(bap0b_validator_marker_patches())
    if patch_bap_event_apply_markers:
        patches.extend(bap_event_apply_marker_patches())
    if patch_raw_1d_gate_markers:
        patches.extend(raw_1d_gate_marker_patches())
    if patch_raw_1d_state_machine_markers:
        patches.extend(raw_1d_state_machine_marker_patches())
    if patch_activity_terminal_helper_markers:
        patches.extend(activity_terminal_helper_marker_patches())
    if patch_activity_state6_writer_markers:
        patches.extend(activity_state6_writer_marker_patches())
    if patch_activity_state6_late_writer_markers:
        patches.extend(activity_state6_late_writer_marker_patches())
    if patch_activity_peer_leave_runtime_hold:
        patches.extend(activity_peer_leave_runtime_hold_patches())
    if patch_activity_peer_leave_force_hold:
        patches.extend(activity_peer_leave_force_hold_patches())
    if patch_activity_peer_leave_entry_markers:
        patches.extend(activity_peer_leave_entry_marker_patches())
    if patch_activity_send_kind_callsite_markers:
        patches.extend(activity_send_kind_callsite_marker_patches())
    if patch_activity_transport_send_markers:
        patches.extend(activity_transport_send_marker_patches())
    if patch_activity_transport_kind0e_lr_body:
        patches.extend(activity_transport_kind0e_lr_body_probe_patches())
    if patch_activity_transport_state6_writer_body:
        patches.extend(activity_transport_state6_writer_body_probe_patches())
    if patch_activity_terminal_helper_force_false:
        patches.extend(activity_terminal_helper_force_false_patches())
    if patch_activity_terminal_helper_force_false_after_first:
        patches.extend(activity_terminal_helper_force_false_after_first_patches())
    if patch_scheduler_inner_markers:
        patches.extend(scheduler_inner_trace_patches())
    if patch_scheduler_inner_step_markers:
        patches.extend(scheduler_inner_step_patches())
    if patch_scheduler_79666c_step_markers:
        patches.extend(scheduler_79666c_step_patches())
    if patch_scheduler_79666c_bulk_call_markers:
        patches.extend(scheduler_79666c_bulk_call_patches())
    if patch_bap0b_stage19_arg_markers:
        patches.extend(bap0b_stage19_callback_arg_patches())
    if activity_identity_override:
        patches.extend(activity_identity_override_patches(activity_identity_override))
    if activity_initial_slice_index is not None:
        patches.extend(activity_initial_slice_index_patches(activity_initial_slice_index))

    source_bytes = source.read_bytes()
    data = bytearray(source_bytes)
    changed, manifest_patches = apply_patches(data, patches)

    ca_manifest = None
    if ca_cert is not None:
        ca_changed, ca_manifest = replace_ca_bundle(data, ca_cert)
        changed = changed or ca_changed

    if dry_run:
        return

    if source.resolve() != output.resolve():
        shutil.copy2(source, output)

    output.write_bytes(data)
    manifest_path = manifest or pathlib.Path(str(output) + ".patches.json")
    manifest_doc = {
        "generated_at": datetime.now(timezone.utc).isoformat(),
        "source": str(source),
        "output": str(output),
        "source_sha256": hashlib.sha256(source_bytes).hexdigest(),
        "output_sha256": hashlib.sha256(data).hexdigest(),
        "demonware_port": demonware_port,
        "voice_port": voice_port,
        "local_https_port": local_https_port,
        "patches": manifest_patches,
        "ca_bundle": ca_manifest,
    }
    manifest_path.write_text(json.dumps(manifest_doc, indent=2) + "\n", encoding="utf-8")
    print(f"wrote patch manifest: {manifest_path}")
    if changed:
        print(f"wrote patched EBOOT: {output}")
    else:
        print(f"{output} already contains all requested patches")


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
    parser.add_argument(
        "--skip-local-port-patches",
        action="store_true",
        help="do not apply the default Demonware/voice local UDP bind patches",
    )
    parser.add_argument(
        "--local-https-port",
        type=int,
        help=(
            "patch SignOn, content-manifest, and Demonware bdAuth HTTPS traffic "
            "to use this local TCP port; useful for no-sudo runs on 8443"
        ),
    )
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument(
        "--manifest",
        type=pathlib.Path,
        help="optional sidecar JSON path; defaults to <output>.patches.json",
    )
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
        "--patch-content-manifest-signature",
        action="store_true",
        help="accept raw local content manifest schema without the signed retail envelope",
    )
    parser.add_argument(
        "--patch-content-manifest-defaults",
        action="store_true",
        help=(
            "seed the engine-config default manifest URL/token so the client requests "
            "the local /m manifest without runtime memory writes"
        ),
    )
    parser.add_argument(
        "--patch-world-transition-dlc-rejection",
        action="store_true",
        help=(
            "owned-content compatibility: bypass the local activity-DLC error-0x17 "
            "branch and accept only the Taken King account-offer operand 0x138b, "
            "while preserving the server-selected transition and all other predicates"
        ),
    )
    parser.add_argument(
        "--patch-bap0b-secondary-markers",
        action="store_true",
        help=(
            "diagnostic only: record BAP 0x0b primary-row retirement and secondary-queue "
            f"processing markers at {BAP0B_MARKER_BASE_VA:#x}"
        ),
    )
    parser.add_argument(
        "--patch-bap0b-dispatch-markers",
        action="store_true",
        help=(
            "diagnostic only: record entry and immediate parser/handler calls inside "
            "generated BAP 0x0b completion dispatch"
        ),
    )
    parser.add_argument(
        "--patch-bap-secondary-router-markers",
        action="store_true",
        help=(
            "diagnostic only: record generated-event router gates and secondary "
            "queue processor markers without broad scheduler hooks"
        ),
    )
    parser.add_argument(
        "--patch-bap-sim-event-markers",
        action="store_true",
        help=(
            "diagnostic only: record type-0x11 simulation-event serialize, insert, "
            "replay decode, and 0x00419dcc dispatch boundaries"
        ),
    )
    parser.add_argument(
        "--patch-bap-type11-builder-markers",
        action="store_true",
        help=(
            "diagnostic only: record 0x00418d80 secondary type-0x11 builder "
            "entry, gates, and serialize call"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-state-markers",
        action="store_true",
        help=(
            "diagnostic only: record the mode object, setter calls, and global "
            "inputs behind generated-event route gate 0x0066c2d4"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-copy-markers",
        action="store_true",
        help=(
            "diagnostic only: record 0x0066b730 source words before they are "
            "copied into DAT_0197ede4 and the resulting route gate words"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-build-markers",
        action="store_true",
        help=(
            "diagnostic only: record the local route-object builder stack block "
            "before it is copied into the global route object"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-source-markers",
        action="store_true",
        help=(
            "diagnostic only: record whether the route-enabled builder path "
            "passes its gate and reaches 0x00302728"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-dispatch-markers",
        action="store_true",
        help=(
            "diagnostic only: record registry slot init/readiness/dispatch "
            "for the route/profile handler table around 0x0011faf0"
        ),
    )
    parser.add_argument(
        "--patch-bap-id0b-threshold-zero",
        action="store_true",
        help=(
            "diagnostic only: force the static id0b scheduler threshold at "
            f"{BAP_ID0B_THRESHOLD_VA:#x} from -1 to 0"
        ),
    )
    parser.add_argument(
        "--patch-bap-id0b-threshold",
        type=lambda value: int(value, 0),
        help=(
            "diagnostic only: force the static id0b scheduler threshold at "
            f"{BAP_ID0B_THRESHOLD_VA:#x} from -1 to the supplied u32 value"
        ),
    )
    parser.add_argument(
        "--patch-bap-id0b-direct-gate-markers",
        action="store_true",
        help=(
            "diagnostic only: record the direct id0b materializer gate around "
            "0x0029e710 before a possible 0x00301af0 call"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-progress-callback-markers",
        action="store_true",
        help=(
            "diagnostic only: record calls to the callback wrapper that writes "
            "DAT_018daa30+0x0c"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-progress-tick-markers",
        action="store_true",
        help=(
            "diagnostic only: record direct DAT_018daa30+0x0c progress ticks "
            "and the id0b scheduler threshold"
        ),
    )
    parser.add_argument(
        "--patch-bap-route-selection-markers",
        action="store_true",
        help=(
            "diagnostic only: record the route/profile candidate record fields "
            "checked by 0x001f4864 before the generic slot-3 fallback path"
        ),
    )
    parser.add_argument(
        "--patch-slice-dispatch-markers",
        action="store_true",
        help=(
            "diagnostic only: record the DAT_0175cb1c slice/activity lifecycle "
            "vslot +0x274 dispatch target"
        ),
    )
    parser.add_argument(
        "--patch-bap-activity-state-markers",
        action="store_true",
        help=(
            "diagnostic only: record the BAP 0x12d activity-state builder "
            "entry arguments, payload fields, and result"
        ),
    )
    parser.add_argument(
        "--patch-bap-direct12d-markers",
        action="store_true",
        help=(
            "diagnostic only: record the direct BAP 0x12d handler payload, "
            "record-update result, and post-registration result"
        ),
    )
    parser.add_argument(
        "--patch-bap-push-dispatch-markers",
        action="store_true",
        help=(
            "diagnostic only: record inbound BAP push handler ids, payload "
            "descriptors, 0x11 wrapper bytes, state-table lookup results, "
            "parser results, and state-handler returns"
        ),
    )
    parser.add_argument(
        "--patch-bap-09-handler-markers",
        action="store_true",
        help=(
            "diagnostic only: record direct BAP 0x09 state handler, account "
            "slot lookup, and account-apply return internals"
        ),
    )
    parser.add_argument(
        "--patch-bap-1b-parser-markers",
        action="store_true",
        help=(
            "diagnostic only: record direct BAP 0x1b parser, helper, and "
            "profile-notification internals"
        ),
    )
    parser.add_argument(
        "--patch-signon-success-markers",
        action="store_true",
        help=(
            "diagnostic only: record SignOn success payload fields and manager "
            "status around the parsed-response copy path"
        ),
    )
    parser.add_argument(
        "--patch-signon-pump-markers",
        action="store_true",
        help=(
            "diagnostic only: record the SignOn result-code pump and whether it "
            "reaches authenticated case 3"
        ),
    )
    parser.add_argument(
        "--patch-signon-direct-auth-gate",
        action="store_true",
        help=(
            "diagnostic only: let the SignOn success callback request stage 6 "
            "even when its local arg+0x81 readiness byte is clear"
        ),
    )
    parser.add_argument(
        "--patch-signon-stage6-detail-markers",
        action="store_true",
        help=(
            "diagnostic only: record the account-detail buffer consumed by the "
            "stage-6 SignOn callback and its ready-flag promotion"
        ),
    )
    parser.add_argument(
        "--patch-signon-detail-parse-markers",
        action="store_true",
        help=(
            "diagnostic only: record parsed account-detail fields before "
            "FUN_00126744 copies them into SignOn globals"
        ),
    )
    parser.add_argument(
        "--patch-signon-auth-consumer-markers",
        action="store_true",
        help=(
            "diagnostic only: record the SignOn listener auth-ready flag, "
            "periodic auth gate, and auth kickoff path"
        ),
    )
    parser.add_argument(
        "--patch-signon-auth-machine-markers",
        action="store_true",
        help=(
            "diagnostic only: record bdAuth state-machine ticks and the "
            "bootflow stage-11 helper return that gates auth startup"
        ),
    )
    parser.add_argument(
        "--patch-signon-public-flag-gate-markers",
        action="store_true",
        help=(
            "diagnostic only: record the SignOn public-flag gate helper inputs "
            "and returned flags used by auth consumers"
        ),
    )
    parser.add_argument(
        "--patch-bootflow-transition-markers",
        action="store_true",
        help=(
            "diagnostic only: record bootflow transition helper requests, "
            "mapped groups, and published progress codes"
        ),
    )
    parser.add_argument(
        "--patch-bap-world-goal-markers",
        action="store_true",
        help=(
            "disabled diagnostic: attempted world-controller-goal-data decode/apply "
            "markers crashed before SignOn/BAP traffic in the 2026-05-11 probe"
        ),
    )
    parser.add_argument(
        "--patch-bap-event-queue-markers",
        action="store_true",
        help=(
            "diagnostic only: record post-type11 event handle submission and "
            "event queue poll/iterator entry"
        ),
    )
    parser.add_argument(
        "--patch-raw-event-queue-markers",
        action="store_true",
        help=(
            "diagnostic only: record generic event allocation plus raw-message "
            "switch and registered-handler dispatch"
        ),
    )
    parser.add_argument(
        "--patch-bap0b-ingress-markers",
        action="store_true",
        help=(
            "diagnostic only: record inbound BAP response parser and event-apply "
            "handoff before generated completion dispatch"
        ),
    )
    parser.add_argument(
        "--patch-bap0b-validator-markers",
        action="store_true",
        help=(
            "diagnostic only: record class-1 BAP response validator inputs/results; "
            "keep opt-in because it can perturb baseline bootflow probes"
        ),
    )
    parser.add_argument(
        "--patch-bap-event-apply-markers",
        action="store_true",
        help=(
            "diagnostic only: record queue admission/allocation/insert markers "
            "inside BAP event apply function 0x00417740"
        ),
    )
    parser.add_argument(
        "--patch-raw-1d-gate-markers",
        action="store_true",
        help=(
            "diagnostic only: record the raw 0x1d owner state-machine gate, "
            "producer entry, and state-8 suppression stores"
        ),
    )
    parser.add_argument(
        "--patch-raw-1d-state-machine-markers",
        action="store_true",
        help=(
            "diagnostic only: record the high-level activity state gates that "
            "decide whether the raw 0x1d sender should be armed"
        ),
    )
    parser.add_argument(
        "--patch-activity-terminal-helper-markers",
        action="store_true",
        help=(
            "diagnostic only: record selected-account helper 0x0027284c return "
            "gates that drive the activity slot into cleanup/peer_leave_request"
        ),
    )
    parser.add_argument(
        "--patch-activity-state6-writer-markers",
        action="store_true",
        help=(
            "diagnostic only: count and identify all four known instructions "
            "that commit activity slot state 6 before peer_leave_request"
        ),
    )
    parser.add_argument(
        "--patch-activity-state6-late-writer-markers",
        action="store_true",
        help=(
            "diagnostic only: identify only the external-mode and terminal-helper "
            "state-6 writers, whose stores branch directly to the epilogue"
        ),
    )
    parser.add_argument(
        "--patch-activity-peer-leave-runtime-hold",
        action="store_true",
        help=(
            "diagnostic only: use runtime word 0x01a74234 to hold the two "
            "proven state-6 peer_leave_request callsites before state 7"
        ),
    )
    parser.add_argument(
        "--patch-activity-peer-leave-force-hold",
        action="store_true",
        help=(
            "diagnostic only: unconditionally hold both proven state-6 "
            "peer_leave_request callsites before their state-7 stores"
        ),
    )
    parser.add_argument(
        "--patch-activity-peer-leave-entry-markers",
        action="store_true",
        help=(
            "diagnostic only: count every selected-account kind-0x0e sender "
            "entry and record the dynamic caller LR plus r3/r4/r5 arguments"
        ),
    )
    parser.add_argument(
        "--patch-activity-send-kind-callsite-markers",
        action="store_true",
        help=(
            "diagnostic only: compare the known kind-0x0f keepalive transport "
            "callsite with the constant-kind-0x0e peer-leave callsite"
        ),
    )
    parser.add_argument(
        "--patch-activity-transport-send-markers",
        action="store_true",
        help=(
            "diagnostic only: record send_message_via_bap entry arguments and "
            "the exact caller LR for selected-account kind 0x0e"
        ),
    )
    parser.add_argument(
        "--patch-activity-transport-kind0e-lr-body",
        action="store_true",
        help=(
            "diagnostic only: overwrite the first word of each outbound "
            "selected-account kind-0x0e body with the transport caller LR"
        ),
    )
    parser.add_argument(
        "--patch-activity-transport-state6-writer-body",
        action="store_true",
        help=(
            "diagnostic only: with state-6 writer markers, overwrite the first "
            "word of each outbound kind-0x0e body with the last writer id"
        ),
    )
    parser.add_argument(
        "--patch-activity-terminal-helper-force-false",
        action="store_true",
        help=(
            "diagnostic only: force selected-account helper 0x0027284c to "
            "return false so the activity slot does not enter cleanup through "
            "the known state-5-to-state-6 branch"
        ),
    )
    parser.add_argument(
        "--patch-activity-terminal-helper-force-false-after-first",
        action="store_true",
        help=(
            "diagnostic only: allow the first true selected-account helper "
            "0x0027284c return, then force later true returns false so later "
            "activity slots remain in state 5"
        ),
    )
    parser.add_argument(
        "--activity-identity-override",
        metavar="NAME",
        help=(
            "diagnostic only: override the 40-byte package activity name at "
            "the ContinueProcessActivityWorldTransition common join point"
        ),
    )
    parser.add_argument(
        "--activity-initial-slice-index",
        metavar="INDEX",
        type=lambda value: int(value, 0),
        help=(
            "diagnostic only: force the activity-local slice index passed by "
            "ContinueWorldControllerInitialSliceSetLoad"
        ),
    )
    parser.add_argument(
        "--patch-scheduler-inner-markers",
        action="store_true",
        help=(
            "diagnostic only: wrap direct subcalls inside scheduler inner callback "
            "0x002fef8c and record the last call boundary"
        ),
    )
    parser.add_argument(
        "--patch-scheduler-inner-step-markers",
        action="store_true",
        help=(
            "diagnostic only: record fixed-point progress inside scheduler inner "
            "callback 0x002fef8c without wrapping direct calls"
        ),
    )
    parser.add_argument(
        "--patch-scheduler-79666c-step-markers",
        action="store_true",
        help=(
            "diagnostic only: record fixed-point progress inside scheduler hot "
            "callee 0x0079666c without wrapping direct calls"
        ),
    )
    parser.add_argument(
        "--patch-scheduler-79666c-bulk-call-markers",
        action="store_true",
        help=(
            "diagnostic only: wrap direct calls in the 0x0079666c init block "
            "and record the last entry/return boundary"
        ),
    )
    parser.add_argument(
        "--patch-bap0b-stage19-arg-markers",
        action="store_true",
        help=(
            "diagnostic only: record the decoded generated-completion arguments "
            "passed to the stage-19 investment/profile row processor"
        ),
    )
    args = parser.parse_args()

    try:
        patch_eboot(
            args.source.expanduser(),
            args.output.expanduser(),
            args.demonware_port,
            args.voice_port,
            args.local_https_port,
            args.ca_cert.expanduser() if args.ca_cert else None,
            args.patch_tls_callback,
            args.patch_demonware_auth,
            args.patch_demonware_auth_result,
            args.patch_content_manifest_signature,
            args.patch_content_manifest_defaults,
            args.patch_world_transition_dlc_rejection,
            args.patch_bap0b_secondary_markers,
            args.patch_bap0b_dispatch_markers,
            args.patch_bap_secondary_router_markers,
            args.patch_bap_sim_event_markers,
            args.patch_bap_type11_builder_markers,
            args.patch_bap_route_state_markers,
            args.patch_bap_route_copy_markers,
            args.patch_bap_route_build_markers,
            args.patch_bap_route_source_markers,
            args.patch_bap_route_dispatch_markers,
            args.patch_bap_id0b_threshold_zero,
            args.patch_bap_id0b_threshold,
            args.patch_bap_id0b_direct_gate_markers,
            args.patch_bap_route_progress_callback_markers,
            args.patch_bap_route_progress_tick_markers,
            args.patch_bap_route_selection_markers,
            args.patch_slice_dispatch_markers,
            args.patch_bap_activity_state_markers,
            args.patch_bap_direct12d_markers,
            args.patch_bap_push_dispatch_markers,
            args.patch_bap_09_handler_markers,
            args.patch_bap_1b_parser_markers,
            args.patch_signon_success_markers,
            args.patch_signon_pump_markers,
            args.patch_signon_direct_auth_gate,
            args.patch_signon_stage6_detail_markers,
            args.patch_signon_detail_parse_markers,
            args.patch_signon_auth_consumer_markers,
            args.patch_signon_auth_machine_markers,
            args.patch_signon_public_flag_gate_markers,
            args.patch_bootflow_transition_markers,
            args.patch_bap_world_goal_markers,
            args.patch_bap_event_queue_markers,
            args.patch_raw_event_queue_markers,
            args.patch_bap0b_ingress_markers,
            args.patch_bap0b_validator_markers,
            args.patch_bap_event_apply_markers,
            args.patch_raw_1d_gate_markers,
            args.patch_raw_1d_state_machine_markers,
            args.patch_activity_terminal_helper_markers,
            args.patch_activity_state6_writer_markers,
            args.patch_activity_state6_late_writer_markers,
            args.patch_activity_peer_leave_runtime_hold,
            args.patch_activity_peer_leave_force_hold,
            args.patch_activity_peer_leave_entry_markers,
            args.patch_activity_send_kind_callsite_markers,
            args.patch_activity_transport_send_markers,
            args.patch_activity_transport_kind0e_lr_body,
            args.patch_activity_transport_state6_writer_body,
            args.patch_activity_terminal_helper_force_false,
            args.patch_activity_terminal_helper_force_false_after_first,
            args.patch_scheduler_inner_markers,
            args.patch_scheduler_inner_step_markers,
            args.patch_scheduler_79666c_step_markers,
            args.patch_scheduler_79666c_bulk_call_markers,
            args.patch_bap0b_stage19_arg_markers,
            args.activity_identity_override,
            args.activity_initial_slice_index,
            args.skip_local_port_patches,
            args.dry_run,
            args.manifest.expanduser() if args.manifest else None,
        )
    except Exception as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
