#!/usr/bin/env python3
"""Run the actual pre-Ghost qualifier against retained player artifact shapes."""
import contextlib
import copy
import importlib.util
import io
import json
from pathlib import Path
import sys
import tempfile

import preflight_moon_capture_reader as fixture


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def run_case(root, name, artifact):
    fixture.install_stubs()
    here = Path(__file__).resolve().parent
    reader = load(here / 'read_moon_capture.py', 'setup_capture_reader')
    memory, entry, handle, owner, component, *_ = fixture.fixture(reader, True, 2, 0)
    memory.put(0x01ABC8AC, 0x65000000)
    memory.put(0x65000090, 8)
    memory.query_string = lambda key: reader.UUID
    reader.PineClient = lambda port: memory
    reader.process_identity = lambda: (52, 470916036)
    reader.verify_peer = lambda port, pid: None
    player = copy.deepcopy(artifact['player'])
    guardian = [artifact['guardian']]
    calls = [0]
    after_discovery_calls = [0]
    discovered = [False]

    class Clock:
        elapsed = 0
        def time(self): return 1800000000 + self.elapsed
        def monotonic(self): return self.elapsed
        def sleep(self, seconds):
            self.elapsed += seconds
            if name == 'pending_settles' and self.elapsed >= 3.2:
                memory.put(entry['sensor_address'] + 0x42, 0, 1)
    clock = Clock()

    def snapshot(client, expected=None):
        calls[0] += 1
        if discovered[0]:
            after_discovery_calls[0] += 1
            if name == 'persistent_motion' or name == 'brief_motion' and after_discovery_calls[0] == 3:
                player['position'][0] += 0.0001
        return copy.deepcopy(player), guardian[0]

    def discover(*args):
        clock.sleep(3)
        player['position'][0] += 0.002
        if name == 'owner_change': guardian[0] += 1
        if name == 'contact_loss': memory.put(component + 0x24, 0)
        if name == 'scene_change': memory.put(0x65000090, 9)
        if name in ('pending_settles', 'permanent_pending'):
            memory.put(entry['sensor_address'] + 0x42, 1, 1)
        discovered[0] = True
        return 52, component

    reader.player_snapshot = snapshot
    sys.modules['read_moon_capture'] = reader
    sys.modules['rpcs3_sensor_catalog'].catalog = lambda client: dict(sensors=[entry])
    sys.modules['rpcs3_vitality_assist'].discover_owned_component = discover
    qualifier = load(here / 'qualify_moon_capture.py', 'actual_setup_qualifier')
    qualifier.time = clock
    output = root / name
    old = sys.argv
    error = None
    try:
        sys.argv = ['qualify_moon_capture.py', '--output-dir', str(output)]
        with contextlib.redirect_stdout(io.StringIO()): qualifier.main()
    except RuntimeError as failure:
        error = str(failure)
    finally:
        sys.argv = old
    history = [json.loads(line) for line in (output / 'setup-observations.jsonl').read_text().splitlines()]
    assert any(x['stage'] == 'discovery-complete' and x['duration'] == 3 for x in history)
    if name in ('motion_during_discovery', 'brief_motion', 'pending_settles'):
        assert error is None, error
        observed = json.loads((output / 'held-native.json').read_text())
        assert observed['discovery_seconds'] == 3
        assert observed['player_before_discovery']['position'] != observed['player_after_discovery']['position']
        assert observed['player_before']['position'] == observed['player_after']['position']
        disposition = 'accepted post-discovery eligible stable read; discovery motion retained'
    else:
        assert error and not (output / 'qualification.json').exists(), name
        disposition = error
    if name == 'owner_change':
        assert any(x['stage'] == 'after-discovery' and x['guardian'] != artifact['guardian'] for x in history)
    if name == 'contact_loss':
        assert any(x['stage'] == 'readiness-rejected' and x['native']['native']['effective_contact_mask'] == 0 for x in history)
    return dict(case=name, disposition=disposition, retained=len(history), elapsed=clock.elapsed)


def main():
    import argparse
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--navigation-artifact', type=Path, required=True)
    args = parser.parse_args()
    data = json.loads(args.navigation_artifact.read_text())
    artifact = data['settled']  # Original012 key; prospective key is arrival_observation.
    with tempfile.TemporaryDirectory(prefix='d1-setup-offline-') as directory:
        cases = [run_case(Path(directory), name, artifact) for name in (
            'motion_during_discovery', 'brief_motion', 'pending_settles',
            'persistent_motion', 'owner_change', 'contact_loss', 'scene_change', 'permanent_pending')]
    print(json.dumps(dict(cases=cases, artifact=str(args.navigation_artifact),
        limits='Actual012 player shape, synthetic discovery/interleavings. No native or visual result.'), indent=2))


if __name__ == '__main__': main()
