from pathlib import Path
import gzip,hashlib,json,tarfile
source=Path('/tmp/d1-strike-second-pass-20261022/shadow-thief/source')
base=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/shadow-thief')
def sha(path):
 h=hashlib.sha256()
 with path.open('rb') as f:
  for block in iter(lambda:f.read(2**20),b''):h.update(block)
 return h.hexdigest()
files={};links={}
for p in sorted(source.rglob('*')):
 if p.is_symlink():links[str(p.relative_to(source))]=str(p.readlink())
 elif p.is_file():files[str(p.relative_to(source))]=sha(p)
manifest={'files':files,'symlinks':links,'base':'/tmp/d1-story-av-20261022/integration-final/source','shared_successor':{'v2/internal/bap/story_generation.go':'2decb8258bc311424cefb428c64b3aeb948fecb0b6e3bc686f5cf88b206925b8'}}
(base/'final-source-manifest.json.gz').write_bytes(gzip.compress((json.dumps(manifest,indent=2)+'\n').encode(),mtime=0))
archive=base/'final-tested-source.tar.gz'
with tarfile.open(archive,'w:gz') as t:t.add(source,arcname='source')
issues=[];count=0
with tarfile.open(archive,'r:gz') as t:
 for member in t:
  name=member.name.removeprefix('source/')
  if member.isfile():
   f=t.extractfile(member);h=hashlib.sha256()
   for block in iter(lambda:f.read(2**20),b''):h.update(block)
   if files.get(name)!=h.hexdigest():issues.append(name)
   count+=1
  elif member.issym() and links.get(name)!=member.linkname:issues.append(name)
receipt={'archive':str(archive),'archive_sha256':sha(archive),'source_files':len(files),'verified_archive_files':count,'symlinks':links,'issues':issues,'manifest_sha256':sha(base/'final-source-manifest.json.gz')}
(base/'source-archive-verification.json').write_text(json.dumps(receipt,indent=2)+'\n')
if issues or count!=len(files):raise RuntimeError(receipt)
print(json.dumps(receipt))
