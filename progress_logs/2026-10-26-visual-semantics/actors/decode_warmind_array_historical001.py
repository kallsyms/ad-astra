#!/usr/bin/env python3
"""Rejoin three retained Array feedback batches to their original closed trace."""
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


ROOT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "historical-warmind-array001"
TRACE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/"
             "local-archive/inactive-run-media/story-warmind-normal-20261010/"
             "warmind-complete-prefix.trace.jsonl")
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/"
           "re-source/EBOOT.1.24.ca.elf")
CATALOG = OUT / "schema-map-catalog.json"
EXPECTED = {
    14349: "d1e4ad6424d5c46b5bee3aee072fb0af8f97a946acd07d5f014ff5355eec823d",
    22243: "1264b558fa7b0869f5567f7443d7884032ea2dd4fc501e7615bebfffa817f90c",
    23097: "94e51ae23f5781466a1efe2e1091278e38b61532e037c8fc7a79629d13b15d7b",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def collect_schemas(value, result):
    if isinstance(value, dict):
        if value.get("sense_schema"):
            family = value["variant"]
            schema = int(value["sense_schema"], 16)
            assert family not in result or result[family] == schema
            result[family] = schema
        for child in value.values():
            collect_schemas(child, result)
    elif isinstance(value, list):
        for child in value:
            collect_schemas(child, result)


def main():
    assert not (OUT / "native-target-decode.json").exists()
    trace_bytes = TRACE.read_bytes()
    assert sha(trace_bytes) == "5c85b79dd7ece163c1ce5ff7b89e644de7bf761d6cfd455c3598992cdf453d19"
    assert sha(ELF.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    schemas = {}
    collect_schemas(json.loads(CATALOG.read_text()), schemas)
    assert schemas[4] == 0x80800387
    reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    originals, decoded = [], []
    for line in trace_bytes.splitlines():
        frame = json.loads(line)
        if frame.get("kind") != "bap_frame" or frame.get("frame_order") not in EXPECTED:
            continue
        assert frame["direction"] == "client_to_server" and frame["id"] == 8
        packet = bytes.fromhex(frame["payload_hex"])
        assert len(packet) == 21 + int.from_bytes(packet[13:17], "big")
        assert int.from_bytes(packet[9:13], "big") == 6
        body = packet[21:]
        assert sha(body) == EXPECTED[frame["frame_order"]]
        bits = Bits(body)
        prefix, records, target = bits.u(10), [], None
        while bits.u(1):
            key, family, index = bits.u(32), bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1)
            start = bits.pos
            fields = reader.read(bits, schemas[family])
            sequence = bits.u(32)
            records.append(dict(key=f"{key:08x}", family=family, index=index,
                                sequence=sequence, schema=f"{schemas[family]:08x}",
                                schema_bits=bits.pos - start - 32))
            if (key, family, index) == (0x85639451, 4, 48):
                assert target is None
                values = {field["offset"]: field for field in fields}
                assert values["0"]["present"] and values["4"]["present"]
                target = dict(fields=fields, sequence=sequence,
                              generation=values["0"]["value"] - 0x80000000,
                              has_live_entity=bool(values["4"]["value"]))
        padding = len(body) * 8 - bits.pos
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        assert target is not None
        originals.append(frame)
        decoded.append(dict(frame=frame["frame_order"], time=frame["frame_ts"],
                            connection=frame["conn_index"], body_bytes=len(body),
                            body_sha256=sha(body), body_hex=body.hex(),
                            prefix=prefix, padding=padding, complete_records=records,
                            target=target))
    assert len(originals) == len(decoded) == 3
    for name, value in [("original-c06-frames.json", originals),
                        ("native-target-decode.json", dict(
                            trace=str(TRACE), trace_sha256=sha(trace_bytes),
                            ELF_sha256=sha(ELF.read_bytes()),
                            catalog_sha256=sha(CATALOG.read_bytes()),
                            schema="80800387", key="85639451:4:48", batches=decoded,
                            limit="Observed client feedback; no authority writes or whole-entity disappearance claim."))]:
        with (OUT / name).open("x") as output:
            json.dump(value, output, indent=2)
            output.write("\n")
    print(json.dumps([dict(frame=row["frame"], sequence=row["target"]["sequence"],
                           generation=row["target"]["generation"],
                           has_live_entity=row["target"]["has_live_entity"])
                      for row in decoded]))


if __name__ == "__main__":
    main()
