"""Preserve full original S05s and every F5 anchor; bound executable inputs."""
import json
from pathlib import Path

root = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
source = root / 'last-array-av-full-flow-v2.json'
fixture = json.loads(source.read_text())
segment = fixture['segments'][0]
segment['original_inputs'] = [row for row in segment['original_inputs']
                              if row['kind'] in (6, 18) and row['conn_index'] in (6, 7)]
selections = [row for row in segment['boundaries'] if row.get('type') == 'original_activity_selection'
              and row.get('activity_hash') == 'b9fccac7']
assert len(selections) == 1
segment['captured_selection'] = selections[0]
segment['variant_qualification'] = ('ordinary169 activityb9fccac7/story648999f4; installedscenario80cb8089; '
                                    'corrected original hardware derivative exact hash verified')
segment['limits'] += [
    'Every F5 anchor in every retained original S05 is preserved; controllers outside the mission policy are evidence, not automatically enabled.',
    'Executable inputs retain only original C06/C12 on declared primary6/world7; other original control boundaries are metadata, not replayed.',
    'Full protocol bracket does not prove callback causality or current allocation-generation compatibility.',
]
out = Path('/tmp/d1-story-av-20261022/last-array/source/v2/internal/bap/testdata/retail-presentation/last-array-av-runtime.json')
out.write_text(json.dumps(fixture, separators=(',', ':')) + '\n')
print(json.dumps(dict(inputs=len(segment['original_inputs']), outputs=len(segment['original_outputs']),
                      anchors=len(segment['anchors']), bytes=out.stat().st_size)))
