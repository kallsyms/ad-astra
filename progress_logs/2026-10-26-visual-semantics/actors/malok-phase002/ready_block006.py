"""Join the prepared native/view evidence and run the once-only phase2 block."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--view-command', type=Path, required=True)
    parser.add_argument('--image', type=Path, required=True)
    parser.add_argument('--run-id', required=True)
    args = parser.parse_args()
    root = args.root.resolve(strict=True)
    if not args.run_id.replace('-', '').isalnum() or not 1 <= len(args.run_id) <= 24:
        raise ValueError('one simple fresh run ID required')
    if (root / 'evidence' / ('phase-' + args.run_id)).exists():
        raise FileExistsError('the existing field block must never be replayed')
    sys.path[:0] = [str(root / 'tools'), str(root / 'local-tools')]
    from call_scalar_support001 import exchange
    binary = root / 'bin/d1-v2-server-malok-phase2-001'
    digest = hashlib.sha256(binary.read_bytes()).hexdigest()
    if digest != 'ce6bec9fd87716e64110102124122c3b7c265ae27923929305272d9054d26aaf':
        raise RuntimeError('frozen private binary differs')
    proof = dict(binary_sha256=digest,
                 source_digest='19bcaa2d2b5e79778f6c1956a901abf5c813207f1c65989858e454d325bc660d')
    request = dict(case_id='ACTORS-MALOK-PHASE2-inspect-' + args.run_id,
                   scope='activity', domain='malok_phase2', action='inspect',
                   catalog='blighted-chalice', registry=0x41A5545B, family=2,
                   sensor_name='sq_kingpin_boss__knight',
                   deadline_unix_milli=int((time.time() + 6) * 1000))
    context = exchange(root, proof, request, root / 'evidence/setup001')['result']
    native = json.loads((root / 'evidence/client001/native005.json').read_text())
    binding = json.loads((root / 'evidence/client001/binding005.json').read_text())
    connections = []
    for path in (root / 'evidence/server001/traces').glob('connection-*.bap.jsonl'):
        with path.open() as source:
            header = json.loads(source.readline())
        if (header.get('client', '').rsplit(':', 1)[0] == '172.30.233.20'
                and header.get('server') == '172.30.233.50:30001'):
            connections.append(int(path.name.split('-')[1].split('.')[0]))
    if len(connections) != 1:
        raise RuntimeError('one exact owned activity connection required')
    proof.update(binding['context'])
    proof.update(session_id=context['session_id'], activity_connection=connections[0],
                 trace_path=str(root / 'evidence/server001/traces/decrypted_bap.jsonl'),
                 native_elf=str(root / 'offline-fixtures/EBOOT.c096.elf'),
                 environment_file=str(root / 'runtime-environment001.json'),
                 client_container='d1-visual-semantics-malok-phase002-client',
                 container_binding='/run/evidence/client001/binding005.json',
                 actor_identity=native['sample']['actor_identity'])
    proof_path = root / 'evidence/client001' / ('proof-' + args.run_id + '.json')
    with proof_path.open('x') as output:
        json.dump(proof, output, indent=2)
    shot = json.loads(args.view_command.read_text())
    if shot['returncode'] != 0:
        raise RuntimeError('qualified original screenshot command failed')
    # The sole controller operator invokes this only after reviewing the image
    # and actual ordinary attacks; the frozen caller enforces its freshness.
    view = dict(context={key: proof[key] for key in ('pid', 'start_ticks', 'guardian')},
                actor_identity=proof['actor_identity'], whole_boss_visible=True,
                ordinary_boss_attack_at_owned_player_observed=True, player_attacks_off=True,
                observed_unix=shot['finished_unix'], image=str(args.image),
                image_sha256=hashlib.sha256(args.image.read_bytes()).hexdigest())
    view_path = root / 'evidence/client001' / ('view-' + args.run_id + '.json')
    with view_path.open('x') as output:
        json.dump(view, output, indent=2)
    command = ['python3', str(root / 'local-tools/call_phase001.py'), '--root', str(root),
               '--proof', str(proof_path), '--tools', str(root / 'tools'),
               '--view', str(view_path), '--run-id', args.run_id]
    with (root / 'evidence/setup001' / ('caller-' + args.run_id + '.stdout')).open('xb') as output, \
            (root / 'evidence/setup001' / ('caller-' + args.run_id + '.stderr')).open('xb') as error:
        result = subprocess.run(command, stdout=output, stderr=error)
    print(json.dumps(dict(returncode=result.returncode,
                          result=str(root / 'evidence' / ('phase-' + args.run_id) / 'result.json'))))
    return result.returncode


if __name__ == '__main__':
    raise SystemExit(main())
