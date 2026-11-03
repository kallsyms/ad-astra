"""Inspect only the seven explicitly reached HUD programs retained in source003.

This reads existing extracted bytes. It does not decode compiled expressions,
extract more tags, access a live client, or infer absence of a visible consumer.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('root', type=Path)
parser.add_argument('--output', type=Path, required=True)
args = parser.parse_args()
target_uid = bytes.fromhex('a4f986c0ca06ebb8')
target_property = bytes.fromhex('93d7d8134e000359')

def word(blob, offset):
    return struct.unpack_from('>I', blob, offset)[0]

def array(blob, field, schema, stride):
    count, relative = struct.unpack_from('>II', blob, field)
    if count == 0:
        assert relative == 0
        return None, []
    start = field + 4 + relative + 16
    assert 20 <= start <= len(blob)
    assert word(blob, start - 20) == 0x80800184
    assert word(blob, start - 16) == count
    assert word(blob, start - 12) == schema
    assert start + count * stride <= len(blob)
    return start, [blob[start + index * stride:start + (index + 1) * stride]
                   for index in range(count)]

result = []
for directory in ['program003', 'immediate003', 'remaining-direct003']:
    for path in sorted((args.root / directory).glob('*.bin')):
        blob = path.read_bytes()
        assert word(blob, 0) == len(blob)
        child_start, children = array(blob, 4, 0x80802cbc, 8)
        widget_start, widgets = array(blob, 12, 0x80802c6d, 16)
        result.append({
            'tag': path.name[:8], 'path': str(path), 'bytes': len(blob),
            'sha256': hashlib.sha256(blob).hexdigest(),
            'child_schema': '80802cbc', 'child_data_offset': child_start,
            'children': [{'tag': row[:4].hex(), 'raw_tail': row[4:].hex()}
                         for row in children],
            'widget_schema': '80802c6d', 'widget_data_offset': widget_start,
            'widgets': [{'index': index, 'offset': widget_start + index * 16,
                         'raw': row.hex(), 'uid': row[:8].hex(),
                         'word8': row[8:12].hex(), 'word12': row[12:].hex()}
                        for index, row in enumerate(widgets)],
            'target_uid_offsets': [index for index in range(len(blob) - 7)
                                   if blob[index:index + 8] == target_uid],
            'target_property_literal_offsets': [index for index in range(len(blob) - 7)
                                                if blob[index:index + 8] == target_property],
        })
assert len(result) == 7
record = {'programs': result, 'total_bytes': sum(row['bytes'] for row in result),
          'scope': 'One retained ui_pve HUD root program and its six immediate templates only.',
          'limits': ['Compiled expression and nested property grammar is not decoded.',
                     'Literal misses are not global absence, nonvisual semantics, or loaded-revision evidence.',
                     'Widget tail words and child tail words remain raw; no property-pointer or index meaning inferred.']}
assert not args.output.exists()
args.output.write_text(json.dumps(record, indent=2) + '\n')
print(json.dumps({'programs': len(result), 'bytes': record['total_bytes'],
                  'target_uid_hits': sum(len(row['target_uid_offsets']) for row in result),
                  'target_property_literal_hits': sum(len(row['target_property_literal_offsets']) for row in result)}))
