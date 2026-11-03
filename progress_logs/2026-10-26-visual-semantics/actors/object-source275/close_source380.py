"""Stop only Source375's owned controller/native/server; no field restore request."""
import argparse
import fcntl
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/object-source375')
RAM = Path('/dev/shm/d1-object-source375-252')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=('close',))
    parser.parse_args()
    environment = json.loads((ROOT / 'runtime-env.json').read_text())
    guest = ['docker', 'exec']
    for key, value in sorted(environment.items()):
        guest += ['-e', key + '=' + value]
    guest += ['d1-object-source375-client', 'python3', '/run/tools/rpcs3ctl.py']
    commands = [('pad_clear', guest + ['pad', 'clear', '--all'], 3),
                ('standard_stop', guest + ['stop'], 10),
                ('standard_status', guest + ['status'], 3),
                ('client_stop', ['docker', 'stop', '-t', '1', 'd1-object-source375-client'], 3),
                ('server_stop', ['docker', 'stop', '-t', '1', 'd1-object-source375-server'], 3)]
    records = []
    with (ROOT / 'controller375.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        for label, command, timeout in commands:
            started = time.time()
            try:
                result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
                records.append(dict(label=label, command=command, started_unix=started,
                                    finished_unix=time.time(), returncode=result.returncode,
                                    stdout=result.stdout, stderr=result.stderr))
            except subprocess.TimeoutExpired:
                records.append(dict(label=label, command=command, started_unix=started,
                                    finished_unix=time.time(), timed_out=True))
        path = ROOT / 'evidence' / ('close380-' + str(time.time_ns()) + '.json')
        path.write_text(json.dumps(dict(records=records, finished_unix=time.time()), indent=2) + '\n')
        print(json.dumps(dict(receipt=str(path))))


if __name__ == '__main__':
    main()
