#!/usr/bin/env python3
"""Read-only schema-candidate audit; no production classification is changed.

Run from the repository root with --elf and one or more decrypted BAP captures.
Exact consumption establishes layout compatibility, not an event/schema binding.
"""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import struct
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "tools"))
from analyze_collection_trial import incident
from diff_bap_capture import load_frames
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field(fields, offset):
    return next(item["value"] for item in fields if item["offset"] == offset)


def audit(path, native):
    counts, variants, failures = Counter(), Counter(), []
    samples = {}
    interactions = []
    resource_selectors = Counter()
    first_selectors = []
    for frame in load_frames(path):
        if frame.conn_index == 0 and frame.id == 12:
            if len(frame.payload) == 9:
                selector, key = frame.payload[0], frame.payload[1:].hex()
                resource_selectors[str(selector)] += 1
                if len(first_selectors) < 3:
                    first_selectors.append(dict(frame=frame.frame_order, selector=selector, key=key))
            else:
                failures.append(dict(frame=frame.frame_order, error="unexpected outer 0x0c length"))
        if frame.id != 8 or frame.payload[9:13] != bytes.fromhex("00000012"):
            continue
        try:
            event = incident(frame.payload[21:])
        except ValueError as error:
            failures.append(dict(frame=frame.frame_order, error=str(error)))
            continue
        tags = event["events"]
        target = next((tag for tag in (469, 2805, 2934) if tag in tags), None)
        if target is None:
            if 606 in tags:
                counts["combat_not_decoded"] += 1
            continue
        schema = {469: 0x80802DDB, 2805: 0x80802F35, 2934: 0x80800C87}[target]
        counts[f"tag_{target}"] += 1
        payload = bytes.fromhex(event["payload_hex"])
        reader = Bits(payload)
        try:
            values = native.read(reader, schema)
            bits = reader.pos
            padding = len(payload) * 8 - bits
            if not 0 <= padding <= 7 or reader.u(padding):
                raise ValueError(f"unexpected padding after {bits} bits")
            counts[f"layout_compatible_{target}"] += 1
            header = field(values, "0")
            subject = field(header, "8")
            sample = dict(frame=frame.frame_order, connection=frame.conn_index,
                          schema=f"{schema:08x}", bits=bits, events=tags,
                          subject_kind=field(subject, "0") - 1)
            if target == 469:
                reason = field(values, "18") - 1
                player, other = field(values, "20"), field(values, "48")
                sample.update(unknown18=reason,
                              first_player_matches_subject=field(player, "0") == field(subject, "8"),
                              second_player_nonzero=field(other, "0") != 0)
                variants[f"469/unknown18={reason}/tags={','.join(map(str,tags))}"] += 1
            elif target == 2805:
                player = field(values, "18")
                vector = field(values, "50")
                xyz = struct.unpack(">fff", vector.to_bytes(12, "big"))
                sample.update(first_player_matches_subject=field(player, "0") == field(subject, "8"),
                              unknown40=f'{field(values,"40"):08x}',
                              vector50=list(xyz), unknown60=f'{field(values,"60"):08x}')
                interactions.append(sample)
            samples.setdefault(str(target), sample)
        except (ValueError, IndexError) as error:
            failures.append(dict(frame=frame.frame_order, tag=target, error=str(error)))
    return dict(source=str(path), counts=dict(counts), respawn_variants=dict(variants),
                samples=samples, interaction_reports=interactions,
                outer_0c_selectors=dict(resource_selectors), first_outer_0c=first_selectors,
                failures=failures)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("captures", type=Path, nargs="+")
    args = parser.parse_args()
    client = ElfImageClient(args.elf, 0x10000)
    native = NativeSchemaReader(client)
    result = dict(elf_sha256=hashlib.sha256(client.data).hexdigest(),
                  scope="Candidate layouts only; combat, event registration and field intent remain separate questions.",
                  captures=[audit(path, native) for path in args.captures])
    args.output.write_text(json.dumps(result, indent=2, allow_nan=False) + "\n")
    for capture in result["captures"]:
        print(capture["source"], capture["counts"], "failures", len(capture["failures"]))


if __name__ == "__main__":
    main()
