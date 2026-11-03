"""Frame a Source375 baseline from an existing measured floor, then retain a draft."""
import argparse
import json
import math
import os
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/object-source375')
RAM = Path('/dev/shm/d1-object-source375-252')
FLOORS = {
    'own': [-636.9920043945312, 782.4779052734375, -1143.1314697265625],
    'glyph': [-704.0579223632812, 782.2510375976562, -1134.2183837890625],
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--label', choices=FLOORS, required=True)
    args = parser.parse_args()
    working = RAM / 'observers/actors/object-source275'
    proof_path = RAM / 'observations/proof289.json'
    proof = json.loads(proof_path.read_text())
    binding = json.loads(Path(proof['binding_file']).read_text())
    environment = json.loads(Path(proof['environment_file']).read_text())
    environment['PYTHONPATH'] = proof['observer_pythonpath']
    guest = ['docker', 'exec']
    for key, value in sorted(environment.items()):
        guest += ['-e', key + '=' + value]
    guest += [proof['client_container']]
    records = []
    prefix = 'frame393-' + args.label + '-' + str(time.time_ns())
    count = 0

    def execute(label, arguments):
        command = guest + arguments
        result = subprocess.run(command, capture_output=True, text=True, timeout=12)
        records.append(dict(label=label, command=command, returncode=result.returncode,
                            stdout=result.stdout, stderr=result.stderr, unix=time.time()))
        if result.returncode:
            raise subprocess.CalledProcessError(result.returncode, command,
                                                output=result.stdout, stderr=result.stderr)
        return result

    def fresh():
        nonlocal count
        name = prefix + '-' + str(count) + '.json'
        count += 1
        execute('full_native_baseline', ['python3', proof['observer_directory'] + '/read_source284.py',
            'sample', '--tools', binding['tools'], '--pid', str(binding['process'][0]),
            '--start', str(binding['process'][1]), '--guardian', str(binding['guardian']),
            '--character', binding['character'], '--binding', proof['container_binding'],
            '--output', '/run/observations/' + name])
        row = json.loads((RAM / 'observations' / name).read_text())
        state = row['controllers']['1']
        if (not row.get('qualified') or not state['applied'] or state['generation'] != 1
                or state['source_words'] != [0x811C9DC5, 0xFF00FFFF]
                or row['chalice']['entity_handle'] != binding['chalice_owner']):
            raise RuntimeError('fresh full prepared generation1 SourceNULL baseline required')
        return row

    error = None
    try:
        row = fresh()
        actor = row['living']['actor']
        execute('known_measured_floor', ['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor',
            '--physics-component', 'auto', '--expect', *map(str, actor['position']),
            '--expect-angles', *map(str, actor['angles']), '--position', *map(str, FLOORS[args.label]),
            '--output', '/run/observations/' + prefix + '-hop.json'])
        execute('ordinary_digital', ['python3', '/run/tools/rpcs3ctl.py', 'pad', 'press', 'triangle', '--duration', '.12'])
        row = fresh()
        actor = row['living']['actor']
        target = row['chalice' if args.label == 'own' else 'glyph']['position']
        camera = actor['camera']['position']
        yaw = math.atan2(target[1] - camera[1], target[0] - camera[0])
        try:
            execute('optional_derived_camera', ['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor',
                '--expect-angles', *map(str, actor['angles']), '--angles', str(yaw), '0',
                '--output', '/run/observations/' + prefix + '-camera.json'])
        except subprocess.CalledProcessError as caught:
            if not any(message in caught.stderr for message in (
                    'post-write verification failed: camera did not settle at the requested orientation',
                    'camera turned since expected angles were recorded')):
                raise
        fresh()
        host_environment = dict(os.environ, PYTHONPATH=str(RAM / 'tools') + ':' + str(working))
        result = subprocess.run([sys.executable, str(working / 'capture_view291.py'),
            '--proof', str(proof_path), '--label', args.label], cwd=working, env=host_environment,
            capture_output=True, text=True, timeout=30)
        records.append(dict(label='actual_frozen_capture291', returncode=result.returncode,
                            stdout=result.stdout, stderr=result.stderr, unix=time.time()))
        if result.returncode:
            raise RuntimeError('frozen full-native/image bracket refused: ' + result.stderr)
    except BaseException as caught:
        error = type(caught).__name__ + ': ' + str(caught)
        subprocess.run([sys.executable, str(ROOT / 'boundary331.py'), 'close'], timeout=30)
    finally:
        path = ROOT / 'evidence' / (prefix + '.json')
        path.write_text(json.dumps(dict(error=error, records=records), indent=2) + '\n')
        print(json.dumps(dict(error=error, receipt=str(path))))
    if error:
        raise SystemExit(1)


if __name__ == '__main__':
    main()
