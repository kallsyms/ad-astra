#!/usr/bin/env python3
"""Inspect only the owned guest's effective launch inputs; no native access."""
import hashlib
import json
from pathlib import Path
import resource
import yaml

config = yaml.safe_load(Path('/run/client/rpcs3/config.yml').read_text())
binary = Path('/run/rpcs3')
boot = Path('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
result = dict(ppu=config['Core']['PPU Decoder'], spu=config['Core']['SPU Decoder'],
              video=config['Video']['Renderer'], stack=resource.getrlimit(resource.RLIMIT_STACK),
              rpcs3_sha256=hashlib.sha256(binary.read_bytes()).hexdigest(),
              boot_sha256=hashlib.sha256(boot.read_bytes()).hexdigest())
assert result['ppu'] == 'Recompiler (LLVM)' and result['spu'] == 'Recompiler (LLVM)'
assert result['video'] == 'Vulkan' and result['stack'][0] == 67108864
assert result['rpcs3_sha256'] == 'fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'
assert result['boot_sha256'] == '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
print(json.dumps(result))
