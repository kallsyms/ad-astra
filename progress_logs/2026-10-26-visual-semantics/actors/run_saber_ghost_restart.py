#!/usr/bin/env python3
"""Real Scan, equal/newer restart and real rescan on one owned SABER scanner."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time
import traceback

from read_saber_ghost import ScannerReader
from rpcs3_assist_probe import AssistReadRace, AssistSuspended

ROOT = Path("/run/evidence")
OUT = ROOT / "probe/ghost-link-restart001"
TRIAL = "GRESTART001"
BINARY = "034ea798a1eca206ac0755d90418115bcf809eb705004574d3db90b8ae5166d0"
KEY = "cb4a0b0c:63:9"
HATCH = "3e36929d:22:84"
IDENTITY = ("session_id", "activity", "catalog", "generation", "occurrence", "epoch", "current", "character_key")


def held(sample):
    hatch = sample["hatch"]
    # Each reader resolves and brackets its current storage address. Across
    # samples, preserve the allocation identity while allowing its storage to move.
    def allocation(binding):
        return {key: value for key, value in binding.items() if key != "component"}
    return dict(process=sample["process"], guardian=sample["guardian"], binding=allocation(sample["binding"]),
                resource=sample["entry"]["resource_address"], sensor=sample["entry"]["sensor_address"],
                owner=sample["physical"]["owner"], duration=sample["physical"]["duration"],
                hatch_authority=hatch["authority"], hatch_binding=allocation(hatch["binding"]),
                hatch_owner=hatch["physical"]["owner"], hatch_target=hatch["physical"]["motion_target"],
                hatch_current=hatch["physical"]["motion_current"], hatch_revision=hatch["motion_applied_revision"])


def ready(sample, revision, phase):
    logical, physical = sample["logical"], sample["physical"]
    if not sample["coherent"] or logical["revision"] != revision or logical["sensed_revision"] != revision or physical["revision"] != revision:
        return False
    if phase == "disabled":
        return logical["enabled"] == physical["enabled"] == 0
    if logical["enabled"] != 1:
        return False
    if phase == "armed":
        return physical["enabled"] == 1 and physical["scanning"] == logical["scanning"] == 0 and physical["progress"] == logical["progress"] == 0
    if phase == "complete":
        return (physical["enabled"] == physical["scanning"] == logical["scanning"] == 0
                and physical["progress"] >= physical["duration"] and logical["progress"] >= 1)
    raise RuntimeError("unsupported native phase")


def qualify_prompt_pair(before, after):
    if (held(before) != held(after) or before["player"] != after["player"]
            or not ready(before, 1, "armed") or not ready(after, 1, "armed")):
        raise RuntimeError("prompt image does not have settled identical source/pose brackets")
    return before["player"]


def execute(request, observe, image, square, pause, record_cleanup):
    initial = request("inspect", "initial")
    identity = {key: initial[key] for key in IDENTITY}
    siblings = {key: value for key, value in initial["states"].items() if key != KEY}
    if identity["catalog"] != "fallen-saber" or identity["current"]["Index"] != 120 or initial["states"][KEY] != dict(RestartRevision=1, Enabled=True):
        raise RuntimeError("one installed armed R1 SABER scanner is required")
    current = dict(RestartRevision=1, Enabled=True)
    uncertain = False

    def check(result, desired):
        if any(result[k] != v for k, v in identity.items()) or result["committed"] != desired or result["before"] != current:
            raise RuntimeError("actual writer changed admission or a nonselected authority field")

    def inspect(label):
        state = request("inspect", label)
        if any(state[k] != v for k, v in identity.items()) or state["states"][KEY] != current:
            raise RuntimeError("ordinary policy changed scanner authority/admission")
        # F15 clock can advance. Other published authority must remain held.
        for key, value in siblings.items():
            if ":15:" not in key and state["states"].get(key) != value:
                raise RuntimeError("ordinary policy changed a held sibling")

    def scan(revision, label):
        image(label + "-armed", revision, "armed", False)
        square(label)
        # Ordinary three-second scan starts after the hold/release animation.
        # Preserve every observation; completion alone does not replace C06/video.
        deadline = time.monotonic() + 20
        saw_scanning = False
        while True:
            sample, complete = observe(label + "-progress", revision, "complete", False)
            saw_scanning |= bool(sample.get("physical", {}).get("scanning", 0))
            if complete:
                inspect(label + "-policy")
                image(label + "-completed", revision, "complete", False)
                return dict(observed_scanning=saw_scanning, completion=sample)
            if time.monotonic() >= deadline:
                raise RuntimeError("ordinary Scan did not complete; no restart effect trial")
            pause(.1)

    try:
        first = scan(1, "S1")
        # Setup animation is over. The first measured bracket freezes the new
        # pose; the pre-interaction view is travel/interaction provenance only.
        deadline = time.monotonic() + 5
        prior = None
        while True:
            sample, complete = observe("S1-post-animation-settle", 1, "complete", False)
            if complete and prior is not None and sample["player"] == prior:
                break
            prior = sample.get("player")
            if time.monotonic() >= deadline:
                raise RuntimeError("post-Scan setup pose did not settle; no measured publication")
            pause(.2)
        image("A-completed-baseline", 1, "complete", True)
        captured = request("capture", "completed-baseline", baseline_id=TRIAL + "-completed")
        if captured["baseline"] != current:
            raise RuntimeError("completed scanner authority changed before capture")
        uncertain = True
        equal = request("publish", "equal-R1", baseline_id=TRIAL + "-completed", field="/RestartRevision", value=1)
        uncertain = False
        check(equal, current)
        pause(.5)
        image("N-equal-R1", 1, "complete", True)
        inspect("equal-policy")
        uncertain = True
        newer = request("publish", "newer-R2", baseline_id=TRIAL + "-completed", field="/RestartRevision", value=2)
        uncertain = False
        wanted = dict(RestartRevision=2, Enabled=True)
        check(newer, wanted)
        current = wanted
        image("B-newer-R2-rearmed", 2, "armed", True)
        inspect("newer-policy")
        second = scan(2, "S2")
        return dict(first_scan=first, second_scan=second, identity=identity,
                    limit="Native/source/video and full original packets require independent review.")
    finally:
        cleanup = dict(publication_uncertain=uncertain, wrote=False, monotonic_revision=current["RestartRevision"])
        try:
            if not uncertain:
                # Source/owner are requalified independently of rejected measured
                # pose. Never rewind a revision or blindly resend uncertainty.
                _, owner_ready = observe("cleanup-owner", current["RestartRevision"], None, False)
                if not owner_ready:
                    raise RuntimeError("cleanup native ownership is unready; no cleanup write")
                inspect("cleanup-policy")
                captured = request("capture", "cleanup-baseline", baseline_id=TRIAL + "-cleanup")
                if captured["baseline"] != current:
                    raise RuntimeError("cleanup capture changed")
                uncertain = True
                result = request("publish", "cleanup-disabled", baseline_id=TRIAL + "-cleanup", field="/Enabled", value=False)
                uncertain = False
                wanted = dict(current, Enabled=False)
                check(result, wanted)
                current = wanted
                cleanup.update(wrote=True, result=result)
                image("Z-disabled-monotonic", current["RestartRevision"], "disabled", False)
        except BaseException as error:
            cleanup["error"] = repr(error)
            raise
        finally:
            cleanup["publication_uncertain"] = uncertain
            record_cleanup(cleanup)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--guardian", type=lambda v: int(v, 0), required=True)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    case = OUT / "case001"
    case.mkdir(exist_ok=False)
    oracle = json.loads((OUT / "positive-oracle.json").read_text())
    if oracle["session"] != args.session or oracle["prompt"] != "Scan" or hashlib.sha256((ROOT / oracle["image"]).read_bytes()).hexdigest() != oracle["sha256"]:
        raise RuntimeError("fresh directly reviewed Scan original is required")
    for pair in oracle["stable_prompt_pairs"]:
        if (hashlib.sha256(Path(pair["image"]).read_bytes()).hexdigest() != pair["sha256"]
                or qualify_prompt_pair(pair["before"], pair["after"]) != oracle["player"]):
            raise RuntimeError("positive originals differ from the qualified pre-press pose")
    reader = ScannerReader(args.pid, args.guardian)
    baseline, fixed_pose, counter = None, None, 0
    hatch_target = oracle["hatch_target"]

    def request(action, label, **extra):
        item = dict(scope="activity", domain="ghost_link", catalog="fallen-saber", registry=0xCB4A0B0C,
                    family=63, sensor_name="goto_hiveshore_phase_reliquary.gl_hive_door_r",
                    expected_session_id=args.session, action=action, case_id=TRIAL + "-" + label, **extra)
        process = subprocess.run([sys.executable, str(ROOT / "tools/probe_request_guest.py")], input=json.dumps(item),
                                 text=True, capture_output=True, timeout=28)
        (case / (label + "-receipt.json")).write_text(process.stdout)
        if process.returncode:
            raise RuntimeError("publication refused/uncertain; no resend: " + process.stderr)
        receipt = json.loads(process.stdout)
        if receipt["binary_sha256"] != BINARY or receipt["status"] not in ("written", "observed"):
            raise RuntimeError("unexpected server/actual receipt")
        return receipt["result"]

    def observe(label, revision, phase, measured):
        nonlocal baseline, fixed_pose, counter
        path = case / f"native-{counter:04d}-{label}.json"
        counter += 1
        try:
            value = reader.sample(hatch_target, allowed_revisions=(0, 1, 2))
        except (AssistReadRace, AssistSuspended) as error:
            # Existing typed read-only animation/race states permit no write.
            # The next complete read must reprove owner and every source guard.
            value = dict(time=time.time(), unready=type(error).__name__, reason=str(error))
            path.write_text(json.dumps(value, indent=2) + "\n")
            return value, False
        path.write_text(json.dumps(value, indent=2) + "\n")
        if label.startswith("S1-armed") and value["player"] != oracle["player"]:
            raise RuntimeError("pre-press pose drifted from the settled positive Scan originals; no Square")
        actual = held(value)
        if baseline is None:
            baseline = actual
        if actual != baseline:
            raise RuntimeError("scanner/source/owner/duration or held hatch changed; raw observation retained")
        if measured:
            if fixed_pose is None:
                fixed_pose = value["player"]
            if value["player"] != fixed_pose:
                raise RuntimeError("measured pose changed; rejected actual tuple retained")
        return value, phase is None or ready(value, revision, phase)

    def await_phase(label, revision, phase, measured):
        deadline = time.monotonic() + 4
        while True:
            sample, is_ready = observe(label, revision, phase, measured)
            if is_ready:
                return sample
            if time.monotonic() >= deadline:
                raise RuntimeError("native expected state did not settle; no resend")
            time.sleep(.1)

    def image(label, revision, phase, measured):
        before = await_phase(label + "-before", revision, phase, measured)
        path = case / (label + ".png")
        subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(path), "--full-screen"], check=True, stdout=subprocess.DEVNULL)
        after = await_phase(label + "-after", revision, phase, measured)
        (case / (label + "-image.json")).write_text(json.dumps(dict(path=path.name,
            sha256=hashlib.sha256(path.read_bytes()).hexdigest(), before=before, after=after), indent=2) + "\n")

    def square(label):
        with (case / (label + "-input.json")).open("x") as output:
            subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "pad", "press", "square", "--duration", "3"], check=True, stdout=output)

    def cleanup(value):
        (case / "cleanup.json").write_text(json.dumps(value, indent=2) + "\n")

    try:
        result = execute(request, observe, image, square, time.sleep, cleanup)
        (case / "completed.json").write_text(json.dumps(result, indent=2) + "\n")
    except BaseException:
        (case / "failure.txt").write_text(traceback.format_exc())
        raise


if __name__ == "__main__":
    main()
