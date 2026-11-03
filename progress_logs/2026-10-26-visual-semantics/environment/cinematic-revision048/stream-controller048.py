"""Supervise the owned recording pipe and unchanged frozen Revision048 block."""
import argparse
import json
from pathlib import Path
import shlex
import subprocess
import time

TRIAL = '/home/nickgregory/d1-visual-semantics-20261026/environment-cinematic-revision048'
ARCHIVE = '/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/cinematic-revision048'


def ssh(host, arguments, **kwargs):
    return subprocess.run(['ssh', host, shlex.join(arguments)], check=True, **kwargs)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('case', choices=('preflight', 'preflight2', 'treatment', 'continuation'))
    args = parser.parse_args()
    destination = ARCHIVE + '/stream-' + args.case + '-original048.mkv'
    receiver = """import hashlib,json,os,sys
from pathlib import Path
p=Path(sys.argv[1]); h=hashlib.sha256(); size=0
with p.open('xb') as f:
 while True:
  b=sys.stdin.buffer.read(1<<20)
  if not b: break
  f.write(b); h.update(b); size+=len(b)
 f.flush(); os.fsync(f.fileno())
v=dict(path=str(p),bytes=size,sha256=h.hexdigest(),finished=__import__('time').time())
p.with_suffix('.receipt.json').write_text(json.dumps(v,indent=2)+'\\n')
print(json.dumps(v))
"""
    sender_arguments = ['docker', 'exec', 'd1-env-revision048-client', 'python3',
                        '/run/entry/stream-recorder048.py', 'record', '--case', args.case]
    before = time.time()
    sender = subprocess.Popen(['ssh', 'a7950x', shlex.join(sender_arguments)], stdout=subprocess.PIPE)
    sink = subprocess.Popen(['ssh', 'epyc2', shlex.join(['python3', '-c', receiver, destination])],
                            stdin=sender.stdout, stdout=subprocess.PIPE, text=True)
    sender.stdout.close()
    block_code = None
    try:
        # The same final ffmpeg argv runs in both cases; preflight is stopped early.
        time.sleep(1.5)
        if sender.poll() is not None or sink.poll() is not None:
            raise RuntimeError('archive stream exited before readiness')
        if args.case in ('treatment', 'continuation'):
            launch = """from pathlib import Path
import hashlib,json,subprocess
r=Path(%r)
assert (r/'evidence/environment-live-v3/server/probe.jsonl').stat().st_size==0
continuing=%r
if continuing:
 assert hashlib.sha256((r/'evidence/environment-live-v3/server/probe-receipts.jsonl').read_bytes()).hexdigest()=='88ec8cf399842571307bc722f5786b9ca81eeafc8ba84eb434b8a3656ab33a35'
 assert hashlib.sha256((r/'server/environment-probe-request.json').read_bytes()).hexdigest()=='bd5b5bcb1b3655ac26d195eeb63268869e676abf8274518837358b7ddf3b61ab'
else:
 assert not (r/'server/environment-probe-request.json').exists()
assert hashlib.sha256((r/'bin/d1-v2-revision048').read_bytes()).hexdigest()=='5ea83c79fcef3e152c382de9cea539b8009d4f8c94dc234ea090bff709f15d27'
assert hashlib.sha256((r/'entry/block048.py').read_bytes()).hexdigest()=='bb6d7e148280d5709c3d9e719f4611c722f4779f212f371ee9504aafc3ed63d1'
assert hashlib.sha256((r/'entry/reader048.py').read_bytes()).hexdigest()=='e7c6529213f0ed9ab4a639d2e72957f4ecba9bf8879aa64587402835d155bf92'
x=json.loads((r/'evidence/setup/context-live048.json').read_text())
c=['docker','exec']
for k,v in sorted(json.loads((r/'runtime048.json').read_text()).items()): c+=['-e',f'{k}={v}']
c+=['d1-env-revision048-client','python3','/run/entry/resume-inspect048.py' if continuing else '/run/entry/block048.py']
if continuing:c+=['--retained-inspect','/run/entry/retained-inspect048.jsonl']
c+=['--root','/run/evidence/block048-continuation' if continuing else '/run/evidence/block048','--runtime-env','/run/runtime048.json','--journal','/run/evidence/environment-live-v3/server/probe-receipts.jsonl','--request','/run/server/environment-probe-request.json','--reader','/run/entry/reader048.py','--session-id',x['session_id'],'--connection',str(x['connection']),'--pid',str(x['process'][0]),'--start',str(x['process'][1]),'--owner',hex(x['owner']),'--physics-component',hex(x['physics_component']),'--trace','/run/evidence/server/traces-run-001/decrypted_bap.jsonl']
raise SystemExit(subprocess.run(c).returncode)
""" % (TRIAL, args.case == 'continuation')
            block = subprocess.run(['ssh', 'a7950x', shlex.join(['python3', '-c', launch])], timeout=68)
            block_code = block.returncode
    finally:
        ssh('a7950x', ['docker', 'exec', 'd1-env-revision048-client', 'python3',
                       '/run/entry/stream-recorder048.py', 'stop', '--case', args.case])
        sender_code = sender.wait(timeout=12)
        sink_output = sink.communicate(timeout=20)[0]
    receipt = json.loads(sink_output)
    probe = ssh('epyc2', ['ffprobe', '-v', 'error', '-show_streams', '-show_format',
                         '-of', 'json', destination], capture_output=True, text=True)
    media = json.loads(probe.stdout)
    assert sender_code == 0 and sink.returncode == 0
    assert any(stream['codec_type'] == 'video' for stream in media['streams'])
    assert not any(stream['codec_type'] == 'audio' for stream in media['streams'])
    result = dict(case=args.case, before=before, finished=time.time(), block_exit_code=block_code,
                  archive=receipt, probe=media, no_local_media=True, sender_exit_code=sender_code,
                  sink_exit_code=sink.returncode)
    output = Path(__file__).parent / ('stream-' + args.case + '-receipt048.json')
    with output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(case=args.case, block_exit_code=block_code, archive=receipt)))
    if block_code not in (None, 0):
        raise SystemExit(block_code)


if __name__ == '__main__':
    main()
