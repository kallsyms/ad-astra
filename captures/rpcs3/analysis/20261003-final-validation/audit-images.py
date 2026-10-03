import hashlib,json,pathlib,subprocess,tarfile,zlib
out=[]
for service in ('d1-server','auth'):
 for arch in ('amd64','arm64'):
  tag=f'd1-final-20261003:{service}-{arch}'
  info=json.loads(subprocess.check_output(['docker','image','inspect',tag]))[0]
  assert info['Architecture']==arch and info['Config']['User']=='65532:65532'
  cid=subprocess.check_output(['docker','create','--platform',f'linux/{arch}',tag],text=True).strip()
  try:
   p=subprocess.Popen(['docker','export',cid],stdout=subprocess.PIPE)
   files=[];commits=[];binary=None;head=None
   with tarfile.open(fileobj=p.stdout,mode='r|') as archive:
    for member in archive:
     if not member.isfile():continue
     name=member.name.removeprefix('./');data=archive.extractfile(member).read()
     files.append({'path':name,'size':len(data),'sha256':hashlib.sha256(data).hexdigest()})
     if name.startswith('app/history.git/objects/'):
      raw=zlib.decompress(data);assert raw.startswith(b'commit '),name
      oid=hashlib.sha1(raw).hexdigest();assert oid==''.join(name.split('/')[-2:]),name
      commits.append(oid)
     elif name=='app/history.git/HEAD':head=data.decode().strip()
     elif name=='app/history.git/config':assert data==b'[core]\nrepositoryformatversion = 0\nbare = true\n'
     elif name==f'usr/local/bin/{"d1-server" if service=="d1-server" else "ad-astra-auth"}':binary=hashlib.sha256(data).hexdigest()
     else:assert name in ('etc/ssl/certs/ca-certificates.crt','etc/hosts','etc/hostname','etc/resolv.conf','.dockerenv','dev/console'),name
   assert p.wait()==0 and binary
   if service=='d1-server':assert head in commits and len(commits)==701
   else:assert not commits and head is None
   out.append({'image':tag,'image_id':info['Id'],'architecture':arch,'user':info['Config']['User'],'binary_sha256':binary,'history_commits':len(commits),'history_head':head,'file_count':len(files),'files':files})
  finally:subprocess.run(['docker','rm','-v',cid],check=True,stdout=subprocess.DEVNULL)
pathlib.Path('/home/nickgregory/d1-final-validation-20261003/image-contents.json').write_text(json.dumps(out,indent=2)+'\n')
for r in out:print({k:v for k,v in r.items() if k!='files'})
