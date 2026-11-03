#!/usr/bin/env python3
"""Exercise the exact proposed readiness code/loop without a live client."""
import ast
from datetime import datetime, timezone
import io
import json
import os
from pathlib import Path
import re
import sys
import tempfile
import types
from contextlib import redirect_stdout

import preflight_moon_capture_reader as fixture


def main():
    path = Path(__file__).with_name('launch_capture012_proposed.py.txt')
    tree = ast.parse(path.read_text())
    assignment, = [node for node in ast.walk(tree) if isinstance(node, ast.Assign)
                   and any(isinstance(target, ast.Name) and target.id == 'ready_code' for target in node.targets)]
    identity = (52, 470325551)
    code = ast.literal_eval(assignment.value.left) % (identity, identity[0], identity, identity[0])
    outcomes = []
    for name, current, index, mode in [('loading', None, None, None), ('wrong_scene', 7, 0, 4),
                                     ('cinematic', 8, 0, 3), ('ready', 8, 0, 4),
                                     ('wrong_pid', 8, 0, 4), ('wrong_uuid', 8, 0, 4),
                                     ('owner_refusal', 8, 0, 4)]:
        fixture.install_stubs()
        module = types.ModuleType('read_moon_capture')
        module.UUID = 'exact-qualified-uuid'
        module.process_identity = lambda: identity if name != 'wrong_pid' else (53, identity[1])
        module.verify_peer = lambda port, pid: None
        calls = []

        def player_snapshot(client):
            calls.append('player_snapshot')
            if name == 'owner_refusal':
                raise RuntimeError('player lifetime changed')
            return dict(address=0x60100000), 0x77FB800A

        module.player_snapshot = player_snapshot
        memory = fixture.Memory()
        if current is not None:
            memory.put(0x01ABC8AC, 0x65000000)
            memory.put(0x65000090, current)
            memory.put(0x01B27FE8, 0x64000000)
            memory.put(0x01B28210, 0x63000000)
            memory.put(0x64000348, index)
            memory.put(0x640003D8, mode)
        memory.query_string = lambda key: module.UUID if name != 'wrong_uuid' else 'other-uuid'
        module.PineClient = lambda port: memory
        sys.modules['read_moon_capture'] = module
        try:
            with redirect_stdout(io.StringIO()) as output:
                exec(code, {})
        except (AssertionError, RuntimeError) as error:
            assert name in ('wrong_pid', 'wrong_uuid', 'owner_refusal'), name
            outcomes.append(dict(case=name, disposition='hard refusal', error=str(error)))
        else:
            result = json.loads(output.getvalue())
            assert result['ready'] == (name == 'ready')
            assert bool(calls) == (name == 'ready')
            outcomes.append(dict(case=name, disposition='ready' if result['ready'] else 'loading metadata retained', native=result))

    history_loop, = [node for node in ast.walk(tree) if isinstance(node, ast.With)
                    and "native-readiness.jsonl" in ast.unparse(node)]
    loop = compile(ast.Module(body=[history_loop], type_ignores=[]), str(path), 'exec')
    for name in ('delayed_32s', 'native_guard_refusal', 'session_closed', 'deployment_expired', 'operational_stall'):
        class Clock:
            elapsed = 0
            def time(self): return 1800000000 + self.elapsed
            def monotonic(self): return self.elapsed
            def sleep(self, seconds): self.elapsed += seconds
        clock = Clock()

        def run(command, **kwargs):
            if command[:2] == ['docker', 'exec']:
                refused = name == 'native_guard_refusal'
                value = dict(ready=name == 'delayed_32s' and clock.elapsed >= 32,
                             current=8, player_index=0, camera_mode=3 if clock.elapsed < 32 else 4)
                return types.SimpleNamespace(returncode=1 if refused else 0,
                    stdout='' if refused else json.dumps(value), stderr='exact native owner refusal' if refused else '')
            assert command[:2] == ['docker', 'logs']
            source = ''
            if name == 'session_closed':
                source = 'msg="v2 bap session closed" session_id=activity-owned'
            if name == 'deployment_expired':
                stamp = datetime.fromtimestamp(1800000000, timezone.utc).isoformat()
                source = 'time=' + stamp + ' msg="public event deploy" instance=moon-patrol-test site=moon_world/1/25211add/pf_event_countdown_dropship[0] occurrence=1'
            return types.SimpleNamespace(returncode=0, stdout=source, stderr='')

        with tempfile.TemporaryDirectory(prefix='d1-ready-loop-') as directory:
            output = Path(directory)
            pattern = re.compile(r'time=(\S+).*msg="public event deploy" instance=moon-patrol-test site=moon_world/1/25211add/pf_event_countdown_dropship\[0\] occurrence=(\d+)')
            globals_ = dict(OUT=output, subprocess=types.SimpleNamespace(run=run),
                            DOCKER=['docker', 'exec'], ready_code=code, time=clock,
                            json=json, os=os, SERVER='owned-server', since='start',
                            sessions=['primary', 'activity-owned'], ready_pattern=pattern, datetime=datetime, operational_deadline=300)
            try:
                exec(loop, globals_)
            except RuntimeError as error:
                assert name != 'delayed_32s', error
                disposition = str(error)
            else:
                assert name == 'delayed_32s'
                disposition = 'native readiness passed after more than 15 s; no field window started'
            history = [json.loads(line) for line in (output / 'native-readiness.jsonl').read_text().splitlines()]
            assert history
            if name == 'delayed_32s':
                assert clock.elapsed == 32 and len(history) == 129
            if name == 'operational_stall':
                assert clock.elapsed == 300 and len(history) == 1201
                assert 'not a field cutoff' in disposition
            if name == 'native_guard_refusal':
                assert history[0]['returncode'] == 1 and history[0]['stderr']
            outcomes.append(dict(case=name, disposition=disposition, retained_samples=len(history), elapsed=clock.elapsed))
    print(json.dumps(dict(cases=outcomes, limits='Exact proposed readiness code and AST loop, synthetic metadata/process results. No live source or semantic result.'), indent=2))


if __name__ == '__main__':
    main()
