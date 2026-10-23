from pathlib import Path
import json,sys
ROOT=Path(__file__).resolve().parent
sys.path.insert(0,str(ROOT.parents[2]/'tools'))
import package_sensor_catalog as p
source=json.loads((ROOT/'squads.json').read_text())
names=['psion','psion1','psion2','leg1','leg2','legion','legion1','legion2','legionaire','legionnaire','centurion','phalanx','phalanx1','phalanx2','colossus','miniboss']
lookup={p.fnv1(n):n for n in names}
# The actor controllers in the native graph identify these exact member/template pairs.
template_labels={'80d130dc':{'label':'Psion','basis':'sq_wave_1_a__psion1/psion2 fixed actor names join member hashes 0a6f29f5/6 to this template'},'80d1389d':{'label':'leg (likely Legionary)','basis':'sq_wave_1_a__leg1/leg2 fixed actor names join member hashes 013eb5e8/b to this template'},'80d138f4':{'label':'centurion','basis':'authored member name hash matches FNV-1 centurion'},'80d0bf9b':{'label':'centurion variant','basis':'authored member name hash matches FNV-1 centurion'}}
rows=[]
for s in source['squads']:
 d=s['definition'];members=[]
 for m in d['members']:
  members.append(dict(name_hash=m['name_hash'],name_candidate=lookup.get(m['name_hash']),alternatives_by_tier=m['alternatives']))
 rows.append(dict(name=s['name'],controller=f"{s['key']}:1:{s['index']}",definition=d['tag'],definition_sha256=d['sha256'],members=members,points=d['placement_sources']['points'],regions=d['placement_sources']['regions']))
result=dict(scope='Authored placements and member alternatives. Neither member category count nor point count is a live desired population. These arrays do not contain mission activation logic.',template_labels=template_labels,squads=rows,source_notes=['Point records are 8080132b at squad+24, region records 80801465 at squad+2c. Region first fields have independent prior native-consumer evidence; point geometry is structurally decoded, remaining roles unknown.','Candidate member-local transforms are zero, separate from these world placement points/regions. Native external placement override may replace these candidates.','No registered player camera. Renders are proposals targeted toward these regions; do not treat them as solved positions.','No activation predicate, timer, clear threshold or group membership beyond these definitions has been supplied. Infer event hypotheses from video and say what would distinguish alternatives.','Other mission sources exist; do not force every observed actor into a provided squad.'])
(ROOT/'native-brief.json').write_text(json.dumps(result,indent=2)+'\n')
