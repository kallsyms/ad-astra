#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = ["Pillow"]
# ///
"""Continue Guardian rewards and verify automatic City arrival and Tower admission.

Use a fresh run's trace. Only results/cinematic controller inputs are sent;
no activity selector, completion flag, inventory or actor memory is changed.
"""
import argparse
import json
from pathlib import Path
import subprocess
import time

from analyze_collection_trial import incident
from analyze_story_sensors import frames
from rpcs3_mission_route import ocr
from rpcs3_visual_drive import Remote
from verify_bubble_roundtrip import Bits, authority

CITY_SELECTION = bytes.fromhex('08d992bcf50610ae90e2eb04')
TOWER_SELECTION = bytes.fromhex('08fbf5a0f90d10c8cb80f605')


def arrival_events(trace):
    result = dict(city_selection=None, tower_selection=None, movies={}, tower_current=None,
                  tower_last_client=0, tower_left=False)
    tower_connection = None
    for connection, row in frames(trace):
        payload = bytes.fromhex(row['payload_hex'])
        stamp = dict(frame=row['frame_order'], time=row['frame_ts'], connection=connection)
        if row['id'] == 0x2a:
            if payload.endswith(CITY_SELECTION):
                result['city_selection'] = stamp
            if payload.endswith(TOWER_SELECTION):
                result['tower_selection'] = stamp
        if row['id'] != 8 or len(payload) < 21:
            continue
        kind = int.from_bytes(payload[9:13], 'big')
        schema = payload[21:]
        try:
            if kind == 0x12:
                value = incident(schema)
                data = bytes.fromhex(value['payload_hex'])
                if len(data) == 53 and value['events'] in ([2120], [1393], [734]):
                    bits = Bits(data)
                    bits.pos = 303
                    key, family, index = bits.u(32), bits.u(7)-1, bits.u(16)-32768
                    if key == 0x2fe7dbe6 and family == 6 and index in (0, 1):
                        result['movies'].setdefault(str(index), {})[str(value['events'][0])] = stamp
            if kind == 0x15 and result['tower_selection']:
                value = authority(schema, allow_unparsed_tail=True)
                if value.get('current', {}).get('index') == 24:
                    tower_connection = connection
                    if result['tower_current'] is None:
                        result['tower_current'] = stamp
        except (ValueError, IndexError, KeyError):
            continue
        if connection == tower_connection:
            result['tower_last_client'] = row['frame_ts']
            result['tower_left'] |= kind == 0x0e
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--host', default='a7950x')
    p.add_argument('--container', required=True)
    p.add_argument('--trace', type=Path, required=True)
    p.add_argument('--output-dir', type=Path, required=True)
    p.add_argument('--timeout', type=float, default=600)
    p.add_argument('--dwell', type=float, default=60)
    p.add_argument('--skip-cinematics', action='store_true')
    args = p.parse_args()
    if args.timeout <= 0 or args.dwell < 30:
        p.error('positive timeout and at least 30 seconds of Tower dwell required')
    args.output_dir.mkdir(parents=True, exist_ok=False)
    remote = Remote(args.host, args.container, '/run/tools/rpcs3ctl.py', ':99')
    deadline = time.monotonic() + args.timeout
    continued = False
    last_continue = 0.0
    continue_controls = []
    notice_controls = []
    skipped = set()
    skip_controls = []
    observed = set()
    try:
        while time.monotonic() < deadline:
            events = arrival_events(args.trace)
            for index, movie in events['movies'].items():
                if '2120' in movie and index not in observed:
                    remote.shot(args.output_dir/f'city-movie-{index}.png')
                    observed.add(index)
                if args.skip_cinematics and '2120' in movie and '1393' not in movie and index not in skipped:
                    remote.ctl('pad', 'press', 'triangle', '--duration', '4')
                    skip_controls.append(dict(movie=index, control='triangle', seconds=4))
                    time.sleep(1)
                    # Confirm the active movie before sending the alternate
                    # dismiss control used by the intro cinematic UI.
                    current_movie = arrival_events(args.trace)['movies'].get(index, {})
                    if '1393' not in current_movie and '734' not in current_movie:
                        remote.ctl('pad', 'press', 'circle', '--duration', '2.5')
                        skip_controls.append(dict(movie=index, control='circle', seconds=2.5))
                    skipped.add(index)
            if not events['city_selection'] and not events['movies'] and time.monotonic() - last_continue >= 5:
                shot = args.output_dir/'results.png'
                remote.shot(shot)
                text = ' '.join(ocr(remote, shot).upper().split())
                if 'OK' in text and any(title in text for title in ('ARMSDAY', 'EVERVERSE GRAND OPENING')):
                    # First-visit notices can cover the automatic launch UI.
                    # Acknowledge only a recognized notice, never Back from
                    # the results page or an arbitrary orbit/menu screen.
                    remote.ctl('pad', 'press', 'cross', '--duration', '.3')
                    notice_controls.append(dict(time=time.time(), text=text, control='cross'))
                    (args.output_dir/'notice-controls.json').write_text(json.dumps(notice_controls, indent=2)+'\n')
                    last_continue = time.monotonic()
                elif 'CONTINUE' in text and ('ACTIVITY REWARDS' in text or 'MISSION SUMMARY' in text):
                    if not continued:
                        (args.output_dir/'mission-results.png').write_bytes(shot.read_bytes())
                    hold = 4 if not continue_controls else 8
                    remote.ctl('pad', 'press', 'triangle', '--duration', str(hold))
                    continued = True
                    control = dict(time=time.time(), control='triangle', seconds=hold)
                    continue_controls.append(control)
                    (args.output_dir/'continue-controls.json').write_text(json.dumps(continue_controls, indent=2)+'\n')
                    print('Continue input: '+json.dumps(control), flush=True)
                    # Continue is a hold action, as in mission_results.
                    # Slow emulation may need a longer wall-clock retry.
                    # The results page can render before Continue accepts
                    # input. Retry only while that page is still visible.
                    last_continue = time.monotonic()
            complete_movies = all('2120' in events['movies'].get(str(i), {}) and
                                  '734' in events['movies'].get(str(i), {}) for i in (0, 1))
            current = events['tower_current']
            if events['city_selection'] and complete_movies and current and events['tower_last_client'] - current['time'] >= args.dwell:
                if events['tower_left']:
                    raise RuntimeError('Tower client left during verification')
                try:
                    actor = json.loads(remote.ctl('memory', 'actor').stdout)
                except subprocess.CalledProcessError:
                    time.sleep(2)
                    continue
                remote.shot(args.output_dir/'tower.png')
                verdict = dict(events, status='tower_loaded', continued_from_results=continued,
                               skipped_movies=sorted(skipped), skip_controls=skip_controls, actor=actor)
                (args.output_dir/'arrival.json').write_text(json.dumps(verdict, indent=2)+'\n')
                print('Both City movies retired; Tower actor present after sustained live traffic.')
                return
            time.sleep(2)
        remote.shot(args.output_dir/'timeout.png')
        (args.output_dir/'arrival.json').write_text(json.dumps(arrival_events(args.trace), indent=2)+'\n')
        raise RuntimeError('automatic Tower arrival did not complete within the deadline')
    finally:
        try:
            remote.ctl('pad', 'clear', '--all')
        except subprocess.CalledProcessError as exc:
            # Preserve the original failure when the emulator has exited.
            (args.output_dir/'pad-cleanup-error.txt').write_text(str(exc)+'\n')


if __name__ == '__main__':
    main()
