#!/usr/bin/env python3
"""Check the three named filter modes on one qualified ordinary console."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "probe/filter-modes001"
CLIENT = "d1-visual-semantics-actors-20261026-client"
BINARY = "503f862fd7da3ac066a1bcf5acdd4693996753c25bec7782ea494eda28e9bc9d"
AUTHORED = dict(key=0x4C63792C, variant=33, index=67)


def execute(session, request, measure, settle):
    captured = request("original", "capture", "FM001-original")
    original = copy.deepcopy(captured["baseline"])
    identity = {key: captured[key] for key in ("session_id", "catalog", "activity", "generation", "occurrence", "epoch", "current", "character_key")}
    if session != identity["session_id"] or identity["catalog"] != "devils-lair" or identity["current"]["Index"] != 152:
        raise RuntimeError("wrong actual mission/source admission")
    filters = [(index, argument["filter"]) for index, argument in enumerate(original["arguments"]) if "filter" in argument]
    index, predicate = filters[0] if len(filters) == 1 else (None, None)
    if (predicate is None or predicate["field0"] != 1 or predicate.get("reference") != AUTHORED
            or predicate["field2"] != 0 or predicate["field3"] or not original["enabled"] or original["generation"] <= 0):
        raise RuntimeError("qualified inactive authored baseline absent")
    reference_path = f"/arguments/{index}/filter/reference"
    mode_path = f"/arguments/{index}/filter/field0"
    expected = copy.deepcopy(original)
    expected["arguments"][index]["filter"].pop("reference")
    setup = request("null-setup", "publish", "FM001-original", dict(field=reference_path, value=None))
    if setup["before"] != original or setup["committed"] != expected:
        raise RuntimeError("null setup changed unrelated authority")
    settle(1.2)
    measure("A-null-mode1", "null", 1)
    for phase, mode, required in (("B-clear-mode2", 2, 0), ("C-require-mode1", 1, 1),
                                  ("D-keep-required-mode0", 0, 1), ("E-clear-mode2", 2, 0),
                                  ("F-keep-clear-mode0", 0, 0), ("G-require-mode1", 1, 1)):
        baseline = "FM001-" + phase
        captured = request(phase, "capture", baseline)
        if captured["baseline"] != expected or any(captured[key] != value for key, value in identity.items()):
            raise RuntimeError("binding or unrelated authority changed before " + phase)
        wanted = copy.deepcopy(expected)
        wanted["arguments"][index]["filter"]["field0"] = mode
        published = request(phase, "publish", baseline, dict(field=mode_path, value=mode))
        if published["before"] != expected or published["committed"] != wanted:
            raise RuntimeError("mode update changed unrelated authority")
        expected = wanted
        settle(1.2)
        measure(phase, "null", required)
    restored = request("H-authored-restored", "restore", "FM001-original")
    if restored["before"] != expected or restored["committed"] != original:
        raise RuntimeError("full authored baseline restoration did not match")
    settle(1.2)
    measure("H-authored-restored", "authored", 1)
    return original


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    context = json.loads((OUT / "qualified-native.json").read_text())
    oracle = json.loads((OUT / "positive-oracle.json").read_text())
    if not context["qualified"] or oracle["prompt"] != "Deploy Ghost" or oracle["session"] != args.session:
        raise RuntimeError("fresh exact console and readable positive prompt required")
    if hashlib.sha256((ROOT / oracle["image"]).read_bytes()).hexdigest() != oracle["sha256"]:
        raise RuntimeError("positive original image changed")
    case = OUT / "case001"
    case.mkdir(exist_ok=False)
    common = dict(scope="activity", domain="object", expected_session_id=args.session,
                  catalog="devils-lair", registry=0x4C63792C, family=4,
                  sensor_name="sp_placement_array._object")

    def request(phase, action, baseline, payload=None):
        item = dict(common, case_id="FM001-" + phase + "-" + action,
                    action=action, baseline_id=baseline)
        if payload:
            item.update(payload)
        path = case / (item["case_id"] + ".json")
        with path.open("x") as output:
            result = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
                                    input=json.dumps(item), text=True, stdout=output,
                                    stderr=subprocess.PIPE, timeout=28)
        if result.returncode:
            raise RuntimeError("publication refused/uncertain; inspect originals before recovery: " + result.stderr)
        receipt = json.loads(path.read_text())
        if receipt["binary_sha256"] != BINARY or receipt["status"] not in ("observed", "written"):
            raise RuntimeError("wrong server or unsuccessful receipt")
        return receipt["result"]

    def measure(phase, reference, required):
        directory = case / phase
        directory.mkdir(exist_ok=False)
        guest = "/run/evidence/" + str(directory.relative_to(ROOT))
        observations = []
        for boundary in ("before", "after"):
            path = directory / (boundary + ".json")
            command = ["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e",
                       "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT, "python3",
                       "/run/evidence/tools/read_lair_filter_reference.py", "--pid", str(context["pid"]),
                       "--start-ticks", str(context["start_ticks"]), "--guardian", str(context["guardian"]),
                       "--expected-owner", "0x" + context["target"]["entity_handle"],
                       "--component-handle", str(context["component_handle"]),
                       "--binding", "/run/evidence/probe/filter-modes001/qualified-native.json",
                       "--reference", reference, "--required", str(required),
                       "--output", guest + "/" + path.name]
            subprocess.run(command, check=True, stdout=subprocess.DEVNULL, timeout=12)
            native = json.loads(path.read_text())
            if native["controller"] != context["controller"]:
                raise RuntimeError("controller lifetime or held sensed state changed")
            for key in ("position", "angles", "quaternion"):
                if native["player"][key] != context["player"][key]:
                    raise RuntimeError("player pose changed during mode block")
            observations.append(native)
            if boundary == "before":
                started = time.time()
                subprocess.run(["docker", "exec", "-e", "DISPLAY=:99", CLIENT, "python3",
                                "/run/tools/rpcs3ctl.py", "screenshot", guest + "/original.png", "--full-screen"],
                               check=True, stdout=subprocess.DEVNULL, timeout=6)
                finished = time.time()
        sample = dict(phase=phase, reference=reference, required=required,
                      before=observations[0], after=observations[1],
                      screenshot_started=started, screenshot_finished=finished,
                      image=str((directory / "original.png").relative_to(ROOT)),
                      sha256=hashlib.sha256((directory / "original.png").read_bytes()).hexdigest())
        with (directory / "sample.json").open("x") as output:
            json.dump(sample, output, indent=2)
            output.write("\n")

    try:
        original = execute(args.session, request, measure, time.sleep)
        with (case / "completed.json").open("x") as output:
            json.dump(dict(time=time.time(), restored_authority=original, no_console_action_sent=True), output, indent=2)
            output.write("\n")
    except Exception as error:
        with (case / "failure.json").open("x") as output:
            json.dump(dict(time=time.time(), error=str(error), automatic_retry=False), output, indent=2)
            output.write("\n")
        raise


if __name__ == "__main__":
    main()
