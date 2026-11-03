"""Select the closed ClanTag trial's account and F16 packets, excluding auth."""

import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_bap7b_capture import parse_bap7b_payload
from analyze_story_sensors import sensor_records


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-clan-tag047/evidence")
rows = [json.loads(line) for line in (ROOT / "server/traces/decrypted_bap.jsonl").read_text().splitlines()]
examples = json.loads((ROOT / "setup/actual-builder014.json").read_text())
receipts = [json.loads(line) for line in (ROOT / "server/probe-receipts.jsonl").read_text().splitlines()]
selected = []
companions = {}

for leg, mode in (("A", "control"), ("B", "treatment"), ("A2", "control")):
    prepared = json.loads((ROOT / f"prepared-{leg}047.json").read_text())
    cutoff = prepared["native_before"]["started_unix"]
    for parent_type in (2, 0):
        candidates = []
        for row in rows:
            if row.get("direction") != "server_to_client" or row.get("id") != 0x7B or row.get("frame_ts", 0) > cutoff:
                continue
            for parent in parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
                if parent.parent_type == parent_type and parent.parent_key == 0x4000000007BAD13F and parent.flags & 1:
                    candidates.append((row, parent))
        row, parent = max(candidates, key=lambda candidate: candidate[0]["frame_ts"])
        expected = next(example for example in examples if example["mode"] == mode and example["parent"] == parent_type)
        assert len(parent.children) == 2
        links, companion = parent.children
        assert links.payload.hex() == expected["link_hex"]
        companions[leg, parent_type] = companion.payload
        selected.append(dict(
            leg=leg, kind="account_links", parent_type=parent_type,
            schema=f"{0x808018B7 if parent_type == 2 else 0x80801921:08x}",
            companion_schema=f"{0x80801810 if parent_type == 2 else 0x808017FD:08x}",
            frame_metadata={key: row.get(key) for key in ("conn_index", "frame_order", "frame_ts", "context")},
            packet_hex=row["payload_hex"], link_hex=links.payload.hex(),
            companion_hex=companion.payload.hex(),
            companion_sha256=hashlib.sha256(companion.payload).hexdigest(),
            expected_actual_builder_link_match=True,
        ))

assert companions["A", 2] == companions["B", 2]
assert companions["A", 0] == companions["B", 0] == companions["A2", 0]

for leg, prefix in (("A", "ID-CLAN047-"), ("B", "ID-CLAN047-B-"), ("A2", "ID-CLAN047-A2-")):
    for step in ("setup-playing3", "eligible9", "restore-playing3", "cleanup-original"):
        receipt = next(value for value in receipts if value.get("case_id") == prefix + step and value.get("status") == "written")
        stamp = receipt["started_unix_milli"] / 1000
        finished = receipt["finished_unix_milli"] / 1000
        matches = []
        for row in rows:
            if row.get("direction") != "server_to_client" or row.get("id") != 9 or not stamp <= row.get("frame_ts", 0) <= finished + 0.02:
                continue
            payload = bytes.fromhex(row["payload_hex"])
            if int.from_bytes(payload[9:13], "big") != 5:
                continue
            assert len(payload) == 17 + int.from_bytes(payload[13:17], "big")
            stream = sensor_records(payload[17:], True)
            records = stream["records"]
            if len(records) == 2 and [(record["key"], record["variant"], record["index"]) for record in records] == [("4786c0e0", 16, 3), ("4786c0e0", 15, 0)]:
                assert stream["sequence"] >= receipt["result"]["sensor_sequence"]
                matches.append((row, stream))
        assert len(matches) == 1, (leg, step, len(matches))
        row, stream = matches[0]
        selected.append(dict(
            leg=leg, kind="lifetime", step=step, schema="808008a3", receipt=receipt,
            frame_metadata={key: row.get(key) for key in ("conn_index", "frame_order", "frame_ts", "context")},
            packet_hex=row["payload_hex"], stream=stream,
        ))

assert len(selected) == 18
(ROOT / "setup/selected-wire017.json").write_text(json.dumps(selected, indent=2) + "\n")
print(json.dumps(dict(selected_packets=len(selected), auth_packets_exported=0,
                     A_B_companions_equal=True, all_world_companions_equal=True,
                     compact_A2_companion_equal=companions["A", 2] == companions["A2", 2])))
