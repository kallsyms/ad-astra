#!/usr/bin/env python3
"""Actor-owned callbacks for ENV's reviewed ordinary terminal observer."""
import argparse
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import time

import ownerteam_continuation as continuation
import ownerteam_terminal_observer as observer


CLIENT = 'd1-visual-semantics-actors-20261026-client'
D = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
     '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',
     '-e', 'PYTHONPATH=/run/evidence/tools:/run/tools', CLIENT]
CONTROL = D + ['python3', '/run/tools/rpcs3ctl.py']


def terminal_observation(reader, players, expected, entry):
    """Retry only a discarded complete guard; never impose early-capture gates."""
    cleared = [0, 0, 0, 0, 0xFFFFFFFF]
    for attempt in range(3):
        raw = {}
        try:
            client = reader.PineClient(28012)
            process = list(reader.process_identity())
            reader.verify_peer(28012, process[0])
            uuid = client.query_string('uuid')
            assert process == expected['process'] and uuid == expected['uuid']
            player, guardian = reader.player_snapshot(client, expected['guardian'])
            current = client.read('read32', client.read('read32', 0x01ABC8AC) + 0x90)
            raw.update(player=player, guardian=guardian, current=current)
            assert guardian == expected['guardian'] and current == expected['current']
            target = reader.read_target(client, entry, 0x80D5E3BC)
            raw['target'] = target
            assert target['sensed_has_live_entity']
            assert target['entity_handle'] == expected['entity'] and target['sensed_generation'] == expected['generation']
            component = reader.resolve_component(client, expected['component_handle'])
            header = client.read_many([('read32', component + offset) for offset in (0, 4, 8, 0x14, 0x1C)])
            raw.update(component=component, component_header=header)
            state_words = reader.words(client, component + 0x20, 12)
            raw['component_words'] = state_words
            component_after = reader.resolve_component(client, expected['component_handle'])
            header_after = client.read_many([('read32', component_after + offset) for offset in (0, 4, 8, 0x14, 0x1C)])
            raw.update(component_after=component_after, component_header_after=header_after)
            if any(value not in (expected['component_header'], cleared) for value in (header, header_after)):
                raise reader.CaptureObservationRejected('terminal component type/full owner changed', raw)
            if component_after != component or header != header_after or header_after == cleared:
                raise reader.CaptureReadRace('terminal component sample discarded', raw)
            native = reader.capture_native_words(state_words, 108000, 30)
            candidate = players.read_player_candidates(client, guardian, int(expected['character_key'], 16))
            actual_character = client.read('read64', candidate['player_row'] + 0x18)
            actual = dict(process=process, uuid=uuid, character_key=f'{actual_character:016x}',
                guardian=guardian, current=current, map=client.read('read32', entry['sensor_address'] + 0x3C),
                entity=target['entity_handle'], generation=target['sensed_generation'],
                component_handle=expected['component_handle'], component_header=header,
                revision=native['revision'], reset_revision=native['reset_revision'],
                hold_reset=native['hold_reset'], filter=native['filter'])
            after, after_owner = reader.player_snapshot(client, guardian)
            raw.update(player_after=after, native=native, candidate=candidate)
            assert after_owner == guardian and list(reader.process_identity()) == process
            assert client.read('read64', candidate['player_row'] + 0x18) == actual_character
            assert actual == expected
            return dict(identity=actual, raw=raw)
        except reader.CaptureReadRace as error:
            # stderr is retained by the existing call journal; stdout stays one JSON.
            print(json.dumps(dict(kind='discarded-terminal-read-race', attempt=attempt, raw=raw, sample=error.sample)), file=sys.stderr, flush=True)
            if attempt == 2:
                raise
            time.sleep(.05)
        except BaseException as error:
            print(json.dumps(dict(kind='terminal-guard-refused', attempt=attempt, raw=raw, error=repr(error))), file=sys.stderr, flush=True)
            raise


def decode_owned_team(trace, binding_path, output_dir):
    """Run the real offline decoder with its reviewed capsule and common imports."""
    tools = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime/evidence/decoder-tools')
    common_tools = '/home/nickgregory/d1-visual-semantics-20261026/shared/tools'
    environment = os.environ.copy()
    previous_path = environment.get('PYTHONPATH')
    environment['PYTHONPATH'] = common_tools + (os.pathsep + previous_path if previous_path else '')
    command = [sys.executable, str(Path(__file__).with_name('decode_moon_owned_team_ordinary001.py')),
        '--trace', str(trace), '--binding', str(binding_path), '--tools', str(tools),
        '--elf', '/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf',
        '--output', str(output_dir / 'fresh-owned-F12.json')]
    started = time.time()
    decoded = subprocess.run(command, capture_output=True, text=True, env=environment)
    (output_dir / 'F12-decode-execution.json').write_text(json.dumps(dict(command=command,
        PYTHONPATH=environment['PYTHONPATH'], start=started, end=time.time(),
        returncode=decoded.returncode, stdout=decoded.stdout, stderr=decoded.stderr), indent=2) + '\n')
    decoded.check_returncode()
    return json.loads((output_dir / 'fresh-owned-F12.json').read_text())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('baseline', 'held-dir', 'db', 'trace', 'output'):
        parser.add_argument('--' + name, type=Path, required=True)
    parser.add_argument('--instance', required=True)
    args = parser.parse_args()
    args.output.mkdir(exist_ok=False)
    qualifier = json.loads((args.held_dir / 'qualification.json').read_text())
    held = json.loads((args.held_dir / 'held-native.json').read_text())
    binding = json.loads((args.held_dir / 'binding.json').read_text())['entry']
    baseline = json.loads(args.baseline.read_text())
    capture = dict(Revision=baseline['native']['revision'],
        ResetRevision=baseline['native']['reset_revision'])
    if baseline['native']['filter'] != [0x25211ADD, 33, 222] or baseline['native']['hold_reset']:
        raise RuntimeError('ordinary source is not released authored A')
    team = decode_owned_team(args.trace, args.baseline, args.output)
    identity = dict(process=qualifier['process'], uuid='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a',
        character_key=team['character_key'], guardian=qualifier['guardian'], current=8, map=1,
        entity=held['target']['entity_handle'], generation=held['target']['sensed_generation'],
        component_handle=held['component_handle'], component_header=held['component_header'],
        revision=capture['Revision'], reset_revision=capture['ResetRevision'], hold_reset=0,
        filter=[0x25211ADD, 33, 222])
    guard_code = '''import json
import read_moon_capture as reader
import player_filter_source_reader as players
from run_moon_ownerteam_ordinary009 import terminal_observation
print(json.dumps(terminal_observation(reader,players,%r,%r)),flush=True)
''' % (identity, binding)

    def call(label, command, timeout=10):
        start = time.time()
        result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
        with (args.output / 'controller-journal.jsonl').open('a') as out:
            out.write(json.dumps(dict(label=label, start=start, end=time.time(), returncode=result.returncode,
                command=command, stdout=result.stdout, stderr=result.stderr)) + '\n')
        result.check_returncode()
        return result

    def guard():
        return json.loads(call('owned-source-guard', D + ['python3', '-c', guard_code]).stdout)

    first = guard()
    if first['identity'] != identity or first['raw']['native']['raw_contact_mask'] != 1 or first['raw']['native']['effective_contact_mask'] != 1 or first['raw']['native']['capturing_team'] != team['actual_team']:
        raise RuntimeError('fresh restored source/owned eligibility not qualified')
    event = observer.read_event(args.db, args.instance, qualifier['occurrence'])

    def neutral(label):
        call(label, CONTROL + ['pad', 'set', '--lx', '128', '--ly', '128', '--rx', '128', '--ry', '128', '--ttl-ms', '1500'])

    def action(index):
        neutral('before-input-neutral')
        try:
            call('ordinary-look', CONTROL + ['pad', 'stick', 'right', '--x=' + str(.12 if index % 2 else -.12), '--y=0', '--duration', '.12'])
            neutral('after-look-neutral')
            call('ordinary-fire', CONTROL + ['pad', 'press', 'r2', '--duration', '.2'])
        finally:
            neutral('after-input-neutral')

    def process_guard(label):
        code = "import json;import read_moon_capture as r;c=r.PineClient(28012);p=list(r.process_identity());r.verify_peer(28012,p[0]);u=c.query_string('uuid');print(json.dumps(dict(process=p,uuid=u)));assert p==%r and u==%r" % (identity['process'], identity['uuid'])
        return json.loads(call(label, D + ['python3', '-c', code]).stdout)

    def screenshot(label):
        path = args.output / (label + '.png')
        guest = '/run/evidence/' + str(path.relative_to(Path('/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime/evidence')))
        before = dict(time=time.time(), owner=process_guard('capture-owner-before-' + label))
        call('original-' + label, CONTROL + ['screenshot', guest, '--full-screen'])
        after = dict(time=time.time(), owner=process_guard('capture-owner-after-' + label))
        return dict(path=str(path), before=before, after=after)

    guest_native = '/run/evidence/probe/ownerteam-ordinary009/native'
    def start_helper():
        code = "from pathlib import Path;import subprocess,json;argv=['python3','/run/tools/rpcs3_vitality_assist.py','--combined-seconds','300','--output',%r];log=Path(%r).open('x');p=subprocess.Popen(argv,stdout=log,stderr=subprocess.STDOUT,start_new_session=True);start=int(Path('/proc/'+str(p.pid)+'/stat').read_text().rsplit(')',1)[1].split()[19]);print(json.dumps({'pid':p.pid,'start_ticks':start,'argv':argv}))" % (guest_native + '/vitality-combined.jsonl', guest_native + '/vitality-combined.log')
        return json.loads(call('start-owned-refresh', D + ['python3', '-c', code]).stdout)

    def stop_helper(helper):
        code = """from pathlib import Path
import os,json,time,signal
h=%r
p=Path('/proc')/str(h['pid'])
def state():
 if not p.exists():return 'exited'
 fields=(p/'stat').read_text().rsplit(')',1)[1].split()
 if int(fields[19])!=h['start_ticks']:return 'replaced'
 return fields[0]
initial=state()
assert initial!='replaced'
if initial not in ('exited','Z'):os.kill(h['pid'],signal.SIGTERM)
deadline=time.monotonic()+3
while state() not in ('exited','Z','replaced') and time.monotonic()<deadline:time.sleep(.05)
final=state()
print(json.dumps(dict(initial=initial,final=final,handle=h)))
assert final in ('exited','Z')
""" % helper
        call('stop-owned-refresh', D + ['python3', '-c', code])


    try:
        result = continuation.continue_ownerteam(observer, db_path=args.db, instance=args.instance,
            occurrence=qualifier['occurrence'], expected_reset=capture['ResetRevision'], actual_team=team['actual_team'],
            original_deadline_milli=event['deadline'], expected_identity=identity,
            output_dir=args.output / 'ordinary', guard=guard, screenshot=screenshot,
            bounded_action=action, start_helper=start_helper, stop_helper=stop_helper)
        (args.output / 'completed.json').write_text(json.dumps(result, indent=2) + '\n')
    finally:
        neutral('final-neutral')


if __name__ == '__main__':
    main()
