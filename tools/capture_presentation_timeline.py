#!/usr/bin/env python3
"""Extract independent F5 observations and original input brackets from BAP.

Use corrected retail/hardware decryption, never a generated server trace as an
oracle. First-observed active state and retained repeats are not relabelled as
starts. This exporter does not read mission scripts or infer input causality.
"""

import argparse
from bisect import bisect_left, bisect_right
from collections import Counter
import copy
from decimal import Decimal
import hashlib
import json
from pathlib import Path

from analyze_collection_trial import incident
from analyze_bap_activity_launches import bytes_field, parse_proto_fields, varint_field
from analyze_story_sensors import first_sense_record, sensor_records
from verify_bubble_roundtrip import Bits, authority


def digest(data):
    return hashlib.sha256(data).hexdigest()


def reference(reader):
    return dict(registry=f"{reader.u(32):08x}", family=reader.u(7) - 1,
                index=reader.u(16) - 32768)


def sequence_authority(record):
    reader = Bits(bytes.fromhex(record["payload_hex"]))
    reset = bool(reader.u(1))
    if not reader.u(1):
        if reader.pos != record["bits"]:
            raise ValueError("absent F5 authority has an unexpected record tail")
        return reset, None
    state = dict(start_tick=reader.u(32) - 0x80000000, marker=reader.u(8))
    state["arguments"] = [reader.u(32) for _ in range(reader.u(2))]
    state["source"] = reference(reader)
    if reader.pos != record["bits"]:
        raise ValueError("F5 authority does not consume exact record extent")
    return reset, state


def observations(path, first=None, last=None, connections=()):
    if first is not None and last is not None and first > last:
        raise ValueError("first frame must not exceed last frame")
    if any(connection < 0 for connection in connections):
        raise ValueError("connection indices must be nonnegative")
    rows, connection = [], -1
    with path.open() as stream:
        for line_number, line in enumerate(stream, 1):
            if not line.strip():
                continue
            row = json.loads(line, parse_float=Decimal)
            if not isinstance(row, dict):
                raise ValueError(f"source line {line_number} is not an object")
            if row.get("kind") == "bap_connection":
                connection += 1
            if row.get("kind") != "bap_frame" or row.get("id") not in (8, 9, 0x2a):
                continue
            row["conn_index"] = int(row.get("conn_index", connection))
            order = row.get("frame_order")
            if not isinstance(order, int) or isinstance(order, bool):
                raise ValueError(f"source line {line_number} has no integer frame_order")
            if first is not None and order < first or last is not None and order > last:
                continue
            if connections and row["conn_index"] not in connections:
                continue
            row["timestamp_us"] = int(Decimal(str(row["frame_ts"])) * 1000000)
            row["source_line"] = line_number
            rows.append(row)
    rows.sort(key=lambda row: (row["timestamp_us"], row["frame_order"],
                               row.get("frame_offset", 0), row["source_line"]))
    return rows


def export(path, segment_id, activity="unassigned_capture_scope", scenario="",
           first=None, last=None, connections=(), source_path=None,
           original_pcap=None, original_pcap_path=None):
    anchors, inputs, outputs, boundaries, failures = [], [], [], [], []
    retained, counts = {}, Counter()
    for row in observations(path, first, last, connections):
        payload = bytes.fromhex(row["payload_hex"])
        if row["id"] == 0x2a:
            fields = parse_proto_fields(payload)
            subtype, body = varint_field(fields, 2), bytes_field(fields, 11)
            if subtype is not None and subtype.value == 4 and body is not None:
                selected = parse_proto_fields(body.body)
                activity_hash, type_hash = varint_field(selected, 1), varint_field(selected, 2)
                if activity_hash is not None and type_hash is not None:
                    boundaries.append(dict(id=f"s0:c{row['conn_index']}:f{row['frame_order']}:selection",
                        source_index=0, source_line=row["source_line"], frame_order=row["frame_order"],
                        frame_index=row["frame_index"], conn_index=row["conn_index"],
                        timestamp_us=row["timestamp_us"], direction=row["direction"], opcode=0x2a,
                        type="original_activity_selection", activity_hash=f"{activity_hash.value:08x}",
                        activity_type_hash=f"{type_hash.value:08x}", selection_hex=body.body.hex(),
                        payload_sha256=digest(payload)))
            continue
        if len(payload) < 17:
            continue
        kind, declared = int.from_bytes(payload[9:13], "big"), int.from_bytes(payload[13:17], "big")
        client = row["id"] == 8
        if len(payload) != 17 + declared + (4 if client else 0):
            failures.append(dict(frame_order=row["frame_order"], error="selected envelope extent"))
            continue
        ident = f"s0:c{row['conn_index']}:f{row['frame_order']}:i{row['frame_index']}:o{row.get('frame_offset', 0)}"
        common = dict(id=ident, source_index=0, source_line=row["source_line"],
                      frame_order=row["frame_order"], frame_index=row["frame_index"],
                      frame_offset=row.get("frame_offset", 0), conn_index=row["conn_index"],
                      timestamp_us=row["timestamp_us"], direction=row["direction"], opcode=row["id"], kind=kind)
        counts[f"{'client' if client else 'server'}:{kind:02x}"] += 1
        if client:
            # Keep original input kinds even when their causal role is unknown.
            # The account admission profile belongs outside a mission oracle.
            if kind == 3:
                continue
            entry = dict(common, inner_hex=payload[17:].hex(), inner_sha256=digest(payload[17:]),
                         schema_hex=payload[21:].hex(), request_selector_hex=payload[17:21].hex(),
                         observed_action="original_client_protocol_input_not_inferred_script_event")
            try:
                if kind == 6:
                    entry["first_sensor_only"] = first_sense_record(payload[21:])
                elif kind == 0x12:
                    entry["incident"] = incident(payload[21:])
                elif kind == 0x15:
                    entry["authority_prefix"] = authority(payload[21:], allow_unparsed_tail=True)
                    if "identity" in entry["authority_prefix"]:
                        continue
                    boundaries.append(dict(common, type="client_authority_prefix",
                                           value=entry["authority_prefix"]))
            except (ValueError, IndexError) as error:
                entry["decode_limit"] = str(error)
            inputs.append(entry)
        elif kind == 2:
            boundaries.append(dict(common, type="original_world_globals",
                inner_hex=payload[17:].hex(), inner_sha256=digest(payload[17:])))
        elif kind == 5:
            try:
                stream = sensor_records(payload[17:], include_payload=True)
                if stream["stream_start"] or stream["owners"]:
                    boundaries.append(dict(common, type="sensor_stream_context",
                        epoch=stream["epoch"], header_sequence=stream["sequence"],
                        stream_start=stream["stream_start"], owners=stream["owners"]))
                frame_anchors = []
                for record_index, record in enumerate(stream["records"]):
                    if record["variant"] == 16:
                        boundaries.append(dict(common, type="original_lifetime_record",
                            resource=dict(registry=record["key"], family=16, index=record["index"]),
                            record_index=record_index, bits=record["bits"],
                            record_payload_hex=record["payload_hex"],
                            header_sequence=stream["sequence"]))
                    if record["variant"] != 5:
                        continue
                    reset, current = sequence_authority(record)
                    if current is None:
                        continue
                    key = row["conn_index"], stream["epoch"], record["key"], record["index"]
                    prior = retained.get(key)
                    if prior is None:
                        change = "first_observed_stop" if current["marker"] == 255 else "first_observed_active"
                    elif prior["marker"] != current["marker"]:
                        change = "stop" if current["marker"] == 255 else "marker_change"
                    elif prior["arguments"] != current["arguments"]:
                        change = "arguments_change"
                    elif prior["source"] != current["source"]:
                        change = "source_change"
                    elif prior["start_tick"] != current["start_tick"]:
                        change = "clock_change_same_marker"
                    else:
                        change = "repeat"
                    retained[key] = current
                    entry = dict(common, id=ident + f":r{record_index}", output_id=ident,
                        record_index=record_index, resource=dict(registry=record["key"], family=5,index=record["index"]),
                        authority=current, prior_authority=prior, header_sequence=stream["sequence"],
                        epoch=stream["epoch"], stream_start=stream["stream_start"], reset=reset,
                        change=change, bits=record["bits"], record_payload_hex=record["payload_hex"],
                        record_sha256=digest(bytes.fromhex(record["payload_hex"])),
                        record_integer_sha256=record["sha256"],
                        lifetime_scope="connection_and_epoch; reset/stream_start retained, not assumed new resource life")
                    anchors.append(entry)
                    frame_anchors.append(entry["id"])
                outputs.append(dict(common, inner_hex=payload[17:].hex(),
                    inner_sha256=digest(payload[17:]), anchor_ids=frame_anchors))
            except (ValueError, IndexError) as error:
                failures.append(dict(common, error=str(error)))
    by_connection = {}
    for entry in inputs:
        by_connection.setdefault(entry["conn_index"], []).append(entry)
    for anchor in anchors:
        cohort = by_connection.get(anchor["conn_index"], [])
        times = [row["timestamp_us"] for row in cohort]
        before = bisect_right(times, anchor["timestamp_us"])
        after = bisect_left(times, anchor["timestamp_us"])
        anchor["preceding_input_ids"] = [row["id"] for row in cohort[max(0, before - 3):before]]
        anchor["following_input_ids"] = [row["id"] for row in cohort[after:after + 2]]
    segment = dict(id=segment_id, activity=activity, scenario=scenario,
        variant_qualification="unresolved_until_original_selection_is_joined",
        anchors=anchors, original_inputs=inputs, original_outputs=outputs,
        boundaries=boundaries, decode_failures=failures, counts=dict(counts),
        limits=["Observed input/output ordering is not proof of causality.",
                "First active observation and reset snapshot are not assumed activation.",
                "Every authority repeat is retained; a new epoch/connection starts separate comparison history.",
                "C06 semantic preview includes its first identifier only; original complete inner bytes remain available.",
                "No wall-clock travel interval is converted into a script timer."])
    source = dict(path=source_path or str(path), sha256=digest(path.read_bytes()),
        classification="unqualified_capture_derivative")
    if original_pcap is not None:
        source.update(original_pcap_path=original_pcap_path or str(original_pcap),
                      original_pcap_sha256=digest(original_pcap.read_bytes()))
    return dict(schema_version=1, sources=[source], segments=[segment])


def select_brackets(timeline, specifications):
    """Select original observations by capture coordinates, never mission policy.

    Specifications name the observed output frames and input/context windows.
    Nearby inputs remain observations: their inclusion does not assert causality.
    """
    original = timeline["segments"][0]
    selected = dict(schema_version=1, sources=copy.deepcopy(timeline["sources"]), segments=[])
    for specification in specifications:
        connection = specification["conn_index"]
        input_connections = set(specification.get("input_connections", [connection]))
        input_connections.add(connection)
        frames = set(specification["anchor_frames"])
        windows = specification.get("input_windows", [])
        if not frames:
            raise ValueError("a bracket requires at least one observed output frame")
        if any(len(window) != 2 or window[0] > window[1] for window in windows):
            raise ValueError("input windows require ordered inclusive frame bounds")
        segment = copy.deepcopy({key: value for key, value in original.items()
                                 if key not in ("anchors", "original_inputs", "original_outputs", "boundaries", "counts")})
        for key in ("id", "activity", "scenario", "variant_qualification"):
            if key in specification:
                segment[key] = specification[key]
        segment["selection_coordinates"] = copy.deepcopy(specification)
        segment["input_scope_connections"] = sorted(input_connections)
        segment["anchors"] = [copy.deepcopy(anchor) for anchor in original["anchors"]
            if anchor["conn_index"] in input_connections and
            (anchor["conn_index"] == connection and anchor["frame_order"] in frames or
             any(lo <= anchor["frame_order"] <= hi for lo, hi in windows))]
        requested = [anchor for anchor in segment["anchors"] if anchor["conn_index"] == connection]
        if frames - {anchor["frame_order"] for anchor in requested}:
            raise ValueError("bracket names an output frame with no F5 observation in its connection")
        for anchor in segment["anchors"]:
            anchor["anchor_role"] = ("requested_primary_boundary" if anchor["conn_index"] == connection
                and anchor["frame_order"] in frames else "original_context_observation")
        input_ids = {ident for anchor in segment["anchors"]
                     for field in ("preceding_input_ids", "following_input_ids") for ident in anchor[field]}
        prior_observation_ids = []
        sensor = specification.get("prior_sensor")
        if sensor:
            for cutoff in sorted({min(frames), *(lo for lo, _ in windows)}):
                preceding = [entry for entry in original["original_inputs"]
                    if entry["conn_index"] in input_connections and entry["frame_order"] < cutoff and
                    entry.get("first_sensor_only", {}).get("key") == sensor["registry"] and
                    entry["first_sensor_only"].get("variant") == sensor["family"] and
                    entry["first_sensor_only"].get("index") == sensor["index"]]
                if preceding:
                    prior_observation_ids.append(preceding[-1]["id"])
                    input_ids.add(preceding[-1]["id"])
        segment["prior_observation_ids"] = sorted(set(prior_observation_ids))
        segment["original_inputs"] = [copy.deepcopy(entry) for entry in original["original_inputs"]
            if entry["conn_index"] in input_connections and
            (entry["id"] in input_ids or any(lo <= entry["frame_order"] <= hi for lo, hi in windows)
             or entry["frame_order"] in specification.get("context_input_frames", [])
             or entry["kind"] == 0x15 and entry["frame_order"] <= max(frames))]
        available = {entry["id"] for entry in segment["original_inputs"]}
        for anchor in segment["anchors"]:
            for field in ("preceding_input_ids", "following_input_ids"):
                anchor[field] = [ident for ident in anchor[field] if ident in available]
        segment["original_outputs"] = [copy.deepcopy(entry) for entry in original["original_outputs"]
            if entry["conn_index"] in input_connections and
            (entry["frame_order"] in frames or any(lo <= entry["frame_order"] <= hi for lo, hi in windows))]
        segment["boundaries"] = [copy.deepcopy(entry) for entry in original["boundaries"]
            if entry["conn_index"] in input_connections and entry["frame_order"] <= max(frames) and
            (entry["type"] in ("sensor_stream_context", "original_world_globals") or entry["id"] in available
             or min(frames) <= entry["frame_order"])]
        selections = [entry for entry in original["boundaries"]
                      if entry["type"] == "original_activity_selection" and
                      entry["timestamp_us"] <= min(anchor["timestamp_us"] for anchor in segment["anchors"])]
        if selections:
            segment["boundaries"].append(copy.deepcopy(selections[-1]))
            segment["captured_selection"] = copy.deepcopy(selections[-1])
            if segment["variant_qualification"] == "unresolved_until_original_selection_is_joined":
                segment["variant_qualification"] = (
                    f"original activity hash {selections[-1]['activity_hash']}, type "
                    f"{selections[-1]['activity_type_hash']}; installed variant label requires catalog join")
        segment["decode_failures"] = [copy.deepcopy(entry) for entry in original["decode_failures"]
            if entry.get("conn_index") in input_connections and
            any(lo <= entry["frame_order"] <= hi for lo, hi in windows)]
        segment["limits"].extend(specification.get("limits", []))
        selected["segments"].append(segment)
    return selected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("capture", type=Path)
    parser.add_argument("--segment-id")
    parser.add_argument("--bracket-spec", type=Path,
                        help="JSON list of observed output frames and original input windows")
    parser.add_argument("--activity", default="unassigned_capture_scope")
    parser.add_argument("--scenario", default="")
    parser.add_argument("--connection", action="append", type=int, default=[])
    parser.add_argument("--first-frame", type=int)
    parser.add_argument("--last-frame", type=int)
    parser.add_argument("--source-path")
    parser.add_argument("--original-pcap", type=Path)
    parser.add_argument("--original-pcap-path")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if not args.segment_id and not args.bracket_spec:
        parser.error("one of --segment-id or --bracket-spec is required")
    try:
        result = export(args.capture, args.segment_id or "capture", args.activity, args.scenario,
                        args.first_frame, args.last_frame, args.connection, args.source_path,
                        args.original_pcap, args.original_pcap_path)
        if args.bracket_spec:
            result = select_brackets(result, json.loads(args.bracket_spec.read_text()))
        args.output.write_text(json.dumps(result, separators=(",", ":")) + "\n")
    except (OSError, ValueError, KeyError, TypeError) as error:
        parser.exit(2, f"error: {error}\n")
    print(json.dumps(dict(segments=len(result["segments"]),
        anchors=sum(len(segment["anchors"]) for segment in result["segments"]),
        inputs=sum(len(segment["original_inputs"]) for segment in result["segments"]),
        failures=sum(len(segment["decode_failures"]) for segment in result["segments"]))))


if __name__ == "__main__":
    main()
