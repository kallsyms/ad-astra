#!/usr/bin/env python3
"""Join the closed real pickup to complete native resource/request schemas."""
import argparse
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from analyze_collection_trial import incident
from decode_native002 import allocation, digest, field, finish, nonce
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def decode_resources(native, message):
    raw = bytes.fromhex(message["payload_hex"])
    records, allocations, quests = [], [], []
    for parent in parse_bap7b_payload(message, raw):
        for child in parent.children:
            row = dict(parent_type=parent.parent_type, parent_key=f"{parent.parent_key:016x}",
                       key=f"{child.key:016x}", token=f"{child.token:08x}",
                       bytes=len(child.payload), sha256=digest(child.payload))
            if not child.payload:
                row["tombstone"] = True
                records.append(row)
                continue
            schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
            if schema is None:
                schema = native.client.schema_handle_for_token(child.token)[0]
            bits = Bits(child.payload)
            values = native.read(bits, schema)
            row.update(schema=f"{schema:08x}", **finish(bits))
            records.append(row)
            if schema == 0x80801714:
                entry = next(v for v in values if v["offset"] == "3bd0")
                if entry["present"]:
                    allocations.append(allocation(entry["value"]))
            if schema == 0x80801732 and child.key == 0x6f53ca7150de903c:
                quests.append(dict(key=f"{child.key:016x}", raw_kind=field(values, "24"),
                                   counters=[field(v, "4") - 0x80000000
                                             for v in field(values, "88")]))
    return dict(frame=message["frame_order"], context=message["context"],
                connection=message["conn_index"], unix=message["frame_ts"],
                whole_payload_sha256=digest(raw), records=records,
                allocations=allocations, quest_updates=quests)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--state", type=Path, required=True)
    parser.add_argument("--messages", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    raw_trace = args.trace.read_bytes()
    assert len(raw_trace) == 2636148
    assert digest(raw_trace) == "09fe8568c428e0d49180f20d63c9c9ff2d595af606a1bb5cad50523bb339fc04"
    rows = [json.loads(line) for line in raw_trace.splitlines()]
    frames = {row["frame_order"]: row for row in rows if row.get("kind") == "bap_frame"}
    state_bytes = args.state.read_bytes()
    state = json.loads(state_bytes)
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert digest(elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))

    requests = [row for row in frames.values() if row["id"] == 0x0a
                and row["direction"] == "client_to_server"
                and row["payload_hex"].startswith("0259")]
    assert len(requests) == 1
    request = requests[0]
    assert request["frame_order"] == 5845 and request["context"] == 722 and request["conn_index"] == 1
    request_raw = bytes.fromhex(request["payload_hex"])
    bits = Bits(request_raw[2:])
    request_fields = native.read(bits, 0x80801757)
    request_value = dict(category=field(request_fields, "0") - 1,
                         nonce=nonce(field(request_fields, "8")), **finish(bits))
    expected_nonce = dict(source_serial=1265599312, source_character="2000000011f35ec8", allocation_id=3)
    assert request_value["nonce"] == expected_nonce and request_value["category"] == 5
    assert int(state["pickup_request"]["context_suffix"]) == request["context"]
    assert state["allocation"]["quantity"] == 1
    assert state["quest"] == dict(values=[5, 0, 0, 0, 0, 0, 0, 0], revision=3)

    completion = frames[5847]
    assert completion["id"] == 0x0b and completion["direction"] == "server_to_client"
    assert completion["conn_index"] == request["conn_index"] and completion["context"] == request["context"]
    completion_raw = bytes.fromhex(completion["payload_hex"])
    assert len(completion_raw) == 25 and completion_raw[:4] == bytes.fromhex("00c80259")
    bits = Bits(completion_raw[4:])
    values = native.read(bits, 0x808017ab)
    common = field(values, "0")
    completion_value = dict(result=field(common, "0") - 1,
                            version=field(common, "4") - 0x80000000,
                            nonce=nonce(field(values, "8")), **finish(bits))
    assert completion_value["result"] == 0
    assert completion_value["nonce"] == dict(source_serial=0, source_character="0000000000000000", allocation_id=0)

    drop_message, pickup_message = frames[4550], frames[5846]
    assert all(row["id"] == 0x7b and row["direction"] == "server_to_client"
               and row["conn_index"] == 1 for row in [drop_message, pickup_message])
    drop, pickup = (decode_resources(native, row) for row in [drop_message, pickup_message])
    assert drop["allocations"] == [dict(counter=4, slot_capacity=64, changed_slots=[
        dict(slot=0, kind_wire=35893, quantity=1, category=5, nonce=expected_nonce)])]
    assert pickup["allocations"] == [dict(counter=4, slot_capacity=64, changed_slots=[
        dict(slot=0, kind_wire=32767, quantity=0, category=0,
             nonce=dict(source_serial=0, source_character="0000000000000000", allocation_id=0))])]
    assert pickup["quest_updates"] == [dict(key="6f53ca7150de903c", raw_kind=39118,
                                           counters=[5, 0, 0, 0, 0, 0, 0, 0])]

    kill = frames[4549]
    kill_raw = bytes.fromhex(kill["payload_hex"])
    assert kill["id"] == 8 and kill["direction"] == "client_to_server"
    assert int.from_bytes(kill_raw[9:13], "big") == 0x12
    assert len(kill_raw) == 21 + int.from_bytes(kill_raw[13:17], "big")
    assert kill_raw[17:21] == bytes(4)
    # Strip the selected-account service-token envelope from the durable body.
    envelope = kill_raw[21:]
    decoded = incident(envelope)
    body = bytes.fromhex(decoded["payload_hex"])
    assert int.from_bytes(body[:4], "big") == expected_nonce["source_serial"]
    assert digest(envelope) == state["source_payload_sha256"]
    assert state["source_event_id"].endswith("/kill/4b6f8350")
    assert decoded["events"] == [606, 1484, 1893, 2396, 1990, 2633, 3044, 2125, 667]
    assert decoded["arguments"] == []
    kill_value = dict(frame=kill["frame_order"], connection=kill["conn_index"],
                      context=kill["context"], unix=kill["frame_ts"],
                      whole_payload_sha256=digest(kill_raw),
                      complete_incident_envelope_sha256=digest(envelope),
                      incident_envelope_hex=envelope.hex(),
                      events=decoded["events"], arguments=decoded["arguments"],
                      payload_bytes=len(body), payload_sha256=digest(body), source_serial=1265599312,
                      victim_combatant_hash="f0b819f4",
                      victim_role_basis="Current strict handler's bound fact and retained installed80ff58cb Vandal mapping; no new complete event-specific native schema claim.")
    selected = dict(id="quantity314-actual-messages407", closed_trace_sha256=digest(raw_trace),
                    raw_trace_private_archive="runtime405/runtime405.tar#persistent/evidence/server/traces/decrypted_bap.jsonl",
                    kill=kill_value, drop=drop_message, request=request,
                    publication=pickup_message, completion=completion)
    args.messages.write_text(json.dumps(selected, indent=2) + "\n")
    nonempty = sum(not row.get("tombstone", False) for phase in [drop, pickup] for row in phase["records"])
    assert nonempty == 47
    proof = dict(id="quantity314-actual-native-proof408", actual_runtime=True,
                 selected_messages_sha256=digest(args.messages.read_bytes()),
                 closed_trace_bytes=len(raw_trace), closed_trace_sha256=digest(raw_trace),
                 final_state_sha256=digest(state_bytes), canonical_elf_sha256=digest(elf.read_bytes()),
                 schema_address_delta=0x10000,
                 canonical_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
                 total_actual0259_requests=1, nonempty_bodies_completely_consumed=nonempty,
                 all_remaining_body_request_completion_bits_zero=True,
                 kill=kill_value, drop=drop, request=dict(frame=5845, context=722, connection=1, **request_value),
                 pickup=pickup, completion=dict(frame=5847, context=722, connection=1, **completion_value),
                 limits=["Fresh real personal kill/allocation/pickup. Counter4 baseline is separately source/DB/UI joined; retained old quantity4 is supporting history only.",
                         "Allocation counter4 is its identity allocator, separate from original quest4→5 objective credit.",
                         "The complete incident envelope is independently consumed and hashed to the bound fact. Event-specific body semantics reuse the unchanged strict handler/retained content route; applying the retained8-event80803021 template to this9-event body refused and is not a claimed full native decode.",
                         "Wire Quantity is the native allocation carrier; persisted original binding supplies credit1. No new independent native quantity arithmetic, physical multiplicity, isolated-pixel causality or result1 semantics."])
    args.output.write_text(json.dumps(proof, indent=2) + "\n")
    print(json.dumps(dict(nonempty_bodies=nonempty, phase_records=[len(drop["records"]), len(pickup["records"])],
                          request_frame=5845, publication_frame=5846, completion_frame=5847,
                          native_proof_sha256=digest(args.output.read_bytes()))))


if __name__ == "__main__":
    main()
