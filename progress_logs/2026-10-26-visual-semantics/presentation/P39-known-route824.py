"""Replay only retained measured Dark Within approach hops through standard guarded control."""
import argparse
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time

import rpcs3ctl as ctl
from rpcs3_assist_probe import player_snapshot


def load(path, name):
    spec=importlib.util.spec_from_file_location(name,path)
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module);return module


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--pid',type=int,required=True);p.add_argument('--start-ticks',type=int,required=True)
    p.add_argument('--label',required=True);p.add_argument('--start-index',type=int,default=0);p.add_argument('--end-index',type=int,default=5)
    args=p.parse_args()
    if not args.label.replace('-','').isalnum()or not 0<=args.start_index<args.end_index<=6:
        raise ValueError('one retained approach extent required')
    out=Path('/run/evidence/client001')/args.label;out.mkdir(exist_ok=False)
    helper=load(Path('/run/private/P39-source-readiness794.py'),'read794')
    base=helper.load(Path('/run/private/P12-direct-wrapper-read192.py'),helper.BASE_SHA,'base192')
    binding=helper.load(Path('/run/private/read_binding001.py'),helper.BINDING_SHA,'binding060')
    client=ctl.PineClient(28012)
    route=json.loads(Path('/run/private/dark-within-checked-route.json').read_text())
    result=dict(id='P39-known-route824',started_unix=time.time(),status='running',hops=[])
    def control(*argv):
        r=subprocess.run([sys.executable,'/run/tools/rpcs3ctl.py',*map(str,argv)],capture_output=True,text=True,timeout=30)
        if r.returncode:raise RuntimeError(r.stderr.strip()or r.stdout.strip())
        return r.stdout
    def current():
        base.process_guard(args.pid,args.start_ticks)
        outer=base.pointer(client.read('read32',0x01ABC8AC),0x94)
        return client.read('read32',outer+0x90)
    try:
        for hop in route['hops'][args.start_index:args.end_index]:
            base.process_guard(args.pid,args.start_ticks)
            if client.query_string('uuid')!=base.UUID or current()!=hop['from_bubble']:
                raise RuntimeError('native process/world differs before measured hop')
            owned, owner=player_snapshot(client)
            selected=binding.snapshot(client,0x2000000021F35EC8,owner)
            actor=json.loads(control('memory','actor','--physics-component','auto'))
            item=dict(id=hop['id'],started_unix=time.time(),guardian=owner,selected_character=selected['character'],before=actor)
            result['hops'].append(item)
            control('memory','actor','--physics-component','auto','--expect',*actor['position'],
                '--position',*hop['position'],'--expect-angles',*actor['angles'],'--angles',*hop['angles'],
                '--output',str(out/(hop['id']+'-write.json')))
            for action in hop['actions']:
                if action['kind']=='stick':control('pad','stick',action['control'],'--x',action['x'],'--y',action['y'],'--duration',action['seconds'])
                elif action['kind']=='press':control('pad','press',action['control'],'--duration',action['seconds'])
                elif action['kind']=='wait':time.sleep(action['seconds'])
                else:raise RuntimeError('unqualified route action')
            until=time.monotonic()+20
            while current()!=hop['to_bubble']:
                if time.monotonic()>=until:raise RuntimeError('native Current did not reach measured hop destination')
                time.sleep(.2)
            time.sleep(min(hop.get('dwell_seconds',0),3))
            item.update(finished_unix=time.time(),current=current())
            control('screenshot',str(out/(hop['id']+'.png')),'--full-screen')
        result['status']='retained_approach_completed_no_mission_or_Source_effect_claim'
        result['current']=current();result['owned_player']=player_snapshot(client)
    except Exception as error:result.update(status='refused_or_incomplete',error_type=type(error).__name__,error=str(error))
    finally:
        control('pad','clear','--all')
        result['finished_unix']=time.time()
        with (out/'route824.json').open('x')as f:json.dump(result,f,indent=2);f.write('\n')
    return 0 if result['status']!='refused_or_incomplete'else 2


if __name__=='__main__':raise SystemExit(main())
