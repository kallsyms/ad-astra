#!/usr/bin/env python3
"""Join actual selected/world/runtime heavy identity before Shield observations."""
import argparse
import hashlib
import json
from pathlib import Path
from inspect_equip_trace import Reader, children, decode

CHARACTER = 0x2000000011F35EC8
HEAVY = 0x60000019D757B33C
KIND = 0x93E0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--schema', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError('refuse existing identity receipt')
    data = args.trace.read_bytes()
    data = data[:data.rfind(b'\n') + 1]
    frames = [json.loads(line) for line in data.splitlines()]
    definitions = json.loads(args.schema.read_text())
    requests = []
    selected, world, runtime = None, None, None
    for frame in frames:
        packet = bytes.fromhex(frame.get('payload_hex', ''))
        if (frame.get('id') == 10 and frame.get('direction') == 'client_to_server'
                and packet[:2] == bytes.fromhex('01f8')):
            if len(packet) != 11 or int.from_bytes(packet[2:10], 'big') != CHARACTER:
                raise RuntimeError('unexpected character admission in this isolated trace')
            completions = [f for f in frames if f.get('id') == 11
                and f.get('direction') == 'server_to_client' and f.get('context') == frame['context']
                and f.get('conn_index') == frame['conn_index'] and f['frame_order'] > frame['frame_order']]
            requests.append(dict(request=frame, completions=completions))
        if frame.get('id') != 123 or frame.get('direction') != 'server_to_client':
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(packet):
            if not body or token not in (0xEB4B8439, 0x30D274D2, 0x0EB6AC38):
                continue
            schema = {0xEB4B8439:0x80801714, 0x30D274D2:0x808017FD, 0x0EB6AC38:0x80801732}[token]
            reader = Reader(body)
            fields = decode(reader, definitions, schema)
            record = dict(original_frame=frame, parent_type=parent, parent_key=f'{parent_key:016x}',
                          key=f'{key:016x}', token=f'{token:08x}', sequence=sequence, flags=flags,
                          schema=f'{schema:08x}', body_hex=body.hex(), body_sha256=hashlib.sha256(body).hexdigest(),
                          consumed_bits=reader.position, body_bits=len(body)*8, encoded_fields=fields)
            if token == 0xEB4B8439 and fields.get(0) == CHARACTER and 5 in fields:
                if fields[5][8][0] != HEAVY:
                    raise RuntimeError('actual selected heavy key differs')
                selected = record
            elif token == 0x30D274D2 and fields.get(0) == CHARACTER and 6 in fields.get(3, {}):
                entry = fields[3][6][8][0]
                if entry.get(0) != HEAVY or entry.get(1) != KIND:
                    raise RuntimeError('actual world heavy key/kind differs')
                world = record
            elif token == 0x0EB6AC38 and key == HEAVY and all(x in fields.get(2, {}) for x in (0,1,2)):
                levels = [fields[2][0]-0x80000000, fields[2][1]-0x80000000, fields[2][2]-0x8000]
                if fields.get(0) != HEAVY or fields.get(3) != KIND or levels != [290,0,0]:
                    raise RuntimeError('opaque heavy runtime tuple differs')
                record['opaque_level_tuple'] = levels
                runtime = record
    if not requests or not all((selected,world,runtime)):
        raise RuntimeError('full matching character/selected/world/heavy originals required')
    result = dict(trace=str(args.trace), complete_prefix_bytes=len(data),
                  complete_prefix_sha256=hashlib.sha256(data).hexdigest(),
                  schema_sha256=hashlib.sha256(args.schema.read_bytes()).hexdigest(),
                  expected_character_key=f'{CHARACTER:016x}', heavy_key=f'{HEAVY:016x}', raw_kind=f'{KIND:04x}',
                  character_selection=requests, selected=selected, world=world, runtime_item=runtime,
                  retail_item_level_or_attack_meaning_claimed=False)
    with args.output.open('x') as stream:
        json.dump(result,stream,indent=2)
        stream.write('\n')
    print(json.dumps(dict(character=result['expected_character_key'],heavy=result['heavy_key'],kind=result['raw_kind'],
                         selected_frame=selected['original_frame']['frame_order'],
                         world_frame=world['original_frame']['frame_order'],
                         runtime_frame=runtime['original_frame']['frame_order'])))


if __name__ == '__main__':
    main()
