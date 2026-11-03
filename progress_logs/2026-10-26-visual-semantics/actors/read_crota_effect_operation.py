#!/usr/bin/env python3
"""Read fixed effect Identifier and sole Operation using the qualified owned/source reader."""
import argparse
import json
from pathlib import Path
import sys
import time

import crota_effect_identifier_context as owned
import read_crota_holder_filter as holder
import read_crota_volume_inside as source
import read_crota_volume_source as volume
import read_player_effect_identifiers as effects


def read_registration(client):
    registry = volume.pointer(client.read('read32', 0x01AA4858), 'predicate callback registry')
    count = client.read('read32', registry)
    if not 1 <= count <= 32:
        raise RuntimeError('predicate callback count outside retained domain')
    rows = [volume.words(client, registry + 4 + i * 8, 2) for i in range(count)]
    selected, = [row for row in rows if row[0] == 0x80800623]
    opd = volume.pointer(selected[1], 'Identifier predicate OPD')
    code, toc = volume.words(client, opd, 2)
    if (code, toc) != (0x00581308, 0x01891798):
        raise RuntimeError('loaded Identifier evaluator differs from exact native source')
    return dict(registry=registry, count=count, selector=selected[0], opd=opd, code=code, toc=toc)


def read_filter(client, entry):
    if source.key(entry) != source.FILTER or entry['auth_schema'] != '80800750' or entry['sense_schema'] is not None:
        raise RuntimeError('wrong exact Identifier F33 controller')
    resource, sensor = entry['resource_address'], entry['sensor_address']
    header = volume.words(client, resource, 3)
    if not 0x2A0 <= header[1] <= 0x10000:
        raise RuntimeError('F33 extent does not bound the complete authority cache')
    if volume.words(client, sensor, 4) != [0xF72ADF7F, 0x2100005E, 0xFFFFFFFF, 0x80800750]:
        raise RuntimeError('Identifier F33 controller header changed')
    linked = volume.resource(client, client.read('read32', resource + 0x104))
    if linked['address'] != sensor:
        raise RuntimeError('Identifier F33 resource/controller link changed')
    before = [client.read('read8', sensor + off) for off in (0x15, 0x42)]
    cache = volume.words(client, resource + 0x110, 0x190 // 4)
    after = [client.read('read8', sensor + off) for off in (0x15, 0x42)]
    if any(value not in (0, 1) for value in before + after):
        raise RuntimeError('F33 pending flags outside Boolean domain')
    first, second, third = resource + 0x120, resource + 0x150, resource + 0x180
    predicates = dict(count=cache[0], first_selector=client.read('read32', first),
                      first_operation=client.read('read8', first + 0x10),
                      second_selector=client.read('read32', second),
                      second_operation=client.read('read8', second + 0x10),
                      inside=client.read('read8', second + 0x11),
                      reference=[client.read('read32', second + 0x14),
                                 client.read('read8', second + 0x18),
                                 client.read('read16', second + 0x1A)],
                      third_selector=client.read('read32', third),
                      third_operation=client.read('read8', third + 0x10),
                      identifier=client.read('read32', third + 0x14))
    if (predicates['count'] not in (2, 3) or predicates['first_selector'] != 0x808008F2
            or predicates['first_operation'] != 0 or predicates['second_selector'] != 0x8080046E
            or predicates['second_operation'] != 1 or predicates['inside'] != 0
            or predicates['reference'] != [0x446CBBEE, 58, 7]):
        raise RuntimeError('Identifier changed the complete held Player/Volume prefix')
    pending = bool(any(before + after))
    if not pending and predicates['count'] == 3:
        if predicates['third_selector'] != 0x80800623 or predicates['third_operation'] not in (0, 1):
            raise RuntimeError('third predicate outside PlayerEffect Operation0/1')
        if predicates['identifier'] != effects.DARKNESS:
            raise RuntimeError('third Identifier differs from fixed e40065e2')
        if (cache[28] != predicates['third_selector']
                or cache[32] >> 24 != predicates['third_operation']
                or cache[33] != predicates['identifier']):
            pending = True  # The reads straddled the allowed setup/Operation copy.
    held = list(cache)
    # Compatibility with the accepted source.main observer's key. It is not an
    # Inside treatment: count and third slot change only during explicit setup
    # or authored cleanup; each active third predicate is independently checked.
    held[0] = 2
    held[28:40] = [0] * 12
    return dict(entry=entry, header=header, sensor_link=linked, cache_words=cache,
                non_inside_cache_words=held, predicates=predicates, pending=pending,
                pending_before=before, pending_after=after)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('pid', 'start-ticks', 'guardian', 'character'):
        parser.add_argument('--' + name, required=True, type=lambda value: int(value, 0))
    parser.add_argument('--operation', type=int, choices=(0, 1), default=0)
    parser.add_argument('--original', action='store_true')
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    if args.output.exists() or not args.output.parent.is_dir() or args.output.is_symlink():
        raise RuntimeError('exclusive owned output required')
    sys.path.insert(0, '/run/tools')
    from rpcs3_sensor_catalog import catalog
    from rpcs3ctl import PineClient
    result = dict(time=time.time(), pid=args.pid, start_ticks=args.start_ticks,
                  guardian=args.guardian, character=f'{args.character:016x}',
                  original=args.original, expected_identifier=effects.DARKNESS, expected_operation=args.operation,
                  qualified=False, ready=False)
    try:
        native_path = args.output.with_name('holder-native.json')
        old_args, old_filter = sys.argv, source.read_filter
        try:
            source.read_filter = read_filter  # One private CLI process; restore even on refusal.
            sys.argv = [str(holder.__file__), '--pid', str(args.pid), '--start-ticks', str(args.start_ticks),
                        '--guardian', str(args.guardian), '--character', str(args.character),
                        '--inside', '0', '--output', str(native_path)]
            holder.main()
        finally:
            sys.argv, source.read_filter = old_args, old_filter
        native = json.loads(native_path.read_text())
        result['owned_source_observation'] = str(native_path)
        if not native['qualified']:
            raise RuntimeError('existing owned source reader refused: ' + str(native.get('refusal')))
        client = PineClient(28012)
        survey = catalog(client)
        result['effect_registration'] = read_registration(client)
        binding = owned.bindings(survey)
        expected = dict(process=[args.pid, args.start_ticks], guardian=args.guardian, character=args.character)
        result['eligible'] = {}
        effects.inspect(client, args.guardian, lambda: owned.context(client, expected, binding), result['eligible'])
        entry, = [e for e in survey['sensors'] if source.key(e) == source.FILTER]
        final_filter = read_filter(client, entry)
        result['final_filter'] = final_filter
        for before in (native['before']['filter'], native['after']['filter']):
            if before['header'] != final_filter['header'] or before['sensor_link'] != final_filter['sensor_link']:
                raise RuntimeError('fixed F33 source changed during eligible-ID read')
            if before['non_inside_cache_words'] != final_filter['non_inside_cache_words']:
                raise RuntimeError('noncontrolled native F33 cache changed during eligible-ID read')
        wanted_count = 2 if args.original else 3
        filters = [native['before']['filter'], native['after']['filter'], final_filter]
        settled = all(not f['pending'] and f['predicates']['count'] == wanted_count
                      and (args.original or f['predicates']['third_operation'] == args.operation) for f in filters)
        if read_registration(client) != result['effect_registration']:
            raise RuntimeError('Identifier callback changed during eligible stream read')
        result.update(native)
        result.update(original=args.original, expected_identifier=effects.DARKNESS, expected_operation=args.operation,
                      eligible=result['eligible'], final_filter=final_filter,
                      qualified=True, ready=native['ready'] and settled and result['eligible']['ready'])
        result['limit'] = ('Complete per-read eligible stream is required, but list/cardinality is not held across phases. '
                           'Independent Darkness source/eligibility and0absence must stay held; controlled Shielded removal is observable.')
    except Exception as error:
        result.update(qualified=False, ready=False, refusal=type(error).__name__ + ': ' + str(error))
    with args.output.open('x') as output:
        json.dump(result, output, indent=2)
        output.write('\n')
    print(json.dumps(dict(output=str(args.output), qualified=result['qualified'], ready=result['ready'], refusal=result.get('refusal'))))
    return 0 if result['qualified'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
