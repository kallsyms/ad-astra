"""Independent typed-list/namespace fixtures for the exact new read-only core."""

import argparse
import ast
import copy
import importlib.util
import json
from pathlib import Path
import sys
import types
import time


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--reader', type=Path, required=True)
parser.add_argument('--base-reader', type=Path, required=True)
parser.add_argument('--output', type=Path, required=True)
parser.add_argument('--gate-source', type=Path, required=True)
parser.add_argument('--list-source', type=Path, required=True)
parser.add_argument('--utility-reader', type=Path, required=True)
args = parser.parse_args()
if args.output.exists():
    parser.error('new output required')

ctl = types.ModuleType('rpcs3ctl')


def no_native(*unused, **kwargs):
    raise AssertionError('No native access is allowed in these CPU controls')


ctl.PineClient = no_native
sys.modules['rpcs3ctl'] = ctl
spec = importlib.util.spec_from_file_location('audio1317', args.reader)
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)

# Use the exact existing native pointer/bank/token implementation. The fixture
# supplies independent literal handles, slot generations and link arrays.
tree = ast.parse(args.base_reader.read_text())
definitions = [node for node in tree.body if isinstance(node, ast.FunctionDef)
               and node.name in ('pointer', 'resource', 'object_token')]
assert len(definitions) == 3
base_values = {'ABSENT': 0xFFFFFFFF}
exec(compile(ast.Module(body=definitions, type_ignores=[]), str(args.base_reader), 'exec'), base_values)
base = types.SimpleNamespace(**base_values)
M, V, R = 0x61000000, 0x63000000, 0x63100000
VDATA, RDATA = 0x62000000, 0x62100000
VOICE, RECORD = 0x01822002, 0x02824003  # generation3/pool17/index2; generation5/pool18/index3.
H = M + 0x1660
DATA, LINKS = H + 0x1000, H + 4 + 0x2000
memory = {}


def words(address, values):
    memory.update({address + 4 * index: value for index, value in enumerate(values)})


words(0x01ADBB4C, [M])
words(0x0188A4C4, [0x64000000])
words(0x64000060, [0x64100000])
words(0x64100AAC, [0x64200000])
words(0x64200004, [0, 0x445AB4F9])
words(M + 0x15D0, [1, 0, 0])
words(M + 0x1570, [0x3F800000, 0x40000000, 0x40400000, 0x3F800000])
words(H, [0x1000, 0x2000, 12, 0x00080000])
words(M + 0x1980, [0x00020002, 1])
words(M + 0x1988, [0xFFFFFFFF, 0])
words(DATA + 2 * 12, [VOICE])
words(LINKS + 2 * 4, [0xFFFFFFFF])

for root, data, pool_id in [(M + 0x15E0, VDATA, 17), (M + 0x1990, RDATA, 18)]:
    for offset, value in {8: data, 12: 24, 16: 8, 24: 4, 28: 24,
                          32: 0xFF, 36: 0xFFFFFFFF, 48: pool_id}.items():
        words(root + offset, [value])
words(VDATA + 2 * 24 + 4, [3, (VDATA + 2 * 24 - V) & 0xFFFFFFFF])
words(RDATA + 3 * 24 + 4, [5, (RDATA + 3 * 24 - R) & 0xFFFFFFFF])
words(0x01896D50, [0x65000000])
words(0x65000000, [0x65100000])
for bank, data in [(17, VDATA), (18, RDATA)]:
    table = 0x65100000 + bank * 64
    words(table + 0x10, [data])
    words(table + 0x30, [24, 0xFFFFFFFF])
# Exact retained descriptor/radius handles share signed native bank0x4ec.
words(0x65100000 + 0x4EC * 64 + 0x10, [0x66000000])
words(0x65100000 + 0x4EC * 64 + 0x30, [16, 0xFFFFFFFF])
for index, resolved in [(0x19CE, 0x67000000), (0x19CF, 0x67001000)]:
    slot = 0x66000000 + index * 16
    words(slot + 8, [(slot - resolved) & 0xFFFFFFFF])
words(0x67000000, [92, 0x445AB4F9, 0x811C9DC5])
words(0x6700001C, [0x809D99CF])
words(0x67001000, [20, 0x00010000, 0x43C80000, 0x415EB296, 0x41657732])
words(V + 4, [0x01000000, 0x0002AAAA])
words(V + 0x10, [0x02000000, 0x11111111, 0x22222222, 0xFFFFFFFF] + [0] * 22)
words(V + 0x80, [0, 0, 0, 0x3F800000, 0x41200000, 0x40000000, 0x40400000, 0x3F800000])
words(V + 0x104, [RECORD])
words(R, [0xFFFFFFFF, 0x445AB4F9, 0x809D99CE, 0x43C80000, VOICE,
          0x12345678, 0xFFFFFFFF, 0xFF000000, 0xFFFFFFFF, 0, 0])


class Client:
    def __init__(self):
        self.memory = copy.deepcopy(memory)
        self.change_on_recheck = None

    def read_many(self, requests):
        assert all(kind == "read32" for kind, _ in requests)
        return [self.memory[address] for _, address in requests]


class Read:
    def __init__(self, client):
        self.client = client
        self.retained = {}
        self.bytes = 0
        self.deadline = time.monotonic() + 3

    def words(self, address, count=1):
        base.pointer(address, count * 4)
        assert 1 <= count <= 256
        self.bytes += count * 4
        if self.bytes > 32768:
            raise ValueError('read byte bound exceeded')
        values = []
        for offset in range(count):
            a = address + offset * 4
            if a not in self.client.memory:
                raise AssertionError(f'unmapped fixture read {a:08x}')
            value = self.client.memory[a]
            if a in self.retained and self.retained[a] != value:
                raise ValueError('native source changed during sample')
            self.retained[a] = value
            values.append(value)
        return values

    def word(self, address):
        return self.words(address)[0]

    def recheck(self):
        if self.client.change_on_recheck:
            address, value = self.client.change_on_recheck
            if address in self.retained or address == M + 0x1570:
                self.client.memory[address] = value
        if any(self.client.memory[address] != value for address, value in self.retained.items()):
            raise ValueError('native metadata changed during final reread')
        if H in self.retained and getattr(self.client, 'after_listing', None):
            change = self.client.after_listing
            self.client.after_listing = None
            self.client.memory.update(change)


base.Read = Read
results = []


def run(name, mutations=None, error=None, late=None):
    client = Client()
    client.memory.update(mutations or {})
    client.change_on_recheck = late
    try:
        result = reader.snapshot(client, base)
        assert error is None, (name, 'expected refusal')
        results.append({'name': name, 'status': 'qualified_core_snapshot',
                        'target_count': len(result['matches'])})
        return result
    except ValueError as exception:
        assert error is not None and error in str(exception), (name, str(exception))
        results.append({'name': name, 'status': 'refused', 'error': str(exception)})


valid = run('valid_independent_separate_link_fixture')
match = valid['matches'][0]
assert valid['registration']['registered'] and valid['voice_count'] == 1
assert match['record']['handle'] == RECORD and match['voice']['handle'] == VOICE
assert match['record_words'][5] == 0x12345678 != RECORD
assert match['source_pack_words'][1] == 0x11111111 != VOICE  # No universal runtime+14 guard.
assert match['retained_type2_direct_pack']
assert match['converted_values'][4:7] == [10, 2, 3]
assert match['listener_distances'] == [{'index': 0, 'distance': 9.0}]
assert not valid['listeners'][0]['atomic']
run('wrong_descriptor', {0x67000004: 1}, 'descriptor discriminator')
run('wrong_radius', {0x67001008: 0x42C80000}, 'radius asset')
run('voice_generation', {VDATA + 2 * 24 + 4: 4}, 'full generation')
run('record_generation', {RDATA + 3 * 24 + 4: 6}, 'full generation')
run('retained_index', {V + 8: 0x0003AAAA}, 'retained list index')
run('voice_cycle', {LINKS + 2 * 4: 0xFFFF0002}, 'tail/count')
run('list_overlap', {M + 0x1988: 0x00020002, M + 0x198C: 1}, 'cycle, overlap')
run('list_count', {M + 0x1984: 2}, 'cycle, overlap')
run('list_extent', {M + 0x1980: 0x00020008}, 'cycle, overlap')
run('reverse_edge', {LINKS + 2 * 4: 0x0000FFFF}, 'reverse edge')
run('record_cycle', {R: RECORD}, 'record-chain cycle')
run('foreign_source_voice', {R + 0x10: VOICE + 1}, 'different source/voice')
run('zero_refcount', {V + 4: 0}, 'refcount')
run('sdk_bucket_cycle', {0x64200004: 0x64200000, 0x64200008: 1}, 'bucket cycle')
run('listener_extent', {M + 0x15D4: 0x06000000}, 'advertised indices')
run('nonfinite_vector', {V + 0x90: 0x7FC00000}, 'nonfinite')
run('wrong_generic_bank', {0x65100000 + 17 * 64 + 0x10: VDATA + 24}, 'metadata differ')
run('late_submission_ID', error='final reread', late=(R + 0x14, 0x87654321))
run('late_manager', error='final reread', late=(0x01ADBB4C, M + 0x100))
run('late_generation', error='final reread', late=(VDATA + 2 * 24 + 4, 4))
assert run('other_event', {R + 4: 1})['matches'] == []
assert not run('zero_submission_ID', {R + 0x14: 0})['matches'][0]['accepted_command']
assert run('listener_motion_is_measured', late=(M + 0x1570, 0x40000000))['matches'][0]['accepted_command']
assert not run('linked_type2_diagnostic', {V + 0x1C: 123})['matches'][0]['retained_type2_direct_pack']
# Literal two-node source fixture changes only native routing after a fully
# checked initial list. Target object/record metadata remains independently held.
VOICE2, V2 = 0x03022004, 0x63001000
original_memory = copy.deepcopy(memory)
words(DATA + 4 * 12, [VOICE2])
words(LINKS + 2 * 4, [0xFFFF0004])
words(LINKS + 4 * 4, [0x0002FFFF])
words(M + 0x1980, [0x00040002, 2])
words(VDATA + 4 * 24 + 4, [6, (VDATA + 4 * 24 - V2) & 0xFFFFFFFF])
words(V2 + 4, [0x01000000, 0x0004AAAA])
words(V2 + 0x104, [0xFFFFFFFF])
reorder = {M + 0x1980: 0x00020004, LINKS + 2 * 4: 0x0004FFFF,
           LINKS + 4 * 4: 0xFFFF0002}
for name, mutation, expected in [
        ('same_members_reordered', reorder, None),
        ('member_removed', {M + 0x1980: 0x00020002, M + 0x1984: 1,
                            LINKS + 2 * 4: 0xFFFFFFFF}, 'membership changed'),
        ('target_payload_replaced', {DATA + 2 * 12: VOICE + 0x800000}, 'membership changed'),
        ('target_generation_retired', {VDATA + 2 * 24 + 4: 4}, 'full generation'),
        ('late_list_cycle', {LINKS + 2 * 4: 0xFFFF0002}, 'cycle, overlap')]:
    client = Client()
    client.after_listing = mutation
    try:
        value = reader.snapshot(client, base)
        assert expected is None, (name, 'unexpected acceptance')
        assert value['voice_count'] == 2 and len(value['matches']) == 1
        assert value['listing_before']['members'][0]['index'] == 2
        assert value['listing_after']['members'][0]['index'] == 4
        results.append(dict(name=name, status='qualified_reorder_same_full_member_set'))
    except ValueError as error:
        assert expected is not None and expected in str(error), (name, str(error))
        results.append(dict(name=name, status='refused', error=str(error)))
memory = original_memory

# Exercise the complete real canonical code-span set, including the1488B
# converter range that exceeds one inherited256-word request.
raw_tree = ast.parse(args.utility_reader.read_text())
raw_node = next(node for node in raw_tree.body if isinstance(node, ast.FunctionDef) and node.name == "raw")
raw_values = {}
exec(compile(ast.Module(body=[raw_node], type_ignores=[]), str(args.utility_reader), "exec"), raw_values)
utility = types.SimpleNamespace(**raw_values)
contracts = [json.loads(path.read_text()) for path in (args.gate_source, args.list_source)]
for contract in contracts:
    for span in contract["raw_spans"]:
        start = int(span["start"], 16)
        payload = bytes.fromhex(span["raw_hex"])
        words(start, [int.from_bytes(payload[i:i + 4], "big") for i in range(0, len(payload), 4)])
client = Client()
code_read = Read(client)
for contract in contracts:
    reader.verify_source_spans(code_read, utility, contract)
code_read.recheck()
results.append(dict(name="complete_canonical_code_spans", status="qualified", bytes_read=code_read.bytes))
long_span = max((span for c in contracts for span in c["raw_spans"]), key=lambda span: span["bytes"])
assert long_span["bytes"] > 1024
client = Client()
address = int(long_span["start"], 16) + 1028
client.memory[address] ^= 1
try:
    for contract in contracts:
        reader.verify_source_spans(Read(client), utility, contract)
    raise AssertionError("changed native word beyond first chunk was accepted")
except ValueError as error:
    assert "loaded audio dispatch/list source differs" in str(error)
results.append(dict(name="changed_code_past_first_chunk", status="refused"))

args.output.write_text(json.dumps({
    'id': 'P39-submitted-audio-controls1381', 'status': 'PASS', 'results': results,
    'scope': 'Actual new typed-list/pool/record core, independent synthetic source-derived fixture. No native observation, full readiness CLI, media or Source grade.',
}, indent=2) + '\n')
print(f'PASS {len(results)} typed audio core controls')
