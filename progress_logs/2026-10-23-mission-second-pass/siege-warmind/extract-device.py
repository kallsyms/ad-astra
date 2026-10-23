import hashlib,json,os,subprocess,sys
from pathlib import Path
source=Path('/tmp/d1-mission-second-pass-20261023/siege-warmind/source');sys.path.insert(0,str(source/'tools'))
import package_sensor_catalog as catalog
from package_encounter_graph import inspect_tag
from package_component_graph import layout
from verify_package_tag_blocks import verify
root=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/siege-warmind');tags=root/'device-tags';tags.mkdir(exist_ok=True)
packages=Path('/home/nickgregory/d1-nexus-population-20261016/packages');extractor=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array/audio/extractor');words=['80cc0528','80bb61bc'];integrity=verify(packages,words);assert not integrity['issues'],integrity['issues']
cmd=[str(extractor/'tag_meta'),str(packages),'-v','d1_ttk','-p','ps3','--extract-dir',str(tags),*['0x'+w for w in words]]
with (root/'device-extract.log').open('w') as out:subprocess.run(cmd,cwd=extractor,env=dict(os.environ,LD_LIBRARY_PATH=str(extractor)),stdout=out,stderr=out,check=True)
loaded=catalog.load_tags(tags);rows=[]
for tag in [int(x,16) for x in words]:
 kind,blob,path=loaded[tag];value,edges=inspect_tag(tag,loaded[tag]);rows.append({'tag':f'{tag:08x}','class':f'{kind:08x}','bytes':len(blob),'sha256':hashlib.sha256(blob).hexdigest(),'inspection':value,'edges':[{'tag':f'{t:08x}','role':role,'offset':at} for t,role,at in edges]})
 if tag==0x80cc0528:print('entity_components',[(at,f'{catalog.word(blob,at):08x}') for at in catalog.array(blob,16,0x80800715,12)])
 if tag==0x80bb61bc:print('component_layout',layout(blob))
(root/'device-source-extraction.json').write_text(json.dumps({'words':words,'integrity':integrity,'rows':rows},indent=2)+'\n');print([(r['tag'],r['bytes'],r['class']) for r in rows])
