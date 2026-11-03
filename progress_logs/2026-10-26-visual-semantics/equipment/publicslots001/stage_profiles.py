#!/usr/bin/env python3
"""Stage only the two owned PublicSlots profiles; never start a container."""

import hashlib
import json
import os
from pathlib import Path
import re
import shutil

import yaml


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
ROW1 = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/rahool-context002/client/rpcs3')
ROW5 = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/client/rpcs3')
SKIP_DIRS = {'cache', 'dev_hdd0', 'dev_hdd1', 'dev_flash'}


def thin_files(profile):
    result = []
    for root, directories, files in os.walk(profile):
        directories[:] = [name for name in directories if name not in SKIP_DIRS
                          and not Path(root, name).is_symlink()]
        for name in files:
            path = Path(root, name)
            if path.is_symlink() or not path.is_file() or any(s in name for s in ('.log', '.buf', 'TTY')):
                continue
            if path.stat().st_size > 16 * 1024 * 1024:
                raise ValueError('unexpected large profile file')
            result.append(path)
    return sorted(result)


def private_snapshot(profile):
    return [{'path': str(path.relative_to(profile)), 'bytes': path.stat().st_size,
             'mtime_ns': path.stat().st_mtime_ns,
             'sha256': hashlib.sha256(path.read_bytes()).hexdigest()}
            for path in thin_files(profile)]


def main():
    ROOT.mkdir(parents=True, exist_ok=False)
    (ROOT / 'private').mkdir(mode=0o700)
    credentials = []
    for profile in (ROW1, ROW5):
        text = (profile / 'rpcn.yml').read_text()
        credentials.append(tuple(re.search(rf'^{key}:\s*(.*?)\s*$', text, re.M)[1]
                                 for key in ('Host', 'NPID')))
    if credentials[0][0] != credentials[1][0] or credentials[0][1] == credentials[1][1]:
        raise ValueError('two distinct accounts on the same RPCN host required')

    originals = {str(profile): private_snapshot(profile) for profile in (ROW1, ROW5)}
    private = ROOT / 'private/protected-profiles.json'
    private.write_text(json.dumps(originals, indent=2) + '\n')
    private.chmod(0o600)
    golden = yaml.safe_load((ROW1 / 'config.yml').read_text())
    golden['Video']['Aspect ratio'] = '16:9'
    golden['Net']['DNS address'] = '172.30.252.10'
    records = []
    for role, row, source, address in (
            ('subject', 1, ROW1, '172.30.252.20'),
            ('observer', 5, ROW5, '172.30.252.21')):
        destination = ROOT / role / 'client/rpcs3'
        destination.mkdir(parents=True)
        copied = []
        for path in thin_files(source):
            target = destination / path.relative_to(source)
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(path, target)
            copied.append(str(path.relative_to(source)))
        (destination / 'config.yml').write_text(yaml.safe_dump(golden, sort_keys=False))
        (destination / 'rpcn.yml').chmod(0o600)
        for directory in ('dev_hdd0/home/00000001/exdata', 'dev_hdd1', 'dev_flash', 'cache'):
            (destination / directory).mkdir(parents=True, exist_ok=True)
        (ROOT / role / 'tmp').mkdir()
        records.append({'role': role, 'credential_row': row, 'address': address,
                        'profile': str(destination), 'copied_files': len(copied),
                        'game_or_license_copied': False,
                        'credential_values_or_hashes_exported': False,
                        'config_sha256': hashlib.sha256((destination / 'config.yml').read_bytes()).hexdigest()})
    for profile in (ROW1, ROW5):
        if private_snapshot(profile) != originals[str(profile)]:
            raise ValueError('original profile changed during copy')
    record = {'profiles': records, 'original_profiles_held': True,
              'distinct_RPCN_accounts_privately_verified': True,
              'containers_started': False, 'runtime_started': False,
              'source_profile_policy': 'Original private hashes remain only in the ignored private staging directory.'}
    output = ROOT / 'profile-staging.json'
    output.write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(record))


if __name__ == '__main__':
    main()
