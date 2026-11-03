#!/usr/bin/env python3
"""Derive only owned paths/identity scope from the retained P17 preflights."""

import hashlib
import json
from pathlib import Path


HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
ROOT = '/home/nickgregory/d1-visual-semantics-20261026/player-team-local-hud010'


def replace_once(text, before, after):
    assert text.count(before) == 1, before
    return text.replace(before, after, 1)


def main():
    changes = []
    source = BASE / 'presentation/P17-identity-preflight002.py'
    text = source.read_text()
    text = replace_once(text,
        "ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/entry-team001')",
        f"ROOT = Path('{ROOT}')")
    text = replace_once(text,
        "TRACE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001/attempt002/server/trace002')",
        "TRACE = ROOT / 'evidence/server/traces'")
    text = replace_once(text,
        "sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')",
        "sys.path.insert(0, str(ROOT / 'tools'))")
    before = """    account, address, parent_key, character_key = {
        'subject': ('pair-leader', '172.30.253.20', 0x400000001abad13f, 0x2000000021f35ec8),
        'observer': ('presentation-shared', '172.30.252.21', 0x4000000117bad13f, 0x200000011ef35ec8),
    }[role]"""
    text = replace_once(text, before,
        "    assert role == 'subject'\n"
        "    account, address, parent_key, character_key = ('pair-leader', '172.30.234.20', "
        "0x400000001abad13f, 0x2000000021f35ec8)")
    text = replace_once(text, "'client-root/client/rpcs3/rpcn.yml'", "'client/rpcs3/rpcn.yml'")
    text = replace_once(text, "'server/server-entry002.sqlite'", "'server/server.sqlite'")
    text = replace_once(text, "'172.30.253.10:10000'", "'172.30.234.10:10000'")
    text = replace_once(text, "choices=('subject', 'observer', 'both')", "choices=('subject',)")
    destination = HERE / 'identity_preflight010.py'
    destination.write_text(text)
    changes.append({'source': str(source.relative_to(BASE)), 'source_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
                    'destination': destination.name, 'sha256': hashlib.sha256(destination.read_bytes()).hexdigest()})

    source = BASE / 'presentation/P17-read-admission002.py'
    text = source.read_text()
    replacements = [
        ('sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")', f'sys.path.insert(0, "{ROOT}/tools")'),
        ('BASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001/attempt002")',
         f'BASE = Path("{ROOT}/evidence")'),
        ('SERVER = "d1-presentation-entry002-server"', 'SERVER = "d1-player-team010-server"'),
        ('ELF = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")',
         f'ELF = Path("{ROOT}/source/EBOOT.1.24.ca.elf")'),
        ('BASE / "probe/initial-context.json"', f'Path("{ROOT}/probe/initial-context010.json")'),
        ('BASE / "preflight/identity-own-pages002.json"', 'BASE / "preflight/identity-own-pages010.json"'),
        ('BASE / "server/trace002/decrypted_bap.jsonl"', 'BASE / "server/traces/decrypted_bap.jsonl"'),
        ('BASE / "server/admission-prefix001.jsonl"', 'BASE / "server/admission-prefix010.jsonl"'),
        ('BASE / "probe/admission001.json"', 'BASE / "probe/admission010.json"'),
        ('logs = subprocess.check_output(["docker", "logs", SERVER], stderr=subprocess.STDOUT, text=True)',
         'logs = (BASE / "server/stdout010.log").read_text()'),
    ]
    for before, after in replacements:
        text = replace_once(text, before, after)
    destination = HERE / 'read_admission010.py'
    destination.write_text(text)
    changes.append({'source': str(source.relative_to(BASE)), 'source_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
                    'destination': destination.name, 'sha256': hashlib.sha256(destination.read_bytes()).hexdigest()})
    receipt = {'id': 'player-team-helper-derivation010', 'changes': changes,
               'preserved': 'Original C17/S18/own pages, complete native C03/S01, qualified C15 Current tuple and F15 epoch; only owned paths/single subject scope changed. Server session lookup reads the exact recipe stdout010.log redirection. C15 allows an unparsed tail and is not a complete C15 decode.',
               'runtime_or_native_calls': 0}
    (HERE / 'helper-derivation010.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
