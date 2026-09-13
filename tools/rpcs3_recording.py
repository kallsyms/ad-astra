#!/usr/bin/env python3
"""Record a headless RPCS3 session; discard failed trial videos explicitly.

Metadata owns one recorder PID and one remote directory. Recordings are capped
at 30 minutes and video-only unless a dedicated Pulse monitor is specified.
"""
import argparse
import json
from pathlib import Path
import time

from rpcs3_visual_drive import Remote


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('action', choices=['start', 'finish', 'discard'])
    p.add_argument('--metadata', type=Path, required=True)
    p.add_argument('--host', default='a7950x')
    p.add_argument('--container', default='d1-bubble-20260910b')
    p.add_argument('--output', type=Path)
    p.add_argument('--audio-server')
    p.add_argument('--audio-monitor', help='Dedicated game sink .monitor; never a microphone')
    a = p.parse_args()
    if a.action == 'start':
        if a.metadata.exists():
            p.error('metadata already exists')
        if bool(a.audio_server) != bool(a.audio_monitor):
            p.error('audio requires both server and dedicated monitor')
        if a.audio_monitor and not a.audio_monitor.endswith('.monitor'):
            p.error('audio source must be a dedicated sink monitor')
        r = Remote(a.host, a.container, '/run/tools/rpcs3ctl.py', ':99')
        if r.ctl('pine', 'id').stdout.decode().strip().strip('"') != 'NPUB31202':
            raise RuntimeError('expected Destiny before recording')
        directory = f'/run/shots/d1-recording-{time.time_ns()}'
        r.command(['mkdir', directory])
        capture = directory+'/capture.mkv'
        command = ['ffmpeg', '-hide_banner', '-nostdin', '-y', '-thread_queue_size', '1024',
                   '-f', 'x11grab', '-framerate', '30', '-video_size', '1280x720', '-i', ':99.0']
        if a.audio_monitor:
            command += ['-thread_queue_size', '1024', '-f', 'pulse', '-server', a.audio_server,
                        '-ac', '2', '-i', a.audio_monitor]
        command += ['-t', '1800', '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '20',
                    '-pix_fmt', 'yuv420p']
        command += (['-c:a', 'aac', '-b:a', '160k', '-af', 'aresample=async=1:first_pts=0']
                    if a.audio_monitor else ['-an'])
        command += [capture]
        spawn = '''import json,subprocess,sys
with open(sys.argv[2],'wb') as log:
 p=subprocess.Popen(json.loads(sys.argv[1]),stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
print(p.pid)
'''
        pid = int(r.command(['python3', '-c', spawn, json.dumps(command), directory+'/ffmpeg.log'], capture_output=True).stdout)
        d = dict(status='recording', host=a.host, container=a.container, directory=directory,
                 capture=capture, pid=pid, started_at=time.time(), audio_monitor=a.audio_monitor)
    else:
        d = json.loads(a.metadata.read_text())
        if d['status'] != 'recording':
            p.error('recording already finalized')
        directory = d['directory']
        if not directory.startswith('/run/shots/d1-recording-') or not directory.rsplit('-', 1)[-1].isdigit() or d['capture'] != directory+'/capture.mkv':
            p.error('invalid recorder paths')
        if a.action == 'finish' and (a.output is None or a.output.exists()):
            p.error('finish requires a new output path')
        r = Remote(d['host'], d['container'], '/run/tools/rpcs3ctl.py', ':99')
        stop = '''import os,signal,sys,time
from pathlib import Path
pid=int(sys.argv[1]);proc=Path('/proc')/str(pid)
if proc.exists() and proc.joinpath('stat').read_text().split()[2]!='Z':
 assert sys.argv[2].encode() in proc.joinpath('cmdline').read_bytes(), 'recorder PID changed'
 os.kill(pid,signal.SIGINT)
 for _ in range(100):
  if not proc.exists() or proc.joinpath('stat').read_text().split()[2]=='Z':break
  time.sleep(.1)
 else:raise RuntimeError('recorder did not finish')
'''
        r.command(['python3', '-c', stop, str(d['pid']), d['capture']])
        log = r.command(['cat', directory+'/ffmpeg.log'], capture_output=True).stdout
        a.metadata.with_suffix('.ffmpeg.log').write_bytes(log)
        if a.action == 'finish':
            movie = directory+'/movie.mp4'
            r.command(['ffmpeg', '-hide_banner', '-loglevel', 'error', '-y', '-i', d['capture'],
                       '-c', 'copy', '-movflags', '+faststart', movie])
            probe = json.loads(r.command(['ffprobe', '-v', 'error', '-show_streams', '-show_format', '-of', 'json', movie], capture_output=True).stdout)
            if not any(s['codec_type'] == 'video' for s in probe['streams']):
                raise RuntimeError('recording has no video')
            a.output.parent.mkdir(parents=True, exist_ok=True)
            with a.output.open('xb') as f:
                r.command(['cat', movie], stdout=f)
            d.update(status='exported', output=str(a.output.resolve()), probe=probe)
            r.command(['rm', '--', d['capture'], movie])
        else:
            r.command(['rm', '-f', '--', d['capture'], directory+'/movie.mp4'])
            d['status'] = 'failed-video-deleted'
        d['finished_at'] = time.time()
    a.metadata.parent.mkdir(parents=True, exist_ok=True)
    a.metadata.write_text(json.dumps(d, indent=2)+'\n')
    print(json.dumps({k: d[k] for k in ('status', 'pid', 'directory')}))


if __name__ == '__main__':
    main()
