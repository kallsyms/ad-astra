"""Classify exact matching public templates against existing server policy."""
from pathlib import Path
import gzip,hashlib,json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/dark-within')
SOURCE=Path('/tmp/d1-story-av-20261022/dark-within/source')
path=ROOT/'squad-wave-inventory.json.gz'
report=json.loads(gzip.decompress(path.read_bytes()))
worldpath=SOURCE/'v2/internal/bap/content/patrol_world_encounters.json'
world=json.loads(worldpath.read_text())
count=0
for row in report['groups']:
 if row['key'].startswith('41d61614:'):continue
 definition=row['definition']
 if not definition:continue
 registry,_,index=row['key'].split(':')
 scopes={x['state_hash'] for b in row['bindings'] for x in b['scopes']}
 matches=[]
 for scene in world['scenes']:
  if scene['state_hash'] not in scopes:continue
  for squad in scene['squads']:
   if squad['key']==registry and squad['index']==int(index) and squad['name']==row['name'] and squad['definition_tag']==definition['tag'] and squad['definition_sha256']==definition['sha256']:
    matches.append(dict(map_bubble=scene['map_bubble'],state_index=scene['state_index'],state_hash=scene['state_hash']))
 name=row['name']
 eligible=name.endswith('._squad[0]') and any(name.startswith(prefix) for prefix in ['amb_smpl_','amb_ptrl_smpl_','amb_dropship_','simple_','dropship_','vex_dropship_']) and '_m2_' not in name
 if matches:
  row['shared_public_source_join']=dict(catalog='patrol_world',encounter_catalog_sha256=hashlib.sha256(worldpath.read_bytes()).hexdigest(),scenes=matches,matching_fields=['key','index','name','definition_tag','definition_sha256','state_hash'])
  if eligible:
   row['category']='ambient';row['basis']='Exact source-qualified public-world template join; existing ambientSquadName fallback is a bounded server scheduling policy. This is separate from the reviewed allowlist (Earth has no reviewed-allowlist row), and does not prove retail census/respawn timing.';count+=1
  else:
   row['basis']='Exact public-world source join, outside existing ordinary ambient-name fallback. Shared event/mission/ambush/transport activation requires its own qualified owner; no arbitrary attachment to Dark Within Ghost or Lunar crossing.'
from collections import Counter
report['counts']=dict(Counter(row['category'] for row in report['groups']))
report['public_policy_limits']=['Categorization identifies existing local server ownership only; no matching name alone establishes retail activation.','Public auxiliary source identities differ from private mission scene64 and remain separate. Existing accepted Steppes monitor-ambush follow-up is reported independently, not reimplemented in this private mission.']
path.write_bytes(gzip.compress((json.dumps(report,indent=2)+'\n').encode(),mtime=0))
print(json.dumps(dict(counts=report['counts'],ambient_exact_joins=count)))
