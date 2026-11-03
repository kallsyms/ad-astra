"""Prepare the ordinary two-client baseline; never start either emulator."""

import copy
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess

import yaml


BASE = Path("/home/nickgregory/d1-visual-semantics-20261026")
ROOT = BASE / "infrastructure/boolean-interaction079"
NETWORK = "d1-infrastructure-boolean079"
IMAGE = "sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328"
SERVER_BINARY = BASE / "infrastructure/boolean-interaction063/server/server071"
SERVER_SHA = "4c09090584a74b260681bb5fb4d972dadce58c6ded498850674af34753e5cae0"
SOURCE_SHA = "3bf2fa74300ccc242443a50f1f7ea9d0cfd90999240346af8cbbc4014448475a"
SERVER_IP = "172.31.179.10"
DONORS = {
    "subject": {
        "container": "d1-infrastructure-boolean076-subject",
        "root": BASE / "infrastructure/boolean-interaction076/subject",
        "database": BASE / "infrastructure/boolean-interaction076/server/working.sqlite",
        "donor_account": "pair-leader",
        "account": "pair-leader", "parent": "400000001abad13f",
        "character": "2000000021f35ec8", "ip": "172.31.179.20",
    },
    "observer": {
        "container": "d1-infrastructure-boolean076-observer",
        "root": BASE / "infrastructure/boolean-interaction076/observer",
        "database": BASE / "infrastructure/boolean-interaction076/server/working.sqlite",
        "donor_account": "pair-follower",
        "account": "pair-follower", "parent": "400000002abad13f",
        "character": "2000000031f35ec8", "ip": "172.31.179.21",
    },
}


def digest(path):
    value = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1048576), b""):
            value.update(block)
    return value.hexdigest()


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name]))[0]


def copied_profile(source, destination):
    def ignore(path, names):
        excluded = {name for name in names if name.endswith((".log", ".log.gz", ".buf"))}
        if Path(path).name == "dev_hdd0":
            excluded.add("game")
        if Path(path).name == "rpcs3":
            excluded.update(("captures", "savestates", "shaderlog", "dev_flash"))
        return excluded
    shutil.copytree(source / "client/rpcs3", destination / "client/rpcs3",
                    symlinks=True, ignore=ignore)
    shutil.copytree(source / "cache", destination / "cache", symlinks=True)
    shutil.copy2(source / "nvidia_icd.json", destination / "nvidia_icd.json")
    old = yaml.safe_load((source / "client/rpcs3/config.yml").read_text())
    new = copy.deepcopy(old)
    net = new["Net"]
    assert net["Derive MAC from PSID"] is False
    net["DNS address"] = SERVER_IP
    net["IP swap list"] = (
        "dev-stun.demonware.net=172.31.179.11&&destiny-stun.*.demonware.net=172.31.179.11"
        "&&stun*.signon.deadorbit.net=172.31.179.11&&stun*.signon.gravityshavings.net=172.31.179.11"
        "&&*.deadorbit.net=172.31.179.10&&*.demonware.net=172.31.179.10"
        "&&*.bungie.net=172.31.179.10&&*.d.net=172.31.179.10"
        "&&*.gravityshavings.net=172.31.179.10"
    )
    assert new["Core"]["PPU Decoder"] == new["Core"]["SPU Decoder"] == "Recompiler (LLVM)"
    assert new["Video"]["Renderer"] == "Vulkan"
    held = copy.deepcopy(new)
    for key in ("DNS address", "IP swap list"):
        held["Net"][key] = old["Net"][key]
    assert held == old
    (destination / "client/rpcs3/config.yml").write_text(yaml.safe_dump(new, sort_keys=False))
    rpcn = destination / "client/rpcs3/rpcn.yml"
    assert digest(rpcn) == digest(source / "client/rpcs3/rpcn.yml")
    return {"rpcn_profile_sha256": digest(rpcn),
            "source_config_sha256": digest(source / "client/rpcs3/config.yml"),
            "config_sha256": digest(destination / "client/rpcs3/config.yml"),
            "only_config_AST_changes": ["Net.DNS address", "Net.IP swap list"]}


def create(role, template, mounts, ip, command):
    host = template["HostConfig"]
    name = "d1-infrastructure-boolean079-" + role
    argv = ["docker", "create", "--name", name, "--network", NETWORK, "--ip", ip,
            "--label", "d1.owner=visual_gpu_runtime", "--label", "d1.trial=boolean079",
            "--label", "d1.role=" + role, "--shm-size", str(host["ShmSize"])]
    if host["Memory"]:
        argv += ["--memory", str(host["Memory"])]
    for cap in host.get("CapAdd") or []:
        argv += ["--cap-add", cap]
    for option in host.get("SecurityOpt") or []:
        argv += ["--security-opt", option]
    if role != "server":
        assert host["DeviceRequests"][0]["Count"] == -1
        argv += ["--gpus", "all"]
    for device in host.get("Devices") or []:
        argv += ["--device", ":".join(device[key] for key in
                                    ("PathOnHost", "PathInContainer", "CgroupPermissions"))]
    environment = dict(value.split("=", 1) for value in template["Config"]["Env"])
    if role != "server":
        environment.update(XDG_CONFIG_HOME="/run/client", DISPLAY=":99", RPCS3_BIN="/run/rpcs3",
                           RPCS3_RUNTIME_LOG="/run/client/rpcs3/RPCS3.log")
    for key, value in environment.items():
        argv += ["--env", key + "=" + value]
    for source, target, writable in mounts:
        argv += ["--mount", "type=bind,src=" + str(source) + ",dst=" + target
                 + ("" if writable else ",readonly")]
    argv += ["--entrypoint", "/bin/bash", IMAGE, command]
    cid = subprocess.check_output(argv, text=True).strip()
    value = inspect(cid)
    assert value["State"]["Pid"] == 0 and value["State"]["Status"] == "created"
    if role != "server":
        assert value["HostConfig"]["DeviceRequests"] == host["DeviceRequests"]
    return {"name": name, "id": cid, "created": value["Created"], "image": value["Image"], "ip": ip}


def main():
    assert not (ROOT / "staged079.json").exists()
    assert digest(ROOT / "input/pair-source.sqlite") == SOURCE_SHA
    assert digest(SERVER_BINARY) == SERVER_SHA
    assert shutil.disk_usage(ROOT).free > 2 * 1024**3
    templates = {role: inspect(value["container"]) for role, value in DONORS.items()}
    templates["server"] = inspect("d1-infrastructure-boolean076-server")
    protected = [value["root"] / sub for value in DONORS.values()
                 for sub in ("client/rpcs3", "cache")]
    for value in templates.values():
        assert value["Image"] == IMAGE and not value["State"]["Running"] and value["State"]["Pid"] == 0
    for cid in subprocess.check_output(["docker", "ps", "-q"], text=True).split():
        running = inspect(cid)
        for mount in running["Mounts"]:
            path = Path(mount["Source"])
            assert not any(path == target or path in target.parents or target in path.parents
                           for target in protected), "donor profile/cache currently mounted"
    networks = json.loads(subprocess.check_output(["docker", "network", "ls", "--format", "{{json .}}"], text=True).join(["[", "]"]).replace("}\n{", "},{"))
    assert NETWORK not in [value["Name"] for value in networks]
    subprocess.run(["docker", "network", "create", "--subnet", "172.31.179.0/24", NETWORK],
                   check=True, stdout=subprocess.DEVNULL)
    for name in ("server", "evidence/server/traces", "evidence/subject", "evidence/observer"):
        (ROOT / name).mkdir(parents=True, exist_ok=True)
    leases = {}
    for role, value in DONORS.items():
        destination = ROOT / role
        destination.mkdir()
        leases[role] = copied_profile(value["root"], destination)
        account = value.get("donor_account")
        if account is None:
            bindings = json.loads(value["donor_binding"].read_text())
            assert len(bindings) == 1
            account = next(iter(bindings.values()))
        with sqlite3.connect("file:" + str(value["database"]) + "?mode=ro", uri=True) as db:
            names = db.execute("SELECT display_name FROM accounts WHERE id=?", (account,)).fetchall()
            assert len(names) == 1 and names[0][0]
        leases[role].update(account=value["account"], parent_key_hex=value["parent"],
                           character_key_hex=value["character"], client_ip=value["ip"],
                           provider_label_sha256=hashlib.sha256(names[0][0].encode()).hexdigest())
        value["display_name"] = names[0][0]  # Private value stays on this host.
    assert leases["subject"]["rpcn_profile_sha256"] != leases["observer"]["rpcn_profile_sha256"]
    shutil.copy2(ROOT / "input/pair-source.sqlite", ROOT / "server/working.sqlite")
    db = sqlite3.connect(ROOT / "server/working.sqlite")
    for role, value in DONORS.items():
        row = db.execute("SELECT a.parent_key_hex,c.runtime_key_hex,c.id FROM accounts a "
                         "JOIN characters c ON c.id=a.selected_character_id WHERE a.id=?", (value["account"],)).fetchone()
        assert row[:2] == (value["parent"], value["character"])
        assert db.execute("SELECT count(*) FROM activity_awards WHERE character_id=?", (row[2],)).fetchone()[0] == 0
        assert db.execute("SELECT count(*) FROM activity_checkpoints WHERE character_id=?", (row[2],)).fetchone()[0] == 0
        db.execute("UPDATE accounts SET display_name=? WHERE id=?", (value["display_name"], value["account"]))
    db.commit()
    assert db.total_changes == 2
    for value in DONORS.values():
        assert db.execute("SELECT count(*) FROM accounts WHERE lower(display_name)=lower(?)",
                          (value["display_name"],)).fetchone()[0] == 1, "ambiguous native provider label"
    assert db.execute("PRAGMA integrity_check").fetchone() == ("ok",)
    db.close()
    bindings = {value["ip"]: value["account"] for value in DONORS.values()}
    (ROOT / "server/bindings.json").write_text(json.dumps(bindings) + "\n")
    server_donor = BASE / "infrastructure/boolean-interaction063/server"
    shutil.copy2(server_donor / "configure_addresses.py", ROOT / "server/configure_addresses.py")
    # Reuse the actual successful071 recipe rather than reconstruct flags.
    original_recipe = (server_donor / "start-server063.sh").read_text()
    assert hashlib.sha256(original_recipe.encode()).hexdigest() == "ac33722011c274b1e1e3a241ae655759cbe86344c4baf53aab214d91e34c076b"
    recipe = (original_recipe.replace("172.31.163.", "172.31.179.")
              .replace("traces-fixed071", "traces-normal079")
              .replace("stdout071.log", "stdout079.log"))
    assert (recipe.replace("172.31.179.", "172.31.163.")
            .replace("traces-normal079", "traces-fixed071")
            .replace("stdout079.log", "stdout071.log")) == original_recipe
    (ROOT / "server/start-server079.sh").write_text(recipe)
    created = {}
    for role in DONORS:
        destination = ROOT / role
        (destination / "prepare079.sh").write_text("""#!/bin/bash
set -euo pipefail
mkdir -p /etc/vulkan/icd.d /run/tmp /tmp/runtime-root
chmod 700 /tmp/runtime-root
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
export XDG_RUNTIME_DIR=/tmp/runtime-root
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/xvfb.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/wm.log 2>&1 &
exec sleep infinity
""")
        (destination / "start079.sh").write_text("""#!/bin/bash
set -euo pipefail
ulimit -s 65536 || exit
cd /run
export XDG_RUNTIME_DIR=/tmp/runtime-root
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/stdout079.log
""")
        mounts = []
        for mount in templates[role]["Mounts"]:
            source, target = mount["Source"], mount["Destination"]
            if target == "/run": source = destination
            elif target == "/run/evidence": source = ROOT / "evidence" / role
            elif target == "/root/.cache/rpcs3": source = destination / "cache"
            elif target.startswith("/run/probe"): continue
            mounts.append((source, target, mount["RW"]))
        if not any(target == "/run/evidence" for _, target, _ in mounts):
            mounts.append((ROOT / "evidence" / role, "/run/evidence", True))
        created[role] = create(role, templates[role], mounts, DONORS[role]["ip"], "/run/prepare079.sh")
    mounts = [(ROOT / "server", "/run", True), (ROOT / "evidence", "/run/evidence", True),
              (SERVER_BINARY, "/run/server071", False)]
    mounts += [(m["Source"], m["Destination"], m["RW"]) for m in templates["server"]["Mounts"]
               if m["Destination"] == "/run/certs"]
    created["server"] = create("server", templates["server"], mounts, SERVER_IP, "/run/start-server079.sh")
    for directory, _, files in os.walk(ROOT, followlinks=False):
        os.chown(directory, 1000, 1000)
        for name in files:
            path = Path(directory, name)
            if not path.is_symlink(): os.chown(path, 1000, 1000)
    (ROOT / "leases079.json").write_text(json.dumps(leases, indent=2) + "\n")
    receipt = {"id": "paired-Boolean-ordinary-baseline-staged079", "root": str(ROOT),
               "state": "all three containers created/PID0; no emulator boot, inputs or field treatment",
               "containers": created, "leases": leases, "network": NETWORK,
               "source_database_sha256": SOURCE_SHA, "working_database_sha256": digest(ROOT / "server/working.sqlite"),
               "server_binary": str(SERVER_BINARY), "server_sha256": SERVER_SHA,
               "authentication_mode": "Reviewed explicit local client-IP/account binding; not signed server authentication. Distinct actual RPCN profiles retained, no opaque issuer/user guess.",
               "fixture": "Full accepted distinct-account unearned pair topology; only two accounts.DisplayName cells changed. Both pair characters retain37items/level40/Light300/zeroawards/zerocheckpoints. No DB union.",
               "next": "All079containers remain stopped until equipment252 handback and root pair scheduling;074/078 current C03, original-frame freshness and digital/analog/combined feedback staged before boot. No field treatment before exact deadtarget/receiver/effective-cache qualification."}
    (ROOT / "staged079.json").write_text(json.dumps(receipt, indent=2) + "\n")
    assert shutil.disk_usage(ROOT).free > 2 * 1024**3
    print(json.dumps({"root": str(ROOT), "containers": created, "free_bytes": shutil.disk_usage(ROOT).free}))


if __name__ == "__main__":
    main()
