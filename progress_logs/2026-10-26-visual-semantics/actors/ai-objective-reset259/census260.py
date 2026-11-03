"""Finite census of already-exported AI-objective placements and raw definitions."""
import hashlib
import json
from pathlib import Path
import struct
import subprocess
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / 'tools'))
import package_encounter_graph as encounter
import package_sensor_catalog as package
from package_collectibles import component_root
from package_component_graph import layout

GRAPHS = [
    '.d1/static-encounter-semantics-20261008/lair-semantic-graph.json',
    '.d1/static-encounter-semantics-20261008/crota-semantic-graph.json',
    '.d1/encounter-research-20261007/expanded-graph.json',
    '.d1/mars-exclusion193-20261012/mission-encounter-graph.json',
    '.d1/mars-exclusion193-20261012/encounter-graph.json',
    '.d1/mars-buried195-20261012/mission-encounter-graph.json',
    '.d1/mars-gardens-spire197-20261013/encounter-graph.json',
    '.d1/mars-gardens-spire197-20261013/encounter-graph-squads.json',
    '.d1/shrine-oryx-static-20261012-moon/encounter-graph.json',
    '.d1/sword-crota-static-20261011-moon/encounter-graph.json',
]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    definitions, placements, inputs = {}, {}, []
    for relative in GRAPHS:
        path = REPO / relative
        if not path.exists():
            continue
        graph = json.loads(path.read_text())
        inputs.append(dict(path=relative, bytes=path.stat().st_size, sha256=sha(path)))
        for controller in graph.get('controllers', []):
            if controller.get('variant') != 3 or not controller.get('config_tag'):
                continue
            config = controller['config_tag']
            key = (relative, controller.get('key'), controller.get('index'), controller.get('placed_tag'))
            placements[key] = dict(graph=relative, **controller)
            definitions.setdefault(config, []).append(dict(graph=relative, placement=controller.get('placed_tag'), descriptor_offset=controller.get('descriptor_offset')))
    paths = subprocess.run(['rg','--files','--hidden','.d1','-g','*_ref-80800861_*.bin'],cwd=REPO,text=True,capture_output=True,check=True).stdout.splitlines()
    by_tag = {}
    for name in paths:
        tag = Path(name).name[:8]
        if tag in definitions:
            by_tag.setdefault(tag, []).append(REPO / name)
    rows, missing, failures = [], [], []
    for tag, joins in sorted(definitions.items()):
        copies = by_tag.get(tag, [])
        if not copies:
            missing.append(dict(config_tag=tag, joins=joins))
            continue
        variants = {}
        for path in copies:
            variants.setdefault(sha(path), []).append(path)
        for digest, variants_paths in variants.items():
            path = variants_paths[0]
            blob = path.read_bytes()
            try:
                cls, root = component_root(blob)
                if cls != 0x80800688:
                    failures.append(dict(config_tag=tag, path=str(path.relative_to(REPO)), class_id=f'{cls:08x}', reason='F3 binding is not direct80800688; inheritance/materialization must be checked separately'))
                    continue
                policies = encounter.parse_ai_policies(blob, root)
                count = package.word(blob, root + 0x54)
                refs = []
                if count:
                    delta = struct.unpack_from('>i', blob, root + 0x58)[0]
                    header = root + 0x58 + delta
                    assert package.word(blob, header + 4) == 0x8080047C
                    for index, address in enumerate(package.array(blob, root + 0x54, 0x8080047C, 8)):
                        pair = [package.word(blob, address), package.word(blob, address + 4)]
                        refs.append(dict(index=index, offset=address, pair=[f'{v:08x}' for v in pair], canonical_null=pair == [0x811C9DC5,0xFF00FFFF]))
                rows.append(dict(config_tag=tag, path=str(path.relative_to(REPO)), copies=[str(v.relative_to(REPO)) for v in variants_paths],sha256=digest, bytes=len(blob), definition_offset=root, layout=layout(blob), policy_rows=policies['policies'], selectors=policies['selectors'],trigger_refs=refs,non_null_trigger_refs=[r for r in refs if not r['canonical_null']],joins=joins))
            except Exception as error:
                failures.append(dict(config_tag=tag,path=str(path.relative_to(REPO)),error=str(error)))
    result=dict(scope='Existing ten relationship exports only; raw copies selected by declared F3 config_tag. No new package extraction/build/runtime.',graphs=inputs,placement_count=len(placements),unique_declared_configs=len(definitions),parsed_definition_variants=len(rows),missing=missing,failures=failures,definitions=rows,nonnull_trigger_candidates=[r['config_tag'] for r in rows if r['non_null_trigger_refs']],limits=['Direct serialized definition refs are not automatically live materialized refs; placement/inheritance overrides remain separate.','Null entries do not establish universal runtime absence or an insensitive live mask.','Policy rows and firing-area refs establish authored choices, not a performed native reset or visual effect.'])
    (HERE/'census260.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:result[k] for k in ['placement_count','unique_declared_configs','parsed_definition_variants','nonnull_trigger_candidates']}))
    print(json.dumps(dict(missing=len(missing),failures=len(failures))))

if __name__ == '__main__':
    main()
