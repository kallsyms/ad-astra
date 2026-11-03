"""Narrow the existing offline expansion preparer to the observed223 gate."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-performance057')


def main():
    boot = json.loads((ROOT / 'evidence/setup057/bootstrap057.json').read_text())
    server = json.loads(subprocess.check_output(['docker', 'inspect', boot['server_id']], text=True))[0]
    assert not server['State']['Running'] and server['State']['Pid'] == 0
    source = ROOT / 'server/server057.sqlite'
    db = sqlite3.connect(source.resolve().as_uri() + '?mode=ro', uri=True)
    values = bytes.fromhex(db.execute('select state_hex from account_offers where account_id=?', ('pair-leader',)).fetchone()[0])
    assert len(values) == 256 and values[223] == 2
    assert db.execute('select runtime_key_hex from characters where account_id=?', ('pair-leader',)).fetchall() == [('2000000021f35ec8',)]
    db.close()
    helper = ROOT / 'tools/strike_trials/prepare_expansion_offers.py'
    spec = importlib.util.spec_from_file_location('expansion_fixture', helper)
    module = importlib.util.module_from_spec(spec); spec.loader.exec_module(module)
    assert module.EXPANSION_OFFERS == {222: 'The Dark Below', 223: 'House of Wolves', 248: 'The Taken King'}
    module.EXPANSION_OFFERS = {223: 'House of Wolves'}
    receipt = module.prepare(source, ROOT / 'server/server057-offer223.sqlite', 'pair-leader', False)
    assert receipt['changed_slots'] == [223] and receipt['other_accounts_unchanged']
    receipt['policy'] = 'synthetic215 eligibility; exact observed House of Wolves223 gate only; no earned claim'
    receipt['helper_sha256'] = hashlib.sha256(helper.read_bytes()).hexdigest()
    receipt['observed_card_original'] = 'client057/upper-node057.png'
    script = ROOT / 'start-server057.sh'
    text = script.read_text(); assert text.count('/run/server/server057.sqlite') == 1
    receipt['server_script_before_sha256'] = hashlib.sha256(script.read_bytes()).hexdigest()
    script.write_text(text.replace('/run/server/server057.sqlite', '/run/server/server057-offer223.sqlite'))
    receipt['server_script_after_sha256'] = hashlib.sha256(script.read_bytes()).hexdigest()
    (ROOT / 'evidence/setup057/offer223-fixture057.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
