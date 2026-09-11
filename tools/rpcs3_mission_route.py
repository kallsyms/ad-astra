#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = ["Pillow"]
# ///
"""Record objective poses and replay ordered, guarded memory/controller hops.

Completing a hop is not mission completion. Expected objective text must be
observed after every hop; server rewards/progression require separate evidence.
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
from rpcs3_visual_drive import Remote, validate
from rpcs3_memory_drive import inspect_npc_label
from verify_bubble_roundtrip import analyze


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


def validate_route(route):
    if route.get('version') != 1 or not route.get('mission') or not route.get('game_uuid'):
        raise ValueError('version, mission and executable UUID required')
    if not re.fullmatch(r'[0-9a-f]{2,128}', route.get('selector_hex', '')) or len(route['selector_hex']) % 2:
        raise ValueError('invalid activity selector')
    hops = route['hops']
    if not 1 <= len(hops) <= 64:
        raise ValueError('route requires 1..64 measured hops')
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
        if not isinstance(hop['expect_text'], str) or (not hop['expect_text'].strip() and hop.get('verify_bubble_only') is not True):
            raise ValueError('hop requires objective text or explicit bubble-only verification')
        # Authored interaction holds can exceed the visual driver's four-second
        # observation window (the ship's Ghost deployment needs five seconds).
        validate(dict(status='continue', actions=hop.get('actions', [])), press_limit=8)
        if not 0 <= hop.get('dwell_seconds', 2) <= 120:
            raise ValueError('invalid dwell')
        region = hop.get('text_region')
        if region is not None and (len(region) != 4 or not all(math.isfinite(v) and 0 <= v <= 1 for v in region) or region[0] >= region[2] or region[1] >= region[3]):
            raise ValueError('invalid text region')
    return hops


def live_context(remote, trace, selector, connection=None, since=0):
    selected, selected_at = latest_selection(trace)
    if selected != selector:
        raise RuntimeError('activity selector changed or wrong mission')
    if json.loads(remote.ctl('pine', 'status').stdout)['status'] != 'running':
        raise RuntimeError('emulator is not running')
    sessions = analyze(trace)['sessions']
    if connection is None:
        eligible = [(k, s) for k, s in sessions.items() if s['transitions'] and s['transitions'][-1]['time'] >= selected_at and time.time()-s['last_client'] < 15]
        if not eligible:
            raise RuntimeError('no fresh decoded in-world bubble; finish menu/loading first')
        connection, _ = max(eligible, key=lambda pair: pair[1]['last_client'])
    s = sessions[connection]
    if time.time()-s['last_client'] >= 15 or any(e['client'] and e['kind'] == 14 for e in s['events']):
        raise RuntimeError('activity left or traffic stalled')
    actor = json.loads(remote.ctl('memory', 'actor').stdout)
    return connection, s['transitions'][-1]['index'], actor


def ocr(remote, path):
    result = subprocess.run(['ssh', '-o', 'BatchMode=yes', remote.host,
                             'tesseract stdin stdout --psm 11'],
                            input=path.read_bytes(), capture_output=True, check=True, timeout=25)
    return result.stdout.decode(errors='replace')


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
                to_bubble=bubble, actions=[], expect_text=args.objective, dwell_seconds=2,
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
                step = dict(id=hop['id'], before=actor, started_at=time.time())
                result['steps'].append(step)
                evidence = f"/run/shots/mission-{int(start*1000)}-{hop['id']}.json"
                print(json.dumps(dict(hop=hop['id'], position=hop['position'], angles=hop['angles'])), flush=True)
                try:
                    remote.ctl('memory', 'actor', '--physics-component', 'auto',
                               '--expect', *actor['position'], '--expect-angles', *actor['angles'],
                               '--position', *hop['position'], '--angles', *hop['angles'], '--output', evidence)
                finally:
                    with (out/f"{hop['id']}-write.json").open('wb') as f:
                        remote.command(['cat', evidence], stdout=f)
                for action in hop.get('actions', []):
                    live_context(remote, args.trace, selector, conn, start)
                    remote.action(action)
                deadline = time.monotonic()+30
                while True:
                    _, bubble, actor = live_context(remote, args.trace, selector, conn, start)
                    if bubble == hop['to_bubble']:
                        break
                    if time.monotonic() >= deadline:
                        raise RuntimeError('destination bubble not reached')
                    time.sleep(1)
                deadline = time.monotonic()+hop.get('dwell_seconds', 2)
                while time.monotonic() < deadline:
                    _, bubble, _ = live_context(remote, args.trace, selector, conn, start)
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
