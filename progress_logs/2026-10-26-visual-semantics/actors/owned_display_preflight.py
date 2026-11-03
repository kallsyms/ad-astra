#!/usr/bin/env python3
"""Guard the actor container's own display before launching its game."""
import argparse
import json
import os
from pathlib import Path
import socket
import stat
import subprocess
import time


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--journal", required=True, type=Path)
args = parser.parse_args()
if not str(args.journal).startswith("/run/evidence/probe/filter-reference001/") or args.journal.exists():
    raise RuntimeError("new owned trial journal required")
processes = subprocess.check_output(["ps", "-eo", "pid,stat,comm,args"], text=True)
rows = [line.split(None, 3) for line in processes.splitlines()[1:]]
if any(row[2] == "rpcs3" and not row[1].startswith("Z") for row in rows):
    raise RuntimeError("owned game is still active")
lock, node = Path("/tmp/.X99-lock"), Path("/tmp/.X11-unix/X99")
xdpy = subprocess.run(["xdpyinfo", "-display", ":99"], capture_output=True, text=True)
record = dict(time=time.time(), display=":99", game_stopped=True, repaired=False)
if xdpy.returncode != 0:
    if any(row[2] == "Xvfb" for row in rows):
        raise RuntimeError("an X server exists; do not clear its nodes")
    unix = Path("/proc/net/unix").read_text()
    if any(line.split()[-1] in (str(node), "@" + str(node)) for line in unix.splitlines()[1:]):
        raise RuntimeError("filesystem or abstract X99 socket still has a kernel owner")
    checks = []
    for address in (str(node), "\0" + str(node)):
        with socket.socket(socket.AF_UNIX) as connection:
            error = connection.connect_ex(address)
        if error not in (2, 111):
            raise RuntimeError("X99 socket is not demonstrably absent/refused")
        checks.append(dict(abstract=address.startswith("\0"), error=error))
    claimed_pid = int(lock.read_text().strip()) if lock.exists() else None
    if claimed_pid is not None and Path(f"/proc/{claimed_pid}").exists():
        raise RuntimeError("lock PID still exists")
    for path, kind in ((lock, stat.S_ISREG), (node, stat.S_ISSOCK)):
        if path.exists():
            info = path.lstat()
            if path.is_symlink() or info.st_uid != os.geteuid() or not kind(info.st_mode):
                raise RuntimeError("unexpected ownership or type for exact owned X99 node")
    record.update(claimed_pid=claimed_pid, socket_checks=checks, kernel_listener_absent=True)
    if lock.exists():
        record["stale_lock_text"] = lock.read_text()
        lock.unlink()
    if node.exists():
        record["stale_socket_inode"] = node.lstat().st_ino
        node.unlink()
    with args.journal.with_suffix(".xvfb.log").open("xb") as output:
        xvfb = subprocess.Popen(["Xvfb", ":99", "-screen", "0", "1280x720x24", "-nolisten", "tcp"], stdout=output, stderr=subprocess.STDOUT)
    record.update(repaired=True, xvfb_pid=xvfb.pid)
    for _ in range(30):
        xdpy = subprocess.run(["xdpyinfo", "-display", ":99"], capture_output=True, text=True)
        if xdpy.returncode == 0:
            break
        time.sleep(.2)
    if xdpy.returncode != 0:
        raise RuntimeError("owned display did not become ready")
    with args.journal.with_suffix(".wm.log").open("xb") as output:
        wm = subprocess.Popen(["matchbox-window-manager", "-use_titlebar", "no"], stdout=output, stderr=subprocess.STDOUT, env={**os.environ, "DISPLAY": ":99"})
    record["window_manager_pid"] = wm.pid
live_pid = int(lock.read_text().strip())
if Path(f"/proc/{live_pid}/comm").read_text().strip() != "Xvfb" or b":99" not in Path(f"/proc/{live_pid}/cmdline").read_bytes().split(b"\0"):
    raise RuntimeError("display lock does not identify the owned Xvfb")
if node.lstat().st_uid != os.geteuid():
    raise RuntimeError("ready display node has unexpected ownership")
listeners = [line.split() for line in Path("/proc/net/unix").read_text().splitlines()[1:]
             if line.split()[-1] in (str(node), "@" + str(node))]
descriptors = {os.readlink(path) for path in Path(f"/proc/{live_pid}/fd").iterdir()}
if not listeners or any(f"socket:[{row[6]}]" not in descriptors for row in listeners):
    raise RuntimeError("X99 listeners do not belong to the owned Xvfb")
record["owned_xvfb_pid"] = live_pid
record["listener_inodes"] = [row[6] for row in listeners]
record["geometry"] = [line.strip() for line in xdpy.stdout.splitlines() if "dimensions:" in line]
record["ready"] = True
with args.journal.open("x") as output:
    json.dump(record, output, indent=2)
    output.write("\n")
print(json.dumps(record))
