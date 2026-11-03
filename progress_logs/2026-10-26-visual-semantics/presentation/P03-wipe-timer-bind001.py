#!/usr/bin/env python3
"""Bind fresh exact Lair C03 identity/current and initialized F34 writer."""
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/presentation-wipe-timer-source003/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits, authority

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-wipe-timer-001")
TRACE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/traces-wipe-timer-001/decrypted_bap.jsonl")
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")


def main():
    raw = TRACE.read_bytes()
    raw = raw[:raw.rfind(b"\n")+1]
    prefix = BASE / "binding-prefix.jsonl"
    with prefix.open("xb") as stream:
        stream.write(raw)
    clients, ordinal = {}, -1
    for line in raw.splitlines():
        row = json.loads(line)
        if row.get("kind") == "bap_connection":
            ordinal += 1
            clients[row.get("conn_index", ordinal)] = row["client"]
    logs = subprocess.check_output(["docker", "logs", "d1-visual-semantics-presentation-20261026-wipetimer001-server"],
                                   stderr=subprocess.STDOUT, text=True)
    sessions = {}
    for line in logs.splitlines():
        match = re.search(r"session_id=(activity-[a-z0-9-]+).*?remote=([^\s]+)", line)
        if match:
            sessions[match[2]] = match[1]
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    facts = {}
    for connection, frame in frames(prefix):
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 21:
            continue
        kind = int.from_bytes(packet[9:13], "big")
        row = facts.setdefault(connection, dict(connection=connection, client=clients.get(connection), session=sessions.get(clients.get(connection))))
        if frame["id"] == 8 and kind == 3:
            bits = Bits(packet[21:])
            fields = native.read(bits, 0x80800E98)
            remaining = len(bits.data)*8-bits.pos
            assert 0 <= remaining < 8 and (not remaining or bits.u(remaining) == 0)
            identity = fields[2]["value"]
            row["account"] = f"{identity[2]['value']:016x}"
            row["character"] = f"{identity[3]['value']:016x}"
            row["hardware_sha256"] = hashlib.sha256(bytes(e[0]["value"] for e in identity[0]["value"])).hexdigest()
            row["join_frame"] = frame["frame_order"]
        elif frame["id"] == 8 and kind == 0x15:
            current = authority(packet[21:], allow_unparsed_tail=True).get("current", {})
            if current.get("index", -1) >= 0:
                row["current"] = {k:v for k,v in current.items() if k != "peer"}
                row["current_frame"] = frame["frame_order"]
        elif frame["id"] == 9 and kind == 5:
            parsed = sensor_records(packet[17:])
            if any((r["key"], r["variant"], r["index"]) == ("4786c0e0", 34, 1) and r["bits"] > 2 for r in parsed["records"]):
                row["f34_frame"] = frame["frame_order"]
                row["epoch"] = parsed["epoch"]
    eligible = [r for r in facts.values() if r.get("account") == "4000000007bad13f" and r.get("character") == "200000000ef35ec8"
                and r.get("current", {}).get("index") == 152 and r.get("f34_frame") and r.get("session")]
    if len(eligible) != 1:
        raise RuntimeError("no unique exact initialized natural Lair writer: " + json.dumps(facts))
    result = dict(prefix=str(prefix), prefix_sha256=hashlib.sha256(raw).hexdigest(), eligible=eligible,
                  scope="Full native C03, exact C15 Current prefix, initialized F34 role; no participant inference from socket count")
    with (BASE / "fresh-stream-binding.json").open("x") as stream:
        json.dump(result, stream, indent=2)
    print(json.dumps(result))


if __name__ == "__main__":
    main()
