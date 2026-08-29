#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.11"
# dependencies = [
#   "websockets>=15.0,<16",
# ]
# ///
"""Resume Codex goals after transient bad-request turn failures.

The managed TUI connects through a loopback WebSocket proxy. The proxy observes
the app-server event stream without polling or loading persisted turn history.
After a matching final turn failure, a separate control connection changes only
a ``blocked`` goal back to ``active``, equivalent to ``/goal resume``.
"""

from __future__ import annotations

import argparse
import asyncio
import json
import logging
import os
import re
import shutil
import signal
import socket
import sys
import tempfile
import time
from collections import deque
from contextlib import suppress
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

from websockets.asyncio.client import connect
from websockets.asyncio.server import serve

CLIENT_NAME = "d1_codex_goal_watchdog"
CLIENT_VERSION = "0.2.0"
LOGGER = logging.getLogger(CLIENT_NAME)
DEFAULT_BAD_REQUEST_RE = re.compile(
    r"(?i)(?:\bbad[ _-]?request\b|\bhttp(?:\s+status)?(?:\s+code)?\s*[:=]?\s*400\b|"
    r"\bstatus(?:\s+code)?\s*[:=]?\s*400\b)"
)


class RpcError(RuntimeError):
    def __init__(self, method: str, error: Any) -> None:
        self.method = method
        self.error = error
        if isinstance(error, dict):
            detail = error.get("message", json.dumps(error, sort_keys=True))
        else:
            detail = str(error)
        super().__init__(f"{method}: {detail}")


class RpcClient:
    """Minimal JSON-RPC client used only for goal get/set operations."""

    def __init__(self, websocket: Any, timeout: float) -> None:
        self.websocket = websocket
        self.timeout = timeout
        self._next_id = 1
        self._pending: dict[int, asyncio.Future[Any]] = {}
        self._send_lock = asyncio.Lock()
        self._reader: asyncio.Task[None] | None = None

    async def start(self) -> None:
        self._reader = asyncio.create_task(self._read_messages())
        await self.request(
            "initialize",
            {
                "clientInfo": {
                    "name": CLIENT_NAME,
                    "title": "Codex Goal Watchdog",
                    "version": CLIENT_VERSION,
                },
                "capabilities": {
                    "optOutNotificationMethods": [
                        "item/agentMessage/delta",
                        "item/reasoning/summaryTextDelta",
                        "item/reasoning/textDelta",
                        "item/commandExecution/outputDelta",
                    ]
                },
            },
        )
        await self.notify("initialized", {})

    async def close(self) -> None:
        if self._reader is not None:
            self._reader.cancel()
            with suppress(asyncio.CancelledError):
                await self._reader

    async def wait_closed(self) -> None:
        if self._reader is not None:
            await self._reader

    async def request(self, method: str, params: dict[str, Any]) -> Any:
        loop = asyncio.get_running_loop()
        future: asyncio.Future[Any] = loop.create_future()
        request_id = self._next_id
        self._next_id += 1
        self._pending[request_id] = future
        try:
            async with self._send_lock:
                await self.websocket.send(
                    json.dumps(
                        {"method": method, "id": request_id, "params": params},
                        separators=(",", ":"),
                    )
                )
            response = await asyncio.wait_for(future, timeout=self.timeout)
        finally:
            self._pending.pop(request_id, None)
        if "error" in response:
            raise RpcError(method, response["error"])
        return response.get("result")

    async def notify(self, method: str, params: dict[str, Any]) -> None:
        async with self._send_lock:
            await self.websocket.send(
                json.dumps({"method": method, "params": params}, separators=(",", ":"))
            )

    async def _read_messages(self) -> None:
        failure: BaseException = ConnectionError("app-server control connection closed")
        try:
            async for raw in self.websocket:
                message = json.loads(raw)
                request_id = message.get("id")
                if request_id is None or "method" in message:
                    continue
                future = self._pending.get(request_id)
                if future is not None and not future.done():
                    future.set_result(message)
        except asyncio.CancelledError:
            raise
        except Exception as exc:  # noqa: BLE001 - propagate any transport failure
            failure = exc
        finally:
            for future in self._pending.values():
                if not future.done():
                    future.set_exception(failure)


@dataclass
class ThreadState:
    resumes: deque[float] = field(default_factory=deque)
    handled_turns: deque[str] = field(default_factory=lambda: deque(maxlen=100))


def _error_kind_and_status(error: dict[str, Any]) -> tuple[str | None, int | None]:
    info = error.get("codexErrorInfo")
    if isinstance(info, str):
        return info, None
    if not isinstance(info, dict) or not info:
        return None, None
    kind = next(iter(info))
    details = info.get(kind)
    status = details.get("httpStatusCode") if isinstance(details, dict) else None
    return kind, status if isinstance(status, int) else None


def _normalize_error_kind(kind: str | None) -> str:
    return re.sub(r"[^a-z0-9]", "", (kind or "").lower())


class GoalWatchdog:
    def __init__(self, args: argparse.Namespace) -> None:
        self.args = args
        self.rpc: RpcClient | None = None
        self.states: dict[str, ThreadState] = {}
        self.final_errors: dict[tuple[str, str], dict[str, Any]] = {}
        self.events: asyncio.Queue[tuple[str, dict[str, Any]]] = asyncio.Queue()
        self.extra_patterns = [
            re.compile(pattern, re.IGNORECASE) for pattern in args.error_pattern
        ]
        self.resume_count = 0
        self._resume_tasks: set[asyncio.Task[None]] = set()

    def observe(self, raw: str | bytes) -> None:
        if not isinstance(raw, str):
            return
        try:
            message = json.loads(raw)
        except json.JSONDecodeError:
            return
        method = message.get("method")
        params = message.get("params")
        if method in {"error", "turn/completed"} and isinstance(params, dict):
            self.events.put_nowait((method, params))

    async def run(self, stop: asyncio.Event) -> None:
        try:
            while not stop.is_set():
                event_task = asyncio.create_task(self.events.get())
                stop_task = asyncio.create_task(stop.wait())
                done, pending = await asyncio.wait(
                    {event_task, stop_task}, return_when=asyncio.FIRST_COMPLETED
                )
                for task in pending:
                    task.cancel()
                if stop_task in done:
                    return
                method, params = event_task.result()
                if method == "error":
                    self._handle_error(params)
                else:
                    self._handle_turn_completed(params)
        finally:
            for task in self._resume_tasks:
                task.cancel()
            if self._resume_tasks:
                await asyncio.gather(*self._resume_tasks, return_exceptions=True)

    def _handle_error(self, params: dict[str, Any]) -> None:
        thread_id = params.get("threadId")
        turn_id = params.get("turnId")
        error = params.get("error")
        if (
            params.get("willRetry") is False
            and isinstance(thread_id, str)
            and isinstance(turn_id, str)
            and isinstance(error, dict)
        ):
            self.final_errors[(thread_id, turn_id)] = error

    def _handle_turn_completed(self, params: dict[str, Any]) -> None:
        thread_id = params.get("threadId")
        turn = params.get("turn")
        if not isinstance(thread_id, str) or not isinstance(turn, dict):
            return
        turn_id = turn.get("id")
        if not isinstance(turn_id, str):
            return

        state = self.states.setdefault(thread_id, ThreadState())
        event_error = self.final_errors.pop((thread_id, turn_id), None)
        error = turn.get("error") or event_error
        if turn.get("status") == "completed":
            return
        if (
            turn.get("status") != "failed"
            or turn_id in state.handled_turns
            or not isinstance(error, dict)
            or not self._matches(error)
        ):
            return

        state.handled_turns.append(turn_id)
        now = time.monotonic()
        self._prune_resumes(state, now)
        if len(state.resumes) >= self.args.max_resumes:
            LOGGER.error(
                "thread %s reached %d automatic resumes in %.0fs; leaving goal blocked",
                thread_id,
                self.args.max_resumes,
                self.args.resume_window,
            )
            return
        delay = min(
            self.args.max_delay,
            self.args.base_delay * (2 ** min(len(state.resumes), 10)),
        )
        LOGGER.warning(
            "thread %s turn %s hit retryable %s; checking goal in %.1fs",
            thread_id,
            turn_id,
            self._describe_error(error),
            delay,
        )
        task = asyncio.create_task(self._resume_after_delay(thread_id, delay))
        self._resume_tasks.add(task)
        task.add_done_callback(self._resume_tasks.discard)

    async def _resume_after_delay(self, thread_id: str, delay: float) -> None:
        await asyncio.sleep(delay)
        rpc = self.rpc
        if rpc is None:
            LOGGER.warning(
                "control connection unavailable; leaving thread %s blocked", thread_id
            )
            return
        try:
            goal_result = await rpc.request("thread/goal/get", {"threadId": thread_id})
            goal = goal_result.get("goal") if isinstance(goal_result, dict) else None
            goal_status = goal.get("status") if isinstance(goal, dict) else None
            if goal_status != "blocked":
                LOGGER.info(
                    "thread %s goal is %s after failed turn; not overriding it",
                    thread_id,
                    goal_status or "absent",
                )
                return
            if self.args.dry_run:
                LOGGER.warning(
                    "dry run: would resume blocked goal on thread %s", thread_id
                )
                return
            await rpc.request(
                "thread/goal/set", {"threadId": thread_id, "status": "active"}
            )
        except Exception as exc:  # noqa: BLE001 - event task must not stop the proxy
            LOGGER.warning("failed to resume goal on thread %s: %s", thread_id, exc)
            return

        state = self.states.setdefault(thread_id, ThreadState())
        state.resumes.append(time.monotonic())
        self.resume_count += 1
        LOGGER.warning("resumed blocked goal on thread %s", thread_id)

    def _matches(self, error: dict[str, Any]) -> bool:
        if self.args.retry_all_turn_errors:
            return True
        kind, status = _error_kind_and_status(error)
        if _normalize_error_kind(kind) == "badrequest" or status == 400:
            return True
        text = " ".join(
            str(value)
            for value in (error.get("message"), error.get("additionalDetails"))
            if value
        )
        return bool(
            DEFAULT_BAD_REQUEST_RE.search(text)
            or any(pattern.search(text) for pattern in self.extra_patterns)
        )

    def _describe_error(self, error: dict[str, Any]) -> str:
        kind, status = _error_kind_and_status(error)
        parts = [part for part in (kind, f"HTTP {status}" if status else None) if part]
        if parts:
            return "/".join(parts)
        return str(error.get("message") or "turn error")[:120]

    def _prune_resumes(self, state: ThreadState, now: float) -> None:
        cutoff = now - self.args.resume_window
        while state.resumes and state.resumes[0] < cutoff:
            state.resumes.popleft()


async def maintain_control_connection(
    url: str,
    watchdog: GoalWatchdog,
    args: argparse.Namespace,
    ready: asyncio.Event,
    stop: asyncio.Event,
) -> None:
    reconnect_delay = 1.0
    while not stop.is_set():
        rpc: RpcClient | None = None
        try:
            async with connect(
                url,
                open_timeout=args.rpc_timeout,
                ping_interval=20,
                ping_timeout=20,
                max_size=4 * 1024 * 1024,
            ) as websocket:
                rpc = RpcClient(websocket, args.rpc_timeout)
                await rpc.start()
                watchdog.rpc = rpc
                ready.set()
                reconnect_delay = 1.0
                LOGGER.info("control connection established to %s", url)

                closed_task = asyncio.create_task(rpc.wait_closed())
                stop_task = asyncio.create_task(stop.wait())
                done, pending = await asyncio.wait(
                    {closed_task, stop_task}, return_when=asyncio.FIRST_COMPLETED
                )
                for task in pending:
                    task.cancel()
                if stop_task in done:
                    return
        except asyncio.CancelledError:
            raise
        except Exception as exc:  # noqa: BLE001 - reconnect after transport/RPC failure
            LOGGER.warning("control connection failed: %s", exc)
        finally:
            if watchdog.rpc is rpc:
                watchdog.rpc = None
            if rpc is not None:
                await rpc.close()
        try:
            await asyncio.wait_for(stop.wait(), timeout=reconnect_delay)
        except TimeoutError:
            reconnect_delay = min(reconnect_delay * 2, 30.0)


async def proxy_connection(
    downstream: Any, upstream_url: str, watchdog: GoalWatchdog
) -> None:
    """Forward one TUI connection and observe only server-to-client events."""

    try:
        async with connect(
            upstream_url,
            open_timeout=15,
            ping_interval=20,
            ping_timeout=20,
            max_size=None,
            compression=None,
        ) as upstream:

            async def client_to_server() -> None:
                async for message in downstream:
                    await upstream.send(message)

            async def server_to_client() -> None:
                async for message in upstream:
                    watchdog.observe(message)
                    await downstream.send(message)

            tasks = {
                asyncio.create_task(client_to_server()),
                asyncio.create_task(server_to_client()),
            }
            done, pending = await asyncio.wait(
                tasks, return_when=asyncio.FIRST_COMPLETED
            )
            for task in pending:
                task.cancel()
            results = await asyncio.gather(*done, *pending, return_exceptions=True)
            for result in results:
                if isinstance(result, Exception):
                    LOGGER.debug("proxy direction ended: %s", result)

            close_code = upstream.close_code or 1011
            if close_code in {1004, 1005, 1006, 1015}:
                close_code = 1011
            close_reason = (
                upstream.close_reason or "upstream app-server connection ended"
            )
            with suppress(Exception):
                await downstream.close(code=close_code, reason=close_reason[:120])
    except Exception as exc:  # noqa: BLE001 - close downstream cleanly on upstream loss
        LOGGER.warning("proxied app-server connection failed: %s", exc)
        with suppress(Exception):
            await downstream.close(code=1011, reason="upstream app-server unavailable")


def _available_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


async def _stop_process(process: asyncio.subprocess.Process | None) -> None:
    if process is None or process.returncode is not None:
        return
    process.terminate()
    try:
        await asyncio.wait_for(process.wait(), timeout=5)
    except TimeoutError:
        process.kill()
        await process.wait()


async def run_session(args: argparse.Namespace, log_path: Path) -> int:
    codex_bin = args.codex_bin or shutil.which("codex")
    if not codex_bin:
        raise RuntimeError("codex executable not found; pass --codex-bin")

    server: asyncio.subprocess.Process | None = None
    server_log: Any = None
    upstream_url = args.connect
    if upstream_url is None:
        upstream_url = f"ws://127.0.0.1:{_available_port()}"
        server_log = log_path.open("a", encoding="utf-8")
        server = await asyncio.create_subprocess_exec(
            codex_bin,
            "app-server",
            "--enable",
            "goals",
            "--listen",
            upstream_url,
            stdin=asyncio.subprocess.DEVNULL,
            stdout=server_log,
            stderr=server_log,
            start_new_session=True,
        )

    stop = asyncio.Event()
    ready = asyncio.Event()
    watchdog = GoalWatchdog(args)
    event_task = asyncio.create_task(watchdog.run(stop))
    control_task = asyncio.create_task(
        maintain_control_connection(upstream_url, watchdog, args, ready, stop)
    )
    server_wait = asyncio.create_task(server.wait()) if server is not None else None
    ready_wait = asyncio.create_task(ready.wait())
    proxy_server: Any = None

    try:
        startup_tasks = {ready_wait}
        if server_wait is not None:
            startup_tasks.add(server_wait)
        done, pending = await asyncio.wait(
            startup_tasks,
            timeout=args.rpc_timeout + 5,
            return_when=asyncio.FIRST_COMPLETED,
        )
        for task in pending:
            task.cancel()
        if not done:
            raise RuntimeError(f"timed out connecting to app-server; see {log_path}")
        if server_wait is not None and server_wait in done:
            raise RuntimeError(
                f"Codex app-server exited with status {server.returncode}; see {log_path}"
            )

        proxy_server = await serve(
            lambda websocket: proxy_connection(websocket, upstream_url, watchdog),
            "127.0.0.1",
            0,
            max_size=None,
            compression=None,
        )
        proxy_port = int(proxy_server.sockets[0].getsockname()[1])
        proxy_url = f"ws://127.0.0.1:{proxy_port}"
        print(f"Codex goal watchdog proxy active via {proxy_url}", flush=True)
        print(f"Watchdog/app-server log: {log_path}", flush=True)
        print("Starting the Codex TUI; exit it to stop the watchdog.\n", flush=True)

        tui_args = args.tui_args[1:] if args.tui_args[:1] == ["--"] else args.tui_args
        tui = await asyncio.create_subprocess_exec(
            codex_bin, "--remote", proxy_url, *tui_args
        )
        previous_sigint = signal.getsignal(signal.SIGINT)
        signal.signal(signal.SIGINT, signal.SIG_IGN)
        try:
            return_code = await tui.wait()
        finally:
            signal.signal(signal.SIGINT, previous_sigint)
        print(
            f"\nCodex goal watchdog stopped ({watchdog.resume_count} automatic resumes).",
            flush=True,
        )
        return return_code
    finally:
        stop.set()
        if proxy_server is not None:
            proxy_server.close()
            await proxy_server.wait_closed()
        for task in (control_task, event_task):
            task.cancel()
        await asyncio.gather(control_task, event_task, return_exceptions=True)
        await _stop_process(server)
        if server_log is not None:
            server_log.close()


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description=(
            "Launch Codex through an event-observing app-server proxy and resume goals "
            "blocked by bad-request failures."
        )
    )
    parser.add_argument(
        "--connect",
        metavar="WS_URL",
        help="use an existing upstream app-server instead of starting one",
    )
    parser.add_argument("--codex-bin", help="Codex executable")
    parser.add_argument("--base-delay", type=float, default=3.0)
    parser.add_argument("--max-delay", type=float, default=60.0)
    parser.add_argument("--max-resumes", type=int, default=5)
    parser.add_argument("--resume-window", type=float, default=600.0)
    parser.add_argument("--rpc-timeout", type=float, default=15.0)
    parser.add_argument(
        "--error-pattern",
        action="append",
        default=[],
        metavar="REGEX",
        help="also retry failed turns whose error message matches REGEX (repeatable)",
    )
    parser.add_argument(
        "--retry-all-turn-errors",
        action="store_true",
        help="retry every failed goal turn (broader and less safe than the default)",
    )
    parser.add_argument(
        "--dry-run", action="store_true", help="log matches without resuming"
    )
    parser.add_argument(
        "--log-file", type=Path, help="combined watchdog/app-server log"
    )
    parser.add_argument("--verbose", action="store_true", help="also log to stderr")
    parser.add_argument(
        "tui_args",
        nargs=argparse.REMAINDER,
        help="arguments passed to the Codex TUI after --",
    )
    args = parser.parse_args(argv)
    if args.connect and not args.connect.startswith(("ws://", "wss://")):
        parser.error("--connect supports ws:// and wss:// URLs")
    for name in ("base_delay", "max_delay", "resume_window", "rpc_timeout"):
        if getattr(args, name) <= 0:
            parser.error(f"--{name.replace('_', '-')} must be positive")
    if args.max_resumes < 1:
        parser.error("--max-resumes must be at least 1")
    return args


def configure_logging(args: argparse.Namespace) -> Path:
    log_path = args.log_file or (
        Path(tempfile.gettempdir()) / f"codex-goal-watchdog-{os.getpid()}.log"
    )
    log_path = log_path.expanduser().resolve()
    log_path.parent.mkdir(parents=True, exist_ok=True)
    handlers: list[logging.Handler] = [logging.FileHandler(log_path, encoding="utf-8")]
    if args.verbose:
        handlers.append(logging.StreamHandler(sys.stderr))
    logging.basicConfig(
        level=logging.DEBUG if args.verbose else logging.INFO,
        format="%(asctime)s %(levelname)s %(message)s",
        handlers=handlers,
    )
    return log_path


def main(argv: list[str] | None = None) -> int:
    args = parse_args(sys.argv[1:] if argv is None else argv)
    log_path = configure_logging(args)
    try:
        return asyncio.run(run_session(args, log_path))
    except KeyboardInterrupt:
        return 130
    except Exception as exc:  # noqa: BLE001 - CLI boundary reports failures cleanly
        LOGGER.error("%s", exc)
        print(f"codex goal watchdog: {exc}", file=sys.stderr)
        print(f"log: {log_path}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
