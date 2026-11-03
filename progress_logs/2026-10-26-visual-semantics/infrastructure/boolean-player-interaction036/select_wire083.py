"""Minimize closed original F16 notifications and real death incident envelopes."""
import argparse
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys

TOOLS = Path(__file__).resolve().parents[4] / 'tools'
sys.path.insert(0, str(TOOLS))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

EXTRACT = r'''from pathlib import Path
import hashlib,json,sys
sys.path.insert(0,'/home/nickgregory/d1-visual-semantics-20261026/equipment/combat-acquisition031/client/tools')
from analyze_story_sensors import sensor_records
from analyze_collection_trial import incident
trace=Path(sys.argv[1]);data=trace.read_bytes();assert data.endswith(b'\n')
records=[];incidents=[];count=0
for line in data.splitlines():
 row=json.loads(line)
 if row.get('kind')!='bap_frame' or row.get('id') not in (8,9):continue
 packet=bytes.fromhex(row['payload_hex'])
 if len(packet)<17:continue
 client=row['id']==8;kind=int.from_bytes(packet[9:13],'big')
 if (client and kind!=0x12) or (not client and kind!=5):continue
 assert len(packet)==17+int.from_bytes(packet[13:17],'big')+(4 if client else 0)
 common={key:row[key] for key in ('frame_order','frame_ts','conn_index')}
 common['packet_sha256']=hashlib.sha256(packet).hexdigest()
 if client:
  assert packet[17:21]==bytes(4)
  value=incident(packet[21:])
  if 1662 in value['events'] or value['events']==[469,2952,174]:
   incidents.append(dict(common,schema_hex=packet[21:].hex(),incident=value))
 else:
  stream=sensor_records(packet[17:],True);count+=1
  for record in stream['records']:
   if (record['key'],record['variant'],record['index'])==('24c67333',16,3):
    records.append(dict(common,epoch=stream['epoch'],sequence=stream['sequence'],record=record))
print(json.dumps(dict(trace=str(trace),bytes=len(data),sha256=hashlib.sha256(data).hexdigest(),fully_framed_S05=count,records=records,incidents=incidents)))
'''


def decode(reader, record):
    bits = Bits(bytes.fromhex(record['payload_hex']))
    reset, present = bool(bits.u(1)), bool(bits.u(1))
    fields = reader.read(bits, 0x808008A3) if present else None
    assert bits.pos == record['bits']
    return dict(reset=reset, present=present, fields=fields, consumed_bits=bits.pos)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--host', default='a3950x')
    parser.add_argument('--trace', required=True)
    parser.add_argument('--receipt', required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    value = json.loads(subprocess.check_output(['ssh', args.host,
        shlex.join(['python3', '-c', EXTRACT, args.trace])], text=True))
    receipt = json.loads(subprocess.check_output(['ssh', args.host,
        shlex.join(['cat', args.receipt])], text=True))
    assert receipt['status'] == 'written'
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    for row in value['records']:
        row['native'] = decode(reader, row['record'])
    result = receipt['result']
    expected = decode(reader, dict(payload_hex=result['committed_record_hex'],
                                  bits=result['committed_record_bits']))
    matches = [row for row in value['records'] if row['native']['present'] and
               row['native']['fields'] == expected['fields'] and
               row['sequence'] == result['sensor_sequence_after']]
    assert len(matches) == 1
    actual = matches[0]
    before = [row for row in value['records'] if row['native']['present'] and
              row['frame_order'] < actual['frame_order']][-1]
    differences = [(a, b) for a, b in zip(before['native']['fields'], actual['native']['fields']) if a != b]
    assert len(differences) == 1 and differences[0][0]['offset'] == '4'
    assert result['before'] == result['captured_baseline']
    assert {k: v for k, v in result['before'].items() if k != 'PhaseIndex'} == {
        k: v for k, v in result['committed'].items() if k != 'PhaseIndex'}
    assert result['before']['PhaseIndex'] == 0 and result['committed']['PhaseIndex'] == 1
    value.update(scope='Complete original selected F16 authority and strict C12 envelopes; event payload remains opaque.',
                 decoder_elf_sha256=hashlib.sha256(args.elf.read_bytes()).hexdigest(),
                 receipt=receipt, whole_write_join=dict(frame=actual['frame_order'],
                 time=actual['frame_ts'], sequence=actual['sequence'],
                 before_frame=before['frame_order'], native_field_difference=differences,
                 original_reset=actual['native']['reset'], receipt_reencoded_reset=expected['reset'],
                 full_authority_equal=True))
    args.output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(),
                         selected_records=len(value['records']), incidents=len(value['incidents']),
                         whole_write_join=value['whole_write_join'])))


if __name__ == '__main__':
    main()
