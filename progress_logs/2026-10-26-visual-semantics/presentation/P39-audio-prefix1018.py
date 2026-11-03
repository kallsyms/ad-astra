"""Prepare isolated Pulse dependencies in RAM; synthetic transport canary only."""
from array import array
import hashlib
import json
import math
import os
from pathlib import Path
import shutil
import signal
import struct
import subprocess
import time
import wave

ROOT=Path('/work')
PREFIX=ROOT/'audio-root1018'
DOWNLOADS=ROOT/'downloads1018'
RUNTIME=ROOT/'runtime1018'
CONFIG=ROOT/'config1018'
report={'id':'P39-audio-prefix1018','started_unix':time.time(),'native_GPU_game_profile':False,'events':[]}

def run(argv,timeout=90,env=None):
    call=subprocess.run(argv,capture_output=True,text=True,timeout=timeout,env=env)
    report['events'].append({'argv':argv,'returncode':call.returncode,'stdout':call.stdout,'stderr':call.stderr})
    return call


daemon=None
capture=None
log=None
pcm=None
try:
    assert shutil.disk_usage(ROOT).free > 100_000_000
    for path in [PREFIX,DOWNLOADS,RUNTIME,CONFIG]:
        path.mkdir(mode=0o700,exist_ok=False)
    env=dict(os.environ,LC_ALL='C',DEBIAN_FRONTEND='noninteractive')
    call=run(['apt-get','update','-qq'],env=env)
    assert call.returncode==0,call.stderr
    call=run(['apt-get','-y','--download-only','-o','Dir::Cache::archives='+str(DOWNLOADS),
              'install','--no-install-recommends','pulseaudio','pulseaudio-utils'],env=env)
    assert call.returncode==0,call.stderr
    packages=sorted(DOWNLOADS.glob('*.deb'))
    assert packages
    report['packages']=[]
    for path in packages:
        call=run(['dpkg-deb','-x',str(path),str(PREFIX)])
        assert call.returncode==0,call.stderr
        report['packages'].append({'name':path.name,'bytes':path.stat().st_size,
                                   'sha256':hashlib.sha256(path.read_bytes()).hexdigest()})
    library_dirs=[PREFIX/'usr/lib/x86_64-linux-gnu',PREFIX/'usr/lib/x86_64-linux-gnu/pulseaudio',
                  PREFIX/'lib/x86_64-linux-gnu']
    library_dirs=[path for path in library_dirs if path.exists()]
    module=PREFIX/'usr/lib/pulse-15.99.1+dfsg1/modules'
    if not module.exists():
        candidates=list(PREFIX.glob('usr/lib/pulse-*/modules'))
        assert len(candidates)==1
        module=candidates[0]
    pulse=PREFIX/'usr/bin/pulseaudio'
    utilities={name:PREFIX/'usr/bin'/name for name in ['pactl','paplay','parec']}
    assert pulse.exists() and all(path.exists() for path in utilities.values())
    env.update(LD_LIBRARY_PATH=':'.join(map(str,library_dirs)),XDG_RUNTIME_DIR=str(RUNTIME),
               XDG_CONFIG_HOME=str(CONFIG),PULSE_SERVER='unix:'+str(RUNTIME/'native'))
    call=run(['ldd',str(pulse)],env=env)
    assert call.returncode==0 and 'not found' not in call.stdout,call.stdout
    log=(ROOT/'pulse1018.log').open('x')
    argv=[str(pulse),'-n','--daemonize=no','--exit-idle-time=-1',
          '--dl-search-path='+str(module),'--load=module-native-protocol-unix socket='+str(RUNTIME/'native')+' auth-anonymous=1',
          '--load=module-null-sink sink_name=d1_source225 rate=48000 channels=2']
    report['daemon_argv']=argv
    daemon=subprocess.Popen(argv,env=env,stdout=subprocess.DEVNULL,stderr=log)
    for _ in range(40):
        assert daemon.poll() is None,'Pulse daemon ended early'
        if (RUNTIME/'native').exists():
            break
        time.sleep(.05)
    call=run([str(utilities['pactl']),'info'],env=env)
    assert call.returncode==0,call.stderr
    tone=ROOT/'tone1018.wav'
    samples=array('h')
    for index in range(14400):
        value=int(3000*math.sin(2*math.pi*440*index/48000))
        samples.extend([value,value])
    with wave.open(str(tone),'wb') as stream:
        stream.setnchannels(2);stream.setsampwidth(2);stream.setframerate(48000)
        stream.writeframes(samples.tobytes())
    pcm=(ROOT/'capture1018.s16le').open('xb')
    capture=subprocess.Popen([str(utilities['parec']),'--device=d1_source225.monitor','--rate=48000',
                              '--channels=2','--format=s16le','--raw'],env=env,stdout=pcm,stderr=subprocess.DEVNULL)
    time.sleep(.15)
    call=run([str(utilities['paplay']),'--device=d1_source225',str(tone)],timeout=10,env=env)
    assert call.returncode==0,call.stderr
    time.sleep(.15)
    capture.terminate();capture.wait(timeout=3);pcm.close();pcm=None
    recorded=array('h');recorded.frombytes((ROOT/'capture1018.s16le').read_bytes())
    left=list(recorded[::2]);right=list(recorded[1::2])
    active=[index for index,value in enumerate(left) if abs(value)>100]
    assert len(active)>8000
    low,high=active[0],active[-1]
    crossings=[i for i in range(low+1,high+1) if left[i-1]<=0<left[i]]
    frequency=48000*(len(crossings)-1)/(crossings[-1]-crossings[0])
    difference=max(abs(a-b) for a,b in zip(left[low:high],right[low:high]))
    assert 430<frequency<450 and difference<=2,(frequency,difference)
    report.update(status='PASS_transport_only',rate=48000,channels=2,format='s16le',
                  synthetic_Hz=440,observed_Hz=frequency,channel_max_difference=difference,
                  sample_frames=len(left),prefix_bytes=sum(p.stat().st_size for p in PREFIX.rglob('*') if p.is_file()),
                  module_path=str(module),library_dirs=list(map(str,library_dirs)),
                  scope='Synthetic known tone proves isolated daemon/monitor/capture compatibility only. No game Cubeb stream, event firing, Source field or audible spatial result is inferred.')
except Exception as error:
    report.update(status='refused_or_failed',error=f'{type(error).__name__}: {error}')
finally:
    if capture is not None and capture.poll() is None:
        capture.terminate();capture.wait(timeout=3)
    if pcm is not None:
        pcm.close()
    if daemon is not None:
        if daemon.poll() is None:
            daemon.terminate();daemon.wait(timeout=3)
        report['daemon_exit']=daemon.returncode
    if log is not None:
        log.close()
    report['finished_unix']=time.time()
    (ROOT/'result1018.json').open('x').write(json.dumps(report,indent=2)+'\n')
print(json.dumps({key:value for key,value in report.items() if key not in ['events','packages']}))
raise SystemExit(0 if report['status']=='PASS_transport_only' else 2)
