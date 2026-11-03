"""Restore only disposable files after login-scoped tmpfs cleanup; DB held."""
import ast
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/condition-triggered026')
LIVE = Path('/run/user/1000/d1-condition-triggered026-234')
OLD = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-objective-assignment002')


def main():
    assert (LIVE / 'lifetime-sentinel005').read_text() == 'owned-session173857\n'
    assert not (LIVE / 'client').exists()
    saved = json.loads((ROOT / 'staging005.json').read_text())
    assert hashlib.sha256((ROOT / 'server/fixture.sqlite').read_bytes()).hexdigest() == saved['working_DB_sha256']
    for row in saved['containers']:
        actual = json.loads(subprocess.check_output(['docker', 'inspect', row['id']], text=True))[0]
        assert actual['State']['Pid'] == 0 and not actual['State']['Running']
    shutil.copytree(OLD / 'client/rpcs3', LIVE / 'client/rpcs3', symlinks=True,
                    ignore=shutil.ignore_patterns('cache', 'dev_flash', 'dev_hdd0', 'dev_hdd1',
                                                 'RPCS3.log*', 'RPCS3.buf', 'TTY.log*'))
    for name in ['nvidia_icd.json', 'configure_addresses.py', 'runtime-environment006.json']:
        shutil.copyfile(OLD / name, LIVE / name)
    (LIVE / 'prepare-client026.sh').write_text((OLD / 'prepare-client006.sh').read_text().replace('006', '026'))
    (LIVE / 'start-client026.sh').write_text((OLD / 'start-client006.sh').read_text().replace('stdout006.log', 'stdout026.log'))
    tree = ast.parse((ROOT / 'stage_runtime005.py').read_text())
    assignment = next(node for node in ast.walk(tree) if isinstance(node, ast.Assign) and
                      any(isinstance(target, ast.Name) and target.id == 'serve' for target in node.targets))
    (LIVE / 'start-server026.sh').write_text(ast.literal_eval(assignment.value))
    result = {'id': 'condition-triggered026-tmpfs-recovery006',
              'prior_refusal': 'Docker mount source absent before server/native start; login-scoped tmpfs ended after last SSH logout.',
              'persistent_fixture_held': True, 'retained_owned_SSH_session': 173857,
              'independent_login_logout_sentinel_passed': True,
              'no_host_linger_or_mount_setting_changed': True,
              'status': 'disposable_files_restored_containers_still_PID0'}
    (ROOT / 'tmpfs-recovery006.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
