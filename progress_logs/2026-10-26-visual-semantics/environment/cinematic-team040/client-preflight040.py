"""Final installed-client readiness; intentionally run before RPCS3 native start."""
import hashlib
import importlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time
import yaml

ROOT=Path('/run/evidence')
ENV=dict(os.environ,**json.loads(Path('/run/runtime040.json').read_text()))
sys.path.insert(0,'/run/tools')


def run(arguments,timeout=15):
    p=subprocess.run(arguments,env=ENV,capture_output=True,text=True,timeout=timeout)
    if p.returncode:raise RuntimeError('preflight child failed: '+p.stderr[-1800:])
    return p.stdout


for name in ('rpcs3ctl','rpcs3_assist_probe','rpcs3_sensor_catalog','rpcs3_ammo_pickups'):
    importlib.import_module(name)
canaries=[]
for directory in (Path('/run'),Path('/run/server'),ROOT,ROOT/'requests',ROOT/'native',ROOT/'client',ROOT/'setup',ROOT/'server',ROOT/'environment-live-v3/server'):
    assert directory.is_dir()
    path=directory/('.actual-uid040-'+str(os.getpid()))
    with path.open('xb') as stream:stream.write(b'create\n')
    with path.open('ab') as stream:stream.write(b'append\n')
    assert path.read_bytes()==b'create\nappend\n'
    path.unlink()
    canaries.append(str(directory))
assert hashlib.sha256(Path(ENV['RPCS3_BIN']).read_bytes()).hexdigest()=='fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'
boot=Path('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
assert hashlib.sha256(boot.read_bytes()).hexdigest()=='81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
config=yaml.safe_load(Path('/run/client/rpcs3/config.yml').read_text())
assert config['Core']['PPU Decoder']=='Recompiler (LLVM)'
assert config['Core']['SPU Decoder']=='Recompiler (LLVM)'
assert config['Video']['Renderer']=='Vulkan'
status=json.loads(run(['python3','/run/tools/rpcs3ctl.py','status']))
assert status['processes']==[] and status['tracked_pid'] is None
network=json.loads(run(['python3','/run/tools/rpcs3ctl.py','network']))
assert network['net']['DNS address']=='127.0.0.11'
assert network['ip_swaps'] and all(row['ip']==('172.30.234.11' if 'stun' in row['pattern'] else '172.30.234.10') for row in network['ip_swaps'])
nvml=run(['nvidia-smi','--query-gpu=name,memory.used','--format=csv,noheader'])
vulkan=run(['vulkaninfo','--summary'])
assert 'NVIDIA' in nvml and 'NVIDIA' in vulkan
(ROOT/'setup/vulkan-preflight040.txt').write_text(vulkan)
run(['python3','/run/tools/rpcs3ctl.py','screenshot','--full-screen',str(ROOT/'setup/preboot-display040.png')])
run(['python3','/run/entry/cinematic-team040/recorder040.py','preflight'])
reader=run(['python3','/run/entry/cinematic-team040/reader040_test.py'])
result=dict(status='pass',finished=time.time(),uid=os.getuid(),create_append_canaries=canaries,
            actual_native_absent=True,custom_RPCN34_SHA='fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a',
            patched_ELF_SHA='81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c',
            renderer='Vulkan',PPU='LLVM',SPU='LLVM',nvml_query=nvml.strip(),vulkan_enumeration_passed=True,
            actual_game_used_renderer_not_yet_claimed=True,actual_screenshot_recorder_passed=True,
            native_reader_controls_passed=True,fresh_whole_caller_success_and_uncertain_paths_passed_prior=True,
            private_null_sink_ready=json.loads((ROOT/'setup/pulse040.json').read_text())['private_null_sink_ready'],
            runtime_env=json.loads(Path('/run/runtime040.json').read_text()))
(ROOT/'setup/client-preflight040.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:result[k] for k in ('status','uid','actual_native_absent','actual_screenshot_recorder_passed','fresh_whole_caller_success_and_uncertain_paths_passed_prior')}))
