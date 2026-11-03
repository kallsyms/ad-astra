#!/usr/bin/env python3
"""Join the fresh owned C03/C15/S01 and F15 epoch before the display fixture."""

import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys


sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits, authority


BASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime002")
SERVER = "d1-presentation-results-team002-server"
ELF = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")


def complete(reader):
    left = len(reader.data) * 8 - reader.pos
    if not 0 <= left < 8 or left and reader.u(left):
        raise RuntimeError("native schema did not consume the complete original body")


def main():
    context = json.loads((BASE / "probe/initial-context.json").read_text())
    assert context["catalog"] == "restoration" and context["character_key"] == "2000000021f35ec8"
    assert context["current"]["Index"] == 56 and context["epoch"] == 0
    trace = (BASE / "server/trace002/decrypted_bap.jsonl").read_bytes()
    trace = trace[:trace.rfind(b"\n") + 1]
    prefix = BASE / "server/admission-prefix001.jsonl"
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
    logs = subprocess.check_output(["docker", "logs", SERVER], stderr=subprocess.STDOUT, text=True)
    remote = set(re.findall(r"session_id=" + re.escape(context["session_id"]) + r".*?remote=([^\s]+)", logs))
    assert len(remote) == 1
    connections = [key for key, value in clients.items() if value in remote]
    assert len(connections) == 1
    connection_id = connections[0]
    joined, current, epoch, global_state = None, None, None, None
    for connection, row in frames(prefix):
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
            assert values == [163, -1, -1]
            global_state = {"frame": row["frame_order"], "indices": values,
                            "body_sha256": hashlib.sha256(payload[17:]).hexdigest(), "bits": bits.pos, "fields": fields}
        elif row["id"] == 9 and kind == 5:
            parsed = sensor_records(payload[17:])
            if any((item["key"], item["variant"], item["index"]) == ("4786c0e0", 15, 0) for item in parsed["records"]):
                epoch = {"frame": row["frame_order"], "epoch": parsed["epoch"]}
    assert joined and global_state and current and epoch
    assert current["value"] == {key.lower(): value for key, value in context["current"].items()}
    assert epoch["epoch"] == context["epoch"]
    result = {"checks_passed": True, "expected_session_id": context["session_id"], "activity_connection": connection_id,
              "current": context["current"], "epoch": context["epoch"], "occurrence": context["occurrence"],
              "generation": context["generation"], "C03": joined, "C15": current, "S01": global_state,
              "F15_epoch": epoch, "prefix": str(prefix), "prefix_sha256": hashlib.sha256(trace).hexdigest(),
              "limit": "Full original admission/source binding for a synthetic Results display fixture, not mission completion."}
    output = BASE / "probe/admission001.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ["checks_passed", "expected_session_id", "activity_connection", "current", "epoch"]}))


if __name__ == "__main__":
    main()
