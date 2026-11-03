#!/usr/bin/env python3
"""Join the fresh owned C03/C15/S01 and F15 epoch before the display fixture."""

import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys


sys.path.insert(0, "/home/nickgregory/d1-visual-semantics-20261026/player-team-local-hud010/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits, authority


BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/player-team-local-hud010/evidence")
SERVER = "d1-player-team010-server"
ELF = Path("/home/nickgregory/d1-visual-semantics-20261026/player-team-local-hud010/source/EBOOT.1.24.ca.elf")


def complete(reader):
    left = len(reader.data) * 8 - reader.pos
    if not 0 <= left < 8 or left and reader.u(left):
        raise RuntimeError("native schema did not consume the complete original body")


def director_selection(payload):
    position = 0
    selected = None

    def varint():
        nonlocal position
        value = shift = 0
        while position < len(payload) and shift < 70:
            byte = payload[position]
            position += 1
            value |= (byte & 127) << shift
            if not byte & 128:
                return value
            shift += 7
        raise RuntimeError("truncated/overflow Director varint")

    while position < len(payload):
        tag = varint()
        number, kind = tag >> 3, tag & 7
        if kind == 0:
            varint()
        elif kind == 2:
            size = varint()
            if position + size > len(payload):
                raise RuntimeError("truncated Director bytes")
            value = payload[position:position + size]
            position += size
            if number == 11:
                if selected is not None:
                    raise RuntimeError("duplicate Director selection")
                selected = value
        else:
            raise RuntimeError("unexpected Director wire type")
    return selected


def main():
    context = json.loads((Path("/home/nickgregory/d1-visual-semantics-20261026/player-team-local-hud010/probe/initial-context010.json")).read_text())
    assert context["catalog"] == "pvp_anomaly" and context["character_key"] == "2000000021f35ec8"
    assert context["current"]["Index"] == 0 and context["epoch"] == 0
    assert context["selection"] == {"ActivityHash": 3120351939, "ActivityType": 1686739444}
    identity = json.loads((BASE / "preflight/identity-own-pages010.json").read_text())
    assert identity["identity_preflight_passed"]
    main_connection = identity["roles"][0]["connection_index"]
    trace = (BASE / "server/traces/decrypted_bap.jsonl").read_bytes()
    trace = trace[:trace.rfind(b"\n") + 1]
    prefix = BASE / "server/admission-prefix010.jsonl"
    with prefix.open("xb") as stream:
        stream.write(trace)
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    clients = {}
    ordinal = -1
    for line in trace.splitlines():
        row = json.loads(line)
        if row.get("kind") == "bap_connection":
            ordinal += 1
            clients[row.get("conn_index", ordinal)] = row["client"]
    logs = (BASE / "server/stdout010.log").read_text()
    remote = set(re.findall(r"session_id=" + re.escape(context["session_id"]) + r".*?remote=([^\s]+)", logs))
    assert len(remote) == 1
    connections = [key for key, value in clients.items() if value in remote]
    assert len(connections) == 1
    connection_id = connections[0]
    joined, current, epoch, global_state = None, None, None, None
    actual_director = []
    for connection, row in frames(prefix):
        if connection == main_connection and row["id"] == 0x2A:
            payload = bytes.fromhex(row["payload_hex"])
            selected = director_selection(payload)
            if selected == bytes.fromhex("08c395f3cf0b10f4b3a6a406"):
                actual_director.append({"frame": row["frame_order"], "connection": connection,
                                        "payload_sha256": hashlib.sha256(payload).hexdigest(),
                                        "selection_field11_hex": selected.hex()})
        if connection != connection_id:
            continue
        payload = bytes.fromhex(row["payload_hex"])
        if len(payload) < 17:
            continue
        kind = int.from_bytes(payload[9:13], "big")
        if row["id"] == 8 and kind == 3:
            bits = Bits(payload[21:]); fields = native.read(bits, 0x80800E98); complete(bits)
            identity = fields[2]["value"]
            assert identity[2]["value"] == 0x400000001ABAD13F and identity[3]["value"] == 0x2000000021F35EC8
            joined = {"frame": row["frame_order"], "account_key": "400000001abad13f",
                      "character_key": "2000000021f35ec8", "body_sha256": hashlib.sha256(payload[21:]).hexdigest(),
                      "bits": bits.pos, "identity": identity}
        elif row["id"] == 8 and kind == 0x15:
            decoded = authority(payload[21:], allow_unparsed_tail=True).get("current", {})
            if decoded.get("index", -1) >= 0:
                current = {"frame": row["frame_order"], "value": {key: value for key, value in decoded.items() if key != "peer"}}
        elif row["id"] == 9 and kind == 1:
            bits = Bits(payload[17:]); fields = native.read(bits, 0x80800B8F); complete(bits)
            tail = fields[-1]["value"]
            raw_values = [tail[7]["value"] ^ 0x8000, tail[8]["value"] ^ 0x8000, tail[9]["value"] ^ 0x80000000]
            values = [value if value < (1 << (width - 1)) else value - (1 << width) for value, width in zip(raw_values, [16, 16, 32])]
            assert values == [128, 96, 0]
            global_state = {"frame": row["frame_order"], "indices": values,
                            "body_sha256": hashlib.sha256(payload[17:]).hexdigest(), "bits": bits.pos, "fields": fields}
        elif row["id"] == 9 and kind == 5:
            parsed = sensor_records(payload[17:])
            if any((item["key"], item["variant"], item["index"]) == ("c2dacaf7", 15, 1) for item in parsed["records"]):
                epoch = {"frame": row["frame_order"], "epoch": parsed["epoch"]}
    assert actual_director and joined and global_state and current and epoch
    assert current["value"] == {key.lower(): value for key, value in context["current"].items()}
    assert epoch["epoch"] == context["epoch"]
    result = {"checks_passed": True, "expected_session_id": context["session_id"], "activity_connection": connection_id,
              "current": context["current"], "epoch": context["epoch"], "occurrence": context["occurrence"],
              "generation": context["generation"], "C03": joined, "C15": current, "S01": global_state,
              "actual_C02a_selection": actual_director,
              "Director_category": "648999f4", "cold_entry": "Restoration entry instantiates fixed Anomaly128/Salvage96, not retail Salvage matchmaking", "separate_scoreboard_category": "5acde7cf",
              "F15_epoch": epoch, "prefix": str(prefix), "prefix_sha256": hashlib.sha256(trace).hexdigest(),
              "limit": "Full original admission/source binding for a synthetic Results display fixture, not mission completion."}
    output = BASE / "probe/admission010.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ["checks_passed", "expected_session_id", "activity_connection", "current", "epoch"]}))


if __name__ == "__main__":
    main()
