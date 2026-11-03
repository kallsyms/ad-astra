#!/usr/bin/env python3
"""Freeze exact Capture91/UI-registration edges without a runtime claim."""
import hashlib
import json
from pathlib import Path
import struct
import sys

HERE=Path(__file__).resolve().parent
sys.path.insert(0,str(HERE.parents[1]/'environment/lifetime-source106'))
from seal_source106 import image


def sha(data):return hashlib.sha256(data).hexdigest()


def main():
    canonical=Path('.d1/ps3-capture/EBOOT.1.24.ca.elf')
    read=image(canonical)
    assert sha(canonical.read_bytes())=='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    ranges=[(0x3931ec,0x3931fc,'actual snapshot global getter'),
            (0x394a80,0x394c9c,'complete mode selection and type/key checks'),
            (0x394c9c,0x394d60,'selector/key initializers with signed low halves'),
            (0x7822f8,0x782310,'three named root properties; capture is the third'),
            (0x782310,0x782364,'root metadata descriptor and native object constructor'),
            (0x7827a0,0x782860,'name lookup and output selector slots including18a5130'),
            (0x7852b4,0x7852cc,'actual snapshot into root+2c68 update'),
            (0x787eb8,0x787f40,'named capture property access delegates to child object'),
            (0x7847f8,0x7848b0,'row-list construction'),
            (0x784a30,0x784a80,'row allocation uses vtable013f1b30'),
            (0x788968,0x7889b0,'property and row/list class UID literals'),
            (0x7890b8,0x7890dc,'UID literal-table base materialization'),
            (0x789330,0x789378,'UID table base preserved into r18'),
            (0x789620,0x789768,'five row properties and row/list registration'),
            (0x78b390,0x78b3fc,'root property178 declaration and180-property registration'),
            (0x789078,0x789088,'root capture property-name literal'),
            (0xeecf80,0xeecf94,'root capture getter returns root+2c68'),
            (0xee60c4,0xee60d0,'row metadata getter returns01c60fd0'),
            (0xee62e0,0xee6320,'row property1 integer getter reads+8'),
            (0xee6528,0xee65d0,'row property1 integer setter and notifier'),
            (0x13f1b30,0x13f1b54,'row vtable OPDs'),
            (0x18676b8,0x18676f0,'row reflected-interface OPDs')]
    spans=[]
    for first,end,role in ranges:
        data,offset,flags=read(first,end)
        spans.append(dict(start=f'{first:08x}',end_exclusive=f'{end:08x}',role=role,
                          file_offset=offset,pt_load_flags=flags,sha256=sha(data),raw_hex=data.hex()))
    # Independent instruction decoding, including signed displacement. The old
    # prose's unsigned low-half addition is not an executable/native address.
    effective=[]
    for lis_address,access_address,want in [(0x3931ec,0x3931f0,0x1acbdf4),(0x394b64,0x394b6c,0x1acbe28)]:
        high=struct.unpack('>I',read(lis_address,lis_address+4)[0])[0]
        load=struct.unpack('>I',read(access_address,access_address+4)[0])[0]
        assert high>>26==15 and (high>>16)&31==0 and load>>26==32
        assert high>>21&31==load>>16&31
        displacement=struct.unpack('>h',struct.pack('>H',load&0xffff))[0]
        address=((high&0xffff)<<16)+displacement
        assert address==want
        effective.append(dict(lis=f'{lis_address:08x}',access=f'{access_address:08x}',
                              lis_word=f'{high:08x}',access_word=f'{load:08x}',signed_displacement=displacement,effective_address=f'{address:08x}'))
    payload=Path('.d1/static-encounter-semantics-20261008/lair-tags/80aa856a_ref-80800861_type-10_subtype-00.bin').read_bytes()
    assert len(payload)==1100 and sha(payload)=='77c5f657bfeaa72a928f6f98873d63519a1f0a36c859785ad886d9a265084b46'
    assert payload[0x320]==0 and struct.unpack_from('>I',payload,0x1fc)[0]==0x808028fb
    assert read(0x789078,0x789080)[0].hex()=='953a8c0385b18d0f'
    assert read(0x788990,0x788998)[0].hex()=='aaf4d73b56d3e2a6'
    value=dict(status='source-only exact consumer continuation; no field/visual/runtime grade',
        canonical_elf_sha256=sha(canonical.read_bytes()),patch_manifest='progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json',
        spans=spans,effective_address_controls=effective,
        installed=dict(tag='80aa856a',bytes=len(payload),sha256=sha(payload),definition_schema='808028fb',definition_offset='200',
                       conditional_byte_offset='120',absolute_payload_offset='320',value=0,
                       source_join='captures/ps3/analysis/20261015-guardians-linked/warsat-progress-source.json'),
        exact_edges=[
            'Mode1 compares the typed value of keyb3c1251b with initialized selectorbeae5e70 at actual01acbe28. This is not the unrelated01adbe28 initializer at600510.',
            'Snapshot root is *01acbdf4+4e68. Old057 raw code is unchanged; its unsigned-address prose was wrong by10000.',
            'UI root constructor782310 uses metadata01c61218; name953a8c0385b18d0f resolves to output slot18a5130 and the delegated child at root+2c68.',
            'Native registration78b394 loads that same name from788860+818 into root property row+2160. Stride30 means property178 of180.',
            'Mode1 list classUIDc9085a5647b9a298 contains row classUIDaaf4d73b56d3e2a6. Row property1 has nameUID8fc2abc8fecb9656 and getter/setteree6268/ee643c at row+8; updater057 notifies bit2 when it changes.'
        ],
        remaining='Actual acquired mode1 and authored compiled-layout binding from root property178 through this row property1 to a concrete widget/render consumer are not qualified. The49 retained-program UID/property check supplies no absence-of-usage inference; native data models need not appear as literal widget classes.',
        no_runtime=True,no_owner_or_master_changes=True)
    (HERE/'capture-consumer110.json').write_text(json.dumps(value,indent=2)+'\n')
    addendum=dict(date='2026-11-02',kind='source-coordinate correction and finite consumer continuation',
        supersedes_only='Unsigned absolute-global prose in capture-revision057/proposal001.json and source-proof001.json; preserve their raw spans and chronology.',
        corrected='Native3931ec/394b64 use signed lwz displacements: actual01acbdf4 and01acbe28. No old trial/grade changes.',
        followup='infrastructure/actor-object-arguments109/capture-consumer110.json',followup_sha256=sha((HERE/'capture-consumer110.json').read_bytes()))
    destination=HERE.parents[1]/'actors/capture-revision057/20261102-consumer-addendum110.json'
    with destination.open('x') as stream:json.dump(addendum,stream,indent=2);stream.write('\n')
    print(sha((HERE/'capture-consumer110.json').read_bytes()),sha(destination.read_bytes()))


if __name__=='__main__':main()
