#!/usr/bin/env python3
"""Dump Destiny 1 Director runtime state from RPCS3 PINE.

This is a read-only diagnostic for the destination-unlock RE path.
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys
from typing import Any


TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))

from rpcs3ctl import DEFAULT_IPC_PORT, PineClient  # noqa: E402


DAT_ROW_BASE = 0x018ADDF8
DAT_ROW_STRIDE = 0x018ADDFC
DAT_ACTIVE_MANAGER = 0x018EA5FC
DAT_PROFILE_MANAGER = 0x018EA68C
DAT_SLOT_MAP = 0x018EA530

V124_DAT_ROW_BASE = 0x01A20B78
V124_DAT_ROW_STRIDE = 0x01A20B7C
V124_DAT_SLOT_MAP = 0x01ABC79C
V124_DAT_DIRECTOR_PROFILE_ROOT = 0x01ABCA14

SELECTED_OBJECT_FLAGS = 0x128
DIRECTOR_TABLE_OFFSET = 0xBB8
DIRECTOR_TABLE_ENTRY_STRIDE = 0x250
DIRECTOR_TABLE_STATUS_OFFSET = 0x250
V124_DIRECTOR_BLOCK_OFFSET = 0x770
V124_DIRECTOR_ENTRY_STRIDE = 0x28
DIRECTOR_SLOT_COUNT = 20
HIGH_POINTER_ALIAS_BASE = 0x7F000000
DIRECTOR_PROFILE_STRIDE = 0x12208
DIRECTOR_PROFILE_BUFFER_STRIDE = 0x9100
DIRECTOR_PROFILE_BASE_OFFSET = 0x10
DIRECTOR_PROFILE_ACTIVITY_LIST_OFFSET = 0x400
DIRECTOR_PROFILE_MODE_OFFSET = 0x8468
DIRECTOR_ACTIVITY_PRESENT_MASK_OFFSET = 0x2C
DIRECTOR_ACTIVITY_CURRENT_INDEX_OFFSET = 0x10
DIRECTOR_ACTIVITY_ENTRY_STRIDE = 0x168
DIRECTOR_ACTIVITY_ENTRY_STATUS_OFFSET = 0x5C
DIRECTOR_ACTIVITY_ENTRY_META_OFFSET = 0x54
DIRECTOR_ACTIVITY_ENTRY_KEY_OFFSET = 0x130
DIRECTOR_ACTIVITY_DESTINATION_MASK_OFFSET = 0x1C54
DIRECTOR_DESTINATION_ENTRY_STRIDE = 0xE0
DIRECTOR_DESTINATION_ENTRY_OFFSET = 0x1C58
DESTINATION_BITSET_OFFSET = 0x2C
DESTINATION_ID_TABLE_OFFSET = 0x306
DESTINATION_ID_TABLE_STRIDE = 8
DESTINATION_ID_COUNT_OFFSET = 0x320
DESTINATION_ID_SCAN_LIMIT = 32


def read_or_none(client: PineClient, op: str, address: int) -> int | None:
    try:
        return client.read(op, address)
    except Exception:  # noqa: BLE001 - diagnostic script should keep dumping.
        return None


def read_words(client: PineClient, address: int, count: int) -> list[int | None]:
    return [read_or_none(client, "read32", address + index * 4) for index in range(count)]


def read_bytes(client: PineClient, address: int, count: int) -> list[int | None]:
    return [read_or_none(client, "read8", address + index) for index in range(count)]


def fmt(value: int | None) -> str:
    if value is None:
        return "<unreadable>"
    return f"0x{value:08x}"


def is_guest_pointer(value: int | None) -> bool:
    if value is None:
        return False
    return 0x00100000 <= value < 0x80000000 or 0x80000000 <= value < 0x82000000


def pine_addr(value: int) -> int:
    if 0x80000000 <= value < 0x82000000:
        return value - HIGH_POINTER_ALIAS_BASE
    return value


def director_table_summary_old(client: PineClient, object_ptr: int) -> dict[str, Any]:
    read_object_ptr = pine_addr(object_ptr)
    table = read_object_ptr + DIRECTOR_TABLE_OFFSET + 8
    slots: list[dict[str, Any]] = []
    for slot in range(DIRECTOR_SLOT_COUNT):
        entry = table + slot * DIRECTOR_TABLE_ENTRY_STRIDE
        status = read_or_none(client, "read8", entry + DIRECTOR_TABLE_STATUS_OFFSET)
        words = read_words(client, entry, 12)
        raw = read_bytes(client, entry, 32)
        slots.append(
            {
                "slot": slot,
                "entry": entry,
                "status": status,
                "present": bool(status),
                "words": words,
                "raw32": raw,
            }
        )
    flags = read_or_none(client, "read16", read_object_ptr + SELECTED_OBJECT_FLAGS)
    return {
        "object": object_ptr,
        "read_object": read_object_ptr,
        "flags_0x128": flags,
        "director_table": table,
        "slots": slots,
    }


def director_table_summary_v124(client: PineClient, object_ptr: int) -> dict[str, Any]:
    read_object_ptr = pine_addr(object_ptr)
    table = read_object_ptr + V124_DIRECTOR_BLOCK_OFFSET
    count = read_or_none(client, "read32", table)
    slots: list[dict[str, Any]] = []
    entry_base = table + 8
    for slot in range(DIRECTOR_SLOT_COUNT):
        entry = entry_base + slot * V124_DIRECTOR_ENTRY_STRIDE
        words = read_words(client, entry, V124_DIRECTOR_ENTRY_STRIDE // 4)
        raw = read_bytes(client, entry, V124_DIRECTOR_ENTRY_STRIDE)
        present = count is not None and 0 <= slot < count <= DIRECTOR_SLOT_COUNT
        slots.append(
            {
                "slot": slot,
                "entry": entry,
                "status": 1 if present else 0,
                "present": present,
                "words": words,
                "raw32": raw,
            }
        )
    flags = read_or_none(client, "read16", read_object_ptr + SELECTED_OBJECT_FLAGS)
    return {
        "object": object_ptr,
        "read_object": read_object_ptr,
        "flags_0x128": flags,
        "director_table": table,
        "v124_count": count,
        "slots": slots,
    }


def slot_manager_summary(client: PineClient, manager: int, row_base: int, row_stride: int) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    read_manager = pine_addr(manager)
    for index in range(3):
        base = read_manager + index * 0x140
        state = read_or_none(client, "read32", base + 0x8A0)
        row_id = read_or_none(client, "read32", base + 0x8E0)
        candidate: int | None = None
        if row_id is not None and row_id != 0xFFFFFFFF and row_base != 0:
            candidate = (row_base + (row_id & 0x1FFF) * row_stride) & 0xFFFFFFFF
        out.append(
            {
                "slot": index,
                "manager": manager,
                "base": base,
                "state_0x8a0": state,
                "row_id_0x8e0": row_id,
                "candidate_object": candidate,
            }
        )
    return out


def director_profile_base(root: int, profile: int, selector: int) -> int:
    return (
        pine_addr(root)
        + profile * DIRECTOR_PROFILE_STRIDE
        + selector * DIRECTOR_PROFILE_BUFFER_STRIDE
        + DIRECTOR_PROFILE_BASE_OFFSET
    ) & 0xFFFFFFFF


def director_activity_slot_summary(
    client: PineClient,
    activity_list: int,
    slot: int,
    *,
    compact: bool,
) -> dict[str, Any]:
    entry = activity_list + slot * DIRECTOR_ACTIVITY_ENTRY_STRIDE
    destination = activity_list + slot * DIRECTOR_DESTINATION_ENTRY_STRIDE + DIRECTOR_DESTINATION_ENTRY_OFFSET
    if compact:
        return {
            "slot": slot,
            "entry": entry,
            "status_0x5c": read_or_none(client, "read32", entry + DIRECTOR_ACTIVITY_ENTRY_STATUS_OFFSET),
            "destination": destination,
        }
    return {
        "slot": slot,
        "entry": entry,
        "status_0x5c": read_or_none(client, "read32", entry + DIRECTOR_ACTIVITY_ENTRY_STATUS_OFFSET),
        "meta_0x54": read_bytes(client, entry + DIRECTOR_ACTIVITY_ENTRY_META_OFFSET, 8),
        "key_0x130": read_or_none(client, "read64", entry + DIRECTOR_ACTIVITY_ENTRY_KEY_OFFSET),
        "link_words_0x18c": read_words(client, entry + 0x18C, 4),
        "destination": destination,
        "destination_words": read_words(client, destination, 8),
        "destination_raw": read_bytes(client, destination, 0x22),
    }


def director_profile_summary(client: PineClient, *, compact: bool) -> dict[str, Any]:
    root = read_or_none(client, "read32", V124_DAT_DIRECTOR_PROFILE_ROOT)
    result: dict[str, Any] = {
        "global": "DAT_01abca14",
        "root": root,
        "profiles": [],
    }
    if not is_guest_pointer(root):
        return result

    read_root = pine_addr(root or 0)
    first_byte = read_or_none(client, "read8", read_root)
    result["first_byte"] = first_byte

    for profile in range(2):
        profile_root = read_root + profile * DIRECTOR_PROFILE_STRIDE
        selector_raw = read_or_none(client, "read32", profile_root + 8)
        profile_item: dict[str, Any] = {
            "profile": profile,
            "profile_root": profile_root,
            "selector_raw_0x8": selector_raw,
            "buffers": [],
        }
        if selector_raw is None:
            result["profiles"].append(profile_item)
            continue
        for label, selector in (
            ("selected", selector_raw),
            ("alternate", selector_raw ^ 1),
        ):
            if selector not in (0, 1):
                continue
            base = director_profile_base(root or 0, profile, selector)
            activity_list = base + DIRECTOR_PROFILE_ACTIVITY_LIST_OFFSET
            present_mask = read_or_none(client, "read32", activity_list + DIRECTOR_ACTIVITY_PRESENT_MASK_OFFSET)
            destination_mask = read_or_none(client, "read32", activity_list + DIRECTOR_ACTIVITY_DESTINATION_MASK_OFFSET)
            slots = []
            for slot in range(DIRECTOR_SLOT_COUNT):
                present = bool(present_mask is not None and (present_mask & (1 << slot)))
                destination_present = bool(destination_mask is not None and (destination_mask & (1 << slot)))
                if not present and not destination_present:
                    continue
                slot_summary = director_activity_slot_summary(client, activity_list, slot, compact=compact)
                slot_summary["present"] = present
                slot_summary["destination_present"] = destination_present
                slots.append(slot_summary)
            profile_item["buffers"].append(
                {
                    "label": label,
                    "selector": selector,
                    "base": base,
                    "mode_0x8468": read_or_none(client, "read32", base + DIRECTOR_PROFILE_MODE_OFFSET),
                    "activity_list": activity_list,
                    "current_index_0x10": read_or_none(
                        client,
                        "read32",
                        activity_list + DIRECTOR_ACTIVITY_CURRENT_INDEX_OFFSET,
                    ),
                    "present_mask_0x2c": present_mask,
                    "destination_mask_0x1c54": destination_mask,
                    "slots": slots,
                }
            )
        result["profiles"].append(profile_item)
    return result


def destination_object_shape_summary(client: PineClient, object_ptr: int) -> dict[str, Any] | None:
    read_object_ptr = pine_addr(object_ptr)
    count16 = read_or_none(client, "read16", read_object_ptr + DESTINATION_ID_COUNT_OFFSET)
    if count16 is None or count16 <= 0 or count16 > DESTINATION_ID_SCAN_LIMIT:
        return None

    ids = [
        read_or_none(client, "read8", read_object_ptr + DESTINATION_ID_TABLE_OFFSET + index * DESTINATION_ID_TABLE_STRIDE)
        for index in range(count16)
    ]
    if any(value is None for value in ids):
        return None
    nonzero_ids = [value for value in ids if value]
    unique_ids = set(ids)
    if len(unique_ids) < min(count16, 2):
        return None

    bit_words = read_words(client, read_object_ptr + DESTINATION_BITSET_OFFSET, 8)
    set_ids = []
    for dest_id in sorted(unique_ids):
        if dest_id is None:
            continue
        word_index = dest_id >> 5
        if word_index >= len(bit_words):
            continue
        word = bit_words[word_index]
        if word is not None and word & (1 << (dest_id & 0x1F)):
            set_ids.append(dest_id)

    return {
        "object": object_ptr,
        "read_object": read_object_ptr,
        "count_0x320": count16,
        "ids_0x306": ids,
        "unique_ids": sorted(unique_ids),
        "nonzero_ids": nonzero_ids,
        "bitset_0x2c_words": bit_words,
        "set_ids_from_bitset": set_ids,
        "flags_0x128": read_or_none(client, "read16", read_object_ptr + SELECTED_OBJECT_FLAGS),
        "first_word": read_or_none(client, "read32", read_object_ptr),
    }


def selected_director_profile_buffer(client: PineClient) -> dict[str, Any]:
    root = read_or_none(client, "read32", V124_DAT_DIRECTOR_PROFILE_ROOT)
    result: dict[str, Any] = {
        "global": "DAT_01abca14",
        "root": root,
    }
    if not is_guest_pointer(root):
        return result

    read_root = pine_addr(root or 0)
    for profile in range(2):
        profile_root = read_root + profile * DIRECTOR_PROFILE_STRIDE
        selector_raw = read_or_none(client, "read32", profile_root + 8)
        if selector_raw not in (0, 1):
            continue
        base = director_profile_base(root or 0, profile, selector_raw)
        mode = read_or_none(client, "read32", base + DIRECTOR_PROFILE_MODE_OFFSET)
        result.update(
            {
                "profile": profile,
                "profile_root": profile_root,
                "selector": selector_raw,
                "base": base,
                "mode_0x8468": mode,
            }
        )
        return result
    return result


def dump_selected_director_profile_words(client: PineClient, path: Path, size: int) -> dict[str, Any]:
    if size <= 0:
        raise ValueError("profile dump size must be positive")
    profile = selected_director_profile_buffer(client)
    base = profile.get("base")
    if not isinstance(base, int):
        raise RuntimeError("active director profile buffer is not available")

    word_count = (size + 3) // 4
    words = read_words(client, base, word_count)
    out = {
        "source": "active-v124-director-profile-buffer",
        "size": size,
        "word_count": word_count,
        "profile": profile,
        "words_be": words,
    }
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(out, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    return out


def collect(
    client: PineClient,
    object_args: list[int],
    scan_words: int,
    layout: str,
    *,
    compact_profile: bool,
) -> dict[str, Any]:
    if layout == "v124":
        row_base = read_or_none(client, "read32", V124_DAT_ROW_BASE)
        row_stride = read_or_none(client, "read32", V124_DAT_ROW_STRIDE)
        active_manager = None
        profile_manager = None
        slot_map = read_or_none(client, "read32", V124_DAT_SLOT_MAP)
        globals_ = {
            "DAT_01a20b78_row_base": row_base,
            "DAT_01a20b7c_row_stride": row_stride,
            "DAT_01abc79c_slot_map": slot_map,
        }
    else:
        row_base = read_or_none(client, "read32", DAT_ROW_BASE)
        row_stride = read_or_none(client, "read32", DAT_ROW_STRIDE)
        active_manager = read_or_none(client, "read32", DAT_ACTIVE_MANAGER)
        profile_manager = read_or_none(client, "read32", DAT_PROFILE_MANAGER)
        slot_map = read_or_none(client, "read32", DAT_SLOT_MAP)
        globals_ = {
            "DAT_018addf8_row_base": row_base,
            "DAT_018addfc_row_stride": row_stride,
            "DAT_018ea5fc_active_manager": active_manager,
            "DAT_018ea68c_profile_manager": profile_manager,
            "DAT_018ea530_slot_map": slot_map,
        }

    result: dict[str, Any] = {
        "layout": layout,
        "globals": globals_,
        "slot_map_words": read_words(client, pine_addr(slot_map), 8) if is_guest_pointer(slot_map) else [],
        "manager_slots": [],
        "row_store_scan": [],
        "objects": [],
        "destination_object_scan": [],
        "director_profile": {},
    }

    if layout == "v124":
        result["director_profile"] = director_profile_summary(client, compact=compact_profile)

    objects: list[int] = []
    if is_guest_pointer(active_manager):
        managers = slot_manager_summary(client, active_manager, row_base or 0, row_stride or 0)
        result["manager_slots"] = managers
        for manager_slot in managers:
            candidate = manager_slot["candidate_object"]
            if is_guest_pointer(candidate):
                objects.append(candidate)
    for object_arg in object_args:
        objects.append(object_arg)

    if layout == "v124" and is_guest_pointer(row_base) and row_stride:
        scan = []
        destination_scan = []
        read_row_base = pine_addr(row_base)
        for index in range(scan_words):
            object_ptr = (read_row_base + index * row_stride) & 0xFFFFFFFF
            flags = read_or_none(client, "read16", object_ptr + SELECTED_OBJECT_FLAGS)
            count = read_or_none(client, "read32", object_ptr + V124_DIRECTOR_BLOCK_OFFSET)
            first = read_or_none(client, "read32", object_ptr)
            destination_shape = destination_object_shape_summary(client, object_ptr)
            if destination_shape is not None:
                destination_shape["row_index"] = index
                destination_scan.append(destination_shape)
            if flags is None:
                continue
            plausible_count = count is not None and 0 < count <= DIRECTOR_SLOT_COUNT
            interesting_flags = bool(flags & 0x0146)
            if plausible_count or interesting_flags:
                scan.append(
                    {
                        "row_index": index,
                        "object": object_ptr,
                        "flags_0x128": flags,
                        "v124_count_0x770": count,
                        "first_word": first,
                    }
                )
            if plausible_count or (flags & 0x2):
                objects.append(object_ptr)
        result["row_store_scan"] = scan
        result["destination_object_scan"] = destination_scan
    elif is_guest_pointer(row_base):
        scan: list[dict[str, Any]] = []
        read_row_base = pine_addr(row_base)
        for index in range(0, scan_words):
            if index % 2 == 1:
                continue
            address = read_row_base + index * 4
            value = read_or_none(client, "read32", address)
            if not is_guest_pointer(value):
                continue
            read_value = pine_addr(value)
            flags = read_or_none(client, "read16", read_value + SELECTED_OBJECT_FLAGS)
            first = read_or_none(client, "read32", read_value)
            if flags is None:
                continue
            item = {
                "word_index": index,
                "address": address,
                "value": value,
                "read_value": read_value,
                "flags_0x128": flags,
                "first_word": first,
            }
            if flags & 0x100:
                objects.append(value)
            if flags & 0x1FF or index < 32:
                scan.append(item)
        result["row_store_scan"] = scan

    seen: set[int] = set()
    for object_ptr in objects:
        if object_ptr in seen:
            continue
        seen.add(object_ptr)
        summary = (
            director_table_summary_v124(client, object_ptr)
            if layout == "v124"
            else director_table_summary_old(client, object_ptr)
        )
        first_word = summary["slots"][0]["words"][0]
        if layout != "v124" and is_guest_pointer(first_word):
            # Some row-store entries are pointer-like containers. Dumping this
            # candidate costs little and helps distinguish object vs row handle.
            summary["first_word_candidate"] = director_table_summary_old(client, first_word)
        result["objects"].append(summary)

    return result


def print_summary(result: dict[str, Any]) -> None:
    globals_ = result["globals"]
    print("globals:")
    for key, value in globals_.items():
        print(f"  {key}: {fmt(value)}")
    if result["slot_map_words"]:
        print("slot_map_words:", " ".join(fmt(value) for value in result["slot_map_words"]))
    print("manager_slots:")
    for slot in result["manager_slots"]:
        print(
            "  "
            f"slot={slot['slot']} base={fmt(slot['base'])} "
            f"state={fmt(slot['state_0x8a0'])} row_id={fmt(slot['row_id_0x8e0'])} "
            f"candidate={fmt(slot['candidate_object'])}"
        )
    print("row_store_scan:")
    for item in result["row_store_scan"]:
        if "row_index" in item:
            marker = " director-block" if item["v124_count_0x770"] and 0 < item["v124_count_0x770"] <= 20 else ""
            print(
                "  "
                f"row={item['row_index']:04d} object={fmt(item['object'])} "
                f"flags={fmt(item['flags_0x128'])} count={fmt(item['v124_count_0x770'])} "
                f"first={fmt(item['first_word'])}{marker}"
            )
    if result.get("destination_object_scan"):
        print("destination_object_scan:")
        for item in result["destination_object_scan"]:
            print(
                "  "
                f"row={item['row_index']:04d} object={fmt(item['object'])} "
                f"flags={fmt(item['flags_0x128'])} first={fmt(item['first_word'])} "
                f"count={item['count_0x320']} ids={item['ids_0x306']} "
                f"set_ids={item['set_ids_from_bitset']} "
                f"bitset={' '.join(fmt(value) for value in item['bitset_0x2c_words'])}"
            )
        else:
            marker = " selected" if item["flags_0x128"] & 0x100 else ""
            print(
                "  "
                f"word={item['word_index']:04d} at={fmt(item['address'])} value={fmt(item['value'])} "
                f"read_value={fmt(item['read_value'])} flags={fmt(item['flags_0x128'])} "
                f"first={fmt(item['first_word'])}{marker}"
            )
    for obj in result["objects"]:
        print_object_summary(obj)
        nested = obj.get("first_word_candidate")
        if nested is not None:
            print("  first-word candidate:")
            print_object_summary(nested, indent="    ")
    profile = result.get("director_profile")
    if profile:
        print_director_profile_summary(profile)


def print_object_summary(obj: dict[str, Any], indent: str = "  ") -> None:
    print(
        f"{indent}object={fmt(obj['object'])} read_object={fmt(obj['read_object'])} flags_0x128={fmt(obj['flags_0x128'])} "
        f"director_table={fmt(obj['director_table'])}"
        + (f" count={fmt(obj.get('v124_count'))}" if "v124_count" in obj else "")
    )
    for slot in obj["slots"]:
        words = slot["words"]
        word_text = " ".join(fmt(value) for value in words[:4])
        raw = slot["raw32"]
        raw_text = "".join("--" if value is None else f"{value:02x}" for value in raw[:16])
        print(
            f"{indent}  slot={slot['slot']:02d} status={slot['status']} "
            f"entry={fmt(slot['entry'])} words={word_text} raw={raw_text}"
        )


def print_director_profile_summary(profile: dict[str, Any]) -> None:
    print("director_profile:")
    print(f"  {profile.get('global')}: {fmt(profile.get('root'))}")
    if "first_byte" in profile:
        print(f"  first_byte: {fmt(profile.get('first_byte'))}")
    for item in profile.get("profiles", []):
        print(
            "  "
            f"profile={item['profile']} root={fmt(item['profile_root'])} "
            f"selector={fmt(item['selector_raw_0x8'])}"
        )
        for buffer in item["buffers"]:
            print(
                "    "
                f"{buffer['label']} selector={buffer['selector']} "
                f"base={fmt(buffer['base'])} mode={fmt(buffer['mode_0x8468'])} "
                f"current={fmt(buffer['current_index_0x10'])} "
                f"present_mask={fmt(buffer['present_mask_0x2c'])} "
                f"destination_mask={fmt(buffer['destination_mask_0x1c54'])}"
            )
            for slot in buffer["slots"]:
                meta = "".join("--" if value is None else f"{value:02x}" for value in slot.get("meta_0x54", []))
                dest_raw = "".join(
                    "--" if value is None else f"{value:02x}" for value in slot.get("destination_raw", [])[:16]
                )
                dest_words = " ".join(fmt(value) for value in slot.get("destination_words", [])[:4])
                print(
                    "      "
                    f"slot={slot['slot']:02d} present={int(slot['present'])} "
                    f"dest_present={int(slot['destination_present'])} "
                    f"status={fmt(slot['status_0x5c'])} key={fmt(slot.get('key_0x130'))} "
                    f"meta={meta} dest_words={dest_words} dest_raw={dest_raw}"
                )


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    parser.add_argument(
        "--object",
        dest="objects",
        action="append",
        type=lambda value: int(value, 0),
        default=[],
        help="additional selected-character object pointer to dump",
    )
    parser.add_argument("--json", action="store_true", help="emit JSON instead of text")
    parser.add_argument("--scan-words", type=int, default=128, help="row-store words to scan for selected objects")
    parser.add_argument("--layout", choices=("old", "v124"), default="old")
    parser.add_argument(
        "--compact-profile",
        action="store_true",
        help="for v124 profile dumps, read only masks and slot status words",
    )
    parser.add_argument(
        "--dump-profile-words",
        type=Path,
        help="write active v124 Director profile buffer words to this JSON path",
    )
    parser.add_argument(
        "--dump-profile-size",
        type=lambda value: int(value, 0),
        default=DIRECTOR_PROFILE_BUFFER_STRIDE,
        help="byte size for --dump-profile-words, default one active buffer",
    )
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    client = PineClient(args.port)
    if args.dump_profile_words is not None:
        dump_selected_director_profile_words(client, args.dump_profile_words, args.dump_profile_size)
    result = collect(client, args.objects, args.scan_words, args.layout, compact_profile=args.compact_profile)
    if args.json:
        print(json.dumps(result, indent=2, sort_keys=True))
    else:
        print_summary(result)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
