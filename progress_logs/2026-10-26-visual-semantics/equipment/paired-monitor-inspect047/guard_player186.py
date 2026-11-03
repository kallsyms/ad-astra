"""Read-only paired Moon/character/physics bracket using frozen046 contracts."""
import argparse
import json
import math
from pathlib import Path
import struct
import sys
import time

sys.path[:0] = ['/run/tools', '/run/monitor']
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient
import read_monitor185 as monitor

parser = argparse.ArgumentParser()
parser.add_argument('--pid', type=int, required=True)
parser.add_argument('--start', type=int, required=True)
parser.add_argument('--character', type=lambda x:int(x,0), required=True)
parser.add_argument('--other-character', type=lambda x:int(x,0), required=True)
parser.add_argument('--expect', type=Path)
parser.add_argument('--output', type=Path, required=True)
args = parser.parse_args()
expected = (args.pid,args.start)
assert process_identity() == expected
verify_peer(28012,args.pid)
client = PineClient(28012)
assert client.query_string('uuid') == monitor.UUID and client.status()['status'] == 'running'
world = monitor.pointer(client.read('read32',0x01abc8ac),0x94)
assert client.read('read32',world+0x90) == 8
pose,guardian = player_snapshot(client)
diagnostic = {}
read = monitor.Reads(client,diagnostic)
image = monitor.Image(Path('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'),'81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c')
image.verify_critical(read)
players = monitor.player_rows(read,args.character,args.other_character,guardian)
clock = monitor.pointer(client.read('read32',0x01ab6710),16)
began = time.monotonic()
hz,scale,tick = client.read_many([('read32',clock+x) for x in (4,8,12)])
ended = time.monotonic()
reciprocal = struct.unpack('>f',struct.pack('>I',scale))[0]
assert hz == 30 and math.isfinite(reciprocal) and abs(reciprocal-1/hz)<1e-6
read.finish()
later,owner = player_snapshot(client,guardian)
assert owner == guardian and client.read('read32',0x01abc8ac) == world
assert client.read('read32',world+0x90) == 8 and client.read('read32',0x01ab6710) == clock
assert client.query_string('uuid') == monitor.UUID and process_identity() == expected
identity = dict(process=list(expected),guardian=guardian,world=world,
                own={k:players['own'][k] for k in ('index','row','guardian','character','bit44','source_word4c')},
                other={k:players['other'][k] for k in ('index','row','guardian','character','bit44','source_word4c')},
                clock_pointer=clock,clock_hz=hz,clock_scale=scale)
if args.expect:
    assert json.loads(args.expect.read_text())['identity'] == identity
out = dict(identity=identity,player=later,player_before=pose,
           clock=dict(pointer=clock,hz=hz,scale=scale,tick=tick,midpoint=(began+ended)/2),
           diagnostic=diagnostic,unix=time.time(),writes=0,controls=0)
with args.output.open('x') as stream:
    json.dump(out,stream,indent=2)
print(json.dumps(out))
