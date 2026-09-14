#!/usr/bin/env python3
"""Join the active PS3 talent table and grid layouts to D1 API node indices.
Emits numeric layout metadata only. Package layouts are grounded in 1.24 client
functions c52848/c52970/c538ec/c539e0; see notes/bungie-import-fidelity.md.
"""
import argparse
import hashlib
import json
import sqlite3
import struct
from pathlib import Path


def grid(data, public):
    u = lambda at: struct.unpack_from(">I", data, at)[0]
    signed = lambda at: struct.unpack_from("b", data, at)[0]
    assert u(8) == len(public["nodes"]) <= 36
    assert u(16) <= 8
    limits = [data[u(20) + 40 + i * 8] for i in range(u(16))]
    nodes = []
    for n, api in enumerate(public["nodes"]):
        assert n == api["nodeIndex"]
        at = u(12) + 28 + n * 36
        variable = signed(at + 20 + u(at + 20)) if u(at + 20) else -1
        assert -1 <= variable < len(limits) or variable == -1
        steps = []
        for step in range(u(at + 12)):
            s = at + u(at + 16) + 32 + step * 64
            for prop in range(u(s)):
                p = s + u(s + 4) + 20 + prop * 44
                abilities = []
                for idx in range(u(p)):
                    a = p + u(p + 4) + 20 + idx * 16
                    slot = signed(a + 12)
                    if slot != -1:
                        assert 0 <= slot < 5
                        abilities.append([slot, idx])
                steps.append({"step": step, "property": prop, "propertyCount": u(s), "abilities": abilities})
        assert len(steps) == len(api["steps"])
        assert [s["stepIndex"] for s in api["steps"]] == list(range(len(steps)))
        nodes.append({"hash": api["nodeHash"], "variable": variable, "stepCount": u(at + 12), "steps": steps})
    return {"progression": struct.unpack_from(">h", data, 24)[0], "progressionHash": public["progressionHash"], "limits": limits, "nodes": nodes}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--table", type=Path, required=True)
    p.add_argument("--grids", type=Path, required=True)
    p.add_argument("--manifest", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    args = p.parse_args()
    con = sqlite3.connect(f"file:{args.manifest}?mode=ro", uri=True)
    public = {d["gridHash"]: d for row, in con.execute("SELECT json FROM DestinyTalentGridDefinition") for d in [json.loads(row)]}
    table = args.table.read_bytes()
    out, sources, skipped = [], {}, []
    for n in range(struct.unpack_from(">I", table, 4)[0]):
        h, _, tag = struct.unpack_from(">III", table, 32 + n * 12)
        paths = list(args.grids.glob(f"{tag:08x}_ref-80801963_*.bin"))
        if h not in public or not paths:
            skipped.append(h)
            continue
        data = paths[0].read_bytes()
        try:
            row = grid(data, public[h])
        except (AssertionError, IndexError, struct.error):
            skipped.append(h)
            continue
        row.update(hash=h, index=n)
        out.append(row)
        sources[paths[0].name] = hashlib.sha256(data).hexdigest()
    sources[args.table.name] = hashlib.sha256(table).hexdigest()
    sources[args.manifest.name] = hashlib.sha256(args.manifest.read_bytes()).hexdigest()
    args.output.write_text(json.dumps({"grids": out, "sources": sources, "unmapped": skipped}, separators=(",", ":")) + "\n")
    print(f"{len(out)} grids mapped, {len(skipped)} unsupported")


if __name__ == "__main__":
    main()
