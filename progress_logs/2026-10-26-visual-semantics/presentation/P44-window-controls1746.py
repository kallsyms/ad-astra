#!/usr/bin/env python3
"""Execute the real caller with isolated fake I/O, including uncertain travel."""
import argparse
import importlib.util
import json
from pathlib import Path
import shutil
import sqlite3
import sys
import tempfile
from types import SimpleNamespace
from unittest.mock import patch


class Clock:
    def __init__(self):
        self.now = 10000.0

    def time(self):
        return self.now

    def monotonic(self):
        return self.now

    def sleep(self, seconds):
        self.now += seconds


def exercise(module, directory, empty_original, positive_original, route, case):
    clock = Clock()
    state = dict(post=False, actions=[], post_first=None, discoveries=0)
    database=directory/'state.sqlite'
    pending=dict(deadline=10020000,targetTick=700,sceneIndex=56,nativeEpoch=0,occurrence=1,seed='0123456789abcdef',status='pending')
    source=dict(scene='route-7-0',sceneEpoch=1,startupPresentation=pending)
    connection=sqlite3.connect(database)
    connection.execute('create table game_instances(id text,state_json text)')
    connection.execute('insert into game_instances values (?,?)',('dark-within-current',json.dumps(dict(state=source))))
    connection.commit();connection.close()

    def update_source(status=None, seed=None, scene=None):
        if status is not None:pending['status']=status
        if seed is not None:pending['seed']=seed
        if scene is not None:source['scene']=scene
        with sqlite3.connect(database) as c:
            c.execute('update game_instances set state_json=?',(json.dumps(dict(state=source)),))
    guardian = 123

    class Client:
        def query_string(self, key):
            return route['game_uuid']

        def status(self):
            return dict(status='running')

        def read(self, kind, address):
            if address == 0x01abc8ac:
                return 0x10000
            assert address == 0x10090
            return 48 if state['post'] else 56

    class Recorder:
        pid = 321

        def __init__(self, *args, **kwargs):
            self.returncode = None

        def poll(self):
            return self.returncode

        def send_signal(self, value):
            self.returncode = 0

        def wait(self, timeout):
            return self.returncode

    if case=='initial-source-not-ready':
        source['scene']=None;source['sceneEpoch']=0
        update_source()
        ordinary_sleep=clock.sleep
        def advance(seconds):
            ordinary_sleep(seconds)
            if clock.now>=10000.25 and source['scene'] is None:
                source['sceneEpoch']=1;update_source(scene='route-7-0')
        clock.sleep=advance

    def invoke(argv, **kwargs):
        words = argv[2:]
        state['actions'].append(words)
        code, error, output = 0, '', '{}'
        if words[:2] == ['memory', 'actor']:
            if '--position' in words:
                state['post'] = True
                state['post_first'] = clock.now
                update_source(status='retired',scene='route-6-0')
                if case == 'uncertain-hop-observer-refusal':
                    code, error = 2, 'guarded readback refused after possible write'
            else:
                state['discoveries'] += 1
                output = json.dumps(dict(uuid=route['game_uuid'],position=[1,2,3],angles=[0,0],physics=dict(owner=guardian)))
                if case=='physics-empty-then-ready' and state['discoveries']<=2 or case=='physics-never-ready':
                    code,error,output=1,'error: expected one live player physics body, found component targets: {}\n',''
                if case=='foreign-physics-error':
                    code,error,output=1,'error: player physics owner mismatch\n',''
                if case=='deadline-expired-after-discovery':clock.sleep(13)
                if case=='source-changed-after-discovery':update_source(seed='fedcba9876543210')
                if case=='retired-after-discovery':update_source(status='retired')
        return SimpleNamespace(returncode=code, stdout=output, stderr=error)

    def observe(client, args, base, binding, utility, result):
        if state['post'] and case == 'uncertain-hop-observer-refusal':
            raise ValueError('final owner/source reread refused')
        late = state['post'] and clock.now-state['post_first']>=20 and case!='positive-scene'
        target = dict(Marker=0,StartTick=701,child_observation=dict(state=2,substage='retained_kind5_child',phase1_callback_eligible=True,returned_dialogue_pair_raw=[123,456])) if late else dict(Marker=255,StartTick=-1,child_observation=dict(state=0,substage='no_retained_child'))
        if late and case=='late-authority-without-child': target['child_observation']=dict(state=0,substage='no_retained_child')
        result.update(qualified=True,context=dict(Current=args.current),controllers={
            '0':target, '9':dict(Marker=255,StartTick=-1)})

    def screenshot(path, **kwargs):
        selected=positive_original if 'pending-source' in path.name and case=='unexpected-baseline-caption' else empty_original
        shutil.copyfile(selected,path)
        clock.sleep(.04)

    private = directory/'private'
    private.mkdir()
    (private/'boundary1634.json').write_text(json.dumps(route))
    trace = directory/'trace.jsonl'
    trace.write_text('')
    output = directory/'window'
    base = SimpleNamespace(UUID=route['game_uuid'],process_guard=lambda *values: None,pointer=lambda address,*values:address)
    binding = SimpleNamespace(snapshot=lambda *values: {})
    fake_reader = SimpleNamespace(BASE_SHA='base',BINDING_SHA='binding',observe=observe)
    fake_reader.load = lambda path,expected,name: base if expected=='base' else binding if expected=='binding' else object()
    fake_ctl = SimpleNamespace(PineClient=lambda *values,**kwargs:Client(),screenshot=screenshot)
    fake_subprocess = SimpleNamespace(run=invoke,Popen=Recorder,TimeoutExpired=TimeoutError)
    selector = 'incorrect' if case=='wrong-selection' else route['selector_hex']
    fake_route = SimpleNamespace(latest_selection=lambda path:(selector,clock.now))
    argv = [str(module.__file__),'--pid','123','--start-ticks','456','--mode',('scene' if case=='positive-scene' else 'activity'),
            '--output',str(output),'--trace',str(trace),'--db',str(database),'--launch']
    with patch.dict(sys.modules,{'P44_child_phase_read1732':fake_reader,'rpcs3_mission_route':fake_route}), \
            patch.object(module,'ctl',fake_ctl), patch.object(module,'subprocess',fake_subprocess), \
            patch.object(module,'time',clock), patch.object(module,'PRIVATE',private), \
            patch.object(module,'player_snapshot',lambda client:({},guardian)), patch.object(sys,'argv',argv):
        code = module.main()
    result = json.loads((output/'window-result.json').read_text())
    hops = [action for action in state['actions'] if action[:2]==['memory','actor'] and '--position' in action]
    crossings = [action for action in state['actions'] if action[:3]==['pad','stick','left']]
    assert result['recorder_returncode']==0 and state['actions'][-1]==['pad','clear','--all']
    if case=='late-authority-without-child':
        assert code==0 and not result['expected_native_target_observed'] and len(hops)==len(crossings)==1
        assert result['finished_unix']-result['boundary_input_finished_unix']>=45
    elif case in ('positive-activity','positive-scene','initial-source-not-ready','physics-empty-then-ready'):
        assert code==0 and result['expected_native_target_observed'] and len(hops)==len(crossings)==1
    elif case=='wrong-selection':
        assert code==2 and not hops and not crossings
    elif case in ('unexpected-baseline-caption','deadline-expired-after-discovery','source-changed-after-discovery','retired-after-discovery','physics-never-ready','foreign-physics-error'):
        assert code==2 and not hops and not crossings
    else:
        assert code==2 and len(hops)==1 and not crossings
        assert result['setup_error'] and result['finished_unix']-result['boundary_input_finished_unix']>=45
        assert not result['expected_native_target_observed']
    return dict(case=case,returncode=code,hops=len(hops),dependent_crossings=len(crossings),
                discovery_attempts=state['discoveries'],fixed_post_seconds=result['finished_unix']-result['boundary_input_finished_unix'] if 'boundary_input_finished_unix' in result else None,
                recorder_finalized=True,pad_clear=True)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--caller',required=True,type=Path)
    parser.add_argument('--empty-original',required=True,type=Path)
    parser.add_argument('--positive-original',required=True,type=Path)
    parser.add_argument('--route',required=True,type=Path)
    parser.add_argument('--tools',required=True,type=Path)
    parser.add_argument('--output',required=True,type=Path)
    args=parser.parse_args()
    sys.path.insert(0,str(args.tools))
    spec=importlib.util.spec_from_file_location('caller1679',args.caller)
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    route=json.loads(args.route.read_text());route['hops']=route['hops'][:1]
    results=[]
    with tempfile.TemporaryDirectory(prefix='p44-caller-controls-') as temporary:
        for name in ['positive-activity','positive-scene','wrong-selection','uncertain-hop-observer-refusal',
                     'unexpected-baseline-caption','deadline-expired-after-discovery',
                     'source-changed-after-discovery','retired-after-discovery','initial-source-not-ready',
                     'physics-empty-then-ready','physics-never-ready','foreign-physics-error','late-authority-without-child']:
            directory=Path(temporary)/name;directory.mkdir()
            results.append(exercise(module,directory,args.empty_original,args.positive_original,route,name))
    args.output.write_text(json.dumps(dict(id='P44-window-controls1746',status='pass',results=results,
        scope='Real orchestration with fake I/O/clock only; observer data/physics/native/movie execution remain separate.'),indent=2)+'\n')
    print(json.dumps(dict(status='pass',cases=len(results))))


if __name__=='__main__':
    main()
