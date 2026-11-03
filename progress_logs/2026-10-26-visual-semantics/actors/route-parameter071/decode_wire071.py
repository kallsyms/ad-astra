"""Decode the six original route071 writes with pristine native descriptors."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def require(value, message):
    if not value:
        raise RuntimeError(message)


def field(rows, offset, *, optional=False):
    row, = [r for r in rows if r['offset'] == offset]
    if optional and not row['present']:
        return None
    require(row['present'], 'required native field is absent: ' + offset)
    return row['value']


def actor_model(rows, committed):
    generation = field(rows, '0', optional=True)
    require(generation is None or generation == committed['Generation'], 'actor generation differs')
    require(field(rows, '4') - 1 == committed['Unknown04'] == 0
            and field(rows, '5') - 1 == committed['Unknown05'] == 0
            and bool(field(rows, '6')) == committed['Enabled'], 'actor flags/enums differ')
    require(all(field(rows, key, optional=True) is None for key in ('8', 'b0', '8c0')),
            'unexpected transform/Commands/Passengers input')
    route = field(rows, '2c', optional=True)
    if route is not None:
        reference = field(route, '24')
        model = dict(Unknown00=field(route, '0'), Unknown04=field(route, '4'), Unknown05=field(route, '5'),
                     Reference=dict(Registry=field(reference, '0'), Family=field(reference, '4') - 1,
                                    Index=field(reference, '6') - 32768),
                     Operation=field(route, '2c') - 1)
        require(field(field(route, '8'), '0') == 0 and field(field(route, '8'), '4') == []
                and field(field(route, '30'), '0') == 0 and field(field(route, '30'), '4') == [],
                'unexpected named/opaque route arguments')
        require(all(model[key] == committed['Route'][key] for key in model), 'whole decoded route differs')
    else:
        model = None
    return dict(generation_on_wire=generation, effective_generation=committed['Generation'],
                enabled=bool(field(rows, '6')), route=model,
                commands_present=False, passengers_present=False)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--receipts', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    digest = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    require(digest(args.elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8',
            'pristine native ELF differs')
    receipts = [json.loads(line) for line in args.receipts.read_text().splitlines()]
    written = [row for row in receipts if row.get('status') == 'written']
    require([r['case_id'] for r in written] == ['ROUTE071-' + x for x in ('setup', 'retire-A', 'create-A', 'retire-B', 'create-B', 'stop')],
            'actual written sequence differs')
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    schemas = {1: 0x8080071E, 2: 0x80800868, 15: 0x808008D0}
    wanted = {r['result']['sensor_sequence_after']: r for r in written}
    result = []
    for line in args.trace.read_text().splitlines():
        row = json.loads(line)
        if row.get('direction') != 'server_to_client' or row.get('id') != 9:
            continue
        payload = bytes.fromhex(row['payload_hex'])
        if len(payload) < 17 or int.from_bytes(payload[9:13], 'big') != 5:
            continue
        require(len(payload) == 17 + int.from_bytes(payload[13:17], 'big'), 'incomplete original S05')
        stream = sensor_records(payload[17:], True)
        receipt = wanted.get(stream['sequence'])
        if receipt is None or row['context'] != receipt['result']['response_context_after']:
            continue
        require(receipt['result']['requested'] == receipt['result']['committed'], 'whole writer did not commit requested snapshot')
        expected = [(1, 5), (2, 6), (15, 0)] if receipt['request']['action'] == 'setup' else [(2, 6), (15, 0)]
        require([(r['variant'], r['index']) for r in stream['records']] == expected,
                'unexpected companion authority')
        records = []
        for record in stream['records']:
            family = record['variant']
            require(record['key'] == ('4786c0e0' if family == 15 else '420903e4'), 'foreign registry')
            blob = bytes.fromhex(record['payload_hex'])
            if family == 15:
                # This companion's complete framed bytes are retained, but
                # scoreboard-specific codec behavior is outside this audit.
                records.append(dict(record=record, schema=f'{schemas[family]:08x}',
                                    framing_only=True, complete_native_authority=False))
                continue
            bits = Bits(blob)
            require([bits.u(1), bits.u(1)] == [0, 1], 'actual reset/authority flags differ')
            fields = native.read(bits, schemas[family])
            require(bits.u(1) == 0 and bits.pos == record['bits'], 'whole native authority boundary differs')
            padding = len(blob) * 8 - bits.pos
            require(0 <= padding < 8 and (padding == 0 or bits.u(padding) == 0), 'native padding differs')
            model = None
            if family == 2:
                model = actor_model(fields, receipt['result']['committed']['actor'])
            elif family == 1:
                parent = receipt['result']['committed']['parent']
                require(field(fields, '44') == parent['Generation']
                        and field(fields, '48') == parent['SpawnSeed'], 'parent generation/seed differs')
                counts = field(fields, '2c')
                require(field(counts, '0') == 1 and field(field(counts, '4')[0], '2') - 32768 == 0,
                        'fixed-only parent demand differs')
            records.append(dict(record=record, schema=f'{schemas[family]:08x}', full_native_fields=fields,
                                model=model, consumed_bits=record['bits'], padding_bits=padding,
                                complete_native_authority=True))
        result.append(dict(case_id=receipt['case_id'], original_frame=row['frame_order'],
                           connection=row['conn_index'], frame_unix=row['frame_ts'], response_context=row['context'],
                           sequence=stream['sequence'], original_S05_body_hex=payload[17:].hex(),
                           original_frame_sha256=hashlib.sha256(payload).hexdigest(),
                           request_sha256=receipt['request_sha256'], records=records, receipt=receipt))
    require(len(result) == len(written), 'missing/duplicate original write')
    output = dict(status='all six original S05 frames decoded/joined; no automatic native effect grade',
                  trace_sha256=digest(args.trace), receipts_sha256=digest(args.receipts), elf_sha256=digest(args.elf),
                  complete_authorities=sum(record['complete_native_authority']
                                           for row in result for record in row['records']), writes=result,
                  limits=['All six updates use typed Restart generations1 through6; no old-generation restoration is asserted.',
                          'All original reset bits and optional fields are independently decoded; F15 remains framing-only.',
                          'Fresh native absence/body/applicability and the B backing-address refusal are separately bracketed; no visual-effect grade follows from writes alone.'])
    with args.output.open('x') as stream:
        json.dump(output, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(original_frames=len(result), complete_native_authorities=output['complete_authorities'])))


if __name__ == '__main__':
    main()
