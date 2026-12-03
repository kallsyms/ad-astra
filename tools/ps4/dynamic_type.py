#!/usr/bin/env python3
"""Normalize installed Orbis script-defined class metadata without executing it.

Member values are deliberately named `ordinal_or_offset`: method ordinals and
storage offsets share this column. A field's name never authorizes a method call
or writes to an instance. Inputs remain private extracted 80800000 resources.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct


def pointer(blob, field):
    if field < 0 or field + 8 > len(blob):
        raise ValueError('relative pointer field outside metadata')
    delta = struct.unpack_from('<q', blob, field)[0]
    target = field + delta
    if not delta or target < 4 or target >= len(blob):
        raise ValueError('relative pointer target outside metadata')
    return target


def name_at(blob, field):
    target = pointer(blob, field)
    end = blob.find(b'\0', target, min(target + 1025, len(blob)))
    if end < 0 or end == target:
        raise ValueError('missing bounded metadata name')
    name = blob[target:end].decode('utf-8')
    if any(ord(value) < 32 or ord(value) == 127 for value in name):
        raise ValueError('metadata name contains control characters')
    return name


def decode(blob):
    if len(blob) < 0x90 or struct.unpack_from('<Q', blob)[0] != len(blob):
        raise ValueError('dynamic metadata extent differs')
    parent, size, alignment = struct.unpack_from('<III', blob, 0x10)
    if not 0x80800000 <= parent <= 0x80FFFFFF or not 0 < size <= 0x1000000 or alignment not in (1, 2, 4, 8, 16):
        raise ValueError('unsupported dynamic metadata header')
    descriptor = pointer(blob, 0x28)
    if descriptor + 0x50 > len(blob) or struct.unpack_from('<I', blob, descriptor - 4)[0] != 0x80800131:
        raise ValueError('dynamic class descriptor marker differs')
    if struct.unpack_from('<I', blob, descriptor + 0x34)[0] != 0x8080010F:
        raise ValueError('dynamic member table marker differs')
    count = struct.unpack_from('<Q', blob, descriptor + 0x38)[0]
    if struct.unpack_from('<I', blob, descriptor + 0x40)[0] != size:
        raise ValueError('dynamic descriptor and header sizes differ')
    first = descriptor + 0x50
    if not 0 < count <= 4096 or first + count * 24 > len(blob):
        raise ValueError('dynamic member table exceeds resource')
    members = []
    for index in range(count):
        at = first + index * 24
        schema, value, kind = struct.unpack_from('<IIQ', blob, at + 8)
        if not 0x80800000 <= schema <= 0x80FFFFFF or not 0 < kind <= 255:
            raise ValueError('unsupported dynamic member descriptor')
        members.append(dict(index=index, record_offset=at, name=name_at(blob, at),
                            schema=f'{schema:08x}', ordinal_or_offset=value, kind=kind))
    return dict(version=1, format='orbis-script-class-metadata', source_sha256=hashlib.sha256(blob).hexdigest(),
                source_size=len(blob), guid=f'{struct.unpack_from("<I", blob, 8)[0]:08x}',
                parent=f'{parent:08x}', structure_size=size, alignment=alignment,
                qualified_name=name_at(blob, 0x58), class_name=name_at(blob, descriptor),
                descriptor_offset=descriptor, member_stride=24, members=members,
                limits='Names and raw metadata values only; method ordinals are not instance offsets or callable addresses.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('metadata', type=Path, help='extracted dynamic class tag with reference80800000')
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    result = decode(args.metadata.read_bytes())
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(f"{result['class_name']}: {len(result['members'])} named members, {result['structure_size']} bytes")


if __name__ == '__main__':
    main()
