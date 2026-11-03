"""Use the existing GDB client only after an observed solo081 stall."""
import argparse
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3_assist_probe import process_identity
from rpcs3_gdb_smoke import Remote
from rpcs3_memory import relocation_lifetime
from rpcs3ctl import PineClient


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--pid', type=int, required=True)
parser.add_argument('--start', type=int, required=True)
parser.add_argument('--output', type=Path, required=True)
args = parser.parse_args()
assert not args.output.exists()
client = PineClient(28012)
lifetime, _ = relocation_lifetime(client)
assert lifetime['process'] == (args.pid, args.start)
assert lifetime['uuid'] == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
result = dict(time=time.time(), lifetime=lifetime, threads=[], detached=False,
              scope='Post-stall debugger observation only; no breakpoint or guest memory write')
remote = Remote('127.0.0.1', 2345, 1)
try:
    result['supported'] = remote.send('qSupported')
    result['interrupt'] = remote.interrupt()
    end = time.monotonic()+15
    reply = remote.send('qfThreadInfo')
    while reply.startswith('m') and time.monotonic() < end:
        for thread in reply[1:].split(','):
            if time.monotonic() >= end or len(result['threads']) >= 64:
                break
            row = dict(id=thread, select=remote.send('Hg'+thread))
            if row['select'] == 'OK':
                row['pc'] = remote.send('p40')
                row['lr'] = remote.send('p43')
                row['description'] = remote.send('qThreadExtraInfo,'+thread)
            result['threads'].append(row)
        if len(result['threads']) >= 64:
            break
        reply = remote.send('qsThreadInfo')
except Exception as exc:
    result['error'] = str(exc)
finally:
    try:
        result['detach_reply'] = remote.send('D', timeout=2)
        result['detached'] = result['detach_reply'] == 'OK'
    except Exception as exc:
        result['cleanup_error'] = str(exc)
    remote.close()
    result['same_process_after'] = process_identity() == lifetime['process']
    args.output.write_text(json.dumps(result, indent=2)+'\n')
print(json.dumps(dict(output=str(args.output), threads=len(result['threads']),
                      detached=result['detached'], error=result.get('error'))))
