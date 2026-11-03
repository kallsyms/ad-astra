#!/usr/bin/env python3
"""Decode actual synthetic producer output through pristine native descriptors."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / 'tools'))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def changed_paths(left, right, path='root'):
    if type(left) is not type(right):
        return [path]
    if isinstance(left, list):
        assert len(left) == len(right)
        return [p for i, (a, b) in enumerate(zip(left, right))
                for p in changed_paths(a, b, f'{path}/{i}')]
    if isinstance(left, dict):
        assert left.keys() == right.keys()
        return [p for key in left for p in changed_paths(left[key], right[key], f'{path}/{key}')]
    return [] if left == right else [path]


def main():
    records_path = OWN / 'actual-records001.jsonl'
    records = [json.loads(line) for line in records_path.read_text().splitlines()]
    decoder = NativeSchemaReader(ElfImageClient(REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf', 0x10000))
    results = []
    complete = []
    for record in records:
        decoded = []
        children = []
        for child in record['native_children']:
            assert child['parent_type'] == 4
            assert child['parent_key'] == '4000000007bad13f'
            assert child['sequence'] == 37
            schema = 0x80801732 if child['token'] == '0eb6ac38' else 0x80801714
            body = bytes.fromhex(child['body_hex'])
            reader = Reader(body)
            fields = decoder.read(reader, schema)
            consumed = reader.nbit
            padding = len(body) * 8 - consumed
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            children.append({'token': child['token'], 'key': child['key'], 'schema': f'{schema:08x}',
                             'bytes': len(body), 'sha256': digest(body), 'consumed_bits': consumed,
                             'zero_padding_bits': padding})
            decoded.append(fields)
        membership, equipment, item = decoded
        assert membership[3]['present'] and not equipment[3]['present']
        references = membership[3]['value'][1]['value']
        assert len(references) == 320
        target = references[0][0]['value']
        assert all(field['present'] for field in target)
        values = [field['value'] for field in target]
        assert values[:3] == [34372, 0x600000000000a711, 0x80000000 + record['stored_count']]
        assert item[0]['value'] == 0x600000000000a711
        assert item[3]['value'] == 34372
        assert record['stored_kind'] == 34372
        assert record['stored_name_before'] == 'metadata-A'
        assert record['stored_name_after'] == 'metadata-B'
        assert record['payload_sha256'] == record['name_only_payload_sha256']
        results.append({'case': record['case'], 'http_status': record['http_status'],
                        'source_kind': record['stored_kind'], 'source_count': record['stored_count'],
                        'reference_slot': 0, 'reference_fields_raw': values,
                        'reference_logical_count': values[2] - 0x80000000,
                        'runtime_item_kind': item[3]['value'], 'native_children': children,
                        'name_only_native_payload_unchanged': True})
        complete.append(decoded)
    assert len(results) == 4
    assert records[0]['payload_sha256'] == records[1]['payload_sha256'] == records[2]['payload_sha256']
    assert complete[0] == complete[1] == complete[2]
    differences = changed_paths(complete[0], complete[3])
    assert differences == ['root/0/3/value/1/value/0/0/value/2/value'], differences
    output = {
        'id': 'item-received-native-forwarding-decode001',
        'reader': 'pristine 1.24 native schema descriptors; no server item decoder used',
        'pristine_elf_sha256_from_existing_source_pin': 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8',
        'actual_records_sha256': digest(records_path.read_bytes()),
        'cases': results, 'complete_native_bodies': 12,
        'alias_whole_payload_equal': ['compact_stack2', 'raw_stack2', 'both_quantity2'],
        'count2_to_count3_changed_paths_in_complete_retained_native_bodies': differences,
        'limits': [
            'Actual offline HTTP request and native ordinary inventory producer; no live client, screenshot or new visual experiment.',
            'Material membership slot0 is an explicit held fixture input; no new category, slot, ordering or equipped-state claim.',
            'Name invariance applies to this checked inventory producer, not all HTTP/provider/quest-name uses.',
            'Only the three retained native child bodies are compared across count2/count3; other payload children are not independently decoded here.',
        ],
    }
    path = OWN / 'native-decode001.json'
    path.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps({'path': str(path.relative_to(REPO)), 'sha256': digest(path.read_bytes()),
                      'complete_native_bodies': 12, 'count_changed_paths': differences}, indent=2))


if __name__ == '__main__':
    main()
