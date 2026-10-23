import pathlib,json,os,subprocess,shutil,sys,hashlib
root=pathlib.Path('/tmp/d1-strike-audio-repair-20261022-will-of-crota');out=root/'trigger-evidence';out.mkdir(exist_ok=True);extractor=out/'extractor';extractor.mkdir(exist_ok=True)
for name in ['tag_meta','liblinoodle3.so','oo2core_3_win64.dll']:shutil.copy2(pathlib.Path('/tmp/d1-audio-rollout-20261022/strikes-all/extractor')/name,extractor/name)
sys.path.insert(0,'/tmp/d1-audio-rollout-20261022/tools');from verify_package_tag_blocks import verify;import package_component_graph as components;import package_sensor_catalog as pkg
packages=pathlib.Path('/home/nickgregory/d1-nexus-population-20261016/packages');ids=['80cb9f84','80cb9f85','80cb9f89','80cc3d42'];check=verify(packages,ids);assert not check['issues'];(out/'integrity.json').write_text(json.dumps(check,indent=2)+'\n');tags=out/'tags';tags.mkdir(exist_ok=True)
with (out/'extract.log').open('w') as log:subprocess.run([str(extractor/'tag_meta'),str(packages),'-v','d1_ttk','-p','ps3','--extract-dir',str(tags),*['0x'+v for v in ids]],env=dict(os.environ,LD_LIBRARY_PATH=str(extractor)),cwd=extractor,stdout=log,stderr=log,check=True)
rows=[]
for path in tags.glob('*.bin'):
 b=path.read_bytes();layout=components.layout(b);definition=layout['definition']['offset'];words=[]
 for i in range(definition,min(len(b)-3,definition+240),4):words.append(dict(offset=i,word=f'{pkg.word(b,i):08x}'))
 rows.append(dict(tag=path.name[:8],sha256=hashlib.sha256(b).hexdigest(),bytes=len(b),layout=layout,definition_words=words))
(out/'trigger-configs.json').write_text(json.dumps(rows,indent=2)+'\n');print(json.dumps(rows,indent=2))
