"""One ordinary first-wave attempt with prechecked context and fast child polling."""
import argparse
import importlib.util
import hashlib
import json
import subprocess
import sys
import threading
import time
from pathlib import Path

spec = importlib.util.spec_from_file_location('fast862', '/run/private/P39-prearmed-emitter885.py')
fast = importlib.util.module_from_spec(spec)
spec.loader.exec_module(fast)


def block800_hash(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--guardian', type=lambda value:int(value, 0), required=True)
    parser.add_argument('--label', required=True)
    args = parser.parse_args()
    args.mode = 'natural-fast'
    block = fast.block800.Block(args)
    block.reader = fast.block800.load(Path('/run/private/P39-source-readiness923.py'), 'read923')
    source_path = Path('/run/private/P39-one-shot-phase-source922.json')
    if block800_hash(source_path) != block.reader.SOURCE_SHA:
        raise ValueError('phase-qualified source proof changed')
    block.source = json.loads(source_path.read_text())
    out = dict(id='P39-natural-complete926', status='started', started_unix=time.time(),
               pid=args.pid, start_ticks=args.start_ticks, guardian=args.guardian,
               field_writes=0, attempts=[])
    watcher = None
    recording_deadline = None
    source_bracket = None
    done = threading.Event()
    try:
        block.base.process_guard(args.pid, args.start_ticks)
        before = block.binding.snapshot(block.client, fast.block800.CHARACTER, args.guardian)
        read = block.base.Read(block.client)
        read.deadline = time.monotonic()+3
        for span in block.source['native_spans']:
            if block.utility.raw(read, int(span['start'],16),span['bytes']) != bytes.fromhex(span['raw_hex']):
                raise ValueError('native emitter/context source differs')
        outer=block.base.pointer(read.word(0x01ABC8AC),0x94)
        if read.word(outer+0x90)!=64:
            raise ValueError('ordinary first-wave map is not loaded')
        context=read.word(0x01A1DEC0)>>16
        offset,_,stride=read.words(0x01917100,3)
        if not 0<context<=1024 or not 0<stride<=4096:
            raise ValueError('context extent differs')
        registry=block.base.pointer(read.word(block.base.pointer(0x01917100+offset+context*stride+0x30)))
        controller=block.reader.source_pair(read,block.base,registry,45,False)
        component=controller['receiver']
        if controller['tuple_words'][2]!=0x808026B9 or read.words(component,3)!=[0x80CB88E4,404,0x808028DA]:
            raise ValueError('exact ordinary sequence receiver differs')
        source=block.reader.source_pair(read,block.base,registry,104,True)
        transform=block.reader.transform(read,block.base,source['receiver'])
        definition=block.base.resource(read,0x80CC07B0)['resolved']
        for span in block.source['selected_child_asset_spans']:
            if block.utility.raw(read,definition+span['offset'],span['bytes'])!=bytes.fromhex(span['raw_hex']):
                raise ValueError('authored entity/input differs')
        read.recheck()
        source_bracket = read
        initial=block.client.read_many([('read32',component+0x108),('read32',component+0x128),('read32',component+0x12C)])
        out.update(owner_before=before,controller=controller,source104=source,transform104=transform,
                   initial_clock_and_child=initial,context_words=read.retained)
        health=json.loads(subprocess.run([sys.executable,'/run/tools/rpcs3_vitality_assist.py'],
            capture_output=True,text=True,check=True,timeout=10).stdout)
        out['health_before']=health
        if health['owner']!=args.guardian or health['limits']!=[6500.0,6500.0,8500.0,8500.0]:
            raise ValueError('same owned100x player limits are not present')
        actor=json.loads(fast.block800.control('memory','actor','--physics-component','auto'))
        block.record('ordinary-first-wave')
        ready=threading.Event()
        def watch():
            ready.set()
            end=time.monotonic()+8
            while time.monotonic()<end and not done.is_set():
                words=block.client.read_many([('read32',component+0x108),('read32',component+0x128),
                                             ('read32',component+0x12C),('read32',component+0x130)])
                if words[3]>>24==2 and words[:3]!=initial:
                    sample=fast.fast_sample(block,component,read,before)
                    out['attempts'].append(sample)
                    if sample['qualified']:
                        out['sample']=sample
                        return
                    if len(out['attempts'])>=12:
                        return
                time.sleep(.002)
        watcher=threading.Thread(target=watch)
        watcher.start()
        if not ready.wait(timeout=1):
            raise ValueError('reader was not armed before trigger approach')
        recording_deadline = time.monotonic() + 20
        out['minimum_record_seconds_after_return_or_refusal'] = 20
        fast.block800.control('memory','actor','--physics-component','auto','--expect',*actor['position'],
            '--position',-604.8899536132812,-572.0977783203125,51.29785919189453,
            '--expect-angles',*actor['angles'],'--angles',4.71238898038469,0,
            '--output',str(block.out/'known-first-wave-hop.json'))
        fast.block800.control('pad','stick','left','--x',0,'--y',-1,'--duration',.35)
        fast.block800.control('pad','clear','--all')
        watcher.join(timeout=10)
        done.set()
        actor=json.loads(fast.block800.control('memory','actor','--physics-component','auto'))
        fast.block800.control('memory','actor','--physics-component','auto','--expect',*actor['position'],
            '--position',-557.012939453125,-593.7787475585938,39.39433670043945,
            '--expect-angles',*actor['angles'],'--angles',3.6472666263580322,0,
            '--output',str(block.out/'known-safe-return.json'))
        read.deadline=time.monotonic()+3
        read.recheck()
        after=block.binding.snapshot(block.client,fast.block800.CHARACTER,args.guardian)
        out['owner_after']=after
        if block.utility.identity(before)!=block.utility.identity(after):
            raise ValueError('owner lifetime changed during natural activation')
        block.base.process_guard(args.pid,args.start_ticks)
        out['final_clock_and_child']=block.client.read_many([('read32',component+0x108),('read32',component+0x128),('read32',component+0x12C)])
        if 'sample' not in out:
            raise ValueError('no new ordinary full-generation emitter in bounded checkpoint attempt')
        out['status']='actual_natural_Source104_emitter_captured_requires_review'
    except Exception as error:
        out.update(status='refused_or_incomplete',error=str(error))
    finally:
        done.set()
        if watcher is not None:watcher.join(timeout=2)
        # Refusal stops the treatment path; read-only recording still retains
        # the complete bounded window, including audio after child retirement.
        if recording_deadline is not None:
            recording_deadline = max(recording_deadline, time.monotonic()+20)
            while time.monotonic() < recording_deadline:
                time.sleep(min(.25, recording_deadline-time.monotonic()))
        block.stop_recording()
        out['complete_window_finished_unix'] = time.time()
        if out['status'].startswith('actual_'):
            try:
                source_bracket.deadline = time.monotonic()+3
                source_bracket.recheck()
                final_owner = block.binding.snapshot(block.client,fast.block800.CHARACTER,args.guardian)
                if block.utility.identity(before) != block.utility.identity(final_owner):
                    raise ValueError('owner changed before complete window ended')
                block.base.process_guard(args.pid,args.start_ticks)
                out['owner_after_window'] = final_owner
                out['pose_after_window'] = block.utility.pose(block.client,block.base.Read(block.client),block.base)
            except Exception as error:
                out.update(status='refused_or_incomplete', window_guard_error=str(error))
        out['steps']=block.result['steps']
        out['finished_unix']=time.time()
        fast.block800.save(block.out/'natural-complete926.json',out)
    print(json.dumps({k:out.get(k) for k in ('status','error','field_writes')}))
    return 0 if out['status'].startswith('actual_') else 2


if __name__=='__main__':raise SystemExit(main())
