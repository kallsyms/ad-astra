#!/usr/bin/env python3
"""Prepare the accepted Results fixture and qualify the original100ms world."""
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time
from runtime020 import ROOT, BUNDLE, TOOLS, apply, environment
apply()
sys.path.insert(0, str(TOOLS))


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    caller = load('caller019', BUNDLE / 'world-ref-caller028.py')
    reader = load('reader019', BUNDLE / 'world-clock-reader023.py')
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity
    qualification = json.loads((ROOT / 'native019/ordinary-world-qualification023-before.json').read_text())
    assert qualification['passed'] and list(process_identity()) == qualification['process']
    transport = caller.Transport(ROOT, Path('/run/world-clock019/server/world-clock019-request.json'))
    saved = transport.prepare_results()
    time.sleep(9)
    control = ['python3', str(BUNDLE / 'control020.py')]
    page = load('page022', BUNDLE / 'ui-page022.py')
    image = ROOT / 'originals/summary-baseline028.png'
    for attempt in range(3):
        subprocess.run(control + ['screenshot', '--full-screen', str(image)],
                       env=environment(), capture_output=True, check=True, timeout=5)
        try:
            page_guard = page.verify(image)
            break
        except ValueError:
            if attempt == 2:
                raise
            subprocess.run(control + ['pad', 'press', 'r1', '--duration', '0.12'],
                           env=environment(), capture_output=True, check=True, timeout=5)
            time.sleep(2)
    sample, binding = reader.qualified_sample(PineClient(28012))
    scope = transport.send('inspect', 'inspect')
    assert scope['world_id'] == sample['world_id'] and scope['current']['Index'] == sample['current'] == 56
    assert scope['source_world'] == {'Unknown00': True, 'TickIntervalMilliseconds': 100}
    assert sample['interval_milliseconds'] == 100 and sample['actor_owner'] == qualification['owner']
    (ROOT / 'native019/world-binding023.json').write_text(json.dumps(binding, indent=2) + '\n')
    (ROOT / 'native019/original100-summary023.json').write_text(json.dumps(sample, indent=2) + '\n')
    pair_reader = load('pair028', BUNDLE / 'world-ref-reader028.py')
    pair = pair_reader.qualify_pair(PineClient(28012), scope['alternate_world_id'])
    assert pair['primary_id'] == sample['world_id']
    saved.update(pair=pair, used=sorted(transport.used), native_binding='native019/world-binding023.json',
                 original_interval=sample, source_inspection=scope, summary_image=str(image),
                 prepared_unix=time.time(), no_interval_writes=True, page_guard=page_guard)
    (ROOT / 'prepared-results-qualified028.json').write_text(json.dumps(saved, indent=2) + '\n')
    print(json.dumps({'prepared': True, 'world_id': sample['world_id'],
                      'native_interval': sample['interval_milliseconds'], 'summary_image': str(image),
                      'no_interval_writes': True}))


if __name__ == '__main__':
    main()
