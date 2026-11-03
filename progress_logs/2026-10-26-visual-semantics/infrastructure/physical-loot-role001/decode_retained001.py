"""Read the two exact retained allocation bodies and the real pickup request."""
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path.cwd()
HERE = ROOT / "progress_logs/2026-10-26-visual-semantics/infrastructure/physical-loot-role001"
sys.path.insert(0, str(ROOT / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def value(fields, offset):
    selected = [r for r in fields if r["offset"] == offset]
    assert len(selected) == 1 and selected[0]["present"]
    return selected[0]["value"]


def main():
    path = ROOT / "captures/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/native4-real-kill-drop-pickup.jsonl"
    rows = {r["frame_order"]: r for r in map(json.loads, path.read_text().splitlines())}
    native = NativeSchemaReader(ElfImageClient(ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    results = []
    for order, expected_kind, expected_quantity, expected_category in [(535, 0x8c35, 4, 5), (1291, 0x7fff, 0, 0)]:
        frame = rows[order]
        packet = bytes.fromhex(frame["payload_hex"])
        parents = parse_bap7b_payload(frame, packet)
        assert len(parents) == 1 and parents[0].parent_type == 4
        children = [r for r in parents[0].children if r.token == 0xeb4b8439 and len(r.payload) == 70]
        assert len(children) == 1
        child = children[0]
        bits = Bits(child.payload)
        selected = native.read(bits, 0x80801714)
        allocation = value(selected, "3bd0")
        counter = value(allocation, "0") ^ 0x80000000
        slots = [value(wrapper, "38") for wrapper in value(allocation, "8")]
        assert len(slots) == 64
        slot = slots[0]
        kind, quantity, category = value(slot, "0"), value(slot, "4") ^ 0x80000000, value(slot, "8") - 1
        assert (kind, quantity, category) == (expected_kind, expected_quantity, expected_category)
        assert all(not f["present"] for s in slots[1:] for f in s)
        # Independently shaped prefix: selected field10, counter and the first
        # live slot. Record the actual four category bits, not a payload hash
        # standing in for a decoded value.
        prefix = Bits(child.payload)
        assert prefix.u(10) == 0 and prefix.u(1) == 1
        assert prefix.u(1) == 1 and prefix.u(32) == counter ^ 0x80000000
        assert prefix.u(1) == 1
        assert prefix.u(1) == 1 and prefix.u(16) == kind
        assert prefix.u(1) == 1 and prefix.u(32) == quantity ^ 0x80000000
        assert prefix.u(1) == 1
        category_start = prefix.pos
        assert prefix.u(4) == category + 1
        nonce = value(slot, "10")
        source = value(nonce, "0")
        serial, character = value(source, "0") ^ 0x80000000, value(source, "8")
        allocation_id = value(nonce, "10") ^ 0x80000000
        used = bits.pos
        padding = len(child.payload) * 8 - used
        assert padding < 8 and bits.u(padding) == 0
        results.append({"frame": order, "packet_sha256": hashlib.sha256(packet).hexdigest(),
                        "parent_child_count": parents[0].child_count, "selected_child_key": f"{child.key:016x}",
                        "child_sha256": hashlib.sha256(child.payload).hexdigest(), "child_bits": used,
                        "padding_bits": padding, "counter": counter, "slot": 0,
                        "kind_wire": kind, "quantity": quantity, "category": category,
                        "category_bits": [category_start, prefix.pos], "category_code": category + 1,
                        "source_serial": serial, "source_character": f"{character:016x}", "allocation_id": allocation_id})
    frame = rows[1290]
    request = bytes.fromhex(frame["payload_hex"])
    assert request[:2] == bytes.fromhex("0259")
    bits = Bits(request[2:])
    fields = native.read(bits, 0x80801757)
    category = value(fields, "0") - 1
    nonce = value(fields, "8")
    source = value(nonce, "0")
    serial, character = value(source, "0") ^ 0x80000000, value(source, "8")
    allocation_id = value(nonce, "10") ^ 0x80000000
    padding = (len(request) - 2) * 8 - bits.pos
    assert padding == 4 and bits.u(padding) == 0
    assert (category, serial, f"{character:016x}", allocation_id) == tuple(results[0][k] for k in ["category", "source_serial", "source_character", "allocation_id"])
    output = {"selected": results, "request": {"frame": 1290, "request_sha256": hashlib.sha256(request).hexdigest(),
               "category": category, "source_serial": serial, "source_character": f"{character:016x}", "allocation_id": allocation_id,
               "padding_bits": padding}, "root54_endpoint_reuse_only": True, "new_runtime": False}
    (HERE / "native-decode001.json").write_text(json.dumps(output, indent=2) + "\n")
    print("PASS exact drop/disabled selected bodies and category+nonce echo with native zero padding")


if __name__ == "__main__":
    main()
