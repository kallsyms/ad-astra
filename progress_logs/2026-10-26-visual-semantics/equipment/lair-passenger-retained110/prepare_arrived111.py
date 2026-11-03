#!/usr/bin/env python3
"""Independent clone of reconciled baseline plus exact earned original arrival."""
import hashlib,json,sqlite3
from pathlib import Path
ROOT=Path('/tmp/d1-f37-walker111')
source=ROOT/'bootstrap-after067.sqlite'
original=Path('/tmp/d1-lair-passenger-retained110/original-backup013.sqlite')
proof_path=Path('/tmp/d1-lair-passenger-retained110/recovery-proof110.json')
out=ROOT/'arrived111.sqlite'
INSTANCE='devils-lair-760355278d91ee667aa95e2a77aa04b9'
def sha(p):return hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
def tables(c):
 r={}
 for name, in c.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"):
  rows=sorted(c.execute('SELECT * FROM "'+name+'"').fetchall(),key=repr)
  r[name]=dict(rows=len(rows),sha256=hashlib.sha256(repr(rows).encode()).hexdigest())
 return r
assert sha(source)=='0e5fc51b01ae688add960648165fccc2d2125dc9304fa43f4231a8a6159d762a'
assert sha(original)=='c6c5b1f5bfbd011698ce0407da4d01412c935b39614ea6d33aed0cd71025836b'
assert not out.exists()
p=json.loads(proof_path.read_text());s=p['earned_original_after_arrival']
assert p['full_final_raw_snapshot_equal'] and p['original_revisions_replayed']==7487
assert s['revision']==3152 and s['state']['phase']=='walker' and s['state']['scene']=='blast' and s['state']['sceneEpoch']==2
assert s['pending']==[dict(command_id='strike/arrival/blast/2/0',type='encounter.activate',objective='devils_lair_walker')]
s['activity_hash']=4227723344;s['definition_hash']=p['metadata_migrated_prefix']['definition_hash']
raw=json.dumps(s,separators=(',',':'))
a=sqlite3.connect(source.as_uri()+'?mode=ro',uri=True);b=sqlite3.connect(original.as_uri()+'?mode=ro',uri=True);c=sqlite3.connect(out)
a.backup(c);c.execute('PRAGMA journal_mode=DELETE');c.execute('PRAGMA foreign_keys=ON');before=tables(a)
assert c.execute('SELECT revision FROM game_instances WHERE id=?',(INSTANCE,)).fetchone()==(3151,)
inserted={}
with c:
 for name in ['game_events','game_event_receipts']:
  rows=b.execute('SELECT * FROM '+name+' WHERE instance_id=? AND revision=3152',(INSTANCE,)).fetchall()
  assert len(rows)==1,(name,len(rows))
  assert not c.execute('SELECT 1 FROM '+name+' WHERE instance_id=? AND revision>=3152',(INSTANCE,)).fetchall()
  c.execute('INSERT INTO '+name+' VALUES('+','.join('?' for _ in rows[0])+')',rows[0]);inserted[name]=rows
 c.execute('UPDATE game_instances SET revision=3152,state_json=? WHERE id=?',(raw,INSTANCE))
assert c.execute('PRAGMA integrity_check').fetchone()==('ok',)
assert not c.execute('PRAGMA foreign_key_check').fetchall()
after=tables(c);changed=[n for n in before if before[n]!=after[n]]
assert changed==['game_event_receipts','game_events','game_instances'],changed
for name in ['game_events','game_event_receipts']:
 q='SELECT * FROM '+name+' WHERE instance_id=? AND revision<=3152 ORDER BY revision'
 assert c.execute(q,(INSTANCE,)).fetchall()==b.execute(q,(INSTANCE,)).fetchall()
assert json.loads(c.execute('SELECT state_json FROM game_instances WHERE id=?',(INSTANCE,)).fetchone()[0])['state']==p['earned_original_after_arrival']['state']
a.close();b.close();c.close()
r=dict(id='F37-earned-arrived-prefix111',source=str(source),source_sha256=sha(source),original_sha256=sha(original),replay_proof_sha256=sha(proof_path),full_original7487_replay_equal=True,revision=3152,raw_prebind_snapshot_sha256=hashlib.sha256(raw.encode()).hexdigest(),output=str(out),output_sha256=sha(out),changed_tables=changed,inserted_earned_rows=inserted,snapshot=s,tables_before=before,tables_after=after,limits=['Exact original committed arrival is fixture provenance; no native event injected.','Existing later-earned/reconciled character baseline held; failed070 deaths not adopted.','Pending original whole Walker command retained for ordinary current publisher.'])
(ROOT/'preparation111.json').write_text(json.dumps(r,indent=2)+'\n');print(json.dumps({k:r[k] for k in ['id','raw_prebind_snapshot_sha256','output_sha256','changed_tables']}))
