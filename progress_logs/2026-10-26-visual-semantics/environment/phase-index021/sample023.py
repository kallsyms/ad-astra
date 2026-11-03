"""Reuse the exact eligibility reader and standard catalog for held F16 index."""
import argparse
import json
from pathlib import Path

import read_eligibility023 as eligibility
from rpcs3_sensor_catalog import catalog
from rpcs3ctl import PineClient


def lifetime(client):
    rows = [row for row in catalog(client)['sensors']
            if row['key'] == '24c67333' and row['variant'] == 16]
    eligibility.require(len(rows) == 1, 'one exact common Crota F16 required')
    row = rows[0]
    eligibility.require(row['auth_schema'] == '808008a3' and
                        not row['initial_pending'], 'initialized typed F16 required')
    resource = eligibility.pointer(row['resource_address'], 0x118)
    sensor = eligibility.pointer(row['sensor_address'], 0x44)
    handle = client.read('read32', resource + 0x104)
    header = client.read_many([('read32', sensor), ('read32', sensor + 4),
                               ('read32', sensor + 12)])
    eligibility.require(header == [0x24C67333, (16 << 24) | row['index'], 0x808008A3],
                        'exact F16 header changed')
    values = client.read_many([('read8', resource + 0x108),
                               ('read32', resource + 0x10C),
                               ('read32', resource + 0x110)])
    return dict(catalog_entry=row, sensor_handle=handle,
                Phase=values[0], PhaseIndex=values[1], PhaseHash=f'{values[2]:08x}')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binding', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    binding = json.loads(args.binding.read_text())
    before = binding['owned_before']
    code = eligibility.source_words(Path(__file__).with_name('eligibility-source021.json'))
    code.update({0x00C0F780: 0x8B1E0108, 0x00C0F784: 0x839E010C,
                 0x00C0F7F4: 0x307E0108, 0x00C08068: 0x80630110})
    client = eligibility.RecordedReads(PineClient(28012))
    result = {}
    with args.output.open('x') as output:
        try:
            result['eligibility_before'] = eligibility.snapshot(
                client, before, code, binding['logical_player'])
            client.stage = 'common-F16'
            first = lifetime(client)
            second = lifetime(client)
            eligibility.require(first == second, 'common F16 changed during sample')
            result['lifetime'] = first
            result['eligibility_after'] = eligibility.snapshot(
                client, before, code, binding['logical_player'])
            eligibility.require(result['eligibility_before']['avatar_word'] ==
                                result['eligibility_after']['avatar_word'],
                                'avatar changed across F16 sample')
            result.update(status='sampled', memory_writes=0, native_calls=0)
        except Exception as error:
            result.update(status='refused', stage=client.stage, error=str(error))
            raise
        finally:
            result['successful_native_words'] = client.reads
            output.write(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
