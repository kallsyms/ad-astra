"""Candidate353 deployment wrapper; frozen reader/publisher code is unchanged."""
import argparse
import fcntl
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate353')
RAM = Path('/dev/shm/d1-candidate353-252')
CLIENT = 'd1-candidate353-client'
SERVER = 'd1-candidate353-server'
OBS = '/run/observers/actors/squad-candidate-set007'
READY = '/run/observations/ready331'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=('prepare', 'close'))
    parser.add_argument('--pid', type=int)
    args = parser.parse_args()
    if args.action == 'prepare' and not args.pid:
        parser.error('--pid is required for prepare')
    environment = json.loads((ROOT / 'runtime-env.json').read_text())
    environment['PYTHONPATH'] = '/run/tools:' + OBS + ':/run/observers/actors/ai-objective-reference003'
    guest = ['docker', 'exec']
    for key, value in sorted(environment.items()):
        guest += ['-e', key + '=' + value]
    guest += [CLIENT]
    records = []

    def run(label, command, timeout, check=True):
        started = time.time()
        try:
            result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
            record = dict(label=label, command=command, started_unix=started, finished_unix=time.time(),
                          returncode=result.returncode, stdout=result.stdout, stderr=result.stderr)
            records.append(record)
            if check and result.returncode:
                raise RuntimeError(label + ': ' + result.stderr[-1500:])
            return result
        except subprocess.TimeoutExpired as error:
            records.append(dict(label=label, command=command, started_unix=started,
                                finished_unix=time.time(), timeout=timeout))
            if check:
                raise RuntimeError(label + ' timed out') from error

    def close():
        # Never research a refused setup while the owned client is exposed.
        cleanup = '/run/observations/cleanup331-' + str(time.time_ns()) + '.json'
        run('guarded_assist_restore', guest + ['python3', OBS + '/cleanup_assist158.py',
            '--ready', READY, '--output', cleanup], 14, False)
        run('pad_clear', guest + ['python3', '/run/tools/rpcs3ctl.py', 'pad', 'clear', '--all'], 2, False)
        run('standard_native_stop', guest + ['python3', '/run/tools/rpcs3ctl.py', 'stop'], 8, False)
        for name in (CLIENT, SERVER):
            run('container_stop_' + name, ['docker', 'stop', '-t', '1', name], 2, False)

    with (ROOT / 'controller353.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        status, error = 'closed', None
        try:
            if args.action == 'close':
                close()
            else:
                run('ordinary_current32_and_existing_assist', guest + ['python3', OBS + '/enter_ready155.py',
                    '--output', READY, '--seconds', '180'], 195)
                # This is a recorded ordinary A landing, never an NPC/source origin.
                code = """import json,subprocess
from rpcs3ctl import PineClient
from rpcs3_vitality_assist import inspect
c=PineClient(28012);before=inspect(c);a=before['actor']
subprocess.run(['python3','/run/tools/rpcs3ctl.py','memory','actor','--physics-component','auto',
 '--expect',*map(str,a['position']),'--expect-angles',*map(str,a['angles']),
 '--position','-686.636474609375','806.1567993164062','-1134.5277099609375',
 '--output','/run/observations/A-floor331.json'],check=True)
after=inspect(c)
if before['owner']!=after['owner'] or before['pid']!=after['pid']:raise RuntimeError('A landing owner changed')
print(json.dumps({'before':before,'after':after}))
"""
                run('known_A_floor', guest + ['python3', '-c', code], 8)
                host = RAM / 'observers/actors/squad-candidate-set007/prepare_candidate249.py'
                run('frozen_native_and_deployed_scope_prepare', ['python3', str(host), '--root', str(ROOT),
                    '--ram', str(RAM), '--pid', str(args.pid), '--client', CLIENT, '--server', SERVER,
                    '--tools', str(RAM / 'tools'), '--source-receipt', str(ROOT / 'evidence/setup/build-receipt205.json')], 25)
                proof_path = ROOT / 'evidence/proof011.json'
                proof = json.loads(proof_path.read_text())
                proof['native_elf'] = str(RAM / 'native/EBOOT.1.24.ca.elf')
                proof_path.write_text(json.dumps(proof, indent=2) + '\n')
                status = 'prepared_for_actual_model_review'
        except BaseException as caught:
            error = type(caught).__name__ + ': ' + str(caught)
            status = 'setup_refused_closed_no_field_write'
            close()
        finally:
            path = ROOT / 'evidence' / ('boundary331-' + str(time.time_ns()) + '.json')
            path.write_text(json.dumps(dict(status=status, error=error, records=records,
                                           finished_unix=time.time()), indent=2) + '\n')
            print(json.dumps(dict(status=status, error=error, receipt=str(path))), flush=True)
        if error:
            raise SystemExit(1)


if __name__ == '__main__':
    main()
