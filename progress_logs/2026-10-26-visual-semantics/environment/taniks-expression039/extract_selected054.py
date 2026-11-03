"""Minimize private trace to the one selected F2's original A/B/restored records."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

parser = argparse.ArgumentParser()
parser.add_argument('--tools', type=Path, required=True)
parser.add_argument('--trace', type=Path, required=True)
parser.add_argument('--output', type=Path, required=True)
args = parser.parse_args()
assert not args.output.exists()
sys.path.insert(0, str(args.tools))
from analyze_story_sensors import frames, sensor_records

selected = []
for connection, frame in frames(args.trace):
    if frame['id'] != 9 or frame['direction'] != 'server_to_client':
        continue
    payload = bytes.fromhex(frame['payload_hex'])
    if len(payload) < 17 or int.from_bytes(payload[9:13], 'big') != 5:
        continue
    assert len(payload) == 17 + int.from_bytes(payload[13:17], 'big')
    stream = sensor_records(payload[17:], include_payload=True)
    for record in stream['records']:
        if (record['key'], record['variant'], record['index']) != ('b4046ff3', 2, 9):
            continue
        selected.append(dict(frame=dict(connection=connection, order=frame['frame_order'],
                                        timestamp=frame['frame_ts'], context=frame['context'],
                                        payload_sha256=hashlib.sha256(payload).hexdigest()),
                             epoch=stream['epoch'], sequence=stream['sequence'],
                             stream_start=stream['stream_start'], record=record))
prior = [row for row in selected if row['frame']['timestamp'] < 1793609397.0]
measured = [row for row in selected if 1793609397.0 <= row['frame']['timestamp'] <= 1793609414.0]
assert prior and len(measured) == 2, (len(prior), len(measured))
result = dict(scope='Only exact selected F2 original records retained; complete login/session trace stays private.',
              trace_sha256=hashlib.sha256(args.trace.read_bytes()).hexdigest(),
              rows=[prior[-1], *measured])
args.output.write_text(json.dumps(result, indent=2) + '\n')
print([(row['frame']['order'], row['frame']['timestamp'], row['record']['bits']) for row in result['rows']])
