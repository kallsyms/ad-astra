"""CPU target compatibility: exact readers/imports/record API, no RPCS3/native."""
import argparse
from array import array
import importlib.util
import json
import os
from pathlib import Path
import signal
import subprocess
import time

OUT=Path('/out')
PRIVATE=Path('/run/private')
PREFIX=Path('/audio-tools')
report={'id':'P39-target-compat1023','started_unix':time.time(),'RPCS3_native_GPU_game_profile':False,'calls':[]}
children=[]
streams=[]

def run(argv,env=None,timeout=30):
    call=subprocess.run(argv,capture_output=True,text=True,env=env,timeout=timeout)
    report['calls'].append({'argv':argv,'returncode':call.returncode,'stdout':call.stdout,'stderr':call.stderr})
    return call


def load(path,name):
    spec=importlib.util.spec_from_file_location(name,path)
    module=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


block=None
try:
    call=run(['python3','/suite/progress_logs/2026-10-26-visual-semantics/presentation/P39-one-shot-phase-controls924.py'])
    assert call.returncode==0,call.stderr
    cases=[json.loads(line) for line in call.stdout.splitlines() if line.startswith('{')]
    assert len(cases)==14 and all(case['passed'] for case in cases)
    report['reader_control_count']=len(cases)
    for name in ['P39-natural-complete926.py','P39-source-complete927.py']:
        call=run(['python3',str(PRIVATE/name),'--help'])
        assert call.returncode==0,call.stderr
    # No emulator socket or process is mounted. Constructor only loads hashes.
    Path('/run/evidence/client001').mkdir(exist_ok=True)
    module=load(PRIVATE/'P39-source-block800.py','block800_cpu')
    args=argparse.Namespace(label='CPU-record1023',mode='CPU_only',pid=0,start_ticks=0,guardian=0)
    block=module.Block(args)
    block.reader=module.load(PRIVATE/'P39-source-readiness923.py','read923_cpu')
    source=PRIVATE/'P39-one-shot-phase-source922.json'
    import hashlib
    assert hashlib.sha256(source.read_bytes()).hexdigest()==block.reader.SOURCE_SHA
    block.source=json.loads(source.read_text())
    report['constructor_and_current_override']='PASS; no observe/request/PINE call'
    display=':99'
    log=(OUT/'xvfb1023.log').open('x');streams.append(log)
    xvfb=subprocess.Popen(['Xvfb',display,'-screen','0','1280x720x24','-nolisten','tcp'],stderr=log,stdout=log)
    children.append(xvfb)
    runtime=OUT/'runtime1023';runtime.mkdir(mode=0o700)
    config=OUT/'config1023';config.mkdir(mode=0o700)
    modules=next(PREFIX.glob('usr/lib/pulse-*/modules'))
    libraries=[PREFIX/'usr/lib/x86_64-linux-gnu',PREFIX/'usr/lib/x86_64-linux-gnu/pulseaudio',modules]
    pulse_env=dict(os.environ,LD_LIBRARY_PATH=':'.join(map(str,libraries)),XDG_RUNTIME_DIR=str(runtime),XDG_CONFIG_HOME=str(config))
    server='unix:'+str(runtime/'native')
    os.environ.update(DISPLAY=display,PULSE_SERVER=server,PULSE_SINK='d1_source')
    pulse_env.update(PULSE_SERVER=server)
    log=(OUT/'pulse1023.log').open('x');streams.append(log)
    daemon=subprocess.Popen([str(PREFIX/'usr/bin/pulseaudio'),'-n','--daemonize=no','--exit-idle-time=-1','--dl-search-path='+str(modules),'--load=module-native-protocol-unix socket='+str(runtime/'native')+' auth-anonymous=1','--load=module-null-sink sink_name=d1_source rate=48000 channels=2'],env=pulse_env,stderr=log,stdout=log)
    children.append(daemon)
    for _ in range(40):
        if (runtime/'native').exists() and Path('/tmp/.X11-unix/X99').exists():
            time.sleep(.1)
            break
        assert daemon.poll() is None and xvfb.poll() is None
        time.sleep(.05)
    call=run([str(PREFIX/'usr/bin/pactl'),'info'],env=pulse_env)
    assert call.returncode==0,call.stderr
    # The actual frozen recorder uses ffmpeg+x11grab+the d1_source.monitor.
    block.record('CPU-exact-recorder')
    tone='/audio-canary/tone1020.wav'
    call=run([str(PREFIX/'usr/bin/paplay'),'--device=d1_source',tone],env=pulse_env,timeout=10)
    assert call.returncode==0,call.stderr
    time.sleep(2.5)
    block.stop_recording()
    video=block.out/'CPU-exact-recorder.mkv'
    call=run(['ffprobe','-v','error','-show_streams','-of','json',str(video)])
    assert call.returncode==0,call.stderr
    tracks=json.loads(call.stdout)['streams']
    audio=[track for track in tracks if track['codec_type']=='audio']
    assert len(audio)==1 and audio[0]['codec_name']=='pcm_s16le'
    assert int(audio[0]['sample_rate'])==48000 and audio[0]['channels']==2
    pcm=OUT/'ffmpeg-capture1023.s16le'
    call=run(['ffmpeg','-v','error','-i',str(video),'-map','0:a:0','-f','s16le',str(pcm)])
    assert call.returncode==0,call.stderr
    data=array('h');data.frombytes(pcm.read_bytes());left=data[::2];right=data[1::2]
    active=[i for i,v in enumerate(left) if abs(v)>100]
    assert len(active)>20000
    low,high=active[0],active[-1]
    crossings=[i for i in range(low+1,high+1) if left[i-1]<=0<left[i]]
    frequency=48000*(len(crossings)-1)/(crossings[-1]-crossings[0])
    assert 430<frequency<450
    report.update(status='PASS_CPU_compatibility_only',rate=48000,channels=2,known_tone_Hz=440,observed_Hz=frequency,actual_recorder_API='P39-source-block800.Block.record',scope='No guest calls/writes, sensor request, RPCS3/native process, Cubeb input or Source/audio-effect qualification. Exact read guards and whole20s future window remain unchanged.')
except Exception as error:
    report.update(status='refused_or_failed',error=f'{type(error).__name__}: {error}')
finally:
    if block is not None:
        block.stop_recording()
    for child in reversed(children):
        if child.poll() is None:
            child.terminate();child.wait(timeout=5)
    for stream in streams:
        stream.close()
    report['finished_unix']=time.time()
    (OUT/'result1023.json').open('x').write(json.dumps(report,indent=2)+'\n')
print(json.dumps({key:value for key,value in report.items() if key!='calls'}))
raise SystemExit(0 if report['status']=='PASS_CPU_compatibility_only' else 2)
