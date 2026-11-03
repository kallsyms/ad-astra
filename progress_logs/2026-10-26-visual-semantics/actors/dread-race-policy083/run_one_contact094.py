#!/usr/bin/env python3
"""One prearmed earned beacon rearm, real blue7 contact, and short HUD window.

Runs inside the owned client. Only standard guarded player travel and controller
input can write native memory; this file never writes the mission database.
"""

import argparse
import fcntl
import json
import math
import os
from pathlib import Path
import signal
import sqlite3
import subprocess
import sys
import time


os.environ['XDG_RUNTIME_DIR'] = '/tmp/runtime-root'
sys.dont_write_bytecode = True
sys.path.insert(0, '/run/tools')
from rpcs3_mission_route import latest_selection, live_context
from rpcs3_inactivity_probe import inspect as input_clock_snapshot, changes as input_clock_changes
from rpcs3_assist_probe import process_identity
from rpcs3ctl import PineClient


INSTANCE = 'dread-patrol-c26771dedb6ecb4b5e69e2190eca030f'
OWNER = 'generated-destination/generated-destination:titan-light8'
BEACON = [162.83303833007812, 77.78744506835938, 11.75464153289795]
BEACON_YAW = 2.5811140537261963
BLUE_FLOOR = [150.9103546142578, 112.77318572998047, 22.051542282104492]
BLUE_CENTER = [154.910965, 108.81646, 23.836033]
BLUE_YAW = -0.7798832259595723


class ObservationUnavailable(RuntimeError):
    pass


class LocalControl:
    @staticmethod
    def ctl(*args):
        return subprocess.run([sys.executable, '/run/tools/rpcs3ctl.py', *map(str, args)],
                              text=True, capture_output=True, check=True, timeout=20)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--leg', choices=['baseline', 'normal60', 'decay0', 'target20'], required=True)
    parser.add_argument('--database', default='/run/server/working-baseline.sqlite')
    parser.add_argument('--trace', default='/run/active-traces087/decrypted_bap.jsonl')
    args = parser.parse_args()
    ctl = LocalControl()
    evidence = Path('/run/evidence') / ('contact094-' + Path(args.database).stem)
    evidence.mkdir()
    output = evidence / 'timeline.jsonl'
    trace = Path(args.trace)
    selector, selected_at = latest_selection(trace)
    connection = None
    body = None
    qualified_source = None
    started = time.time()

    def emit(kind, **values):
        row = {'unix': time.time(), 'kind': kind, **values}
        with output.open('a') as stream:
            stream.write(json.dumps(row) + '\n')
        print(json.dumps({'unix': row['unix'], 'kind': kind}), flush=True)

    def state():
        with sqlite3.connect('file:' + args.database + '?mode=ro', uri=True) as database:
            row = database.execute('SELECT revision,state_json FROM game_instances WHERE id=?', (INSTANCE,)).fetchone()
        revision, snapshot = row[0], json.loads(row[1])
        if snapshot['instance_id'] != INSTANCE or snapshot['owner'] != OWNER or snapshot['activity_hash'] != 2084307227:
            raise RuntimeError('fixed earned instance/owner/selection changed')
        if qualified_source is not None and snapshot['script_hash'] != qualified_source:
            raise RuntimeError('qualified mission source changed')
        value = snapshot['state']
        if value['beacons'] != [True, True, False] or not value['scoutComplete'] or value['completed'] or value['interrupted']:
            raise RuntimeError('earned gates or mission lifetime changed')
        return {'revision': revision, 'script_hash': snapshot['script_hash'], 'state': value}

    def qualify():
        nonlocal connection, body, qualified_source
        deadline = time.monotonic() + 2
        while True:
            status = json.loads(ctl.ctl('status').stdout)
            if status['tracked_pid'] != args.pid:
                raise RuntimeError('owned native PID changed')
            try:
                connection, current, actor = live_context(ctl, trace, selector, connection, since=selected_at)
                if current != 152:
                    raise RuntimeError('owned Current152 context ended')
                if actor['camera']['camera_mode'] != 4:
                    emit('read-only-camera-settling', camera_mode=actor['camera']['camera_mode'])
                    if time.monotonic() >= deadline:
                        raise ObservationUnavailable('first-person camera did not return within2s')
                    time.sleep(0.05)
                    continue
                actor = json.loads(ctl.ctl('memory', 'actor', '--physics-component', 'auto').stdout)
            except subprocess.CalledProcessError as error:
                emit('read-only-qualification-refusal', argv=error.cmd, returncode=error.returncode,
                     stdout=error.stdout, stderr=error.stderr)
                if time.monotonic() >= deadline:
                    raise ObservationUnavailable('read-only actor/physics observation unavailable within2s') from error
                time.sleep(0.05)
                continue
            identity = (actor['uuid'], actor['physics']['owner'])
            if body is None:
                body = identity
            elif identity != body:
                raise RuntimeError('owned body lifetime changed')
            value = state()
            if qualified_source is None:
                qualified_source = value['script_hash']
            if value['state']['scene'] != 'mausoleum' or value['state']['needsRestore']:
                raise RuntimeError('fresh ordinary scene-ready admission is absent')
            return actor, value

    def shot(label):
        try:
            before = qualify()
        except ObservationUnavailable as error:
            before = {'observation_unavailable': str(error)}
        path = evidence / (label + '.png')
        ctl.ctl('screenshot', path, '--full-screen')
        try:
            after = qualify()
        except ObservationUnavailable as error:
            after = {'observation_unavailable': str(error)}
        emit('original-frame', label=label, path=str(path), before=before, after=after)

    def transition_observation(label):
        # A low target can legitimately retire the objective and load Souls.
        # After the final ordinary contact there are no experimental writes;
        # retain the new lifecycle rather than requiring the old body's pose.
        status = json.loads(ctl.ctl('status').stdout)
        if status['tracked_pid'] != args.pid or latest_selection(trace)[0] != selector:
            raise RuntimeError('native process or selected launch changed')
        current = state()
        if args.leg != 'target20' or current['state']['raceComplete'] is not True:
            raise RuntimeError('unexpected post-contact lifecycle')
        details = {'mission': current, 'status': status}
        try:
            observed_connection, observed_current, actor = live_context(
                ctl, trace, selector, connection, since=selected_at, require_actor=False)
            details.update(connection=observed_connection, current=observed_current, camera=actor['camera'])
        except Exception as error:
            details['transition_read_refusal'] = str(error)
        path = evidence / (label + '.png')
        ctl.ctl('screenshot', path, '--full-screen')
        emit('ordinary-post-completion-observation', label=label, path=str(path), **details)

    def hop(label, position, yaw):
        settle_deadline = time.monotonic() + 8
        while True:
            try:
                before, saved = qualify()
                if math.dist(before['camera']['velocity'], [0, 0, 0]) < 0.1:
                    break
                emit('read-only-motion-settling', label=label, actor=before)
            except ObservationUnavailable as error:
                emit('read-only-observation-interval-unavailable', label=label, error=str(error))
            if time.monotonic() >= settle_deadline:
                raise ObservationUnavailable('known Ghost/travel boundary did not settle within8s')
            time.sleep(0.05)
        journal = evidence / (label + '-travel.json')
        ctl.ctl('memory', 'actor', '--physics-component', before['physics']['component'],
                '--expect', *before['position'], '--position', *position,
                '--expect-angles', *before['angles'], '--angles', yaw, 0, '--output', journal)
        after = qualify()
        emit('guarded-measured-floor-travel', label=label, journal=str(journal), before=(before, saved), after=after)

    with Path('/run/controller088.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        (evidence / 'window.once').open('x').close()
        recorder = None
        try:
            actor, initial = qualify()
            if initial['revision'] <= 68 or initial['state']['observationEpoch'] < 2 or initial['state']['phase'] != 'plant1' or initial['state']['raceArmed']:
                raise RuntimeError('fresh earned continuation did not require beacon1')
            if initial['state']['raceCharge'] != 0 or initial['state']['raceCheckpoints']:
                raise RuntimeError('ordinary restart left old transient race evidence')
            emit('qualified-fresh-earned-baseline', actor=actor, mission=initial, selector=selector, connection=connection)
            clock_client = PineClient(28012)
            input_before = input_clock_snapshot(clock_client, process_identity, input_clocks_only=True)
            emit('native-input-clocks-before', observation=input_before)
            movie = evidence / 'continuous.mkv'
            command = ['ffmpeg', '-hide_banner', '-nostdin', '-n', '-loglevel', 'error', '-f', 'x11grab',
                       '-framerate', '15', '-video_size', '1280x720', '-i', ':99.0', '-t', '65',
                       '-c:v', 'libx264', '-preset', 'veryfast', '-threads', '2', '-crf', '23', '-pix_fmt', 'yuv420p', '-an', str(movie)]
            log = (evidence / 'recorder.log').open('xb')
            recorder = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT)
            emit('recorder-start', pid=recorder.pid, argv=command)
            hop('beacon1', BEACON, BEACON_YAW)
            shot('before-beacon')
            for attempt in range(3):
                qualify()
                ctl.ctl('pad', 'press', 'square', '--duration', 3)
                time.sleep(0.3)
                now = state()
                emit('ordinary-beacon-input', attempt=attempt, mission=now)
                if now['state']['phase'] == 'race' and now['state']['raceArmed']:
                    break
            else:
                raise RuntimeError('bounded ordinary beacon rearm did not qualify')
            if now['state']['raceCharge'] != 0 or now['state']['raceCheckpoints']:
                raise RuntimeError('a checkpoint was credited before the measured blue7 route')
            hop('blue7', BLUE_FLOOR, BLUE_YAW)
            shot('before-blue7')
            actor, _ = qualify()
            route = {'start': actor['position'], 'max_seconds': 8,
                     'points': [{'id': 'blue7', 'position': BLUE_CENTER, 'radius': 0.45,
                                 'height_tolerance': 2.5, 'max_seconds': 7}]}
            path = evidence / 'ordinary-blue7-route.json'
            path.write_text(json.dumps(route) + '\n')
            with (evidence / 'ordinary-blue7-input.jsonl').open('xb') as stream:
                subprocess.run([sys.executable, '/run/continuous-pad088.py', str(path), '--pid', str(args.pid)],
                               stdout=stream, stderr=subprocess.STDOUT, check=True, timeout=12)
            # Actual090 credit arrived24.4ms after the immediate DB read.
            # Await that one ordinary route's ingress; never replay the trigger.
            first_read_unix = time.time()
            contact = state()
            emit('first-post-route-state', mission=contact)
            credit_deadline = time.monotonic() + 2
            while not contact['state']['raceCheckpoints'].get('race-normal-7'):
                if time.monotonic() >= credit_deadline:
                    raise RuntimeError('no actual blue7 credit within2s after the ordinary route')
                time.sleep(0.05)
                contact = state()
            emit('actual-blue7-contact', mission=contact, first_read_unix=first_read_unix)
            try:
                input_after = input_clock_snapshot(clock_client, process_identity, input_clocks_only=True)
                emit('native-input-clocks-after-purposeful-square-and-real-movement', observation=input_after,
                     changes=input_clock_changes(input_before, input_after))
            except Exception as error:
                emit('post-contact-input-clock-observation-refused', error=str(error))
            if args.leg == 'target20' and contact['state']['raceComplete'] is True:
                transition_observation('contact-completion')
                for index in range(4):
                    time.sleep(1)
                    transition_observation('completion-' + str(index + 1))
                emit('finished-natural-completion', elapsed=time.time() - started, mission=state())
                return
            shot('contact')
            # Ordinary NavMode can expose the charge text. Read-only observer
            # gaps do not terminate the independent fixed recording.
            navmode_open = False
            for index in range(8):
                time.sleep(1)
                try:
                    actor, current = qualify()
                except ObservationUnavailable as error:
                    emit('post-contact-observation-interval-unavailable', index=index, error=str(error))
                    continue
                if not navmode_open:
                    ctl.ctl('pad', 'press', 'select', '--duration', 0.12)
                    navmode_open = True
                    shot('navmode')
                emit('post-contact-sample', index=index, actor=actor, mission=current)
                if index in {3, 7}:
                    shot('hold-' + str(index + 1))
            if navmode_open:
                try:
                    qualify()
                except ObservationUnavailable as error:
                    emit('navmode-close-observation-unavailable', error=str(error))
                else:
                    ctl.ctl('pad', 'press', 'select', '--duration', 0.12)
            emit('finished', elapsed=time.time() - started, mission=state())
        except Exception as error:
            emit('refused-or-interrupted', error=str(error))
            raise
        finally:
            ctl.ctl('pad', 'clear', '--all')
            if recorder is not None:
                # ffmpeg owns the independent65s recording. An unavailable
                # read interval stops writes, not the original recording.
                emit('recorder-independent-fixed-window-wait')
                try:
                    recorder.wait(timeout=75)
                except subprocess.TimeoutExpired:
                    recorder.send_signal(signal.SIGINT)
                    recorder.wait(timeout=15)
                    emit('recorder-overrun-stopped')
                emit('recorder-finished', returncode=recorder.returncode)


if __name__ == '__main__':
    main()
