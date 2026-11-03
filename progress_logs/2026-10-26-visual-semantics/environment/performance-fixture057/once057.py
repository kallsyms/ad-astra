"""One fixed Skolas command using the reviewed reader and private typed queue.

Run on EPYC after ordinary admission and a pinned standing/response qualification.
No navigation, native writes, guest calls, alternate cases or compensating writes.
The request deadline controls admission only. A non-written result closes the trial.
"""

import argparse
import hashlib
import json
import math
import os
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-performance057')
NAS = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/performance-fixture057')
SOURCE = '8d68e6e2562cba267e2c867a72700d73880e1f9321923fd58056bffbb7b5d388'
BINARY = 'f969b1376f77f2544b4d6b40e3f44595b2b0686b62f886e8dfcbd8d55b89f8fe'
READER = 'e208a83507b946954cee9871e520c0ca5d81ffb5adf5363882325de6a5819f84'
PREFIX = 'ENV-PERFORMANCE057-'
ACTOR, F40 = '8a595800:2:21', '8a595800:40:91'
EMPTY = 0x811c9dc5
SUPPORT = [830.2057385898472, -38.472635189438265, 384.22929627395297]
CONTAINERS = {'client': 'd1-env-performance057-client', 'server': 'd1-env-performance057-server'}


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def save(path, value):
    with path.open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')


def pinned(path, digest):
    data = Path(path).read_bytes()
    require(hashlib.sha256(data).hexdigest() == digest, 'missing or wrong input hash')
    return data


def rows(path):
    return [json.loads(line) for line in Path(path).read_text().splitlines() if line.strip()]


def context(record):
    return {key: record[key] for key in ('session_id', 'catalog', 'activity', 'selection',
                                        'generation', 'occurrence', 'epoch', 'current', 'character_key')}


def idle(inspect, native, physics):
    require(inspect['status'] == 'observed' and inspect['source_digest'] == SOURCE and
            inspect['binary_sha256'] == BINARY and inspect['request']['action'] == 'inspect',
            'unqualified original inspect receipt')
    state = inspect['result']
    require(state['catalog'] == 'queens-ransom' and state['character_key'] == '2000000021f35ec8' and
            state['current']['Index'] == state['current']['Ordinal'] == 192,
            'server owner or Current changed')
    actor, performance = state['states'][ACTOR], state['states'][F40]
    command = performance['Command']
    require(actor['Enabled'] and actor['Generation'] > 0 and performance['Arguments'] == [] and
            command['Task'] == command['State'] == EMPTY and 0 < command['Generation'] < 0x7fffffff,
            'complete server actor/F40 baseline is not idle')
    require(native['status'] == 'observed', 'native baseline refused')
    n = native['result']
    raw = [int(word, 16) for word in n['raw_command_words']]
    require(n['current'] == 192 and n['native_actor_generation'] == actor['Generation'] and
            raw[:4] == [EMPTY, EMPTY, command['Generation'], 0] and
            n['child_status']['task_ordinal'] == 18 and n['child_status']['task_hash'] == 'd5b8056c' and
            n['child_status']['definition_row_header'] == [0x816e2479, 0x6a0, 0x80802315] and
            not n['child_status']['selected_active'] and 18 not in n['child_status']['active_entries'] and
            not n['child_status']['status_hashes'] and not n['child_status']['would_match_concrete_child'],
            'native/server idle generations or exact target18 task/status differ')
    require(physics['uuid'] == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a' and
            physics['physics']['owner'] == n['guardian'] and
            physics['address'] == n['player']['address'] and
            physics['camera']['camera_mode'] == 4 and
            len(physics['position']) == 3 and all(math.isfinite(value) for value in physics['position']),
            'owned playable physical identity differs')
    return actor, performance


def visible_recipient(proof, native):
    require(proof['status'] == 'visually-identified-owned-skolas' and
            proof['visible_name'] == 'Skolas, Kell of Kells' and
            proof['target_definition'] == '80fe78dc' and proof['current'] == 192,
            'original visible Skolas recipient qualification required')
    state = native['result']
    require(all(proof[key] == state[key] for key in ('pid', 'start_ticks', 'guardian')) and
            proof['target_owner'] == state['owner'] and
            proof['actor_handle'] == state['actor_handle'] and
            proof['native_actor_generation'] == state['native_actor_generation'],
            'visible recipient lifetime/actor pairing differs')
    require(proof['placement'] in ('ordinary cold spawn; right-stick look only',
                                   'ordinary bounded traversal and right-stick look; no pose write') and
            proof['image']['digest'] and proof['image']['path'],
            'original camera-only recipient image required')


def qualification(q):
    require(q['status'] == 'owned-responsive192' and not q.get('offline_fixture', False),
            'actual normal-admission owned192 physical/response qualification required')
    require({'native', 'physics', 'inspect', 'support', 'responsive', 'runtime_env', 'recording_preflight',
             'recipient_visible', 'recipient_image'} <= q['files'].keys(),
            'complete actual qualification originals required')
    for item in q['tool_pins']:
        pinned(**item)
    require(any(item['path'] == str(ROOT / 'evidence/tools/read_performance057.py') and item['digest'] == READER
                for item in q['tool_pins']), 'reviewed native reader pin required')
    for item in q['files'].values():
        pinned(**item)
    native = rows(q['files']['native']['path'])
    require(len(native) == 1, 'one retained idle native original required')
    q['_native'] = native[0]
    q['_inspect'] = json.loads(Path(q['files']['inspect']['path']).read_text())
    q['_physics'] = json.loads(Path(q['files']['physics']['path']).read_text())
    _, performance = idle(q['_inspect'], q['_native'], q['_physics'])
    recipient = json.loads(Path(q['files']['recipient_visible']['path']).read_text())
    visible_recipient(recipient, q['_native'])
    require(recipient['image'] == q['files']['recipient_image'], 'visible original image pin differs')
    require(q['idle_generation'] == performance['Command']['Generation'] and
            q['session_id'] == q['_inspect']['result']['session_id'] and
            all(q[key] == q['_native']['result'][key] for key in ('pid', 'start_ticks', 'guardian')),
            'qualification/native/server pairing differs')
    recording = json.loads(Path(q['files']['recording_preflight']['path']).read_text())
    require(recording['status'] == 'pass' and recording['bounded_seconds'] <= 20 and recording['actual_nfs'],
            'identical bounded NAS recording preflight required')
    return q


def same_native(before, after):
    # Actor position/status may animate; identity, idle command and allocation
    # must stay exact. The reviewed reader brackets full F2/F40/child identities.
    keys = ('pid', 'start_ticks', 'guardian', 'current', 'owner', 'actor_handle',
            'actor_address', 'native_actor_generation', 'F40', 'raw_command_words',
            'child_component', 'child_handle')
    require(all(before['result'][key] == after['result'][key] for key in keys),
            'native idle identity/command drift')
    # Other authored tasks may enter or leave activity while task18 stays idle.
    # Keep active_entries in the original records as background diagnostics.
    target_keys = ('task_ordinal', 'task_hash', 'definition_row_header',
                   'selected_active', 'status_hashes', 'would_match_concrete_child')
    require(all(before['result']['child_status'][key] == after['result']['child_status'][key]
                for key in target_keys), 'native target18 task/status drift')


def same_physics(before, after):
    require(before['address'] == after['address'] and before['uuid'] == after['uuid'] and
            all(before['physics'][key] == after['physics'][key] for key in ('owner', 'component', 'body')) and
            before['camera']['camera_mode'] == after['camera']['camera_mode'] == 4,
            'owned playable rigid body changed')
    # No pose intervention occurs in this trial. Enemy-induced movement is
    # diagnostic context, not an ownership or target Task/State prerequisite.
    distance = math.dist(before['position'], after['position'])
    require(math.isfinite(distance), 'invalid physical position observation')
    return dict(before=before['position'], after=after['position'], displacement_meters=distance,
                role='observational only; motion limits visible causality')


def final_receipt(record, request, digest):
    # The Go struct has no omitempty tags. Omitted RawMessages echo as null;
    # sending null would instead populate RawMessage and fail the scope guard.
    echo = {'field': '', 'value': None, 'setup_state': None, 'parameters': None, **request}
    require(record.get('request_sha256') == digest and record.get('source_digest') == SOURCE and
            record.get('binary_sha256') == BINARY and record.get('request') == echo,
            'receipt request/source/binary pairing differs')
    wanted = 'written' if request['action'] == 'publish' else 'observed'
    require(record.get('status') == wanted, 'refused/pending/uncertain receipt; no resend')
    if wanted == 'written':
        result = record['result']
        require(result['committed']['Command'] == request['value'] and
                result['committed']['Arguments'] == [] and result.get('committed_record_bits', 0) > 0,
                'whole committed command receipt differs')
    return record


class Once:
    def __init__(self, qualification, output):
        self.q, self.output = qualification, output
        self.publish_attempted = False
        self.processes = []
        self.environment = json.loads(pinned(**qualification['files']['runtime_env']))
        require(self.environment.get('RPCS3_RUNTIME_LOG') == '/run/client/rpcs3/RPCS3.log',
                'owned runtime environment differs')

    def own(self, role):
        value = json.loads(subprocess.check_output(['docker', 'inspect', CONTAINERS[role]], text=True))[0]
        expected = self.q[role]
        require(value['Id'] == expected['id'] and value['Image'] == expected['image'] and
                value['State']['StartedAt'] == expected['started_at'] and value['State']['Running'] and
                value['Config']['Labels'].get('d1.trial') == 'environment-performance057' and
                any(m['Destination'] == '/run' and m['Source'] == str(ROOT) for m in value['Mounts']),
                'owned container lifetime/mount/label changed')
        return value['Id']

    def command(self, role, *arguments):
        command = ['docker', 'exec']
        for key, value in sorted(self.environment.items()):
            command += ['-e', f'{key}={value}']
        return command + [self.own(role), *arguments]

    def run(self, role, *arguments, timeout=10):
        result = subprocess.run(self.command(role, *arguments), capture_output=True, text=True, timeout=timeout)
        require(result.returncode == 0, 'owned child failed: ' + result.stderr[-800:])
        return result.stdout

    def request(self, action):
        case = PREFIX + {'inspect': 'fresh-inspect', 'capture': 'capture', 'publish': 'command'}[action]
        journal = ROOT / 'probe/receipts057.jsonl'
        existing = rows(journal) if journal.exists() else []
        require(not any(row.get('case_id') == case for row in existing), 'duplicate case refused')
        request = dict(case_id=case, action=action, scope='activity', domain='performance',
                       expected_session_id=self.q['session_id'], catalog='queens-ransom',
                       registry=0x8a595800, family=40, sensor_name='boss_capture_performance',
                       baseline_id=PREFIX + 'idle', deadline_unix_milli=int(time.time() * 1000) + 5000)
        if action == 'publish':
            require(not self.publish_attempted, 'second publication refused')
            request.update(field='/Command', value=dict(Task=0xd5b8056c, State=0x9a5f60c9,
                           Generation=self.q['idle_generation'] + 1))
            self.publish_attempted = True  # Set before the atomic handoff, including uncertain failures.
        blob = (json.dumps(request, sort_keys=True) + '\n').encode()
        digest = hashlib.sha256(blob).hexdigest()
        with (self.output / (action + '-request.json')).open('xb') as stream:
            stream.write(blob)
        temporary = ROOT / ('probe/request057.' + action + '.new')
        with temporary.open('xb') as stream:
            stream.write(blob)
            stream.flush()
            os.fsync(stream.fileno())
        temporary.replace(ROOT / 'probe/request057.json')
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline:
            matches = [row for row in rows(journal) if row.get('case_id') == case and row.get('status') != 'planned'] if journal.exists() else []
            require(len(matches) <= 1, 'duplicate terminal receipts refused')
            if matches:
                save(self.output / (action + '-receipt.json'), matches[0])
                return final_receipt(matches[0], request, digest)
            time.sleep(.05)
        raise RuntimeError('no complete terminal receipt; no resend or new case')

    def native_command(self, path, baseline=False):
        relative = '/run/' + str(path.relative_to(ROOT))
        args = ['python3', '/run/evidence/tools/read_performance057.py', '--pid', str(self.q['pid']),
                '--start-ticks', str(self.q['start_ticks']), '--guardian', str(self.q['guardian']),
                '--fixed-actor-reader', '/run/evidence/tools/fixed_actor_snapshot.py', '--output', relative]
        return args + (['--baseline'] if baseline else ['--seconds', '20'])

    def complete_evidence(self, observer, recorder):
        observation_returncode = None
        try:
            observation_returncode = observer.wait(timeout=23)
        except subprocess.TimeoutExpired:
            pass
        finally:
            # Refusal or timeout must not shorten the independent clip.
            recording_returncode = recorder.wait(timeout=23)
        save(self.output / 'evidence-processes.json', dict(
            observation_returncode=observation_returncode,
            observation_timed_out=observation_returncode is None,
            recording_returncode=recording_returncode,
            observer_refusal_does_not_end_recording=True))
        require(observation_returncode == 0 and recording_returncode == 0,
                'bounded native/original recording failed')

    def physics(self, name):
        value = json.loads(self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor',
                                    '--physics-component', 'auto', '--ipc-port', '28012'))
        save(self.output / name, value)
        return value

    def close(self):
        errors = []
        stopped = {}
        if self.q.get('vitality_assist013'):
            try:
                self.run('client', 'python3', '/run/evidence/tools/cleanup_assist013.py', timeout=25)
            except Exception as error:
                errors.append('assist cleanup: ' + str(error))
        try:
            # Standard stop only after the exact tracked native process is rechecked.
            code = ('import sys;sys.path.insert(0,"/run/tools");'
                    'from rpcs3_assist_probe import process_identity;'
                    f'assert process_identity()==({self.q["pid"]},{self.q["start_ticks"]})')
            self.run('client', 'python3', '-c', code)
            self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'stop', timeout=15)
        except Exception as error:
            errors.append(str(error))
        for role in ('server', 'client'):
            try:
                subprocess.run(['docker', 'stop', '--time', '5', self.own(role)], check=True, capture_output=True, timeout=10)
                value = json.loads(subprocess.check_output(['docker', 'inspect', self.q[role]['id']], text=True))[0]
                stopped[role] = dict(id=value['Id'], running=value['State']['Running'], pid=value['State']['Pid'])
                require(not stopped[role]['running'] and stopped[role]['pid'] == 0, 'owned container did not close')
            except Exception as error:
                errors.append(str(error))
        for process in self.processes:
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                errors.append('owned evidence child still pending after container teardown')
        save(self.output / 'closure.json', dict(status='closed' if not errors else 'closure-errors', errors=errors, containers=stopped))

    def execute(self):
        before = self.q['_inspect']
        self.own('server'); self.own('client')
        require(hashlib.sha256((ROOT / 'bin/d1-v2-server-performance057-009').read_bytes()).hexdigest() == BINARY,
                'staged binary differs')
        journal = ROOT / 'probe/receipts057.jsonl'
        require(not any(row.get('request', {}).get('action') == 'publish' for row in rows(journal)) if journal.exists() else True,
                'prior command attempt refused')
        # This durable once lock also refuses continuation after a lost host response.
        with (ROOT / 'probe/once057.lock').open('x') as stream:
            stream.write(str(self.output) + '\n')
        fresh = self.request('inspect')
        require(context(fresh['result']) == context(before['result']) and
                all(fresh['result']['states'][key] == before['result']['states'][key] for key in (ACTOR, F40)),
                'complete server actor/F40 or admission drift')
        captured = self.request('capture')
        require(context(captured['result']) == context(before['result']) and
                captured['result']['baseline'] == before['result']['states'][F40], 'capture differs')
        self.run('client', *self.native_command(self.output / 'fresh-native.jsonl', True), timeout=20)
        native = rows(self.output / 'fresh-native.jsonl')
        require(len(native) == 1, 'one exact idle native record required')
        physics = self.physics('fresh-physics.json')
        idle(fresh, native[0], physics)
        same_native(self.q['_native'], native[0])
        save(self.output / 'fresh-physics-motion.json', same_physics(self.q['_physics'], physics))
        self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'screenshot', '--full-screen',
                 '/run/' + str((self.output / 'before.png').relative_to(ROOT)))
        # NAS destination and ffmpeg availability are checked before the command.
        mount = json.loads(subprocess.check_output(['findmnt', '-J', '-T', str(NAS)], text=True))['filesystems'][0]
        require(mount['fstype'] in ('nfs', 'nfs4'), 'actual mounted NAS required')
        media = NAS / (self.output.name + '-original.mkv')
        ffmpeg = ['ffmpeg', '-nostdin', '-f', 'x11grab', '-framerate', '30', '-video_size', '1280x720',
                  '-i', ':99.0', '-an', '-t', '20', '-frames:v', '600', '-c:v', 'libx264rgb',
                  '-preset', 'ultrafast', '-crf', '0', '-threads', '2', '-f', 'matroska', 'pipe:1']
        with media.open('xb') as clip, (self.output / 'recording.log').open('xb') as log:
            recorder = subprocess.Popen(self.command('client', *ffmpeg), stdout=clip, stderr=log)
            self.processes.append(recorder)
            with (self.output / 'observation.log').open('xb') as observed:
                observer = subprocess.Popen(self.command('client', *self.native_command(self.output / 'after-native.jsonl')),
                                            stdout=observed, stderr=subprocess.STDOUT)
                self.processes.append(observer)
                ready = time.monotonic() + 3
                while media.stat().st_size == 0 and time.monotonic() < ready and recorder.poll() is None:
                    time.sleep(.05)
                require(media.stat().st_size > 0 and recorder.poll() is None and observer.poll() is None,
                        'bounded original evidence did not start; no command')
                # Recheck idle/physics after evidence startup, immediately before the sole publish.
                self.run('client', *self.native_command(self.output / 'last-idle.jsonl', True), timeout=20)
                final_native = rows(self.output / 'last-idle.jsonl')
                require(len(final_native) == 1, 'one last idle record required')
                same_native(native[0], final_native[0])
                save(self.output / 'last-physics-motion.json', same_physics(physics, self.physics('last-physics.json')))
                require(recorder.poll() is None and observer.poll() is None,
                        'evidence window ended before command; no command')
                self.request('publish')
                self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'screenshot', '--full-screen',
                         '/run/' + str((self.output / 'after.png').relative_to(ROOT)))
                self.complete_evidence(observer, recorder)
        save(self.output / 'written057.json', dict(status='whole command written; visible/native join requires review',
             publish_attempts=1, media=str(media), evidence_seconds=20, deadline='request-admission only'))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--qualification', type=Path, required=True)
    parser.add_argument('--qualification-sha256', required=True)
    parser.add_argument('--output-dir', type=Path, required=True)
    args = parser.parse_args()
    q = qualification(json.loads(pinned(args.qualification, args.qualification_sha256)))
    require(args.output_dir.parent == ROOT / 'evidence' and args.output_dir.name.startswith('once057-'),
            'new fixed owned evidence directory required')
    args.output_dir.mkdir(exist_ok=False)
    block = Once(q, args.output_dir)
    try:
        block.execute()
    except Exception as error:
        save(args.output_dir / 'refusal057.json', dict(status='refused', error=str(error),
             publish_attempted=block.publish_attempted, no_resend=True, no_write=not block.publish_attempted))
        raise
    finally:
        block.close()


if __name__ == '__main__':
    main()
