"""Consume the selected ordinary Equip trial bodies using pristine native schemas."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

BASE = Path(__file__).resolve().parent
OWNER = 0x4000000007BAD13F
CHARACTER = 0x200000000EF35EC8
REWARD = 0x6001E90000000002
OLD_WEAPON = 0x60000019D4484597
OLD_QUEST = 0x6001E90000000003
NEW_QUEST = 0x6001E90000000004


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    original = BASE / "actual-records197.json"
    capture = json.loads(original.read_text())
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_hash = sha(elf.read_bytes())
    assert elf_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    requests = capture["inventory_action_requests"]
    assert len(requests) == 1 and requests[0]["frame_order"] == 464
    request = requests[0]
    assert request["payload_hex"] == "01936001e9000000000200"
    frames = {row["frame_order"]: row for row in capture["frames"]}
    response = frames[467]
    assert response["payload_hex"] == "00c801931800000570"
    assert request["context"] == response["context"] == 226
    assert request["conn_index"] == response["conn_index"] == 0
    phases = []
    total = 0
    for phase, frame_numbers in (("before", (108, 128)), ("after", (465, 466))):
        rows, items, references, layouts, values, world = [], [], [], [], [], []
        for number in frame_numbers:
            frame = frames[number]
            assert frame["id"] == 0x7B and frame["direction"] == "server_to_client"
            for parent in parse_bap7b_payload(frame, bytes.fromhex(frame["payload_hex"])):
                assert parent.parent_key == OWNER
                for child in parent.children:
                    row = {"frame": number, "parent_type": parent.parent_type,
                           "token": f"{child.token:08x}", "key": f"{child.key:016x}",
                           "bytes": len(child.payload), "sha256": sha(child.payload)}
                    if not child.payload:
                        row["tombstone"] = True
                        rows.append(row)
                        continue
                    schema = {0xEB4B8439: 0x80801714, 0x0EB6AC38: 0x80801732}.get(child.token)
                    if schema is None:
                        schema = native.client.schema_handle_for_token(child.token)[0]
                    bits = Bits(child.payload)
                    fields = native.read(bits, schema)
                    consumed = bits.nbit
                    padding = bits.remaining()
                    assert 0 <= padding < 8 and bits.u(padding) == 0
                    row.update(schema=f"{schema:08x}", consumed_bits=consumed,
                               zero_padding_bits=padding,
                               present_root_fields=[i for i, f in enumerate(fields) if f["present"]])
                    rows.append(row)
                    total += 1
                    if schema == 0x80801732 and child.key in (REWARD, OLD_WEAPON, OLD_QUEST, NEW_QUEST):
                        entry = {"key": row["key"], "raw_kind": fields[3]["value"]}
                        if fields[6]["present"]:
                            entry["root6_counters"] = [x[0]["value"] - 0x80000000 for x in fields[6]["value"]]
                        items.append(entry)
                    if schema == 0x808017FD:
                        assert child.key == CHARACTER
                        world.append({"frame": number, "present_root_fields": row["present_root_fields"]})
                    if schema != 0x80801714:
                        continue
                    assert child.key == CHARACTER
                    if fields[3]["present"]:
                        for slot, entry in enumerate(fields[3]["value"][1]["value"]):
                            ref = entry[0]["value"]
                            if ref[1]["value"] in (REWARD, OLD_WEAPON, OLD_QUEST, NEW_QUEST):
                                references.append({"slot": slot, "key": f"{ref[1]['value']:016x}",
                                                   "raw_kind": ref[0]["value"],
                                                   "count": ref[2]["value"] - 0x80000000,
                                                   "order": ref[3]["value"] - 0x80000000})
                    if fields[5]["present"]:
                        layouts.append({"frame": number,
                                        "root_field": 5,
                                        "entries": [f"{x[0]['value']:016x}" for x in fields[5]["value"]]})
                    if fields[12]["present"]:
                        vector = [x[0]["value"] - 0x80000000 for x in fields[12]["value"]]
                        assert len(vector) == 1024
                        values.append(vector)
        assert len(values) == 1 and len(layouts) == 1, (phase, len(values), len(layouts))
        phases.append({"phase": phase, "records": rows, "items": items,
                       "matching_references": references, "layouts": layouts,
                       "native_values": values[0], "world": world})
    before, after = phases
    assert next(i for i in before["items"] if i["key"] == f"{OLD_QUEST:016x}")["root6_counters"] == [0] * 8
    assert f"{OLD_QUEST:016x}" not in [r["key"] for r in after["matching_references"]]
    assert f"{OLD_QUEST:016x}" not in [r["key"] for r in after["items"]]
    successor = next(i for i in after["items"] if i["key"] == f"{NEW_QUEST:016x}")
    assert successor["raw_kind"] == 0x975B and successor["root6_counters"] == [0] * 8
    delta = [[i, a, b] for i, (a, b) in enumerate(zip(before["native_values"], after["native_values"])) if a != b]
    assert delta == [[32, 600, 700]]
    equipment_before = before["layouts"][0]["entries"]
    equipment_after = after["layouts"][0]["entries"]
    assert len(equipment_before) == len(equipment_after) == 20
    assert [[i, a, b] for i, (a, b) in enumerate(zip(equipment_before, equipment_after)) if a != b] == [
        [6, f"{OLD_WEAPON:016x}", f"{REWARD:016x}"]]
    assert any(r["key"] == f"{NEW_QUEST:016x}" and r["slot"] == 278 for r in after["matching_references"])
    result = {"original_sha256": sha(original.read_bytes()), "ELF_sha256": elf_hash,
              "ELF_address_delta": 0x10000, "completely_consumed_nonempty_bodies": total,
              "sole_inventory_action": request, "success": response,
              "publication_frames": [465, 466], "native_values_delta": delta,
              "primary_layout_ref": [94, 100], "phases": phases,
              "limits": ["One-way ordinary Equip/quest transition; no isolated raw-word or ABA experiment.",
                         "World, slot, item and quest cochanges are normal consequences, not held companions.",
                         "Actual after publication removes the retired quest from membership but has no tombstone body; DB retirement is separately qualified.",
                         "Only item-equipped policy role; no sibling selector or all event-kind promotion."]}
    target = BASE / "native-proof198.json"
    assert not target.exists()
    target.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"bodies": total, "sha256": sha(target.read_bytes()), "primary_ref": [94, 100], "delta": delta}))


if __name__ == "__main__":
    main()
