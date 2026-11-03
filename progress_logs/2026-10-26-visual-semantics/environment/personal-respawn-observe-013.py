"""Arm the already-preflighted recorder/readers, then one known guarded hop."""
import importlib.util
import json
import subprocess
import sys
import time
from pathlib import Path
ROOT=Path('/run/evidence/personal-respawn-cold013-A1')
def load(name,path):
    spec=importlib.util.spec_from_file_location(name,path)
    module=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module
def write_new(path,value):
    with path.open('x') as output: json.dump(value,output,indent=2);output.write('\n')
def start_ticks(pid): return int(Path(f'/proc/{pid}/stat').read_text().split(') ',1)[1].split()[19])
recorder=load('recorder',ROOT/'setup/recorder.py')
command=recorder.recording_command()
preflight=json.loads((ROOT/'setup/recorder-preflight.json').read_text())
assert command==preflight['command'] and preflight['passed']
assert not (ROOT/'client/normal-original.mkv').exists() and not (ROOT/'client/recording-progress.txt').exists()
gate=json.loads((ROOT/'native/value-gate.json').read_text())
assert gate['status']=='qualified' and gate['effective']['normal_seconds']==gate['current_s01_mirror']['normal_seconds']==3
movie_log=(ROOT/'client/normal-ffmpeg.log').open('x')
movie=subprocess.Popen(command,stdout=movie_log,stderr=subprocess.STDOUT,start_new_session=True)
movie_log.close()
write_new(ROOT/'setup/recording-process.json',{'pid':movie.pid,'start_ticks':start_ticks(movie.pid),'start_unix':time.time(),'argv':command,'preflight_exact':True})
args=[sys.executable,str(ROOT/'setup/client.py'),'observe','--counter-reader',str(ROOT/'setup/reader.py'),'--effective-reader',str(ROOT/'setup/effective-010.py'),'--mirror-reader',str(ROOT/'setup/mirror.py'),'--binding',str(ROOT/'native/binding.json'),'--output',str(ROOT/'native/death-samples.jsonl'),'--expected','3','--siblings-sha',gate['effective']['siblings_sha256'],'--mirror-siblings-sha',gate['current_s01_mirror']['siblings_sha256'],'--variable-hash',str(gate['current_s01_mirror']['variable_state_hash']),'--screens',str(ROOT/'client/death-screens'),'--seconds','210']
reader_log=(ROOT/'setup/observe-execution.log').open('x')
reader=subprocess.Popen(args,stdout=reader_log,stderr=subprocess.STDOUT,start_new_session=True)
reader_log.close()
write_new(ROOT/'setup/observer-process.json',{'pid':reader.pid,'start_ticks':start_ticks(reader.pid),'start_unix':time.time(),'argv':args,'memory_writes':0,'controller_inputs':0})
time.sleep(0.3)
assert movie.poll() is None and reader.poll() is None,'Recorder/sampler exited before hop'
ctl=[sys.executable,'/run/tools/rpcs3ctl.py']
result=subprocess.run(ctl+['memory','actor','--physics-component','auto'],capture_output=True,text=True,timeout=20)
write_new(ROOT/'setup/hop-before-read.json',{'time':time.time(),'returncode':result.returncode,'stdout':result.stdout,'stderr':result.stderr})
assert result.returncode==0,result.stderr
actor=json.loads(result.stdout)
assert actor['uuid']=='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
# Exact last hop of checked-in restoration_opening_revisit.json, already used006.
position=[-79.35233306884766,-653.9296264648438,6.629633903503418]
angles=[2.282482862472534,1.9270316897745943e-7]
raw=ctl+['memory','actor','--physics-component','auto','--expect',*actor['position'],'--expect-angles',*actor['angles'],'--position',*position,'--angles',*angles,'--output',str(ROOT/'native/crashed-ship-hop-write.json')]
argv=[format(value,'.17f') if isinstance(value,float) else str(value) for value in raw]
before=time.time();hop=subprocess.run(argv,capture_output=True,text=True,timeout=20)
write_new(ROOT/'setup/hop-command.json',{'start_unix':before,'end_unix':time.time(),'argv':argv,'returncode':hop.returncode,'stdout':hop.stdout,'stderr':hop.stderr,'provenance':'tools/input_examples/routes/restoration_opening_revisit.json crashed-ship-prompt; no interaction'})
assert hop.returncode==0,'Hop failed; do not retry a possible write'
journal=json.loads((ROOT/'native/crashed-ship-hop-write.json').read_text())
assert journal['status']=='applied'
print(json.dumps({'status':'original video and readonly observer active; known hop applied','movie_pid':movie.pid,'observer_pid':reader.pid,'time':time.time(),'no_attack_or_interaction':True}),flush=True)
