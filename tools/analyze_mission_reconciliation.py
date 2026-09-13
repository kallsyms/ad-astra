#!/usr/bin/env python3
"""Correlate solo mission incidents with investment updates in a BAP capture.

Select explicit connection IDs and timestamps: one capture can contain several
missions and public peer streams. Counts use capture-correlated incident
families, not decoded victim types or damage amounts. XP is a sparse snapshot;
missing deltas do not mean no XP was earned.
"""
import argparse
import hashlib
import json
from pathlib import Path

from analyze_bounty_reconciliation import selected_progressions
from analyze_collection_trial import incident
from diff_bap_capture import load_frames


def classify(events):
    tags = set(events)
    if {606, 1484, 1893} <= tags and 1662 not in tags:
        return 'precision_kill' if {1948, 3053} <= tags else 'kill'
    if {606, 1662, 2184} <= tags:
        return 'death'
    return None


def analyze(path, connections, main, start, end):
    result = dict(source=str(path), start=start, end=end,
                  activity_connections=sorted(connections), main_connection=main,
                  incidents=[], xp_updates=[], runtime_updates=[], generated_requests=[],
                  malformed_incidents=[], counts=dict(kills=0, precision_kills=0, deaths=0))
    seen, progression = set(), [None] * 3
    for f in sorted(load_frames(path), key=lambda f: (f.frame_ts or 0, f.frame_order or 0)):
        if f.frame_ts is None or not start <= f.frame_ts < end:
            continue
        ref = dict(connection=f.conn_index, frame_order=f.frame_order, time=f.frame_ts)
        if f.conn_index in connections and f.id == 8 and f.payload[9:13] == b'\0\0\0\x12':
            try:
                d = incident(f.payload[21:])
            except (ValueError, IndexError) as exc:
                result['malformed_incidents'].append(dict(**ref, error=str(exc)))
                continue
            kind = classify(d['events'])
            if kind is not None:
                # Only suppress exact repeated envelope bodies within a stream.
                identity = (f.conn_index, hashlib.sha256(f.payload[21:]).hexdigest())
                duplicate = identity in seen
                seen.add(identity)
                result['incidents'].append(dict(**ref, kind=kind, duplicate=duplicate, **d))
                if not duplicate:
                    if kind in ('kill', 'precision_kill'):
                        result['counts']['kills'] += 1
                    if kind == 'precision_kill':
                        result['counts']['precision_kills'] += 1
                    if kind == 'death':
                        result['counts']['deaths'] += 1
        if f.conn_index != main:
            continue
        if f.id == 10:
            result['generated_requests'].append(dict(**ref, token=f.payload[:2].hex(),
                                                      bytes=len(f.payload)))
        for parent in f.parents:
            for child in parent.children:
                if child.token == 0xeb4b8439:
                    try:
                        decoded = selected_progressions(child.payload)
                    except (ValueError, IndexError):
                        decoded = None
                    if decoded and 3 in decoded[1]:
                        values = decoded[1][3][:3]
                        delta = [a-b if a is not None and b is not None else None
                                 for a, b in zip(values, progression)]
                        result['xp_updates'].append(dict(**ref, values=values, delta=delta))
                        progression = [a if a is not None else b for a, b in zip(values, progression)]
                if child.token == 0x0eb6ac38:
                    result['runtime_updates'].append(dict(**ref, key=f'{child.key:016x}',
                                                         bytes=len(child.payload)))
    result['scope'] = ('Solo June 16 kill/death families; paired 1948/3053 precision tags match '
                       'the following mission\'s 63 kills / 6 precision / 2 deaths screen. '
                       'No victim-class, XP-per-kill, loot-roll algorithm, or final-screen codec inferred.')
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('capture', type=Path)
    p.add_argument('--connection', type=int, action='append', required=True)
    p.add_argument('--main-connection', type=int, default=0)
    p.add_argument('--start', type=float, required=True, help='inclusive Unix timestamp')
    p.add_argument('--end', type=float, required=True, help='exclusive Unix timestamp')
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    if a.end <= a.start:
        p.error('--end must follow --start')
    result = analyze(a.capture, set(a.connection), a.main_connection, a.start, a.end)
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(counts=result['counts'], xp_updates=len(result['xp_updates']),
                          malformed_incidents=len(result['malformed_incidents']))))


if __name__ == '__main__':
    main()
