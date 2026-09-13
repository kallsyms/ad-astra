#!/usr/bin/env python3
"""Decrypt Destiny PS3 Demonware/BAP streams from a PCAP plus HTTPS MITM log.

Input assumptions match tools/ps3_capture_mitm.py:

- PCAP is classic tcpdump PCAP with Ethernet/IPv4/TCP packets.
- HTTPS plaintext is in https_flows.jsonl.
- SignOn plaintext supplies BAP token material.
- bdAuth plaintext supplies Demonware lobby session-key candidates.
"""

from __future__ import annotations

import argparse
import base64
from collections import defaultdict
from dataclasses import dataclass, field
import gzip
import hashlib
import hmac
import ipaddress
import json
import pathlib
import socket
import struct
import sys
from typing import Any, Iterable

try:
    from cryptography.hazmat.primitives.ciphers import Cipher, algorithms, modes
    from cryptography.hazmat.primitives.ciphers.aead import AESGCM
except Exception:  # pragma: no cover - reported at runtime
    Cipher = None  # type: ignore[assignment]
    algorithms = None  # type: ignore[assignment]
    modes = None  # type: ignore[assignment]
    AESGCM = None  # type: ignore[assignment]


FIXED_DEMONWARE_SESSION_KEY = bytes.fromhex("133713371337133713371337133713371337133713371337")

BAP_NAMES = {
    0x0A: "generated-completion-request",
    0x0B: "generated-completion-response",
    0x0C: "status-like-request",
    0x0D: "status-like-response",
    0x1E: "destiny-service-handshake-request",
    0x1F: "destiny-service-handshake-response",
    0x19: "session-login-request",
    0x1A: "session-login-response",
    0x79: "encrypted-handshake-request",
    0x7A: "encrypted-handshake-status",
    0xFA: "keepalive-request",
    0xFB: "keepalive-status",
    0x12D: "activity-state",
    0x12E: "nat-report",
    0x12F: "nat-report-status",
}


@dataclass(frozen=True)
class Endpoint:
    ip: str
    port: int

    def text(self) -> str:
        return f"{self.ip}:{self.port}"


@dataclass
class TCPConnection:
    endpoints: tuple[Endpoint, Endpoint]
    segments: dict[Endpoint, list[tuple[int, bytes]]] = field(default_factory=lambda: defaultdict(list))
    timed_segments: dict[Endpoint, list[tuple[int, bytes, float, int]]] = field(default_factory=lambda: defaultdict(list))

    def add(self, src: Endpoint, seq: int, payload: bytes, ts: float = 0.0, order: int = 0) -> None:
        if payload:
            self.segments[src].append((seq, payload))
            self.timed_segments[src].append((seq, payload, ts, order))

    def streams(self) -> dict[Endpoint, bytes]:
        return {endpoint: reassemble(segments) for endpoint, segments in self.segments.items()}

    def streams_with_spans(self) -> dict[Endpoint, tuple[bytes, list[tuple[int, int, float, int]]]]:
        return {endpoint: reassemble_with_spans(segments) for endpoint, segments in self.timed_segments.items()}


@dataclass
class HTTPSSecrets:
    bap_token_pairs: list[tuple[str, bytes, bytes]] = field(default_factory=list)
    demonware_session_keys: list[tuple[str, bytes]] = field(default_factory=list)
    bap_endpoints: list[tuple[str, int]] = field(default_factory=list)


def require_crypto() -> None:
    if Cipher is None or algorithms is None or modes is None or AESGCM is None:
        raise SystemExit("cryptography is required: python3 -m pip install cryptography")


def b64decode_text(value: str | None) -> bytes:
    if not value:
        return b""
    return base64.b64decode(value)


def load_https_secrets(paths: list[pathlib.Path]) -> HTTPSSecrets:
    secrets = HTTPSSecrets()
    for path in paths:
        if not path.exists():
            raise FileNotFoundError(path)
        for line in path.read_text(encoding="utf-8").splitlines():
            if not line.strip():
                continue
            obj = json.loads(line)
            host = str(obj.get("host", "")).lower()
            request = obj.get("request") or {}
            response = obj.get("response") or {}
            path_text = str(request.get("path", ""))
            req_body = http_body(request)
            resp_body = http_body(response)
            if resp_body and "signon" in host and "signon" in path_text.lower():
                collect_signon_secrets(secrets, host, path_text, resp_body)
            if "demonware.net" in host and "/auth" in path_text.lower():
                collect_demonware_auth_secrets(secrets, host, req_body, resp_body)

    dedupe_pairs: dict[tuple[bytes, bytes], str] = {}
    for name, key, mac_key in secrets.bap_token_pairs:
        dedupe_pairs.setdefault((key, mac_key), name)
    secrets.bap_token_pairs = [(name, key, mac_key) for (key, mac_key), name in dedupe_pairs.items()]

    dedupe_keys: dict[bytes, str] = {}
    for name, key in secrets.demonware_session_keys:
        if len(key) == 24:
            dedupe_keys.setdefault(key, name)
    dedupe_keys.setdefault(FIXED_DEMONWARE_SESSION_KEY, "fixed-local")
    secrets.demonware_session_keys = [(name, key) for key, name in dedupe_keys.items()]
    return secrets


def http_body(message: dict[str, Any]) -> bytes:
    body = b64decode_text(message.get("body_b64"))
    headers = {str(k).lower(): str(v).lower() for k, v in message.get("headers", [])}
    if headers.get("content-encoding") == "gzip":
        body = gzip.decompress(body)
    return body


def collect_signon_secrets(secrets: HTTPSSecrets, host: str, path_text: str, body: bytes) -> None:
    root = parse_wire(body)
    for _, success_body in wire_bytes(root, 2):
        success = parse_wire(success_body)
        tokens = {field: values[-1] for field, values in group_wire_bytes(success).items() if field in (1, 2, 3)}
        for label, key_field, mac_field in (
            ("field2-field3", 2, 3),
            ("field1-field2", 1, 2),
            ("field1-field3", 1, 3),
        ):
            key = tokens.get(key_field, b"")
            mac_key = tokens.get(mac_field, b"")
            if len(key) >= 16 and len(mac_key) >= 16:
                secrets.bap_token_pairs.append((f"{host}{path_text}:{label}", key[:16], mac_key))
        endpoint_ip = None
        endpoint_port = None
        for _, value in wire_varints(success, 6):
            endpoint_ip = str(ipaddress.IPv4Address(struct.pack("<I", value & 0xFFFFFFFF)))
        for _, value in wire_varints(success, 7):
            endpoint_port = int(value)
        if endpoint_ip and endpoint_port:
            secrets.bap_endpoints.append((endpoint_ip, endpoint_port))


def collect_demonware_auth_secrets(secrets: HTTPSSecrets, host: str, req_body: bytes, resp_body: bytes) -> None:
    for label, token in extract_auth_request_tokens(req_body):
        if len(token) >= 56:
            secrets.demonware_session_keys.append((f"{host}:request:{label}:token[32:56]", token[32:56]))
    with suppress_json():
        resp = json.loads(resp_body.decode("utf-8"))
        client_ticket = base64.b64decode(resp.get("client_ticket", ""))
        server_ticket = base64.b64decode(resp.get("server_ticket", ""))
        if len(client_ticket) >= 0x79:
            secrets.demonware_session_keys.append((f"{host}:response:client_ticket[0x61:0x79]", client_ticket[0x61:0x79]))
        if len(server_ticket) >= 0x38:
            secrets.demonware_session_keys.append((f"{host}:response:server_ticket[0x20:0x38]", server_ticket[0x20:0x38]))


class suppress_json:
    def __enter__(self) -> None:
        return None

    def __exit__(self, _exc_type: object, _exc: object, _tb: object) -> bool:
        return True


def extract_auth_request_tokens(body: bytes) -> Iterable[tuple[str, bytes]]:
    with suppress_json():
        env = json.loads(body.decode("utf-8"))
        candidates = []
        if isinstance(env, dict):
            if isinstance(env.get("token"), str):
                candidates.append(("token", env["token"]))
            extra = env.get("extra_data")
            if isinstance(extra, str):
                with suppress_json():
                    extra = json.loads(extra)
            if isinstance(extra, dict) and isinstance(extra.get("token"), str):
                candidates.append(("extra_data.token", extra["token"]))
        for label, token_text in candidates:
            with suppress_json():
                yield label, base64.b64decode(token_text)


def parse_wire(data: bytes) -> list[tuple[int, int, Any]]:
    out: list[tuple[int, int, Any]] = []
    pos = 0
    while pos < len(data):
        tag, pos = read_varint(data, pos)
        if tag == 0:
            break
        field = tag >> 3
        wire_type = tag & 7
        if wire_type == 0:
            value, pos = read_varint(data, pos)
        elif wire_type == 1:
            if pos + 8 > len(data):
                break
            value = data[pos : pos + 8]
            pos += 8
        elif wire_type == 2:
            size, pos = read_varint(data, pos)
            if pos + size > len(data):
                break
            value = data[pos : pos + size]
            pos += size
        elif wire_type == 5:
            if pos + 4 > len(data):
                break
            value = data[pos : pos + 4]
            pos += 4
        else:
            break
        out.append((field, wire_type, value))
    return out


def read_varint(data: bytes, pos: int) -> tuple[int, int]:
    value = 0
    shift = 0
    while pos < len(data):
        b = data[pos]
        pos += 1
        value |= (b & 0x7F) << shift
        if b < 0x80:
            return value, pos
        shift += 7
        if shift > 63:
            raise ValueError("varint too long")
    raise ValueError("truncated varint")


def wire_bytes(fields: list[tuple[int, int, Any]], field_id: int) -> Iterable[tuple[int, bytes]]:
    for field, wire_type, value in fields:
        if field == field_id and wire_type == 2 and isinstance(value, bytes):
            yield field, value


def wire_varints(fields: list[tuple[int, int, Any]], field_id: int) -> Iterable[tuple[int, int]]:
    for field, wire_type, value in fields:
        if field == field_id and wire_type == 0 and isinstance(value, int):
            yield field, value


def group_wire_bytes(fields: list[tuple[int, int, Any]]) -> dict[int, list[bytes]]:
    grouped: dict[int, list[bytes]] = defaultdict(list)
    for field, wire_type, value in fields:
        if wire_type == 2 and isinstance(value, bytes):
            grouped[field].append(value)
    return grouped


def read_pcap(path: pathlib.Path) -> dict[tuple[Endpoint, Endpoint], TCPConnection]:
    flows: dict[tuple[Endpoint, Endpoint], TCPConnection] = {}
    for packet_index, (ts, linktype, packet) in enumerate(iter_pcap_packets(path)):
        parsed = parse_tcp_packet(linktype, packet)
        if parsed is None:
            continue
        src, dst, seq, payload = parsed
        key = tuple(sorted((src, dst), key=lambda ep: (socket.inet_aton(ep.ip), ep.port)))  # type: ignore[assignment]
        if key not in flows:
            flows[key] = TCPConnection(endpoints=key)
        flows[key].add(src, seq, payload, ts, packet_index)
    return flows


def iter_pcap_packets(path: pathlib.Path) -> Iterable[tuple[float, int, bytes]]:
    with path.open("rb") as fh:
        header = fh.read(24)
        if len(header) != 24:
            raise ValueError("short PCAP header")
        magic = header[:4]
        if magic == bytes.fromhex("d4c3b2a1"):
            endian = "<"
            frac_div = 1_000_000
        elif magic == bytes.fromhex("a1b2c3d4"):
            endian = ">"
            frac_div = 1_000_000
        elif magic == bytes.fromhex("4d3cb2a1"):
            endian = "<"
            frac_div = 1_000_000_000
        elif magic == bytes.fromhex("a1b23c4d"):
            endian = ">"
            frac_div = 1_000_000_000
        else:
            raise ValueError("unsupported capture format; use tcpdump classic PCAP, not pcapng")
        linktype = struct.unpack(endian + "I", header[20:24])[0]
        while True:
            rec = fh.read(16)
            if not rec:
                break
            if len(rec) != 16:
                raise ValueError("truncated PCAP record header")
            ts_sec, ts_frac, incl_len, _orig_len = struct.unpack(endian + "IIII", rec)
            packet = fh.read(incl_len)
            if len(packet) != incl_len:
                raise ValueError("truncated PCAP packet")
            yield ts_sec + ts_frac / frac_div, linktype, packet


def parse_tcp_packet(linktype: int, packet: bytes) -> tuple[Endpoint, Endpoint, int, bytes] | None:
    if linktype == 1:
        if len(packet) < 14:
            return None
        eth_type = struct.unpack("!H", packet[12:14])[0]
        offset = 14
        if eth_type == 0x8100 and len(packet) >= 18:
            eth_type = struct.unpack("!H", packet[16:18])[0]
            offset = 18
        if eth_type != 0x0800:
            return None
    elif linktype == 101:
        offset = 0
    elif linktype == 0:
        offset = 4
    else:
        return None

    if len(packet) < offset + 20:
        return None
    ip = packet[offset:]
    version = ip[0] >> 4
    ihl = (ip[0] & 0x0F) * 4
    if version != 4 or len(ip) < ihl or ip[9] != 6:
        return None
    total_len = struct.unpack("!H", ip[2:4])[0]
    flags_frag = struct.unpack("!H", ip[6:8])[0]
    if flags_frag & 0x1FFF:
        return None
    src_ip = str(ipaddress.IPv4Address(ip[12:16]))
    dst_ip = str(ipaddress.IPv4Address(ip[16:20]))
    tcp = ip[ihl:total_len]
    if len(tcp) < 20:
        return None
    src_port, dst_port = struct.unpack("!HH", tcp[:4])
    seq = struct.unpack("!I", tcp[4:8])[0]
    data_offset = (tcp[12] >> 4) * 4
    if len(tcp) < data_offset:
        return None
    payload = tcp[data_offset:]
    return Endpoint(src_ip, src_port), Endpoint(dst_ip, dst_port), seq, payload


def reassemble(segments: list[tuple[int, bytes]]) -> bytes:
    if not segments:
        return b""
    out = bytearray()
    next_seq: int | None = None
    for seq, payload in sorted(segments, key=lambda item: item[0]):
        if next_seq is None:
            out += payload
            next_seq = (seq + len(payload)) & 0xFFFFFFFF
            continue
        # Captures here should be short enough that 32-bit wrap is irrelevant.
        if seq < next_seq:
            overlap = next_seq - seq
            if overlap >= len(payload):
                continue
            payload = payload[overlap:]
            seq += overlap
        elif seq > next_seq:
            out += b"\x00" * min(seq - next_seq, 4096)
        out += payload
        next_seq = seq + len(payload)
    return bytes(out)


def reassemble_with_spans(segments: list[tuple[int, bytes, float, int]]) -> tuple[bytes, list[tuple[int, int, float, int]]]:
    if not segments:
        return b"", []
    out = bytearray()
    spans: list[tuple[int, int, float, int]] = []
    next_seq: int | None = None
    for seq, payload, ts, order in sorted(segments, key=lambda item: item[0]):
        if next_seq is None:
            start = len(out)
            out += payload
            spans.append((start, len(out), ts, order))
            next_seq = (seq + len(payload)) & 0xFFFFFFFF
            continue
        if seq < next_seq:
            overlap = next_seq - seq
            if overlap >= len(payload):
                continue
            payload = payload[overlap:]
            seq += overlap
        elif seq > next_seq:
            gap = min(seq - next_seq, 4096)
            if gap:
                start = len(out)
                out += b"\x00" * gap
                spans.append((start, len(out), ts, order))
        start = len(out)
        out += payload
        spans.append((start, len(out), ts, order))
        next_seq = seq + len(payload)
    return bytes(out), spans


def span_time_for_offset(spans: list[tuple[int, int, float, int]], offset: int) -> tuple[float, int] | None:
    for start, end, ts, order in spans:
        if start <= offset < end:
            return ts, order
    for start, _end, ts, order in spans:
        if offset <= start:
            return ts, order
    return None


def decrypt_bap(
    flows: dict[tuple[Endpoint, Endpoint], TCPConnection],
    secrets: HTTPSSecrets,
    *,
    ps3_ip: str | None,
    out_path: pathlib.Path,
) -> int:
    require_crypto()
    count = 0
    with out_path.open("w", encoding="utf-8") as out:
        for _key, conn in flows.items():
            streams = conn.streams()
            streams_with_spans = conn.streams_with_spans()
            orientations = candidate_orientations(conn, streams, ps3_ip)
            for client_ep, server_ep in orientations:
                client_stream = streams.get(client_ep, b"")
                server_stream = streams.get(server_ep, b"")
                if not looks_like_bap_pair(client_stream, server_stream):
                    continue
                crypto = derive_bap_session(server_stream, secrets.bap_token_pairs)
                if crypto is None:
                    write_jsonl(out, {
                        "kind": "bap_connection",
                        "client": client_ep.text(),
                        "server": server_ep.text(),
                        "error": "could not decrypt BAP 0x1a session record with available SignOn tokens",
                    })
                    continue
                name, key, nonce = crypto
                write_jsonl(out, {
                    "kind": "bap_connection",
                    "client": client_ep.text(),
                    "server": server_ep.text(),
                    "token_source": name,
                    "key_sha256_8": hashlib.sha256(key).hexdigest()[:16],
                    "nonce": nonce.hex(),
                })
                _client_timed_stream, client_spans = streams_with_spans.get(client_ep, (client_stream, []))
                _server_timed_stream, server_spans = streams_with_spans.get(server_ep, (server_stream, []))
                client_docs = decrypt_bap_direction_docs(
                    client_stream,
                    "client_to_server",
                    key,
                    bytes([*nonce[:-1], nonce[-1] ^ 1]),
                    client_spans,
                )
                server_docs = decrypt_bap_direction_docs(server_stream, "server_to_client", key, nonce, server_spans)
                docs = client_docs + server_docs
                docs.sort(key=bap_frame_sort_key)
                for doc in docs:
                    write_jsonl(out, doc)
                count += len(docs)
                break
    return count


def candidate_orientations(
    conn: TCPConnection,
    streams: dict[Endpoint, bytes],
    ps3_ip: str | None,
) -> list[tuple[Endpoint, Endpoint]]:
    endpoints = list(conn.endpoints)
    if len(endpoints) != 2:
        return []
    if ps3_ip:
        for ep in endpoints:
            if ep.ip == ps3_ip:
                other = endpoints[1] if endpoints[0] == ep else endpoints[0]
                return [(ep, other)]
    return [(endpoints[0], endpoints[1]), (endpoints[1], endpoints[0])]


def looks_like_bap_pair(client_stream: bytes, server_stream: bytes) -> bool:
    client_ids = first_bap_clear_ids(client_stream, 2)
    server_ids = first_bap_clear_ids(server_stream, 2)
    if not client_ids or not server_ids:
        return False
    if client_ids[0] == 0x19 and server_ids[0] == 0x1A:
        return True
    return client_ids[:2] == [0x1E, 0x19] and server_ids[:2] == [0x1F, 0x1A]


def first_bap_clear_id(stream: bytes) -> int | None:
    ids = first_bap_clear_ids(stream, 1)
    return ids[0] if ids else None


def first_bap_clear_ids(stream: bytes, limit: int) -> list[int]:
    ids: list[int] = []
    for kind, body in iter_bap_frames(stream):
        if kind != 2:
            break
        if len(body) < 6:
            break
        ids.append(struct.unpack("!H", body[:2])[0])
        if len(ids) >= limit:
            break
    return ids


def derive_bap_session(server_stream: bytes, token_pairs: list[tuple[str, bytes, bytes]]) -> tuple[str, bytes, bytes] | None:
    for kind, body in iter_bap_frames(server_stream):
        if kind != 2 or len(body) < 8:
            continue
        msg_id = struct.unpack("!H", body[:2])[0]
        if msg_id != 0x1A:
            continue
        payload = body[6:]
        if len(payload) < 2 + 4:
            continue
        record = payload[2:]
        for name, key, mac_key in token_pairs:
            plaintext = decrypt_bap_session_record(record, key, mac_key)
            if plaintext is None:
                continue
            if len(plaintext) >= 0x1C:
                return name, plaintext[0x0C:0x1C], plaintext[:0x0C]
    return None


def decrypt_bap_session_record(record: bytes, key: bytes, mac_key: bytes) -> bytes | None:
    if Cipher is None or algorithms is None or modes is None:
        return None
    if len(record) < 4 + 16 + 32:
        return None
    record_len = struct.unpack("!I", record[:4])[0]
    if record_len + 4 > len(record) or record_len < 0x30:
        return None
    material = record[: 4 + record_len]
    iv = material[4:20]
    cipher_len = record_len - 0x30
    ciphertext = material[20 : 20 + cipher_len]
    mac = material[20 + cipher_len : 20 + cipher_len + 32]
    for hmac_key in (mac_key, mac_key[:16]):
        if hmac.new(hmac_key, material[: 20 + cipher_len], hashlib.sha256).digest() != mac:
            continue
        decryptor = Cipher(algorithms.AES(key[:16]), modes.CBC(iv)).decryptor()
        return decryptor.update(ciphertext) + decryptor.finalize()
    return None


def iter_bap_frames(stream: bytes) -> Iterable[tuple[int, bytes]]:
    pos = 0
    while pos + 6 <= len(stream):
        if stream[pos] != 1:
            break
        kind = stream[pos + 1]
        body_len = struct.unpack("!I", stream[pos + 2 : pos + 6])[0]
        end = pos + 6 + body_len
        if body_len < 0 or end > len(stream):
            break
        yield kind, stream[pos + 6 : end]
        pos = end


def decrypt_bap_direction(out: Any, stream: bytes, direction: str, key: bytes, nonce: bytes) -> int:
    docs = decrypt_bap_direction_docs(stream, direction, key, nonce, [])
    for doc in docs:
        write_jsonl(out, doc)
    return len(docs)


def decrypt_bap_direction_docs(
    stream: bytes,
    direction: str,
    key: bytes,
    nonce: bytes,
    spans: list[tuple[int, int, float, int]],
) -> list[dict[str, Any]]:
    docs: list[dict[str, Any]] = []
    current_nonce = bytearray(nonce)
    pos = 0
    frame_index = 0
    span_index = 0
    delivered_ts = 0.0
    while pos + 6 <= len(stream):
        if stream[pos] != 1:
            break
        kind = stream[pos + 1]
        body_len = struct.unpack("!I", stream[pos + 2 : pos + 6])[0]
        end = pos + 6 + body_len
        if body_len < 0 or end > len(stream):
            break
        body = stream[pos + 6 : end]
        doc: dict[str, Any] = {"kind": "bap_frame", "direction": direction, "frame_index": frame_index, "frame_kind": kind}
        frame_time = span_time_for_offset(spans, pos)
        if frame_time is not None:
            # TCP cannot deliver a later frame before a missing earlier
            # segment. Timestamp the complete received prefix, not merely
            # the packet holding the frame's first byte.
            while span_index < len(spans) and spans[span_index][0] < end:
                delivered_ts = max(delivered_ts, spans[span_index][2])
                span_index += 1
            doc["frame_ts"] = max(frame_time[0], delivered_ts)
            doc["frame_order"] = frame_time[1]
            doc["frame_offset"] = pos
        if kind == 2:
            if len(body) >= 6:
                msg_id = struct.unpack("!H", body[:2])[0]
                context = struct.unpack("!I", body[2:6])[0]
                payload = body[6:]
                doc.update(message_doc(msg_id, context, payload))
        elif kind == 1:
            if len(body) < 16:
                doc["error"] = "short encrypted body"
            else:
                tag = body[:16]
                ciphertext = body[16:]
                doc["nonce"] = bytes(current_nonce).hex()
                try:
                    plaintext = AESGCM(key).decrypt(bytes(current_nonce), ciphertext + tag, None)  # type: ignore[misc]
                    if len(plaintext) >= 6:
                        msg_id = struct.unpack("!H", plaintext[:2])[0]
                        context = struct.unpack("!I", plaintext[2:6])[0]
                        doc.update(message_doc(msg_id, context, plaintext[6:]))
                        doc["plaintext_hex"] = plaintext.hex()
                    else:
                        doc["plaintext_hex"] = plaintext.hex()
                        doc["error"] = "short plaintext"
                except Exception as exc:
                    doc["error"] = f"decrypt_failed: {exc}"
                increment_nonce(current_nonce)
        docs.append(doc)
        frame_index += 1
        pos = end
    if pos != len(stream):
        docs.append({"kind": "bap_stream_error", "direction": direction,
                     "frame_offset": pos, "remaining_bytes": len(stream)-pos,
                     "frame_ts": delivered_ts,
                     "error": "incomplete or invalid BAP frame; stream decoding stopped"})
    return docs


def bap_frame_sort_key(doc: dict[str, Any]) -> tuple[float, int, int, int, int]:
    direction_order = 0 if doc.get("direction") == "client_to_server" else 1
    return (
        float(doc.get("frame_ts", 0.0)),
        direction_order,
        int(doc.get("frame_offset", 0)),
        int(doc.get("frame_order", 0)),
        int(doc.get("frame_index", 0)),
    )


def message_doc(msg_id: int, context: int, payload: bytes) -> dict[str, Any]:
    return {
        "id": msg_id,
        "id_hex": f"0x{msg_id:x}",
        "name": BAP_NAMES.get(msg_id, "unknown"),
        "context": context,
        "payload_len": len(payload),
        "payload_hex": payload.hex(),
    }


def increment_nonce(nonce: bytearray) -> None:
    for index in range(len(nonce)):
        nonce[index] = (nonce[index] + 1) & 0xFF
        if nonce[index] != 0:
            return


def decrypt_demonware(
    flows: dict[tuple[Endpoint, Endpoint], TCPConnection],
    secrets: HTTPSSecrets,
    *,
    ps3_ip: str | None,
    out_path: pathlib.Path,
) -> int:
    require_crypto()
    count = 0
    with out_path.open("w", encoding="utf-8") as out:
        for _key, conn in flows.items():
            streams = conn.streams()
            for client_ep, server_ep in candidate_orientations(conn, streams, ps3_ip):
                client_stream = streams.get(client_ep, b"")
                server_stream = streams.get(server_ep, b"")
                if not looks_like_client_header(client_stream[:28]):
                    continue
                client_auth, client_auth_end = find_dw_packet(client_stream, 28, packet_type=0x82)
                server_ack, server_ack_end = find_dw_packet(server_stream, 0, packet_type=None)
                auth_done, auth_done_end = find_dw_packet(server_stream, server_ack_end, packet_type=0x83)
                if client_auth is None or server_ack is None or auth_done is None:
                    continue
                keys, key_name, matched = derive_demonware_keys(
                    client_stream[:28],
                    server_ack,
                    client_auth,
                    secrets.demonware_session_keys,
                )
                write_jsonl(out, {
                    "kind": "demonware_connection",
                    "client": client_ep.text(),
                    "server": server_ep.text(),
                    "key_source": key_name,
                    "verify_matched": matched,
                })
                recv_counter = 1
                for packet in iter_dw_records(client_stream, client_auth_end):
                    doc = parse_record210(keys, packet, recv_counter, client=True)
                    doc.update({"kind": "demonware_210", "direction": "client_to_server"})
                    write_jsonl(out, doc)
                    recv_counter += 1
                    count += 1
                send_counter = 1
                for packet in iter_dw_records(server_stream, auth_done_end):
                    doc = parse_record210(keys, packet, send_counter, client=False)
                    doc.update({"kind": "demonware_210", "direction": "server_to_client"})
                    write_jsonl(out, doc)
                    send_counter += 1
                    count += 1
                break
    return count


def looks_like_client_header(packet: bytes) -> bool:
    return len(packet) == 28 and struct.unpack("<III", packet[:12]) == (200, 200, 210)


def find_dw_packet(stream: bytes, offset: int, *, packet_type: int | None) -> tuple[bytes | None, int]:
    while offset + 6 <= len(stream):
        size = struct.unpack("<I", stream[offset : offset + 4])[0]
        end = offset + 4 + size
        if size <= 0 or end > len(stream):
            return None, offset
        packet = stream[offset:end]
        if packet[4] == 0xAB and (packet_type is None or packet[5] == packet_type):
            return packet, end
        offset = end
    return None, offset


def iter_dw_records(stream: bytes, offset: int) -> Iterable[bytes]:
    while offset + 6 <= len(stream):
        packet, next_offset = find_dw_packet(stream, offset, packet_type=None)
        if packet is None:
            break
        if len(packet) >= 6 and packet[4] == 0xAB and packet[5] == 0x85:
            yield packet
        offset = next_offset


@dataclass
class DWKeys:
    client_verify: bytes
    response_id: bytes
    client_hmac: bytes
    server_hmac: bytes
    decrypt_key: bytes
    encrypt_key: bytes


def derive_demonware_keys(
    client_header: bytes,
    server_ack: bytes,
    client_auth: bytes,
    session_keys: list[tuple[str, bytes]],
) -> tuple[DWKeys, str, bool]:
    client_verify = client_auth[-8:]
    default_transcript = client_header[8:] + server_ack + client_auth[:-8]
    fallback: tuple[DWKeys, str] | None = None

    transcript_options = [("default", default_transcript)]
    header_parts = [
        ("header-default", client_header[8:]),
        ("header-full", client_header),
        ("header-after-first-c8", client_header[4:]),
        ("header-protos", client_header[8:24]),
    ]
    ack_parts = [
        ("ack-full", server_ack),
        ("ack-no-length", server_ack[4:]),
        ("ack-no-marker", server_ack[5:]),
        ("ack-payload", server_ack[6:]),
    ]
    auth_parts = [
        ("auth-full-no-verify", client_auth[:-8]),
        ("auth-no-length", client_auth[4:-8]),
        ("auth-payload", client_auth[6:-8]),
        ("auth-full-with-verify", client_auth),
    ]
    for hname, hdata in header_parts:
        for aname, adata in ack_parts:
            for cname, cdata in auth_parts:
                transcript_options.append((f"{hname}/{aname}/{cname}", hdata + adata + cdata))

    for key_name, key in expanded_session_key_candidates(session_keys):
        for transcript_name, transcript in transcript_options:
            for extract_name, alt in (("hkdf", False), ("alt-extract", True)):
                keys = derive_dw_key_set(key, transcript, alt_extract=alt)
                label = f"{key_name}/{transcript_name}/{extract_name}"
                if fallback is None:
                    fallback = (keys, label)
                if keys.client_verify == client_verify:
                    return keys, label, True
    assert fallback is not None
    return fallback[0], fallback[1], False


def expanded_session_key_candidates(keys: list[tuple[str, bytes]]) -> Iterable[tuple[str, bytes]]:
    for name, key in keys:
        if len(key) != 24:
            continue
        yield name, key
        yield name + "-swap32", swap32(key)


def swap32(data: bytes) -> bytes:
    out = bytearray(data)
    for index in range(0, len(out), 4):
        out[index : index + 4] = reversed(out[index : index + 4])
    return bytes(out)


def derive_dw_key_set(session_key: bytes, transcript: bytes, *, alt_extract: bool) -> DWKeys:
    transcript_hash = hashlib.sha1(transcript).digest()
    if alt_extract:
        prk = hmac.new(transcript_hash, session_key, hashlib.sha1).digest()
    else:
        prk = hmac.new(session_key, transcript_hash, hashlib.sha1).digest()
    client_chal = hkdf_expand_sha1(prk, b"CLIENTCHAL", 16)
    data = hkdf_expand_sha1(prk, b"BDDATA", 72)
    return DWKeys(
        client_verify=client_chal[:8],
        response_id=client_chal[8:16],
        client_hmac=data[0:20],
        server_hmac=data[20:40],
        decrypt_key=data[40:56],
        encrypt_key=data[56:72],
    )


def hkdf_expand_sha1(prk: bytes, info: bytes, size: int) -> bytes:
    out = bytearray()
    previous = b""
    counter = 1
    while len(out) < size:
        previous = hmac.new(prk, previous + info + bytes([counter]), hashlib.sha1).digest()
        out += previous
        counter += 1
    return bytes(out[:size])


def parse_record210(keys: DWKeys, packet: bytes, expected_counter: int, *, client: bool) -> dict[str, Any]:
    if Cipher is None or algorithms is None or modes is None:
        return {"error": "cryptography unavailable"}
    mac_key = keys.client_hmac if client else keys.server_hmac
    aes_key = keys.decrypt_key if client else keys.encrypt_key
    doc: dict[str, Any] = {"counter_expected": expected_counter, "packet_len": len(packet)}
    if len(packet) < 26 + 16 + 8:
        doc["error"] = "short packet"
        return doc
    counter = struct.unpack("<I", packet[6:10])[0]
    doc["counter"] = counter
    if counter != expected_counter:
        doc["counter_error"] = True
    encrypted_end = len(packet) - 8
    want_mac = hmac.new(mac_key, packet[:encrypted_end], hashlib.sha1).digest()[:8]
    got_mac = packet[encrypted_end:]
    doc["hmac_ok"] = hmac.compare_digest(want_mac, got_mac)
    if not doc["hmac_ok"]:
        doc["error"] = "hmac mismatch"
        return doc
    iv = packet[10:26]
    encrypted = packet[26:encrypted_end]
    decryptor = Cipher(algorithms.AES(aes_key), modes.CBC(iv)).decryptor()
    plain = decryptor.update(encrypted) + decryptor.finalize()
    if len(plain) < 5:
        doc["error"] = "short plaintext"
        return doc
    payload_len = struct.unpack("<I", plain[:4])[0]
    if payload_len > len(plain) - 5:
        doc["error"] = "bad payload length"
        doc["plaintext_hex"] = plain.hex()
        return doc
    payload = plain[5 : 5 + payload_len]
    doc.update(
        {
            "message_type": plain[4],
            "message_type_hex": f"0x{plain[4]:02x}",
            "payload_len": len(payload),
            "payload_hex": payload.hex(),
            "payload_head": payload[:64].hex(),
        }
    )
    if len(payload) >= 3 and payload[1] == 0x03:
        doc["service_id"] = payload[0]
        doc["task_id"] = payload[2]
    return doc


def write_jsonl(out: Any, obj: dict[str, Any]) -> None:
    out.write(json.dumps(obj, separators=(",", ":")) + "\n")


def write_secrets_summary(secrets: HTTPSSecrets, out_path: pathlib.Path) -> None:
    doc = {
        "bap_token_pairs": [
            {
                "source": name,
                "aes_key_sha256_8": hashlib.sha256(key).hexdigest()[:16],
                "mac_key_sha256_8": hashlib.sha256(mac_key).hexdigest()[:16],
            }
            for name, key, mac_key in secrets.bap_token_pairs
        ],
        "demonware_session_keys": [
            {
                "source": name,
                "sha256_8": hashlib.sha256(key).hexdigest()[:16],
            }
            for name, key in secrets.demonware_session_keys
        ],
        "bap_endpoints": [{"ip": ip, "port": port} for ip, port in secrets.bap_endpoints],
    }
    out_path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pcap", type=pathlib.Path, required=True)
    parser.add_argument(
        "--https-log",
        type=pathlib.Path,
        action="append",
        required=True,
        help="https_flows.jsonl from tools/ps3_capture_mitm.py; may be repeated",
    )
    parser.add_argument("--out-dir", type=pathlib.Path, required=True)
    parser.add_argument("--ps3-ip", help="optional PS3 IPv4 address for stream direction classification")
    parser.add_argument("--skip-bap", action="store_true")
    parser.add_argument("--skip-demonware", action="store_true")
    args = parser.parse_args()

    if args.ps3_ip:
        ipaddress.IPv4Address(args.ps3_ip)
    args.out_dir.mkdir(parents=True, exist_ok=True)

    secrets = load_https_secrets(args.https_log)
    write_secrets_summary(secrets, args.out_dir / "capture_secrets_summary.json")
    flows = read_pcap(args.pcap)
    print(f"loaded {len(flows)} TCP connection(s) from {args.pcap}")
    print(f"loaded {len(secrets.bap_token_pairs)} BAP token pair(s), {len(secrets.demonware_session_keys)} Demonware key candidate(s)")

    if not args.skip_bap:
        count = decrypt_bap(flows, secrets, ps3_ip=args.ps3_ip, out_path=args.out_dir / "decrypted_bap.jsonl")
        print(f"wrote {count} BAP frame record(s) to {args.out_dir / 'decrypted_bap.jsonl'}")
    if not args.skip_demonware:
        count = decrypt_demonware(flows, secrets, ps3_ip=args.ps3_ip, out_path=args.out_dir / "decrypted_demonware210.jsonl")
        print(f"wrote {count} Demonware 210 record(s) to {args.out_dir / 'decrypted_demonware210.jsonl'}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
