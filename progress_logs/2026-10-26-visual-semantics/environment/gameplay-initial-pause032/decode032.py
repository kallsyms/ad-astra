"""Decode constructor/writer witnesses with the independent native ELF layouts."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--input', type=Path, default=Path(__file__).with_name('constructor-publication032.json'))
    parser.add_argument('--output', type=Path, default=Path(__file__).with_name('native-decode032.json'))
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools.resolve()))
    from analyze_story_sensors import sensor_records
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits

    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    evidence = json.loads(args.input.read_text())
    outputs = []
    for case in evidence['cases']:
        decoded = []
        retained_world = None
        for record in case['actual_F15_records']:
            payload = bytes.fromhex(record['payload_hex'])
            assert len(payload) >= 17
            assert int.from_bytes(payload[9:13], 'big') == 5
            assert len(payload) == 17 + int.from_bytes(payload[13:17], 'big')
            stream = sensor_records(payload[17:], include_payload=True)
            matches = [value for value in stream['records'] if value['variant'] == 15]
            assert len(matches) == 1
            framed = matches[0]
            assert framed['payload_hex'] == record['record_hex']
            assert framed['bits'] == record['record_bits']
            assert stream['sequence'] == record['sequence']
            data = bytes.fromhex(framed['payload_hex'])
            reader = Bits(data)
            reset, present = bool(reader.u(1)), bool(reader.u(1))
            assert present
            fields = native.read(reader, 0x808008D0)
            assert reader.pos == framed['bits']
            padding = len(data) * 8 - reader.pos
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            clock = next(value for value in fields if value['offset'] == '4460')
            ticks, world_present = None, False
            if clock['present']:
                child = {value['offset']: value for value in clock['value']}
                ticks = child['0']['value'] ^ 0x80000000
                if ticks >= 0x80000000:
                    ticks -= 0x100000000
                world_present = child['8']['present']
                if world_present:
                    retained_world = child['8']['value']
                assert ticks == record['clock']['Ticks']
                assert world_present == (record['clock']['WorldID'] is not None)
                assert retained_world == 700
            else:
                assert record['clock'] is None
            decoded.append(dict(stage=record['stage'], schema='808008d0', reset=reset,
                record_bits=framed['bits'], zero_padding_bits=padding,
                payload_sha256=hashlib.sha256(payload).hexdigest(),
                record_sha256=hashlib.sha256(data).hexdigest(),
                ticks=ticks, WorldID_present=world_present, retained_synthetic_world=retained_world,
                sequence=stream['sequence'], fields=fields))
        sample = decoded[-1]
        assert sample['stage'] == 'sample_committed'
        assert sample['ticks'] == case['sample_committed']['ticks']
        assert sample['sequence'] - case['Playing_committed']['origin'] == sample['ticks']
        outputs.append(dict(initially_paused=case['initially_paused'], records=decoded))

    left, right = outputs
    assert left['initially_paused'] is False and right['initially_paused'] is True
    assert left['records'][1]['record_sha256'] == right['records'][1]['record_sha256']
    assert (left['records'][-1]['ticks'], right['records'][-1]['ticks']) == (1199, 300)
    result = dict(status='pass', kind='offline actual Go constructor/writer payload plus independent pristine native-layout decode',
        elf_sha256=hashlib.sha256(args.elf.read_bytes()).hexdigest(),
        input_sha256=hashlib.sha256(args.input.read_bytes()).hexdigest(),
        records_decoded=sum(len(value['records']) for value in outputs), cases=outputs,
        pre_Playing_scene_F15_bodies_identical=True,
        limits=['admission_prepared is constructor serialization, not a transport write',
                'scene_committed and sample_committed are post-writer plaintext payloads after actual complete transport writes',
                'synthetic private selection/world700/character901 and deterministic logical input ticks; no emulator, image, real Director or retail policy claim',
                'native descriptors establish complete bit interpretation, not an additional live guest observation'])
    assert result['elf_sha256'] == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(status='pass', records=result['records_decoded'], samples=[1199, 300])))


if __name__ == '__main__':
    main()
