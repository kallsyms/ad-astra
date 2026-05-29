#!/usr/bin/env python3
"""Run DNS, HTTPS MITM logging, and packet capture for a physical PS3.

The intended layout is:

  PS3 -- USB ethernet adapter -- Mac bridge/NAT -- normal network

Point the PS3 DNS server at the Mac address on the PS3-facing network.  This
tool answers selected Destiny auth/config domains with that Mac address, MITMs
HTTPS for those hosts using a local CA, forwards to the real upstream host, and
runs tcpdump so later tools can decrypt the non-HTTPS streams.

On macOS bridge setups, pass the PS3-facing member interface to --interface
(for example en7), not the bridge pseudo-interface.  Capturing bridge1 can miss
traffic that is forwarded between bridge members.
"""

from __future__ import annotations

import argparse
import asyncio
import base64
from contextlib import suppress
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
import ipaddress
import json
import os
import pathlib
import re
import secrets
import shutil
import signal
import socket
import ssl
import struct
import subprocess
import sys
import time
from typing import Any
import warnings


warnings.filterwarnings("ignore", category=DeprecationWarning, message=r"ssl\.TLSVersion\.TLSv1 is deprecated")


DEFAULT_DNS_PATTERNS = (
    "www*.signon.deadorbit.net",
    "www*.signon.gravityshavings.net",
    "panther-ps3-auth3.dev.demonware.net",
    "panther-ps3-auth3.cert.demonware.net",
    "panther-ps3-auth3.prod.demonware.net",
)


def utc_ts() -> str:
    return datetime.now(timezone.utc).isoformat()


def b64(data: bytes) -> str:
    return base64.b64encode(data).decode("ascii")


class JsonlWriter:
    def __init__(self, path: pathlib.Path) -> None:
        self.path = path
        self.path.parent.mkdir(parents=True, exist_ok=True)
        self._fh = self.path.open("a", encoding="utf-8")
        self._lock = asyncio.Lock()

    async def write(self, obj: dict[str, Any]) -> None:
        async with self._lock:
            self._fh.write(json.dumps(obj, separators=(",", ":")) + "\n")
            self._fh.flush()

    def close(self) -> None:
        self._fh.close()


@dataclass
class CertificateAuthority:
    cert_path: pathlib.Path
    key_path: pathlib.Path
    leaf_dir: pathlib.Path

    def ensure(self) -> None:
        if self.cert_path.exists() and self.key_path.exists():
            return
        try:
            from cryptography import x509
            from cryptography.hazmat.primitives import hashes, serialization
            from cryptography.hazmat.primitives.asymmetric import rsa
            from cryptography.x509.oid import NameOID
        except Exception as exc:  # pragma: no cover - depends on environment
            raise RuntimeError("cryptography is required to generate the capture CA") from exc

        self.cert_path.parent.mkdir(parents=True, exist_ok=True)
        self.key_path.parent.mkdir(parents=True, exist_ok=True)
        key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
        now = datetime.now(timezone.utc)
        name = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, "D1 PS3 Capture CA")])
        cert = (
            x509.CertificateBuilder()
            .subject_name(name)
            .issuer_name(name)
            .public_key(key.public_key())
            .serial_number(x509.random_serial_number())
            .not_valid_before(now - timedelta(days=1))
            .not_valid_after(now + timedelta(days=3650))
            .add_extension(x509.BasicConstraints(ca=True, path_length=None), critical=True)
            .add_extension(x509.SubjectKeyIdentifier.from_public_key(key.public_key()), critical=False)
            .add_extension(
                x509.KeyUsage(
                    digital_signature=True,
                    content_commitment=False,
                    key_encipherment=True,
                    data_encipherment=False,
                    key_agreement=False,
                    key_cert_sign=True,
                    crl_sign=True,
                    encipher_only=False,
                    decipher_only=False,
                ),
                critical=True,
            )
            .sign(key, hashes.SHA256())
        )
        self.key_path.write_bytes(
            key.private_bytes(
                serialization.Encoding.PEM,
                serialization.PrivateFormat.TraditionalOpenSSL,
                serialization.NoEncryption(),
            )
        )
        self.cert_path.write_bytes(cert.public_bytes(serialization.Encoding.PEM))
        os.chmod(self.key_path, 0o600)

    def leaf_paths(self, hostname: str) -> tuple[pathlib.Path, pathlib.Path]:
        safe = re.sub(r"[^A-Za-z0-9_.-]+", "_", hostname.lower()).strip("._")
        if not safe:
            safe = "unknown"
        return self.leaf_dir / f"{safe}.crt", self.leaf_dir / f"{safe}.key"

    def ensure_leaf(self, hostname: str, dns_names: list[str] | None = None) -> tuple[pathlib.Path, pathlib.Path]:
        cert_path, key_path = self.leaf_paths(hostname)
        if cert_path.exists() and key_path.exists():
            return cert_path, key_path
        try:
            from cryptography import x509
            from cryptography.hazmat.primitives import hashes, serialization
            from cryptography.hazmat.primitives.asymmetric import rsa
            from cryptography.x509.oid import ExtendedKeyUsageOID, NameOID
        except Exception as exc:  # pragma: no cover - depends on environment
            raise RuntimeError("cryptography is required to generate MITM leaf certs") from exc

        ca_cert = x509.load_pem_x509_certificate(self.cert_path.read_bytes())
        ca_key = serialization.load_pem_private_key(self.key_path.read_bytes(), password=None)
        key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
        now = datetime.now(timezone.utc)
        names = dns_names or [hostname]
        subject = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, hostname)])
        cert = (
            x509.CertificateBuilder()
            .subject_name(subject)
            .issuer_name(ca_cert.subject)
            .public_key(key.public_key())
            .serial_number(x509.random_serial_number())
            .not_valid_before(now - timedelta(days=1))
            .not_valid_after(now + timedelta(days=825))
            .add_extension(x509.SubjectAlternativeName([x509.DNSName(name) for name in names]), critical=False)
            .add_extension(x509.BasicConstraints(ca=False, path_length=None), critical=True)
            .add_extension(x509.SubjectKeyIdentifier.from_public_key(key.public_key()), critical=False)
            .add_extension(x509.AuthorityKeyIdentifier.from_issuer_public_key(ca_key.public_key()), critical=False)
            .add_extension(
                x509.KeyUsage(
                    digital_signature=True,
                    content_commitment=False,
                    key_encipherment=True,
                    data_encipherment=False,
                    key_agreement=False,
                    key_cert_sign=False,
                    crl_sign=False,
                    encipher_only=False,
                    decipher_only=False,
                ),
                critical=True,
            )
            .add_extension(
                x509.ExtendedKeyUsage([ExtendedKeyUsageOID.SERVER_AUTH]),
                critical=False,
            )
            .sign(ca_key, hashes.SHA256())
        )
        self.leaf_dir.mkdir(parents=True, exist_ok=True)
        key_path.write_bytes(
            key.private_bytes(
                serialization.Encoding.PEM,
                serialization.PrivateFormat.TraditionalOpenSSL,
                serialization.NoEncryption(),
            )
        )
        cert_path.write_bytes(cert.public_bytes(serialization.Encoding.PEM))
        os.chmod(key_path, 0o600)
        return cert_path, key_path


def make_server_context(cert_path: pathlib.Path, key_path: pathlib.Path) -> ssl.SSLContext:
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    with suppress(Exception):
        ctx.minimum_version = ssl.TLSVersion.TLSv1
    with suppress(Exception):
        ctx.set_ciphers("DEFAULT:@SECLEVEL=0")
    ctx.load_cert_chain(certfile=str(cert_path), keyfile=str(key_path))
    return ctx


def make_client_context() -> ssl.SSLContext:
    ctx = ssl._create_unverified_context()
    with suppress(Exception):
        ctx.minimum_version = ssl.TLSVersion.TLSv1
    with suppress(Exception):
        ctx.set_ciphers("DEFAULT:@SECLEVEL=0")
    return ctx


def host_matches(hostname: str, patterns: list[str]) -> bool:
    host = hostname.rstrip(".").lower()
    for raw in patterns:
        pattern = raw.rstrip(".").lower()
        if pattern.startswith("*."):
            suffix = pattern[1:]
            if host.endswith(suffix) and host != suffix[1:]:
                return True
        elif "*" in pattern:
            regex = "^" + re.escape(pattern).replace(r"\*", ".*") + "$"
            if re.match(regex, host):
                return True
        elif host == pattern:
            return True
    return False


def fallback_certificate_names(patterns: list[str]) -> list[str]:
    names: list[str] = []
    for raw in patterns:
        pattern = raw.rstrip(".").lower()
        if "*" not in pattern:
            names.append(pattern)
        elif pattern.startswith("*.") and pattern.count("*") == 1:
            names.append(pattern)
    if not names:
        names.append("d1-capture.invalid")
    return names


class DNSProtocol(asyncio.DatagramProtocol):
    def __init__(
        self,
        *,
        listen_ip: str,
        patterns: list[str],
        upstream: str,
        log: JsonlWriter,
        forward_unknown: bool,
    ) -> None:
        self.listen_ip = ipaddress.IPv4Address(listen_ip).packed
        self.patterns = patterns
        self.upstream = upstream
        self.log = log
        self.forward_unknown = forward_unknown
        self.transport: asyncio.DatagramTransport | None = None

    def connection_made(self, transport: asyncio.BaseTransport) -> None:
        self.transport = transport  # type: ignore[assignment]

    def datagram_received(self, data: bytes, addr: tuple[str, int]) -> None:
        asyncio.create_task(self.handle_query(data, addr))

    async def handle_query(self, data: bytes, addr: tuple[str, int]) -> None:
        try:
            response, log_obj = self.build_local_response(data)
            if response is None:
                if self.forward_unknown:
                    response = await asyncio.to_thread(forward_dns, data, self.upstream)
                    action = "forwarded"
                else:
                    response = build_dns_error(data, rcode=3)
                    action = "nxdomain"
                log_obj["action"] = action
            else:
                log_obj["action"] = "local"
            await self.log.write(log_obj)
            if self.transport is not None and response:
                self.transport.sendto(response, addr)
        except Exception as exc:
            await self.log.write({"ts": utc_ts(), "kind": "dns_error", "client": addr[0], "err": str(exc)})

    def build_local_response(self, data: bytes) -> tuple[bytes | None, dict[str, Any]]:
        if len(data) < 12:
            return build_dns_error(data, rcode=1), {"ts": utc_ts(), "kind": "dns", "error": "short"}
        ident, flags, qdcount, _, _, _ = struct.unpack("!HHHHHH", data[:12])
        offset = 12
        questions: list[tuple[str, int, int, bytes]] = []
        for _ in range(qdcount):
            qname_start = offset
            name, offset = parse_dns_name(data, offset)
            if offset + 4 > len(data):
                return build_dns_error(data, rcode=1), {"ts": utc_ts(), "kind": "dns", "error": "bad_question"}
            qtype, qclass = struct.unpack("!HH", data[offset : offset + 4])
            offset += 4
            questions.append((name, qtype, qclass, data[qname_start:offset]))

        names = [q[0] for q in questions]
        matched = any(host_matches(name, self.patterns) for name, _, _, _ in questions)
        log_obj = {"ts": utc_ts(), "kind": "dns", "names": names, "qtypes": [q[1] for q in questions]}
        if not matched:
            return None, log_obj

        answers = bytearray()
        answer_count = 0
        for index, (name, qtype, qclass, _) in enumerate(questions):
            if qclass != 1 or not host_matches(name, self.patterns):
                continue
            if qtype == 1:
                # Name pointer to the first question.  PS3 queries in this path
                # are one-question packets, and this remains valid for the first.
                pointer = 0xC00C if index == 0 else 0xC00C
                answers += struct.pack("!HHHIH", pointer, 1, 1, 30, 4)
                answers += self.listen_ip
                answer_count += 1
            elif qtype == 28:
                # Explicit NODATA for AAAA on matched hosts.
                continue

        qr_flags = 0x8180
        header = struct.pack("!HHHHHH", ident, qr_flags, qdcount, answer_count, 0, 0)
        question_blob = b"".join(q[3] for q in questions)
        log_obj["answer"] = str(ipaddress.IPv4Address(self.listen_ip))
        return header + question_blob + bytes(answers), log_obj


def parse_dns_name(data: bytes, offset: int) -> tuple[str, int]:
    labels: list[str] = []
    while True:
        if offset >= len(data):
            raise ValueError("DNS name exceeds packet")
        length = data[offset]
        offset += 1
        if length == 0:
            break
        if length & 0xC0:
            raise ValueError("compressed question names are not supported")
        if offset + length > len(data):
            raise ValueError("DNS label exceeds packet")
        labels.append(data[offset : offset + length].decode("ascii", errors="replace"))
        offset += length
    return ".".join(labels), offset


def build_dns_error(data: bytes, rcode: int) -> bytes:
    ident = data[:2] if len(data) >= 2 else b"\x00\x00"
    qd = data[4:6] if len(data) >= 6 else b"\x00\x00"
    return ident + struct.pack("!H", 0x8180 | (rcode & 0xF)) + qd + b"\x00\x00\x00\x00\x00\x00" + data[12:]


def forward_dns(data: bytes, upstream: str) -> bytes:
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
        sock.settimeout(3.0)
        sock.sendto(data, (upstream, 53))
        response, _ = sock.recvfrom(4096)
        return response


class MITMServer:
    def __init__(
        self,
        *,
        ca: CertificateAuthority,
        patterns: list[str],
        chunks: JsonlWriter,
        flows: JsonlWriter,
        listen_ip: str,
    ) -> None:
        self.ca = ca
        self.patterns = patterns
        self.chunks = chunks
        self.flows = flows
        self.listen_ip = listen_ip
        self.client_context = make_client_context()
        self.leaf_contexts: dict[str, ssl.SSLContext] = {}
        self.sni_by_ssl_id: dict[int, str] = {}
        self.conn_counter = 0

    def base_context(self) -> ssl.SSLContext:
        fallback_names = fallback_certificate_names(self.patterns)
        cert_path, key_path = self.ca.ensure_leaf("d1-capture-default", fallback_names)
        ctx = make_server_context(cert_path, key_path)

        def sni_callback(sslobj: ssl.SSLObject, server_name: str | None, _ctx: ssl.SSLContext) -> None:
            hostname = (server_name or "unknown.invalid").rstrip(".").lower()
            self.sni_by_ssl_id[id(sslobj)] = hostname
            sslobj.context = self.context_for_host(hostname)

        ctx.set_servername_callback(sni_callback)
        return ctx

    def context_for_host(self, hostname: str) -> ssl.SSLContext:
        if hostname not in self.leaf_contexts:
            cert_path, key_path = self.ca.ensure_leaf(hostname)
            self.leaf_contexts[hostname] = make_server_context(cert_path, key_path)
        return self.leaf_contexts[hostname]

    def next_conn_id(self, scheme: str) -> str:
        self.conn_counter += 1
        return f"{scheme}-{self.conn_counter:06d}-{secrets.token_hex(3)}"

    async def handle_https(self, reader: asyncio.StreamReader, writer: asyncio.StreamWriter) -> None:
        conn_id = self.next_conn_id("https")
        peer = writer.get_extra_info("peername")
        sslobj = writer.get_extra_info("ssl_object")
        host = self.sni_by_ssl_id.get(id(sslobj), "unknown.invalid")
        initial = b""
        if not host_matches(host, self.patterns):
            try:
                initial = await asyncio.wait_for(reader.read(65536), timeout=10)
            except (asyncio.TimeoutError, ConnectionError, OSError):
                initial = b""
            host = host_from_http_request(initial) or host
        await self._handle_proxy_connection(
            conn_id,
            "https",
            host,
            443,
            reader,
            writer,
            peer,
            initial_client_data=initial,
        )

    async def handle_http(self, reader: asyncio.StreamReader, writer: asyncio.StreamWriter) -> None:
        conn_id = self.next_conn_id("http")
        peer = writer.get_extra_info("peername")
        first = await reader.read(65536)
        host = host_from_http_request(first) or "unknown.invalid"
        await self._handle_proxy_connection(conn_id, "http", host, 80, reader, writer, peer, initial_client_data=first)

    async def _handle_proxy_connection(
        self,
        conn_id: str,
        scheme: str,
        host: str,
        port: int,
        client_reader: asyncio.StreamReader,
        client_writer: asyncio.StreamWriter,
        peer: Any,
        *,
        initial_client_data: bytes = b"",
    ) -> None:
        client_bytes = bytearray(initial_client_data)
        server_bytes = bytearray()
        if initial_client_data:
            await self.log_chunk(conn_id, scheme, host, "client_to_server", initial_client_data)

        if not host_matches(host, self.patterns):
            await self.flows.write(
                {"ts": utc_ts(), "conn_id": conn_id, "scheme": scheme, "host": host, "peer": str(peer), "error": "host_not_in_mitm_patterns"}
            )
            client_writer.close()
            await client_writer.wait_closed()
            return

        try:
            if scheme == "https":
                upstream_reader, upstream_writer = await asyncio.open_connection(
                    host,
                    port,
                    ssl=self.client_context,
                    server_hostname=host,
                )
            else:
                upstream_reader, upstream_writer = await asyncio.open_connection(host, port)
        except Exception as exc:
            await self.flows.write(
                {"ts": utc_ts(), "conn_id": conn_id, "scheme": scheme, "host": host, "peer": str(peer), "error": f"upstream_connect_failed: {exc}"}
            )
            client_writer.close()
            await client_writer.wait_closed()
            return

        if initial_client_data:
            upstream_writer.write(initial_client_data)
            await upstream_writer.drain()

        async def pump(
            src: asyncio.StreamReader,
            dst: asyncio.StreamWriter,
            direction: str,
            sink: bytearray,
        ) -> None:
            while True:
                try:
                    data = await src.read(65536)
                except (ConnectionError, OSError):
                    break
                if not data:
                    break
                sink += data
                await self.log_chunk(conn_id, scheme, host, direction, data)
                try:
                    dst.write(data)
                    await dst.drain()
                except (ConnectionError, OSError):
                    break
            with suppress(Exception):
                dst.write_eof()

        try:
            await asyncio.gather(
                pump(client_reader, upstream_writer, "client_to_server", client_bytes),
                pump(upstream_reader, client_writer, "server_to_client", server_bytes),
                return_exceptions=True,
            )
        finally:
            await close_writer(upstream_writer)
            await close_writer(client_writer)

        await self.write_flows(conn_id, scheme, host, peer, bytes(client_bytes), bytes(server_bytes))

    async def log_chunk(self, conn_id: str, scheme: str, host: str, direction: str, data: bytes) -> None:
        await self.chunks.write(
            {
                "ts": utc_ts(),
                "conn_id": conn_id,
                "scheme": scheme,
                "host": host,
                "direction": direction,
                "len": len(data),
                "data_b64": b64(data),
            }
        )

    async def write_flows(
        self,
        conn_id: str,
        scheme: str,
        host: str,
        peer: Any,
        client_data: bytes,
        server_data: bytes,
    ) -> None:
        requests = parse_http_messages(client_data, response=False)
        responses = parse_http_messages(server_data, response=True)
        count = max(len(requests), len(responses), 1)
        for index in range(count):
            req = requests[index] if index < len(requests) else None
            resp = responses[index] if index < len(responses) else None
            await self.flows.write(
                {
                    "ts": utc_ts(),
                    "conn_id": conn_id,
                    "index": index,
                    "scheme": scheme,
                    "host": host,
                    "peer": str(peer),
                    "request": req,
                    "response": resp,
                    "client_bytes": len(client_data),
                    "server_bytes": len(server_data),
                }
            )


def host_from_http_request(data: bytes) -> str | None:
    headers_end = data.find(b"\r\n\r\n")
    if headers_end < 0:
        return None
    header_lines = data[:headers_end].split(b"\r\n")[1:]
    for line in header_lines:
        name, sep, value = line.partition(b":")
        if sep and name.lower() == b"host":
            return value.strip().decode("ascii", errors="ignore").split(":", 1)[0].rstrip(".").lower()
    return None


def parse_http_messages(data: bytes, *, response: bool) -> list[dict[str, Any]]:
    messages: list[dict[str, Any]] = []
    offset = 0
    while offset < len(data):
        header_end = data.find(b"\r\n\r\n", offset)
        if header_end < 0:
            break
        header_blob = data[offset:header_end]
        lines = header_blob.split(b"\r\n")
        if not lines:
            break
        start_line = lines[0].decode("iso-8859-1", errors="replace")
        if response and not start_line.startswith("HTTP/"):
            break
        if not response and not re.match(rb"^[A-Z]+ ", lines[0]):
            break
        headers: list[tuple[str, str]] = []
        content_length: int | None = 0
        chunked = False
        for raw in lines[1:]:
            name, sep, value = raw.partition(b":")
            if not sep:
                continue
            name_text = name.decode("iso-8859-1", errors="replace")
            value_text = value.strip().decode("iso-8859-1", errors="replace")
            headers.append((name_text, value_text))
            if name.lower() == b"content-length":
                with suppress(ValueError):
                    content_length = int(value.strip())
            elif name.lower() == b"transfer-encoding" and b"chunked" in value.lower():
                chunked = True
                content_length = None

        body_start = header_end + 4
        if chunked:
            body, next_offset = read_chunked_body(data, body_start)
            if body is None:
                break
        else:
            body_len = content_length or 0
            if body_start + body_len > len(data):
                break
            body = data[body_start : body_start + body_len]
            next_offset = body_start + body_len

        doc: dict[str, Any] = {
            "start_line": start_line,
            "headers": headers,
            "body_len": len(body),
            "body_b64": b64(body),
        }
        if response:
            parts = start_line.split(" ", 2)
            if len(parts) >= 2:
                with suppress(ValueError):
                    doc["status"] = int(parts[1])
                doc["reason"] = parts[2] if len(parts) > 2 else ""
        else:
            parts = start_line.split(" ", 2)
            if len(parts) >= 2:
                doc["method"] = parts[0]
                doc["path"] = parts[1]
        messages.append(doc)
        offset = next_offset
    return messages


def read_chunked_body(data: bytes, offset: int) -> tuple[bytes | None, int]:
    out = bytearray()
    while True:
        line_end = data.find(b"\r\n", offset)
        if line_end < 0:
            return None, offset
        line = data[offset:line_end].split(b";", 1)[0]
        try:
            size = int(line, 16)
        except ValueError:
            return None, offset
        offset = line_end + 2
        if offset + size + 2 > len(data):
            return None, offset
        out += data[offset : offset + size]
        offset += size + 2
        if size == 0:
            return bytes(out), offset


async def close_writer(writer: asyncio.StreamWriter) -> None:
    writer.close()
    try:
        await writer.wait_closed()
    except BaseException:
        pass


def start_tcpdump(args: argparse.Namespace, out_dir: pathlib.Path) -> subprocess.Popen[bytes] | None:
    if args.no_tcpdump:
        return None
    tcpdump = shutil.which(args.tcpdump)
    if tcpdump is None:
        raise RuntimeError(f"tcpdump binary not found: {args.tcpdump}")
    pcap_path = out_dir / "traffic.pcap"
    cmd = [tcpdump, "-i", args.interface, "-s", "0", "-w", str(pcap_path)]
    filters: list[str] = []
    if args.ps3_ip:
        filters.extend(["host", args.ps3_ip])
    if args.tcpdump_filter:
        if filters:
            filters.append("and")
        filters.extend(args.tcpdump_filter.split())
    if filters:
        cmd.extend(filters)
    return subprocess.Popen(cmd)


async def run(args: argparse.Namespace) -> int:
    out_dir = args.out_dir.expanduser()
    if args.timestamped_out_dir:
        out_dir = out_dir / datetime.now().strftime("%Y%m%d-%H%M%S")
    out_dir.mkdir(parents=True, exist_ok=True)

    ca = CertificateAuthority(
        cert_path=args.ca_cert.expanduser(),
        key_path=args.ca_key.expanduser(),
        leaf_dir=out_dir / "leaf-certs",
    )
    ca.ensure()
    if args.init_ca_only:
        print(f"CA certificate: {ca.cert_path}")
        print(f"CA key:         {ca.key_path}")
        return 0

    if not args.listen_ip:
        raise SystemExit("--listen-ip is required unless --init-ca-only is used")
    ipaddress.IPv4Address(args.listen_ip)
    if not args.interface and not args.no_tcpdump:
        raise SystemExit("--interface is required unless --no-tcpdump is used")

    patterns = list(args.domain)
    chunks = JsonlWriter(out_dir / "https_chunks.jsonl")
    flows = JsonlWriter(out_dir / "https_flows.jsonl")
    dns_log = JsonlWriter(out_dir / "dns.jsonl")
    tcpdump_proc: subprocess.Popen[bytes] | None = None
    servers: list[asyncio.AbstractServer] = []
    dns_transport: asyncio.DatagramTransport | None = None
    try:
        metadata = {
            "started_at": utc_ts(),
            "listen_ip": args.listen_ip,
            "interface": args.interface,
            "dns_port": args.dns_port,
            "http_port": args.http_port,
            "https_port": args.https_port,
            "patterns": patterns,
            "ca_cert": str(ca.cert_path),
            "pcap": str(out_dir / "traffic.pcap"),
            "https_flows": str(out_dir / "https_flows.jsonl"),
            "https_chunks": str(out_dir / "https_chunks.jsonl"),
            "dns_log": str(out_dir / "dns.jsonl"),
        }
        (out_dir / "capture_metadata.json").write_text(json.dumps(metadata, indent=2) + "\n", encoding="utf-8")

        tcpdump_proc = start_tcpdump(args, out_dir)
        if tcpdump_proc is not None:
            print(f"tcpdump writing {out_dir / 'traffic.pcap'} on {args.interface}")

        loop = asyncio.get_running_loop()
        dns_transport, _ = await loop.create_datagram_endpoint(
            lambda: DNSProtocol(
                listen_ip=args.listen_ip,
                patterns=patterns,
                upstream=args.dns_upstream,
                log=dns_log,
                forward_unknown=not args.no_dns_forward,
            ),
            local_addr=(args.listen_ip, args.dns_port),
        )
        print(f"DNS listening on {args.listen_ip}:{args.dns_port}")

        mitm = MITMServer(ca=ca, patterns=patterns, chunks=chunks, flows=flows, listen_ip=args.listen_ip)
        https_server = await asyncio.start_server(
            mitm.handle_https,
            args.listen_ip,
            args.https_port,
            ssl=mitm.base_context(),
        )
        servers.append(https_server)
        print(f"HTTPS MITM listening on {args.listen_ip}:{args.https_port}")

        if not args.no_http:
            http_server = await asyncio.start_server(mitm.handle_http, args.listen_ip, args.http_port)
            servers.append(http_server)
            print(f"HTTP MITM listening on {args.listen_ip}:{args.http_port}")

        print(f"plaintext HTTP log: {out_dir / 'https_flows.jsonl'}")
        print(f"CA to embed with tools/ps3_capture_patch_elf.py: {ca.cert_path}")
        stop = asyncio.Event()
        for sig in (signal.SIGINT, signal.SIGTERM):
            with suppress(NotImplementedError):
                loop.add_signal_handler(sig, stop.set)
        await stop.wait()
    finally:
        for server in servers:
            server.close()
            await server.wait_closed()
        if dns_transport is not None:
            dns_transport.close()
        if tcpdump_proc is not None:
            tcpdump_proc.terminate()
            with suppress(subprocess.TimeoutExpired):
                tcpdump_proc.wait(timeout=5)
            if tcpdump_proc.poll() is None:
                tcpdump_proc.kill()
        chunks.close()
        flows.close()
        dns_log.close()
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--listen-ip", help="Mac IPv4 address on the PS3-facing network")
    parser.add_argument(
        "--interface",
        help="tcpdump interface facing the PS3; on macOS bridge setups use the member interface, not bridge1",
    )
    parser.add_argument("--ps3-ip", help="optional tcpdump filter for the PS3 IPv4 address")
    parser.add_argument("--out-dir", type=pathlib.Path, default=pathlib.Path("captures/ps3/traffic"))
    parser.add_argument("--timestamped-out-dir", action="store_true", default=True)
    parser.add_argument("--no-timestamped-out-dir", dest="timestamped_out_dir", action="store_false")
    parser.add_argument("--ca-cert", type=pathlib.Path, default=pathlib.Path(".d1/ps3-capture-ca/ca.pem"))
    parser.add_argument("--ca-key", type=pathlib.Path, default=pathlib.Path(".d1/ps3-capture-ca/ca.key"))
    parser.add_argument("--init-ca-only", action="store_true", help="create/reuse the CA and exit")
    parser.add_argument("--dns-port", type=int, default=53)
    parser.add_argument("--dns-upstream", default="8.8.8.8")
    parser.add_argument("--no-dns-forward", action="store_true", help="return NXDOMAIN for unmatched DNS names")
    parser.add_argument("--http-port", type=int, default=80)
    parser.add_argument("--https-port", type=int, default=443)
    parser.add_argument("--no-http", action="store_true")
    parser.add_argument("--tcpdump", default="tcpdump")
    parser.add_argument("--no-tcpdump", action="store_true")
    parser.add_argument("--tcpdump-filter", default="", help="extra tcpdump filter expression appended after PS3 host filter")
    parser.add_argument(
        "--domain",
        action="append",
        default=list(DEFAULT_DNS_PATTERNS),
        help="domain or wildcard pattern to answer locally and MITM; may be repeated",
    )
    return asyncio.run(run(parser.parse_args()))


if __name__ == "__main__":
    raise SystemExit(main())
