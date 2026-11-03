#!/usr/bin/env python3
"""Finite local Team comparison, derived from P17 and reviewed once057 requests.

No navigation, guest calls or native writes. Unknown delivery closes the trial.
The fixed entry is disclosed setup and remains until disposable teardown.
"""

import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/player-team-local-hud010')
SOURCE = 'ee1e155f86a0f1f88174814e16acc925e617add55884704f09080c3399d9633a'
BINARY = '84b75bea1dc83c4b5202b7507ed2d06c3d619d665879942630d9e624ed8ed1a0'
CHARACTER = '2000000021f35ec8'
ENTRY = [{'Unknown00': 0x1333F055, 'Unknown08': 0, 'Team': 16}]
MESSAGES = {16: ('9f7635d3', 2), 17: ('f03ab45a', 3)}


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def save(path, value):
    with path.open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')


def rows(path):
    if not path.exists():
        return []
    data = path.read_bytes()
    data = data[:data.rfind(b'\n') + 1]
    return [json.loads(line) for line in data.splitlines() if line.strip()]


def context(record):
    keys = ('session_id', 'catalog', 'activity', 'selection', 'generation',
            'occurrence', 'epoch', 'current', 'character_key')
    return {key: record[key] for key in keys}


def final_receipt(record, request, digest):
    # Go RawMessage zero values echo null. Sending explicit null would instead
    # populate the RawMessage and fail the private fixed-scope request guard.
    echo = {'value': None, 'setup_state': None, 'parameters': None, **request}
    require(record.get('request_sha256') == digest and
            record.get('source_digest') == SOURCE and
            record.get('binary_sha256') == BINARY and record.get('request') == echo,
            'request/source/binary pairing differs')
    wanted = 'observed' if request['action'] in ('inspect', 'capture') else 'written'
    require(record.get('status') == wanted,
            'refused or uncertain terminal receipt; no resend or new case')
    result = record['result']
    require(result['catalog'] == 'pvp_anomaly' and
            result['character_key'] == CHARACTER and
            result['current']['Index'] == 0 and result['epoch'] == 0,
            'receipt no longer owns the fixed private admission')
    if wanted == 'written':
        require(result.get('committed_record_bits', 0) > 0 and
                result.get('committed_record_hex'), 'whole committed record missing')
    return result


def snapshot_control(row, team):
    """Hold every returned field except explicit Team inputs and outputs/time."""
    require(row['actual_local_metadata_Team'] == team and row['entries'] == ENTRY,
            'local Team or held Entry.Team16 differs')
    wanted_message, wanted_perspective = MESSAGES[team]
    wanted = [{'content_key': '1d2fd708', 'argument_key': '80aac484',
               'message_key': wanted_message, 'perspective': wanted_perspective}]
    require(row['hud_bonus_rows'] == wanted, 'authored HUD output differs')
    result = copy.deepcopy(row)
    for key in ('started_unix', 'finished_unix', 'non_atomic', 'F15_dirty_flag',
                'native_ticks_before', 'native_ticks_after', 'actual_local_metadata_Team'):
        result.pop(key)
    player = bytearray.fromhex(result['F12_native_hex'])
    require(len(player) == 0x74 and player[0x45] == team, 'F12 Team cache differs')
    player[0x45] = 0
    result['F12_native_hex'] = player.hex()
    board = bytearray.fromhex(result['F15_native_hex'])
    require(hashlib.sha256(board).hexdigest() == result.pop('F15_native_sha256'),
            'F15 raw/hash pairing differs')
    require(len(board) == 0x447C, 'F15 extent differs')
    board[8 + 0x4460:8 + 0x4464] = bytes(4)
    result['F15_native_hex'] = board.hex()
    life = bytes.fromhex(result['F16_native_hex'])
    require(hashlib.sha256(life).hexdigest() == result['F16_native_sha256'],
            'F16 raw/hash pairing differs')
    hud = bytearray.fromhex(result['hud_bonus_model_hex'])
    require(len(hud) == 0x24 and int.from_bytes(hud[:4], 'big') == 1 and
            hud[4:8].hex() == '1d2fd708' and hud[8:12].hex() == '80aac484' and
            hud[12:16].hex() == wanted_message and
            int.from_bytes(hud[16:20], 'big') == wanted_perspective,
            'HUD raw/parsed output pairing differs')
    hud[12:20] = bytes(8)  # Only message and perspective; count/key/argument held.
    result['hud_bonus_model_hex'] = hud.hex()
    result['hud_bonus_rows'][0]['message_key'] = ''
    result['hud_bonus_rows'][0]['perspective'] = 0
    return result


def compare_snapshots(first, later, team):
    require(snapshot_control(first, 16) == snapshot_control(later, team),
            'uncontrolled native snapshot field changed')
    require(later['native_ticks_before'] >= first['native_ticks_after'] and
            later['native_ticks_after'] >= later['native_ticks_before'],
            'ordinary native clock regressed')


class TeamTrial:
    def __init__(self, root=ROOT):
        self.root = root
        self.evidence = root / 'evidence'
        self.probe = root / 'probe'
        require(not (self.probe / 'closure010.json').exists(), 'this owned lifetime is closed')
        self.package = json.loads((root / 'runtime-package010.json').read_text())
        self.env = json.loads((root / 'runtime-env010.json').read_text())
        require(self.package['source_digest'] == SOURCE and self.package['binary_sha256'] == BINARY,
                'runtime package source/binary differs')
        for item in self.package['files']:
            path = root / item['path']
            require(path.is_file() and hashlib.sha256(path.read_bytes()).hexdigest() == item['sha256'],
                    'staged package input differs: ' + item['path'])
        self.session = ''
        self.uncertain = (self.probe / 'uncertain010.json').exists()

    def record(self, kind, **fields):
        with (self.probe / 'host-batch010.jsonl').open('a') as stream:
            stream.write(json.dumps({'kind': kind, 'time_unix': time.time(), **fields}) + '\n')

    def own(self, role):
        expected = self.package['containers'][role]
        actual = json.loads(subprocess.check_output(
            ['docker', 'inspect', expected['name']], text=True))[0]
        require(actual['Id'] == expected['id'] and actual['Image'] == expected['image'] and
                actual['State']['Running'] and actual['State']['Pid'] > 0 and
                actual['Config']['Labels'].get('d1.trial') == 'player-team-local-hud010' and
                any(m['Destination'] == '/run' and m['Source'] == str(self.root)
                    for m in actual['Mounts']), 'owned container or root changed')
        active = self.probe / 'subject010.json'
        if active.exists():
            before = json.loads(active.read_text())['containers'][role]
            require(actual['State']['StartedAt'] == before['started_at'],
                    'owned container lifetime changed')
        return actual

    def run(self, role, *arguments, timeout=20):
        command = ['docker', 'exec']
        for key, value in sorted(self.env.items()):
            command += ['-e', f'{key}={value}']
        command += [self.own(role)['Id'], *arguments]
        result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
        require(result.returncode == 0, 'owned helper refused: ' + result.stderr[-1200:])
        return result.stdout

    def request(self, case, action, board=False, **extra):
        require(not self.uncertain, 'prior delivery uncertainty; teardown required')
        journal = self.probe / 'receipts-local-team001.jsonl'
        case_id = 'LTEAM001-' + case
        require(not any(row.get('case_id') == case_id for row in rows(journal)),
                'case already attempted; no resend')
        request = dict(case_id=case_id, action=action, scope='activity',
                       domain='scoreboard' if board else 'player',
                       expected_session_id=self.session, catalog='pvp_anomaly', registry=0xC2DACAF7,
                       family=15 if board else 12, sensor_name='scoreboard' if board else 'players[0]',
                       baseline_id='LTEAM001-board' if board else ('LTEAM001-player' if action != 'inspect' else ''),
                       field='/Unknown4438' if board else '/Team',
                       deadline_unix_milli=int(time.time() * 1000) + 5000, **extra)
        blob = (json.dumps(request, sort_keys=True) + '\n').encode()
        digest = hashlib.sha256(blob).hexdigest()
        with (self.probe / 'requests' / (case_id + '.json')).open('xb') as stream:
            stream.write(blob)
        temporary = self.probe / (case_id + '.new')
        with temporary.open('xb') as stream:
            stream.write(blob)
            stream.flush()
            os.fsync(stream.fileno())
        self.record('atomic_request_attempt', case_id=case_id, sha256=digest)
        try:
            temporary.replace(self.probe / 'request-local-team001.json')
            deadline = time.monotonic() + 8
            while time.monotonic() < deadline:
                matches = [r for r in rows(journal) if r.get('case_id') == case_id and
                           r.get('status') != 'planned']
                require(len(matches) <= 1, 'duplicate terminal receipts')
                if matches:
                    save(self.probe / 'requests' / (case_id + '-receipt.json'), matches[0])
                    result = final_receipt(matches[0], request, digest)
                    if self.session:
                        require(result['session_id'] == self.session, 'receipt session changed')
                    self.record('terminal_receipt', case_id=case_id, status=matches[0]['status'])
                    return result
                time.sleep(.05)
            raise TimeoutError('terminal receipt absent; no resend or new case')
        except Exception as error:
            self.uncertain = True
            save(self.probe / 'uncertain010.json', {'case_id': case_id, 'error': str(error)})
            raise

    def native(self, label, team, message=False):
        subject = json.loads((self.probe / 'subject010.json').read_text())
        deadline = time.monotonic() + 6
        attempt = 0
        while True:
            attempt += 1
            name = f'{label}-{attempt:02d}.json'
            try:
                self.run('client', 'python3', '/run/local-tools/read_local_team003.py',
                         '--pid', str(subject['pid']), '--start-ticks', str(subject['start_ticks']),
                         '--character', CHARACTER, '--phase', '3', '--expected-team', str(team),
                         '--admission', '/run/evidence/probe/admission010.json',
                         '--output', '/run/evidence/native/' + name)
            except RuntimeError as error:
                allowed = ('actual primary F12 character/Team binding differs',
                           'HUD bonus model changed during bounded read')
                require(any(reason in str(error) for reason in allowed), str(error))
                self.record('native_transition_pending', label=label, error=str(error))
            else:
                result = json.loads((self.evidence / 'native' / name).read_text())
                if not message or result['hud_bonus_rows'] == [{
                        'content_key': '1d2fd708', 'argument_key': '80aac484',
                        'message_key': MESSAGES[team][0], 'perspective': MESSAGES[team][1]}]:
                    return result
                self.record('HUD_pending', label=label, rows=result['hud_bonus_rows'])
            require(time.monotonic() < deadline, 'bounded native/model wait expired; no write retry')
            time.sleep(.15)

    def screenshot(self, label):
        name = 'LTEAM001-' + label + '.png'
        path = self.evidence / 'client' / name
        require(not path.exists(), 'preserve original screenshot')
        started = time.time()
        self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'screenshot',
                 '/run/evidence/client/' + name, '--full-screen')
        self.record('original_screenshot', label=label, path=str(path),
                    sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                    capture_started_unix=started, capture_finished_unix=time.time())

    def bootstrap(self):
        require(not (self.probe / 'initial-context010.json').exists(), 'bootstrap already attempted')
        subprocess.run(['python3', str(self.root / 'identity_preflight010.py'), '--role', 'subject',
                        '--output', str(self.evidence / 'preflight/identity-own-pages010.json')], check=True)
        initial = self.request('inspect', 'inspect')
        self.session = initial['session_id']
        save(self.probe / 'initial-context010.json', initial)
        subprocess.run(['python3', str(self.root / 'read_admission010.py')], check=True)
        status = json.loads(self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'status'))
        pid = status['tracked_pid']
        code = f'from pathlib import Path;print(Path("/proc/{pid}/stat").read_text().rsplit(")",1)[1].split()[19])'
        start = int(self.run('client', 'python3', '-c', code).strip())
        containers = {role: {'started_at': self.own(role)['State']['StartedAt']}
                      for role in ('client', 'server')}
        save(self.probe / 'subject010.json', {'pid': pid, 'start_ticks': start, 'containers': containers})
        self.native('original', 16)
        self.screenshot('original')

    def compare(self):
        initial = json.loads((self.probe / 'initial-context010.json').read_text())
        self.session = initial['session_id']
        captured = self.request('board-capture', 'capture', board=True)
        require(context(captured) == context(initial), 'board capture admission changed')
        board = captured['baseline']
        require(board['Unknown4438'] == [], 'fixed entry setup requires an explicit empty vector')
        setup = copy.deepcopy(board)
        setup['Unknown4438'] = ENTRY
        prepared = self.request('board-setup', 'setup', board=True, setup_state=setup)
        require(context(prepared) == context(initial), 'fixed setup admission changed')
        control = self.native('fixed-entry', 16, message=True)
        snapshot_control(control, 16)
        captured = self.request('player-capture', 'capture')
        require(context(captured) == context(initial), 'player capture admission changed')
        baseline = captured['baseline']
        require(baseline['Team'] == 16, 'player baseline is not Team16')
        first = None
        previous = control
        for case, action, team in [('A', 'publish', 16), ('B', 'publish', 17), ('A2', 'restore', 16)]:
            predecessor = 17 if case == 'A2' else 16
            fresh = self.native(case + '-predecessor', predecessor, message=True)
            compare_snapshots(control, fresh, predecessor)
            require(fresh['native_ticks_before'] >= previous['native_ticks_after'],
                    'fresh predecessor clock regressed')
            arguments = {'value': team} if action == 'publish' else {}
            result = self.request(case, action, **arguments)
            require(context(result) == context(initial), 'publication context changed')
            expected = copy.deepcopy(baseline)
            expected['Team'] = team
            require(result['committed'] == expected, 'full committed player companions differ')
            observed = self.native(case, team, message=True)
            if previous is not None:
                require(observed['native_ticks_before'] >= previous['native_ticks_after'],
                        'native clock regressed between adjacent legs')
            if first is None:
                snapshot_control(observed, 16)
                first = observed
            else:
                compare_snapshots(first, observed, team)
            self.screenshot(case)
            previous = observed
        self.record('Team_restored', Team=16, fixed_entry='Disclosed Team16 setup remains until teardown')

    def teardown(self):
        """Standard-stop this native, then close only the two exact containers."""
        diagnostics = []
        try:
            self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'pad', 'clear', '--all')
            self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'stop', timeout=25)
            status = json.loads(self.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'status'))
            require(not status['processes'] and status['tracked_pid'] is None,
                    'standard native stop did not qualify empty state')
            diagnostics.append({'standard_native_stop': status})
        except Exception as error:
            diagnostics.append({'standard_native_stop_unconfirmed': str(error)})
        closed = {}
        for role in ('server', 'client'):
            expected = self.package['containers'][role]
            actual = json.loads(subprocess.check_output(['docker', 'inspect', expected['id']], text=True))[0]
            require(actual['Id'] == expected['id'] and actual['Image'] == expected['image'] and
                    actual['Config']['Labels'].get('d1.trial') == 'player-team-local-hud010' and
                    any(m['Destination'] == '/run' and m['Source'] == str(self.root)
                        for m in actual['Mounts']), 'refuse teardown of an unowned container')
            if (self.probe / 'subject010.json').exists():
                subject = json.loads((self.probe / 'subject010.json').read_text())
                require(actual['State']['StartedAt'] == subject['containers'][role]['started_at'],
                        'refuse teardown of a different owned container lifetime')
            if actual['State']['Running']:
                subprocess.run(['docker', 'stop', '-t', '20', actual['Id']], check=True,
                               capture_output=True, text=True, timeout=30)
            state = json.loads(subprocess.check_output(['docker', 'inspect', actual['Id']], text=True))[0]['State']
            require(not state['Running'] and state['Pid'] == 0, 'owned container did not close')
            closed[role] = state
        save(self.probe / 'closure010.json', {'time_unix': time.time(), 'containers': closed,
             'native_stop_diagnostics': diagnostics, 'delivery_uncertain': self.uncertain,
             'target_restoration_claim': 'Only an actual written/observed A2 qualifies; no compensation on uncertainty',
             'fixed_entry': 'Disclosed setup discarded with this private server; no board restore sent'})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('bootstrap', 'compare'))
    args = parser.parse_args()
    trial = TeamTrial()
    completed = False
    try:
        getattr(trial, args.mode)()
        if args.mode == 'bootstrap':
            trial.run('client', 'python3', '/run/tools/rpcs3ctl.py', 'pad', 'clear', '--all')
        completed = True
    except Exception as error:
        trial.record('trial_stopped', error=str(error), policy='No uncertain retry; owned teardown required')
        raise
    finally:
        if args.mode == 'compare' or not completed:
            trial.teardown()


if __name__ == '__main__':
    main()
