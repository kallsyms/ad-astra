"""Independently decode only the selected complete reports and F4 guards."""

import hashlib
import importlib.util
import json
import sys
from pathlib import Path


ROOT = Path.cwd()
HERE = ROOT / "progress_logs/2026-10-26-visual-semantics/infrastructure/capture-feedback-wrapper001"
sys.path.insert(0, str(ROOT / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def main():
    path = ROOT / "progress_logs/2026-10-26-visual-semantics/actors/review_warsat_capture_history.py"
    specification = importlib.util.spec_from_file_location("retained_capture_functions", path)
    functions = importlib.util.module_from_spec(specification)
    specification.loader.exec_module(functions)
    fixture = json.loads((HERE / "retained-fixture001.json").read_text())
    reader = NativeSchemaReader(ElfImageClient(ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    catalog_path = ROOT / "v2/internal/bap/content/moon_world_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            if sensor.get("sense_schema"):
                schema = int(sensor["sense_schema"], 16)
                assert schemas.setdefault(sensor["variant"], schema) == schema
    packets = []
    for packet in fixture["packets"]:
        raw = bytes.fromhex(packet["packet_hex"])
        assert hashlib.sha256(raw).hexdigest() == packet["packet_sha256"]
        assert raw[8] == 1 and int.from_bytes(raw[9:13], "big") == 6
        assert int.from_bytes(raw[13:17], "big") == len(raw) - 21 and raw[17:21] == bytes(4)
        body = raw[21:]
        assert hashlib.sha256(body).hexdigest() == packet["body_sha256"]
        bits = Bits(body)
        prefix = bits.u(10)
        records = []
        captures = []
        while bits.u(1):
            key, family, index = f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1)
            start = bits.pos
            values = reader.read(bits, schemas[family])
            end, sequence = bits.pos, bits.u(32)
            records.append({"key": key, "family": family, "index": index,
                            "schema": f"{schemas[family]:08x}", "state_bits": [start, end],
                            "sequence": sequence})
            if (key, family, index) == ("25211add", 4, 41):
                capture = functions.capture_sense(values)
                assert capture == packet["expected"]
                assert functions.field(values, "0") - 0x80000000 == packet["generation"]
                assert bool(functions.field(values, "4"))
                assert sequence == packet["sequence"]
                captures.append(capture)
        remaining = len(body) * 8 - bits.pos
        assert remaining <= 7 and bits.u(remaining) == 0 and len(captures) == 1

        record = packet["authority"]["native_record"]
        authority_raw = bytes.fromhex(record["payload_hex"])
        # The old sensor export's sha256 is a legacy record identifier, not
        # necessarily the hash of its padded payload bytes. Preserve that
        # label and compute an explicitly named byte hash without conflation.
        authority_payload_sha256 = hashlib.sha256(authority_raw).hexdigest()
        guard = Bits(authority_raw)
        reset, present = bool(guard.u(1)), bool(guard.u(1))
        assert present
        values = reader.read(guard, 0x808007d9)
        capture = functions.capture_authority(values)
        assert capture == packet["authority"]["capture"]
        assert functions.field(values, "0") - 0x80000000 == packet["generation"]
        assert bool(functions.field(values, "4"))
        sensed = bool(guard.u(1))
        if sensed:
            reader.read(guard, 0x80800387)
        assert guard.pos == record["bits"]
        packets.append({
            "group": packet["group"], "frame": packet["frame"],
            "packet_sha256": packet["packet_sha256"], "body_sha256": packet["body_sha256"],
            "prefix": prefix, "records": records, "zero_padding_bits": remaining,
            "capture": captures[0], "authority_frame": packet["authority"]["frame"],
            "authority_reset": reset, "authority_capture": capture,
            "authority_record_bits": record["bits"], "authority_sensed_present": sensed,
            "authority_legacy_record_sha256": record["sha256"],
            "authority_payload_sha256": authority_payload_sha256,
        })
    result = {
        "packets": packets, "complete_packets": len(packets),
        "pristine_elf_inherited_sha256": "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
        "patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "catalog": str(catalog_path.relative_to(ROOT)),
        "catalog_sha256": hashlib.sha256(catalog_path.read_bytes()).hexdigest(),
        "scope": "Independent native descriptors, complete C06 envelopes/records/termination/padding and exact original F4 authority guards only. No media rehash or runtime.",
    }
    path = HERE / "native-decode001.json"
    path.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"packets": len(packets), "path": str(path),
                      "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}))


if __name__ == "__main__":
    main()
