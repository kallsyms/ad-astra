"""Frame one current owned Knight; an optional camera endpoint is not identity proof."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--ram', type=Path, required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--view', type=Path, required=True)
    parser.add_argument('--run-id', required=True)
    args = parser.parse_args()
    if not args.run_id.replace('-', '').isalnum() or len(args.run_id) > 24:
        raise RuntimeError('simple unique framing ID required')
    sys.path.insert(0, str(args.ram / 'tools'))
    sys.path.insert(0, str(args.ram / 'observers/actors/squad-candidate-set007'))
    import call_candidate248 as caller
    proof = json.loads((args.root / 'evidence/proof011.json').read_text())
    binding = json.loads(Path(proof['binding_file']).read_text())
    draft = json.loads(args.view.read_text())
    if draft['process'] != binding['process'] or draft['guardian'] != binding['guardian']:
        raise RuntimeError('framing view and current binding differ')
    environment = json.loads(Path(proof['environment_file']).read_text())
    environment['PYTHONPATH'] = proof['observer_pythonpath']
    guest = ['docker', 'exec']
    for key, value in sorted(environment.items()):
        guest += ['-e', key + '=' + value]
    guest += [proof['client_container']]
    observed = args.ram / 'observations'
    commands, samples = [], []
    result = dict(status='started', optional_framing_limit=None)

    def execute(label, arguments, check=True):
        command = guest + arguments
        process = subprocess.run(command, capture_output=True, timeout=7)
        stderr = process.stderr.decode(errors='replace')
        commands.append(dict(label=label, command=command, returncode=process.returncode,
                             stdout=process.stdout.decode(errors='replace'), stderr=stderr,
                             finished_unix=time.time()))
        if check and process.returncode:
            raise subprocess.CalledProcessError(process.returncode, command,
                                                output=process.stdout, stderr=process.stderr)
        return process

    def fresh():
        name = f'{args.run_id}-native-{len(samples)}.json'
        execute('fresh_native', ['python3', proof['observer_directory'] + '/read_candidate246.py',
            '--pid', str(args.pid), '--character', binding['character'], '--binding', proof['container_binding'],
            '--output', '/run/observations/' + name])
        sample = json.loads((observed / name).read_text())
        if not sample.get('qualified') or not caller.applied(sample, binding['captured_authority']):
            raise RuntimeError('fresh exact captured authority required for framing')
        member = caller.selected_member(sample, '810964df')
        if member is None:
            raise RuntimeError('framing lost the selected Knight template')
        caller.owned_member(sample, draft['member'])
        samples.append(sample)
        return sample, member

    try:
        before, member = fresh()
        actor = before['living']['actor']
        camera = actor['camera']['position']
        point = member['position']
        yaw = math.atan2(point[1] - camera[1], point[0] - camera[0])
        try:
            execute('derived_camera', ['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor',
                '--expect-angles', *map(str, actor['angles']), '--angles', str(yaw), '0',
                '--output', '/run/observations/' + args.run_id + '-camera.json'])
        except subprocess.CalledProcessError as error:
            # These are the exact optional endpoint outcomes already used by
            # frozen248 face_member. A fresh full read still follows; no guard
            # or model visibility is inferred from the camera command result.
            detail = error.stderr.decode(errors='replace')
            if not any(message in detail for message in (
                    'post-write verification failed: camera did not settle at the requested orientation',
                    'camera turned since expected angles were recorded')):
                raise
            result['optional_framing_limit'] = detail
        before_image, _ = fresh()
        name = args.run_id + '-original.png'
        execute('original', ['python3', '/run/tools/rpcs3ctl.py', 'screenshot',
                             '/run/observations/' + name, '--full-screen'])
        after_image, member = fresh()
        draft.update(member=member, image=str(observed / name),
                     image_sha256=hashlib.sha256((observed / name).read_bytes()).hexdigest(),
                     observed_unix=time.time(), visible_member_reviewed=False,
                     before=before_image, after=after_image,
                     optional_framing_limit=result['optional_framing_limit'])
        path = args.root / 'evidence' / (args.run_id + '-view-draft.json')
        path.write_text(json.dumps(draft, indent=2) + '\n')
        result.update(status='fresh_native_original_ready_for_actual_model_review', view=str(path))
    except BaseException as error:
        result.update(status='framing_refused_owned_close', error=type(error).__name__ + ': ' + str(error))
        subprocess.run(['python3', str(args.root / 'boundary331.py'), 'close'], timeout=30)
        raise
    finally:
        result.update(commands=commands, native_brackets=len(samples), finished_unix=time.time())
        (observed / (args.run_id + '-framing.json')).write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
