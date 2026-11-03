"""Independently decode closed F37 cold admission references without private bodies."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shlex
import subprocess

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
EXTRACT = '''from pathlib import Path
import hashlib,json,sys
source=Path(sys.argv[1]);digest=hashlib.sha256();selected=[]
for line in source.open('rb'):
 digest.update(line)
 row=json.loads(line)
 if row.get('kind')!='bap_frame' or row.get('id') not in (8,9):continue
 packet=bytes.fromhex(row['payload_hex'])
 offset=21 if row['id']==8 else 17
 if len(packet)<offset:continue
 kind=int.from_bytes(packet[9:13],'big')
 if int.from_bytes(packet[13:17],'big')!=len(packet)-offset:continue
 global_row=row['id']==9 and row['direction']=='server_to_client' and kind==1
 public_reference=row['id']==8 and row['direction']=='client_to_server' and kind==0x15 and len(packet)<=53
 if global_row or public_reference:
  selected.append(dict(frame=row['frame_order'],time=row['frame_ts'],kind=kind,body_hex=packet[offset:].hex()))
print(json.dumps(dict(sha256=digest.hexdigest(),bytes=source.stat().st_size,rows=selected)))
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    closure_path = BASE / 'equipment/lair-passenger-retained110/closure175.json'
    closure = json.loads(closure_path.read_text())
    decoder = BASE / 'environment/reference-role091/decode091.py'
    spec = importlib.util.spec_from_file_location('reference091', decoder)
    reference = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reference)
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = reference.NativeSchemaReader(reference.ElfImageClient(elf, 0x10000))
    original = json.loads(subprocess.check_output(['ssh', 'a7950x', shlex.join([
        'python3', '-c', EXTRACT, closure['trace']])], text=True))
    assert original['sha256'] == closure['trace_sha256']
    assert original['bytes'] == closure['trace_bytes']
    globals_seen, current_seen = [], []
    for row in original['rows']:
        metadata = {key: row[key] for key in ('frame', 'time')}
        if row['kind'] == 1:
            value = reference.global_state(native, row['body_hex'])
            assert value['ReferenceIndex'] == 16 and value['ReferenceHash'] == '811c9dc5'
            globals_seen.append(metadata | {key: value[key] for key in (
                'ReferenceIndex', 'ReferenceHash', 'consumed_bits', 'padding_bits', 'body_sha256')})
            continue
        value = reference.world_state(native, row['body_hex'])
        current = value['explicit_references'].get('Current')
        if current is None:
            continue
        assert current['Index'] == 16 and current['Hash'] == '811c9dc5'
        current_seen.append(metadata | dict(current=current,
            consumed_bits=value['consumed_bits'], padding_bits=value['padding_bits'],
            body_sha256=value['body_sha256']))
    assert globals_seen and current_seen
    diagnostic = closure['diagnostic']
    assert diagnostic['current']['Index'] == 16
    assert diagnostic['current']['Hash'] == 0x811C9DC5
    assert diagnostic['handoff'] is diagnostic['pending_scene'] is diagnostic['purge'] is False
    assert all(diagnostic['core'][name] for name in (
        'client_scene_initialized', 'clock_started', 'clock_world_matches', 'published'))
    assert not any(diagnostic['core'][name] for name in (
        'clock_stopped', 'peer_withdrawn', 'publication_pending'))
    assert diagnostic['story']['ready'] and diagnostic['story']['started']
    result = dict(scope='Closed154 cold reference join only; independent CPU review, no F37 treatment/effect or new runtime.',
        trace=closure['trace'], trace_sha256=original['sha256'], trace_bytes=original['bytes'],
        decoder=str(decoder.relative_to(REPO)), decoder_sha256=hashlib.sha256(decoder.read_bytes()).hexdigest(),
        closure=str(closure_path.relative_to(REPO)), closure_sha256=hashlib.sha256(closure_path.read_bytes()).hexdigest(),
        S01=globals_seen, C15_Current=current_seen,
        diagnostic_cold_tuple_and_remaining_reported_ready_state_agree=True,
        privacy='No service token, identity/peer body, RPCN/account credential or full S01 body is retained.',
        limit='The other reported readiness conditions corroborate the precise mismatch; this does not independently replay every guard or a whole F37 publication.')
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(),
                         S01=len(globals_seen), C15_Current=len(current_seen))))


if __name__ == '__main__':
    main()
