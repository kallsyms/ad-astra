#!/usr/bin/env python3
"""Summarize Tower NPC interaction windows from decrypted BAP captures."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys
from typing import Iterable

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from diff_bap_capture import (  # noqa: E402
    Frame,
    frame_clock,
    generated_request_token,
    generated_response,
    load_frames,
    parse_time_hms,
    selected_account_envelope,
    sha8,
)


OFFER_TAIL = bytes.fromhex("030000000040000811c9dc50")
ORDINARY_TAIL = bytes.fromhex("0c0000000100002047277140")
RUNTIME_ITEM_TOKEN = 0x0EB6AC38
RUNTIME_ROW_LEN = 155
COMPACT_KIND_BIT = 0xD9
COMPACT_KIND_WIDTH = 16

DEFAULT_WINDOWS = (
    "rahool=17:12:30..17:13:00",
    "xander_offer=17:13:00..17:13:10",
    "xander_accept=17:14:00..17:14:10",
)

DEFAULT_GENERATED_TOKENS = {0x0385, 0x0388}
INTERESTING_SELECTED_ACCOUNT_CLIENT_KINDS = {0x12, 0x15, 0x24, 0x25, 0x2F}
INTERESTING_SELECTED_ACCOUNT_SERVER_KINDS = {0x05, 0x0B, 0x12}
KNOWN_COMPACT_KIND_NEEDLES = (
    0x8149,  # Rahool decrypted row observed in June 16 capture.
    0x972C,  # Xander active quest observed in June 16 capture.
    0x9775,
    0x97C2,
    0x9887,
    0x98B9,
)

SELECTED_ACCOUNT_KIND_NAMES = {
    0x05: "sensor_auth_update",
    0x0B: "replicate_membership",
    0x12: "incident",
    0x15: "client_authoritative_data_update",
    0x24: "membership_acknowledgement",
    0x25: "send_client_heartbeat",
    0x2F: "high_water",
}


@dataclass(frozen=True)
class WindowSpec:
    label: str
    start_text: str
    end_text: str
    start_ts: float
    end_ts: float


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_window(text: str, frames: list[Frame]) -> WindowSpec:
    if "=" not in text or ".." not in text:
        raise argparse.ArgumentTypeError("expected label=HH:MM:SS..HH:MM:SS")
    label, span = text.split("=", 1)
    start_text, end_text = span.split("..", 1)
    return WindowSpec(
        label=label,
        start_text=start_text,
        end_text=end_text,
        start_ts=parse_time_hms(start_text, frames),
        end_ts=parse_time_hms(end_text, frames),
    )


def direction_label(frame: Frame) -> str:
    return "C>S" if frame.direction == "client_to_server" else "S>C"


def frame_order_text(frame: Frame) -> str:
    return "-" if frame.frame_order is None else str(frame.frame_order)


def word_be(data: bytes, offset: int) -> int | None:
    if offset + 4 > len(data):
        return None
    return int.from_bytes(data[offset : offset + 4], "big")


def word_text(data: bytes, offset: int) -> str:
    value = word_be(data, offset)
    return "-" if value is None else f"0x{value:08x}"


def read_msb_uint_at(data: bytes, bit: int, width: int) -> int | None:
    if len(data) * 8 < bit + width:
        return None
    value = 0
    for offset in range(width):
        pos = bit + offset
        value = (value << 1) | ((data[pos // 8] >> (7 - pos % 8)) & 1)
    return value


def compact_kind_hits(data: bytes) -> str:
    hits = [kind for kind in KNOWN_COMPACT_KIND_NEEDLES if kind.to_bytes(2, "big") in data]
    if not hits:
        return "-"
    return ",".join(f"0x{kind:04x}" for kind in hits)


def materializer_class(body: bytes) -> str:
    if body.endswith(OFFER_TAIL):
        return "offer-tail"
    if body.endswith(ORDINARY_TAIL):
        return "ordinary-tail"
    return "other-tail"


def selected_account_class(kind: int, body: bytes) -> str:
    if kind == 0x15 and body.endswith(bytes.fromhex("000000c80200000000000000")):
        return "xander-offer-selector"
    if kind == 0x05 and len(body) == 62 and word_be(body, 0x24) == 0x20000082:
        if word_be(body, 0x2C) == 0x20DA0575:
            return "xander-final-pre-selector-state"
        return "xander-action-vector-candidate"
    if kind == 0x0B:
        cls = materializer_class(body)
        if cls == "offer-tail" and word_be(body, 0x08) == 0x05401D16 and word_be(body, 0x0C) == 0x40AFF800:
            return "xander-offer-materializer"
        return f"{cls}-materializer"
    if kind == 0x12:
        hits = compact_kind_hits(body)
        if hits != "-":
            return f"incident-body-contains={hits}"
    return "-"


def describe_generated(frame: Frame) -> str | None:
    token = generated_request_token(frame)
    if token is not None:
        return (
            f"generated-request token=0x{token:04x} len={len(frame.payload)} "
            f"sha={sha8(frame.payload)} payload={frame.payload.hex()}"
        )
    parsed = generated_response(frame)
    if parsed is None:
        return None
    token, sequence_ref = parsed
    seq_text = "-" if sequence_ref is None else f"0x{sequence_ref:x}"
    return f"generated-response token=0x{token:04x} len={len(frame.payload)} seq={seq_text}"


def describe_selected_account(frame: Frame) -> str | None:
    env = selected_account_envelope(frame)
    if env is None:
        return None
    name = SELECTED_ACCOUNT_KIND_NAMES.get(env.kind, "unknown")
    cls = selected_account_class(env.kind, env.body)
    detail = (
        f"selected-account kind=0x{env.kind:02x} {name} len={len(env.body)} "
        f"trailer={env.trailer.hex() or '-'} class={cls} "
        f"head={env.body[:16].hex()} tail={env.body[-12:].hex() if env.body else '-'}"
    )
    if env.kind == 0x05 and len(env.body) >= 0x30:
        detail += (
            f" w08={word_text(env.body, 0x08)} w24={word_text(env.body, 0x24)}"
            f" w28={word_text(env.body, 0x28)} w2c={word_text(env.body, 0x2C)}"
        )
    if env.kind == 0x0B:
        detail += f" family={word_text(env.body, 0x08)}/{word_text(env.body, 0x0C)}"
    return detail


def should_print_selected_account(frame: Frame) -> bool:
    env = selected_account_envelope(frame)
    if env is None:
        return False
    if frame.direction == "client_to_server":
        return env.kind in INTERESTING_SELECTED_ACCOUNT_CLIENT_KINDS
    if env.kind not in INTERESTING_SELECTED_ACCOUNT_SERVER_KINDS:
        return False
    if env.kind == 0x05:
        return len(env.body) == 62 and word_be(env.body, 0x24) == 0x20000082
    return True


def describe_resource_push(frame: Frame) -> str | None:
    if frame.id != 0x7B or not frame.parents:
        return None
    parent_parts: list[str] = []
    for parent in frame.parents:
        child_parts: list[str] = []
        for child in parent.children:
            extra = ""
            if child.token == RUNTIME_ITEM_TOKEN and len(child.payload) == RUNTIME_ROW_LEN:
                kind = read_msb_uint_at(child.payload, COMPACT_KIND_BIT, COMPACT_KIND_WIDTH)
                if kind is not None:
                    extra = f":kind=0x{kind:04x}"
            hits = compact_kind_hits(child.payload)
            if hits != "-":
                extra += f":contains={hits}"
            child_parts.append(
                f"0x{child.token:08x}/0x{child.key:016x}/len={len(child.payload)}"
                f"/sha={sha8(child.payload)}{extra}"
            )
        parent_parts.append(
            f"p{parent.parent_type}/0x{parent.parent_key:016x}"
            f"/seq=0x{parent.sequence:x}/children=[{'; '.join(child_parts)}]"
        )
    return "resource-push " + " ".join(parent_parts)


def is_interesting_frame(frame: Frame, generated_tokens: set[int], *, all_generated: bool) -> bool:
    token = generated_request_token(frame)
    if token is not None:
        return all_generated or token in generated_tokens
    parsed = generated_response(frame)
    if parsed is not None:
        return all_generated or parsed[0] in generated_tokens
    if should_print_selected_account(frame):
        return True
    if frame.id == 0x7B and frame.parents:
        return True
    return False


def describe_frame(frame: Frame) -> str:
    detail = (
        describe_generated(frame)
        or describe_selected_account(frame)
        or describe_resource_push(frame)
        or f"id=0x{frame.id:02x} len={len(frame.payload)} sha={sha8(frame.payload)}"
    )
    return (
        f"{frame_clock(frame)} fo={frame_order_text(frame)} conn={frame.conn_index} "
        f"ctx={frame.context} {direction_label(frame)} id=0x{frame.id:02x} {detail}"
    )


def summarize_window(
    frames: list[Frame],
    spec: WindowSpec,
    *,
    generated_tokens: set[int],
    all_generated: bool,
) -> None:
    selected = [
        frame
        for frame in frames
        if frame.frame_ts is not None
        and spec.start_ts <= frame.frame_ts <= spec.end_ts
        and is_interesting_frame(frame, generated_tokens, all_generated=all_generated)
    ]
    print(f"## {spec.label} {spec.start_text}..{spec.end_text}")
    print(f"events={len(selected)}")
    for frame in selected:
        print(describe_frame(frame))
    print()


def parse_args(argv: Iterable[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path, help="decrypted_bap.jsonl capture")
    parser.add_argument(
        "--window",
        action="append",
        default=[],
        help="window label=HH:MM:SS..HH:MM:SS; defaults to Rahool and Xander June 16 windows",
    )
    parser.add_argument(
        "--generated-token",
        action="append",
        type=parse_int,
        default=[],
        help="generated token to include; default is 0x0385 and 0x0388",
    )
    parser.add_argument("--all-generated", action="store_true", help="include all generated 0x0a/0x0b tokens")
    return parser.parse_args(list(argv))


def main(argv: Iterable[str] = sys.argv[1:]) -> int:
    args = parse_args(argv)
    frames = load_frames(args.jsonl)
    window_texts = args.window or list(DEFAULT_WINDOWS)
    windows = [parse_window(item, frames) for item in window_texts]
    generated_tokens = set(args.generated_token) if args.generated_token else set(DEFAULT_GENERATED_TOKENS)
    for spec in windows:
        summarize_window(
            frames,
            spec,
            generated_tokens=generated_tokens,
            all_generated=args.all_generated,
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
