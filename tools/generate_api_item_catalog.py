#!/usr/bin/env python3
"""Join active PS3 item-kind table to D1 public manifest metadata.
Only small identity/eligibility fields are emitted; no package binaries/assets.
"""
import argparse, hashlib, json, sqlite3
from pathlib import Path
from item_kind_catalog import scan_kind_table_row
from json_artifact import write_json
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('--kind-table',type=Path,required=True)
p.add_argument('--manifest',type=Path,required=True)
p.add_argument('--output',type=Path,required=True)
a=p.parse_args()
d=sqlite3.connect(f'file:{a.manifest}?mode=ro',uri=True)
items={x['itemHash']:x for (r,) in d.execute('SELECT json FROM DestinyInventoryItemDefinition') for x in [json.loads(r)]}
fields=['itemHash','itemName','icon','itemTypeName','bucketTypeHash','classType','equippable','nonTransferrable','maxStackSize','tierType','itemType','itemSubType','talentGridHash','objectiveHashes','questlineItemHash']
out=[]
for hit in scan_kind_table_row(a.kind_table):
 if hit.public_hash not in items:continue
 row={k:items[hit.public_hash].get(k) for k in fields}
 block=items[hit.public_hash].get('equippingBlock')
 if block:
  row['visualDefinition']={k:block[k] for k in ['weaponSandboxPatternIndex','gearArtArrangementIndex','arrangements','defaultDyes','lockedDyes','customDyes'] if k in block}
 row['rawBAPKind']=hit.compact_kind
 out.append(row)
write_json(a.output,{'kindTableSHA256':hashlib.sha256(a.kind_table.read_bytes()).hexdigest(),'manifestSHA256':hashlib.sha256(a.manifest.read_bytes()).hexdigest(),'items':out},separators=(',',':'))
print(f'{len(out)} definitions, {a.output.stat().st_size} bytes')
