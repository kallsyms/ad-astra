"""Run the already prepared B reentry checks/window/closure without prep gaps."""
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys
import time

HERE = Path(__file__).resolve().parent
REMOTE = '/home/nickgregory/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083'
OUT = '/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083/runtime-B/evidence/client/reentry1/client'
CLIENT = 'd614a6c6eeb6ce03a0f15254086c2cba372d808e27f5312214aa91515236c7e7'


def remote(argv, timeout=120):
    result = subprocess.run(['ssh', 'a3950x', shlex.join(argv)], capture_output=True, text=True, timeout=timeout)
    print(json.dumps(dict(command=argv[:3], exit=result.returncode, stderr=result.stderr[-1200:])), flush=True)
    result.check_returncode()
    return result.stdout


def main():
    summary = dict(started=time.time(), phase='B', attempt='preserved B restart088 after wrapper-directory refusal')
    try:
        process = json.loads(remote(['docker', 'exec', CLIENT, 'env', 'PYTHONPATH=/run/tools', 'python3', '-c',
            'import json;from rpcs3_assist_probe import process_identity;print(json.dumps(process_identity()))']))
        assert len(process) == 2 and all(isinstance(value, int) and value > 0 for value in process)
        remote(['python3', '-c', 'from pathlib import Path; import sys; p=Path(sys.argv[1]); assert p.is_dir(); assert not any(p.iterdir())', OUT])
        ready = False
        for index in range(15):
            args = ['docker', 'exec', CLIENT, 'env', 'PYTHONPATH=/run/tools:/run/observer', 'python3',
                '/run/observer/read_crota_binding023.py', '--pid', str(process[0]), '--start-ticks', str(process[1]),
                '--output', '/run/evidence/reentry1/client/arrival-' + str(index) + '.jsonl']
            wrapper = 'import sys;sys.path[:0]=[sys.argv[1]];import control083;print(control083.execute("B",sys.argv[2:]))'
            result = subprocess.run(['ssh', 'a3950x', shlex.join(['python3', '-c', wrapper, REMOTE, *args[3:]])], capture_output=True, text=True, timeout=12)
            print(json.dumps(dict(arrival=index, exit=result.returncode, stderr=result.stderr[-1000:])), flush=True)
            if result.returncode == 0:
                ready = True
                break
            time.sleep(2)
        assert ready, 'bounded ordinary entrance did not qualify'
        identity = Path('.d1/runlogs/cold-s01-boolean083/B-reentry-original083.json')
        subprocess.run([sys.executable, str(HERE / 'capture083.py'), 'B', '--host', 'a3950x',
            '--trace', '/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083/runtime-B/evidence/server/traces-restart088/decrypted_bap.jsonl',
            '--elf', '.d1/ps3-capture/EBOOT.1.24.ca.elf', '--output', str(identity)], check=True)
        subprocess.run(['scp', str(identity), 'a3950x:' + OUT + '/identity-before-world083.json'], check=True)
        summary['originals_sha256'] = hashlib.sha256(identity.read_bytes()).hexdigest()
        for label in ('inspect', 'capture'):
            remote(['python3', REMOTE + '/input/request_reentry083.py', label, 'B'])
        preparation = subprocess.run(['ssh', 'a3950x', shlex.join(['python3', REMOTE + '/input/prepare_death_reentry083.py', 'B'])], capture_output=True, text=True, timeout=45)
        if preparation.returncode:
            # The successor itself verifies the retained last refusal is exactly clock_ready.
            remote(['python3', REMOTE + '/input/reread_clock_reentry083.py'])
        remote(['env', 'COLD083_PHASE=B', 'python3', REMOTE + '/input/window_reentry083.py'])
        summary['window_completed'] = True
    except BaseException as error:
        summary['primary_error'] = repr(error)
        raise
    finally:
        # Never leave a failed preparation parked in-world for analysis.
        close = r"""from pathlib import Path
import json,sys,fcntl,subprocess,time,hashlib
r=Path(sys.argv[1]);sys.path[:0]=[str(r),str(r/'input')]
import control083
out=Path(sys.argv[2]);v={'time':time.time()}
with (r/'controller083.lock').open('a') as f:
 fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB)
 control083.ctl('B','pad','clear','--all')
 control083.execute('B',['/bin/bash','-lc','xdotool keyup Left Right Up Down Return space Shift_L Shift_R Control_L Control_R Alt_L Alt_R'])
 control083.ctl('B','stop');v['native_after']=json.loads(control083.ctl('B','status'))
 assert v['native_after']['processes']==[] and v['native_after']['tracked_pid'] is None
 v['containers']={}
 for role in ('client','server'):
  a=control083.metadata('B',role);subprocess.run(['docker','stop','-t','15',a['Id']],check=True,stdout=subprocess.DEVNULL)
  s=control083.metadata('B',role)['State'];assert s['Pid']==0 and not s['OOMKilled']
  v['containers'][role]={'id':a['Id'],'state':s}
receipt=r/'runtime-B/closure-restart088.json'
with receipt.open('x') as f:f.write(json.dumps(v,indent=2)+'\n')
result={'closure_path':str(receipt),'closure_sha256':hashlib.sha256(receipt.read_bytes()).hexdigest()}
try:
 copy=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083/runtime-B/evidence/restart088/closure-restart088.json')
 with copy.open('xb') as f:f.write(receipt.read_bytes())
 assert copy.read_bytes()==receipt.read_bytes()
 result['nas_copy']=str(copy)
except Exception as error:result['nas_copy_error']=repr(error)
print(json.dumps(result))
"""
        cleanup_error = None
        try:
            summary['closure'] = remote(['python3', '-c', close, REMOTE, OUT])
        except Exception as error:
            cleanup_error = error
            summary['cleanup_error'] = repr(error)
        finally:
            summary['finished'] = time.time()
            Path('.d1/runlogs/cold-s01-boolean083/reentry-execution-restart088.json').write_text(json.dumps(summary, indent=2) + '\n')
        if cleanup_error is not None and 'primary_error' not in summary:
            raise cleanup_error


if __name__ == '__main__':
    main()
