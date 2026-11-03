#!/usr/bin/env python3
"""Reproduce P13 stored-settings delta and bounded ELF source windows offline."""
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

SOURCE = Path("/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source")
sys.path.insert(0, str(SOURCE / "tools"))
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits
from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

BASE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/closed-nux-qual001")
SERVER = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server")
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
OUTPUT = BASE / "settings-source-windows001.json"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def differences(a, b, path=()):
    if isinstance(a, dict) and isinstance(b, dict):
        assert a.keys() == b.keys()
        return sum((differences(a[k], b[k], path + (k,)) for k in a), [])
    if isinstance(a, list) and isinstance(b, list):
        assert len(a) == len(b)
        return sum((differences(x, y, path + (i,)) for i, (x, y) in enumerate(zip(a, b))), [])
    return [] if a == b else [{"path": list(path), "before": a, "after": b}]


def main():
    assert digest(ELF) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    states = []
    for name in ["server.sqlite", "server-nux-qual001.sqlite"]:
        path = SERVER / name
        connection = sqlite3.connect("file:" + str(path) + "?mode=ro", uri=True)
        try:
            rows = connection.execute("SELECT account_id,state_hex,helmet_mode FROM account_preferences").fetchall()
        finally:
            connection.close()
        assert len(rows) == 1 and rows[0][0] == "local-account"
        body = bytes.fromhex(rows[0][1])
        bits = Bits(body)
        fields = native.read(bits, 0x80801716)
        used = bits.pos
        assert used == 8718 and bits.u(len(body)*8-used) == 0
        states.append({"path": str(path), "database_sha256": digest(path),
                       "settings_sha256": hashlib.sha256(body).hexdigest(),
                       "native_bits": used, "fields": fields, "helmet_mode": rows[0][2]})
    delta = differences(states[0]["fields"], states[1]["fields"])
    assert delta == [{"path": [0,"value",1,"value",0,0,"value"], "before": 2048, "after": 2064}]
    data = ELF.read_bytes()
    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    windows = []
    # Exact source leads already inspected; no search, mutation or runtime access.
    for address, size, purpose in [
        (0x002AAC3C, 0x40, "Settings request producer copies resource+0x80 before builder004727c8"),
        (0x004727C8, 0x60, "Generated request builder02bd"),
        (0x002AEEC8, 0x50, "Resource accessor used by the producer"),
        (0x002B00E8, 0x3C, "Other reference to same resource accessor; not banner reader"),
        (0x002BE670, 0xA0, "Exact named NUX interface constructor/global01ab683c"),
        (0x002BE4F0, 0x180, "Immediate interface initialization; no setting-bit or authored banner join"),
        (0x002BDE94, 0x1D0, "Immediate interface event method; no setting-bit or authored banner join"),
    ]:
        body = data[address-0x10000:address-0x10000+size]
        windows.append({"address": f"{address:08x}", "bytes": size, "purpose": purpose,
                        "sha256": hashlib.sha256(body).hexdigest(), "hex": body.hex(),
                        "instructions": [{"address": f"{i.address:08x}", "mnemonic": i.mnemonic,
                                          "operands": i.op_str} for i in disassembler.disasm(body, address)]})
    result = {"elf_sha256": digest(ELF), "preferences_schema": "80801716",
              "states": states, "sole_native_delta": delta, "windows": windows,
              "limit": "Exact reader for the changed preference bit and authored Your Subclass label remains unresolved. No F39 or bit meaning inferred."}
    assert not OUTPUT.exists()
    OUTPUT.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(OUTPUT), "bytes": OUTPUT.stat().st_size, "sha256": digest(OUTPUT), "sole_native_delta": delta}))


if __name__ == "__main__":
    main()
