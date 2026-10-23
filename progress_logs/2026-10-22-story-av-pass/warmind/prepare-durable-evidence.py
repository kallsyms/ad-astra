"""Keep compact, source-qualified evidence; installed media remains NAS-only."""
from pathlib import Path
import gzip,json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
for name in ['source-catalog.json','encounter-graph.json','private-spatial.json','source-verification-manifest.json','music-cue2-verified.json','wave-overlap-source.json','intake-focused.jsonl','original-export.jsonl','intake-missing-arming.jsonl','candidate-arming-v1.jsonl','candidate-lifecycle-v1.jsonl','candidate-lifecycle-v2.jsonl','candidate-full-flow-v1.jsonl','candidate-full-flow-v2.jsonl','candidate-full-flow-v3.jsonl','candidate-lifecycle-v4.jsonl','candidate-focused-v5.jsonl','final-focused-v1.jsonl','final-restored-focused.jsonl','original-overlap-export-v1.jsonl','original-overlap-export-v2.jsonl','original-overlap-export-v3.jsonl','arming-removed-control.jsonl','arming-removed-control-v2.jsonl','wave-removed-control-v2.jsonl','arming-removed-control-v3.jsonl','wave-removed-control-v3.jsonl','prior-producer-runtime.jsonl']:
 path=ROOT/name
 if path.exists():(ROOT/(name+'.gz')).write_bytes(gzip.compress(path.read_bytes(),mtime=0))
def strip(v):
 if isinstance(v,dict):return {k:strip(x) for k,x in v.items() if k!='text'}
 if isinstance(v,list):return [strip(x) for x in v]
 return v
for source,target in [('music-review.json','music-review-compact.json.gz'),('audio-bundle-verified-v2.json','audio-source-bundle.json.gz')]:
 (ROOT/target).write_bytes(gzip.compress((json.dumps(strip(json.loads((ROOT/source).read_text())),indent=2)+'\n').encode(),mtime=0))
for source,target in [('audio/receipt.json','audio-extraction-receipt.json'),('audio/decode.json','audio-decode.json')]:
 (ROOT/target).write_bytes((ROOT/source).read_bytes())
# Raw export rows preserve original hashes and schema scans, without copied media.
rows=[json.loads(x) for x in (ROOT/'original-export.jsonl').read_text().splitlines() if x.startswith('{')]
text=''.join(x.get('Output','') for x in rows)
original=[json.loads(x.split('WARMIND_RETAIL_ROW ',1)[1]) for x in text.splitlines() if 'WARMIND_RETAIL_ROW ' in x]
(ROOT/'original-retail-rows.json.gz').write_bytes(gzip.compress((json.dumps(original,indent=2)+'\n').encode(),mtime=0))
print(json.dumps(dict(original_rows=len(original),direct_vo_paths=len(json.loads((ROOT/'direct-vo-paths.json').read_text())))))
