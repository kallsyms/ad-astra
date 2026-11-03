"""Clone the earned Cayde snapshot and align only this trial's RPCN binding.

Identity strings remain inside the private runtime. No gameplay, history,
equipment, checkpoint, reward or mission-state row is changed here.
"""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/f4-immediate001')
SOURCE = ROOT / 'server/earned-source.sqlite'
DONOR = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/marker255-caption742/server/server.sqlite')
OUTPUT = ROOT / 'server/prepared004.sqlite'
SOURCE_ACCOUNT = 'generated-destination'
DONOR_ACCOUNT = 'pair-leader'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    expected = 'efd9969eedafbbb9728697accb38a6f496ab1a8aa0a9ef91b6e4859da332cdf9'
    if sha(SOURCE) != expected or OUTPUT.exists():
        raise RuntimeError('new output and exact closed earned snapshot required')
    source = sqlite3.connect(f'file:{SOURCE}?mode=ro', uri=True)
    donor = sqlite3.connect(f'file:{DONOR}?mode=ro', uri=True)
    source.execute('pragma query_only=on')
    donor.execute('pragma query_only=on')
    if source.execute('pragma quick_check').fetchone() != ('ok',):
        raise RuntimeError('earned source integrity refused')
    display = donor.execute('select display_name from accounts where id=?', (DONOR_ACCOUNT,)).fetchone()
    if display is None or source.execute('select count(*) from accounts where id=?', (SOURCE_ACCOUNT,)).fetchone() != (1,):
        raise RuntimeError('exact source/donor account binding absent')
    columns = [row[1] for row in source.execute('pragma table_info(rpcn_identities)')]
    if columns != [row[1] for row in donor.execute('pragma table_info(rpcn_identities)')]:
        raise RuntimeError('RPCN binding schema differs')
    account_column = columns.index('account_id')
    donor_rows = donor.execute('select * from rpcn_identities where account_id=?', (DONOR_ACCOUNT,)).fetchall()
    # This donor uses the explicit local IP/account binding. Its normal
    # rpcn_identities table may be empty; do not invent an identity row.
    if len(donor_rows) > 1:
        raise RuntimeError('ambiguous donor RPCN binding')
    bindings = [list(row) for row in donor_rows]
    for binding in bindings:
        binding[account_column] = SOURCE_ACCOUNT
    shutil.copy2(SOURCE, OUTPUT)
    target = sqlite3.connect(OUTPUT)
    target.execute('update accounts set display_name=? where id=?', (display[0], SOURCE_ACCOUNT))
    target.execute('delete from rpcn_identities')
    placeholders = ','.join('?' for _ in columns)
    target.executemany('insert into rpcn_identities (' + ','.join(columns) + ') values (' + placeholders + ')', bindings)
    target.commit()
    tables = [row[0] for row in source.execute("select name from sqlite_master where type='table' order by name")]
    held = []
    for table in tables:
        if table in ('accounts', 'rpcn_identities'):
            continue
        quoted = '"' + table.replace('"', '""') + '"'
        before = source.execute('select * from ' + quoted).fetchall()
        after = target.execute('select * from ' + quoted).fetchall()
        if before != after:
            raise RuntimeError('unrelated table changed: ' + table)
        held.append(dict(table=table, rows=len(before), sha256=hashlib.sha256(repr(before).encode()).hexdigest()))
    if target.execute('pragma quick_check').fetchone() != ('ok',):
        raise RuntimeError('prepared fixture integrity refused')
    source.close()
    donor.close()
    target.close()
    if sha(SOURCE) != expected:
        raise RuntimeError('earned original changed')
    receipt = dict(source_sha256=expected, prepared_sha256=sha(OUTPUT), source_account=SOURCE_ACCOUNT,
                   auth_only_tables=['accounts.display_name', 'rpcn_identities'],
                   copied_rpcn_identity_rows=len(bindings),
                   authority='Explicit private server local IP/account binding; fresh native C17/own pages remain required.',
                   all_other_tables_deep_equal=held, identities_or_credentials_exported=False,
                   original_untouched=True, output=str(OUTPUT))
    path = ROOT / 'evidence/setup/prepared-db004.json'
    with path.open('x') as output:
        json.dump(receipt, output, indent=2)
        output.write('\n')
    print(json.dumps(dict(receipt=str(path), prepared_sha256=receipt['prepared_sha256'],
                          non_auth_tables_held=len(held), identities_or_credentials_exported=False)))


if __name__ == '__main__':
    main()
