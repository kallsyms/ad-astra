#!/usr/bin/env python3
"""Pin the exact authored capture-array widget edge and its native class."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / 'environment/lifetime-source106'))
from seal_source106 import image


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--output', type=Path)
    p.add_argument('--compare', type=Path)
    args = p.parse_args()
    elf = Path('.d1/ps3-capture/EBOOT.1.24.ca.elf')
    assert digest(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    read = image(elf)
    def raw(a, n):
        return read(a, a + n)[0]
    def word(a):
        return int.from_bytes(raw(a, 4), 'big')
    assert raw(0x18e7aa0, 8).hex() == '800bfb220faa055b'
    assert word(0x18e7aac) == 0x1872d18 and word(0x1872d18) == 0xff5fe0
    assert word(0x84043c) == 0x30644c18
    assert word(0x840444) == 0x30884d30
    assert word(0x849a50) == 0x30634d30
    assert word(0x849a3c) == 0x30874cf0
    assert word(0x849a54) == 0x38e00012
    assert raw(0x13442c0, 28).split(b'\0')[0] == b'cui::c_list_item_view_widget'
    assert raw(0x1344624, 24).split(b'\0')[0] == b'cui::c_view_widget'
    assert raw(0x849758, 8).hex() == '6d0dff1aaa39ace8'
    selected_path = HERE / 'selected-program115.json'
    selected = json.loads(selected_path.read_text())
    assert selected['sha256'] == '26da921e0e395efdfa0d79d85d257acd4bdad05559a0352c4fc0de3bc3d806f6'
    assert selected['widget']['class_uid'] == '800bfb220faa055b'
    spans = []
    for start, end, role in [
        (0x18e7a98, 0x18e7ab8, 'exact widget UID and factory OPD'),
        (0x1872d18, 0x1872d20, 'factory OPD resolves to FF5fe0'),
        (0xff5fe0, 0xff62dc, 'factory and constructor; canonical bytes override allocator-noreturn decompilation'),
        (0x13f8628, 0x13f8680, 'derived widget virtual dispatch OPDs'),
        (0x840300, 0x840320, 'four derived property name UID literals'),
        (0x840320, 0x840478, 'derived metadata1c64c18 and parent1c64d30 registration'),
        (0x13442c0, 0x13442dc, 'exact retail derived class literal'),
        (0x754f84, 0x754fa8, 'metadata parent/property table constructor'),
        (0x754fa8, 0x7550d4, 'lazy parent initialization and inherited scope increment'),
        (0x849720, 0x8497b0, 'eighteen parent property UID literals'),
        (0x8497b0, 0x849a64, 'parent c_view_widget metadata1c64d30 table and parent1c64cf0'),
        (0x1344624, 0x1344638, 'exact retail parent class literal'),
        (0x846440, 0x8464e0, 'next sizing-container metadata1c64cf0 registration'),
        (0x848100, 0x848300, 'parent constructor and four selector lookups'),
        (0x8488d0, 0x848c50, 'generic view object dispatch; not an identified row Revision render callback'),
    ]:
        data, offset, flags = read(start, end)
        spans.append(dict(start=f'{start:08x}', end_exclusive=f'{end:08x}',
                          role=role, file_offset=offset, pt_load_flags=flags,
                          raw_hex=data.hex(), sha256=digest(data)))
    report = dict(status='source-only concrete authored widget continuation; no runtime or grade',
                  case_id='actors::go.bap.ObjectCaptureArgument.Revision',
                  ast_id='sym_e39c86878cbbfcd856414883',
                  canonical_elf_sha256=digest(elf.read_bytes()),
                  patch_manifest='progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json',
                  selected_program=selected,
                  selected_program_receipt_sha256=digest(selected_path.read_bytes()),
                  exact_join=['Existing110 root capture property02b2 delegates mode1 row array through path[0804,02b2,0,0].',
                              'Actual installed program80aa209d binding4 assigns that array to widget11 packed property0a07.',
                              'Widget11 UID800bfb220faa055b maps descriptor018e7a98→OPD01872d18→factoryFF5fe0.',
                              'Native840320 registers its metadata01c64c18 as cui::c_list_item_view_widget with four own properties and parent01c64d30.',
                              'Native8497b0 registers parent01c64d30 as cui::c_view_widget with eighteen properties and parent01c64cf0. Parent table row7 has opaque nameUID6d0dff1aaa39ace8; no semantic name is assigned from this alone.'],
                  remaining=['Complete packed property0a07 reflection/scope mapping and row property1 notifier→actual child refresh/render use remain unqualified.',
                             'Installed Moon physical80aa856a definition+120=0 is qualified in110; an actually loaded mode1/keyb3c1251b=selectorbeae5e70 context and matching widget instance are still needed.',
                             'The nearby80aa2115/80aa211c resource words are not a proven row template and are not followed as one.'],
                  limits=['No absence claim from the bounded275-program source selection.',
                          'Array binding and a retail class literal do not prove Revision-sensitive pixels or a universal HUD role.',
                          'No new runtime, PINE, Go, source edit, inventory or master update.'],
                  archive=json.loads((HERE / 'archive115.json').read_text()),
                  archive_location='epyc2:/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/device-channels110/capture-layout115.tar.gz',
                  spans=spans)
    rendered = json.dumps(report, indent=2, sort_keys=True) + '\n'
    if args.compare:
        assert args.compare.read_text() == rendered
    if args.output:
        with args.output.open('x') as f:
            f.write(rendered)
    print(digest(rendered.encode()))


if __name__ == '__main__':
    main()
