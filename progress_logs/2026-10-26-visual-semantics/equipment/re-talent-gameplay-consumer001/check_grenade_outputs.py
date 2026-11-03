"""Independently decode complete emitted controls with the pristine native ELF."""

from pathlib import Path
import hashlib
import json

from inspect_equip_trace import Reader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
STAGE = ROOT / "evidence/grenade-probe-staging-001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def differences(before, after, path=""):
    if type(before) is not type(after):
        return [{"path": path, "before": before, "after": after}]
    if isinstance(before, dict):
        if before.keys() != after.keys():
            return [{"path": path, "before": before, "after": after}]
        return [row for key in before for row in differences(before[key], after[key], f"{path}/{key}")]
    if isinstance(before, list):
        if len(before) != len(after):
            return [{"path": path, "before": before, "after": after}]
        return [row for index in range(len(before))
                for row in differences(before[index], after[index], f"{path}/{index}")]
    return [] if before == after else [{"path": path, "before": before, "after": after}]


def main():
    expected = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    if digest(ELF) != expected:
        raise RuntimeError("wrong pristine ELF")
    tests = json.loads((STAGE / "focused-tests002-receipt.json").read_text())
    if tests["exit_code"] or tests["log_sha256"] != digest(STAGE / "focused-tests002.log"):
        raise RuntimeError("passing focused-test receipt/log is not exact")
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    Reader.u = Reader.uint
    result = {"pristine_elf_sha256": expected, "test_log_sha256": tests["log_sha256"], "controls": {}}
    for family, schema, prefix, values in [
        ("item", 0x80801732, "/4/value/1/value/0", (143, 144)),
        ("world", 0x808017FD, "/3/value/4/value/0", (160, 151)),
    ]:
        bodies, fields, records = {}, {}, {}
        for leg in ("A", "B", "A2"):
            path = STAGE / f"offline-outputs002/{family}-{leg}.body"
            body = path.read_bytes()
            reader = Reader(body)
            fields[leg] = native.read(reader, schema)
            padding = len(body) * 8 - reader.position
            if not 0 <= padding < 8 or reader.uint(padding) != 0:
                raise RuntimeError(f"incomplete native body or nonzero padding: {family}/{leg}")
            bodies[leg] = body
            records[leg] = {"path": str(path), "bytes": len(body), "sha256": digest(path),
                            "native_bits": len(body) * 8 - padding, "padding_bits": padding}
        delta = differences(fields["A"], fields["B"])
        print(family, json.dumps(delta))
        if len(delta) != 1 or not delta[0]["path"].startswith(prefix) or \
                (delta[0]["before"], delta[0]["after"]) != values:
            raise RuntimeError(f"complete native {family} has a non-target difference")
        if bodies["A"] != bodies["A2"] or fields["A"] != fields["A2"]:
            raise RuntimeError(f"complete native {family} does not restore exactly")
        result["controls"][family] = {"schema": f"{schema:08x}", "bodies": records,
                                      "sole_native_difference": delta,
                                      "A2_restores_complete_A": True}
    result["scope"] = "Offline emitted full-body verification only. No native delivery, cache application, grenade readiness or gameplay effect is inferred. The World input is the focused typed fixture; actual full live source/packet guards remain mandatory."
    output = STAGE / "independent-native-outputs002.json"
    with output.open("x") as file:
        json.dump(result, file, indent=2)
        file.write("\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
