"""Decode complete required descriptors in two original native host requests.

The surrounding fixed C06 wrapper is validated; the native host schema tail
after the descriptor remains bounded and uninterpreted.
"""
import argparse
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
sys.path.insert(0, str(REPO / 'tools'))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

REMOTE = '''from pathlib import Path
import hashlib,json,sys
path=Path(sys.argv[1]);digest=hashlib.sha256();selected=[]
for line in path.open('rb'):
 digest.update(line);row=json.loads(line)
 if row.get('kind')=='bap_frame' and row.get('id')==6 and row.get('direction')=='client_to_server' and row.get('frame_order')==902:
  selected.append({key:row[key] for key in ('frame_order','frame_ts','conn_index','payload_hex')})
assert len(selected)==1
print(json.dumps(dict(trace_sha256=digest.hexdigest(),trace_bytes=path.stat().st_size,row=selected[0])))
'''


def decode(native, payload, expected_prefix=None):
    assert len(payload) == 0x100F
    variant = payload[0]
    if variant == 1:
        assert int.from_bytes(payload[1:3], 'big') <= 512
        offset = 0x203
    else:
        assert variant == 3
        offset = 1
    block = payload[offset:offset + 0xE0C]
    assert len(block) == 0xE0C
    assert int.from_bytes(block[:2], 'big') <= 512
    size = int.from_bytes(block[0x202:0x204], 'big')
    assert 53 <= size <= 0xC00
    host = block[0x204:0x204 + size]
    if expected_prefix is not None:
        assert host[:len(expected_prefix)] == expected_prefix
    fields, array = native.layout(0x808009C5)
    assert array is None
    assert [field.object_offset for field in fields[:4]] == [0, 4, 8, 12]
    assert [field.bit_width for field in fields[:3]] == [4, 32, 2]
    assert all(not field.has_presence for field in fields[:4])
    assert fields[3].nested_handle == 0x8080198E
    bits = Bits(host)
    for field in fields[:3]:
        bits.u(field.bit_width)
    start = bits.pos
    descriptor = native.read(bits, fields[3].nested_handle)
    assert all(field['present'] for field in descriptor)
    values = {field['offset']: field['value'] for field in descriptor}
    wrapper, = values['5']
    assert wrapper['offset'] == '0' and wrapper['present']
    entries = wrapper['value']
    assert len(entries) == 40
    assert all(len(entry) == 1 and entry[0]['present'] for entry in entries)
    identifier = bytes((entry[0]['value'] - 128) & 0xFF for entry in entries)
    assert bits.pos == 417 and bits.pos - start == 379
    return dict(variant=variant, host_request_bytes=size,
        descriptor=dict(resolver_control=values['0'] - 1,
            resolved_activity_index=values['2'] - 32768,
            checkpoint_ordinal=values['4'] - 128,
            identifier_hex=identifier.hex(), identifier_hash=f"{values['30']:08x}"),
        descriptor_bits=379, prefix_bits=bits.pos,
        all_descriptor_fields_required_and_explicit=True,
        remaining_host_bits_uninterpreted=size * 8 - bits.pos,
        payload_sha256=hashlib.sha256(payload).hexdigest())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    elf_hash = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_hash == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    source = REPO / 'captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl'
    fixture = json.loads((REPO / 'v2/internal/bap/testdata/service_select_host_prefix.json').read_text())
    hardware_prefix = bytes.fromhex(fixture['hardware_resume']['host_prefix_hex'])
    digest = hashlib.sha256()
    hardware = None
    for number, line in enumerate(source.open('rb'), 1):
        digest.update(line)
        if number == 2048:
            row = json.loads(line)
            assert row['id'] == 6 and row['direction'] == 'client_to_server'
            hardware = dict(context='original hardware Venus checkpoint request',
                source=str(source.relative_to(REPO)), source_line=number,
                frame=row['frame_order'], time=row['frame_ts'],
                **decode(native, bytes.fromhex(row['payload_hex']), hardware_prefix))
    assert hardware is not None
    hardware.update(source_sha256=digest.hexdigest(), source_bytes=source.stat().st_size)
    assert hardware['descriptor']['resolved_activity_index'] == 184
    assert hardware['descriptor']['checkpoint_ordinal'] == 0
    path = '/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/spawn-selection017/evidence/server/traces/decrypted_bap.jsonl'
    original = json.loads(subprocess.check_output(['ssh', 'a3950x', shlex.join([
        'python3', '-c', REMOTE, path])], text=True))
    row = original['row']
    observed = dict(context='original closed Crota selection017 request', source=path,
        source_sha256=original['trace_sha256'], source_bytes=original['trace_bytes'],
        frame=row['frame_order'], time=row['frame_ts'], connection=row['conn_index'],
        **decode(native, bytes.fromhex(row['payload_hex'])))
    old_path = BASE / 'environment/consumer-priority016/actual017/service-select-selected017.json'
    old, = json.loads(old_path.read_text())['records']
    assert observed['payload_sha256'] == old['payload_sha256']
    assert observed['descriptor']['resolved_activity_index'] == 15
    assert observed['descriptor']['checkpoint_ordinal'] == 4
    for record in (hardware, observed):
        assert record['descriptor']['identifier_hex'] == bytes(40).hex()
        assert record['descriptor']['identifier_hash'] == '811c9dc5'
    value = dict(scope='Exact client-reported descriptor metadata in native C06 host requests; no received S01 effect or nonempty resolution.',
        decoder_ELF_sha256=elf_hash, schemas={'host_request': '808009c5', 'descriptor': '8080198e'},
        records=[hardware, observed],
        prior_selected_proof=str(old_path.relative_to(REPO)),
        prior_selected_proof_sha256=hashlib.sha256(old_path.read_bytes()).hexdigest(),
        privacy='Only descriptor values and body hashes are retained; full C06/service selector/unknown tail or account credentials are excluded.',
        limits=['The required379-bit descriptor is complete; the remaining host-schema fields are bounded but deliberately uninterpreted.',
                'Both identifiers are empty and hashes811c9dc5. No nonempty identifier resolution, hash algorithm or retail label is established.',
                'Exact shared ActivityDescriptor field declarations only. No container/sibling, other identifier/hash, scene/spawn or pixel grade transfer.'])
    args.output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), records=2)))


if __name__ == '__main__':
    main()
