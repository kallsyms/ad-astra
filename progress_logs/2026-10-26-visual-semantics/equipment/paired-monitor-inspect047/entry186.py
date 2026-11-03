"""One normal paired Moon entry; only measured floor hops and ordinary input.

The read-only046 helper supplies masks. This caller never writes a sensor,
event latch, timer, progress, enemy, or reward. An uncertain command is not retried.
"""
import argparse
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime
import hashlib
import json
import math
from pathlib import Path
import re
import sqlite3
import socket
from bounded_shutdown186 import close_owned
import subprocess
import threading
import time

RAM = None
ROOT = None
CONTROL = '/run/tools/rpcs3ctl.py'
ELF = '/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'
ELF_SHA = '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
BINARY_SHA = '5eb4ac8f80b82e279d2d2a187e3dda209e0864a7ca88f1bbbfbbc78be4689ca0'
CHARACTERS = {
    'leader': dict(character=0x2000000021F35EC8, other=0x2000000031F35EC8),
    'follower': dict(character=0x2000000031F35EC8, other=0x2000000021F35EC8),
}
CLIENTS = {}
RUNTIME = None
PREFLIGHT = None
FLOOR = [-296.5524597167969, -351.0046691894531, -0.8623203635215759]
INSIDE = [-296.6849060058594, -352.5979309082031]
GROUND = [-297.29290771484375, -359.6213073730469, -0.5]


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def corridor(position):
    start = [-296.38336181640625, -348.9523620605469]
    end = [-296.76953125, -353.63458251953125]
    delta = [end[i] - start[i] for i in range(2)]
    relative = [position[i] - start[i] for i in range(2)]
    along = sum(relative[i] * delta[i] for i in range(2)) / sum(v*v for v in delta)
    lateral = math.hypot(*(relative[i] - along*delta[i] for i in range(2)))
    require(-.04 <= along <= 1.04 and lateral <= .35 and -1.1 <= position[2] <= -.55,
            'ordinary movement left the previously measured corridor')


class Window:
    def __init__(self, label):
        require(re.fullmatch(r'[a-zA-Z0-9-]+', label), 'bounded new window label required')
        self.label = label
        self.directory = RAM / ('window-' + label)
        self.directory.mkdir(exist_ok=False)
        self.guest = '/run/evidence/window-' + label
        self.sequence = 0
        self.lock = threading.Lock()
        self.spawn = {}
        self.first_refusal = None
        self.abort = threading.Event()
        for who in CLIENTS:
            (RAM / who / 'evidence' / ('window-' + label)).mkdir(exist_ok=False)

    def fail(self):
        with self.lock:
            if self.first_refusal is None:
                self.first_refusal = time.monotonic()
        self.abort.set()

    def run_guarded(self, function, *arguments):
        try:
            return function(*arguments)
        except BaseException:
            self.fail()
            raise

    def command(self, who, label, command, allowed_failure=False, cleanup=False):
        with self.lock:
            self.sequence += 1
            name = '%03d-%s-%s' % (self.sequence, who or 'host', label)
        require(cleanup or not self.abort.is_set(), 'another required guard already refused')
        began = time.time()
        prefix = ['docker', 'exec', CLIENTS[who]['cid']] if who else []
        try:
            result = subprocess.run(prefix + command, capture_output=True, text=True, timeout=8)
        except subprocess.TimeoutExpired as error:
            self.fail()
            (self.directory/(name+'.timeout.json')).write_text(json.dumps(dict(
                command=prefix+command,error=repr(error),uncertain_action_not_retried=True),indent=2))
            raise
        (self.directory / (name + '.stdout')).write_text(result.stdout)
        (self.directory / (name + '.stderr')).write_text(result.stderr)
        with self.lock:
            record = json.dumps(dict(name=name, command=prefix+command,
                began=began, ended=time.time(), exit_code=result.returncode))+'\n'
            for path in (self.directory/'commands.jsonl', ROOT/'setup'/('entry186-'+self.label+'.jsonl')):
                with path.open('a') as stream:
                    stream.write(record)
        if result.returncode != 0 and not allowed_failure:
            self.fail()
            raise RuntimeError(name + ' refused; immediate owned shutdown follows')
        return result

    def guard(self, who, label, baseline=True):
        row = CLIENTS[who]
        path = self.guest + '/' + label + '.json'
        command = ['python3', '/run/helpers/guard_player186.py', '--pid', str(row['pid']),
                   '--start', str(row['start']), '--character', hex(row['character']),
                   '--other-character', hex(row['other']), '--output', path]
        if baseline and who in self.spawn:
            command += ['--expect', self.guest + '/spawn.json']
        self.command(who, label, command)
        return json.loads((RAM / who / path.removeprefix('/run/')).read_text())

    def flow(self, who, label, steps):
        path = self.guest + '/' + label + '.yml'
        host = RAM / who / path.removeprefix('/run/')
        host.write_text(json.dumps(dict(defaults=dict(pad_neutral_ttl_ms=60000), steps=steps)))
        return self.command(who, label, ['bash', '-c',
            'ulimit -s 65536 || exit; exec python3 /run/tools/rpcs3ctl.py "$@"', 'rpcs3ctl',
            'flow', path, '--full-screen', '--output-dir', self.guest + '/' + label + '-flow'])

    def move(self, who, label, target, pulses=2):
        for index in range(pulses):
            current = self.guard(who, label+'-before-%d' % index)
            corridor(current['player']['position'])
            x, y = current['player']['position'][:2]
            dx, dy = target[0]-x, target[1]-y
            distance = math.hypot(dx, dy)
            if distance < .20:
                return current
            yaw = current['player']['angles'][0]
            forward = dx*math.cos(yaw)+dy*math.sin(yaw)
            right = dx*math.sin(yaw)-dy*math.cos(yaw)
            magnitude = min(.65, max(.3, distance/2))
            self.flow(who, label+'-pulse-%d' % index, [dict(stick=dict(
                stick='left', x=magnitude*right/distance, y=-magnitude*forward/distance,
                duration=.4, preconnect=.5)), dict(wait=.12)])
            current = self.guard(who, label+'-after-%d' % index)
            corridor(current['player']['position'])
        return current

    def monitor(self, who, label, baseline=None, setup=False):
        row = CLIENTS[who]
        path = self.guest + '/' + label + '.json'
        command = ['python3', '/run/monitor/read_monitor185.py', '--tools', '/run/tools',
            '--pid', str(row['pid']), '--start-ticks', str(row['start']), '--character', hex(row['character']),
            '--other-character', hex(row['other']), '--image-elf', ELF,
            '--image-sha256', ELF_SHA, '--output', path]
        if baseline:
            command += ['--expect', baseline]
        self.command(who, label, command, allowed_failure=setup)
        output = json.loads((RAM / who / path.removeprefix('/run/')).read_text())
        if setup:
            attempts = output.get('attempts', [])
            require(attempts and attempts[-1].get('source_mode', {}).get('alternate') is False,
                    'exact native context capability was not qualified')
            if not output['qualified']:
                require(attempts[-1].get('refusal', {}).get('reason') in (
                    'Monitor received Filter is not exact F33:222',
                    'exact source object is absent or lacks a live generation'),
                    'early read has a different source/ownership refusal')
        return output

    def clock(self, who, current):
        first, last = self.spawn[who]['clock'], current['clock']
        require(all(first[k] == last[k] for k in ('pointer', 'hz', 'scale')), 'scene clock changed')
        wall = last['midpoint'] - first['midpoint']
        ticks = (last['tick'] - first['tick']) & 0xFFFFFFFF
        require(wall > 0 and ticks < 0x80000000, 'scene clock interval invalid')
        rate = ticks / first['hz'] / wall
        (self.directory / (who+'-clock.json')).write_text(json.dumps(dict(
            first=first, last=last, wall=wall, ticks=ticks, rate=rate), indent=2))
        require(rate >= .90, 'scene clock below existing ordinary timing requirement')

    def await_world(self):
        """No input while ordinary launch loads. Bind only its real group receipt."""
        until = time.time()+180
        cameras_pending = None
        while time.time() < until:
            currents = []
            camera_ready = []
            for who, row in CLIENTS.items():
                code = '''import json,sys
sys.path.insert(0,'/run/tools')
from rpcs3_assist_probe import process_identity
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient
from rpcs3_memory import pose_snapshot
assert process_identity()==(%d,%d)
verify_peer(28012,%d)
c=PineClient(28012)
assert c.query_string('uuid')=='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
assert c.status()['status']=='running'
p=c.read('read32',0x01abc8ac)
current=c.read('read32',p+0x90) if 0x10000<=p<0x70000000-0x94 and p%%4==0 else None
camera=pose_snapshot(c) if current==8 else None
assert process_identity()==(%d,%d)
print(json.dumps(dict(current=current,process=[%d,%d],camera=camera)))
''' % (row['pid'],row['start'],row['pid'],row['pid'],row['start'],row['pid'],row['start'])
                sample = json.loads(self.command(who,'await-current-'+str(self.sequence),
                    ['python3','-c',code]).stdout)
                currents.append(sample['current'])
                camera=sample['camera']
                camera_ready.append(camera is not None and camera['camera_mode']==4
                                    and camera['player_index']==0)
            if currents == [8,8]:
                # Current precedes player camera creation in actual176. This
                # bounded loading precondition is not a qualified entity read.
                # Stop within30s if it never reaches the known first-person
                # form; never spend this interval researching source in-world.
                if not all(camera_ready):
                    if cameras_pending is None:
                        cameras_pending=time.monotonic()
                    if time.monotonic()-cameras_pending>=10:
                        self.first_refusal=cameras_pending
                        raise RuntimeError('both Current8 cameras did not settle within10s')
                    time.sleep(.2)
                    continue
                text = SERVER_LOG.read_text()
                matches = re.findall(r'msg="mission fireteam peers reserved" instance_id=(\S+) session=\S+ participants=(\d+)',text)
                # This log counts the reservation identities, not the native
                # effective-player mask. Both real eligible rows are mandatory
                # in the independent guard/046 read, regardless of this count.
                candidates = {key for key,count in matches if 1 <= int(count) <= 2}
                with sqlite3.connect('file:'+str(ROOT/'server/working.sqlite')+'?mode=ro',uri=True) as db:
                    selected = []
                    for key in candidates:
                        value = db.execute('select state_json from game_instances where id=?',(key,)).fetchone()
                        if value:
                            state = json.loads(value[0])
                            if (state.get('activity')=='moon-patrol' and state.get('activity_hash')==1234230734
                                and state.get('owner')=='pair-leader/pair-leader:generated-destination:titan-light8'):
                                selected.append(key)
                require(len(selected)==1,'exact current paired Moon admission receipt is missing/ambiguous')
                (self.directory/'actual-instance.json').write_text(json.dumps(dict(
                    instance=selected[0],currents=currents,time=time.time()),indent=2))
                return selected[0]
            time.sleep(2)
        raise RuntimeError('ordinary paired Current8 did not arrive in180s')

    def preflight_deployment(self):
        require(hashlib.sha256(SERVER_BINARY.read_bytes()).hexdigest() == BINARY_SHA,
                'normal127 binary differs')
        for who, row in CLIENTS.items():
            inspect = json.loads(self.command(None, who+'-inspect',
                ['docker', 'inspect', CLIENTS[who]['cid']]).stdout)[0]
            require(inspect['Id'] == row['cid'] and inspect['State']['Running'] and
                inspect['NetworkSettings']['Networks'][NETWORK]['IPAddress'] == row['ip'],
                'actual running namespace/address differs')
        server=RUNTIME['server']
        inspected=json.loads(self.command(None,'server-inspect',
            ['docker','inspect',server['cid']]).stdout)[0]
        require(inspected['Id']==server['cid'] and inspected['State']['Running'] and
            inspected['NetworkSettings']['Networks'][NETWORK]['IPAddress']==server['ip'],
            'actual running server namespace differs')
        raw=self.command(None,'actual-server-argv',
            ['docker','exec',server['cid'],'cat','/proc/1/cmdline']).stdout
        require(hashlib.sha256(raw.encode()).hexdigest()==PREFLIGHT['server_argv_sha256'],
                'actual serving argv differs from this deployment preflight')
        argv=raw.rstrip('\0').split('\0')
        require('-insecure-local-auth' in argv and '-shared-tower' in argv
                and '-local-account-bindings' in argv, 'required normal paired serve flags absent')
        binding=argv[argv.index('-local-account-bindings')+1]
        raw=self.command(None,'actual-account-bindings',
            ['docker','exec',server['cid'],'cat',binding]).stdout
        require(hashlib.sha256(raw.encode()).hexdigest()==PREFLIGHT['bindings_sha256'],
                'actual IP/account mapping differs from deployment preflight')

    def entry(self, instance):
        self.preflight_deployment()
        for who, row in CLIENTS.items():
            # No source-research grace or repeated setup after a required
            # guard refusal. The caller closes its frozen owned CIDs below.
            self.spawn[who] = self.guard(who, 'spawn', baseline=False)
            discovery = json.loads(self.command(who, 'physics-discovery',
                ['python3', CONTROL, 'memory', 'actor', '--physics-component', 'auto']).stdout)
            require(discovery['physics']['owner'] == self.spawn[who]['identity']['guardian'],
                    'physics discovery owner differs')
            self.monitor(who, 'early-read-only-context', setup=True)
            self.command(who, 'vitality-inspect', ['python3', '/run/tools/rpcs3_vitality_assist.py',
                '--output', self.guest+'/vitality-inspect.json'])
            self.command(who, 'vitality-scale', ['python3', '/run/tools/rpcs3_vitality_assist.py',
                '--scale', '100', '--output', self.guest+'/vitality-scale.json'])
        pattern = re.compile(r'time=(\S+).*msg="public event deploy" instance=' + re.escape(instance) +
            r' site=moon_world/1/25211add/pf_event_countdown_dropship\[0\] occurrence=(\d+)')
        until, deployed = time.time()+120, None
        while time.time() < until:
            matches = pattern.findall(SERVER_LOG.read_text())
            if matches:
                require(len(matches) == 1 and int(matches[0][1]) > 0, 'ambiguous occurrence')
                deployed = datetime.fromisoformat(matches[0][0].replace('Z', '+00:00')).timestamp()
                break
            # Real digital and analog input, not a timer or sensor write.
            for who in CLIENTS:
                self.flow(who, 'active-%d' % self.sequence, [dict(press=dict(button='cross',
                    duration=.15, preconnect=.5)), dict(stick=dict(stick='left', x=.65, y=0,
                    duration=.8)), dict(stick=dict(stick='left', x=-.65, y=0, duration=.8))])
        require(deployed is not None and time.time() <= deployed+38, 'ordinary deployment absent/late')
        time.sleep(max(0, deployed+33-time.time()))
        target_command = ['python3', '/run/tools/rpcs3_interaction_target.py', '--key', '25211add',
                          '--index', '41', '--expected-config', '0x80d5e3bc', '--pid', str(CLIENTS['leader']['pid'])]
        first = None
        for index in range(5):
            require(time.time() <= deployed+38, 'grounding budget elapsed')
            result = self.command('leader', 'ground-%d' % index, target_command, allowed_failure=True)
            if result.returncode == 0:
                first = json.loads(result.stdout)
                break
            require('interaction has no entity' in result.stderr, 'different source/owner refusal')
            time.sleep(1)
        require(first is not None, 'source has no grounded entity')
        time.sleep(1)
        second = json.loads(self.command('leader', 'ground-confirm', target_command).stdout)
        for value in (first, second):
            require(value['sensed_has_live_entity'] and all(abs(a-b) <= .0001
                for a,b in zip(value['position'], GROUND)), 'actual source is not at measured floor')
        require(all(first[k] == second[k] for k in
            ('entity_handle', 'entity_address', 'sensed_generation', 'position')), 'source lifetime changed')
        require(time.time() <= deployed+40, 'insufficient ordinary entry margin')
        def hop(who):
            current = self.guard(who, 'pre-hop')
            player = current['player']
            self.command(who, 'known-floor-hop', ['python3', CONTROL, 'memory', 'actor',
                '--address', hex(player['address']), '--physics-component', 'auto',
                '--expect', *map(str, player['position']), '--expect-angles', *map(str, player['angles']),
                '--position', *map(str,FLOOR), '--angles', '4.630000114440918', '0',
                '--output', self.guest+'/known-floor-hop.json'])
        with ThreadPoolExecutor(max_workers=2) as pool:
            futures = [pool.submit(self.run_guarded,hop,who) for who in CLIENTS]
            for future in futures:
                future.result()
        # Ordinary separation stays on the already measured corridor.
        with ThreadPoolExecutor(max_workers=2) as pool:
            futures = [pool.submit(self.run_guarded,self.move, 'follower', 'outside-separation',
                       [-296.38336181640625, -348.9523620605469]),
                       pool.submit(self.run_guarded,self.move, 'leader', 'ordinary-contact', INSIDE)]
            for future in futures:
                future.result()
        for who in CLIENTS:
            self.clock(who, self.guard(who, 'pre-Ghost'))
        prompt = self.guest+'/prompt-original.png'
        self.command('leader', 'prompt', ['python3', CONTROL, 'screenshot', prompt, '--full-screen'])
        from PIL import Image
        original = RAM/'leader'/prompt.removeprefix('/run/')
        derived = self.directory/'prompt-derived.png'
        Image.open(original).crop((595,527,780,567)).resize((740,160)).save(derived)
        text = self.command(None, 'prompt-OCR', ['tesseract', str(derived), 'stdout', '--psm', '7']).stdout
        require(re.search(r'\b[bdp]eploy\s*ghost\b', text, re.I), 'visible ordinary Ghost prompt absent')
        require(time.time() <= deployed+45, 'fewer than15s remain for ordinary Ghost')
        self.flow('leader', 'ordinary-Ghost-once', [dict(press=dict(button='square', duration=2,
            preconnect=.5)), dict(wait=1), dict(screenshot=self.guest+'/after-Ghost.png')])
        self.monitor('leader', 'after-Ghost')
        (self.directory/'entry-complete.json').write_text(json.dumps(dict(instance=instance,
            deployed=deployed, finished=time.time(), limit='Masks/wire/UI remain independently reviewed.'),indent=2))

    def measure(self, entry_label):
        # Reuse only this actual entry's frozen player/clock guards; no fresh
        # owner is silently substituted after death or a loading transition.
        for who in CLIENTS:
            original = RAM/who/'evidence'/('window-'+entry_label)/'spawn.json'
            self.spawn[who] = json.loads(original.read_text())
            (RAM/who/self.guest.removeprefix('/run/')/'spawn.json').write_bytes(original.read_bytes())
        videos, logs = [], []
        baseline = None
        try:
            for who in CLIENTS:
                self.guard(who, 'measure-ready')
                log = (self.directory/(who+'-video.log')).open('x')
                logs.append(log)
                videos.append(subprocess.Popen(['docker','exec',CLIENTS[who]['cid'],
                    'ffmpeg','-nostdin','-n','-f','x11grab','-framerate','10','-video_size','1280x720',
                    '-i',':99','-t','80','-c:v','libx264','-preset','ultrafast','-crf','25',
                    '-pix_fmt','yuv420p',self.guest+'/continuous.mp4'],stdout=log,stderr=subprocess.STDOUT))
            phases = [
                ('A0', 'leader', FLOOR[:2], (False,False,0)),
                ('B1', 'leader', INSIDE, (True,False,1)),
                ('C1', 'follower', [-296.75,-353.35], (True,True,2)),
                ('B2', 'follower', [-296.38336181640625,-348.9523620605469], (True,False,1)),
                ('A2', 'leader', FLOOR[:2], (False,False,0)),
            ]
            for phase, who, target, expected in phases:
                require(all(video.poll() is None for video in videos), 'original recorder exited')
                for member in CLIENTS:
                    self.guard(member, phase+'-identity')
                self.move(who, phase+'-ordinary', target, pulses=4)
                time.sleep(.20)
                output = self.monitor('leader', phase+'-mask', baseline)
                actual = output['result']['predicted']
                require((actual['AnyMatched'],actual['AllMatched'],actual['MatchedCount']) == expected,
                        phase+' actual source/mask tuple differs; no dependent movement')
                if baseline is None:
                    baseline = self.guest+'/'+phase+'-mask.json'
                for member in CLIENTS:
                    self.command(member, phase+'-original', ['python3',CONTROL,'screenshot',
                        self.guest+'/'+phase+'-original.png','--full-screen'])
            (self.directory/'measured.json').write_text(json.dumps(dict(finished=time.time(),
                limit='Read-only masks and ordinary movement only. Whole fresh C06/UI/consumer review pending.'),indent=2))
        finally:
            for who, video in zip(CLIENTS, videos):
                if video.poll() is None:
                    stop = '''import glob,json,os,signal
target=%r
found=[]
for path in glob.glob('/proc/[0-9]*/cmdline'):
 try:
  raw=open(path,'rb').read();words=raw.split(b'\\0')
  if words and os.path.basename(words[0].decode())=='ffmpeg' and target.encode() in words:
   pid=int(path.split('/')[2]);start=open('/proc/%%d/stat'%%pid).read().rsplit(')',1)[1].split()[19]
   found.append((pid,start,raw))
 except (FileNotFoundError,ProcessLookupError):pass
assert len(found)<=1
for pid,start,raw in found:
 assert open('/proc/%%d/cmdline'%%pid,'rb').read()==raw
 assert open('/proc/%%d/stat'%%pid).read().rsplit(')',1)[1].split()[19]==start
 os.kill(pid,signal.SIGINT)
print(json.dumps(dict(stopped=[dict(pid=p,start=s) for p,s,r in found])))
''' % (self.guest+'/continuous.mp4')
                    self.command(who, 'stop-owned-recorder', ['python3','-c',stop],cleanup=True)
                    video.wait(timeout=8)
            for log in logs:
                log.close()



def configure_runtime(runtime):
    """Only a newly frozen actual deployment may supply future CID/IP/PID data.

    The original184 values are deliberately not accepted as silent defaults.
    Normal argv/account/bootstrap preflight remains a separate required receipt.
    """
    global ROOT, RAM, CLIENTS, NETWORK, SERVER_LOG, SERVER_BINARY, RUNTIME, PREFLIGHT
    require(runtime.get('kind')=='monitor046-owned-deployment', 'exact runtime schema required')
    require(socket.gethostname().split('.')[0]==runtime['host'], 'actual host differs')
    require(set(runtime['clients'])=={'leader','follower'}, 'exact two clients required')
    for who,row in runtime['clients'].items():
        require(re.fullmatch(r'[0-9a-f]{64}',row['cid']) and row['pid']>0 and row['start']>0,
                'full owned CID and actual PID/start are required')
        require(row['character']==CHARACTERS[who]['character'] and row['other']==CHARACTERS[who]['other'],
                'actual selected character contract differs')
    require(len({x['cid'] for x in runtime['clients'].values()})==2
            and len({x['ip'] for x in runtime['clients'].values()})==2, 'clients are not distinct')
    require(re.fullmatch(r'[0-9a-f]{64}',runtime['server']['cid'])
            and runtime['server']['cid'] not in {x['cid'] for x in runtime['clients'].values()},
            'server must have its own full frozen CID')
    preflight=Path(runtime['preflight']['path'])
    require(hashlib.sha256(preflight.read_bytes()).hexdigest()==runtime['preflight']['sha256'],
            'actual argv/account/namespace preflight receipt differs')
    proof=json.loads(preflight.read_text())
    require(proof.get('status')=='PASS' and proof.get('runtime_clients')==runtime['clients']
            and proof.get('server_cid')==runtime['server']['cid'],
            'preflight does not cover this exact CID/IP/account deployment')
    ROOT=Path(runtime['root']);RAM=Path(runtime['ram'])
    CLIENTS=runtime['clients'];NETWORK=runtime['network']
    SERVER_LOG=Path(runtime['server']['log']);SERVER_BINARY=Path(runtime['server']['binary'])
    RUNTIME=runtime;PREFLIGHT=proof


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--runtime', type=Path, required=True)
    parser.add_argument('--label', required=True)
    parser.add_argument('--instance')
    parser.add_argument('--entry-label')
    parser.add_argument('--await-launch', action='store_true')
    args = parser.parse_args()
    runtime = json.loads(args.runtime.read_text())
    configure_runtime(runtime)
    window = None
    try:
        window = Window(args.label)
        window.preflight_deployment()
        require(sum(map(bool,(args.instance,args.entry_label,args.await_launch)))==1,
                'exactly one actual entry instance, awaiting launch, or prior entry label required')
        if args.instance or args.await_launch:
            window.entry(args.instance or window.await_world())
        else:
            window.measure(args.entry_label)
    except BaseException as error:
        first = window.first_refusal if window is not None else None
        first = first if first is not None else time.monotonic()
        refusal = dict(error=repr(error),time=time.time(),
            limit='No source research or field retry before immediate exact-owned shutdown.')
        if window is not None:
            try:
                (window.directory/'refused.json').write_text(json.dumps(refusal,indent=2))
            except OSError as record_error:
                # An exhausted evidence filesystem cannot prevent cleanup.
                refusal['record_error']=repr(record_error)
        try:
            outcome = close_owned(runtime, first)
        except BaseException as cleanup_error:
            outcome = dict(closed=False,closed_within30s=False,
                error=repr(cleanup_error),elapsed_since_first_refusal=time.monotonic()-first,
                limit='Cleanup refused or missed its budget; no closed-state pass is inferred.')
        path = ROOT/'setup'/('automatic-close186-'+str(time.time_ns())+'.json')
        path.write_text(json.dumps(dict(refusal=refusal,shutdown=outcome),indent=2)+'\n')
        require(outcome['closed_within30s'], 'owned close missed its30-second target; see actual receipt')
        raise


if __name__ == '__main__':
    main()
