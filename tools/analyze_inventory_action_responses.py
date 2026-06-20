#!/usr/bin/env python3
"""Summarize generated inventory item-action responses.

This focuses on the server rows immediately returned for client generated
item-key actions such as ``0x0193 <runtime-key> 00``. It is intended to
separate equip/container movement rows from possible seen/new-state clears.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_inventory_lifecycle import (  # noqa: E402
    RuntimeCreate,
    collect_runtime_creates,
    collect_selected_entries_by_context,
    fmt_kind,
    fmt_meta,
    parse_item_action_request,
)
from diff_bap_capture import Frame, frame_clock, generated_response, load_frames  # noqa: E402
from summarize_selected_refs import BIAS16, SELECTED_KEY, SELECTED_TOKEN, parse_selected_refs  # noqa: E402


RUNTIME_TOKEN = 0x0EB6AC38
CHARACTER_STATE_TOKEN = 0x30D274D2
CHARACTER_KEY = 0x200000000EF35EC8


@dataclass(frozen=True)
class ActionResponse:
    request: Frame
    key: int
    tail: int
    create: RuntimeCreate | None
    p0_bodies: tuple[bytes, ...]
    selected_entries: tuple[tuple[int, int | None, int | None, tuple[int | None, int | None, int | None]], ...]
    runtime_children: tuple[tuple[int, int], ...]


def parse_int(text: str) -> int:
    return int(text, 0)


def expand_jsonl_inputs(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    out: list[Path] = []
    seen: set[Path] = set()
    for path in paths:
        children = sorted(path.rglob("decrypted_bap.jsonl")) if path.is_dir() else [path]
        for child in children:
            if child not in seen:
                seen.add(child)
                out.append(child)
    for root in traffic_roots:
        for child in sorted(root.rglob("decrypted_bap.jsonl")):
            if child not in seen:
                seen.add(child)
                out.append(child)
    return out


def fmt_key(value: int | None) -> str:
    return "-" if value is None else f"0x{value:016x}"


def sha8(data: bytes) -> str:
    import hashlib

    return hashlib.sha256(data).hexdigest()[:8]


def find_offsets(data: bytes, needle: bytes) -> list[int]:
    out: list[int] = []
    start = 0
    while True:
        offset = data.find(needle, start)
        if offset < 0:
            return out
        out.append(offset)
        start = offset + 1


def fmt_offsets(offsets: list[int]) -> str:
    return ",".join(f"0x{offset:x}" for offset in offsets) or "-"


def scan_body_markers(body: bytes, key: int, kind: int | None) -> str:
    markers = [
        f"key_be={fmt_offsets(find_offsets(body, key.to_bytes(8, 'big')))}",
        f"key_le={fmt_offsets(find_offsets(body, key.to_bytes(8, 'little')))}",
        f"key_low32_be={fmt_offsets(find_offsets(body, (key & 0xFFFFFFFF).to_bytes(4, 'big')))}",
        f"key_low32_le={fmt_offsets(find_offsets(body, (key & 0xFFFFFFFF).to_bytes(4, 'little')))}",
    ]
    if kind is not None:
        markers.append(f"kind_be={fmt_offsets(find_offsets(body, kind.to_bytes(2, 'big')))}")
        markers.append(f"kind_le={fmt_offsets(find_offsets(body, kind.to_bytes(2, 'little')))}")
    return " ".join(markers)


def selected_entry_tuple(entry) -> tuple[int, int | None, int | None, tuple[int | None, int | None, int | None]]:
    return entry.slot, entry.kind, entry.key, entry.meta


def collect_action_responses(frames: list[Frame], creates: dict[int, RuntimeCreate]) -> list[ActionResponse]:
    responses: list[ActionResponse] = []
    index_by_id = {id(frame): index for index, frame in enumerate(frames)}
    for frame in frames:
        parsed = parse_item_action_request(frame)
        if parsed is None:
            continue
        key, tail = parsed
        p0_bodies: list[bytes] = []
        selected_entries: list[tuple[int, int | None, int | None, tuple[int | None, int | None, int | None]]] = []
        runtime_children: list[tuple[int, int]] = []
        for response in frames[index_by_id[id(frame)] + 1 :]:
            if response.direction != "server_to_client":
                continue
            status = generated_response(response)
            if status is not None and status[0] == 0x0193:
                break
            if response.id != 0x7B:
                continue
            for parent in response.parents:
                for child in parent.children:
                    if parent.parent_type == 0 and child.token == CHARACTER_STATE_TOKEN and child.key == CHARACTER_KEY:
                        p0_bodies.append(child.payload)
                    elif child.token == SELECTED_TOKEN and child.key == SELECTED_KEY:
                        try:
                            _, entries, _ = parse_selected_refs(child.payload)
                        except (EOFError, ValueError):
                            continue
                        selected_entries.extend(selected_entry_tuple(entry) for entry in entries)
                    elif child.token == RUNTIME_TOKEN:
                        runtime_children.append((child.key, len(child.payload)))
        responses.append(
            ActionResponse(
                request=frame,
                key=key,
                tail=tail,
                create=creates.get(key),
                p0_bodies=tuple(p0_bodies),
                selected_entries=tuple(selected_entries),
                runtime_children=tuple(runtime_children),
            )
        )
    return responses


def fmt_selected_entries(entries: tuple[tuple[int, int | None, int | None, tuple[int | None, int | None, int | None]], ...], key: int) -> str:
    rendered: list[str] = []
    for slot, kind, entry_key, meta in entries:
        if entry_key == key or any(value is not None for value in meta):
            kind_text = "-" if kind is None else f"0x{kind:04x}/{kind - BIAS16}"
            key_text = "-" if entry_key is None else f"0x{entry_key:016x}"
            meta_text = ",".join("-" if value is None else str(value) for value in meta)
            rendered.append(f"slot{slot}:kind={kind_text}:key={key_text}:meta={meta_text}")
    if not rendered:
        return "-"
    if len(rendered) > 8:
        return ";".join(rendered[:8]) + f";+{len(rendered) - 8}"
    return ";".join(rendered)


def print_response(response: ActionResponse) -> None:
    create = response.create
    kind = None if create is None else create.kind
    create_meta = "-" if create is None else fmt_meta(create.selected_entry)
    print(
        f"{frame_clock(response.request)} ctx={response.request.context} "
        f"key=0x{response.key:016x} kind={fmt_kind(kind)} tail=0x{response.tail:02x} "
        f"create_ctx={'-' if create is None else create.frame.context} create_meta={create_meta}"
    )
    if not response.p0_bodies:
        print("  p0_30d274d2=-")
    for index, body in enumerate(response.p0_bodies):
        print(
            f"  p0_30d274d2[{index}] len={len(body)} sha={sha8(body)} "
            f"{scan_body_markers(body, response.key, kind)}"
        )
    runtime_text = (
        ";".join(f"0x{key:016x}/len={length}" for key, length in response.runtime_children)
        if response.runtime_children
        else "-"
    )
    print(f"  runtime_children={runtime_text}")
    print(f"  selected_entries={fmt_selected_entries(response.selected_entries, response.key)}")


def p0_has_marker(response: ActionResponse, marker: str) -> bool:
    kind = None if response.create is None else response.create.kind
    for body in response.p0_bodies:
        if marker == "key":
            if find_offsets(body, response.key.to_bytes(8, "big")) or find_offsets(body, response.key.to_bytes(8, "little")):
                return True
        elif marker == "kind" and kind is not None:
            if find_offsets(body, kind.to_bytes(2, "big")) or find_offsets(body, kind.to_bytes(2, "little")):
                return True
    return False


def print_file_summary(path: Path, responses: list[ActionResponse]) -> None:
    if not responses:
        print(f"{path}: action_responses=0")
        return
    p0_count = sum(len(response.p0_bodies) for response in responses)
    with_runtime_children = sum(1 for response in responses if response.runtime_children)
    p0_with_key = sum(1 for response in responses if p0_has_marker(response, "key"))
    p0_with_kind = sum(1 for response in responses if p0_has_marker(response, "kind"))
    created = sum(1 for response in responses if response.create is not None and response.create.frame.context != 2)
    print(
        f"{path}: action_responses={len(responses)} created_targets={created} "
        f"p0_30d274d2_children={p0_count} p0_with_full_key={p0_with_key} "
        f"p0_with_kind={p0_with_kind} responses_with_runtime_children={with_runtime_children}"
    )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument(
        "--traffic-root",
        action="append",
        type=Path,
        default=[],
        help="recursively scan decrypted_bap.jsonl files under this capture root",
    )
    parser.add_argument("--token", type=parse_int, default=0x0193)
    parser.add_argument("--key", action="append", type=parse_int)
    parser.add_argument("--kind-min", type=parse_int, default=0x8000)
    parser.add_argument("--kind-max", type=parse_int, default=0x9FFF)
    parser.add_argument("--length", type=parse_int, default=155)
    parser.add_argument("--summary-only", action="store_true")
    args = parser.parse_args()
    if args.token != 0x0193:
        parser.error("only generated token 0x0193 is currently decoded")

    jsonl_paths = expand_jsonl_inputs(args.jsonl, args.traffic_root)
    if not jsonl_paths:
        parser.error("provide at least one jsonl path/directory or --traffic-root")

    total_responses: list[ActionResponse] = []
    for path in jsonl_paths:
        frames = load_frames(path)
        selected_by_context = collect_selected_entries_by_context(frames)
        creates = collect_runtime_creates(
            frames,
            selected_by_context,
            kind_min=args.kind_min,
            kind_max=args.kind_max,
            length=args.length,
        )
        responses = collect_action_responses(frames, creates)
        if args.key:
            keys = set(args.key)
            responses = [response for response in responses if response.key in keys]
        total_responses.extend(responses)
        if args.summary_only:
            print_file_summary(path, responses)
        else:
            print(f"{path}: action_responses={len(responses)} token=0x{args.token:04x}")
            for response in responses:
                print_response(response)
    if len(jsonl_paths) > 1:
        print_file_summary(Path("TOTAL"), total_responses)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
