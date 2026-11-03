#!/usr/bin/env python3
"""One prearmed ordinary Moon defense, originals, and owned teardown."""
import json
from pathlib import Path
import re
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/warsat-success1587')
RAM = Path('/run/user/1000/d1-warsat-success1587-234')
OUT = ROOT / 'evidence/window1594'
CLIENT = 'd1-warsat-success1587-client'
SERVER = 'd1-warsat-success1587-server'
D = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
     '-e', 'PYTHONPATH=/run/evidence/tools:/run/tools', CLIENT]
CTL = D + ['python3', '/run/tools/rpcs3ctl.py']


def call(label, argv, timeout=30, required=True):
    began = time.time()
    reply = subprocess.run(argv, capture_output=True, text=True, timeout=timeout)
    (OUT / (label + '.stdout')).write_text(reply.stdout)
    (OUT / (label + '.stderr')).write_text(reply.stderr)
    with (OUT / 'whole-sequence.jsonl').open('a') as stream:
        stream.write(json.dumps(dict(label=label, start=began, end=time.time(), argv=argv,
                                     returncode=reply.returncode)) + '\n')
    if required:
        reply.check_returncode()
    return reply


def main():
    OUT.mkdir(exist_ok=False)
    (OUT / 'native').mkdir()
    recorder = None
    result = {'status': 'starting', 'started_at': time.time(), 'unearned_core_setup': True}
    try:
        status = json.loads(call('owned-start-status', CTL + ['status']).stdout)
        assert len(status['processes']) == 1 and status['pine']['id'] == 'NPUB31202', status
        process = json.loads(call('native-process', D + ['python3', '-c',
            'import json;from rpcs3_assist_probe import process_identity;print(json.dumps(process_identity()))']).stdout)
        result['process'] = process
        spawn = '''import json,subprocess,time
from pathlib import Path
argv=['ffmpeg','-hide_banner','-nostdin','-y','-f','x11grab','-framerate','30','-video_size','1280x720','-i',':99.0','-t','600','-c:v','libx264','-preset','veryfast','-crf','23','-pix_fmt','yuv420p','-an','/run/evidence/client001/warsat1596.mkv']
log=Path('/run/evidence/client001/ffmpeg1596.log').open('x')
p=subprocess.Popen(argv,stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
start=int(Path('/proc/'+str(p.pid)+'/stat').read_text().rsplit(')',1)[1].split()[19])
print(json.dumps(dict(pid=p.pid,start_ticks=start,argv=argv,started_at=time.time())))
'''
        recorder = json.loads(call('recorder-start', D + ['python3', '-c', spawn]).stdout)
        (OUT / 'recording1596.json').write_text(json.dumps(recorder, indent=2))
        stdout = ROOT / 'evidence/server1593/stdout1593.log'
        call('ordinary-hovered-Launch', CTL + ['pad', 'press', 'cross', '--duration', '.12'])
        until = time.monotonic() + 300
        instance = session = None
        ready_code = '''import json
import read_moon_capture as r
c=r.PineClient(28012);expected=%r
assert list(r.process_identity())==expected;r.verify_peer(28012,expected[0]);assert c.query_string('uuid')==r.UUID
director=c.read('read32',0x01abc8ac);current=c.read('read32',director+0x90) if director else None
pose=c.read('read32',0x01b27fe8)
mode=c.read('read32',pose+0x3d8) if pose else None
out=dict(current=current,camera_mode=mode,ready=False)
if current==8 and mode==4:
 p,g=r.player_snapshot(c);out.update(ready=True,guardian=g,player=p)
assert list(r.process_identity())==expected
print(json.dumps(out))
''' % process
        n = 0
        while time.monotonic() < until:
            # This fresh server has only this one Moon selection. A normal
            # selection can allocate its instance before the Launch press.
            text = stdout.read_text(errors='replace')
            instances = list(dict.fromkeys(re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-f0-9]+)', text)))
            sessions = list(dict.fromkeys(re.findall(r'msg="v2 bap client connected" session_id=(activity-[a-f0-9-]+) role=activity', text)))
            if len(instances) > 1:
                raise RuntimeError('ambiguous ordinary Moon admission')
            observed = json.loads(call('native-readiness-%03d' % n, D + ['python3', '-c', ready_code]).stdout)
            n += 1
            if instances and sessions and observed['ready']:
                instance, session = instances[0], sessions[-1]
                break
            time.sleep(1)
        if not instance:
            raise RuntimeError('bounded ordinary Moon readiness expired')
        result.update(instance=instance, session=session, admission_time=time.time())
        (OUT / 'admission1596.json').write_text(json.dumps(result, indent=2))
        call('ordinary-known-entry', ['python3', str(ROOT / 'evidence/tools/P41-entry1594.py'),
             '--character', '0x200000000ef35ec8', '--pid', str(process[0]), '--start-ticks', str(process[1]),
             '--instance', instance, '--session', session, '--output', str(OUT / 'entry')], timeout=180)
        call('ordinary-terminal', ['python3', str(ROOT / 'evidence/tools/P41-terminal1595.py'),
             '--baseline', str(OUT / 'baseline001/ordinary-binding.json'), '--held-dir', str(OUT / 'held001'),
             '--db', str(ROOT / 'server/working1593.sqlite'), '--trace', str(ROOT / 'evidence/server1593/traces/decrypted_bap.jsonl'),
             '--instance', instance, '--output', str(OUT / 'terminal1595')], timeout=450)
        result['status'] = 'ordinary block completed; native/wire/original/reward review required'
    except BaseException as error:
        result.update(status='refused-or-failed', error=repr(error))
        raise
    finally:
        cleanup = []
        # A timed-out subprocess can leave its separate owned refresh process.
        # Stop only the journaled PID with the exact native process start token.
        helpers = OUT / 'terminal1595/controller-journal.jsonl'
        if helpers.exists():
            for line in helpers.read_text().splitlines():
                row = json.loads(line)
                if row['label'] != 'start-owned-refresh' or row['returncode'] != 0:
                    continue
                handle = json.loads(row['stdout'])
                stop_helper = '''import json,os,signal,time
from pathlib import Path
h=%r;p=Path('/proc')/str(h['pid'])
if p.exists():
 fields=(p/'stat').read_text().rsplit(')',1)[1].split();assert int(fields[19])==h['start_ticks']
 if fields[0]!='Z':os.kill(h['pid'],signal.SIGTERM)
 until=time.monotonic()+3
 while p.exists() and (p/'stat').read_text().rsplit(')',1)[1].split()[0]!='Z' and time.monotonic()<until:time.sleep(.05)
 assert not p.exists() or (p/'stat').read_text().rsplit(')',1)[1].split()[0]=='Z'
print(json.dumps(dict(stopped=True)))
''' % handle
                reply = call('final-owned-refresh-stop', D + ['python3', '-c', stop_helper], required=False)
                cleanup.append({'helper_stop_returncode': reply.returncode})
        scale = OUT / 'native/vitality-scale.json'
        if scale.exists() and all(x.get('helper_stop_returncode', 0) == 0 for x in cleanup):
            reply = call('restore-original-player-limits', D + ['python3', '/run/tools/rpcs3_vitality_assist.py',
                '--restore', '/run/evidence/window1594/native/vitality-scale.json',
                '--output', '/run/evidence/window1594/native/original-restored1596.json'], required=False)
            cleanup.append({'restore_returncode': reply.returncode})
        call('final-padclear', CTL + ['pad', 'clear', '--all'], required=False)
        call('final-host-keyup', D + ['xdotool', 'keyup', 'Return', 'Shift_L', 'Control_L', 'Alt_L', 'space'], required=False)
        if recorder:
            stop = '''import os,signal,time,json
from pathlib import Path
h=%r;p=Path('/proc')/str(h['pid'])
if p.exists():
 fields=(p/'stat').read_text().rsplit(')',1)[1].split();assert int(fields[19])==h['start_ticks']
 if fields[0]!='Z':os.kill(h['pid'],signal.SIGINT)
 until=time.monotonic()+10
 while p.exists() and (p/'stat').read_text().rsplit(')',1)[1].split()[0]!='Z' and time.monotonic()<until:time.sleep(.1)
 assert not p.exists() or (p/'stat').read_text().rsplit(')',1)[1].split()[0]=='Z'
print(json.dumps(dict(stopped=True,time=time.time())))
''' % recorder
            call('recorder-stop', D + ['python3', '-c', stop], timeout=15, required=False)
        call('native-stop', CTL + ['stop'], required=False)
        stopped = call('native-status-after-stop', CTL + ['status'], required=False)
        cleanup.append({'native_status': json.loads(stopped.stdout) if stopped.returncode == 0 else stopped.stdout})
        call('server-stop', ['docker', 'stop', '-t', '10', SERVER], required=False)
        call('client-stop', ['docker', 'stop', '-t', '10', CLIENT], required=False)
        inspect = json.loads(call('closed-containers', ['docker', 'inspect', CLIENT, SERVER]).stdout)
        result['closure'] = [{'name': x['Name'], 'state': x['State']} for x in inspect]
        result.update(cleanup=cleanup, finished_at=time.time())
        with sqlite3.connect('file:' + str(ROOT / 'server/working1593.sqlite') + '?mode=ro', uri=True) as source:
            with sqlite3.connect(ROOT / 'server/final1596.sqlite') as target:
                source.backup(target)
        (OUT / 'result1596.json').write_text(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
