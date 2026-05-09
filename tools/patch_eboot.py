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
STAGE24_UI_MASK_WAIT_BRANCH_VA = 0x00330C4C
STAGE24_UI_MASK_WAIT_BRANCH_OLD = bytes.fromhex("41820010")  # beq transition when current mask matches desired
STAGE24_UI_MASK_WAIT_BRANCH_NEW = bytes.fromhex("48000010")  # always take original transition path
STAGE24_UI_TARGET_SIGNEXT_VA = 0x00330C64
STAGE24_UI_TARGET_SIGNEXT_OLD = bytes.fromhex("7c6307b4")  # extsw r3,r3
STAGE24_UI_TARGET_SIGNEXT_NEW = bytes.fromhex("2c030004")  # cmpwi r3,4
STAGE24_UI_PARAM_SIGNEXT_VA = 0x00330C68
STAGE24_UI_PARAM_SIGNEXT_OLD = bytes.fromhex("7c8407b4")  # extsw r4,r4
STAGE24_UI_PARAM_SIGNEXT_NEW = bytes.fromhex("40810010")  # ble skip transition if target is -1..4
STAGE25_HANDOFF_STAGE_VA = 0x003360A0
STAGE25_HANDOFF_STAGE_OLD = bytes.fromhex("3860001a")  # li r3,0x1a
STAGE25_HANDOFF_STAGE_NEW = bytes.fromhex("3860001b")  # li r3,0x1b
STAGE26_PROFILE_GATE_BRANCH_VA = 0x003355BC
STAGE26_PROFILE_GATE_BRANCH_OLD = bytes.fromhex("40820828")  # bne return while profile/global gate is busy
STAGE26_PROFILE_GATE_BRANCH_NEW = bytes.fromhex("60000000")  # nop; continue into stage-26 profile flow
STAGE27_MASK_UPDATE_CALL_VA = 0x00333410
STAGE27_MASK_UPDATE_CALL_OLD = bytes.fromhex("489f3f39")  # bl UI/mask updater
STAGE27_MASK_UPDATE_CALL_NEW = bytes.fromhex("60000000")  # nop
STAGE27_MASK_WAIT_BRANCH_VA = 0x00333420
STAGE27_MASK_WAIT_BRANCH_OLD = bytes.fromhex("41820010")  # beq transition path when masks match
STAGE27_MASK_WAIT_BRANCH_NEW = bytes.fromhex("48000010")  # always take transition path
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
STAGE35_FORCE_STATE3_SETUP_BRANCH_VA = 0x00329908
STAGE35_FORCE_STATE3_SETUP_BRANCH_OLD = bytes.fromhex("38600000")  # li r3,0 before stage-35 slot/account lookup
STAGE35_FORCE_STATE3_SETUP_BRANCH_NEW = bytes.fromhex("48000218")  # jump to existing state-3 setup path at 0x00329b20
STAGE35_ACTIVITY_HANDOFF_BRANCH_VA = 0x003291F8
STAGE35_ACTIVITY_HANDOFF_BRANCH_OLD = bytes.fromhex("4082001c")  # bne return unless FUN_00320438(0) == 0x1a
STAGE35_ACTIVITY_HANDOFF_BRANCH_NEW = bytes.fromhex("60000000")  # fall through to existing stage-24 handoff
STAGE35_FORCE_ACTIVITY26_BRANCH_VA = 0x00329160
STAGE35_FORCE_ACTIVITY26_BRANCH_OLD = bytes.fromhex("41820070")  # beq end when frontend/activity condition is not ready
STAGE35_FORCE_ACTIVITY26_BRANCH_NEW = bytes.fromhex("48000050")  # jump to existing FUN_00320358(0,0x1a,5) block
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
    patch_raw_1d_state_guard: bool,
    patch_stage8_error7_gate: bool,
    patch_post_bap_ui_waits: bool,
    patch_stage22_readiness: bool,
    patch_stage24_ui_wait: bool,
    patch_stage25_skip_stage26: bool,
    patch_stage26_profile_gate: bool,
    patch_stage27_mask_wait: bool,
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
    patch_stage35_force_state3_setup: bool,
    patch_stage35_force_stage24_handoff: bool,
    patch_stage35_force_activity26: bool,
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
    if patch_stage29_async_wait and patch_stage29_force_stage30:
        raise RuntimeError(
            "--patch-stage29-async-wait and --patch-stage29-force-stage30 patch the same branch; "
            "choose one for a given trial"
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
    if patch_stage25_skip_stage26:
        patches.append(Patch(
            name="stage-25 handoff target",
            va=STAGE25_HANDOFF_STAGE_VA,
            old=STAGE25_HANDOFF_STAGE_OLD,
            new=STAGE25_HANDOFF_STAGE_NEW,
            summary="diagnostic: hand off from stage 25 directly to decimal stage 27",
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
        "--patch-raw-1d-state-guard",
        action="store_true",
        help=(
            "diagnostic: force raw auth callback 0x1d to write account state "
            "even while FUN_0066c2d4() is false"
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
        "--patch-stage25-skip-stage26",
        action="store_true",
        help="diagnostic: change the stage-25 handoff target from decimal stage 26 to 27",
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
        "--patch-stage35-force-activity26",
        action="store_true",
        help=(
            "diagnostic: force stage 35's not-ready branch through the existing "
            "slot-0 activity 0x1a / param 5 setter"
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
            args.patch_raw_1d_state_guard,
            args.patch_stage8_error7_gate,
            args.patch_post_bap_ui_waits,
            args.patch_stage22_readiness,
            args.patch_stage24_ui_wait,
            args.patch_stage25_skip_stage26,
            args.patch_stage26_profile_gate,
            args.patch_stage27_mask_wait,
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
            args.patch_stage35_force_state3_setup,
            args.patch_stage35_force_stage24_handoff,
            args.patch_stage35_force_activity26,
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
