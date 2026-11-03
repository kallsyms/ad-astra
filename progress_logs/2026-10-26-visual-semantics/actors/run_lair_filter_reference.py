#!/usr/bin/env python3
"""One source-pinned Reference contrast; never presses the console action."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "probe/filter-reference001"
CLIENT = "d1-visual-semantics-actors-20261026-client"
BINARY = "503f862fd7da3ac066a1bcf5acdd4693996753c25bec7782ea494eda28e9bc9d"
AUTHORED = dict(key=0x4C63792C, variant=33, index=67)


def execute(session, request, measure, settle):
    first = request("A", "capture", None)
    expected = copy.deepcopy(first["baseline"])
    identity = {key: first[key] for key in ("session_id", "catalog", "activity", "generation", "occurrence", "epoch", "current", "character_key")}
    if identity["session_id"] != session or identity["catalog"] != "devils-lair" or identity["current"]["Index"] != 152:
        raise RuntimeError("wrong actual mission/source admission")
    filters = [(index, argument["filter"]) for index, argument in enumerate(expected["arguments"]) if "filter" in argument]
    index, predicate = filters[0] if len(filters) == 1 else (None, None)
    if (predicate is None or predicate["field0"] != 1 or predicate.get("reference") != AUTHORED
            or predicate["field3"] or not expected["enabled"] or expected["generation"] <= 0):
        raise RuntimeError("source-authored inactive external-filter baseline is absent")
    path = f"/arguments/{index}/filter/reference"
    measure("A-authored", "authored")
    original = copy.deepcopy(expected)
    for phase, value, native_reference in (("N-same-reference", AUTHORED, "authored"),
                                           ("B-null", None, "null"), ("C-restored", AUTHORED, "authored")):
        captured = request(phase, "capture", None)
        if captured["baseline"] != expected or any(captured[key] != expected_value for key, expected_value in identity.items()):
            raise RuntimeError("binding or unrelated authority changed before " + phase)
        wanted = copy.deepcopy(expected)
        if value is None:
            wanted["arguments"][index]["filter"].pop("reference", None)
        else:
            wanted["arguments"][index]["filter"]["reference"] = copy.deepcopy(value)
        written = request(phase, "publish", dict(field=path, value=value))
        if written["before"] != expected or written["committed"] != wanted:
            raise RuntimeError("actual commit changed more than the planned reference")
        expected = wanted
        settle(1.2)
        measure(phase, native_reference)
    if expected != original:
        raise RuntimeError("original full authority was not restored")
    return expected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    context = json.loads((OUT / "qualified-native-success001.json").read_text())
    oracle = json.loads((OUT / "positive-oracle.json").read_text())
    if not context["qualified"] or oracle["prompt"] != "Deploy Ghost" or oracle["session"] != args.session:
        raise RuntimeError("actual source-pinned readable positive oracle required")
    image = ROOT / oracle["image"]
    if hashlib.sha256(image.read_bytes()).hexdigest() != oracle["sha256"]:
        raise RuntimeError("positive original image changed")
    case = OUT / "case001"
    case.mkdir(exist_ok=False)
    common = dict(scope="activity", domain="object", expected_session_id=args.session,
                  catalog="devils-lair", registry=0x4C63792C, family=4,
                  sensor_name="sp_placement_array._object")

    def request(phase, action, payload):
        item = dict(common, case_id="REF001-" + phase + "-" + action,
                    action=action, baseline_id="REF001-" + phase)
        if payload:
            item.update(payload)
        with (case / (item["case_id"] + ".json")).open("x") as output:
            result = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
                                    input=json.dumps(item), text=True, stdout=output, stderr=subprocess.PIPE, timeout=28)
        if result.returncode:
            raise RuntimeError("publication refused/uncertain; inspect original wire before recovery: " + result.stderr)
        receipt = json.loads((case / (item["case_id"] + ".json")).read_text())
        if receipt["binary_sha256"] != BINARY or receipt["status"] not in ("written", "observed"):
            raise RuntimeError("wrong server or absent successful receipt")
        return receipt["result"]

    def measure(phase, reference):
        directory = case / phase
        directory.mkdir(exist_ok=False)
        guest = "/run/evidence/" + str(directory.relative_to(ROOT))
        samples = []
        for index in range(3):
            observed = []
            for boundary in ("before", "after"):
                name = f"{index:02d}-{boundary}.json"
                command = ["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e",
                           "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT, "python3",
                           "/run/evidence/tools/read_lair_filter_reference.py", "--pid", str(context["pid"]),
                           "--start-ticks", str(context["start_ticks"]), "--guardian", str(context["guardian"]),
                           "--expected-owner", "0x" + context["target"]["entity_handle"],
                           "--component-handle", str(context["component_handle"]),
                           "--binding", "/run/evidence/probe/filter-reference001/qualified-native-success001.json",
                           "--reference", reference, "--output", guest + "/" + name]
                subprocess.run(command, check=True, stdout=subprocess.DEVNULL, timeout=12)
                native = json.loads((directory / name).read_text())
                if native["controller"] != context["controller"]:
                    raise RuntimeError("controller lifetime or held sensed state changed")
                for key in ("position", "angles", "quaternion"):
                    if native["player"][key] != context["player"][key]:
                        raise RuntimeError("player pose changed during fixed-view block")
                observed.append(native)
                if boundary == "before":
                    started = time.time()
                    subprocess.run(["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client", CLIENT,
                                    "python3", "/run/tools/rpcs3ctl.py", "screenshot", guest + f"/{index:02d}.png", "--full-screen"],
                                   check=True, stdout=subprocess.DEVNULL, timeout=6)
                    finished = time.time()
            samples.append(dict(index=index, before=observed[0], after=observed[1],
                                screenshot_started=started, screenshot_finished=finished,
                                image=str((directory / f"{index:02d}.png").relative_to(ROOT)),
                                sha256=hashlib.sha256((directory / f"{index:02d}.png").read_bytes()).hexdigest()))
        with (directory / "samples.json").open("x") as output:
            json.dump(samples, output, indent=2)
            output.write("\n")

    try:
        restored = execute(args.session, request, measure, time.sleep)
        with (case / "completed.json").open("x") as output:
            json.dump(dict(time=time.time(), restored_authority=restored, no_console_action_sent=True), output, indent=2)
            output.write("\n")
    except Exception as error:
        with (case / "failure.json").open("x") as output:
            json.dump(dict(time=time.time(), error=str(error), automatic_retry=False), output, indent=2)
            output.write("\n")
        raise


if __name__ == "__main__":
    main()
