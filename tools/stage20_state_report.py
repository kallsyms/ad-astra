#!/usr/bin/env python3
"""Aggregate Stage20 selector/provider/route evidence from saved runlogs.

This tool is intentionally read-only. It selects valid Stage20 run summaries
with tools/runlog_triage.py and extracts compact evidence from paired saved RSP
logs by invoking tools/rsp_trace_summary.py.
"""

from __future__ import annotations

import argparse
from collections import Counter
import json
from pathlib import Path
import re
import subprocess
import sys
from typing import Any


REPO_ROOT = Path(__file__).resolve().parents[1]
TOOLS_DIR = Path(__file__).resolve().parent
DEFAULT_RUNLOG_DIR = REPO_ROOT / ".d1/runlogs"
RSP_TRACE_SUMMARY = TOOLS_DIR / "rsp_trace_summary.py"

if str(TOOLS_DIR) not in sys.path:
    sys.path.insert(0, str(TOOLS_DIR))

import runlog_triage  # noqa: E402

try:
    import rsp_trace_summary as rsp_trace  # noqa: E402
except Exception:  # noqa: BLE001 - direct selector scan is a best-effort supplement.
    rsp_trace = None


SEQ_RE = re.compile(r"\bseq=(\d+)\b")
KV_RE = re.compile(r"(\w+)=([^\s]+)")
PROVIDER_PAIR_RE = re.compile(r"(?P<index>\d+):(?P<first>[0-9a-fA-F]+),(?P<second>[0-9a-fA-F]+)")
ITEM_INDEX_RE = re.compile(r"provider_item_record/index=([0-9a-fA-F]+)")
HITS_RE = re.compile(r"/hits=(\d+)")

TARGET_SELECTOR_STATES = {
    (0x80822009, 0x002D): "active_80822009_002d",
    (0x80822007, 0x002D): "healthy_80822007_002d",
}
SELECTOR_SCAN_REGS = ("r3", "r4", "r25", "r28", "r29", "r30", "r31")


def resolve_repo_path(path_text: Any) -> Path | None:
    if not path_text:
        return None
    path = Path(str(path_text)).expanduser()
    if not path.is_absolute():
        path = REPO_ROOT / path
    return path


def relpath(path: Path | None) -> str | None:
    if path is None:
        return None
    try:
        return str(path.resolve().relative_to(REPO_ROOT))
    except Exception:  # noqa: BLE001 - display-only fallback.
        return str(path)


def parse_kv(line: str) -> dict[str, str]:
    return {key: value for key, value in KV_RE.findall(line)}


def parse_int(value: Any, default: int = 0) -> int:
    if value is None:
        return default
    text = str(value).strip().lower()
    if not text or text == "none":
        return default
    try:
        return int(text, 0)
    except ValueError:
        try:
            return int(text, 16)
        except ValueError:
            return default


def hex8(value: int) -> str:
    return f"{value & 0xFFFFFFFF:08x}"


def clean_hex_text(value: str | None) -> str | None:
    if value is None:
        return None
    text = value.strip().lower()
    if not text or text == "none":
        return None
    if text.startswith("0x"):
        text = text[2:]
    return text


def split_hex_values(value: str | None) -> list[str]:
    if not value or value == "none":
        return []
    out: list[str] = []
    for item in value.split(","):
        cleaned = clean_hex_text(item)
        if cleaned is not None:
            out.append(cleaned)
    return out


def first_value(values: list[str] | None) -> str | None:
    if not values:
        return None
    return values[0]


def normalize_row(value: str | None) -> str | None:
    cleaned = clean_hex_text(value)
    if cleaned is None:
        return None
    return f"{parse_int(cleaned) & 0xFFFF:04x}"


def table_trunc(value: Any, width: int) -> str:
    if value is None:
        text = "-"
    elif isinstance(value, list):
        text = ",".join(str(item) for item in value) or "-"
    else:
        text = str(value) or "-"
    text = text.replace("\n", "\\n")
    if width > 3 and len(text) > width:
        return text[: width - 3] + "..."
    return text


def render_table(rows: list[dict[str, Any]], columns: list[tuple[str, str, int]]) -> str:
    rendered: list[list[str]] = []
    widths = [len(header) for header, _key, _max_width in columns]
    for row in rows:
        rendered_row: list[str] = []
        for index, (_header, key, max_width) in enumerate(columns):
            text = table_trunc(row.get(key), max_width)
            rendered_row.append(text)
            widths[index] = min(max(widths[index], len(text)), max_width)
        rendered.append(rendered_row)

    lines = [
        "  ".join(header.ljust(widths[index]) for index, (header, _key, _max_width) in enumerate(columns)),
        "  ".join("-" * width for width in widths),
    ]
    for row in rendered:
        lines.append("  ".join(row[index].ljust(widths[index]) for index in range(len(columns))))
    return "\n".join(lines)


def scan_server_seq_max(server_path: Path | None) -> int | None:
    if server_path is None or not server_path.exists():
        return None
    max_seq: int | None = None
    try:
        with server_path.open("r", encoding="utf-8", errors="replace") as handle:
            for line in handle:
                for match in SEQ_RE.finditer(line):
                    seq = int(match.group(1))
                    max_seq = seq if max_seq is None else max(max_seq, seq)
    except OSError:
        return None
    return max_seq


def load_valid_stage20_records(args: argparse.Namespace) -> list[dict[str, Any]]:
    runlog_dir = Path(args.runlog_dir).expanduser()
    if not runlog_dir.is_absolute():
        runlog_dir = REPO_ROOT / runlog_dir
    since = runlog_triage.parse_since_date(args.since_date)
    records = runlog_triage.apply_filters(runlog_triage.load_records(runlog_dir), since, args.contains)
    records = [
        record
        for record in runlog_triage.latest_first(records)
        if record.get("verdict") == "valid_reached_stage20"
    ]
    if args.limit is not None:
        records = records[: args.limit]
    return records


def run_rsp_summary(rsp_path: Path, flag: str, limit: int, timeout: float) -> dict[str, Any]:
    cmd = [
        sys.executable,
        str(RSP_TRACE_SUMMARY),
        str(rsp_path),
        flag,
        "--limit",
        str(limit),
    ]
    try:
        proc = subprocess.run(
            cmd,
            cwd=str(REPO_ROOT),
            text=True,
            capture_output=True,
            timeout=timeout,
            check=False,
        )
    except subprocess.TimeoutExpired as exc:
        return {
            "cmd": cmd,
            "returncode": None,
            "stdout": exc.stdout or "",
            "stderr": exc.stderr or "",
            "error": f"timeout after {timeout:g}s",
        }
    return {
        "cmd": cmd,
        "returncode": proc.returncode,
        "stdout": proc.stdout,
        "stderr": proc.stderr,
        "error": None if proc.returncode == 0 else f"returncode {proc.returncode}",
    }


def parse_provider_pairs(text: str) -> list[dict[str, Any]]:
    pairs: list[dict[str, Any]] = []
    for match in PROVIDER_PAIR_RE.finditer(text):
        pairs.append(
            {
                "index": int(match.group("index")),
                "first": match.group("first").lower(),
                "second": match.group("second").lower(),
            }
        )
    return pairs


def parse_item_call_indices(text: str) -> list[dict[str, int]]:
    indices: list[dict[str, int]] = []
    for item in text.split():
        index_text, sep, rest = item.partition("/hits=")
        if not sep:
            continue
        indices.append({"index": parse_int(index_text), "hits": parse_int(rest)})
    return indices


def provider_item_count(provider: dict[str, Any]) -> int | None:
    for key in ("provider_count_field", "owner_counts"):
        value = first_value(provider.get(key))
        if value is not None:
            parsed = parse_int(value)
            if parsed:
                return parsed
    pairs = provider.get("provider_pairs")
    if isinstance(pairs, list) and pairs:
        return len(pairs)
    indices = provider.get("provider_indices")
    if isinstance(indices, list) and indices:
        return len(indices)
    return None


def enrich_provider(provider: dict[str, Any]) -> None:
    indices = sorted({parse_int(index) for index in provider.get("provider_indices", [])})
    if indices:
        provider["provider_indices"] = [hex8(index) for index in indices]
    count = provider_item_count(provider)
    if count is not None:
        provider["provider_item_count"] = count


def parse_provider_stdout(stdout: str) -> dict[str, Any]:
    evidence: dict[str, Any] = {
        "matched": None,
        "providers": [],
        "active_80822009_002d": None,
        "healthy_80822007_002d": None,
    }
    providers: list[dict[str, Any]] = evidence["providers"]
    current: dict[str, Any] | None = None
    in_summary = False

    for line in stdout.splitlines():
        stripped = line.strip()
        if stripped.startswith("matched_stage20_selector_provider="):
            evidence["matched"] = parse_int(stripped.split("=", 1)[1])
            continue
        if stripped == "provider_summary":
            in_summary = True
            current = None
            continue
        if not in_summary:
            continue

        if line.startswith("  owner="):
            kv = parse_kv(stripped)
            owner = kv.get("owner", "/")
            owner_event, _sep, owner_ident = owner.partition("/")
            provider = {
                "owner": owner,
                "owner_event": clean_hex_text(owner_event),
                "owner_ident": clean_hex_text(owner_ident),
                "owner_row": normalize_row(kv.get("row")),
                "provider": kv.get("provider"),
                "hits": parse_int(kv.get("hits")),
                "labels": [item for item in kv.get("labels", "").split(",") if item],
                "owner_flags": split_hex_values(kv.get("owner_flags")),
                "owner_counts": split_hex_values(kv.get("owner_counts")),
                "owner_currents": split_hex_values(kv.get("owner_currents")),
                "provider_count_field": split_hex_values(kv.get("provider_count_field")),
                "count_returns": split_hex_values(kv.get("count_returns")),
                "provider_pairs": [],
                "item_call_indices": [],
                "provider_indices": [],
            }
            providers.append(provider)
            current = provider
            continue

        if current is None or not line.startswith("    "):
            continue

        if stripped.startswith("provider_pairs="):
            current["provider_pairs"] = parse_provider_pairs(stripped.split("=", 1)[1])
        elif stripped.startswith("item_call_indices="):
            current["item_call_indices"] = parse_item_call_indices(stripped.split("=", 1)[1])
        elif stripped.startswith("item_return_pairs="):
            current["item_return_pairs"] = stripped.split("=", 1)[1]
        elif stripped.startswith("item_return_children="):
            current["item_return_children"] = stripped.split("=", 1)[1]
        elif stripped.startswith("item_return_targets="):
            text = stripped.split("=", 1)[1]
            current["item_return_targets"] = text
            current.setdefault("provider_indices", []).extend(ITEM_INDEX_RE.findall(text))
        elif stripped.startswith("provider_pair_targets="):
            text = stripped.split("=", 1)[1]
            current["provider_pair_targets"] = text
            current.setdefault("provider_indices", []).extend(ITEM_INDEX_RE.findall(text))

    for provider in providers:
        enrich_provider(provider)
        if provider.get("owner_event") == "80822009" and provider.get("owner_row") == "002d":
            evidence["active_80822009_002d"] = provider
        if provider.get("owner_event") == "80822007" and provider.get("owner_row") == "002d":
            evidence["healthy_80822007_002d"] = provider
    return evidence


def parse_hits(value: str | None) -> int:
    if value is None:
        return 0
    match = HITS_RE.search(value)
    return int(match.group(1)) if match else 0


def parse_handoff_stdout(stdout: str) -> dict[str, Any]:
    evidence: dict[str, Any] = {
        "matched": None,
        "route_80822009": {"0032": [], "0013": []},
        "installer_80822009": {"0032": [], "0013": []},
        "target_current_80822009": {"0032": [], "0013": []},
        "route_summary": {},
    }
    section: str | None = None
    headers = {
        "target_current_80822009",
        "route_80822009",
        "installer_80822009",
        "dispatch_80822009",
    }

    for line in stdout.splitlines():
        stripped = line.strip()
        if stripped.startswith("matched_stage20_current_handoff_focused_hits="):
            evidence["matched"] = parse_int(stripped.split("=", 1)[1])
            continue
        if stripped in headers:
            section = stripped
            continue
        if not stripped.startswith("hits=") or section is None:
            continue

        kv = parse_kv(stripped)
        entry = {
            "hits": parse_int(kv.get("hits")),
            "pc": clean_hex_text(kv.get("pc")),
            "phase": kv.get("phase"),
            "row_head": kv.get("row_head"),
            "row_id": clean_hex_text(kv.get("row_id")),
            "dep": clean_hex_text(kv.get("dep")),
            "direct": clean_hex_text(kv.get("direct")),
            "owner": clean_hex_text(kv.get("owner")),
            "ident": clean_hex_text(kv.get("ident")),
            "current_slot_obj": clean_hex_text(kv.get("current_slot_obj")),
            "object_current60": clean_hex_text(kv.get("object_current60")),
            "target": clean_hex_text(kv.get("target")),
            "current": clean_hex_text(kv.get("current")),
            "current_flags": clean_hex_text(kv.get("current_flags")),
        }

        if section == "route_80822009":
            row = normalize_row(kv.get("owner_row"))
            if row in evidence["route_80822009"]:
                evidence["route_80822009"][row].append(entry)
        elif section == "installer_80822009":
            ident = clean_hex_text(kv.get("ident"))
            row = normalize_row(ident[:4] if ident else None)
            if row in evidence["installer_80822009"]:
                evidence["installer_80822009"][row].append(entry)
        elif section == "target_current_80822009":
            ident = clean_hex_text(kv.get("ident"))
            row = normalize_row(ident[:4] if ident else None)
            if row in evidence["target_current_80822009"]:
                evidence["target_current_80822009"][row].append(entry)

    evidence["route_summary"] = {
        row: summarize_route_row(
            evidence["route_80822009"][row],
            evidence["installer_80822009"][row],
            evidence["target_current_80822009"][row],
        )
        for row in ("0032", "0013")
    }
    return evidence


def short_word(value: str) -> str:
    cleaned = clean_hex_text(value) or "0"
    return f"{parse_int(cleaned):x}"


def short_row_head(row_head: str | None) -> str | None:
    if not row_head:
        return None
    return ",".join(short_word(part) for part in row_head.split(","))


def summarize_route_row(
    route_entries: list[dict[str, Any]],
    installer_entries: list[dict[str, Any]],
    target_entries: list[dict[str, Any]],
) -> dict[str, Any]:
    row_heads = sorted({entry["row_head"] for entry in route_entries if entry.get("row_head")})
    decisions: list[dict[str, Any]] = []
    fallback_hits = 0
    route_install_hits = 0

    for entry in route_entries:
        phase = entry.get("phase")
        if phase == "route-decision":
            decisions.append(
                {
                    "dep": entry.get("dep"),
                    "direct": entry.get("direct"),
                    "row_id": entry.get("row_id"),
                    "hits": entry.get("hits"),
                }
            )
        elif phase == "route-fallback":
            fallback_hits += int(entry.get("hits") or 0)
        elif phase in ("route-installer-call", "route-installer-return"):
            route_install_hits += int(entry.get("hits") or 0)

    installer_phase_hits: Counter[str] = Counter()
    installer_store_hits = 0
    for entry in installer_entries:
        phase = str(entry.get("phase") or "")
        installer_phase_hits[phase] += int(entry.get("hits") or 0)
        if phase in ("installer-store", "installer-copy", "installer-return"):
            installer_store_hits += int(entry.get("hits") or 0)

    target_phase_hits: Counter[str] = Counter()
    target_store_hits = 0
    for entry in target_entries:
        phase = str(entry.get("phase") or "")
        target_phase_hits[phase] += int(entry.get("hits") or 0)
        if phase == "target-store":
            target_store_hits += int(entry.get("hits") or 0)

    return {
        "route_hit_count": sum(int(entry.get("hits") or 0) for entry in route_entries),
        "row_heads": row_heads,
        "row_heads_short": [short_row_head(head) for head in row_heads],
        "decisions": decisions,
        "fallback_hits": fallback_hits,
        "route_install_hits": route_install_hits,
        "installer_phase_hits": dict(installer_phase_hits),
        "installer_store_hits": installer_store_hits,
        "target_phase_hits": dict(target_phase_hits),
        "target_store_hits": target_store_hits,
    }


def summarize_selector_state(counter: Counter[tuple[int, int, int, int, int]]) -> dict[str, Any] | None:
    if not counter:
        return None
    flags_counter: Counter[int] = Counter()
    mode_counter: Counter[int] = Counter()
    count_counter: Counter[int] = Counter()
    current_counter: Counter[int] = Counter()
    ident_counter: Counter[int] = Counter()
    for (ident, flags, mode, count, current), hits in counter.items():
        ident_counter[ident] += hits
        flags_counter[flags] += hits
        mode_counter[mode] += hits
        count_counter[count] += hits
        current_counter[current] += hits
    return {
        "hits": sum(counter.values()),
        "idents": [hex8(value) for value, _hits in ident_counter.most_common(4)],
        "owner_flags": [hex8(value) for value, _hits in flags_counter.most_common(4)],
        "owner_modes": [hex8(value) for value, _hits in mode_counter.most_common(4)],
        "owner_counts": [hex8(value) for value, _hits in count_counter.most_common(4)],
        "owner_currents": [hex8(value) for value, _hits in current_counter.most_common(4)],
    }


def scan_selector_states(rsp_path: Path) -> dict[str, Any]:
    if rsp_trace is None:
        return {"error": "rsp_trace_summary import failed"}

    state_counters: dict[str, Counter[tuple[int, int, int, int, int]]] = {
        name: Counter() for name in TARGET_SELECTOR_STATES.values()
    }
    pointer_counters: dict[str, Counter[int]] = {
        name: Counter() for name in TARGET_SELECTOR_STATES.values()
    }
    provider_counters: dict[str, Counter[int]] = {
        name: Counter() for name in TARGET_SELECTOR_STATES.values()
    }

    try:
        for values, mem in rsp_trace.iter_hit_fields(rsp_path):
            for reg_name in SELECTOR_SCAN_REGS:
                event, ident, row, flags, mode, count, current = rsp_trace.stage20_selector_fields_for_reg(
                    values, mem, reg_name
                )
                name = TARGET_SELECTOR_STATES.get((event, row))
                if not name:
                    continue
                state_counters[name][(ident, flags, mode, count, current)] += 1
                pointer = int(values.get(reg_name, 0)) & 0xFFFFFFFF
                if pointer:
                    pointer_counters[name][pointer] += 1
                words = rsp_trace.words_for_reg(values, mem, reg_name)
                provider = rsp_trace.word_at(words, 0x178 // 4)
                if provider:
                    provider_counters[name][provider] += 1
    except Exception as exc:  # noqa: BLE001 - keep the run report usable.
        return {"error": f"{type(exc).__name__}: {exc}"}

    out: dict[str, Any] = {}
    for name, counter in state_counters.items():
        summary = summarize_selector_state(counter)
        if summary is None:
            out[name] = None
            continue
        summary["pointers"] = [hex8(value) for value, _hits in pointer_counters[name].most_common(4)]
        summary["provider_pointers"] = [hex8(value) for value, _hits in provider_counters[name].most_common(4)]
        out[name] = summary
    return out


def provider_text(provider: dict[str, Any] | None) -> str:
    if not provider:
        return "-"
    count = provider.get("provider_item_count")
    if count is None:
        count = parse_int(first_value(provider.get("owner_counts")), default=-1)
    count_text = "-" if count is None or count < 0 else str(count)
    indices = provider.get("provider_indices") or [hex8(pair["index"]) for pair in provider.get("provider_pairs", [])]
    index_text = ",".join(str(parse_int(index)) for index in indices[:6]) if indices else "-"
    return (
        f"p={provider.get('provider') or '-'} "
        f"flags={first_value(provider.get('owner_flags')) or '-'} "
        f"count={count_text} cur={first_value(provider.get('owner_currents')) or '-'} "
        f"idx={index_text}"
    )


def selector_scan_text(summary: dict[str, Any] | None) -> str:
    if not summary:
        return "-"
    provider = first_value(summary.get("provider_pointers"))
    provider_text_part = f" p=0x{provider}" if provider else ""
    return (
        f"flags={first_value(summary.get('owner_flags')) or '-'} "
        f"count={parse_int(first_value(summary.get('owner_counts')), default=-1)} "
        f"cur={first_value(summary.get('owner_currents')) or '-'}"
        f"{provider_text_part}"
    )


def route_row_text(summary: dict[str, Any] | None) -> str:
    if not summary:
        return "-"
    head = first_value(summary.get("row_heads_short")) or "-"
    decisions = summary.get("decisions") or []
    if decisions:
        decision_text = ",".join(
            f"{item.get('dep') or '-'}/{item.get('direct') or '-'}@{item.get('row_id') or '-'}"
            for item in decisions[:3]
        )
    else:
        decision_text = "-"
    notes: list[str] = []
    if summary.get("fallback_hits"):
        notes.append(f"fb={summary['fallback_hits']}")
    if summary.get("route_install_hits"):
        notes.append(f"rinst={summary['route_install_hits']}")
    if summary.get("installer_store_hits"):
        notes.append(f"store={summary['installer_store_hits']}")
    if summary.get("target_store_hits"):
        notes.append(f"curstore={summary['target_store_hits']}")
    note_text = " ".join(notes) if notes else "-"
    return f"head={head} dec={decision_text} {note_text}"


def derive_symptoms(report: dict[str, Any]) -> list[str]:
    symptoms: list[str] = []
    if not report.get("rsp_available"):
        return ["no_stage20_rsp"]

    provider = report.get("provider_summary", {}).get("active_80822009_002d")
    active_scan = report.get("selector_scan", {}).get("active_80822009_002d")
    if provider:
        count = provider.get("provider_item_count")
        if count is None:
            count = parse_int(first_value(provider.get("owner_counts")), default=-1)
        current = first_value(provider.get("owner_currents"))
        if count == 3 and current == "ffffffff":
            symptoms.append("active_provider_3_current_ff")
        elif count is not None:
            symptoms.append(f"active_provider_count_{count}")
    elif active_scan:
        count = parse_int(first_value(active_scan.get("owner_counts")), default=-1)
        current = first_value(active_scan.get("owner_currents"))
        if count == 3 and current == "ffffffff":
            symptoms.append("active_selector_3_current_ff")
        else:
            symptoms.append("no_active_provider_summary")
    else:
        symptoms.append("no_active_provider_summary")

    sibling = (
        report.get("provider_summary", {}).get("healthy_80822007_002d")
        or report.get("selector_scan", {}).get("healthy_80822007_002d")
    )
    if sibling:
        count = parse_int(first_value(sibling.get("owner_counts")), default=-1)
        current = first_value(sibling.get("owner_currents"))
        if count == 7 and current in ("00000001", "1"):
            symptoms.append("healthy_sibling_7_current_1")
    else:
        symptoms.append("no_healthy_sibling_002d")

    route_summary = report.get("current_handoff", {}).get("route_summary", {})
    row32 = route_summary.get("0032") or {}
    row13 = route_summary.get("0013") or {}
    row32_heads = row32.get("row_heads") or []
    row13_heads = row13.get("row_heads") or []
    if any(str(head).startswith("0000000d,") for head in [*row32_heads, *row13_heads]):
        symptoms.append("bad_route_row0d")
    if row32.get("fallback_hits") and (row13.get("route_install_hits") or row13.get("installer_store_hits")):
        symptoms.append("accepting_rows_not_selected")
    if not row32.get("route_hit_count") and not row13.get("route_hit_count"):
        symptoms.append("no_route_80822009")
    return symptoms


def build_report(record: dict[str, Any], args: argparse.Namespace) -> dict[str, Any]:
    rsp_path = resolve_repo_path(record.get("rsp_path"))
    server_path = resolve_repo_path(record.get("server_path"))
    report: dict[str, Any] = {
        "run_id": record.get("run_id"),
        "timestamp": record.get("timestamp"),
        "label": record.get("label"),
        "verdict": record.get("verdict"),
        "stage20_reached": record.get("stage20_reached"),
        "push_count_max": record.get("push_count_max"),
        "push_seq_max": scan_server_seq_max(server_path),
        "seq72_count": record.get("seq72_count"),
        "stage20_0a_index_values": record.get("stage20_0a_index_values") or [],
        "stage20_0a_index_positive_count": record.get("stage20_0a_index_positive_count"),
        "rsp_probe": record.get("rsp_probe"),
        "rsp_start": record.get("rsp_start"),
        "server_path": relpath(server_path),
        "rsp_path": relpath(rsp_path),
        "summary_path": record.get("summary_path"),
        "rsp_available": bool(rsp_path and rsp_path.exists()),
        "rsp_summary_errors": [],
        "provider_summary": {
            "matched": None,
            "providers": [],
            "active_80822009_002d": None,
            "healthy_80822007_002d": None,
        },
        "current_handoff": {
            "matched": None,
            "route_summary": {"0032": {}, "0013": {}},
        },
        "selector_scan": {},
    }

    if not report["rsp_available"] or rsp_path is None:
        report["symptoms"] = derive_symptoms(report)
        return report

    provider_run = run_rsp_summary(
        rsp_path,
        "--stage20-selector-provider",
        args.rsp_summary_limit,
        args.rsp_timeout,
    )
    if provider_run.get("error"):
        report["rsp_summary_errors"].append(
            {"kind": "stage20-selector-provider", "error": provider_run.get("error"), "stderr": provider_run.get("stderr")}
        )
    report["provider_summary"] = parse_provider_stdout(str(provider_run.get("stdout") or ""))

    handoff_run = run_rsp_summary(
        rsp_path,
        "--stage20-current-handoff-focused",
        args.rsp_summary_limit,
        args.rsp_timeout,
    )
    if handoff_run.get("error"):
        report["rsp_summary_errors"].append(
            {"kind": "stage20-current-handoff-focused", "error": handoff_run.get("error"), "stderr": handoff_run.get("stderr")}
        )
    report["current_handoff"] = parse_handoff_stdout(str(handoff_run.get("stdout") or ""))
    report["selector_scan"] = scan_selector_states(rsp_path)
    if (
        report["provider_summary"].get("healthy_80822007_002d") is None
        and report["selector_scan"].get("healthy_80822007_002d") is not None
    ):
        report["provider_summary"]["healthy_80822007_002d"] = report["selector_scan"]["healthy_80822007_002d"]

    report["symptoms"] = derive_symptoms(report)
    return report


def table_rows(reports: list[dict[str, Any]]) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    for report in reports:
        provider_summary = report.get("provider_summary", {})
        route_summary = report.get("current_handoff", {}).get("route_summary", {})
        sibling = provider_summary.get("healthy_80822007_002d")
        if sibling and "provider" not in sibling:
            sibling_text = selector_scan_text(sibling)
        else:
            sibling_text = provider_text(sibling)
        rows.append(
            {
                "timestamp": report.get("timestamp"),
                "label": report.get("label"),
                "triage": f"{report.get('verdict')} st20={int(bool(report.get('stage20_reached')))}",
                "push": f"seq={report.get('push_seq_max') or '-'} cnt={report.get('push_count_max') or '-'}",
                "idx": ",".join(str(item) for item in report.get("stage20_0a_index_values") or []) or "-",
                "active": provider_text(provider_summary.get("active_80822009_002d")),
                "sibling": sibling_text,
                "route32": route_row_text(route_summary.get("0032")),
                "route13": route_row_text(route_summary.get("0013")),
                "symptoms": ",".join(report.get("symptoms") or []),
            }
        )
    return rows


def print_text_report(reports: list[dict[str, Any]]) -> None:
    columns = [
        ("time", "timestamp", 19),
        ("label", "label", 42),
        ("triage", "triage", 34),
        ("push", "push", 15),
        ("idx", "idx", 9),
        ("active 80822009/002d", "active", 62),
        ("sibling 80822007/002d", "sibling", 48),
        ("route0032", "route32", 52),
        ("route0013", "route13", 52),
        ("symptoms", "symptoms", 58),
    ]
    print(render_table(table_rows(reports), columns))


def json_default(value: Any) -> Any:
    if isinstance(value, Path):
        return str(value)
    raise TypeError(type(value).__name__)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--runlog-dir",
        default=str(DEFAULT_RUNLOG_DIR),
        help="Directory containing summary-*.json files. Defaults to .d1/runlogs.",
    )
    parser.add_argument(
        "--limit",
        type=int,
        default=8,
        help="Latest valid Stage20 runs to report. Use 0 for none.",
    )
    parser.add_argument("--contains", help="Only include runs whose run_id/label contains this substring.")
    parser.add_argument(
        "--since-date",
        help="Only include runs at or after this date. Accepts YYYY-MM-DD, YYYYMMDD, or ISO datetime.",
    )
    parser.add_argument("--jsonl", action="store_true", help="Emit one machine-readable JSON object per run.")
    parser.add_argument(
        "--rsp-summary-limit",
        type=int,
        default=24,
        help="Per-section limit passed to tools/rsp_trace_summary.py.",
    )
    parser.add_argument(
        "--rsp-timeout",
        type=float,
        default=30.0,
        help="Seconds to wait for each saved-log RSP summary subprocess.",
    )
    return parser


def main(argv: list[str]) -> int:
    args = build_parser().parse_args(argv)
    records = load_valid_stage20_records(args)
    if args.limit == 0:
        records = []
    reports = [build_report(record, args) for record in records]
    if args.jsonl:
        for report in reports:
            print(json.dumps(report, sort_keys=True, default=json_default))
    else:
        print_text_report(reports)
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
