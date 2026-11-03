"""Extend the retained F16 sample with the cold S01 map and override fences."""
import hashlib
import json
from pathlib import Path

import sample027

original = sample027.original
eligibility = original.eligibility
base_lifetime = sample027.lifetime
KEY = 0x6FE14F01
FINAL_KEY_ADDRESSES = (0x01AA9574, 0x01AA9578, 0x01AA957C)
PROOFS = (
    ('s01-map-bridge083.json', 'd375ccbd7a49469396d953b19e988ae0df38832482feded5fe83fe001f611c55',
     'source_spans', 'start'),
    ('native-proof060.json', 'b6a8dd69d7ccdd9987fb6f4dd82b1f1592d3242bb88b42eed056a4fec5ca07b9',
     'spans', 'first'),
)


def source_words():
    words = {}
    for name, expected, array_key, coordinate_key in PROOFS:
        raw = Path(__file__).with_name(name).read_bytes()
        eligibility.require(hashlib.sha256(raw).hexdigest() == expected,
                            'S01 source proof changed')
        proof = json.loads(raw)
        for span in proof[array_key]:
            address = int(span[coordinate_key], 16)
            blob = bytes.fromhex(span['raw_hex'])
            for offset in range(0, len(blob), 4):
                words[address + offset] = int.from_bytes(blob[offset:offset + 4], 'big')
    return words


def origin(client, lifetime):
    """Read the copied live options, not the separate temporary allocation."""
    root = eligibility.pointer(client.read('read32', 0x01B28860), 0x2968)
    live = root + 8
    address = live + 0x125C
    count = client.read('read32', address)
    eligibility.require(0 <= count <= 50, 'S01 variable count exceeds schema')
    locations = [address + 4 + i * 4 for i in range(count * 6)]
    words = eligibility.words(client, locations)
    matches = [dict(index=i, words=words[i * 6:(i + 1) * 6])
               for i in range(count) if words[i * 6] == KEY]
    eligibility.require(len(matches) == 1 and matches[0]['words'][1] == 0x80800004 and
                        matches[0]['words'][2] in (0, 0x01000000),
                        'one canonical cold S01 Boolean required')
    resource = lifetime['catalog_entry']['resource_address']
    modifier_count_address = eligibility.pointer(resource + 0x5F0)
    modifier_count = client.read('read32', modifier_count_address)
    eligibility.require(lifetime['parameters']['count'] == 0 and modifier_count == 0,
                        'F16 parameters or modifier sources could override S01')
    # The final rebuild loop inserts only these three keys, conditionally for
    # eight rows. Their values/labels are immaterial if none equals our key.
    final_addresses = FINAL_KEY_ADDRESSES
    final_keys = eligibility.words(client, final_addresses)
    eligibility.require(KEY not in final_keys, 'later fixed key overrides S01')
    checks = [(0x01B28860, root), (address, count),
              (modifier_count_address, modifier_count), *zip(final_addresses, final_keys)]
    eligibility.require(eligibility.words(client, locations) == words and
                        all(client.read('read32', a) == v for a, v in checks),
                        'S01 origin or override fences changed')
    return dict(root=root, live=live, address=address, count=count, words=words,
                target=matches[0], boolean=matches[0]['words'][2] == 0x01000000,
                F16_parameters_count=0, F16_modifier_count=modifier_count,
                later_keys=[f'{value:08x}' for value in final_keys])


def lifetime(client):
    code = source_words()
    eligibility.require(eligibility.words(client, list(code)) == list(code.values()),
                        'S01 copy/apply/rebuild source differs')
    value = base_lifetime(client)
    value['s01_origin'] = origin(client, value)
    eligibility.require(eligibility.words(client, list(code)) == list(code.values()),
                        'S01 source changed across origin sample')
    return value


original.lifetime = lifetime
if __name__ == '__main__':
    original.main()
