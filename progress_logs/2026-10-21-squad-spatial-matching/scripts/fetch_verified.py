"""Research-only verified extraction; configure the source host and paths locally."""
from pathlib import Path
import io,json,shlex,subprocess,sys,tarfile
ROOT=Path(__file__).resolve().parent
label=sys.argv[1];tags=sys.argv[2:]
assert label.replace('-','').isalnum() and all(len(t)==8 and int(t,16)>=0 for t in tags)
remote='''from pathlib import Path
import sys,json,subprocess,tarfile
old=Path.home()/"d1-gardens-spire197-static-20261013-mars"
sys.path.insert(0,str(old/"tools"))
from verify_package_tag_blocks import verify
view=Path.home()/"d1-mars-exclusion-ordinary-trial1-20261012/source-evidence/manifest-packages"
out=Path.home()/"d1-squad-spatial-research-20261021"
request=json.load(sys.stdin);label=request["label"];tags=request["tags"]
r=verify(view,tags);report=out/(label+"-blocks.json");report.write_text(json.dumps(r,indent=2))
if r["issues"]:raise ValueError("package block verification failed")
with (out/(label+"-extract.log")).open("w") as log:
 subprocess.run([str(old/"extractor/bin/tag_meta"),str(view),*tags,"-v","d1_ttk","-p","ps3","--extract-dir",str(out/"tags")],cwd=old/"extractor",stdout=log,stderr=subprocess.STDOUT,check=True)
with tarfile.open(fileobj=sys.stdout.buffer,mode="w|") as archive:
 archive.add(report,arcname=report.name)
 for tag in tags:
  for f in (out/"tags").glob(tag+"_*.bin"):archive.add(f,arcname="tags/"+f.name)
'''
r=subprocess.run(['ssh','-o','BatchMode=yes','a3950x','python3 -c '+shlex.quote(remote)],input=json.dumps(dict(label=label,tags=tags)).encode(),capture_output=True,check=True)
with tarfile.open(fileobj=io.BytesIO(r.stdout)) as archive:archive.extractall(ROOT,filter='data')
print('Extracted',len(tags),'verified tags; archive bytes',len(r.stdout))
