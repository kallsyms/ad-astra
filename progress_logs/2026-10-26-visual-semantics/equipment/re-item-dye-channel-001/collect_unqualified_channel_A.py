#!/usr/bin/env python3
"""Read closed original A, its identity and the accepted white reference."""

import hashlib
import json
import sys
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-native-dye-channel-roster-001"
PHASE = CASE / "phase-A"
sys.path[:0] = [str(ROOT.parent / "shared/tools"), str(CASE / "audit-tools")]
from collect_scalar_case import differences
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


Reader.u = Reader.uint
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def generated_resource(payload):
    reader = Reader(payload)
    if reader.uint(16) != 200 or reader.uint(16) != 0x00ce or reader.uint(5) != 3:
        raise RuntimeError("actual successful native roster envelope required")
    count = reader.uint(16)
    body = bytes(reader.uint(8) for _ in range(count))
    if reader.uint(3) != 0:
        raise RuntimeError("native roster envelope has nonzero padding")
    return body


def main():
    trace = PHASE / "decrypted_bap.frozen.jsonl"
    frames = [json.loads(line) for line in trace.read_text().splitlines()]
    elf = ElfImageClient(ELF, 0x10000)
    if digest(elf.data) != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c":
        raise RuntimeError("exact native ELF required")
    native = NativeSchemaReader(elf)
    responses = []
    for frame in frames:
        if frame.get("direction") != "server_to_client" or frame.get("id") != 11:
            continue
        payload = bytes.fromhex(frame["payload_hex"])
        if not payload.startswith(bytes.fromhex("00c800ce")):
            continue
        records = []
        for parent_type, parent_key, sequence, flags, token, key, body in children(generated_resource(payload)):
            schema = 0x80801954 if token == 0x7D473C17 else 0x80801951 if token == 0xA2AC2C74 else None
            if schema is None:
                raise RuntimeError("unexpected native roster child")
            reader = Reader(body)
            fields = native.read(reader, schema)
            records.append({"parent_type": parent_type, "parent_key": f"{parent_key:016x}",
                            "sequence": sequence, "flags": flags, "token": f"{token:08x}",
                            "key": f"{key:016x}", "body_bytes": len(body),
                            "body_sha256": digest(body), "body_hex": body.hex(),
                            "native_bits_consumed": reader.position, "native_fields": fields})
        responses.append({"frame_order": frame["frame_order"], "context": frame["context"],
                          "conn_index": frame["conn_index"], "frame_ts": frame["frame_ts"],
                          "payload_sha256": digest(payload), "children": records})
    if len(responses) != 1 or responses[0]["conn_index"] != 0:
        raise RuntimeError("exactly one original roster response required")
    response = responses[0]
    card = next(row for row in response["children"] if row["key"] == "200000000ef35ec8")
    if card["body_sha256"] != "a1e51f938a2a2e8f6519ceb497eb2cca62917ac435cec6f8d4c60566b439c5c1":
        raise RuntimeError("actual prepared A card differs")
    equipment = card["native_fields"][4]["value"][6]["value"]
    chest = equipment[3][0]["value"]
    pairs = chest[5]["value"]
    dyes = [[row[0]["value"][0]["value"] - 128,
             row[0]["value"][1]["value"] - 32768] for row in pairs]
    if dyes != [[0, 3805], [1, 567], [2, 569], [-1, -1], [-1, -1], [-1, -1]]:
        raise RuntimeError("actual prepared dye vector differs")
    account_row = next(row for row in response["children"] if row["token"] == "a2ac2c74")
    reader = Reader(bytes.fromhex(account_row["body_hex"]))
    if reader.uint(1) != 1 or reader.uint(64) != 0x4000000007BAD13F or reader.uint(1) != 1:
        raise RuntimeError("owned native roster account header differs")
    keys = [f"{reader.uint(64):016x}" for _ in range(reader.uint(4))]
    if keys != ["200000000ef35ec8"]:
        raise RuntimeError("the hovered roster is not the sole owned target character")
    reference = json.loads((CASE / "accepted-white-reference.json").read_text())
    comparison = []
    for row in response["children"]:
        old = next(entry for entry in reference["children"] if entry["token"] == row["token"] and entry["key"] == row["key"])
        old_body = bytes.fromhex(old["body_hex"])
        old_fields = native.read(Reader(old_body), 0x80801954 if row["token"] == "7d473c17" else 0x80801951)
        comparison.append({"token": row["token"], "key": row["key"],
                           "reference_body_sha256": old["body_sha256"], "actual_body_sha256": row["body_sha256"],
                           "full_body_equal": old_body == bytes.fromhex(row["body_hex"]),
                           "native_changes": differences(old_fields, row["native_fields"])})
    changed = [item for item in comparison if not item["full_body_equal"]]
    expected = [{"path": "/4/value/6/value/3/0/value/5/value/1/0/value/1/value", "before": 33336, "after": 33335}]
    if len(changed) != 1 or changed[0]["native_changes"] != expected:
        raise RuntimeError("accepted white card comparison has unexpected differences")
    journal = [json.loads(line) for line in (CASE / "private-journal.closed.jsonl").read_text().splitlines()]
    if journal[-1]["response_context"] != response["context"] or journal[-1]["returned_card_sha256"] != card["body_sha256"]:
        raise RuntimeError("actual trace and successful whole-write receipt differ")
    shader = equipment[13][0]["value"]
    shots = []
    for relative in ("client/911-channel-A-Titan-hover/002-wait.png",
                     "cases/eq-native-dye-channel-roster-001/phase-A/wait-material-settle/001-wait.png"):
        path = ROOT / "evidence" / relative
        shots.append({"path": relative, "sha256": digest(path.read_bytes()),
                      "bytes": path.stat().st_size, "mtime_epoch": path.stat().st_mtime,
                      "observation": "Clean armed Titan roster preview; upper chest plate remains dark."})
    native_log = (PHASE / "RPCS3.closed.log").read_text(errors="replace").splitlines()
    configuration = [line for line in native_log if "PPU Decoder:" in line or "SPU Decoder:" in line
                     or "Renderer:" in line or "Backend: Null" in line or "Renderer initialized on device" in line]
    record = {
        "status": "A response qualified, but the required white upper-plate sensitivity gate is absent. B/A2 not run; no Channel permutation effect result.",
        "trace": {"path": trace.name, "sha256": digest(trace.read_bytes()), "bytes": trace.stat().st_size},
        "response": response, "actual_chest_key": f"{chest[0]['value']:016x}",
        "actual_chest_raw_kind": chest[1]["value"], "actual_chest_arrangement": chest[3]["value"] - 32768,
        "actual_six_dye_pairs": dyes, "actual_shader_record": shader,
        "native_roster_character_keys": keys,
        "preview_binding": "The native account roster contains only this target key. Its sole tile is Titan, Exo Male, level 20 / Light 1; the original hover shows Select Character / Log In and its armed preview. No Log In or selected-player request was sent. No memory-level renderer-object identity is claimed.",
        "accepted_white_reference": reference, "all_roster_children_comparison": comparison,
        "known_native_difference_from_accepted_white": "Only the second chest palette Color changes from 568 to 567. All Channel values, chest key/kind/arrangement, shader record, appearance, other gear and all account/other card bytes match. This is a cross-run association, not a controlled causal attribution to that palette.",
        "configuration_lines": configuration, "screenshots": shots,
        "limit": "The exact native lookup domain was accepted, but the diagnostic prepared A did not retain known white upper-plate sensitivity. The unexplained final material binding remains unresolved. Do not infer Channel semantics, a role-byte cause, shader precedence or a disproved field from this A-only outcome.",
    }
    with (PHASE / "native-A-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2)+"\n")
    closure = {"native_response_qualified": True, "qualified_white_upper_plate": False,
               "frame_order": response["frame_order"], "conn_index": response["conn_index"],
               "body_sha256": card["body_sha256"], "measured_permutation_sent": False,
               "all_roster_children_reference_comparison": comparison}
    with (PHASE / "closure.json").open("x") as stream:
        stream.write(json.dumps(closure, indent=2)+"\n")
    print(json.dumps({"closure": closure, "trace": record["trace"], "actual_dyes": dyes,
                      "chest_key": record["actual_chest_key"], "shader_held": True}, indent=2))


if __name__ == "__main__":
    main()
