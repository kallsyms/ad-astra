"""Typed native Boolean/empty collection and bounded refusal controls."""
import copy
import json
import sample027 as reader

passed = []
for mode in ('empty', 'false', 'true', 'wrong-source', 'over-capacity', 'changed-entry'):
    count = 0 if mode == 'empty' else 1
    words = [] if mode == 'empty' else [0x6FE14F01, 0x80800004, 0x01000000 if mode == 'true' else 0, 0, 0, 0]
    guards = {0x00C0F84C: 0x80840060, 0x00C0F890: 0x80840028,
              0x003AD8EC: 0x80780118, 0x003AD910: 0x30970004,
              0x003AD914: 0x4BED8AB1, 0x003AD918: 0x32F70018,
              0x00E49970: 0x7C043000, 0x00E499C4: 0x907F0004, 0x00E499C8: 0x909F0008}
    address = 0x60010118
    calls = []

    class Client:
        def read(self, operation, target):
            assert operation == 'read32' and target == address
            return 51 if mode == 'over-capacity' else count

        def read_many(self, requests):
            calls.append(requests)
            if requests and requests[0][1] in guards:
                values = [guards[a] for _, a in requests]
                if mode == 'wrong-source': values[0] ^= 1
                return values
            values = list(words)
            if mode == 'changed-entry' and len(calls) > 2: values[-1] ^= 1
            return values

    reader.base_lifetime = lambda client: dict(catalog_entry={'resource_address': 0x60010000})
    try:
        value = reader.lifetime(Client())
    except RuntimeError:
        assert mode in ('wrong-source', 'over-capacity', 'changed-entry'), mode
        passed.append(mode + ': refusal')
    else:
        assert mode in ('empty', 'false', 'true'), mode
        assert value['parameters']['count'] == count
        if count:
            row = value['parameters']['entries'][0]
            assert row['key'] == '6fe14f01' and row['type'] == '80800004'
            assert row['boolean'] is (mode == 'true')
        passed.append(mode + ': exact typed observation')
print(json.dumps(dict(status='PASS', count=len(passed), controls=passed, native_writes_calls=0), indent=2))
