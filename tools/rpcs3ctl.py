#!/usr/bin/env python3
"""Small RPCS3 control helper for Destiny 1 private-server work.

This intentionally stays dependency-free. RPCS3 has a useful IPC protocol
called PINE, but it does not currently expose process launch/stop, screenshots,
or controller injection through PINE. Those are handled here with the RPCS3 CLI
and macOS automation.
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
import signal
import socket
import struct
import subprocess
import sys
import time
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
    "DNS address",
    "IP address",
    "IP swap list",
    "Internet enabled",
    "PSN Country",
    "PSN status",
    "UPNP Enabled",
}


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
    return rpcs3_cache_dir() / "RPCS3.log"


def print_json(data: Any) -> None:
    print(json.dumps(data, indent=2, sort_keys=True))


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
        if "rpcs3" in command_lower and pid != os.getpid():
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

    def write(self, name: str, address: int, value: int) -> None:
        opcode, fmt = self.WRITE_OPS[name]
        self._request(bytes([opcode]) + struct.pack("<I", address) + struct.pack(fmt, value))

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


def screenshot(path: Path | None = None, full_screen: bool = False, pid: int | None = None) -> Path:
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
        bounds = capture_window_bounds(pid)
        if bounds:
            cmd.extend(["-R", ",".join(str(value) for value in bounds)])
    cmd.append(str(path))
    subprocess.run(cmd, check=True)
    return path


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


def cmd_start(args: argparse.Namespace) -> int:
    ensure_state_dir()
    rpcs3_bin = resolve_rpcs3_bin(args.rpcs3)
    if not rpcs3_bin.is_file():
        raise FileNotFoundError(f"RPCS3 binary not found: {rpcs3_bin}")

    if args.boot_path:
        boot_target = str(Path(args.boot_path).expanduser().resolve())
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
    log_path.parent.mkdir(parents=True, exist_ok=True)
    log_file = log_path.open("ab")
    env, applied_env = launch_env_for_rpcs3(rpcs3_bin)
    proc = subprocess.Popen(
        cmd,
        stdout=log_file,
        stderr=subprocess.STDOUT,
        cwd=str(REPO_ROOT),
        env=env,
        start_new_session=True,
    )
    log_file.close()
    write_pid(proc.pid)
    print(f"started RPCS3 pid={proc.pid}")
    print(f"log: {log_path}")
    if applied_env:
        print("qt env: " + " ".join(f"{key}={value}" for key, value in sorted(applied_env.items())))

    if args.wait_pine > 0:
        deadline = time.time() + args.wait_pine
        client = PineClient(args.port, timeout=0.5)
        while time.time() < deadline:
            try:
                data = {
                    "emulator": client.status(),
                    "title": client.query_string("title"),
                    "id": client.query_string("id"),
                    "version": client.query_string("version"),
                    "game-version": client.query_string("game-version"),
                }
                print_json(data)
                break
            except Exception:
                time.sleep(0.25)
        else:
            print_json(client.snapshot())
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


def cmd_screenshot(args: argparse.Namespace) -> int:
    out = screenshot(Path(args.path) if args.path else None, args.full_screen, args.pid)
    print(out)
    return 0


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


def run_input_script(path: Path, dry_run: bool = False) -> None:
    keyboard = None if dry_run else MacKeyboard()
    if not dry_run:
        focus_rpcs3(None)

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
        elif command in {"tap", "press"}:
            if not (1 <= len(rest) <= 2):
                fail("tap expects: tap <key> [seconds]")
            key = rest[0]
            duration = float(rest[1]) if len(rest) == 2 else 0.05
            print(f"tap {key} {duration}")
            if keyboard:
                keyboard.tap(key, duration)
        elif command == "hold":
            if len(rest) != 2:
                fail("hold expects: hold <key> <seconds>")
            key = rest[0]
            duration = float(rest[1])
            print(f"hold {key} {duration}")
            if keyboard:
                keyboard.hold([key], duration)
        elif command == "combo":
            if len(rest) < 2:
                fail("combo expects: combo <key> [key...] <seconds>")
            duration = float(rest[-1])
            keys = rest[:-1]
            print(f"combo {' '.join(keys)} {duration}")
            if keyboard:
                keyboard.hold(keys, duration)
        elif command == "screenshot":
            out_path = Path(rest[0]) if rest else None
            print(f"screenshot {out_path or '<auto>'}")
            if not dry_run:
                print(screenshot(out_path))
        else:
            fail(f"unknown command '{command}'")


def cmd_script(args: argparse.Namespace) -> int:
    run_input_script(Path(args.path), dry_run=args.dry_run)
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

    pine = sub.add_parser("pine", help="Run a single PINE IPC query.")
    pine.add_argument("command", choices=sorted(["status", *PineClient.STRING_OPS, *PineClient.READ_OPS, *PineClient.WRITE_OPS]))
    pine.add_argument("address", nargs="?")
    pine.add_argument("value", nargs="?")
    pine.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    pine.set_defaults(func=cmd_pine)

    shot = sub.add_parser("screenshot", help="Capture the RPCS3 window or full screen.")
    shot.add_argument("path", nargs="?")
    shot.add_argument("--full-screen", action="store_true")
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
