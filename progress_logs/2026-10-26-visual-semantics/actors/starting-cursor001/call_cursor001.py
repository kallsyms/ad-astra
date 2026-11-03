"""One-shot held Toggle cursor=count versus cursor0 native command test.

Reuses the accepted request/whole-write join. No camera, enemy vitality, shield
break, posture, mission state or native memory writes are performed here.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

DECODER_FIXTURE_SHA = "02179e948c01179cc969c76e775ac58da48f05a4549161627e817360da93b746"

class UncertainWrite(RuntimeError):
    pass


class UnqualifiedNativeRead(RuntimeError):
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
    os.replace(temporary, root / "probe/request.json")
    mutating = request["action"] in ("publish", "restore")
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        for receipt in json_lines(root / "probe/receipts.jsonl"):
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
        records = [r for r in state["records"] if (r["key"], r["variant"], r["index"]) == ("cbf226c5", 2, 10)]
        if (state["epoch"] == expected["epoch"] and state["sequence"] == expected["sensor_sequence_after"]
                and len(records) == 1):
            found.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                              epoch=state["epoch"], sequence=state["sequence"], record=records[0],
                              whole_envelope_hex=payload.hex(), body_sha256=hashlib.sha256(payload[17:]).hexdigest()))
    if len(found) != 1:
        raise RuntimeError("one exact original written F2 record is required")
    return found[0]


def native_read(proof, output, label):
    path = output / (label + ".native.json")
    if path.exists():
        raise RuntimeError("native observation path is already used")
    environment = json.loads(Path(proof["environment_file"]).read_text())
    command = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        command += ["-e", key + "=" + value]
    command += [proof["client_container"], "python3", "/run/local-tools/read_cursor001.py", "sample",
                "--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                "--guardian", str(proof["guardian"]), "--binding", proof["container_binding"],
                "--output", "/run/evidence/" + output.name + "/" + path.name]
    # Tool stdout is opaque. Only the helper's guarded JSON file is evidence.
    completed = subprocess.run(command, capture_output=True, timeout=6)
    (output / (label + ".stdout")).write_bytes(completed.stdout)
    (output / (label + ".stderr")).write_bytes(completed.stderr)
    if completed.returncode == 2 and path.exists():
        failed = json.loads(path.read_text())
        if failed.get("status") == "unqualified_read":
            raise UnqualifiedNativeRead(failed["reason"])
    if completed.returncode != 0 or not path.exists():
        raise RuntimeError("guarded native command observation refused; preserve the client")
    sample = json.loads(path.read_text())
    if (sample.get("status") != "qualified_read_only" or
            not 0 <= time.time() - sample["read_end_unix"] <= 2):
        raise RuntimeError("native command observation is stale or unqualified")
    return sample


def decoded_command(proof, receipt, frame):
    from offline_actor_record import decode_actor_record
    actor = decode_actor_record(frame["record"])
    authority = actor["authority"]
    if (authority["enabled"] is not True or authority["unknown_04"] != 0 or
            authority["unknown_05"] != 0 or
            ("generation" in authority and authority["generation"] != receipt["result"]["committed"]["Generation"])):
        raise RuntimeError("actual written actor lifetime/enums/Enabled differ")
    command = actor["authority"]["commands"]
    retained = receipt["result"]["committed"]["Commands"]
    entry = command["entries"]
    if (actor["authority_reset"] or actor["sensed_present"] or
            command["revision"] != retained["Revision"] or
            command["starting_cursor"] != retained["StartingCursor"] or len(entry) != 1 or
            entry[0]["key_schema"] != "8080079f" or entry[0]["value_schema"] != "808007b3" or
            entry[0]["fields"] != {"unknown_00": 0x1702F77D,
                                    "unknown_04": retained["Entries"][0]["Key"]["Enabled"]}):
        raise RuntimeError("actual written command differs from exact committed cursor/Toggle")
    return command


def preflight_decoder(proof):
    from offline_actor_record import decode_actor_record
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    native = NativeSchemaReader(ElfImageClient(Path(proof["native_elf"]), 0x10000))
    fields, _ = native.layout(0x80800512)
    cursor = next(field for field in fields if field.object_offset == 4)
    if cursor.has_presence or cursor.bit_width != 6:
        raise RuntimeError("native starting-cursor descriptor differs")
    fixture = Path(proof["decoder_fixture"])
    if hashlib.sha256(fixture.read_bytes()).hexdigest() != DECODER_FIXTURE_SHA:
        raise RuntimeError("actual retained command-decoder fixture differs")
    for row in json.loads(fixture.read_text())["records"]:
        command = decode_actor_record(row["record"])["authority"]["commands"]
        entry = command["entries"][0]
        if (command["revision"] != row["revision"] or command["starting_cursor"] != row["cursor"] or
                entry["fields"] != {"unknown_00": 0x1702F77D, "unknown_04": row["enabled"]}):
            raise RuntimeError("actual retained command record did not decode exactly")


def same_actor(sample, original):
    if sample["identity"] != original["identity"]:
        raise RuntimeError("native fixed actor lifetime changed")


def await_command(proof, output, label, original, revision, cursor, enabled, after):
    end = time.monotonic() + 5
    observations = []
    misses = 0
    while time.monotonic() < end:
        try:
            sample = native_read(proof, output, label + "-" + str(len(observations)))
        except UnqualifiedNativeRead as error:
            misses += 1
            observations.append(dict(status="discarded_read", reason=str(error)))
            if misses >= 8:
                raise RuntimeError("eight failed final coherence brackets; no accepted endpoint") from error
            continue
        same_actor(sample, original)
        misses = 0
        observations.append(sample)
        state = sample["command"]
        if (sample["read_start_unix"] >= after and state["applied_revision"] == revision and
                state["acknowledged_cursor"] == 1 and state["active_count"] == 1 and
                state["iterator_position"] == 1 and not state["has_current"] and
                sample["toggle"]["named_input_present"] == enabled and
                sample["toggle"]["interface_row41_selected"] == enabled):
            return observations
        time.sleep(.04)
    raise RuntimeError("no exact guarded native cursor/input endpoint in bounded window")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise RuntimeError("simple unused run identifier required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    from offline_actor_record import decode_actor_record
    from analyze_story_sensors import sensor_records
    # Import/descriptor setup and actual retained fixture validation happen
    # before capture or any field request.
    fixture = json.loads(args.proof.read_text())
    if hashlib.sha256(Path(fixture["native_elf"]).read_bytes()).hexdigest() != (
            "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"):
        raise RuntimeError("canonical native decoder ELF differs")
    preflight_decoder(fixture)
    prefix = "ACT-CURSOR-" + args.run_id
    journal = json_lines(args.root / "probe/receipts.jsonl")
    if any(row.get("case_id", "").startswith(prefix + "-") for row in journal):
        raise RuntimeError("prior request exists; no automatic capture/publication replay")
    output = args.root / "evidence" / ("cursor-" + args.run_id)
    output.mkdir(exist_ok=False)
    result = dict(status="started", writes=[], uncertain_write=False,
                  restoration_attempted=False, no_shield_or_posture_claim=True)
    proof = fixture
    block_end = time.time() + 60
    base = dict(scope="activity", domain="crota_cursor", catalog="crotas-end",
                registry=0xCBF226C5, family=2, sensor_name="sq_ultra_knight__boss",
                expected_session_id=proof["session_id"], baseline_id=prefix + "-original")
    last = None

    def request(action, label, previous=None, cursor=0, enabled=True):
        item = dict(base, case_id=prefix + "-" + label, action=action,
                    deadline_unix_milli=int(min(time.time() + 5, block_end) * 1000))
        if previous is not None:
            item["parameters"] = dict(expected_revision=previous["Revision"],
                                      expected_cursor=previous["StartingCursor"],
                                      expected_enabled=previous["Entries"][0]["Key"]["Enabled"])
        if action == "publish":
            item.update(field="/Commands", value=dict(
                Revision=previous["Revision"], StartingCursor=cursor,
                Entries=[dict(Key=dict(NameHash=0x1702F77D, Enabled=enabled),
                              Value=dict(Schema=0x808007B3))]))
        return exchange(args.root, proof, item, output)

    try:
        original = native_read(proof, output, "before")
        if original["command"]["acknowledged_cursor"] != 1 or not original["toggle"]["named_input_present"]:
            raise RuntimeError("fresh authored active Toggle baseline required")
        capture = request("capture", "capture")
        result["capture"] = capture
        captured = capture["result"]["baseline"]
        previous = captured["Commands"]
        if (previous["Revision"] != original["command"]["applied_revision"] or
                previous["StartingCursor"] != 0 or len(previous["Entries"]) != 1 or
                previous["Entries"][0]["Key"] != dict(NameHash=0x1702F77D, Enabled=True)):
            raise RuntimeError("captured server command differs from fresh native baseline")
        for label, cursor, command_enabled, expected_input in [
                ("off", 0, False, False), ("skip", 1, True, False),
                ("execute", 0, True, True), ("restore", 0, True, True)]:
            if label == "restore":
                result["restoration_attempted"] = True
            receipt = request("restore" if label == "restore" else "publish", label,
                              previous, cursor, command_enabled)
            # Preserve the actual whole-write before any later decode/read can fail.
            last = receipt
            entry = dict(label=label, receipt=receipt)
            result["writes"].append(entry)
            frame = written_frame(proof, receipt)
            entry["frame"] = frame
            command = decoded_command(proof, receipt, frame)
            entry["decoded_command"] = command
            entry["native"] = await_command(proof, output, label, original,
                command["revision"], cursor, expected_input, frame["frame_ts"])
            previous = receipt["result"]["committed"]["Commands"]
        restored = dict(last["result"]["committed"])
        restored["Commands"] = dict(restored["Commands"], Revision=captured["Commands"]["Revision"])
        if restored != captured:
            raise RuntimeError("semantic captured state not restored apart from monotonic revision")
        result["status"] = "qualified_cursor_skip_apply_and_semantic_restoration"
    except UncertainWrite as error:
        result.update(status="uncertain_write_no_retry", uncertain_write=True, error=str(error))
    except Exception as error:
        result.update(status="refused_before_field" if last is None else "guarded_endpoint_failure",
                      error=str(error))
        if last is not None and not result["restoration_attempted"]:
            try:
                current = native_read(proof, output, "cleanup-current")
                same_actor(current, original)
                expected = last["result"]["committed"]["Commands"]
                if (current["command"]["applied_revision"] != expected["Revision"] or
                        current["command"]["acknowledged_cursor"] != 1):
                    raise RuntimeError("fresh current command does not match last whole write")
                result["restoration_attempted"] = True
                receipt = request("restore", "cleanup-restore", expected)
                result["cleanup_restore"] = receipt
                frame = written_frame(proof, receipt)
                result["cleanup_restore_frame"] = frame
                command = decoded_command(proof, receipt, frame)
                result["cleanup_restore_native"] = await_command(proof, output, "cleanup-restored", original,
                    command["revision"], captured["Commands"]["StartingCursor"], True, frame["frame_ts"])
            except UncertainWrite as cleanup_error:
                result.update(uncertain_write=True, cleanup_error=str(cleanup_error))
            except Exception as cleanup_error:
                result["cleanup_error"] = str(cleanup_error)
    finally:
        result["finished_unix"] = time.time()
        (output / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], output=str(output),
                          writes=len(result["writes"]), uncertain=result["uncertain_write"])))


if __name__ == "__main__":
    main()


