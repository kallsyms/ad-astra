"""Offline cleanup guards; no emulator, process signal or native writes."""
import importlib.util
import json
from pathlib import Path
import sys
import tempfile
import types
from unittest import mock

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('cleanup_assist011', HERE / 'cleanup_assist011.py')
cleanup = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cleanup)
checks = []

with tempfile.TemporaryDirectory() as temporary:
    root = Path(temporary)
    base = root / 'evidence/native011'; base.mkdir(parents=True)
    record = dict(pid=9123, start_ticks=456, cmdline=['python3', '/run/tools/rpcs3_vitality_assist.py'],
                  native_pid=41, native_start_ticks=123)
    receipt = dict(pid=41, owner=0x1234, uuid='fixed', limits=[1, 1, 2, 2], requested=[100, 100, 200, 200])
    (base / 'vitality-applied.json').write_text(json.dumps(receipt))
    state = dict(pid=41, owner=0x1234, uuid='fixed', limits=receipt['requested'])
    probe = types.SimpleNamespace(process_identity=lambda: (41, 123))
    vitality = types.SimpleNamespace(inspect=lambda _: state)
    ctl = types.SimpleNamespace(PineClient=lambda _: object())
    def path(value):
        return root / str(value).lstrip('/') if str(value).startswith('/proc') else Path(value)
    proc = path('/proc') / '9123'; proc.mkdir(parents=True)
    def stat(start, status='S'):
        (proc / 'stat').write_text('9123 (python3) ' + ' '.join([status] + ['0'] * 18 + [str(start)]))
    for name, native, helper_start, cmdline, limits, expected in [
        ('owned boost restored', (41, 123), 456, record['cmdline'], receipt['requested'], 'restore'),
        ('already baseline has no write', (41, 123), 456, record['cmdline'], receipt['limits'], 'baseline'),
        ('wrong native lifetime', (41, 124), 456, record['cmdline'], receipt['requested'], 'refuse'),
        ('wrong helper lifetime', (41, 123), 457, record['cmdline'], receipt['requested'], 'refuse'),
        ('wrong helper command', (41, 123), 456, ['unrelated'], receipt['requested'], 'refuse'),
        ('unexpected limit refuses restore', (41, 123), 456, record['cmdline'], [99] * 4, 'refuse'),
    ]:
        (base / 'assist-process.json').write_text(json.dumps(record)); stat(helper_start)
        (proc / 'cmdline').write_bytes(b'\0'.join(x.encode() for x in cmdline) + b'\0')
        state['limits'] = limits; probe.process_identity = lambda: native
        out = base / 'assist-closure.json'
        if out.exists(): out.unlink()
        commands=[]; signals=[]
        def signal_owned(pid, sig):
            assert pid == record['pid']; signals.append(pid); stat(helper_start, 'Z')
        with mock.patch.object(cleanup, 'ROOT', root), mock.patch.object(cleanup, 'OUT', out), \
             mock.patch.object(cleanup, 'Path', side_effect=path), \
             mock.patch.dict(sys.modules, {'rpcs3_assist_probe': probe, 'rpcs3_vitality_assist': vitality, 'rpcs3ctl': ctl}), \
             mock.patch.object(cleanup.os, 'kill', side_effect=signal_owned), \
             mock.patch.object(cleanup.subprocess, 'run', side_effect=lambda command, **kwargs: commands.append(command)):
            try: cleanup.main()
            except AssertionError:
                assert expected == 'refuse'
            else: assert expected != 'refuse'
        assert len(commands) == int(expected == 'restore')
        if native != (41, 123) or helper_start != 456 or cmdline != record['cmdline']:
            assert not signals and not commands
        checks.append(dict(name=name, status='pass', real_signals=0, native_writes=0))
print(json.dumps(dict(status='pass', offline_only=True, checks=checks), indent=2))
