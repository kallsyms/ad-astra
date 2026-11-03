"""One 12s A/B/restoration observation using the validated scalar publisher.

Normal boss attacks remain enabled. The sole controller operator qualifies a
whole-boss view and actual player-target context before running this caller.
No player attacks, enemy-health writes or mission/reward claims are involved.
"""
import argparse
import hashlib
import importlib
import json
from pathlib import Path
import subprocess
import sys
import time

from call_scalar002 import UncertainWrite, await_value, exchange, json_lines, written_frame
from decode_profile_record118 import RecordDecoder
from read_command_buffer078 import require_dispatch_baseline
from read_profile115 import PHASE_TWO

HOLD_SECONDS = 12


def latest(samples, process, value=None, window=True, marker=None):
    if process.poll() is not None:
        raise RuntimeError("owned profile sampler stopped")
    rows = [row for row in json_lines(samples) if row.get("status") == "sample"]
    if not rows or time.time() - rows[-1]["profile"]["read_end_unix"] > 2:
        raise RuntimeError("no fresh owned profile sample")
    sample = rows[-1]
    if value is not None and sample["value"] != value:
        raise RuntimeError("scalar differs during observation")
    incoming = sample["incoming"]["value"]
    if (incoming["vector_words"] != [0x3F800000 if sample["value"] == 1 else 0, 0, 0, 0]
            or not incoming["dispatch_gate"]
            or not 0 < incoming["route_update_marker"] <= 0x7FFFFFFF
            or incoming["route_update_marker"] != incoming["applied_route_marker"]):
        raise RuntimeError("incoming/applied marker or scalar dispatch differs")
    if marker is not None and incoming["route_update_marker"] != marker:
        raise RuntimeError("native marker differs from the exact written F2 marker")
    if window and sample["controller"]["body_word"] != 0x3F800000:
        raise RuntimeError("boss body changed from the held full-body baseline")
    if window and sample["profile"]["selected_kind"] != 2:
        raise RuntimeError("authored kind2 controller is not active")
    return sample


def hold(samples, process, value, marker):
    first = latest(samples, process, value, marker=marker)
    started = time.monotonic()
    end = started + HOLD_SECONDS
    seen = {}
    while time.monotonic() < end:
        row = latest(samples, process, value, marker=marker)
        seen[row["read_end_unix"]] = row
        time.sleep(.025)
    final = latest(samples, process, value, marker=marker)
    seen[final["read_end_unix"]] = final
    ticks = [first["native_clock"]["ticks"]] + [r["native_clock"]["ticks"] for r in seen.values()]
    deltas = [(b - a) & 0xFFFFFFFF for a, b in zip(ticks, ticks[1:])]
    if any(delta >= 0x80000000 for delta in deltas) or not sum(deltas):
        raise RuntimeError("native clock did not advance coherently in the observation window")
    profiles = [row["profile"] for row in seen.values()]
    return dict(wall_seconds=time.monotonic() - started, samples=len(seen),
                first_read_unix=first["read_start_unix"], final_read_unix=final["read_end_unix"],
                native_tick_delta=sum(deltas),
                requested_profile_hashes=sorted({p["requested_profile_hash"] for p in profiles}),
                selected_profile_hashes=sorted({p["selected_profile_hash"] for p in profiles}),
                saw_requested_and_selected_phase_two=any(
                    p["requested_profile_hash"] == PHASE_TWO and p["selected_profile_hash"] == PHASE_TWO
                    for p in profiles))


def stop_sampler(process, samples, container, container_output):
    samples.with_suffix(".stop").write_text("owned profile caller finished\n")
    try:
        process.wait(timeout=3)
        return
    except subprocess.TimeoutExpired:
        pass
    cleanup = '''import json,os,pathlib,signal,sys
output=pathlib.Path(sys.argv[1]);record=json.loads((output.parent/'sampler-process.json').read_text())
assert record['output']==str(output) and record['script']=='native_profile115.py'
p=pathlib.Path('/proc')/str(record['pid'])
if p.exists():
 fields=(p/'stat').read_text().rsplit(')',1)[1].split()
 argv=(p/'cmdline').read_bytes().split(bytes([0]))
 assert int(fields[19])==record['start_ticks'] and str(output).encode() in argv
 assert any(pathlib.Path(arg.decode()).name=='native_profile115.py' for arg in argv if arg)
 os.kill(record['pid'],signal.SIGTERM)
'''
    subprocess.run(["docker", "exec", container, "python3", "-c", cleanup, container_output],
                   check=True, capture_output=True, timeout=4)
    process.wait(timeout=3)


def view_receipt(path, proof):
    row = json.loads(path.read_text())
    expected = {key: proof[key] for key in ("pid", "start_ticks", "guardian")}
    if (row.get("context") != expected or row.get("whole_boss_visible") is not True
            or row.get("ordinary_boss_attack_at_owned_player_observed") is not True
            or row.get("player_attacks_off") is not True
            or row.get("actor_identity") != proof.get("actor_identity")
            or not isinstance(row.get("actor_identity"), list) or len(row["actor_identity"]) != 5
            or not 0 <= time.time() - row.get("observed_unix", 0) <= 60):
        raise RuntimeError("whole-boss view and ordinary player-target context must be qualified")
    image = Path(row["image"])
    if hashlib.sha256(image.read_bytes()).hexdigest() != row.get("image_sha256"):
        raise RuntimeError("qualified original image differs")
    return row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--view", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise ValueError("simple unique run ID required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    # Discover import/path errors before any capture or publication.
    importlib.import_module("analyze_story_sensors")
    proof = json.loads(args.proof.read_text())
    decoder = RecordDecoder(proof["native_elf"])
    view = view_receipt(args.view, proof)
    output = args.root / "evidence" / ("profile-" + args.run_id)
    output.mkdir(exist_ok=False)
    samples = output / "samples.jsonl"
    container_output = "/run/evidence/" + output.name + "/samples.jsonl"
    environment = json.loads(Path(proof["environment_file"]).read_text())
    environment["PYTHONPATH"] = "/run/tools:/run/local-tools"
    command = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        command += ["-e", key + "=" + value]
    command += [proof["client_container"], "python3", "/run/local-tools/native_profile115.py", "sample",
                "--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                "--guardian", str(proof["guardian"]), "--binding", proof["container_binding"],
                "--output", container_output, "--seconds", "85"]
    # Reuse the unchanged private publisher's exact accepted case namespace.
    prefix = "ACTORS-SABER-SCALAR-" + args.run_id
    base = dict(scope="activity", domain="saber_scalar", catalog="fallen-saber", registry=0xD420FC29,
                family=2, sensor_name="test_squad_anchor__ultra", expected_session_id=proof["session_id"],
                baseline_id=prefix + "-original")
    result = dict(status="started", writes=[], holds=[], view=view, visual_result_requires_original_review=True)
    treatment, restoration, uncertain = False, False, False

    def request(action, label, value=None):
        item = dict(base, case_id=prefix + "-" + label, action=action,
                    deadline_unix_milli=int((time.time() + 6) * 1000))
        if action == "publish":
            item.update(field="/Route/Arguments", value=[dict(Name=0xED8750E2, Values=[value, 0, 0, 0])])
        return exchange(args.root, proof, item, output)

    def collect(receipt, label, value):
        frame = written_frame(proof, receipt)
        decoded = decoder.decode(frame["record"])
        marker = receipt["result"]["committed"]["Route"]["Unknown00"]
        if (decoded["marker"] != marker or decoded["vector_words"] !=
                [0x3F800000 if value == 1 else 0, 0, 0, 0]):
            raise RuntimeError("written F2 differs from the committed route marker/argument")
        frame["native_decoded"] = decoded
        result["writes"].append(dict(label=label, receipt=receipt, frame=frame))
        await_value(samples, process, value, after=frame["frame_ts"])
        end = time.monotonic() + 4
        while time.monotonic() < end:
            sample = latest(samples, process, value)
            if (sample["read_start_unix"] >= frame["frame_ts"]
                    and sample["incoming"]["value"]["route_update_marker"] == marker):
                latest(samples, process, value, marker=marker)
                return marker
            time.sleep(.025)
        raise RuntimeError("exact written F2 marker was not consumed in the bounded observation")

    with (output / "sampler.stdout").open("xb") as stdout, (output / "sampler.stderr").open("xb") as stderr:
        process = subprocess.Popen(command, stdout=stdout, stderr=stderr)
        try:
            await_value(samples, process, 0)
            require_dispatch_baseline(latest(samples, process, 0))
            result["capture"] = request("capture", "capture")
            marker = collect(request("publish", "control", 0), "control", 0)
            result["holds"].append(dict(label="A", **hold(samples, process, 0, marker)))
            require_dispatch_baseline(latest(samples, process, 0))
            receipt = request("publish", "one", 1)
            treatment = True  # Written receipt precedes all decoder/observer work.
            result["treatment_receipt"] = receipt
            marker = collect(receipt, "one", 1)
            result["holds"].append(dict(label="B", **hold(samples, process, 1, marker)))
            restoration = True
            receipt = request("restore", "restore")
            result["restoration_receipt"] = receipt
            marker = collect(receipt, "restore", 0)
            result["holds"].append(dict(label="restored_zero", **hold(samples, process, 0, marker)))
            result["status"] = "qualified_profile_observation_windows_visual_review_pending"
        except UncertainWrite as error:
            uncertain = True
            result.update(status="uncertain_write_no_retry", error=str(error))
        except Exception as error:
            result.update(status="stopped_without_repeating_field", error=str(error))
        finally:
            if treatment and not restoration and not uncertain:
                try:
                    latest(samples, process, window=False)
                    restoration = True
                    receipt = request("restore", "cleanup-restore")
                    result["restoration_receipt"] = receipt
                    collect(receipt, "cleanup-restore", 0)
                except UncertainWrite as error:
                    uncertain = True
                    result["cleanup_error"] = str(error)
                except Exception as error:
                    result["cleanup_error"] = str(error)
            try:
                stop_sampler(process, samples, proof["client_container"], container_output)
                result["sampler_closed"] = True
            except Exception as error:
                result.update(status="sampler_cleanup_requires_owned_process_check",
                              sampler_closed=False, sampler_cleanup_error=str(error))
    result.update(treatment_whole_write=treatment, restoration_attempted=restoration,
                  uncertain_write=uncertain, sampler_command=command, live_client_and_server_stopped=False)
    (output / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], output=str(output))))
    return 0 if result["status"] == "qualified_profile_observation_windows_visual_review_pending" else 1


if __name__ == "__main__":
    raise SystemExit(main())
