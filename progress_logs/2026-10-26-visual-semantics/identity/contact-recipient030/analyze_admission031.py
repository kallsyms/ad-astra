"""Compare admission/discovery metadata without exporting authentication data."""
import argparse
from collections import Counter
import json
from pathlib import Path
import socket
import struct
import sys


def varint(data, offset):
    value = 0
    for shift in range(0, 70, 7):
        byte = data[offset]
        offset += 1
        value |= (byte & 127) << shift
        if byte < 128:
            return value, offset
    raise ValueError("oversized varint")


def fields(data):
    result = []
    offset = 0
    while offset < len(data):
        tag, offset = varint(data, offset)
        number, kind = tag >> 3, tag & 7
        if kind == 0:
            value, offset = varint(data, offset)
        elif kind == 2:
            size, offset = varint(data, offset)
            value = data[offset:offset + size]
            offset += size
        elif kind in (1, 5):
            size = 8 if kind == 1 else 4
            value = data[offset:offset + size]
            offset += size
        else:
            raise ValueError("unsupported protobuf wire type")
        if not number or offset > len(data):
            raise ValueError("invalid protobuf extent")
        result.append((number, kind, value))
    return result


def member(data, number, kind):
    values = [v for n, k, v in fields(data) if n == number and k == kind]
    if len(values) != 1:
        raise ValueError("expected one protobuf field")
    return values[0]


def peer_address(payload):
    # Production directorActivityPeerIdentity: 8/2/2/1 is the 60-byte
    # WorldJoinDataBase60. Export only its two six-byte socket endpoints.
    record = payload
    for number in (8, 2, 2, 1):
        record = member(record, number, 2)
    if len(record) != 60:
        raise ValueError("peer record is not 60 bytes")
    address = record[8:44]
    return dict(private_ip=socket.inet_ntoa(address[:4]),
                private_port=struct.unpack_from("<H", address, 4)[0],
                public_ip=socket.inet_ntoa(address[18:22]),
                public_port=struct.unpack_from("<H", address, 22)[0])


def analyze(trace, tools):
    sys.path.insert(0, str(tools))
    from analyze_bap7b_capture import parse_bap7b_payload

    connections = {}
    fallback_index = -1
    for line in trace.read_text().splitlines():
        row = json.loads(line)
        if row.get("kind") == "bap_connection":
            fallback_index += 1
            continue
        if row.get("kind") != "bap_frame":
            continue
        index = row.get("conn_index", fallback_index)
        state = connections.setdefault(index, dict(selected=Counter(), director=[],
            subscriptions=[], identity_requests=[], public_pages=[], current=[]))
        payload = bytes.fromhex(row["payload_hex"])
        frame = row["frame_order"]
        client = row["direction"] == "client_to_server"
        if row["id"] == (8 if client else 9) and len(payload) >= 17:
            kind = int.from_bytes(payload[9:13], "big")
            state["selected"][f'{"C" if client else "S"}{kind:02x}'] += 1
        if client and row["id"] == 0x2a:
            subtype = member(payload, 2, 0)
            event = dict(frame=frame, time=row["frame_ts"], subtype=subtype)
            if subtype == 2:
                event["address"] = peer_address(payload)
            state["director"].append(event)
        if client and row["id"] == 0x17:
            state["identity_requests"].append(frame)
        if client and row["id"] == 0x0c:
            if len(payload) != 9:
                raise ValueError("unexpected resource subscription extent")
            state["subscriptions"].append(dict(frame=frame, type=payload[0],
                key=payload[1:].hex()))
        if not client and row["id"] == 0x7b:
            for parent in parse_bap7b_payload(row, payload):
                if parent.parent_type in (0, 2):
                    state["public_pages"].append(dict(frame=frame,
                        type=parent.parent_type, key=f"{parent.parent_key:016x}",
                        tokens=[f"{c.token:08x}" for c in parent.children]))
    for state in connections.values():
        state["selected"] = dict(state["selected"])
    return dict(trace=str(trace), connections=connections,
        limits="Capture metadata only; no peer security IDs/keys, names, auth or native-cache claim.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trace", type=Path)
    parser.add_argument("tools", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    result = analyze(args.trace, args.tools)
    with args.output.open("x") as output:
        output.write(json.dumps(result, indent=2) + "\n")
