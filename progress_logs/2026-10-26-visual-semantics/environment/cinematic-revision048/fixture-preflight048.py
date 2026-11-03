"""Read-only normal name/level bootstrap prerequisite on the stopped clone."""
import json
from pathlib import Path
import sqlite3
import yaml

root = Path('/run')
name = yaml.safe_load((root / 'client/rpcs3/rpcn.yml').read_text())['NPID']
with sqlite3.connect('file:/run/server/revision048.sqlite?mode=ro', uri=True) as connection:
    assert connection.execute('pragma integrity_check').fetchone()[0] == 'ok'
    assert not connection.execute('pragma foreign_key_check').fetchall()
    account = connection.execute('select id,parent_key_hex,selected_character_id,display_name from accounts').fetchall()
    assert account == [('generated-destination', '400000000abad13f', 'generated-destination:titan-light8', name)]
    assert connection.execute('select runtime_key_hex,level,light from characters where id=?',
                              ('generated-destination:titan-light8',)).fetchone() == ('2000000011f35ec8', 40, 300)
assert json.loads((root / 'server/bindings048.json').read_text()) == {'172.30.234.20': 'generated-destination'}
result = dict(status='pass', own_name_exactly_matches=True, level40_light300=True,
              exact_account_character_binding=True, database_readonly=True, changed_cells=0)
(root / 'evidence/setup/fixture-preflight048.json').write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(result))
