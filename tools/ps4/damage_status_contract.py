#!/usr/bin/env python3
"""Export read-only native damage-meter getter evidence for Orbis 56578."""

import argparse
import copy
import hashlib
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import write_json


CHECKS = {
    0x11C9450: ((0x11C945C, 'vmovss', 'xmm0, dword ptr [rdi + rax + 0x34]'),),
    0x4F6190: ((0x4F6190, 'mov', 'al, byte ptr [rdi + 0x30c]'),
               (0x4F6196, 'and', 'al, 1')),
    0x50E2D0: ((0x50E2F5, 'imul', 'rdx, rax, 0x3c'),
               (0x50E305, 'lea', 'rcx, [rdx + 0x320]'),
               (0x50E317, 'lea', 'rax, [rcx + rax*8 + 0x10]')),
    0x50E800: ((0x50E81C, 'test', 'dl, 6'),
               (0x50E82E, 'vmovss', 'xmm0, dword ptr [rsi + 0xc4]'),
               (0x50E845, 'vmulss', 'xmm0, xmm0, dword ptr [rdx + 0x310]'),
               (0x50E84F, 'vmovss', 'xmm0, dword ptr [rsi + 0x34]')),
    0x50EB70: ((0x50EB79, 'call', '0x50e800'),
               (0x50EB89, 'lea', 'rcx, [rdx + 0x2f8]'),
               (0x50EB9A, 'vmulss', 'xmm0, xmm0, dword ptr [rcx + rax*4 + 0x10]')),
    0x4F9AA0: ((0x4F9AA0, 'lea', 'rax, [rdi + 0x320]'),
               (0x4F9AB5, 'vmovss', 'xmm0, dword ptr [rax + rcx*8 + 0x34]')),
    0x50EC10: ((0x50EC30, 'call', '0x4f9aa0'),
               (0x50EC3A, 'vmulss', 'xmm0, xmm1, xmm0')),
    0x4F61B0: ((0x4F6428, 'call', '0x50eb70'),
               (0x4F6511, 'call', '0x50eb70')),
}


def setter_contract(image):
    """Retain a named setter, without invoking or recommending its operation."""
    if image.relative.get(0x19A6DC0 + 19 * 24) != 0x4F6160:
        raise ValueError('native invulnerability setter binding differs')
    function = image.function(0x4F6160)
    rows = {int(row['rva'], 16): row for row in function['instructions']}
    for at, operation, operands in (
            (0x4F6160, 'mov', 'al, byte ptr [rdi + 0x30c]'),
            (0x4F616B, 'and', 'al, 0xfd'),
            (0x4F616F, 'or', 'al, 2'),
            (0x4F6171, 'mov', 'byte ptr [rdi + 0x30c], al'),
            (0x4F6181, 'jmp', '0x2d94f0')):
        row = rows.get(at)
        if row is None or (row['operation'], row['operands']) != (operation, operands):
            raise ValueError('native invulnerability setter instruction differs')
    return dict(version=1, build=56578, executable_sha256=image.sha256,
                schema='8080236c', method_ordinal=19, method_name='set_is_invulnerable',
                method_table='019a6dc0', function=function,
                operation='Toggles bit1 at component+0x30c; preserves dead bit0.',
                notification='Owned component tailcalls2d94f0 with its full handle.',
                limits=('Source observation only. No method invocation or flag write. '
                        'Damage-consumer coverage and scripted death/resource semantics '
                        'are unqualified; raw flag editing omits the notification.'))


def source(blob, tag, root):
    count = struct.unpack_from('<Q', blob, root + 0x2E8)[0]
    field = root + 0x2F0
    header = field + struct.unpack_from('<q', blob, field)[0]
    if (not 0 < count <= 16 or struct.unpack_from('<QI', blob, header) !=
            (count, 0x808029CC)):
        raise ValueError('damage definition meter array differs')
    meters = []
    for index in range(count):
        at = header + 16 + index * 60
        slot, scale, initial, flags = struct.unpack_from('<iffB', blob, at)
        if slot != index or flags & ~7:
            raise ValueError('unsupported meter identity or flags')
        meters.append(dict(index=index, scale=scale, initial_fraction=initial, flags=flags))
    return dict(definition=tag, view=root, schema='80aac4e7',
                source_sha256=hashlib.sha256(blob).hexdigest(), meters=meters)


def export(image, player, node):
    types = native_type_index(image.blob)
    if types[0x80802C31]['size'] != 40 or types[0x808028DF]['size'] != 4:
        raise ValueError('native runtime meter widths differ')
    if types[0x8080236C]['guid'] != '1de71ad5':
        raise ValueError('native damage runtime class differs')
    if image.relative.get(0x1916EA8) != 0x123DB0:
        raise ValueError('native managed-object getter differs')
    for ordinal, address in ((2, 0x11C9450), (20, 0x4F6190), (22, 0x4F61B0)):
        if image.relative.get(0x19A6DC0 + ordinal * 24) != address:
            raise ValueError('native damage method-table binding differs')
    functions = {}
    for start, checks in CHECKS.items():
        function = image.function(start)
        rows = {int(row['rva'], 16): row for row in function['instructions']}
        for at, operation, operands in checks:
            row = rows.get(at)
            if row is None or (row['operation'], row['operands']) != (operation, operands):
                raise ValueError(f'native damage getter differs at {at:08x}')
        functions[f'{start:08x}'] = function
    functions['00123db0'] = image.function(0x123DB0)
    return dict(version=1, build=56578, executable_sha256=image.sha256,
                native_class=dict(schema='8080236c', guid='1de71ad5',
                                  method_table='019a6dc0',
                                  methods={'2': '011c9450', '20': '004f6190',
                                           '22': '004f61b0'}),
                functions=functions,
                definitions=[source(player, '80a6a128', 0xA28),
                             source(node, '817c2440', 2072)],
                managed_node_configs=['817a4ffb', '817a4ffe', '817a5001',
                                      '817a5191', '817a5194', '817a5197'],
                limits=('Read-only scalar/getter evidence. Base vitality is not current HP. '
                        'Player section modifiers are not evaluated. Secondary meter fraction '
                        'is retained separately; it is not substituted for the current scalar.'))


def validate(image, player, node):
    """Mutate private diagnostic inputs only, never an executable on disk."""
    controls = []

    class ChangedFunction:
        def __init__(self, address):
            self.address = address
            self.blob, self.relative, self.sha256 = image.blob, image.relative, image.sha256

        def function(self, start):
            function = copy.deepcopy(image.function(start))
            for row in function['instructions']:
                if int(row['rva'], 16) == self.address:
                    row['operands'] += ' changed'
            return function

    for expected in CHECKS.values():
        address = expected[0][0]
        try:
            export(ChangedFunction(address), player, node)
        except ValueError:
            controls.append(dict(kind='instruction', rva=f'{address:08x}', rejected=True))
        else:
            raise ValueError('changed native instruction was accepted')
    field = 2072 + 0x2F0
    header = field + struct.unpack_from('<q', node, field)[0]
    for offset, value, name in ((2072 + 0x2E8, 17, 'count'),
                                (header + 16, 5, 'meter-index'),
                                (header + 16 + 12, 0x80, 'flags')):
        changed = bytearray(node)
        changed[offset] = value
        try:
            source(changed, '817c2440', 2072)
        except ValueError:
            controls.append(dict(kind='source', field=name, rejected=True))
        else:
            raise ValueError('changed source definition was accepted')
    return dict(version=1, source_controls=controls, source_mutations=len(controls),
                offline_tests=3,
                limits='Static diagnostic inputs only; no guest binary or live memory modified.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--image', type=Path, required=True)
    parser.add_argument('--player-definition', type=Path, required=True)
    parser.add_argument('--node-definition', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--validation-output', type=Path)
    parser.add_argument('--setter-output', type=Path,
                        help='separate read-only setter proof; never invokes the setter')
    args = parser.parse_args()
    image = Image(args.image)
    player, node = args.player_definition.read_bytes(), args.node_definition.read_bytes()
    write_json(args.output, export(image, player, node))
    if args.validation_output:
        write_json(args.validation_output, validate(image, player, node))
    if args.setter_output:
        write_json(args.setter_output, setter_contract(image))


if __name__ == '__main__':
    main()
