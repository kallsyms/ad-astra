#!/usr/bin/env python3
"""Repair only owned Count client graphics env after pre-title zero-treatment failure."""
from pathlib import Path
import hashlib
import json
import shutil
import subprocess

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
CLIENT='d1-visual-semantics-objective-count001-client'
DONOR='d1-visual-semantics-lastarray002-client'
BASE='sha256:31551adaf068c1fc45797ad85a9f79e3343d13aea7401546c7d5458ba7008be7'
def run(args):return subprocess.check_output(args,text=True)
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
record=ROOT/'evidence/preflight/graphics-repair001.json'
assert not record.exists()
archive=ROOT/'evidence/client/pre-graphics';archive.mkdir()
for name in ['RPCS3.log','rpcs3-stdout.log']:
 shutil.copyfile(ROOT/'evidence/client'/name,archive/name)
log=(archive/'RPCS3.log').read_text(errors='replace')
assert "renderer 'Vulkan' is not supported" in log and 'Failed to create OpenGL context' in log
old=json.loads(run(['docker','inspect',CLIENT]))[0]
donor=json.loads(run(['docker','inspect',DONOR]))[0]
donor_env=dict(item.split('=',1) for item in donor['Config']['Env'] if '=' in item)
expected={key:donor_env[key] for key in ['NVIDIA_DRIVER_CAPABILITIES','NVIDIA_VISIBLE_DEVICES','QT_QPA_PLATFORM_PLUGIN_PATH']}
assert expected==dict(NVIDIA_DRIVER_CAPABILITIES='all',NVIDIA_VISIBLE_DEVICES='all',QT_QPA_PLATFORM_PLUGIN_PATH='/usr/plugins/platforms')
run(['docker','exec','-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client',CLIENT,'python3','/run/tools/rpcs3ctl.py','stop'])
status=json.loads(run(['docker','exec','-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client',CLIENT,'python3','/run/tools/rpcs3ctl.py','status']))
assert status['processes']==[] and status['tracked_pid'] is None
run(['docker','stop',CLIENT])
# Mounted /run profile/evidence/game/caches are excluded from docker commit.
# This saves only this disposable client's already-installed OS dependencies.
image=run(['docker','commit',CLIENT,'d1-private-objective-count001-deps:local']).strip()
run(['docker','rename',CLIENT,CLIENT+'-pre-nvidia'])
recipe=json.loads((ROOT/'evidence/preflight/create-recipe001.json').read_text())['recipe']['client']
assert recipe[-2]==BASE and recipe[-1]=='/run/prepare-client.sh'
command=recipe[:-2]
for key,value in expected.items():command+=['--env',key+'='+value]
command += [image,recipe[-1]]
# Restore only this disposable global config if RPCS3 saved its fallback.
profile=ROOT.parent/'nvidia-lastarray002/client/rpcs3'
shutil.copyfile(profile/'config.yml',ROOT/'client/rpcs3/config.yml')
new_id=run(command).strip()
result=dict(status='repaired_not_booted',previous_native_pid=626,previous_stopped_status=status,
 failure='Missing NVIDIA graphics capability env caused Vulkan unsupported/OpenGL fatal before title.',
 original_log_sha256=sha(archive/'RPCS3.log'),new_client_id=new_id,dependency_image=image,
 exact_donor_graphics_env=expected,config_sha256=sha(ROOT/'client/rpcs3/config.yml'),
 server_unchanged=True,source_binary_unchanged=True,no_field_request=True,
 note='Same stable Count001 namespace; old container retained stopped; no donor profile/cache/evidence edits.')
record.write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result))
run(['docker','start',CLIENT])
