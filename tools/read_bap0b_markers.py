#!/usr/bin/env python3
"""Read and label the BAP 0x0b diagnostic marker window from RPCS3 PINE."""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys
import time
from typing import Any


TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))

from rpcs3ctl import DEFAULT_IPC_PORT, PineClient, parse_int  # noqa: E402


DEFAULT_BASE = 0x01A72F60
DEFAULT_WORDS = 0x520

TAG_NAMES = {
    0x0B10: "inbound response parser entry",
    0x0B11: "response manager-state gate",
    0x0B12: "inbound response parser returned",
    0x0B13: "decoded event applied through queue insert",
    0x0B14: "outer response serialized-buffer decoder entry",
    0x0B15: "outer response decoded-object dispatch",
    0x0B16: "decoded result before event apply",
    0x0B17: "class-1 response validator entry",
    0x0B18: "class-1 response validator field lookup",
    0x0B19: "class-1 response validator descriptor",
    0x0B1A: "class-1 response validator returned",
    0x0B20: "event-apply parser decoded result",
    0x0B21: "event-apply validation returned",
    0x0B22: "event-apply queue allocation returned",
    0x0B23: "event-apply commit returned",
    0x0B24: "event-apply process gate",
    0x0B25: "event-apply loop type/index",
    0x0B26: "event-apply final callback returned",
    0x0B27: "primary-row route decision call",
    0x0B28: "primary-row route decision returned",
    0x0B29: "primary-row secondary allocation returned",
    0x0B2A: "primary-row secondary copy completed",
    0x0B2B: "outer-object builder entry",
    0x0B2C: "outer-object serialize call returned",
    0x0B2D: "outer-object enqueue caller entry",
    0x0B2E: "event-apply parser object",
    0x0B30: "queued completion entry",
    0x0B31: "outer dispatcher state gate",
    0x0B40: "queue readiness entry",
    0x0B41: "queue readiness return",
    0x0B42: "primary queue drain entry",
    0x0B43: "primary queue drain return",
    0x0B50: "primary-row retire entry",
    0x0B51: "primary-row retire return",
    0x0B52: "secondary queue processor entry",
    0x0B53: "primary-row retire row identity",
    0x0B54: "secondary row before handler lookup",
    0x0B55: "secondary class handler lookup result",
    0x0B56: "secondary callback target",
    0x0B57: "secondary callback return",
    0x0B60: "generated completion virtual call 0 target",
    0x0B61: "generated completion schema decode call target",
    0x0B62: "generated completion handler call target",
    0x0B63: "generated dispatch selected callback target",
    0x0B64: "generated completion fallback callback target",
    0x0B70: "BAP 0x0b parser wrapper entry",
    0x0B72: "BAP 0x0b parser wrapper returned",
    0x0B80: "BAP parser table lookup returned",
    0x0B90: "BAP primary drain parser slot0 call",
    0x0BA0: "BAP primary retire epilogue",
    0x0BB0: "BAP caller after primary retire",
    0x0BB1: "BAP caller cleanup entry",
    0x0BB2: "BAP caller epilogue",
    0x0D30: "simulation event router entry",
    0x0D31: "simulation event router first gate",
    0x0D32: "simulation event router second gate",
    0x0D33: "simulation event generated-completion route",
    0x0D34: "simulation event fallback route",
    0x0D40: "secondary queue processor entry",
    0x0D41: "secondary queue count check",
    0x0D42: "secondary queue row load",
    0x0D43: "secondary queue handler lookup",
    0x0D44: "secondary queue callback target",
    0x0D45: "secondary queue callback returned",
    0x0D50: "primary queue callback target",
    0x0D51: "primary queue callback returned",
    0x0D60: "simulation event serialize entry",
    0x0D61: "simulation event insert returned",
    0x0D62: "simulation event replay decoder entry",
    0x0D63: "simulation event replay dispatch",
    0x0D64: "simulation event type-0x11 submit callsite",
    0x0D65: "simulation event type-0x11 copy start",
    0x0D66: "simulation event type-0x11 copy returned",
    0x0D67: "simulation event type-0x11 copy gate (retired)",
    0x0D80: "event queue submit entry",
    0x0D81: "event queue poll entry",
    0x0D90: "BAP route-state mode decision",
    0x0D91: "BAP route-state setter",
    0x0D92: "BAP route-state gate inputs",
    0x0D93: "BAP route-state mode initializer",
    0x0D94: "BAP route-state activation",
    0x0D95: "BAP route-state lifecycle phase entry",
    0x0D96: "BAP route-state lifecycle slot",
    0x0D97: "slice/activity lifecycle dispatch",
    0x0D98: "BAP 0x12d activity-state entry",
    0x0D99: "BAP 0x12d activity-state exit",
    0x0D9A: "BAP direct 0x12d handler entry",
    0x0D9B: "BAP direct 0x12d record update returned",
    0x0D9C: "BAP direct 0x12d final result",
    0x0DA0: "BAP world-controller-goal-data decoded",
    0x0DA1: "BAP world-controller-goal-data current callback",
    0x0DA2: "BAP world-controller-goal-data pending callback",
    0x0DA8: "BAP route-state source copy",
    0x0DA9: "BAP route-state copy result",
    0x0DAA: "BAP route-object builder after init",
    0x0DAB: "BAP route-object builder snapshot",
    0x0DB0: "BAP route-enabled builder gate",
    0x0DB1: "BAP route-enabled source setup",
    0x0DB2: "BAP route-enabled source build call",
    0x0DB3: "BAP route-source constructor args",
    0x0DB4: "BAP route/profile registry slot materialized",
    0x0DB5: "BAP route/profile registry dispatch pre-call",
    0x0DB6: "BAP route/profile registry dispatch returned",
    0x0DB7: "BAP route/profile registry availability check",
    0x0DB8: "BAP id0b scheduler wrapper threshold",
    0x0DB9: "BAP id0b materializer requested",
    0x0DBA: "BAP id0b registry handler entry",
    0x0DBB: "BAP id0b direct materializer pre-gate",
    0x0DBC: "BAP id0b direct materializer done-gate",
    0x0DBD: "BAP route-progress callback setter wrapper",
    0x0DBE: "BAP route-progress direct tick",
    0x0DC0: "BAP push handler entry",
    0x0DC1: "BAP push state lookup returned",
    0x0DC2: "BAP push parser returned",
    0x0DC3: "BAP push state handler returned",
    0x0DC4: "BAP 0x1b parser entered",
    0x0DC5: "BAP 0x1b state handler entered",
    0x0DC6: "BAP 0x1b state helper returned",
    0x0DC7: "BAP 0x1b profile helper entered",
    0x0DC8: "BAP 0x1b account manager resolved",
    0x0DC9: "BAP 0x1b profile target resolved",
    0x0DCA: "BAP 0x1b account copy reached",
    0x0DCB: "BAP 0x1b profile notification reached",
    0x0DCC: "BAP 0x1b profile notification entered",
    0x0DCD: "BAP 0x1b profile notification flag store",
    0x0DCE: "BAP 0x1b profile notification copy returned",
    0x0DCF: "BAP route/profile selection predicate",
    0x0DDE: "BAP 0x1b account copy returned",
    0x0DDF: "BAP 0x1b profile notification callsite args",
    0x0DD5: "BAP 0x1b profile helper raw entry",
    0x0DD0: "raw event enqueue entry",
    0x0DD1: "raw queued-message dispatch entry",
    0x0DD2: "raw queued-message accepted by switch",
    0x0DD3: "raw registered-message handler lookup",
    0x0DD4: "raw event submit entry",
    0x0DE0: "BAP 0x09 state handler entered",
    0x0DE1: "BAP 0x09 account manager resolved",
    0x0DE2: "BAP 0x09 account lookup returned",
    0x0DE3: "BAP 0x09 slot lookup entered",
    0x0DE4: "BAP 0x09 slot lookup iteration",
    0x0DE5: "BAP 0x09 slot lookup returned",
    0x0DE6: "BAP 0x09 account apply returned",
    0x0D70: "type-0x11 builder entry",
    0x0D71: "type-0x11 builder selected row",
    0x0D72: "type-0x11 builder route/parser",
    0x0D73: "type-0x11 builder parser flags",
    0x0D74: "type-0x11 builder parser status",
    0x0D75: "type-0x11 builder serialize call",
    0x0BC0: "BAP outer caller virtual call",
    0x0BC1: "BAP outer caller epilogue",
    0x0BD0: "BAP high caller after outer pump",
    0x0BD1: "BAP high caller profile/status call",
    0x0BD2: "BAP high caller epilogue",
    0x0BE0: "BAP state-machine epilogue",
    0x0BE1: "BAP bootflow first loop entry",
    0x0BE2: "BAP bootflow first loop resolve",
    0x0BE3: "BAP bootflow first loop tick",
    0x0BE4: "BAP bootflow first loop increment",
    0x0BE5: "BAP bootflow second loop entry",
    0x0BE6: "BAP bootflow second loop resolve",
    0x0BE7: "BAP bootflow second loop tick",
    0x0BE8: "BAP bootflow second loop increment",
    0x0BE9: "BAP bootflow caller epilogue",
    0x0BF0: "scheduler optional global callback",
    0x0BF1: "scheduler event callback",
    0x0BF2: "scheduler event inner callback",
    0x0BF3: "scheduler event post-inner state",
    0x0BF4: "scheduler event completion entry",
    0x0BF5: "scheduler event completion lookup",
    0x0BF6: "scheduler inner 0x002fef8c subcall entry",
    0x0BF7: "scheduler inner 0x002fef8c subcall returned",
    0x0BF8: "scheduler inner 0x002fef8c step entry",
    0x0BF9: "scheduler inner 0x002fef8c first state gate",
    0x0BFA: "scheduler inner 0x002fef8c post UI-frame call",
    0x0BFB: "scheduler inner 0x002fef8c before 0x0029d038",
    0x0BFC: "scheduler inner 0x002fef8c after 0x0029d038",
    0x0BFD: "scheduler inner 0x002fef8c final optional branch",
    0x0BFE: "scheduler inner 0x002fef8c epilogue",
    0x0C00: "scheduler inner 0x002fef8c hot block entry",
    0x0C01: "scheduler inner 0x002fef8c after first hot-call cluster",
    0x0C02: "scheduler inner 0x002fef8c before final hot calls",
    0x0C10: "scheduler callee 0x0079666c entry",
    0x0C11: "scheduler callee 0x0079666c early gate",
    0x0C12: "scheduler callee 0x0079666c optional block entry",
    0x0C13: "scheduler callee 0x0079666c after 0x00687ab8",
    0x0C14: "scheduler callee 0x0079666c after 0x001213f0",
    0x0C15: "scheduler callee 0x0079666c after 0x0030ff48",
    0x0C16: "scheduler callee 0x0079666c after 0x00121518",
    0x0C17: "scheduler callee 0x0079666c after 0x007985d8",
    0x0C18: "scheduler callee 0x0079666c init gate",
    0x0C19: "scheduler callee 0x0079666c init block entry",
    0x0C1A: "scheduler callee 0x0079666c after first init call",
    0x0C1B: "scheduler callee 0x0079666c after bulk init calls",
    0x0C1C: "scheduler callee 0x0079666c after final setup calls",
    0x0C1D: "scheduler callee 0x0079666c epilogue",
    0x0CF0: "BAP 0x0b stage-19 callback lookup",
    0x0CF1: "BAP 0x0b stage-19 callback lookup returned",
    0x0D00: "BAP 0x0b stage-19 callback args",
    0x0D01: "BAP 0x0b stage-19 callback returned",
    0x0D10: "BAP 0x0b generated dispatch entry",
    0x1D10: "raw 0x1d outer gate snapshot",
    0x1D11: "raw 0x1d producer call before",
    0x1D12: "raw 0x1d producer call after",
    0x1D13: "raw 0x1d producer global snapshot",
    0x1D14: "raw 0x1d producer busy path",
    0x1D20: "raw 0x1d state8 store A before",
    0x1D21: "raw 0x1d state8 store A after",
    0x1D22: "raw 0x1d state8 store B before",
    0x1D23: "raw 0x1d state8 store B after",
    0x1D30: "raw 0x1d init-copy lifecycle",
    0x1D31: "raw 0x1d setter owner lifecycle",
    0x1D32: "raw 0x1d setter +0x88 lifecycle",
    0x1D40: "raw 0x1d activity state-6 check A",
    0x1D41: "raw 0x1d activity mode check A",
    0x1D42: "raw 0x1d activity state-6 check B",
    0x1D43: "raw 0x1d activity mode check B",
    0x1D44: "raw 0x1d activity state-6 check C",
    0x1D45: "raw 0x1d activity state-6 check D",
    0x2E10: "activity terminal helper return snapshot",
}

for _index in range(29):
    TAG_NAMES[0x0C20 + _index] = (
        f"scheduler callee 0x0079666c bulk call {_index} entry"
    )
    TAG_NAMES[0x0C60 + _index] = (
        f"scheduler callee 0x0079666c bulk call {_index} returned"
    )

LABELS = {
    0x000: "last_tag",
    0x004: "completion_parser_ret",
    0x008: "completion_consumed_len",
    0x00C: "completion_dispatch_ret",
    0x010: "promotion_r3",
    0x014: "promotion_r4",
    0x018: "promotion_r5",
    0x01C: "promotion_r6",
    0x020: "promotion_r7",
    0x024: "promotion_r8",
    0x028: "promotion_r9",
    0x02C: "promotion_r10",
    0x034: "response_state",
    0x038: "response_parser_ret",
    0x03C: "response_consumed_len",
    0x040: "response_event_index",
    0x044: "response_event_payload_len",
    0x048: "apply_arg_r4",
    0x04C: "apply_arg_r5",
    0x050: "apply_arg_r6",
    0x054: "apply_arg_r7",
    0x058: "apply_arg_r8",
    0x05C: "apply_arg_r9",
    0x060: "apply_arg_r10",
    0x064: "response_entry_r3",
    0x068: "response_entry_r4",
    0x06C: "apply_ret",
    0x070: "apply_validator_ret",
    0x074: "apply_queue_count_at_validation",
    0x078: "apply_queue_capacity_at_validation",
    0x07C: "apply_queue_cursor_at_validation",
    0x080: "apply_alloc_ret",
    0x084: "apply_queue_count_at_alloc",
    0x088: "apply_queue_cursor_at_alloc",
    0x08C: "apply_commit_ret",
    0x090: "apply_row_ptr",
    0x094: "apply_process_gate",
    0x098: "apply_process_count",
    0x09C: "apply_process_cursor",
    0x0A0: "apply_loop_type",
    0x0A4: "apply_loop_index",
    0x0A8: "apply_final_callback_ret",
    0x0AC: "outer_dispatch_manager",
    0x0B0: "outer_dispatch_row",
    0x0B4: "outer_dispatch_state",
    0x0B8: "completion_entry_r3",
    0x0BC: "completion_entry_r4",
    0x0C0: "completion_entry_r5",
    0x0C4: "completion_entry_r6",
    0x0C8: "completion_entry_r7",
    0x0CC: "completion_entry_r8",
    0x0D0: "completion_entry_r9",
    0x0D4: "completion_entry_r10",
    0x0D8: "readiness_manager",
    0x0DC: "readiness_queue_count",
    0x0E0: "readiness_processed_cursor",
    0x0E4: "readiness_ret",
    0x0EC: "drain_manager",
    0x0F0: "drain_arg_r4",
    0x0F4: "drain_arg_r5",
    0x0F8: "drain_arg_r6",
    0x0FC: "drain_arg_r7",
    0x100: "drain_entry_queue_count",
    0x104: "drain_entry_processed_cursor",
    0x108: "drain_entry_queue_cursor",
    0x10C: "drain_ret",
    0x110: "drain_after_queue_count",
    0x114: "drain_after_processed_cursor",
    0x118: "retire_manager",
    0x11C: "retire_entry_primary_count",
    0x120: "retire_entry_processed_cursor",
    0x124: "retire_entry_secondary_count",
    0x128: "retire_ret",
    0x12C: "retire_after_primary_count",
    0x130: "retire_after_processed_cursor",
    0x134: "retire_after_secondary_count",
    0x138: "retire_after_secondary_cursor",
    0x13C: "secondary_manager",
    0x140: "secondary_entry_primary_count",
    0x144: "secondary_entry_secondary_count",
    0x148: "secondary_entry_secondary_cursor",
    0x14C: "secondary_entry_manager_state",
    0x150: "secondary_row_ptr",
    0x154: "secondary_row_class_id",
    0x158: "secondary_row_payload_or_event_id",
    0x15C: "secondary_row_field_10",
    0x160: "secondary_row_field_14",
    0x164: "secondary_handler_lookup_ret",
    0x168: "secondary_handler_lookup_row",
    0x16C: "secondary_callback_target",
    0x170: "secondary_callback_arg_r9",
    0x174: "secondary_callback_arg_r6",
    0x178: "secondary_callback_handler",
    0x180: "secondary_callback_ret",
    0x188: "retire_row_ptr",
    0x18C: "retire_row_word_00",
    0x190: "retire_row_word_04",
    0x194: "retire_row_word_08",
    0x198: "completion_call0_target",
    0x19C: "completion_call0_object",
    0x1A0: "completion_decode_target",
    0x1A4: "completion_decode_arg_r20",
    0x1A8: "completion_decode_arg_r21",
    0x1AC: "completion_decode_arg_r22",
    0x1B0: "completion_decode_arg_r26",
    0x1B4: "completion_handler_target",
    0x1B8: "completion_handler_object",
    0x1BC: "completion_handler_arg_r28",
    0x1C0: "completion_handler_arg_r26",
    0x1C4: "completion_handler_arg_r29",
    0x1C8: "completion_handler_arg_r30",
    0x1CC: "generated_selected_callback_target",
    0x1D0: "generated_selected_callback_object",
    0x1D4: "generated_selected_callback_arg_r4",
    0x1D8: "generated_selected_callback_arg_r5",
    0x1DC: "generated_selected_callback_arg_r26",
    0x1E0: "completion_fallback_target",
    0x1E4: "completion_fallback_object",
    0x1E8: "completion_fallback_arg_r23",
    0x1F0: "parser0b_entry_r3",
    0x1F4: "parser0b_entry_r4",
    0x1F8: "parser0b_entry_r5",
    0x1FC: "parser0b_entry_r6",
    0x200: "parser0b_entry_r7",
    0x204: "parser0b_entry_r8",
    0x208: "parser0b_entry_r9",
    0x20C: "parser0b_entry_r10",
    0x210: "parser0b_return_r3",
    0x214: "parser0b_return_r4",
    0x218: "parser0b_return_r5",
    0x21C: "parser0b_return_r6",
    0x220: "parser0b_return_r7",
    0x224: "parser0b_return_r8",
    0x228: "parser0b_return_r9",
    0x22C: "parser0b_return_r10",
    0x230: "parser_lookup_shifted_index",
    0x234: "parser_lookup_table_base",
    0x238: "parser_lookup_result",
    0x23C: "parser_lookup_lr",
    0x240: "primary_drain_slot0_parser_object",
    0x244: "primary_drain_slot0_target",
    0x248: "primary_drain_slot0_row_ptr",
    0x24C: "primary_drain_slot0_row_word_00",
    0x250: "primary_drain_slot0_row_word_04",
    0x254: "primary_drain_slot0_row_word_08",
    0x258: "primary_drain_slot0_row_word_10",
    0x25C: "primary_drain_slot0_row_word_14",
    0x260: "primary_drain_slot0_ret",
    0x264: "primary_drain_slot0_lr_before",
    0x268: "primary_ret_epilogue_r3",
    0x26C: "primary_ret_epilogue_r1",
    0x270: "primary_ret_epilogue_saved_lr",
    0x274: "primary_ret_epilogue_manager",
    0x278: "primary_ret_epilogue_r28",
    0x27C: "primary_ret_epilogue_r29",
    0x280: "caller_after_retire_r3",
    0x284: "caller_after_retire_r1",
    0x288: "caller_after_retire_manager",
    0x28C: "caller_after_retire_handler_object",
    0x290: "caller_after_retire_prev_call_ret",
    0x294: "caller_after_retire_return_flag",
    0x298: "caller_after_retire_error_slot",
    0x29C: "caller_after_retire_row_ptr",
    0x2A0: "caller_after_retire_row_word_00",
    0x2A4: "caller_after_retire_row_word_04",
    0x2A8: "caller_after_retire_row_word_08",
    0x2AC: "caller_cleanup_return_flag",
    0x2B0: "caller_cleanup_error_slot",
    0x2B4: "caller_cleanup_row_ptr",
    0x2B8: "caller_cleanup_row_word_00",
    0x2BC: "caller_cleanup_row_word_04",
    0x2C0: "caller_cleanup_row_word_08",
    0x2C4: "caller_epilogue_return_r3",
    0x2C8: "caller_epilogue_error_slot",
    0x2CC: "caller_epilogue_r1",
    0x2D0: "caller_epilogue_saved_lr",
    0x2D4: "caller_epilogue_return_flag",
    0x2D8: "outer_virtual_object",
    0x2DC: "outer_virtual_target",
    0x2E0: "outer_virtual_manager",
    0x2E4: "outer_virtual_current_slot",
    0x2E8: "outer_virtual_accumulator",
    0x2EC: "outer_virtual_ret",
    0x2F0: "outer_virtual_lr_before",
    0x2F4: "outer_epilogue_return_r3",
    0x2F8: "outer_epilogue_saved_lr",
    0x2FC: "outer_epilogue_return_flag",
    0x300: "high_after_outer_ret_r3",
    0x304: "high_after_outer_r1",
    0x308: "high_after_outer_manager",
    0x30C: "high_after_outer_stack_slot",
    0x310: "high_after_outer_saved_lr",
    0x314: "high_profile_call_arg_r3",
    0x318: "high_profile_call_arg_r4",
    0x31C: "high_profile_call_stack_slot",
    0x320: "high_profile_call_ret",
    0x324: "high_profile_call_lr_before",
    0x328: "high_epilogue_saved_lr",
    0x32C: "high_epilogue_stack_slot",
    0x330: "high_epilogue_manager",
    0x334: "high_epilogue_r31",
    0x338: "high_epilogue_return_r3",
    0x33C: "state_machine_epilogue_return_r3",
    0x340: "state_machine_epilogue_r1",
    0x344: "state_machine_epilogue_saved_lr",
    0x348: "state_machine_epilogue_manager",
    0x34C: "state_machine_epilogue_state",
    0x350: "state_machine_epilogue_error_slot",
    0x354: "first_loop_entry_manager",
    0x358: "first_loop_entry_index",
    0x35C: "first_loop_entry_offset",
    0x360: "first_loop_entry_table_base",
    0x364: "first_loop_entry_slot_addr",
    0x368: "first_loop_entry_slot_id",
    0x36C: "first_loop_resolve_index",
    0x370: "first_loop_resolve_offset",
    0x374: "first_loop_resolve_id",
    0x378: "first_loop_resolve_object",
    0x37C: "first_loop_tick_object",
    0x380: "first_loop_tick_ret",
    0x384: "first_loop_tick_lr_before",
    0x388: "first_loop_increment_ret_r3",
    0x38C: "first_loop_increment_index",
    0x390: "first_loop_increment_offset",
    0x394: "first_loop_increment_object",
    0x398: "first_loop_increment_manager",
    0x39C: "scheduler_global_object",
    0x3A0: "scheduler_global_target",
    0x3A4: "scheduler_global_ret",
    0x3A8: "scheduler_event_record",
    0x3AC: "scheduler_event_handler_ptr",
    0x3B0: "scheduler_event_target",
    0x3B4: "scheduler_event_ret",
    0x3B8: "scheduler_inner_event_record",
    0x3BC: "scheduler_inner_context",
    0x3C0: "scheduler_inner_target",
    0x3C4: "scheduler_inner_ret",
    0x3C8: "scheduler_post_inner_record",
    0x3CC: "scheduler_post_inner_context",
    0x3D0: "scheduler_post_inner_count",
    0x3D4: "scheduler_post_inner_limit",
    0x3D8: "scheduler_post_inner_table",
    0x3DC: "scheduler_post_inner_event_count",
    0x3E0: "bootflow_caller_epilogue_r3",
    0x3E4: "bootflow_caller_epilogue_r1",
    0x3E8: "bootflow_caller_epilogue_saved_lr",
    0x3EC: "bootflow_caller_epilogue_manager",
    0x3F0: "scheduler_completion_record",
    0x3F4: "scheduler_completion_context",
    0x3F8: "scheduler_completion_event_field10",
    0x3FC: "scheduler_completion_event_field14",
    0x400: "scheduler_completion_context_table",
    0x404: "scheduler_completion_context_limit",
    0x408: "scheduler_lookup_arg_r3",
    0x40C: "scheduler_lookup_arg_r4",
    0x410: "scheduler_lookup_ret",
    0x414: "scheduler_inner_trace_call_site",
    0x418: "scheduler_inner_trace_target",
    0x41C: "scheduler_inner_trace_return_site",
    0x420: "scheduler_inner_trace_arg_r3",
    0x424: "scheduler_inner_trace_arg_r4",
    0x428: "scheduler_inner_trace_arg_r5",
    0x42C: "scheduler_inner_trace_r31",
    0x430: "scheduler_inner_trace_r30",
    0x434: "scheduler_inner_trace_ret_r3",
    0x438: "scheduler_inner_step_site",
    0x43C: "scheduler_inner_step_r1",
    0x440: "scheduler_inner_step_r31",
    0x444: "scheduler_inner_step_r30",
    0x448: "scheduler_inner_step_r3",
    0x44C: "scheduler_inner_step_lr",
    0x450: "scheduler_inner_step_flag_1c",
    0x454: "scheduler_inner_step_flag_1d",
    0x458: "scheduler_inner_step_flag_1e",
    0x45C: "scheduler_inner_step_word_14",
    0x460: "scheduler_79666c_step_site",
    0x464: "scheduler_79666c_step_r1",
    0x468: "scheduler_79666c_step_r3",
    0x46C: "scheduler_79666c_step_r30",
    0x470: "scheduler_79666c_step_r31",
    0x474: "scheduler_79666c_step_lr",
    0x484: "scheduler_79666c_bulk_call_site",
    0x488: "scheduler_79666c_bulk_call_target",
    0x48C: "scheduler_79666c_bulk_call_arg_r3",
    0x490: "scheduler_79666c_bulk_call_ret_r3",
    0x494: "route_select_arg_r3",
    0x498: "route_select_arg_r4",
    0x49C: "route_select_arg_r5",
    0x4A0: "route_select_lr",
    0x4A4: "route_select_record_base",
    0x4A8: "route_select_primary_active",
    0x4AC: "route_select_alt_active",
    0x4B0: "route_select_primary_word_104",
    0x4B4: "route_select_primary_word_108",
    0x4B8: "route_select_primary_word_110",
    0x4BC: "route_select_primary_word_13c",
    0x4C0: "route_select_alt_word_104",
    0x4C4: "route_select_alt_word_108",
    0x4C8: "route_select_alt_word_110",
    0x4CC: "route_select_alt_word_13c",
    0x4D0: "route_select_ret",
    0x500: "stage19_callback_call_site",
    0x504: "stage19_callback_arg_r3",
    0x508: "stage19_callback_arg_r10",
    0x50C: "stage19_callback_r30",
    0x510: "stage19_callback_r31",
    0x518: "stage19_callback_arg_r4_hi",
    0x51C: "stage19_callback_arg_r4_lo",
    0x520: "stage19_callback_arg_r5_hi",
    0x524: "stage19_callback_arg_r5_lo",
    0x528: "stage19_callback_arg_r6_hi",
    0x52C: "stage19_callback_arg_r6_lo",
    0x530: "stage19_callback_arg_r7_hi",
    0x534: "stage19_callback_arg_r7_lo",
    0x538: "stage19_callback_arg_r8_hi",
    0x53C: "stage19_callback_arg_r8_lo",
    0x540: "stage19_callback_arg_r9_hi",
    0x544: "stage19_callback_arg_r9_lo",
    0x548: "stage19_response_obj_qword0_hi",
    0x54C: "stage19_response_obj_qword0_lo",
    0x550: "stage19_response_obj_qword1_hi",
    0x554: "stage19_response_obj_qword1_lo",
    0x558: "stage19_response_obj_qword2_hi",
    0x55C: "stage19_response_obj_qword2_lo",
    0x560: "stage19_response_obj_qword3_hi",
    0x564: "stage19_response_obj_qword3_lo",
    0x568: "stage19_response_obj_qword4_hi",
    0x56C: "stage19_response_obj_qword4_lo",
    0x570: "stage19_response_obj_qword5_hi",
    0x574: "stage19_response_obj_qword5_lo",
    0x578: "stage19_response_obj_qword6_hi",
    0x57C: "stage19_response_obj_qword6_lo",
    0x580: "stage19_state_word_00",
    0x584: "stage19_state_word_04",
    0x588: "stage19_state_word_08",
    0x58C: "stage19_state_word_0c",
    0x590: "stage19_state_word_10",
    0x594: "stage19_state_word_14",
    0x598: "stage19_state_word_18",
    0x59C: "stage19_state_word_1c",
    0x5A0: "stage19_callback_ret_r3",
    0x5A8: "stage19_lookup_call_site",
    0x5AC: "stage19_lookup_arg_r3",
    0x5B0: "stage19_lookup_r30",
    0x5B4: "stage19_lookup_r31",
    0x5B8: "stage19_lookup_obj_qword0_hi",
    0x5BC: "stage19_lookup_obj_qword0_lo",
    0x5C0: "stage19_lookup_obj_qword1_hi",
    0x5C4: "stage19_lookup_obj_qword1_lo",
    0x5C8: "stage19_lookup_obj_qword2_hi",
    0x5CC: "stage19_lookup_obj_qword2_lo",
    0x5D0: "stage19_lookup_obj_qword3_hi",
    0x5D4: "stage19_lookup_obj_qword3_lo",
    0x5D8: "stage19_lookup_obj_qword4_hi",
    0x5DC: "stage19_lookup_obj_qword4_lo",
    0x5E0: "stage19_lookup_obj_qword5_hi",
    0x5E4: "stage19_lookup_obj_qword5_lo",
    0x5E8: "stage19_lookup_obj_qword6_hi",
    0x5EC: "stage19_lookup_obj_qword6_lo",
    0x5F0: "stage19_lookup_ret_r3",
    0x600: "dispatch_entry_arg_r3",
    0x604: "dispatch_entry_arg_r4",
    0x608: "dispatch_entry_arg_r5",
    0x60C: "dispatch_entry_arg_r6",
    0x610: "dispatch_entry_arg_r7",
    0x614: "dispatch_entry_arg_r8",
    0x618: "dispatch_entry_arg_r9",
    0x61C: "dispatch_entry_arg_r10",
    0x620: "dispatch_entry_r1",
    0x624: "dispatch_entry_lr",
    0x628: "router_entry_arg_r3",
    0x62C: "router_entry_r1",
    0x630: "router_gate1_ret",
    0x634: "router_gate2_ret",
    0x638: "router_generated_arg_r31",
    0x63C: "router_generated_ret",
    0x640: "router_fallback_arg_r3",
    0x644: "router_fallback_arg_r4",
    0x648: "router_fallback_ret",
    0x64C: "secondary_router_manager",
    0x650: "secondary_router_manager_state",
    0x654: "secondary_router_primary_count",
    0x658: "secondary_router_secondary_count",
    0x65C: "secondary_count_manager",
    0x660: "secondary_count_primary_count",
    0x664: "secondary_count_cursor",
    0x668: "secondary_count_value",
    0x66C: "secondary_router_row_ptr",
    0x670: "secondary_router_row_word_00",
    0x674: "secondary_router_row_word_04",
    0x678: "secondary_router_row_word_08",
    0x67C: "secondary_router_row_word_10",
    0x680: "secondary_router_row_word_14",
    0x684: "secondary_router_lookup_ret",
    0x688: "secondary_router_lookup_row",
    0x68C: "secondary_router_callback_target",
    0x690: "secondary_router_callback_arg_r3",
    0x694: "secondary_router_callback_arg_r4",
    0x698: "secondary_router_callback_arg_r5",
    0x69C: "secondary_router_callback_arg_r6",
    0x6A0: "secondary_router_callback_arg_r7",
    0x6A4: "secondary_router_callback_arg_r9",
    0x6A8: "secondary_router_callback_ret",
    0x6AC: "response_parser_object_ptr",
    0x6B0: "response_parser_object_word_00",
    0x6B4: "response_parser_object_word_04",
    0x6B8: "response_parser_object_word_08",
    0x6BC: "response_parser_object_word_0c",
    0x6C0: "response_parser_object_word_10",
    0x6C4: "response_parser_object_word_14",
    0x6C8: "response_parser_object_word_18",
    0x6CC: "primary_router_callback_row_ptr",
    0x6D0: "primary_router_callback_target",
    0x6D4: "primary_router_callback_arg_r3",
    0x6D8: "primary_router_callback_arg_r4",
    0x6DC: "primary_router_callback_arg_r5",
    0x6E0: "primary_router_callback_arg_r6",
    0x6E4: "primary_router_callback_arg_r7",
    0x6E8: "primary_router_row_word_00",
    0x6EC: "primary_router_row_word_04",
    0x6F0: "primary_router_row_word_08",
    0x6F4: "primary_router_row_word_10",
    0x6F8: "primary_router_row_word_14",
    0x6FC: "primary_router_callback_ret",
    0x700: "retire_route_manager",
    0x704: "retire_route_opd",
    0x708: "retire_route_target",
    0x70C: "retire_route_arg_r4",
    0x710: "retire_route_row_ptr",
    0x714: "retire_route_row_word_00",
    0x718: "retire_route_row_word_04",
    0x71C: "retire_route_row_word_08",
    0x720: "retire_route_row_word_10",
    0x724: "retire_route_row_word_14",
    0x728: "retire_route_primary_count",
    0x72C: "retire_route_secondary_count",
    0x730: "retire_route_ret",
    0x734: "retire_secondary_alloc_ret",
    0x738: "retire_secondary_count_before_commit",
    0x73C: "retire_secondary_cursor_before_commit",
    0x740: "retire_secondary_capacity",
    0x744: "retire_copied_secondary_row_ptr",
    0x748: "retire_copied_secondary_word_00",
    0x74C: "retire_copied_secondary_word_04",
    0x750: "retire_copied_secondary_word_08",
    0x754: "retire_copied_secondary_word_10",
    0x758: "retire_copied_secondary_word_14",
    0x75C: "response_extra_word_00",
    0x760: "response_extra_word_04",
    0x764: "response_extra_word_08",
    0x768: "response_extra_word_0c",
    0x76C: "response_extra_word_40",
    0x770: "response_extra_word_44",
    0x774: "response_extra_word_50",
    0x778: "response_extra_word_54",
    0x780: "outer_source_envelope_ptr",
    0x784: "outer_source_len",
    0x788: "outer_source_buf_ptr",
    0x78C: "outer_source_word_00",
    0x790: "outer_source_word_04",
    0x794: "outer_source_word_08",
    0x798: "outer_source_word_0c",
    0x79C: "outer_source_word_10",
    0x7A0: "outer_source_word_14",
    0x7A4: "outer_source_word_18",
    0x7A8: "outer_source_word_1c",
    0x7AC: "outer_decoded_object_ptr",
    0x7B0: "outer_decoded_word_00",
    0x7B4: "outer_decoded_word_04",
    0x7B8: "outer_decoded_word_08",
    0x7BC: "outer_decoded_word_0c",
    0x7C0: "outer_decoded_word_10",
    0x7C4: "outer_decoded_word_14",
    0x7C8: "builder_arg_r3",
    0x7CC: "builder_arg_r4",
    0x7D0: "builder_sidecar_ptr",
    0x7D4: "builder_arg_r6",
    0x7D8: "builder_arg_r7",
    0x7DC: "builder_sidecar_word_00",
    0x7E0: "builder_sidecar_word_04",
    0x7E4: "builder_sidecar_word_08",
    0x7E8: "builder_sidecar_word_0c",
    0x7EC: "builder_sidecar_word_40",
    0x7F0: "builder_sidecar_word_44",
    0x7F4: "builder_sidecar_word_50",
    0x7F8: "builder_sidecar_word_54",
    0x800: "serialize_object_ptr",
    0x804: "serialize_object_word_00",
    0x808: "serialize_object_word_04",
    0x80C: "serialize_object_word_08",
    0x810: "serialize_object_word_0c",
    0x814: "serialize_object_word_10",
    0x818: "serialize_object_word_14",
    0x81C: "serialize_object_word_18",
    0x820: "serialize_object_word_1c",
    0x824: "serialize_sidecar_word_00",
    0x828: "serialize_sidecar_word_04",
    0x82C: "serialize_sidecar_word_50",
    0x830: "serialize_sidecar_word_54",
    0x834: "serialize_ret",
    0x838: "enqueue_caller_lr",
    0x83C: "enqueue_arg_r3",
    0x840: "enqueue_arg_r4",
    0x844: "enqueue_arg_r5",
    0x848: "enqueue_arg_r6",
    0x84C: "enqueue_arg_r7",
    0x850: "enqueue_arg_r8_hi",
    0x854: "enqueue_arg_r8_lo",
    0x858: "secondary_router_row_word_18",
    0x85C: "secondary_router_row_word_1c",
    0x860: "secondary_router_row_word_20",
    0x864: "secondary_router_row_word_24",
    0x868: "secondary_router_row_word_28",
    0x86C: "secondary_router_row_word_2c",
    0x870: "response_result_ptr",
    0x874: "response_result_word_00",
    0x878: "response_result_word_04",
    0x87C: "response_result_word_08",
    0x880: "response_result_word_0c",
    0x884: "response_result_word_10",
    0x888: "response_result_word_14",
    0x88C: "response_result_word_18",
    0x890: "response_result_word_1c",
    0x894: "response_result_word_20",
    0x898: "response_result_word_24",
    0x89C: "response_result_word_28",
    0x8A0: "response_result_word_2c",
    0x8A4: "response_result_word_30",
    0x8A8: "response_result_word_34",
    0x8AC: "response_result_word_38",
    0x8B0: "response_result_word_3c",
    0x8B4: "validator_entry_r3",
    0x8B8: "validator_entry_r4_result_ptr",
    0x8BC: "validator_entry_r5_consumed_len",
    0x8C0: "validator_object_word_00",
    0x8C4: "validator_object_word_04",
    0x8C8: "validator_object_word_08",
    0x8CC: "validator_object_word_0c",
    0x8D0: "validator_field_id",
    0x8D4: "validator_field_lookup_ret",
    0x8D8: "validator_descriptor_ptr",
    0x8DC: "validator_descriptor_word_00",
    0x8E0: "validator_descriptor_word_04",
    0x8E4: "validator_descriptor_word_08",
    0x8E8: "validator_descriptor_word_0c",
    0x8EC: "validator_descriptor_word_10",
    0x8F0: "validator_descriptor_word_14",
    0x8F4: "validator_field_value_ptr",
    0x8F8: "validator_helper_ret",
    0x8FC: "apply_decode_result_ptr",
    0x900: "apply_decode_result_word_00",
    0x904: "apply_decode_result_word_04",
    0x908: "apply_decode_result_word_08",
    0x90C: "apply_decode_result_word_0c",
    0x910: "apply_parser_object_ptr",
    0x914: "apply_parser_vtable",
    0x918: "apply_parser_slot14_opd",
    0x91C: "apply_parser_slot14_target",
    0x920: "apply_parser_slot1c_opd",
    0x924: "apply_parser_slot1c_target",
    0x930: "sim_serialize_entry_arg_r3",
    0x934: "sim_serialize_entry_word_00",
    0x938: "sim_serialize_entry_word_04",
    0x93C: "sim_serialize_entry_word_08",
    0x940: "sim_serialize_entry_word_0c",
    0x944: "sim_serialize_entry_word_10",
    0x948: "sim_serialize_entry_word_14",
    0x94C: "sim_serialize_insert_ret_r3",
    0x950: "sim_serialize_insert_handle",
    0x954: "sim_replay_entry_arg_r3",
    0x958: "sim_replay_entry_word_00",
    0x95C: "sim_replay_entry_word_04",
    0x960: "sim_replay_entry_word_08",
    0x964: "sim_replay_entry_word_0c",
    0x968: "sim_replay_entry_word_10",
    0x96C: "sim_replay_entry_word_14",
    0x970: "sim_replay_dispatch_arg_r3",
    0x974: "sim_replay_dispatch_word_00",
    0x978: "sim_replay_dispatch_word_04",
    0x97C: "sim_replay_dispatch_word_08",
    0x980: "sim_replay_dispatch_word_0c",
    0x984: "sim_replay_dispatch_word_10",
    0x988: "sim_replay_dispatch_word_14",
    0x98C: "sim_replay_dispatch_word_ec",
    0x990: "type11_builder_entry_lr",
    0x994: "type11_builder_entry_manager",
    0x998: "type11_builder_entry_arg_r5",
    0x99C: "type11_builder_entry_arg_r6",
    0x9A0: "type11_builder_secondary_count",
    0x9A4: "type11_builder_secondary_cursor",
    0x9A8: "type11_builder_secondary_table",
    0x9AC: "type11_builder_row_ptr",
    0x9B0: "type11_builder_row_word_00",
    0x9B4: "type11_builder_row_word_04",
    0x9B8: "type11_builder_row_word_08",
    0x9BC: "type11_builder_row_word_10",
    0x9C0: "type11_builder_row_word_14",
    0x9C4: "type11_builder_route_id",
    0x9C8: "type11_builder_parser_ptr",
    0x9CC: "type11_builder_flags_ret",
    0x9D0: "type11_builder_flag_byte",
    0x9D4: "type11_builder_status_ret",
    0x9D8: "type11_builder_status_halfword",
    0x9DC: "type11_builder_serialize_obj",
    0x9E0: "type11_builder_serialize_word_00",
    0x9E4: "type11_builder_serialize_word_04",
    0x9E8: "type11_builder_serialize_word_08",
    0x9EC: "type11_builder_serialize_word_0c",
    0x9F0: "type11_builder_serialize_word_10",
    0x9F4: "type11_builder_serialize_word_14",
    0x9F8: "type11_builder_serialize_word_ec",
    0x9FC: "type11_builder_serialize_ret",
    0xA00: "event_queue_submit_ptr",
    0xA04: "event_queue_submit_type",
    0xA08: "event_queue_submit_word_04",
    0xA0C: "event_queue_submit_word_08",
    0xA10: "event_queue_submit_word_0c",
    0xA20: "event_queue_poll_ptr",
    0xA24: "event_queue_poll_word_00",
    0xA28: "event_queue_poll_word_04",
    0xA2C: "event_queue_poll_word_08",
    0xA30: "event_queue_poll_word_0c",
    0xA34: "event_queue_poll_word_10",
    0xA38: "event_queue_poll_word_14",
    0xA40: "type11_submit_ptr",
    0xA44: "type11_submit_type_byte",
    0xA48: "type11_submit_word_00",
    0xA4C: "type11_submit_word_04",
    0xA50: "type11_submit_word_08",
    0xA54: "type11_submit_word_0c",
    0xA58: "type11_submit_word_10",
    0xA5C: "type11_submit_word_14",
    0xA60: "type11_submit_ret_r3",
    0xA64: "type11_copy_handle_ptr",
    0xA68: "type11_copy_len",
    0xA6C: "type11_copy_stack_ptr",
    0xA70: "type11_copy_dest_ptr",
    0xA74: "type11_copy_handle_word_00",
    0xA78: "type11_copy_handle_word_04",
    0xA7C: "type11_copy_handle_word_08",
    0xA80: "type11_copy_handle_word_0c",
    0xA84: "type11_copy_handle_word_10",
    0xA88: "type11_copy_handle_word_14",
    0xA8C: "type11_copy_return_r3",
    0xA90: "type11_copy_return_r4",
    0xA94: "type11_copy_return_r5",
    0xA98: "type11_copy_return_handle_ptr",
    0xA9C: "type11_copy_return_handle_word_00",
    0xAA0: "type11_copy_return_handle_word_04",
    0xAA4: "type11_copy_return_handle_word_08",
    0xAA8: "type11_copy_return_handle_word_0c",
    0xAAC: "type11_copy_return_handle_word_10",
    0xAB0: "type11_copy_return_handle_word_14",
    0xAB4: "type11_insert_gate_marker_hit",
    0xAB8: "type11_insert_gate_loaded_r4",
    0xABC: "type11_insert_gate_stack_handle",
    0xAC0: "route_mode_object_ptr",
    0xAC4: "route_mode_first_object_ptr",
    0xAC8: "route_mode_second_object_ptr",
    0xACC: "route_mode_saved_lr",
    0xAD0: "route_mode_field_04",
    0xAD4: "route_mode_word_00",
    0xAD8: "route_mode_word_08",
    0xADC: "route_setter_arg",
    0xAE0: "route_setter_lr",
    0xAE4: "route_setter_global_ptr",
    0xAE8: "route_setter_global_value_before",
    0xAEC: "route_gate_lr",
    0xAF0: "route_gate_state_ptr",
    0xAF4: "route_gate_state_byte_00",
    0xAF8: "route_gate_state_byte_01",
    0xAFC: "route_gate_state_byte_2740",
    0xB00: "route_gate_global_ptr",
    0xB04: "route_gate_global_value",
    0xB08: "route_gate_global_byte_04",
    0xB50: "route_init_object_ptr",
    0xB54: "route_init_mode_arg",
    0xB58: "route_init_child_state_ptr",
    0xB5C: "route_init_flag_arg",
    0xB60: "route_init_aux_arg",
    0xB64: "route_init_lr",
    0xB68: "route_init_word_00_before",
    0xB6C: "route_init_word_04_before",
    0xB70: "route_activate_state_ptr",
    0xB74: "route_activate_value",
    0xB78: "route_activate_lr",
    0xB7C: "route_activate_byte_00_before",
    0xB80: "route_activate_byte_01_before",
    0xB84: "route_activate_byte_2740_before",
    0xB88: "route_lifecycle_phase_arg",
    0xB8C: "route_lifecycle_phase_lr",
    0xB90: "route_lifecycle_phase_global_ptr",
    0xB94: "route_lifecycle_phase_global_value",
    0xB98: "route_lifecycle_slot_arg_r4",
    0xB9C: "route_lifecycle_slot_table_ptr",
    0xBA0: "slice_dispatch_object_ptr",
    0xBA4: "slice_dispatch_vtable_ptr",
    0xBA8: "slice_dispatch_slot_opd",
    0xBAC: "slice_dispatch_target",
    0xBB0: "slice_dispatch_lr",
    0xBB4: "activity_state_entry_manager",
    0xBB8: "activity_state_entry_account_slot",
    0xBBC: "activity_state_entry_private_slot",
    0xBC0: "activity_state_entry_current_slot",
    0xBC4: "activity_state_entry_payload_ptr",
    0xBC8: "activity_state_entry_lr",
    0xBCC: "activity_state_payload_word_00",
    0xBD0: "activity_state_payload_word_04",
    0xBD4: "activity_state_payload_word_08",
    0xBD8: "activity_state_payload_word_0c",
    0xBDC: "activity_state_payload_hword_58",
    0xBE0: "activity_state_payload_hword_5a",
    0xBE4: "activity_state_payload_hword_5c",
    0xBE8: "activity_state_payload_hword_5e",
    0xBEC: "activity_state_exit_result",
    0xBF0: "activity_state_exit_candidate_handle",
    0xBF4: "activity_state_exit_clear_flag",
    0xBF8: "activity_state_exit_slot_state_ptr",
    0xBFC: "activity_state_exit_account_slot",
    0xC00: "direct12d_payload_ptr",
    0xC04: "direct12d_entry_lr",
    0xC08: "direct12d_payload_word_00",
    0xC0C: "direct12d_payload_word_10",
    0xC10: "direct12d_payload_word_40",
    0xC14: "direct12d_payload_word_50",
    0xC18: "direct12d_payload_word_58",
    0xC1C: "direct12d_payload_word_68",
    0xC20: "direct12d_payload_word_6c",
    0xC24: "direct12d_payload_word_7c",
    0xC30: "direct12d_record_update_ret",
    0xC34: "direct12d_record_update_lr",
    0xC38: "direct12d_stack_word_80",
    0xC3C: "direct12d_stack_word_84",
    0xC40: "direct12d_stack_word_88",
    0xC44: "direct12d_stack_word_8c",
    0xC48: "direct12d_stack_word_90",
    0xC4C: "direct12d_stack_word_94",
    0xC50: "direct12d_stack_word_98",
    0xC54: "direct12d_stack_word_9c",
    0xC58: "direct12d_stack_word_a8",
    0xC60: "direct12d_final_success_flag",
    0xC64: "direct12d_final_registration_ret",
    0xC68: "route_copy_source_ptr",
    0xC6C: "route_copy_state_ptr",
    0xC70: "route_copy_global_ptr",
    0xC74: "route_copy_lr",
    0xC78: "route_copy_source_word_00",
    0xC7C: "route_copy_source_word_04",
    0xC80: "route_copy_source_word_08",
    0xC84: "route_copy_source_word_0c",
    0xC88: "route_copy_global_word_00_before",
    0xC8C: "route_copy_global_word_04_before",
    0xC90: "route_copy_global_word_08_before",
    0xC94: "route_copy_global_word_0c_before",
    0xC98: "route_copy_post_source_ptr",
    0xC9C: "route_copy_post_state_ptr",
    0xCA0: "route_copy_post_global_ptr",
    0xCA4: "route_copy_global_word_00_after",
    0xCA8: "route_copy_global_word_04_after",
    0xCAC: "route_copy_global_word_08_after",
    0xCB0: "route_copy_global_word_0c_after",
    0xCB4: "route_source_shared_slot_cb4",
    0xCB8: "route_source_shared_slot_cb8",
    0xCBC: "route_source_shared_slot_cbc",
    0xCC0: "route_source_shared_slot_cc0",
    0xCC4: "route_source_shared_slot_cc4",
    0xCC8: "route_source_shared_slot_cc8",
    0xCCC: "route_source_shared_slot_ccc",
    0xCD0: "route_source_shared_slot_cd0",
    0xCD4: "route_source_shared_slot_cd4",
    0xCD8: "route_source_shared_slot_cd8",
    0xCDC: "route_source_shared_slot_cdc",
    0xCE0: "route_source_shared_slot_ce0",
    0xCE4: "route_source_shared_slot_ce4",
    0xCE8: "route_source_shared_slot_ce8",
    0xCEC: "route_source_shared_slot_cec",
    0xCF0: "route_source_shared_slot_cf0",
    0xCF4: "route_source_shared_slot_cf4",
    0xCF8: "route_source_shared_slot_cf8",
    0xCFC: "route_source_shared_slot_cfc",
    0xD00: "route_source_shared_slot_d00",
    0xD04: "route_source_shared_slot_d04",
    0xD08: "route_source_shared_slot_d08",
    0xD10: "route_dispatch_shared_slot_d10",
    0xD14: "route_dispatch_shared_slot_d14",
    0xD18: "route_dispatch_shared_slot_d18",
    0xD1C: "route_dispatch_shared_slot_d1c",
    0xD20: "route_dispatch_shared_slot_d20",
    0xD24: "route_dispatch_shared_slot_d24",
    0xD28: "route_dispatch_shared_slot_d28",
    0xD2C: "route_dispatch_shared_slot_d2c",
    0xD30: "route_dispatch_shared_slot_d30",
    0xD34: "route_dispatch_shared_slot_d34",
    0xD38: "route_dispatch_shared_slot_d38",
    0xD3C: "route_dispatch_shared_slot_d3c",
    0xD40: "route_dispatch_shared_slot_d40",
    0xD44: "route_dispatch_shared_slot_d44",
    0xD48: "route_id0b_scheduler_arg",
    0xD4C: "route_id0b_scheduler_lr",
    0xD50: "route_id0b_scheduler_threshold",
    0xD54: "route_id0b_materialize_arg",
    0xD58: "route_id0b_materialize_lr",
    0xD5C: "route_id0b_materialize_ret",
    0xD60: "route_id0b_scheduler_count",
    0xD64: "route_id0b_materialize_count",
    0xD6C: "route_id0b_handler_lr",
    0xD70: "route_id0b_handler_builder_ret",
    0xD74: "route_id0b_handler_count",
    0xD78: "route_id0b_direct_pre_r31",
    0xD7C: "route_id0b_direct_pre_flag",
    0xD80: "route_dispatch_init_count_id00",
    0xD84: "route_dispatch_init_count_id01",
    0xD88: "route_dispatch_init_count_id02",
    0xD8C: "route_dispatch_init_count_id03",
    0xD90: "route_dispatch_init_count_id04",
    0xD94: "route_dispatch_init_count_id05",
    0xD98: "route_dispatch_init_count_id06",
    0xD9C: "route_dispatch_init_count_id07",
    0xDA0: "route_dispatch_init_count_id08",
    0xDA4: "route_dispatch_init_count_id09",
    0xDA8: "route_dispatch_init_count_id0a",
    0xDAC: "route_dispatch_init_count_id0b",
    0xDB0: "route_dispatch_init_count_id0c",
    0xDB4: "route_dispatch_init_count_id0d",
    0xDB8: "route_dispatch_init_count_id0e",
    0xDBC: "route_dispatch_init_count_id0f",
    0xDC0: "route_dispatch_init_count_id10",
    0xDC4: "route_dispatch_init_count_id11",
    0xDC8: "route_progress_tick_arg_ptr",
    0xDCC: "route_progress_tick_lr",
    0xDD0: "route_progress_tick_count",
    0xDD4: "route_progress_tick_arg_flags",
    0xDD8: "route_progress_tick_arg_word_08",
    0xDDC: "route_progress_tick_arg_word_0c",
    0xDE0: "route_progress_tick_state_ptr",
    0xDE4: "route_progress_tick_state_active",
    0xDE8: "route_progress_tick_state_value_before",
    0xDEC: "route_progress_tick_threshold",
    0xDF0: "route_progress_tick_state_value_after",
    0xE00: "raw_event_enqueue_count",
    0xE04: "raw_event_enqueue_type",
    0xE08: "raw_event_enqueue_length",
    0xE0C: "raw_event_enqueue_out_ptr",
    0xE10: "raw_event_enqueue_selector",
    0xE14: "raw_event_enqueue_global_queue",
    0xE20: "raw_message_dispatch_count",
    0xE24: "raw_message_dispatch_ptr",
    0xE28: "raw_message_dispatch_id",
    0xE2C: "raw_message_dispatch_flags",
    0xE30: "raw_message_dispatch_word_00",
    0xE34: "raw_message_dispatch_word_04",
    0xE38: "raw_message_dispatch_word_08",
    0xE3C: "raw_message_dispatch_word_0c",
    0xE40: "raw_message_switch_accept_count",
    0xE44: "raw_message_switch_accept_ptr",
    0xE48: "raw_message_switch_accept_id",
    0xE4C: "raw_message_switch_accept_flags",
    0xE50: "raw_message_switch_accept_word_00",
    0xE54: "raw_message_switch_accept_word_04",
    0xE58: "raw_message_switch_accept_word_08",
    0xE5C: "raw_message_switch_accept_word_0c",
    0xE60: "raw_message_handler_lookup_count",
    0xE64: "raw_message_handler_ptr",
    0xE68: "raw_message_handler_msg_ptr",
    0xE6C: "raw_message_handler_id",
    0xE70: "raw_message_handler_flags",
    0xE74: "raw_message_handler_word_00",
    0xE80: "raw_event_submit_count",
    0xE84: "raw_event_submit_ptr",
    0xE88: "raw_event_submit_id",
    0xE8C: "raw_event_submit_flags",
    0xE90: "raw_event_submit_word_00",
    0xE94: "raw_event_submit_word_04",
    0xE98: "raw_event_submit_word_08",
    0xE9C: "raw_event_submit_word_0c",
    0xB0C: "world_goal_decode_object",
    0xB10: "world_goal_decode_reader",
    0xB14: "world_goal_decode_byte_08_raw",
    0xB18: "world_goal_decode_field_00",
    0xB1C: "world_goal_decode_field_04",
    0xB20: "world_goal_decode_field_08",
    0xB24: "world_goal_current_object",
    0xB28: "world_goal_current_field_d4",
    0xB2C: "world_goal_current_field_d8",
    0xB30: "world_goal_current_flag_dc",
    0xB34: "world_goal_current_callback_ret",
    0xB38: "world_goal_pending_object",
    0xB3C: "world_goal_pending_field_e0",
    0xB40: "world_goal_pending_field_e4",
    0xB44: "world_goal_pending_flag_e8",
    0xB48: "world_goal_pending_callback_ret",
}

RAW_1D_BLOCKS = {
    0x1030: "raw1d_outer_gate",
    0x1050: "raw1d_producer_call_before",
    0x1070: "raw1d_producer_call_after",
    0x1090: "raw1d_producer_global",
    0x10B0: "raw1d_producer_busy_path",
    0x10D0: "raw1d_state8_store_a_before",
    0x10F0: "raw1d_state8_store_a_after",
    0x1110: "raw1d_state8_store_b_before",
    0x1130: "raw1d_state8_store_b_after",
}

for _base, _name in RAW_1D_BLOCKS.items():
    LABELS.update({
        _base + 0x00: f"{_name}_count",
        _base + 0x04: f"{_name}_owner_ptr",
        _base + 0x08: f"{_name}_owner_word_80",
        _base + 0x0C: f"{_name}_owner_word_88",
        _base + 0x10: f"{_name}_global_byte_02",
    })

RAW_1D_LIFECYCLE_BLOCKS = {
    0x1150: "raw1d_init_copy_lifecycle",
    0x1170: "raw1d_setter_owner_lifecycle",
    0x1190: "raw1d_setter_store_88_lifecycle",
}

for _base, _name in RAW_1D_LIFECYCLE_BLOCKS.items():
    LABELS.update({
        _base + 0x00: f"{_name}_count",
        _base + 0x04: f"{_name}_mode",
        _base + 0x08: f"{_name}_owner_ptr",
        _base + 0x0C: f"{_name}_owner_word_80",
        _base + 0x10: f"{_name}_owner_word_88",
    })

RAW_1D_STATE_MACHINE_BLOCKS = {
    0x11B0: "raw1d_activity_state6_check_a",
    0x11D0: "raw1d_activity_mode_check_a",
    0x11F0: "raw1d_activity_state6_check_b",
    0x1210: "raw1d_activity_mode_check_b",
    0x1230: "raw1d_activity_state6_check_c",
    0x1250: "raw1d_activity_state6_check_d",
}

for _base, _name in RAW_1D_STATE_MACHINE_BLOCKS.items():
    LABELS.update({
        _base + 0x00: f"{_name}_count",
        _base + 0x04: f"{_name}_result",
        _base + 0x08: f"{_name}_r18",
        _base + 0x0C: f"{_name}_r19",
        _base + 0x10: f"{_name}_r24",
        _base + 0x14: f"{_name}_r28",
    })

LABELS.update({
    0x127C: "activity_terminal_helper_runtime_force_false",
    0x1280: "activity_terminal_helper_count",
    0x1284: "activity_terminal_helper_selected_account",
    0x1288: "activity_terminal_helper_return",
    0x128C: "activity_terminal_helper_df4_ready",
    0x1290: "activity_terminal_helper_df4_state_ready",
    0x1294: "activity_terminal_helper_selected_df0",
    0x1298: "activity_terminal_helper_selected_df4",
    0x129C: "activity_terminal_helper_selected_flags_0128",
    0x12A0: "activity_terminal_helper_selected_byte_6442",
    0x12A4: "activity_state6_direct_writer_count",
    0x12A8: "activity_state6_direct_writer_slot",
    0x12AC: "activity_state6_direct_writer_context",
    0x12B0: "activity_state6_restore_writer_count",
    0x12B4: "activity_state6_restore_writer_slot",
    0x12B8: "activity_state6_restore_writer_context",
    0x12BC: "activity_state6_mode_writer_count",
    0x12C0: "activity_state6_mode_writer_slot",
    0x12C4: "activity_state6_mode_writer_selected_account",
    0x12C8: "activity_state6_helper_writer_count",
    0x12CC: "activity_state6_helper_writer_slot",
    0x12D0: "activity_state6_helper_writer_selected_account",
    0x12D4: "activity_peer_leave_runtime_hold",
    0x12D8: "activity_peer_leave_hold_count",
    0x12DC: "activity_peer_leave_hold_last_site",
    0x12E0: "activity_peer_leave_hold_last_slot",
    0x12E4: "activity_peer_leave_hold_last_selected_account",
    0x12E8: "activity_peer_leave_normal_count_site1",
    0x12EC: "activity_peer_leave_normal_count_site2",
    0x12F0: "activity_peer_leave_sender_entry_count",
    0x12F4: "activity_peer_leave_sender_entry_lr",
    0x12F8: "activity_peer_leave_sender_entry_r3",
    0x12FC: "activity_peer_leave_sender_entry_r4",
    0x1300: "activity_peer_leave_sender_entry_r5",
    0x1304: "activity_keepalive_send_callsite_control_count",
    0x1308: "activity_peer_leave_send_callsite_count",
    0x130C: "activity_send_transport_object",
    0x1310: "activity_send_transport_vtable",
    0x1314: "activity_send_transport_opd",
    0x1318: "activity_send_transport_code",
    0x131C: "activity_transport_send_count",
    0x1320: "activity_transport_send_last_lr",
    0x1324: "activity_transport_send_last_kind",
    0x1328: "activity_transport_send_last_body",
    0x132C: "activity_transport_send_last_length",
    0x1330: "activity_transport_send_last_context",
    0x1334: "activity_transport_send_kind0e_count",
    0x1338: "activity_transport_send_kind0e_lr",
    0x133C: "activity_transport_send_kind0e_object",
    0x1340: "activity_transport_send_kind0e_token",
    0x1344: "activity_transport_send_kind0e_body",
    0x1348: "activity_transport_send_kind0e_length",
    0x134C: "activity_transport_send_kind0e_context",
})


TAG_LABEL_OVERRIDES = {
    0x0DAA: {
        0xC68: "route_build_after_init_stack_ptr",
        0xC6C: "route_build_after_init_source_ptr",
        0xC70: "route_build_after_init_clear_byte_value",
        0xC74: "route_build_after_init_lr",
        0xC78: "route_build_after_init_route_word_00",
        0xC7C: "route_build_after_init_route_word_04",
        0xC80: "route_build_after_init_route_word_08",
        0xC84: "route_build_after_init_route_word_0c",
        0xC88: "route_build_after_init_route_byte_04",
        0xC8C: "route_build_after_init_source_word_00",
        0xC90: "route_build_after_init_source_flag_1581",
        0xC94: "route_build_after_init_source_flag_a51",
        0xC98: "route_build_after_init_source_flag_a50",
    },
    0x0DAB: {
        0xC68: "route_build_snapshot_stack_ptr",
        0xC6C: "route_build_snapshot_source_ptr",
        0xC70: "route_build_snapshot_decision_flag",
        0xC74: "route_build_snapshot_lr",
        0xC78: "route_build_snapshot_route_word_00",
        0xC7C: "route_build_snapshot_route_word_04",
        0xC80: "route_build_snapshot_route_word_08",
        0xC84: "route_build_snapshot_route_word_0c",
        0xC88: "route_build_snapshot_route_byte_04",
        0xC8C: "route_build_snapshot_source_flag_1580",
        0xC90: "route_build_snapshot_source_flag_a68",
        0xC94: "route_build_snapshot_source_flag_a5c",
        0xC98: "route_build_snapshot_source_word_a58",
    },
    0x0DB0: {
        0xC68: "route_source_gate_ret",
        0xC6C: "route_source_gate_lr",
        0xC70: "route_source_gate_state_ptr",
        0xC74: "route_source_gate_state_byte_00",
        0xC78: "route_source_gate_state_byte_01",
        0xC7C: "route_source_gate_state_byte_2740",
        0xC80: "route_source_gate_global_ptr",
        0xC84: "route_source_gate_global_value",
    },
    0x0DB1: {
        0xC88: "route_source_setup_stack_source_ptr",
        0xC8C: "route_source_setup_route_blob_ptr",
        0xC90: "route_source_setup_flag_1259",
        0xC94: "route_source_setup_flag_125a",
        0xC98: "route_source_setup_flag_125b",
        0xC9C: "route_source_setup_lr",
    },
    0x0DB2: {
        0xCA4: "route_source_call_arg_r3",
        0xCA8: "route_source_call_word_00",
        0xCAC: "route_source_call_flag_a51",
        0xCB0: "route_source_call_flag_a52",
        0xCB4: "route_source_call_flag_a53",
        0xCB8: "route_source_call_flag_a54",
        0xCBC: "route_source_call_flag_a55",
        0xCC0: "route_source_call_flag_a56",
        0xCC4: "route_source_call_word_a58",
        0xCC8: "route_source_call_word_a60_low",
        0xCCC: "route_source_call_ret",
    },
    0x0DB3: {
        0xCD0: "route_source_ctor_dest",
        0xCD4: "route_source_ctor_blob_arg",
        0xCD8: "route_source_ctor_sidecar_arg",
        0xCDC: "route_source_ctor_flag_a51",
        0xCE0: "route_source_ctor_flag_a52",
        0xCE4: "route_source_ctor_flag_a53",
        0xCE8: "route_source_ctor_flag_a54",
        0xCEC: "route_source_ctor_flag_a55",
        0xCF0: "route_source_ctor_stack_byte_a56",
        0xCF4: "route_source_ctor_stack_word_a58",
        0xCF8: "route_source_ctor_stack_byte_a5c",
        0xCFC: "route_source_ctor_stack_word_a60_low",
        0xD00: "route_source_ctor_stack_byte_a68",
        0xD04: "route_source_ctor_stack_route_block_arg",
        0xD08: "route_source_ctor_stack_flag_1581",
    },
    0x0DB4: {
        0xD10: "route_dispatch_init_slot_id",
        0xD14: "route_dispatch_init_source_ptr",
        0xD18: "route_dispatch_init_caller_lr",
        0xD80: "route_dispatch_init_count_id00",
        0xD84: "route_dispatch_init_count_id01",
        0xD88: "route_dispatch_init_count_id02",
        0xD8C: "route_dispatch_init_count_id03",
        0xD90: "route_dispatch_init_count_id04",
        0xD94: "route_dispatch_init_count_id05",
        0xD98: "route_dispatch_init_count_id06",
        0xD9C: "route_dispatch_init_count_id07",
        0xDA0: "route_dispatch_init_count_id08",
        0xDA4: "route_dispatch_init_count_id09",
        0xDA8: "route_dispatch_init_count_id0a",
        0xDAC: "route_dispatch_init_count_id0b",
        0xDB0: "route_dispatch_init_count_id0c",
        0xDB4: "route_dispatch_init_count_id0d",
        0xDB8: "route_dispatch_init_count_id0e",
        0xDBC: "route_dispatch_init_count_id0f",
        0xDC0: "route_dispatch_init_count_id10",
        0xDC4: "route_dispatch_init_count_id11",
    },
    0x0DB5: {
        0xD1C: "route_dispatch_pre_slot_id",
        0xD20: "route_dispatch_pre_slot_data_ptr",
        0xD24: "route_dispatch_pre_slot_vector_ptr",
        0xD28: "route_dispatch_pre_slot_state",
        0xD2C: "route_dispatch_pre_opd_ptr",
        0xD30: "route_dispatch_pre_target",
    },
    0x0DB6: {
        0xD34: "route_dispatch_post_slot_id",
        0xD38: "route_dispatch_post_ret",
        0xD3C: "route_dispatch_post_count",
    },
    0x0DB7: {
        0xD40: "route_dispatch_availability_slot_id",
        0xD44: "route_dispatch_availability_registry_ptr",
    },
    0x0DB8: {
        0xD48: "route_id0b_scheduler_arg",
        0xD4C: "route_id0b_scheduler_lr",
        0xD50: "route_id0b_scheduler_threshold",
        0xD60: "route_id0b_scheduler_count",
    },
    0x0DB9: {
        0xD54: "route_id0b_materialize_arg",
        0xD58: "route_id0b_materialize_lr",
        0xD5C: "route_id0b_materialize_ret",
        0xD64: "route_id0b_materialize_count",
    },
    0x0DBA: {
        0xD6C: "route_id0b_handler_lr",
        0xD70: "route_id0b_handler_builder_ret",
        0xD74: "route_id0b_handler_count",
    },
    0x0DBB: {
        0xD78: "route_id0b_direct_pre_r31",
        0xD7C: "route_id0b_direct_pre_flag",
        0xD80: "route_id0b_direct_pre_lr",
        0xD84: "route_id0b_direct_pre_count",
        0xD88: "route_id0b_direct_cb628_ret",
    },
    0x0DBC: {
        0xD90: "route_id0b_direct_done_r31",
        0xD94: "route_id0b_direct_done_flag",
        0xD98: "route_id0b_direct_done_lr",
        0xD9C: "route_id0b_direct_done_ret",
        0xDA0: "route_id0b_direct_done_count",
    },
    0x0DBD: {
        0xDA8: "route_progress_cb_object_arg",
        0xDAC: "route_progress_cb_value_arg",
        0xDB0: "route_progress_cb_lr",
        0xDB4: "route_progress_cb_count",
        0xDB8: "route_progress_state_ptr",
        0xDBC: "route_progress_state_active",
        0xDC0: "route_progress_state_value_before",
    },
    0x0DBE: {
        0xDC8: "route_progress_tick_arg_ptr",
        0xDCC: "route_progress_tick_lr",
        0xDD0: "route_progress_tick_count",
        0xDD4: "route_progress_tick_arg_flags",
        0xDD8: "route_progress_tick_arg_word_08",
        0xDDC: "route_progress_tick_arg_word_0c",
        0xDE0: "route_progress_tick_state_ptr",
        0xDE4: "route_progress_tick_state_active",
        0xDE8: "route_progress_tick_state_value_before",
        0xDEC: "route_progress_tick_threshold",
        0xDF0: "route_progress_tick_state_value_after",
    },
    0x0DC0: {
        0xD10: "push_dispatch_entry_count",
        0xD14: "push_dispatch_id",
        0xD18: "push_dispatch_header_ptr",
        0xD1C: "push_dispatch_payload_desc_ptr",
        0xD20: "push_dispatch_payload_len",
        0xD24: "push_dispatch_payload_ptr",
        0xD28: "push_dispatch_payload_word_00",
        0xD2C: "push_dispatch_payload_word_04",
        0xD30: "push_dispatch_payload_word_08",
        0xD34: "push_dispatch_payload_word_0c",
        0xD38: "push_dispatch_id11_count",
        0xD3C: "push_dispatch_id11_payload_len",
        0xD40: "push_dispatch_id11_payload_ptr",
        0xD44: "push_dispatch_id11_word_00",
        0xD48: "push_dispatch_id11_word_04",
        0xD4C: "push_dispatch_id11_word_08",
        0xD50: "push_dispatch_id11_word_0c",
    },
    0x0DC1: {
        0xD60: "push_state_lookup_count",
        0xD64: "push_state_lookup_id",
        0xD68: "push_state_lookup_state_ptr",
        0xD6C: "push_state_lookup_header_ptr",
        0xD70: "push_state_lookup_payload_len",
        0xD74: "push_state_lookup_payload_ptr",
        0xD78: "push_state_lookup_id11_count",
        0xD7C: "push_state_lookup_id11_state_ptr",
    },
    0x0DC2: {
        0xD80: "push_parser_return_count",
        0xD84: "push_parser_return_id",
        0xD88: "push_parser_return_value",
        0xD8C: "push_parser_object_ptr",
        0xD90: "push_parser_state_ptr",
        0xD94: "push_parser_parsed_ptr",
        0xD98: "push_parser_stack70_word",
        0xD9C: "push_parser_payload_len",
        0xDA0: "push_parser_payload_ptr",
        0xDA4: "push_parser_parsed_word_00",
        0xDA8: "push_parser_parsed_word_04",
        0xDAC: "push_parser_parsed_word_08",
        0xDB0: "push_parser_parsed_word_0c",
    },
    0x0DC3: {
        0xDC0: "push_state_handler_return_count",
        0xDC4: "push_state_handler_id",
        0xDC8: "push_state_handler_return_value",
        0xDCC: "push_state_handler_state_ptr",
        0xDD0: "push_state_handler_parsed_ptr",
        0xDD4: "push_state_handler_stack70_word",
    },
    0x0DC4: {
        0xDE0: "push_parser_1b_entry_count",
        0xDE4: "push_parser_1b_arg_r3",
        0xDE8: "push_parser_1b_payload_ptr",
        0xDEC: "push_parser_1b_arg_r5",
        0xDF0: "push_parser_1b_arg_r6",
        0xDF4: "push_parser_1b_arg_r7",
        0xDF8: "push_parser_1b_arg_r8",
        0xDFC: "push_parser_1b_saved_lr_r0",
        0xE00: "push_parser_1b_payload_word_00",
        0xE04: "push_parser_1b_payload_word_04",
        0xE08: "push_parser_1b_payload_word_08",
        0xE0C: "push_parser_1b_payload_word_0c",
    },
    0x0DC5: {
        0xE10: "push_1b_handler_entry_count",
        0xE14: "push_1b_handler_parsed_ptr",
        0xE18: "push_1b_handler_arg_r3_before",
        0xE1C: "push_1b_handler_saved_lr",
        0xE20: "push_1b_handler_parsed_word_00",
        0xE24: "push_1b_handler_parsed_word_04",
        0xE28: "push_1b_handler_parsed_word_08",
        0xE2C: "push_1b_handler_parsed_word_0c",
        0xE30: "push_1b_handler_parsed_byte_00",
    },
    0x0DC6: {
        0xE34: "push_1b_handler_return_count",
        0xE38: "push_1b_handler_helper_return_value",
        0xE3C: "push_1b_handler_return_saved_lr",
    },
    0x0DC7: {
        0xE40: "push_1b_helper_entry_count",
        0xE44: "push_1b_helper_parsed_ptr",
        0xE48: "push_1b_helper_parsed_word_00",
        0xE4C: "push_1b_helper_parsed_word_04",
        0xE50: "push_1b_helper_parsed_word_08",
        0xE54: "push_1b_helper_parsed_word_0c",
        0xE58: "push_1b_helper_parsed_byte_00",
    },
    0x0DC8: {
        0xE60: "push_1b_helper_account_lookup_count",
        0xE64: "push_1b_helper_account_mgr_ptr",
        0xE68: "push_1b_helper_account_lookup_parsed_ptr",
    },
    0x0DC9: {
        0xE70: "push_1b_helper_profile_lookup_count",
        0xE74: "push_1b_helper_profile_target_ptr",
        0xE78: "push_1b_helper_profile_lookup_account_mgr_ptr",
        0xE7C: "push_1b_helper_profile_lookup_parsed_ptr",
    },
    0x0DCA: {
        0xE80: "push_1b_helper_account_copy_count",
        0xE84: "push_1b_helper_account_copy_account_mgr_ptr",
        0xE88: "push_1b_helper_account_copy_source_ptr",
        0xE8C: "push_1b_helper_account_copy_profile_target_ptr",
    },
    0x0DCB: {
        0xE98: "push_1b_helper_notify_count",
        0xE9C: "push_1b_helper_notify_profile_target_ptr",
        0xEA0: "push_1b_helper_notify_parsed_ptr",
        0xEA4: "push_1b_helper_notify_account_mgr_ptr",
    },
    0x0DCC: {
        0xEA8: "push_1b_notify_entry_count",
        0xEAC: "push_1b_notify_arg_profile_target_ptr",
        0xEB0: "push_1b_notify_arg_parsed_ptr",
        0xEB4: "push_1b_notify_parsed_byte_00",
        0xEB8: "push_1b_notify_parsed_byte_01",
        0xEBC: "push_1b_notify_parsed_byte_02",
        0xEC0: "push_1b_notify_parsed_byte_03",
        0xEC4: "push_1b_notify_parsed_byte_04",
        0xEC8: "push_1b_notify_parsed_word_00",
    },
    0x0DCD: {
        0xED0: "push_1b_notify_flag_store_count",
        0xED4: "push_1b_notify_flag_store_profile_target_ptr",
        0xED8: "push_1b_notify_flag_store_parsed_ptr",
        0xEDC: "push_1b_notify_flag_before",
        0xEE0: "push_1b_notify_buffer_byte_00_before",
        0xEE4: "push_1b_notify_copy_source_ptr",
        0xEE8: "push_1b_notify_copy_len",
    },
    0x0DCE: {
        0xEF0: "push_1b_notify_copy_return_count",
        0xEF4: "push_1b_notify_copy_return_value",
        0xEF8: "push_1b_notify_copy_return_profile_target_ptr",
        0xEFC: "push_1b_notify_copy_return_parsed_ptr",
        0xF00: "push_1b_notify_flag_after",
        0xF04: "push_1b_notify_buffer_byte_00_after",
        0xF08: "push_1b_notify_buffer_byte_01_after",
        0xF0C: "push_1b_notify_buffer_byte_02_after",
        0xF10: "push_1b_notify_buffer_byte_03_after",
        0xF14: "push_1b_notify_buffer_byte_04_after",
        0xF18: "push_1b_notify_return_saved_lr",
    },
    0x0DDF: {
        0xF20: "push_1b_notify_callsite_count",
        0xF24: "push_1b_notify_callsite_arg_target_ptr",
        0xF28: "push_1b_notify_callsite_arg_parsed_ptr",
        0xF2C: "push_1b_notify_callsite_r30",
        0xF30: "push_1b_notify_callsite_r31",
    },
    0x0DDE: {
        0xF34: "push_1b_helper_account_copy_return_count",
        0xF38: "push_1b_helper_account_copy_return_value",
        0xF3C: "push_1b_helper_account_copy_return_account_mgr_ptr",
        0xF40: "push_1b_helper_account_copy_return_r30",
        0xF44: "push_1b_helper_account_copy_return_r31",
        0xF48: "push_1b_helper_account_copy_dest_byte_00",
    },
    0x0DD5: {
        0xF50: "push_1b_helper_raw_entry_count",
        0xF54: "push_1b_helper_raw_arg_ptr",
        0xF58: "push_1b_helper_raw_stack_ptr",
        0xF5C: "push_1b_helper_raw_r7",
        0xF60: "push_1b_helper_raw_word_00",
        0xF64: "push_1b_helper_raw_word_04",
        0xF68: "push_1b_helper_raw_word_08",
        0xF6C: "push_1b_helper_raw_word_0c",
        0xF70: "push_1b_helper_raw_byte_00",
    },
    0x0DE0: {
        0xF80: "push_09_handler_entry_count",
        0xF84: "push_09_handler_parsed_ptr",
        0xF88: "push_09_handler_variant",
        0xF8C: "push_09_handler_key_byte_08",
        0xF90: "push_09_handler_type_byte_09",
        0xF94: "push_09_handler_type_byte_0a",
        0xF98: "push_09_handler_type_byte_0b",
        0xF9C: "push_09_handler_type_byte_0c",
        0xFA0: "push_09_handler_blob_len_byte_0d",
    },
    0x0DE1: {
        0xFA4: "push_09_account_mgr_count",
        0xFA8: "push_09_account_mgr_ptr",
        0xFAC: "push_09_account_mgr_parsed_ptr",
    },
    0x0DE2: {
        0xFB0: "push_09_lookup_return_count",
        0xFB4: "push_09_lookup_ret",
        0xFB8: "push_09_lookup_account_mgr",
        0xFBC: "push_09_lookup_parsed_ptr",
        0xFC0: "push_09_lookup_parsed_variant",
        0xFC4: "push_09_lookup_key_byte_08",
        0xFC8: "push_09_lookup_type_byte_0c",
    },
    0x0DE3: {
        0xFD0: "push_09_lookup_entry_count",
        0xFD4: "push_09_lookup_account_mgr_arg",
        0xFD8: "push_09_lookup_key_low",
        0xFDC: "push_09_lookup_bool_arg",
    },
    0x0DE4: {
        0xFE0: "push_09_lookup_slot_count",
        0xFE4: "push_09_lookup_slot_index",
        0xFE8: "push_09_lookup_slot_account_base",
        0xFEC: "push_09_lookup_slot_table_ptr",
        0xFF0: "push_09_lookup_slot_account_handle",
        0xFF4: "push_09_lookup_slot_profile_handle",
        0xFF8: "push_09_lookup_account_mgr_getter_ret",
    },
    0x0DE5: {
        0x1000: "push_09_lookup_final_count",
        0x1004: "push_09_lookup_final_ret",
        0x1008: "push_09_lookup_final_slot_index",
        0x100C: "push_09_lookup_final_slot_base",
        0x1010: "push_09_lookup_final_table_ptr",
    },
    0x0DE6: {
        0x1014: "push_09_apply_return_count",
        0x1018: "push_09_apply_ret",
        0x101C: "push_09_apply_account_mgr",
        0x1020: "push_09_apply_parsed_ptr",
    },
}

SUMMARY_LABEL_TAGS = (
    0x0DC0,
    0x0DC1,
    0x0DC2,
    0x0DC3,
    0x0DC4,
    0x0DC5,
    0x0DC6,
    0x0DC7,
    0x0DC8,
    0x0DC9,
    0x0DCA,
    0x0DCB,
    0x0DCC,
    0x0DCD,
    0x0DCE,
    0x0DDE,
    0x0DDF,
    0x0DD5,
    0x0DE0,
    0x0DE1,
    0x0DE2,
    0x0DE3,
    0x0DE4,
    0x0DE5,
    0x0DE6,
)


def labels_for_tag(tag: int) -> dict[int, str]:
    labels = dict(LABELS)
    labels.update(TAG_LABEL_OVERRIDES.get(tag, {}))
    return labels


def add_labels(
    values: dict[str, Any],
    words: list[int],
    labels: dict[int, str],
) -> None:
    for offset, label in labels.items():
        index = offset // 4
        if index < len(words):
            values[label] = words[index]


def read_words(client: PineClient, base: int, words: int) -> list[int]:
    return [client.read("read32", base + index * 4) for index in range(words)]


def decode(words: list[int], base: int) -> dict[str, Any]:
    tag = words[0] if words else 0
    values: dict[str, Any] = {}
    add_labels(values, words, labels_for_tag(tag))
    for summary_tag in SUMMARY_LABEL_TAGS:
        add_labels(values, words, TAG_LABEL_OVERRIDES.get(summary_tag, {}))

    tag = values.get("last_tag", 0)
    return {
        "base": f"{base:#x}",
        "last_tag": f"{tag:#06x}",
        "last_tag_name": TAG_NAMES.get(tag, "unknown"),
        "tag_value": tag,
        "values": values,
    }


def print_human(
    decoded: dict[str, Any],
    include_zero: bool,
    filters: list[str] | None = None,
    route_summary: bool = False,
    push_summary: bool = False,
) -> None:
    print(f"base: {decoded['base']}")
    print(f"last_tag: {decoded['last_tag']} ({decoded['last_tag_name']})")
    filters = [item.lower() for item in filters or []]
    values = decoded["values"]
    for offset, label in sorted(labels_for_tag(decoded.get("tag_value", 0)).items()):
        value = values.get(label, 0)
        if value == 0 and not include_zero and label != "last_tag":
            continue
        if filters and label != "last_tag" and not any(item in label.lower() for item in filters):
            continue
        print(f"{offset:04x} {label:36s} 0x{value:08x} ({value})")
    if route_summary:
        print()
        print_route_summary(decoded)
    if push_summary:
        print()
        print_push_summary(decoded)


def marker_value(values: dict[str, Any], label: str) -> int | None:
    value = values.get(label)
    if isinstance(value, int):
        return value
    return None


def marker_value_text(values: dict[str, Any], label: str) -> str:
    value = marker_value(values, label)
    if value is None:
        return "n/a"
    return f"0x{value:08x} ({value})"


def any_nonzero_with_prefix(values: dict[str, Any], prefix: str) -> bool:
    return any(
        isinstance(value, int) and value != 0
        for label, value in values.items()
        if label.startswith(prefix)
    )


def print_route_summary(decoded: dict[str, Any]) -> None:
    values = decoded["values"]
    route_gate_hit = any(
        marker_value(values, label) not in (None, 0)
        for label in (
            "route_gate_state_ptr",
            "route_gate_global_ptr",
            "route_activate_state_ptr",
        )
    )
    route_source_hit = any_nonzero_with_prefix(values, "route_source_")
    scheduler_count = marker_value(values, "route_id0b_scheduler_count")
    scheduler_threshold = marker_value(values, "route_id0b_scheduler_threshold")
    materialize_count = marker_value(values, "route_id0b_materialize_count")
    handler_count = marker_value(values, "route_id0b_handler_count")
    dispatch_id0a = marker_value(values, "route_dispatch_init_count_id0a")
    dispatch_id0b = marker_value(values, "route_dispatch_init_count_id0b")

    print("route summary:")
    print(
        "  route_state_gate: "
        + ("hit" if route_gate_hit else "unhit")
        + f" state={marker_value_text(values, 'route_gate_state_ptr')}"
        + f" global={marker_value_text(values, 'route_gate_global_ptr')}"
        + f" activate={marker_value_text(values, 'route_activate_value')}"
    )
    print("  route_source_path: " + ("hit" if route_source_hit else "unhit"))
    print(
        "  route_dispatch_init: "
        + f"id0a={marker_value_text(values, 'route_dispatch_init_count_id0a')}"
        + f" id0b={marker_value_text(values, 'route_dispatch_init_count_id0b')}"
    )
    print(
        "  id0b_scheduler: "
        + f"count={marker_value_text(values, 'route_id0b_scheduler_count')}"
        + f" threshold={marker_value_text(values, 'route_id0b_scheduler_threshold')}"
    )
    print(
        "  id0b_materializer: "
        + f"count={marker_value_text(values, 'route_id0b_materialize_count')}"
        + f" handler_count={marker_value_text(values, 'route_id0b_handler_count')}"
    )

    if materialize_count and materialize_count > 0:
        conclusion = "id0b materializer ran; inspect handler result/next marker"
    elif handler_count and handler_count > 0:
        conclusion = "id0b handler ran; inspect builder return/next marker"
    elif scheduler_count and scheduler_count > 0 and scheduler_threshold == 0xFFFFFFFF:
        conclusion = "blocked: id0b scheduler threshold remains default 0xffffffff"
    elif not route_source_hit:
        conclusion = "blocked: route-source path has not been selected"
    elif dispatch_id0b == 0:
        conclusion = "blocked: route dispatch has not initialized id0b"
    elif dispatch_id0a == 0:
        conclusion = "blocked: route dispatch has not initialized id0a"
    else:
        conclusion = "inconclusive: route markers do not identify the next blocker"
    print(f"  conclusion: {conclusion}")


def marker_words_text(values: dict[str, Any], prefix: str, count: int = 4) -> str:
    words: list[str] = []
    for index in range(count):
        value = marker_value(values, f"{prefix}_word_{index * 4:02x}")
        if value is None:
            words.append("n/a")
        else:
            words.append(f"0x{value:08x}")
    return " ".join(words)


def print_push_summary(decoded: dict[str, Any]) -> None:
    values = decoded["values"]
    dispatch_count = marker_value(values, "push_dispatch_entry_count")
    state_lookup_count = marker_value(values, "push_state_lookup_count")
    parser_count = marker_value(values, "push_parser_return_count")
    handler_count = marker_value(values, "push_state_handler_return_count")
    parser_1b_entry_count = marker_value(values, "push_parser_1b_entry_count")
    handler_1b_entry_count = marker_value(values, "push_1b_handler_entry_count")
    handler_1b_return_count = marker_value(values, "push_1b_handler_return_count")
    helper_1b_entry_count = marker_value(values, "push_1b_helper_entry_count")
    helper_1b_account_copy_count = marker_value(values, "push_1b_helper_account_copy_count")
    helper_1b_notify_count = marker_value(values, "push_1b_helper_notify_count")
    notify_1b_entry_count = marker_value(values, "push_1b_notify_entry_count")
    notify_1b_copy_return_count = marker_value(values, "push_1b_notify_copy_return_count")
    handler_09_entry_count = marker_value(values, "push_09_handler_entry_count")
    lookup_09_return_count = marker_value(values, "push_09_lookup_return_count")
    lookup_09_final_count = marker_value(values, "push_09_lookup_final_count")
    apply_09_return_count = marker_value(values, "push_09_apply_return_count")
    id11_dispatch_count = marker_value(values, "push_dispatch_id11_count")
    id11_state_ptr = marker_value(values, "push_state_lookup_id11_state_ptr")
    state_ptr = marker_value(values, "push_state_lookup_state_ptr")
    parser_ret = marker_value(values, "push_parser_return_value")
    handler_ret = marker_value(values, "push_state_handler_return_value")
    lookup_09_ret = marker_value(values, "push_09_lookup_ret")
    lookup_09_final_ret = marker_value(values, "push_09_lookup_final_ret")
    apply_09_ret = marker_value(values, "push_09_apply_ret")

    print("push summary:")
    print(
        "  dispatch: "
        + f"count={marker_value_text(values, 'push_dispatch_entry_count')}"
        + f" last_id={marker_value_text(values, 'push_dispatch_id')}"
        + f" payload_len={marker_value_text(values, 'push_dispatch_payload_len')}"
        + f" words={marker_words_text(values, 'push_dispatch_payload')}"
    )
    print(
        "  id0x11: "
        + f"dispatch_count={marker_value_text(values, 'push_dispatch_id11_count')}"
        + f" payload_len={marker_value_text(values, 'push_dispatch_id11_payload_len')}"
        + f" state_ptr={marker_value_text(values, 'push_state_lookup_id11_state_ptr')}"
        + f" words={marker_words_text(values, 'push_dispatch_id11')}"
    )
    print(
        "  state_lookup: "
        + f"count={marker_value_text(values, 'push_state_lookup_count')}"
        + f" last_id={marker_value_text(values, 'push_state_lookup_id')}"
        + f" state_ptr={marker_value_text(values, 'push_state_lookup_state_ptr')}"
    )
    print(
        "  parser: "
        + f"count={marker_value_text(values, 'push_parser_return_count')}"
        + f" last_id={marker_value_text(values, 'push_parser_return_id')}"
        + f" ret={marker_value_text(values, 'push_parser_return_value')}"
        + f" stack70={marker_value_text(values, 'push_parser_stack70_word')}"
        + f" payload_len={marker_value_text(values, 'push_parser_payload_len')}"
        + f" parsed_ptr={marker_value_text(values, 'push_parser_parsed_ptr')}"
    )
    print(
        "  direct_1b_parser: "
        + f"entry_count={marker_value_text(values, 'push_parser_1b_entry_count')}"
        + f" payload_ptr={marker_value_text(values, 'push_parser_1b_payload_ptr')}"
        + f" arg_r5={marker_value_text(values, 'push_parser_1b_arg_r5')}"
        + f" arg_r6={marker_value_text(values, 'push_parser_1b_arg_r6')}"
        + f" words={marker_words_text(values, 'push_parser_1b_payload')}"
    )
    print(
        "  direct_1b_handler: "
        + f"entry_count={marker_value_text(values, 'push_1b_handler_entry_count')}"
        + f" return_count={marker_value_text(values, 'push_1b_handler_return_count')}"
        + f" parsed_ptr={marker_value_text(values, 'push_1b_handler_parsed_ptr')}"
        + f" first_byte={marker_value_text(values, 'push_1b_handler_parsed_byte_00')}"
        + f" helper_ret={marker_value_text(values, 'push_1b_handler_helper_return_value')}"
        + f" words={marker_words_text(values, 'push_1b_handler_parsed')}"
    )
    print(
        "  direct_1b_helper: "
        + f"entry_count={marker_value_text(values, 'push_1b_helper_entry_count')}"
        + f" raw_entry_count={marker_value_text(values, 'push_1b_helper_raw_entry_count')}"
        + f" raw_arg={marker_value_text(values, 'push_1b_helper_raw_arg_ptr')}"
        + f" raw_r1={marker_value_text(values, 'push_1b_helper_raw_stack_ptr')}"
        + f" raw_r7={marker_value_text(values, 'push_1b_helper_raw_r7')}"
        + f" raw_byte={marker_value_text(values, 'push_1b_helper_raw_byte_00')}"
        + f" raw_words={marker_words_text(values, 'push_1b_helper_raw')}"
        + f" parsed_ptr={marker_value_text(values, 'push_1b_helper_parsed_ptr')}"
        + f" account_mgr={marker_value_text(values, 'push_1b_helper_account_mgr_ptr')}"
        + f" account_lookup_r31={marker_value_text(values, 'push_1b_helper_account_lookup_parsed_ptr')}"
        + f" profile_target={marker_value_text(values, 'push_1b_helper_profile_target_ptr')}"
        + f" profile_lookup_r31={marker_value_text(values, 'push_1b_helper_profile_lookup_parsed_ptr')}"
        + f" copy_source={marker_value_text(values, 'push_1b_helper_account_copy_source_ptr')}"
        + f" copy_profile_target={marker_value_text(values, 'push_1b_helper_account_copy_profile_target_ptr')}"
        + f" copy_account_mgr={marker_value_text(values, 'push_1b_helper_account_copy_account_mgr_ptr')}"
        + f" notify_target={marker_value_text(values, 'push_1b_helper_notify_profile_target_ptr')}"
        + f" copy_count={marker_value_text(values, 'push_1b_helper_account_copy_count')}"
        + f" copy_return_count={marker_value_text(values, 'push_1b_helper_account_copy_return_count')}"
        + f" copy_ret={marker_value_text(values, 'push_1b_helper_account_copy_return_value')}"
        + f" copy_r30={marker_value_text(values, 'push_1b_helper_account_copy_return_r30')}"
        + f" copy_r31={marker_value_text(values, 'push_1b_helper_account_copy_return_r31')}"
        + f" copy_dest_byte={marker_value_text(values, 'push_1b_helper_account_copy_dest_byte_00')}"
        + f" notify_count={marker_value_text(values, 'push_1b_helper_notify_count')}"
        + f" parsed_byte={marker_value_text(values, 'push_1b_helper_parsed_byte_00')}"
        + f" words={marker_words_text(values, 'push_1b_helper_parsed')}"
    )
    print(
        "  direct_1b_notify: "
        + f"callsite_count={marker_value_text(values, 'push_1b_notify_callsite_count')}"
        + f" entry_count={marker_value_text(values, 'push_1b_notify_entry_count')}"
        + f" flag_store_count={marker_value_text(values, 'push_1b_notify_flag_store_count')}"
        + f" copy_return_count={marker_value_text(values, 'push_1b_notify_copy_return_count')}"
        + f" callsite_target={marker_value_text(values, 'push_1b_notify_callsite_arg_target_ptr')}"
        + f" callsite_parsed={marker_value_text(values, 'push_1b_notify_callsite_arg_parsed_ptr')}"
        + f" target={marker_value_text(values, 'push_1b_notify_arg_profile_target_ptr')}"
        + f" parsed={marker_value_text(values, 'push_1b_notify_arg_parsed_ptr')}"
        + f" len={marker_value_text(values, 'push_1b_notify_copy_len')}"
        + f" flag_before={marker_value_text(values, 'push_1b_notify_flag_before')}"
        + f" flag_after={marker_value_text(values, 'push_1b_notify_flag_after')}"
        + f" copied_bytes={marker_value_text(values, 'push_1b_notify_buffer_byte_00_after')}"
        + f" {marker_value_text(values, 'push_1b_notify_buffer_byte_01_after')}"
        + f" {marker_value_text(values, 'push_1b_notify_buffer_byte_02_after')}"
        + f" {marker_value_text(values, 'push_1b_notify_buffer_byte_03_after')}"
        + f" {marker_value_text(values, 'push_1b_notify_buffer_byte_04_after')}"
    )
    print(
        "  direct_09_handler: "
        + f"entry_count={marker_value_text(values, 'push_09_handler_entry_count')}"
        + f" variant={marker_value_text(values, 'push_09_handler_variant')}"
        + f" key_byte_08={marker_value_text(values, 'push_09_handler_key_byte_08')}"
        + f" type_bytes={marker_value_text(values, 'push_09_handler_type_byte_09')}"
        + f" {marker_value_text(values, 'push_09_handler_type_byte_0a')}"
        + f" {marker_value_text(values, 'push_09_handler_type_byte_0b')}"
        + f" {marker_value_text(values, 'push_09_handler_type_byte_0c')}"
        + f" blob_len_byte_0d={marker_value_text(values, 'push_09_handler_blob_len_byte_0d')}"
        + f" account_mgr={marker_value_text(values, 'push_09_account_mgr_ptr')}"
        + f" lookup_entry_count={marker_value_text(values, 'push_09_lookup_entry_count')}"
        + f" lookup_bool={marker_value_text(values, 'push_09_lookup_bool_arg')}"
        + f" lookup_ret={marker_value_text(values, 'push_09_lookup_ret')}"
        + f" lookup_final_ret={marker_value_text(values, 'push_09_lookup_final_ret')}"
        + f" slot_index={marker_value_text(values, 'push_09_lookup_slot_index')}"
        + f" account_handle={marker_value_text(values, 'push_09_lookup_slot_account_handle')}"
        + f" profile_handle={marker_value_text(values, 'push_09_lookup_slot_profile_handle')}"
        + f" apply_ret={marker_value_text(values, 'push_09_apply_ret')}"
    )
    print(
        "  handler: "
        + f"count={marker_value_text(values, 'push_state_handler_return_count')}"
        + f" last_id={marker_value_text(values, 'push_state_handler_id')}"
        + f" ret={marker_value_text(values, 'push_state_handler_return_value')}"
        + f" stack70={marker_value_text(values, 'push_state_handler_stack70_word')}"
    )

    if handler_1b_entry_count and not handler_1b_return_count:
        conclusion = "blocked: direct 0x1b state handler entered but helper did not return"
    elif helper_1b_entry_count and not helper_1b_account_copy_count:
        conclusion = "blocked: direct 0x1b helper entered but did not reach account copy"
    elif helper_1b_account_copy_count and not helper_1b_notify_count:
        conclusion = "blocked: direct 0x1b helper copied account buffer but did not notify profile target"
    elif notify_1b_copy_return_count:
        conclusion = "direct 0x1b notification copied profile bytes; inspect downstream profile/bootflow consumer"
    elif notify_1b_entry_count:
        conclusion = "blocked: direct 0x1b notification entered but copy did not return"
    elif helper_1b_notify_count:
        conclusion = "direct 0x1b helper reached notification path; inspect profile notification internals"
    elif handler_1b_return_count:
        conclusion = "direct 0x1b parser and state handler returned; inspect downstream state"
    elif parser_1b_entry_count:
        conclusion = "blocked: direct 0x1b parser entered, but state handler body was not reached"
    elif not dispatch_count:
        conclusion = "no BAP pushes reached the push handler"
    elif id11_dispatch_count and id11_state_ptr == 0:
        conclusion = "blocked: id0x11 app-wrapper push has no state object before parser"
    elif state_lookup_count and state_ptr == 0:
        conclusion = "blocked: last push has no state object before parser"
    elif handler_count and handler_ret == 0:
        conclusion = "blocked: state handler returned zero"
    elif handler_count:
        conclusion = "push dispatch, parser, and state handler all returned nonzero"
    elif parser_count and parser_ret == 0:
        conclusion = "blocked: push parser returned zero; inspect payload shape or parser marker hook"
    elif parser_count:
        conclusion = "blocked: parser returned but state handler did not return"
    else:
        conclusion = "blocked: push dispatch/state lookup ran but parser did not return"
    print(f"  conclusion: {conclusion}")


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", type=parse_int, default=DEFAULT_BASE)
    parser.add_argument("--words", type=int, default=DEFAULT_WORDS)
    parser.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    parser.add_argument("--json", action="store_true", help="print JSON instead of labeled text")
    parser.add_argument("--all", action="store_true", help="include zero-valued marker slots in text output")
    parser.add_argument(
        "--filter",
        action="append",
        default=[],
        metavar="TEXT",
        help="only print marker labels containing TEXT; can be repeated",
    )
    parser.add_argument(
        "--route-summary",
        action="store_true",
        help="append a concise derived route/id0b blocker summary to text output",
    )
    parser.add_argument(
        "--push-summary",
        action="store_true",
        help="append a concise derived BAP push dispatch/parser/handler summary to text output",
    )
    parser.add_argument("--watch", type=float, default=0, help="poll interval in seconds")
    parser.add_argument("--count", type=int, default=0, help="number of watch iterations; 0 means forever")
    return parser


def main(argv: list[str]) -> int:
    args = build_parser().parse_args(argv)
    client = PineClient(args.port)
    seen = 0
    while True:
        decoded = decode(read_words(client, args.base, args.words), args.base)
        if args.json:
            print(json.dumps(decoded, indent=2, sort_keys=True))
        else:
            print_human(decoded, args.all, args.filter, args.route_summary, args.push_summary)
        seen += 1
        if not args.watch or (args.count and seen >= args.count):
            return 0
        print()
        time.sleep(args.watch)


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
