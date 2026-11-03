"""Small read-only Current/process bracket; it asserts no actor ownership."""
import argparse
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3_assist_probe import process_identity
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

parser = argparse.ArgumentParser()
parser.add_argument('--expect', type=int, choices=(8,24))
parser.add_argument('--output', required=True)
args = parser.parse_args()
identity = process_identity()
verify_peer(28012, identity[0])
client = PineClient(28012)
uuid = client.query_string('uuid')
assert uuid == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
pointer = client.read('read32', 0x01abc8ac)
assert pointer % 4 == 0 and 0x10000 <= pointer < 0x70000000-0x100
current = client.read('read32', pointer+0x90)
assert client.read('read32',0x01abc8ac) == pointer
assert client.read('read32',pointer+0x90) == current
assert client.query_string('uuid') == uuid and process_identity() == identity
out = dict(process=identity, uuid=uuid, current=current, context_pointer=pointer,
           unix=time.time(), owner_claim=False)
with Path(args.output).open('x') as stream:
    json.dump(out,stream,indent=2)
print(json.dumps(out))
if args.expect is not None and current != args.expect:
    raise SystemExit(2)
