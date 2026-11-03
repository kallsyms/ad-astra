#!/usr/bin/env python3
"""Decode the original cold F4 before the twelve later controlled writes."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from verify_actual112 import held_authority


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--ram', type=Path, required=True)
    p.add_argument('--output', type=Path)
    p.add_argument('--compare', type=Path)
    args = p.parse_args()
    sys.path.insert(0, str(args.ram / 'tools'))
    from analyze_story_sensors import sensor_records
    from decode_record009 import RecordDecoder
    decoder = RecordDecoder(args.ram / 'EBOOT.ca.elf')
    e = args.ram / 'evidence'
    result = json.loads((e / 'channels-actual112/result110.json').read_text())
    proof = json.loads((e / 'context112-final-proof.json').read_text())
    candidates = []
    for line in (e / 'server/traces/decrypted_bap.jsonl').read_text().splitlines():
        row = json.loads(line)
        if (row.get('kind') != 'bap_frame' or row.get('conn_index') != proof['activity_connection']
                or row.get('direction') != 'server_to_client' or row.get('id') != 9
                or row['frame_order'] >= result['phases'][0]['frame']['frame_order']):
            continue
        raw = bytes.fromhex(row['payload_hex'])
        if len(raw) < 17 or int.from_bytes(raw[9:13], 'big') != 5:
            continue
        assert len(raw) == 17 + int.from_bytes(raw[13:17], 'big')
        parsed = sensor_records(raw[17:], include_payload=True)
        for record in parsed['records']:
            if ((record['key'], record['variant'], record['index']) != ('9d6d5f70', 4, 46)
                    or int(record['payload_hex'][:2], 16) >> 6 != 1):
                continue  # Only the ordinary complete authority form used by the decoder.
            decoded = decoder.decode(record)
            assert decoded['channels'] == [dict(revision=1, immediate_revision=0, target=t) for t in (1, 0, 1)]
            assert held_authority(decoded['authority']) == held_authority(result['phases'][0]['decoded']['authority'])
            candidates.append(dict(frame_order=row['frame_order'], frame_ts=row['frame_ts'],
                                   envelope_sha256=hashlib.sha256(raw).hexdigest(),
                                   record=record, decoded=decoded))
    assert candidates
    rendered = json.dumps(dict(status='original_cold_baseline_fully_decoded',
                               latest=candidates[-1], complete_candidate_count=len(candidates),
                               authority_outside_fields_held_through_controlled_writes=True),
                          indent=2, sort_keys=True) + '\n'
    if args.compare:
        assert args.compare.read_text() == rendered
    if args.output:
        with args.output.open('x') as f:
            f.write(rendered)
    print(json.dumps(dict(status='original_cold_baseline_fully_decoded',
                          sha256=hashlib.sha256(rendered.encode()).hexdigest())))


if __name__ == '__main__':
    main()
