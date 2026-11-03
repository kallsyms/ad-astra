"""Decode selected original F2 records and replay command bodies through native descriptors."""
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / 'tools'))
import offline_actor_record as actor
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

elf = ROOT / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
selected = json.loads((HERE / 'actual054/selected-records.json').read_text())
original_command = actor.command
result = []
for row in selected['rows']:
    ranges = []
    def command(bits):
        start = bits.pos
        value = original_command(bits)
        ranges.append((start, bits.pos, value))
        return value
    actor.command = command
    try:
        decoded = actor.decode_actor_record(row['record'])
    finally:
        actor.command = original_command
    assert decoded['authority_present'] and not decoded['authority_reset'] and not decoded['sensed_present']
    authority = decoded['authority']
    assert authority['enabled'] and authority['unknown_04'] == authority['unknown_05'] == 0
    assert 'route' not in authority and 'passengers' not in authority
    payload = bytes.fromhex(row['record']['payload_hex'])
    padding = Bits(payload)
    padding.pos = row['record']['bits']
    assert 0 <= len(payload) * 8 - padding.pos < 8
    assert padding.u(len(payload) * 8 - padding.pos) == 0
    bodies = []
    for start, end, legacy in ranges:
        bits = Bits(payload)
        bits.pos = start
        assert bits.u(4) - 1 == 7 and bits.u(2) - 1 == 0
        key_body = native.read(bits, 0x8080051E)
        value_body = native.read(bits, 0x808007B3)
        assert bits.pos == end
        assert key_body[0]['value'] == 0xDDB0F48B and value_body == []
        words = [item[0]['value'] for item in key_body[1]['value']]
        assert words == legacy['fields']['real_bits'] and legacy['fields']['name'] == 0xDDB0F48B
        bodies.append(dict(start_bit=start, end_bit=end, key_schema='8080051e',
                           value_schema='808007b3', native_key=key_body,
                           native_value=value_body, vector_words=words))
    result.append(dict(**row, decoded=decoded, native_command_bodies=bodies,
                       all_record_bits_consumed=True, zero_padding=True))
assert len(result) == 3
assert result[0]['decoded']['authority']['generation'] == 1
assert 'commands' not in result[0]['decoded']['authority']
for index, action in [(1, 'publish'), (2, 'restore')]:
    row = result[index]
    receipt = json.loads((HERE / 'actual054/requests' / (action + '.receipt.json')).read_text())
    assert receipt['status'] == 'written'
    assert row['frame']['context'] == receipt['result']['response_context_after']
    assert row['sequence'] == receipt['result']['sensor_sequence_after']
    expected = [0x3F000000, 0, 0, 0] if index == 1 else [0, 0, 0, 0]
    assert row['native_command_bodies'][0]['vector_words'] == expected
    assert row['decoded']['authority']['commands']['revision'] == index
    assert row['decoded']['authority']['commands']['starting_cursor'] == 0
    assert len(row['decoded']['authority']['commands']['entries']) == 1
    assert receipt['result']['requested'] == receipt['result']['committed']
    row['written_receipt_sha256'] = hashlib.sha256((HERE / 'actual054/requests' / (action + '.receipt.json')).read_bytes()).hexdigest()
proof = dict(scope='Independent original S05/F2 framing, lossless native-validated actor/type38 parser and pristine ELF command body descriptors; never the server re-encoded receipt alone.',
             trace_sha256=selected['trace_sha256'], ELF_sha256=hashlib.sha256(elf.read_bytes()).hexdigest(),
             decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
             whole_actor_decoder_sha256=hashlib.sha256((ROOT / 'tools/offline_actor_record.py').read_bytes()).hexdigest(),
             native_descriptor_decoder_sha256=hashlib.sha256((ROOT / 'tools/offline_schema_record.py').read_bytes()).hexdigest(),
             rows=result,
             limits=['Generation is omitted in queued B/A2 originals and independently held by full native controller samples.',
                     'A has no Commands; B/A2 insert and consume one command. Revision1/2 is command sequencing, not an isolated visible parameter.',
                     'The vector is restored exactly; Commands absence and revision0 are not restored.'])
(HERE / 'actual054/native-wire-proof.json').write_text(json.dumps(proof, indent=2) + '\n')
print([(row['frame']['order'], row['record']['bits'], [body['vector_words'] for body in row['native_command_bodies']]) for row in result])
