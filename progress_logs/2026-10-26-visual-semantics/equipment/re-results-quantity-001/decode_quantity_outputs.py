"""Decode the complete offline quantity records with pristine native schemas."""

import hashlib
import json
from pathlib import Path

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
OUTPUT = ROOT / "evidence/rewards-quantity-checks-002/native-outputs"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/"
           "EBOOT.1.24.ca.elf")


def differences(a, b, path=""):
    if type(a) is not type(b):
        return [dict(path=path, before=a, after=b)]
    if isinstance(a, dict):
        if a.keys() != b.keys():
            raise RuntimeError("decoded member shape differs")
        return [row for key in a for row in differences(a[key], b[key], path + "/" + str(key))]
    if isinstance(a, list):
        if len(a) != len(b):
            raise RuntimeError("decoded array shape differs")
        return [row for i, value in enumerate(a) for row in differences(value, b[i], path + "/" + str(i))]
    return [] if a == b else [dict(path=path, before=a, after=b)]


def main():
    elf_hash = hashlib.sha256(ELF.read_bytes()).hexdigest()
    if elf_hash != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise RuntimeError("wrong pristine native schema source")
    metadata = json.loads((OUTPUT / "producer-outputs.json").read_text())
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    bodies, fields, rows = {}, {}, {}
    for leg, expected in (("A", 2), ("B", 3), ("A2", 2)):
        body = (OUTPUT / (leg + ".bin")).read_bytes()
        digest = hashlib.sha256(body).hexdigest()
        if digest != metadata[leg]["sha256"]:
            raise RuntimeError("producer record hash differs")
        bits = Bits(body)
        if bits.u(1) != 0 or bits.u(1) != 1:
            raise RuntimeError("ordinary no-reset authority record required")
        tree = native.read(bits, 0x808008D0)
        if bits.pos != metadata[leg]["bits"]:
            raise RuntimeError("native schema did not consume the entire record")
        remaining = len(body) * 8 - bits.pos
        if remaining > 7 or bits.u(remaining):
            raise RuntimeError("nonzero or oversized native padding")
        player = tree[0]["value"][1]["value"][0][0]["value"]
        reward = player[3]["value"][1]["value"][0][0]["value"]
        if reward["handle"] != "808019a8":
            raise RuntimeError("unexpected Results row schema")
        quantity = reward["fields"][1]["value"] - 0x80000000
        if quantity != expected or reward["fields"][2]["value"] != 34372:
            raise RuntimeError("native quantity or held Kind differs")
        rows[leg] = dict(quantity=quantity, bytes=len(body), bits=metadata[leg]["bits"], sha256=digest)
        fields[leg], bodies[leg] = tree, body
    delta = differences(fields["A"], fields["B"])
    if len(delta) != 1 or delta[0]["before"] != 0x80000002 or delta[0]["after"] != 0x80000003:
        raise RuntimeError("offline native difference is not one outer quantity leaf")
    if bodies["A"] != bodies["A2"] or differences(fields["A"], fields["A2"]):
        raise RuntimeError("complete A2 record does not restore A")
    receipt = dict(pristine_elf_sha256=elf_hash, native_schema="808008d0", outputs=rows,
                   sole_A_B_leaf=delta, complete_A2_equals_A=True,
                   held_inner_item_sha256="9b0463be927a3c25b6ad8078eaa39d7bb099cb33bc234db8694128e7f2a53bab",
                   scope="Offline actual-owned projection and native codec verification only; no delivery or visible count claim.")
    with (OUTPUT.parent / "pristine-native-output-receipt.json").open("x") as stream:
        json.dump(receipt, stream, indent=2)
        stream.write("\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
