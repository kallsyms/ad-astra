#!/usr/bin/env python3
"""Load two preconfigured Linux RPCS3 containers into a shared Tower.

Requires a running shared-Tower server, distinct RPCN/database profiles, and
tools/rpcs3ctl.py in both containers. This checks arrival, not mutual visibility.
It leaves the clients running for inspection and never changes the server DB.
"""
import argparse
import concurrent.futures
import json
from pathlib import Path
import subprocess
import sys
import time

from rpcs3_visual_drive import Remote


def check_join_identities(trace, since):
    """Catch cloned-PSID MAC collisions before waiting for a doomed fly-in."""
    clients, identities = {}, {}
    connection = -1
    for line in trace.read_text().splitlines():
        try:
            row = json.loads(line)
        except json.JSONDecodeError:
            continue
        if row.get('kind') == 'bap_connection':
            connection += 1
            clients[connection] = row.get('client', '').rsplit(':', 1)[0]
        if row.get('id') != 8 or row.get('frame_ts', 0) < since:
            continue
        payload = bytes.fromhex(row.get('payload_hex', ''))
        if len(payload) < 73 or int.from_bytes(payload[9:13], 'big') != 3:
            continue
        client = clients.get(row.get('conn_index', connection))
        if client:
            identity = payload[33:41]
            if identity in identities and identities[identity] != client:
                raise RuntimeError('clients share a platform/MAC identity; disable '
                                   'Derive MAC from PSID for cloned configs and restart RPCS3')
            identities[identity] = client


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--host', required=True)
    parser.add_argument('--container', action='append', required=True,
                        help='world host first, then guest; exactly two')
    parser.add_argument('--join-existing', action='store_true',
                        help='launch one guest into an already running shared Tower')
    parser.add_argument('--from-screen', choices=['title', 'orbit'], default='title',
                        help='starting screen for --join-existing')
    parser.add_argument('--remote-trace', required=True,
                        help='absolute path to server decrypted_bap.jsonl on SSH host')
    parser.add_argument('--output-dir', type=Path, required=True)
    parser.add_argument('--boot-path', help='optional common ELF path inside containers')
    parser.add_argument('--rpcs3', default='/run/rpcs3')
    parser.add_argument('--qt-plugin-path', help='Qt platform plugins for a standalone custom build')
    parser.add_argument('--startup-timeout', type=float, default=900)
    args = parser.parse_args()
    expected = 1 if args.join_existing else 2
    if len(args.container) != expected or len(set(args.container)) != expected:
        parser.error('provide one container with --join-existing, otherwise two distinct containers')
    if args.from_screen != 'title' and (not args.join_existing or args.boot_path):
        parser.error('--from-screen orbit requires --join-existing and an already running emulator')
    if not args.remote_trace.startswith('/'):
        parser.error('--remote-trace must be absolute')
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    remotes = [Remote(args.host, name, '/run/tools/rpcs3ctl.py', ':99')
               for name in args.container]
    trace = out / 'decrypted_bap.jsonl'
    children = []
    result = {'status': 'failed', 'host': args.host, 'containers': args.container,
              'started_at': time.time(), 'mutual_visibility_verified': False}

    def sync_trace():
        subprocess.run(['rsync', '-a', '--', f'{args.host}:{args.remote_trace}', str(trace)],
                       check=True, capture_output=True, timeout=30)
        check_join_identities(trace, result['started_at'])

    def flow(index, stage, extra=()):
        command = [sys.executable, str(Path(__file__).with_name('rpcs3_tower_setup.py')),
                   '--host', args.host, '--container', args.container[index],
                   '--trace', str(trace), '--output-dir', str(out / stage), *extra]
        log = (out / (stage + '.log')).open('w')
        try:
            child = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT)
        finally:
            log.close()
        children.append(child)
        return child

    def await_flows(flows):
        while True:
            sync_trace()
            states = [p.poll() for p in flows]
            if any(code not in (None, 0) for code in states):
                raise RuntimeError('menu/arrival flow failed; inspect stage logs and screenshots')
            if all(code == 0 for code in states):
                return
            time.sleep(2)

    try:
        if args.boot_path:
            def boot(remote):
                status = json.loads(remote.ctl('status').stdout)
                if status.get('processes'):
                    raise RuntimeError('container already has RPCS3 running; stop it explicitly first')
                command = ['python3', remote.control, 'start', '--rpcs3', args.rpcs3,
                           '--boot-path', args.boot_path, '--log', '/run/shots/shared-tower-start.log',
                           '--wait-pine', '20']
                if args.qt_plugin_path:
                    command = ['env', f'QT_QPA_PLATFORM_PLUGIN_PATH={args.qt_plugin_path}', *command]
                remote.command(command, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
            with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
                list(pool.map(boot, remotes))
        # Initial compilation reports PINE shutdown. Wait without sending inputs.
        deadline = time.monotonic() + args.startup_timeout
        while True:
            ready = []
            for remote in remotes:
                try:
                    running = json.loads(remote.ctl('pine', 'status').stdout)['status'] == 'running'
                    ready.append(running)
                    if not running and not json.loads(remote.ctl('status').stdout).get('processes'):
                        raise RuntimeError(f'{remote.container}: RPCS3 exited during startup; inspect its launch log')
                except (subprocess.SubprocessError, ValueError, KeyError):
                    ready.append(False)
            if all(ready):
                break
            if time.monotonic() >= deadline:
                raise RuntimeError('RPCS3 startup/compilation timeout')
            time.sleep(3)
        sync_trace()
        if args.join_existing:
            await_flows([flow(0, 'guest-tower', ['--from-screen', args.from_screen])])
        else:
            await_flows([flow(0, 'host-tower'), flow(1, 'guest-orbit', ['--stop-at-orbit'])])
            await_flows([flow(1, 'guest-tower', ['--from-screen', 'orbit'])])
        for index, remote in enumerate(remotes):
            remote.shot(out / f'player-{index + 1}.png')
            pose = json.loads(remote.ctl('memory', 'pose').stdout)
            (out / f'player-{index + 1}-pose.json').write_text(json.dumps(pose, indent=2) + '\n')
        result['status'] = 'in_world' if args.join_existing else 'both_in_world'
    except (Exception, KeyboardInterrupt) as exc:
        result['error'] = str(exc)
    finally:
        for child in children:
            if child.poll() is None:
                child.terminate()
                try:
                    child.wait(timeout=10)
                except subprocess.TimeoutExpired:
                    child.kill()
                    child.wait()
        for remote in remotes:
            try:
                remote.ctl('pad', 'clear', '--all')
            except Exception:
                pass
        result['finished_at'] = time.time()
        (out / 'summary.json').write_text(json.dumps(result, indent=2) + '\n')
        print(json.dumps(result), flush=True)
    return 0 if result['status'] in ('in_world', 'both_in_world') else 1


if __name__ == '__main__':
    raise SystemExit(main())
