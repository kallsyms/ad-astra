#!/usr/bin/env python3
"""Append mapped native source and independently recheck the selected records."""
import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_selected_account_state_rows import load_elf_lookup, ElfLookup
from elf_ppc_refs import Section, SHF_ALLOC
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from resolve_bap7b_descriptors import ElfImageClient
from offline_schema_record import NativeSchemaReader

OWN = Path(__file__).resolve().parent
ELF = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
image = load_elf_lookup(ELF)
old = json.loads((OWN / 'native-source006.json').read_text())

# Exercise the existing mapper with a nonzero file offset and a different VA.
fixture = bytearray(0x100)
fixture[0x84:0x88] = bytes.fromhex('12345678')
control = ElfLookup(bytes(fixture), (Section('fixture', 0x80, 0x12000, 0x20, SHF_ALLOC),))
assert control.offset_for_va(0x12004) == 0x84
assert control.read_u32(0x12004) == 0x12345678

# Program headers independently confirm that the shared section mapper's
# output lies within the correct file-backed PT_LOAD, including its offset.
phoff = struct.unpack_from('>Q', image.data, 32)[0]
phsize, phcount = struct.unpack_from('>HH', image.data, 54)
loads = []
for index in range(phcount):
    kind, flags, offset, va, _, size, memory_size, _ = struct.unpack_from(
        '>IIQQQQQQ', image.data, phoff + index * phsize)
    if kind == 1 and size:
        loads.append(dict(offset=offset, virtual_address=va, file_size=size,
                          memory_size=memory_size, flags=flags))

spans = []
for span in old['spans']:
    va, stop = span['start'], span['stop']
    offset = image.offset_for_va(va)
    end = image.offset_for_va(stop - 1)
    assert offset is not None and end == offset + stop - va - 1
    load = next(row for row in loads if row['virtual_address'] <= va
                and stop <= row['virtual_address'] + row['file_size'])
    assert offset == load['offset'] + va - load['virtual_address']
    raw = image.data[offset:offset + stop - va]
    spans.append(dict(name=span['name'], start=va, stop=stop, file_offset=offset,
                      hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(),
                      pt_load=load, old_raw_slice_sha256=span['sha256']))

words = {va: image.read_u32(va) for va in [
    0x013c2ee0, 0x013e66a0, 0x0184ed28, 0x013e654c, 0x0184efb8]}
assert words == {0x013c2ee0: 0x00c5b6c8, 0x013e66a0: 0x0184ed28,
                 0x0184ed28: 0x001ccf84, 0x013e654c: 0x0184efb8,
                 0x0184efb8: 0x001d10f8}

runtime_manifest = REPO / 'progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json'
runtime_path = Path(json.loads(runtime_manifest.read_text())['output'])
runtime = load_elf_lookup(runtime_path)
assert hashlib.sha256(runtime.data).hexdigest() == \
    '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
runtime_spans = []
for span in spans:
    offset = runtime.offset_for_va(span['start'])
    stop_offset = runtime.offset_for_va(span['stop'] - 1)
    assert offset is not None and stop_offset == offset + span['stop'] - span['start'] - 1
    raw = runtime.data[offset:stop_offset + 1]
    assert raw.hex() == span['hex']
    runtime_spans.append(dict(name=span['name'], virtual_address=span['start'],
                              file_offset=offset, bytes=len(raw),
                              sha256=hashlib.sha256(raw).hexdigest(),
                              canonical_equal=True))


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


mapped = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
prior = NativeSchemaReader(ElfImageClient(ELF, 0))
records = json.loads((OWN / 'selected-native-records006.json').read_text())['records']
decoded = []
for record in records:
    if record['id'] != 123:
        continue
    for parent in parse_bap7b_payload(record, bytes.fromhex(record['payload_hex'])):
        for ordinal, child in enumerate(parent.children):
            handle = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
            if handle is None:
                handle = mapped.client.schema_handle_for_token(child.token)[0]
            before, after = Bits(child.payload), Bits(child.payload)
            a, b = prior.read(before, handle), mapped.read(after, handle)
            assert a == b and before.nbit == after.nbit
            padding = after.remaining()
            assert 0 <= padding < 8 and after.read_uint(padding) == 0
            decoded.append(dict(phase=record['phase'], frame=record['frame_order'],
                                ordinal=ordinal, schema=f'{handle:08x}',
                                key=f'{child.key:016x}', bytes=len(child.payload),
                                sha256=hashlib.sha256(child.payload).hexdigest(),
                                consumed_bits=before.nbit, padding_bits=padding,
                                all_decoded_fields_equal=True))
assert len(decoded) == 172

result = dict(
    status='append_only_corrected_VA_source_and_metadata_base',
    supersedes_only={
        'native-source006.json': 'All twelve VA-labelled raw spans used file slicing; replaced here. Asset file-offset slices were already correct.',
        'runtime-provenance006.json': 'The raw-slice span bridge is invalid as VA evidence; corrected runtime bridge follows separately. File hashes remain valid.',
        'result006.json': 'Use this mapped source for native_chain. Visual, wire, fixture and cleanup records are unchanged.',
    },
    mapper='tools/analyze_selected_account_state_rows.py ElfLookup.offset_for_va',
    mapper_sha256=hashlib.sha256((REPO / 'tools/analyze_selected_account_state_rows.py').read_bytes()).hexdigest(),
    mapping_control='VA12004 maps to file84, word12345678 in an existing shared-mapper fixture.',
    program_header_confirmation=loads,
    canonical_elf_sha256=hashlib.sha256(image.data).hexdigest(),
    spans=spans,
    corrected_chain_words={f'{va:08x}': f'{word:08x}' for va, word in words.items()},
    actual_runtime_bridge=dict(
        local_identical_copy=str(runtime_path),
        sha256=hashlib.sha256(runtime.data).hexdigest(),
        actual_host_file_hash_source='runtime-provenance006.json files.runtime_game: same full SHA',
        mapped_spans=runtime_spans),
    schema_decoder_correction='Re-decoded all172 actual resource bodies using address_delta10000. Prior delta0 found schemas in file-relative coordinates; all fields/bit counts are equal because descriptor discovery and field access were relative. No absolute VA claim is based on delta0.',
    complete_body_rechecks=decoded,
    conclusion='The corrected mapped code/table chain supports the same exact definition117/rank-source association. No visual rerun or new grade is inferred.',
)
destination = OWN / 'native-source-correction008.json'
destination.write_text(json.dumps(result, indent=2) + '\n')
print(destination, hashlib.sha256(destination.read_bytes()).hexdigest())
