#!/usr/bin/env python3
"""Seal the completed private holder Filter contrast without changing its originals."""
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
OUT = ROOT / 'probe/holder-filter001'
CASE = OUT / 'case001'
BUNDLE = ROOT / 'bundles/holder-filter001-final001'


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
    assert sha(HOST / 'bin/d1-v2-server-actor-probe-build16') == fixture['source_binary_sha256']

    sys.path.insert(0, str(OUT / 'source-used'))
    from run_crota_holder_filter import held_observation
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
                            actual_reference=value['after']['holder']['reference'],
                            native_targets_selector=value['after']['holder']['cache_words'][4]))
    assert all(member == members[0] for member in members)
    summary = dict(status='passed', observations=len(folders), pose_brackets=len(poses),
                   membership_proofs=len(members), compact_list_reads=len(lists),
                   exact_measured_pose=pose, held_owned_candidate=members[0],
                   all_owned_membership_true=True, held_source_F33_F12_and_non_reference_F24=True,
                   raw_contact_count_distribution=dict(Counter(str(item['count']) for item in lists)),
                   raw_contact_lists_distinct=len({tuple(item['raw']) for item in lists}),
                   visited_conversion_count_distribution=dict(Counter(str(len(item['visited'])) for item in lists)),
                   sets=samples,
                   limits='Native first-match comparison-key membership, not equality of raw contact pointers to Guardian IDs. Unvisited contacts remain raw. Only the holder Filter selector changes; native membership is held support.')
    if (OUT / 'native-summary.json').exists():
        assert load(OUT / 'native-summary.json') == summary
    else:
        save(OUT / 'native-summary.json', summary)

    wire = load(OUT / 'native-original-s05-decode.json')
    trace = ROOT / 'server/traces-holder-filter001/decrypted_bap.jsonl'
    assert sha(trace) == wire['trace_sha256'] and wire['changed_measured_bits'] and all(35 <= bit < 90 for bit in wire['changed_measured_bits'])
    images = []
    for label in ('A-reference-control', 'B-null-filter', 'C-reference-restored', 'Z-authored-original'):
        for suffix in ('00', '01'):
            image = CASE / label / ('original-' + suffix + '.png')
            images.append(dict(phase=label, path=str(image.relative_to(ROOT)), sha256=sha(image),
                               brackets=str((image.parent / ('brackets-' + suffix + '.json')).relative_to(ROOT))))
    receipts = []
    for label in ('capture-original', 'A-reference-control', 'B-null-filter', 'C-reference-restored', 'cleanup-authored-original'):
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
        canonical_case='actors::go.bap.HolderSensorState.Filter', source_id='sym_4a1b39820240c564d3d27221',
        proposed_runtime_case='actors::runtime.f24.holder_filter_shielded', proposed_strength='scoped causal',
        claim='With complete F33 Insidefalse and F12 held, the original holder reference retains Shielded. Only Filter canonical null with Targets absent removes it; restoring the exact original reference restores Shielded.',
        context=closure['result']['identity'],
        recipient=dict(holder='f72adf7f:24:54', filter='f72adf7f:33:94', player='24c67333:12:4', volume='446cbbee:58:7'),
        selection_semantics='Native holder chooses the referenced filter; canonical null falls back to the tagged direct collection. Targets absent enumerates none and prior attached targets are removed. Null is not all players.',
        images=images, receipts=receipts,
        wire=dict(trace=str(trace.relative_to(ROOT)), sha256=sha(trace), decode='probe/holder-filter001/native-original-s05-decode.json',
                  schema='8080065c', sense_schema='8080048a', measured_joins=wire['measured_joins'],
                  record_bits=92, reset=False, sense_present=False, changed_bits=wire['changed_measured_bits'], measured_F33_F12_publications=0),
        native=dict(summary='probe/holder-filter001/native-summary.json', observations=len(folders),
                    membership_proofs=len(members), all_owned_membership_true=True, all_poses_identical=True,
                    held_F33_F12=True, held_Targets_absent=True, applied_original_null_original_reference=True),
        cleanup=dict(authority='probe/holder-filter001/case001/authority-cleanup.json', full_authored_restore=True,
                     native_acknowledged=True, closure='probe/holder-filter001/automatic-closure.json', teardown_codes=[0,0,0,0],
                     stopped_gpu_handback='probe/holder-filter001/stopped-gpu-handback.json'),
        video='client/holder-filter001-original.mp4',
        fixture=dict(source_DB_sha256=fixture['fixture']['source_sha256'], initial_copy_sha256=fixture['fixture']['fixture_sha256'],
                     binary_sha256=fixture['source_binary_sha256'], seed='none',
                     disclosure='Same disclosed typed checkpoint1/access preparation from immutable380c, unchanged loadout/profile/rewards. No health/enemy/contact/progress writes or assists. Prior004 mutable DB/WAL/SHM separately archived before replacing the disposable copy.'),
        source=dict(capsule='source/holder-filter001', deployed='probe/holder-filter001/source-used',
                    independent_reviews=['identity/holder-filter-independent-review002.json','identity/holder-filter-host-independent-review001.json']),
        limits=['Only holder Filter target-source selection in one initialized Abyss recipient. No direct Targets variant, Operation, Inside, Volume reference, multiplayer, damage immunity, strength or completion acceptance.',
                'Complete F33/F12 state and native membership are supporting held conditions, not additional accepted controls. Raw contact pointers are not Guardian IDs.',
                'Displayed Shielded inclusion only; no attack or damage-protection test was performed. Radar sector and tutorial animation are excluded.',
                'The initial offline vector expected resettrue and failed. Corrected tests/receipts reflect ordinary F24 resetfalse without a publisher change. Original failed001 source/check remains retained.',
                'Shared revocable publication permit was independently reviewed and tested after the first guard-review finding. Retained/queued timeout and partial-write plans cannot regain authority.',
                'Initial fixture copy refused a nonempty old WAL before any copy/delete/helper. All prior mutable DB/WAL/SHM bytes were then archived and hashed before creating the new disposable copy.'])
    save(OUT / 'result.json', result)

    BUNDLE.mkdir(exist_ok=False)
    paths = set()
    for directory in (OUT, ROOT / 'source/holder-filter001', ROOT / 'fixture/holder-filter001'):
        paths.update(path for path in directory.rglob('*') if path.is_file() and '__pycache__' not in path.parts)
    paths.add(trace)
    paths.add(ROOT / 'client/holder-filter001-original.mp4')
    for receipt in receipts:
        paths.add(ROOT / 'probe/requests' / (receipt['case_id'] + '.json'))
    ledger = [dict(path=str(path.relative_to(ROOT)), bytes=path.stat().st_size, sha256=sha(path)) for path in sorted(paths)]
    save(BUNDLE / 'artifact-hashes.json', ledger)
    manifest = dict(status='sealed', sealed_at=time.time(), root='a3950x:' + str(ROOT), artifacts=len(ledger),
                    ledger=str((BUNDLE / 'artifact-hashes.json').relative_to(ROOT)), ledger_sha256=sha(BUNDLE / 'artifact-hashes.json'),
                    result='probe/holder-filter001/result.json', result_sha256=sha(OUT / 'result.json'),
                    closure='probe/holder-filter001/automatic-closure.json', trace=dict(path=str(trace.relative_to(ROOT)), sha256=sha(trace)))
    save(BUNDLE / 'manifest.json', manifest)
    print(json.dumps(manifest))


if __name__ == '__main__':
    main()
