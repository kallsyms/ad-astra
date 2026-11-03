"""Run one bounded standard command against only the owned233 client."""
import argparse
import fcntl
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/filter-program062')
OUT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/filter-program062/evidence/setup062')
CLIENT = 'd1-actors-filter062-client'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--label', required=True)
    parser.add_argument('--timeout', type=float, default=30)
    parser.add_argument('arguments', nargs=argparse.REMAINDER)
    args = parser.parse_args()
    argv = args.arguments[1:] if args.arguments[:1] == ['--'] else args.arguments
    if not args.label.replace('-', '').isalnum() or not argv or not 0 < args.timeout <= 120:
        raise ValueError('explicit bounded command and unique simple label required')
    OUT.mkdir(exist_ok=True)
    output = OUT / (args.label + '.json')
    if output.exists():
        raise FileExistsError(output)
    env = json.loads((ROOT / 'runtime-environment001.json').read_text())
    env['PYTHONPATH'] = '/run/tools:/run/observer:/run/local-tools'
    command = ['docker', 'exec']
    for key, value in sorted(env.items()):
        command += ['-e', key + '=' + value]
    command += [CLIENT, 'bash', '-c', 'ulimit -s 65536; exec "$@"', 'owned-filter062', *argv]
    with (ROOT / 'controller062.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        started = time.time()
        result = subprocess.run(command, capture_output=True, text=True, timeout=args.timeout)
        output.write_text(json.dumps(dict(guest_argv=argv, environment_keys=sorted(env),
            started_unix=started, finished_unix=time.time(), returncode=result.returncode,
            stdout=result.stdout, stderr=result.stderr), indent=2) + '\n')
    print(json.dumps(dict(label=args.label, returncode=result.returncode, output=str(output))))
    raise SystemExit(result.returncode)


if __name__ == '__main__':
    main()
