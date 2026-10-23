"""Block-verify bounded source closure and preserve every requested identity."""
from pathlib import Path
import gzip,hashlib,json,sys
SOURCE=Path('/tmp/d1-story-av-20261022/warmind/source')
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
sys.path.insert(0,str(SOURCE/'tools'))
from verify_package_tag_blocks import verify
catalog=json.loads((ROOT/'source-catalog.json').read_text())
closure=json.loads((ROOT/'source-closure.json').read_text())
tags=set(catalog['sources'])|{r['tag'] for r in closure['definitions']}|{'80cb806a'}
manifest=dict(requested_tags=sorted(tags),basis=['Full scoped scenario catalogue source tags','Every bounded recursively followed definition','Scenario resource80cb806a'],limits=['Package block integrity authenticates bytes, not inferred callbacks, visible population or complete native scheduling.'])
(ROOT/'source-verification-manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
result=verify(Path('/home/nickgregory/d1-nexus-population-20261016/packages'),sorted(tags))
assert not result['issues'],result['issues']
result['source_manifest_sha256']=hashlib.sha256((ROOT/'source-verification-manifest.json').read_bytes()).hexdigest()
(ROOT/'source-integrity-complete.json.gz').write_bytes(gzip.compress((json.dumps(result,indent=2)+'\n').encode(),mtime=0))
print(json.dumps(dict(requested=len(tags),issues=len(result['issues']),fields=list(result))))
