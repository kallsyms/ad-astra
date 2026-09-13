#!/usr/bin/env python3
"""Verify the first Steppes -> Mothyards public-host wire handoff.

This validates traffic, not visual entities, return crossings, or collection.
Connection indices must identify primary, old world, and new public host.
"""
import argparse
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import frames, sensor_records
from verify_bubble_roundtrip import Bits, authority


def analyze(path, primary=1, source=2, host=3, *, destination_index=48,
            destination_hash=0xa9276ae3, require_primary_scene=True):
    rows = []
    for conn, row in frames(path):
        p = bytes.fromhex(row['payload_hex'])
        if conn not in (primary, source, host) or row['id'] not in (8, 9) or len(p) < 21:
            continue
        client = row['id'] == 8
        kind, size = int.from_bytes(p[9:13], 'big'), int.from_bytes(p[13:17], 'big')
        if len(p) != 17 + size + (4 if client else 0):
            raise ValueError('selected-account envelope size mismatch')
        rows.append(dict(conn=conn, frame=row['frame_order'], time=row['frame_ts'],
                         client=client, kind=kind, data=p[21:] if client else p[17:]))
    result = dict(scope=f'First public-area {destination_index} entry only; no visual/pickup/return verification',
                  checks={}, streams={})
    changes, preparing = {}, {}
    for row in rows:
        if row['client'] and row['kind'] == 0x15:
            try:
                d = authority(row['data'], allow_unparsed_tail=True)
            except ValueError:
                continue
            current = d.get('current', {})
            requested = d.get('requested', {})
            if requested.get('index') == destination_index and requested.get('hash') == destination_hash:
                preparing.setdefault(row['conn'], row['frame'])
            if current.get('index') == destination_index and current.get('hash') == destination_hash:
                changes.setdefault(row['conn'], row['frame'])
    result['checks']['three_current_references'] = len(changes) == 3
    begin = preparing.get(source, 1 << 60)
    claims = [r for r in rows if r['conn'] == source and not r['client'] and r['kind'] == 0x17 and r['frame'] >= begin]
    if not claims:
        result['checks']['live_claim'] = False
    else:
        claim = claims[0]
        releases = [r for r in rows if r['conn'] == source and r['client'] and r['kind'] in (0x20, 0x19) and begin <= r['frame'] < claim['frame']]
        masks = bytearray(1536)
        for r in releases:
            if len(r['data']) != 1537 + (r['kind'] == 0x19):
                raise ValueError('invalid release body')
            for i, v in enumerate(r['data'][1:1537]):
                masks[i] |= v
        body = claim['data']
        result['checks']['live_claim'] = bool(releases) and len(body) == 1538 and body[1:1537] == masks and body[-1] == 0xa0
        result['claim'] = dict(frame=claim['frame'], epoch=body[0], release_frames=[r['frame'] for r in releases],
                               mask_sha256=hashlib.sha256(masks).hexdigest())
        purges = [r for r in rows if r['conn'] == source and r['client'] and r['kind'] == 0x1a and r['frame'] > claim['frame']]
        replies = [r for r in rows if r['conn'] == source and not r['client'] and r['kind'] == 0x18 and r['frame'] > claim['frame']]
        result['checks']['live_purge'] = False
        if purges and replies and len(purges[0]['data']) == 1537 and len(replies[0]['data']) == 1538:
            req, rep = Bits(purges[0]['data']), Bits(replies[0]['data'])
            kind_match = req.u(3) == rep.u(3)
            epoch = rep.u(8)
            mask_match = [req.u(8) for _ in range(1536)] == [rep.u(8) for _ in range(1536)]
            padding = req.u(5) == 0 and rep.u(5) == 0
            result['checks']['live_purge'] = kind_match and mask_match and padding and epoch == (body[0]+1) % 256 and replies[0]['frame'] > purges[0]['frame']
            result['purge'] = dict(request=purges[0]['frame'], response=replies[0]['frame'], epoch=epoch)
    for conn in (primary, source, host):
        stream, last = [], -1
        monotonic = True
        for row in rows:
            if row['conn'] != conn or row['client'] or row['kind'] != 5:
                continue
            s = sensor_records(row['data'])
            # Bootstrap streams can begin at zero; later updates must advance.
            if s['sequence'] <= last:
                monotonic = False
            last = s['sequence']
            if row['frame'] >= changes.get(conn, 1 << 60) and s['records']:
                stream.append(dict(frame=row['frame'], records=len(s['records']), sequence=s['sequence'],
                                   keys=sorted(set(r['key'] for r in s['records']))))
        result['streams'][str(conn)] = dict(current_frame=changes.get(conn), scenes=stream, sequence_monotonic=monotonic)
        if conn != primary or require_primary_scene:
            result['checks'][f'scene_{conn}'] = bool(stream)
        result['checks'][f'sequence_{conn}'] = monotonic
    result['passed'] = all(result['checks'].values())
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('trace', type=Path)
    ap.add_argument('--primary', type=int, default=1)
    ap.add_argument('--source', type=int, default=2)
    ap.add_argument('--host', type=int, default=3)
    ap.add_argument('--output', type=Path, required=True)
    args = ap.parse_args()
    result = analyze(args.trace, args.primary, args.source, args.host)
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(passed=result['passed'], checks=result['checks'])))
    raise SystemExit(0 if result['passed'] else 1)


if __name__ == '__main__':
    main()
