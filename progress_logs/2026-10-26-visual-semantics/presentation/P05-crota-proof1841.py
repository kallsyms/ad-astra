#!/usr/bin/env python3
"""Seal the finite Crota Kills HUD fixture from its closed original artifacts."""
import hashlib
import json
from pathlib import Path

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/crota-model1824')
RAM = Path('/dev/shm/d1-crota-scoreboard1783-234')
WINDOW = RAM/'evidence1824/window1838'
BINARY = 'e31e4462ae813f4f8d8fec5b1a4ee972df03d5595b0b137e48c8da38fc755b3d'
CHARACTER = 0x2000000021f35ec8


def pin(path):
    raw = path.read_bytes()
    return dict(path=str(path), bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest())


def main():
    run = json.loads((WINDOW/'caller-result.json').read_text())
    whole = json.loads((ROOT/'evidence/whole1840.json').read_text())
    close = json.loads((ROOT/'evidence/closure1839.private.json').read_text())
    assert run['status'] == 'captured' and run['error'] is None
    assert run['setup_request_attempted'] and run['finish_request_attempted'] and run['setup_request_retries'] == 0
    for key in ('setup_receipt', 'finish_receipt'):
        assert run[key]['status'] == 'written' and run[key]['binary_sha256'] == BINARY
    scope = run['qualified_context']
    assert scope['character_key'] == f'{CHARACTER:016x}' and scope['selection']['ActivityHash'] == 1836893116
    assert (scope['current']['Index'], scope['epoch'], scope['generation'], scope['occurrence']) == (32, 0, 1, 1)
    native = [run[key] for key in ('model_barrier', 'results_native_before_tab', 'results_native_after_tab')]
    wanted = [0.0]*23
    wanted[1] = 8.0
    for row, phase in zip(native, (3, 7, 7)):
        assert row['native_statistics'] == wanted and row['basic_value'] == 8 and row['basic_count'] == 1
        assert row['character'] == f'{CHARACTER:016x}' and row['values_held'] and row['phase'] == phase
        assert (row['definition_handle'], row['descriptor_count'], row['kills_descriptor'], row['configuration']) == ('80aae242', 15, 1, '811c9dc5')
        assert row['memory_writes'] == row['guest_calls'] == 0
    assert native[0]['ready'] and native[0]['dirty'] == 0
    # Results freezes rebuilding. Its later clock publications dirty the F15
    # wrapper without changing the already-built displayed8; retain that fact.
    assert all(not row['ready'] and row['dirty'] == 1 for row in native[1:])
    for key in ('model_root', 'model_address', 'definition_address'):
        assert len({row[key] for row in native}) == 1
    statistics, retained_character = [], None
    for update in whole['updates']:
        for target in update['targets']:
            if target['record']['variant'] != 15:
                continue
            assert target['consumed'] == target['record']['bits'] and 0 <= target['padding'] <= 7
            for row in target['summary']['players']:
                if row['character'] is not None:
                    retained_character = row['character']
                if row['statistics'] is not None:
                    assert retained_character == CHARACTER
                    statistics.append(dict(frame=update['frame'], time=update['time'], sequence=update['sequence'],
                                           reset=target['reset'], statistics=row['statistics']))
    assert len(statistics) == 5 and all(row['statistics'] == [0.0]*23 for row in statistics[:-1])
    assert statistics[-1]['statistics'] == wanted
    results = [update for update in whole['updates'] if any(target.get('summary', {}).get('phase') == 7 for target in update['targets'])]
    assert len(results) == 1
    assert statistics[-1]['time'] < native[0]['started_unix'] < native[0]['finished_unix'] < results[0]['time']
    originals = [row for row in run['originals'] if row['path'].endswith(('results-3.png', 'mission-summary.png'))]
    assert len(originals) == 2
    image_pins = []
    for row in originals:
        path = WINDOW/Path(row['path']).name
        selected = pin(path)
        assert selected['sha256'] == row['sha256']
        image_pins.append(dict(selected, start=row['start'], end=row['end']))
    assert native[1]['finished_unix'] < originals[1]['start'] < originals[1]['end'] < native[2]['started_unix']
    for state in close['states'].values():
        assert not state['Running'] and state['Pid'] == 0 and not state['OOMKilled']
    status, = [json.loads(step['stdout']) for step in close['steps'] if step['label'] == 'native-status']
    assert status['processes'] == [] and status['tracked_pid'] is None
    assert all(step['exit'] == 0 for step in close['steps'])
    selected_paths = [ROOT/'staged1824.private.json', ROOT/'evidence/caller1838.json', WINDOW/'caller-result.json',
        WINDOW/'model-binding.json', WINDOW/'model-001.json', ROOT/'evidence/whole1840.json',
        ROOT/'evidence/closure1839.private.json', ROOT/'server/closed1839.sqlite', RAM/'bin/server1796']
    result = dict(id='P05-crota-native-proof1841', status='positive_HUD_fixture_closed',
        scope='Normal1752 exact Crota layout maps common mission Kills8 to descriptor1; both Activity Rewards and Crota Mission Summary visibly show8. Private disclosed HUD setup, not earned gameplay or rewards.',
        selection=scope['selection'], character=f'{CHARACTER:016x}', statistics_history=statistics,
        stats_to_results_seconds=results[0]['time']-statistics[-1]['time'], native_samples=native,
        actual_originals=image_pins, pins=[pin(path) for path in selected_paths],
        whole_decode=dict(path=str(ROOT/'evidence/whole1840.json'), sha256=pin(ROOT/'evidence/whole1840.json')['sha256'],
            stat_frame=statistics[-1]['frame'], results_frame=results[0]['frame'],
            elf_sha256=whole['elf_sha256'], limits=whole['limits']),
        closure=dict(all_owned_closed=True, no_memory_writes=True, no_guest_calls=True, no_assists=True,
            original_scoreboard_retained=True, live_Results_restore=False,
            reason='Results stops the gameplay clock; owned shutdown clears transient HUD state. No unsupported running-clock restore was attempted.'),
        history=['1790 showed0 on both tabs after2.332ms stats-to-Results; its native cache was unobserved. No wire overwrite was found.',
                 '1819 statistics-only publication succeeded, then new unqualified+14 header assertions refused before Results. OriginalF15 restore1821 written and runtime closed.',
                 '1822 corrects only that reader-class assumption using existing signed lookup and fresh full registration/link fences; independent equipment244 clear.'],
        limits=['No earned8 kills, raid completion, new reward grant or raid mechanic-counter claim.',
                'No causal claim that cache freezing alone explains1790; current actual barrier and8 originals establish this fixture.',
                'No new statistics11/20 meaning or grade; only known matching Kills descriptor is mapped.',
                'Later phase7 dirty1/readyfalse is retained; it is not a failed source/ownership read or a new Playing barrier.'])
    output = ROOT/'evidence/native-proof1841.json'
    with output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(output=str(output),sha256=pin(output)['sha256'],pins=len(result['pins']),originals=len(image_pins),
        stat_frame=statistics[-1]['frame'],results_frame=results[0]['frame'],all_closed=True)))


if __name__ == '__main__':
    main()
