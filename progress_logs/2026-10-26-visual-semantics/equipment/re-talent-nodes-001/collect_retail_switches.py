"""Decode two retained hardware Striker switches without replay or mutation."""

import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
SOURCE = Path("/home/nickgregory/d1-strikes-20261008/"
              "echo-wall-allocation-diagnostic-20261010-final2/source/captures/"
              "ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
EXPECTED_SOURCE = "3d57d29347e62609ac18883943a3865703539d4c7b655f9938eac311e78897ae"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
EXPECTED_ELF = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
OUTPUT = ROOT / "evidence/re-talent-nodes-retail002"


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    if isinstance(value, list):
        return [plain(child) for child in value]
    return value


def present_fields(value):
    return [index for index, child in enumerate(value) if child["present"]]


def main():
    assert not OUTPUT.exists()
    source = SOURCE.read_bytes()
    assert hashlib.sha256(source).hexdigest() == EXPECTED_SOURCE
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == EXPECTED_ELF
    frames = [json.loads(line) for line in source.splitlines()]
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    Reader.u = Reader.uint
    records = []
    for frame in frames:
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            if token != 0x0EB6AC38 or key != 0x60000019D42416A9:
                continue
            reader = Reader(body)
            decoded = native.read(reader, 0x80801732)
            padding = len(body) * 8 - reader.position
            assert 0 <= padding < 8 and reader.uint(padding) == 0
            value = plain(decoded)
            talents = value[4]
            records.append({
                "frame_order": frame["frame_order"], "context": frame["context"],
                "parent_type": parent, "parent_key": f"{parent_key:016x}",
                "sequence": sequence, "key": f"{key:016x}", "token": f"{token:08x}",
                "body_hex": body.hex(), "bytes": len(body), "native_bits": len(body) * 8 - padding,
                "body_sha256": hashlib.sha256(body).hexdigest(),
                "item_fields_present": present_fields(decoded),
                "talent_fields_present": present_fields(decoded[4]["value"]) if talents is not None else [],
                "raw_kind": value[3],
                "grid_encoded": talents[2] if talents is not None else None,
                "Nodes": [child[0] for child in talents[3]] if talents is not None and talents[3] is not None else None,
                "decoded": decoded,
            })
    identity = next(row for row in records if row["raw_kind"] is not None and row["grid_encoded"] is not None)
    assert identity["raw_kind"] == 0x82C6 and identity["grid_encoded"] == 132 + 0x8000
    result = {"source": str(SOURCE), "source_sha256": EXPECTED_SOURCE,
              "source_bytes": len(source), "pristine_elf_sha256": EXPECTED_ELF,
              "schema": "80801732", "identity_source_frame": identity["frame_order"],
              "runtime_key": "60000019d42416a9", "raw_kind": "82c6", "grid": 132,
              "target_item_row_frames": [row["frame_order"] for row in records], "switches": []}
    selected = {identity["frame_order"]: identity}
    expected = {45126: (27, [(25, 1, 0), (27, 0, 1)]),
                51732: (22, [(8, 1, 0), (22, 0, 1)])}
    for frame_order, (node, expected_changes) in expected.items():
        request = next(frame for frame in frames if frame.get("frame_order") == frame_order)
        assert request["direction"] == "client_to_server" and request["id"] == 10
        assert request["payload_hex"] == "032260000019d42416a9" + f"{node + 128:02x}" + "00"
        node_rows = [row for row in records if row["Nodes"] is not None]
        before = [row for row in node_rows if row["frame_order"] < frame_order][-1]
        after = next(row for row in node_rows if row["frame_order"] > frame_order)
        changes = [(index, a, b) for index, (a, b) in enumerate(zip(before["Nodes"], after["Nodes"])) if a != b]
        assert changes == expected_changes
        assert after["item_fields_present"] == [4] and after["talent_fields_present"] == [3]
        completions = [frame for frame in frames if frame.get("direction") == "server_to_client"
                       and frame.get("id") == 11 and frame.get("context") == request["context"]
                       and frame["frame_order"] > frame_order]
        assert len(completions) == 1 and completions[0]["payload_hex"].startswith("00c80322")
        selected[before["frame_order"]] = before
        selected[after["frame_order"]] = after
        result["switches"].append({"request": request, "before_node_frame": before["frame_order"],
                                   "after_node_frame": after["frame_order"], "node_changes": changes,
                                   "completion": completions[0]})
    OUTPUT.mkdir()
    for order, row in selected.items():
        body = bytes.fromhex(row.pop("body_hex"))
        (OUTPUT / f"item-{order}.body.bin").write_bytes(body)
        decoded = row.pop("decoded")
        (OUTPUT / f"item-{order}.native.json").write_text(json.dumps(decoded, indent=2) + "\n")
    result["original_item_records"] = [selected[order] for order in sorted(selected)]
    result["limits"] = [
        "Hardware packet source only; no new gameplay or visual causal acceptance.",
        "Both observed switches are passive alternatives. Grenade nodes use another set in the same grid.",
        "The last previous Nodes vector can precede the request substantially; all intervening target rows were decoded and contain no newer Nodes vector.",
        "A Nodes-only sparse update does not imply other resource children or the entire stream were held.",
    ]
    (OUTPUT / "retail-switch-receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    (OUTPUT / "original-decrypted_bap.jsonl").write_bytes(source)
    assert SOURCE.read_bytes() == source
    print(json.dumps({"output": str(OUTPUT), "switches": result["switches"],
                      "identity_source_frame": identity["frame_order"]}, indent=2))


if __name__ == "__main__":
    main()
