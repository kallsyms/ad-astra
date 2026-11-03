"""Prepared Source45 readiness and bounded ordinary typed contrast on the owned client."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import threading
import time

import rpcs3ctl as ctl

ROOT = Path('/run')
PRIVATE = ROOT / 'private'
REQUEST = ROOT / 'server/source-request.json'
JOURNAL = ROOT / 'evidence/server/source-receipts.jsonl'
CHARACTER = 0x2000000021F35EC8
KEY = 0x41D61614


def save(path, value):
    with path.open('x') as out:
        json.dump(value, out, indent=2)
        out.write('\n')


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def control(*arguments):
    result = subprocess.run([sys.executable, '/run/tools/rpcs3ctl.py', *map(str, arguments)],
                            capture_output=True, text=True, timeout=30)
    if result.returncode:
        raise RuntimeError(result.stderr.strip() or result.stdout.strip())
    return result.stdout


class Block:
    def __init__(self, args):
        self.args = args
        self.out = ROOT / 'evidence/client001' / args.label
        self.out.mkdir(exist_ok=False)
        self.reader = load(PRIVATE / 'P39-source-readiness794.py', 'read794')
        self.base = self.reader.load(PRIVATE / 'P12-direct-wrapper-read192.py', self.reader.BASE_SHA, 'base192')
        self.binding = self.reader.load(PRIVATE / 'read_binding001.py', self.reader.BINDING_SHA, 'binding060')
        self.utility = self.reader.load(PRIVATE / 'P36-f5-readiness399.py', self.reader.UTILITY_SHA, 'utility399')
        source_path = PRIVATE / 'P39-source-emitter795.json'
        if hashlib.sha256(source_path.read_bytes()).hexdigest() != self.reader.SOURCE_SHA:
            raise ValueError('source proof changed')
        self.source = json.loads(source_path.read_text())
        self.client = ctl.PineClient(28012)
        self.serial = 0
        self.result = dict(id='P39-source-block800', mode=args.mode, pid=args.pid,
                           start_ticks=args.start_ticks, guardian=args.guardian, started_unix=time.time(),
                           status='started', steps=[], field_writes=0)
        self.recorder = None
        self.original = False
        self.session = ''
        self.listener = None

    def observe(self, label, emitter=False):
        self.serial += 1
        sample = dict(pid=self.args.pid, start_ticks=self.args.start_ticks, observed_unix=time.time(),
                      qualified=False, read_only=True, guest_calls=0, data_writes=0)
        args = argparse.Namespace(pid=self.args.pid, start_ticks=self.args.start_ticks,
            guardian=self.args.guardian, character=CHARACTER, require_emitter=emitter)
        try:
            self.reader.observe(self.client, args, self.base, self.binding, self.utility, self.source, sample)
        except Exception as error:
            sample.update(error_type=type(error).__name__, error=str(error))
        sample['finished_unix'] = time.time()
        path = self.out / f'{label}-{self.serial:02d}.json'
        save(path, sample)
        self.result['steps'].append(dict(kind='read', label=label, path=str(path), qualified=sample['qualified']))
        if not sample['qualified']:
            raise RuntimeError(label + ': ' + sample.get('error', 'unqualified'))
        return sample

    def held_listener(self, sample):
        pose = sample['pose_after']
        if self.listener is None:
            self.listener = pose
        if (sum((a-b)**2 for a,b in zip(pose['position'], self.listener['position'])) > 0.0225
                or sum((a-b)**2 for a,b in zip(pose['forward'], self.listener['forward'])) > 0.0001
                or sum(v*v for v in pose['velocity']) > 0.0025):
            raise RuntimeError('listener pose is not held for the comparison')

    def request(self, action, label, baseline='', field='', value=None):
        body = dict(case_id=self.args.label + '/' + label, action=action, scope='activity',
            domain='sequence', catalog='dark-within', registry=KEY, family=5,
            sensor_name='seq_hive_wave_announce', expected_session_id=self.session,
            baseline_id=self.args.label + '/' + baseline if baseline else '',
            deadline_unix_milli=int(time.time()*1000)+5000)
        if field:
            body.update(field=field, value=value)
        encoded = (json.dumps(body, separators=(',', ':'))+'\n').encode()
        temporary = REQUEST.with_name(REQUEST.name+'.'+label+'.pending')
        with temporary.open('xb') as out:
            out.write(encoded);out.flush();os.fsync(out.fileno())
        os.replace(temporary, REQUEST)
        deadline = time.monotonic()+8
        while time.monotonic() < deadline:
            if JOURNAL.exists():
                for line in JOURNAL.read_text().splitlines():
                    receipt = json.loads(line)
                    if receipt.get('case_id') != body['case_id'] or receipt.get('status') == 'planned':
                        continue
                    save(self.out/(label+'-publication.json'), receipt)
                    if receipt.get('request_sha256') != hashlib.sha256(encoded).hexdigest():
                        raise RuntimeError('request/receipt digest differs')
                    if receipt.get('status') not in ('observed','written'):
                        raise RuntimeError('publication refused/uncertain: '+str(receipt.get('error')))
                    self.result['steps'].append(dict(kind='publication', label=label,
                        action=action, status=receipt['status']))
                    if receipt['status']=='written':self.result['field_writes']+=1
                    return receipt
            time.sleep(.02)
        raise RuntimeError('publication has no final receipt; no resubmission')

    def record(self, label):
        log = self.out/(label+'-ffmpeg.log')
        output = self.out/(label+'.mkv')
        stream = log.open('wb')
        self.recorder = subprocess.Popen(['ffmpeg','-hide_banner','-loglevel','warning','-nostdin',
            '-f','x11grab','-framerate','10','-video_size','1280x720','-i',':99',
            '-f','pulse','-i','d1_source.monitor','-c:v','libx264','-threads','2','-preset','ultrafast',
            '-crf','26','-pix_fmt','yuv420p','-c:a','pcm_s16le',str(output)], stdout=stream,stderr=stream)
        self.result['steps'].append(dict(kind='recording',label=label,path=str(output),started_unix=time.time()))
        time.sleep(.6)
        if self.recorder.poll() is not None:raise RuntimeError('owned audio/video recorder exited before publication')

    def stop_recording(self):
        if self.recorder:
            self.recorder.send_signal(signal.SIGINT)
            try:self.recorder.wait(timeout=10)
            except subprocess.TimeoutExpired:
                self.recorder.kill();self.recorder.wait()
            self.recorder = None

    def wait_emitter(self, label, component, seconds=4):
        until = time.monotonic()+seconds
        polls=[];attempts=0
        try:
            while time.monotonic()<until:
                words=self.client.read_many([('read32',component+0x128),('read32',component+0x12C),('read32',component+0x130)])
                polls.append(dict(unix=time.time(),words=words))
                if len(words)!=3:raise RuntimeError('incomplete fixed controller poll')
                if words[2]>>24==2 and words[1]!=0xFFFFFFFF:
                    attempts+=1
                    try:
                        sample=self.observe(label,True)
                        return sample
                    except RuntimeError:
                        if attempts>=4:raise
                time.sleep(.02)
            raise RuntimeError('bounded window had no qualified full-generation emitter')
        finally:save(self.out/(label+'-polls.json'),polls)

    def natural(self):
        initial=self.observe('initialized104')
        component=initial['controller']['receiver']
        actor=json.loads(control('memory','actor','--physics-component','auto'))
        self.record('natural')
        outcome={}
        def watch():
            try:outcome['sample']=self.wait_emitter('natural-emitter',component,6)
            except Exception as error:outcome['error']=str(error)
        watcher=threading.Thread(target=watch)
        watcher.start()
        # This is the retained measured first-wave floor in already-loaded64.
        # Actual native trigger48 and normal server command supply Source104.
        control('memory','actor','--physics-component','auto','--expect',*actor['position'],
            '--position',-604.8899536132812,-572.0977783203125,51.29785919189453,
            '--expect-angles',*actor['angles'],'--angles',4.71238898038469,0,
            '--output',str(self.out/'known-first-wave-hop.json'))
        control('pad','stick','left','--x',0,'--y',-1,'--duration',.35)
        control('pad','clear','--all')
        watcher.join(timeout=9)
        if watcher.is_alive():raise RuntimeError('bounded natural-emitter watcher did not finish')
        save(self.out/'natural-outcome.json',outcome)
        # Return to the known same-map Ghost-door floor, never an authored guess.
        actor=json.loads(control('memory','actor','--physics-component','auto'))
        control('memory','actor','--physics-component','auto','--expect',*actor['position'],
            '--position',-557.012939453125,-593.7787475585938,39.39433670043945,
            '--expect-angles',*actor['angles'],'--angles',3.6472666263580322,0,
            '--output',str(self.out/'known-ghost-door-return.json'))
        time.sleep(1)
        if 'sample' not in outcome:raise RuntimeError(outcome.get('error','no natural emitter'))
        if outcome['sample']['authority_words'][6:] != [KEY,0x2C000068]:
            raise RuntimeError('natural emitter did not use the actual expected Source104')
        self.result['status']='natural_initialized_source_and_emitter_captured_requires_review'

    def contrast(self):
        prerequisite=json.loads(self.args.natural_result.read_text())
        sample=prerequisite.get('sample',{})
        if (not sample.get('qualified') or not sample.get('emitter')
                or sample.get('pid')!=self.args.pid or sample.get('start_ticks')!=self.args.start_ticks
                or sample.get('authority_words',[])[6:]!=[KEY,0x2C000068]):
            raise RuntimeError('no same-lifetime natural Source104/emitter prerequisite')
        current=self.observe('before-fields')
        self.held_listener(current)
        receipt=self.request('inspect','inspect')
        self.session=receipt['result']['session_id']
        self.request('capture','capture-original','original');self.original=True
        self.request('publish','initial-stop','original','/Marker',255)
        for label,source in [('A104',dict(Registry=KEY,Family=44,Index=104)),
                             ('Bnull',dict(Registry=0x811C9DC5,Family=-1,Index=-1)),
                             ('A2-104',dict(Registry=KEY,Family=44,Index=104))]:
            before=self.observe(label+'-stopped');self.held_listener(before)
            self.request('capture',label+'-before-source',label+'-before-source')
            self.request('publish',label+'-source',label+'-before-source','/Source',source)
            self.request('capture',label+'-before-start',label+'-before-start')
            self.record(label)
            self.request('publish',label+'-start',label+'-before-start','/Marker',0)
            native=self.wait_emitter(label+'-emitter',before['controller']['receiver'])
            self.held_listener(native)
            expected=[source['Registry'],((source['Family']&255)<<24)|(source['Index']&65535)]
            if native['authority_words'][6:]!=expected:raise RuntimeError('phase native Source differs')
            control('screenshot',str(self.out/(label+'.png')),'--full-screen')
            time.sleep(6)
            self.stop_recording()
            self.request('capture',label+'-before-stop',label+'-before-stop')
            self.request('publish',label+'-stop',label+'-before-stop','/Marker',255)
        self.result['status']='three_source_windows_captured_requires_audio_and_position_review'

    def run(self):
        try:
            if self.args.mode=='baseline':self.observe('initialized104');self.result['status']='baseline_captured'
            elif self.args.mode=='natural':self.natural()
            else:self.contrast()
        except Exception as error:
            self.result.update(status='refused_or_incomplete',error_type=type(error).__name__,error=str(error))
        finally:
            self.stop_recording()
            if self.original:
                try:
                    self.observe('before-original-restore')
                    self.result['restore']=self.request('restore','restore-original','original')
                    self.observe('after-original-restore')
                except Exception as error:self.result['restore_error']=str(error)
            self.result['finished_unix']=time.time()
            save(self.out/'block800.json',self.result)
        return 0 if self.result['status']!='refused_or_incomplete' and 'restore_error' not in self.result else 2


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode',choices=['baseline','natural','contrast'])
    parser.add_argument('--pid',type=int,required=True)
    parser.add_argument('--start-ticks',type=int,required=True)
    parser.add_argument('--guardian',type=lambda value:int(value,0),required=True)
    parser.add_argument('--label',required=True)
    parser.add_argument('--natural-result',type=Path)
    args=parser.parse_args()
    if (not args.label.replace('-','').isalnum() or args.pid<=0 or args.start_ticks<=0
            or args.guardian in (0,0xFFFFFFFF) or args.mode=='contrast' and args.natural_result is None):
        raise ValueError('explicit qualified lifetime and one unique label required')
    return Block(args).run()


if __name__=='__main__':raise SystemExit(main())
