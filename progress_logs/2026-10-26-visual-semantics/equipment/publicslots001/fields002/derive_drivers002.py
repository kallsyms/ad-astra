#!/usr/bin/env python3
"""Derive two fixed phase drivers with an explicit restoration prerequisite."""
import ast
import hashlib
import json
from pathlib import Path

OWN = Path(__file__).resolve().parent
PRIOR = OWN.parent


def main():
    identity = (PRIOR / 'identity_preflight.py').read_text()
    identity = identity.replace('runtime001/server/trace001', 'runtime002/server/trace002')
    identity = identity.replace("'server/server.sqlite'", "'server/fields002.sqlite'")
    (OWN / 'identity_preflight002.py').write_text(identity)
    original = (PRIOR / 'send_phase.py').read_text()
    outputs = []
    for label, prefix, field in [('flags', 'blockingflags002', 'blocking_flags'),
                                  ('friend', 'friendslots002', 'friend_slots')]:
        text = original.replace('d1-equipment-publicslots001-server', 'd1-equipment-publicfields002-server')
        text = text.replace('import argparse\n', 'import argparse\nimport hashlib\n')
        text = text.replace('runtime001/server/publicslots001-control', 'runtime002/server/' + prefix + '-control')
        text = text.replace("ROOT / 'identity-pair-preflight001.json'", "ROOT / 'private/fields002/identity-pair-preflight002.json'")
        text = text.replace("ROOT / 'phase-scope001.json'", "ROOT / 'private/fields002/phase-" + label + "-scope002.json'")
        text = text.replace("case_id = 'publicslots001-'", "case_id = '" + prefix + "-'")
        text = text.replace("ROOT / ('phase-' + args.phase + '001.json')", "ROOT / ('private/fields002/phase-" + label + "-' + args.phase + '002.json')")
        text = text.replace("baseline_id='tower252253-runtime001'", "baseline_id='tower252253-" + label + "002'")
        text = text.replace('expected_public_slots', 'expected_' + field).replace("'public_slots'", "'" + field + "'")
        if label == 'flags':
            text = text.replace("'capture': ('capture', 5, None, 'observed')", "'capture': ('capture', 0, None, 'observed')")
            text = text.replace("'A': ('publish', 5, 5, 'written')", "'A': ('publish', 0, 0, 'written')")
            text = text.replace("'B': ('publish', 5, 0, 'written')", "'B': ('publish', 0, 1, 'written')")
            text = text.replace("'A2': ('restore', 0, None, 'written')", "'A2': ('restore', 1, None, 'written')")
        guard = '''
    if args.phase == 'capture':
        proof_path = CONTROL.parents[1] / 'observer/client/native-LABEL-baseline002.json'
        proof = json.loads(proof_path.read_text())
        assert proof['status'] == 'observed'
        assert proof['native']['target_key'] == '200000000ef35ec8'
        assert bytes.fromhex(proof['native']['row_hex'])[0x20:0x24] == bytes([5, 5, 0, 0])
        assert 0 <= time.time() - proof['finished'] <= 120
        command = ['docker', 'exec', 'd1-equipment-publicfields002-observer', 'env',
                   'XDG_CONFIG_HOME=/run/client', 'PYTHONPATH=/run/tools', 'python3', '-c',
                   'import json; from rpcs3_assist_probe import process_identity; print(json.dumps(process_identity()))']
        actual_process = json.loads(subprocess.check_output(command, text=True))
        assert actual_process == [proof['pid'], proof['start_ticks']]
'''.replace('LABEL', label)
        if label == 'flags':
            guard += '''        if (ROOT / 'private/fields002/phase-friend-scope002.json').exists():
            raise ValueError('Friend capture already began; Flags must not run again')
'''
        else:
            guard += '''        restored = json.loads((ROOT / 'private/fields002/phase-flags-A2002.json').read_text())
        restored_native = json.loads((CONTROL.parents[1] / 'observer/client/native-flags-A2002.json').read_text())
        assert restored['result']['status'] == 'written'
        assert restored['result']['result']['whole_write_completed']
        assert restored['request']['action'] == 'restore'
        assert restored_native['status'] == 'observed'
        assert bytes.fromhex(restored_native['native']['row_hex'])[0x20:0x24] == bytes([5, 5, 0, 0])
        assert [restored_native['pid'], restored_native['start_ticks']] == actual_process
        assert restored_native['finished'] <= proof['finished']
        assert current_sessions() == json.loads((ROOT / 'private/fields002/phase-flags-scope002.json').read_text())
'''
        needle = "    scope = current_sessions()\n"
        assert text.count(needle) == 1
        text = text.replace(needle, guard + needle)
        post = '''    if args.phase != 'capture' and result is not None and result['status'] == 'written':
        proof = json.loads((CONTROL.parents[1] / 'observer/client/native-LABEL-baseline002.json').read_text())
        native_name = 'native-LABEL-' + args.phase + '002.json'
        native_path = CONTROL.parents[1] / 'observer/client' / native_name
        command = ['docker', 'exec', 'd1-equipment-publicfields002-observer', 'env',
                   'XDG_CONFIG_HOME=/run/client', 'python3', '/run/run_received_cache_read003.py',
                   '--pid', str(proof['pid']), '--start-ticks', str(proof['start_ticks']),
                   '--source-fixture', '/run/received-cache-probe-source-fixture018.json',
                   '--output', '/run/evidence/client/' + native_name]
        process = subprocess.run(command, capture_output=True, text=True)
        native = json.loads(native_path.read_text()) if native_path.exists() else None
        record['native_probe'] = {'returncode': process.returncode, 'path': str(native_path),
                                  'status': None if native is None else native.get('status')}
        if native is not None and native.get('status') == 'observed':
            record['native_probe']['policy_bytes_0x20'] = list(bytes.fromhex(native['native']['row_hex'])[0x20:0x24])
        image_name = 'PREFIX-' + args.phase + '.png'
        image_path = CONTROL.parents[1] / 'observer/client' / image_name
        started = time.time()
        process = subprocess.run(['docker', 'exec', 'd1-equipment-publicfields002-observer', 'env',
                                  'XDG_CONFIG_HOME=/run/client', 'DISPLAY=:99',
                                  'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', 'python3',
                                  '/run/tools/rpcs3ctl.py', 'screenshot',
                                  '/run/evidence/client/' + image_name, '--full-screen'],
                                 capture_output=True, text=True)
        record['screenshot'] = {'started': started, 'finished': time.time(),
                                'returncode': process.returncode, 'path': str(image_path)}
        if image_path.exists():
            record['screenshot'].update(bytes=image_path.stat().st_size,
                mtime_ns=image_path.stat().st_mtime_ns,
                sha256=hashlib.sha256(image_path.read_bytes()).hexdigest())
'''.replace('LABEL', label).replace('PREFIX', prefix)
        needle = "    output.write_text(json.dumps(record, indent=2) + '\\n')"
        assert text.count(needle) == 1
        text = text.replace(needle, post + needle)
        expected = "[5, 5, 0, request.get('blocking_flags', 0)]" if label == 'flags' else "[5, request.get('friend_slots', 5), 0, 0]"
        text += ''
        needle = "    if result is None or result['status'] != phase[3]:"
        check = "    if args.phase != 'capture' and result is not None and result['status'] == 'written':\n"
        check += "        assert record['native_probe'].get('policy_bytes_0x20') == " + expected + "\n"
        check += "        assert record['screenshot']['returncode'] == 0\n"
        text = text.replace(needle, check + needle)
        ast.parse(text)
        path = OWN / ('send_' + label + '_phase002.py')
        path.write_text(text)
        outputs.append(path)
    record = {'source_driver_sha256': hashlib.sha256((PRIOR / 'send_phase.py').read_bytes()).hexdigest(),
              'controls': 'Two separate fixed request producers; no field selector or numeric sweep.',
              'cross_control_guard': 'Friend capture requires completed Flags restore, native05/05/00/00, same process/main/activity scope, and a fresh native baseline. Flags capture refuses after Friend capture begins.',
              'files': {path.name: hashlib.sha256(path.read_bytes()).hexdigest() for path in outputs}}
    (OWN / 'driver-derivation002.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(record))


if __name__ == '__main__':
    main()
