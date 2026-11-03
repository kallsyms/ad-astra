import os,stat,time,json,hashlib,subprocess,tarfile,io,shlex
from pathlib import Path
ROOT=Path.cwd()
REMOTE="/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-headroom-20261101-002"
LOCAL=ROOT/"progress_logs/2026-10-26-visual-semantics/infrastructure/local-headroom-20261101-002"
EXCLUDED=("pkg","package","cache","profile","game-view","dev_hdd","dev_flash","rpcs3","ghidra")
CUTOFF=1789952400
def meta(p):
 s=p.lstat()
 return dict(device=s.st_dev,inode=s.st_ino,bytes=s.st_size,mtime_ns=s.st_mtime_ns,nlink=s.st_nlink,mode=s.st_mode)
def eligible(m):
 return stat.S_ISREG(m["mode"]) and m["nlink"]==1 and m["mtime_ns"]<CUTOFF*1000000000
rows=[]
for base,dirs,files in os.walk(ROOT/".d1/runlogs"):
 dirs[:]=[d for d in dirs if not any(x in d.lower() for x in EXCLUDED)]
 for name in files:
  p=Path(base)/name
  if p.suffix.lower() not in (".png",".jpg",".jpeg",".mkv",".mp4",".mov",".webm"):continue
  m=meta(p)
  if eligible(m):rows.append(dict(path=str(p.relative_to(ROOT)),source=str(p),metadata=m))
rows.sort(key=lambda x:x["metadata"]["bytes"],reverse=True)
before=os.statvfs(ROOT);before_free=before.f_bavail*before.f_frsize
receiver=r"""
import sys,json,tarfile,hashlib,os,subprocess
from pathlib import Path
root=Path(REMOTE_LITERAL)
fstype=subprocess.check_output(["findmnt","-n","-T",str(root.parent),"-o","FSTYPE"],text=True).strip()
assert fstype in ("nfs","nfs4","cifs"),fstype
root.mkdir(parents=True,exist_ok=True)
expected=None;copied=[]
with tarfile.open(fileobj=sys.stdin.buffer,mode="r|") as archive:
 for member in archive:
  assert member.isfile()
  stream=archive.extractfile(member)
  if member.name=="__control.json":
   expected=json.load(stream);continue
  assert expected is not None
  rel=member.name
  assert rel in expected["files"] and rel.startswith(".d1/runlogs/") and ".." not in Path(rel).parts
  wanted=expected["files"][rel]
  destination=root/"files"/rel
  destination.parent.mkdir(parents=True,exist_ok=True)
  if destination.exists():
   actual=hashlib.sha256(destination.read_bytes()).hexdigest()
   assert destination.stat().st_size==wanted["bytes"] and actual==wanted["sha256"]
   incoming=hashlib.sha256()
   for chunk in iter(lambda:stream.read(1048576),b""):incoming.update(chunk)
   assert incoming.hexdigest()==actual
  else:
   digest=hashlib.sha256();size=0
   with destination.open("xb") as out:
    for chunk in iter(lambda:stream.read(1048576),b""):
     out.write(chunk);digest.update(chunk);size+=len(chunk)
    out.flush();os.fsync(out.fileno())
   assert size==wanted["bytes"] and digest.hexdigest()==wanted["sha256"]
  reread=hashlib.sha256()
  with destination.open("rb") as check:
   for chunk in iter(lambda:check.read(1048576),b""):reread.update(chunk)
  assert reread.hexdigest()==wanted["sha256"]
  copied.append(dict(path=rel,bytes=wanted["bytes"],sha256=wanted["sha256"]))
assert len(copied)==len(expected["files"])
receipt=dict(batch=expected["batch"],fstype=fstype,full_reread=True,files=copied)
(root/"receipts").mkdir(exist_ok=True)
(root/"receipts"/("batch-%04d.json"%expected["batch"])).write_text(json.dumps(receipt,indent=2)+"\n")
print(json.dumps(receipt))
""".replace("REMOTE_LITERAL",repr(REMOTE))
done=[];batches=[];skipped=[];started=time.time()
for start in range(0,len(rows),64):
 batch=rows[start:start+64];number=start//64+1
 selected=[]
 for row in batch:
  p=Path(row["source"])
  if meta(p)!=row["metadata"]:skipped.append(dict(path=row["path"],reason="metadata changed before copy"));continue
  digest=hashlib.sha256()
  with p.open("rb") as stream:
   for chunk in iter(lambda:stream.read(1048576),b""):digest.update(chunk)
  if meta(p)!=row["metadata"]:skipped.append(dict(path=row["path"],reason="metadata changed during hash"));continue
  row["sha256"]=digest.hexdigest();selected.append(row)
 if not selected:continue
 control=dict(batch=number,files={x["path"]:dict(bytes=x["metadata"]["bytes"],sha256=x["sha256"]) for x in selected})
 process=subprocess.Popen(["ssh","epyc2","python3 -c "+shlex.quote(receiver)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 try:
  with tarfile.open(fileobj=process.stdin,mode="w|") as archive:
   data=(json.dumps(control)+"\n").encode();info=tarfile.TarInfo("__control.json");info.size=len(data);archive.addfile(info,io.BytesIO(data))
   for row in selected:
    p=Path(row["source"])
    assert meta(p)==row["metadata"],str(p)
    info=tarfile.TarInfo(row["path"]);info.size=row["metadata"]["bytes"];info.mode=0o600;info.mtime=row["metadata"]["mtime_ns"]//1000000000
    with p.open("rb") as stream:
     s=os.fstat(stream.fileno())
     assert (s.st_dev,s.st_ino,s.st_size,s.st_mtime_ns,s.st_nlink)==tuple(row["metadata"][k] for k in ("device","inode","bytes","mtime_ns","nlink"))
     archive.addfile(info,stream)
  process.stdin.close();output=process.stdout.read();errors=process.stderr.read();rc=process.wait()
  assert rc==0,errors.decode()[-2000:]
  verified=json.loads(output);assert verified["full_reread"] and verified["fstype"] in ("nfs","nfs4","cifs")
  by_path={x["path"]:x for x in verified["files"]}
  assert all(by_path[x["path"]]["sha256"]==x["sha256"] and by_path[x["path"]]["bytes"]==x["metadata"]["bytes"] for x in selected)
 except BaseException:
  process.kill();process.wait();raise
 check=subprocess.run(["/usr/sbin/lsof","-n","-P","-F","n","--",*[x["source"] for x in selected]],capture_output=True,text=True)
 assert check.returncode in (0,1),check.stderr[-1000:]
 assert not any(x in check.stderr.lower() for x in ("permission denied","can't stat","cannot stat")),check.stderr[-1000:]
 opened={str(Path(line[1:]).resolve()) for line in check.stdout.splitlines() if line.startswith("n")}
 removed=[]
 for row in selected:
  p=Path(row["source"])
  if str(p.resolve()) in opened:skipped.append(dict(path=row["path"],reason="open handle at unlink snapshot"));continue
  if meta(p)!=row["metadata"]:skipped.append(dict(path=row["path"],reason="metadata changed before unlink"));continue
  p.unlink();removed.append(row);done.append(row)
 free=os.statvfs(ROOT);available=free.f_bavail*free.f_frsize
 batches.append(dict(number=number,verified=len(selected),removed=len(removed),removed_bytes=sum(x["metadata"]["bytes"] for x in removed),free_bytes=available,open_handle_snapshot_returncode=check.returncode))
 if number==1 or number%5==0:print(json.dumps(dict(batch=number,reclaimed_bytes=sum(x["metadata"]["bytes"] for x in done),free_bytes=available)),flush=True)
 if available>500000000 and not LOCAL.exists():
  LOCAL.mkdir(parents=True);(LOCAL/"archive002.py").write_text(SOURCE)
 if LOCAL.exists():
  (LOCAL/"progress002.json").write_text(json.dumps(dict(remote=REMOTE,before_free_bytes=before_free,batches=batches,files=done,skipped=skipped),indent=2)+"\n")
 if available>=3300000000:break
after=os.statvfs(ROOT);receipt=dict(id="local-headroom-20261101-002",started_unix=started,finished_unix=time.time(),controller_sha256=hashlib.sha256(SOURCE.encode()).hexdigest(),remote="epyc2:"+REMOTE,before_free_bytes=before_free,after_free_bytes=after.f_bavail*after.f_frsize,verified_removed_files=len(done),verified_removed_bytes=sum(x["metadata"]["bytes"] for x in done),candidate_files=len(rows),candidate_bytes=sum(x["metadata"]["bytes"] for x in rows),excluded_subtrees=list(EXCLUDED),cutoff_unix=CUTOFF,scope="Inactive old regular media only; no directories/source/JSON/history/Codex/game/package/profile/cache changes; exact files preserved by relative path on real NAS with full SHA reread.",batches=batches,files=done,skipped=skipped)
LOCAL.mkdir(parents=True,exist_ok=True);(LOCAL/"archive002.py").write_text(SOURCE);p=LOCAL/"receipt002.json";p.write_text(json.dumps(receipt,indent=2)+"\n")
remote_store="from pathlib import Path;import sys;root=Path("+repr(REMOTE)+");(root/'receipt002.json').write_bytes(sys.stdin.buffer.read())"
subprocess.run(["ssh","epyc2","python3 -c "+shlex.quote(remote_store)],input=p.read_bytes(),check=True)
print(json.dumps(dict(status="complete",receipt=str(p),receipt_sha256=hashlib.sha256(p.read_bytes()).hexdigest(),files=len(done),reclaimed_bytes=receipt["verified_removed_bytes"],before_free_bytes=before_free,after_free_bytes=receipt["after_free_bytes"])),flush=True)
