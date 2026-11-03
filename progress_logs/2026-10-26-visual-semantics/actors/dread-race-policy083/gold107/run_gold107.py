#!/usr/bin/env python3
"""Run the existing trace mirror/visual driver under the one Gold1 guard window."""
import argparse
import json
import os
from pathlib import Path
import select
import shlex
import signal
import subprocess
import sys
import time

REPO = Path(__file__).resolve().parents[5]
ROOT = '/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083'
CLIENT = '48824e8b17880dfaddca5a50b6ba3f94130a97fb1ad3878a56070a025e7f382c'


def remote(args):
    return ['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=8', 'a7950x', shlex.join(args)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    args = parser.parse_args()
    out = REPO / '.d1/runlogs/dread-gold107'
    out.mkdir()
    trace = out / 'live.private.jsonl'
    stop = out / 'mirror.stop'
    control = ['docker', 'exec', CLIENT, 'env', 'XDG_RUNTIME_DIR=/tmp/runtime-root', 'python3']
    observer = driver = mirror = None
    handles = []
    try:
        def log(name):
            value = (out / name).open('w')
            handles.append(value)
            return value
        mirror = subprocess.Popen([sys.executable, str(REPO / 'tools/rpcs3_trace_mirror.py'),
                                   '--host', 'a7950x', '--remote-path', ROOT + '/active-traces107/decrypted_bap.jsonl',
                                   '--output', str(trace), '--stop-file', str(stop)], stdout=log('mirror.log'), stderr=subprocess.STDOUT)
        observer = subprocess.Popen(remote(control + ['/run/gold107/observe_gold107.py', '--pid', str(args.pid),
                                                      '--trace', '/run/active-traces107/decrypted_bap.jsonl',
                                                      '--database', '/run/server/working-goldApproach107.sqlite']),
                                    stdout=subprocess.PIPE, stderr=log('observer.stderr'), text=True, bufsize=1)
        ready = False
        deadline = time.monotonic() + 155
        while time.monotonic() < deadline and observer.poll() is None:
            if mirror.poll() is not None:
                raise RuntimeError('trace mirror exited before approach readiness')
            if select.select([observer.stdout], [], [], 0.5)[0]:
                line = observer.stdout.readline()
                print(line.strip(), flush=True)
                if line and json.loads(line)['kind'] == 'recorder-and-controls-ready':
                    ready = True
                    break
        if not ready:
            raise RuntimeError('ordinary native/source readiness refused; no visual inputs started')
        sys.path.insert(0, str(REPO / 'tools'))
        from rpcs3_mission_route import latest_selection
        selector = latest_selection(trace)[0]
        driver = subprocess.Popen([sys.executable, str(REPO / 'tools/rpcs3_visual_drive.py'),
                                   str(REPO / 'tools/input_examples/routes/dread_patrol_gold1_stairs107.md'),
                                   '--host', 'a7950x', '--container', CLIENT, '--control', '/run/gold107/ctl_gold107.py',
                                   '--trace', str(trace), '--output-dir', str(out / 'driver'), '--preview-width', '768',
                                   '--reasoning-effort', 'low', '--max-seconds', '55', '--max-steps', '15',
                                   '--decision-timeout', '20', '--objective-survey', '--navigation-telemetry',
                                   '--selector-hex', selector, '--bubble', '152', '--camera-mode', '4'],
                                  stdout=log('driver.log'), stderr=subprocess.STDOUT, start_new_session=True)
        deadline = time.monotonic() + 65
        while driver.poll() is None and time.monotonic() < deadline:
            if mirror.poll() is not None:
                raise RuntimeError('trace mirror stopped during approach')
            if observer.poll() is not None:
                if observer.returncode:
                    raise RuntimeError('native/source observer refused')
                break
            if select.select([observer.stdout], [], [], 0.3)[0]:
                line = observer.stdout.readline()
                if line:
                    row = json.loads(line)
                    if row['kind'] == 'fatal-lifetime-or-source-refusal':
                        raise RuntimeError('native/source guard refused; controls ended')
        if driver.poll() is None:
            os.killpg(driver.pid, signal.SIGTERM)
            driver.wait(timeout=10)
        print(json.dumps({'kind': 'driver-ended', 'returncode': driver.returncode}), flush=True)
        observer.wait(timeout=85)
        print(json.dumps({'kind': 'observer-ended', 'returncode': observer.returncode}), flush=True)
    finally:
        if driver is not None and driver.poll() is None:
            os.killpg(driver.pid, signal.SIGTERM)
            driver.wait(timeout=10)
        subprocess.run(remote(control + ['/run/tools/rpcs3ctl.py', 'pad', 'clear', '--all']), timeout=20)
        if observer is not None and observer.poll() is None:
            observer.wait(timeout=90)
        stop.touch()
        if mirror is not None:
            mirror.wait(timeout=35)
        for handle in handles:
            handle.close()


if __name__ == '__main__':
    main()
