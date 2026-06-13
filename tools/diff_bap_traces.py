#!/usr/bin/env python3
"""Diff decrypted BAP traces with packet-data awareness.

This is capture-analysis tooling, not server logic. It reuses the normalized
decrypted BAP parser from ``diff_bap_capture.py`` and adds a focused byte-level
diff for the selected-account/activity stream that controls the Tower launch
branch. The main comparison mode aligns packets by structural identity
(direction, id, selected-account kind, generated token, or 0x7b child keys),
then reports body byte spans and where changed words recur earlier in each
trace.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass
import difflib
from pathlib import Path
import sys
from typing import Iterable, Sequence

from diff_bap_capture import (
    Frame,
    frame_clock,
    generated_request_token,
    generated_response,
    load_frames,
    selected_account_envelope,
    sha8,
)


SELECTED_ACCOUNT_IDS = {0x08, 0x09}
HEARTBEAT_IDS = {0xFA, 0xFB}


@dataclass(frozen=True)
class Trace:
    label: str
    path: Path
    frames: list[Frame]
    events: list["Event"]
    start_event: "Event | None"


@dataclass(frozen=True)
class Event:
    trace_label: str
    seq_index: int
    frame: Frame


def direction_label(direction: str) -> str:
    return "C>S" if direction == "client_to_server" else "S>C"


def body_for_diff(event: Event) -> tuple[str, bytes]:
    envelope = selected_account_envelope(event.frame)
    if envelope is not None:
        role = "request" if event.frame.id == 0x08 else "response"
        return f"selected-account {role} body", envelope.body
    return "payload", event.frame.payload


def fields_for_byte_diff(event: Event) -> list[tuple[str, bytes]]:
    envelope = selected_account_envelope(event.frame)
    if envelope is None:
        return [("payload", event.frame.payload)]

    role = "request" if event.frame.id == 0x08 else "response"
    if event.frame.id == 0x08:
        header_tail = event.frame.payload[8:17]
    else:
        header_tail = event.frame.payload[0:1] + event.frame.payload[9:17]
    fields = [
        (f"selected-account {role} token", envelope.token),
        (f"selected-account {role} header", header_tail),
        (f"selected-account {role} body", envelope.body),
    ]
    if envelope.trailer:
        fields.append((f"selected-account {role} trailer", envelope.trailer))
    return fields


def trailer_for_diff(event: Event) -> bytes:
    envelope = selected_account_envelope(event.frame)
    return b"" if envelope is None else envelope.trailer


def event_loose_key(event: Event) -> str:
    frame = event.frame
    envelope = selected_account_envelope(frame)
    direction = direction_label(frame.direction)
    if envelope is not None:
        return f"{direction}:0x{frame.id:02x}:kind=0x{envelope.kind:02x}"
    if frame.id == 0x0A:
        token = generated_request_token(frame)
        return f"{direction}:0x0a:tok=0x{token:04x}"
    parsed_response = generated_response(frame)
    if parsed_response is not None:
        token, _sequence_ref = parsed_response
        return f"{direction}:0x0b:tok=0x{token:04x}"
    if frame.id == 0x7B:
        children: list[str] = []
        for parent in frame.parents:
            for child in parent.children:
                children.append(f"{child.token:08x}/{child.key:016x}")
        if children:
            return f"{direction}:0x7b:" + ",".join(children)
    return f"{direction}:0x{frame.id:x}"


def event_shape(event: Event) -> str:
    frame = event.frame
    envelope = selected_account_envelope(frame)
    if envelope is not None:
        return (
            f"{event_loose_key(event)} decl={envelope.declared_len} body={len(envelope.body)} "
            f"trailer={len(envelope.trailer)} sha={sha8(envelope.body)}"
        )
    if frame.id == 0x7B:
        parent_bits = []
        for parent in frame.parents:
            child_bits = ",".join(
                f"{child.token:08x}/{child.key:016x}/len{len(child.payload)}"
                for child in parent.children
            )
            parent_bits.append(f"p{parent.parent_type}/{parent.parent_key:016x}[{child_bits}]")
        return f"{event_loose_key(event)} len={len(frame.payload)} " + " ".join(parent_bits)
    return f"{event_loose_key(event)} len={len(frame.payload)} sha={sha8(frame.payload)}"


def event_label(event: Event) -> str:
    frame = event.frame
    return (
        f"{event.trace_label}[{event.seq_index:03}] {frame_clock(frame)} "
        f"conn={frame.conn_index} order={frame.frame_order if frame.frame_order is not None else '-'} "
        f"ctx={frame.context} {event_shape(event)}"
    )


def parse_int(text: str) -> int:
    return int(text, 0)


def group_by_conn(frames: Iterable[Frame]) -> dict[int, list[Frame]]:
    grouped: dict[int, list[Frame]] = defaultdict(list)
    for frame in frames:
        grouped[frame.conn_index].append(frame)
    return dict(sorted(grouped.items()))


def selected_request_kinds(frames: Iterable[Frame]) -> list[int]:
    kinds: list[int] = []
    for frame in frames:
        envelope = selected_account_envelope(frame)
        if envelope is None or frame.id != 0x08:
            continue
        kinds.append(envelope.kind)
    return kinds


def selected_event_count(frames: Iterable[Frame]) -> int:
    return sum(1 for frame in frames if selected_account_envelope(frame) is not None)


def pick_activity_conn(frames: list[Frame], *, start_kind: int) -> int:
    candidates: list[tuple[int, int, int, int]] = []
    for conn_index, conn_frames in group_by_conn(frames).items():
        kinds = selected_request_kinds(conn_frames)
        if start_kind not in kinds:
            continue
        # Prefer non-login activity streams with a long selected-account corpus.
        first_start = kinds.index(start_kind)
        candidates.append((selected_event_count(conn_frames), -first_start, conn_index, len(kinds)))
    if not candidates:
        raise SystemExit(f"no connection contains selected-account request kind 0x{start_kind:02x}")
    _event_count, _neg_first, conn_index, _request_count = max(candidates)
    return conn_index


def build_trace(
    path: Path,
    *,
    label: str,
    focus: str,
    conn_index: int | None,
    start_kind: int | None,
    start_id: int | None,
    start_direction: str | None,
    start_nth: int,
    include_heartbeats: bool,
) -> Trace:
    if start_kind is not None and start_id is not None:
        raise SystemExit("--start-kind and --start-id are mutually exclusive")
    frames = load_frames(path)
    selected_frames = list(frames)
    if not include_heartbeats:
        selected_frames = [frame for frame in selected_frames if frame.id not in HEARTBEAT_IDS]

    if conn_index is None and focus in ("selected", "conn"):
        if start_kind is None:
            raise SystemExit("--start-kind is required when auto-picking a connection")
        conn_index = pick_activity_conn(selected_frames, start_kind=start_kind)

    if conn_index is not None:
        selected_frames = [frame for frame in selected_frames if frame.conn_index == conn_index]

    if focus == "selected":
        selected_frames = [frame for frame in selected_frames if selected_account_envelope(frame) is not None]
    elif focus == "conn":
        pass
    elif focus == "all":
        if conn_index is not None:
            raise SystemExit("--focus all cannot be combined with --conn")
    else:
        raise AssertionError(focus)

    start_offset = 0
    if start_id is not None:
        matched = 0
        for index, frame in enumerate(selected_frames):
            if frame.id != start_id:
                continue
            if start_direction is not None and frame.direction != start_direction:
                continue
            matched += 1
            if matched == start_nth:
                start_offset = index
                break
        else:
            direction = f" direction={start_direction}" if start_direction else ""
            raise SystemExit(f"{label}: no top-level id 0x{start_id:x}{direction} occurrence #{start_nth}")
    elif start_kind is not None:
        for index, frame in enumerate(selected_frames):
            envelope = selected_account_envelope(frame)
            if envelope is not None and frame.id == 0x08 and envelope.kind == start_kind:
                start_offset = index
                break
        else:
            raise SystemExit(f"{label}: no selected-account request kind 0x{start_kind:02x} in selected window")

    selected_frames = selected_frames[start_offset:]
    events = [Event(label, index, frame) for index, frame in enumerate(selected_frames)]
    return Trace(label=label, path=path, frames=frames, events=events, start_event=events[0] if events else None)


def print_connection_summary(path: Path, frames: list[Frame]) -> None:
    print(f"{path}: frames={len(frames)}")
    for conn_index, conn_frames in group_by_conn(frames).items():
        kinds = selected_request_kinds(conn_frames)
        count_by_id = Counter((frame.direction, frame.id) for frame in conn_frames)
        selected_count = selected_event_count(conn_frames)
        first = conn_frames[0] if conn_frames else None
        last = conn_frames[-1] if conn_frames else None
        print(
            f"  conn{conn_index}: frames={len(conn_frames)} selected_events={selected_count} "
            f"first={frame_clock(first) if first else '-'} last={frame_clock(last) if last else '-'}"
        )
        if kinds:
            rendered = " ".join(f"{kind:02x}" for kind in kinds[:64])
            suffix = "" if len(kinds) <= 64 else f" ... +{len(kinds) - 64}"
            print(f"    selected_client_kinds({len(kinds)}): {rendered}{suffix}")
        id_bits = []
        for (direction, msg_id), count in sorted(count_by_id.items(), key=lambda item: (item[0][0], item[0][1])):
            id_bits.append(f"{direction_label(direction)}:0x{msg_id:x}={count}")
        print(f"    ids: {' '.join(id_bits)}")


def command_summary(args: argparse.Namespace) -> int:
    for path in args.jsonl:
        print_connection_summary(path, load_frames(path))
    return 0


def diff_ranges(left: bytes, right: bytes) -> list[tuple[int, int, int, int]]:
    ranges: list[tuple[int, int, int, int]] = []
    min_len = min(len(left), len(right))
    index = 0
    while index < min_len:
        if left[index] == right[index]:
            index += 1
            continue
        start = index
        while index < min_len and left[index] != right[index]:
            index += 1
        ranges.append((start, index, start, index))
    if len(left) != len(right):
        ranges.append((min_len, len(left), min_len, len(right)))
    return ranges


def hex_window(data: bytes, start: int, end: int, *, limit: int = 32) -> str:
    if start >= end:
        return "<none>"
    value = data[start:end]
    if len(value) <= limit:
        return value.hex()
    keep = max(1, limit // 2)
    return f"{value[:keep].hex()}..{value[-keep:].hex()}"


def common_prefix_len(left: bytes, right: bytes) -> int:
    count = 0
    for l_byte, r_byte in zip(left, right):
        if l_byte != r_byte:
            break
        count += 1
    return count


def common_suffix_len(left: bytes, right: bytes, prefix_len: int) -> int:
    count = 0
    max_count = min(len(left), len(right)) - prefix_len
    while count < max_count and left[len(left) - 1 - count] == right[len(right) - 1 - count]:
        count += 1
    return count


def format_spans(left: bytes, right: bytes, *, max_spans: int) -> list[str]:
    spans = diff_ranges(left, right)
    rendered: list[str] = []
    for left_start, left_end, right_start, right_end in spans[:max_spans]:
        rendered.append(
            f"@0x{left_start:04x} a[{left_end - left_start}]={hex_window(left, left_start, left_end)} "
            f"b[{right_end - right_start}]={hex_window(right, right_start, right_end)}"
        )
    if len(spans) > max_spans:
        rendered.append(f"... +{len(spans) - max_spans} changed spans")
    return rendered


def iter_aligned_words(spans: Sequence[tuple[int, int, int, int]], left: bytes, right: bytes) -> Iterable[tuple[int, bytes, bytes]]:
    seen: set[tuple[int, bytes, bytes]] = set()
    for left_start, left_end, right_start, right_end in spans:
        shared_start = min(left_start, right_start)
        shared_end = max(left_end, right_end)
        word_start = max(0, shared_start - (shared_start % 4))
        word_end = min(min(len(left), len(right)), shared_end + (4 - (shared_end % 4 or 4)))
        for size in (4, 8):
            for offset in range(word_start, max(word_start, word_end - size + 1), 4):
                l_word = left[offset : offset + size]
                r_word = right[offset : offset + size]
                if len(l_word) != size or len(r_word) != size or l_word == r_word:
                    continue
                key = (offset, l_word, r_word)
                if key in seen:
                    continue
                seen.add(key)
                yield offset, l_word, r_word


def is_low_signal_word(word: bytes) -> bool:
    if not word:
        return True
    if len(set(word)) == 1:
        return True
    # Retain small counters such as 00000002; those are relevant in this stream.
    return False


def frame_order_less(frame: Frame, event: Event) -> bool:
    event_order = event.frame.frame_order
    if event_order is None or frame.frame_order is None:
        if frame.frame_ts is None or event.frame.frame_ts is None:
            return False
        return frame.frame_ts < event.frame.frame_ts
    return frame.frame_order < event_order


def search_word(frames: Sequence[Frame], word: bytes, *, before_event: Event | None) -> list[tuple[Frame, int]]:
    hits: list[tuple[Frame, int]] = []
    for frame in frames:
        if before_event is not None and not frame_order_less(frame, before_event):
            continue
        start = 0
        while True:
            offset = frame.payload.find(word, start)
            if offset < 0:
                break
            hits.append((frame, offset))
            if len(hits) >= 25:
                return hits
            start = offset + 1
    return hits


def describe_hit(frame: Frame, offset: int) -> str:
    envelope = selected_account_envelope(frame)
    selected = f" kind=0x{envelope.kind:02x}" if envelope is not None else ""
    return (
        f"{frame_clock(frame)} conn={frame.conn_index} order={frame.frame_order if frame.frame_order is not None else '-'} "
        f"{direction_label(frame.direction)} id=0x{frame.id:x}{selected} +0x{offset:x}"
    )


def correlation_lines(
    left_trace: Trace,
    right_trace: Trace,
    left_event: Event,
    right_event: Event,
    left_body: bytes,
    right_body: bytes,
    *,
    max_words: int,
) -> list[str]:
    spans = diff_ranges(left_body, right_body)
    lines: list[str] = []
    word_count = 0
    for offset, left_word, right_word in iter_aligned_words(spans, left_body, right_body):
        if is_low_signal_word(left_word) and is_low_signal_word(right_word):
            continue
        left_hits = search_word(left_trace.frames, left_word, before_event=left_event)
        right_hits = search_word(right_trace.frames, right_word, before_event=right_event)
        if not left_hits and not right_hits:
            continue
        word_count += 1
        if word_count > max_words:
            lines.append(f"      ... +more recurrent changed words")
            break
        left_first = "; ".join(describe_hit(frame, hit_offset) for frame, hit_offset in left_hits[:2]) or "-"
        right_first = "; ".join(describe_hit(frame, hit_offset) for frame, hit_offset in right_hits[:2]) or "-"
        lines.append(
            f"      body+0x{offset:04x} a={left_word.hex()} prior_hits={len(left_hits)} first={left_first}"
        )
        lines.append(
            f"                 b={right_word.hex()} prior_hits={len(right_hits)} first={right_first}"
        )
    return lines


def selected_counters(events: Sequence[Event]) -> dict[str, Counter[str]]:
    counters: dict[str, Counter[str]] = defaultdict(Counter)
    for event in events:
        envelope = selected_account_envelope(event.frame)
        if envelope is None:
            continue
        role = "req" if event.frame.id == 0x08 else "resp"
        kind = f"{role}:0x{envelope.kind:02x}"
        if len(envelope.body) >= 4:
            counters[f"{kind}:body0"].update([envelope.body[:4].hex()])
        if envelope.trailer:
            counters[f"{kind}:trailer"].update([envelope.trailer.hex()])
        counters[f"{kind}:body_len"].update([str(len(envelope.body))])
    return counters


def print_selected_counter_diff(left: Trace, right: Trace, *, max_items: int) -> None:
    print("selected-account recurring field summary:")
    left_counters = selected_counters(left.events)
    right_counters = selected_counters(right.events)
    for key in sorted(set(left_counters) | set(right_counters)):
        left_items = left_counters.get(key, Counter()).most_common(max_items)
        right_items = right_counters.get(key, Counter()).most_common(max_items)
        if left_items == right_items:
            marker = "="
        else:
            marker = "!"
        left_text = " ".join(f"{value}:{count}" for value, count in left_items) or "-"
        right_text = " ".join(f"{value}:{count}" for value, count in right_items) or "-"
        print(f"  {marker} {key} a=[{left_text}] b=[{right_text}]")


def aligned_pairs(left_events: Sequence[Event], right_events: Sequence[Event]):
    left_keys = [event_loose_key(event) for event in left_events]
    right_keys = [event_loose_key(event) for event in right_events]
    matcher = difflib.SequenceMatcher(a=left_keys, b=right_keys, autojunk=False)
    return matcher.get_opcodes()


def print_sequence_diff(left: Trace, right: Trace, *, limit: int) -> None:
    print("structural sequence diff:")
    shown = 0
    matched = replaced = inserted = deleted = 0
    for tag, i1, i2, j1, j2 in aligned_pairs(left.events, right.events):
        if tag == "equal":
            matched += i2 - i1
            continue
        if tag == "replace":
            replaced += max(i2 - i1, j2 - j1)
        elif tag == "delete":
            deleted += i2 - i1
        elif tag == "insert":
            inserted += j2 - j1
        if shown >= limit:
            continue
        shown += 1
        print(f"  {tag} a[{i1}:{i2}] b[{j1}:{j2}]")
        for event in left.events[i1 : min(i2, i1 + 3)]:
            print(f"    a {event_label(event)}")
        if i2 - i1 > 3:
            print(f"    a ... +{i2 - i1 - 3}")
        for event in right.events[j1 : min(j2, j1 + 3)]:
            print(f"    b {event_label(event)}")
        if j2 - j1 > 3:
            print(f"    b ... +{j2 - j1 - 3}")
    print(f"  totals matched={matched} replaced={replaced} deleted={deleted} inserted={inserted}")


def print_data_diff(
    left: Trace,
    right: Trace,
    *,
    detail_limit: int,
    span_limit: int,
    correlation_limit: int,
) -> None:
    print("matched packet data diff:")
    shown = 0
    exact = changed = 0
    for tag, i1, i2, j1, j2 in aligned_pairs(left.events, right.events):
        if tag != "equal":
            continue
        for left_event, right_event in zip(left.events[i1:i2], right.events[j1:j2]):
            left_label, left_body = body_for_diff(left_event)
            right_label, right_body = body_for_diff(right_event)
            if left_body == right_body and trailer_for_diff(left_event) == trailer_for_diff(right_event):
                exact += 1
                continue
            changed += 1
            if shown >= detail_limit:
                continue
            shown += 1
            prefix = common_prefix_len(left_body, right_body)
            suffix = common_suffix_len(left_body, right_body, prefix)
            print(f"  #{shown}: {event_loose_key(left_event)}")
            print(f"    a {event_label(left_event)}")
            print(f"    b {event_label(right_event)}")
            print(
                f"    {left_label}/{right_label}: a_len={len(left_body)} b_len={len(right_body)} "
                f"common_prefix=0x{prefix:x} common_suffix=0x{suffix:x}"
            )
            for line in format_spans(left_body, right_body, max_spans=span_limit):
                print(f"      {line}")
            left_trailer = trailer_for_diff(left_event)
            right_trailer = trailer_for_diff(right_event)
            if left_trailer != right_trailer:
                print(f"      trailer a={left_trailer.hex() or '<none>'} b={right_trailer.hex() or '<none>'}")
            for line in correlation_lines(
                left,
                right,
                left_event,
                right_event,
                left_body,
                right_body,
                max_words=correlation_limit,
            ):
                print(line)
    print(f"  equal_body_packets={exact} changed_body_packets={changed} shown={min(shown, detail_limit)}")


def byte_diff_count(left: bytes, right: bytes) -> int:
    common = sum(1 for left_byte, right_byte in zip(left, right) if left_byte != right_byte)
    return common + abs(len(left) - len(right))


def print_byte_diffs_for_field(left: bytes, right: bytes, *, field_name: str, byte_limit: int) -> tuple[int, int]:
    total = byte_diff_count(left, right)
    shown = 0
    min_len = min(len(left), len(right))
    for offset in range(min_len):
        if left[offset] == right[offset]:
            continue
        if byte_limit and shown >= byte_limit:
            continue
        print(f"      {field_name}+0x{offset:04x}: a={left[offset]:02x} b={right[offset]:02x}")
        shown += 1
    if len(left) > min_len:
        for offset in range(min_len, len(left)):
            if byte_limit and shown >= byte_limit:
                continue
            print(f"      {field_name}+0x{offset:04x}: a={left[offset]:02x} b=<missing>")
            shown += 1
    elif len(right) > min_len:
        for offset in range(min_len, len(right)):
            if byte_limit and shown >= byte_limit:
                continue
            print(f"      {field_name}+0x{offset:04x}: a=<missing> b={right[offset]:02x}")
            shown += 1
    if byte_limit and total > shown:
        print(f"      ... +{total - shown} byte diffs suppressed by --byte-limit")
    return total, shown


def print_unmatched_event(prefix: str, event: Event, *, byte_limit: int) -> tuple[int, int]:
    print(f"  {prefix} {event_label(event)}")
    total = shown = 0
    for field_name, data in fields_for_byte_diff(event):
        field_total = len(data)
        total += field_total
        limit = field_total if not byte_limit else min(field_total, max(0, byte_limit - shown))
        for offset in range(limit):
            if prefix == "delete":
                print(f"      {field_name}+0x{offset:04x}: a={data[offset]:02x} b=<missing>")
            else:
                print(f"      {field_name}+0x{offset:04x}: a=<missing> b={data[offset]:02x}")
        shown += limit
        if byte_limit and shown >= byte_limit and total > shown:
            print(f"      ... +{total - shown} bytes suppressed by --byte-limit")
            break
    return total, shown


def print_raw_byte_diff(
    left: Trace,
    right: Trace,
    *,
    packet_limit: int,
    byte_limit: int,
    include_unmatched: bool,
) -> None:
    print("raw byte diff:")
    packet_shown = 0
    changed_packets = 0
    equal_packets = 0
    unmatched_packets = 0
    total_byte_diffs = 0
    for tag, i1, i2, j1, j2 in aligned_pairs(left.events, right.events):
        if tag == "equal":
            for left_event, right_event in zip(left.events[i1:i2], right.events[j1:j2]):
                left_fields = fields_for_byte_diff(left_event)
                right_fields = fields_for_byte_diff(right_event)
                changed_fields: list[tuple[str, bytes, bytes, int]] = []
                for (left_name, left_data), (right_name, right_data) in zip(left_fields, right_fields):
                    if left_name != right_name:
                        raise AssertionError(f"field mismatch {left_name!r} != {right_name!r}")
                    count = byte_diff_count(left_data, right_data)
                    if count:
                        changed_fields.append((left_name, left_data, right_data, count))
                if not changed_fields:
                    equal_packets += 1
                    continue
                changed_packets += 1
                total_byte_diffs += sum(count for _name, _left_data, _right_data, count in changed_fields)
                if packet_limit and packet_shown >= packet_limit:
                    continue
                packet_shown += 1
                print(f"  packet #{packet_shown}: {event_loose_key(left_event)}")
                print(f"    a {event_label(left_event)}")
                print(f"    b {event_label(right_event)}")
                for field_name, left_data, right_data, count in changed_fields:
                    print(f"    {field_name}: a_len={len(left_data)} b_len={len(right_data)} byte_diffs={count}")
                    print_byte_diffs_for_field(left_data, right_data, field_name=field_name, byte_limit=byte_limit)
            continue

        if not include_unmatched:
            continue

        for event in left.events[i1:i2]:
            unmatched_packets += 1
            total = sum(len(data) for _name, data in fields_for_byte_diff(event))
            total_byte_diffs += total
            if packet_limit and packet_shown >= packet_limit:
                continue
            packet_shown += 1
            print_unmatched_event("delete", event, byte_limit=byte_limit)
        for event in right.events[j1:j2]:
            unmatched_packets += 1
            total = sum(len(data) for _name, data in fields_for_byte_diff(event))
            total_byte_diffs += total
            if packet_limit and packet_shown >= packet_limit:
                continue
            packet_shown += 1
            print_unmatched_event("insert", event, byte_limit=byte_limit)

    print(
        f"  equal_packets={equal_packets} changed_packets={changed_packets} "
        f"unmatched_packets={unmatched_packets} total_byte_diffs={total_byte_diffs} "
        f"shown_packets={packet_shown}"
    )


@dataclass(frozen=True)
class TraceDelta:
    status: str
    key: str
    byte_diffs: int
    detail: str
    label: str

    def signature(self) -> tuple[str, str, int, str]:
        return (self.status, self.key, self.byte_diffs, self.detail)


def event_field_len(event: Event) -> int:
    return sum(len(data) for _name, data in fields_for_byte_diff(event))


def event_field_diff_summary(event: Event, gold_event: Event) -> tuple[int, str]:
    left_fields = fields_for_byte_diff(event)
    gold_fields = fields_for_byte_diff(gold_event)
    if len(left_fields) != len(gold_fields):
        return event_field_len(event) + event_field_len(gold_event), (
            f"field-count trace={len(left_fields)} gold={len(gold_fields)}"
        )

    parts: list[str] = []
    total = 0
    for (left_name, left_data), (gold_name, gold_data) in zip(left_fields, gold_fields):
        name = left_name if left_name == gold_name else f"{left_name}/{gold_name}"
        count = byte_diff_count(left_data, gold_data)
        if count:
            parts.append(f"{name}:{count}")
            total += count
    if not parts:
        return 0, "exact"
    return total, " ".join(parts)


def deltas_against_gold(trace: Trace, gold: Trace) -> tuple[dict[int, TraceDelta], list[TraceDelta]]:
    deltas: dict[int, TraceDelta] = {}
    extras: list[TraceDelta] = []
    for tag, i1, i2, j1, j2 in aligned_pairs(trace.events, gold.events):
        if tag == "equal":
            for event, gold_event in zip(trace.events[i1:i2], gold.events[j1:j2]):
                byte_diffs, detail = event_field_diff_summary(event, gold_event)
                status = "exact" if byte_diffs == 0 else "changed"
                deltas[gold_event.seq_index] = TraceDelta(
                    status=status,
                    key=event_loose_key(gold_event),
                    byte_diffs=byte_diffs,
                    detail=detail,
                    label=event_label(event),
                )
            continue

        if tag in ("replace", "delete"):
            for event in trace.events[i1:i2]:
                extras.append(
                    TraceDelta(
                        status="extra" if tag == "delete" else "replaced-extra",
                        key=event_loose_key(event),
                        byte_diffs=event_field_len(event),
                        detail="no matching gold packet",
                        label=event_label(event),
                    )
                )
        if tag in ("replace", "insert"):
            trace_keys = " ".join(event_loose_key(event) for event in trace.events[i1:i2]) or "-"
            for gold_event in gold.events[j1:j2]:
                deltas[gold_event.seq_index] = TraceDelta(
                    status="missing" if tag == "insert" else "replaced-missing",
                    key=event_loose_key(gold_event),
                    byte_diffs=event_field_len(gold_event),
                    detail=f"trace keys={trace_keys}",
                    label=event_label(gold_event),
                )
    return deltas, extras


def missing_delta_for(gold_event: Event) -> TraceDelta:
    return TraceDelta(
        status="missing",
        key=event_loose_key(gold_event),
        byte_diffs=event_field_len(gold_event),
        detail="no aligned trace packet",
        label=event_label(gold_event),
    )


def diff_of_diffs_category(candidate: TraceDelta, baseline: TraceDelta) -> str:
    if candidate.status == "exact" and baseline.status == "exact":
        return "both-exact"
    if candidate.status != "exact" and baseline.status == "exact":
        return "candidate-only"
    if candidate.status == "exact" and baseline.status != "exact":
        return "baseline-only"
    if candidate.signature() == baseline.signature():
        return "shared"
    return "different"


def print_diff_of_diffs(
    candidate: Trace,
    baseline: Trace,
    gold: Trace,
    *,
    limit: int,
    extra_limit: int,
) -> None:
    candidate_deltas, candidate_extras = deltas_against_gold(candidate, gold)
    baseline_deltas, baseline_extras = deltas_against_gold(baseline, gold)
    counts: Counter[str] = Counter()
    shown = 0

    print("diff-of-diffs against gold:")
    for gold_event in gold.events:
        candidate_delta = candidate_deltas.get(gold_event.seq_index, missing_delta_for(gold_event))
        baseline_delta = baseline_deltas.get(gold_event.seq_index, missing_delta_for(gold_event))
        category = diff_of_diffs_category(candidate_delta, baseline_delta)
        counts[category] += 1
        if category == "both-exact":
            continue
        if limit and shown >= limit:
            continue
        shown += 1
        print(f"  #{shown}: {category} gold[{gold_event.seq_index:03}] {event_loose_key(gold_event)}")
        print(f"    gold      {event_label(gold_event)}")
        print(
            f"    candidate {candidate_delta.status} byte_diffs={candidate_delta.byte_diffs} "
            f"{candidate_delta.detail}"
        )
        print(f"              {candidate_delta.label}")
        print(
            f"    baseline  {baseline_delta.status} byte_diffs={baseline_delta.byte_diffs} "
            f"{baseline_delta.detail}"
        )
        print(f"              {baseline_delta.label}")

    print(
        "  totals "
        + " ".join(f"{key}={counts[key]}" for key in ("both-exact", "candidate-only", "baseline-only", "shared", "different"))
        + f" shown={shown}"
    )

    for title, extras in (("candidate extras", candidate_extras), ("baseline extras", baseline_extras)):
        if not extras:
            continue
        print(f"  {title}: total={len(extras)}")
        for extra in extras[:extra_limit]:
            print(f"    {extra.status} {extra.key} bytes={extra.byte_diffs} {extra.label}")
        if len(extras) > extra_limit:
            print(f"    ... +{len(extras) - extra_limit}")


def print_header(left: Trace, right: Trace) -> None:
    print(f"a={left.label} path={left.path} events={len(left.events)}")
    if left.start_event is not None:
        print(f"  start: {event_label(left.start_event)}")
    print(f"b={right.label} path={right.path} events={len(right.events)}")
    if right.start_event is not None:
        print(f"  start: {event_label(right.start_event)}")
    print()


def command_compare(args: argparse.Namespace) -> int:
    start_id = parse_int(args.start_id) if args.start_id else None
    start_kind = None if start_id is not None else (parse_int(args.start_kind) if args.start_kind else None)
    start_direction = parse_direction(args.start_direction)
    if args.start_nth < 1:
        raise SystemExit("--start-nth must be >= 1")
    left = build_trace(
        args.left,
        label=args.left_label,
        focus=args.focus,
        conn_index=args.left_conn,
        start_kind=start_kind,
        start_id=start_id,
        start_direction=start_direction,
        start_nth=args.start_nth,
        include_heartbeats=args.include_heartbeats,
    )
    right = build_trace(
        args.right,
        label=args.right_label,
        focus=args.focus,
        conn_index=args.right_conn,
        start_kind=start_kind,
        start_id=start_id,
        start_direction=start_direction,
        start_nth=args.start_nth,
        include_heartbeats=args.include_heartbeats,
    )
    print_header(left, right)
    print_sequence_diff(left, right, limit=args.sequence_limit)
    print()
    print_selected_counter_diff(left, right, max_items=args.counter_items)
    print()
    print_data_diff(
        left,
        right,
        detail_limit=args.detail_limit,
        span_limit=args.span_limit,
        correlation_limit=args.correlation_limit,
    )
    return 0


def command_bytes(args: argparse.Namespace) -> int:
    start_id = parse_int(args.start_id) if args.start_id else None
    start_kind = None if start_id is not None else (parse_int(args.start_kind) if args.start_kind else None)
    start_direction = parse_direction(args.start_direction)
    if args.start_nth < 1:
        raise SystemExit("--start-nth must be >= 1")
    left = build_trace(
        args.left,
        label=args.left_label,
        focus=args.focus,
        conn_index=args.left_conn,
        start_kind=start_kind,
        start_id=start_id,
        start_direction=start_direction,
        start_nth=args.start_nth,
        include_heartbeats=args.include_heartbeats,
    )
    right = build_trace(
        args.right,
        label=args.right_label,
        focus=args.focus,
        conn_index=args.right_conn,
        start_kind=start_kind,
        start_id=start_id,
        start_direction=start_direction,
        start_nth=args.start_nth,
        include_heartbeats=args.include_heartbeats,
    )
    print_header(left, right)
    print_raw_byte_diff(
        left,
        right,
        packet_limit=args.packet_limit,
        byte_limit=args.byte_limit,
        include_unmatched=args.include_unmatched,
    )
    return 0


def command_diff_of_diffs(args: argparse.Namespace) -> int:
    start_id = parse_int(args.start_id) if args.start_id else None
    start_kind = None if start_id is not None else (parse_int(args.start_kind) if args.start_kind else None)
    start_direction = parse_direction(args.start_direction)
    if args.start_nth < 1:
        raise SystemExit("--start-nth must be >= 1")
    candidate = build_trace(
        args.candidate,
        label=args.candidate_label,
        focus=args.focus,
        conn_index=args.candidate_conn,
        start_kind=start_kind,
        start_id=start_id,
        start_direction=start_direction,
        start_nth=args.start_nth,
        include_heartbeats=args.include_heartbeats,
    )
    baseline = build_trace(
        args.baseline,
        label=args.baseline_label,
        focus=args.focus,
        conn_index=args.baseline_conn,
        start_kind=start_kind,
        start_id=start_id,
        start_direction=start_direction,
        start_nth=args.start_nth,
        include_heartbeats=args.include_heartbeats,
    )
    gold = build_trace(
        args.gold,
        label=args.gold_label,
        focus=args.focus,
        conn_index=args.gold_conn,
        start_kind=start_kind,
        start_id=start_id,
        start_direction=start_direction,
        start_nth=args.start_nth,
        include_heartbeats=args.include_heartbeats,
    )
    print(f"candidate={candidate.label} path={candidate.path} events={len(candidate.events)}")
    if candidate.start_event is not None:
        print(f"  start: {event_label(candidate.start_event)}")
    print(f"baseline={baseline.label} path={baseline.path} events={len(baseline.events)}")
    if baseline.start_event is not None:
        print(f"  start: {event_label(baseline.start_event)}")
    print(f"gold={gold.label} path={gold.path} events={len(gold.events)}")
    if gold.start_event is not None:
        print(f"  start: {event_label(gold.start_event)}")
    print()
    print_diff_of_diffs(candidate, baseline, gold, limit=args.limit, extra_limit=args.extra_limit)
    return 0


def parse_direction(text: str | None) -> str | None:
    if text is None:
        return None
    if text in ("client_to_server", "c2s", "C>S"):
        return "client_to_server"
    if text in ("server_to_client", "s2c", "S>C"):
        return "server_to_client"
    raise argparse.ArgumentTypeError(f"unknown direction {text!r}")


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)

    summary = subparsers.add_parser("summary", help="summarize connections and selected-account streams")
    summary.add_argument("jsonl", type=Path, nargs="+")
    summary.set_defaults(func=command_summary)

    compare = subparsers.add_parser("compare", help="compare two traces from a structural start point")
    compare.add_argument("left", type=Path)
    compare.add_argument("right", type=Path)
    compare.add_argument("--left-label", default="a")
    compare.add_argument("--right-label", default="b")
    compare.add_argument("--focus", choices=("selected", "conn", "all"), default="selected")
    compare.add_argument("--left-conn", type=int, help="connection index for the left trace; auto-picked by default")
    compare.add_argument("--right-conn", type=int, help="connection index for the right trace; auto-picked by default")
    compare.add_argument(
        "--start-kind",
        default="0x03",
        help="selected-account client request kind to start at; empty string disables selected start trimming",
    )
    compare.add_argument(
        "--start-id",
        default="",
        help="top-level BAP packet id to start at, e.g. 0x10; mutually exclusive with --start-kind",
    )
    compare.add_argument(
        "--start-direction",
        choices=("client_to_server", "server_to_client", "c2s", "s2c", "C>S", "S>C"),
        help="optional direction filter for --start-id",
    )
    compare.add_argument("--start-nth", type=int, default=1, help="1-based occurrence for --start-id")
    compare.add_argument("--include-heartbeats", action="store_true", help="include 0xfa/0xfb in non-selected focus modes")
    compare.add_argument("--sequence-limit", type=int, default=20, help="maximum non-equal sequence hunks to print")
    compare.add_argument("--detail-limit", type=int, default=24, help="maximum matched packet body diffs to print")
    compare.add_argument("--span-limit", type=int, default=8, help="maximum byte spans per body diff")
    compare.add_argument("--correlation-limit", type=int, default=4, help="maximum recurrent changed words per body diff")
    compare.add_argument("--counter-items", type=int, default=6, help="maximum recurring summary values per selected field")
    compare.set_defaults(func=command_compare)

    bytes_command = subparsers.add_parser("bytes", help="print raw byte diffs for aligned trace packets")
    bytes_command.add_argument("left", type=Path)
    bytes_command.add_argument("right", type=Path)
    bytes_command.add_argument("--left-label", default="a")
    bytes_command.add_argument("--right-label", default="b")
    bytes_command.add_argument("--focus", choices=("selected", "conn", "all"), default="selected")
    bytes_command.add_argument("--left-conn", type=int, help="connection index for the left trace; auto-picked by default")
    bytes_command.add_argument("--right-conn", type=int, help="connection index for the right trace; auto-picked by default")
    bytes_command.add_argument(
        "--start-kind",
        default="0x03",
        help="selected-account client request kind to start at; empty string disables selected start trimming",
    )
    bytes_command.add_argument(
        "--start-id",
        default="",
        help="top-level BAP packet id to start at, e.g. 0x10; mutually exclusive with --start-kind",
    )
    bytes_command.add_argument(
        "--start-direction",
        choices=("client_to_server", "server_to_client", "c2s", "s2c", "C>S", "S>C"),
        help="optional direction filter for --start-id",
    )
    bytes_command.add_argument("--start-nth", type=int, default=1, help="1-based occurrence for --start-id")
    bytes_command.add_argument("--include-heartbeats", action="store_true", help="include 0xfa/0xfb in non-selected focus modes")
    bytes_command.add_argument("--include-unmatched", action="store_true", help="print inserted/deleted packets as missing-side bytes")
    bytes_command.add_argument("--packet-limit", type=int, default=0, help="maximum changed packets to print; 0 means unlimited")
    bytes_command.add_argument("--byte-limit", type=int, default=0, help="maximum byte diffs to print per packet; 0 means unlimited")
    bytes_command.set_defaults(func=command_bytes)

    dod = subparsers.add_parser(
        "diff-of-diffs",
        help="compare candidate-vs-gold deltas against baseline-vs-gold deltas",
    )
    dod.add_argument("candidate", type=Path, help="new trace, for example a v2 server run")
    dod.add_argument("baseline", type=Path, help="baseline trace, for example the v1 replay server run")
    dod.add_argument("gold", type=Path, help="gold/reference retail capture")
    dod.add_argument("--candidate-label", default="candidate")
    dod.add_argument("--baseline-label", default="baseline")
    dod.add_argument("--gold-label", default="gold")
    dod.add_argument("--focus", choices=("selected", "conn", "all"), default="selected")
    dod.add_argument("--candidate-conn", type=int, help="connection index for the candidate trace; auto-picked by default")
    dod.add_argument("--baseline-conn", type=int, help="connection index for the baseline trace; auto-picked by default")
    dod.add_argument("--gold-conn", type=int, help="connection index for the gold trace; auto-picked by default")
    dod.add_argument(
        "--start-kind",
        default="0x03",
        help="selected-account client request kind to start at; empty string disables selected start trimming",
    )
    dod.add_argument(
        "--start-id",
        default="",
        help="top-level BAP packet id to start at, e.g. 0x10; mutually exclusive with --start-kind",
    )
    dod.add_argument(
        "--start-direction",
        choices=("client_to_server", "server_to_client", "c2s", "s2c", "C>S", "S>C"),
        help="optional direction filter for --start-id",
    )
    dod.add_argument("--start-nth", type=int, default=1, help="1-based occurrence for --start-id")
    dod.add_argument("--include-heartbeats", action="store_true", help="include 0xfa/0xfb in non-selected focus modes")
    dod.add_argument("--limit", type=int, default=40, help="maximum non-exact gold packets to print; 0 means unlimited")
    dod.add_argument("--extra-limit", type=int, default=10, help="maximum unmatched extra packets per side to print")
    dod.set_defaults(func=command_diff_of_diffs)

    return parser.parse_args()


def main() -> int:
    args = parse_args()
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
