#!/usr/bin/env python3
"""Independently decode the three closed native Channel trial responses."""

import hashlib
import json
import sys
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-native-dye-channel-roster-002"
PRIOR = ROOT / "evidence/cases/eq-native-dye-channel-roster-001"
sys.path[:0] = [str(ROOT.parent / "shared/tools"), str(PRIOR / "audit-tools")]
from collect_scalar_case import differences
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


Reader.u = Reader.uint
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
TARGET = "200000000ef35ec8"
EXPECTED = {
    "A": "55eee2a71b428392a5a1aad3b0183e0a20e3ea77fe1f60b829cde05a8c6effaf",
    "B": "bff44c4fccdba800e20ea640c9e5b6e88b56858775cc562337736d5cffc9b41c",
    "A2": "55eee2a71b428392a5a1aad3b0183e0a20e3ea77fe1f60b829cde05a8c6effaf",
}


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def generated_resource(payload):
    reader = Reader(payload)
    if reader.uint(16) != 200 or reader.uint(16) != 0x00ce or reader.uint(5) != 3:
        raise RuntimeError("successful original 00ce envelope required")
    count = reader.uint(16)
    body = bytes(reader.uint(8) for _ in range(count))
    if reader.uint(3) != 0:
        raise RuntimeError("nonzero envelope padding")
    return body


def main():
    elf = ElfImageClient(ELF, 0x10000)
    if digest(elf.data) != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c":
        raise RuntimeError("exact native ELF required")
    native = NativeSchemaReader(elf)
    phases = {}
    for phase in EXPECTED:
        folder = CASE / ("phase-" + phase)
        closure = json.loads((folder / "closure.json").read_text())
        trace = folder / "decrypted_bap.frozen.jsonl"
        frames = [json.loads(line) for line in trace.read_text().splitlines()]
        responses = [frame for frame in frames if frame.get("direction") == "server_to_client"
                     and frame.get("id") == 11 and frame.get("payload_hex", "").startswith("00c800ce")]
        if len(responses) != 1:
            raise RuntimeError("one original native roster response per phase required")
        frame = responses[0]
        records = []
        for parent, parent_key, sequence, flags, token, key, body in children(generated_resource(bytes.fromhex(frame["payload_hex"]))):
            schema = {0x7D473C17: 0x80801954, 0xA2AC2C74: 0x80801951}.get(token)
            if schema is None:
                raise RuntimeError("unexpected native roster child")
            reader = Reader(body)
            fields = native.read(reader, schema)
            records.append({"parent_type": parent, "parent_key": f"{parent_key:016x}",
                            "sequence": sequence, "flags": flags, "token": f"{token:08x}",
                            "key": f"{key:016x}", "body_bytes": len(body),
                            "body_sha256": digest(body), "body_hex": body.hex(),
                            "native_bits_consumed": reader.position, "native_fields": fields})
        card = next(row for row in records if row["key"] == TARGET)
        if card["body_sha256"] != EXPECTED[phase] or card["body_bytes"] != 950:
            raise RuntimeError("actual card differs from the independent phase oracle")
        equipment = card["native_fields"][4]["value"][6]["value"]
        chest = equipment[3][0]["value"]
        dyes = [[row[0]["value"][0]["value"] - 128,
                 row[0]["value"][1]["value"] - 32768] for row in chest[5]["value"]]
        expected_dyes = [[1, 3805], [0, 568], [2, 569]] if phase == "B" else [[0, 3805], [1, 568], [2, 569]]
        if dyes != expected_dyes + [[-1, -1]] * 3:
            raise RuntimeError("actual dye vector differs")
        account = next(row for row in records if row["token"] == "a2ac2c74")
        reader = Reader(bytes.fromhex(account["body_hex"]))
        if reader.uint(1) != 1 or reader.uint(64) != 0x4000000007BAD13F or reader.uint(1) != 1:
            raise RuntimeError("owned account header differs")
        keys = [f"{reader.uint(64):016x}" for _ in range(reader.uint(4))]
        if keys != [TARGET]:
            raise RuntimeError("the preview is not the sole owned target character")
        lines = (folder / "RPCS3.closed.log").read_text(errors="replace").splitlines()
        config = [line for line in lines if any(text in line for text in (
            "PPU Decoder:", "SPU Decoder:", "Renderer:", "Backend: Null", "Renderer initialized on device"))]
        ordinary = []
        for publication in frames:
            if publication.get("direction") != "server_to_client" or publication.get("id") != 123:
                continue
            for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(publication["payload_hex"])):
                ordinary.append({"frame_order": publication["frame_order"], "context": publication["context"],
                                 "parent_type": parent, "parent_key": f"{parent_key:016x}",
                                 "token": f"{token:08x}", "key": f"{key:016x}",
                                 "body_bytes": len(body), "body_sha256": digest(body)})
        phases[phase] = {"trace_sha256": digest(trace.read_bytes()), "trace_bytes": trace.stat().st_size,
                         "frame_order": frame["frame_order"], "context": frame["context"],
                         "conn_index": frame["conn_index"], "frame_ts": frame["frame_ts"],
                         "children": records, "actual_dyes": dyes,
                         "chest_key": f"{chest[0]['value']:016x}", "raw_kind": chest[1]["value"],
                         "arrangement": chest[3]["value"] - 32768,
                         "shader_record": equipment[13][0]["value"], "character_keys": keys,
                         "ordinary_resource_publications": ordinary,
                         "closure": closure, "configuration_lines": config}
    comparisons = []
    for before, after in (("A", "B"), ("B", "A2"), ("A", "A2")):
        changes = []
        for old in phases[before]["children"]:
            new = next(row for row in phases[after]["children"]
                       if row["token"] == old["token"] and row["key"] == old["key"])
            if old["body_hex"] != new["body_hex"]:
                changes.append({"token": old["token"], "key": old["key"],
                                "native_changes": differences(old["native_fields"], new["native_fields"]),
                                "changed_bits": [bit for bit in range(len(bytes.fromhex(old["body_hex"])) * 8)
                                                 if ((bytes.fromhex(old["body_hex"])[bit // 8] ^ bytes.fromhex(new["body_hex"])[bit // 8]) >> (7 - bit % 8)) & 1]})
        if before == "A" and after == "A2":
            if changes:
                raise RuntimeError("full native roster children did not restore")
        else:
            sign = (128, 129) if before == "A" else (129, 128)
            expected_changes = [
                {"path": "/4/value/6/value/3/0/value/5/value/0/0/value/0/value", "before": sign[0], "after": sign[1]},
                {"path": "/4/value/6/value/3/0/value/5/value/1/0/value/0/value", "before": sign[1], "after": sign[0]},
            ]
            if len(changes) != 1 or changes[0]["native_changes"] != expected_changes or changes[0]["changed_bits"] != [1677, 1703]:
                raise RuntimeError("unexpected original native differences")
        comparisons.append({"before": before, "after": after, "changed_children": changes})
    ordinary_signatures = {
        phase: [{key: row[key] for key in ("parent_type", "parent_key", "token", "key", "body_bytes", "body_sha256")}
                for row in value["ordinary_resource_publications"]]
        for phase, value in phases.items()
    }
    if not ordinary_signatures["A"] == ordinary_signatures["B"] == ordinary_signatures["A2"]:
        raise RuntimeError("ordinary resource publication signatures differ; qualify before claiming held input")
    result = {"status": "Original responses independently decoded; sole two Channel leaves change and all native roster children restore.",
              "native_elf_sha256": digest(elf.data), "phases": phases, "comparisons": comparisons,
              "all_ordinary_resource_publication_signatures_equal": True,
              "limitation": "Native scalar isolation and original screenshots establish the scoped trial. No final global material-region label or untested consumer is inferred."}
    with (CASE / "native-independent-evidence.json").open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"status": result["status"], "comparisons": comparisons,
                      "phases": {key: {name: value[name] for name in ("frame_order", "trace_sha256", "actual_dyes", "chest_key")} for key, value in phases.items()}}, indent=2))


if __name__ == "__main__":
    main()
