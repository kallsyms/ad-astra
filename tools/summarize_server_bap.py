#!/usr/bin/env python3
"""Print a compact BAP timeline from d1-server text logs."""

from __future__ import annotations

import argparse
from collections import defaultdict
from dataclasses import dataclass
from pathlib import Path
import re


CLIENT_RE = re.compile(
    r"time=(?P<time>[^ ]+).*msg=\"bap encrypted message\" remote=(?P<remote>[^ ]+) "
    r"id=(?P<id>\d+).*context=(?P<context>\d+).*plaintext_hex=(?P<hex>[0-9a-fA-F]+)"
)
SERVER_RE = re.compile(
    r"time=(?P<time>[^ ]+).*msg=\"bap capture replay encrypted sent\" remote=(?P<remote>[^ ]+) "
    r"id=(?P<id>\d+).*context=(?P<context>\d+).*payload_len=(?P<len>\d+)"
)
CONNECT_RE = re.compile(
    r"time=(?P<time>[^ ]+).*msg=\"bap client (?P<event>connected|disconnected)\" remote=(?P<remote>[^ ]+)"
)
SUMMARY_RE = re.compile(
    r"time=(?P<time>[^ ]+).*msg=\"bap session summary\" remote=(?P<remote>[^ ]+).*"
)


@dataclass
class Entry:
    time: str
    remote: str
    text: str


@dataclass
class GeneratedStat:
    count: int = 0
    key_hits: int = 0
    contexts: list[int] | None = None

    def add(self, context: int, hit_count: int) -> None:
        self.count += 1
        self.key_hits += hit_count
        if self.contexts is None:
            self.contexts = []
        if len(self.contexts) < 8:
            self.contexts.append(context)


def parse_int(text: str) -> int:
    return int(text, 0)


def attr(line: str, key: str) -> str | None:
    match = re.search(rf"\b{re.escape(key)}=\"?([^\" ]*)\"?", line)
    return match.group(1) if match else None


def generated_token_from_plaintext(hex_text: str) -> int | None:
    try:
        raw = bytes.fromhex(hex_text)
    except ValueError:
        return None
    if len(raw) < 8:
        return None
    return int.from_bytes(raw[6:8], "big")


def key_hits_in_plaintext(hex_text: str, keys: set[int]) -> list[str]:
    if not keys:
        return []
    try:
        raw = bytes.fromhex(hex_text)
    except ValueError:
        return []
    hits: list[str] = []
    for key in sorted(keys):
        be = key.to_bytes(8, "big")
        le = key.to_bytes(8, "little")
        offset = raw.find(be)
        if offset >= 0:
            hits.append(f"0x{key:016x}@be+0x{offset:x}")
        offset = raw.find(le)
        if offset >= 0:
            hits.append(f"0x{key:016x}@le+0x{offset:x}")
    return hits


def selected_account_kind_from_plaintext(hex_text: str) -> tuple[int, int, str] | None:
    try:
        raw = bytes.fromhex(hex_text)
    except ValueError:
        return None
    payload = raw[6:]
    if len(payload) < 17:
        return None
    kind = int.from_bytes(payload[9:13], "big")
    declared_len = int.from_bytes(payload[13:17], "big")
    body = payload[17 : 17 + min(declared_len, max(0, len(payload) - 17))]
    return kind, len(body), body[:8].hex()


def describe_client(msg_id: int, line: str, hex_text: str, keys: set[int]) -> str:
    context = attr(line, "context") or "?"
    name = attr(line, "name") or ""
    payload_len = attr(line, "payload_len") or "?"
    extra = ""
    if msg_id == 0x0A:
        token = generated_token_from_plaintext(hex_text)
        if token is not None:
            extra = f" tok=0x{token:04x}"
    elif msg_id == 0x08:
        selected = selected_account_kind_from_plaintext(hex_text)
        if selected is not None:
            kind, body_len, head = selected
            extra = f" kind=0x{kind:02x} body={body_len} head={head}"
    hits = key_hits_in_plaintext(hex_text, keys)
    if hits:
        extra += " keyhit=" + ",".join(hits)
    return f"C>S id=0x{msg_id:x} {name} ctx={context} len={payload_len}{extra}"


def describe_server(msg_id: int, line: str) -> str:
    context = attr(line, "context") or "?"
    name = attr(line, "name") or ""
    payload_len = attr(line, "payload_len") or "?"
    sha = attr(line, "payload_sha256_8")
    extra = ""
    if msg_id == 0x09:
        kind = attr(line, "selected_account_response_kind")
        body_len = attr(line, "selected_account_body_len")
        cap_kind = attr(line, "selected_account_replay_captured_request_kind")
        live_kind = attr(line, "selected_account_replay_live_request_kind")
        if kind:
            extra += f" kind=0x{int(kind):02x}"
        if body_len:
            extra += f" body={body_len}"
        if cap_kind or live_kind:
            cap = int(cap_kind) if cap_kind else -1
            live = int(live_kind) if live_kind else -1
            extra += f" match=0x{cap:02x}>0x{live:02x}"
    elif msg_id == 0x0B:
        head = attr(line, "payload_head") or ""
        if head.startswith("00c8") and len(head) >= 8:
            extra += f" tok=0x{head[4:8]}"
        if "generated_token=" in line:
            extra += f" gen={attr(line, 'generated_token') or ''}"
    if sha:
        extra += f" sha={sha}"
    return f"S>C id=0x{msg_id:x} {name} ctx={context} len={payload_len}{extra}"


def load_entries(path: Path, keys: set[int]) -> dict[str, list[Entry]]:
    streams: dict[str, list[Entry]] = defaultdict(list)
    with path.open("r", encoding="utf-8", errors="replace") as handle:
        for line in handle:
            if match := CONNECT_RE.search(line):
                streams[match.group("remote")].append(
                    Entry(match.group("time"), match.group("remote"), f"-- {match.group('event')} --")
                )
                continue
            if match := CLIENT_RE.search(line):
                msg_id = int(match.group("id"))
                streams[match.group("remote")].append(
                    Entry(
                        match.group("time"),
                        match.group("remote"),
                        describe_client(msg_id, line, match.group("hex"), keys),
                    )
                )
                continue
            if match := SERVER_RE.search(line):
                msg_id = int(match.group("id"))
                streams[match.group("remote")].append(
                    Entry(match.group("time"), match.group("remote"), describe_server(msg_id, line))
                )
                continue
            if match := SUMMARY_RE.search(line):
                streams[match.group("remote")].append(Entry(match.group("time"), match.group("remote"), "-- summary --"))
    return streams


def generated_summary(path: Path, keys: set[int]) -> dict[str, dict[tuple[int | None, int], GeneratedStat]]:
    streams: dict[str, dict[tuple[int | None, int], GeneratedStat]] = defaultdict(
        lambda: defaultdict(GeneratedStat)
    )
    with path.open("r", encoding="utf-8", errors="replace") as handle:
        for line in handle:
            match = CLIENT_RE.search(line)
            if match is None or int(match.group("id")) != 0x0A:
                continue
            hex_text = match.group("hex")
            token = generated_token_from_plaintext(hex_text)
            payload_len = int(attr(line, "payload_len") or "0")
            context = int(match.group("context"))
            hits = key_hits_in_plaintext(hex_text, keys)
            streams[match.group("remote")][(token, payload_len)].add(context, len(hits))
    return streams


def print_generated_summary(path: Path, keys: set[int], remotes: list[str]) -> None:
    streams = generated_summary(path, keys)
    for remote, stats in sorted(streams.items()):
        if remotes and not any(needle in remote for needle in remotes):
            continue
        print(f"\n{remote} generated-completion-summary")
        for (token, payload_len), stat in sorted(
            stats.items(),
            key=lambda item: (
                -item[1].key_hits,
                -item[1].count,
                -1 if item[0][0] is None else item[0][0],
                item[0][1],
            ),
        ):
            token_text = "-" if token is None else f"0x{token:04x}"
            contexts = ",".join(str(context) for context in (stat.contexts or []))
            print(
                f"  token={token_text} len={payload_len} count={stat.count} "
                f"key_hits={stat.key_hits} contexts={contexts}"
            )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("log", type=Path)
    parser.add_argument("--remote", action="append", default=[], help="only show remotes containing this text")
    parser.add_argument("--limit", type=int, default=0, help="max entries per remote; 0 means all")
    parser.add_argument("--ids", default="", help="comma-separated message ids to include, e.g. 0x0a,0x0b,0x7b")
    parser.add_argument("--key", action="append", type=parse_int, default=[], help="u64 runtime key to scan in client plaintext")
    parser.add_argument("--generated-summary", action="store_true", help="summarize generated-completion client tokens")
    parser.add_argument("--summary-only", action="store_true", help="only print requested summaries, not the timeline")
    args = parser.parse_args()

    wanted_ids: set[int] = set()
    for item in args.ids.split(","):
        item = item.strip()
        if item:
            wanted_ids.add(int(item, 0))

    keys = set(args.key)
    if args.generated_summary:
        print_generated_summary(args.log, keys, args.remote)
        if args.summary_only:
            return 0

    streams = load_entries(args.log, keys)
    for remote, entries in sorted(streams.items()):
        if args.remote and not any(needle in remote for needle in args.remote):
            continue
        filtered = entries
        if wanted_ids:
            filtered = [
                entry
                for entry in entries
                if any(f"id=0x{msg_id:x} " in entry.text for msg_id in wanted_ids)
                or entry.text.startswith("--")
            ]
        if args.limit > 0:
            filtered = filtered[: args.limit]
        print(f"\n{remote} entries={len(entries)}")
        for index, entry in enumerate(filtered):
            print(f"  [{index:03}] {entry.time} {entry.text}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
