"""Join full scenario groups, independently decoded geometry and capture demand."""
from collections import Counter, defaultdict
from pathlib import Path
import gzip
import hashlib
import json
import os
import subprocess
import sys

SOURCE = Path('/tmp/d1-story-av-20261022/dark-within/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/dark-within')
sys.path.insert(0, str(SOURCE / 'tools'))
import package_sensor_catalog as package
from package_placement import placements
from package_trigger_volumes import parse_volumes
from verify_package_tag_blocks import verify

catalog = json.loads((ROOT / 'source-catalog.json').read_text())
graph = json.loads((ROOT / 'encounter-graph.json').read_text())
closure = json.loads((ROOT / 'source-closure.json').read_text())
definitions = {row['tag']: row for row in closure['definitions']}
tags = {**package.load_tags(ROOT.parent / 'restoration/source-tags'), **package.load_tags(ROOT / 'source-tags')}
private = next(row for row in catalog['objects'] if row['key'] == '41d61614')
requested = {int(row['entity_placement_tag'],16) for row in private['placements'] if row['entity_placement_tag'] != 'ffffffff'}
missing = requested - tags.keys()
if missing:
    integrity = verify(Path('/home/nickgregory/d1-nexus-population-20261016/packages'), [f'{v:08x}' for v in sorted(missing)])
    assert not integrity['issues'], integrity['issues']
    extractor = ROOT / 'audio/extractor'
    with (ROOT / 'spatial-extract.log').open('w') as log:
        subprocess.run([str(extractor/'tag_meta'), '/home/nickgregory/d1-nexus-population-20261016/packages', '-v','d1_ttk','-p','ps3','--extract-dir',str(ROOT/'source-tags'),*[f'0x{v:08x}' for v in sorted(missing)]],cwd=extractor,env=dict(os.environ,LD_LIBRARY_PATH=str(extractor)),stdout=log,stderr=log,check=True)
    tags.update(package.load_tags(ROOT/'source-tags'))
    (ROOT/'spatial-integrity.json').write_text(json.dumps(integrity,indent=2)+'\n')
entities = []
for tag in sorted(requested):
    cls, blob, path = tags[tag]
    assert cls == 0x808009a2
    entities.append(dict(tag=f'{tag:08x}',sha256=hashlib.sha256(blob).hexdigest(),placements=placements(blob,4)))
volumes = []
for tag,(cls,blob,path) in sorted(tags.items()):
    if cls != 0x80800861 or len(blob) < 0x3c or package.word(blob,0x38) != 0x80800937:
        continue
    selected = [row for row in parse_volumes(blob) if row['key'].split(':')[0] in ['41d61614','ff4a0c1a','8bd80dbe']]
    if selected:
        volumes.append(dict(tag=f'{tag:08x}',sha256=hashlib.sha256(blob).hexdigest(),volumes=selected))
rows = defaultdict(list)
for row in graph['controllers']:
    if row['variant'] == 1:
        rows[f'{row["key"]}:1:{row["index"]}'].append(row)
used = {9:'Ghost enables scare02 actor, trigger47 retires it',11:'Ghost enables scare02 actor, trigger47 retires it',13:'Ghost enables scare02 actor, trigger47 retires it',15:'Ghost enables scare02 actor, trigger47 retires it',17:'Ghost enables fixed Thrall1–5/7; trigger48 enables sixth',25:'Ghost enables three fixed Acolytes; trigger48 routes,53 retires one',29:'Exact original46567 trigger50 yields desired[2]',32:'Exact original46886 trigger52 yields desired[1,1,1]',33:'Earned original46805 crossing14 yields desired[3]',34:'Earned original46805 crossing14 yields desired[4]',36:'Exact original47186 trigger54 yields desired[2,2]',38:'Exact original47449 trigger55 yields desired[2,2]',40:'Earned original46805 crossing14 yields desired[4]; completion retires',41:'Exact original47449 trigger55 yields desired[2]',43:'Earned original46805 crossing14 enables fixed Wizard;51219 terminal'}
classified = []
for key, bindings in sorted(rows.items()):
    primary = next((row for row in bindings if row.get('squad_definition')),bindings[0])
    definition = definitions.get(primary.get('squad_definition'))
    if primary['key'] == '41d61614':
        if primary['index'] in used:
            category,basis='used',used[primary['index']]
        elif primary['index'] in [30,31,35,37,39,42]:
            category,basis='variant-only','Explicit private t2 authored sibling; no positive ordinary hardware demand in reviewed interval. Name is corroborating, not standalone allocation evidence.'
        else:
            category,basis='unresolved','Scare01 fixed actor8 has source placement but no captured positive demand/enable or distinct reviewed visible admission. Do not conflate scare02 retirement trigger47 with an activation for this actor.'
    else:
        category,basis='unresolved','Shared Cosmodrome/public/event/off-route context. Ordinary story producer is not inferred from catalogue membership; world scheduling belongs to selected patrol_world auxiliary, not private Lunar script.'
    classified.append(dict(key=key,name=primary['name'],category=category,basis=basis,bindings=bindings,definition=definition))
report=dict(format_version=1,scenario='80cb804b',private_source_map_bubble=8,private_runtime_index=64,groups=classified,counts=dict(Counter(row['category'] for row in classified)),private_actor_entity_tables=entities,private_and_global_volumes=volumes,private_ai_controllers=[row for row in graph['controllers'] if row['variant']==3 and row['key']=='41d61614'],limits=['All scoped F1 groups have a category; unresolved shared contexts are not claimed reconstructed or unused.','Candidate alternatives/points/regions are not counts, active actors, kills or safe player floors.','Scare01 source presence without a positive enable does not establish a production omission.','Private placement transforms and hardware controller reports constrain visible basement/upper route; screenshots cannot identify every hidden member.'])
(ROOT/'squad-wave-inventory.json.gz').write_bytes(gzip.compress((json.dumps(report,indent=2)+'\n').encode(),mtime=0))
(ROOT/'private-spatial.json').write_text(json.dumps(dict(entities=entities,volumes=volumes,groups=[x for x in classified if x['key'].startswith('41d61614')]),indent=2)+'\n')
print(json.dumps(dict(groups=len(classified),counts=report['counts'],entities=sum(len(row['placements']) for row in entities),volumes=sum(len(row['volumes']) for row in volumes))))
