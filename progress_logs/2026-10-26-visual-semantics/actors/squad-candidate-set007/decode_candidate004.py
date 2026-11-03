"""Strict complete F1/S05 decoder, using the canonical native field descriptors."""
import hashlib
from pathlib import Path
import struct

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def present(fields, offset):
    selected = [row for row in fields if row['offset'] == offset]
    if len(selected) != 1 or not selected[0]['present']:
        raise RuntimeError('required candidate authority field absent: ' + offset)
    return selected[0]['value']


class RecordDecoder:
    def __init__(self, elf):
        elf = Path(elf)
        blob = elf.read_bytes()
        if hashlib.sha256(blob).hexdigest() != 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8':
            raise RuntimeError('canonical candidate decoder ELF changed')
        phoff = struct.unpack_from('>Q', blob, 32)[0]
        size, count = struct.unpack_from('>HH', blob, 54)
        loads = [struct.unpack_from('>IIQQQQQQ', blob, phoff + index * size) for index in range(count)]
        if any(row[3] - row[2] != 0x10000 for row in loads if row[0] == 1 and row[5]):
            raise RuntimeError('ELF PT_LOAD mapping differs')
        self.native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
        self.native.layout(0x8080071e)
        self.native.layout(0x808015e1)

    def decode(self, record):
        if (record['key'], record['variant'], record['index']) != ('cbf226c5', 1, 31):
            raise RuntimeError('foreign CandidateSet sensor record')
        raw = bytes.fromhex(record['payload_hex'])
        bits = Bits(raw)
        if bits.u(1) != 0 or bits.u(1) != 1:
            raise RuntimeError('existing candidate authority without wire reset required')
        fields = self.native.read(bits, 0x8080071e)
        if bits.u(1) != 0 or bits.pos != record['bits']:
            raise RuntimeError('unexpected sensed body or incomplete candidate authority')
        padding = len(raw) * 8 - bits.pos
        if not 0 <= padding < 8 or bits.u(padding):
            raise RuntimeError('candidate authority padding differs')
        selection = present(fields, '40')
        demand = present(fields, '2c')
        count, values = present(demand, '0'), present(demand, '4')
        if count != len(values):
            raise RuntimeError('candidate demand count differs')
        reference = present(fields, '0')
        return dict(authority=fields, consumed_bits=record['bits'],
                    member_selection=[present(selection, str(index)) - 1 for index in range(4)],
                    generation=present(fields, '44'), seed=present(fields, '48'),
                    counts=[present(value, '2') - 0x8000 for value in values],
                    AIObjective=dict(Registry=present(reference, '0'), Family=present(reference, '4') - 1,
                                     Index=present(reference, '6') - 0x8000),
                    selector=present(fields, '68') - 1, attachment=present(fields, '6c') - 1)
