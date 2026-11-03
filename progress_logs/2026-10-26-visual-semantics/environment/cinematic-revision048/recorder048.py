"""Own one lossless visual-only recorder; preflight the identical final argv."""
import argparse
import json
import os
from pathlib import Path
import signal
import subprocess
import time

ROOT=Path('/run/evidence')
META=ROOT/'setup/recording048.json'
OUTPUT=ROOT/'client/normal-original048.mkv'
LOG=ROOT/'client/recording048.log'
PROGRESS=ROOT/'client/recording-progress048.txt'


def command():
    return ['ffmpeg','-nostdin','-n','-copyts','-f','x11grab','-framerate','30',
        '-video_size','1280x720','-use_wallclock_as_timestamps','1','-i',':99.0',
        '-an','-fs','240000000','-c:v','libx264rgb','-preset','ultrafast','-crf','0','-threads','2',
        '-fps_mode','passthrough','-stats_period','0.1','-progress',str(PROGRESS),str(OUTPUT)]


def identity(pid):
    path=Path('/proc')/str(pid)
    if not path.exists():return None
    values=(path/'stat').read_text().rsplit(')',1)[1].split()
    return values[0],int(values[19]),(path/'cmdline').read_bytes()


def start():
    if META.exists() or OUTPUT.exists() or LOG.exists() or PROGRESS.exists():
        raise RuntimeError('fresh recorder paths required')
    before=time.time()
    with LOG.open('xb') as log:
        process=subprocess.Popen(command(),stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
    ident=identity(process.pid)
    if ident is None:raise RuntimeError('recorder exited before identity capture')
    value=dict(pid=process.pid,start_ticks=ident[1],before=before,after=time.time(),argv=command(),output=str(OUTPUT))
    META.write_text(json.dumps(value,indent=2)+'\n')
    return value


def stop():
    value=json.loads(META.read_text())
    if value['argv']!=command() or value['output']!=str(OUTPUT):raise RuntimeError('recorder metadata path/argv differs')
    pid=value['pid'];ident=identity(pid)
    if ident is not None and ident[0]!='Z':
        if ident[1]!=value['start_ticks'] or str(OUTPUT).encode() not in ident[2]:raise RuntimeError('recorder PID reused')
        os.kill(pid,signal.SIGINT)
        deadline=time.monotonic()+8
        while time.monotonic()<deadline:
            ident=identity(pid)
            if ident is None or ident[0]=='Z':break
            if ident[1]!=value['start_ticks']:raise RuntimeError('recorder identity changed')
            time.sleep(.05)
        else:raise RuntimeError('owned recorder did not finish')
    probe=subprocess.run(['ffprobe','-v','error','-show_streams','-show_format','-of','json',str(OUTPUT)],capture_output=True,text=True,timeout=8,check=True)
    value.update(finished=time.time(),probe=json.loads(probe.stdout))
    if not any(s['codec_type']=='video' for s in value['probe']['streams']):raise RuntimeError('no original video')
    if any(s['codec_type']=='audio' for s in value['probe']['streams']):raise RuntimeError('unexpected audio source')
    (ROOT/'setup/recording-finished048.json').write_text(json.dumps(value,indent=2)+'\n')
    return value


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action',choices=('preflight','start','stop'))
    args=parser.parse_args()
    if args.action=='start':value=start()
    elif args.action=='stop':value=stop()
    else:
        value=start();time.sleep(.5);value=stop()
        for path in (META,OUTPUT,LOG,PROGRESS,ROOT/'setup/recording-finished048.json'):
            target=ROOT/'setup'/('preflight-'+path.name)
            if target.exists():raise RuntimeError('preflight output already exists')
            path.replace(target)
        (ROOT/'setup/recorder-preflight048.json').write_text(json.dumps(dict(status='pass',actual_identical_argv=command(),video_only=True),indent=2)+'\n')
    print(json.dumps(dict(action=args.action,status='pass',pid=value['pid'])))


if __name__=='__main__':
    main()
