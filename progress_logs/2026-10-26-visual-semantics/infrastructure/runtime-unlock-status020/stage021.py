"""Prepare fresh row4 profiles and matched Crota DBs; no containers or native controls."""

import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-crota-availability021")
PROFILE = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-contact030/observer/client/rpcs3")
SOURCE_DB = Path("/tmp/d1-status021-source-q.sqlite")
SOURCE_SHA = "09a258e96c104cf700ef1feb3e94dee4055a72cbc68f31c9f2695e8320689ec3"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def logical_snapshot(connection):
    result = {}
    tables = connection.execute("SELECT name FROM sqlite_master WHERE type='table'").fetchall()
    for (table,) in tables:
        if table.startswith("sqlite_"):
            continue
        quoted = '"' + table.replace('"', '""') + '"'
        result[table] = sorted(connection.execute("SELECT * FROM " + quoted).fetchall(), key=repr)
    return result


def main():
    os.umask(0o077)
    assert not ROOT.exists()
    assert digest(SOURCE_DB) == SOURCE_SHA
    assert os.statvfs(PROFILE).f_bavail * os.statvfs(PROFILE).f_frsize > 3_000_000_000
    network = json.loads(subprocess.check_output(
        ["docker", "network", "inspect", "d1-identity-contact030-254"]))[0]
    assert not network["Containers"]
    for role in ("subject", "observer", "server"):
        state = json.loads(subprocess.check_output(
            ["docker", "inspect", "d1-identity-contact030-" + role]))[0]["State"]
        assert not state["Running"] and state["Pid"] == 0
    match = re.search(r"^\s*NPID:\s*(.*?)\s*$", (PROFILE / "rpcn.yml").read_text(), re.M)
    assert match
    online_name = match.group(1).strip("\"'")
    with sqlite3.connect("file:" + str(SOURCE_DB) + "?mode=ro", uri=True) as source:
        assert source.execute("PRAGMA quick_check").fetchone()[0] == "ok"
        before = logical_snapshot(source)
        account = source.execute("SELECT parent_key_hex,selected_character_id FROM accounts WHERE id=?",
                                 ("generated-destination",)).fetchone()
        assert account == ("400000000abad13f", "generated-destination:titan-light8")
        character = source.execute("SELECT runtime_key_hex,level,light FROM characters WHERE id=?",
                                   (account[1],)).fetchone()
        assert character == ("2000000011f35ec8", 40, 300)
        columns = [row[1] for row in source.execute("PRAGMA table_info(accounts)")]
    account_id_column, display_column = columns.index("id"), columns.index("display_name")
    old_account = next(row for row in before["accounts"] if row[account_id_column] == "generated-destination")
    ROOT.mkdir()
    legs = []
    for phase in ("A", "B", "A2"):
        root = ROOT / phase
        for name in ("server", "evidence/client", "evidence/server", "shots"):
            (root / name).mkdir(parents=True)
        shutil.copytree(PROFILE, root / "client/rpcs3", symlinks=True,
                        ignore=shutil.ignore_patterns("RPCS3.log", "RPCS3.log.gz"))
        database = root / "server/fixture.sqlite"
        shutil.copyfile(SOURCE_DB, database)
        assert digest(database) == SOURCE_SHA
        with sqlite3.connect(database) as target:
            changed = target.execute("UPDATE accounts SET display_name=? WHERE id=?",
                                     (online_name, "generated-destination")).rowcount
            assert changed == 1
            target.commit()
            assert target.execute("SELECT count(*) FROM accounts WHERE display_name=?",
                                  (online_name,)).fetchone()[0] == 1
            after = logical_snapshot(target)
        normalized_accounts = []
        for row in after["accounts"]:
            if row[account_id_column] == "generated-destination":
                row = list(row)
                row[display_column] = old_account[display_column]
                row = tuple(row)
            normalized_accounts.append(row)
        after["accounts"] = sorted(normalized_accounts, key=repr)
        assert after == before, "a DB value other than the private identity alignment changed"
        (root / "server/account-bindings.json").write_text(json.dumps(
            {"172.30.254.21": "generated-destination"}, indent=2) + "\n")
        profile_rows = []
        for path in sorted((root / "client/rpcs3").rglob("*")):
            assert not path.is_symlink(), "unexpected profile symlink"
            if path.is_file():
                original = PROFILE / path.relative_to(root / "client/rpcs3")
                assert digest(path) == digest(original)
                profile_rows.append({"path": str(path.relative_to(root)),
                                     "bytes": path.stat().st_size, "sha256": digest(path)})
        (root / "profile-input-private.json").write_text(json.dumps(profile_rows, indent=2) + "\n")
        legs.append({"phase": phase, "profile_files": len(profile_rows),
                     "profile_bytes": sum(row["bytes"] for row in profile_rows),
                     "DB_sha256": digest(database)})
    assert len({row["DB_sha256"] for row in legs}) == 1
    assert digest(SOURCE_DB) == SOURCE_SHA
    result = {"id": "Crota-availability-profile-stage021", "root": str(ROOT),
              "source_DB_sha256": SOURCE_SHA, "account_key": "400000000abad13f",
              "character_key": "2000000011f35ec8", "row4_profile_matches_private_DB": True,
              "only_DB_alignment": "The generated-destination display name matches leased row4. Every other logical DB value is held; no history/status/progression mutation.",
              "legs": legs, "source_profile_and_DB_untouched": True,
              "containers_created_or_started": False, "emulator_or_control_started": False,
              "cache_policy": "Only this lane's quiescent compiled-cache-A015 may be reused serially. No foreign cache or persistent game state.",
              "private_profile_hashes_names_credentials_exported": False}
    (ROOT / "profile-stage021.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
