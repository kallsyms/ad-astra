#!/usr/bin/env python3
"""Reproduce the qualified Actor37 association and separately retain partial B."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def load(path):
    return json.loads(path.read_text())


def field(fields, offset):
    item, = [item for item in fields if item['offset'] == offset]
    assert item['present']
    return item['value']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()
    here = Path(__file__).resolve().parent
    repo = next(parent for parent in here.parents if (parent / 'tools').is_dir())
    sys.path[:0] = [str(repo / 'tools'), str(here.parent / 'runnable118')]
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    from analyze_story_sensors import sensor_records
    from sequence118 import held_native

    elf_hash = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_hash == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    decoder = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    originals = ['qualification120.json', 'initial-actor-attempt0.json',
                 'A-same-actor-before-attempt0.json', 'A-same-actor-applied-attempt0.json',
                 'B-null-before-attempt0.json']
    observations = [load(here / name) for name in originals]
    first = observations[0]
    for sample in observations:
        assert sample['qualified'] is True and sample['phase'] == 'actor'
        assert sample['process'] == first['process']
        assert sample['observations'][0] == sample['observations'][1]
        assert held_native(sample) == held_native(first)
        native = sample['native']
        assert native['filter_reference'][0] == 0x51D22AA9
        assert native['filter_reference'][1] & 0xFF00FFFF == 0x02000025
        assert len(native['recipients']) == 1 and native['target_member'] is True
        assert native['recipients'][0]['target_entity'] == native['actor']['entity']

    streams = load(here / 'original-streams120.json')
    decoded = []
    for row, expected in zip(streams['rows'], [(0x51D22AA9, 2, 37), (0x811C9DC5, -1, -1)]):
        stream = sensor_records(bytes.fromhex(row['body_hex']), True)
        target, = [record for record in stream['records']
                   if (record['key'], record['variant'], record['index']) == ('51d22aa9', 33, 61)]
        assert all(record is target or record['variant'] == 15 for record in stream['records'])
        bits = Bits(bytes.fromhex(target['payload_hex']))
        assert (bits.u(1), bits.u(1)) == (1, 1)
        tree = decoder.read(bits, 0x80800750)
        assert bits.pos == target['bits'] == 96
        vector = field(tree, '0')
        assert field(vector, '0') == 1
        entry, = field(vector, '10')
        tagged = field(entry, '30')
        assert tagged['handle'] == '8080091d'
        assert field(tagged['fields'], '0') - 1 == 0
        reference = field(tagged['fields'], '4')
        actual = (field(reference, '0'), field(reference, '4') - 1, field(reference, '6') - 32768)
        assert actual == expected
        decoded.append(dict(context=row['context'], sent_at=row['frame_ts'],
                            target=target, reference=list(actual), full_native_tree=tree))

    refused = load(here / 'B-null-applied-attempt0.json')
    summary = load(here / 'actor118-block-summary.json')
    assert not refused['qualified'] and 'native' not in refused
    assert refused['refusal'] == 'received Actor reference differs from the requested phase'
    assert summary['completed'] is False and summary['cleanup']['restored'] is False
    assert [entry['label'] for entry in summary['requests']] == [
        'capture-original', 'A-same-actor', 'B-null']
    result = dict(scope='Observed Actor37 -> full entity -> actual holder-linked target association only',
                  elf_sha256=elf_hash, observations=len(observations),
                  actor=first['native']['actor'], recipients=first['native']['recipients'],
                  original_trace_sha256=streams['original_trace_sha256'], streams=decoded,
                  B_read_after_sent_seconds=refused['time'] - decoded[1]['sent_at'],
                  B_limit='Raw mismatching native reference was not retained. Prior A versus foreign value is unknown. No removal, A2, restoration or pixel claim.',
                  result='Qualified initial/same-Actor association; causal contrast incomplete')
    if args.output:
        with args.output.open('x') as output:
            json.dump(result, output, indent=2)
            output.write('\n')
    payload = json.dumps(result, sort_keys=True, separators=(',', ':')).encode()
    print(json.dumps(dict(observations=len(observations), complete_native_records=len(decoded),
                          result_sha256=hashlib.sha256(payload).hexdigest(),
                          B_read_after_sent_seconds=result['B_read_after_sent_seconds'])))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
