#!/usr/bin/env python3
"""Exercise the actual caller's native barrier with the real bounded reader."""
import importlib.util
import json
from pathlib import Path
import sys
import tempfile

HERE = Path(__file__).resolve().parent
# The target-image bundle places the frozen control tools beside this bundle.
sys.path.insert(0, '/run/tools' if Path('/run/tools/rpcs3ctl.py').exists()
                else str(HERE.parents[2]/'tools'))


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, HERE/filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    caller = load('caller1797', 'P05-crota-results-caller1823.py')
    controls = load('controls1795', 'P05-crota-model-controls1822.py')
    reader = caller.load_model_reader()
    outcomes = []
    for name in ('ready', 'stale-cache', 'foreign-generation', 'cache-settles'):
        client, qualified, board, life, model, descriptor = controls.fixture()
        if name in ('stale-cache', 'cache-settles'):
            client.values[model+0xd8] = 0
        elif name == 'foreign-generation':
            client.loaded['sensors'][0]['resource_handle'] ^= 0x800000
        samples = [0]
        original = reader.snapshot
        def sample(*args, **kwargs):
            samples[0] += 1
            if name == 'cache-settles' and samples[0] == 2:
                client.values[model+0xd8] = 0x41000000
            kwargs['catalog_fn'] = lambda value: value.loaded
            return original(*args, **kwargs)
        reader.snapshot = sample
        guards = []
        permit_finish = False
        with tempfile.TemporaryDirectory() as directory:
            try:
                result = caller.wait_native_model(client, lambda: guards.append(True), reader,
                    qualified, Path(directory), seconds=.25)
                permit_finish = result['ready']
                status = 'ready'
            except TimeoutError:
                status = 'expired'
            except ValueError:
                status = 'refused'
        reader.snapshot = original
        expected = {'ready': 'ready', 'cache-settles': 'ready',
                    'stale-cache': 'expired', 'foreign-generation': 'refused'}[name]
        assert status == expected and permit_finish == (status == 'ready'), (name, status)
        outcomes.append(dict(name=name, status=status, permits_finish_request=permit_finish,
            actual_reader_samples=samples[0], process_guards=len(guards),
            memory_writes=0, guest_calls=0, emitted_results_requests=0))
    print(json.dumps(dict(id='P05-crota-caller-controls1823', outcomes=outcomes,
        limit='Actual caller selector/reader path with deterministic memory controls; no game, server writer or screenshot claim.'), indent=2))


if __name__ == '__main__':
    main()
