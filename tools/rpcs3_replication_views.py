#!/usr/bin/env python3
"""Read Destiny 1.24 peer replication readiness through PINE, without stopping it."""
import argparse
import hashlib
import json
import struct
from rpcs3ctl import PineClient


def snapshot(client):
    if client.query_string("id") != "NPUB31202" or client.query_string("game-version") != "01.24":
        raise RuntimeError("expected Destiny NPUB31202 01.24")
    # 896c54 -> manager; 92e474 -> three domains; 91f840 -> nineteen view pointers.
    manager = client.read("read32", 0x01B6A4F8)
    if not 0x10000 <= manager < 0x80000000:
        raise RuntimeError("no replication manager")
    out = []
    for domain in range(3):
        base = manager + 0x6A10 + domain * 0x15F98
        pointers = client.read_many([("read32", base + 0xF0 + i * 4) for i in range(19)])
        for slot, ptr in enumerate(pointers):
            if not ptr:
                continue
            if not 0x10000000 <= ptr < 0x80000000:
                raise RuntimeError("invalid replication view pointer")
            data = b"".join(struct.pack(">I", v) for v in client.read_many(
                [("read32", ptr + i) for i in range(0, 0x88, 4)]))
            # ReconcileReplicationViewStateBody 92d568 and Set phase 92d084.
            fields = struct.unpack_from(">7i", data, 0x28)
            out.append(dict(domain=domain, slot=slot, address=ptr, active=bool(data[8]),
                            failure=fields[0], current_phase=fields[1], current_id=fields[2],
                            previous_id=fields[3], retired_id=fields[4],
                            requested_phase=fields[5], requested_id=fields[6],
                            has_signature=bool(data[0x44]),
                            signature_sha256=hashlib.sha256(data[0x45:0x55]).hexdigest(),
                            ready=bool(data[0x5D]), high_ready=bool(data[0x5C]),
                            entity_send_enabled=bool(data[0x66]),
                            entity_pending_counts=list(struct.unpack_from(">4I", data, 0x78))))
    return dict(manager=manager, views=out)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ipc-port", type=int, default=28012)
    args = parser.parse_args()
    print(json.dumps(snapshot(PineClient(args.ipc_port)), indent=2))
