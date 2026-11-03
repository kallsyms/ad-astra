"""One pre-armed admission, existing guarded field block, and owned teardown."""
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime/evidence')
OUT = ROOT / 'probe/ownerteam-ordinary009'
HOST_ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime')
CLIENT = 'd1-visual-semantics-actors-20261026-client'
SERVER = 'd1-visual-semantics-actors-20261026-server'
DOCKER = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
          '-e', 'PYTHONPATH=/run/evidence/tools:/run/tools', CLIENT]
CONTROL = DOCKER + ['python3', '/run/tools/rpcs3ctl.py']
def preserve_preghost_setup_not_ready(out, ready_code, run=subprocess.run):
    """Retain a neutral healthy no-publication setup after known-complete travel."""
    if (out / 'baseline001').exists() or (out / 'continuous001/ordinary-Ghost.stdout').exists():
        return False
    if (ROOT / 'probe/request.json').exists():
        return False
    fixture = json.loads((out / 'fixture-launcher.json').read_text())
    journal = ROOT / 'probe/receipts.jsonl'
    if hashlib.sha256(journal.read_bytes()).hexdigest() != fixture['private_journal_before_sha256']:
        return False
    # Classify by completed actions and fresh state, not exception text.
    # No partial/uncertain pose write or attempted Ghost is adopted.
    history = out / 'continuous001/commands.json'
    failure = out / 'continuous001/failure.json'
    if not history.exists() or not failure.exists():
        return False
    actions = json.loads(history.read_text())
    failed_phase = json.loads(failure.read_text()).get('phase')
    if failed_phase == 'ordinary-Ghost' or any(row['phase']=='ordinary-Ghost' for row in actions):
        return False
    hops = [row for row in actions if row['phase']=='known-floor-direct-hop']
    if len(hops)!=1 or hops[0]['returncode']!=0 or failed_phase=='known-floor-direct-hop':
        return False
    neutral = run(CONTROL + ['pad', 'set', '--lx', '128', '--ly', '128',
        '--rx', '128', '--ry', '128', '--ttl-ms', '5000'], capture_output=True, text=True, timeout=10)
    if neutral.returncode:
        return False
    target = json.loads((out / 'continuous001/ground-target-confirm.stdout').read_text())
    guest = '/run/evidence/' + str((out / 'early-filter-context.json').relative_to(ROOT))
    addition = """if result.get('ready'):
 from pathlib import Path
 import moon_capture_filter_context as refs
 import read_crota_volume_source as resources
 from rpcs3_sensor_catalog import catalog
 result['filter_sources']=refs.observe(c,json.loads(Path(%r).read_text()),resources.resource)
 entry,=[x for x in catalog(c)['sensors'] if (x['key'],x['variant'],x['index'])==('25211add',4,41)]
 actual=r.read_target(c,entry,0x80d5e3bc)
 expected=%r
 assert actual['sensed_has_live_entity']
 assert all(actual[k]==expected[k] for k in ('entity_handle','entity_address','sensed_generation','position'))
 result['target']=actual
print(json.dumps(result))""" % (guest, target)
    checked = run(DOCKER + ['python3', '-c', ready_code.replace('print(json.dumps(result))', addition)],
        capture_output=True, text=True, timeout=10)
    (out / 'setup-contact-preservation-check.json').write_text(json.dumps(dict(
        neutral_returncode=neutral.returncode, returncode=checked.returncode,
        stdout=checked.stdout, stderr=checked.stderr), indent=2) + '\n')
    if checked.returncode:
        return False
    actual = json.loads(checked.stdout)
    original = json.loads((out / 'continuous001/spawn-owner.stdout').read_text())
    return bool(actual.get('ready') and actual['guardian']==original['guardian'] and
        actual['player']['address']==original['player']['address'] and 'target' in actual)


process = json.loads((OUT / 'process.json').read_text())
identity = (process['pid'], process['start_ticks'])
record = ROOT / 'probe/ownerteam-ordinary009/recording001.json'
assert json.loads(record.read_text())['status']=='recording'
result = {'status': 'starting', 'process': process}
preserve_setup = False
try:
    # Re-entry in the same native/server life and original continuous recorder.
    # Caller has just retained a fresh actual Launch hover; do not repeat the old timing stroke.
    since = datetime.now(timezone.utc).isoformat()
    subprocess.run(CONTROL + ['pad', 'press', 'cross', '--duration', '.12'], check=True)
    deadline = time.monotonic() + 100
    while time.monotonic() < deadline:
        logs = subprocess.run(['docker', 'logs', '--since', since, '--tail', '300', SERVER],
                              capture_output=True, text=True, check=True)
        text = logs.stdout + logs.stderr
        instances = re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-f0-9]+)', text)
        sessions = list(dict.fromkeys(re.findall(r'msg="v2 bap client connected" session_id=(activity-[a-f0-9-]+) role=activity', text)))
        if len(instances) == 1 and len(sessions) == 2:
            break
        if len(instances) > 1 or len(sessions) > 2:
            raise RuntimeError('ambiguous fresh Moon admission')
        time.sleep(.5)
    else:
        raise RuntimeError('fresh admission timed out')
    result.update(instance=instances[0], session=sessions[1])
    (OUT / 'admission-log.txt').write_text(text)
    (OUT / 'admission.json').write_text(json.dumps(result, indent=2) + '\n')
    ready_code = '''import json
import read_moon_capture as r
c=r.PineClient(28012)
assert r.process_identity()==%r
r.verify_peer(28012,%d)
assert c.query_string('uuid')==r.UUID
world=c.read('read32',0x01abc8ac)
current=c.read('read32',world+0x90) if world else None
pose_director,players=c.read_many([('read32',0x01b27fe8),('read32',0x01b28210)])
index,mode=None,None
if pose_director and players:
 index,mode=c.read_many([('read32',pose_director+0x348),('read32',pose_director+0x3d8)])
ready=False
result=dict(ready=False,current=current,pose_director=pose_director,players=players,
            player_index=index,camera_mode=mode)
if current==8 and index==0 and mode==4:
 p,g=r.player_snapshot(c)
 assert r.process_identity()==%r
 r.verify_peer(28012,%d)
 result.update(ready=True,player=p,guardian=g)
print(json.dumps(result))
''' % (identity, identity[0], identity, identity[0])
    # Native camera readiness is independent of the measured field window.
    # The exact ordinary source event's existing expiry bound still refuses a
    # late deployment. No new fixed startup timeout is substituted for readiness.
    ready_pattern = re.compile(r'time=(\S+).*msg="public event deploy" instance=' +
                               re.escape(instances[0]) + r' site=moon_world/1/25211add/pf_event_countdown_dropship\[0\] occurrence=(\d+)')
    operational_deadline = time.monotonic() + 300
    with (OUT / 'native-readiness.jsonl').open('x') as history:
        while True:
            observed = subprocess.run(DOCKER + ['python3', '-c', ready_code], capture_output=True, text=True)
            sample = dict(time=time.time(), returncode=observed.returncode,
                          stdout=observed.stdout, stderr=observed.stderr)
            if observed.returncode == 0:
                sample['native'] = json.loads(observed.stdout)
            history.write(json.dumps(sample) + '\n')
            history.flush()
            os.fsync(history.fileno())
            if observed.returncode:
                raise RuntimeError('native readiness identity/source guard refused; see retained sample')
            value = sample['native']
            if value['ready']:
                break
            source = subprocess.run(['docker', 'logs', '--since', since, '--tail', '300', SERVER],
                                    capture_output=True, text=True, check=True)
            source_text = source.stdout + source.stderr
            if 'msg="v2 bap session closed" session_id=' + sessions[1] in source_text:
                raise RuntimeError('owned ambient session closed before native world readiness')
            deployments = ready_pattern.findall(source_text)
            if len(deployments) > 1 or deployments and int(deployments[0][1]) != 1:
                raise RuntimeError('fresh admission has an unexpected ordinary event occurrence')
            if deployments:
                deployed_at = datetime.fromisoformat(deployments[0][0].replace('Z', '+00:00')).timestamp()
                if time.time() > deployed_at + 38:
                    raise RuntimeError('existing source deployment window expired before native world readiness')
            elif time.monotonic() >= operational_deadline:
                raise RuntimeError('operational startup stalled for 300 s without readiness or deployment; not a field cutoff')
            time.sleep(.25)
    print(json.dumps(dict(stage='native-ready', **result)), flush=True)
    field_command = ['python3', str(ROOT / 'tools/run_moon_ownerteam_continuous009.py'),
                     '--character', '0x200000000ef35ec8', '--pid', str(identity[0]),
                     '--start-ticks', str(identity[1]), '--instance', instances[0],
                     '--session', sessions[1], '--output', str(OUT / 'continuous001')]
    field = subprocess.run(field_command)
    result['ordinary_setup_execution'] = dict(command=field_command, returncode=field.returncode)
    if field.returncode:
        if preserve_preghost_setup_not_ready(OUT, ready_code):
            preserve_setup = True
            result.update(status='healthy_preGhost_setup_preserved_no_publication',
                disposition='Neutral same-owner/source life retained after source-qualified no-action setup condition; no automatic input or Ghost. Actual raw rejection remains retained.')
        else:
            raise RuntimeError('ordinary Ghost setup refused; no terminal continuation')
    else:
        assert not (ROOT / 'probe/request.json').exists()
        continuation_command = ['python3', str(ROOT / 'tools/run_moon_ownerteam_ordinary009.py'),
            '--baseline', str(OUT / 'baseline001/ordinary-binding.json'), '--held-dir', str(OUT / 'held001'),
            '--db', str(HOST_ROOT / 'server/actor-ownerteam009.sqlite'),
            '--trace', str(ROOT / 'server/traces-ownerteam009/decrypted_bap.jsonl'),
            '--instance', instances[0], '--output', str(OUT / 'ownerteam001')]
        ordinary = subprocess.run(continuation_command)
        result['OwnerTeam_execution'] = dict(command=continuation_command,
            returncode=ordinary.returncode, scope='Standalone ordinary event; no private publication or inferred semantic pass.')
        result['status'] = 'closed_after_ordinary_trial'

except BaseException as error:
    result.update(status='failed', error=repr(error))
    raise
finally:
    if preserve_setup:
        (OUT / 'setup-preserved.json').write_text(json.dumps(result, indent=2) + '\n')
        print(json.dumps(dict(stage='setup-preserved', status=result['status'])), flush=True)
    else:
        # The field batch already attempted only permitted immediate cleanup in its
        # own finally path. This path closes the exclusively owned trial promptly.
        cleanup = []
        commands = [CONTROL + ['stop'], ['docker', 'stop', SERVER]]
        for command in commands:
            item = subprocess.run(command, capture_output=True, text=True)
            cleanup.append(dict(command=command, code=item.returncode, stdout=item.stdout, stderr=item.stderr))
        if record.exists() and json.loads(record.read_text())['status'] == 'recording':
            command = ['python3', str(ROOT / 'tools/record_local_docker.py'), 'finish',
                       '--metadata', str(record), '--output', str(ROOT / 'client/ownerteam-ordinary009-original.mp4')]
            item = subprocess.run(command, capture_output=True, text=True)
            cleanup.append(dict(command=command, code=item.returncode, stdout=item.stdout, stderr=item.stderr))
        item = subprocess.run(['docker', 'stop', CLIENT], capture_output=True, text=True)
        cleanup.append(dict(command=['docker', 'stop', CLIENT], code=item.returncode, stdout=item.stdout, stderr=item.stderr))
        result['teardown'] = cleanup
        receipt = json.loads((OUT / 'fixture-launcher.json').read_text())
        for name, expected in receipt['launchers'].items():
            path = HOST_ROOT / name
            assert hashlib.sha256(path.read_bytes()).hexdigest() == expected['after']
            (OUT / (name + '.closed')).write_bytes(path.read_bytes())
            path.write_bytes((OUT / (name + '.baseline')).read_bytes())
            assert hashlib.sha256(path.read_bytes()).hexdigest() == expected['before']
        result['baseline_DB_sha256'] = hashlib.sha256((HOST_ROOT / 'server/server.sqlite').read_bytes()).hexdigest()
        assert result['baseline_DB_sha256'] == '380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab'
        (OUT / 'automatic-closure.json').write_text(json.dumps(result, indent=2) + '\n')
        print(json.dumps(dict(stage='closed', status=result['status'], teardown_codes=[x['code'] for x in cleanup])), flush=True)
