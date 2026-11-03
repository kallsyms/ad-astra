#!/usr/bin/env python3
"""Bind fresh C03/C15 and complete native item/reference admissions, read-only."""

import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source/tools")
from analyze_bap7b_capture import parse_bap7b_payload
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits, authority


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-position-008"
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/P01-position-008")
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
EXPECTED = {
    0x6316D81551565B54: (32975, 56, "b652e606c0866e42ef8e2527cb350f11613c65714aeecae6d75948b69ac28d1d"),
    0x671DEA8394B0ABBE: (34791, 105, "a992e6f3f1b4d5fb604aeab602110226ec99ea870f7d3573ad71af235e5e3d0b"),
}


def padding(bits):
    remaining = len(bits.data) * 8 - bits.pos
    assert 0 <= remaining < 8 and (not remaining or bits.u(remaining) == 0), "Native schema did not consume complete body"


def main():
    context = json.loads((BASE / "initial-context.json").read_text())
    assert context["catalog"] == "restoration" and context["character_key"] == "2000000011f35ec8"
    assert context["current"]["Index"] == 56 and context["epoch"] == 0
    raw = (EVIDENCE.parent / "traces-waypoint-position-008/decrypted_bap.jsonl").read_bytes()
    raw = raw[:raw.rfind(b"\n") + 1]
    prefix = EVIDENCE / "position-admission-prefix008.jsonl"
    with prefix.open("xb") as stream:
        stream.write(raw)
    elf_sha = hashlib.sha256(ELF.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    connections = {}
    ordinal = -1
    for line in raw.splitlines():
        row = json.loads(line)
        if row.get("kind") == "bap_connection":
            ordinal += 1
            connections[row.get("conn_index", ordinal)] = row["client"]
    logs = subprocess.check_output(["docker", "logs", "d1-visual-semantics-presentation-20261026-waypointposition008-server"],
                                   stderr=subprocess.STDOUT, text=True)
    clients = set(re.findall(r"session_id=" + re.escape(context["session_id"]) + r".*?remote=([^\s]+)", logs))
    assert len(clients) == 1
    candidates = [connection for connection, client in connections.items() if client in clients]
    assert len(candidates) == 1
    activity_connection = candidates[0]
    joined, current, epoch = None, None, None
    items, references = {}, {}
    for connection, row in frames(prefix):
        payload = bytes.fromhex(row["payload_hex"])
        if connection == activity_connection and len(payload) >= 21:
            kind = int.from_bytes(payload[9:13], "big")
            if row["id"] == 8 and kind == 3:
                bits = Bits(payload[21:])
                fields = native.read(bits, 0x80800E98)
                padding(bits)
                identity = fields[2]["value"]
                assert identity[2]["value"] == 0x400000000ABAD13F and identity[3]["value"] == 0x2000000011F35EC8
                joined = {"hardware_sha256": hashlib.sha256(bytes(entry[0]["value"] for entry in identity[0]["value"])).hexdigest(), "frame": row["frame_order"], "account_key_hex": "400000000abad13f", "character_key_hex": "2000000011f35ec8"}
            elif row["id"] == 8 and kind == 0x15:
                decoded = authority(payload[21:], allow_unparsed_tail=True).get("current", {})
                if decoded.get("index", -1) >= 0:
                    current = {"frame": row["frame_order"], "value": {key: value for key, value in decoded.items() if key != "peer"}}
            elif row["id"] == 9 and kind == 5:
                parsed = sensor_records(payload[17:])
                if any((record["key"], record["variant"], record["index"]) == ("4786c0e0", 15, 0) for record in parsed["records"]):
                    epoch = {"frame": row["frame_order"], "epoch": parsed["epoch"]}
        if row["id"] != 123 or row["direction"] != "server_to_client":
            continue
        for parent in parse_bap7b_payload(row, payload):
            if parent.parent_key != 0x400000000ABAD13F:
                continue
            for child in parent.children:
                if child.token == 0x0EB6AC38 and child.key in EXPECTED:
                    digest = hashlib.sha256(child.payload).hexdigest()
                    assert digest == EXPECTED[child.key][2]
                    items[child.key] = {"frame": row["frame_order"], "connection": connection, "context": row["context"],
                                        "parent_type": parent.parent_type, "key_hex": f"{child.key:016x}", "body_sha256": digest}
                if child.token != 0xEB4B8439 or child.key != 0x2000000011F35EC8:
                    continue
                bits = Bits(child.payload)
                fields = native.read(bits, 0x80801714)  # 80801743 is a wire-transparent wrapper.
                padding(bits)
                if not fields[3]["present"] or not fields[3]["value"][1]["present"]:
                    continue  # An equipped-key sibling delta is a separate update.
                slots = fields[3]["value"][1]["value"]
                for key, (kind, slot, _) in EXPECTED.items():
                    wrapper = slots[slot][0]
                    if not wrapper["present"]:
                        continue  # An unrelated selected-slot delta retains this slot.
                    entry = wrapper["value"]
                    if not entry[0]["present"] or not entry[1]["present"]:
                        continue  # Only a complete kind/key pair qualifies admission.
                    assert entry[0]["present"] and entry[1]["present"] and entry[0]["value"] == kind and entry[1]["value"] == key
                    references[key] = {"frame": row["frame_order"], "connection": connection, "context": row["context"],
                                       "slot": slot, "key_hex": f"{key:016x}", "kind": kind,
                                       "body_sha256": hashlib.sha256(child.payload).hexdigest(), "bits_consumed": bits.pos}
    expected_current = {key.lower(): value for key, value in context["current"].items()}
    assert joined and current and current["value"] == expected_current and epoch and epoch["epoch"] == context["epoch"]
    assert set(items) == set(references) == set(EXPECTED)
    report = {"checks_passed": True, "expected_session_id": context["session_id"], "current": context["current"],
              "hardware_sha256": joined["hardware_sha256"], "epoch": context["epoch"], "occurrence": context["occurrence"], "generation": context["generation"],
              "prefix": str(prefix), "prefix_sha256": hashlib.sha256(raw).hexdigest(), "native_elf_sha256": elf_sha,
              "activity_connection": activity_connection, "join": joined, "current_C15": current, "scoreboard_epoch": epoch,
              "item_admissions": list(items.values()), "selected_references": list(references.values()),
              "limit": "Read-only admission and exact item-body/reference joins, not visible Rewards acceptance."}
    for destination in (BASE / "native-admission.json", EVIDENCE / "position-native-admission008.json"):
        with destination.open("x") as stream:
            stream.write(json.dumps(report, indent=2) + "\n")
    print(json.dumps(report))


if __name__ == "__main__":
    main()
