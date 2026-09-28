#!/usr/bin/env python3
"""Compare resolved sparse publications and independently retained authority.

Reference fields, reset flags and unknowns are never normalized. Guardian uses
actual-handler traces; Lair uses the real projector with explicit domain effects
and emitted initial/reset snapshots. This is an opt-in report, not a fixture.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import sensor_records
from audit_encounter_publication import audit, merge_fields
from audit_guardian_dispatch import differences, structure
from audit_mission_scenes import decoded, key
from audit_story_lifecycle import merge
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader


FAMILIES = {1, 2, 32, 40}


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def guardian(before, after, native):
    old, new = audit(before), audit(after)
    changes = []
    for a, b in zip(old['generated_events'], new['generated_events'], strict=True):
        assert (a['input'], a['message_index']) == (b['input'], b['message_index'])
        wire = []
        for x, y in zip(a['targets'], b['targets'], strict=True):
            assert x['name'] == y['name']
            reference_matches = [event['frame'] for event in new['reference_events']
                                 for target in event['targets']
                                 if target['name'] == y['name'] and
                                 target['record']['sha256'] == y['record']['sha256'] and
                                 target['record']['bits'] == y['record']['bits']]
            if x['record']['sha256'] != y['record']['sha256']:
                wire.append(dict(target=y['name'], before_bits=x['record']['bits'], after_bits=y['record']['bits'],
                                 exact_retail_frames=reference_matches,
                                 fields=differences(x['wire'], y['wire'])))
        if wire:
            changes.append(dict(input=b['input'], message_index=b['message_index'], wire=wire))
        assert not differences(a['retained'], b['retained']), 'retained Guardian state changed'
    return dict(before_sha256=digest(before), after_sha256=digest(after),
                reference_source=new['setup'], retained_events_equal=len(new['generated_events']),
                changed_publications=changes,
                retail_checkpoints={name: value.get('differences', value) for name, value in new['checkpoints'].items()},
                additional_families=guardian_optional_families(before, after, native),
                limits=new['limits'])


def guardian_optional_families(before, after, native):
    def messages(path):
        for line in path.read_text().splitlines():
            row = json.loads(line)
            if row['kind'] != 'output_batch' or row['stream'] != 'activity':
                continue
            for index, message in enumerate(row['messages']):
                if message.get('decoded', {}).get('selected_kind') == 5:
                    yield (row['input'], index), structure(message).get('sensor_stream', {}).get('records', [])
    references = []
    for line in after.read_text().splitlines():
        row = json.loads(line)
        if row['kind'] == 'reference_output' and row.get('decoded', {}).get('selected_kind') == 5:
            references.extend((row['frame_order'], r) for r in structure(row).get('sensor_stream', {}).get('records', [])
                              if r['variant'] in (32, 40))
    old, new = RetainedAuthority(native), RetainedAuthority(native)
    changes, compared = [], 0
    for (a_location, a), (b_location, b) in zip(messages(before), messages(after), strict=True):
        assert a_location == b_location
        for x, y in zip(a, b, strict=True):
            assert key(x) == key(y)
            if y['variant'] not in (32, 40):
                continue
            old.apply(x)
            new.apply(y)
            compared += 1
            assert not differences(old.values, new.values), 'retained objective/performance state changed'
            if x['sha256'] != y['sha256']:
                changes.append(dict(input=b_location[0], message_index=b_location[1], key=key(y),
                                    before_bits=x['bits'], after_bits=y['bits'],
                                    exact_retail_frames=[frame for frame, ref in references if key(ref) == key(y) and ref['sha256'] == y['sha256'] and ref['bits'] == y['bits']],
                                    fields=differences(decoded(x, native), decoded(y, native))))
    return dict(compared=compared, retained_equal=True, changed=changes)


class RetainedAuthority:
    def __init__(self, native):
        self.native = native
        self.values = {}
        self.actor_slots = {}

    def apply(self, record):
        identity = key(record)
        value = decoded(record, self.native)
        if value['authority_reset']:
            self.values.pop(identity, None)
            self.actor_slots.pop(identity, None)
        if not value['authority_present']:
            return
        previous = self.values.get(identity)
        update = value['authority']
        if record['variant'] == 2:
            retained = merge_fields(previous or {}, update)
            if 'commands' in update:
                # Native32-slot backing array survives a count decrease.
                slots = self.actor_slots.setdefault(identity, [None] * 32)
                entries = update['commands']['entries']
                for index, entry in enumerate(entries):
                    if entry is not None:
                        slots[index] = copy.deepcopy(entry)
                retained['commands']['entries'] = copy.deepcopy(slots[:len(entries)])
        else:
            # These selected generic families use fixed nested optional fields;
            # counted scalar argument/demand vectors replace the sent active list.
            retained = merge(previous, update)
        self.values[identity] = retained


def records(body):
    return sensor_records(bytes.fromhex(body), True)['records']


def lair(before, after, native):
    left = [json.loads(line) for line in before.read_text().splitlines()]
    right = [json.loads(line) for line in after.read_text().splitlines()]
    retained = RetainedAuthority(native)
    result = []
    for a, b in zip(left, right, strict=True):
        assert a['effect'] == b['effect']
        if b.get('initial'):
            for record in records(b['initial']):
                if record['variant'] in FAMILIES:
                    retained.apply(record)
        changed, touched = [], set()
        reference = {key(r): r for body in b['reference'] for r in records(body)}
        for old_body, new_body in zip(a['generated'], b['generated'], strict=True):
            for x, y in zip(records(old_body), records(new_body), strict=True):
                assert key(x) == key(y)
                identity = key(y)
                if y['variant'] in FAMILIES:
                    retained.apply(y)
                    touched.add(identity)
                if x['sha256'] != y['sha256']:
                    ref = reference.get(identity)
                    changed.append(dict(key=identity, before_bits=x['bits'], after_bits=y['bits'],
                                        exact_retail=bool(ref and ref['sha256'] == y['sha256'] and ref['bits'] == y['bits']),
                                        fields=differences(decoded(x, native), decoded(y, native))))
        checks = {}
        for stage in ('refresh', 'reentry'):
            old_records = {key(r): r for r in records(a[stage])}
            new_records = {key(r): r for r in records(b[stage])}
            before_after = []
            accumulated = []
            for identity in sorted(touched):
                x, y = old_records[identity], new_records[identity]
                if x['sha256'] != y['sha256']:
                    before_after.append(dict(key=identity, fields=differences(decoded(x, native), decoded(y, native))))
                expected = decoded(y, native)['authority']
                delta = differences(retained.values[identity], expected)
                if delta:
                    accumulated.append(dict(key=identity, fields=delta))
            checks[stage] = dict(compared=len(touched), before_after=before_after, accumulated_delta_vs_snapshot=accumulated)
        result.append(dict(effect=b['effect'], changed=changed, checks=checks))
    return dict(before_sha256=digest(before), after_sha256=digest(after), effects=result,
                limits=['Explicit domain effects, not full gameplay eligibility or checkpoint orchestration.',
                        'Initial authority comes from generated scene initialization, never expected retail state.',
                        'Retained comparisons cover squad, actor, objective and performance families.',
                        'Retail comparisons preserve clocks/seeds/unknowns; exact matches are record-level, not S05 grouping.'])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('guardian', 'lair'))
    parser.add_argument('before', type=Path)
    parser.add_argument('after', type=Path)
    parser.add_argument('--elf', type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    if args.elf is None:
        parser.error('--elf is required for independent native descriptor decoding')
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    if args.mode == 'guardian':
        result = guardian(args.before, args.after, native)
    else:
        result = lair(args.before, args.after, native)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(args.output, digest(args.output))


if __name__ == '__main__':
    main()
