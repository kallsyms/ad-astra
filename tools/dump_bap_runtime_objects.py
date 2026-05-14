#!/usr/bin/env python3
"""Dump runtime BAP objects referenced by the current marker window."""

from __future__ import annotations

from pathlib import Path
import sys


TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))

from read_bap0b_markers import DEFAULT_BASE, DEFAULT_WORDS, decode, read_words  # noqa: E402
from rpcs3ctl import DEFAULT_IPC_PORT, PineClient  # noqa: E402


def read32_or_none(client: PineClient, address: int) -> int | None:
    if address == 0:
        return None
    try:
        return client.read("read32", address)
    except Exception:  # noqa: BLE001 - diagnostic script
        return None


def dump_words(client: PineClient, label: str, address: int, count: int = 16) -> None:
    print(f"{label}: {address:#010x}")
    if address == 0:
        print("  <null>")
        return
    for index in range(count):
        word = read32_or_none(client, address + index * 4)
        if word is None:
            print(f"  +0x{index * 4:02x}: <unreadable>")
            return
        print(f"  +0x{index * 4:02x}: 0x{word:08x}")


def dump_ppu_object_vslots(client: PineClient, label: str, object_ptr: int, slots: tuple[int, ...]) -> None:
    print(f"{label}: {object_ptr:#010x}")
    vtable = read32_or_none(client, object_ptr)
    if vtable is None:
        print("  vtable: <unreadable>")
        return
    print(f"  vtable: 0x{vtable:08x}")
    for slot in slots:
        opd = read32_or_none(client, vtable + slot)
        if opd is None:
            print(f"  slot +0x{slot:02x}: <unreadable>")
            continue
        target = read32_or_none(client, opd)
        toc = read32_or_none(client, opd + 4)
        target_text = "<unreadable>" if target is None else f"0x{target:08x}"
        toc_text = "<unreadable>" if toc is None else f"0x{toc:08x}"
        print(f"  slot +0x{slot:02x}: opd=0x{opd:08x} target={target_text} toc={toc_text}")


def main() -> int:
    client = PineClient(DEFAULT_IPC_PORT)
    decoded = decode(read_words(client, DEFAULT_BASE, DEFAULT_WORDS), DEFAULT_BASE)
    values = decoded["values"]

    print(f"marker_base: {decoded['base']}")
    print(f"last_tag: {decoded['last_tag']} ({decoded['last_tag_name']})")

    class_object = values.get("secondary_router_lookup_ret", 0)
    dump_ppu_object_vslots(client, "class object from secondary_router_lookup_ret", class_object, (0x08, 0x10, 0x14, 0x18, 0x1C, 0x28))

    route_opd = values.get("retire_route_opd", 0)
    dump_words(client, "retire route OPD", route_opd, 4)

    callback_opd = values.get("secondary_router_callback_arg_r9", 0)
    dump_words(client, "secondary callback OPD arg r9", callback_opd, 4)

    result_ptr = values.get("response_result_ptr", 0)
    dump_words(client, "response result object", result_ptr, 16)

    result_payload_ptr = values.get("response_result_word_04", 0)
    dump_words(client, "response result payload pointer", result_payload_ptr, 12)

    outer_object = values.get("response_parser_object_ptr", 0)
    dump_words(client, "outer pending object", outer_object, 12)

    payload_ptr = values.get("apply_arg_r8", 0)
    dump_words(client, "outer pending payload", payload_ptr, 12)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
