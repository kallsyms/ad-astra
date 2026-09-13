#!/usr/bin/env python3
"""Compare native Patrol's three initial S05 record sets with July30 hardware.

Compares framed records and payload hashes, not their gameplay semantics.
No packets or memory writes are sent. Later capture updates are summarized,
not proposed as unconditional replay responses.
"""
import argparse
from collections import Counter
import json
from pathlib import Path
from analyze_story_sensors import frames, sensor_records

REFERENCE = Path('captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl')
TARGETS = [(10, 13498, 270), (10, 13700, 246), (11, 13663, 285)]


def updates(path, connections):
    out = []
    for connection, row in frames(path):
        if connection not in connections or row['id'] != 9:
            continue
        p = bytes.fromhex(row['payload_hex'])
        if len(p) < 17 or int.from_bytes(p[9:13], 'big') != 5:
            continue
        if len(p) != 17 + int.from_bytes(p[13:17], 'big'):
            raise ValueError('malformed selected-account envelope')
        decoded = sensor_records(p[17:])
        if decoded['records']:
            out.append(dict(connection=connection, frame=row['frame_order'],
                            time=row['frame_ts'], records=decoded['records']))
    return out


def keyed(records):
    result = {}
    for record in records:
        key = f"{record['key']}:{record['variant']}:{record['index']}"
        if key in result:
            raise ValueError(f'duplicate record identifier {key}')
        result[key] = record['sha256']
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('live', type=Path)
    ap.add_argument('--reference', type=Path, default=REFERENCE)
    ap.add_argument('--live-primary', type=int, default=1)
    ap.add_argument('--live-world', type=int, default=2)
    ap.add_argument('--output', type=Path, required=True)
    args = ap.parse_args()
    mapping = {10: args.live_primary, 11: args.live_world}
    reference = updates(args.reference, mapping)
    live = updates(args.live, mapping.values())
    comparisons = []
    for connection, frame, count in TARGETS:
        candidates = [x for x in reference if x['connection'] == connection and
                      x['frame'] == frame and len(x['records']) == count]
        if len(candidates) != 1:
            raise ValueError(f'expected one reference snapshot at {connection}/{frame}')
        original = keyed(candidates[0]['records'])
        matches = [x for x in live if x['connection'] == mapping[connection] and
                   len(x['records']) == count]
        if len(matches) != 1:
            raise ValueError(f'expected one live {count}-record snapshot; isolate one launch')
        actual = keyed(matches[0]['records'])
        comparisons.append(dict(reference_connection=connection, reference_frame=frame,
            live_connection=mapping[connection], live_frame=matches[0]['frame'],
            reference_count=count, live_count=len(actual),
            missing=sorted(original.keys()-actual.keys()),
            extra=sorted(actual.keys()-original.keys()),
            identical_payloads=sum(actual.get(k) == v for k, v in original.items()),
            changed_payloads=sorted(k for k in original.keys() & actual.keys()
                                    if original[k] != actual[k])))
    world_start = next(x['time'] for x in reference if x['connection'] == 11 and x['frame'] == 13663)
    later = [x for x in reference if world_start+3 < x['time'] <= world_start+120]
    families = Counter(f"{r['key']}:{r['variant']}" for x in later for r in x['records'])
    result = dict(reference=str(args.reference), comparisons=comparisons,
                  later_reference_window_seconds=[3, 120],
                  later_nonempty_updates=len(later), later_record_families=dict(sorted(families.items())),
                  interpretation='Record equality does not prove fresh spawn state, correct ownership, client application, or Spinmetal identity.')
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(comparisons))


if __name__ == '__main__':
    main()
