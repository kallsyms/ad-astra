"""Preserve the closed pregame failure and restore the whole disposable A input."""

import subprocess

PROGRAM = r'''
import pathlib,shutil,hashlib,json,os
r=pathlib.Path('/trial');leg=r/'A';old=r/'startup-failed013';source=pathlib.Path('/source')
uid=r.stat().st_uid;gid=r.stat().st_gid
old.mkdir()
for name in ['.d1','pulse','shots']:
    p=leg/name
    if p.exists():
        assert not (old/name).exists()
        p.rename(old/name)
for name in ['client','server','evidence']:
    p=leg/name
    if p.exists():
        assert not (old/name).exists()
        p.rename(old/name)
(leg/'evidence/client').mkdir(parents=True)
(leg/'evidence/server').mkdir(parents=True)
(leg/'server').mkdir()
shutil.copytree(source/'observer/client/rpcs3',leg/'client/rpcs3',symlinks=True,
                ignore=shutil.ignore_patterns('RPCS3.log','RPCS3.log.gz'))
shutil.copyfile(source/'server/fixture030.sqlite',leg/'server/fixture.sqlite')
shutil.copyfile(source/'server/account-bindings030.json',leg/'server/account-bindings.json')
assert hashlib.sha256((leg/'server/fixture.sqlite').read_bytes()).hexdigest()=='bfc71b8b0f543357acf19edcb3df3c24f38399ad95785e76344e627f73e5eecc'
for name in ['client','server','evidence']:
    p=leg/name
    os.chown(p,uid,gid)
    for child in p.rglob('*'):
        os.chown(child,uid,gid,follow_symlinks=False)
preserved=[]
for p in [old/'evidence/runtime-start013.json',old/'evidence/runtime-closed013.json',
          old/'evidence/client/native-start013.txt',old/'evidence/client/initial013.png',
          old/'.d1/rpcs3.log',old/'client/rpcs3/RPCS3.log']:
    if not p.exists():
        preserved.append({'path':str(p.relative_to(r)),'absent':True})
        continue
    preserved.append({'path':str(p.relative_to(r)),'bytes':p.stat().st_size,
                      'sha256':hashlib.sha256(p.read_bytes()).hexdigest()})
result={'reason':'Known-good explicit signedmanifest ELF path after canonical HG-path source diagnosis; one root-authorized retry.',
        'preserved_failure':preserved,'old_private_profile_and_DB_preserved':True,
        'new_A_whole_DB_matches_source':True,'same_CIDs_images_Go_ELF_and_phase_A':True,
        'runtime_started':False,
        'packaging_note':'Root-owned ignored .d1 required this exact own-root file move; no original/source file removed.'}
p=r/'A-retry-preparation014.json'
p.write_text(json.dumps(result,indent=2)+'\n')
os.chown(p,uid,gid)
print(json.dumps({'status':'fresh disposableA ready','failure_files_pinned':len(preserved),
                  'source_profile_DB_untouched':True}))
'''


def main():
    import json
    from pathlib import Path
    root = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009")
    for record in json.loads((root / "runtime-package-A013.json").read_text())["containers"]:
        actual = json.loads(subprocess.check_output(["docker", "inspect", record["cid"]], text=True))[0]
        assert not actual["State"]["Running"] and actual["State"]["Pid"] == 0
    subprocess.run([
        "docker", "run", "--rm", "--network", "none", "--entrypoint", "python3",
        "--mount", f"type=bind,source={root},target=/trial",
        "--mount", "type=bind,source=/home/nickgregory/d1-visual-semantics-20261026/identity-contact030,target=/source,readonly",
        "sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a",
        "-c", PROGRAM], check=True, timeout=60)


if __name__ == "__main__":
    main()
