"""Retain original changes around native overlap, without fitting a timer."""
from pathlib import Path
import gzip,hashlib,json,sys,struct
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
SOURCE=Path('/tmp/d1-story-av-20261022/warmind/source')
sys.path.insert(0,str(SOURCE/'tools'))
import package_sensor_catalog as package
rows=[json.loads(x) for x in (ROOT/'original-export.jsonl').read_text().splitlines() if x.startswith('{')]
text=''.join(x.get('Output','') for x in rows)
original=[json.loads(x.split('WARMIND_RETAIL_ROW ',1)[1]) for x in text.splitlines() if 'WARMIND_RETAIL_ROW ' in x]
latest={};changes=[]
for r in original:
 if r['direction']!='input' or not 59150<=r['frame']<=59710:continue
 for decoded in r.get('records',[]):
  record=decoded.get('record',{});key=record.get('sensor',{})
  if key.get('variant')!=1 or key.get('index') not in [30,31,32]:continue
  idx=key['index'];fields=record.get('native_fields',{});old=latest.get(idx,{})
  merged={**old,**fields};changed={k:v for k,v in merged.items() if k in ['0','3','4','7','10'] and old.get(k)!=v}
  if changed or record.get('native_arrays'):
   changes.append(dict(frame=r['frame'],index=idx,sequence=record['sequence'],fresh_changes=changed,fresh_schema_fields=record.get('schema_fields'),retained_scalars=merged,typed_fresh=decoded.get('squad_state'),payload_sha256=r['payload_sha256']))
  latest[idx]=merged
catalog=json.loads((ROOT/'encounter-graph.json').read_text())
closure=json.loads((ROOT/'source-closure.json').read_text())
definitions={x['tag']:x for x in closure['definitions']}
tags={**package.load_tags(ROOT.parent/'restoration/source-tags'),**package.load_tags(ROOT.parent/'dark-within/source-tags'),**package.load_tags(ROOT/'source-tags')}
tasks=[]
for c in catalog['controllers']:
 if c['key']!='85639451' or c['variant']!=36:continue
 tag=c['config_tag'];cls,blob,path=tags[int(tag,16)];definition=definitions.get(tag)
 tasks.append(dict(controller=c,definition=definition,raw_words=[dict(offset=i,word=f'{package.word(blob,i):08x}') for i in range(336,min(len(blob),500),4)],sha256=hashlib.sha256(blob).hexdigest(),size=len(blob)))
report=dict(format_version=1,capture_changes=changes,source_tasks=tasks,limits=['Raw alert/reference-match/consumed fields remain distinct; a matched-member count is not a kill counter.','F36 has authority80800681 and no sensed schema; named task/source presence does not recover server callback or deadline.','Two recording family progression constrains encounter order but hidden group identity is not automatically observable.'])
(ROOT/'wave-overlap-source.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps(dict(changes=[dict(frame=x['frame'],index=x['index'],changes=x['fresh_changes']) for x in changes],tasks=[dict(index=x['controller']['index'],config=x['controller']['config_tag'],bytes=x['size'],definition_fields=list((x['definition'] or {}).keys())) for x in tasks])))
