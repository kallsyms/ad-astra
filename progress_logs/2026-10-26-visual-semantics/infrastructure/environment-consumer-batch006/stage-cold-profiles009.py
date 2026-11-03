"""Copy the closed, qualified row4 profile/DB into three disposable cold legs.

Run only on a7950x. This prepares files; it does not create/start/stop containers,
boot RPCS3, issue controls, modify the source profile or touch shared caches.
"""

import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess

SOURCE = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-contact030")
ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009")
DB_HASH = "bfc71b8b0f543357acf19edcb3df3c24f38399ad95785e76344e627f73e5eecc"


def digest(path):
    result = hashlib.sha256()
    with path.open("rb") as stream:
        while block := stream.read(2 * 1024 * 1024):
            result.update(block)
    return result.hexdigest()


def main():
    os.umask(0o077)
    assert not ROOT.exists(), "fresh disposable root required"
    assert os.statvfs(SOURCE).f_bavail * os.statvfs(SOURCE).f_frsize > 3_000_000_000
    network = json.loads(subprocess.check_output(
        ["docker", "network", "inspect", "d1-identity-contact030-254"], text=True))[0]
    assert not network["Containers"], "historical namespace254 has an active owner"
    for name in ("subject", "observer", "server"):
        state = json.loads(subprocess.check_output(
            ["docker", "inspect", "d1-identity-contact030-" + name], text=True))[0]["State"]
        assert not state["Running"] and state["Pid"] == 0
    db = SOURCE / "server/fixture030.sqlite"
    profile = SOURCE / "observer/client/rpcs3"
    assert digest(db) == DB_HASH
    for suffix in ("-wal", "-journal"):
        sidecar = Path(str(db) + suffix)
        assert not sidecar.exists() or sidecar.stat().st_size == 0
    online_name = re.search(r"^\s*NPID:\s*(.*?)\s*$", (profile / "rpcn.yml").read_text(), re.M)
    assert online_name
    online_name = online_name.group(1).strip("\"'")
    with sqlite3.connect("file:" + str(db) + "?mode=ro", uri=True) as source:
        assert source.execute("PRAGMA quick_check").fetchone()[0] == "ok"
        account = source.execute(
            "SELECT display_name,parent_key_hex,selected_character_id FROM accounts WHERE id=?",
            ("presentation-shared",)).fetchone()
        assert account and account[0] == online_name and int(account[1], 16) == 0x4000000107BAD13F
        character = source.execute(
            "SELECT runtime_key_hex FROM characters WHERE id=?", (account[2],)).fetchone()
        assert int(character[0], 16) == 0x200000010EF35EC8
    ROOT.mkdir()
    manifests = []
    for phase in ("A", "B", "A2"):
        leg = ROOT / phase
        (leg / "server").mkdir(parents=True)
        (leg / "evidence/client").mkdir(parents=True)
        (leg / "evidence/server").mkdir(parents=True)
        shutil.copytree(profile, leg / "client/rpcs3", symlinks=True,
                        ignore=shutil.ignore_patterns("RPCS3.log", "RPCS3.log.gz"))
        shutil.copyfile(db, leg / "server/fixture.sqlite")
        shutil.copyfile(SOURCE / "server/account-bindings030.json", leg / "server/account-bindings.json")
        assert digest(leg / "server/fixture.sqlite") == DB_HASH
        records = []
        for path in sorted((leg / "client/rpcs3").rglob("*")):
            if path.is_file() and not path.is_symlink():
                relative = path.relative_to(leg)
                original = profile / path.relative_to(leg / "client/rpcs3")
                assert digest(path) == digest(original), str(relative)
                records.append({"path": str(relative), "bytes": path.stat().st_size, "sha256": digest(path)})
        # This manifest includes private profile-file digests and stays only in
        # the private runtime root. Public receipts export no names/credentials.
        private = leg / "profile-input-private.json"
        private.write_text(json.dumps(records, indent=2) + "\n")
        manifests.append({"phase": phase, "profile_files_checked": len(records),
                          "profile_regular_bytes": sum(row["bytes"] for row in records),
                          "DB_sha256": DB_HASH})
    assert digest(db) == DB_HASH
    result = {
        "id": "cold-tower-profile-stage009", "root": str(ROOT), "source": str(SOURCE),
        "row4_profile_matches_DB": True, "account_key": "4000000107bad13f",
        "selected_character_key": "200000010ef35ec8", "legs": manifests,
        "source_profile_untouched": True, "containers_created_or_started": False,
        "emulator_or_control_started": False,
        "cache_policy": "Each future owned client uses separate private cache mounts; no nvidia-position015/shared cache access.",
        "profile_exclusion": "Only old RPCS3.log and RPCS3.log.gz are omitted from disposable clones; source logs remain intact.",
        "private_profile_hashes_exported": False,
        "available_bytes_after": os.statvfs(ROOT).f_bavail * os.statvfs(ROOT).f_frsize}
    (ROOT / "profile-stage009.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
