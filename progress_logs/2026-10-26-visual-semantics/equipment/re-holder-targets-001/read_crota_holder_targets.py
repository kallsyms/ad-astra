#!/usr/bin/env python3
"""Add the fixed F24 applied-Targets bracket to the accepted owned reader."""
import argparse
import json
from pathlib import Path
import sys
import time

import read_crota_volume_inside as source
import read_crota_volume_source as volume

ORIGINAL = [0xf72adf7f, 33, 94]
NULL = [0x811c9dc5, -1, -1]


def stable_holder(value):
    held = {name: item for name, item in value.items()
            if name not in ('reference', 'targets_mode', 'pending', 'dirty_before', 'dirty_after', 'cache_words', 'unready_reason')}
    cache = list(value['cache_words'])
    # The complete union storage is the measured field. Inactive payload bytes
    # are not independent held leaves; retain them in raw observations only.
    cache[2] = 0
    cache[3] &= 0x00ff0000
    held['non_targets_cache_prefix'] = cache[:4]
    return held


def read_holder(client, survey, result=None):
    if result is None:
        result = {}
    entry, = [item for item in survey['sensors'] if source.key(item) == source.HOLDER]
    result['entry'] = {name: value for name, value in entry.items()
                       if name not in ('initial_pending', 'update_pending')}
    if entry['auth_schema'] != '8080065c' or entry['sense_schema'] != '8080048a':
        raise RuntimeError('wrong fixed holder schema')
    resource, sensor = entry['resource_address'], entry['sensor_address']
    header = volume.words(client, resource, 3)
    result.update(header=header, sensor=sensor, resource=resource)
    if not 0x17d <= header[1] <= 0x10000:
        raise RuntimeError('holder extent does not bound the native authority and dirty byte')
    if volume.words(client, sensor, 4) != [0xf72adf7f, 0x18000036, 0x8080048a, 0x8080065c]:
        raise RuntimeError('holder source/controller schema changed')
    pair = volume.source_pair(client, survey['registry_address'], 0xf72adf7f, 54, False)
    result['source'] = pair
    if pair['pair'][0] != entry['resource_handle'] or pair['receiver'] != resource:
        raise RuntimeError('holder receiver does not own the exact source and full resource handle')
    dirty_before = client.read('read8', resource + 0x17c)
    cache = volume.words(client, resource + 0x110, 24)
    dirty_after = client.read('read8', resource + 0x17c)
    result.update(cache_words=cache, dirty_before=dirty_before, dirty_after=dirty_after)
    if dirty_before not in (0, 1) or dirty_after not in (0, 1):
        raise RuntimeError('holder dirty byte outside source-qualified domain')
    family = (cache[3] >> 24) & 255
    family = family if family < 128 else family - 256
    index = cache[3] & 65535
    index = index if index < 32768 else index - 65536
    reference = [cache[2], family, index]
    result.update(reference=reference, pending=bool(dirty_before or dirty_after))
    if (reference[0] not in (ORIGINAL[0], NULL[0]) or family not in (33, -1) or index not in (94, -1)):
        raise RuntimeError('holder reference outside the two selected source states')
    if reference not in (ORIGINAL, NULL):
        result.update(pending=True, unready_reason='reference words straddle the ordinary authority copy')
    if cache[0] != 0 or cache[1] != 0:
        raise RuntimeError('held holder siblings changed')
    if cache[4] == 0xffffffff:
        mode = 'absent'
    elif cache[4] == 0x80800c8f:
        if cache[8] == 0x80800e32:
            mode = 'all_players'
        elif cache[8] == 0xffffffff:
            mode = 'pending'
            result.update(pending=True, unready_reason='nested selected tag straddled the ordinary authority copy')
        else:
            raise RuntimeError('active player-selector union differs from empty80800e32')
    else:
        raise RuntimeError('unlisted active Targets union')
    result['targets_mode'] = mode
    if reference == ORIGINAL and mode != 'absent':
        raise RuntimeError('authored cleanup cannot retain active Targets')
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('pid', 'start-ticks', 'guardian', 'character'):
        parser.add_argument('--' + name, required=True, type=lambda value: int(value, 0))
    parser.add_argument('--targets', required=True, choices=('authored', 'absent', 'all_players'))
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    if args.output.exists() or not args.output.parent.is_dir():
        raise RuntimeError('exclusive owned output required')
    sys.path.insert(0, '/run/tools')
    from rpcs3_assist_probe import process_identity
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    result = dict(time=time.time(), qualified=False, ready=False, expected_targets=args.targets)
    try:
        identity = args.pid, args.start_ticks
        if process_identity() != identity:
            raise RuntimeError('owned process changed')
        verify_peer(28012, args.pid)
        client = PineClient(28012)
        result['holder_before'] = {}
        before = read_holder(client, catalog(client), result['holder_before'])
        inner_path = args.output.with_name('source-observation.json')
        old_args = sys.argv
        try:
            sys.argv = [str(source.__file__), '--pid', str(args.pid), '--start-ticks', str(args.start_ticks),
                        '--guardian', str(args.guardian), '--character', str(args.character),
                        '--inside', '0', '--output', str(inner_path)]
            source.main()
        finally:
            sys.argv = old_args
        inner = json.loads(inner_path.read_text())
        result['source_observation'] = str(inner_path)
        if not inner['qualified']:
            raise RuntimeError('existing owned source reader refused: ' + str(inner.get('refusal')))
        result['holder_after'] = {}
        after = read_holder(client, catalog(client), result['holder_after'])
        if process_identity() != identity or stable_holder(before) != stable_holder(after):
            raise RuntimeError('holder source, allocation or held authority changed')
        for item in (inner['before'], inner['after']):
            entry = item['entries'][str(source.HOLDER)]
            if entry['resource_address'] != before['resource'] or entry['sensor_address'] != before['sensor']:
                raise RuntimeError('holder binding differs across owned source brackets')
        expected = ORIGINAL if args.targets == 'authored' else NULL
        wanted_mode = 'absent' if args.targets == 'authored' else args.targets
        settled = (before['reference'] == after['reference'] == expected
                   and before['targets_mode'] == after['targets_mode'] == wanted_mode
                   and not before['pending'] and not after['pending'])
        inner['before']['holder'], inner['after']['holder'] = before, after
        result.update(inner)
        result.update(expected_targets=args.targets, before=inner['before'], after=inner['after'],
                      observations=[inner['before'], inner['after']], ready=inner['ready'] and settled,
                      limit='Only the fixed holder Targets union changes during measurement with Filter null; setup/cleanup also restores the authored Filter. Complete F33 Insidefalse, owned F12, source/member/pose proof remain held. Inactive union payload bytes are retained but not interpreted.')
    except Exception as error:
        result['qualified'] = False
        result['refusal'] = repr(error)
    with args.output.open('x') as output:
        json.dump(result, output, indent=2)
        output.write('\n')
    print(json.dumps(dict(output=str(args.output), qualified=result['qualified'], ready=result['ready'], refusal=result.get('refusal'))))
    return 0 if result['qualified'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
