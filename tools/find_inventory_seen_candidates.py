#!/usr/bin/env python3
"""Find inventory created-item client packets that could be seen-state clears."""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_inventory_lifecycle import (  # noqa: E402
    ClientKeyHit,
    RuntimeCreate,
    collect_client_key_hits,
    collect_runtime_creates,
    collect_selected_entries_by_context,
    fmt_kind,
    fmt_meta,
    fmt_slot,
)
from diff_bap_capture import (  # noqa: E402
    Frame,
    frame_clock,
    generated_request_token,
    load_frames,
    selected_account_envelope,
)


@dataclass(frozen=True)
class Candidate:
    path: Path
    create: RuntimeCreate
    create_token: int | None
    hits: tuple[ClientKeyHit, ...]
    kind_hits: tuple["ClientKindHit", ...] = ()


@dataclass(frozen=True)
class TokenSummary:
    counts: Counter[int]
    lengths: dict[int, Counter[int]]


@dataclass(frozen=True)
class ClientKindHit:
    frame: Frame
    kind: int
    payload_offset: int
    endian: str
    selected_account_kind: int | None = None
    selected_account_body_offset: int | None = None


def parse_int(text: str) -> int:
    return int(text, 0)


def expand_jsonl_inputs(paths: list[Path]) -> list[Path]:
    expanded: list[Path] = []
    for path in paths:
        if path.is_dir():
            expanded.extend(sorted(path.rglob("decrypted_bap.jsonl")))
        else:
            expanded.append(path)
    return expanded


def latest_generated_request_before(frames: list[Frame], frame: Frame, *, max_seconds: float) -> Frame | None:
    if frame.frame_ts is None:
        return None
    best: Frame | None = None
    for other in frames:
        if other.frame_ts is None or other.frame_ts > frame.frame_ts:
            continue
        if other.direction != "client_to_server" or other.id != 0x0A:
            continue
        if frame.frame_ts - other.frame_ts > max_seconds:
            continue
        if generated_request_token(other) is None:
            continue
        if best is None or (other.frame_ts or 0.0) > (best.frame_ts or 0.0):
            best = other
    return best


def hit_after_create(hit: ClientKeyHit, create: RuntimeCreate) -> bool:
    if hit.frame.frame_ts is None or create.frame.frame_ts is None:
        return True
    return hit.frame.frame_ts >= create.frame.frame_ts


def kind_hit_after_create(hit: ClientKindHit, create: RuntimeCreate, *, window_seconds: float | None) -> bool:
    if hit.frame.frame_ts is None or create.frame.frame_ts is None:
        return True
    delta = hit.frame.frame_ts - create.frame.frame_ts
    if delta < 0:
        return False
    if window_seconds is not None and delta > window_seconds:
        return False
    return True


def keep_candidate(candidate: Candidate, *, suspicious_only: bool) -> bool:
    if not suspicious_only:
        return True
    if not candidate.hits:
        return False
    if len(candidate.hits) > 1:
        return True
    token = generated_request_token(candidate.hits[0].frame)
    return token != 0x0193 or candidate.hits[0].offset != 2 or candidate.hits[0].endian != "be"


def format_token(token: int | None) -> str:
    return "-" if token is None else f"0x{token:04x}"


def format_hit(hit: ClientKeyHit) -> str:
    token = generated_request_token(hit.frame)
    return (
        f"{frame_clock(hit.frame)}:conn{hit.frame.conn_index}:ctx{hit.frame.context}:"
        f"id=0x{hit.frame.id:02x}:tok={format_token(token)}:"
        f"off=0x{hit.offset:x}:{hit.endian}:len={len(hit.frame.payload)}"
    )


def format_kind_hit(hit: ClientKindHit) -> str:
    token = generated_request_token(hit.frame)
    selected_account_text = ""
    if hit.selected_account_kind is not None:
        body_offset = "-" if hit.selected_account_body_offset is None else f"0x{hit.selected_account_body_offset:x}"
        selected_account_text = f":sa_kind=0x{hit.selected_account_kind:02x}:body_off={body_offset}"
    return (
        f"{frame_clock(hit.frame)}:conn{hit.frame.conn_index}:ctx{hit.frame.context}:"
        f"id=0x{hit.frame.id:02x}:tok={format_token(token)}:"
        f"kind=0x{hit.kind:04x}:off=0x{hit.payload_offset:x}:{hit.endian}"
        f"{selected_account_text}:len={len(hit.frame.payload)}"
    )


def find_kind_hits_in_payload(payload: bytes, kind: int) -> list[tuple[int, str]]:
    out: list[tuple[int, str]] = []
    needles = ((kind.to_bytes(2, "big"), "be"), (kind.to_bytes(2, "little"), "le"))
    for needle, endian in needles:
        start = 0
        while True:
            offset = payload.find(needle, start)
            if offset < 0:
                break
            out.append((offset, endian))
            start = offset + 1
    return sorted(set(out))


def collect_client_kind_hits(frames: list[Frame], kinds: set[int]) -> dict[int, list[ClientKindHit]]:
    hits: dict[int, list[ClientKindHit]] = defaultdict(list)
    for frame in frames:
        if frame.direction != "client_to_server":
            continue
        envelope = selected_account_envelope(frame)
        body_start = 17 if envelope is not None else None
        body_end = body_start + len(envelope.body) if body_start is not None and envelope is not None else None
        for kind in kinds:
            for offset, endian in find_kind_hits_in_payload(frame.payload, kind):
                body_offset = None
                if body_start is not None and body_end is not None and body_start <= offset < body_end:
                    body_offset = offset - body_start
                hits[kind].append(
                    ClientKindHit(
                        frame=frame,
                        kind=kind,
                        payload_offset=offset,
                        endian=endian,
                        selected_account_kind=envelope.kind if envelope is not None else None,
                        selected_account_body_offset=body_offset,
                    )
                )
    return hits


def collect_candidates(
    path: Path,
    *,
    kind_min: int,
    kind_max: int,
    length: int,
    creation_request_window: float,
    scan_kind_payloads: bool,
    kind_hit_window: float | None,
) -> list[Candidate]:
    frames = load_frames(path)
    selected_by_context = collect_selected_entries_by_context(frames)
    creates = collect_runtime_creates(
        frames,
        selected_by_context,
        kind_min=kind_min,
        kind_max=kind_max,
        length=length,
    )
    keys = {key for key, create in creates.items() if create.selected_entry is not None}
    hits = collect_client_key_hits(frames, keys)
    hits_by_key: dict[int, list[ClientKeyHit]] = {}
    for hit in hits:
        create = creates.get(hit.key)
        if create is None or not hit_after_create(hit, create):
            continue
        hits_by_key.setdefault(hit.key, []).append(hit)
    kind_hits_by_kind = (
        collect_client_kind_hits(frames, {create.kind for create in creates.values() if create.selected_entry is not None})
        if scan_kind_payloads
        else {}
    )

    candidates: list[Candidate] = []
    for key in sorted(keys, key=lambda item: (creates[item].frame.frame_ts or 0.0, item)):
        create = creates[key]
        request = latest_generated_request_before(
            frames,
            create.frame,
            max_seconds=creation_request_window,
        )
        candidates.append(
            Candidate(
                path=path,
                create=create,
                create_token=generated_request_token(request) if request is not None else None,
                hits=tuple(hits_by_key.get(key, [])),
                kind_hits=tuple(
                    hit
                    for hit in kind_hits_by_kind.get(create.kind, [])
                    if kind_hit_after_create(hit, create, window_seconds=kind_hit_window)
                ),
            )
        )
    return candidates


def collect_generated_token_summary(frames: list[Frame], tokens: set[int]) -> TokenSummary:
    counts: Counter[int] = Counter()
    lengths: dict[int, Counter[int]] = defaultdict(Counter)
    for frame in frames:
        if frame.direction != "client_to_server" or frame.id != 0x0A:
            continue
        token = generated_request_token(frame)
        if token is None or token not in tokens:
            continue
        counts[token] += 1
        lengths[token][len(frame.payload)] += 1
    return TokenSummary(counts=counts, lengths=dict(lengths))


def format_length_counts(counts: Counter[int]) -> str:
    if not counts:
        return "-"
    return ",".join(f"{length}:{count}" for length, count in sorted(counts.items()))


def print_token_summary(path: Path, summary: TokenSummary, tokens: list[int]) -> None:
    pieces: list[str] = []
    for token in tokens:
        pieces.append(
            f"0x{token:04x}={summary.counts.get(token, 0)}"
            f"[len={format_length_counts(summary.lengths.get(token, Counter()))}]"
        )
    print(f"{path}: generated_token_summary " + " ".join(pieces))


def print_candidate(candidate: Candidate) -> None:
    create = candidate.create
    entry = create.selected_entry
    hit_text = ";".join(format_hit(hit) for hit in candidate.hits) or "-"
    kind_hit_text = ";".join(format_kind_hit(hit) for hit in candidate.kind_hits[:6]) or "-"
    if len(candidate.kind_hits) > 6:
        kind_hit_text += f";+{len(candidate.kind_hits) - 6}"
    print(
        f"{candidate.path} {frame_clock(create.frame)} ctx={create.frame.context} "
        f"create_tok={format_token(candidate.create_token)} key=0x{create.key:016x} "
        f"kind={fmt_kind(create.kind)} slot={fmt_slot(entry)} meta={fmt_meta(entry)} "
        f"hits={len(candidate.hits)} {hit_text} "
        f"kind_hits={len(candidate.kind_hits)} {kind_hit_text}"
    )


def sorted_counter_items(counter: Counter[object]) -> list[tuple[object, int]]:
    return sorted(counter.items(), key=lambda item: (-item[1], str(item[0])))


def format_counter(counter: Counter[object], *, formatter=str, limit: int = 8) -> str:
    if not counter:
        return "-"
    items = sorted_counter_items(counter)
    parts = [f"{formatter(key)}:{count}" for key, count in items[:limit]]
    if len(items) > limit:
        parts.append(f"+{len(items) - limit}")
    return ",".join(parts)


def format_meta_tuple(meta: tuple[int | None, int | None, int | None]) -> str:
    return ",".join("-" if value is None else str(value) for value in meta)


def print_creation_summary(label: Path, candidates: list[Candidate]) -> None:
    print(f"{label}: creation_summary")
    if not candidates:
        print("  -")
        return
    groups: dict[int | None, list[Candidate]] = defaultdict(list)
    for candidate in candidates:
        groups[candidate.create_token].append(candidate)

    print(
        "  create_tok created with_key_hits key_hit_tokens with_kind_hits "
        "kinds slots metas suspicious"
    )
    for create_token in sorted(groups, key=lambda item: (-1 if item is None else item)):
        group = groups[create_token]
        key_hit_tokens: Counter[int | None] = Counter()
        kinds: Counter[int | None] = Counter()
        slots: Counter[int | None] = Counter()
        metas: Counter[tuple[int | None, int | None, int | None]] = Counter()
        suspicious = 0
        for candidate in group:
            kinds[candidate.create.kind] += 1
            entry = candidate.create.selected_entry
            slots[entry.slot if entry is not None else None] += 1
            metas[entry.meta if entry is not None else (None, None, None)] += 1
            if keep_candidate(candidate, suspicious_only=True):
                suspicious += 1
            for hit in candidate.hits:
                key_hit_tokens[generated_request_token(hit.frame)] += 1
        print(
            f"  {format_token(create_token)} {len(group)} "
            f"{sum(1 for item in group if item.hits)} "
            f"{format_counter(key_hit_tokens, formatter=format_token)} "
            f"{sum(1 for item in group if item.kind_hits)} "
            f"{format_counter(kinds, formatter=fmt_kind)} "
            f"{format_counter(slots, formatter=lambda item: '-' if item is None else str(item))} "
            f"{format_counter(metas, formatter=format_meta_tuple)} "
            f"{suspicious}"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "jsonl",
        nargs="+",
        type=Path,
        help="decrypted BAP JSONL files or directories containing decrypted_bap.jsonl files",
    )
    parser.add_argument("--kind-min", type=parse_int, default=0x8000)
    parser.add_argument("--kind-max", type=parse_int, default=0x95FF)
    parser.add_argument(
        "--length",
        type=parse_int,
        default=155,
        help="runtime row payload length to keep; pass 0 to accept all lengths",
    )
    parser.add_argument(
        "--creation-request-window",
        type=float,
        default=2.0,
        help="seconds before the runtime row to label the creating generated request",
    )
    parser.add_argument(
        "--suspicious-only",
        action="store_true",
        help="only print created items with non-0x0193/multiple client key hits",
    )
    parser.add_argument(
        "--token-summary",
        action="store_true",
        help="also summarize selected generated 0x0a request token counts per capture and in total",
    )
    parser.add_argument(
        "--summary-token",
        action="append",
        type=parse_int,
        default=[],
        help="generated request token to include in --token-summary; defaults to 0x0192..0x0195",
    )
    parser.add_argument(
        "--scan-kind-payloads",
        action="store_true",
        help="also scan later client payloads for the created row's 16-bit compact kind",
    )
    parser.add_argument(
        "--kind-hit-window",
        type=float,
        default=None,
        help="only keep --scan-kind-payloads hits within this many seconds after creation",
    )
    parser.add_argument(
        "--creation-summary",
        action="store_true",
        help="group created selected item rows by the generated request that preceded creation",
    )
    parser.add_argument(
        "--totals-only",
        action="store_true",
        help="suppress per-capture summaries and print only candidates plus totals",
    )
    args = parser.parse_args()
    jsonl_paths = expand_jsonl_inputs(args.jsonl)
    if not jsonl_paths:
        raise SystemExit("no decrypted_bap.jsonl files found")

    summary_tokens = sorted(set(args.summary_token or [0x0192, 0x0193, 0x0194, 0x0195]))
    total_token_counts: Counter[int] = Counter()
    total_token_lengths: dict[int, Counter[int]] = defaultdict(Counter)

    total_created = 0
    total_with_hits = 0
    total_suspicious = 0
    total_candidates: list[Candidate] = []
    printed = 0
    for path in jsonl_paths:
        frames = load_frames(path)
        if args.token_summary:
            token_summary = collect_generated_token_summary(frames, set(summary_tokens))
            if not args.totals_only:
                print_token_summary(path, token_summary, summary_tokens)
            total_token_counts.update(token_summary.counts)
            for token, counts in token_summary.lengths.items():
                total_token_lengths[token].update(counts)

        candidates = collect_candidates(
            path,
            kind_min=args.kind_min,
            kind_max=args.kind_max,
            length=args.length,
            creation_request_window=args.creation_request_window,
            scan_kind_payloads=args.scan_kind_payloads,
            kind_hit_window=args.kind_hit_window,
        )
        suspicious = [candidate for candidate in candidates if keep_candidate(candidate, suspicious_only=True)]
        total_created += len(candidates)
        total_with_hits += sum(1 for candidate in candidates if candidate.hits)
        total_suspicious += len(suspicious)
        total_candidates.extend(candidates)
        if not args.totals_only:
            print(
                f"{path}: created_selected={len(candidates)} "
                f"with_later_client_key_hits={sum(1 for candidate in candidates if candidate.hits)} "
                f"suspicious={len(suspicious)}"
            )
        if args.creation_summary and not args.totals_only:
            print_creation_summary(path, candidates)
        for candidate in candidates:
            if keep_candidate(candidate, suspicious_only=args.suspicious_only):
                print_candidate(candidate)
                printed += 1
    print(
        f"TOTAL files={len(jsonl_paths)} created_selected={total_created} "
        f"with_later_client_key_hits={total_with_hits} suspicious={total_suspicious} "
        f"printed={printed}"
    )
    if args.token_summary:
        print_token_summary(
            Path("TOTAL"),
            TokenSummary(counts=total_token_counts, lengths=dict(total_token_lengths)),
            summary_tokens,
        )
    if args.creation_summary and len(jsonl_paths) > 1:
        print_creation_summary(Path("TOTAL"), total_candidates)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
