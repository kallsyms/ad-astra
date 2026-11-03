"""Independently decode complete typed character progression outputs before deployment."""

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
OUTPUT = ROOT / "evidence/character-progression-offline001/oracle"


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
        body = (OUTPUT / (phase + ".selected.bin")).read_bytes()
        reader = Reader(body)
        fields = native.read(reader, 0x80801714)
        consumed = reader.position
        padding = len(body) * 8 - consumed
        assert len(body) == 34 and consumed == 269
        assert 0 <= padding < 8 and reader.uint(padding) == 0
        phases[phase] = {"sha256": hashlib.sha256(body).hexdigest(), "bytes": len(body),
                         "native_bits": consumed, "fields": fields, "plain": plain(fields)}
    def leaves(v, path=""):
        if isinstance(v,list):
            return [x for i,c in enumerate(v) for x in leaves(c,path+"/"+str(i))]
        return [] if v is None else [(path,v)]
    for phase in phases:
        assert leaves(phases[phase]["plain"]) == [("/8/0",37),("/8/1/13/0/0",0x800005dc if phase=="B" else 0x80000000),("/8/1/13/0/1",0x80000000),("/8/1/13/0/2",0x80000000)]
    delta = differences(phases["A"]["plain"], phases["B"]["plain"])
    assert delta == [{"path": "/8/1/13/0/0", "before": 0x80000000, "after": 0x800005dc}], delta
    assert phases["A"] == phases["A2"]
    result = {"status": "Complete pristine-schema outputs differ only at selected current progression value and exactly restore.",
              "native_delta": delta, "phases": phases,
              "limit": "Offline typed publication construction only; no delivery, native application, reputation rank/bar effect, sibling-counter semantics or earned reward."}
    (OUTPUT / "independent-native-output-receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"status": result["status"], "native_delta": delta,
                      "hashes": {phase: record["sha256"] for phase, record in phases.items()}}))


if __name__ == "__main__":
    main()
