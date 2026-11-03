from pathlib import Path
import sys,json,time,os,hashlib
directory=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-source-019')
case,action,previous,desired=sys.argv[1:5]
references={'source':{'Registry':0x25211add,'Family':4,'Index':41},'null':{'Registry':0x811c9dc5,'Family':-1,'Index':-1}}
assert previous in references and desired in references
context=json.loads((directory/'context-active.json').read_text())
expect=context['expect'];expect['previous_source']=references[previous]
expect['expires_unix_milli']=min(int(time.time()*1000)+22000,expect['deadline'])
assert expect['expires_unix_milli']-int(time.time()*1000)>=(1000 if action=='restore' else 8000),'insufficient guarded window'
request={'case_id':case,'action':action,'expect':expect,'progress_source':references[desired]}
result=directory/(case+'-result.json')
assert not result.exists()
temporary=directory/('.'+case+'-request.tmp')
with temporary.open('x') as stream:
 json.dump(request,stream,sort_keys=True);stream.write('\n');stream.flush();os.fsync(stream.fileno())
os.replace(temporary,directory/'request.json')
fd=os.open(directory,os.O_RDONLY);os.fsync(fd);os.close(fd)
deadline=time.monotonic()+5
while not result.exists():
 if time.monotonic()>=deadline:raise RuntimeError('request result missing; no retry authorized')
 time.sleep(.05)
data=json.loads(result.read_text())
assert data['status']==('captured' if action=='capture' else 'written'),data
if action!='capture':assert data['actual_whole_write_committed']
print(json.dumps({'case_id':case,'status':data['status'],'committed':data.get('actual_whole_write_committed'),'time_unix_milli':data.get('time_unix_milli'),'after_source':data.get('intent',{}).get('after',{}).get('Unknown38'),'body_sha256':data.get('actual_generated_row',{}).get('body_sha256'),'receipt':str(result)}))
