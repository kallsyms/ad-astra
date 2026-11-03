#!/usr/bin/env python3
"""Recover only this owned container's stale :99 after pre-native refusal."""
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import time

root = Path('/run')
output = root / 'evidence/display-recovery129.json'
if output.exists():
    raise FileExistsError(output)
processes = []
for path in Path('/proc').iterdir():
    if not path.name.isdigit():
        continue
    try:
        first = (path / 'cmdline').read_bytes().split(b'\0')[0]
    except (FileNotFoundError, PermissionError, ProcessLookupError):
        continue
    if Path(os.fsdecode(first)).name in ('rpcs3', 'Xvfb', 'matchbox-window-manager'):
        processes.append(dict(pid=int(path.name), executable=os.fsdecode(first)))
assert not processes, processes
assert subprocess.run(['xdpyinfo', '-display', ':99'], stdout=subprocess.DEVNULL,
                      stderr=subprocess.DEVNULL).returncode != 0
saved = root / 'evidence/failed-native127'
saved.mkdir()
for relative in ['.d1/rpcs3.log', 'client/rpcs3/RPCS3.log',
                 'evidence/client001/xvfb.log', 'evidence/client001/wm.log']:
    source = root / relative
    if source.exists():
        shutil.copyfile(source, saved / relative.replace('/', '_'))
removed = []
for path in [Path('/tmp/.X99-lock'), Path('/tmp/.X11-unix/X99')]:
    if path.exists():
        kind = path.lstat().st_mode
        assert stat.S_ISREG(kind) or stat.S_ISSOCK(kind)
        removed.append(dict(path=str(path), type='socket' if stat.S_ISSOCK(kind) else 'file'))
        path.unlink()
with (root / 'evidence/client001/xvfb-recovered129.log').open('wb') as log:
    display = subprocess.Popen(['Xvfb', ':99', '-screen', '0', '1280x720x24',
                                '-nolisten', 'tcp'], stdout=log, stderr=log,
                               start_new_session=True)
ready = False
for _ in range(40):
    if display.poll() is not None:
        raise RuntimeError('owned display exited during recovery')
    if subprocess.run(['xdpyinfo', '-display', ':99'], stdout=subprocess.DEVNULL,
                      stderr=subprocess.DEVNULL).returncode == 0:
        ready = True
        break
    time.sleep(.2)
assert ready
with (root / 'evidence/client001/wm-recovered129.log').open('wb') as log:
    manager = subprocess.Popen(['matchbox-window-manager', '-use_titlebar', 'no'],
                               stdout=log, stderr=log, start_new_session=True)
result = dict(status='owned dedicated display recovered before native retry',
              no_native_or_display_process_before=True, removed_owned_stale_paths=removed,
              display_pid=display.pid, manager_pid=manager.pid, ready_unix=time.time(),
              changed='owned X display only; no DB/profile/game/sensor field change')
output.write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(result))
