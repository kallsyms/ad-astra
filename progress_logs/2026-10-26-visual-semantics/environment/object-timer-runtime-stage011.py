"""Prepare the no-field-used retry while both owned234 containers are stopped."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/nvidia-cold013")
ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/object-timer006")
BUNDLE = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/object-timer-runtime011-offline")
IMAGE = "sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(path, value):
    with path.open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


for name in ("d1-visual-semantics-environment-cold013-client-ownerteam002-closed",
             "d1-visual-semantics-environment-cold013-server"):
    state = json.loads(subprocess.check_output(["docker", "inspect", name], text=True))[0]
    assert not state["State"]["Running"] and state["State"]["Pid"] == 0
    assert state["Image"] == IMAGE
summary = json.loads((ROOT / "setup/entry012-nofield-summary.json").read_text())
assert summary["field_block_started"] is False and summary["private_request_count"] == 0
assert all(summary["absence"].values())
assert not (BASE / "server/object-timer-request.json").exists()
for name in ("entry-result011.json", "closure011.json", "requests", "native-binding.json",
             "native-samples.jsonl", "commands.jsonl", "server/probe-receipts.jsonl",
             "client/normal-original.mkv", "client/ffmpeg.log", "setup/recording-process.json"):
    assert not (ROOT / name).exists(), name
assert not list((ROOT / "native011").iterdir())
assert sha(BASE / "bin/d1-v2-server-object-timer009") == "4db12baef9ba7375810146bf684684523c52a9a04dc279fb72b0670cc8e8c7e0"
assert sha(BASE / "client/rpcs3/config.yml") == "a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc"
assert sha(BASE / "client/rpcs3/rpcn.yml") == "d3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51"
assert sha(BASE / "prepare-client.sh") == sha(ROOT / "setup/original-prepare-client.sh")
source = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/server/server.sqlite")
assert sha(source) == "380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab"
proof = json.loads((ROOT / "setup/runtime-preflight011.json").read_text())
assert proof["exit_code"] == 0 and "Ran 8 tests" in proof["stderr"]
for name, expected in proof["files"].items():
    path = BUNDLE / name
    assert sha(path) == expected
    with (ROOT / "setup" / name).open("xb") as output:
        output.write(path.read_bytes())

command = ["docker", "run", "--rm", "--name", "d1-visual-semantics-environment-timer-entry011-offline",
           "--cpus", "1", "--network", "none",
           "--mount", "type=bind,src=" + str(ROOT) + ",dst=/run/evidence/object-timer006",
           "--mount", "type=bind,src=/tmp/d1-visual-semantics-20261026/source/tools,dst=/run/tools,readonly",
           "--mount", "type=bind,src=" + str(BASE / "client/rpcs3/RPCS3.log") + ",dst=/run/client/rpcs3/RPCS3.log,readonly",
           "--entrypoint", "python3", IMAGE, "/run/evidence/object-timer006/setup/object-timer-entry011.py", "preflight"]
started = time.time()
checked = subprocess.run(command, capture_output=True, text=True, timeout=30)
save(ROOT / "setup/entrypoint-preflight011.json", dict(start=started, end=time.time(), argv=command,
     exit_code=checked.returncode, stdout=checked.stdout, stderr=checked.stderr,
     source_sha256=sha(ROOT / "setup/object-timer-entry011.py"),
     environment_sha256=sha(ROOT / "setup/object-timer-runtime-environment011.json"),
     caller_tests_sha256=sha(ROOT / "setup/runtime-preflight011.json")))
assert checked.returncode == 0, checked.stderr

database = BASE / "server/object-timer006.sqlite"
target = BASE / "server/object-timer011.sqlite"
wal = database.with_name(database.name + "-wal")
assert not wal.exists() or wal.stat().st_size == 0
assert not target.exists()
shutil.copyfile(database, target)
target.chmod(0o666)
assert sha(target) == sha(database)
with sqlite3.connect("file:" + str(target) + "?mode=ro&immutable=1", uri=True) as connection:
    assert connection.execute("pragma integrity_check").fetchone()[0] == "ok"
    assert not connection.execute("pragma foreign_key_check").fetchall()
    assert connection.execute("select ordinal from activity_checkpoints where character_id='titan-light8' and activity='crotas-end'").fetchone()[0] == 5

game = (ROOT / "setup/start-game.sh").read_text()
server = (ROOT / "setup/start-server.sh").read_text()
server = server.replace("object-timer006.sqlite", "object-timer011.sqlite")
server = server.replace("traces-run-001", "traces-run-002").replace("server/stdout.log", "server/stdout011.log")
assert not (ROOT / "server/traces-run-002").exists()
for filename, contents in (("start-game.sh", game), ("start-server.sh", server)):
    with (BASE / filename).open("x") as output:
        output.write(contents)
    subprocess.run(["bash", "-n", str(BASE / filename)], check=True)
    with (ROOT / "setup" / filename.replace(".sh", "011.sh")).open("x") as output:
        output.write(contents)
config = BASE / "client/rpcs3/config.yml"
original = config.read_text()
assert original.count("Adapter: AMD Radeon Graphics (RADV GFX1201)") == 1
config.write_text(original.replace("Adapter: AMD Radeon Graphics (RADV GFX1201)", "Adapter: NVIDIA GeForce RTX 2060 SUPER"))
assert sha(config) == "6d1e99c504eab697151ee9dde1b19778f76a2857cc81b16d707932d6217d1aca"
prepare = BASE / "prepare-client.sh"
original_prepare = prepare.read_text()
prepared = original_prepare.replace("personal-respawn-cold013-host/display", "object-timer006/display")
assert prepared != original_prepare
prepare.write_text(prepared)
assert sha(prepare) == json.loads((ROOT / "setup/staging009.json").read_text())["patched_prepare_sha256"]
save(ROOT / "setup/staging011.json", dict(time=time.time(), status="prepared; owned234 native/server stopped; queued after equipment",
     database=str(target), database_sha256=sha(target), exact_closed_source_db_sha256=sha(database),
     source_380c_held=sha(source), server_binary_held=sha(BASE / "bin/d1-v2-server-object-timer009"),
     config_sha256=sha(config), rpcn_held=sha(BASE / "client/rpcs3/rpcn.yml"),
     entry_sha256=sha(ROOT / "setup/object-timer-entry011.py"), host_sha256=sha(ROOT / "setup/object-timer-host-run011.py"),
     runtime_sha256=sha(ROOT / "setup/object-timer-runtime011.py"),
     environment_sha256=sha(ROOT / "setup/object-timer-runtime-environment011.json"),
     caller_tests_passed=8, existing_native_evidence_preserved=True, fresh_native_output="native011",
     private_field_request_count=0, no_earned_progression_claim=True,
     remaining="Explicit equipment GPU handback; fresh owned234 client with explicit actual NVIDIA device bindings; actual Vulkan/LLVM/clock/input requalification and ordinary Crota launch. Same fixed block009 and server009; no new field/source variant."))
print(json.dumps(dict(staged=True, native_started=False, server_started=False, source_sha256=sha(target))))
