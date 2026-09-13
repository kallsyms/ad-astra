#!/usr/bin/env python3
"""Check complete ARGB readbacks and export PNGs; exits nonzero on mismatch."""
import argparse
import json
from pathlib import Path
import struct
import zlib


def png(argb, width=128, height=64):
    def chunk(kind, data):
        return (struct.pack('>I', len(data)) + kind + data +
                struct.pack('>I', zlib.crc32(kind + data) & 0xffffffff))
    rgb = bytes(value for index, value in enumerate(argb) if index % 4)
    scan = b''.join(b'\0' + rgb[y*width*3:(y+1)*width*3] for y in range(height))
    return (b'\x89PNG\r\n\x1a\n' +
            chunk(b'IHDR', struct.pack('>IIBBBBB', width, height, 8, 2, 0, 0, 0)) +
            chunk(b'IDAT', zlib.compress(scan)) + chunk(b'IEND', b''))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('input_dir', type=Path, help='Contains rsx_alias_case0.argb through case3.argb')
    parser.add_argument('--output-dir', required=True, type=Path)
    args = parser.parse_args()
    args.output_dir.mkdir(parents=True, exist_ok=True)
    results = []
    for mode in range(4):
        data = (args.input_dir / f'rsx_alias_case{mode}.argb').read_bytes()
        if len(data) != 128*64*4:
            raise ValueError(f'case {mode}: incomplete readback ({len(data)} bytes)')
        errors = []
        for index, (actual,) in enumerate(struct.iter_unpack('>I', data)):
            x, y = index % 128, index // 128
            expected = (0xff00ff00 if mode == 2 else 0xff0000ff) if y < 48 else 0xffff0000
            if mode in (1, 3) and y == 49 and x in (118, 119):
                expected = 0xff00ff00
            if actual != expected:
                errors.append(dict(x=x, y=y, actual=f'{actual:08x}', expected=f'{expected:08x}'))
        results.append(dict(case=mode, mismatched_pixels=len(errors), first_mismatches=errors[:8]))
        (args.output_dir / f'case{mode}.png').write_bytes(png(data))
    report = dict(status='pass' if all(r['mismatched_pixels'] == 0 for r in results) else 'fail',
                  expectation='Ordered rendering/CPU/transfer writes; confirmed on PS3 with version-4 SELF',
                  cases=results)
    (args.output_dir / 'pixels.json').write_text(json.dumps(report, indent=2) + '\n')
    print(json.dumps(report))
    return report['status'] != 'pass'


if __name__ == '__main__':
    raise SystemExit(main())
