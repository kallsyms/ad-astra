"""Finite descriptor/copy-edge audit; reuse root-reviewed complete packet decodes."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--base', type=Path, default=Path(__file__).parents[2])
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools.resolve()))
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    client = ElfImageClient(args.elf, 0x10000)
    native = NativeSchemaReader(client)
    layouts = {}
    for handle in (0x80800BF9, 0x80800D9E, 0x80800E0A):
        fields, array = native.layout(handle)
        assert array is None
        layouts[f'{handle:08x}'] = [dict(offset=f'{f.object_offset:x}', type=f.type_id,
            has_presence=f.has_presence, bits=f.bit_width, nested=f'{f.nested_handle:08x}') for f in fields]
    for key in ('80800bf9', '80800d9e'):
        field = next(f for f in layouts[key] if f['offset'] == '4')
        assert field['type'] == 1 and not field['has_presence'] and field['nested'] == '80800e0a'
    prior = json.loads((args.base/'environment/goalphase-native-review001.json').read_text())
    spans = []
    for row in prior['native_windows']:
        start, stop = int(row['start'], 16), int(row['stop'], 16)
        raw = bytes(client.read('read8', address) for address in range(start, stop))
        assert raw.hex() == row['raw_hex'] and hashlib.sha256(raw).hexdigest() == row['sha256']
        spans.append({k: row[k] for k in ('start', 'stop', 'bytes', 'sha256')})
    guardian = [dict(frame=r['frame'],time=r['time'],load=r['load'],
        consumed_bits=r['consumed_bits'],zero_padding_bits=r['zero_padding_bits']) for r in prior['rows']]
    assert [r['load']['goal_phase'] for r in guardian] == [2,3,0]
    assert all((r['load']['reference_unknown00'],r['load']['reference_index'],r['load']['reference_hash']) == (1,113,0xeaec2335) for r in guardian)
    old = json.loads((args.base/'infrastructure/cinematic028-lifecycle-existing-evidence-proposal001.json').read_text())
    movie = old['complete_C15_transition_timeline']
    assert [r['phase'] for r in movie] == [1,2,3,0,1,3,0]
    assert all(r['reference'] == dict(control=1,index=17,hash='811c9dc5') for r in movie)
    result = dict(status='pass', native_layouts=layouts, exact_known_native_spans=spans,
        copied_reference='003adfe0..003adff4 copies source+4/+8/+c to local+4/+8/+c; 003ae048..003ae064 submits independent index/hash/control via0035097c.',
        source_binding='Root238 qualified membership schema path/core+5080 and provider thunk; notes/combat-checkpoint-protocol.md qualifies local core+20→manager+490→C15+208.',
        complete_Guardian_memberships=guardian, complete_HeroReturn_C15_transition_timeline=movie,
        existing_full_packet_review_refs=['environment/goalphase-root-existing-review001.json','environment/world-slice-transition-root-existing-review028.json'],
        limits=['No new runtime/trace/media hash, live invocation or fixed-address read.',
                'Server Goal and local transition Reference are distinct records/owners, not aliases to Current or one shared phase.',
                'Control byte and StartTick are retained context only; no new semantics.'])
    destination = Path(__file__).with_name('source-packet-join038.json')
    destination.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='pass',required_reference_fields=2,native_spans=len(spans),Guardian_records=len(guardian),HeroReturn_complete_C15=len(movie))))


if __name__ == '__main__':
    main()
