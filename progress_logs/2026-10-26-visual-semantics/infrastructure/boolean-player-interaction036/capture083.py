"""Decode original cold S01 bodies and current C03 identity from a trace prefix."""
import argparse
import hashlib
import json
from pathlib import Path
import shlex
import subprocess

import c03_identity078 as identities
from decode_cold083 import Bits

EXTRACT = """import hashlib,json,sys
from pathlib import Path
data=Path(sys.argv[1]).read_bytes();data=data[:data.rfind(b'\\n')+1]
joins=[];globals=[]
for line in data.splitlines():
 r=json.loads(line)
 if r.get('kind')!='bap_frame' or r.get('id') not in (8,9):continue
 p=bytes.fromhex(r['payload_hex'])
 if len(p)<17:continue
 k=int.from_bytes(p[9:13],'big')
 if r['id']==8 and r.get('direction')=='client_to_server' and k==3:joins.append(r)
 if r['id']==9 and r.get('direction')=='server_to_client' and k==1:globals.append(r)
print(json.dumps(dict(bytes=len(data),sha256=hashlib.sha256(data).hexdigest(),rows=joins,globals=globals)))
"""


def global_record(native, row, phase):
    packet = bytes.fromhex(row['payload_hex'])
    assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
    body = packet[17:]
    bits = Bits(body)
    tree = native.read(bits, 0x80800B8F)
    consumed, padding = bits.nbit, bits.remaining()
    assert padding < 8 and bits.u(padding) == 0
    variables = tree[9]['value'][1]['value'][1]['value']
    matches = [(i, item[0]['value']) for i, item in enumerate(variables)
               if item[0]['value'][0]['value'] == 0x6FE14F01]
    if not matches:
        return None
    assert len(matches) == 1 and tree[6]['value'] - 1 == 16
    index, variable = matches[0]
    value = variable[1]['value']
    assert value['selector_present'] and value['handle'] == '80800004'
    assert value['fields'][0]['present'] and value['fields'][0]['value'] == int(phase == 'B')
    return dict(frame=row['frame_order'], time=row['frame_ts'], conn=row['conn_index'],
                complete_bits=consumed, zero_padding_bits=padding, target_entry=index,
                boolean=phase == 'B', body_hex=body.hex(),
                body_sha256=hashlib.sha256(body).hexdigest(), tree=tree)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('phase', choices=('A', 'B', 'A2'))
    parser.add_argument('--host', default='a3950x')
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--identity-only', action='store_true')
    args = parser.parse_args()
    assert not args.output.exists()
    captured = json.loads(subprocess.check_output(['ssh', args.host,
        shlex.join(['python3', '-c', EXTRACT, str(args.trace)])], text=True))
    identities.EXPECTED = {'2000000011f35ec8': '400000000abad13f'}
    identity = identities.decode_capture(captured, args.elf)
    native = identities.NativeSchemaReader(identities.ElfImageClient(args.elf, 0x10000))
    globals = [] if args.identity_only else [value for row in captured['globals']
               if (value := global_record(native, row, args.phase)) is not None]
    assert args.identity_only or globals
    joins = {row['conn'] for row in identity['rows']}
    assert all(value['conn'] in joins for value in globals)
    output = dict(phase=args.phase, identity=identity, globals=globals,
                  scope='Complete original S01 and owned C03 association only; native final map/death/field effect separate')
    args.output.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps(dict(sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(),
                         hardware=identity['hardware'], S01_count=len(globals))))


if __name__ == '__main__':
    main()
