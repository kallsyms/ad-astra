#!/usr/bin/env python3
"""Emit the explicit110 deployment spec from reviewed constants and fresh inspect."""
import hashlib
import json
from pathlib import Path
import subprocess
import argparse

from preflight110 import check

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/device-channels110')
RAM=Path('/dev/shm/d1-device-channels110-234')
SHARED=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-position015')
IMAGE='sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a'


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--suffix',default='110')
    args=parser.parse_args()
    if not args.suffix.isalnum():raise RuntimeError('simple exclusive receipt suffix required')
    suffix=args.suffix
    client=json.loads(subprocess.check_output(['docker','inspect','d1-device-channels110-client']))[0]
    server=json.loads(subprocess.check_output(['docker','inspect','d1-device-channels110-server']))[0]
    for label,item in (('client',client),('server',server)):
        with (ROOT/(label+'-inspect'+suffix+'.private.json')).open('x') as stream:json.dump([item],stream,indent=2)
    files=dict(server_binary=RAM/'bin/server110',rpcs3_binary=RAM/'rpcs3',
               boot_elf=Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'),
               config=RAM/'client/rpcs3/config.yml',server_script=RAM/'start-server110.sh',client_script=RAM/'start1635.sh',
               reader=RAM/'local-tools/read_channels110.py',pid_binding=RAM/'tools/rpcs3ctl.py')
    pins={key:dict(path=str(value),sha256=hashlib.sha256(value.read_bytes()).hexdigest()) for key,value in files.items()}
    assert pins['server_binary']['sha256']=='e4849e7db5ceba5db375f1e76c11354b163c9c6ae284b846fe55cf4e0d12c49b'
    assert pins['rpcs3_binary']['sha256']=='fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'
    assert pins['boot_elf']['sha256']=='81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
    config=files['config'].read_text()
    assert 'PPU Decoder: Recompiler (LLVM)' in config and 'SPU Decoder: Recompiler (LLVM)' in config and 'Renderer: Vulkan' in config
    def mount(source,rw):return dict(source=str(source),rw=rw)
    spec=dict(client_inspect=str(ROOT/('client-inspect'+suffix+'.private.json')),server_inspect=str(ROOT/('server-inspect'+suffix+'.private.json')),
              client_cid='58f6b86faf9e2af65f29ac4ccfc91d4c3fe1d2cf6a0170d7623f532fdf81fbc0',
              server_cid='91646c6f7ec5a935784dfd1088dd1d208fb2d86a9e4d258d8a165d4d06c8b418',
              client_image=IMAGE,server_image=IMAGE,client_ip='172.30.234.20',
              nvidia_devices=['/dev/nvidia0','/dev/nvidiactl','/dev/nvidia-modeset','/dev/nvidia-uvm','/dev/nvidia-uvm-tools'],
              bindings=str(ROOT/'server/bindings.json'),db=str(ROOT/'server/working110.sqlite'),files=pins,
              server_cmd=['/run/start-server110.sh'],
              client_mounts={'/run':mount(RAM,True),'/run/tools':mount(RAM/'tools',False),'/run/rpcs3':mount(RAM/'rpcs3',False),
                '/run/local-tools':mount(RAM/'local-tools',False),'/root/.cache/nvidia':mount(RAM/'glcache',True),
                '/root/.cache/rpcs3':mount(RAM/'cache',True),'/tmp':mount(RAM/'tmp',True),
                '/run/client/rpcs3/dev_hdd0/game/NPUB31202':mount(SHARED/'game-view015/NPUB31202',False),
                '/run/bin/rpcn34/rpcs3':mount(SHARED/'rpcs3',False)},
              server_mounts={'/run':mount(RAM,True),'/run/bin':mount(RAM/'bin',False),'/run/server':mount(ROOT/'server',True),
                '/run/server-evidence':mount(RAM/'evidence/server',True),'/tmp':mount(RAM/'server-tmp',True),
                '/run/certs':mount('/home/nickgregory/d1-strikes-20261008/certs',False)})
    with (ROOT/('deployment-spec'+suffix+'.private.json')).open('x') as stream:json.dump(spec,stream,indent=2);stream.write('\n')
    result=check(spec)
    with (ROOT/('preflight'+suffix+'.json')).open('x') as stream:json.dump(result,stream,indent=2);stream.write('\n')
    print(result['status'])


if __name__=='__main__':main()
