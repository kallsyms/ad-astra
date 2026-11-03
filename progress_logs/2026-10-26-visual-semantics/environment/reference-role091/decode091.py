"""Decode complete retained S01 and native-produced C15 reference records."""
import hashlib
import importlib.util
import json
from pathlib import Path
import shlex
import subprocess
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
sys.path[:0] = [str(REPO / 'tools'), str(BASE / 'infrastructure/boolean-player-interaction036')]
from decode_cold083 import Bits as GlobalBits
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

spec = importlib.util.spec_from_file_location('startup089', BASE / 'environment/lifetime-startup089/decode089.py')
startup = importlib.util.module_from_spec(spec)
spec.loader.exec_module(startup)


def active(fields, offset):
    value, = [field for field in fields if field['offset'] == offset]
    assert value['present']
    return value['value']


def reference(fields):
    return dict(Ordinal=active(fields, '0') - 1,
                Hash=f"{active(fields, '4'):08x}",
                Index=active(fields, '8') - 0x80000000,
                Kind=active(fields, 'c') - 1,
                Mode=active(fields, 'd') - 1)


def finish(bits):
    padding = len(bits.data) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    return padding


def global_state(reader, blob):
    bits = GlobalBits(bytes.fromhex(blob))
    tree = reader.read(bits, 0x80800B8F)
    count = bits.nbit
    padding = bits.remaining()
    assert padding < 8 and bits.u(padding) == 0
    return dict(ReferenceIndex=active(tree, '54') - 1,
                ReferenceHash=f"{active(tree, '58'):08x}",
                consumed_bits=count, padding_bits=padding,
                body_hex=blob, body_sha256=hashlib.sha256(bytes.fromhex(blob)).hexdigest())


def world_state(reader, blob):
    body = bytes.fromhex(blob)
    bits = Bits(body)
    assert bits.u(1)
    tree = reader.read(bits, 0x80800C56)
    count = bits.pos
    padding = finish(bits)
    world_field, = [field for field in tree if field['offset'] == 'b8']
    refs = {}
    for name, offset in [('Current', '0'), ('Requested', 'a0')]:
        if not world_field['present']:
            continue  # Explicitly omitted world subtree supplies no reference.
        field, = [field for field in world_field['value'] if field['offset'] == offset]
        if field['present']:
            refs[name] = reference(field['value'])
    return dict(consumed_bits=count, padding_bits=padding, explicit_references=refs,
                native_fields=tree, body_hex=blob, body_sha256=hashlib.sha256(body).hexdigest())


def main():
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    tower = json.loads((BASE / 'infrastructure/environment-consumer-batch006/actual-native-proof017.json').read_text())
    prior = json.loads((BASE / 'infrastructure/reference-hash-name031/result-proposal031.json').read_text())
    rows = []
    for old in prior['retained_cold_reference_observation']['records']:
        whole = next(row for row in tower['records'] if row['phase'] == old['phase'])
        assert whole['S01_frame'] == old['S01_frame']
        s01 = global_state(reader, whole['S01_body_hex'])
        c15 = world_state(reader, old['first_C15_body_hex'])
        requested = c15['explicit_references']['Requested']
        assert requested['Ordinal'] == requested['Index'] == s01['ReferenceIndex'] == 24
        assert requested['Hash'] == s01['ReferenceHash'] == '811c9dc5'
        assert c15['consumed_bits'] == 101 and c15['padding_bits'] == 3
        rows.append(dict(context='retained Tower379-' + old['phase'],
            source_trace=whole['trace'], trace_bytes=whole['trace_bytes'], trace_sha256=whole['trace_sha256'],
            S01_frame=old['S01_frame'], C15_frame=old['first_C15_frame'], S01=s01, C15=c15))
    cold = BASE / 'infrastructure/boolean-player-interaction036/actual083'
    for phase, trace, cutoff in [
        ('A', '/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083/runtime-A/evidence/server/traces083/decrypted_bap.jsonl', 669),
        ('B', '/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083/runtime-B/evidence/server/traces-restart088/decrypted_bap.jsonl', 176),
    ]:
        original = json.loads((cold / phase / 'originals083.json').read_text())
        captured = json.loads(subprocess.check_output(['ssh', 'a3950x', shlex.join([
            'python3', '-c', startup.EXTRACT, trace, str(cutoff)])], text=True))
        s01 = global_state(reader, original['globals'][0]['body_hex'])
        refs = []
        for row in captured['rows']:
            if not row['client'] or row['kind'] != 0x15:
                continue
            value = world_state(reader, row['body_hex'])
            for name, ref in value['explicit_references'].items():
                assert ref['Hash'] == s01['ReferenceHash'] == '811c9dc5'
                cleared = ref['Index'] == -1
                if cleared:
                    assert name == 'Requested' and ref['Ordinal'] == -1
                else:
                    assert ref['Ordinal'] == ref['Index'] == s01['ReferenceIndex'] == 16
                refs.append(dict(frame=row['frame_order'], time=row['frame_ts'], kind=name,
                                 cleared=cleared, reference=ref, whole_C15=value))
        assert [row['kind'] for row in refs if not row['cleared']] == ['Requested', 'Current']
        assert len([row for row in refs if row['cleared']]) == 1
        rows.append(dict(context='retained Crota083-' + phase, trace=trace,
            trace_sha256=captured['sha256'], trace_bytes=captured['bytes'],
            C03_hardware_sha256=original['identity']['hardware']['2000000011f35ec8'],
            S01_frames=[row['frame'] for row in original['globals']], S01=s01, native_C15=refs,
            accepted_native_body_join=str((cold / phase / 'native-join083.json').relative_to(BASE))))
    value = dict(scope='Complete S01-to-client-C15 reference-role correspondence, separately grounded by native031/034 bootstrap source. No isolated scene/spawn/hash causation.',
        ELF_sha256=hashlib.sha256(elf.read_bytes()).hexdigest(), records=rows,
        old_prefix_correction='All three Tower first C15 bodies consume101bits plus3zero pad; the old prefix ended99 and did not describe the remaining native optional-field bits.',
        limits=['The S01 bootstrap copies its index operand into both reference+0 and+8 in this path; general Ordinal and Index remain distinct.',
                'All observed hashes are EmptyDefinitionHash811c9dc5; no nonempty-hash value meaning or alternate-hash effect is qualified.',
                'Optional native bootstrap override paths are not excluded by matching values alone.',
                'No spatial insertion point, S01 spawn-selection relation, F16 spawn-group validity, generic per-content behavior or independent pixel causality is established.'])
    output = HERE / 'whole-reference091.json'
    assert not output.exists()
    output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(), contexts=len(rows))))


if __name__ == '__main__':
    main()
