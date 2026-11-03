"""Prepare one stopped owned row3 clone and launchers; does not start processes."""

from pathlib import Path
import hashlib
import json
import shutil
import sqlite3
import subprocess
import time

root = Path("/home/nickgregory/d1-visual-semantics-20261026/environment")
evidence = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/countdown6-002")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


assert not evidence.exists()
evidence.mkdir()
evidence.chmod(0o777)
for name in ("setup", "server", "client"):
    (evidence / name).mkdir()
    (evidence / name).chmod(0o777)
source = root / "server/p08-sequence-001.closed.sqlite"
before = sha(source)
assert before == "0da8f963a9fe91550864d4299ca02343c323946e66ccacaac8ac170e8bdb3c0d"
wal = source.with_name(source.name + "-wal")
assert not wal.exists() or wal.stat().st_size == 0
binary = root / "bin/d1-v2-server-environment-countdown6"
assert sha(binary) == "8c6fbcf2c6dd6385fc22b412cbaad3469b93ef3bb04f93769db7a8de3d2471ae"
server_script, game_script = root / "start-server.sh", root / "start-game.sh"
assert sha(server_script) == "a9ea1686e5b596c39cb818e90cb8ba1d31e22e82cbb0082bf13003dff3d7c10c"
assert sha(game_script) == "7c2f62d8a4a19aba0fea09bdd7b229041a02c339578575b1592920218d44f9cc"
for path in (server_script, game_script):
    shutil.copyfile(path, evidence / "setup" / (path.name + ".original"))
profile = root / "client/rpcs3"
profiles = {name: sha(profile / name) for name in ("config.yml", "rpcn.yml")}
assert profiles == {
    "config.yml": "a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc",
    "rpcn.yml": "d3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51",
}
db = root / "server/countdown6-002.sqlite"
assert not db.exists()
a = sqlite3.connect("file:" + str(source) + "?mode=ro", uri=True)
b = sqlite3.connect(db)
a.backup(b)


def schema(connection):
    return list(connection.execute("SELECT type,name,tbl_name,sql FROM sqlite_schema ORDER BY type,name"))


assert schema(a) == schema(b)
tables = [row[0] for row in a.execute("SELECT name FROM sqlite_schema WHERE type='table' ORDER BY name")]
for table in tables:
    quoted = '"' + table.replace('"', '""') + '"'
    expected, copied = list(a.execute("SELECT * FROM " + quoted)), list(b.execute("SELECT * FROM " + quoted))
    assert sorted(expected, key=repr) == sorted(copied, key=repr), table
assert b.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
assert list(b.execute("PRAGMA foreign_key_check")) == []
a.close()
b.close()
db.chmod(0o666)
assert sha(source) == before
archived = []
for name in ("environment-probe-request.json", "environment-world-time.json", "environment-cold-clock.json"):
    path = root / "server" / name
    if path.exists():
        target = path.with_name(name + ".disabled-countdown6-002")
        assert not target.exists()
        archived.append(dict(path=str(path), sha256=sha(path), archived=str(target)))
        path.rename(target)
journal = evidence.parent / "environment-live-v3/server/probe-receipts.jsonl"
prefix = journal.read_bytes()
(evidence / "server/journal-prefix.jsonl").write_bytes(prefix)
server = (root / "lifetime-phase-start-server-002.sh").read_text()
server = server.replace("lifetime-phase-002", "countdown6-002").replace(
    "d1-v2-server-environment-phase-only", "d1-v2-server-environment-countdown6")
launcher = root / "countdown6-start-server-002.sh"
assert not launcher.exists()
launcher.write_text(server)
launcher.chmod(0o755)
game = (root / "lifetime-phase-start-game-002.sh").read_text()
game = game.replace("lifetime-phase-002", "countdown6-002").replace(
    "lifetime-phase-audio-001", "countdown6-audio-002")
launcher_game = root / "countdown6-start-game-002.sh"
assert not launcher_game.exists()
launcher_game.write_text(game)
launcher_game.chmod(0o755)
for path in (launcher, launcher_game):
    subprocess.run(["bash", "-n", str(path)], check=True)
controls = root / "countdown6-controls-004.py"
run = subprocess.run(["python3", str(controls), "offline"], check=True, capture_output=True, text=True)
receipt = dict(status="fresh offline preboot preparation passed; no launch", time=time.time(),
               source_db=str(source), source_sha256=before, db=str(db), db_sha256=sha(db),
               schema_equal=True, all_table_rows_equal=True, tables=len(tables), integrity="ok", foreign_keys=[],
               binary_sha256=sha(binary), profile_hashes=profiles, journal_prefix_bytes=len(prefix),
               journal_prefix_sha256=hashlib.sha256(prefix).hexdigest(), controls_sha256=sha(controls),
               controls_offline=json.loads(run.stdout), server_launcher_sha256=sha(launcher),
               client_launcher_sha256=sha(launcher_game), original_launchers_unchanged=True, archived_requests=archived)
with (evidence / "setup/preparation.json").open("x") as file:
    json.dump(receipt, file, indent=2)
    file.write("\n")
print(json.dumps(receipt))
