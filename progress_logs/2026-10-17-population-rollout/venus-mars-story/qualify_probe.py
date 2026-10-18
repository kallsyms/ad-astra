"""Attach unique serving-catalog scene scope to this lane's direct builder rows.

This is a capability join, not a native observed scene or event reachability.
Repeated/missing sensor identities remain explicitly ambiguous.
"""
import argparse
import hashlib
import json
from pathlib import Path

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--input',type=Path,required=True)
parser.add_argument('--content',type=Path,required=True)
parser.add_argument('--output',type=Path,required=True)
args=parser.parse_args()
ordinary={'a-strangers-call':181,'ishtar-collective':184,'the-archive':186,'scourge-of-winter':188,'eye-of-a-gate-lord':190,'exclusion-zone':193,'buried-city':195,'gardens-spire':197,'rising-tide':199,'black-garden':201,'a-kell-rising':211,'the-silent-fang':217,'ruling-house':213,'wolves-gambit':220,'queens-ransom':215}
output=json.loads(args.input.read_text())
scopes={}
hashes={}
for catalog in ordinary:
    path=args.content/(catalog+'_sensor_catalog.json')
    blob=path.read_bytes()
    hashes[catalog]=hashlib.sha256(blob).hexdigest()
    for scene in json.loads(blob)['scenario']['scenes']:
        for row in scene['sensors']:
            if row['variant'] in (1,2):
                key=(catalog,row['key'],row['variant'],row['index'])
                scopes.setdefault(key,set()).add(scene['map_bubble']*8+scene['state_index'])
for row in output['positive_commands']:
    key=(row['catalog'],row['registry'],row['family'],row['index'])
    row['scene_indices']=sorted(scopes.get(key,()))
    row['scope_provenance']='unique_runtime_scene' if len(row['scene_indices'])==1 else 'ambiguous_runtime_scenes'
    row['node']=ordinary[row['catalog']]
output['catalog_sha256']=hashes
output['scope']='Direct ordinary production builder capability. Scene indices come from exact serving catalog sensor identity matches; only unique matches qualify a scope. No gameplay launch, effect reachability or native allocation inferred.'
output['node_scope']='Canonical ordinary definition whose finite builders were requested; aliases and difficulty behavior are not independently measured by this probe.'
args.output.write_text(json.dumps(output,indent=2)+'\n')
