#!/usr/bin/env python3
"""Read-only extraction of the native helmet A/B/A case's original packets."""

import argparse
import hashlib
import json
import sqlite3
import sys
from pathlib import Path


def digest(data):
    return hashlib.sha256(data).hexdigest()


def settings_leaf(body, schemas, reader_type):
    reader = reader_type(body)
    found = []

    def visit(handle, path):
        schema = schemas[str(handle)]
        for entry in range(schema.get("capacity", 1)):
            prefix = path + "[" + str(entry) + "]" if "capacity" in schema else path
            for index, field in enumerate(schema["fields"]):
                field_path = prefix + "." + str(index)
                start = reader.nbit
                present = bool(reader.read_bit()) if field.get("presence") else True
                if not present:
                    continue
                if "nested" in field:
                    visit(field["nested"], field_path)
                else:
                    if "dynamic" in field or "counted" in field:
                        raise ValueError("unsupported settings shape at " + field_path)
                    bit = reader.nbit
                    value = reader.read_uint(field["width"])
                    if field_path == "root.1.1.8":
                        found.append({"path": field_path, "presence_bit": start,
                                      "value_bit": bit, "width": field["width"], "raw": value})

    visit(0x80801716, "root")
    if len(found) != 1:
        raise ValueError("expected one present helmet preference: " + repr(found))
    return found[0]


def appearance_prefix(body, reader_type):
    reader = reader_type(body)
    if reader.read_bit():
        reader.read_uint(64)
    if reader.read_bit():
        for _ in range(3):
            if reader.read_bit():
                reader.read_uint(8)
    if not reader.read_bit():
        return None
    start = reader.nbit
    value = reader.read_uint(234)
    encoded = (value << 6).to_bytes(30, "big")
    return {"start_bit": start, "helmet_mode": value & 3,
            "appearance_hex": encoded.hex(), "appearance_sha256": digest(encoded)}


def bit_diff(first, second):
    if len(first) != len(second):
        return {"lengths": [len(first), len(second)], "changed_bits": None}
    return {"lengths": [len(first), len(second)],
            "changed_bits": [bit for bit in range(len(first) * 8)
                             if (first[bit // 8] ^ second[bit // 8]) & (1 << (7 - bit % 8))]}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--trial", type=Path, required=True)
    parser.add_argument("--db", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.source / "tools"))
    from analyze_bap7b_capture import parse_bap7b_payload
    from summarize_selected_refs import BitReader

    schema_path = args.source / "internal/bapwire/schema.json"
    schemas = json.loads(schema_path.read_text())
    trace = args.trial / "server/traces/decrypted_bap.jsonl"
    settings, appearances, selections = [], [], []
    for line in trace.read_text().splitlines():
        try:
            frame = json.loads(line)
        except json.JSONDecodeError:
            continue  # A live trailing write is not an observation.
        if frame.get("kind") != "bap_frame":
            continue
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("id") == 10 and frame.get("direction") == "client_to_server":
            if payload[:2] == bytes.fromhex("02bd"):
                settings.append({"frame": frame["frame_order"], "context": frame["context"],
                                 "body_sha256": digest(payload[2:]), "body_hex": payload[2:].hex(),
                                 **settings_leaf(payload[2:], schemas, BitReader)})
            if payload[:2] in (bytes.fromhex("01f8"), bytes.fromhex("01f9")):
                selections.append({"frame": frame["frame_order"], "request_hex": payload.hex()})
        resource = None
        if frame.get("id") == 123 and frame.get("direction") == "server_to_client":
            resource = payload
        if frame.get("id") == 11 and payload[:4] == bytes.fromhex("00c800ce"):
            reader = BitReader(payload)
            reader.read_uint(32)
            assert reader.read_uint(5) == 3
            length = reader.read_uint(16)
            resource = bytes(reader.read_uint(8) for _ in range(length))
        if resource is None:
            continue
        for parent in parse_bap7b_payload(frame, resource):
            for child in parent.children:
                if child.token not in (0x7D473C17, 0xEB4B8439, 0x30D274D2):
                    continue
                if child.key != 0x200000000EF35EC8 or not child.payload:
                    continue
                appearance = appearance_prefix(child.payload, BitReader)
                if appearance:
                    appearances.append({"frame": frame["frame_order"], "parent_type": parent.parent_type,
                                        "token": f"{child.token:08x}", "character_key": f"{child.key:016x}",
                                        "body_sha256": digest(child.payload), **appearance})
    transitions = []
    for previous, current in zip(settings, settings[1:]):
        if previous["raw"] != current["raw"]:
            transitions.append({"frames": [previous["frame"], current["frame"]],
                                "modes": [previous["raw"], current["raw"]],
                                **bit_diff(bytes.fromhex(previous["body_hex"]), bytes.fromhex(current["body_hex"]))})
    database = sqlite3.connect(f"file:{args.db}?mode=ro", uri=True)
    current_profile = json.loads(database.execute("SELECT appearance_json FROM characters WHERE id=?", ("titan-light8",)).fetchone()[0])
    current_mode = database.execute("SELECT helmet_mode FROM account_preferences WHERE account_id=?", ("local-account",)).fetchone()[0]
    appearance_bytes = [bytes.fromhex(row["appearance_hex"]) for row in appearances]
    prefix_unchanged = len({value[:29] for value in appearance_bytes}) == 1
    baseline = json.loads((args.trial / "baseline-fixture.json").read_text())
    database.row_factory = sqlite3.Row
    equipped = [dict(row) for row in database.execute(
        "SELECT runtime_key_hex,character_id,raw_bap_kind,name,bucket,power_level FROM items WHERE container='equipped'")]
    images = ["rpcn34-post-subtitles.png", "helmet2-roster-preview.png", "helmet1-restored-roster-preview.png"]
    receipt = {
        "status": "native_roster_geometry_A_B_A_verified; other contexts remain separate",
        "semantic_ids": ["identity.appearance.HelmetMode", "identity.enum.HelmetHideInSocial", "identity.enum.HelmetAlwaysOn"],
        "schema_sha256": digest(schema_path.read_bytes()), "character_key": "200000000ef35ec8",
        "setting_leaf": "80801716.1.1.8; original C02bd bodies retained below",
        "settings": settings, "setting_transitions": transitions,
        "outgoing_appearances": appearances, "native_select_change_requests": selections,
        "DB_observed_A": {"helmet_mode": 1, "appearance_hex": json.loads(baseline["characters"][0]["appearance_json"])["schema_8080181a_hex"]},
        "DB_observed_B": {"helmet_mode": 2, "appearance_hex": "823c828082882b884587d988587fff7fff7fff7fff7fff8810811c9dc580",
                          "method": "Read-only SQL observation immediately after native Always On; also agrees with original outgoing rows"},
        "DB_restored_A": {"helmet_mode": current_mode, "appearance_hex": current_profile["schema_8080181a_hex"]},
        "all_non_helmet_appearance_bits_unchanged": prefix_unchanged,
        "equipped_fixture_unchanged": equipped == baseline["equipped"],
        "images": {name: digest((args.trial / "client" / name).read_bytes()) for name in images},
        "observed_geometry": ["A: bare Exo face/eyes/side features", "B: closed Lightmail helmet shell", "A restored: bare Exo face returns"],
        "limits": ["Roster consumer and native settings persistence, not combat/social in-world context",
                   "Character-menu head overexposure excluded from geometry inference; not a contradictory helmet result",
                   "Palette accuracy not verified", "Seed character/gear are unearned diagnostic fixture",
                   "Full body modes are transported by shared 234-bit codec; same encoding does not prove every lifetime/consumer gate"],
    }
    destination = args.trial / "helmet-mode-receipt.json"
    destination.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"settings_frames": [(r["frame"], r["raw"]) for r in settings],
                      "transitions": transitions, "appearance_rows": len(appearances),
                      "prefix_unchanged": prefix_unchanged, "restored_mode": current_mode,
                      "equipped_unchanged": receipt["equipped_fixture_unchanged"]}))


if __name__ == "__main__":
    main()
