#!/usr/bin/env python3
"""Summarize existing bootflow runlogs into compact triage verdicts.

This is intentionally read-only: it scans .d1/runlogs/summary-*.json and the
paired server logs referenced by those summaries.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
import datetime as dt
import json
from pathlib import Path
import re
import sys
from typing import Any


REPO_ROOT = Path(__file__).resolve().parents[1]
DEFAULT_RUNLOG_DIR = REPO_ROOT / ".d1/runlogs"

VERDICTS = (
    "valid_reached_stage20",
    "valid_pre_stage20_negative",
    "tooling_artifact",
    "milestone_timeout",
    "rsp_timeout_or_dump_failure",
    "emulator_or_server_failure",
    "unknown",
)

RUN_ID_RE = re.compile(r"^(?P<date>\d{8})-(?P<time>\d{6})(?:-(?P<label>.*))?$")
SERVER_TIMESTAMP_RE = re.compile(r"time=(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})")
MODE_RE = re.compile(r"\bmode=([^\s\"]+)")
PUSH_COUNT_RE = re.compile(r"\bpush_count=(\d+)")
STAGE20_INDEX_RE = re.compile(r"\bstage20_0a_index=(\d+)")
SEQ72_RE = re.compile(r"\bseq=72\b")

SERVER_PATTERNS = {
    "payload_len_1080_count": "payload_len=1080",
    "generated_completion_request_count": "generated-completion-request",
    "generated_completion_ack_request_count": "generated-completion-ack-request",
    "generated_completion_ack_status_count": "generated-completion-ack-status",
    "keepalive_request_count": "keepalive-request",
    "client_disconnect_count": "client disconnected",
    "bap_client_disconnect_count": "bap client disconnected",
}


def relpath(path: str | None) -> str | None:
    if not path:
        return None
    p = Path(path).expanduser()
    try:
        return str(p.resolve().relative_to(REPO_ROOT))
    except Exception:
        return str(p)


def derive_from_run_id(run_id: str) -> tuple[str | None, str]:
    match = RUN_ID_RE.match(run_id)
    if not match:
        return None, run_id
    raw = f"{match.group('date')}{match.group('time')}"
    try:
        stamp = dt.datetime.strptime(raw, "%Y%m%d%H%M%S").strftime("%Y-%m-%d %H:%M:%S")
    except ValueError:
        stamp = None
    label = match.group("label") or ""
    return stamp, label


def parse_since_date(value: str | None) -> dt.datetime | None:
    if not value:
        return None
    for fmt in ("%Y-%m-%d", "%Y%m%d", "%Y-%m-%dT%H:%M:%S", "%Y-%m-%d %H:%M:%S"):
        try:
            parsed = dt.datetime.strptime(value, fmt)
            if fmt in ("%Y-%m-%d", "%Y%m%d"):
                return parsed.replace(hour=0, minute=0, second=0)
            return parsed
        except ValueError:
            pass
    raise SystemExit(f"invalid --since-date {value!r}; use YYYY-MM-DD, YYYYMMDD, or ISO datetime")


def timestamp_datetime(record: dict[str, Any]) -> dt.datetime | None:
    stamp = record.get("timestamp")
    if not isinstance(stamp, str) or not stamp:
        return None
    try:
        return dt.datetime.strptime(stamp, "%Y-%m-%d %H:%M:%S")
    except ValueError:
        return None


def argv_value(argv: list[Any], flag: str) -> str | None:
    for index, item in enumerate(argv):
        text = str(item)
        if text == flag and index + 1 < len(argv):
            return str(argv[index + 1])
        if text.startswith(f"{flag}="):
            return text.split("=", 1)[1]
    return None


def cmd_rsp_probe(cmd: Any) -> str | None:
    if not isinstance(cmd, list):
        return None
    parts = [str(part) for part in cmd]
    for index, part in enumerate(parts):
        if part.endswith("rpcs3_rsp_probe.py") and index + 1 < len(parts):
            return parts[index + 1]
    return None


def short_rc(value: Any) -> str:
    if value is None:
        return "-"
    return str(value)


def coerce_int(value: Any) -> int | None:
    if value is None:
        return None
    try:
        return int(value)
    except (TypeError, ValueError):
        return None


def read_json(path: Path) -> tuple[dict[str, Any] | None, str | None]:
    try:
        with path.open("r", encoding="utf-8", errors="replace") as handle:
            data = json.load(handle)
    except Exception as exc:  # noqa: BLE001 - malformed runlog should not abort triage.
        return None, f"{type(exc).__name__}: {exc}"
    if not isinstance(data, dict):
        return None, f"summary root is {type(data).__name__}, expected object"
    return data, None


def scan_server_log(path_text: str | None) -> dict[str, Any]:
    counters: dict[str, Any] = {
        "server_log_exists": False,
        "server_log_error": None,
        "stage20_0a_index_count": 0,
        "stage20_0a_index_positive_count": 0,
        "stage20_0a_index_values": [],
        "payload_len_1080_count": 0,
        "generated_completion_request_count": 0,
        "generated_completion_ack_request_count": 0,
        "generated_completion_ack_status_count": 0,
        "keepalive_request_count": 0,
        "client_disconnect_count": 0,
        "bap_client_disconnect_count": 0,
        "seq72_count": 0,
        "push_count_values": [],
        "push_count_max": None,
        "server_first_timestamp": None,
        "server_push_mode": None,
        "server_response_mode": None,
        "server_0a_response_disabled_count": 0,
    }
    if not path_text:
        counters["server_log_error"] = "missing server log path"
        return counters
    path = Path(path_text).expanduser()
    if not path.is_absolute():
        path = REPO_ROOT / path
    if not path.exists():
        counters["server_log_error"] = "server log missing"
        return counters

    counters["server_log_exists"] = True
    stage20_values: set[int] = set()
    push_values: list[int] = []
    try:
        with path.open("r", encoding="utf-8", errors="replace") as handle:
            for line in handle:
                if counters["server_first_timestamp"] is None:
                    match = SERVER_TIMESTAMP_RE.search(line)
                    if match:
                        counters["server_first_timestamp"] = match.group(1).replace("T", " ")
                for key, needle in SERVER_PATTERNS.items():
                    if needle in line:
                        counters[key] += line.count(needle)
                if "stage20_0a_index=" in line:
                    for match in STAGE20_INDEX_RE.finditer(line):
                        value = int(match.group(1))
                        counters["stage20_0a_index_count"] += 1
                        if value > 0:
                            counters["stage20_0a_index_positive_count"] += 1
                            stage20_values.add(value)
                if "seq=72" in line:
                    counters["seq72_count"] += len(SEQ72_RE.findall(line))
                if "push_count=" in line:
                    for match in PUSH_COUNT_RE.finditer(line):
                        push_values.append(int(match.group(1)))
                if counters["server_push_mode"] is None and "push plan built" in line:
                    match = MODE_RE.search(line)
                    if match:
                        counters["server_push_mode"] = match.group(1)
                if counters["server_response_mode"] is None and "generated encrypted response sent" in line:
                    match = MODE_RE.search(line)
                    if match:
                        counters["server_response_mode"] = match.group(1)
                if "bap 0x0a response disabled" in line:
                    counters["server_0a_response_disabled_count"] += 1
    except Exception as exc:  # noqa: BLE001 - keep producing records for the other runs.
        counters["server_log_error"] = f"{type(exc).__name__}: {exc}"

    counters["stage20_0a_index_values"] = sorted(stage20_values)
    counters["push_count_values"] = push_values
    counters["push_count_max"] = max(push_values) if push_values else None
    return counters


def extract_paths(summary_path: Path, data: dict[str, Any] | None) -> dict[str, str | None]:
    logs = data.get("logs") if isinstance(data, dict) else None
    if not isinstance(logs, dict):
        run_id = summary_path.name.removeprefix("summary-").removesuffix(".json")
        return {
            "summary_path": relpath(str(summary_path)),
            "server_path": relpath(str(summary_path.with_name(f"server-{run_id}.log"))),
            "rsp_path": relpath(str(summary_path.with_name(f"rsp-{run_id}.log"))),
            "status_path": relpath(str(summary_path.with_name(f"status-{run_id}-before-stop.json"))),
        }
    return {
        "summary_path": relpath(str(logs.get("summary") or summary_path)),
        "server_path": relpath(logs.get("server")),
        "rsp_path": relpath(logs.get("rsp")),
        "status_path": relpath(logs.get("status")),
    }


def has_rsp_failure(data: dict[str, Any]) -> bool:
    for key in ("rsp", "rsp_dump_after_wait"):
        item = data.get(key)
        if not isinstance(item, dict):
            continue
        rc = coerce_int(item.get("returncode"))
        if rc not in (None, 0):
            return True
        if item.get("timed_out"):
            return True
    error = str(data.get("error") or "").lower()
    return "rsp" in error and "timeout" in error


def classify(record: dict[str, Any], data: dict[str, Any] | None, malformed_error: str | None) -> str:
    if malformed_error:
        return "tooling_artifact"
    if data is None:
        return "unknown"

    error = str(data.get("error") or "")
    error_lower = error.lower()
    server_rc = coerce_int(data.get("server_returncode"))

    if server_rc not in (None, 0):
        return "emulator_or_server_failure"
    if "server exited early" in error_lower or "rpcs3 already appears" in error_lower:
        return "emulator_or_server_failure"

    milestones = data.get("milestones")
    missing = milestones.get("missing") if isinstance(milestones, dict) else None
    if error_lower == "milestone timeout" or missing:
        return "milestone_timeout"

    if has_rsp_failure(data):
        return "rsp_timeout_or_dump_failure"

    if record.get("stage20_reached"):
        return "valid_reached_stage20"

    if isinstance(milestones, dict) and milestones.get("ok") is True:
        return "valid_pre_stage20_negative"

    return "unknown"


def build_record(summary_path: Path) -> dict[str, Any]:
    data, malformed_error = read_json(summary_path)
    run_id = str((data or {}).get("run_id") or summary_path.name.removeprefix("summary-").removesuffix(".json"))
    timestamp, label = derive_from_run_id(run_id)
    paths = extract_paths(summary_path, data)
    server_scan = scan_server_log(paths.get("server_path"))

    bootflow = data.get("bootflow") if isinstance(data, dict) else {}
    if not isinstance(bootflow, dict):
        bootflow = {}
    argv = bootflow.get("argv")
    if not isinstance(argv, list):
        argv = []
    milestones = data.get("milestones") if isinstance(data, dict) else {}
    if not isinstance(milestones, dict):
        milestones = {}
    rsp = data.get("rsp") if isinstance(data, dict) else None
    if not isinstance(rsp, dict):
        rsp = {}

    wait_log = bootflow.get("wait_log")
    if not isinstance(wait_log, list):
        wait_log = list((milestones.get("seen") or [])) + list((milestones.get("missing") or []))

    rsp_probe = argv_value(argv, "--rsp-probe") or cmd_rsp_probe(rsp.get("cmd"))
    rsp_start = bootflow.get("rsp_start") or argv_value(argv, "--rsp-start")
    bap_push_mode = argv_value(argv, "--bap-push-mode") or server_scan.get("server_push_mode")
    response_mode = argv_value(argv, "--bap-0a-response") or server_scan.get("server_response_mode")
    if not response_mode and server_scan.get("server_0a_response_disabled_count"):
        response_mode = "disabled"

    if timestamp is None:
        timestamp = server_scan.get("server_first_timestamp")

    seen = milestones.get("seen") if isinstance(milestones.get("seen"), list) else []
    stage20_reached = bool(
        server_scan.get("payload_len_1080_count")
        or server_scan.get("stage20_0a_index_positive_count")
        or any("payload_len=1080" in str(item) or str(item).startswith("stage20_0a_index=") for item in seen)
    )

    record: dict[str, Any] = {
        "run_id": run_id,
        "timestamp": timestamp,
        "label": label,
        "bap_push_mode": bap_push_mode,
        "response_mode": response_mode,
        "wait_log": [str(item) for item in wait_log],
        "milestones_ok": milestones.get("ok"),
        "milestones_seen": [str(item) for item in (milestones.get("seen") or [])],
        "milestones_missing": [str(item) for item in (milestones.get("missing") or [])],
        "rsp_probe": rsp_probe,
        "rsp_start": rsp_start,
        "rsp_returncode": rsp.get("returncode"),
        "server_returncode": data.get("server_returncode") if isinstance(data, dict) else None,
        "error": data.get("error") if isinstance(data, dict) else malformed_error,
        "summary_malformed": malformed_error,
        "stage20_reached": stage20_reached,
        **paths,
        **server_scan,
    }
    record["verdict"] = classify(record, data, malformed_error)
    return record


def load_records(runlog_dir: Path) -> list[dict[str, Any]]:
    paths = sorted(runlog_dir.glob("summary-*.json"))
    return [build_record(path) for path in paths]


def apply_filters(
    records: list[dict[str, Any]],
    since: dt.datetime | None,
    contains: str | None,
) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    needle = contains.lower() if contains else None
    for record in records:
        if since is not None:
            stamp = timestamp_datetime(record)
            if stamp is None or stamp < since:
                continue
        if needle is not None:
            haystack = f"{record.get('label') or ''} {record.get('run_id') or ''}".lower()
            if needle not in haystack:
                continue
        out.append(record)
    return out


def latest_first(records: list[dict[str, Any]]) -> list[dict[str, Any]]:
    def key(record: dict[str, Any]) -> tuple[str, str]:
        return (str(record.get("timestamp") or ""), str(record.get("run_id") or ""))

    return sorted(records, key=key, reverse=True)


def trunc(value: Any, width: int) -> str:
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


def table(rows: list[dict[str, Any]], columns: list[tuple[str, str, int]]) -> str:
    rendered: list[list[str]] = []
    widths = [len(header) for header, _, _ in columns]
    for row in rows:
        values: list[str] = []
        for index, (_header, key, max_width) in enumerate(columns):
            text = trunc(row.get(key), max_width)
            values.append(text)
            widths[index] = min(max(max_width if max_width <= len(text) else len(text), widths[index]), max_width)
        rendered.append(values)

    header = "  ".join(header.ljust(widths[index]) for index, (header, _, _) in enumerate(columns))
    sep = "  ".join("-" * widths[index] for index in range(len(columns)))
    lines = [header, sep]
    for values in rendered:
        lines.append("  ".join(values[index].ljust(widths[index]) for index in range(len(columns))))
    return "\n".join(lines)


def table_rows(records: list[dict[str, Any]]) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    for record in records:
        rows.append(
            {
                **record,
                "milestones": "ok" if record.get("milestones_ok") else "missing:" + ",".join(record.get("milestones_missing") or []),
                "rsp": f"{record.get('rsp_probe') or '-'}@{record.get('rsp_start') or '-'}:{short_rc(record.get('rsp_returncode'))}",
                "stage20": f"{record.get('stage20_0a_index_positive_count')}/{record.get('payload_len_1080_count')}",
                "generated": f"{record.get('generated_completion_request_count')}/{record.get('generated_completion_ack_request_count')}",
                "push_count": record.get("push_count_max"),
                "server": record.get("server_path"),
                "rsp_path_display": record.get("rsp_path"),
                "status": record.get("status_path"),
            }
        )
    return rows


def print_records(records: list[dict[str, Any]]) -> None:
    columns = [
        ("time", "timestamp", 19),
        ("label", "label", 42),
        ("verdict", "verdict", 28),
        ("milestones", "milestones", 30),
        ("rsp", "rsp", 34),
        ("srv", "server_returncode", 5),
        ("st20", "stage20", 7),
        ("gen/ack", "generated", 7),
        ("ka", "keepalive_request_count", 4),
        ("disc", "client_disconnect_count", 4),
        ("seq72", "seq72_count", 5),
        ("push", "push_count", 5),
        ("bap_mode", "bap_push_mode", 36),
        ("response", "response_mode", 30),
        ("server_path", "server", 44),
        ("rsp_path", "rsp_path_display", 38),
        ("status_path", "status", 38),
    ]
    print(table(table_rows(records), columns))


def json_default(value: Any) -> Any:
    if isinstance(value, Path):
        return str(value)
    raise TypeError(type(value).__name__)


def emit_jsonl(records: list[dict[str, Any]]) -> None:
    for record in records:
        print(json.dumps(record, sort_keys=True, default=json_default))


def summary_payload(records: list[dict[str, Any]], per_verdict_limit: int) -> dict[str, Any]:
    counts = Counter(str(record.get("verdict") or "unknown") for record in records)
    latest_by_verdict: dict[str, list[dict[str, Any]]] = {}
    for verdict in VERDICTS:
        items = [record for record in records if record.get("verdict") == verdict]
        latest_by_verdict[verdict] = latest_first(items)[:per_verdict_limit]
    return {
        "total": len(records),
        "counts": dict(counts),
        "latest_by_verdict": latest_by_verdict,
    }


def print_summary(records: list[dict[str, Any]], per_verdict_limit: int) -> None:
    payload = summary_payload(records, per_verdict_limit)
    counts = Counter(payload["counts"])
    print(f"total {payload['total']}")
    print()
    print("verdict counts")
    for verdict in VERDICTS:
        print(f"{verdict:32} {counts.get(verdict, 0)}")

    columns = [
        ("time", "timestamp", 19),
        ("label", "label", 46),
        ("milestones", "milestones", 26),
        ("rsp", "rsp", 32),
        ("srv", "server_returncode", 5),
        ("st20", "stage20", 7),
        ("gen/ack", "generated", 7),
        ("ka", "keepalive_request_count", 4),
        ("disc", "client_disconnect_count", 4),
        ("seq72", "seq72_count", 5),
        ("push", "push_count", 5),
        ("bap_mode", "bap_push_mode", 42),
        ("response", "response_mode", 30),
    ]
    for verdict in VERDICTS:
        items = payload["latest_by_verdict"].get(verdict) or []
        if not items:
            continue
        print()
        print(f"{verdict} latest {len(items)}")
        print(table(table_rows(items), columns))


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--runlog-dir",
        default=str(DEFAULT_RUNLOG_DIR),
        help="Directory containing summary-*.json files. Defaults to .d1/runlogs.",
    )
    parser.add_argument(
        "--since-date",
        help="Only include runs at or after this date. Accepts YYYY-MM-DD, YYYYMMDD, or ISO datetime.",
    )
    parser.add_argument("--contains", help="Only include runs whose run_id/label contains this substring.")
    parser.add_argument(
        "--limit",
        type=int,
        help="Default/table mode: latest N runs overall. Summary mode: latest N runs per verdict.",
    )
    parser.add_argument("--jsonl", action="store_true", help="Emit JSON Lines records instead of a table.")
    parser.add_argument(
        "--summary",
        action="store_true",
        help="Group by verdict and print latest runs per verdict.",
    )
    return parser


def main(argv: list[str]) -> int:
    args = build_parser().parse_args(argv)
    runlog_dir = Path(args.runlog_dir).expanduser()
    if not runlog_dir.is_absolute():
        runlog_dir = REPO_ROOT / runlog_dir
    since = parse_since_date(args.since_date)
    records = apply_filters(load_records(runlog_dir), since, args.contains)
    records = latest_first(records)

    if args.summary:
        per_verdict_limit = args.limit if args.limit is not None else 5
        if args.jsonl:
            print(json.dumps(summary_payload(records, per_verdict_limit), sort_keys=True, default=json_default))
        else:
            print_summary(records, per_verdict_limit)
        return 0

    if args.limit is not None:
        records = records[: args.limit]
    if args.jsonl:
        emit_jsonl(records)
    else:
        print_records(records)
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
