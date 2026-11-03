"""Decode the ordinary UI switch's original item and World publications."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--root', type=Path, required=True)
parser.add_argument('--elf', type=Path, required=True)
parser.add_argument('--tools', type=Path, required=True)
parser.add_argument('--envelope-reader', type=Path, required=True)
parser.add_argument('--request-hex', required=True)
args = parser.parse_args()
sys.path[:0] = [str(args.tools), str(args.envelope_reader.parent)]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

def sha(data):
    return hashlib.sha256(data).hexdigest()

assert sha(args.elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
Reader.u = Reader.uint
trace_path = args.root / 'evidence/server/traces/decrypted_bap.jsonl'
trace = trace_path.read_bytes()
assert trace.endswith(b'\n')
frames = [json.loads(line) for line in trace.splitlines()]
output = args.root / 'evidence/native/complete-original-decode001'
output.mkdir(exist_ok=False)
bodies, decoded_by_hash, rows = {}, {}, []
for frame in frames:
    if frame.get('direction') != 'server_to_client' or frame.get('id') != 123:
        continue
    for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame['payload_hex'])):
        if token == 0x0eb6ac38 and key == 0x60000019d42416a9 and len(body) == 155:
            family, schema = 'item', 0x80801732
        elif token == 0x30d274d2 and key == 0x200000000ef35ec8 and len(body) >= 1500:
            family, schema = 'world', 0x808017fd
        else:
            continue
        reader = Reader(body)
        decoded = native.read(reader, schema)
        native_bits = reader.position
        padding = len(body) * 8 - native_bits
        assert 0 <= padding < 8 and reader.uint(padding) == 0
        digest = sha(body)
        bodies[digest], decoded_by_hash[digest] = body, decoded
        row = {'family': family, 'frame_order': frame['frame_order'], 'frame_ts': frame['frame_ts'],
               'context': frame['context'], 'conn_index': frame['conn_index'], 'parent_type': parent,
               'parent_key': f'{parent_key:016x}', 'sequence': sequence, 'flags': flags,
               'token': f'{token:08x}', 'key': f'{key:016x}', 'body_sha256': digest,
               'body_bytes': len(body), 'native_bits': native_bits, 'zero_padding_bits': padding}
        if family == 'world':
            build = decoded[3]['value']
            row['patterns'] = [entry[0]['value'][0]['value'] - 128 for entry in build[4]['value']]
            row['perk_codes'] = [entry[0]['value'] - 32768 for entry in build[9]['value']]
        rows.append(row)

def differences(before, after, path=''):
    if type(before) != type(after):
        return [{'path': path, 'before': before, 'after': after}]
    if isinstance(before, dict):
        assert before.keys() == after.keys()
        return [delta for key in before for delta in differences(before[key], after[key], path + '/' + str(key))]
    if isinstance(before, list):
        assert len(before) == len(after)
        return [delta for key in range(len(before)) for delta in differences(before[key], after[key], path + '/' + str(key))]
    return [] if before == after else [{'path': path, 'before': before, 'after': after}]

for digest, body in bodies.items():
    (output / (digest + '.body.bin')).write_bytes(body)
    (output / (digest + '.native.json')).write_text(json.dumps(decoded_by_hash[digest], indent=2) + '\n')
request = [frame for frame in frames if frame.get('direction') == 'client_to_server'
           and frame.get('id') == 10 and frame['payload_hex'].startswith('0322')]
assert len(request) == 1
request, = request
assert request['payload_hex'] == args.request_hex
completion, = [frame for frame in frames if frame.get('direction') == 'server_to_client'
               and frame.get('id') == 11 and frame['context'] == request['context']]
assert completion['payload_hex'].startswith('00c80322')
comparison = {}
for family in ['item', 'world']:
    before = [row for row in rows if row['family'] == family and row['frame_order'] < request['frame_order']][-1]
    after, = [row for row in rows if row['family'] == family and request['frame_order'] < row['frame_order'] < completion['frame_order']]
    comparison[family] = {'before': before, 'after': after,
                          'complete_native_delta': differences(decoded_by_hash[before['body_sha256']], decoded_by_hash[after['body_sha256']])}
result = {'trace': str(trace_path), 'trace_sha256': sha(trace), 'trace_bytes': len(trace),
          'pristine_elf_sha256': sha(args.elf.read_bytes()), 'rows': rows,
          'ordinary_request': request, 'ordinary_completion': completion,
          'comparison': comparison, 'limits': 'One actual ordinary UI action; any combined cross-life result must preserve admission and liveness limits. No private override or new gameplay-effect test.'}
(output / 'receipt.json').write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps({'full_records': len(rows), 'distinct_bodies': len(bodies), 'comparison': comparison}, indent=2))
