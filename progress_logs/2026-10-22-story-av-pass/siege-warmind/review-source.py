"""Retain full source scopes, routing candidates, geometry and native demand."""
from pathlib import Path
from collections import Counter
import gzip
import hashlib
import json
import sys

SOURCE = Path('/tmp/d1-story-av-20261022/siege-warmind/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
sys.path.insert(0, str(SOURCE / 'tools'))
import package_sensor_catalog as package
from package_trigger_volumes import parse_volumes
from package_encounter_graph import inspect_tag

tags = {}
for kind in ['restoration', 'dark-within', 'warmind', 'last-array', 'siege-warmind']:
    tags.update(package.load_tags(ROOT.parent / kind / 'source-tags'))
catalog = json.loads((ROOT / 'source-catalog.json').read_text())
graph = json.loads((ROOT / 'encounter-graph.json').read_text())
selected = {'a303830e', 'bc9a36c7', '698062d6', '60aa1f18', 'ef78ad7a'}
controllers = [c for c in graph['controllers'] if c['key'] in selected]
volumes = []
for tag, (kind, blob, path) in sorted(tags.items()):
    if kind != 0x80800861 or len(blob) < 0x3c or package.word(blob, 0x38) != 0x80800937:
        continue
    rows = [row for row in parse_volumes(blob) if row['key'].split(':')[0] in selected]
    if rows:
        volumes.append(dict(tag=f'{tag:08x}', sha256=hashlib.sha256(blob).hexdigest(), volumes=rows))
configs = []
for c in controllers:
    if c['variant'] not in [4, 17, 28, 29, 36]:
        continue
    tag = int(c['config_tag'], 16)
    value, edges = inspect_tag(tag, tags[tag])
    configs.append(dict(controller=c, definition=value,
                        edges=[dict(target=f'{target:08x}', role=role, offset=offset) for target, role, offset in edges]))
report = dict(scenario='80cb8101', family_counts=catalog['summary']['families'],
              source_registry_slots=[o for o in catalog['objects'] if o['key'] in selected],
              controllers=controllers, volumes=volumes, configs=configs,
              limits=['Membership, placement and volumes do not independently prove activation/count/timing.',
                      'All full scenario groups will be classified separately; scoped source alternatives are retained.'])
(ROOT / 'mission-source-review.json').write_text(json.dumps(report, indent=2) + '\n')
print(json.dumps(dict(controllers=len(controllers), volumes=sum(len(x['volumes']) for x in volumes), configs=len(configs))))
