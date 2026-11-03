"""Independently decode complete actual-writer F32 records from focused Go tests."""

from pathlib import Path
import hashlib
import json
import re
import sys

ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P01-map-mode3-source005')
SOURCE = Path('/tmp/d1-visual-semantics-20261026/presentation-mode3-source')
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
sys.path.insert(0, str(SOURCE / 'tools'))
from analyze_story_sensors import sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def flatten(fields, prefix=''):
    result = {}
    for field in fields:
        path = prefix + '/' + field['offset']
        value = field['value']
        if isinstance(value, list):
            if value and isinstance(value[0], list):
                for index, entry in enumerate(value):
                    result.update(flatten(entry, path + '/' + str(index)))
            else:
                result.update(flatten(value, path))
        else:
            result[path] = dict(present=field['present'], value=value)
    return result


def main():
    output = ROOT / 'native-writer-records005.json'
    assert not output.exists()
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    log = ROOT / 'focused-tests001.log'
    matches = re.findall(r'PUBLIC_MAP_WIRE leg=(\S+) body_hex=([0-9a-f]+) record_bits=(\d+) record_hex=([0-9a-f]+)', log.read_text())
    assert [row[0] for row in matches] == ['prep-A', 'B', 'A2', 'cleanup']
    records = []
    for leg, body_hex, count, record_hex in matches:
        stream = sensor_records(bytes.fromhex(body_hex), include_payload=True)
        assert len(stream['records']) == 1
        record = stream['records'][0]
        assert (record['key'], record['variant'], record['index']) == ('25211add', 32, 0)
        assert record['payload_hex'] == record_hex and record['bits'] == int(count)
        bits = Bits(bytes.fromhex(record_hex))
        reset, authority = bits.u(1), bits.u(1)
        assert reset == 0 and authority == 1
        fields = reader.read(bits, 0x80802a1b)
        assert bits.pos == record['bits']
        flat = flatten(fields)
        result = dict(leg=leg, original_body_hex=body_hex, original_stream=stream,
                      reset=reset, authority_present=authority, schema_start_bit=2,
                      consumed_bits=bits.pos, native_fields=fields, flat=flat,
                      left_aligned_record_sha256=hashlib.sha256(bytes.fromhex(record_hex)).hexdigest())
        if records:
            previous = records[-1]['flat']
            result['delta'] = {key: [previous.get(key), flat.get(key)]
                               for key in previous.keys() | flat.keys()
                               if previous.get(key) != flat.get(key)}
            assert len(result['delta']) == 1, result['delta']
        records.append(result)
    path = next(iter(records[1]['delta']))
    assert path == '/40/0/40/c', path
    maps = [row['flat'][path]['value'] ^ 0x80000000 for row in records]
    assert maps == [2, 1, 2, 1], maps
    assert records[0]['original_stream']['records'][0]['payload_hex'] == records[2]['original_stream']['records'][0]['payload_hex']
    assert records[1]['original_stream']['records'][0]['payload_hex'] == records[3]['original_stream']['records'][0]['payload_hex']
    report = dict(status='offline_actual_writer_native_decode_only', authority_schema='80802a1b',
                  elf_sha256=hashlib.sha256(ELF.read_bytes()).hexdigest(),
                  test_log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),
                  map_leaf=path, maps=maps, records=records,
                  hash_convention='record.payload_hex is left-aligned; record.sha256 is right-aligned integer bytes; named left_aligned hash is ordinary SHA256 of payload_hex bytes',
                  limits='No live receiver/UI application. This proves one controller, complete exact codec consumption and sole-map delta through the actual queued writer.')
    with output.open('x') as stream:
        json.dump(report, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(output=str(output), bytes=output.stat().st_size,
                          sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
                          maps=maps, bits=[row['consumed_bits'] for row in records])))


if __name__ == '__main__':
    main()
