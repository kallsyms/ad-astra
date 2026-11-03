#!/usr/bin/env python3
"""One bounded physical door block over existing private requests and native samples."""

import hashlib
import json
import os
from pathlib import Path
import time



class UncertainWrite(RuntimeError):
    pass


class KnownNonwriteRefusal(RuntimeError):
    """Exact matching server receipt explicitly refused before publication."""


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
    mutating = request["action"] in ("publish", "restore")
    # From the visibility boundary onward, an exception can conceal a whole
    # write. Only a validated success or explicit prepublication refusal clears
    # that uncertainty; cleanup must never guess that the predecessor remains.
    try:
        os.replace(temporary, root / "probe/request.json")
        end = time.monotonic() + seconds
        while time.monotonic() < end:
            for receipt in json_lines(root / "probe/receipts.jsonl"):
                if receipt.get("case_id") != label or receipt.get("status") == "planned":
                    continue
                if (receipt.get("request_sha256") != digest
                        or receipt.get("binary_sha256") != proof["binary_sha256"]
                        or receipt.get("source_digest") != proof["source_digest"]):
                    raise UncertainWrite("receipt source/request identity differs")
                (output / (label + ".receipt.json")).write_text(json.dumps(receipt, indent=2) + "\n")
                if (receipt.get("status") == "rejected" and receipt.get("result") is None
                        and receipt.get("request") == request
                        and isinstance(receipt.get("started_unix_milli"), int)
                        and isinstance(receipt.get("finished_unix_milli"), int)
                        and receipt["finished_unix_milli"] >= receipt["started_unix_milli"]):
                    raise KnownNonwriteRefusal("server refused before publication: " + str(receipt.get("error")))
                wanted = "written" if mutating else "observed"
                result = receipt.get("result")
                if receipt.get("status") != wanted or not isinstance(result, dict):
                    raise UncertainWrite("receipt does not establish a complete writer outcome")
                if mutating and not all(key in result for key in ("committed", "epoch", "sensor_sequence_after")):
                    raise UncertainWrite("written receipt lacks exact committed writer context")
                return receipt
            time.sleep(.025)
        raise TimeoutError("publication receipt expired")
    except KnownNonwriteRefusal:
        raise
    except BaseException as error:
        if mutating:
            raise UncertainWrite("post-submission outcome uncertain; no subsequent publication: " + str(error)) from error
        raise


def written_frame(proof, receipt):
    """Join the actual whole S05 by connection, epoch, sequence and exact F4."""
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
        records = [r for r in state["records"] if (r["key"], r["variant"], r["index"]) == ("9d6d5f70", 4, 46)]
        if (state["epoch"] == expected["epoch"] and state["sequence"] == expected["sensor_sequence_after"]
                and len(records) == 1):
            found.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                              epoch=state["epoch"], sequence=state["sequence"], record=records[0],
                              whole_envelope_hex=payload.hex(),
                              body_sha256=hashlib.sha256(payload[17:]).hexdigest()))
    if len(found) != 1:
        raise RuntimeError("one exact original written F4 record is required")
    return found[0]

