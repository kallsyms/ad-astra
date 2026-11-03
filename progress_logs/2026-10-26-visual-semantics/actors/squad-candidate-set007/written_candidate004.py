"""Join the original complete whole S05 for one exact CandidateSet publication."""
import hashlib
from pathlib import Path
from call_support009 import json_lines


def written_frame(proof, receipt):
    from analyze_story_sensors import sensor_records
    expected = receipt["result"]
    matches = []
    for row in json_lines(Path(proof["trace_path"])):
        if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client"
                or row.get("conn_index") != proof["activity_connection"] or row.get("id") != 9):
            continue
        packet = bytes.fromhex(row.get("payload_hex", ""))
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        if len(packet) != 17 + int.from_bytes(packet[13:17], "big"):
            raise RuntimeError("incomplete actual whole S05 envelope")
        state = sensor_records(packet[17:], include_payload=True)
        selected = [record for record in state["records"] if
                    (record["key"], record["variant"], record["index"]) == ("cbf226c5", 1, 31)]
        if (state["epoch"] == expected["epoch"] and state["sequence"] == expected["sensor_sequence_after"]
                and len(selected) == 1):
            matches.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                                context=row["context"], epoch=state["epoch"], sequence=state["sequence"],
                                record=selected[0], whole_envelope_hex=packet.hex(),
                                body_sha256=hashlib.sha256(packet[17:]).hexdigest()))
    if len(matches) != 1:
        raise RuntimeError("one exact actual whole written F1 frame required")
    return matches[0]

