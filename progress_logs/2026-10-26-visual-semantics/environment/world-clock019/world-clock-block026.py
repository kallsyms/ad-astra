#!/usr/bin/env python3
"""One prearmed finite100/200/100/50/100 S02 contrast and guarded restoration."""
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time


class KnownReadOnlyFailure(RuntimeError):
    pass


class NativeAuthorityChanged(RuntimeError):
    pass


def execute_block(transport, observe, frame, journal):
    transport.deadline = time.monotonic() + 120
    cleanup_used = False
    predecessor = current = 100.0
    results = []

    def wait_native(target, prior, new_ticks=True):
        limit = min(transport.deadline, time.monotonic() + 4)
        first_tick = None
        while time.monotonic() < limit:
            sample = observe()
            journal(dict(event='native', sample=sample))
            value = sample['interval_milliseconds']
            if value not in (target, prior):
                raise NativeAuthorityChanged('native authority is neither acknowledged target nor its exact predecessor')
            if first_tick is None:
                first_tick = sample['ticks']
            if value == target and (not new_ticks or sample['ticks'] >= first_tick + 3):
                return sample
            time.sleep(0.1)
        raise KnownReadOnlyFailure('qualified native application/tick wait timed out')

    try:
        captured = transport.send('capture', 'capture')
        initial = observe()
        if initial['interval_milliseconds'] != 100 or captured['world_id'] != initial['world_id']:
            raise NativeAuthorityChanged('capture does not bind the original native100ms world')
        for label, target in (('control100', 100.0), ('b200', 200.0), ('a2100', 100.0),
                              ('c50', 50.0), ('a3100', 100.0)):
            if transport.deadline - time.monotonic() < 12:
                raise KnownReadOnlyFailure('original bound lacks the next leg plus cleanup margin')
            predecessor, current = current, target
            receipt = transport.send(label, label)
            if receipt.get('actual_whole_write_acknowledged') is not True:
                transport.blocked = True
                raise NativeAuthorityChanged('successful envelope lacks exact whole-write acknowledgement')
            before = wait_native(target, predecessor)
            image = frame(label)
            after = observe()
            journal(dict(event='native_after_image', label=label, sample=after))
            if after['interval_milliseconds'] != target:
                raise NativeAuthorityChanged('qualified native interval was superseded during image acquisition')
            results.append(dict(label=label, target_interval=target, receipt=receipt,
                                before=before, image=image, after=after))
        cleanup_used = True
        restored = transport.send('restore', 'restore')
        cleanup_native = wait_native(100.0, current, new_ticks=False)
        if time.monotonic() > transport.deadline:
            raise KnownReadOnlyFailure('final observation exceeded the original120-second bound')
        return dict(status='complete', legs=results, restoration=restored,
                    native_restoration=cleanup_native, interval_restored=True)
    except KnownReadOnlyFailure as error:
        recovery = {'attempted': False}
        if not cleanup_used and not transport.blocked and time.monotonic() < transport.deadline:
            try:
                guard = observe()
                journal(dict(event='known_failure_cleanup_guard', sample=guard))
                if guard['interval_milliseconds'] not in (predecessor, current):
                    raise NativeAuthorityChanged('cleanup guard saw superseding native authority')
                cleanup_used = True
                recovery['attempted'] = True
                recovery['receipt'] = transport.send('restore', 'restore')
                recovery['native'] = wait_native(100.0, guard['interval_milliseconds'], new_ticks=False)
                recovery['interval_restored'] = True
            except Exception as cleanup_error:
                recovery['error'] = repr(cleanup_error)
                if hasattr(cleanup_error, 'partial'):
                    recovery['partial'] = cleanup_error.partial
        error.recovery = recovery
        error.legs = results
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
    caller = load('caller019', BUNDLE / 'world-clock-caller019.py')
    reader = load('reader019', BUNDLE / 'world-clock-reader023.py')
    page = load('page022', BUNDLE / 'ui-page022.py')
    prepared = json.loads((ROOT / 'prepared-results-qualified023.json').read_text())
    transport = caller.Transport(ROOT, Path('/run/world-clock019/server/world-clock019-request.json'))
    transport.session, transport.used = prepared['session_id'], set(prepared['used'])
    client = PineClient(28012)
    original, binding = reader.qualified_sample(client)
    assert original['world_id'] == prepared['source_inspection']['world_id']
    (ROOT / 'native019/summary-binding023.json').write_text(json.dumps(binding, indent=2) + '\n')

    def journal(value):
        with (ROOT / 'native-samples023.jsonl').open('a') as stream:
            stream.write(json.dumps(dict(time_unix=time.time(), monotonic=time.monotonic(), **value)) + '\n')

    def observe():
        sample, _ = reader.qualified_sample(client, binding)
        return sample

    def frame(label):
        path = ROOT / 'originals' / (label + '-023.png')
        started = time.time()
        remaining = 5 if transport.deadline is None else min(5, transport.deadline - time.monotonic())
        if remaining <= 0:
            raise KnownReadOnlyFailure('image has no original-bound time remaining')
        try:
            subprocess.run(['python3', str(BUNDLE / 'control020.py'), 'screenshot', '--full-screen', str(path)],
                           env=environment(), capture_output=True, check=True, timeout=remaining)
            page_guard = page.verify(path) if label != 'restored-playing' else None
        except (subprocess.SubprocessError, OSError, ValueError) as error:
            raise KnownReadOnlyFailure('original image acquisition failed') from error
        return dict(path=str(path), started_unix=started, finished_unix=time.time(), page_guard=page_guard)

    frame('summary-before')
    observe()  # Exact serialized binding recheck before any field request.
    movie = ROOT / 'movie/interval023.mkv'
    assert not movie.exists()
    movie_log = (ROOT / 'movie/interval023.log').open('xb')
    recorder = subprocess.Popen(['ffmpeg', '-nostdin', '-hide_banner', '-loglevel', 'warning',
        '-f', 'x11grab', '-framerate', '30', '-video_size', '1280x720', '-i', ':99',
        '-t', '160', '-c:v', 'libx264', '-threads', '2', '-preset', 'veryfast', '-crf', '18', str(movie)],
        env=environment(), stdout=movie_log, stderr=subprocess.STDOUT)
    outcome = {'status': 'not_started', 'movie': str(movie), 'recorder_pid': recorder.pid}
    try:
        time.sleep(0.5)
        assert recorder.poll() is None
        clock = client.read('read32', 0x01AB6710)
        qualified_clock = json.loads((ROOT / 'native019/ordinary-world-qualification023-before.json').read_text())['native_clock_address']
        assert clock == qualified_clock
        load_before = dict(time=time.monotonic(), tick=client.read('read32', clock + 12))
        time.sleep(1)
        load_after = dict(time=time.monotonic(), tick=client.read('read32', clock + 12))
        assert client.read('read32', 0x01AB6710) == clock and load_after['tick'] > load_before['tick']
        recorder_load = dict(before=load_before, after=load_after,
                    ticks_per_wall_second=(load_after['tick']-load_before['tick'])/(load_after['time']-load_before['time']))
        (ROOT / 'native019/recorder-load-clock023.json').write_text(json.dumps(recorder_load, indent=2) + '\n')
        outcome = execute_block(transport, observe, frame, journal)
        transport.deadline = None
        outcome['lifetime_restoration'] = transport.restore_lifetime(prepared)
        frame('restored-playing')
    except Exception as error:
        outcome.update(status='refused_or_partial', error=repr(error),
                       error_type=type(error).__name__, caller_blocked=transport.blocked)
        if hasattr(error, 'partial'):
            outcome['partial'] = error.partial
        if hasattr(error, 'receipt'):
            outcome['receipt'] = error.receipt
        if hasattr(error, 'recovery'):
            outcome['known_failure_recovery'], outcome['legs'] = error.recovery, error.legs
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
        (ROOT / 'block-result023.json').write_text(json.dumps(outcome, indent=2) + '\n')
    print(json.dumps({key: value for key, value in outcome.items() if key not in
                     ('legs', 'partial', 'receipt', 'lifetime_restoration', 'restoration')}))


if __name__ == '__main__':
    main()
