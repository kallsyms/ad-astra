"""Read exact PhaseIndex spawn prerequisites; never call or change guest code."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import time

from rpcs3_assist_probe import process_identity
from rpcs3_memory import actor_snapshot, referenced_player_transform
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
KEY = 0x6FE14F01
BOOLEAN = 0x80800004
SOURCE_SHA = 'b94b4ac301ba344ec125b36dcaec28d5b431f9bb9676bfd333b6136bb4d309d0'


class RecordedReads:
    """Retain successful bounded words even when a later guard refuses."""
    def __init__(self, client):
        self.client = client
        self.stage = 'initial'
        self.reads = []

    def read_many(self, requests):
        require(len(self.reads) + len(requests) <= 8192, 'bounded read receipt limit')
        values = self.client.read_many(requests)
        self.reads.extend(dict(stage=self.stage, operation=op, address=f'{address:08x}', value=value)
                          for (op, address), value in zip(requests, values))
        return values

    def read(self, operation, address):
        return self.read_many([(operation, address)])[0]

    def query_string(self, name):
        return self.client.query_string(name)

    def status(self):
        return self.client.status()


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def pointer(value, extent=4, alignment=4):
    require(value % alignment == 0 and 0x10000 <= value <= 0x70000000 - extent,
            'pointer exceeds bounded native range')
    return value


def words(client, addresses):
    return client.read_many([('read32', address) for address in addresses])


def source_words(path):
    raw = path.read_bytes()
    require(hashlib.sha256(raw).hexdigest() == SOURCE_SHA, 'source receipt changed')
    result = {}
    for span in json.loads(raw)['spans']:
        start = int(span['start'], 16)
        blob = bytes.fromhex(span['raw_hex'])
        for offset in range(0, len(blob), 4):
            result[start + offset] = int.from_bytes(blob[offset:offset + 4], 'big')
    result.update({0x00213E74: 0x8084001C, 0x00286428: 0x81460004,
                   0x0028643C: 0x30C60018, 0x0057C17C: 0x80630004})
    return result


def initial_body(client, before):
    """The existing019 alive binding is required only before ordinary death."""
    address = pointer(before['actor']['address'])
    pose = pointer(client.read('read32', 0x01B28210), 0xA4C)
    require(referenced_player_transform(client, pose) == address,
            'initial owned transform changed')
    require(client.read('read32', address - 0x90 + 0xC) == before['owner'],
            'initial full body owner changed')
    camera = actor_snapshot(client, address)['camera']
    require(camera['player_index'] == 0 and camera['camera_mode'] == 4,
            'initial owned first-person camera required')


def logical_player(client, before):
    """Qualify the consumer's retained player datum, independently of its avatar."""
    roots = words(client, [0x01A1D714, 0x01A1D728, 0x01A1D72C])
    require(roots == before['native_player_roots'] and roots[2] == 0x1B0,
            'logical-player pool roots changed')
    row = pointer(roots[1] + before['native_player_index'] * roots[2], 0x50)
    require(row == before['native_player_row'], 'logical-player row changed')
    hardware, character, full_handle, datum = client.read_many([
        ('read64', row + 8), ('read64', row + 0x18),
        ('read32', row + 0x48), ('read32', row + 0x4C)])
    require(f'{character:016x}' == before['character_key_hex'] and
            hashlib.sha256(hardware.to_bytes(8, 'big')).hexdigest() == before['hardware_sha256'] and
            datum == before['native_player_datum'] and full_handle not in (0, 0xFFFFFFFF),
            'logical-player full identity changed')
    local = pointer(client.read('read32', 0x01B294F0), 0x10100)
    require(local == before['local_mapping'] and
            client.read('read32', local + 0xCC) == datum and
            client.read('read8', local + 0xD4 + (datum & 0xFFFF)) == 1,
            'full datum no longer maps to selected local player')
    header = pointer(client.read('read32', 0x01B29450), 16)
    data, stride, count = words(client, [header + 4, header + 8, header + 12])
    require(header == before['data_header'] and data == before['data_base'] and
            stride == 0x2930 and 0 < count <= 16 and (datum & 0xFFFF) < count,
            'userdata pool identity or bounds changed')
    record = pointer(data + (datum & 0xFFFF) * stride, stride)
    generation = client.read('read16', record)
    require(generation != 0 and generation == datum >> 16,
            'full userdata generation changed')
    current_manager = pointer(client.read('read32', 0x01A1DC80), 0x1110)
    current = client.read('read32', current_manager + 0x110C)
    require(current_manager == before['current_manager'] and
            current == before['current_slice_raw'] == 16,
            'native Current changed from the qualified Crota entrance slice')
    return dict(roots=roots, row=row, hardware=hardware, character=character,
                full_handle=full_handle, datum=datum, local=local,
                header=header, data=data, stride=stride, count=count,
                record=record, generation=generation,
                current_manager=current_manager, current=current)


def effective_key(client):
    static = [0x01897C80, 0x01ACC25C, 0x01ACC268,
              0x013ECA48 + 0x1C, 0x0185D558, 0x01AA94F0]
    expected = [0x01ACC268, 0x013E9248, 0x013ECA48,
                0x0185D558, 0x0057C174, KEY]
    require(words(client, static) == expected, 'effective-map interface/key changed')
    address = pointer(client.read('read32', 0x01ACC260))
    count = client.read('read32', address)
    require(0 <= count <= 256, 'effective map exceeds bounded read')
    pointer(address, 4 + count * 24)
    locations = [address + 4 + index * 4 for index in range(count * 6)]
    raw = words(client, locations)
    matches = [(index, raw[index * 6:(index + 1) * 6])
               for index in range(count) if raw[index * 6] == KEY]
    # Native00286404 retains the last matching key. No uniqueness assumption.
    selected = matches[-1] if matches else None
    bool_reference = pointer(client.read('read32', 0x018F0B70))
    bool_schema = client.read('read32', bool_reference)
    require(bool_schema == BOOLEAN, 'Boolean schema-reference binding changed')
    typed = selected is not None and selected[1][1] == bool_schema
    value = typed and selected[1][2] >> 24 != 0
    checks = list(zip(static, expected)) + [(0x01ACC260, address), (address, count),
             (0x018F0B70, bool_reference), (bool_reference, bool_schema)]
    return dict(address=address, count=count, words=raw,
                matches=[dict(index=i, words=row) for i, row in matches],
                last_index=selected[0] if selected else None,
                typed_boolean=typed, true=value,
                sha256=hashlib.sha256(struct.pack('>' + 'I' * len(raw), *raw)).hexdigest()), checks, locations


def blocked(client):
    """Exact0071aba4 branch reads; no unneeded pointer dereference."""
    flags = client.read('read32', 0x01B28860)
    checks = [(0x01B28860, flags)]
    result = dict(flags_pointer=flags, flags=None, counter_pointer=None, counter=None, value=False)
    if flags:
        pointer(flags, 2, alignment=1)
        values = client.read_many([('read8', flags), ('read8', flags + 1)])
        result['flags'] = values
        checks.extend([('read8', flags, values[0]), ('read8', flags + 1, values[1])])
        if any(values):
            counter = pointer(client.read('read32', 0x01B28864))
            value = client.read('read32', counter)
            checks.extend([(0x01B28864, counter), (counter, value)])
            result.update(counter_pointer=counter, counter=value, value=value != 0)
    return result, checks


def snapshot(client, before, code, expected_logical=None):
    started = time.time()
    client.stage = 'process/source'
    require(tuple(before['process']) == process_identity(), 'process generation changed')
    verify_peer(28012, before['process'][0])
    require(client.query_string('uuid') == UUID and client.query_string('id') == 'NPUB31202' and
            client.query_string('game-version') == '01.24' and
            client.status()['status'] == 'running', 'qualified running Destiny required')
    require(words(client, list(code)) == list(code.values()), 'native code changed')
    if expected_logical is None:
        client.stage = 'initial-owned-body'
        initial_body(client, before)
    client.stage = 'logical-player'
    player = logical_player(client, before)
    if expected_logical is not None:
        require(player == expected_logical, 'logical player changed after actual death')
    client.stage = 'effective-map'
    key, checks, locations = effective_key(client)
    client.stage = 'native-block-predicate'
    predicate, predicate_checks = blocked(client)
    client.stage = 'avatar/pending-state'
    record = player['record']
    avatar, pending, kind = client.read_many([
        ('read32', record + 0x644), ('read8', record + 0xC), ('read32', record + 0x5B0)])
    client.stage = 'whole-read-recheck'
    for check in checks + predicate_checks:
        op, address, value = check if len(check) == 3 else ('read32', *check)
        require(client.read(op, address) == value, 'effective/predicate source changed')
    require(words(client, locations) == key['words'], 'effective map rebuilt during sample')
    require(logical_player(client, before) == player, 'logical player changed during sample')
    require(words(client, list(code)) == list(code.values()) and
            tuple(before['process']) == process_identity() and client.query_string('uuid') == UUID,
            'source/process changed during sample')
    verify_peer(28012, before['process'][0])
    require(client.read('read32', record + 0x644) == avatar and
            client.read('read8', record + 0xC) == pending and
            client.read('read32', record + 0x5B0) == kind,
            'avatar/pending state changed during sample')
    if expected_logical is None:
        initial_body(client, before)
    return dict(started_unix=started, completed_unix=time.time(), process=before['process'],
                owned_before=before, logical_player=player, effective_key=key,
                block_predicate=predicate, avatar_word=f'{avatar:08x}',
                pending_byte=pending, pending_kind=kind,
                eligible=key['true'] and avatar == 0xFFFFFFFF and not predicate['value'],
                scope='Read-only eligibility; actual death and any callback/effect require independent wire/journal/clip joins.',
                memory_writes=0, native_calls=0)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binding', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    raw = args.binding.read_text().strip()
    binding = json.loads(raw) if raw.startswith('{') and '\n{' not in raw else json.loads(raw.splitlines()[-1])
    before = binding.get('owned_before', binding)
    expected = binding.get('logical_player')
    code = source_words(Path(__file__).with_name('eligibility-source021.json'))
    client = RecordedReads(PineClient(28012))
    with args.output.open('x') as output:
        try:
            result = snapshot(client, before, code, expected)
        except Exception as error:
            output.write(json.dumps(dict(status='refused', stage=client.stage, error=str(error),
                                         successful_native_words=client.reads, memory_writes=0)) + '\n')
            raise
        result['successful_native_words'] = client.reads
        output.write(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
