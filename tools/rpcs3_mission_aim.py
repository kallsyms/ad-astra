#!/usr/bin/env python3
"""Bounded assisted aiming at an explicitly observed NPC, using real firing input.

Only the local player's camera angles are written. The caller must identify a
visible target's owner/definition with rpcs3_mission_target.py --list first.
No target vitality, encounter state, ammunition or mission progress is changed.
"""
import argparse
import json
import math
import subprocess
import time
from pathlib import Path



def aim_angles(camera_position, target_position, height):
    delta = [b-a for a, b in zip(camera_position, target_position)]
    delta[2] += height
    distance = math.sqrt(sum(v*v for v in delta))
    if not all(math.isfinite(v) for v in delta) or not 1 < distance < 80:
        raise ValueError('target must be between1 and80m from the camera')
    yaw = math.atan2(delta[1], delta[0])
    pitch = -math.atan2(delta[2], math.hypot(*delta[:2]))
    if abs(pitch) > 1.4:
        raise ValueError('target is outside supported camera pitch')
    return [yaw, pitch]


def camera_assist(target, height, seconds, evidence, control="/run/tools/rpcs3ctl.py"):
    """Run beside PINE, tracking only the explicitly selected live unit."""
    import struct
    import subprocess
    from rpcs3ctl import PineClient
    from rpcs3_memory import actor_snapshot, discover_actor_address
    from rpcs3_mission_target import UUID
    client = PineClient()
    if not 0 <= seconds <= 4 or not 0 <= height <= 2:
        raise ValueError('invalid bounded aim request')
    player = actor_snapshot(client, discover_actor_address(client))
    player_owner = client.read('read32', player['address']-0x90+12)
    # The supervisor obtained this slot from the validated read-only unit list.
    address = target['address']
    if not 0x60000090 <= address < 0x68000000:
        raise RuntimeError('invalid target slot')
    process = None
    with Path(evidence).open('x') as log:
        def record(data):
            log.write(json.dumps(dict(time=time.time(), **data))+'\n')
            log.flush()
        try:
            deadline = time.monotonic()+seconds+.4
            while time.monotonic() < deadline:
                actor = actor_snapshot(client, discover_actor_address(client))
                if (client.status()['status'] != 'running' or actor['uuid'] != UUID
                        or actor['camera']['camera_mode'] != 4
                        or client.read('read32', actor['address']-0x90+12) != player_owner):
                    raise RuntimeError('player/gameplay ownership changed')
                flags, owner, *values = client.read_many([
                    ('read32', address-0x90+4), ('read32', address-0x90+12),
                    *[('read32', address+i*4) for i in range(3)]])
                if flags not in (0x9c020, 0x9c030, 0x9cc20, 0x5c020) or owner != target['owner']:
                    record(dict(status='target_changed', flags=flags, owner=owner))
                    raise RuntimeError('target ownership or lifecycle changed')
                position = [struct.unpack('>f', struct.pack('>I', v))[0] for v in values]
                angles = aim_angles(actor['camera']['position'], position, height)
                writes = [('write32', actor['angles_address']+4*i,
                           struct.unpack('>I', struct.pack('>f', v))[0])
                          for i, v in enumerate(angles)]
                record(dict(status='planned', player_owner=player_owner, target_owner=owner,
                            target_position=position, angles=angles, writes=writes))
                client.write_many(writes)
                record(dict(status='applied'))
                if seconds and process is None:
                    action = ['python3', control, 'pad', 'press', 'l1', 'r1', '--duration', str(seconds)]
                    record(dict(status='controller', command=action))
                    process = subprocess.Popen(action, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
                if not seconds or process.poll() is not None:
                    break
                time.sleep(.06)
            if process is not None:
                stdout, stderr = process.communicate(timeout=3)
                if process.returncode:
                    raise RuntimeError(stderr.decode(errors='replace'))
            record(dict(status='finished'))
        except Exception as exc:
            record(dict(status='failed', error=str(exc)))
            raise
        finally:
            subprocess.run(['python3', control, 'pad', 'clear', '--all'], check=True, capture_output=True)
            if process is not None and process.poll() is None:
                process.terminate()
                process.wait(timeout=3)


def main():
    from rpcs3_mission_route import live_context
    from rpcs3_visual_drive import Remote
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--host', default='a7950x')
    p.add_argument('--container', required=True)
    p.add_argument('--control', default='/run/tools/rpcs3ctl.py',
                   help='owned remote rpcs3ctl.py path; sibling modules are used for PINE helpers')
    p.add_argument('--trace', type=Path, required=True)
    p.add_argument('--selector', required=True)
    p.add_argument('--bubble', type=int, required=True)
    p.add_argument('--owner', type=lambda s: int(s, 0), required=True)
    p.add_argument('--definition', required=True)
    p.add_argument('--height', type=float, default=1.0)
    p.add_argument('--fire-seconds', type=float, default=0, help='0 records an aim-only screenshot for review')
    p.add_argument('--output-dir', type=Path, required=True)
    a = p.parse_args()
    if not 0 <= a.fire_seconds <= 4 or not 0 <= a.height <= 2:
        p.error('fire duration must be0..4 seconds and target height0..2m')
    a.output_dir.mkdir(parents=True, exist_ok=False)
    r = Remote(a.host, a.container, a.control, ':99')
    module_dir = str(Path(a.control).parent)
    _, bubble, actor = live_context(r, a.trace, a.selector)
    if bubble != a.bubble or actor['camera']['camera_mode'] != 4:
        raise RuntimeError('wrong bubble or non-gameplay camera')
    source = "import sys; sys.path.insert(0, " + repr(module_dir) + ")\n" + Path(__file__).with_name('rpcs3_mission_target.py').read_text()
    units = json.loads(r.command(['python3', '-c', source, '--list'], capture_output=True).stdout)
    targets = [u for u in units if u['owner'] == a.owner and u['definition'] == a.definition.lower()]
    if len(targets) != 1:
        raise RuntimeError('observed target no longer resolves uniquely')
    target = targets[0]
    angles = aim_angles(actor['camera']['position'], target['position'], a.height)
    (a.output_dir/'observation.json').write_text(json.dumps(dict(time=time.time(), actor=actor, target=target, angles=angles), indent=2)+'\n')
    evidence_dir = str(Path(a.control).parent.parent/'shots')
    r.command(['mkdir', '-p', evidence_dir], capture_output=True)
    evidence = f'{evidence_dir}/mission-aim-{time.time_ns()}.jsonl'
    r.shot(a.output_dir/'before.png')
    source = Path(__file__).read_text()
    code = "import sys,json;sys.path.insert(0,"+repr(module_dir)+");ns={'__name__':'camera_assist_module'};exec("+repr(source)+",ns);ns['camera_assist'](json.loads(sys.argv[1]),float(sys.argv[2]),float(sys.argv[3]),sys.argv[4],sys.argv[5])"
    try:
        r.command(['python3', '-c', code, json.dumps(target), str(a.height), str(a.fire_seconds), evidence, a.control], capture_output=True)
    except subprocess.CalledProcessError as exc:
        (a.output_dir/'remote-error.txt').write_bytes(exc.stderr or b'')
        raise RuntimeError('camera assist stopped; inspect remote-error.txt and camera-writes.jsonl') from None
    finally:
        r.ctl('pad', 'clear', '--all')
        r.shot(a.output_dir/'after.png')
        found = r.command(['python3', '-c', 'import pathlib,sys; print(pathlib.Path(sys.argv[1]).is_file())', evidence], capture_output=True)
        if found.stdout.strip() == b'True':
            with (a.output_dir/'camera-writes.jsonl').open('wb') as f:
                r.command(['cat', evidence], stdout=f)


if __name__ == '__main__':
    main()
