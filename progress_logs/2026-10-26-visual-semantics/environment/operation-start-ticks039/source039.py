"""Read only known operation timestamp producers/consumers and schemas."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', required=True, type=Path)
    parser.add_argument('--elf', required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0,str(args.tools.resolve()))
    from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    client = ElfImageClient(args.elf,0x10000)
    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for start, stop, role in (
        (0x0012FC8C,0x0012FCAC,'sample wrapper calls002b9de8'),
        (0x002B9DE8,0x002B9DFC,'signed counter at(*01ab6710)+c'),
        (0x00391188,0x003911A0,'reset phase1 entry stores own sampled tick atlocal+4'),
        (0x0039137C,0x003913AC,'reset phase3 deadline addslocal+4 and compares same counter'),
        (0x003ADFE0,0x003AE010,'transition copies tuple and stores independently sampled tick atlocal+10'),
        (0x001DA274,0x001DA2C4,'active reset timeout subtracts reset clock origin')):
        raw = bytes(client.read('read8',address) for address in range(start,stop))
        instructions = [dict(address=f'{x.address:08x}',raw_hex=x.bytes.hex(),mnemonic=x.mnemonic,operands=x.op_str) for x in disassembler.disasm(raw,start)]
        assert len(instructions)*4 == len(raw)
        spans.append(dict(start=f'{start:08x}',stop=f'{stop:08x}',role=role,bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest(),raw_hex=raw.hex(),instructions=instructions))
    native = NativeSchemaReader(client)
    fields = {}
    for handle,offset in ((0x80800C21,4),(0x80800D9E,0x10)):
        layout,array = native.layout(handle)
        assert array is None
        field = next(f for f in layout if f.object_offset==offset)
        assert field.type_id==5 and field.bit_width==32 and not field.has_presence
        fields[f'{handle:08x}'] = dict(offset=f'{offset:x}',type=field.type_id,bits=field.bit_width,presence=field.has_presence)
    p=Path(__file__).with_name('native-source039.json')
    p.write_text(json.dumps(dict(status='pass',spans=spans,StartTick_fields=fields,limits=['Read-only known source ranges, no runtime/native call or new whole-ELF hash.','Counter origin and use only: no milliseconds, fixed frequency or S05 clock equality.']),indent=2)+'\n')
    print(json.dumps(dict(status='pass',bounded_native_spans=len(spans),native_signed32_fields=2)))


if __name__ == '__main__':
    main()
