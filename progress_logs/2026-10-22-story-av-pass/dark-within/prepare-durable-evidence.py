"""Compress compact evidence; media/raw installed packages remain on NAS."""
from pathlib import Path
import gzip,json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/dark-within')
for name in ['source-catalog.json','encounter-graph.json','private-spatial.json','music-cue1-verified.json','baseline-focused-v1.jsonl','completion-checks-v1.jsonl','completion-checks-v2.jsonl','final-focused-v1.jsonl','final-restored-focused.jsonl','original-export-v1.jsonl','original-export-v2.jsonl','population-recorder-v1.jsonl','population-recorder-v2.jsonl','private-flow-v1.jsonl','private-flow-v2.jsonl','private-flow-v3.jsonl','private-flow-v4.jsonl','private-flow-v5.jsonl','ending-removed-control.jsonl','wave-removed-control.jsonl']:
 (ROOT/(name+'.gz')).write_bytes(gzip.compress((ROOT/name).read_bytes(),mtime=0))
def strip(value):
 if isinstance(value,dict):return {key:strip(item) for key,item in value.items() if key!='text'}
 if isinstance(value,list):return [strip(item) for item in value]
 return value
(ROOT/'music-review-compact.json.gz').write_bytes(gzip.compress((json.dumps(strip(json.loads((ROOT/'music-review.json').read_text())),indent=2)+'\n').encode(),mtime=0))
for source,target in [('audio/receipt.json','audio-extraction-receipt.json'),('audio/decode.json','audio-decode.json')]:
 (ROOT/target).write_bytes((ROOT/source).read_bytes())
