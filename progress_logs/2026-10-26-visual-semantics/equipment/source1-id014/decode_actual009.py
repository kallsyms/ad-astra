"""Decode all actual Source1 replies and every selected/account companion."""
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


def differences(left, right, path=()):
    assert type(left) is type(right)
    if isinstance(left, dict):
        assert left.keys() == right.keys()
        return [p for key in left for p in differences(left[key], right[key], path + (key,))]
    if isinstance(left, list):
        assert len(left) == len(right)
        return [p for i, (a, b) in enumerate(zip(left, right)) for p in differences(a, b, path + (i,))]
    return [path] if left != right else []


def main():
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    trees = {'00cd': [], '01f7': []}
    selected_raw, account_raw, phases = [], [], []
    for phase, value in (('A', 433), ('B', 737), ('A2', 433)):
        source = BASE / f'actual-{phase}-records008.json'
        original = json.loads(source.read_text())
        result = {'phase': phase, 'original_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
                  'responses': [], 'companions': []}
        assert len(original['generated_replies']) == 2
        seen = set()
        for row in original['generated_replies']:
            raw = bytes.fromhex(row['payload_hex'])
            assert raw[:2] == b'\x00\xc8'
            token = raw[2:4].hex()
            schema = {'00cd': 0x80801827, '01f7': 0x80801825}[token]
            assert token not in seen
            seen.add(token)
            reader = Reader(raw[4:])
            tree = native.read(reader, schema)
            consumed = reader.nbit
            padding = reader.remaining()
            assert 1 <= padding <= 8 and reader.u(padding) == 0
            fields, _ = native.layout(schema)
            index = next(i for i, field in enumerate(fields) if field.nested_handle == 0x80801941)
            state = tree[index]['value']
            wrapper = state[4]['value']
            assert wrapper[0]['value'] == 2
            entries = [entry[0]['value'] for entry in wrapper[1]['value']]
            pairs = [[entry[0]['value'] - 0x8000, entry[1]['value'] - 0x80000000] for entry in entries]
            assert pairs == [[37, 2], [value, 0]] and state[1]['value'] == 1793567000
            trees[token].append(tree)
            result['responses'].append({key: row[key] for key in ('conn_index', 'frame_order', 'context', 'frame_ts')})
            result['responses'][-1].update({'token': token, 'schema': f'{schema:08x}', 'bytes': len(raw),
                                           'sha256': hashlib.sha256(raw).hexdigest(), 'source1_pairs': pairs,
                                           'consumed_body_bits': consumed, 'zero_fill_bits': padding})
        for kind in ('complete_selected_publications', 'complete_initial_account_publications'):
            assert len(original[kind]) == 1
            row = original[kind][0]
            raw = bytes.fromhex(row['payload_hex'])
            (selected_raw if kind == 'complete_selected_publications' else account_raw).append(raw)
            for parent in parse_bap7b_payload(row, raw):
                assert parent.parent_type == 4 and parent.parent_key == 0x400000001abad13f
                for child in parent.children:
                    schema = {0xb5df2907: 0x808018c7, 0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}[child.token]
                    reader = Reader(child.payload)
                    tree = native.read(reader, schema)
                    consumed = reader.nbit
                    padding = reader.remaining()
                    assert 0 <= padding < 8 and reader.u(padding) == 0
                    result['companions'].append({'publication': kind, 'frame_order': row['frame_order'],
                        'token': f'{child.token:08x}', 'key': f'{child.key:016x}', 'bytes': len(child.payload),
                        'sha256': hashlib.sha256(child.payload).hexdigest(), 'consumed_bits': consumed,
                        'zero_padding_bits': padding})
                    if schema == 0x80801714:
                        assert tree[0]['value'] == 0x2000000021f35ec8
                        assert len(tree[12]['value']) == 1024
                        assert tree[12]['value'][25][0]['value'] - 0x80000000 == 200
                        assert tree[12]['value'][65][0]['value'] - 0x80000000 == 0
                        assert tree[11]['value'][1530][0]['value'] == 1
                        assert not tree[15]['present']
        assert not original['claim_requests_0192_or_0388'] and original['owned_972d_unchanged']
        phases.append(result)
    delta = {}
    for token, index in (('00cd', 1), ('01f7', 4)):
        assert trees[token][0] == trees[token][2]
        delta[token] = differences(trees[token][0], trees[token][1])
        assert delta[token] == [(index, 'value', 4, 'value', 1, 'value', 1, 0, 'value', 0, 'value')]
    assert selected_raw[0] == selected_raw[1] == selected_raw[2]
    assert account_raw[0] == account_raw[1] == account_raw[2]
    output = {'status': 'all_actual_complete_bodies_independently_decoded', 'phases': phases,
              'sole_generated_native_leaf_difference': delta, 'A_equals_A2': True,
              'complete_selected_publications_byte_identical': True,
              'complete_initial_account_publications_byte_identical': True,
              'selected_publication_bytes': len(selected_raw[0]), 'account_publication_bytes': len(account_raw[0]),
              'limits': ['Matched fresh native lifetimes; no in-place ABA claim.',
                         'Source1 ID433/737 selector at heldValue0 only; normal37/2 meaning and allID policy remain unqualified.',
                         'Source0 explicit override absent on wire, no direct native cache read.',
                         'No acquisition, claim, turn-in, reward, earned progression or all-scalar claim.']}
    target = BASE / 'wire-native-proof009.json'
    assert not target.exists()
    target.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps({'sha256': hashlib.sha256(target.read_bytes()).hexdigest(),
                      'generated_replies': 6, 'complete_companions': sum(len(p['companions']) for p in phases)}))


if __name__ == '__main__':
    main()
