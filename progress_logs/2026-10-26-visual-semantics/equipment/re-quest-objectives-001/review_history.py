#!/usr/bin/env python3
"""Re-read immutable historical objective publications without running the game."""

import hashlib
import json
import shlex
import subprocess
from pathlib import Path


ARCHIVE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/spinmetal-history-20260911-001"
ELF = "/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
TOOLS = "/home/nickgregory/d1-visual-semantics-20261026/shared/tools"


def remote_python(host, code, data=None):
    command = "python3 -c " + shlex.quote(code)
    result = subprocess.run(
        ["ssh", host, command], input=data, text=True, capture_output=True
    )
    if result.returncode:
        raise SystemExit(f"{host} read-only analysis failed:\n{result.stderr}")
    return result.stdout


def main():
    extract = r'''
import hashlib
import json
import pathlib
import struct

b = pathlib.Path(ARCHIVE)
p = b / 'traces/decrypted_bap.jsonl'
manifest = json.loads((b / 'archive-manifest.json').read_text())
expected = {row['path']: row for row in manifest['files']}
data = p.read_bytes()
assert hashlib.sha256(data).hexdigest() == expected['traces/decrypted_bap.jsonl']['sha256']
frames = []
selected = []
for line in data.splitlines():
    frame = json.loads(line)
    if frame.get('direction') != 'server_to_client' or frame.get('id') != 123:
        continue
    payload = bytes.fromhex(frame['payload_hex'])
    if bytes.fromhex('60000019d457b1a9') not in payload:
        continue
    position = 4
    for _ in range(struct.unpack_from('>I', payload)[0]):
        parent, key, sequence, flags, count = struct.unpack_from('>IQIBI', payload, position)
        position += 21
        for _ in range(count):
            token, child, length = struct.unpack_from('>IQI', payload, position)
            position += 16
            body = payload[position:position + length]
            position += length
            if token == 0xeb4b8439:
                selected.append(dict(frame_order=frame['frame_order'], child_key=f'{child:016x}', body_hex=body.hex(), body_sha256=hashlib.sha256(body).hexdigest()))
            if child == 0x60000019d457b1a9 and token == 0x0eb6ac38:
                frames.append(dict(
                    frame_order=frame['frame_order'], conn_index=frame['conn_index'],
                    frame_ts=frame['frame_ts'], context=frame['context'], parent=parent,
                    parent_key=f'{key:016x}', sequence=sequence, flags=flags,
                    token=f'{token:08x}', child_key=f'{child:016x}',
                    body_hex=body.hex(), body_sha256=hashlib.sha256(body).hexdigest()))
    assert position == len(payload)
assert [frame['sequence'] for frame in frames] == [372, 373, 374, 375, 377, 378, 379, 380]
print(json.dumps(dict(
    archive=ARCHIVE, trace=expected['traces/decrypted_bap.jsonl'], frames=frames, selected=selected,
    probe_sources=[expected[name] for name in ['probe-quest.py', 'probe-values.py', 'quest-probes.jsonl', 'serve.sh']],
    screenshots=[row for row in manifest['files'] if row['path'].startswith('essential-')],
    archive_manifest_sha256=hashlib.sha256((b / 'archive-manifest.json').read_bytes()).hexdigest())))
'''
    extracted = json.loads(remote_python("a3950x", "ARCHIVE=" + repr(ARCHIVE) + "\n" + extract))
    native = r'''
import hashlib
import json
import pathlib
import sys

sys.path.insert(0, TOOLS)
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

class Bits:
    def __init__(self, data):
        self.data = data
        self.bit = 0

    def u(self, width):
        if self.bit + width > len(self.data) * 8:
            raise ValueError('truncated original body')
        value = 0
        for _ in range(width):
            value = (value << 1) | ((self.data[self.bit // 8] >> (7 - self.bit % 8)) & 1)
            self.bit += 1
        return value

reader = NativeSchemaReader(ElfImageClient(pathlib.Path(ELF), 0x10000))
record = json.load(sys.stdin)
for frame in record['frames']:
    bits = Bits(bytes.fromhex(frame['body_hex']))
    fields = reader.read(bits, 0x80801732)
    frame['native_encoded_fields'] = fields
    frame['consumed_bits'] = bits.bit
    frame['remaining_padding_bits'] = len(bits.data) * 8 - bits.bit
    frame['root5_logical'] = None if not fields[5]['present'] else [row[0]['value'] - 0x8000 for row in fields[5]['value']]
    frame['root6_logical'] = None if not fields[6]['present'] else [row[0]['value'] - 0x80000000 for row in fields[6]['value']]
    if frame['remaining_padding_bits'] < 8:
        assert bits.u(frame['remaining_padding_bits']) == 0
    else:
        frame['reader_limit'] = 'Initial historical full body is not fully consumed by this native descriptor reader; retain original identity bytes and do not claim full baseline schema equality.'
for frame in record['selected']:
    bits = Bits(bytes.fromhex(frame['body_hex']))
    fields = reader.read(bits, 0x80801714)
    frame['consumed_bits'] = bits.bit
    frame['remaining_padding_bits'] = len(bits.data) * 8 - bits.bit
    reference_block = fields[3]['value']
    frame['native_reference_revision'] = reference_block[0]
    frame['native_nonempty_references'] = []
    for index, wrapped in enumerate(reference_block[1]['value']):
        reference = wrapped[0]['value']
        if any(field['present'] for field in reference):
            frame['native_nonempty_references'].append(dict(index=index, fields=reference))
    if frame['remaining_padding_bits'] < 8:
        assert bits.u(frame['remaining_padding_bits']) == 0
    else:
        frame['reader_limit'] = 'Historical selected body is not fully consumed; no complete selected-reference decode claim.'
record['native_reader'] = {
    'elf': ELF,
    'elf_sha256': hashlib.sha256(pathlib.Path(ELF).read_bytes()).hexdigest(),
    'schema': '80801732',
    'tools': {name: hashlib.sha256((pathlib.Path(TOOLS) / name).read_bytes()).hexdigest()
              for name in ['offline_schema_record.py', 'decode_bap_schema_bits.py', 'resolve_bap7b_descriptors.py']},
}
print(json.dumps(record, indent=2))
'''
    decoded = remote_python(
        "a7950x", "ELF=" + repr(ELF) + "\nTOOLS=" + repr(TOOLS) + "\n" + native,
        json.dumps(extracted),
    )
    destination = Path(__file__).with_name("historical-native-publications.json")
    destination.write_text(decoded)
    result = json.loads(decoded)
    print(json.dumps({"output": destination.name, "sha256": hashlib.sha256(decoded.encode()).hexdigest(),
                      "frames": [{k: f[k] for k in ("frame_order", "sequence", "root5_logical", "root6_logical", "consumed_bits")}
                                 for f in result["frames"]]}, indent=2))


if __name__ == "__main__":
    main()
