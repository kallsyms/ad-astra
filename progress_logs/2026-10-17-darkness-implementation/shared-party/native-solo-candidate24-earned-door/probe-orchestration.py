"""Private read-only orchestration around the reviewed door reader and Wire."""
import argparse,json,subprocess,sys,time
from pathlib import Path
sys.path.insert(0,'.d1/darkness-implementation-20261017/pair-harness/bounded')
from pair_watch import Wire
ROOT=Path(__file__).resolve().parent
ap=argparse.ArgumentParser()
ap.add_argument('connection',type=int)
ap.add_argument('label')
a=ap.parse_args()
assert a.label.replace('-','').isalnum()
w=Wire(ROOT/'client2-trace.jsonl',a.connection,{'key':'4786c0e0','index':5})
def scope():
 w.poll()
 return dict(time=time.time(),current=w.current,epoch=w.epoch,player=w.player,left=w.left,last_client=w.last_client,admitted=w.admitted(64),milestones=w.milestones[-4:])
before=scope()
assert before['admitted'] and not before['player']['raw_0a'],before
code='''import sys,json,subprocess,hashlib
sys.path.insert(0,'/run/tools')
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity,player_snapshot
from rpcs3_sensor_catalog import catalog
p='/run/tools/rpcs3_dark_within_door_probe.py'
assert hashlib.sha256(open(p,'rb').read()).hexdigest()=='85eddac66e91dbb182b2fddfdf81fa53766d8b4f6740628ea367eb5cd1aa274a'
c=PineClient(28012)
pid,ticks=process_identity()
actor,owner=player_snapshot(c)
registry=catalog(c)['activity_registry']
args=['python3',p,'--pid',str(pid),'--start-ticks',str(ticks),'--guardian',str(owner),'--activity-registry',str(registry)]
r=subprocess.run(args,capture_output=True,text=True)
print(json.dumps(dict(arguments=args,pose=actor,returncode=r.returncode,result=json.loads(r.stdout),stderr=r.stderr)))
'''
r=subprocess.run(['ssh','a7950x','sudo -n docker exec -i -w /run -e DISPLAY=:99 d1-darkness-party-client2-20261017 python3 -'],input=code,capture_output=True,text=True,timeout=35)
after=scope()
same=all(before[k]==after[k] for k in ('current','epoch','left')) and before['player']['sensor']==after['player']['sensor'] and after['admitted'] and not after['player']['raw_0a']
out=dict(before=before,after=after,scope_unchanged=bool(same),remote_returncode=r.returncode,remote_stderr=r.stderr,observation=json.loads(r.stdout) if r.stdout else None)
(ROOT/(a.label+'.json')).write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps(out,indent=2))
if not same or r.returncode:raise SystemExit(1)
