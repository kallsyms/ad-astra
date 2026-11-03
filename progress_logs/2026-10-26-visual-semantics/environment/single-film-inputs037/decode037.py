"""Decode the actual post-producer movie record with the pristine descriptor."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', required=True, type=Path)
    parser.add_argument('--elf', required=True, type=Path)
    parser.add_argument('--input', type=Path, default=Path(__file__).with_name('producer037.json'))
    parser.add_argument('--output', type=Path, default=Path(__file__).with_name('native-decode037.json'))
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools.resolve()))
    from analyze_story_sensors import sensor_records
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits
    source = json.loads(args.input.read_text())
    stream = sensor_records(bytes.fromhex(source['actual_S05_body_hex']), include_payload=True)
    assert len(stream['records']) == 1
    record = stream['records'][0]
    assert (record['key'], record['variant'], record['index']) == ('5c6751f4', 6, 0)
    assert record['payload_hex'] == source['movie_record_hex'] and record['bits'] == source['movie_record_bits']
    reader = Bits(bytes.fromhex(record['payload_hex']))
    assert reader.u(1) == 0 and reader.u(1) == 1
    fields = NativeSchemaReader(ElfImageClient(args.elf, 0x10000)).read(reader, 0x8080254D)
    assert reader.pos == record['bits'] == 169
    padding = len(bytes.fromhex(record['payload_hex'])) * 8 - reader.pos
    assert 0 <= padding <= 7 and reader.u(padding) == 0
    assert fields[0]['value'] ^ 0x80000000 == source['playing_movie']['Unknown00']
    assert fields[1]['value'] == source['playing_movie']['Phase'] == 2
    assert fields[2]['value'] == int(source['playing_movie']['Unknown08']) == 1
    assert fields[3]['value'] == int(source['playing_movie']['Unknown09']) == 0
    result = dict(status='pass', source='actual offline complete-writer S05 body',
                  record=record, schema='8080254d', fields=fields, zero_padding_bits=padding,
                  producer_sha256=hashlib.sha256(args.input.read_bytes()).hexdigest(),
                  limits=['Synthetic acknowledged admission and serializer output, no new live native player/film observation.',
                          'The raw activation and empty participant vectors differ from the retained normalized live film; only the authored resource selector role is joined.'])
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(status='pass', key='5c6751f4:6:0', bits=169, phase=2, zero_padding_bits=padding)))


if __name__ == '__main__':
    main()
