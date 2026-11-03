#!/usr/bin/env python3
"""One unused Steppes beacon: same-true control, Available false, full restore."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "probe/patrol-available004"
HOST = Path("/home/nickgregory/d1-visual-semantics-20261026/actors")
CLIENT = "d1-visual-semantics-actors-20261026-client"
SERVER = "d1-visual-semantics-actors-20261026-server"
BINARY = "937112b0c5f59f23b5abe56d7dd27ccbe14504ab428b592f33da2d237c5c557f"
IDENTITY_KEYS = ("session_id", "catalog", "activity", "generation", "occurrence", "epoch", "current", "character_key")
DOCKER = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
          "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
          "-e", "PYTHONPATH=/run/evidence/tools:/run/tools", CLIENT]
CONTROL = DOCKER + ["python3", "/run/tools/rpcs3ctl.py"]
PLAYER_READ = """import json
from rpcs3_assist_probe import player_snapshot,process_identity
from rpcs3_transition_state import verify_peer
from rpcs3_interaction_target import UUID
from rpcs3ctl import PineClient
c=PineClient(28012)
identity=process_identity()
verify_peer(28012,identity[0])
assert c.query_string('uuid')==UUID
world=c.read('read32',0x01abc8ac)
before=c.read('read32',world+0x90) if world else None
player,guardian=player_snapshot(c)
after=c.read('read32',world+0x90) if world else None
verify_peer(28012,identity[0])
print(json.dumps(dict(process=identity,process_after=process_identity(),
 current_before=before,current_after=after,player=player,guardian=guardian)))
"""


def setup_stable(before, after, reference):
    # Setup motion may settle. Lifetime/current changes are never retryable.
    for value in (before, after):
        for key in ("process", "process_after", "guardian", "current_before", "current_after"):
            if value[key] != reference[key]:
                raise RuntimeError("setup ownership/current changed: " + key)
    return all(before["player"][key] == after["player"][key]
               for key in ("address", "position", "angles", "quaternion"))


def execute(session, request, guard, measure, settle, record_cleanup):
    first = request("A", "capture", None)
    original = copy.deepcopy(first["baseline"])
    expected = copy.deepcopy(original)
    identity = {key: first[key] for key in IDENTITY_KEYS}
    if identity["session_id"] != session or identity["catalog"] != "patrol" or identity["current"]["Index"] != 56:
        raise RuntimeError("wrong primary patrol admission")
    arguments = original["arguments"]
    if (not original["enabled"] or original["generation"] <= 0 or len(arguments) != 3
            or arguments[0]["filter"]["field0"] != 2 or arguments[0]["filter"].get("reference") is not None
            or arguments[1]["patrol"]["Available"] is not True
            or arguments[2]["fields"]["field6"] != 1 or arguments[2]["fields"]["field8"] != 1):
        raise RuntimeError("unused authored offer baseline is absent")
    in_flight = False

    def check_current(phase):
        guard(phase)
        observed = request(phase, "capture", None)
        if observed["baseline"] != expected or any(observed[key] != value for key, value in identity.items()):
            raise RuntimeError("binding or unrelated authority changed before " + phase)

    try:
        measure("A-positive")
        for phase, action, value in (("N-true", "publish", True), ("B-false", "publish", False),
                                     ("C-restored", "restore", True)):
            check_current(phase + "-before")
            wanted = copy.deepcopy(original)
            wanted["arguments"][1]["patrol"]["Available"] = value
            in_flight = True
            written = request(phase, action, value)
            if (written["before"] != expected or written["committed"] != wanted
                    or any(written[key] != current for key, current in identity.items())):
                raise RuntimeError("unexpected actual writer result")
            in_flight = False
            expected = wanted
            settle(.35)
            measure(phase)
        return dict(restored_authority=expected, no_square_sent=True)
    finally:
        cleanup = dict(required=expected != original, publication_uncertain=in_flight, wrote=False)
        if expected != original and not in_flight:
            try:
                check_current("cleanup-before")
                in_flight = True
                written = request("cleanup", "restore", True)
                if written["before"] != expected or written["committed"] != original:
                    raise RuntimeError("unexpected cleanup writer result")
                in_flight = False
                cleanup["wrote"] = True
                settle(.35)
                measure("cleanup-restored")
            except Exception as error:
                cleanup["error"] = repr(error)
                cleanup["publication_uncertain"] = in_flight
        record_cleanup(cleanup)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    qualification = json.loads((OUT / "positive-qualification.json").read_text())
    image = ROOT / qualification["image"]
    if not qualification["prompt_confirmed"] or hashlib.sha256(image.read_bytes()).hexdigest() != qualification["image_sha256"]:
        raise RuntimeError("qualified original positive prompt required")
    expected_player = qualification["native"]
    case = OUT / "case001"
    case.mkdir(exist_ok=False)
    common = dict(scope="activity", domain="object", expected_session_id=args.session,
                  catalog="patrol", registry=0x639C0B08, family=4,
                  sensor_name="patrol_terminal_1._terminal")

    def request(phase, action, value):
        item = dict(common, case_id="PAV004-" + phase + "-" + action, action=action,
                    baseline_id="PAV004-A" if action != "capture" else "PAV004-" + phase)
        if action == "publish":
            item.update(field="/arguments/1/patrol/Available", value=value)
        path = case / (item["case_id"] + ".json")
        with path.open("x") as out:
            result = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
                                    input=json.dumps(item), text=True, stdout=out, stderr=subprocess.PIPE, timeout=26)
        if result.returncode:
            raise RuntimeError("publication refused/uncertain; no retry: " + result.stderr)
        receipt = json.loads(path.read_text())
        if receipt["binary_sha256"] != BINARY or receipt["status"] not in ("written", "observed"):
            raise RuntimeError("wrong binary or unsuccessful receipt")
        return receipt["result"]

    def guard(phase):
        observed = subprocess.run(DOCKER + ["python3", "-c", PLAYER_READ], capture_output=True, text=True, timeout=10)
        sample = dict(time=time.time(), phase=phase, code=observed.returncode,
                      stdout=observed.stdout, stderr=observed.stderr)
        if observed.returncode == 0:
            sample["native"] = json.loads(observed.stdout)
        with (case / "native-brackets.jsonl").open("a") as out:
            out.write(json.dumps(sample) + "\n")
            out.flush()
        if observed.returncode:
            raise RuntimeError("owned player read refused; raw observation retained")
        native = sample["native"]
        for key in ("process", "process_after", "guardian", "current_before", "current_after"):
            if native[key] != expected_player[key]:
                raise RuntimeError("owned lifetime/current changed: " + key)
        for key in ("address", "position", "angles", "quaternion"):
            if native["player"][key] != expected_player["player"][key]:
                raise RuntimeError("measured pose changed: " + key)

    def measure(phase):
        directory = case / phase
        directory.mkdir()
        for index in range(2):
            guard(phase + f"-{index}-before")
            path = directory / f"{index:02d}.png"
            began = time.time()
            subprocess.run(CONTROL + ["screenshot", "/run/evidence/" + str(path.relative_to(ROOT)), "--full-screen"],
                           check=True, stdout=subprocess.DEVNULL, timeout=8)
            ended = time.time()
            guard(phase + f"-{index}-after")
            with (directory / "images.jsonl").open("a") as out:
                out.write(json.dumps(dict(image=str(path.relative_to(ROOT)), started=began, finished=ended,
                                          sha256=hashlib.sha256(path.read_bytes()).hexdigest())) + "\n")
            if index == 0:
                time.sleep(.7)

    def cleanup_record(value):
        (case / "authority-cleanup.json").write_text(json.dumps(value, indent=2) + "\n")

    status = dict(status="starting", session=args.session)
    try:
        subprocess.run([sys.executable, str(ROOT / "tools/record_local_docker.py"), "start", "--metadata",
                        str(OUT / "recording001.json"), "--host", "a3950x", "--container", CLIENT], check=True)
        # The earlier route image is setup provenance. Establish the measured
        # view only after recording starts; keep every short readiness sample.
        admission = json.loads((OUT / "admission.json").read_text())
        target_key = "639c0b08:4:1"
        setup_index = 0
        while True:
            def read_setup(label):
                observed = subprocess.run(DOCKER + ["python3", "-c", PLAYER_READ], capture_output=True, text=True, timeout=10)
                sample = dict(time=time.time(), label=label, code=observed.returncode,
                              stdout=observed.stdout, stderr=observed.stderr)
                with (case / "setup-observations.jsonl").open("a") as out:
                    out.write(json.dumps(sample) + "\n")
                if observed.returncode:
                    raise RuntimeError("setup player read refused; raw observation retained")
                return json.loads(observed.stdout)

            source_before = request(f"setup-{setup_index}-before", "inspect", None)
            before = read_setup(f"{setup_index}-before")
            path = case / f"fresh-positive-{setup_index:02d}.png"
            subprocess.run(CONTROL + ["screenshot", "/run/evidence/" + str(path.relative_to(ROOT)), "--full-screen"],
                           check=True, stdout=subprocess.DEVNULL, timeout=8)
            after = read_setup(f"{setup_index}-after")
            source_after = request(f"setup-{setup_index}-after", "inspect", None)
            final = read_setup(f"{setup_index}-final")
            for source in (source_before, source_after):
                if (any(source[key] != admission[key] for key in IDENTITY_KEYS)
                        or source["states"][target_key] != admission["states"][target_key]):
                    raise RuntimeError("setup source/current/terminal changed")
            first_stable = setup_stable(before, after, qualification["native"])
            final_stable = setup_stable(after, final, qualification["native"])
            stable = first_stable and final_stable
            with (case / "setup-readiness.jsonl").open("a") as out:
                out.write(json.dumps(dict(time=time.time(), index=setup_index, before=before, after=after, final=final,
                                          stable=stable, image=str(path.relative_to(ROOT)))) + "\n")
            print(json.dumps(dict(stage="visual-review", image=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                                  stable=stable, instruction="Supervisor directly views this original. Enter positive or retry after ordinary setup recovery; no semantic publication yet.")), flush=True)
            answer = input().strip()
            with (case / "visual-review.jsonl").open("a") as out:
                out.write(json.dumps(dict(time=time.time(), index=setup_index, answer=answer,
                                          image=str(path.relative_to(ROOT)))) + "\n")
            if stable and answer == "positive":
                current_source = request(f"setup-{setup_index}-reviewed", "inspect", None)
                current = read_setup(f"{setup_index}-reviewed")
                if (any(current_source[key] != admission[key] for key in IDENTITY_KEYS)
                        or current_source["states"][target_key] != admission["states"][target_key]):
                    raise RuntimeError("reviewed source/current/terminal changed")
                if setup_stable(final, current, qualification["native"]):
                    expected_player = current
                    (case / "measured-baseline.json").write_text(json.dumps(dict(native=current, source=current_source,
                        positive_image=str(path.relative_to(ROOT)), visual_review="Direct readable Get Mission confirmation"), indent=2) + "\n")
                    break
            setup_index += 1
            time.sleep(.15)
        status.update(execute(args.session, request, guard, measure, time.sleep, cleanup_record), status="completed")
        (case / "completed.json").write_text(json.dumps(status, indent=2) + "\n")
    except BaseException as error:
        status.update(status="failed", error=repr(error))
        (case / "failure.json").write_text(json.dumps(status, indent=2) + "\n")
        raise
    finally:
        codes = []
        for command in (CONTROL + ["stop"], ["docker", "stop", SERVER],
                        [sys.executable, str(ROOT / "tools/record_local_docker.py"), "finish", "--metadata",
                         str(OUT / "recording001.json"), "--output", str(ROOT / "client/patrol-available004-original.mp4")],
                        ["docker", "stop", CLIENT]):
            result = subprocess.run(command, capture_output=True, text=True)
            codes.append(dict(command=command, code=result.returncode, stdout=result.stdout, stderr=result.stderr))
        status["teardown"] = codes
        fixture = json.loads((OUT / "fixture-launcher.json").read_text())
        for name, expected in fixture["launchers"].items():
            path = HOST / name
            assert hashlib.sha256(path.read_bytes()).hexdigest() == expected["after"]
            (OUT / (name + ".closed")).write_bytes(path.read_bytes())
            path.write_bytes((OUT / (name + ".baseline")).read_bytes())
            assert hashlib.sha256(path.read_bytes()).hexdigest() == expected["before"]
        status["baseline_DB_sha256"] = hashlib.sha256((HOST / "server/server.sqlite").read_bytes()).hexdigest()
        assert status["baseline_DB_sha256"] == "380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab"
        (OUT / "automatic-closure.json").write_text(json.dumps(status, indent=2) + "\n")
        print(json.dumps(dict(status=status["status"], teardown_codes=[row["code"] for row in codes])), flush=True)


if __name__ == "__main__":
    main()
