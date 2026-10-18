#!/usr/bin/env python3
"""Prepare a block-verified PS3 sequence metadata dependency cohort.

Consumes a signed-manifest package view. Extracts entity components, recognized
event audio descriptors, localized banks and English data, without bulk media.
Original mission producers and unknown event payloads remain outside this closure.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import struct
import sys

import package_sequence_graph as sequence
import package_sensor_catalog as package
from verify_package_tag_blocks import verify


def prepare(args):
    packages = args.packages.resolve(strict=True)
    manifest = sequence.read_json(args.manifest_report)
    if not isinstance(manifest, dict) or not isinstance(manifest.get("registrations"), list):
        raise ValueError("manifest report must contain package registrations")
    if not isinstance(manifest.get("manifest_sha256"), str) or len(manifest["manifest_sha256"]) != 64:
        raise ValueError("manifest report must retain its SHA256")
    registered = {row["filename"] for row in manifest["registrations"]}
    if {path.name for path in packages.glob("*.pkg")} != registered:
        raise ValueError("package view differs from manifest registration receipt")
    bindings = sequence.sequence_bindings(
        sequence.read_json(args.bindings_inventory), args.catalog) if args.bindings_inventory else []
    roots = {sequence.parse_tag(value) for value in args.root}
    if args.roots_json:
        roots.update(sequence.requested_roots(sequence.read_json(args.roots_json)))
    roots.update(sequence.parse_tag(row["resource"]) for row in bindings)
    roots -= sequence.NULL_REFERENCES
    if not roots:
        raise ValueError("supply non-null sequence roots or a binding inventory")
    meta = args.tag_meta.resolve(strict=True)
    if args.catalog and not args.bindings_inventory:
        raise ValueError("--catalog requires --bindings-inventory")
    root = args.output_dir.resolve()
    root.mkdir(parents=True, exist_ok=False)
    source = root / "tags"
    source.mkdir()
    environment = dict(os.environ)
    if args.library_dir:
        previous = environment.get("LD_LIBRARY_PATH")
        environment["LD_LIBRARY_PATH"] = str(args.library_dir.resolve(strict=True))
        if previous:
            environment["LD_LIBRARY_PATH"] += os.pathsep + previous
    steps = []
    requested = roots
    for index in range(8):
        existing = package.load_tags(source)
        selected = sorted(requested - set(existing))
        if not selected:
            raise ValueError("dependency frontier made no progress")
        words = [f"{tag:08x}" for tag in selected]
        (root / f"request-{index}.json").write_text(json.dumps(words, indent=2) + "\n")
        integrity = verify(packages, words)
        (root / f"integrity-{index}.json").write_text(json.dumps(integrity, indent=2) + "\n")
        if integrity["issues"]:
            raise ValueError(f"compressed-block verification failed at extraction round{index}")
        with (root / f"extract-{index}.log").open("w") as log:
            result = subprocess.run([
                str(meta), str(packages), "-v", "d1_ttk", "-p", "ps3",
                "--extract-dir", str(source), *["0x" + tag for tag in words]],
                env=environment, cwd=args.library_dir or meta.parent,
                stdout=log, stderr=log)
        if result.returncode:
            raise ValueError(f"tag extraction failed at round{index}; inspect extract-{index}.log")
        tags = package.load_tags(source)
        absent = set(selected) - set(tags)
        if absent:
            raise ValueError(f"requested tags were not extracted: {sorted(absent)}")
        steps.append(dict(round=index, **integrity))
        graph = sequence.export(tags, roots, bindings, args.include_text)
        (root / "sequence-graph.json").write_text(json.dumps(graph, indent=2) + "\n")
        print(f"round{index}: {len(selected)} verified tags; {len(graph['unresolved'])} missing metadata resources", flush=True)
        if not graph["unresolved"]:
            receipt = dict(
                format_version=1, manifest_sha256=manifest["manifest_sha256"],
                manifest_report_sha256=hashlib.sha256(args.manifest_report.read_bytes()).hexdigest(),
                roots=[f"{tag:08x}" for tag in sorted(roots)], steps=steps,
                graph_sha256=hashlib.sha256((root / "sequence-graph.json").read_bytes()).hexdigest(),
                limits=graph["limits"],
                scope="Recognized sequence metadata dependencies only; unknown event/pattern/media behavior is not closed.")
            (root / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
            return
        requested = {int(row["resource"], 16) for row in graph["unresolved"]}
    raise ValueError("metadata dependency closure exceeded eight extraction rounds")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--packages", required=True, type=Path)
    parser.add_argument("--manifest-report", required=True, type=Path)
    parser.add_argument("--tag-meta", required=True, type=Path)
    parser.add_argument("--library-dir", type=Path)
    parser.add_argument("--root", action="append", default=[])
    parser.add_argument("--roots-json", type=Path)
    parser.add_argument("--bindings-inventory", type=Path)
    parser.add_argument("--catalog", action="append", default=[])
    parser.add_argument("--include-text", action="store_true")
    parser.add_argument("--output-dir", required=True, type=Path)
    args = parser.parse_args()
    try:
        prepare(args)
    except (OSError, ValueError, KeyError, TypeError, struct.error) as error:
        parser.exit(2, f"error: {error}\n")


if __name__ == "__main__":
    main()
