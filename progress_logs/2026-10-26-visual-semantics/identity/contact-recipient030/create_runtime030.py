"""Create the owned same-host pair, without booting either native client."""
import json
from pathlib import Path
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-contact030")
SHARED = Path("/home/nickgregory/d1-visual-semantics-20261026/shared/tools")
NVIDIA = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-position015")
GAME = Path("/home/nickgregory/d1c/rpcs3-config")
CLIENT_IMAGE = "sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a"
SERVER_IMAGE = "sha256:31551adaf068c1fc45797ad85a9f79e3343d13aea7401546c7d5458ba7008be7"
NETWORK = "d1-identity-contact030-254"


def run(argv):
    return subprocess.run(argv, check=True, text=True, capture_output=True).stdout


def bind(source, target, readonly=False):
    suffix = ",readonly" if readonly else ""
    return ["--mount", f"type=bind,source={source},target={target}{suffix}"]


def main():
    assert ROOT.is_dir()
    run(["docker", "network", "create", "--driver", "bridge", "--subnet", "172.30.254.0/24", NETWORK])
    (ROOT / "start-server.sh").write_text("""#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.254.11 172.30.254.12
exec /run/bin/d1-v2-server-contact030 serve -insecure-local-auth -shared-tower \\
 -db /run/server/fixture030.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.254.10:10000 -bap-activity 172.30.254.10:30001 \\
 -stun 172.30.254.11:3478,172.30.254.11:3074 -stun-alternate-ip 172.30.254.12 \\
 -world-udp 172.30.254.10:3074 -content-base-url http://172.30.254.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -seed none \\
 -local-account-bindings /run/server/account-bindings030.json -metrics "" -changelog-git-dir ""
""")
    server = ["docker", "create", "--name", "d1-identity-contact030-server", "--network", NETWORK,
              "--ip", "172.30.254.10", "--cap-add", "NET_ADMIN", "--entrypoint", "/bin/bash"]
    server += bind(ROOT, "/run")
    server += bind("/home/nickgregory/d1-strikes-20261008/certs", "/run/certs", True)
    server += [SERVER_IMAGE, "/run/start-server.sh"]
    run(server)
    for role, address in [("subject", "172.30.254.20"), ("observer", "172.30.254.21")]:
        root = ROOT / role
        (root / "prepare-client.sh").write_text("""#!/bin/bash
set -euo pipefail
ulimit -s 65536
mkdir -p /run/evidence/client /run/pulse /etc/vulkan/icd.d
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
python3 -c 'import PIL,yaml'
if ! command -v pulseaudio >/dev/null; then
 rm -f /etc/apt/apt.conf.d/50apt-file.conf
 apt-get -o Acquire::IndexTargets::deb::Contents-deb::DefaultEnabled=false -o Acquire::IndexTargets::deb::Contents-udeb::DefaultEnabled=false update >/run/evidence/client/audio-setup.log 2>&1
 DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends pulseaudio >>/run/evidence/client/audio-setup.log 2>&1
 rm -rf /var/lib/apt/lists/*
fi
pulseaudio --daemonize=yes --exit-idle-time=-1 --disable-shm=yes --log-target=file:/run/evidence/client/pulse.log \\
 --load="module-native-protocol-unix socket=/run/pulse/native auth-anonymous=1" \\
 --load="module-null-sink sink_name=contact030 rate=48000 channels=2"
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/client/xvfb.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/client/wm.log 2>&1 &
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/client/ipc030.json
python3 /run/tools/rpcs3ctl.py network --dns 172.30.254.10 --d1-server-ip 172.30.254.10 --d1-stun-ip 172.30.254.11 >/run/evidence/client/network030.json
python3 /run/tools/rpcs3ctl.py status >/run/evidence/client/stopped030.json
touch /run/evidence/client/prepared030
exec sleep infinity
""")
        argv = ["docker", "create", "--name", f"d1-identity-contact030-{role}", "--network", NETWORK,
                "--ip", address, "--gpus", "all", "--ipc", "private", "--shm-size", "2g",
                "--cap-add", "SYS_PTRACE", "--cpus", "8", "--entrypoint", "/bin/bash"]
        for device in ["nvidia0", "nvidiactl", "nvidia-modeset", "nvidia-uvm", "nvidia-uvm-tools"]:
            argv += ["--device", f"/dev/{device}:/dev/{device}:rwm"]
        for key, value in {
            "XDG_CONFIG_HOME": "/run/client", "DISPLAY": ":99",
            "RPCS3_BIN": "/run/bin/rpcn34/rpcs3", "RPCS3_RUNTIME_LOG": "/run/client/rpcs3/RPCS3.log",
            "QT_QPA_PLATFORM_PLUGIN_PATH": "/usr/plugins/platforms",
            "PULSE_SERVER": "unix:/run/pulse/native", "NVIDIA_DRIVER_CAPABILITIES": "all",
        }.items():
            argv += ["--env", f"{key}={value}"]
        argv += bind(root, "/run") + bind(SHARED, "/run/tools", True)
        argv += bind(ROOT / "contact-tools", "/run/contact-tools", True)
        argv += bind(NVIDIA / "rpcs3", "/run/bin/rpcn34/rpcs3", True)
        argv += bind(GAME / "dev_hdd0/game/NPUB31202", "/run/game-source", True)
        argv += bind(NVIDIA / "game-view015/NPUB31202", "/run/client/rpcs3/dev_hdd0/game/NPUB31202", True)
        argv += bind(GAME / "dev_flash", "/run/client/rpcs3/dev_flash", True)
        argv += bind(GAME / "dev_hdd0/home/00000001/exdata", "/run/client/rpcs3/dev_hdd0/home/00000001/exdata", True)
        # Fresh executable tmpfs caches avoid the nearly full host filesystem.
        # They contain no retained evidence and disappear with the owned clients.
        argv += ["--tmpfs", "/run/client/rpcs3/cache:rw,exec,size=2g",
                 "--tmpfs", "/root/.cache/rpcs3:rw,exec,size=2g", CLIENT_IMAGE, "/run/prepare-client.sh"]
        run(argv)
    (ROOT / "evidence/runtime030-created.json").write_text(json.dumps({
        "network": NETWORK, "rows": {"subject": 3, "observer": 4}, "native_booted": False,
        "clients": ["d1-identity-contact030-subject", "d1-identity-contact030-observer"],
        "cache": "Separate fresh2GiB tmpfs mounts for each of two RPCS3 cache roots per client",
        "capacity_gate": "Actual used-renderer and free GPU/RAM checks before the second boot; only owned processes may stop",
    }, indent=2) + "\n")
    print("created exact owned server and two stopped clients; no native boot")


if __name__ == "__main__":
    main()
