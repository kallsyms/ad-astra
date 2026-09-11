#!/usr/bin/env python3
"""Extract the observed ten-entry waypoint delta from story sensor family 32.

Only the verified 0x80802a1b field-8 shape is accepted. Other deltas are counted
as unsupported, not decoded at guessed offsets. Positions are server marker
targets, not player poses or validated teleport landing positions.
"""
import argparse
import json
import math
from pathlib import Path
import struct
from analyze_story_sensors import frames, sensor_records
from verify_bubble_roundtrip import Bits


def reference(bits):
    return dict(key=f'{bits.u(32):08x}', variant=bits.u(7)-1,
                index=bits.u(16)-32768)


def waypoint_delta(record):
    b = Bits(bytes.fromhex(record['payload_hex']))
    reset = bool(b.u(1))
    if not b.u(1):
        raise ValueError('no authoritative state')
    state = b.u(3)-1 if b.u(1) else None
    for _ in range(7):
        b.absent()  # Other root fields need their own schema-aware decoder.
    if not b.u(1):
        raise ValueError('no waypoint-array delta')
    points = []
    for _ in range(10):
        kind, mode = b.u(5)-1, b.u(3)-1
        source, value = reference(b), b.u(32)-0x80000000
        position = [struct.unpack('>f', b.u(32).to_bytes(4, 'big'))[0] for _ in range(3)]
        target = reference(b)
        if not all(math.isfinite(x) for x in position):
            raise ValueError('non-finite marker position')
        points.append(dict(kind=kind, mode=mode, source=source,
                           value=value, position=position, target=target))
    for _ in range(7):
        b.absent()
    if b.pos != record['bits']:
        raise ValueError('unexpected record tail')
    return dict(reset=reset, state=state, points=points)


def analyze(path, connection):
    result = dict(capture=str(path), connection=connection, changes=[], unsupported=0)
    previous = {}
    for conn, row in frames(path):
        if conn != connection or row['id'] != 9:
            continue
        p = bytes.fromhex(row['payload_hex'])
        if p[9:13] != b'\0\0\0\5':
            continue
        for record in sensor_records(p[17:], include_payload=True)['records']:
            if record['variant'] != 32:
                continue
            try:
                delta = waypoint_delta(record)
            except ValueError:
                result['unsupported'] += 1
                continue
            ident = f"{record['key']}:{record['variant']}:{record['index']}"
            if previous.get(ident) == delta:
                continue
            previous[ident] = delta
            result['changes'].append(dict(frame=row['frame_order'], time=row['frame_ts'],
                                          sensor=ident, **delta))
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('capture', type=Path)
    ap.add_argument('--connection', type=int, required=True)
    ap.add_argument('--output', type=Path, required=True)
    args = ap.parse_args()
    result = analyze(args.capture, args.connection)
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(changes=len(result['changes']), unsupported=result['unsupported'])))


if __name__ == '__main__':
    main()
