"""Source deployment successor: normal loading precedes all short setup deadlines."""
import argparse
import json
import math
import os
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/object-source375')
RAM = Path('/dev/shm/d1-object-source375-252')
OBSERVER = '/run/observers/actors/object-source275'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start', type=int, required=True)
    parser.add_argument('--load-gate', type=Path, required=True)
    args = parser.parse_args()
    environment = json.loads((ROOT / 'runtime-env.json').read_text())
    environment['PYTHONPATH'] = '/run/tools:' + OBSERVER
    guest = ['docker', 'exec']
    for key, value in sorted(environment.items()):
        guest += ['-e', key + '=' + value]
    guest += ['d1-object-source375-client']
    records = []

    def execute(label, command, timeout):
        result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
        records.append(dict(label=label, command=command, returncode=result.returncode,
                            stdout=result.stdout, stderr=result.stderr, finished_unix=time.time()))
        if result.returncode:
            raise RuntimeError(label + ': ' + result.stderr[-1500:])
        return result

    status, error = 'started', None
    try:
        # A published Current can precede camera/player readiness by normal
        # loading time. This independent read-only gate starts before any
        # short Source preparation or experiment deadline.
        gate_output = RAM / 'observations/load397.json'
        execute('normal_load_gate120', [sys.executable, str(args.load_gate),
            '--client', 'd1-object-source375-client', '--environment', str(ROOT / 'runtime-env.json'),
            '--pid', str(args.pid), '--start', str(args.start), '--ordinal', '32',
            '--client-ip', '172.30.185.20',
            '--trace', str(RAM / 'traces/decrypted_bap.jsonl'), '--output', str(gate_output)], 126)
        # Full player/owner qualification runs once after normal admission.
        # No arbitrary RuntimeError is treated as a loading condition.
        code = """import json
from pathlib import Path
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity,player_snapshot
from rpcs3_vitality_assist import inspect
c=PineClient(28012);p=process_identity()
state=inspect(c);player,guardian=player_snapshot(c)
result={'process':list(p),'guardian':guardian,'inspect':state,'player':player}
Path('/run/observations/world386.json').write_text(json.dumps(result,indent=2)+chr(10))
"""
        execute('full_player_after_normal_load', guest + ['python3', '-c', code], 8)
        world = json.loads((RAM / 'observations/world386.json').read_text())
        if world['process'] != [args.pid, args.start]:
            raise RuntimeError('owned process changed after normal load gate')
        working = RAM / 'observers/actors/object-source275'
        host_environment = dict(os.environ, PYTHONPATH=str(RAM / 'tools') + ':' + str(working))
        command = [sys.executable, str(working / 'prepare_source289.py'), '--root', str(ROOT),
                   '--client', 'd1-object-source375-client', '--server', 'd1-object-source375-server',
                   '--pid', str(world['process'][0]), '--start', str(world['process'][1]),
                   '--guardian', str(world['guardian']), '--character', '2000000021f35ec8',
                   '--tools', str(RAM / 'tools'), '--native-elf', str(RAM / 'native/EBOOT.1.24.ca.elf'),
                   '--source-receipt', str(ROOT / 'evidence/setup/build-ready294.json'),
                   '--trace', str(RAM / 'traces/decrypted_bap.jsonl'),
                   '--host-observation', str(RAM / 'observations'), '--container-observation', '/run/observations']
        result = subprocess.run(command, cwd=working, env=host_environment,
                                capture_output=True, text=True, timeout=25)
        records.append(dict(label='exact_frozen_prepare289', command=command, cwd=str(working),
                            pythonpath=host_environment['PYTHONPATH'], returncode=result.returncode,
                            stdout=result.stdout, stderr=result.stderr, finished_unix=time.time()))
        if result.returncode:
            raise RuntimeError('frozen Source prepare: ' + result.stderr[-1500:])
        # This is a recorded lower courtyard landing, not the prop origin.
        row = json.loads((RAM / 'observations/prepare289.json').read_text())
        actor = row['living']['actor']
        execute('known_chalice_lower_floor', guest + ['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor',
            '--physics-component', 'auto', '--expect', *map(str, actor['position']),
            '--expect-angles', *map(str, actor['angles']), '--position',
            '-636.9920043945312', '782.4779052734375', '-1143.1314697265625',
            '--output', '/run/observations/own-floor386.json'], 7)
        execute('ordinary_digital', guest + ['python3', '/run/tools/rpcs3ctl.py', 'pad', 'press',
                'triangle', '--duration', '.12'], 3)
        execute('ordinary_analog', guest + ['python3', '/run/tools/rpcs3ctl.py', 'pad', 'stick',
                'right', '--x', '.12', '--y', '0', '--duration', '.15'], 3)
        status = 'frozen_native_scope_and_known_floor_ready_for_view_setup'
    except BaseException as caught:
        error = type(caught).__name__ + ': ' + str(caught)
        status = 'setup_refused_closed_no_field_write'
        subprocess.run([sys.executable, str(ROOT / 'boundary331.py'), 'close'], timeout=30)
    finally:
        path = ROOT / 'evidence' / ('prepare397-' + str(time.time_ns()) + '.json')
        path.write_text(json.dumps(dict(status=status, error=error, records=records,
                                       finished_unix=time.time()), indent=2) + '\n')
        print(json.dumps(dict(status=status, error=error, receipt=str(path))))
    if error:
        raise SystemExit(1)


if __name__ == '__main__':
    main()
