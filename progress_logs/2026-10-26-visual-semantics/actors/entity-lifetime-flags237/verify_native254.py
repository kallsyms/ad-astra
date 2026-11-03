"""Verify the three exact source spans using executable ELF PT_LOAD mappings."""
import argparse
import hashlib
import json
from pathlib import Path
import struct

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('elf', type=Path)
args = parser.parse_args()
manifest = json.loads(Path(__file__).with_name('native240.json').read_text())
raw = args.elf.read_bytes()
assert hashlib.sha256(raw).hexdigest() == manifest['ELF_sha256']
assert raw[:6] == b'\x7fELF\x02\x02'
phoff = struct.unpack_from('>Q', raw, 32)[0]
entsize, count = struct.unpack_from('>HH', raw, 54)
headers = [struct.unpack_from('>IIQQQQQQ', raw, phoff + i * entsize) for i in range(count)]
for span in manifest['spans']:
    start, end = int(span['start'], 16), int(span['end'], 16)
    matches = [(i, h) for i, h in enumerate(headers)
               if h[0] == 1 and h[1] & 1 and h[3] <= start < end <= h[3] + h[5]]
    assert len(matches) == 1
    index, header = matches[0]
    offset = header[2] + start - header[3]
    assert [index, offset, header[2], header[3]] == [span[k] for k in ('PT_LOAD', 'file_offset', 'p_offset', 'p_vaddr')]
    actual = raw[offset:offset + end - start]
    assert actual.hex() == span['hex']
    assert hashlib.sha256(actual).hexdigest() == span['sha256']
print(json.dumps(dict(status='PASS', spans=len(manifest['spans']), ELF_sha256=manifest['ELF_sha256'])))
