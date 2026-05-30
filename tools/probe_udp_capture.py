#!/usr/bin/env python3
"""Quick UDP structure probe for Destiny PS3 captures.

This is deliberately lightweight and pcap-only so it can be used before the UDP
crypto/framing is understood. It prints endpoint conversations, payload length
histograms, common prefixes, and action-window packet summaries.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass
from datetime import datetime
import ipaddress
import math
from pathlib import Path
import struct
from typing import Iterable


PCAP_GLOBAL_LEN = 24
PCAP_REC_LEN = 16


@dataclass(frozen=True)
class UDPPacket:
    ts: float
    src: str
    sport: int
    dst: str
    dport: int
    payload: bytes


def read_pcap_udp(path: Path) -> list[UDPPacket]:
    data = path.read_bytes()
    if len(data) < PCAP_GLOBAL_LEN:
        raise ValueError(f"{path}: short pcap")
    magic = data[:4]
    if magic == b"\xd4\xc3\xb2\xa1":
        endian = "<"
        ts_factor = 1_000_000
    elif magic == b"\xa1\xb2\xc3\xd4":
        endian = ">"
        ts_factor = 1_000_000
    elif magic == b"\x4d\x3c\xb2\xa1":
        endian = "<"
        ts_factor = 1_000_000_000
    elif magic == b"\xa1\xb2\x3c\x4d":
        endian = ">"
        ts_factor = 1_000_000_000
    else:
        raise ValueError(f"{path}: unsupported pcap magic {magic.hex()}")

    packets: list[UDPPacket] = []
    pos = PCAP_GLOBAL_LEN
    while pos + PCAP_REC_LEN <= len(data):
        ts_sec, ts_frac, incl_len, _orig_len = struct.unpack_from(endian + "IIII", data, pos)
        pos += PCAP_REC_LEN
        frame = data[pos : pos + incl_len]
        pos += incl_len
        packet = parse_ether_ipv4_udp(ts_sec + ts_frac / ts_factor, frame)
        if packet is not None:
            packets.append(packet)
    return packets


def parse_ether_ipv4_udp(ts: float, frame: bytes) -> UDPPacket | None:
    if len(frame) < 14:
        return None
    ether_type = int.from_bytes(frame[12:14], "big")
    offset = 14
    if ether_type == 0x8100 and len(frame) >= 18:
        ether_type = int.from_bytes(frame[16:18], "big")
        offset = 18
    if ether_type != 0x0800 or len(frame) < offset + 20:
        return None
    ip = frame[offset:]
    version_ihl = ip[0]
    if version_ihl >> 4 != 4:
        return None
    ihl = (version_ihl & 0x0F) * 4
    if len(ip) < ihl + 8 or ip[9] != 17:
        return None
    total_len = int.from_bytes(ip[2:4], "big")
    if total_len < ihl + 8 or len(ip) < total_len:
        return None
    src = str(ipaddress.IPv4Address(ip[12:16]))
    dst = str(ipaddress.IPv4Address(ip[16:20]))
    udp = ip[ihl:total_len]
    sport = int.from_bytes(udp[0:2], "big")
    dport = int.from_bytes(udp[2:4], "big")
    length = int.from_bytes(udp[4:6], "big")
    if length < 8 or len(udp) < length:
        return None
    return UDPPacket(ts=ts, src=src, sport=sport, dst=dst, dport=dport, payload=udp[8:length])


def endpoint_key(packet: UDPPacket) -> tuple[tuple[str, int], tuple[str, int]]:
    a = (packet.src, packet.sport)
    b = (packet.dst, packet.dport)
    return tuple(sorted((a, b)))  # type: ignore[return-value]


def entropy(data: bytes) -> float:
    if not data:
        return 0.0
    counts = Counter(data)
    total = len(data)
    return -sum((count / total) * math.log2(count / total) for count in counts.values())


def fmt_clock(ts: float) -> str:
    return datetime.fromtimestamp(ts).strftime("%H:%M:%S.%f")[:-3]


def le_port(data: bytes) -> int:
    return int.from_bytes(data, "little")


def nonzero_len(data: bytes) -> int:
    return len(data.rstrip(b"\x00"))


def short_hex(data: bytes, limit: int = 16) -> str:
    text = data[:limit].hex()
    if len(data) > limit:
        text += "..."
    return text


def format_addr_record(payload: bytes) -> str | None:
    if len(payload) < 29 or payload[0] not in (0x0C, 0x0D):
        return None
    private_ip = str(ipaddress.IPv4Address(payload[17:21]))
    private_port = le_port(payload[21:23])
    public_ip = str(ipaddress.IPv4Address(payload[23:27]))
    public_port = le_port(payload[27:29])
    opaque = payload[4:17].hex()
    return f"opaque={opaque} private={private_ip}:{private_port} public={public_ip}:{public_port}"


def describe_dw_packet(payload: bytes) -> str:
    if len(payload) < 2:
        return "short"
    typ = payload[0]
    version = payload[1]
    if typ in (0x0C, 0x0D):
        record = format_addr_record(payload)
        return f"type=0x{typ:02x} ver={version}" + (f" {record}" if record else "")
    if typ == 0x01:
        if len(payload) >= 18:
            return f"type=0x01 ver={version} local_tag={payload[8:10].hex()} security_id={payload[10:18].hex()}"
        return f"type=0x01 ver={version}"
    if typ == 0x03:
        tag = payload[2:4].hex() if len(payload) >= 4 else ""
        if len(payload) >= 108:
            pubkey = payload[-100:]
            return (
                f"type=0x03 ver={version} tag={tag} "
                f"client_pubkey_len={nonzero_len(pubkey)}/100 client_pubkey={short_hex(pubkey)}"
            )
        return f"type=0x03 ver={version} tag={tag}"
    if typ == 0x04:
        tag = payload[2:4].hex() if len(payload) >= 4 else ""
        if len(payload) >= 116:
            pubkey = payload[8:108]
            secid = payload[108:116]
            return (
                f"type=0x04 ver={version} tag={tag} "
                f"server_pubkey_len={nonzero_len(pubkey)}/100 server_pubkey={short_hex(pubkey)} "
                f"security_id={secid.hex()}"
            )
        return f"type=0x04 ver={version} tag={tag}"
    if typ in (0x02, 0x03, 0x04):
        tag = payload[2:4].hex() if len(payload) >= 4 else ""
        return f"type=0x{typ:02x} ver={version} tag={tag}"
    if typ == 0x06:
        if len(payload) >= 8:
            seq = int.from_bytes(payload[4:8], "little")
            return f"type=0x06 ver={version} tag={payload[2:4].hex()} seq={seq} body_len={len(payload) - 8}"
        return f"type=0x06 ver={version}"
    if typ in (0x28, 0x29):
        return f"type=0x{typ:02x} ver={version} probe_len={len(payload)}"
    return f"type=0x{typ:02x} ver={version}"


def print_protocol_summary(packets: list[UDPPacket], ps3_ip: str, peer: str | None) -> None:
    selected = [
        p
        for p in packets
        if p.payload
        and (p.src == ps3_ip or p.dst == ps3_ip)
        and (peer is None or p.src == peer or p.dst == peer)
        and not (p.sport == 53 or p.dport == 53)
        and not (p.sport == 1900 or p.dport == 1900)
    ]
    if not selected:
        return

    print("demonware-ish type histogram:")
    by_type: Counter[tuple[int, str]] = Counter()
    by_type_len: Counter[tuple[int, int]] = Counter()
    seqs: dict[tuple[str, bytes], list[int]] = defaultdict(list)
    addr_records: list[tuple[UDPPacket, str]] = []
    for packet in selected:
        typ = packet.payload[0]
        direction = "out" if packet.src == ps3_ip else "in"
        by_type[(typ, direction)] += 1
        by_type_len[(typ, len(packet.payload))] += 1
        if typ == 0x06 and len(packet.payload) >= 8:
            seqs[(direction, packet.payload[2:4])].append(int.from_bytes(packet.payload[4:8], "little"))
        record = format_addr_record(packet.payload)
        if record:
            addr_records.append((packet, record))

    for (typ, direction), count in by_type.most_common(24):
        print(f"  type=0x{typ:02x} {direction}: {count}")
    print("demonware-ish type/length histogram:")
    for (typ, length), count in by_type_len.most_common(24):
        print(f"  type=0x{typ:02x} len={length}: {count}")
    if seqs:
        print("data sequence ranges:")
        for (direction, tag), values in sorted(seqs.items(), key=lambda kv: (kv[0][0], kv[0][1])):
            print(f"  {direction} tag={tag.hex()} count={len(values)} min={min(values)} max={max(values)}")
    if addr_records:
        print("address records:")
        for packet, record in addr_records[:16]:
            direction = "out" if packet.src == ps3_ip else "in "
            print(f"  {fmt_clock(packet.ts)} {direction} {packet.src}:{packet.sport}->{packet.dst}:{packet.dport} {record}")


def print_conversations(packets: list[UDPPacket], ps3_ip: str) -> None:
    groups: dict[tuple[tuple[str, int], tuple[str, int]], list[UDPPacket]] = defaultdict(list)
    for packet in packets:
        groups[endpoint_key(packet)].append(packet)
    print("udp conversations:")
    for key, items in sorted(groups.items(), key=lambda kv: sum(len(p.payload) for p in kv[1]), reverse=True):
        bytes_total = sum(len(p.payload) for p in items)
        a, b = key
        ps3_out = sum(1 for p in items if p.src == ps3_ip)
        ps3_in = sum(1 for p in items if p.dst == ps3_ip)
        print(
            f"  {a[0]}:{a[1]} <-> {b[0]}:{b[1]} packets={len(items)} "
            f"bytes={bytes_total} ps3_out={ps3_out} ps3_in={ps3_in} "
            f"first={fmt_clock(items[0].ts)} last={fmt_clock(items[-1].ts)}"
        )


def print_flow_details(packets: list[UDPPacket], ps3_ip: str, peer: str | None) -> None:
    selected = [
        p
        for p in packets
        if p.payload
        and (p.src == ps3_ip or p.dst == ps3_ip)
        and (peer is None or p.src == peer or p.dst == peer)
        and not (p.sport == 53 or p.dport == 53)
        and not (p.sport == 1900 or p.dport == 1900)
    ]
    if not selected:
        return

    print_protocol_summary(selected, ps3_ip, peer)

    print("length histogram:")
    for length, count in Counter(len(p.payload) for p in selected).most_common(30):
        print(f"  len={length}: {count}")

    print("prefix histogram:")
    for prefix, count in Counter(p.payload[: min(8, len(p.payload))].hex() for p in selected).most_common(30):
        print(f"  {prefix}: {count}")

    print("first packets:")
    for packet in selected[:40]:
        direction = "out" if packet.src == ps3_ip else "in "
        print(
            f"  {fmt_clock(packet.ts)} {direction} {packet.src}:{packet.sport}->{packet.dst}:{packet.dport} "
            f"len={len(packet.payload)} ent={entropy(packet.payload):.2f} "
            f"{describe_dw_packet(packet.payload)} "
            f"head={packet.payload[:32].hex()} tail={packet.payload[-16:].hex()}"
        )


def parse_hms(text: str, reference: float) -> float:
    parts = text.split(":")
    if len(parts) != 3:
        raise argparse.ArgumentTypeError("expected HH:MM:SS[.sss]")
    hour = int(parts[0])
    minute = int(parts[1])
    sec = float(parts[2])
    target_seconds = hour * 3600 + minute * 60 + sec
    base_dt = datetime.fromtimestamp(reference)
    base = datetime(base_dt.year, base_dt.month, base_dt.day).timestamp()
    target = base + target_seconds
    first_clock = base_dt.hour * 3600 + base_dt.minute * 60 + base_dt.second + base_dt.microsecond / 1_000_000
    if target_seconds + 3600 < first_clock:
        target += 24 * 3600
    return target


def print_windows(packets: list[UDPPacket], ps3_ip: str, windows: Iterable[str]) -> None:
    if not packets:
        return
    for spec in windows:
        label, _, time_text = spec.partition("=")
        if not time_text:
            label = spec
            time_text = spec
        center = parse_hms(time_text, packets[0].ts)
        start = center - 2.0
        end = center + 2.0
        selected = [
            p
            for p in packets
            if start <= p.ts <= end
            and p.payload
            and (p.src == ps3_ip or p.dst == ps3_ip)
            and not (p.sport == 53 or p.dport == 53 or p.sport == 1900 or p.dport == 1900)
        ]
        print(f"window {label} center={time_text} packets={len(selected)}")
        by_len = Counter(len(p.payload) for p in selected)
        print("  lengths: " + " ".join(f"{length}:{count}" for length, count in by_len.most_common(12)))
        for packet in selected[:20]:
            direction = "out" if packet.src == ps3_ip else "in "
            print(
                f"  {fmt_clock(packet.ts)} {direction} {packet.src}:{packet.sport}->{packet.dst}:{packet.dport} "
                f"len={len(packet.payload)} {describe_dw_packet(packet.payload)} head={packet.payload[:24].hex()}"
            )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pcap", type=Path)
    parser.add_argument("--ps3-ip", default="192.168.1.195")
    parser.add_argument("--peer", help="restrict flow details to one remote IP")
    parser.add_argument("--window", action="append", default=[], help="label=HH:MM:SS[.sss], +/-2 seconds")
    args = parser.parse_args()

    packets = read_pcap_udp(args.pcap)
    print(f"{args.pcap}: udp_packets={len(packets)}")
    print_conversations(packets, args.ps3_ip)
    print_flow_details(packets, args.ps3_ip, args.peer)
    print_windows(packets, args.ps3_ip, args.window)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
