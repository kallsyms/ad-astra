#!/usr/bin/env python3
# /// script
# dependencies = ["Pillow"]
# ///
"""Record the in-world Guardian route continuously, with pauses and extra shots.

Start the server, headless RPCS3 and deterministic intro setup first. Audio must
already be routed to a dedicated Pulse sink; this script records its monitor.
It never cuts or accelerates gameplay. Per-run routes and evidence are retained.
"""
import argparse
import json
from pathlib import Path
import re
import subprocess
import sys
import time

from rpcs3_visual_drive import Remote
from rpcs3_mission_route import live_context, validate_route
from rpcs3_memory_drive import inspect_npc_label
from verify_guardian_weapon import evidence


def recording_route(source, pause=3):
    route = json.loads(json.dumps(source))
    validate_route(route)
    if pause < 3 or pause > 30:
        raise ValueError('recording pause must be 3..30 seconds')
    for hop in route['hops']:
        hop['actions'].insert(0, dict(kind='wait', control='none', x=0, y=0, seconds=pause))
        hop['dwell_seconds'] = max(pause, hop.get('dwell_seconds', 2))
    validate_route(route)
    route['validation'] = 'Recording variant: base actions retained, pause after every relocation and movement.'
    return route


def fired_ammo(previous, text):
    """A short automatic-rifle press can fire more than one round."""
    if not re.fullmatch(r'\d{1,2}', text.strip()):
        raise ValueError('loaded ammunition is not readable')
    current = int(text.strip())
    if not 1 <= previous-current <= 3:
        raise ValueError('expected one to three rounds fired by a short trigger press')
    return current


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--container', required=True)
    ap.add_argument('--host', default='a7950x')
    ap.add_argument('--trace', required=True, type=Path)
    ap.add_argument('--db', required=True, type=Path)
    ap.add_argument('--output-dir', required=True, type=Path)
    ap.add_argument('--route', type=Path, default=Path('tools/input_examples/routes/guardian_first_weapon.json'))
    ap.add_argument('--audio-server', required=True, help='Pulse server reachable inside the container')
    ap.add_argument('--audio-source', required=True, help='Dedicated game sink monitor, never a microphone')
    args = ap.parse_args()
    out = args.output_dir
    out.mkdir(parents=True, exist_ok=False)
    r = Remote(args.host, args.container, '/run/tools/rpcs3ctl.py', ':99')
    route = recording_route(json.loads(args.route.read_text()))
    route_file = out/'recording-route.json'
    route_file.write_text(json.dumps(route, indent=2)+'\n')
    conn, bubble, actor = live_context(r, args.trace, route['selector_hex'])
    if bubble != route['hops'][0]['from_bubble'] or actor['uuid'] != route['game_uuid']:
        raise RuntimeError('finish deterministic intro setup before recording')
    remote_dir = f'/run/shots/guardian-video-{time.time_ns()}'
    r.command(['mkdir', remote_dir])
    capture = remote_dir+'/capture.mkv'
    log = remote_dir+'/ffmpeg.log'
    command = ['ffmpeg', '-hide_banner', '-nostdin', '-y',
        '-thread_queue_size', '1024', '-f', 'x11grab', '-framerate', '30',
        '-video_size', '1280x720', '-i', ':99.0',
        '-thread_queue_size', '1024', '-f', 'pulse', '-server', args.audio_server,
        '-ac', '2', '-i', args.audio_source,
        '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '18', '-pix_fmt', 'yuv420p',
        '-c:a', 'aac', '-b:a', '160k', '-af', 'aresample=async=1:first_pts=0', capture]
    spawn = """import json,subprocess,sys
with open(sys.argv[2],'wb') as log:
 p=subprocess.Popen(json.loads(sys.argv[1]),stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
print(p.pid)
"""
    pid = int(r.command(['python3', '-c', spawn, json.dumps(command), log], capture_output=True).stdout)
    summary = dict(status='failed', recording_started_at=time.time(), recorder_pid=pid,
                   remote_directory=remote_dir, pauses_seconds=3, extra_shots=[])
    try:
        time.sleep(3)
        r.command(['python3', '-c',
                   "import pathlib,sys; p=pathlib.Path('/proc')/sys.argv[1]; "
                   "assert p.exists() and p.joinpath('stat').read_text().split()[2]!='Z', 'recorder exited'; "
                   "assert sys.argv[2].encode() in p.joinpath('cmdline').read_bytes(), 'recorder PID changed'",
                   str(pid), capture])
        result = subprocess.run([sys.executable, str(Path(__file__).with_name('rpcs3_mission_route.py')),
            'replay', str(route_file), '--host', args.host, '--container', args.container,
            '--trace', str(args.trace), '--output-dir', str(out/'route')])
        if result.returncode:
            raise RuntimeError('route failed; partial recording retained')
        grant = evidence(args.trace, args.db)
        (out/'grant-check.json').write_text(json.dumps(grant, indent=2)+'\n')
        if not grant['grant_verified']:
            raise RuntimeError('rifle grant/equip not verified')
        ammo = 24  # The route verifies the first test shot at this count.
        for n in (1, 2):
            live_context(r, args.trace, route['selector_hex'], conn)
            action = dict(button='r1', seconds=.2, started_at=time.time())
            r.ctl('pad', 'press', 'r1', '--duration', '.2')
            action['ended_at'] = time.time()
            summary['extra_shots'].append(action)
            time.sleep(3)
            shot = out/f'extra-shot-{n}.png'
            r.shot(shot)
            check = inspect_npc_label(shot, str(ammo-1), args.host, [.135,.82,.173,.87])
            action['ammo_check'] = check
            current = fired_ammo(ammo, check['text'])
            action.update(ammo_before=ammo, ammo_after=current, rounds_fired=ammo-current)
            ammo = current
        time.sleep(3)
        live_context(r, args.trace, route['selector_hex'], conn)
        summary['status'] = 'recorded_and_verified'
    except (Exception, KeyboardInterrupt) as exc:
        summary['error'] = str(exc)
    finally:
        try:
            r.ctl('pad', 'clear', '--all')
        except Exception as exc:
            summary['cleanup_error'] = str(exc)
        # Preserve gameplay results even if transfer or encoder finalization fails.
        (out/'recording-summary.json').write_text(json.dumps(summary, indent=2)+'\n')
        stop = """import os,signal,sys,time
pid=int(sys.argv[1]); proc='/proc/'+str(pid)
if os.path.exists(proc) and open(proc+'/stat').read().split()[2]!='Z':
 cmd=open(proc+'/cmdline','rb').read()
 if sys.argv[2].encode() not in cmd: raise RuntimeError('recorder PID identity changed')
 os.kill(pid,signal.SIGINT)
 for _ in range(100):
  if not os.path.exists(proc) or open(proc+'/stat').read().split()[2]=='Z': break
  time.sleep(.1)
 else: raise RuntimeError('recorder did not finish')
"""
        r.command(['python3', '-c', stop, str(pid), capture])
        final = remote_dir+'/a-guardian-rises.mp4'
        r.command(['ffmpeg', '-hide_banner', '-loglevel', 'error', '-y', '-i', capture,
                   '-c', 'copy', '-movflags', '+faststart', final])
        for src, dest in [(final, out/'a-guardian-rises.mp4'), (log, out/'ffmpeg.log')]:
            with dest.open('wb') as f:
                r.command(['cat', src], stdout=f)
        probe = r.command(['ffprobe', '-v', 'error', '-show_streams', '-show_format',
                           '-of', 'json', final], capture_output=True)
        (out/'ffprobe.json').write_bytes(probe.stdout)
        summary['finished_at'] = time.time()
        (out/'recording-summary.json').write_text(json.dumps(summary, indent=2)+'\n')
        print(json.dumps(summary), flush=True)
    return 0 if summary['status'] == 'recorded_and_verified' else 1


if __name__ == '__main__':
    raise SystemExit(main())
