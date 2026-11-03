"""One SourceNULL→glyph creation contrast, with matching fresh generations.

The controller owner reviews the two baseline neighborhoods before this block.
The caller preserves original images and full native brackets, never assigns a
visible-result grade. Prop coordinates are never used as player landing points.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys
import time

from bounded_recording077 import BoundedRecording
from call_support009 import UncertainWrite, exchange, json_lines

STOP_SAMPLER = """import json,os,pathlib,signal,sys
record=json.loads(pathlib.Path(sys.argv[1]).read_text())
process=pathlib.Path('/proc')/str(record['pid'])
assert record['script']=='sample_source287.py' and record['output']==sys.argv[2]
if process.exists():
 fields=(process/'stat').read_text().rsplit(')',1)[1].split()
 arguments=(process/'cmdline').read_bytes().split(bytes([0]))
 assert int(fields[19])==record['start_ticks'] and sys.argv[2].encode() in arguments
 assert any(pathlib.Path(value.decode()).name=='sample_source287.py' for value in arguments if value)
 os.kill(record['pid'],signal.SIGTERM)
"""


def exact_state(row, step, require_entity=True):
    state = row["controllers"]["1"]
    source = [0xCBF226C5, 0x04000000] if step == 2 else [0x811C9DC5, 0xFF00FFFF]
    return (row.get("qualified") and state["generation"] == step + 1 and state["enabled"] == 1
            and state["source_words"] == source
            and (not require_entity or state["applied"] and row["chalice"] is not None))


def geometry(row):
    camera = row["living"]["actor"]["camera"]
    target = row["chalice"]["position"]
    delta = [end - start for start, end in zip(camera["position"], target)]
    return dict(camera=camera, target_position=target,
                distance_metres=math.sqrt(sum(value * value for value in delta)),
                limit="Native spatial relation only; a rendered chalice must be identified in the original.")


def checked_views(path, binding):
    views = json.loads(Path(path).read_text())
    if set(views) != {"own", "glyph"}:
        raise RuntimeError("exactly two reviewed known-floor neighborhoods required")
    for label, view in views.items():
        image = Path(view["image"])
        if (view.get("process") != binding["process"] or view.get("guardian") != binding["guardian"]
                or view.get("glyph_owner") != binding["glyph_owner"]
                or view.get("chalice_owner") != binding["chalice_owner"]
                or not view.get("reviewed_neighborhood") or not view.get("measured_player_floor")
                or not 0 <= time.time() - view.get("observed_unix", 0) <= 180
                or len(view["position"]) != 3 or len(view["angles"]) != 2
                or not all(math.isfinite(value) for value in view["position"] + view["angles"])
                or hashlib.sha256(image.read_bytes()).hexdigest() != view.get("image_sha256")):
            raise RuntimeError("fresh owned, reviewed, measured-floor view required: " + label)
    if not views["own"].get("visible_baseline_chalice_reviewed"):
        raise RuntimeError("owner must identify the actual baseline chalice before this block")
    return views


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--views", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise RuntimeError("simple bounded unique block ID required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    from decode_source285 import RecordDecoder, written_frame
    proof = json.loads(args.proof.read_text())
    binding = json.loads(Path(proof["binding_file"]).read_text())
    views = checked_views(args.views, binding)
    if not proof.get("deployment_full_scope_inspect") or not proof.get("actual_journal_replay"):
        raise RuntimeError("actual deployed scope and captured positive-substage replay required")
    decoder = RecordDecoder(proof["native_elf"])
    output = Path(proof["host_observation_directory"]) / ("source-" + args.run_id)
    output.mkdir(exist_ok=False)
    guest_directory = proof["container_observation_directory"].rstrip("/") + "/" + output.name
    environment = json.loads(Path(proof["environment_file"]).read_text())
    environment["PYTHONPATH"] = proof["observer_pythonpath"]
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [proof["client_container"]]
    observer = proof["observer_directory"]
    samples = output / "samples.jsonl"
    stderr = None
    sampler = None
    recording = BoundedRecording(guest, output, guest_directory)
    end = time.monotonic() + 90
    prefix = "ACTORS-OBJECT-SOURCE-" + args.run_id
    base = dict(scope="activity", domain="object", catalog="crotas-end", registry=0xCBF226C5,
                family=4, sensor_name="o_health_chalice", baseline_id=prefix + "-capture",
                expected_session_id=proof["session_id"])
    accepted, uncertain = 0, False
    activity_at = time.monotonic()
    result = dict(status="started", writes=[], originals=[], views=views, assists=[],
                  limit="Diagnostic fresh-generation fixture; no earned mission, player teleport from Source, pickup or attachment claim.")

    def fresh(require_recording=True):
        if require_recording:
            recording.check()
        if time.monotonic() >= end:
            raise RuntimeError("bounded90-second Source block expired")
        if sampler is None or sampler.poll() is not None:
            raise RuntimeError("owned source sampler stopped; no automatic retry")
        rows = json_lines(samples)
        if rows and rows[-1].get("status") == "refused":
            raise RuntimeError("native source sampler refused: " + str(rows[-1].get("error")))
        valid = [row for row in rows if row.get("status") == "sample"]
        if valid and 0 <= time.time() - valid[-1]["end_unix"] <= 1.5:
            return valid[-1]
        return None

    def await_state(step, after=0, require_entity=True, require_recording=True):
        until = min(end, time.monotonic() + 6)
        while time.monotonic() < until:
            row = fresh(require_recording)
            if row and row["start_unix"] >= after and exact_state(row, step, require_entity):
                return row
            time.sleep(.025)
        raise RuntimeError("no fresh exact Source predecessor/application within6s")

    def input_activity():
        nonlocal activity_at
        if time.monotonic() - activity_at < 8:
            return
        # Ordinary weapon switch and look maintain the existing idle clock.
        # No firing, interaction, target damage or idle bypass is used.
        for command in (["pad", "press", "triangle", "--duration", "0.12"],
                        ["pad", "stick", "right", "--x", "0.08", "--y", "0", "--duration", "0.12"]):
            subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py"] + command,
                           check=True, capture_output=True, timeout=4)
        activity_at = time.monotonic()

    def view(label, step):
        row = await_state(step)
        actor = row["living"]["actor"]
        requested = views[label]
        evidence = guest_directory + f"/view-{label}-{step}.json"
        command = guest + ["python3", "/run/tools/rpcs3ctl.py", "memory", "actor",
                          "--physics-component", "auto", "--expect", *map(str, actor["position"]),
                          "--expect-angles", *map(str, actor["angles"]),
                          "--position", *map(str, requested["position"]),
                          "--angles", *map(str, requested["angles"]), "--output", evidence]
        started = time.time()
        subprocess.run(command, check=True, capture_output=True, timeout=6)
        final = await_state(step, after=time.time())
        result["assists"].append(dict(command=command, evidence=evidence, before=row, after=final,
                                      start_unix=started, end_unix=time.time()))

    def original(label, step, owner=None):
        input_activity()
        before = await_state(step)
        if owner is not None and before["chalice"]["entity_handle"] != owner:
            raise RuntimeError("original bracket lost the allocated full chalice owner")
        name = label + "-original.png"
        started = time.time()
        subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot",
                               guest_directory + "/" + name, "--full-screen"],
                       check=True, capture_output=True, timeout=4)
        finished = time.time()
        after = await_state(step, after=finished)
        if before["chalice"]["entity_handle"] != after["chalice"]["entity_handle"]:
            raise RuntimeError("original bracket replaced the allocated chalice")
        item = dict(label=label, path=str(output / name), start_unix=started, end_unix=finished,
                    sha256=hashlib.sha256((output / name).read_bytes()).hexdigest(), before=before, after=after,
                    geometry_before=geometry(before), geometry_after=geometry(after),
                    model_attribution="Pending original review; native position and camera do not prove rendering.")
        result["originals"].append(item)
        return after

    def request(action, step):
        nonlocal accepted, uncertain
        predecessor = await_state(accepted, require_entity=action != "restore", require_recording=action != "restore")
        item = dict(base, case_id=prefix + f"-{action}-{step}", action=action,
                    deadline_unix_milli=int((time.time() + min(5, end - time.monotonic())) * 1000))
        if action == "publish":
            item.update(field="/SourceStep", value=step)
        receipt = exchange(args.root, proof, item, output)
        if action in ("publish", "restore"):
            accepted = step
            # A written receipt alone does not qualify the declared whole-wire
            # and applied/new-owner outcome. Keep cleanup fenced until ALL of
            # those checks pass; their failure must never trigger another write.
            uncertain = True
            written = dict(step=step, receipt=receipt)
            result["writes"].append(written)
            try:
                frame = written_frame(proof, receipt)
                written.update(frame=frame, decoded=decoder.decode(frame["record"], step))
                applied = await_state(step, after=frame["frame_ts"], require_recording=action != "restore")
                if (predecessor["chalice"] is not None and applied["chalice"]["entity_handle"]
                        == predecessor["chalice"]["entity_handle"]):
                    raise RuntimeError("fresh-creation qualification retained the predecessor full prop owner")
                written["first_qualified_application"] = applied
            except BaseException as error:
                raise UncertainWrite("written Source outcome failed whole-wire/native/application qualification; no later publication: " + str(error)) from error
            uncertain = False
            return frame["frame_ts"]
        return 0

    try:
        recording.start()
        stderr = (output / "sampler.stderr").open("xb")
        sampler = subprocess.Popen(guest + ["python3", observer + "/sample_source287.py",
            "--binding", proof["container_binding"], "--output", guest_directory + "/samples.jsonl", "--seconds", "88"],
            stdout=subprocess.DEVNULL, stderr=stderr)
        baseline = await_state(0)
        view("glyph", 0)
        original("before-glyph-neighborhood", 0)
        view("own", 0)
        original("before-own-neighborhood", 0)
        request("capture", 0)
        previous = baseline["chalice"]["entity_handle"]
        for step, label, neighborhood in ((1, "A-null", "own"), (2, "B-glyph", "glyph")):
            stamp = request("publish", step)
            applied = await_state(step, after=stamp)
            owner = applied["chalice"]["entity_handle"]
            if owner == previous:
                raise RuntimeError("deliberate restart did not produce a distinct full prop owner")
            previous = owner
            view(neighborhood, step)
            for milestone in ("early", "later"):
                original(label + "-" + milestone, step, owner)
                wait = time.monotonic() + 3
                while time.monotonic() < wait:
                    current = await_state(step)
                    if current["chalice"]["entity_handle"] != owner:
                        raise RuntimeError("held leg lost the exact new prop owner")
                    input_activity()
                    time.sleep(.1)
        request("restore", 3)
        restored = await_state(3)
        if restored["chalice"]["entity_handle"] == previous:
            raise RuntimeError("restoration did not establish a fresh full owner")
        view("own", 3)
        original("restore-null", 3, restored["chalice"]["entity_handle"])
        result["status"] = "completed_pending_model_review"
    except BaseException as error:
        uncertain = uncertain or isinstance(error, UncertainWrite)
        result.update(status="uncertain_write_no_retry" if uncertain else "stopped", error=str(error))
        raise
    finally:
        if accepted in (1, 2) and not uncertain and time.monotonic() < end:
            try:
                request("restore", 3)
                result["cleanup_restored"] = await_state(3, require_recording=False)
            except BaseException as error:
                result["cleanup_restore_error"] = str(error)
                if isinstance(error, UncertainWrite):
                    uncertain = True
                    result["status"] = "uncertain_write_no_retry"
        try:
            samples.with_suffix(".stop").write_text("stop\n")
        except OSError as error:
            result["stop_marker_error"] = str(error)
        if sampler:
            try:
                sampler.wait(timeout=2)
            except subprocess.TimeoutExpired:
                try:
                    subprocess.run(guest + ["python3", "-c", STOP_SAMPLER,
                        guest_directory + "/samples-process.json", guest_directory + "/samples.jsonl"],
                        check=True, capture_output=True, timeout=4)
                    sampler.wait(timeout=3)
                except BaseException as error:
                    result["sampler_stop_error"] = str(error)
        if stderr:
            stderr.close()
        try:
            result["recording"] = recording.finish()
        except BaseException as error:
            result["recording_finish_error"] = str(error)
        result.update(last_accepted_step=accepted, uncertain=uncertain, finished_unix=time.time())
        (output / "block288.json").write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
