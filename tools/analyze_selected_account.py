#!/usr/bin/env python3
"""Summarize and compare BAP selected-account traffic.

This is read-only capture/runlog analysis for the Destiny 1 private-server
workflow. It understands decrypted capture JSONL files and the server's text
runlogs well enough to compare selected-account client kind sequences and the
server response bursts following each request.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass, field
import hashlib
import json
from pathlib import Path
import re
from typing import Iterable


SELECTED_ACCOUNT_REQUEST_ID = 0x08
SELECTED_ACCOUNT_RESPONSE_ID = 0x09


SERVER_REQUEST_RE = re.compile(
    r"remote=(?P<remote>[^ ]+).*id=8\b.*context=(?P<context>\d+).*plaintext_hex=(?P<hex>[0-9a-fA-F]+)"
)
SERVER_RESPONSE_RE = re.compile(
    r"remote=(?P<remote>[^ ]+).*id=9\b.*context=(?P<context>\d+)"
)


@dataclass
class ResponseSummary:
    order: int | None
    context: int
    kind: int
    declared_len: int
    body_len: int
    head: str = ""
    tail: str = ""
    trailer_len: int = 0
    trailer: str = ""
    body_hex: str | None = None
    body_sha256_12: str | None = None
    captured_request_kind: int | None = None
    captured_request_len: int | None = None
    captured_request_body_len: int | None = None
    captured_request_head: str = ""
    captured_request_tail: str = ""
    live_request_kind: int | None = None
    live_request_len: int | None = None
    live_request_body_len: int | None = None
    live_request_head: str = ""
    live_request_tail: str = ""
    request_len_equal: bool | None = None
    request_kind_equal: bool | None = None


@dataclass
class RequestSummary:
    order: int | None
    context: int
    kind: int
    declared_len: int
    body_len: int
    head: str
    tail: str
    trailer_len: int = 0
    trailer: str = ""
    body_hex: str | None = None
    body_sha256_12: str | None = None
    responses: list[ResponseSummary] = field(default_factory=list)


@dataclass
class StreamSummary:
    label: str
    requests: list[RequestSummary] = field(default_factory=list)
    events: list["EventSummary"] = field(default_factory=list)


@dataclass
class EventSummary:
    direction: str
    order: int | None
    context: int
    msg_id: int
    kind: int
    declared_len: int
    body_len: int
    head: str
    tail: str
    trailer_len: int = 0
    trailer: str = ""
    body_hex: str | None = None
    body_sha256_12: str | None = None


def parse_request_payload(payload: bytes) -> tuple[int, int, bytes, bytes] | None:
    if len(payload) < 17:
        return None
    kind = int.from_bytes(payload[9:13], "big")
    declared_len = int.from_bytes(payload[13:17], "big")
    body_end = min(len(payload), 17 + declared_len)
    return kind, declared_len, payload[17:body_end], payload[body_end:]


def parse_response_payload(payload: bytes) -> tuple[int, int, bytes, bytes] | None:
    if len(payload) < 17 or payload[0] != 0x01:
        return None
    kind = int.from_bytes(payload[9:13], "big")
    declared_len = int.from_bytes(payload[13:17], "big")
    body_end = min(len(payload), 17 + declared_len)
    return kind, declared_len, payload[17:body_end], payload[body_end:]


def preview(data: bytes, width: int = 16) -> tuple[str, str]:
    return data[:width].hex(), data[-width:].hex() if data else ""


def ensure_stream(streams: dict[str, StreamSummary], label: str) -> StreamSummary:
    stream = streams.get(label)
    if stream is None:
        stream = StreamSummary(label=label)
        streams[label] = stream
    return stream


def add_request(stream: StreamSummary, order: int | None, context: int, payload: bytes) -> None:
    parsed = parse_request_payload(payload)
    if parsed is None:
        return
    kind, declared_len, body, trailer = parsed
    head, tail = preview(body)
    request = RequestSummary(
        order=order,
        context=context,
        kind=kind,
        declared_len=declared_len,
        body_len=len(body),
        head=head,
        tail=tail,
        trailer_len=len(trailer),
        trailer=trailer.hex(),
        body_hex=body.hex(),
        body_sha256_12=hashlib.sha256(body).hexdigest()[:12],
    )
    stream.requests.append(request)
    stream.events.append(
        EventSummary(
            direction="C>S",
            order=order,
            context=context,
            msg_id=SELECTED_ACCOUNT_REQUEST_ID,
            kind=kind,
            declared_len=declared_len,
            body_len=len(body),
            head=head,
            tail=tail,
            trailer_len=len(trailer),
            trailer=trailer.hex(),
            body_hex=body.hex(),
            body_sha256_12=request.body_sha256_12,
        )
    )


def add_response(stream: StreamSummary, response: ResponseSummary) -> None:
    stream.events.append(
        EventSummary(
            direction="S>C",
            order=response.order,
            context=response.context,
            msg_id=SELECTED_ACCOUNT_RESPONSE_ID,
            kind=response.kind,
            declared_len=response.declared_len,
            body_len=response.body_len,
            head=response.head,
            tail=response.tail,
            trailer_len=response.trailer_len,
            trailer=response.trailer,
            body_hex=response.body_hex,
            body_sha256_12=response.body_sha256_12,
        )
    )
    if not stream.requests:
        return
    stream.requests[-1].responses.append(response)


def load_capture(path: Path) -> dict[str, StreamSummary]:
    streams: dict[str, StreamSummary] = {}
    conn_index = -1
    current: StreamSummary | None = None

    with path.open("r", encoding="utf-8") as infile:
        for line_no, line in enumerate(infile, 1):
            line = line.strip()
            if not line:
                continue
            rec = json.loads(line)
            if rec.get("kind") == "bap_connection":
                conn_index += 1
                current = ensure_stream(streams, f"{path}:conn{conn_index}")
                continue
            if rec.get("kind") != "bap_frame":
                continue
            if current is None:
                conn_index += 1
                current = ensure_stream(streams, f"{path}:conn{conn_index}")

            msg_id = int(rec.get("id", -1))
            if msg_id not in (SELECTED_ACCOUNT_REQUEST_ID, SELECTED_ACCOUNT_RESPONSE_ID):
                continue
            payload = bytes.fromhex(str(rec.get("payload_hex", "")))
            context = int(rec.get("context", 0))
            order = rec.get("frame_order")
            order = int(order) if order is not None else None
            if rec.get("direction") == "client_to_server":
                add_request(current, order, context, payload)
            elif rec.get("direction") == "server_to_client":
                parsed = parse_response_payload(payload)
                if parsed is None:
                    continue
                kind, declared_len, body, trailer = parsed
                head, tail = preview(body, 8)
                add_response(
                    current,
                    ResponseSummary(
                        order=order,
                        context=context,
                        kind=kind,
                        declared_len=declared_len,
                        body_len=len(body),
                        head=head,
                        tail=tail,
                        trailer_len=len(trailer),
                        trailer=trailer.hex(),
                        body_hex=body.hex(),
                        body_sha256_12=hashlib.sha256(body).hexdigest()[:12],
                    ),
                )

    return streams


def load_server_log(path: Path) -> dict[str, StreamSummary]:
    streams: dict[str, StreamSummary] = {}
    for line in path.read_text(encoding="utf-8", errors="replace").splitlines():
        if "bap encrypted message" in line and "id=8 " in line:
            match = SERVER_REQUEST_RE.search(line)
            if not match:
                continue
            raw = bytes.fromhex(match.group("hex"))
            if len(raw) < 6:
                continue
            stream = ensure_stream(streams, f"{path}:{match.group('remote')}")
            add_request(stream, None, int(match.group("context")), raw[6:])
            continue

        if "bap capture replay encrypted sent" not in line or "id=9 " not in line:
            continue
        match = SERVER_RESPONSE_RE.search(line)
        if not match:
            continue
        kind = attr_int(line, "selected_account_response_kind")
        body_len = attr_int(line, "selected_account_body_len")
        if kind is None or body_len is None:
            continue
        stream = ensure_stream(streams, f"{path}:{match.group('remote')}")
        add_response(
            stream,
            ResponseSummary(
                order=None,
                context=int(match.group("context")),
                kind=kind,
                declared_len=body_len,
                body_len=body_len,
                head=attr_text(line, "selected_account_body_head") or "",
                tail=attr_text(line, "selected_account_body_tail") or "",
                captured_request_kind=attr_int(line, "selected_account_replay_captured_request_kind"),
                captured_request_len=attr_int(line, "selected_account_replay_captured_request_len"),
                captured_request_body_len=attr_int(line, "selected_account_replay_captured_request_body_len"),
                captured_request_head=attr_text(line, "selected_account_replay_captured_request_body_head") or "",
                captured_request_tail=attr_text(line, "selected_account_replay_captured_request_body_tail") or "",
                live_request_kind=attr_int(line, "selected_account_replay_live_request_kind"),
                live_request_len=attr_int(line, "selected_account_replay_live_request_len"),
                live_request_body_len=attr_int(line, "selected_account_replay_live_request_body_len"),
                live_request_head=attr_text(line, "selected_account_replay_live_request_body_head") or "",
                live_request_tail=attr_text(line, "selected_account_replay_live_request_body_tail") or "",
                request_len_equal=attr_bool(line, "selected_account_replay_request_len_equal"),
                request_kind_equal=attr_bool(line, "selected_account_replay_request_kind_equal"),
            ),
        )
    return streams


def load_any(path: Path) -> dict[str, StreamSummary]:
    if path.suffix == ".jsonl":
        return load_capture(path)
    return load_server_log(path)


def attr_text(line: str, key: str) -> str | None:
    match = re.search(rf"\b{re.escape(key)}=\"?([^\" ]*)\"?", line)
    if not match:
        return None
    return match.group(1)


def attr_int(line: str, key: str) -> int | None:
    value = attr_text(line, key)
    if value is None:
        return None
    try:
        return int(value, 0)
    except ValueError:
        return None


def attr_bool(line: str, key: str) -> bool | None:
    value = attr_text(line, key)
    if value is None:
        return None
    if value == "true":
        return True
    if value == "false":
        return False
    return None


def kind_sequence(stream: StreamSummary, limit: int, ignore_kinds: set[int] | None = None) -> list[int]:
    ignore_kinds = ignore_kinds or set()
    seq = [request.kind for request in stream.requests if request.kind not in ignore_kinds]
    if limit > 0:
        return seq[:limit]
    return seq


def request_shape(request: RequestSummary) -> tuple[int, int, int, int]:
    return (request.kind, request.declared_len, request.body_len, request.trailer_len)


def request_shapes(stream: StreamSummary, limit: int, ignore_kinds: set[int] | None = None) -> list[tuple[int, int, int, int]]:
    ignore_kinds = ignore_kinds or set()
    shapes = [request_shape(request) for request in stream.requests if request.kind not in ignore_kinds]
    if limit > 0:
        return shapes[:limit]
    return shapes


def levenshtein(a: list[int], b: list[int]) -> tuple[int, list[tuple[str, int | None, int | None]]]:
    rows = len(a) + 1
    cols = len(b) + 1
    dp = [[0] * cols for _ in range(rows)]
    step: list[list[tuple[str, int | None, int | None] | None]] = [[None] * cols for _ in range(rows)]
    for i in range(1, rows):
        dp[i][0] = i
        step[i][0] = ("del", a[i - 1], None)
    for j in range(1, cols):
        dp[0][j] = j
        step[0][j] = ("ins", None, b[j - 1])
    for i in range(1, rows):
        for j in range(1, cols):
            cost = 0 if a[i - 1] == b[j - 1] else 1
            options = (
                (dp[i - 1][j - 1] + cost, ("eq" if cost == 0 else "sub", a[i - 1], b[j - 1])),
                (dp[i - 1][j] + 1, ("del", a[i - 1], None)),
                (dp[i][j - 1] + 1, ("ins", None, b[j - 1])),
            )
            dp[i][j], step[i][j] = min(options, key=lambda item: item[0])

    ops: list[tuple[str, int | None, int | None]] = []
    i = len(a)
    j = len(b)
    while i > 0 or j > 0:
        op = step[i][j]
        if op is None:
            break
        ops.append(op)
        if op[0] in ("eq", "sub"):
            i -= 1
            j -= 1
        elif op[0] == "del":
            i -= 1
        else:
            j -= 1
    ops.reverse()
    return dp[-1][-1], ops


def exact_prefix(a: list[int], b: list[int]) -> int:
    count = 0
    for left, right in zip(a, b):
        if left != right:
            break
        count += 1
    return count


def exact_shape_prefix(a: list[tuple[int, int, int, int]], b: list[tuple[int, int, int, int]]) -> int:
    count = 0
    for left, right in zip(a, b):
        if left != right:
            break
        count += 1
    return count


def fmt_kind(kind: int | None) -> str:
    return "--" if kind is None else f"{kind:02x}"


def fmt_sequence(seq: Iterable[int]) -> str:
    return " ".join(f"{kind:02x}" for kind in seq)


def fmt_responses(responses: list[ResponseSummary], limit: int = 10) -> str:
    if not responses:
        return "[]"
    rendered = [fmt_response_summary(resp) for resp in responses[:limit]]
    if len(responses) > limit:
        rendered.append(f"+{len(responses) - limit}")
    return "[" + " ".join(rendered) + "]"


def fmt_response_summary(response: ResponseSummary) -> str:
    rendered = f"{response.kind:02x}/{response.body_len}"
    if response.trailer_len:
        rendered += f"+t{response.trailer_len}"
    if response.captured_request_kind is not None or response.live_request_kind is not None:
        rendered += f"({fmt_kind(response.captured_request_kind)}>{fmt_kind(response.live_request_kind)})"
    return rendered


def fmt_response_body(response: ResponseSummary, max_hex: int) -> str:
    if max_hex <= 0 or not response.body_hex:
        return ""
    body = response.body_hex
    if len(body) > max_hex:
        keep = max(0, max_hex // 2)
        body = f"{body[:keep]}..{body[-keep:]}"
    sha = response.body_sha256_12 or ""
    return f" sha={sha} body={body}"


def fmt_response_replay_source(response: ResponseSummary) -> str:
    if response.captured_request_kind is None and response.live_request_kind is None:
        return ""
    parts = [
        f"cap_req=0x{fmt_kind(response.captured_request_kind)}",
        f"live_req=0x{fmt_kind(response.live_request_kind)}",
    ]
    if response.captured_request_len is not None:
        parts.append(f"cap_len={response.captured_request_len}")
    if response.live_request_len is not None:
        parts.append(f"live_len={response.live_request_len}")
    if response.request_len_equal is not None:
        parts.append(f"len_equal={str(response.request_len_equal).lower()}")
    if response.request_kind_equal is not None:
        parts.append(f"kind_equal={str(response.request_kind_equal).lower()}")
    return " " + " ".join(parts)


def print_stream(stream: StreamSummary, limit: int, response_body_max: int) -> None:
    requests = stream.requests[:limit] if limit > 0 else stream.requests
    print(f"\n{stream.label}")
    print(f"  client_kinds({len(stream.requests)}): {fmt_sequence(request.kind for request in requests)}")
    for index, request in enumerate(requests):
        print(
            f"  [{index:03}] ctx={request.context:<4} kind=0x{request.kind:02x} "
            f"decl={request.declared_len:<5} body_len={request.body_len:<5} "
            f"sha={request.body_sha256_12 or '-'} head={request.head} tail={request.tail}"
            f"{fmt_trailer(request.trailer_len, request.trailer)} => {fmt_responses(request.responses)}"
        )
        if response_body_max > 0:
            for resp in request.responses:
                print(
                    f"        resp ctx={resp.context:<4} kind=0x{resp.kind:02x} "
                    f"decl={resp.declared_len:<5} len={resp.body_len:<5}"
                    f"{fmt_trailer(resp.trailer_len, resp.trailer)}"
                    f"{fmt_response_replay_source(resp)}"
                    f"{fmt_response_body(resp, response_body_max)}"
                )


def print_events(stream: StreamSummary, limit: int) -> None:
    events = stream.events[:limit] if limit > 0 else stream.events
    print(f"\n{stream.label} events")
    for index, event in enumerate(events):
        order = "-" if event.order is None else str(event.order)
        print(
            f"  [{index:03}] order={order:<5} {event.direction} id=0x{event.msg_id:02x} "
            f"ctx={event.context:<4} kind=0x{event.kind:02x} decl={event.declared_len:<5} "
            f"body_len={event.body_len:<5} sha={event.body_sha256_12 or '-'} "
            f"head={event.head} tail={event.tail}{fmt_trailer(event.trailer_len, event.trailer)}"
        )


def print_prefix_family_hits(stream: StreamSummary, prefixes: list[bytes], before: int, after: int) -> None:
    if not prefixes:
        return
    hits: list[int] = []
    for index, event in enumerate(stream.events):
        if event.direction != "C>S" or event.msg_id != SELECTED_ACCOUNT_REQUEST_ID or event.kind != 0x06:
            continue
        if event.body_hex is None:
            continue
        body = bytes.fromhex(event.body_hex)
        if any(body.startswith(prefix) for prefix in prefixes):
            hits.append(index)
    if not hits:
        return

    print(f"\n{stream.label} prefix-family hits")
    for hit_no, event_index in enumerate(hits, 1):
        event = stream.events[event_index]
        order = "-" if event.order is None else str(event.order)
        print(
            f"  hit[{hit_no:03}] order={order:<5} ctx={event.context:<4} "
            f"kind=0x{event.kind:02x} decl={event.declared_len:<5} body_len={event.body_len:<5} "
            f"sha={event.body_sha256_12 or '-'} head={event.head} tail={event.tail}"
            f"{fmt_trailer(event.trailer_len, event.trailer)}"
        )
        start = max(0, event_index - before)
        end = min(len(stream.events), event_index + after + 1)
        for nearby_index in range(start, end):
            nearby = stream.events[nearby_index]
            marker = "=>" if nearby_index == event_index else "  "
            nearby_order = "-" if nearby.order is None else str(nearby.order)
            print(
                f"    {marker} [{nearby_index:03}] order={nearby_order:<5} {nearby.direction} "
                f"id=0x{nearby.msg_id:02x} ctx={nearby.context:<4} kind=0x{nearby.kind:02x} "
                f"decl={nearby.declared_len:<5} body_len={nearby.body_len:<5} "
                f"sha={nearby.body_sha256_12 or '-'}{fmt_trailer(nearby.trailer_len, nearby.trailer)}"
            )


def fmt_trailer(trailer_len: int, trailer: str) -> str:
    if trailer_len == 0:
        return ""
    return f" trailer_len={trailer_len} trailer={trailer}"


def compare_streams(
    live_stream: StreamSummary, capture_streams: list[StreamSummary], limit: int, ignore_kinds: set[int]
) -> None:
    live_seq = kind_sequence(live_stream, limit, ignore_kinds)
    live_shapes = request_shapes(live_stream, limit, ignore_kinds)
    print(f"\ncomparison live={live_stream.label}")
    print(f"  live_kinds: {fmt_sequence(live_seq)}")
    ranked: list[tuple[int, int, int, StreamSummary, list[tuple[str, int | None, int | None]]]] = []
    for stream in capture_streams:
        seq = kind_sequence(stream, limit, ignore_kinds)
        if not seq:
            continue
        score, ops = levenshtein(live_seq, seq)
        shape_prefix = exact_shape_prefix(live_shapes, request_shapes(stream, limit, ignore_kinds))
        ranked.append((score, -exact_prefix(live_seq, seq), -shape_prefix, stream, ops))
    for score, neg_prefix, neg_shape_prefix, stream, ops in sorted(ranked, key=lambda item: (item[0], item[1], item[3].label))[:8]:
        prefix = -neg_prefix
        shape_prefix = -neg_shape_prefix
        seq = kind_sequence(stream, limit, ignore_kinds)
        print(f"  score={score:<3} exact_prefix={prefix:<2} shape_prefix={shape_prefix:<2} capture={stream.label}")
        print(f"    capture_kinds: {fmt_sequence(seq)}")
        print("    align: " + " ".join(f"{op}:{fmt_kind(left)}>{fmt_kind(right)}" for op, left, right in ops[:limit]))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("paths", nargs="+", type=Path, help="Capture JSONL or server runlog paths")
    parser.add_argument("--limit", type=int, default=40, help="Request rows to print/compare; 0 means all")
    parser.add_argument("--compare", action="store_true", help="Compare live streams against capture streams")
    parser.add_argument(
        "--live-jsonl",
        action="store_true",
        help="Treat the first JSONL positional path as a live run stream instead of a capture comparator.",
    )
    parser.add_argument(
        "--ignore-kinds",
        default="",
        help="Comma-separated selected-account request kinds to ignore during comparison, e.g. 0x0c,0x0d",
    )
    parser.add_argument(
        "--response-body-max",
        type=int,
        default=0,
        help="When positive, print captured response body hex truncated to this many hex characters per row.",
    )
    parser.add_argument(
        "--events",
        action="store_true",
        help="Also print chronological selected-account request/response rows without inferred grouping.",
    )
    parser.add_argument(
        "--prefix-family",
        default="",
        help=(
            "Comma-separated selected-account kind 0x06 body hex prefixes. "
            "Print matching requests with nearby request/response events."
        ),
    )
    parser.add_argument(
        "--prefix-before",
        type=int,
        default=3,
        help="Chronological selected-account events to print before each --prefix-family hit.",
    )
    parser.add_argument(
        "--prefix-after",
        type=int,
        default=8,
        help="Chronological selected-account events to print after each --prefix-family hit.",
    )
    parser.add_argument(
        "--prefix-only",
        action="store_true",
        help="Only print --prefix-family hit windows; suppress the normal per-stream request summary.",
    )
    args = parser.parse_args()
    ignore_kinds = parse_kind_set(args.ignore_kinds)
    prefixes = parse_hex_prefixes(args.prefix_family)

    capture_streams: list[StreamSummary] = []
    live_streams: list[StreamSummary] = []
    for index, path in enumerate(args.paths):
        streams = load_any(path)
        is_live_jsonl = args.live_jsonl and index == 0 and path.suffix == ".jsonl"
        if path.suffix == ".jsonl" and not is_live_jsonl:
            capture_streams.extend(streams.values())
        else:
            live_streams.extend(streams.values())
        for stream in streams.values():
            if stream.requests:
                if not args.prefix_only:
                    print_stream(stream, args.limit, args.response_body_max)
                if args.events and not args.prefix_only:
                    print_events(stream, args.limit)
                print_prefix_family_hits(stream, prefixes, args.prefix_before, args.prefix_after)

    if args.compare:
        if not live_streams:
            parser.error("--compare needs at least one server runlog")
        if not capture_streams:
            parser.error("--compare needs at least one capture JSONL")
        for live_stream in live_streams:
            if not live_stream.requests:
                continue
            compare_streams(live_stream, capture_streams, args.limit, ignore_kinds)

    return 0


def parse_kind_set(text: str) -> set[int]:
    out: set[int] = set()
    for item in text.split(","):
        item = item.strip()
        if not item:
            continue
        out.add(int(item, 0))
    return out


def parse_hex_prefixes(text: str) -> list[bytes]:
    out: list[bytes] = []
    for item in text.split(","):
        item = item.strip().lower().removeprefix("0x")
        if not item:
            continue
        if len(item) % 2:
            raise ValueError(f"hex prefix {item!r} has odd length")
        out.append(bytes.fromhex(item))
    return out


if __name__ == "__main__":
    raise SystemExit(main())
