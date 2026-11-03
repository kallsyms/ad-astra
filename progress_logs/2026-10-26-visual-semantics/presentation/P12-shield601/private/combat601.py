"""One prearmed floor/notifier/known-safe-return block; no control while exposed."""
import json
from pathlib import Path
import subprocess
import time
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity, player_snapshot

ROOT = Path('/run/evidence/client')
original_receipt = json.loads((ROOT/'inspect530.json').read_text())
IDENTITY = tuple(original_receipt['lifetime'][key] for key in ('pid', 'start_ticks'))
assert original_receipt['status'] == 'qualified_original'
assert original_receipt['lifetime']['pid'] == IDENTITY[0]
assert original_receipt['lifetime']['start_ticks'] == IDENTITY[1]
assert original_receipt['lifetime']['character'] == 0x2000000021f35ec8
OWNER = original_receipt['lifetime']['owner']
FLOOR = ['12.0358581543', '-234.2887878418', '-43.6593208313']
ENTRY = ['47.199275970458984', '-185.19100952148438', '-32.3009033203125']
CTL = ['python3', '/run/tools/rpcs3ctl.py']
WRITER = ['python3', '/run/private/P12-shield-observed452.py', '--reader',
          '/run/private/P12-direct-wrapper-read192.py', '--pid', str(IDENTITY[0]),
          '--start-ticks', str(IDENTITY[1]), '--owner', str(OWNER),
          '--character', '2000000021f35ec8']
result = dict(id='P12-combat601', started_unix=time.time(), stages=[])

def run(argv):
    started = time.time()
    call = subprocess.run(argv, capture_output=True, text=True, timeout=15)
    result['stages'].append(dict(argv=argv, started_unix=started, finished_unix=time.time(),
                                 returncode=call.returncode, stdout=call.stdout, stderr=call.stderr))
    return call

def move(position, label):
    client = PineClient(28012)
    assert process_identity() == IDENTITY
    outer = client.read('read32', 0x01abc8ac)
    assert 0x10000 <= outer < 0x80000000-0x94 and client.read('read32', outer+0x90) == 40
    player, owner = player_snapshot(client, OWNER)
    assert owner == OWNER
    call = run(CTL + ['memory', 'actor', '--physics-component', 'auto'])
    assert call.returncode == 0
    actor = json.loads(call.stdout)
    assert actor['physics']['owner'] == OWNER and actor['camera']['camera_mode'] == 4
    assert client.read('read32', 0x01abc8ac) == outer and client.read('read32', outer+0x90) == 40
    call = run(CTL + ['memory', 'actor', '--physics-component', 'auto', '--expect',
                     *map(str, actor['position']), '--position', *position,
                     '--output', str(ROOT/(label+'.json'))])
    assert call.returncode == 0


def frame(receipt, prefix):
    argv = ['python3', '/run/private/P12-shield-observed-frame453.py', '--writer',
            '/run/private/P12-shield-observed452.py', '--reader',
            '/run/private/P12-direct-wrapper-read192.py', '--receipt', str(receipt)]
    before = run(argv + ['--output', str(ROOT/(prefix+'-before.json'))])
    if before.returncode:
        return False
    image = run(CTL + ['screenshot', str(ROOT/(prefix+'.png')), '--full-screen'])
    after = run(argv + ['--output', str(ROOT/(prefix+'-after.json'))])
    return image.returncode == after.returncode == 0

floor_completed = False
returned = False
a_path = ROOT/'shield-A602.json'
b_path = ROOT/'shield-B605.json'
try:
    move(FLOOR, 'floor601')
    floor_completed = True
    aim = run(['python3', '/run/private/aim599.py'])
    assert aim.returncode == 0
    engage = run(CTL + ['flow', '/run/private/engage590.yml', '--full-screen',
                        '--output-dir', str(ROOT/'engage600')])
    assert engage.returncode == 0
    result['exposed_started_unix'] = time.time()
    a = run(WRITER + ['--phase', 'shield-A-notified', '--receipt', str(ROOT/'inspect530.json'),
                     '--notifier-timeout', '8', '--output', str(a_path)])
    if a.returncode == 0 and frame(a_path, 'A604'):
        b = run(WRITER + ['--phase', 'shield-B', '--receipt', str(a_path),
                         '--output', str(b_path)])
        if b.returncode == 0:
            result['B_image_bracketed'] = frame(b_path, 'B606')
except Exception as error:
    result['error'] = f'{type(error).__name__}: {error}'
finally:
    if floor_completed:
        try:
            move(ENTRY, 'safe-return601')
            returned = True
            result['safe_returned_unix'] = time.time()
        except Exception as error:
            result['return_error'] = f'{type(error).__name__}: {error}'
    for key, path in [('A', a_path), ('B', b_path)]:
        if path.exists():
            body = json.loads(path.read_text())
            result[key] = {k: body.get(k) for k in ['status', 'error', 'write_attempted']}
    if returned and a_path.exists():
        body = json.loads(a_path.read_text())
        if body.get('write_attempted') or body.get('journal_created'):
            restored = run(WRITER + ['--phase', 'restore', '--receipt', str(a_path),
                                      '--output', str(ROOT/'original-restore608.json')])
            result['restore_returncode'] = restored.returncode
    result['finished_unix'] = time.time()
    (ROOT/'combat601.json').write_text(json.dumps(result, indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items() if k!='stages'}))
