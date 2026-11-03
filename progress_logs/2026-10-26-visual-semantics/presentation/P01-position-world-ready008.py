"""Bounded world-ready wait followed by the prepared binder and short batch."""

from pathlib import Path
import json
import subprocess
import time

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-position-008')
EXEC = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',
        'd1-visual-semantics-presentation-20261026-client']


def main():
    output = BASE / 'world-ready008.json'
    assert not output.exists()
    events = []
    failure = None
    try:
        deadline = time.monotonic() + 180
        while True:
            reply = subprocess.run(EXEC + ['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor'],
                                   capture_output=True, text=True, timeout=15)
            if reply.returncode == 0 and json.loads(reply.stdout)['camera']['camera_mode'] == 4:
                events.append(dict(kind='world-ready', time_unix=time.time(), pose=json.loads(reply.stdout)))
                break
            if time.monotonic() >= deadline:
                raise RuntimeError('bounded actual world-ready gate expired')
            time.sleep(.4)
        time.sleep(.5)
        for name in ['P01-position-bind008.py', 'P01-position-batch008.py']:
            started = time.time()
            reply = subprocess.run(['python3', str(BASE / name)], capture_output=True, text=True, timeout=90)
            events.append(dict(kind=name, start=started, end=time.time(), exit=reply.returncode,
                               stdout=reply.stdout[-16000:], stderr=reply.stderr[-6000:]))
            if reply.returncode:
                raise RuntimeError('prepared step refused: ' + name)
    except Exception as error:
        failure = repr(error)
    finally:
        # Standard stop is also the failure boundary before any new role/owner.
        reply = subprocess.run(EXEC + ['python3', '/run/tools/rpcs3ctl.py', 'stop'],
                               capture_output=True, text=True, timeout=15)
        events.append(dict(kind='final-owned-stop', time_unix=time.time(), exit=reply.returncode,
                           stdout=reply.stdout, stderr=reply.stderr))
        with output.open('x') as stream:
            json.dump(dict(failure=failure, events=events,
                           limit='No field meaning inferred from helper success; original trace and frames decide.'), stream, indent=2)
            stream.write('\n')
        print(json.dumps(dict(failure=failure, output=str(output))))


if __name__ == '__main__':
    main()
