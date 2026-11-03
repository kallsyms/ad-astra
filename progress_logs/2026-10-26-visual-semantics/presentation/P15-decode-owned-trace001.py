#!/usr/bin/env python3
"""Decode every complete F15/F16 authority for the owned primary connection."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--connection", type=int, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    elf = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    records = []
    for connection, frame in frames(args.trace):
        packet = bytes.fromhex(frame["payload_hex"])
        if connection != args.connection or frame["id"] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        stream = sensor_records(packet[17:], include_payload=True)
        for record in stream["records"]:
            key = record["key"], record["variant"], record["index"]
            if key not in [("4786c0e0", 15, 0), ("4786c0e0", 16, 3)]:
                continue
            data = bytes.fromhex(record["payload_hex"])
            bits = Bits(data)
            reset, present = bits.u(1), bits.u(1)
            fields = native.read(bits, 0x808008D0 if key[1] == 15 else 0x808008A3) if present else None
            assert bits.pos == record["bits"], "Native descriptor did not consume the entire original record"
            row = {"connection": connection, "frame": frame["frame_order"], "time_unix": frame["frame_ts"],
                   "context": frame["context"], "epoch": stream["epoch"], "family": key[1], "index": key[2],
                   "reset": reset, "present": present, "bits": record["bits"], "consumed_bits": bits.pos,
                   "packet_sha256": hashlib.sha256(packet).hexdigest(), "payload_hex": record["payload_hex"],
                   "payload_sha256": hashlib.sha256(data).hexdigest(), "native_tree": fields}
            if key[1] == 15 and present:
                teams = []
                if fields[1]["present"]:
                    for wrapper in fields[1]["value"][1]["value"]:
                        team = wrapper[0]["value"]
                        statistics = [struct.unpack(">f", item[0]["value"].to_bytes(4, "big"))[0] if item[0]["present"] else None
                                      for item in team[1]["value"][1]["value"]] if team[1]["present"] else None
                        teams.append({"Team": team[0]["value"] - 3 if team[0]["present"] else None, "Statistics": statistics})
                row["teams"] = teams
            if key[1] == 16 and present:
                row["phase_code"] = fields[0]["value"]
            records.append(row)
    result = {"trace": str(args.trace), "trace_sha256": hashlib.sha256(args.trace.read_bytes()).hexdigest(),
              "connection": args.connection, "native_elf_sha256": hashlib.sha256(elf.read_bytes()).hexdigest(),
              "records": records, "limit": "Whole original typed authority records; native application and visible sensitivity are separate claims."}
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"F15_records": sum(row["family"] == 15 for row in records),
                      "F16_records": sum(row["family"] == 16 for row in records),
                      "two_Team_records": [{"frame": row["frame"], "time_unix": row["time_unix"], "teams": row.get("teams")}
                                           for row in records if len(row.get("teams", [])) == 2]}))


if __name__ == "__main__":
    main()
