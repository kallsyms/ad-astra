"""Independent fake-memory delta checks; no runtime/PINE client is created."""
from pathlib import Path
from importlib.machinery import SourceFileLoader
import hashlib
import importlib.util
import json
import sys
from unittest.mock import patch

base = Path(__file__).resolve().parents[2]
reader_path = base / 'environment/cinematic203-receiver013.py.txt'
test_path = base / 'environment/cinematic203-receiver014-test.py.txt'
sys.argv = [str(test_path), str(reader_path)]
spec = importlib.util.spec_from_loader('independent_env_tests', SourceFileLoader('independent_env_tests', str(test_path)))
tests = importlib.util.module_from_spec(spec)
spec.loader.exec_module(tests)
reader = tests.reader
results = []
for label, address, value in [
    ('F6 size', 0x40000000, 748),
    ('F6 self', 0x40000220, 0x80C3E01C),
    ('F6 class', 0x40000228, 0x80802287),
    ('provider self', 0x41000000 + 25364, 0x80C3E02F),
    ('provider class', 0x41000000 + 25372, 0x80802B64),
    ('metadata class', 0x42000008, 0x80800958),
]:
    memory, sensor = tests.fixture()
    original_read = memory.read
    current_reads = [0]
    def mutate_late(kind, where):
        if where == reader.CURRENT_MANAGER:
            current_reads[0] += 1
            if current_reads[0] == 2:
                memory.put(address, value)
        return original_read(kind, where)
    memory.read = mutate_late
    evidence = {}
    with patch.object(reader, 'process_identity', return_value=(123, 456)), patch.object(reader, 'catalog', return_value={'sensors': [sensor]}):
        try:
            reader.qualify(memory, (123, 456), 123, evidence)
        except RuntimeError as error:
            assert str(error) == 'selected asset header/type/source changed', str(error)
            results.append({'case': label, 'result': 'refused at final asset verification'})
        else:
            raise AssertionError(label + ' late mutation accepted')
    assert len(evidence['asset_bounds']) == 3

memory, _ = tests.fixture(high_assets=True)
evidence = {}
resources = reader.Resources(memory, evidence)
index = reader.bucket(0x80C3E01B)
memory.put(0x21000000 + index * 64 + 0x30, 0)
try:
    resources.resolve(0x80C3E01B)
except RuntimeError as error:
    assert 'invalid stride' in str(error)
else:
    raise AssertionError('invalid stride accepted')
assert evidence['resource_links'][0]['stage'] == 'slot'
assert evidence['resource_links'][0]['stride'] == 0
assert evidence['resource_links'][0]['data'] != 0
results.append({'case': 'partial resolver refusal', 'result': 'raw descriptor retained before predicate'})
print(json.dumps({'status': 'PASS independent7 delta checks', 'checks': results, 'reader_sha256': hashlib.sha256(reader_path.read_bytes()).hexdigest(), 'test_sha256': hashlib.sha256(test_path.read_bytes()).hexdigest()}, indent=2))
