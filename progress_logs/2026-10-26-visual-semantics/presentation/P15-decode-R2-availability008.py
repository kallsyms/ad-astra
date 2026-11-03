#!/usr/bin/env python3
"""Independently decode complete original R2 replies for fixture eligibility."""
import hashlib
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime007")
ELF = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
EXPECTED_ELF = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == EXPECTED_ELF
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    trace = (BASE / "server/trace008/decrypted_bap.jsonl").read_bytes()
    trace = trace[:trace.rfind(b"\n") + 1]
    responses = []
    for line in trace.splitlines():
        row = json.loads(line)
        if row.get("direction") != "server_to_client" or row.get("id") != 0x0B:
            continue
        payload = bytes.fromhex(row.get("payload_hex", ""))
        if payload[:4] not in [bytes.fromhex("00c800cd"), bytes.fromhex("00c801f7")]:
            continue
        token = int.from_bytes(payload[2:4], "big")
        bits = Bits(payload[4:])
        fields = native.read(bits, 0x80801827 if token == 0xCD else 0x80801825)
        consumed = bits.pos
        remainder = len(bits.data) * 8 - bits.pos
        # generatedSchemaBytes includes at least one explicit zero bit,
        # including a complete zero byte when the native schema is aligned.
        assert 1 <= remainder <= 8 and bits.u(remainder) == 0
        state = fields[-1]["value"]
        vector = next(field["value"] for field in state if field["offset"] == "3c")
        entries = vector[1]["value"]
        assert vector[0]["value"] == len(entries)
        flags = []
        for entry in entries:
            values = entry[0]["value"]
            flags.append({"ID": values[0]["value"] - 0x8000, "Status": values[1]["value"] - 1,
                          "raw_fields": entry})
        assert sum(flag["ID"] == 434 and flag["Status"] == 2 for flag in flags) == 1
        responses.append({"frame": row["frame_order"], "connection": row.get("conn_index"),
                          "frame_ts": row.get("frame_ts"), "token": f"{token:04x}",
                          "payload_sha256": hashlib.sha256(payload).hexdigest(), "body_bits": consumed,
                          "flags": flags, "complete_native_fields": fields})
    assert responses, "Wait for actual generated summary/profile replies; do not infer delivery"
    result = {"time_unix": time.time(), "native_elf_sha256": EXPECTED_ELF, "responses": responses,
              "prefix_bytes": len(trace), "prefix_sha256": hashlib.sha256(trace).hexdigest(),
              "limit": "Full wire delivery; parent Director gates and actual map admission remain separate."}
    with (BASE / "preflight/full-R2-runtime434008.json").open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps([{key: row[key] for key in ("frame", "token", "flags")} for row in responses]))


if __name__ == "__main__":
    main()
