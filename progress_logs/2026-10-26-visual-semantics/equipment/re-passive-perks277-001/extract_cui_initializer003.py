"""Read literal CUI registrations from two fixed pristine item initializers.

This is constant propagation over straight-line initialization code, not native
execution or a general disassembler. Unknown values stay unknown. Only the
recorded registrar calls and their already-written metadata are reported.
"""

import argparse
import hashlib
import json
import struct
from pathlib import Path

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN
from capstone.ppc import PPC_OP_IMM, PPC_OP_MEM, PPC_OP_REG


ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
EXPECTED = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--initializer', choices=('widget', 'item-model'), default='widget')
arguments = parser.parse_args()
START, END = {'widget': (0x7CC738, 0x7CD3C4),
              'item-model': (0x7BCCF0, 0x7BE100)}[arguments.initializer]
OUTPUT = Path('/tmp/d1-visual-semantics-20261026/equipment-passive277-source003') / (
    'cui-registration-literals.json' if arguments.initializer == 'widget' else
    'itemmodel-registration-literals.json')

data = ELF.read_bytes()
assert hashlib.sha256(data).hexdigest() == EXPECTED
program_offset = struct.unpack_from('>Q', data, 32)[0]
program_size, program_count = struct.unpack_from('>HH', data, 54)
segments = []
for index in range(program_count):
    kind, _, offset, address, _, size, _, _ = struct.unpack_from(
        '>IIQQQQQQ', data, program_offset + index * program_size)
    if kind == 1:
        segments.append((offset, address, size))


def original(address, size):
    for offset, base, extent in segments:
        if base <= address and address + size <= base + extent:
            start = offset + address - base
            return data[start:start + size]
    return None


registers = {'r1': 0x10000000}  # Symbolic stack storage; never a live address.
written = {}
calls, unsupported = [], []


def load(address, size):
    if address is None:
        return None
    raw = original(address, size)
    values = [written.get(address + i, raw[i] if raw is not None else None)
              for i in range(size)]
    return None if None in values else int.from_bytes(bytes(values), 'big')


def value(operand, instruction):
    if operand.type == PPC_OP_IMM:
        return operand.imm
    if operand.type == PPC_OP_REG:
        return registers.get(instruction.reg_name(operand.reg))
    return None


def memory_address(operand, instruction):
    assert operand.type == PPC_OP_MEM
    base = registers.get(instruction.reg_name(operand.mem.base))
    return None if base is None else base + operand.mem.disp


decoder = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
decoder.detail = True
raw = original(START, END - START)
assert raw is not None
instructions = list(decoder.disasm(raw, START))
assert sum(i.size for i in instructions) == len(raw)

for instruction in instructions:
    name, operands = instruction.mnemonic, instruction.operands
    destination = (instruction.reg_name(operands[0].reg)
                   if operands and operands[0].type == PPC_OP_REG else None)
    if name in ('li', 'lis'):
        literal = value(operands[1], instruction)
        registers[destination] = literal << 16 if name == 'lis' else literal
    elif name in ('addi', 'addic', 'ori', 'xori'):
        left, right = (value(x, instruction) for x in operands[1:])
        registers[destination] = (None if left is None or right is None else
                                  left | right if name == 'ori' else
                                  left ^ right if name == 'xori' else left + right)
    elif name == 'cntlzw':
        source = value(operands[1], instruction)
        registers[destination] = (None if source is None else
                                  32 - (source & 0xFFFFFFFF).bit_length())
    elif name == 'rlwinm':
        source, shift, begin, end = (value(x, instruction) for x in operands[1:])
        assert shift is not None and begin is not None and end is not None
        mask = sum(1 << (31 - bit) for bit in range(32)
                   if (begin <= bit <= end if begin <= end else
                       bit >= begin or bit <= end))
        word = None if source is None else source & 0xFFFFFFFF
        registers[destination] = (None if word is None else
                                  ((word << shift) | (word >> ((32 - shift) % 32)))
                                  & mask & 0xFFFFFFFF)
    elif name == 'clrldi':
        source, begin = (value(x, instruction) for x in operands[1:])
        assert begin is not None and 0 <= begin <= 63
        registers[destination] = (None if source is None else
                                  source & ((1 << (64 - begin)) - 1))
    elif name in ('lwz', 'ld', 'lbz', 'lhz'):
        registers[destination] = load(memory_address(operands[1], instruction),
                                      {'lwz': 4, 'ld': 8, 'lbz': 1, 'lhz': 2}[name])
    elif name in ('stw', 'std', 'stb', 'sth', 'stdu'):
        address = memory_address(operands[1], instruction)
        source = value(operands[0], instruction)
        size = {'stw': 4, 'std': 8, 'stb': 1, 'sth': 2, 'stdu': 8}[name]
        if address is not None and source is not None:
            encoded = (source & ((1 << (size * 8)) - 1)).to_bytes(size, 'big')
            written.update({address + i: byte for i, byte in enumerate(encoded)})
        elif address is not None:
            for i in range(size):
                written[address + i] = None
        if name == 'stdu':
            registers[instruction.reg_name(operands[1].mem.base)] = address
    elif name == 'bl':
        target = operands[0].imm
        if target in (0x831448, 0x754F84):
            args = [registers.get('r' + str(i)) for i in range(3, 9)]
            row = {'call': hex(instruction.address), 'target': hex(target),
                   'args_r3_to_r8': [hex(x) if x is not None else None for x in args]}
            if target == 0x831448:
                count, fields = args[5], args[3]
                assert count is not None and 0 <= count <= 96
                assert fields is not None
                row['fields'] = [
                    {'index': i, 'name_uid': load(fields + i * 32, 8),
                     'type_object': load(fields + i * 32 + 8, 4),
                     'aux_type_object': load(fields + i * 32 + 12, 4),
                     'words16_28': [load(fields + i * 32 + j, 4) for j in (16, 20, 24, 28)]}
                    for i in range(count)]
                row['type_uid'] = load(args[2], 8) if args[2] is not None else None
            else:
                pointer = args[5]
                text = original(pointer, 128) if pointer is not None else None
                row['class_name'] = text.split(b'\0', 1)[0].decode() if text else None
                fields, count = args[2], args[4]
                assert fields is not None and count is not None and 0 <= count <= 32
                row['class_fields'] = [
                    {'index': i, 'name_uid': load(fields + i * 48, 8),
                     'words8_44': [load(fields + i * 48 + j, 4)
                                    for j in range(8, 48, 4)]}
                    for i in range(count)]
            calls.append(row)
        if not 0xD98000 <= target < 0xD99000:
            for i in range(3, 13):
                registers['r' + str(i)] = None
    elif name in ('mflr', 'mtlr', 'nop'):
        if name == 'mflr':
            registers[destination] = None
    else:
        unsupported.append({'address': hex(instruction.address), 'instruction': str(instruction)})
        raise ValueError(unsupported[-1])

result = {'scope': __doc__, 'initializer': arguments.initializer,
          'elf_sha256': EXPECTED, 'start': hex(START), 'end': hex(END),
          'source_bytes_sha256': hashlib.sha256(raw).hexdigest(), 'calls': calls,
          'unsupported': unsupported}
if arguments.initializer == 'widget':
    assert original(0x7CC768, 4).hex() == '7fe40034'  # cntlzw r4,r31
    assert original(0x7CC770, 4).hex() == '5484dffe'  # rlwinm mask bit31
    assert original(0x7CC780, 4).hex() == '68840001'  # xori r4,r4,1
    assert load(0x1B418D8, 4) == 1
    assert calls[2]['class_name'] == 'cui::c_investment_item_widget'
    assert calls[-1]['args_r3_to_r8'][0] == '0x1c625e8'
    assert calls[-1]['fields'][22]['aux_type_object'] == 0x1C62338
    assert calls[-1]['fields'][22]['name_uid'] == 0x368E73F0F694305D
    result['class_metadata_name_uid'] = f'{load(0x18E70D0, 8):016x}'
else:
    assert calls[-1]['args_r3_to_r8'][0] == '0x1c62338'
    assert calls[-1]['fields'][11]['name_uid'] == 0x47DE564A4CB90ED0
    assert calls[-1]['fields'][11]['type_object'] == 0x1C63D30
assert hashlib.sha256(ELF.read_bytes()).hexdigest() == EXPECTED
result['checks'] = 'Literal instruction/registration joins and ELF before/after hash passed.'
OUTPUT.write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps({'calls': [{k: v for k, v in c.items()
                            if k not in ('fields', 'class_fields')} for c in calls]}))
