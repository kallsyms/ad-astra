"""Standard-stop only one owned phase, then verify its closed lifetime."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import time

from control211 import ROOT, owned


def assets():
    root = ROOT / "shared-dev_hdd1"
    return [{"path": str(p.relative_to(root)), "bytes": p.stat().st_size,
             "sha256": hashlib.sha256(p.read_bytes()).hexdigest()}
            for p in sorted(root.rglob("*")) if p.is_file() and not p.is_symlink()]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("A", "B", "A2"))
    args = parser.parse_args()
    output = ROOT / args.phase / "evidence/closure212.json"
    assert not output.exists()
    commands = []
    saved, client = owned(args.phase, "client")
    if client["State"]["Running"]:
        for action in ("stop", "status"):
            command = ["python3", str(ROOT / "control211.py"), args.phase, "closed-" + action + "212",
                       "--", "python3", "/run/tools/rpcs3ctl.py", action]
            process = subprocess.run(command, capture_output=True, text=True, timeout=50)
            commands.append({"argv": command, "returncode": process.returncode,
                             "stdout": process.stdout, "stderr": process.stderr})
    containers = []
    for role in ("client", "server"):
        saved, actual = owned(args.phase, role)
        if actual["State"]["Running"]:
            subprocess.run(["docker", "stop", "--timeout", "10", saved["id"]], check=True, capture_output=True)
        saved, actual = owned(args.phase, role)
        assert actual["State"]["Pid"] == 0 and not actual["State"]["Running"]
        containers.append({"id": saved["id"], "role": role, "state": actual["State"]})
    expected = json.loads((ROOT / "runtime-package210.json").read_text())["serial_own_package_cache"]["manifest"]
    actual_assets = assets()
    expected_packages = [x for x in expected if Path(x["path"]).suffix in (".pkg", ".otf")]
    actual_packages = [x for x in actual_assets if Path(x["path"]).suffix in (".pkg", ".otf")]
    result = {"phase": args.phase, "closed_unix": time.time(), "commands": commands, "containers": containers,
              "package_font_bytes_held": actual_packages == expected_packages,
              "serial_cache_all_files_held": actual_assets == expected,
              "cache_after_manifest": actual_assets}
    output.write_text(json.dumps(result, indent=2) + "\n")
    assert result["package_font_bytes_held"]
    print(json.dumps({"output": str(output), "PID0": True, "package_font_bytes_held": True}))


if __name__ == "__main__":
    main()
