"""Finish normal arrival, prepare one owned ordinary action, measure and close."""
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path(__file__).resolve().parent.parent
RAM = Path('/dev/shm/d1-solo-wipe109-254')
sys.path[:0] = [str(RAM / 'tools'), str(ROOT / 'input')]
import control112 as control
import window112


def main(process):
    out = RAM / 'evidence/client/preparation112'
    out.mkdir()
    result = {'started_unix': time.time(), 'ammo_fill_invocations': 0, 'ordinary_R1': 0, 'reads': []}
    try:
        actual = window112.guest_json('import json;from rpcs3_assist_probe import process_identity;print(json.dumps(process_identity()))')
        if actual != process:
            raise RuntimeError('owned112 native lifetime changed')
        deadline = time.monotonic() + 125
        while True:
            sample = control.ctl('memory', 'pose', check=False, timeout=10)
            row = dict(unix=time.time(), returncode=sample.returncode, stdout=sample.stdout, stderr=sample.stderr)
            result['reads'].append(row)
            (out / 'preparation112.json').write_text(json.dumps(result, indent=2) + '\n')
            if sample.returncode == 0 and json.loads(sample.stdout)['camera_mode'] == 4:
                break
            if time.monotonic() >= deadline:
                raise RuntimeError('bounded normal arrival did not reach first-person')
            time.sleep(2)
        # A complete readonly source/native read before preparing the action.
        # No readiness flag or death/timer event is generated here.
        initial = window112.qualify(process)
        result['qualified_arrival'] = initial
        (ROOT / 'input/prepare-action112.yml').write_text(
            'steps:\n  - press: {button: triangle, duration: 1.3}\n'
            '  - stick: {stick: right, x: 0, y: 0.9, duration: 1.3}\n'
            '  - stick: {stick: left, x: 1, y: 0, duration: 0.2}\n  - wait: 1\n')
        control.ctl('flow', '/run/input/prepare-action112.yml', '--output-dir', '/run/evidence/preparation112/action', '--full-screen', timeout=15)
        ammo = json.loads(control.execute(['python3', '/run/tools/rpcs3_ammo_assist.py']).stdout)
        heavy = next(row for row in ammo['weapons'] if row['slot'] == 2)
        if ammo['owner'] != initial['identity']['owner'] or ammo['active_slot'] != 2 or heavy['definition'] != '80a6a0a0':
            raise RuntimeError('prepared physical heavy weapon/owner differs')
        result['ammo_before'] = ammo
        # Confirm the ordinary settle affected the actual owned game state;
        # submitted controls and unused clock fields alone are insufficient.
        observed = json.loads(control.ctl('memory', 'actor', '--physics-component', str(initial['identity']['component'])).stdout)
        if observed['physics']['owner'] != initial['identity']['owner'] or observed['camera']['camera_mode'] != 4:
            raise RuntimeError('prepared owned body changed')
        result['after_purposeful_input'] = observed
        moved = sum((a-b)**2 for a,b in zip(observed['position'], initial['actor']['position'])) ** 0.5
        turned = sum((a-b)**2 for a,b in zip(observed['camera']['forward'], initial['actor']['camera']['forward'])) ** 0.5
        result['ordinary_input_effect'] = {'displacement_metres': moved, 'camera_forward_delta': turned}
        if moved > 5 or (moved < 0.03 and turned < 0.05):
            raise RuntimeError('ordinary preparation did not establish bounded real activity')
        if heavy['loaded'] < 2:
            if heavy['reserve'] < 2:
                result['ammo_fill_invocations'] = 1
                control.execute(['python3', '/run/tools/rpcs3_ammo_assist.py', '--fill', '--output', '/run/evidence/preparation112/ammo-fill112.jsonl'])
            control.ctl('pad', 'press', 'square', '--duration', '.3')
            time.sleep(4)
        result['ammo_after'] = json.loads(control.execute(['python3', '/run/tools/rpcs3_ammo_assist.py']).stdout)
        result['prepared_unix'] = time.time()
        (out / 'preparation112.json').write_text(json.dumps(result, indent=2) + '\n')
        control.ctl('screenshot', '--full-screen', '/run/evidence/preparation112/prepared.png')
        process_result = subprocess.run([sys.executable, str(ROOT / 'input/window112.py'), '--pid', str(process[0]),
            '--start-ticks', str(process[1]), '--owner', str(initial['identity']['owner'])], capture_output=True, text=True, timeout=100)
        result['window'] = dict(returncode=process_result.returncode, stdout=process_result.stdout, stderr=process_result.stderr)
    except Exception as error:
        result['error'] = repr(error)
    finally:
        # Setup refusal also closes promptly; no unprepared live RE interval.
        client = control.metadata('client')
        if client['State']['Running']:
            control.ctl('pad', 'clear', '--all', check=False)
            control.execute(['xdotool', 'keyup', 'Left', 'Right', 'Up', 'Down', 'Return', 'space', 'Shift_L', 'Shift_R', 'Control_L', 'Control_R', 'Alt_L', 'Alt_R'], check=False)
            control.ctl('stop')
            result['native_after'] = json.loads(control.ctl('status').stdout)
            if result['native_after']['processes'] or result['native_after']['tracked_pid'] is not None:
                raise RuntimeError('owned112 setup closure incomplete')
        result['containers_after'] = {}
        for role in ('client', 'server'):
            data = control.metadata(role)
            if data['State']['Running']:
                subprocess.run(['docker', 'stop', '-t', '15', data['Id']], check=True, stdout=subprocess.DEVNULL)
            after = control.metadata(role)
            if after['State']['Pid'] != 0 or after['State']['OOMKilled']:
                raise RuntimeError('owned112 container closure incomplete')
            result['containers_after'][role] = {'Id': after['Id'], 'State': after['State']}
        result['finished_unix'] = time.time()
        (out / 'preparation112.json').write_text(json.dumps(result, indent=2) + '\n')
        (ROOT / 'evidence/execution-closure112.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({key: result.get(key) for key in ('prepared_unix', 'error', 'window', 'finished_unix')}))


if __name__ == '__main__':
    import argparse
    parser = argparse.ArgumentParser()
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    args = parser.parse_args()
    main([args.pid, args.start_ticks])
