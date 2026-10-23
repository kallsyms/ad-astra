"""Explicit identity reviews; retain all weaker/null peaks and clock limits."""
from pathlib import Path
import json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
references=['468796979.wav','1044212597.wav','286795820.wav','567872799.wav']
review=dict(recordings=[dict(id=letter,video_id=vid,review_scope_seconds=[0,duration],scope_limit='Full recording sampled throughout and dense route/console/defense/return boundaries. Launch Dinklage voice differs from installed Nolan assets; no complete actor census.')for letter,vid,duration in [('b','lk0IYsEnKl8',1945),('c','xcZUFXqBs0k',1681)]],decisions=[],events=[])
for letter in 'bc':
 report=json.loads((ROOT/f'audio-matches-{letter}.json').read_text())
 for row in report['references']:
  if row['reference']not in references:continue
  peak=row['peaks'][0];null=max([p['distinct_reference_landmarks']for p in row.get('shuffled_time_null',[])]or[0])
  review['decisions'].append(dict(recording_id=letter,reference=row['reference'],peak_index=0,status='supported',reason=f"{peak['distinct_reference_landmarks']} coherent landmarks over{peak['supported_half_second_bins']} half-second bins; shuffled-time maximum{null}. Distributed support falls in reviewed Array defense/return context and recurs in independent recording. Identity only; no exact selector/eligibility/activation/timer/ending inference."))
ledger=json.loads((ROOT/'whole-flow-ledger.json').read_text())
for event in ledger['events']:
 for letter in 'bc':
  if letter in event:review['events'].append(dict(id=event['id']+'-'+letter,recording_id=letter,interval_seconds=event[letter],observation=event['observation']))
(ROOT/'audio-reviews.json').write_text(json.dumps(review,indent=2)+'\n')
print(json.dumps(dict(supported_identities=len(review['decisions']),events=len(review['events']))))
