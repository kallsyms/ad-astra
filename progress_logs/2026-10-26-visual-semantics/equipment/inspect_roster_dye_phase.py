#!/usr/bin/env python3
"""Decode an original closed roster phase using the pristine native descriptors."""

import argparse
import hashlib
import json
import sqlite3
import sys
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
sys.path.insert(0, "/home/nickgregory/d1-visual-semantics-20261026/shared/tools")
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from prepare_roster_dye_trial import table_hashes


ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("A", "B", "A2"))
    args = parser.parse_args()
    folder = ROOT / "evidence/cases/eq-item-dye-roster-001" / args.phase
    trace = folder / "traces/decrypted_bap.jsonl"
    data = trace.read_bytes()
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    cards = []
    requests = []
    for line in data.splitlines():
        frame = json.loads(line)
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("direction") == "client_to_server" and frame.get("id") == 10 and payload.startswith(b"\x00\xce"):
            requests.append(frame)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 11 or not payload.startswith(b"\x00\xc8\x00\xce"):
            continue
        bits = Reader(payload)
        if bits.uint(16) != 200 or bits.uint(16) != 206 or bits.uint(5) != 3:
            raise RuntimeError("invalid original roster envelope")
        size = bits.uint(16)
        resource = bytes(bits.uint(8) for _ in range(size))
        if bits.uint(3) != 0 or bits.position != len(payload) * 8:
            raise RuntimeError("invalid original roster envelope padding")
        for parent, parent_key, sequence, flags, token, key, body in children(resource):
            if parent != 3 or token != 0x7d473c17 or key != 0x200000000ef35ec8:
                continue
            reader = Reader(body)
            reader.u = reader.uint
            decoded = native.read(reader, 0x80801954)
            padding = len(body) * 8 - reader.position
            if not 0 <= padding < 8 or reader.uint(padding) != 0:
                raise RuntimeError("native roster body not fully consumed")
            chest = decoded[4]["value"][6]["value"][3][0]["value"]
            cards.append({"frame_order": frame["frame_order"], "conn_index": frame["conn_index"],
                          "context": frame["context"], "parent_key": f"{parent_key:016x}",
                          "sequence": sequence, "flags": flags, "body_bytes": len(body),
                          "body_sha256": hashlib.sha256(body).hexdigest(), "body_hex": body.hex(),
                          "native_encoded_fields": decoded, "chest": chest})
    if len(cards) != 1 or len(requests) != 1 or requests[0]["context"] != cards[0]["context"]:
        raise RuntimeError("one original native roster request/card pair required")
    connection = sqlite3.connect("file:" + str(folder / "closed.sqlite") + "?mode=ro&immutable=1", uri=True)
    closed_tables = table_hashes(connection)
    connection.close()
    result = {"phase": args.phase, "trace_sha256": hashlib.sha256(data).hexdigest(),
              "trace_bytes": len(data), "native_elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
              "request": requests[0], "card": cards[0], "closed_table_hashes": closed_tables}
    (folder / "native-roster-evidence.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"phase": args.phase, "request_frame": requests[0]["frame_order"],
                      "card_frame": cards[0]["frame_order"], "body_sha256": cards[0]["body_sha256"],
                      "chest": cards[0]["chest"]}, indent=2))


if __name__ == "__main__":
    main()
