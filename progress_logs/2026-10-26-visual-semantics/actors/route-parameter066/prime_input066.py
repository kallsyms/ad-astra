"""One owned objective check and short movement on a visually checked floor."""
import fcntl
import json
from pathlib import Path
import subprocess
import time

from run066 import ROOT, BASE

PROBE = '''import json
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity,player_snapshot
from rpcs3_inactivity_probe import inspect
c=PineClient(28012);p,g=player_snapshot(c)
print(json.dumps(dict(clock=inspect(c,process_identity,input_clocks_only=True),position=p['position'],guardian=g)))
'''


def main():
    with (ROOT / 'controller066.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        before = json.loads(subprocess.check_output(BASE + ['-c', PROBE], text=True))
        actions = []
        try:
            for argv in (['pad', 'press', 'select', '--duration', '.15'],
                         ['pad', 'stick', 'left', '--x', '.45', '--y', '0', '--duration', '.5'],
                         ['pad', 'stick', 'left', '--x', '-.45', '--y', '0', '--duration', '.5']):
                start = time.time()
                subprocess.run(BASE + ['/run/tools/rpcs3ctl.py', *argv], check=True,
                               capture_output=True, timeout=8)
                actions.append(dict(argv=argv, started_unix=start, finished_unix=time.time()))
        finally:
            subprocess.run(BASE + ['/run/tools/rpcs3ctl.py', 'pad', 'clear', '--all'], check=True,
                           capture_output=True, timeout=8)
        after = json.loads(subprocess.check_output(BASE + ['-c', PROBE], text=True))
        script = 'import json,sys;from rpcs3_inactivity_probe import changes;print(json.dumps(changes(*json.loads(sys.argv[1]))))'
        changed = json.loads(subprocess.check_output(BASE + ['-c', script,
            json.dumps([before['clock'], after['clock']])], text=True))
        changed.update(before=before, after=after, actions=actions, finished_unix=time.time(),
                       floor_scope='short ordinary strafe on the visually reviewed current floor; no memory movement')
        output = ROOT / 'evidence/input-feedback066.json'
        with output.open('x') as stream:
            json.dump(changed, stream, indent=2)
        if not changed['both_categories_observed'] or not changed['combined_advanced']:
            raise RuntimeError('actual input clock feedback did not advance both categories')
        print(json.dumps({k: changed[k] for k in ('both_categories_observed', 'combined_advanced', 'finished_unix')}))


if __name__ == '__main__':
    main()
