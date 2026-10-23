"""Derive core-trimmed complete-video views without altering model claims."""
from pathlib import Path
import json
from publish import ROOT, WORK, DEST, URLS, clock, safe


def intersects(record, start, end):
    return record['start_seconds'] < end and record['end_seconds'] >= start


def publish_lane(model, mission):
    expected = 15 if mission == 'guardian' else 12
    destination = DEST/'complete-videos'/f'{model}-{mission}'
    destination.mkdir(parents=True, exist_ok=True)
    timeline = []
    movement = []
    causal = []
    chunks = []
    for chunk in range(expected):
        tag = f'{model}-{mission}-{chunk:02d}-full-combined'
        source = ROOT/'runs'/tag
        if not (source/'receipt.json').exists():
            continue
        receipt = json.loads((source/'receipt.json').read_text())
        if not receipt.get('valid'):
            continue
        answer = json.loads((source/'answer.json').read_text())
        manifest = json.loads((WORK/'jobs'/tag/'manifest.json').read_text())
        start, end = manifest['core_start_seconds'], manifest['core_end_seconds']
        chunks.append({'chunk': chunk, 'candidate': tag, 'core': [start, end],
                       'last_location': answer['last_location'], 'coverage': answer['coverage'],
                       'unresolved': answer['unresolved']})
        owned = set()
        for event in answer['events']:
            if not intersects(event, start, end):
                continue
            owned.add(event['id'])
            timeline.append({'chunk': chunk, 'candidate': tag,
                             'display_start': max(start, event['start_seconds']),
                             'display_end': min(end, event['end_seconds']),
                             'continues_from_context': event['start_seconds'] < start,
                             'original': event})
        for segment in answer['movement']:
            if intersects(segment, start, end):
                movement.append({'chunk': chunk, 'candidate': tag,
                                 'display_start': max(start, segment['start_seconds']),
                                 'display_end': min(end, segment['end_seconds']),
                                 'original': segment})
        for hypothesis in answer['causal_hypotheses']:
            if set(hypothesis['effect_event_ids']) & owned:
                causal.append({'chunk': chunk, 'candidate': tag, 'original': hypothesis})
    timeline.sort(key=lambda row: (row['display_start'], row['display_end'], row['chunk'], row['original']['id']))
    movement.sort(key=lambda row: (row['display_start'], row['display_end'], row['chunk']))
    output = {'model': model, 'mission': mission, 'expected_chunks': expected,
              'completed_chunks': len(chunks), 'chunks': chunks,
              'events': timeline, 'movement': movement, 'causal_hypotheses': causal,
              'limits': 'Core-trimmed views of unmodified model claims. Overlap and segmentation may repeat occurrences. No audio or registered player trajectory. Coverage is delivery, not verified perception.'}
    (destination/'timeline.json').write_text(json.dumps(output, indent=2)+'\n')
    intro = [f'# {model}: {mission} complete-video reconstruction', '',
             f'{len(chunks)}/{expected} chunks complete. The rows below are model claims, not independently verified mission logic. Source core intervals are half-open; displayed sample ranges are clipped at core boundaries. Continuing events can appear in adjacent sections. Counts are not distinct occurrences.', '',
             'No audio was supplied. Dialogue refers to visible subtitles; music and audio-only VO are unmeasured. Map associations are hypotheses, not a registered player path.', '',
             '[Movement](movement.md) · [Causal hypotheses](causal.md) · [Structured timeline and unresolved questions](timeline.json)', '']
    lines = intro + ['| Video time | Kind | Observation | Source |', '| --- | --- | --- | --- |']
    for row in timeline:
        event = row['original']
        interval = f"{clock(row['display_start'])}–{clock(row['display_end'])}"
        link = f"{URLS[mission]}&t={int(row['display_start'])}s"
        description = event['description']
        if row['continues_from_context']:
            description = '(Continued from preceding context.) '+description
        if event['uncertainty']:
            description += ' Uncertainty: '+'; '.join(event['uncertainty'])
        source = f"[chunk {row['chunk']:02d}, {event['id']}](../../candidates/{row['candidate']}/answer.json)"
        lines.append(f"| [{interval}]({link}) | {safe(event['kind'])} | {safe(description)} | {source} |")
    (destination/'narrative.md').write_text('\n'.join(lines)+'\n')
    lines = intro + ['| Video time | Movement | Proposed region / map | Candidate features |', '| --- | --- | --- | --- |']
    for row in movement:
        segment = row['original']
        description = segment['description']
        if segment['uncertainty']:
            description += ' Uncertainty: '+'; '.join(segment['uncertainty'])
        lines.append(f"| {clock(row['display_start'])}–{clock(row['display_end'])} | {safe(description)} | {safe(segment['region'])} / {segment['map_bubble']} ({segment['confidence']}) | {safe(', '.join(segment['feature_ids']))} |")
    (destination/'movement.md').write_text('\n'.join(lines)+'\n')
    lines = intro[:7] + ['## Causal hypotheses', '', 'Event IDs are local to the linked chunk. Nearby observations do not prove a causal edge.', '']
    for row in causal:
        h = row['original']
        lines += [f"### Chunk {row['chunk']:02d}: effects {', '.join(h['effect_event_ids'])}", '',
                  h['candidate_cause'], '',
                  f"Support: {h['support']}; confidence: {h['confidence']}. Cause event candidates: {', '.join(h['cause_event_ids']) or 'unresolved'}.", '',
                  f"Features: {', '.join(h['feature_ids']) or 'none'}. Controller/resource candidates: {', '.join(h['controller_ids']) or 'none'}.", '',
                  'Alternatives: '+('; '.join(h['alternatives']) or 'None listed.'), '',
                  'Evidence needed: '+h.get('needed_to_discriminate','[Not supplied by model.]'), '',
                  f"[Unmodified source](../../candidates/{row['candidate']}/answer.json)", '']
    (destination/'causal.md').write_text('\n'.join(lines)+'\n')
    return {'model': model, 'mission': mission, 'complete': len(chunks), 'expected': expected,
            'core_event_intervals': len(timeline), 'movement_intervals': len(movement), 'hypotheses': len(causal)}


if __name__ == '__main__':
    reports = [publish_lane(model, mission) for model in ['sol', 'astra', 'opus'] for mission in ['guardian', 'spire']]
    root = DEST/'complete-videos'
    (root/'coverage.json').write_text(json.dumps(reports, indent=2)+'\n')
    lines = ['# Complete-video results', '', 'Each link contains both chronological observations and a separate candidate causal account, with movement estimates and original chunk provenance. These are research annotations, not executable trigger specifications.', '',
             '| Model | Video | Chunks | Core event intervals | Outputs |', '| --- | --- | --- | ---: | --- |']
    for r in reports:
        lane = f"{r['model']}-{r['mission']}"
        lines.append(f"| {r['model']} | {r['mission']} | {r['complete']}/{r['expected']} | {r['core_event_intervals']} | [Narrative]({lane}/narrative.md), [movement]({lane}/movement.md), [causal hypotheses]({lane}/causal.md) |")
    (root/'README.md').write_text('\n'.join(lines)+'\n')
    print(json.dumps(reports, indent=2))
