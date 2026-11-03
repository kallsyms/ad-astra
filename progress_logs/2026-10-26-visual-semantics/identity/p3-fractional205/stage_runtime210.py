"""Stage three stopped, private cold clients; no native process is launched."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/p3-fractional205")
DONOR = ROOT.parents[1] / "equipment/class-tooltip015"
CACHE = ROOT.parents[1] / "equipment/account-history-amanda012/compiled-cache"
CLIENT = "08766ef0b31733eec6d60995dc174e92ff731a80bc1d7d6af37c27d47d47f6bb"
SERVER = "486b83790044d74b232dfade01e1bddb4d239f6a3022a68f861ba29957e4527e"
OWNER = "identity-p3-fractional205"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(cid):
    return json.loads(subprocess.check_output(["docker", "inspect", cid]))[0]


def manifest(path):
    return [{"path": str(p.relative_to(path)), "bytes": p.stat().st_size, "sha256": digest(p)}
            for p in sorted(path.rglob("*")) if p.is_file() and not p.is_symlink()]


def clone_container(source, phase, role):
    directory = ROOT / phase
    name = f"d1-identity-p3-fractional205-{phase.lower()}-{role}"
    network, details = next(iter(source["NetworkSettings"]["Networks"].items()))
    command = ["docker", "create", "--name", name, "--hostname", name,
               "--network", network, "--ip", details["IPAMConfig"]["IPv4Address"],
               "--label", "d1.visual.owner=" + OWNER,
               "--label", "d1.visual.root=" + str(ROOT), "--label", "d1.visual.phase=" + phase,
               "--shm-size", str(source["HostConfig"]["ShmSize"]),
               "--entrypoint", "/bin/bash"]
    for key in ["CapAdd", "SecurityOpt"]:
        option = "--cap-add" if key == "CapAdd" else "--security-opt"
        for item in source["HostConfig"].get(key) or []:
            command += [option, item]
    for device in source["HostConfig"].get("Devices") or []:
        assert Path(device["PathOnHost"]).is_char_device()
        command += ["--device", ":".join(device[k] for k in
                    ("PathOnHost", "PathInContainer", "CgroupPermissions"))]
    if role == "client":
        requests = source["HostConfig"].get("DeviceRequests")
        assert len(requests) == 1 and requests[0]["Count"] == -1 and requests[0]["Capabilities"] == [["gpu"]]
        command += ["--gpus", "all"]
    for value in source["Config"]["Env"]:
        command += ["-e", value]
    if role == "server":
        command += ["-e", "D1_PRIVATE_P3_FRACTIONAL205_PHASE=" + phase]
    for mount in source["Mounts"]:
        assert mount["Type"] == "bind"
        target, original = mount["Destination"], mount["Source"]
        if target == "/run":
            original = str(directory)
        elif target == "/run/tools":
            original = str(ROOT / "tools")
        elif target == "/run/client/rpcs3/cache":
            original = str(directory / "cache/client")
        elif target == "/root/.cache/rpcs3":
            original = str(directory / "cache/xdg")
        elif target == "/run/bin/server015":
            original, target = str(ROOT / "bin/server205"), "/run/bin/server205"
        command += ["--mount", f"type=bind,src={original},dst={target}" + ("" if mount["RW"] else ",readonly")]
    if role == "client":
        command += ["--mount", f"type=bind,src={ROOT / 'shared-dev_hdd1'},dst=/run/client/rpcs3/dev_hdd1"]
    script = "/run/prepare-client.sh" if role == "client" else "/run/start-server.sh"
    command += [source["Image"], script]
    cid = subprocess.check_output(command, text=True).strip()
    actual = inspect(cid)
    assert actual["State"]["Status"] == "created" and actual["State"]["Pid"] == 0
    assert actual["Image"] == source["Image"]
    if role == "client":
        assert actual["HostConfig"]["DeviceRequests"] == source["HostConfig"]["DeviceRequests"]
        assert actual["HostConfig"]["Devices"] == source["HostConfig"]["Devices"]
    return {"id": cid, "name": name, "role": role, "phase": phase, "image": actual["Image"]}


def main():
    assert not (ROOT / "runtime-package210.json").exists()
    assert shutil.disk_usage(ROOT).free > 650_000_000
    assert digest(ROOT / "bin/server205") == "84410178e153a0055499589f481b567b16c84d16e38ad54933ad59617fd5d510"
    assert os.access(ROOT / "bin/server205", os.X_OK), "The verified server binary must also be executable."
    seed = ROOT / "private/earned-equip121.sqlite"
    assert digest(seed) == "2f376b8a5d97e8777736b310e86ee917c5f62b36b2d24340fc3b5dcd54b10e6b"
    source_client, source_server = inspect(CLIENT), inspect(SERVER)
    for source in (source_client, source_server):
        assert source["State"]["Pid"] == 0 and not source["State"]["Running"]
    os.chmod(ROOT, 0o700)
    shutil.copytree(DONOR / "client/rpcs3/dev_hdd1", ROOT / "shared-dev_hdd1", symlinks=True)
    package_assets = manifest(ROOT / "shared-dev_hdd1")
    assert package_assets == manifest(DONOR / "client/rpcs3/dev_hdd1")
    source_tools = next(m["Source"] for m in source_client["Mounts"] if m["Destination"] == "/run/tools")
    shutil.copytree(source_tools, ROOT / "tools", symlinks=True)
    config_source = sqlite3.connect(f"file:{DONOR / 'server/fixture.sqlite'}?mode=ro", uri=True)
    names = config_source.execute("SELECT display_name FROM accounts WHERE parent_key_hex='400000001abad13f'").fetchall()
    assert len(names) == 1
    display_name = names[0][0]
    config_source.close()
    original = sqlite3.connect(f"file:{seed}?mode=ro", uri=True)
    assert original.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    assert not original.execute("PRAGMA foreign_key_check").fetchall()
    containers, profile_manifests, databases = [], [], []
    for phase in ("A", "B", "A2"):
        directory = ROOT / phase
        directory.mkdir(mode=0o700)
        for name in ("client", "server", "bin", "evidence/client", "evidence/server", "evidence/setup"):
            (directory / name).mkdir(parents=True, exist_ok=False)
        def ignore(path, names):
            if Path(path) == DONOR / "client/rpcs3":
                return {n for n in names if n in {"dev_hdd1", "cache", "RPCS3.log", "RPCS3.log.gz"}}
            return set()
        shutil.copytree(DONOR / "client/rpcs3", directory / "client/rpcs3", symlinks=True, ignore=ignore)
        (directory / "client/rpcs3/dev_hdd1").mkdir()
        (directory / "client/rpcs3/cache").mkdir()
        for cache in ("client", "xdg"):
            shutil.copytree(CACHE / cache, directory / "cache" / cache, symlinks=True)
        shutil.copyfile(DONOR / "prepare-client.sh", directory / "prepare-client.sh")
        shutil.copyfile(DONOR / "nvidia_icd.json", directory / "nvidia_icd.json")
        shutil.copyfile(DONOR / "configure_addresses.py", directory / "configure_addresses.py")
        server_script = (DONOR / "start-server.sh").read_text().replace("/run/bin/server015", "/run/bin/server205")
        assert "/run/bin/server205" in server_script
        (directory / "start-server.sh").write_text(server_script)
        (directory / "bin/server205").touch()
        target = directory / "server/fixture.sqlite"
        connection = sqlite3.connect(target)
        original.backup(connection)
        connection.execute("UPDATE accounts SET display_name=? WHERE id='local-account'", (display_name,))
        connection.commit()
        assert connection.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not connection.execute("PRAGMA foreign_key_check").fetchall()
        differences = []
        for (table,) in original.execute("SELECT name FROM sqlite_master WHERE type='table'"):
            a = set(original.execute(f'SELECT * FROM "{table}"'))
            b = set(connection.execute(f'SELECT * FROM "{table}"'))
            if a != b:
                differences.append(table)
        assert differences in ([], ["accounts"])
        source_account = original.execute("SELECT * FROM accounts WHERE id='local-account'").fetchone()
        target_account = connection.execute("SELECT * FROM accounts WHERE id='local-account'").fetchone()
        columns = [r[1] for r in connection.execute("PRAGMA table_info(accounts)")]
        assert [columns[i] for i, (a, b) in enumerate(zip(source_account, target_account)) if a != b] in ([], ["display_name"])
        assert connection.execute("SELECT count(*) FROM accounts").fetchone()[0] == 1
        assert connection.execute("SELECT count(*) FROM characters").fetchone()[0] == 1
        assert connection.execute("SELECT count(*) FROM rpcn_identities").fetchone()[0] == 0
        connection.close()
        os.chmod(target, 0o600)
        (directory / "server/account-bindings.json").write_text(json.dumps({"172.30.254.21": "local-account"}) + "\n")
        profile_manifests.append(manifest(directory / "client/rpcs3"))
        databases.append(digest(target))
        containers += [clone_container(source_server, phase, "server"), clone_container(source_client, phase, "client")]
    original.close()
    assert profile_manifests[0] == profile_manifests[1] == profile_manifests[2]
    assert databases[0] == databases[1] == databases[2]
    assert package_assets == manifest(ROOT / "shared-dev_hdd1")
    package = {"root": str(ROOT), "containers": containers, "server_sha256": digest(ROOT / "bin/server205"),
               "seed_sha256": digest(seed), "phase_DB_sha256": databases,
               "thin_profiles": {"files_each": len(profile_manifests[0]), "all_equal": True,
                                 "excluded": ["dev_hdd1/cache package tree (own serial bind)", "cache (own phase bind)", "old RPCS3 logs"],
                                 "manifest": profile_manifests[0]},
               "serial_own_package_cache": {"bytes": sum(f["bytes"] for f in package_assets), "manifest": package_assets,
                                          "limit": "Own copy only; one client at a time; asset hashes compared after each closed lifetime."},
               "DB_changes": "Only private DisplayName aligned; all other table cells exact. Explicit insecure local IP binding, no RPCN identity manufactured.",
               "tools_manifest": manifest(ROOT / "tools"),
               "state": "All six created/PID0; no native, server or display started.", "free_bytes": shutil.disk_usage(ROOT).free}
    output = ROOT / "runtime-package210.json"
    output.write_text(json.dumps(package, indent=2) + "\n")
    print(json.dumps({"path": str(output), "sha256": digest(output), "containers": len(containers),
                      "thin_files_each": len(profile_manifests[0]), "free_bytes": package["free_bytes"]}))


if __name__ == "__main__":
    main()
