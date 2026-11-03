#!/usr/bin/env python3
"""Read recorded equip actions and their native schema publications offline."""

import argparse
import hashlib
import json
import struct
from pathlib import Path


class Reader:
    def __init__(self, data):
        self.data = data
        self.position = 0

    def uint(self, width):
        if self.position + width > len(self.data) * 8:
            raise ValueError("schema read exceeds recorded body")
        value = 0
        for _ in range(width):
            value = (value << 1) | ((self.data[self.position // 8] >> (7 - self.position % 8)) & 1)
            self.position += 1
        return value


def decode(reader, definitions, handle, count=None):
    definition = definitions[str(handle)]
    repetitions = definition.get("capacity", 1) if count is None else count
    if not 0 <= repetitions <= definition.get("capacity", 1):
        raise ValueError("count exceeds native array capacity")
    rows = []
    for _ in range(repetitions):
        fields = {}
        previous = None
        for index, field in enumerate(definition["fields"]):
            if field["presence"] and reader.uint(1) == 0:
                previous = None
                continue
            if field.get("dynamic"):
                selected = reader.uint(32) if reader.uint(1) else None
                fields[index] = None if selected is None else {"schema": selected, "fields": decode(reader, definitions, selected)}
                previous = None
            elif "nested" in field:
                if field.get("counted") and previous is None:
                    raise ValueError("native counted array has no prior count")
                fields[index] = decode(reader, definitions, field["nested"], previous if field.get("counted") else None)
                previous = None
            else:
                previous = reader.uint(field["width"])
                fields[index] = previous
        rows.append(fields)
    return rows if "capacity" in definition else rows[0]


def children(payload):
    position = 4
    parent_count = struct.unpack_from(">I", payload)[0]
    for _ in range(parent_count):
        parent_type, parent_key, sequence, flags, child_count = struct.unpack_from(">IQIBI", payload, position)
        position += 21
        for _ in range(child_count):
            token, key, length = struct.unpack_from(">IQI", payload, position)
            position += 16
            body = payload[position:position + length]
            position += length
            yield parent_type, parent_key, sequence, flags, token, key, body
    if position != len(payload):
        raise ValueError("unconsumed bytes in resource envelope")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trace", type=Path)
    parser.add_argument("--schema", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    definitions = json.loads(args.schema.read_text())
    frames = [json.loads(line) for line in args.trace.open()]
    actions = []
    active = None
    for frame in frames:
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("direction") == "client_to_server" and frame.get("id") == 10 and payload.startswith(b"\x01\x93"):
            active = {"request": frame, "requested_key": payload[2:10].hex(), "publications": []}
            actions.append(active)
        elif active and frame.get("direction") == "server_to_client" and frame.get("id") == 123:
            for parent_type, parent_key, sequence, flags, token, key, body in children(payload):
                if token not in (0x30D274D2, 0xEB4B8439):
                    continue
                schema = 0x808017FD if token == 0x30D274D2 else 0x80801714
                reader = Reader(body)
                decoded = decode(reader, definitions, schema)
                record = {"frame_order": frame["frame_order"], "context": frame["context"], "parent_type": parent_type, "parent_key": f"{parent_key:016x}", "sequence": sequence, "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}", "body_sha256": hashlib.sha256(body).hexdigest(), "bits_consumed": reader.position, "body_bits": len(body) * 8}
                if schema == 0x80801714:
                    record["equipped_keys_field5"] = {str(i): f"{row[0]:016x}" for i, row in enumerate(decoded.get(5, []))}
                    record["references_field3"] = decoded.get(3)
                else:
                    record["equipment_records_field3_6"] = decoded.get(3, {}).get(6)
                active["publications"].append(record)
        elif active and frame.get("direction") == "server_to_client" and frame.get("id") == 11 and frame.get("context") == active["request"]["context"]:
            active["completion"] = frame
            active = None
    record = {"method": "offline native schema decode, encoded values retained without inferred units", "trace_sha256": hashlib.sha256(args.trace.read_bytes()).hexdigest(), "schema_sha256": hashlib.sha256(args.schema.read_bytes()).hexdigest(), "actions": actions}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"output": str(args.output), "actions": len(actions)}))


if __name__ == "__main__":
    main()
