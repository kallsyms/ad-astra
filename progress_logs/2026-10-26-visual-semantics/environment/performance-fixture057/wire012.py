"""Strictly decode original S05 F40:91 records; never generate wire bytes."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
from analyze_story_sensors import frames, sensor_records
from verify_bubble_roundtrip import Bits

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('trace', type=Path)
parser.add_argument('output', type=Path)
args = parser.parse_args()
records = []
for connection, frame in frames(args.trace):
    if frame['id'] != 9:
        continue
    raw = bytes.fromhex(frame['payload_hex'])
    if len(raw) < 17 or int.from_bytes(raw[9:13], 'big') != 5:
        continue
    assert len(raw) == 17 + int.from_bytes(raw[13:17], 'big')
    stream = sensor_records(raw[17:], include_payload=True)
    for record in stream['records']:
        if (record['key'], record['variant'], record['index']) != ('8a595800', 40, 91):
            continue
        bits = Bits(bytes.fromhex(record['payload_hex']))
        reset, present = bits.u(1), bits.u(1)
        assert present
        command = None
        if bits.u(1):
            task, state, generation = bits.u(32), bits.u(32), bits.u(32) ^ 0x80000000
            if generation >= 0x80000000:
                generation -= 0x100000000
            command = dict(Task=f'{task:08x}', State=f'{state:08x}', Generation=generation)
        arguments = None
        if bits.u(1):
            count = bits.u(3)
            assert count <= 4
            arguments = [[f'{bits.u(32):08x}', f'{bits.u(32):08x}'] for _ in range(count)]
        assert bits.pos == record['bits']
        records.append(dict(connection=connection, frame_order=frame['frame_order'],
                            frame_ts=frame['frame_ts'], response_context=frame['context'],
                            stream_sequence=stream['sequence'], epoch=stream['epoch'],
                            frame_payload_sha256=hashlib.sha256(raw).hexdigest(),
                            original_record=record, reset=reset, command=command, arguments=arguments))
result = dict(trace=str(args.trace), trace_bytes=args.trace.stat().st_size,
              trace_sha256=hashlib.sha256(args.trace.read_bytes()).hexdigest(),
              source='actual retained S05 originals; no reencoding', records=records)
with args.output.open('x') as stream:
    json.dump(result, stream, indent=2)
    stream.write('\n')
print(json.dumps(dict(records=len(records), concrete_commands=sum(x['command'] is not None and x['command']['Task'] == 'd5b8056c' for x in records))))
