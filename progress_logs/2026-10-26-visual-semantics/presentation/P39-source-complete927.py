"""Prepared Source104/null/104 comparison after an actual same-lifetime emitter witness."""
import argparse
import importlib.util
import hashlib
import json
from pathlib import Path
import threading
import time

spec=importlib.util.spec_from_file_location('fast885','/run/private/P39-prearmed-emitter885.py')
fast=importlib.util.module_from_spec(spec)
spec.loader.exec_module(fast)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid',type=int,required=True)
    parser.add_argument('--start-ticks',type=int,required=True)
    parser.add_argument('--guardian',type=lambda value:int(value,0),required=True)
    parser.add_argument('--label',required=True)
    parser.add_argument('--natural-result',type=Path,required=True)
    parser.add_argument('--firing-review',type=Path,required=True)
    args=parser.parse_args()
    args.mode='contrast'
    b=fast.block800.Block(args)
    b.reader=fast.block800.load(Path('/run/private/P39-source-readiness923.py'),'read923')
    source_path=Path('/run/private/P39-one-shot-phase-source922.json')
    if hashlib.sha256(source_path.read_bytes()).hexdigest()!=b.reader.SOURCE_SHA:
        raise ValueError('phase-qualified source proof changed')
    b.source=json.loads(source_path.read_text())
    out=dict(id='P39-source-complete927',status='started',started_unix=time.time(),phases=[])
    original=False
    component=None
    native_scope=None
    def guard_scope():
        if native_scope is None:
            raise ValueError('native controller scope is unavailable')
        b.base.process_guard(args.pid,args.start_ticks)
        current=b.binding.snapshot(b.client,fast.block800.CHARACTER,args.guardian)
        if b.utility.identity(current)!=b.utility.identity(owner):
            raise ValueError('selected lifetime changed before field action')
        native_scope.deadline=time.monotonic()+3
        native_scope.recheck()
    try:
        witness=json.loads(args.natural_result.read_text())
        review=json.loads(args.firing_review.read_text())
        if (review.get('natural_result_sha256')!=hashlib.sha256(args.natural_result.read_bytes()).hexdigest()
                or review.get('status')!='qualified_event_media_and_source_origin'
                or not review.get('matched_reference_sha256') or not review.get('evidence_pins')):
            raise ValueError('no exact natural firing/media/source-origin review')
        if not witness.get('status','').startswith('actual_') or not witness.get('owner_after_window'):
            raise ValueError('natural full-window readiness was not qualified')
        sample=witness.get('sample',{})
        if (witness.get('pid') != args.pid or witness.get('start_ticks') != args.start_ticks
                or not sample.get('qualified') or not sample.get('emitter')
                or sample.get('authority_words',[])[6:]!=[fast.block800.KEY,0x2C000068]
                or witness.get('owner_after_window',{}).get('guardian')!=args.guardian):
            raise ValueError('actual natural Source104/emitter prerequisite is missing')
        b.base.process_guard(args.pid,args.start_ticks)
        owner=b.binding.snapshot(b.client,fast.block800.CHARACTER,args.guardian)
        if b.utility.identity(owner)!=b.utility.identity(witness['owner_after_window']):
            raise ValueError('natural emitter belongs to another selected lifetime')
        receipt=b.request('inspect','inspect')
        b.session=receipt['result']['session_id']
        b.request('capture','capture-original','original')
        original=True
        b.request('publish','initial-stop','original','/Marker',255)
        stopped=b.observe('stopped-before-Source')
        component=stopped['controller']['receiver']
        original_native=witness['sample']['authority_words']
        native_scope=b.base.Read(b.client)
        # Only this controller's authority/retained-child words are changed by
        # the prepared stop/Source/start sequence; its context stays fixed.
        native_scope.retained={int(address):word for address,word in stopped['retained_words'].items()
            if not component+0x108<=int(address)<component+0x144}
        guard_scope()
        b.held_listener(stopped)
        code=b.base.Read(b.client)
        code.deadline=time.monotonic()+3
        for span in b.source['native_spans']:
            if b.utility.raw(code,int(span['start'],16),span['bytes'])!=bytes.fromhex(span['raw_hex']):
                raise ValueError('emitter source code differs')
        definition=b.base.resource(code,0x80CC07B0)['resolved']
        for span in b.source['selected_child_asset_spans']:
            if b.utility.raw(code,definition+span['offset'],span['bytes'])!=bytes.fromhex(span['raw_hex']):
                raise ValueError('selected audio/entity input differs')
        code.recheck()
        for label,source in [('A104',dict(Registry=fast.block800.KEY,Family=44,Index=104)),
                             ('Bnull',dict(Registry=0x811C9DC5,Family=-1,Index=-1)),
                             ('A2-104',dict(Registry=fast.block800.KEY,Family=44,Index=104))]:
            before=b.observe(label+'-stopped')
            b.held_listener(before)
            b.request('capture',label+'-before-source',label+'-source')
            guard_scope()
            b.request('publish',label+'-Source',label+'-source','/Source',source)
            b.request('capture',label+'-before-start',label+'-start')
            b.record(label)
            phase=dict(label=label,source=source,attempts=[])
            out['phases'].append(phase)
            ready=threading.Event()
            done=threading.Event()
            expected=(source['Registry'],((source['Family']&255)<<24)|(source['Index']&65535))
            def watch():
                ready.set()
                deadline=time.monotonic()+4
                while time.monotonic()<deadline and not done.is_set():
                    state=b.client.read_many([('read32',component+0x130)])[0]
                    if state>>24==2:
                        actual=fast.fast_sample(b,component,code,owner,expected)
                        phase['attempts'].append(actual)
                        if actual['qualified']:
                            phase['sample']=actual
                            return
                        if len(phase['attempts'])>=12:return
                    time.sleep(.002)
            watcher=threading.Thread(target=watch)
            watcher.start()
            if not ready.wait(timeout=1):raise ValueError('phase reader did not arm')
            guard_scope()
            phase['record_until_monotonic']=time.monotonic()+20
            phase['start']=b.request('publish',label+'-start',label+'-start','/Marker',0)
            phase['record_until_monotonic']=max(phase['record_until_monotonic'],time.monotonic()+20)
            watcher.join(timeout=5)
            done.set()
            if watcher.is_alive():raise ValueError('phase reader exceeded its window')
            code.deadline=time.monotonic()+3
            code.recheck()
            after=b.binding.snapshot(b.client,fast.block800.CHARACTER,args.guardian)
            if b.utility.identity(owner)!=b.utility.identity(after):raise ValueError('phase owner changed')
            pose=b.utility.pose(b.client,b.base.Read(b.client),b.base)
            b.held_listener(dict(pose_after=pose))
            phase.update(owner_after=after,pose_after=pose)
            if 'sample' not in phase:raise ValueError(label+' has no full-generation emitter')
            fast.block800.control('screenshot',str(b.out/(label+'.png')),'--full-screen')
            while time.monotonic()<phase['record_until_monotonic']:
                time.sleep(min(.25,phase['record_until_monotonic']-time.monotonic()))
            b.stop_recording()
            guard_scope()
            final_pose=b.utility.pose(b.client,b.base.Read(b.client),b.base)
            b.held_listener(dict(pose_after=final_pose))
            phase['pose_after_full_window']=final_pose
            b.request('capture',label+'-before-stop',label+'-stop')
            b.request('publish',label+'-stop',label+'-stop','/Marker',255)
        out['status']='three_Source_audio_and_position_windows_captured_requires_review'
    except Exception as error:
        out.update(status='refused_or_incomplete',error=str(error))
    finally:
        # A failed read never advances to another field action. Continue only
        # the bounded audio/video endpoint, then guard original restoration.
        if b.recorder and out['phases']:
            until=max(out['phases'][-1].get('record_until_monotonic',time.monotonic()),time.monotonic()+20)
            while time.monotonic()<until:time.sleep(min(.25,until-time.monotonic()))
        b.stop_recording()
        if original:
            try:
                guard_scope()
                final_owner=b.binding.snapshot(b.client,fast.block800.CHARACTER,args.guardian)
                if b.utility.identity(final_owner)!=b.utility.identity(owner):
                    raise ValueError('original lifetime is unavailable for restoration')
                out['restore']=b.request('restore','restore-original','original')
                b.base.process_guard(args.pid,args.start_ticks)
                out['owner_after_restore']=b.binding.snapshot(b.client,fast.block800.CHARACTER,args.guardian)
                out['native_after_restore']=b.client.read_many([('read32',component+0x108+4*i) for i in range(11)])
                if out['native_after_restore'][:8]!=original_native:
                    raise ValueError('original native authority words are not restored')
            except Exception as error:out['restore_error']=str(error)
        out.update(steps=b.result['steps'],field_writes=b.result['field_writes'],finished_unix=time.time())
        fast.block800.save(b.out/'contrast927.json',out)
    print(json.dumps({k:out.get(k) for k in ['status','error','restore_error']}))
    return 0 if out['status'].startswith('three_') and 'restore_error' not in out else 2


if __name__=='__main__':raise SystemExit(main())
