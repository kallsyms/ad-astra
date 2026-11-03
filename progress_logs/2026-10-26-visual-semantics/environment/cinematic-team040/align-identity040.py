"""Stopped disposable DB name equality only; never print credentials/names."""
import hashlib
import json
from pathlib import Path
import sqlite3
import yaml
root=Path('/run')
master=root/'server/source-master023.sqlite'
assert hashlib.sha256(master.read_bytes()).hexdigest()=='29d61aaef835971bb0a0824c8574ac90a7ee420fcceaf47306efa860cc178cad'
name=yaml.safe_load((root/'client/rpcs3/rpcn.yml').read_text())['NPID']
assert isinstance(name,str) and 3<=len(name)<=16
path=root/'server/team040.sqlite'
with sqlite3.connect(path) as connection:
    assert connection.execute('pragma integrity_check').fetchone()[0]=='ok'
    assert not connection.execute('pragma foreign_key_check').fetchall()
    assert connection.execute('select id,parent_key_hex,selected_character_id from accounts').fetchall()==[('generated-destination','400000000abad13f','generated-destination:titan-light8')]
    assert connection.execute('select runtime_key_hex,level,light from characters where id=?',('generated-destination:titan-light8',)).fetchone()==('2000000011f35ec8',40,300)
    triggers=dict(connection.execute("select name,sql from sqlite_master where type='trigger' and tbl_name='accounts'").fetchall())
    assert set(triggers)=={'accounts_parent_required_insert','accounts_parent_required_update'}
    assert 'BEFORE INSERT ON accounts' in triggers['accounts_parent_required_insert']
    assert 'BEFORE UPDATE OF parent_key_hex ON accounts' in triggers['accounts_parent_required_update']
    assert all("BEGIN SELECT RAISE(ABORT, 'account parent key required'); END" in value for value in triggers.values())
    character_before=connection.execute('select runtime_key_hex,level,light,progression_json from characters where id=?',('generated-destination:titan-light8',)).fetchone()
    before=connection.execute('select * from accounts').fetchall()
    columns=[r[1] for r in connection.execute('pragma table_info(accounts)')]
    index=columns.index('display_name')
    changed=before[0][index]!=name
    if changed:
        connection.execute('update accounts set display_name=? where id=?',(name,'generated-destination'))
        assert connection.execute('select changes()').fetchone()[0]==1
    after=connection.execute('select * from accounts').fetchall()
    assert after[0][index]==name
    assert [v for n,v in enumerate(before[0]) if n!=index]==[v for n,v in enumerate(after[0]) if n!=index]
    assert connection.execute('select runtime_key_hex,level,light,progression_json from characters where id=?',('generated-destination:titan-light8',)).fetchone()==character_before
    assert not connection.execute('pragma foreign_key_check').fetchall()
assert hashlib.sha256(master.read_bytes()).hexdigest()=='29d61aaef835971bb0a0824c8574ac90a7ee420fcceaf47306efa860cc178cad'
result=dict(status='pass',own_rpcn_name_exactly_matches_account_display_name=True,changed_cells=int(changed),other_account_cells_held=True,source_master_held=True,level_light_and_progression_unchanged=True,no_native_server_started=True)
(root/'setup/identity-preflight040.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result))
