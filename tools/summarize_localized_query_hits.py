#!/usr/bin/env python3
"""Summarize QuickTag find_localized_values output.

The QuickTag helper prints one row per localized text hit plus optional
``summary query=... hits=...`` lines. This script turns that verbose output
into a compact table that is suitable for RE notes.
"""

from __future__ import annotations

import argparse
from collections import defaultdict
from dataclasses import dataclass
from pathlib import Path
import re


HIT_RE = re.compile(
    r'^query="(?P<query>.*)" tag=(?P<tag>0x[0-9a-fA-F]+) '
    r"offset=(?P<offset>0x[0-9a-fA-F]+) hash=(?P<hash>0x[0-9a-fA-F]+) "
    r'value="(?P<value>.*)"$'
)
SUMMARY_RE = re.compile(r'^summary query="(?P<query>.*)" hits=(?P<hits>\d+)$')


@dataclass(frozen=True)
class LocalizedHit:
    query: str
    tag: str
    offset: str
    hash_value: str
    value: str


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("log", type=Path)
    parser.add_argument(
        "--query",
        action="append",
        default=[],
        help="query to include; may be repeated. Defaults to every query in first-seen order.",
    )
    parser.add_argument(
        "--max-examples",
        type=int,
        default=4,
        help="maximum representative tag/hash/offset examples per query",
    )
    parser.add_argument(
        "--format",
        choices=("markdown", "tsv"),
        default="markdown",
    )
    return parser.parse_args()


def parse_log(path: Path) -> tuple[dict[str, list[LocalizedHit]], dict[str, int], list[str]]:
    hits: dict[str, list[LocalizedHit]] = defaultdict(list)
    summaries: dict[str, int] = {}
    order: list[str] = []
    seen_queries: set[str] = set()

    with path.open("r", encoding="utf-8") as infile:
        for line_no, line in enumerate(infile, 1):
            line = line.rstrip("\n")
            if not line:
                continue
            summary = SUMMARY_RE.match(line)
            if summary:
                query = summary.group("query")
                summaries[query] = int(summary.group("hits"))
                if query not in seen_queries:
                    seen_queries.add(query)
                    order.append(query)
                continue
            hit = HIT_RE.match(line)
            if not hit:
                raise ValueError(f"{path}:{line_no}: unrecognized line: {line!r}")
            query = hit.group("query")
            if query not in seen_queries:
                seen_queries.add(query)
                order.append(query)
            hits[query].append(
                LocalizedHit(
                    query=query,
                    tag=hit.group("tag").lower(),
                    offset=hit.group("offset").lower(),
                    hash_value=hit.group("hash").lower(),
                    value=hit.group("value"),
                )
            )
    return hits, summaries, order


def examples_for(hits: list[LocalizedHit], max_examples: int) -> str:
    if max_examples <= 0 or not hits:
        return "-"
    seen: set[tuple[str, str, str]] = set()
    examples: list[str] = []
    for hit in hits:
        key = (hit.tag, hit.offset, hit.hash_value)
        if key in seen:
            continue
        seen.add(key)
        examples.append(f"{hit.tag}@{hit.offset}/{hit.hash_value}")
        if len(examples) >= max_examples:
            break
    if len(seen) < len({(hit.tag, hit.offset, hit.hash_value) for hit in hits}):
        examples.append("...")
    return ", ".join(examples)


def unique_values(values: list[str], limit: int = 8) -> str:
    unique = list(dict.fromkeys(values))
    rendered = unique[:limit]
    if len(unique) > limit:
        rendered.append("...")
    return ", ".join(rendered) if rendered else "-"


def emit_markdown(
    queries: list[str],
    hits: dict[str, list[LocalizedHit]],
    summaries: dict[str, int],
    *,
    max_examples: int,
) -> None:
    print("| query | hits | unique_hashes | unique_values | examples |")
    print("| --- | ---: | --- | --- | --- |")
    for query in queries:
        query_hits = hits.get(query, [])
        count = summaries.get(query, len(query_hits))
        hashes = unique_values([hit.hash_value for hit in query_hits])
        values = unique_values([hit.value for hit in query_hits])
        examples = examples_for(query_hits, max_examples)
        print(f"| {query} | {count} | {hashes} | {values} | {examples} |")


def emit_tsv(
    queries: list[str],
    hits: dict[str, list[LocalizedHit]],
    summaries: dict[str, int],
    *,
    max_examples: int,
) -> None:
    print("query\thits\tunique_hashes\tunique_values\texamples")
    for query in queries:
        query_hits = hits.get(query, [])
        count = summaries.get(query, len(query_hits))
        hashes = unique_values([hit.hash_value for hit in query_hits])
        values = unique_values([hit.value for hit in query_hits])
        examples = examples_for(query_hits, max_examples)
        print(f"{query}\t{count}\t{hashes}\t{values}\t{examples}")


def main() -> int:
    args = parse_args()
    hits, summaries, order = parse_log(args.log)
    queries = args.query or order
    if args.format == "markdown":
        emit_markdown(queries, hits, summaries, max_examples=args.max_examples)
    else:
        emit_tsv(queries, hits, summaries, max_examples=args.max_examples)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
