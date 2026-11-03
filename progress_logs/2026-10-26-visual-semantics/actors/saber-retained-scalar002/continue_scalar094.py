"""Continue one receipted zero control; never replay capture or control."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time

import call_scalar002 as caller
from read_command_buffer078 import require_dispatch_baseline
from read_scalar002 import immediate_post_write


def validate_chain(proof, prior, capture_request, control_request, capture, control, journal):
    if (prior.get("status") != "stopped_without_repeating_field" or not prior.get("sampler_closed")
            or any(prior.get(k) for k in ("treatment_whole_write", "restoration_attempted", "uncertain_write"))):
        raise ValueError("prior attempt is not a closed, zero-treatment collection refusal")
    prefix = capture_request["case_id"].removesuffix("capture")
    if not prefix.endswith("-") or control_request["case_id"] != prefix + "control":
        raise ValueError("capture/control identities differ")
    for request, receipt, status in ((capture_request, capture, "observed"), (control_request, control, "written")):
        encoded = (json.dumps(request, sort_keys=True) + "\n").encode()
        if (receipt.get("request_sha256") != hashlib.sha256(encoded).hexdigest()
                or receipt.get("request") != {"field": "", "value": None, "setup_state": None, "parameters": None, **request} or receipt.get("status") != status
                or receipt.get("binary_sha256") != proof["binary_sha256"]
                or receipt.get("source_digest") != proof["source_digest"]
                or receipt["result"]["session_id"] != proof["session_id"]
                or request["expected_session_id"] != proof["session_id"]
                or request["baseline_id"] != prefix + "original"):
            raise ValueError("stored request/receipt/source/lifetime chain differs")
    baseline = capture["result"]["baseline"]
    if (control["result"]["before"] != baseline or control["result"]["committed"] != baseline
            or control["result"]["captured_baseline"] != baseline
            or baseline["Route"]["Unknown00"] != 1
            or baseline["Route"]["Arguments"] != [{"Name": 0xED8750E2, "Values": [0, 0, 0, 0]}]):
        raise ValueError("control is not the exact unchanged captured marker1/zero")
    allowed = {prefix + "capture", prefix + "control"}
    rows = [r for r in journal if r.get("case_id", "").startswith(prefix)]
    if (any(r["case_id"] not in allowed for r in rows)
            or [r for r in rows if r.get("status") == "written"] != [control]
            or [r for r in rows if r.get("status") == "observed"] != [capture]):
        raise ValueError("same-run journal already contains another command or uncertain outcome")
    return prefix


def chain(root, proof, prior_dir):
    prior = json.loads((prior_dir / "result.json").read_text())
    files = list(prior_dir.glob("*.request.json"))
    if len(files) != 2:
        raise ValueError("prior attempt contains requests beyond capture/control")
    requests = {json.loads(p.read_text())["action"] + ("-zero" if p.name.endswith("control.request.json") else ""): json.loads(p.read_text())
                for p in files}
    capture_request, control_request = requests["capture"], requests["publish-zero"]
    capture = json.loads((prior_dir / (capture_request["case_id"] + ".receipt.json")).read_text())
    control = json.loads((prior_dir / (control_request["case_id"] + ".receipt.json")).read_text())
    journal = caller.json_lines(root / "probe/receipts-saber002.jsonl")
    prefix = validate_chain(proof, prior, capture_request, control_request, capture, control, journal)
    return prefix, capture_request, control


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--root", type=Path, required=True)
    p.add_argument("--proof", type=Path, required=True)
    p.add_argument("--prior", type=Path, required=True)
    p.add_argument("--tools", type=Path, required=True)
    p.add_argument("--check-only", action="store_true")
    args = p.parse_args()
    sys.path.insert(0, str(args.tools))
    proof = json.loads(args.proof.read_text())
    prefix, captured_request, control = chain(args.root, proof, args.prior)
    control_frame = caller.written_frame(proof, control)  # Decode before any new request.
    if args.check_only:
        print(json.dumps(dict(status="stored_control_chain_and_original_S05_verified", frame=control_frame)))
        return 0
    output = args.root / "evidence/scalar-continuation094"
    output.mkdir(exist_ok=False)
    samples = output / "samples.jsonl"
    env = json.loads(Path(proof["environment_file"]).read_text())
    command = ["docker", "exec"]
    for k, v in sorted(env.items()):
        command += ["-e", k + "=" + v]
    command += [proof["client_container"], "python3", "/run/local-tools/native_reader002.py", "sample",
                "--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                "--guardian", str(proof["guardian"]), "--binding", proof["container_binding"],
                "--output", "/run/evidence/" + output.name + "/samples.jsonl", "--seconds", "55"]
    result = dict(status="started", prior=str(args.prior), control_receipt=control,
                  control_frame=control_frame, requests_skipped=[prefix+"capture", prefix+"control"],
                  actual_writes=[], observations=[], no_visible_phase_claim=True)
    written = restored = uncertain = False

    def publish(action, label, value):
        request = {k: v for k, v in captured_request.items() if k not in ("action", "case_id", "deadline_unix_milli")}
        request.update(action=action, case_id=prefix+label, deadline_unix_milli=int((time.time()+6)*1000))
        if action == "publish":
            request.update(field="/Route/Arguments", value=[dict(Name=0xED8750E2, Values=[value, 0, 0, 0])])
        return caller.exchange(args.root, proof, request, output)

    def observe(receipt, value, marker):
        frame = caller.written_frame(proof, receipt)
        result["actual_writes"].append(dict(frame=frame, receipt=receipt))
        sample = caller.await_value(samples, process, value, after=frame["frame_ts"])
        row = dict(sample=sample, frame=frame, expected_marker=marker)
        result["observations"].append(row)
        incoming = sample["incoming"]["value"]
        if incoming["route_update_marker"] != marker or incoming["applied_route_marker"] != marker:
            raise RuntimeError("observed scalar lacks its exact incoming/consumed marker")
        immediate_post_write(sample, frame["frame_ts"], value)
        row["within_half_second"] = True

    with (output/"sampler.stdout").open("xb") as stdout, (output/"sampler.stderr").open("xb") as stderr:
        process = subprocess.Popen(command, stdout=stdout, stderr=stderr)
        try:
            before = caller.await_value(samples, process, 0)
            require_dispatch_baseline(before)
            if time.time()-before["read_end_unix"] > .5 or before["incoming"]["value"]["route_update_marker"] != 1:
                raise RuntimeError("fresh same-owner marker1/cache1/scalar0 baseline required")
            result["before"] = before
            chain(args.root, proof, args.prior)  # Recheck unused identities immediately before writing.
            receipt = publish("publish", "one", 1)
            written = True
            observe(receipt, 1, 2)
            restored = True
            receipt = publish("restore", "restore", 0)
            observe(receipt, 0, 3)
            result["status"] = "qualified_scalar_0_1_0_with_consumed_markers_1_2_3"
        except caller.UncertainWrite as error:
            uncertain = True
            result.update(status="uncertain_write_no_retry", error=str(error))
        except Exception as error:
            result.update(status="refused_without_repeating_requests", error=str(error))
        finally:
            if written and not restored and not uncertain:
                try:
                    recent = [r for r in caller.json_lines(samples) if r.get("status") == "sample"]
                    if process.poll() is not None or not recent or time.time()-recent[-1]["read_end_unix"] > .5:
                        raise RuntimeError("fresh ownership unavailable for single restoration")
                    restored = True
                    observe(publish("restore", "cleanup-restore", 0), 0, 3)
                except caller.UncertainWrite as error:
                    uncertain = True
                    result["cleanup_uncertain"] = str(error)
                except Exception as error:
                    result["cleanup_error"] = str(error)
            try:
                caller.stop_sampler(process, samples, proof["client_container"], "/run/evidence/"+output.name+"/samples.jsonl")
                result["sampler_closed"] = True
            except Exception as error:
                result["sampler_cleanup_error"] = str(error)
            result.update(treatment_written=written, restoration_attempted=restored, uncertain_write=uncertain)
            (output/"result.json").write_text(json.dumps(result, indent=2)+"\n")
    print(json.dumps(dict(status=result["status"], output=str(output))))
    return 0 if result["status"].startswith("qualified_scalar_") else 1


if __name__ == "__main__":
    raise SystemExit(main())
