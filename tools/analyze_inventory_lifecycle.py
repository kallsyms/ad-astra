#!/usr/bin/env python3
"""Correlate inventory runtime-row creation, 0x0193 item actions, and selected refs."""

from __future__ import annotations

import argparse
from dataclasses import dataclass, field
import hashlib
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_bap7b_capture import parse_bap7b_payload  # noqa: E402
from diff_bap_capture import (  # noqa: E402
    Frame,
    frame_clock,
    generated_request_token,
    generated_response,
    load_frames,
    parse_time_hms,
    selected_account_envelope,
)
from summarize_runtime_rows import (  # noqa: E402
    COMPACT_KIND_BIT,
    COMPACT_KIND_WIDTH,
    RUNTIME_KEY_BIT,
    TAIL_SELECTOR_OFFSET,
)
from summarize_selected_refs import (  # noqa: E402
    BIAS16,
    SELECTED_KEY,
    SELECTED_TOKEN,
    RawSelectedRefHit,
    SelectedRefEntry,
    iter_selected_bodies,
    parse_selected_refs,
    scan_raw_selected_refs,
)


RUNTIME_TOKEN = 0x0EB6AC38
GENERATED_ITEM_ACTION = 0x0193


@dataclass(frozen=True)
class RuntimeCreate:
    frame: Frame
    sequence: int
    child_index: int
    key: int
    body: bytes
    kind: int | None
    tail: int | None
    embedded_key_match: bool | None
    selected_entry: SelectedRefEntry | None = None


@dataclass(frozen=True)
class ItemAction:
    request: Frame
    key: int
    tail: int
    p0_lengths: tuple[int, ...]
    selected_contexts: tuple[int, ...]
    selected_entries: tuple[SelectedRefEntry, ...]


@dataclass
class Lifecycle:
    create: RuntimeCreate
    actions: list[ItemAction] = field(default_factory=list)
    later_hit: RawSelectedRefHit | None = None


@dataclass(frozen=True)
class ClientKeyHit:
    frame: Frame
    key: int
    offset: int
    endian: str


@dataclass(frozen=True)
class ClientKindHit:
    frame: Frame
    kind: int
    body_offset: int
    endian: str
    selected_account_kind: int
    body_len: int


@dataclass(frozen=True)
class SelectedChildKeyHit:
    frame: Frame
    sequence: int
    child_index: int
    key: int
    offset: int
    endian: str
    payload_len: int


@dataclass(frozen=True)
class SelectedRefTimelineHit:
    frame: Frame
    sequence: int
    child_index: int
    payload_len: int
    source: str
    match: str
    slot: int | None
    kind: int | None
    key: int | None
    meta: tuple[int | None, int | None, int | None]
    start_bit: int
    end_bit: int


def parse_int(text: str) -> int:
    return int(text, 0)


def read_msb_uint_at(data: bytes, bit: int, width: int) -> int:
    value = 0
    for offset in range(width):
        pos = bit + offset
        value = (value << 1) | ((data[pos // 8] >> (7 - pos % 8)) & 1)
    return value


def runtime_kind(body: bytes) -> int | None:
    if len(body) * 8 < COMPACT_KIND_BIT + COMPACT_KIND_WIDTH:
        return None
    return read_msb_uint_at(body, COMPACT_KIND_BIT, COMPACT_KIND_WIDTH)


def runtime_embedded_key(body: bytes) -> int | None:
    if len(body) * 8 < RUNTIME_KEY_BIT + 64:
        return None
    return read_msb_uint_at(body, RUNTIME_KEY_BIT, 64)


def runtime_tail(body: bytes) -> int | None:
    if len(body) < TAIL_SELECTOR_OFFSET + 2:
        return None
    return int.from_bytes(body[TAIL_SELECTOR_OFFSET : TAIL_SELECTOR_OFFSET + 2], "big")


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def payload_bytes(frame: Frame) -> bytes:
    return frame.payload


def selected_entries_from_payload(payload: bytes) -> list[SelectedRefEntry]:
    try:
        _, entries, _ = parse_selected_refs(payload)
    except (EOFError, ValueError):
        return []
    return entries


def selected_entries_for_key(entries: list[SelectedRefEntry], key: int) -> list[SelectedRefEntry]:
    return [entry for entry in entries if entry.key == key]


def iter_resource_children(frame: Frame):
    if frame.id != 0x7B:
        return
    for parent in frame.parents:
        for child in parent.children:
            yield parent, child


def collect_selected_entries_by_context(frames: list[Frame]) -> dict[int, list[SelectedRefEntry]]:
    out: dict[int, list[SelectedRefEntry]] = {}
    for frame in frames:
        if frame.id != 0x7B or frame.direction != "server_to_client":
            continue
        entries: list[SelectedRefEntry] = []
        for _, child in iter_resource_children(frame) or []:
            if child.token == SELECTED_TOKEN and child.key == SELECTED_KEY:
                entries.extend(selected_entries_from_payload(child.payload))
        if entries:
            out.setdefault(frame.context, []).extend(entries)
    return out


def collect_runtime_creates(
    frames: list[Frame],
    selected_by_context: dict[int, list[SelectedRefEntry]],
    *,
    kind_min: int,
    kind_max: int,
    length: int,
) -> dict[int, RuntimeCreate]:
    creates: dict[int, RuntimeCreate] = {}
    for frame in frames:
        if frame.id != 0x7B or frame.direction != "server_to_client":
            continue
        for parent, child in iter_resource_children(frame) or []:
            if child.token != RUNTIME_TOKEN:
                continue
            if length > 0 and len(child.payload) != length:
                continue
            kind = runtime_kind(child.payload)
            if kind is None or not (kind_min <= kind <= kind_max):
                continue
            embedded = runtime_embedded_key(child.payload)
            key_match = None if embedded is None else embedded == child.key
            selected_entry = None
            for entry in selected_by_context.get(frame.context, []):
                if entry.key == child.key:
                    selected_entry = entry
                    break
            creates[child.key] = RuntimeCreate(
                frame=frame,
                sequence=parent.sequence,
                child_index=child.child_index,
                key=child.key,
                body=child.payload,
                kind=kind,
                tail=runtime_tail(child.payload),
                embedded_key_match=key_match,
                selected_entry=selected_entry,
            )
    return creates


def parse_item_action_request(frame: Frame) -> tuple[int, int] | None:
    payload = payload_bytes(frame)
    if frame.id != 0x0A or len(payload) != 11:
        return None
    if generated_request_token(frame) != GENERATED_ITEM_ACTION:
        return None
    key = int.from_bytes(payload[2:10], "big")
    return key, payload[10]


def collect_item_actions(frames: list[Frame]) -> list[ItemAction]:
    actions: list[ItemAction] = []
    index_by_order = {id(frame): index for index, frame in enumerate(frames)}
    for frame in frames:
        parsed = parse_item_action_request(frame)
        if parsed is None:
            continue
        key, tail = parsed
        start_index = index_by_order[id(frame)]
        p0_lengths: list[int] = []
        selected_contexts: list[int] = []
        selected_entries: list[SelectedRefEntry] = []
        for response in frames[start_index + 1 :]:
            if response.direction != "server_to_client":
                continue
            status = generated_response(response)
            if status is not None and status[0] == GENERATED_ITEM_ACTION:
                break
            if response.id != 0x7B:
                continue
            for parent, child in iter_resource_children(response) or []:
                if parent.parent_type == 0 and child.token == 0x30D274D2:
                    p0_lengths.append(len(child.payload))
                if child.token == SELECTED_TOKEN and child.key == SELECTED_KEY:
                    selected_contexts.append(response.context)
                    selected_entries.extend(selected_entries_from_payload(child.payload))
        actions.append(
            ItemAction(
                request=frame,
                key=key,
                tail=tail,
                p0_lengths=tuple(p0_lengths),
                selected_contexts=tuple(selected_contexts),
                selected_entries=tuple(selected_entries),
            )
        )
    return actions


def collect_later_hits(path: Path, context: int, keys: set[int]) -> dict[int, RawSelectedRefHit]:
    hits_by_key: dict[int, RawSelectedRefHit] = {}
    for selected_context, _, body in iter_selected_bodies(path, {context}):
        if selected_context != context:
            continue
        hits = scan_raw_selected_refs(
            body,
            keys,
            kind_min=0x8000,
            kind_max=0x9FFF,
            show_invalid=False,
        )
        for hit in hits:
            hits_by_key[hit.key] = hit
    return hits_by_key


def collect_client_key_hits(frames: list[Frame], keys: set[int]) -> list[ClientKeyHit]:
    needles: list[tuple[int, bytes, str]] = []
    for key in sorted(keys):
        needles.append((key, key.to_bytes(8, "big"), "be"))
        needles.append((key, key.to_bytes(8, "little"), "le"))

    hits: list[ClientKeyHit] = []
    for frame in frames:
        if frame.direction != "client_to_server":
            continue
        for key, needle, endian in needles:
            start = 0
            while True:
                offset = frame.payload.find(needle, start)
                if offset < 0:
                    break
                hits.append(ClientKeyHit(frame=frame, key=key, offset=offset, endian=endian))
                start = offset + 1
    return hits


def collect_client_kind_incident_hits(
    frames: list[Frame],
    kinds: set[int],
    *,
    selected_account_kind: int,
) -> list[ClientKindHit]:
    needles: list[tuple[int, bytes, str]] = []
    for kind in sorted(kinds):
        needles.append((kind, kind.to_bytes(2, "big"), "be"))
        needles.append((kind, kind.to_bytes(2, "little"), "le"))

    hits: list[ClientKindHit] = []
    for frame in frames:
        if frame.direction != "client_to_server" or frame.id != 0x08:
            continue
        envelope = selected_account_envelope(frame)
        if envelope is None or envelope.kind != selected_account_kind:
            continue
        for kind, needle, endian in needles:
            start = 0
            while True:
                offset = envelope.body.find(needle, start)
                if offset < 0:
                    break
                hits.append(
                    ClientKindHit(
                        frame=frame,
                        kind=kind,
                        body_offset=offset,
                        endian=endian,
                        selected_account_kind=envelope.kind,
                        body_len=len(envelope.body),
                    )
                )
                start = offset + 1
    return hits


def collect_selected_child_key_hits(
    frames: list[Frame],
    keys: set[int],
) -> list[SelectedChildKeyHit]:
    needles: list[tuple[int, bytes, str]] = []
    for key in sorted(keys):
        needles.append((key, key.to_bytes(8, "big"), "be"))
        needles.append((key, key.to_bytes(8, "little"), "le"))

    hits: list[SelectedChildKeyHit] = []
    for frame in frames:
        if frame.direction != "server_to_client" or frame.id != 0x7B:
            continue
        for parent, child in iter_resource_children(frame) or []:
            if child.token != SELECTED_TOKEN or child.key != SELECTED_KEY:
                continue
            for key, needle, endian in needles:
                start = 0
                while True:
                    offset = child.payload.find(needle, start)
                    if offset < 0:
                        break
                    hits.append(
                        SelectedChildKeyHit(
                            frame=frame,
                            sequence=parent.sequence,
                            child_index=child.child_index,
                            key=key,
                            offset=offset,
                            endian=endian,
                            payload_len=len(child.payload),
                        )
                    )
                    start = offset + 1
    return hits


def collect_selected_ref_timeline(
    frames: list[Frame],
    keys: set[int],
    *,
    slots_by_key: dict[int, set[int]],
    kind_min: int,
    kind_max: int,
) -> dict[int, list[SelectedRefTimelineHit]]:
    out: dict[int, list[SelectedRefTimelineHit]] = {key: [] for key in keys}
    keys_by_slot: dict[int, set[int]] = {}
    for key, slots in slots_by_key.items():
        for slot in slots:
            keys_by_slot.setdefault(slot, set()).add(key)
    for frame in frames:
        if frame.direction != "server_to_client" or frame.id != 0x7B:
            continue
        for parent, child in iter_resource_children(frame) or []:
            if child.token != SELECTED_TOKEN or child.key != SELECTED_KEY:
                continue
            structured_hits = False
            try:
                _, entries, _ = parse_selected_refs(child.payload)
            except (EOFError, ValueError):
                entries = []
            for entry in entries:
                matched_keys: set[int] = set()
                match = "key"
                if entry.key in keys:
                    matched_keys.add(entry.key)
                if entry.slot in keys_by_slot:
                    matched_keys.update(keys_by_slot[entry.slot])
                    if entry.key not in keys:
                        match = "slot"
                    elif entry.key in keys_by_slot[entry.slot]:
                        match = "key+slot"
                if not matched_keys:
                    continue
                structured_hits = True
                for matched_key in matched_keys:
                    out.setdefault(matched_key, []).append(
                        SelectedRefTimelineHit(
                            frame=frame,
                            sequence=parent.sequence,
                            child_index=child.child_index,
                            payload_len=len(child.payload),
                            source="structured",
                            match=match,
                            slot=entry.slot,
                            kind=entry.kind,
                            key=entry.key,
                            meta=entry.meta,
                            start_bit=entry.start_bit,
                            end_bit=entry.end_bit,
                        )
                    )
            if structured_hits:
                continue
            for hit in scan_raw_selected_refs(
                child.payload,
                keys,
                kind_min=kind_min,
                kind_max=kind_max,
                show_invalid=False,
            ):
                out.setdefault(hit.key, []).append(
                    SelectedRefTimelineHit(
                        frame=frame,
                        sequence=parent.sequence,
                        child_index=child.child_index,
                        payload_len=len(child.payload),
                        source="raw",
                        match="key",
                        slot=None,
                        kind=hit.kind,
                        key=hit.key,
                        meta=hit.meta,
                        start_bit=hit.bit,
                        end_bit=hit.end_bit,
                    )
                )
    return out


def fmt_kind(kind: int | None) -> str:
    if kind is None:
        return "-"
    return f"0x{kind:04x}/{kind - BIAS16}"


def fmt_meta(entry: SelectedRefEntry | RawSelectedRefHit | None) -> str:
    if entry is None:
        return "-"
    return ",".join("-" if value is None else str(value) for value in entry.meta)


def fmt_slot(entry: SelectedRefEntry | None) -> str:
    return "-" if entry is None else str(entry.slot)


def fmt_action(action: ItemAction, key: int) -> str:
    touched = [
        f"slot{entry.slot}:{fmt_meta(entry)}"
        for entry in action.selected_entries
        if entry.key == key or any(value is not None for value in entry.meta)
    ]
    if len(touched) > 6:
        touched = touched[:6] + [f"+{len(touched) - 6}"]
    contexts = ",".join(str(context) for context in action.selected_contexts) or "-"
    p0 = ",".join(str(length) for length in action.p0_lengths) or "-"
    return (
        f"{frame_clock(action.request)} ctx={action.request.context} p0_len={p0} "
        f"selected_ctx={contexts} touched={' '.join(touched) or '-'}"
    )


def fmt_client_key_hit(hit: ClientKeyHit) -> str:
    frame = hit.frame
    token = generated_request_token(frame)
    token_text = "-" if token is None else f"0x{token:04x}"
    preview = frame.payload[:24].hex()
    if len(frame.payload) > 24:
        preview += "..."
    return (
        f"{frame_clock(frame)} conn={frame.conn_index} frame_order={frame.frame_order} "
        f"id=0x{frame.id:02x} ctx={frame.context} token={token_text} "
        f"key=0x{hit.key:016x} offset=0x{hit.offset:x} endian={hit.endian} "
        f"payload_len={len(frame.payload)} payload_head={preview}"
    )


def fmt_selected_child_key_hit(hit: SelectedChildKeyHit, lifecycle: Lifecycle) -> str:
    if hit.frame.context == lifecycle.create.frame.context:
        relation = "create_selected"
    elif any(hit.frame.context in action.selected_contexts for action in lifecycle.actions):
        relation = "action_selected"
    else:
        relation = "selected_other"
    return (
        f"{frame_clock(hit.frame)} ctx={hit.frame.context} seq=0x{hit.sequence:x} "
        f"child={hit.child_index} relation={relation} key=0x{hit.key:016x} "
        f"offset=0x{hit.offset:x} endian={hit.endian} payload_len={hit.payload_len}"
    )


def fmt_key_short(key: int) -> str:
    return f"0x{key:016x}"


def fmt_action_times(actions: list[ItemAction]) -> str:
    if not actions:
        return "-"
    return ",".join(frame_clock(action.request) for action in actions)


def fmt_client_hit_summary(hits: list[ClientKeyHit]) -> str:
    if not hits:
        return "-"
    parts: list[str] = []
    for hit in hits:
        token = generated_request_token(hit.frame)
        token_text = "-" if token is None else f"0x{token:04x}"
        parts.append(
            f"{frame_clock(hit.frame)}:{token_text}:off0x{hit.offset:x}:{hit.endian}"
        )
    return ",".join(parts)


def fmt_selected_timeline_hit(hit: SelectedRefTimelineHit, lifecycle: Lifecycle) -> str:
    if hit.frame.context == lifecycle.create.frame.context:
        relation = "create"
    elif any(hit.frame.context in action.selected_contexts for action in lifecycle.actions):
        relation = "0x0193_response"
    else:
        relation = "other"
    slot = "-" if hit.slot is None else str(hit.slot)
    key = "-" if hit.key is None else f"0x{hit.key:016x}"
    return (
        f"{frame_clock(hit.frame)} ctx={hit.frame.context} seq=0x{hit.sequence:x} "
        f"child={hit.child_index} relation={relation} source={hit.source} match={hit.match} "
        f"slot={slot} kind={fmt_kind(hit.kind)} key={key} meta={fmt_meta(hit)} "
        f"bit=0x{hit.start_bit:x}..0x{hit.end_bit:x} payload_len={hit.payload_len}"
    )


def hit_in_create_window(create: RuntimeCreate, hit: ClientKindHit, window_seconds: float | None) -> bool:
    if hit.frame.frame_ts is None or create.frame.frame_ts is None:
        return True
    delta = hit.frame.frame_ts - create.frame.frame_ts
    if delta < 0:
        return False
    return window_seconds is None or delta <= window_seconds


def fmt_client_kind_hit_summary(
    create: RuntimeCreate,
    hits: list[ClientKindHit],
    *,
    window_seconds: float | None,
) -> str:
    filtered = [hit for hit in hits if hit_in_create_window(create, hit, window_seconds)]
    if not filtered:
        return "-"
    parts: list[str] = []
    for hit in filtered:
        parts.append(
            f"{frame_clock(hit.frame)}:kind0x{hit.selected_account_kind:02x}:"
            f"body0x{hit.body_offset:x}:{hit.endian}:len{hit.body_len}"
        )
    return ",".join(parts)


def fmt_client_kind_hit(hit: ClientKindHit, create: RuntimeCreate, *, window_seconds: float | None) -> str:
    if hit.frame.frame_ts is None or create.frame.frame_ts is None:
        relation = "time_unknown"
    elif hit.frame.frame_ts >= create.frame.frame_ts:
        delta = hit.frame.frame_ts - create.frame.frame_ts
        if window_seconds is None or delta <= window_seconds:
            relation = f"after_create+{delta:.3f}s"
        else:
            relation = f"after_create_outside_window+{delta:.3f}s"
    else:
        relation = "before_create"
    return (
        f"{frame_clock(hit.frame)} conn={hit.frame.conn_index} frame_order={hit.frame.frame_order} "
        f"ctx={hit.frame.context} sa_kind=0x{hit.selected_account_kind:02x} "
        f"item_kind={fmt_kind(hit.kind)} body_offset=0x{hit.body_offset:x} "
        f"endian={hit.endian} body_len={hit.body_len} relation={relation}"
    )


def print_summary(
    lifecycles: list[Lifecycle],
    client_hits_by_key: dict[int, list[ClientKeyHit]],
    client_kind_hits_by_kind: dict[int, list[ClientKindHit]],
    *,
    client_kind_window_seconds: float | None,
) -> None:
    header = (
        "time ctx key kind slot create_meta later_meta "
        "actions action_times client_key_hits client_kind_incident_hits"
    )
    print(header)
    for lifecycle in lifecycles:
        create = lifecycle.create
        print(
            f"{frame_clock(create.frame)} {create.frame.context} {fmt_key_short(create.key)} "
            f"{fmt_kind(create.kind)} {fmt_slot(create.selected_entry)} "
            f"{fmt_meta(create.selected_entry)} {fmt_meta(lifecycle.later_hit)} "
            f"{len(lifecycle.actions)} {fmt_action_times(lifecycle.actions)} "
            f"{fmt_client_hit_summary(client_hits_by_key.get(create.key, []))} "
            f"{fmt_client_kind_hit_summary(create, client_kind_hits_by_kind.get(create.kind or -1, []), window_seconds=client_kind_window_seconds)}"
        )


def print_lifecycle(
    lifecycle: Lifecycle,
    selected_hits_by_key: dict[int, list[SelectedChildKeyHit]] | None = None,
    client_kind_hits_by_kind: dict[int, list[ClientKindHit]] | None = None,
    client_kind_window_seconds: float | None = None,
    selected_ref_timeline: dict[int, list[SelectedRefTimelineHit]] | None = None,
) -> None:
    create = lifecycle.create
    entry = create.selected_entry
    print(
        f"{frame_clock(create.frame)} ctx={create.frame.context} seq=0x{create.sequence:x} "
        f"key=0x{create.key:016x} kind={fmt_kind(create.kind)} tail16="
        f"{'-' if create.tail is None else f'0x{create.tail:04x}'} "
        f"slot={fmt_slot(entry)} create_meta={fmt_meta(entry)} "
        f"runtime_sha={sha8(create.body)} embedded_key_match={create.embedded_key_match}"
    )
    if lifecycle.later_hit is not None:
        hit = lifecycle.later_hit
        print(
            f"  later_full kind={fmt_kind(hit.kind)} meta={fmt_meta(hit)} "
            f"bit=0x{hit.bit:x}..0x{hit.end_bit:x}"
        )
    else:
        print("  later_full -")
    if lifecycle.actions:
        for action in lifecycle.actions:
            print(f"  0x0193 {fmt_action(action, create.key)}")
    else:
        print("  0x0193 -")
    if selected_hits_by_key is not None:
        hits = selected_hits_by_key.get(create.key, [])
        print("  selected_child_key_hits:")
        if not hits:
            print("    -")
        for hit in hits:
            print(f"    {fmt_selected_child_key_hit(hit, lifecycle)}")
    if client_kind_hits_by_kind is not None:
        hits = client_kind_hits_by_kind.get(create.kind or -1, [])
        print("  client_kind_incident_hits:")
        if not hits:
            print("    -")
        for hit in hits:
            print(f"    {fmt_client_kind_hit(hit, create, window_seconds=client_kind_window_seconds)}")
    if selected_ref_timeline is not None:
        hits = selected_ref_timeline.get(create.key, [])
        print("  selected_ref_timeline:")
        if not hits:
            print("    -")
        for hit in hits:
            print(f"    {fmt_selected_timeline_hit(hit, lifecycle)}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path)
    parser.add_argument("--kind-min", type=parse_int, default=0x8000)
    parser.add_argument("--kind-max", type=parse_int, default=0x9FFF)
    parser.add_argument(
        "--length",
        type=parse_int,
        default=155,
        help="runtime row payload length to keep; pass 0 to accept all lengths",
    )
    parser.add_argument("--key", action="append", type=parse_int)
    parser.add_argument("--kind", action="append", type=parse_int)
    parser.add_argument(
        "--start",
        help="only include runtime rows created at or after HH:MM:SS[.sss]",
    )
    parser.add_argument(
        "--end",
        help="only include runtime rows created at or before HH:MM:SS[.sss]",
    )
    parser.add_argument("--only-targeted", action="store_true")
    parser.add_argument("--only-untargeted", action="store_true")
    parser.add_argument(
        "--only-created-with-selected-entry",
        action="store_true",
        help="only include runtime rows whose creation context also contains a selected-reference entry",
    )
    parser.add_argument("--later-full-jsonl", type=Path)
    parser.add_argument("--later-context", type=parse_int, default=2)
    parser.add_argument(
        "--summary",
        action="store_true",
        help="print one compact row per lifecycle instead of verbose per-item blocks",
    )
    parser.add_argument(
        "--scan-client-key-payloads",
        action="store_true",
        help="scan all client-to-server BAP payloads for selected runtime item keys",
    )
    parser.add_argument(
        "--scan-client-kind-incidents",
        action="store_true",
        help="scan client selected-account kind-0x12 incident bodies for selected compact item kinds",
    )
    parser.add_argument(
        "--client-kind-window-seconds",
        type=float,
        default=2.0,
        help="per-item summary window after creation for compact-kind incident hits; 0 disables the window",
    )
    parser.add_argument(
        "--scan-selected-key-payloads",
        action="store_true",
        help="scan selected-character eb4b8439 child payloads for selected runtime item keys",
    )
    parser.add_argument(
        "--timeline",
        action="store_true",
        help="print chronological selected-reference appearances for each selected runtime key",
    )
    parser.add_argument(
        "--timeline-neighbor-slots",
        type=int,
        default=0,
        help="also show metadata-only selected-reference entries within this many slots of the created item slot",
    )
    args = parser.parse_args()

    frames = load_frames(args.jsonl)
    selected_by_context = collect_selected_entries_by_context(frames)
    creates = collect_runtime_creates(
        frames,
        selected_by_context,
        kind_min=args.kind_min,
        kind_max=args.kind_max,
        length=args.length,
    )
    actions = collect_item_actions(frames)
    actions_by_key: dict[int, list[ItemAction]] = {}
    for action in actions:
        actions_by_key.setdefault(action.key, []).append(action)

    keys = set(creates)
    start_ts = parse_time_hms(args.start, frames) if args.start else None
    end_ts = parse_time_hms(args.end, frames) if args.end else None
    if start_ts is not None:
        keys = {
            key
            for key in keys
            if creates[key].frame.frame_ts is not None
            and creates[key].frame.frame_ts >= start_ts
        }
    if end_ts is not None:
        keys = {
            key
            for key in keys
            if creates[key].frame.frame_ts is not None
            and creates[key].frame.frame_ts <= end_ts
        }
    if args.key:
        keys &= set(args.key)
    if args.kind:
        keys = {key for key in keys if creates[key].kind in set(args.kind)}
    if args.only_created_with_selected_entry:
        keys = {key for key in keys if creates[key].selected_entry is not None}
    if args.only_targeted:
        keys = {key for key in keys if key in actions_by_key}
    if args.only_untargeted:
        keys = {key for key in keys if key not in actions_by_key}

    later_hits: dict[int, RawSelectedRefHit] = {}
    if args.later_full_jsonl is not None:
        later_hits = collect_later_hits(args.later_full_jsonl, args.later_context, keys)

    client_key_hits: list[ClientKeyHit] = []
    if args.scan_client_key_payloads:
        client_key_hits = collect_client_key_hits(frames, keys)
    client_hits_by_key: dict[int, list[ClientKeyHit]] = {}
    for hit in client_key_hits:
        client_hits_by_key.setdefault(hit.key, []).append(hit)

    client_kind_hits: list[ClientKindHit] = []
    if args.scan_client_kind_incidents:
        kinds = {creates[key].kind for key in keys if creates[key].kind is not None}
        client_kind_hits = collect_client_kind_incident_hits(
            frames,
            {kind for kind in kinds if kind is not None},
            selected_account_kind=0x12,
        )
    client_kind_hits_by_kind: dict[int, list[ClientKindHit]] = {}
    for hit in client_kind_hits:
        client_kind_hits_by_kind.setdefault(hit.kind, []).append(hit)

    selected_key_hits: list[SelectedChildKeyHit] = []
    if args.scan_selected_key_payloads:
        selected_key_hits = collect_selected_child_key_hits(frames, keys)
    selected_hits_by_key: dict[int, list[SelectedChildKeyHit]] = {}
    for hit in selected_key_hits:
        selected_hits_by_key.setdefault(hit.key, []).append(hit)

    selected_ref_timeline: dict[int, list[SelectedRefTimelineHit]] = {}
    if args.timeline:
        timeline_slots_by_key: dict[int, set[int]] = {}
        for key in keys:
            entry = creates[key].selected_entry
            if entry is None:
                continue
            timeline_slots_by_key.setdefault(key, set()).update(
                slot
                for slot in range(
                    max(0, entry.slot - args.timeline_neighbor_slots),
                    min(0x140, entry.slot + args.timeline_neighbor_slots + 1),
                )
            )
        selected_ref_timeline = collect_selected_ref_timeline(
            frames,
            keys,
            slots_by_key=timeline_slots_by_key,
            kind_min=args.kind_min,
            kind_max=args.kind_max,
        )

    lifecycles = [
        Lifecycle(
            create=creates[key],
            actions=actions_by_key.get(key, []),
            later_hit=later_hits.get(key),
        )
        for key in sorted(keys, key=lambda item: (creates[item].frame.frame_ts or 0.0, item))
    ]

    print(
        f"{args.jsonl}: runtime_creates={len(creates)} "
        f"item_actions_0193={len(actions)} selected={len(lifecycles)} "
        f"targeted_created={sum(1 for key in creates if key in actions_by_key)}"
    )
    if args.summary:
        print_summary(
            lifecycles,
            client_hits_by_key,
            client_kind_hits_by_kind,
            client_kind_window_seconds=None
            if args.client_kind_window_seconds == 0
            else args.client_kind_window_seconds,
        )
    else:
        for lifecycle in lifecycles:
            print_lifecycle(
                lifecycle,
                selected_hits_by_key if args.scan_selected_key_payloads else None,
                client_kind_hits_by_kind if args.scan_client_kind_incidents else None,
                None if args.client_kind_window_seconds == 0 else args.client_kind_window_seconds,
                selected_ref_timeline if args.timeline else None,
            )
    untargeted_actions = [action for action in actions if action.key not in creates]
    if untargeted_actions:
        print("preexisting_or_uncreated_0x0193_targets:")
        for action in untargeted_actions:
            print(
                f"  {frame_clock(action.request)} ctx={action.request.context} "
                f"key=0x{action.key:016x} tail=0x{action.tail:02x} "
                f"selected_ctx={','.join(str(context) for context in action.selected_contexts) or '-'}"
            )
    if args.scan_client_key_payloads:
        print("client_to_server_key_hits:")
        if not client_key_hits:
            print("  -")
        for hit in client_key_hits:
            print(f"  {fmt_client_key_hit(hit)}")
    if args.scan_client_kind_incidents:
        print("client_to_server_kind_incident_hits:")
        if not client_kind_hits:
            print("  -")
        for hit in client_kind_hits:
            print(
                f"  {frame_clock(hit.frame)} conn={hit.frame.conn_index} "
                f"frame_order={hit.frame.frame_order} ctx={hit.frame.context} "
                f"sa_kind=0x{hit.selected_account_kind:02x} item_kind={fmt_kind(hit.kind)} "
                f"body_offset=0x{hit.body_offset:x} endian={hit.endian} body_len={hit.body_len}"
            )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
