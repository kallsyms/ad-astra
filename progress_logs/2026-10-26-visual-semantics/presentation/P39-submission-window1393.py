"""One prearmed natural activation; retain20s media even if the reader refuses.

No Source publication or native function call. Existing guarded travel and the
outer launcher's disclosed player assist remain separate fixture preparation.
"""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import re
import subprocess
import sys
import time


CHARACTER = 0x2000000021F35EC8
PRIVATE = Path('/run/private')
BLOCK_SHA = '076996128546f2579117506377d3db65a9724c0a604f98fa70cb7382642d5941'
READER_SHA = '1f8987e36c9cdbe4e96de8db48f64e0c0f4f8ab7efa97fcdec16c5007873497f'


def load(path, expected, name):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError('frozen prepared dependency differs: ' + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def finish_media_window(capture, deadline):
    """The sampler's result never shortens an already-started media window."""
    if deadline is not None:
        while True:
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                break
            time.sleep(min(0.25, remaining))
    recorder = capture.recorder
    capture.stop_recording()
    return None if recorder is None else recorder.returncode



READONLY_ACTOR_ERROR = "error: expected one live player physics body, found component targets: {}"


def wait_readonly_actor(read_actor, requalify, retryable, seconds=2):
    """Only read-only discovery may settle; this function never retries a write."""
    deadline = time.monotonic() + seconds
    while True:
        requalify()
        if time.monotonic() >= deadline:
            raise TimeoutError('read-only physics settle admission deadline exceeded')
        try:
            return read_actor()
        except RuntimeError:
            remaining = deadline - time.monotonic()
            if not retryable() or remaining <= 0:
                raise
            time.sleep(min(0.1, remaining))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--guardian', type=lambda value: int(value, 0), required=True)
    parser.add_argument('--label', required=True)
    args = parser.parse_args()
    if not re.fullmatch(r'[A-Za-z0-9_-]+', args.label):
        parser.error('simple unique evidence label required')
    block = load(PRIVATE / 'P39-source-block800.py', BLOCK_SHA, 'capture800')
    submitted = load(PRIVATE / 'P39-submitted-audio-reader1380.py', READER_SHA, 'submitted1380')

    class Capture(block.Block):
        def __init__(self, output):
            # Reuse only the exact proven record/stop methods. The old800
            # constructor's source-reader/publisher dependencies are unused.
            self.out = output
            self.recorder = None
            self.result = {'steps': []}

    out = Path('/run/evidence/client001') / args.label
    out.mkdir(exist_ok=False)
    result = dict(id='P39-submission-window1393', started_unix=time.time(),
                  status='started', Source_writes=0, steps=[])
    capture = Capture(out)
    sampler = None
    sampler_log = None
    deadline = None

    def run(argv, timeout=30):
        started = time.time()
        call = subprocess.run(argv, capture_output=True, text=True, timeout=timeout)
        result['steps'].append(dict(argv=argv, started_unix=started,
            finished_unix=time.time(), returncode=call.returncode,
            stdout=call.stdout, stderr=call.stderr))
        if call.returncode:
            raise RuntimeError('prepared ordinary stage refused: ' + str(argv))
        return call

    ctl = [sys.executable, '/run/tools/rpcs3ctl.py']
    try:
        ready = submitted.load(PRIVATE / 'P39-source-readiness923.py', submitted.READY_SHA, 'ready923')
        base = ready.load(PRIVATE / 'P12-direct-wrapper-read192.py', ready.BASE_SHA, 'base192')
        binding = ready.load(PRIVATE / 'read_binding001.py', ready.BINDING_SHA, 'binding060')
        utility = ready.load(PRIVATE / 'P36-f5-readiness399.py', ready.UTILITY_SHA, 'utility399')
        source_path = PRIVATE / 'P39-one-shot-phase-source922.json'
        if hashlib.sha256(source_path.read_bytes()).hexdigest() != ready.SOURCE_SHA:
            raise ValueError('frozen Source readiness proof differs')
        source = json.loads(source_path.read_text())
        native_args = argparse.Namespace(pid=args.pid, start_ticks=args.start_ticks,
            guardian=args.guardian, character=CHARACTER, require_emitter=False)
        client = block.ctl.PineClient(28012, timeout=3)
        before = {}
        ready.observe(client, native_args, base, binding, utility, source, before)
        result['ready_before'] = before
        if (before['authority_words'][0] != 0xFFFFFFFF
                or before['child_pair'] != [0xFFFFFFFF, 0xFFFFFFFF]
                or before['f5_retained_state'] != 0 or before['start_attempt_latched'] != 0):
            raise ValueError('first-wave controller is not a fresh pretrigger lifetime')
        health = json.loads(run([sys.executable, '/run/tools/rpcs3_vitality_assist.py'], 10).stdout)
        result['health_before'] = health
        if health['owner'] != args.guardian or health['limits'] != [6500, 6500, 8500, 8500]:
            raise ValueError('same-owned disclosed100x limits are not present')

        def actor():
            base.process_guard(args.pid, args.start_ticks)
            value = json.loads(run(ctl + ['memory', 'actor', '--physics-component', 'auto'], 10).stdout)
            if value['physics']['owner'] != args.guardian or value['camera']['camera_mode'] != 4:
                raise ValueError('owned playable physics differs')
            outer = base.pointer(client.read('read32', 0x01ABC8AC), 0x94)
            if client.read('read32', outer + 0x90) != 64:
                raise ValueError('ordinary private-room context changed')
            return value

        def requalify_quiet_return():
            base.process_guard(args.pid, args.start_ticks)
            binding.snapshot(client, CHARACTER, args.guardian)
            outer = base.pointer(client.read('read32', 0x01ABC8AC), 0x94)
            if client.read('read32', outer + 0x90) != 64:
                raise ValueError('loaded private-room context changed while settling')
            pose = json.loads(run(ctl + ['memory', 'pose'], 10).stdout)
            if pose['camera_mode'] != 4:
                raise ValueError('playable camera changed while settling')

        def retryable_actor_read():
            last = result['steps'][-1]
            return (last['argv'] == ctl + ['memory', 'actor', '--physics-component', 'auto']
                    and last['returncode'] != 0
                    and last['stderr'].strip() == READONLY_ACTOR_ERROR)

        def move(position, angles, name, settle_before=False):
            if settle_before:
                current = wait_readonly_actor(actor, requalify_quiet_return, retryable_actor_read)
            else:
                current = actor()
            run(ctl + ['memory', 'actor', '--physics-component', 'auto',
                '--expect', *map(str, current['position']), '--position', *map(str, position),
                '--expect-angles', *map(str, current['angles']), '--angles', *map(str, angles),
                '--output', str(out / name)])
            actor()

        actor()
        capture.record('natural-submission')
        deadline = time.monotonic() + 20
        result['recording_started_unix'] = time.time()
        armed_path = out / 'armed1380.json'
        sample_path = out / 'submitted1380.json'
        assert not armed_path.exists() and not sample_path.exists()
        argv = [sys.executable, str(PRIVATE / 'P39-submitted-audio-reader1380.py'),
            '--ready-reader', str(PRIVATE / 'P39-source-readiness923.py'),
            '--base-reader', str(PRIVATE / 'P12-direct-wrapper-read192.py'),
            '--binding-reader', str(PRIVATE / 'read_binding001.py'),
            '--utility-reader', str(PRIVATE / 'P36-f5-readiness399.py'),
            '--source', str(source_path), '--gates', str(PRIVATE / 'P39-one-shot-submission-gates1155.json'),
            '--list-source', str(PRIVATE / 'P39-audio-active-list-source1314.json'),
            '--pid', str(args.pid), '--start-ticks', str(args.start_ticks),
            '--guardian', str(args.guardian), '--character', hex(CHARACTER),
            '--seconds', '20', '--armed-output', str(armed_path), '--output', str(sample_path)]
        sampler_log = (out / 'sampler1380.log').open('wb')
        sampler = subprocess.Popen(argv, stdout=sampler_log, stderr=sampler_log)
        result['sampler'] = dict(pid=sampler.pid, argv=argv, started_unix=time.time())
        until = time.monotonic() + 3
        while not armed_path.exists():
            if sampler.poll() is not None or time.monotonic() >= until:
                raise ValueError('typed audio baseline did not arm; no ordinary trigger')
            time.sleep(0.02)
        armed = json.loads(armed_path.read_text())
        if (not armed.get('qualified_baseline') or armed['pid'] != args.pid
                or armed['start_ticks'] != args.start_ticks or armed['guardian'] != args.guardian
                or armed['character'] != CHARACTER or not 0 <= time.time() - armed['time_unix'] <= 2):
            raise ValueError('stale or foreign typed audio baseline; no ordinary trigger')
        result['armed'] = armed
        result['ordinary_activation_started_unix'] = time.time()
        move([-604.8899536132812, -572.0977783203125, 51.29785919189453],
             [4.71238898038469, 0], 'known-first-wave-hop.json')
        run(ctl + ['pad', 'stick', 'left', '--x', '0', '--y', '-1', '--duration', '.35'])
        run(ctl + ['pad', 'clear', '--all'])
        result['ordinary_approach_finished_unix'] = time.time()
        deadline = time.monotonic() + 20
        result['minimum_media_seconds_after_approach'] = 20
        move([-557.012939453125, -593.7787475585938, 39.39433670043945],
             [3.6472666263580322, 0], 'known-quiet-return.json', settle_before=True)
        result['quiet_returned_unix'] = time.time()
        result['status'] = 'ordinary_activation_complete_media_sampler_pending'
    except Exception as error:
        result.update(status='refused_or_incomplete', error=f'{type(error).__name__}: {error}')
    finally:
        result['recorder_returncode'] = finish_media_window(capture, deadline)
        result['complete_media_finished_unix'] = time.time()
        if sampler is not None:
            try:
                sampler.wait(timeout=12)
            except subprocess.TimeoutExpired:
                sampler.terminate()
                try:
                    sampler.wait(timeout=2)
                except subprocess.TimeoutExpired:
                    sampler.kill()
                    sampler.wait()
                result['sampler_timeout'] = True
            result['sampler']['returncode'] = sampler.returncode
            path = out / 'submitted1380.json'
            if path.exists():
                result['sampler_result'] = json.loads(path.read_text())
        if sampler_log is not None:
            sampler_log.close()
        result['recording'] = capture.result
        result['finished_unix'] = time.time()
        result['limit'] = 'Complete bounded natural baseline only. Source field untouched; submitted ID/vector is not audible playback, field effect, absence or completion.'
        block.save(out / 'submission-window1382.json', result)
    print(json.dumps({key: result.get(key) for key in ('status', 'error', 'Source_writes')}))
    return 0 if result.get('sampler_result', {}).get('qualified') and 'error' not in result else 2


if __name__ == '__main__':
    raise SystemExit(main())
