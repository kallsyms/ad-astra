#!/usr/bin/env python3
"""Join actual filter062 S05 authority records to completed writer receipts."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from decode_writer062 import field


def decode_model(reader, bits):
    if (bits.u(1), bits.u(1)) != (1, 1):
        raise ValueError("full reset/authority framing required")
    full = reader.read(bits, 0x80800750)
    vector = field(full, "0")
    if field(vector, "0") != 2:
        raise ValueError("two predicates required")
    predicates = []
    for entry in field(vector, "10"):
        tagged = field(entry, "30")
        values = tagged["fields"]
        operation = field(values, "0") - 1
        if tagged["handle"] == "808008f2":
            predicates.append(dict(Operation=operation))
        elif tagged["handle"] == "8080046e":
            reference = field(values, "4")
            predicates.append(dict(Operation=operation, Inside=bool(field(values, "1")),
                                   Volume=dict(Registry=field(reference, "0"),
                                               Family=field(reference, "4") - 1,
                                               Index=field(reference, "6") - 32768)))
        else:
            raise ValueError("unexpected predicate kind")
    return dict(Predicates=predicates), full


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--receipts", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    digest = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    elf_hash = digest(args.elf)
    if elf_hash != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise ValueError("unqualified native ELF")
    receipts = [json.loads(line) for line in args.receipts.read_text().splitlines()]
    written = [row for row in receipts if row["status"] == "written"]
    cases = ["setup-Inside-true", "order-A", "order-B", "order-A2", "operation-A",
             "operation-B", "operation-A2", "volume-A", "volume-B"]
    if [row["case_id"] for row in written] != ["FILTER062-" + case for case in cases]:
        raise ValueError("actual writer sequence differs")
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    actual = []
    for row in map(json.loads, args.trace.read_text().splitlines()):
        if row.get("direction") != "server_to_client" or row.get("id") != 9:
            continue
        payload = bytes.fromhex(row["payload_hex"])
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
            continue
        if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
            raise ValueError("incomplete original S05 envelope")
        stream = sensor_records(payload[17:], True)
        selected = [record for record in stream["records"]
                    if (record["key"], record["variant"], record["index"]) == ("f72adf7f", 33, 94)]
        if not selected or stream["sequence"] < written[0]["result"]["sensor_sequence_after"]:
            continue
        record, = selected
        if [(item["variant"], item["index"]) for item in stream["records"]] != [(33, 94), (15, 0)]:
            raise ValueError("unexpected companion authority")
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        model, full = decode_model(reader, bits)
        if bits.pos != record["bits"] or bits.pos != 132:
            raise ValueError("native authority was not completely consumed")
        padding = len(bytes.fromhex(record["payload_hex"])) * 8 - bits.pos
        if not 0 <= padding < 8 or (padding and bits.u(padding)):
            raise ValueError("nonzero/excess native padding")
        receipt = written[len(actual)]
        result = receipt["result"]
        if (stream["sequence"] != result["sensor_sequence_after"] or
                row["context"] != result["response_context_after"] or
                model != result["committed"] or model != result["requested_filter"] or
                record["payload_hex"][1:] != result["retained_record_hex"][1:]):
            raise ValueError("original wire/whole-writer/model join differs")
        # The live envelope starts with reset=true. The receipt's independent
        # re-encoding starts with reset=false; compare all other authority bits.
        live_bits = format(int(record["payload_hex"], 16), "0136b")[:132]
        receipt_bits = format(int(result["retained_record_hex"], 16), "0136b")[:132]
        if live_bits[1:] != receipt_bits[1:] or (live_bits[0], receipt_bits[0]) != ("1", "0"):
            raise ValueError("unexpected receipt/reset difference")
        actual.append(dict(case_id=receipt["case_id"], frame=row["frame_order"],
                           connection=row["conn_index"], frame_unix=row["frame_ts"],
                           response_context=row["context"], sequence=stream["sequence"],
                           record=record, model=model, full_native_fields=full,
                           original_S05_body_hex=payload[17:].hex(),
                           original_frame_sha256=hashlib.sha256(payload).hexdigest(),
                           request_sha256=receipt["request_sha256"],
                           receipt=receipt))
    if len(actual) != len(written):
        raise ValueError("missing/duplicate original authority")
    result = dict(status="nine complete original S05 authorities joined; no automatic visual grade",
                  elf_sha256=elf_hash, trace_sha256=digest(args.trace),
                  receipts_sha256=digest(args.receipts), records=actual,
                  reset_limit="Live reset=true versus receipt re-encode reset=false; remaining131bits exact.")
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(records=len(actual), exact_models=True, complete_authorities=True)))


if __name__ == "__main__":
    main()
