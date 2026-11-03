"""Stage only owned stopped234, reusing its reviewed image/profile/launchers."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/nvidia-cold013")
PARENT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/trial-001")
ROOT = PARENT / "object-timer006"
BUILD = PARENT / "object-timer-build006"
PREFLIGHT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/object-timer009-preflight")
CLIENT = "d1-visual-semantics-environment-cold013-client-ownerteam002-closed"
SERVER = "d1-visual-semantics-environment-cold013-server"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(path, value):
    with path.open("x") as f:
        json.dump(value, f, indent=2)
        f.write("\n")


assert not ROOT.exists()
states = {}
for name in (CLIENT, SERVER):
    d = json.loads(subprocess.check_output(["docker", "inspect", name], text=True))[0]
    assert not d["State"]["Running"] and d["State"]["Pid"] == 0
    assert d["Image"] == "sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328"
    states[name] = d
assert "CAP_SYS_PTRACE" in states[CLIENT]["HostConfig"]["CapAdd"]
assert states[CLIENT]["HostConfig"]["IpcMode"] == "private"
assert states[CLIENT]["HostConfig"]["ShmSize"] == 2147483648
assert states[CLIENT]["NetworkSettings"]["Networks"]["d1-visual-semantics-environment-cold013"]["IPAMConfig"]["IPv4Address"] == "172.30.234.20"
assert shutil.disk_usage(BASE).free > 3 * 1024**3
for path in ("start-game.sh", "start-server.sh", "server/object-timer-request.json"):
    assert not (BASE / path).exists(), path
assert not list((BASE / "server").glob("environment*.json"))
config = BASE / "client/rpcs3/config.yml"
assert sha(config) == "a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc"
assert sha(BASE / "client/rpcs3/rpcn.yml") == "d3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51"
assert sha(BASE / "bin/rpcn34/rpcs3") == "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
fixture = BUILD / "checkpoint5-fixture009.sqlite"
assert sha(fixture) == "a4c132d1f87a704f41dce9bc73a1f2c9c9f729ab74ee2db5437263276716d04e"
binary = BUILD / "d1-v2-server-object-timer009"
assert sha(binary) == "4db12baef9ba7375810146bf684684523c52a9a04dc279fb72b0670cc8e8c7e0"
image_proof = json.loads((PREFLIGHT / "evidence/setup/actual-image-preflight009.json").read_text())
assert image_proof["status"] == "offline exact Python/import/recorder chain passed"
for name, expected in image_proof["source_sha256"].items():
    assert sha(PREFLIGHT / "capsule" / name) == expected
for name in ("setup", "client", "server", "native", "display"):
    (ROOT / name).mkdir(parents=True, exist_ok=False)
    (ROOT / name).chmod(0o777)
for name, d in states.items():
    save(ROOT / "setup" / (name + "-inspect-before.json"), d)
shutil.copyfile(config, ROOT / "setup/original-config.yml")
text = config.read_text()
assert text.count("Adapter: AMD Radeon Graphics (RADV GFX1201)") == 1
config.write_text(text.replace("Adapter: AMD Radeon Graphics (RADV GFX1201)", "Adapter: NVIDIA GeForce RTX 2060 SUPER"))
assert sha(config) == "6d1e99c504eab697151ee9dde1b19778f76a2857cc81b16d707932d6217d1aca"
db = BASE / "server/object-timer006.sqlite"
assert not db.exists()
shutil.copyfile(fixture, db)
db.chmod(0o666)
deployed = BASE / "bin/d1-v2-server-object-timer009"
assert not deployed.exists()
shutil.copyfile(binary, deployed)
deployed.chmod(0o755)
assert sha(deployed) == sha(binary) and sha(db) == sha(fixture)
with sqlite3.connect("file:" + str(db) + "?mode=ro&immutable=1", uri=True) as c:
    assert c.execute("pragma integrity_check").fetchone()[0] == "ok"
    assert not c.execute("pragma foreign_key_check").fetchall()
    assert c.execute("select id,parent_key_hex,selected_character_id,display_name from accounts").fetchall() == [("local-account", "4000000007bad13f", "titan-light8", "RPCS3_vzMFq3fIFZ")]
    assert c.execute("select ordinal from activity_checkpoints where activity='crotas-end' and character_id='titan-light8'").fetchone()[0] == 5
client_prepare = BASE / "prepare-client.sh"
shutil.copyfile(client_prepare, ROOT / "setup/original-prepare-client.sh")
prepared = client_prepare.read_text().replace("personal-respawn-cold013-host/display", "object-timer006/display")
assert prepared != client_prepare.read_text()
client_prepare.write_text(prepared)
game = (BASE / "setup/completed-013-start-game.sh").read_text().replace("personal-respawn-cold013-A2", "object-timer006")
server = (BASE / "setup/completed-013-start-server.sh").read_text()
for before, after in (("personal-respawn-cold013-A2", "object-timer006"),
                      ("cold013-A2.sqlite", "object-timer006.sqlite"),
                      ("d1-v2-server-environment-personal-respawn012", "d1-v2-server-object-timer009")):
    server = server.replace(before, after)
server = server.replace("test ! -e /run/server/environment-probe-request.json", "test ! -e /run/server/object-timer-request.json")
server = server.rstrip() + " > /run/evidence/object-timer006/server/stdout.log 2>&1\n"
for name, text in (("start-game.sh", game), ("start-server.sh", server)):
    with (BASE / name).open("x") as f:
        f.write(text)
    subprocess.run(["bash", "-n", str(BASE / name)], check=True)
    shutil.copyfile(BASE / name, ROOT / "setup" / name)
for p in (PREFLIGHT / "capsule").iterdir():
    if p.is_file():
        shutil.copyfile(p, ROOT / "setup" / p.name)
for p in (PREFLIGHT / "evidence/setup").iterdir():
    if p.is_file():
        shutil.copyfile(p, ROOT / "setup" / p.name)
save(ROOT / "setup/staging009.json", dict(status="stopped own234 ready; no native/server started",
     time=time.time(), client=CLIENT, server=SERVER, fixture_sha256=sha(fixture), DB_sha256=sha(db),
     binary_sha256=sha(deployed), config_before_sha256=sha(ROOT / "setup/original-config.yml"),
     config_nvidia_sha256=sha(config), original_prepare_sha256=sha(ROOT / "setup/original-prepare-client.sh"),
     patched_prepare_sha256=sha(client_prepare), free_bytes=shutil.disk_usage(BASE).free,
     source_fixture_audit=str(BUILD / "checkpoint5-fixture-audit009.json"),
     setup_limit="Typed synthetic checkpoint5 including derived checkpoint history/unlocks, name-only existing fixture, no earned progression or reward claim. Exact fresh Current32/waiting/native receiver still gates treatment."))
print(json.dumps(dict(root=str(ROOT), client=CLIENT, status="staged; native/server stopped")))
