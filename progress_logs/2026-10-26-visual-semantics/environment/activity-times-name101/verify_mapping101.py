"""Check neutral wire offsets against pristine schemas and current producer code."""
import argparse
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / 'tools'))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    fields, _ = native.layout(0x80801714)
    parent, = [field for field in fields if field.object_offset == 0x3B98]
    assert parent.nested_handle == 0x80801755
    fields, _ = native.layout(parent.nested_handle)
    records = []
    for offset, name, legacy, bits, bias in [
        (8, 'Unknown08', 'GlobalTicks', 32, 0x80000000),
        (12, 'Unknown0C', 'SelectedTicks', 32, 0x80000000),
        (16, 'Unknown10', 'UnixTime', 64, 0),
    ]:
        field, = [field for field in fields if field.object_offset == offset]
        assert field.has_presence and field.bit_width == bits and field.aux0 == bias
        records.append(dict(current_field=name, legacy_JSON=legacy, native_field=asdict(field)))
    wire = (REPO / 'internal/bapwire/resource_lifecycle.go').read_text()
    producer = (REPO / 'v2/internal/bap/activity_resource_state.go').read_text()
    for row in records:
        assert row['current_field'] in wire and f'json:"{row["legacy_JSON"]}"' in wire
    assert 'Unknown08: resourcePointer(int32(ticks.GlobalTicks))' in producer
    assert 'Unknown0C: resourcePointer(int32(ticks.SelectedTicks))' in producer
    assert 'Unknown10: resourcePointer(uint64(ticks.Unix))' in producer
    server = (REPO / 'v2/internal/bap/server.go').read_text()
    assert 'uint32(at.Sub(startedAt) / (time.Second / 8))' in server
    assert 'uint32(at.Sub(selectedAt) / (time.Second / 4))' in server
    assert 'Unix: uint32(at.Unix())' in server
    result = dict(status='Neutral native-offset names; known server producer policy preserved',
        parent_schema='80801714', nested_schema='80801755', parent_field=asdict(parent),
        fields=records,
        producer_policy=['Unknown08: server elapsed at8Hz',
                         'Unknown0C: character-selection elapsed at4Hz',
                         'Unknown10: uint32 Unix seconds widened to uint64'],
        limits=['These are producer choices, not recovered native clock units or a renderer/UI contract.',
                'No live model registration/schemaWord/recipient join, native grade or no-effect claim follows from the rename.'])
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest())))


if __name__ == '__main__':
    main()
