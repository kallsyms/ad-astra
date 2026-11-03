#!/usr/bin/env python3
"""Start only the new234server and prove real file/serve handling without RPCS3."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
ROOT = BASE / 'world-clock019/evidence/world-clock019'
REQUEST = BASE / 'world-clock019/server/world-clock019-request.json'
JOURNAL = ROOT / 'server/probe-receipts.jsonl'
SERVER = 'd1-env-world-clock019-server'
CLIENT = 'd1-visual-semantics-environment-20261026-client'
BINARY = '940cb1abdd9fcc53840eff8e1c81b58eeb25da9e6c260e2bc14bff0c7f11cb73'
HELPER = 'af4ed3d6016760f1c8f0db4425581c86f67d71697577b322ae6098593c4800a9'
ENV = {'XDG_CONFIG_HOME': '/run/client', 'DISPLAY': ':99',
       'RPCS3_RUNTIME_LOG': '/run/client/rpcs3/RPCS3.log',
       'QT_QPA_PLATFORM_PLUGIN_PATH': '/usr/plugins/platforms', 'RPCS3_BIN': '/run/bin/rpcn34/rpcs3'}


def run(command, timeout=20):
    return subprocess.run(command, check=True, capture_output=True, text=True, timeout=timeout).stdout


def child(command):
    arguments = ['docker', 'exec']
    for name, value in ENV.items():
        arguments += ['-e', name + '=' + value]
    return run(arguments + [CLIENT] + command)


def roundtrip(label, scope, validity):
    request = {'case_id': 'ENV-WORLD-CLOCK019-fileproof-' + label, 'action': 'inspect',
               'scope': scope, 'domain': 'world_interval', 'catalog': 'restoration',
               'expected_session_id': 'no-native-session-preflight', 'baseline_id': 'ENV-WORLD-CLOCK019',
               'deadline_unix_milli': int((time.time() + validity) * 1000)}
    blob = (json.dumps(request, indent=2) + '\n').encode()
    digest = hashlib.sha256(blob).hexdigest()
    pending = REQUEST.with_name(label + '.pending')
    before = time.time()
    with pending.open('xb') as stream:
        stream.write(blob)
        stream.flush()
        os.fsync(stream.fileno())
    os.replace(pending, REQUEST)
    published = time.time()
    (ROOT / f'requests/fileproof-{label}.json').write_bytes(blob)
    deadline = time.monotonic() + validity + 3
    while time.monotonic() < deadline:
        rows = []
        if JOURNAL.exists():
            for line in JOURNAL.read_text().splitlines():
                try:
                    record = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if record.get('request_sha256') == digest:
                    assert record['binary_sha256'] == BINARY and record['source_digest'] == HELPER
                    rows.append(record)
        final = [row for row in rows if row.get('status') != 'planned']
        if final:
            assert len(final) == 1 and final[0]['status'] == 'rejected' and final[0]['result'] is None
            result = {'request': request, 'request_sha256': digest, 'publication_started_unix': before,
                      'request_published_unix': published, 'fsync_rename_seconds': published - before,
                      'receipts': rows, 'final_observed_unix': time.time(),
                      'no_emulator_or_field_write': True}
            (ROOT / f'setup/fileproof-{label}019.json').write_text(json.dumps(result, indent=2) + '\n')
            return result
        time.sleep(0.05)
    raise RuntimeError('unknown fileproof result; no replay')


assert json.loads((ROOT / 'setup/client-preflight019.json').read_text())['passed']
assert not REQUEST.exists()
inspect = json.loads(run(['docker', 'inspect', SERVER]))[0]
assert inspect['Id'].startswith('8c03cbf36031') and not inspect['State']['Running']
assert hashlib.sha256((BASE / 'world-clock019/bin/d1-v2-server-world-clock019').read_bytes()).hexdigest() == BINARY
run(['docker', 'start', SERVER])
http_code = '''import hashlib,json,time,urllib.request
url='http://172.30.234.10:8080/SignOn?platform=ps3_ppu&build=51539.16.07.26.1808.v230'
deadline=time.monotonic()+10
while True:
 try:
  req=urllib.request.Request(url,data=b'',method='POST',headers={'Host':'www2.signon.deadorbit.net'})
  with urllib.request.urlopen(req,timeout=2) as response:
   body=response.read();assert response.status==200
   print(json.dumps({'status':response.status,'response_bytes':len(body),'response_sha256':hashlib.sha256(body).hexdigest(),'opaque_values_exported':False}));break
 except OSError:
  if time.monotonic()>=deadline:raise
  time.sleep(.2)
'''
http = json.loads(child(['python3', '-c', http_code]))
immediate = roundtrip('invalid-scope', 'invalid', 5)
pending = roundtrip('pending-no-native', 'activity', 2)
assert immediate['receipts'][-1]['attempt_count'] == 1
assert pending['receipts'][0]['status'] == 'planned' and 'pending_reason' in pending['receipts'][0]
assert pending['receipts'][-1]['attempt_count'] > 1
status = json.loads(child(['python3', '/run/world-clock019/evidence/world-clock019/bundle/tools/rpcs3ctl.py', 'status']))
assert status['processes'] == [] and status['tracked_pid'] is None
REQUEST.rename(REQUEST.with_name('fileproof-last.closed.json'))
receipt = {'passed': True, 'http_bootstrap': http, 'fixture_level': 2, 'owned_name_private_match': True,
           'immediate_first_poll_milliseconds': immediate['receipts'][0]['first_seen_unix_milli'] - immediate['request_published_unix'] * 1000,
           'pending_first_poll_milliseconds': pending['receipts'][0]['first_seen_unix_milli'] - pending['request_published_unix'] * 1000,
           'pending_attempt_count': pending['receipts'][-1]['attempt_count'],
           'binary_sha256': BINARY, 'helper_sha256': HELPER, 'native_status': status,
           'no_emulator_or_field_write': True, 'server_left_running_owned': SERVER}
(ROOT / 'setup/server-preflight019.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
