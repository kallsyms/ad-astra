"""Join one exact installed Boolean initializer to activity configurations."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
from package_sensor_catalog import array, name_at, word

KEY = 0x6FE14F01
RULES_SHA = 'f34c3749d4ff9622e9c2aaedd0e49663c2f1bc3f4199369aa513d215e4e8b3ec'
NODES_SHA = '9081ce0817fb51efaa5f6c8bcf2fa96bd2864e6768c704f043dc765c0c10ed48'


def verified(path, expected):
    data = path.read_bytes()
    assert hashlib.sha256(data).hexdigest() == expected
    assert word(data, 0) == len(data)
    return data


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--rules', type=Path, required=True)
    parser.add_argument('--nodes', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    rules = verified(args.rules, RULES_SHA)
    nodes = verified(args.nodes, NODES_SHA)
    configs = array(rules, 4, 0x80802985, 192)
    assert len(configs) == 53
    selected = []
    for index, config in enumerate(configs):
        matches = []
        entries = array(rules, config + 0xB4, 0x80800408, 4)
        for entry_index, entry in enumerate(entries):
            target = entry + word(rules, entry)
            if word(rules, target) == KEY:
                assert word(rules, target - 4) == 0x808007CB
                assert rules[target + 4:target + 8] == bytes.fromhex('01000000')
                matches.append(dict(entry_index=entry_index, pointer_offset=entry,
                    pointer_raw=f'{word(rules, entry):08x}', key_offset=target,
                    typed_assignment=rules[target - 4:target + 8].hex()))
        if matches:
            selected.append(dict(config_index=index, config_offset=config,
                category=f'{word(rules, config):08x}', initializer_count=len(entries),
                matches=matches, nodes=[]))
    assert [row['config_index'] for row in selected] == [8, 9, 18, 22]
    by_category = {int(row['category'], 16): row for row in selected}
    node_entries = array(nodes, 4, 0x808018A7, 8)
    assert len(node_entries) == 338
    for index, entry in enumerate(node_entries):
        node = entry + 4 + word(nodes, entry + 4)
        assert word(nodes, node) == word(nodes, entry)
        category = word(nodes, node + 0x5C)
        if category not in by_category:
            continue
        child = node + 0x10 + word(nodes, node + 0x10)
        assert word(nodes, child) == 0xFFFFFFFF
        by_category[category]['nodes'].append(dict(node_index=index,
            node_offset=node, public_hash=f'{word(nodes, node):08x}',
            authored_identifier=name_at(nodes, node + 0x2C),
            category_raw=f'{category:08x}', special_child_offset=child,
            special_child_first_word='ffffffff'))
    assert [n['node_index'] for n in by_category[0x736DC439]['nodes']] == [15, 16]
    result = dict(status='source-qualified legitimate initializer candidate; no runtime',
        key=f'{KEY:08x}', rules=dict(tag='80b1a06d', schema='80802951',
            sha256=RULES_SHA, bytes=len(rules)),
        node_source=dict(tag='80a60d9f', schema='80801915',
            sha256=NODES_SHA, bytes=len(nodes)), configurations=selected,
        native_path=dict(source='personal-respawn-source-007/native-source',
            selection='003adbb0 calls0046b244. These nodes have child firstwordffffffff, so ordinary00394f04 uses node+5c;00394df0 finds the matching C0-byte configuration by its first word.',
            merge='003ad704 obtains selected configuration00395040, clears the effective map, and passes config+b4 to002863e4. It then merges normal delay values, S01 state, lifetime and definition modifiers; those later inputs can override this key.',
            typed_conversion='00213abc converts class808007cb to Boolean80800004 and copies its byte to runtime payload+8.003abdc8 requires this exact type and a nonzero payload.'),
        candidate='Normal Crota node15 is already implemented and has an ordinary route. Qualify the actual selected configuration/effective key and current logical player at runtime before any death or PhaseIndex publication.',
        limits=['No live selection, effective map, death, callback or visible behavior observed here.',
            'Node+5c configuration category is distinct from Director ActivityType.',
            'No key name, universal default, S01 ownership or generic Boolean effect inferred.',
            'Config18 has no direct matching main Activity-node in this finite table; other providers remain possible.',
            'Cayde021 actual map absence remains unchanged.'],
        native_calls=0, memory_writes=0, runtime=False)
    with args.output.open('x') as output:
        output.write(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
