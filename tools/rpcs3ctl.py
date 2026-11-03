#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.11"
# dependencies = [
#   "Pillow>=10.0.0",
#   "PyYAML>=6.0.0",
# ]
# ///
"""Small RPCS3 control helper for Destiny 1 private-server work.

Most commands intentionally stay stdlib-only. The YAML flow runner uses the
inline uv script metadata above for PyYAML and Pillow. The custom D1 RPCS3
build extends PINE with deterministic pad input and native screenshot triggers;
process launch/stop and ordinary window capture remain CLI/macOS operations.
"""

from __future__ import annotations

import argparse
import ctypes
import datetime as dt
import ipaddress
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import signal
import socket
import struct
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
import zlib
from typing import Any


REPO_ROOT = Path(__file__).resolve().parents[1]
STATE_DIR = REPO_ROOT / ".d1"
PID_FILE = STATE_DIR / "rpcs3.pid"
LOG_FILE = STATE_DIR / "rpcs3.log"
SCREENSHOT_DIR = STATE_DIR / "screenshots"

LOCAL_D1_RPCS3_BIN = (
    STATE_DIR / "rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app/Contents/MacOS/rpcs3"
)
SYSTEM_RPCS3_BIN = Path("/Applications/RPCS3.app/Contents/MacOS/rpcs3")
DEFAULT_RPCS3_BIN = LOCAL_D1_RPCS3_BIN if LOCAL_D1_RPCS3_BIN.is_file() else SYSTEM_RPCS3_BIN
DEFAULT_IPC_PORT = 28012
DEFAULT_DESTINY_GAME_ID = "NPUB31202"
DNS_QUERY_RE = re.compile(r"DnsHook: DNS query for (?P<host>\S+)")
DNS_SOLVE_RE = re.compile(r"DnsHook: Solving (?P<host>\S+) to (?P<ip>\d+(?:\.\d+){3})")
CONNECT_RE = re.compile(r"\[Native\] Attempting to connect on (?P<address>.+):(?P<port>\d+)")
NET_KEYS = {
    "Bind address",
    "Clans Enabled",
    "Derive MAC from PSID",
    "DNS address",
    "IP address",
    "IP swap list",
    "Internet enabled",
    "PSN Country",
    "PSN status",
    "UPNP Enabled",
}
D1_PAD_OP_SET = 0xD0
D1_PAD_OP_CLEAR = 0xD1
D1_PAD_OP_GET = 0xD2
D1_PAD_OP_CAPS = 0xD3
D1_SCREENSHOT_OP = 0xD4
D1_RSX_CAPTURE_OP = 0xD7
D1_PAD_ALL_PORTS = 0xFF
D1_PAD_BUTTON_BITS = {
    "dpad_up": 0,
    "up": 0,
    "dpad_down": 1,
    "down": 1,
    "dpad_left": 2,
    "left": 2,
    "dpad_right": 3,
    "right": 3,
    "start": 4,
    "select": 5,
    "ps": 6,
    "cross": 7,
    "square": 8,
    "circle": 9,
    "triangle": 10,
    "l1": 11,
    "r1": 12,
    "l3": 13,
    "r3": 14,
    "l2": 15,
    "r2": 16,
}
_pad_sequence = 0


def resolve_rpcs3_bin(value: str | os.PathLike[str] | None = None) -> Path:
    return Path(value or os.environ.get("RPCS3_BIN", DEFAULT_RPCS3_BIN)).expanduser()


def is_local_d1_rpcs3_build(path: Path) -> bool:
    try:
        path.resolve().relative_to((STATE_DIR / "rpcs3-src").resolve())
        return True
    except ValueError:
        return False


def qt_plugin_env_for_local_build() -> dict[str, str]:
    if sys.platform != "darwin":
        return {}
    for base in (Path("/opt/homebrew/share/qt/plugins"), Path("/usr/local/share/qt/plugins")):
        platform_dir = base / "platforms"
        cocoa_plugin = platform_dir / "libqcocoa.dylib"
        if cocoa_plugin.is_file():
            return {
                "QT_PLUGIN_PATH": str(base),
                "QT_QPA_PLATFORM_PLUGIN_PATH": str(platform_dir),
            }
    return {}


def launch_env_for_rpcs3(rpcs3_bin: Path) -> tuple[dict[str, str], dict[str, str]]:
    env = os.environ.copy()
    applied: dict[str, str] = {}
    if is_local_d1_rpcs3_build(rpcs3_bin):
        for key, value in qt_plugin_env_for_local_build().items():
            env.setdefault(key, value)
            applied[key] = env[key]
    return env, applied


def rpcs3_config_dir() -> Path:
    if sys.platform == "darwin":
        return Path.home() / "Library/Application Support/rpcs3"
    if os.name == "nt":
        return Path(os.environ.get("APPDATA", Path.home() / "AppData/Roaming")) / "rpcs3"
    return Path(os.environ.get("XDG_CONFIG_HOME", Path.home() / ".config")) / "rpcs3"


def rpcs3_config_path() -> Path:
    return rpcs3_config_dir() / "config.yml"


def rpcs3_cache_dir() -> Path:
    if sys.platform == "darwin":
        return Path.home() / "Library/Caches/rpcs3"
    if os.name == "nt":
        return Path(os.environ.get("LOCALAPPDATA", Path.home() / "AppData/Local")) / "rpcs3"
    return Path(os.environ.get("XDG_CACHE_HOME", Path.home() / ".cache")) / "rpcs3"


def rpcs3_runtime_log_path() -> Path:
    configured_log = os.environ.get("RPCS3_RUNTIME_LOG")
    if configured_log:
        return Path(configured_log)
    return rpcs3_cache_dir() / "RPCS3.log"


def print_json(data: Any) -> None:
    print(json.dumps(data, indent=2, sort_keys=True))


def next_pad_sequence() -> int:
    global _pad_sequence
    _pad_sequence = (_pad_sequence + 1) & 0xFFFFFFFF
    return _pad_sequence


def validate_ipv4(value: str) -> str:
    try:
        return str(ipaddress.IPv4Address(value))
    except ipaddress.AddressValueError as exc:
        raise ValueError(f"expected IPv4 address, got {value!r}") from exc


def quote_yaml_scalar(value: str) -> str:
    if value == "":
        return '""'
    if any(char in value for char in ":#{}[],&*?!|>'\"%@`") or value.strip() != value:
        return json.dumps(value)
    return value


def unquote_yaml_scalar(value: str) -> str:
    value = value.strip()
    if len(value) >= 2 and value[0] == value[-1] == '"':
        try:
            return json.loads(value)
        except json.JSONDecodeError:
            return value[1:-1]
    return value


def load_rpcs3_config_lines() -> list[str]:
    path = rpcs3_config_path()
    if not path.exists():
        raise FileNotFoundError(f"RPCS3 config not found: {path}")
    return path.read_text(encoding="utf-8").splitlines()


def net_block_bounds(lines: list[str]) -> tuple[int, int]:
    start = next((index for index, line in enumerate(lines) if line == "Net:"), None)
    if start is None:
        return len(lines), len(lines)
    end = len(lines)
    for index in range(start + 1, len(lines)):
        line = lines[index]
        if line and not line.startswith(" ") and line.endswith(":"):
            end = index
            break
    return start, end


def read_net_config() -> dict[str, str]:
    lines = load_rpcs3_config_lines()
    start, end = net_block_bounds(lines)
    if start == len(lines):
        return {}

    values: dict[str, str] = {}
    for line in lines[start + 1 : end]:
        if not line.startswith("  ") or ":" not in line:
            continue
        key, value = line.strip().split(":", 1)
        if key in NET_KEYS:
            values[key] = unquote_yaml_scalar(value)
    return values


def write_net_config(updates: dict[str, str]) -> None:
    lines = load_rpcs3_config_lines()
    start, end = net_block_bounds(lines)
    if start == len(lines):
        lines.extend(["Net:"])
        start = len(lines) - 1
        end = len(lines)

    net_lines = lines[start + 1 : end]
    seen: set[str] = set()
    rewritten: list[str] = []
    for line in net_lines:
        stripped = line.strip()
        if line.startswith("  ") and ":" in stripped:
            key = stripped.split(":", 1)[0]
            if key in updates:
                rewritten.append(f"  {key}: {quote_yaml_scalar(updates[key])}")
                seen.add(key)
                continue
        rewritten.append(line)

    insertions = [f"  {key}: {quote_yaml_scalar(updates[key])}" for key in sorted(updates) if key not in seen]
    lines[start + 1 : end] = rewritten + insertions
    rpcs3_config_path().write_text("\n".join(lines) + "\n", encoding="utf-8")


def parse_swap_list(value: str) -> list[dict[str, str]]:
    swaps: list[dict[str, str]] = []
    for item in value.split("&&"):
        item = item.strip()
        if not item:
            continue
        if "=" not in item:
            swaps.append({"pattern": item, "ip": "", "error": "missing ="})
            continue
        pattern, ip = item.split("=", 1)
        swaps.append({"pattern": pattern, "ip": ip})
    return swaps


def format_swap_list(swaps: list[dict[str, str]]) -> str:
    return "&&".join(f"{swap['pattern']}={swap['ip']}" for swap in swaps)


def normalize_swap_entry(entry: str) -> dict[str, str]:
    if "=" not in entry:
        raise ValueError(f"swap entry must be HOST_PATTERN=IPv4, got {entry!r}")
    pattern, ip = entry.split("=", 1)
    pattern = pattern.strip()
    ip = validate_ipv4(ip.strip())
    if not pattern:
        raise ValueError("swap host pattern cannot be empty")
    return {"pattern": pattern, "ip": ip}


def summarize_keyed_events(events: list[dict[str, Any]], key_fields: tuple[str, ...]) -> list[dict[str, Any]]:
    summary: dict[tuple[Any, ...], dict[str, Any]] = {}
    for event in events:
        key = tuple(event[field] for field in key_fields)
        item = summary.get(key)
        if item is None:
            item = {field: event[field] for field in key_fields}
            item["count"] = 0
            item["first_line"] = event["line"]
            summary[key] = item
        item["count"] += 1
        item["last_line"] = event["line"]
    return sorted(summary.values(), key=lambda item: (item["first_line"], item.get("host", ""), item.get("address", "")))


def read_log_lines(path: Path, tail_lines: int | None = None) -> tuple[int, list[str]]:
    lines = path.read_text(encoding="utf-8", errors="replace").splitlines()
    if tail_lines is None or tail_lines <= 0 or tail_lines >= len(lines):
        return 1, lines
    first_line = len(lines) - tail_lines + 1
    return first_line, lines[-tail_lines:]


def parse_rpcs3_network_log(path: Path, tail_lines: int | None = None, include_events: bool = False) -> dict[str, Any]:
    first_line, lines = read_log_lines(path, tail_lines)
    dns_queries: list[dict[str, Any]] = []
    dns_answers: list[dict[str, Any]] = []
    connects: list[dict[str, Any]] = []
    events: list[dict[str, Any]] = []

    for offset, line in enumerate(lines):
        line_no = first_line + offset
        if match := DNS_QUERY_RE.search(line):
            event = {"type": "dns_query", "line": line_no, "host": match.group("host")}
            dns_queries.append(event)
            events.append(event)
            continue
        if match := DNS_SOLVE_RE.search(line):
            event = {"type": "dns_answer", "line": line_no, "host": match.group("host"), "ip": match.group("ip")}
            dns_answers.append(event)
            events.append(event)
            continue
        if match := CONNECT_RE.search(line):
            event = {
                "type": "connect",
                "line": line_no,
                "address": match.group("address").strip(),
                "port": int(match.group("port")),
            }
            connects.append(event)
            events.append(event)

    result = {
        "log": str(path),
        "line_start": first_line,
        "line_end": first_line + len(lines) - 1 if lines else 0,
        "dns_queries": summarize_keyed_events(dns_queries, ("host",)),
        "dns_answers": summarize_keyed_events(dns_answers, ("host", "ip")),
        "connects": summarize_keyed_events(connects, ("address", "port")),
    }
    if include_events:
        result["events"] = events
    return result


def ensure_state_dir() -> None:
    STATE_DIR.mkdir(parents=True, exist_ok=True)


def pid_alive(pid: int) -> bool:
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    if sys.platform == "linux":
        try:
            # Container PID 1 may not reap exited children. kill(pid, 0)
            # succeeds for zombies, although they cannot serve PINE or stop.
            state = Path(f"/proc/{pid}/stat").read_text().rsplit(")", 1)[1].split()[0]
            return state not in {"Z", "X"}
        except FileNotFoundError:
            return False
        except (PermissionError, IndexError):
            pass
    return True


def read_pid() -> int | None:
    try:
        pid = int(PID_FILE.read_text(encoding="utf-8").strip())
    except (FileNotFoundError, ValueError):
        return None

    return pid if pid_alive(pid) else None


def write_pid(pid: int) -> None:
    ensure_state_dir()
    PID_FILE.write_text(f"{pid}\n", encoding="utf-8")


def is_rpcs3_process_command(command: str) -> bool:
    if not command:
        return False

    try:
        argv = shlex.split(command)
    except ValueError:
        argv = command.split()

    if not argv:
        return False

    exe = Path(argv[0]).name.lower()
    if exe in {"rpcs3", "rpcs3.exe"}:
        return True

    first = argv[0].lower()
    return "/rpcs3.app/contents/macos/rpcs3" in first


def find_rpcs3_pids() -> list[dict[str, Any]]:
    try:
        proc = subprocess.run(
            ["pgrep", "-fl", "rpcs3"],
            check=False,
            capture_output=True,
            text=True,
        )
    except FileNotFoundError:
        return []

    matches: list[dict[str, Any]] = []
    for line in proc.stdout.splitlines():
        parts = line.split(maxsplit=1)
        if not parts:
            continue
        try:
            pid = int(parts[0])
        except ValueError:
            continue
        command = parts[1] if len(parts) > 1 else ""
        command_lower = command.lower()
        if "rpcs3ctl.py" in command_lower:
            continue
        if is_rpcs3_process_command(command) and pid != os.getpid() and pid_alive(pid):
            matches.append({"pid": pid, "command": command})
    return matches


def installed_game_ids() -> list[dict[str, Any]]:
    game_root = rpcs3_config_dir() / "dev_hdd0/game"
    games: list[dict[str, Any]] = []
    if not game_root.is_dir():
        return games

    for game_dir in sorted(game_root.iterdir()):
        if not game_dir.is_dir():
            continue
        eboot = game_dir / "USRDIR/EBOOT.BIN"
        param = game_dir / "PARAM.SFO"
        if not eboot.is_file() and not param.is_file():
            continue
        games.append(
            {
                "game_id": game_dir.name,
                "has_eboot": eboot.is_file(),
                "eboot": str(eboot) if eboot.is_file() else None,
                "param_sfo": str(param) if param.is_file() else None,
            }
        )
    return games


def default_boot_game_id() -> str:
    game_ids = {game["game_id"] for game in installed_game_ids() if game["has_eboot"]}
    if DEFAULT_DESTINY_GAME_ID in game_ids:
        return DEFAULT_DESTINY_GAME_ID
    return sorted(game_ids)[0] if game_ids else DEFAULT_DESTINY_GAME_ID


def ipc_socket_path(port: int) -> Path:
    if os.name == "nt":
        raise RuntimeError("Windows PINE uses TCP; this helper currently implements Unix sockets.")

    if sys.platform == "darwin":
        runtime_dir = Path(os.environ.get("TMPDIR", "/tmp"))
    else:
        runtime_dir = Path(os.environ.get("XDG_RUNTIME_DIR", "/tmp"))

    path = runtime_dir / "rpcs3.sock"
    if port != DEFAULT_IPC_PORT:
        path = Path(f"{path}.{port}")
    return path


class PineClient:
    READ_OPS = {"read8": (0, "<B"), "read16": (1, "<H"), "read32": (2, "<I"), "read64": (3, "<Q")}
    WRITE_OPS = {"write8": (4, "<B"), "write16": (5, "<H"), "write32": (6, "<I"), "write64": (7, "<Q")}
    STRING_OPS = {"version": 8, "title": 0xB, "id": 0xC, "uuid": 0xD, "game-version": 0xE}
    STATUS = 0xF
    STATUS_NAMES = {0: "running", 1: "paused", 2: "shutdown"}

    def __init__(self, port: int = DEFAULT_IPC_PORT, timeout: float = 1.0):
        self.port = port
        self.timeout = timeout

    def _request(self, payload: bytes) -> bytes:
        if os.name == "nt":
            address: Any = ("127.0.0.1", self.port)
            sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        else:
            address = str(ipc_socket_path(self.port))
            sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)

        sock.settimeout(self.timeout)
        with sock:
            sock.connect(address)
            sock.sendall(struct.pack("<I", len(payload) + 4) + payload)
            header = self._read_exact(sock, 4)
            size = struct.unpack("<I", header)[0]
            if size < 5:
                raise RuntimeError(f"invalid PINE response size: {size}")
            body = self._read_exact(sock, size - 4)

        status = body[0]
        if status != 0:
            raise RuntimeError("PINE command failed")
        return body[1:]

    @staticmethod
    def _read_exact(sock: socket.socket, size: int) -> bytes:
        chunks = bytearray()
        while len(chunks) < size:
            chunk = sock.recv(size - len(chunks))
            if not chunk:
                raise RuntimeError("PINE socket closed before response completed")
            chunks.extend(chunk)
        return bytes(chunks)

    def query_string(self, name: str) -> str:
        payload = self._request(bytes([self.STRING_OPS[name]]))
        if len(payload) < 4:
            raise RuntimeError("invalid PINE string response")
        size = struct.unpack("<I", payload[:4])[0]
        raw = payload[4 : 4 + size]
        return raw.rstrip(b"\0").decode("utf-8", errors="replace")

    def status(self) -> dict[str, Any]:
        payload = self._request(bytes([self.STATUS]))
        if len(payload) < 4:
            raise RuntimeError("invalid PINE status response")
        code = struct.unpack("<I", payload[:4])[0]
        return {"code": code, "status": self.STATUS_NAMES.get(code, f"unknown:{code}")}

    def read(self, name: str, address: int) -> int:
        opcode, fmt = self.READ_OPS[name]
        payload = self._request(bytes([opcode]) + struct.pack("<I", address))
        return struct.unpack(fmt, payload[: struct.calcsize(fmt)])[0]

    def read_many(self, requests: list[tuple[str, int]]) -> list[int]:
        """Read several addresses through one PINE request/connection."""
        if not requests:
            return []

        payload = bytearray()
        formats: list[str] = []
        for name, address in requests:
            if name not in self.READ_OPS:
                raise ValueError(f"unsupported PINE read operation: {name}")
            if not 0 <= address <= 0xFFFFFFFF:
                raise ValueError(f"PINE read address outside uint32 range: {address}")
            opcode, fmt = self.READ_OPS[name]
            payload.extend(bytes([opcode]) + struct.pack("<I", address))
            formats.append(fmt)

        response = self._request(bytes(payload))
        expected_size = sum(struct.calcsize(fmt) for fmt in formats)
        if len(response) != expected_size:
            raise RuntimeError(
                f"invalid PINE batched-read response size: {len(response)} "
                f"(expected {expected_size})"
            )

        values: list[int] = []
        offset = 0
        for fmt in formats:
            values.append(struct.unpack_from(fmt, response, offset)[0])
            offset += struct.calcsize(fmt)
        return values

    def write(self, name: str, address: int, value: int) -> None:
        opcode, fmt = self.WRITE_OPS[name]
        self._request(bytes([opcode]) + struct.pack("<I", address) + struct.pack(fmt, value))

    def write_many(self, requests: list[tuple[str, int, int]]) -> None:
        """Submit related memory writes in one IPC batch (does not pause the CPU)."""
        payload = bytearray()
        for name, address, value in requests:
            opcode, fmt = self.WRITE_OPS[name]
            if not 0 <= address <= 0xFFFFFFFF - struct.calcsize(fmt) + 1:
                raise ValueError("PINE write address outside guest memory")
            payload.extend(bytes([opcode]) + struct.pack("<I", address) + struct.pack(fmt, value))
        if payload:
            self._request(bytes(payload))

    def d1_pad_caps(self) -> dict[str, int]:
        payload = self._request(bytes([D1_PAD_OP_CAPS]))
        if len(payload) < 12:
            raise RuntimeError("invalid D1 pad caps response")
        version, max_ports, all_ports = struct.unpack("<III", payload[:12])
        return {"version": version, "max_ports": max_ports, "all_ports": all_ports}

    def d1_screenshot(self) -> None:
        self._request(bytes([D1_SCREENSHOT_OP]))

    def d1_pad_set(
        self,
        *,
        port: int = 0,
        enabled: bool = True,
        connected: bool = True,
        buttons: int = 0,
        lx: int = 128,
        ly: int = 128,
        rx: int = 128,
        ry: int = 128,
        l2: int = 0,
        r2: int = 0,
        ttl_ms: int = 1000,
        sequence: int | None = None,
    ) -> None:
        if sequence is None:
            sequence = next_pad_sequence()
        values = (port, int(enabled), int(connected), buttons, lx, ly, rx, ry, l2, r2, ttl_ms, sequence)
        self._request(bytes([D1_PAD_OP_SET]) + struct.pack("<BBBIBBBBBBHI", *values))

    def d1_pad_clear(self, port: int = 0) -> None:
        self._request(bytes([D1_PAD_OP_CLEAR]) + struct.pack("<B", port))

    def d1_pad_get(self, port: int = 0) -> dict[str, Any]:
        payload = self._request(bytes([D1_PAD_OP_GET]) + struct.pack("<B", port))
        if len(payload) < 22:
            raise RuntimeError("invalid D1 pad get response")
        enabled, connected, buttons, lx, ly, rx, ry, l2, r2, ttl_ms, sequence, age_ms = struct.unpack(
            "<BBIBBBBBBHII", payload[:22]
        )
        names = [name for name, bit in sorted(D1_PAD_BUTTON_BITS.items(), key=lambda item: item[1]) if buttons & (1 << bit)]
        return {
            "port": port,
            "enabled": bool(enabled),
            "connected": bool(connected),
            "buttons": buttons,
            "button_names": sorted(set(names)),
            "lx": lx,
            "ly": ly,
            "rx": rx,
            "ry": ry,
            "l2": l2,
            "r2": r2,
            "ttl_ms": ttl_ms,
            "sequence": sequence,
            "age_ms": age_ms,
        }

    def snapshot(self) -> dict[str, Any]:
        data: dict[str, Any] = {}
        for name in ("version", "title", "id", "uuid", "game-version"):
            try:
                data[name] = self.query_string(name)
            except Exception as exc:  # noqa: BLE001 - diagnostic command
                data[name] = {"error": str(exc)}
        try:
            data["emulator"] = self.status()
        except Exception as exc:  # noqa: BLE001 - diagnostic command
            data["emulator"] = {"error": str(exc)}
        return data


def parse_int(text: str) -> int:
    return int(text, 0)


def clamp_int(value: int, minimum: int, maximum: int) -> int:
    return max(minimum, min(maximum, value))


def parse_u8(text: str) -> int:
    value = parse_int(text)
    if not 0 <= value <= 255:
        raise ValueError(f"expected 0..255, got {text!r}")
    return value


def parse_normalized_axis(value: str | float | int) -> float:
    raw = float(value)
    if raw < -1.0 or raw > 1.0:
        raise ValueError(f"expected normalized axis -1.0..1.0, got {value!r}")
    return raw


def normalized_axis_to_raw(value: str | float | int) -> int:
    raw = parse_normalized_axis(value)
    return clamp_int(round((raw + 1.0) * 127.5), 0, 255)


def parse_pad_buttons(value: str | None) -> int:
    if not value:
        return 0
    mask = 0
    for part in value.split(","):
        name = part.strip().lower().replace("-", "_")
        if not name:
            continue
        if name not in D1_PAD_BUTTON_BITS:
            known = ", ".join(sorted(set(D1_PAD_BUTTON_BITS)))
            raise ValueError(f"unknown pad button {part!r}. Known buttons: {known}")
        mask |= 1 << D1_PAD_BUTTON_BITS[name]
    return mask


def pad_button_mask(buttons: list[str]) -> int:
    return parse_pad_buttons(",".join(buttons))


def focus_rpcs3(pid: int | None = None) -> None:
    if sys.platform != "darwin":
        return

    if pid is None:
        pid = read_pid()
    script = (
        'tell application "System Events"\n'
        f"  set targetProc to first process whose unix id is {pid}\n"
        "  set frontmost of targetProc to true\n"
        "end tell\n"
        if pid
        else 'tell application "RPCS3" to activate\n'
    )
    subprocess.run(["osascript", "-e", script], check=True, capture_output=True, text=True)
    time.sleep(0.1)


class MacKeyboard:
    """Post keyboard events through Quartz.

    The calling terminal/app needs macOS Accessibility permission.
    """

    KEY_CODES = {
        "a": 0,
        "s": 1,
        "d": 2,
        "f": 3,
        "h": 4,
        "g": 5,
        "z": 6,
        "x": 7,
        "c": 8,
        "v": 9,
        "b": 11,
        "q": 12,
        "w": 13,
        "e": 14,
        "r": 15,
        "y": 16,
        "t": 17,
        "return": 36,
        "enter": 36,
        "space": 49,
        "backspace": 51,
        "delete": 117,
        "home": 115,
        "end": 119,
        "page_down": 121,
        "left_arrow": 123,
        "right_arrow": 124,
        "down_arrow": 125,
        "up_arrow": 126,
    }

    RPCS3_DEFAULT_KEYS = {
        "ls_left": "a",
        "ls_down": "s",
        "ls_right": "d",
        "ls_up": "w",
        "rs_left": "delete",
        "rs_down": "end",
        "rs_right": "page_down",
        "rs_up": "home",
        "start": "return",
        "select": "space",
        "ps": "backspace",
        "square": "z",
        "cross": "x",
        "circle": "c",
        "triangle": "v",
        "dpad_left": "left_arrow",
        "dpad_down": "down_arrow",
        "dpad_right": "right_arrow",
        "dpad_up": "up_arrow",
        "left": "left_arrow",
        "down": "down_arrow",
        "right": "right_arrow",
        "up": "up_arrow",
        "r1": "e",
        "r2": "t",
        "r3": "g",
        "l1": "q",
        "l2": "r",
        "l3": "f",
    }

    def __init__(self, target_pid: int | None = None) -> None:
        if sys.platform != "darwin":
            raise RuntimeError("input injection is currently implemented for macOS only")
        self.target_pid = target_pid
        self.app_services = ctypes.CDLL(
            "/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices"
        )
        self.core_foundation = ctypes.CDLL(
            "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"
        )
        self.app_services.CGEventCreateKeyboardEvent.argtypes = [
            ctypes.c_void_p,
            ctypes.c_uint16,
            ctypes.c_bool,
        ]
        self.app_services.CGEventCreateKeyboardEvent.restype = ctypes.c_void_p
        self.app_services.CGEventPost.argtypes = [ctypes.c_uint32, ctypes.c_void_p]
        self.post_to_pid = getattr(self.app_services, "CGEventPostToPid", None)
        if self.post_to_pid is not None:
            self.post_to_pid.argtypes = [ctypes.c_int, ctypes.c_void_p]
            self.post_to_pid.restype = None
        self.core_foundation.CFRelease.argtypes = [ctypes.c_void_p]

    def resolve(self, key: str) -> int:
        normalized = key.strip().lower().replace("-", "_")
        if normalized.isdigit():
            return int(normalized)
        normalized = self.RPCS3_DEFAULT_KEYS.get(normalized, normalized)
        if normalized not in self.KEY_CODES:
            known = ", ".join(sorted(self.RPCS3_DEFAULT_KEYS))
            raise KeyError(f"unknown key '{key}'. Known RPCS3 names: {known}")
        return self.KEY_CODES[normalized]

    def key_event(self, key_code: int, down: bool) -> None:
        event = self.app_services.CGEventCreateKeyboardEvent(None, key_code, down)
        if not event:
            raise RuntimeError("CGEventCreateKeyboardEvent failed")
        try:
            if self.target_pid and self.post_to_pid is not None:
                self.post_to_pid(ctypes.c_int(self.target_pid), event)
            else:
                self.app_services.CGEventPost(0, event)
        finally:
            self.core_foundation.CFRelease(event)

    def hold(self, keys: list[str], duration: float) -> None:
        codes = [self.resolve(key) for key in keys]
        for code in codes:
            self.key_event(code, True)
        time.sleep(duration)
        for code in reversed(codes):
            self.key_event(code, False)

    def tap(self, key: str, duration: float) -> None:
        self.hold([key], duration)


def capture_window_bounds(pid: int | None = None) -> tuple[int, int, int, int] | None:
    if sys.platform != "darwin":
        return None
    if pid is None:
        pid = read_pid()
    if not pid:
        return None

    script = (
        'tell application "System Events"\n'
        f"  set targetProc to first process whose unix id is {pid}\n"
        "  set frontmost of targetProc to true\n"
        "  set targetWindow to first window of targetProc\n"
        "  set windowPosition to position of targetWindow\n"
        "  set windowSize to size of targetWindow\n"
        '  return (item 1 of windowPosition as text) & "," & '
        '(item 2 of windowPosition as text) & "," & '
        '(item 1 of windowSize as text) & "," & '
        "(item 2 of windowSize as text)\n"
        "end tell\n"
    )
    proc = subprocess.run(["osascript", "-e", script], check=False, capture_output=True, text=True)
    if proc.returncode != 0:
        return None
    try:
        x, y, width, height = [int(part.strip()) for part in proc.stdout.strip().split(",")]
    except ValueError:
        return None
    return x, y, width, height


def screenshot(
    path: Path | None = None,
    full_screen: bool = False,
    pid: int | None = None,
    require_window: bool = False,
) -> Path:
    if sys.platform == "linux":
        if not os.environ.get("DISPLAY"):
            raise RuntimeError("Linux screenshots require DISPLAY (use the RPCS3 Xvfb display)")
        if path is None:
            path = SCREENSHOT_DIR / f"rpcs3-{dt.datetime.now():%Y%m%d-%H%M%S}.png"
        path = path.expanduser().resolve()
        path.parent.mkdir(parents=True, exist_ok=True)
        # A dedicated Xvfb display contains only this emulator. Explicitly use
        # --full-screen there; never silently capture an unrelated desktop.
        if not full_screen:
            raise RuntimeError("Linux capture requires --full-screen on a dedicated emulator display")
        subprocess.run(["import", "-display", os.environ["DISPLAY"], "-window", "root", str(path)], check=True)
        return path
    if sys.platform != "darwin":
        raise RuntimeError("screenshot capture is currently implemented with macOS screencapture")

    if path is None:
        SCREENSHOT_DIR.mkdir(parents=True, exist_ok=True)
        stamp = dt.datetime.now().strftime("%Y%m%d-%H%M%S")
        path = SCREENSHOT_DIR / f"rpcs3-{stamp}.png"
    path = path.expanduser().resolve()
    path.parent.mkdir(parents=True, exist_ok=True)

    cmd = ["screencapture", "-x"]
    if not full_screen:
        bounds = None
        for attempt in range(4 if require_window else 1):
            bounds = capture_window_bounds(pid)
            if bounds:
                break
            if require_window and attempt < 3:
                time.sleep(0.2)
        if require_window and not bounds:
            raise RuntimeError("RPCS3 window bounds unavailable; refusing full-screen cursor capture")
        if bounds:
            cmd.extend(["-R", ",".join(str(value) for value in bounds)])
    cmd.append(str(path))
    subprocess.run(cmd, check=True)
    return path


def load_png_rgb(path: Path) -> tuple[int, int, bytes]:
    data = path.read_bytes()
    if not data.startswith(b"\x89PNG\r\n\x1a\n"):
        raise ValueError(f"not a PNG file: {path}")

    offset = 8
    width = height = color_type = bit_depth = None
    idat = bytearray()
    while offset + 8 <= len(data):
        length = struct.unpack(">I", data[offset : offset + 4])[0]
        chunk_type = data[offset + 4 : offset + 8]
        chunk_data = data[offset + 8 : offset + 8 + length]
        offset += 12 + length
        if chunk_type == b"IHDR":
            width, height, bit_depth, color_type, _compression, _filter, interlace = struct.unpack(">IIBBBBB", chunk_data)
            if bit_depth != 8 or interlace != 0 or color_type not in {0, 2, 6}:
                raise ValueError(f"unsupported PNG format: bit_depth={bit_depth} color_type={color_type} interlace={interlace}")
        elif chunk_type == b"IDAT":
            idat.extend(chunk_data)
        elif chunk_type == b"IEND":
            break

    if width is None or height is None or color_type is None:
        raise ValueError(f"missing PNG header: {path}")

    channels = {0: 1, 2: 3, 6: 4}[color_type]
    stride = width * channels
    raw = zlib.decompress(bytes(idat))
    rows: list[bytes] = []
    pos = 0
    previous = bytearray(stride)

    def paeth(a: int, b: int, c: int) -> int:
        p = a + b - c
        pa = abs(p - a)
        pb = abs(p - b)
        pc = abs(p - c)
        if pa <= pb and pa <= pc:
            return a
        if pb <= pc:
            return b
        return c

    for _y in range(height):
        filter_type = raw[pos]
        pos += 1
        scanline = bytearray(raw[pos : pos + stride])
        pos += stride
        for i in range(stride):
            left = scanline[i - channels] if i >= channels else 0
            up = previous[i]
            up_left = previous[i - channels] if i >= channels else 0
            if filter_type == 1:
                scanline[i] = (scanline[i] + left) & 0xFF
            elif filter_type == 2:
                scanline[i] = (scanline[i] + up) & 0xFF
            elif filter_type == 3:
                scanline[i] = (scanline[i] + ((left + up) >> 1)) & 0xFF
            elif filter_type == 4:
                scanline[i] = (scanline[i] + paeth(left, up, up_left)) & 0xFF
            elif filter_type != 0:
                raise ValueError(f"unsupported PNG filter type: {filter_type}")
        rows.append(bytes(scanline))
        previous = scanline

    if color_type == 2:
        return width, height, b"".join(rows)
    rgb = bytearray(width * height * 3)
    out = 0
    for row in rows:
        for x in range(width):
            src = x * channels
            if color_type == 0:
                value = row[src]
                rgb[out : out + 3] = bytes((value, value, value))
            else:
                rgb[out : out + 3] = row[src : src + 3]
            out += 3
    return width, height, bytes(rgb)


def locate_cursor_in_png(path: Path, roi: tuple[int, int, int, int] | None = None) -> dict[str, Any]:
    width, height, rgb = load_png_rgb(path)
    x0, y0, rw, rh = roi or (0, 28, width, max(0, height - 28))
    x1 = clamp_int(x0 + rw, 0, width)
    y1 = clamp_int(y0 + rh, 0, height)
    x0 = clamp_int(x0, 0, width)
    y0 = clamp_int(y0, 0, height)

    components: list[dict[str, Any]] = []

    def is_candidate(x: int, y: int, threshold: int) -> bool:
        idx = (y * width + x) * 3
        r, g, b = rgb[idx], rgb[idx + 1], rgb[idx + 2]
        bright = max(r, g, b)
        dark = min(r, g, b)
        return bright >= threshold and bright - dark <= 125

    def ignored_chrome(center_x: float, center_y: float) -> bool:
        return center_x < 180 and center_y > height - 150

    fragments: list[dict[str, Any]] = []
    for threshold in (185, 170, 150, 130, 110, 90):
        visited: set[int] = set()
        threshold_components: list[dict[str, Any]] = []
        for y in range(y0, y1):
            for x in range(x0, x1):
                key = y * width + x
                if key in visited or not is_candidate(x, y, threshold):
                    continue
                stack = [(x, y)]
                visited.add(key)
                count = 0
                sx = sy = 0
                sr = sg = sb = 0
                min_x = max_x = x
                min_y = max_y = y
                while stack:
                    px, py = stack.pop()
                    count += 1
                    sx += px
                    sy += py
                    pixel = (py * width + px) * 3
                    sr += rgb[pixel]
                    sg += rgb[pixel + 1]
                    sb += rgb[pixel + 2]
                    min_x = min(min_x, px)
                    max_x = max(max_x, px)
                    min_y = min(min_y, py)
                    max_y = max(max_y, py)
                    for ny in range(py - 1, py + 2):
                        if ny < y0 or ny >= y1:
                            continue
                        for nx in range(px - 1, px + 2):
                            if nx < x0 or nx >= x1 or (nx == px and ny == py):
                                continue
                            nkey = ny * width + nx
                            if nkey not in visited and is_candidate(nx, ny, threshold):
                                visited.add(nkey)
                                stack.append((nx, ny))
                box_w = max_x - min_x + 1
                box_h = max_y - min_y + 1
                if not (8 <= count <= 3500 and 4 <= box_w <= 100 and 4 <= box_h <= 100):
                    continue
                aspect = box_w / max(1, box_h)
                if not 0.2 <= aspect <= 5.0:
                    continue
                fill = count / max(1, box_w * box_h)
                avg_r = sr / count
                avg_g = sg / count
                avg_b = sb / count
                avg_chroma = max(avg_r, avg_g, avg_b) - min(avg_r, avg_g, avg_b)
                if avg_chroma > 70:
                    continue
                cursor_ring_shape = 22 <= box_w <= 95 and 18 <= box_h <= 95 and 0.025 <= fill <= 0.38
                edge_fragment_shape = (
                    (min_x <= x0 + 2 or max_x >= x1 - 3 or min_y <= y0 + 2 or max_y >= y1 - 3)
                    and 8 <= max(box_w, box_h) <= 80
                    and fill <= 0.35
                )
                center_x = sx / count
                center_y = sy / count
                if ignored_chrome(center_x, center_y):
                    continue
                if count <= 500 and 4 <= box_w <= 80 and 4 <= box_h <= 80 and fill <= 0.35:
                    fragments.append(
                        {
                            "x": center_x,
                            "y": center_y,
                            "count": count,
                            "bbox": [min_x, min_y, max_x, max_y],
                            "fill": fill,
                            "chroma": avg_chroma,
                            "threshold": threshold,
                        }
                    )
                if not (cursor_ring_shape or edge_fragment_shape):
                    continue
                dist_center = ((center_x - width / 2) ** 2 + (center_y - height / 2) ** 2) ** 0.5
                fill_target = 0.15 if cursor_ring_shape else 0.1
                score = (
                    min(box_w, box_h) * 5.0
                    + max(box_w, box_h) * 1.8
                    + min(count, 900) * 0.08
                    - abs(fill - fill_target) * 120.0
                    - dist_center * 0.01
                )
                if edge_fragment_shape:
                    score += 12.0
                threshold_components.append(
                    {
                        "x": center_x,
                        "y": center_y,
                        "count": count,
                        "bbox": [min_x, min_y, max_x, max_y],
                        "fill": fill,
                        "chroma": avg_chroma,
                        "score": score,
                        "threshold": threshold,
                    }
                )
        components.extend(threshold_components)

    seen_clusters: set[tuple[int, int, int, int, int]] = set()
    for threshold in sorted({int(fragment["threshold"]) for fragment in fragments}):
        threshold_fragments = [fragment for fragment in fragments if int(fragment["threshold"]) == threshold]
        for seed in threshold_fragments:
            cluster = [seed]
            min_x, min_y, max_x, max_y = [int(value) for value in seed["bbox"]]
            sx = float(seed["x"]) * int(seed["count"])
            sy = float(seed["y"]) * int(seed["count"])
            count = int(seed["count"])
            for fragment in threshold_fragments:
                if fragment is seed:
                    continue
                fx = float(fragment["x"])
                fy = float(fragment["y"])
                if ((fx - float(seed["x"])) ** 2 + (fy - float(seed["y"])) ** 2) ** 0.5 > 45:
                    continue
                fmin_x, fmin_y, fmax_x, fmax_y = [int(value) for value in fragment["bbox"]]
                union_min_x = min(min_x, fmin_x)
                union_min_y = min(min_y, fmin_y)
                union_max_x = max(max_x, fmax_x)
                union_max_y = max(max_y, fmax_y)
                if union_max_x - union_min_x + 1 > 95 or union_max_y - union_min_y + 1 > 95:
                    continue
                cluster.append(fragment)
                min_x, min_y, max_x, max_y = union_min_x, union_min_y, union_max_x, union_max_y
                fragment_count = int(fragment["count"])
                sx += fx * fragment_count
                sy += fy * fragment_count
                count += fragment_count
            if len(cluster) < 2:
                continue
            box_w = max_x - min_x + 1
            box_h = max_y - min_y + 1
            fill = count / max(1, box_w * box_h)
            if not (22 <= box_w <= 95 and 18 <= box_h <= 95 and 0.02 <= fill <= 0.38):
                continue
            cluster_key = (threshold, min_x, min_y, max_x, max_y)
            if cluster_key in seen_clusters:
                continue
            seen_clusters.add(cluster_key)
            center_x = sx / count
            center_y = sy / count
            if ignored_chrome(center_x, center_y):
                continue
            dist_center = ((center_x - width / 2) ** 2 + (center_y - height / 2) ** 2) ** 0.5
            score = (
                min(box_w, box_h) * 5.0
                + max(box_w, box_h) * 1.8
                + min(count, 900) * 0.08
                - abs(fill - 0.13) * 120.0
                - dist_center * 0.01
                + min(30.0, len(cluster) * 8.0)
            )
            components.append(
                {
                    "x": center_x,
                    "y": center_y,
                    "count": count,
                    "bbox": [min_x, min_y, max_x, max_y],
                    "fill": fill,
                    "score": score,
                    "threshold": threshold,
                    "cluster": True,
                    "parts": len(cluster),
                }
            )

    components.sort(key=lambda item: item["score"], reverse=True)
    if not components:
        raise RuntimeError("cursor candidate not found")
    best = components[0]
    return {
        "image": str(path),
        "width": width,
        "height": height,
        "x": round(best["x"], 2),
        "y": round(best["y"], 2),
        "confidence": round(min(1.0, max(0.0, best["score"] / 250.0)), 3),
        "bbox": best["bbox"],
        "candidates": components[:10],
    }


def cmd_discover(args: argparse.Namespace) -> int:
    rpcs3_bin = resolve_rpcs3_bin(args.rpcs3)
    data = {
        "rpcs3_bin": str(rpcs3_bin),
        "rpcs3_bin_exists": rpcs3_bin.is_file(),
        "config_dir": str(rpcs3_config_dir()),
        "ipc_config": str(rpcs3_config_dir() / "ipc.yml"),
        "default_game_id": default_boot_game_id(),
        "games": installed_game_ids(),
        "state_dir": str(STATE_DIR),
    }
    print_json(data)
    return 0


def cmd_enable_ipc(args: argparse.Namespace) -> int:
    config_path = rpcs3_config_dir() / "ipc.yml"
    content = f"IPC Server enabled: true\nIPC Port: {args.port}\n"
    if args.print_only:
        print(content, end="")
        return 0
    config_path.parent.mkdir(parents=True, exist_ok=True)
    config_path.write_text(content, encoding="utf-8")
    print(f"enabled RPCS3 IPC in {config_path}")
    print("restart RPCS3 if it is already running")
    return 0



def d1_network_swaps(server_ip: str, stun_ip: str) -> list[dict[str, str]]:
    """Specific NAT routes precede game-domain catchalls; no upstream fallback."""
    server_ip, stun_ip = validate_ipv4(server_ip), validate_ipv4(stun_ip)
    nat = ["dev-stun.demonware.net", "destiny-stun.*.demonware.net",
           "stun*.signon.deadorbit.net", "stun*.signon.gravityshavings.net",
           "ps3stun.signon.deadorbit.net", "ps3stun.signon.gravityshavings.net"]
    game = ["*.deadorbit.net", "*.gravityshavings.net", "*.demonware.net",
            "*.bungie.net", "*.d.net"]
    return [normalize_swap_entry(f"{pattern}={ip}")
            for patterns, ip in ((nat, stun_ip), (game, server_ip)) for pattern in patterns]

def cmd_network(args: argparse.Namespace) -> int:
    current = read_net_config()
    updates: dict[str, str] = {}

    if args.dns is not None:
        updates["DNS address"] = validate_ipv4(args.dns)
    if args.bind_address is not None:
        updates["Bind address"] = validate_ipv4(args.bind_address)
    if args.ip_address is not None:
        updates["IP address"] = validate_ipv4(args.ip_address)
    if args.internet is not None:
        updates["Internet enabled"] = args.internet
    if args.psn is not None:
        updates["PSN status"] = args.psn
    if args.derive_mac_from_psid is not None:
        updates["Derive MAC from PSID"] = args.derive_mac_from_psid
    if args.swap_list is not None:
        swaps = [normalize_swap_entry(item) for item in args.swap_list.split("&&") if item.strip()]
        updates["IP swap list"] = format_swap_list(swaps)

    if args.clear_swaps:
        updates["IP swap list"] = ""

    if args.add_swap:
        swaps = [] if args.clear_swaps else parse_swap_list(current.get("IP swap list", ""))
        by_pattern = {swap["pattern"].lower(): swap for swap in swaps if "error" not in swap}
        for raw_entry in args.add_swap:
            entry = normalize_swap_entry(raw_entry)
            by_pattern[entry["pattern"].lower()] = entry
        updates["IP swap list"] = format_swap_list(list(by_pattern.values()))

    if args.d1_server_ip is not None or args.d1_stun_ip is not None:
        if args.swap_list is not None or args.add_swap or args.clear_swaps:
            raise ValueError("D1 network preset cannot be combined with manual swap changes")
        swaps = d1_network_swaps(args.d1_server_ip or "127.0.0.1",
                                 args.d1_stun_ip or "127.0.0.2")
        updates["IP swap list"] = format_swap_list(swaps)

    if updates:
        if find_rpcs3_pids():
            print("warning: RPCS3 is running; restart it for network config changes to take effect.", file=sys.stderr)
        write_net_config(updates)
        current = read_net_config()

    print_json(
        {
            "config": str(rpcs3_config_path()),
            "net": current,
            "ip_swaps": parse_swap_list(current.get("IP swap list", "")),
        }
    )
    return 0


def cmd_dns_log(args: argparse.Namespace) -> int:
    log_path = Path(args.log) if args.log else rpcs3_runtime_log_path()
    if not log_path.exists():
        raise FileNotFoundError(f"RPCS3 log not found: {log_path}")
    print_json(parse_rpcs3_network_log(log_path, tail_lines=args.tail_lines, include_events=args.events))
    return 0


def check_launch_output_directory(directory: Path) -> None:
    """Probe writes as the actual launching user without changing permissions."""
    directory.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(prefix=".rpcs3-launch-", dir=directory) as probe:
        probe.write(b"create")
        probe.flush()
        probe.seek(0, os.SEEK_END)
        probe.write(b"append")
        probe.flush()
        os.fsync(probe.fileno())


def cmd_start(args: argparse.Namespace) -> int:
    ensure_state_dir()
    rpcs3_bin = resolve_rpcs3_bin(args.rpcs3)
    if not rpcs3_bin.is_file():
        raise FileNotFoundError(f"RPCS3 binary not found: {rpcs3_bin}")
    if not os.access(rpcs3_bin, os.X_OK):
        raise PermissionError(f"RPCS3 binary is not executable: {rpcs3_bin}")

    if args.boot_path:
        boot_path = Path(args.boot_path).expanduser().absolute()
        if not boot_path.is_file() and not boot_path.is_dir():
            raise FileNotFoundError(f"RPCS3 boot target not found: {boot_path}")
        access = os.R_OK | (os.X_OK if boot_path.is_dir() else 0)
        if not os.access(boot_path, access):
            raise PermissionError(f"RPCS3 boot target is not readable: {boot_path}")
        boot_target = str(boot_path)
    else:
        boot_target = f"%RPCS3_GAMEID%:{args.game_id or default_boot_game_id()}"

    cmd = [str(rpcs3_bin)]
    if args.headless:
        cmd.append("--headless")
    elif not args.gui:
        cmd.append("--no-gui")
    if args.fullscreen:
        cmd.append("--fullscreen")
    input_config = args.input_config
    if input_config is None and not args.gui and not args.headless:
        input_config = "Default"
    if input_config:
        cmd.extend(["--input-config", input_config])
    if args.user_id:
        cmd.extend(["--user-id", args.user_id])
    for extra in args.extra_arg or []:
        cmd.append(extra)
    cmd.append(boot_target)

    log_path = Path(args.log or LOG_FILE).expanduser().resolve()
    for directory in dict.fromkeys((STATE_DIR, log_path.parent)):
        check_launch_output_directory(directory)
    if PID_FILE.exists() or PID_FILE.is_symlink():
        if not PID_FILE.is_file():
            raise ValueError(f"RPCS3 PID target is not a regular file: {PID_FILE}")
        # Check the existing target as this user without truncating stale data.
        descriptor = os.open(PID_FILE, os.O_WRONLY)
        os.close(descriptor)
    env, applied_env = launch_env_for_rpcs3(rpcs3_bin)
    with log_path.open("ab") as log_file:
        proc = subprocess.Popen(
            cmd,
            stdout=log_file,
            stderr=subprocess.STDOUT,
            cwd=str(REPO_ROOT),
            env=env,
            start_new_session=True,
        )
    write_pid(proc.pid)
    print(f"started RPCS3 pid={proc.pid}")
    print(f"log: {log_path}")
    if applied_env:
        print("qt env: " + " ".join(f"{key}={value}" for key, value in sorted(applied_env.items())))

    if args.wait_pine > 0:
        deadline = time.time() + args.wait_pine
        client = PineClient(args.port, timeout=0.5)
        data = None
        while time.time() < deadline:
            if proc.poll() is not None:
                break
            try:
                data = {
                    "emulator": client.status(),
                    "title": client.query_string("title"),
                    "id": client.query_string("id"),
                    "version": client.query_string("version"),
                    "game-version": client.query_string("game-version"),
                }
                break
            except Exception:
                time.sleep(0.25)
        exit_code = proc.poll()
        if exit_code is not None:
            print_json({"launch_error": "RPCS3 exited during startup", "pid": proc.pid,
                        "exit_code": exit_code, "log": str(log_path)})
            return 1
        if data is None:
            print_json({"launch_error": "PINE startup timed out", "pid": proc.pid,
                        "log": str(log_path), "pine": client.snapshot()})
            return 1
        print_json(data)
    return 0


def cmd_stop(args: argparse.Namespace) -> int:
    pids: list[int] = []
    pid = read_pid()
    if pid:
        pids.append(pid)
    if args.all:
        for match in find_rpcs3_pids():
            if match["pid"] not in pids:
                pids.append(match["pid"])
    if not pids:
        print("no tracked RPCS3 process found")
        return 0

    for target_pid in pids:
        os.kill(target_pid, signal.SIGTERM)

    deadline = time.time() + args.timeout
    while time.time() < deadline:
        if all(not pid_alive(target_pid) for target_pid in pids):
            break
        time.sleep(0.1)

    still_alive = [target_pid for target_pid in pids if pid_alive(target_pid)]
    if still_alive and args.kill:
        for target_pid in still_alive:
            os.kill(target_pid, signal.SIGKILL)
        still_alive = []

    if still_alive:
        print(f"RPCS3 still running: {still_alive}")
        return 1

    try:
        PID_FILE.unlink()
    except FileNotFoundError:
        pass
    print(f"stopped RPCS3 pids={pids}")
    return 0


def cmd_status(args: argparse.Namespace) -> int:
    processes = find_rpcs3_pids()
    data: dict[str, Any] = {
        "tracked_pid": read_pid(),
        "processes": processes,
        "ipc_socket": str(ipc_socket_path(args.port)) if os.name != "nt" else f"127.0.0.1:{args.port}",
    }
    if not processes:
        data["pine_error"] = "RPCS3 is not running."
    elif os.name != "nt" and not ipc_socket_path(args.port).exists():
        data["pine_error"] = "IPC socket not found. Enable RPCS3 IPC and start a game."
    else:
        try:
            client = PineClient(args.port)
            data["pine"] = {
                "emulator": client.status(),
                "title": client.query_string("title"),
                "id": client.query_string("id"),
                "version": client.query_string("version"),
                "game-version": client.query_string("game-version"),
                "uuid": client.query_string("uuid"),
            }
        except Exception as exc:  # noqa: BLE001 - diagnostic command
            data["pine_error"] = str(exc)
    print_json(data)
    return 0


def cmd_pine(args: argparse.Namespace) -> int:
    client = PineClient(args.port)
    if args.command in PineClient.STRING_OPS:
        print(client.query_string(args.command))
    elif args.command == "status":
        print_json(client.status())
    elif args.command in PineClient.READ_OPS:
        print(client.read(args.command, parse_int(args.address)))
    elif args.command in PineClient.WRITE_OPS:
        client.write(args.command, parse_int(args.address), parse_int(args.value))
        print("ok")
    else:
        raise ValueError(f"unknown PINE command: {args.command}")
    return 0


def cmd_pad(args: argparse.Namespace) -> int:
    client = PineClient(args.ipc_port)
    command = args.pad_command

    if command == "caps":
        print_json(client.d1_pad_caps())
        return 0

    if command == "get":
        print_json(client.d1_pad_get(args.port))
        return 0

    if command == "clear":
        client.d1_pad_clear(D1_PAD_ALL_PORTS if args.all else args.port)
        print("ok")
        return 0

    if command == "set":
        buttons = parse_pad_buttons(args.buttons)
        client.d1_pad_set(
            port=args.port,
            buttons=buttons,
            lx=args.lx,
            ly=args.ly,
            rx=args.rx,
            ry=args.ry,
            l2=args.l2,
            r2=args.r2,
            ttl_ms=args.ttl_ms,
        )
        print("ok")
        return 0

    if command in {"press", "hold"}:
        buttons = pad_button_mask(args.buttons)
        ttl_ms = max(int(args.duration * 1000) + 500, 500)
        try:
            client.d1_pad_set(
                port=args.port,
                buttons=buttons,
                l2=255 if buttons & (1 << D1_PAD_BUTTON_BITS["l2"]) else 0,
                r2=255 if buttons & (1 << D1_PAD_BUTTON_BITS["r2"]) else 0,
                ttl_ms=ttl_ms,
            )
            time.sleep(args.duration)
        finally:
            client.d1_pad_clear(args.port)
        print("ok")
        return 0

    if command == "stick":
        x = normalized_axis_to_raw(args.x)
        y = normalized_axis_to_raw(args.y)
        kwargs = {"lx": 128, "ly": 128, "rx": 128, "ry": 128}
        if args.stick == "left":
            kwargs["lx"] = x
            kwargs["ly"] = y
        else:
            kwargs["rx"] = x
            kwargs["ry"] = y
        ttl_ms = max(int(args.duration * 1000) + 500, 500)
        try:
            client.d1_pad_set(port=args.port, ttl_ms=ttl_ms, **kwargs)
            time.sleep(args.duration)
        finally:
            client.d1_pad_clear(args.port)
        print("ok")
        return 0

    raise ValueError(f"unknown pad command: {command}")


def parse_roi(value: str | None) -> tuple[int, int, int, int] | None:
    if not value:
        return None
    parts = [int(part.strip(), 0) for part in value.split(",")]
    if len(parts) != 4:
        raise ValueError("ROI must be x,y,width,height")
    return parts[0], parts[1], parts[2], parts[3]


def cursor_screenshot_or_image(args: argparse.Namespace) -> Path:
    if getattr(args, "image", None):
        return Path(args.image).expanduser().resolve()
    full_screen = getattr(args, "full_screen", False)
    return screenshot(None, full_screen, getattr(args, "pid", None), require_window=not full_screen)


def run_cursor_command(args: argparse.Namespace) -> dict[str, Any]:
    command = args.cursor_command
    roi = parse_roi(getattr(args, "roi", None))

    if command == "locate":
        image_path = cursor_screenshot_or_image(args)
        result = locate_cursor_in_png(image_path, roi)
        return result

    client = PineClient(args.ipc_port)
    trace_file = None
    if getattr(args, "trace", None):
        trace_path = Path(args.trace).expanduser().resolve()
        trace_path.parent.mkdir(parents=True, exist_ok=True)
        trace_file = trace_path.open("a", encoding="utf-8")

    stable = 0
    last_result: dict[str, Any] | None = None
    last_distance: float | None = None
    stale_steps = 0
    try:
        for step in range(args.max_steps):
            image_path = cursor_screenshot_or_image(args)
            search_roi = roi
            if search_roi is None and last_result:
                radius = int(args.track_radius)
                px = int(round(float(last_result["x"])))
                py = int(round(float(last_result["y"])))
                search_roi = (px - radius, py - radius, radius * 2, radius * 2)
            result = locate_cursor_in_png(image_path, search_roi)
            if roi is None:
                last_result = result
            dx = args.x - float(result["x"])
            dy = args.y - float(result["y"])
            distance = (dx * dx + dy * dy) ** 0.5
            if last_distance is not None and distance >= last_distance - 2.0:
                stale_steps += 1
            else:
                stale_steps = 0
            last_distance = distance
            trace_entry = {
                "step": step,
                "cursor": result,
                "target": [args.x, args.y],
                "dx": dx,
                "dy": dy,
                "distance": distance,
                "stale_steps": stale_steps,
            }
            if distance <= args.tolerance:
                stable += 1
                if stable >= args.samples:
                    client.d1_pad_clear(args.port)
                    if command == "click":
                        client.d1_pad_set(port=args.port, buttons=1 << D1_PAD_BUTTON_BITS["cross"], ttl_ms=600)
                        time.sleep(args.click_duration)
                        client.d1_pad_clear(args.port)
                    if trace_file:
                        trace_entry["status"] = "ok"
                        trace_file.write(json.dumps(trace_entry) + "\n")
                        trace_file.flush()
                    return {"status": "ok", "steps": step + 1, "cursor": result, "distance": distance}
            else:
                stable = 0

            scale = min(1.0, distance / max(1.0, args.slow_radius)) * args.gain
            if distance > 0:
                axis_x = (dx / distance) * scale
                axis_y = (dy / distance) * scale
                axis_x = max(-args.max_axis, min(args.max_axis, axis_x))
                axis_y = max(-args.max_axis, min(args.max_axis, axis_y))
                if distance > args.tolerance and stale_steps >= 2:
                    if 0 < abs(axis_x) < args.min_axis:
                        axis_x = args.min_axis if axis_x > 0 else -args.min_axis
                    if 0 < abs(axis_y) < args.min_axis:
                        axis_y = args.min_axis if axis_y > 0 else -args.min_axis
                nx = clamp_int(round(128 + axis_x * 127), 0, 255)
                ny = clamp_int(round(128 + axis_y * 127), 0, 255)
            else:
                nx = ny = 128
            state = {"lx": 128, "ly": 128, "rx": 128, "ry": 128}
            if args.stick == "left":
                state["lx"] = nx
                state["ly"] = ny
            else:
                state["rx"] = nx
                state["ry"] = ny
            hold_duration = args.nudge_duration if stale_steps >= 2 else args.step_duration
            trace_entry["pad"] = {"stick": args.stick, "axis_x": axis_x if distance > 0 else 0.0, "axis_y": axis_y if distance > 0 else 0.0, **state, "duration": hold_duration}
            if trace_file:
                trace_file.write(json.dumps(trace_entry) + "\n")
                trace_file.flush()
            client.d1_pad_set(port=args.port, ttl_ms=max(int(hold_duration * 1000) + 500, 500), **state)
            time.sleep(hold_duration)
            client.d1_pad_clear(args.port)

        raise RuntimeError(f"cursor did not reach target within {args.max_steps} steps")
    finally:
        client.d1_pad_clear(args.port)
        if trace_file:
            trace_file.close()


def cmd_cursor(args: argparse.Namespace) -> int:
    print_json(run_cursor_command(args))
    return 0


def cmd_rsx_capture(args: argparse.Namespace) -> int:
    PineClient(args.ipc_port)._request(bytes([D1_RSX_CAPTURE_OP]))
    print("RSX capture requested; check the RPCS3 config captures directory for the completed .rrc.gz file.")
    return 0


def cmd_screenshot(args: argparse.Namespace) -> int:
    if args.native:
        PineClient(args.ipc_port).d1_screenshot()
        print("native screenshot requested")
        return 0
    out = screenshot(Path(args.path) if args.path else None, args.full_screen, args.pid)
    print(out)
    return 0


def cmd_emulation_state(args: argparse.Namespace) -> int:
    """Use the custom build's ordinary game-window Pause/Play shortcut."""
    if sys.platform != "linux" or not os.environ.get("DISPLAY"):
        raise RuntimeError("pause/resume currently requires the dedicated Linux X11 emulator display")
    pid = read_pid()
    if pid is None:
        raise RuntimeError("no tracked RPCS3 process")
    client = PineClient(args.port)
    desired = args.emulation_state
    before = client.status()["status"]
    if before == desired:
        print_json(dict(status=desired, changed=False, pid=pid))
        return 0
    if before not in ("running", "paused"):
        raise RuntimeError("game is not running or paused")
    game_id = client.query_string("id")
    candidates = subprocess.check_output(
        ["xdotool", "search", "--onlyvisible", "--pid", str(pid)], text=True
    ).split()
    windows = []
    for window in candidates:
        title = subprocess.check_output(["xdotool", "getwindowname", window], text=True)
        if game_id and f"[{game_id}]" in title:
            windows.append(window)
    if len(windows) != 1:
        raise RuntimeError(f"expected one tracked game window, found {len(windows)}")
    # Toggle exactly once, then verify through PINE; never retry an ambiguous
    # shortcut, which could undo a delayed transition.
    subprocess.run(["xdotool", "windowfocus", "--sync", windows[0],
                    "key", "--clearmodifiers", "ctrl+p"], check=True, timeout=5)
    deadline = time.monotonic() + 5
    while time.monotonic() < deadline:
        if client.status()["status"] == desired:
            print_json(dict(status=desired, changed=True, pid=pid, window=windows[0]))
            return 0
        time.sleep(0.1)
    raise RuntimeError(f"shortcut did not reach {desired}; inspect PINE before another action")


def cmd_tap(args: argparse.Namespace) -> int:
    focus_rpcs3(args.pid)
    MacKeyboard(args.pid).tap(args.key, args.duration)
    return 0


def cmd_hold(args: argparse.Namespace) -> int:
    focus_rpcs3(args.pid)
    MacKeyboard(args.pid).hold([args.key], args.duration)
    return 0


def cmd_combo(args: argparse.Namespace) -> int:
    focus_rpcs3(args.pid)
    MacKeyboard(args.pid).hold(args.keys, args.duration)
    return 0


def parse_script_kv(parts: list[str]) -> dict[str, str]:
    values: dict[str, str] = {}
    for part in parts:
        if "=" not in part:
            raise ValueError(f"expected key=value, got {part!r}")
        key, value = part.split("=", 1)
        values[key.strip().lower().replace("-", "_")] = value.strip()
    return values


def run_pad_script_command(client: PineClient | None, rest: list[str], dry_run: bool, fail: Any) -> bool:
    if not rest:
        fail("pad expects a subcommand")
    subcommand = rest[0].lower()
    args = rest[1:]

    if subcommand == "clear":
        port = D1_PAD_ALL_PORTS
        if args:
            kv = parse_script_kv(args)
            port = parse_int(kv.get("port", str(D1_PAD_ALL_PORTS)))
        print(f"pad clear port={port}")
        if client:
            client.d1_pad_clear(port)
        return True

    if subcommand in {"press", "hold"}:
        if len(args) < 2:
            fail(f"pad {subcommand} expects: pad {subcommand} <button> [button...] <seconds>")
        duration = float(args[-1])
        buttons = pad_button_mask(args[:-1])
        ttl_ms = max(int(duration * 1000) + 500, 500)
        print(f"pad {subcommand} {' '.join(args[:-1])} {duration}")
        if client:
            client.d1_pad_set(
                buttons=buttons,
                l2=255 if buttons & (1 << D1_PAD_BUTTON_BITS["l2"]) else 0,
                r2=255 if buttons & (1 << D1_PAD_BUTTON_BITS["r2"]) else 0,
                ttl_ms=ttl_ms,
            )
            time.sleep(duration)
            client.d1_pad_clear(0)
        return True

    if subcommand == "stick":
        if not args:
            fail("pad stick expects: pad stick <left|right> x=<n> y=<n> duration=<seconds>")
        stick = args[0].lower()
        if stick not in {"left", "right"}:
            fail("pad stick first argument must be left or right")
        kv = parse_script_kv(args[1:])
        duration = float(kv.get("duration", "0.1"))
        x = normalized_axis_to_raw(kv.get("x", "0"))
        y = normalized_axis_to_raw(kv.get("y", "0"))
        state = {"lx": 128, "ly": 128, "rx": 128, "ry": 128}
        if stick == "left":
            state["lx"] = x
            state["ly"] = y
        else:
            state["rx"] = x
            state["ry"] = y
        print(f"pad stick {stick} x={kv.get('x', '0')} y={kv.get('y', '0')} duration={duration}")
        if client:
            client.d1_pad_set(ttl_ms=max(int(duration * 1000) + 500, 500), **state)
            time.sleep(duration)
            client.d1_pad_clear(0)
        return True

    if subcommand == "state":
        kv = parse_script_kv(args)
        buttons = parse_pad_buttons(kv.get("buttons"))
        ttl_ms = int(kv.get("ttl_ms", kv.get("ttl", "1000")))
        values = {
            "buttons": buttons,
            "lx": parse_u8(kv.get("lx", "128")),
            "ly": parse_u8(kv.get("ly", "128")),
            "rx": parse_u8(kv.get("rx", "128")),
            "ry": parse_u8(kv.get("ry", "128")),
            "l2": parse_u8(kv.get("l2", "0")),
            "r2": parse_u8(kv.get("r2", "0")),
            "ttl_ms": ttl_ms,
        }
        print("pad state " + " ".join(f"{key}={value}" for key, value in values.items()))
        if client:
            client.d1_pad_set(**values)
        return True

    fail(f"unknown pad subcommand '{subcommand}'")
    return False


def run_input_script(path: Path, dry_run: bool = False) -> None:
    keyboard: MacKeyboard | None = None
    pad_client: PineClient | None = None
    used_remote_pad = False

    def ensure_keyboard() -> MacKeyboard | None:
        nonlocal keyboard
        if dry_run:
            return None
        if keyboard is None:
            focus_rpcs3(None)
            keyboard = MacKeyboard()
        return keyboard

    def ensure_pad_client() -> PineClient | None:
        nonlocal pad_client, used_remote_pad
        used_remote_pad = True
        if dry_run:
            return None
        if pad_client is None:
            pad_client = PineClient()
        return pad_client

    try:
        for line_no, raw_line in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
            line = raw_line.strip()
            if not line or line.startswith("#"):
                continue
            parts = shlex.split(line)
            command = parts[0].lower()
            rest = parts[1:]

            def fail(message: str) -> None:
                raise ValueError(f"{path}:{line_no}: {message}")

            if command == "wait":
                if len(rest) != 1:
                    fail("wait expects: wait <seconds>")
                duration = float(rest[0])
                print(f"wait {duration}")
                if not dry_run:
                    time.sleep(duration)
            elif command == "pad":
                run_pad_script_command(ensure_pad_client(), rest, dry_run, fail)
            elif command in {"tap", "press"}:
                if not (1 <= len(rest) <= 2):
                    fail("tap expects: tap <key> [seconds]")
                key = rest[0]
                duration = float(rest[1]) if len(rest) == 2 else 0.05
                print(f"tap {key} {duration}")
                active_keyboard = ensure_keyboard()
                if active_keyboard:
                    active_keyboard.tap(key, duration)
            elif command == "hold":
                if len(rest) != 2:
                    fail("hold expects: hold <key> <seconds>")
                key = rest[0]
                duration = float(rest[1])
                print(f"hold {key} {duration}")
                active_keyboard = ensure_keyboard()
                if active_keyboard:
                    active_keyboard.hold([key], duration)
            elif command == "combo":
                if len(rest) < 2:
                    fail("combo expects: combo <key> [key...] <seconds>")
                duration = float(rest[-1])
                keys = rest[:-1]
                print(f"combo {' '.join(keys)} {duration}")
                active_keyboard = ensure_keyboard()
                if active_keyboard:
                    active_keyboard.hold(keys, duration)
            elif command == "screenshot":
                out_path = Path(rest[0]) if rest else None
                print(f"screenshot {out_path or '<auto>'}")
                if not dry_run:
                    print(screenshot(out_path))
            else:
                fail(f"unknown command '{command}'")
    finally:
        if used_remote_pad and pad_client and not dry_run:
            pad_client.d1_pad_clear(D1_PAD_ALL_PORTS)


def cmd_script(args: argparse.Namespace) -> int:
    run_input_script(Path(args.path), dry_run=args.dry_run)
    return 0


def load_flow_yaml(path: Path) -> dict[str, Any]:
    try:
        import yaml
    except ImportError as exc:
        raise RuntimeError("YAML flow scripts require PyYAML. Run through uv: uv run tools/rpcs3ctl.py flow ...") from exc

    data = yaml.safe_load(path.read_text(encoding="utf-8"))
    if data is None:
        raise ValueError(f"empty flow script: {path}")
    if isinstance(data, list):
        return {"steps": data}
    if not isinstance(data, dict):
        raise ValueError("flow script root must be a mapping with steps: or a list of steps")
    return data


def image_similarity(screen_path: Path, reference_path: Path, region: tuple[int, int, int, int] | None = None) -> dict[str, Any]:
    try:
        from PIL import Image, ImageChops, ImageStat
    except ImportError as exc:
        raise RuntimeError("image comparison requires Pillow. Run through uv: uv run tools/rpcs3ctl.py flow ...") from exc

    with Image.open(screen_path) as screen_image, Image.open(reference_path) as reference_image:
        screen = screen_image.convert("RGB")
        reference = reference_image.convert("RGB")
        if region:
            x, y, width, height = region
            screen = screen.crop((x, y, x + width, y + height))
            reference = reference.crop((x, y, x + width, y + height))

        sample_width = 96
        aspect = reference.height / max(1, reference.width)
        sample_height = clamp_int(round(sample_width * aspect), 16, 96)
        resample = getattr(Image, "Resampling", Image).BILINEAR
        screen_sample = screen.resize((sample_width, sample_height), resample)
        reference_sample = reference.resize((sample_width, sample_height), resample)
        diff = ImageChops.difference(screen_sample, reference_sample)
        stat = ImageStat.Stat(diff)
        mean_abs = sum(stat.mean) / (3.0 * 255.0)
        rms = sum(stat.rms) / (3.0 * 255.0)
        score = 1.0 - min(1.0, mean_abs * 0.65 + rms * 0.35)

    return {
        "similarity": round(score, 6),
        "mean_abs": round(mean_abs, 6),
        "rms": round(rms, 6),
        "reference": str(reference_path),
        "region": list(region) if region else None,
    }


def ocr_png_text(path: Path, command: str = "tesseract", psm: int = 6, lang: str | None = None) -> str:
    binary = shutil.which(command) if os.sep not in command else command
    if not binary:
        raise RuntimeError(
            f"OCR assertion requires {command!r} on PATH. Install tesseract, or avoid assert_text/wait_text steps."
        )
    cmd = [binary, str(path), "stdout", "--psm", str(psm)]
    if lang:
        cmd.extend(["-l", lang])
    proc = subprocess.run(cmd, check=False, capture_output=True, text=True)
    if proc.returncode != 0:
        detail = proc.stderr.strip() or f"exit {proc.returncode}"
        raise RuntimeError(f"OCR command failed: {detail}")
    return proc.stdout


def normalize_flow_action(action: str) -> str:
    normalized = action.strip().lower().replace("-", "_")
    aliases = {
        "wait_until_image": "wait_image",
        "wait_screen": "wait_image",
        "assert_image": "wait_image",
        "wait_until_not_image": "wait_not_image",
        "wait_not_screen": "wait_not_image",
        "assert_not_image": "wait_not_image",
        "move": "move_cursor",
        "goto": "move_cursor",
        "cursor": "move_cursor",
        "cursor_goto": "move_cursor",
        "cursor_click": "click",
        "tap": "press",
        "button": "press",
        "wait_for_text": "assert_text",
        "wait_text": "assert_text",
        "sleep": "wait",
        "capture": "screenshot",
        "shot": "screenshot",
    }
    return aliases.get(normalized, normalized)


def flow_step_action(step: Any) -> tuple[str, Any]:
    if isinstance(step, str):
        return normalize_flow_action(step), None
    if not isinstance(step, dict):
        raise ValueError(f"step must be a mapping or string, got {type(step).__name__}")
    if "action" in step:
        action = normalize_flow_action(str(step["action"]))
        rest = {key: value for key, value in step.items() if key != "action"}
        return action, rest
    if len(step) != 1:
        keys = ", ".join(str(key) for key in step)
        raise ValueError(f"step mapping must have exactly one action key or an action: field, got keys: {keys}")
    action, value = next(iter(step.items()))
    return normalize_flow_action(str(action)), value


def flow_mapping(value: Any, action: str) -> dict[str, Any]:
    if value is None:
        return {}
    if not isinstance(value, dict):
        raise ValueError(f"{action} expects a mapping")
    return value


def flow_path_value(spec: Any, action: str, keys: tuple[str, ...] = ("path", "image", "reference")) -> str:
    if isinstance(spec, str):
        return spec
    if isinstance(spec, dict):
        for key in keys:
            if key in spec:
                return str(spec[key])
    raise ValueError(f"{action} expects a path string or one of: {', '.join(keys)}")


def flow_seconds(value: Any, default: float) -> float:
    if value is None:
        return default
    return float(value)


def flow_button_names(value: Any) -> list[str]:
    if value is None:
        return []
    if isinstance(value, str):
        return [part for part in re.split(r"[\s,]+", value.strip()) if part]
    if isinstance(value, list):
        return [str(item) for item in value]
    raise ValueError("buttons must be a string or list")


def flow_text_matches(text: str, expected: str, *, regex: bool, case_sensitive: bool) -> bool:
    if regex:
        flags = 0 if case_sensitive else re.IGNORECASE
        return re.search(expected, text, flags) is not None
    haystack = text if case_sensitive else text.lower()
    needle = expected if case_sensitive else expected.lower()
    return needle in haystack


def flow_region(value: Any) -> tuple[int, int, int, int] | None:
    if value is None:
        return None
    if isinstance(value, str):
        return parse_roi(value)
    if isinstance(value, list) and len(value) == 4:
        return tuple(int(part) for part in value)  # type: ignore[return-value]
    if isinstance(value, dict):
        width = value.get("width", value.get("w"))
        height = value.get("height", value.get("h"))
        if width is None or height is None:
            raise ValueError("region mapping expects width/height or w/h")
        return (
            int(value["x"]),
            int(value["y"]),
            int(width),
            int(height),
        )
    raise ValueError("region must be x,y,width,height, a 4-item list, or a mapping")


def flow_safe_label(value: str) -> str:
    safe = re.sub(r"[^A-Za-z0-9_.-]+", "-", value.strip()).strip("-")
    return safe or "step"


class FlowRunner:
    def __init__(self, args: argparse.Namespace, document: dict[str, Any]) -> None:
        self.args = args
        self.path = Path(args.path).expanduser().resolve()
        self.base_dir = self.path.parent
        self.document = document
        self.defaults = document.get("defaults") or {}
        if not isinstance(self.defaults, dict):
            raise ValueError("defaults must be a mapping")
        self.steps = document.get("steps")
        if not isinstance(self.steps, list):
            raise ValueError("flow script must contain steps: as a list")
        self.output_dir = Path(args.output_dir).expanduser().resolve() if args.output_dir else None
        self.temp_dir: Path | None = None
        self.pad_client: PineClient | None = None
        self.last_capture: Path | None = None
        self.results: list[dict[str, Any]] = []

    def default(self, key: str, fallback: Any) -> Any:
        return self.defaults.get(key, fallback)

    def resolve_path(self, value: str | os.PathLike[str]) -> Path:
        path = Path(value).expanduser()
        if not path.is_absolute():
            path = self.base_dir / path
        return path.resolve()

    def capture_path(self, name: str) -> Path:
        if self.temp_dir is None:
            raise RuntimeError("temporary flow directory is not active")
        return self.temp_dir / name

    def capture_screen(self, path: Path) -> Path:
        if self.args.dry_run:
            return path
        captured = screenshot(path, self.args.full_screen, self.args.pid, require_window=not self.args.full_screen)
        self.last_capture = captured
        return captured

    def save_review_screenshot(self, index: int, label: str, source: Path | None = None) -> str | None:
        if self.output_dir is None or self.args.dry_run:
            return None
        self.output_dir.mkdir(parents=True, exist_ok=True)
        destination = self.output_dir / f"{index:03d}-{flow_safe_label(label)}.png"
        if source and source.is_file():
            shutil.copy2(source, destination)
        else:
            screenshot(destination, self.args.full_screen, self.args.pid, require_window=not self.args.full_screen)
        return str(destination)

    def ensure_pad_client(self) -> PineClient:
        if self.pad_client is None:
            self.pad_client = PineClient(self.args.ipc_port)
        return self.pad_client

    def run(self) -> dict[str, Any]:
        if self.output_dir and not self.args.dry_run:
            self.output_dir.mkdir(parents=True, exist_ok=True)
        with tempfile.TemporaryDirectory(prefix="rpcs3ctl-flow-") as temp_dir:
            self.temp_dir = Path(temp_dir)
            try:
                for index, raw_step in enumerate(self.steps, start=1):
                    action, spec = flow_step_action(raw_step)
                    started = time.time()
                    self.last_capture = None
                    try:
                        result = self.execute_step(index, action, spec)
                        review = None
                        review_error = None
                        try:
                            review = self.save_review_screenshot(index, action, self.last_capture)
                        except Exception as screenshot_exc:  # noqa: BLE001 - review capture must not change input verdict
                            review_error = str(screenshot_exc)
                        elapsed = time.time() - started
                        step_result = {
                            "index": index,
                            "action": action,
                            "status": "ok" if not self.args.dry_run else "dry-run",
                            "elapsed": round(elapsed, 3),
                            "review_screenshot": review,
                            "result": result,
                        }
                        if review_error:
                            step_result["review_screenshot_error"] = review_error
                        self.results.append(step_result)
                    except Exception as exc:
                        review_error = None
                        try:
                            self.save_review_screenshot(index, f"{action}-failure", self.last_capture)
                        except Exception as screenshot_exc:  # noqa: BLE001 - preserve the original flow failure
                            review_error = screenshot_exc
                        message = f"{self.path}: step {index} ({action}) failed: {exc}"
                        if review_error:
                            message += f"; failure screenshot also failed: {review_error}"
                        raise RuntimeError(message) from exc
            finally:
                if self.pad_client and not self.args.dry_run and bool(self.default("pad_clear_on_exit", False)):
                    self.pad_client.d1_pad_clear(D1_PAD_ALL_PORTS)
                self.temp_dir = None
        summary = {
            "status": "ok" if not self.args.dry_run else "dry-run",
            "script": str(self.path),
            "name": self.document.get("name"),
            "steps": self.results,
            "output_dir": str(self.output_dir) if self.output_dir else None,
        }
        if self.output_dir and not self.args.dry_run:
            (self.output_dir / "flow-summary.json").write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n", encoding="utf-8")
        return summary

    def execute_step(self, index: int, action: str, spec: Any) -> dict[str, Any]:
        if action == "wait_image":
            return self.execute_wait_image(index, spec)
        if action == "wait_not_image":
            return self.execute_wait_not_image(index, spec)
        if action == "assert_text":
            return self.execute_assert_text(index, spec)
        if action == "move_cursor":
            return self.execute_cursor(action, spec, click=False)
        if action == "click":
            return self.execute_cursor(action, spec, click=True)
        if action in {"press", "hold"}:
            return self.execute_press(action, spec)
        if action == "stick":
            return self.execute_stick(spec)
        if action == "pad_clear":
            return self.execute_pad_clear(spec)
        if action == "set_destination":
            return self.execute_set_destination(spec)
        if action == "wait":
            return self.execute_wait(spec)
        if action == "screenshot":
            return self.execute_screenshot(spec)
        raise ValueError(f"unknown flow action {action!r}")

    def execute_set_destination(self, spec: Any) -> dict[str, Any]:
        if isinstance(spec, str):
            destination = spec
            url = "http://127.0.0.1:8080/Sandbox/last_destination"
            timeout = 5.0
        else:
            mapping = flow_mapping(spec, "set_destination")
            destination = str(mapping.get("destination", "")).strip()
            url = str(mapping.get("url", "http://127.0.0.1:8080/Sandbox/last_destination"))
            timeout = float(mapping.get("timeout", 5.0))
        if not destination:
            raise ValueError("set_destination expects a destination name")
        if self.args.dry_run:
            return {"destination": destination, "url": url}

        from ad_astra_api import request_json
        try:
            decoded = request_json(url, {"destination": destination}, timeout=timeout)
            status = 200
            response_body = json.dumps(decoded)
        except urllib.error.URLError as exc:
            raise RuntimeError(f"destination sandbox request failed: {exc}") from exc
        result: dict[str, Any] = {
            "destination": destination,
            "url": url,
            "status": status,
        }
        try:
            decoded = json.loads(response_body)
        except json.JSONDecodeError:
            result["response_preview"] = response_body[:500]
            return result
        if isinstance(decoded, dict):
            for key in ("character_id", "projection_mode", "status"):
                if key in decoded:
                    result[f"server_{key}"] = decoded[key]
            projection = decoded.get("projection")
            if isinstance(projection, dict) and "status" in projection:
                result["server_projection_status"] = projection["status"]
        return result

    def execute_wait_image(self, index: int, spec: Any) -> dict[str, Any]:
        mapping = spec if isinstance(spec, dict) else {}
        if isinstance(mapping.get("images"), list):
            references = [self.resolve_path(str(path)) for path in mapping["images"]]
        else:
            references = [self.resolve_path(flow_path_value(spec, "wait_image"))]
        if not references:
            raise ValueError("wait_image expects at least one reference image")
        if not self.args.dry_run:
            for reference in references:
                if not reference.is_file():
                    raise FileNotFoundError(f"reference image not found: {reference}")
        threshold = float(mapping.get("threshold", self.default("similarity_threshold", 0.94)))
        timeout = flow_seconds(mapping.get("timeout"), float(self.default("timeout", 30.0)))
        interval = flow_seconds(mapping.get("interval"), float(self.default("screenshot_interval", 1.0)))
        region = flow_region(mapping.get("region"))
        if self.args.dry_run:
            return {
                "references": [str(reference) for reference in references],
                "threshold": threshold,
                "timeout": timeout,
                "interval": interval,
                "region": region,
            }

        deadline = time.time() + timeout
        attempts = 0
        last: dict[str, Any] | None = None
        poll_path = self.capture_path(f"step-{index:03d}-poll.png")
        while True:
            attempts += 1
            screen = self.capture_screen(poll_path)
            matches = [image_similarity(screen, reference, region) for reference in references]
            last = max(matches, key=lambda match: float(match["similarity"]))
            if float(last["similarity"]) >= threshold:
                last.update({"attempts": attempts, "threshold": threshold})
                return last
            if time.time() >= deadline:
                break
            time.sleep(max(0.05, min(interval, deadline - time.time())))
        raise TimeoutError(f"image similarity stayed below {threshold}; last={last}")

    def execute_wait_not_image(self, index: int, spec: Any) -> dict[str, Any]:
        mapping = spec if isinstance(spec, dict) else {}
        if isinstance(mapping.get("images"), list):
            references = [self.resolve_path(str(path)) for path in mapping["images"]]
        else:
            references = [self.resolve_path(flow_path_value(spec, "wait_not_image"))]
        if not references:
            raise ValueError("wait_not_image expects at least one reference image")
        if not self.args.dry_run:
            for reference in references:
                if not reference.is_file():
                    raise FileNotFoundError(f"reference image not found: {reference}")
        threshold = float(mapping.get("threshold", self.default("similarity_threshold", 0.94)))
        timeout = flow_seconds(mapping.get("timeout"), float(self.default("timeout", 30.0)))
        interval = flow_seconds(mapping.get("interval"), float(self.default("screenshot_interval", 1.0)))
        region = flow_region(mapping.get("region"))
        if self.args.dry_run:
            return {
                "references": [str(reference) for reference in references],
                "threshold": threshold,
                "timeout": timeout,
                "interval": interval,
                "region": region,
            }

        deadline = time.time() + timeout
        attempts = 0
        last: dict[str, Any] | None = None
        poll_path = self.capture_path(f"step-{index:03d}-poll.png")
        while True:
            attempts += 1
            screen = self.capture_screen(poll_path)
            matches = [image_similarity(screen, reference, region) for reference in references]
            last = max(matches, key=lambda match: float(match["similarity"]))
            if float(last["similarity"]) < threshold:
                last.update({"attempts": attempts, "threshold": threshold})
                return last
            if time.time() >= deadline:
                break
            time.sleep(max(0.05, min(interval, deadline - time.time())))
        raise TimeoutError(f"image similarity stayed at or above {threshold}; last={last}")

    def execute_assert_text(self, index: int, spec: Any) -> dict[str, Any]:
        mapping = spec if isinstance(spec, dict) else {}
        expected = spec if isinstance(spec, str) else mapping.get("text", mapping.get("contains", mapping.get("matches")))
        if expected is None:
            raise ValueError("assert_text expects a string or text:/contains:/matches:")
        expected_text = str(expected)
        regex = "matches" in mapping
        case_sensitive = bool(mapping.get("case_sensitive", False))
        timeout = flow_seconds(mapping.get("timeout"), float(self.default("assert_timeout", self.default("timeout", 5.0))))
        interval = flow_seconds(mapping.get("interval"), float(self.default("screenshot_interval", 1.0)))
        psm = int(mapping.get("psm", self.default("ocr_psm", 6)))
        lang = mapping.get("lang", self.default("ocr_lang", None))
        command = str(mapping.get("command", self.default("ocr_command", "tesseract")))
        if self.args.dry_run:
            return {"text": expected_text, "regex": regex, "timeout": timeout, "interval": interval, "ocr_command": command}

        deadline = time.time() + timeout
        attempts = 0
        last_text = ""
        shot_path = self.capture_path(f"step-{index:03d}-ocr.png")
        while True:
            attempts += 1
            screen = self.capture_screen(shot_path)
            last_text = ocr_png_text(screen, command=command, psm=psm, lang=str(lang) if lang else None)
            if flow_text_matches(last_text, expected_text, regex=regex, case_sensitive=case_sensitive):
                return {"text": expected_text, "attempts": attempts, "ocr_text": last_text.strip()[:500], "regex": regex}
            if time.time() >= deadline:
                break
            time.sleep(max(0.05, min(interval, deadline - time.time())))
        raise TimeoutError(f"OCR text did not match {expected_text!r}; last OCR text={last_text.strip()[:500]!r}")

    def execute_cursor(self, action: str, spec: Any, *, click: bool) -> dict[str, Any]:
        mapping = flow_mapping(spec, action)
        if "x" not in mapping or "y" not in mapping:
            raise ValueError(f"{action} expects x and y")
        cursor_defaults = self.defaults.get("cursor") if isinstance(self.defaults.get("cursor"), dict) else {}
        trace = mapping.get("trace")
        if trace is True:
            if self.output_dir is None:
                raise ValueError("cursor trace: true requires --output-dir")
            trace = self.output_dir / f"cursor-{flow_safe_label(action)}.jsonl"
        elif trace:
            trace = self.resolve_path(str(trace))
        namespace = argparse.Namespace(
            cursor_command="click" if click else "goto",
            ipc_port=self.args.ipc_port,
            port=int(mapping.get("port", self.args.port)),
            pid=self.args.pid,
            full_screen=self.args.full_screen,
            roi=mapping.get("roi", self.defaults.get("roi")),
            x=float(mapping["x"]),
            y=float(mapping["y"]),
            stick=str(mapping.get("stick", cursor_defaults.get("stick", "left"))),
            tolerance=float(mapping.get("tolerance", cursor_defaults.get("tolerance", 20.0))),
            samples=int(mapping.get("samples", cursor_defaults.get("samples", 2))),
            max_steps=int(mapping.get("max_steps", cursor_defaults.get("max_steps", 40))),
            step_duration=float(mapping.get("step_duration", cursor_defaults.get("step_duration", 0.08))),
            nudge_duration=float(mapping.get("nudge_duration", cursor_defaults.get("nudge_duration", 0.22))),
            slow_radius=float(mapping.get("slow_radius", cursor_defaults.get("slow_radius", 360.0))),
            gain=float(mapping.get("gain", cursor_defaults.get("gain", 0.45))),
            max_axis=float(mapping.get("max_axis", cursor_defaults.get("max_axis", 0.55))),
            min_axis=float(mapping.get("min_axis", cursor_defaults.get("min_axis", 0.55))),
            track_radius=float(mapping.get("track_radius", cursor_defaults.get("track_radius", 480.0))),
            click_duration=float(mapping.get("click_duration", cursor_defaults.get("click_duration", 0.08))),
            trace=str(trace) if trace else None,
        )
        if self.args.dry_run:
            return {"x": namespace.x, "y": namespace.y, "click": click, "tolerance": namespace.tolerance}
        return run_cursor_command(namespace)

    def execute_press(self, action: str, spec: Any) -> dict[str, Any]:
        if isinstance(spec, dict):
            buttons = flow_button_names(spec.get("buttons", spec.get("button")))
            duration = flow_seconds(spec.get("duration"), 0.08 if action == "press" else 0.25)
            port = int(spec.get("port", self.args.port))
            preconnect = flow_seconds(spec.get("preconnect"), 0.10)
            neutral_ttl_ms = int(spec.get("neutral_ttl_ms", self.default("pad_neutral_ttl_ms", 30000)))
        else:
            buttons = flow_button_names(spec)
            duration = 0.08 if action == "press" else 0.25
            port = self.args.port
            preconnect = 0.10
            neutral_ttl_ms = int(self.default("pad_neutral_ttl_ms", 30000))
        if not buttons:
            raise ValueError(f"{action} expects a button or buttons")
        if self.args.dry_run:
            return {"buttons": buttons, "duration": duration, "port": port, "preconnect": preconnect}
        mask = pad_button_mask(buttons)
        client = self.ensure_pad_client()
        client.d1_pad_set(port=port, ttl_ms=max(int(preconnect * 1000) + neutral_ttl_ms, 500))
        if preconnect > 0:
            time.sleep(preconnect)
        client.d1_pad_set(
            port=port,
            buttons=mask,
            l2=255 if mask & (1 << D1_PAD_BUTTON_BITS["l2"]) else 0,
            r2=255 if mask & (1 << D1_PAD_BUTTON_BITS["r2"]) else 0,
            ttl_ms=max(int(duration * 1000) + 500, 500),
        )
        try:
            time.sleep(duration)
        finally:
            client.d1_pad_set(port=port, ttl_ms=max(neutral_ttl_ms, 500))
        return {"buttons": buttons, "duration": duration, "port": port, "preconnect": preconnect}

    def execute_stick(self, spec: Any) -> dict[str, Any]:
        mapping = flow_mapping(spec, "stick")
        stick = str(mapping.get("stick", "left")).lower()
        if stick not in {"left", "right"}:
            raise ValueError("stick must be left or right")
        duration = flow_seconds(mapping.get("duration"), 0.25)
        port = int(mapping.get("port", self.args.port))
        preconnect = flow_seconds(mapping.get("preconnect"), 0.05)
        neutral_ttl_ms = int(mapping.get("neutral_ttl_ms", self.default("pad_neutral_ttl_ms", 30000)))
        x = normalized_axis_to_raw(mapping.get("x", 0.0))
        y = normalized_axis_to_raw(mapping.get("y", 0.0))
        state = {"lx": 128, "ly": 128, "rx": 128, "ry": 128}
        if stick == "left":
            state["lx"] = x
            state["ly"] = y
        else:
            state["rx"] = x
            state["ry"] = y
        if self.args.dry_run:
            return {"stick": stick, "x": mapping.get("x", 0.0), "y": mapping.get("y", 0.0), "duration": duration, "port": port}
        client = self.ensure_pad_client()
        client.d1_pad_set(port=port, ttl_ms=max(int(preconnect * 1000) + neutral_ttl_ms, 500))
        if preconnect > 0:
            time.sleep(preconnect)
        client.d1_pad_set(port=port, ttl_ms=max(int(duration * 1000) + 500, 500), **state)
        try:
            time.sleep(duration)
        finally:
            client.d1_pad_set(port=port, ttl_ms=max(neutral_ttl_ms, 500))
        return {"stick": stick, "x": mapping.get("x", 0.0), "y": mapping.get("y", 0.0), "duration": duration, "port": port}

    def execute_pad_clear(self, spec: Any) -> dict[str, Any]:
        mapping = spec if isinstance(spec, dict) else {}
        port = D1_PAD_ALL_PORTS if mapping.get("all", spec is True) else int(mapping.get("port", self.args.port))
        if not self.args.dry_run:
            self.ensure_pad_client().d1_pad_clear(port)
        return {"port": port}

    def execute_wait(self, spec: Any) -> dict[str, Any]:
        duration = flow_seconds(spec.get("seconds", spec.get("duration")) if isinstance(spec, dict) else spec, 1.0)
        if not self.args.dry_run:
            time.sleep(duration)
        return {"seconds": duration}

    def execute_screenshot(self, spec: Any) -> dict[str, Any]:
        if isinstance(spec, dict):
            raw_path = spec.get("path")
        else:
            raw_path = spec
        if raw_path:
            out = self.resolve_path(str(raw_path))
        else:
            out = self.capture_path("manual-screenshot.png")
        if self.args.dry_run:
            return {"path": str(out) if out else None}
        captured = screenshot(out, self.args.full_screen, self.args.pid, require_window=not self.args.full_screen)
        self.last_capture = captured
        return {"path": str(captured)}


def cmd_flow(args: argparse.Namespace) -> int:
    path = Path(args.path).expanduser().resolve()
    document = load_flow_yaml(path)
    summary = FlowRunner(args, document).run()
    print_json(summary)
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Control RPCS3 for D1 private-server development.")
    sub = parser.add_subparsers(dest="subcommand", required=True)

    discover = sub.add_parser("discover", help="Print detected RPCS3 paths and installed games.")
    discover.add_argument("--rpcs3", help="Path to RPCS3 binary.")
    discover.set_defaults(func=cmd_discover)

    enable_ipc = sub.add_parser("enable-ipc", help="Enable RPCS3 PINE IPC in ipc.yml.")
    enable_ipc.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    enable_ipc.add_argument("--print-only", action="store_true")
    enable_ipc.set_defaults(func=cmd_enable_ipc)

    network = sub.add_parser("network", help="Show or update RPCS3 network redirection settings.")
    network.add_argument("--dns", help="Set RPCS3 DNS address.")
    network.add_argument("--bind-address", help="Set RPCS3 bind address.")
    network.add_argument("--ip-address", help="Set emulated PS3 IP address override.")
    network.add_argument("--internet", choices=["Connected", "Disconnected"], help="Set internet status.")
    network.add_argument("--psn", choices=["RPCN", "Simulated", "Disconnected"], help="Set PSN status.")
    network.add_argument(
        "--derive-mac-from-psid",
        choices=["true", "false"],
        help="Set RPCS3's deterministic PSID-derived ethernet address.",
    )
    network.add_argument("--d1-server-ip", help="Install complete private-server DNS redirection preset.")
    network.add_argument("--d1-stun-ip", help="Private STUN IPv4 for the D1 preset (default 127.0.0.2).")
    network.add_argument("--swap-list", help="Replace IP swap list, formatted as 'host=ip&&*.domain=ip'.")
    network.add_argument("--add-swap", action="append", help="Add or replace one host pattern mapping, formatted as 'host=ip'.")
    network.add_argument("--clear-swaps", action="store_true", help="Clear existing IP/Host switches before applying additions.")
    network.set_defaults(func=cmd_network)

    dns_log = sub.add_parser("dns-log", help="Extract DNS queries and connect targets from the RPCS3 runtime log.")
    dns_log.add_argument("--log", help=f"RPCS3 log path; default {rpcs3_runtime_log_path()}.")
    dns_log.add_argument("--tail-lines", type=int, help="Only inspect the last N log lines.")
    dns_log.add_argument("--events", action="store_true", help="Include chronological parsed events.")
    dns_log.set_defaults(func=cmd_dns_log)

    start = sub.add_parser("start", help="Start RPCS3 and boot Destiny.")
    start.add_argument("--rpcs3", help="Path to RPCS3 binary.")
    start.add_argument("--game-id", default=None, help=f"RPCS3 game id; default prefers {DEFAULT_DESTINY_GAME_ID}.")
    start.add_argument("--boot-path", help="Direct path to an EBOOT.BIN or other boot target.")
    start.add_argument("--gui", action="store_true", help="Show the full RPCS3 game list UI.")
    start.add_argument("--headless", action="store_true", help="Use RPCS3 headless mode.")
    start.add_argument("--fullscreen", action="store_true")
    start.add_argument(
        "--input-config",
        help="RPCS3 input config profile name for --no-gui; defaults to Default for no-GUI starts.",
    )
    start.add_argument("--user-id", help="RPCS3 user id.")
    start.add_argument("--extra-arg", action="append", help="Additional raw RPCS3 CLI argument.")
    start.add_argument("--log", help=f"Log path; default {LOG_FILE}.")
    start.add_argument("--wait-pine", type=float, default=0.0, help="Wait up to N seconds and print PINE snapshot.")
    start.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    start.set_defaults(func=cmd_start)

    stop = sub.add_parser("stop", help="Stop the tracked RPCS3 process.")
    stop.add_argument("--all", action="store_true", help="Stop every detected RPCS3 process, not just the tracked pid.")
    stop.add_argument("--kill", action="store_true", help="SIGKILL if SIGTERM does not exit before timeout.")
    stop.add_argument("--timeout", type=float, default=5.0)
    stop.set_defaults(func=cmd_stop)

    status = sub.add_parser("status", help="Print process status and PINE state if available.")
    status.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    status.set_defaults(func=cmd_status)

    for name, state in (("pause", "paused"), ("resume", "running")):
        command = sub.add_parser(name, help=f"Set tracked Linux game window to {state}, verified by PINE.")
        command.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
        command.set_defaults(func=cmd_emulation_state, emulation_state=state)

    pine = sub.add_parser("pine", help="Run a single PINE IPC query.")
    pine.add_argument("command", choices=sorted(["status", *PineClient.STRING_OPS, *PineClient.READ_OPS, *PineClient.WRITE_OPS]))
    pine.add_argument("address", nargs="?")
    pine.add_argument("value", nargs="?")
    pine.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    pine.set_defaults(func=cmd_pine)

    pad = sub.add_parser("pad", help="Send deterministic pad input through the D1 RPCS3 PINE extension.")
    pad.add_argument("--ipc-port", type=int, default=DEFAULT_IPC_PORT)
    pad_sub = pad.add_subparsers(dest="pad_command", required=True)

    pad_caps = pad_sub.add_parser("caps", help="Show remote-pad protocol capabilities.")
    pad_caps.set_defaults(func=cmd_pad)

    pad_get = pad_sub.add_parser("get", help="Read remote pad overlay state.")
    pad_get.add_argument("--port", type=int, default=0)
    pad_get.set_defaults(func=cmd_pad)

    pad_clear = pad_sub.add_parser("clear", help="Release and disable remote pad overlay state.")
    pad_clear.add_argument("--port", type=int, default=0)
    pad_clear.add_argument("--all", action="store_true")
    pad_clear.set_defaults(func=cmd_pad)

    pad_set = pad_sub.add_parser("set", help="Set a complete raw remote pad state.")
    pad_set.add_argument("--port", type=int, default=0)
    pad_set.add_argument("--buttons", default="")
    pad_set.add_argument("--lx", type=parse_u8, default=128)
    pad_set.add_argument("--ly", type=parse_u8, default=128)
    pad_set.add_argument("--rx", type=parse_u8, default=128)
    pad_set.add_argument("--ry", type=parse_u8, default=128)
    pad_set.add_argument("--l2", type=parse_u8, default=0)
    pad_set.add_argument("--r2", type=parse_u8, default=0)
    pad_set.add_argument("--ttl-ms", type=int, default=1000)
    pad_set.set_defaults(func=cmd_pad)

    pad_press = pad_sub.add_parser("press", help="Press one or more buttons briefly.")
    pad_press.add_argument("buttons", nargs="+")
    pad_press.add_argument("--port", type=int, default=0)
    pad_press.add_argument("--duration", type=float, default=0.08)
    pad_press.set_defaults(func=cmd_pad)

    pad_hold = pad_sub.add_parser("hold", help="Hold one or more buttons for a duration.")
    pad_hold.add_argument("buttons", nargs="+")
    pad_hold.add_argument("--port", type=int, default=0)
    pad_hold.add_argument("--duration", type=float, default=0.25)
    pad_hold.set_defaults(func=cmd_pad)

    pad_stick = pad_sub.add_parser("stick", help="Hold a normalized analog stick vector.")
    pad_stick.add_argument("stick", choices=["left", "right"])
    pad_stick.add_argument("--x", type=float, required=True)
    pad_stick.add_argument("--y", type=float, required=True)
    pad_stick.add_argument("--port", type=int, default=0)
    pad_stick.add_argument("--duration", type=float, default=0.25)
    pad_stick.set_defaults(func=cmd_pad)

    cursor = sub.add_parser("cursor", help="Locate or move the Destiny UI cursor through remote pad input.")
    cursor.add_argument("--ipc-port", type=int, default=DEFAULT_IPC_PORT)
    cursor.add_argument("--port", type=int, default=0, help="Emulated pad port.")
    cursor.add_argument("--pid", type=int)
    cursor.add_argument("--full-screen", action="store_true")
    cursor.add_argument("--roi", help="Detection ROI formatted as x,y,width,height.")
    cursor_sub = cursor.add_subparsers(dest="cursor_command", required=True)

    cursor_locate = cursor_sub.add_parser("locate", help="Locate the cursor in a screenshot.")
    cursor_locate.add_argument("--image", help="Use an existing PNG instead of capturing RPCS3.")
    cursor_locate.set_defaults(func=cmd_cursor)

    for name in ("goto", "click"):
        cursor_move = cursor_sub.add_parser(name, help=f"{name} a screen coordinate using remote pad input.")
        cursor_move.add_argument("--x", type=float, required=True)
        cursor_move.add_argument("--y", type=float, required=True)
        cursor_move.add_argument("--stick", choices=["left", "right"], default="left")
        cursor_move.add_argument("--tolerance", type=float, default=20.0)
        cursor_move.add_argument("--samples", type=int, default=2)
        cursor_move.add_argument("--max-steps", type=int, default=40)
        cursor_move.add_argument("--step-duration", type=float, default=0.08)
        cursor_move.add_argument("--nudge-duration", type=float, default=0.22)
        cursor_move.add_argument("--slow-radius", type=float, default=360.0)
        cursor_move.add_argument("--gain", type=float, default=0.45)
        cursor_move.add_argument("--max-axis", type=float, default=0.55)
        cursor_move.add_argument("--min-axis", type=float, default=0.55)
        cursor_move.add_argument("--track-radius", type=float, default=480.0)
        cursor_move.add_argument("--click-duration", type=float, default=0.08)
        cursor_move.add_argument("--trace", help="Append cursor movement trace JSONL to this path.")
        cursor_move.set_defaults(func=cmd_cursor)

    rsx_capture = sub.add_parser("rsx-capture", help="Request the next RSX frame capture (custom build; pauses emulation after saving).")
    rsx_capture.add_argument("--ipc-port", type=int, default=28012)
    rsx_capture.set_defaults(func=cmd_rsx_capture)

    shot = sub.add_parser("screenshot", help="Capture the RPCS3 window/full screen, or request an in-renderer screenshot.")
    shot.add_argument("path", nargs="?")
    shot.add_argument("--full-screen", action="store_true")
    shot.add_argument("--native", action="store_true", help="Trigger the custom RPCS3 in-renderer screenshot through PINE.")
    shot.add_argument("--ipc-port", type=int, default=DEFAULT_IPC_PORT)
    shot.add_argument("--pid", type=int)
    shot.set_defaults(func=cmd_screenshot)

    tap = sub.add_parser("tap", help="Tap one RPCS3 default keyboard-mapped input.")
    tap.add_argument("key")
    tap.add_argument("--duration", type=float, default=0.05)
    tap.add_argument("--pid", type=int)
    tap.set_defaults(func=cmd_tap)

    hold = sub.add_parser("hold", help="Hold one RPCS3 default keyboard-mapped input.")
    hold.add_argument("key")
    hold.add_argument("duration", type=float)
    hold.add_argument("--pid", type=int)
    hold.set_defaults(func=cmd_hold)

    combo = sub.add_parser("combo", help="Hold multiple inputs together.")
    combo.add_argument("keys", nargs="+")
    combo.add_argument("--duration", type=float, default=0.1)
    combo.add_argument("--pid", type=int)
    combo.set_defaults(func=cmd_combo)

    script = sub.add_parser("script", help="Run a simple line-oriented input script.")
    script.add_argument("path")
    script.add_argument("--dry-run", action="store_true")
    script.set_defaults(func=cmd_script)

    flow = sub.add_parser("flow", help="Run a YAML feedback/check input flow.")
    flow.add_argument("path")
    flow.add_argument("--dry-run", action="store_true", help="Parse and summarize without screenshots or input.")
    flow.add_argument("--output-dir", help="Write one review screenshot after each step plus flow-summary.json.")
    flow.add_argument("--ipc-port", type=int, default=DEFAULT_IPC_PORT)
    flow.add_argument("--port", type=int, default=0, help="Emulated pad port.")
    flow.add_argument("--pid", type=int)
    flow.add_argument("--full-screen", action="store_true")
    flow.set_defaults(func=cmd_flow)

    from rpcs3_memory import configure as configure_memory
    configure_memory(sub)
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    try:
        return args.func(args)
    except Exception as exc:  # noqa: BLE001 - CLI boundary
        print(f"error: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
