#!/usr/bin/env python3
"""Compare generated scene publications with independently selected retail scenes.

The manifest supplies capture, connection, frame, generated name and stage.
Nothing from the reference is supplied to scene generation. Unknown payloads
remain explicit mismatches; record resets and sensed data are not masked.
"""
import argparse
import gzip
import hashlib
import json
from collections import Counter
from pathlib import Path
from functools import cache

from analyze_story_sensors import frames, sensor_records
from audit_guardian_dispatch import differences
from offline_actor_record import decode_actor_record, schema_fields
from verify_bubble_roundtrip import Bits
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader


def key(record):
    return f"{record['key']}:{record['variant']}:{record['index']}"


@cache
def bindings():
    result = {}
    content_dir = Path(__file__).resolve().parents[1] / "v2/internal/bap/content"
    paths = sorted(content_dir.glob("*_sensor_catalog.json.gz")) or sorted(content_dir.glob("*_sensor_catalog.json"))
    for path in paths:
        if path.suffix == ".gz":
            with gzip.open(path, "rt", encoding="utf-8") as handle:
                data = json.load(handle)
        else:
            data = json.loads(path.read_text())
        for scene in data["scenario"]["scenes"]:
            for sensor in scene["sensors"]:
                result[key(sensor)] = sensor
    return result


def decoded(record, native=None):
    if record["variant"] == 2:
        return decode_actor_record(record)
    reader = Bits(bytes.fromhex(record["payload_hex"]))
    result = dict(authority_reset=bool(reader.u(1)), authority_present=bool(reader.u(1)))
    # Squad authority metadata is exported from the native schema, independently
    # of the hand-written Go serializer. Keep biased scalar codes unchanged.
    if result["authority_present"]:
        if native is not None:
            handle = bindings()[key(record)]["auth_schema"]
            result["authority"] = native.read(reader, int(handle, 16))
        elif record["variant"] != 1:
            return dict(**result, undecoded=True)
        else:
            result["authority"] = schema_fields(reader, 0x8080071e)
    if bindings().get(key(record), {}).get("sense_schema") is not None:
        result["sensed_present"] = bool(reader.u(1))
    result["remaining_bits"] = record["bits"] - reader.pos
    if result["remaining_bits"] < 0:
        raise ValueError("authority exceeds record extent")
    result["remaining_hex"] = hex(reader.u(result["remaining_bits"]))
    return result


def compare(reference, generated, native=None):
    left = {key(record): record for record in reference["records"]}
    right = {key(record): record for record in generated["records"]}
    result = dict(reference_header={k: v for k, v in reference.items() if k != "records"},
                  generated_header={k: v for k, v in generated.items() if k != "records"},
                  reference_count=len(left), generated_count=len(right),
                  missing=sorted(left.keys() - right.keys()), extra=sorted(right.keys() - left.keys()),
                  exact=[], different=[], by_family={})
    counts = {}
    for identity in sorted(left.keys() & right.keys()):
        a, b = left[identity], right[identity]
        exact = a["bits"] == b["bits"] and a["sha256"] == b["sha256"]
        counts.setdefault(a["variant"], Counter())["exact" if exact else "different"] += 1
        if exact:
            result["exact"].append(identity)
            continue
        detail = dict(key=identity, reference_bits=a["bits"], generated_bits=b["bits"],
                      reference_sha256=a["sha256"], generated_sha256=b["sha256"])
        try:
            decoded_a, decoded_b = decoded(a, native), decoded(b, native)
            detail["fields"] = differences(decoded_a, decoded_b)
            detail["fully_decoded_authority"] = not decoded_a.get("undecoded") and not decoded_b.get("undecoded")
        except (ValueError, KeyError) as error:
            detail["decode_error"] = str(error)
        result["different"].append(detail)
    result["by_family"] = {str(k): dict(v) for k, v in sorted(counts.items())}
    return result


def compact_comparison(value):
    """Keep counts and decode boundaries; full field differences stay in report."""
    result = {k: v for k, v in value.items() if k not in ("exact", "different")}
    result["exact_count"] = len(value["exact"])
    result["different_count"] = len(value["different"])
    result["decode_errors"] = dict(Counter(record["decode_error"] for record in value["different"] if "decode_error" in record))
    result["authority_equal_with_other_differences"] = [
        record["key"] for record in value["different"] if record.get("fully_decoded_authority")
        and not any(field["path"] == "$.authority" or field["path"] == "$.authority_present"
                    or field["path"].startswith(("$.authority[", "$.authority."))
                    for field in record.get("fields", []))]
    return result


def save_report(path, result, summary):
    path.write_text(json.dumps(result, indent=2) + "\n")
    if summary:
        compact = json.loads(json.dumps(result))
        compact["full_report_sha256"] = hashlib.sha256(path.read_bytes()).hexdigest()
        for row in compact.get("cases", []):
            row["comparison"] = compact_comparison(row["comparison"])
        for row in compact.get("effects", []):
            row["last_publication"] = compact_comparison(row["last_publication"])
        summary.write_text(json.dumps(compact, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("generated", type=Path)
    parser.add_argument("manifest", type=Path, nargs="?")
    parser.add_argument("--effects", action="store_true", help="Inspect bounded common-projector effect traces")
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--elf", type=Path, help="Native schema descriptors for additional authority families")
    parser.add_argument("--summary", type=Path, help="Compact evidence with a hash of the full report")
    args = parser.parse_args()
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000)) if args.elf else None
    if args.effects:
        results = []
        for line in args.generated.read_text().splitlines():
            row = json.loads(line)
            streams = {name: [sensor_records(bytes.fromhex(body), True) for body in row[name]]
                       for name in ("reference", "generated")}
            final = {}
            inventories = {}
            for name, messages in streams.items():
                last = {}
                inventories[name] = []
                for message in messages:
                    inventories[name].append([key(record) for record in message["records"]])
                    for record in message["records"]:
                        last[key(record)] = record
                final[name] = dict(records=list(last.values()))
            results.append(dict(effect=row["effect"], messages=inventories,
                                last_publication=compare(final["reference"], final["generated"], native)))
            observations = {}
            for stage in ("generated", "refresh", "reentry"):
                records = final["generated"]["records"] if stage == "generated" else sensor_records(bytes.fromhex(row[stage]), True)["records"]
                observations[stage] = {}
                for record in records:
                    if key(record) not in ("3c3ec728:32:9", "634863c2:37:21"):
                        continue
                    value = decoded(record, native)
                    observations[stage][key(record)] = dict(
                        authority_reset=value["authority_reset"],
                        fields=[field for field in value.get("authority", [])
                                if field["offset"] in ("30", "34") or record["variant"] == 37])
            results[-1]["retained_progress"] = observations
        save_report(args.output, dict(
            source_sha256=hashlib.sha256(args.generated.read_bytes()).hexdigest(), effects=results,
            limitation="Last publications are compared without merging omitted fields; this is not a claim of retained-state equivalence or gameplay-gate coverage."), args.summary)
        for result in results:
            value = result["last_publication"]
            print(result["effect"], "exact", len(value["exact"]), "different", len(value["different"]),
                  "missing", len(value["missing"]), "extra", len(value["extra"]))
        return
    if args.manifest is None:
        parser.error("scene mode requires a manifest")
    generated = {}
    for line in args.generated.read_text().splitlines():
        row = json.loads(line)
        generated[row["name"], row["stage"]] = sensor_records(bytes.fromhex(row["body_hex"]), True)
    cases = json.loads(args.manifest.read_text())
    output = dict(generated_sha256=hashlib.sha256(args.generated.read_bytes()).hexdigest(), cases=[])
    for path in sorted({case["capture"] for case in cases}):
        selected = [case for case in cases if case["capture"] == path]
        source = Path(path)
        digest = hashlib.sha256(source.read_bytes()).hexdigest()
        for connection, row in frames(source):
            matches = [case for case in selected if case["connection"] == connection and case["frame"] == row.get("frame_order")]
            if not matches or row["id"] != 9:
                continue
            payload = bytes.fromhex(row["payload_hex"])
            if int.from_bytes(payload[9:13], "big") != 5:
                continue
            for case in matches:
                output["cases"].append(dict(case=case, capture_sha256=digest,
                    comparison=compare(sensor_records(payload[17:], True), generated[case["name"], case.get("stage", "initial")], native)))
    if len(output["cases"]) != len(cases):
        raise ValueError(f"expected {len(cases)} unique S05 frames, found {len(output['cases'])}")
    save_report(args.output, output, args.summary)
    for result in output["cases"]:
        case, value = result["case"], result["comparison"]
        print(case["name"], case["frame"], "exact", len(value["exact"]), "different", len(value["different"]),
              "missing", len(value["missing"]), "extra", len(value["extra"]))


if __name__ == "__main__":
    main()
