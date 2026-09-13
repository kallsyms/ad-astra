#!/usr/bin/env python3
"""Verify first Mothyards -> shore wire handoff; not collection or return trips."""
import argparse
import json
from pathlib import Path

from analyze_story_sensors import frames
from verify_bubble_roundtrip import Bits
from verify_mothyards_handoff import analyze


def verify(path, primary=1, source=3, host=4):
    result = analyze(path, primary, source, host, destination_index=88,
                     destination_hash=0x86308fe4, require_primary_scene=False)
    # This reference has no new primary scene at the second public crossing.
    # Require its live slot-6 ownership restoration instead of inventing one.
    restored = False
    crossed = result['streams'][str(primary)]['current_frame']
    for conn, row in frames(path):
        if conn != primary or row['id'] != 9 or crossed is None or row['frame_order'] < crossed:
            continue
        p = bytes.fromhex(row['payload_hex'])
        if len(p) < 27 or int.from_bytes(p[9:13], 'big') != 5 or not p[18] & 0x80:
            continue
        r = Bits(p[17:])
        r.u(8)
        r.u(1)
        enabled = [r.u(1) for _ in range(65)]
        if not r.u(1):
            continue
        if r.u(1):
            r.u(32)
        for slot in range(65):
            owner = r.u(64) if r.u(1) else None
            generation = r.u(16) if r.u(1) else None
            r.u(1)
            if slot == 6 and enabled[slot] and owner and generation:
                restored = True
    result['checks']['primary_owner_restored'] = restored
    result['passed'] = all(result['checks'].values())
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('trace', type=Path)
    ap.add_argument('--output', type=Path, required=True)
    args = ap.parse_args()
    result = verify(args.trace)
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(passed=result['passed'], checks=result['checks'])))
    raise SystemExit(0 if result['passed'] else 1)


if __name__ == '__main__':
    main()
