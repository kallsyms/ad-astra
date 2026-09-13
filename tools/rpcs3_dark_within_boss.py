#!/usr/bin/env python3
"""Assisted Gotra finisher: locate live boss, move only player, press real super.

Run after the checked Dark Within route. Requires the already charged Titan
super. Saved coordinates establish the floor, but the boss moves within it.
Every observation, player write and controller action is retained for review.
"""
import argparse,json,math,time,subprocess
from pathlib import Path
from rpcs3_visual_drive import Remote
from rpcs3_mission_route import live_context

SELECTOR='08c295f3cf0b10f4b3a6a406'

def main():
 p=argparse.ArgumentParser(description=__doc__)
 p.add_argument('--host',default='a7950x');p.add_argument('--container',required=True)
 p.add_argument('--trace',type=Path,required=True);p.add_argument('--output-dir',type=Path,required=True)
 a=p.parse_args();a.output_dir.mkdir(parents=True,exist_ok=False)
 r=Remote(a.host,a.container,'/run/tools/rpcs3ctl.py',':99')
 start=time.time();_,bubble,actor=live_context(r,a.trace,SELECTOR,since=start)
 if bubble!=64:raise RuntimeError('expected Lunar Complex')
 source="import sys; sys.path.insert(0, '/run/tools')\n"+Path(__file__).with_name('rpcs3_mission_target.py').read_text()
 try:
  target=json.loads(r.command(['python3','-c',source],capture_output=True).stdout)
 except subprocess.CalledProcessError as exc:
  raise RuntimeError(exc.stderr.decode(errors='replace')) from None
 x,y,z=target['position']
 if not(-620<x<-550 and -560<y<-490 and 59<z<68):raise RuntimeError('target outside measured final-room floor')
 position=[x,y-1.5,61.4]
 proof=dict(started_at=start,target=target,player_before=actor,requested_position=position,angles=[math.pi/2,-.65])
 (a.output_dir/'target.json').write_text(json.dumps(proof,indent=2)+'\n')
 evidence=f'/run/shots/gotra-player-{time.time_ns()}.json'
 try:
  r.ctl('memory','actor','--physics-component','auto','--expect',*actor['position'],'--position',*position,'--expect-angles',*actor['angles'],'--angles',math.pi/2,-.65,'--output',evidence)
  # Leave the destination visible before the real attack. No enemy mutation.
  time.sleep(3)
  r.shot(a.output_dir/'before-super.png')
  action=['pad','press','l2','r2','--duration',.3]
  (a.output_dir/'controller.json').write_text(json.dumps(dict(time=time.time(),command=action))+'\n')
  r.ctl(*action)
  time.sleep(4)
  r.shot(a.output_dir/'after-super.png')
 finally:
  r.ctl('pad','clear','--all')
  with (a.output_dir/'player-write.json').open('wb') as f:r.command(['cat',evidence],stdout=f)

if __name__=='__main__':main()
