"""One finite Team040 activation comparison; no launch/navigation or native writes."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

PREFIX='ENV-CINEMATIC-TEAM040-'
SOURCE='7aa2b327e61d6816e26f3bf7066af7ae6096e5b6edb2b39fc847d32ac2015388'
BINARY='fce6bc3742372fb88598edbebe2121e28409a42d6512dd4ea88ef6b491eb8c09'


def save(path,value):
    with path.open('x') as stream:
        json.dump(value,stream,indent=2)
        stream.write('\n')


class Block:
    def __init__(self,args):
        self.args=args
        self.root=args.root
        self.deadline=time.monotonic()+60
        self.env={**os.environ,**json.loads(args.runtime_env.read_text())}
        if self.env.get('RPCS3_RUNTIME_LOG')!='/run/client/rpcs3/RPCS3.log':
            raise RuntimeError('exact shared runtime log environment required')
        self.fixture=json.loads(args.offline_fixture.read_text()) if args.offline_fixture else None
        self.used=[]
        self.written=[]
        self.uncertain=False
        self.activation=None

    def bound(self,margin=0):
        remaining=self.deadline-time.monotonic()
        if remaining<=margin:raise TimeoutError('original60s block exhausted; no deadline extension')
        return remaining

    def log(self,value):
        with (self.root/'commands.jsonl').open('a') as stream:
            stream.write(json.dumps(dict(monotonic=time.monotonic(),unix=time.time(),**value))+'\n')

    def run(self,command,timeout=8):
        self.bound()
        result=subprocess.run(command,env=self.env,capture_output=True,text=True,timeout=min(timeout,self.bound()))
        if result.returncode:raise RuntimeError('child failed: '+result.stderr[-1800:])
        return result

    def publish(self,action):
        self.bound(8 if action!='cleanup' else 0)
        if action=='inspect' and self.args.observed_inspection_root:
            prior=self.args.observed_inspection_root
            outcome=json.loads((prior/'block-result040.json').read_text())
            if outcome['issued']!=['inspect'] or outcome['acknowledged_writes'] or outcome['uncertain'] or bool(outcome['offline_only'])!=bool(self.fixture):
                raise RuntimeError('prior block is not an exact known zero-mutator refusal')
            request=json.loads((prior/'requests/inspect.json').read_text())
            blob=(json.dumps(request,sort_keys=True)+'\n').encode()
            digest=hashlib.sha256(blob).hexdigest()
            receipt=json.loads((prior/'inspect-receipt.json').read_text())
            if (request.get('case_id'),request.get('action'),request.get('domain'),request.get('expected_session_id'))!=(PREFIX+'inspect','inspect','hero_return_team040',self.args.session_id):
                raise RuntimeError('original inspection request binding differs')
            if (receipt.get('case_id'),receipt.get('status'),receipt.get('request_sha256'),receipt.get('source_digest'),receipt.get('binary_sha256'))!=(PREFIX+'inspect','observed',digest,SOURCE,BINARY) or not isinstance(receipt.get('result',{}).get('baseline'),dict):
                raise RuntimeError('original observed receipt provenance differs')
            if self.args.request.read_bytes()!=blob:
                raise RuntimeError('private request changed after original inspection')
            self.used.append('inspect')
            self.activation=receipt['result']['baseline']['Unknown00']
            save(self.root/'reused-inspect-receipt.json',receipt)
            self.log(dict(event='observed_inspection_reused_without_reissue',sha256=digest,prior=str(prior)))
            return receipt
        if self.uncertain or action in self.used:raise RuntimeError('unknown publication/replay refused')
        request=dict(case_id=PREFIX+action,action=action,scope='activity',domain='hero_return_team040',
                     expected_session_id=self.args.session_id,catalog='heroes-return',registry=0x5C6751F4,family=6,
                     sensor_name='cine_123a_end_phase.cine_123a_end._cinematic',baseline_id='ENV-CINEMATIC-TEAM040',
                     deadline_unix_milli=int(time.time()*1000)+int(min(12,self.bound())*1000))
        blob=(json.dumps(request,sort_keys=True)+'\n').encode()
        digest=hashlib.sha256(blob).hexdigest()
        offset=self.args.journal.stat().st_size
        save(self.root/'requests'/(action+'.json'),request)
        temporary=self.args.request.with_name(self.args.request.name+'.'+action+'.new')
        self.log(dict(event='request_planned',action=action,sha256=digest))
        started=time.monotonic()
        with temporary.open('xb') as stream:
            stream.write(blob)
            stream.flush()
            os.fsync(stream.fileno())
        temporary.replace(self.args.request)
        self.used.append(action)
        self.log(dict(event='request_published',action=action,sha256=digest,publication_seconds=time.monotonic()-started))
        if self.fixture:
            key={'inspect':'A','control':'control','release':'B','cleanup':'cleanup'}[action]
            state=self.fixture['writer'][key]
            result=dict(baseline=state) if action=='inspect' else dict(committed=state)
            status='observed' if action=='inspect' else 'written'
            if self.fixture.get('uncertain_release') and action=='release':status='publication_error_state_may_be_uncertain'
            receipt=dict(case_id=request['case_id'],request_sha256=digest,source_digest=SOURCE,binary_sha256=BINARY,
                         status=status,result=result)
            with self.args.journal.open('a') as stream:stream.write(json.dumps(receipt)+'\n')
        receipt_deadline=min(self.deadline,time.monotonic()+8)
        while time.monotonic()<receipt_deadline:
            with self.args.journal.open() as stream:
                stream.seek(offset)
                suffix=stream.read()
            for line in suffix.splitlines():
                try:receipt=json.loads(line)
                except json.JSONDecodeError:continue
                if receipt.get('case_id')!=request['case_id'] or receipt.get('status')=='planned':continue
                save(self.root/(action+'-receipt.json'),receipt)
                if receipt.get('request_sha256')!=digest or receipt.get('source_digest')!=SOURCE or receipt.get('binary_sha256')!=BINARY:
                    self.uncertain=True
                    raise RuntimeError('receipt request/source/binary differs; no compensation')
                expected='observed' if action=='inspect' else 'written'
                if receipt.get('status')!=expected or not isinstance(receipt.get('result'),dict):
                    self.uncertain=action!='inspect'
                    raise RuntimeError('publication refused or uncertain: '+str(receipt.get('error',receipt.get('status'))))
                if action!='inspect':self.written.append(action)
                movie=receipt['result']['baseline' if action=='inspect' else 'committed']
                self.activation=movie['Unknown00']
                return receipt
            time.sleep(.04)
        self.uncertain=action!='inspect'
        raise TimeoutError('no final receipt; no replay or compensating write')

    def native(self,stage,label=None):
        name=label or stage
        output=self.root/'native'/(name+'.json')
        command=[sys.executable,str(self.args.reader),'--pid',str(self.args.pid),'--start',str(self.args.start),
                 '--activation',str(self.activation),'--stage',stage,'--output',str(output)]
        if self.fixture:command+=['--memory-fixture',self.fixture['memory'][stage]]
        self.run(command,timeout=10)
        value=json.loads(output.read_text())
        if value['status']!='qualified-readonly' or bool(value.get('offline_memory_fixture'))!=bool(self.fixture):
            raise RuntimeError('native qualification did not pass in requested execution mode')
        self.log(dict(event='qualified',stage=stage,activation=self.activation))
        return value

    def ticks(self,count=8):
        if self.fixture:return
        sys.path.insert(0,'/run/tools')
        from rpcs3ctl import PineClient
        client=PineClient(28012)
        root=client.read('read32',0x01AB6710)
        if not 0x20000000<=root<0xBFFFFFE0:raise RuntimeError('simulation clock root outside guest bounds')
        first=client.read('read32',root+12)
        deadline=min(self.deadline,time.monotonic()+6)
        while time.monotonic()<deadline:
            if client.read('read32',0x01AB6710)!=root:raise RuntimeError('simulation clock root changed')
            current=client.read('read32',root+12)
            if current<first:raise RuntimeError('simulation counter reset')
            if current-first>=count:return
            time.sleep(.05)
        raise TimeoutError('native counter did not advance; no field claim')

    def shot(self,name):
        output=self.root/'client'/(name+'.png')
        self.run([sys.executable,str(self.args.ctl),'screenshot','--full-screen',str(output)])
        if not output.is_file() or not output.stat().st_size:raise RuntimeError('original screenshot missing')
        self.log(dict(event='screenshot',name=name,path=str(output)))

    def execute(self):
        self.publish('inspect')
        self.ticks()
        self.native('mismatch')
        self.shot('A-mismatch')
        self.publish('control')
        self.ticks()
        self.native('control')
        self.shot('control-mismatch')
        self.publish('release')
        self.ticks()
        self.native('match')
        self.shot('B-match-first')
        self.ticks(12)
        self.native('match','match-second')
        self.shot('B-match-second')
        self.publish('cleanup')
        self.ticks()
        self.native('cleanup')
        self.shot('cleanup-playing')
        self.bound()
        return dict(status='completed conditional eligibility block; offline decoding/root visual review pending',
                    issued=self.used,acknowledged_writes=self.written,semantic_Team_restored=True,
                    offline_only=bool(self.fixture),inspection_reused_without_reissue=bool(self.args.observed_inspection_root),limits=['Matched Phase2 edges with disclosed Phase3/activation coeffects; no sole-Team ABA/stop-active-film claim.'])


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',required=True,type=Path)
    parser.add_argument('--runtime-env',required=True,type=Path)
    parser.add_argument('--journal',required=True,type=Path)
    parser.add_argument('--request',required=True,type=Path)
    parser.add_argument('--reader',required=True,type=Path)
    parser.add_argument('--ctl',type=Path,default=Path('/run/tools/rpcs3ctl.py'))
    parser.add_argument('--session-id',required=True)
    parser.add_argument('--pid',required=True,type=int)
    parser.add_argument('--start',required=True,type=int)
    parser.add_argument('--offline-fixture',type=Path)
    parser.add_argument('--observed-inspection-root',type=Path)
    args=parser.parse_args()
    for directory in (args.root,args.root/'requests',args.root/'native',args.root/'client'):
        if not directory.is_dir():raise RuntimeError('prepared output directory missing: '+str(directory))
        canary=directory/'.team040-canary'
        with canary.open('x') as stream:stream.write('create\n')
        with canary.open('a') as stream:stream.write('append\n')
        canary.unlink()
    block=Block(args)
    try:result=block.execute()
    except Exception as error:
        result=dict(status='refused/incomplete',error_type=type(error).__name__,error=str(error),
                    issued=block.used,acknowledged_writes=block.written,uncertain=block.uncertain,
                    no_automatic_compensation=True,offline_only=bool(block.fixture))
        save(args.root/'block-result040.json',result)
        raise SystemExit(2) from error
    save(args.root/'block-result040.json',result)
    print(json.dumps(dict(status=result['status'],issued=result['issued'],offline_only=result['offline_only'])))


if __name__=='__main__':
    main()
