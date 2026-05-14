#!/usr/bin/env python3
"""Read Destiny SignOn manager globals through RPCS3 PINE."""

from __future__ import annotations

from pathlib import Path
import sys


sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
from rpcs3ctl import PineClient  # noqa: E402


MARKER_BASE = 0x01A72F60


WORDS32 = {
    MARKER_BASE: "marker_last_tag",
    MARKER_BASE + 0xA00: "marker_bdauth_state2_result_count",
    MARKER_BASE + 0xA04: "marker_bdauth_state2_manager",
    MARKER_BASE + 0xA08: "marker_bdauth_state2_result",
    MARKER_BASE + 0xA0C: "marker_bdauth_state2_state",
    MARKER_BASE + 0xA20: "marker_bdauth_state3_result_count",
    MARKER_BASE + 0xA24: "marker_bdauth_state3_manager",
    MARKER_BASE + 0xA28: "marker_bdauth_state3_result",
    MARKER_BASE + 0xA2C: "marker_bdauth_state3_state",
    MARKER_BASE + 0xA30: "marker_stage11_auth_done_count",
    MARKER_BASE + 0xA34: "marker_stage11_auth_done_object",
    MARKER_BASE + 0xA38: "marker_stage11_auth_done_return",
    MARKER_BASE + 0xA3C: "marker_stage11_auth_done_state_38",
    MARKER_BASE + 0xA40: "marker_stage11_auth_done_byte_48",
    MARKER_BASE + 0xA60: "marker_stage11_auth_gate_count",
    MARKER_BASE + 0xA64: "marker_stage11_auth_gate_object",
    MARKER_BASE + 0xA68: "marker_stage11_auth_gate_return",
    MARKER_BASE + 0xA6C: "marker_stage11_auth_gate_state_38",
    MARKER_BASE + 0xA70: "marker_stage11_auth_gate_byte_48",
    MARKER_BASE + 0xA80: "marker_bdauth_tick_count",
    MARKER_BASE + 0xA84: "marker_bdauth_tick_manager",
    MARKER_BASE + 0xA88: "marker_bdauth_tick_pump_result",
    MARKER_BASE + 0xA8C: "marker_bdauth_tick_state",
    MARKER_BASE + 0xA90: "marker_bdauth_tick_word_49c",
    MARKER_BASE + 0xA94: "marker_bdauth_tick_word_4a0",
    MARKER_BASE + 0xA98: "marker_bdauth_tick_word_4a4",
    MARKER_BASE + 0xAA0: "marker_bdauth_state0_count",
    MARKER_BASE + 0xAA4: "marker_bdauth_state0_manager",
    MARKER_BASE + 0xAA8: "marker_bdauth_state0_state",
    MARKER_BASE + 0xAAC: "marker_bdauth_state0_r30",
    MARKER_BASE + 0xAB0: "marker_bdauth_state0_r28",
    MARKER_BASE + 0xAB4: "marker_bdauth_state0_word_49c",
    MARKER_BASE + 0xAB8: "marker_bdauth_state0_word_4a0",
    MARKER_BASE + 0xABC: "marker_bdauth_state0_word_4a4",
    MARKER_BASE + 0xAC0: "marker_bdauth_construct_count",
    MARKER_BASE + 0xAC4: "marker_bdauth_construct_manager",
    MARKER_BASE + 0xAC8: "marker_bdauth_construct_object",
    MARKER_BASE + 0xACC: "marker_bdauth_construct_return",
    MARKER_BASE + 0xAD0: "marker_bdauth_construct_state",
    MARKER_BASE + 0xAE0: "marker_stage11_helper_count",
    MARKER_BASE + 0xAE4: "marker_stage11_helper_object",
    MARKER_BASE + 0xAE8: "marker_stage11_helper_word_34",
    MARKER_BASE + 0xAEC: "marker_stage11_helper_return",
    MARKER_BASE + 0xAF0: "marker_stage11_helper_state_38",
    MARKER_BASE + 0xAF4: "marker_stage11_helper_word_3c",
    MARKER_BASE + 0xAF8: "marker_stage11_helper_byte_48",
    MARKER_BASE + 0xB00: "marker_detail_parse_count",
    MARKER_BASE + 0xB04: "marker_detail_parse_present_2e8",
    MARKER_BASE + 0xB08: "marker_detail_parse_word_2ec",
    MARKER_BASE + 0xB0C: "marker_detail_parse_word_2f0",
    MARKER_BASE + 0xB10: "marker_detail_parse_word_2f4",
    MARKER_BASE + 0xB14: "marker_detail_parse_word_2f8",
    MARKER_BASE + 0xB18: "marker_detail_parse_word_3f8",
    MARKER_BASE + 0xB1C: "marker_detail_parse_byte_3f8",
    MARKER_BASE + 0xB20: "marker_detail_parse_byte_3f9",
    MARKER_BASE + 0xB24: "marker_detail_parse_byte_3fa",
    MARKER_BASE + 0xB28: "marker_detail_parse_byte_3fb",
    MARKER_BASE + 0xB2C: "marker_detail_parse_present_400",
    MARKER_BASE + 0xB30: "marker_detail_parse_word_404",
    MARKER_BASE + 0xB40: "marker_public_flag_gate_count",
    MARKER_BASE + 0xB44: "marker_public_flag_gate_out_ptr",
    MARKER_BASE + 0xB48: "marker_public_flag_gate_active_state",
    MARKER_BASE + 0xB4C: "marker_public_flag_gate_target_state",
    MARKER_BASE + 0xB50: "marker_public_flag_gate_public_state",
    MARKER_BASE + 0xB54: "marker_public_flag_gate_deadline_or_status",
    MARKER_BASE + 0xB58: "marker_public_flag_gate_public_flags",
    MARKER_BASE + 0xB5C: "marker_public_flag_gate_return_flags",
    MARKER_BASE + 0xB60: "marker_public_flag_gate_reason",
    MARKER_BASE + 0xC00: "marker_stage6_detail_count",
    MARKER_BASE + 0xC04: "marker_stage6_detail_service_arg",
    MARKER_BASE + 0xC08: "marker_stage6_detail_callback_arg",
    MARKER_BASE + 0xC0C: "marker_stage6_detail_word_90",
    MARKER_BASE + 0xC10: "marker_stage6_detail_word_94",
    MARKER_BASE + 0xC14: "marker_stage6_detail_byte_98",
    MARKER_BASE + 0xC18: "marker_stage6_detail_byte_99",
    MARKER_BASE + 0xC1C: "marker_stage6_detail_byte_9a",
    MARKER_BASE + 0xC20: "marker_stage6_detail_byte_9b",
    MARKER_BASE + 0xC24: "marker_stage6_detail_word_9c",
    MARKER_BASE + 0xC28: "marker_stage6_detail_word_a0",
    MARKER_BASE + 0xC2C: "marker_stage6_detail_public_state",
    MARKER_BASE + 0xC30: "marker_stage6_detail_mgr_status",
    MARKER_BASE + 0xC40: "marker_stage6_ready_count",
    MARKER_BASE + 0xC44: "marker_stage6_ready_callback_arg",
    MARKER_BASE + 0xC48: "marker_stage6_ready_value",
    MARKER_BASE + 0xC4C: "marker_stage6_ready_flag_after",
    MARKER_BASE + 0xC50: "marker_stage6_ready_word_84",
    MARKER_BASE + 0xC54: "marker_stage6_ready_word_88",
    MARKER_BASE + 0xC58: "marker_stage6_ready_word_90",
    MARKER_BASE + 0xD00: "marker_auth_listener_flag_count",
    MARKER_BASE + 0xD04: "marker_auth_listener_public_arg",
    MARKER_BASE + 0xD08: "marker_auth_listener_base",
    MARKER_BASE + 0xD0C: "marker_auth_listener_flag_value",
    MARKER_BASE + 0xD10: "marker_auth_listener_state",
    MARKER_BASE + 0xD14: "marker_auth_listener_public_seen",
    MARKER_BASE + 0xD18: "marker_auth_listener_aux_state",
    MARKER_BASE + 0xD1C: "marker_auth_listener_flag_after",
    MARKER_BASE + 0xD20: "marker_auth_listener_final_count",
    MARKER_BASE + 0xD24: "marker_auth_listener_final_public_arg",
    MARKER_BASE + 0xD28: "marker_auth_listener_final_state",
    MARKER_BASE + 0xD2C: "marker_auth_listener_final_flag",
    MARKER_BASE + 0xD30: "marker_auth_listener_public_before",
    MARKER_BASE + 0xD34: "marker_auth_listener_public_after",
    MARKER_BASE + 0xD38: "marker_auth_listener_aux_after",
    MARKER_BASE + 0xD3C: "marker_auth_listener_raw_flags",
    MARKER_BASE + 0xD40: "marker_auth_tick_count",
    MARKER_BASE + 0xD44: "marker_auth_tick_ready_return",
    MARKER_BASE + 0xD48: "marker_auth_tick_state",
    MARKER_BASE + 0xD4C: "marker_auth_tick_flag",
    MARKER_BASE + 0xD50: "marker_auth_tick_public_seen",
    MARKER_BASE + 0xD54: "marker_auth_tick_aux_state",
    MARKER_BASE + 0xD5C: "marker_auth_listener_masked_bit",
    MARKER_BASE + 0xD60: "marker_auth_kickoff_count",
    MARKER_BASE + 0xD64: "marker_auth_kickoff_state_before",
    MARKER_BASE + 0xD68: "marker_auth_kickoff_flag_before",
    MARKER_BASE + 0xD6C: "marker_auth_kickoff_public_before",
    MARKER_BASE + 0xD70: "marker_auth_kickoff_state_after",
    MARKER_BASE + 0xD74: "marker_auth_kickoff_flag_after",
    MARKER_BASE + 0xD78: "marker_auth_kickoff_public_after",
    MARKER_BASE + 0xD7C: "marker_auth_kickoff_return",
    MARKER_BASE + 0xD80: "marker_auth_request_result_count",
    MARKER_BASE + 0xD84: "marker_auth_request_state_to_store",
    MARKER_BASE + 0xD88: "marker_auth_request_base",
    MARKER_BASE + 0xD8C: "marker_auth_request_flag",
    MARKER_BASE + 0xD90: "marker_auth_request_state_before",
    MARKER_BASE + 0xD94: "marker_auth_request_state_after",
    MARKER_BASE + 0xDA0: "marker_auth_start_count",
    MARKER_BASE + 0xDA4: "marker_auth_start_state_to_store",
    MARKER_BASE + 0xDA8: "marker_auth_start_base",
    MARKER_BASE + 0xDAC: "marker_auth_start_halfword0",
    MARKER_BASE + 0xDB0: "marker_auth_start_flag",
    MARKER_BASE + 0xDB4: "marker_auth_start_state_after",
    MARKER_BASE + 0xDB8: "marker_auth_reset_count",
    MARKER_BASE + 0xDBC: "marker_auth_reset_value",
    MARKER_BASE + 0xDC0: "marker_auth_reset_state_before",
    MARKER_BASE + 0xDC4: "marker_auth_reset_flag_before",
    MARKER_BASE + 0xDC8: "marker_auth_reset_flag_after",
    MARKER_BASE + 0xF00: "marker_entry_manager_ptr",
    MARKER_BASE + 0xF04: "marker_entry_payload_ptr",
    MARKER_BASE + 0xF08: "marker_entry_session_blob_len",
    MARKER_BASE + 0xF0C: "marker_entry_bap_ip",
    MARKER_BASE + 0xF10: "marker_entry_bap_port",
    MARKER_BASE + 0xF14: "marker_entry_bap_present_flag",
    MARKER_BASE + 0xF20: "marker_status_manager_ptr",
    MARKER_BASE + 0xF24: "marker_status_copy_success_flag",
    MARKER_BASE + 0xF28: "marker_status_code_r28",
    MARKER_BASE + 0xF2C: "marker_status_session_blob_len",
    MARKER_BASE + 0xF30: "marker_status_bap_ip",
    MARKER_BASE + 0xF34: "marker_status_bap_port",
    MARKER_BASE + 0xF38: "marker_status_previous_code",
    MARKER_BASE + 0xF40: "marker_pump_switch_count",
    MARKER_BASE + 0xF44: "marker_pump_r26",
    MARKER_BASE + 0xF48: "marker_pump_request_pending",
    MARKER_BASE + 0xF4C: "marker_pump_active_state",
    MARKER_BASE + 0xF50: "marker_pump_target_state",
    MARKER_BASE + 0xF54: "marker_pump_callback_arg",
    MARKER_BASE + 0xF58: "marker_pump_result_code",
    MARKER_BASE + 0xF5C: "marker_pump_public_state",
    MARKER_BASE + 0xF60: "marker_pump_mgr_status_code",
    MARKER_BASE + 0xF64: "marker_pump_last_nonzero_count",
    MARKER_BASE + 0xF68: "marker_pump_last_nonzero_result",
    MARKER_BASE + 0xF6C: "marker_pump_last_nonzero_public",
    MARKER_BASE + 0xF70: "marker_pump_case3_count",
    MARKER_BASE + 0xF74: "marker_pump_case3_r26",
    MARKER_BASE + 0xF78: "marker_pump_case3_result_code",
    MARKER_BASE + 0xF7C: "marker_pump_case3_public_before",
    MARKER_BASE + 0xF80: "marker_pump_case3_mgr_status",
    MARKER_BASE + 0xF84: "marker_pump_publish_count",
    MARKER_BASE + 0xF88: "marker_pump_publish_r26",
    MARKER_BASE + 0xF8C: "marker_pump_publish_lbzd44d8",
    MARKER_BASE + 0xF90: "marker_pump_publish_result_code",
    MARKER_BASE + 0xF94: "marker_pump_publish_refresh_s",
    MARKER_BASE + 0xF98: "marker_pump_publish_public_state",
    MARKER_BASE + 0xF9C: "marker_pump_publish_mgr_status",
    MARKER_BASE + 0xFA0: "marker_pump_post_switch_count",
    MARKER_BASE + 0xFA4: "marker_pump_post_switch_r26",
    MARKER_BASE + 0xFA8: "marker_pump_post_switch_result",
    MARKER_BASE + 0xFAC: "marker_pump_post_switch_public",
    MARKER_BASE + 0xFB0: "marker_pump_post_switch_mgr_status",
    MARKER_BASE + 0xFB4: "marker_pump_listener_call_count",
    MARKER_BASE + 0xFB8: "marker_pump_listener_slot_ptr",
    MARKER_BASE + 0xFBC: "marker_pump_listener_public_arg",
    MARKER_BASE + 0xFC0: "marker_pump_listener_public_prev",
    MARKER_BASE + 0xFC4: "marker_pump_listener_r3_arg",
    MARKER_BASE + 0xFC8: "marker_pump_listener_r4_arg",
    MARKER_BASE + 0xFCC: "marker_pump_listener_desc",
    MARKER_BASE + 0xFD0: "marker_pump_listener_desc_arg",
    MARKER_BASE + 0xFD4: "marker_pump_listener_return",
    MARKER_BASE + 0xFD8: "marker_pump_listener_public_after",
    MARKER_BASE + 0xFDC: "marker_pump_listener_mgr_status",
    MARKER_BASE + 0xFE0: "marker_direct_auth_gate_count",
    MARKER_BASE + 0xFE4: "marker_direct_auth_gate_arg",
    MARKER_BASE + 0xFE8: "marker_direct_auth_gate_public",
    MARKER_BASE + 0xFEC: "marker_direct_auth_gate_svc_base",
    MARKER_BASE + 0xFF0: "marker_direct_auth_gate_flag_81",
    MARKER_BASE + 0xFF4: "marker_direct_auth_gate_word_84",
    MARKER_BASE + 0xFF8: "marker_direct_auth_gate_word_90",
    MARKER_BASE + 0xE00: "marker_bootflow_entry_count",
    MARKER_BASE + 0xE04: "marker_bootflow_entry_requested",
    MARKER_BASE + 0xE08: "marker_bootflow_entry_lr",
    MARKER_BASE + 0xE10: "marker_bootflow_gate_count",
    MARKER_BASE + 0xE14: "marker_bootflow_gate_manager",
    MARKER_BASE + 0xE18: "marker_bootflow_gate_requested",
    MARKER_BASE + 0xE1C: "marker_bootflow_gate_current_stage",
    MARKER_BASE + 0xE20: "marker_bootflow_gate_current_group",
    MARKER_BASE + 0xE24: "marker_bootflow_gate_global_manager",
    MARKER_BASE + 0xE30: "marker_bootflow_map_count",
    MARKER_BASE + 0xE34: "marker_bootflow_map_manager",
    MARKER_BASE + 0xE38: "marker_bootflow_map_requested",
    MARKER_BASE + 0xE3C: "marker_bootflow_map_group",
    MARKER_BASE + 0xE40: "marker_bootflow_map_previous_group",
    MARKER_BASE + 0xE44: "marker_bootflow_map_previous_stage",
    MARKER_BASE + 0xE48: "marker_bootflow_map_request_plus_one",
    MARKER_BASE + 0xE50: "marker_bootflow_final_count",
    MARKER_BASE + 0xE54: "marker_bootflow_final_progress_code",
    MARKER_BASE + 0xE58: "marker_bootflow_final_requested",
    MARKER_BASE + 0xE5C: "marker_bootflow_final_group",
    MARKER_BASE + 0xE60: "marker_bootflow_final_manager",
    MARKER_BASE + 0xE64: "marker_bootflow_final_return",
    MARKER_BASE + 0xE68: "marker_bootflow_final_group_after",
    MARKER_BASE + 0xE6C: "marker_bootflow_final_stage_after",
    MARKER_BASE + 0xE70: "marker_bootflow_stage6_gate_count",
    MARKER_BASE + 0xE74: "marker_bootflow_stage6_gate_manager",
    MARKER_BASE + 0xE78: "marker_bootflow_stage6_gate_requested",
    MARKER_BASE + 0xE7C: "marker_bootflow_stage6_gate_current_stage",
    MARKER_BASE + 0xE80: "marker_bootflow_stage6_gate_current_group",
    MARKER_BASE + 0xE84: "marker_bootflow_stage6_entry_count",
    MARKER_BASE + 0xE88: "marker_bootflow_stage6_entry_requested",
    MARKER_BASE + 0xE8C: "marker_bootflow_stage6_entry_lr",
    MARKER_BASE + 0xE90: "marker_bootflow_stage6_map_count",
    MARKER_BASE + 0xE94: "marker_bootflow_stage6_map_manager",
    MARKER_BASE + 0xE98: "marker_bootflow_stage6_map_requested",
    MARKER_BASE + 0xE9C: "marker_bootflow_stage6_map_group",
    MARKER_BASE + 0xEA0: "marker_bootflow_stage6_map_previous_group",
    MARKER_BASE + 0xEA4: "marker_bootflow_stage6_map_previous_stage",
    MARKER_BASE + 0xEA8: "marker_bootflow_stage6_map_request_plus_one",
    MARKER_BASE + 0xEB0: "marker_bootflow_stage6_final_count",
    MARKER_BASE + 0xEB4: "marker_bootflow_stage6_final_progress_code",
    MARKER_BASE + 0xEB8: "marker_bootflow_stage6_final_requested",
    MARKER_BASE + 0xEBC: "marker_bootflow_stage6_final_group",
    MARKER_BASE + 0xEC0: "marker_bootflow_stage6_final_manager",
    MARKER_BASE + 0xEC4: "marker_bootflow_stage6_final_group_after",
    MARKER_BASE + 0xEC8: "marker_bootflow_stage6_final_stage_after",
    MARKER_BASE + 0xECC: "marker_bootflow_stage6_final_return",
    0x018A851C: "signon_mgr_success_state_ptr",
    0x018A8520: "signon_mgr_session_blob_ptr",
    0x018A8524: "signon_mgr_session_blob_len",
    0x018A8528: "signon_mgr_session_blob_capacity",
    0x018A852C: "signon_mgr_status_code",
    0x018A86DC: "signon_mgr_bap_ip",
    0x018A86E8: "signon_mgr_silo_id_lo",
    0x018A86EC: "signon_mgr_silo_id_hi",
    0x018A86F0: "signon_mgr_expiry_lo",
    0x018A86F4: "signon_mgr_expiry_hi",
    0x01A72658: "signon_request_pending",
    0x01A7265C: "signon_active_state",
    0x01A72660: "signon_target_state",
    0x01A72664: "signon_callback_arg",
    0x01A72668: "signon_result_code",
    0x01A7266C: "signon_public_callback_desc",
    0x01A72670: "signon_public_callback_arg",
    0x01A72674: "signon_transition_callback_desc",
    0x01A72678: "signon_transition_callback_arg",
    0x01A727E8: "signon_public_state",
    0x01A72840: "signon_next_deadline_lo",
    0x01A72844: "signon_next_deadline_hi_or_error",
    0x01A72848: "signon_expiry_lo",
    0x01A7284C: "signon_expiry_hi",
    0x01A72858: "signon_refresh_ms",
    0x01A72968: "signon_public_flags",
    0x01A72A70: "signon_public_listener0_desc",
    0x01A72A74: "signon_public_listener0_arg",
    0x01A72A78: "signon_public_listener1_desc",
    0x01A72A7C: "signon_public_listener1_arg",
    0x01A72A80: "signon_public_listener2_desc",
    0x01A72A84: "signon_public_listener2_arg",
    0x01A72A88: "signon_public_listener3_desc",
    0x01A72A8C: "signon_public_listener3_arg",
    0x018EA5F4: "bootflow_manager_ptr",
    0x018ECF54: "bootflow_stage11_wait_callback_word",
    0x01906EFC: "auth_consumer_state",
    0x01906F00: "auth_consumer_public_seen",
    0x01906F04: "auth_consumer_aux_state",
    0x018A8740: "signon_detail_word0",
    0x018A8744: "signon_detail_word1",
    0x018A8748: "signon_detail_refresh_seconds",
    0x018A8964: "signon_flag_8964",
    0x018A8966: "signon_flag_8966",
    0x018A896C: "signon_feature_446c_word",
    0x018A896E: "signon_feature_446e_word",
    0x018A8A69: "signon_flag_8a69",
}

WORDS16 = {
    0x01906D00: "auth_consumer_halfword0",
    0x018A86E0: "signon_mgr_bap_port",
}

WORDS8 = {
    0x018A873C: "signon_detail_status1_flag",
    0x018A873D: "signon_status_eq_2_flag",
    0x018A896C: "signon_feature_446c",
    0x018A896D: "signon_feature_446d",
    0x018A896E: "signon_feature_446e",
    0x018A896F: "signon_feature_446f",
    0x018A8970: "signon_feature_4470",
    0x018A8A71: "signon_feature_4571",
    0x018A8A72: "signon_feature_4572",
    0x01906F08: "auth_consumer_ready_flag",
}

STRINGS = {
    0x018A86AB: ("signon_mgr_token_a", 0x20),
    0x018A86BB: ("signon_mgr_token_b", 0x20),
    0x018A86FC: ("parsed_content_version", 0x40),
    0x018A874C: ("signon_detail_text_prefix", 0x40),
}


def read_string(client: PineClient, address: int, size: int) -> str:
    data = bytearray()
    for offset in range(size):
        value = client.read("read8", address + offset)
        if value == 0:
            break
        data.append(value)
    return data.decode("ascii", errors="replace")


def print_dynamic(client: PineClient, op: str, address: int, label: str) -> int | None:
    widths = {"read8": 2, "read16": 4, "read32": 8}
    try:
        value = client.read(op, address)
    except Exception as exc:  # noqa: BLE001 - best-effort runtime diagnostics
        print(f"{address:08x} {label:32s} <read failed: {exc}>")
        return None
    width = widths[op]
    print(f"{address:08x} {label:32s} 0x{value:0{width}x} ({value})")
    return value


def dump_bootflow_stage_object(client: PineClient, base: int, label: str) -> None:
    if not base:
        return
    for offset in range(0, 0x50, 4):
        print_dynamic(client, "read32", base + offset, f"{label}_word_{offset:02x}")
    for offset in (0x48, 0x49, 0x4A, 0x4B):
        print_dynamic(client, "read8", base + offset, f"{label}_byte_{offset:02x}")
    vtable = print_dynamic(client, "read32", base, f"{label}_vtable")
    if not vtable:
        return
    for offset in range(0, 0x30, 4):
        print_dynamic(client, "read32", vtable + offset, f"{label}_vtable_word_{offset:02x}")


def dump_signon_callback_arg(client: PineClient, base: int) -> None:
    if not base:
        return
    word_offsets = (0x34, 0x38, 0x40, 0x78, 0x84, 0x88, 0x8C, 0x90)
    byte_offsets = (0x80, 0x81, 0x8D, 0x8E, 0x8F)
    for offset in word_offsets:
        print_dynamic(client, "read32", base + offset, f"signon_cb_arg_word_{offset:02x}")
    for offset in byte_offsets:
        print_dynamic(client, "read8", base + offset, f"signon_cb_arg_byte_{offset:02x}")


def main() -> int:
    client = PineClient()
    for address, label in sorted(WORDS8.items()):
        value = client.read("read8", address)
        print(f"{address:08x} {label:32s} 0x{value:02x} ({value})")
    for address, label in sorted(WORDS16.items()):
        value = client.read("read16", address)
        print(f"{address:08x} {label:32s} 0x{value:04x} ({value})")
    for address, label in sorted(WORDS32.items()):
        value = client.read("read32", address)
        print(f"{address:08x} {label:32s} 0x{value:08x} ({value})")
    for address, (label, size) in sorted(STRINGS.items()):
        value = read_string(client, address, size)
        print(f"{address:08x} {label:32s} {value!r}")
    dump_signon_callback_arg(client, client.read("read32", 0x01A72670))
    manager = client.read("read32", 0x018EA5F4)
    if manager:
        dynamic_words = {
            manager + 0x114: "bootflow_current_stage",
            manager + 0x128: "bootflow_requested_stage",
            manager + 0x12C: "bootflow_requested_param",
            manager + 0x80 + 6 * 4: "bootflow_stage6_object",
            manager + 0x80 + 11 * 4: "bootflow_stage11_object",
            manager + 0x80 + 0x18 * 4: "bootflow_stage24_object",
        }
        for address, label in sorted(dynamic_words.items()):
            value = client.read("read32", address)
            print(f"{address:08x} {label:32s} 0x{value:08x} ({value})")
        dump_bootflow_stage_object(
            client,
            client.read("read32", manager + 0x80 + 6 * 4),
            "bootflow_stage6_object",
        )
        dump_bootflow_stage_object(
            client,
            client.read("read32", manager + 0x80 + 11 * 4),
            "bootflow_stage11_object",
        )
        dump_bootflow_stage_object(
            client,
            client.read("read32", manager + 0x80 + 0x18 * 4),
            "bootflow_stage24_object",
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
