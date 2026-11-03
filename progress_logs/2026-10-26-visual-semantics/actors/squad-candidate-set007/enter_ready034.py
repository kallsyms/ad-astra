"""Chain existing guarded assists after this run's ordinary Current32 admission."""
import json
from pathlib import Path
import subprocess
import time

from rpcs3ctl import PineClient
from rpcs3_vitality_assist import inspect

OUTPUT = Path('/run/observations/ready034')
OUTPUT.mkdir(exist_ok=False)
client = PineClient(28012)
deadline = time.monotonic() + 180
last_error = None
while time.monotonic() < deadline:
    try:
        outer = client.read('read32', 0x01ABC8AC)
        if not 0x10000 <= outer < 0x70000000 - 0x94 or outer % 4:
            raise RuntimeError('Current root is not ready')
        if client.read('read32', outer + 0x90) != 32:
            raise RuntimeError('ordinary Finale Current32 is not ready')
        state = inspect(client)
        (OUTPUT / 'ready.json').write_text(json.dumps(state, indent=2) + '\n')
        break
    except (RuntimeError, OSError) as error:
        last_error = str(error)
        time.sleep(0.5)
else:
    raise RuntimeError('bounded admission wait expired: ' + str(last_error))

subprocess.run(['python3', '/run/tools/rpcs3_vitality_assist.py', '--scale', '100',
                '--output', str(OUTPUT / 'vitality100.json')], check=True)
subprocess.run(['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor',
                '--physics-component', 'auto', '--position',
                '-618.5614013671875', '795.8711547851562', '-1133.8280029296875',
                '--angles', '1.4', '0', '--output', str(OUTPUT / 'upper-floor.json')], check=True)
subprocess.run(['python3', '/run/tools/rpcs3ctl.py', 'pad', 'press', 'triangle',
                '--duration', '0.12'], check=True)
subprocess.run(['python3', '/run/tools/rpcs3ctl.py', 'pad', 'stick', 'left',
                '--x', '0.12', '--y', '0', '--duration', '0.15'], check=True)
subprocess.run(['python3', '/run/tools/rpcs3ctl.py', 'screenshot',
                str(OUTPUT / 'upper-floor.png'), '--full-screen'], check=True)
print('Current32 ready, existing guarded100x assist and measured upper floor applied')
