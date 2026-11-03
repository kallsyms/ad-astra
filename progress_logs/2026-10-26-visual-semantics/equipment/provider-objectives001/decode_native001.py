#!/usr/bin/env python3
"""Decode complete producer bodies and join only the accepted root6 endpoint."""

import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


class Native(NativeSchemaReader):
    def __init__(self, client):
        super().__init__(client)
        fields, _ = self.layout(0x80801732)
        self.counter_handle = fields[6].nested_handle
        self.counter_spans = []

    def read(self, reader, handle, count=None, depth=0):
        start = reader.nbit
        value = super().read(reader, handle, count, depth)
        if handle == self.counter_handle:
            self.counter_spans.append((start, reader.nbit))
        return value


def bits(data, start, end):
    return "".join(str((data[bit // 8] >> (7 - bit % 8)) & 1)
                   for bit in range(start, end))


def parse_whole(data):
    count, = struct.unpack_from(">I", data)
    position, children = 4, []
    for _ in range(count):
        parent, key, sequence, flags, child_count = struct.unpack_from(">IQIBI", data, position)
        position += 21
        assert parent == 4 and flags == 0
        for _ in range(child_count):
            token, child, length = struct.unpack_from(">IQI", data, position)
            position += 16
            body = data[position:position + length]
            assert len(body) == length
            position += length
            children.append({"parent_type": parent, "parent_key": f"{key:016x}",
                             "sequence": sequence, "token": f"{token:08x}",
                             "key": f"{child:016x}", "body_hex": body.hex()})
    assert position == len(data)
    return children


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    with elf.open("rb") as stream:
        elf_sha = hashlib.file_digest(stream, "sha256").hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = Native(ElfImageClient(elf, 0x10000))
    records = json.loads((OWN / "producer-records001.json").read_text())
    summaries, body_count = {}, 0
    for record in records:
        if record["case"] == "missing-counter-refused":
            assert record["refused_item_without_counter_fabrication"] and record["db_progress"] == []
            continue
        payload = bytes.fromhex(record["whole_payload_hex"])
        children = parse_whole(payload)
        assert children == record["children"]
        summary = {"whole_payload_sha256": hashlib.sha256(payload).hexdigest(),
                   "whole_payload_bytes": len(payload), "bodies": []}
        for child in children:
            handle = {"eb4b8439": 0x80801714, "0eb6ac38": 0x80801732,
                      "b5df2907": 0x808018C7}[child["token"]]
            body = bytes.fromhex(child["body_hex"])
            reader = Reader(body)
            native.counter_spans.clear()
            fields = native.read(reader, handle)
            consumed = reader.nbit
            padding = len(body) * 8 - consumed
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            summary["bodies"].append({"token": child["token"], "key": child["key"],
                                      "bytes": len(body), "consumed_bits": consumed,
                                      "zero_padding_bits": padding,
                                      "sha256": hashlib.sha256(body).hexdigest()})
            body_count += 1
            if child["token"] == "eb4b8439" and fields[3]["present"]:
                matches = []
                for slot, row in enumerate(fields[3]["value"][1]["value"]):
                    values = row[0]["value"]
                    if values[1]["value"] == int(record["target_key"], 16):
                        matches.append({"slot": slot, "kind": values[0]["value"],
                                        "key": f"{values[1]['value']:016x}",
                                        "count": values[2]["value"] - 0x80000000})
                assert len(matches) == 1
                summary["selected_reference"] = matches[0]
                assert matches[0]["kind"] == 0x9738 and matches[0]["count"] == 1
            if child["token"] == "0eb6ac38" and child["key"] == record["target_key"]:
                assert fields[0]["value"] == int(record["target_key"], 16)
                assert fields[3]["value"] == 0x9738
                values = [row[0]["value"] - 0x80000000 for row in fields[6]["value"]]
                assert values == record["expected_values"] == record["db_progress"][0]["values"]
                assert len(native.counter_spans) == 1
                start, end = native.counter_spans[0]
                assert end - start == 256
                summary.update(target_kind=0x9738, target_key=record["target_key"],
                               root6_values=values, root6_bit_span=[start, end],
                               root6_data_bits=bits(body, start, end),
                               target_complete_body_sha256=hashlib.sha256(body).hexdigest())
        assert "root6_values" in summary and "selected_reference" in summary
        assert record["retry_idempotent"] and record["restart_full_publication_equal"]
        provider = json.loads(record["provider_json"])
        summary["provider_input_order_reversed"] = record["provider_array_reversed"]
        summary["provider_input_sha256"] = hashlib.sha256(record["provider_json"].encode()).hexdigest()
        assert provider  # The actual JSON input is retained alongside its output.
        summaries[record["case"]] = summary
    assert summaries["B-reversed"]["root6_data_bits"] == summaries["B-canonical"]["root6_data_bits"]
    assert summaries["B-reversed"]["target_complete_body_sha256"] == summaries["B-canonical"]["target_complete_body_sha256"]
    historical_path = REPO / "progress_logs/2026-10-26-visual-semantics/equipment/re-quest-objectives-001/historical-native-publications.json"
    historical = json.loads(historical_path.read_text())
    joins = []
    for order, current_case in [(1294, "A-reversed"), (1411, "B-reversed"), (3735, "B-reversed")]:
        frame = next(row for row in historical["frames"] if row["frame_order"] == order)
        body = bytes.fromhex(frame["body_hex"])
        assert hashlib.sha256(body).hexdigest() == frame["body_sha256"]
        reader = Reader(body)
        native.counter_spans.clear()
        fields = native.read(reader, 0x80801732)
        padding = len(body) * 8 - reader.nbit
        assert 0 <= padding <= 7 and reader.u(padding) == 0
        assert len(native.counter_spans) == 1
        start, end = native.counter_spans[0]
        values = [row[0]["value"] - 0x80000000 for row in fields[6]["value"]]
        assert values == summaries[current_case]["root6_values"]
        assert bits(body, start, end) == summaries[current_case]["root6_data_bits"]
        joins.append({"historical_frame": order, "body_sha256": frame["body_sha256"],
                      "current_case": current_case, "same_root6_256bits": True,
                      "values": values, "historical_other_roots_not_inherited": True})
    result = {"status": "complete_current_native_decode_and_exact_historical_root6_join_passed",
              "canonical_elf_sha256": elf_sha,
              "canonical_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
              "producer_records_sha256": hashlib.sha256((OWN / "producer-records001.json").read_bytes()).hexdigest(),
              "complete_current_bodies": body_count, "summaries": summaries,
              "historical_native_receipt_sha256": hashlib.sha256(historical_path.read_bytes()).hexdigest(),
              "exact_root6_joins": joins,
              "limits": ["No new native/UI trial. Current import/publication is offline; visible endpoint is the separately accepted historical Essential Elements pair.",
                         "Provider hash mapping/order role only. No earned progress, automatic completion/rewards, arbitrary objectives or new causal alias.",
                         "Historical malformed initial155B baseline is excluded. Only three fully consumed measured deltas are reused.",
                         "Current full155B target bodies are independently fully consumed. Root5 ValueSelectors has no new semantic qualification."]}
    output = OWN / "native-decode001.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(output, hashlib.sha256(output.read_bytes()).hexdigest(), "complete_bodies", body_count)


if __name__ == "__main__":
    main()
