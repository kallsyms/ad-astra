#!/usr/bin/env python3
"""Read the closed paired Tower F39 traffic; no native process or writes."""

import hashlib
import json
from pathlib import Path
import sys

SOURCE = Path("/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source")
sys.path.insert(0, str(SOURCE / "tools"))
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


TRACE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/shared-tower/trial-001/server/traces-identity-compact-005/decrypted_bap.jsonl")
OUTPUT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/re/P13-paired-tutorial-full-review003.json")
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    assert digest(TRACE) == "86d98e2437cce36e6ab124dfc378852c372594985ac1fd42f68c76056c05ec26"
    assert digest(ELF) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    catalog_path = SOURCE / "v2/internal/bap/content/tower_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            if not sensor.get("sense_schema"):
                continue
            family, schema = sensor["variant"], int(sensor["sense_schema"], 16)
            assert family not in schemas or schemas[family] == schema
            schemas[family] = schema
    assert schemas[39] == 0x80802B18
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    authority, sensed, complete = [], [], 0
    for connection, frame in frames(TRACE):
        if connection != 3:
            continue  # Exact observer character join was independently decoded.
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 21:
            continue
        kind = int.from_bytes(packet[9:13], "big")
        if frame["id"] == 9 and kind == 5:
            for record in sensor_records(packet[17:], True)["records"]:
                if (record["key"], record["variant"], record["index"]) != ("40aebf90", 39, 3):
                    continue
                bits = Bits(bytes.fromhex(record["payload_hex"]))
                reset, present = bits.u(1), bits.u(1)
                values = native.read(bits, 0x80802AEF) if present else None
                sensed_present = bits.u(1)
                observed = None
                if sensed_present:
                    common_flags = [bits.u(1), bits.u(1), bits.u(1)]
                    assert common_flags == [0, 1, 1]  # Exact constructor wrapper, before native array root.
                    observed = {"common_flags_raw": common_flags,
                                "native_fields": native.read(bits, 0x80802B18),
                                "sequence": bits.u(32)}
                assert bits.pos == record["bits"]
                authority.append({"frame": frame["frame_order"], "time_unix": frame["frame_ts"],
                                  "reset": reset, "native_fields": values, "observed": observed,
                                  "bits": record["bits"], "consumed_bits": bits.pos,
                                  "payload_hex": record["payload_hex"]})
        if frame["id"] != 8 or kind != 6:
            continue
        assert len(packet) - 21 == int.from_bytes(packet[13:17], "big")
        request_header_raw = int.from_bytes(packet[17:21], "big")
        body = packet[21:]
        bits = Bits(body)
        prefix, records = bits.u(10), []
        while bits.u(1):
            key, family, index = f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1)
            start = bits.pos
            values = native.read(bits, schemas[family])
            end, sequence = bits.pos, bits.u(32)
            records.append({"key": key, "family": family, "index": index,
                            "schema": f"{schemas[family]:08x}", "state_start_bit": start,
                            "state_end_bit": end, "native_fields": values, "sequence": sequence})
        remaining = len(body) * 8 - bits.pos
        assert remaining <= 7 and not bits.u(remaining)
        complete += 1
        if any(record["family"] == 39 for record in records):
            sensed.append({"frame": frame["frame_order"], "time_unix": frame["frame_ts"],
                           "prefix": prefix, "request_header_raw": request_header_raw, "body_hex": body.hex(),
                           "body_sha256": hashlib.sha256(body).hexdigest(), "records": records,
                           "all_bits_consumed": True})
    result = {"trace": {"path": str(TRACE), "sha256": digest(TRACE)}, "connection": 3,
              "character_key_hex": "200000010ef35ec8", "character_join_frame": 537,
              "catalog": {"path": str(catalog_path), "sha256": digest(catalog_path)},
              "native_elf_sha256": digest(ELF), "fully_decoded_C06_batches": complete,
              "authority": authority, "F39_sense_batches": sensed,
              "limit": "Native F39 state and reports only; no prompt/acknowledgement meaning or causal banner mapping inferred."}
    assert not OUTPUT.exists()
    OUTPUT.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(OUTPUT), "bytes": OUTPUT.stat().st_size,
                      "sha256": digest(OUTPUT), "complete_C06": complete,
                      "F39_authority": len(authority), "F39_sense": len(sensed)}))


if __name__ == "__main__":
    main()
