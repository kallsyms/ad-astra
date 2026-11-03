"""Create the owned offline replay container; never start RPCS3 or copy identity."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-hair-attachment045")
BUILD = Path("/tmp/d1-visual-semantics-20261026/identity-hair-attachment045")
CAPTURE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/identity/hair-rsx001/capture.rrc.gz")
TOOLS = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-hair-rsx001/tools")
CONFIG = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-hair-hover003/fresh-client003/rpcs3/config.yml")
CLIENT = "d1-visual-semantics-hair-attachment045-replay"
IMAGE = "sha256:e76f5145d564bf98f599bbb351bb09315889dac5fd1d013864b6967c7f0485be"
BINARY_SHA = "f4f571bd88ef1d5eb62e017fd702d4bc35e5b0cc787d047e8cf6018c18dc47bf"


def run(argv):
    return subprocess.run(argv, text=True, capture_output=True, check=True)


def main():
    assert not ROOT.exists(), "Owned runtime root already exists"
    state = json.loads(run(["docker", "inspect", "d1-visual-semantics-hair-attachment045-build002"]).stdout)[0]["State"]
    assert state["Pid"] == 0 and state["ExitCode"] == 0
    binary = BUILD / "owned/build/bin/rpcs3"
    assert hashlib.sha256(binary.read_bytes()).hexdigest() == BINARY_SHA
    assert CAPTURE.is_file() and TOOLS.joinpath("rpcs3ctl.py").is_file()
    for relative in ["bin", "client/rpcs3", "cache", ".d1", "evidence/probe", "evidence/setup"]:
        ROOT.joinpath(relative).mkdir(parents=True, exist_ok=True)
    shutil.copy2(binary, ROOT / "bin/rpcs3-probe")
    shutil.copy2(CONFIG, ROOT / "client/rpcs3/config.yml")
    # No RPCN, GuiConfigs, license, game, savedata or old caches are copied.
    mounts = [
        (ROOT, "/run", False),
        (ROOT / "bin/rpcs3-probe", "/run/bin/rpcs3-probe", True),
        (TOOLS, "/run/tools", True),
        (CAPTURE, "/run/input/capture.rrc.gz", True),
    ]
    argv = ["docker", "run", "-d", "--name", CLIENT, "--network", "none",
            "--ipc", "private", "--shm-size", "2g", "--cpus", "6", "--memory", "16g",
            "--device", "/dev/dri:/dev/dri:rwm"]
    for source, target, readonly in mounts:
        value = f"type=bind,src={source},dst={target}"
        argv += ["--mount", value + (",readonly" if readonly else "")]
    environment = {
        "XDG_CONFIG_HOME": "/run/client",
        "XDG_CACHE_HOME": "/run/cache",
        "DISPLAY": ":99",
        "RPCS3_BIN": "/run/bin/rpcs3-probe",
        "RPCS3_RUNTIME_LOG": "/run/client/rpcs3/RPCS3.log",
        "QT_QPA_PLATFORM_PLUGIN_PATH": "/usr/plugins/platforms",
        "D1_RPCS3_HAIR_ATTACHMENTS_DIR": "/run/evidence/probe",
        "D1_RPCS3_HAIR_ATTACHMENTS_ARM": "/run/evidence/probe/armed",
    }
    for name, value in environment.items():
        argv += ["--env", f"{name}={value}"]
    argv += ["--entrypoint", "/bin/bash", IMAGE, "-c", "sleep infinity"]
    container = run(argv).stdout.strip()
    result = {
        "container": CLIENT, "container_id": container, "argv": argv,
        "binary_sha256": BINARY_SHA,
        "config_source_sha256": hashlib.sha256(CONFIG.read_bytes()).hexdigest(),
        "runtime_started": False, "armed": False,
        "scope": "Fresh replay-only container. No RPCN, account DB, server or game mounts.",
    }
    ROOT.joinpath("evidence/setup/runtime008.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: value for key, value in result.items() if key != "argv"}))


if __name__ == "__main__":
    main()
