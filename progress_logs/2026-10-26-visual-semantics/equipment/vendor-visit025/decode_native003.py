"""Consume complete offline publications and isolate the fixed vendor counter."""
import hashlib
import importlib.util
import json
from pathlib import Path


BASE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location(
    'level_codec', BASE.parent / 'character-level024/decode_native002.py')
CODEC = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(CODEC)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    producer = BASE / 'producer001.json'
    data = json.loads(producer.read_text())
    elf = CODEC.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = CODEC.NativeSchemaReader(CODEC.ElfImageClient(elf, 0x10000))
    phases, trees, body_sets = [], [], []
    for phase, messages in (
        ('before', [{'id': 0x7b, 'payload_hex': data['initial_publication_hex']}]),
        ('after', data['messages']),
    ):
        records, target, bodies = [], None, {}
        for message in messages:
            if message['id'] != 0x7b:
                continue
            raw = bytes.fromhex(message['payload_hex'])
            for parent in CODEC.parse_bap7b_payload(message, raw):
                for child in parent.children:
                    assert child.payload, 'partial visit must not retire any owned item'
                    key = f'{child.key:016x}'
                    schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                    if schema is None:
                        schema = native.client.schema_handle_for_token(child.token)[0]
                    bits = CODEC.Reader(child.payload)
                    tree = native.read(bits, schema)
                    consumed, padding = bits.nbit, bits.remaining()
                    assert 0 <= padding < 8 and bits.u(padding) == 0
                    record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                              'token': f'{child.token:08x}', 'key': key, 'bytes': len(child.payload),
                              'sha256': sha(child.payload), 'schema': f'{schema:08x}',
                              'consumed_bits': consumed, 'zero_padding_bits': padding}
                    records.append(record)
                    if schema == 0x80801732:
                        bodies[key] = child.payload
                        if key == data['quest_key']:
                            target = tree
                    if schema == 0x80801714 and tree[12]['present']:
                        values = [row[0]['value'] - 0x80000000 for row in tree[12]['value']]
                        assert len(values) == 1024
                        assert values == json.loads(data[phase]['character']['progression_json'])['native_values']
                        record['all1024_native_values_equal_snapshot'] = True
        assert target is not None and target[3]['value'] == 0x98c8
        counters = [row[0]['value'] - 0x80000000 for row in target[6]['value']]
        assert counters == ([0] * 8 if phase == 'before' else [0, 1, 0, 0, 0, 0, 0, 0])
        phases.append({'phase': phase, 'records': records, 'target_root6': counters})
        trees.append(target)
        body_sets.append(bodies)
    left, right = trees
    assert left[:6] + left[7:] == right[:6] + right[7:]
    before, after = body_sets
    assert set(before) == set(after)
    changed = [key for key in before if before[key] != after[key]]
    assert changed == [data['quest_key']]
    a, b = before[changed[0]], after[changed[0]]
    assert len(a) == len(b)
    differing_bits = [i * 8 + bit for i, (x, y) in enumerate(zip(a, b))
                      for bit in range(8) if (x ^ y) & (1 << (7 - bit))]
    assert len(differing_bits) == 1
    initial_character, final_character = [data[p]['character'] for p in ('before', 'after')]
    assert initial_character == final_character
    output = {'id': 'vendor-visit025-native003',
              'status': 'complete_offline_native_bodies_consumed_fixed_counter_only',
              'producer_sha256': sha(producer.read_bytes()), 'decoder_ELF_sha256': sha(elf.read_bytes()),
              'phases': phases, 'complete_nonempty_records': sum(len(p['records']) for p in phases),
              'same_owned_item_key_set': True, 'sole_changed_item': changed[0],
              'item_body_differing_bits': differing_bits,
              'target_tree_held_except_root6': True,
              'all_other_item_bodies_exactly_held': len(before) - 1,
              'character_full_snapshot_held': True, 'source85_stage_held': 100,
              'scope': 'Fixed Cryptarch37/event0/action0/sale-1 credits objective2710688367 only. Offline harness ACK; no native UI, vendor-open/proximity or completed quest claim.'}
    path = BASE / 'native-proof003.json'
    assert not path.exists()
    path.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps({'records': output['complete_nonempty_records'],
                      'item_body_differing_bits': differing_bits, 'sha256': sha(path.read_bytes())}))


if __name__ == '__main__':
    main()
