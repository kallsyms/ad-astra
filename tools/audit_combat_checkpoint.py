#!/usr/bin/env python3
"""Audit combat candidates, C15 phases and object/performance authority offline.

Uses the supplied ELF's descriptors. Exact consumption proves compatibility,
not an event-to-schema binding. Ambiguous candidates are retained. S05 inspection
decodes the authority prefix only; sensed suffixes are outside this audit.
"""
import argparse
from collections import Counter
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import struct

from analyze_collection_trial import incident
from analyze_story_sensors import sensor_records
from diff_bap_capture import load_frames
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


COMBAT_SCHEMAS = (0x80803021, 0x80803023)


def field(fields, offset):
    return next(item["value"] for item in fields if item["offset"] == offset)


def real(value):
    return struct.unpack(">f", value.to_bytes(4, "big"))[0]


def location(frame):
    return dict(frame=frame.frame_order, frame_index=frame.frame_index,
                connection=frame.conn_index, time=frame.frame_ts)


def read_complete(native, payload, handle, outer_presence=False):
    reader = Bits(payload)
    fields = native.read(reader, handle) if not outer_presence or reader.u(1) else []
    bits = reader.pos
    padding = len(payload) * 8 - bits
    if not 0 <= padding <= 7 or reader.u(padding):
        raise ValueError(f"nonzero or oversized tail after {bits} bits")
    return fields, bits


def combat_identity(fields):
    base = field(field(fields, "0"), "0")
    header = field(base, "0")
    subject = field(field(header, "8"), "8")
    actors = []
    for offset in ("60", "90"):
        actor = field(fields, offset)
        identity = field(actor, "0")
        key = field(actor, "14")
        actors.append(dict(unknown04=f"{field(identity, '4'):08x}",
                           player_key=None if key is None else f"{key:016x}",
                           matches_subject=key == subject))
    return dict(subject=f"{subject:016x}", actors=actors)


def combat_report(native, frame, event):
    payload = bytes.fromhex(event["payload_hex"])
    matches, errors = [], {}
    for handle in COMBAT_SCHEMAS:
        try:
            fields, bits = read_complete(native, payload, handle)
            matches.append(dict(schema=f"{handle:08x}", bits=bits,
                                **combat_identity(fields)))
        except (ValueError, IndexError) as error:
            errors[f"{handle:08x}"] = str(error)
    result = dict(**location(frame), bytes=len(payload), events=event["events"],
                  candidates=matches)
    if not matches:
        result["errors"] = errors
    return result


def phase_report(native, frame):
    fields, _ = read_complete(native, frame.payload[21:], 0x80800C56, True)
    row = location(frame)
    for item in fields:
        if not item["present"]:
            continue
        value = item["value"]
        if item["offset"] == "200":
            row["extra"] = dict(phase=field(value, "0") - 1,
                                unknown01=field(value, "1"),
                                counter=field(value, "4") - 0x80000000)
        elif item["offset"] == "208":
            ref = field(value, "4")
            row["goal"] = dict(phase=field(value, "0") - 1,
                               reference_byte=field(ref, "0"),
                               index=field(ref, "4") - 1,
                               hash=f"{field(ref, '8'):08x}",
                               counter=field(value, "10") - 0x80000000)
    return row if "extra" in row or "goal" in row else None


def sensor_authority(native, record):
    reader = Bits(bytes.fromhex(record["payload_hex"]))
    reset = bool(reader.u(1))
    if not reader.u(1):
        return None
    handle = 0x808007D9 if record["variant"] == 4 else 0x80800556
    fields = native.read(reader, handle)
    if reader.pos > record["bits"]:
        raise ValueError("authority extends past declared sensor length")
    if record["variant"] == 40:
        return dict(reset=reset, fields=fields)
    triplets = []
    for argument in field(field(fields, "10"), "10"):
        dynamic = field(argument, "40")
        if dynamic["handle"] != "8080279a":
            continue
        values = dynamic["fields"]
        triplets.append([
            [field(values, f"{offset:x}") - 0x80000000,
             field(values, f"{offset + 4:x}") - 0x80000000,
             real(field(values, f"{offset + 8:x}"))]
            for offset in (0, 12, 24)
        ])
    return dict(reset=reset, triplets=triplets)


def audit(path, native):
    counts, classifications = Counter(), Counter()
    samples, exceptional, phases, sensors, failures = {}, [], [], [], []
    previous = {}
    for frame in load_frames(path):
        kind = int.from_bytes(frame.payload[9:13], "big")
        try:
            if frame.id == 8 and kind == 0x12:
                event = incident(frame.payload[21:])
                if 606 not in event["events"]:
                    continue
                row = combat_report(native, frame, event)
                matches = row["candidates"]
                counts["combat_reports"] += 1
                counts[f"combat_{len(matches)}_candidates"] += 1
                if len(matches) != 1:
                    exceptional.append(row)
                    continue
                candidate = matches[0]
                counts[f"combat_schema_{candidate['schema']}"] += 1
                tags = event["events"]
                category = "other"
                if 1484 in tags and 1893 in tags and 1662 not in tags:
                    category = "current_owned_kill_tags"
                elif 1662 in tags and 2184 in tags:
                    category = "current_death_tags"
                relation = [actor["matches_subject"] for actor in candidate["actors"]]
                key = f"{category}/subject_match={relation}"
                classifications[key] += 1
                samples.setdefault(f"{candidate['schema']}/{key}", row)
            elif frame.id == 8 and kind == 0x15:
                row = phase_report(native, frame)
                counts["c15_complete"] += 1
                if row is not None:
                    phases.append(row)
            elif frame.id == 9 and kind == 5:
                stream = sensor_records(frame.payload[17:], True)
                for record in stream["records"]:
                    if record["variant"] not in (4, 40):
                        continue
                    authority = sensor_authority(native, record)
                    if authority is None:
                        continue
                    counts[f"family_{record['variant']}_authority_prefix"] += 1
                    identity = (frame.conn_index, record["key"], record["variant"], record["index"])
                    if previous.get(identity) == authority:
                        continue
                    previous[identity] = authority
                    # Preserve representative repeated-command and Guardian
                    # sequences, plus all observed triplet combinations below.
                    selected = record["key"] == "fc0e45a3" or identity[1:] in (
                        ("c5394763", 4, 32), ("972b0f9c", 4, 1))
                    if selected:
                        sensors.append(dict(**location(frame), clock=stream["sequence"],
                                            key=list(identity[1:]), authority=authority))
                    for triplets in authority.get("triplets", []):
                        key = json.dumps(triplets, separators=(",", ":"))
                        counts[f"triplets={key}"] += 1
        except (ValueError, IndexError) as error:
            failures.append(dict(**location(frame), kind=kind, error=str(error)))
    return dict(source=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                counts=dict(counts), classifications=dict(classifications),
                combat_samples=list(samples.values()), exceptional_combat=exceptional,
                phase_reports=phases, selected_sensor_changes=sensors, failures=failures)


def descriptors(native):
    result = {}

    def visit(handle):
        key = f"{handle:08x}"
        if key in result:
            return
        fields, array = native.layout(handle)
        _, root = native.client.schema_root_for_handle(handle)
        result[key] = dict(root=f"{root:08x}", fields=[asdict(item) for item in fields],
                           array=None if array is None else asdict(array))
        for item in fields:
            if item.type_id == 1:
                visit(item.nested_handle)

    for handle in (*COMBAT_SCHEMAS, 0x80800C21, 0x80800D9E, 0x8080279A, 0x80800556):
        visit(handle)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("captures", nargs="+", type=Path)
    args = parser.parse_args()
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    captures = [audit(path, native) for path in args.captures]
    result = dict(elf_sha256=hashlib.sha256(native.client.data).hexdigest(),
                  scope="Candidate combat layouts; complete C15; S05 authority prefixes only. "
                        "Type35 uses the reader's contextual 64-bit assumption.",
                  descriptors=descriptors(native), captures=captures)
    args.output.write_text(json.dumps(result, indent=2, allow_nan=False) + "\n")
    for capture in captures:
        print(capture["source"],
              {key: value for key, value in capture["counts"].items() if not key.startswith("triplets=")},
              "failures", len(capture["failures"]))


if __name__ == "__main__":
    main()
