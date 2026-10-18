"""Offline full-record survey of the immutable pair19 centered prefix.

This consumes the existing local trace mirror; it does not contact an emulator.
Only authored object state and packet coordinates are written to the report.
"""

import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, "tools")
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


SOURCE = Path(
    ".d1/darkness-implementation-20261017/pair-native-c19/"
    "decrypted_bap-complete.jsonl"
)
SOURCE_BYTES = 9_120_266
SOURCE_SHA256 = "6668588eaa5a266b6ac6be26ae8f214feb7f266de300ba3807b9ae7eccf44507"
ELF = Path(".d1/ps3-capture/EBOOT.1.24.ca.elf")
CATALOG = Path("v2/internal/bap/content/dark-within_sensor_catalog.json")
OBJECT = (0x41D61614, 4, 46)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def field(fields, offset):
    return next(
        (item["value"] for item in fields
         if item["offset"] == offset and item["present"]),
        None,
    )


def collect_schemas(value, schemas):
    if isinstance(value, dict):
        names = ("key", "variant", "index", "sense_schema")
        if all(name in value for name in names) and value["sense_schema"]:
            key = (int(value["key"], 16), value["variant"], value["index"])
            handle = int(value["sense_schema"], 16)
            assert key not in schemas or schemas[key] == handle
            schemas[key] = handle
        for child in value.values():
            collect_schemas(child, schemas)
    elif isinstance(value, list):
        for child in value:
            collect_schemas(child, schemas)


def inspect(raw, native, schemas):
    result = {
        "input_sha256": hashlib.sha256(raw).hexdigest(),
        "input_bytes": len(raw),
        "scope": "All C06 records on admitted primary connections6/7 through centered freeze.",
        "counts": {"complete_C06": 0, "records": 0},
        "family_counts": {},
        "all_F4_after_reset": [],
        "objects": [],
        "errors": [],
    }
    for row in map(json.loads, raw.splitlines()):
        if (row.get("kind") != "bap_frame" or row.get("id") != 8
                or row.get("conn_index") not in (6, 7)):
            continue
        payload = bytes.fromhex(row["payload_hex"])
        if int.from_bytes(payload[9:13], "big") != 6:
            continue
        bits = Bits(payload[21:])
        prefix = bits.u(10)
        epoch = (prefix >> 1) & 255
        ordinal = 0
        try:
            while bits.u(1):
                key = bits.u(32)
                family = bits.u(7) - 1
                index = bits.u(16) - 32768
                if not bits.u(1):
                    raise ValueError("absent sensed body")
                handle = schemas.get((key, family, index))
                if handle is None:
                    raise ValueError(f"unmapped sensor {key:08x}:{family}:{index}")
                fields = native.read(bits, handle)
                sequence = bits.u(32)
                ordinal += 1
                scope = f"connection{row['conn_index']}/epoch{epoch}/family{family}"
                result["family_counts"][scope] = result["family_counts"].get(scope, 0) + 1
                if family == 4 and epoch:
                    result["all_F4_after_reset"].append({
                        "frame": row["frame_order"],
                        "connection": row["conn_index"],
                        "sensor": f"{key:08x}:4:{index}",
                        "generation": field(fields, "0") - 0x80000000,
                        "live": field(fields, "4"),
                    })
                if (key, family, index) == OBJECT:
                    result["objects"].append({
                        "frame": row["frame_order"],
                        "time": row["frame_ts"],
                        "connection": row["conn_index"],
                        "load_epoch": epoch,
                        "record_ordinal": ordinal,
                        "sequence": sequence,
                        "native_fields": fields,
                    })
            padding = len(bits.data) * 8 - bits.pos
            if not 0 <= padding <= 7 or bits.u(padding):
                raise ValueError("nonzero or oversized schema padding")
            result["counts"]["complete_C06"] += 1
            result["counts"]["records"] += ordinal
        except Exception as error:
            result["errors"].append({
                "frame": row["frame_order"],
                "connection": row["conn_index"],
                "load_epoch": epoch,
                "records_before_error": ordinal,
                "error": str(error),
            })
    return result


def main():
    raw = SOURCE.read_bytes()[:SOURCE_BYTES]
    assert hashlib.sha256(raw).hexdigest() == SOURCE_SHA256
    assert digest(ELF) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    schemas = {}
    collect_schemas(json.loads(CATALOG.read_text()), schemas)
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    result = inspect(raw, native, schemas)
    result["source_tools"] = {
        str(path): digest(path) for path in (
            CATALOG,
            Path("tools/offline_schema_record.py"),
            Path("tools/decode_bap_schema_bits.py"),
            Path("tools/resolve_bap7b_descriptors.py"),
            Path("tools/verify_bubble_roundtrip.py"),
            Path(__file__).resolve().relative_to(Path.cwd()),
        )
    }
    result["elf_sha256"] = digest(ELF)
    output = Path(__file__).with_name("sensed-object-survey.json")
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({
        "counts": result["counts"],
        "objects": [item["frame"] for item in result["objects"]],
        "errors": result["errors"],
        "output": str(output),
    }, indent=2))


if __name__ == "__main__":
    main()
