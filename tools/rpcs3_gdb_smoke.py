#!/usr/bin/env python3
"""Smoke-test RPCS3's GDB remote stub without requiring interactive GDB."""

from __future__ import annotations

import argparse
import socket
import sys
import time


def checksum(payload: str) -> str:
    return f"{sum(payload.encode('ascii')) & 0xff:02x}"


class Remote:
    def __init__(self, host: str, port: int, timeout: float) -> None:
        self.sock = socket.create_connection((host, port), timeout=timeout)
        self.sock.settimeout(timeout)

    def close(self) -> None:
        self.sock.close()

    def _read_exact(self, count: int) -> bytes:
        out = bytearray()
        while len(out) < count:
            chunk = self.sock.recv(count - len(out))
            if not chunk:
                raise EOFError("remote closed while reading")
            out.extend(chunk)
        return bytes(out)

    def _read_packet(self) -> str:
        while True:
            c = self._read_exact(1)
            if c == b"$":
                break
        payload = bytearray()
        while True:
            c = self._read_exact(1)
            if c == b"#":
                break
            if c == b"}":
                escaped = self._read_exact(1)[0] ^ 0x20
                payload.append(escaped)
                continue
            payload.extend(c)
        expected = self._read_exact(2).decode("ascii")
        text = payload.decode("ascii", errors="replace")
        actual = checksum(text)
        self.sock.sendall(b"+" if actual == expected.lower() else b"-")
        if actual != expected.lower():
            raise ValueError(f"bad checksum from remote: got {expected}, expected {actual}, payload {text!r}")
        return text

    def send(self, payload: str, *, wait_reply: bool = True, timeout: float | None = None) -> str | None:
        if timeout is not None:
            old_timeout = self.sock.gettimeout()
            self.sock.settimeout(timeout)
        else:
            old_timeout = None

        try:
            packet = f"${payload}#{checksum(payload)}".encode("ascii")
            self.sock.sendall(packet)
            ack = self._read_exact(1)
            if ack != b"+":
                raise ValueError(f"remote rejected packet {payload!r}: ack={ack!r}")
            if not wait_reply:
                return None
            return self._read_packet()
        finally:
            if old_timeout is not None:
                self.sock.settimeout(old_timeout)

    def interrupt(self) -> str:
        self.sock.sendall(b"\x03")
        return self._read_packet()


def connect_with_retry(host: str, port: int, timeout: float, deadline: float) -> Remote:
    last_error: Exception | None = None
    end = time.time() + deadline
    while time.time() < end:
        try:
            return Remote(host, port, timeout)
        except OSError as exc:
            last_error = exc
            time.sleep(0.1)
    raise TimeoutError(f"could not connect to {host}:{port}: {last_error}")


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=2345)
    parser.add_argument("--address", default="0x00f0fcb4", help="PPU address for a software breakpoint.")
    parser.add_argument("--break-timeout", type=float, default=45.0)
    parser.add_argument("--connect-deadline", type=float, default=15.0)
    parser.add_argument("--socket-timeout", type=float, default=3.0)
    args = parser.parse_args(argv)

    addr = int(args.address, 0)
    remote = connect_with_retry(args.host, args.port, args.socket_timeout, args.connect_deadline)
    breakpoint_inserted = False
    breakpoint_removed = False
    detached = False
    exit_code = 1
    try:
        print(f"connected {args.host}:{args.port}")
        print(f"qSupported -> {remote.send('qSupported')}")
        print(f"? -> {remote.send('?')}")
        bp = f"Z0,{addr:08x},4"
        bp_reply = remote.send(bp)
        print(f"{bp} -> {bp_reply}")
        if bp_reply != "OK":
            exit_code = 2
            return exit_code
        breakpoint_inserted = True

        try:
            stop = remote.send("c", timeout=args.break_timeout)
            print(f"c -> {stop}")
        except socket.timeout:
            print("continue timed out; sending Ctrl-C")
            stop = remote.interrupt()
            print(f"interrupt -> {stop}")
            exit_code = 3
        except EOFError as exc:
            print(f"remote closed during continue: {exc}")
            exit_code = 6
            return exit_code

        remove = f"z0,{addr:08x},4"
        print(f"{remove} -> {remote.send(remove)}")
        breakpoint_removed = True
        print(f"D -> {remote.send('D')}")
        detached = True

        if exit_code == 3:
            return exit_code
        if stop and stop.startswith("T05") and f"40:00000000{addr:08x}" in stop:
            exit_code = 0
        elif stop and stop.startswith("T05"):
            exit_code = 4
        else:
            exit_code = 5
        return exit_code
    finally:
        if breakpoint_inserted and not breakpoint_removed:
            try:
                remove = f"z0,{addr:08x},4"
                print(f"{remove} cleanup -> {remote.send(remove)}")
            except Exception as exc:
                print(f"cleanup remove failed: {exc}", file=sys.stderr)
        if not detached:
            try:
                print(f"D cleanup -> {remote.send('D')}")
            except Exception as exc:
                print(f"cleanup detach failed: {exc}", file=sys.stderr)
        remote.close()


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
