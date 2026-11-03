"""Select the exact fresh role stream by original C03/C15/opening F32, read-only."""

import hashlib
import importlib.util
import json
from pathlib import Path
import re
import subprocess


BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-position-008")
TRACE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/traces-waypoint-position-008/decrypted_bap.jsonl")
SPEC = importlib.util.spec_from_file_location("admission", BASE / "P01-position-admission008.py")
ADMISSION = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ADMISSION)


def main():
    raw = TRACE.read_bytes()
    raw = raw[:raw.rfind(b"\n") + 1]
    prefix = BASE / "binding-prefix.jsonl"
    with prefix.open("xb") as stream:
        stream.write(raw)
    clients, ordinal = {}, -1
    for line in raw.splitlines():
        row = json.loads(line)
        if row.get("kind") == "bap_connection":
            ordinal += 1
            clients[row.get("conn_index", ordinal)] = row["client"]
    logs = subprocess.check_output(["docker", "logs", "d1-visual-semantics-presentation-20261026-waypointposition008-server"],
                                   stderr=subprocess.STDOUT, text=True)
    sessions = {}
    for line in logs.splitlines():
        match = re.search(r"session_id=(activity-[a-z0-9-]+).*?remote=([^\s]+)", line)
        if match:
            sessions[match[2]] = match[1]
    facts = {}
    native = ADMISSION.NativeSchemaReader(ADMISSION.ElfImageClient(ADMISSION.ELF, 0x10000))
    for connection, frame in ADMISSION.frames(prefix):
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 21:
            continue
        kind = int.from_bytes(packet[9:13], "big")
        row = facts.setdefault(connection, {"connection": connection, "client": clients.get(connection),
                                            "session": sessions.get(clients.get(connection))})
        if frame["id"] == 8 and kind == 3:
            bits = ADMISSION.Bits(packet[21:])
            fields = native.read(bits, 0x80800E98)
            ADMISSION.padding(bits)
            identity = fields[2]["value"]
            if identity[2]["value"] == 0x400000000ABAD13F:
                row["character"] = f"{identity[3]['value']:016x}"
        elif frame["id"] == 8 and kind == 0x15:
            current = ADMISSION.authority(packet[21:], allow_unparsed_tail=True).get("current", {})
            if current.get("index", -1) >= 0:
                row["current"] = {key: value for key, value in current.items() if key != "peer"}
        elif frame["id"] == 9 and kind == 5:
            for record in ADMISSION.sensor_records(packet[17:])["records"]:
                if (record["key"], record["variant"], record["index"]) == ("1200a031", 32, 1) and record["bits"] > 2:
                    row["opening_f32_frame"] = frame["frame_order"]
    eligible = [row for row in facts.values() if row.get("character") == "2000000011f35ec8"
                and row.get("current", {}).get("index") == 56 and row.get("opening_f32_frame") and row.get("session")]
    if len(eligible) != 1:
        raise ValueError("No unique exact fresh story role stream; do not infer latest socket")
    result = {"prefix": str(prefix), "prefix_sha256": hashlib.sha256(raw).hexdigest(), "eligible": eligible}
    with (BASE / "fresh-stream-binding.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
