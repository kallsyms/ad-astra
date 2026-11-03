#!/usr/bin/env python3
"""One bounded scalar block over existing private requests and native samples."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

from read_scalar002 import immediate_post_write
from read_command_buffer078 import require_dispatch_baseline


class UncertainWrite(RuntimeError):
    pass


def json_lines(path):
    if not path.exists():
        return []
    data = path.read_text()
    result = []
    for index, line in enumerate(data.splitlines()):
        try:
            result.append(json.loads(line))
        except json.JSONDecodeError:
            if index != len(data.splitlines()) - 1 or data.endswith("\n"):
                raise
    return result


def exchange(root, proof, request, output, seconds=7):
    label = request["case_id"]
    body = (json.dumps(request, sort_keys=True) + "\n").encode()
    digest = hashlib.sha256(body).hexdigest()
    (output / (label + ".request.json")).write_bytes(body)
    temporary = root / "probe" / (label + ".tmp")
    with temporary.open("xb") as stream:
        stream.write(body)
        stream.flush()
        os.fsync(stream.fileno())
    os.replace(temporary, root / "probe/request-saber002.json")
    mutating = request["action"] in ("publish", "restore")
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        for receipt in json_lines(root / "probe/receipts-saber002.jsonl"):
            if receipt.get("case_id") != label or receipt.get("status") == "planned":
                continue
            (output / (label + ".receipt.json")).write_text(json.dumps(receipt, indent=2) + "\n")
            if (receipt.get("request_sha256") != digest
                    or receipt.get("binary_sha256") != proof["binary_sha256"]
                    or receipt.get("source_digest") != proof["source_digest"]):
                raise UncertainWrite("receipt source/request identity differs")
            if receipt.get("status") == "publication_error_state_may_be_uncertain":
                raise UncertainWrite("writer failed; no automatic retry or restoration")
            wanted = "written" if mutating else "observed"
            if receipt.get("status") != wanted or not isinstance(receipt.get("result"), dict):
                raise RuntimeError("request refused: " + str(receipt.get("error")))
            return receipt
        time.sleep(.025)
    if mutating:
        raise UncertainWrite("publication receipt expired; do not repeat the field command")
    raise RuntimeError("read-only request expired")


def written_frame(proof, receipt):
    """Join the actual whole S05 by connection, epoch, sequence and exact F2."""
    from analyze_story_sensors import sensor_records
    expected = receipt["result"]
    found = []
    for row in json_lines(Path(proof["trace_path"])):
        if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client"
                or row.get("conn_index") != proof["activity_connection"] or row.get("id") != 9):
            continue
        payload = bytes.fromhex(row.get("payload_hex", ""))
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
            continue
        length = int.from_bytes(payload[13:17], "big")
        if len(payload) != 17 + length:
            raise RuntimeError("S05 outer envelope is incomplete")
        state = sensor_records(payload[17:], include_payload=True)
        records = [r for r in state["records"] if (r["key"], r["variant"], r["index"]) == ("d420fc29", 2, 56)]
        if (state["epoch"] == expected["epoch"] and state["sequence"] == expected["sensor_sequence_after"]
                and len(records) == 1):
            found.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                              epoch=state["epoch"], sequence=state["sequence"], record=records[0]))
    if len(found) != 1:
        raise RuntimeError("one exact original written F2 record is required")
    return found[0]


def await_value(samples, process, value, after=0, seconds=4):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        if process.poll() is not None:
            raise RuntimeError("owned native sampler stopped; preserve the client and refuse the next field")
        candidates = [r for r in json_lines(samples) if r.get("status") == "sample"
                      and r.get("value") == value and r["read_start_unix"] >= after]
        if candidates:
            return candidates[0] if after else candidates[-1]
        time.sleep(.025)
    raise RuntimeError("no guarded same-owner scalar value in the bounded observation")


def stop_sampler(process, samples, container, container_output):
    samples.with_suffix(".stop").write_text("owned caller finished\n")
    try:
        process.wait(timeout=3)
        return
    except subprocess.TimeoutExpired:
        pass
    # Docker CLI termination alone does not reliably stop the in-container
    # child. Target only our Python PID with exact start time and output argv.
    cleanup = '''import json,os,pathlib,signal,sys
output=pathlib.Path(sys.argv[1]);record=json.loads((output.parent/'sampler-process.json').read_text())
assert record['output']==str(output) and record['script']=='native_reader002.py'
p=pathlib.Path('/proc')/str(record['pid'])
if p.exists():
 fields=(p/'stat').read_text().rsplit(')',1)[1].split()
 argv=(p/'cmdline').read_bytes().split(bytes([0]))
 assert int(fields[19])==record['start_ticks'] and str(output).encode() in argv
 assert any(pathlib.Path(arg.decode()).name=='native_reader002.py' for arg in argv if arg)
 os.kill(record['pid'],signal.SIGTERM)
'''
    subprocess.run(["docker", "exec", container, "python3", "-c", cleanup, container_output],
                   check=True, capture_output=True, timeout=4)
    process.wait(timeout=3)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise ValueError("simple unique run ID required")
    sys.path.insert(0, str(args.tools))
    proof = json.loads(args.proof.read_text())
    output = args.root / "evidence" / ("scalar-" + args.run_id)
    output.mkdir(exist_ok=False)
    samples = output / "samples.jsonl"
    environment = json.loads(Path(proof["environment_file"]).read_text())
    command = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        command += ["-e", key + "=" + value]
    command += [proof["client_container"], "python3", "/run/local-tools/native_reader002.py", "sample",
                "--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                "--guardian", str(proof["guardian"]), "--binding", proof["container_binding"],
                "--output", "/run/evidence/" + output.name + "/samples.jsonl", "--seconds", "55"]
    prefix = "ACTORS-SABER-SCALAR-" + args.run_id
    session = proof["session_id"]
    base = dict(scope="activity", domain="saber_scalar", catalog="fallen-saber", registry=0xD420FC29,
                family=2, sensor_name="test_squad_anchor__ultra", expected_session_id=session,
                baseline_id=prefix + "-original")
    result = dict(status="started", actual_writes=[], immediate=[], no_visible_phase_claim=True)
    uncertain = False
    treatment_written = False
    restore_attempted = False

    def request(action, label, value=None):
        item = dict(base, case_id=prefix + "-" + label, action=action,
                    deadline_unix_milli=int((time.time() + 6) * 1000))
        if action == "publish":
            item.update(field="/Route/Arguments", value=[dict(Name=0xED8750E2, Values=[value, 0, 0, 0])])
        return exchange(args.root, proof, item, output)

    def publish(action, label, value):
        if action == "publish":
            require_dispatch_baseline(await_value(samples, process, 0))
        receipt = request(action, label, value)
        frame = written_frame(proof, receipt)
        result["actual_writes"].append(dict(label=label, frame=frame, receipt=receipt))
        sample = await_value(samples, process, value, after=frame["frame_ts"])
        try:
            immediate_post_write(sample, frame["frame_ts"], value)
            immediate = True
        except RuntimeError:
            immediate = False
        result["immediate"].append(dict(label=label, sample=sample, within_half_second=immediate))
        return receipt

    with (output / "sampler.stdout").open("xb") as stdout, (output / "sampler.stderr").open("xb") as stderr:
        # Opaque subprocess output is retained, never parsed as a tool-result
        # envelope. Evidence comes from the guarded sampler's own JSONL file.
        process = subprocess.Popen(command, stdout=stdout, stderr=stderr)
        try:
            before = await_value(samples, process, 0)
            if time.time() - before["read_end_unix"] > .5:
                raise RuntimeError("fresh native zero required before capture")
            require_dispatch_baseline(before)
            result["capture"] = request("capture", "capture")
            publish("publish", "control", 0)
            # A written receipt is authoritative transport evidence even if a
            # later collection step fails. Keep its flag before decoding/reads.
            require_dispatch_baseline(await_value(samples, process, 0))
            receipt = request("publish", "one", 1)
            treatment_written = True
            frame = written_frame(proof, receipt)
            result["actual_writes"].append(dict(label="one", frame=frame, receipt=receipt))
            sample = await_value(samples, process, 1, after=frame["frame_ts"])
            try:
                immediate_post_write(sample, frame["frame_ts"], 1)
                immediate = True
            except RuntimeError:
                immediate = False
            result["immediate"].append(dict(label="one", sample=sample, within_half_second=immediate))
            restore_attempted = True
            publish("restore", "restore", 0)
            result["status"] = ("qualified_scalar_application_and_restoration"
                                if all(row["within_half_second"] for row in result["immediate"])
                                else "observed_scalar_values_outside_immediacy_bound")
        except UncertainWrite as error:
            uncertain = True
            result.update(status="uncertain_write_no_retry", error=str(error))
        except Exception as error:
            result.update(status="stopped_without_repeating_field", error=str(error))
        finally:
            if treatment_written and not restore_attempted and not uncertain:
                try:
                    # Only a known whole write and a fresh owned native sample
                    # permit this single captured restoration attempt.
                    recent = [r for r in json_lines(samples) if r.get("status") == "sample"]
                    if process.poll() is not None or not recent or time.time() - recent[-1]["read_end_unix"] > .5:
                        raise RuntimeError("fresh native ownership unavailable for restoration")
                    restore_attempted = True
                    publish("restore", "cleanup-restore", 0)
                except UncertainWrite as error:
                    uncertain = True
                    result.update(status="uncertain_cleanup_write_no_retry", cleanup_error=str(error))
                except Exception as error:
                    result["cleanup_error"] = str(error)
            try:
                stop_sampler(process, samples, proof["client_container"],
                             "/run/evidence/" + output.name + "/samples.jsonl")
                result["sampler_closed"] = True
            except Exception as error:
                result["sampler_closed"] = False
                result["sampler_cleanup_error"] = str(error)
                result["status"] = "sampler_cleanup_requires_owned_process_check"
    result.update(treatment_whole_write=treatment_written, restoration_attempted=restore_attempted,
                  uncertain_write=uncertain,
                  sampler_command=command, live_client_and_server_stopped=False)
    (output / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], output=str(output))))
    return 0 if result["status"] == "qualified_scalar_application_and_restoration" else 1


if __name__ == "__main__":
    raise SystemExit(main())
