"""Bounded fresh Current40/owned-original readiness then one prepared939 block."""
import importlib.util
import json
from pathlib import Path
import subprocess
import time
from types import SimpleNamespace

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
import rpcs3_vitality_assist as vitality

ROOT = Path('/run/evidence/client')
HELPER = Path('/run/private/P12-health-dual1062.py')
CHARACTER = 0x2000000021F35EC8
spec = importlib.util.spec_from_file_location('health930', HELPER)
helper = importlib.util.module_from_spec(spec)
spec.loader.exec_module(helper)
reader = helper.load_reader(Path('/run/private/P12-direct-wrapper-read192.py'))
result = {'id': 'P12-dual-launch1166', 'started_unix': time.time(), 'probes': []}
client = PineClient(28012, timeout=3)
deadline = time.monotonic() + 180
qualified = None
while time.monotonic() < deadline:
    try:
        pid, start = process_identity()
        outer = client.read('read32', 0x01ABC8AC)
        if not 0x10000 <= outer < 0x80000000 - 0x94 or client.read('read32', outer + 0x90) != 40:
            raise ValueError('waiting for Current40')
        vital = vitality.inspect(client)
        args = SimpleNamespace(pid=pid, start_ticks=start, owner=vital['owner'], character=CHARACTER)
        state = helper.observe(client, args, reader)
        if state['limits'] != [65.0, 65.0, 85.0, 85.0] or state['scalars'] != [1.0]*4 or state['recovery_fractions'][:2] != [1.0,1.0]:
            raise ValueError('unassisted full original differs')
        call = subprocess.run(['python3','/run/tools/rpcs3ctl.py','memory','actor','--physics-component','auto'],capture_output=True,text=True,timeout=8)
        if call.returncode:
            raise ValueError('owned physics not ready')
        actor = json.loads(call.stdout)
        assert actor['physics']['owner'] == args.owner and actor['camera']['camera_mode'] == 4
        expected = [47.199275970459,-185.191009521484,-32.300903320313]
        assert sum((a-b)**2 for a,b in zip(actor['position'],expected)) <= 4
        targets = subprocess.run(['python3','/run/private/rpcs3_mission_target.py','--list'],capture_output=True,text=True,timeout=8)
        assert targets.returncode == 0, targets.stderr
        boss = [row for row in json.loads(targets.stdout) if row['definition']=='80cc20be']
        assert len(boss)==1, 'exact cold boss is not realized'
        result['fresh_boss'] = boss[0]
        qualified = args
        result['entry_actor'] = actor
        break
    except Exception as error:
        result['probes'].append({'time_unix': time.time(), 'error': f'{type(error).__name__}: {error}'})
        (ROOT/'readiness1166.jsonl').open('a').write(json.dumps(result['probes'][-1])+'\n')
        time.sleep(0.5)
if qualified:
    original = ROOT/'inspect1166.json'
    argv = ['python3',str(HELPER),'--reader','/run/private/P12-direct-wrapper-read192.py','--pid',str(qualified.pid),'--start-ticks',str(qualified.start_ticks),'--owner',str(qualified.owner),'--character',f'{CHARACTER:016x}','--phase','inspect','--output',str(original)]
    call = subprocess.run(argv,capture_output=True,text=True,timeout=10)
    result['original'] = {'argv':argv,'returncode':call.returncode,'stdout':call.stdout,'stderr':call.stderr}
    if call.returncode == 0:
        block = subprocess.run(['python3','/run/private/P12-health-quiet-block1160.py','--original',str(original),'--output-dir','/run/evidence/client/block1167','--video','/run/media/continuous1167.mkv'],capture_output=True,text=True,timeout=115)
        result['block'] = {'returncode':block.returncode,'stdout':block.stdout,'stderr':block.stderr}
result['finished_unix'] = time.time()
(ROOT/'dual-launch1166.json').open('x').write(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items() if k not in ['probes','entry_actor']}))
raise SystemExit(0 if result.get('block',{}).get('returncode') == 0 else 2)
