#!/usr/bin/env python3
"""Council timing observer with explicit exception reporting; staged for review."""
import argparse
import importlib.util
import json
import math
import os
from pathlib import Path
import signal
import struct
import subprocess
import sys
import time


ROOT = Path('/run/evidence/personal-respawn-natural-006')
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
os.environ.setdefault('RPCS3_RUNTIME_LOG', '/run/client/rpcs3/RPCS3.log')
sys.path.insert(0, '/run/tools')


def write_new(path, value):
    with path.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def exception_details(error):
    return dict(exception_type=type(error).__name__, message=str(error), representation=repr(error))


def raise_sample_failure(failure):
    if failure is not None:
        raise RuntimeError(f"{failure['exception_type']}: {failure['representation']}")


def recording_command():
    return ['ffmpeg', '-nostdin', '-n', '-copyts', '-f', 'x11grab', '-framerate', '60',
            '-video_size', '1280x720', '-use_wallclock_as_timestamps', '1', '-i', ':99.0',
            '-an', '-c:v', 'libx264rgb', '-preset', 'ultrafast', '-crf', '0', '-threads', '2',
            '-fps_mode', 'passthrough', '-stats_period', '0.1', '-progress',
            str(ROOT / 'client/recording-progress.txt'), str(ROOT / 'client/normal-original.mkv')]


def recorder_preflight():
    """Execute the identical final argv, then archive its outputs without overwrite."""
    command = recording_command()
    movie = ROOT / 'client/normal-original.mkv'
    progress = ROOT / 'client/recording-progress.txt'
    assert not movie.exists() and not progress.exists()
    with (ROOT / 'setup/recorder-preflight.log').open('x') as log:
        before = time.time()
        process = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT)
        time.sleep(2.5)
        if process.poll() is None:
            process.send_signal(signal.SIGINT)
        returncode = process.wait(timeout=10)
        after = time.time()
    result = subprocess.run(['ffprobe', '-v', 'error', '-show_frames', '-show_entries',
              'frame=best_effort_timestamp_time', '-of', 'json', str(movie)],
              check=True, capture_output=True, text=True)
    frames = json.loads(result.stdout)['frames']
    pts = [float(frame['best_effort_timestamp_time']) for frame in frames]
    assert len(pts) >= 60 and before <= pts[0] <= pts[-1] <= after + .05
    counts = [int(line.split('=')[1]) for line in progress.read_text().splitlines()
              if line.startswith('frame=')]
    assert counts and max(counts) >= 60
    for source, name in [(movie, 'recorder-preflight-original.mkv'),
                         (progress, 'recorder-preflight-progress.txt')]:
        destination = ROOT / 'setup' / name
        assert not destination.exists()
        source.rename(destination)
    write_new(ROOT / 'setup/recorder-preflight-frames.json', frames)
    write_new(ROOT / 'setup/recorder-preflight.json',
              dict(passed=True, command=command, before_unix=before, after_unix=after,
                   returncode=returncode, frames=len(pts), first_pts_unix=pts[0],
                   last_pts_unix=pts[-1], absolute_pts=True, lossless_rgb=True,
                   exact_final_argv=True, progress_max_frame=max(counts),
                   preflight_outputs_archived=True))
    print(json.dumps(dict(passed=True, exact_final_argv=True, frames=len(pts))))


def validate_sample(raw, clock, header, baseline):
    """Keep transitional counter/target pairs, but reject ownership or mode drift."""
    assert raw['clock_pointer'] == clock and raw['current32'] == 32
    assert [raw[f'header{i}'] for i in range(3)] == header[:3]
    assert raw['owner'] == raw['owner_after'] == header[7]
    assert raw['handle'] == raw['handle_after'] == header[5]
    assert raw['immediate'] == 0 and raw['revision'] in (1, 2, 3)
    assert raw['pending_delay'] == 0 and raw['threshold_latch'] in (0, 1)
    current, target = [struct.unpack('>f', raw[k].to_bytes(4, 'big'))[0]
                       for k in ('current', 'target')]
    assert 0 <= current <= 1 and target in (0, 1)
    for channel in (0, 1):
        expected = baseline[channel]
        held = [struct.unpack('>f', raw[f'held{channel}_{i}'].to_bytes(4, 'big'))[0]
                if i < 2 else raw[f'held{channel}_{i}'] for i in range(4)]
        assert held == [expected['current'], expected['target'],
                        expected['revision_raw'], expected['immediate_revision_raw']]
    return current, target


def offline():
    import copy
    header = [0x810b107d, 0x4b4, 0x808025e3, 0, 0, 0x77faca6d, 0, 0x17fb82d3]
    baseline = [dict(current=1, target=1, revision_raw=1, immediate_revision_raw=0),
                dict(current=0, target=0, revision_raw=0, immediate_revision_raw=0)]
    raw = dict(clock_pointer=0x60005d00, current32=32, header0=header[0], header1=header[1],
               header2=header[2], owner=header[7], owner_after=header[7], handle=header[5],
               handle_after=header[5], immediate=0, revision=1, pending_delay=0,
               threshold_latch=1, current=0x3f800000, target=0x3f800000)
    for channel in (0, 1):
        values = [0x3f800000, 0x3f800000, 1, 0] if channel == 0 else [0, 0, 0, 0]
        raw.update({f'held{channel}_{i}': value for i, value in enumerate(values)})
    validate_sample(raw, 0x60005d00, header, baseline)
    # Revision is stored before target: retain that non-atomic observation.
    transitional = copy.deepcopy(raw)
    transitional.update(revision=2, target=0x3f800000)
    validate_sample(transitional, 0x60005d00, header, baseline)
    checks = []
    for key, value in [('owner_after', 1), ('handle', 2), ('header1', 3), ('current32', 24),
                       ('immediate', 1), ('revision', 4), ('pending_delay', 1),
                       ('held0_2', 2), ('current', 0x7fc00000)]:
        changed = copy.deepcopy(raw)
        changed[key] = value
        try:
            validate_sample(changed, 0x60005d00, header, baseline)
        except AssertionError:
            checks.append(key)
        else:
            raise AssertionError('negative passed: ' + key)
    print(json.dumps(dict(passed=True, drift_rejections=checks,
                          transitional_counter_target_retained=True)))


def run(mode):
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot, resolve_component
    from rpcs3_transition_state import verify_peer
    from rpcs3_sensor_catalog import catalog
    from rpcs3_interaction_target import read_target
    from rpcs3_vitality_assist import discover_owned_component

    spec = importlib.util.spec_from_file_location('shield_reader', ROOT / 'setup/read_council_shield.py')
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    client = PineClient(28012)
    pid, start_ticks = process_identity()
    player, guardian = player_snapshot(client)
    registry = catalog(client)['activity_registry']

    def full():
        return reader.capture(client, pid, start_ticks, guardian, registry,
            identity=process_identity, verify_peer=verify_peer, catalog=catalog,
            read_target=read_target, discover=discover_owned_component,
            resolve=resolve_component, player_snapshot=player_snapshot)

    if mode == 'qualify':
        native = full()
        assert native['bound_entity_present'] and native['device_state_stable']
        assert native['resource']['auth_generation'] == 1 and native['resource']['enabled'] == 1
        assert all(x['pending_delay_raw'] == 0 for x in native['observations'])
        channels = native['observations'][0]['channels']
        assert [(x['current'], x['target'], x['revision_raw'], x['immediate_revision_raw'])
                for x in channels] == [(1, 1, 1, 0), (0, 0, 0, 0), (1, 1, 1, 0)]
        expected = [-697.2752685546875, 769.1026611328125, -1134.4736328125]
        assert math.dist(player['position'], expected) < .08, 'not the qualified pane standing'
        angles = [1.6035797595977783, -0.0002797290217131376]
        assert all(abs(math.remainder(a-b, 2*math.pi)) < .001
                   for a, b in zip(player['angles'], angles)), 'pane view not reached'
        context = dict(pid=pid, start_ticks=start_ticks, guardian=guardian,
                       time=time.time(), player=player, native=native)
        write_new(ROOT / 'setup/context.json', context)
        print(json.dumps(dict(qualified=True, group=native['observations'][0]['group_handle_raw'],
                             wrapper_ready=native['observations'][0]['motion_wrapper_ready'])))
        return

    context = json.loads((ROOT / 'setup/context.json').read_text())
    assert (pid, start_ticks, guardian) == (context['pid'], context['start_ticks'], context['guardian'])
    assert time.time() - context['time'] < 45 and player == context['player']
    native = full()
    prior = context['native']
    assert native['target'] == prior['target'] and native['device_handle'] == prior['device_handle']
    assert native['sensor'] == prior['sensor'] and native['observations'] == prior['observations']
    device = native['device_address']
    header = native['observations'][0]['header_words']
    owner, handle = header[7], header[5]
    clock = client.read('read32', 0x01ab6710)
    outer = client.read('read32', 0x01abc8ac)
    assert 0x10000 <= clock < 0x70000000-16 and clock % 4 == 0
    assert 0x10000 <= outer < 0x70000000-0x94 and outer % 4 == 0
    assert client.read('read32', outer+0x90) == 32
    timing = client.read_many([('read32', 0x2bb3e4), ('read32', 0x2bb3f0), ('read8', 0x1899a1c)])
    assert timing == [0x3c6041ad, 0x60697777, 1], 'timing prototype is not permitted'
    baseline = native['observations'][0]['channels']

    # Coalesced PINE reads retain individual raw words, including tick-straddling
    # batches. These are observations; neither the guest nor its clocks are paused.
    locations = [('clock_pointer', 'read32', 0x01ab6710),
                 ('tick_before', 'read32', clock+12),
                 ('seconds_per_tick', 'read32', clock+8),
                 ('header0', 'read32', device), ('header1', 'read32', device+4),
                 ('header2', 'read32', device+8), ('handle', 'read32', device+0x14),
                 ('owner', 'read32', device+0x1c), ('current32', 'read32', outer+0x90),
                 ('current', 'read32', device+0x190), ('velocity', 'read32', device+0x194),
                 ('target', 'read32', device+0x198), ('revision', 'read32', device+0x3f0),
                 ('immediate', 'read32', device+0x3f4), ('threshold_latch', 'read8', device+0x23c),
                 ('pending_delay', 'read32', device+0x29c),
                 ('flip_timebase', 'read64', 0x189b348), ('completed_label', 'read32', 0x189b33c),
                 ('skipped_buffers', 'read32', 0x189b32c)]
    for channel, offsets in enumerate(reader.CHANNEL_OFFSETS[:2]):
        locations.extend((f'held{channel}_{i}', 'read32', device+offset)
                         for i, offset in enumerate(offsets))
    locations.extend([('owner_after', 'read32', device+0x1c),
                      ('handle_after', 'read32', device+0x14), ('tick_after', 'read32', clock+12)])
    video = ROOT / 'client/normal-original.mkv'
    command = recording_command()
    tested = json.loads((ROOT / 'setup/recorder-preflight.json').read_text())
    assert tested['passed'] and tested['exact_final_argv'] and tested['command'] == command
    assert not video.exists()
    samples, failure = [], None
    qualified = False
    last_guard = 0
    with (ROOT / 'client/normal-ffmpeg.log').open('x') as log:
        movie = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT)
        started = time.monotonic()
        try:
            while time.monotonic() - started < 15:
                begin, wall = time.monotonic(), time.time()
                assert movie.poll() is None, 'recorder exited'
                values = client.read_many([(kind, address) for _, kind, address in locations])
                raw = dict(zip([name for name, _, _ in locations], values))
                end = time.monotonic()
                current, target = validate_sample(raw, clock, header, baseline)
                row = dict(begin_monotonic=begin, end_monotonic=end, begin_unix=wall,
                           end_unix=time.time(), raw=raw, current=current, target=target,
                           tick_straddled=raw['tick_before'] != raw['tick_after'])
                samples.append(row)
                if begin-last_guard > .25:
                    assert process_identity() == (pid, start_ticks)
                    fresh, fresh_guardian = player_snapshot(client, guardian)
                    assert fresh_guardian == guardian and fresh == player
                    assert client.query_string('uuid') == UUID
                    last_guard = begin
                if not qualified and begin-started >= 2:
                    gaps = [b['begin_monotonic']-a['begin_monotonic'] for a, b in zip(samples, samples[1:])]
                    assert max(gaps) <= .01, 'baseline sample gap exceeds10ms'
                    assert samples[-1]['raw']['tick_after'] > samples[0]['raw']['tick_before']
                    flips = sum(a['raw']['flip_timebase'] != b['raw']['flip_timebase']
                                for a, b in zip(samples, samples[1:]))
                    assert flips >= 10, 'insufficient independently observed flip requests'
                    progress = (ROOT / 'client/recording-progress.txt').read_text()
                    counts = [int(line.split('=')[1]) for line in progress.splitlines()
                              if line.startswith('frame=')]
                    assert counts and max(counts) >= 60, 'recorder has not produced frames'
                    write_new(ROOT / 'native/baseline-qualified.json',
                              dict(qualified=True, time=time.time(), max_gap=max(gaps),
                                   flip_changes=flips, samples=len(samples), recorder_frames=max(counts)))
                    qualified = True
                deadline = begin + .005
                time.sleep(max(0, deadline-time.monotonic()))
        except Exception as error:
            failure = exception_details(error)
            write_new(ROOT / 'native/sampler-failure.json', dict(time=time.time(), error=failure))
        finally:
            if movie.poll() is None:
                movie.send_signal(signal.SIGINT)
            returncode = movie.wait(timeout=10)
            write_new(ROOT / 'native/samples.json', dict(samples=samples, error=failure,
                      recorder_command=command, recorder_returncode=returncode,
                      clock_pointer=clock, source_context='setup/context.json',
                      guest_writes=0, non_atomic_samples_preserved=True))
            write_new(ROOT / 'native/sampler-finished.json', dict(time=time.time(), error=failure))
    raise_sample_failure(failure)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('qualify', 'run', 'offline', 'record-preflight'))
    args = parser.parse_args()
    if args.mode == 'offline':
        offline()
    elif args.mode == 'record-preflight':
        recorder_preflight()
    else:
        run(args.mode)


if __name__ == '__main__':
    main()
