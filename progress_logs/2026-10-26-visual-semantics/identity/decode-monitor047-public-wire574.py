"""Independently join the frozen047 public request/wire/native payloads."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

ROOT = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

ACCOUNT = 0x400000001ABAD13F
CHARACTER = 0x2000000021F35EC8


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def field(fields, offset):
    entry, = [row for row in fields if row["offset"] == offset]
    return entry["value"] if entry["present"] else None


def metadata(row):
    return {key: row[key] for key in ("conn_index", "frame_order", "frame_ts", "context")}


def body(reader, child, schema):
    bits = Bits(child.payload)
    fields = reader.read(bits, schema)
    consumed = bits.pos
    padding = len(child.payload) * 8 - consumed
    assert 0 <= padding <= 7 and bits.u(padding) == 0
    return {"fields": fields, "consumed_bits": consumed, "padding_zero_bits": padding,
            "bytes": len(child.payload), "sha256": sha(child.payload), "schema": f"{schema:08x}"}


def public(decoded):
    return {key: value for key, value in decoded.items() if key != "fields"}


def main():
    global HERE
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("evidence_directory", type=Path)
    args = parser.parse_args()
    HERE = args.evidence_directory.resolve()
    prefix = (HERE / "tower-prefix086.jsonl").read_bytes()
    assert sha(prefix) == "cc653ab73746b4358c7153fe7cc24acc405f9cb42095274fe636575d1efdadda"
    assert prefix.endswith(b"\n")
    rows = [json.loads(line) for line in prefix.splitlines()]
    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert sha(elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    result = {}
    private = {}
    for kind, link_token, data_token, link_schema, data_schema in (
            (1, 0x536956F0, 0x58C09878, 0x8080191C, 0x808017A5),
            (6, 0x7C570C6C, 0xCD35804D, 0x808018DC, 0x8080188A)):
        requests = [row for row in rows if row.get("id") == 0x0c
                    and row.get("direction") == "client_to_server"
                    and bytes.fromhex(row["payload_hex"]) == bytes([kind]) + ACCOUNT.to_bytes(8, "big")]
        request, = requests
        peers = [row for row in rows if row.get("conn_index") == request["conn_index"]]
        ack, = [row for row in peers if row.get("id") == 0x0d
                and row.get("direction") == "server_to_client"
                and row["context"] == request["context"]
                and row["frame_order"] > request["frame_order"]]
        assert bytes.fromhex(ack["payload_hex"]) == b"\x00\xc8"
        candidates = []
        for row in peers:
            if row.get("id") != 0x7b or row.get("direction") != "server_to_client" or row["frame_order"] <= request["frame_order"]:
                continue
            parents = parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"]))
            for parent in parents:
                if parent.parent_type == kind and parent.parent_key == ACCOUNT and parent.flags & 1:
                    if any(child.token == data_token and child.key == CHARACTER for child in parent.children):
                        candidates.append((row, parent))
        reply, parent = candidates[0]
        link_child, = [child for child in parent.children if child.token == link_token and child.key == ACCOUNT]
        data_child, = [child for child in parent.children if child.token == data_token and child.key == CHARACTER]
        link = body(reader, link_child, link_schema)
        data = body(reader, data_child, data_schema)
        assert field(link["fields"], "0") == ACCOUNT and field(link["fields"], "8") == CHARACTER
        assert field(data["fields"], "0") == CHARACTER
        result[str(kind)] = {"request": metadata(request), "ack": metadata(ack), "reply": metadata(reply),
                             "children": len(parent.children), "link": public(link), "data": public(data)}
        private[str(kind)] = {"link": link, "data": data}
        native = json.loads((HERE / ("assembly081.json" if kind == 1 else "details078.json")).read_text())
        assert native["status"] == "observed" and native["read_only"]
        n = native["native"]
        native_link = bytes.fromhex(n["link"]["raw_hex"])
        assert int.from_bytes(native_link[:8], "big") == ACCOUNT
        assert int.from_bytes(native_link[8:16], "big") == CHARACTER
        if kind == 1:
            raw = bytes.fromhex(n["profile"]["raw_hex"])
            assert int.from_bytes(raw[:8], "big") == CHARACTER
            refs = field(field(data["fields"], "828"), "8")
            assert len(refs) == 20
            assert field(field(data["fields"], "828"), "0") is None
            wire_refs = []
            for index, row in enumerate(refs):
                row = field(row, "20")
                reference_kind = field(row, "0") - 0x8000
                key = field(row, "8")
                assert all(field(row, offset) is None for offset in ("10", "14", "18"))
                native_ref = n["indexed_references"][index]
                assert reference_kind == native_ref["kind"] and key == int(native_ref["key"], 16)
                assert int.from_bytes(raw[0x830 + index * 32:0x832 + index * 32], "big", signed=True) == reference_kind
                assert int.from_bytes(raw[0x838 + index * 32:0x840 + index * 32], "big") == key
                assert (reference_kind == -1) == (key == 0)
                wire_refs.append({"kind": reference_kind, "key": key})
            equipped = [field(row, "8") for row in field(data["fields"], "ab0")]
            assert len(equipped) == 20 and equipped == [row["key"] for row in wire_refs]
            assert equipped == [int(key, 16) for key in n["equipped_keys"]]
            items = []
            for child in parent.children:
                if child.token != 0x0EB6AC38:
                    continue
                item = body(reader, child, 0x80801732)
                assert field(item["fields"], "0") == child.key
                items.append({"key": child.key, **public(item)})
            assert {item["key"] for item in items} == {key for key in equipped if key}
            assert {int(item["key"], 16) for item in n["items"]} == {key for key in equipped if key}
            build = field(data["fields"], "b60")
            assert field(build, "0") - 0x80000000 == 40
            assert struct.unpack(">f", field(build, "c").to_bytes(4, "big"))[0] == 300
            result["1"].update(indexed_reference_count=20, nonempty=len(items),
                                wire_native_keys_and_kinds_equal=True, field4_opaque_metadata_absent=True,
                                level=40, light_f32=300, items=items)
        else:
            details = bytes.fromhex(n["details"]["raw_hex"])
            members = field(field(data["fields"], "8"), "0")
            assert len(members) == 20
            nonzero = []
            for index, member in enumerate(members):
                member = field(member, "30")
                key = field(member, "0")
                key = 0 if key is None else key
                assert key == int.from_bytes(details[8 + index * 48:16 + index * 48], "big")
                if not key:
                    continue
                units = [(field(row, "2") - 0x8000) & 0xffff
                         for row in field(member, "a")]
                native_units = list(struct.unpack_from(">17H", details, 8 + index * 48 + 10))
                assert units == native_units
                nonzero.append({"index": index, "key": key, "units": units})
            assert len(nonzero) == len(n["members"]) == 1 and nonzero[0]["key"] == ACCOUNT
            result["6"].update(member_capacity=20, nonempty_members=1,
                                wire_native_member_keys_and_17_utf16_units_equal=True,
                                names_or_name_hashes_exported=False)
    (HERE / "decoded574.private.json").write_text(json.dumps(private, indent=2) + "\n")
    summary = {"id": "monitor047-public-wire574", "status": "pass", "prefix_sha256": sha(prefix),
               "prefix_bytes": len(prefix), "records": len(rows), "routes": result,
               "limits": ["No widget input choice or Account.DisplayName grade from equal labels.",
                          "No tooltip, material, Compact.Class, Monitor or global Inspect grade.",
                          "Only frozen prefix and existing native captures; no new runtime read or action."]}
    (HERE / "wire574.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps({"status": "pass", "routes": {key: {"request": value["request"], "reply": value["reply"]} for key, value in result.items()}}))


if __name__ == "__main__":
    main()
