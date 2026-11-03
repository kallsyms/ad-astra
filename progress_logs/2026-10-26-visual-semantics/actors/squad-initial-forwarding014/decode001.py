"""Decode actual whole initial-builder output and its complete F1 authority."""
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / 'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def present(fields, offset):
    rows = [row for row in fields if row['offset'] == offset]
    if len(rows) != 1 or not rows[0]['present']:
        raise RuntimeError('required initializer field absent: ' + offset)
    return rows[0]['value']


def decode(native, data, count, reset):
    bits = Bits(bytes.fromhex(data))
    assert bits.u(1) == reset and bits.u(1) == 1
    fields = native.read(bits, 0x8080071e)
    assert bits.u(1) == 0 and bits.pos == count
    padding = len(bytes.fromhex(data)) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    ref = present(fields, '0')
    return {'reference': {'key': present(ref, '0'), 'variant': present(ref, '4') - 1,
                          'index': present(ref, '6') - 0x8000}, 'authority': fields,
            'bits': count, 'reset': bool(reset), 'complete_native_body_consumption': True}


def main():
    elf = ROOT / '.d1/ps3-capture/EBOOT.1.24.elf'
    assert sha(elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    rows, other_records = [], None
    for item in json.loads((HERE / 'whole001.json').read_text()):
        body = bytes.fromhex(item['whole_s05_hex'])
        frame = sensor_records(body, include_payload=True)
        records = frame['records']
        selected = [record for record in records if
                    (record['key'], record['variant'], record['index']) == ('4c63792c', 1, 24)]
        assert len(selected) == 1
        record = selected[0]
        assert (record['payload_hex'], record['bits']) == (item['initial_record_hex'], item['record_bits'])
        cold = decode(native, item['initial_record_hex'], item['record_bits'], 1)
        hot = decode(native, item['hot_record_hex'], item['record_bits'], 0)
        assert cold['reference'] == hot['reference'] == item['objective']
        assert cold['authority'] == hot['authority']
        unrelated = [record for record in records if record is not selected[0]]
        if other_records is not None:
            assert other_records == unrelated
        other_records = unrelated
        rows.append({'objective': item['objective'], 'definition': item['definition'],
                     'whole_initial_body_sha256': hashlib.sha256(body).hexdigest(),
                     'whole_S05_framing_complete': True, 'initial_record_count': len(records),
                     'other_records_identical': True, 'cold': cold, 'hot': hot})
    assert [row['cold']['reference']['index'] for row in rows] == [22, 20]
    result = {'id': 'squad-initial-objective-native-forwarding014-001',
              'actual_output_sha256': sha(HERE / 'whole001.json'),
              'canonical_elf_sha256': sha(elf), 'rows': rows,
              'limit': 'Offline registered production initial-builder/constructor forwarding, not a new native cold initialization or gameplay experiment. Reset difference is retained explicitly.'}
    path = HERE / 'native001.json'
    with path.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps({'path': str(path), 'sha256': sha(path),
                      'refs': [row['cold']['reference'] for row in rows],
                      'initial_records_each': [row['initial_record_count'] for row in rows]}))


if __name__ == '__main__':
    main()
