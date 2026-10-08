#!/usr/bin/env python3
"""Bounded assisted aiming at an explicitly observed unit or controlled object.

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



def aim_angles(camera_position, target_position, height, target_kind='npc'):
    if target_kind not in ('npc', 'object') or len(camera_position) != 3 or len(target_position) != 3:
        raise ValueError('unsupported target geometry')
    maximum = 150 if target_kind == 'object' else 80
    delta = [b-a for a, b in zip(camera_position, target_position)]
    delta[2] += height
    distance = math.sqrt(sum(v*v for v in delta))
    if not all(math.isfinite(v) for v in delta) or not 1 < distance < maximum:
        raise ValueError(f'{target_kind} target must be between1 and{maximum}m from the camera')
    yaw = math.atan2(delta[1], delta[0])
    pitch = -math.atan2(delta[2], math.hypot(*delta[:2]))
    if abs(pitch) > 1.4:
        raise ValueError('target is outside supported camera pitch')
    return [yaw, pitch]


def require_object_target(observed, expected):
    """Identity changes stop the attempt; no automatic replacement targeting."""
    for field in ('key', 'index', 'definition', 'entity_handle', 'sensed_generation'):
        if observed[field] != expected[field]:
            raise RuntimeError(f'object target {field} changed')
    if not observed['sensed_has_live_entity'] or observed['sensed_generation'] <= 0:
        raise RuntimeError('object target lacks a current live generation')
    return int(observed['entity_handle'], 16), observed['position']


def observe_object_target(pid, key, index, config, owner, generation):
    from rpcs3ctl import PineClient
    from rpcs3_interaction_target import read_target
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import UUID, verify_peer
    verify_peer(28012, pid)
    client = PineClient()
    if client.query_string('uuid') != UUID:
        raise RuntimeError('unsupported executable')
    snapshot = catalog(client)
    entries = [entry for entry in snapshot['sensors'] if int(entry['key'], 16) == key
               and entry['variant'] == 4 and entry['index'] == index]
    if len(entries) != 1:
        raise RuntimeError('object controller does not resolve uniquely')
    observed = read_target(client, entries[0], config)
    require_object_target(observed, dict(key=f'{key:08x}', index=index,
                          definition=f'{config:08x}', entity_handle=f'{owner:08x}',
                          sensed_generation=generation))
    if (client.status()['status'] != 'running' or client.query_string('uuid') != UUID
            or client.read('read16', 0x01a1dec0) != snapshot['activity_registry']):
        raise RuntimeError('activity changed during object discovery')
    verify_peer(28012, pid)
    return dict(observed, target_kind='object', owner=owner, pid=pid,
                sensor_entry=entries[0], activity_registry=snapshot['activity_registry'])


def read_aim_target(client, target):
    """Read the same current owner using that target family's own guards."""
    import struct
    if target.get('target_kind', 'npc') == 'object':
        from rpcs3_interaction_target import read_target
        if client.read('read16', 0x01a1dec0) != target['activity_registry']:
            raise RuntimeError('object activity registry changed')
        observed = read_target(client, target['sensor_entry'], int(target['definition'], 16))
        return require_object_target(observed, target)
    if target.get('target_kind', 'npc') != 'npc':
        raise RuntimeError('unsupported target family')
    from rpcs3_mission_target import UNIT_FLAGS
    address = target['address']
    if not 0x60000090 <= address < 0x68000000:
        raise RuntimeError('invalid target slot')
    flags, owner, *values = client.read_many([
        ('read32', address-0x90+4), ('read32', address-0x90+12),
        *[('read32', address+i*4) for i in range(3)]])
    if flags not in UNIT_FLAGS or owner != target['owner']:
        raise RuntimeError('target ownership or lifecycle changed')
    return owner, [struct.unpack('>f', struct.pack('>I', v))[0] for v in values]


def actor_aim_origin(actor):
    """Face from the player root with a relic; sight from the camera with a gun."""
    if actor['camera']['camera_mode'] == 0:
        return actor['position']
    if actor['camera']['camera_mode'] == 4:
        return actor['camera']['position']
    raise RuntimeError('playable following or first-person camera required')


def camera_assist(target, height, seconds, evidence, control="/run/tools/rpcs3ctl.py"):
    """One camera/fire loop, with independently guarded unit/object readers."""
    import struct
    import subprocess
    from rpcs3ctl import PineClient
    from rpcs3_memory import actor_snapshot, discover_actor_address
    from rpcs3_mission_target import UUID
    client = PineClient()
    if not 0 <= seconds <= 15 or not 0 <= height <= 6:
        raise ValueError('invalid bounded aim request')
    # actor_snapshot independently validates the following camera's player
    # owner. Held relics may be aimed there, but gunfire requires first person.
    allowed_camera_modes = (0, 4) if seconds == 0 else (4,)
    player = actor_snapshot(client, discover_actor_address(client))
    player_owner = client.read('read32', player['address']-0x90+12)
    target_kind = target.get('target_kind', 'npc')
    process = None
    with Path(evidence).open('x') as log:
        def record(data):
            log.write(json.dumps(dict(time=time.time(), **data))+'\n')
            log.flush()
        try:
            deadline = time.monotonic()+seconds+.4
            while time.monotonic() < deadline:
                if target_kind == 'object':
                    from rpcs3_transition_state import verify_peer
                    verify_peer(28012, target['pid'])
                actor = actor_snapshot(client, discover_actor_address(client))
                if (client.status()['status'] != 'running' or actor['uuid'] != UUID
                        or actor['camera']['camera_mode'] not in allowed_camera_modes
                        or client.read('read32', actor['address']-0x90+12) != player_owner):
                    raise RuntimeError('player/gameplay ownership changed')
                owner, position = read_aim_target(client, target)
                origin = actor_aim_origin(actor)
                angles = aim_angles(origin, position, height, target_kind)
                writes = [('write32', actor['angles_address']+4*i,
                           struct.unpack('>I', struct.pack('>f', v))[0])
                          for i, v in enumerate(angles)]
                record(dict(status='planned', player_owner=player_owner, target_owner=owner,
                            target_position=position, aim_origin=origin,
                            camera_mode=actor['camera']['camera_mode'], angles=angles, writes=writes))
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
    p.add_argument('--definition', help='NPC entity definition; incompatible with object-controller mode')
    p.add_argument('--object-key', type=lambda value: int(value, 16))
    p.add_argument('--object-index', type=int)
    p.add_argument('--object-config', type=lambda value: int(value, 16))
    p.add_argument('--object-generation', type=int)
    p.add_argument('--pid', type=int, help='required expected emulator PID for object-controller mode')
    p.add_argument('--height', type=float, default=1.0)
    p.add_argument('--fire-seconds', type=float, default=0, help='0 records an aim-only screenshot for review')
    p.add_argument('--output-dir', type=Path, required=True)
    a = p.parse_args()
    if not 0 <= a.fire_seconds <= 15 or not 0 <= a.height <= 6:
        p.error('fire duration must be0..15 seconds and target height0..6m')
    object_args = (a.object_key, a.object_index, a.object_config, a.object_generation)
    object_mode = any(value is not None for value in object_args)
    if object_mode:
        if (any(value is None for value in object_args) or a.definition is not None
                or a.pid is None or a.pid <= 0 or not 0 <= a.owner < 0xffffffff
                or not 0 <= a.object_key <= 0xffffffff or not 0 <= a.object_index <= 65535
                or not 0 <= a.object_config <= 0xffffffff or not 0 < a.object_generation <= 0x7fffffff):
            p.error('object mode requires PID, key/index/config/generation and full owner, without --definition')
    elif a.definition is None:
        p.error('NPC mode requires --definition')
    a.output_dir.mkdir(parents=True, exist_ok=False)
    r = Remote(a.host, a.container, a.control, ':99')
    module_dir = str(Path(a.control).parent)
    _, bubble, actor = live_context(r, a.trace, a.selector)
    allowed_camera_modes = (0, 4) if a.fire_seconds == 0 else (4,)
    if bubble != a.bubble or actor['camera']['camera_mode'] not in allowed_camera_modes:
        raise RuntimeError('wrong bubble or non-gameplay camera')
    if object_mode:
        source = Path(__file__).read_text()
        code = ("import sys,json;sys.path.insert(0," + repr(module_dir) + ");"
                "ns={'__name__':'aim_observer'};exec(" + repr(source) + ",ns);"
                "print(json.dumps(ns['observe_object_target'](*json.loads(sys.argv[1]))))")
        request = [a.pid, a.object_key, a.object_index, a.object_config, a.owner, a.object_generation]
        target = json.loads(r.command(['python3', '-c', code, json.dumps(request)], capture_output=True).stdout)
    else:
        source = "import sys; sys.path.insert(0, " + repr(module_dir) + ")\n" + Path(__file__).with_name('rpcs3_mission_target.py').read_text()
        units = json.loads(r.command(['python3', '-c', source, '--list'], capture_output=True).stdout)
        targets = [u for u in units if u['owner'] == a.owner and u['definition'] == a.definition.lower()]
        if len(targets) != 1:
            raise RuntimeError('observed target no longer resolves uniquely')
        target = targets[0]
    angles = aim_angles(actor_aim_origin(actor), target['position'], a.height,
                        target.get('target_kind', 'npc'))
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
