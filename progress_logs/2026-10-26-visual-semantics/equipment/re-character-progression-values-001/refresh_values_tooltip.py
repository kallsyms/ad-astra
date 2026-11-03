"""Matched ordinary hover refresh for the three reviewed current reputation phases."""
import argparse, datetime, json, subprocess, time
from pathlib import Path

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/equipment')
CASE=ROOT/'evidence/cases/eq-character-progression-values-001/trial-001'
CLIENT='d1-visual-semantics-equipment-20261026-client'
BASE=['docker','exec','-e','DISPLAY=:99',CLIENT,'python3','/run/world_control.py']
phase=argparse.ArgumentParser();phase.add_argument('phase',choices=['A','B','A2']);name=phase.parse_args().phase
receipt=json.loads((CASE/(name+'-receipt.json')).read_text())
assert receipt['status']=='written' and receipt['result']['whole_selected_progression_write_completed']
with (CASE/'client'/(name+'-refresh-journal.jsonl')).open('x') as journal:
 def control(args):
  started=datetime.datetime.now(datetime.timezone.utc).isoformat()
  result=subprocess.run(BASE+args,capture_output=True,text=True)
  journal.write(json.dumps({'started':started,'ended':datetime.datetime.now(datetime.timezone.utc).isoformat(),'argv':BASE+args,'returncode':result.returncode,'stdout':result.stdout,'stderr':result.stderr})+'\n');journal.flush()
  assert result.returncode==0,result.stderr
 control(['pad','stick','left','--x','0','--y','-0.8','--duration','0.35'])
 time.sleep(.6)
 control(['pad','stick','left','--x','0','--y','0.8','--duration','0.35'])
 for i in (1,2):
  time.sleep(3)
  control(['screenshot',f'/run/evidence/cases/eq-character-progression-values-001/trial-001/client/{name}-settled00{i}.png','--full-screen'])
 print(json.dumps({'phase':name,'matched_hover_refresh_completed':True,'two_original_screenshots':True}))
