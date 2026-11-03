#!/usr/bin/env python3
"""One fixed-operation Lair reference contrast and original-filter cleanup."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time
import traceback


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "probe/player-reference001"
HOST = Path("/home/nickgregory/d1-visual-semantics-20261026/actors")
CLIENT = "d1-visual-semantics-actors-20261026-client"
SERVER = "d1-visual-semantics-actors-20261026-server"
BINARY = "d2d254a001de17e784608ae2d4fe07727cd2349f672731a5da0a2e573b92be92"
TOKEN = 0x1C450A3D
NULL = dict(Registry=0x811C9DC5, Family=-1, Index=-1)
OWNED = dict(Registry=0x4786C0E0, Family=12, Index=5)
IDENTITY = ("session_id", "catalog", "activity", "generation", "occurrence", "epoch", "current", "character_key")


def execute(session, request, guard, measure, await_native, qualify_setup, record_cleanup, operation_trial=False, hash_trial=False):
    captured = request("capture-original", "capture")
    baseline = copy.deepcopy(captured["baseline"])
    identity = {key: captured[key] for key in IDENTITY}
    if (identity["session_id"] != session or identity["catalog"] != "devils-lair"
            or identity["current"]["Index"] != 152 or not baseline["original"]):
        raise RuntimeError("wrong exact original Lair filter admission")
    original = copy.deepcopy(baseline["filter"])
    if original != dict(Predicates=[dict(Unknown00=0, Hash=TOKEN)]):
        raise RuntimeError("authored singleton Hash predicate changed")
    expected = copy.deepcopy(original)
    setup_written, uncertain, restored = False, False, False

    def held(result):
        if any(result[key] != value for key, value in identity.items()):
            raise RuntimeError("actual admission/current/character changed")
        if any(result["before"][key] != baseline[key] for key in ("retained", "effective", "console")):
            raise RuntimeError("held complete player or console authority changed")
        if result["before"]["filter"] != expected:
            raise RuntimeError("actual before-filter differs from the last known committed state")

    try:
        guard("original", False)
        measure("Q-original", "original", False)
        if hash_trial:
            qualify_setup()
            legs = [("A-authored-control", True, "original"), ("B-zero-hash", False, "zero"),
                    ("C-authored-restored", True, "original")]
            prior_stage = "original"
        else:
            uncertain = True
            setup = request("setup-owned-include" if operation_trial else "setup-null-exclude", "setup")
            uncertain = False
            setup_written = True
            held(setup)
            wanted = copy.deepcopy(original)
            wanted["Predicates"].append(dict(Operation=0 if operation_trial else 1,
                                           Player=copy.deepcopy(OWNED if operation_trial else NULL)))
            if setup["committed"] != wanted:
                raise RuntimeError("diagnostic setup changed more than its disclosed predicate")
            expected, setup_written = wanted, True
            await_native("setup-owned-include" if operation_trial else "setup-null",
                         "include" if operation_trial else "null", False)
            # Setup completes before freezing the measured pose.
            qualify_setup()
            legs = ([("A-include-control", False, "include"), ("B-exclude", True, "exclude"),
                 ("C-include-restored", False, "include")] if operation_trial else
                [("A-null-control", False, "null"), ("B-owned-reference", True, "owned"),
                 ("C-null-restored", False, "null")])
            prior_stage = "include" if operation_trial else "null"
        for label, use_owned, stage in legs:
            guard(prior_stage, True)
            uncertain = True
            result = request(label, "publish", use_owned)
            uncertain = False
            setup_written = True
            held(result)
            wanted = copy.deepcopy(expected)
            if hash_trial:
                wanted["Predicates"][0]["Hash"] = TOKEN if use_owned else 0
            elif operation_trial:
                wanted["Predicates"][1]["Operation"] = int(use_owned)
            else:
                wanted["Predicates"][1]["Player"] = copy.deepcopy(OWNED if use_owned else NULL)
            if result["committed"] != wanted:
                raise RuntimeError("publication changed a field outside the selected Player/Operation/Hash axis")
            expected, prior_stage = wanted, stage
            await_native(label, stage, True)
            measure(label, stage, True)
        return dict(identity=identity, original=original, scaffold=expected,
                    scope="Await original packets/native/images; no automatic visual acceptance.")
    finally:
        cleanup = dict(required=setup_written or uncertain, publication_uncertain=uncertain, wrote=False,
                       native_original_ready=False)
        if setup_written and not uncertain:
            try:
                # Restoration is cleanup, not continuation of a rejected pose.
                # Fresh full ownership/source guards remain mandatory.
                guard(None, False)
                uncertain = True
                result = request("cleanup-authored-original", "restore")
                uncertain = False
                cleanup.update(wrote=True, result=result)
                held(result)
                if result["committed"] != original:
                    raise RuntimeError("full authored filter was not restored")
                restored = True
                cleanup["original_authority_restored"] = True
                await_native("cleanup-original", "original", False)
                cleanup["native_original_ready"] = True
                measure("Z-authored-original", "original", False)
            except BaseException as error:
                cleanup.update(error=repr(error), publication_uncertain=uncertain)
                record_cleanup(cleanup)
                raise
        cleanup["original_restored"] = restored
        record_cleanup(cleanup)


def await_ready(observe, clock, pause, label, stage, measured):
    deadline = clock() + 4
    while True:
        values, ready = observe("await-" + label, stage, measured)
        if ready:
            return values
        if clock() >= deadline:
            raise RuntimeError("known write did not reach coherent expected native state; no resend")
        pause(.15)


def guest(path):
    return "/run/evidence/" + str(path.relative_to(ROOT))


def docker(command):
    return subprocess.run(["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
                           "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e",
                           "PYTHONPATH=/run/evidence/tools:/run/tools", CLIENT] + command,
                          capture_output=True, text=True, timeout=20)


def main(operation_trial=False, hash_trial=False):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    console = json.loads((OUT / "qualified-console.json").read_text())
    tokens = json.loads((OUT / "qualified-tokens.json").read_text())
    oracle = json.loads((OUT / "positive-oracle.json").read_text())
    if (not console["qualified"] or not tokens["qualified"] or oracle["prompt"] != "Deploy Ghost"
            or oracle["session"] != args.session
            or hashlib.sha256((ROOT / oracle["image"]).read_bytes()).hexdigest() != oracle["sha256"]):
        raise RuntimeError("actual same-life authored positive oracle and source bindings required")
    case = OUT / "case001"
    case.mkdir(exist_ok=False)
    common = dict(scope="activity", domain="hash_filter_token" if hash_trial else ("player_filter_reference_operation" if operation_trial else "player_filter_reference"), expected_session_id=args.session,
                  catalog="devils-lair", registry=0x4C63792C, family=33,
                  sensor_name="sp_placement_array._object_filter", baseline_id="HASH001-original" if hash_trial else ("REFOP001-original" if operation_trial else "PREF001-original"))
    identity, held_native, measured_pose = None, None, None
    observation_index = 0
    measured_cache = None

    def request(label, action, use_owned=None):
        nonlocal identity
        item = dict(common, case_id=("HASH001-" if hash_trial else ("REFOP001-" if operation_trial else "PREF001-")) + label, action=action)
        if use_owned is not None:
            item.update(field="/UseAuthoredHash" if hash_trial else ("/ExcludeOwnedPlayer" if operation_trial else "/UseOwnedPlayer"), value=use_owned)
        path = case / (label + "-receipt.json")
        with path.open("x") as output:
            process = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
                                     input=json.dumps(item), text=True, stdout=output,
                                     stderr=subprocess.PIPE, timeout=28)
        if process.returncode:
            raise RuntimeError("publication refused/uncertain; no retry: " + process.stderr)
        receipt = json.loads(path.read_text())
        if receipt["binary_sha256"] != BINARY or receipt["status"] not in ("written", "observed"):
            raise RuntimeError("wrong server or unsuccessful actual receipt")
        result = receipt["result"]
        actual = {key: result[key] for key in IDENTITY}
        if identity is None:
            identity = actual
        if identity != actual or actual["current"]["Index"] != 152:
            raise RuntimeError("actual owned admission/current changed")
        return result

    def observe(label, stage, measured):
        nonlocal observation_index, held_native
        directory = case / f"native-{observation_index:03d}-{label}"
        observation_index += 1
        directory.mkdir(exist_ok=False)
        shared = ["--pid", str(console["pid"]), "--start-ticks", str(console["start_ticks"]),
                  "--guardian", str(console["guardian"])]
        paths = {}
        for domain, script, binding in [("console", "read_lair_filter_reference.py", "qualified-console.json"),
                                         ("tokens", "read_lair_player_tokens.py", "qualified-tokens.json")]:
            path = directory / (domain + ".json")
            command = ["python3", "/run/evidence/tools/" + script] + shared + [
                "--binding", guest(OUT / binding), "--output", guest(path)]
            if domain == "console":
                command += ["--expected-owner", "0x" + console["target"]["entity_handle"],
                            "--component-handle", str(console["component_handle"]), "--reference", "authored", "--required", "1"]
            else:
                command += ["--character", "0x" + identity["character_key"], "--tokens", json.dumps([TOKEN])]
            process = docker(command)
            paths[domain] = path
            if process.returncode:
                raise RuntimeError("native source qualification refused: " + process.stdout + process.stderr)
        path = directory / "filter.json"
        command = ["python3", "/run/evidence/tools/read_lair_player_reference.py"] + shared + [
            "--character", "0x" + identity["character_key"], "--stage",
            ("owned" if stage in ("include", "exclude") else stage or "original"),
            "--console", guest(paths["console"]), "--player", guest(paths["tokens"]),
            "--evidence-root", guest(OUT), "--output", guest(path)]
        if operation_trial:
            command += ["--operation", "1" if stage == "exclude" else "0"]
        if hash_trial:
            command += ["--hash-value", "0" if stage == "zero" else hex(TOKEN)]
        process = docker(command)
        paths["filter"] = path
        values = {key: json.loads(value.read_text()) for key, value in paths.items()}
        # Retain the complete actual tuple before any experimental rejection.
        (directory / "observation.json").write_text(json.dumps(values, indent=2) + "\n")
        if process.returncode or not all(value["qualified"] for value in values.values()):
            raise RuntimeError("native player/reference observation refused")
        c, p, f = values["console"], values["tokens"], values["filter"]
        held = dict(controller=c["controller"], component=c["component_handle"], reference=c["native_filter"],
                    player=p["native"], candidates=f["native"]["player"],
                    selectors=f["native"]["selectors"], referenced_player=f["native"]["reference"])
        if held_native is None:
            held_native = copy.deepcopy(held)
        elif held != held_native:
            raise RuntimeError("held player, source, callback or resolved unit changed")
        if measured:
            for value in (c, p):
                for pose in (value["player"], value["player_after"]):
                    if any(pose[key] != measured_pose[key] for key in ("address", "position", "angles", "quaternion")):
                        raise RuntimeError("fixed measured pose changed; actual tuple retained")
        return values, f["ready"] if stage is not None else not f["native"]["filter"]["pending"]

    def await_native(label, stage, measured):
        return await_ready(observe, time.monotonic, time.sleep, label, stage, measured)

    def guard(stage, measured):
        values, ready = observe("guard", stage, measured)
        if not ready:
            raise RuntimeError("prepublication native state is unready")
        return values

    def measure(label, stage, measured):
        nonlocal measured_cache
        directory = case / label
        directory.mkdir(exist_ok=False)
        before = guard(stage, measured)
        path = directory / "original.png"
        process = docker(["python3", "/run/tools/rpcs3ctl.py", "screenshot", guest(path), "--full-screen"])
        if process.returncode:
            raise RuntimeError("original image capture failed")
        after = guard(stage, measured)
        (directory / "brackets.json").write_text(json.dumps([before, after], indent=2) + "\n")
        if measured:
            cache = after["filter"]["native"]["filter"]
            if measured_cache is None:
                measured_cache = copy.deepcopy(cache)
            elif cache["non_hash_cache_words" if hash_trial else ("non_operation_cache_words" if operation_trial else "non_reference_cache_words")] != measured_cache["non_hash_cache_words" if hash_trial else ("non_operation_cache_words" if operation_trial else "non_reference_cache_words")]:
                raise RuntimeError("a received field outside the selected axis changed")
            if label in ("C-null-restored", "C-include-restored", "C-authored-restored") and cache["cache_words"] != measured_cache["cache_words"]:
                raise RuntimeError("native measured scaffold did not restore exactly")
        return path, after

    def qualify_setup():
        nonlocal measured_pose
        index = 0
        while True:
            label = f"S-authored-setup-{index:02d}" if hash_trial else (f"S-include-setup-{index:02d}" if operation_trial else f"S-null-setup-{index:02d}")
            index += 1
            path, observed = measure(label, "original" if hash_trial else ("include" if operation_trial else "null"), False)
            brackets = json.loads((path.parent / "brackets.json").read_text())
            poses = [value["console"][key] for value in brackets for key in ("player", "player_after")]
            if any(any(pose[key] != poses[0][key] for key in ("address", "position", "angles", "quaternion"))
                   for pose in poses):
                print(json.dumps(dict(stage="setup-view-unsettled", image=str(path))), flush=True)
                continue
            print(json.dumps(dict(stage="review-setup-positive", image=str(path),
                                  sha256=hashlib.sha256(path.read_bytes()).hexdigest())), flush=True)
            review = input().strip()
            if review == "retry":
                continue
            if review != "positive":
                raise RuntimeError("direct setup positive prompt was not confirmed")
            fresh = guard("original" if hash_trial else ("include" if operation_trial else "null"), False)
            first, final = observed["console"]["player"], fresh["console"]["player"]
            if any(first[key] != final[key] for key in ("address", "position", "angles", "quaternion")):
                print(json.dumps(dict(stage="setup-view-changed-recapture")), flush=True)
                continue
            measured_pose = copy.deepcopy(final)
            (case / "measured-baseline.json").write_text(json.dumps(fresh, indent=2) + "\n")
            return

    status = dict(status="failed", session=args.session)
    try:
        result = execute(args.session, request, guard, measure, await_native, qualify_setup,
                         lambda value: (case / "authority-cleanup.json").write_text(json.dumps(value, indent=2) + "\n"),
                         operation_trial=operation_trial, hash_trial=hash_trial)
        status.update(status="completed", result=result)
        (case / "completed.json").write_text(json.dumps(result, indent=2) + "\n")
    except BaseException as error:
        status.update(error=repr(error), time=time.time(), traceback=traceback.format_exc())
        (case / "failure.json").write_text(json.dumps(status, indent=2) + "\n")
        raise
    finally:
        commands = [["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
                     "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT,
                     "python3", "/run/tools/rpcs3ctl.py", "stop"],
                    ["docker", "stop", SERVER],
                    [sys.executable, str(ROOT / "tools/record_local_docker.py"), "finish", "--metadata",
                     str(OUT / "recording001.json"), "--output", str(ROOT / "client" / (OUT.name + "-original.mp4"))],
                    ["docker", "stop", CLIENT]]
        status["teardown"] = []
        for command in commands:
            result = subprocess.run(command, capture_output=True, text=True)
            status["teardown"].append(dict(command=command, code=result.returncode,
                                            stdout=result.stdout, stderr=result.stderr))
        fixture = json.loads((OUT / "fixture-launcher.json").read_text())
        for name, expected in fixture["launchers"].items():
            path = HOST / name
            if hashlib.sha256(path.read_bytes()).hexdigest() != expected["after"]:
                raise RuntimeError("owned launcher changed before restoration: " + name)
            (OUT / (name + ".closed")).write_bytes(path.read_bytes())
            path.write_bytes((OUT / (name + ".baseline")).read_bytes())
            if hashlib.sha256(path.read_bytes()).hexdigest() != expected["before"]:
                raise RuntimeError("owned launcher restoration hash differs")
        status["baseline_DB_sha256"] = hashlib.sha256((HOST / "server/server.sqlite").read_bytes()).hexdigest()
        if status["baseline_DB_sha256"] != "380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab":
            raise RuntimeError("immutable source DB changed")
        (OUT / "automatic-closure.json").write_text(json.dumps(status, indent=2) + "\n")
        print(json.dumps(dict(status=status["status"], teardown_codes=[row["code"] for row in status["teardown"]])), flush=True)


if __name__ == "__main__":
    main()
