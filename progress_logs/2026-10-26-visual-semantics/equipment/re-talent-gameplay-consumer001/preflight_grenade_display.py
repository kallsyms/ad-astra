"""Qualify only this trial's display container before any game launch."""

import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

import PIL
import yaml


CASE = Path("/run/evidence/cases/eq-selected-grenade-001/trial-001")
ENV = dict(os.environ, DISPLAY=":99", XDG_CONFIG_HOME="/run/client")


def processes(fragment):
    result = []
    for path in Path("/proc").glob("[0-9]*/cmdline"):
        try:
            parts = path.read_bytes().split(b"\0")
        except (FileNotFoundError, PermissionError):
            continue
        if parts and fragment in parts[0].decode(errors="replace"):
            result.append((int(path.parent.name), [part.decode(errors="replace")
                                                  for part in parts if part]))
    return result


def socket_owners():
    inodes = {line.split()[6] for line in Path("/proc/net/unix").read_text().splitlines()[1:]
              if line.split()[-1] in ("/tmp/.X11-unix/X99", "@/tmp/.X11-unix/X99")}
    result = []
    for path in Path("/proc").glob("[0-9]*/fd/*"):
        try:
            target = os.readlink(path)
        except (FileNotFoundError, PermissionError):
            continue
        if target.startswith("socket:[") and target[8:-1] in inodes:
            result.append(str(path))
    return sorted(inodes), result


def main():
    if processes("/rpcs3"):
        raise RuntimeError("pre-game gate found an existing RPCS3 process")
    result = {"game_launch_attempts": 0, "python_imports": [PIL.__file__, yaml.__file__]}
    xservers = [(pid, args) for pid, args in processes("Xvfb") if ":99" in args]
    lock, socket = Path("/tmp/.X99-lock"), Path("/tmp/.X11-unix/X99")
    if not xservers:
        inodes, owners = socket_owners()
        if owners:
            raise RuntimeError("X99 socket still has an unqualified live owner")
        old_pid = int(lock.read_text().strip()) if lock.exists() else None
        if old_pid is not None and Path(f"/proc/{old_pid}").exists():
            raise RuntimeError("X99 lock names a live process; refusing removal")
        stale = {"old_pid": old_pid, "socket_inodes": inodes, "socket_owners": owners}
        if lock.exists():
            with (CASE / "stale-X99-lock.original").open("xb") as stream:
                stream.write(lock.read_bytes())
        for path in (lock, socket):
            if path.exists():
                path.unlink()
        result["stopped_display_repair"] = stale
        with (CASE / "display-recovery-xvfb.log").open("xb") as stream:
            subprocess.Popen(["Xvfb", ":99", "-screen", "0", "1280x720x24", "-nolisten", "tcp"],
                             stdin=subprocess.DEVNULL, stdout=stream,
                             stderr=subprocess.STDOUT, start_new_session=True)
        for _ in range(30):
            if lock.exists():
                break
            time.sleep(0.2)
        xservers = [(pid, args) for pid, args in processes("Xvfb") if ":99" in args]
    if len(xservers) != 1 or not lock.exists():
        raise RuntimeError("require exactly one owned X99 server and lock")
    pid, args = xservers[0]
    if int(lock.read_text().strip()) != pid:
        raise RuntimeError("live Xvfb and lock PID disagree")
    inodes, owners = socket_owners()
    if not any(path.startswith(f"/proc/{pid}/fd/") for path in owners):
        raise RuntimeError("X99 socket is not owned by the live Xvfb")
    if not processes("matchbox-window-manager"):
        with (CASE / "display-recovery-wm.log").open("xb") as stream:
            subprocess.Popen(["matchbox-window-manager", "-use_titlebar", "no"], env=ENV,
                             stdin=subprocess.DEVNULL, stdout=stream,
                             stderr=subprocess.STDOUT, start_new_session=True)
        time.sleep(0.5)
    if len(processes("matchbox-window-manager")) != 1:
        raise RuntimeError("require one existing qualified window manager")
    geometry = subprocess.run(["xdpyinfo"], env=ENV, capture_output=True, text=True,
                              timeout=5, check=True).stdout
    if "dimensions:    1280x720 pixels" not in geometry:
        raise RuntimeError("unexpected display geometry")
    config = yaml.safe_load(Path("/run/client/rpcs3/config.yml").read_text())
    if config["Audio"]["Renderer"] != "Null":
        raise RuntimeError("quoted Null audio prerequisite differs")
    for name in ("PPU Decoder", "SPU Decoder"):
        if config["Core"][name] != "Recompiler (LLVM)":
            raise RuntimeError("LLVM prerequisite differs: " + name)
    if config["Video"]["Renderer"] != "Vulkan":
        raise RuntimeError("Vulkan prerequisite differs")
    runtime = Path("/run/bin/rpcn34/rpcs3")
    if hashlib.sha256(runtime.read_bytes()).hexdigest() != (
            "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"):
        raise RuntimeError("custom runtime hash differs")
    result.update({"qualified": True, "display_pid": pid, "display_command": args,
                   "socket_inodes": inodes, "socket_owner_fds": owners,
                   "geometry": "1280x720", "audio_renderer": config["Audio"]["Renderer"],
                   "ppu_decoder": config["Core"]["PPU Decoder"],
                   "spu_decoder": config["Core"]["SPU Decoder"]})
    with (CASE / "display-preflight-receipt.json").open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
