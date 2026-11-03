"""One-off independent byte fixtures for the exact alias reader."""

import importlib.util
import json
from pathlib import Path

HERE = Path(__file__).parent
spec = importlib.util.spec_from_file_location('alias_reader', HERE / 'P01-read-empty-alias008.py')
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Memory:
    def __init__(self):
        self.words = {}

    def put(self, address, value):
        self.words[address] = value

    def read(self, operation, address):
        assert operation == 'read32'
        if address not in self.words:
            raise ValueError('unmapped byte fixture address')
        return self.words[address]


def fixture():
    m = Memory()
    pairs = [(reader.REGISTRY_POOL, 0x500000), (reader.REGISTRY_POOL + 0x10, 4),
             (0x500000, 0x600000), (0x500010, 8), (0x500008, 0x510000),
             (0x510008, 0x520000), (0x520000, 0b1010),
             (0x600008, 0x99887766), (0x60000C, 0),
             (0x600018, reader.REGISTRY), (0x60001C, 2),
             (reader.CONTEXT_POINTER, 0x700000),
             (0x70801C, 64), (0x708020, 128),
             (0x700000 + (128 + 46) * 4 + 0x8188, 0xFFFFFFFF)]
    for address, value in pairs:
        m.put(address, value)
    return m


def main():
    result = reader.empty_alias(fixture())
    assert result['slot'] == 3 and result['group'] == 2
    assert result['initialized_count'] == 64 and result['head_hex'] == 'ffffffff'
    checks = ['initialized-source-registry-and-empty-list']
    mutations = {
        'missing-registry': (0x600018, 0x99887755),
        'inactive-registry': (0x520000, 0b0010),
        'duplicate-registry': (0x600008, reader.REGISTRY),
        'out-of-range-alias': (0x70801C, 46),
        'nonempty-entity-list': (0x700000 + (128 + 46) * 4 + 0x8188, 0x22FB8003),
        'capacity-overflow': (reader.REGISTRY_POOL + 0x10, 129),
        'group-overflow': (0x60001C, 32),
        'span-overflow': (0x708020, 16370),
        'bad-stride': (0x500010, 128),
        'bad-pointer': (reader.CONTEXT_POINTER, 3),
    }
    for name, (address, value) in mutations.items():
        memory = fixture()
        memory.put(address, value)
        try:
            reader.empty_alias(memory)
        except ValueError:
            checks.append('refused-' + name)
        else:
            raise AssertionError('unsafe alias fixture accepted: ' + name)
    memory = fixture()
    read = memory.read
    calls = 0

    def changed_registry(operation, address):
        nonlocal calls
        if address == 0x60001C:
            calls += 1
            if calls == 2:
                return 3
        return read(operation, address)

    memory.read = changed_registry
    try:
        reader.empty_alias(memory)
    except ValueError:
        checks.append('refused-registry-change-during-read')
    else:
        raise AssertionError('stale native registry accepted')
    print(json.dumps(dict(status='passed', checks=checks,
                         no_game_process_or_native_writes=True,
                         limit='Exact source-derived byte fixtures; actual alias initialization/empty list still requires owned runtime qualification.')))


if __name__ == '__main__':
    main()
