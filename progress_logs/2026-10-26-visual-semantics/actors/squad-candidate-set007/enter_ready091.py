"""Use existing bounded player assists and a measured floor at Current32 readiness."""
import argparse
import json
from pathlib import Path
import subprocess
import time

from rpcs3_vitality_assist import inspect

FLOOR = (-686.636474609375, 806.1567993164062, -1134.5277099609375)


def current32(client):
    root = client.read('read32', 0x01ABC8AC)
    return (0x10000 <= root < 0x70000000 - 0x94 and root % 4 == 0
            and client.read('read32', root + 0x90) == 32)


def start_ticks(pid):
    fields = Path(f'/proc/{pid}/stat').read_text().rsplit(')', 1)[1].split()
    return int(fields[19])


def run(client, output, seconds=180, wait_seconds=180):
    if not 0 < seconds <= 180 or not 0 < wait_seconds <= 180:
        raise ValueError('bounded readiness and assist durations required')
    output.mkdir(exist_ok=False)
    deadline = time.monotonic() + wait_seconds
    last_error = 'Current32 is not ready'
    while True:
        # This is pre-binding readiness, before any owner has been accepted or
        # assist written. Once initial is accepted, all later errors propagate.
        # Transport/OSError failures also propagate instead of being discarded.
        if current32(client):
            try:
                initial = inspect(client)
                break
            except RuntimeError as error:
                last_error = str(error)
        if time.monotonic() >= deadline:
            raise RuntimeError('ordinary Current32/player readiness expired: ' + last_error)
        time.sleep(.5)
    (output / 'initial.json').write_text(json.dumps(initial, indent=2) + '\n')
    scale_path = output / 'vitality100.json'
    subprocess.run(['python3', '/run/tools/rpcs3_vitality_assist.py', '--scale', '100',
                    '--output', str(scale_path)], check=True)
    scale = json.loads(scale_path.read_text())
    scaled = inspect(client)
    if (scale.get('status') != 'applied' or scaled['owner'] != initial['owner']
            or scale['owner'] != initial['owner'] or scaled['pid'] != initial['pid']
            or scaled['limits'] != scale['requested'] or not current32(client)):
        raise RuntimeError('player lifetime/source changed after scale; no floor hop')
    log = (output / 'refresh.stderr').open('xb')
    started = time.time()
    refresh_argv = [
        'python3', '/run/tools/rpcs3_vitality_assist.py', '--combined-seconds', str(seconds),
        '--output', str(output / 'refresh.jsonl')]
    refresh = subprocess.Popen(refresh_argv, stdout=log, stderr=subprocess.STDOUT)
    log.close()
    metadata = dict(pid=refresh.pid, owner=scaled['owner'], started_unix=started,
                    start_ticks=start_ticks(refresh.pid), argv=refresh_argv,
                    deadline_unix=started + seconds, journal=str(output / 'refresh.jsonl'))
    (output / 'refresh-process.json').write_text(json.dumps(metadata, indent=2) + '\n')
    if refresh.poll() is not None:
        raise RuntimeError('bounded owned health helper stopped before floor setup')
    actor = scaled['actor']
    subprocess.run([
        'python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor',
        '--physics-component', 'auto', '--expect', *map(str, actor['position']),
        '--expect-angles', *map(str, actor['angles']), '--position', *map(str, FLOOR),
        '--output', str(output / 'floor.json')], check=True)
    after = inspect(client)
    if after['owner'] != initial['owner'] or after['pid'] != initial['pid'] or not current32(client):
        raise RuntimeError('player lifetime/source changed during floor setup')
    subprocess.run(['python3', '/run/tools/rpcs3ctl.py', 'pad', 'press', 'triangle',
                    '--duration', '.12'], check=True)
    subprocess.run(['python3', '/run/tools/rpcs3ctl.py', 'pad', 'stick', 'left',
                    '--x', '.12', '--y', '0', '--duration', '.15'], check=True)
    receipt = dict(status='ready', original=initial, scaled=scaled, after=after,
                   helper=metadata, scale_receipt=str(scale_path),
                   limit='Player assist and recorded ordinary floor only; no field or visible-member qualification.')
    (output / 'ready.json').write_text(json.dumps(receipt, indent=2) + '\n')
    return receipt


def main():
    from rpcs3ctl import PineClient
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--seconds', type=float, default=180)
    args = parser.parse_args()
    receipt = run(PineClient(28012), args.output, args.seconds)
    print(json.dumps(dict(status=receipt['status'], owner=receipt['after']['owner'],
                          helper_deadline_unix=receipt['helper']['deadline_unix'])))


if __name__ == '__main__':
    main()
