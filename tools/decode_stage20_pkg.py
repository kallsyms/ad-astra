#!/usr/bin/env python3
"""Decode selected Stage20 package graph and row-list records from tiger-pkg blobs."""

from __future__ import annotations

import argparse
from pathlib import Path
import struct


HEADER_MAGIC = 0x80800184
ROW_LIST_REF = 0x80802294
CHILD_LIST_REF = 0x80802CF0
GRAPH_EDGE_REF = 0x8080277F
OVERVIEW_GRAPH_PATHS = (
    (0x0034, 0x0036),
    (0x0034, 0x0035, 0x003B, 0x003F, 0x002C),
    (0x002C, 0x002D, 0x002E),
)
OVERVIEW_DESCRIPTOR_ROWS = (0x002C, 0x0034, 0x0035, 0x0036, 0x003B, 0x003C, 0x003D)
DEFAULT_SELECTOR_FAMILIES = {
    0x71A0021D: (0x80822007, 0x8082200E),
    0xB1A1B027: (0x80822009, 0x80822010),
}
DEFAULT_GRAPH_TOKENS = (0x80822007, 0x80822009)
DEFAULT_DESCRIPTOR_TOKENS = (0x8082200E, 0x80822010)
BAD_GRAPH_PATH = (0x0034, 0x0036)
GOOD_GRAPH_PATH = (0x0034, 0x0035, 0x003B, 0x003F, 0x002C)
TAIL_GRAPH_PATH = (0x002C, 0x002D, 0x002E)
DECODED_RECORD_WORDS_PER_ENTRY = {
    ROW_LIST_REF: 3,
    CHILD_LIST_REF: 8,
    GRAPH_EDGE_REF: 1,
}


def f32_word(value: float) -> int:
    return struct.unpack(">I", struct.pack(">f", value))[0]


def word_to_f32(word: int) -> float:
    return struct.unpack(">f", (word & 0xFFFFFFFF).to_bytes(4, "big"))[0]


def read_words(path: Path) -> list[int]:
    raw = path.read_bytes()
    if len(raw) % 4:
        raw = raw[: -(len(raw) % 4)]
    return list(struct.unpack(f">{len(raw) // 4}I", raw))


def record_headers(words: list[int]) -> list[tuple[int, int, int, int]]:
    headers: list[tuple[int, int, int, int]] = []
    for index in range(len(words) - 4):
        if words[index] != HEADER_MAGIC:
            continue
        count = words[index + 1]
        ref = words[index + 2]
        if count > 0x10000:
            continue
        headers.append((index * 4, count, ref, (index + 5) * 4))
    return headers


def row_list_at(words: list[int], payload_offset: int, count: int) -> list[tuple[int, int, int]]:
    start = payload_offset // 4
    rows: list[tuple[int, int, int]] = []
    for index in range(count):
        row_word = words[start + index * 3]
        child_count = words[start + index * 3 + 1]
        child_offset = words[start + index * 3 + 2]
        rows.append(((row_word >> 16) & 0xFFFF, child_count, child_offset))
    return rows


def record_payload_fits(words: list[int], payload_offset: int, count: int, words_per_entry: int) -> bool:
    start = payload_offset // 4
    return 0 <= start <= len(words) and start + count * words_per_entry <= len(words)


def row_record_words_at(words: list[int], payload_offset: int, index: int) -> list[int]:
    start = payload_offset // 4 + index * 3
    return words[start : start + 3]


def child_list_at(words: list[int], payload_offset: int, count: int) -> list[tuple[int, int, int]]:
    start = payload_offset // 4
    children: list[tuple[int, int, int]] = []
    for index in range(count):
        entry = start + index * 8
        key_hi = words[entry + 2]
        key_lo = words[entry + 3]
        target = words[entry + 6]
        children.append((key_hi, key_lo, target))
    return children


def child_record_words_at(words: list[int], payload_offset: int, count: int) -> list[list[int]]:
    start = payload_offset // 4
    return [words[start + index * 8 : start + index * 8 + 8] for index in range(count)]


def graph_edges_at(words: list[int], payload_offset: int, count: int) -> list[tuple[int, int]]:
    start = payload_offset // 4
    edges: list[tuple[int, int]] = []
    for index in range(count):
        edge = words[start + index]
        edges.append(((edge >> 16) & 0xFFFF, edge & 0xFFFF))
    return edges


def graph_has_path(edges: list[tuple[int, int]], path: tuple[int, ...]) -> bool:
    if len(path) < 2:
        return False
    edge_set = set(edges)
    return all((source, target) in edge_set for source, target in zip(path, path[1:]))


def format_row_path(path: tuple[int, ...]) -> str:
    return "->".join(f"{row:04x}" for row in path)


def yes_no(value: bool) -> str:
    return "yes" if value else "no"


def reachable_paths(edges: list[tuple[int, int]], targets: set[int]) -> dict[int, list[int]]:
    if not targets:
        return {}

    adjacency: dict[int, list[int]] = {}
    for source, target in edges:
        adjacency.setdefault(source, []).append(target)

    paths: dict[int, list[int]] = {}
    queue: list[list[int]] = [[0]]
    seen: set[int] = {0}
    while queue:
        path = queue.pop(0)
        node = path[-1]
        if node in targets and node not in paths:
            paths[node] = path
            if len(paths) == len(targets):
                break
        for child in adjacency.get(node, []):
            if child in seen:
                continue
            seen.add(child)
            queue.append([*path, child])
    return paths


def print_float_hits(words: list[int], wanted_floats: list[float]) -> int:
    if not wanted_floats:
        return 0

    wanted_words: dict[int, list[float]] = {}
    for value in wanted_floats:
        wanted_words.setdefault(f32_word(value), []).append(value)

    hits = 0
    for index, word in enumerate(words):
        if word not in wanted_words:
            continue
        hits += 1
        start = max(0, index - 4)
        end = min(len(words), index + 5)
        context = words[start:end]
        context_words = " ".join(f"{item:08x}" for item in context)
        context_floats = " ".join(f"{word_to_f32(item):.6g}" for item in context)
        values = ",".join(f"{value:g}" for value in wanted_words[word])
        print(
            f"  f32_hit value={values} offset=0x{index * 4:04x} "
            f"context_words={context_words} context_f32={context_floats}"
        )
    return hits


def print_word_hits(words: list[int], wanted_words: set[int]) -> int:
    if not wanted_words:
        return 0

    hits = 0
    for index, word in enumerate(words):
        if word not in wanted_words:
            continue
        hits += 1
        start = max(0, index - 4)
        end = min(len(words), index + 5)
        context = words[start:end]
        print(
            f"  word_hit value=0x{word:08x} offset=0x{index * 4:04x} "
            f"context_words={format_words(context)} context_f32={format_floats(context)}"
        )
    return hits


def print_word_sequence_hits(words: list[int], wanted_sequences: list[tuple[int, ...]]) -> int:
    if not wanted_sequences:
        return 0

    hits = 0
    for sequence in wanted_sequences:
        sequence_len = len(sequence)
        if sequence_len == 0:
            continue
        for index in range(len(words) - sequence_len + 1):
            if tuple(words[index : index + sequence_len]) != sequence:
                continue
            hits += 1
            start = max(0, index - 4)
            end = min(len(words), index + sequence_len + 4)
            context = words[start:end]
            print(
                f"  word_seq_hit value={format_words(list(sequence))} offset=0x{index * 4:04x} "
                f"context_words={format_words(context)} context_f32={format_floats(context)}"
            )
    return hits


def format_words(items: list[int]) -> str:
    return " ".join(f"{item:08x}" for item in items)


def format_floats(items: list[int]) -> str:
    out: list[str] = []
    for item in items:
        try:
            out.append(f"{word_to_f32(item):.6g}")
        except (OverflowError, struct.error):
            out.append("nan")
    return " ".join(out)


def filename_token_and_ref(path: Path) -> tuple[str, str]:
    parts = path.stem.split("_")
    token = parts[0] if parts else path.stem
    file_ref = "-"
    for part in parts:
        if part.startswith("ref-"):
            file_ref = part.removeprefix("ref-")
            break
    return token, file_ref


def record_kind(refs: set[int]) -> str:
    has_graph = GRAPH_EDGE_REF in refs
    has_descriptor = ROW_LIST_REF in refs
    if has_graph and has_descriptor:
        return "mixed"
    if has_graph:
        return "graph"
    if has_descriptor:
        return "descriptor"
    return "unknown"


def expand_blob_paths(paths: list[Path]) -> list[Path]:
    expanded: list[Path] = []
    for path in paths:
        if path.is_dir():
            expanded.extend(sorted(path.glob("*.bin")))
        else:
            expanded.append(path)
    return expanded


def path_token(path: Path) -> int | None:
    token, _file_ref = filename_token_and_ref(path)
    try:
        return int(token, 16)
    except ValueError:
        return None


def blobs_by_token(paths: list[Path]) -> dict[int, Path]:
    by_token: dict[int, Path] = {}
    for path in paths:
        token = path_token(path)
        if token is None:
            continue
        by_token.setdefault(token, path)
    return by_token


def unique_values(values: list[int]) -> list[int]:
    seen: set[int] = set()
    out: list[int] = []
    for value in values:
        if value in seen:
            continue
        seen.add(value)
        out.append(value)
    return out


def decoded_record_spans(
    words: list[int],
    headers: list[tuple[int, int, int, int]],
) -> list[tuple[int, int, int, int, int, int]]:
    spans: list[tuple[int, int, int, int, int, int]] = []
    for offset, count, ref, payload_offset in headers:
        words_per_entry = DECODED_RECORD_WORDS_PER_ENTRY.get(ref)
        if words_per_entry is None:
            continue
        if not record_payload_fits(words, payload_offset, count, words_per_entry):
            continue
        start = payload_offset // 4
        end = start + count * words_per_entry
        spans.append((start, end, offset, count, ref, payload_offset))
    return spans


def record_context_for_hit(
    word_index: int,
    spans: list[tuple[int, int, int, int, int, int]],
    near_words: int,
) -> str:
    for start, end, offset, _count, ref, payload_offset in spans:
        if start <= word_index < end:
            payload_word = word_index - start
            return (
                f"record_ref=0x{ref:08x} record@0x{offset:04x} "
                f"payload@0x{payload_offset:04x} payload_word={payload_word}"
            )

    best: tuple[int, int, int, int, int, int, int] | None = None
    for start, end, offset, count, ref, payload_offset in spans:
        if word_index < start:
            signed_distance = word_index - start
        elif word_index >= end:
            signed_distance = word_index - (end - 1)
        else:
            signed_distance = 0
        distance = abs(signed_distance)
        if distance > near_words:
            continue
        if best is None or distance < best[0]:
            best = (distance, signed_distance, offset, count, ref, payload_offset, start)

    if best is None:
        return "record_ref=-"
    _distance, signed_distance, offset, _count, ref, payload_offset, _start = best
    return (
        f"record_ref=0x{ref:08x} record@0x{offset:04x} payload@0x{payload_offset:04x} "
        f"near_payload_words={signed_distance:+d}"
    )


def print_selector_key_hits(
    paths: list[Path],
    selector_keys: list[int],
    context_words: int,
) -> None:
    key_set = set(selector_keys)
    hits_by_key: dict[int, list[tuple[Path, int, int, list[int], str, str, str]]] = {
        key: [] for key in selector_keys
    }

    for path in paths:
        words = read_words(path)
        headers = record_headers(words)
        spans = decoded_record_spans(words, headers)
        token, file_ref = filename_token_and_ref(path)
        for index, word in enumerate(words):
            if word not in key_set:
                continue
            start = max(0, index - context_words)
            end = min(len(words), index + context_words + 1)
            context = words[start:end]
            hits_by_key[word].append(
                (path, index, start, context, record_context_for_hit(index, spans, context_words), token, file_ref)
            )

    print("selector_key_hits:")
    for key in selector_keys:
        hits = hits_by_key.get(key, [])
        print(f"  key=0x{key:08x} hits={len(hits)}")
        if not hits:
            print("    no blob hits")
            continue

        current_path: Path | None = None
        for path, index, context_start, context, record_text, token, file_ref in hits:
            if path != current_path:
                print(f"    blob={path} token={token} file_ref={file_ref}")
                current_path = path
            print(
                f"      hit offset=0x{index * 4:04x} word_index={index} {record_text} "
                f"nearby_words@0x{context_start * 4:04x}={format_words(context)}"
            )


def graph_compare_summary(path: Path | None) -> dict[str, object] | None:
    if path is None:
        return None
    words = read_words(path)
    for offset, count, ref, payload_offset in record_headers(words):
        if ref != GRAPH_EDGE_REF:
            continue
        if not record_payload_fits(words, payload_offset, count, 1):
            continue
        edges = graph_edges_at(words, payload_offset, count)
        graph_rows = {row for edge in edges for row in edge}
        return {
            "offset": offset,
            "edge_count": count,
            "row_count": len(graph_rows),
            "has_003c": 0x003C in graph_rows,
            "has_003d": 0x003D in graph_rows,
            "bad_path": graph_has_path(edges, BAD_GRAPH_PATH),
            "good_path": graph_has_path(edges, GOOD_GRAPH_PATH),
            "tail_path": graph_has_path(edges, TAIL_GRAPH_PATH),
        }
    return None


def descriptor_compare_summary(path: Path | None) -> dict[str, object] | None:
    if path is None:
        return None
    words = read_words(path)
    for offset, count, ref, payload_offset in record_headers(words):
        if ref != ROW_LIST_REF:
            continue
        if not record_payload_fits(words, payload_offset, count, 3):
            continue
        rows = row_list_at(words, payload_offset, count)
        row_ids = [row for row, _child_count, _child_offset in rows]
        return {
            "offset": offset,
            "row_count": count,
            "has_003c": 0x003C in row_ids,
            "has_003d": 0x003D in row_ids,
            "source_rows": row_ids,
        }
    return None


def print_selector_compare(
    by_token: dict[int, Path],
    selector_keys: list[int],
    selector_families: dict[int, tuple[int, int]],
) -> None:
    print("compare:")
    for key in selector_keys:
        family = selector_families.get(key)
        if family is None:
            print(f"  key=0x{key:08x} graph=- descriptor=-")
            continue

        graph_token, descriptor_token = family
        graph = graph_compare_summary(by_token.get(graph_token))
        descriptor = descriptor_compare_summary(by_token.get(descriptor_token))
        if graph is None:
            graph_text = f"graph=0x{graph_token:08x} graph_key_paths=missing"
        else:
            graph_text = (
                f"graph=0x{graph_token:08x} "
                f"graph_key_paths=bad({format_row_path(BAD_GRAPH_PATH)})={yes_no(bool(graph['bad_path']))},"
                f"good({format_row_path(GOOD_GRAPH_PATH)})={yes_no(bool(graph['good_path']))},"
                f"tail({format_row_path(TAIL_GRAPH_PATH)})={yes_no(bool(graph['tail_path']))}"
            )
        if descriptor is None:
            descriptor_text = f"descriptor=0x{descriptor_token:08x} descriptor_rows=missing"
        else:
            source_rows = descriptor["source_rows"]
            assert isinstance(source_rows, list)
            descriptor_text = (
                f"descriptor=0x{descriptor_token:08x} "
                f"descriptor_row_count={descriptor['row_count']} "
                f"has_003c={yes_no(bool(descriptor['has_003c']))} "
                f"has_003d={yes_no(bool(descriptor['has_003d']))} "
                f"source_rows={','.join(f'{row:04x}' for row in source_rows)}"
            )
        print(f"  key=0x{key:08x} {graph_text} {descriptor_text}")


def print_selector_context_report(
    paths: list[Path],
    selector_keys: list[int],
    graph_tokens: list[int],
    descriptor_tokens: list[int],
    selector_families: dict[int, tuple[int, int]],
    context_words: int,
) -> None:
    by_token = blobs_by_token(paths)
    print_selector_key_hits(paths, selector_keys, max(context_words, 0))

    print("graph_descriptor_overviews:")
    for token in graph_tokens:
        path = by_token.get(token)
        if path is None:
            print(f"  graph=0x{token:08x} missing")
            continue
        print_stage20_overview(path)
    for token in descriptor_tokens:
        path = by_token.get(token)
        if path is None:
            print(f"  descriptor=0x{token:08x} missing")
            continue
        print_stage20_overview(path)

    print_selector_compare(by_token, selector_keys, selector_families)


def print_stage20_overview(path: Path) -> None:
    words = read_words(path)
    headers = record_headers(words)
    refs = {ref for _offset, _count, ref, _payload_offset in headers}
    token, file_ref = filename_token_and_ref(path)

    print(f"{path}")
    print(
        f"  token={token} file_ref={file_ref} kind={record_kind(refs)} "
        f"size=0x{len(words) * 4:x} records={len(headers)} "
        f"record_refs={','.join(f'{ref:08x}' for ref in sorted(refs)) or '-'}"
    )

    for offset, count, ref, payload_offset in headers:
        if ref != GRAPH_EDGE_REF:
            continue
        if not record_payload_fits(words, payload_offset, count, 1):
            continue
        edges = graph_edges_at(words, payload_offset, count)
        graph_rows = {row for edge in edges for row in edge}
        path_status = " ".join(
            f"{format_row_path(row_path)}={'yes' if graph_has_path(edges, row_path) else 'no'}"
            for row_path in OVERVIEW_GRAPH_PATHS
        )
        print(
            f"  graph_edges@0x{offset:04x} edge_count={count} "
            f"row_count={len(graph_rows)} has_003c={'yes' if 0x003C in graph_rows else 'no'} "
            f"has_003d={'yes' if 0x003D in graph_rows else 'no'}"
        )
        print(f"    key_paths={path_status}")

    for pos, (offset, count, ref, payload_offset) in enumerate(headers):
        if ref != ROW_LIST_REF:
            continue
        if not record_payload_fits(words, payload_offset, count, 3):
            continue

        rows = row_list_at(words, payload_offset, count)
        row_ids = [row for row, _child_count, _child_offset in rows]
        child_headers = [
            header
            for header in headers[pos + 1 :]
            if header[2] == CHILD_LIST_REF
        ][: len(rows)]
        child_count_by_row: dict[int, tuple[int, int, int, int]] = {}
        for index, (row, child_count, child_offset) in enumerate(rows):
            child_record_offset = -1
            actual_count = -1
            if index < len(child_headers):
                child_record_offset, actual_count, _child_ref, _child_payload = child_headers[index]
            child_count_by_row[row] = (child_count, child_offset, actual_count, child_record_offset)

        print(
            f"  row_list@0x{offset:04x} row_count={count} "
            f"has_003c={'yes' if 0x003C in row_ids else 'no'} "
            f"has_003d={'yes' if 0x003D in row_ids else 'no'}"
        )
        print("    source_rows=" + ",".join(f"{row:04x}" for row in row_ids))

        focus_parts: list[str] = []
        for row in OVERVIEW_DESCRIPTOR_ROWS:
            row_summary = child_count_by_row.get(row)
            if row_summary is None:
                focus_parts.append(f"{row:04x}=missing")
                continue
            child_count, child_offset, actual_count, child_record_offset = row_summary
            actual_text = "-" if actual_count < 0 else str(actual_count)
            child_record_text = "-" if child_record_offset < 0 else f"0x{child_record_offset:04x}"
            focus_parts.append(
                f"{row:04x}=child_count:{child_count},child_offset:0x{child_offset:04x},"
                f"actual:{actual_text},child_record:{child_record_text}"
            )
        print("    focus_rows=" + " ".join(focus_parts))


def summarize(
    path: Path,
    wanted_rows: set[int],
    contains_rows: set[int],
    contains_paths: list[tuple[int, ...]],
    wanted_floats: list[float],
    wanted_words: set[int],
    wanted_word_sequences: list[tuple[int, ...]],
    float_only: bool,
    dump_raw: bool,
    all_records: bool,
    payload_words: int,
) -> None:
    words = read_words(path)
    headers = record_headers(words)
    if contains_rows or contains_paths:
        lines: list[str] = []
        for offset, count, ref, payload_offset in headers:
            if contains_rows and ref == ROW_LIST_REF:
                if not record_payload_fits(words, payload_offset, count, 3):
                    continue
                rows = row_list_at(words, payload_offset, count)
                row_ids = {row for row, _child_count, _child_offset in rows}
                hits = sorted(contains_rows & row_ids)
                if not hits:
                    continue
                missing = sorted(contains_rows - row_ids)
                lines.append(
                    f"  row_list@0x{offset:04x} count={count} "
                    f"contains={','.join(f'{row:04x}' for row in hits)} "
                    f"missing={','.join(f'{row:04x}' for row in missing) or '-'}"
                )
                lines.append(
                    "    rows=" + ",".join(f"{row:04x}" for row, _child_count, _child_offset in rows)
                )
            if contains_paths and ref == GRAPH_EDGE_REF:
                if not record_payload_fits(words, payload_offset, count, 1):
                    continue
                edges = graph_edges_at(words, payload_offset, count)
                path_hits = [
                    row_path
                    for row_path in contains_paths
                    if graph_has_path(edges, row_path)
                ]
                if not path_hits:
                    continue
                lines.append(
                    f"  graph_edges@0x{offset:04x} count={count} "
                    f"paths={','.join(format_row_path(row_path) for row_path in path_hits)}"
                )
        if lines:
            print(f"{path}")
            print(f"  size=0x{len(words) * 4:x} records={len(headers)}")
            for line in lines:
                print(line)
        return

    if float_only and (wanted_floats or wanted_words or wanted_word_sequences):
        float_hits = sum(1 for word in words if word in {f32_word(value) for value in wanted_floats})
        word_hits = sum(1 for word in words if word in wanted_words)
        sequence_hits = 0
        for sequence in wanted_word_sequences:
            sequence_len = len(sequence)
            if sequence_len == 0:
                continue
            sequence_hits += sum(
                1
                for index in range(len(words) - sequence_len + 1)
                if tuple(words[index : index + sequence_len]) == sequence
            )
        if float_hits == 0 and word_hits == 0 and sequence_hits == 0:
            return

    print(f"{path}")
    print(f"  size=0x{len(words) * 4:x} records={len(headers)}")
    print_float_hits(words, wanted_floats)
    print_word_hits(words, wanted_words)
    print_word_sequence_hits(words, wanted_word_sequences)
    if float_only:
        return

    if all_records:
        word_count = max(payload_words, 0)
        for offset, count, ref, payload_offset in headers:
            start = payload_offset // 4
            payload = words[start : start + min(word_count, count)]
            text = (
                f"  record@0x{offset:04x} count={count} ref=0x{ref:08x} "
                f"payload@0x{payload_offset:04x}"
            )
            if payload:
                text += f" words={format_words(payload)} f32={format_floats(payload)}"
            print(text)

    for pos, (offset, count, ref, payload_offset) in enumerate(headers):
        if ref == GRAPH_EDGE_REF:
            edges = graph_edges_at(words, payload_offset, count)
            print(f"  graph_edges@0x{offset:04x} count={count}")
            if wanted_rows:
                paths = reachable_paths(edges, wanted_rows)
                for target in sorted(wanted_rows):
                    if target not in paths:
                        continue
                    print("    path_to_%04x=" % target + "->".join(f"{node:04x}" for node in paths[target]))
            for source, target in edges:
                if wanted_rows and source not in wanted_rows and target not in wanted_rows:
                    continue
                print(f"    edge={source:04x}->{target:04x}")

        if ref != ROW_LIST_REF:
            continue
        if not record_payload_fits(words, payload_offset, count, 3):
            continue
        rows = row_list_at(words, payload_offset, count)
        child_headers = [
            header
            for header in headers[pos + 1 :]
            if header[2] == CHILD_LIST_REF
        ][: len(rows)]
        print(f"  row_list@0x{offset:04x} count={count}")
        print("    rows=" + ",".join(f"{row:04x}" for row, _child_count, _child_offset in rows))
        for index, (row, child_count, child_offset) in enumerate(rows):
            if wanted_rows and row not in wanted_rows:
                continue
            child_text = ""
            child_raw_text = ""
            if index < len(child_headers):
                child_offset_file, actual_count, _ref, child_payload = child_headers[index]
                children = child_list_at(words, child_payload, actual_count)
                child_parts = [
                    f"{key_hi:08x}{key_lo:08x}->0x{target:04x}"
                    for key_hi, key_lo, target in children
                ]
                child_text = (
                    f" record@0x{child_offset_file:04x} actual_count={actual_count} "
                    f"children=[{', '.join(child_parts)}]"
                )
                if dump_raw:
                    raw_children = child_record_words_at(words, child_payload, actual_count)
                    raw_parts = [
                        f"#{child_index}:words={format_words(child_words)} f32={format_floats(child_words)}"
                        for child_index, child_words in enumerate(raw_children)
                    ]
                    child_raw_text = "\n      " + "\n      ".join(raw_parts)
            raw_text = ""
            if dump_raw:
                row_words = row_record_words_at(words, payload_offset, index)
                raw_text = f" row_words={format_words(row_words)}"
            print(
                f"    row={row:04x} child_count={child_count} "
                f"child_offset=0x{child_offset:04x}{raw_text}{child_text}{child_raw_text}"
            )


def parse_u32_value(text: str) -> int:
    return int(text.strip().removeprefix("0x"), 16) & 0xFFFFFFFF


def parse_u32_list(items: list[str]) -> list[int]:
    values: list[int] = []
    for item in items:
        for part in item.split(","):
            part = part.strip()
            if not part:
                continue
            values.append(parse_u32_value(part))
    return values


def parse_selector_families(items: list[str]) -> dict[int, tuple[int, int]]:
    families: dict[int, tuple[int, int]] = {}
    for item in items:
        for part in item.split(","):
            part = part.strip()
            if not part:
                continue
            fields = [field.strip() for field in part.replace("=", ":", 1).split(":")]
            if len(fields) != 3 or any(not field for field in fields):
                raise ValueError("selector family must be key:graph:descriptor")
            families[parse_u32_value(fields[0])] = (
                parse_u32_value(fields[1]),
                parse_u32_value(fields[2]),
            )
    return families


def parse_rows(items: list[str]) -> set[int]:
    rows: set[int] = set()
    for item in items:
        for part in item.split(","):
            part = part.strip()
            if not part:
                continue
            rows.add(int(part.removeprefix("0x"), 16))
    return rows


def parse_row_paths(items: list[str]) -> list[tuple[int, ...]]:
    paths: list[tuple[int, ...]] = []
    for item in items:
        normalized = item.replace("->", ",")
        rows: list[int] = []
        for part in normalized.split(","):
            part = part.strip()
            if not part:
                continue
            rows.append(int(part.removeprefix("0x"), 16))
        if len(rows) < 2:
            raise ValueError("row path requires at least two row ids")
        paths.append(tuple(rows))
    return paths


def parse_floats(items: list[str]) -> list[float]:
    values: list[float] = []
    for item in items:
        for part in item.split(","):
            part = part.strip()
            if not part:
                continue
            values.append(float(part))
    return values


def parse_words(items: list[str]) -> set[int]:
    words: set[int] = set()
    for item in items:
        for part in item.split(","):
            part = part.strip()
            if not part:
                continue
            words.add(int(part.removeprefix("0x"), 16) & 0xFFFFFFFF)
    return words


def parse_word_sequences(items: list[str]) -> list[tuple[int, ...]]:
    sequences: list[tuple[int, ...]] = []
    for item in items:
        sequence: list[int] = []
        for part in item.split(","):
            part = part.strip()
            if not part:
                continue
            sequence.append(int(part.removeprefix("0x"), 16) & 0xFFFFFFFF)
        if not sequence:
            raise ValueError("word sequence requires at least one word")
        sequences.append(tuple(sequence))
    return sequences


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("blobs", nargs="+", type=Path)
    parser.add_argument(
        "--row",
        action="append",
        default=[],
        help="Only print specific row ids; accepts repeated values or comma-separated hex.",
    )
    parser.add_argument(
        "--contains-row",
        action="append",
        default=[],
        help=(
            "Print compact row-list records containing any requested row id; "
            "accepts repeated values or comma-separated hex."
        ),
    )
    parser.add_argument(
        "--contains-path",
        action="append",
        default=[],
        help=(
            "Print compact graph-edge records containing an exact directed row path; "
            "accepts repeated comma-separated or arrow-separated hex row paths."
        ),
    )
    parser.add_argument(
        "--find-f32",
        action="append",
        default=[],
        help="Find exact big-endian f32 values; accepts repeated values or comma-separated decimals.",
    )
    parser.add_argument(
        "--contains-word",
        action="append",
        default=[],
        help="Find exact big-endian u32 words; accepts repeated values or comma-separated hex.",
    )
    parser.add_argument(
        "--contains-word-seq",
        action="append",
        default=[],
        help="Find exact contiguous big-endian u32 word sequences; accepts one comma-separated sequence per flag.",
    )
    parser.add_argument(
        "--float-only",
        action="store_true",
        help="With --find-f32, suppress record decoding and print only matching float contexts.",
    )
    parser.add_argument(
        "--dump-raw",
        action="store_true",
        help="For selected row-list records, also print raw row and child-entry words with f32 interpretations.",
    )
    parser.add_argument(
        "--all-records",
        action="store_true",
        help="Print every detected record header, including unknown refs.",
    )
    parser.add_argument(
        "--payload-words",
        type=int,
        default=8,
        help="Number of payload words to print for --all-records.",
    )
    parser.add_argument(
        "--stage20-overview",
        action="store_true",
        help="Print a compact graph/descriptor overview for offline Stage20 package questions.",
    )
    parser.add_argument(
        "--selector-context",
        action="store_true",
        help="Print an offline Stage20 selector-family context report.",
    )
    parser.add_argument(
        "--selector-key",
        action="append",
        default=[],
        help=(
            "Selector key u32 values for --selector-context; accepts repeated values "
            "or comma-separated hex. Defaults to 71a0021d,b1a1b027."
        ),
    )
    parser.add_argument(
        "--graph-token",
        action="append",
        default=[],
        help=(
            "Graph token u32 values for --selector-context overview; accepts repeated values "
            "or comma-separated hex. Defaults to 80822007,80822009."
        ),
    )
    parser.add_argument(
        "--descriptor-token",
        action="append",
        default=[],
        help=(
            "Descriptor token u32 values for --selector-context overview; accepts repeated values "
            "or comma-separated hex. Defaults to 8082200e,80822010."
        ),
    )
    parser.add_argument(
        "--selector-family",
        action="append",
        default=[],
        help=(
            "Known selector family mapping for compare output as key:graph:descriptor; "
            "may be repeated or comma-separated."
        ),
    )
    parser.add_argument(
        "--context-words",
        type=int,
        default=4,
        help="Nearby words to print around selector key hits.",
    )
    args = parser.parse_args()

    wanted_rows = parse_rows(args.row)
    contains_rows = parse_rows(args.contains_row)
    try:
        contains_paths = parse_row_paths(args.contains_path)
    except ValueError as exc:
        parser.error(str(exc))
    wanted_floats = parse_floats(args.find_f32)
    wanted_words = parse_words(args.contains_word)
    try:
        wanted_word_sequences = parse_word_sequences(args.contains_word_seq)
    except ValueError as exc:
        parser.error(str(exc))
    try:
        custom_families = parse_selector_families(args.selector_family)
    except ValueError as exc:
        parser.error(str(exc))

    paths = expand_blob_paths(args.blobs)
    if args.selector_context:
        selector_families = dict(DEFAULT_SELECTOR_FAMILIES)
        selector_families.update(custom_families)
        selector_keys = parse_u32_list(args.selector_key)
        if not selector_keys:
            selector_keys = list(custom_families) if custom_families else list(DEFAULT_SELECTOR_FAMILIES)
        selector_keys = unique_values(selector_keys)

        graph_tokens = parse_u32_list(args.graph_token)
        if not graph_tokens:
            if custom_families:
                graph_tokens = [graph for graph, _descriptor in custom_families.values()]
            else:
                graph_tokens = list(DEFAULT_GRAPH_TOKENS)
        graph_tokens = unique_values(graph_tokens)

        descriptor_tokens = parse_u32_list(args.descriptor_token)
        if not descriptor_tokens:
            if custom_families:
                descriptor_tokens = [descriptor for _graph, descriptor in custom_families.values()]
            else:
                descriptor_tokens = list(DEFAULT_DESCRIPTOR_TOKENS)
        descriptor_tokens = unique_values(descriptor_tokens)

        print_selector_context_report(
            paths,
            selector_keys,
            graph_tokens,
            descriptor_tokens,
            selector_families,
            args.context_words,
        )
        return 0

    for path in paths:
        if args.stage20_overview:
            print_stage20_overview(path)
        else:
            summarize(
                path,
                wanted_rows,
                contains_rows,
                contains_paths,
                wanted_floats,
                wanted_words,
                wanted_word_sequences,
                args.float_only,
                args.dump_raw,
                args.all_records,
                args.payload_words,
            )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
