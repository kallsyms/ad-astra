"""Export actual selected-writer observations without aligning synthetic clocks."""
from pathlib import Path
import json

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
for label, source in [('before', 'before-runtime-v4.jsonl'), ('after', 'final-focused-v2.jsonl')]:
    text_by_test = {}
    for line in (ROOT / source).read_text().splitlines():
        if not line.startswith('{'):
            continue
        event = json.loads(line)
        name = event.get('Test', '')
        text_by_test[name] = text_by_test.get(name, '') + event.get('Output', '')
    exports = []
    for text in text_by_test.values():
        for line in text.splitlines():
            if 'SIEGE_AV_RUNTIME ' in line:
                exports.append(json.loads(line.split('SIEGE_AV_RUNTIME ', 1)[1]))
    if len(exports) != 1:
        raise ValueError(f'{source}: expected one actual runtime export')
    actual = exports[0]
    emissions = []
    for row in actual['observations']:
        key = row['Key']
        emissions.append(dict(controller_key=f"{key['key']:08x}:{key['variant']}:{key['index']}",
                              marker=row['State']['Marker'], arguments=row['State']['Arguments'] or [],
                              start_tick=row['State']['StartTick'], header_sequence=row['Header'],
                              time_us=row['At']//1000, source='actual_selected_writer', refresh=row['Refresh']))
    (ROOT / f'{label}-runtime-final.json').write_text(json.dumps(dict(runtime_kind=actual['runtime_kind'],
        presentation_emissions=emissions,population_observations=actual['population_observations'],state=actual['state'],
        limits=actual['limits']),indent=2)+'\n')
coverage = [f'ef78ad7a:5:{index}' for index in [1,2,9,10,11,12,13,14,15]]
(ROOT / 'trusted-audio-coverage.json').write_text(json.dumps(coverage,indent=2)+'\n')
