#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = ["Pillow"]
# ///
"""Record objective poses and replay ordered, guarded memory/controller hops.

Completing a hop is not mission completion. Expected objective text must be
observed after every hop; server rewards/progression require separate evidence.
The target's supporting collision must already be loaded in the source Current.
A pose previously safe in another Current does not establish loaded support.
Destination-bubble checks verify subsequent native travel; they do not make
unloaded geometry safe for the initial position write.
"""
import argparse
import json
import math
from pathlib import Path
import re
import subprocess
import time

from analyze_bap_activity_launches import parse_proto_fields, bytes_field, varint_field
from analyze_story_sensors import frames
from rpcs3_visual_drive import Remote, validate, primary_activity_connection
from rpcs3_memory_drive import inspect_npc_label
from verify_bubble_roundtrip import read_activity_sessions


def latest_selection(trace):
    selected = None
    for _, row in frames(trace):
        if row['id'] != 0x2a or row['direction'] != 'client_to_server':
            continue
        fields = parse_proto_fields(bytes.fromhex(row['payload_hex']))
        subtype, value = varint_field(fields, 2), bytes_field(fields, 11)
        if subtype and subtype.value == 4 and value and value.body:
            selected = (value.body.hex(), row['frame_ts'])
    if not selected:
        raise RuntimeError('no activity selection in trace')
    return selected


def latest_selector(trace):
    return latest_selection(trace)[0]


def observed_trigger_signals(trace, connection, since):
    """Read only the complete observed 2665 trigger form from this launch."""
    from analyze_collection_trial import incident
    from verify_bubble_roundtrip import Bits
    found = set()
    for conn, row in frames(trace):
        if conn != connection or row['id'] != 8 or row['frame_ts'] < since:
            continue
        p = bytes.fromhex(row['payload_hex'])
        # C08's +17 word is an opaque sender bitmask, not body data or
        # authorization. Paired clients legitimately report nonzero values.
        # Connection/launch ownership remains scoped by the caller.
        if (len(p) < 21 or p[9:13] != b'\0\0\0\x12'
                or int.from_bytes(p[13:17], 'big') != len(p) - 21):
            continue
        try:
            x = incident(p[21:])
            data = bytes.fromhex(x['payload_hex'])
            if x['events'] != [2665] or x['arguments'] or len(data) != 49:
                continue
            b = Bits(data); b.pos = 303
            found.add(f'{b.u(32):08x}:{b.u(7)-1}:{b.u(16)-32768}')
        except (ValueError, IndexError):
            continue
    return found


def wait_for_trigger_signal(trace, connection, since, signal, check_context, timeout=15):
    """Allow delayed scene activation/reporting without sending more inputs."""
    deadline = time.monotonic() + timeout
    while True:
        check_context()
        signals = observed_trigger_signals(trace, connection, since)
        if signal in signals:
            return signals
        if time.monotonic() >= deadline:
            raise RuntimeError('expected trigger signal not observed in this launch')
        time.sleep(.5)


def validate_route(route):
    if route.get('version') != 1 or not route.get('mission') or not route.get('game_uuid'):
        raise ValueError('version, mission and executable UUID required')
    if not re.fullmatch(r'[0-9a-f]{2,128}', route.get('selector_hex', '')) or len(route['selector_hex']) % 2:
        raise ValueError('invalid activity selector')
    hops = route['hops']
    if not 1 <= len(hops) <= 128:
        raise ValueError('route requires 1..128 measured hops')
    ids = set()
    for hop in hops:
        if not re.fullmatch(r'[a-z0-9_-]{1,64}', hop['id']) or hop['id'] in ids:
            raise ValueError('hop IDs must be unique filename-safe labels')
        ids.add(hop['id'])
        for key, n in [('position', 3), ('angles', 2)]:
            values = hop[key]
            if len(values) != n or not all(isinstance(v, (int, float)) and math.isfinite(v) for v in values):
                raise ValueError(f'invalid {key}')
        if any(abs(v) >= 10000 for v in hop['position']) or abs(hop['angles'][0]) > 2*math.pi or abs(hop['angles'][1]) > 1.4:
            raise ValueError('pose outside validated limits')
        if not all(isinstance(hop[k], int) and 0 <= hop[k] < 1024 for k in ('from_bubble', 'to_bubble')):
            raise ValueError('source and destination bubble required')
        if 'required_loaded_bubble' in hop:
            loaded = hop['required_loaded_bubble']
            if type(loaded) is not int or not 0 <= loaded < 1024:
                raise ValueError('required_loaded_bubble must be an integer bubble index')
        if not isinstance(hop['expect_text'], str) or (not hop['expect_text'].strip() and hop.get('verify_bubble_only') is not True):
            raise ValueError('hop requires objective text or explicit bubble-only verification')
        # Authored interaction holds can exceed the visual driver's four-second
        # observation window (the ship's Ghost deployment needs five seconds).
        validate(dict(status='continue', actions=hop.get('actions', [])), press_limit=8, allow_face=True)
        if not 0 <= hop.get('dwell_seconds', 2) <= 120:
            raise ValueError('invalid dwell')
        if hop.get('expect_signal') is not None and not re.fullmatch(r'[0-9a-f]{8}:\d{1,3}:\d{1,5}', hop['expect_signal']):
            raise ValueError('invalid expected trigger signal')
        if 'preserve_view' in hop and not isinstance(hop['preserve_view'], bool):
            raise ValueError('preserve_view must be a boolean')
        if 'prealign_view' in hop and not isinstance(hop['prealign_view'], bool):
            raise ValueError('prealign_view must be a boolean')
        if hop.get('prealign_view') and hop.get('preserve_view'):
            raise ValueError('prealign_view conflicts with preserve_view')
        region = hop.get('text_region')
        if region is not None and (len(region) != 4 or not all(math.isfinite(v) and 0 <= v <= 1 for v in region) or region[0] >= region[2] or region[1] >= region[3]):
            raise ValueError('invalid text region')
    return hops


def require_loaded_support(hop, current_bubble):
    """Keep a known floor's residency independent of travel expectations.

    This explicit pre-write requirement covers routes whose support was proved
    in one admitted Current. Paired-spawn boundary routes need their own native
    preload evidence; a different to_bubble is not such evidence.
    """
    required = hop.get('required_loaded_bubble')
    if required is not None and current_bubble != required:
        raise RuntimeError(
            f"supporting collision requires loaded bubble {required} at {hop['id']}; "
            f"current bubble is {current_bubble}")


def live_context(remote, trace, selector, connection=None, since=0, *, require_actor=True):
    selected, selected_at = latest_selection(trace)
    if selected != selector:
        raise RuntimeError('activity selector changed or wrong mission')
    if json.loads(remote.ctl('pine', 'status').stdout)['status'] != 'running':
        raise RuntimeError('emulator is not running')
    sessions = read_activity_sessions(trace, decode_sensor_state=False)
    if connection is None:
        connection = primary_activity_connection(sessions, selected_at)
    s = sessions[connection]
    if time.time()-s['last_client'] >= 15 or any(e['client'] and e['kind'] == 14 for e in s['events']):
        raise RuntimeError('activity left or traffic stalled')
    if require_actor:
        actor = json.loads(remote.ctl('memory', 'actor').stdout)
    else:
        camera = json.loads(remote.ctl('memory', 'pose').stdout)
        if camera['camera_mode'] not in (0, 4):
            raise RuntimeError('playable camera ended during controller sequence')
        actor = {'camera': camera}
    return connection, s['transitions'][-1]['index'], actor


def ocr(remote, path):
    result = subprocess.run(['ssh', '-o', 'BatchMode=yes', remote.host,
                             'tesseract stdin stdout --psm 11'],
                            input=path.read_bytes(), capture_output=True, check=True, timeout=25)
    return result.stdout.decode(errors='replace')


def relocation_rejected_before_write(remote, evidence, error):
    # These checks precede creation of the helper's exclusive write journal.
    # A missing journal plus one of these exact errors proves no write began;
    # any planned/unverified journal, unknown error, or failed probe is fatal.
    guards = {
        'error: player posture must settle before relocating',
        'error: player must be stationary before relocating',
        'error: actor moved since the expected position was recorded',
        'error: camera turned since expected angles were recorded',
        'error: physics component belongs to another entity',
    }
    if error not in guards:
        return False
    try:
        remote.command(['test', '!', '-e', evidence], capture_output=True)
        return True
    except subprocess.SubprocessError:
        return False


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('mode', choices=['record', 'replay', 'validate'])
    ap.add_argument('route', type=Path)
    ap.add_argument('--host', default='a7950x')
    ap.add_argument('--container')
    ap.add_argument('--control', default='/run/tools/rpcs3ctl.py')
    ap.add_argument('--display', default=':99')
    ap.add_argument('--trace', type=Path)
    ap.add_argument('--output-dir', type=Path)
    ap.add_argument('--mission', help='human-reviewed mission title for a new route')
    ap.add_argument('--id', help='new checkpoint ID')
    ap.add_argument('--objective', help='visible objective/marker description')
    ap.add_argument('--start-hop', help='resume at this measured hop; all live checks still apply')
    args = ap.parse_args()
    if args.mode == 'validate':
        hops = validate_route(json.loads(args.route.read_text()))
        print(json.dumps({'valid': True, 'hops': len(hops)})); return 0
    if not all((args.container, args.trace, args.output_dir)):
        ap.error('live modes require --container, --trace and --output-dir')
    if args.mode == 'record' and (not args.objective or not args.id or not re.fullmatch(r'[a-z0-9_-]{1,64}', args.id)):
        ap.error('record requires --objective and a filename-safe --id')
    remote = Remote(args.host, args.container, args.control, args.display)
    out = args.output_dir
    out.mkdir(parents=True, exist_ok=False)
    start = time.time()
    result = dict(status='failed', started_at=start, steps=[], mission_completion_verified=False)
    try:
        route = json.loads(args.route.read_text()) if args.route.exists() else None
        if args.mode == 'replay':
            if route is None:
                raise ValueError('route does not exist')
            hops = validate_route(route)
            if any(h.get('text_region') for h in hops):
                try:
                    import PIL.Image  # Check OCR dependency before the first write.
                except ImportError as exc:
                    raise RuntimeError('run this script through uv run to install Pillow') from exc
            if args.start_hop:
                start_index = next((i for i, h in enumerate(hops) if h['id'] == args.start_hop), None)
                if start_index is None:
                    raise ValueError('unknown start hop')
                hops = hops[start_index:]
        selector = route['selector_hex'] if route else latest_selector(args.trace)
        remote.ctl('pad', 'clear', '--all')
        conn, bubble, actor = live_context(remote, args.trace, selector, since=start)
        if route and route['game_uuid'] != actor['uuid']:
            raise RuntimeError('route executable UUID mismatch')
        if args.mode == 'record':
            if route is None:
                if not args.mission:
                    raise ValueError('new route requires --mission')
                route = dict(version=1, mission=args.mission, selector_hex=selector,
                             game_uuid=actor['uuid'], hops=[])
            if any(h['id'] == args.id for h in route['hops']):
                raise ValueError('checkpoint already recorded')
            remote.shot(out/'checkpoint.png')
            text = ocr(remote, out/'checkpoint.png')
            route['hops'].append(dict(id=args.id, objective=args.objective,
                position=actor['position'], angles=actor['angles'], from_bubble=bubble,
                to_bubble=bubble, required_loaded_bubble=bubble,
                actions=[], expect_text=args.objective, dwell_seconds=2,
                recorded_at=start, screenshot=str(out/'checkpoint.png'),
                note='Observed pose; review approach/trigger actions before replay. Not an objective-completion claim.'))
            (out/'observation.json').write_text(json.dumps(dict(actor=actor, text=text, connection=conn), indent=2)+'\n')
            args.route.write_text(json.dumps(route, indent=2)+'\n')
            result['status'] = 'recorded'
        else:
            for hop in hops:
                _, bubble, actor = live_context(remote, args.trace, selector, conn, start)
                if bubble != hop['from_bubble']:
                    raise RuntimeError(f"wrong source bubble at {hop['id']}")
                require_loaded_support(hop, bubble)
                step = dict(id=hop['id'], before=actor, started_at=time.time())
                result['steps'].append(step)
                if hop.get('prealign_view'):
                    # Fist of Havoc/flinch can leave the view pitched down far
                    # enough to reject the standing eye-height check. Set only
                    # the already requested view, then reacquire physics with
                    # all existing position/ownership guards still enabled.
                    if actor['uuid'] != route['game_uuid']:
                        raise RuntimeError('route executable UUID changed')
                    view_evidence = f"/run/shots/mission-{int(start*1000)}-{hop['id']}-view.json"
                    view_failed = False
                    try:
                        remote.ctl('memory', 'actor', '--expect-angles', *actor['angles'],
                                   '--angles', *hop['angles'], '--output', view_evidence)
                    except Exception:
                        view_failed = True
                        raise
                    finally:
                        try:
                            with (out/f"{hop['id']}-view.json").open('wb') as f:
                                remote.command(['cat', view_evidence], stdout=f)
                        except Exception as exc:
                            step['view_evidence_error'] = str(exc)
                            if not view_failed:
                                raise
                    _, bubble, actor = live_context(remote, args.trace, selector, conn, start)
                    if bubble != hop['from_bubble']:
                        raise RuntimeError('source bubble changed during view alignment')
                    step['view_aligned'] = True
                # Retry read-only discovery and only proven pre-write guard
                # rejections. Never retry a write that may have started.
                settle_deadline = time.monotonic()+8
                while True:
                    while True:
                        try:
                            actor = json.loads(remote.ctl('memory', 'actor', '--physics-component', 'auto').stdout)
                            break
                        except subprocess.CalledProcessError:
                            if time.monotonic() >= settle_deadline:
                                raise
                            step['physics_settle_retries'] = step.get('physics_settle_retries', 0)+1
                            time.sleep(.25)
                    _, bubble, _ = live_context(remote, args.trace, selector, conn, start, require_actor=False)
                    if bubble != hop['from_bubble']:
                        raise RuntimeError(f"source bubble changed while settling at {hop['id']}")
                    require_loaded_support(hop, bubble)
                    step['before'] = actor
                    evidence = f"/run/shots/mission-{int(start*1000)}-{hop['id']}.json"
                    print(json.dumps(dict(hop=hop['id'], position=hop['position'], angles=hop['angles'])), flush=True)
                    write_failed = False
                    prewrite_rejected = False
                    try:
                        view_args = [] if hop.get('preserve_view') else [
                            '--expect-angles', *actor['angles'], '--angles', *hop['angles']]
                        # The native component pool can compact during the
                        # released verification frame. Auto resolution pins the
                        # same player lifetime and rechecks its unique live body;
                        # an explicit stale component would reject that readback.
                        remote.ctl('memory', 'actor', '--physics-component', 'auto',
                                   '--expect', *actor['position'], '--position', *hop['position'],
                                   *view_args, '--output', evidence)
                    except Exception as exc:
                        write_failed = True
                        detail = getattr(exc, 'stderr', None)
                        if isinstance(detail, bytes):
                            detail = detail.decode(errors='replace').strip()
                        step['write_error'] = detail or str(exc)
                        prewrite_rejected = relocation_rejected_before_write(remote, evidence, step['write_error'])
                        if time.monotonic() < settle_deadline and prewrite_rejected:
                            step.setdefault('prewrite_rejections', []).append(step.pop('write_error'))
                            time.sleep(.25)
                            continue
                        raise RuntimeError(step['write_error']) from exc
                    finally:
                        try:
                            if prewrite_rejected:
                                pass
                            else:
                                with (out/f"{hop['id']}-write.json").open('wb') as f:
                                    remote.command(['cat', evidence], stdout=f)
                        except Exception as exc:
                            # Pre-write guards may reject the request before any
                            # evidence file exists. Preserve the original error.
                            step['write_evidence_error'] = str(exc)
                            if not write_failed:
                                raise
                    break
                for action in hop.get('actions', []):
                    # Super/jump animations can temporarily detach the camera
                    # from the root; only writes require a matched transform.
                    live_context(remote, args.trace, selector, conn, start, require_actor=False)
                    details = remote.action(action)
                    if action['kind'] == 'face':
                        step.setdefault('heading_checks', []).append(details)
                        if not details or not details.get('reached'):
                            raise RuntimeError('controller did not reach the requested heading')
                    # Let released input reach the next rendered pose before
                    # comparing the camera with the actor transform. Sprint
                    # can otherwise leave these reads on adjacent frames.
                    if action['kind'] != 'wait':
                        time.sleep(0.5)
                deadline = time.monotonic()+30
                actor_settle_deadline = time.monotonic()+8
                while True:
                    try:
                        _, bubble, actor = live_context(remote, args.trace, selector, conn, start)
                    except subprocess.CalledProcessError:
                        # A super may still own the camera after its input hold.
                        # Retry read-only actor acquisition briefly; never retry
                        # the memory write or bypass a selector/network guard.
                        if time.monotonic() >= actor_settle_deadline:
                            raise
                        step['actor_settle_retries'] = step.get('actor_settle_retries', 0)+1
                        time.sleep(0.25)
                        continue
                    if bubble == hop['to_bubble']:
                        break
                    if time.monotonic() >= deadline:
                        raise RuntimeError('destination bubble not reached')
                    time.sleep(1)
                deadline = time.monotonic()+hop.get('dwell_seconds', 2)
                while time.monotonic() < deadline:
                    _, bubble, _ = live_context(remote, args.trace, selector, conn, start, require_actor=False)
                    if bubble != hop['to_bubble']:
                        raise RuntimeError('left destination during dwell')
                    time.sleep(min(1, max(0, deadline-time.monotonic())))
                shot = out/f"{hop['id']}.png"
                remote.shot(shot)
                if hop.get('text_region'):
                    step['text_check'] = inspect_npc_label(shot, hop['expect_text'], args.host, hop['text_region'])
                    text = step['text_check']['text']
                else:
                    text = ocr(remote, shot)
                step.update(text=text, after=actor, ended_at=time.time())
                normalize = lambda s: re.sub(r'[^a-z0-9]', '', s.lower())
                if hop['expect_text'] and normalize(hop['expect_text']) not in normalize(text):
                    raise RuntimeError('expected objective text not recognized; inspect saved screenshot')
                if hop.get('expect_signal'):
                    signals = wait_for_trigger_signal(
                        args.trace, conn, latest_selection(args.trace)[1], hop['expect_signal'],
                        lambda: live_context(remote, args.trace, selector, conn, start, require_actor=False))
                    step['observed_signals'] = sorted(signals)
                    step['signal_verified_at'] = time.time()
                live_context(remote, args.trace, selector, conn, start)
            result['status'] = 'route_passed'
    except (Exception, KeyboardInterrupt) as exc:
        result['error'] = str(exc)
    finally:
        try:
            remote.ctl('pad', 'clear', '--all')
        except Exception as exc:
            result.update(status='cleanup_failed', cleanup_error=str(exc))
        result['elapsed'] = time.time()-start
        (out/'summary.json').write_text(json.dumps(result, indent=2)+'\n')
        print(json.dumps({k: result.get(k) for k in ('status', 'error', 'elapsed', 'mission_completion_verified')}), flush=True)
    return 0 if result['status'] in ('recorded', 'route_passed') else 1


if __name__ == '__main__':
    raise SystemExit(main())
