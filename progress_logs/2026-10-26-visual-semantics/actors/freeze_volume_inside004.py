#!/usr/bin/env python3
"""Seal the completed private Inside contrast without changing its originals."""
from collections import Counter
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import time

ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
HOST = Path('/home/nickgregory/d1-visual-semantics-20261026/actors')
OUT = ROOT / 'probe/volume-inside004'
CASE = OUT / 'case004'
BUNDLE = ROOT / 'bundles/volume-inside004-final001'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def load(path):
    return json.loads(path.read_text())


def save(path, value):
    with path.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def main():
    closure = load(OUT / 'automatic-closure.json')
    cleanup = load(CASE / 'authority-cleanup.json')
    assert closure['status'] == 'completed'
    assert [row['code'] for row in closure['teardown']] == [0, 0, 0, 0]
    assert cleanup['wrote'] and cleanup['native_original_ready'] and not cleanup['publication_uncertain']
    states = json.loads(subprocess.check_output(['docker', 'inspect',
        'd1-visual-semantics-actors-20261026-client', 'd1-visual-semantics-actors-20261026-server']))
    assert all(row['State']['Status'] == 'exited' and row['State']['Pid'] == 0 for row in states)
    fixture = load(OUT / 'fixture-launcher.json')
    assert sha(HOST / 'server/server.sqlite') == fixture['fixture']['source_sha256']
    for name, item in fixture['launchers'].items():
        assert sha(HOST / name) == item['before']
    assert sha(HOST / 'bin/d1-v2-server-actor-probe-build15') == fixture['source_binary_sha256']

    sys.path.insert(0, str(OUT / 'source-used'))
    from run_crota_volume_inside import held_observation
    baseline = load(CASE / 'measured-baseline.json')
    held = held_observation(baseline)
    pose = {name: baseline['after']['player'][name] for name in ('address', 'position', 'angles', 'quaternion')}
    folders = sorted(CASE.glob('native-*'))
    samples, members, lists, poses = [], [], [], []
    for directory in folders:
        value = load(directory / 'observation.json')
        assert value['qualified'] and held_observation(value) == held
        for observation in value['observations']:
            actual = {name: observation['player'][name] for name in pose}
            assert actual == pose
            poses.append(actual)
            for side in ('before', 'after'):
                member = observation['volume'][side]['membership']
                assert member['qualified'] and member['member']
                assert member['held'] == held['volume'][side]['membership']
                members.append(member['held'])
                lists.extend(member['lists'])
        samples.append(dict(path=str((directory / 'observation.json').relative_to(ROOT)),
                            ready=value['ready'], expected_inside=value['expected_inside'],
                            actual_inside=value['after']['filter']['predicates']['inside']))
    assert all(member == members[0] for member in members)
    summary = dict(status='passed', observations=len(folders), pose_brackets=len(poses),
                   membership_proofs=len(members), compact_list_reads=len(lists),
                   exact_measured_pose=pose, held_owned_candidate=members[0],
                   all_owned_membership_true=True, held_source_F24_F12_and_non_Inside_F33=True,
                   raw_contact_count_distribution=dict(Counter(str(item['count']) for item in lists)),
                   raw_contact_lists_distinct=len({tuple(item['raw']) for item in lists}),
                   visited_conversion_count_distribution=dict(Counter(str(len(item['visited'])) for item in lists)),
                   sets=samples,
                   limits='Native first-match comparison-key membership, not equality of raw contact pointers to Guardian IDs. Unvisited contacts remain raw. No retrospective 003 membership proof.')
    if (OUT / 'native-summary.json').exists():
        assert load(OUT / 'native-summary.json') == summary
    else:
        save(OUT / 'native-summary.json', summary)

    wire = load(OUT / 'native-original-s05-decode.json')
    trace = ROOT / 'server/traces-volume-inside004/decrypted_bap.jsonl'
    assert sha(trace) == wire['trace_sha256'] and wire['changed_measured_bits'] == [76]
    images = []
    for label in ('A-false-control', 'B-true', 'C-false-restored', 'Z-authored-original'):
        for suffix in ('00', '01'):
            image = CASE / label / ('original-' + suffix + '.png')
            images.append(dict(phase=label, path=str(image.relative_to(ROOT)), sha256=sha(image),
                               brackets=str((image.parent / ('brackets-' + suffix + '.json')).relative_to(ROOT))))
    receipts = []
    for label in ('capture-original', 'A-false-control', 'B-true', 'C-false-restored', 'cleanup-authored-original'):
        path = CASE / (label + '-receipt.json')
        receipt = load(path)
        assert receipt['status'] in ('observed', 'written')
        receipts.append(dict(path=str(path.relative_to(ROOT)), sha256=sha(path), case_id=receipt['case_id'], status=receipt['status']))
    case_ids = {row['case_id'] for row in receipts}
    journal = [line for line in (ROOT / 'probe/receipts.jsonl').read_text().splitlines()
               if json.loads(line).get('case_id') in case_ids]
    assert len(journal) == 9  # One observed capture, plus planned/written for each of four writes.
    completed = [json.loads(line) for line in journal if json.loads(line)['status'] != 'planned']
    assert len(completed) == len(receipts)
    for receipt in receipts:
        original, = [row for row in completed if row['case_id'] == receipt['case_id']]
        assert original == load(ROOT / receipt['path'])
    with (OUT / 'original-probe-receipts.jsonl').open('x') as output:
        output.write('\n'.join(journal) + '\n')

    result = dict(status='completed; awaiting independent root review',
        canonical_case='actors::go.bap.VolumeFilterPredicate.Inside', source_id='sym_d03b78b84a988536a237f69f',
        proposed_runtime_case='actors::runtime.f33.volume_inside_shielded', proposed_strength='scoped causal',
        claim='With one owned member inside the initialized landing volume and Player Include0 followed by Volume Exclude1 held, Inside false retains Shielded, true removes Shielded, and false restores it.',
        context=closure['result']['identity'],
        recipient=dict(filter='f72adf7f:33:94', holder='f72adf7f:24:54', player='24c67333:12:4', volume='446cbbee:58:7',
                       predicates=['Player Include0', 'Volume Exclude1'], effect_entity='8108e13a', modifier='8108e13b'),
        selection_semantics='Inside selects the membership truth value; held Exclude subtracts that selected candidate. Include false does not enumerate a universal outside complement.',
        images=images, receipts=receipts,
        wire=dict(trace=str(trace.relative_to(ROOT)), sha256=sha(trace), decode='probe/volume-inside004/native-original-s05-decode.json',
                  schema='80800750', predicates=['808008f2', '8080046e'], measured_joins=wire['measured_joins'],
                  record_bits=132, reset=True, sense_schema=None, changed_bits=[76], measured_F24_F12_publications=0),
        native=dict(summary='probe/volume-inside004/native-summary.json', observations=len(folders),
                    membership_proofs=len(members), all_owned_membership_true=True, all_poses_identical=True),
        cleanup=dict(authority='probe/volume-inside004/case004/authority-cleanup.json', full_authored_restore=True,
                     native_acknowledged=True, closure='probe/volume-inside004/automatic-closure.json', teardown_codes=[0,0,0,0],
                     stopped_gpu_handback='probe/volume-inside004/stopped-gpu-handback.json'),
        video='client/volume-inside004-original.mp4',
        fixture=dict(source_DB_sha256=fixture['fixture']['source_sha256'], initial_copy_sha256=fixture['fixture']['fixture_sha256'],
                     binary_sha256=fixture['source_binary_sha256'], seed='none',
                     disclosure='Disposable typed unearned checkpoint1 plus the exact disclosed native-history/account-offer access changes. All other profile/loadout/talent/equipment/reward rows held; no enemy, health, progress or contact writes and no assists.'),
        source=dict(membership='source/volume-filter-inside003', deployed='probe/volume-inside004/source-used',
                    independent_review='presentation/inside-membership-independent-review004.json'),
        limits=['Exact initialized volume and one owned solo candidate; no multiplayer, universal outside-set, reference, Operation enum, immunity or damage-protection claim.',
                'Raw contact pointers, packed indices and native comparison keys are separate namespaces. Candidate and contact conversions independently produce the held matching key.',
                'Only displayed Shielded inclusion is tested; no Square, ordinary damage or completion was exercised.',
                'Radar sector, tutorial icon animation and ambient rendering differences are excluded from the field claim.',
                '001/002 remain setup-only. 003 retains partial A/B and a whole-list guard refusal, without completed UI reversal or retrospective membership attribution.',
                'Initial 004 display helper invocation used host rather than guest journal path and refused without mutation; the actual healthy display/warning was qualified in the same launch.'])
    save(OUT / 'result.json', result)

    BUNDLE.mkdir(exist_ok=False)
    paths = set()
    for directory in (OUT, ROOT / 'source/volume-filter-inside001', ROOT / 'source/volume-filter-inside003',
                      ROOT / 'source/volume-filter-inside004', ROOT / 'fixture/volume-inside004'):
        paths.update(path for path in directory.rglob('*') if path.is_file() and '__pycache__' not in path.parts)
    paths.add(trace)
    paths.add(ROOT / 'client/volume-inside004-original.mp4')
    for receipt in receipts:
        paths.add(ROOT / 'probe/requests' / (receipt['case_id'] + '.json'))
    ledger = [dict(path=str(path.relative_to(ROOT)), bytes=path.stat().st_size, sha256=sha(path)) for path in sorted(paths)]
    save(BUNDLE / 'artifact-hashes.json', ledger)
    manifest = dict(status='sealed', sealed_at=time.time(), root='a3950x:' + str(ROOT), artifacts=len(ledger),
                    ledger=str((BUNDLE / 'artifact-hashes.json').relative_to(ROOT)), ledger_sha256=sha(BUNDLE / 'artifact-hashes.json'),
                    result='probe/volume-inside004/result.json', result_sha256=sha(OUT / 'result.json'),
                    closure='probe/volume-inside004/automatic-closure.json', trace=dict(path=str(trace.relative_to(ROOT)), sha256=sha(trace)))
    save(BUNDLE / 'manifest.json', manifest)
    print(json.dumps(manifest))


if __name__ == '__main__':
    main()
