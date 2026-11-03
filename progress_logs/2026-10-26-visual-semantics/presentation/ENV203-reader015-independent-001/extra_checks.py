"""Independent offset/arithmetic fixtures; no real client is instantiated."""
from importlib.machinery import SourceFileLoader
import importlib.util
import json
from pathlib import Path
import sys
from unittest.mock import patch

base = Path(__file__).resolve().parents[2]
reader_path = base/'environment/cinematic203-receiver015.py.txt'
test_path = base/'environment/cinematic203-receiver016-test.py.txt'
sys.argv = [str(test_path), str(reader_path)]
spec = importlib.util.spec_from_loader('env_offset_fixtures', SourceFileLoader('env_offset_fixtures', str(test_path)))
tests = importlib.util.module_from_spec(spec)
spec.loader.exec_module(tests)
reader = tests.reader
results = []
for offset in (0x10, 0x120, 0x1000):
    memory, sensor = tests.fixture(high_assets=True, runtime_offset=offset)
    with patch.object(reader, 'process_identity', return_value=(123, 456)), patch.object(reader, 'catalog', return_value={'sensors': [sensor]}):
        result = reader.qualify(memory, (123, 456), 123)
    assert result['selected']['receiver'] == 0x43000000 + offset
    assert result['selected']['entry_words'][4] == offset
    results.append({'runtime_offset': offset, 'expected_receiver': 0x43000000 + offset, 'status': 'qualified fake-memory source-typed view'})

for offset in (3, 0xFFFFFFFC):
    memory, sensor = tests.fixture(high_assets=True, runtime_offset=offset)
    invalid_receiver = 0x43000000 + offset
    original_read = memory.read
    def checked_read(kind, address):
        assert not invalid_receiver <= address < invalid_receiver + 208, 'invalid adjusted receiver read escaped pointer guard'
        return original_read(kind, address)
    memory.read = checked_read
    with patch.object(reader, 'process_identity', return_value=(123, 456)), patch.object(reader, 'catalog', return_value={'sensors': [sensor]}):
        try:
            reader.qualify(memory, (123, 456), 123)
        except RuntimeError as error:
            assert str(error) == 'invalid guest pointer', str(error)
        else:
            raise AssertionError('invalid adjusted receiver accepted')
    results.append({'runtime_offset': offset, 'status': 'refused before adjusted receiver I/O'})
print(json.dumps({'status': 'PASS independent5 offset checks', 'checks': results}, indent=2))
