#!/usr/bin/env python3
"""Independently join the three actual whole writes, native arrays and originals."""

import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import struct


def sha(data):
    return hashlib.sha256(data).hexdigest()


def decode(payload):
    assert len(payload) == 141
    assert struct.unpack_from(">IIQI", payload) == (1, 4, 0x400000001ABAD13F,
                                                    struct.unpack_from(">I", payload, 16)[0])
    assert payload[20] == 0 and struct.unpack_from(">I", payload, 21)[0] == 1
    token, key, length = struct.unpack_from(">IQI", payload, 25)
    assert (token, key, length) == (0xB5DF2907, 0x400000001ABAD13F, 100)
    body = payload[41:]
    bits = [(value >> (7 - bit)) & 1 for value in body for bit in range(8)]
    assert bits[:14] == [0] * 14 and bits[14:16] == [1, 0]
    values = []
    for index in range(256):
        offset = 16 + index * 3
        assert bits[offset] == 1
        values.append(bits[offset + 1] * 2 + bits[offset + 2])
    assert not any(bits[784:])  # Eleven omitted roots and five zero pad bits.
    return body, bytes(values)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    args = parser.parse_args()
    root = args.root
    evidence = root / "evidence"
    frames = [json.loads(line) for line in
              (evidence / "server/traces/decrypted_bap.jsonl").read_text().splitlines()]
    receipts = [json.loads(line) for line in
                (evidence / "server/offers248-control/receipts.jsonl").read_text().splitlines()]
    assert len(receipts) == 3
    connection = sqlite3.connect(f"file:{root / 'server/server.sqlite'}?mode=ro", uri=True)
    source = bytes.fromhex(connection.execute(
        "SELECT state_hex FROM account_offers WHERE account_id='pair-leader'").fetchone()[0])
    profile = connection.execute("SELECT progression_json FROM characters WHERE id=?",
                                 ("pair-leader:generated-destination:titan-light8",)).fetchone()[0]
    display = connection.execute("SELECT display_name FROM accounts WHERE id='pair-leader'").fetchone()[0]
    connection.close()
    expected_profile = "593d8841f82a093cf34c6d7595be2203b19a3b2dbdafb7fc6be4404f209c3c01"
    assert sha(profile.encode()) == expected_profile
    assert [source[i] for i in (1, 221, 231, 248)] == [2, 3, 2, 3]
    phases, actual_packets, bodies, native = [], [], [], []
    for phase, (receipt, native_name) in enumerate(zip(receipts,
            ("A009.json", "B-popup009.json", "A2-final009.json"))):
        result = receipt["result"]
        assert receipt["status"] == "written" and result["phase"] == phase
        assert result["whole_write_completed"] and not result["database_mutation"]
        assert result["source_profile_sha256"] == expected_profile
        assert result["source_offers_sha256"] == sha(source)
        matches = [frame for frame in frames if frame.get("payload_hex") == result["whole_payload_hex"]]
        assert len(matches) == 1
        frame = matches[0]
        assert frame["direction"] == "server_to_client" and frame["id"] == 0x7B
        assert frame["conn_index"] == 0 and frame["context"] == result["application_context"]
        payload = bytes.fromhex(frame["payload_hex"])
        assert sha(payload) == result["whole_payload_sha256"]
        body, values = decode(payload)
        expected = bytearray(source)
        expected[248] = 2 if phase == 1 else 3
        assert values == expected and body.hex() == result["body_hex"]
        sampled = json.loads((evidence / "native" / native_name).read_text())
        assert sampled["status"] == "stable_account_offer_snapshot"
        decoded = bytes.fromhex(sampled["decoded_offers_hex"])
        assert decoded == bytes((value - 1) % 256 for value in expected)
        assert (sampled["pid"], sampled["start_ticks"]) == (41, 169016428)
        descriptor = bytes.fromhex(sampled["promotion_manager_diagnostic_hex"])[0x98:0x9C].hex()
        if phase == 1:
            assert descriptor == "80a5e24e"
        phases.append({"phase": phase, "frame_order": frame["frame_order"],
                       "frame_ts": frame["frame_ts"], "context": frame["context"],
                       "sequence": result["resource_sequence"], "payload_sha256": sha(payload),
                       "body_sha256": sha(body), "wire248": values[248],
                       "native248": sampled["decoded_statuses"]["248"],
                       "native_path": "native/" + native_name,
                       "native_sha256": sha((evidence / "native" / native_name).read_bytes()),
                       "last_descriptor98": descriptor})
        actual_packets.append(frame)
        bodies.append(body)
        native.append(sampled)
    assert bodies[0] == bodies[2]
    differences = [bit for bit in range(800)
                   if (bodies[0][bit // 8] ^ bodies[1][bit // 8]) & (0x80 >> (bit % 8))]
    assert differences == [762]
    assert all(row["account_address"] == native[0]["account_address"]
               and row["account_header_hex"] == native[0]["account_header_hex"] for row in native)
    assert native[0]["decoded_offers_hex"] == native[2]["decoded_offers_hex"]
    lookup = [f for f in frames if f.get("id") == 0x17 and f.get("direction") == "client_to_server"]
    resolved = [f for f in frames if f.get("id") == 0x18 and f.get("direction") == "server_to_client"]
    assert len(lookup) == len(resolved) == 1
    assert display.encode() in bytes.fromhex(lookup[0]["payload_hex"])
    assert bytes.fromhex(resolved[0]["payload_hex"])[-8:] == bytes.fromhex("400000001abad13f")
    subscriptions = [f for f in frames if f.get("id") == 0xC and f.get("payload_hex")
                     in ("00400000001abad13f", "02400000001abad13f")]
    assert len(subscriptions) == 2
    originals = []
    for name in ("019-A-card.png", "021-A-settled.png", "023-B-promotion.png",
                 "028-A2-firewall-card.png", "030-A2-settled.png"):
        path = evidence / "originals" / name
        originals.append({"path": "originals/" + name, "sha256": sha(path.read_bytes()),
                          "bytes": path.stat().st_size, "mtime_unix": path.stat().st_mtime})
    closure = json.loads((evidence / "setup/closure009.json").read_text())
    assert closure["cache_lease_released_no_owned_native_writers"]
    packet_path = evidence / "selected-packets009.json"
    packet_path.write_text(json.dumps(actual_packets, indent=2) + "\n")
    proof = {"status": "actual_whole_wire_native_restoration_join_passed", "phases": phases,
             "schema": "808018c7 root14.1 /808047d8:256 optional2-bit values,bias1",
             "body_bytes": 100, "body_changed_bits_msb_first": differences,
             "all_other_255_wire_values_held": True, "all_other_255_native_bytes_held": True,
             "full_A2_body_and_native_array_restored": True,
             "source_offers_sha256": sha(source), "source_profile_sha256": expected_profile,
             "identity": {"lookup_frame": lookup[0]["frame_order"],
                          "lookup_query_matches_bound_db_display": True,
                          "query_not_exported": True, "resolved_frame": resolved[0]["frame_order"],
                          "account_key": "400000001abad13f", "character_key": "2000000021f35ec8",
                          "own_subscription_frames": [f["frame_order"] for f in subscriptions]},
             "originals": originals, "selected_packets_path": packet_path.name,
             "selected_packets_sha256": sha(packet_path.read_bytes()),
             "closure_path": "setup/closure009.json",
             "closure_sha256": sha((evidence / "setup/closure009.json").read_bytes()),
             "limits": ["No purchase, license authority, reward, or world-admission claim.",
                        "Other prerequisite satisfaction is grounded by the successful A and A2 ordinary selections; merged01b3 was not separately sampled.",
                        "Manager+98 retains the last descriptor after A2; full descriptor-manager restoration is not claimed.",
                        "Level-up overlay persists and small renderer artifacts are separate from this offer-panel result."]}
    output = evidence / "wire-native-proof009.json"
    output.write_text(json.dumps(proof, indent=2) + "\n")
    print(json.dumps({"proof": str(output), "sha256": sha(output.read_bytes()),
                      "frames": [p["frame_order"] for p in phases], "body_bits": differences}))


if __name__ == "__main__":
    main()
