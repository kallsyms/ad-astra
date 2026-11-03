#!/usr/bin/env python3
"""One disclosed Crota counter/Results setup, then fixed original recording."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import time

import rpcs3ctl as ctl

CHARACTER = 0x2000000021f35ec8
ACCOUNT = 0x400000001abad13f
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
MODEL_SHA = '95855bd1973fcfba15a694077c8203d1644ef67b5f8670ef3dd32a2acecce775'


def save(path, value):
    with path.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def publish_request(root, request):
    blob = (json.dumps(request, sort_keys=True, separators=(',', ':'))+'\n').encode()
    temporary = root/'request.pending'
    with temporary.open('xb') as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    temporary.replace(root/'request.json')
    return hashlib.sha256(blob).hexdigest()


def wait_receipt(path, digest, seconds):
    end = time.monotonic()+seconds
    while time.monotonic() < end:
        if path.exists():
            for line in path.read_text().splitlines():
                try:
                    row = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if row.get('request_sha256') == digest and row.get('status') != 'planned':
                    return row
        time.sleep(.1)
    raise TimeoutError('bounded request receipt wait expired; no request retry')


def load_model_reader():
    path = Path(__file__).with_name('P05-crota-model1822.py')
    if hashlib.sha256(path.read_bytes()).hexdigest() != MODEL_SHA:
        raise ValueError('frozen native model reader differs')
    spec = importlib.util.spec_from_file_location('model1795', path)
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    return reader


def wait_native_model(client, guard, reader, qualified, output, seconds=20):
    deadline = time.monotonic()+seconds
    serial = 0
    while time.monotonic() < deadline:
        guard()
        serial += 1
        try:
            sample = reader.snapshot(client, qualified)
        except reader.PendingModel as error:
            sample = dict(ready=False, pending=str(error), observed_unix=time.time())
        guard()
        save(output/(f'model-{serial:03d}.json'), sample)
        if sample['ready']:
            return sample
        time.sleep(.1)
    raise TimeoutError('native own basic Kills8 cache barrier expired; no Results request')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--binary-sha', required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--launch', action='store_true', required=True)
    args = parser.parse_args()
    args.output.mkdir(exist_ok=False)
    probe = Path('/run/probe')
    result = dict(id='P05-crota-results-caller1823', pid=args.pid, start_ticks=args.start_ticks,
                  started_unix=time.time(), status='prepared', setup_request_attempted=False,
                  setup_request_retries=0, finish_request_attempted=False, memory_writes=0, guest_calls=0, originals=[])
    client = ctl.PineClient(28012, timeout=3)

    def guard():
        fields = Path('/proc', str(args.pid), 'stat').read_text().split()
        if int(fields[21]) != args.start_ticks:
            raise ValueError('owned native process lifetime changed')
        if client.status()['status'] != 'running' or client.query_string('uuid') != UUID:
            raise ValueError('owned running Destiny build differs')

    def command(label, words):
        guard()
        start = time.time()
        done = subprocess.run([sys.executable, '/run/tools/rpcs3ctl.py', *words],
                              capture_output=True, text=True, timeout=20)
        save(args.output/(label+'.command.json'), dict(argv=words, started=start,
             finished=time.time(), returncode=done.returncode, stdout=done.stdout, stderr=done.stderr))
        if done.returncode:
            raise RuntimeError(label+' refused')

    recorder = None
    try:
        guard()
        log = (args.output/'recorder.log').open('wb')
        argv = ['ffmpeg', '-nostdin', '-y', '-loglevel', 'warning', '-f', 'x11grab',
                '-framerate', '10', '-video_size', '1280x720', '-i', ':99', '-t', '240',
                '-an', '-c:v', 'libx264', '-preset', 'ultrafast', '-crf', '24', '-threads', '1',
                str(args.output/'original.mkv')]
        recorder = subprocess.Popen(argv, stdout=log, stderr=log)
        result['recorder'] = dict(pid=recorder.pid, argv=argv, started_unix=time.time())
        time.sleep(.15)
        if recorder.poll() is not None:
            raise RuntimeError('recorder refused before launch')
        command('one-ordinary-launch', ['pad', 'press', 'cross', '--duration', '0.15'])
        launched = time.monotonic()
        end = launched+150
        readiness_nudge = False
        observed = None
        serial = 0
        while time.monotonic() < end:
            guard()
            serial += 1
            request = dict(case_id='P05-CROTA-inspect1823-'+str(serial), action='inspect',
                           scope='activity', catalog='crotas-end', domain='scoreboard',
                           deadline_unix_milli=int(time.time()*1000)+3000)
            digest = publish_request(probe, request)
            receipt = wait_receipt(probe/'receipts.jsonl', digest, 4)
            save(args.output/(f'inspect-{serial:03d}.json'), receipt)
            if receipt['status'] != 'observed':
                if not readiness_nudge and time.monotonic()-launched >= 15:
                    command('ordinary-ready-stick', ['pad', 'stick', 'left', '--x', '0.15', '--y', '0', '--duration', '0.2'])
                    command('ordinary-ready-cross', ['pad', 'press', 'cross', '--duration', '0.15'])
                    readiness_nudge = True
                    result['ordinary_readiness_nudge'] = 'one bounded analog/digital input; no field mutation retry'
                continue
            if receipt['binary_sha256'] != args.binary_sha:
                raise ValueError('inspection came from a different server binary; no setup')
            value = receipt['result']
            if value['catalog'] != 'crotas-end' or value['selection']['ActivityHash'] != 1836893116:
                raise ValueError('actual normal Crota selection differs')
            if value['character_key'] != f'{CHARACTER:016x}' or value['tick_interval_milliseconds'] != 100:
                raise ValueError('actual own character or normal clock differs')
            if value['current']['Index'] not in (0, 16, 32):
                raise ValueError('actual Crota phase map is outside installed normal phase set')
            observed = value
            result['qualified_context'] = value
            break
        if observed is None:
            raise RuntimeError('bounded normal Crota readiness did not qualify; no counter setup')
        parameters = dict(current=observed['current']['Index'], epoch=observed['epoch'],
                          generation=observed['generation'], occurrence=observed['occurrence'],
                          account=ACCOUNT, character=CHARACTER)
        request = dict(case_id='P05-CROTA-KILLS-1796', action='setup', scope='activity',
                       domain='crota_stats_results', catalog='crotas-end', registry=0x24c67333,
                       family=15, sensor_name='scoreboard', expected_session_id=observed['session_id'],
                       baseline_id='crota-original1796', parameters=parameters,
                       deadline_unix_milli=int(time.time()*1000)+5000)
        reader = load_model_reader()
        from rpcs3_sensor_catalog import catalog
        guard()
        native_binding = reader.prepare(client, catalog(client), observed['current']['Index'])
        guard()
        save(args.output/'model-binding.json', native_binding)
        result['setup_request_attempted'] = True
        digest = publish_request(probe, request)
        setup_error = None
        try:
            receipt = wait_receipt(probe/'receipts.jsonl', digest, 8)
            result['setup_receipt'] = receipt
            if receipt['binary_sha256'] != args.binary_sha or receipt['status'] != 'written':
                raise ValueError('setup did not complete on the expected private binary')
            if receipt['result']['stages'] != ['normal_statistics_completed']:
                raise ValueError('the real statistics-only stage is incomplete')
            result['model_barrier'] = wait_native_model(client, guard, reader, native_binding, args.output)
            # Only a successful source/type/own/cache8 barrier can reach this
            # separate fresh-deadline request. No fixed sleep authorizes it.
            request['case_id'], request['action'] = 'P05-CROTA-RESULTS-1796', 'finish'
            request['deadline_unix_milli'] = int(time.time()*1000)+5000
            result['finish_request_attempted'] = True
            digest = publish_request(probe, request)
            receipt = wait_receipt(probe/'receipts.jsonl', digest, 8)
            result['finish_receipt'] = receipt
            if receipt['binary_sha256'] != args.binary_sha or receipt['status'] != 'written':
                raise ValueError('Results finish did not complete on the frozen private binary')
            if receipt['result']['stages'] != ['normal_statistics_completed', 'canonical_countdown_completed', 'results_completed']:
                raise ValueError('the real countdown/Results stages are incomplete')
        except Exception as error:
            setup_error = str(error)
        # Continue the fixed recording even if setup/receipt qualification
        # fails. No mutation retry, no running-clock getter in Results.
        boundary = time.monotonic()
        result['setup_wait_finished_unix'] = time.time()
        for index, offset in enumerate((3, 6, 9, 12)):
            remaining = offset-(time.monotonic()-boundary)
            if remaining > 0:
                time.sleep(remaining)
            guard()
            path = args.output/(f'results-{index}.png')
            start = time.time()
            ctl.screenshot(path, full_screen=True, pid=args.pid, require_window=False)
            guard()
            result['originals'].append(dict(path=str(path), start=start, end=time.time(),
                                            sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
        if setup_error is None:
            guard()
            result['results_native_before_tab'] = reader.snapshot(client, native_binding, expected_phase=7)
            guard()
            command('ordinary-summary-tab', ['pad', 'press', 'r1', '--duration', '.15'])
            time.sleep(4)
            path = args.output/'mission-summary.png'
            start = time.time()
            ctl.screenshot(path, full_screen=True, pid=args.pid, require_window=False)
            guard()
            result['originals'].append(dict(path=str(path), start=start, end=time.time(),
                sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
            result['results_native_after_tab'] = reader.snapshot(client, native_binding, expected_phase=7)
            guard()
        result.update(status='captured' if setup_error is None else 'partial_setup_captured',
                      error=setup_error, visible_result='Unreviewed original frames; caller makes no pixel claim.',
                      cleanup_scope='Original F15 baseline retained. Durable combat state/rewards never changed. Stopped-clock Results is not passed to the running-clock Ready getter; owned shutdown clears this transient HUD setup.')
    except Exception as error:
        result.update(status='refused', error_type=type(error).__name__, error=str(error))
    finally:
        try:
            command('final-pad-clear', ['pad', 'clear', '--all'])
        except Exception as error:
            result['pad_cleanup_error'] = str(error)
        if recorder is not None and recorder.poll() is None:
            recorder.send_signal(signal.SIGINT)
            try:
                recorder.wait(timeout=10)
            except subprocess.TimeoutExpired:
                recorder.terminate()
                recorder.wait(timeout=5)
        result['recorder_returncode'] = recorder.poll() if recorder else None
        result['finished_unix'] = time.time()
        save(args.output/'caller-result.json', result)
    print(json.dumps({key: result.get(key) for key in ('status', 'error', 'setup_request_attempted')}))
    return 0 if result['status'] == 'captured' else 2


if __name__ == '__main__':
    raise SystemExit(main())
