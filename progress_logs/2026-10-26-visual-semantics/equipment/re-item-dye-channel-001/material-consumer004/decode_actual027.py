"""Independently decode the four captured, complete fresh-Roster responses."""
import hashlib
import json
import struct
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[5]
sys.path.insert(0, str(REPO / "tools"))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        value = 0
        for _ in range(width):
            value = (value << 1) | self.read_bit()
        return value


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def changed_bits(left, right):
    assert len(left) == len(right)
    return [i * 8 + j for i, (a, b) in enumerate(zip(left, right))
            for j in range(8) if (a ^ b) & (128 >> j)]


def differences(left, right, path=""):
    assert type(left) is type(right), path
    if isinstance(left, dict):
        assert left.keys() == right.keys(), path
        return sum((differences(left[k], right[k], path + "/" + k)
                    for k in left), [])
    if isinstance(left, list):
        assert len(left) == len(right), path
        return sum((differences(a, b, path + "/" + str(i))
                    for i, (a, b) in enumerate(zip(left, right))), [])
    return [] if left == right else [[path, left, right]]


def resource_list(payload):
    reader = Reader(payload)
    assert reader.u(16) == 200
    assert reader.u(16) == 0xCE
    assert reader.u(5) == 3
    size = reader.u(16)
    body = bytes(reader.u(8) for _ in range(size))
    padding = reader.remaining()
    assert 0 <= padding < 8 and reader.u(padding) == 0
    offset = 4
    parents = []
    card = None
    for _ in range(struct.unpack_from(">I", body)[0]):
        kind, key, sequence, flags, count = struct.unpack_from(">IQIBI", body, offset)
        offset += 21
        children = []
        for _ in range(count):
            token, child_key, length = struct.unpack_from(">IQI", body, offset)
            offset += 16
            raw = body[offset:offset + length]
            assert len(raw) == length
            offset += length
            target = kind == 3 and token == 0x7D473C17 and child_key == 0x2000000021F35EC8
            if target:
                assert card is None
                card = raw
            children.append(dict(token=f"{token:08x}", key=f"{child_key:016x}",
                                 bytes=length, sha256=None if target else sha(raw)))
        parents.append(dict(type=kind, key=f"{key:016x}", sequence=sequence,
                            flags=flags, children=children))
    assert offset == len(body) and card is not None
    assert len(parents) == 1 and parents[0]["type"] == 3
    return card, parents, padding


def main():
    source = Path(sys.argv[1])
    records = json.loads(source.read_text())
    assert [r["phase"] for r in records] == ["A", "B", "A2", "restore"]
    assert len({r["source_sha256"] for r in records}) == 1
    assert all(r["whole_write_completed"] and r["db_writes"] == 0 for r in records)
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert sha(elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    expected = {
        "A": [[0, 3805], [1, 567], [2, 569]],
        "B": [[1, 3805], [0, 567], [2, 569]],
        "A2": [[0, 3805], [1, 567], [2, 569]],
        "restore": [[0, 567], [1, 568], [2, 569]],
    }
    decoded, cards, payloads, companions = {}, {}, {}, []
    rows = []
    for record in records:
        phase = record["phase"]
        raw = bytes.fromhex(record["response_payload_hex"])
        card, parents, response_padding = resource_list(raw)
        ordinary, ordinary_parents, _ = resource_list(bytes.fromhex(record["ordinary_payload_hex"]))
        assert parents == ordinary_parents
        reader = Reader(card)
        tree = native.read(reader, 0x80801954)
        consumed = reader.nbit
        remaining = reader.remaining()
        assert len(card) == 930 and consumed == 7439 and remaining == 1
        assert reader.u(remaining) == 0
        item = tree[4]["value"][6]["value"][3][0]["value"]
        pairs = [[r[0]["value"][0]["value"] - 128,
                  r[0]["value"][1]["value"] - 32768] for r in item[5]["value"]]
        assert pairs == expected[phase] + [[-1, -1]] * 3
        decoded[phase], cards[phase], payloads[phase] = tree, card, raw
        companions.append(parents)
        rows.append(dict(phase=phase, request_frame=record["request_frame"],
                         response_frame=record["response_frame"], conn_index=record["conn_index"],
                         context=record["response_context"], response_bytes=len(raw),
                         response_sha256=sha(raw), card_bytes=len(card), card_sha256=sha(card),
                         native_schema="80801954", consumed_bits=consumed, padding_bits=remaining,
                         response_padding_bits=response_padding, pairs=pairs,
                         ordinary_card_sha256=sha(ordinary), session_id=record["session_id"]))
    assert all(p == companions[0] for p in companions)
    assert payloads["A"] == payloads["A2"]
    assert payloads["restore"].hex() == records[-1]["ordinary_payload_hex"]
    assert len({r["ordinary_payload_hex"] for r in records}) == 1
    changes = differences(decoded["A"], decoded["B"])
    expected_paths = [f"/4/value/6/value/3/0/value/5/value/{i}/0/value/0/value" for i in range(2)]
    assert changes == [[expected_paths[0], 128, 129], [expected_paths[1], 129, 128]]
    assert changed_bits(cards["A"], cards["B"]) == [1677, 1703]
    proof = dict(status="actual_complete_native_roster_decode_and_exact_restoration",
                 input=str(source.name), input_sha256=sha(source.read_bytes()),
                 canonical_elf_sha256=sha(elf.read_bytes()),
                 patch_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
                 resource_parent_child_path="Roster3/7d473c17/80801954/4.6[3].0.5",
                 phases=rows, all_other_resource_headers_and_children_held=True,
                 companion_structure=companions[0], complete_native_A_B_changes=changes,
                 card_changed_bits=[1677, 1703],
                 complete_response_changed_bits=changed_bits(payloads["A"], payloads["B"]),
                 complete_A_equals_A2=True, all_ordinary_payloads_equal=True,
                 restore_equals_ordinary=True, source_sha256=records[0]["source_sha256"],
                 scope="Captured responses and native decode; receipt does not assert final draw ownership or visual interpretation.")
    output = Path(sys.argv[2])
    with output.open("x") as stream:
        json.dump(proof, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"output":str(output), "phases":rows, "changes":changes}, indent=2))


if __name__ == "__main__":
    main()
