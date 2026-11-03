"""Independently decode actual registered attachment-initializer whole outputs."""
import hashlib
import json
from pathlib import Path
import struct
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


def field(fields, offset):
    rows = [row for row in fields if row['offset'] == offset]
    assert len(rows) == 1
    return rows[0]


def present(fields, offset):
    row = field(fields, offset)
    assert row['present']
    return row['value']


def decode(native, data, count, reset):
    raw = bytes.fromhex(data)
    bits = Bits(raw)
    assert bits.u(1) == reset and bits.u(1) == 1
    fields = native.read(bits, 0x8080071e)
    assert bits.u(1) == 0 and bits.pos == count
    padding = len(raw) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    ref = present(fields, '0')
    attachment = field(fields, '6c')
    return dict(
        reference=dict(key=present(ref, '0'), variant=present(ref, '4') - 1,
                       index=present(ref, '6') - 0x8000),
        selector=present(fields, '68') - 1,
        attachment=attachment['value'] - 1 if attachment['present'] else None,
        attachment_present=attachment['present'], authority=fields,
        bits=count, reset=bool(reset), complete_native_body_consumption=True,
    )


def main():
    elf = ROOT / '.d1/ps3-capture/EBOOT.1.24.elf'
    blob = elf.read_bytes()
    assert sha(elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    phoff = struct.unpack_from('>Q', blob, 32)[0]
    size, count = struct.unpack_from('>HH', blob, 54)
    headers = [struct.unpack_from('>IIQQQQQQ', blob, phoff + index * size)
               for index in range(count)]
    assert all(row[3] - row[2] == 0x10000 for row in headers if row[0] == 1 and row[5])
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    rows, other_records, other_fields = [], None, None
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
        assert cold['reference'] == hot['reference'] == dict(key=0x4c63792c, variant=3, index=22)
        assert cold['selector'] == hot['selector'] == item['selector'] == 6
        assert cold['attachment'] == hot['attachment'] == item['attachment']
        assert cold['attachment_present'] == (item['attachment'] is not None)
        assert cold['authority'] == hot['authority']
        unchanged = [row for row in cold['authority'] if row['offset'] != '6c']
        unrelated = [record for record in records if record is not selected[0]]
        if other_records is not None:
            assert other_records == unrelated and other_fields == unchanged
        other_records, other_fields = unrelated, unchanged
        rows.append(dict(
            attachment=item['attachment'], definition=item['definition'],
            whole_initial_body_sha256=hashlib.sha256(body).hexdigest(),
            whole_S05_framing_complete=True, initial_record_count=len(records),
            other_records_identical=True, other_target_fields_identical=True,
            cold=cold, hot=hot,
        ))
    assert [row['cold']['attachment'] for row in rows] == [4, 3, None]
    assert [row['cold']['bits'] for row in rows] == [90, 90, 85]
    result = dict(
        id='initial-attachment-native-forwarding015-001',
        actual_output_sha256=sha(HERE / 'whole001.json'),
        canonical_elf_sha256=sha(elf), PT_LOAD_translation_verified=True,
        rows=rows,
        limit='Executed current production registered-initial-builder forwarding only; no new native cold constructor, movement, per-row visual or selector effect experiment. Exact reset difference and omission are explicit.',
    )
    path = HERE / 'native001.json'
    with path.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(path=str(path), sha256=sha(path),
                          attachments=[row['cold']['attachment'] for row in rows],
                          initial_records_each=[row['initial_record_count'] for row in rows])))


if __name__ == '__main__':
    main()
