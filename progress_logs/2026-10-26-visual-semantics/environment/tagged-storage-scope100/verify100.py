"""Verify generic tagged-payload representation independently of key semantics."""
import argparse
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
sys.path.insert(0, str(REPO / 'tools'))
from elf_ppc_refs import parse_sections
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    data = elf.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    assert digest == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    sections = parse_sections(data)
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    schemas = []
    for handle in (0x80800D17, 0x80800007, 0x8080443F, 0x80804616, 0x80804376, 0x808040FF):
        layout, root = native.client.schema_root_for_handle(handle)
        section = next(section for section in sections if section.addr <= root < section.addr + section.size)
        offset = section.offset + root - section.addr
        assert int.from_bytes(data[offset:offset + 4], 'big') == handle
        fields, array = native.layout(handle)
        schemas.append(dict(handle=f'{handle:08x}', root_VA=f'{root:08x}',
            root_file_offset=f'{offset:08x}', layout=layout,
            array_capacity=array.capacity if array else None,
            fields=[asdict(field) for field in fields]))
    by_handle = {int(schema['handle'], 16): schema for schema in schemas}
    integer, = by_handle[0x80800007]['fields']
    assert integer['type_id'] == 5 and integer['bit_width'] == 32 and integer['aux0'] == 0x80000000
    for handle in (0x8080443F, 0x80804616):
        value, = by_handle[handle]['fields']
        assert value['type_id'] == 3 and value['bit_width'] == 2 and value['aux0'] == 1
    vector, = by_handle[0x80804376]['fields']
    assert vector['nested_handle'] == 0x808040FF
    assert by_handle[0x808040FF]['array_capacity'] == 16
    element, = by_handle[0x808040FF]['fields']
    assert element['type_id'] == 3 and element['bit_width'] == 8 and element['aux0'] == 128
    value_field, = [field for field in by_handle[0x80800D17]['fields'] if field['object_offset'] == 4]
    assert value_field['type_id'] == 41
    source = (REPO / 'v2/internal/bap/global_activity_state.go').read_text()
    for literal in ('Integer int32', 'Enum    int8', 'Bytes   [16]int8',
                    'case activityVariableInteger:',
                    'uint64(uint32(v.Integer)^0x80000000)',
                    'case activityVariableTier, activityVariableAIAggression:',
                    'v.Enum < -1 || v.Enum > 2',
                    'case activityVariableBytes16:', 'for _, b := range v.Bytes',
                    'v.Integer = int32(uint32(r.u(32)) ^ 0x80000000)',
                    'v.Enum = int8(r.u(2)) - 1',
                    'v.Bytes[i] = int8(uint8(r.u(8)) ^ 0x80)'):
        assert literal in source
    actors = json.loads((BASE / 'actors/inventory.json').read_text())
    enum_context = []
    for row in actors['enums']:
        if row['id'] not in ('enum.ActivityTier', 'enum.AIAggression'):
            continue
        assert row['representation_owner_id'] == 'ENV.FIELD.ActivityVariableValue.Enum'
        assert all(value['claimed_meaning'] is None and value['result'] == 'unverified' for value in row['values'])
        enum_context.append({key: row[key] for key in ('id', 'schema', 'representation_owner_id',
            'native_visible_consumer_status', 'per_value_visual_requirement')})
    assert len(enum_context) == 2
    result = dict(status='Source-qualified generic storage representation only; all native N statuses held',
        ELF_sha256=digest, schemas=schemas,
        exact_Go_field_roles={'Integer': 'Schema80800007 selects one signed32 payload. The field does not identify its content key or recipient.',
            'Enum': 'Schemas8080443f/80804616 select one signed-byte code encoded2bits with bias1; range-1..2. Per-key/per-type meanings remain separate.',
            'Bytes': 'Schema80804376 selects a fixed16 signed-byte vector, not16 independently named controls. No objective-slot meaning follows from the member name.'},
        actor_type_consumer_obligations_unchanged=enum_context,
        provenance='Root native VAs and ELF file offsets are recorded separately;006 historical coordinate correction is not rewritten.',
        limits=['No S01 native sample, UI/scalar decision or byte/enum/integer value grade is produced by this verification.',
                'Keyed effects can be meaningful and remain unresolved: source052/099 Integer keys; Tier/AIAggression type consumers; the two Bytes objective-key/slot consumers.',
                'The generic field names describe storage. This is not a claim that their values are unused, server-only, harmless or unable to affect gameplay.'])
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), schemas=len(schemas))))


if __name__ == '__main__':
    main()
