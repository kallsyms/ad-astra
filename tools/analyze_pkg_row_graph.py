#!/usr/bin/env python3
"""Find package-row reference paths among extracted Tiger row payloads.

This operates on already-extracted ``*_ref-*_type-*.bin`` files. It scans row
payloads for 32-bit references to other extracted row tags, adds filename
``ref`` edges when the referenced tag is also present in the corpus, and then
reports connected components or shortest paths between source and target row
sets.
"""

from __future__ import annotations

import argparse
from collections import deque
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label  # noqa: E402


@dataclass(frozen=True)
class Row:
    path: Path
    tag: int
    ref: int
    data: bytes


@dataclass(frozen=True)
class Edge:
    source: int
    target: int
    detail: str


def parse_int(text: str) -> int:
    return int(text, 0)


def collect_rows(paths: list[Path]) -> dict[int, Row]:
    rows: dict[int, Row] = {}
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        if parsed is None:
            continue
        tag, ref = parsed
        rows[tag] = Row(path=path, tag=tag, ref=ref, data=path.read_bytes())
    return rows


def word_at(data: bytes, offset: int) -> int:
    return int.from_bytes(data[offset : offset + 4], "big")


def payload_ref_edges(row: Row, tag_set: set[int], *, unaligned: bool) -> list[Edge]:
    edges: list[Edge] = []
    step = 1 if unaligned else 4
    for offset in range(0, max(0, len(row.data) - 3), step):
        value = word_at(row.data, offset)
        if value in tag_set and value != row.tag:
            edges.append(Edge(row.tag, value, f"be@0x{offset:x}"))
    return edges


def build_edges(rows: dict[int, Row], *, unaligned: bool) -> dict[int, list[Edge]]:
    tag_set = set(rows)
    edges: dict[int, list[Edge]] = {tag: [] for tag in rows}
    for row in rows.values():
        if row.ref in tag_set and row.ref != row.tag:
            edges[row.tag].append(Edge(row.tag, row.ref, "filename-ref"))
        edges[row.tag].extend(payload_ref_edges(row, tag_set, unaligned=unaligned))
    for tag in edges:
        dedup: dict[tuple[int, str], Edge] = {}
        for edge in edges[tag]:
            dedup[(edge.target, edge.detail)] = edge
        edges[tag] = sorted(dedup.values(), key=lambda edge: (edge.target, edge.detail))
    return edges


def undirected_edges(edges: dict[int, list[Edge]]) -> dict[int, list[Edge]]:
    out: dict[int, list[Edge]] = {tag: [] for tag in edges}
    for source, source_edges in edges.items():
        for edge in source_edges:
            out[source].append(edge)
            out.setdefault(edge.target, []).append(Edge(edge.target, source, f"reverse:{edge.detail}"))
    for tag in out:
        dedup: dict[tuple[int, str], Edge] = {}
        for edge in out[tag]:
            dedup[(edge.target, edge.detail)] = edge
        out[tag] = sorted(dedup.values(), key=lambda edge: (edge.target, edge.detail))
    return out


def shortest_paths(
    graph: dict[int, list[Edge]],
    sources: set[int],
    targets: set[int],
    *,
    max_depth: int,
    max_paths: int,
) -> list[list[Edge]]:
    queue: deque[tuple[int, list[Edge]]] = deque((source, []) for source in sorted(sources))
    seen_depth: dict[int, int] = {source: 0 for source in sources}
    paths: list[list[Edge]] = []
    best_depth: int | None = None
    while queue:
        tag, path = queue.popleft()
        depth = len(path)
        if best_depth is not None and depth > best_depth:
            break
        if depth > max_depth:
            continue
        if depth > 0 and tag in targets:
            paths.append(path)
            best_depth = depth
            if len(paths) >= max_paths:
                break
            continue
        if depth == max_depth:
            continue
        for edge in graph.get(tag, []):
            next_depth = depth + 1
            previous = seen_depth.get(edge.target)
            if previous is not None and previous < next_depth:
                continue
            seen_depth[edge.target] = next_depth
            queue.append((edge.target, path + [edge]))
    return paths


def reachable(graph: dict[int, list[Edge]], starts: set[int], *, max_depth: int) -> dict[int, int]:
    queue: deque[tuple[int, int]] = deque((start, 0) for start in starts)
    seen: dict[int, int] = {start: 0 for start in starts}
    while queue:
        tag, depth = queue.popleft()
        if depth >= max_depth:
            continue
        for edge in graph.get(tag, []):
            if edge.target in seen:
                continue
            seen[edge.target] = depth + 1
            queue.append((edge.target, depth + 1))
    return seen


def fmt_tag(rows: dict[int, Row], tag: int, *, show_path: bool = False) -> str:
    row = rows.get(tag)
    if row is None:
        return f"0x{tag:08x}"
    text = f"0x{tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)}"
    if show_path:
        text += f" path={row.path}"
    return text


def print_path(rows: dict[int, Row], path: list[Edge], *, show_paths: bool = False) -> None:
    if not path:
        return
    print(f"path depth={len(path)}")
    print(f"  {fmt_tag(rows, path[0].source, show_path=show_paths)}")
    for edge in path:
        print(f"    --{edge.detail}--> {fmt_tag(rows, edge.target, show_path=show_paths)}")


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("paths", nargs="+", type=Path, help="extracted package row files or directories")
    parser.add_argument("--source", action="append", type=parse_int, default=[], help="source row tag")
    parser.add_argument("--source-row-dir", action="append", type=Path, default=[], help="all row tags in this dir are sources")
    parser.add_argument("--target", action="append", type=parse_int, default=[], help="target row tag")
    parser.add_argument("--target-row-dir", action="append", type=Path, default=[], help="all row tags in this dir are targets")
    parser.add_argument("--undirected", action="store_true", help="treat row references as undirected for reachability")
    parser.add_argument("--unaligned", action="store_true", help="scan payload references at every byte offset")
    parser.add_argument("--max-depth", type=int, default=4)
    parser.add_argument("--max-paths", type=int, default=8)
    parser.add_argument("--show-reachable-targets", action="store_true")
    parser.add_argument("--show-paths", action="store_true", help="include row file paths in path output")
    return parser.parse_args()


def collect_tag_args(values: list[int], row_dirs: list[Path], rows: dict[int, Row]) -> set[int]:
    tags = {value & 0xFFFFFFFF for value in values}
    for row_dir in row_dirs:
        for path in iter_bins([row_dir]):
            parsed = parse_row_name(path)
            if parsed is not None:
                tags.add(parsed[0])
    return {tag for tag in tags if tag in rows}


def main() -> int:
    args = parse_args()
    rows = collect_rows(args.paths)
    edges = build_edges(rows, unaligned=args.unaligned)
    graph = undirected_edges(edges) if args.undirected else edges
    edge_count = sum(len(row_edges) for row_edges in graph.values())

    sources = collect_tag_args(args.source, args.source_row_dir, rows)
    targets = collect_tag_args(args.target, args.target_row_dir, rows)
    print(
        f"rows={len(rows)} graph_edges={edge_count} "
        f"sources={len(sources)} targets={len(targets)} "
        f"mode={'undirected' if args.undirected else 'directed'} "
        f"scan={'unaligned' if args.unaligned else 'aligned'}"
    )

    missing_sources = sorted((value & 0xFFFFFFFF) for value in args.source if (value & 0xFFFFFFFF) not in rows)
    missing_targets = sorted((value & 0xFFFFFFFF) for value in args.target if (value & 0xFFFFFFFF) not in rows)
    if missing_sources:
        print("missing_sources=" + ",".join(f"0x{tag:08x}" for tag in missing_sources))
    if missing_targets:
        print("missing_targets=" + ",".join(f"0x{tag:08x}" for tag in missing_targets))

    if not sources or not targets:
        return 0

    paths = shortest_paths(graph, sources, targets, max_depth=args.max_depth, max_paths=args.max_paths)
    print(f"shortest_paths={len(paths)} max_depth={args.max_depth}")
    for path in paths:
        print_path(rows, path, show_paths=args.show_paths)

    if args.show_reachable_targets:
        reached = reachable(graph, sources, max_depth=args.max_depth)
        reached_targets = sorted((tag, reached[tag]) for tag in targets if tag in reached)
        print(f"reachable_targets={len(reached_targets)}")
        for tag, depth in reached_targets[: args.max_paths]:
            print(f"  depth={depth} {fmt_tag(rows, tag, show_path=args.show_paths)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
