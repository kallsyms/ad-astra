#!/usr/bin/env python3
"""Read preserved native C2A subtype4 selection pairs using the existing parser."""
import argparse
import hashlib
import json
from pathlib import Path
import sys
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_bap_activity_launches import parse_proto_fields, bytes_field, varint_field

p = argparse.ArgumentParser()
p.add_argument("--trace", type=Path, required=True)
p.add_argument("--output", type=Path, required=True)
a = p.parse_args()
rows = [json.loads(line) for line in a.trace.open() if line.strip()]
frames = [row for row in rows if row.get("kind") == "bap_frame"]
selections = []
for row in frames:
    if row.get("id") != 0x2A or row.get("direction") not in ("client_to_server", "C>S"):
        continue
    payload = bytes.fromhex(row["payload_hex"])
    fields = parse_proto_fields(payload)
    subtype = varint_field(fields, 2)
    selection = bytes_field(fields, 11)
    if not subtype or subtype.value != 4 or not selection or not selection.body:
        continue
    inner = parse_proto_fields(selection.body)
    assert sorted(x.number for x in inner) == [1, 2] and all(x.wire == 0 for x in inner)
    activity, category = varint_field(inner, 1).value, varint_field(inner, 2).value
    assert 0 < activity <= 0xffffffff and 0 < category <= 0xffffffff
    order = row.get("frame_order", row.get("frame"))
    connection = row.get("conn_index")
    context = row.get("context")
    responses = [r for r in frames if r.get("id") == 0x2B and r.get("direction") in ("server_to_client", "S>C")
                 and r.get("conn_index") == connection and r.get("context") == context
                 and r.get("frame_order", -1) > order]
    response = responses[0] if responses else None
    selections.append({"frame":order,"connection":connection,"context":context,"frame_ts":row.get("frame_ts"),
                       "outer_payload_bytes":len(payload),"outer_payload_sha256":hashlib.sha256(payload).hexdigest(),
                       "subtype":4,"selection_raw_hex":selection.body.hex(),
                       "ActivityHash":activity,"ActivityHash_hex":f"{activity:08x}",
                       "ActivityType":category,"ActivityType_hex":f"{category:08x}",
                       "matching_response":None if response is None else {
                           "frame":response["frame_order"],"frame_ts":response.get("frame_ts"),
                           "status_prefix_hex":response["payload_hex"][:4],
                           "payload_sha256":hashlib.sha256(bytes.fromhex(response["payload_hex"])).hexdigest()}})
result = {"trace":str(a.trace),"trace_bytes":a.trace.stat().st_size,
          "trace_sha256":hashlib.sha256(a.trace.read_bytes()).hexdigest(),
          "parser":"existing analyze_bap_activity_launches.parse_proto_fields; full payload consumption",
          "selections":selections,"no_runtime_or_mutation":True}
with a.output.open("x") as output:
    json.dump(result,output,indent=2)
    output.write("\n")
print(json.dumps(result))

