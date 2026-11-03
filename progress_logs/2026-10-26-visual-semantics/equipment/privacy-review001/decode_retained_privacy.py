#!/usr/bin/env python3
"""Minimize the retained September 16 privacy event without exporting peer auth.

The input traces contain live peer credentials. Only compact public records,
scalar join policy, hashes, and equality/difference metadata leave this reader.
"""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader, read_fields
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def changed_bits(before, after):
    if len(before) != len(after):
        raise ValueError("record lengths differ")
    return [i * 8 + bit for i, (a, b) in enumerate(zip(before, after))
            for bit in range(8) if (a ^ b) & (0x80 >> bit)]


def changed_paths(before, after, path="root"):
    if isinstance(before, list) and isinstance(after, list):
        if len(before) != len(after):
            return [path + ".length"]
        return [p for i, (a, b) in enumerate(zip(before, after))
                for p in changed_paths(a, b, f"{path}.{i}")]
    if isinstance(before, dict) and isinstance(after, dict):
        if before.keys() != after.keys():
            return [path + ".keys"]
        return [p for k in before if k != "offset"
                for p in changed_paths(before[k], after[k], path + "." + k)]
    return [path] if before != after else []


def merge(previous, update):
    if not isinstance(update, list):
        return copy.deepcopy(update)
    result = copy.deepcopy(previous) if previous is not None else [None] * len(update)
    for i, field in enumerate(update):
        if field["present"]:
            old = result[i]["value"] if result[i] is not None else None
            result[i] = dict(field, value=merge(old, field["value"]))
    return result


def public_state(fields):
    policy = fields[0]["value"]
    return {
        "presence": [f["present"] for f in fields],
        "policy_presence": fields[0]["present"],
        "policy": {
            "PublicSlots": policy[0]["value"] - 128,
            "FriendSlots": policy[1]["value"] - 128,
            "Privacy": policy[2]["value"] - 1,
            "Privacy_wire_code": policy[2]["value"],
            "BlockingFlags": policy[3]["value"],
        },
        "Unknown04": fields[1]["value"] - 0x80000000,
        "Unknown04_wire_code": fields[1]["value"],
        "Unknown08": fields[2]["value"] - 128,
        "Unknown08_wire_code": fields[2]["value"],
    }


def metadata(row, line):
    return {"line_1based": line, **{k: row[k] for k in
            ("direction", "id", "context", "frame_ts", "frame_order", "conn_index")}}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace-dir", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    client = ElfImageClient(args.elf, 0x10000)
    decoder = NativeSchemaReader(client)
    expected_elf = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    if sha(client.data) != expected_elf:
        raise ValueError("unqualified executable")
    schemas = []
    for handle in (0x80801810, 0x808018db, 0x808018e5, 0x8080193c, 0x808018dd):
        _, root = client.schema_root_for_handle(handle)
        schemas.append({"handle": f"{handle:08x}", "root": f"{root:08x}",
                        "fields": [vars(f) for f in read_fields(client, root)]})

    traces = {}
    for name in ("connection-000.bap.jsonl", "connection-001.bap.jsonl"):
        path = args.trace_dir / name
        traces[name] = [json.loads(line) for line in path.read_text().splitlines()]

    samples = []
    state = None
    rows = traces["connection-001.bap.jsonl"]
    for line, row in enumerate(rows, 1):
        if row.get("id") != 0x7b or row["direction"] != "server_to_client":
            continue
        payload = bytes.fromhex(row["payload_hex"])
        for parent in parse_bap7b_payload(row, payload):
            if parent.parent_type != 2 or parent.parent_key != 0x4000000007bad13f:
                continue
            for child_index, child in enumerate(parent.children):
                if child.token != 0xe274e8af or child.key != 0x200000000ef35ec8:
                    continue
                reader = Reader(child.payload)
                fields = decoder.read(reader, 0x80801810)
                padding = reader.remaining()
                if padding and reader.u(padding):
                    raise ValueError("nonzero compact padding")
                state = merge(state, fields)
                if (line, child_index) not in ((132, 5), (189, 0)):
                    continue
                if not all(f["present"] for f in fields[4]["value"]):
                    raise ValueError("selected record omits public companion")
                samples.append({**metadata(row, line),
                    "parent_type": parent.parent_type,
                    "parent_key": f"{parent.parent_key:016x}",
                    "sequence": parent.sequence,
                    "child_index": child_index,
                    "child_token": f"{child.token:08x}",
                    "child_key": f"{child.key:016x}",
                    "envelope_sha256": sha(payload),
                    "body_hex": child.payload.hex(),
                    "body_sha256": sha(child.payload),
                    "body_bytes": len(child.payload),
                    "consumed_bits": reader.nbit - padding,
                    "padding_bits": padding,
                    "root_field_presence": [f["present"] for f in fields],
                    "public_join_state": public_state(fields[4]["value"]),
                    "merged_activity_index": state[1]["value"] - 0x8000,
                    "merged_class": state[2]["value"] - 128,
                })
        if line == 189:
            break
    if len(samples) != 2:
        raise ValueError("expected exact before/after compact pair")

    host_reports = []
    host_values = []
    host_raw = []
    for line in (174, 192):
        row = traces["connection-000.bap.jsonl"][line - 1]
        envelope = bytes.fromhex(row["payload_hex"])
        if row["id"] != 0xa or envelope[:2] != b"\x02\xbe":
            raise ValueError("expected exact native participation report")
        reader = Reader(envelope[2:])
        fields = decoder.read(reader, 0x8080193c)
        consumed = reader.nbit
        padding = reader.remaining()
        if padding and reader.u(padding):
            raise ValueError("nonzero participation padding")
        network = fields[1]["value"]
        roster = network[1]["value"]
        members = [element[0]["value"] for element in roster[0]["value"]]
        occupied = [{"slot": i, "account_key": f"{m[0]['value']:016x}",
                     "flags_wire_code": m[3]["value"]}
                    for i, m in enumerate(members)
                    if m[0]["present"] and m[0]["value"]]
        host_reports.append({**metadata(row, line),
            "envelope_bytes": len(envelope), "envelope_sha256": sha(envelope),
            "body_bytes": len(envelope) - 2, "body_sha256": sha(envelope[2:]),
            "consumed_bits": consumed, "padding_bits": padding,
            "root_field_presence": [f["present"] for f in fields],
            "network_field_presence": [f["present"] for f in network],
            "public_join_state": public_state(network[0]["value"]),
            "occupied_roster_members": occupied,
            "raw_peer_descriptor_exported": False,
        })
        host_values.append(fields)
        host_raw.append(envelope)

    body_before, body_after = [bytes.fromhex(s["body_hex"]) for s in samples]
    result = {
        "id": "equipment.privacy.retained-wire001",
        "source_elf_sha256": expected_elf,
        "schema_descriptors": schemas,
        "raw_trace_hashes": {name: sha((args.trace_dir / name).read_bytes()) for name in traces},
        "compact_samples": samples,
        "compact_xor_hex": bytes(a ^ b for a, b in zip(body_before, body_after)).hex(),
        "compact_changed_bits_msb_first": changed_bits(body_before, body_after),
        "host_participation_samples": host_reports,
        "full_host_report_changed_paths": changed_paths(*host_values),
        "full_host_envelope_changed_bits_msb_first": changed_bits(*host_raw),
        "all_other_full_report_bytes_equal": len(changed_bits(*host_raw)) == 2,
        "limits": [
            "Raw C02be remains ignored because it includes current peer credentials.",
            "BAP roster membership flags are not RPCN friendship flags.",
            "No native memory or post-decode denial mask was captured in this historical run.",
        ],
    }
    if result["full_host_report_changed_paths"] != ["root.1.value.0.value.0.value.2.value"]:
        raise ValueError("participation report changed beyond Privacy")
    if result["compact_changed_bits_msb_first"] != [23, 24]:
        raise ValueError("unexpected compact wire delta")
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(args.output), "sha256": sha(args.output.read_bytes()),
                      "compact_delta_bits": result["compact_changed_bits_msb_first"],
                      "host_delta_paths": result["full_host_report_changed_paths"]}))


if __name__ == "__main__":
    main()
