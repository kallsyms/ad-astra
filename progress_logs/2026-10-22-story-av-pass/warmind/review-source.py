"""Join full scenario groups, independently decoded geometry and capture demand."""
from collections import Counter, defaultdict
from pathlib import Path
import gzip
import hashlib
import json
import os
import subprocess
import sys

SOURCE = Path('/tmp/d1-story-av-20261022/warmind/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
sys.path.insert(0, str(SOURCE / 'tools'))
import package_sensor_catalog as package
from package_placement import placements
from package_trigger_volumes import parse_volumes
from verify_package_tag_blocks import verify

catalog = json.loads((ROOT / 'source-catalog.json').read_text())
graph = json.loads((ROOT / 'encounter-graph.json').read_text())
closure = json.loads((ROOT / 'source-closure.json').read_text())
definitions = {row['tag']: row for row in closure['definitions']}
tags = {**package.load_tags(ROOT.parent / 'restoration/source-tags'), **package.load_tags(ROOT.parent / 'dark-within/source-tags'), **package.load_tags(ROOT / 'source-tags')}
private = next(row for row in catalog['objects'] if row['key'] == '85639451')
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
    selected = [row for row in parse_volumes(blob) if row['key'].split(':')[0] in ['85639451','79d97fdd','82945a01']]
    if selected:
        volumes.append(dict(tag=f'{tag:08x}',sha256=hashlib.sha256(blob).hexdigest(),volumes=selected))
rows = defaultdict(list)
for row in graph['controllers']:
    if row['variant'] == 1:
        rows[f'{row["key"]}:1:{row["index"]}'].append(row)
used = {
 11:'Native58400 constructor desired[2]; retained first infiltration cohort',
 12:'Native58400 constructor desired[1]; retained first infiltration cohort',
 13:'Original monitor49 earns pipe second-room allocation; fresh active/clear guards',
 15:'Original monitor49 earns pipe second-room allocation; fresh active/clear guards',
 16:'Source monitor50 and completed second-room reports earn reinforcement',
 18:'Source monitor51 earns stairs ambush; name t2 alone does not exclude positive ordinary producer',
 20:'Original58880 source entrance volume134 earns guards01 demand',
 22:'Original58882 source room volume135 enables fixed Vandal23',
 24:'Original58882 source room volume135 enables fixed Vandal25',
 26:'Original58882 source room volume135 enables fixed Vandal27',
 28:'Original58882 source room volume135 enables fixed Vandal29',
 30:'Original paired terminal59162 starts defense wave1',31:'Original paired terminal59162 starts defense wave1',32:'Original paired terminal59162 starts defense wave1',
 33:'Conservative current policy after fresh clear of wave1; original overlaps at59594 before32 clear59661',
 35:'Conservative current wave2 allocation',37:'Conservative current wave2 allocation',38:'Conservative current wave2 allocation',39:'Conservative current wave2 allocation',
 40:'Conservative current wave3 allocation and fixed Servitor41',42:'Conservative current wave3 allocation and fixed Servitor43'
}
classified = []
for key, bindings in sorted(rows.items()):
    primary = next((row for row in bindings if row.get('squad_definition')),bindings[0])
    definition = definitions.get(primary.get('squad_definition'))
    if primary['key'] == '85639451':
        if primary['index'] in used:
            category,basis='used',used[primary['index']]
        elif primary['index'] in [14,17,21,34,36]:
            category,basis='variant-only','Explicit private t2 authored sibling; no positive ordinary hardware demand in reviewed interval. Name is corroborating, not standalone allocation evidence.'
        else:
            category,basis='unresolved','Wave03c/Servitor45 has a source placement/definition but no positive ordinary hardware demand/enable in reviewed full private bracket. Visible Servitor alone cannot distinguish42/44 or prove a missing producer.'
    else:
        category,basis='unresolved','Shared Cosmodrome/public/event/off-route context. Ordinary story producer is not inferred from catalogue membership; world scheduling belongs to selected patrol_world auxiliary, not private Terrestrial script.'
    classified.append(dict(key=key,name=primary['name'],category=category,basis=basis,bindings=bindings,definition=definition))
report=dict(format_version=1,scenario='80cb806a',private_source_map_bubble=9,private_runtime_index=72,groups=classified,counts=dict(Counter(row['category'] for row in classified)),private_actor_entity_tables=entities,private_and_global_volumes=volumes,private_ai_controllers=[row for row in graph['controllers'] if row['variant']==3 and row['key']=='85639451'],limits=['All scoped F1 groups have a category; unresolved shared contexts are not claimed reconstructed or unused.','Candidate alternatives/points/regions are not counts, active actors, kills or safe player floors.','Wave03c source presence without a positive enable does not establish a production omission. Native F36 task rows retain config refs but their scheduling predicates are not independently decoded.','Private placement transforms and hardware controller reports constrain pipe/upper arena route; screenshots cannot identify every hidden member. Existing all-clear waves retain a known bounded overlap gap.'])
(ROOT/'squad-wave-inventory.json.gz').write_bytes(gzip.compress((json.dumps(report,indent=2)+'\n').encode(),mtime=0))
(ROOT/'private-spatial.json').write_text(json.dumps(dict(entities=entities,volumes=volumes,groups=[x for x in classified if x['key'].startswith('85639451')]),indent=2)+'\n')
print(json.dumps(dict(groups=len(classified),counts=report['counts'],entities=sum(len(row['placements']) for row in entities),volumes=sum(len(row['volumes']) for row in volumes))))
