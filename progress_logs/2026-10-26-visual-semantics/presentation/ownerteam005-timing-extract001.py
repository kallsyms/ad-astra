#!/usr/bin/env python3
"""Summarize the sealed ordinary005 capsule; no emulator or database writes."""
import collections
import hashlib
import json
from pathlib import Path
import statistics


ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
CASE = ROOT / 'probe/ownerteam-ordinary005'


def rows(path):
    return [json.loads(line) for line in path.read_text().splitlines() if line]


def describe(path):
    data = path.read_bytes()
    return dict(path=str(path.relative_to(ROOT)), bytes=len(data),
                sha256=hashlib.sha256(data).hexdigest())


journal = rows(CASE / 'ownerteam001/controller-journal.jsonl')
continuation = rows(CASE / 'ownerteam001/ordinary/continuation-journal.jsonl')
guards = [row for row in continuation if row['kind'] == 'native-guard']
native = [row['sample']['raw']['native'] for row in guards]
checkpoints = rows(CASE / 'ownerteam001/ordinary/terminal/checkpoint-observations.jsonl')
terminal = next(row for row in checkpoints if row.get('event', {}).get('phase') in ('success', 'failure'))
failure = next(row for row in continuation if row['kind'] == 'continuation-failure')
deadline = terminal['event']['deadline'] / 1000
groups = collections.defaultdict(list)
captures = []
for row in journal:
    label = row['label']
    group = ('screenshot' if label.startswith('original-') else
             'capture-owner' if label.startswith('capture-owner-') else label)
    groups[group].append(row['end'] - row['start'])
    if label.startswith('capture-owner-after-ownerteam-terminal-'):
        suffix = label.removeprefix('capture-owner-after-')
        before = next(other for other in journal if other['label'] == 'capture-owner-before-' + suffix)
        screenshot = next(other for other in journal if other['label'] == 'original-' + suffix)
        captures.append(dict(label=suffix, callback_start=before['start'],
                             image_start=screenshot['start'], image_end=screenshot['end'],
                             final_owner_end=row['end'], duration=row['end'] - before['start']))
damage = rows(CASE / 'native/vitality-refresh.jsonl')
damage_gaps = [right['time'] - left['time'] for left, right in zip(damage, damage[1:])]
decode = json.loads((CASE / 'whole-c06-native-decode002.json').read_text())
recording_path = ROOT / 'probe/ownerteam-ordinary003/recording001.json'
recording = json.loads(recording_path.read_text())
stream = recording['probe']['streams'][0]
wall = guards[-1]['time'] - guards[0]['time']
elapsed = native[-1]['elapsed_seconds'] - native[0]['elapsed_seconds']
selected = [CASE / name for name in (
    'sealed-timing-manifest.json', 'result.json', 'whole-c06-native-decode002.json',
    'ownerteam001/controller-journal.jsonl', 'ownerteam001/ordinary/continuation-journal.jsonl',
    'ownerteam001/ordinary/terminal/baseline.json',
    'ownerteam001/ordinary/terminal/checkpoint-observations.jsonl',
    'ownerteam001/ordinary/terminal/result.json', 'native/vitality-refresh.jsonl',
    'automatic-closure.json')]
selected.append(recording_path)
manifest = json.loads((CASE / 'sealed-timing-manifest.json').read_text())
indexed = {row['path']: row for row in manifest['artifacts']}
artifacts = [describe(path) for path in selected]
for artifact in artifacts:
    if artifact['path'].endswith('/sealed-timing-manifest.json'):
        continue
    retained = indexed[artifact['path']]
    assert (retained['bytes'], retained['sha256']) == (artifact['bytes'], artifact['sha256'])
print(json.dumps(dict(
    scope='Closed005 evidence only; no game/control/write operations or whole-media hashing.',
    selected_artifacts=artifacts, selected_manifest_entries_verified=len(artifacts) - 1,
    native_guard=dict(count=len(guards), first_time=guards[0]['time'], last_time=guards[-1]['time'],
                      first=native[0], last=native[-1], wall_seconds=wall,
                      integrated_capture_seconds=elapsed, capture_seconds_per_wall_second=elapsed / wall,
                      held={key: [json.loads(value) for value in sorted({json.dumps(row[key]) for row in native})]
                            for key in ('rate_selector', 'raw_contact_mask', 'effective_contact_mask',
                                        'owner_team', 'capturing_team', 'contested', 'hold_reset',
                                        'owner_reset', 'reset_revision', 'revision', 'filter')}),
    wire=dict(batches=len(decode['batches']), capture_records=decode['capture_records'],
              all_capture_owner_teams=sorted({row['owner_team'] for row in decode['capture_records']})),
    terminal=dict(server_deadline=deadline, observed=terminal, outer_failure=failure,
                  old_outer_cutoff=deadline + 12, callbacks=captures,
                  final_capture_end_after_deadline=captures[-1]['final_owner_end'] - deadline,
                  outer_failure_before_final_capture_end=captures[-1]['final_owner_end'] - failure['time'],
                  closed_time=continuation[-1]['time'], closed_failed=continuation[-1]['failed'],
                  worker_result_present=continuation[-1].get('result') is not None),
    subprocess_wall_seconds_not_cpu={key: dict(count=len(values), total=sum(values),
                                               minimum=min(values), median=statistics.median(values),
                                               maximum=max(values)) for key, values in groups.items()},
    damage_write_events_only=dict(count=len(damage), first=damage[0]['time'], last=damage[-1]['time'],
                                  gap_min=min(damage_gaps), gap_median=statistics.median(damage_gaps),
                                  gap_max=max(damage_gaps)),
    recording=dict(started_at=recording['started_at'], finished_at=recording['finished_at'],
                   width=stream['width'], height=stream['height'], codec=stream['codec_name'],
                   encoder=stream.get('tags', {}).get('encoder'), nominal_frame_rate=stream['r_frame_rate'],
                   nominal_media_seconds=stream['duration'], frames=stream['nb_frames'],
                   audio_monitor=recording['audio_monitor']),
), indent=2))
