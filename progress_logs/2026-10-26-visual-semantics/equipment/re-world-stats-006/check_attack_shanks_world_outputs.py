"""Decode emitted Go outputs independently through the pristine native schema."""

from pathlib import Path
import hashlib
import json
import re

from inspect_equip_trace import Reader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
STAGING = ROOT / "evidence/attack-shanks-staging-002"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def differences(a, b, path=""):
    if type(a) is not type(b):
        return [dict(path=path, before=a, after=b)]
    if isinstance(a, dict):
        if a.keys() != b.keys():
            return [dict(path=path, before=a, after=b)]
        return [row for key in a for row in differences(a[key], b[key], f"{path}/{key}")]
    if isinstance(a, list):
        if len(a) != len(b):
            return [dict(path=path, before=a, after=b)]
        return [row for index in range(len(a))
                for row in differences(a[index], b[index], f"{path}/{index}")]
    return [] if a == b else [dict(path=path, before=a, after=b)]


def main():
    if hashlib.sha256(ELF.read_bytes()).hexdigest() != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise RuntimeError("wrong pristine ELF")
    log = STAGING / "focused-tests-001.log"
    receipt = json.loads((STAGING / "focused-tests-001-receipt.json").read_text())
    if receipt["exit_code"] or hashlib.sha256(log.read_bytes()).hexdigest() != receipt["log_sha256"]:
        raise RuntimeError("test receipt/log mismatch")
    bodies = {}
    for line in log.read_text().splitlines():
        match = re.search(r"VISUAL_ATTACK_BODY (original|A2|A|B) ([0-9a-f]+)$", line)
        if match:
            if match[1] in bodies:
                raise RuntimeError("duplicate emitted leg")
            bodies[match[1]] = bytes.fromhex(match[2])
    if set(bodies) != {"original", "A", "B", "A2"}:
        raise RuntimeError("missing emitted body")
    if hashlib.sha256(bodies["original"]).hexdigest() != "9fb7649c6dcda3df7a51d27c8e7ae83a93af43b9d1d8791bc3dc00607128d4a9":
        raise RuntimeError("ordinary output did not preserve original World")
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    output = STAGING / "independent-world-outputs-shanks-001"
    output.mkdir(exist_ok=False)
    decoded, records = {}, {}
    path = "/3/value/13/value/0/0/value/1/value"
    for leg, body in bodies.items():
        reader = Reader(body)
        fields = native.read(reader, 0x808017FD)
        if fields[3]["value"][13]["value"][0][0]["value"][0]["value"] != 139:
            raise RuntimeError("target is not Primary stat11")
        decoded[leg] = fields
        (output / f"{leg}.body.bin").write_bytes(body)
        records[leg] = dict(bytes=len(body), bits_consumed=reader.position,
                            sha256=hashlib.sha256(body).hexdigest())
    deltas = {}
    for leg, value in (("A", 5), ("B", 100), ("A2", 5)):
        delta = differences(decoded["original"], decoded[leg])
        if delta != [dict(path=path, before=0x80000002, after=value+0x80000000)]:
            raise RuntimeError(f"non-target original difference in {leg}: {delta}")
        deltas[leg] = delta
    if bodies["A"] != bodies["A2"]:
        raise RuntimeError("A2 body did not restore A")
    result = dict(pristine_elf_sha256=hashlib.sha256(ELF.read_bytes()).hexdigest(),
                  native_schema="808017fd", outputs=records, original_to_phase_differences=deltas,
                  A2_restores_A_exactly=True, all_other_original_fields_held=True,
                  log_sha256=receipt["log_sha256"],
                  scope="Offline producer/codec verification only. No native delivery, cache effect or damage.")
    (output / "receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
