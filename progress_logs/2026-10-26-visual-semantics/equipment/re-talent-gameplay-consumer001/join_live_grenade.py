"""Decode original full target publications; no serving or native mutation."""

import hashlib
import json
import argparse
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from check_grenade_outputs import differences

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--final", action="store_true")
    args = parser.parse_args()
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    Reader.u = Reader.uint
    trace = (CASE / "traces/decrypted_bap.jsonl").read_bytes()
    trace = trace[:trace.rfind(b"\n") + 1]
    bodies, fields, rows = {}, {}, []
    for line in trace.splitlines():
        frame = json.loads(line)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            family = None
            if token == 0x0EB6AC38 and key == 0x60000019D42416A9 and len(body) == 155:
                family, schema = "item", 0x80801732
            elif token == 0x30D274D2 and key == 0x200000000EF35EC8 and len(body) >= 1500:
                family, schema = "world", 0x808017FD
            if family is None:
                continue
            reader = Reader(body)
            decoded = native.read(reader, schema)
            padding = len(body) * 8 - reader.position
            assert 0 <= padding < 8 and reader.uint(padding) == 0
            digest = hashlib.sha256(body).hexdigest()
            bodies[digest], fields[digest] = body, decoded
            if family == "item":
                selector = decoded[4]["value"][1]["value"][0][0]["value"][0]["value"][0][0]["value"] - 128
            else:
                selector = decoded[3]["value"][4]["value"][0][0]["value"][0]["value"] - 128
            rows.append({"family": family, "frame_order": frame["frame_order"], "frame_ts": frame["frame_ts"],
                         "context": frame["context"], "parent_type": parent_type, "parent_key": f"{parent_key:016x}",
                         "sequence": sequence, "flags": flags, "key": f"{key:016x}", "token": f"{token:08x}",
                         "body_bytes": len(body), "body_sha256": digest, "selector": selector,
                         "native_bits": len(body) * 8 - padding})
    output = CASE / ("original-native-join-final" if args.final else "original-native-join")
    output.mkdir(exist_ok=False)
    for digest, body in bodies.items():
        with (output / (digest + ".body.bin")).open("xb") as stream:
            stream.write(body)
        with (output / (digest + ".native.json")).open("x") as stream:
            json.dump(fields[digest], stream)
            stream.write("\n")
    source = json.loads((CASE / "source-hashes.json").read_text())
    result = {"trace_prefix_sha256": hashlib.sha256(trace).hexdigest(), "trace_prefix_bytes": len(trace),
              "rows": rows, "controls": {}}
    for family, cases in (("item", ("G01-item-A", "G02-item-B", "G03-item-A-restore")),
                          ("world", ("G04-world-A", "G05-world-B", "G06-world-A2"))):
        receipts = [json.loads((CASE / (case + "-receipt.json")).read_text()) for case in cases]
        hashes = [receipt["result"]["after_body_sha256"] for receipt in receipts]
        assert all(digest in bodies for digest in hashes)
        assert bodies[hashes[0]] == bodies[hashes[2]]
        assert hashes[0] == source["originals"][family]["body_sha256"]
        delta = differences(fields[hashes[0]], fields[hashes[1]])
        assert len(delta) == 1
        expected = (143, 144) if family == "item" else (160, 151)
        assert (delta[0]["before"], delta[0]["after"]) == expected
        result["controls"][family] = {"case_ids": cases, "body_sha256": hashes,
            "sole_native_difference": delta, "complete_A2_equals_A_and_ordinary_source": True,
            "original_rows": [[row for row in rows if row["body_sha256"] == digest] for digest in hashes]}
    with (output / "receipt.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"native_full_rows": len(rows), "distinct_bodies": len(bodies),
                      "controls": {name: control["sole_native_difference"] for name, control in result["controls"].items()}}, indent=2))


if __name__ == "__main__":
    main()
