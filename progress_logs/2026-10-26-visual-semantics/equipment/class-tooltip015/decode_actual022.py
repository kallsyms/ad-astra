"""Decode the complete actual selected publication and join exact target items."""
import hashlib
import json
from pathlib import Path
import sys

BASE = Path(__file__).resolve().parent
REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    source = BASE / 'actual-records021.json'
    actual = json.loads(source.read_text())
    expected = json.loads((BASE / 'publication001.json').read_text())
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    expected_items = {}
    for parent in parse_bap7b_payload({}, bytes.fromhex(expected['selected_hex'])):
        for child in parent.children:
            if child.token == 0x0eb6ac38:
                expected_items[child.key] = child.payload
    target_kinds = {0x60000021f000b009: (32971, 0, 'Lightmail'),
                    0x60000021f000b00a: (32783, 1, 'Prototype 0.9c'),
                    0x60000021f000b00b: (33159, 2, 'Born Spark'),
                    0x60000019e72416ab: (33630, 3, 'Generalist Shell')}
    records, targets = [], []
    row, = actual['complete_selected_publications']
    raw = bytes.fromhex(row['payload_hex'])
    for parent in parse_bap7b_payload(row, raw):
        assert parent.parent_type == 4 and parent.parent_key == 0x400000001abad13f
        for child in parent.children:
            schema = {0xb5df2907: 0x808018c7, 0xeb4b8439: 0x80801714,
                      0x0eb6ac38: 0x80801732}[child.token]
            reader = Reader(child.payload)
            tree = native.read(reader, schema)
            consumed = reader.nbit
            padding = reader.remaining()
            assert 0 <= padding < 8 and reader.u(padding) == 0
            record = {'token': f'{child.token:08x}', 'key': f'{child.key:016x}',
                      'schema': f'{schema:08x}', 'bytes': len(child.payload),
                      'sha256': sha(child.payload), 'consumed_bits': consumed,
                      'zero_padding_bits': padding}
            records.append(record)
            if child.key in target_kinds:
                kind, class_type, name = target_kinds[child.key]
                assert schema == 0x80801732 and tree[0]['value'] == child.key
                assert tree[3]['value'] == kind
                assert child.payload == expected_items[child.key]
                targets.append({**record, 'raw_kind': kind, 'public_class_type': class_type,
                                'name': name, 'whole_body_equal_executed_offline_grant_publication': True})
            if schema == 0x80801714:
                assert tree[0]['value'] == 0x2000000021f35ec8
                assert len(tree[12]['value']) == 1024
                assert tree[12]['value'][25][0]['value'] - 0x80000000 == 200
                assert tree[12]['value'][65][0]['value'] - 0x80000000 == 0
    assert len(targets) == 4
    output = {'status': 'complete_actual_selected_publication_independently_decoded',
              'original_records_sha256': sha(source.read_bytes()), 'publication_bytes': len(raw),
              'publication_sha256': sha(raw), 'publication_metadata': {k: row[k] for k in ('conn_index', 'frame_order', 'context', 'frame_ts')},
              'complete_record_count': len(records), 'records': records, 'target_items': targets,
              'class_type_source': 'Exact installed public definition joined by native raw kind; classType is not a serialized mutable item field here.',
              'limits': ['One valid Titan; class-specific tooltip name/requirement associations only.',
                         'No equip transaction, ClassType mutation, all-class permission proof or unrestricted Any presentation.',
                         'Existing Generalist Shell is a different-bucket control.']}
    path = BASE / 'wire-native-proof022.json'
    assert not path.exists()
    path.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps({'sha256': sha(path.read_bytes()), 'complete_records': len(records), 'target_items': len(targets)}))


if __name__ == '__main__':
    main()
