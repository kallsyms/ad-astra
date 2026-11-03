#!/usr/bin/env python3
"""Read a consistent owned subclass fixture snapshot without account secrets."""
import argparse
import json
from pathlib import Path
import sqlite3
import time

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('stage', choices=('A', 'B', 'A2'))
args = parser.parse_args()
root = Path('/home/nickgregory/d1-visual-semantics-20261026/identity')
out = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/identity/trial-001/subclass-slot001') / (args.stage + '-database.json')
assert not out.exists()
db = sqlite3.connect((root / 'server/subclass-slot001/server.sqlite').as_uri() + '?mode=ro', uri=True)
db.row_factory = sqlite3.Row
db.execute('begin')
queries = {
    'characters': 'select * from characters',
    'items': 'select * from items order by id',
    'equipment': 'select * from character_equipment order by bucket',
    'talents': 'select * from item_talent_state order by item_id',
    'references': 'select * from selected_item_references order by runtime_key_hex',
    'reward_progressions': 'select * from reward_progressions order by character_id,progression_hash',
}
state = {}
for name, query in queries.items():
    if name == 'reward_progressions':
        # Legacy column layouts differ; their ordered encoded rows remain exact.
        query = 'select * from reward_progressions'
    state[name] = [dict(row) for row in db.execute(query)]
db.rollback(); db.close()
with out.open('x') as stream:
    json.dump(dict(time=time.time(), stage=args.stage, state=state), stream, indent=2)
    stream.write('\n')
print(str(out))
