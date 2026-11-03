"""Execute the prepared one-shot client entry and always close only owned234."""
from pathlib import Path
import hashlib
import importlib.util
import json
import shutil
import sqlite3
import subprocess
import time

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/nvidia-cold013")
ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/object-timer006")
CLIENT = "d1-visual-semantics-environment-cold013-client-ownerteam002-closed"
SERVER = "d1-visual-semantics-environment-cold013-server"
spec = importlib.util.spec_from_file_location("timer_runtime", Path(__file__).with_name("object-timer-runtime013.py"))
runtime = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runtime)
RUNTIME_ENV = runtime.environment()
CLIENT_EXEC = ["docker", "exec"] + runtime.docker_environment() + [CLIENT]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def command(argv, label, timeout):
    before = time.time()
    completed = subprocess.run(argv, capture_output=True, text=True, timeout=timeout, env=RUNTIME_ENV)
    row = dict(command=argv, started=before, ended=time.time(), exit_code=completed.returncode,
               stdout=completed.stdout, stderr=completed.stderr)
    with (ROOT / "setup" / (label + ".json")).open("x") as output:
        json.dump(row, output, indent=2)
        output.write("\n")
    return row


assert sha(BASE / "bin/d1-v2-server-object-timer010") == "c66129725c2072a41885626e6e7912f3f17795429596dfecbc32602a9e0a1595"
assert json.loads((ROOT / "setup/http-bootstrap014.json").read_text())["passed"] is True
assert sha(ROOT / "setup/object-timer-entry013.py") == json.loads((ROOT / "setup/entrypoint-preflight013b.json").read_text())["source_sha256"]
assert not (ROOT / "entry-result013.json").exists()
closure = dict(started=time.time(), owner="environment isolated234/RPCN3", no_other_namespace_controls=True)
preserve = False
try:
    closure["entry"] = command(CLIENT_EXEC + ["python3", "/run/evidence/object-timer006/setup/object-timer-entry013.py", "run"], "actual-entry-command013", 340)
    outcome = ROOT / "entry-result013.json"
    if closure["entry"]["exit_code"] != 0 and outcome.exists():
        result = json.loads(outcome.read_text())
        if runtime.preservation_candidate(result):
            closure["preservation_recheck"] = command(CLIENT_EXEC + ["python3",
                "/run/evidence/object-timer006/setup/object-timer-runtime013.py",
                "/run/evidence/object-timer006/entry-result013.json"], "preservation-recheck013", 12)
            preserve = closure["preservation_recheck"]["exit_code"] == 0
finally:
    if preserve:
        closure.update(ended=time.time(), preserved_healthy_owned_native=True, closed=False,
                       lease_released=False,
                       reason=result.get("classification", result.get("status")) + "; same native rechecked")
        with (ROOT / "closure013.json").open("x") as f:
            json.dump(closure, f, indent=2)
            f.write("\n")
        print(json.dumps(dict(closed=False, preserved=True, lease_released=False,
                              closure=str(ROOT / "closure013.json"))))
        raise SystemExit(0)
    for label, argv, timeout in (
        ("native-stop013", CLIENT_EXEC + ["python3", "/run/tools/rpcs3ctl.py", "stop"], 30),
        ("native-status013", CLIENT_EXEC + ["python3", "/run/tools/rpcs3ctl.py", "status"], 12),
        ("server-stop013", ["docker", "stop", "-t", "10", SERVER], 20),
        ("client-stop013", ["docker", "stop", "-t", "5", CLIENT], 15)):
        try:
            closure[label] = command(argv, label, timeout)
        except Exception as error:
            closure[label] = dict(error_type=type(error).__name__, error=str(error))
    closure["stopped"] = {}
    for name in (CLIENT, SERVER):
        state = json.loads(subprocess.check_output(["docker", "inspect", name, "--format", "{{json .State}}"], text=True, env=RUNTIME_ENV))
        closure["stopped"][name] = dict(status=state["Status"], pid=state["Pid"], running=state["Running"])
    closed = all(not state["running"] and state["pid"] == 0 for state in closure["stopped"].values())
    if closed:
        request = BASE / "server/object-timer-request.json"
        if request.exists():
            row = json.loads(request.read_text())
            if row.get("case_id", "").startswith("ENV-OBJECT-TIMER006-"):
                shutil.copyfile(request, ROOT / "setup/final-request-disabled014.json")
                request.unlink()
            else:
                closure["foreign_control_preserved"] = str(request)
        for filename in ("start-game.sh", "start-server.sh"):
            path = BASE / filename
            if path.exists() and sha(path) == sha(ROOT / "setup" / filename.replace(".sh", "014.sh")):
                path.unlink()
        config = BASE / "client/rpcs3/config.yml"
        if sha(config) == "6d1e99c504eab697151ee9dde1b19778f76a2857cc81b16d707932d6217d1aca":
            shutil.copyfile(ROOT / "setup/original-config.yml", config)
        prepare = BASE / "prepare-client.sh"
        expected = json.loads((ROOT / "setup/staging009.json").read_text())["patched_prepare_sha256"]
        if sha(prepare) == expected:
            shutil.copyfile(ROOT / "setup/original-prepare-client.sh", prepare)
        closure["config_restored"] = sha(config) == "a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc"
        closure["prepare_restored"] = sha(prepare) == sha(ROOT / "setup/original-prepare-client.sh")
        closure["rpcn_held"] = sha(BASE / "client/rpcs3/rpcn.yml") == "d3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51"
        closure["launchers_absent"] = all(not (BASE / p).exists() for p in ("start-game.sh", "start-server.sh"))
        source = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/server/server.sqlite")
        closure["source_380c_held"] = sha(source) == "380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab"
        with sqlite3.connect("file:" + str(BASE / "server/object-timer014.sqlite") + "?mode=ro", uri=True) as c:
            closure["db_integrity"] = c.execute("pragma integrity_check").fetchone()[0]
            closure["db_fk_errors"] = len(c.execute("pragma foreign_key_check").fetchall())
    closure["ended"] = time.time()
    with (ROOT / "closure013.json").open("x") as f:
        json.dump(closure, f, indent=2)
        f.write("\n")
    print(json.dumps(dict(closed=closed, closure=str(ROOT / "closure013.json"))))
