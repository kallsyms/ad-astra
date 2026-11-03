"""Independently decode complete typed RawKind outputs before deployment."""

import hashlib
import json
from pathlib import Path
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path[:0] = [str(ROOT), str(ROOT.parent / "shared/tools")]
from inspect_equip_trace import Reader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
OUTPUT = ROOT / "evidence/raw-kind-offline001/oracle"


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    if isinstance(value, list):
        return [plain(child) for child in value]
    return value


def differences(left, right, path=""):
    if isinstance(left, list) and isinstance(right, list) and len(left) == len(right):
        return [row for index, pair in enumerate(zip(left, right))
                for row in differences(*pair, path + "/" + str(index))]
    return [] if left == right else [{"path": path, "before": left, "after": right}]


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    phases = {}
    for phase in ("A", "B", "A2"):
        body = (OUTPUT / (phase + ".item.bin")).read_bytes()
        reader = Reader(body)
        fields = native.read(reader, 0x80801732)
        consumed = reader.position
        padding = len(body) * 8 - consumed
        assert len(body) == 155 and consumed == 1238
        assert 0 <= padding < 8 and reader.uint(padding) == 0
        phases[phase] = {"sha256": hashlib.sha256(body).hexdigest(), "bytes": len(body),
                         "native_bits": consumed, "fields": fields, "plain": plain(fields)}
    delta = differences(phases["A"]["plain"], phases["B"]["plain"])
    assert delta == [{"path": "/3", "before": 0x8e0e, "after": 0x8e17}], delta
    assert phases["A"] == phases["A2"]
    result = {"status": "Complete pristine-schema outputs differ only at child RawKind and exactly restore.",
              "native_delta": delta, "phases": phases,
              "limit": "Offline typed publication construction only; no delivery, native application, tooltip identity, independent reference-kind behavior or gameplay result."}
    (OUTPUT / "independent-native-output-receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"status": result["status"], "native_delta": delta,
                      "hashes": {phase: record["sha256"] for phase, record in phases.items()}}))


if __name__ == "__main__":
    main()
