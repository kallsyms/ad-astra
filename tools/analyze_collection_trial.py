#!/usr/bin/env python3
"""Correlate a visual collection survey's inputs/poses with BAP traffic.

This is observation tooling: it never awards items or infers pickup success.
C06 identifiers are only the FIRST record, not a decoded message or a class name.
C12's envelope is decoded; its event-specific payload remains opaque.
"""
import argparse
from collections import Counter
import json
import math
from pathlib import Path

from analyze_story_sensors import first_sense_record, frames, sensor_records
from verify_bubble_roundtrip import Bits


def incident(data):
    """8080097d, matching v2/internal/bap/story_decode.go's strict envelope."""
    b = Bits(data)
    n = b.u(5)
    if n > 25:
        raise ValueError('incident event count exceeds 25')
    events = [b.u(12) for _ in range(n)]
    arguments = []
    if b.u(1):
        n = b.u(5)
        if n > 25:
            raise ValueError('incident argument count exceeds 25')
        arguments = [b.u(32) for _ in range(n)]
    n = b.u(9)
    if n > 500:
        raise ValueError('incident payload exceeds 500')
    payload = bytes(b.u(8) for _ in range(n))
    remaining = len(data)*8-b.pos
    if remaining > 7 or b.u(remaining):
        raise ValueError('unexpected incident padding')
    return dict(events=events, arguments=arguments, payload_hex=payload.hex())


def traffic(path):
    events, counts, errors = [], Counter(), []
    for conn, row in frames(path):
        packet_id = row['id']
        p = bytes.fromhex(row['payload_hex'])
        item = dict(connection=conn, frame=row['frame_order'], time=row['frame_ts'],
                    packet_id=f'{packet_id:02x}')
        if packet_id not in (8, 9):
            counts[f'{conn}:outer:{packet_id:02x}'] += 1
            # Runtime resource updates and non-poll requests remain available
            # for checking inventory activity around an attempted collection.
            # In particular keep 0a/0b: generated requests/completions can
            # carry investment actions and are NOT generic heartbeat polls.
            if packet_id not in (0x2a, 0x2b, 0xfa, 0xfb):
                events.append(dict(item, payload_hex=p.hex()))
            continue
        if len(p) < 17:
            errors.append(dict(item, error='short selected-account envelope'))
            continue
        client = packet_id == 8
        kind, size = int.from_bytes(p[9:13], 'big'), int.from_bytes(p[13:17], 'big')
        counts[f'{conn}:{"client" if client else "server"}:{kind:02x}'] += 1
        if len(p) != 17+size+(4 if client else 0):
            errors.append(dict(item, error='selected-account size mismatch'))
            continue
        item['inner_kind'] = f'{kind:02x}'
        if client and kind in (6, 0x12):
            if p[17:21] != bytes(4):
                errors.append(dict(item, error='unsupported request selector'))
                continue
            # The request selector occupies four bytes; the final envelope
            # word is part of the schema, NOT an extra trailer to discard.
            data = p[21:]
            item['schema_hex'] = data.hex()
            try:
                if kind == 6:
                    item['first_sense_record'] = first_sense_record(data)
                    item['decode_scope'] = 'first_identifier_only'
                else:
                    item['incident'] = incident(data)
            except (ValueError, IndexError) as exc:
                item['decode_error'] = str(exc)
            events.append(item)
        elif not client and kind == 5:
            try:
                decoded = sensor_records(p[17:], include_payload=True)
                if decoded['records']:
                    events.append(dict(item, sensors=decoded))
            except (ValueError, IndexError) as exc:
                errors.append(dict(item, error=str(exc)))
        elif kind not in (0x0f,):
            events.append(dict(item, payload_hex=p.hex()))
    return events, dict(counts), errors


def jsonl(path):
    if not path.exists():
        return []
    text = path.read_text()
    lines = text.splitlines()
    rows = []
    for index, line in enumerate(lines):
        if not line:
            continue
        try:
            rows.append(json.loads(line))
        except json.JSONDecodeError:
            if index == len(lines)-1 and not text.endswith('\n'):
                break  # A live driver may still be writing its final row.
            raise
    return rows


def analyze(trace, directories, before=2, after=10):
    events, counts, errors = traffic(trace)
    observations, attempts = [], []
    for directory in directories:
        inputs = jsonl(directory/'inputs.jsonl')
        for observation in jsonl(directory/'events.jsonl'):
            step = observation['step']
            pose_path = directory/f'{step:03d}-pose.json'
            if not pose_path.exists():
                continue
            pose = json.loads(pose_path.read_text())
            item = dict(directory=str(directory), step=step, pose=pose,
                        screenshot=str(directory/f'{step:03d}.png'),
                        observation=observation.get('observation', ''),
                        checkpoint=observation.get('checkpoint', ''))
            observations.append(item)
        for action in inputs:
            a = action['action']
            if a['kind'] != 'press' or a['control'] != 'square':
                continue
            start, end = action['started_at'], action['ended_at']
            pose_path = directory/f'{action["step"]:03d}-pose.json'
            attempts.append(dict(directory=str(directory), **action,
                pose=json.loads(pose_path.read_text()) if pose_path.exists() else None,
                related_frames=[e for e in events if start-before <= e['time'] <= end+after],
                interpretation='Square input attempt; pickup and count change require visual verification'))
    first_sensors = Counter()
    incidents = Counter()
    for event in events:
        if r := event.get('first_sense_record'):
            first_sensors[f'{r["key"]}:{r["variant"]}:{r["index"]}'] += 1
        if r := event.get('incident'):
            incidents[','.join(map(str, r['events']))] += 1
    return dict(version=1, trace=str(trace),
        limitations=['Temporal overlap does not prove causation.',
                     'No inventory or quest count is inferred from an interaction input.',
                     'C06 lists only first identifiers; incident-specific payloads are opaque.'],
        counts=counts, envelope_errors=errors, first_sense_counts=dict(first_sensors),
        incident_counts=dict(incidents), observations=observations,
        interaction_attempts=attempts, events=events)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('trace', type=Path)
    ap.add_argument('--drive-dir', type=Path, action='append', required=True)
    ap.add_argument('--output', type=Path, required=True)
    ap.add_argument('--before', type=float, default=2)
    ap.add_argument('--after', type=float, default=10)
    args = ap.parse_args()
    if any(not math.isfinite(v) or v < 0 for v in (args.before, args.after)):
        ap.error('time windows must be finite and nonnegative')
    result = analyze(args.trace, args.drive_dir, args.before, args.after)
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(observations=len(result['observations']),
        square_attempts=len(result['interaction_attempts']),
        incidents=result['incident_counts'], envelope_errors=len(result['envelope_errors']))))


if __name__ == '__main__':
    main()
