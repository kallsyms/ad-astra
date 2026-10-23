"""Bounded Guardian source closure using existing verified package decoders."""
import hashlib,json,os,subprocess,sys
from pathlib import Path
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/guardian-intro')
SOURCE=Path('/tmp/d1-story-av-20261022/guardian-intro/source')
sys.path.insert(0,str(SOURCE/'tools'))
import package_sensor_catalog as package
from package_encounter_graph import inspect_tag
from verify_package_tag_blocks import verify
old=json.loads((ROOT/'static/encounter-graph.json').read_text())
controllers=[x for x in old['controllers'] if x['variant'] in(1,2,3,29,40)]
requested=sorted({x['config_tag'] for x in controllers}|{x['squad_definition'] for x in controllers if x.get('squad_definition')})
packages=Path('/home/nickgregory/d1-nexus-population-20261016/packages')
manifest=Path('/home/nickgregory/d1-destination-core-20260926/manifest-package-report.json')
out=ROOT/'squads';out.mkdir(exist_ok=True);tags=out/'tags';tags.mkdir(exist_ok=True)
integrity=verify(packages,requested)
assert not integrity['issues'],integrity['issues']
integrity['manifest_report_sha256']=hashlib.sha256(manifest.read_bytes()).hexdigest()
(out/'integrity.json').write_text(json.dumps(integrity,indent=2)+'\n')
extractor=ROOT/'audio/extractor'
with (out/'extract.log').open('w') as log:
 subprocess.run([str(extractor/'tag_meta'),str(packages),'-v','d1_ttk','-p','ps3','--extract-dir',str(tags),*['0x'+x for x in requested]],cwd=extractor,env=dict(os.environ,LD_LIBRARY_PATH=str(extractor)),stdout=log,stderr=log,check=True)
loaded=package.load_tags(tags);assert all(int(x,16)in loaded for x in requested)
parsed=[]
for word,entry in sorted(loaded.items()):
 item,edges=inspect_tag(word,entry);item['decoded_edges']=[{'target':f'{tag:08x}','role':role,'source_offset':offset} for tag,role,offset in edges];parsed.append(item)
(out/'source-closure.json').write_text(json.dumps({'controllers':controllers,'definitions':parsed,'limits':['All scoped Guardian source candidates retained. Static membership/placements do not prove activation, allocation, visibility or kill clearance.','Original server callbacks and exact video camera registration remain separate.']},indent=2)+'\n')
print(json.dumps({'requested_tags':len(requested),'parsed_tags':len(parsed),'squad_definitions':sum(x['class_id']=='808012d9'for x in parsed),'integrity_issues':integrity['issues']}))
