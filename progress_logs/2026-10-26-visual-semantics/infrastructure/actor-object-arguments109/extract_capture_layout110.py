#!/usr/bin/env python3
"""One registered UI package/class query for grounded Capture selector02b2.

Run only on a3950x with the already-qualified extractor/view. No game attach.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import struct
import subprocess

from inspect_cui_program import inspect_program
from verify_package_tag_blocks import verify


def main():
    root=Path('/dev/shm/d1-capture-layout110')
    view=Path('/tmp/d1-power-origin001/registered-view001')
    executable=Path('/home/nickgregory/d1-destination-core-20260926/tool/target/debug/examples/tag_meta')
    assert hashlib.sha256(executable.read_bytes()).hexdigest()=='7fc9d9a50d05b14e059c27b0416987647ceb8babd2ad8e740016134e0e52d6a5'
    candidates=[]
    for path in view.glob('*.pkg'):
        match=re.search(r'_0151(?:_[a-z]+)?_(\d+)\.pkg$',path.name)
        if match:candidates.append((int(match[1]),path))
    _,package=max(candidates)
    with package.open('rb') as stream:
        header=stream.read(0x100)
        count,offset=struct.unpack_from('>2I',header,0xb4)
        stream.seek(offset);table=stream.read(count*16)
    assert len(table)==count*16 and hashlib.sha1(table).digest()==header[0xbc:0xd0]
    entries=[]
    for index in range(count):
        reference,kind,bits=struct.unpack_from('>IIQ',table,index*16)
        if reference==0x80802dd5:
            entries.append(dict(tag=f'{0x80800000 | (0x151<<13) | index:08x}',bytes=(bits>>28)&0x3fffffff,entry_hex=table[index*16:(index+1)*16].hex()))
    assert 0<len(entries)<=384 and sum(row['bytes'] for row in entries)<=2*1024*1024
    root.mkdir(exist_ok=False)
    tags=[row['tag'] for row in entries]
    blocks=verify(view,tags)
    (root/'blocks110.json').write_text(json.dumps(blocks,indent=2)+'\n')
    assert not blocks['issues']
    os.nice(15)
    os.sched_setaffinity(0,{max(os.sched_getaffinity(0))})
    argv=[str(executable),str(view),*tags,'-v','d1_ttk','-p','ps3','--extract-dir',str(root/'raw')]
    env=dict(os.environ,LD_LIBRARY_PATH=str(executable.parents[3]))
    with (root/'extract110.log').open('x') as output:
        result=subprocess.run(argv,cwd=executable.parents[3],env=env,stdout=output,stderr=subprocess.STDOUT,timeout=40)
    assert result.returncode==0
    matches=[]
    parsed=[]
    for entry in entries:
        files=list((root/'raw').glob(entry['tag']+'_ref-80802dd5_*.bin'))
        assert len(files)==1
        blob=files[0].read_bytes();assert len(blob)==entry['bytes']
        value=inspect_program(blob)
        parsed.append(dict(tag=entry['tag'],bytes=len(blob),sha256=hashlib.sha256(blob).hexdigest()))
        for binding in value['bindings']:
            if any(pair['code']==0x2b2 for field in ('source_path','destination_path') for pair in binding[field]['pairs']):
                matches.append(dict(tag=entry['tag'],path=str(files[0]),sha256=hashlib.sha256(blob).hexdigest(),
                                    binding=binding,widgets=value['widgets'],children=value['children']))
    report=dict(status='bounded installed class query; binding interpretation remains separate',
        registered_view=str(view),package=str(package),entry_table_sha1=hashlib.sha1(table).hexdigest(),
        class_reference='80802dd5',tag_count=len(entries),bytes=sum(row['bytes'] for row in entries),
        blocks=blocks,extractor_sha256=hashlib.sha256(executable.read_bytes()).hexdigest(),argv=argv,
        entries=entries,parsed=parsed,matches=matches,inputs_sent=0,memory_writes=0)
    (root/'layouts110.json').write_text(json.dumps(report,indent=2)+'\n')
    print(json.dumps(dict(tags=len(entries),matches=len(matches),output=str(root/'layouts110.json'))))


if __name__=='__main__':main()
