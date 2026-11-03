"""Join the three actual nonnull F3 definitions to placements and volume geometry."""
import hashlib
import json
from pathlib import Path
import struct
import subprocess
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / 'tools'))
from package_collectibles import component_root
from package_component_graph import layout
import package_sensor_catalog as package


def pin(path):
    raw = path.read_bytes()
    return dict(path=str(path.relative_to(REPO)),bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest())


def main():
    census = json.loads((HERE/'census260.json').read_text())
    candidates = [row for row in census['definitions'] if row['non_null_trigger_refs']]
    positive_tags = sorted({join['placement'] for row in candidates for join in row['joins']})
    argv = ['rg','--files','--hidden','.d1']
    for tag in positive_tags:
        argv += ['-g',tag+'_*']
    names = subprocess.run(argv,cwd=REPO,text=True,capture_output=True,check=True).stdout.splitlines()
    type_path = REPO/'.d1/static-encounter-semantics-20261008/native-types.json'
    types = json.loads(type_path.read_text())
    def ancestry(schema):
        result,seen=[],set()
        while schema != 'ffffffff':
            assert schema not in seen
            seen.add(schema)
            row=types[schema]
            result.append(dict(schema=schema,parent=f"{row['parent']:08x}",size=row['size']))
            schema=f"{row['parent']:08x}"
        return result
    rows=[]
    for candidate in candidates:
        config_path=REPO/candidate['path'];blob=config_path.read_bytes()
        cls,root=component_root(blob)
        assert cls==0x80800688
        graph_path=REPO/candidate['joins'][0]['graph']
        graph=json.loads(graph_path.read_text())
        controllers=[row for row in graph['controllers'] if row.get('config_tag')==candidate['config_tag'] and row.get('variant')==3]
        assert len(controllers)==1
        controller=controllers[0]
        expected=(controller['key'],3,controller['index'])
        descriptors=package.descriptors(blob,int(candidate['config_tag'],16),{expected})
        assert len(descriptors)==1
        descriptor=descriptors[0]
        assert descriptor['descriptor_offset']==root==controller['descriptor_offset']
        assert descriptor['auth_schema']=='808004fa' and descriptor['sense_schema']=='80800830'
        assert descriptor['component_class']=='80800560'
        placed=controller['placed_tag']
        copies=[REPO/name for name in names if Path(name).name[:8]==placed]
        assert copies
        indirect=[]
        for path in copies:
            raw=path.read_bytes()
            assert len(raw)==48 and package.word(raw,0)==48
            assert package.word(raw,12)==int(candidate['config_tag'],16)
            indirect.append(dict(**pin(path),raw_hex=raw.hex(),target_config=f'{package.word(raw,12):08x}'))
        volume_keys={f"{r['pair'][0]}:58:{int(r['pair'][1],16)&0xffffff}" for r in candidate['non_null_trigger_refs']}
        volumes=[]
        for tag,definition in graph['definitions'].items():
            for volume in definition.get('volumes',[]):
                if volume['key'] in volume_keys:
                    volumes.append(dict(config_tag=tag,raw_definition_sha256=definition['sha256'],component_class=definition['component_class'],volume=volume))
        assert {row['volume']['key'] for row in volumes}==volume_keys
        rows.append(dict(key=f"{controller['key']}:3:{controller['index']}",name=controller['name'],object=controller['object'],scopes=controller['scopes'],source=pin(config_path),layout=layout(blob),runtime_ancestry=ancestry('80800560'),definition_ancestry=ancestry('80800688'),descriptor=descriptor,descriptor_hex=blob[root:root+64].hex(),indirect_placement_copies=indirect,nonnull_trigger_refs=candidate['non_null_trigger_refs'],policy_rows=candidate['policy_rows'],volumes=volumes,graph=pin(graph_path)))
    result=dict(status='three_exact_static_nonnull_candidates_joined',census=pin(HERE/'census260.json'),native_type_export=pin(type_path),candidates=rows,limits=['Indirect placement target is verified directly, and each concrete config carries its own exact declared F3 registry/index/schemas. No unobserved inherited override is applied.','Selected definitions use direct80800688 and runtime80800560 views. The retained ancestry export is recorded explicitly; it is not a new runtime type lookup.','Volume geometry is authored source only. It is not a safe player landing or actual membership/latch observation.','Installed live resource/definition handles, scope, current map, subordinate state and mask remain prerequisites for a future trial. No runtime lease or field result.'])
    (HERE/'join261.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(candidates=len(rows),output_sha256=hashlib.sha256((HERE/'join261.json').read_bytes()).hexdigest())))

if __name__=='__main__':main()
