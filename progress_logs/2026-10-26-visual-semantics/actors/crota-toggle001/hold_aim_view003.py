import argparse,json,threading,time,sys,subprocess
from pathlib import Path
sys.path.insert(0,'/run/tools')
from rpcs3ctl import PineClient
from rpcs3_assist_probe import player_snapshot,process_identity
from rpcs3_mission_target import current_target
from rpcs3_mission_aim import read_aim_target,aim_angles
from rpcs3_transition_state import verify_peer
import struct
p=argparse.ArgumentParser();p.add_argument('--output',required=True);a=p.parse_args()
output=Path(a.output);output.mkdir(exist_ok=False)
c=PineClient(28012);stop=threading.Event();errors=[]
def aim():
 try:
  with (output/'camera.jsonl').open('x') as log:
   end=time.monotonic()+4
   while not stop.is_set() and time.monotonic()<end:
    verify_peer(28012,1176)
    if process_identity()!=(1176,1115619347):raise RuntimeError('native lifetime changed')
    player,owner=player_snapshot(c,1392214017)
    target=current_target(c,1476100177,0x8108e476)
    _,pos=read_aim_target(c,dict(owner=target['owner'],address=target['entity']+0x90,definition='8108e476'))
    angles=aim_angles(player['camera']['position'],pos,4.8)
    writes=[('write32',player['angles_address']+4*i,struct.unpack('>I',struct.pack('>f',v))[0]) for i,v in enumerate(angles)]
    log.write(json.dumps(dict(time=time.time(),status='planned',player=owner,target=target['owner'],position=pos,writes=writes))+'\n');log.flush();c.write_many(writes)
    log.write(json.dumps(dict(time=time.time(),status='applied'))+'\n');log.flush();time.sleep(.06)
 except BaseException as e:errors.append(repr(e));stop.set()
t=threading.Thread(target=aim);t.start()
try:
 time.sleep(.8)
 if errors:raise RuntimeError(errors)
 subprocess.run(['python3','/run/tools/rpcs3ctl.py','screenshot','--full-screen',str(output/'original.png')],check=True,timeout=3)
finally:stop.set();t.join(timeout=2)
if errors or t.is_alive():raise RuntimeError(errors or 'aim thread not stopped')
print(json.dumps(dict(status='held_aim_original',output=str(output))))
