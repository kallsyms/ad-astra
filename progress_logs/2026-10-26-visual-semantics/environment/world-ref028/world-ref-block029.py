#!/usr/bin/env python3
"""Finite valid primary/alternate/primary WorldID comparison and restoration."""
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time


class KnownReadOnlyFailure(RuntimeError):
    pass


def execute_block(transport, observe, frame, journal, pair):
    transport.deadline = time.monotonic() + 120
    primary, alternate = pair['primary_id'], pair['alternate_id']
    reference_issued = False
    cleanup_used = False
    current = predecessor = primary
    results = []

    def wait_native(target, period, prior, primary_period, advancing=True):
        limit = min(transport.deadline, time.monotonic() + 4)
        tick = None
        while time.monotonic() < limit:
            sample = observe(primary_period)
            journal(dict(event='native', sample=sample))
            if sample['world_id'] not in (target, prior):
                raise RuntimeError('native selector is neither acknowledged target nor its exact predecessor')
            if tick is None:
                tick = sample['ticks']
            if sample['world_id'] == target and sample['interval_milliseconds'] == period and (not advancing or sample['ticks'] >= tick + 3):
                return sample
            time.sleep(0.1)
        raise KnownReadOnlyFailure('qualified native selector/clock application wait timed out')

    def cleanup():
        nonlocal cleanup_used
        if cleanup_used:
            raise RuntimeError('cleanup already consumed')
        cleanup_used = True
        result = {}
        if reference_issued:
            result['reference'] = transport.send('ref-restore', 'ref-restore')
            result['reference_native'] = wait_native(primary, 200, current, 200, advancing=False)
        result['interval'] = transport.send('restore', 'restore')
        result['native'] = wait_native(primary, 100, primary, (100, 200), advancing=False)
        result['reference_restored'] = result['interval_restored'] = True
        return result

    try:
        captured = transport.send('capture', 'capture')
        initial = observe(100)
        if captured['world_id'] != primary or captured['alternate_world_id'] != alternate or initial['world_id'] != primary:
            raise RuntimeError('source capture and original native pair differ')
        for setup in ('control100', 'b200'):
            receipt = transport.send(setup, setup)
            if receipt.get('actual_whole_write_acknowledged') is not True:
                transport.blocked = True
                raise RuntimeError('setup envelope lacks exact whole-write acknowledgement')
        wait_native(primary, 200, primary, (100, 200))
        for label, target, period in (('ref-a', primary, 200), ('ref-b', alternate, 100), ('ref-a2', primary, 200)):
            if transport.deadline - time.monotonic() < 12:
                raise KnownReadOnlyFailure('original bound lacks the next selector leg and cleanup margin')
            predecessor, current = current, target
            receipt = transport.send(label, label)
            if receipt.get('actual_whole_write_acknowledged') is not True:
                transport.blocked = True
                raise RuntimeError('selector envelope lacks exact whole-write acknowledgement')
            reference_issued = True
            before = wait_native(target, period, predecessor, 200)
            original = frame(label)
            after = observe(200)
            journal(dict(event='native_after_image', label=label, sample=after))
            if after['world_id'] != target or after['interval_milliseconds'] != period:
                raise RuntimeError('selector authority changed during image acquisition')
            results.append(dict(label=label, receipt=receipt, before=before, image=original, after=after))
        restored = cleanup()
        if time.monotonic() > transport.deadline:
            raise KnownReadOnlyFailure('final observation exceeded original120-second bound')
        return dict(status='complete', legs=results, restoration=restored,
                    reference_restored=True, interval_restored=True)
    except KnownReadOnlyFailure as error:
        recovery = {'attempted': False}
        if not cleanup_used and not transport.blocked and time.monotonic() < transport.deadline:
            try:
                guard = observe(200 if reference_issued else (100, 200))
                journal(dict(event='known_failure_cleanup_guard', sample=guard))
                if guard['world_id'] not in (predecessor, current):
                    raise RuntimeError('cleanup saw superseding selector authority')
                recovery['attempted'] = True
                recovery.update(cleanup())
            except Exception as cleanup_error:
                recovery['error'] = repr(cleanup_error)
                if hasattr(cleanup_error, 'partial'):
                    recovery['partial'] = cleanup_error.partial
        error.recovery, error.legs = recovery, results
        raise


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    from runtime020 import ROOT, BUNDLE, TOOLS, apply, environment
    apply()
    sys.path.insert(0, str(TOOLS))
    from rpcs3ctl import PineClient
    caller = load('caller028', BUNDLE / 'world-ref-caller028.py')
    reader = load('reader028', BUNDLE / 'world-ref-reader028.py')
    page = load('page022', BUNDLE / 'ui-page022.py')
    prepared = json.loads((ROOT / 'prepared-results-qualified028.json').read_text())
    pair = prepared['pair']
    client = PineClient(28012)
    reader.observe(client, pair, 100)
    transport = caller.Transport(ROOT, Path('/run/world-clock019/server/world-clock019-request.json'))
    transport.session, transport.used = prepared['session_id'], set(prepared['used'])

    def journal(value):
        with (ROOT / 'native-samples028.jsonl').open('a') as stream:
            stream.write(json.dumps(dict(time_unix=time.time(), monotonic=time.monotonic(), **value)) + '\n')

    def observe(primary_period):
        return reader.observe(client, pair, primary_period)

    def frame(label):
        path = ROOT / 'originals' / (label + '-028.png')
        remaining = 5 if transport.deadline is None else min(5, transport.deadline - time.monotonic())
        if remaining <= 0:
            raise KnownReadOnlyFailure('image has no original-bound time remaining')
        started = time.time()
        try:
            subprocess.run(['python3', str(BUNDLE / 'control020.py'), 'screenshot', '--full-screen', str(path)],
                           env=environment(), capture_output=True, check=True, timeout=remaining)
            guard = page.verify(path) if label != 'restored-playing' else None
        except (subprocess.SubprocessError, OSError, ValueError) as error:
            raise KnownReadOnlyFailure('original image or Summary page acquisition failed') from error
        return dict(path=str(path), started_unix=started, finished_unix=time.time(), page_guard=guard)

    frame('summary-before')
    observe(100)
    movie = ROOT / 'movie/world-ref028.mkv'
    assert not movie.exists()
    movie_log = (ROOT / 'movie/world-ref028.log').open('xb')
    recorder = subprocess.Popen(['ffmpeg', '-nostdin', '-hide_banner', '-loglevel', 'warning', '-f', 'x11grab',
        '-framerate', '30', '-video_size', '1280x720', '-i', ':99', '-t', '160', '-c:v', 'libx264',
        '-threads', '2', '-preset', 'veryfast', '-crf', '18', str(movie)],
        env=environment(), stdout=movie_log, stderr=subprocess.STDOUT)
    outcome = dict(status='not_started', movie=str(movie), recorder_pid=recorder.pid)
    try:
        time.sleep(0.5)
        assert recorder.poll() is None
        qualified_clock = json.loads((ROOT / 'native019/ordinary-world-qualification023-before.json').read_text())['native_clock_address']
        assert client.read('read32', 0x01AB6710) == qualified_clock
        before = dict(time=time.monotonic(), tick=client.read('read32', qualified_clock + 12))
        time.sleep(1)
        after = dict(time=time.monotonic(), tick=client.read('read32', qualified_clock + 12))
        assert client.read('read32', 0x01AB6710) == qualified_clock and after['tick'] > before['tick']
        clock_load = dict(before=before, after=after,
                          ticks_per_wall_second=(after['tick']-before['tick'])/(after['time']-before['time']))
        (ROOT / 'native019/recorder-load-clock028.json').write_text(json.dumps(clock_load, indent=2) + '\n')
        outcome = execute_block(transport, observe, frame, journal, pair)
        transport.deadline = None
        outcome['lifetime_restoration'] = transport.restore_lifetime(prepared)
        frame('restored-playing')
    except Exception as error:
        outcome.update(status='refused_or_partial', error=repr(error), error_type=type(error).__name__,
                       caller_blocked=transport.blocked)
        for attribute, key in (('partial','partial'),('receipt','receipt'),('recovery','known_failure_recovery'),('legs','legs')):
            if hasattr(error, attribute):
                outcome[key] = getattr(error, attribute)
    finally:
        recorder.terminate()
        try:
            recorder.wait(timeout=5)
        except subprocess.TimeoutExpired:
            recorder.kill()
            recorder.wait(timeout=2)
        movie_log.close()
        outcome.update(finished_unix=time.time(), recorder_returncode=recorder.returncode,
                       recorder_closed=True, used_private_cases=sorted(transport.used))
        (ROOT / 'block-result028.json').write_text(json.dumps(outcome, indent=2) + '\n')
    print(json.dumps({'status':outcome['status'],'result':str(ROOT/'block-result028.json')}))


if __name__ == '__main__':
    main()
