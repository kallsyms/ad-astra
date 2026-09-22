#!/usr/bin/env python3
"""Start an isolated NVIDIA Xorg display for headless RPCS3 performance trials."""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--display", type=int, required=True)
    parser.add_argument("--bus-id", required=True, help="Xorg PCI bus ID, e.g. PCI:16:0:0")
    parser.add_argument("--module-dir", type=Path, required=True,
                        help="directory containing matching nvidia_drv.so and libglxserver_nvidia.so")
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--width", type=int, default=1280)
    parser.add_argument("--height", type=int, default=720)
    args = parser.parse_args()
    if not 1 <= args.display <= 999 or not re.fullmatch(r"PCI:\d+:\d+:\d+", args.bus_id):
        parser.error("require display 1..999 and a numeric PCI:bus:device:function")
    if not all(256 <= n <= 4096 for n in (args.width, args.height)):
        parser.error("display dimensions must be 256..4096")
    for name in ("Xorg", "xdpyinfo", "matchbox-window-manager"):
        if shutil.which(name) is None:
            parser.error(f"missing prerequisite: {name}")
    module_dir = args.module_dir.resolve()
    if any(c in str(module_dir) for c in ('"', '\n', '\r')):
        parser.error("module path contains unsupported configuration characters")
    for name in ("nvidia_drv.so", "libglxserver_nvidia.so"):
        if not (module_dir / name).is_file():
            parser.error(f"missing NVIDIA module: {module_dir / name}")
    for name in (f"/tmp/.X{args.display}-lock", f"/tmp/.X11-unix/X{args.display}"):
        if Path(name).exists():
            parser.error(f"display already has a lock/socket; refusing to replace {name}")
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    if any(c in str(out) for c in ('"', '\n', '\r')):
        parser.error("output path contains unsupported configuration characters")
    config = out / "xorg.conf"
    config.write_text(f'''Section "ServerLayout"
    Identifier "RPCS3 Headless"
    Screen 0 "Screen0"
    Option "AutoAddDevices" "false"
    Option "AutoAddGPU" "false"
EndSection
Section "Files"
    ModulePath "{module_dir}"
    ModulePath "/usr/lib/xorg/modules"
EndSection
Section "Device"
    Identifier "GPU0"
    Driver "nvidia"
    BusID "{args.bus_id}"
    Option "AllowEmptyInitialConfiguration" "True"
    Option "UseDisplayDevice" "None"
    Option "ProbeAllGpus" "False"
    Option "NoLogo" "True"
EndSection
Section "Screen"
    Identifier "Screen0"
    Device "GPU0"
    DefaultDepth 24
    SubSection "Display"
        Depth 24
        Virtual {args.width} {args.height}
    EndSubSection
EndSection
''')
    display = f":{args.display}"
    commands = [
        ["Xorg", display, "-config", str(config), "-logfile", str(out / "Xorg.log"),
         "-nolisten", "tcp", "-noreset", "-novtswitch", "-sharevts"],
        ["matchbox-window-manager"],
    ]
    children = []
    environment = {**os.environ, "DISPLAY": display}
    try:
        with (out / "Xorg.stdout").open("wb") as log:
            xorg = subprocess.Popen(commands[0], stdout=log, stderr=subprocess.STDOUT,
                                    start_new_session=True, env=environment)
        children.append(xorg)
        deadline = time.monotonic() + 20
        while time.monotonic() < deadline:
            if xorg.poll() is not None:
                raise RuntimeError(f"Xorg exited; inspect {out / 'Xorg.log'}")
            probe = subprocess.run(["xdpyinfo", "-display", display], capture_output=True, timeout=3)
            if probe.returncode == 0:
                break
            time.sleep(0.2)
        else:
            raise RuntimeError(f"display did not become ready; inspect {out / 'Xorg.log'}")
        with (out / "window-manager.log").open("wb") as log:
            wm = subprocess.Popen(commands[1], stdout=log, stderr=subprocess.STDOUT,
                                  start_new_session=True, env=environment)
        children.append(wm)
        time.sleep(0.3)
        if wm.poll() is not None:
            raise RuntimeError("window manager exited; inspect window-manager.log")
        state = {"display": display, "xorg_pid": xorg.pid, "window_manager_pid": wm.pid,
                 "commands": commands, "bus_id": args.bus_id, "module_dir": str(module_dir)}
        (out / "display.json").write_text(json.dumps(state, indent=2) + "\n")
        print(json.dumps(state, indent=2))
    except BaseException:
        for child in reversed(children):
            if child.poll() is None:
                os.killpg(child.pid, signal.SIGTERM)
                try:
                    child.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    os.killpg(child.pid, signal.SIGKILL)
                    child.wait()
        raise


if __name__ == "__main__":
    main()
