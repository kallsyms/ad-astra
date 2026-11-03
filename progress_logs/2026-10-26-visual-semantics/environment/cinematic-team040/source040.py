"""Finite known HeroReturn Team start-gate and exact F12 child getter."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools',required=True,type=Path)
    parser.add_argument('--elf',required=True,type=Path)
    args=parser.parse_args()
    sys.path.insert(0,str(args.tools.resolve()))
    from capstone import CS_ARCH_PPC,CS_MODE_64,CS_MODE_BIG_ENDIAN,Cs
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    client=ElfImageClient(args.elf,0x10000)
    native=NativeSchemaReader(client)
    disassembler=Cs(CS_ARCH_PPC,CS_MODE_64|CS_MODE_BIG_ENDIAN)
    spans=[]
    for start,stop,role in (
        (0x00580A98,0x00580AE4,'phase change and paired local-flag gates before Team is read'),
        (0x00580AE4,0x00580C18,'Team signed load, null Source branch, -1 bypass and exact equality before movie start'),
        (0x00135088,0x001350C4,'received player-child+9 signed-byte getter, missing child returns-1'),
        (0x00158110,0x001581E0,'player row+50 F12 source, relative13c/140 typed child resolution'),
        (0x00136B68,0x00136BB0,'local player selector feeding cinematic gate'),
        (0x004244B0,0x004244EC,'initializer installs OPD01857b58 into predicate global01c17b28; destructor clears'),
        (0x00C28948,0x00C28984,'background film predicate dispatches that installed OPD'),
        (0x00425D24,0x00425E2C,'installed predicate resolves the same provider and delegates002920a8'),
        (0x00580EAC,0x00580FEC,'background local-inactive branches require active provider/transition before cleanup/event'),
        (0x0012E764,0x0012E79C,'local player interface slot98 delegation'),
        (0x002FBA10,0x002FBA4C,'registered local selector requires active local input and masks low16 index'),
        (0x00733618,0x0073367C,'select active input slot from manager01b294f0+cc'),
        (0x00733454,0x0073348C,'read selected input player datum'),
        (0x001094F8,0x00109548,'require the selected player ordinal active in typed registry bitmap'),
        (0x00136A3C,0x00136B1C,'validate player ordinal and construct current player handle')):
        raw=bytes(client.read('read8',a) for a in range(start,stop))
        instructions=[dict(address=f'{i.address:08x}',raw_hex=i.bytes.hex(),mnemonic=i.mnemonic,operands=i.op_str) for i in disassembler.disasm(raw,start)]
        assert len(instructions)*4==len(raw)
        spans.append(dict(start=f'{start:08x}',stop=f'{stop:08x}',role=role,sha256=hashlib.sha256(raw).hexdigest(),raw_hex=raw.hex(),instructions=instructions))
    layouts={}
    for handle,offset in ((0x8080254D,0x14),(0x80800646,9)):
        fields,array=native.layout(handle)
        assert array is None
        field=next(f for f in fields if f.object_offset==offset)
        assert field.type_id==3 and field.bit_width==6 and field.aux0==3
        layouts[f'{handle:08x}']=dict(offset=f'{offset:x}',type=3,bits=6,bias=3)
    output=dict(status='source qualified; runtime not run',spans=spans,Team_fields=layouts,
        exact_gate='After Phase differs and incoming true flag differs from local inactive flag, Team-1 bypasses. Otherwise incoming signed F6.Team must equal00135088 result. That result is received F12 CharacterKey/Team/token child+9, not generic actor or source-team namespace.',
        publication_coeffect='Normal cinematic publisher resamples activation on nonPlaying→Playing. Matched Phase2 eligibility comparison must disclose that activation sample and the intermediate Phase3 reset edge.',
        background_boundary='Method2 does not establish failure merely from local flag0. Its cleanup/event branches separately require the source-qualified film/provider predicate or transition. Inactive provider and no transition remain actual guards, never assumed from Team alone.',
        existing_binding_refs=['environment/cinematic-stopping-consumer-review-002.json','environment/cinematic203-reader013-review-addendum026.json','actors/player-tokens-provider-source-correction003.json','identity/remaining-oracle-source-followup-002.json','presentation/P15-anomaly-Team-config-source006.json'],
        limits=['No new visible verification or alias acceptance.','Do not call native functions; runtime reader follows only source-qualified owned F12/F6 handles and rechecks full identity.'])
    Path(__file__).with_name('native-source040.json').write_text(json.dumps(output,indent=2)+'\n')
    print(json.dumps(dict(status='source qualified',bounded_spans=len(spans),Team_descriptors=2)))


if __name__=='__main__':
    main()
