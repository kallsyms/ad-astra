"""Stage an owned thin row1 profile from the explicitly closed 252 client.

No container or emulator is started. Credentials stay on the leased host and
never enter this receipt. Game, flash and license paths will be read-only binds.
"""

import hashlib
import json
from pathlib import Path
import shutil
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-clan-tag047")
SOURCE = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001/subject")
SOURCE_CLIENT = "d1-equipment-publicslots004-subject"
CACHE = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/rahool-context001/client/rpcs3/cache")
HDD1 = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/client/rpcs3/dev_hdd1")


def docker_json(*arguments):
    return json.loads(subprocess.check_output(["docker", *arguments]))


def main():
    source = docker_json("inspect", SOURCE_CLIENT)[0]
    assert source["State"]["Status"] == "exited" and source["State"]["Pid"] == 0
    network = docker_json("network", "inspect", "d1-equipment-rahool-context001")[0]
    assert network["Containers"] == {}
    assert network["IPAM"]["Config"] == [{"Subnet": "172.30.252.0/24"}]
    active = subprocess.check_output(["docker", "ps", "-q"], text=True).split()
    for container in active:
        for mount in docker_json("inspect", container)[0]["Mounts"]:
            assert not (mount["RW"] and Path(mount["Source"]) in (CACHE, HDD1))
    assert not ROOT.exists()
    profile = ROOT / "client/rpcs3"
    profile.mkdir(parents=True)
    (ROOT / "evidence/setup").mkdir(parents=True)
    (ROOT / "server").mkdir()
    (ROOT / "experiment").mkdir()
    copied = []
    for name in ("config.yml", "ipc.yml", "rpcn.yml", "games.yml"):
        src = SOURCE / "client/rpcs3" / name
        assert src.is_file()
        shutil.copyfile(src, profile / name)
        copied.append(name)
    input_source = SOURCE / "client/rpcs3/input_configs"
    assert input_source.is_dir()
    shutil.copytree(input_source, profile / "input_configs")
    copied.append("input_configs/")
    shutil.copytree(CACHE, profile / "cache")
    shutil.copytree(HDD1, profile / "dev_hdd1")
    shutil.copyfile(SOURCE / "nvidia_icd.json", ROOT / "nvidia_icd.json")
    shutil.copyfile(SOURCE / "prepare-client.sh", ROOT / "prepare-client.sh")
    receipt = {
        "id": "identity-clan-tag047-profile-stage005",
        "source_client": SOURCE_CLIENT,
        "source_status": "exited/PID0; explicit equipment handoff",
        "owned_root": str(ROOT),
        "image": source["Image"],
        "network": network["Name"],
        "subnet": "172.30.252.0/24",
        "source_cache_has_no_active_writer": True,
        "copied_profile_entries": copied,
        "graphics_config_sha256": hashlib.sha256((profile / "config.yml").read_bytes()).hexdigest(),
        "credential_values_exported": False,
        "RPCN_row1_mapping": "Privately matched to central assigned table before staging; own C17/DB binding remains a live prerequisite.",
        "no_container_or_native_start": True,
        "source_profile_and_cache_mutated": False,
        "license_copy": False,
    }
    out = ROOT / "evidence/setup/profile-stage005.json"
    out.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt))


if __name__ == "__main__":
    main()
