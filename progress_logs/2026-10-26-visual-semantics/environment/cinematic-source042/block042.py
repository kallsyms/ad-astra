"""One finite Source042 activation comparison; no launch/navigation or native writes."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

PREFIX='ENV-CINEMATIC-SOURCE042-'
SOURCE='91e614a3a473d7d2946016115316d32fefdd0e93ce4cc1e7bfd0d6c72775b117'
BINARY='a075b086937b4bfd33ba34fc5bc96b3ce2e7ea26518de893a7aa0a18484cff63'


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
        self.binding=None
        self.release_time=None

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
        self.bound(8)
        if self.uncertain or action in self.used:raise RuntimeError('unknown publication/replay refused')
        request=dict(case_id=PREFIX+action,action=action,scope='activity',domain='dread_dustoff_source042',
                     expected_session_id=self.args.session_id,catalog='the-dreadnaught',registry=0x368A1501,family=6,
                     sensor_name='phase_touchdown_secure_breech.lz_dustoff_cinematic',baseline_id='ENV-CINEMATIC-SOURCE042',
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
        if action=='release':self.release_time=time.time()
        self.log(dict(event='request_published',action=action,sha256=digest,publication_seconds=time.monotonic()-started))
        if self.fixture:
            key={'inspect':'initial','filter':'filter','setup':'A','control':'control','release':'B'}[action]
            state=self.fixture['writer'][key]
            result=dict(baseline=state) if action=='inspect' else dict(committed=state)
            status='observed' if action=='inspect' else 'written'
            if self.fixture.get('uncertain_release') and action=='release':status='publication_error_state_may_be_uncertain'
            receipt=dict(case_id=request['case_id'],request_sha256=digest,source_digest=SOURCE,binary_sha256=BINARY,
                         status=status,result=result)
            with self.args.journal.open('a') as stream:stream.write(json.dumps(receipt)+'\n')
            if action=='release' and status=='written':
                frame=dict(kind='bap_frame',conn_index=self.args.connection,direction='client_to_server',
                           id=8,frame_order=100,frame_ts=time.time(),payload_hex=self.fixture['started_packet_hex'])
                with self.args.trace.open('a') as stream:stream.write(json.dumps(frame)+'\n')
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
                values=receipt['result']['baseline' if action=='inspect' else 'committed']
                movie=values['Movie']
                self.activation=0 if movie is None else movie['Unknown00']
                return receipt
            time.sleep(.04)
        self.uncertain=action!='inspect'
        raise TimeoutError('no final receipt; no replay or compensating write')

    def native(self,stage,label=None):
        name=label or stage
        output=self.root/'native'/(name+'.json')
        command=[sys.executable,str(self.args.reader),'--pid',str(self.args.pid),'--start',str(self.args.start),
                 '--activation',str(self.activation),'--stage',stage,'--output',str(output),
                 '--owner',hex(self.args.owner),'--physics-component',hex(self.args.physics_component)]
        if self.fixture:command+=['--memory-fixture',self.fixture['memory'][stage]]
        self.run(command,timeout=10)
        value=json.loads(output.read_text())
        if value['status']!='qualified-readonly' or bool(value.get('offline_memory_fixture'))!=bool(self.fixture):
            raise RuntimeError('native qualification did not pass in requested execution mode')
        binding=dict(process=value['process'],current=value['current_manager'],full_slice=value['full_slice'],
                     provider=value['selected'],source_filter=value['source_filter'],
                     living=value['living']['identity'],F12_handle=value['owned_F12']['handle'],
                     F12_unit=value['owned_F12']['row_words'])
        if stage=='filtered':
            self.binding=binding
        elif self.binding is not None and binding!=self.binding:
            raise RuntimeError('held owner/provider/Source/body binding changed across comparison')
        self.log(dict(event='qualified',stage=stage,activation=self.activation))
        return value

    def ticks(self,count=8):
        if self.fixture:return
        sys.path.insert(0,self.env.get('D1_TOOLS','/run/tools'))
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

    def started(self):
        # Same complete422-bit native incident layout used in retained041.
        # Require an original client event after B; never synthesize feedback
        # in the actual server or infer Started from local/provider activity.
        sys.path.insert(0,self.env.get('D1_TOOLS','/run/tools'))
        from analyze_story_sensors import frames
        from verify_bubble_roundtrip import Bits
        deadline=min(self.deadline,time.monotonic()+6)
        while time.monotonic()<deadline:
            found=[]
            for connection,row in frames(self.args.trace):
                if connection!=self.args.connection or row.get('id')!=8 or row.get('direction')!='client_to_server':continue
                packet=bytes.fromhex(row['payload_hex'])
                if len(packet)<21 or int.from_bytes(packet[9:13],'big')!=0x12:continue
                if len(packet)!=21+int.from_bytes(packet[13:17],'big'):raise RuntimeError('native incident envelope length differs')
                b=Bits(packet[21:])
                events=[b.u(12) for _ in range(b.u(5))]
                arguments=[b.u(32) for _ in range(b.u(5))] if b.u(1) else []
                payload=bytes(b.u(8) for _ in range(b.u(9)))
                padding=len(b.data)*8-b.pos
                if not 0<=padding<=7 or b.u(padding):raise RuntimeError('native incident envelope padding differs')
                if events!=[2120]:continue
                if arguments:raise RuntimeError('unexpected cinematic Started arguments')
                b=Bits(payload)
                serial,kind,subject=b.u(32),b.u(3)-1,b.u(64)
                character,team=b.u(64),b.u(6)-3
                unknown10,unknown18=b.u(64),b.u(64)
                flags=[b.u(1),b.u(3)-1,b.u(2)-1]
                sensor=[b.u(32),b.u(7)-1,b.u(16)^0x8000]
                unknown48,unknown4c=b.u(32),b.u(32)
                padding=len(payload)*8-b.pos
                if b.pos!=422 or not 0<=padding<=7 or b.u(padding):raise RuntimeError('whole cinematic Started extent/padding differs')
                if kind==1 and subject==character==0x2000000011F35EC8 and team==0 and sensor==[0x368A1501,6,52]:
                    found.append(dict(frame=row['frame_order'],time=row['frame_ts'],serial=serial,kind=kind,
                        subject=subject,character=character,Team=team,Sensor=sensor,payload_bits=422,padding=padding,
                        Unknown10=unknown10,Unknown18=unknown18,flags=flags,Unknown48=unknown48,Unknown4C=unknown4c))
            if any(x['time']<self.release_time for x in found):
                raise RuntimeError('owned movie Started before the null-source release')
            if found:
                save(self.root/'original-started.json',dict(status='whole original owned Started after B',events=found,offline_only=bool(self.fixture)))
                return
            time.sleep(.05)
        raise TimeoutError('no whole original owned Started in bounded B window')

    def execute(self):
        self.publish('inspect')
        self.native('baseline')
        self.shot('baseline-world')
        self.publish('filter')
        self.ticks()
        self.native('filtered')
        self.publish('setup')
        self.ticks()
        self.native('nonmember')
        self.shot('A-nonmember')
        self.publish('control')
        self.ticks()
        self.native('control')
        self.shot('control-nonmember')
        self.publish('release')
        self.ticks()
        self.native('bypass')
        self.shot('B-bypass-first')
        self.ticks(12)
        self.native('bypass','bypass-second')
        self.shot('B-bypass-second')
        self.started()
        if not self.fixture:
            time.sleep(min(5,self.bound(1)))
        self.shot('B-presentation')
        self.bound()
        return dict(status='completed conditional eligibility block; offline decoding/root visual review pending',
                    issued=self.used,acknowledged_writes=self.written,semantic_Source_authored_null=True,
                    offline_only=bool(self.fixture),limits=['Synthetic cold Hull and empty resident filter; matched Phase2 edges with Phase3/activation coeffects. No sole-Source ABA, earned checkpoint or active-film stop claim.'])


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
    parser.add_argument('--owner',required=True,type=lambda x:int(x,0))
    parser.add_argument('--physics-component',required=True,type=lambda x:int(x,0))
    parser.add_argument('--trace',required=True,type=Path)
    parser.add_argument('--connection',required=True,type=int)
    parser.add_argument('--offline-fixture',type=Path)
    args=parser.parse_args()
    for directory in (args.root,args.root/'requests',args.root/'native',args.root/'client'):
        if not directory.is_dir():raise RuntimeError('prepared output directory missing: '+str(directory))
        canary=directory/'.source042-canary'
        with canary.open('x') as stream:stream.write('create\n')
        with canary.open('a') as stream:stream.write('append\n')
        canary.unlink()
    block=Block(args)
    try:result=block.execute()
    except Exception as error:
        result=dict(status='refused/incomplete',error_type=type(error).__name__,error=str(error),
                    issued=block.used,acknowledged_writes=block.written,uncertain=block.uncertain,
                    no_automatic_compensation=True,offline_only=bool(block.fixture))
        save(args.root/'block-result042.json',result)
        raise SystemExit(2) from error
    save(args.root/'block-result042.json',result)
    print(json.dumps(dict(status=result['status'],issued=result['issued'],offline_only=result['offline_only'])))


if __name__=='__main__':
    main()
