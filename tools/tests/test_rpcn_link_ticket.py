"""Tests for the downloadable RPCN link-ticket client script."""

import importlib.util
from pathlib import Path
import ssl
import struct
import unittest

_SPEC = importlib.util.spec_from_file_location(
    "rpcn_link_ticket",
    Path(__file__).resolve().parents[2]
    / "v2/internal/accountservice/downloads/rpcn_link_ticket.py",
)
rpcn_link_ticket = importlib.util.module_from_spec(_SPEC)
_SPEC.loader.exec_module(rpcn_link_ticket)


class FakeSocket:
    def __init__(self, wire):
        self.wire = wire
        self.sent = []

    def recv(self, size):
        chunk = self.wire[: min(size, 3)]
        self.wire = self.wire[len(chunk) :]
        return chunk

    def sendall(self, data):
        self.sent.append(data)

    def getpeercert(self, binary_form=False):
        return b"untrusted certificate"


def make_packet(kind, command, request_id, data):
    return rpcn_link_ticket.HEADER.pack(kind, command, 15 + len(data), request_id) + data


class TicketTests(unittest.TestCase):
    def test_tls_pin_rejected_before_credentials(self):
        sock = FakeSocket(b"")
        with self.assertRaisesRegex(ValueError, "no credentials sent"):
            rpcn_link_ticket.get_ticket(
                sock,
                {"NPID": "Alice", "Password": "secret"},
                "game",
                rpcn_link_ticket.PUBLIC_RPCN_TLS_SHA256,
            )
        self.assertEqual(sock.sent, [])

    def test_public_pin_only_applies_to_official_endpoint(self):
        ctx, pin = rpcn_link_ticket.tls_settings("np.rpcs3.net", 31313)
        self.assertEqual(pin, rpcn_link_ticket.PUBLIC_RPCN_TLS_SHA256)
        self.assertEqual(ctx.verify_mode, ssl.CERT_NONE)
        for host, port in [("custom.example", 31313), ("np.rpcs3.net", 1234)]:
            ctx, pin = rpcn_link_ticket.tls_settings(host, port)
            self.assertIsNone(pin)
            self.assertEqual(ctx.verify_mode, ssl.CERT_REQUIRED)
            self.assertTrue(ctx.check_hostname)

    def test_login_and_fragmented_ticket(self):
        ticket = b"fake-NP-ticket"
        wire = (
            make_packet(3, 0, 0, struct.pack("<I", 32))
            + make_packet(1, 0, 1, b"\0")
            + make_packet(2, 7, 0, b"notification")
            + make_packet(1, 28, 2, b"\0" + struct.pack("<I", len(ticket)) + ticket)
        )
        sock = FakeSocket(wire)
        credentials = {
            "NPID": "Alice",
            "Password": "test-hash",
            "Token": "test-token",
        }
        result = rpcn_link_ticket.get_ticket(sock, credentials, "UP0002-BLUS31181_00")
        self.assertEqual(result, ticket)
        self.assertEqual(sock.sent[0][15:], b"Alice\0test-hash\0test-token\0")
        self.assertEqual(
            sock.sent[1][15:],
            b"UP0002-BLUS31181_00\0" + struct.pack("<I", 0),
        )

    def test_linking_challenge_is_in_signed_cookie(self):
        ticket = b"challenge-ticket"
        wire = (
            make_packet(3, 0, 0, struct.pack("<I", 32))
            + make_packet(1, 0, 1, b"\0")
            + make_packet(1, 28, 2, b"\0" + struct.pack("<I", len(ticket)) + ticket)
        )
        sock = FakeSocket(wire)
        result = rpcn_link_ticket.get_ticket(
            sock,
            {"NPID": "Alice", "Password": "test"},
            "game",
            challenge="browser-session",
        )
        self.assertEqual(result, ticket)
        cookie = b"ad-astra:link:browser-session"
        self.assertEqual(
            sock.sent[1][15:],
            b"game\0" + struct.pack("<I", len(cookie)) + cookie,
        )

    def test_reject_unknown_version_before_credentials(self):
        sock = FakeSocket(make_packet(3, 0, 0, struct.pack("<I", 999)))
        with self.assertRaises(ValueError):
            rpcn_link_ticket.get_ticket(
                sock,
                {"NPID": "Alice", "Password": "secret"},
                "game",
            )
        self.assertEqual(sock.sent, [])

    def test_reject_bad_size(self):
        sock = FakeSocket(rpcn_link_ticket.HEADER.pack(1, 0, 14, 0))
        with self.assertRaises(ValueError):
            rpcn_link_ticket.receive(sock)


if __name__ == "__main__":
    unittest.main()
