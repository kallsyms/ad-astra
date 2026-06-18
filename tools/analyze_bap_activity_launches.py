#!/usr/bin/env python3
"""Summarize BAP 0x2a/0x2b director/activity launch selection pairs."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys

from diff_bap_capture import Frame, frame_clock, load_frames, sha8


@dataclass(frozen=True)
class ProtoField:
    number: int
    wire: int
    raw_tag: bytes
    raw_value: bytes
    value: int | None = None
    body: bytes | None = None


def read_varint(data: bytes, offset: int) -> tuple[int, bytes, int]:
    value = 0
    shift = 0
    start = offset
    while offset < len(data):
        byte = data[offset]
        offset += 1
        value |= (byte & 0x7F) << shift
        if byte < 0x80:
            return value, data[start:offset], offset
        shift += 7
        if shift >= 64:
            break
    raise ValueError("unterminated protobuf varint")


def parse_proto_fields(data: bytes) -> list[ProtoField]:
    fields: list[ProtoField] = []
    offset = 0
    while offset < len(data):
        tag, raw_tag, offset = read_varint(data, offset)
        number = tag >> 3
        wire = tag & 0x07
        if number == 0:
            raise ValueError("protobuf field number 0")
        if wire == 0:
            value, raw_value, offset = read_varint(data, offset)
            fields.append(ProtoField(number, wire, raw_tag, raw_value, value=value))
        elif wire == 1:
            end = offset + 8
            if end > len(data):
                raise ValueError("truncated fixed64 field")
            fields.append(ProtoField(number, wire, raw_tag, data[offset:end]))
            offset = end
        elif wire == 2:
            length, raw_len, offset = read_varint(data, offset)
            end = offset + length
            if end > len(data):
                raise ValueError("truncated length-delimited field")
            fields.append(ProtoField(number, wire, raw_tag, raw_len, body=data[offset:end]))
            offset = end
        elif wire == 5:
            end = offset + 4
            if end > len(data):
                raise ValueError("truncated fixed32 field")
            fields.append(ProtoField(number, wire, raw_tag, data[offset:end]))
            offset = end
        else:
            raise ValueError(f"unsupported protobuf wire type {wire}")
    return fields


def varint_field(fields: list[ProtoField], number: int) -> ProtoField | None:
    for field in fields:
        if field.number == number and field.wire == 0:
            return field
    return None


def bytes_field(fields: list[ProtoField], number: int) -> ProtoField | None:
    for field in fields:
        if field.number == number and field.wire == 2:
            return field
    return None


def parse_request(frame: Frame) -> tuple[int | None, bytes, bytes, str] | None:
    try:
        fields = parse_proto_fields(frame.payload)
    except ValueError:
        return None
    subtype = varint_field(fields, 2)
    token = varint_field(fields, 3)
    selection = bytes_field(fields, 11)
    if subtype is None or token is None:
        return None
    selection_body = selection.body if selection and selection.body is not None else b""
    selection_sig = describe_selection_body(selection_body)
    return subtype.value, token.raw_value, selection_body, selection_sig


def parse_response(frame: Frame) -> tuple[int | None, bytes, bytes, str] | None:
    if len(frame.payload) < 2 or frame.payload[:2] != b"\x00\xc8":
        return None
    try:
        fields = parse_proto_fields(frame.payload[2:])
    except ValueError:
        return None
    subtype = varint_field(fields, 1)
    token = varint_field(fields, 2)
    selection = bytes_field(fields, 4)
    if subtype is None or token is None:
        return None
    selection_body = selection.body if selection and selection.body is not None else b""
    return subtype.value, token.raw_value, selection_body, describe_response_selection(selection_body)


def is_client_to_server(frame: Frame) -> bool:
    return frame.direction in ("client_to_server", "C>S")


def is_server_to_client(frame: Frame) -> bool:
    return frame.direction in ("server_to_client", "S>C")


def describe_selection_body(data: bytes) -> str:
    if not data:
        return "selection=<none>"
    try:
        fields = parse_proto_fields(data)
    except ValueError:
        return f"selection_len={len(data)} selection_sha={sha8(data)}"
    parts = []
    for field in fields:
        if field.wire == 0:
            parts.append(f"f{field.number}=0x{field.raw_value.hex()}")
        elif field.wire == 2:
            body = field.body or b""
            parts.append(f"f{field.number}=len{len(body)}:{sha8(body)}")
        else:
            parts.append(f"f{field.number}/w{field.wire}=0x{field.raw_value.hex()}")
    return f"selection_len={len(data)} " + " ".join(parts)


def describe_response_selection(data: bytes) -> str:
    if not data:
        return "state=<none>"
    try:
        fields = parse_proto_fields(data)
    except ValueError:
        return f"state_len={len(data)} state_sha={sha8(data)}"
    parts = []
    for field in fields:
        if field.wire == 2:
            body = field.body or b""
            parts.append(
                f"f{field.number}=len{len(body)}:{sha8(body)}:"
                f"{body[:6].hex()}..{body[-6:].hex() if body else ''}"
            )
        elif field.wire == 0:
            parts.append(f"f{field.number}=0x{field.raw_value.hex()}")
        else:
            parts.append(f"f{field.number}/w{field.wire}=0x{field.raw_value.hex()}")
    return f"state_len={len(data)} state_sha={sha8(data)} " + " ".join(parts)


def pair_response(frames: list[Frame], index: int, request: Frame) -> Frame | None:
    for candidate in frames[index + 1 :]:
        if candidate.conn_index != request.conn_index:
            continue
        if candidate.context != request.context:
            continue
        if is_server_to_client(candidate) and candidate.id == 0x2B:
            return candidate
        if is_client_to_server(candidate) and candidate.id == 0x2A and candidate.context == request.context:
            return None
    return None


def next_activity_open(frames: list[Frame], index: int, request: Frame) -> Frame | None:
    for candidate in frames[index + 1 :]:
        if request.frame_ts is not None and candidate.frame_ts is not None and candidate.frame_ts - request.frame_ts > 3.0:
            return None
        if is_client_to_server(candidate) and candidate.id == 0x1E:
            return candidate
    return None


def print_capture(path: Path, *, subtype: int) -> None:
    frames = load_frames(path)
    print(f"capture={path.parent.parent.name if path.name == 'decrypted_bap.jsonl' else path} frames={len(frames)}")
    seen = 0
    for index, frame in enumerate(frames):
        if not is_client_to_server(frame) or frame.id != 0x2A:
            continue
        request = parse_request(frame)
        if request is None:
            continue
        req_subtype, req_token, selection_body, selection_sig = request
        if req_subtype != subtype:
            continue
        response = pair_response(frames, index, frame)
        response_sig = "response=<missing>"
        response_token = b""
        if response is not None:
            parsed_response = parse_response(response)
            if parsed_response is not None:
                resp_subtype, response_token, response_body, response_sig = parsed_response
                response_sig = f"resp_subtype={resp_subtype} resp_token=0x{response_token.hex()} {response_sig}"
            else:
                response_sig = f"response_len={len(response.payload)} response_sha={sha8(response.payload)}"
        activity = next_activity_open(frames, index, frame)
        activity_text = (
            f" next_activity={frame_clock(activity)} conn={activity.conn_index} ctx={activity.context}"
            if activity is not None
            else " next_activity=<none-within-3s>"
        )
        print(
            f"  {frame_clock(frame)} conn={frame.conn_index} ctx={frame.context} "
            f"order={frame.frame_order} req_len={len(frame.payload)} "
            f"req_token=0x{req_token.hex()} selection_sha={sha8(selection_body)} "
            f"{selection_sig}"
        )
        if response is not None:
            print(
                f"    {frame_clock(response)} order={response.frame_order} resp_len={len(response.payload)} "
                f"{response_sig}"
            )
        else:
            print("    response=<missing>")
        print(f"    {activity_text}")
        seen += 1
    print(f"  subtype_{subtype}_requests={seen}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path, nargs="+", help="decrypted_bap.jsonl paths")
    parser.add_argument("--subtype", type=int, default=4, help="0x2a subtype to summarize")
    args = parser.parse_args()

    for index, path in enumerate(args.jsonl):
        if index:
            print()
        print_capture(path, subtype=args.subtype)
    return 0


if __name__ == "__main__":
    sys.exit(main())
