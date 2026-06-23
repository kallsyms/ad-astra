#!/usr/bin/env python3
"""Summarize IPv4 TCP/UDP conversations across named pcap time windows."""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path
import socket
import struct
import sys
from typing import Iterable


@dataclass(frozen=True)
class Packet:
    ts: float
    frame_len: int
    proto: str
    src_ip: str
    src_port: int
    dst_ip: str
    dst_port: int


@dataclass(frozen=True)
class WindowSpec:
    label: str
    start_text: str
    end_text: str
    start_ts: float
    end_ts: float


def read_pcap(path: Path) -> list[Packet]:
    packets: list[Packet] = []
    with path.open("rb") as infile:
        header = infile.read(24)
        if len(header) != 24:
            raise ValueError(f"{path}: truncated pcap header")
        endian, divisor = pcap_format(header[:4])
        packet_header = struct.Struct(endian + "IIII")
        while True:
            raw_header = infile.read(packet_header.size)
            if not raw_header:
                break
            if len(raw_header) != packet_header.size:
                raise ValueError(f"{path}: truncated packet header")
            sec, frac, incl_len, orig_len = packet_header.unpack(raw_header)
            data = infile.read(incl_len)
            if len(data) != incl_len:
                raise ValueError(f"{path}: truncated packet data")
            packet = parse_ipv4_packet(sec + frac / divisor, orig_len, data)
            if packet is not None:
                packets.append(packet)
    packets.sort(key=lambda item: item.ts)
    return packets


def pcap_format(magic: bytes) -> tuple[str, float]:
    if magic == b"\xd4\xc3\xb2\xa1":
        return "<", 1_000_000.0
    if magic == b"\xa1\xb2\xc3\xd4":
        return ">", 1_000_000.0
    if magic == b"\x4d\x3c\xb2\xa1":
        return "<", 1_000_000_000.0
    if magic == b"\xa1\xb2\x3c\x4d":
        return ">", 1_000_000_000.0
    raise ValueError(f"unsupported pcap magic {magic.hex()}")


def parse_ipv4_packet(ts: float, frame_len: int, data: bytes) -> Packet | None:
    if len(data) < 34:
        return None
    ether_type = int.from_bytes(data[12:14], "big")
    offset = 14
    if ether_type == 0x8100 and len(data) >= 38:
        ether_type = int.from_bytes(data[16:18], "big")
        offset = 18
    if ether_type != 0x0800 or len(data) < offset + 20:
        return None

    ip_start = offset
    version_ihl = data[ip_start]
    if version_ihl >> 4 != 4:
        return None
    ihl = (version_ihl & 0x0F) * 4
    if ihl < 20 or len(data) < ip_start + ihl:
        return None
    proto_num = data[ip_start + 9]
    if proto_num not in (6, 17):
        return None
    src_ip = socket.inet_ntoa(data[ip_start + 12 : ip_start + 16])
    dst_ip = socket.inet_ntoa(data[ip_start + 16 : ip_start + 20])
    l4_start = ip_start + ihl
    if len(data) < l4_start + 4:
        return None
    src_port = int.from_bytes(data[l4_start : l4_start + 2], "big")
    dst_port = int.from_bytes(data[l4_start + 2 : l4_start + 4], "big")
    proto = "tcp" if proto_num == 6 else "udp"
    return Packet(ts, frame_len, proto, src_ip, src_port, dst_ip, dst_port)


def parse_time_hms(text: str, packets: list[Packet]) -> float:
    parts = text.split(":")
    if len(parts) != 3:
        raise argparse.ArgumentTypeError(f"expected HH:MM:SS[.sss], got {text!r}")
    if not packets:
        raise argparse.ArgumentTypeError("pcap has no IPv4 TCP/UDP packets")
    hour = int(parts[0])
    minute = int(parts[1])
    second = float(parts[2])
    first = datetime.fromtimestamp(packets[0].ts)
    base = datetime(first.year, first.month, first.day)
    target_seconds = hour * 3600 + minute * 60 + second
    first_seconds = first.hour * 3600 + first.minute * 60 + first.second + first.microsecond / 1_000_000
    target = base.timestamp() + target_seconds
    if target_seconds + 3600 < first_seconds:
        target += 24 * 3600
    return target


def parse_window(text: str, packets: list[Packet]) -> WindowSpec:
    if "=" not in text or ".." not in text:
        raise argparse.ArgumentTypeError("expected label=HH:MM:SS..HH:MM:SS")
    label, bounds = text.split("=", 1)
    start_text, end_text = bounds.split("..", 1)
    label = label.strip()
    start_text = start_text.strip()
    end_text = end_text.strip()
    start_ts = parse_time_hms(start_text, packets)
    end_ts = parse_time_hms(end_text, packets)
    if end_ts < start_ts:
        raise argparse.ArgumentTypeError(f"window {label!r} ends before it starts")
    return WindowSpec(label, start_text, end_text, start_ts, end_ts)


def default_windows(packets: list[Packet]) -> list[WindowSpec]:
    specs = (
        "restoration_load=16:30:00..16:31:10",
        "darkness_entry=16:33:15..16:33:45",
        "engram_end_mission=16:36:40..16:37:05",
        "dark_within_super=16:53:05..16:53:40",
        "sparrow_acquire=16:54:40..16:55:05",
        "death_respawn=16:56:15..16:56:50",
        "activity_rewards=17:06:15..17:06:50",
    )
    return [parse_window(spec, packets) for spec in specs]


def endpoint(packet: Packet, side: str) -> str:
    if side == "src":
        return f"{packet.src_ip}:{packet.src_port}"
    return f"{packet.dst_ip}:{packet.dst_port}"


def conv_key(packet: Packet) -> tuple[str, str]:
    a = endpoint(packet, "src")
    b = endpoint(packet, "dst")
    return (a, b) if a <= b else (b, a)


def summarize_window(packets: list[Packet], spec: WindowSpec, *, top: int) -> None:
    selected = [packet for packet in packets if spec.start_ts <= packet.ts <= spec.end_ts]
    by_proto = Counter(packet.proto for packet in selected)
    print(f"## {spec.label} {spec.start_text}..{spec.end_text}")
    print(
        "packets="
        + str(len(selected))
        + " "
        + " ".join(f"{proto}={count}" for proto, count in sorted(by_proto.items()))
    )
    for proto in ("udp", "tcp"):
        proto_packets = [packet for packet in selected if packet.proto == proto]
        if not proto_packets:
            continue
        convs: dict[tuple[str, str], Counter[str]] = defaultdict(Counter)
        for packet in proto_packets:
            key = conv_key(packet)
            convs[key]["frames"] += 1
            convs[key]["bytes"] += packet.frame_len
            direction = "a_to_b" if endpoint(packet, "src") == key[0] else "b_to_a"
            convs[key][direction] += 1
        print(f"{proto}:")
        ranked = sorted(convs.items(), key=lambda item: (-item[1]["frames"], item[0]))
        for (left, right), counts in ranked[:top]:
            print(
                f"  {left} <-> {right}: frames={counts['frames']} bytes={counts['bytes']} "
                f"{left}->={counts['a_to_b']} {right}->={counts['b_to_a']}"
            )
        if len(ranked) > top:
            print(f"  ...+{len(ranked) - top} conversations")
    print()


def parse_args(argv: Iterable[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pcap", type=Path)
    parser.add_argument(
        "--window",
        action="append",
        default=[],
        metavar="LABEL=START..END",
        help="named local-clock window, e.g. darkness=16:33:15..16:33:45",
    )
    parser.add_argument("--top", type=int, default=8, help="top conversations per protocol/window")
    return parser.parse_args(list(argv))


def main(argv: Iterable[str]) -> int:
    args = parse_args(argv)
    packets = read_pcap(args.pcap)
    windows = [parse_window(item, packets) for item in args.window] if args.window else default_windows(packets)
    for window in windows:
        summarize_window(packets, window, top=args.top)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
