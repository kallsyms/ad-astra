"""Recheck raw object declarations rather than trusting an old companion JSON hash."""
from pathlib import Path
import collections,hashlib,importlib.util,json
repo=Path(__file__).resolve().parents[3]
report=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location('sensor_catalog',repo/'tools/package_sensor_catalog.py');mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
fixture=json.loads((repo/'v2/internal/bap/testdata/speaker-source-contract.json').read_text())
tags=repo/'.d1/story-quest-progression-base-20261014/speaker-tags'
fullpath=repo/'.d1/story-quest-progression-base-20261014/metadata/speaker-full-object-catalog.json'
full=json.loads(fullpath.read_text());expected={r['tag']:r for r in fixture['source_files']}
objects=[]
for row in full['objects']:
 p=tags/expected[row['tag']]['filename'];b=p.read_bytes()
 assert hashlib.sha256(b).hexdigest()==expected[row['tag']]['sha256']
 parsed=mod.parse_object(b);assert parsed['slots']==row['slots']
 objects.append(dict(tag=row['tag'],sha256=hashlib.sha256(b).hexdigest(),slots=parsed['slots']))
catpath=repo/'v2/internal/bap/content/speaker_sensor_catalog.json';cat=json.loads(catpath.read_text());assert hashlib.sha256(catpath.read_bytes()).hexdigest()==fixture['catalog_sha256']
scenes=[];keys=set()
for s in cat['scenario']['scenes']:
 sensors=s['sensors'];keys.update((r['key'],r['variant'],r['index']) for r in sensors)
 scenes.append(dict(index=s['map_bubble']*8+s['state_index'],map_bubble=s['map_bubble'],state_index=s['state_index'],state_hash=s['state_hash'],families=dict(collections.Counter(str(r['variant']) for r in sensors)),sensor_count=len(sensors),noncommon=[r for r in sensors if r['key']!='4786c0e0']))
assert sorted((s['index'],s['sensor_count']) for s in scenes)==sorted((s['index'],s['count']) for s in fixture['source_scene_requirements'])
x=dict(node=164,activity_hash='d8b2ad53',scenario='80c3e011',scenes=scenes,unique_families=dict(collections.Counter(str(k[1]) for k in keys)),raw_verified_objects=objects,reader=dict(path='tools/package_sensor_catalog.py',sha256=hashlib.sha256((repo/'tools/package_sensor_catalog.py').read_bytes()).hexdigest()),companion_metadata=dict(actual_sha256=hashlib.sha256(fullpath.read_bytes()).hexdigest(),historical_full_catalog_sha256=fixture['full_catalog_sha256'],hash_match=False,basis='Historical companion serialization hash does not match the retained local metadata; its slot rows were instead rederived with the current source parser from independently hash-verified original object bytes. No claim of matching that companion hash.'),classification=dict(film='796b3b8c:6:0',population='No F1 or F2 in the declared cinematic scenario',speech_music='No F5/F11/F40; film owns internal dialogue and score',common='4786c0e0 infrastructure; F17 presence does not establish a new timer policy',nested='F59 film and F60 phase declarations are not independently replicated extra AV commands'))
(report/'source-family-review.json').write_text(json.dumps(x,indent=2)+'\n')
print(json.dumps(dict(scenes=[(s['index'],s['sensor_count']) for s in scenes],verified_raw_object_tags=len(objects),families=x['unique_families'])))
