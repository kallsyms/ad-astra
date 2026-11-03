"""Wait for this native's ordinary Current72 player, then run existing assistance."""
import json
from pathlib import Path
import subprocess
import time

from rpcs3_assist_probe import process_identity
from rpcs3_memory import pose_snapshot
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient


def main():
    output = Path('/run/evidence/client001')
    original = output / 'assist004-scale.json'
    combined = output / 'assist004-combined.jsonl'
    if original.exists() or combined.exists():
        raise RuntimeError('new assistance evidence required')
    client = PineClient(28012)
    owned = process_identity()
    verify_peer(28012, owned[0])
    if client.query_string('uuid') != 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a':
        raise RuntimeError('unsupported native before the readiness wait')
    deadline = time.monotonic() + 150
    while time.monotonic() < deadline:
        if process_identity() != owned:
            raise RuntimeError('owned native changed before assistance')
        world = client.read('read32', 0x01ABC8AC)
        if 0x10000 <= world < 0x70000000 - 0x94:
            current = client.read('read32', world + 0x90)
            if current == 72 and client.read('read32', 0x01ABC8AC) == world:
                pose = pose_snapshot(client)
                if pose['player_index'] == 0 and pose['camera_mode'] == 4:
                    break
        time.sleep(.05)
    else:
        raise RuntimeError('bounded Current72 playable-camera wait expired')
    # These unchanged helpers repeat their complete owned-player, component,
    # process and expected-value checks before any write. No failed write retries.
    with (output / 'assist004-scale.stdout').open('xb') as log:
        subprocess.run(['python3', '/run/tools/rpcs3_vitality_assist.py', '--scale', '100',
                        '--output', str(original)], stdout=log, stderr=subprocess.STDOUT, check=True)
    with (output / 'assist004-combined.stdout').open('xb') as log:
        child = subprocess.Popen(['python3', '/run/tools/rpcs3_vitality_assist.py',
                                  '--combined-seconds', '180', '--output', str(combined)],
                                 stdout=log, stderr=subprocess.STDOUT)
        fields = (Path('/proc') / str(child.pid) / 'stat').read_text().rsplit(')', 1)[1].split()
        (output / 'assist004-child.json').write_text(json.dumps(dict(
            pid=child.pid, start_ticks=int(fields[19]), output=str(combined))) + '\n')
        if child.wait() != 0:
            raise RuntimeError('bounded existing assistance stopped; inspect its journal')


if __name__ == '__main__':
    main()
