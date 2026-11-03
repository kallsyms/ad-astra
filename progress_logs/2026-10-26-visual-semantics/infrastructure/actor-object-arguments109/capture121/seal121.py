#!/usr/bin/env python3
"""Pin the corrected capture CUI component map and outgoing row-property edge."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[2]
sys.path[:0] = [str(BASE / 'environment/lifetime-source106'), str(Path('tools').resolve())]
from seal_source106 import image
from inspect_cui_program import inspect_program


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--program', type=Path, required=True)
    parser.add_argument('--output', type=Path)
    parser.add_argument('--compare', type=Path)
    args = parser.parse_args()
    elf = Path('.d1/ps3-capture/EBOOT.1.24.ca.elf')
    assert digest(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    read = image(elf)
    def word(address):
        return int.from_bytes(read(address, address + 4)[0], 'big')
    def raw(address, size):
        return read(address, address + size)[0]

    program = inspect_program(args.program.read_bytes())
    assert program['sha256'] == '26da921e0e395efdfa0d79d85d257acd4bdad05559a0352c4fc0de3bc3d806f6'
    assert program['children'] == []
    # 82b694 reserves component0 for the existing root object. Its mutable
    # component counter starts1; 82b42c uses and increments it per local UID row.
    assert word(0x82B6DC) == 0x3B000001
    assert word(0x82B884) == 0xB3010194
    assert word(0x82B894) == 0x4BFFFB99
    assert word(0x82B5DC) == 0x90640000
    assert word(0x82B614) == 0x30630001
    assert word(0x82B620) == 0xB0780000
    def component(index):
        assert 1 <= index <= len(program['widgets'])
        return program['widgets'][index - 1]
    array_binding = program['bindings'][4]
    row_binding = program['bindings'][13]
    assert [pair['code'] for pair in array_binding['source_path']['pairs']] == [0x804, 0x2B2, 0, 0]
    assert [pair['code'] for pair in array_binding['destination_path']['pairs']] == [0xA07]
    assert array_binding['destination_component'] == 11
    assert component(11)['class_uid'] == '65127262d23d9790'
    assert component(12)['class_uid'] == '800bfb220faa055b'
    assert row_binding['source_component'] == 12 and row_binding['destination_component'] == 25
    assert [pair['code'] for pair in row_binding['source_path']['pairs']] == [0x804, 1]
    assert [pair['code'] for pair in row_binding['destination_path']['pairs']] == [0x602]
    assert component(25)['class_uid'] == '000000007d1bd221'
    assert component(11) != program['widgets'][11], 'old direct-index mapping must not recur'

    # Resolve only the two concrete class descriptors and their actual factories.
    assert raw(0x18E7AC0, 8).hex() == '65127262d23d9790'
    assert word(0x18E7ACC) == 0x1872DA0 and word(0x1872DA0) == 0xFF6D4C
    assert word(0xFF6DE4) == 0x30A54C48
    assert word(0x842718) == 0x30644C48
    assert word(0x842734) == 0x30894D30 and word(0x84273C) == 0x38E00015
    assert raw(0x1344304, 32).split(b'\0')[0] == b'cui::c_list_view_widget'
    assert raw(0x18E7E58, 8).hex() == '000000007d1bd221'
    assert word(0x18E7E64) == 0x1876560 and word(0x1876560) == 0x1022C74
    assert word(0x1022D10) == 0x30A59D20  # signed low half -> 01c69d20
    assert word(0x86C9C0) == 0x30639D20
    assert raw(0x1346224, 32).split(b'\0')[0] == b'c_bitmap_widget'

    spans = []
    for start, end, role in [
        (0x82B6DC, 0x82B734, 'root component0 and initial counter1'),
        (0x82B880, 0x82B898, 'pass exact mutable component counter to recursive allocator'),
        (0x82B42C, 0x82B634, 'children first, then local16B UID rows stored and counter incremented'),
        (0x18E7AB8, 0x18E7AD8, 'actual list-view descriptor, UID and factory OPD'),
        (0x1872DA0, 0x1872DA8, 'list-view factory OPD'),
        (0xFF6D4C, 0xFF6F0C, 'list-view constructor uses metadata01c64c48'),
        (0x842318, 0x8423C0, '21 exact list-view property UID literals'),
        (0x8423C0, 0x84274C, 'list-view registration,21 properties and parent01c64d30'),
        (0x1344304, 0x1344320, 'retail list-view class literal'),
        (0x8483F4, 0x848528, 'view data-object assignment and notifier'),
        (0x848528, 0x8488D0, 'view typed data path delegation'),
        (0x8409C4, 0x841970, 'actual list-view update reads array and delegates each row data object'),
        (0x18E7E50, 0x18E7E70, 'exact bitmap descriptor and UID'),
        (0x1876560, 0x1876568, 'bitmap factory OPD'),
        (0x1022C74, 0x1022D7C, 'bitmap constructor uses metadata01c69d20'),
        (0x86C880, 0x86CA60, 'bitmap property registration and retail class literal pointer'),
        (0x1346224, 0x1346238, 'retail bitmap class literal'),
    ]:
        data, offset, flags = read(start, end)
        spans.append(dict(start=f'{start:08x}', end_exclusive=f'{end:08x}', role=role,
                          file_offset=offset, pt_load_flags=flags, raw_hex=data.hex(), sha256=digest(data)))
    result = dict(status='source-only corrected concrete Capture row binding; no grade or runtime',
                  case_id='actors::go.bap.ObjectCaptureArgument.Revision',
                  source_id='sym_e39c86878cbbfcd856414883',
                  canonical_elf_sha256=digest(elf.read_bytes()),
                  patch_manifest='progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json',
                  prior='capture115/source115.json remains chronological evidence; its binding4 local-widget11 join is superseded.',
                  program=dict(tag='80aa209d', sha256=program['sha256'], children=program['children']),
                  array_binding=array_binding, array_destination_widget=component(11),
                  row_binding=row_binding, row_source_widget=component(12), row_destination_widget=component(25),
                  exact_findings=[
                      'In this no-child program, component11 is local10 list-view; component12 is local11 list-item-view; component25 is local24 bitmap.',
                      'Binding4 routes the retained capture array to the actual list-view packed property0a07.',
                      'Binding13 explicitly routes list-item-view path[0804,1] to bitmap property0602. The prior row property1/source057 connection is a separate retained producer/model proof.',
                      'The generic list-view update obtains each array row and delegates its data object; this is a source path, not an observed live widget instance.'],
                  remaining=[
                      'The exact bitmap0602 style/native application and its Revision-sensitive rendered behavior remain unqualified.',
                      'No live mode1/keyb3c1251b=beae5e70 context or matching widget instance has been acquired.',
                      'Do not infer property names, units, immunity, source-key namespace, other CUI index conventions, or scoreboard descriptor indexing.'],
                  spans=spans)
    rendered = json.dumps(result, indent=2, sort_keys=True) + '\n'
    if args.compare:
        assert args.compare.read_text() == rendered
    if args.output:
        with args.output.open('x') as output:
            output.write(rendered)
    print(json.dumps(dict(sha256=digest(rendered.encode()), spans=len(spans), corrected_components=[11, 12, 25])))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
