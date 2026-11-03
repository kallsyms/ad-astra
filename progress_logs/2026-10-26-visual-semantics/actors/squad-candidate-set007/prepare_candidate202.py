"""Prepare the existing owned CandidateSet block after ordinary Current32 readiness.

No field publication or memory write. The resulting view is a draft until the
controller owner actually reviews the original model image.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--ram', type=Path, required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--client', required=True)
    parser.add_argument('--server', required=True)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--source-receipt', type=Path, required=True)
    args = parser.parse_args()
    root, ram = args.root.resolve(), args.ram.resolve()
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    from analyze_story_sensors import sensor_records
    import call_candidate159 as caller
    source = json.loads(args.source_receipt.read_text())
    environment = json.loads((root / 'runtime-env.json').read_text())
    guest = ['docker', 'exec']
    for key, value in sorted(environment.items()):
        guest += ['-e', key + '=' + value]
    pythonpath = '/run/tools:/run/observers/actors/squad-candidate-set007:/run/observers/actors/ai-objective-reference003'
    guest += ['-e', 'PYTHONPATH=' + pythonpath, args.client]
    observed, binding_file = root / 'evidence/prepared011.json', root / 'evidence/native-binding011.json'
    if observed.exists() or binding_file.exists():
        raise RuntimeError('fresh preparation outputs required; do not overwrite an earlier observation')
    subprocess.run(guest + ['python3', '/run/observers/actors/squad-candidate-set007/read_candidate137.py',
                   '--pid', str(args.pid), '--character', '2000000021f35ec8',
                   '--output', '/run/evidence/prepared011.json', '--prepare', '/run/evidence/native-binding011.json'],
                   check=True, timeout=20)
    binding = json.loads(binding_file.read_text())
    native = json.loads(observed.read_text())
    member = caller.selected_member(native, '810964df')
    if not native['qualified'] or member is None:
        raise RuntimeError('exact owned Knight-template baseline not ready; no field action')
    trace = ram / 'traces/decrypted_bap.jsonl'
    connections = set()
    for line in trace.read_text().splitlines():
        row = json.loads(line)
        if row.get('kind') != 'bap_frame' or row.get('direction') != 'server_to_client' or row.get('id') != 9:
            continue
        payload = bytes.fromhex(row['payload_hex'])
        if len(payload) < 17 or int.from_bytes(payload[9:13], 'big') != 5:
            continue
        if len(payload) != 17 + int.from_bytes(payload[13:17], 'big'):
            raise RuntimeError('incomplete original S05 envelope')
        frame = sensor_records(payload[17:])
        if any((record['key'], record['variant'], record['index']) == ('cbf226c5', 1, 31)
               for record in frame['records']):
            connections.add(row['conn_index'])
    if len(connections) != 1:
        raise RuntimeError('one actual follow-up31 activity connection required')
    connection = connections.pop()
    with (trace.parent / f'connection-{connection:03}.bap.jsonl').open() as stream:
        header = json.loads(stream.readline())
    if header.get('server') != '172.30.185.10:30001':
        raise RuntimeError('actual selected record is not on the owned activity endpoint')
    endpoint = header['client']
    logs = subprocess.check_output(['docker', 'logs', args.server], text=True, stderr=subprocess.STDOUT)
    sessions = re.findall(r'session_id=(activity-[\w-]+) role=activity remote=' + re.escape(endpoint) + r'\b', logs)
    if len(set(sessions)) != 1:
        raise RuntimeError('one exact server session/connection join required')
    proof = dict(pid=args.pid, start_ticks=binding['process'][1], guardian=binding['guardian'],
                 binding_file=str(binding_file), container_binding='/run/evidence/native-binding011.json',
                 environment_file=str(root / 'runtime-env.json'),
                 native_elf='/run/user/1000/d1-crota-candidate203-252/native/EBOOT.1.24.ca.elf',
                 client_container=args.client, observer_directory='/run/observers/actors/squad-candidate-set007',
                 observer_pythonpath=pythonpath, session_id=sessions[0], activity_connection=connection,
                 trace_path=str(trace), source_digest=source['source_digest'], binary_sha256=source['binary_sha256'],
                 host_observation_directory=str(ram / 'observations'), container_observation_directory='/run/observations')
    # This executes the actual deployed publisher's complete read-only scope
    # predicate against its current admitted primary, before any field block.
    from call_support009 import exchange
    scope_request = dict(case_id='ACTORS-CANDIDATE-deployment-inspect-' + str(args.pid),
                         action='inspect', scope='activity', domain='squad', catalog='crotas-end',
                         registry=0xCBF226C5, family=1, sensor_name='sq_knights_cleaver_left',
                         expected_session_id=sessions[0], deadline_unix_milli=int((time.time() + 5) * 1000))
    scope_receipt = exchange(root, proof, scope_request, root / 'evidence')
    context = scope_receipt['result']
    if (context.get('session_id') != sessions[0] or context.get('character_key') != '2000000021f35ec8'
            or context.get('catalog') != 'crotas-end' or context.get('current', {}).get('Index') != 32
            or context.get('current', {}).get('Ordinal') != 32):
        raise RuntimeError('deployed full scope/current/live selected identity differs')
    state = context['states']['cbf226c5:1:31']
    if state.get('Generation') != 1 or state.get('DesiredMemberCounts') != [1] or state.get('MemberSelection', {}).get('CandidateSet') != 0:
        raise RuntimeError('deployed source baseline differs from native candidate binding')
    proof['deployment_full_scope_inspect'] = scope_receipt
    image = ram / 'observations/view011.png'
    subprocess.run(guest + ['python3', '/run/tools/rpcs3ctl.py', 'screenshot', '/run/observations/view011.png', '--full-screen'],
                   check=True, timeout=5)
    view = dict(process=binding['process'], guardian=binding['guardian'], template='810964df', member=member,
                observed_unix=time.time(), image=str(image), image_sha256=hashlib.sha256(image.read_bytes()).hexdigest(),
                visible_member_reviewed=False,
                review_limit='Draft only: owner must identify the actual rendered model against this exact native member/camera context before setting true.')
    (root / 'evidence/proof011.json').write_text(json.dumps(proof, indent=2) + '\n')
    (root / 'evidence/view011-draft.json').write_text(json.dumps(view, indent=2) + '\n')
    print(json.dumps({'status': 'native_and_original_ready_for_model_review', 'process': binding['process'],
                      'connection': connection, 'member': member, 'view_draft': str(root / 'evidence/view011-draft.json')}))


if __name__ == '__main__':
    main()
