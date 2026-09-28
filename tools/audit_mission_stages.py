#!/usr/bin/env python3
"""Compare actual mission emissions before/after S05 application staging.

Preserve ordered record bytes and all header differences. The prior sparse-
publication oracle supplies independent native retained-state checkpoints;
this report does not equate identical final fields with identical callbacks.
"""
import argparse
import hashlib
import json
import struct
from collections import defaultdict
from pathlib import Path

from analyze_story_sensors import sensor_records
from audit_encounter_publication import audit
from audit_guardian_dispatch import differences, structure
from audit_mission_scenes import bindings, decoded, key
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def fingerprint(record):
    return [record['key'], record['variant'], record['index'], record['bits'], record['sha256']]


def inventory(records):
    return [fingerprint(record) for record in records]


def guardian_messages(path):
    result = defaultdict(list)
    for line in path.read_text().splitlines():
        row = json.loads(line)
        if row['kind'] != 'output_batch' or row['stream'] != 'activity':
            continue
        for message in row['messages']:
            if message.get('decoded', {}).get('selected_kind') != 5:
                continue
            stream = structure(message).get('sensor_stream')
            if stream is not None:
                result[row['input']].append(dict(context=message['context'], stream=stream))
    return result


def guardian(before, after, native):
    old, new = guardian_messages(before), guardian_messages(after)
    record_differences, group_changes, sequence_differences = [], [], []
    setups = [next(json.loads(line) for line in path.read_text().splitlines() if json.loads(line)['kind'] == 'setup') for path in (before, after)]
    tokens = [int(setup['issued_service_token'], 16) for setup in setups]
    seed_proofs, unexplained = {}, []
    count = 0
    for input_index in sorted(old.keys() | new.keys()):
        left, right = old[input_index], new[input_index]
        old_groups = [inventory(message['stream']['records']) for message in left]
        new_groups = [inventory(message['stream']['records']) for message in right]
        flat_old = [record for group in old_groups for record in group]
        flat_new = [record for group in new_groups for record in group]
        count += len(flat_new)
        delta = differences(flat_old, flat_new)
        if delta:
            record_differences.append(dict(input=input_index, differences=delta))
            old_records = [r for message in left for r in message['stream']['records']]
            new_records = [r for message in right for r in message['stream']['records']]
            if len(old_records) != len(new_records):
                unexplained.append(dict(input=input_index, reason='record count changed'))
            else:
                for x, y in zip(old_records, new_records):
                    if fingerprint(x) == fingerprint(y):
                        continue
                    proof = explain_spawn_seed(x, y, tokens, native)
                    if proof is None:
                        unexplained.append(dict(input=input_index, before=fingerprint(x), after=fingerprint(y)))
                    else:
                        identity = (proof['key'], proof['generation'])
                        if identity not in seed_proofs:
                            seed_proofs[identity] = dict(**proof, publications=0, first_input=input_index)
                        seed_proofs[identity]['publications'] += 1
                        seed_proofs[identity]['last_input'] = input_index
        if [[r[:4] for r in group] for group in old_groups] != [[r[:4] for r in group] for group in new_groups]:
            def reduced(messages):
                return [dict(context=m['context'], header={k:v for k,v in m['stream'].items() if k != 'records'},
                             records=inventory(m['stream']['records'])) for m in messages]
            group_changes.append(dict(input=input_index, before=reduced(left), after=reduced(right)))
        if left and right and left[-1]['stream']['sequence'] != right[-1]['stream']['sequence']:
            sequence_differences.append(dict(input=input_index, before=left[-1]['stream']['sequence'], after=right[-1]['stream']['sequence']))
    a, b = audit(before), audit(after)
    checkpoints = {}
    for name in sorted(a['checkpoints'].keys() | b['checkpoints'].keys()):
        x, y = a['checkpoints'].get(name, {}), b['checkpoints'].get(name, {})
        if 'generated' in x and 'generated' in y:
            checkpoints[name] = dict(retained_before_after=differences(x['generated']['retained'], y['generated']['retained']),
                                     retail_differences=y['differences'],
                                     after_records=y['generated']['records'],
                                     after_targets=y['generated']['targets'])
        else:
            checkpoints[name] = dict(before_found='generated' in x, after_found='generated' in y)
    return dict(before_sha256=sha(before), after_sha256=sha(after), compared_records=count,
                before_messages=sum(map(len, old.values())), after_messages=sum(map(len, new.values())),
                ordered_record_differences=record_differences, final_sequence_differences=sequence_differences,
                grouping=group_changes, checkpoints=checkpoints,
                issued_tokens=[setup['issued_service_token'] for setup in setups],
                derived_seed_correspondence=list(seed_proofs.values()), unexplained_record_differences=unexplained,
                limits=['Same captured inputs and generated state; grouping changes native application/callback boundaries.',
                        'Contexts and intermediate S05 sequences intentionally differ; final per-input sequence differences are reported explicitly.',
                        'Unknown/default retail differences are retained, not masked. This is not live spawn acceptance.'])


def explain_spawn_seed(old, new, tokens, native):
    if fingerprint(old)[:4] != fingerprint(new)[:4] or new['variant'] != 1:
        return None
    if bindings()[key(new)]['auth_schema'] != '8080071e':
        return None
    a, b = decoded(old, native), decoded(new, native)
    fields = [{f['offset']: f for f in value['authority']} for value in (a, b)]
    if not all(f['44']['present'] and f['48']['present'] for f in fields):
        return None
    generation = fields[0]['44']['value']
    if fields[1]['44']['value'] != generation:
        return None
    expected = []
    for token in tokens:
        value = 2166136261
        for byte in struct.pack('>QIIII', token, int(new['key'],16), new['variant'], new['index'], generation):
            value = ((value ^ byte) * 16777619) & 0xffffffff
        expected.append(value)
    observed = [f['48']['value'] for f in fields]
    seed_index = next(i for i, f in enumerate(b['authority']) if f['offset'] == '48')
    delta = differences(a,b)
    if observed != expected or len(delta) != 1 or delta[0]['path'] != f'$.authority[{seed_index}].value':
        return None
    return dict(key=key(new), schema='8080071e', native_offset='48', generation=generation,
                before_seed=observed[0], after_seed=observed[1], independently_derived=expected)


def lair(before, after):
    old = [json.loads(line) for line in before.read_text().splitlines()]
    new = [json.loads(line) for line in after.read_text().splitlines()]
    rows = []
    for a, b in zip(old, new, strict=True):
        assert a['effect'] == b['effect']
        groups_a = [sensor_records(bytes.fromhex(body), True) for body in a['generated']]
        groups_b = [sensor_records(bytes.fromhex(body), True) for body in b['generated']]
        records_a = [fingerprint(r) for group in groups_a for r in group['records']]
        records_b = [fingerprint(r) for group in groups_b for r in group['records']]
        rows.append(dict(effect=b['effect'], before_messages=len(groups_a), after_messages=len(groups_b),
                         ordered_record_differences=differences(records_a, records_b),
                         refresh_identical=a['refresh'] == b['refresh'], reentry_identical=a['reentry'] == b['reentry'],
                         after=[dict(header={k:v for k,v in group.items() if k != 'records'}, records=inventory(group['records'])) for group in groups_b]))
    return dict(before_sha256=sha(before), after_sha256=sha(after), effects=rows,
                limits=['Explicit actual-projector effects with generated initial state, not full gameplay eligibility or checkpoint admission.',
                        'Byte-identical ordered typed records plus unchanged snapshots preserve resolved fields; callbacks intentionally receive different stages.'])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('guardian', 'lair'))
    parser.add_argument('before', type=Path)
    parser.add_argument('after', type=Path)
    parser.add_argument('--output', required=True, type=Path)
    parser.add_argument('--elf', type=Path)
    args = parser.parse_args()
    if args.mode == 'guardian':
        if args.elf is None: parser.error('guardian requires --elf for native seed correspondence')
        result = guardian(args.before, args.after, NativeSchemaReader(ElfImageClient(args.elf, 0x10000)))
    else:
        result = lair(args.before, args.after)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    if args.mode == 'guardian':
        print('messages',result['before_messages'],result['after_messages'],'record differences',len(result['ordered_record_differences']),'final sequence differences',len(result['final_sequence_differences']),'unexplained',len(result['unexplained_record_differences']))
    else:
        print('effects',len(result['effects']),'changed records',sum(bool(e['ordered_record_differences']) for e in result['effects']),'changed snapshots',sum(not e['refresh_identical'] or not e['reentry_identical'] for e in result['effects']))
    print(sha(args.output))


if __name__ == '__main__':
    main()
